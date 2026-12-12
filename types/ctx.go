package types

import "fmt"

// ChangeContext evaluates components in waves. Components whose inputs change
// while a wave is being processed are queued for the next wave, so all changes
// produced by the current wave are applied before the next wave starts.
type ChangeContext struct {
	current map[Component]struct{}
	next    map[Component]struct{}
}

func (c *ChangeContext) schedule(component Component) {
	if c.next == nil {
		c.next = make(map[Component]struct{})
	}
	c.next[component] = struct{}{}
}

func (c *ChangeContext) SetOutput(pin *Output, val BitVal) {
	if pin.Value() == val {
		return
	}
	pin.Set(val)

	for _, dest := range pin.Consumers() {
		c.schedule(dest.Parent())
	}
}

func (c *ChangeContext) Done() bool {
	return len(c.current) == 0 && len(c.next) == 0
}

func (c *ChangeContext) Next() Component {
	for {
		if len(c.current) == 0 {
			if len(c.next) == 0 {
				panic("Next called with no pending components")
			}
			c.current, c.next = c.next, nil
		}

		for k := range c.current {
			if !k.Ready() {
				continue
			}
			delete(c.current, k)
			return k
		}

		// Nothing in this wave can make progress. Carry the blocked components
		// into the next wave, which may contain events that unblock them.
		if len(c.next) == 0 {
			reportBlocked(c.current)
		}
		for k := range c.current {
			c.next[k] = struct{}{}
		}
		c.current = nil
	}
}

func reportBlocked(components map[Component]struct{}) {
	for k := range components {
		for _, in := range k.Inputs() {
			if !in.Value().IsSet() {
				panic(fmt.Sprintf("component %q is blocked on unset input %q", k.Name(), in.Name()))
			}
		}
		panic(fmt.Sprintf("component %q is blocked", k.Name()))
	}
	panic("no pending components can make progress")
}
