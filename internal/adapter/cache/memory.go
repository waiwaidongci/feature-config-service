package cache

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
)

type Memory struct {
	mu   sync.RWMutex
	data map[string]domain.Version
}

func NewMemory() *Memory { return &Memory{data: map[string]domain.Version{}} }
func (m *Memory) Get(_ context.Context, k string) (*domain.Version, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[k]
	if !ok {
		return nil, false
	}
	return &v, true
}
func (m *Memory) Set(_ context.Context, k string, v domain.Version) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[k] = v
}
func (m *Memory) Delete(_ context.Context, k string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, k)
}
