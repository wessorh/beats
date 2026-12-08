"""Headless command-line entry point for binaural-beat generation."""

import argparse

import binaural


def main(argv=None):
    p = argparse.ArgumentParser(description="Generate a binaural-beat stereo WAV file.")
    p.add_argument("--base", type=float, default=300.0,
                   help="base/carrier frequency in Hz (default 300)")
    p.add_argument("--beat", type=float, default=10.0,
                   help="beat frequency in Hz, 1-30 (default 10)")
    p.add_argument("--duration", type=float, default=300.0,
                   help="duration in seconds (default 300)")
    p.add_argument("--sample-rate", type=int, default=44100, choices=[44100, 48000],
                   help="sample rate (default 44100)")
    p.add_argument("--amplitude", type=float, default=0.5,
                   help="amplitude 0.0-1.0 (default 0.5)")
    p.add_argument("-o", "--out", default="binaural.wav",
                   help="output WAV path (default binaural.wav)")
    args = p.parse_args(argv)

    stereo = binaural.generate(args.base, args.beat, args.duration,
                               args.sample_rate, args.amplitude)
    binaural.write_wav(args.out, stereo, args.sample_rate)
    print(f"wrote {args.out}: {args.duration:g}s @ {args.sample_rate}Hz, "
          f"base={args.base:g}Hz, beat={args.beat:g}Hz, amp={args.amplitude:g}")


if __name__ == "__main__":
    main()
