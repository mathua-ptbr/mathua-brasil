// Package gametheory generates concept-specific problems for the 50 concepts
// (150 knowledge-point families) of the Game Theory and Mechanism Design
// domain. Every family computes a numeric quantity from explicit operands,
// stores every operand and the answer in Facts and always uses numeric
// grading.

package gametheory

import (
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type param struct {
	name   string
	lo, hi int
}

func r(name string, lo, hi int) param { return param{name: name, lo: lo, hi: hi} }

type family struct {
	kind        string
	params      []param
	derive      func(map[string]int)
	compute     func(map[string]int) int
	question    string
	explanation string
}

type concept struct {
	id       string
	label    string
	families [3]family
}

var allConcepts = []concept{}

func init() {
	allConcepts = append(allConcepts, normalFormConcepts...)
	allConcepts = append(allConcepts, extensiveFormConcepts...)
	allConcepts = append(allConcepts, incompleteInfoConcepts...)
	allConcepts = append(allConcepts, cooperativeConcepts...)
	allConcepts = append(allConcepts, mechanismsConcepts...)
}

// Register binds all 50 game theory generators to reg.
func Register(reg *generator.Registry) {
	for i := range allConcepts {
		c := &allConcepts[i]
		reg.Register(c.id, &conceptGen{spec: c})
	}
}

type conceptGen struct {
	spec *concept
}

func (g *conceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	fam := g.spec.families[kp-1]
	p := map[string]int{}
	for _, spec := range fam.params {
		p[spec.name] = loToHi(spec.lo, spec.hi)
	}
	if fam.derive != nil {
		fam.derive(p)
	}
	ans := fam.compute(p)
	answer := strconv.Itoa(ans)
	question := render(fam.question, p, answer)
	explanation := render(fam.explanation, p, answer)
	facts := map[string]string{
		"concept": g.spec.id,
		"kp":      strconv.Itoa(kp),
		"kind":    fam.kind,
		"answer":  answer,
	}
	for k, v := range p {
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

func loToHi(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func render(tpl string, p map[string]int, answer string) string {
	pairs := []string{"{answer}", answer}
	for k, v := range p {
		pairs = append(pairs, "{"+k+"}", strconv.Itoa(v))
	}
	return strings.NewReplacer(pairs...).Replace(tpl)
}

func del(p map[string]int, keys ...string) {
	for _, k := range keys {
		delete(p, k)
	}
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func choose(n, k int) int {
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

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func sortThree(a, b, c int) (int, int, int) {
	if a > b {
		a, b = b, a
	}
	if b > c {
		b, c = c, b
	}
	if a > b {
		a, b = b, a
	}
	return a, b, c
}
