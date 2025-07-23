package containers

import (
    "context"
	"time"
    
    "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func StartPostgresContainer(ctx context.Context, networkName string) (testcontainers.Container, string, error) {
	req := testcontainers.ContainerRequest{
        Name:         "postgres_test",
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "testdb",
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
		},
		Files: []testcontainers.ContainerFile{
			{
				HostFilePath:      "../../init-db/init.sql",
				ContainerFilePath: "/docker-entrypoint-initdb.d/init_db.sql",
				FileMode:          0644,
			},
		},
        Networks:     []string{networkName},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, "", err
	}

	connStr := "host=postgres_test port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"

	return container, connStr, nil
}
