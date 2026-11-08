package repository

import (
	"context"
	"database/sql"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	PendingCharacterRepository interface {
		dao.PendingCharacterDAO
		AttachIn(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) (int, error)
	}

	pendingCharacterRepository struct {
		dao.PendingCharacterDAO

		characters CharacterRepository
		fanfics    FanficRepository
		db         *sql.DB
	}
)

func NewPendingCharacterRepo(handle *sql.DB, d dao.PendingCharacterDAO, characters CharacterRepository, fanfics FanficRepository) PendingCharacterRepository {
	return &pendingCharacterRepository{PendingCharacterDAO: d, characters: characters, fanfics: fanfics, db: handle}
}

func (r *pendingCharacterRepository) AttachIn(ctx context.Context, categoryID uuid.UUID, tx ...*sql.Tx) (int, error) {
	attached := 0

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		pending, err := r.ListIn(ctx, categoryID, tx)
		if err != nil {
			return err
		}

		for _, character := range pending {
			id, err := r.characters.FindByName(ctx, spec.CharacterNameLookup{CategoryIDs: []uuid.UUID{categoryID}, Name: character.Name}, tx)
			if err != nil {
				return err
			}
			if id == uuid.Nil {
				continue
			}

			added, err := r.fanfics.AppendCharacter(ctx, spec.FanficCharacterAdd{FanficID: character.FanficID, CharacterID: id, PairingGroup: character.PairingGroup}, tx)
			if err != nil {
				return err
			}
			if !added {
				continue
			}

			if err := r.Delete(ctx, spec.PendingCharacterKey{FanficID: character.FanficID, Name: character.Name}, tx); err != nil {
				return err
			}
			attached++
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return attached, nil
}
