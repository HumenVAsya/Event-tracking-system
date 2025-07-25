package services

import (
	"context"
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	postgresRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
)

type ProjectService interface {
	CreateProject(ctx context.Context, body io.Reader) (*dto.ProjectCreateResponse, error)
	GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error)
	GetProjectById(ctx context.Context, id string) (*dto.ProjectResponse, error)
	UpdateProject(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error)
}

type projectService struct {
	projectRepo postgresRepo.ProjectRepository
}

func NewProjectService(repo postgresRepo.ProjectRepository) ProjectService {
	return &projectService{projectRepo: repo}
}

func (s *projectService) CreateProject(ctx context.Context, body io.Reader) (*dto.ProjectCreateResponse, error) {
	var req dto.ProjectRequest
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return nil, errors.New("invalid JSON or payload too large")
	}
	if req.OwnerID == uuid.Nil {
		return nil, errors.New("invalid owner_id")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name of the project is required")
	}
	proj := domain.Project{
		ID:          uuid.New(),
		OwnerID:     req.OwnerID,
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.projectRepo.Insert(ctx, &proj); err != nil {
		return nil, errors.New("failed to create the project")
	}

	response := mappers.MapDomainProjectToProjectCreateResponse(&proj)
	return response, nil
}

func (s *projectService) GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error) {
	const (
		defaultLimit  = 100
		defaultOffset = 0
	)
	if limit <= 0 || limit > 1000 {
		limit = defaultLimit
	}
	if offset < 0 || offset > 1000 {
		offset = defaultOffset
	}
	pag := &postgres.Pagination{Limit: limit, Offset: offset}

	var (
		projects []*domain.Project
		err      error
	)

	if ownerId != "" {
		uuidVal, err := uuid.Parse(ownerId)
		if err != nil {
			return nil, errors.New("invalid owner_id")
		}
		projects, err = s.projectRepo.GetByOwnerId(ctx, uuidVal, pag)
	} else {
		projects, err = s.projectRepo.GetAll(ctx, pag)
		if err != nil {
			return nil, err
		}
	}
	return mappers.MapDomainProjectsToProjectResponses(projects), nil
}

func (s *projectService) GetProjectById(ctx context.Context, id string) (*dto.ProjectResponse, error) {
	uuidVal, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid project_id")
	}
	project, err := s.projectRepo.GetByID(ctx, uuidVal)
	if err != nil {
		if errors.Is(err, errorModel.ErrProjectNotFound) {
			return nil, errors.New("project not found")
		}
		return nil, err
	}
	return mappers.MapDomainProjectToProjectResponse(project), nil
}

func (s *projectService) UpdateProject(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error) {
	projectId, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid project_id")
	}
	var req dto.ProjectRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return nil, errors.New("invalid json")
	}
	if req.OwnerID == uuid.Nil {
		return nil, errors.New("invalid owner_id")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name of the project is required")
	}
	updated := mappers.MapProjectRequestToDomainProject(&req)
	if err := s.projectRepo.Update(ctx, projectId, updated); err != nil {
		return nil, err
	}
	response, err := s.projectRepo.GetByID(ctx, projectId)
	return mappers.MapDomainProjectToProjectResponse(response), err
}
