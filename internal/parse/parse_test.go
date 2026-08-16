package parse

import (
	"os"
	"path/filepath"
	"testing"
)

const pathwayCSV = `step,order,earliest,latest
Admission,1,0,2
Discharge,2,1,5
`

const pathwayDupCSV = `step,order,earliest,latest
A,1,0,2
B,1,0,2
`

const eventsCSV = `patient,step,timestamp
P1,Admission,2024-01-01T08:00:00Z
`

func TestReadPathwayValid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "pw.csv")
	if err := os.WriteFile(p, []byte(pathwayCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	pw, err := ReadPathway(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pw.Steps) != 2 || pw.Steps[0].Order != 1 {
		t.Fatalf("unexpected pathway: %+v", pw)
	}
}

func TestReadPathwayMissingFile(t *testing.T) {
	if _, err := ReadPathway(filepath.Join(t.TempDir(), "nope.csv")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestReadPathwayDuplicateOrder(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "pw.csv")
	if err := os.WriteFile(p, []byte(pathwayDupCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadPathway(p); err == nil {
		t.Fatal("expected duplicate-order error")
	}
}

func TestReadEventsValid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ev.csv")
	if err := os.WriteFile(p, []byte(eventsCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	evs, err := ReadEvents(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evs) != 1 || evs[0].Patient != "P1" {
		t.Fatalf("unexpected events: %+v", evs)
	}
}

func TestReadEventsBadTimestamp(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ev.csv")
	if err := os.WriteFile(p, []byte("patient,step,timestamp\nP1,Adm,not-a-date\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadEvents(p); err == nil {
		t.Fatal("expected timestamp error")
	}
}
