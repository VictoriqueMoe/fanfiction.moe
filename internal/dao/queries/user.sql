-- name: CreateUser :one
WITH u AS (
    INSERT INTO users (username, email, password_hash, display_name, avatar_url, email_verified)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING id, username, password_hash, display_name, display_name_locked, created_at, bio, avatar_url, banner_url,
              pronoun_subject, pronoun_possessive, banned_at, banned_by, ban_reason,
              locked_at, locked_by, lock_reason, approved_at, approved_by, social_twitter, social_discord,
              social_tumblr, social_github, social_bluesky, website, banner_position,
              email, email_public, email_verified, verify_grace_until, email_notifications,
              default_profile_tab, theme
)
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM u
LEFT JOIN user_roles r ON r.user_id = u.id;

-- name: GetUserByID :one
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.id = $1;

-- name: GetUsersByIDs :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.id = ANY(string_to_array($1::text, ',')::uuid[]);

-- name: GetUserByUsername :one
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE LOWER(u.username) = LOWER($1);

-- name: GetUsersByUsernames :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE LOWER(u.username) = ANY(string_to_array($1::text, ','));

-- name: ListUsers :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE ($1::text = '' OR u.username ILIKE $2::text OR u.display_name ILIKE $2::text)
ORDER BY u.created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountUsersFiltered :one
SELECT COUNT(*) FROM users u
WHERE ($1::text = '' OR u.username ILIKE $2::text OR u.display_name ILIKE $2::text);

-- name: ListPublicUsers :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.banned_at IS NULL
ORDER BY LOWER(u.display_name);

-- name: SearchUsersByName :many
SELECT u.id, u.username, u.password_hash, u.display_name, u.display_name_locked, u.created_at, u.bio, u.avatar_url,
       u.banner_url, u.pronoun_subject, u.pronoun_possessive,
       u.banned_at, u.banned_by, u.ban_reason, u.locked_at, u.locked_by, u.lock_reason, u.approved_at, u.approved_by,
       u.social_twitter, u.social_discord, u.social_tumblr, u.social_github, u.social_bluesky,
       u.website, u.banner_position, u.email, u.email_public, u.email_verified, u.verify_grace_until,
       u.email_notifications, u.default_profile_tab, u.theme,
       COALESCE(r.role, '')::text AS role
FROM users u
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE u.banned_at IS NULL AND (u.username ILIKE $1::text OR u.display_name ILIKE $1::text)
ORDER BY CASE WHEN u.username ILIKE $2::text THEN 0 ELSE 1 END, LOWER(u.display_name)
LIMIT $3;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CountUsersByUsername :one
SELECT COUNT(*) FROM users WHERE LOWER(username) = LOWER($1);

-- name: GetUserPasswordHash :one
SELECT password_hash FROM users WHERE id = $1;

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
    social_bluesky = $10, website = $11, email = $12, email_public = $13,
    email_notifications = $14, default_profile_tab = $15
WHERE id = $16;

-- name: UpdateUserAvatarURL :exec
UPDATE users SET avatar_url = $1 WHERE id = $2;

-- name: UpdateUserBannerURL :exec
UPDATE users SET banner_url = $1 WHERE id = $2;

-- name: UpdateUserAppearance :exec
UPDATE users SET theme = $1 WHERE id = $2;

-- name: BanUser :exec
UPDATE users SET banned_at = NOW(), banned_by = $1, ban_reason = $2 WHERE id = $3;

-- name: UnbanUser :exec
UPDATE users SET banned_at = NULL, banned_by = NULL, ban_reason = '' WHERE id = $1;

-- name: GetUserBannedAt :one
SELECT banned_at FROM users WHERE id = $1;

-- name: LockUser :exec
UPDATE users SET locked_at = NOW(), locked_by = $1, lock_reason = $2 WHERE id = $3;

-- name: UnlockUser :exec
UPDATE users SET locked_at = NULL, locked_by = NULL, lock_reason = '' WHERE id = $1;

-- name: GetUserLockedAt :one
SELECT locked_at FROM users WHERE id = $1;

-- name: ApproveUser :exec
UPDATE users SET approved_at = NOW(), approved_by = $1 WHERE id = $2;

-- name: UnapproveUser :exec
UPDATE users SET approved_at = NULL, approved_by = NULL WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
