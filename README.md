# termplay

A powerful terminal-native music player written in Go. Browse your local music
library, search, manage a queue, and control playback with Vim-style key
bindings — all without leaving the terminal.

Built on:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI
- [mpv](https://mpv.io/) for audio (controlled via JSON IPC)
- pure Go, no CGO required

## Features

- Recursive scan of multiple library roots
- ID3 / FLAC / MP4 metadata extraction
- Vim-style key bindings, fully configurable
- Search by title / artist / album
- Play queue with shuffle and repeat modes
- Themable (default / solarized / monokai shipped)
- Single binary, no runtime deps besides `mpv`

## Requirements

- Go 1.22+ (built with 1.25)
- `mpv` installed and available on `PATH`
  - Linux: `apt install mpv` (or your distro equivalent)
  - macOS: `brew install mpv`
  - Windows: `scoop install mpv` / `winget install mpv`

## Install

### From source

```sh
go install github.com/example/termplay/cmd/termplay@latest
```

### Build locally

```sh
make build          # current platform
make build-all      # linux/darwin/windows x amd64/arm64
```

## Quick start

```sh
# Use the bundled example config
./termplay --config configs/termplay.example.yaml
```

A default config is created at:

- Linux: `~/.config/termplay/config.yaml`
- macOS: `~/Library/Application Support/termplay/config.yaml`
- Windows: `%APPDATA%\termplay\config.yaml`

See [`configs/termplay.example.yaml`](configs/termplay.example.yaml) for all
options.

## Key bindings (defaults)

| Key                | Action              |
|--------------------|---------------------|
| `space`            | Play / pause        |
| `n` / `p`          | Next / previous     |
| `>` / `<`          | Volume up / down    |
| `→` / `←`          | Seek ±5 s           |
| `shift+→` / `shift+←` | Seek ±30 s       |
| `/`                | Search              |
| `enter`            | Play selected       |
| `a`                | Add to queue        |
| `tab`              | Switch view         |
| `s`                | Toggle shuffle      |
| `r`                | Cycle repeat        |
| `?`                | Help                |
| `q` / `ctrl+c`     | Quit                |

All bindings can be remapped in the config.

## License

MIT — see [LICENSE](LICENSE).
