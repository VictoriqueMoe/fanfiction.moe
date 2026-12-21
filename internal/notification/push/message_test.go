package push

import (
	"encoding/json"
	"testing"

	"fanfiction.moe/internal/dto"
	"fanfiction.moe/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessagesFor_TellGoogleOnlyTheKindTheNumberAndTheCount(t *testing.T) {
	// given
	reader := uuid.New()
	notification := model.Notification{
		ID:          7,
		UserID:      reader,
		Type:        dto.NotifStoryUpdated,
		ReferenceID: uuid.New(),
		Message:     "The Grey Wolf",
		Actor:       model.UserSummary{ID: uuid.New(), Username: "marginalia", DisplayName: "Marginalia"},
		Count:       2,
	}

	// when
	messages := messagesFor([]model.Notification{notification}, []model.PushInstallation{{ID: "phone", UserID: reader}})

	// then
	require.Len(t, messages, 1)
	sent, err := json.Marshal(messages[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{"fid":"phone","data":{"type":"story_updated","id":"7","count":"2"},"android":{"priority":"high"}}`, string(sent))
}

func TestMessagesFor_ReachesEveryPhoneOfEachPersonAndNobodyElses(t *testing.T) {
	// given
	first, second, phoneless := uuid.New(), uuid.New(), uuid.New()
	notifications := []model.Notification{{ID: 1, UserID: first}, {ID: 2, UserID: second}, {ID: 3, UserID: phoneless}}
	installations := []model.PushInstallation{{ID: "a", UserID: first}, {ID: "b", UserID: first}, {ID: "c", UserID: second}}

	// when
	messages := messagesFor(notifications, installations)

	// then
	got := map[string]string{}
	for _, message := range messages {
		got[message.Fid] = message.Data[dataID]
	}
	assert.Equal(t, map[string]string{"a": "1", "b": "1", "c": "2"}, got)
}
