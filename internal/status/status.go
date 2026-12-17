// Package status turns the container list into one row per managed service.
package status

import (
	"github.com/cloud-barista/ai-adm/internal/compose"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

// Row is the state of one managed service.
type Row struct {
	Service string `json:"service"`
	State   string `json:"state"`            // running, exited, ..., or absent
	Health  string `json:"health,omitempty"` // healthy, unhealthy, starting
	Ready   bool   `json:"ready"`
	Detail  string `json:"detail,omitempty"`
}

// Evaluate returns a row for every managed service, in start order. A service
// with no container is absent. A running service without a healthcheck counts
// as ready.
func Evaluate(cs []compose.Container) []Row {
	byService := map[string]compose.Container{}
	for _, c := range cs {
		byService[c.Service] = c
	}
	var rows []Row
	for _, s := range stack.Services() {
		c, ok := byService[s.Name]
		if !ok {
			rows = append(rows, Row{Service: s.Name, State: "absent", Detail: "not created"})
			continue
		}
		rows = append(rows, Row{
			Service: s.Name,
			State:   c.State,
			Health:  c.Health,
			Ready:   c.State == "running" && (c.Health == "" || c.Health == "healthy"),
			Detail:  c.Status,
		})
	}
	return rows
}

// AllReady reports whether every row is ready.
func AllReady(rows []Row) bool {
	for _, r := range rows {
		if !r.Ready {
			return false
		}
	}
	return len(rows) > 0
}
