package dto

import (
	"github.com/google/uuid"
)

type (
	SubscriptionResponse struct {
		Kind      string    `json:"kind"`
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Username  string    `json:"username,omitempty"`
		CreatedAt string    `json:"created_at"`
	}

	SubscriptionListResponse struct {
		Subscriptions []SubscriptionResponse `json:"subscriptions"`
		Counts        map[string]int         `json:"counts"`
		Total         int                    `json:"total"`
		HiddenCount   int                    `json:"hidden_count"`
		Limit         int                    `json:"limit"`
		Offset        int                    `json:"offset"`
	}

	SubscriptionStateResponse struct {
		Subscribed bool `json:"subscribed"`
	}

	FollowPairingRequest struct {
		Kind string `json:"kind"`
	}
)
