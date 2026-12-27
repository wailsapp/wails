// Package sharded is a fixture for testenv's TestMainShardedRunsTestsInSeveralProcesses:
// enough tests for MainSharded to shard, each recording the process and home
// it ran in.
package sharded

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/testenv"
)

func TestMain(m *testing.M) { os.Exit(testenv.MainSharded(m, "Test70")) }

// record writes the test's process and home to $SHARDED_RECORD/<name>, and
// fails the test $SHARDED_FAIL names.
func record(t *testing.T) {
	dir := os.Getenv("SHARDED_RECORD")
	if dir == "" {
		t.Skip("run by TestMainShardedRunsTestsInSeveralProcesses")
	}
	body := fmt.Sprintf("%d %s", os.Getpid(), os.Getenv(testenv.HomeEnv))
	if err := os.WriteFile(filepath.Join(dir, t.Name()), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SHARDED_FAIL") == t.Name() {
		t.Fatalf("%s fails as asked", t.Name())
	}
}

func Test01(t *testing.T) { record(t) }
func Test02(t *testing.T) { record(t) }
func Test03(t *testing.T) { record(t) }
func Test04(t *testing.T) { record(t) }
func Test05(t *testing.T) { record(t) }
func Test06(t *testing.T) { record(t) }
func Test07(t *testing.T) { record(t) }
func Test08(t *testing.T) { record(t) }
func Test09(t *testing.T) { record(t) }
func Test10(t *testing.T) { record(t) }
func Test11(t *testing.T) { record(t) }
func Test12(t *testing.T) { record(t) }
func Test13(t *testing.T) { record(t) }
func Test14(t *testing.T) { record(t) }
func Test15(t *testing.T) { record(t) }
func Test16(t *testing.T) { record(t) }
func Test17(t *testing.T) { record(t) }
func Test18(t *testing.T) { record(t) }
func Test19(t *testing.T) { record(t) }
func Test20(t *testing.T) { record(t) }
func Test21(t *testing.T) { record(t) }
func Test22(t *testing.T) { record(t) }
func Test23(t *testing.T) { record(t) }
func Test24(t *testing.T) { record(t) }
func Test25(t *testing.T) { record(t) }
func Test26(t *testing.T) { record(t) }
func Test27(t *testing.T) { record(t) }
func Test28(t *testing.T) { record(t) }
func Test29(t *testing.T) { record(t) }
func Test30(t *testing.T) { record(t) }
func Test31(t *testing.T) { record(t) }
func Test32(t *testing.T) { record(t) }
func Test33(t *testing.T) { record(t) }
func Test34(t *testing.T) { record(t) }
func Test35(t *testing.T) { record(t) }
func Test36(t *testing.T) { record(t) }
func Test37(t *testing.T) { record(t) }
func Test38(t *testing.T) { record(t) }
func Test39(t *testing.T) { record(t) }
func Test40(t *testing.T) { record(t) }
func Test41(t *testing.T) { record(t) }
func Test42(t *testing.T) { record(t) }
func Test43(t *testing.T) { record(t) }
func Test44(t *testing.T) { record(t) }
func Test45(t *testing.T) { record(t) }
func Test46(t *testing.T) { record(t) }
func Test47(t *testing.T) { record(t) }
func Test48(t *testing.T) { record(t) }
func Test49(t *testing.T) { record(t) }
func Test50(t *testing.T) { record(t) }
func Test51(t *testing.T) { record(t) }
func Test52(t *testing.T) { record(t) }
func Test53(t *testing.T) { record(t) }
func Test54(t *testing.T) { record(t) }
func Test55(t *testing.T) { record(t) }
func Test56(t *testing.T) { record(t) }
func Test57(t *testing.T) { record(t) }
func Test58(t *testing.T) { record(t) }
func Test59(t *testing.T) { record(t) }
func Test60(t *testing.T) { record(t) }
func Test61(t *testing.T) { record(t) }
func Test62(t *testing.T) { record(t) }
func Test63(t *testing.T) { record(t) }
func Test64(t *testing.T) { record(t) }
func Test65(t *testing.T) { record(t) }
func Test66(t *testing.T) { record(t) }
func Test67(t *testing.T) { record(t) }
func Test68(t *testing.T) { record(t) }
func Test69(t *testing.T) { record(t) }
func Test70(t *testing.T) { record(t) }
