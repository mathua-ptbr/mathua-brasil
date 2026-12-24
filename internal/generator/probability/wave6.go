package probability

// Wave 6 probability theory, first batch: branching processes, Brownian motion
// and Chernoff bounds. The answers are exact integers; the facts publish the
// distribution, times, barriers or Bernoulli parameter so wave6_test.go can
// recompute every value.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave6(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"prob.process.branching": "branching",
		"prob.process.brownian":  "brownian",
		"prob.conc.chernoff":     "chernoff",
	} {
		reg.Register(id, &w6ProbGen{kind: kind})
	}
}

type w6ProbGen struct{ kind string }

func (g *w6ProbGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "branching":
		return w6Branching(kp)
	case "brownian":
		return w6Brownian(kp)
	case "chernoff":
		return w6Chernoff(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w6P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w6PI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w6PR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

// Branching distributions use denominator 8. Each tuple is p0,p1,p2.
var w6BranchDist = [][3]int{
	{2, 2, 4},
	{1, 3, 4},
	{0, 0, 8},
	{4, 4, 0},
	{2, 4, 2},
	{3, 3, 2},
	{4, 2, 2},
	{8, 0, 0},
	{0, 4, 4},
	{0, 8, 0},
	{1, 7, 0},
	{7, 1, 0},
	{5, 3, 0},
	{6, 2, 0},
	{2, 6, 0},
	{3, 5, 0},
	{0, 3, 5},
	{0, 5, 3},
	{0, 2, 6},
	{0, 6, 2},
}

func w6BranchExt4(p [3]int) int {
	if p[0] == 0 {
		return 0
	}
	if p[2] == 0 {
		if p[1] == 8 {
			return 0
		}
		return 4
	}
	switch p {
	case [3]int{2, 2, 4}:
		return 2
	case [3]int{1, 3, 4}:
		return 1
	default:
		return 4
	}
}

var w6BranchExtPool = [][3]int{{2, 2, 4}, {1, 3, 4}, {2, 4, 2}, {3, 3, 2}, {4, 2, 2}}

func w6Branching(kp int) generator.Problem {
	pool := w6BranchDist
	if kp == 2 {
		pool = w6BranchExtPool
	}
	p := pool[rand.Intn(len(pool))]
	p0, p1, p2 := p[0], p[1], p[2]
	f := map[string]string{}
	w6PI(f, "p0", p0)
	w6PI(f, "p1", p1)
	w6PI(f, "p2", p2)
	w6PI(f, "mean8", p1+2*p2)
	w6PI(f, "ext4", w6BranchExt4(p))
	gen512 := 64*p0 + 8*p1*p0 + p2*p0*p0
	w6PI(f, "gen2_512", gen512)
	switch kp {
	case 1:
		return w6P(kp, fmt.Sprintf("Um processo de ramificação tem distribuição de descendentes P(0)=%d/8, P(1)=%d/8, P(2)=%d/8. Qual é 8 vezes o número médio de descendentes?", p0, p1, p2), strconv.Itoa(p1+2*p2),
			fmt.Sprintf("A média é P(1)+2P(2) = %d/8 + 2(%d/8) = %d/8. Oito vezes isso é %d.", p1, p2, p1+2*p2, p1+2*p2), f)
	case 2:
		return w6P(kp, fmt.Sprintf("Para o processo de ramificação com P(0)=%d/8, P(1)=%d/8 e P(2)=%d/8, qual é 4 vezes a probabilidade de extinção?", p0, p1, p2), strconv.Itoa(w6BranchExt4(p)),
			fmt.Sprintf("A probabilidade de extinção é o menor ponto fixo de p0 + p1 s + p2 s^2. Para esta distribuição, quatro vezes isso é %d.", w6BranchExt4(p)), f)
	default:
		return w6P(kp, fmt.Sprintf("Para o processo de ramificação com P(0)=%d/8, P(1)=%d/8 e P(2)=%d/8, qual é 512 vezes a probabilidade de o processo estar extinto até a geração 2?", p0, p1, p2), strconv.Itoa(gen512),
			fmt.Sprintf("Comece com a probabilidade de extinção na geração 0 igual a 0. Aplique f(s)=p0+p1 s+p2 s^2 duas vezes, começando de 0. O valor escalonado pedido é %d.", gen512), f)
	}
}

func w6Brownian(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		t := w6PR(1, 6)
		c := w6PR(1, 4)
		w6PI(f, "t", t)
		w6PI(f, "c", c)
		ans := c * c * t
		proc := fmt.Sprintf("B_%d", t)
		if c != 1 {
			proc = fmt.Sprintf("(%d B_%d)", c, t)
		}
		return w6P(kp, fmt.Sprintf("Para o movimento browniano padrão B_t, qual é E[%s^2]?", proc), strconv.Itoa(ans),
			fmt.Sprintf("E[B_t^2]=t=%d. Multiplicar o processo por %d eleva a escala ao quadrado, então a resposta é %d.", t, c, ans), f)
	case 2:
		s := w6PR(1, 4)
		t := s + w6PR(1, 5)
		w6PI(f, "s", s)
		w6PI(f, "t", t)
		return w6P(kp, fmt.Sprintf("Para o movimento browniano padrão, qual é Cov(B_%d,B_%d)?", s, t), strconv.Itoa(s),
			fmt.Sprintf("A covariância é min(s,t). Como %d é o menor, a covariância é %d.", s, s), f)
	default:
		a := w6PR(1, 6)
		b := w6PR(1, 6)
		w6PI(f, "a", a)
		w6PI(f, "b", b)
		return w6P(kp, fmt.Sprintf("O movimento browniano padrão começa em 0. Qual é (%d+%d) vezes a probabilidade de ele atingir o nível %d antes do nível -%d?", a, b, a, b), strconv.Itoa(b),
			fmt.Sprintf("A probabilidade de atingir é b/(a+b) = %d/%d. Multiplicando por a+b, obtém-se %d.", b, a+b, b), f)
	}
}

func w6Chernoff(kp int) generator.Problem {
	k := w6PR(1, 7)
	m := w6PR(1, 3)
	pow := func(base, exp int) int {
		r := 1
		for i := 0; i < exp; i++ {
			r *= base
		}
		return r
	}
	mgf := pow(8+k, m)
	f := map[string]string{}
	w6PI(f, "p_num", k)
	w6PI(f, "p_den", 8)
	w6PI(f, "trials", m)
	w6PI(f, "eight_mgf", mgf)
	w6PI(f, "eight_mean", m*k)
	w6PI(f, "sixteen_bound", mgf)
	scaleText := "8"
	if m > 1 {
		scaleText = fmt.Sprintf("8^%d", m)
	}
	switch kp {
	case 1:
		return w6P(kp, fmt.Sprintf("Seja X a soma de %d variáveis de Bernoulli(%d/8) independentes. Qual é %s vezes a função geradora de momentos M(t) em t=ln 2?", m, k, scaleText), strconv.Itoa(mgf),
			fmt.Sprintf("M(ln 2)=(1+p)^%d=((8+%d)/8)^%d. Multiplicando por 8^%d, obtém-se %d.", m, k, m, m, mgf), f)
	case 2:
		return w6P(kp, fmt.Sprintf("Seja X a soma de %d variáveis de Bernoulli(%d/8) independentes. Qual é 8 vezes a média de X?", m, k), strconv.Itoa(m*k),
			fmt.Sprintf("A média é %d vezes %d/8. Oito vezes isso é %d.", m, k, m*k), f)
	default:
		return w6P(kp, fmt.Sprintf("Seja X a soma de %d variáveis de Bernoulli(%d/8) independentes. Use o fator de Chernoff em t=ln 2. Qual é 16^%d vezes o limite de P(X>=%d)?", m, k, m, m), strconv.Itoa(mgf),
			fmt.Sprintf("O fator é ((8+%d)/16)^%d. Multiplicando por 16^%d, obtém-se %d.", k, m, m, mgf), f)
	}
}
