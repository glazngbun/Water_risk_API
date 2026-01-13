package adapters

import (
	"context"
	"math"
)

type LandUseAdapter struct {
	useRealAPI bool
}

func NewLandUseAdapter() *LandUseAdapter {
	return &LandUseAdapter{
		useRealAPI: false,
	}
}

func (a *LandUseAdapter) FetchLandUseType(ctx context.Context, lat, lon float64) (string, error) {
	landUseTypes := []string{
		"industrial",
		"agricultural",
		"residential",
		"commercial",
		"mixed-use",
		"protected-area",
	}

	seed := int(math.Abs(lat)*1000 + math.Abs(lon)*1000)
	index := seed % len(landUseTypes)

	return landUseTypes[index], nil
}
