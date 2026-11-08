package character

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/repository"
	"fanfiction.moe/internal/richtext"
	"fanfiction.moe/internal/settings"
	"fanfiction.moe/internal/subscription"
	"fanfiction.moe/internal/upload"

	"github.com/google/uuid"
)

const (
	maxCategories       = 2
	maxDescriptionRunes = 500
	maxRelationships    = 50
	maxLabelRunes       = 60
	imageSubDir         = "characters"
)

type (
	Service interface {
		Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CharacterProfileResponse, error)
		List(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error)
		Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error)
		UpdateProfile(ctx context.Context, id, userID uuid.UUID, req dto.CharacterProfileRequest) error
		UploadImage(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		SetRelationships(ctx context.Context, id, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error
		Pairings(ctx context.Context, userID, id uuid.UUID, search string, page bounds.Page) (*dto.CharacterPairingListResponse, error)
		ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo             repository.CharacterRepository
		categoryRepo     repository.CategoryRepository
		subscriptionRepo repository.SubscriptionRepository
		categories       category.Service
		subscriptions    subscription.Service
		commentSvc       comment.Service
		uploadSvc        upload.Service
		settingsSvc      settings.Service
	}
)

func NewService(
	repo repository.CharacterRepository,
	categoryRepo repository.CategoryRepository,
	subscriptionRepo repository.SubscriptionRepository,
	categories category.Service,
	subscriptions subscription.Service,
	commentSvc comment.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
) Service {
	return &service{
		repo:             repo,
		categoryRepo:     categoryRepo,
		subscriptionRepo: subscriptionRepo,
		categories:       categories,
		subscriptions:    subscriptions,
		commentSvc:       commentSvc,
		uploadSvc:        uploadSvc,
		settingsSvc:      settingsSvc,
	}
}

func (s *service) getCharacter(ctx context.Context, id uuid.UUID) (*model.Character, error) {
	character, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if character != nil && character.MergedInto != nil {
		character, err = s.repo.GetByID(ctx, *character.MergedInto)
		if err != nil {
			return nil, err
		}
	}

	if character == nil {
		return nil, ErrNotFound
	}

	return character, nil
}

func canEdit(character *model.Character, userID uuid.UUID) bool {
	if userID == uuid.Nil {
		return false
	}

	if character.IsOriginal && character.Owner != nil && character.Owner.ID == userID {
		return true
	}

	return character.UniverseOwnerID != nil && *character.UniverseOwnerID == userID
}

func (s *service) editable(ctx context.Context, id, userID uuid.UUID) (*model.Character, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return nil, err
	}

	if !canEdit(character, userID) {
		return nil, ErrNotOwner
	}

	return character, nil
}

func (s *service) Get(ctx context.Context, id, viewerID uuid.UUID) (*dto.CharacterProfileResponse, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return nil, err
	}

	relationships := make([]dto.CharacterRelationshipResponse, 0, len(character.Relationships))
	for _, link := range character.Relationships {
		if link.CharacterID == character.ID {
			relationships = append(relationships, dto.CharacterRelationshipResponse{ID: link.RelatedID, Name: link.RelatedName, Label: link.Label, Direction: "to"})
			continue
		}

		relationships = append(relationships, dto.CharacterRelationshipResponse{ID: link.CharacterID, Name: link.CharacterName, Label: link.Label, Direction: "from"})
	}

	return &dto.CharacterProfileResponse{
		CharacterResponse: character.ToResponse(character.Aliases),
		Backstory:         character.Backstory,
		Relationships:     relationships,
		CanEdit:           canEdit(character, viewerID),
	}, nil
}

func (s *service) List(ctx context.Context, categoryIDs []uuid.UUID) ([]dto.CharacterResponse, error) {
	if len(categoryIDs) > maxCategories {
		return nil, ErrTooManyCategories
	}

	rows, err := s.repo.ListByCategories(ctx, categoryIDs)
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	aliases, err := s.repo.Aliases(ctx, ids)
	if err != nil {
		return nil, err
	}

	characters := make([]dto.CharacterResponse, 0, len(rows))
	for _, row := range rows {
		characters = append(characters, row.ToResponse(aliases[row.ID]))
	}

	return characters, nil
}

func (s *service) Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error) {
	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	parent, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if parent == nil || parent.MergedInto != nil {
		return nil, category.ErrNotFound
	}

	isUniverse := parent.Kind == model.CategoryKindUniverse
	if isUniverse && (parent.Universe == nil || parent.Universe.Owner.ID != actorID) {
		return nil, ErrNotUniverseOwner
	}

	newCharacter := spec.NewCharacter{
		CategoryID: categoryID,
		Name:       name,
		IsOriginal: req.IsOriginal || isUniverse,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  actorID,
	}

	if !newCharacter.IsOriginal && parent.FromExternal && !parent.ExternalLoading {
		return nil, ErrListedFandom
	}

	if newCharacter.IsOriginal {
		newCharacter.OwnerID = &actorID
		newCharacter.Status = model.ReviewStatusReviewed
	}

	if !newCharacter.IsOriginal {
		taken, err := s.repo.NameTaken(ctx, categoryID, name)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, category.ErrAlreadyExists
		}
	}

	id, err := s.repo.Create(ctx, newCharacter)
	if errors.Is(err, daoerr.ErrConflict) {
		return nil, category.ErrAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, fmt.Errorf("character %s vanished after it was created: %w", id, ErrNotFound)
	}

	if isUniverse {
		s.subscriptions.CharacterAdded(ctx, subscription.UniverseRef{ID: categoryID, OwnerID: actorID, Name: parent.Name}, id, name)
	}

	return new(row.ToResponse(nil)), nil
}

func (s *service) UpdateProfile(ctx context.Context, id, userID uuid.UUID, req dto.CharacterProfileRequest) error {
	description := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return ErrDescriptionLong
	}

	backstory, ok := richtext.Clean(req.Backstory)
	if !ok {
		return ErrBackstoryTooLong
	}

	character, err := s.editable(ctx, id, userID)
	if err != nil {
		return err
	}

	return s.repo.UpdateProfile(ctx, spec.CharacterProfile{ID: character.ID, Description: description, Backstory: backstory, IsOpen: req.IsOpen})
}

func (s *service) UploadImage(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	character, err := s.editable(ctx, id, userID)
	if err != nil {
		return "", err
	}

	maxSize := int64(s.settingsSvc.GetInt(ctx, config.SettingMaxImageSize))
	urlPath, err := s.uploadSvc.SaveImage(ctx, imageSubDir, uuid.New(), fileSize, maxSize, reader)
	if err != nil {
		return "", err
	}

	if err := s.repo.SetImage(ctx, spec.CharacterImage{ID: character.ID, ImageURL: urlPath, ThumbnailURL: urlPath}); err != nil {
		s.uploadSvc.Delete(urlPath)

		return "", err
	}

	if character.Image.URL != "" {
		s.uploadSvc.Delete(character.Image.URL)
	}

	return urlPath, nil
}

func (s *service) SetRelationships(ctx context.Context, id, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error {
	if len(req.Relationships) > maxRelationships {
		return ErrTooManyLinks
	}

	character, err := s.editable(ctx, id, userID)
	if err != nil {
		return err
	}

	ids := make([]uuid.UUID, 0, len(req.Relationships))
	for _, relationship := range req.Relationships {
		ids = append(ids, relationship.RelatedID)
	}

	related, err := s.repo.ListByIDs(ctx, ids)
	if err != nil {
		return err
	}

	sameCategory := make(map[uuid.UUID]bool, len(related))
	for _, other := range related {
		sameCategory[other.ID] = other.CategoryID == character.CategoryID && other.MergedInto == nil
	}

	seen := make(map[uuid.UUID]bool, len(req.Relationships))
	links := make([]spec.CharacterRelationship, 0, len(req.Relationships))
	for _, relationship := range req.Relationships {
		label := strings.Join(strings.Fields(relationship.Label), " ")
		if label == "" || utf8.RuneCountInString(label) > maxLabelRunes || !sameCategory[relationship.RelatedID] ||
			relationship.RelatedID == character.ID || seen[relationship.RelatedID] {
			return ErrBadRelationship
		}

		seen[relationship.RelatedID] = true
		links = append(links, spec.CharacterRelationship{RelatedID: relationship.RelatedID, Label: label})
	}

	return s.repo.ReplaceRelationships(ctx, spec.CharacterRelationships{CharacterID: character.ID, Relationships: links})
}

func (s *service) Pairings(ctx context.Context, userID, id uuid.UUID, search string, page bounds.Page) (*dto.CharacterPairingListResponse, error) {
	listing := spec.CharacterPairingPage{CharacterID: id, Search: search, Limit: page.Limit(), Offset: page.Offset()}

	rows, err := s.repo.ListPairings(ctx, listing)
	if err != nil {
		return nil, err
	}

	total, err := s.repo.CountPairings(ctx, listing)
	if err != nil {
		return nil, err
	}

	pairs := make([]spec.Pairing, 0, len(rows))
	for _, row := range rows {
		pairs = append(pairs, spec.NewPairing(id, row.PartnerID))
	}

	pairings, err := s.repo.ListPairingsFor(ctx, pairs)
	if err != nil {
		return nil, err
	}

	pairingIDs := make(map[spec.Pairing]uuid.UUID, len(pairings))
	ids := make([]uuid.UUID, 0, len(pairings))
	for _, pairing := range pairings {
		pairingIDs[spec.Pairing{FirstCharacterID: pairing.First.CharacterID, SecondCharacterID: pairing.Second.CharacterID}] = pairing.ID
		ids = append(ids, pairing.ID)
	}

	followed, err := s.subscriptionRepo.ListSubscribedTargets(ctx, spec.SubscriptionLookup{UserID: userID, Kind: spec.SubscriptionPairing, TargetIDs: ids})
	if err != nil {
		return nil, err
	}

	following := make(map[uuid.UUID]bool, len(followed))
	for _, followedID := range followed {
		following[followedID] = true
	}

	result := &dto.CharacterPairingListResponse{Pairings: make([]dto.CharacterPairingResponse, 0, len(rows)), Total: total, Limit: page.Limit(), Offset: page.Offset()}
	for _, row := range rows {
		pairing := dto.CharacterPairingResponse{PartnerID: row.PartnerID, PartnerName: row.PartnerName, StoryCount: row.StoryCount}
		if pairingID, ok := pairingIDs[spec.NewPairing(id, row.PartnerID)]; ok {
			pairing.PairingID = &pairingID
			pairing.Following = following[pairingID]
		}

		result.Pairings = append(result.Pairings, pairing)
	}

	return result, nil
}

func (s *service) ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.commentSvc.Thread(ctx, spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}, userID, req, files)
}
