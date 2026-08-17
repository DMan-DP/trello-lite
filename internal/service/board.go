package service

import (
	"context"
	"trello-lite/internal/domain"
	"trello-lite/internal/repository"
)

type BoardService struct {
	boardRepo *repository.BoardRepo
}

func NewBoardService(boardRepo *repository.BoardRepo) *BoardService {
	return &BoardService{boardRepo: boardRepo}
}

func (s *BoardService) CreateBoard(ctx context.Context, board *domain.Board) (*domain.Board, error) {
	return s.boardRepo.CreateBoard(ctx, board)
}

func (s *BoardService) GetBoards(ctx context.Context, ownerID int64) ([]*domain.Board, error) {
	return s.boardRepo.GetBoards(ctx, ownerID)
}

func (s *BoardService) GetBoard(ctx context.Context, ownerID int64, id int64) (*domain.Board, error) {
	return s.boardRepo.GetBoard(ctx, ownerID, id)
}

func (s *BoardService) UpdateBoard(ctx context.Context, ownerID int64, board *domain.Board) (*domain.Board, error) {
	return s.boardRepo.UpdateBoard(ctx, ownerID, board)
}

func (s *BoardService) DeleteBoard(ctx context.Context, ownerID int64, id int64) error {
	return s.boardRepo.DeleteBoard(ctx, ownerID, id)
}
