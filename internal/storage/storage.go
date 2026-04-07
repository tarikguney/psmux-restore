package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"psmux-restore/internal/state"
	"sort"
	"strings"
	"time"
)

// SaveInfo represents metadata about a saved state file.
type SaveInfo struct {
	Filename  string
	Name      string // display name
	Path      string
	IsNamed   bool
	Timestamp time.Time
}

// BaseDir returns the path to ~/.psmux/restore/
func BaseDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".psmux", "restore"), nil
}

// EnsureDirs creates ~/.psmux/restore/saves/ if needed.
func EnsureDirs() error {
	base, err := BaseDir()
	if err != nil {
		return err
	}
	return os.MkdirAll(filepath.Join(base, "saves"), 0755)
}

// Save writes a state to disk. Returns the primary save path.
func Save(s *state.State, name string) (string, error) {
	if err := EnsureDirs(); err != nil {
		return "", err
	}
	base, _ := BaseDir()

	if name != "" {
		s.Name = &name
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal state: %w", err)
	}

	// Always write timestamped save
	ts := s.Timestamp.Format("20060102_150405")
	tsPath := filepath.Join(base, "saves", ts+".json")
	if err := os.WriteFile(tsPath, data, 0644); err != nil {
		return "", fmt.Errorf("write timestamped save: %w", err)
	}

	// Write named save if requested
	var primaryPath string
	if name != "" {
		namedPath := filepath.Join(base, "saves", "named_"+name+".json")
		if err := os.WriteFile(namedPath, data, 0644); err != nil {
			return "", fmt.Errorf("write named save: %w", err)
		}
		primaryPath = namedPath
	} else {
		primaryPath = tsPath
	}

	// Always overwrite last.json
	lastPath := filepath.Join(base, "last.json")
	if err := os.WriteFile(lastPath, data, 0644); err != nil {
		return "", fmt.Errorf("write last.json: %w", err)
	}

	return primaryPath, nil
}

// LoadLast loads ~/.psmux/restore/last.json
func LoadLast() (*state.State, error) {
	base, err := BaseDir()
	if err != nil {
		return nil, err
	}
	return LoadFile(filepath.Join(base, "last.json"))
}

// LoadByName loads ~/.psmux/restore/saves/named_<name>.json
func LoadByName(name string) (*state.State, error) {
	base, err := BaseDir()
	if err != nil {
		return nil, err
	}
	return LoadFile(filepath.Join(base, "saves", "named_"+name+".json"))
}

// LoadByTimestamp loads ~/.psmux/restore/saves/<ts>.json
func LoadByTimestamp(ts string) (*state.State, error) {
	base, err := BaseDir()
	if err != nil {
		return nil, err
	}
	return LoadFile(filepath.Join(base, "saves", ts+".json"))
}

// LoadFile loads a state from any path.
func LoadFile(path string) (*state.State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}
	var s state.State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse save file: %w", err)
	}
	if s.Version != state.SchemaVersion {
		return nil, fmt.Errorf("unsupported save version %d (expected %d)", s.Version, state.SchemaVersion)
	}
	return &s, nil
}

// List returns all saves, sorted by time descending (newest first).
func List() ([]SaveInfo, error) {
	base, err := BaseDir()
	if err != nil {
		return nil, err
	}
	savesDir := filepath.Join(base, "saves")
	entries, err := os.ReadDir(savesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var saves []SaveInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info := SaveInfo{
			Filename: e.Name(),
			Path:     filepath.Join(savesDir, e.Name()),
		}
		base := strings.TrimSuffix(e.Name(), ".json")
		if strings.HasPrefix(base, "named_") {
			info.IsNamed = true
			info.Name = strings.TrimPrefix(base, "named_")
			// Use file mod time for named saves
			if fi, err := e.Info(); err == nil {
				info.Timestamp = fi.ModTime()
			}
		} else {
			info.Name = base
			// Parse timestamp from filename
			if t, err := time.ParseInLocation("20060102_150405", base, time.Local); err == nil {
				info.Timestamp = t
			} else if fi, err := e.Info(); err == nil {
				info.Timestamp = fi.ModTime()
			}
		}
		saves = append(saves, info)
	}

	sort.Slice(saves, func(i, j int) bool {
		return saves[i].Timestamp.After(saves[j].Timestamp)
	})
	return saves, nil
}

// Delete removes a save by its filename stem or name.
func Delete(idOrName string) error {
	base, err := BaseDir()
	if err != nil {
		return err
	}
	savesDir := filepath.Join(base, "saves")

	// Try exact filename (with or without .json)
	candidates := []string{
		filepath.Join(savesDir, idOrName+".json"),
		filepath.Join(savesDir, idOrName),
		filepath.Join(savesDir, "named_"+idOrName+".json"),
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return os.Remove(path)
		}
	}
	return fmt.Errorf("no save found matching %q", idOrName)
}
