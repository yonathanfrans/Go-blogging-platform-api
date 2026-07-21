package service

import (
	"blogging-platform-api/model"
	"blogging-platform-api/repository"
	"errors"
	"strings"
)

var (
	ErrTitleRequired = errors.New("Title cannot be empty")
	ErrContentRequired = errors.New("Content cannot be empty")
	ErrCategoryRequired = errors.New("Category cannot be empty")
	ErrTagsRequired = errors.New("At least one tag is required")
	ErrInvalidTags = errors.New("Tags cannot contain empty or space-only values")
)

func CreatePost(post model.Post) (model.Post, error) {
	if strings.TrimSpace(post.Title) == "" {
		return model.Post{}, ErrTitleRequired
	}

	if strings.TrimSpace(post.Content) == "" {
		return model.Post{}, ErrContentRequired
	}

	if strings.TrimSpace(post.Category) == "" {
		return model.Post{}, ErrCategoryRequired
	}

	if len(post.Tags) == 0 {
		return model.Post{}, ErrTagsRequired
	}
	for _, tag := range post.Tags {
		if strings.TrimSpace(tag) == "" {
			return  model.Post{}, ErrInvalidTags
		}
	}

	return repository.CreatePost(post)
}

func GetAllPosts() ([]model.Post, error) {
	return repository.GetAllPosts()
}

func GetPostByID(id int) (model.Post, error) {
	return repository.GetPostByID(id)
}