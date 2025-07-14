package projects

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type mockRepo struct {
	GetAllFn       func(ctx context.Context, p *utils.Pagination) ([]*Project, error)
	GetByIDFn      func(ctx context.Context, id uuid.UUID) (*Project, error)
	GetByOwnerIdFn func(ctx context.Context, ownerId uuid.UUID, p *utils.Pagination) ([]*Project, error)
	InsertFn       func(ctx context.Context, p *Project) error
	UpdateFn       func(ctx context.Context, projectId uuid.UUID, p *Project) error
}

func (m *mockRepo) GetAll(ctx context.Context, p *utils.Pagination) ([]*Project, error) {
	return m.GetAllFn(ctx, p)
}

func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*Project, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *mockRepo) GetByOwnerId(ctx context.Context, ownerId uuid.UUID, p *utils.Pagination) ([]*Project, error) {
	return m.GetByOwnerIdFn(ctx, ownerId, p)
}

func (m *mockRepo) Insert(ctx context.Context, p *Project) error {
	return m.InsertFn(ctx, p)
}

func (m *mockRepo) Update(ctx context.Context, projectId uuid.UUID, p *Project) error {
	return m.UpdateFn(ctx, projectId, p)
}

func newTestHandler(overrides ...func(*mockRepo)) *ProjectHandler {
	repo := &mockRepo{
		GetAllFn:  func(ctx context.Context, p *utils.Pagination) ([]*Project, error) { return []*Project{}, nil },
		GetByIDFn: func(ctx context.Context, id uuid.UUID) (*Project, error) { return &Project{}, nil },
		GetByOwnerIdFn: func(ctx context.Context, ownerId uuid.UUID, p *utils.Pagination) ([]*Project, error) {
			return []*Project{}, nil
		},
		InsertFn: func(ctx context.Context, p *Project) error { return nil },
		UpdateFn: func(ctx context.Context, projectId uuid.UUID, p *Project) error { return nil },
	}
	for _, override := range overrides {
		override(repo)
	}

	return NewProjectHandler(repo)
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

func createProjectRequest(body ProjectInput) *http.Request {
	data, _ := json.Marshal(body)
	return httptest.NewRequest(http.MethodPost, "/projects", bytes.NewBuffer(data))
}

func createProjectInvalidRequest() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/projects", strings.NewReader("invalid-json"))
	return req
}

func putProjectRequest(id string, body Project) *http.Request {
	data, _ := json.Marshal(body)
	return httptest.NewRequest(http.MethodPut, "/projects/"+id, bytes.NewBuffer(data))
}

func TestHandleGetAll_Success(t *testing.T) {
	example := &Project{ID: uuid.New(), OwnerID: uuid.New(), Name: "P1", Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	h := newTestHandler(func(r *mockRepo) {
		r.GetAllFn = func(ctx context.Context, p *utils.Pagination) ([]*Project, error) {
			return []*Project{example}, nil
		}
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects", nil)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusOK)
	var res []*Project
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(res) != 1 || res[0].ID != example.ID {
		t.Errorf("expected one project with ID %s, got %v", example.ID, res)
	}
}

func TestHandleGetByID_Success(t *testing.T) {
	exID := uuid.New()
	example := &Project{ID: exID, OwnerID: uuid.New(), Name: "P2", Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	h := newTestHandler(func(r *mockRepo) {
		r.GetByIDFn = func(ctx context.Context, id uuid.UUID) (*Project, error) {
			return example, nil
		}
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects/"+exID.String(), nil)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusOK)
	var res Project
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.ID != exID {
		t.Errorf("expected ID %s, got %s", exID, res.ID)
	}
}

func TestHandleGetByID_NotFound(t *testing.T) {
	exID := uuid.New()
	h := newTestHandler(func(r *mockRepo) {
		r.GetByIDFn = func(ctx context.Context, id uuid.UUID) (*Project, error) {
			return nil, sql.ErrNoRows
		}
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects/"+exID.String(), nil)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusNotFound)
}

func TestHandleGetByOwnerID_Success(t *testing.T) {
	ownerID := uuid.New()
	example := &Project{ID: uuid.New(), OwnerID: ownerID, Name: "OwnerProj", Description: nil,
		CreatedAt: time.Now(), UpdatedAt: time.Now()}

	h := newTestHandler(func(r *mockRepo) {
		r.GetByOwnerIdFn = func(ctx context.Context, id uuid.UUID, p *utils.Pagination) ([]*Project, error) {
			if id != ownerID {
				t.Errorf("expected ownerID %v, got %v", ownerID, id)
			}
			return []*Project{example}, nil
		}
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects?owner_id="+ownerID.String(), nil)

	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusOK)

	var res []*Project
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(res) != 1 || res[0].OwnerID != ownerID {
		t.Errorf("expected one project with OwnerID %s, got %v", ownerID, res)
	}
}

func TestHandleGetByOwnerID_InvalidOwnerID(t *testing.T) {
	h := newTestHandler()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/projects?owner_id=invalid-uuid", nil)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePost_Success(t *testing.T) {
	exID := uuid.New()
	h := newTestHandler(func(r *mockRepo) {
		r.InsertFn = func(ctx context.Context, p *Project) error {
			p.ID = exID
			return nil
		}
	})
	w := httptest.NewRecorder()
	body := ProjectInput{OwnerID: uuid.New(), Name: "TestProj"}
	req := createProjectRequest(body)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusCreated)
	var res map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res["id"] != exID.String() {
		t.Errorf("expected id %s, got %v", exID, res["id"])
	}
}

func TestHandlePost_InvalidJSON(t *testing.T) {
	h := newTestHandler()
	w := httptest.NewRecorder()
	req := createProjectInvalidRequest()
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusBadRequest)
}

func TestHandlePut_Success(t *testing.T) {
	exID := uuid.New()
	updatedName := "Updated"
	h := newTestHandler(
		func(r *mockRepo) {
			r.UpdateFn = func(ctx context.Context, id uuid.UUID, p *Project) error {
				if id == exID && p.Name == updatedName {
					return nil
				}
				return errors.New("unexpected")
			}
		},
		func(r *mockRepo) {
			r.GetByIDFn = func(ctx context.Context, id uuid.UUID) (*Project, error) {
				return &Project{ID: exID, OwnerID: uuid.New(), Name: updatedName, Description: nil, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
			}
		},
	)
	w := httptest.NewRecorder()
	body := Project{OwnerID: uuid.New(), Name: updatedName}
	req := putProjectRequest(exID.String(), body)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusOK)
	var res Project
	if err := json.NewDecoder(w.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.Name != updatedName {
		t.Errorf("expected name %s, got %s", updatedName, res.Name)
	}
}

func TestHandlePut_NotFound(t *testing.T) {
	exID := uuid.New()
	h := newTestHandler(func(r *mockRepo) {
		r.UpdateFn = func(ctx context.Context, id uuid.UUID, p *Project) error {
			return sql.ErrNoRows
		}
	})
	w := httptest.NewRecorder()
	body := Project{OwnerID: uuid.New(), Name: "X"}
	req := putProjectRequest(exID.String(), body)
	safeHandle(t, h.Handle, w, req)
	assertStatus(t, w, http.StatusNotFound)
}
