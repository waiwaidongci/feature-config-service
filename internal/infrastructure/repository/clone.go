package repository

import "github.com/example/feature-config-service/internal/domain"

func cloneProject(p domain.Project) domain.Project             { return p }
func cloneEnvironment(e domain.Environment) domain.Environment { return e }
func cloneVersion(v domain.Version) domain.Version             { v.Rules = domain.CloneRules(v.Rules); return v }
func cloneRelease(r domain.Release) domain.Release             { return r }
func cloneFlag(f domain.Flag) domain.Flag                      { return domain.CopyFlag(f) }
