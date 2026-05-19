package domain

const (
	TopicMovie   = "movie-events"
	TopicUser    = "user-events"
	TopicPayment = "payment-events"

	EventTypeMovie   = "movie"
	EventTypeUser    = "user"
	EventTypePayment = "payment"
)

func AllTopics() []string {
	return []string{TopicMovie, TopicUser, TopicPayment}
}
