package events

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EventHandler struct {
	Repo EventRepository
}

func NewEventHandler(repo EventRepository) *EventHandler {
	return &EventHandler{Repo: repo}
}

func (h *EventHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cleanedPath := strings.TrimSuffix(r.URL.Path, "/")

	if cleanedPath == "/events" {
		switch r.Method {
		case http.MethodPost:
			h.handlePost(w, r)
		case http.MethodGet:
			h.handleGet(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Method not allowed",
			})
			return
		}
	} else if strings.HasPrefix(cleanedPath, "/events/") && r.Method == http.MethodDelete {
		h.HandleDelete(w, r)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Method not allowed",
		})
	}
}

func (h *EventHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	// 1 MB limit for request body
	const maxPayloadSize = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req CreateEventRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid JSON or payload too large",
		})
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "event_name is required",
		})
		return
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	} else {
		now := time.Now()
		if req.Timestamp.After(now.Add(5 * time.Minute)) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "timestamp cannot be in the future",
			})
			return
		}
		if req.Timestamp.Before(now.AddDate(-10, 0, 0)) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "timestamp is too far in the past",
			})
			return
		}
	}

	if len(req.Properties) > 100 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "properties must contain no more than 100 fields",
		})
		return
	}

	evt := Event{
		ID:         bson.NewObjectID(),
		Name:       req.Name,
		Timestamp:  req.Timestamp,
		ProjectId:  req.ProjectId,
		Properties: req.Properties,
	}

	ctx := r.Context()
	if err := h.Repo.Insert(ctx, &evt); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to insert event",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          evt.ID,
		"recorded_at": time.Now(),
	})
}

func (h *EventHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events, err := h.Repo.GetAll(ctx)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to fetch events",
		})
		return
	}

	responses := make([]EventResponse, len(events))
	for i, evt := range events {
		responses[i] = evt.ToResponse()
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responses)
}

func (h *EventHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/events/")
	id := strings.Split(path, "/")[0]

	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "ID is required",
		})
		return
	}

	ctx := r.Context()
	if err := h.Repo.Delete(ctx, id); err != nil {
		if err == mongo.ErrNoDocuments {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Event not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to delete event",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Event deleted successfully",
		"id":      id,
	})
}
