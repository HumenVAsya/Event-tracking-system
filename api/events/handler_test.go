package events

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type mockRepo struct {
	InsertFn func(ctx context.Context, e *Event) error
	GetAllFn func(ctx context.Context) ([]*Event, error)
	DeleteFn func(ctx context.Context, id string) error
}

func (m *mockRepo) Insert(ctx context.Context, e *Event) error {
	return m.InsertFn(ctx, e)
}

func (m *mockRepo) GetAll(ctx context.Context) ([]*Event, error) {
	return m.GetAllFn(ctx)
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	return m.DeleteFn(ctx, id)
}

func TestHandlePost_Success(t *testing.T) {
	repo := &mockRepo{
		InsertFn: func(ctx context.Context, e *Event) error {
			return nil
		},
	}

	handler := NewEventHandler(repo)

	w := httptest.NewRecorder()
	req := createEventRequest()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusCreated)
}

func TestHandlePost_InvalidJSON(t *testing.T) {
	handler := NewEventHandler(&mockRepo{})

	req := createInvalidEventRequest()
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandleGet_Success(t *testing.T) {
	event := &Event{
		Name:      "Event1",
		Timestamp: time.Now(),
		ProjectId: "abc",
	}

	repo := &mockRepo{
		GetAllFn: func(ctx context.Context) ([]*Event, error) {
			return []*Event{event}, nil
		},
	}

	handler := NewEventHandler(repo)

	req := getEventRequest()
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusOK)
}

func TestHandleDelete_Success(t *testing.T) {
	repo := &mockRepo{
		DeleteFn: func(ctx context.Context, id string) error {
			if id == "123" {
				return nil
			}
			return mongo.ErrNoDocuments
		},
	}
	handler := NewEventHandler(repo)

	req := deleteEventRequest("123")
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusOK)
}

func TestHandleDelete_NotFound(t *testing.T) {
	repo := &mockRepo{
		DeleteFn: func(ctx context.Context, id string) error {
			return mongo.ErrNoDocuments
		},
	}
	handler := NewEventHandler(repo)

	req := deleteEventRequest("999")
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusNotFound)
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	if w.Code != expected {
		t.Errorf("expected status %d, got %d", expected, w.Code)
	}
}

func createEventRequest() *http.Request {
	body := CreateEventRequest{
		Name:       "Test Event",
		ProjectId:  "123",
		Timestamp:  time.Now(),
		Properties: map[string]interface{}{"foo": "bar"},
	}

	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(data))
	return req
}

func createInvalidEventRequest() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader("invalid-json"))
	return req
}

func getEventRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	return req
}

func deleteEventRequest(id string) *http.Request {
	req := httptest.NewRequest(http.MethodDelete, "/events/"+id, nil)
	return req
}
