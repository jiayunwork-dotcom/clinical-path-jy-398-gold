// Package parse reads clinical pathway and patient event files.
package parse

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Step is one expected step in a clinical pathway.
type Step struct {
	Name     string
	Order    int
	Earliest float64
	Latest   float64
}

// Pathway is the ordered set of expected steps.
type Pathway struct {
	Steps []Step
}

// Event is a single performed step for a patient.
type Event struct {
	Patient string
	Step    string
	Time    time.Time
}

// ReadPathway reads a CSV with header: step,order,earliest,latest.
func ReadPathway(path string) (Pathway, error) {
	f, err := os.Open(path)
	if err != nil {
		return Pathway{}, fmt.Errorf("open pathway: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return Pathway{}, fmt.Errorf("read pathway csv: %w", err)
	}
	if len(records) < 2 {
		return Pathway{}, fmt.Errorf("pathway file has no data rows")
	}
	header := records[0]
	si, oi, ei, li := -1, -1, -1, -1
	for i, h := range header {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "step":
			si = i
		case "order":
			oi = i
		case "earliest":
			ei = i
		case "latest":
			li = i
		}
	}
	if si < 0 || oi < 0 || ei < 0 || li < 0 {
		return Pathway{}, fmt.Errorf("pathway header must contain step,order,earliest,latest")
	}

	pw := Pathway{}
	seenOrder := map[int]bool{}
	for n, row := range records[1:] {
		if len(row) <= li {
			return Pathway{}, fmt.Errorf("row %d: missing pathway column", n+2)
		}
		order, err := strconv.Atoi(strings.TrimSpace(row[oi]))
		if err != nil || order <= 0 {
			return Pathway{}, fmt.Errorf("row %d: invalid order %q", n+2, row[oi])
		}
		if seenOrder[order] {
			return Pathway{}, fmt.Errorf("row %d: duplicate order %d", n+2, order)
		}
		seenOrder[order] = true
		earliest, err := strconv.ParseFloat(strings.TrimSpace(row[ei]), 64)
		if err != nil {
			return Pathway{}, fmt.Errorf("row %d: invalid earliest %q: %w", n+2, row[ei], err)
		}
		latest, err := strconv.ParseFloat(strings.TrimSpace(row[li]), 64)
		if err != nil {
			return Pathway{}, fmt.Errorf("row %d: invalid latest %q: %w", n+2, row[li], err)
		}
		pw.Steps = append(pw.Steps, Step{
			Name:     strings.TrimSpace(row[si]),
			Order:    order,
			Earliest: earliest,
			Latest:   latest,
		})
	}
	return pw, nil
}

// ReadEvents reads a CSV with header: patient,step,timestamp (RFC3339).
func ReadEvents(path string) ([]Event, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open events: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read events csv: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("events file has no data rows")
	}
	header := records[0]
	pi, si, ti := -1, -1, -1
	for i, h := range header {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "patient":
			pi = i
		case "step":
			si = i
		case "timestamp":
			ti = i
		}
	}
	if pi < 0 || si < 0 || ti < 0 {
		return nil, fmt.Errorf("events header must contain patient,step,timestamp")
	}

	var out []Event
	for n, row := range records[1:] {
		if len(row) <= ti {
			return nil, fmt.Errorf("row %d: missing event column", n+2)
		}
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(row[ti]))
		if err != nil {
			return nil, fmt.Errorf("row %d: invalid timestamp %q: %w", n+2, row[ti], err)
		}
		out = append(out, Event{
			Patient: strings.TrimSpace(row[pi]),
			Step:    strings.TrimSpace(row[si]),
			Time:    t,
		})
	}
	return out, nil
}
