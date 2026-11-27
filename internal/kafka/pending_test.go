package kafka

import (
	"slices"
	"testing"

	"kaboard/internal/model"
)

func names(list []model.TopicSummary) []string {
	out := make([]string, len(list))
	for i, t := range list {
		out[i] = t.Name
	}
	return out
}

func TestPendingTopics(t *testing.T) {
	stale := []model.TopicSummary{{Name: "alpha"}, {Name: "orders"}}
	var p pendingTopics
	p.created(model.TopicSummary{Name: "beta", Partitions: 3})
	p.deleted("orders")

	got := p.apply(stale)
	if want := []string{"alpha", "beta"}; !slices.Equal(names(got), want) {
		t.Fatalf("stale metadata: got %v, want %v", names(got), want)
	}
	if !slices.Equal(names(stale), []string{"alpha", "orders"}) {
		t.Fatalf("apply mutated the cached list: %v", names(stale))
	}

	fresh := []model.TopicSummary{{Name: "alpha"}, {Name: "beta", Partitions: 3, Messages: 7}}
	got = p.apply(fresh)
	if !slices.Equal(names(got), []string{"alpha", "beta"}) || got[1].Messages != 7 {
		t.Fatalf("fresh metadata should win: %+v", got)
	}
	if len(p.items) != 0 {
		t.Fatalf("settled entries should be dropped, left %v", p.items)
	}
}
