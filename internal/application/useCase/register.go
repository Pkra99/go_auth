package useCase

import (
	"context"
	"time"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/entity"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/bcrypt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/Pkra99/go_auth/pkg/validator"
	"github.com/google/uuid"
)

type RegisterUseCase struct {
	userRepo    repository.UserRepository
	tokenRepo   repository.TokenRepository
	sessionRepo repository.SessionRepository
}

func NewRegisterUseCase(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	sessionRepo repository.SessionRepository,
) *RegisterUseCase {
	return &RegisterUseCase{
		userRepo:    userRepo,
		tokenRepo:   tokenRepo,
		sessionRepo: sessionRepo,
	}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	// 1. Validate input (name, email, password)

	v := validator.New()
	v.ValidateRequired("name", req.Name)
	v.ValidateMinLength("name", req.Name, 3)
	v.ValidateRequired("email", req.Email)
	v.ValidateEmail("email", req.Email)
	v.ValidateRequired("password", req.Password)
	v.ValidateMinLength("password", req.Password, 8)

	if v.HasErrors() {
		return nil, appErrors.ValidationError(v.Errors().Error())
	}

	// 2. Check if email already exists using UserRepository.ExistsByEmail

	if exists, err := uc.userRepo.ExistsByEmail(ctx, req.Email); err != nil {
		return nil, err
	} else if exists {
		return nil, appErrors.ErrUserExists
	}

	// 3. Hash the password using bcrypt

	hashedPassword, err := bcrypt.HashPassword(req.Password)
	if err != nil {
		return nil, appErrors.InternalServer("Failed hashing password")
	}

	// 4. Generate UUID for new user

	id := uuid.New().String()

	// 5. Create User entity with hashed password

	userEntity := &entity.User{
		ID:        id,
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 6. Save user to database using UserRepository.Create

	err = uc.userRepo.Create(ctx, userEntity)
	if err != nil {
		return nil, appErrors.InternalServer("Failed to save user to DB")
	}

	// 7. Return success response (user ID, email) - exclude password

	return &dto.RegisterResponse{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
	}, nil
}
