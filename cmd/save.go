package cmd

import (
	"flag"
	"fmt"
	"psmux-restore/internal/psmux"
	"psmux-restore/internal/state"
	"psmux-restore/internal/storage"
)

func RunSave(args []string) error {
	fs := flag.NewFlagSet("save", flag.ContinueOnError)
	name := fs.String("name", "", "save as a named snapshot")
	if err := fs.Parse(args); err != nil {
		return err
	}

	client, err := psmux.NewClient()
	if err != nil {
		return err
	}

	s, err := state.Capture(client)
	if err != nil {
		return err
	}

	path, err := storage.Save(s, *name)
	if err != nil {
		return err
	}

	// Count totals
	windows := 0
	panes := 0
	for _, sess := range s.Sessions {
		windows += len(sess.Windows)
		for _, w := range sess.Windows {
			panes += len(w.Panes)
		}
	}

	fmt.Printf("Saved %d sessions (%d windows, %d panes) to %s\n", len(s.Sessions), windows, panes, path)
	if *name != "" {
		fmt.Printf("Named snapshot: %s\n", *name)
	}
	return nil
}
