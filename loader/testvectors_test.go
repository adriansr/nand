package loader

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseTestItem(t *testing.T) {
	tests := []struct {
		token string
		want  []uint8
	}{
		{"0", []uint8{0}},
		{"1", []uint8{1}},
		{"4/0", []uint8{0, 0, 0, 0}},
		{"4/5", []uint8{0, 1, 0, 1}},
		{"8/200", []uint8{1, 1, 0, 0, 1, 0, 0, 0}},
		{"8/54", []uint8{0, 0, 1, 1, 0, 1, 1, 0}},
		{"8/0xff", []uint8{1, 1, 1, 1, 1, 1, 1, 1}},
		{"8/0X01", []uint8{0, 0, 0, 0, 0, 0, 0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.token, func(t *testing.T) {
			node := &yaml.Node{Kind: yaml.ScalarNode, Value: tt.token}
			got, err := parseTestItem(node)
			if err != nil {
				t.Fatalf("parseTestItem(%q): %v", tt.token, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseTestItem(%q) = %v, want %v", tt.token, got, tt.want)
			}
		})
	}
}

func TestParseTestItemErrors(t *testing.T) {
	for _, token := range []string{
		"2",
		"",
		"8/",
		"8/0x",
		"8/256",
		"8/0x100",
		"0/0",
		"-1/0",
		"8/1/2",
		"65/0",
		"x/1",
	} {
		t.Run(token, func(t *testing.T) {
			node := &yaml.Node{Kind: yaml.ScalarNode, Value: token}
			if _, err := parseTestItem(node); err == nil {
				t.Fatalf("parseTestItem(%q) unexpectedly succeeded", token)
			}
		})
	}
}

const compactTestSample = `
name: compact-test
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
      - [4/5, 4/0xa]
`

func TestLoadCompactTestVectors(t *testing.T) {
	if _, err := Load([]byte(compactTestSample)); err != nil {
		t.Fatalf("Load error: %v", err)
	}
}
