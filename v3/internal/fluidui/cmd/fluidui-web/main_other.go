//go:build !js || !wasm

package main

import "log"

func main() { log.Fatal("Use python3 scripts/browser.py --serve to run the browser demo") }
