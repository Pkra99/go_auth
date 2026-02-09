package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/application/useCase"
	"github.com/Pkra99/go_auth/internal/delivery/http/middleware"
	"github.com/Pkra99/go_auth/internal/delivery/http/response"
	appErrors "github.com/Pkra99/go_auth/pkg/errors"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userProfileUseCase *useCase.UserProfileUseCase
}

// NewUserHandler creates a new UserHandler with injected dependencies
func NewUserHandler(userProfileUseCase *useCase.UserProfileUseCase) *UserHandler {
	return &UserHandler{
		userProfileUseCase: userProfileUseCase,
	}
}

// - Extract userID from context (set by auth middleware)
//     userID, ok := middleware.GetUserIDFromContext(r.Context())
//     if !ok { response.Unauthorized(w, "..."); return }
// - Call userProfileUseCase.GetProfile(ctx, userID)
// - Return response.Success(w, result) or response.Error(w, err)

func (u *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, appErrors.Unauthorized("unauthorized"))
		return
	}
	result, err := u.userProfileUseCase.GetProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, result)
}

// - Extract userID from context
// - Parse JSON body into dto.UpdateProfileRequest
// - Call userProfileUseCase.UpdateProfile(ctx, userID, req)
// - Return response.Success(w, result) or response.Error(w, err)

func (u *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, appErrors.Unauthorized("unauthorized"))
		return
	}

	var req dto.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, appErrors.BadRequest("invalid request body"))
		return
	}

	result, err := u.userProfileUseCase.UpdateProfile(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, result)
}

// - Extract userID from context
// - Parse JSON body into dto.ChangePasswordRequest
// - Validate: NewPassword == ConfirmPassword (or do in use case)
// - Call userProfileUseCase.ChangePassword(ctx, userID, req)
// - Return response.Success(w, result) or response.Error(w, err)

func (u *UserHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, appErrors.Unauthorized("unauthorized"))
		return
	}

	var req dto.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, appErrors.BadRequest("invalid request body"))
		return
	}

	result, err := u.userProfileUseCase.ChangePassword(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, result)
}

// - Extract userID from context
// - Parse JSON body into dto.DeleteAccountRequest (contains password)
// - Call userProfileUseCase.DeleteAccount(ctx, userID, req)
// - Return response.NoContent(w) or response.Error(w, err)

func (u *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		response.Error(w, appErrors.Unauthorized("unauthorized"))
		return
	}

	var req dto.DeleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, appErrors.BadRequest("invalid request body"))
		return
	}

	_, err := u.userProfileUseCase.DeleteAccount(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.NoContent(w)
}
