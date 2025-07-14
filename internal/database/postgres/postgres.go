package database

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/utils"
)

type PostgresProjectRepository struct {
	db *sql.DB
}

func NewPostgresProjectRepository(db *sql.DB) *PostgresProjectRepository {
	return &PostgresProjectRepository{db: db}
}

func (r *PostgresProjectRepository) GetByOwnerId(ctx context.Context, ownerId uuid.UUID, p *utils.Pagination) ([]*projects.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, ownerId, p.Limit, p.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projectList []*projects.Project
	for rows.Next() {
		var project projects.Project
		var description sql.NullString
		err := rows.Scan(&project.ID, &project.OwnerID, &project.Name, &description, &project.CreatedAt, &project.UpdatedAt)
		if err != nil {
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
		return nil, err
	}

	return projectList, nil
}

func (r *PostgresProjectRepository) Insert(ctx context.Context, p *projects.Project) error {
	query := `
		INSERT INTO projects (id, owner_id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query, p.ID, p.OwnerID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PostgresProjectRepository) Update(ctx context.Context, projectId uuid.UUID, p *projects.Project) error {
	query := `
		UPDATE projects
		SET name = $1, description = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query, p.Name, p.Description, p.UpdatedAt, projectId)
	return err
}

func (r *PostgresProjectRepository) GetAll(ctx context.Context, p *utils.Pagination) ([]*projects.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, p.Limit, p.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projectList []*projects.Project
	for rows.Next() {
		var project projects.Project
		var description sql.NullString
		if err := rows.Scan(
			&project.ID,
			&project.OwnerID,
			&project.Name,
			&description,
			&project.CreatedAt,
			&project.UpdatedAt,
		); err != nil {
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
		return nil, err
	}

	return projectList, nil
}

func (r *PostgresProjectRepository) GetByID(ctx context.Context, projectId uuid.UUID) (*projects.Project, error) {
	query := `
		SELECT id, owner_id, name, description, created_at, updated_at
		FROM projects
		WHERE id = $1
	`

	row := r.db.QueryRowContext(ctx, query, projectId)

	var p projects.Project
	var description sql.NullString

	if err := row.Scan(
		&p.ID,
		&p.OwnerID,
		&p.Name,
		&description,
		&p.CreatedAt,
		&p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if description.Valid {
		p.Description = &description.String
	}
	return &p, nil
}
