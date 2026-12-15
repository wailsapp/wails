//go:build (!darwin && !linux) || ios

package media

// NewPlayer reports platform capability; applications may inject another Player.
func NewPlayer() (Player, error) { return nil, ErrUnsupported }
