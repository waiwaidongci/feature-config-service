package domain

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource conflict")
	ErrInvalid  = errors.New("invalid resource")
)

type ValueType string

const (
	TypeBool   ValueType = "boolean"
	TypeString ValueType = "string"
	TypeInt    ValueType = "integer"
	TypeJSON   ValueType = "json"
)

type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
type Environment struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Rule struct {
	ID         string            `json:"id"`
	Priority   int               `json:"priority"`
	Tags       map[string]string `json:"tags,omitempty"`
	Percentage *int              `json:"percentage,omitempty"`
	StartAt    *time.Time        `json:"start_at,omitempty"`
	EndAt      *time.Time        `json:"end_at,omitempty"`
	Value      any               `json:"value"`
}

type Flag struct {
	ID            string    `json:"id"`
	ProjectID     string    `json:"project_id"`
	EnvironmentID string    `json:"environment_id"`
	Key           string    `json:"key"`
	Description   string    `json:"description,omitempty"`
	Type          ValueType `json:"type"`
	DefaultValue  any       `json:"default_value"`
	Rules         []Rule    `json:"rules,omitempty"`
	ActiveVersion int       `json:"active_version"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Version struct {
	Number      int    `json:"version"`
	FlagID      string `json:"flag_id"`
	Value       any    `json:"value"`
	Rules       []Rule `json:"rules,omitempty"`
	Status      string `json:"status"`
	CreatedAt   time.Time
	PublishedAt *time.Time `json:"published_at,omitempty"`
}
type Release struct {
	ID, FlagID           string
	Version              int
	EnvironmentID        string
	Status               string
	CreatedAt, UpdatedAt time.Time
	Reason               string
}

func ValidateValue(t ValueType, value any) error {
	switch t {
	case TypeBool:
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%w: expected boolean", ErrInvalid)
		}
	case TypeString:
		if _, ok := value.(string); !ok {
			return fmt.Errorf("%w: expected string", ErrInvalid)
		}
	case TypeInt:
		switch value.(type) {
		case int, int64, float64, float32:
		default:
			return fmt.Errorf("%w: expected integer", ErrInvalid)
		}
	case TypeJSON:
		if value == nil {
			return fmt.Errorf("%w: JSON value cannot be nil", ErrInvalid)
		}
	default:
		return fmt.Errorf("%w: unsupported value type %q", ErrInvalid, t)
	}
	return nil
}

func (f *Flag) Validate() error {
	if f.ID == "" || f.ProjectID == "" || f.EnvironmentID == "" || f.Key == "" {
		return fmt.Errorf("%w: flag identity is required", ErrInvalid)
	}
	if err := ValidateValue(f.Type, f.DefaultValue); err != nil {
		return err
	}
	return nil
}

func (v *Version) Validate(t ValueType) error {
	if v.Number < 1 {
		return fmt.Errorf("%w: version must be positive", ErrInvalid)
	}
	return ValidateValue(t, v.Value)
}
