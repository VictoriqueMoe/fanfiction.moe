package viewhash

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"fanfiction.moe/internal/cache"
)

const (
	keyBytes  = 32
	hashBytes = 16
	dayLayout = "2006-01-02"
)

type (
	Hasher struct {
		cache *cache.Manager
		now   func() time.Time
	}
)

func New(c *cache.Manager) *Hasher {
	return &Hasher{cache: c, now: time.Now}
}

func (h *Hasher) Hash(ctx context.Context, identity string) (string, error) {
	key, err := h.dailyKey(ctx)
	if err != nil {
		return "", err
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(identity))

	return hex.EncodeToString(mac.Sum(nil)[:hashBytes]), nil
}

func (h *Hasher) dailyKey(ctx context.Context) ([]byte, error) {
	name := cache.ViewHashKey.Key(h.now().UTC().Format(dayLayout))

	existing, err := h.cache.Get[[]byte](ctx, name)
	if err == nil && len(existing) == keyBytes {
		return existing, nil
	}

	fresh := make([]byte, keyBytes)
	if _, err := rand.Read(fresh); err != nil {
		return nil, fmt.Errorf("draw a view hash key: %w", err)
	}

	if err := h.cache.Set(ctx, name, fresh); err != nil {
		return nil, fmt.Errorf("store the view hash key: %w", err)
	}

	return fresh, nil
}
