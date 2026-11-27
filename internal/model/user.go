package model

import "time"

type Role string

const (
	RoleNone     Role = "none"
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

var ranks = map[Role]int{RoleNone: 0, RoleViewer: 1, RoleOperator: 2, RoleAdmin: 3}

func (r Role) Valid() bool {
	_, ok := ranks[r]
	return ok
}

func (r Role) Allows(need Role) bool {
	return ranks[r] >= ranks[need]
}

type Principal struct {
	Username string          `json:"username"`
	Role     Role            `json:"role"`
	Clusters map[string]Role `json:"clusters"`
}

func (p Principal) RoleFor(cluster string) Role {
	if p.Role == RoleAdmin {
		return RoleAdmin
	}
	if r, ok := p.Clusters[cluster]; ok {
		return r
	}
	return p.Role
}

func (p Principal) Can(cluster string, need Role) bool {
	return p.RoleFor(cluster).Allows(need)
}

func (p Principal) IsAdmin() bool {
	return p.Role == RoleAdmin
}

type User struct {
	Username          string            `json:"username"`
	PasswordHash      string            `json:"passwordHash"`
	Role              string            `json:"role"`
	Clusters          map[string]string `json:"clusters,omitempty"`
	Disabled          bool              `json:"disabled"`
	CreatedAt         time.Time         `json:"createdAt"`
	UpdatedAt         time.Time         `json:"updatedAt"`
	PasswordChangedAt time.Time         `json:"passwordChangedAt"`
}

type UserView struct {
	Username  string          `json:"username"`
	Role      Role            `json:"role"`
	Clusters  map[string]Role `json:"clusters"`
	Disabled  bool            `json:"disabled"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type UserInput struct {
	Username string          `json:"username"`
	Password string          `json:"password"`
	Role     Role            `json:"role"`
	Clusters map[string]Role `json:"clusters"`
	Disabled bool            `json:"disabled"`
}

type AuditEntry struct {
	Time    time.Time `json:"time"`
	User    string    `json:"user"`
	IP      string    `json:"ip"`
	Action  string    `json:"action"`
	Cluster string    `json:"cluster,omitempty"`
	Target  string    `json:"target,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	Status  int       `json:"status"`
}
