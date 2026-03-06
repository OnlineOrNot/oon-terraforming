package generator

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

func (g *Generator) generateStatusPages() (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()

	for _, page := range pages {
		name := sanitizeTerraformResourceName(page.Name)
		block := rootBody.AppendNewBlock("resource", []string{"onlineornot_status_page", name})
		body := block.Body()

		body.SetAttributeValue("name", cty.StringVal(page.Name))
		body.SetAttributeValue("subdomain", cty.StringVal(page.Subdomain))

		if page.CustomDomain != "" {
			body.SetAttributeValue("custom_domain", cty.StringVal(page.CustomDomain))
		}

		if page.Description != "" {
			body.SetAttributeValue("description", cty.StringVal(page.Description))
		}

		if page.HideFromSearchIndex != nil && *page.HideFromSearchIndex {
			body.SetAttributeValue("hide_from_search_index", cty.BoolVal(true))
		}

		if page.PasswordProtected != nil && *page.PasswordProtected {
			body.SetAttributeValue("password_protected", cty.BoolVal(true))
			// Note: password is sensitive and won't be exported
		}

		if page.LogoLight != "" {
			body.SetAttributeValue("logo_light", cty.StringVal(page.LogoLight))
		}

		if page.LogoDark != "" {
			body.SetAttributeValue("logo_dark", cty.StringVal(page.LogoDark))
		}

		if page.Favicon != "" {
			body.SetAttributeValue("favicon", cty.StringVal(page.Favicon))
		}

		if page.IPAllowlist != "" {
			body.SetAttributeValue("ip_allowlist", cty.StringVal(page.IPAllowlist))
		}

		rootBody.AppendNewline()
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateStatusPageImports(modern bool) (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, page := range pages {
			name := sanitizeTerraformResourceName(page.Name)
			writeImportBlock(f, "onlineornot_status_page", name, page.ID)
		}
		return string(f.Bytes()), nil
	}

	var sb strings.Builder
	for _, page := range pages {
		name := sanitizeTerraformResourceName(page.Name)
		sb.WriteString(fmt.Sprintf("terraform import onlineornot_status_page.%s %s\n", name, page.ID))
	}
	return sb.String(), nil
}

func (g *Generator) generateStatusPageComponents() (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()
	hasComponents := false

	for _, page := range pages {
		components, err := g.client.ListStatusPageComponents(page.ID)
		if err != nil {
			return "", fmt.Errorf("failed to list components for status page %s: %w", page.ID, err)
		}

		if len(components) == 0 {
			continue
		}

		hasComponents = true
		pageName := sanitizeTerraformResourceName(page.Name)

		for _, comp := range components {
			compName := sanitizeTerraformResourceName(comp.Name)
			resourceName := fmt.Sprintf("%s_%s", pageName, compName)

			block := rootBody.AppendNewBlock("resource", []string{"onlineornot_status_page_component", resourceName})
			body := block.Body()

			// Reference the status page
			body.SetAttributeTraversal("status_page_id", hcl2Traversal("onlineornot_status_page", pageName+".id"))
			body.SetAttributeValue("name", cty.StringVal(comp.Name))

			if comp.Description != "" {
				body.SetAttributeValue("description", cty.StringVal(comp.Description))
			}

			if comp.CheckID != "" {
				body.SetAttributeValue("check_id", cty.StringVal(comp.CheckID))
			}

			if comp.HeartbeatID != "" {
				body.SetAttributeValue("heartbeat_id", cty.StringVal(comp.HeartbeatID))
			}

			if comp.GroupID != "" {
				body.SetAttributeValue("group_id", cty.StringVal(comp.GroupID))
			}

			if comp.Order > 0 {
				body.SetAttributeValue("order", cty.NumberIntVal(int64(comp.Order)))
			}

			rootBody.AppendNewline()
		}
	}

	if !hasComponents {
		return "", nil
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateStatusPageComponentImports(modern bool) (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, page := range pages {
			components, err := g.client.ListStatusPageComponents(page.ID)
			if err != nil {
				return "", fmt.Errorf("failed to list components for status page %s: %w", page.ID, err)
			}

			pageName := sanitizeTerraformResourceName(page.Name)

			for _, comp := range components {
				compName := sanitizeTerraformResourceName(comp.Name)
				resourceName := fmt.Sprintf("%s_%s", pageName, compName)
				importID := fmt.Sprintf("%s/%s", page.ID, comp.ID)
				writeImportBlock(f, "onlineornot_status_page_component", resourceName, importID)
			}
		}
		return string(f.Bytes()), nil
	}

	var sb strings.Builder
	for _, page := range pages {
		components, err := g.client.ListStatusPageComponents(page.ID)
		if err != nil {
			return "", fmt.Errorf("failed to list components for status page %s: %w", page.ID, err)
		}

		pageName := sanitizeTerraformResourceName(page.Name)

		for _, comp := range components {
			compName := sanitizeTerraformResourceName(comp.Name)
			resourceName := fmt.Sprintf("%s_%s", pageName, compName)
			importID := fmt.Sprintf("%s/%s", page.ID, comp.ID)
			sb.WriteString(fmt.Sprintf("terraform import onlineornot_status_page_component.%s %s\n", resourceName, importID))
		}
	}
	return sb.String(), nil
}

func (g *Generator) generateStatusPageComponentGroups() (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()
	hasGroups := false

	for _, page := range pages {
		groups, err := g.client.ListStatusPageComponentGroups(page.ID)
		if err != nil {
			return "", fmt.Errorf("failed to list component groups for status page %s: %w", page.ID, err)
		}

		if len(groups) == 0 {
			continue
		}

		hasGroups = true
		pageName := sanitizeTerraformResourceName(page.Name)

		for _, group := range groups {
			groupName := sanitizeTerraformResourceName(group.Name)
			resourceName := fmt.Sprintf("%s_%s", pageName, groupName)

			block := rootBody.AppendNewBlock("resource", []string{"onlineornot_status_page_component_group", resourceName})
			body := block.Body()

			body.SetAttributeTraversal("status_page_id", hcl2Traversal("onlineornot_status_page", pageName+".id"))
			body.SetAttributeValue("name", cty.StringVal(group.Name))

			if group.Order > 0 {
				body.SetAttributeValue("order", cty.NumberIntVal(int64(group.Order)))
			}

			rootBody.AppendNewline()
		}
	}

	if !hasGroups {
		return "", nil
	}

	return string(f.Bytes()), nil
}

func (g *Generator) generateStatusPageComponentGroupImports(modern bool) (string, error) {
	pages, err := g.client.ListStatusPages()
	if err != nil {
		return "", fmt.Errorf("failed to list status pages: %w", err)
	}

	if len(pages) == 0 {
		return "", nil
	}

	if modern {
		f := hclwrite.NewEmptyFile()
		for _, page := range pages {
			groups, err := g.client.ListStatusPageComponentGroups(page.ID)
			if err != nil {
				return "", fmt.Errorf("failed to list component groups for status page %s: %w", page.ID, err)
			}

			pageName := sanitizeTerraformResourceName(page.Name)

			for _, group := range groups {
				groupName := sanitizeTerraformResourceName(group.Name)
				resourceName := fmt.Sprintf("%s_%s", pageName, groupName)
				importID := fmt.Sprintf("%s/%s", page.ID, group.ID)
				writeImportBlock(f, "onlineornot_status_page_component_group", resourceName, importID)
			}
		}
		return string(f.Bytes()), nil
	}

	var sb strings.Builder
	for _, page := range pages {
		groups, err := g.client.ListStatusPageComponentGroups(page.ID)
		if err != nil {
			return "", fmt.Errorf("failed to list component groups for status page %s: %w", page.ID, err)
		}

		pageName := sanitizeTerraformResourceName(page.Name)

		for _, group := range groups {
			groupName := sanitizeTerraformResourceName(group.Name)
			resourceName := fmt.Sprintf("%s_%s", pageName, groupName)
			importID := fmt.Sprintf("%s/%s", page.ID, group.ID)
			sb.WriteString(fmt.Sprintf("terraform import onlineornot_status_page_component_group.%s %s\n", resourceName, importID))
		}
	}
	return sb.String(), nil
}
