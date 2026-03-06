package client

import (
	"encoding/json"
	"fmt"
)

// Check represents an uptime check
type Check struct {
	ID                           string            `json:"id,omitempty"`
	Name                         string            `json:"name"`
	URL                          string            `json:"url"`
	CheckType                    string            `json:"check_type,omitempty"`
	Status                       string            `json:"status,omitempty"`
	TestInterval                 int               `json:"test_interval,omitempty"`
	TextToSearchFor              string            `json:"text_to_search_for,omitempty"`
	ReminderAlertIntervalMinutes int               `json:"reminder_alert_interval_minutes,omitempty"`
	ConfirmationPeriodSeconds    int               `json:"confirmation_period_seconds,omitempty"`
	RecoveryPeriodSeconds        int               `json:"recovery_period_seconds,omitempty"`
	Timeout                      int               `json:"timeout,omitempty"`
	Method                       string            `json:"method,omitempty"`
	Body                         string            `json:"body,omitempty"`
	Headers                      map[string]string `json:"headers,omitempty"`
	FollowRedirects              *bool             `json:"follow_redirects,omitempty"`
	VerifySSL                    *bool             `json:"verify_ssl,omitempty"`
	AuthUsername                 string            `json:"auth_username,omitempty"`
	AuthPassword                 string            `json:"auth_password,omitempty"`
	AlertPriority                string            `json:"alert_priority,omitempty"`
	TestRegions                  []string          `json:"test_regions,omitempty"`
	Assertions                   []Assertion       `json:"assertions,omitempty"`
}

// Assertion represents a check assertion
type Assertion struct {
	Type       string `json:"type"`
	Property   string `json:"property,omitempty"`
	Comparison string `json:"comparison"`
	Expected   string `json:"expected,omitempty"`
}

// Heartbeat represents a heartbeat check
type Heartbeat struct {
	ID                           string `json:"id,omitempty"`
	Name                         string `json:"name"`
	Period                       int    `json:"period,omitempty"`
	Grace                        int    `json:"grace,omitempty"`
	ReminderAlertIntervalMinutes int    `json:"reminder_alert_interval_minutes,omitempty"`
	AlertPriority                string `json:"alert_priority,omitempty"`
	Status                       string `json:"status,omitempty"`
	CronExpression               string `json:"cron_expression,omitempty"`
	CronTimezone                 string `json:"cron_timezone,omitempty"`
}

// StatusPage represents a status page
type StatusPage struct {
	ID                  string `json:"id,omitempty"`
	Name                string `json:"name"`
	Subdomain           string `json:"subdomain"`
	CustomDomain        string `json:"custom_domain,omitempty"`
	Description         string `json:"description,omitempty"`
	HideFromSearchIndex *bool  `json:"hide_from_search_index,omitempty"`
	PasswordProtected   *bool  `json:"password_protected,omitempty"`
	Password            string `json:"password,omitempty"`
	LogoLight           string `json:"logo_light,omitempty"`
	LogoDark            string `json:"logo_dark,omitempty"`
	Favicon             string `json:"favicon,omitempty"`
	IPAllowlist         string `json:"ip_allowlist,omitempty"`
}

// StatusPageComponent represents a status page component
type StatusPageComponent struct {
	ID           string `json:"id,omitempty"`
	StatusPageID string `json:"status_page_id,omitempty"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	CheckID      string `json:"check_id,omitempty"`
	HeartbeatID  string `json:"heartbeat_id,omitempty"`
	GroupID      string `json:"group_id,omitempty"`
	Order        int    `json:"order,omitempty"`
}

// StatusPageComponentGroup represents a status page component group
type StatusPageComponentGroup struct {
	ID           string `json:"id,omitempty"`
	StatusPageID string `json:"status_page_id,omitempty"`
	Name         string `json:"name"`
	Order        int    `json:"order,omitempty"`
}

// MaintenanceWindow represents a maintenance window
type MaintenanceWindow struct {
	ID             string   `json:"id,omitempty"`
	Name           string   `json:"name"`
	StartTime      string   `json:"start_time"`
	EndTime        string   `json:"end_time"`
	Timezone       string   `json:"timezone,omitempty"`
	RecurrenceType string   `json:"recurrence_type,omitempty"`
	CheckIDs       []string `json:"check_ids,omitempty"`
	HeartbeatIDs   []string `json:"heartbeat_ids,omitempty"`
}

// Webhook represents a webhook
type Webhook struct {
	ID           string   `json:"id,omitempty"`
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Events       []string `json:"events,omitempty"`
	StatusPages  []string `json:"status_pages,omitempty"`
	CheckIDs     []string `json:"check_ids,omitempty"`
	HeartbeatIDs []string `json:"heartbeat_ids,omitempty"`
}

// ListChecks retrieves all checks
func (c *Client) ListChecks() ([]Check, error) {
	respBody, err := c.Get("/v1/checks")
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[Check]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListHeartbeats retrieves all heartbeats
func (c *Client) ListHeartbeats() ([]Heartbeat, error) {
	respBody, err := c.Get("/v1/heartbeats")
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[Heartbeat]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListStatusPages retrieves all status pages
func (c *Client) ListStatusPages() ([]StatusPage, error) {
	respBody, err := c.Get("/v1/status_pages")
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[StatusPage]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListStatusPageComponents retrieves all components for a status page
func (c *Client) ListStatusPageComponents(statusPageID string) ([]StatusPageComponent, error) {
	respBody, err := c.Get(fmt.Sprintf("/v1/status_pages/%s/components", statusPageID))
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[StatusPageComponent]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListStatusPageComponentGroups retrieves all component groups for a status page
func (c *Client) ListStatusPageComponentGroups(statusPageID string) ([]StatusPageComponentGroup, error) {
	respBody, err := c.Get(fmt.Sprintf("/v1/status_pages/%s/groups", statusPageID))
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[StatusPageComponentGroup]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListMaintenanceWindows retrieves all maintenance windows
func (c *Client) ListMaintenanceWindows() ([]MaintenanceWindow, error) {
	respBody, err := c.Get("/v1/maintenance-windows")
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[MaintenanceWindow]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}

// ListWebhooks retrieves all webhooks
func (c *Client) ListWebhooks() ([]Webhook, error) {
	respBody, err := c.Get("/v1/webhooks")
	if err != nil {
		return nil, err
	}

	var apiResp APIListResponse[Webhook]
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return apiResp.Result, nil
}
