package tollspot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Client represents the TollSpot API client
type Client struct {
	baseURL    string
	apiKey     string
	apiVersion string
	httpClient *http.Client
}

// ClientOption represents a client configuration option
type ClientOption func(*Client)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = client
	}
}

// WithAPIVersion sets the API version
func WithAPIVersion(version string) ClientOption {
	return func(c *Client) {
		c.apiVersion = version
	}
}

// WithBaseURL sets a custom base URL
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// NewClient creates a new TollSpot API client
func NewClient(apiKey string, options ...ClientOption) *Client {
	client := &Client{
		baseURL:    "https://api.tollspot.com", // Default base URL
		apiKey:     apiKey,
		apiVersion: "1.2.0", // Default version
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, option := range options {
		option(client)
	}

	return client
}

// doRequest performs an HTTP request and handles common error cases
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set required headers
	req.Header.Set("X-API-KEY", c.apiKey)
	req.Header.Set("X-API-VERSION", c.apiVersion)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle error responses
	if resp.StatusCode >= 400 {
		var apiError Error
		if err := json.Unmarshal(respBody, &apiError); err != nil {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return fmt.Errorf("API error %d: %s - %s", resp.StatusCode, apiError.Error, apiError.Message)
	}

	// Parse successful response
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// GetTollCharges retrieves a paginated list of toll charges
func (c *Client) GetTollCharges(ctx context.Context, filters TollChargeFilters) (*PaginatedTollChargeResponse, error) {
	// Build query parameters
	params := url.Values{}
	if filters.Page > 0 {
		params.Set("page", strconv.Itoa(filters.Page))
	}
	if filters.Limit > 0 {
		params.Set("limit", strconv.Itoa(filters.Limit))
	}
	if filters.FromDate != nil {
		params.Set("from_date", *filters.FromDate)
	}
	if filters.ToDate != nil {
		params.Set("to_date", *filters.ToDate)
	}
	if filters.HostID != nil {
		params.Set("host_id", *filters.HostID)
	}
	if filters.LicensePlate != nil {
		params.Set("license_plate", *filters.LicensePlate)
	}
	if filters.LicensePlateState != nil {
		params.Set("license_plate_state", *filters.LicensePlateState)
	}
	if filters.LicensePlateCountry != nil {
		params.Set("license_plate_country", *filters.LicensePlateCountry)
	}
	if filters.TransponderNumber != nil {
		params.Set("transponder_number", *filters.TransponderNumber)
	}

	path := "/api/partner/toll-charge"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result PaginatedTollChargeResponse
	err := c.doRequest(ctx, "GET", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// MonitorCharges schedules toll charge monitoring for a trip
func (c *Client) MonitorCharges(ctx context.Context, req MonitorRequest) (*MonitorResponse, error) {
	var result MonitorResponse
	err := c.doRequest(ctx, "POST", "/api/partner/monitor-charges", req, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// RegisterVehicle registers a new vehicle with toll agencies
func (c *Client) RegisterVehicle(ctx context.Context, req AddVehicleRequest) (*Vehicle, error) {
	var result Vehicle
	err := c.doRequest(ctx, "POST", "/api/partner/vehicle/pre-register", req, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// DeregisterVehicle schedules a vehicle to be unregistered from toll agencies
func (c *Client) DeregisterVehicle(ctx context.Context, vehicleID int, scheduleTime *time.Time) (*DeregisterVehicleResponse, error) {
	path := fmt.Sprintf("/api/partner/vehicle/deregister/%d", vehicleID)

	if scheduleTime != nil {
		params := url.Values{}
		params.Set("schedule", scheduleTime.Format(time.RFC3339))
		path += "?" + params.Encode()
	}

	var result DeregisterVehicleResponse
	err := c.doRequest(ctx, "POST", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetVehicles retrieves a paginated list of registered vehicles
func (c *Client) GetVehicles(ctx context.Context, page, limit int) (*PaginatedVehicleResponse, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	path := "/api/partner/vehicle"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result PaginatedVehicleResponse
	err := c.doRequest(ctx, "GET", path, nil, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// Helper methods for common operations

// GetAllTollCharges retrieves all toll charges by automatically paginating through results
func (c *Client) GetAllTollCharges(ctx context.Context, filters TollChargeFilters) ([]TollCharge, error) {
	var allCharges []TollCharge
	page := 0

	if filters.Limit == 0 {
		filters.Limit = 100 // Use max limit for efficiency
	}

	for {
		filters.Page = page
		resp, err := c.GetTollCharges(ctx, filters)
		if err != nil {
			return nil, err
		}

		allCharges = append(allCharges, resp.Data...)

		// Check if we've retrieved all records
		if len(resp.Data) < filters.Limit {
			break
		}

		page++
	}

	return allCharges, nil
}

// GetAllVehicles retrieves all vehicles by automatically paginating through results
func (c *Client) GetAllVehicles(ctx context.Context) ([]Vehicle, error) {
	var allVehicles []Vehicle
	page := 0
	limit := 100 // Use max limit for efficiency

	for {
		resp, err := c.GetVehicles(ctx, page, limit)
		if err != nil {
			return nil, err
		}

		allVehicles = append(allVehicles, resp.Data...)

		// Check if we've retrieved all records
		if len(resp.Data) < limit {
			break
		}

		page++
	}

	return allVehicles, nil
}

// Example usage and helper functions

// BuildDateFilter creates a date string in the required MM/DD/YYYY format
func BuildDateFilter(t time.Time) string {
	return t.Format("01/02/2006")
}

// ParseDateFilter parses a date string in MM/DD/YYYY format
func ParseDateFilter(dateStr string) (time.Time, error) {
	return time.Parse("01/02/2006", dateStr)
}
