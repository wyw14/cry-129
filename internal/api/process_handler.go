package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"pulpflow/internal/service"
)

func (s *Server) processCampaign(writer http.ResponseWriter, request *http.Request) {
	id, err := campaignID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input service.ProcessRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	result, err := s.runtime.ProcessCampaign(request.Context(), id, input)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) resolveIncident(writer http.ResponseWriter, request *http.Request) {
	id, err := uuid.Parse(chi.URLParam(request, "incidentID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, fmt.Errorf("incident id is invalid"))
		return
	}
	var incidentFound bool
	for _, incident := range s.runtime.Book.Incidents() {
		if incident.ID != id {
			continue
		}
		resolved := incident.Resolve(s.now())
		incidentFound = s.runtime.Book.ResolveIncident(id, resolved)
		if incidentFound {
			writeJSON(writer, http.StatusOK, resolved)
			return
		}
	}
	writeError(writer, http.StatusNotFound, fmt.Errorf("incident does not exist"))
}
