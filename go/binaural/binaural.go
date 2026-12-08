// Package binaural generates binaural-beat stereo audio (pure Go, no deps).
package binaural

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

// Valid ranges for brainwave entrainment.
const (
	MinBaseFreq  = 20.0
	MaxBaseFreq  = 20000.0
	MinBeatFreq  = 1.0
	MaxBeatFreq  = 30.0
	MaxAmplitude = 1.0
)

// Generate returns interleaved stereo float32 samples [L,R,L,R,…] of length
// 2*n where left = baseFreq and right = baseFreq+beatFreq. The perceived
// binaural beat is |beatFreq|.
func Generate(baseFreq, beatFreq, duration float64, sampleRate int, amplitude float64) ([]float32, error) {
	if err := validate(baseFreq, beatFreq, duration, amplitude); err != nil {
		return nil, err
	}

	n := int(math.Round(duration * float64(sampleRate)))
	out := make([]float32, n*2)

	dt := 1.0 / float64(sampleRate)
	stepL := 2 * math.Pi * baseFreq * dt
	stepR := 2 * math.Pi * (baseFreq + beatFreq) * dt
	phL, phR := 0.0, 0.0

	for i := 0; i < n; i++ {
		out[2*i] = float32(amplitude * math.Sin(phL))
		out[2*i+1] = float32(amplitude * math.Sin(phR))
		phL = math.Mod(phL+stepL, 2*math.Pi)
		phR = math.Mod(phR+stepR, 2*math.Pi)
	}
	return out, nil
}

// WriteWAV writes interleaved stereo float32 samples to a 16-bit PCM WAV file.
func WriteWAV(path string, stereo []float32, sampleRate int) error {
	if len(stereo)%2 != 0 {
		return fmt.Errorf("stereo sample count must be even, got %d", len(stereo))
	}

	pcm := make([]int16, len(stereo))
	for i, s := range stereo {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		pcm[i] = int16(s * 32767)
	}

	var buf bytes.Buffer
	numChannels := uint16(2)
	bitsPerSample := uint16(16)
	byteRate := uint32(sampleRate) * uint32(numChannels) * uint32(bitsPerSample/8)
	blockAlign := numChannels * bitsPerSample / 8
	dataLen := uint32(len(pcm) * 2)

	write := func(v interface{}) { _ = binary.Write(&buf, binary.LittleEndian, v) }

	buf.WriteString("RIFF")
	write(uint32(36 + dataLen))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	write(uint32(16)) // PCM fmt chunk size
	write(uint16(1))  // audio format: PCM
	write(numChannels)
	write(uint32(sampleRate))
	write(byteRate)
	write(blockAlign)
	write(bitsPerSample)
	buf.WriteString("data")
	write(dataLen)
	_ = binary.Write(&buf, binary.LittleEndian, pcm)

	return os.WriteFile(path, buf.Bytes(), 0644)
}

func validate(baseFreq, beatFreq, duration, amplitude float64) error {
	if baseFreq < MinBaseFreq || baseFreq > MaxBaseFreq {
		return fmt.Errorf("base_freq must be in [%g, %g] Hz, got %g", MinBaseFreq, MaxBaseFreq, baseFreq)
	}
	if beatFreq < MinBeatFreq || beatFreq > MaxBeatFreq {
		return fmt.Errorf("beat_freq must be in [%g, %g] Hz, got %g", MinBeatFreq, MaxBeatFreq, beatFreq)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got %g", duration)
	}
	if amplitude < 0 || amplitude > MaxAmplitude {
		return fmt.Errorf("amplitude must be in [0, %g], got %g", MaxAmplitude, amplitude)
	}
	return nil
}
