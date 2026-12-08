// Command beats-gui is the cross-platform desktop GUI for the binaural-beat
// generator: live playback via Oto, on-the-fly parameter changes, and WAV export.
package main

import (
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/ebitengine/oto/v3"

	"github.com/support-intelligence/beats/binaural"
	"github.com/support-intelligence/beats/internal/stream"
)

// Slider ranges and defaults (match the Python app).
const (
	baseMin, baseMax = 20.0, 20000.0
	beatMin, beatMax = 1.0, 30.0
	durMin, durMax   = 5.0, 3600.0

	defaultBase = 300.0
	defaultBeat = 10.0
	defaultDur  = 300.0
	defaultAmp  = 0.5
)

type params struct {
	base, beat, duration, amp float64
}

type state struct {
	w  *app.Window
	th *material.Theme

	baseF, beatF, durF, ampF *widget.Float
	srGroup                  *widget.Enum
	genBtn, playBtn, stopBtn *widget.Clickable

	// Live tone params, written from the slider values each frame and read by
	// the Oto reader goroutine.
	paramsMu   sync.RWMutex
	liveParams stream.Params

	// Playback state.
	mu      sync.Mutex
	player  *oto.Player
	status  string
	playing atomic.Bool
	gen     atomic.Int64

	ctx   *oto.Context
	ctxSR int
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Binaural Beat Generator"))
		w.Option(app.Size(unit.Dp(640), unit.Dp(560)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	st := newState(w)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			st.stop()
			return e.Err
		case app.FrameEvent:
			ops.Reset()
			gtx := layout.Context{
				Ops:         &ops,
				Now:         e.Now,
				Metric:      e.Metric,
				Source:      e.Source,
				Constraints: layout.Exact(e.Size),
			}
			st.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func newState(w *app.Window) *state {
	return &state{
		w:       w,
		th:      material.NewTheme(),
		baseF:   &widget.Float{Value: norm(defaultBase, baseMin, baseMax)},
		beatF:   &widget.Float{Value: norm(defaultBeat, beatMin, beatMax)},
		durF:    &widget.Float{Value: norm(defaultDur, durMin, durMax)},
		ampF:    &widget.Float{Value: float32(defaultAmp)},
		srGroup: &widget.Enum{Value: "44100"},
		genBtn:  &widget.Clickable{},
		playBtn: &widget.Clickable{},
		stopBtn: &widget.Clickable{},
		status:  "ready — set your headphones as the system default output",
	}
}

func (st *state) layout(gtx layout.Context) layout.Dimensions {
	// Publish current slider values to the live params read by the audio stream.
	st.paramsMu.Lock()
	st.liveParams = stream.Params{
		BaseFreq:  baseMin + float64(st.baseF.Value)*(baseMax-baseMin),
		BeatFreq:  beatMin + float64(st.beatF.Value)*(beatMax-beatMin),
		Amplitude: float64(st.ampF.Value),
	}
	st.paramsMu.Unlock()

	return layout.Inset{Top: unit.Dp(24), Bottom: unit.Dp(24), Left: unit.Dp(24), Right: unit.Dp(24)}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Bottom: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return material.H5(st.th, "Binaural Beat Generator").Layout(gtx)
					})
				}),
				layout.Rigid(st.sliderRow("Base frequency (Hz)", st.baseF, baseMin, baseMax, "%.0f Hz")),
				layout.Rigid(st.sliderRow("Beat frequency (Hz)", st.beatF, beatMin, beatMax, "%.1f Hz")),
				layout.Rigid(st.sliderRow("Duration (s)", st.durF, durMin, durMax, "%.0f s")),
				layout.Rigid(st.sliderRow("Amplitude", st.ampF, 0.0, 1.0, "%.2f")),
				layout.Rigid(st.sampleRateRow()),
				layout.Rigid(st.buttonsRow()),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return material.Body2(st.th, st.statusText()).Layout(gtx)
					})
				}),
			)
		})
}

func (st *state) sliderRow(label string, f *widget.Float, lo, hi float64, format string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: unit.Dp(12), Top: unit.Dp(6), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.Body1(st.th, label).Layout(gtx)
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return material.Slider(st.th, f).Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				v := lo + float64(f.Value)*(hi-lo)
				return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.Body1(st.th, fmt.Sprintf(format, v)).Layout(gtx)
				})
			}),
		)
	}
}

func (st *state) sampleRateRow() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: unit.Dp(12), Top: unit.Dp(6), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.Body1(st.th, "Sample rate").Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.RadioButton(st.th, st.srGroup, "44100", "44100 Hz").Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.RadioButton(st.th, st.srGroup, "48000", "48000 Hz").Layout(gtx)
			}),
		)
	}
}

func (st *state) buttonsRow() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if st.genBtn.Clicked(gtx) {
					st.generate()
				}
				return material.Button(st.th, st.genBtn, "Generate WAV").Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if st.playBtn.Clicked(gtx) {
					st.play()
				}
				return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.Button(st.th, st.playBtn, "Play").Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if st.stopBtn.Clicked(gtx) {
					st.stop()
				}
				return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return material.Button(st.th, st.stopBtn, "Stop").Layout(gtx)
				})
			}),
		)
	}
}

func (st *state) params() params {
	return params{
		base:     baseMin + float64(st.baseF.Value)*(baseMax-baseMin),
		beat:     beatMin + float64(st.beatF.Value)*(beatMax-beatMin),
		duration: durMin + float64(st.durF.Value)*(durMax-durMin),
		amp:      float64(st.ampF.Value),
	}
}

func (st *state) sampleRate() int {
	if st.srGroup.Value == "48000" {
		return 48000
	}
	return 44100
}

func (st *state) getParams() stream.Params {
	st.paramsMu.RLock()
	defer st.paramsMu.RUnlock()
	return st.liveParams
}

func (st *state) generate() {
	sr := st.sampleRate()
	p := st.params()
	stereo, err := binaural.Generate(p.base, p.beat, p.duration, sr, p.amp)
	if err != nil {
		st.setStatus("error: " + err.Error())
		return
	}
	path := fmt.Sprintf("binaural-%dHz-%ds-%d.wav", int(p.base), int(p.duration), time.Now().Unix())
	if err := binaural.WriteWAV(path, stereo, sr); err != nil {
		st.setStatus("error: " + err.Error())
		return
	}
	st.setStatus("wrote " + path)
}

func (st *state) play() {
	sr := st.sampleRate()
	dur := durMin + float64(st.durF.Value)*(durMax-durMin)

	// Oto contexts are fixed to one sample rate, so (re)create when it changes.
	if st.ctx == nil || st.ctxSR != sr {
		if st.ctx != nil {
			_ = st.ctx.Suspend()
		}
		ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
			SampleRate:      sr,
			ChannelCount:    2,
			Format:          oto.FormatFloat32LE,
			ApplicationName: "binaural-beats",
		})
		if err != nil {
			st.setStatus("audio error: " + err.Error())
			return
		}
		<-ready
		if err := ctx.Err(); err != nil {
			st.setStatus("audio error: " + err.Error())
			return
		}
		st.ctx = ctx
		st.ctxSR = sr
	}

	st.stop()

	p := st.ctx.NewPlayer(stream.New(sr, dur, st.getParams))
	p.Play()

	st.mu.Lock()
	st.player = p
	st.mu.Unlock()
	st.playing.Store(true)
	st.setStatus(fmt.Sprintf("playing (%d Hz, %gs)", sr, dur))

	gen := st.gen.Add(1)
	go func(g int64) {
		time.Sleep(time.Duration(dur * float64(time.Second)))
		if st.gen.Load() != g {
			return
		}
		st.mu.Lock()
		if st.player != nil {
			st.player.Pause()
			st.player = nil
		}
		st.status = "stopped"
		st.mu.Unlock()
		st.playing.Store(false)
		st.w.Invalidate()
	}(gen)
}

func (st *state) stop() {
	st.gen.Add(1) // cancel any pending auto-stop
	st.mu.Lock()
	if st.player != nil {
		st.player.Pause()
		st.player = nil
	}
	st.status = "stopped"
	st.mu.Unlock()
	st.playing.Store(false)
}

func (st *state) setStatus(s string) {
	st.mu.Lock()
	st.status = s
	st.mu.Unlock()
}

func (st *state) statusText() string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.status
}

func norm(v, lo, hi float64) float32 {
	return float32((v - lo) / (hi - lo))
}
