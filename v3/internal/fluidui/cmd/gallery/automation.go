package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

func startGalleryAutomation(game *stage.Stage, mode, directory string) (func(), error) {
	if mode == "" {
		return func() {}, nil
	}
	var listener net.Listener
	var err error
	if mode != "stdio" {
		host, _, splitErr := net.SplitHostPort(mode)
		if splitErr != nil {
			return nil, fmt.Errorf("--mcp requires stdio or loopback host:port: %w", splitErr)
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("--mcp address must use a literal loopback IP")
		}
		listener, err = net.Listen("tcp", mode)
		if err != nil {
			return nil, err
		}
	}
	session, err := automation.NewSession(directory)
	if err != nil {
		if listener != nil {
			listener.Close()
		}
		return nil, err
	}
	game.Automation = session
	gpu.SetRunnableOnUnfocused(true)
	ctx, cancel := context.WithCancel(context.Background())
	if listener == nil {
		go func() {
			if err := automation.ServeStdio(ctx, session); err != nil && ctx.Err() == nil {
				log.Printf("MCP: %v", err)
			}
		}()
		return func() { cancel(); session.Close() }, nil
	}
	server := &http.Server{Handler: automation.HTTPHandler(session), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := server.Serve(listener); err != http.ErrServerClosed {
			log.Printf("MCP: %v", err)
		}
	}()
	log.Printf("MCP app automation: http://%s/mcp", listener.Addr())
	return func() { cancel(); server.Close(); session.Close() }, nil
}
