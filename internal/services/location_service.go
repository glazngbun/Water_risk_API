package services

import (
	"context"
	"water-risk-api/internal/adapters"
	"water-risk-api/internal/models"
)

// LocationService aggregates environmental data from multiple sources
type LocationService struct {
	waterBodyAdapter  *adapters.WaterBodyAdapter
	populationAdapter *adapters.PopulationAdapter
	landUseAdapter    *adapters.LandUseAdapter
}

func NewLocationService(
	waterBodyAdapter *adapters.WaterBodyAdapter,
	populationAdapter *adapters.PopulationAdapter,
	landUseAdapter *adapters.LandUseAdapter,
) *LocationService {
	return &LocationService{
		waterBodyAdapter:  waterBodyAdapter,
		populationAdapter: populationAdapter,
		landUseAdapter:    landUseAdapter,
	}
}

// FetchLocationContext retrieves all environmental factors for a location
// This demonstrates the aggregation pattern - calling multiple external APIs
// and combining results into a unified context object
func (s *LocationService) FetchLocationContext(ctx context.Context, lat, lon float64) (models.LocationContext, error) {
	locationCtx := models.LocationContext{}

	// FETCH 1: Nearby water bodies (parallel fetch candidate)
	waterBodies, err := s.waterBodyAdapter.FetchNearbyWaterBodies(ctx, lat, lon)
	if err != nil {
		// Log error but continue - partial data is acceptable for MVP
		// Production: implement retry logic and fallbacks
		waterBodies = []models.WaterBody{}
	}
	locationCtx.NearbyWaterBodies = waterBodies

	// FETCH 2: Population density (parallel fetch candidate)
	density, err := s.populationAdapter.FetchPopulationDensity(ctx, lat, lon)
	if err != nil {
		// Default to low density on error
		density = 100.0
	}
	locationCtx.PopulationDensity = density

	// FETCH 3: Land use classification (parallel fetch candidate)
	landUse, err := s.landUseAdapter.FetchLandUseType(ctx, lat, lon)
	if err != nil {
		landUse = "unknown"
	}
	locationCtx.LandUseType = landUse

	// Calculate proximity risk summary
	locationCtx.ProximityRisk = s.calculateProximityRiskSummary(waterBodies)

	// OPTIMIZATION OPPORTUNITY:
	// These three fetches could be done in parallel using goroutines
	// Example:
	//
	// var wg sync.WaitGroup
	// var waterBodies []models.WaterBody
	// var density float64
	// var landUse string
	//
	// wg.Add(3)
	// go func() { defer wg.Done(); waterBodies, _ = s.waterBodyAdapter.FetchNearbyWaterBodies(...) }()
	// go func() { defer wg.Done(); density, _ = s.populationAdapter.FetchPopulationDensity(...) }()
	// go func() { defer wg.Done(); landUse, _ = s.landUseAdapter.FetchLandUseType(...) }()
	// wg.Wait()

	return locationCtx, nil
}

// calculateProximityRiskSummary provides a human-readable risk assessment
func (s *LocationService) calculateProximityRiskSummary(waterBodies []models.WaterBody) string {
	if len(waterBodies) == 0 {
		return "low"
	}

	// Find closest high-sensitivity water body
	minDistance := 999.0
	highSensitivityNearby := false

	for _, wb := range waterBodies {
		if wb.DistanceKm < minDistance {
			minDistance = wb.DistanceKm
		}
		if wb.Sensitivity == "high" && wb.DistanceKm < 5.0 {
			highSensitivityNearby = true
		}
	}

	if minDistance < 2.0 && highSensitivityNearby {
		return "high"
	} else if minDistance < 5.0 {
		return "medium"
	}
	return "low"
}
