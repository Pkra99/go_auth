package useCase

import (
	"context"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/jwt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
	"github.com/Pkra99/go_auth/pkg/validator"
)

type LogoutUseCase struct {
	tokenRepo   repository.TokenRepository
	sessionRepo repository.SessionRepository
}

func NewLogoutUseCase(
	tokenRepo repository.TokenRepository,
	sessionRepo repository.SessionRepository,
) *LogoutUseCase {
	return &LogoutUseCase{
		tokenRepo:   tokenRepo,
		sessionRepo: sessionRepo,
	}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, req *dto.LogoutRequest) (bool, error) {
	// 1. Validate input (access token or session ID)

	v := validator.New()
	v.ValidateRequired("access_token", req.AccessToken)
	v.ValidateRequired("session_id", req.SessionID)

	if v.HasErrors() {
		return false, appErrors.ValidationError(v.Errors().Error())
	}

	// 2. Extract userID from token claims

	claims, err := jwt.VerifyToken(req.AccessToken)
	if err != nil {
		return false, appErrors.Unauthorized("Invalid or expired token")
	}

	userID := claims.UserID

	// 3. Revoke the current access token

	storedToken, err := uc.tokenRepo.GetByToken(ctx, req.AccessToken)
	if err == nil && storedToken != nil {
		_ = uc.tokenRepo.Revoke(ctx, storedToken.ID)
	}

	// 4. Delete current session using SessionRepository.Delete

	err = uc.sessionRepo.Delete(ctx, req.SessionID)
	if err != nil {
		return false, appErrors.InternalServer("Failed to delete session")
	}

	// 5. Revoke all tokens for user using TokenRepository.RevokeAllByUserID

	err = uc.tokenRepo.RevokeAllByUserID(ctx, userID)
	if err != nil {
		return false, appErrors.InternalServer("Failed to revoke tokens")
	}

	// 6. Delete all sessions for user using SessionRepository.DeleteByUserID

	err = uc.sessionRepo.DeleteByUserID(ctx, userID)
	if err != nil {
		return false, appErrors.InternalServer("Failed to delete user sessions")
	}

	// 6. Return success response
	return true, nil

}
