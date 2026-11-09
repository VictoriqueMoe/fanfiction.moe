-- +goose Up
CREATE INDEX idx_fanfics_cover_image_url ON fanfics (cover_image_url) WHERE cover_image_url <> '';
CREATE INDEX idx_fanfics_cover_thumbnail_url ON fanfics (cover_thumbnail_url) WHERE cover_thumbnail_url <> '';
CREATE INDEX idx_fanfic_comment_media_media_url ON fanfic_comment_media (media_url);
CREATE INDEX idx_fanfic_comment_media_thumbnail_url ON fanfic_comment_media (thumbnail_url) WHERE thumbnail_url <> '';
CREATE INDEX idx_fanfic_chapter_comment_media_media_url ON fanfic_chapter_comment_media (media_url);
CREATE INDEX idx_fanfic_chapter_comment_media_thumbnail_url ON fanfic_chapter_comment_media (thumbnail_url) WHERE thumbnail_url <> '';
CREATE INDEX idx_chat_message_media_media_url ON chat_message_media (media_url);
CREATE INDEX idx_chat_message_media_thumbnail_url ON chat_message_media (thumbnail_url) WHERE thumbnail_url <> '';

-- +goose Down
DROP INDEX idx_chat_message_media_thumbnail_url;
DROP INDEX idx_chat_message_media_media_url;
DROP INDEX idx_fanfic_chapter_comment_media_thumbnail_url;
DROP INDEX idx_fanfic_chapter_comment_media_media_url;
DROP INDEX idx_fanfic_comment_media_thumbnail_url;
DROP INDEX idx_fanfic_comment_media_media_url;
DROP INDEX idx_fanfics_cover_thumbnail_url;
DROP INDEX idx_fanfics_cover_image_url;
