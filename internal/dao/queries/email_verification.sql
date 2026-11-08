-- name: CreateEmailVerificationToken :exec
INSERT INTO email_verification_tokens (token_hash, user_id, pending_email, expires_at) VALUES ($1, $2, $3, $4);

-- name: GetEmailVerificationByTokenHash :one
SELECT t.token_hash, t.user_id, t.pending_email, t.expires_at, t.used_at, t.created_at, u.email AS current_email
FROM email_verification_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = $1;

-- name: MarkEmailVerificationUsed :exec
UPDATE email_verification_tokens SET used_at = NOW() WHERE token_hash = $1;

-- name: DeleteUnusedEmailVerificationsForUser :exec
DELETE FROM email_verification_tokens WHERE user_id = $1 AND used_at IS NULL;

-- name: DeletePendingEmailChangesForUser :exec
DELETE FROM email_verification_tokens WHERE user_id = $1 AND used_at IS NULL AND pending_email IS NOT NULL;

-- name: DeleteExpiredEmailVerifications :execrows
DELETE FROM email_verification_tokens WHERE expires_at < $1;
