package types

import "fmt"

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
	for k := range c.changed {
		if !k.Ready() {
			continue
		}
		delete(c.changed, k)
		return k
	}

	// Nothing can make progress: at least one pending component has an input
	// that will never be set.
	for k := range c.changed {
		for _, in := range k.Inputs() {
			if !in.Value().IsSet() {
				panic(fmt.Sprintf("component %q is blocked on unset input %q", k.Name(), in.Name()))
			}
		}
		panic(fmt.Sprintf("component %q is blocked", k.Name()))
	}
	panic("Next called with no pending components")
}
