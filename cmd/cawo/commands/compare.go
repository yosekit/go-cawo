package commands

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/regions"
)

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compare carbon intensity across multiple regions",
	Long:  `Compare carbon intensity data for multiple regions and identify the greenest option.`,
	RunE:  runCompare,
}

func init() {
	rootCmd.AddCommand(compareCmd)
	compareCmd.Flags().StringSliceP("regions", "r", nil, "Comma-separated list of region codes (e.g., DE,FR,NO)")
	compareCmd.MarkFlagRequired("regions")
}

type regionComparison struct {
	zone      string
	name      string
	intensity float64
	level     carbon.CarbonLevel
}

func runCompare(cmd *cobra.Command, args []string) error {
	client, err := getClient(cmd)
	if err != nil {
		return err
	}

	regionCodes, _ := cmd.Flags().GetStringSlice("regions")

	if len(regionCodes) < 2 {
		return fmt.Errorf("at least 2 regions required for comparison")
	}

	intensities, err := client.GetMultipleZones(regionCodes)
	if err != nil {
		return fmt.Errorf("failed to get carbon intensity data: %w", err)
	}

	comparisons := make([]regionComparison, 0, len(intensities))
	for _, intensity := range intensities {
		region, exists := regions.GetRegion(intensity.Zone)
		name := intensity.Zone
		if exists {
			name = region.Name
		}

		comparisons = append(comparisons, regionComparison{
			zone:      intensity.Zone,
			name:      name,
			intensity: intensity.CarbonIntensity,
			level:     carbon.GetCarbonLevel(intensity.CarbonIntensity),
		})
	}

	sort.Slice(comparisons, func(i, j int) bool {
		return comparisons[i].intensity < comparisons[j].intensity
	})

	printComparison(comparisons, isMock(cmd))

	return nil
}

func printComparison(comparisons []regionComparison, mock bool) {
	if mock {
		fmt.Println("\n[MOCK DATA - For testing purposes]")
	}

	fmt.Println("\n🌍 Carbon Intensity Comparison")
	fmt.Println("==============================")
	fmt.Println()

	best := comparisons[0]
	worst := comparisons[len(comparisons)-1]

	fmt.Printf("🌱 Best Region: %s (%s)\n", best.name, best.zone)
	fmt.Printf("   Carbon Intensity: %.0f gCO2/kWh\n\n", best.intensity)

	if len(comparisons) > 2 {
		fmt.Println("Other Regions:")
		for _, comp := range comparisons[1 : len(comparisons)-1] {
			emoji := carbon.GetLevelEmoji(comp.level)
			diff := ((comp.intensity - best.intensity) / best.intensity) * 100
			fmt.Printf("   %s %s (%s): %.0f gCO2/kWh (+%.0f%%)\n",
				emoji, comp.name, comp.zone, comp.intensity, diff)
		}
		fmt.Println()
	}

	fmt.Printf("🔥 Worst Region: %s (%s)\n", worst.name, worst.zone)
	fmt.Printf("   Carbon Intensity: %.0f gCO2/kWh\n", worst.intensity)

	savings := worst.intensity - best.intensity
	savingsPercent := (savings / worst.intensity) * 100

	fmt.Printf("\n💡 Potential Savings: %.0f gCO2/kWh (%.1f%% reduction)\n", savings, savingsPercent)
	fmt.Printf("   Choosing %s over %s can reduce emissions by %.1f%%\n\n",
		best.name, worst.name, savingsPercent)
}
