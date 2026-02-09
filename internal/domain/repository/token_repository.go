package repository

import (
	"context"

	"github.com/Pkra99/go_auth/internal/domain/entity"
)

// TokenRepository defines the interface for token data operations
type TokenRepository interface {

	Create(ctx context.Context, token *entity.Token) error

	GetByToken(ctx context.Context, tokenString string) (*entity.Token, error)

	GetByUserID(ctx context.Context, userID string) ([]*entity.Token, error)

	Revoke(ctx context.Context, tokenID string) error

	RevokeAllByUserID(ctx context.Context, userID string) error

	Delete(ctx context.Context, tokenID string) error

	DeleteExpired(ctx context.Context) error
}
