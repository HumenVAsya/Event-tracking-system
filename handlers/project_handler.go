package handlers

import (
	"encoding/json"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"log"
	"net/http"
	"strconv"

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

	response, err := h.service.CreateProject(r.Context(), r.Body)
	if err != nil {
		log.Printf("Create error: %v", err)
		errorModel.WriteError(w, r, http.StatusBadRequest, "Invalid project data", err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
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
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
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
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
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
		errorModel.WriteError(w, r, http.StatusInternalServerError, "Internal Server Error", "Failed to encode response")
		return
	}
}
