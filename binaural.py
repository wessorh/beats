"""Core DSP for binaural-beat generation (no UI or audio dependencies)."""

import wave

import numpy as np

# Valid ranges for brainwave entrainment.
MIN_BASE_FREQ = 20.0
MAX_BASE_FREQ = 20000.0
MIN_BEAT_FREQ = 1.0
MAX_BEAT_FREQ = 30.0
MAX_AMPLITUDE = 1.0


def generate(base_freq, beat_freq, duration, sample_rate=44100, amplitude=0.5):
    """Return a (n, 2) float32 stereo array: left = base_freq, right = base_freq + beat_freq.

    The perceived binaural beat is the difference ``abs(beat_freq)``.
    """
    base_freq = float(base_freq)
    beat_freq = float(beat_freq)
    duration = float(duration)
    amplitude = float(amplitude)
    sample_rate = int(sample_rate)

    validate(base_freq, beat_freq, duration, amplitude)

    n = int(round(duration * sample_rate))
    t = np.arange(n, dtype=np.float64) / sample_rate
    left = amplitude * np.sin(2.0 * np.pi * base_freq * t)
    right = amplitude * np.sin(2.0 * np.pi * (base_freq + beat_freq) * t)
    return np.stack([left, right], axis=1).astype(np.float32)


def validate(base_freq, beat_freq, duration, amplitude):
    """Raise ValueError if a parameter is outside its valid range."""
    if not (MIN_BASE_FREQ <= base_freq <= MAX_BASE_FREQ):
        raise ValueError(
            f"base_freq must be in [{MIN_BASE_FREQ:g}, {MAX_BASE_FREQ:g}] Hz, got {base_freq:g}"
        )
    if not (MIN_BEAT_FREQ <= beat_freq <= MAX_BEAT_FREQ):
        raise ValueError(
            f"beat_freq must be in [{MIN_BEAT_FREQ:g}, {MAX_BEAT_FREQ:g}] Hz, got {beat_freq:g}"
        )
    if duration <= 0:
        raise ValueError(f"duration must be positive, got {duration:g}")
    if not (0.0 <= amplitude <= MAX_AMPLITUDE):
        raise ValueError(f"amplitude must be in [0, {MAX_AMPLITUDE:g}], got {amplitude:g}")


def write_wav(path, stereo, sample_rate=44100):
    """Write a (n, 2) float32 stereo array to a 16-bit PCM WAV file."""
    stereo = np.asarray(stereo, dtype=np.float32)
    if stereo.ndim != 2 or stereo.shape[1] != 2:
        raise ValueError(f"expected a (n, 2) stereo array, got shape {stereo.shape}")
    pcm = (np.clip(stereo, -1.0, 1.0) * 32767.0).astype(np.int16)
    with wave.open(str(path), "wb") as w:
        w.setnchannels(2)
        w.setsampwidth(2)  # 16-bit PCM
        w.setframerate(int(sample_rate))
        w.writeframes(pcm.tobytes())
