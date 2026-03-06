package cmd

import (
	"fmt"
	"strings"

	"github.com/onlineornot/oon-terraforming/internal/client"
	"github.com/onlineornot/oon-terraforming/internal/generator"
	"github.com/spf13/cobra"
)

var (
	importResourceType   string
	useModernImportBlock bool
)

func init() {
	rootCmd.AddCommand(importCmd)

	importCmd.Flags().StringVar(&importResourceType, "resource-type", "", "Comma delimited list of resource(s) you wish to import")
	importCmd.Flags().BoolVar(&useModernImportBlock, "modern-import-block", false, "Whether to generate HCL import blocks for generated resources instead of terraform import compatible CLI commands. This is only compatible with Terraform 1.5+")
}

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Generate Terraform import commands or import blocks",
	Long: `Outputs import commands for bringing existing OnlineOrNot resources 
under Terraform management.

Examples:
  # Generate import commands (for Terraform < 1.5)
  oon-terraforming import

  # Generate import blocks (for Terraform >= 1.5)
  oon-terraforming import --modern-import-block

  # Generate only for checks
  oon-terraforming import --resource-type onlineornot_check`,
	PreRun: sharedPreRun,
	RunE:   runImport,
}

func runImport(cmd *cobra.Command, args []string) error {
	key := getAPIKey()

	// Parse resource types
	var resourceTypes []string
	if importResourceType != "" {
		resourceTypes = strings.Split(importResourceType, ",")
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

	if !useModernImportBlock {
		output.WriteString("#!/bin/bash\n")
		output.WriteString("# Import commands for OnlineOrNot resources\n")
		output.WriteString("# Run these commands after creating your Terraform configuration\n\n")
	}

	for _, rt := range resourceTypes {
		log.Debugf("Generating imports for %s resources", rt)
		imports, err := gen.GenerateImports(rt, useModernImportBlock)
		if err != nil {
			return fmt.Errorf("error generating imports for %s: %w", rt, err)
		}
		if imports != "" {
			output.WriteString(imports)
			output.WriteString("\n")
		}
	}

	fmt.Print(output.String())
	return nil
}
