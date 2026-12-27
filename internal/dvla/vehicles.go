package dvla

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

var vrnRegex = regexp.MustCompile(`[^a-zA-Z0-9]`)

func (c *Client) GetVehicle(
	ctx context.Context,
	registrationNumber string,
) (*Vehicle, error) {
	registrationNumber = strings.ToUpper(
		vrnRegex.ReplaceAllString(registrationNumber, ""),
	)

	if registrationNumber == "" {
		return nil, fmt.Errorf("dvla: registration number is required")
	}

	payload := VehicleRequest{
		RegistrationNumber: registrationNumber,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("dvla: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/v1/vehicles",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("dvla: create request: %w", err)
	}

	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dvla: execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, decodeAPIError(resp)
	}

	var vehicle Vehicle

	if err := json.NewDecoder(resp.Body).Decode(&vehicle); err != nil {
		return nil, fmt.Errorf("dvla: decode response: %w", err)
	}

	return &vehicle, nil
}

func decodeAPIError(resp *http.Response) error {
	apiErr := &APIError{
		Code:   fmt.Sprint(resp.StatusCode),
		Status: resp.Status,
		Title:  http.StatusText(resp.StatusCode),
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err == nil {
		var decoded APIError

		if json.Unmarshal(data, &decoded) == nil {
			if decoded.Code != "" {
				apiErr.Code = decoded.Code
			}
			if decoded.Title != "" {
				apiErr.Title = decoded.Title
			}
			apiErr.Detail = decoded.Detail
		}
	}

	return apiErr
}
