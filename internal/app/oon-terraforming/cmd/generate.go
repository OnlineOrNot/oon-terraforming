package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/onlineornot/oon-terraforming/internal/client"
	"github.com/onlineornot/oon-terraforming/internal/generator"
	"github.com/spf13/cobra"
)

var (
	resourceType string
	outputDir    string
)

var validResourceTypes = []string{
	"onlineornot_check",
	"onlineornot_heartbeat",
	"onlineornot_status_page",
	"onlineornot_status_page_component",
	"onlineornot_status_page_component_group",
	"onlineornot_maintenance_window",
	"onlineornot_webhook",
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().StringVar(&resourceType, "resource-type", "", "Comma delimited list of resource(s) you wish to generate")
	generateCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (default: stdout)")
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate Terraform configuration from existing OnlineOrNot resources",
	Long: `Fetches resources from your OnlineOrNot account and outputs Terraform 
configuration (HCL) that can be used with the OnlineOrNot Terraform provider.

Examples:
  # Generate all resources to stdout
  oon-terraforming generate

  # Generate only checks
  oon-terraforming generate --resource-type onlineornot_check

  # Generate multiple resource types
  oon-terraforming generate --resource-type onlineornot_check,onlineornot_heartbeat

  # Generate to files in a directory
  oon-terraforming generate --output ./terraform/

Available resource types:
  - onlineornot_check
  - onlineornot_heartbeat
  - onlineornot_status_page
  - onlineornot_status_page_component
  - onlineornot_status_page_component_group
  - onlineornot_maintenance_window
  - onlineornot_webhook`,
	PreRun: sharedPreRun,
	RunE:   runGenerate,
}

func sharedPreRun(cmd *cobra.Command, args []string) {
	key := getAPIKey()
	if key == "" {
		log.Fatal("API key required. Set --api-key flag, ONLINEORNOT_API_KEY environment variable, or configure in ~/.oon-terraforming.yaml")
	}
}

func runGenerate(cmd *cobra.Command, args []string) error {
	key := getAPIKey()

	// Parse resource types
	var resourceTypes []string
	if resourceType != "" {
		resourceTypes = strings.Split(resourceType, ",")
		for i, rt := range resourceTypes {
			resourceTypes[i] = strings.TrimSpace(rt)
		}
		// Validate resource types
		for _, rt := range resourceTypes {
			if !isValidResourceType(rt) {
				return fmt.Errorf("invalid resource type: %s\nValid types: %s", rt, strings.Join(validResourceTypes, ", "))
			}
		}
	} else {
		resourceTypes = validResourceTypes
	}

	c := client.New(key)
	gen := generator.New(c)

	var output strings.Builder

	// Generate provider block
	output.WriteString(generator.ProviderBlock())
	output.WriteString("\n")

	for _, rt := range resourceTypes {
		log.Debugf("Generating %s resources", rt)
		hcl, err := gen.Generate(rt)
		if err != nil {
			return fmt.Errorf("error generating %s: %w", rt, err)
		}
		if hcl != "" {
			output.WriteString(hcl)
			output.WriteString("\n")
		}
	}

	if outputDir != "" {
		return writeToFiles(output.String(), outputDir)
	}

	fmt.Print(output.String())
	return nil
}

func isValidResourceType(rt string) bool {
	for _, valid := range validResourceTypes {
		if rt == valid {
			return true
		}
	}
	return false
}

func writeToFiles(content, dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	filename := fmt.Sprintf("%s/onlineornot.tf", dir)
	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	log.Infof("Wrote Terraform configuration to %s", filename)
	return nil
}
