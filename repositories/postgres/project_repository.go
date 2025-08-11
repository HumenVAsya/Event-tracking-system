package postgres

import (
	"context"
	"database/sql"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"log"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type ProjectRepository interface {
	GetAll(ctx context.Context, p *postgres.Pagination) ([]*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByOwnerId(ctx context.Context, ownerId uuid.UUID, p *postgres.Pagination) ([]*domain.Project, error)
	Insert(ctx context.Context, p *domain.Project) error
	Update(ctx context.Context, projectId uuid.UUID, p *domain.Project) error
	Exists(ctx context.Context, projectId uuid.UUID) (bool, error)
}

type PostgresProjectRepository struct {
	db     *sql.DB
	logger logger.Interface
}

func NewPostgresProjectRepository(db *sql.DB, l logger.Interface) *PostgresProjectRepository {
	return &PostgresProjectRepository{
		db:     db,
		logger: l,
	}
}

func (r *PostgresProjectRepository) GetByOwnerId(ctx context.Context, ownerId uuid.UUID, p *postgres.Pagination) ([]*domain.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, ownerId, p.Limit, p.Offset)
	if err != nil {
		r.logger.Error(ctx, "failed to query projects by owner ID",
			"error", err, "ownerID", ownerId, "limit", p.Limit, "offset", p.Offset)
		return nil, err
	}
	defer closeRows(rows)

	var projectList []*domain.Project
	for rows.Next() {
		var project domain.Project
		var description sql.NullString
		err := rows.Scan(&project.ID, &project.OwnerID, &project.Name, &description, &project.CreatedAt, &project.UpdatedAt)
		if err != nil {
			r.logger.Error(ctx, "failed to scan project row",
				"error", err, "ownerID", ownerId, "limit", p.Limit, "offset", p.Offset)
			return nil, err
		}
		if description.Valid {
			project.Description = &description.String
		} else {
			r.logger.Warn(ctx, "project description is null", "projectID", project.ID)
			project.Description = nil
		}
		projectList = append(projectList, &project)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error(ctx, "row iteration error in GetByOwnerId", "error", err, "ownerID", ownerId)
		return nil, err
	}

	r.logger.Debug(ctx, "fetched projects by owner ID", "ownerID", ownerId, "count", len(projectList), "limit", p.Limit, "offset", p.Offset)

	return projectList, nil
}

func (r *PostgresProjectRepository) Insert(ctx context.Context, p *domain.Project) error {
	query := `
		INSERT INTO projects (id, owner_id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query, p.ID, p.OwnerID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		r.logger.Error(ctx, "failed to insert project", "error", err, "projectID", p.ID)
	} else {
		r.logger.Debug(ctx, "project inserted", "projectID", p.ID)
	}

	r.logger.Debug(ctx, "project inserted", "projectID", p.ID)

	return err
}

func (r *PostgresProjectRepository) Update(ctx context.Context, projectId uuid.UUID, p *domain.Project) error {
	query := `
		UPDATE projects
		SET name = $1, description = $2, updated_at = $3
		WHERE id = $4
	`

	res, err := r.db.ExecContext(ctx, query, p.Name, p.Description, p.UpdatedAt, projectId)
	if err != nil {
		r.logger.Error(ctx, "failed to update project", "error", err, "projectID", projectId)
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		r.logger.Warn(ctx, "no project updated", "projectID", projectId)
	} else {
		r.logger.Debug(ctx, "project updated", "projectID", projectId, "rowsAffected", rowsAffected)
	}

	return nil
}

func (r *PostgresProjectRepository) GetAll(ctx context.Context, p *postgres.Pagination) ([]*domain.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, p.Limit, p.Offset)
	if err != nil {
		r.logger.Error(ctx, "failed to query all projects", "error", err, "limit", p.Limit, "offset", p.Offset)
		return nil, err
	}
	defer closeRows(rows)

	var projectList []*domain.Project
	for rows.Next() {
		var project domain.Project
		var description sql.NullString
		if err := rows.Scan(
			&project.ID,
			&project.OwnerID,
			&project.Name,
			&description,
			&project.CreatedAt,
			&project.UpdatedAt,
		); err != nil {
			r.logger.Error(ctx, "failed to scan project row", "error", err)
			return nil, err
		}

		if description.Valid {
			project.Description = &description.String
		} else {
			project.Description = nil
		}
		projectList = append(projectList, &project)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error(ctx, "row iteration error in GetAll", "error", err)
		return nil, err
	}

	r.logger.Debug(ctx, "fetched projects", "count", len(projectList), "limit", p.Limit, "offset", p.Offset)

	return projectList, nil
}

func (r *PostgresProjectRepository) GetByID(ctx context.Context, projectId uuid.UUID) (*domain.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		WHERE id = $1
	`

	row := r.db.QueryRowContext(ctx, query, projectId)

	var p domain.Project
	var description sql.NullString

	if err := row.Scan(
		&p.ID,
		&p.OwnerID,
		&p.Name,
		&description,
		&p.CreatedAt,
		&p.UpdatedAt,
	); err != nil {
		r.logger.Warn(ctx, "project not found", "projectID", projectId, "error", err)
		return nil, errorResponse.ErrProjectNotFound
	}
	if description.Valid {
		p.Description = &description.String
	}

	r.logger.Debug(ctx, "project fetched", "projectID", projectId)
	return &p, nil
}

func closeRows(rows *sql.Rows) {
	if err := rows.Close(); err != nil {
		// Log the error but do not return it, as this is a cleanup function
		log.Printf("Failed to close rows: %v", err)
	}
}

// Exists function to check if a project exists by ID
func (r *PostgresProjectRepository) Exists(ctx context.Context, projectId uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, projectId).Scan(&exists)
	if err != nil {
		r.logger.Error(ctx, "failed to check if project exists", "error", err, "projectID", projectId)
		return false, err
	}
	return exists, nil
}
