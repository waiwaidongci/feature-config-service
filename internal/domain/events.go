package domain

import "time"

type EventType string

const (
	EventCreated          EventType = "created"
	EventPublished        EventType = "published"
	EventRolledBack       EventType = "rolled_back"
	EventPaused           EventType = "paused"
	EventCacheInvalidated EventType = "cache_invalidated"
)

type Event struct {
	ID          string            `json:"id"`
	Type        EventType         `json:"type"`
	AggregateID string            `json:"aggregate_id"`
	Actor       string            `json:"actor"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

func NewEvent(id string, typ EventType, aggregate, actor string, metadata map[string]string, now time.Time) Event {
	return Event{ID: id, Type: typ, AggregateID: aggregate, Actor: actor, Metadata: metadata, CreatedAt: now}
}
func (e Event) IsLifecycle() bool {
	return e.Type == EventCreated || e.Type == EventPublished || e.Type == EventRolledBack || e.Type == EventPaused
}
