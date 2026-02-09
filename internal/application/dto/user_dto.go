package dto

import "time"

type GetProfileRequest struct {
	// UserID comes from JWT context, not request body
}

type GetProfileResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateProfileRequest struct {
	Name  *string `json:"name,omitempty"` // Pointer allows partial updates
	Email *string `json:"email,omitempty"`
}

type UpdateProfileResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=8"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type ChangePasswordResponse struct {
	Message string `json:"message"`
}

type DeleteAccountRequest struct {
	Password string `json:"password" validate:"required"` 
}

type DeleteAccountResponse struct {
	Message string `json:"message"`
}
