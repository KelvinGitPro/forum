package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"forum/internal/database"
	"forum/internal/handlers"
)

func main() {

	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Load templates
	templates := template.Must(template.ParseGlob("templates/*.html"))

	// Initialize handlers
	h := handlers.NewHandler(db, templates)

	// Router
	mux := http.NewServeMux()

	mux.HandleFunc("/", h.HomeHandler)
	mux.HandleFunc("/register", h.RegisterHandler)
	mux.HandleFunc("/login", h.LoginHandler)
	mux.HandleFunc("/profile", h.ProfileHandler)
	mux.HandleFunc("/create-post", h.CreatePostHandler)
	mux.HandleFunc("/post", h.PostHandler)
	mux.HandleFunc("/delete-post", h.DeletePostHandler)
	mux.HandleFunc("/comment", h.CommentHandler)
	mux.HandleFunc("/delete-comment", h.DeleteCommentHandler)
	mux.HandleFunc("/vote", h.VoteHandler)
	mux.HandleFunc("/logout", h.LogoutHandler)
	

	// Static files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Server running on http://localhost:8080")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}