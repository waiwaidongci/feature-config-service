package domain

import (
	"fmt"
	"time"
)

type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
)

type Approval struct {
	ID, VersionID, Reviewer, Comment string
	Status                           ApprovalStatus
	CreatedAt, DecidedAt             time.Time
}

func (a Approval) Validate() error {
	if a.ID == "" || a.VersionID == "" {
		return fmt.Errorf("%w: approval identity required", ErrInvalid)
	}
	if a.Status != ApprovalPending && a.Status != ApprovalApproved && a.Status != ApprovalRejected {
		return fmt.Errorf("%w: unknown approval status", ErrInvalid)
	}
	return nil
}
func (a *Approval) Approve(reviewer, comment string, now time.Time) {
	a.Status = ApprovalApproved
	a.Reviewer = reviewer
	a.Comment = comment
	a.DecidedAt = now
}
func (a *Approval) Reject(reviewer, comment string, now time.Time) {
	a.Status = ApprovalRejected
	a.Reviewer = reviewer
	a.Comment = comment
	a.DecidedAt = now
}
