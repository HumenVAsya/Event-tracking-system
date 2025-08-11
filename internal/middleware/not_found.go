package middleware

import (
	"net/http"

	errorModel "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
)

type responseWriterInterceptor struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriterInterceptor) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

type NotFoundMiddleware struct {
	next http.Handler
}

func NewNotFoundMiddleware(handler http.Handler) *NotFoundMiddleware {
    return &NotFoundMiddleware{next: handler}
}

func (m *NotFoundMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	interceptor := &responseWriterInterceptor{ResponseWriter: w, statusCode: http.StatusOK}

	m.next.ServeHTTP(interceptor, r)

	switch interceptor.statusCode {
	case http.StatusNotFound:
		errorModel.WriteError(w, r, http.StatusNotFound, "The requested resource was not found", "")
	case http.StatusMethodNotAllowed:
		errorModel.WriteError(w, r, http.StatusMethodNotAllowed, "Method is not allowed for the requested resource", "")
	}
}
