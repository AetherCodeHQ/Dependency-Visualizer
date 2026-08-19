package main

import (
	"fmt"
	"os"
)

// dependency_visualizer - Visualize dependency trees
func dependency_visualizer(path string) {
	fmt.Println("========================================")
	fmt.Println("  Dependency-Visualizer")
	fmt.Println("  Visualize dependency trees")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	dependency_visualizer(path)
}
