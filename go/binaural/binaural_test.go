package binaural

import (
	"math"
	"os"
	"testing"
)

// zeroCrossingFreq estimates the dominant frequency of a (near-)pure sine via
// zero-crossing count — deterministic and dependency-free.
func zeroCrossingFreq(samples []float32, sampleRate int) float64 {
	crossings := 0
	for i := 1; i < len(samples); i++ {
		if (samples[i-1] < 0 && samples[i] >= 0) || (samples[i-1] >= 0 && samples[i] < 0) {
			crossings++
		}
	}
	duration := float64(len(samples)) / float64(sampleRate)
	return float64(crossings) / (2 * duration)
}

func TestGenerateFrequencies(t *testing.T) {
	sr := 44100
	base, beat := 200.0, 10.0
	stereo, err := Generate(base, beat, 3.0, sr, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if len(stereo)%2 != 0 {
		t.Fatalf("odd sample count %d", len(stereo))
	}

	n := len(stereo) / 2
	left := make([]float32, n)
	right := make([]float32, n)
	for i := 0; i < n; i++ {
		left[i] = stereo[2*i]
		right[i] = stereo[2*i+1]
	}

	fl := zeroCrossingFreq(left, sr)
	fr := zeroCrossingFreq(right, sr)
	if math.Abs(fl-base) > 1.0 {
		t.Fatalf("left freq %v, want %v", fl, base)
	}
	if math.Abs(fr-(base+beat)) > 1.0 {
		t.Fatalf("right freq %v, want %v", fr, base+beat)
	}
	if math.Abs((fr-fl)-beat) > 1.0 {
		t.Fatalf("beat %v, want %v", fr-fl, beat)
	}

	var max float32
	for _, s := range stereo {
		if a := float32(math.Abs(float64(s))); a > max {
			max = a
		}
	}
	if max > 0.5+1e-6 {
		t.Fatalf("amplitude exceeded 0.5: %v", max)
	}
}

func TestWriteWAV(t *testing.T) {
	sr := 44100
	stereo, _ := Generate(200, 10, 0.1, sr, 0.5)
	path := t.TempDir() + "/test.wav"
	if err := WriteWAV(path, stereo, sr); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() <= 44 {
		t.Fatalf("WAV too small: %d bytes", st.Size())
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		t.Fatalf("bad RIFF/WAVE magic")
	}
	ch := int(b[22]) | int(b[23])<<8
	if ch != 2 {
		t.Fatalf("channels = %d, want 2", ch)
	}
	rate := uint32(b[24]) | uint32(b[25])<<8 | uint32(b[26])<<16 | uint32(b[27])<<24
	if int(rate) != sr {
		t.Fatalf("sample rate = %d, want %d", rate, sr)
	}
	// data length must match sample count * 2 bytes
	dataLen := uint32(b[40]) | uint32(b[41])<<8 | uint32(b[42])<<16 | uint32(b[43])<<24
	if int(dataLen) != len(stereo)*2 {
		t.Fatalf("data length = %d, want %d", dataLen, len(stereo)*2)
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name             string
		base, beat, dur, amp float64
	}{
		{"base too low", 10, 10, 1, 0.5},
		{"beat too high", 300, 100, 1, 0.5},
		{"zero duration", 300, 10, 0, 0.5},
		{"amplitude > 1", 300, 10, 1, 1.5},
	}
	for _, c := range cases {
		if _, err := Generate(c.base, c.beat, c.dur, 44100, c.amp); err == nil {
			t.Errorf("%s: expected error", c.name)
		}
	}
}
