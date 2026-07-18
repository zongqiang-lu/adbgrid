package adb

import (
	"fmt"
	"strings"

	"github.com/electricbubble/gadb"
)

// DeviceInfo holds device information for display.
type DeviceInfo struct {
	Serial string `json:"serial"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Status string `json:"status"`
	Model  string `json:"model,omitempty"`
}

// NewClient creates a new ADB client connecting to localhost:5037.
func NewClient() (*gadb.Client, error) {
	client, err := gadb.NewClient()
	if err != nil {
		return nil, fmt.Errorf("connect ADB server: %w", err)
	}
	return &client, nil
}

// ListDevices returns all connected devices with screen info.
func ListDevices(client *gadb.Client) ([]DeviceInfo, error) {
	devices, err := client.DeviceList()
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}

	var result []DeviceInfo
	for _, d := range devices {
		info := DeviceInfo{
			Serial: d.Serial(),
			Status: "device",
		}
		model, _ := d.Model()
		if model != "" {
			info.Model = model
		}
		// Try to get screen size
		w, h, err := getScreenSize(&d)
		if err == nil {
			info.Width = w
			info.Height = h
		}
		result = append(result, info)
	}

	if result == nil {
		result = []DeviceInfo{}
	}
	return result, nil
}

// FindDevice finds a device by serial number.
func FindDevice(client *gadb.Client, serial string) (*gadb.Device, error) {
	devices, err := client.DeviceList()
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	for _, d := range devices {
		if d.Serial() == serial {
			return &d, nil
		}
	}
	return nil, fmt.Errorf("device %s not found", serial)
}

// GetScreenSize queries the device for its screen resolution.
func GetScreenSize(device *gadb.Device) (int, int, error) {
	return getScreenSize(device)
}

func getScreenSize(device *gadb.Device) (int, int, error) {
	output, err := device.RunShellCommand("wm", "size")
	if err != nil {
		return 0, 0, fmt.Errorf("get screen size: %w", err)
	}

	// Parse "Physical size: 720x1280"
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "size:") {
			parts := strings.Split(line, ":")
			if len(parts) < 2 {
				continue
			}
			dims := strings.TrimSpace(parts[len(parts)-1])
			var w, h int
			if n, _ := fmt.Sscanf(dims, "%dx%d", &w, &h); n == 2 {
				return w, h, nil
			}
		}
	}

	return 0, 0, fmt.Errorf("could not parse screen size from: %s", output)
}

// Screenshot takes a screenshot and returns the raw PNG bytes.
func Screenshot(device *gadb.Device) ([]byte, error) {
	data, err := device.RunShellCommandWithBytes("screencap", "-p")
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	return data, nil
}

// Tap sends a tap event at the specified pixel coordinates.
func Tap(device *gadb.Device, x, y int) error {
	_, err := device.RunShellCommand("input", "tap",
		fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
	if err != nil {
		return fmt.Errorf("tap (%d,%d): %w", x, y, err)
	}
	return nil
}

// Swipe sends a swipe/drag event.
func Swipe(device *gadb.Device, x1, y1, x2, y2 int, durationMs int) error {
	args := []string{"swipe",
		fmt.Sprintf("%d", x1), fmt.Sprintf("%d", y1),
		fmt.Sprintf("%d", x2), fmt.Sprintf("%d", y2)}
	if durationMs > 0 {
		args = append(args, fmt.Sprintf("%d", durationMs))
	}
	_, err := device.RunShellCommand("input", args...)
	if err != nil {
		return fmt.Errorf("swipe: %w", err)
	}
	return nil
}

// TypeText inputs text on the device.
func TypeText(device *gadb.Device, text string) error {
	// Replace spaces with %s for ADB shell
	escaped := strings.ReplaceAll(text, " ", "%s")
	_, err := device.RunShellCommand("input", "text", escaped)
	if err != nil {
		return fmt.Errorf("type text: %w", err)
	}
	return nil
}

// KeyEvent sends a key event.
func KeyEvent(device *gadb.Device, key string) error {
	_, err := device.RunShellCommand("input", "keyevent", key)
	if err != nil {
		return fmt.Errorf("keyevent %s: %w", key, err)
	}
	return nil
}
