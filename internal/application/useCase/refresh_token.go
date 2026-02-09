package useCase

import (
	"context"
	"time"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/entity"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/jwt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/Pkra99/go_auth/pkg/validator"
	"github.com/google/uuid"
)

type RefreshTokenUseCase struct {
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
}

func NewRefreshTokenUseCase(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	// 1. Validate refresh token format

	v := validator.New()
	v.ValidateRequired("refresh_token", req.RefreshToken)

	if v.HasErrors() {
		return nil, appErrors.ValidationError(v.Errors().Error())
	}

	// 2. Verify refresh token signature using JWTService.VerifyToken

	claims, err := jwt.VerifyToken(req.RefreshToken)
	if err != nil {
		return nil, appErrors.Unauthorized("Invalid or expired refresh token")
	}

	// 3. Extract claims (userID) from token

	userID := claims.UserID

	// 4. Find token in database using TokenRepository.GetByToken

	storedToken, err := uc.tokenRepo.GetByToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, appErrors.Unauthorized("Refresh token not found")
	}

	// 5. Check if token is revoked or expired

	if storedToken.Revoked {
		return nil, appErrors.Unauthorized("Refresh token has been revoked")
	}

	if time.Now().After(storedToken.ExpiresAt) {
		return nil, appErrors.Unauthorized("Refresh token has expired")
	}

	// 6. Generate new access token using JWTService

	newAccessToken, err := jwt.GenerateToken(userID)
	if err != nil {
		return nil, appErrors.InternalServer("Failed to generate new access token")
	}

	// 7. Rotate refresh token (generate new, revoke old)

	err = uc.tokenRepo.Revoke(ctx, storedToken.ID)
	if err != nil {
		return nil, appErrors.InternalServer("Failed to revoke old refresh token")
	}

	newRefreshToken, err := jwt.GenerateToken(userID)
	if err != nil {
		return nil, appErrors.InternalServer("Failed to generate new refresh token")
	}

	newTokenEntity := &entity.Token{
		ID:        uuid.New().String(),
		UserID:    userID,
		Token:     newRefreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = uc.tokenRepo.Create(ctx, newTokenEntity)
	if err != nil {
		return nil, appErrors.InternalServer("Failed to save new refresh token")
	}

	// 8. Return new access token and new refresh token

	return &dto.RefreshTokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
