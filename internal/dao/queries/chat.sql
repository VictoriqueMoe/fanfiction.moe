-- name: CreateChatDMRoom :one
INSERT INTO chat_rooms (created_by, dm_pair_key)
VALUES ($1, $2)
ON CONFLICT (dm_pair_key) DO NOTHING
RETURNING id, created_by, created_at, last_message_at;

-- name: FindChatDMRoomByPair :one
SELECT id, created_by, created_at, last_message_at
FROM chat_rooms
WHERE dm_pair_key = $1;

-- name: GetChatDMRoom :one
SELECT cr.id, cr.created_by, cr.created_at, cr.last_message_at,
       m.last_read_at, (m.user_id IS NOT NULL)::boolean AS is_member,
       other.user_id AS other_user_id, other.last_read_at AS other_last_read_at,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', u.id, 'Username', u.username, 'DisplayName', u.display_name, 'AvatarURL', u.avatar_url,
                            'Role', COALESCE(ur.role, '')::text,
                            'CreatedAt', to_char(u.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
                            'BannedAt', to_char(u.banned_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
                        ) ORDER BY (u.id = sqlc.arg(viewer_id)) DESC)
                 FROM users u
                 LEFT JOIN user_roles ur ON ur.user_id = u.id
                 WHERE u.id = sqlc.arg(viewer_id) OR u.id = other.user_id), '[]')::json AS members
FROM chat_rooms cr
JOIN chat_room_members m ON cr.id = m.room_id AND m.user_id = sqlc.arg(viewer_id) AND m.left_at IS NULL
LEFT JOIN chat_room_members other ON cr.id = other.room_id AND other.user_id <> sqlc.arg(viewer_id)
WHERE cr.dm_pair_key = sqlc.arg(dm_pair_key);

-- name: DeleteChatRoom :exec
DELETE FROM chat_rooms WHERE id = $1;

-- name: GetChatRoomByID :one
SELECT cr.id, cr.created_by, cr.created_at, cr.last_message_at,
       m.last_read_at, (m.user_id IS NOT NULL)::boolean AS is_member,
       other.user_id AS other_user_id, other.last_read_at AS other_last_read_at,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', u.id, 'Username', u.username, 'DisplayName', u.display_name, 'AvatarURL', u.avatar_url,
                            'Role', COALESCE(ur.role, '')::text,
                            'CreatedAt', to_char(u.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
                            'BannedAt', to_char(u.banned_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
                        ) ORDER BY (u.id = sqlc.arg(viewer_id)) DESC)
                 FROM users u
                 LEFT JOIN user_roles ur ON ur.user_id = u.id
                 WHERE u.id = sqlc.arg(viewer_id) OR u.id = other.user_id), '[]')::json AS members
FROM chat_rooms cr
LEFT JOIN chat_room_members m ON cr.id = m.room_id AND m.user_id = sqlc.arg(viewer_id) AND m.left_at IS NULL
LEFT JOIN chat_room_members other ON cr.id = other.room_id AND other.user_id <> sqlc.arg(viewer_id)
WHERE cr.id = sqlc.arg(room_id);

-- name: ListChatRoomsByUser :many
SELECT cr.id, cr.created_by, cr.created_at, cr.last_message_at,
       m.last_read_at, TRUE AS is_member,
       other.user_id AS other_user_id, other.last_read_at AS other_last_read_at
FROM chat_rooms cr
JOIN chat_room_members m ON cr.id = m.room_id AND m.user_id = $1 AND m.left_at IS NULL
LEFT JOIN chat_room_members other ON cr.id = other.room_id AND other.user_id <> $1
ORDER BY COALESCE(cr.last_message_at, cr.created_at) DESC;

-- name: TouchChatRoomActivity :exec
UPDATE chat_rooms SET last_message_at = NOW() WHERE id = $1;

-- name: CountUnreadChatDMRoomsForUser :one
SELECT COUNT(*) FROM chat_rooms cr
JOIN chat_room_members m ON cr.id = m.room_id AND m.user_id = $1 AND m.left_at IS NULL
WHERE cr.last_message_at IS NOT NULL
  AND (m.last_read_at IS NULL OR cr.last_message_at > m.last_read_at);

-- name: AddChatDMMembers :exec
INSERT INTO chat_room_members (room_id, user_id) VALUES ($1, $2), ($1, $3);

-- name: RejoinChatDMMembers :exec
INSERT INTO chat_room_members (room_id, user_id) VALUES ($1, $2), ($1, $3)
ON CONFLICT (room_id, user_id) DO UPDATE SET left_at = NULL, joined_at = NOW()
WHERE chat_room_members.left_at IS NOT NULL;

-- name: RemoveChatRoomMember :exec
UPDATE chat_room_members SET left_at = NOW() WHERE room_id = $1 AND user_id = $2 AND left_at IS NULL;

-- name: CountChatRoomMembers :one
SELECT COUNT(*) FROM chat_room_members WHERE room_id = $1 AND left_at IS NULL;

-- name: IsChatRoomMember :one
SELECT COUNT(*) FROM chat_room_members WHERE room_id = $1 AND user_id = $2 AND left_at IS NULL;

-- name: GetChatRoomMemberIDs :many
SELECT user_id FROM chat_room_members WHERE room_id = $1 AND left_at IS NULL;

-- name: MarkChatRoomRead :exec
UPDATE chat_room_members SET last_read_at = NOW() WHERE room_id = $1 AND user_id = $2 AND left_at IS NULL;

-- name: InsertChatMessage :one
WITH ins AS (
    INSERT INTO chat_messages (room_id, sender_id, body, reply_to_id, client_nonce)
    VALUES ($1, $2, $3, $4, $5)
    ON CONFLICT (sender_id, client_nonce) WHERE client_nonce IS NOT NULL DO NOTHING
    RETURNING id, room_id, sender_id, body, reply_to_id, edited_at, created_at, client_nonce
)
SELECT cm.id, cm.room_id, cm.sender_id, u.username, u.display_name, u.avatar_url,
       COALESCE(ur.role, '')::text AS sender_role,
       cm.body, cm.created_at, cm.reply_to_id,
       parent.sender_id AS reply_to_sender_id,
       pu.display_name AS reply_display_name,
       pu.username AS reply_username,
       parent.body AS reply_to_body,
       cm.edited_at, cm.client_nonce
FROM ins cm
JOIN users u ON cm.sender_id = u.id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN chat_messages parent ON cm.reply_to_id = parent.id
LEFT JOIN users pu ON parent.sender_id = pu.id;

-- name: ListChatRoomMessagesBefore :many
SELECT sub.id, sub.room_id, sub.sender_id, sub.username, sub.display_name, sub.avatar_url,
       sub.sender_role, sub.body, sub.created_at, sub.reply_to_id,
       sub.reply_to_sender_id, sub.reply_display_name, sub.reply_username, sub.reply_to_body,
       sub.edited_at, sub.client_nonce
FROM (
    SELECT cm.id, cm.room_id, cm.sender_id, u.username, u.display_name, u.avatar_url,
           COALESCE(ur.role, '')::text AS sender_role,
           cm.body, cm.created_at, cm.reply_to_id,
           parent.sender_id AS reply_to_sender_id,
           pu.display_name AS reply_display_name,
           pu.username AS reply_username,
           parent.body AS reply_to_body,
           cm.edited_at, cm.client_nonce
    FROM chat_messages cm
    JOIN users u ON cm.sender_id = u.id
    LEFT JOIN user_roles ur ON ur.user_id = u.id
    LEFT JOIN chat_messages parent ON cm.reply_to_id = parent.id
    LEFT JOIN users pu ON parent.sender_id = pu.id
    WHERE cm.room_id = sqlc.arg(room_id) AND (
        cm.created_at < sqlc.arg(before_time)::timestamptz
        OR (sqlc.arg(before_id)::text != '' AND cm.created_at = sqlc.arg(before_time)::timestamptz AND cm.id::text < sqlc.arg(before_id)::text)
    )
      AND cm.created_at >= COALESCE(
          (SELECT m.joined_at FROM chat_room_members m WHERE m.room_id = sqlc.arg(room_id) AND m.user_id = sqlc.arg(viewer_id)),
          cm.created_at)
    ORDER BY cm.created_at DESC, cm.id DESC
    LIMIT sqlc.arg(row_limit)
) sub
ORDER BY sub.created_at ASC, sub.id ASC;

-- name: GetChatMediaRoom :one
SELECT m.room_id
FROM chat_message_media mm
JOIN chat_messages m ON m.id = mm.message_id
WHERE mm.media_url = sqlc.arg(url)::text
LIMIT 1;

-- name: GetChatMessageByID :one
SELECT cm.id, cm.room_id, cm.sender_id, u.username, u.display_name, u.avatar_url,
       COALESCE(ur.role, '')::text AS sender_role,
       cm.body, cm.created_at, cm.reply_to_id,
       parent.sender_id AS reply_to_sender_id,
       pu.display_name AS reply_display_name,
       pu.username AS reply_username,
       parent.body AS reply_to_body,
       cm.edited_at, cm.client_nonce,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', mm.id, 'TargetID', mm.message_id, 'MediaURL', mm.media_url,
                            'Filename', COALESCE(mm.filename, ''), 'SortOrder', mm.sort_order, 'IsSpoiler', mm.is_spoiler
                        ) ORDER BY mm.sort_order ASC, mm.id ASC)
                 FROM chat_message_media mm
                 WHERE mm.message_id = cm.id), '[]')::json AS media
FROM chat_messages cm
JOIN users u ON cm.sender_id = u.id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN chat_messages parent ON cm.reply_to_id = parent.id
LEFT JOIN users pu ON parent.sender_id = pu.id
WHERE cm.id = $1;

-- name: GetChatMessageBySenderNonce :one
SELECT cm.id, cm.room_id, cm.sender_id, u.username, u.display_name, u.avatar_url,
       COALESCE(ur.role, '')::text AS sender_role,
       cm.body, cm.created_at, cm.reply_to_id,
       parent.sender_id AS reply_to_sender_id,
       pu.display_name AS reply_display_name,
       pu.username AS reply_username,
       parent.body AS reply_to_body,
       cm.edited_at, cm.client_nonce,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', mm.id, 'TargetID', mm.message_id, 'MediaURL', mm.media_url,
                            'Filename', COALESCE(mm.filename, ''), 'SortOrder', mm.sort_order, 'IsSpoiler', mm.is_spoiler
                        ) ORDER BY mm.sort_order ASC, mm.id ASC)
                 FROM chat_message_media mm
                 WHERE mm.message_id = cm.id), '[]')::json AS media
FROM chat_messages cm
JOIN users u ON cm.sender_id = u.id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN chat_messages parent ON cm.reply_to_id = parent.id
LEFT JOIN users pu ON parent.sender_id = pu.id
WHERE cm.sender_id = sqlc.arg(sender_id) AND cm.client_nonce = sqlc.arg(client_nonce)::text;

-- name: DeleteChatRoomMessages :exec
DELETE FROM chat_messages WHERE room_id = $1;

-- name: DeleteChatMessage :exec
DELETE FROM chat_messages WHERE id = $1;

-- name: EditChatMessage :one
WITH upd AS (
    UPDATE chat_messages m SET body = $1, edited_at = NOW() WHERE m.id = $2
    RETURNING m.id, m.room_id, m.sender_id, m.body, m.reply_to_id, m.edited_at, m.created_at, m.client_nonce
)
SELECT cm.id, cm.room_id, cm.sender_id, u.username, u.display_name, u.avatar_url,
       COALESCE(ur.role, '')::text AS sender_role,
       cm.body, cm.created_at, cm.reply_to_id,
       parent.sender_id AS reply_to_sender_id,
       pu.display_name AS reply_display_name,
       pu.username AS reply_username,
       parent.body AS reply_to_body,
       cm.edited_at, cm.client_nonce,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', mm.id, 'TargetID', mm.message_id, 'MediaURL', mm.media_url,
                            'Filename', COALESCE(mm.filename, ''), 'SortOrder', mm.sort_order, 'IsSpoiler', mm.is_spoiler
                        ) ORDER BY mm.sort_order ASC, mm.id ASC)
                 FROM chat_message_media mm
                 WHERE mm.message_id = cm.id), '[]')::json AS media
FROM upd cm
JOIN users u ON cm.sender_id = u.id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN chat_messages parent ON cm.reply_to_id = parent.id
LEFT JOIN users pu ON parent.sender_id = pu.id;

-- name: AddChatMessageMedia :one
INSERT INTO chat_message_media (message_id, media_url, filename, sort_order, is_spoiler)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetChatMessageMediaBatch :many
SELECT id, message_id, media_url, COALESCE(filename, '')::text AS filename,
       sort_order, is_spoiler
FROM chat_message_media
WHERE message_id = ANY(string_to_array($1::text, ',')::uuid[])
ORDER BY sort_order ASC, id ASC;

-- name: ListChatRoomMediaURLs :many
SELECT cmm.media_url
FROM chat_message_media cmm
JOIN chat_messages cm ON cm.id = cmm.message_id
WHERE cm.room_id = $1;

-- name: ListChatMessageMediaURLs :many
SELECT media_url FROM chat_message_media WHERE message_id = $1;
