package service

import (
	"context"

	"blog-server/internal/account/repository"
)

type SessionService interface {
	CleanupExpired(ctx context.Context) error
}

type sessionService struct {
	repo *repository.SessionRepo
}

func NewSessionService(repo *repository.SessionRepo) SessionService {
	return &sessionService{repo: repo}
}

func (s *sessionService) CleanupExpired(ctx context.Context) error {
	return s.repo.CleanupExpired(ctx)
}
