package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/electricbubble/gadb"

	"AdbGrid/internal/adb"
	"AdbGrid/internal/coord"
	"AdbGrid/internal/grid"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("")

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	// Create ADB client once
	client, err := adb.NewClient()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	switch cmd {
	case "devices":
		cmdDevices(client)
	case "info":
		cmdInfo(client, args)
	case "screenshot":
		cmdScreenshot(client, args)
	case "tap":
		cmdTap(client, args)
	case "swipe":
		cmdSwipe(client, args)
	case "text":
		cmdText(client, args)
	case "key":
		cmdKey(client, args)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`AdbGrid — Android Device Grid Controller v0.1

Usage:
  adbgrid devices                          List connected devices
  adbgrid info <serial>                    Show device info
  adbgrid screenshot [flags] <serial>      Take screenshot with grid overlay
  adbgrid tap <serial> <x%> <y%>           Tap at percentage coordinates
  adbgrid swipe <serial> <x1%> <y1%> <x2%> <y2%> [ms]  Swipe/drag
  adbgrid text <serial> <text>             Input text
  adbgrid key <serial> <KEYCODE>           Send key event
  adbgrid help                             Show this help

Screenshot flags:
  --density-x <val>    Horizontal grid density (%) (default: auto)
  --density-y <val>    Vertical grid density (%) (default: auto)
  --opacity <val>      Grid line opacity 0-100 (default: 50)
  --color <hex>        Grid line color #RRGGBB (default: #ff0000)
  --number-density <n> Label every N lines (default: 2)
  --number-decimal <n> Decimal places (default: 1)
  --number-size <n>    Font size (default: 12)
  --grayscale          Enable grayscale (default: true)
  --output, -o <file>  Output PNG file path

Examples:
  adbgrid screenshot emulator-5556 -o screen.png
  adbgrid screenshot --density-x 10 --density-y 10 emulator-5556 -o screen.png
  adbgrid tap emulator-5556 50 50
  adbgrid swipe emulator-5556 50 90 50 10 500
  adbgrid key emulator-5556 KEYCODE_HOME
`)
}

// --- Commands ---

func cmdDevices(client *gadb.Client) {
	devices, err := adb.ListDevices(client)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	if len(devices) == 0 {
		fmt.Println("No devices connected.")
		return
	}

	fmt.Printf("%-24s %-10s %-10s %s\n", "Serial", "Status", "Resolution", "Model")
	fmt.Println(strings.Repeat("-", 70))
	for _, d := range devices {
		res := fmt.Sprintf("%dx%d", d.Width, d.Height)
		if d.Width == 0 {
			res = "-"
		}
		fmt.Printf("%-24s %-10s %-10s %s\n", d.Serial, d.Status, res, d.Model)
	}
}

func cmdInfo(client *gadb.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("Usage: adbgrid info <serial>")
	}
	serial := args[0]
	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	w, h, err := adb.GetScreenSize(dev)
	if err != nil {
		w, h = 0, 0
	}

	fmt.Printf("Serial:  %s\n", serial)
	fmt.Printf("Size:    %dx%d\n", w, h)
	model, _ := dev.Model()
	if model != "" {
		fmt.Printf("Model:   %s\n", model)
	}
	product, _ := dev.Product()
	if product != "" {
		fmt.Printf("Product: %s\n", product)
	}
	state, _ := dev.State()
	fmt.Printf("State:   %s\n", state)
}

func cmdScreenshot(client *gadb.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("Usage: adbgrid screenshot [flags] <serial>")
	}

	// The serial is the first argument, rest are flags
	serial := args[0]
	if strings.HasPrefix(serial, "-") {
		log.Fatal("Usage: adbgrid screenshot <serial> [flags]")
	}

	// Parse flags from remaining args
	flagArgs := args[1:]

	fs := flag.NewFlagSet("screenshot", flag.ExitOnError)
	densityX := fs.Float64("density-x", 0, "")
	densityY := fs.Float64("density-y", 0, "")
	opacity := fs.Int("opacity", 50, "")
	color := fs.String("color", "#ff0000", "")
	numDensity := fs.Int("number-density", 2, "")
	numDecimal := fs.Int("number-decimal", 1, "")
	numSize := fs.Int("number-size", 12, "")
	grayscale := fs.Bool("grayscale", true, "")
	output := fs.String("output", "", "")
	fs.StringVar(output, "o", "", "")

	fs.Parse(flagArgs)

	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Get screen size
	w, h, err := adb.GetScreenSize(dev)
	if err != nil {
		log.Fatalf("Error getting screen size: %v", err)
	}

	// Take screenshot
	pngData, err := adb.Screenshot(dev)
	if err != nil {
		log.Fatalf("Screenshot failed: %v", err)
	}

	// Decode PNG
	img, err := png.Decode(strings.NewReader(string(pngData)))
	if err != nil {
		log.Fatalf("Decode screenshot failed: %v", err)
	}

	// Build grid params
	gp := grid.Params{
		DensityX:      *densityX,
		DensityY:      *densityY,
		GridOpacity:   *opacity,
		GridColor:     *color,
		NumberDensity: *numDensity,
		NumberDecimal: *numDecimal,
		NumberSize:    *numSize,
		NumberColor:   "#ff0000",
		NumberOpacity: 100,
		StrokeWidth:   1,
		StrokeColor:   "#ffffff",
		ColorMode:     "color",
	}

	if *grayscale {
		gp.ColorMode = "grayscale"
	}

	// Adaptive density if not explicitly set
	if *densityX <= 0 || *densityY <= 0 {
		gp.DensityX, gp.DensityY = grid.AdaptiveParams(w, h, gp)
	}

	// Draw grid
	renderer := grid.NewRenderer(gp, nil)
	result, err := renderer.DrawGrid(img)
	if err != nil {
		log.Fatalf("Grid rendering failed: %v", err)
	}

	// Encode and output
	outPath := *output
	if outPath == "" {
		outPath = serial + "_grid.png"
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		log.Fatalf("Create output file failed: %v", err)
	}
	defer outFile.Close()

	if err := png.Encode(outFile, result); err != nil {
		log.Fatalf("Encode output PNG failed: %v", err)
	}

	fmt.Printf("Screenshot saved: %s (%dx%d, grid: %.1f%%/%.1f%%)\n",
		outPath, w, h, gp.DensityX, gp.DensityY)
}

func cmdTap(client *gadb.Client, args []string) {
	if len(args) < 3 {
		log.Fatal("Usage: adbgrid tap <serial> <x%> <y%>")
	}
	serial := args[0]
	xPct, _ := strconv.ParseFloat(args[1], 64)
	yPct, _ := strconv.ParseFloat(args[2], 64)

	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	w, h, err := adb.GetScreenSize(dev)
	if err != nil {
		log.Fatalf("Error getting screen size: %v", err)
	}

	x, y := coord.PercentToAbsolute(xPct, yPct, w, h)
	if err := adb.Tap(dev, x, y); err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Tapped at %.1f%%, %.1f%% → pixel (%d, %d) on %s\n",
		xPct, yPct, x, y, serial)
}

func cmdSwipe(client *gadb.Client, args []string) {
	if len(args) < 5 {
		log.Fatal("Usage: adbgrid swipe <serial> <x1%> <y1%> <x2%> <y2%> [ms]")
	}
	serial := args[0]
	x1Pct, _ := strconv.ParseFloat(args[1], 64)
	y1Pct, _ := strconv.ParseFloat(args[2], 64)
	x2Pct, _ := strconv.ParseFloat(args[3], 64)
	y2Pct, _ := strconv.ParseFloat(args[4], 64)

	durationMs := 0
	if len(args) >= 6 {
		durationMs, _ = strconv.Atoi(args[5])
	}

	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	w, h, err := adb.GetScreenSize(dev)
	if err != nil {
		log.Fatalf("Error getting screen size: %v", err)
	}

	x1, y1 := coord.PercentToAbsolute(x1Pct, y1Pct, w, h)
	x2, y2 := coord.PercentToAbsolute(x2Pct, y2Pct, w, h)

	if err := adb.Swipe(dev, x1, y1, x2, y2, durationMs); err != nil {
		log.Fatalf("Error: %v", err)
	}

	durStr := ""
	if durationMs > 0 {
		durStr = fmt.Sprintf(" over %dms", durationMs)
	}
	fmt.Printf("Swiped (%d,%d) → (%d,%d) on %s%s\n", x1, y1, x2, y2, serial, durStr)
}

func cmdText(client *gadb.Client, args []string) {
	if len(args) < 2 {
		log.Fatal("Usage: adbgrid text <serial> <text>")
	}
	serial := args[0]
	text := strings.Join(args[1:], " ")

	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	if err := adb.TypeText(dev, text); err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Typed text on %s\n", serial)
}

func cmdKey(client *gadb.Client, args []string) {
	if len(args) < 2 {
		log.Fatal("Usage: adbgrid key <serial> <KEYCODE>")
	}
	serial := args[0]
	key := args[1]

	dev, err := adb.FindDevice(client, serial)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	if err := adb.KeyEvent(dev, key); err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Sent key event %s on %s\n", key, serial)
}
