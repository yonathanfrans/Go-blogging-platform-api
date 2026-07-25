# Blogging Platform API

A simple RESTful API for a personal blogging platform built with **Go** and **SQLite**. This project is based on the **Blogging Platform API** challenge from roadmap.sh and demonstrates CRUD operations, layered architecture, input validation, and search functionality.

---

## Features

- Create a new blog post
- Get all blog posts
- Get a single blog post by ID
- Update an existing blog post
- Delete a blog post
- Search blog posts by keyword
- Input validation
- JSON responses
- SQLite database
- Layered architecture (Handler → Service → Repository → Database)

---

## Tech Stack

- Go
- SQLite
- net/http
- modernc.org/sqlite

---

## Project Structure

```
blogging-platform-api/
│
├── database/
│   └── sqlite.go
│
├── handler/
│   ├── helpers.go
│   └── post_handler.go
│
├── model/
│   └── post.go
│
├── repository/
│   ├── helpers.go
│   └── post_repository.go
│
├── service/
│   ├── helpers.go
│   └── post_service.go
│
├── main.go
├── go.mod
└── blog.db
```

---

## Installation

Clone the repository

```bash
git clone https://github.com/yonathanfrans/Go-blogging-platform-api.git
```

Move into the project

```bash
cd blogging-platform-api
```

Install dependencies

```bash
go mod tidy
```

Run the application

```bash
go run .
```

Server will start at

```
http://localhost:8080
```

---

## API Endpoints

### Create Post

**POST**

```
/posts/
```

Request Body

```json
{
  "title": "My First Blog Post",
  "content": "Learning Go is fun!",
  "category": "Programming",
  "tags": ["Go", "Backend"]
}
```

Response

```json
{
  "id": 1,
  "title": "My First Blog Post",
  "content": "Learning Go is fun!",
  "category": "Programming",
  "tags": [
    "Go",
    "Backend"
  ],
  "createdAt": "...",
  "updatedAt": "..."
}
```

---

### Get All Posts

**GET**

```
/posts/
```

---

### Get Single Post

**GET**

```
/posts/1
```

---

### Update Post

**PUT**

```
/posts/1
```

Request Body

```json
{
  "title": "Updated Title",
  "content": "Updated Content",
  "category": "Programming",
  "tags": [
    "Go",
    "REST API"
  ]
}
```

---

### Delete Post

**DELETE**

```
/posts/1
```

Returns

```
204 No Content
```

---

### Search Posts

Search by title, content, or category.

**GET**

```
/posts/?term=go
```

Example

```
GET /posts/?term=backend
```

---

## Validation Rules

The API validates incoming requests before saving data.

| Field | Validation |
|--------|------------|
| Title | Required |
| Content | Required |
| Category | Required |
| Tags | At least one tag is required |
| Tag Value | Cannot be empty |

---

## HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | OK |
| 201 | Created |
| 204 | No Content |
| 400 | Bad Request |
| 404 | Not Found |
| 405 | Method Not Allowed |
| 500 | Internal Server Error |

---

## Example Response

```json
{
  "id": 3,
  "title": "Building REST APIs with Go",
  "content": "This article explains how to build REST APIs using Go.",
  "category": "Programming",
  "tags": [
    "Go",
    "API",
    "Backend"
  ],
  "createdAt": "2026-07-25T10:15:00Z",
  "updatedAt": "2026-07-25T10:15:00Z"
}
```

---

## Architecture

```
HTTP Request
      │
      ▼
 Handler
      │
      ▼
 Service
      │
      ▼
 Repository
      │
      ▼
 SQLite Database
```

Each layer has its own responsibility:

- **Handler** handles HTTP requests and responses.
- **Service** contains business logic and validation.
- **Repository** communicates with the database.
- **Database** stores blog post data.

---

## Learning Outcomes

This project helped me practice:

- Building RESTful APIs using Go
- CRUD operations
- Layered Architecture
- SQLite database integration
- JSON encoding/decoding
- Input validation
- Error handling
- Search functionality using SQL
- Clean code through helper functions and code refactoring

---

## Future Improvements

Possible enhancements include:

- Pagination
- Sorting
- Authentication & Authorization (JWT)
- Database migrations
- Unit Testing
- Docker support
- Logging middleware
- Request ID middleware
- CORS middleware
- Swagger/OpenAPI documentation

---

## Reference

Project from roadmap.sh

https://roadmap.sh/projects/blogging-platform-api
