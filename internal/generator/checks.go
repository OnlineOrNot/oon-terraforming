package generator

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func (g *Generator) generateChecks() (string, error) {
	checks, err := g.client.ListChecks()
	if err != nil {
		return "", fmt.Errorf("failed to list checks: %w", err)
	}

	if len(checks) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	for _, check := range checks {
		name := sanitizeTerraformResourceName(check.Name)
		block := rootBody.AppendNewBlock("resource", []string{"onlineornot_check", name})
		body := block.Body()

		body.SetAttributeValue("name", cty.StringVal(check.Name))
		body.SetAttributeValue("url", cty.StringVal(check.URL))

		if check.Method != "" && check.Method != "GET" {
			body.SetAttributeValue("method", cty.StringVal(check.Method))
		}

		if check.TestInterval > 0 {
			body.SetAttributeValue("test_interval", cty.NumberIntVal(int64(check.TestInterval)))
		}

		if len(check.TestRegions) > 0 {
			body.SetAttributeValue("test_regions", writeStringListValue(check.TestRegions))
		}

		if check.FollowRedirects != nil {
			body.SetAttributeValue("follow_redirects", cty.BoolVal(*check.FollowRedirects))
		}

		if check.VerifySSL != nil {
			body.SetAttributeValue("verify_ssl", cty.BoolVal(*check.VerifySSL))
		}

		if check.Timeout > 0 {
			body.SetAttributeValue("timeout", cty.NumberIntVal(int64(check.Timeout)))
		}

		if check.Body != "" {
			body.SetAttributeValue("body", cty.StringVal(check.Body))
		}

		if len(check.Headers) > 0 {
			body.SetAttributeValue("headers", writeMapValue(check.Headers))
		}

		if check.ConfirmationPeriodSeconds > 0 {
			body.SetAttributeValue("confirmation_period_seconds", cty.NumberIntVal(int64(check.ConfirmationPeriodSeconds)))
		}

		if check.RecoveryPeriodSeconds > 0 {
			body.SetAttributeValue("recovery_period_seconds", cty.NumberIntVal(int64(check.RecoveryPeriodSeconds)))
		}

		if check.ReminderAlertIntervalMinutes > 0 {
			body.SetAttributeValue("reminder_alert_interval_minutes", cty.NumberIntVal(int64(check.ReminderAlertIntervalMinutes)))
		}

		if check.AlertPriority != "" && check.AlertPriority != "LOW" {
			body.SetAttributeValue("alert_priority", cty.StringVal(check.AlertPriority))
		}

		// Assertions as nested blocks
		for _, assertion := range check.Assertions {
			assertionBlock := body.AppendNewBlock("assertions", nil)
			assertionBody := assertionBlock.Body()

			assertionBody.SetAttributeValue("type", cty.StringVal(assertion.Type))
			assertionBody.SetAttributeValue("comparison", cty.StringVal(assertion.Comparison))

			if assertion.Property != "" {
				assertionBody.SetAttributeValue("property", cty.StringVal(assertion.Property))
			}
			if assertion.Expected != "" {
				assertionBody.SetAttributeValue("expected", cty.StringVal(assertion.Expected))
			}
		}

		rootBody.AppendNewline()
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateCheckImports(modern bool) (string, error) {
	checks, err := g.client.ListChecks()
	if err != nil {
		return "", fmt.Errorf("failed to list checks: %w", err)
	}

	if len(checks) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, check := range checks {
			name := sanitizeTerraformResourceName(check.Name)
			writeImportBlock(f, "onlineornot_check", name, check.ID)
		}
		return string(f.Bytes()), nil
	}

	// Legacy import commands
	var sb strings.Builder
	for _, check := range checks {
		name := sanitizeTerraformResourceName(check.Name)
		sb.WriteString(fmt.Sprintf("terraform import onlineornot_check.%s %s\n", name, check.ID))
	}
	return sb.String(), nil
}
