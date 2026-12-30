// Package operationsresearch generates concept-specific operations research
// and stochastic modeling problems for all 50 concepts (150 knowledge-point
// families) in the Operations Research domain. Every family computes a
// numeric quantity from explicit model parameters recorded in Facts.
package operationsresearch

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type orGen struct {
	id    string
	label string
	gen   func(kp int) generator.Problem
}

func (g *orGen) Generate(ctx generator.GeneratorContext) generator.Problem {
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

// Register binds all 50 Operations Research generators to reg.
func Register(reg *generator.Registry) {
	all := make([]orGen, 0, 50)
	all = append(all, networkFlowConcepts()...)
	all = append(all, inventorySupplyConcepts()...)
	all = append(all, queueingConcepts()...)
	all = append(all, mdpDPConcepts()...)
	all = append(all, reliabilitySimConcepts()...)
	for i := range all {
		g := &all[i]
		reg.Register(g.id, g)
	}
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickStr(vals []string) string {
	return vals[rand.Intn(len(vals))]
}

func roundTo(x float64, places int) float64 {
	scale := math.Pow10(places)
	r := math.Round(x*scale) / scale
	if r == 0 {
		return 0
	}
	return r
}

func fmt2(x float64) string {
	return fmt.Sprintf("%.2f", roundTo(x, 2))
}

func fmt3(x float64) string {
	return fmt.Sprintf("%.3f", roundTo(x, 3))
}

func fmt4(x float64) string {
	return fmt.Sprintf("%.4f", roundTo(x, 4))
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

func factInt(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func powInt(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func mkProblem(kind string, kp int, question, answer, explanation string, params map[string]int, unit string) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"kp":     strconv.Itoa(kp),
		"answer": answer,
		"unit":   unit,
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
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

func mkInt(kind string, kp int, question string, answer int, explanation string, params map[string]int, unit string) generator.Problem {
	return mkProblem(kind, kp, question, strconv.Itoa(answer), explanation, params, unit)
}

func mkF2(kind string, kp int, question string, answer float64, explanation string, params map[string]int, unit string) generator.Problem {
	return mkProblem(kind, kp, question, fmt2(answer), explanation, params, unit)
}

func mkF3(kind string, kp int, question string, answer float64, explanation string, params map[string]int, unit string) generator.Problem {
	return mkProblem(kind, kp, question, fmt3(answer), explanation, params, unit)
}

func mkF4(kind string, kp int, question string, answer float64, explanation string, params map[string]int, unit string) generator.Problem {
	return mkProblem(kind, kp, question, fmt4(answer), explanation, params, unit)
}
