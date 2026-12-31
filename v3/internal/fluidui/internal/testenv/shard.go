package testenv

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/ownedcmd"
)

// ShardsEnv sets how many processes MainSharded runs a package's tests in.
// "1" runs them all in this process, as Main does. Unset, it is a quarter of
// the machine's CPUs, at most 8 (at most 4 under the race detector).
const ShardsEnv = "FLUIDUI_TEST_SHARDS"

// shardChildEnv marks a process MainSharded started, which runs its share
// of the tests itself instead of sharding again.
const shardChildEnv = "FLUIDUI_TEST_SHARD_CHILD"

// ownHome makes Isolate give this process a home of its own even when it was
// started by an isolated test: it is one of a sharded run's processes.
var ownHome bool

// minShardedTests is the smallest run worth sharding: a -run that picks a
// handful of tests, such as the gated builds, runs them in this process in
// order, as before.
const minShardedTests = 64

// MainSharded is Main for a package with many slow tests that never share a
// process's state on purpose. It runs the tests in several child processes
// of this test binary at once, each one isolated by Main with its own
// temporary home, so tests that change package variables (a clock, a
// theme hook) or the home's files never meet a test running beside them.
// Inside each process tests still run one after another, in their usual
// order.
//
// heavy names the package's slowest tests. Each starts first, in a process
// of its own, so the run isn't left waiting on one long test at the end.
// A name that no longer exists is ignored, and a name ending in "*" names
// every test with that prefix.
//
// Runs that don't suit sharding run in this process exactly as Main runs
// them: a -run that picks fewer than 64 tests or names a subtest, -list,
// benchmarks, fuzzing, coverage and profiles, and FLUIDUI_TEST_SHARDS=1.
// Each child's output is printed whole when it ends, so a test's lines are
// never mixed with another's, and the run fails if any child fails.
func MainSharded(m *testing.M, heavy ...string) int {
	if os.Getenv(shardChildEnv) != "" {
		// One of a sharded run's processes. It gets a home of its own even
		// inside an isolated test, and the processes its tests start share
		// that home as usual.
		os.Unsetenv(shardChildEnv)
		ownHome = true
		return Main(m)
	}
	if !flag.Parsed() {
		flag.Parse()
	}
	plan, ok := planSharding(os.Getenv, flag.CommandLine, testing.CoverMode() != "", listTests, heavy)
	if !ok {
		return Main(m)
	}
	return plan.run(os.Stdout, runShard)
}

// shardPlan is a sharded run: the batches of tests, each run by one child
// with args plus its own -test.run, at most workers at a time.
type shardPlan struct {
	workers  int
	args     []string
	batches  [][]string
	failFast bool
}

// planSharding decides whether this run is sharded and how. covering is
// whether coverage is being collected. list returns the names of the tests a
// -test.run pattern picks.
func planSharding(getenv func(string) string, flags *flag.FlagSet, covering bool, list func(pattern string) ([]string, error), heavy []string) (shardPlan, bool) {
	if getenv(shardChildEnv) != "" {
		return shardPlan{}, false
	}
	workers := shardWorkers(getenv(ShardsEnv), runtime.NumCPU(), raceEnabled)
	if workers < 2 {
		return shardPlan{}, false
	}
	value := func(name string) string {
		if f := flags.Lookup(name); f != nil {
			return f.Value.String()
		}
		return ""
	}
	for _, name := range []string{"test.list", "test.bench", "test.fuzz", "test.coverprofile", "test.gocoverdir",
		"test.cpuprofile", "test.memprofile", "test.blockprofile", "test.mutexprofile", "test.trace"} {
		if value(name) != "" {
			return shardPlan{}, false
		}
	}
	if value("test.fuzzworker") == "true" || covering {
		return shardPlan{}, false
	}
	pattern := value("test.run")
	if strings.Contains(pattern, "/") {
		return shardPlan{}, false
	}
	if pattern == "" {
		pattern = "."
	}
	names, err := list(pattern)
	if err != nil || len(names) < minShardedTests {
		return shardPlan{}, false
	}
	var args []string
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "test.run", "test.testlogfile":
			// Each child gets its own -test.run. The go command's test log
			// (for its result cache) can't take several writers, so the
			// run simply isn't cached.
			return
		}
		args = append(args, "-"+f.Name+"="+f.Value.String())
	})
	return shardPlan{
		workers:  min(workers, len(names)),
		args:     args,
		batches:  shardBatches(names, heavy, workers),
		failFast: value("test.failfast") == "true",
	}, true
}

// shardWorkers is the number of child processes to run at once.
func shardWorkers(setting string, cpus int, race bool) int {
	if n, err := strconv.Atoi(strings.TrimSpace(setting)); err == nil {
		return max(n, 1)
	}
	limit := 8
	if race {
		limit = 4 // each process needs several times the memory
	}
	return min(max(cpus/4, 1), limit)
}

// shardBatches splits names into the children's runs: each heavy test alone
// and first, then the rest in their usual order, in batches small enough
// that the processes finish at about the same time. A heavy entry ending in
// "*" names every test with that prefix, in their usual order, so a family
// of slow tests that keeps growing (the UX walkthroughs) needs no new entry
// for each new test.
func shardBatches(names, heavy []string, workers int) [][]string {
	listed := make(map[string]bool, len(names))
	for _, name := range names {
		listed[name] = true
	}
	alone := make(map[string]bool, len(heavy))
	var batches [][]string
	single := func(name string) {
		if listed[name] && !alone[name] {
			alone[name] = true
			batches = append(batches, []string{name})
		}
	}
	for _, entry := range heavy {
		prefix, family := strings.CutSuffix(entry, "*")
		if !family {
			single(entry)
			continue
		}
		for _, name := range names {
			if strings.HasPrefix(name, prefix) {
				single(name)
			}
		}
	}
	rest := make([]string, 0, len(names))
	for _, name := range names {
		if !alone[name] {
			rest = append(rest, name)
		}
	}
	size := max((len(rest)+workers*8-1)/(workers*8), 1)
	for len(rest) > 0 {
		n := min(size, len(rest))
		batches = append(batches, rest[:n:n])
		rest = rest[n:]
	}
	return batches
}

// runPattern is the -test.run that picks exactly the names.
func runPattern(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = regexp.QuoteMeta(name)
	}
	return "^(" + strings.Join(quoted, "|") + ")$"
}

// shardResult is what one child printed and whether it passed.
type shardResult struct {
	output []byte
	err    error
}

// run runs the batches and prints each child's output as it ends, then the
// run's PASS or FAIL line in the form the children used.
func (p shardPlan) run(out io.Writer, runChild func(args []string) shardResult) int {
	batches := make(chan []string)
	var (
		mu      sync.Mutex
		failed  bool
		summary = "PASS"
		marker  string
	)
	var wg sync.WaitGroup
	for range p.workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batches {
				args := append(append([]string(nil), p.args...), "-test.run="+runPattern(batch))
				result := runChild(args)
				body, prefix, finished := trimSummary(result.output)
				mu.Lock()
				out.Write(body)
				if prefix != "" {
					marker = prefix
				}
				if result.err != nil {
					failed = true
					if !finished {
						// A crash or a kill: no test said why.
						fmt.Fprintf(out, "testenv: the process running %s ended: %v\n", strings.Join(batch, ", "), result.err)
					}
				}
				mu.Unlock()
			}
		}()
	}
	for _, batch := range p.batches {
		mu.Lock()
		stop := failed && p.failFast
		mu.Unlock()
		if stop {
			break
		}
		batches <- batch
	}
	close(batches)
	wg.Wait()
	if failed {
		summary = "FAIL"
	}
	fmt.Fprintf(out, "%s%s\n", marker, summary)
	if failed {
		return 1
	}
	return 0
}

// trimSummary drops a child's closing PASS or FAIL line, which the parent
// prints once for the whole run, and returns the marker test2json output
// puts before it (empty in plain output).
func trimSummary(output []byte) (body []byte, marker string, found bool) {
	trimmed := bytes.TrimRight(output, "\n")
	start := bytes.LastIndexByte(trimmed, '\n') + 1
	last := string(trimmed[start:])
	marker = strings.TrimSuffix(strings.TrimSuffix(last, "PASS"), "FAIL")
	if marker == last || strings.Trim(marker, "\x16") != "" {
		return output, "", false
	}
	return output[:start], marker, true
}

// runShard runs this test binary with args as a child that tests rather than
// shards, and returns all it printed. The child dies with this process.
func runShard(args []string) shardResult {
	cmd := ownedcmd.Command(context.Background(), os.Args[0], args...)
	cmd.Env = append(os.Environ(), shardChildEnv+"=1")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	wait, err := ownedcmd.Start(cmd)
	if err == nil {
		err = wait()
	}
	return shardResult{output: output.Bytes(), err: err}
}

// listTests returns the tests, examples and fuzz targets (whose seed inputs
// run as tests) that pattern picks, as this binary's -test.list prints them.
func listTests(pattern string) ([]string, error) {
	cmd := ownedcmd.Command(context.Background(), os.Args[0], "-test.list="+pattern)
	cmd.Env = append(os.Environ(), shardChildEnv+"=1")
	output, err := ownedcmd.Output(cmd)
	if err != nil {
		return nil, err
	}
	var names []string
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Example") || strings.HasPrefix(name, "Fuzz") {
			names = append(names, name)
		}
	}
	return names, scanner.Err()
}
