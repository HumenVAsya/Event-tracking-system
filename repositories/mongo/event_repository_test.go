package mongo

import (
	"context"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MockCollection struct {
	mock.Mock
}

func (m *MockCollection) InsertOne(ctx context.Context, doc interface{},
	opts ...options.Lister[options.InsertOneOptions]) (*mongo.InsertOneResult, error) {
	args := m.Called(ctx, doc, opts)
	return args.Get(0).(*mongo.InsertOneResult), args.Error(1)
}

func (m *MockCollection) Find(ctx context.Context, filter interface{},
	opts ...options.Lister[options.FindOptions]) (*mongo.Cursor, error) {
	args := m.Called(ctx, filter, opts)
	return args.Get(0).(*mongo.Cursor), args.Error(1)
}

func (m *MockCollection) DeleteOne(ctx context.Context, filter interface{},
	opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error) {
	args := m.Called(ctx, filter, opts)
	return args.Get(0).(*mongo.DeleteResult), args.Error(1)
}

type MockLogger struct{}

func (l *MockLogger) Info(ctx context.Context, msg string, args ...any)  {}
func (l *MockLogger) Error(ctx context.Context, msg string, args ...any) {}
func (l *MockLogger) Debug(ctx context.Context, msg string, args ...any) {}
func (l *MockLogger) Warn(ctx context.Context, msg string, args ...any)  {}
func (l *MockLogger) With(args ...any) logger.Interface                  { return l }
func (l *MockLogger) WithGroup(name string) logger.Interface             { return l }

func TestInsert(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	event := &domain.Event{}

	mockCol.On("InsertOne", mock.Anything, event, mock.Anything).
		Return(&mongo.InsertOneResult{}, nil)

	ctx := context.Background()
	err := repo.Insert(ctx, event)
	assert.NoError(t, err)
	mockCol.AssertExpectations(t)
}

func TestGetAllError(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	expectedErr := assert.AnError

	mockCol.On("Find", mock.Anything, bson.M{}, mock.Anything).
		Return((*mongo.Cursor)(nil), expectedErr)

	ctx := context.Background()
	events, err := repo.GetAll(ctx, 10, 0)

	assert.Error(t, err)
	assert.Nil(t, events)
	assert.Equal(t, expectedErr, err)
	mockCol.AssertExpectations(t)
}

func TestDelete(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	validID := bson.NewObjectID().Hex()

	mockCol.On("DeleteOne", mock.Anything, mock.Anything, mock.Anything).
		Return(&mongo.DeleteResult{DeletedCount: 1}, nil)

	ctx := context.Background()
	err := repo.Delete(ctx, validID)

	assert.NoError(t, err)
	mockCol.AssertExpectations(t)
}

func TestDeleteInvalidID(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	invalidID := "invalid-id"

	ctx := context.Background()
	err := repo.Delete(ctx, invalidID)

	assert.Error(t, err)
}

func TestDeleteNotFound(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	validID := bson.NewObjectID().Hex()

	mockCol.On("DeleteOne", mock.Anything, mock.Anything, mock.Anything).
		Return(&mongo.DeleteResult{DeletedCount: 0}, nil)

	ctx := context.Background()
	err := repo.Delete(ctx, validID)

	assert.Error(t, err)
	assert.Equal(t, errorResponse.ErrNoDocuments, err)
	mockCol.AssertExpectations(t)
}

func TestDeleteDatabaseError(t *testing.T) {
	mockCol := new(MockCollection)
	mockLog := &MockLogger{}
	repo := &mongoEventRepo{collection: mockCol, logger: mockLog}

	validID := bson.NewObjectID().Hex()
	expectedErr := assert.AnError

	mockCol.On("DeleteOne", mock.Anything, mock.Anything, mock.Anything).
		Return((*mongo.DeleteResult)(nil), expectedErr)

	ctx := context.Background()
	err := repo.Delete(ctx, validID)

	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
	mockCol.AssertExpectations(t)
}
