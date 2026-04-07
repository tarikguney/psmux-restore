package state

import (
	"fmt"
	"os"
	"psmux-restore/internal/psmux"
)

// RestoreOptions controls restore behavior.
type RestoreOptions struct {
	Force bool // kill existing sessions that conflict
}

// RestoreSummary describes what was restored.
type RestoreSummary struct {
	SessionsCreated int
	SessionsSkipped int
	WindowsCreated  int
	PanesCreated    int
	Warnings        []string
}

func (rs *RestoreSummary) warn(format string, args ...any) {
	rs.Warnings = append(rs.Warnings, fmt.Sprintf(format, args...))
}

// Restore recreates the psmux state from a saved State object.
func Restore(client *psmux.Client, s *State, opts RestoreOptions) (*RestoreSummary, error) {
	summary := &RestoreSummary{}
	homeDir, _ := os.UserHomeDir()

	for _, sess := range s.Sessions {
		if err := restoreSession(client, sess, opts, summary, homeDir); err != nil {
			summary.warn("session %q: %v", sess.Name, err)
		}
	}
	return summary, nil
}

func restoreSession(client *psmux.Client, sess Session, opts RestoreOptions, summary *RestoreSummary, homeDir string) error {
	// Check for existing session
	if _, err := client.Run("has-session", "-t", sess.Name); err == nil {
		if !opts.Force {
			summary.warn("session %q already exists, skipping", sess.Name)
			summary.SessionsSkipped++
			return nil
		}
		if _, err := client.Run("kill-session", "-t", sess.Name); err != nil {
			return fmt.Errorf("kill existing session: %w", err)
		}
	}

	if len(sess.Windows) == 0 {
		summary.warn("session %q has no windows, skipping", sess.Name)
		return nil
	}

	// Create session with first window and its first pane
	firstWin := sess.Windows[0]
	firstDir := homeDir
	if len(firstWin.Panes) > 0 {
		firstDir = validDir(firstWin.Panes[0].Directory, homeDir, summary)
	}

	if _, err := client.Run("new-session", "-d", "-s", sess.Name, "-n", firstWin.Name, "-c", firstDir); err != nil {
		return fmt.Errorf("new-session: %w", err)
	}
	summary.SessionsCreated++
	summary.WindowsCreated++
	summary.PanesCreated++

	// Create additional panes in first window
	createExtraPanes(client, sess.Name, firstWin, homeDir, summary)

	// Apply layout for first window
	applyLayout(client, sess.Name, firstWin)

	// Create additional windows
	for i := 1; i < len(sess.Windows); i++ {
		win := sess.Windows[i]
		winDir := homeDir
		if len(win.Panes) > 0 {
			winDir = validDir(win.Panes[0].Directory, homeDir, summary)
		}

		target := fmt.Sprintf("%s:%d", sess.Name, win.Index)
		if _, err := client.Run("new-window", "-t", target, "-n", win.Name, "-c", winDir, "-d"); err != nil {
			summary.warn("new-window %s: %v", target, err)
			continue
		}
		summary.WindowsCreated++
		summary.PanesCreated++

		createExtraPanes(client, sess.Name, win, homeDir, summary)
		applyLayout(client, sess.Name, win)
	}

	// Send cd commands (belt-and-suspenders)
	for _, win := range sess.Windows {
		for _, pane := range win.Panes {
			dir := pane.Directory
			if !dirExists(dir) {
				continue
			}
			target := fmt.Sprintf("%s:%d.%d", sess.Name, win.Index, pane.Index)
			client.Run("send-keys", "-t", target, fmt.Sprintf("cd '%s'", dir), "Enter")
		}
	}

	// Rename windows (after layout, since split-window may reset names)
	for _, win := range sess.Windows {
		target := fmt.Sprintf("%s:%d", sess.Name, win.Index)
		client.Run("rename-window", "-t", target, win.Name)
	}

	// Restore environment variables
	for key, value := range sess.Environment {
		client.Run("set-environment", "-t", sess.Name, key, value)
	}

	// Select active window and panes
	for _, win := range sess.Windows {
		for _, pane := range win.Panes {
			if pane.Active {
				target := fmt.Sprintf("%s:%d.%d", sess.Name, win.Index, pane.Index)
				client.Run("select-pane", "-t", target)
			}
		}
		if win.Active {
			target := fmt.Sprintf("%s:%d", sess.Name, win.Index)
			client.Run("select-window", "-t", target)
		}
	}

	return nil
}

func createExtraPanes(client *psmux.Client, sessionName string, win Window, homeDir string, summary *RestoreSummary) {
	for i := 1; i < len(win.Panes); i++ {
		pane := win.Panes[i]
		dir := validDir(pane.Directory, homeDir, summary)
		target := fmt.Sprintf("%s:%d", sessionName, win.Index)
		if _, err := client.Run("split-window", "-t", target, "-c", dir); err != nil {
			summary.warn("split-window %s pane %d: %v", target, pane.Index, err)
			continue
		}
		summary.PanesCreated++
	}
}

func applyLayout(client *psmux.Client, sessionName string, win Window) {
	if win.Layout == "" {
		return
	}
	target := fmt.Sprintf("%s:%d", sessionName, win.Index)
	client.Run("select-layout", "-t", target, win.Layout)
}

func validDir(dir, fallback string, summary *RestoreSummary) string {
	if dirExists(dir) {
		return dir
	}
	summary.warn("directory %q does not exist, using %s", dir, fallback)
	return fallback
}

func dirExists(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
