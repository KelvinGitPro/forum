# 📚 Literary Lions Forum

The Literary Lions Forum is a web-based discussion platform built with Go, SQLite, HTML/CSS, and Docker.  
The application allows users to register, log in, create posts, comment on posts, like or dislike content, upload images, and filter posts by category.

The goal of this project is to build a fully functional forum system while learning web development, databases, authentication, sessions, and containerization with Docker.

---

# 🚀 Features

## User System
- User registration (email, username, password)
- Secure password hashing (bcrypt)
- Login and logout
- Session management using cookies and UUID
- User profile page
- Users can delete their own posts and comments

## Posts
- Create posts
- Upload images with posts
- Assign categories to posts
- View all posts
- Filter posts by category
- Filter posts by:
  - My Posts
  - Liked Posts
- Search posts by title or content

## Comments
- Add comments to posts
- View all comments on a post
- Delete own comments

## Likes / Dislikes
- Like or dislike posts
- Like or dislike comments
- Like/dislike counters displayed
- Users can vote on multiple posts and comments

## Images
- Upload images with posts
- Images stored in `/static/uploads`
- Images displayed on home page and post page

## Docker
- Application containerized using Docker
- SQLite database persisted using Docker volume
- Easy deployment on any machine

---

# 🗄️ Database Structure

The application uses SQLite with the following tables:

| Table | Description |
|------|-------------|
| users | Stores user accounts |
| sessions | Stores login sessions |
| posts | Stores forum posts |
| comments | Stores comments |
| categories | Stores post categories |
| post_categories | Many-to-many relationship between posts and categories |
| votes | Stores likes and dislikes |

---

# 📊 Entity Relationship Overview

Relationships in the database:

- One user can create many posts
- One user can create many comments
- One user can vote many times
- One post can have many comments
- One post can belong to multiple categories
- One category can have many posts
- Votes can belong to either a post or a comment

This structure follows proper relational database design and normalization principles.

---

# 🛠️ Technologies Used

| Technology | Purpose |
|------------|---------|
| Go (Golang) | Backend server |
| SQLite | Database |
| HTML | Templates |
| CSS | Styling |
| Docker | Containerization |
| UUID | Session IDs |
| bcrypt | Password hashing |

---

# 📁 Project Structure

```text
forum/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── database/
│   ├── handlers/
│   └── models/
├── templates/
│   ├── index.html
│   ├── login.html
│   ├── register.html
│   ├── create_post.html
│   └── profile.html
├── static/
│   ├── style.css
│   └── uploads/
├── Dockerfile
├── forum.db
├── go.mod
└── go.sum
```

# ▶️ How To Run The Project (Without Docker)

### 1. Install Go
go version
### 2. Install dependencies
go mod tidy
### 3. Run the server
go run cmd/server/main.go
### 4. Open browser
http://localhost:8080


# 🐳 How To Run With Docker

### 1. Build Docker image
docker build -t literary-lions-forum .
### 2. Run container
docker run -p 8080:8080 -v $(pwd)/forum.db:/app/forum.db literary-lions-forum
### 3. Open in browser
http://localhost:8080



# 🔐 Security Features
Passwords are hashed using bcrypt

Sessions use UUID

Cookies are HttpOnly

Users can only delete their own posts/comments

SQL queries use prepared statements

File uploads stored in static folder



# 👨‍💻 Author

KELVIN A. UFIOBOR

MAXWELL OBISANYA
