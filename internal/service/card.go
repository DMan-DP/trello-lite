package service

import (
	"context"
	"errors"
	"trello-lite/internal/domain"
)

type CardService struct {
	cardRepo cardRepo
	listRepo listRepo
}

func NewCardService(
	cardRepo cardRepo,
	listRepo listRepo,
) *CardService {
	return &CardService{
		cardRepo: cardRepo,
		listRepo: listRepo,
	}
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
	card, err := s.cardRepo.GetCard(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if card.ListID != listID {
		sourceList, err := s.listRepo.GetList(ctx, userID, card.ListID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, domain.ErrListNotFound
			}
			return nil, err
		}

		targetList, err := s.listRepo.GetList(ctx, userID, listID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, domain.ErrListNotFound
			}
			return nil, err
		}

		if sourceList.BoardID != targetList.BoardID {
			return nil, domain.ErrListNotFound
		}
	}

	return s.cardRepo.MoveCard(ctx, userID, id, listID, position)
}

func (s *CardService) DeleteCard(ctx context.Context, userID int64, id int64) error {
	return s.cardRepo.DeleteCard(ctx, userID, id)
}

type cardRepo interface {
	CreateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error)
	GetCards(ctx context.Context, userID int64, listID int64) ([]*domain.Card, error)
	GetCard(ctx context.Context, userID int64, id int64) (*domain.Card, error)
	UpdateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error)
	MoveCard(ctx context.Context, userID int64, id int64, listID int64, position int64) (*domain.Card, error)
	DeleteCard(ctx context.Context, userID int64, id int64) error
}
