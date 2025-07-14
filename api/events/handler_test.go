package events

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

func newTestHandler(overrides ...func(*mockRepo)) *EventHandler {
	repo := &mockRepo{
		InsertFn: func(ctx context.Context, e *Event) error {
			return nil
		},
		GetAllFn: func(ctx context.Context) ([]*Event, error) {
			return []*Event{}, nil
		},
		DeleteFn: func(ctx context.Context, id string) error {
			return nil
		},
	}
	for _, override := range overrides {
		override(repo)
	}
	return NewEventHandler(repo)
}

func TestHandlePost_Success(t *testing.T) {
	repo := &mockRepo{
		InsertFn: func(ctx context.Context, e *Event) error {
			return nil
		},
	}

	handler := NewEventHandler(repo)

	w := httptest.NewRecorder()

	body := CreateEventRequest{
		Name:       "Test Event",
		ProjectId:  "123",
		Timestamp:  time.Now(),
		Properties: map[string]any{"foo": "bar"},
	}

	req := createEventRequest(body)

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusCreated)
}

func TestHandlePost_InvalidJSON(t *testing.T) {
	handler := newTestHandler()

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

	handler := newTestHandler(func(repo *mockRepo) {
		repo.GetAllFn = func(ctx context.Context) ([]*Event, error) {
			return []*Event{event}, nil
		}
	})

	req := getEventRequest()
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusOK)
}

func TestHandleDelete_Success(t *testing.T) {
	handler := newTestHandler(func(repo *mockRepo) {
		repo.DeleteFn = func(ctx context.Context, id string) error {
			if id == "123" {
				return nil
			}
			return mongo.ErrNoDocuments
		}
	})

	req := deleteEventRequest("123")
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusOK)
}

func TestHandleDelete_NotFound(t *testing.T) {
	handler := newTestHandler(func(repo *mockRepo) {
		repo.DeleteFn = func(ctx context.Context, id string) error {
			return mongo.ErrNoDocuments
		}
	})

	req := deleteEventRequest("999")
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusNotFound)
}

func TestHandlePost_BodyTooLarge(t *testing.T) {
	handler := newTestHandler()

	largeValue := strings.Repeat("a", 1024*1024+1) // 1MB + 1 byte

	body := CreateEventRequest{
		Name:       "Large Body Event",
		Timestamp:  time.Now(),
		ProjectId:  "123",
		Properties: map[string]interface{}{"big_field": largeValue},
	}

	req := createEventRequest(body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePost_EmptyEventName(t *testing.T) {
	handler := newTestHandler()

	body := CreateEventRequest{
		Name:       "",
		Timestamp:  time.Now(),
		ProjectId:  "proj1",
		Properties: map[string]interface{}{"key": "val"},
	}

	req := createEventRequest(body)
	w := httptest.NewRecorder()

	safeHandle(t, handler.Handle, w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePost_TimestampTooFuture(t *testing.T) {
	handler := newTestHandler()

	body := CreateEventRequest{
		Name:       "Future Event",
		Timestamp:  time.Now().Add(10 * time.Minute), // > 5 minutes
		ProjectId:  "proj1",
		Properties: map[string]interface{}{"key": "val"},
	}

	req := createEventRequest(body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePost_TimestampTooPast(t *testing.T) {
	handler := newTestHandler()

	body := CreateEventRequest{
		Name:       "Old Event",
		Timestamp:  time.Now().AddDate(-11, 0, 0), // > 10 years ago
		ProjectId:  "proj1",
		Properties: map[string]interface{}{"key": "val"},
	}

	req := createEventRequest(body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePost_TooManyProperties(t *testing.T) {
	handler := newTestHandler()

	properties := make(map[string]interface{})
	for i := 0; i < 101; i++ {
		properties[fmt.Sprintf("key%d", i)] = i
	}

	body := CreateEventRequest{
		Name:       "Too Many Props",
		Timestamp:  time.Now(),
		ProjectId:  "proj1",
		Properties: properties,
	}

	req := createEventRequest(body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assertStatus(t, w, http.StatusBadRequest)
}

func safeHandle(t *testing.T, handler http.HandlerFunc, w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			t.Fatalf("Handler panicked: %v", err)
		}
	}()
	handler(w, r)
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if w.Code != expected {
		t.Errorf("expected status %d, got %d", expected, w.Code)
	}
}

func createEventRequest(body CreateEventRequest) *http.Request {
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
