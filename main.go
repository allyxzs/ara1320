package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	raw := os.Args[1:]
	lang := "en"
	var args []string
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" && i+1 < len(raw) {
			if raw[i+1] == "pt" || raw[i+1] == "es" {
				lang = raw[i+1]
			}
			i++
		} else {
			args = append(args, raw[i])
		}
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	printResult := func(r Result, err error) {
		if err != nil {
			fail(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1320 1.0.0")
	case "demo":
		printResult(Curate(5, Demo, lang))
	case "curate":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara1320 curate <file.json> [--lang en|pt|es]"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		printResult(CurateJSON(data, lang))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fail(err)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := Serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Println("ARA 1320 · Antique Photography Curator")
		fmt.Println("usage: ara1320 demo|curate <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
	}
}
