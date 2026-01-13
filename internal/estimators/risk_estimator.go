package estimators

import (
	"fmt"
	"water-risk-api/internal/models"
)

// RiskEstimator calculates pollution risk based on multiple factors
type RiskEstimator struct {
	industryProfiles map[string]models.IndustryProfile
}

func NewRiskEstimator() *RiskEstimator {
	return &RiskEstimator{
		industryProfiles: initializeIndustryProfiles(),
	}
}

// initializeIndustryProfiles defines risk coefficients for different industries
func initializeIndustryProfiles() map[string]models.IndustryProfile {
	return map[string]models.IndustryProfile{
		"textile": {
			BaseRisk:       65.0,
			WaterIntensity: 1.8,
			PollutantTypes: []string{"dyes", "heavy metals", "organic compounds"},
		},
		"chemical": {
			BaseRisk:       80.0,
			WaterIntensity: 2.0,
			PollutantTypes: []string{"solvents", "acids", "heavy metals"},
		},
		"food-processing": {
			BaseRisk:       45.0,
			WaterIntensity: 1.5,
			PollutantTypes: []string{"organic matter", "nutrients", "pathogens"},
		},
		"electronics": {
			BaseRisk:       70.0,
			WaterIntensity: 1.3,
			PollutantTypes: []string{"heavy metals", "acids", "solvents"},
		},
		"pharmaceutical": {
			BaseRisk:       75.0,
			WaterIntensity: 1.6,
			PollutantTypes: []string{"active ingredients", "solvents", "hormones"},
		},
		"paper-pulp": {
			BaseRisk:       55.0,
			WaterIntensity: 2.2,
			PollutantTypes: []string{"lignin", "chlorine compounds", "suspended solids"},
		},
		"default": {
			BaseRisk:       50.0,
			WaterIntensity: 1.0,
			PollutantTypes: []string{"general pollutants"},
		},
	}
}

// EstimateRisk performs the main risk calculation
func (e *RiskEstimator) EstimateRisk(
	req models.AssessmentRequest,
	locationCtx models.LocationContext,
) (float64, []models.ContributingFactor) {

	// Get industry profile or use default
	profile, exists := e.industryProfiles[req.IndustryType]
	if !exists {
		profile = e.industryProfiles["default"]
	}

	factors := []models.ContributingFactor{}
	riskScore := profile.BaseRisk

	// FACTOR 1: Water usage volume
	waterRisk := calculateWaterUsageRisk(req.WaterUsageM3, profile.WaterIntensity)
	riskScore += waterRisk
	factors = append(factors, models.ContributingFactor{
		Factor:      "Water Usage Volume",
		Impact:      getImpactDirection(waterRisk),
		Weight:      waterRisk,
		Description: formatWaterUsageDescription(req.WaterUsageM3),
	})

	// FACTOR 2: Treatment type (reduces risk)
	treatmentReduction := calculateTreatmentReduction(req.TreatmentType)
	riskScore -= treatmentReduction
	factors = append(factors, models.ContributingFactor{
		Factor:      "Wastewater Treatment",
		Impact:      "decreases",
		Weight:      -treatmentReduction,
		Description: formatTreatmentDescription(req.TreatmentType),
	})

	// FACTOR 3: Proximity to water bodies
	proximityRisk := calculateProximityRisk(locationCtx.NearbyWaterBodies)
	riskScore += proximityRisk
	factors = append(factors, models.ContributingFactor{
		Factor:      "Proximity to Water Bodies",
		Impact:      getImpactDirection(proximityRisk),
		Weight:      proximityRisk,
		Description: formatProximityDescription(locationCtx.NearbyWaterBodies),
	})

	// FACTOR 4: Population density (affects impact severity)
	populationRisk := calculatePopulationRisk(locationCtx.PopulationDensity)
	riskScore += populationRisk
	factors = append(factors, models.ContributingFactor{
		Factor:      "Population Density",
		Impact:      getImpactDirection(populationRisk),
		Weight:      populationRisk,
		Description: formatPopulationDescription(locationCtx.PopulationDensity),
	})

	// FACTOR 5: Land use compatibility
	landUseRisk := calculateLandUseRisk(locationCtx.LandUseType)
	riskScore += landUseRisk
	factors = append(factors, models.ContributingFactor{
		Factor:      "Land Use Type",
		Impact:      getImpactDirection(landUseRisk),
		Weight:      landUseRisk,
		Description: formatLandUseDescription(locationCtx.LandUseType),
	})

	// Normalize to 0-100 range
	if riskScore < 0 {
		riskScore = 0
	}
	if riskScore > 100 {
		riskScore = 100
	}

	return riskScore, factors
}

// calculateWaterUsageRisk evaluates risk from water consumption
func calculateWaterUsageRisk(usageM3 float64, intensity float64) float64 {
	baselineUsage := 100.0
	if usageM3 <= baselineUsage {
		return 0
	}

	excessRatio := (usageM3 - baselineUsage) / baselineUsage
	return min(excessRatio*intensity*10, 20.0)
}

// calculateTreatmentReduction evaluates risk reduction from treatment
func calculateTreatmentReduction(treatmentType string) float64 {
	reductions := map[string]float64{
		"":          0,
		"none":      0,
		"primary":   15.0,
		"secondary": 30.0,
		"tertiary":  45.0,
	}

	if reduction, exists := reductions[treatmentType]; exists {
		return reduction
	}
	return 0
}

// calculateProximityRisk evaluates risk from nearby water bodies
func calculateProximityRisk(waterBodies []models.WaterBody) float64 {
	if len(waterBodies) == 0 {
		return 0
	}

	maxRisk := 0.0
	for _, wb := range waterBodies {
		risk := 0.0

		if wb.DistanceKm < 1.0 {
			risk = 25.0
		} else if wb.DistanceKm < 3.0 {
			risk = 15.0
		} else if wb.DistanceKm < 5.0 {
			risk = 10.0
		} else {
			risk = 5.0
		}

		if wb.Sensitivity == "high" {
			risk *= 1.5
		} else if wb.Sensitivity == "low" {
			risk *= 0.7
		}

		if risk > maxRisk {
			maxRisk = risk
		}
	}

	return min(maxRisk, 30.0)
}

// calculatePopulationRisk evaluates impact on human populations
func calculatePopulationRisk(density float64) float64 {
	if density > 3000 {
		return 15.0
	} else if density > 1000 {
		return 10.0
	} else if density > 500 {
		return 5.0
	}
	return 0
}

// calculateLandUseRisk evaluates appropriateness of location
func calculateLandUseRisk(landUse string) float64 {
	riskMap := map[string]float64{
		"industrial":     -5.0,
		"agricultural":   10.0,
		"residential":    15.0,
		"commercial":     5.0,
		"mixed-use":      8.0,
		"protected-area": 20.0,
	}

	if risk, exists := riskMap[landUse]; exists {
		return risk
	}
	return 0
}

// Helper functions for formatting descriptions
func formatWaterUsageDescription(usage float64) string {
	if usage < 100 {
		return fmt.Sprintf("Low water usage (%.0f m³/day)", usage)
	} else if usage < 500 {
		return fmt.Sprintf("Moderate water usage (%.0f m³/day)", usage)
	}
	return fmt.Sprintf("High water usage (%.0f m³/day)", usage)
}

func formatTreatmentDescription(treatment string) string {
	descriptions := map[string]string{
		"":          "No wastewater treatment specified",
		"none":      "No wastewater treatment in place",
		"primary":   "Primary treatment (physical settling)",
		"secondary": "Secondary treatment (biological processing)",
		"tertiary":  "Tertiary treatment (advanced purification)",
	}
	if desc, exists := descriptions[treatment]; exists {
		return desc
	}
	return "Treatment type not specified"
}

func formatProximityDescription(waterBodies []models.WaterBody) string {
	if len(waterBodies) == 0 {
		return "No major water bodies within 10km"
	}
	closest := waterBodies[0]
	for _, wb := range waterBodies {
		if wb.DistanceKm < closest.DistanceKm {
			closest = wb
		}
	}
	return fmt.Sprintf("%s at %.1f km", closest.Name, closest.DistanceKm)
}

func formatPopulationDescription(density float64) string {
	if density > 3000 {
		return fmt.Sprintf("High population density area (%.0f people/km²)", density)
	} else if density > 1000 {
		return fmt.Sprintf("Urban area (%.0f people/km²)", density)
	} else if density > 500 {
		return fmt.Sprintf("Suburban area (%.0f people/km²)", density)
	}
	return fmt.Sprintf("Rural area (%.0f people/km²)", density)
}

func formatLandUseDescription(landUse string) string {
	return fmt.Sprintf("Area classified as %s zone", landUse)
}

func getImpactDirection(value float64) string {
	if value > 0 {
		return "increases"
	} else if value < 0 {
		return "decreases"
	}
	return "neutral"
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
