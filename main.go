package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1152 1.0.0")
	case "demo":
		json.NewEncoder(os.Stdout).Encode(Demo())
	case "diary":
		path := "exemplo/diario.json"
		if len(args) > 1 {
			path = args[1]
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		d, err := ParseDiary(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		json.NewEncoder(os.Stdout).Encode(Analyze(d))
	case "grafico":
		if len(args) > 1 {
			_ = os.WriteFile(args[1], []byte(Grafico()), 0o644)
		} else {
			fmt.Print(Grafico())
		}
	case "serve":
		serve()
	default:
		fmt.Println("Usage: ara1152 [demo|diary <file>|grafico [file]|serve|--version]")
	}
}
