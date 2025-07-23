package integration_tests

import (
	"fmt"
	"testing"
	"context"
	"os"
	"io"
	"os/exec"
	"net/http"
	"bytes"
	"encoding/json"
	"time"
	"github.com/google/uuid"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/test/containers"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
)

type TestContainers struct {
	Network 			*testcontainers.DockerNetwork
	MongoContainer		testcontainers.Container
	PostgersContainer	testcontainers.Container
	RedisContainer		testcontainers.Container
	ServerContainer		testcontainers.Container
	ServerURL			string
	Cleanup				func()
}

func initTestContainers(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()

	//networkName := "test-net"
	//network, err := testcontainers.GenericNetwork(ctx, testcontainers.GenericNetworkRequest{
	//	NetworkRequest: testcontainers.NetworkRequest{
	//		Name:           networkName,
	//		CheckDuplicate: true,
	//	},
	//})

	net, err := network.New(ctx, 
		network.WithDriver("bridge"),) 
		//network.WithCheckDuplicate())
	if err != nil {
		t.Fatal(err)
	}

	mongoContainer, mongo_uri, err := containers.StartMongoContainer(ctx, net.ID)
	if err != nil {
		t.Fatal(err)
	}

	postgresContainer, connStr, err := containers.StartPostgresContainer(ctx, net.ID)
	if err != nil {
		t.Fatal(err)
	}

	redisContainer, err := containers.StartRedisContainer(ctx, net.ID)
	if err != nil {
		t.Fatal(err)
	}

	serverContainer, err := containers.StartServerContainer(ctx, mongo_uri, connStr, net.ID)
	if err != nil {
		t.Fatal(err)
	}
	
	srvHost, _ := serverContainer.Host(ctx)
	srvPort, _ := serverContainer.MappedPort(ctx, "3000")
	serverURL := fmt.Sprintf("http://%s:%s", srvHost, srvPort.Port())
	
	cleanup := func() {
		_ = mongoContainer.Terminate(ctx)	
		_ = postgresContainer.Terminate(ctx)
		_ = redisContainer.Terminate(ctx)
		_ = serverContainer.Terminate(ctx)
		_ = net.Remove(ctx)
	}

	return &TestContainers{
		Network:			net,
		MongoContainer:		mongoContainer,
		PostgersContainer:	postgresContainer,
		RedisContainer:		redisContainer,
		ServerContainer:	serverContainer,
		ServerURL: 			serverURL,
		Cleanup: 			cleanup,	
	}
}

func TestProjectCreation(t *testing.T) {
	ctx := context.Background()
	
	tc := initTestContainers(ctx, t)
	defer tc.Cleanup()

	reqBody := `{
		"owner_id": "550e8400-e29b-41d4-a716-446655440000",
		"name": "Some Awesome Project",
		"description": "This is a detailed description of my new project."
	}`

	resp, err := http.Post(tc.ServerURL+"/projects", "application/json", bytes.NewBufferString(reqBody))

	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Project creation failed, status: %d, body: %s", resp.StatusCode, string(body))
	}

	_ = resp.Body.Close()
}


func TestStatsEndpointWithEventGenerator(t *testing.T) {
	
	tests := []struct {
		name     			string
		eventCount			int
		expected 			int
		waitForProcessing	int // time in sec between ending of event sending and agregating them with stats endpoint 
		worckersCount		int	
		intervalMs			int // interval between sending requests from event generator in ms
	}{
		{
			name:     	"Stats endpoint test with 0 generated messages",
			eventCount:			0,
			expected: 			0,
			waitForProcessing: 	0,
			worckersCount:		1,
			intervalMs:			10,
		},
		{
			name:     	"Stats endpoint test with 10 generated messages",
			eventCount:			10,
			expected: 			10,
			waitForProcessing: 	2,
			worckersCount:		1,
			intervalMs:			10,
		},
		{
			name:     	"Stats endpoint test with 10000 generated messages",
			eventCount:			10000,
			expected: 			10000,
			waitForProcessing: 	2,
			worckersCount:		3,
			intervalMs:			10,
		},
		{
			name:     	"Stats endpoint test with 100000 generated messages",
			eventCount:			100000,
			expected: 			100000,
			waitForProcessing: 	2,
			worckersCount:		200,
			intervalMs:			10,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			
			tc := initTestContainers(ctx, t)
			defer tc.Cleanup()

			projectID := uuid.New().String()
			
			eventGenCmd := exec.Command("go", "run", "../../cmd/event-generator/main.go", "../../cmd/event-generator/event_generator.go", "--url", tc.ServerURL+"/events", "--projectId", projectID, "--count", fmt.Sprintf("%d", tt.eventCount), "--intervalMs", fmt.Sprintf("%d", tt.intervalMs), "--workers", fmt.Sprintf("%d", tt.worckersCount))
			eventGenCmd.Stdout = os.Stdout
			eventGenCmd.Stderr = os.Stderr
			if err := eventGenCmd.Run(); err != nil {
				t.Fatalf("Event generator failed: %v", err)
			}
			
			statsURL := fmt.Sprintf("%s/stats?project_id=%s", tc.ServerURL, projectID)
			var statsResp models.StatsResponse

			// Wait for events to be processed
			time.Sleep(time.Duration(tt.waitForProcessing) * time.Second)

			resp, err := http.Get(statsURL)
			if err != nil {
				t.Fatalf("Failed to get stats: %v", err)
			}
			
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("Stats endpoint failed, status: %d", resp.StatusCode)
			}
			
			if err := json.NewDecoder(resp.Body).Decode(&statsResp); err != nil {
				t.Fatalf("Failed to decode stats response: %v", err)
			}
			
			if statsResp.Total != tt.expected {
				t.Fatalf("Expected %d events, got %d", tt.eventCount, statsResp.Total)
			}

			_ = resp.Body.Close()
		})
	}
}
