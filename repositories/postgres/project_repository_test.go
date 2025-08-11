package postgres

import (
	"context"
	"database/sql"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type MockLogger struct{}

func (l *MockLogger) Info(ctx context.Context, msg string, args ...any)  {}
func (l *MockLogger) Error(ctx context.Context, msg string, args ...any) {}
func (l *MockLogger) Debug(ctx context.Context, msg string, args ...any) {}
func (l *MockLogger) Warn(ctx context.Context, msg string, args ...any)  {}
func (l *MockLogger) With(args ...any) logger.Interface                  { return l }
func (l *MockLogger) WithGroup(name string) logger.Interface             { return l }

func TestInsert(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})

	project := &domain.Project{
		ID:        uuid.New(),
		OwnerID:   uuid.New(),
		Name:      "Test Project",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mock.ExpectExec("INSERT INTO projects").
		WithArgs(project.ID, project.OwnerID, project.Name, project.Description, project.CreatedAt, project.UpdatedAt).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.Insert(context.Background(), project)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetByOwnerId(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})
	ownerID := uuid.New()

	pagination := &postgres.Pagination{Limit: 10, Offset: 0}
	createdAt := time.Now()
	updatedAt := time.Now()

	rows := sqlmock.NewRows([]string{"id", "owner_id", "name", "description", "created_at", "updated_at"}).
		AddRow(uuid.New(), ownerID, "Project 1", sql.NullString{String: "desc", Valid: true}, createdAt, updatedAt)

	mock.ExpectQuery("SELECT id, owner_id, name, description").
		WithArgs(ownerID, pagination.Limit, pagination.Offset).
		WillReturnRows(rows)

	projects, err := repo.GetByOwnerId(context.Background(), ownerID, pagination)

	assert.NoError(t, err)
	assert.Len(t, projects, 1)
	assert.Equal(t, "Project 1", projects[0].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetAll(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})
	pagination := &postgres.Pagination{Limit: 5, Offset: 0}
	ownerID := uuid.New()
	createdAt := time.Now()
	updatedAt := time.Now()

	rows := sqlmock.NewRows([]string{"id", "owner_id", "name", "description", "created_at", "updated_at"}).
		AddRow(uuid.New(), ownerID, "Project X", sql.NullString{String: "", Valid: false}, createdAt, updatedAt)

	mock.ExpectQuery("SELECT id, owner_id, name, description").
		WithArgs(pagination.Limit, pagination.Offset).
		WillReturnRows(rows)

	result, err := repo.GetAll(context.Background(), pagination)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Project X", result[0].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})

	projectID := uuid.New()
	project := &domain.Project{
		Name:        "Updated",
		Description: nil,
		UpdatedAt:   time.Now(),
	}

	mock.ExpectExec("UPDATE projects").
		WithArgs(project.Name, project.Description, project.UpdatedAt, projectID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Update(context.Background(), projectID, project)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetByID(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})
	projectID := uuid.New()
	ownerID := uuid.New()
	now := time.Now()

	row := sqlmock.NewRows([]string{"id", "owner_id", "name", "description", "created_at", "updated_at"}).
		AddRow(projectID, ownerID, "GetByID Project", sql.NullString{String: "test desc", Valid: true}, now, now)

	mock.ExpectQuery("SELECT id, owner_id, name, description").
		WithArgs(projectID).
		WillReturnRows(row)

	project, err := repo.GetByID(context.Background(), projectID)

	assert.NoError(t, err)
	assert.Equal(t, "GetByID Project", project.Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExists(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer dbCloseWithCheck(db)

	repo := NewPostgresProjectRepository(db, &MockLogger{})
	projectID := uuid.New()

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM projects WHERE id = \$1\)`).
		WithArgs(projectID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := repo.Exists(context.Background(), projectID)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.NoError(t, mock.ExpectationsWereMet())

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM projects WHERE id = \$1\)`).
		WithArgs(projectID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	exists, err = repo.Exists(context.Background(), projectID)
	assert.NoError(t, err)
	assert.False(t, exists)
	assert.NoError(t, mock.ExpectationsWereMet())

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM projects WHERE id = \$1\)`).
		WithArgs(projectID).
		WillReturnError(sql.ErrConnDone)

	exists, err = repo.Exists(context.Background(), projectID)
	assert.Error(t, err)
	assert.False(t, exists)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func dbCloseWithCheck(db *sql.DB) func() {
	return func() {
		if err := db.Close(); err != nil {
			panic("Failed to close database connection: " + err.Error())
		}
	}
}
