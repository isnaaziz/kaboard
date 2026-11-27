package kafka

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"kaboard/internal/model"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"
)

func (c *Cluster) Overview(ctx context.Context) (model.Overview, error) {
	m, err := c.admin.BrokerMetadata(ctx)
	if err != nil {
		return model.Overview{}, err
	}
	brokers := make([]model.Broker, 0, len(m.Brokers))
	for _, b := range m.Brokers {
		brokers = append(brokers, model.Broker{ID: b.NodeID, Host: b.Host, Port: b.Port, Rack: deref(b.Rack), Controller: b.NodeID == m.Controller})
	}
	return model.Overview{ClusterID: m.Cluster, Controller: m.Controller, Brokers: brokers}, nil
}

func (c *Cluster) Topics(ctx context.Context) ([]model.TopicSummary, error) {
	list, err := c.topics.get(ctx, c.fetchTopics)
	if err != nil {
		return nil, err
	}
	return c.pending.apply(list), nil
}

func (c *Cluster) fetchTopics(ctx context.Context) ([]model.TopicSummary, error) {
	details, err := c.admin.ListTopicsWithInternal(ctx)
	if err != nil {
		return nil, err
	}
	starts, ends, err := c.watermarks(ctx, details.Names()...)
	if err != nil {
		return nil, err
	}
	sizes, _ := c.sizes.get(ctx, func(ctx context.Context) (logSizes, error) { return c.logSizes(ctx, details.TopicsSet()), nil })
	out := make([]model.TopicSummary, 0, len(details))
	for _, d := range details.Sorted() {
		out = append(out, summarize(d, starts, ends, sizes))
	}
	return out, nil
}

func (c *Cluster) Topic(ctx context.Context, name string) (model.Topic, error) {
	details, err := c.admin.ListTopicsWithInternal(ctx, name)
	if err != nil {
		return model.Topic{}, err
	}
	d, ok := details[name]
	if !ok || d.Err != nil {
		return model.Topic{}, notFound("topic", name, d.Err)
	}
	starts, ends, err := c.watermarks(ctx, name)
	if err != nil {
		return model.Topic{}, err
	}
	configs, err := c.topicConfigs(ctx, name)
	if err != nil {
		return model.Topic{}, err
	}
	sizes := c.logSizes(ctx, details.TopicsSet())
	parts := make([]model.Partition, 0, len(d.Partitions))
	for _, p := range d.Partitions.Sorted() {
		s, _ := starts.Lookup(name, p.Partition)
		e, _ := ends.Lookup(name, p.Partition)
		parts = append(parts, model.Partition{
			ID: p.Partition, Leader: p.Leader, Replicas: p.Replicas, ISR: p.ISR,
			Offline: p.OfflineReplicas, Start: s.Offset, End: e.Offset, Size: sizes.partition(name, p),
		})
	}
	return model.Topic{TopicSummary: summarize(d, starts, ends, sizes), PartitionList: parts, Configs: configs}, nil
}

func (c *Cluster) CreateTopic(ctx context.Context, req model.CreateTopic) (model.TopicSummary, error) {
	defer c.topicsChanged()
	if req.Name == "" {
		return model.TopicSummary{}, fmt.Errorf("%w: topic name is required", ErrInvalid)
	}
	if req.Partitions == 0 {
		req.Partitions = -1
	}
	if req.Replication == 0 {
		req.Replication = -1
	}
	resp, err := c.admin.CreateTopic(ctx, req.Partitions, req.Replication, req.Configs, req.Name)
	if err != nil {
		return model.TopicSummary{}, err
	}
	if errors.Is(resp.Err, kerr.TopicAlreadyExists) {
		return model.TopicSummary{}, fmt.Errorf("%w: topic %q already exists", ErrConflict, req.Name)
	}
	if err := wrap(resp.Err, resp.ErrMessage); err != nil {
		return model.TopicSummary{}, err
	}
	created := model.TopicSummary{Name: req.Name, Partitions: int(resp.NumPartitions), Replication: int(resp.ReplicationFactor)}
	c.pending.created(created)
	return created, nil
}

func (c *Cluster) topicsChanged() {
	c.topics.reset()
	c.sizes.reset()
}

func (c *Cluster) DeleteTopic(ctx context.Context, name string) error {
	defer c.topicsChanged()
	resp, err := c.admin.DeleteTopics(ctx, name)
	if err != nil {
		return err
	}
	if r := resp[name]; errors.Is(r.Err, kerr.UnknownTopicOrPartition) {
		return notFound("topic", name, r.Err)
	}
	if err := resp.Error(); err != nil {
		return err
	}
	c.pending.deleted(name)
	return nil
}

func (c *Cluster) SetPartitions(ctx context.Context, name string, count int) error {
	defer c.topicsChanged()
	current, err := c.Topic(ctx, name)
	if err != nil {
		return err
	}
	if count <= current.Partitions {
		return fmt.Errorf("%w: partitions can only be increased (currently %d)", ErrInvalid, current.Partitions)
	}
	resp, err := c.admin.UpdatePartitions(ctx, count, name)
	if err != nil {
		return err
	}
	r := resp[name]
	return wrap(r.Err, r.ErrMessage)
}

func (c *Cluster) PurgeTopic(ctx context.Context, name string) (int64, error) {
	defer c.topicsChanged()
	ends, err := c.admin.ListEndOffsets(ctx, name)
	if err != nil {
		return 0, err
	}
	if err := ends.Error(); err != nil {
		return 0, notFound("topic", name, err)
	}
	if _, ok := ends[name]; !ok {
		return 0, notFound("topic", name, nil)
	}
	starts, err := c.admin.ListStartOffsets(ctx, name)
	if err != nil {
		return 0, err
	}
	resp, err := c.admin.DeleteRecords(ctx, ends.Offsets())
	if err != nil {
		return 0, err
	}
	var purged int64
	for _, p := range resp[name] {
		if errors.Is(p.Err, kerr.PolicyViolation) {
			return 0, wrap(p.Err, "records can only be purged from topics with cleanup.policy=delete")
		}
		if p.Err != nil {
			return 0, p.Err
		}
		if s, ok := starts.Lookup(name, p.Partition); ok {
			purged += p.LowWatermark - s.Offset
		}
	}
	return purged, nil
}

func (c *Cluster) AlterTopicConfigs(ctx context.Context, name string, set map[string]*string) error {
	alters := make([]kadm.AlterConfig, 0, len(set))
	for k, v := range set {
		op := kadm.SetConfig
		if v == nil {
			op = kadm.DeleteConfig
		}
		alters = append(alters, kadm.AlterConfig{Op: op, Name: k, Value: v})
	}
	resp, err := c.admin.AlterTopicConfigs(ctx, alters, name)
	if err != nil {
		return err
	}
	for _, r := range resp {
		if r.Err != nil {
			return wrap(r.Err, r.ErrMessage)
		}
	}
	return nil
}

func (c *Cluster) topicConfigs(ctx context.Context, name string) ([]model.ConfigEntry, error) {
	rcs, err := c.admin.DescribeTopicConfigs(ctx, name)
	if err != nil {
		return nil, err
	}
	rc, err := rcs.On(name, nil)
	if err != nil {
		return nil, err
	}
	out := make([]model.ConfigEntry, 0, len(rc.Configs))
	for _, cfg := range rc.Configs {
		out = append(out, model.ConfigEntry{Name: cfg.Key, Value: cfg.MaybeValue(), Source: cfg.Source.String(), Sensitive: cfg.Sensitive})
	}
	slices.SortFunc(out, func(a, b model.ConfigEntry) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

func (c *Cluster) watermarks(ctx context.Context, topics ...string) (kadm.ListedOffsets, kadm.ListedOffsets, error) {
	if len(topics) == 0 {
		return kadm.ListedOffsets{}, kadm.ListedOffsets{}, nil
	}
	starts, err := c.admin.ListStartOffsets(ctx, topics...)
	if err != nil {
		return nil, nil, err
	}
	ends, err := c.admin.ListEndOffsets(ctx, topics...)
	return starts, ends, err
}

func summarize(d kadm.TopicDetail, starts, ends kadm.ListedOffsets, sizes logSizes) model.TopicSummary {
	s := model.TopicSummary{Name: d.Topic, Internal: d.IsInternal, Partitions: len(d.Partitions)}
	if sizes != nil {
		s.Size = new(int64)
	}
	for _, p := range d.Partitions {
		if size := sizes.partition(d.Topic, p); size != nil {
			*s.Size += *size
		}
		s.Replication = max(s.Replication, len(p.Replicas))
		if len(p.ISR) < len(p.Replicas) {
			s.UnderReplicated++
		}
		start, sok := starts.Lookup(d.Topic, p.Partition)
		end, eok := ends.Lookup(d.Topic, p.Partition)
		if sok && eok && start.Err == nil && end.Err == nil {
			s.Messages += end.Offset - start.Offset
		}
	}
	return s
}

// logSizes maps topic → partition → broker → bytes on disk.
type logSizes map[string]map[int32]map[int32]int64

// logSizes is best effort: brokers may deny DescribeLogDirs, in which case sizes are simply omitted.
func (c *Cluster) logSizes(ctx context.Context, set kadm.TopicsSet) logSizes {
	dirs, err := c.admin.DescribeAllLogDirs(ctx, set)
	if err != nil && len(dirs) == 0 {
		return nil
	}
	out := logSizes{}
	dirs.Each(func(d kadm.DescribedLogDir) {
		d.Topics.Each(func(p kadm.DescribedLogDirPartition) {
			if p.IsFuture {
				return
			}
			if out[p.Topic] == nil {
				out[p.Topic] = map[int32]map[int32]int64{}
			}
			if out[p.Topic][p.Partition] == nil {
				out[p.Topic][p.Partition] = map[int32]int64{}
			}
			out[p.Topic][p.Partition][p.Broker] = p.Size
		})
	})
	return out
}

func (s logSizes) partition(topic string, p kadm.PartitionDetail) *int64 {
	brokers, ok := s[topic][p.Partition]
	if !ok {
		return nil
	}
	if size, ok := brokers[p.Leader]; ok {
		return &size
	}
	var largest int64
	for _, size := range brokers {
		largest = max(largest, size)
	}
	return &largest
}
