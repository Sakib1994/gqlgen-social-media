-- name: CreateLike :exec
INSERT INTO likes (user_id, post_id) VALUES (?, ?);

-- name: DeleteLike :exec
DELETE FROM likes WHERE user_id = ? AND post_id = ?;

-- name: CountLikesForPost :one
SELECT COUNT(*) FROM likes WHERE post_id = ?;

-- name: IsLikedByUser :one
SELECT 1 FROM likes WHERE user_id = ? AND post_id = ? LIMIT 1;