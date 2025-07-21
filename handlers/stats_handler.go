package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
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
		w.WriteHeader(http.StatusMethodNotAllowed)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Method not allowed",
		})
		checkFailedEncode(w, err)
	}
}

func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "project_id is required",
		})
		checkFailedEncode(w, err)
		return
	}

	var startTime, endTime *time.Time
	if startTimeStr := r.URL.Query().Get("start_time"); startTimeStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startTimeStr); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "invalid start_time format, expected ISO 8601",
			})
			checkFailedEncode(w, err)
			return
		} else {
			startTime = &parsed
		}
	}

	if endTimeStr := r.URL.Query().Get("end_time"); endTimeStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endTimeStr); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "invalid end_time format, expected ISO 8601",
			})
			checkFailedEncode(w, err)
			return
		} else {
			endTime = &parsed
		}
	}

	eventName := r.URL.Query().Get("event_name")
	groupBy := r.URL.Query().Get("group_by")

	if groupBy != "" && groupBy != "event_type" && groupBy != "date" {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "group_by must be either 'event_type' or 'date'",
		})
		checkFailedEncode(w, err)
		return
	}

	limit := 100 
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err != nil || parsed < 0 {
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "invalid limit parameter",
			})
			checkFailedEncode(w, err)
			return
		} else {
			limit = parsed
		}
	}

	offset := 0 
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err != nil || parsed < 0 {
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "invalid offset parameter",
			})
			checkFailedEncode(w, err)
			return
		} else {
			offset = parsed
		}
	}

	// Create stats request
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
			w.WriteHeader(http.StatusNotFound)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Project not found",
			})
			checkFailedEncode(w, err)
		case services.ErrInvalidProjectID:
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Invalid project_id format",
			})
			checkFailedEncode(w, err)
		default:
			w.WriteHeader(http.StatusInternalServerError)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to fetch stats",
			})
			checkFailedEncode(w, err)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(response)
	checkFailedEncode(w, err)
}