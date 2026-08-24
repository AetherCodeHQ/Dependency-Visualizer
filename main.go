package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: dep-viz <go.mod>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	inRequire := false
	deps := []string{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "require (" {
			inRequire = true
			continue
		}
		if inRequire && line == ")" {
			inRequire = false
			continue
		}
		if inRequire || strings.HasPrefix(line, "require ") {
			parts := strings.Fields(line)
			if len(parts) >= 1 {
				name := parts[0]
				if name == "require" && len(parts) >= 2 {
					name = parts[1]
				}
				deps = append(deps, name)
			}
		}
	}
	fmt.Println("Dependency Graph")
	fmt.Println("================")
	fmt.Printf("Root: myproject\n")
	for i, d := range deps {
		prefix := "├── "
		if i == len(deps)-1 {
			prefix = "└── "
		}
		fmt.Printf("  %s%s\n", prefix, d)
	}
	fmt.Printf("\nTotal dependencies: %d\n", len(deps))
}