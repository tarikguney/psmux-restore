package state

import "time"

// SchemaVersion is the current save format version.
const SchemaVersion = 1

// State is the top-level save structure.
type State struct {
	Version   int       `json:"version"`
	Timestamp time.Time `json:"timestamp"`
	Name      *string   `json:"name"`
	Sessions  []Session `json:"sessions"`
}

// Session represents a psmux session.
type Session struct {
	Name        string            `json:"name"`
	Environment map[string]string `json:"environment"`
	Windows     []Window          `json:"windows"`
}

// Window represents a window within a session.
type Window struct {
	Index  int    `json:"index"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Layout string `json:"layout"`
	Panes  []Pane `json:"panes"`
}

// Pane represents a pane within a window.
type Pane struct {
	Index     int    `json:"index"`
	Active    bool   `json:"active"`
	Directory string `json:"directory"`
	Title     string `json:"title"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}
