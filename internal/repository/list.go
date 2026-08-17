package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"trello-lite/internal/domain"
)

type ListRepo struct {
	db *sql.DB
}

func NewListRepo(db *sql.DB) *ListRepo {
	return &ListRepo{db: db}
}

func (r *ListRepo) CreateList(ctx context.Context, userID int64, list *domain.List) (*domain.List, error) {
	row := r.db.QueryRowContext(ctx,
		`
		INSERT INTO lists (board_id, title, position)
		SELECT
			boards.id,
			?,
			(SELECT COALESCE(MAX(position), -1) + 1 FROM lists WHERE board_id = boards.id)
		FROM boards
		WHERE boards.id = ?
		AND boards.owner_id = ?
		RETURNING id, board_id, title, position, created_at, updated_at
		`,
		list.Title,
		list.BoardID,
		userID,
	)
	list, err := scanList(row)
	if err != nil {
		return nil, mapListError(err)
	}
	return list, nil
}

func (r *ListRepo) GetLists(ctx context.Context, userID int64, boardID int64) ([]*domain.List, error) {
	rows, err := r.db.QueryContext(ctx,
		`
		SELECT lists.id, lists.board_id, lists.title, lists.position, lists.created_at, lists.updated_at
		FROM lists
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND lists.board_id = ?
		ORDER BY lists.position, lists.id
		`,
		userID,
		boardID,
	)
	if err != nil {
		return nil, mapListError(err)
	}
	defer rows.Close()

	lists := make([]*domain.List, 0)
	for rows.Next() {
		list, err := scanList(rows)
		if err != nil {
			return nil, mapListError(err)
		}
		lists = append(lists, list)
	}

	if err := rows.Err(); err != nil {
		return nil, mapListError(err)
	}

	return lists, nil
}

func (r *ListRepo) GetList(ctx context.Context, userID int64, id int64) (*domain.List, error) {
	row := r.db.QueryRowContext(ctx,
		`
		SELECT lists.id, lists.board_id, lists.title, lists.position, lists.created_at, lists.updated_at
		FROM lists
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND lists.id = ?
		`,
		userID,
		id,
	)
	list, err := scanList(row)
	if err != nil {
		return nil, mapListError(err)
	}
	return list, nil
}

func (r *ListRepo) UpdateList(ctx context.Context, userID int64, list *domain.List) (*domain.List, error) {
	row := r.db.QueryRowContext(ctx,
		`
		UPDATE lists
		SET title = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		AND EXISTS (
			SELECT 1 FROM boards
			WHERE boards.id = lists.board_id
			AND boards.owner_id = ?
		)
		RETURNING id, board_id, title, position, created_at, updated_at
		`,
		list.Title,
		list.ID,
		userID,
	)
	list, err := scanList(row)
	if err != nil {
		return nil, mapListError(err)
	}
	return list, nil
}

func (r *ListRepo) MoveList(ctx context.Context, userID int64, id int64, position int64) (*domain.List, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, mapListError(err)
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx,
		`
		SELECT lists.id, lists.board_id, lists.title, lists.position, lists.created_at, lists.updated_at
		FROM lists
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND lists.id = ?
		`,
		userID,
		id,
	)
	list, err := scanList(row)
	if err != nil {
		return nil, mapListError(err)
	}
	if list.Position != position {
		var updateErr error
		if list.Position > position {
			_, updateErr = tx.ExecContext(ctx,
				`
				UPDATE lists
				SET position = position + 1
				WHERE board_id = ?
				AND id != ?
				AND position >= ?
				AND position < ?
				`,
				list.BoardID,
				id,
				position,
				list.Position,
			)
		} else {
			_, updateErr = tx.ExecContext(ctx,
				`
				UPDATE lists
				SET position = position - 1
				WHERE board_id = ?
				AND id != ?
				AND position > ?
				AND position <= ?
				`,
				list.BoardID,
				id,
				list.Position,
				position,
			)
		}

		if updateErr != nil {
			return nil, mapListError(updateErr)
		}

		row := tx.QueryRowContext(
			ctx,
			`
			UPDATE lists
			SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
			AND EXISTS (
				SELECT 1 FROM boards
				WHERE boards.id = lists.board_id
				AND boards.owner_id = ?
			)
			RETURNING id, board_id, title, position, created_at, updated_at
			`,
			position,
			list.ID,
			userID,
		)

		list, err = scanList(row)
		if err != nil {
			return nil, mapListError(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, mapListError(err)
	}

	return list, nil
}

func (r *ListRepo) DeleteList(ctx context.Context, userID int64, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`
		DELETE FROM lists
			WHERE id = ?
			AND EXISTS (
				SELECT 1 FROM boards
				WHERE boards.id = lists.board_id
				AND boards.owner_id = ?
			)
		`,
		id,
		userID,
	)
	if err != nil {
		return mapListError(err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return mapListError(err)
	}
	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanList(s scanner) (*domain.List, error) {
	var list domain.List
	var createdAt, updatedAt string
	err := s.Scan(&list.ID, &list.BoardID, &list.Title, &list.Position, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	list.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}
	list.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, err
	}
	return &list, err
}

func mapListError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
