package containers

import (
    "context"
    "time"

    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func StartServerContainer(ctx context.Context, mongoURI string, postgresConnStr string, networkName string) (testcontainers.Container, error) {
    req := testcontainers.ContainerRequest{
        FromDockerfile: testcontainers.FromDockerfile{
            Context:    "../../.",
            Dockerfile: "Dockerfile",
        },
        ExposedPorts: []string{"3000/tcp"},
        Env: map[string]string{
            "MONGODB_URI": mongoURI,
            "PG_CONN_STRING": postgresConnStr,
        },
        WaitingFor:   wait.ForLog("Server is running on http://localhost:3000").WithStartupTimeout(30 * time.Second),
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
