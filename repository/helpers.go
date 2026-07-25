package repository

import (
	"blogging-platform-api/model"
	"database/sql"
	"encoding/json"
	"errors"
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
