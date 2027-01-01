package main

import "testing"

func TestSoftwareRequiresBoundedTest(t *testing.T) {
	for _, frames := range []int{0, 601, -1} {
		if err := validateSoftwareTest(true, frames); err == nil {
			t.Fatalf("unbounded software test accepted: %d", frames)
		}
	}
	if err := validateSoftwareTest(true, 120); err != nil {
		t.Fatal(err)
	}
	if err := validateSoftwareTest(false, 0); err != nil {
		t.Fatal(err)
	}
}
