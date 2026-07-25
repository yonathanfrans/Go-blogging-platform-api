package service

import (
	"blogging-platform-api/model"
	"errors"
	"strings"
)

var (
	ErrTitleRequired    = errors.New("Title cannot be empty")
	ErrContentRequired  = errors.New("Content cannot be empty")
	ErrCategoryRequired = errors.New("Category cannot be empty")
	ErrTagsRequired     = errors.New("At least one tag is required")
	ErrInvalidTags      = errors.New("Tags cannot contain empty or space-only values")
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