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

type Query struct {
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

func (r *postResolver) Author(ctx context.Context, obj *model.Post) (*model.User, error) {
	panic(fmt.Errorf("not implemented: Author - author"))
}
func (r *Resolver) Post() PostResolver { return &postResolver{r} }
type postResolver struct{ *Resolver }
func (r *postResolver) User(ctx context.Context, obj *model.Post) (*model.User, error) {
	return &model.User{ID: obj.Author.ID, Email: obj.Author.Email}, nil
}