package log

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
)

var Logger = slog.New(&handler{service: "app", out: os.Stdout, mu: &sync.Mutex{}})

type Entry struct {
	Timestamp     time.Time `json:"timestamp"`
	Level         string    `json:"level"`
	URL           string    `json:"url"`
	CorrelationID string    `json:"correlationId"`
	Service       string    `json:"service"`
	Message       string    `json:"message"`
}

func Init(service, rabbitURL string) {
	h := &handler{service: service, out: os.Stdout, mu: &sync.Mutex{}}
	if rabbitURL != "" {
		h.publisher = newPublisher(rabbitURL)
	}
	Logger = slog.New(h)
}

func Fatal(msg string, err error) {
	Logger.Error(msg, "error", err)
	os.Exit(1)
}

type handler struct {
	service   string
	out       io.Writer
	mu        *sync.Mutex
	publisher *publisher
	attrs     []slog.Attr
}

func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo
}

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	var msg strings.Builder
	msg.WriteString(r.Message)
	for _, a := range h.attrs {
		fmt.Fprintf(&msg, " %s=%v", a.Key, a.Value)
	}
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&msg, " %s=%v", a.Key, a.Value)

		return true
	})

	req := requestFrom(ctx)
	entry := Entry{
		Timestamp:     r.Time,
		Level:         r.Level.String(),
		URL:           req.url,
		CorrelationID: req.correlationID,
		Service:       h.service,
		Message:       msg.String(),
	}

	h.mu.Lock()
	fmt.Fprintf(h.out, "%s %s %s Correlation: %s [%s] - %s\n",
		strings.Replace(entry.Timestamp.Format("2006-01-02 15:04:05.000"), ".", ",", 1),
		entry.Level, entry.URL, entry.CorrelationID, entry.Service, entry.Message)
	h.mu.Unlock()

	if h.publisher != nil {
		h.publisher.publish(entry)
	}

	return nil
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)

	return &next
}

func (h *handler) WithGroup(string) slog.Handler {
	return h
}
