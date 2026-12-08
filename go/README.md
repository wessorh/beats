# Binaural-Beat Generator (Go)

Cross-platform rewrite of the Python `beats/` app: live binaural-beat playback
with on-the-fly parameter changes, plus WAV export.

## Build

### Headless CLI (pure Go — cross-compiles anywhere)

```bash
go build -o beats-cli ./cmd/beats-cli
```

### GUI (Gio + Oto)

The GUI uses Gio, whose windowing/GPU backend is CGO, so each platform needs its
C toolchain:

**Linux** — install the dev libs first:

```bash
sudo apt-get install libwayland-dev libxkbcommon-dev libxkbcommon-x11-dev \
  libx11-xcb-dev libxcursor-dev libxfixes-dev libegl1-mesa-dev libx11-dev
go build -tags novulkan -o beats-gui ./cmd/beats-gui   # EGL/OpenGL backend
```

`-tags novulkan` skips Gio's Vulkan backend (Linux) in favor of EGL/OpenGL, so
the Vulkan headers aren't required. To build the default (Vulkan-capable)
backend instead, add `libvulkan-dev` and drop the tag:
`go build -o beats-gui ./cmd/beats-gui`.

**Windows** — cross-compile from Linux with mingw-w64, or build on Windows:

```bash
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -o beats-gui.exe ./cmd/beats-gui
```

**macOS** — build on a Mac (Cocoa/Metal requires cgo; not cross-compilable from
Linux without osxcross):

```bash
go build -o beats-gui ./cmd/beats-gui
```

## Run

```bash
./beats-cli --duration 60 --out binaural.wav   # headless WAV generation
./beats-gui                                     # desktop GUI
```

The GUI plays to the **system default output device** — select your headphones
in the OS sound settings (binaural beats only work on headphones). Sliders update
the tone live; **Generate WAV** writes a file; **Stop** halts playback.

## Layout

```
binaural/            pure DSP + WAV (no deps)
internal/stream/     live, param-driven io.Reader for Oto (no deps)
cmd/beats-cli/       headless WAV generation
cmd/beats-gui/       Gio GUI + Oto live playback
```

## Test

```bash
go test ./...
```
