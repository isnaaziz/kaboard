package model

type ClusterConfig struct {
	Name     string   `json:"name"`
	Brokers  []string `json:"brokers"`
	ReadOnly bool     `json:"readOnly"`
	SASL     *SASL    `json:"sasl,omitempty"`
	TLS      *TLS     `json:"tls,omitempty"`

	SchemaRegistry *SchemaRegistry `json:"schemaRegistry,omitempty"`
}

type SchemaRegistry struct {
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type SASL struct {
	Mechanism string `json:"mechanism"`
	Username  string `json:"username"`
	Password  string `json:"password,omitempty"`
}

type TLS struct {
	Enabled            bool   `json:"enabled"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify"`
	CA                 string `json:"ca,omitempty"`
	Cert               string `json:"cert,omitempty"`
	Key                string `json:"key,omitempty"`
}

func (c ClusterConfig) Masked() ClusterConfig {
	return c.MapSecrets(func(string) string { return "" })
}

func (c ClusterConfig) WithSecretsFrom(old ClusterConfig) ClusterConfig {
	if c.SASL != nil && c.SASL.Password == "" && old.SASL != nil {
		s := *c.SASL
		s.Password = old.SASL.Password
		c.SASL = &s
	}
	if c.TLS != nil && c.TLS.Key == "" && old.TLS != nil {
		t := *c.TLS
		t.Key = old.TLS.Key
		c.TLS = &t
	}
	if c.SchemaRegistry != nil && c.SchemaRegistry.Password == "" && old.SchemaRegistry != nil {
		r := *c.SchemaRegistry
		r.Password = old.SchemaRegistry.Password
		c.SchemaRegistry = &r
	}
	return c
}

func (c ClusterConfig) MapSecrets(fn func(string) string) ClusterConfig {
	if c.SASL != nil {
		s := *c.SASL
		s.Password = fn(s.Password)
		c.SASL = &s
	}
	if c.TLS != nil {
		t := *c.TLS
		t.Key = fn(t.Key)
		c.TLS = &t
	}
	if c.SchemaRegistry != nil {
		r := *c.SchemaRegistry
		r.Password = fn(r.Password)
		c.SchemaRegistry = &r
	}
	return c
}

type Broker struct {
	ID         int32  `json:"id"`
	Host       string `json:"host"`
	Port       int32  `json:"port"`
	Rack       string `json:"rack,omitempty"`
	Controller bool   `json:"controller"`
}

type Overview struct {
	ClusterID  string   `json:"clusterId"`
	Controller int32    `json:"controller"`
	Brokers    []Broker `json:"brokers"`
}

type BrokerDisk struct {
	Broker       int32    `json:"broker"`
	Data         int64    `json:"data"`
	Total        int64    `json:"total"`
	Free         int64    `json:"free"`
	Dirs         int      `json:"dirs"`
	Error        string   `json:"error,omitempty"`
	GrowthPerSec *float64 `json:"growthPerSec,omitempty"`
	FullInSec    *float64 `json:"fullInSec,omitempty"`
	WindowSec    float64  `json:"windowSec"`
}
