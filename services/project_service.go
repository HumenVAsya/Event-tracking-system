package services

import (
	"context"
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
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
	CreateProject(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error)
	GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*dto.ProjectResponse, error)
	GetProjectById(ctx context.Context, id string) (*dto.ProjectResponse, error)
	UpdateProject(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error)
}

type projectService struct {
	projectRepo postgresRepo.ProjectRepository
	log         logger.Interface
}

func NewProjectService(repo postgresRepo.ProjectRepository, log logger.Interface) ProjectService {
	return &projectService{
		projectRepo: repo,
		log:         log,
	}
}

func (s *projectService) CreateProject(ctx context.Context, req dto.ProjectRequest) (*dto.ProjectCreateResponse, error) {
	proj := mappers.MapProjectRequestToDomainProject(&req)

	proj.ID = uuid.New()
	proj.CreatedAt = time.Now()

	if err := s.projectRepo.Insert(ctx, proj); err != nil {
		s.log.Error(ctx, "error inserting new project", "err", err)
		return nil, errors.New("failed to create the project")
	}

	response := mappers.MapDomainProjectToProjectCreateResponse(proj)
	s.log.Debug(ctx, "created new project", "id", proj.ID)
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
			s.log.Error(ctx, "invalid owner_id", "err", err)
			return nil, errors.New("invalid owner_id")
		}
		projects, _ = s.projectRepo.GetByOwnerId(ctx, uuidVal, pag)
	} else {
		projects, err = s.projectRepo.GetAll(ctx, pag)
		if err != nil {
			s.log.Error(ctx, "error fetching projects", "err", err)
			return nil, err
		}
	}
	s.log.Debug(ctx, "fetched projects", "count", len(projects))
	return mappers.MapDomainProjectsToProjectResponses(projects), nil
}

func (s *projectService) GetProjectById(ctx context.Context, id string) (*dto.ProjectResponse, error) {
	uuidVal, err := uuid.Parse(id)
	if err != nil {
		s.log.Error(ctx, "invalid project_id", "err", err)
		return nil, errors.New("invalid project_id")
	}
	project, err := s.projectRepo.GetByID(ctx, uuidVal)
	if err != nil {
		if errors.Is(err, errorModel.ErrProjectNotFound) {
			s.log.Error(ctx, "project not found", "id", id)
			return nil, errors.New("project not found")
		}
		return nil, err
	}
	s.log.Debug(ctx, "fetched project", "id", id)
	return mappers.MapDomainProjectToProjectResponse(project), nil
}

func (s *projectService) UpdateProject(ctx context.Context, id string, body io.Reader) (*dto.ProjectResponse, error) {
	projectId, err := uuid.Parse(id)
	if err != nil {
		s.log.Error(ctx, "invalid project_id", "err", err)
		return nil, errors.New("invalid project_id")
	}
	var req dto.ProjectRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		s.log.Error(ctx, "error decoding request body", "err", err)
		return nil, errors.New("invalid json")
	}
	if req.OwnerID == uuid.Nil {
		s.log.Error(ctx, "invalid owner_id", "owner_id", req.OwnerID)
		return nil, errors.New("invalid owner_id")
	}
	if strings.TrimSpace(req.Name) == "" {
		s.log.Error(ctx, "project name is required")
		return nil, errors.New("name of the project is required")
	}
	updated := mappers.MapProjectRequestToDomainProject(&req)
	if err := s.projectRepo.Update(ctx, projectId, updated); err != nil {
		s.log.Error(ctx, "error updating project", "err", err)
		return nil, err
	}
	response, err := s.projectRepo.GetByID(ctx, projectId)
	s.log.Debug(ctx, "updated project", "id", projectId)
	return mappers.MapDomainProjectToProjectResponse(response), err
}
