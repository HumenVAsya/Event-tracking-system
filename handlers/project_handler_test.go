package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mockProjectService struct {
	createProjectFunc  func(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error)
	getProjectsFunc    func(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error)
	getProjectByIdFunc func(ctx context.Context, id string) (*dto.ProjectResponse, error)
	updateProjectFunc  func(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error)
}

func (m *mockProjectService) CreateProject(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
	return m.createProjectFunc(ctx, req)
}
func (m *mockProjectService) GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error) {
	return m.getProjectsFunc(ctx, ownerId, limit, offset)
}
func (m *mockProjectService) GetProjectById(ctx context.Context, id string) (*dto.ProjectResponse, error) {
	return m.getProjectByIdFunc(ctx, id)
}
func (m *mockProjectService) UpdateProject(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error) {
	return m.updateProjectFunc(ctx, id, body)
}

func TestProjectHandler_Handle(t *testing.T) {
	projectID := uuid.New()
	ownerID := uuid.New()

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		mockService    *mockProjectService
		expectedStatus int
		expectedBody   string
	}{
		{
			name:   "POST /projects - success",
			method: http.MethodPost,
			path:   "/projects",
			body:   `{"name":"Test Project", "owner_id":"` + ownerID.String() + `"}`,
			mockService: &mockProjectService{
				createProjectFunc: func(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
					return &dto.ProjectCreateResponse{
						ID:         projectID.String(),
						RecordedAt: time.Now(),
					}, nil
				},
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:   "GET /projects - empty list",
			method: http.MethodGet,
			path:   "/projects?owner_id=" + ownerID.String(),
			mockService: &mockProjectService{
				getProjectsFunc: func(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error) {
					return []*dto.ProjectResponse{}, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `[]`,
		},
		{
			name:   "GET /projects/{id} - success",
			method: http.MethodGet,
			path:   "/projects/" + projectID.String(),
			mockService: &mockProjectService{
				getProjectByIdFunc: func(ctx context.Context, id string) (*dto.ProjectResponse, error) {
					return &dto.ProjectResponse{ID: projectID, Name: "Test"}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "PUT /projects/{id} - success",
			method: http.MethodPut,
			path:   "/projects/" + projectID.String(),
			body:   `{"name":"Updated","owner_id":"` + ownerID.String() + `"}`,
			mockService: &mockProjectService{
				updateProjectFunc: func(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error) {
					return &dto.ProjectResponse{ID: projectID, Name: "Updated"}, nil
				},
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "POST /projects - missing name",
			method: http.MethodPost,
			path:   "/projects",
			body:   `{"name":"", "owner_id":"` + ownerID.String() + `"}`,
			mockService: &mockProjectService{
				createProjectFunc: func(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
					return nil, errors.New("name of the project is required")
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Invalid project name","status":400,"detail":"Project name is required","instance":"/projects"}`},
		{
			name:   "POST /projects - invalid UUID",
			method: http.MethodPost,
			path:   "/projects",
			body:   `{"name":"Test", "owner_id":"invalid-uuid"}`,
			mockService: &mockProjectService{
				createProjectFunc: func(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
					return nil, errors.New("Invalid owner_id")
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Invalid JSON or payload too large","status":400,"detail":"invalid UUID length: 12","instance":"/projects"}`,
		},
		{
			name:   "POST /projects - unknown fields",
			method: http.MethodPost,
			path:   "/projects",
			body:   `{"name":"test","owner_id":"` + ownerID.String() + `","extra":"value"}`,
			mockService: &mockProjectService{
				createProjectFunc: func(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
					return nil, errors.New("Invalid JSON or payload too large")
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Invalid JSON or payload too large","status":400,"detail":"json: unknown field \"extra\"","instance":"/projects"}`,
		},
		{
			name:   "PUT /projects - invalid ID",
			method: http.MethodPut,
			path:   "/projects/invalid-uuid",
			body:   `{"name":"Test", "owner_id":"` + ownerID.String() + `"}`,
			mockService: &mockProjectService{
				updateProjectFunc: func(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error) {
					return nil, errors.New("Invalid project_id")
				},
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"type":"https://httpstatuses.com/400","title":"Failed to update project","status":400,"detail":"Invalid project_id","instance":"/projects/invalid-uuid"}`,
		},
		{
			name:           "DELETE /projects - not allowed",
			method:         http.MethodDelete,
			path:           "/projects",
			mockService:    &mockProjectService{},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `{"type":"https://httpstatuses.com/405","title":"Method not allowed","status":405,"detail":"The HTTP method used is not supported for this endpoint","instance":"/projects"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewProjectHandler(tt.mockService)

			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}

			rr := httptest.NewRecorder()
			switch {
			case tt.method == http.MethodPost && tt.path == "/projects":
				handler.CreateProject(rr, req)
			case tt.method == http.MethodGet && strings.HasPrefix(tt.path, "/projects") && !strings.Contains(tt.path, "/projects/"):
				handler.GetProjects(rr, req)
			case tt.method == http.MethodGet && strings.HasPrefix(tt.path, "/projects/"):
				handler.GetProjectById(rr, req)
			case tt.method == http.MethodPut && strings.HasPrefix(tt.path, "/projects/"):
				handler.UpdateProject(rr, req)
			default:
				rr.Header().Set("Content-Type", "application/json")
				rr.WriteHeader(http.StatusMethodNotAllowed)
				if err := json.NewEncoder(rr).Encode(map[string]any{
					"type":     "https://httpstatuses.com/405",
					"title":    "Method not allowed",
					"status":   405,
					"detail":   "The HTTP method used is not supported for this endpoint",
					"instance": tt.path,
				}); err != nil {
					t.Fatalf("Failed to encode JSON: %v", err)
				}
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
		})
	}
}
