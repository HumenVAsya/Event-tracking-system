package handlers

// import (
// 	"bytes"
// 	"context"
// 	"database/sql"
// 	"encoding/json"
// 	"errors"
// 	"io"
// 	"net/http"
// 	"net/http/httptest"
// 	"strings"
// 	"testing"
// 	"time"

// 	"github.com/google/uuid"
// 	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
// 	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
// )

// type mockProjectService struct {
// 	CreateProjectFn  func(ctx context.Context, body io.Reader) (map[string]interface{}, error)
// 	GetProjectsFn    func(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error)
// 	GetProjectByIdFn func(ctx context.Context, id string) (*models.Project, error)
// 	UpdateProjectFn  func(ctx context.Context, id string, body io.Reader) (*models.Project, error)
// 	GetByOwnerIdFn   func(ctx context.Context, id uuid.UUID, p *utils.Pagination) ([]*models.Project, error)
// }

// func (m *mockProjectService) CreateProject(ctx context.Context, body io.Reader) (map[string]interface{}, error) {
// 	return m.CreateProjectFn(ctx, body)
// }

// func (m *mockProjectService) GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error) {
// 	return m.GetProjectsFn(ctx, ownerId, limit, offset)
// }

// func (m *mockProjectService) GetProjectById(ctx context.Context, id string) (*models.Project, error) {
// 	return m.GetProjectByIdFn(ctx, id)
// }
// func (m *mockProjectService) UpdateProject(ctx context.Context, id string, body io.Reader) (*models.Project, error) {
// 	return m.UpdateProjectFn(ctx, id, body)
// }

// func (m *mockProjectService) GetByOwnerId(ctx context.Context, id uuid.UUID, p *utils.Pagination) ([]*models.Project, error) {
// 	return m.GetByOwnerIdFn(ctx, id, p)
// }

// func newTestProjectHandler(overrides ...func(*mockProjectService)) *ProjectHandler {
// 	mock := &mockProjectService{
// 		CreateProjectFn: func(ctx context.Context, body io.Reader) (map[string]interface{}, error) {
// 			return map[string]interface{}{"id": uuid.New().String()}, nil
// 		},
// 		GetProjectsFn: func(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error) {
// 			return []*models.Project{}, nil
// 		},
// 		GetProjectByIdFn: func(ctx context.Context, id string) (*models.Project, error) {
// 			return &models.Project{ID: uuid.New()}, nil
// 		},
// 		UpdateProjectFn: func(ctx context.Context, id string, body io.Reader) (*models.Project, error) {
// 			return &models.Project{ID: uuid.MustParse(id)}, nil
// 		},
// 	}

// 	for _, override := range overrides {
// 		override(mock)
// 	}

// 	return NewProjectHandler(mock)
// }

// func createProjectRequest(body models.ProjectInput) *http.Request {
// 	data, _ := json.Marshal(body)
// 	return httptest.NewRequest(http.MethodPost, "/projects", bytes.NewBuffer(data))
// }

// func createProjectInvalidRequest() *http.Request {
// 	req := httptest.NewRequest(http.MethodPost, "/projects", strings.NewReader("invalid-json"))
// 	return req
// }

// func putProjectRequest(id string, body models.Project) *http.Request {
// 	data, _ := json.Marshal(body)
// 	return httptest.NewRequest(http.MethodPut, "/projects/"+id, bytes.NewBuffer(data))
// }

// func TestHandleGetAll_Success(t *testing.T) {
// 	example := &models.Project{ID: uuid.New(), OwnerID: uuid.New(), Name: "P1", Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}
// 	h := newTestProjectHandler(func(s *mockProjectService) {
// 		s.GetProjectsFn = func(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error) {
// 			return []*models.Project{example}, nil
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/projects", nil)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusOK)
// 	var res []*models.Project
// 	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
// 		t.Fatalf("decode response: %v", err)
// 	}
// 	if len(res) != 1 || res[0].ID != example.ID {
// 		t.Errorf("expected one project with ID %s, got %v", example.ID, res)
// 	}
// }

// func TestHandleGetByID_Success(t *testing.T) {
// 	exID := uuid.New()
// 	example := &models.Project{ID: exID, OwnerID: uuid.New(), Name: "P2", Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}
// 	h := newTestProjectHandler(func(r *mockProjectService) {
// 		r.GetProjectByIdFn = func(ctx context.Context, id string) (*models.Project, error) {
// 			return example, nil
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/projects/"+exID.String(), nil)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusOK)
// 	var res models.Project
// 	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
// 		t.Fatalf("decode: %v", err)
// 	}
// 	if res.ID != exID {
// 		t.Errorf("expected ID %s, got %s", exID, res.ID)
// 	}
// }

// func TestHandleGetByID_NotFound(t *testing.T) {
// 	exID := uuid.New()
// 	h := newTestProjectHandler(func(s *mockProjectService) {
// 		s.GetProjectByIdFn = func(ctx context.Context, id string) (*models.Project, error) {
// 			return nil, sql.ErrNoRows
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/projects/"+exID.String(), nil)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusNotFound)
// }

// func TestHandleGetByOwnerID_Success(t *testing.T) {
// 	ownerID := uuid.New()
// 	example := &models.Project{ID: uuid.New(), OwnerID: ownerID, Name: "OwnerProj", Description: nil,
// 		CreatedAt: time.Now(), UpdatedAt: time.Now()}

// 	h := newTestProjectHandler(func(s *mockProjectService) {
// 		s.GetByOwnerIdFn = func(ctx context.Context, id uuid.UUID, p *utils.Pagination) ([]*models.Project, error) {
// 			if id != ownerID {
// 				t.Errorf("expected ownerID %v, got %v", ownerID, id)
// 			}
// 			return []*models.Project{example}, nil
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/projects?owner_id="+ownerID.String(), nil)

// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusOK)

// 	var res []*models.Project
// 	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
// 		t.Fatalf("decode response: %v", err)
// 	}
// 	if len(res) != 1 || res[0].OwnerID != ownerID {
// 		t.Errorf("expected one project with OwnerID %s, got %v", ownerID, res)
// 	}
// }

// func TestHandleGetByOwnerID_InvalidOwnerID(t *testing.T) {
// 	h := newTestHandler()
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/projects?owner_id=invalid-uuid", nil)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusBadRequest)
// }

// func TestCreateProject_Success(t *testing.T) {
// 	exID := uuid.New()
// 	h := newTestProjectHandler(func(s *mockProjectService) {
// 		s.CreateProjectFn = func(ctx context.Context, body io.Reader) (map[string]interface{}, error) {
// 			return map[string]interface{}{"id": exID.String()}, nil
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	body := models.ProjectInput{OwnerID: uuid.New(), Name: "TestProj"}
// 	req := createProjectRequest(body)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusCreated)
// 	var res map[string]interface{}
// 	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
// 		t.Fatalf("decode: %v", err)
// 	}
// 	if res["id"] != exID.String() {
// 		t.Errorf("expected id %s, got %v", exID, res["id"])
// 	}
// }

// func TestCreateProject_InvalidJSON(t *testing.T) {
// 	h := newTestHandler()
// 	w := httptest.NewRecorder()
// 	req := createProjectInvalidRequest()
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusBadRequest)
// }

// func TestUpdateProject_Success(t *testing.T) {
// 	exID := uuid.New()
// 	updatedName := "Updated"
// 	h := newTestProjectHandler(
// 		func(s *mockProjectService) {
// 			s.UpdateProjectFn = func(ctx context.Context, id string, body io.Reader) (*models.Project, error) {
// 				if id == exID.String() && body != nil {
// 					return &models.Project{ID: exID, OwnerID: uuid.New(), Name: updatedName, Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
// 				}
// 				return nil, errors.New("unexpected")
// 			}
// 		},
// 		func(s *mockProjectService) {
// 			s.GetProjectByIdFn = func(ctx context.Context, id string) (*models.Project, error) {
// 				return &models.Project{ID: exID, OwnerID: uuid.New(), Name: updatedName, Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
// 			}
// 		},
// 	)
// 	w := httptest.NewRecorder()
// 	body := models.Project{OwnerID: uuid.New(), Name: updatedName}
// 	req := putProjectRequest(exID.String(), body)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusOK)
// 	var res models.Project
// 	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
// 		t.Fatalf("decode: %v", err)
// 	}
// 	if res.Name != updatedName {
// 		t.Errorf("expected name %s, got %s", updatedName, res.Name)
// 	}
// }

// func TestUpdateProject_NotFound(t *testing.T) {
// 	exID := uuid.New()
// 	h := newTestProjectHandler(func(s *mockProjectService) {
// 		s.UpdateProjectFn = func(ctx context.Context, id string, body io.Reader) (*models.Project, error) {
// 			return nil, sql.ErrNoRows
// 		}
// 	})
// 	w := httptest.NewRecorder()
// 	body := models.Project{OwnerID: uuid.New(), Name: "X"}
// 	req := putProjectRequest(exID.String(), body)
// 	safeHandle(t, h.Handle, w, req)
// 	assertStatus(t, w, http.StatusNotFound)
// }
