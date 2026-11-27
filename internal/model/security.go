package model

type KafkaGrant struct {
	Resource   string   `json:"resource"`
	Name       string   `json:"name"`
	Pattern    string   `json:"pattern"`
	Operations []string `json:"operations"`
}

type KafkaUser struct {
	Name       string       `json:"name"`
	Mechanisms []string     `json:"mechanisms"`
	Grants     []KafkaGrant `json:"grants"`
}

type KafkaUsers struct {
	Users    []KafkaUser `json:"users"`
	ACLError string      `json:"aclError,omitempty"`
}

type KafkaCredential struct {
	Mechanism string `json:"mechanism"`
	Password  string `json:"password"`
}
