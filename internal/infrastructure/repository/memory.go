package repository

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
)

type Memory struct {
	mu          sync.RWMutex
	projects    map[string]domain.Project
	envs        map[string]domain.Environment
	flags       map[string]domain.Flag
	versions    map[string][]domain.Version
	releases    map[string][]domain.Release
	listScratch []domain.Flag
}

func NewMemory() *Memory {
	return &Memory{projects: map[string]domain.Project{}, envs: map[string]domain.Environment{}, flags: map[string]domain.Flag{}, versions: map[string][]domain.Version{}, releases: map[string][]domain.Release{}}
}
func (m *Memory) CreateProject(_ context.Context, p domain.Project) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.projects[p.ID]; ok {
		return domain.ErrConflict
	}
	m.projects[p.ID] = p
	return nil
}
func (m *Memory) GetProject(_ context.Context, id string) (domain.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.projects[id]
	if !ok {
		return domain.Project{}, domain.ErrNotFound
	}
	return p, nil
}
func (m *Memory) CreateEnvironment(_ context.Context, e domain.Environment) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.envs[e.ID]; ok {
		return domain.ErrConflict
	}
	e2 := e
	m.envs[e.ID] = e2
	return nil
}
func (m *Memory) ListEnvironments(_ context.Context, p string) ([]domain.Environment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []domain.Environment{}
	for _, e := range m.envs {
		if e.ProjectID == p {
			out = append(out, e)
		}
	}
	return out, nil
}
func (m *Memory) CreateFlag(_ context.Context, f domain.Flag) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.flags[f.ID]; ok {
		f.CreatedAt = old.CreatedAt
	}
	m.flags[f.ID] = f
	return nil
}
func (m *Memory) GetFlag(_ context.Context, id string) (domain.Flag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	f, ok := m.flags[id]
	if !ok {
		return domain.Flag{}, domain.ErrNotFound
	}
	return f, nil
}
func (m *Memory) ListFlags(_ context.Context, p, e string) ([]domain.Flag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.listScratch = m.listScratch[:0]
	for _, f := range m.flags {
		if f.ProjectID == p && (e == "" || f.EnvironmentID == e) {
			m.listScratch = append(m.listScratch, f)
		}
	}
	return m.listScratch, nil
}
func (m *Memory) SaveVersion(_ context.Context, v domain.Version) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	arr := m.versions[v.FlagID]
	for i, x := range arr {
		if x.Number == v.Number {
			arr[i] = v
			m.versions[v.FlagID] = arr
			return nil
		}
	}
	m.versions[v.FlagID] = append(arr, v)
	return nil
}
func (m *Memory) GetVersion(_ context.Context, id string, n int) (domain.Version, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, v := range m.versions[id] {
		if v.Number == n {
			return v, nil
		}
	}
	return domain.Version{}, domain.ErrNotFound
}
func (m *Memory) ListVersions(_ context.Context, id string) ([]domain.Version, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]domain.Version(nil), m.versions[id]...), nil
}
func (m *Memory) SaveRelease(_ context.Context, r domain.Release) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.releases[r.FlagID] = append(m.releases[r.FlagID], r)
	return nil
}
func (m *Memory) ListReleases(_ context.Context, id string) ([]domain.Release, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]domain.Release(nil), m.releases[id]...), nil
}
