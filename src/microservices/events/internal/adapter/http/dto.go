package http

import (
	"time"

	"github.com/cinemaabyss/microservices/events/internal/domain"
)

type eventWire struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

type eventResponse struct {
	Status    string    `json:"status"`
	Partition int       `json:"partition"`
	Offset    int64     `json:"offset"`
	Event     eventWire `json:"event"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func toEventResponse(result domain.PublishResult) eventResponse {
	return eventResponse{
		Status:    result.Status,
		Partition: result.Partition,
		Offset:    result.Offset,
		Event: eventWire{
			ID:        result.Event.ID,
			Type:      result.Event.Type,
			Timestamp: result.Event.OccurredAt.UTC().Format(time.RFC3339),
			Payload:   result.Event.Payload,
		},
	}
}
