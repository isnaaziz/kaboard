package model

const (
	StatusGood     = "good"
	StatusWarning  = "warning"
	StatusCritical = "critical"
)

type Point struct {
	T        int64   `json:"t"`
	Produced float64 `json:"produced"`
	Consumed float64 `json:"consumed"`
	Lag      int64   `json:"lag"`
}

type Check struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

type TopicRate struct {
	Name            string  `json:"name"`
	Rate            float64 `json:"rate"`
	Partitions      int     `json:"partitions"`
	UnderReplicated int     `json:"underReplicated"`
	Offline         int     `json:"offline"`
}

type GroupHealth struct {
	Name     string  `json:"name"`
	State    string  `json:"state"`
	Members  int     `json:"members"`
	Lag      int64   `json:"lag"`
	LagDelta int64   `json:"lagDelta"`
	Rate     float64 `json:"rate"`
}

type PartitionCell struct {
	Topic     string `json:"topic"`
	Partition int32  `json:"partition"`
	Leader    int32  `json:"leader"`
	Replicas  int    `json:"replicas"`
	ISR       int    `json:"isr"`
	Status    string `json:"status"`
}

type Health struct {
	Status          string          `json:"status"`
	UpdatedAt       int64           `json:"updatedAt"`
	SampleEveryMs   int64           `json:"sampleEveryMs"`
	Error           string          `json:"error,omitempty"`
	Brokers         int             `json:"brokers"`
	ExpectedBrokers int             `json:"expectedBrokers"`
	Controller      int32           `json:"controller"`
	Topics          int             `json:"topics"`
	Partitions      int             `json:"partitions"`
	UnderReplicated int             `json:"underReplicated"`
	Offline         int             `json:"offline"`
	Groups          int             `json:"groups"`
	Checks          []Check         `json:"checks"`
	Series          []Point         `json:"series"`
	TopTopics       []TopicRate     `json:"topTopics"`
	GroupList       []GroupHealth   `json:"groupList"`
	Cells           []PartitionCell `json:"cells"`
}
