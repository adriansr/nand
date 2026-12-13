package loader

import (
	"reflect"
	"slices"
	"testing"
)

func TestExpandRange(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"literal", "data", []string{"data"}},
		{"hyphenated literal", "my-input", []string{"my-input"}},
		{"ascending", "data0-3", []string{"data0", "data1", "data2", "data3"}},
		{"descending", "data3-0", []string{"data3", "data2", "data1", "data0"}},
		{"multi digit", "in10-12", []string{"in10", "in11", "in12"}},
		{"zero padded", "01-03", []string{"01", "02", "03"}},
		{"single item range", "data0-0", []string{"data0"}},
		{"no prefix", "0-2", []string{"0", "1", "2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expandRange(tt.in)
			if err != nil {
				t.Fatalf("expandRange(%q): %v", tt.in, err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("expandRange(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestPinRefExpand(t *testing.T) {
	tests := []struct {
		name string
		ref  pinRef
		want []pinRef
	}{
		{
			name: "literal",
			ref:  pinRef{"blabla", "s0"},
			want: []pinRef{{"blabla", "s0"}},
		},
		{
			name: "pin range",
			ref:  pinRef{"blabla", "s0-2"},
			want: []pinRef{{"blabla", "s0"}, {"blabla", "s1"}, {"blabla", "s2"}},
		},
		{
			name: "component range",
			ref:  pinRef{"bit0-2", "out"},
			want: []pinRef{{"bit0", "out"}, {"bit1", "out"}, {"bit2", "out"}},
		},
		{
			name: "paired ranges",
			ref:  pinRef{"bit0-2", "out0-2"},
			want: []pinRef{{"bit0", "out0"}, {"bit1", "out1"}, {"bit2", "out2"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.ref.expand()
			if err != nil {
				t.Fatalf("expand(%s): %v", tt.ref, err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("expand(%s) = %v, want %v", tt.ref, got, tt.want)
			}
		})
	}

	if _, err := (pinRef{"bit0-3", "out0-1"}).expand(); err == nil {
		t.Fatal("expected mismatched range lengths to fail")
	}
}

func TestInputMappingExpand(t *testing.T) {
	t.Run("single input fans out", func(t *testing.T) {
		mapping := inputMapping{Name: "x", To: MaybeList[pinRef]{{"d0-3", "set"}}}
		got, err := mapping.expand()
		if err != nil {
			t.Fatal(err)
		}
		want := []inputMapping{{
			Name: "x",
			To:   MaybeList[pinRef]{{"d0", "set"}, {"d1", "set"}, {"d2", "set"}, {"d3", "set"}},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expand() = %v, want %v", got, want)
		}
	})
}

func TestOutputMappingExpand(t *testing.T) {
	mapping := outputMapping{Name: "s0-3", From: pinRef{"bit0-3", "out"}}
	got, err := mapping.expand()
	if err != nil {
		t.Fatal(err)
	}
	want := []outputMapping{
		{Name: "s0", From: pinRef{"bit0", "out"}},
		{Name: "s1", From: pinRef{"bit1", "out"}},
		{Name: "s2", From: pinRef{"bit2", "out"}},
		{Name: "s3", From: pinRef{"bit3", "out"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expand() = %v, want %v", got, want)
	}
}

func TestConnectionExpand(t *testing.T) {
	t.Run("zip ranges", func(t *testing.T) {
		conn := loadedConnection{
			From: pinRef{"bit0-3", "out"},
			To:   MaybeList[pinRef]{{"next0-3", "in"}},
		}
		got, err := conn.expand()
		if err != nil {
			t.Fatal(err)
		}
		want := []loadedConnection{
			{From: pinRef{"bit0", "out"}, To: MaybeList[pinRef]{{"next0", "in"}}},
			{From: pinRef{"bit1", "out"}, To: MaybeList[pinRef]{{"next1", "in"}}},
			{From: pinRef{"bit2", "out"}, To: MaybeList[pinRef]{{"next2", "in"}}},
			{From: pinRef{"bit3", "out"}, To: MaybeList[pinRef]{{"next3", "in"}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expand() = %v, want %v", got, want)
		}
	})

	t.Run("shifted ranges", func(t *testing.T) {
		conn := loadedConnection{
			From: pinRef{"a", "s0-3"},
			To:   MaybeList[pinRef]{{"b", "x4-7"}},
		}
		got, err := conn.expand()
		if err != nil {
			t.Fatal(err)
		}
		want := []loadedConnection{
			{From: pinRef{"a", "s0"}, To: MaybeList[pinRef]{{"b", "x4"}}},
			{From: pinRef{"a", "s1"}, To: MaybeList[pinRef]{{"b", "x5"}}},
			{From: pinRef{"a", "s2"}, To: MaybeList[pinRef]{{"b", "x6"}}},
			{From: pinRef{"a", "s3"}, To: MaybeList[pinRef]{{"b", "x7"}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expand() = %v, want %v", got, want)
		}
	})

	t.Run("single source fans out", func(t *testing.T) {
		conn := loadedConnection{
			From: pinRef{"zero", "out"},
			To:   MaybeList[pinRef]{{"add", "b0-2"}},
		}
		got, err := conn.expand()
		if err != nil {
			t.Fatal(err)
		}
		want := []loadedConnection{{
			From: pinRef{"zero", "out"},
			To:   MaybeList[pinRef]{{"add", "b0"}, {"add", "b1"}, {"add", "b2"}},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expand() = %v, want %v", got, want)
		}
	})
}

const rangedSample = `
name: ranged-sample
components:
  - name: inv
    internals:
      n: nand
    inputs:
      - name: in
        to:
          - n.in0
          - n.in1
    outputs:
      - name: out
        from: n.out
  - name: inv4
    internals:
      inv0-3: inv
    inputs:
      - name: in0-3
        to: inv0-3.in
    outputs:
      - name: out0-3
        from: inv0-3.out
    test:
      - [0, 0, 0, 0, 1, 1, 1, 1]
      - [1, 1, 1, 1, 0, 0, 0, 0]
      - [0, 1, 0, 1, 1, 0, 1, 0]
`

func TestLoadRangedComponent(t *testing.T) {
	proj, err := Load([]byte(rangedSample))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	inv4 := proj.Components[len(proj.Components)-1]
	inputs, outputs := inv4.Inputs(), inv4.Outputs()
	if len(inputs) != 4 || len(outputs) != 4 {
		t.Fatalf("got %d inputs and %d outputs, want 4 and 4", len(inputs), len(outputs))
	}
	for i, want := range []string{"in0", "in1", "in2", "in3"} {
		if got := inputs[i].Name(); got != want {
			t.Errorf("input %d name = %q, want %q", i, got, want)
		}
	}
	for i, want := range []string{"out0", "out1", "out2", "out3"} {
		if got := outputs[i].Name(); got != want {
			t.Errorf("output %d name = %q, want %q", i, got, want)
		}
	}
}

const mismatchedSample = `
name: bad
components:
  - name: inv
    internals:
      n: nand
    inputs:
      - name: in
        to:
          - n.in0
          - n.in1
    outputs:
      - name: out
        from: n.out
  - name: bad
    internals:
      inv0: inv
      inv1: inv
    inputs:
      - name: in0-3
        to: inv0-1.in
`

func TestLoadMismatchedRanges(t *testing.T) {
	if _, err := Load([]byte(mismatchedSample)); err == nil {
		t.Fatal("expected mismatched ranges to fail")
	}
}

const duplicateInternalSample = `
name: bad
components:
  - name: inv
    internals:
      n: nand
    inputs:
      - name: in
        to:
          - n.in0
          - n.in1
    outputs:
      - name: out
        from: n.out
  - name: dup
    internals:
      inv0: inv
      inv0-1: inv
`

func TestLoadDuplicateInternalRanges(t *testing.T) {
	if _, err := Load([]byte(duplicateInternalSample)); err == nil {
		t.Fatal("expected overlapping internal ranges to fail")
	}
}
