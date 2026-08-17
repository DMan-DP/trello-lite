package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"trello-lite/internal/domain"
	"trello-lite/internal/service"
)

type ListHandler struct {
	listService *service.ListService
}

func NewListHandler(listService *service.ListService) *ListHandler {
	return &ListHandler{listService: listService}
}

func (h *ListHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	boardID, ok := parseBoardID(w, r)
	if !ok {
		return
	}

	var req createListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	list, err := h.listService.CreateList(r.Context(), userID, &domain.List{
		BoardID: boardID,
		Title:   strings.TrimSpace(req.Title),
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Board not found", http.StatusNotFound)
			return
		}
		log.Printf("Error creating list: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createListResponse{
		ID:        list.ID,
		BoardID:   list.BoardID,
		Title:     list.Title,
		Position:  list.Position,
		CreatedAt: list.CreatedAt,
		UpdatedAt: list.UpdatedAt,
	})
}

func (h *ListHandler) GetLists(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}

	boardID, ok := parseBoardID(w, r)
	if !ok {
		return
	}
	lists, err := h.listService.GetLists(r.Context(), userID, boardID)
	if err != nil {
		log.Printf("Error getting lists: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(lists); err != nil {
		return
	}
}

func (h *ListHandler) GetList(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}
	list, err := h.listService.GetList(r.Context(), userID, listID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error getting list: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(list); err != nil {
		return
	}
}

func (h *ListHandler) UpdateList(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}
	var req updateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	list, err := h.listService.UpdateList(r.Context(), userID, &domain.List{
		ID:    listID,
		Title: strings.TrimSpace(req.Title),
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error updating list: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(list); err != nil {
		return
	}
}

func (h *ListHandler) MoveList(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}
	var req moveListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	list, err := h.listService.MoveList(r.Context(), userID, listID, req.Position)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error moving list: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(list); err != nil {
		return
	}
}

func (h *ListHandler) DeleteList(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}
	err := h.listService.DeleteList(r.Context(), userID, listID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error deleting list: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type createListRequest struct {
	Title string `json:"title"`
}

type updateListRequest struct {
	Title string `json:"title"`
}

type moveListRequest struct {
	Position int64 `json:"position"`
}

type createListResponse struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	Title     string    `json:"title"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func parseListID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "List ID is required", http.StatusBadRequest)
		return 0, false
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid list ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}
