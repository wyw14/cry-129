package api

import (
	"net/http"
)

func (s *Server) operations(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"operations": s.runtime.Book.Operations()})
}

func (s *Server) equipment(writer http.ResponseWriter, request *http.Request) {
	digesters := map[string]any{}
	for _, name := range []string{"DG-01", "DG-02"} {
		state, ok := s.runtime.Digesters.State(name)
		if ok {
			digesters[name] = state
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"digesters":  digesters,
		"blow_tanks": s.runtime.Blow.Tanks(),
	})
}

func (s *Server) interlocks(writer http.ResponseWriter, request *http.Request) {
	proofs := map[string]any{}
	for _, device := range s.runtime.Interlocks.Devices() {
		proof, ok := s.runtime.Interlocks.Proof(device)
		if ok {
			proofs[device] = proof
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"proofs": proofs,
		"alarms": s.runtime.Interlocks.Alarms(),
	})
}

func (s *Server) incidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"incidents": s.runtime.Book.Incidents()})
}
