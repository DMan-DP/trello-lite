package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"trello-lite/internal/domain"
)

type CardRepo struct {
	db *sql.DB
}

func NewCardRepo(db *sql.DB) *CardRepo {
	return &CardRepo{db: db}
}

func (r *CardRepo) CreateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error) {
	row := r.db.QueryRowContext(ctx,
		`
		INSERT INTO cards (list_id, title, description, position)
		SELECT
			lists.id,
			?,
			?,
			(SELECT COALESCE(MAX(position), -1) + 1 FROM cards WHERE list_id = lists.id)
		FROM lists
		JOIN boards ON boards.id = lists.board_id
		WHERE lists.id = ?
		AND boards.owner_id = ?
		RETURNING id, list_id, title, description, position, created_at, updated_at
		`,
		card.Title,
		card.Description,
		card.ListID,
		userID,
	)
	card, err := scanCard(row)
	if err != nil {
		return nil, mapCardError(err)
	}
	return card, nil
}

func (r *CardRepo) GetCards(ctx context.Context, userID int64, listID int64) ([]*domain.Card, error) {
	rows, err := r.db.QueryContext(ctx,
		`
		SELECT cards.id, cards.list_id, cards.title, cards.description, cards.position, cards.created_at, cards.updated_at
		FROM cards
		JOIN lists ON lists.id = cards.list_id
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND lists.id = ?
		ORDER BY cards.position, cards.id
		`,
		userID,
		listID,
	)
	if err != nil {
		return nil, mapCardError(err)
	}
	defer rows.Close()

	cards := make([]*domain.Card, 0)
	for rows.Next() {
		card, err := scanCard(rows)
		if err != nil {
			return nil, mapCardError(err)
		}
		cards = append(cards, card)
	}

	if err := rows.Err(); err != nil {
		return nil, mapCardError(err)
	}

	return cards, nil
}

func (r *CardRepo) GetCardsByBoardID(ctx context.Context, userID int64, boardID int64) ([]*domain.Card, error) {
	rows, err := r.db.QueryContext(ctx,
		`
		SELECT cards.id, cards.list_id, cards.title, cards.description, cards.position, cards.created_at, cards.updated_at
		FROM cards
		JOIN lists ON lists.id = cards.list_id
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND lists.board_id = ?
		ORDER BY lists.position, lists.id, cards.position, cards.id
		`,
		userID,
		boardID,
	)

	if err != nil {
		return nil, mapCardError(err)
	}
	defer rows.Close()

	cards := make([]*domain.Card, 0)
	for rows.Next() {
		card, err := scanCard(rows)
		if err != nil {
			return nil, mapCardError(err)
		}
		cards = append(cards, card)
	}

	if err := rows.Err(); err != nil {
		return nil, mapCardError(err)
	}

	return cards, nil
}

func (r *CardRepo) GetCard(ctx context.Context, userID int64, id int64) (*domain.Card, error) {
	row := r.db.QueryRowContext(ctx,
		`
		SELECT cards.id, cards.list_id, cards.title, cards.description, cards.position, cards.created_at, cards.updated_at
		FROM cards
		JOIN lists ON lists.id = cards.list_id
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND cards.id = ?
		`,
		userID,
		id,
	)
	card, err := scanCard(row)
	if err != nil {
		return nil, mapCardError(err)
	}
	return card, nil
}

func (r *CardRepo) UpdateCard(ctx context.Context, userID int64, card *domain.Card) (*domain.Card, error) {
	row := r.db.QueryRowContext(ctx,
		`
		UPDATE cards
		SET title = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		AND EXISTS (
			SELECT 1 FROM lists
			JOIN boards ON boards.id = lists.board_id
			WHERE boards.owner_id = ?
			AND lists.id = cards.list_id
		)
		RETURNING id, list_id, title, description, position, created_at, updated_at
		`,
		card.Title,
		card.Description,
		card.ID,
		userID,
	)
	card, err := scanCard(row)
	if err != nil {
		return nil, mapCardError(err)
	}
	return card, nil
}

func (r *CardRepo) MoveCard(ctx context.Context, userID int64, id int64, listID int64, position int64) (*domain.Card, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, mapCardError(err)
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx,
		`
		SELECT cards.id, cards.list_id, cards.title, cards.description, cards.position, cards.created_at, cards.updated_at, lists.board_id
		FROM cards
		JOIN lists ON lists.id = cards.list_id
		JOIN boards ON boards.id = lists.board_id
		WHERE boards.owner_id = ?
		AND cards.id = ?
		`,
		userID,
		id,
	)

	// parse created_at and updated_at because we get card with board_id
	card := &domain.Card{}
	var boardID int64
	var createdAt, updatedAt string
	err = row.Scan(&card.ID, &card.ListID, &card.Title, &card.Description, &card.Position, &createdAt, &updatedAt, &boardID)

	if err != nil {
		return nil, mapCardError(err)
	}

	card.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}

	card.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, err
	}

	// if card moved to another list
	if card.ListID != listID {
		row = tx.QueryRowContext(ctx,
			`
			SELECT lists.id
			FROM lists
			JOIN boards ON boards.id = lists.board_id
			WHERE lists.id = ?
			AND boards.owner_id = ?
			AND lists.board_id = ?
			`,
			listID,
			userID,
			boardID,
		)
		var targetListID int64
		if err := row.Scan(&targetListID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, domain.ErrListNotFound
			}
			return nil, mapCardError(err)
		}

		// update position of cards in the target list
		_, updateErr := tx.ExecContext(ctx,
			`
			UPDATE cards SET position = position + 1
			WHERE list_id = ?
			AND position >= ?
			`,
			targetListID,
			position,
		)

		if updateErr != nil {
			return nil, mapCardError(updateErr)
		}

		// update position of cards in the current list
		_, updateErr = tx.ExecContext(ctx,
			`
			UPDATE cards SET position = position - 1
			WHERE list_id = ?
			AND position > ?
			`,
			card.ListID,
			card.Position,
		)

		if updateErr != nil {
			return nil, mapCardError(updateErr)
		}

		// move card to the target list
		row = tx.QueryRowContext(ctx,
			`
			UPDATE cards
			SET list_id = ?, updated_at = CURRENT_TIMESTAMP, position = ?
			WHERE id = ?
			RETURNING id, list_id, title, description, position, created_at, updated_at
			`,
			targetListID,
			position,
			id,
		)

		card, err = scanCard(row)
		if err != nil {
			return nil, mapCardError(err)
		}

		// if card moved to the same list but changed position
	} else if card.Position != position {
		var updateErr error

		// if card position is greater than new position
		if card.Position > position {
			_, updateErr = tx.ExecContext(ctx,
				`
				UPDATE cards
				SET position = position + 1
				WHERE list_id = ?
				AND id != ?
				AND position >= ?
				AND position < ?
				`,
				card.ListID,
				id,
				position,
				card.Position,
			)

			// if card position is less than new position
		} else {
			_, updateErr = tx.ExecContext(ctx,
				`
				UPDATE cards
				SET position = position - 1
				WHERE list_id = ?
				AND id != ?
				AND position <= ?
				AND position > ?
				`,
				card.ListID,
				id,
				position,
				card.Position,
			)
		}

		if updateErr != nil {
			return nil, mapCardError(updateErr)
		}

		row := tx.QueryRowContext(
			ctx,
			`
			UPDATE cards
			SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
			AND EXISTS (
				SELECT 1 FROM lists
				JOIN boards ON boards.id = lists.board_id
				WHERE boards.owner_id = ?
				AND lists.id = cards.list_id
			)
			RETURNING id, list_id, title, description, position, created_at, updated_at
			`,
			position,
			id,
			userID,
		)

		card, err = scanCard(row)
		if err != nil {
			return nil, mapCardError(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, mapCardError(err)
	}
	return card, nil
}

func (r *CardRepo) DeleteCard(ctx context.Context, userID int64, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`
		DELETE FROM cards
		WHERE id = ?
		AND EXISTS (
			SELECT 1 FROM lists
			JOIN boards ON boards.id = lists.board_id
			WHERE boards.owner_id = ?
			AND lists.id = cards.list_id
		)
		`,
		id,
		userID,
	)
	if err != nil {
		return mapCardError(err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return mapCardError(err)
	}
	if rowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanCard(s scanner) (*domain.Card, error) {
	var card domain.Card
	var createdAt, updatedAt string
	err := s.Scan(&card.ID, &card.ListID, &card.Title, &card.Description, &card.Position, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	card.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}
	card.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, err
	}
	return &card, nil
}

func mapCardError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
