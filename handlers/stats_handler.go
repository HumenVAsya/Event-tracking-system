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
	"strconv"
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
	groupBy := r.URL.Query().Get("group_by")

	if groupBy != "" && groupBy != "event_type" && groupBy != "date" {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "group_by must be either 'event_type' or 'date'")
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err != nil || parsed < 0 {
			errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "invalid limit parameter")
			return
		} else {
			limit = parsed
		}
	}

	offset := 0
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err != nil || parsed < 0 {
			errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "invalid offset parameter")
			return
		} else {
			offset = parsed
		}
	}

	statsReq := &dto.GetStatsRequest{
		ProjectID: projectID,
		StartTime: timeParams.StartTime,
		EndTime:   timeParams.EndTime,
		EventName: eventName,
		GroupBy:   groupBy,
		Limit:     limit,
		Offset:    offset,
	}

	ctx := r.Context()
	response, err := h.statsService.GetStats(ctx, statsReq)
	if err != nil {
		switch {
		case errors.Is(err, errorModel.ErrProjectNotFound):
			errorModel.WriteError(w, r, http.StatusNotFound, constants.NotFoundError, "Project not found")
		case errors.Is(err, errorModel.ErrInvalidProjectID):
			errorModel.WriteError(w, r, http.StatusBadRequest, constants.BadRequestError, "Invalid project_id format")
		default:
			errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to fetch stats")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
