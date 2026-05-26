package domain

type EventFactory struct {
	clock Clock
	ids   IDGenerator
}

func NewEventFactory(clock Clock, ids IDGenerator) EventFactory {
	return EventFactory{clock: clock, ids: ids}
}

func (f EventFactory) NewEvent(spec EventSpec) (Event, error) {
	if !spec.Valid() {
		return Event{}, spec.ValidationError()
	}

	return Event{
		ID:         spec.BuildID(f.ids),
		Type:       spec.EventType(),
		OccurredAt: f.clock.Now(),
		Payload:    spec,
	}, nil
}
