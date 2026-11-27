package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"kaboard/internal/kafka"
	"kaboard/internal/model"

	"github.com/go-chi/chi/v5"
)

func groups(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Groups(ctx)
}

func group(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return c.Group(ctx, chi.URLParam(r, "group"))
}

func deleteGroup(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return nil, c.DeleteGroup(ctx, chi.URLParam(r, "group"))
}

func resetOffsets(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[model.ResetOffsets](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", resetDetail(req))
	return nil, c.ResetOffsets(ctx, chi.URLParam(r, "group"), req)
}

func resetDetail(req model.ResetOffsets) string {
	target := req.Mode
	switch req.Mode {
	case "timestamp":
		target += " " + time.UnixMilli(req.Timestamp).UTC().Format(time.RFC3339)
	case "offset", "shift":
		target += fmt.Sprintf(" %d", req.Offset)
	}
	detail := fmt.Sprintf("topic %s → %s", req.Topic, target)
	if len(req.Partitions) > 0 {
		detail += fmt.Sprintf(" (partitions %v)", req.Partitions)
	}
	return detail
}
