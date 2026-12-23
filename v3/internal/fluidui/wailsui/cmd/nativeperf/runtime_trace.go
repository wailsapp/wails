package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"runtime/trace"
)

type runtimeClockAnchor struct {
	ID       string `json:"id"`
	BeforeNS int64  `json:"before_ns"`
	AfterNS  int64  `json:"after_ns"`
}

func runtimeClockSample(id string) (runtimeClockAnchor, error) {
	before, err := monotonicNS()
	if err != nil {
		return runtimeClockAnchor{}, err
	}
	trace.Log(context.Background(), "fluidui.clock", id)
	after, err := monotonicNS()
	return runtimeClockAnchor{ID: id, BeforeNS: before, AfterNS: after}, err
}

// Trace only the bounded measurement action, not startup or application teardown.
func startRuntimeTrace(path string) (func() error, error) {
	if _, err := monotonicNS(); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	if err = trace.Start(file); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	start, err := runtimeClockSample("start")
	if err != nil {
		trace.Stop()
		return nil, errors.Join(err, file.Close())
	}
	return func() error {
		end, sampleErr := runtimeClockSample("end")
		trace.Stop()
		closeErr := file.Close()
		if sampleErr != nil {
			return errors.Join(sampleErr, closeErr)
		}
		data, err := json.MarshalIndent(struct {
			Clock   string               `json:"clock"`
			Anchors []runtimeClockAnchor `json:"anchors"`
		}{"CLOCK_MONOTONIC", []runtimeClockAnchor{start, end}}, "", "  ")
		if err != nil {
			return errors.Join(err, closeErr)
		}
		return errors.Join(closeErr, os.WriteFile(path+".clock.json", append(data, '\n'), 0600))
	}, nil
}
