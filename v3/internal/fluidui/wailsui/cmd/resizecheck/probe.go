//go:build windows || (linux && cgo && !gtk3 && resizecheck)

package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync/atomic"
	"time"
)

// screen is what a probe needs of the desktop.
type screen interface {
	// client is the window's content in screen pixels.
	client() (x, y, width, height int)
	// outside is how far past the content's right edge a press takes hold of the edge.
	outside() int
	// row reads one row of the screen as 4-byte pixels, blue first.
	row(y int) []byte
	move(x, y int)
	button(down bool)
	close()
}

// sample is what one distinct frame on screen showed, in pixels from the content's left
// edge. A mark that could not be found is -1.
type sample struct {
	at                  time.Duration
	speed               float64
	width               int // of the window's content as the row was read
	near, far, right    float64
	edge                float64 // the right end of the edge mark
	nearWidth, farWidth int
	beyond              string // the colour just past the edge mark
}

func probe(path string, speeds []float64, sweeps, low, high int) error {
	desk, err := openScreen()
	if err != nil {
		return err
	}
	defer desk.close()
	x, y, width, height := desk.client()
	if width == 0 {
		return fmt.Errorf("no %s window is showing", title)
	}
	line := y + height/2
	var (
		stop    atomic.Bool
		speed   atomic.Uint64
		samples []sample
		reads   int
		done    = make(chan struct{})
	)
	start := time.Now()
	go func() {
		defer close(done)
		runtime.LockOSThread()
		var last []byte
		for !stop.Load() {
			_, _, content, _ := desk.client()
			row := desk.row(line)
			reads++
			if bytes.Equal(row, last) {
				continue
			}
			last = slices.Clone(row)
			found := read(row, x, content)
			found.at, found.width, found.speed = time.Since(start), content, math.Float64frombits(speed.Load())
			samples = append(samples, found)
		}
	}()
	drag := func(from, to, rate float64) {
		began, took := time.Now(), time.Duration(math.Abs(to-from)/rate*float64(time.Second))
		for {
			done := min(1, float64(time.Since(began))/float64(took))
			desk.move(int(from+(to-from)*done), y+height/2)
			if done >= 1 {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}
	for _, rate := range speeds {
		speed.Store(math.Float64bits(0))
		_, _, width, _ = desk.client()
		desk.move(x+width+desk.outside(), y+height/2)
		time.Sleep(200 * time.Millisecond)
		desk.button(true)
		time.Sleep(100 * time.Millisecond)
		pointer := float64(x + width + desk.outside())
		outward, inward := float64(x+high+desk.outside()), float64(x+low+desk.outside())
		speed.Store(math.Float64bits(rate))
		drag(pointer, inward, rate)
		for range sweeps {
			drag(inward, outward, rate)
			drag(outward, inward, rate)
		}
		desk.button(false)
		time.Sleep(400 * time.Millisecond)
	}
	stop.Store(true)
	<-done
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	output := bufio.NewWriter(file)
	fmt.Fprintln(output, "ms,speed,width,near,far,right,edge,nearwidth,farwidth,beyond")
	for _, s := range samples {
		fmt.Fprintf(output, "%.2f,%.0f,%d,%.1f,%.1f,%.1f,%.1f,%d,%d,%s\n", float64(s.at)/float64(time.Millisecond), s.speed, s.width, s.near, s.far, s.right, s.edge, s.nearWidth, s.farWidth, s.beyond)
	}
	fmt.Printf("%d rows read, %d distinct, in %v\n", reads, len(samples), time.Since(start).Round(time.Millisecond))
	return output.Flush()
}

// read finds the marks in a row, past the window's left edge at x.
func read(row []byte, x, width int) sample {
	pixels := row[min(x*4, len(row)):]
	limit := len(pixels) / 4
	find := func(want func(r, g, b byte) bool) (centre float64, count int, last int) {
		sum := 0
		last = -1
		for i := range limit {
			if want(pixels[i*4+2], pixels[i*4+1], pixels[i*4]) {
				sum += i
				count++
				last = i
			}
		}
		if count == 0 {
			return -1, 0, -1
		}
		return float64(sum)/float64(count) + .5, count, last
	}
	// Past the window is whatever the desktop has, which the edge mark's colour is not.
	_, _, edge := find(func(r, g, b byte) bool { return r > 180 && b > 180 && g < 110 })
	limit = min(limit, width+1)
	if edge >= 0 {
		limit = edge
	}
	near, nearWidth, _ := find(func(r, g, b byte) bool { return r > 180 && g < 110 && b < 110 })
	far, farWidth, _ := find(func(r, g, b byte) bool { return g > 150 && r < 110 && b < 110 })
	right, _, _ := find(func(r, g, b byte) bool { return b > 180 && r < 110 && g < 110 })
	beyond := ""
	if at := (edge + 3) * 4; edge >= 0 && at+2 < len(pixels) {
		beyond = fmt.Sprintf("%02x%02x%02x", pixels[at+2], pixels[at+1], pixels[at])
	}
	return sample{near: near, far: far, right: right, edge: float64(edge + 1), nearWidth: nearWidth, farWidth: farWidth, beyond: beyond}
}

// analyze says, for each speed, how far the marks strayed from where they belong.
func analyze(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return err
	}
	type group struct {
		frames, moved, blocks int
		near, far, gap, lag   []float64
		xx, xy                float64
	}
	groups := map[float64]*group{}
	var order []float64
	for _, row := range rows[1:] {
		field := func(i int) float64 { v, _ := strconv.ParseFloat(row[i], 64); return v }
		speed := field(1)
		if speed == 0 {
			continue // setting up
		}
		g := groups[speed]
		if g == nil {
			g = &group{}
			groups[speed] = g
			order = append(order, speed)
		}
		g.frames++
		near, far, right, edge, width := field(3), field(4), field(5), field(6), field(2)
		if near < 0 || far < 0 {
			g.blocks++
			continue
		}
		dn, df := near-nearMark, far-farMark
		g.near = append(g.near, math.Abs(dn))
		g.far = append(g.far, math.Abs(df))
		if math.Abs(dn) >= 1 || math.Abs(df) >= 1 {
			g.moved++
		}
		g.xx += dn * dn
		g.xy += dn * df
		if right >= 0 && edge > 0 {
			g.gap = append(g.gap, math.Abs(edge-right-rightMark))
		}
		if right >= 0 {
			g.lag = append(g.lag, math.Abs(width-rightMark-right))
		}
	}
	fmt.Printf("%-9s %6s %6s %6s  %-20s %-20s %-20s %-20s %s\n", "px/s", "frames", "moved", "lost", "near p50/p95/max", "far p50/p95/max", "right gap p50/p95/max", "right lag p50/p95/max", "far/near")
	spread := func(v []float64) string {
		if len(v) == 0 {
			return "-"
		}
		slices.Sort(v)
		at := func(p float64) float64 { return v[min(len(v)-1, int(float64(len(v))*p))] }
		return fmt.Sprintf("%.1f/%.1f/%.1f", at(.5), at(.95), v[len(v)-1])
	}
	for _, speed := range order {
		g := groups[speed]
		ratio := "-"
		if g.xx > 0 {
			ratio = fmt.Sprintf("%.2f", g.xy/g.xx)
		}
		fmt.Printf("%-9.0f %6d %6d %6d  %-20s %-20s %-20s %-20s %s\n", speed, g.frames, g.moved, g.blocks, spread(g.near), spread(g.far), spread(g.gap), spread(g.lag), ratio)
	}
	return nil
}
