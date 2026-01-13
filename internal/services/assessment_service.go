package services

import (
	"context"
	"water-risk-api/internal/estimators"
	"water-risk-api/internal/models"
)

// AssessmentService orchestrates the complete risk assessment workflow
type AssessmentService struct {
	locationService *LocationService
	riskEstimator   *estimators.RiskEstimator
	llmService      *LLMService
}

func NewAssessmentService(
	locationService *LocationService,
	riskEstimator *estimators.RiskEstimator,
	llmService *LLMService,
) *AssessmentService {
	return &AssessmentService{
		locationService: locationService,
		riskEstimator:   riskEstimator,
		llmService:      llmService,
	}
}

// AssessRisk performs the complete risk assessment pipeline
// This is the main business logic orchestrator
func (s *AssessmentService) AssessRisk(ctx context.Context, req models.AssessmentRequest) (models.AssessmentResponse, error) {

	// STEP 1: Fetch location-based environmental data
	// This aggregates data from multiple external sources
	locationCtx, err := s.locationService.FetchLocationContext(ctx, req.Latitude, req.Longitude)
	if err != nil {
		// In production, implement proper error handling and fallbacks
		return models.AssessmentResponse{}, err
	}

	// STEP 2: Calculate risk score using estimation engine
	// Combines industry profile + location factors + treatment
	riskValue, contributingFactors := s.riskEstimator.EstimateRisk(req, locationCtx)

	// STEP 3: Determine risk category
	riskScore := categorizeRisk(riskValue)

	// STEP 4: Generate mitigation actions
	// In MVP: rule-based
	// In production: LLM-powered with prompt from estimation results
	mitigations, err := s.llmService.GenerateMitigations(
		ctx,
		req,
		riskValue,
		contributingFactors,
		locationCtx,
	)
	if err != nil {
		// Fallback to basic mitigations on LLM error
		mitigations = []string{
			"Implement proper wastewater treatment",
			"Monitor discharge quality regularly",
			"Comply with local environmental regulations",
		}
	}

	// STEP 5: Assemble complete response
	response := models.AssessmentResponse{
		RiskScore:           riskScore,
		RiskValue:           riskValue,
		ContributingFactors: contributingFactors,
		MitigationActions:   mitigations,
		LocationContext:     locationCtx,
	}

	return response, nil
}

// categorizeRisk converts numeric risk to human-readable category
func categorizeRisk(value float64) string {
	if value < 40 {
		return "low"
	} else if value < 70 {
		return "medium"
	}
	return "high"
}
