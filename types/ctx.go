package types

type ChangeContext struct {
	changed map[Component]struct{}
}

func (c *ChangeContext) SetOutput(pin *Output, val BitVal) {
	if pin.Value() == val {
		return
	}
	pin.Set(val)
	if c.changed == nil {
		c.changed = make(map[Component]struct{})
	}

	for _, dest := range pin.Consumers() {
		c.changed[dest.Parent()] = struct{}{}
	}
}

func (c *ChangeContext) Done() bool {
	return len(c.changed) == 0
}

func (c *ChangeContext) Next() Component {
	var k Component
	for k = range c.changed {
		break
	}
	delete(c.changed, k)
	return k
}
