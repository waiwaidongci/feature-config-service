package domain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

type Snapshot struct {
	ID            string         `json:"id"`
	ProjectID     string         `json:"project_id"`
	EnvironmentID string         `json:"environment_id"`
	Version       int            `json:"version"`
	Values        map[string]any `json:"values"`
	Checksum      string         `json:"checksum"`
	CreatedAt     time.Time      `json:"created_at"`
}

func NewSnapshot(project, environment string, version int, values map[string]any, now time.Time) Snapshot {
	s := Snapshot{ID: fmt.Sprintf("snap-%d", now.UnixNano()), ProjectID: project, EnvironmentID: environment, Version: version, Values: values, CreatedAt: now}
	s.Checksum = s.Hash()
	return s
}
func (s Snapshot) Hash() string {
	b, _ := json.Marshal(s.Values)
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h[:])
}
func (s Snapshot) Verify() bool { return s.Checksum != "" && s.Checksum == s.Hash() }
func (s *Snapshot) Put(key string, value any) {
	if s.Values == nil {
		s.Values = map[string]any{}
	}
	s.Values[key] = value
	s.Checksum = s.Hash()
}
func (s Snapshot) Get(key string) (any, bool) { v, ok := s.Values[key]; return v, ok }
