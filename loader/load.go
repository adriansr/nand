package loader

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"nand/tester"
	"nand/types"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Name       string
	Components []types.Component
}

type loadFile struct {
	Name       string
	Components []loadedComponent
}

func LoadFile(filename string) (*Project, error) {
	contents, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return Load(contents)
}

func Load(contents []byte) (*Project, error) {
	var loaded loadFile
	if err := yaml.Unmarshal(contents, &loaded); err != nil {
		return nil, err
	}
	proj, err := loaded.build()
	if err != nil {
		return nil, err
	}
	return proj, nil
}

type loadedComponent struct {
	Name        string
	Internals   map[string]string
	Connections []loadedConnection
	Inputs      []inputMapping
	Outputs     []outputMapping
	Test        testList
}

type loadedConnection struct {
	From pinRef
	To   MaybeList[pinRef]
}

type inputMapping struct {
	Name string
	To   MaybeList[pinRef]
}

type outputMapping struct {
	Name string
	From pinRef
}

type pinRef [2]string

var errBadFormat = errors.New("bad pinref format. Expected name.pin")

func (p *pinRef) UnmarshalYAML(node *yaml.Node) error {
	var fullRef string
	if err := node.Decode(&fullRef); err != nil {
		return fmt.Errorf("decoding pinRef at %d: %w", node.Line, err)
	}
	parts := strings.SplitN(fullRef, ".", 3)
	if len(parts) != 2 {
		return fmt.Errorf("decoding pinRef at %d: %w", node.Line, errBadFormat)
	}
	p[0] = parts[0]
	p[1] = parts[1]
	return nil
}

func (p pinRef) String() string {
	return fmt.Sprintf("%s.%s", p[0], p[1])
}

type MaybeList[T any] []T

func (list *MaybeList[T]) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		var t T
		if err := node.Decode(&t); err != nil {
			return fmt.Errorf("decoding MaybeList as single item: %w", err)
		}
		*list = []T{t}
		return nil
	}
	var tt []T
	if err := node.Decode(&tt); err != nil {
		return fmt.Errorf("decoding MaybeList as sequence: %w", err)
	}
	*list = tt
	return nil
}

// expand turns ranged names and pin references into their explicit,
// one-element-per-pin form.
func (im inputMapping) expand() ([]inputMapping, error) {
	names, err := expandRange(im.Name)
	if err != nil {
		return nil, fmt.Errorf("input %q: %w", im.Name, err)
	}

	targets := make([][]pinRef, len(im.To))
	for i, to := range im.To {
		expanded, err := to.expand()
		if err != nil {
			return nil, fmt.Errorf("input %q target %s: %w", im.Name, to, err)
		}
		targets[i] = expanded
	}

	if len(names) == 1 {
		mapping := inputMapping{Name: names[0]}
		for _, expanded := range targets {
			mapping.To = append(mapping.To, expanded...)
		}
		return []inputMapping{mapping}, nil
	}

	for i, expanded := range targets {
		if len(expanded) != len(names) {
			return nil, fmt.Errorf("input %q expands to %d inputs but target %s expands to %d pins", im.Name, len(names), im.To[i], len(expanded))
		}
	}

	mappings := make([]inputMapping, len(names))
	for i, name := range names {
		mapping := inputMapping{Name: name}
		for _, expanded := range targets {
			mapping.To = append(mapping.To, expanded[i])
		}
		mappings[i] = mapping
	}
	return mappings, nil
}

func (om outputMapping) expand() ([]outputMapping, error) {
	names, err := expandRange(om.Name)
	if err != nil {
		return nil, fmt.Errorf("output %q: %w", om.Name, err)
	}
	sources, err := om.From.expand()
	if err != nil {
		return nil, fmt.Errorf("output %q source %s: %w", om.Name, om.From, err)
	}
	if len(names) != len(sources) {
		return nil, fmt.Errorf("output %q expands to %d outputs but source %s expands to %d pins", om.Name, len(names), om.From, len(sources))
	}

	mappings := make([]outputMapping, len(names))
	for i := range names {
		mappings[i] = outputMapping{Name: names[i], From: sources[i]}
	}
	return mappings, nil
}

func (lc loadedConnection) expand() ([]loadedConnection, error) {
	froms, err := lc.From.expand()
	if err != nil {
		return nil, fmt.Errorf("connection from %s: %w", lc.From, err)
	}

	targets := make([][]pinRef, len(lc.To))
	for i, to := range lc.To {
		expanded, err := to.expand()
		if err != nil {
			return nil, fmt.Errorf("connection from %s target %s: %w", lc.From, to, err)
		}
		targets[i] = expanded
	}

	// A single source may fan out to any number of targets.
	if len(froms) == 1 {
		connection := loadedConnection{From: froms[0]}
		for _, expanded := range targets {
			connection.To = append(connection.To, expanded...)
		}
		return []loadedConnection{connection}, nil
	}

	for i, expanded := range targets {
		if len(expanded) != len(froms) {
			return nil, fmt.Errorf("connection from %s expands to %d sources but target %s expands to %d pins", lc.From, len(froms), lc.To[i], len(expanded))
		}
	}

	connections := make([]loadedConnection, len(froms))
	for i, from := range froms {
		connection := loadedConnection{From: from}
		for _, expanded := range targets {
			connection.To = append(connection.To, expanded[i])
		}
		connections[i] = connection
	}
	return connections, nil
}

func (lc *loadedComponent) expand() (*loadedComponent, error) {
	expanded := *lc

	expanded.Internals = make(map[string]string, len(lc.Internals))
	for name, typ := range lc.Internals {
		names, err := expandRange(name)
		if err != nil {
			return nil, fmt.Errorf("internal %q: %w", name, err)
		}
		for _, expandedName := range names {
			if _, exists := expanded.Internals[expandedName]; exists {
				return nil, fmt.Errorf("duplicate internal name %q generated by %q", expandedName, name)
			}
			expanded.Internals[expandedName] = typ
		}
	}

	expanded.Inputs = nil
	for _, input := range lc.Inputs {
		inputs, err := input.expand()
		if err != nil {
			return nil, err
		}
		expanded.Inputs = append(expanded.Inputs, inputs...)
	}

	expanded.Outputs = nil
	for _, output := range lc.Outputs {
		outputs, err := output.expand()
		if err != nil {
			return nil, err
		}
		expanded.Outputs = append(expanded.Outputs, outputs...)
	}

	expanded.Connections = nil
	for _, connection := range lc.Connections {
		connections, err := connection.expand()
		if err != nil {
			return nil, err
		}
		expanded.Connections = append(expanded.Connections, connections...)
	}

	return &expanded, nil
}

type buildFn func(name string) types.Component

type buildInternals struct {
	known     map[string]buildFn
	internals map[string]types.Component
}

func (lf *loadFile) build() (*Project, error) {
	var (
		proj  Project
		build buildInternals
	)
	proj.Name = lf.Name
	build.known = make(map[string]buildFn, len(lf.Components)+1)
	build.known["nand"] = func(name string) types.Component { return types.NewNand(name, 2) }

	for _, component := range lf.Components {
		if _, ok := build.known[component.Name]; ok {
			return nil, fmt.Errorf("duplicate component name: %s", component.Name)
		}
		bf, err := component.build(&build)
		if err != nil {
			return nil, fmt.Errorf("loading component name: %s: %w", component.Name, err)
		}
		build.known[component.Name] = bf
	}
	proj.Components = make([]types.Component, 0, len(lf.Components))
	for _, component := range lf.Components {
		proj.Components = append(proj.Components, build.known[component.Name](component.Name))
	}
	return &proj, nil
}

type testRunner struct {
	name    string
	inputs  []*types.Input
	outputs []*types.Output
	// We keep references to the internal components so they stay alive or just for structure.
	internals map[string]types.Component
}

func newTestRunner(name string, internals map[string]types.Component) *testRunner {
	tr := &testRunner{
		name:      name,
		internals: internals,
	}
	return tr
}
func (tr *testRunner) Name() string {
	return tr.name
}

func (tr *testRunner) Inputs() []*types.Input {
	return tr.inputs
}

func (tr *testRunner) Outputs() []*types.Output {
	return tr.outputs
}

func (tr *testRunner) Ready() bool {
	for _, in := range tr.inputs {
		if !in.Value().IsSet() {
			return false
		}
	}
	return true
}

func (tr *testRunner) Update(ctx *types.ChangeContext) {
	for _, in := range tr.inputs {
		if in.Value().IsSet() {
			in.Parent().Update(ctx)
		} else {
			panic("wtf")
		}
	}
}

func (lc *loadedComponent) build(build *buildInternals) (buildFn, error) {
	expanded, err := lc.expand()
	if err != nil {
		return nil, err
	}

	// 1. Run the test with a throwaway instance
	tr, err := expanded.instantiate(expanded.Name, build.known)
	if err != nil {
		return nil, err
	}
	if len(expanded.Test) > 0 {
		tester.Test(tr, [][]uint8(expanded.Test))
	}

	// 2. Return the build function that produces new instances
	return func(name string) types.Component {
		comp, err := expanded.instantiate(name, build.known)
		if err != nil {
			panic(fmt.Sprintf("failed to instantiate component %s: %v", name, err))
		}
		return comp
	}, nil
}

func (lc *loadedComponent) instantiate(name string, known map[string]buildFn) (*testRunner, error) {
	build := &buildInternals{
		known:     known,
		internals: make(map[string]types.Component, len(lc.Internals)),
	}
	for intName, intType := range lc.Internals {
		fn, ok := build.known[intType]
		if !ok {
			return nil, fmt.Errorf("unknown component type: %s in %s internals for %s", intType, intName, lc.Name)
		}
		build.internals[intName] = fn(intType)
	}
	for _, conn := range lc.Connections {
		out, err := build.lookupOutput(conn.From)
		if err != nil {
			return nil, err
		}
		for _, to := range conn.To {
			inp, err := build.lookupInput(to)
			if err != nil {
				return nil, err
			}
			if err := out.Connect(inp); err != nil {
				return nil, fmt.Errorf("already connected[%s]: %w", to, err)
			}
		}
	}

	tr := newTestRunner(name, build.internals)
	inputs := make([]*types.Input, len(lc.Inputs))
	for idx, inp := range lc.Inputs {
		line := &types.Line{}
		line.Input = types.NewInput(inp.Name, line)
		line.Output = types.NewOutput("_out_" + inp.Name)
		inputs[idx] = line.Input
		for _, to := range inp.To {
			target, err := build.lookupInput(to)
			if err != nil {
				return nil, err
			}
			if err := line.Output.Connect(target); err != nil {
				return nil, fmt.Errorf("already connected [%s]: %w", to, err)
			}
		}
	}
	tr.inputs = inputs

	outputs := make([]*types.Output, len(lc.Outputs))
	for idx, outp := range lc.Outputs {
		source, err := build.lookupOutput(outp.From)
		if err != nil {
			return nil, err
		}
		source.Rename(outp.Name)
		outputs[idx] = source
	}
	tr.outputs = outputs
	return tr, nil
}

func (bi *buildInternals) lookupInput(addr pinRef) (*types.Input, error) {
	cc, found := bi.internals[addr[0]]
	if !found {
		return nil, fmt.Errorf("pinref %s: internal %s not found", addr, addr[0])
	}
	for _, inp := range cc.Inputs() {
		if inp.Name() == addr[1] {
			return inp, nil
		}
	}
	return nil, fmt.Errorf("pinref %s: input %s not found", addr, addr[1])
}

func (bi *buildInternals) lookupOutput(addr pinRef) (*types.Output, error) {
	cc, found := bi.internals[addr[0]]
	if !found {
		return nil, fmt.Errorf("pinref %s: internal %s not found", addr.String(), addr[0])
	}
	for _, o := range cc.Outputs() {
		if o.Name() == addr[1] {
			return o, nil
		}
	}
	return nil, fmt.Errorf("pinref %s: output %s not found", addr.String(), addr[1])
}
