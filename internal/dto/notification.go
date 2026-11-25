package dto

import "github.com/google/uuid"

type (
	NotificationType string

	NotifyParams struct {
		RecipientID   uuid.UUID
		Type          NotificationType
		ReferenceID   uuid.UUID
		ReferenceType string
		ActorID       uuid.UUID
		HideActor     bool
		Message       string
		EmailActor    string
		EmailAction   string
		EmailTitle    string
		EmailQuote    []string
		EmailLink     string
	}

	NotificationResponse struct {
		ID            int              `json:"id"`
		Type          NotificationType `json:"type"`
		ReferenceID   uuid.UUID        `json:"reference_id"`
		ReferenceType string           `json:"reference_type"`
		Actor         UserResponse     `json:"actor"`
		Message       string           `json:"message,omitempty"`
		Read          bool             `json:"read"`
		CreatedAt     string           `json:"created_at"`
		Count         int              `json:"count"`
	}

	NotificationListResponse struct {
		Notifications []NotificationResponse `json:"notifications"`
		Total         int                    `json:"total"`
		Limit         int                    `json:"limit"`
		Offset        int                    `json:"offset"`
	}

	UnreadCountResponse struct {
		Count int `json:"count"`
	}
)

const (
	NotifMention             NotificationType = "mention"
	NotifCommentLiked        NotificationType = "comment_liked"
	NotifContentEdited       NotificationType = "content_edited"
	NotifFanficCommented     NotificationType = "fanfic_commented"
	NotifFanficCommentReply  NotificationType = "fanfic_comment_reply"
	NotifChapterCommented    NotificationType = "chapter_commented"
	NotifChapterCommentReply NotificationType = "chapter_comment_reply"
	NotifUniverseCommented   NotificationType = "universe_commented"
	NotifUniverseReply       NotificationType = "universe_comment_reply"
	NotifLoreCommented       NotificationType = "lore_commented"
	NotifLoreReply           NotificationType = "lore_comment_reply"
	NotifCharacterCommented  NotificationType = "character_commented"
	NotifCharacterReply      NotificationType = "character_comment_reply"
	NotifAnnouncementComment NotificationType = "announcement_commented"
	NotifAnnouncementReply   NotificationType = "announcement_comment_reply"
	NotifStoryInspired       NotificationType = "story_inspired"
	NotifChatMessage         NotificationType = "chat_message"
	NotifStoryRefiled        NotificationType = "story_refiled"
	NotifCharacterRemoved    NotificationType = "character_removed"
	NotifFanficCommentLiked  NotificationType = "fanfic_comment_liked"
	NotifStoryUpdated        NotificationType = "story_updated"
	NotifAuthorPosted        NotificationType = "author_posted"
	NotifSeriesUpdated       NotificationType = "series_updated"
	NotifFandomStory         NotificationType = "fandom_story"
	NotifUniverseStory       NotificationType = "universe_story"
	NotifUniverseLore        NotificationType = "universe_lore"
	NotifUniverseCharacter   NotificationType = "universe_character"
	NotifCharacterStory      NotificationType = "character_story"
	NotifPairingStory        NotificationType = "pairing_story"
	NotifReport              NotificationType = "report"
	NotifReportResolved      NotificationType = "report_resolved"
	NotifCharactersReady     NotificationType = "characters_ready"
	NotifSuggestionMade      NotificationType = "suggestion_made"
	NotifSuggestionDone      NotificationType = "suggestion_done"
	NotifSuggestionComment   NotificationType = "suggestion_commented"
	NotifSuggestionReply     NotificationType = "suggestion_comment_reply"
)
