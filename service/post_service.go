package service

import (
	"blogging-platform-api/model"
	"blogging-platform-api/repository"
)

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