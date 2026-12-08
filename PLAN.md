# Binaural-Beat Generator — Plan

A Python program that generates stereo binaural-beat audio for brainwave
entrainment, saves it as a WAV file, and plays it **live** through a
user-selected output device.

## 1. Dependencies

| Package | Purpose | Notes |
|---|---|---|
| `numpy` | vectorized waveform generation | required |
| `sounddevice` | live playback + device enumeration (PortAudio) | required |
| `wave` (stdlib) | write the stereo WAV file | no install |
| `tkinter` / `ttk` (stdlib) | GUI (sliders + dropdown) | no install |
| `argparse` (stdlib) | optional headless CLI | no install |

`sounddevice` is the clean choice for device selection: `sd.query_devices()`
lists every audio endpoint with its channel counts, and
`sd.play(..., device=N)` / `sd.OutputStream(device=N)` target a specific
device. This matters because binaural beats only work on **headphones** — the
user must be able to pick the headphone endpoint explicitly.

## 2. Architecture — three thin layers

```
beats/
├── binaural.py     # core DSP (pure functions, no UI)
├── cli.py          # argparse entry point (headless generation)
└── gui.py          # tkinter GUI (sliders + device dropdown + play/save)
```

Keep the DSP in a pure module so the CLI and GUI share one implementation:

```python
def generate(base_freq, beat_freq, duration, sample_rate=44100, amplitude=0.5) -> np.ndarray:
    """Return a (n, 2) float32 array: L = base, R = base + beat."""
    t = np.arange(int(duration * sample_rate)) / sample_rate
    left  = amplitude * np.sin(2 * np.pi * base_freq * t)
    right = amplitude * np.sin(2 * np.pi * (base_freq + beat_freq) * t)
    return np.stack([left, right], axis=1)
```

## 3. DSP & WAV output

- **Channels**: left = `base_freq`, right = `base_freq + beat_freq`. The
  perceived beat is `|beat_freq|`; valid entrainment range **1–30 Hz**.
- **Amplitude**: clamp to `[0, 1]`; default **0.5** to avoid clipping.
- **WAV**: 16-bit PCM via `wave` — `(stereo * 32767).astype(np.int16).tobytes()`,
  `setnchannels(2)`, `setsampwidth(2)`, `setframerate(sr)`.

## 4. Live playback + output-device selection

- Enumerate **output** devices only (`max_output_channels > 0`) and show
  `name` in the dropdown; store the device **index** for `sounddevice`.
- **Playback is live**: the `Play` button streams the waveform directly to the
  selected device via `sd.OutputStream`, generating in ~1-second blocks so long
  sessions (minutes to an hour) use constant memory instead of pre-rendering
  the whole track. A `Stop` button calls `sd.stop()` / closes the stream.
- `Generate WAV` is a separate, non-blocking action that writes the file for
  later use; it does not feed the live player.

## 5. GUI (Tkinter)

| Control | Widget | Range / default |
|---|---|---|
| Base frequency | `ttk.Scale` | 20–2000 Hz, default 300 |
| Beat frequency | `ttk.Scale` | 1–30 Hz, default 10 |
| Duration | `ttk.Scale` | 5–3600 s, default 300 |
| Amplitude | `ttk.Scale` | 0.0–1.0, default 0.5 |
| Sample rate | `ttk.Combobox` | 44100 / 48000 |
| Output device | `ttk.Combobox` | from `sd.query_devices()` |

Buttons: **Generate WAV** (file dialog → save), **Play** (live stream to the
selected device), **Stop**. Live readout labels show each slider's current value.

## 6. Validation & edge cases

- `base_freq > 0` (warn below ~20 Hz), `beat_freq` clamped to 1–30,
  `duration > 0`, `amplitude` clamped to [0,1].
- Warn if amplitude > 0.99 (clipping risk).
- If no output device is found, disable Play and show a message (Generate WAV
  still works).
- Re-query devices on startup; handle a device index that disappears mid-session.

## 7. Implementation order

1. `binaural.py` — `generate()` + `write_wav()` + param validation.
2. `cli.py` — argparse wrapper (satisfies the original CLI requirement).
3. Device enumeration helper + a minimal `sounddevice` live-playback smoke test.
4. `gui.py` — sliders, device dropdown, Generate/Play/Stop wiring.
5. Long-duration chunked streaming path.
6. Unit test: assert left/right frequencies via zero-crossing count and that
   `beat_freq = f_right − f_left`; assert WAV header (2 ch, correct sample rate).

## 8. Decisions (settled)

- **Playback**: live streaming only (no playback of the saved file).
- **GUI toolkit**: Tkinter.
- **Sample rates**: 44100 and 48000 selectable.
