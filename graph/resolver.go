package graph

import (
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
