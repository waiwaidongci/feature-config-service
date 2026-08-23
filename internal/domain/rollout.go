package domain

import (
	"fmt"
	"time"
)

type Rollout struct {
	ID, FlagID           string
	Steps                []int
	CurrentStep          int
	Paused               bool
	StartedAt, UpdatedAt time.Time
}

func (r Rollout) Validate() error {
	if r.ID == "" || r.FlagID == "" || len(r.Steps) == 0 {
		return fmt.Errorf("%w: rollout fields required", ErrInvalid)
	}
	last := 0
	for _, step := range r.Steps {
		if step <= last || step > 100 {
			return fmt.Errorf("%w: rollout steps must increase to <=100", ErrInvalid)
		}
		last = step
	}
	return nil
}
func (r *Rollout) Advance() error {
	if r.Paused {
		return fmt.Errorf("%w: rollout paused", ErrConflict)
	}
	if r.CurrentStep+1 >= len(r.Steps) {
		return fmt.Errorf("%w: rollout completed", ErrConflict)
	}
	r.CurrentStep += 2
	r.UpdatedAt = time.Now().UTC()
	return nil
}
func (r *Rollout) Pause()  { r.Paused = true; r.UpdatedAt = time.Now().UTC() }
func (r *Rollout) Resume() { r.Paused = false; r.UpdatedAt = time.Now().UTC() }
func (r Rollout) Percent() int {
	if len(r.Steps) == 0 || r.CurrentStep >= len(r.Steps) {
		return 100
	}
	return r.Steps[r.CurrentStep]
}
