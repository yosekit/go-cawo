package scheduler

import "math"

type ScoringWeights struct {
	CarbonWeight  float64
	CostWeight    float64
	LatencyWeight float64
}

var DefaultWeights = ScoringWeights{
	CarbonWeight:  0.7,
	CostWeight:    0.2,
	LatencyWeight: 0.1,
}

type RegionScore struct {
	Region          string
	CarbonIntensity float64
	Score           float64
	CarbonScore     float64
	CostScore       float64
	LatencyScore    float64
}

func CalculateScore(carbonIntensity float64, weights ScoringWeights) float64 {
	carbonScore := normalizeCarbonScore(carbonIntensity)
	return carbonScore * weights.CarbonWeight
}

func normalizeCarbonScore(intensity float64) float64 {
	minIntensity := 0.0
	maxIntensity := 1000.0
	
	normalized := 1.0 - ((intensity - minIntensity) / (maxIntensity - minIntensity))
	return math.Max(0.0, math.Min(1.0, normalized))
}

func RankRegions(scores []RegionScore) []RegionScore {
	ranked := make([]RegionScore, len(scores))
	copy(ranked, scores)
	
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if ranked[j].Score > ranked[i].Score {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}
	
	return ranked
}
