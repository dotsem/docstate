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
		switch {
		case s.problem != "":
			problems = append(problems, Problem{s.File(), s.problem})
		case s.Status == "":
			problems = append(problems, Problem{s.File(), "missing Status"})
		}
		if f := first[s.Number]; f.File() != s.File() {
			problems = append(problems, Problem{s.File(), fmt.Sprintf("duplicate number %s, also %s", s.Number, f.File())})
		}
		problems = append(problems, dangling(s, first)...)
	}
	for _, name := range invalid {
		problems = append(problems, Problem{name, "name is not NNN[NN]-slug.md"})
	}
	return problems
}

// dangling reports every number s refers to that no spec has.
func dangling(s Spec, known map[string]Spec) []Problem {
	refs := []struct {
		field string
		nums  []string
	}{{"Depends", s.Depends}, {"Supersedes", s.Supersedes}, {"SupersededBy", s.SupersededBy}}

	var problems []Problem
	for _, r := range refs {
		for _, n := range r.nums {
			if _, ok := known[n]; !ok {
				problems = append(problems, Problem{s.File(), fmt.Sprintf("%s %s does not exist", r.field, n)})
			}
		}
	}
	return problems
}
