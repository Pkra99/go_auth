package handler

import (
	"encoding/json"
	"net/http"
)

// HealthHandler handles health check requests

type HealthHandler struct{}

// NewHealthHandler creates a new health handler instance
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// HealthCheck handles GET /health requests
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:  "healthy",
		Message: "Service is running",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ReadinessCheck handles GET /ready requests (for Kubernetes)
func (h *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	// Add checks for dependencies (database, cache, etc.) here
	response := HealthResponse{
		Status:  "ready",
		Message: "Service is ready to accept traffic",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// LivenessCheck handles GET /live requests (for Kubernetes)
func (h *HealthHandler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "alive",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
