package main

import (
	"flag"
	"fmt"
	"os"

	"clinical-path/internal/parse"
	"clinical-path/internal/report"
	"clinical-path/internal/variance"
)

func main() {
	pathwayPath := flag.String("pathway", "", "path to pathway CSV")
	eventsPath := flag.String("events", "", "path to events CSV")
	format := flag.String("format", "text", "output format: text or json")
	flag.Parse()

	if *pathwayPath == "" || *eventsPath == "" {
		fmt.Fprintln(os.Stderr, "usage: clinical-path -pathway <csv> -events <csv> [-format text|json]")
		os.Exit(2)
	}

	pw, err := parse.ReadPathway(*pathwayPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	events, err := parse.ReadEvents(*eventsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	results := variance.Evaluate(pw, events)
	out, err := report.Format(results, *format)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(out)

	if hasVariances(results) {
		os.Exit(1)
	}
}

func hasVariances(results []variance.PatientResult) bool {
	for _, r := range results {
		if !r.Compliant() {
			return true
		}
	}
	return false
}
