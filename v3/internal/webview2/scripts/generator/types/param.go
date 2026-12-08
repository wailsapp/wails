package types

// Param is one parameter of an IDL method as parsed. How it is marshalled is
// decided in abi.go.
type Param struct {
	Direction *Direction
	Type      string
	Const     string
	Pointer   string
	Name      string
}

func (p *Param) IsOutputParam() bool {
	return p.Direction != nil && p.Direction.Dir == "out"
}

type Direction struct {
	Dir    string
	Retval string
}
