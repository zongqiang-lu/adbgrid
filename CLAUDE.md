# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
# Build CLI
cd AdbGrid && go build ./cmd/adbgrid

# List connected ADB devices
adbgrid devices

# Take screenshot with percentage grid overlay
adbgrid screenshot <serial> -o output.png

# Custom grid parameters
adbgrid screenshot <serial> --density-x 10 --density-y 10 --opacity 30 --grayscale=false -o output.png

# Tap at percentage coordinates
adbgrid tap <serial> 50 50

# Swipe
adbgrid swipe <serial> 50 90 50 10 500

# Key event
adbgrid key <serial> KEYCODE_HOME

# Input text
adbgrid text <serial> "hello world"
```

## Architecture

AdbGrid is a CLI tool that enables vision-capable AI to automate Android devices via ADB, using percentage-based coordinate grid overlays on screenshots.

### Layer Overview

```
cmd/adbgrid/main.go        — CLI entry: command dispatch + flag parsing
internal/adb/device.go     — ADB operations via electricbubble/gadb (pure Go TCP protocol)
internal/coord/convert.go  — Math: percentage ↔ pixel coordinate conversion
internal/grid/renderer.go  — Image processing: draw grid lines, labels, markers on screenshots
internal/grid/font.go      — Font loading (system CJK fonts → embedded Go font fallback)
```

### Data Flow

1. `main.go` parses CLI subcommand → calls adb layer
2. `adb` layer talks to ADB server at localhost:5037 via gadb library (pure Go TCP, no adb binary needed)
3. `Screenshot` command: adb gets PNG → `image.Decode` → `grid.Renderer.DrawGrid()` → `png.Encode` → output file
4. `Tap`/`Swipe` commands: parse percentage coords → `coord.PercentToAbsolute()` → adb sends `input tap/swipe` via ADB shell
5. Adaptive grid density targets ~50px between grid lines (clamped 1%-12%)

### Key Types

- `grid.Params` — all grid rendering parameters (density, opacity, color, number formatting, etc.)
- `grid.Marker` — optional ring+dot marker at a percentage coordinate
- `grid.Renderer` — draws grid; created via `NewRenderer(params, marker)`, main method `DrawGrid(image.Image)`
- `adb.DeviceInfo` — serial, width, height, status, model

### Dependencies

- `github.com/electricbubble/gadb` — pure Go ADB client protocol
- `golang.org/x/image` — TrueType font loading and text rendering for grid labels
- Standard library: `flag`, `image`, `image/png`, `image/draw`, `image/color`, `encoding/json`

### ADB Server Connection

The tool communicates with the ADB server on localhost:5037 via TCP directly (no `adb` binary required). The ADB server must be running (e.g., started by LDPlayer, Android Studio, or `adb start-server`).

## MCP Server (AI Agent Integration)

AdbGrid provides an MCP (Model Context Protocol) server so AI agents (Claude Code, Codex, Cursor, etc.) can directly use its capabilities as tools.

### Build

```bash
go build ./cmd/adbgrid-mcp     # produces adbgrid-mcp(.exe)
```

### Configuration

Place `.mcp.json` in the project root (already created):

```json
{
  "mcpServers": {
    "adbgrid": {
      "command": "${workspaceFolder}/adbgrid-mcp",
      "args": [],
      "cwd": "${workspaceFolder}",
      "tool_timeout_sec": 120
    }
  }
}
```

Claude Code and Codex auto-detect `.mcp.json` and load the tools on startup.

### MCP Tools

| Tool | Description |
|------|-------------|
| `list_devices` | List connected ADB devices |
| `get_device_info` | Get detailed device information |
| `get_screen_size` | Get screen resolution |
| `screenshot` | Take screenshot with optional percentage grid overlay (returns base64 PNG) |
| `tap` | Tap at percentage coordinates (0-100) |
| `swipe` | Swipe/drag gesture |
| `type_text` | Input text on device |
| `send_key` | Send key event (e.g. KEYCODE_HOME) |
| `convert_coordinates` | Convert percentage to pixel coordinates |

### Typical AI Agent Workflow

1. `list_devices` → find device serial
2. `screenshot` → capture screen with grid overlay → AI sees the image
3. Read grid coordinate labels from the image (e.g. `50.0x30.0`)
4. `tap` / `swipe` / `type_text` / `send_key` using percentage coords

### Skill Definition

A Claude Code skill is defined at `.claude/skills/adbgrid/SKILL.md` with detailed workflow guidance. When Claude Code detects intent to control an Android device, it auto-loads this skill.
