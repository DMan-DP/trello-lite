package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"trello-lite/internal/domain"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func scanUser(row *sql.Row) (*domain.User, error) {
	var user domain.User
	var createdAt string
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &createdAt)
	if err != nil {
		return nil, err
	}
	user.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) CreateUser(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		`
		INSERT INTO users (email, password_hash)
		VALUES (?, ?)
		RETURNING id, email, password_hash, created_at
		`,
		email,
		passwordHash,
	)
	user, err := scanUser(row)
	if err != nil {
		return nil, mapUserError(err)
	}
	return user, nil
}

func (r *UserRepo) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		`
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = ?
		`,
		email,
	)
	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func mapUserError(err error) error {
	if sqliteError, ok := errors.AsType[*sqlite.Error](err); ok {
		switch sqliteError.Code() {
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
			return domain.ErrEmailAlreadyExists
		}
	}
	return err
}
