package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// DeviceControlService handles calls to the external device control microservice.
type DeviceControlService struct {
	BaseURL    string
	HTTPClient *http.Client
}

// DeviceStateResponse is the response returned by the device control service.
type DeviceStateResponse struct {
	DeviceID    string `json:"deviceId"`
	Status      string `json:"status"`
	LastCommand string `json:"lastCommand"`
	UpdatedAt   string `json:"updatedAt"`
}

// NewDeviceControlService creates a new DeviceControlService.
func NewDeviceControlService(baseURL string) *DeviceControlService {
	return &DeviceControlService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetDeviceState fetches current state for a device.
func (s *DeviceControlService) GetDeviceState(deviceID string) (*DeviceStateResponse, error) {
	url := fmt.Sprintf("%s/devices/%s/state", s.BaseURL, deviceID)

	resp, err := s.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching device state: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var stateResp DeviceStateResponse
	if err := json.NewDecoder(resp.Body).Decode(&stateResp); err != nil {
		return nil, fmt.Errorf("error decoding device state response: %w", err)
	}

	return &stateResp, nil
}
