package cmd

import (
	"fmt"
	"psmux-restore/internal/storage"
)

func RunDelete(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: psmux-restore delete <id-or-name>")
	}
	id := args[0]
	if err := storage.Delete(id); err != nil {
		return err
	}
	fmt.Printf("Deleted save: %s\n", id)
	return nil
}
