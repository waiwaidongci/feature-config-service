package application

import (
	"context"
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
	"sort"
	"time"
)

type Service struct {
	store Store
	cache Cache
	now   func() time.Time
}

func NewService(store Store, cache Cache) *Service {
	return &Service{store: store, cache: cache, now: time.Now}
}

func (s *Service) CreateProject(ctx context.Context, p domain.Project) error {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = s.now()
	}
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("%w: project id/name required", domain.ErrInvalid)
	}
	return s.store.CreateProject(ctx, p)
}
func (s *Service) CreateEnvironment(ctx context.Context, e domain.Environment) error {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = s.now()
	}
	if e.ID == "" || e.ProjectID == "" || e.Name == "" {
		return fmt.Errorf("%w: environment identity required", domain.ErrInvalid)
	}
	return s.store.CreateEnvironment(ctx, e)
}
func (s *Service) CreateFlag(ctx context.Context, f domain.Flag) error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = s.now()
	}
	f.UpdatedAt = f.CreatedAt
	f.Status = "draft"
	if err := f.Validate(); err != nil {
		return err
	}
	if err := domain.ValidateRules(f.Type, f.Rules); err != nil {
		return err
	}
	return s.store.CreateFlag(ctx, f)
}
func (s *Service) GetFlag(ctx context.Context, id string) (domain.Flag, error) {
	return s.store.GetFlag(ctx, id)
}
func (s *Service) ListFlags(ctx context.Context, p, e string) ([]domain.Flag, error) {
	return s.store.ListFlags(ctx, p, e)
}
func (s *Service) ListEnvironments(ctx context.Context, p string) ([]domain.Environment, error) {
	return s.store.ListEnvironments(ctx, p)
}

func (s *Service) CreateVersion(ctx context.Context, flagID string, v domain.Version) (domain.Version, error) {
	f, err := s.store.GetFlag(ctx, flagID)
	if err != nil {
		return v, err
	}
	versions, _ := s.store.ListVersions(ctx, flagID)
	v.FlagID = flagID
	v.Number = len(versions) + 1
	v.Status = "draft"
	v.CreatedAt = s.now()
	if err := v.Validate(f.Type); err != nil {
		return v, err
	}
	if err := domain.ValidateRules(f.Type, v.Rules); err != nil {
		return v, err
	}
	if err := s.store.SaveVersion(ctx, v); err != nil {
		return v, err
	}
	return v, nil
}
func (s *Service) ListVersions(ctx context.Context, id string) ([]domain.Version, error) {
	return s.store.ListVersions(ctx, id)
}

func (s *Service) Release(ctx context.Context, flagID string, version int, envID, reason string) (domain.Release, error) {
	f, err := s.store.GetFlag(ctx, flagID)
	if err != nil {
		return domain.Release{}, err
	}
	v, err := s.store.GetVersion(ctx, flagID, version)
	if err != nil {
		return domain.Release{}, err
	}
	if v.Status == "revoked" {
		return domain.Release{}, fmt.Errorf("%w: version revoked", domain.ErrConflict)
	}
	now := s.now()
	rel := domain.Release{ID: fmt.Sprintf("rel-%d", now.UnixNano()), FlagID: flagID, Version: version, EnvironmentID: envID, Status: "published", CreatedAt: now, UpdatedAt: now, Reason: reason}
	// Snapshot prior state so we can roll back on partial failure.
	prevV, prevF := v, f
	v.Status = "published"
	v.PublishedAt = &now
	if err = s.store.SaveVersion(ctx, v); err != nil {
		return rel, err
	}
	f.ActiveVersion = version
	f.Status = "published"
	f.UpdatedAt = now
	if err = s.store.CreateFlag(ctx, f); err != nil {
		_ = s.store.SaveVersion(ctx, prevV)
		return rel, err
	}
	s.cache.Delete(ctx, flagID)
	if err = s.store.SaveRelease(ctx, rel); err != nil {
		_ = s.store.SaveVersion(ctx, prevV)
		_ = s.store.CreateFlag(ctx, prevF)
		s.cache.Delete(ctx, flagID)
		return rel, err
	}
	return rel, nil
}
func (s *Service) Rollback(ctx context.Context, flagID string, version int, envID string) (domain.Release, error) {
	return s.Release(ctx, flagID, version, envID, "rollback")
}
func (s *Service) ListReleases(ctx context.Context, id string) ([]domain.Release, error) {
	return s.store.ListReleases(ctx, id)
}

type ValueResult struct {
	FlagID, Key string
	Value       any    `json:"value"`
	Version     int    `json:"version"`
	ETag        string `json:"etag"`
	Source      string `json:"source"`
}

func (s *Service) Evaluate(ctx context.Context, flagID string, ec domain.EvaluationContext) (ValueResult, error) {
	f, err := s.store.GetFlag(ctx, flagID)
	if err != nil {
		return ValueResult{}, err
	}
	var v *domain.Version
	if f.ActiveVersion > 0 {
		if cv, ok := s.cache.Get(ctx, flagID); ok {
			v = cv
		} else if cv, e := s.store.GetVersion(ctx, flagID, f.ActiveVersion); e == nil {
			v = &cv
			s.cache.Set(ctx, flagID, cv)
		}
	}
	value, no, err := domain.Evaluate(f, v, ec)
	if err != nil {
		return ValueResult{}, err
	}
	return ValueResult{FlagID: f.ID, Key: f.Key, Value: value, Version: no, ETag: fmt.Sprintf("%s-v%d", f.ID, no), Source: "default"}, nil
}
func (s *Service) BatchEvaluate(ctx context.Context, project, env string, ec domain.EvaluationContext) ([]ValueResult, error) {
	fs, err := s.store.ListFlags(ctx, project, env)
	if err != nil {
		return nil, err
	}
	out := make([]ValueResult, 0, len(fs))
	for _, f := range fs {
		r, e := s.Evaluate(ctx, f.ID, ec)
		if e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}
