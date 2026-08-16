package variance

import (
	"testing"
	"time"

	"clinical-path/internal/parse"
)

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestEvaluateCompliant(t *testing.T) {
	pw := parse.Pathway{Steps: []parse.Step{
		{Name: "Admission", Order: 1, Earliest: 0, Latest: 2},
		{Name: "Discharge", Order: 2, Earliest: 1, Latest: 5},
	}}
	evs := []parse.Event{
		{Patient: "P1", Step: "Admission", Time: mustTime("2024-01-01T08:00:00Z")},
		{Patient: "P1", Step: "Discharge", Time: mustTime("2024-01-01T11:00:00Z")},
	}
	rs := Evaluate(pw, evs)
	if len(rs) != 1 {
		t.Fatalf("expected 1 result, got %d", len(rs))
	}
	if !rs[0].Compliant() {
		t.Fatalf("expected compliant, got %+v", rs[0].Variances)
	}
}

func TestEvaluateMissing(t *testing.T) {
	pw := parse.Pathway{Steps: []parse.Step{
		{Name: "Admission", Order: 1, Earliest: 0, Latest: 2},
		{Name: "Discharge", Order: 2, Earliest: 1, Latest: 5},
	}}
	evs := []parse.Event{
		{Patient: "P1", Step: "Admission", Time: mustTime("2024-01-01T08:00:00Z")},
	}
	rs := Evaluate(pw, evs)
	if rs[0].Compliant() {
		t.Fatal("expected non-compliant (missing)")
	}
	found := false
	for _, v := range rs[0].Variances {
		if v.Kind == KindMissing && v.Step == "Discharge" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing Discharge, got %+v", rs[0].Variances)
	}
}

func TestEvaluateUnexpected(t *testing.T) {
	pw := parse.Pathway{Steps: []parse.Step{
		{Name: "Admission", Order: 1, Earliest: 0, Latest: 2},
	}}
	evs := []parse.Event{
		{Patient: "P1", Step: "Admission", Time: mustTime("2024-01-01T08:00:00Z")},
		{Patient: "P1", Step: "LabTest", Time: mustTime("2024-01-01T09:00:00Z")},
	}
	rs := Evaluate(pw, evs)
	found := false
	for _, v := range rs[0].Variances {
		if v.Kind == KindUnexpected && v.Step == "LabTest" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unexpected LabTest, got %+v", rs[0].Variances)
	}
}

func TestEvaluateTimeDeviation(t *testing.T) {
	pw := parse.Pathway{Steps: []parse.Step{
		{Name: "Admission", Order: 1, Earliest: 0, Latest: 2},
		{Name: "Treatment", Order: 2, Earliest: 1, Latest: 3},
	}}
	evs := []parse.Event{
		{Patient: "P1", Step: "Admission", Time: mustTime("2024-01-01T08:00:00Z")},
		{Patient: "P1", Step: "Treatment", Time: mustTime("2024-01-01T14:00:00Z")},
	}
	rs := Evaluate(pw, evs)
	found := false
	for _, v := range rs[0].Variances {
		if v.Kind == KindTimeDeviation && v.Step == "Treatment" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected time_deviation Treatment, got %+v", rs[0].Variances)
	}
}

func TestEvaluateOutOfOrder(t *testing.T) {
	pw := parse.Pathway{Steps: []parse.Step{
		{Name: "A", Order: 1, Earliest: 0, Latest: 2},
		{Name: "B", Order: 2, Earliest: 0, Latest: 2},
		{Name: "C", Order: 3, Earliest: 0, Latest: 2},
	}}
	evs := []parse.Event{
		{Patient: "P1", Step: "A", Time: mustTime("2024-01-01T08:00:00Z")},
		{Patient: "P1", Step: "C", Time: mustTime("2024-01-01T08:01:00Z")},
		{Patient: "P1", Step: "B", Time: mustTime("2024-01-01T08:02:00Z")},
	}
	rs := Evaluate(pw, evs)
	found := false
	for _, v := range rs[0].Variances {
		if v.Kind == KindOutOfOrder && v.Step == "B" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected out_of_order B, got %+v", rs[0].Variances)
	}
}
