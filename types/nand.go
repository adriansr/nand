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

func (n *Nand) Update(ctx *ChangeContext) {
	result := False
mainLoop:
	for _, v := range n.inputs {
		switch v.Value() {
		case Unset:
			panic("unset input " + n.Name() + ":" + v.Name())
		case False:
			result = True
			break mainLoop
		}
	}
	ctx.SetOutput(n.output, result)
}
