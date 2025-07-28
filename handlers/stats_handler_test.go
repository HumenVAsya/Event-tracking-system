package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
)

type mockStatsService struct {
	getStatsFunc func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error)
}

func (m *mockStatsService) GetStats(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
	return m.getStatsFunc(ctx, req)
}

func TestStatsHandler_Handle(t *testing.T) {
	projectID := uuid.New().String()
	from := time.Now().Add(-24 * time.Hour).Format(time.RFC3339)
	to := time.Now().Format(time.RFC3339)

	fromEncoded := url.QueryEscape(from)
	toEncoded := url.QueryEscape(to)

	tests := []struct {
		name           string
		method         string
		path           string
		mockService    *mockStatsService
		expectedStatus int
		expectedBody   string
	}{
		{
			name:   "GET /stats - success with project_id only",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return &dto.StatsResponse{
						Total:   100,
						Entries: []dto.StatsEntryResponse{},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "GET /stats - success with all parameters",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID + "&from=" + fromEncoded + "&to=" + toEncoded + "&event_name=click",
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					t.Logf("Received request: ProjectID=%s, From=%v, To=%v, EventName=%s",
						req.ProjectID, req.From, req.To, req.EventName)
					return &dto.StatsResponse{
						Total: 25,
						Entries: []dto.StatsEntryResponse{
							{EventName: "click", 	Count: 15},
							{EventName: "view",		Count: 10},
						},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "GET /stats - success",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return &dto.StatsResponse{
						Total: 50,
						Entries: []dto.StatsEntryResponse{
							{EventName: "page_view",  	Count: 30},
							{EventName: "button_click",	Count: 20},
						},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET /stats - missing project_id",
			method:         http.MethodGet,
			path:           "/stats",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"project_id is required","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid from parameter format",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&from=invalid-date",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid from parameter format, expected ISO 8601","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid to parameter format",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&to=invalid-date",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid to parameter format, expected ISO 8601","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - project not found",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return nil, errorResponse.ErrProjectNotFound
				},
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `{"type":"https://httpstatuses.com/404","title":"Not Found","status":404,"detail":"Project not found","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - invalid project_id format",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return nil, errorResponse.ErrInvalidProjectID
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"Invalid project_id format","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - invalid timestamp from future",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID + "&from=" + time.Now().Format(time.RFC3339) + "&to=" + (time.Now().Add(24 * time.Hour)).Format(time.RFC3339),
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return nil, errorResponse.ErrTimestampInFuture
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"Range in request cannot include future timestamps","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - internal server error",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
					return nil, errors.New("database connection failed")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"type":"https://httpstatuses.com/500","title":"Internal Server Error","status":500,"detail":"Failed to fetch stats","instance":"/stats"}`,
		},
		{
			name:           "POST /stats - method not allowed",
			method:         http.MethodPost,
			path:           "/stats?project_id=" + projectID,
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "PUT /stats - method not allowed",
			method:         http.MethodPut,
			path:           "/stats?project_id=" + projectID,
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "DELETE /stats - method not allowed",
			method:         http.MethodDelete,
			path:           "/stats?project_id=" + projectID,
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "GET /stats/something - invalid path",
			method:         http.MethodGet,
			path:           "/stats/something",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method Not Allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats/something"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewStatsHandler(tt.mockService)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()

			handler.Handle(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Test: %s", tt.name)
				t.Errorf("Request URL: %s", req.URL.String())
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
				t.Errorf("Response body: %s", rr.Body.String())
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
		})
	}
}
