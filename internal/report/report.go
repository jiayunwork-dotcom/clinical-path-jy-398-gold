// Package report renders clinical-path variance results.
package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"clinical-path/internal/variance"
)

// Format renders the results in the requested format (text or json).
func Format(results []variance.PatientResult, format string) (string, error) {
	switch format {
	case "json", "":
		b, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return "", fmt.Errorf("marshal report: %w", err)
		}
		return string(b) + "\n", nil
	case "text":
		return textFormat(results), nil
	default:
		return "", fmt.Errorf("unsupported format %q (want text or json)", format)
	}
}

func textFormat(results []variance.PatientResult) string {
	var b strings.Builder
	for _, r := range results {
		if r.Compliant() {
			fmt.Fprintf(&b, "%s: compliant\n", r.Patient)
			continue
		}
		fmt.Fprintf(&b, "%s:\n", r.Patient)
		for _, v := range r.Variances {
			fmt.Fprintf(&b, "  - %s %s: %s\n", v.Kind, v.Step, v.Detail)
		}
	}
	return b.String()
}
