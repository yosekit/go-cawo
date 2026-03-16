package carbon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL        = "https://api.electricitymap.org/v3"
	DefaultTimeout = 10 * time.Second
)

type Client struct {
	apiKey     string
	httpClient *http.Client
	cache      *Cache
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		cache: NewCache(5 * time.Minute),
	}
}

func (c *Client) GetCarbonIntensity(zone string) (*CarbonIntensity, error) {
	if cached := c.cache.Get(zone); cached != nil {
		return cached, nil
	}

	url := fmt.Sprintf("%s/carbon-intensity/latest?zone=%s", BaseURL, zone)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("auth-token", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp CarbonIntensityResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	datetime, _ := time.Parse(time.RFC3339, apiResp.Datetime)
	updatedAt, _ := time.Parse(time.RFC3339, apiResp.UpdatedAt)

	result := &CarbonIntensity{
		Zone:              apiResp.Zone,
		CarbonIntensity:   apiResp.CarbonIntensity,
		Datetime:          datetime,
		UpdatedAt:         updatedAt,
		EmissionFactorType: apiResp.EmissionFactorType,
		IsEstimated:       apiResp.IsEstimated,
		EstimationMethod:  apiResp.EstimationMethod,
	}

	c.cache.Set(zone, result)
	return result, nil
}

func (c *Client) GetMultipleZones(zones []string) ([]*CarbonIntensity, error) {
	results := make([]*CarbonIntensity, 0, len(zones))
	
	for _, zone := range zones {
		intensity, err := c.GetCarbonIntensity(zone)
		if err != nil {
			return nil, fmt.Errorf("failed to get data for zone %s: %w", zone, err)
		}
		results = append(results, intensity)
	}
	
	return results, nil
}
