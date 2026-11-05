-- +goose Up
ALTER TABLE fanfic_categories
    DROP CONSTRAINT fanfic_categories_category_id_fkey,
    ADD CONSTRAINT fanfic_categories_category_id_fkey FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE;

ALTER TABLE fanfic_characters
    DROP CONSTRAINT fanfic_characters_character_id_fkey,
    ADD CONSTRAINT fanfic_characters_character_id_fkey FOREIGN KEY (character_id) REFERENCES characters(id) ON DELETE CASCADE;

ALTER TABLE characters
    DROP CONSTRAINT characters_owner_id_fkey,
    ADD CONSTRAINT characters_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE notifications
    DROP CONSTRAINT notifications_actor_id_fkey,
    ADD CONSTRAINT notifications_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE reports
    DROP CONSTRAINT reports_subject_id_fkey,
    ADD CONSTRAINT reports_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES users(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE reports
    DROP CONSTRAINT reports_subject_id_fkey,
    ADD CONSTRAINT reports_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE notifications
    DROP CONSTRAINT notifications_actor_id_fkey,
    ADD CONSTRAINT notifications_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE characters
    DROP CONSTRAINT characters_owner_id_fkey,
    ADD CONSTRAINT characters_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE fanfic_characters
    DROP CONSTRAINT fanfic_characters_character_id_fkey,
    ADD CONSTRAINT fanfic_characters_character_id_fkey FOREIGN KEY (character_id) REFERENCES characters(id);

ALTER TABLE fanfic_categories
    DROP CONSTRAINT fanfic_categories_category_id_fkey,
    ADD CONSTRAINT fanfic_categories_category_id_fkey FOREIGN KEY (category_id) REFERENCES categories(id);
