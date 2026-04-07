package main

import (
	"fmt"
	"os"
	"psmux-restore/cmd"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "save":
		err = cmd.RunSave(os.Args[2:])
	case "restore":
		err = cmd.RunRestore(os.Args[2:])
	case "list":
		err = cmd.RunList(os.Args[2:])
	case "delete":
		err = cmd.RunDelete(os.Args[2:])
	case "help", "--help", "-h":
		printUsage()
		return
	case "version", "--version":
		fmt.Printf("psmux-restore v%s\n", version)
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `psmux-restore v%s - Save and restore psmux sessions

Usage:
  psmux-restore save [--name NAME]        Save current state
  psmux-restore restore [--name NAME]     Restore from most recent save
  psmux-restore restore --pick            Interactive picker
  psmux-restore restore --force           Kill conflicting sessions
  psmux-restore list                      List available saves
  psmux-restore delete <id-or-name>       Delete a save
  psmux-restore version                   Show version
  psmux-restore help                      Show this help
`, version)
}
