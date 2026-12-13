package loader

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// testList is a list of test cases. Each item in a test case is either a
// single bit (0 or 1) or a compact bit vector written as width/value, for
// example 8/200 or 8/0xff. Bit vectors are expanded most-significant bit
// first, matching the order in which inputs and outputs are declared.
type testList [][]uint8

func (tl *testList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		return fmt.Errorf("test at line %d: expected a list of test cases", node.Line)
	}
	cases := make(testList, len(node.Content))
	for i, caseNode := range node.Content {
		bits, err := parseTestCase(caseNode)
		if err != nil {
			return err
		}
		cases[i] = bits
	}
	*tl = cases
	return nil
}

func parseTestCase(node *yaml.Node) ([]uint8, error) {
	if node.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("test case at line %d: expected a list of bits", node.Line)
	}
	var bits []uint8
	for _, item := range node.Content {
		expanded, err := parseTestItem(item)
		if err != nil {
			return nil, fmt.Errorf("test case at line %d: %w", node.Line, err)
		}
		bits = append(bits, expanded...)
	}
	return bits, nil
}

func parseTestItem(node *yaml.Node) ([]uint8, error) {
	if node.Kind != yaml.ScalarNode {
		return nil, fmt.Errorf("at line %d: expected a bit or n/value", node.Line)
	}

	token := strings.TrimSpace(node.Value)
	widthStr, valueStr, isVector := strings.Cut(token, "/")
	if !isVector {
		switch token {
		case "0":
			return []uint8{0}, nil
		case "1":
			return []uint8{1}, nil
		default:
			return nil, fmt.Errorf("at line %d: invalid bit %q, expected 0 or 1", node.Line, token)
		}
	}
	if strings.Contains(valueStr, "/") {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q, expected width/value", node.Line, token)
	}

	width, err := strconv.Atoi(strings.TrimSpace(widthStr))
	if err != nil {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q: width must be a number", node.Line, token)
	}
	if width <= 0 {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q: width must be positive", node.Line, token)
	}
	if width > 64 {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q: width cannot exceed 64", node.Line, token)
	}

	value, err := parseVectorValue(strings.TrimSpace(valueStr))
	if err != nil {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q: %w", node.Line, token, err)
	}
	if width < 64 && value >= uint64(1)<<width {
		return nil, fmt.Errorf("at line %d: invalid bit vector %q: value does not fit in %d bits", node.Line, token, width)
	}

	bits := make([]uint8, width)
	for i := range bits {
		bits[i] = uint8((value >> (width - 1 - i)) & 1)
	}
	return bits, nil
}

func parseVectorValue(s string) (uint64, error) {
	base := 10
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		base = 16
		s = s[2:]
	}
	if s == "" {
		return 0, fmt.Errorf("missing value")
	}
	value, err := strconv.ParseUint(s, base, 64)
	if err != nil {
		return 0, fmt.Errorf("value must be a decimal number or a 0x-prefixed hex number")
	}
	return value, nil
}
