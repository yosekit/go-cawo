package regions

type Region struct {
	Code       string
	Name       string
	Country    string
	CloudZones []string
}

var KnownRegions = map[string]Region{
	"DE": {
		Code:       "DE",
		Name:       "Germany",
		Country:    "Germany",
		CloudZones: []string{"eu-central-1", "europe-west3"},
	},
	"FR": {
		Code:       "FR",
		Name:       "France",
		Country:    "France",
		CloudZones: []string{"eu-west-3", "europe-west9"},
	},
	"NO": {
		Code:       "NO",
		Name:       "Norway",
		Country:    "Norway",
		CloudZones: []string{"europe-north1"},
	},
	"SE": {
		Code:       "SE",
		Name:       "Sweden",
		Country:    "Sweden",
		CloudZones: []string{"europe-north1"},
	},
	"GB": {
		Code:       "GB",
		Name:       "United Kingdom",
		Country:    "United Kingdom",
		CloudZones: []string{"eu-west-2", "europe-west2"},
	},
	"US-CAL-CISO": {
		Code:       "US-CAL-CISO",
		Name:       "California",
		Country:    "United States",
		CloudZones: []string{"us-west-1", "us-west1"},
	},
	"US-NW-PACW": {
		Code:       "US-NW-PACW",
		Name:       "Pacific Northwest",
		Country:    "United States",
		CloudZones: []string{"us-west-2"},
	},
	"US-MIDA-PJM": {
		Code:       "US-MIDA-PJM",
		Name:       "Mid-Atlantic",
		Country:    "United States",
		CloudZones: []string{"us-east-1", "us-east4"},
	},
	"JP": {
		Code:       "JP",
		Name:       "Japan",
		Country:    "Japan",
		CloudZones: []string{"ap-northeast-1", "asia-northeast1"},
	},
	"SG": {
		Code:       "SG",
		Name:       "Singapore",
		Country:    "Singapore",
		CloudZones: []string{"ap-southeast-1", "asia-southeast1"},
	},
	"FI": {
		Code:       "FI",
		Name:       "Finland",
		Country:    "Finland",
		CloudZones: []string{"europe-north1"},
	},
	"DK-DK1": {
		Code:       "DK-DK1",
		Name:       "Denmark West",
		Country:    "Denmark",
		CloudZones: []string{"europe-west1"},
	},
	"DK-DK2": {
		Code:       "DK-DK2",
		Name:       "Denmark East",
		Country:    "Denmark",
		CloudZones: []string{"europe-north1"},
	},
	"ES": {
		Code:       "ES",
		Name:       "Spain",
		Country:    "Spain",
		CloudZones: []string{"europe-west1"},
	},
	"IT-NO": {
		Code:       "IT-NO",
		Name:       "Northern Italy",
		Country:    "Italy",
		CloudZones: []string{"europe-west8"},
	},
	"PL": {
		Code:       "PL",
		Name:       "Poland",
		Country:    "Poland",
		CloudZones: []string{"europe-central2"},
	},
	"CN-NE": {
		Code:       "CN-NE",
		Name:       "Northeast China",
		Country:    "China",
		CloudZones: []string{"asia-east1"},
	},
	"IN-NO": {
		Code:       "IN-NO",
		Name:       "Northern India",
		Country:    "India",
		CloudZones: []string{"asia-south1"},
	},
	"AU-NSW": {
		Code:       "AU-NSW",
		Name:       "New South Wales",
		Country:    "Australia",
		CloudZones: []string{"australia-southeast1"},
	},
	"BR-CS": {
		Code:       "BR-CS",
		Name:       "Central-South Brazil",
		Country:    "Brazil",
		CloudZones: []string{"southamerica-east1"},
	},
}

func GetRegion(code string) (Region, bool) {
	region, exists := KnownRegions[code]
	return region, exists
}

func GetAllCodes() []string {
	codes := make([]string, 0, len(KnownRegions))
	for code := range KnownRegions {
		codes = append(codes, code)
	}
	return codes
}
