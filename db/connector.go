package db

import (
	"context"
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

// OpenDB for convenience
func OpenDB(dsn string) *sql.DB {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		panic(err)
	}
	return db
}

const listPostsForFollower = `-- name: ListPostsForFollower :many
SELECT p.id, p.author_id, p.content, p.created_at,
       (SELECT COUNT(*) FROM likes l WHERE l.post_id = p.id) AS likes_count,
       EXISTS(SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = ?) AS is_liked
FROM posts p
JOIN follows f ON f.followee_id = p.author_id
WHERE f.follower_id = ?
ORDER BY p.created_at DESC, p.id DESC
LIMIT ?
`

type ListPostsForFollowerParams struct {
	FollowerID int64
	Limit      int64
}

func (q *Queries) ListPostsForFollower(ctx context.Context, arg ListPostsForFollowerParams) ([]CursorListPostsForFollowerRow, error) {
	rows, err := q.db.QueryContext(ctx, listPostsForFollower,
		arg.FollowerID,
		arg.FollowerID,
		arg.Limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []CursorListPostsForFollowerRow
	for rows.Next() {
		var i CursorListPostsForFollowerRow
		if err := rows.Scan(
			&i.ID,
			&i.AuthorID,
			&i.Content,
			&i.CreatedAt,
			&i.LikesCount,
			&i.IsLiked,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
