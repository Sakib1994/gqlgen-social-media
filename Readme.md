_ "github.com/mattn/go-sqlite3"

// OpenDB for convenience
func OpenDB(dsn string) *sql.DB {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		panic(err)
	}
	return db
}
type Post struct {
	ID         string `json:"id"`
	Author     *User  `json:"author"`
	Content    string `json:"content"`
	CreatedAt  string `json:"createdAt"`
	LikesCount int32  `json:"likesCount"`
	IsLiked    bool   `json:"isLiked"`
}

type Query struct {}

type User struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	CreatedAt string  `json:"createdAt"`
	Posts     []*Post `json:"posts"`
	Following []*User `json:"following"`
	Followers []*User `json:"followers"`
}
go tool gqlgen gen
go tool sqlc generate