package generator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/onlineornot/oon-terraforming/internal/client"
	"github.com/zclconf/go-cty/cty"
)

// Generator generates Terraform configuration
type Generator struct {
	client *client.Client
}

// New creates a new Generator
func New(c *client.Client) *Generator {
	return &Generator{client: c}
}

// ProviderBlock returns the provider configuration block
func ProviderBlock() string {
	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	// terraform block
	tfBlock := rootBody.AppendNewBlock("terraform", nil)
	tfBody := tfBlock.Body()

	reqProvidersBlock := tfBody.AppendNewBlock("required_providers", nil)
	reqProvidersBody := reqProvidersBlock.Body()

	reqProvidersBody.SetAttributeValue("onlineornot", cty.ObjectVal(map[string]cty.Value{
		"source": cty.StringVal("onlineornot/onlineornot"),
	}))

	rootBody.AppendNewline()

	// provider block
	providerBlock := rootBody.AppendNewBlock("provider", []string{"onlineornot"})
	providerBody := providerBlock.Body()
	_ = providerBody // Empty provider block, API key set via env var

	rootBody.AppendNewline()

	return string(f.Bytes())
}

// Generate generates HCL for a resource type
func (g *Generator) Generate(resourceType string) (string, error) {
	switch resourceType {
	case "onlineornot_check":
		return g.generateChecks()
	case "onlineornot_heartbeat":
		return g.generateHeartbeats()
	case "onlineornot_status_page":
		return g.generateStatusPages()
	case "onlineornot_status_page_component":
		return g.generateStatusPageComponents()
	case "onlineornot_status_page_component_group":
		return g.generateStatusPageComponentGroups()
	case "onlineornot_maintenance_window":
		return g.generateMaintenanceWindows()
	case "onlineornot_webhook":
		return g.generateWebhooks()
	default:
		return "", fmt.Errorf("unknown resource type: %s", resourceType)
	}
}

// GenerateImports generates import commands/blocks for a resource type
func (g *Generator) GenerateImports(resourceType string, modern bool) (string, error) {
	switch resourceType {
	case "onlineornot_check":
		return g.generateCheckImports(modern)
	case "onlineornot_heartbeat":
		return g.generateHeartbeatImports(modern)
	case "onlineornot_status_page":
		return g.generateStatusPageImports(modern)
	case "onlineornot_status_page_component":
		return g.generateStatusPageComponentImports(modern)
	case "onlineornot_status_page_component_group":
		return g.generateStatusPageComponentGroupImports(modern)
	case "onlineornot_maintenance_window":
		return g.generateMaintenanceWindowImports(modern)
	case "onlineornot_webhook":
		return g.generateWebhookImports(modern)
	default:
		return "", fmt.Errorf("unknown resource type: %s", resourceType)
	}
}

// sanitizeTerraformResourceName ensures that a Terraform resource name matches
// the restrictions imposed by core.
func sanitizeTerraformResourceName(s string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9_]+`)
	sanitized := re.ReplaceAllString(s, "_")

	// Remove consecutive underscores
	re = regexp.MustCompile(`_+`)
	sanitized = re.ReplaceAllString(sanitized, "_")

	// Remove leading/trailing underscores
	sanitized = strings.Trim(sanitized, "_")

	// Ensure it starts with a letter
	if len(sanitized) > 0 && sanitized[0] >= '0' && sanitized[0] <= '9' {
		sanitized = "r_" + sanitized
	}

	// Default name if empty
	if sanitized == "" {
		sanitized = "terraform_managed_resource"
	}

	return strings.ToLower(sanitized)
}

// writeImportBlock writes an import block using hclwrite
func writeImportBlock(f *hclwrite.File, resourceType, resourceName, id string) {
	rootBody := f.Body()
	importBlock := rootBody.AppendNewBlock("import", nil)
	importBody := importBlock.Body()

	importBody.SetAttributeTraversal("to", hcl2Traversal(resourceType, resourceName))
	importBody.SetAttributeValue("id", cty.StringVal(id))

	rootBody.AppendNewline()
}

// hcl2Traversal creates a traversal for resource references like onlineornot_check.my_check
func hcl2Traversal(root string, attrs ...string) hcl.Traversal {
	tr := hcl.Traversal{hcl.TraverseRoot{Name: root}}
	for _, attr := range attrs {
		tr = append(tr, hcl.TraverseAttr{Name: attr})
	}
	return tr
}

// writeStringListValue converts a []string to a cty.Value list
func writeStringListValue(items []string) cty.Value {
	if len(items) == 0 {
		return cty.ListValEmpty(cty.String)
	}
	vals := make([]cty.Value, len(items))
	for i, item := range items {
		vals[i] = cty.StringVal(item)
	}
	return cty.ListVal(vals)
}

// writeMapValue converts a map[string]string to a cty.Value map
func writeMapValue(m map[string]string) cty.Value {
	if len(m) == 0 {
		return cty.MapValEmpty(cty.String)
	}
	vals := make(map[string]cty.Value)
	for k, v := range m {
		vals[k] = cty.StringVal(v)
	}
	return cty.MapVal(vals)
}
