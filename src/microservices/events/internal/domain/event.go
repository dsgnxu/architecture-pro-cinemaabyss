package domain

import "time"

type EventPayload interface {
	isEventPayload()
}

type Event struct {
	ID         string
	Type       string
	OccurredAt time.Time
	Payload    EventPayload
}

func (e Event) Topic() string {
	switch e.Type {
	case EventTypeMovie:
		return TopicMovie
	case EventTypeUser:
		return TopicUser
	case EventTypePayment:
		return TopicPayment
	default:
		return ""
	}
}

type PublishResult struct {
	Status    string
	Partition int
	Offset    int64
	Event     Event
}

type MoviePayload struct {
	MovieID     int      `json:"movie_id"`
	Title       string   `json:"title"`
	Action      string   `json:"action"`
	UserID      int      `json:"user_id,omitempty"`
	Rating      float64  `json:"rating,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	Description string   `json:"description,omitempty"`
}

func (MoviePayload) isEventPayload() {}

type UserPayload struct {
	UserID    int       `json:"user_id"`
	Username  string    `json:"username,omitempty"`
	Email     string    `json:"email,omitempty"`
	Action    string    `json:"action"`
	Timestamp time.Time `json:"timestamp"`
}

func (UserPayload) isEventPayload() {}

type PaymentPayload struct {
	PaymentID  int       `json:"payment_id"`
	UserID     int       `json:"user_id"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	Timestamp  time.Time `json:"timestamp"`
	MethodType string    `json:"method_type,omitempty"`
}

func (PaymentPayload) isEventPayload() {}

func (p MoviePayload) Valid() bool {
	return p.MovieID != 0 && p.Title != "" && p.Action != ""
}

func (p UserPayload) Valid() bool {
	return p.UserID != 0 && p.Action != "" && !p.Timestamp.IsZero()
}

func (p PaymentPayload) Valid() bool {
	return p.PaymentID != 0 && p.UserID != 0 && p.Status != "" && !p.Timestamp.IsZero()
}
