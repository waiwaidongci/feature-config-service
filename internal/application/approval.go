package application

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
)

type ApprovalStore struct {
	mu    sync.RWMutex
	items map[string][]domain.Approval
}

func NewApprovalStore() *ApprovalStore { return &ApprovalStore{items: map[string][]domain.Approval{}} }
func (a *ApprovalStore) Add(_ context.Context, item domain.Approval) error {
	if err := item.Validate(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.items[item.VersionID] = append(a.items[item.VersionID], item)
	return nil
}
func (a *ApprovalStore) List(_ context.Context, version string) []domain.Approval {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]domain.Approval(nil), a.items[version]...)
}
func (a *ApprovalStore) Approve(_ context.Context, version, reviewer, comment string) error {
	a.mu.Lock()
	items := a.items[version]
	if len(items) == 0 {
		return nil
	}
	defer a.mu.Unlock()
	for i := range items {
		if items[i].Status == domain.ApprovalPending {
			items[i].Approve(reviewer, comment, domain.SystemClock{}.Now())
		}
	}
	a.items[version] = items
	return nil
}
