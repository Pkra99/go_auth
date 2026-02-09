package postgres

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/Pkra99/go_auth/internal/domain/entity"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) repository.UserRepository {
 	return &userRepository{db: db}
}

// create inserts a new user into db
// Create func belongs to userRepo and take ctx and user as parameter and returns only error
// defin query to insert into users table with values
// create now variable with current time
// execute query using db.Exec
// error handling and return nil

func(r *userRepository) Create(ctx context.Context, user *entity.User) error {
	query := `INSERT INTO users (ID, Name, Email, Password, CreatedAt, UpdatedAt)
			  VALUES ($1, $2, $3, $4, $5, $6)`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.db.Exec(ctx, query,
		user.ID,
		user.Name,
		user.Email,
		user.Password,
		user.CreatedAt,
		user.UpdatedAt,)
	
	if err != nil {
		log.Fatalf("Error creating user %v", err)
		return err
	}
	return nil
}

func(r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT ID, Name, Email, Password, CreatedAt, UpdatedAt
			  FROM users
			  WHERE Email = $1`
	
	user := &entity.User{}
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
 		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErrors.ErrUserNotFound
 		}
 		return nil, err
 	}
	return user, nil
}

func(r *userRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	query := `SELECT ID, Name, Email, Password, CreatedAt, UpdatedAt
			  FROM users
			  WHERE ID = $1`
	
	user := &entity.User{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
 		if errors.Is(err, pgx.ErrNoRows) {
			return nil, appErrors.ErrUserNotFound
 		}
 		return nil, err
 	}
	return user, nil
}

func(r *userRepository) Update(ctx context.Context, user *entity.User) (error) {
	query := `UPDATE users
			  SET Name = $1, Email = $2, Pasword = $3, UpdatedAt = $4
			  WHERE ID = $5`
	
    user.UpdatedAt = time.Now()

	result, err := r.db.Exec(ctx, query,
		user.Name,
 		user.Email,
 		user.Password,
 		user.UpdatedAt,
 		user.ID,)
	
	if err != nil {
 		return nil
 	}

	if result.RowsAffected() == 0 {
		return appErrors.ErrUserNotFound
	}

	return nil
}

func(r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXITS(SELECT 1 FROM users WHERE Email = $1)`
	var exits bool
	err := r.db.QueryRow(ctx, query, email).Scan(&exits)
	if err != nil {
		return false, nil
	} 
	return exits, nil
}

func(r *userRepository) Delete(ctx context.Context, ID string) error {
	query := `DELETE FROM users
			  WHERE ID = $1`
	
	result, err := r.db.Exec(ctx, query, ID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return appErrors.ErrUserNotFound
	} 
	
	return nil
}


