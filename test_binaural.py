"""Sanity checks for binaural.py. Run with: python3 test_binaural.py"""

import os
import tempfile

import numpy as np

import binaural


def dominant_freq(channel, sr):
    fft = np.fft.rfft(channel)
    freqs = np.fft.rfftfreq(len(channel), 1.0 / sr)
    return freqs[np.argmax(np.abs(fft))]


def main():
    sr = 44100
    base, beat = 200.0, 10.0
    stereo = binaural.generate(base, beat, duration=3.0, sample_rate=sr, amplitude=0.5)

    assert stereo.ndim == 2 and stereo.shape[1] == 2, stereo.shape
    assert stereo.dtype == np.float32, stereo.dtype

    fl = dominant_freq(stereo[:, 0], sr)
    fr = dominant_freq(stereo[:, 1], sr)
    assert abs(fl - base) < 1.0, f"left {fl} != {base}"
    assert abs(fr - (base + beat)) < 1.0, f"right {fr} != {base + beat}"
    assert abs((fr - fl) - beat) < 1.0, f"beat {fr - fl} != {beat}"

    assert float(np.abs(stereo).max()) <= 0.5 + 1e-6, "amplitude exceeded 0.5"

    with tempfile.NamedTemporaryFile(suffix=".wav", delete=False) as f:
        path = f.name
    binaural.write_wav(path, stereo, sr)
    assert os.path.getsize(path) > 44, "WAV file smaller than a bare header"
    os.remove(path)

    for bad in (dict(beat_freq=100.0), dict(duration=0.0), dict(base_freq=10.0)):
        try:
            binaural.generate(bad.get("base_freq", 300.0), bad.get("beat_freq", 10.0),
                              bad.get("duration", 1.0))
        except ValueError:
            pass
        else:
            raise AssertionError(f"expected ValueError for {bad}")

    print("all checks passed")


if __name__ == "__main__":
    main()
