package scheduler

import (
	"fmt"
	"time"

	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/regions"
)

type Scheduler struct {
	carbonClient carbon.CarbonClient
	weights      ScoringWeights
}

func NewScheduler(carbonClient carbon.CarbonClient) *Scheduler {
	return &Scheduler{
		carbonClient: carbonClient,
		weights:      DefaultWeights,
	}
}

func (s *Scheduler) RecommendRegion(job *Job) (*RecommendationResponse, error) {
	candidateRegions := s.getCandidateRegions(job)
	
	if len(candidateRegions) == 0 {
		return nil, fmt.Errorf("no candidate regions available")
	}

	intensities, err := s.carbonClient.GetMultipleZones(candidateRegions)
	if err != nil {
		return nil, fmt.Errorf("failed to get carbon intensities: %w", err)
	}

	scores := make([]RegionScore, 0, len(intensities))
	var totalCO2 float64
	
	for _, intensity := range intensities {
		score := CalculateScore(intensity.CarbonIntensity, s.weights)
		estimatedCO2 := calculateJobCO2(job, intensity.CarbonIntensity)
		
		scores = append(scores, RegionScore{
			Region:          intensity.Zone,
			CarbonIntensity: intensity.CarbonIntensity,
			Score:           score,
			CarbonScore:     normalizeCarbonScore(intensity.CarbonIntensity),
		})
		
		totalCO2 += estimatedCO2
	}

	rankedScores := RankRegions(scores)
	avgCO2 := totalCO2 / float64(len(scores))

	recommendations := make([]Recommendation, 0, len(rankedScores))
	for i, score := range rankedScores {
		regionInfo, exists := regions.GetRegion(score.Region)
		regionName := score.Region
		if exists {
			regionName = regionInfo.Name
		}

		estimatedCO2 := calculateJobCO2(job, score.CarbonIntensity)
		savings := avgCO2 - estimatedCO2
		savingsPercent := (savings / avgCO2) * 100

		reason := s.generateReason(score, i == 0)

		recommendations = append(recommendations, Recommendation{
			Region:             score.Region,
			RegionName:         regionName,
			CarbonIntensity:    score.CarbonIntensity,
			EstimatedCO2KG:     estimatedCO2,
			Score:              score.Score,
			Rank:               i + 1,
			Reason:             reason,
			SavingsVsAverage:   savings,
			SavingsVsAveragePC: savingsPercent,
		})
	}

	best := recommendations[0]
	alternatives := recommendations[1:]
	if len(alternatives) > 5 {
		alternatives = alternatives[:5]
	}

	return &RecommendationResponse{
		BestRegion:       &best,
		Alternatives:     alternatives,
		AverageCO2:       avgCO2,
		PotentialSavings: best.SavingsVsAverage,
		Timestamp:        time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Scheduler) ScheduleJob(job *Job) error {
	if !job.CanSchedule() {
		return fmt.Errorf("job cannot be scheduled in status: %s", job.Status)
	}

	recommendation, err := s.RecommendRegion(job)
	if err != nil {
		return err
	}

	best := recommendation.BestRegion
	job.MarkScheduled(best.Region, best.CarbonIntensity)
	job.SavedCO2KG = best.SavingsVsAverage

	return nil
}

func (s *Scheduler) getCandidateRegions(job *Job) []string {
	allRegions := regions.GetAllCodes()

	if job.Constraints == nil {
		return allRegions
	}

	candidates := make([]string, 0)

	if len(job.Constraints.PreferredRegions) > 0 {
		candidates = append(candidates, job.Constraints.PreferredRegions...)
	} else {
		candidates = allRegions
	}

	if len(job.Constraints.ExcludedRegions) > 0 {
		excluded := make(map[string]bool)
		for _, region := range job.Constraints.ExcludedRegions {
			excluded[region] = true
		}

		filtered := make([]string, 0)
		for _, region := range candidates {
			if !excluded[region] {
				filtered = append(filtered, region)
			}
		}
		candidates = filtered
	}

	return candidates
}

func (s *Scheduler) generateReason(score RegionScore, isBest bool) string {
	level := carbon.GetCarbonLevel(score.CarbonIntensity)
	
	if isBest {
		switch level {
		case carbon.LevelVeryLow:
			return fmt.Sprintf("Excellent choice! Very low carbon intensity (%.0f gCO2/kWh)", score.CarbonIntensity)
		case carbon.LevelLow:
			return fmt.Sprintf("Good choice with low carbon intensity (%.0f gCO2/kWh)", score.CarbonIntensity)
		default:
			return fmt.Sprintf("Best available option with %.0f gCO2/kWh", score.CarbonIntensity)
		}
	}

	return fmt.Sprintf("Carbon intensity: %.0f gCO2/kWh", score.CarbonIntensity)
}

func calculateJobCO2(job *Job, carbonIntensity float64) float64 {
	powerKW := float64(job.Resources.CPU) * 0.1
	durationHours := float64(job.DurationMinutes) / 60.0
	energyKWh := powerKW * durationHours
	co2KG := (energyKWh * carbonIntensity) / 1000.0
	return co2KG
}
