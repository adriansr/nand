package types

import (
	"errors"
	"slices"
)

type BitVal int8

const (
	False BitVal = -1
	Unset BitVal = 0
	True  BitVal = 1
)

func (b BitVal) IsSet() bool {
	return b != Unset
}

func (b BitVal) IsTrue() bool {
	return b == True
}

func (b BitVal) IsFalse() bool {
	return b == False
}

func MakeBitVal[T comparable](t T) BitVal {
	var z T
	if t != z {
		return True
	}
	return False
}

func MakeBitVals[T comparable](tt []T) []BitVal {
	res := make([]BitVal, len(tt))
	for i, t := range tt {
		res[i] = MakeBitVal(t)
	}
	return res
}

type Named interface {
	Name() string
}

type BaseComponent interface {
	Named

	Inputs() []*Input
	Outputs() []*Output
}

type Component interface {
	BaseComponent

	// Ready reports whether the component has enough input information to
	// produce a meaningful output.
	Ready() bool
	Update(ctx *ChangeContext)
}

type Evaluator interface {
	Done() bool
	Next() Component
}

type named string

func (n *named) Name() string {
	return *(*string)(n)
}

func (n *named) Rename(name string) {
	*n = named(name)
}

func newNamed(name string) named {
	return named(name)
}

type Output struct {
	named
	targets []*Input
	v       BitVal
}

type Input struct {
	named
	parent Component
	source *Output
}

func NewOutput(name string) *Output {
	return &Output{
		named: newNamed(name),
	}
}

func NewInput(name string, parent Component) *Input {
	return &Input{
		named:  newNamed(name),
		parent: parent,
	}
}

func connect(source *Output, dest *Input) error {
	if slices.Contains(source.targets, dest) {
		return errors.New("already connected to this target")
	}
	if dest.source != nil {
		return errors.New("already connected to a target")
	}
	dest.source = source
	source.targets = append(source.targets, dest)
	return nil
}

func (out *Output) Connect(in *Input) error {
	return connect(out, in)
}

func (in *Input) Connect(out *Output) error {
	return connect(out, in)
}

func (out *Output) Value() BitVal {
	return out.v
}

func (in *Input) Value() BitVal {
	return in.source.Value()
}

func (in *Input) Parent() Component {
	return in.parent
}

func (p *Output) Set(v BitVal) {
	p.v = v
}

func (p *Output) Consumers() []*Input {
	return p.targets
}
