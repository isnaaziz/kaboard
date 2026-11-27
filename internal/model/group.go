package model

type GroupSummary struct {
	Name         string   `json:"name"`
	State        string   `json:"state"`
	ProtocolType string   `json:"protocolType"`
	Coordinator  int32    `json:"coordinator"`
	Members      int      `json:"members"`
	Topics       []string `json:"topics"`
	Lag          int64    `json:"lag"`
	Error        string   `json:"error,omitempty"`
}

type TopicPartitions struct {
	Topic      string  `json:"topic"`
	Partitions []int32 `json:"partitions"`
}

type GroupMember struct {
	ID          string            `json:"id"`
	InstanceID  string            `json:"instanceId,omitempty"`
	ClientID    string            `json:"clientId"`
	Host        string            `json:"host"`
	Assignments []TopicPartitions `json:"assignments"`
}

type PartitionLag struct {
	Topic     string `json:"topic"`
	Partition int32  `json:"partition"`
	Committed int64  `json:"committed"`
	Start     int64  `json:"start"`
	End       int64  `json:"end"`
	Lag       int64  `json:"lag"`
	Member    string `json:"member,omitempty"`
	Error     string `json:"error,omitempty"`
}

type Group struct {
	GroupSummary
	Protocol   string         `json:"protocol"`
	MemberList []GroupMember  `json:"memberList"`
	Lags       []PartitionLag `json:"lags"`
}

type ResetOffsets struct {
	Topic      string  `json:"topic"`
	Partitions []int32 `json:"partitions"`
	Mode       string  `json:"mode"`
	Timestamp  int64   `json:"timestamp"`
	Offset     int64   `json:"offset"`
}
