# Binaural-Beat Generator — Go Port (Desktop)

Rewrite of the Python `beats/` app in Go, targeting **Windows, Linux, macOS**
desktop. Mobile (iOS/Android) is a **later pass** — this plan only covers the
desktop ports, but keeps the architecture mobile-ready.

## 1. Stack decision

| Layer | Choice | Why |
|---|---|---|
| Core DSP + WAV | pure Go | ~50 lines, zero deps |
| Audio playback | **Oto** (`github.com/ebitengine/oto/v3`) | pure Go (no CGO, uses purego), WASAPI/CoreAudio/ALSA, and already runs on Android/iOS via the Ebitengine ecosystem |
| GUI | **Gio** (`gioui.org`) | native windows on desktop **and** iOS/Android later; immediate-mode (CGO on desktop, see below) |

**CGO reality (corrected):** every native desktop GUI in Go — Gio *and* Fyne —
uses CGO for its windowing/GPU backend. There is no fully pure-Go desktop GUI.
Gio needs:

- **Linux** — Wayland/X11 + EGL + xkbcommon (native dev libs)
- **Windows** — Direct3D 11 / Win32 (mingw-w64 to cross-compile, or build on Windows)
- **macOS** — Cocoa + Metal (build on a Mac, or osxcross)

Only the DSP, CLI, and audio-stream layers are pure Go (Oto itself is pure Go,
no CGO). So the headless CLI cross-compiles trivially with `CGO_ENABLED=0`;
the GUI requires each platform's C toolchain, and macOS cannot be
cross-compiled from Linux without osxcross.

## 2. Directory layout

```
beats/go/
├── go.mod
├── PLAN.md
├── binaural/                 # pure DSP + WAV (no external deps)
│   ├── binaural.go
│   └── binaural_test.go
├── cmd/
│   ├── beats-cli/main.go     # headless WAV generation
│   └── beats-gui/main.go     # Gio GUI + Oto live playback
└── internal/
    └── stream/stream.go      # live Oto reader (param-driven)
```

## 3. DSP spec (ported 1:1 from `binaural.py`)

- `Generate(baseFreq, beatFreq, duration, sampleRate, amplitude) ([]float32, error)`
  returns interleaved stereo `[L,R,L,R,…]`; left = `base`, right = `base+beat`.
- `WriteWAV(path, stereo, sampleRate)` → 16-bit PCM, 2 channels.
- Validation ranges unchanged: base `[20, 20000]`, beat `[1, 30]`,
  `duration > 0`, amplitude `[0, 1]`.

## 4. Live playback (Oto)

Oto's `Player` consumes an `io.Reader` of PCM bytes. We implement a reader that
**generates samples on demand** from an `atomic` params snapshot, so slider
changes take effect immediately (no callback, no re-render):

- `phaseL`/`phaseR` accumulators advance per frame (wrap at 2π) — no clicks on
  param change.
- The reader returns `io.EOF` once `duration × sampleRate` frames are produced,
  which stops the player.
- `Stop` pauses the player and marks playback done.
- Format: `oto.FormatFloat32LE`, 2 channels.

## 5. GUI (Gio)

| Control | Widget | Range / default |
|---|---|---|
| Base frequency | `material.Slider` | 20–20000 Hz, default 300 |
| Beat frequency | `material.Slider` | 1–30 Hz, default 10 |
| Duration | `material.Slider` | 5–3600 s, default 300 |
| Amplitude | `material.Slider` | 0–1, default 0.5 |
| Sample rate | `widget.Enum` + radio | 44100 / 48000 |
| Output device | **dropped** | plays to the OS default (see §6) |

Buttons: **Generate WAV**, **Play**, **Stop**. A status line shows playback state.

## 6. Dropped feature: output-device selection

The Python app's per-device dropdown is omitted. Oto plays to the system default
device; there is no cross-platform, CGO-free device enumeration in Oto. The
headphone selection moves to the OS sound settings. (Re-addable later via
`malgo`/miniaudio behind a build tag if it becomes a hard requirement — desktop
only.)

## 7. Build matrix

| Target | Command | Host |
|---|---|---|
| Linux amd64 | `go build -tags novulkan -o beats-gui ./cmd/beats-gui` | Linux (needs wayland/xkb dev libs) |
| Windows amd64 | `CGO_ENABLED=1 GOOS=windows CC=x86_64-w64-mingw32-gcc go build -o beats-gui.exe ./cmd/beats-gui` | Linux (mingw-w64) or Windows |
| macOS amd64/arm64 | `go build -o beats-gui ./cmd/beats-gui` | **macOS** (cgo) |

`-tags novulkan` skips Gio's Vulkan backend (Linux-only) in favor of EGL/OpenGL,
so the Linux build does not need the Vulkan headers.

## 8. Verification

- **Unit**: `binaural` frequency correctness (FFT/zero-crossing), WAV header,
  validation errors.
- **Compile**: `go build ./...` + cross-compile Linux & Windows from Linux.
- **Runtime (needs a real display/audio)**: GUI launch, Play/Stop, live slider
  changes, WAV export — manual on a desktop; macOS build on a Mac.

## 9. Mobile roadmap (deferred)

Gio + Oto already compile to Android/iOS. Later pass adds `gomobile`/Gio mobile
packaging; iOS needs a Mac + Apple developer account. No code changes expected in
the DSP or audio layer — only packaging and any device-specific tweaks.
