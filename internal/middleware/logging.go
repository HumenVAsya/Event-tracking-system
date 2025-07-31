package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type contextKey string

const RequestIDKey contextKey = "requestID"

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

func LoggingMiddleware(log logger.Interface) func(next http.Handler) http.Handler {
	httpLogger := log.WithGroup("http")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = uuid.New().String()
			}

			w.Header().Set("X-Request-ID", requestID)

			ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
			r = r.WithContext(ctx)

			rw := &responseWriter{
				ResponseWriter: w,
				statusCode:     200,
			}

			next.ServeHTTP(rw, r)

			duration := time.Since(start)

			httpLogger.Info(ctx,
				"HTTP Request",
				slog.String("method", r.Method).String(),
				slog.String("path", r.URL.Path).String(),
				slog.String("query", r.URL.RawQuery).String(),
				slog.Int("status", rw.statusCode).String(),
				slog.Int("size", rw.size).String(),
				slog.Duration("duration", duration).String(),
				slog.String("user_agent", r.UserAgent()).String(),
				slog.String("remote_addr", r.RemoteAddr).String(),
			)
		})
	}
}
