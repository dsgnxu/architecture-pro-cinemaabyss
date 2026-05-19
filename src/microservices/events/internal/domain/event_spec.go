package domain

import "fmt"

// EventSpec описывает payload, из которого можно собрать domain.Event.
type EventSpec interface {
	EventPayload
	Valid() bool
	ValidationError() error
	EventType() string
	BuildID(gen IDGenerator) string
}

func (p MoviePayload) ValidationError() error { return ErrInvalidMovieEvent }
func (p MoviePayload) EventType() string      { return EventTypeMovie }
func (p MoviePayload) BuildID(gen IDGenerator) string {
	return fmt.Sprintf("movie-%d-%s-%d", p.MovieID, p.Action, gen.UniqueSuffix())
}

func (p UserPayload) ValidationError() error { return ErrInvalidUserEvent }
func (p UserPayload) EventType() string      { return EventTypeUser }
func (p UserPayload) BuildID(gen IDGenerator) string {
	return fmt.Sprintf("user-%d-%s-%d", p.UserID, p.Action, gen.UniqueSuffix())
}

func (p PaymentPayload) ValidationError() error { return ErrInvalidPaymentEvent }
func (p PaymentPayload) EventType() string      { return EventTypePayment }
func (p PaymentPayload) BuildID(gen IDGenerator) string {
	return fmt.Sprintf("payment-%d-%s-%d", p.PaymentID, p.Status, gen.UniqueSuffix())
}
