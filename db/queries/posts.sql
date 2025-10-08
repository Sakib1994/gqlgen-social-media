-- name: CreatePost :one
INSERT INTO posts (author_id, content) VALUES (?, ?) RETURNING id, content, author_id, created_at;

-- name: GetPostByID :one
SELECT id, author_id, content, created_at FROM posts WHERE id = ?;

-- name: ListPostsByAuthor :many
SELECT p.id, p.author_id, p.content, p.created_at
FROM posts p
JOIN users u ON p.author_id = u.id
WHERE u.id = ?
ORDER BY p.created_at DESC;

-- name: ListPostsForFollowers :many
SELECT DISTINCT p.id, p.author_id, p.content, p.created_at
FROM posts p
JOIN follows f ON p.author_id = f.followee_id
JOIN users u ON f.follower_id = u.id
WHERE u.id = ?
ORDER BY p.created_at DESC;