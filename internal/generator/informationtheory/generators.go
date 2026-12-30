// Package informationtheory generates concept-specific problems for all 50
// concepts (150 knowledge-point families) in the Information Theory domain.
// Every family computes a real information-theoretic quantity and publishes
// its operands and answer in Facts so the answer can be recomputed independently.

package informationtheory

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type kpFunc func(conceptID string, kp int) generator.Problem

type infoGen struct {
	id    string
	label string
	kps   [3]kpFunc
}

func (g *infoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.kps[kp-1](g.id, kp)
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

// Register binds all 50 Information Theory generators to reg.
func Register(reg *generator.Registry) {
	all := make([]infoGen, 0, 50)
	all = append(all, measureConcepts()...)
	all = append(all, sourceConcepts()...)
	all = append(all, channelConcepts()...)
	all = append(all, continuousConcepts()...)
	all = append(all, advancedConcepts()...)
	for i := range all {
		g := &all[i]
		reg.Register(g.id, g)
	}
}

func mk(conceptID, kind string, kp int, question, answer, explanation, unit string, params map[string]string) generator.Problem {
	facts := map[string]string{
		"concept": conceptID,
		"kp":      strconv.Itoa(kp),
		"kind":    kind,
		"answer":  answer,
		"unit":    unit,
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

// maxPowerExponent keeps answers computed as 2 raised to integer exponents
// small enough that float64 represents them exactly and the numeric grader's
// tolerance test stays discriminating.
const maxPowerExponent = 20

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func i2s(v int) string {
	return strconv.Itoa(v)
}

func roundN(x float64, n int) float64 {
	p := math.Pow10(n)
	r := math.Round(x*p) / p
	if math.Abs(r) < 0.5/p {
		return 0
	}
	return r
}

func fmtN(x float64, n int) string {
	return strconv.FormatFloat(roundN(x, n), 'f', n, 64)
}

func f2(x float64) string { return fmtN(x, 2) }
func f3(x float64) string { return fmtN(x, 3) }
func f4(x float64) string { return fmtN(x, 4) }

func log2(x float64) float64 {
	return math.Log2(x)
}

func h2(p float64) float64 {
	if p <= 0 || p >= 1 {
		return 0
	}
	return -p*log2(p) - (1-p)*log2(1-p)
}

func h2Multi(counts []int, total int) float64 {
	h := 0.0
	for _, c := range counts {
		if c > 0 {
			p := float64(c) / float64(total)
			h -= p * log2(p)
		}
	}
	return h
}

func klBinary(p, q float64) float64 {
	out := 0.0
	if p > 0 {
		out += p * log2(p/q)
	}
	if p < 1 {
		out += (1 - p) * log2((1-p)/(1-q))
	}
	return out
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

func log2Choose(n, k int) float64 {
	c := chooseInt(n, k)
	return log2(float64(c))
}

func ceilLog2Int(x int) int {
	if x <= 1 {
		return 0
	}
	k, p := 0, 1
	for p < x {
		p *= 2
		k++
	}
	return k
}

func huffCost(weights []int) int {
	if len(weights) == 0 {
		return 0
	}
	if len(weights) == 1 {
		return 0
	}
	w := append([]int(nil), weights...)
	total := 0
	for len(w) > 1 {
		// Insertion sort keeps the two smallest deterministic.
		for i := 1; i < len(w); i++ {
			for j := i; j > 0 && w[j] < w[j-1]; j-- {
				w[j], w[j-1] = w[j-1], w[j]
			}
		}
		merged := w[0] + w[1]
		total += merged
		w = append(w[2:], merged)
	}
	return total
}

func lz78Phrases(s string) int {
	dict := map[string]bool{}
	runes := []rune(s)
	cur := make([]rune, 0, len(runes))
	phrases := 0
	for _, r := range runes {
		cur = append(cur, r)
		key := string(cur)
		if !dict[key] {
			dict[key] = true
			phrases++
			cur = cur[:0]
		}
	}
	if len(cur) > 0 {
		phrases++
	}
	return phrases
}

func waterFillLevel(noise []int, power int) float64 {
	n := len(noise)
	sorted := append([]int(nil), noise...)
	for i := 1; i < n; i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	sum := 0
	for k := 1; k <= n; k++ {
		sum += sorted[k-1]
		level := float64(power+sum) / float64(k)
		next := math.Inf(1)
		if k < n {
			next = float64(sorted[k])
		}
		if level <= next+1e-12 {
			return level
		}
	}
	return float64(power+sum) / float64(n)
}

func fmtInt(x int) string { return fmt.Sprintf("%d", x) }

func pickDen() int {
	dens := []int{16, 32, 64, 128, 256, 512, 1024}
	return dens[rand.Intn(len(dens))]
}

func floorLog2Int(x int) int {
	k := 0
	for (1 << (k + 1)) <= x {
		k++
	}
	return k
}

func pickLargeDen() int {
	dens := []int{128, 256, 512, 1024, 2048, 4096}
	return dens[rand.Intn(len(dens))]
}
