package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printResult(r Result, lang string) {
	title := "Internal Training Consultant"
	if lang == "pt" {
		title = "Consultor de Treinamento Interno"
	} else if lang == "es" {
		title = "Consultor de Capacitación Interna"
	}
	fmt.Printf("ARA 1276 — %s (reference date 2026-12-17)\n", title)
	fmt.Printf("skills=%.0f people=%.0f critical_gaps=%.0f mean_gap=%.1f\n",
		r.Summary["m1"], r.Summary["m2"], r.Summary["m3"], r.Summary["m4"])
	for _, it := range r.Items {
		fmt.Printf("- [%s] %s — %s (score %.1f)\n", it.Status, it.Name, it.Detail, it.Score)
	}
}

func main() {
	lang := "en"
	var pos []string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			pos = append(pos, args[i])
		}
	}
	cmd := "demo"
	if len(pos) > 0 {
		cmd = pos[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1276 1.0.0")
	case "demo":
		r, _ := analyze(demoInput())
		printResult(r, lang)
	case "diagnose":
		if len(pos) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1276 diagnose <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(pos[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		r, err := analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printResult(r, lang)
	case "grafico":
		r, _ := analyze(demoInput())
		svg := graficoSVG(r.Items)
		if len(pos) > 1 {
			if err := os.WriteFile(pos[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1276 [demo|diagnose <file>|grafico [path]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
