package response

import (
	"encoding/json"
	"net/http"

	appErrors "github.com/Pkra99/go_auth/pkg/errors"
)

// STEP 1: Define standard success response structure
//
// type Response struct {
//     Success bool        `json:"success"`
//     Data    interface{} `json:"data,omitempty"`
//     Error   *ErrorBody  `json:"error,omitempty"`
// }
//
// type ErrorBody struct {
//     Code    int    `json:"code"`
//     Message string `json:"message"`
// }
//

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Note: ErrorBody mirrors appErrors.AppError structure for JSON output

// STEP 2: Create JSON helper function
// - func JSON(w http.ResponseWriter, statusCode int, data interface{})
// - Set Content-Type header: w.Header().Set("Content-Type", "application/json")
// - Set status code: w.WriteHeader(statusCode)
// - Encode and write: json.NewEncoder(w).Encode(data)
// - If encoding fails, log error (don't crash)

func JSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// STEP 3: Create Success response function
// - func Success(w http.ResponseWriter, data interface{})
//     - Calls JSON with 200 and Response{Success: true, Data: data}
//
// - func Created(w http.ResponseWriter, data interface{})
//     - Calls JSON with 201 for resource creation (register, etc.)
//
// - func NoContent(w http.ResponseWriter)
//     - Just w.WriteHeader(204) — no body (logout, delete)

func Success(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

func Created(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusCreated, Response{
		Success: true,
		Data:    data,
	})
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(204)
}

// STEP 4: Create Error response from AppError
// This is the KEY function that bridges pkg/errors with HTTP responses

func Error(w http.ResponseWriter, err error) {
	var statusCode int
	var message string

	// Try to cast to AppError
	if appErr, ok := err.(*appErrors.AppError); ok {
		statusCode = appErr.Code
		message = appErr.Message
	} else {
		// Plain error - use 500
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	}

	JSON(w, statusCode, Response{
		Success: false,
		Error: &ErrorBody{
			Code:    statusCode,
			Message: message,
		},
	})
}

// STEP 5: (Optional) Quick error helpers for handlers
// Sometimes you want to return an error without creating AppError first
//
// - func BadRequest(w http.ResponseWriter, message string)
//     - Error(w, appErrors.BadRequest(message))
//
// - func Unauthorized(w http.ResponseWriter, message string)
//     - Error(w, appErrors.Unauthorized(message))
//
// - func NotFound(w http.ResponseWriter, message string)
//     - Error(w, appErrors.NotFound(message))
//
// - func InternalError(w http.ResponseWriter, message string)
//     - Error(w, appErrors.InternalServer(message))
//
// These are thin wrappers — they create AppError and call Error()

// STEP 6: (Optional) Validation error with field details
//
// type ValidationErrorBody struct {
//     Code    int               `json:"code"`
//     Message string            `json:"message"`
//     Fields  map[string]string `json:"fields,omitempty"`
// }
//
// - func ValidationErrors(w http.ResponseWriter, fields map[string]string)
//     - Returns 400 with field-specific messages
//     - Example: {"email": "invalid format", "password": "too short"}

// =============================================================================
// USAGE IN HANDLERS
// =============================================================================
//
// func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
//     // ... parse request ...
//
//     tokens, err := h.loginUseCase.Execute(ctx, req)
//     if err != nil {
//         response.Error(w, err)  // Automatically uses Code from AppError
//         return
//     }
//
//     response.Success(w, tokens)
// }
//
// =============================================================================
// RESPONSE EXAMPLES
// =============================================================================
//
// Success:
// {"success": true, "data": {"id": "123", "name": "John"}}
//
// Error (from AppError with Code 401):
// {"success": false, "error": {"code": 401, "message": "invalid credentials"}}
//
// Error (from plain error, becomes 500):
// {"success": false, "error": {"code": 500, "message": "internal server error"}}
//
// =============================================================================
