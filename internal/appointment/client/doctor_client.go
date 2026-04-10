package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type DoctorClient interface {
	Exists(ctx context.Context, doctorID string) (bool, error)
}

type RESTDoctorClient struct {
	baseURL string
	client  *http.Client
}

func NewRESTDoctorClient(baseURL string, timeout time.Duration) *RESTDoctorClient {
	return &RESTDoctorClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *RESTDoctorClient) Exists(ctx context.Context, doctorID string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/doctors/%s", c.baseURL, doctorID), nil)
	if err != nil {
		return false, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}

	var payload map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	return false, fmt.Errorf("doctor service returned status %d", resp.StatusCode)
}
