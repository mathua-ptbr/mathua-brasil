// Single-switch scope filter hiding university-only domains, courses, and destinations from pt-BR menus.
package server

import (
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/planning"
)

// ptbrShowUniversity controls whether university-only courses/domains are exposed.
// Flip to true to reveal the full upstream catalog without changing any data files.
var ptbrShowUniversity = false

// Active domains for Fundamental I/II + Ensino Médio + ENEM (12 of 24).
var ptbrActiveDomains = map[string]bool{
	"arithmetic":         true,
	"fractions":          true,
	"prealgebra":         true,
	"algebra":            true,
	"geometry":           true,
	"trigonometry":       true,
	"precalculus":        true,
	"complex_numbers":    true,
	"linear_algebra":     true,
	"discrete_math":      true,
	"statistics":         true,
	"probability_theory": true,
}

// Active courses for Fundamental I/II + Ensino Médio + ENEM (15 of 29).
// Keeps 4 and 5 active so students can rebuild from basic addition and fractions.
var ptbrActiveCourses = map[string]bool{
	"4":        true,
	"5":        true,
	"6":        true,
	"7":        true,
	"8":        true,
	"pa":       true,
	"a1":       true,
	"geo":      true,
	"a2":       true,
	"pc":       true,
	"linalg":   true,
	"discrete": true,
	"probstat": true,
	"cx":       true,
	"prob":     true,
}

// Active destination bundles (2 of 4; hides math-for-ml and calculus).
var ptbrActiveDestinations = map[string]bool{
	"linear-algebra":    true,
	"probability-stats": true,
}

func appendPTBRExcludedConcepts(dag *concepts.DAG, exclude []string) []string {
	if ptbrShowUniversity || dag == nil {
		return exclude
	}
	for _, c := range dag.Order() {
		if !ptbrActiveDomains[c.Domain] {
			exclude = append(exclude, c.ID)
		}
	}
	return exclude
}

func isPTBRActiveDomain(id string) bool {
	if ptbrShowUniversity {
		return true
	}
	return ptbrActiveDomains[id]
}

func filterPTBRDomains(in []engine.DomainSummary) []engine.DomainSummary {
	if ptbrShowUniversity {
		return in
	}
	out := make([]engine.DomainSummary, 0, len(in))
	for _, d := range in {
		if ptbrActiveDomains[d.ID] {
			out = append(out, d)
		}
	}
	return out
}

func filterPTBRCourses(in []*planning.Course) []*planning.Course {
	if ptbrShowUniversity {
		return in
	}
	out := make([]*planning.Course, 0, len(in))
	for _, c := range in {
		if c != nil && ptbrActiveCourses[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

func filterPTBRCourseStatuses(in []engine.CourseStatus) []engine.CourseStatus {
	if ptbrShowUniversity {
		return in
	}
	out := make([]engine.CourseStatus, 0, len(in))
	for _, c := range in {
		if c.Course != nil && ptbrActiveCourses[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

func filterPTBRDestinations(in []engine.DestinationStatus) []engine.DestinationStatus {
	if ptbrShowUniversity {
		return in
	}
	out := make([]engine.DestinationStatus, 0, len(in))
	for _, d := range in {
		if d.Destination != nil && ptbrActiveDestinations[d.ID] {
			out = append(out, d)
		}
	}
	return out
}