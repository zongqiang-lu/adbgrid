package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"log"

	"github.com/electricbubble/gadb"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"AdbGrid/internal/adb"
	"AdbGrid/internal/coord"
	"AdbGrid/internal/grid"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("adbgrid-mcp: ")

	client, err := adb.NewClient()
	if err != nil {
		log.Fatalf("Failed to connect to ADB server: %v", err)
	}

	s := server.NewMCPServer(
		"AdbGrid",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithInstructions(`AdbGrid enables AI agents to automate Android devices via ADB using percentage-based coordinate grid overlays.

WORKFLOW:
1. Call list_devices to find target device
2. Call screenshot to capture screen with grid overlay (returns image AI can see)
3. Read grid coordinates from the image, specify percentage positions (0-100)
4. Call tap/swipe/type_text/send_key to interact with the device

All coordinates are in percentage (0-100) for device-agnostic positioning.`),
	)

	registerTools(s, client)

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func registerTools(s *server.MCPServer, client *gadb.Client) {
	// 1. list_devices
	s.AddTool(mcp.NewTool("list_devices",
		mcp.WithDescription("List connected ADB devices"),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:        "List Devices",
			ReadOnlyHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		devices, err := adb.ListDevices(client)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to list devices: %v", err)), nil
		}
		return mcp.NewToolResultJSON(devices)
	})

	// 2. get_device_info
	s.AddTool(mcp.NewTool("get_device_info",
		mcp.WithDescription("Get detailed information about a specific device"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:        "Get Device Info",
			ReadOnlyHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		serial := mcp.ParseString(req, "serial", "")
		if serial == "" {
			return mcp.NewToolResultError("serial is required"), nil
		}
		dev, err := adb.FindDevice(client, serial)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Device not found: %v", err)), nil
		}
		w, h, _ := adb.GetScreenSize(dev)
		model, _ := dev.Model()
		product, _ := dev.Product()
		state, _ := dev.State()

		info := map[string]any{
			"serial":  serial,
			"width":   w,
			"height":  h,
			"model":   model,
			"product": product,
			"state":   state,
		}
		return mcp.NewToolResultStructured(info, fmt.Sprintf("Device %s: %dx%d, model=%s", serial, w, h, model)), nil
	})

	// 3. get_screen_size
	s.AddTool(mcp.NewTool("get_screen_size",
		mcp.WithDescription("Get screen resolution of a device"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:        "Get Screen Size",
			ReadOnlyHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			w, h, err := adb.GetScreenSize(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get screen size: %v", err)), nil
			}
			result := map[string]any{"width": w, "height": h}
			return mcp.NewToolResultStructured(result, fmt.Sprintf("Screen size: %dx%d", w, h)), nil
		})
	})

	// 4. screenshot
	s.AddTool(mcp.NewTool("screenshot",
		mcp.WithDescription("Take screenshot with optional percentage grid overlay. Returns a PNG image the AI can see."),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithNumber("density_x", mcp.Description("Horizontal grid density (%%), 0=auto")),
		mcp.WithNumber("density_y", mcp.Description("Vertical grid density (%%), 0=auto")),
		mcp.WithInteger("opacity", mcp.Description("Grid line opacity 0-100"), mcp.DefaultNumber(50), mcp.Min(0), mcp.Max(100)),
		mcp.WithString("color", mcp.Description("Grid line hex color #RRGGBB")),
		mcp.WithBoolean("grayscale", mcp.Description("Enable grayscale preprocessing")),
		mcp.WithInteger("number_density", mcp.Description("Label every N grid lines"), mcp.DefaultNumber(2)),
		mcp.WithInteger("number_decimal", mcp.Description("Decimal places for coordinate labels"), mcp.DefaultNumber(1)),
		mcp.WithInteger("number_size", mcp.Description("Font size for coordinate labels"), mcp.DefaultNumber(12)),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:        "Screenshot",
			ReadOnlyHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			w, h, err := adb.GetScreenSize(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get screen size: %v", err)), nil
			}
			pngData, err := adb.Screenshot(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Screenshot failed: %v", err)), nil
			}
			img, err := png.Decode(bytes.NewReader(pngData))
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Decode failed: %v", err)), nil
			}

			gp := grid.Params{
				DensityX:      mcp.ParseFloat64(req, "density_x", 0),
				DensityY:      mcp.ParseFloat64(req, "density_y", 0),
				GridOpacity:   mcp.ParseInt(req, "opacity", 50),
				GridColor:     mcp.ParseString(req, "color", "#ff0000"),
				NumberDensity: mcp.ParseInt(req, "number_density", 2),
				NumberDecimal: mcp.ParseInt(req, "number_decimal", 1),
				NumberSize:    mcp.ParseInt(req, "number_size", 12),
				NumberColor:   "#ff0000",
				NumberOpacity: 100,
				StrokeWidth:   1,
				StrokeColor:   "#ffffff",
				ColorMode:     "color",
			}
			if !mcp.ParseBoolean(req, "grayscale", true) {
				gp.ColorMode = "grayscale"
			}
			if gp.DensityX <= 0 || gp.DensityY <= 0 {
				gp.DensityX, gp.DensityY = grid.AdaptiveParams(w, h, gp)
			}

			renderer := grid.NewRenderer(gp, nil)
			resultImg, err := renderer.DrawGrid(img)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Grid rendering failed: %v", err)), nil
			}

			var buf bytes.Buffer
			if err := png.Encode(&buf, resultImg); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("PNG encode failed: %v", err)), nil
			}
			b64 := base64.StdEncoding.EncodeToString(buf.Bytes())

			return mcp.NewToolResultImage(
				fmt.Sprintf("Screenshot: %dx%d, grid: %.1f%%/%.1f%%", w, h, gp.DensityX, gp.DensityY),
				b64,
				"image/png",
			), nil
		})
	})

	// 5. tap
	s.AddTool(mcp.NewTool("tap",
		mcp.WithDescription("Tap at percentage coordinates (0-100) on the device screen"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithNumber("x", mcp.Required(), mcp.Description("X coordinate (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithNumber("y", mcp.Required(), mcp.Description("Y coordinate (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Tap",
			DestructiveHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			w, h, err := adb.GetScreenSize(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get screen size: %v", err)), nil
			}
			xPct := mcp.ParseFloat64(req, "x", 50)
			yPct := mcp.ParseFloat64(req, "y", 50)
			x, y := coord.PercentToAbsolute(xPct, yPct, w, h)
			if err := adb.Tap(dev, x, y); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Tap failed: %v", err)), nil
			}
			result := map[string]any{"x_pct": xPct, "y_pct": yPct, "x_pixel": x, "y_pixel": y}
			return mcp.NewToolResultStructured(result, fmt.Sprintf("Tapped at %.1f%%,%.1f%% (pixel %d,%d)", xPct, yPct, x, y)), nil
		})
	})

	// 6. swipe
	s.AddTool(mcp.NewTool("swipe",
		mcp.WithDescription("Swipe/drag at percentage coordinates (0-100) on the device screen"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithNumber("x1", mcp.Required(), mcp.Description("Start X (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithNumber("y1", mcp.Required(), mcp.Description("Start Y (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithNumber("x2", mcp.Required(), mcp.Description("End X (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithNumber("y2", mcp.Required(), mcp.Description("End Y (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithInteger("duration_ms", mcp.Description("Duration in milliseconds")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Swipe",
			DestructiveHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			w, h, err := adb.GetScreenSize(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get screen size: %v", err)), nil
			}
			x1Pct := mcp.ParseFloat64(req, "x1", 50)
			y1Pct := mcp.ParseFloat64(req, "y1", 50)
			x2Pct := mcp.ParseFloat64(req, "x2", 50)
			y2Pct := mcp.ParseFloat64(req, "y2", 50)
			dur := mcp.ParseInt(req, "duration_ms", 0)
			x1, y1 := coord.PercentToAbsolute(x1Pct, y1Pct, w, h)
			x2, y2 := coord.PercentToAbsolute(x2Pct, y2Pct, w, h)
			if err := adb.Swipe(dev, x1, y1, x2, y2, dur); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Swipe failed: %v", err)), nil
			}
			result := map[string]any{
				"x1_pct": x1Pct, "y1_pct": y1Pct, "x2_pct": x2Pct, "y2_pct": y2Pct,
				"x1_pixel": x1, "y1_pixel": y1, "x2_pixel": x2, "y2_pixel": y2,
				"duration_ms": dur,
			}
			return mcp.NewToolResultStructured(result, fmt.Sprintf("Swiped (%.1f%%,%.1f%%)→(%.1f%%,%.1f%%)", x1Pct, y1Pct, x2Pct, y2Pct)), nil
		})
	})

	// 7. type_text
	s.AddTool(mcp.NewTool("type_text",
		mcp.WithDescription("Input text on the device"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithString("text", mcp.Required(), mcp.Description("Text to input")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Type Text",
			DestructiveHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			text := mcp.ParseString(req, "text", "")
			if text == "" {
				return mcp.NewToolResultError("text is required"), nil
			}
			if err := adb.TypeText(dev, text); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Type text failed: %v", err)), nil
			}
			return mcp.NewToolResultText(fmt.Sprintf("Typed text on %s", mcp.ParseString(req, "serial", ""))), nil
		})
	})

	// 8. send_key
	s.AddTool(mcp.NewTool("send_key",
		mcp.WithDescription("Send a key event to the device (e.g. KEYCODE_HOME, KEYCODE_BACK, KEYCODE_APP_SWITCH)"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithString("keycode", mcp.Required(), mcp.Description("Android KeyCode (e.g. KEYCODE_HOME)")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "Send Key",
			DestructiveHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			key := mcp.ParseString(req, "keycode", "")
			if key == "" {
				return mcp.NewToolResultError("keycode is required"), nil
			}
			if err := adb.KeyEvent(dev, key); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Key event failed: %v", err)), nil
			}
			return mcp.NewToolResultText(fmt.Sprintf("Sent key event %s", key)), nil
		})
	})

	// 9. convert_coordinates
	s.AddTool(mcp.NewTool("convert_coordinates",
		mcp.WithDescription("Convert percentage coordinates (0-100) to pixel coordinates for a device"),
		mcp.WithString("serial", mcp.Required(), mcp.Description("Device serial number")),
		mcp.WithNumber("x_pct", mcp.Required(), mcp.Description("X coordinate (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithNumber("y_pct", mcp.Required(), mcp.Description("Y coordinate (0-100)"), mcp.Min(0), mcp.Max(100)),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:        "Convert Coordinates",
			ReadOnlyHint: boolPtr(true),
		}),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return withDevice(client, req, func(dev *gadb.Device) (*mcp.CallToolResult, error) {
			w, h, err := adb.GetScreenSize(dev)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get screen size: %v", err)), nil
			}
			xPct := mcp.ParseFloat64(req, "x_pct", 50)
			yPct := mcp.ParseFloat64(req, "y_pct", 50)
			x, y := coord.PercentToAbsolute(xPct, yPct, w, h)
			result := map[string]any{
				"x_pct": xPct, "y_pct": yPct,
				"x_pixel": x, "y_pixel": y,
				"width": w, "height": h,
			}
			return mcp.NewToolResultStructured(result,
				fmt.Sprintf("%.1f%%,%.1f%% = pixel %d,%d (screen %dx%d)", xPct, yPct, x, y, w, h)), nil
		})
	})
}

// withDevice finds the device and passes it to the handler.
func withDevice(client *gadb.Client, req mcp.CallToolRequest, fn func(dev *gadb.Device) (*mcp.CallToolResult, error)) (*mcp.CallToolResult, error) {
	serial := mcp.ParseString(req, "serial", "")
	if serial == "" {
		return mcp.NewToolResultError("serial is required"), nil
	}
	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Device not found: %v.\n\nRun list_devices to see available devices.", err)), nil
	}
	return fn(dev)
}

func boolPtr(b bool) *bool { return &b }
