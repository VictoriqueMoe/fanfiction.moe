-- +goose Up
DELETE FROM fanfic_comment_media WHERE media_type = 'video';
DELETE FROM fanfic_chapter_comment_media WHERE media_type = 'video';
DELETE FROM universe_comment_media WHERE media_type = 'video';
DELETE FROM lore_page_comment_media WHERE media_type = 'video';
DELETE FROM character_comment_media WHERE media_type = 'video';
DELETE FROM chat_message_media WHERE media_type = 'video';

DROP INDEX idx_fanfic_comment_media_thumbnail_url;
DROP INDEX idx_fanfic_chapter_comment_media_thumbnail_url;
DROP INDEX idx_chat_message_media_thumbnail_url;

ALTER TABLE fanfic_comment_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;
ALTER TABLE fanfic_chapter_comment_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;
ALTER TABLE universe_comment_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;
ALTER TABLE lore_page_comment_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;
ALTER TABLE character_comment_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;
ALTER TABLE chat_message_media DROP COLUMN media_type, DROP COLUMN thumbnail_url;

DELETE FROM site_settings WHERE key = 'max_video_size';

-- +goose Down
ALTER TABLE chat_message_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';
ALTER TABLE character_comment_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';
ALTER TABLE lore_page_comment_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';
ALTER TABLE universe_comment_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';
ALTER TABLE fanfic_chapter_comment_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';
ALTER TABLE fanfic_comment_media ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image', ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT '';

CREATE INDEX idx_chat_message_media_thumbnail_url ON chat_message_media (thumbnail_url) WHERE thumbnail_url <> '';
CREATE INDEX idx_fanfic_chapter_comment_media_thumbnail_url ON fanfic_chapter_comment_media (thumbnail_url) WHERE thumbnail_url <> '';
CREATE INDEX idx_fanfic_comment_media_thumbnail_url ON fanfic_comment_media (thumbnail_url) WHERE thumbnail_url <> '';
