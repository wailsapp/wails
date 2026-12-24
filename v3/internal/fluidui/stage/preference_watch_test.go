package stage

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPreferenceWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &PreferenceBinding{updates: make(chan preferenceResult, 1), stop: make(chan struct{})}
		changed := make(chan struct{})
		var reads atomic.Int32
		read := func() (fluidui.SystemPreferences, error) {
			n := reads.Add(1)
			if n == 2 {
				return fluidui.SystemPreferences{}, errors.New("portal restarting")
			}
			return fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme, Dark: n > 1}, nil
		}
		go b.watch(read, func() <-chan struct{} { return changed }, time.Second)
		synctest.Wait()
		time.Sleep(30 * time.Second)
		if reads.Load() != 1 || (<-b.updates).value.Dark {
			t.Fatal("polled an idle desktop or lost the initial preference")
		}
		old := changed
		changed = make(chan struct{})
		close(old)
		synctest.Wait()
		if reads.Load() != 2 || (<-b.updates).err == nil {
			t.Fatal("missed notification or read failure")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if reads.Load() != 3 || !(<-b.updates).value.Dark {
			t.Fatal("did not recover from a failed read")
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if reads.Load() != 4 || len(b.updates) != 0 {
			t.Fatal("missed safety refresh or republished unchanged settings")
		}
		b.close()
		synctest.Wait()
		close(changed)
		time.Sleep(time.Minute)
		if reads.Load() != 4 {
			t.Fatal("closed window kept monitoring")
		}
	})
}
