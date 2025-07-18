package repositories

import (
	"context"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
)

type EventRepository interface {
	Insert(ctx context.Context, event *models.Event) error
	GetAll(ctx context.Context) ([]*models.Event, error)
	Delete(ctx context.Context, id string) error
}

