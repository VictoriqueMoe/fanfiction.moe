package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/dynamicsql"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	SubscriptionDAO interface {
		Subscribe(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) error
		Unsubscribe(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) (bool, error)
		IsSubscribed(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) (bool, error)
		ListSubscriberIDs(ctx context.Context, s spec.SubscriberQuery, tx ...*sql.Tx) ([]uuid.UUID, error)
		ListByUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.Subscription, error)
		DeleteBetween(ctx context.Context, s spec.BlockPairSpec, tx ...*sql.Tx) error
		ListOfKind(ctx context.Context, s spec.SubscriptionPage, tx ...*sql.Tx) ([]model.Subscription, error)
		CountByKind(ctx context.Context, s spec.SubscriptionCounts, tx ...*sql.Tx) (map[string]int, error)
		CountHiddenStories(ctx context.Context, s spec.SubscriptionPage, tx ...*sql.Tx) (int, error)
		ListSubscribedTargets(ctx context.Context, s spec.SubscriptionLookup, tx ...*sql.Tx) ([]uuid.UUID, error)
		MoveFandomSubscriptions(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error
		DeleteFandomSubscriptions(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		DeleteUniverseSubscriptions(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error
		MoveCharacterSubscriptions(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
		DeleteCharacterSubscriptions(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error
		DeleteCharacterPairingSubscriptions(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error
		MovePairingSubscriptions(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error
	}

	subscriptionDAO struct {
		db *sql.DB
	}
)

func (r *subscriptionDAO) Subscribe(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).Subscribe(ctx, sqlcgen.SubscribeParams{
		UserID:     s.UserID,
		TargetKind: string(s.TargetKind),
		TargetID:   s.TargetID,
	})
	if err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}

	return nil
}

func (r *subscriptionDAO) Unsubscribe(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) (bool, error) {
	removed, err := genQueries(r.db, tx).Unsubscribe(ctx, sqlcgen.UnsubscribeParams{
		UserID:     s.UserID,
		TargetKind: string(s.TargetKind),
		TargetID:   s.TargetID,
	})
	if err != nil {
		return false, fmt.Errorf("unsubscribe: %w", err)
	}

	return removed > 0, nil
}

func (r *subscriptionDAO) IsSubscribed(ctx context.Context, s spec.SubscriptionRef, tx ...*sql.Tx) (bool, error) {
	subscribed, err := genQueries(r.db, tx).IsSubscribed(ctx, sqlcgen.IsSubscribedParams{
		UserID:     s.UserID,
		TargetKind: string(s.TargetKind),
		TargetID:   s.TargetID,
	})
	if err != nil {
		return false, fmt.Errorf("check subscription: %w", err)
	}

	return subscribed, nil
}

func (r *subscriptionDAO) ListSubscriberIDs(ctx context.Context, s spec.SubscriberQuery, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListSubscriberIDs(ctx, sqlcgen.ListSubscriberIDsParams{
		TargetKind:    string(s.Target.TargetKind),
		TargetID:      s.Target.TargetID,
		StoryLanguage: s.StoryLanguage,
	})
	if err != nil {
		return nil, fmt.Errorf("list subscribers: %w", err)
	}

	return ids, nil
}

func (r *subscriptionDAO) ListByUser(ctx context.Context, userID uuid.UUID, tx ...*sql.Tx) ([]model.Subscription, error) {
	rows, err := genQueries(r.db, tx).ListUserSubscriptions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}

	subscriptions := make([]model.Subscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, model.Subscription{
			TargetKind: row.TargetKind,
			TargetID:   row.TargetID,
			CreatedAt:  row.CreatedAt,
		})
	}

	return subscriptions, nil
}

func (r *subscriptionDAO) DeleteBetween(ctx context.Context, s spec.BlockPairSpec, tx ...*sql.Tx) error {
	err := genQueries(r.db, tx).DeleteSubscriptionsBetween(ctx, sqlcgen.DeleteSubscriptionsBetweenParams{
		FirstID:  s.UserA,
		SecondID: s.UserB,
	})
	if err != nil {
		return fmt.Errorf("delete subscriptions between users: %w", err)
	}

	return nil
}

func (r *subscriptionDAO) ListOfKind(ctx context.Context, s spec.SubscriptionPage, tx ...*sql.Tx) ([]model.Subscription, error) {
	rows, err := genQueries(r.db, tx).ListUserSubscriptionsOfKind(ctx, sqlcgen.ListUserSubscriptionsOfKindParams{
		UserID:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		TargetKind:   string(s.Kind),
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
		RowLimit:     int32(s.Limit),
		RowOffset:    int32(s.Offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list subscriptions of kind: %w", err)
	}

	subscriptions := make([]model.Subscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, model.Subscription{
			TargetKind: string(s.Kind),
			TargetID:   row.TargetID,
			CreatedAt:  row.CreatedAt,
			Title:      row.Title,
			Username:   row.Username,
			Total:      row.Total,
		})
	}

	return subscriptions, nil
}

func (r *subscriptionDAO) CountByKind(ctx context.Context, s spec.SubscriptionCounts, tx ...*sql.Tx) (map[string]int, error) {
	rows, err := genQueries(r.db, tx).CountUserSubscriptionsByKind(ctx, sqlcgen.CountUserSubscriptionsByKindParams{
		UserID:      s.Reader.ID,
		HidesMature: s.Reader.HidesMature,
		Languages:   orEmpty(s.Reader.Languages),
		Blocked:     orEmpty(s.ExcludeUserIDs),
	})
	if err != nil {
		return nil, fmt.Errorf("count subscriptions by kind: %w", err)
	}

	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.TargetKind] = int(row.Total)
	}

	return counts, nil
}

func (r *subscriptionDAO) CountHiddenStories(ctx context.Context, s spec.SubscriptionPage, tx ...*sql.Tx) (int, error) {
	hidden, err := genQueries(r.db, tx).CountHiddenFollowedStories(ctx, sqlcgen.CountHiddenFollowedStoriesParams{
		UserID:       s.Reader.ID,
		HidesMature:  s.Reader.HidesMature,
		Languages:    orEmpty(s.Reader.Languages),
		Blocked:      orEmpty(s.ExcludeUserIDs),
		Search:       s.Search,
		SearchPrefix: dynamicsql.PrefixQuery(s.Search),
	})
	if err != nil {
		return 0, fmt.Errorf("count hidden followed stories: %w", err)
	}

	return int(hidden), nil
}

func (r *subscriptionDAO) ListSubscribedTargets(ctx context.Context, s spec.SubscriptionLookup, tx ...*sql.Tx) ([]uuid.UUID, error) {
	ids, err := genQueries(r.db, tx).ListSubscribedTargets(ctx, sqlcgen.ListSubscribedTargetsParams{
		UserID:     s.UserID,
		TargetKind: string(s.Kind),
		TargetIds:  s.TargetIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("list subscribed targets: %w", err)
	}

	return ids, nil
}

func (r *subscriptionDAO) MoveCharacterSubscriptions(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveCharacterSubscriptions(ctx, sqlcgen.MoveCharacterSubscriptionsParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move character subscriptions: %w", err)
	}

	return nil
}

func (r *subscriptionDAO) MoveFandomSubscriptions(ctx context.Context, s spec.CategoryMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MoveFandomSubscriptions(ctx, sqlcgen.MoveFandomSubscriptionsParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move fandom subscriptions: %w", err)
	}

	return nil
}

func (r *subscriptionDAO) DeleteUniverseSubscriptions(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteUniverseSubscriptions(ctx, categoryID); err != nil {
		return fmt.Errorf("delete subscriptions to universe %s: %w", categoryID, err)
	}

	return nil
}

func (r *subscriptionDAO) DeleteFandomSubscriptions(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteFandomSubscriptions(ctx, categoryID); err != nil {
		return fmt.Errorf("drop subscriptions of fandom %s: %w", categoryID, err)
	}

	return nil
}

func (r *subscriptionDAO) DeleteCharacterSubscriptions(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCharacterSubscriptions(ctx, characterID); err != nil {
		return fmt.Errorf("drop subscriptions of character %s: %w", characterID, err)
	}

	return nil
}

func (r *subscriptionDAO) DeleteCharacterPairingSubscriptions(ctx context.Context, characterID uuid.UUID, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeleteCharacterPairingSubscriptions(ctx, characterID); err != nil {
		return fmt.Errorf("drop subscriptions to the pairings of character %s: %w", characterID, err)
	}

	return nil
}

func (r *subscriptionDAO) MovePairingSubscriptions(ctx context.Context, s spec.CharacterMerge, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).MovePairingSubscriptions(ctx, sqlcgen.MovePairingSubscriptionsParams{TargetID: s.TargetID, SourceID: s.SourceID}); err != nil {
		return fmt.Errorf("move pairing subscriptions: %w", err)
	}

	return nil
}
