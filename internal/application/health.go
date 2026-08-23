package application

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
	"time"
)

type Health struct {
	Status       string            `json:"status"`
	CheckedAt    time.Time         `json:"checked_at"`
	Dependencies map[string]string `json:"dependencies"`
}

func (s *Service) Health(ctx context.Context) Health {
	status := "ok"
	deps := map[string]string{"store": "ok", "cache": "ok"}
	if err := ctx.Err(); err != nil {
		status = "degraded"
		deps["request"] = err.Error()
	}
	return Health{Status: status, CheckedAt: time.Now().UTC(), Dependencies: deps}
}
func (_ *Service) ValidateContext(ctx context.Context) error { return ctx.Err() }
func (_ *Service) DefaultEvaluationContext() domain.EvaluationContext {
	return domain.EvaluationContext{Now: time.Now().UTC(), Tags: map[string]string{}}
}
