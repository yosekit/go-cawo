package carbon

import (
	"fmt"
	"math/rand"
	"time"
)

type MockClient struct {
	cache *Cache
}

func NewMockClient() *MockClient {
	return &MockClient{
		cache: NewCache(5 * time.Minute),
	}
}

var mockData = map[string]float64{
	"NO":           23,
	"SE":           42,
	"FR":           56,
	"GB":           187,
	"DE":           287,
	"US-CAL-CISO":  245,
	"US-NW-PACW":   198,
	"US-MIDA-PJM":  356,
	"JP":           412,
	"SG":           398,
	"FI":           89,
	"DK-DK1":       156,
	"DK-DK2":       134,
	"ES":           178,
	"IT-NO":        223,
	"PL":           521,
	"CN-NE":        678,
	"IN-NO":        712,
	"AU-NSW":       543,
	"BR-CS":        98,
}

func (m *MockClient) GetCarbonIntensity(zone string) (*CarbonIntensity, error) {
	if cached := m.cache.Get(zone); cached != nil {
		return cached, nil
	}

	baseIntensity, exists := mockData[zone]
	if !exists {
		return nil, fmt.Errorf("zone %s not found in mock data", zone)
	}

	variation := (rand.Float64() - 0.5) * 20
	intensity := baseIntensity + variation

	now := time.Now()
	result := &CarbonIntensity{
		Zone:              zone,
		CarbonIntensity:   intensity,
		Datetime:          now.Add(-5 * time.Minute),
		UpdatedAt:         now,
		EmissionFactorType: "lifecycle",
		IsEstimated:       false,
		EstimationMethod:  nil,
	}

	m.cache.Set(zone, result)
	return result, nil
}

func (m *MockClient) GetMultipleZones(zones []string) ([]*CarbonIntensity, error) {
	results := make([]*CarbonIntensity, 0, len(zones))

	for _, zone := range zones {
		intensity, err := m.GetCarbonIntensity(zone)
		if err != nil {
			return nil, fmt.Errorf("failed to get data for zone %s: %w", zone, err)
		}
		results = append(results, intensity)
	}

	return results, nil
}

func GetMockZones() []string {
	zones := make([]string, 0, len(mockData))
	for zone := range mockData {
		zones = append(zones, zone)
	}
	return zones
}
