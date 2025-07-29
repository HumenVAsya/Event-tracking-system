package handlers

import (
	"encoding/json"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"log"
	"net/http"
	"strconv"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

type EventHandler struct {
	eventService services.EventService
}

func NewEventHandler(eventService services.EventService) *EventHandler {
	return &EventHandler{
		eventService: eventService,
	}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	const maxPayloadSize = constants.MaxPayloadSize
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req dto.CreateEventRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.InvalidRequestError, "Invalid JSON or payload too large")
		return
	}

	ctx := r.Context()
	response, err := h.eventService.CreateEvent(ctx, &req)
	if err != nil {
		writeError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}

func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query()
	limit, err := parseQueryInt(query.Get("limit"), constants.DefaultLimit)

	if err != nil {
		log.Printf("Error parsing limit: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "Invalid limit parameter")
		return
	}

	if limit <= 0 || limit > constants.MaxLimit {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "Limit must be between 1 and 1000")
		return
	}

	offset, err := parseQueryInt(query.Get("offset"), constants.DefaultOffset)

	if err != nil {
		log.Printf("Error parsing offset: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "Invalid offset parameter")
		return
	}

	if offset < 0 || offset > constants.MaxOffset {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "Offset must be between 0 and 10000")
		return
	}

	events, err := h.eventService.GetAllEvents(ctx, limit, offset)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to fetch events")
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(events); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}

func (h *EventHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "ID is required")
		return
	}

	ctx := r.Context()
	err := h.eventService.DeleteEvent(ctx, id)
	if err != nil {
		switch err {
		case errorModel.ErrEventNotFound:
			errorModel.WriteError(w, r, http.StatusNotFound, constants.NotFoundError, "Event not found")
		default:
			errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to delete event")
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"message": "Event deleted successfully",
		"id":      id,
	}); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch err {
	case errorModel.ErrEventNameRequired:
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "event_name is required")
	case errorModel.ErrTimestampInFuture:
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "timestamp cannot be in the future")
	case errorModel.ErrTimestampTooOld:
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "timestamp is too far in the past")
	case errorModel.ErrTooManyProperties:
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "properties must contain no more than 100 fields")
	case errorModel.ErrInvalidProjectID:
		errorModel.WriteError(w, r, http.StatusBadRequest, constants.ValidationError, "Invalid project_id format")
	case errorModel.ErrProjectNotFound:
		errorModel.WriteError(w, r, http.StatusNotFound, constants.NotFoundError, "Project not found")
	default:
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to insert event")
	}
}

func parseQueryInt(value string, defaultValue int64) (int64, error) {
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 64)

	if err != nil {
		log.Printf("Error parsing query parameter: %v", err)
		return 0, err
	}

	return parsed, nil
}
