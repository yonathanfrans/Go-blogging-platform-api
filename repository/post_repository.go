package repository

import (
	"blogging-platform-api/database"
	"blogging-platform-api/model"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

var ErrPostNotFound = errors.New("Post not found")

func CreatePost(post model.Post) (model.Post, error) {
	tagsJSON, err := json.Marshal(post.Tags)
	if err != nil {
		return model.Post{}, err
	}

	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now

	query := `
	INSERT INTO posts (title, content, category, tags, created_at, updated_at) 
	VALUES (?, ?, ?, ?, ?, ?);`

	result, err := database.DB.Exec(query, post.Title, post.Content, post.Category, string(tagsJSON), post.CreatedAt, post.UpdatedAt)
	if err != nil {
		return model.Post{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Post{}, err
	}
	post.ID = int(id)
	
	return post, nil
}

func GetAllPosts() ([]model.Post, error) {
	query := `
	SELECT id, title, content, category, tags, created_at, updated_at
	FROM posts;`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		var tagsStr string

		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Category, &tagsStr, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal([]byte(tagsStr), &post.Tags)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPostByID(id int) (model.Post, error) {
	query := `
	SELECT id, title, content, category, tags, created_at, updated_at 
	FROM posts WHERE id = ?;`

	var post model.Post
	var tagsStr string

	err := database.DB.QueryRow(query, id).Scan(&post.ID, &post.Title, &post.Content, &post.Category, &tagsStr, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, ErrPostNotFound
		}
		return model.Post{}, err
	}

	err = json.Unmarshal([]byte(tagsStr), &post.Tags)
	if err != nil {
		return model.Post{}, err
	}

	return post, nil
}