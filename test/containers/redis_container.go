package containers

import (
    "context"

    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func StartRedisContainer(ctx context.Context, networkName string) (testcontainers.Container, error) {
    req := testcontainers.ContainerRequest{
        Image:        "redis:7.0-alpine",
        ExposedPorts: []string{"6379/tcp"},
        WaitingFor:   wait.ForListeningPort("6379/tcp"),
        Networks:     []string{networkName},
    }

    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        return nil, err
    }

    return container, nil
}
