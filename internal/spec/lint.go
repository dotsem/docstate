package spec

import "fmt"

// Problem is one structural issue found by Lint.
type Problem struct {
	File    string
	Message string
}

// File is the file name Parse expects for s.
func (s Spec) File() string { return s.Number + "-" + s.Slug + ".md" }

// Lint checks specs (and the names of misnamed .md files) for structural
// problems. It never judges status values: their vocabulary is per repo.
// Problems come in spec order, then the misnamed files in the order given.
func Lint(specs []Spec, invalid []string) []Problem {
	var problems []Problem
	first := make(map[string]Spec, len(specs))
	for _, s := range specs {
		if _, ok := first[s.Number]; !ok {
			first[s.Number] = s
		}
	}

	for _, s := range specs {
		if s.Status == "" {
			problems = append(problems, Problem{s.File(), "missing Status"})
		}
		if f := first[s.Number]; f != s {
			problems = append(problems, Problem{s.File(), fmt.Sprintf("duplicate number %s, also %s", s.Number, f.File())})
		}
		if _, ok := first[s.Supersedes]; s.Supersedes != "" && !ok {
			problems = append(problems, Problem{s.File(), fmt.Sprintf("Supersedes %s does not exist", s.Supersedes)})
		}
	}
	for _, name := range invalid {
		problems = append(problems, Problem{name, "name is not NNN[NN]-slug.md"})
	}
	return problems
}
