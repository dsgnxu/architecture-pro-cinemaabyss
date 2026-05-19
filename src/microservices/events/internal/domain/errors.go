package domain

import "errors"

var (
	ErrInvalidMovieEvent   = errors.New("movie_id, title and action are required")
	ErrInvalidUserEvent    = errors.New("user_id, action and timestamp are required")
	ErrInvalidPaymentEvent = errors.New("payment_id, user_id, status and timestamp are required")
	ErrUnknownTopic        = errors.New("unknown kafka topic")
	ErrUnknownEventType    = errors.New("unknown event type")
)
