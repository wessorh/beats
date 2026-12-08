// Package stream implements a live, param-driven io.Reader of binaural-beat
// PCM for Oto. It has no external dependencies.
package stream

import (
	"encoding/binary"
	"io"
	"math"
	"sync/atomic"
)

// Params are the live tone parameters, read fresh on every buffer so slider
// changes take effect without restarting playback.
type Params struct {
	BaseFreq  float64
	BeatFreq  float64
	Amplitude float64
}

// Reader streams interleaved float32 little-endian stereo PCM. It generates
// samples on demand from the current Params (via getParams) and returns
// io.EOF once duration×sampleRate frames have been produced.
type Reader struct {
	sampleRate int
	total      int64
	played     atomic.Int64
	phaseL     float64
	phaseR     float64
	getParams  func() Params
}

// New returns a Reader producing duration seconds of audio at sampleRate.
func New(sampleRate int, duration float64, getParams func() Params) *Reader {
	return &Reader{
		sampleRate: sampleRate,
		total:      int64(duration * float64(sampleRate)),
		getParams:  getParams,
	}
}

const (
	channels      = 2
	bytesPerFrame = channels * 4 // 2 × float32 LE
)

// Read implements io.Reader, filling p with interleaved float32 LE samples.
func (r *Reader) Read(p []byte) (int, error) {
	frames := len(p) / bytesPerFrame
	if frames == 0 {
		return 0, nil
	}

	remaining := r.total - r.played.Load()
	if remaining <= 0 {
		return 0, io.EOF
	}
	n := int64(frames)
	if n > remaining {
		n = remaining
	}

	pb := r.getParams()
	dt := 1.0 / float64(r.sampleRate)
	stepL := 2 * math.Pi * pb.BaseFreq * dt
	stepR := 2 * math.Pi * (pb.BaseFreq + pb.BeatFreq) * dt

	off := 0
	for i := int64(0); i < n; i++ {
		binary.LittleEndian.PutUint32(p[off:], math.Float32bits(float32(pb.Amplitude*math.Sin(r.phaseL))))
		binary.LittleEndian.PutUint32(p[off+4:], math.Float32bits(float32(pb.Amplitude*math.Sin(r.phaseR))))
		r.phaseL = math.Mod(r.phaseL+stepL, 2*math.Pi)
		r.phaseR = math.Mod(r.phaseR+stepR, 2*math.Pi)
		off += bytesPerFrame
	}

	r.played.Add(n)

	if n < int64(frames) {
		return int(n) * bytesPerFrame, io.EOF
	}
	return len(p), nil
}

// Done reports whether the reader has produced all its frames.
func (r *Reader) Done() bool {
	return r.played.Load() >= r.total
}
