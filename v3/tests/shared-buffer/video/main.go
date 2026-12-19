// Run with go run ./tests/shared-buffer/video from v3 on a Windows desktop.
package main

import (
	"context"
	_ "embed"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed index.html
var page string

const width, height, frameCount = 1280, 720, 180

type Video struct {
	frame atomic.Pointer[application.SharedBuffer]
}

func (v *Video) Open(ctx context.Context) (*application.SharedBuffer, error) {
	buffer, err := application.NewSharedBuffer(ctx, width*height*4)
	if err == nil {
		if previous := v.frame.Swap(buffer); previous != nil {
			previous.Close()
		}
	}
	return buffer, err
}

// Each mode uses the same pixel generator and checksum schedule.
func renderFrame(pixels []byte, sequence int) (uint32, error) {
	if sequence < 0 || sequence >= frameCount {
		return 0, fmt.Errorf("invalid frame number %d", sequence)
	}
	for y := range height {
		for x := range width {
			i := (y*width + x) * 4
			pixels[i] = byte(x/4 + 3*sequence)
			pixels[i+1] = byte(y/3 + sequence)
			pixels[i+2] = byte(((x+4*sequence)/64 ^ y/64) * 32)
			pixels[i+3] = 255
		}
	}
	if sequence == 0 || (sequence+1)%60 == 0 {
		return crc32.ChecksumIEEE(pixels), nil
	}
	return 0, nil
}

func (v *Video) Render(ctx context.Context, sequence int) (uint32, error) {
	var digest uint32
	err := v.frame.Load().WithBytes(ctx, func(pixels []byte) error {
		var err error
		digest, err = renderFrame(pixels, sequence)
		return err
	})
	return digest, err
}

// Streams and raw-message replies carry the same eight-byte header and RGBA body.
// Stream.Send owns the packet after sending, so each response has its own storage.
func framePacket(number string) ([]byte, error) {
	sequence, err := strconv.Atoi(number)
	if err != nil || sequence < 0 || sequence >= frameCount {
		return nil, fmt.Errorf("invalid frame number %q", number)
	}
	packet := make([]byte, 8+width*height*4)
	digest, err := renderFrame(packet[8:], sequence)
	if err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint32(packet, uint32(sequence))
	binary.LittleEndian.PutUint32(packet[4:], digest)
	return packet, nil
}

func streamFrames(conn *application.StreamConn) {
	defer conn.Close()
	for {
		number, err := conn.Receive()
		if err != nil {
			return
		}
		packet, err := framePacket(string(number))
		if err != nil || conn.Send(packet) != nil {
			return
		}
	}
}

// System.invoke is frontend-to-Go. Use the documented event reply pattern;
// Go's []byte event payload reaches the frontend as a base64 string.
func rawFrame(window application.Window, message string, origin *application.OriginInfo) {
	if origin == nil || (origin.TopOrigin != "" && origin.Origin != origin.TopOrigin) {
		return
	}
	source, err := url.Parse(origin.Origin)
	if err != nil || !(source.Scheme == "http" && source.Host == "wails.localhost" ||
		source.Scheme == "wails" && source.Host == "localhost") {
		return
	}
	// The full request is also the unique reply event name for this frame.
	if !strings.HasPrefix(message, "video/") || len(message) > 64 {
		return
	}
	run, number, ok := strings.Cut(message[len("video/"):], "/")
	if !ok || run == "" {
		return
	}
	if packet, err := framePacket(number); err == nil {
		window.EmitEvent(message, packet)
	}
}

func main() {
	app := application.New(application.Options{
		Name:              "Shared buffer video test",
		RawMessageHandler: rawFrame,
		Services:          []application.Service{application.NewService(&Video{})},
		Assets: application.AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, page)
		})},
	})
	app.HandleStream("video", streamFrames)
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Shared buffer video test", Width: 1000, Height: 740})
	if err := app.Run(); err != nil {
		panic(err)
	}
}
