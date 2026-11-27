package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"kaboard/internal/kafka"
	"kaboard/internal/model"
	"kaboard/internal/serde"

	"github.com/go-chi/chi/v5"
)

func (s *Server) clusters(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r)
	visible := []model.ClusterConfig{}
	for _, c := range s.reg.List() {
		if p.Can(c.Name, model.RoleViewer) {
			visible = append(visible, c)
		}
	}
	writeJSON(w, http.StatusOK, visible)
}

func (s *Server) saveCluster(w http.ResponseWriter, r *http.Request) {
	cfg, err := decode[model.ClusterConfig](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	original := chi.URLParam(r, "cluster")
	saved, err := s.reg.Save(original, cfg)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	annotate(r, saved.Name, strings.Join(saved.Brokers, ","))
	status := http.StatusOK
	if original == "" {
		status = http.StatusCreated
	}
	writeJSON(w, status, saved)
}

func (s *Server) deleteCluster(w http.ResponseWriter, r *http.Request) {
	if err := s.reg.Delete(chi.URLParam(r, "cluster")); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testConnection(w http.ResponseWriter, r *http.Request) {
	req, err := decode[struct {
		Original string              `json:"original"`
		Cluster  model.ClusterConfig `json:"cluster"`
	}](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	annotate(r, req.Cluster.Name, strings.Join(req.Cluster.Brokers, ","))
	start := time.Now()
	overview, err := s.reg.Test(r.Context(), req.Original, req.Cluster)
	if errors.Is(err, kafka.ErrInvalid) || errors.Is(err, kafka.ErrNotFound) {
		s.fail(w, r, err)
		return
	}
	result := map[string]any{"ok": err == nil, "latencyMs": time.Since(start).Milliseconds()}
	if err != nil {
		result["error"] = err.Error()
	} else {
		result["overview"] = overview
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) formats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, serde.Formats())
}

func overview(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Overview(ctx)
}

func health(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Health(ctx), nil
}

func disks(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Disks(ctx)
}
