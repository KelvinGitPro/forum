package models

type Post struct {
	ID       int
	Title    string
	Content  string
	Username string
	Likes    int
	Dislikes int
}
