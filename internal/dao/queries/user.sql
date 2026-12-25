-- name: CreateUser :one
WITH u AS (
    INSERT INTO users (username, email, password_hash, display_name, avatar_url, email_verified)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING id, username, password_hash, display_name, display_name_locked, created_at, bio, avatar_url, banner_url,
              gender, pronoun_subject, pronoun_possessive, banned_at, banned_by, ban_reason,
              locked_at, locked_by, lock_reason, social_twitter, social_discord,
              social_tumblr, social_github, social_bluesky, social_fediverse, website, banner_position,
              email, email_public, email_verified, verify_grace_until, email_notifications,
              default_profile_tab, theme, dms_from, hide_mature, dob, dob_public, allow_kudos, notification_popups,
              default_language, story_languages
)
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM u
LEFT JOIN user_roles r ON r.user_id = u.id;

-- name: GetUserByID :one
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.id = $1;

-- name: GetUsersByIDs :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.id = ANY(string_to_array($1::text, ',')::uuid[]);

-- name: GetUserByUsername :one
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE LOWER(u.username) = LOWER($1);

-- name: GetUsersByUsernames :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE LOWER(u.username) = ANY(string_to_array($1::text, ','));

-- name: ListUsers :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
ORDER BY u.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListPublicUsers :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.gender, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky, u.social_fediverse,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme, u.dms_from, u.hide_mature, u.dob, u.dob_public, u.allow_kudos, u.notification_popups,
       u.default_language, u.story_languages,
       COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       granted_permissions(r.role)::text[] AS role_permissions
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.banned_at IS NULL
ORDER BY LOWER(u.display_name);

-- name: CountUsers :one
SELECT COALESCE((SELECT total FROM row_counts WHERE name = 'users:'), 0)::bigint;

-- name: CountUsersByUsername :one
SELECT COUNT(*) FROM users WHERE LOWER(username) = LOWER($1);

-- name: SetUserPasswordHash :exec
UPDATE users SET password_hash = $1 WHERE id = $2;

-- name: SetUserEmail :exec
UPDATE users SET email = $1, email_verified = FALSE WHERE id = $2;

-- name: SetUserDisplayName :exec
UPDATE users SET display_name = $1 WHERE id = $2;

-- name: SetUserDisplayNameLocked :exec
UPDATE users SET display_name_locked = $1 WHERE id = $2;

-- name: MarkUserEmailVerified :exec
UPDATE users SET email_verified = TRUE WHERE id = $1;

-- name: MarkUserEmailUnverified :exec
UPDATE users SET email_verified = FALSE WHERE id = $1;

-- name: UserEmailInUse :one
SELECT EXISTS(SELECT 1 FROM users u WHERE LOWER(u.email) = LOWER($1) AND u.email <> '' AND u.id <> $2) AS in_use;

-- name: UpdateUserProfile :exec
UPDATE users SET display_name = $1, bio = $2, banner_position = $3,
    pronoun_subject = $4, pronoun_possessive = $5,
    social_twitter = $6, social_discord = $7, social_tumblr = $8, social_github = $9,
    social_bluesky = $10, website = $11, email_public = $12,
    email_notifications = $13, default_profile_tab = $14, dms_from = $15, gender = $16, hide_mature = $17,
    dob = $18, dob_public = $19, allow_kudos = $20, notification_popups = $21,
    default_language = $22, story_languages = $23, social_fediverse = $24
WHERE id = $25;

-- name: GetUserProfileByUsername :one
SELECT sqlc.embed(u), COALESCE(r.role, '')::text AS role,
    (SELECT COUNT(*) FROM fanfics f
     WHERE f.user_id = u.id
       AND (NOT f.anonymous OR f.user_id = sqlc.arg(viewer_id)::uuid)
       AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
       AND story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid)
       AND reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS story_count,
    (SELECT COUNT(*) FROM series s
     WHERE s.user_id = u.id
       AND (s.user_id = sqlc.arg(viewer_id)::uuid
            OR EXISTS (SELECT 1 FROM series_fanfics sf JOIN fanfics f ON f.id = sf.fanfic_id
                       WHERE sf.series_id = s.id
                         AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
                         AND story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid))))::int AS series_count,
    (SELECT COUNT(*) FROM bookmarks b
     JOIN fanfics f ON f.id = b.fanfic_id
     WHERE b.user_id = u.id
       AND (b.user_id = sqlc.arg(viewer_id)::uuid OR NOT b.is_private)
       AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
       AND (b.user_id = sqlc.arg(viewer_id)::uuid OR story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid))
       AND reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, '{}'::text[]))::int AS bookmark_count,
    (SELECT COUNT(*) FROM universes un WHERE un.owner_id = u.id AND un.deleted_at IS NULL)::int AS universe_count,
    COALESCE((SELECT fc.follower_count FROM user_follower_counts fc WHERE fc.user_id = u.id), 0)::int AS follower_count
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE LOWER(u.username) = LOWER(sqlc.arg(username));

-- name: GetUserAdminDetail :one
SELECT sqlc.embed(u), COALESCE(r.role, '')::text AS role,
       banning.id AS banning_user_id,
       COALESCE(banning.username, '')::text AS banning_username,
       COALESCE(banning.display_name, '')::text AS banning_display_name,
       COALESCE(banning.avatar_url, '')::text AS banning_avatar_url,
       banning.created_at AS banning_created_at,
       banning.banned_at AS banning_banned_at,
       COALESCE(banning.ban_reason, '')::text AS banning_ban_reason,
       banning.locked_at AS banning_locked_at,
       COALESCE(banning.lock_reason, '')::text AS banning_lock_reason,
       COALESCE(banning_role.role, '')::text AS banning_role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
LEFT JOIN users banning ON banning.id = u.banned_by
LEFT JOIN user_roles banning_role ON banning_role.user_id = banning.id
WHERE u.id = $1;

-- name: UpdateUserAvatarURL :exec
UPDATE users SET avatar_url = $1 WHERE id = $2;

-- name: UpdateUserBannerURL :exec
UPDATE users SET banner_url = $1 WHERE id = $2;

-- name: UpdateUserAppearance :exec
UPDATE users SET theme = $1 WHERE id = $2;

-- name: SetUserSettings :exec
INSERT INTO user_settings (user_id, settings) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET settings = user_settings.settings || EXCLUDED.settings, updated_at = NOW();

-- name: BanUser :exec
UPDATE users SET banned_at = NOW(), banned_by = $1, ban_reason = $2 WHERE id = $3;

-- name: UnbanUser :exec
UPDATE users SET banned_at = NULL, banned_by = NULL, ban_reason = '' WHERE id = $1;

-- name: LockUser :exec
UPDATE users SET locked_at = NOW(), locked_by = $1, lock_reason = $2 WHERE id = $3;

-- name: UnlockUser :exec
UPDATE users SET locked_at = NULL, locked_by = NULL, lock_reason = '' WHERE id = $1;

-- name: GetUserLockedAt :one
SELECT locked_at FROM users WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
