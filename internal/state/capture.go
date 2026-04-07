package state

import (
	"fmt"
	"os"
	"psmux-restore/internal/psmux"
	"time"
)

const (
	windowFormat = "#{window_index}||#{window_name}||#{window_active}||#{window_layout}"
	paneFormat   = "#{pane_index}||#{pane_current_path}||#{pane_active}||#{pane_title}||#{pane_width}||#{pane_height}"
)

// Capture queries psmux for the current state of all sessions.
func Capture(client *psmux.Client) (*State, error) {
	output, err := client.Run("list-sessions")
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions (is psmux server running?): %w", err)
	}

	sessionNames := psmux.ParseSessionNames(output)
	if len(sessionNames) == 0 {
		return nil, fmt.Errorf("no sessions found")
	}

	var sessions []Session
	for _, name := range sessionNames {
		session, err := captureSession(client, name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping session %q: %v\n", name, err)
			continue
		}
		sessions = append(sessions, *session)
	}

	return &State{
		Version:   SchemaVersion,
		Timestamp: time.Now().UTC(),
		Sessions:  sessions,
	}, nil
}

func captureSession(client *psmux.Client, name string) (*Session, error) {
	// Get windows
	output, err := client.Run("list-windows", "-t", name, "-F", windowFormat)
	if err != nil {
		return nil, fmt.Errorf("list-windows: %w", err)
	}
	windowInfos, err := psmux.ParseWindows(output)
	if err != nil {
		return nil, fmt.Errorf("parse windows: %w", err)
	}

	// Get session environment
	env := make(map[string]string)
	if envOutput, err := client.Run("show-environment", "-t", name); err == nil {
		env = psmux.ParseEnvironment(envOutput)
	}

	// Build windows with panes
	var windows []Window
	for _, wi := range windowInfos {
		window, err := captureWindow(client, name, wi)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping window %d in session %q: %v\n", wi.Index, name, err)
			continue
		}
		windows = append(windows, *window)
	}

	return &Session{
		Name:        name,
		Environment: env,
		Windows:     windows,
	}, nil
}

func captureWindow(client *psmux.Client, sessionName string, wi psmux.WindowInfo) (*Window, error) {
	target := fmt.Sprintf("%s:%d", sessionName, wi.Index)
	output, err := client.Run("list-panes", "-t", target, "-F", paneFormat)
	if err != nil {
		return nil, fmt.Errorf("list-panes for %s: %w", target, err)
	}
	paneInfos, err := psmux.ParsePanes(output)
	if err != nil {
		return nil, fmt.Errorf("parse panes for %s: %w", target, err)
	}

	var panes []Pane
	for _, pi := range paneInfos {
		panes = append(panes, Pane{
			Index:     pi.Index,
			Active:    pi.Active,
			Directory: pi.Directory,
			Title:     pi.Title,
			Width:     pi.Width,
			Height:    pi.Height,
		})
	}

	return &Window{
		Index:  wi.Index,
		Name:   wi.Name,
		Active: wi.Active,
		Layout: wi.Layout,
		Panes:  panes,
	}, nil
}
