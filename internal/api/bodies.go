package api

import "github.com/capikit/capiops/internal/store"

// What goes in a request or in an answer, and is not already of app.API.

type Password struct {
	Password string `json:"password"`
}

type Value struct {
	Value string `json:"value"`
}

type Started struct {
	ID int64 `json:"id"`
}

// Asked is the number of the request that something waits for, if it does.
type Asked struct {
	Approval int64 `json:"approval,omitempty"`
}

// Reason is why somebody refuses a request.
type Reason struct {
	Reason string `json:"reason,omitempty"`
}

// OldProject is one that is not in the list anymore.
type OldProject struct {
	Dir string `json:"dir,omitempty"` // where its files still are
}

// NewProject is what is said to create one.
type NewProject struct {
	Name string `json:"name"`
	// Dir is where it stays, when it is not with the others.
	Dir string `json:"dir,omitempty"`
}

// Server is one that is not in the project yet.
type Server struct {
	Address string `json:"address"`
	Port    int    `json:"port,omitempty"`
}

// Trust is what a person confirmed about a host.
type Trust struct {
	Trust string `json:"trust"`
}

// NewBackup is what a backup needs.
type NewBackup struct {
	Password string `json:"password"`
	Project  string `json:"project,omitempty"`
}

// User is what is said to create or edit one.
type User struct {
	Name     string         `json:"name,omitempty"`
	FullName string         `json:"full_name,omitempty"`
	Email    string         `json:"email,omitempty"`
	Access   []store.Access `json:"access"`
}

// UserAccess is what is said to change what one can do.
type UserAccess struct {
	Access []store.Access `json:"access"`
}

type Token struct {
	Token string `json:"token"`
}

// NewKey is what is said to create a key.
type NewKey struct {
	Name     string `json:"name"`
	ReadOnly bool   `json:"read_only,omitempty"`
}

// Schedule is what is said to create or edit one.
type Schedule struct {
	Name   string            `json:"name,omitempty"`
	Task   string            `json:"task"`
	Hosts  []string          `json:"hosts,omitempty"`
	Vars   map[string]string `json:"vars,omitempty"`
	When   string            `json:"when"`
	Paused bool              `json:"paused,omitempty"`
	// Reason is for who approves it, on protected hosts. It is not kept in it.
	Reason string `json:"reason,omitempty"`
}

func (x Schedule) stored() store.Schedule {
	return store.Schedule{Name: x.Name, Task: x.Task, Hosts: x.Hosts, Vars: x.Vars, When: x.When, Paused: x.Paused}
}

// ModuleNames are official modules. One can have the version, as in
// firewall@1.0.0.
type ModuleNames struct {
	Names []string `json:"names"`
}

// ModuleUse says whether the tasks can use a module.
type ModuleUse struct {
	Disabled bool `json:"disabled"`
}
