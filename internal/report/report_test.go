package report

import (
	"strings"
	"testing"

	"clinical-path/internal/variance"
)

func TestFormatText(t *testing.T) {
	rs := []variance.PatientResult{{
		Patient:   "P1",
		Variances: []variance.Variance{{Kind: variance.KindMissing, Step: "Discharge", Detail: "x"}},
	}}
	out, err := Format(rs, "text")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "P1:") || !strings.Contains(out, "missing Discharge") {
		t.Fatalf("bad output: %q", out)
	}
}

func TestFormatJSON(t *testing.T) {
	rs := []variance.PatientResult{{Patient: "P1"}}
	out, err := Format(rs, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "\"Patient\": \"P1\"") {
		t.Fatalf("bad output: %q", out)
	}
}

func TestFormatUnsupported(t *testing.T) {
	if _, err := Format(nil, "yaml"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}
