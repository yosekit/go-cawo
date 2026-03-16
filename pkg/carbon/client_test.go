package carbon

import (
	"testing"
	"time"
)

func TestGetCarbonLevel(t *testing.T) {
	tests := []struct {
		intensity float64
		expected  CarbonLevel
	}{
		{25, LevelVeryLow},
		{75, LevelLow},
		{200, LevelMedium},
		{400, LevelHigh},
		{600, LevelVeryHigh},
	}

	for _, tt := range tests {
		result := GetCarbonLevel(tt.intensity)
		if result != tt.expected {
			t.Errorf("GetCarbonLevel(%.0f) = %v, want %v", tt.intensity, result, tt.expected)
		}
	}
}

func TestCacheExpiration(t *testing.T) {
	cache := NewCache(100 * time.Millisecond)
	
	data := &CarbonIntensity{
		Zone:            "TEST",
		CarbonIntensity: 100,
	}
	
	cache.Set("TEST", data)
	
	if got := cache.Get("TEST"); got == nil {
		t.Error("Expected cached data, got nil")
	}
	
	time.Sleep(150 * time.Millisecond)
	
	if got := cache.Get("TEST"); got != nil {
		t.Error("Expected nil after expiration, got data")
	}
}

func TestCacheHitMiss(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	
	if got := cache.Get("NONEXISTENT"); got != nil {
		t.Error("Expected nil for non-existent key")
	}
	
	data := &CarbonIntensity{
		Zone:            "TEST",
		CarbonIntensity: 150,
	}
	cache.Set("TEST", data)
	
	if got := cache.Get("TEST"); got == nil {
		t.Error("Expected cached data")
	} else if got.CarbonIntensity != 150 {
		t.Errorf("Expected intensity 150, got %.0f", got.CarbonIntensity)
	}
}
