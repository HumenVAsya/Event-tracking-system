package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

type ProjectHandler struct {
	service services.ProjectService
}

func NewProjectHandler(service services.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

func (h *ProjectHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cleanedPath := strings.TrimSuffix(r.URL.Path, "/")

	if cleanedPath == "/projects" {
		switch r.Method {
		case http.MethodPost:
			h.CreateProject(w, r)
		case http.MethodGet:
			h.GetProjects(w, r)
		default:
			h.methodNotAllowed(w)
		}
	} else if strings.HasPrefix(cleanedPath, "/projects/") {
		switch r.Method {
		case http.MethodGet:
			h.GetProjectById(w, r)
		case http.MethodPut:
			h.UpdateProject(w, r)
		default:
			h.methodNotAllowed(w)
		}
	} else {
		h.methodNotAllowed(w)
	}
}

func (h *ProjectHandler) methodNotAllowed(w http.ResponseWriter) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	err := json.NewEncoder(w).Encode(map[string]string{"message": "Method not allowed"})
	checkFailedEncode(w, err)
}

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	const maxPayloadSize = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)
	response, err := h.service.CreateProject(r.Context(), r.Body)
	if err != nil {
		log.Printf("Create error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		checkFailedEncode(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(response)
	checkFailedEncode(w, err)
}

func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ownerIdParam := query.Get("owner_id")
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))
	projects, err := h.service.GetProjects(r.Context(), ownerIdParam, limit, offset)
	if err != nil {
		log.Printf("Fetch error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		err := json.NewEncoder(w).Encode(map[string]string{"message": "Failed to fetch projects"})
		checkFailedEncode(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(projects)
	checkFailedEncode(w, err)
}

func (h *ProjectHandler) GetProjectById(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(strings.TrimSuffix(r.URL.Path, "/"), "/projects/")
	project, err := h.service.GetProjectById(r.Context(), id)
	if err != nil {
		log.Printf("GetById error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		checkFailedEncode(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(project)
	checkFailedEncode(w, err)
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/projects/")
	project, err := h.service.UpdateProject(r.Context(), id, r.Body)
	if err != nil {
		log.Printf("Update error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		checkFailedEncode(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(project)
	checkFailedEncode(w, err)
}
