package core_http_middleware

import (
	"net/http"
	"time"

	core_logger "github.com/Band1t-12/Todoapp/internal/core/logger"
	core_http_response "github.com/Band1t-12/Todoapp/internal/core/transport/http/response"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const requestIDHeader = "X-Request-ID"

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)
			if requestID == "" {
				requestID = uuid.NewString()
			}

			r.Header.Set(requestIDHeader, requestID)
			rw.Header().Set(requestIDHeader, requestID)

			next.ServeHTTP(rw, r)
		})
	}
}

func Logger(logger *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)

			log := logger.With(
				zap.String("requestID", requestID),
				zap.String("url", r.URL.String()),
			)

			ctx := core_logger.ToContext(r.Context(), log)

			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseWriter := core_http_response.NewResponseWriter(rw)

			before := time.Now()
			logger.Debug(
				"Incoming HTTP request",
				zap.String("http method", r.Method),
				zap.Time("time", before.UTC()),
			)

			next.ServeHTTP(responseWriter, r)

			logger.Debug(
				"Done HTTP request",
				zap.Int("status code", responseWriter.GetStatusCode()),
				zap.Duration("latency", time.Now().Sub(before)),
			)
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(p, "During handle HTTP request got unexpected panic")
				}
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
