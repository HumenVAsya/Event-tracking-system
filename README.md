# Event Tracking System by gopher-inc

## Start Go Server with MongoDB and PostgreSQL

Use the following command to build and start all services defined in `docker-compose.yml`, including the Go server, MongoDB, and PostgreSQL:

```bash
sudo docker compose up --build
```

## Rebuild and Restart the Application

Use the following command to stop and remove all containers, volumes, and orphans, rebuild the `app` service without cache, and start the application:

**! This command is necessary when you make some changes to init.sql**

```bash
sudo docker compose down --volumes --remove-orphans \
&& sudo docker compose build --no-cache app \
&& sudo docker compose up
```

## Run Firestore Locally (Development Purposes Only)

To run Firestore locally for development purposes, you can use the Firestore emulator. Make sure you have the Google Cloud SDK installed and configured. You can follow the instructions here:
https://cloud.google.com/firestore/native/docs/emulator

## Environment Variables

The application uses the following environment variables:

### Local Development (.env file)

```
ENV=local
SERVER_ADDRESS=:3000
LOG_LEVEL=info
PG_CONN_STRING=postgres://user:password@localhost:5432/event_tracking_system?sslmode=disable
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=event_tracking_system
FIRESTORE_EMULATOR_HOST=127.0.0.1:8886
FIRESTORE_PROJECT_ID=my-test-project
REDIS_PASSWORD=
```

### Production (Cloud Run)

The following environment variables are automatically configured in Cloud Run:

- `ENV=production`
- `SERVER_ADDRESS=:3000`
- `LOG_LEVEL=info`
- `PG_CONN_STRING` - PostgreSQL connection string
- `MONGODB_URI` - MongoDB connection URI
- `MONGODB_DATABASE=event_tracking_system`
- `FIRESTORE_PROJECT_ID` - Google Cloud Project ID
- `REDIS_PASSWORD` - Redis password
- `GOOGLE_CLOUD_PROJECT` - Google Cloud Project ID
- `PUBSUB_TOPIC` - Pub/Sub topic name

For local Firestore development, add environment variable `FIRESTORE_EMULATOR_HOST` to your `.env` file:

```
FIRESTORE_EMULATOR_HOST=127.0.0.1:8886
```

To start the Firestore emulator, use the following command:

```bash
gcloud emulators firestore start --host-port=127.0.0.1:8886
```

> **⚠️ Troubleshooting Tip:**  
> If you encounter any issues, try changing the port to one that is not currently in use.

## Event generator

Use the following command to run cli event generator:

```
go run cmd/event-generator/main.go cmd/event-generator/event_generator.go \
  --url http://localhost:3000/events \
  --projectId a1b2c3d4-e5f6-7890-1234-567890abcdef \
  --count 10000 \
  --intervalMs 10 \
  --workers 3
```

## Integration tests

Use the following command to run integration tests in verbose mode

```
go test -v ./internal/testcontainers/
```

## curl http request templates

```
curl -X POST http://localhost:3000/projects \
  -d '{
    "owner_id": "a1b2c3d4-e5f6-7890-1234-567890abcdef",
    "name": "Some Awesome Project",
    "description": "This is a detailed description of my new project."
  }'

curl -X GET http://localhost:3000/projects \
  -d '{
    "owner_id": "a1b2c3d4-e5f6-7890-1234-567890abcdef"
  }'

 curl -X PUT http://localhost:3000/projects/{project_id} \
   -d '{
    "owner_id": "a1b2c3d4-e5f6-7890-1234-567890abcdef",
    "name": "Some Awesome Project",
    "description": "This is a detailed description of my new project."
  }'

curl -X POST http://localhost:3000/events \
  -d '{
    "event_name": "click",
    "timestamp": "2025-07-13T15:04:05Z",
    "project_id": "project-123",
    "properties": {
      "user_id": "user-456",
      "source": "landing_page",
      "plan": "premium"
    }
  }'

curl -X DELETE http://localhost:3000/events/{event_id}

curl -X GET http://localhost:3000/events

curl -X GET http://localhost:3000/stats?project_id={project_id}

curl -X GET http://localhost:3000/stats?project_id={project_id}&from={from_timestamp}&to={to_timestamp}

```
