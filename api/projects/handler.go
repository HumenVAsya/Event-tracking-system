package projects

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
)

type ProjectHandler struct {
	Repo ProjectRepository
}

func NewProjectHandler(repo ProjectRepository) *ProjectHandler {
	return &ProjectHandler{Repo: repo}
}

func (h *ProjectHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cleanedPath := strings.TrimSuffix(r.URL.Path, "/")

	if cleanedPath == "/projects" {
		switch r.Method {
		case http.MethodPost:
			h.handlePost(w, r)
		case http.MethodGet:
			h.handleGet(w, r)
		default:
			h.methodNotAllowed(w)
		}
	} else if strings.HasPrefix(cleanedPath, "/projects/") {
		switch r.Method {
		case http.MethodGet:
			h.handleGetById(w, r)
		case http.MethodPut:
			h.handlePut(w, r)
		default:
			h.methodNotAllowed(w)
		}
	} else {
		h.methodNotAllowed(w)
	}
}

func (h *ProjectHandler) methodNotAllowed(w http.ResponseWriter) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Method not allowed",
	})
}

func (h *ProjectHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	// 1 MB limit for request body
	const maxPayloadSize = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req ProjectInput

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid JSON or payload too large",
		})
		return
	}

	if req.OwnerID == uuid.Nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid owner_id",
		})
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "name of the project is required",
		})
		return
	}

	proj := Project{
		ID:          uuid.New(),
		OwnerID:     req.OwnerID,
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	ctx := r.Context()
	if err := h.Repo.Insert(ctx, &proj); err != nil {
		log.Printf("Error inserting project: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Failed to create the project",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          proj.ID.String(),
		"recorded_at": time.Now(),
	})
}

func (h *ProjectHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ownerIdParam := query.Get("owner_id")
	limitParam := query.Get("limit")
	offsetParam := query.Get("offset")

	const (
		defaultLimit  = 100
		defaultOffset = 0
	)

	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 || limit > 1000 { // as for now, it is hardcoded, should be in the sep file with constants
		limit = defaultLimit
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 || offset > 1000 {
		offset = defaultOffset
	}

	ctx := r.Context()
	var list []*Project

	if ownerIdParam != "" {
		ownerUUID, err := uuid.Parse(ownerIdParam)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Invalid owner_id",
			})
			return
		}

		list, err = h.Repo.GetByOwnerId(ctx, ownerUUID, &utils.Pagination{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			log.Printf("Error fetching projects: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to fetch projects",
			})
			return
		}
	} else {
		list, err = h.Repo.GetAll(ctx, &utils.Pagination{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			log.Printf("Error fetching projects: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to fetch projects",
			})
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func (h *ProjectHandler) handleGetById(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(strings.TrimSuffix(r.URL.Path, "/"), "/projects/")
	projectId, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid project_id",
		})
		return
	}

	ctx := r.Context()
	proj, err := h.Repo.GetByID(ctx, projectId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Project not found",
			})
		} else {
			log.Printf("Error fetching project: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to fetch project",
			})
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(proj)
}

func (h *ProjectHandler) handlePut(w http.ResponseWriter, r *http.Request) {
	projectIdStr := strings.TrimPrefix(r.URL.Path, "/projects/")
	projectId, err := uuid.Parse(projectIdStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid project_id",
		})
		return
	}

	var req ProjectInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid json",
		})
		return
	}

	if req.OwnerID == uuid.Nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid owner_id",
		})
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "name of the project is required",
		})
		return
	}

	updatedProject := &Project{
		OwnerID:     req.OwnerID,
		Name:        req.Name,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}

	ctx := r.Context()

	if err := h.Repo.Update(ctx, projectId, updatedProject); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Project not found",
			})
		} else {
			log.Printf("Error updating project: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to update the project",
			})
		}
		return
	}

	fullProject, err := h.Repo.GetByID(ctx, projectId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Project not found",
			})
		} else {
			log.Printf("Error fetching updated project: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Failed to fetch updated project",
			})
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(fullProject)
}
