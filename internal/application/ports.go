package application

import (
	"context"
	"github.com/example/feature-config-service/internal/domain"
)

type Store interface {
	CreateProject(context.Context, domain.Project) error
	GetProject(context.Context, string) (domain.Project, error)
	CreateEnvironment(context.Context, domain.Environment) error
	ListEnvironments(context.Context, string) ([]domain.Environment, error)
	CreateFlag(context.Context, domain.Flag) error
	GetFlag(context.Context, string) (domain.Flag, error)
	ListFlags(context.Context, string, string) ([]domain.Flag, error)
	SaveVersion(context.Context, domain.Version) error
	GetVersion(context.Context, string, int) (domain.Version, error)
	ListVersions(context.Context, string) ([]domain.Version, error)
	SaveRelease(context.Context, domain.Release) error
	ListReleases(context.Context, string) ([]domain.Release, error)
}

type Cache interface {
	Get(context.Context, string) (*domain.Version, bool)
	Set(context.Context, string, domain.Version)
	Delete(context.Context, string)
}
