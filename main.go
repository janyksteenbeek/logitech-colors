package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/sstallion/go-hid"
)

const (
	logitechVendorID = 0x046d
	gProProductID    = 0xc339
)

type rgb struct {
	r byte
	g byte
	b byte
}

type keyboard struct {
	info  *hid.DeviceInfo
	model string
}

var colorNames = map[string]rgb{
	"white":   {0xff, 0xff, 0xff},
	"black":   {0x00, 0x00, 0x00},
	"off":     {0x00, 0x00, 0x00},
	"red":     {0xff, 0x00, 0x00},
	"green":   {0x00, 0xff, 0x00},
	"blue":    {0x00, 0x00, 0xff},
	"cyan":    {0x00, 0xff, 0xff},
	"magenta": {0xff, 0x00, 0xff},
	"yellow":  {0xff, 0xff, 0x00},
	"orange":  {0xff, 0x80, 0x00},
	"purple":  {0x80, 0x00, 0xff},
	"pink":    {0xff, 0x40, 0x80},
}

func main() {
	var (
		colorArg = flag.String("color", "white", "RGB color as a name, RRGGBB, #RRGGBB, or 0xRRGGBB")
		list     = flag.Bool("list", false, "list supported connected keyboards and exit")
		serial   = flag.String("serial", "", "target a specific keyboard serial number")
		dryRun   = flag.Bool("dry-run", false, "detect and print reports without writing to the keyboard")
	)
	flag.Usage = usage
	flag.Parse()

	if err := hid.Init(); err != nil {
		exitf("initialize HID: %v", err)
	}
	defer hid.Exit()
	hid.SetOpenExclusive(false)

	keyboards := findKeyboards()
	if *list {
		printKeyboards(keyboards)
		return
	}

	color, err := parseColor(*colorArg)
	if err != nil {
		exitf("%v", err)
	}

	target, err := selectKeyboard(keyboards, *serial)
	if err != nil {
		exitf("%v", err)
	}

	reports := buildGProAllKeyReports(color)
	fmt.Printf("Connected: %s %s (%04x:%04x, serial %q)\n",
		target.info.MfrStr, target.info.ProductStr, target.info.VendorID, target.info.ProductID, target.info.SerialNbr)
	fmt.Printf("Setting %s to #%02x%02x%02x using %d HID reports\n",
		target.model, color.r, color.g, color.b, len(reports))

	if *dryRun {
		for i, report := range reports {
			fmt.Printf("report %02d: % x\n", i+1, report)
		}
		return
	}

	if err := writeReports(target.info, reports); err != nil {
		exitf("%v", err)
	}
}

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), `logitech-colors sets a connected Logitech G Pro keyboard to a fixed color.

Usage:
  logitech-colors [flags]

Examples:
  logitech-colors
  logitech-colors -color '#ffffff'
  logitech-colors -color ff8800
  logitech-colors -color blue
  logitech-colors -list

Flags:
`)
	flag.PrintDefaults()
}

func findKeyboards() []keyboard {
	var keyboards []keyboard
	seen := make(map[string]bool)
	err := hid.Enumerate(logitechVendorID, hid.ProductIDAny, func(info *hid.DeviceInfo) error {
		if info.ProductID != gProProductID {
			return nil
		}
		key := fmt.Sprintf("%04x:%04x:%s:%04x:%04x:%d", info.VendorID, info.ProductID, info.SerialNbr, info.UsagePage, info.Usage, info.InterfaceNbr)
		if seen[key] {
			return nil
		}
		seen[key] = true
		infoCopy := *info
		keyboards = append(keyboards, keyboard{
			info:  &infoCopy,
			model: "Logitech G Pro Keyboard",
		})
		return nil
	})
	if err != nil {
		exitf("enumerate HID devices: %v", err)
	}

	sort.SliceStable(keyboards, func(i, j int) bool {
		if keyboards[i].info.SerialNbr == keyboards[j].info.SerialNbr {
			return keyboards[i].info.Path < keyboards[j].info.Path
		}
		return keyboards[i].info.SerialNbr < keyboards[j].info.SerialNbr
	})
	return keyboards
}

func printKeyboards(keyboards []keyboard) {
	if len(keyboards) == 0 {
		fmt.Println("No supported Logitech G Pro keyboard found.")
		return
	}
	seen := make(map[string]bool)
	for _, keyboard := range keyboards {
		info := keyboard.info
		key := fmt.Sprintf("%04x:%04x:%s", info.VendorID, info.ProductID, info.SerialNbr)
		if seen[key] {
			continue
		}
		seen[key] = true
		fmt.Printf("%s: %s %s (%04x:%04x) serial=%q\n",
			keyboard.model, info.MfrStr, info.ProductStr, info.VendorID, info.ProductID,
			info.SerialNbr)
	}
}

func selectKeyboard(keyboards []keyboard, serial string) (keyboard, error) {
	if len(keyboards) == 0 {
		return keyboard{}, errors.New("no supported Logitech G Pro keyboard found")
	}

	var matches []keyboard
	for _, candidate := range keyboards {
		if serial == "" || candidate.info.SerialNbr == serial {
			matches = append(matches, candidate)
		}
	}
	if len(matches) == 0 {
		return keyboard{}, fmt.Errorf("no supported Logitech G Pro keyboard found with serial %q", serial)
	}

	for _, candidate := range matches {
		if isLightingInterface(candidate.info) {
			return candidate, nil
		}
	}
	return matches[0], nil
}

func isLightingInterface(info *hid.DeviceInfo) bool {
	return info.UsagePage == 0xff00 || info.UsagePage == 0xff43 || info.UsagePage == 0xff01
}

func parseColor(value string) (rgb, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if color, ok := colorNames[normalized]; ok {
		return color, nil
	}

	normalized = strings.TrimPrefix(normalized, "#")
	normalized = strings.TrimPrefix(normalized, "0x")
	if len(normalized) != 6 {
		return rgb{}, fmt.Errorf("invalid color %q: use a name or six hex digits like ff8800", value)
	}

	parsed, err := strconv.ParseUint(normalized, 16, 32)
	if err != nil {
		return rgb{}, fmt.Errorf("invalid color %q: %w", value, err)
	}

	return rgb{
		r: byte(parsed >> 16),
		g: byte(parsed >> 8),
		b: byte(parsed),
	}, nil
}

func writeReports(info *hid.DeviceInfo, reports [][]byte) error {
	if runtime.GOOS == "darwin" {
		if err := writeReportsUSBNoClaim(info.VendorID, info.ProductID, reports); err == nil {
			return nil
		}
	}

	device, err := hid.OpenPath(info.Path)
	if err != nil {
		if usbErr := writeReportsUSBNoClaim(info.VendorID, info.ProductID, reports); usbErr == nil {
			return nil
		} else {
			return fmt.Errorf("open %s %s (%04x:%04x): HID failed: %w; USB fallback failed: %v",
				info.MfrStr, info.ProductStr, info.VendorID, info.ProductID, err, usbErr)
		}
	}
	defer device.Close()

	for i, report := range reports {
		written, err := device.SendOutputReport(report)
		if err != nil {
			return fmt.Errorf("write report %d: %w", i+1, err)
		}
		if written != len(report) {
			return fmt.Errorf("write report %d: wrote %d of %d bytes", i+1, written, len(report))
		}
	}
	return nil
}

func buildGProAllKeyReports(color rgb) [][]byte {
	var reports [][]byte
	reports = append(reports, buildKeyReport([]byte{0x11, 0xff, 0x0c, 0x3a, 0x00, 0x10, 0x00, 0x01}, 20, []byte{0x01}, color)...)
	reports = append(reports, buildKeyReport([]byte{0x12, 0xff, 0x0c, 0x3a, 0x00, 0x40, 0x00, 0x05}, 64, []byte{0x03, 0x05, 0x04, 0x02, 0x01}, color)...)
	reports = append(reports, buildKeyReport([]byte{0x12, 0xff, 0x0c, 0x3a, 0x00, 0x01, 0x00, 0x0e}, 64, gProMainKeys(), color)...)
	reports = append(reports, padReport([]byte{0x11, 0xff, 0x0c, 0x5a}, 20))
	return reports
}

func buildKeyReport(prefix []byte, reportSize int, keys []byte, color rgb) [][]byte {
	maxKeys := (reportSize - len(prefix)) / 4
	var reports [][]byte
	for start := 0; start < len(keys); start += maxKeys {
		end := start + maxKeys
		if end > len(keys) {
			end = len(keys)
		}
		report := append([]byte{}, prefix...)
		for _, key := range keys[start:end] {
			report = append(report, key, color.r, color.g, color.b)
		}
		reports = append(reports, padReport(report, reportSize))
	}
	return reports
}

func padReport(report []byte, size int) []byte {
	if len(report) > size {
		panic("report exceeds target size")
	}
	padded := make([]byte, size)
	copy(padded, report)
	return padded
}

func gProMainKeys() []byte {
	keys := make([]byte, 0, 126)
	keys = appendRange(keys, 0x3a, 0x45) // F1-F12.
	keys = append(keys, 0x29, 0x46, 0x47, 0x48, 0x49, 0x4c, 0x4a, 0x4d, 0x4b, 0x4e)
	keys = append(keys, 0x52, 0x50, 0x51, 0x4f)
	keys = appendRange(keys, 0x59, 0x63) // Numpad keys are ignored on tenkeyless boards.
	keys = append(keys, 0x58, 0x57, 0x56, 0x55, 0x54, 0x53)
	keys = append(keys, 0xe1, 0xe0, 0xe3, 0xe2, 0xe6, 0xe7, 0xe4, 0xe5, 0x65)
	keys = appendRange(keys, 0x04, 0x1d) // A-Z.
	keys = appendRange(keys, 0x1e, 0x27) // 1-0.
	keys = append(keys, 0x28, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x2f, 0x30, 0x31, 0x32, 0x33, 0x34, 0x35)
	keys = append(keys, 0x36, 0x37, 0x38, 0x39, 0x64, 0x87)
	return keys
}

func appendRange(keys []byte, first byte, last byte) []byte {
	for key := first; key <= last; key++ {
		keys = append(keys, key)
	}
	return keys
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
