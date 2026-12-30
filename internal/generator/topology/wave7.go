package topology

// Wave 7 topology, first batch: nets, sequential compactness, deck
// transformations and the cup product. Answers are exact integers computed from
// published facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerWave7(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"topo.nets":               "nets",
		"topo.sequential_compact": "sequential_compact",
		"topo.deck":               "deck",
		"topo.cup_product":        "cup_product",
	} {
		reg.Register(id, &w7TopologyGen{kind: kind})
	}
}

type w7TopologyGen struct{ kind string }

func (g *w7TopologyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "nets":
		return w7Nets(kp)
	case "sequential_compact":
		return w7SequentialCompact(kp)
	case "deck":
		return w7Deck(kp)
	case "cup_product":
		return w7CupProduct(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7T(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w7TI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w7TR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w7TPhi(n int) int {
	c := 0
	for k := 1; k <= n; k++ {
		if mathutil.GCD(k, n) == 1 {
			c++
		}
	}
	return c
}

func w7Nets(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w7TR(3, 15)
		w7TI(f, "n", n)
		return w7T(kp, fmt.Sprintf("Seja \\(D\\) o conjunto dos subconjuntos finitos de \\(\\{1,\\dots,%d\\}\\) ordenado por inclusão e seja \\(x_S=|S|\\). Qual é o limite da rede \\((x_S)\\)?", n), strconv.Itoa(n),
			fmt.Sprintf("A rede é eventualmente %d porque o conjunto completo é uma cota superior no conjunto dirigido.", n), f)
	case 2:
		a := w7TR(-3, 3)
		b := w7TR(1, 4)
		f["a"] = strconv.Itoa(a)
		f["b"] = strconv.Itoa(b)
		return w7T(kp, fmt.Sprintf("Uma rede indexada por \\(\\mathbb{N}\\) tem valores \\(a_k=%d+(-1)^k\\cdot%d\\). Quantos pontos de acumulação distintos ela possui?", a, b), "2",
			"As subsequências pares e ímpares convergem para \\(a+b\\) e \\(a-b\\), que são distintos.", f)
	default:
		c := w7TR(-5, 5)
		k := w7TR(2, 6)
		f["c"] = strconv.Itoa(c)
		f["k"] = strconv.Itoa(k)
		return w7T(kp, fmt.Sprintf("Uma rede é eventualmente constante com valor %d após o índice %d. Qual é o seu limite?", c, k), strconv.Itoa(c),
			"Uma rede eventualmente constante converge para o seu valor eventual.", f)
	}
}

func w7SequentialCompact(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		m := w7TR(2, 12)
		w7TI(f, "m", m)
		return w7T(kp, fmt.Sprintf("A sequência \\(a_n=n\\bmod %d\\) assume valores em \\(\\{0,\\dots,%d\\}\\). Quantos limites subsequenciais distintos ela possui?", m, m-1), strconv.Itoa(m),
			"Cada resíduo se repete infinitas vezes, então cada resíduo é um limite subsequencial.", f)
	case 2:
		c := w7TR(1, 12)
		f["c"] = strconv.Itoa(c)
		return w7T(kp, fmt.Sprintf("A sequência repete os quatro valores \\(%d,0,-%d,0\\). Quantos limites subsequenciais distintos ela possui?", c, c), "3",
			"As subsequências constantes fornecem os três valores c, 0 e -c.", f)
	default:
		lo := w7TR(0, 4)
		hi := lo + w7TR(1, 5)
		closed := rand.Intn(2) == 0
		f["lo"] = strconv.Itoa(lo)
		f["hi"] = strconv.Itoa(hi)
		f["closed"] = strconv.FormatBool(closed)
		left, right := "(", ")"
		if closed {
			left, right = "[", "]"
		}
		ans := 0
		if closed {
			ans = 1
		}
		return w7T(kp, fmt.Sprintf("O intervalo \\(%s%d,%d%s\\) é sequencialmente compacto como subconjunto de \\(\\mathbb{R}\\)? Digite 1 para sim e 0 para não.", left, lo, hi, right), strconv.Itoa(ans),
			"Um intervalo fechado e limitado em \\(\\mathbb{R}\\) é compacto e, portanto, sequencialmente compacto; um intervalo aberto não é.", f)
	}
}

func w7Deck(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w7TR(2, 12)
		w7TI(f, "n", n)
		return w7T(kp, fmt.Sprintf("A aplicação de recobrimento \\(S^1\\to S^1\\), \\(z\\mapsto z^{%d}\\), tem quantas transformações de recobrimento?", n), strconv.Itoa(n),
			"O grupo de recobrimento é cíclico de ordem igual ao número de folhas.", f)
	case 2:
		n := w7TR(3, 15)
		w7TI(f, "n", n)
		return w7T(kp, fmt.Sprintf("Um recobrimento regular tem grupo de recobrimento cíclico de ordem %d. Quantos geradores o grupo de recobrimento possui?", n), strconv.Itoa(w7TPhi(n)),
			fmt.Sprintf("Um grupo cíclico de ordem %d tem \\(\\varphi(%d)=%d\\) geradores.", n, n, w7TPhi(n)), f)
	default:
		m := w7TR(2, 12)
		w7TI(f, "m", m)
		return w7T(kp, fmt.Sprintf("O recobrimento universal de um buquê de %d círculos tem grupo de recobrimento o grupo livre de qual posto?", m), strconv.Itoa(m),
			"O grupo fundamental do buquê é livre de posto m, e o grupo de recobrimento é isomorfo a ele.", f)
	}
}

func w7CupProduct(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		p := w7TR(1, 4)
		q := w7TR(1, 4)
		f["p"] = strconv.Itoa(p)
		f["q"] = strconv.Itoa(q)
		return w7T(kp, fmt.Sprintf("Se \\(\\alpha\\) tem grau %d e \\(\\beta\\) tem grau %d, qual é o grau de \\(\\alpha\\cup\\beta\\)?", p, q), strconv.Itoa(p+q),
			"Os produtos cup somam os graus.", f)
	case 2:
		p := w7TR(1, 4)
		q := w7TR(1, 4)
		f["p"] = strconv.Itoa(p)
		f["q"] = strconv.Itoa(q)
		sign := 1
		if (p*q)%2 == 1 {
			sign = -1
		}
		return w7T(kp, fmt.Sprintf("Para classes de graus %d e %d, qual é o sinal em \\(\\alpha\\cup\\beta=(-1)^{pq}\\beta\\cup\\alpha\\)?", p, q), strconv.Itoa(sign),
			fmt.Sprintf("Calcule \\((-1)^{%d\\cdot%d}\\).", p, q), f)
	default:
		n := w7TR(1, 12)
		w7TI(f, "n", n)
		return w7T(kp, fmt.Sprintf("Em \\(H^*(\\mathbb{CP}^{%d})\\), o gerador \\(\\alpha\\in H^2\\) satisfaz \\(\\alpha^k=0\\) pela primeira vez em qual \\(k\\)?", n), strconv.Itoa(n+1),
			"O anel de cohomologia é truncado acima do grau \\(2n\\), então a primeira potência que se anula é \\(n+1\\).", f)
	}
}
