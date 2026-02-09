package validator

import (
	"regexp"
	"strings"
	"unicode"
)

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	var messages []string
	for _, e := range ve {
		messages = append(messages, e.Field+": "+e.Message)
	}
	return strings.Join(messages, "; ")
}

// IsEmpty returns true if there are no validation errors
func (ve ValidationErrors) IsEmpty() bool {
	return len(ve) == 0
}

// Validator provides validation functionality
type Validator struct {
	errors ValidationErrors
}

// New creates a new validator instance
func New() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string) {
	v.errors = append(v.errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// Errors returns all validation errors
func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// ValidateRequired checks if a field is not empty
func (v *Validator) ValidateRequired(field, value string) bool {
	if strings.TrimSpace(value) == "" {
		v.AddError(field, "is required")
		return false
	}
	return true
}

// ValidateEmail validates email format
func (v *Validator) ValidateEmail(field, email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		v.AddError(field, "must be a valid email address")
		return false
	}
	return true
}

// ValidateMinLength checks minimum length
func (v *Validator) ValidateMinLength(field, value string, min int) bool {
	if len(value) < min {
		v.AddError(field, "must be at least "+string(rune(min+'0'))+" characters")
		return false
	}
	return true
}

// ValidateMaxLength checks maximum length
func (v *Validator) ValidateMaxLength(field, value string, max int) bool {
	if len(value) > max {
		v.AddError(field, "must be at most "+string(rune(max+'0'))+" characters")
		return false
	}
	return true
}

// ValidatePassword validates password strength
// Requires at least 8 characters, one uppercase, one lowercase, one digit
func (v *Validator) ValidatePassword(field, password string) bool {
	if len(password) < 8 {
		v.AddError(field, "must be at least 8 characters")
		return false
	}

	var hasUpper, hasLower, hasDigit bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		}
	}

	if !hasUpper {
		v.AddError(field, "must contain at least one uppercase letter")
		return false
	}
	if !hasLower {
		v.AddError(field, "must contain at least one lowercase letter")
		return false
	}
	if !hasDigit {
		v.AddError(field, "must contain at least one digit")
		return false
	}

	return true
}

// ValidateUUID validates UUID format
func (v *Validator) ValidateUUID(field, uuid string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if !uuidRegex.MatchString(uuid) {
		v.AddError(field, "must be a valid UUID")
		return false
	}
	return true
}

// Standalone validation functions

// IsValidEmail checks if email format is valid
func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidUUID checks if UUID format is valid
func IsValidUUID(uuid string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	return uuidRegex.MatchString(uuid)
}
