package commands

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/regions"
)

var regionsCmd = &cobra.Command{
	Use:   "regions",
	Short: "List available regions",
	Long:  `Display all supported regions and their cloud provider zones.`,
	RunE:  runRegions,
}

func init() {
	rootCmd.AddCommand(regionsCmd)
}

func runRegions(cmd *cobra.Command, args []string) error {
	codes := regions.GetAllCodes()
	sort.Strings(codes)

	if isMock(cmd) {
		fmt.Println("\n[MOCK MODE - Showing available mock regions]")
	}

	fmt.Println("\n📍 Available Regions")
	fmt.Println("===================")

	for _, code := range codes {
		region, _ := regions.GetRegion(code)
		fmt.Printf("%s - %s\n", region.Code, region.Name)

		if len(region.CloudZones) > 0 && isVerbose(cmd) {
			fmt.Printf("   Cloud zones: %v\n", region.CloudZones)
		}
	}

	fmt.Printf("\nTotal: %d regions\n", len(codes))
	fmt.Println("\nUse 'cawo carbon --region <CODE>' to check carbon intensity")
	fmt.Println()

	return nil
}
