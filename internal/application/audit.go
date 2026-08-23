package application

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
	"time"
)

type AuditSink interface {
	Append(context.Context, domain.Event) error
	List(context.Context, string) []domain.Event
}
type MemoryAudit struct {
	mu     sync.RWMutex
	events []domain.Event
}

func NewMemoryAudit() *MemoryAudit { return &MemoryAudit{events: []domain.Event{}} }
func (a *MemoryAudit) Append(_ context.Context, e domain.Event) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, e)
	return nil
}
func (a *MemoryAudit) List(_ context.Context, id string) []domain.Event {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := []domain.Event{}
	for _, e := range a.events {
		if e.AggregateID == id {
			out = append(out, e)
		}
	}
	return out
}
func EventFor(id string, t domain.EventType, actor string) domain.Event {
	return domain.NewEvent(id, t, id, actor, nil, time.Now().UTC())
}
