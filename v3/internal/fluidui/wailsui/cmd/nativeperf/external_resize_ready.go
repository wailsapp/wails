package main

import (
	"encoding/json"
	"fmt"
	"io"
)

const externalResizeReadyPrefix = "NATIVEPERF_EXTERNAL_READY "

func writeExternalResizeReady(writer io.Writer, pid int, nonce string, startNS int64) error {
	if nonce == "" {
		return nil
	}
	data, err := json.Marshal(struct {
		PID     int    `json:"pid"`
		Nonce   string `json:"nonce"`
		StartNS int64  `json:"start_ns"`
	}{pid, nonce, startNS})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "%s%s\n", externalResizeReadyPrefix, data)
	return err
}
