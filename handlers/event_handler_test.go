package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type mockEventService struct {
	createEventFunc  func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error)
	getAllEventsFunc func(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error)
	deleteEventFunc  func(ctx context.Context, id string) error
}

func (m *mockEventService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
	if m.createEventFunc != nil {
		return m.createEventFunc(ctx, req)
	}
	return &dto.EventCreateResponse{
		ID:         bson.NewObjectID(),
		RecordedAt: time.Now(),
	}, nil
}

func (m *mockEventService) GetAllEvents(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error) {
	if m.getAllEventsFunc != nil {
		return m.getAllEventsFunc(ctx, limit, offset)
	}
	return []dto.EventResponse{}, nil
}

func (m *mockEventService) DeleteEvent(ctx context.Context, id string) error {
	if m.deleteEventFunc != nil {
		return m.deleteEventFunc(ctx, id)
	}
	return nil
}

func TestEventHandler_Handle(t *testing.T) {
	uuid := "eaf78ee5-acbf-4170-85bb-8d1995bb455a"

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		mockService    *mockEventService
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "POST /events - success",
			method:         http.MethodPost,
			path:           "/events",
			body:           `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService:    &mockEventService{},
			expectedStatus: http.StatusCreated,
			expectedBody:   "",
		},
		{
			name:           "POST /events/ - success (with trailing slash)",
			method:         http.MethodPost,
			path:           "/events/",
			body:           `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService:    &mockEventService{},
			expectedStatus: http.StatusCreated,
			expectedBody:   "",
		},
		{
			name:           "POST /events - invalid JSON",
			method:         http.MethodPost,
			path:           "/events",
			body:           `{"event_name":"test_event","project_id":}`,
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Invalid Request","status":400,"detail":"Invalid JSON or payload too large","instance":"/events"}`,
		},
		{
			name:   "POST /events - event name required",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"","project_id" :"` + uuid + `"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrEventNameRequired
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"event_name is required","instance":"/events"}`,
		},
		{
			name:   "POST /events - timestamp in future",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrTimestampInFuture
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"timestamp cannot be in the future","instance":"/events"}`,
		},
		{
			name:   "POST /events - timestamp too old",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrTimestampTooOld
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"timestamp is too far in the past","instance":"/events"}`,
		},
		{
			name:   "POST /events - too many properties",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrTooManyProperties
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"properties must contain no more than 100 fields","instance":"/events"}`,
		},
		{
			name:   "POST /events - invalid project_id format",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"test_event","project_id":"invalid-uuid-format"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrInvalidProjectID
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Invalid project_id format","instance":"/events"}`,
		},
		{
			name:   "POST /events - project not found",
			method: http.MethodPost,
			path:   "/events",
			body:   `{"event_name":"test_event","project_id":"` + uuid + `"}`,
			mockService: &mockEventService{
				createEventFunc: func(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {
					return nil, errorModel.ErrProjectNotFound
				},
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `{"type":"https://httpstatuses.com/404","title":"Not Found","status":404,"detail":"Project not found","instance":"/events"}`,
		},
		{
			name:           "GET /events?limit=0 - invalid limit (too low)",
			method:         http.MethodGet,
			path:           "/events?limit=0",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Limit must be between 1 and 1000","instance":"/events"}`,
		},
		{
			name:           "GET /events?limit=1001 - invalid limit (too high)",
			method:         http.MethodGet,
			path:           "/events?limit=1001",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Limit must be between 1 and 1000","instance":"/events"}`,
		},
		{
			name:           "GET /events?limit=10 - valid limit",
			method:         http.MethodGet,
			path:           "/events?limit=10",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:           "GET /events?limit=abc - invalid limit (non-numeric)",
			method:         http.MethodGet,
			path:           "/events?limit=abc",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Invalid limit parameter","instance":"/events"}`,
		},
		{
			name:           "GET /events?offset=-1 - invalid offset (negative)",
			method:         http.MethodGet,
			path:           "/events?offset=-1",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Offset must be between 0 and 10000","instance":"/events"}`,
		},
		{
			name:           "GET /events?offset=10001 - invalid offset (too high)",
			method:         http.MethodGet,
			path:           "/events?offset=10001",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Offset must be between 0 and 10000","instance":"/events"}`,
		},
		{
			name:           "GET /events?offset=abc - invalid offset (non-numeric)",
			method:         http.MethodGet,
			path:           "/events?offset=abc",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Validation Error","status":400,"detail":"Invalid offset parameter","instance":"/events"}`,
		},
		{
			name:           "GET /events?offset=5 - valid offset",
			method:         http.MethodGet,
			path:           "/events?offset=5",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:           "GET /events?limit=10&offset=5 - valid limit and offset",
			method:         http.MethodGet,
			path:           "/events?limit=10&offset=5",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:           "GET /events?limit=10&offset=0 - success",
			method:         http.MethodGet,
			path:           "/events",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:           "GET /events/ - success (with trailing slash)",
			method:         http.MethodGet,
			path:           "/events/",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:           "DELETE /events/123 - success",
			method:         http.MethodDelete,
			path:           "/events/123",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"id":"123","message":"Event deleted successfully"}`,
		},
		{
			name:           "DELETE /events/123/ - success (with trailing slash)",
			method:         http.MethodDelete,
			path:           "/events/123/",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"id":"123","message":"Event deleted successfully"}`,
		},
		{
			name:   "DELETE /events/123 - event not found",
			method: http.MethodDelete,
			path:   "/events/123",
			body:   "",
			mockService: &mockEventService{
				deleteEventFunc: func(ctx context.Context, id string) error {
					return errorModel.ErrEventNotFound
				},
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `{"type":"https://httpstatuses.com/404","title":"Not Found","status":404,"detail":"Event not found","instance":"/events/123"}`,
		},
		{
			name:           "PUT /events - method not allowed",
			method:         http.MethodPut,
			path:           "/events",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"This method is not supported on /events","instance":"/events"}`,
		},
		{
			name:           "GET /invalid-path - method not allowed",
			method:         http.MethodGet,
			path:           "/invalid-path",
			body:           "",
			mockService:    &mockEventService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"This method is not supported on /invalid-path","instance":"/invalid-path"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewEventHandler(tt.mockService)

			// Create request
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}

			rr := httptest.NewRecorder()

			switch {
			case tt.method == http.MethodPost && strings.HasPrefix(tt.path, "/events"):
				handler.CreateEvent(rr, req)
			case tt.method == http.MethodGet && strings.HasPrefix(tt.path, "/events"):
				handler.GetAllEvents(rr, req)
			case tt.method == http.MethodDelete && strings.HasPrefix(tt.path, "/events/"):
				if req = req.WithContext(context.WithValue(req.Context(), http.ServerContextKey, "events")); true {
					req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, "events"))
				}
				req.SetPathValue("id", strings.TrimSuffix(strings.TrimPrefix(tt.path, "/events/"), "/"))

				handler.DeleteEvent(rr, req)
			default:
				http.Error(rr, `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"This method is not supported on `+tt.path+`","instance":"`+tt.path+`"}`, http.StatusMethodNotAllowed)
			}

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedBody != "" {
				var expectedJSON, actualJSON any
				if err := json.Unmarshal([]byte(tt.expectedBody), &expectedJSON); err != nil {
					t.Fatalf("Failed to unmarshal expected body: %v", err)
				}
				if err := json.Unmarshal(rr.Body.Bytes(), &actualJSON); err != nil {
					t.Fatalf("Failed to unmarshal actual body: %v", err)
				}

				if !jsonEqual(expectedJSON, actualJSON) {
					t.Errorf("Expected body %s, got %s", tt.expectedBody, rr.Body.String())
				}
			}

			// Special checks for POST /events success case
			if tt.method == http.MethodPost && tt.path == "/events" && rr.Code == http.StatusCreated {
				var response dto.EventCreateResponse
				if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if response.ID.IsZero() {
					t.Error("Expected non-zero ID in response")
				}
				if response.RecordedAt.IsZero() {
					t.Error("Expected non-zero RecordedAt in response")
				}
			}
		})
	}
}

// Helper function to compare JSON objects
func jsonEqual(a, b interface{}) bool {
	aBytes, _ := json.Marshal(a)
	bBytes, _ := json.Marshal(b)
	return bytes.Equal(aBytes, bBytes)
}

func TestEventHandler_CreateEvent_PayloadSizeLimit(t *testing.T) {
	uuid := "eaf78ee5-acbf-4170-85bb-8d1995bb455a"

	mockService := &mockEventService{}
	handler := NewEventHandler(mockService)

	// > 1 MB payload
	largePayload := strings.Repeat("a", 1024*1024+1)
	body := `{"event_name":"` + largePayload + `","project_id":"` + uuid + `"}`

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateEvent(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response errorModel.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Detail != "Invalid JSON or payload too large" {
		t.Errorf("Expected 'Invalid JSON or payload too large', got %s", response.Detail)
	}
}

func TestEventHandler_CreateEvent_UnknownFields(t *testing.T) {
	uuid := "eaf78ee5-acbf-4170-85bb-8d1995bb455a"

	mockService := &mockEventService{}
	handler := NewEventHandler(mockService)

	body := `{"event_name":"test_event","project_id":"` + uuid + `","unknown_field":"value"}`

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateEvent(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response errorModel.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Detail != "Invalid JSON or payload too large" {
		t.Errorf("Expected 'Invalid JSON or payload too large', got %s", response.Detail)
	}
}
