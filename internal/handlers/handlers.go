package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"time"
	"os"
	"io"
	"path/filepath"
	"strings"

	"forum/internal/models"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
)

type Handler struct {
	DB        *sql.DB
	Templates *template.Template
}

func NewHandler(db *sql.DB, templates *template.Template) *Handler {
	return &Handler{
		DB:        db,
		Templates: templates,
	}
}




// Home page handler
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {

	filter := r.URL.Query().Get("filter")
	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")

	userID, _ := h.getUserID(r)

	query := `
	SELECT 
		posts.id,
		posts.title,
		posts.content,
		posts.image,
		users.username,
		COALESCE(SUM(CASE WHEN votes.value = 1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN votes.value = -1 THEN 1 ELSE 0 END),0)
	FROM posts
	JOIN users ON posts.user_id = users.id
	LEFT JOIN votes ON votes.post_id = posts.id
	LEFT JOIN post_categories pc ON pc.post_id = posts.id
	LEFT JOIN categories c ON c.id = pc.category_id
	`

	conditions := []string{}
	args := []interface{}{}

	if filter == "my" && userID != 0 {
		conditions = append(conditions, "posts.user_id = ?")
		args = append(args, userID)
	}

	if filter == "liked" && userID != 0 {
		conditions = append(conditions, "posts.id IN (SELECT post_id FROM votes WHERE user_id = ? AND value = 1)")
		args = append(args, userID)
	}

	if category != "" {
		conditions = append(conditions, "c.name = ?")
		args = append(args, category)
	}

	if search != "" {
		conditions = append(conditions, "(posts.title LIKE ? OR posts.content LIKE ?)")
		args = append(args, "%"+search+"%", "%"+search+"%")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += `
	GROUP BY posts.id
	ORDER BY posts.created_at DESC
	`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var p models.Post
		var image sql.NullString

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&image,
			&p.Username,
			&p.Likes,
			&p.Dislikes,
		)

		if err != nil {
			continue
		}

		if image.Valid {
			p.Image = image.String
		}

		posts = append(posts, p)
	}

	data := struct {
		Posts  []models.Post
		UserID int
	}{
		Posts:  posts,
		UserID: userID,
	}

	h.Templates.ExecuteTemplate(w, "index.html", data)
}




// Register Handler 
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {

	userID, _ := h.getUserID(r)

	if r.Method == http.MethodGet {
		data := models.TemplateData{
			UserID: userID,
		}
		h.Templates.ExecuteTemplate(w, "register.html", data)
		return
	}

	if r.Method == http.MethodPost {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")

		if email == "" || username == "" || password == "" {
			data := models.TemplateData{
				Error:  "All fields are required",
				UserID: userID,
			}
			h.Templates.ExecuteTemplate(w, "register.html", data)
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

		_, err = h.DB.Exec(`
			INSERT INTO users (email, username, password_hash)
			VALUES (?, ?, ?)
		`, email, username, string(hash))

		if err != nil {
			data := models.TemplateData{
				Error:  "Email or username already exists",
				UserID: userID,
			}
			h.Templates.ExecuteTemplate(w, "register.html", data)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}



// Login handler
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {

	userID, _ := h.getUserID(r)

	if r.Method == http.MethodGet {
		data := models.TemplateData{
			UserID: userID,
		}
		h.Templates.ExecuteTemplate(w, "login.html", data)
		return
	}

	if r.Method == http.MethodPost {

		email := r.FormValue("email")
		password := r.FormValue("password")

		if email == "" || password == "" {
			data := models.TemplateData{
				Error:  "Please enter email and password",
				UserID: userID,
			}
			h.Templates.ExecuteTemplate(w, "login.html", data)
			return
		}

		var id int
		var hash string

		err := h.DB.QueryRow(`
			SELECT id, password_hash
			FROM users
			WHERE email = ?
		`, email).Scan(&id, &hash)

		if err != nil {
			data := models.TemplateData{
				Error:  "Invalid email or password",
				UserID: userID,
			}
			h.Templates.ExecuteTemplate(w, "login.html", data)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
		if err != nil {
			data := models.TemplateData{
				Error:  "Invalid email or password",
				UserID: userID,
			}
			h.Templates.ExecuteTemplate(w, "login.html", data)
			return
		}

		sessionID := uuid.New().String()
		expiration := time.Now().Add(24 * time.Hour)

		h.DB.Exec(`
			INSERT INTO sessions (id, user_id, expires_at)
			VALUES (?, ?, ?)
		`, sessionID, id, expiration)

		cookie := http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Expires:  expiration,
			HttpOnly: true,
			Path:     "/",
		}

		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}



// Profile Handler
func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get username
	var username string
	h.DB.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&username)

	// Get user's posts
	rows, _ := h.DB.Query(`
	SELECT id, title, content
	FROM posts
	WHERE user_id = ?
	ORDER BY created_at DESC
	`, userID)

	var posts []models.Post

	for rows.Next() {
		var p models.Post
		rows.Scan(&p.ID, &p.Title, &p.Content)
		posts = append(posts, p)
	}

	data := struct {
		Username string
		Posts    []models.Post
	}{
		Username: username,
		Posts:    posts,
	}

	h.Templates.ExecuteTemplate(w, "profile.html", data)
}

// Get User Id to know who logged in 
func (h *Handler) getUserID(r *http.Request) (int, error) {

	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, err
	}

	var userID int

	query := `
	SELECT user_id
	FROM sessions
	WHERE id = ?
	`

	err = h.DB.QueryRow(query, cookie.Value).Scan(&userID)

	return userID, err
}



// create post
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		h.Templates.ExecuteTemplate(w, "create_post.html", nil)
		return
	}

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryName := r.FormValue("category")

	if title == "" || content == "" {
		http.Redirect(w, r, "/create-post", http.StatusSeeOther)
		return
	}

	// Handle image upload
	var imagePath string

	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		filename := filepath.Base(header.Filename)
		imagePath = "static/uploads/" + filename

		out, err := os.Create(imagePath)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
		}
	}

	// Insert post
	result, err := h.DB.Exec(`
	INSERT INTO posts (user_id, title, content, image)
	VALUES (?, ?, ?, ?)
	`, userID, title, content, imagePath)

	if err != nil {
		http.Error(w, "Error creating post", http.StatusInternalServerError)
		return
	}

	postID, _ := result.LastInsertId()

	// Category
	var categoryID int
	h.DB.QueryRow("SELECT id FROM categories WHERE name = ?", categoryName).Scan(&categoryID)

	h.DB.Exec(`
	INSERT INTO post_categories (post_id, category_id)
	VALUES (?, ?)
	`, postID, categoryID)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}



// Post handler
func (h *Handler) PostHandler(w http.ResponseWriter, r *http.Request) {

	userID, _ := h.getUserID(r)

	postID := r.URL.Query().Get("id")

	postQuery := `
	SELECT posts.id, posts.title, posts.content, posts.image, users.username
	FROM posts
	JOIN users ON posts.user_id = users.id
	WHERE posts.id = ?
	`

	var post models.Post
	var image sql.NullString

	err := h.DB.QueryRow(postQuery, postID).
		Scan(&post.ID, &post.Title, &post.Content, &image, &post.Username)

	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	if image.Valid {
		post.Image = image.String
	}

	commentQuery := `
	SELECT 
	comments.id,
	comments.content,
	users.username,
	COALESCE(SUM(CASE WHEN votes.value = 1 THEN 1 ELSE 0 END),0),
	COALESCE(SUM(CASE WHEN votes.value = -1 THEN 1 ELSE 0 END),0)
	FROM comments
	JOIN users ON comments.user_id = users.id
	LEFT JOIN votes ON votes.comment_id = comments.id
	WHERE comments.post_id = ?
	GROUP BY comments.id
	ORDER BY comments.created_at DESC
	`

	rows, err := h.DB.Query(commentQuery, postID)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []models.Comment

	for rows.Next() {
		var c models.Comment
		rows.Scan(&c.ID, &c.Content, &c.Username, &c.Likes, &c.Dislikes)
		comments = append(comments, c)
	}

	data := struct {
		Post     models.Post
		Comments []models.Comment
		UserID   int
	}{
		Post:     post,
		Comments: comments,
		UserID:   userID,
	}

	h.Templates.ExecuteTemplate(w, "post.html", data)
}


// Delete post handler
func (h *Handler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postID := r.FormValue("post_id")

	// Only delete if owner
	h.DB.Exec(`
	DELETE FROM posts
	WHERE id = ? AND user_id = ?
	`, postID, userID)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}



// comment handler
func (h *Handler) CommentHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postID := r.FormValue("post_id")
	content := r.FormValue("content")
	if content == "" {
    http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
    return
	}

	query := `
	INSERT INTO comments (post_id, user_id, content)
	VALUES (?, ?, ?)
	`

	_, err = h.DB.Exec(query, postID, userID, content)
	if err != nil {
		http.Error(w, "Error adding comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}


func (h *Handler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	commentID := r.FormValue("comment_id")
	postID := r.FormValue("post_id")

	h.DB.Exec(`
	DELETE FROM comments
	WHERE id = ? AND user_id = ?
	`, commentID, userID)

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}


// Vote handler
func (h *Handler) VoteHandler(w http.ResponseWriter, r *http.Request) {

	userID, err := h.getUserID(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postID := r.FormValue("post_id")
	commentID := r.FormValue("comment_id")
	value := r.FormValue("value")

	if postID != "" {
		h.DB.Exec("DELETE FROM votes WHERE user_id = ? AND post_id = ?", userID, postID)
	}

	if commentID != "" {
		h.DB.Exec("DELETE FROM votes WHERE user_id = ? AND comment_id = ?", userID, commentID)
	}

	insertQuery := `
	INSERT INTO votes (user_id, post_id, comment_id, value)
	VALUES (?, ?, ?, ?)
	`

	h.DB.Exec(insertQuery, userID, postID, commentID, value)

	redirect := r.FormValue("redirect")
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}



// Logout Handler 
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	deleteQuery := `
	DELETE FROM sessions WHERE id = ?
	`

	h.DB.Exec(deleteQuery, cookie.Value)

	clearCookie := http.Cookie{
		Name:   "session_id",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	}

	http.SetCookie(w, &clearCookie)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}


