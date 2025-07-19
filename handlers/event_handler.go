package handlers

import (
	"encoding/json"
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
			w.WriteHeader(http.StatusMethodNotAllowed)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Method not allowed",
			})
			checkFailedEncode(w, err)
			return
		}
	} else if strings.HasPrefix(cleanedPath, "/events/") && r.Method == http.MethodDelete {
		h.DeleteEvent(w, r)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Method not allowed",
		})
		checkFailedEncode(w, err)
	}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	// 1 MB limit for request body
	const maxPayloadSize = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req models.CreateEventRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid JSON or payload too large",
		})
		checkFailedEncode(w, err)
		return
	}

	ctx := r.Context()
	response, err := h.eventService.CreateEvent(ctx, &req)
	if err != nil {
		switch err {
		case services.ErrEventNameRequired:
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "event_name is required",
			})
			checkFailedEncode(w, err)
		case services.ErrTimestampInFuture:
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "timestamp cannot be in the future",
			})
			checkFailedEncode(w, err)
		case services.ErrTimestampTooOld:
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "timestamp is too far in the past",
			})
			checkFailedEncode(w, err)
		case services.ErrTooManyProperties:
			w.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "properties must contain no more than 100 fields",
			})
			checkFailedEncode(w, err)
		default:
			w.WriteHeader(http.StatusInternalServerError)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to insert event",
			})
			checkFailedEncode(w, err)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(response)
	checkFailedEncode(w, err)
}

func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events, err := h.eventService.GetAllEvents(ctx)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to fetch events",
		})
		checkFailedEncode(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(events)
	checkFailedEncode(w, err)
}

func (h *EventHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/events/")
	id := strings.Split(path, "/")[0]

	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{
			"message": "ID is required",
		})
		checkFailedEncode(w, err)
		return
	}

	ctx := r.Context()
	err := h.eventService.DeleteEvent(ctx, id)
	if err != nil {
		switch err {
		case services.ErrEventNotFound:
			w.WriteHeader(http.StatusNotFound)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Event not found",
			})
			checkFailedEncode(w, err)
		default:
			w.WriteHeader(http.StatusInternalServerError)
			err := json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to delete event",
			})
			checkFailedEncode(w, err)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]string{
		"message": "Event deleted successfully",
		"id":      id,
	})
	checkFailedEncode(w, err)
}