package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"kaboard/internal/kafka"
	"kaboard/internal/model"

	"github.com/go-chi/chi/v5"
)

func principals(ctx context.Context, c *kafka.Cluster, _ *http.Request) (any, error) {
	return c.Principals(ctx)
}

func setCredential(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[model.KafkaCredential](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", req.Mechanism)
	return nil, c.SetCredential(ctx, chi.URLParam(r, "principal"), req)
}

func deletePrincipal(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	return nil, c.DeletePrincipal(ctx, chi.URLParam(r, "principal"))
}

func addGrant(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[model.KafkaGrant](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", grantDetail(req))
	return nil, c.AddGrant(ctx, chi.URLParam(r, "principal"), req)
}

func removeGrant(ctx context.Context, c *kafka.Cluster, r *http.Request) (any, error) {
	req, err := decode[model.KafkaGrant](r)
	if err != nil {
		return nil, err
	}
	annotate(r, "", grantDetail(req))
	return nil, c.RemoveGrant(ctx, chi.URLParam(r, "principal"), req)
}

func grantDetail(g model.KafkaGrant) string {
	return fmt.Sprintf("%s %s (%s) %s", g.Resource, g.Name, g.Pattern, strings.Join(g.Operations, ","))
}
