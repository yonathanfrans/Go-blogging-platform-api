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

func scanPosts(rows *sql.Rows) ([]model.Post, error) {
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

	if posts == nil {
		posts = []model.Post{}
	}

	return posts, nil
}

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

	return scanPosts(rows)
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

func UpdatePost(post model.Post) error {
	tagsJSON, err := json.Marshal(post.Tags)
	if err != nil {
		return err
	}
	
	post.UpdatedAt = time.Now()

	query := `
	UPDATE posts SET title = ?, content = ?, category = ?, tags = ?, updated_at = ?
	WHERE id = ?;`

	result, err := database.DB.Exec(query, post.Title, post.Content, post.Category, string(tagsJSON), post.UpdatedAt, post.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrPostNotFound
	}

	return nil
}

func DeletePost(id int) error {
	query := `DELETE FROM posts WHERE id = ?;`

	result, err := database.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrPostNotFound
	}

	return nil
}

func SearchPosts(term string) ([]model.Post, error) {
	query := `SELECT id, title, content, category, tags, created_at, updated_at
	FROM posts WHERE title LIKE ? OR content LIKE ? OR category LIKE ?;`

	searchTerm := "%" + term + "%"

	rows, err := database.DB.Query(query, searchTerm, searchTerm, searchTerm)
	if err != nil {
		return nil, err
	}

	return scanPosts(rows)
}