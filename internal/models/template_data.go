package models

type TemplateData struct {
	UserID   int
	Error    string
	Posts    []Post
	Post     Post
	Comments []Comment
	Username string
}