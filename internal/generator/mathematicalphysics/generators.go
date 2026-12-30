// Package mathematicalphysics generates concept-specific problems for all 50
// Mathematical Physics concepts (150 knowledge-point families). Every family
// computes a concrete mathematical-physics quantity with stated conventions,
// explicit assumptions, units or dimensionless scalings and limiting cases.

package mathematicalphysics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type mpGen struct {
	id    string
	label string
	gen   func(kp int) generator.Problem
}

func (g *mpGen) Generate(ctx generator.GeneratorContext) generator.Problem {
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

type physMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

// Register binds all 50 Mathematical Physics generators to reg.
func Register(reg *generator.Registry) {
	all := make([]mpGen, 0, 50)
	all = append(all, symplecticConcepts()...)
	all = append(all, quantumSpectralConcepts()...)
	all = append(all, symmetriesConcepts()...)
	all = append(all, statisticalMechanicsConcepts()...)
	all = append(all, lorentzianGaugeConcepts()...)
	for i := range all {
		g := &all[i]
		reg.Register(g.id, g)
	}
}

func mkProblem(kind string, kp int, question, answer, explanation string, meta physMeta, params map[string]string) generator.Problem {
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
	for k, v := range params {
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

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		return 0
	}
	return r
}

func round4(x float64) float64 {
	r := math.Round(x*10000) / 10000
	if math.Abs(r) < 1e-9 {
		return 0
	}
	return r
}

func fmtFloat2(x float64) string {
	return fmt.Sprintf("%.2f", round2(x))
}

func fmtFloat4(x float64) string {
	return fmt.Sprintf("%.4f", round4(x))
}

func fmtHalf(m int) string {
	return fmt.Sprintf("%.1f", float64(m)/2.0)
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

func gcdInt(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

func ipowInt(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func modPos(a, m int) int {
	if m <= 0 {
		return 0
	}
	r := a % m
	if r < 0 {
		r += m
	}
	return r
}

func pfacts(kv ...any) map[string]string {
	m := make(map[string]string, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		k, _ := kv[i].(string)
		switch v := kv[i+1].(type) {
		case int:
			m[k] = strconv.Itoa(v)
		case string:
			m[k] = v
		default:
			m[k] = fmt.Sprint(v)
		}
	}
	return m
}
