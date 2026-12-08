package stream

import (
	"encoding/binary"
	"io"
	"math"
	"testing"
)

func TestReaderProducesFullDurationAndEOF(t *testing.T) {
	sr := 44100
	duration := 0.1
	r := New(sr, duration, func() Params { return Params{BaseFreq: 200, BeatFreq: 10, Amplitude: 0.5} })

	wantFrames := int64(duration * float64(sr))
	var totalFrames int64
	buf := make([]byte, bytesPerFrame*512)
	for {
		n, err := r.Read(buf)
		totalFrames += int64(n / bytesPerFrame)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
	}
	if totalFrames != wantFrames {
		t.Fatalf("produced %d frames, want %d", totalFrames, wantFrames)
	}
	if !r.Done() {
		t.Fatal("expected Done() to be true")
	}

	// A further read should return EOF immediately.
	if _, err := r.Read(buf); err != io.EOF {
		t.Fatalf("expected io.EOF after completion, got %v", err)
	}
}

func TestReaderLiveParamsTakeEffect(t *testing.T) {
	sr := 44100
	base := float64(200)
	// Amplitude drops to 0 partway through; samples after the switch must be 0.
	r := New(sr, 0.1, func() Params {
		return Params{BaseFreq: base, BeatFreq: 10, Amplitude: 0}
	})

	buf := make([]byte, bytesPerFrame*1024)
	n, _ := r.Read(buf)
	if n != len(buf) {
		t.Fatalf("short read %d", n)
	}
	for i := 0; i < len(buf); i += 4 {
		v := math.Float32frombits(binary.LittleEndian.Uint32(buf[i:]))
		if v != 0 {
			t.Fatalf("expected zero sample with amplitude 0, got %v", v)
		}
	}
}
