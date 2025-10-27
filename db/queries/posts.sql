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

-- name: CursorListPostsForFollower :many
SELECT p.id, p.author_id, p.content, p.created_at,
       (SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id) AS likes_count,
       EXISTS(SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = ?) AS is_liked
FROM posts p
JOIN follows f ON f.followee_id = p.author_id
WHERE f.follower_id = ?
  AND p.created_at < ?
  AND p.id < ?
ORDER BY p.created_at DESC, p.id DESC
LIMIT ?

-- name: FirstPostsForFollowers :many
SELECT p.id, p.author_id, p.content, p.created_at,
       (SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id) AS likes_count,
       EXISTS(SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = ?) AS is_liked
FROM posts p
JOIN follows f ON f.followee_id = p.author_id
WHERE f.follower_id = ?
ORDER BY p.created_at DESC, p.id DESC
LIMIT ?

-- SELECT DISTINCT p.id, p.author_id, p.content, p.created_at
-- FROM posts p
-- JOIN follows f ON p.author_id = f.followee_id
-- JOIN users u ON f.follower_id = u.id
-- WHERE u.id = ?
-- ORDER BY p.created_at DESC;