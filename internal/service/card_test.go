package service

import (
	"context"
	"errors"
	"testing"
	"trello-lite/internal/domain"
)

type cardRepoMock struct {
	cards        map[int64]*domain.Card
	moveCalls    int
	lastListID   int64
	lastPosition int64
}

func (c *cardRepoMock) CreateCard(ctx context.Context, _ int64, card *domain.Card) (*domain.Card, error) {
	panic("unused")
}

func (c *cardRepoMock) GetCards(ctx context.Context, _ int64, listID int64) ([]*domain.Card, error) {
	panic("unused")
}

func (c *cardRepoMock) GetCard(ctx context.Context, _ int64, id int64) (*domain.Card, error) {
	cards, ok := c.cards[id]
	if !ok {
		return nil, domain.ErrNotFound
	}

	copiedCard := *cards
	return &copiedCard, nil
}

func (c *cardRepoMock) UpdateCard(ctx context.Context, _ int64, card *domain.Card) (*domain.Card, error) {
	panic("unused")
}

func (c *cardRepoMock) MoveCard(ctx context.Context, _ int64, id int64, listID int64, position int64) (*domain.Card, error) {
	card, ok := c.cards[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	card.ListID = listID
	card.Position = position

	c.moveCalls++
	c.lastListID = card.ListID
	c.lastPosition = card.Position

	copiedCard := *card
	return &copiedCard, nil
}

func (c *cardRepoMock) DeleteCard(ctx context.Context, _ int64, id int64) error {
	panic("unused")
}

type listRepoMock struct {
	lists map[int64]*domain.List
}

func (l *listRepoMock) GetList(ctx context.Context, _ int64, id int64) (*domain.List, error) {
	list, ok := l.lists[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copiedList := *list
	return &copiedList, nil
}

func TestMoveCard(t *testing.T) {
	t.Run("same list", func(t *testing.T) {
		cardRepo := &cardRepoMock{cards: map[int64]*domain.Card{
			1: {ID: 1, ListID: 1, Position: 1},
		}}
		listRepo := &listRepoMock{lists: map[int64]*domain.List{}}
		svc := NewCardService(cardRepo, listRepo)
		got, err := svc.MoveCard(context.Background(), 1, 1, 1, 2)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cardRepo.moveCalls != 1 {
			t.Fatalf("expected move calls to be 1, got %d", cardRepo.moveCalls)
		}
		if cardRepo.lastPosition != 2 {
			t.Fatalf("expected last position to be 2, got %d", cardRepo.lastPosition)
		}
		if got.ListID != 1 {
			t.Fatalf("expected list ID to be 1, got %d", got.ListID)
		}
	})

	t.Run("new list same board", func(t *testing.T) {
		cardRepo := &cardRepoMock{cards: map[int64]*domain.Card{
			1: {ID: 1, ListID: 1, Position: 1},
		}}
		listRepo := &listRepoMock{lists: map[int64]*domain.List{
			1: {ID: 1, BoardID: 1},
			2: {ID: 2, BoardID: 1},
		}}
		svc := NewCardService(cardRepo, listRepo)
		got, err := svc.MoveCard(context.Background(), 1, 1, 2, 2)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cardRepo.moveCalls != 1 {
			t.Fatalf("expected move calls to be 1, got %d", cardRepo.moveCalls)
		}
		if cardRepo.lastListID != 2 {
			t.Fatalf("expected last list ID to be 2, got %d", cardRepo.lastListID)
		}
		if cardRepo.lastPosition != 2 {
			t.Fatalf("expected last position to be 2, got %d", cardRepo.lastPosition)
		}
		if got.ListID != 2 {
			t.Fatalf("expected list ID to be 2, got %d", got.ListID)
		}
		if got.Position != 2 {
			t.Fatalf("expected position to be 2, got %d", got.Position)
		}
	})

	t.Run("card not found", func(t *testing.T) {
		cardRepo := &cardRepoMock{cards: map[int64]*domain.Card{}}
		listRepo := &listRepoMock{lists: map[int64]*domain.List{}}
		svc := NewCardService(cardRepo, listRepo)

		_, err := svc.MoveCard(context.Background(), 1, 999, 1, 0)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}

		if cardRepo.moveCalls != 0 {
			t.Fatalf("expected move calls to be 0, got %d", cardRepo.moveCalls)
		}
	})

	t.Run("list not found", func(t *testing.T) {
		cardRepo := &cardRepoMock{cards: map[int64]*domain.Card{
			1: {ID: 1, ListID: 1, Position: 1},
		}}
		listRepo := &listRepoMock{lists: map[int64]*domain.List{
			1: {ID: 1, BoardID: 1},
		}}
		svc := NewCardService(cardRepo, listRepo)
		_, err := svc.MoveCard(context.Background(), 1, 1, 2, 2)

		if !errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf("expected ErrListNotFound, got %v", err)
		}
		if cardRepo.moveCalls != 0 {
			t.Fatalf("expected move calls to be 0, got %d", cardRepo.moveCalls)
		}
	})

	t.Run("new list other board", func(t *testing.T) {
		cardRepo := &cardRepoMock{cards: map[int64]*domain.Card{
			1: {ID: 1, ListID: 1, Position: 1},
		}}
		listRepo := &listRepoMock{lists: map[int64]*domain.List{
			1: {ID: 1, BoardID: 1},
			2: {ID: 2, BoardID: 2},
		}}
		svc := NewCardService(cardRepo, listRepo)
		_, err := svc.MoveCard(context.Background(), 1, 1, 2, 2)

		if !errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf("expected ErrListNotFound, got %v", err)
		}
		if cardRepo.moveCalls != 0 {
			t.Fatalf("expected move calls to be 0, got %d", cardRepo.moveCalls)
		}
	})
}
