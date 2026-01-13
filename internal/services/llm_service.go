package services

import (
	"context"
	"fmt"
	"strings"
	"water-risk-api/internal/models"
)

// LLMService handles AI-powered mitigation suggestion generation
// This is a PLACEHOLDER showing how risk output would be structured
// for LLM consumption in a production system
type LLMService struct {
	// In production, this would hold:
	// - API client for OpenAI/Anthropic/etc
	// - Prompt templates
	// - Response parsing logic
}

func NewLLMService() *LLMService {
	return &LLMService{}
}

// GenerateMitigations creates mitigation suggestions based on risk assessment
// CURRENT: Rule-based mock system
// PRODUCTION: Would call LLM API with structured prompt
func (s *LLMService) GenerateMitigations(
	ctx context.Context,
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) ([]string, error) {

	// BUILD STRUCTURED PROMPT FOR LLM
	// This demonstrates how we'd prepare data for AI consumption
	prompt := s.buildLLMPrompt(req, riskValue, factors, locationCtx)

	// MOCK LLM CALL
	// In production, this would be:
	// response, err := s.llmClient.Complete(ctx, prompt)
	// mitigations := s.parseLLMResponse(response)

	_ = prompt // Show prompt structure for documentation

	// For MVP, return rule-based suggestions
	// Real system would parse LLM natural language output
	return s.generateRuleBasedMitigations(req, riskValue, factors, locationCtx), nil
}

// buildLLMPrompt structures the data for LLM consumption
// This shows HOW the risk assessment would be converted to an LLM prompt
func (s *LLMService) buildLLMPrompt(
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) string {

	// STRUCTURED PROMPT TEMPLATE
	// Production system would use proper prompt engineering

	var promptBuilder strings.Builder

	promptBuilder.WriteString("# Water Pollution Risk Mitigation Request\n\n")

	// Context section
	promptBuilder.WriteString("## Industry Context\n")
	promptBuilder.WriteString(fmt.Sprintf("- Industry Type: %s\n", req.IndustryType))
	promptBuilder.WriteString(fmt.Sprintf("- Water Usage: %.2f m³/day\n", req.WaterUsageM3))
	promptBuilder.WriteString(fmt.Sprintf("- Current Treatment: %s\n", req.TreatmentType))
	promptBuilder.WriteString("\n")

	// Risk assessment section
	promptBuilder.WriteString("## Risk Assessment\n")
	promptBuilder.WriteString(fmt.Sprintf("- Overall Risk Score: %.1f/100 (%s)\n",
		riskValue, getRiskLevel(riskValue)))
	promptBuilder.WriteString("\n")

	// Contributing factors
	promptBuilder.WriteString("## Key Risk Factors\n")
	for _, factor := range factors {
		if factor.Weight > 5.0 || factor.Weight < -5.0 {
			promptBuilder.WriteString(fmt.Sprintf("- %s (%s risk by %.1f): %s\n",
				factor.Factor, factor.Impact, factor.Weight, factor.Description))
		}
	}
	promptBuilder.WriteString("\n")

	// Location context
	promptBuilder.WriteString("## Environmental Context\n")
	promptBuilder.WriteString(fmt.Sprintf("- Population Density: %.0f people/km²\n",
		locationCtx.PopulationDensity))
	promptBuilder.WriteString(fmt.Sprintf("- Land Use: %s\n", locationCtx.LandUseType))
	if len(locationCtx.NearbyWaterBodies) > 0 {
		promptBuilder.WriteString("- Nearby Water Bodies:\n")
		for _, wb := range locationCtx.NearbyWaterBodies {
			promptBuilder.WriteString(fmt.Sprintf("  - %s (%s, %.1f km, %s sensitivity)\n",
				wb.Name, wb.Type, wb.DistanceKm, wb.Sensitivity))
		}
	}
	promptBuilder.WriteString("\n")

	// Request section
	promptBuilder.WriteString("## Task\n")
	promptBuilder.WriteString("Generate 4-6 specific, actionable mitigation strategies that:\n")
	promptBuilder.WriteString("1. Address the highest-impact risk factors\n")
	promptBuilder.WriteString("2. Are technically feasible for this industry type\n")
	promptBuilder.WriteString("3. Consider the environmental context\n")
	promptBuilder.WriteString("4. Prioritize most cost-effective interventions\n")
	promptBuilder.WriteString("\nFormat each suggestion as a brief action item.\n")

	return promptBuilder.String()
}

// generateRuleBasedMitigations provides fallback suggestions (MVP approach)
// Production system would parse LLM responses instead
func (s *LLMService) generateRuleBasedMitigations(
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) []string {

	mitigations := []string{}

	// Treatment upgrade suggestions
	if req.TreatmentType == "none" {
		mitigations = append(mitigations,
			"Install primary wastewater treatment system to remove suspended solids")
	} else if req.TreatmentType == "primary" {
		mitigations = append(mitigations,
			"Upgrade to secondary treatment with biological processing to reduce organic pollutants by 85%+")
	} else if req.TreatmentType == "secondary" {
		mitigations = append(mitigations,
			"Consider tertiary treatment with advanced filtration for sensitive locations")
	}

	// Water usage optimization
	if req.WaterUsageM3 > 100 {
		mitigations = append(mitigations,
			"Implement water recycling system to reduce freshwater consumption by 30-50%")
	}

	// Industry-specific suggestions
	industryMitigations := map[string]string{
		"textile":         "Install dye recovery systems and implement closed-loop water circuits",
		"chemical":        "Deploy containment systems for hazardous materials and emergency spillage",
		"pharmaceutical":  "Implement advanced oxidation processes for degrading trace pharmaceuticals",
		"food-processing": "Install anaerobic digestion for organic waste treatment and biogas recovery",
		"electronics":     "Establish heavy metal recovery system from etching processes",
		"paper-pulp":      "Implement chlorine-free bleaching and black liquor recovery systems",
	}

	if suggestion, exists := industryMitigations[req.IndustryType]; exists {
		mitigations = append(mitigations, suggestion)
	}

	// Location-based suggestions
	if len(locationCtx.NearbyWaterBodies) > 0 {
		for _, wb := range locationCtx.NearbyWaterBodies {
			if wb.DistanceKm < 3.0 && wb.Sensitivity == "high" {
				mitigations = append(mitigations,
					fmt.Sprintf("Install real-time water quality monitoring downstream of discharge point near %s", wb.Name))
				break
			}
		}
	}

	// Population density consideration
	if locationCtx.PopulationDensity > 1000 {
		mitigations = append(mitigations,
			"Establish community liaison program and transparent reporting of discharge quality")
	}

	// Land use consideration
	if locationCtx.LandUseType == "agricultural" {
		mitigations = append(mitigations,
			"Implement nutrient removal to prevent agricultural contamination downstream")
	} else if locationCtx.LandUseType == "protected-area" {
		mitigations = append(mitigations,
			"Consider zero liquid discharge (ZLD) system given proximity to protected area")
	}

	// Ensure minimum 3 suggestions
	if len(mitigations) < 3 {
		mitigations = append(mitigations, "Conduct regular environmental impact assessments")
		mitigations = append(mitigations, "Establish emergency response protocols for spills")
	}

	return mitigations
}

// getRiskLevel converts numeric risk to category
func getRiskLevel(risk float64) string {
	if risk < 40 {
		return "low"
	} else if risk < 70 {
		return "medium"
	}
	return "high"
}

// PRODUCTION LLM INTEGRATION PATTERN:
//
// func (s *LLMService) callLLM(ctx context.Context, prompt string) (string, error) {
//     client := s.llmClient // OpenAI/Anthropic/etc client
//
//     response, err := client.CreateCompletion(ctx, &CompletionRequest{
//         Model:       "claude-3-sonnet-20240229",
//         Prompt:      prompt,
//         MaxTokens:   500,
//         Temperature: 0.7,
//     })
//
//     if err != nil {
//         return "", fmt.Errorf("LLM API error: %w", err)
//     }
//
//     return response.Text, nil
// }
//
// func (s *LLMService) parseLLMResponse(text string) []string {
//     // Parse natural language response into structured mitigations
//     // Could use regex, or ask LLM to return JSON
//     lines := strings.Split(text, "\n")
//     mitigations := []string{}
//
//     for _, line := range lines {
//         line = strings.TrimSpace(line)
//         if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "*") {
//             mitigation := strings.TrimPrefix(line, "-")
//             mitigation = strings.TrimPrefix(mitigation, "*")
//             mitigation = strings.TrimSpace(mitigation)
//             if mitigation != "" {
//                 mitigations = append(mitigations, mitigation)
//             }
//         }
//     }
//
//     return mitigations
// }
