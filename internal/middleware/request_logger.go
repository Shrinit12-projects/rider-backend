package middleware

import (
	"bytes"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/shrinit12-projects/rider-backend/internal/requestctx"
	"go.uber.org/zap"
)

const maxLoggedErrorBody = 1024

// RequestLogger logs each completed API request and captures response details
// for error statuses. It deliberately does not log request bodies or headers.
func RequestLogger(logger *zap.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		wrapped := &loggingResponseWriter{ResponseWriter: w}
		ctx, identity := requestctx.WithIdentityState(r.Context())
		r = r.WithContext(ctx)

		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("HTTP handler panic",
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.Any("panic", recovered),
					zap.ByteString("stack", debug.Stack()),
				)
				if !wrapped.wroteHeader {
					http.Error(wrapped, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}

			status := wrapped.status
			if status == 0 {
				status = http.StatusOK
			}
			fields := []zap.Field{
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.Int("status", status),
				zap.Duration("duration", time.Since(started)),
				zap.Int("response_bytes", wrapped.responseBytes),
			}
			if identity.UserID != "" {
				fields = append(fields,
					zap.String("user_id", identity.UserID),
					zap.String("rider_id", identity.RiderID),
				)
			}
			if status >= http.StatusInternalServerError {
				fields = append(fields, zap.String("error_response", wrapped.errorBody()))
				logger.Error("HTTP request failed", fields...)
			} else if status >= http.StatusBadRequest {
				fields = append(fields, zap.String("error_response", wrapped.errorBody()))
				logger.Warn("HTTP request returned client error", fields...)
			} else {
				logger.Info("HTTP request completed", fields...)
			}
		}()

		next.ServeHTTP(wrapped, r)
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status        int
	wroteHeader   bool
	responseBytes int
	errorPreview  bytes.Buffer
}

func (w *loggingResponseWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggingResponseWriter) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	w.responseBytes += len(body)
	if w.status >= http.StatusBadRequest && w.errorPreview.Len() < maxLoggedErrorBody {
		remaining := maxLoggedErrorBody - w.errorPreview.Len()
		if remaining > len(body) {
			remaining = len(body)
		}
		_, _ = w.errorPreview.Write(body[:remaining])
	}
	return w.ResponseWriter.Write(body)
}

func (w *loggingResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *loggingResponseWriter) errorBody() string {
	return strings.TrimSpace(w.errorPreview.String())
}
