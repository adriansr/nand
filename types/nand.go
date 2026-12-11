package types

import (
	"fmt"
)

type Nand struct {
	named

	inputs []*Input
	output *Output
}

func NewNand(name string, numInputs int) *Nand {
	n := &Nand{
		named: newNamed(name),
	}
	n.inputs = make([]*Input, numInputs)
	for i := range n.inputs {
		n.inputs[i] = NewInput(fmt.Sprintf("in%d", i), n)
	}
	n.output = NewOutput("out")
	return n
}

func (n *Nand) Inputs() []*Input {
	return n.inputs
}

func (n *Nand) Outputs() []*Output {
	return []*Output{
		n.output,
	}
}

func (n *Nand) Ready() bool {
	allSet := true
	for _, v := range n.inputs {
		switch v.Value() {
		case False:
			// NAND is false only when every input is true, so a single false
			// input is enough to know the result.
			return true
		case Unset:
			allSet = false
		}
	}
	return allSet
}

func (n *Nand) Update(ctx *ChangeContext) {
	allSet := true
	for _, v := range n.inputs {
		switch v.Value() {
		case False:
			// A single false input is enough to know the output is true,
			// regardless of any other inputs that are still unset.
			ctx.SetOutput(n.output, True)
			return
		case Unset:
			allSet = false
		}
	}
	if !allSet {
		panic("unset input " + n.Name())
	}
	ctx.SetOutput(n.output, False)
}
