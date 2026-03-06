package generator

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func (g *Generator) generateWebhooks() (string, error) {
	webhooks, err := g.client.ListWebhooks()
	if err != nil {
		return "", fmt.Errorf("failed to list webhooks: %w", err)
	}

	if len(webhooks) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	for _, wh := range webhooks {
		name := sanitizeTerraformResourceName(wh.Name)
		block := rootBody.AppendNewBlock("resource", []string{"onlineornot_webhook", name})
		body := block.Body()

		body.SetAttributeValue("name", cty.StringVal(wh.Name))
		body.SetAttributeValue("url", cty.StringVal(wh.URL))

		if len(wh.Events) > 0 {
			body.SetAttributeValue("events", writeStringListValue(wh.Events))
		}

		if len(wh.StatusPages) > 0 {
			body.SetAttributeValue("status_pages", writeStringListValue(wh.StatusPages))
		}

		if len(wh.CheckIDs) > 0 {
			body.SetAttributeValue("check_ids", writeStringListValue(wh.CheckIDs))
		}

		if len(wh.HeartbeatIDs) > 0 {
			body.SetAttributeValue("heartbeat_ids", writeStringListValue(wh.HeartbeatIDs))
		}

		rootBody.AppendNewline()
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateWebhookImports(modern bool) (string, error) {
	webhooks, err := g.client.ListWebhooks()
	if err != nil {
		return "", fmt.Errorf("failed to list webhooks: %w", err)
	}

	if len(webhooks) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, wh := range webhooks {
			name := sanitizeTerraformResourceName(wh.Name)
			writeImportBlock(f, "onlineornot_webhook", name, wh.ID)
		}
		return string(f.Bytes()), nil
	}

	var sb strings.Builder
	for _, wh := range webhooks {
		name := sanitizeTerraformResourceName(wh.Name)
		sb.WriteString(fmt.Sprintf("terraform import onlineornot_webhook.%s %s\n", name, wh.ID))
	}
	return sb.String(), nil
}
