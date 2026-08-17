package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"trello-lite/internal/domain"
)

type BoardRepo struct {
	db *sql.DB
}

func NewBoardRepo(db *sql.DB) *BoardRepo {
	return &BoardRepo{db: db}
}

func (r *BoardRepo) CreateBoard(ctx context.Context, board *domain.Board) (*domain.Board, error) {
	row := r.db.QueryRowContext(ctx,
		`
		INSERT INTO boards (owner_id, title)
		VALUES (?, ?)
		RETURNING id, owner_id, title, created_at, updated_at
		`,
		board.OwnerID,
		board.Title,
	)
	board, err := scanBoard(row)
	if err != nil {
		return nil, mapBoardError(err)
	}
	return board, nil
}

func (r *BoardRepo) GetBoards(ctx context.Context, ownerID int64) ([]*domain.Board, error) {
	rows, err := r.db.QueryContext(ctx,
		`
		SELECT id, owner_id, title, created_at, updated_at
		FROM boards
		WHERE owner_id = ?
		ORDER BY created_at DESC
		`,
		ownerID,
	)
	if err != nil {
		return nil, mapBoardError(err)
	}
	defer rows.Close()
	boards := make([]*domain.Board, 0)
	for rows.Next() {
		board, err := scanBoard(rows)
		if err != nil {
			return nil, mapBoardError(err)
		}
		boards = append(boards, board)
	}

	if err := rows.Err(); err != nil {
		return nil, mapBoardError(err)
	}

	return boards, nil
}

func (r *BoardRepo) GetBoard(ctx context.Context, ownerID int64, id int64) (*domain.Board, error) {
	row := r.db.QueryRowContext(ctx,
		`
		SELECT id, owner_id, title, created_at, updated_at
		FROM boards
		WHERE owner_id = ?
		AND id = ?
		`,
		ownerID,
		id,
	)
	board, err := scanBoard(row)
	if err != nil {
		return nil, mapBoardError(err)
	}
	return board, nil
}

func (r *BoardRepo) UpdateBoard(ctx context.Context, ownerID int64, board *domain.Board) (*domain.Board, error) {
	row := r.db.QueryRowContext(ctx,
		`
		UPDATE boards
		SET title = ?, updated_at = CURRENT_TIMESTAMP
		WHERE owner_id = ?
		AND id = ?
		RETURNING id, owner_id, title, created_at, updated_at
		`,
		board.Title,
		ownerID,
		board.ID,
	)
	board, err := scanBoard(row)
	if err != nil {
		return nil, mapBoardError(err)
	}
	return board, nil
}

func (r *BoardRepo) DeleteBoard(ctx context.Context, ownerID int64, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM boards WHERE owner_id = ? AND id = ?`,
		ownerID,
		id,
	)
	if err != nil {
		return mapBoardError(err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return mapBoardError(err)
	}
	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanBoard(s scanner) (*domain.Board, error) {
	var board domain.Board
	var createdAt, updatedAt string
	err := s.Scan(&board.ID, &board.OwnerID, &board.Title, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	board.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}
	board.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, err
	}
	return &board, nil
}

func mapBoardError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
