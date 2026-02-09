package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/Pkra99/go_auth/internal/domain/entity"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tokenRepository implements repository.TokenRepository
type tokenRepository struct {
	db *pgxpool.Pool
}

// NewTokenRepository creates a new token repository instance
func NewTokenRepository(db *pgxpool.Pool) repository.TokenRepository {
	return &tokenRepository{db: db}
}

// Token creation
func (r *tokenRepository) Create(ctx context.Context, token *entity.Token) error {
	query := `INSERT INTO tokens (ID, User_ID, Token, ExpiresAT, Revoked, CreatedAT, UpdatedAT)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`
	
	now := time.Now()
	token.CreatedAt = now
	token.UpdatedAt = now

	_, err := r.db.Exec(ctx, query,
		token.ID,
 		token.UserID,
 		token.Token,
 		token.ExpiresAt,
 		token.Revoked,
 		token.CreatedAt,
 		token.UpdatedAt,
	)
	return err
}

// Get token by tokenString

func(r *tokenRepository) GetByToken(ctx context.Context, tokenString string) (*entity.Token, error) {
	query := `SELECT ID, User_ID, token, ExpiresAt, Revoked, CreatedAt, UpdatedAt
			  FROM tokens
			  WHERE ID = $1`
	
	token := &entity.Token{}

	err := r.db.QueryRow(ctx, query, tokenString).Scan(
		&token.ID,
 		&token.UserID,
 		&token.Token,
 		&token.ExpiresAt,
 		&token.Revoked,
 		&token.CreatedAt,
 		&token.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErrors.ErrTokenInvalid
		}
		return nil, err
	}
	return token, nil
}

// Get token by User ID

func(r *tokenRepository) GetByUserID(ctx context.Context, UserID string) ([]*entity.Token, error) {
	query := `SELECT ID, User_ID, token, ExpiresAt, Revoked, CreatedAt, UpdatedAt
			  FROM tokens
			  WHERE User_ID = $1
			  ORDER BY CreatedAT DESC`
	
	rows, err := r.db.Query(ctx, query, UserID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []*entity.Token
	for rows.Next() {
		token := &entity.Token{}
		err := rows.Scan(
			&token.ID,
 			&token.UserID,
 			&token.Token,
 			&token.ExpiresAt,
 			&token.Revoked,
 			&token.CreatedAt,
 			&token.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, rows.Err()
}

// Revoke token by token ID

func(r *tokenRepository) Revoke(ctx context.Context, tokenID string) error {
	query := `Update tokens
			  set Revoked = true, updatedAt = $1
			  where ID = $2`
	
	result, err := r.db.Exec(ctx, query, time.Now(), tokenID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return appErrors.ErrTokenInvalid
	}

	return nil
}

// Revoke all token by User ID

func(r *tokenRepository) RevokeAllByUserID(ctx context.Context, UserID string) error {
	query := `UPDATE tokens
			  SET Revoked = true,  UpdatedAt = $1
			  WHERE User_ID = $2 AND Revoked = false`
	_, err := r.db.Exec(ctx, query, time.Now(), UserID)
	
	if err != nil {
		return err
	}
	return nil
}

 // Delete removes a token by its ID

func(r *tokenRepository) Delete(ctx context.Context, tokenID string) error {
	query := `DELETE FROM tokens WHERE ID = $1`
	
	result, err := r.db.Exec(ctx, query, tokenID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return appErrors.ErrTokenInvalid
	}

	return nil
}

// DeleteExpired removes all expired tokens

func(r *tokenRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM tokens WHERE ExpiresAt < $1`

	_, err := r.db.Exec(ctx, query, time.Now())
	return err
}
