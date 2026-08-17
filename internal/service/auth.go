package service

import (
	"context"
	"errors"
	"trello-lite/internal/auth"
	"trello-lite/internal/domain"
	"trello-lite/internal/repository"
)

type AuthService struct {
	userRepo *repository.UserRepo
	jwt      *auth.JWTService
}

func NewAuthService(userRepo *repository.UserRepo, jwt *auth.JWTService) *AuthService {
	return &AuthService{userRepo: userRepo, jwt: jwt}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	return s.userRepo.CreateUser(ctx, email, passwordHash)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", auth.ErrInvalidCredentials
		}
		return "", err
	}
	err = auth.VerifyPassword(user.PasswordHash, password)
	if err != nil {
		return "", auth.ErrInvalidCredentials
	}
	token, err := s.jwt.IssueToken(user.ID)
	if err != nil {
		return "", err
	}
	return token, nil
}
