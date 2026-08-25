package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"pulpflow/internal/service"
)

func TestHTTPServiceCreatesAndListsCampaigns(t *testing.T) {
	runtime, err := service.New(service.Config{DataDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer runtime.Stop()
	handler := New(runtime, nil).Handler()
	requestBody, err := json.Marshal(service.CreateCampaignRequest{Line: "L1", StartChip: 10, EndChip: 20, RecipeRevision: uuid.New()})
	if err != nil {
		t.Fatal(err)
	}
	create := httptest.NewRequest(http.MethodPost, "/api/campaigns", bytes.NewReader(requestBody))
	createResult := httptest.NewRecorder()
	handler.ServeHTTP(createResult, create)
	if createResult.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createResult.Code, createResult.Body.String())
	}
	list := httptest.NewRequest(http.MethodGet, "/api/campaigns", nil)
	listResult := httptest.NewRecorder()
	handler.ServeHTTP(listResult, list)
	if listResult.Code != http.StatusOK {
		t.Fatalf("list status = %d", listResult.Code)
	}
	var payload struct {
		Campaigns []json.RawMessage `json:"campaigns"`
	}
	if err := json.Unmarshal(listResult.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Campaigns) != 1 {
		t.Fatalf("campaign count = %d", len(payload.Campaigns))
	}
}

func TestQueryEndpointsReturnJSON(t *testing.T) {
	runtime, err := service.New(service.Config{DataDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := runtime.Store.Close(); err != nil {
			t.Error(err)
		}
	})
	handler := New(runtime, nil).Handler()
	for _, path := range []string{"/healthz", "/api/operations", "/api/equipment", "/api/interlocks", "/api/incidents"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		result := httptest.NewRecorder()
		handler.ServeHTTP(result, request)
		if result.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, result.Code)
		}
		var payload any
		if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
