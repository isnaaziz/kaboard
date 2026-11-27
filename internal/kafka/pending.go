package kafka

import (
	"slices"
	"strings"
	"sync"
	"time"

	"kaboard/internal/model"
)

const pendingFor = 30 * time.Second

type pendingTopic struct {
	summary *model.TopicSummary
	until   time.Time
}

type pendingTopics struct {
	mu    sync.Mutex
	items map[string]pendingTopic
}

func (p *pendingTopics) created(s model.TopicSummary) {
	p.set(s.Name, &s)
}

func (p *pendingTopics) deleted(name string) {
	p.set(name, nil)
}

func (p *pendingTopics) set(name string, s *model.TopicSummary) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.items == nil {
		p.items = map[string]pendingTopic{}
	}
	p.items[name] = pendingTopic{summary: s, until: time.Now().Add(pendingFor)}
}

func (p *pendingTopics) apply(list []model.TopicSummary) []model.TopicSummary {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.items) == 0 {
		return list
	}
	present := make(map[string]bool, len(list))
	for _, t := range list {
		present[t.Name] = true
	}
	now := time.Now()
	out := slices.Clone(list)
	for name, pt := range p.items {
		settled := (pt.summary != nil) == present[name]
		if settled || now.After(pt.until) {
			delete(p.items, name)
			continue
		}
		if pt.summary == nil {
			out = slices.DeleteFunc(out, func(t model.TopicSummary) bool { return t.Name == name })
			continue
		}
		out = append(out, *pt.summary)
	}
	slices.SortFunc(out, func(a, b model.TopicSummary) int { return strings.Compare(a.Name, b.Name) })
	return out
}
