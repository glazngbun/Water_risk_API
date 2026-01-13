package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
	"water-risk-api/internal/models"
)

type WaterBodyAdapter struct {
	httpClient      *http.Client
	overpassURL     string
	useRealAPI      bool
	drinkingWaterDB map[string]bool
}

func NewWaterBodyAdapter(useRealAPI bool) *WaterBodyAdapter {
	return &WaterBodyAdapter{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		overpassURL:     "https://overpass-api.de/api/interpreter",
		useRealAPI:      useRealAPI,
		drinkingWaterDB: initializeDrinkingWaterSources(),
	}
}

func initializeDrinkingWaterSources() map[string]bool {
	return map[string]bool{
		"ganges":         true,
		"yamuna":         true,
		"thames":         true,
		"mississippi":    true,
		"colorado river": true,
		"hudson":         true,
		"reservoir":      true,
		"water supply":   true,
	}
}

func (a *WaterBodyAdapter) FetchNearbyWaterBodies(ctx context.Context, lat, lon float64) ([]models.WaterBody, error) {
	if !a.useRealAPI {
		return a.mockFetch(lat, lon)
	}
	return a.realFetch(ctx, lat, lon, 10.0)
}

func (a *WaterBodyAdapter) realFetch(ctx context.Context, lat, lon, radiusKm float64) ([]models.WaterBody, error) {
	radiusMeters := int(radiusKm * 1000)

	// Simplified query that gets geometry data
	query := fmt.Sprintf(`
		[out:json][timeout:25];
		(
		  way["waterway"="river"](around:%d,%f,%f);
		  way["waterway"="stream"](around:%d,%f,%f);
		  way["natural"="water"]["water"="reservoir"](around:%d,%f,%f);
		  way["natural"="water"]["water"="lake"](around:%d,%f,%f);
		);
		out center;
	`, radiusMeters, lat, lon, radiusMeters, lat, lon, radiusMeters, lat, lon, radiusMeters, lat, lon)

	resp, err := a.httpClient.Post(
		a.overpassURL,
		"application/x-www-form-urlencoded",
		strings.NewReader("data="+url.QueryEscape(query)),
	)
	if err != nil {
		return nil, fmt.Errorf("overpass API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("overpass API returned status %d: %s", resp.StatusCode, string(body))
	}

	var overpassResp OverpassResponse
	if err := json.NewDecoder(resp.Body).Decode(&overpassResp); err != nil {
		return nil, fmt.Errorf("failed to parse overpass response: %w", err)
	}

	return a.parseOverpassResponse(overpassResp, lat, lon), nil
}

func (a *WaterBodyAdapter) parseOverpassResponse(resp OverpassResponse, refLat, refLon float64) []models.WaterBody {
	waterBodies := make([]models.WaterBody, 0)
	seen := make(map[int64]bool)

	for _, element := range resp.Elements {
		if seen[element.ID] {
			continue
		}
		seen[element.ID] = true

		if element.Type != "way" {
			continue
		}

		name := element.Tags["name"]
		if name == "" {
			name = element.Tags["name:en"]
		}
		if name == "" {
			continue
		}

		waterType := a.determineWaterType(element.Tags)
		if waterType == "" {
			continue
		}

		// Use center coordinates from Overpass response
		centerLat, centerLon := a.getElementCenter(element, refLat, refLon)
		if centerLat == 0 && centerLon == 0 {
			continue // Skip if no valid coordinates
		}

		distance := haversineDistance(refLat, refLon, centerLat, centerLon)
		sensitivity := a.determineSensitivity(name, waterType, element.Tags)

		waterBody := models.WaterBody{
			Name:        name,
			Type:        waterType,
			DistanceKm:  distance,
			Sensitivity: sensitivity,
		}

		waterBodies = append(waterBodies, waterBody)
	}

	sortByDistance(waterBodies)
	if len(waterBodies) > 10 {
		waterBodies = waterBodies[:10]
	}

	return waterBodies
}

func (a *WaterBodyAdapter) getElementCenter(element OverpassElement, refLat, refLon float64) (float64, float64) {
	// First try: use center point from "out center" query
	if element.Center != nil {
		return element.Center.Lat, element.Center.Lon
	}

	// Second try: use direct lat/lon if available
	if element.Lat != 0 && element.Lon != 0 {
		return element.Lat, element.Lon
	}

	// Third try: use bounds if available
	if element.Bounds != nil {
		return (element.Bounds.MinLat + element.Bounds.MaxLat) / 2,
			(element.Bounds.MinLon + element.Bounds.MaxLon) / 2
	}

	// Fallback: return reference point (will be filtered out by distance check)
	return 0, 0
}

func (a *WaterBodyAdapter) determineWaterType(tags map[string]string) string {
	if waterway := tags["waterway"]; waterway != "" {
		switch waterway {
		case "river":
			return "river"
		case "stream", "creek":
			return "stream"
		case "canal":
			return "canal"
		}
	}

	if water := tags["water"]; water != "" {
		switch water {
		case "reservoir":
			return "reservoir"
		case "lake", "pond":
			return "lake"
		}
	}

	if tags["natural"] == "water" {
		return "lake"
	}

	return ""
}

func (a *WaterBodyAdapter) determineSensitivity(name, waterType string, tags map[string]string) string {
	nameLower := strings.ToLower(name)

	// Check if it's a known drinking water source
	for drinkingSource := range a.drinkingWaterDB {
		if strings.Contains(nameLower, drinkingSource) {
			return "high"
		}
	}

	// Check for protected areas
	if tags["protected_area"] != "" || tags["designation"] != "" {
		return "high"
	}

	// Rivers are typically high sensitivity (often used for water supply)
	if waterType == "river" {
		return "high"
	}

	// Reservoirs are water storage
	if waterType == "reservoir" {
		return "high"
	}

	// Lakes and canals are medium
	if waterType == "lake" || waterType == "canal" {
		return "medium"
	}

	// Small streams are low
	if waterType == "stream" {
		return "low"
	}

	return "medium"
}

func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0 // km

	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0
	lon1Rad := lon1 * math.Pi / 180.0
	lon2Rad := lon2 * math.Pi / 180.0

	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func sortByDistance(waterBodies []models.WaterBody) {
	n := len(waterBodies)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if waterBodies[j].DistanceKm > waterBodies[j+1].DistanceKm {
				waterBodies[j], waterBodies[j+1] = waterBodies[j+1], waterBodies[j]
			}
		}
	}
}

func (a *WaterBodyAdapter) mockFetch(lat, lon float64) ([]models.WaterBody, error) {
	waterBodies := []models.WaterBody{}

	if math.Mod(lat, 0.5) < 0.3 {
		waterBodies = append(waterBodies, models.WaterBody{
			Name:        "Mock River Basin",
			Type:        "river",
			DistanceKm:  2.3,
			Sensitivity: "high",
		})
	}

	if math.Mod(lon, 1.0) > 0.6 {
		waterBodies = append(waterBodies, models.WaterBody{
			Name:        "Industrial Lake Reservoir",
			Type:        "lake",
			DistanceKm:  5.8,
			Sensitivity: "medium",
		})
	}

	return waterBodies, nil
}

// Overpass API response structures
type OverpassResponse struct {
	Version   float64           `json:"version"`
	Generator string            `json:"generator"`
	Elements  []OverpassElement `json:"elements"`
}

type OverpassElement struct {
	Type   string            `json:"type"`
	ID     int64             `json:"id"`
	Lat    float64           `json:"lat,omitempty"`
	Lon    float64           `json:"lon,omitempty"`
	Center *Center           `json:"center,omitempty"` // Added for "out center" query
	Tags   map[string]string `json:"tags"`
	Bounds *Bounds           `json:"bounds,omitempty"`
}

type Center struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type Bounds struct {
	MinLat float64 `json:"minlat"`
	MinLon float64 `json:"minlon"`
	MaxLat float64 `json:"maxlat"`
	MaxLon float64 `json:"maxlon"`
}
