package service

import (
	"context"
	"trello-lite/internal/domain"
	"trello-lite/internal/repository"
)

type CardService struct {
	cardRepo *repository.CardRepo
}

func NewCardService(cardRepo *repository.CardRepo) *CardService {
	return &CardService{cardRepo: cardRepo}
}

func (s *CardService) CreateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error) {
	return s.cardRepo.CreateCard(ctx, userID, card)
}

func (s *CardService) GetCards(ctx context.Context, userID int64, listID int64) ([]*domain.Card, error) {
	return s.cardRepo.GetCards(ctx, userID, listID)
}

func (s *CardService) GetCard(ctx context.Context, userID int64, id int64) (*domain.Card, error) {
	return s.cardRepo.GetCard(ctx, userID, id)
}

func (s *CardService) UpdateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error) {
	return s.cardRepo.UpdateCard(ctx, userID, card)
}

func (s *CardService) MoveCard(ctx context.Context, userID int64, id int64, listID int64, position int64) (*domain.Card, error) {
	return s.cardRepo.MoveCard(ctx, userID, id, listID, position)
}

func (s *CardService) DeleteCard(ctx context.Context, userID int64, id int64) error {
	return s.cardRepo.DeleteCard(ctx, userID, id)
}
