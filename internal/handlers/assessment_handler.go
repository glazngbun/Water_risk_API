package handlers

import (
	"encoding/json"
	"net/http"
	"water-risk-api/internal/models"
	"water-risk-api/internal/services"
)

// AssessmentHandler handles HTTP requests for risk assessments
type AssessmentHandler struct {
	assessmentService *services.AssessmentService
}

func NewAssessmentHandler(assessmentService *services.AssessmentService) *AssessmentHandler {
	return &AssessmentHandler{
		assessmentService: assessmentService,
	}
}

// HandleAssessment processes POST requests to /api/v1/assess
func (h *AssessmentHandler) HandleAssessment(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req models.AssessmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate request
	if err := validateRequest(req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Validation error: "+err.Error())
		return
	}

	// Perform assessment
	response, err := h.assessmentService.AssessRisk(r.Context(), req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Assessment failed: "+err.Error())
		return
	}

	// Return successful response
	respondWithJSON(w, http.StatusOK, response)
}

// validateRequest ensures all required fields are present and valid
func validateRequest(req models.AssessmentRequest) error {
	if req.IndustryType == "" {
		return &ValidationError{Field: "industry_type", Message: "required"}
	}

	if req.Latitude < -90 || req.Latitude > 90 {
		return &ValidationError{Field: "latitude", Message: "must be between -90 and 90"}
	}

	if req.Longitude < -180 || req.Longitude > 180 {
		return &ValidationError{Field: "longitude", Message: "must be between -180 and 180"}
	}

	if req.WaterUsageM3 < 0 {
		return &ValidationError{Field: "water_usage_m3", Message: "must be non-negative"}
	}

	// Validate treatment type if provided
	validTreatments := map[string]bool{
		"":          true, // empty is acceptable (defaults to "none")
		"none":      true,
		"primary":   true,
		"secondary": true,
		"tertiary":  true,
	}

	if !validTreatments[req.TreatmentType] {
		return &ValidationError{
			Field:   "treatment_type",
			Message: "must be one of: none, primary, secondary, tertiary",
		}
	}

	return nil
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondWithError sends an error response
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

// ValidationError represents a request validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
