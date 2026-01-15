package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"water-risk-api/internal/models"
)

// LLMService handles AI-powered mitigation suggestion generation
type LLMService struct {
	httpClient *http.Client
	groqAPIKey string
	useRealAPI bool
}

func NewLLMService(useRealAPI bool, groqAPIKey string) *LLMService {
	return &LLMService{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		groqAPIKey: groqAPIKey,
		useRealAPI: useRealAPI,
	}
}

// GenerateMitigations creates mitigation suggestions based on risk assessment
func (s *LLMService) GenerateMitigations(
	ctx context.Context,
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) ([]string, error) {

	// Build structured prompt
	prompt := s.buildLLMPrompt(req, riskValue, factors, locationCtx)

	// Use real Groq API if enabled
	if s.useRealAPI && s.groqAPIKey != "" {
		mitigations, err := s.callGroqAPI(ctx, prompt)
		if err != nil {
			// Fallback to rule-based on error
			fmt.Printf("Groq API error: %v, using fallback\n", err)
			return s.generateRuleBasedMitigations(req, riskValue, factors, locationCtx), nil
		}
		return mitigations, nil
	}

	// Use rule-based for MVP or when API disabled
	return s.generateRuleBasedMitigations(req, riskValue, factors, locationCtx), nil
}

// callGroqAPI makes request to Groq's LLM API
func (s *LLMService) callGroqAPI(ctx context.Context, prompt string) ([]string, error) {
	// Groq API endpoint
	url := "https://api.groq.com/openai/v1/chat/completions"

	// Build request payload
	requestBody := GroqRequest{
		Model: "llama-3.3-70b-versatile", // Fast and capable model
		Messages: []GroqMessage{
			{
				Role:    "system",
				Content: "You are an environmental engineering expert specializing in industrial wastewater management and pollution prevention. Provide specific, actionable mitigation strategies.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.7,
		MaxTokens:   500,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", "Bearer "+s.groqAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("groq API request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("groq API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var groqResp GroqResponse
	if err := json.NewDecoder(resp.Body).Decode(&groqResp); err != nil {
		return nil, fmt.Errorf("failed to parse groq response: %w", err)
	}

	// Extract mitigation actions from response
	if len(groqResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in groq response")
	}

	content := groqResp.Choices[0].Message.Content
	mitigations := s.parseLLMResponse(content)

	// Ensure we have at least some mitigations
	if len(mitigations) == 0 {
		return s.generateRuleBasedMitigations(models.AssessmentRequest{}, 0, nil, models.LocationContext{}), nil
	}

	return mitigations, nil
}

// buildLLMPrompt structures the data for LLM consumption
func (s *LLMService) buildLLMPrompt(
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) string {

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
	promptBuilder.WriteString("4. Prioritize cost-effective interventions\n")
	promptBuilder.WriteString("\nFormat: Return ONLY a numbered list (1. 2. 3. etc.) with each strategy on a new line. No preamble or conclusion.\n")

	return promptBuilder.String()
}

// parseLLMResponse extracts mitigation actions from LLM text
func (s *LLMService) parseLLMResponse(text string) []string {
	mitigations := []string{}
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Remove numbered list markers (1. 2. 3. etc.)
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimPrefix(line, "* ")

		// Remove leading numbers like "1. ", "2. ", etc.
		for i := 1; i <= 20; i++ {
			prefix := fmt.Sprintf("%d. ", i)
			if strings.HasPrefix(line, prefix) {
				line = strings.TrimPrefix(line, prefix)
				break
			}
		}

		line = strings.TrimSpace(line)

		// Only add non-empty, substantive lines
		if len(line) > 20 && !strings.HasPrefix(strings.ToLower(line), "here") {
			mitigations = append(mitigations, line)
		}
	}

	return mitigations
}

// generateRuleBasedMitigations provides fallback suggestions
func (s *LLMService) generateRuleBasedMitigations(
	req models.AssessmentRequest,
	riskValue float64,
	factors []models.ContributingFactor,
	locationCtx models.LocationContext,
) []string {

	mitigations := []string{}

	// Treatment upgrade suggestions
	if req.TreatmentType == "" || req.TreatmentType == "none" {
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

// Groq API request/response structures
type GroqRequest struct {
	Model       string        `json:"model"`
	Messages    []GroqMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
}

type GroqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GroqResponse struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []GroqChoice `json:"choices"`
	Usage   GroqUsage    `json:"usage"`
}

type GroqChoice struct {
	Index        int         `json:"index"`
	Message      GroqMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type GroqUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}
