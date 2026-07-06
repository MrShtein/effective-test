package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"effective-test/pkg/logger"

	"go.uber.org/zap"
)

const (
	hRequestID                 = "X-Request-ID"
	hCorrelationID             = "X-Correlation-ID"
	microsecondsPerMillisecond = 1000.0
)

type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int64
	wroteHeader bool
}

func (w *statusRecorder) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}

	w.status = code
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := pickOrCreateRequestID(r)

		w.Header().Set(hRequestID, reqID)

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
			bytes:          0,
			wroteHeader:    false,
		}

		reqLogger := logger.GlobalLogger().With(
			zap.String("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_ip", clientIP(r)),
		)

		lightLogger := logger.GlobalLogger().With(zap.String("request_id", reqID))
		ctx := logger.WithLogger(r.Context(), lightLogger)
		ctx = logger.WithRequestID(ctx, reqID)

		next.ServeHTTP(rec, r.WithContext(ctx))

		duration := time.Since(start)
		fields := []zap.Field{
			zap.Int("status", rec.status),
			zap.Int64("bytes_out", rec.bytes),
			zap.Float64("duration_ms", float64(duration.Microseconds())/microsecondsPerMillisecond),
			zap.String("user_agent", r.UserAgent()),
			bytesIn(r),
		}

		if r.URL.RawQuery != "" {
			fields = append(fields, zap.String("query", r.URL.RawQuery))
		}

		switch {
		case rec.status >= http.StatusInternalServerError:
			reqLogger.Error("request_completed", fields...)
		case rec.status >= http.StatusBadRequest:
			reqLogger.Warn("request_completed", fields...)
		default:
			reqLogger.Info("request_completed", fields...)
		}
	})
}

func pickOrCreateRequestID(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get(hRequestID)); value != "" {
		return value
	}

	if value := strings.TrimSpace(r.Header.Get(hCorrelationID)); value != "" {
		return value
	}

	return logger.NewRequestID()
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}

	return r.RemoteAddr
}

func bytesIn(r *http.Request) zap.Field {
	contentLength := r.Header.Get("Content-Length")
	if contentLength == "" {
		return zap.Int64("bytes_in", 0)
	}

	value, err := strconv.ParseInt(contentLength, 10, 64)
	if err == nil {
		return zap.Int64("bytes_in", value)
	}

	return zap.String("bytes_in_raw", contentLength)
}
