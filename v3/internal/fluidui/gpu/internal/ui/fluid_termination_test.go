package ui

import (
	stdcontext "context"
	"errors"
	"fmt"
	"testing"
)

type terminationAlias struct{ cause error }

func (e terminationAlias) Error() string        { return "normal stop alias" }
func (e terminationAlias) Is(target error) bool { return target == RegularTermination }
func (e terminationAlias) Unwrap() error        { return e.cause }

type terminationChildren []error

func (terminationChildren) Error() string     { return "termination children" }
func (e terminationChildren) Unwrap() []error { return e }

func TestNormalTerminationPreservesGraphicsFailures(t *testing.T) {
	fatal := errors.New("graphics drain failed")
	mixed := errors.Join(RegularTermination, fatal)
	cases := []struct {
		name               string
		err                error
		standalone, hosted bool
	}{
		{"nil", nil, false, false},
		{"normal", RegularTermination, true, true},
		{"wrapped", fmt.Errorf("game: %w", RegularTermination), true, true},
		{"normal join", errors.Join(RegularTermination, RegularTermination), true, true},
		{"fatal", fatal, false, false},
		{"mixed", mixed, false, false},
		{"wrapped mixed", fmt.Errorf("run: %w", mixed), false, false},
		{"multiple wraps", fmt.Errorf("stop %w; drain %w", RegularTermination, fatal), false, false},
		{"cancelled", stdcontext.Canceled, false, true},
		{"wrapped cancelled", fmt.Errorf("host: %w", stdcontext.Canceled), false, true},
		{"normal plus cancelled", errors.Join(RegularTermination, stdcontext.Canceled), false, true},
		{"cancelled plus failure", errors.Join(stdcontext.Canceled, fatal), false, false},
		{"nil children", terminationChildren{nil, RegularTermination, nil}, true, true},
		{"only nil children", terminationChildren{nil}, false, false},
		{"empty children", terminationChildren{}, false, false},
		{"leaf alias", terminationAlias{}, true, true},
		{"alias hides failure", terminationAlias{fatal}, false, false},
		{"alias hides mixed", terminationAlias{mixed}, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsNormalTermination(tc.err, RegularTermination); got != tc.standalone {
				t.Errorf("standalone normal = %v, want %v", got, tc.standalone)
			}
			if got := IsNormalTermination(tc.err, RegularTermination, stdcontext.Canceled); got != tc.hosted {
				t.Errorf("hosted normal = %v, want %v", got, tc.hosted)
			}
		})
	}
}
