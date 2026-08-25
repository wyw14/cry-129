package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"pulpflow/internal/service"
)

type Server struct {
	runtime *service.Runtime
	router  chi.Router
	now     func() time.Time
}

func New(runtime *service.Runtime, now func() time.Time) *Server {
	if now == nil {
		now = time.Now
	}
	server := &Server{runtime: runtime, router: chi.NewRouter(), now: now}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.router.Use(s.requestID)
	s.router.Use(s.recoverPanic)
	s.router.Get("/healthz", s.health)
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/campaigns", s.listCampaigns)
		router.Post("/campaigns", s.createCampaign)
		router.Get("/campaigns/{campaignID}", s.getCampaign)
		router.Post("/campaigns/{campaignID}/advance", s.advanceCampaign)
		router.Post("/campaigns/{campaignID}/abort", s.abortCampaign)
		router.Post("/campaigns/{campaignID}/process", s.processCampaign)
		router.Get("/operations", s.operations)
		router.Get("/equipment", s.equipment)
		router.Get("/interlocks", s.interlocks)
		router.Get("/incidents", s.incidents)
		router.Post("/incidents/{incidentID}/resolve", s.resolveIncident)
	})
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-PulpFlow-Request-ID", request.Header.Get("X-PulpFlow-Request-ID"))
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{
		"status":         "ok",
		"time":           s.now().UTC(),
		"events":         s.runtime.Store.LastSequence(),
		"event_count":    func() int { count, _ := s.runtime.Store.EventCount(); return count }(),
		"data_directory": s.runtime.Store.Directory(),
	})
}

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("request body must contain one JSON value")
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]string{"error": err.Error()})
}
