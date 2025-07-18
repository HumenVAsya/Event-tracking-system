package repositories

import (
	"context"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
)

type ProjectRepository interface {
	GetAll(ctx context.Context, p *utils.Pagination) ([]*models.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Project, error)
	GetByOwnerId(ctx context.Context, ownerId uuid.UUID, p *utils.Pagination) ([]*models.Project, error)
	Insert(ctx context.Context, p *models.Project) error
	Update(ctx context.Context, projectId uuid.UUID, p *models.Project) error
}
