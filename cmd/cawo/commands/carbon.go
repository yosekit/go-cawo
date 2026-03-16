package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/regions"
)

var carbonCmd = &cobra.Command{
	Use:   "carbon",
	Short: "Get carbon intensity for a region",
	Long:  `Fetch real-time carbon intensity data for a specified region.`,
	RunE:  runCarbon,
}

func init() {
	rootCmd.AddCommand(carbonCmd)
	carbonCmd.Flags().StringP("region", "r", "", "Region code (e.g., DE, FR, NO)")
	carbonCmd.MarkFlagRequired("region")
}

func runCarbon(cmd *cobra.Command, args []string) error {
	client, err := getClient(cmd)
	if err != nil {
		return err
	}

	regionCode, _ := cmd.Flags().GetString("region")

	region, exists := regions.GetRegion(regionCode)
	if !exists && !isMock(cmd) {
		fmt.Printf("Warning: Region %s not in registry\n", regionCode)
	}

	intensity, err := client.GetCarbonIntensity(regionCode)
	if err != nil {
		return fmt.Errorf("failed to get carbon intensity: %w", err)
	}

	printCarbonIntensity(cmd, intensity, region, exists)

	return nil
}

func printCarbonIntensity(cmd *cobra.Command, intensity *carbon.CarbonIntensity, region regions.Region, regionExists bool) {
	level := carbon.GetCarbonLevel(intensity.CarbonIntensity)
	emoji := carbon.GetLevelEmoji(level)

	if isMock(cmd) {
		fmt.Println("\n[MOCK DATA - For testing purposes]")
	}

	fmt.Printf("\n%s Carbon Intensity Report\n", emoji)
	fmt.Println("========================")

	if regionExists {
		fmt.Printf("Region: %s (%s)\n", region.Name, intensity.Zone)
	} else {
		fmt.Printf("Zone: %s\n", intensity.Zone)
	}

	fmt.Printf("Carbon Intensity: %.0f gCO2/kWh\n", intensity.CarbonIntensity)
	fmt.Printf("Status: %s %s\n", emoji, level)
	fmt.Printf("Last Updated: %s\n", intensity.UpdatedAt.Format("2006-01-02 15:04:05"))

	if intensity.IsEstimated {
		fmt.Printf("⚠️  Note: This is an estimated value")
		if intensity.EstimationMethod != nil {
			fmt.Printf(" (method: %s)", *intensity.EstimationMethod)
		}
		fmt.Println()
	}

	if isVerbose(cmd) {
		fmt.Printf("\nData timestamp: %s\n", intensity.Datetime.Format("2006-01-02 15:04:05"))
		fmt.Printf("Emission factor type: %s\n", intensity.EmissionFactorType)
	}

	fmt.Println()
}
