package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao"
	"fanfiction.moe/internal/db"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

type (
	ChatRepository interface {
		dao.ChatDAO
		CreateDMRoomAtomic(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoomRow, error)
		InsertMessageAndMarkRead(ctx context.Context, s spec.NewChatMessage, tx ...*sql.Tx) (*model.ChatMessageRow, error)
		DeleteMessageWithMedia(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) ([]string, error)
		DeleteRoomWithMessages(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]string, error)
	}

	chatRepository struct {
		dao.ChatDAO

		db *sql.DB
	}
)

func NewChatRepo(handle *sql.DB, d dao.ChatDAO) ChatRepository {
	return &chatRepository{ChatDAO: d, db: handle}
}

func (r *chatRepository) DeleteRoomWithMessages(ctx context.Context, roomID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	var paths []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		mediaURLs, err := r.ListRoomMediaURLs(ctx, roomID, tx)
		if err != nil {
			return fmt.Errorf("list room media urls: %w", err)
		}

		paths = mediaURLs

		if err := r.DeleteMessages(ctx, roomID, tx); err != nil {
			return fmt.Errorf("delete messages: %w", err)
		}

		if err := r.DeleteRoom(ctx, roomID, tx); err != nil {
			return fmt.Errorf("delete room: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}

func (r *chatRepository) DeleteMessageWithMedia(ctx context.Context, messageID uuid.UUID, tx ...*sql.Tx) ([]string, error) {
	var paths []string

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		var err error

		paths, err = r.ListMessageMediaURLs(ctx, messageID, tx)
		if err != nil {
			return fmt.Errorf("list message media urls: %w", err)
		}

		if err := r.DeleteMessage(ctx, messageID, tx); err != nil {
			return fmt.Errorf("delete message: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}

func (r *chatRepository) CreateDMRoomAtomic(ctx context.Context, s spec.ChatDMPair, tx ...*sql.Tx) (*model.ChatRoomRow, error) {
	var result *model.ChatRoomRow

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		rejoin := func(room *model.ChatRoomRow) error {
			if err := r.RejoinDMMembers(ctx, spec.ChatDMMembers{RoomID: room.ID, UserA: s.UserA, UserB: s.UserB}, tx); err != nil {
				return err
			}

			result = room

			return nil
		}

		existing, err := r.FindDMRoomByPair(ctx, s, tx)
		if err != nil {
			return err
		}
		if existing != nil {
			return rejoin(existing)
		}

		created, err := r.CreateDMRoom(ctx, s, tx)
		if err != nil {
			return err
		}

		if created == nil {
			winner, err := r.FindDMRoomByPair(ctx, s, tx)
			if err != nil {
				return err
			}
			if winner == nil {
				return fmt.Errorf("create dm room: a concurrent create won the pair %s/%s but its room is gone", s.UserA, s.UserB)
			}

			return rejoin(winner)
		}

		if err := r.AddDMMembers(ctx, spec.ChatDMMembers{RoomID: created.ID, UserA: s.UserA, UserB: s.UserB}, tx); err != nil {
			return err
		}

		result = created

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *chatRepository) InsertMessageAndMarkRead(ctx context.Context, s spec.NewChatMessage, tx ...*sql.Tx) (*model.ChatMessageRow, error) {
	var result *model.ChatMessageRow

	err := db.WithTx(ctx, r.db, tx, func(tx *sql.Tx) error {
		msg, err := r.InsertMessageRow(ctx, s, tx)
		if err != nil {
			return err
		}

		if err := r.TouchRoomActivity(ctx, s.RoomID, tx); err != nil {
			return err
		}

		if err := r.MarkRoomRead(ctx, spec.ChatMemberRef{RoomID: s.RoomID, UserID: s.SenderID}, tx); err != nil {
			return fmt.Errorf("mark sender read: %w", err)
		}

		result = msg

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}
