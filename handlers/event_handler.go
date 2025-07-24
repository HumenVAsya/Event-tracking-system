package handlers

import (
	"encoding/json"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"net/http"
	"strings"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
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

func (h *EventHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cleanedPath := strings.TrimSuffix(r.URL.Path, "/")

	if cleanedPath == "/events" {
		switch r.Method {
		case http.MethodPost:
			h.CreateEvent(w, r)
		case http.MethodGet:
			h.GetAllEvents(w, r)
		default:
			errorModel.WriteError(w, r, http.StatusMethodNotAllowed, "Method Not Allowed", "This method is not supported on /events")
		}
	} else if strings.HasPrefix(cleanedPath, "/events/") && r.Method == http.MethodDelete {
		h.DeleteEvent(w, r)
	} else {
		errorModel.WriteError(w, r, http.StatusMethodNotAllowed, "Method Not Allowed", "This method is not supported")
	}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	const maxPayloadSize = constants.MaxPayloadSize
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req models.CreateEventRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid Request", "Invalid JSON or payload too large")
		return
	}

	ctx := r.Context()
	response, err := h.eventService.CreateEvent(ctx, &req)
	if err != nil {
		switch err {
		case services.ErrEventNameRequired:
			errorModel.WriteError(w, r, http.StatusBadRequest, "Validation Error", "event_name is required")
		case services.ErrTimestampInFuture:
			errorModel.WriteError(w, r, http.StatusBadRequest, "Validation Error", "timestamp cannot be in the future")
		case services.ErrTimestampTooOld:
			errorModel.WriteError(w, r, http.StatusBadRequest, "Validation Error", "timestamp is too far in the past")
		case services.ErrTooManyProperties:
			errorModel.WriteError(w, r, http.StatusBadRequest, "Validation Error", "properties must contain no more than 100 fields")
		default:
			errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to insert event")
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
		return
	}
}

func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events, err := h.eventService.GetAllEvents(ctx)
	if err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to fetch events")
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(events); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
		return
	}
}

func (h *EventHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/events/")
	id := strings.Split(path, "/")[0]

	if id == "" {
		errorModel.WriteError(w, r, http.StatusBadRequest, "Validation Error", "ID is required")
		return
	}

	ctx := r.Context()
	err := h.eventService.DeleteEvent(ctx, id)
	if err != nil {
		switch err {
		case services.ErrEventNotFound:
			errorModel.WriteError(w, r, http.StatusNotFound, "Not Found", "Event not found")
		default:
			errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to delete event")
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"message": "Event deleted successfully",
		"id":      id,
	}); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
		return
	}
}
