package tester

import (
	"fmt"
	"slices"
	"time"

	"nand/types"
)

func Test[T comparable](c types.BaseComponent, tt [][]T) {
	// TODO: Should clone this BaseComponent
	inp, outp := c.Inputs(), c.Outputs()
	setters := make([]*types.Output, len(inp))
	for idx := range inp {
		setters[idx] = types.NewOutput(fmt.Sprintf("setter[%d]", idx))
		if err := setters[idx].Connect(inp[idx]); err != nil {
			panic(err)
		}
	}
	for tcIdx, tc := range tt {
		var ctx types.ChangeContext
		if len(tc) != len(inp)+len(outp) {
			panic("inputs must have the same length")
		}

		start := time.Now()
		for idx := range len(inp) {
			ctx.SetOutput(setters[idx], types.MakeBitVal(tc[idx]))
		}

		for !ctx.Done() {
			ctx.Next().Update(&ctx)
		}
		took := time.Since(start)

		outbits := make([]types.BitVal, len(outp))
		for idx := range outbits {
			outbits[idx] = outp[idx].Value()
		}
		expected := types.MakeBitVals(tc[len(tc)-len(outp):])
		if !slices.Equal(outbits, expected) {
			panic(fmt.Sprintf("🔴 outputs must have expected value at %s[%d]: expected=%v got=%v", c.Name(), tcIdx, expected, outbits))
		}
		fmt.Printf("🟢 %s[%d]: %v // took:%v\n", c.Name(), tcIdx, tc, took)
	}
}
