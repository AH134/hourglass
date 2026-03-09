# Hourglass

A simple CLI application for the Pomodoro Technique, built with [Go](https://golang.org/).

Run one command and have it notify you when it's time to take a break or get back to studying.

## Installation

Download pre-built binaries for your platform from the [releases page](https://github.com/AH134/hourglass/releases). Binaries are available for Windows, Linux, and macOS.

Alternatively, build from source (see [Building from Source](#building-from-source)).

## Usage

The default work timer is 25 minutes with a 5-minute break. Customize with `--timer` (work duration in minutes) and `--break` (break duration in minutes) flags.

### Examples

```bash
# Windows (10-minute timer, 3-minute break)
.\hourglass-windows-amd64.exe --timer 10 --break 3

# Linux (35-minute timer, 5-minute break)
./hourglass-linux-amd64 --timer 35 --break 5

# macOS (default 25-minute timer, 5-minute break)
./hourglass-macos-arm64 --timer 25 --break 5
```

## Building from source

#### Prerequisites

- [Go](https://golang.org/dl/) (version 1.26 or later)

#### Build commands

```bash
# Binaries are created in the bin/ directory

# Build for all platforms
make all

# Build for specific platforms
make build-windows
make build-linux
make build-macos
```
