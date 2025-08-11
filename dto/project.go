package dto

import (
	"github.com/google/uuid"
	"time"
)

type ProjectRequest struct {
	OwnerID     uuid.UUID `json:"owner_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
}

type ProjectCreateResponse struct {
	ID         string    `json:"id"`
	RecordedAt time.Time `json:"recorded_at"`
}

type ProjectResponse struct {
	ID          uuid.UUID `json:"id"`
	OwnerID     uuid.UUID `json:"owner_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
