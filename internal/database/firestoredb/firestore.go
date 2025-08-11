package firestoredb

import (
	"context"

	"cloud.google.com/go/firestore"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type FireStoreClient struct {
	projectID string
	logger    logger.Interface
}

func NewFireStoreClient(projectID string, logger logger.Interface) *FireStoreClient {
	return &FireStoreClient{projectID: projectID, logger: logger}
}

func (f *FireStoreClient) Create(ctx context.Context) (*firestore.Client, error) {
	client, err := firestore.NewClient(ctx, f.projectID)
	if err != nil {
		f.logger.Error(ctx, "Failed to create Firestore client", "projectID", f.projectID, "error", err)
		return nil, err
	}

	f.logger.Debug(ctx, "Firestore client created successfully", "projectID", f.projectID)
	return client, nil
}
