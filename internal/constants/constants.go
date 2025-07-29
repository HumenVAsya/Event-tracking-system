package constants

const (
	MaxPayloadSize       = 1 << 20
	EventsCollectionName = "events"
	ServerPort           = ":3000"
	Postgres             = "postgres"
	RedisPort			 = ":6379"
	RedisHost			 = "redis"
	DefaultLimit          = 100
	MaxLimit              = 1000
	DefaultOffset         = 0
	MaxOffset             = 10000
	InternalServerError   = "Internal Server Error"
	InvalidRequestError   = "Invalid Request"
	ValidationError       = "Validation Error"
	NotFoundError         = "Not Found"
	BadRequestError       = "Bad Request"
	MethodNotAllowedError = "Method Not Allowed"
	DefaultFirestoreEmulatorHost = "127.0.0.1:8886"
	DefaultFirestoreProjectID = "my-test-project"
)
