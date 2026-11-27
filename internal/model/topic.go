package model

type TopicSummary struct {
	Name            string `json:"name"`
	Internal        bool   `json:"internal"`
	Partitions      int    `json:"partitions"`
	Replication     int    `json:"replication"`
	UnderReplicated int    `json:"underReplicated"`
	Messages        int64  `json:"messages"`
	Size            *int64 `json:"size,omitempty"`
}

type Partition struct {
	ID       int32   `json:"id"`
	Leader   int32   `json:"leader"`
	Replicas []int32 `json:"replicas"`
	ISR      []int32 `json:"isr"`
	Offline  []int32 `json:"offline"`
	Start    int64   `json:"start"`
	End      int64   `json:"end"`
	Size     *int64  `json:"size,omitempty"`
}

type ConfigEntry struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Source    string `json:"source"`
	Sensitive bool   `json:"sensitive"`
}

type Topic struct {
	TopicSummary
	PartitionList []Partition   `json:"partitionList"`
	Configs       []ConfigEntry `json:"configs"`
}

type CreateTopic struct {
	Name        string             `json:"name"`
	Partitions  int32              `json:"partitions"`
	Replication int16              `json:"replication"`
	Configs     map[string]*string `json:"configs"`
}
