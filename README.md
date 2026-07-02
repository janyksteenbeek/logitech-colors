# logitech-colors

`logitech-colors` is a small terminal tool for setting a wired Logitech G Pro
keyboard to a fixed RGB color without Logitech G HUB.

It detects a supported keyboard first, then writes the color directly over HID
or USB. The default color is white.

## Supported Hardware

Currently tested and targeted:

| Keyboard | USB ID |
| --- | --- |
| Logitech PRO Gaming Keyboard / G Pro | `046d:c339` |

The packet format is based on the open source
[`g810-led`](https://github.com/MatMoul/g810-led) G Pro protocol. This project
intentionally implements only the fixed all-keys color path.

## Install

Build from source:

```sh
go build -o logitech-colors
```

On macOS, install `libusb` before building:

```sh
brew install libusb
```

On Debian/Ubuntu Linux, install the HID build dependency first:

```sh
sudo apt-get install libudev-dev
```

## Usage

Set the keyboard to white:

```sh
./logitech-colors
```

Use a named color:

```sh
./logitech-colors -color blue
```

Use hex RGB:

```sh
./logitech-colors -color ff8800
./logitech-colors -color '#ffffff'
./logitech-colors -color 0xff8800
```

List supported connected keyboards:

```sh
./logitech-colors -list
```

Preview detection and generated HID reports without writing:

```sh
./logitech-colors -dry-run
```

Target one keyboard when multiple supported devices are connected:

```sh
./logitech-colors -serial 0F7E35423734 -color white
```

## Colors

Supported names:

`white`, `black`, `off`, `red`, `green`, `blue`, `cyan`, `magenta`, `yellow`,
`orange`, `purple`, and `pink`.

Any six-digit RGB hex color is also accepted.

## Platform Notes

macOS:

The tool uses direct USB SET_REPORT control transfers through `libusb` first.
If that fails, it falls back to normal HID output reports. The USB path was
tested with `046d:c339` on Apple Silicon and avoids macOS accepting HID writes
that do not visibly update the keyboard.

Linux:

Access to HID devices is usually controlled by udev permissions. If the tool can
list the keyboard but cannot write to it, run with appropriate permissions or
add a udev rule for Logitech vendor ID `046d`.

Windows:

The release workflow builds a Windows binary using the HIDAPI Windows backend.
Device access depends on the normal Windows HID permissions for the keyboard.

## Releases

Tagged releases are built by GitHub Actions for:

| Target | Asset |
| --- | --- |
| Linux amd64 | `logitech-colors_linux_amd64.tar.gz` |
| Windows amd64 | `logitech-colors_windows_amd64.zip` |
| macOS ARM64 | `logitech-colors_darwin_arm64.tar.gz` |

Create and push a tag to build and attach release assets:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow also runs when a GitHub Release is published.
