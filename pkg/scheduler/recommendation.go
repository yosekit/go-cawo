package scheduler

type Recommendation struct {
	Region              string  `json:"region"`
	RegionName          string  `json:"region_name"`
	CarbonIntensity     float64 `json:"carbon_intensity"`
	EstimatedCO2KG      float64 `json:"estimated_co2_kg"`
	Score               float64 `json:"score"`
	Rank                int     `json:"rank"`
	Reason              string  `json:"reason"`
	SavingsVsAverage    float64 `json:"savings_vs_average_kg"`
	SavingsVsAveragePC  float64 `json:"savings_vs_average_percent"`
}

type RecommendationResponse struct {
	JobID            string           `json:"job_id,omitempty"`
	BestRegion       *Recommendation  `json:"best_region"`
	Alternatives     []Recommendation `json:"alternatives"`
	AverageCO2       float64          `json:"average_co2_kg"`
	PotentialSavings float64          `json:"potential_savings_kg"`
	Timestamp        string           `json:"timestamp"`
}
