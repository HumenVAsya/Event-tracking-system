package repositories

import (
	"context"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
)

type StatsRepository interface {
	GetEventsByProjectID(ctx context.Context, projectID string) ([]*models.Event, error)
	GetEventsWithFilters(ctx context.Context, projectID string, startTime, endTime *time.Time, eventName string) ([]*models.Event, error)
}
