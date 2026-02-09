package repository

import (
	"context"

	"github.com/Pkra99/go_auth/internal/domain/entity"
)

type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session) error

	GetByID(ctx context.Context, sessionID string) (*entity.Session, error)

	GetByUserID(ctx context.Context, userID string) ([]*entity.Session, error)

	GetByToken(ctx context.Context, token string) (*entity.Session, error)

	Delete(ctx context.Context, sessionID string) error
	
	DeleteByUserID(ctx context.Context, userID string) error
}
