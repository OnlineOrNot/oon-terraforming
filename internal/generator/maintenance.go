package generator

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func (g *Generator) generateMaintenanceWindows() (string, error) {
	windows, err := g.client.ListMaintenanceWindows()
	if err != nil {
		return "", fmt.Errorf("failed to list maintenance windows: %w", err)
	}

	if len(windows) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	for _, mw := range windows {
		name := sanitizeTerraformResourceName(mw.Name)
		block := rootBody.AppendNewBlock("resource", []string{"onlineornot_maintenance_window", name})
		body := block.Body()

		body.SetAttributeValue("name", cty.StringVal(mw.Name))
		body.SetAttributeValue("start_time", cty.StringVal(mw.StartTime))
		body.SetAttributeValue("end_time", cty.StringVal(mw.EndTime))

		if mw.Timezone != "" {
			body.SetAttributeValue("timezone", cty.StringVal(mw.Timezone))
		}

		if mw.RecurrenceType != "" && mw.RecurrenceType != "NONE" {
			body.SetAttributeValue("recurrence_type", cty.StringVal(mw.RecurrenceType))
		}

		if len(mw.CheckIDs) > 0 {
			body.SetAttributeValue("check_ids", writeStringListValue(mw.CheckIDs))
		}

		if len(mw.HeartbeatIDs) > 0 {
			body.SetAttributeValue("heartbeat_ids", writeStringListValue(mw.HeartbeatIDs))
		}

		rootBody.AppendNewline()
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateMaintenanceWindowImports(modern bool) (string, error) {
	windows, err := g.client.ListMaintenanceWindows()
	if err != nil {
		return "", fmt.Errorf("failed to list maintenance windows: %w", err)
	}

	if len(windows) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, mw := range windows {
			name := sanitizeTerraformResourceName(mw.Name)
			writeImportBlock(f, "onlineornot_maintenance_window", name, mw.ID)
		}
		return string(f.Bytes()), nil
	}

	var sb strings.Builder
	for _, mw := range windows {
		name := sanitizeTerraformResourceName(mw.Name)
		sb.WriteString(fmt.Sprintf("terraform import onlineornot_maintenance_window.%s %s\n", name, mw.ID))
	}
	return sb.String(), nil
}
