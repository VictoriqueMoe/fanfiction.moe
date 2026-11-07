package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	PendingCharacterDAO interface {
		Add(ctx context.Context, s spec.PendingCharacter, tx ...*sql.Tx) error
		ListIn(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.PendingCharacterRow, error)
		ListOfFanfic(ctx context.Context, s spec.PendingCharacterOwner, tx ...*sql.Tx) ([]string, error)
		Delete(ctx context.Context, s spec.PendingCharacterKey, tx ...*sql.Tx) error
		DeleteOfFanfic(ctx context.Context, s spec.PendingCharacterOwner, tx ...*sql.Tx) (int, error)
		AddToFanfic(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error)
	}

	pendingCharacterDAO struct {
		db *sql.DB
	}
)

func nullSmallInt(value *int) sql.NullInt16 {
	if value == nil {
		return sql.NullInt16{}
	}

	return sql.NullInt16{Int16: int16(*value), Valid: true}
}

func (r *pendingCharacterDAO) Add(ctx context.Context, s spec.PendingCharacter, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).AddPendingCharacter(ctx, sqlcgen.AddPendingCharacterParams{
		FanficID:     s.FanficID,
		CategoryID:   s.CategoryID,
		Name:         s.Name,
		PairingGroup: nullSmallInt(s.PairingGroup),
	}); err != nil {
		return fmt.Errorf("add pending character %q: %w", s.Name, err)
	}

	return nil
}

func (r *pendingCharacterDAO) ListIn(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) ([]model.PendingCharacterRow, error) {
	rows, err := genQueries(r.db, tx).ListPendingCharactersIn(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("list pending characters: %w", err)
	}

	pending := make([]model.PendingCharacterRow, 0, len(rows))
	for _, row := range rows {
		character := model.PendingCharacterRow{FanficID: row.FanficID, Name: row.Name}
		if row.PairingGroup.Valid {
			character.PairingGroup = new(int(row.PairingGroup.Int16))
		}
		pending = append(pending, character)
	}

	return pending, nil
}

func (r *pendingCharacterDAO) ListOfFanfic(ctx context.Context, s spec.PendingCharacterOwner, tx ...*sql.Tx) ([]string, error) {
	names, err := genQueries(r.db, tx).ListPendingCharactersOfFanfic(ctx, sqlcgen.ListPendingCharactersOfFanficParams{FanficID: s.FanficID, OwnerID: s.OwnerID})
	if err != nil {
		return nil, fmt.Errorf("list pending characters of story: %w", err)
	}

	return names, nil
}

func (r *pendingCharacterDAO) Delete(ctx context.Context, s spec.PendingCharacterKey, tx ...*sql.Tx) error {
	if err := genQueries(r.db, tx).DeletePendingCharacter(ctx, sqlcgen.DeletePendingCharacterParams{FanficID: s.FanficID, Name: s.Name}); err != nil {
		return fmt.Errorf("delete pending character: %w", err)
	}

	return nil
}

func (r *pendingCharacterDAO) DeleteOfFanfic(ctx context.Context, s spec.PendingCharacterOwner, tx ...*sql.Tx) (int, error) {
	deleted, err := genQueries(r.db, tx).DeletePendingCharactersOfFanfic(ctx, sqlcgen.DeletePendingCharactersOfFanficParams{FanficID: s.FanficID, OwnerID: s.OwnerID})
	if err != nil {
		return 0, fmt.Errorf("delete pending characters of story: %w", err)
	}

	return int(deleted), nil
}

func (r *pendingCharacterDAO) AddToFanfic(ctx context.Context, s spec.FanficCharacterAdd, tx ...*sql.Tx) (bool, error) {
	added, err := genQueries(r.db, tx).AddFanficCharacterFromPending(ctx, sqlcgen.AddFanficCharacterFromPendingParams{
		FanficID:     s.FanficID,
		CharacterID:  s.CharacterID,
		PairingGroup: nullSmallInt(s.PairingGroup),
	})
	if err != nil {
		return false, fmt.Errorf("add pending character to story: %w", err)
	}

	return added > 0, nil
}
