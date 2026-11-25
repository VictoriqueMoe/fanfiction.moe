package character

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/audit"
	"fanfiction.moe/internal/authz"
	"fanfiction.moe/internal/block"
	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/category"
	"fanfiction.moe/internal/comment"
	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/daoerr"
	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/logger"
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
		ListWithoutCategory(ctx context.Context, ownerID uuid.UUID) ([]dto.CharacterResponse, error)
		Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error)
		CheckNew(ctx context.Context, actorID uuid.UUID, parent *model.Category, req dto.CreateCharacterRequest) (spec.NewCharacter, error)
		UpdateProfile(ctx context.Context, id, userID uuid.UUID, req dto.CharacterProfileRequest) error
		Delete(ctx context.Context, id, userID uuid.UUID) error
		UploadImage(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error)
		SetRelationships(ctx context.Context, id, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error
		MakeCanon(ctx context.Context, id, userID uuid.UUID) (uuid.UUID, error)
		Pairings(ctx context.Context, reader spec.Reader, id uuid.UUID, search string, page bounds.Page) (*dto.CharacterPairingListResponse, error)
		ListComments(ctx context.Context, id, viewerID uuid.UUID, page bounds.Page) (*dto.CommentListResponse, error)
		ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error)
		CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error)
	}

	service struct {
		repo             repository.CharacterRepository
		categoryRepo     repository.CategoryRepository
		subscriptionRepo repository.SubscriptionRepository
		wranglingRepo    repository.WranglingRepository
		auditRepo        repository.AuditLogRepository
		categories       category.Service
		subscriptions    subscription.Service
		commentSvc       comment.Service
		uploadSvc        upload.Service
		settingsSvc      settings.Service
		authz            authz.Service
		blockSvc         block.Service
	}
)

func NewService(
	repo repository.CharacterRepository,
	categoryRepo repository.CategoryRepository,
	subscriptionRepo repository.SubscriptionRepository,
	wranglingRepo repository.WranglingRepository,
	auditRepo repository.AuditLogRepository,
	categories category.Service,
	subscriptions subscription.Service,
	commentSvc comment.Service,
	uploadSvc upload.Service,
	settingsSvc settings.Service,
	authzSvc authz.Service,
	blockSvc block.Service,
) Service {
	return &service{
		repo:             repo,
		categoryRepo:     categoryRepo,
		subscriptionRepo: subscriptionRepo,
		wranglingRepo:    wranglingRepo,
		auditRepo:        auditRepo,
		categories:       categories,
		subscriptions:    subscriptions,
		commentSvc:       commentSvc,
		uploadSvc:        uploadSvc,
		settingsSvc:      settingsSvc,
		authz:            authzSvc,
		blockSvc:         blockSvc,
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

func inFandom(character *model.Character) bool {
	return character.IsOriginal && character.MergedInto == nil && character.CategoryID != nil && character.UniverseOwnerID == nil
}

func (s *service) canMakeCanon(ctx context.Context, character *model.Character, userID uuid.UUID) bool {
	if userID == uuid.Nil || !inFandom(character) {
		return false
	}

	if character.Owner != nil && character.Owner.ID == userID {
		return true
	}

	return s.authz.Can(ctx, userID, authz.PermWrangleCategories)
}

func (s *service) staffMay(ctx context.Context, character *model.Character, userID uuid.UUID, perm authz.Permission) bool {
	return userID != uuid.Nil && character.IsOriginal && s.authz.Can(ctx, userID, perm)
}

func (s *service) editable(ctx context.Context, id, userID uuid.UUID, perm authz.Permission) (*model.Character, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return nil, err
	}

	if !canEdit(character, userID) && !s.staffMay(ctx, character, userID, perm) {
		return nil, ErrNotOwner
	}

	return character, nil
}

func (s *service) auditStaffChange(ctx context.Context, character *model.Character, userID uuid.UUID, action audit.Action, details string) {
	if canEdit(character, userID) {
		return
	}

	entry := audit.NewEntry{
		ActorID:    userID,
		Action:     action,
		TargetType: audit.TargetCharacter,
		TargetID:   character.ID.String(),
		Details:    details,
	}
	switch {
	case character.Owner != nil:
		entry.SubjectID = character.Owner.ID
	case character.UniverseOwnerID != nil:
		entry.SubjectID = *character.UniverseOwnerID
	}

	if err := s.auditRepo.Create(ctx, entry); err != nil {
		logger.Ctx(ctx).Error().Err(err).Str("action", string(entry.Action)).Msg("failed to write audit log")
	}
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

	owner := canEdit(character, viewerID)
	editable := owner || s.staffMay(ctx, character, viewerID, authz.PermEditAnyCharacter)
	deletable := false
	if owner || s.staffMay(ctx, character, viewerID, authz.PermDeleteAnyCharacter) {
		inStories, err := s.repo.InStories(ctx, character.ID)
		if err != nil {
			return nil, err
		}

		deletable = !inStories
	}

	return &dto.CharacterProfileResponse{
		CharacterResponse: character.ToResponse(character.Aliases),
		Backstory:         character.Backstory,
		ImageCredit:       character.ImageCredit,
		ImageSourceURL:    character.ImageSourceURL,
		Relationships:     relationships,
		CanEdit:           editable,
		CanDelete:         deletable,
		CanMakeCanon:      s.canMakeCanon(ctx, character, viewerID),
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

func (s *service) ListWithoutCategory(ctx context.Context, ownerID uuid.UUID) ([]dto.CharacterResponse, error) {
	rows, err := s.repo.ListWithoutCategory(ctx, ownerID)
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

func (s *service) CheckNew(ctx context.Context, actorID uuid.UUID, parent *model.Category, req dto.CreateCharacterRequest) (spec.NewCharacter, error) {
	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return spec.NewCharacter{}, err
	}

	newCharacter := spec.NewCharacter{
		Name:       name,
		IsOriginal: req.IsOriginal || parent == nil,
		Status:     model.ReviewStatusUnreviewed,
		CreatedBy:  actorID,
	}

	if parent != nil {
		isUniverse := parent.Kind == model.CategoryKindUniverse
		if isUniverse && (parent.Universe == nil || parent.Universe.Owner.ID != actorID) {
			return spec.NewCharacter{}, ErrNotUniverseOwner
		}
		if isUniverse && parent.Universe.Deleted {
			return spec.NewCharacter{}, ErrDeletedUniverse
		}

		newCharacter.CategoryID = &parent.ID
		newCharacter.IsOriginal = req.IsOriginal || isUniverse
	}

	if newCharacter.IsOriginal {
		newCharacter.OwnerID = &actorID
		newCharacter.Status = model.ReviewStatusReviewed
	}

	if !newCharacter.IsOriginal && parent != nil {
		taken, err := s.repo.NameTaken(ctx, parent.ID, name)
		if err != nil {
			return spec.NewCharacter{}, err
		}
		if taken {
			return spec.NewCharacter{}, category.ErrAlreadyExists
		}
	}

	return newCharacter, nil
}

func (s *service) Create(ctx context.Context, actorID, categoryID uuid.UUID, req dto.CreateCharacterRequest) (*dto.CharacterResponse, error) {
	parent, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if parent == nil || parent.MergedInto != nil {
		return nil, category.ErrNotFound
	}

	newCharacter, err := s.CheckNew(ctx, actorID, parent, req)
	if err != nil {
		return nil, err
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

	if parent.Kind == model.CategoryKindUniverse {
		s.subscriptions.CharacterAdded(ctx, subscription.UniverseRef{ID: categoryID, OwnerID: actorID, Name: parent.Name}, id, newCharacter.Name)
	}

	return new(row.ToResponse(nil)), nil
}

func (s *service) UpdateProfile(ctx context.Context, id, userID uuid.UUID, req dto.CharacterProfileRequest) error {
	name, err := s.categories.CheckName(ctx, req.Name)
	if err != nil {
		return err
	}

	description, ok := richtext.Simple.Clean(req.Description, richtext.MaxBytes)
	if !ok || richtext.TextLength(description) > maxDescriptionRunes {
		return ErrDescriptionLong
	}

	backstory, ok := richtext.Rich.Clean(req.Backstory, richtext.MaxBytes)
	if !ok {
		return ErrBackstoryTooLong
	}

	character, err := s.editable(ctx, id, userID, authz.PermEditAnyCharacter)
	if err != nil {
		return err
	}

	err = s.repo.UpdateProfile(ctx, spec.CharacterProfile{
		ID:          character.ID,
		Name:        name,
		Description: description,
		Backstory:   backstory,
		IsOpen:      req.IsOpen,
	})
	if err != nil {
		return err
	}

	details := "profile"
	if character.Name != name {
		details = "profile, name=" + audit.ChangeDetails(character.Name, name)
	}
	s.auditStaffChange(ctx, character, userID, audit.ActionCharacterUpdateAdmin, details)

	return nil
}

func (s *service) Delete(ctx context.Context, id, userID uuid.UUID) error {
	character, err := s.editable(ctx, id, userID, authz.PermDeleteAnyCharacter)
	if err != nil {
		return err
	}

	paths, err := s.repo.RemoveUnused(ctx, character.CharacterSummary)
	if errors.Is(err, daoerr.ErrConflict) {
		return ErrInStories
	}
	if err != nil {
		return err
	}

	s.uploadSvc.Delete(paths...)
	s.auditStaffChange(ctx, character, userID, audit.ActionCharacterDeleteAdmin, "name="+character.Name)

	return nil
}

func (s *service) UploadImage(ctx context.Context, id, userID uuid.UUID, fileSize int64, reader io.Reader) (string, error) {
	character, err := s.editable(ctx, id, userID, authz.PermEditAnyCharacter)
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

	s.auditStaffChange(ctx, character, userID, audit.ActionCharacterUpdateAdmin, "picture")

	return urlPath, nil
}

func sameHome(a, b model.CharacterSummary) bool {
	if a.CategoryID != nil && b.CategoryID != nil {
		return *a.CategoryID == *b.CategoryID
	}

	return a.CategoryID == nil && b.CategoryID == nil && a.Owner != nil && b.Owner != nil && a.Owner.ID == b.Owner.ID
}

func (s *service) SetRelationships(ctx context.Context, id, userID uuid.UUID, req dto.CharacterRelationshipsRequest) error {
	if len(req.Relationships) > maxRelationships {
		return ErrTooManyLinks
	}

	character, err := s.editable(ctx, id, userID, authz.PermEditAnyCharacter)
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
		sameCategory[other.ID] = sameHome(character.CharacterSummary, other) && other.MergedInto == nil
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

	if err := s.repo.ReplaceRelationships(ctx, spec.CharacterRelationships{CharacterID: character.ID, Relationships: links}); err != nil {
		return err
	}

	s.auditStaffChange(ctx, character, userID, audit.ActionCharacterUpdateAdmin, "relationships")

	return nil
}

func (s *service) listedAs(ctx context.Context, character *model.Character) (uuid.UUID, error) {
	found, err := s.repo.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{*character.CategoryID}, Name: character.Name})
	if err != nil || found == uuid.Nil || found == character.ID {
		return uuid.Nil, err
	}

	rows, err := s.repo.ListByIDs(ctx, []uuid.UUID{found})
	if err != nil {
		return uuid.Nil, err
	}
	if len(rows) == 0 || rows[0].IsOriginal {
		return uuid.Nil, nil
	}

	return found, nil
}

func (s *service) MakeCanon(ctx context.Context, id, userID uuid.UUID) (uuid.UUID, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return uuid.Nil, err
	}

	if !inFandom(character) {
		return uuid.Nil, ErrNotFandomOC
	}
	if !s.canMakeCanon(ctx, character, userID) {
		return uuid.Nil, ErrNotOwner
	}

	listed, err := s.listedAs(ctx, character)
	if err != nil {
		return uuid.Nil, err
	}
	if listed != uuid.Nil {
		if err := s.wranglingRepo.MergeCharacter(ctx, spec.CharacterMerge{SourceID: character.ID, TargetID: listed}); err != nil {
			return uuid.Nil, err
		}

		return listed, nil
	}

	made, err := s.repo.MakeCanon(ctx, character.ID)
	if errors.Is(err, daoerr.ErrConflict) {
		return uuid.Nil, category.ErrAlreadyExists
	}
	if err != nil {
		return uuid.Nil, err
	}
	if !made {
		return uuid.Nil, ErrNotFandomOC
	}

	return character.ID, nil
}

func (s *service) Pairings(ctx context.Context, reader spec.Reader, id uuid.UUID, search string, page bounds.Page) (*dto.CharacterPairingListResponse, error) {
	blocked, err := s.blockSvc.GetBlockedIDs(ctx, reader.ID)
	if err != nil {
		return nil, err
	}

	listing := spec.CharacterPairingPage{CharacterID: id, Reader: reader, ExcludeUserIDs: blocked, Search: search, Limit: page.Limit(), Offset: page.Offset()}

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
		pairs = append(pairs, spec.NewPairing(id, row.PartnerID, row.Kind))
	}

	pairings, err := s.repo.ListPairingsFor(ctx, pairs)
	if err != nil {
		return nil, err
	}

	pairingIDs := make(map[spec.Pairing]uuid.UUID, len(pairings))
	ids := make([]uuid.UUID, 0, len(pairings))
	for _, pairing := range pairings {
		pairingIDs[spec.Pairing{FirstCharacterID: pairing.First.CharacterID, SecondCharacterID: pairing.Second.CharacterID, Kind: pairing.Kind}] = pairing.ID
		ids = append(ids, pairing.ID)
	}

	followed, err := s.subscriptionRepo.ListSubscribedTargets(ctx, spec.SubscriptionLookup{UserID: reader.ID, Kind: spec.SubscriptionPairing, TargetIDs: ids})
	if err != nil {
		return nil, err
	}

	following := make(map[uuid.UUID]bool, len(followed))
	for _, followedID := range followed {
		following[followedID] = true
	}

	result := &dto.CharacterPairingListResponse{Pairings: make([]dto.CharacterPairingResponse, 0, len(rows)), Total: total, Limit: page.Limit(), Offset: page.Offset()}
	for _, row := range rows {
		pairing := dto.CharacterPairingResponse{
			PartnerID:   row.PartnerID,
			PartnerName: row.PartnerName,
			Kind:        string(row.Kind),
			StoryCount:  row.StoryCount,
			HiddenCount: row.HiddenCount,
		}
		if pairingID, ok := pairingIDs[spec.NewPairing(id, row.PartnerID, row.Kind)]; ok {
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

func (s *service) ListCommentLikers(ctx context.Context, id, commentID, viewerID uuid.UUID, page bounds.Page) (*dto.CommentLikerListResponse, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.commentSvc.Likers(ctx, spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}, commentID, viewerID, page)
}

func (s *service) CreateComment(ctx context.Context, id, userID uuid.UUID, req dto.CreateCommentRequest, files []upload.FileUpload) (uuid.UUID, error) {
	character, err := s.getCharacter(ctx, id)
	if err != nil {
		return uuid.Nil, err
	}

	return s.commentSvc.Create(ctx, spec.CommentTarget{Kind: spec.CommentKindCharacter, ID: character.ID}, userID, req, files)
}
