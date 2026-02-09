package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Pkra99/go_auth/internal/application/dto"
	"github.com/Pkra99/go_auth/internal/application/useCase"
)

// AuthHandler handles all authentication-related HTTP requests

// Dependencies:
// - RegisteruseCase
// - LoginuseCase
// - RefreshTokenuseCase
// - VerifyTokenuseCase
// - LogoutuseCase

type AuthHandler struct {
	registeruseCase     *useCase.RegisterUseCase
	loginUserCase       *useCase.LoginUseCase
	refreshTokenuseCase *useCase.RefreshTokenUseCase
	verifyTokenuseCase  *useCase.VerifyTokenUseCase
	logoutuseCase       *useCase.LogoutUseCase
}

func NewAuthHandler(
	registeruseCase *useCase.RegisterUseCase,
	loginUserCase *useCase.LoginUseCase,
	refreshTokenuseCase *useCase.RefreshTokenUseCase,
	verifyTokenuseCase *useCase.VerifyTokenUseCase,
	logoutuseCase *useCase.LogoutUseCase,
) *AuthHandler {
	return &AuthHandler{
		registeruseCase:     registeruseCase,
		loginUserCase:       loginUserCase,
		refreshTokenuseCase: refreshTokenuseCase,
		verifyTokenuseCase:  verifyTokenuseCase,
		logoutuseCase:       logoutuseCase,
	}
}

// helper function
// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsLower(strings.ToLower(s), strings.ToLower(substr)))
}

func containsLower(s, substr string) bool {
	return strings.Contains(s, substr)
}

// parseJSON parses JSON request body into the provided struct
func ParseJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// writeJSON writes a JSON response with the given status code
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// WriteError writes an error JSON response
func WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// extractToken extracts Bearer token from Authorization header
func ExtractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")

	// strings.Fields splits the string by whitespace
	parts := strings.Fields(authHeader)

	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}

// Register handles POST /api/v1/auth/register

func (a *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// Parse JSON body into dto.RegisterRequest
	var req dto.RegisterRequest
	if err := ParseJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Call registeruseCase.Execute()
	response, err := a.registeruseCase.Execute(r.Context(), &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")

		// Check error type for appropriate status code
		errMsg := err.Error()
		if contains(errMsg, "already exists") || contains(errMsg, "email exists") {
			WriteError(w, http.StatusConflict, errMsg)
		} else if contains(errMsg, "validation") {
			WriteError(w, http.StatusBadRequest, errMsg)
		} else {
			WriteError(w, http.StatusInternalServerError, errMsg)
		}

		json.NewEncoder(w).Encode(map[string]string{"error": errMsg})
		return
	}

	// Return 201 Created with user data
	WriteJSON(w, http.StatusCreated, response)
}
// 4. Implement Login handler

func (a *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	//    - Parse JSON body into dto.LoginRequest
	//    - Validate request
	//    - Call loginuseCase.Execute()
	//    - Return 200 OK with tokens and user data
	//    - Return 401 Unauthorized on invalid credentials

	var req dto.LoginRequest

	if err := ParseJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	response, err := a.loginUserCase.Execute(r.Context(), &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		errMsg := err.Error()
		if contains(errMsg, "Invalid email and pasword") || contains(errMsg, "Invalid email") {
			WriteError(w, http.StatusUnauthorized, "Invalid email or password")
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}

		json.NewEncoder(w).Encode(map[string]string{"error": errMsg})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// 5. Implement RefreshToken handler

func (a *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest

	// Try to parse from body first
	if err := ParseJSON(r, &req); err != nil {
		// If body parsing fails, try to get from cookie
		cookie, cookieErr := r.Cookie("refresh_token")
		if cookieErr != nil {
			WriteError(w, http.StatusBadRequest, "Invalid request body or missing refresh token")
			return
		}
		req.RefreshToken = cookie.Value
	}

	response, err := a.refreshTokenuseCase.Execute(r.Context(), &req)
	if err != nil {
		errMsg := err.Error()
		if contains(errMsg, "Failed") {
			WriteError(w, http.StatusInternalServerError, errMsg)
		} else {
			WriteError(w, http.StatusUnauthorized, errMsg)
		}
		return
	}

	WriteJSON(w, http.StatusOK, response)
}

// 6. Implement VerifyToken handler
func (a *AuthHandler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	token := ExtractToken(r)
	if token == "" {
		WriteError(w, http.StatusBadRequest, "Missing or invalid Authorization header")
		return
	}

	req := dto.VerifyTokenRequest{Token: token}

	response, err := a.verifyTokenuseCase.Execute(r.Context(), &req)
	if err != nil {
		errMsg := err.Error()
		if contains(errMsg, "Failed") {
			WriteError(w, http.StatusInternalServerError, errMsg)
		} else {
			WriteError(w, http.StatusUnauthorized, errMsg)
		}
		return
	}

	WriteJSON(w, http.StatusOK, response)
}

// 7. Implement Logout handler
func (a *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	token := ExtractToken(r)
	if token == "" {
		WriteError(w, http.StatusBadRequest, "Missing or invalid Authorization header")
		return
	}

	// Parse session ID from body if provided
	var req dto.LogoutRequest
	_ = ParseJSON(r, &req) // Ignore error, session_id is optional

	req.AccessToken = token

	success, err := a.logoutuseCase.Execute(r.Context(), &req)
	if err != nil {
		errMsg := err.Error()
		if contains(errMsg, "Failed") {
			WriteError(w, http.StatusInternalServerError, errMsg)
		} else {
			WriteError(w, http.StatusUnauthorized, errMsg)
		}
		return
	}

	WriteJSON(w, http.StatusOK, map[string]bool{"success": success})
}

