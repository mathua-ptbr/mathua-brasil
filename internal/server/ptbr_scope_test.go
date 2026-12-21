// Unit tests for pt-BR scope filtering across domains, courses, statuses, and destinations.
package server

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/planning"
)

func TestPTBRScopeFilters(t *testing.T) {
	prev := ptbrShowUniversity
	ptbrShowUniversity = false
	defer func() { ptbrShowUniversity = prev }()

	// Domains: keep arithmetic, complex_numbers, linear_algebra, discrete_math, probability_theory; hide calc1/topology.
	domains := filterPTBRDomains([]engine.DomainSummary{
		{ID: "arithmetic"},
		{ID: "complex_numbers"},
		{ID: "linear_algebra"},
		{ID: "discrete_math"},
		{ID: "probability_theory"},
		{ID: "calc1"},
		{ID: "topology"},
	})
	if len(domains) != 5 {
		t.Fatalf("expected 5 active domains, got %d: %+v", len(domains), domains)
	}
	if isPTBRActiveDomain("calc1") || !isPTBRActiveDomain("arithmetic") {
		t.Fatalf("unexpected isPTBRActiveDomain results")
	}

	// Courses: keep 4, 5, cx, linalg, discrete, prob; hide discrete2, calc1, diffeq.
	courses := filterPTBRCourses([]*planning.Course{
		{ID: "4"}, {ID: "5"}, {ID: "cx"}, {ID: "linalg"},
		{ID: "discrete"}, {ID: "prob"}, {ID: "discrete2"}, {ID: "calc1"}, {ID: "diffeq"},
	})
	if len(courses) != 6 {
		t.Fatalf("expected 6 active courses, got %d", len(courses))
	}

	// CourseStatuses (transcript).
	statuses := filterPTBRCourseStatuses([]engine.CourseStatus{
		{Course: &planning.Course{ID: "4"}},
		{Course: &planning.Course{ID: "discrete2"}},
		{Course: &planning.Course{ID: "a2"}},
	})
	if len(statuses) != 2 || statuses[0].ID != "4" || statuses[1].ID != "a2" {
		t.Fatalf("unexpected filtered course statuses: %+v", statuses)
	}

	// Destinations: keep linear-algebra, probability-stats; hide math-for-ml, calculus.
	dests := filterPTBRDestinations([]engine.DestinationStatus{
		{Destination: &planning.Destination{ID: "math-for-ml"}},
		{Destination: &planning.Destination{ID: "calculus"}},
		{Destination: &planning.Destination{ID: "linear-algebra"}},
		{Destination: &planning.Destination{ID: "probability-stats"}},
	})
	if len(dests) != 2 || dests[0].ID != "linear-algebra" || dests[1].ID != "probability-stats" {
		t.Fatalf("unexpected filtered destinations: %+v", dests)
	}

	// Flipping ptbrShowUniversity reveals everything.
	ptbrShowUniversity = true
	if len(filterPTBRDomains([]engine.DomainSummary{{ID: "calc1"}})) != 1 {
		t.Fatalf("expected calc1 visible when ptbrShowUniversity=true")
	}
}