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

type sessionRepository struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) repository.SessionRepository {
	return &sessionRepository{db: db}
}

// Session creation

func (r *sessionRepository) Create(ctx context.Context, session *entity.Session) error {
	query := `INSERT INTO sessions (ID, User_ID, Token, CreatedAt, UpdatedAt)
			  VALUES ($1, $2, $3, $4, $5)`
	now := time.Now()
	session.CreatedAt = now
	session.UpdatedAt = now

	_, err := r.db.Exec(ctx, query,
		session.ID,
		session.UserID,
		session.Token,
		session.CreatedAt,
		session.UpdatedAt)

	return err

}

// Get session by id

func (r *sessionRepository) GetByID(ctx context.Context, sessionID string) (*entity.Session, error) {
	query := `SELECT ID, User_ID, Token, CreatedAt, UpdatedAt
			  FROM sessions
			  WHERE ID = $1`
	session := &entity.Session{}
	err := r.db.QueryRow(ctx, query, sessionID).Scan(
		&session.ID,
		&session.UserID,
		&session.Token,
		&session.CreatedAt,
		&session.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErrors.ErrSessionNotFound
		}
		return nil, err
	}

	return session, nil
}

// Get session by UserID

func (r *sessionRepository) GetByUserID(ctx context.Context, UserID string) ([]*entity.Session, error) {
	query := `SELECT ID, UserID, Token, CreatedAt, UpdatedAt
			  FROM sessions
			  WHERE userID = $1
			  ORDER BY CreatedAt DESC`

	rows, err := r.db.Query(ctx, query, UserID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*entity.Session

	for rows.Next() {
		session := &entity.Session{}
		err := rows.Scan(
			&session.ID,
			&session.UserID,
			&session.Token,
			&session.CreatedAt,
			&session.UpdatedAt)

		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// Get sessiong by token

func (r *sessionRepository) GetByToken(ctx context.Context, token string) (*entity.Session, error) {
	query := `SELECT ID, UserID, Token, CreatedAt, UpdatedAt
			  FROM sessions
			  WHERE Token = $1`

	session := &entity.Session{}

	err := r.db.QueryRow(ctx, query, token).Scan(
		&session.ID,
		&session.UserID,
		&session.Token,
		&session.CreatedAt,
		&session.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErrors.ErrSessionNotFound
		}
		return nil, err
	}
	return session, nil
}

// Delete Session by SessionID

func (r *sessionRepository) Delete(ctx context.Context, sessionID string) error {
	query := `DELETE FROM sessions WHERE ID = $1`

	result, err := r.db.Exec(ctx, query, sessionID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return appErrors.ErrSessionNotFound
	}
	return nil
}

// Delete Session by UserID]

func (r *sessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	query := `DELETE FROM sessions WHERE User_ID = $1`

	_, err := r.db.Exec(ctx, query, userID)
	return err
}
