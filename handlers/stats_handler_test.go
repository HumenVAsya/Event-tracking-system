package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
)

type mockStatsService struct {
	getStatsFunc func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error)
}

func (m *mockStatsService) GetStats(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
	return m.getStatsFunc(ctx, req)
}

func ptr(s string) *string { return &s }

func TestStatsHandler_Handle(t *testing.T) {
	projectID := uuid.New().String()
	startTime := time.Now().Add(-24 * time.Hour).Format(time.RFC3339)
	endTime := time.Now().Format(time.RFC3339)

	startTimeEncoded := url.QueryEscape(startTime)
	endTimeEncoded := url.QueryEscape(endTime)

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
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
					return &models.StatsResponse{
						Total:   100,
						Entries: []models.StatsEntry{},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "GET /stats - success with all parameters",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID + "&start_time=" + startTimeEncoded + "&end_time=" + endTimeEncoded + "&event_name=click&group_by=event_type&limit=50&offset=10",
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
					t.Logf("Received request: ProjectID=%s, StartTime=%v, EndTime=%v, EventName=%s, GroupBy=%s, Limit=%d, Offset=%d",
						req.ProjectID, req.StartTime, req.EndTime, req.EventName, req.GroupBy, req.Limit, req.Offset)

					period1, _ := time.Parse(time.RFC3339, "2025-07-21T10:00:00Z")
					period2, _ := time.Parse(time.RFC3339, "2025-07-21T11:00:00Z")
					return &models.StatsResponse{
						Total: 25,
						Entries: []models.StatsEntry{
							{ProjectID: projectID, EventName: ptr("click"), Period: period1, Count: 15},
							{ProjectID: projectID, EventName: ptr("view"), Period: period2, Count: 10},
						},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "GET /stats - success with group_by=date",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID + "&group_by=date",
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
					period1, _ := time.Parse(time.RFC3339, "2025-07-21T00:00:00Z")
					period2, _ := time.Parse(time.RFC3339, "2025-07-20T00:00:00Z")
					return &models.StatsResponse{
						Total: 50,
						Entries: []models.StatsEntry{
							{ProjectID: projectID, EventName: ptr("page_view"), Period: period1, Count: 30},
							{ProjectID: projectID, EventName: ptr("button_click"), Period: period2, Count: 20},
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
			name:           "GET /stats - invalid start_time format",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&start_time=invalid-date",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid start_time format, expected ISO 8601","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid end_time format",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&end_time=invalid-date",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid end_time format, expected ISO 8601","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid group_by value",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&group_by=invalid",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"group_by must be either 'event_type' or 'date'","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid limit parameter",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&limit=invalid",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid limit parameter","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - negative limit parameter",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&limit=-10",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid limit parameter","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - invalid offset parameter",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&offset=invalid",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid offset parameter","instance":"/stats"}`,
		},
		{
			name:           "GET /stats - negative offset parameter",
			method:         http.MethodGet,
			path:           "/stats?project_id=" + projectID + "&offset=-5",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"invalid offset parameter","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - project not found",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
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
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
					return nil, errorResponse.ErrInvalidProjectID
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Bad Request","status":400,"detail":"Invalid project_id format","instance":"/stats"}`,
		},
		{
			name:   "GET /stats - internal server error",
			method: http.MethodGet,
			path:   "/stats?project_id=" + projectID,
			mockService: &mockStatsService{
				getStatsFunc: func(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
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
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method not allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "PUT /stats - method not allowed",
			method:         http.MethodPut,
			path:           "/stats?project_id=" + projectID,
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method not allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "DELETE /stats - method not allowed",
			method:         http.MethodDelete,
			path:           "/stats?project_id=" + projectID,
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method not allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats"}`,
		},
		{
			name:           "GET /stats/something - invalid path",
			method:         http.MethodGet,
			path:           "/stats/something",
			mockService:    &mockStatsService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method not allowed","status":405,"detail":"Only GET /stats is supported","instance":"/stats/something"}`,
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
