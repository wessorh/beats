// Command beats-cli generates a binaural-beat stereo WAV file (headless).
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/support-intelligence/beats/binaural"
)

func main() {
	base := flag.Float64("base", 300.0, "base/carrier frequency in Hz (default 300)")
	beat := flag.Float64("beat", 10.0, "beat frequency in Hz, 1-30 (default 10)")
	duration := flag.Float64("duration", 300.0, "duration in seconds (default 300)")
	sampleRate := flag.Int("sample-rate", 44100, "sample rate (default 44100)")
	amplitude := flag.Float64("amplitude", 0.5, "amplitude 0.0-1.0 (default 0.5)")
	out := flag.String("out", "binaural.wav", "output WAV path (default binaural.wav)")
	flag.Parse()

	if *sampleRate != 44100 && *sampleRate != 48000 {
		fmt.Fprintf(os.Stderr, "sample-rate must be 44100 or 48000, got %d\n", *sampleRate)
		os.Exit(2)
	}

	stereo, err := binaural.Generate(*base, *beat, *duration, *sampleRate, *amplitude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := binaural.WriteWAV(*out, stereo, *sampleRate); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %gs @ %dHz, base=%gHz, beat=%gHz, amp=%g\n",
		*out, *duration, *sampleRate, *base, *beat, *amplitude)
}
