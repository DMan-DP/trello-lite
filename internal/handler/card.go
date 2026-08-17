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

type CardHandler struct {
	cardService *service.CardService
}

func NewCardHandler(cardService *service.CardService) *CardHandler {
	return &CardHandler{cardService: cardService}
}

func (h *CardHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}

	var req createCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	card, err := h.cardService.CreateCard(r.Context(), userID, &domain.Card{
		ListID:      listID,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error creating card: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createCardResponse{
		ID:          card.ID,
		ListID:      card.ListID,
		Title:       card.Title,
		Description: card.Description,
		Position:    card.Position,
		CreatedAt:   card.CreatedAt,
		UpdatedAt:   card.UpdatedAt,
	})
}

func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	listID, ok := parseListID(w, r)
	if !ok {
		return
	}
	cards, err := h.cardService.GetCards(r.Context(), userID, listID)
	if err != nil {
		log.Printf("Error getting cards: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(cards); err != nil {
		return
	}
}

func (h *CardHandler) GetCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	cardID, ok := parseCardID(w, r)
	if !ok {
		return
	}
	card, err := h.cardService.GetCard(r.Context(), userID, cardID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Card not found", http.StatusNotFound)
			return
		}
		log.Printf("Error getting card: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(card); err != nil {
		return
	}
}

func (h *CardHandler) UpdateCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	cardID, ok := parseCardID(w, r)
	if !ok {
		return
	}
	var req updateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	card, err := h.cardService.UpdateCard(r.Context(), userID, &domain.Card{
		ID:          cardID,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Card not found", http.StatusNotFound)
			return
		}
		log.Printf("Error updating card: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(card); err != nil {
		return
	}
}

func (h *CardHandler) MoveCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	cardID, ok := parseCardID(w, r)
	if !ok {
		return
	}
	var req moveCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	card, err := h.cardService.MoveCard(r.Context(), userID, cardID, req.ListID, req.Position)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Card not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, domain.ErrListNotFound) {
			http.Error(w, "List not found", http.StatusNotFound)
			return
		}
		log.Printf("Error moving card: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(card); err != nil {
		return
	}
}

func (h *CardHandler) DeleteCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(w, r)
	if !ok {
		return
	}
	cardID, ok := parseCardID(w, r)
	if !ok {
		return
	}
	err := h.cardService.DeleteCard(r.Context(), userID, cardID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Card not found", http.StatusNotFound)
			return
		}
		log.Printf("Error deleting card: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseCardID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Card ID is required", http.StatusBadRequest)
		return 0, false
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid card ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

type createCardRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateCardRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type moveCardRequest struct {
	Position int64 `json:"position"`
	ListID   int64 `json:"list_id"`
}

type createCardResponse struct {
	ID          int64     `json:"id"`
	ListID      int64     `json:"list_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int64     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
