package models

type AssessmentRequest struct {
	IndustryType  string  `json:"industry_type"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	WaterUsageM3  float64 `json:"water_usage_m3"`
	TreatmentType string  `json:"treatment_type"`
}

type AssessmentResponse struct {
	RiskScore           string               `json:"risk_score"`
	RiskValue           float64              `json:"risk_value"`
	ContributingFactors []ContributingFactor `json:"contributing_factors"`
	MitigationActions   []string             `json:"mitigation_actions"`
	LocationContext     LocationContext      `json:"location_context"`
}

type ContributingFactor struct {
	Factor      string  `json:"factor"`
	Impact      string  `json:"impact"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}

type LocationContext struct {
	NearbyWaterBodies []WaterBody `json:"nearby_water_bodies"`
	PopulationDensity float64     `json:"population_density"`
	LandUseType       string      `json:"land_use_type"`
	ProximityRisk     string      `json:"proximity_risk"`
}

type WaterBody struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	DistanceKm  float64 `json:"distance_km"`
	Sensitivity string  `json:"sensitivity"`
}

type IndustryProfile struct {
	BaseRisk       float64
	WaterIntensity float64
	PollutantTypes []string
}
