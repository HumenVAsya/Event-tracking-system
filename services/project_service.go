package services

import (
	"context"
	"encoding/json"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"io"
	"strings"
	"time"

	postgresRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
)

type ProjectService interface {
	CreateProject(ctx context.Context, body io.Reader) (*models.ProjectCreateResponse, error)
	GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error)
	GetProjectById(ctx context.Context, id string) (*models.Project, error)
	UpdateProject(ctx context.Context, id string, body io.Reader) (*models.Project, error)
}

type projectService struct {
	projectRepo postgresRepo.ProjectRepository
}

func NewProjectService(repo postgresRepo.ProjectRepository) ProjectService {
	return &projectService{projectRepo: repo}
}

func (s *projectService) CreateProject(ctx context.Context, body io.Reader) (*models.ProjectCreateResponse, error) {
	var req models.ProjectInput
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
	proj := models.Project{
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
	return &models.ProjectCreateResponse{
		ID:         proj.ID.String(),
		RecordedAt: proj.CreatedAt,
	}, nil
}

func (s *projectService) GetProjects(ctx context.Context, ownerId string, limit, offset int) ([]*models.Project, error) {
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
	if ownerId != "" {
		uuidVal, err := uuid.Parse(ownerId)
		if err != nil {
			return nil, errors.New("invalid owner_id")
		}
		return s.projectRepo.GetByOwnerId(ctx, uuidVal, pag)
	}
	return s.projectRepo.GetAll(ctx, pag)
}

func (s *projectService) GetProjectById(ctx context.Context, id string) (*models.Project, error) {
	uuidVal, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid project_id")
	}
	project, err := s.projectRepo.GetByID(ctx, uuidVal)
	if err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) UpdateProject(ctx context.Context, id string, body io.Reader) (*models.Project, error) {
	projectId, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid project_id")
	}
	var req models.ProjectInput
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return nil, errors.New("invalid json")
	}
	if req.OwnerID == uuid.Nil {
		return nil, errors.New("invalid owner_id")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name of the project is required")
	}
	updated := &models.Project{
		OwnerID:     req.OwnerID,
		Name:        req.Name,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}
	if err := s.projectRepo.Update(ctx, projectId, updated); err != nil {
		return nil, err
	}
	return s.projectRepo.GetByID(ctx, projectId)
}
