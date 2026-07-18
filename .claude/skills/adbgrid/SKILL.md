---
name: adbgrid
description: Automate Android devices (phones, LDPlayer emulator) via ADB using percentage-based coordinates. Use when the user wants to control an Android device, take screenshots with grid overlays, tap/swipe at specific positions, input text, or send key events.
---

# AdbGrid — Android Device Grid Automation

AdbGrid connects to the ADB server (localhost:5037) and lets you automate Android devices using **percentage coordinates (0-100)**. All positions are device-agnostic — no need to know pixel resolutions.

## Tools

The MCP server `adbgrid-mcp` exposes these tools:

| Tool | Description |
|------|-------------|
| `list_devices` | List connected ADB devices |
| `get_device_info` | Get detailed device information |
| `get_screen_size` | Get screen resolution |
| `screenshot` | Take screenshot with optional percentage grid overlay |
| `tap` | Tap at percentage coordinates |
| `swipe` | Swipe/drag gesture |
| `type_text` | Input text |
| `send_key` | Send key event |
| `convert_coordinates` | Preview pixel coordinates for a percentage position |

## Workflow for AI Agents

### 1. List devices first
Always call `list_devices` to find the target device serial.

### 2. Screenshot with grid overlay
Call `screenshot` with the device serial. The grid overlay shows coordinate labels (e.g., `50.0x30.0`) at each grid intersection. **The grid lines divide the screen into evenly spaced sections** — read the labeled coordinates to decide where to tap/swipe.

Key screenshot parameters:
- `density_x`, `density_y` — grid density in % (default: auto, targeting ~50px spacing)
- `grayscale` — simplify the image for clearer grid visibility (default: true)
- `opacity` — grid line transparency 0-100 (default: 50)

### 3. Read coordinates from the grid
- Each grid intersection shows a label like `50.0x30.0`
- The first number is the X% (horizontal), second is Y% (vertical)
- Grid intersections repeat at regular intervals — estimate positions between lines

### 4. Interact using percentage coordinates
Call `tap`, `swipe`, `type_text`, or `send_key` using the coordinates you read from the grid.

### Coordinate System
- **X: 0–100** (left to right)
- **Y: 0–100** (top to bottom)
- `50, 50` = center of screen
- `0, 0` = top-left corner
- `100, 100` = bottom-right corner

### KeyCodes for `send_key`

| KeyCode | Action |
|---------|--------|
| `KEYCODE_HOME` | Go to home screen |
| `KEYCODE_BACK` | Go back |
| `KEYCODE_APP_SWITCH` | Open recent apps |
| `KEYCODE_VOLUME_UP` | Volume up |
| `KEYCODE_VOLUME_DOWN` | Volume down |
| `KEYCODE_POWER` | Power button |
| `KEYCODE_ENTER` | Enter/confirm |
| `KEYCODE_DEL` | Delete/backspace |
| `KEYCODE_SPACE` | Space |
| `KEYCODE_CLEAR` | Clear input field |

## Notes
- The ADB server must be running (LDPlayer starts it automatically, or run `adb start-server`)
- All coordinates are in **percentage (0-100)** — never use pixel values
- For `swipe`, a duration of 0 means instant, 500+ ms creates a slow drag
