package containers

import (
    "context"
    "time"
    
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func StartMongoContainer(ctx context.Context, networkName string) (testcontainers.Container, string, error) {
    req := testcontainers.ContainerRequest{
        Name:         "mongodb_test",
        Image:        "mongo:7",
        ExposedPorts: []string{"27017/tcp"},
        WaitingFor:   wait.ForListeningPort("27017/tcp").WithStartupTimeout(30 * time.Second),
        Networks:     []string{networkName},
    }
    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        return nil, "", err
    }

    mongo_uri := "mongodb://mongodb_test:27017"

    return container, mongo_uri, nil
}
