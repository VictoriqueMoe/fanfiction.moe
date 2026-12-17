package push

import (
	"strconv"

	"fanfiction.moe/internal/model"

	"firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
)

const (
	dataType  = "type"
	dataID    = "id"
	dataCount = "count"

	highPriority = "high"
)

func messagesFor(notifications []model.Notification, installations []model.PushInstallation) []*messaging.Message {
	phones := make(map[uuid.UUID][]string, len(installations))
	for _, installation := range installations {
		phones[installation.UserID] = append(phones[installation.UserID], installation.ID)
	}

	messages := make([]*messaging.Message, 0, len(installations))
	for _, notification := range notifications {
		for _, phone := range phones[notification.UserID] {
			messages = append(messages, &messaging.Message{
				Fid: phone,
				Data: map[string]string{
					dataType:  string(notification.Type),
					dataID:    strconv.Itoa(notification.ID),
					dataCount: strconv.Itoa(notification.Count),
				},
				Android: &messaging.AndroidConfig{Priority: highPriority},
			})
		}
	}

	return messages
}
