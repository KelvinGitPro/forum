package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"time"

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

	userID, _ := h.getUserID(r)

	query := `
	SELECT 
		posts.id,
		posts.title,
		posts.content,
		users.username,
		COALESCE(SUM(CASE WHEN votes.value = 1 THEN 1 ELSE 0 END),0) AS likes,
		COALESCE(SUM(CASE WHEN votes.value = -1 THEN 1 ELSE 0 END),0) AS dislikes
	FROM posts
	JOIN users ON posts.user_id = users.id
	LEFT JOIN votes ON votes.post_id = posts.id
	LEFT JOIN post_categories pc ON pc.post_id = posts.id
	LEFT JOIN categories c ON c.id = pc.category_id
	`

	conditions := ""
	args := []interface{}{}

	// Filter: My Posts
	if filter == "my" && userID != 0 {
		conditions = " WHERE posts.user_id = ?"
		args = append(args, userID)
	}

	// Filter: Liked Posts
	if filter == "liked" && userID != 0 {
		conditions = `
		WHERE posts.id IN (
			SELECT post_id FROM votes
			WHERE user_id = ? AND value = 1
		)`
		args = append(args, userID)
	}

	// Filter: Category
	if category != "" {
		if conditions == "" {
			conditions = " WHERE c.name = ?"
		} else {
			conditions += " AND c.name = ?"
		}
		args = append(args, category)
	}

	query += conditions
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
		rows.Scan(&p.ID, &p.Title, &p.Content, &p.Username, &p.Likes, &p.Dislikes)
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

	if r.Method == http.MethodGet {
		h.Templates.ExecuteTemplate(w, "register.html", nil)
		return
	}

	if r.Method == http.MethodPost {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")

		if email == "" || username == "" || password == "" {
			http.Error(w, "All fields required", http.StatusBadRequest)
			return
		}

		// Hash password
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

		query := `
		INSERT INTO users (email, username, password_hash)
		VALUES (?, ?, ?)
		`

		_, err = h.DB.Exec(query, email, username, string(hash))
		if err != nil {
			http.Error(w, "Email or username already exists", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}




// Login handler
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		h.Templates.ExecuteTemplate(w, "login.html", nil)
		return
	}

	if r.Method == http.MethodPost {

		email := r.FormValue("email")
		password := r.FormValue("password")

		var id int
		var hash string

		query := `
		SELECT id, password_hash
		FROM users
		WHERE email = ?
		`

		err := h.DB.QueryRow(query, email).Scan(&id, &hash)
		if err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
		if err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		sessionID := uuid.New().String()

		expiration := time.Now().Add(24 * time.Hour)

		insertSession := `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES (?, ?, ?)
		`

		_, err = h.DB.Exec(insertSession, sessionID, id, expiration)
		if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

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

	// Insert post
	result, err := h.DB.Exec(`
	INSERT INTO posts (user_id, title, content)
	VALUES (?, ?, ?)
	`, userID, title, content)
	if err != nil {
		http.Error(w, "Error creating post", http.StatusInternalServerError)
		return
	}

	postID, _ := result.LastInsertId()

	// Get category id
	var categoryID int
	h.DB.QueryRow(`
	SELECT id FROM categories WHERE name = ?
	`, categoryName).Scan(&categoryID)

	// Insert into post_categories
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

	// Get post
	postQuery := `
	SELECT posts.id, posts.title, posts.content, users.username
	FROM posts
	JOIN users ON posts.user_id = users.id
	WHERE posts.id = ?
	`

	var post models.Post

	err := h.DB.QueryRow(postQuery, postID).
		Scan(&post.ID, &post.Title, &post.Content, &post.Username)

	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	// Get comments
	commentQuery := `
	SELECT 
	comments.id,
	comments.content,
	users.username,
	COALESCE(SUM(CASE WHEN votes.value = 1 THEN 1 ELSE 0 END),0) AS likes,
	COALESCE(SUM(CASE WHEN votes.value = -1 THEN 1 ELSE 0 END),0) AS dislikes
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


