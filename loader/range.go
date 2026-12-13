package loader

import (
	"fmt"
	"regexp"
	"strconv"
)

// rangeRE matches a name with a numeric range suffix, for example:
//
//	data0-7   -> ["data0", "data1", ..., "data7"]
//	bit3-0    -> ["bit3", "bit2", "bit1", "bit0"]
//	00-03     -> ["00", "01", "02", "03"]
//	s0-7      -> ["s0", "s1", ..., "s7"]
//
// Anything that does not match is treated as a plain, literal name.
var rangeRE = regexp.MustCompile(`^(.*?)(\d+)-(\d+)$`)

// expandRange expands a single name that may contain a numeric range. Names
// without a range are returned as a one-element slice. The width of the start
// number is preserved, so "01-03" expands to "01", "02", "03" while "1-3"
// expands to "1", "2", "3".
func expandRange(name string) ([]string, error) {
	m := rangeRE.FindStringSubmatch(name)
	if m == nil {
		return []string{name}, nil
	}

	prefix, startStr, endStr := m[1], m[2], m[3]
	start, err := strconv.Atoi(startStr)
	if err != nil {
		return nil, fmt.Errorf("invalid range start in %q: %w", name, err)
	}
	end, err := strconv.Atoi(endStr)
	if err != nil {
		return nil, fmt.Errorf("invalid range end in %q: %w", name, err)
	}

	step := 1
	count := end - start + 1
	if start > end {
		step = -1
		count = start - end + 1
	}

	width := len(startStr)
	expanded := make([]string, count)
	for i := range expanded {
		n := start + i*step
		expanded[i] = prefix + fmt.Sprintf("%0*d", width, n)
	}
	return expanded, nil
}

// expand expands both the component name and the pin name of a reference so
// that ranged references like "bit0-7.out" or "blabla.s0-7" work. If both
// parts contain a range they are paired element by element and must expand to
// the same number of items. A literal part is reused for every expansion of
// the other part.
func (p pinRef) expand() ([]pinRef, error) {
	components, err := expandRange(p[0])
	if err != nil {
		return nil, fmt.Errorf("component name %q: %w", p[0], err)
	}
	pins, err := expandRange(p[1])
	if err != nil {
		return nil, fmt.Errorf("pin name %q: %w", p[1], err)
	}

	switch {
	case len(components) == 1 && len(pins) == 1:
		return []pinRef{p}, nil
	case len(components) == 1:
		refs := make([]pinRef, len(pins))
		for i, pin := range pins {
			refs[i] = pinRef{components[0], pin}
		}
		return refs, nil
	case len(pins) == 1:
		refs := make([]pinRef, len(components))
		for i, component := range components {
			refs[i] = pinRef{component, pins[0]}
		}
		return refs, nil
	case len(components) == len(pins):
		refs := make([]pinRef, len(components))
		for i := range refs {
			refs[i] = pinRef{components[i], pins[i]}
		}
		return refs, nil
	default:
		return nil, fmt.Errorf("component range expands to %d names but pin range expands to %d", len(components), len(pins))
	}
}
