package model

type Post struct {
	ID         string `json:"id"`
	Author     *User  `json:"author"`
	AuthorId   int    `json:"authorId"`
	Content    string `json:"content"`
	CreatedAt  string `json:"createdAt"`
	LikesCount int32  `json:"likesCount"`
	IsLiked    bool   `json:"isLiked"`
}
type User struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	CreatedAt string  `json:"createdAt"`
	Posts     []*Post `json:"posts"`
	Following []*User `json:"following"`
	Followers []*User `json:"followers"`
}
