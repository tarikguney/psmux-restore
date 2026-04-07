package psmux

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseSessionNames parses the output of `list-sessions`.
// Format: "name: N windows (created ...)"
// The -F flag is silently ignored by psmux list-sessions.
func ParseSessionNames(output string) []string {
	if output == "" {
		return nil
	}
	var names []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ": ", 2)
		if len(parts) >= 1 && parts[0] != "" {
			names = append(names, parts[0])
		}
	}
	return names
}

// WindowInfo holds parsed window data.
type WindowInfo struct {
	Index  int
	Name   string
	Active bool
	Layout string
}

// ParseWindows parses list-windows output with ||-delimited format.
// Expected format per line: index||name||active||layout
func ParseWindows(output string) ([]WindowInfo, error) {
	if output == "" {
		return nil, nil
	}
	var windows []WindowInfo
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "||")
		if len(fields) != 4 {
			return nil, fmt.Errorf("unexpected window line (got %d fields, want 4): %q", len(fields), line)
		}
		idx, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("invalid window index %q: %w", fields[0], err)
		}
		windows = append(windows, WindowInfo{
			Index:  idx,
			Name:   fields[1],
			Active: fields[2] == "1",
			Layout: fields[3],
		})
	}
	return windows, nil
}

// PaneInfo holds parsed pane data.
type PaneInfo struct {
	Index     int
	Directory string
	Active    bool
	Title     string
	Width     int
	Height    int
}

// ParsePanes parses list-panes output with ||-delimited format.
// Expected format per line: index||directory||active||title||width||height
func ParsePanes(output string) ([]PaneInfo, error) {
	if output == "" {
		return nil, nil
	}
	var panes []PaneInfo
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "||")
		if len(fields) != 6 {
			return nil, fmt.Errorf("unexpected pane line (got %d fields, want 6): %q", len(fields), line)
		}
		idx, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("invalid pane index %q: %w", fields[0], err)
		}
		w, err := strconv.Atoi(fields[4])
		if err != nil {
			return nil, fmt.Errorf("invalid pane width %q: %w", fields[4], err)
		}
		h, err := strconv.Atoi(fields[5])
		if err != nil {
			return nil, fmt.Errorf("invalid pane height %q: %w", fields[5], err)
		}
		panes = append(panes, PaneInfo{
			Index:     idx,
			Directory: fields[1],
			Active:    fields[2] == "1",
			Title:     fields[3],
			Width:     w,
			Height:    h,
		})
	}
	return panes, nil
}

// ParseEnvironment parses show-environment output.
// Format: KEY=VALUE (one per line). Lines starting with - are unset vars and are skipped.
func ParseEnvironment(output string) map[string]string {
	env := make(map[string]string)
	if output == "" {
		return env
	}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "-") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			env[parts[0]] = parts[1]
		}
	}
	return env
}
