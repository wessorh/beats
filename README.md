# beats

A **binaural-beat generator**: produces stereo audio where the left channel plays
a base (carrier) frequency and the right plays `base + beat`, so the brain
perceives the difference as a beat for entrainment. Available in two
implementations:

| Version | Stack | Notes |
|---|---|---|
| Python (`binaural.py`, `cli.py`, `gui.py`) | numpy · sounddevice · PySide6 | original, GUI + CLI |
| Go (`go/`) | pure Go · Gio (GUI) · Oto (audio) | desktop GUI + CLI; cross-compiles to Linux/Windows/macOS |

---

## Python version

### Install

```bash
cd beats
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt          # numpy, sounddevice, PySide6
```

> `sounddevice` needs PortAudio. On macOS: `brew install portaudio` before
> `pip install`. On Debian/Ubuntu: `sudo apt-get install libportaudio2`.

### Run

```bash
python3 cli.py --base 300 --beat 10 --duration 300 --out binaural.wav   # headless WAV
python3 gui.py                                                          # desktop GUI
```

The GUI plays to a selectable output device (prefer **headphones** — binaural
beats only work on headphones).

---

## Go version

### Install (build)

```bash
cd beats/go
go build -o beats-cli ./cmd/beats-cli          # headless WAV generation
go build -o beats-gui ./cmd/beats-gui            # desktop GUI
```

The GUI uses Gio, whose windowing/GPU backend is CGO, so each platform needs its
C toolchain:

- **Linux** — install the dev libs, then build:

  ```bash
  sudo apt-get install libwayland-dev libxkbcommon-dev libxkbcommon-x11-dev \
    libx11-xcb-dev libxcursor-dev libxfixes-dev libegl1-mesa-dev libx11-dev
  go build -tags novulkan -o beats-gui ./cmd/beats-gui   # EGL/OpenGL backend
  ```

- **Windows** — cross-compile from Linux with mingw-w64, or build on Windows:

  ```bash
  CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
    go build -o beats-gui.exe ./cmd/beats-gui
  ```

- **macOS** — build on a Mac (Cocoa/Metal requires cgo):

  ```bash
  go build -o beats-gui ./cmd/beats-gui
  ```

### Run

```bash
./beats-cli --duration 60 --out binaural.wav   # headless WAV
./beats-gui                                     # desktop GUI (plays to the OS default device)
```

See [`go/README.md`](go/README.md) and [`go/PLAN.md`](go/PLAN.md) for details.

---

## Test

```bash
# Python
python3 test_binaural.py

# Go
cd go && go test ./...
```

## License

Apache 2.0.
