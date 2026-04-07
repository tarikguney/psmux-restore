package cmd

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"psmux-restore/internal/psmux"
	"psmux-restore/internal/state"
	"psmux-restore/internal/storage"
	"strconv"
	"strings"
)

func RunRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	name := fs.String("name", "", "restore a named snapshot")
	pick := fs.Bool("pick", false, "interactive picker from available saves")
	force := fs.Bool("force", false, "kill existing sessions that conflict")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var s *state.State
	var err error

	switch {
	case *name != "":
		s, err = storage.LoadByName(*name)
	case *pick:
		s, err = interactivePick()
	default:
		s, err = storage.LoadLast()
	}
	if err != nil {
		return err
	}

	client, err := psmux.NewClient()
	if err != nil {
		return err
	}

	summary, err := state.Restore(client, s, state.RestoreOptions{Force: *force})
	if err != nil {
		return err
	}

	fmt.Printf("Restored %d sessions (%d windows, %d panes)\n",
		summary.SessionsCreated, summary.WindowsCreated, summary.PanesCreated)
	if summary.SessionsSkipped > 0 {
		fmt.Printf("Skipped %d sessions (already exist)\n", summary.SessionsSkipped)
	}
	for _, w := range summary.Warnings {
		fmt.Fprintf(os.Stderr, "  warning: %s\n", w)
	}
	return nil
}

func interactivePick() (*state.State, error) {
	saves, err := storage.List()
	if err != nil {
		return nil, err
	}
	if len(saves) == 0 {
		return nil, fmt.Errorf("no saves found")
	}

	fmt.Println("Available saves:")
	for i, s := range saves {
		ts := s.Timestamp.Local().Format("2006-01-02 15:04:05")
		if s.IsNamed {
			fmt.Printf("  %d. %s  (name: %s)\n", i+1, ts, s.Name)
		} else {
			fmt.Printf("  %d. %s  %s\n", i+1, ts, s.Name)
		}
	}
	fmt.Print("Enter number to restore (or 'q' to cancel): ")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	line = strings.TrimSpace(line)
	if line == "q" || line == "" {
		return nil, fmt.Errorf("cancelled")
	}

	n, err := strconv.Atoi(line)
	if err != nil || n < 1 || n > len(saves) {
		return nil, fmt.Errorf("invalid selection: %s", line)
	}

	return storage.LoadFile(saves[n-1].Path)
}
