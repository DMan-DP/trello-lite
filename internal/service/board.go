package service

import (
	"context"
	"trello-lite/internal/domain"
	"trello-lite/internal/repository"
)

type BoardService struct {
	boardRepo *repository.BoardRepo
	listRepo  *repository.ListRepo
	cardRepo  *repository.CardRepo
}

func NewBoardService(
	boardRepo *repository.BoardRepo,
	listRepo *repository.ListRepo,
	cardRepo *repository.CardRepo,
) *BoardService {
	return &BoardService{
		boardRepo: boardRepo,
		listRepo:  listRepo,
		cardRepo:  cardRepo,
	}
}

func (s *BoardService) CreateBoard(ctx context.Context, board *domain.Board) (*domain.Board, error) {
	return s.boardRepo.CreateBoard(ctx, board)
}

func (s *BoardService) GetBoards(ctx context.Context, ownerID int64) ([]*domain.Board, error) {
	return s.boardRepo.GetBoards(ctx, ownerID)
}

func (s *BoardService) GetBoard(ctx context.Context, ownerID int64, id int64) (*domain.BoardDetail, error) {
	board, err := s.boardRepo.GetBoard(ctx, ownerID, id)
	if err != nil {
		return nil, err
	}
	lists, err := s.listRepo.GetLists(ctx, ownerID, id)
	if err != nil {
		return nil, err
	}
	cards, err := s.cardRepo.GetCardsByBoardID(ctx, ownerID, id)
	if err != nil {
		return nil, err
	}

	cardByList := make(map[int64][]*domain.Card, len(lists))
	for _, card := range cards {
		cardByList[card.ListID] = append(cardByList[card.ListID], card)
	}

	listWithCards := make([]*domain.ListWithCards, 0, len(lists))
	for _, list := range lists {
		cs, ok := cardByList[list.ID]
		if !ok {
			cs = []*domain.Card{}
		}
		listWithCards = append(listWithCards, &domain.ListWithCards{
			List:  *list,
			Cards: cs,
		})
	}

	return &domain.BoardDetail{
		Board: *board,
		Lists: listWithCards,
	}, nil
}

func (s *BoardService) UpdateBoard(ctx context.Context, ownerID int64, board *domain.Board) (*domain.Board, error) {
	return s.boardRepo.UpdateBoard(ctx, ownerID, board)
}

func (s *BoardService) DeleteBoard(ctx context.Context, ownerID int64, id int64) error {
	return s.boardRepo.DeleteBoard(ctx, ownerID, id)
}
