package repository

import (
	"github.com/example/feature-config-service/internal/domain"
	"strings"
)

type FlagIndex struct {
	byProject map[string][]string
	byKey     map[string]string
}

func NewFlagIndex() *FlagIndex {
	return &FlagIndex{byProject: map[string][]string{}, byKey: map[string]string{}}
}
func (i *FlagIndex) Add(f domain.Flag) {
	i.byProject[f.ProjectID] = append(i.byProject[f.ProjectID], f.ID)
	i.byKey[strings.ToLower(f.Key)] = f.ID
}
func (i *FlagIndex) Remove(f domain.Flag) {
	ids := i.byProject[f.ProjectID]
	out := ids[:0]
	for _, id := range ids {
		if id != f.ID {
			out = append(out, id)
		}
	}
	i.byProject[f.ProjectID] = out
	delete(i.byKey, strings.ToLower(f.Key))
}
func (i *FlagIndex) FindByKey(key string) string { return i.byKey[strings.ToLower(key)] }
func (i *FlagIndex) ProjectIDs(project string) []string { return append([]string(nil), i.byProject[project]...) }
