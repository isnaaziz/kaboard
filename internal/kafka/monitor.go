package kafka

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"kaboard/internal/model"

	"github.com/twmb/franz-go/pkg/kadm"
)

const (
	sampleEvery    = 5 * time.Second
	maxSampleEvery = time.Minute
	sampleLoad     = 4
	sampleTimeout  = 10 * time.Second
	historySize    = 720
	topicHistory   = 180
	trendSpan      = time.Minute
	idleAfter      = 10 * time.Minute
	lagThreshold   = 1000
	maxCells       = 2000
	topTopics      = 10
)

type sample struct {
	at          time.Time
	ends        map[string]int64
	committed   map[string]int64
	lags        map[string]int64
	groupTopics map[groupTopic]int64
	topicLags   map[string]int64
}

type groupTopic struct{ group, topic string }

type monitor struct {
	cluster     *Cluster
	mu          sync.Mutex
	running     bool
	lastAccess  time.Time
	window      []sample
	interval    time.Duration
	series      *ring[model.Point]
	topicSeries map[string]*ring[model.Point]
	maxBrokers  int
	health      model.Health
	groupLags   kadm.DescribedGroupLags
	groupsAt    time.Time
}

func newMonitor(c *Cluster) *monitor {
	return &monitor{cluster: c, interval: sampleEvery, series: newRing[model.Point](historySize), topicSeries: map[string]*ring[model.Point]{}}
}

func nextInterval(took time.Duration) time.Duration {
	return min(max(sampleEvery, took*sampleLoad), maxSampleEvery)
}

func (c *Cluster) Health(ctx context.Context) model.Health {
	c.monitor.touch(ctx, c.ctx)
	return c.monitor.snapshot()
}

func (c *Cluster) TopicThroughput(ctx context.Context, topic string) []model.Point {
	m := c.monitor
	m.touch(ctx, c.ctx)
	m.mu.Lock()
	defer m.mu.Unlock()
	if r := m.topicSeries[topic]; r != nil {
		return r.all()
	}
	return []model.Point{}
}

func (m *monitor) touch(ctx, background context.Context) {
	m.mu.Lock()
	m.lastAccess = time.Now()
	start := !m.running
	m.running = true
	empty := m.health.UpdatedAt == 0
	m.mu.Unlock()
	if empty {
		m.tick(ctx)
	}
	if start {
		go m.run(background)
	}
}

func (m *monitor) run(ctx context.Context) {
	timer := time.NewTimer(m.period())
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if m.stopIfIdle() {
				return
			}
			m.tick(ctx)
			timer.Reset(m.period())
		}
	}
}

func (m *monitor) period() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.interval
}

func (m *monitor) stopIfIdle() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Since(m.lastAccess) <= idleAfter {
		return false
	}
	m.running = false
	return true
}

func (m *monitor) recentGroups() (kadm.DescribedGroupLags, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.groupLags, m.running && !m.groupsAt.IsZero() && time.Since(m.groupsAt) < 2*m.interval
}

func (m *monitor) forgetGroups() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.groupsAt = time.Time{}
}

func (m *monitor) snapshot() model.Health {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.health
	h.Series = m.series.all()
	return h
}

func (m *monitor) tick(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, sampleTimeout)
	defer cancel()
	started := time.Now()
	meta, cur, groups, err := m.collect(ctx)

	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	m.interval = nextInterval(now.Sub(started))
	if err != nil {
		m.health.Status, m.health.Error, m.health.UpdatedAt = model.StatusCritical, err.Error(), now.UnixMilli()
		m.health.TopTopics, m.health.GroupList, m.health.Cells = orEmpty(m.health.TopTopics), orEmpty(m.health.GroupList), orEmpty(m.health.Cells)
		m.health.Checks = []model.Check{{ID: "reachable", Status: model.StatusCritical, Title: "Cluster unreachable", Detail: err.Error()}}
		return
	}
	m.maxBrokers = max(m.maxBrokers, len(meta.Brokers))
	m.groupLags, m.groupsAt = groups, now

	var prev *sample
	if len(m.window) > 0 {
		prev = &m.window[len(m.window)-1]
	}
	var oldest *sample
	if len(m.window) > 0 {
		oldest = &m.window[0]
	}

	h := model.Health{UpdatedAt: now.UnixMilli(), SampleEveryMs: m.interval.Milliseconds(), Brokers: len(meta.Brokers), ExpectedBrokers: m.maxBrokers, Controller: meta.Controller, Groups: len(groups)}
	rates := map[string]float64{}
	var produced, consumed float64
	if prev != nil {
		dt := cur.at.Sub(prev.at).Seconds()
		produced = rate(cur.ends, prev.ends, dt, rates)
		consumed = rate(cur.committed, prev.committed, dt, nil)
	}

	topics := m.topics(meta, rates, &h)
	slices.SortFunc(topics, func(a, b model.TopicRate) int {
		return cmp.Or(cmp.Compare(b.Rate, a.Rate), cmp.Compare(a.Name, b.Name))
	})
	h.TopTopics = topics[:min(len(topics), topTopics)]
	h.GroupList = m.groups(groups, cur, prev, oldest)

	var lag int64
	for _, l := range cur.lags {
		lag += l
	}
	if prev != nil {
		m.series.push(model.Point{T: now.UnixMilli(), Produced: produced, Consumed: consumed, Lag: lag})
		m.recordTopics(cur, prev, rates, now)
	}
	m.window = append(m.window, cur)
	for len(m.window) > 1 && now.Sub(m.window[0].at) > trendSpan {
		m.window = m.window[1:]
	}

	h.Checks = checks(h)
	h.Status = model.StatusGood
	for _, c := range h.Checks {
		h.Status = worst(h.Status, c.Status)
	}
	m.health = h
}

func (m *monitor) collect(ctx context.Context) (kadm.Metadata, sample, kadm.DescribedGroupLags, error) {
	cur := sample{at: time.Now(), ends: map[string]int64{}, committed: map[string]int64{}, lags: map[string]int64{}, groupTopics: map[groupTopic]int64{}, topicLags: map[string]int64{}}
	meta, err := m.cluster.admin.Metadata(ctx)
	if err != nil {
		return meta, cur, nil, err
	}
	var names []string
	for _, t := range meta.Topics {
		if !t.IsInternal && t.Err == nil {
			names = append(names, t.Topic)
		}
	}
	if len(names) > 0 {
		ends, err := m.cluster.admin.ListEndOffsets(ctx, names...)
		if err != nil {
			return meta, cur, nil, err
		}
		ends.Each(func(o kadm.ListedOffset) {
			if o.Err == nil {
				cur.ends[o.Topic] += o.Offset
			}
		})
	}
	listed, err := m.cluster.admin.ListGroups(ctx)
	if err != nil || len(listed) == 0 {
		return meta, cur, nil, err
	}
	lags, err := m.cluster.admin.Lag(ctx, listed.Groups()...)
	if err != nil {
		return meta, cur, nil, err
	}
	for name, l := range lags {
		for _, pl := range l.Lag.Sorted() {
			if pl.Commit.At >= 0 {
				cur.committed[name] += pl.Commit.At
				cur.groupTopics[groupTopic{name, pl.Topic}] += pl.Commit.At
			}
			if pl.Lag > 0 {
				cur.lags[name] += pl.Lag
				cur.topicLags[pl.Topic] += pl.Lag
			}
		}
	}
	return meta, cur, lags, nil
}

func (m *monitor) topics(meta kadm.Metadata, rates map[string]float64, h *model.Health) []model.TopicRate {
	out := make([]model.TopicRate, 0, len(meta.Topics))
	h.Cells = []model.PartitionCell{}
	for _, t := range meta.Topics.Sorted() {
		if t.IsInternal {
			continue
		}
		h.Topics++
		tr := model.TopicRate{Name: t.Topic, Rate: rates[t.Topic], Partitions: len(t.Partitions)}
		for _, p := range t.Partitions.Sorted() {
			h.Partitions++
			cell := model.PartitionCell{Topic: t.Topic, Partition: p.Partition, Leader: p.Leader, Replicas: len(p.Replicas), ISR: len(p.ISR), Status: model.StatusGood}
			switch {
			case p.Leader < 0:
				cell.Status = model.StatusCritical
				tr.Offline++
				h.Offline++
			case len(p.ISR) < len(p.Replicas):
				cell.Status = model.StatusWarning
				tr.UnderReplicated++
				h.UnderReplicated++
			}
			if len(h.Cells) < maxCells {
				h.Cells = append(h.Cells, cell)
			}
		}
		out = append(out, tr)
	}
	return out
}

func (m *monitor) groups(lags kadm.DescribedGroupLags, cur sample, prev, oldest *sample) []model.GroupHealth {
	out := make([]model.GroupHealth, 0, len(lags))
	for name, l := range lags {
		g := model.GroupHealth{Name: name, State: l.State, Members: len(l.Members), Lag: cur.lags[name]}
		if oldest != nil {
			if before, ok := oldest.lags[name]; ok {
				g.LagDelta = g.Lag - before
			}
		}
		if prev != nil {
			if before, ok := prev.committed[name]; ok {
				g.Rate = max(0, float64(cur.committed[name]-before)/cur.at.Sub(prev.at).Seconds())
			}
		}
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b model.GroupHealth) int {
		return cmp.Or(cmp.Compare(b.Lag, a.Lag), cmp.Compare(a.Name, b.Name))
	})
	return out
}

func (m *monitor) recordTopics(cur sample, prev *sample, produced map[string]float64, now time.Time) {
	consumed := map[string]float64{}
	dt := cur.at.Sub(prev.at).Seconds()
	for k, v := range cur.groupTopics {
		if before, ok := prev.groupTopics[k]; ok && v >= before && dt > 0 {
			consumed[k.topic] += float64(v-before) / dt
		}
	}
	for name := range m.topicSeries {
		if _, ok := cur.ends[name]; !ok {
			delete(m.topicSeries, name)
		}
	}
	for name := range cur.ends {
		p := model.Point{T: now.UnixMilli(), Produced: produced[name], Consumed: consumed[name], Lag: cur.topicLags[name]}
		if m.topicSeries[name] == nil {
			m.topicSeries[name] = newRing[model.Point](topicHistory)
		}
		m.topicSeries[name].push(p)
	}
}

func rate(cur, prev map[string]int64, dt float64, per map[string]float64) float64 {
	if dt <= 0 {
		return 0
	}
	var total float64
	for k, v := range cur {
		before, ok := prev[k]
		if !ok || v < before {
			continue
		}
		r := float64(v-before) / dt
		total += r
		if per != nil {
			per[k] = r
		}
	}
	return total
}

func checks(h model.Health) []model.Check {
	out := []model.Check{}
	add := func(id, status, title, detail string) {
		out = append(out, model.Check{ID: id, Status: status, Title: title, Detail: detail})
	}

	if h.Brokers < h.ExpectedBrokers {
		add("brokers", model.StatusCritical, "Broker offline", fmt.Sprintf("%d of %d brokers online", h.Brokers, h.ExpectedBrokers))
	} else {
		add("brokers", model.StatusGood, "Brokers online", fmt.Sprintf("%d brokers responding", h.Brokers))
	}

	if h.Controller < 0 {
		add("controller", model.StatusCritical, "No active controller", "the cluster has no elected controller")
	} else {
		add("controller", model.StatusGood, "Controller elected", fmt.Sprintf("broker %d is the active controller", h.Controller))
	}

	switch {
	case h.Offline > 0:
		add("partitions", model.StatusCritical, "Offline partitions", fmt.Sprintf("%d partitions have no leader", h.Offline))
	case h.UnderReplicated > 0:
		add("partitions", model.StatusWarning, "Under-replicated partitions", fmt.Sprintf("%d partitions are missing in-sync replicas", h.UnderReplicated))
	default:
		add("partitions", model.StatusGood, "Partitions healthy", fmt.Sprintf("%d partitions across %d topics fully replicated", h.Partitions, h.Topics))
	}

	var behind, rebalancing []string
	for _, g := range h.GroupList {
		if g.Lag > lagThreshold && g.LagDelta > 0 {
			behind = append(behind, g.Name)
		}
		if strings.Contains(g.State, "Rebalance") {
			rebalancing = append(rebalancing, g.Name)
		}
	}
	if len(behind) > 0 {
		add("lag", model.StatusWarning, "Consumers falling behind", fmt.Sprintf("lag is growing for %s", list(behind)))
	} else {
		add("lag", model.StatusGood, "Consumers keeping up", fmt.Sprintf("%d groups with no growing lag", h.Groups))
	}
	if len(rebalancing) > 0 {
		add("rebalance", model.StatusWarning, "Groups rebalancing", list(rebalancing))
	}
	return out
}

func list(names []string) string {
	if len(names) <= 3 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:3], ", "), len(names)-3)
}

func worst(a, b string) string {
	rank := map[string]int{model.StatusGood: 0, model.StatusWarning: 1, model.StatusCritical: 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
