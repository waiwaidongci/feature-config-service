package httpadapter

import (
	"github.com/example/feature-config-service/internal/infrastructure/config"
	"net/http"
	"strconv"
	"strings"
)

type Query struct {
	ProjectID     string
	EnvironmentID string
	Page          int
	Size          int
	Tags          map[string]string
}

func ParseQuery(r *http.Request) Query {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	var tags map[string]string
	if raw := q.Get("tags"); raw != "" {
		tags = config.ParseTags(raw)
	}
	return Query{ProjectID: strings.TrimSpace(q.Get("project_id")), EnvironmentID: strings.TrimSpace(q.Get("environment_id")), Page: page, Size: size, Tags: tags}
}
func ParseRequestQuery(r *http.Request) Query { return ParseQuery(r) }
func boolQuery(r *http.Request, key string, def bool) bool {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	b, e := strconv.ParseBool(v)
	if e != nil {
		return def
	}
	return b
}
