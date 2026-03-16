package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/carbon"
)

var rootCmd = &cobra.Command{
	Use:   "cawo",
	Short: "Carbon-Aware Workload Orchestrator",
	Long:  `CAWO is a tool for optimizing workload placement based on carbon intensity data.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("api-key", "", "Electricity Maps API key")
	rootCmd.PersistentFlags().Bool("verbose", false, "Enable verbose output")
	rootCmd.PersistentFlags().Bool("mock", false, "Use mock data instead of real API")
}

func getAPIKey(cmd *cobra.Command) (string, error) {
	key, _ := cmd.Flags().GetString("api-key")
	if key == "" {
		key = os.Getenv("ELECTRICITY_MAPS_API_KEY")
	}
	if key == "" {
		return "", fmt.Errorf("API key not provided. Set ELECTRICITY_MAPS_API_KEY or use --api-key flag")
	}
	return key, nil
}

func isVerbose(cmd *cobra.Command) bool {
	verbose, _ := cmd.Flags().GetBool("verbose")
	return verbose
}

func isMock(cmd *cobra.Command) bool {
	mock, _ := cmd.Flags().GetBool("mock")
	return mock
}

func getClient(cmd *cobra.Command) (carbon.CarbonClient, error) {
	if isMock(cmd) {
		return carbon.NewMockClient(), nil
	}

	apiKey, err := getAPIKey(cmd)
	if err != nil {
		return nil, err
	}

	return carbon.NewClient(apiKey), nil
}
