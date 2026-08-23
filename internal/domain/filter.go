package domain

import (
	"sort"
	"strings"
)

type FlagFilter struct {
	KeyContains   string
	Status        string
	Type          ValueType
	EnvironmentID string
	SortBy        string
	Descending    bool
}

func FilterFlags(flags []Flag, f FlagFilter) []Flag {
	out := make([]Flag, 0, len(flags))
	for _, item := range flags {
		if f.KeyContains != "" && !strings.Contains(strings.ToLower(item.Key), strings.ToLower(f.KeyContains)) {
			continue
		}
		if f.Status != "" && item.Status != f.Status {
			continue
		}
		if f.Type != "" && item.Type != f.Type {
			continue
		}
		if f.EnvironmentID != "" && item.EnvironmentID != f.EnvironmentID {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		var less bool
		switch f.SortBy {
		case "updated_at":
			less = out[i].UpdatedAt.Before(out[j].UpdatedAt)
		case "created_at":
			less = out[i].CreatedAt.Before(out[j].CreatedAt)
		default:
			less = out[i].Key < out[j].Key
		}
		if f.Descending {
			return !less
		}
		return less
	})
	return out
}
func UniqueKeys(flags []Flag) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, f := range flags {
		if !seen[f.Key] {
			seen[f.Key] = true
			out = append(out, f.Key)
		}
	}
	sort.Strings(out)
	return out
}
