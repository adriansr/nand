package types

type Line struct {
	named

	Input  *Input
	Output *Output
}

func (n *Line) Inputs() []*Input {
	return []*Input{n.Input}
}

func (n *Line) Outputs() []*Output {
	return []*Output{n.Output}
}

func (n *Line) Ready() bool {
	return n.Input.Value().IsSet()
}

func (n *Line) Update(ctx *ChangeContext) {
	ctx.SetOutput(n.Output, n.Input.Value())
}
