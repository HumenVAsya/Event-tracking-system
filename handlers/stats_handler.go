package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
	"encoding/json"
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
		utils.WriteError(w, r, http.StatusMethodNotAllowed, "Method not allowed", "Only GET /stats is supported")
	}
}

func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "project_id is required")
		return
	}

	var startTime, endTime *time.Time
	if startTimeStr := r.URL.Query().Get("start_time"); startTimeStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startTimeStr); err != nil {
			utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "invalid start_time format, expected ISO 8601")
			return
		} else {
			startTime = &parsed
		}
	}

	if endTimeStr := r.URL.Query().Get("end_time"); endTimeStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endTimeStr); err != nil {
			utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "invalid end_time format, expected ISO 8601")
			return
		} else {
			endTime = &parsed
		}
	}

	eventName := r.URL.Query().Get("event_name")
	groupBy := r.URL.Query().Get("group_by")

	if groupBy != "" && groupBy != "event_type" && groupBy != "date" {
		utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "group_by must be either 'event_type' or 'date'")
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err != nil || parsed < 0 {
			utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "invalid limit parameter")
			return
		} else {
			limit = parsed
		}
	}

	offset := 0
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err != nil || parsed < 0 {
			utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "invalid offset parameter")
			return
		} else {
			offset = parsed
		}
	}

	statsReq := &models.GetStatsRequest{
		ProjectID: projectID,
		StartTime: startTime,
		EndTime:   endTime,
		EventName: eventName,
		GroupBy:   groupBy,
		Limit:     limit,
		Offset:    offset,
	}

	ctx := r.Context()
	response, err := h.statsService.GetStats(ctx, statsReq)
	if err != nil {
		switch err {
		case services.ErrProjectNotFound:
			utils.WriteError(w, r, http.StatusNotFound, "Not Found", "Project not found")
		case services.ErrInvalidProjectID:
			utils.WriteError(w, r, http.StatusBadRequest, "Bad Request", "Invalid project_id format")
		default:
			utils.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to fetch stats")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
