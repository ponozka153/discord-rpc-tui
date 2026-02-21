# Discord Rich Presence TUI

A simple terminal user interface for creating and displaying Discord Rich Presence statuses.

## Features

- **Create Statuses**: Add new Discord Rich Presence configurations with custom names and descriptions
- **Edit Statuses**: Modify existing statuses
- **Delete Statuses**: Remove statuses you no longer need
- **Persistent Storage**: Automatically saves your statuses to `config.json`
- **Resizing**: Automatically adapts depending on the terminal window dimensions

## Controls

### Menu View
- `↑/k` or `↓/j` - Navigate statuses
- `Enter` - Set Discord status
- `C` - Create new status
- `E` - Edit selected status
- `Delete/Backspace` - Delete selected status
- `Q/Esc/Ctrl+C` - Quit

### Settings View (Creating/Editing a status)
- `↑/k` or `↓/j` - Navigate fields
- `Enter/Space` - Edit field
- `S` - Save and return
- `Q/Esc/Ctrl+C` - Back to menu

### Editing Fields
- `Enter` - Save field
- `Esc` - Cancel
- `Ctrl+V` - Paste from clipboard
- `Backspace` - Delete character

## Dependencies

- `github.com/charmbracelet/bubbletea` - Terminal UI framework
- `github.com/charmbracelet/lipgloss` - Styling library
- `github.com/hugolgst/rich-go` - Discord RPC client
- `golang.design/x/clipboard` - Clipboard support
