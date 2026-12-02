package main

import (
	"fmt"
	"os"

	"github.com/USA-RedDragon/advent-of-code-2026/utils"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func run() error {
	p := NewProcessor()
	if err := utils.ProcessLines("input.txt", p.Process); err != nil {
		return fmt.Errorf("error processing: %v", err)
	}
	fmt.Println(p.Answer())
	return nil
}
