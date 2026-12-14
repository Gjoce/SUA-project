package service

import (
	"encoding/json"
	"fmt"
	"time"

	"library/logs/log"
	"library/logs/model"
	"library/logs/repository"
)

type LogService struct {
	repo      *repository.LogRepository
	rabbitURL string
}

func NewLogService(repo *repository.LogRepository, rabbitURL string) *LogService {
	return &LogService{repo: repo, rabbitURL: rabbitURL}
}

func (s *LogService) Import() (int, error) {
	conn, ch, err := log.Connect(s.rabbitURL)
	if err != nil {
		return 0, fmt.Errorf("%w: rabbitmq: %v", ErrUnavailable, err)
	}
	defer conn.Close()

	now := time.Now().UTC()
	var logs []model.Log
	var lastTag uint64
	for {
		msg, ok, err := ch.Get(log.Queue, false)
		if err != nil {
			return 0, fmt.Errorf("%w: read queue: %v", ErrUnavailable, err)
		}
		if !ok {
			break
		}
		lastTag = msg.DeliveryTag
		logs = append(logs, toModel(msg.Body, msg.Timestamp, now))
	}

	if len(logs) == 0 {
		return 0, nil
	}

	if err := s.repo.CreateAll(logs); err != nil {
		ch.Nack(lastTag, true, true)

		return 0, fmt.Errorf("save logs: %w", err)
	}

	if err := ch.Ack(lastTag, true); err != nil {
		return 0, fmt.Errorf("%w: ack logs: %v", ErrUnavailable, err)
	}

	return len(logs), nil
}

func (s *LogService) List(from, to time.Time) ([]model.Log, error) {
	if to.Before(from) {
		return nil, fmt.Errorf("%w: dateTo is before dateFrom", ErrInvalid)
	}

	return s.repo.ListBetween(from, to.AddDate(0, 0, 1))
}

func (s *LogService) DeleteAll() error {
	return s.repo.DeleteAll()
}

func toModel(body []byte, sent, now time.Time) model.Log {
	var e log.Entry
	if err := json.Unmarshal(body, &e); err != nil {
		if sent.IsZero() {
			sent = now
		}

		return model.Log{Timestamp: sent, Level: "UNKNOWN", Message: string(body), ImportedAt: now}
	}

	return model.Log{
		Timestamp:     e.Timestamp,
		Level:         e.Level,
		URL:           e.URL,
		CorrelationID: e.CorrelationID,
		Service:       e.Service,
		Message:       e.Message,
		ImportedAt:    now,
	}
}
