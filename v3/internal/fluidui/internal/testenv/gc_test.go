package testenv

import "testing"

// TestTuneGCLeavesExplicitSettingsAlone: the test process collects less often
// unless GOGC or GOMEMLIMIT says otherwise, and each setting it applies is
// the one documented.
func TestTuneGCLeavesExplicitSettingsAlone(t *testing.T) {
	for _, c := range []struct {
		name         string
		env          map[string]string
		percent      int
		limit        int64
		setsPercent  bool
		setsTheLimit bool
	}{
		{name: "nothing set", env: map[string]string{}, percent: testGCPercent, limit: testMemoryLimit, setsPercent: true, setsTheLimit: true},
		{name: "GOGC set", env: map[string]string{"GOGC": "100"}},
		{name: "GOGC off", env: map[string]string{"GOGC": "off"}},
		{name: "GOMEMLIMIT set", env: map[string]string{"GOMEMLIMIT": "4GiB"}, percent: testGCPercent, setsPercent: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var percent, limit []int64
			tuneGCWith(func(key string) string { return c.env[key] },
				func(p int) int { percent = append(percent, int64(p)); return 100 },
				func(l int64) int64 { limit = append(limit, l); return 0 })
			if c.setsPercent != (len(percent) == 1) || (c.setsPercent && percent[0] != int64(c.percent)) {
				t.Errorf("GC percent calls = %v, want %v set: %v", percent, c.percent, c.setsPercent)
			}
			if c.setsTheLimit != (len(limit) == 1) || (c.setsTheLimit && limit[0] != c.limit) {
				t.Errorf("memory limit calls = %v, want %v set: %v", limit, c.limit, c.setsTheLimit)
			}
		})
	}
	if testGCPercent <= 100 || testMemoryLimit < 512<<20 {
		t.Fatalf("testGCPercent %d and testMemoryLimit %d no longer make the collector run less often within a sane ceiling", testGCPercent, testMemoryLimit)
	}
}
