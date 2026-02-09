package useCase

import (
	"context"
	"time"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/entity"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/bcrypt"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/jwt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/Pkra99/go_auth/pkg/validator"
	"github.com/google/uuid"
)

type LoginUseCase struct {
	userRepo    repository.UserRepository
	tokenRepo   repository.TokenRepository
	sessionRepo repository.SessionRepository
}

func NewLoginUseCase(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	sessionRepo repository.SessionRepository,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		tokenRepo:   tokenRepo,
		sessionRepo: sessionRepo,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// 1: Validate input

	v := validator.New()
	v.ValidateRequired("email", req.Email)
	v.ValidateEmail("email", req.Email)
	v.ValidateRequired("password", req.Password)

	if v.HasErrors() {
		return nil, appErrors.ValidationError(v.Errors().Error())
	}

	// 2: Find user by email

	user, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, appErrors.Unauthorized("Invalid email or password")
	}

	// 3: Compare password with stored hash

	err = bcrypt.ComparePassword(req.Password, user.Password)
	if err != nil {
		return nil, appErrors.Unauthorized("Invalid email or password")
	}

	// 4: Generate access token

	accessToken, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return nil, appErrors.InternalServer("failed to generate access token")
	}

	// 5: Generate refresh token

	refreshToken, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return nil, appErrors.InternalServer("failed to generate refresh token")
	}

	// 6: Save refresh token to database

	tokenEntity := &entity.Token{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}

	err = uc.tokenRepo.Create(ctx, tokenEntity)
	if err != nil {
		return nil, appErrors.InternalServer("failed to save token")
	}

	// 7: Create session

	sessionEntity := &entity.Session{
		ID:     uuid.New().String(),
		UserID: user.ID,
		Token:  accessToken,
	}

	err = uc.sessionRepo.Create(ctx, sessionEntity)
	if err != nil {
		return nil, appErrors.InternalServer("failed to create session")
	}

	// 8: Return response

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	}, nil

}
