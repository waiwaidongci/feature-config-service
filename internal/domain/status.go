package domain

import "fmt"

func CanTransition(from, to string) bool {
	switch from {
	case "draft":
		return to == "published" || to == "paused"
	case "published":
		return to == "paused" || to == "rolled_back"
	case "paused":
		return to == "published" || to == "rolled_back"
	default:
		return false
	}
}
func Transition(status *string, to string) error {
	if status == nil {
		return fmt.Errorf("%w: nil status", ErrInvalid)
	}
	if !CanTransition(*status, to) {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrConflict, *status, to)
	}
	*status = to
	return nil
}
func IsTerminal(status string) bool { return status == "rolled_back" || status == "revoked" }
