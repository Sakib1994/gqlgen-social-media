package graph

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Sakib1994/gqlgen-social-media/db"
	"github.com/Sakib1994/gqlgen-social-media/graph/model"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	db *db.Queries
}

func NewResolver(db *db.Queries) *Resolver {
	return &Resolver{db: db}
}

// Helper functions
func userCreateToModel(u db.CreateUserRow) *model.User {
	return &model.User{
		ID:        strconv.Itoa(int(u.ID)),
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Time.Format(time.RFC3339),
	}
}
func userToModel(u db.User) *model.User {
	return &model.User{
		ID:        strconv.Itoa(int(u.ID)),
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Time.Format(time.RFC3339),
	}
}

func postCreateToModel(p db.CreatePostRow) *model.Post {
	return &model.Post{
		ID:        strconv.Itoa(int(p.ID)),
		Content:   p.Content,
		AuthorId:  int(p.AuthorID),
		CreatedAt: p.CreatedAt.Time.Format(time.RFC3339),
	}
}
func postToModel(p db.Post) *model.Post {
	return &model.Post{
		ID:        strconv.Itoa(int(p.ID)),
		Content:   p.Content,
		AuthorId:  int(p.AuthorID),
		CreatedAt: p.CreatedAt.Time.Format(time.RFC3339),
	}
}

func postsToModels(posts []db.Post) []*model.Post {
	result := make([]*model.Post, len(posts))
	for i, p := range posts {
		result[i] = postToModel(db.Post{ID: p.ID, Content: p.Content, AuthorID: p.AuthorID, CreatedAt: p.CreatedAt})
	}
	return result
}

// ---------- helpers ----------
func encodeCursor(t time.Time, id int64) string {
	return base64.StdEncoding.EncodeToString(
		[]byte(fmt.Sprintf("post:%d:%d", t.UnixMilli(), id)),
	)
}

func decodeCursor(s string) (time.Time, int64, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, 0, err
	}
	var tms, id int64
	if _, err := fmt.Sscanf(string(b), "post:%d:%d", &tms, &id); err != nil {
		return time.Time{}, 0, errors.New("malformed cursor")
	}
	return time.UnixMilli(tms), id, nil
}
