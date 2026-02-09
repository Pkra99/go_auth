package useCase

import (
	"context"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/jwt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/Pkra99/go_auth/pkg/validator"
)

type VerifyTokenUseCase struct {
	tokenRepo repository.TokenRepository
}

func NewVerifyTokenUseCase(
	tokenRepo repository.TokenRepository,
) *VerifyTokenUseCase {
	return &VerifyTokenUseCase{
		tokenRepo: tokenRepo,
	}
}

func (uc *VerifyTokenUseCase) Execute(ctx context.Context, req *dto.VerifyTokenRequest) (*dto.VerifyTokenResponse, error) {
	// 1. Validate token format 

	v := validator.New()
	v.ValidateRequired("token", req.Token)

	if v.HasErrors() {
		return nil, appErrors.ValidationError(v.Errors().Error())
	}

	// 2. Verify token signature using JWTService.VerifyToken

	claims, err := jwt.VerifyToken(req.Token)
	if err != nil {
		return nil, appErrors.Unauthorized("Invalid or expired token")
	}

	// 3. Extract claims (userID) from token

	userID := claims.UserID

	// 4. Check if token exists in database (for revocation check)

	storedToken, err := uc.tokenRepo.GetByToken(ctx, req.Token)
	if err != nil {
		// Token not in database - this might be an access token (not stored)
		// For access tokens, just return valid with the userID from claims
		return &dto.VerifyTokenResponse{
			Valid:  true,
			UserID: userID,
		}, nil
	}

	// 5. Check if token is revoked using TokenRepository.GetByToken

	if storedToken.Revoked {
		return nil, appErrors.Unauthorized("Token has been revoked")
	}

	// 6. Return validation result with user info (userID, valid)

	return &dto.VerifyTokenResponse{
		Valid:  true,
		UserID: userID,
	}, nil
}
