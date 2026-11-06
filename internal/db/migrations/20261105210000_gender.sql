-- +goose Up
ALTER TABLE users ADD COLUMN gender TEXT NOT NULL DEFAULT '';

ALTER TABLE users
    ALTER COLUMN pronoun_subject SET DEFAULT '',
    ALTER COLUMN pronoun_possessive SET DEFAULT '';

UPDATE users SET pronoun_subject = '', pronoun_possessive = ''
WHERE pronoun_subject = 'they' AND pronoun_possessive = 'their';

-- +goose Down
UPDATE users SET pronoun_subject = 'they', pronoun_possessive = 'their'
WHERE pronoun_subject = '' AND pronoun_possessive = '';

ALTER TABLE users
    ALTER COLUMN pronoun_subject SET DEFAULT 'they',
    ALTER COLUMN pronoun_possessive SET DEFAULT 'their';

ALTER TABLE users DROP COLUMN gender;
