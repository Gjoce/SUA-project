package handler

import (
	"context"

	"library/logs/model"
	api "library/logs/ogen"
)

func (h *Handler) ImportLogs(ctx context.Context) (*api.ImportResult, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	n, err := h.logs.Import()
	if err != nil {
		return nil, err
	}

	return &api.ImportResult{Imported: n}, nil
}

func (h *Handler) ListLogs(ctx context.Context, params api.ListLogsParams) ([]api.LogEntry, error) {
	if err := requireLibrarian(ctx); err != nil {
		return nil, err
	}

	logs, err := h.logs.List(params.DateFrom, params.DateTo)
	if err != nil {
		return nil, err
	}
	out := make([]api.LogEntry, len(logs))
	for i := range logs {
		out[i] = logToAPI(&logs[i])
	}

	return out, nil
}

func (h *Handler) DeleteLogs(ctx context.Context) error {
	if err := requireLibrarian(ctx); err != nil {
		return err
	}

	return h.logs.DeleteAll()
}

func logToAPI(l *model.Log) api.LogEntry {
	return api.LogEntry{
		ID:            l.ID,
		Timestamp:     l.Timestamp,
		Level:         l.Level,
		URL:           l.URL,
		CorrelationId: l.CorrelationID,
		Service:       l.Service,
		Message:       l.Message,
		ImportedAt:    l.ImportedAt,
	}
}
