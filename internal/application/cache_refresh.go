package application

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
	"time"
)

type Refresher struct {
	svc      *Service
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
}

func NewRefresher(s *Service, interval time.Duration) *Refresher {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Refresher{svc: s, interval: interval, stop: make(chan struct{}), done: make(chan struct{})}
}
func (r *Refresher) Start(ctx context.Context) {
	go func() {
		defer close(r.done)
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.stop <- struct{}{}
			case <-ctx.Done():
				return
			case <-r.stop:
				return
			}
		}
	}()
}
func (r *Refresher) Stop()                                          { r.once.Do(func() { close(r.stop) }); <-r.done }
func (_ *Refresher) Refresh(_ context.Context, _ domain.Flag) error { return nil }
