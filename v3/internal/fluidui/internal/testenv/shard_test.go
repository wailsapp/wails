package testenv

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// testFlags is a flag set with the testing flags planSharding reads, parsed
// from args.
func testFlags(t *testing.T, args ...string) *flag.FlagSet {
	t.Helper()
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	for _, name := range []string{"test.run", "test.list", "test.bench", "test.fuzz", "test.coverprofile", "test.gocoverdir",
		"test.cpuprofile", "test.memprofile", "test.blockprofile", "test.mutexprofile", "test.trace", "test.testlogfile",
		"test.timeout", "test.count", "test.v"} {
		flags.String(name, "", "")
	}
	flags.Bool("test.failfast", false, "")
	flags.Bool("test.fuzzworker", false, "")
	if err := flags.Parse(args); err != nil {
		t.Fatal(err)
	}
	return flags
}

// someTests lists n tests named Test000…, whatever the pattern.
func someTests(n int) func(string) ([]string, error) {
	return func(string) ([]string, error) {
		names := make([]string, n)
		for i := range names {
			names[i] = fmt.Sprintf("Test%03d", i)
		}
		return names, nil
	}
}

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestPlanShardingPassesTheRunsFlagsAndPicksItsOwnRun(t *testing.T) {
	flags := testFlags(t, "-test.run=Test0", "-test.timeout=30m", "-test.count=3", "-test.v=test2json", "-test.testlogfile=/tmp/log", "-test.failfast")
	var listed string
	plan, ok := planSharding(env(map[string]string{ShardsEnv: "4"}), flags, false, func(pattern string) ([]string, error) {
		listed = pattern
		return someTests(100)(pattern)
	}, []string{"Test050"})
	if !ok {
		t.Fatal("a run of 100 tests is not sharded")
	}
	if listed != "Test0" {
		t.Fatalf("listed the tests -test.run=%q picks, want the run's own pattern Test0", listed)
	}
	want := []string{"-test.count=3", "-test.failfast=true", "-test.timeout=30m", "-test.v=test2json"}
	if !reflect.DeepEqual(plan.args, want) {
		t.Fatalf("children get %q, want %q: everything but -test.run and the go command's test log", plan.args, want)
	}
	if plan.workers != 4 || !plan.failFast {
		t.Fatalf("workers %d failFast %v, want 4 and true", plan.workers, plan.failFast)
	}
	if got := plan.batches[0]; !reflect.DeepEqual(got, []string{"Test050"}) {
		t.Fatalf("first batch %q, want the heavy test alone", got)
	}
	var all []string
	for _, batch := range plan.batches {
		all = append(all, batch...)
	}
	slices.Sort(all)
	if names, _ := someTests(100)(""); !slices.Equal(all, names) {
		t.Fatalf("the batches run %d tests, want each of the 100 once", len(all))
	}
}

func TestPlanShardingLeavesRunsThatDoNotSuitIt(t *testing.T) {
	sharded := map[string]string{ShardsEnv: "4"}
	for _, c := range []struct {
		name     string
		env      map[string]string
		args     []string
		covering bool
		tests    int
	}{
		{name: "a few tests", env: sharded, args: []string{"-test.run=TestGenerated"}, tests: minShardedTests - 1},
		{name: "a subtest", env: sharded, args: []string{"-test.run=TestA/one"}, tests: 100},
		{name: "a child of a sharded run", env: map[string]string{ShardsEnv: "4", shardChildEnv: "1"}, tests: 100},
		{name: "one process asked for", env: map[string]string{ShardsEnv: "1"}, tests: 100},
		{name: "listing", env: sharded, args: []string{"-test.list=."}, tests: 100},
		{name: "benchmarks", env: sharded, args: []string{"-test.bench=."}, tests: 100},
		{name: "fuzzing", env: sharded, args: []string{"-test.fuzz=FuzzX"}, tests: 100},
		{name: "a fuzz worker", env: sharded, args: []string{"-test.fuzzworker"}, tests: 100},
		{name: "a cover profile", env: sharded, args: []string{"-test.coverprofile=c.out"}, tests: 100},
		{name: "coverage", env: sharded, covering: true, tests: 100},
		{name: "a CPU profile", env: sharded, args: []string{"-test.cpuprofile=cpu.out"}, tests: 100},
		{name: "a trace", env: sharded, args: []string{"-test.trace=trace.out"}, tests: 100},
	} {
		if _, ok := planSharding(env(c.env), testFlags(t, c.args...), c.covering, someTests(c.tests), nil); ok {
			t.Errorf("%s: sharded, want the tests run in this process", c.name)
		}
	}
	if _, ok := planSharding(env(sharded), testFlags(t), false, func(string) ([]string, error) { return nil, errors.New("no list") }, nil); ok {
		t.Error("sharded although the tests could not be listed")
	}
}

func TestShardWorkersFollowTheSettingAndTheMachine(t *testing.T) {
	for _, c := range []struct {
		setting string
		cpus    int
		race    bool
		want    int
	}{
		{"", 32, false, 8}, {"", 64, false, 8}, {"", 12, false, 3}, {"", 2, false, 1},
		{"", 32, true, 4}, {"6", 32, false, 6}, {"0", 32, false, 1}, {"x", 16, false, 4},
	} {
		if got := shardWorkers(c.setting, c.cpus, c.race); got != c.want {
			t.Errorf("shardWorkers(%q, %d, %v) = %d, want %d", c.setting, c.cpus, c.race, got, c.want)
		}
	}
}

func TestShardBatchesPutHeavyTestsFirstAndAlone(t *testing.T) {
	names, _ := someTests(10)("")
	got := shardBatches(names, []string{"Test007", "TestGone", "Test002", "Test007"}, 1)
	want := [][]string{{"Test007"}, {"Test002"}, {"Test000"}, {"Test001"}, {"Test003"}, {"Test004"}, {"Test005"}, {"Test006"}, {"Test008"}, {"Test009"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("batches %q, want %q", got, want)
	}
	// A prefix entry puts each test it matches alone, in their usual order,
	// after the entries before it and without repeating a test named twice.
	got = shardBatches([]string{"TestA", "TestWalkB", "TestC", "TestWalkA", "TestD"}, []string{"TestWalkA", "TestWalk*", "TestNone*", "TestC"}, 1)
	want = [][]string{{"TestWalkA"}, {"TestWalkB"}, {"TestC"}, {"TestA"}, {"TestD"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("batches with a prefix %q, want %q", got, want)
	}
	names, _ = someTests(1000)("")
	batches := shardBatches(names, nil, 8)
	if len(batches) < 8*8-1 || len(batches) > 8*8 {
		t.Fatalf("1000 tests for 8 processes make %d batches, want about 8 each so they finish together", len(batches))
	}
}

func TestRunPatternPicksExactlyTheNames(t *testing.T) {
	pattern := runPattern([]string{"TestA", "TestA2"})
	if pattern != "^(TestA|TestA2)$" {
		t.Fatalf("pattern %q", pattern)
	}
}

func TestTrimSummaryDropsTheClosingLine(t *testing.T) {
	for _, c := range []struct {
		output, body, marker string
		found                bool
	}{
		{"=== RUN   TestA\n--- PASS: TestA (0.00s)\nPASS\n", "=== RUN   TestA\n--- PASS: TestA (0.00s)\n", "", true},
		{"--- FAIL: TestA (0.00s)\nFAIL\n", "--- FAIL: TestA (0.00s)\n", "", true},
		{"\x16=== RUN   TestA\n\x16--- PASS: TestA (0.00s)\n\x16=== NAME  \n\x16PASS\n", "\x16=== RUN   TestA\n\x16--- PASS: TestA (0.00s)\n\x16=== NAME  \n", "\x16", true},
		{"panic: boom\n\ngoroutine 1 [running]:\n", "panic: boom\n\ngoroutine 1 [running]:\n", "", false},
		{"", "", "", false},
	} {
		body, marker, found := trimSummary([]byte(c.output))
		if string(body) != c.body || marker != c.marker || found != c.found {
			t.Errorf("trimSummary(%q) = %q, %q, %v; want %q, %q, %v", c.output, body, marker, found, c.body, c.marker, c.found)
		}
	}
}

func TestShardPlanRunPrintsEachChildWholeAndOneSummary(t *testing.T) {
	plan := shardPlan{workers: 3, args: []string{"-test.v=test2json"}, batches: [][]string{{"TestA"}, {"TestB", "TestC"}, {"TestD"}}}
	var mu sync.Mutex
	var runs [][]string
	var out bytes.Buffer
	code := plan.run(&out, func(args []string) shardResult {
		mu.Lock()
		runs = append(runs, args)
		mu.Unlock()
		run := strings.TrimSuffix(strings.TrimPrefix(args[len(args)-1], "-test.run=^("), ")$")
		var b strings.Builder
		for _, name := range strings.Split(run, "|") {
			fmt.Fprintf(&b, "\x16=== RUN   %s\n\x16--- PASS: %s (0.00s)\n", name, name)
		}
		b.WriteString("\x16PASS\n")
		return shardResult{output: []byte(b.String())}
	})
	if code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if len(runs) != 3 || runs[0][0] != "-test.v=test2json" {
		t.Fatalf("children ran with %q", runs)
	}
	text := out.String()
	if strings.Count(text, "--- PASS") != 4 || strings.Count(text, "\x16PASS\n") != 1 || !strings.HasSuffix(text, "\x16PASS\n") {
		t.Fatalf("output %q: want each test's lines and one closing \\x16PASS", text)
	}
	if !strings.Contains(text, "\x16=== RUN   TestB\n\x16--- PASS: TestB (0.00s)\n\x16=== RUN   TestC\n") {
		t.Fatalf("a child's output was split up: %q", text)
	}
}

func TestShardPlanRunFailsWhenAChildFails(t *testing.T) {
	plan := shardPlan{workers: 1, failFast: true, batches: [][]string{{"TestA"}, {"TestB"}, {"TestC"}}}
	var out bytes.Buffer
	ran := 0
	code := plan.run(&out, func(args []string) shardResult {
		ran++
		switch {
		case strings.Contains(args[len(args)-1], "TestA"):
			return shardResult{output: []byte("--- FAIL: TestA (0.00s)\nFAIL\n"), err: errors.New("exit status 1")}
		default:
			return shardResult{output: []byte("panic: boom\n"), err: errors.New("exit status 2")}
		}
	})
	if code != 1 || !strings.HasSuffix(out.String(), "\nFAIL\n") {
		t.Fatalf("exit %d, output %q: want 1 and a closing FAIL", code, out.String())
	}
	if strings.Contains(out.String(), "the process running TestA") {
		t.Fatalf("a failed test's own lines say why; the run added a note: %q", out.String())
	}
	if ran > 2 {
		t.Fatalf("with -test.failfast the run started %d children after the first failure", ran-1)
	}
	out.Reset()
	plan.failFast = false
	ran = 0
	plan.run(&out, func(args []string) shardResult {
		ran++
		if strings.Contains(args[len(args)-1], "TestB") {
			return shardResult{output: []byte("panic: boom\n"), err: errors.New("exit status 2")}
		}
		return shardResult{output: []byte("PASS\n")}
	})
	if ran != 3 || !strings.Contains(out.String(), "panic: boom\ntestenv: the process running TestB ended: exit status 2\n") {
		t.Fatalf("ran %d, output %q: want every batch run and the crash named", ran, out.String())
	}
}

// TestMainShardedRunsTestsInSeveralProcesses runs testdata/sharded, 70 tests
// whose TestMain is MainSharded, with the go command, as the merge gate does.
func TestMainShardedRunsTestsInSeveralProcesses(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test binary")
	}
	run := func(t *testing.T, extraEnv []string, args ...string) (string, map[string][2]string, error) {
		t.Helper()
		record := t.TempDir()
		cmd := exec.Command("go", append([]string{"test", "-count=1"}, append(args, "./testdata/sharded")...)...)
		cmd.Env = append(append(os.Environ(), "SHARDED_RECORD="+record, ShardsEnv+"=4"), extraEnv...)
		output, err := cmd.CombinedOutput()
		ran := map[string][2]string{}
		entries, _ := os.ReadDir(record)
		for _, entry := range entries {
			body, _ := os.ReadFile(filepath.Join(record, entry.Name()))
			pid, home, _ := strings.Cut(string(body), " ")
			ran[entry.Name()] = [2]string{pid, home}
		}
		return string(output), ran, err
	}
	distinct := func(ran map[string][2]string, field int) int {
		seen := map[string]bool{}
		for _, r := range ran {
			seen[r[field]] = true
		}
		return len(seen)
	}

	output, ran, err := run(t, nil)
	if err != nil || len(ran) != 70 {
		t.Fatalf("go test: %v, %d tests ran, want 70 passing:\n%s", err, len(ran), output)
	}
	if processes, homes := distinct(ran, 0), distinct(ran, 1); processes < 4 || homes != processes {
		t.Fatalf("the tests ran in %d processes with %d homes; want several processes, each isolated in its own home", processes, homes)
	}
	if ran["Test70"][0] == ran["Test69"][0] {
		t.Fatal("the heavy test shared its process")
	}

	output, ran, err = run(t, nil, "-run", "Test0[1-5]")
	if err != nil || len(ran) != 5 || distinct(ran, 0) != 1 {
		t.Fatalf("a run of 5 tests: %v, %d tests in %d processes; want all 5 in one:\n%s", err, len(ran), distinct(ran, 0), output)
	}

	output, ran, err = run(t, []string{"SHARDED_FAIL=Test33"})
	if err == nil || len(ran) != 70 || !strings.Contains(output, "Test33 fails as asked") || !strings.Contains(output, "FAIL\tgithub.com/") {
		t.Fatalf("a failing test: %v, %d tests ran; want the run to fail and say why:\n%s", err, len(ran), output)
	}

	output, ran, err = run(t, nil, "-json")
	if err != nil || len(ran) != 70 {
		t.Fatalf("go test -json: %v, %d tests ran:\n%s", err, len(ran), output)
	}
	passed, packagePassed := 0, false
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		var event struct{ Action, Test string }
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			t.Fatalf("go test -json printed %q", scanner.Text())
		}
		switch {
		case event.Action == "pass" && event.Test != "":
			passed++
		case event.Action == "pass":
			packagePassed = true
		}
	}
	if passed != 70 || !packagePassed {
		t.Fatalf("go test -json reported %d tests passing and the package passing %v; want 70 and true:\n%s", passed, packagePassed, output)
	}
}
