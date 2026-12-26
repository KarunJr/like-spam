package handler

import (
	"encoding/json"
	"net/http"

	"github.com/KarunJr/like-spam/internal/service"
)

type PostHandler struct {
	Service *service.PostService
}

type AddPostRequest struct {
	PostedBy string `json:"postedby"`
	Content string `json:"content"`
}
type PostLikesRequest struct {
	PostId string `json:"postId"`
	UserId string `json:"userId"`
}

func NewPostHandler(service *service.PostService) *PostHandler {
	return &PostHandler{
		Service: service,
	}
}


func (h *PostHandler) AddPost (w http.ResponseWriter, r *http.Request) {
	var req AddPostRequest

	if err := json.NewDecoder (r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
        return
	}

	err := h.Service.AddPost(r.Context(), req.PostedBy, req.Content)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Post added successfully"})
}

func (h *PostHandler) PostLikes (w http.ResponseWriter, r *http.Request) {
	var req PostLikesRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
        return
	}

	err := h.Service.PostLikes(r.Context(), req.PostId, req.UserId)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "You like!"})
}

func (h *PostHandler) GetLikeByPostId (w http.ResponseWriter, r *http.Request) {
	postId := r.PathValue("post_id")
	usernameMap, err := h.Service.GetLikeByPostId(r.Context(), postId)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(usernameMap)
}

func (h *PostHandler) GetTotalLikeInPostByPostId (w http.ResponseWriter, r *http.Request) {
	postId := r.PathValue("post_id")
	totalLikes, err := h.Service.GetTotalLikeInPostByPostId(r.Context(), postId)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(totalLikes)
}