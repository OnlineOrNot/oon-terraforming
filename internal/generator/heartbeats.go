package generator

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func (g *Generator) generateHeartbeats() (string, error) {
	heartbeats, err := g.client.ListHeartbeats()
	if err != nil {
		return "", fmt.Errorf("failed to list heartbeats: %w", err)
	}

	if len(heartbeats) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	for _, hb := range heartbeats {
		name := sanitizeTerraformResourceName(hb.Name)
		block := rootBody.AppendNewBlock("resource", []string{"onlineornot_heartbeat", name})
		body := block.Body()

		body.SetAttributeValue("name", cty.StringVal(hb.Name))

		if hb.Period > 0 {
			body.SetAttributeValue("period", cty.NumberIntVal(int64(hb.Period)))
		}

		if hb.Grace > 0 {
			body.SetAttributeValue("grace", cty.NumberIntVal(int64(hb.Grace)))
		}

		if hb.CronExpression != "" {
			body.SetAttributeValue("cron_expression", cty.StringVal(hb.CronExpression))
		}

		if hb.CronTimezone != "" {
			body.SetAttributeValue("cron_timezone", cty.StringVal(hb.CronTimezone))
		}

		if hb.ReminderAlertIntervalMinutes > 0 {
			body.SetAttributeValue("reminder_alert_interval_minutes", cty.NumberIntVal(int64(hb.ReminderAlertIntervalMinutes)))
		}

		if hb.AlertPriority != "" && hb.AlertPriority != "LOW" {
			body.SetAttributeValue("alert_priority", cty.StringVal(hb.AlertPriority))
		}

		rootBody.AppendNewline()
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateHeartbeatImports(modern bool) (string, error) {
	heartbeats, err := g.client.ListHeartbeats()
	if err != nil {
		return "", fmt.Errorf("failed to list heartbeats: %w", err)
	}

	if len(heartbeats) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, hb := range heartbeats {
			name := sanitizeTerraformResourceName(hb.Name)
			writeImportBlock(f, "onlineornot_heartbeat", name, hb.ID)
		}
		return string(f.Bytes()), nil
	}

	// Legacy import commands
	var sb strings.Builder
	for _, hb := range heartbeats {
		name := sanitizeTerraformResourceName(hb.Name)
		sb.WriteString(fmt.Sprintf("terraform import onlineornot_heartbeat.%s %s\n", name, hb.ID))
	}
	return sb.String(), nil
}
