package service

import (
	"context"
	"trello-lite/internal/domain"
	"trello-lite/internal/repository"
)

type ListService struct {
	listRepo *repository.ListRepo
}

func NewListService(listRepo *repository.ListRepo) *ListService {
	return &ListService{listRepo: listRepo}
}

func (s *ListService) CreateList(ctx context.Context, userID int64, list *domain.List) (*domain.List, error) {
	return s.listRepo.CreateList(ctx, userID, list)
}

func (s *ListService) GetLists(ctx context.Context, userID int64, boardID int64) ([]*domain.List, error) {
	return s.listRepo.GetLists(ctx, userID, boardID)
}

func (s *ListService) GetList(ctx context.Context, userID int64, id int64) (*domain.List, error) {
	return s.listRepo.GetList(ctx, userID, id)
}

func (s *ListService) UpdateList(ctx context.Context, userID int64, list *domain.List) (*domain.List, error) {
	return s.listRepo.UpdateList(ctx, userID, list)
}

func (s *ListService) MoveList(ctx context.Context, userID int64, id int64, position int64) (*domain.List, error) {
	return s.listRepo.MoveList(ctx, userID, id, position)
}

func (s *ListService) DeleteList(ctx context.Context, userID int64, id int64) error {
	return s.listRepo.DeleteList(ctx, userID, id)
}

type listRepo interface {
	GetList(ctx context.Context, userID int64, id int64) (*domain.List, error)
}
