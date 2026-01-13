package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

type PopulationAdapter struct {
	httpClient  *http.Client
	useRealAPI  bool
	geonamesKey string
}

func NewPopulationAdapter(useRealAPI bool, geonamesKey string) *PopulationAdapter {
	return &PopulationAdapter{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		useRealAPI:  useRealAPI,
		geonamesKey: geonamesKey,
	}
}

func (a *PopulationAdapter) FetchPopulationDensity(ctx context.Context, lat, lon float64) (float64, error) {
	if !a.useRealAPI {
		return a.mockFetch(lat, lon)
	}
	return a.realFetch(ctx, lat, lon)
}

func (a *PopulationAdapter) realFetch(ctx context.Context, lat, lon float64) (float64, error) {
	url := fmt.Sprintf(
		"http://api.geonames.org/findNearbyPlaceNameJSON?lat=%f&lng=%f&username=%s&radius=50&maxRows=5",
		lat, lon, a.geonamesKey,
	)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("geonames API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("geonames API returned status %d: %s", resp.StatusCode, string(body))
	}

	var geonamesResp GeoNamesResponse
	if err := json.NewDecoder(resp.Body).Decode(&geonamesResp); err != nil {
		return 0, fmt.Errorf("failed to parse geonames response: %w", err)
	}

	return a.calculateDensityFromPlaces(geonamesResp.GeoNames, lat, lon), nil
}

func (a *PopulationAdapter) calculateDensityFromPlaces(places []GeoNamesPlace, refLat, refLon float64) float64 {
	if len(places) == 0 {
		return 100.0
	}

	closest := places[0]
	minDistance := haversineDistance(refLat, refLon, parseFloat(closest.Lat), parseFloat(closest.Lng))

	for _, place := range places[1:] {
		placeLat := parseFloat(place.Lat)
		placeLon := parseFloat(place.Lng)
		distance := haversineDistance(refLat, refLon, placeLat, placeLon)

		if distance < minDistance {
			minDistance = distance
			closest = place
		}
	}

	population := float64(closest.Population)

	if population > 1000000 {
		if minDistance < 5 {
			return 6000 + (5-minDistance)*400
		}
		return 3000 + (20-minDistance)*100
	} else if population > 100000 {
		if minDistance < 3 {
			return 3500
		}
		return 1500 + (15-minDistance)*150
	} else if population > 10000 {
		if minDistance < 2 {
			return 1500
		}
		return 500 + (10-minDistance)*100
	} else {
		if minDistance < 1 {
			return 400
		}
		return 50 + population/100
	}
}

func (a *PopulationAdapter) mockFetch(lat, lon float64) (float64, error) {
	urbanness := math.Abs(math.Sin(lat*10)) * math.Abs(math.Cos(lon*10))

	if urbanness > 0.7 {
		return 3500 + (urbanness * 2000), nil
	} else if urbanness > 0.4 {
		return 800 + (urbanness * 1500), nil
	} else {
		return 50 + (urbanness * 400), nil
	}
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

type GeoNamesResponse struct {
	GeoNames []GeoNamesPlace `json:"geonames"`
}

type GeoNamesPlace struct {
	Name        string `json:"name"`
	Lat         string `json:"lat"`
	Lng         string `json:"lng"`
	Population  int    `json:"population"`
	Distance    string `json:"distance"`
	CountryCode string `json:"countryCode"`
}
