package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ProbeResult struct {
	Path       string        `json:"path"`
	StatusCode int           `json:"status_code"`
	Duration   time.Duration `json:"duration"`
	ValidJSON  bool          `json:"valid_json"`
}

func Probe(ctx context.Context, client *http.Client, baseURL string, paths []string) ([]ProbeResult, error) {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	results := make([]ProbeResult, 0, len(paths))
	for _, path := range paths {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+path, nil)
		if err != nil {
			return nil, err
		}
		started := time.Now()
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf("probe %s: %w", path, err)
		}
		var payload any
		decodeErr := json.NewDecoder(response.Body).Decode(&payload)
		response.Body.Close()
		result := ProbeResult{Path: path, StatusCode: response.StatusCode, Duration: time.Since(started), ValidJSON: decodeErr == nil}
		results = append(results, result)
		if response.StatusCode != http.StatusOK || decodeErr != nil {
			return results, fmt.Errorf("probe %s failed", path)
		}
	}
	return results, nil
}
