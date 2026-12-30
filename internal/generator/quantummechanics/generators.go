// Package quantummechanics generates concept-specific physics problems for all
// 50 concepts (150 knowledge-point families) in the Waves, Optics and Quantum
// Mechanics domain. Every family computes a real physical quantity with
// explicit units, dimensions, sign conventions, coordinates, validity regimes
// and limiting cases.

package quantummechanics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

const (
	constH              = 6.62607015e-34    // J s
	constHBAR           = 1.054571817e-34   // J s
	constC              = 3.0e8             // m/s
	constEV             = 1.602176634e-19   // J
	constQE             = 1.602176634e-19   // C
	constMe             = 9.1093837015e-31  // kg
	constAmp            = 1.6605390666e-27  // kg
	constMuB            = 9.2740100783e-24  // J/T
	constA0             = 5.29177210903e-11 // m
	constElectronRestEV = 511000.0          // eV
	constRydbergEV      = 13.605693122994   // eV
)

type qmGen struct {
	id    string
	label string
	gen   func(kp int) generator.Problem
}

func (g *qmGen) Generate(ctx generator.GeneratorContext) generator.Problem {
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

// Register binds all 50 quantum mechanics generators to reg.
func Register(reg *generator.Registry) {
	all := make([]qmGen, 0, 50)
	all = append(all, wavesConcepts()...)
	all = append(all, foundationsConcepts()...)
	all = append(all, oneDConcepts()...)
	all = append(all, formalismConcepts()...)
	all = append(all, spinConcepts()...)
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
		r = 0
	}
	return fmt.Sprintf("%.2f", r)
}

func fmtDec(n int, decimals int) string {
	switch decimals {
	case 1:
		return fmt.Sprintf("%.1f", float64(n)/10.0)
	case 2:
		return fmt.Sprintf("%.2f", float64(n)/100.0)
	default:
		return strconv.Itoa(n)
	}
}

func deg2rad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func rad2deg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

func chooseInt(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func fallingInt(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func intPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}
