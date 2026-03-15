package models

type Post struct {
	ID       int
	UserID   int
	Username string
	Title    string
	Content  string
	Likes    int
	Dislikes int
}
