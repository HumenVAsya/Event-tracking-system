package handlers

import (
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils/helpers"
	"net/http"
	"strings"
)

type StatsHandler struct {
	statsService services.StatsService
}

func NewStatsHandler(statsService services.StatsService) *StatsHandler {
	return &StatsHandler{
		statsService: statsService,
	}
}

func (h *StatsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cleanedPath := strings.TrimSuffix(r.URL.Path, "/")

	if cleanedPath == "/stats" && r.Method == http.MethodGet {
		h.GetStats(w, r)
	} else {
		errorModel.WriteError(w, r, http.StatusMethodNotAllowed, constants.MethodNotAllowedError, "Only GET /stats is supported")
	}
}

func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "project_id is required")
		return
	}

	timeParams, err := helpers.ParseTimeQueryParams(r)
	if err != nil {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, err.Error())
		return
	}
	eventName := r.URL.Query().Get("event_name")

	statsReq := &dto.GetStatsRequest{
		ProjectID: projectID,
		From: timeParams.From,
		To:   timeParams.To,
		EventName: eventName,
	}

	ctx := r.Context()
	response, err := h.statsService.GetStats(ctx, statsReq)
	if err != nil {
		switch {
		case errors.Is(err, errorModel.ErrProjectNotFound):
			errorModel.WriteError(w, r, http.StatusNotFound, constants.NotFoundError, "Project not found")
		case errors.Is(err, errorModel.ErrInvalidProjectID):
			errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "Invalid project_id format")
		case errors.Is(err, errorModel.ErrTimestampInFuture):
			errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "Range in request cannot include future timestamps")
		default:
			errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to fetch stats")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
