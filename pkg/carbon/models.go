package carbon

import "time"

type CarbonIntensity struct {
	Zone              string    `json:"zone"`
	CarbonIntensity   float64   `json:"carbonIntensity"`
	Datetime          time.Time `json:"datetime"`
	UpdatedAt         time.Time `json:"updatedAt"`
	EmissionFactorType string   `json:"emissionFactorType"`
	IsEstimated       bool      `json:"isEstimated"`
	EstimationMethod  *string   `json:"estimationMethod"`
}

type PowerBreakdown struct {
	FossilFreePercentage float64            `json:"fossilFreePercentage"`
	RenewablePercentage  float64            `json:"renewablePercentage"`
	PowerProductionBreakdown map[string]float64 `json:"powerProductionBreakdown"`
}

type CarbonIntensityResponse struct {
	Zone              string          `json:"zone"`
	CarbonIntensity   float64         `json:"carbonIntensity"`
	Datetime          string          `json:"datetime"`
	UpdatedAt         string          `json:"updatedAt"`
	EmissionFactorType string         `json:"emissionFactorType"`
	IsEstimated       bool            `json:"isEstimated"`
	EstimationMethod  *string         `json:"estimationMethod"`
	PowerBreakdown    *PowerBreakdown `json:"powerConsumptionBreakdown,omitempty"`
}

type CarbonLevel string

const (
	LevelVeryLow  CarbonLevel = "Very Low"
	LevelLow      CarbonLevel = "Low"
	LevelMedium   CarbonLevel = "Medium"
	LevelHigh     CarbonLevel = "High"
	LevelVeryHigh CarbonLevel = "Very High"
)

func GetCarbonLevel(intensity float64) CarbonLevel {
	switch {
	case intensity < 50:
		return LevelVeryLow
	case intensity < 150:
		return LevelLow
	case intensity < 300:
		return LevelMedium
	case intensity < 500:
		return LevelHigh
	default:
		return LevelVeryHigh
	}
}

func GetLevelEmoji(level CarbonLevel) string {
	switch level {
	case LevelVeryLow:
		return "🌱"
	case LevelLow:
		return "✅"
	case LevelMedium:
		return "⚠️"
	case LevelHigh:
		return "🔶"
	case LevelVeryHigh:
		return "🔥"
	default:
		return "❓"
	}
}
