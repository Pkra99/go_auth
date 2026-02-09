package useCase

import (
	"context"
	"time"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/domain/repository"
	"github.com/Pkra99/go_auth/internal/infrastructure/security/bcrypt"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
)

var (
	ErrInvalidUserID    = appErrors.BadRequest("invalid user ID")
	ErrUserNotFound     = appErrors.NotFound("user not found")
	ErrEmailExists      = appErrors.Conflict("email already registered")
	ErrInvalidPassword  = appErrors.Unauthorized("invalid password")
	ErrPasswordMismatch = appErrors.BadRequest("passwords do not match")
)

type UserProfileUseCase struct {
	userRepo repository.UserRepository
}

func NewUserProfileUseCase(userRepo repository.UserRepository) *UserProfileUseCase {
	return &UserProfileUseCase{
		userRepo: userRepo,
	}
}

// GetProfile retrieves user profile by ID
func (uc *UserProfileUseCase) GetProfile(ctx context.Context, userID string) (*dto.GetProfileResponse, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return &dto.GetProfileResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// UpdateProfile updates user name and/or email
func (uc *UserProfileUseCase) UpdateProfile(ctx context.Context, userID string, req *dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Apply partial updates
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil && *req.Email != user.Email {
		exists, _ := uc.userRepo.ExistsByEmail(ctx, *req.Email)
		if exists {
			return nil, ErrEmailExists
		}
		user.Email = *req.Email
	}

	user.UpdatedAt = time.Now()

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &dto.UpdateProfileResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (uc *UserProfileUseCase) ChangePassword(ctx context.Context, userID string, req *dto.ChangePasswordRequest) (*dto.ChangePasswordResponse, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	if req.NewPassword != req.ConfirmPassword {
		return nil, ErrPasswordMismatch
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.ComparePassword(req.CurrentPassword, user.Password); err != nil {
		return nil, ErrInvalidPassword
	}

	hashedPassword, err := bcrypt.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}
	user.Password = hashedPassword
	user.UpdatedAt = time.Now()

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &dto.ChangePasswordResponse{
		Message: "Password changed successfully",
	}, nil
}

func (uc *UserProfileUseCase) DeleteAccount(ctx context.Context, userID string, req *dto.DeleteAccountRequest) (*dto.DeleteAccountResponse, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.ComparePassword(req.Password, user.Password); err != nil {
		return nil, ErrInvalidPassword
	}

	if err := uc.userRepo.Delete(ctx, user.ID); err != nil {
		return nil, err
	}

	return &dto.DeleteAccountResponse{
		Message: "User deleted successfully",
	}, nil
}
