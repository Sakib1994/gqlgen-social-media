-- name: CreateFollow :exec
INSERT INTO follows (follower_id, followee_id) VALUES (?, ?);

-- name: DeleteFollow :exec
DELETE FROM follows WHERE follower_id = ? AND followee_id = ?;

-- name: ListFollowers :many
SELECT followee_id FROM follows WHERE follower_id = ?;

-- name: ListFollowing :many
SELECT followee_id FROM follows WHERE follower_id = ?;