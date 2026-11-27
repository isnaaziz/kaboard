package model

type Payload struct {
	Format string `json:"format"`
	Text   string `json:"text"`
	Size   int    `json:"size"`

	SchemaID int    `json:"schemaId,omitempty"`
	Raw      string `json:"raw,omitempty"`
}

type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Message struct {
	Partition int32    `json:"partition"`
	Offset    int64    `json:"offset"`
	Timestamp int64    `json:"timestamp"`
	Key       Payload  `json:"key"`
	Value     Payload  `json:"value"`
	Headers   []Header `json:"headers"`
}

type PartitionProgress struct {
	Partition int32 `json:"partition"`
	From      int64 `json:"from"`
	To        int64 `json:"to"`
	Current   int64 `json:"current"`
	Done      bool  `json:"done"`
}

type Progress struct {
	Scanned    int64               `json:"scanned"`
	Matched    int                 `json:"matched"`
	Partitions []PartitionProgress `json:"partitions"`
}

type ProduceRecord struct {
	Key           *string  `json:"key"`
	Value         *string  `json:"value"`
	KeyEncoding   string   `json:"keyEncoding"`
	ValueEncoding string   `json:"valueEncoding"`
	Headers       []Header `json:"headers"`
	Partition     *int32   `json:"partition"`
}

type Produced struct {
	Partition int32 `json:"partition"`
	Offset    int64 `json:"offset"`
}
