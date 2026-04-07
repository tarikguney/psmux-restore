# psmux-restore: Standalone Go CLI for Session Save/Restore

## Context

The user heavily uses psmux (tmux for Windows) and loses their entire workspace on computer restart. The existing `psmux-resurrect` plugin is insufficient and the psmux plugin infrastructure isn't reliable. This is a **standalone Go CLI tool** that saves and restores psmux session state by shelling out to psmux commands. Manual save only (no auto-save for now). No scrollback capture.

## CLI Interface

Single binary with subcommands:

```
psmux-restore save                    # Save current state (timestamped)
psmux-restore save --name my-layout   # Save as named snapshot
psmux-restore restore                 # Restore from most recent save
psmux-restore restore --name my-layout # Restore a named snapshot
psmux-restore restore --pick          # Interactive picker from available saves
psmux-restore list                    # List available saves
psmux-restore delete <id-or-name>     # Delete a save
```

User can optionally bind keys in `.psmux.conf`:
```
bind C-s run-shell 'psmux-restore save'
bind C-r run-shell 'psmux-restore restore'
```

## State Capture (What We Save)

All data gathered by shelling out to `psmux` commands:

| Data | Command |
|------|---------|
| Session names | `psmux list-sessions` (parse output) |
| Windows per session | `psmux list-windows -t SESSION -F '#{window_index}\|\|#{window_name}\|\|#{window_active}\|\|#{window_layout}'` |
| Panes per window | `psmux list-panes -t SESSION:WINDOW -F '#{pane_index}\|\|#{pane_current_path}\|\|#{pane_active}\|\|#{pane_title}\|\|#{pane_width}\|\|#{pane_height}'` |
| Global env vars | `psmux show-environment -g` |
| Session env vars | `psmux show-environment -t SESSION` |
| Global options | `psmux show-options -g` |

### Save JSON Schema (v1)

```json
{
  "version": 1,
  "timestamp": "2026-04-07T14:30:00Z",
  "name": null,
  "sessions": [{
    "name": "dev",
    "environment": { "FOO": "bar" },
    "windows": [{
      "index": 1,
      "name": "code",
      "active": true,
      "layout": "cb9e,221x67,0,0,1",
      "panes": [{
        "index": 1,
        "active": true,
        "directory": "C:/Users/abguney/src/project",
        "title": "project [main]",
        "width": 221,
        "height": 67
      }]
    }]
  }]
}
```

Data stored at `~/.psmux/restore/`:
```
~/.psmux/restore/
  last.json              # Copy of most recent save
  saves/
    20260407_143000.json  # Timestamped saves
    named_my-layout.json  # Named snapshots
```

## Restore Flow

1. **Load** -- Read `last.json` or specified save, validate version
2. **Create sessions** -- For each session: `psmux new-session -d -s "NAME" -n "FIRST_WINDOW" -c "FIRST_PANE_DIR"`
3. **Create windows** -- For each additional window: `psmux new-window -t "SESSION:INDEX" -n "NAME" -c "DIR" -d`
4. **Create panes** -- For each additional pane: `psmux split-window -t "SESSION:WINDOW" -c "DIR"`
5. **Apply layouts** -- `psmux select-layout -t "SESSION:WINDOW" "LAYOUT_STRING"`
6. **Set working dirs** -- `psmux send-keys -t "SESSION:WINDOW.PANE" "cd 'DIR'" Enter` (belt-and-suspenders with the `-c` flag)
7. **Rename windows** -- `psmux rename-window -t "SESSION:WINDOW" "NAME"` (after layout, since split-window may reset names)
8. **Restore env vars** -- `psmux set-environment -t SESSION KEY VALUE`
9. **Select active** -- `psmux select-window -t "SESSION:ACTIVE"` and `psmux select-pane -t "SESSION:WINDOW.ACTIVE"`
10. **Summary** -- Print what was restored

## Go Project Structure

```
psmux-restore/
  go.mod
  main.go              # CLI entry point, subcommand routing
  cmd/
    save.go            # Save subcommand
    restore.go         # Restore subcommand
    list.go            # List subcommand
    delete.go          # Delete subcommand
  internal/
    psmux/
      psmux.go         # psmux binary detection and command execution wrapper
      parse.go         # Parsers for list-sessions, list-windows, list-panes, show-options, show-environment
    state/
      state.go         # State structs (Session, Window, Pane) and JSON schema
      capture.go       # Orchestrates full state capture using psmux package
      restore.go       # Orchestrates full restore using psmux package
    storage/
      storage.go       # Save/load JSON files, manage saves directory, retention
```

### Key packages

- **`internal/psmux`** -- Thin wrapper around `os/exec` calls to the psmux binary. Handles binary detection (`psmux` or `pmux` or `tmux` on PATH), output parsing for each command format. All psmux interaction goes through here.
- **`internal/state`** -- Domain types (`State`, `Session`, `Window`, `Pane`) and the two orchestration functions: `Capture() (*State, error)` and `Restore(state *State) error`.
- **`internal/storage`** -- File I/O: save state as JSON, load from file, list saves, delete saves, manage `last.json` pointer.
- **`cmd/`** -- Thin subcommand handlers that wire together state + storage.

### Dependencies

- Standard library only (no external deps). `os/exec` for psmux, `encoding/json` for state, `flag` or bare `os.Args` for CLI parsing.
- No cobra/viper -- overkill for 4 subcommands.

## Edge Cases

- **Session/window names with spaces**: quote all arguments in psmux commands
- **Missing directories on restore**: detect, warn, fall back to home directory
- **Layout with changed pane IDs**: `select-layout` remaps after correct pane count exists
- **No psmux running on save**: detect and error clearly ("psmux server not running")
- **No saves exist on restore**: clear error message
- **Existing sessions on restore**: warn and skip (don't destroy running sessions) or offer `--force` to kill first

## Verification

1. Build: `go build -o psmux-restore.exe .`
2. Start psmux, create 2+ sessions with named windows, split panes, cd to different dirs
3. `psmux-restore save` -- check `~/.psmux/restore/last.json` contains all state
4. `psmux kill-server`
5. Start psmux fresh
6. `psmux-restore restore` -- verify sessions, windows, panes, names, dirs, layouts match
7. `psmux-restore list` -- shows the save
8. `psmux-restore save --name dev-layout` -- creates named snapshot
9. `psmux-restore restore --name dev-layout` -- restores from named
10. `psmux-restore delete <timestamp>` -- removes a save

## Implementation Order

1. `internal/psmux/psmux.go` -- binary detection, `Run()` wrapper
2. `internal/psmux/parse.go` -- parsers for all psmux output formats
3. `internal/state/state.go` -- type definitions
4. `internal/state/capture.go` -- full state capture
5. `internal/storage/storage.go` -- JSON file management
6. `cmd/save.go` + `cmd/list.go` -- save and verify we can list saves
7. `internal/state/restore.go` -- restore orchestration
8. `cmd/restore.go` + `cmd/delete.go` -- remaining subcommands
9. `main.go` -- wire it all together
10. Test end-to-end

## Future Enhancements (Not in Scope Now)

- **Auto-save**: Background loop or Windows Scheduled Task for periodic saves
- **Scrollback capture**: Optional pane content save/restore
- **Process restore hints**: Detect common long-running processes and offer to re-run them
- **Startup auto-restore**: Detect fresh psmux start and auto-restore or prompt
- **Save retention**: Auto-prune old timestamped saves beyond a configurable limit
