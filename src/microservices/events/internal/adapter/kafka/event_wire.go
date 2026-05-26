package kafka

import (
	"encoding/json"
	"time"

	"github.com/cinemaabyss/microservices/events/internal/domain"
)

type eventWire struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Timestamp string          `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

func encodeEvent(event domain.Event) ([]byte, error) {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return nil, err
	}

	return json.Marshal(eventWire{
		ID:        event.ID,
		Type:      event.Type,
		Timestamp: event.OccurredAt.UTC().Format(time.RFC3339),
		Payload:   payload,
	})
}
