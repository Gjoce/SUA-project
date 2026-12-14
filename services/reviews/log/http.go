package log

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const CorrelationHeader = "X-Correlation-ID"

type requestInfo struct {
	url           string
	correlationID string
}

type requestKey struct{}

func requestFrom(ctx context.Context) requestInfo {
	info, ok := ctx.Value(requestKey{}).(requestInfo)
	if !ok {
		return requestInfo{url: "-", correlationID: "-"}
	}

	return info
}

func CorrelationID(ctx context.Context) string {
	id := requestFrom(ctx).correlationID
	if id == "-" {
		return ""
	}

	return id
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(CorrelationHeader)
		if id == "" || len(id) > 128 {
			id = newCorrelationID()
		}
		w.Header().Set(CorrelationHeader, id)

		ctx := context.WithValue(r.Context(), requestKey{}, requestInfo{
			url:           "http://" + r.Host + r.URL.EscapedPath(),
			correlationID: id,
		})
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(rec, r.WithContext(ctx))

		if r.URL.Path == "/health" {
			return
		}

		level := slog.LevelInfo
		if rec.status >= 500 {
			level = slog.LevelError
		} else if rec.status >= 400 {
			level = slog.LevelWarn
		}
		Logger.Log(ctx, level, fmt.Sprintf("%s %s %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Microsecond)))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	if status == http.StatusUnauthorized {
		s.Header().Set("WWW-Authenticate", "Bearer")
	}
	s.ResponseWriter.WriteHeader(status)
}

func newCorrelationID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
