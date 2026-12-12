package loader

import (
	"fmt"
	"testing"
)

var Sample string = `
name: builtin-sample
components:
  - name: inv
    internals:
      inverter: nand
    inputs:
     - name: in
       to:
         - inverter.in0
         - inverter.in1
    outputs:
    - name: out
      from: inverter.out
    test:
    - [0, 1]
    - [1, 0]
  - name: xor
    internals:
      nand_1: nand
      nand_2: nand
      nand_3: nand
      nand_4: nand
    connections:
      - from: nand_2.out
        to: nand_1.in1
      - from: nand_2.out
        to: nand_3.in0
      - from: nand_1.out
        to: nand_4.in0
      - from: nand_3.out
        to: nand_4.in1
    inputs:
      - name: a
        to:
        - nand_1.in0
        - nand_2.in0
      - name: b
        to:
        - nand_2.in1
        - nand_3.in1
    outputs:
      - name: out
        from: nand_4.out
    test:
      - [0, 0, 0]
      - [0, 1, 1]
      - [1, 0, 1]
      - [1, 1, 0]
  - name: sr_latch
    internals:
      nand_left: nand
      nand_right: nand
    connections:
      - from: nand_left.out
        to: nand_right.in0
      - from: nand_right.out
        to: nand_left.in1
    inputs:
      - name: s
        to: nand_left.in0
      - name: c
        to: nand_right.in1
    outputs:
      - name: out
        from: nand_left.out
    test:
      - [0, 1, 1]
      - [1, 1, 1]
      - [1, 1, 1]
      - [0, 1, 1]
      - [1, 0, 0]
      - [1, 1, 0]
`

func TestLoader(t *testing.T) {
	proj, err := Load([]byte(Sample))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	fmt.Printf("Loaded project: %v\n", proj)
}
