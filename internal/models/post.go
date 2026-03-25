package models

type Post struct {
	ID       int
	Title    string
	Content  string
	Username string
	Image    string
	Likes    int
	Dislikes int
}
