package main

import (
	"fmt"
	"os"

	"nand/loader"
)

func main() {
	for _, path := range os.Args[1:] {
		fmt.Println("Loading project from:", path)
		proj, err := loader.LoadFile(path)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("Loaded project: %v\n", proj)
	}
}
