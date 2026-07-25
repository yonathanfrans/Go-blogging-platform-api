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

func validatePost(post model.Post) error {
	if strings.TrimSpace(post.Title) == "" {
		return ErrTitleRequired
	}
	if strings.TrimSpace(post.Content) == "" {
		return ErrContentRequired
	}
	if strings.TrimSpace(post.Category) == "" {
		return ErrCategoryRequired
	}
	if len(post.Tags) == 0 {
		return ErrTagsRequired
	}
	for _, tag := range post.Tags {
		if strings.TrimSpace(tag) == "" {
			return ErrInvalidTags
		}
	}

	return nil
}

func CreatePost(post model.Post) (model.Post, error) {
	if err := validatePost(post); err != nil {
		return model.Post{}, err
	}

	return repository.CreatePost(post)
}

func GetAllPosts() ([]model.Post, error) {
	return repository.GetAllPosts()
}

func GetPostByID(id int) (model.Post, error) {
	return repository.GetPostByID(id)
}

func UpdatePost(post model.Post) (model.Post, error) {
	if err := validatePost(post); err != nil {
		return model.Post{}, err
	}

	err := repository.UpdatePost(post)
	if err != nil {
		return model.Post{}, err
	}

	updatedPost, err := GetPostByID(post.ID)
	if err != nil {
		return model.Post{}, err
	}

	return updatedPost, nil
}

func DeletePost(id int) error {
	return repository.DeletePost(id)
}

func SearchPosts(term string) ([]model.Post, error) {
	return repository.SearchPosts(term)
}