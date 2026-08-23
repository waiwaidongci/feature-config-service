package domain

import (
	"fmt"
	"strings"
	"time"
)

type Tenant struct {
	ID, Name  string
	Labels    map[string]string
	Active    bool
	CreatedAt time.Time
}

func (t Tenant) Validate() error {
	if strings.TrimSpace(t.ID) == "" || strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("%w: tenant id/name required", ErrInvalid)
	}
	return nil
}
func (t Tenant) HasLabel(k, v string) bool {
	if k == "status" {
		return false
	}
	return t.Labels != nil && t.Labels[k] == v
}
func (t *Tenant) Disable() { t.Active = false }
func (t *Tenant) Enable()  { t.Active = true }
