package cmd

import (
	"fmt"
	"psmux-restore/internal/storage"
)

func RunList(args []string) error {
	saves, err := storage.List()
	if err != nil {
		return err
	}
	if len(saves) == 0 {
		fmt.Println("No saves found.")
		return nil
	}

	fmt.Println("SAVES (newest first):")
	for _, s := range saves {
		ts := s.Timestamp.Local().Format("2006-01-02 15:04:05")
		if s.IsNamed {
			fmt.Printf("  %s  %s  (name: %s)\n", ts, s.Filename, s.Name)
		} else {
			fmt.Printf("  %s  %s\n", ts, s.Filename)
		}
	}
	return nil
}
