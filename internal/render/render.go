// Package render writes specs and lint problems for humans and tools.
package render

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dotsem/specstate/internal/spec"
)

// Table writes one "status  number  title" line per spec.
func Table(w io.Writer, specs []spec.Spec) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, s := range specs {
		status := s.Status
		if status == "" {
			status = "?"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", status, s.Number, s.Title); err != nil {
			return fmt.Errorf("write table: %w", err)
		}
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("write table: %w", err)
	}
	return nil
}

// JSON writes specs as an indented JSON array, "[]" when empty.
func JSON(w io.Writer, specs []spec.Spec) error {
	if specs == nil {
		specs = []spec.Spec{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(specs); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

// Problems writes one "file: message" line per lint problem.
func Problems(w io.Writer, problems []spec.Problem) error {
	for _, p := range problems {
		if _, err := fmt.Fprintf(w, "%s: %s\n", p.File, p.Message); err != nil {
			return fmt.Errorf("write problems: %w", err)
		}
	}
	return nil
}
