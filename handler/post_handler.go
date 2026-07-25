package handler

import (
	"blogging-platform-api/model"
	"blogging-platform-api/repository"
	"blogging-platform-api/service"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v\n", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func parseID(idStr string) (int, error) {
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid post ID format, must be a positive integer")
	}
	return id, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, service.ErrTitleRequired) ||
			errors.Is(err, service.ErrContentRequired) ||
			errors.Is(err, service.ErrCategoryRequired) ||
			errors.Is(err, service.ErrTagsRequired) ||
			errors.Is(err, service.ErrInvalidTags)
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	var post model.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	createdPost, err := service.CreatePost(post)
	if err != nil {
		if isValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, createdPost)
}

func GetAllPostsHandler(w http.ResponseWriter, r *http.Request) {
	term := r.URL.Query().Get("term")

	var posts []model.Post
	var err error

	if term != "" {
		posts, err = service.SearchPosts(term)
	} else {
		posts, err = service.GetAllPosts()
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch posts: "+err.Error())
		return
	}

	if posts == nil {
		posts = []model.Post{}
	}

	writeJSON(w, http.StatusOK, posts)
}

func GetPostByIDHandler(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	post, err := service.GetPostByID(id) 
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to fetch post: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func UpdatePostHandler(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	existingPost, err := service.GetPostByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return 
		}
		writeError(w, http.StatusInternalServerError, "Failed to fetch post: "+err.Error())
		return
	}

	var updatedInput model.Post
	err = json.NewDecoder(r.Body).Decode(&updatedInput)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	updatedInput.ID = id
	updatedInput.CreatedAt = existingPost.CreatedAt

	updatedPost, err := service.UpdatePost(updatedInput)
	if err != nil {
		if isValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to update post: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, updatedPost)
}

func DeletePostHandler(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := parseID(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = service.DeletePost(id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "Failed to delete post: "+err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func PostsMainHandler(w http.ResponseWriter, r *http.Request) {
	pathParam := strings.TrimPrefix(r.URL.Path, "/posts")
	pathParam = strings.TrimPrefix(pathParam, "/")

	if strings.Contains(pathParam, "/") {
		writeError(w, http.StatusNotFound, "Route not found")
		return
	}


	switch r.Method {
	case http.MethodGet:
		if pathParam != "" {
			GetPostByIDHandler(w, r, pathParam)
		} else {
			GetAllPostsHandler(w, r)
		}

	case http.MethodPost:
		CreatePostHandler(w, r)

	case http.MethodPut:
		if pathParam == "" {
			writeError(w, http.StatusBadRequest, "Missing post ID in path parameter")
			return
		}
		UpdatePostHandler(w, r, pathParam)

	case http.MethodDelete:
		if pathParam == "" {
			writeError(w, http.StatusBadRequest, "Missing post ID in path parameter")
			return
		}
		DeletePostHandler(w, r, pathParam)
		
	default: 
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}