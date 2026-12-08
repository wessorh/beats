"""PySide6 (Qt) GUI for the binaural-beat generator: live playback + WAV export.

Replaces the Tkinter GUI: macOS's system Tk (8.5) can't render widgets, and
Homebrew Python needs a separate python-tk formula. PySide6 ships its own
Tk-free widgets and works out of the box on macOS (Intel and Apple Silicon).
"""

import sys
import threading

import numpy as np
from PySide6.QtCore import Qt, QTimer, Signal
from PySide6.QtWidgets import (
    QApplication, QComboBox, QFileDialog, QHBoxLayout, QLabel, QMessageBox,
    QPushButton, QSlider, QVBoxLayout, QWidget,
)

import binaural

try:
    import sounddevice as sd
    _HAVE_SD = True
except ImportError:
    sd = None
    _HAVE_SD = False


def log(msg):
    print(f"[beats] {msg}", file=sys.stderr, flush=True)


class BinauralApp(QWidget):
    # Emitted from the playback thread with the error (or None) when it ends.
    playback_done = Signal(object)

    def __init__(self):
        super().__init__()
        self.setWindowTitle("Binaural Beat Generator")
        self.setMinimumWidth(560)

        self._stream = None
        self._end_timer = None
        self._lock = threading.Lock()
        self._live = {"base_freq": 300.0, "beat_freq": 10.0, "amplitude": 0.5}
        self.devices = self._list_output_devices()
        self._build_ui()
        self.playback_done.connect(self._on_playback_done)

    # ── devices ──────────────────────────────────────────────────────────────
    def _list_output_devices(self):
        devices = []
        if not _HAVE_SD:
            return devices
        try:
            for i, d in enumerate(sd.query_devices()):
                if d.get("max_output_channels", 0) > 0:
                    devices.append((i, d["name"]))
        except Exception:
            pass
        return devices

    def _selected_device(self):
        name = self.dev_box.currentText()
        for idx, n in self.devices:
            if n == name:
                return idx
        return None

    def _preferred_device_name(self):
        """Prefer a headphone-like device — binaural beats only work on headphones."""
        for _, name in self.devices:
            l = name.lower()
            if any(k in l for k in ("headphone", "headset", "ear", "airpod")):
                return name
        return None

    # ── UI ───────────────────────────────────────────────────────────────────
    def _build_ui(self):
        layout = QVBoxLayout(self)

        # (name, lo, hi, default, scale): scale maps the integer slider to the real value
        self.base_slider, self.base_scale = self._add_slider(
            layout, "Base frequency (Hz)", 20, 20000, 300, 1)
        self.beat_slider, self.beat_scale = self._add_slider(
            layout, "Beat frequency (Hz)", 10, 300, 100, 10)   # 1.0–30.0 Hz, 0.1 steps
        self.dur_slider, self.dur_scale = self._add_slider(
            layout, "Duration (s)", 5, 3600, 300, 1)
        self.amp_slider, self.amp_scale = self._add_slider(
            layout, "Amplitude", 0, 100, 50, 100)              # 0.00–1.00, 0.01 steps

        # live updates while playing
        for s in (self.base_slider, self.beat_slider, self.amp_slider):
            s.valueChanged.connect(self._params_changed)
        self._params_changed()

        # sample rate
        row = QHBoxLayout()
        row.addWidget(QLabel("Sample rate"))
        self.sr_box = QComboBox()
        self.sr_box.addItems(["44100", "48000"])
        row.addWidget(self.sr_box)
        row.addStretch()
        layout.addLayout(row)

        # output device — prefer headphones by default
        row = QHBoxLayout()
        row.addWidget(QLabel("Output device"))
        self.dev_box = QComboBox()
        names = [n for _, n in self.devices] or ["(no output devices)"]
        self.dev_box.addItems(names)
        preferred = self._preferred_device_name()
        if preferred:
            self.dev_box.setCurrentText(preferred)
        row.addWidget(self.dev_box, 1)
        layout.addLayout(row)

        # buttons
        row = QHBoxLayout()
        self.gen_btn = QPushButton("Generate WAV")
        self.play_btn = QPushButton("Play")
        self.stop_btn = QPushButton("Stop")
        self.stop_btn.setEnabled(False)
        self.gen_btn.clicked.connect(self.generate_wav)
        self.play_btn.clicked.connect(self.play)
        self.stop_btn.clicked.connect(self.stop)
        row.addWidget(self.gen_btn)
        row.addWidget(self.play_btn)
        row.addWidget(self.stop_btn)
        row.addStretch()
        layout.addLayout(row)

        self.status = QLabel("")
        layout.addWidget(self.status)

    def _add_slider(self, layout, name, lo, hi, default, scale):
        row = QHBoxLayout()
        label = QLabel(name)
        label.setMinimumWidth(150)
        value = QLabel("")
        value.setMinimumWidth(60)

        slider = QSlider(Qt.Horizontal)
        slider.setRange(lo, hi)
        slider.setValue(default)
        slider.valueChanged.connect(lambda v: value.setText(f"{v / scale:g}"))

        row.addWidget(label)
        row.addWidget(slider, 1)
        row.addWidget(value)
        layout.addLayout(row)
        value.setText(f"{default / scale:g}")
        return slider, scale

    def params(self):
        return {
            "base_freq": self.base_slider.value() / self.base_scale,
            "beat_freq": self.beat_slider.value() / self.beat_scale,
            "duration": self.dur_slider.value() / self.dur_scale,
            "sample_rate": int(self.sr_box.currentText()),
            "amplitude": self.amp_slider.value() / self.amp_scale,
        }

    def _params_changed(self, *_):
        """Copy the current tone sliders into the thread-safe live state."""
        with self._lock:
            self._live = {
                "base_freq": self.base_slider.value() / self.base_scale,
                "beat_freq": self.beat_slider.value() / self.beat_scale,
                "amplitude": self.amp_slider.value() / self.amp_scale,
            }

    # ── actions ──────────────────────────────────────────────────────────────
    def generate_wav(self):
        path, _ = QFileDialog.getSaveFileName(self, "Save WAV", "binaural.wav",
                                               "WAV audio (*.wav)")
        if not path:
            return
        try:
            p = self.params()
            binaural.write_wav(path, binaural.generate(**p), p["sample_rate"])
            self.status.setText(f"wrote {path}")
        except Exception as exc:
            QMessageBox.critical(self, "Error", str(exc))

    def play(self):
        if not _HAVE_SD:
            QMessageBox.warning(self, "sounddevice missing",
                                "Live playback needs the 'sounddevice' package.")
            return
        idx = self._selected_device()
        if idx is None:
            QMessageBox.warning(self, "No output device", "No output device is available.")
            return
        p = self.params()

        self._sr = p["sample_rate"]
        self._total_frames = int(round(p["duration"] * self._sr))
        self._played = 0
        self._phase_l = 0.0
        self._phase_r = 0.0
        log(f"play: device={idx} ({self.dev_box.currentText()}) "
            f"sr={self._sr} duration={p['duration']}")

        try:
            self._stream = sd.OutputStream(samplerate=self._sr, channels=2,
                                           device=idx, dtype="float32",
                                           callback=self._callback)
            self._stream.start()
        except Exception as exc:
            self._stream = None
            log(f"play ERROR: {exc}")
            QMessageBox.critical(self, "Error", str(exc))
            return

        self.play_btn.setEnabled(False)
        self.stop_btn.setEnabled(True)
        self.status.setText("playing …")

        # auto-stop when the requested duration elapses
        self._end_timer = QTimer(self)
        self._end_timer.setSingleShot(True)
        self._end_timer.timeout.connect(self.stop)
        self._end_timer.start(int(p["duration"] * 1000))

    def _callback(self, outdata, frames, time_info, status):
        # Fill `outdata` (shape (frames, 2)) with the current tone; live sliders
        # are read each call so changes take effect almost immediately.
        remaining = self._total_frames - self._played
        n = min(frames, remaining)
        if n > 0:
            with self._lock:
                base = self._live["base_freq"]
                beat = self._live["beat_freq"]
                amp = self._live["amplitude"]
            if self._played == 0:
                log(f"callback first call: frames={frames} base={base} beat={beat} amp={amp}")
            k = np.arange(n, dtype=np.float64)
            outdata[:n, 0] = amp * np.sin(self._phase_l + 2.0 * np.pi * base * k / self._sr)
            outdata[:n, 1] = amp * np.sin(self._phase_r + 2.0 * np.pi * (base + beat) * k / self._sr)
            self._phase_l = (self._phase_l + 2.0 * np.pi * base * n / self._sr) % (2.0 * np.pi)
            self._phase_r = (self._phase_r + 2.0 * np.pi * (base + beat) * n / self._sr) % (2.0 * np.pi)
            self._played += n
        if n < frames:
            outdata[n:, :] = 0.0

    def stop(self):
        log(f"stop called (stream={self._stream is not None})")
        if self._end_timer is not None:
            self._end_timer.stop()
            self._end_timer = None
        stream = self._stream
        self._stream = None
        if stream is not None:
            try:
                stream.stop()
            except Exception:
                pass
            try:
                stream.close()
            except Exception:
                pass
        self._on_playback_done(None)

    def _on_playback_done(self, err):
        self.play_btn.setEnabled(True)
        self.stop_btn.setEnabled(False)
        self.status.setText(f"error: {err}" if err else "stopped")


def main():
    app = QApplication(sys.argv)
    window = BinauralApp()
    window.show()

    # A periodic no-op timer lets Python deliver SIGINT (Ctrl-C) while the Qt
    # event loop is blocking in C — otherwise Ctrl-C has no effect.
    timer = QTimer()
    timer.timeout.connect(lambda: None)
    timer.start(500)

    try:
        sys.exit(app.exec())
    except KeyboardInterrupt:
        window.stop()  # stop audio if playing, then exit
        sys.exit(0)


if __name__ == "__main__":
    main()
