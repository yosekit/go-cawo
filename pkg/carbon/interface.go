package carbon

type CarbonClient interface {
	GetCarbonIntensity(zone string) (*CarbonIntensity, error)
	GetMultipleZones(zones []string) ([]*CarbonIntensity, error)
}
