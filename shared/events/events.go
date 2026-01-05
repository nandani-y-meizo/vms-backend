package events

type EventMessage struct {
	EventType   string                 `json:"event_type"`
	AggregateID string                 `json:"aggregate_id"`
	Payload     map[string]interface{} `json:"payload"`
	Timestamp   int64                  `json:"timestamp"`
}

func NewEventMessage() *EventMessage {
	return &EventMessage{}
}
