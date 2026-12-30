// Package electromagnetism generates concept-specific physics problems for all
// 50 concepts (150 knowledge-point families) in the Electromagnetism domain.
// Every family computes a real electromagnetic quantity with explicit SI units,
// dimensions, sign conventions, coordinate frames, validity regimes and limits.

package electromagnetism

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

const (
	constKe   = 9.0e9              // N m^2 / C^2
	constEps0 = 8.854e-12          // F / m
	constMu0  = 4 * math.Pi * 1e-7 // T m / A
	constC    = 3.0e8              // m / s
	constZ0   = 377.0              // ohm (rounded free-space wave impedance)
)

type emGen struct {
	id    string
	label string
	gen   func(kp int) generator.Problem
}

func (g *emGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.gen(kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

// Register binds all 50 Electromagnetism generators to reg.
func Register(reg *generator.Registry) {
	all := make([]emGen, 0, 50)
	all = append(all, electrostaticsConcepts()...)
	all = append(all, dielectricsCircuitsConcepts()...)
	all = append(all, magnetostaticsConcepts()...)
	all = append(all, electrodynamicsConcepts()...)
	all = append(all, wavesRelativityConcepts()...)
	for i := range all {
		g := &all[i]
		reg.Register(g.id, g)
	}
}

type physicsMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

func makeProblem(kind string, kp int, question, answer, explanation string, meta physicsMeta, inputs map[string]string) generator.Problem {
	facts := map[string]string{
		"kind":            kind,
		"answer":          answer,
		"unit":            meta.unit,
		"dimension":       meta.dimension,
		"sign_convention": meta.signConvention,
		"coordinates":     meta.coordinates,
		"model_validity":  meta.modelValidity,
		"limiting_case":   meta.limitingCase,
	}
	for k, v := range inputs {
		facts[k] = v
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func randRange(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func randNonZero(lo, hi int) int {
	for {
		v := randRange(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func fmt2(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		r = 0 // eliminate -0.00
	}
	return fmt.Sprintf("%.2f", r)
}

func fmt1(v float64) string {
	r := math.Round(v*10) / 10
	if r == 0 {
		r = 0
	}
	return fmt.Sprintf("%.1f", r)
}

func deg2rad(deg float64) float64 {
	return deg * math.Pi / 180.0
}
