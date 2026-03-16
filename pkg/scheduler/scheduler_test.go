package scheduler

import (
	"testing"

	"github.com/yosekit/go-cawo/pkg/carbon"
)

func TestScheduleJob(t *testing.T) {
	mockClient := carbon.NewMockClient()
	scheduler := NewScheduler(mockClient)

	job := NewJob("test-job", JobTypeBatch, Resources{CPU: 4, RAMMB: 8192}, 60)

	err := scheduler.ScheduleJob(job)
	if err != nil {
		t.Fatalf("Failed to schedule job: %v", err)
	}

	if job.Status != JobStatusScheduled {
		t.Errorf("Expected status %s, got %s", JobStatusScheduled, job.Status)
	}

	if job.ScheduledRegion == "" {
		t.Error("Expected scheduled region to be set")
	}

	if job.CarbonIntensity == 0 {
		t.Error("Expected carbon intensity to be set")
	}
}

func TestRecommendRegion(t *testing.T) {
	mockClient := carbon.NewMockClient()
	scheduler := NewScheduler(mockClient)

	job := NewJob("test-job", JobTypeBatch, Resources{CPU: 8, RAMMB: 16384}, 120)

	recommendation, err := scheduler.RecommendRegion(job)
	if err != nil {
		t.Fatalf("Failed to get recommendations: %v", err)
	}

	if recommendation.BestRegion == nil {
		t.Fatal("Expected best region recommendation")
	}

	if len(recommendation.Alternatives) == 0 {
		t.Error("Expected alternative recommendations")
	}

	if recommendation.BestRegion.CarbonIntensity <= 0 {
		t.Error("Expected positive carbon intensity")
	}
}

func TestJobConstraints(t *testing.T) {
	mockClient := carbon.NewMockClient()
	scheduler := NewScheduler(mockClient)

	maxCarbon := 100.0
	job := NewJob("test-job", JobTypeBatch, Resources{CPU: 4, RAMMB: 8192}, 60)
	job.Constraints = &Constraints{
		MaxCarbonIntensity: &maxCarbon,
		PreferredRegions:   []string{"NO", "SE", "FR"},
	}

	recommendation, err := scheduler.RecommendRegion(job)
	if err != nil {
		t.Fatalf("Failed to get recommendations: %v", err)
	}

	if recommendation.BestRegion.CarbonIntensity > maxCarbon {
		t.Errorf("Best region carbon intensity %.0f exceeds max %.0f",
			recommendation.BestRegion.CarbonIntensity, maxCarbon)
	}
}

func TestCalculateCO2(t *testing.T) {
	job := NewJob("test-job", JobTypeBatch, Resources{CPU: 4, RAMMB: 8192}, 60)

	carbonIntensity := 200.0
	co2 := job.calculateCO2(carbonIntensity)

	if co2 <= 0 {
		t.Error("Expected positive CO2 calculation")
	}

	expectedPowerKW := 4.0 * 0.1
	expectedDurationH := 60.0 / 60.0 // Convert minutes to hours
	expectedEnergyKWh := expectedPowerKW * expectedDurationH
	expectedCO2 := (expectedEnergyKWh * carbonIntensity) / 1000.0

	if co2 != expectedCO2 {
		t.Errorf("Expected CO2 %.4f, got %.4f", expectedCO2, co2)
	}
}
