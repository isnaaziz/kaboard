package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"kaboard/internal/kafka"
	"kaboard/internal/model"

	"github.com/go-chi/chi/v5"
)

func topics(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Topics(ctx)
}

func topic(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return c.Topic(ctx, chi.URLParam(r, "topic"))
}

func createTopic(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[model.CreateTopic](r)
	if err != nil {
		return nil, err
	}
	annotate(r, req.Name, fmt.Sprintf("partitions %d, replication %d", req.Partitions, req.Replication))
	return c.CreateTopic(ctx, req)
}

func deleteTopic(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return nil, c.DeleteTopic(ctx, chi.URLParam(r, "topic"))
}

func setPartitions(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[struct {
		Partitions int `json:"partitions"`
	}](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", fmt.Sprintf("partitions → %d", req.Partitions))
	return nil, c.SetPartitions(ctx, chi.URLParam(r, "topic"), req.Partitions)
}

func throughput(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return c.TopicThroughput(ctx, chi.URLParam(r, "topic")), nil
}

func purgeTopic(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	n, err := c.PurgeTopic(ctx, chi.URLParam(r, "topic"))
	if err != nil {
		return nil, err
	}
	annotate(r, "", fmt.Sprintf("%d messages purged", n))
	return map[string]int64{"purged": n}, nil
}

func alterConfigs(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[map[string]*string](r)
	if err != nil {
		return nil, err
	}
	changes := make([]string, 0, len(req))
	for k, v := range req {
		if v == nil {
			changes = append(changes, k+" reset")
		} else {
			changes = append(changes, k+"="+*v)
		}
	}
	slices.Sort(changes)
	annotate(r, "", strings.Join(changes, ", "))
	return nil, c.AlterTopicConfigs(ctx, chi.URLParam(r, "topic"), req)
}

func produce(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[[]model.ProduceRecord](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", fmt.Sprintf("%d records", len(req)))
	return c.Produce(ctx, chi.URLParam(r, "topic"), req)
}
