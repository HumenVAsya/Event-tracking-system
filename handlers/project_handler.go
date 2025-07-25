package handlers

import (
	"encoding/json"
	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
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

func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	const maxPayloadSize = constants.MaxPayloadSize
	r.Body = http.MaxBytesReader(w, r.Body, maxPayloadSize)

	var req dto.ProjectRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		log.Printf("Decode error: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid JSON or payload too large", err.Error())
		return
	}
	if req.OwnerID == uuid.Nil {
		log.Println("Owner ID cannot be empty")
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid owner_id", "Owner ID cannot be empty")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		log.Println("Project name is required")
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid project name", "Project name is required")
		return
	}

	response, err := h.service.CreateProject(r.Context(), req)
	if err != nil {
		log.Printf("Create error: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid project data", err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}

func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	ownerIdParam := query.Get("owner_id")
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))

	projects, err := h.service.GetProjects(r.Context(), ownerIdParam, limit, offset)
	if err != nil {
		log.Printf("Fetch error: %v", err)
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Failed to fetch projects", err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(projects); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InvalidRequestError, "Failed to encode response")
		return
	}
}

func (h *ProjectHandler) GetProjectById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	project, err := h.service.GetProjectById(r.Context(), id)
	if err != nil {
		log.Printf("GetById error: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, "Failed to fetch project", err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(project); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}

func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	project, err := h.service.UpdateProject(r.Context(), id, r.Body)
	if err != nil {
		log.Printf("Update error: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, "Failed to update project", err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(project); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, constants.InternalServerError, "Failed to encode response")
		return
	}
}
