package application

import (
	"context"
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
	"time"
)

type ReleaseManager struct {
	svc   *Service
	audit AuditSink
}

func NewReleaseManager(svc *Service, audit AuditSink) *ReleaseManager {
	return &ReleaseManager{svc: svc, audit: audit}
}
func (r *ReleaseManager) Publish(ctx context.Context, id string, version int, env, actor string) (domain.Release, error) {
	rel, e := r.svc.Release(ctx, id, version, env, "published by "+actor)
	if e == nil && r.audit != nil {
		_ = r.audit.Append(ctx, domain.NewEvent(fmt.Sprintf("event-%d", time.Now().UnixNano()), domain.EventPublished, id, actor, map[string]string{"version": fmt.Sprint(version)}, time.Now().UTC()))
	}
	return rel, e
}
func (r *ReleaseManager) Rollback(ctx context.Context, id string, version int, env, actor string) (domain.Release, error) {
	rel, e := r.svc.Rollback(ctx, id, version, env)
	if e == nil && r.audit != nil {
		_ = r.audit.Append(ctx, domain.NewEvent(fmt.Sprintf("event-%d", time.Now().UnixNano()), domain.EventRolledBack, id, actor, map[string]string{"version": fmt.Sprint(version)}, time.Now().UTC()))
	}
	return rel, e
}
