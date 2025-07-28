package constants

const (
	MaxPayloadSize       = 1 << 20
	EventsCollectionName = "events"
	ServerPort           = ":3000"
	Postgres             = "postgres"
	RedisPort			 = ":6379"
	RedisHost			 = "reids"

	InternalServerError   = "Internal Server Error"
	InvalidRequestError   = "Invalid Request"
	ValidationError       = "Validation Error"
	NotFoundError         = "Not Found"
	BadRequestError       = "Bad Request"
	MethodNotAllowedError = "Method Not Allowed"
)
