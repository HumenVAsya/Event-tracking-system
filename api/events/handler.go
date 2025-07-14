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
		}
	} else if strings.HasPrefix(cleanedPath, "/events/") {
		h.HandleDelete(w, r)
	} else {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (h *EventHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	var req CreateEventRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	evt := Event{
		ID:        bson.NewObjectID(),
		Name:      req.Name,
		Timestamp: req.Timestamp,
		ProjectId: req.ProjectId,
		Properties: req.Properties,
	}

	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now()
	}

	ctx := r.Context()
	if err := h.Repo.Insert(ctx, &evt); err != nil {
		http.Error(w, "Failed to insert event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":        evt.ID,
		"timestamp": evt.Timestamp,
	})
}

func (h *EventHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events, err := h.Repo.GetAll(ctx)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		http.Error(w, "Failed to fetch events", http.StatusInternalServerError)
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
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := h.Repo.Delete(ctx, id); err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Event deleted successfully",
		"id":      id,
	})
}
