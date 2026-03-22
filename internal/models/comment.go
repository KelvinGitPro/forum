package models

type Comment struct {
	ID       int
	Content  string
	Username string
	Likes    int
	Dislikes int
}