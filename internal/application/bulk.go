package application

import (
	"context"
	"fmt"
	"github.com/example/feature-config-service/internal/domain"
	"sync"
)

type BulkResult struct {
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
}

func (s *Service) BulkCreateFlags(ctx context.Context, flags []domain.Flag) BulkResult {
	result := BulkResult{}
	for _, f := range flags {
		if err := s.CreateFlag(ctx, f); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", f.ID, err))
		} else {
			result.Succeeded++
		}
	}
	return result
}
func (s *Service) BulkEvaluate(ctx context.Context, ids []string, ec domain.EvaluationContext) []ValueResult {
	out := make([]ValueResult, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			if v, e := s.Evaluate(ctx, id, ec); e == nil {
				out[i] = v
			}
		}(i, id)
	}
	wg.Wait()
	return out
}
func (s *Service) DeleteCache(ctx context.Context, ids []string) {
	for _, id := range ids {
		s.cache.Delete(ctx, id)
	}
}
