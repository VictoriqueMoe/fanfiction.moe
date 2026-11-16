-- +goose Up
UPDATE fanfic_chapters
SET body = regexp_replace(
        regexp_replace(body, '<img([^>]*)\ssrc="(https?://[^"]*)"([^>]*)>', '<img data-picture-waiting="\2"\1\3>', 'g'),
        '<img([^>]*)\ssrc="(?!/uploads/story-images/)[^"]*"([^>]*)>', '<img data-picture-waiting=""\1\2>', 'g')
WHERE body LIKE '%<img%';

UPDATE fanfic_chapters
SET waiting_pictures = (length(body) - length(replace(body, 'data-picture-waiting', ''))) / length('data-picture-waiting')
WHERE body LIKE '%data-picture-waiting%';

-- +goose Down
