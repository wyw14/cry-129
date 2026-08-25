package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"pulpflow/internal/model"
	"pulpflow/internal/service"
)

func (s *Server) listCampaigns(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"campaigns": s.runtime.Campaigns.List()})
}

func (s *Server) createCampaign(writer http.ResponseWriter, request *http.Request) {
	var input service.CreateCampaignRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	campaignValue, operation, err := s.runtime.CreateCampaign(input)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"campaign": campaignValue, "operation": operation})
}

func (s *Server) getCampaign(writer http.ResponseWriter, request *http.Request) {
	id, err := campaignID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	campaignValue, ok := s.runtime.Campaigns.Get(id)
	if !ok {
		writeError(writer, http.StatusNotFound, fmt.Errorf("campaign does not exist"))
		return
	}
	writeJSON(writer, http.StatusOK, campaignValue)
}

func (s *Server) advanceCampaign(writer http.ResponseWriter, request *http.Request) {
	id, err := campaignID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Stage model.Stage `json:"stage"`
	}
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	campaignValue, operation, err := s.runtime.AdvanceCampaign(id, input.Stage)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"campaign": campaignValue, "operation": operation})
}

func (s *Server) abortCampaign(writer http.ResponseWriter, request *http.Request) {
	id, err := campaignID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	campaignValue, err := s.runtime.AbortCampaign(id, input.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, campaignValue)
}

func campaignID(request *http.Request) (uuid.UUID, error) {
	value := chi.URLParam(request, "campaignID")
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("campaign id is invalid")
	}
	return id, nil
}
