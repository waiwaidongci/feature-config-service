package httpadapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/example/feature-config-service/internal/application"
	"github.com/example/feature-config-service/internal/domain"
	"github.com/example/feature-config-service/internal/infrastructure/logging"
	"github.com/example/feature-config-service/internal/infrastructure/metrics"
	"io"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	svc     *application.Service
	log     *logging.Logger
	metrics *metrics.Metrics
	started time.Time
}

func New(s *application.Service, l *logging.Logger, m *metrics.Metrics) *Server {
	return &Server{svc: s, log: l, metrics: m, started: time.Now()}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/metrics", s.metrics.Handler)
	mux.HandleFunc("/v1/projects", s.projects)
	mux.HandleFunc("/v1/environments", s.environments)
	mux.HandleFunc("/v1/flags", s.flags)
	mux.HandleFunc("/v1/flags/", s.flagRoutes)
	mux.HandleFunc("/v1/evaluate", s.evaluate)
	mux.Handle("/", http.FileServer(http.Dir("frontend")))
	return s.middleware(mux)
}
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.metrics.Inc()
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = fmt.Sprintf("req-%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Info("http_request", map[string]any{"method": r.Method, "path": r.URL.Path, "duration_ms": time.Since(start).Milliseconds(), "request_id": id})
	})
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "uptime": time.Since(s.started).String()})
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}
func decode(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return fmt.Errorf("empty body")
	}
	return json.Unmarshal(b, v)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, err error) {
	status := 500
	if err == domain.ErrNotFound || strings.Contains(err.Error(), domain.ErrNotFound.Error()) {
		status = 404
	} else if strings.Contains(err.Error(), domain.ErrConflict.Error()) {
		status = 409
	} else if strings.Contains(err.Error(), domain.ErrInvalid.Error()) {
		status = 400
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	var in struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	p := domain.Project{ID: in.ID, Name: in.Name, Description: in.Description}
	if err := s.svc.CreateProject(r.Context(), p); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) environments(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var in struct {
			ID        string `json:"id"`
			ProjectID string `json:"project_id"`
			Name      string `json:"name"`
		}
		if err := decode(r, &in); err != nil {
			writeErr(w, err)
			return
		}
		e := domain.Environment{ID: in.ID, ProjectID: in.ProjectID, Name: in.Name}
		if err := s.svc.CreateEnvironment(r.Context(), e); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 201, e)
		return
	}
	project := r.URL.Query().Get("project_id")
	out, err := s.svc.ListEnvironments(r.Context(), project)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) flags(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var in struct {
			ID            string           `json:"id"`
			ProjectID     string           `json:"project_id"`
			EnvironmentID string           `json:"environment_id"`
			Key           string           `json:"key"`
			Description   string           `json:"description"`
			Type          domain.ValueType `json:"type"`
			DefaultValue  any              `json:"default_value"`
			Rules         []domain.Rule    `json:"rules"`
		}
		if err := decode(r, &in); err != nil {
			writeErr(w, err)
			return
		}
		f := domain.Flag{ID: in.ID, ProjectID: in.ProjectID, EnvironmentID: in.EnvironmentID, Key: in.Key, Description: in.Description, Type: in.Type, DefaultValue: in.DefaultValue, Rules: in.Rules}
		if err := s.svc.CreateFlag(r.Context(), f); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, 201, f)
		return
	}
	out, err := s.svc.ListFlags(r.Context(), r.URL.Query().Get("project_id"), r.URL.Query().Get("environment_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) flagRoutes(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		w.WriteHeader(404)
		return
	}
	id := parts[2]
	if len(parts) == 3 && r.Method == "GET" {
		f, e := s.svc.GetFlag(r.Context(), id)
		if e != nil {
			writeErr(w, e)
			return
		}
		writeJSON(w, 200, f)
		return
	}
	if len(parts) >= 4 && parts[3] == "versions" {
		if len(parts) == 4 && r.Method == "POST" {
			var in struct {
				Value any           `json:"value"`
				Rules []domain.Rule `json:"rules"`
			}
			if e := decode(r, &in); e != nil {
				writeErr(w, e)
				return
			}
			v, e := s.svc.CreateVersion(r.Context(), id, domain.Version{Value: in.Value, Rules: in.Rules})
			if e != nil {
				writeErr(w, e)
				return
			}
			writeJSON(w, 201, v)
			return
		}
		if len(parts) == 4 && r.Method == "GET" {
			v, e := s.svc.ListVersions(r.Context(), id)
			if e != nil {
				writeErr(w, e)
				return
			}
			writeJSON(w, 200, v)
			return
		}
	}
	if len(parts) >= 4 && (parts[3] == "publish" || parts[3] == "rollback") && r.Method == "POST" {
		var in struct {
			Version       int    `json:"version"`
			EnvironmentID string `json:"environment_id"`
			Reason        string `json:"reason"`
		}
		if e := decode(r, &in); e != nil {
			writeErr(w, e)
			return
		}
		var rel domain.Release
		var e error
		if parts[3] == "rollback" {
			rel, e = s.svc.Rollback(r.Context(), id, in.Version, in.EnvironmentID)
		} else {
			rel, e = s.svc.Release(r.Context(), id, in.Version, in.EnvironmentID, in.Reason)
		}
		if e != nil {
			writeErr(w, e)
			return
		}
		writeJSON(w, 200, rel)
		return
	}
	if len(parts) >= 4 && parts[3] == "releases" {
		v, e := s.svc.ListReleases(r.Context(), id)
		if e != nil {
			writeErr(w, e)
			return
		}
		writeJSON(w, 200, v)
		return
	}
	w.WriteHeader(404)
}
func (s *Server) evaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	var in struct {
		FlagID        string            `json:"flag_id"`
		ProjectID     string            `json:"project_id,omitempty"`
		EnvironmentID string            `json:"environment_id,omitempty"`
		SubjectID     string            `json:"subject_id"`
		Tags          map[string]string `json:"tags"`
	}
	if e := decode(r, &in); e != nil {
		writeErr(w, e)
		return
	}
	res, e := s.svc.Evaluate(r.Context(), in.FlagID, domain.EvaluationContext{SubjectID: in.SubjectID, Tags: in.Tags})
	if e != nil {
		writeErr(w, e)
		return
	}
	etag := res.ETag
	h := sha256.Sum256([]byte(fmt.Sprintf("%v", res.Value)))
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(304)
		return
	}
	w.Header().Set("ETag", etag)
	res.ETag = hex.EncodeToString(h[:])
	writeJSON(w, 200, res)
}
func Serve(ctx context.Context, addr string, shutdownSeconds int, h http.Handler) error {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	errCh := make(chan error, 1)
	go func() {
		err := srv.ListenAndServe()
		if err == http.ErrServerClosed {
			err = nil
		}
		errCh <- err
	}()
	var serveErr error
	select {
	case serveErr = <-errCh:
		// server stopped before a signal (e.g. port error); no shutdown needed.
		return serveErr
	case <-ctx.Done():
		// signal received: perform graceful shutdown with a bounded deadline.
	}
	timeout := time.Duration(shutdownSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	shutCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		// Shutdown returns context.DeadlineExceeded if in-flight handlers
		// are still running when the deadline elapses. Drain whatever is
		// left so the process does not linger until the container kills it.
		_ = srv.Close()
		return err
	}
	return <-errCh
}
