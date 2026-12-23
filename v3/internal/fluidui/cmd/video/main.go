// Command video plays native video and audio inside the FluidUI.
package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/appflags"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

// Video.js homepage example; its official MP4 rendition uses the native decoder.
const demoSource = "https://www.youtube.com/watch?v=873g5wS7ltM" // played through yt-dlp

type options struct {
	source, output            string
	title, captions, chapters string
	paused, loop, classic     bool
	frames                    int
	scale                     float64
	autoScale                 bool
	muted, exercise           bool
}

func main() {
	var opt options
	flag.StringVar(&opt.source, "source", demoSource, "local video path or http/https URL; defaults to the Video.js example")
	flag.StringVar(&opt.output, "output", "", "capture the actual GPU window to PNG once video has played, then exit")
	flag.IntVar(&opt.frames, "frames", 0, "exit after this many UI updates; zero runs until closed")
	flag.Float64Var(&opt.scale, "scale", stage.DefaultRenderScale(), "render density; follows display density unless explicitly set")
	flag.BoolVar(&opt.muted, "mute", false, "start with audio muted")
	flag.BoolVar(&opt.exercise, "exercise", false, "verify playback, pause, seek, volume and resume, then exit")
	flag.StringVar(&opt.title, "title", "", "video title")
	flag.StringVar(&opt.captions, "captions", "", "local WebVTT subtitle file")
	flag.StringVar(&opt.chapters, "chapters", "", "local WebVTT chapter file")
	flag.BoolVar(&opt.paused, "paused", false, "start paused")
	flag.BoolVar(&opt.loop, "loop", false, "restart at the end")
	flag.BoolVar(&opt.classic, "classic", false, "use the original controls below the video")
	flag.Parse()
	if opt.source == demoSource && !appflags.IsSet(flag.CommandLine, "title") {
		opt.title = "Casi - Lion"
	}
	opt.autoScale = !appflags.IsSet(flag.CommandLine, "scale")
	if err := run(opt); err != nil {
		log.Fatal(err)
	}
}

func run(opt options) error {
	if opt.source == "" || opt.frames < 0 {
		return fmt.Errorf("provide --source and a nonnegative --frames value")
	}
	if opt.scale == 0 {
		opt.scale = stage.DefaultRenderScale()
	}
	if opt.scale < 0 || math.IsNaN(opt.scale) || math.IsInf(opt.scale, 0) {
		return fmt.Errorf("render scale must be finite and positive")
	}
	player, err := media.Open(opt.source)
	if err != nil {
		return err
	}
	videoOptions, err := playerOptions(opt)
	if err != nil {
		player.Close()
		return err
	}
	video, err := fluidui.NewVideo(player, videoOptions)
	if err != nil {
		player.Close()
		return err
	}
	defer video.Close()
	if err := player.SetMuted(opt.muted); err != nil {
		return err
	}
	if !opt.paused {
		if err := player.Play(); err != nil {
			return err
		}
	}
	g := &videoGame{video: video, player: player, options: opt, started: time.Now()}
	if err := g.setup(); err != nil {
		return err
	}
	defer func() { g.Renderer.Close() }()
	gpu.SetWindowTitle("Video · Native playback / GPU controls")
	gpu.SetWindowSize(1040, 720)
	gpu.SetWindowSizeLimits(360, 240, 2560, 1600)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	if err := gpu.RunGame(g); err != nil {
		return err
	}
	if g.video.State().Width == 0 {
		return fmt.Errorf("video exited without a decoded frame")
	}
	return g.err
}

func playerOptions(opt options) (fluidui.VideoOptions, error) {
	videoOptions := fluidui.VideoOptions{Skin: fluidui.VideoSkinFloating, Title: opt.title, Controls: fluidui.VideoDefaultControls | fluidui.VideoFullscreen, Radius: 14, Fullscreen: func() { gpu.SetFullscreen(!gpu.IsFullscreen()) }, FullscreenActive: gpu.IsFullscreen}
	if opt.classic {
		videoOptions.Skin = fluidui.VideoSkinClassic
	}
	for _, item := range []struct {
		path     string
		captions bool
	}{{opt.captions, true}, {opt.chapters, false}} {
		if item.path == "" {
			continue
		}
		file, err := os.Open(item.path)
		if err != nil {
			return videoOptions, err
		}
		cues, err := media.ParseWebVTT(file)
		file.Close()
		if err != nil {
			return videoOptions, err
		}
		if item.captions {
			videoOptions.TextTracks = []fluidui.VideoTextTrack{{Label: "Subtitles", Cues: cues}}
		} else {
			videoOptions.Chapters = cues
		}
	}
	return videoOptions, nil
}

type videoGame struct {
	*stage.Stage
	video                       *fluidui.Video
	player                      media.Player
	backend                     *gpudraw.Backend
	options                     options
	started                     time.Time
	err                         error
	updates, phase, pausedAt    int
	pausePosition, seekPosition time.Duration
	captured, finished          bool
}

func (g *videoGame) setup() error {
	u := fluidui.NewUI()
	root := &fluidui.Widget{ID: "video", Flex: &fluidui.FlexStyle{Gap: 12, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(24)}}
	if err := g.video.Mount(u, root); err != nil {
		return err
	}
	create := func(w, h int, scale float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(w)*scale)), int(math.Ceil(float64(h)*scale))
		backend, err := gpudraw.New(pw, ph, scale, "")
		if err != nil {
			return nil, err
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralDark(), backend)
		if err != nil {
			backend.Close()
			return nil, err
		}
		g.backend = backend
		return r, nil
	}
	r, err := create(1040, 720, g.options.scale)
	if err != nil {
		return err
	}
	u.MeasureWidget = r.MeasureWidget
	g.Stage = &stage.Stage{UI: u, Renderer: r, Width: 1040, Height: 720, PaintOnDemand: true, ResizeRendererWithScale: create, Tick: g.tick}
	if !g.options.autoScale {
		g.RenderScale = g.options.scale
	}
	g.GPUFrame = func() *gpu.Image { return g.backend.Image() }
	return nil
}

func (g *videoGame) tick() bool {
	changed := g.video.Update()
	if g.options.loop && g.video.State().Status == media.Ended {
		if err := g.player.Play(); err != nil {
			g.err = err
		}
	}
	if err := g.video.Err(); err != nil {
		g.err = err
	}
	if g.options.exercise && g.err == nil {
		g.err = g.exercise()
	}
	return changed
}

func (g *videoGame) Update() error {
	g.updates++
	if g.err != nil {
		return g.err
	}
	if g.captured || g.finished || g.options.frames > 0 && g.updates > g.options.frames {
		return gpu.Termination
	}
	if (g.options.output != "" || g.options.exercise) && time.Since(g.started) > 15*time.Second {
		return fmt.Errorf("video did not complete its native playback check within 15 seconds: %+v", g.video.State())
	}
	return g.Stage.Update()
}

func (g *videoGame) Draw(screen *gpu.Image) {
	g.Stage.Draw(screen)
	state := g.video.State()
	if g.options.output == "" || g.captured || state.Width == 0 || state.Position < 300*time.Millisecond {
		return
	}
	frame := g.backend.Image()
	pixels := image.NewRGBA(frame.Bounds())
	frame.ReadPixels(pixels.Pix)
	g.err = capture(g.options.output, pixels)
	g.captured = true
	log.Printf("decoded %dx%d at %s, GPU texture uploads: %d", state.Width, state.Height, state.Position, g.backend.Stats().TextureUploads)
}

func capture(path string, pixels image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, pixels), f.Close())
}

func (g *videoGame) exercise() error {
	s := g.video.State()
	switch g.phase {
	case 0:
		if s.Width == 0 || s.Position < 400*time.Millisecond {
			return nil
		}
		if s.Duration < time.Second {
			return fmt.Errorf("exercise requires a video at least one second long")
		}
		if err := g.player.Pause(); err != nil {
			return err
		}
		g.pausePosition, g.pausedAt, g.phase = g.player.State().Position, g.updates, 1
	case 1:
		if g.updates-g.pausedAt < 15 {
			return nil
		}
		if delta := s.Position - g.pausePosition; delta > 80*time.Millisecond || delta < -80*time.Millisecond {
			return fmt.Errorf("paused video advanced by %s", delta)
		}
		g.seekPosition = s.Duration * 3 / 5
		if err := g.player.Seek(g.seekPosition); err != nil {
			return err
		}
		g.phase = 2
	case 2:
		if s.Position < g.seekPosition-80*time.Millisecond {
			return nil
		}
		if err := g.player.SetVolume(.25); err != nil {
			return err
		}
		if err := g.player.SetMuted(true); err != nil {
			return err
		}
		if got := g.player.State(); got.Volume != .25 || !got.Muted {
			return fmt.Errorf("native audio controls did not update")
		}
		if err := g.player.Play(); err != nil {
			return err
		}
		g.phase = 3
	case 3:
		if s.Position > g.seekPosition+300*time.Millisecond {
			log.Printf("verified native playback %dx%d, pause, seek to %s, volume, mute, and resume", s.Width, s.Height, g.seekPosition)
			g.finished = true
		}
	}
	return nil
}
