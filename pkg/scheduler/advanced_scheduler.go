package scheduler

import (
	"fmt"
	"math"
	"sort"
)

// SchedulingStrategy определяет стратегию планирования
type SchedulingStrategy string

const (
	StrategyGreenest = "greenest" // Минимальный CO2 (default)
	StrategyCheapest = "cheapest" // Минимальная стоимость
	StrategyFastest  = "fastest"  // Минимальная задержка
	StrategyBalanced = "balanced" // Баланс всех факторов
)

// RegionData содержит данные о регионе для принятия решений
type RegionData struct {
	Region          string
	CarbonIntensity float64 // gCO2/kWh
	CostPerKWh      float64 // USD per kWh
	LatencyMS       int     // ms от user location
	Available       bool    // Доступен ли регион
}

// AdvancedScheduler расширяет базовый планировщик multi-factor scoring
type AdvancedScheduler struct {
	weights  ScoringWeights
	strategy SchedulingStrategy
	regionDB map[string]RegionData
}

// NewAdvancedScheduler создает новый advanced scheduler
func NewAdvancedScheduler() *AdvancedScheduler {
	return &AdvancedScheduler{
		weights: ScoringWeights{
			CarbonWeight:  0.7,
			CostWeight:    0.2,
			LatencyWeight: 0.1,
		},
		strategy: StrategyGreenest,
		regionDB: initializeRegionDB(),
	}
}

// initializeRegionDB инициализирует базу данных регионов с mock данными
func initializeRegionDB() map[string]RegionData {
	return map[string]RegionData{
		"NO": { // Norway
			Region:          "NO",
			CarbonIntensity: 23.5,
			CostPerKWh:      0.08,
			LatencyMS:       45,
			Available:       true,
		},
		"FR": { // France
			Region:          "FR",
			CarbonIntensity: 56.2,
			CostPerKWh:      0.12,
			LatencyMS:       30,
			Available:       true,
		},
		"DE": { // Germany
			Region:          "DE",
			CarbonIntensity: 287.1,
			CostPerKWh:      0.15,
			LatencyMS:       25,
			Available:       true,
		},
		"US-CAL-CISO": { // California, USA
			Region:          "US-CAL-CISO",
			CarbonIntensity: 156.3,
			CostPerKWh:      0.18,
			LatencyMS:       150,
			Available:       true,
		},
		"JP": { // Japan
			Region:          "JP",
			CarbonIntensity: 485.7,
			CostPerKWh:      0.22,
			LatencyMS:       200,
			Available:       true,
		},
		"SE": { // Sweden
			Region:          "SE",
			CarbonIntensity: 12.8,
			CostPerKWh:      0.09,
			LatencyMS:       50,
			Available:       true,
		},
		"DK": { // Denmark
			Region:          "DK",
			CarbonIntensity: 154.2,
			CostPerKWh:      0.14,
			LatencyMS:       40,
			Available:       true,
		},
		"NL": { // Netherlands
			Region:          "NL",
			CarbonIntensity: 312.4,
			CostPerKWh:      0.16,
			LatencyMS:       35,
			Available:       true,
		},
	}
}

// SetStrategy устанавливает стратегию планирования
func (s *AdvancedScheduler) SetStrategy(strategy SchedulingStrategy) {
	s.strategy = strategy

	switch strategy {
	case StrategyGreenest:
		s.weights = ScoringWeights{0.9, 0.05, 0.05}
	case StrategyCheapest:
		s.weights = ScoringWeights{0.1, 0.8, 0.1}
	case StrategyFastest:
		s.weights = ScoringWeights{0.1, 0.1, 0.8}
	case StrategyBalanced:
		s.weights = ScoringWeights{0.5, 0.3, 0.2}
	default:
		s.weights = ScoringWeights{0.7, 0.2, 0.1}
	}
}

// GetStrategy возвращает текущую стратегию
func (s *AdvancedScheduler) GetStrategy() SchedulingStrategy {
	return s.strategy
}

// CalculateScore рассчитывает общий score для региона
func (s *AdvancedScheduler) CalculateScore(regionData RegionData) float64 {
	carbonScore := s.normalizeCarbonScore(regionData.CarbonIntensity)
	costScore := s.normalizeCostScore(regionData.CostPerKWh)
	latencyScore := s.normalizeLatencyScore(regionData.LatencyMS)

	return (carbonScore*s.weights.CarbonWeight +
		costScore*s.weights.CostWeight +
		latencyScore*s.weights.LatencyWeight)
}

// normalizeCarbonScore нормализует carbon intensity score (меньше = лучше)
func (s *AdvancedScheduler) normalizeCarbonScore(carbonIntensity float64) float64 {
	// Минимальное значение (лучшее) = 1.0, максимальное = 0.0
	maxCarbon := 500.0 // Максимальное ожидаемое значение
	if carbonIntensity <= 0 {
		return 1.0
	}

	// Экспоненциальная функция: очень низкие значения получают почти 1.0
	score := 1.0 - math.Pow(carbonIntensity/maxCarbon, 0.5)

	// Обеспечиваем диапазон 0.0-1.0
	return math.Max(0.0, math.Min(1.0, score))
}

// normalizeCostScore нормализует cost score (меньше = лучше)
func (s *AdvancedScheduler) normalizeCostScore(costPerKWh float64) float64 {
	// Минимальная стоимость = 1.0, максимальная = 0.0
	maxCost := 0.3 // USD per kWh
	if costPerKWh <= 0 {
		return 1.0
	}

	score := 1.0 - (costPerKWh / maxCost)
	return math.Max(0.0, math.Min(1.0, score))
}

// normalizeLatencyScore нормализует latency score (меньше = лучше)
func (s *AdvancedScheduler) normalizeLatencyScore(latencyMS int) float64 {
	// Минимальная задержка = 1.0, максимальная = 0.0
	maxLatency := 300 // ms
	if latencyMS <= 0 {
		return 1.0
	}

	score := 1.0 - (float64(latencyMS) / float64(maxLatency))
	return math.Max(0.0, math.Min(1.0, score))
}

// SelectBestRegion выбирает лучший регион на основе текущей стратегии
func (s *AdvancedScheduler) SelectBestRegion(constraints *Constraints) (string, float64, error) {
	if constraints == nil {
		constraints = &Constraints{}
	}

	availableRegions := s.filterAvailableRegions(constraints)
	if len(availableRegions) == 0 {
		return "", 0, fmt.Errorf("no available regions matching constraints")
	}

	// Рассчитываем scores для всех доступных регионов
	scores := make(map[string]float64)
	for region, data := range availableRegions {
		scores[region] = s.CalculateScore(data)
	}

	// Выбираем регион с наивысшим score
	bestRegion := ""
	bestScore := -1.0

	for region, score := range scores {
		if score > bestScore {
			bestScore = score
			bestRegion = region
		}
	}

	if bestRegion == "" {
		return "", 0, fmt.Errorf("failed to select best region")
	}

	return bestRegion, availableRegions[bestRegion].CarbonIntensity, nil
}

// filterAvailableRegions фильтрует регионы по constraints
func (s *AdvancedScheduler) filterAvailableRegions(constraints *Constraints) map[string]RegionData {
	filtered := make(map[string]RegionData)

	for region, data := range s.regionDB {
		if !data.Available {
			continue
		}

		// Проверяем максимальную carbon intensity
		if constraints.MaxCarbonIntensity != nil && data.CarbonIntensity > *constraints.MaxCarbonIntensity {
			continue
		}

		// Проверяем предпочитаемые регионы
		if len(constraints.PreferredRegions) > 0 {
			found := false
			for _, pref := range constraints.PreferredRegions {
				if pref == region {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Проверяем исключенные регионы
		if len(constraints.ExcludedRegions) > 0 {
			excluded := false
			for _, excl := range constraints.ExcludedRegions {
				if excl == region {
					excluded = true
					break
				}
			}
			if excluded {
				continue
			}
		}

		// Проверяем максимальную задержку
		if constraints.MaxLatencyMS != nil && data.LatencyMS > *constraints.MaxLatencyMS {
			continue
		}

		filtered[region] = data
	}

	return filtered
}

// GetRegionData возвращает данные по региону
func (s *AdvancedScheduler) GetRegionData(region string) (RegionData, bool) {
	data, exists := s.regionDB[region]
	return data, exists
}

// GetAllRegions возвращает список всех регионов с их данными
func (s *AdvancedScheduler) GetAllRegions() []RegionData {
	var regions []RegionData
	for _, data := range s.regionDB {
		regions = append(regions, data)
	}

	// Сортируем по carbon intensity (по возрастанию)
	sort.Slice(regions, func(i, j int) bool {
		return regions[i].CarbonIntensity < regions[j].CarbonIntensity
	})

	return regions
}

// UpdateRegionData обновляет данные региона
func (s *AdvancedScheduler) UpdateRegionData(region string, data RegionData) {
	s.regionDB[region] = data
}

// SetRegionAvailability устанавливает доступность региона
func (s *AdvancedScheduler) SetRegionAvailability(region string, available bool) {
	if data, exists := s.regionDB[region]; exists {
		data.Available = available
		s.regionDB[region] = data
	}
}

// CalculateSavings оценивает потенциальную экономию CO2 для задания
// NormalizeSchedulingStrategy возвращает известную стратегию или greenest по умолчанию.
func NormalizeSchedulingStrategy(s SchedulingStrategy) SchedulingStrategy {
	switch s {
	case StrategyGreenest, StrategyCheapest, StrategyFastest, StrategyBalanced:
		return s
	default:
		return StrategyGreenest
	}
}

// StrategyWeights возвращает веса для стратегии без мутации глобального планировщика.
func StrategyWeights(strategy SchedulingStrategy) ScoringWeights {
	switch NormalizeSchedulingStrategy(strategy) {
	case StrategyGreenest:
		return ScoringWeights{0.9, 0.05, 0.05}
	case StrategyCheapest:
		return ScoringWeights{0.1, 0.8, 0.1}
	case StrategyFastest:
		return ScoringWeights{0.1, 0.1, 0.8}
	case StrategyBalanced:
		return ScoringWeights{0.5, 0.3, 0.2}
	default:
		return ScoringWeights{0.7, 0.2, 0.1}
	}
}

// CalculateAdvancedScore комбинирует нормализованные carbon/cost/latency с заданными весами.
func CalculateAdvancedScore(carbonIntensity, costPerKWh float64, latencyMS int, weights ScoringWeights) float64 {
	tmp := &AdvancedScheduler{weights: weights}
	return tmp.CalculateScore(RegionData{
		CarbonIntensity: carbonIntensity,
		CostPerKWh:      costPerKWh,
		LatencyMS:       latencyMS,
		Available:       true,
	})
}

// NormalizedRegionScores — нормализованные компоненты [0,1] для ответа API (без весов).
func NormalizedRegionScores(carbonIntensity, costPerKWh float64, latencyMS int) (carbon, cost, latency float64) {
	tmp := &AdvancedScheduler{}
	rd := RegionData{
		CarbonIntensity: carbonIntensity,
		CostPerKWh:      costPerKWh,
		LatencyMS:       latencyMS,
	}
	return tmp.normalizeCarbonScore(rd.CarbonIntensity),
		tmp.normalizeCostScore(rd.CostPerKWh),
		tmp.normalizeLatencyScore(rd.LatencyMS)
}

func (s *AdvancedScheduler) CalculateSavings(job *Job, targetRegion string) (float64, string, error) {
	if job.ScheduledRegion == "" {
		return 0, "", fmt.Errorf("job has no scheduled region")
	}

	sourceData, sourceExists := s.GetRegionData(job.ScheduledRegion)
	targetData, targetExists := s.GetRegionData(targetRegion)

	if !sourceExists || !targetExists {
		return 0, "", fmt.Errorf("invalid region data")
	}

	// Рассчитываем CO2 для исходного и целевого регионов
	sourceCO2 := job.CalculateCO2(sourceData.CarbonIntensity)
	targetCO2 := job.CalculateCO2(targetData.CarbonIntensity)

	savings := sourceCO2 - targetCO2

	// Генерируем объяснение
	reason := ""
	if savings > 0 {
		reason = fmt.Sprintf("Moving from %s (%d gCO2/kWh) to %s (%d gCO2/kWh) saves %.2f kg CO2",
			job.ScheduledRegion, int(sourceData.CarbonIntensity),
			targetRegion, int(targetData.CarbonIntensity),
			savings)
	} else if savings < 0 {
		reason = fmt.Sprintf("Warning: %s has higher carbon intensity (%d gCO2/kWh) than %s (%d gCO2/kWh)",
			targetRegion, int(targetData.CarbonIntensity),
			job.ScheduledRegion, int(sourceData.CarbonIntensity))
	} else {
		reason = "No carbon savings potential"
	}

	return savings, reason, nil
}
