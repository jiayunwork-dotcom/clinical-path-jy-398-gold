// Package variance detects clinical pathway variances per patient.
package variance

import (
	"fmt"
	"sort"

	"clinical-path/internal/parse"
)

// VarianceKind enumerates the types of detected deviations.
const (
	KindMissing        = "missing"
	KindUnexpected     = "unexpected"
	KindOutOfOrder     = "out_of_order"
	KindTimeDeviation  = "time_deviation"
)

// Variance is a single detected deviation.
type Variance struct {
	Kind   string
	Step   string
	Detail string
}

// PatientResult aggregates variances for one patient.
type PatientResult struct {
	Patient   string
	Variances []Variance
}

// Compliant reports whether the patient had no variances.
func (r PatientResult) Compliant() bool { return len(r.Variances) == 0 }

// Evaluate detects variances for every patient in the event log.
func Evaluate(pw parse.Pathway, events []parse.Event) []PatientResult {
	orderOf := map[string]int{}
	stepOf := map[string]parse.Step{}
	for _, s := range pw.Steps {
		orderOf[s.Name] = s.Order
		stepOf[s.Name] = s
	}

	byPatient := map[string][]parse.Event{}
	var order []string
	for _, e := range events {
		if _, ok := byPatient[e.Patient]; !ok {
			order = append(order, e.Patient)
		}
		byPatient[e.Patient] = append(byPatient[e.Patient], e)
	}

	results := make([]PatientResult, 0, len(order))
	for _, p := range order {
		results = append(results, evaluatePatient(p, pw, byPatient[p], orderOf, stepOf))
	}
	return results
}

func evaluatePatient(patient string, pw parse.Pathway, evs []parse.Event, orderOf map[string]int, stepOf map[string]parse.Step) PatientResult {
	res := PatientResult{Patient: patient}
	if len(evs) == 0 {
		for _, s := range pw.Steps {
			res.Variances = append(res.Variances, Variance{Kind: KindMissing, Step: s.Name, Detail: "no events recorded"})
		}
		return res
	}

	t0 := evs[0].Time
	for _, e := range evs[1:] {
		if e.Time.Before(t0) {
			t0 = e.Time
		}
	}

	performed := map[string]parse.Event{}
	for _, e := range evs {
		performed[e.Step] = e
	}

	for _, s := range pw.Steps {
		e, ok := performed[s.Name]
		if !ok {
			res.Variances = append(res.Variances, Variance{Kind: KindMissing, Step: s.Name, Detail: "step not performed"})
			continue
		}
		hours := e.Time.Sub(t0).Hours()
		if hours < s.Earliest || hours > s.Latest {
			res.Variances = append(res.Variances, Variance{
				Kind:   KindTimeDeviation,
				Step:   s.Name,
				Detail: fmt.Sprintf("%.1fh outside window [%.1f,%.1f]h", hours, s.Earliest, s.Latest),
			})
		}
	}

	sorted := append([]parse.Event(nil), evs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Time.Before(sorted[j].Time) })
	lastOrder := 0
	for _, e := range sorted {
		o, ok := orderOf[e.Step]
		if !ok {
			continue
		}
		if o <= lastOrder {
			res.Variances = append(res.Variances, Variance{Kind: KindOutOfOrder, Step: e.Step, Detail: "performed out of expected sequence"})
		}
		if o > lastOrder {
			lastOrder = o
		}
	}
	return res
}
