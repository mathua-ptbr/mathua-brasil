package realanalysis

// Wave 2h replaces the fixed-claim tables in fourteen real-analysis
// generators. Each old table offered six precomputed instances, so a learner
// reviewing any single knowledge point met the same six questions and then saw
// them repeat. Every family here branches on KPOrdinal and draws its operands,
// so one ordinal alone supplies at least ten distinct problems. The fact keys
// that the older tests and any authored schema rely on are kept: lo, hi, pn,
// pd, a, b, n, x0, m, en, ed, c and answer.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func raW2HOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func raW2HProblem(o int, question, answer, explanation string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = answer
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   o,
	}
}

func raW2HRange(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func raW2HGCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func raW2HReduce(pn, pd int) (int, int) {
	g := raW2HGCD(pn, pd)
	if g == 0 {
		return pn, pd
	}
	return pn / g, pd / g
}

// raW2HLinear writes mx + b with the sign of b folded into the expression.
func raW2HLinear(m, b int) string {
	term := fmt.Sprintf("%dx", m)
	switch m {
	case 1:
		term = "x"
	case -1:
		term = "−x"
	}
	switch {
	case b == 0:
		return term
	case b > 0:
		return fmt.Sprintf("%s + %d", term, b)
	default:
		return fmt.Sprintf("%s − %d", term, -b)
	}
}

// raW2HXShift writes (x + b), folding a negative shift into a minus sign.
func raW2HXShift(b int) string {
	switch {
	case b == 0:
		return "x"
	case b > 0:
		return fmt.Sprintf("(x + %d)", b)
	default:
		return fmt.Sprintf("(x − %d)", -b)
	}
}

// ---------------------------------------------------------------------------
// Supremum and infimum
// ---------------------------------------------------------------------------

func raW2HSupremum(kp int) generator.Problem {
	switch kp {
	case 1:
		lo := raW2HRange(-12, 8)
		hi := lo + raW2HRange(1, 12)
		var set string
		switch rand.Intn(3) {
		case 0:
			set = fmt.Sprintf("o intervalo aberto de todos os x com %d < x < %d", lo, hi)
		case 1:
			set = fmt.Sprintf("o intervalo semiaberto de todos os x com %d < x ≤ %d", lo, hi)
		default:
			set = fmt.Sprintf("o intervalo fechado de todos os x com %d ≤ x ≤ %d", lo, hi)
		}
		answer := strconv.Itoa(hi)
		return raW2HProblem(kp,
			"Qual é o supremo de "+set+"? (insira um decimal)",
			answer,
			"O supremo é a menor cota superior. Todo elemento de "+set+" é no máximo "+answer+
				", e os elementos se aproximam arbitrariamente dele por baixo, então nenhum número menor é cota superior.",
			map[string]string{"lo": strconv.Itoa(lo), "hi": answer, "kind": "interval"})
	case 2:
		lo := raW2HRange(-9, 7)
		hi := lo + raW2HRange(1, 12)
		var set string
		if rand.Intn(2) == 0 {
			set = fmt.Sprintf("o intervalo semiaberto de todos os x com %d ≤ x < %d", lo, hi)
		} else {
			set = fmt.Sprintf("o intervalo semiaberto de todos os x com %d < x ≤ %d", lo, hi)
		}
		answer := strconv.Itoa(hi)
		return raW2HProblem(kp,
			"Qual é o supremo de "+set+"? (insira um decimal)",
			answer,
			"O extremo superior "+answer+" é uma cota superior. Números logo abaixo dele são ultrapassados por elementos do intervalo semiaberto, então nenhum número menor é cota superior.",
			map[string]string{"lo": strconv.Itoa(lo), "hi": answer, "kind": "half_open"})
	default:
		a := raW2HRange(-10, 10)
		answer := a + 1
		return raW2HProblem(kp,
			fmt.Sprintf("O conjunto S = {%d + (n − 1)/n : n ≥ 1} é limitado superiormente mas não tem máximo. Qual é o supremo de S? (insira um decimal)", a),
			strconv.Itoa(answer),
			fmt.Sprintf("As frações (n − 1)/n aumentam em direção a 1 sem alcançá-lo, então todo elemento de S é menor que %d e os elementos se aproximam arbitrariamente de %d. O supremo é %d, embora nenhum elemento de S seja igual a ele.", answer, answer, answer),
			map[string]string{"lo": strconv.Itoa(a), "hi": strconv.Itoa(answer), "kind": "no_maximum"})
	}
}

// ---------------------------------------------------------------------------
// The Archimedean property
// ---------------------------------------------------------------------------

func raW2HArchimedean(kp int) generator.Problem {
	pd := raW2HRange(3, 60)
	pn := raW2HRange(1, pd-1)
	pn, pd = raW2HReduce(pn, pd)
	switch kp {
	case 1:
		answer := pd/pn + 1
		return raW2HProblem(kp,
			fmt.Sprintf("Pela propriedade arquimediana existe um inteiro positivo N com 1/N < ε. Para ε = %d/%d, qual é o menor N nessas condições? (insira um número inteiro)", pn, pd),
			strconv.Itoa(answer),
			fmt.Sprintf("A desigualdade 1/N < %d/%d é o mesmo que N > %d/%d. O menor inteiro acima de %d/%d é %d.", pn, pd, pd, pn, pd, pn, answer),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "kind": "smallest_reciprocal"})
	case 2:
		answer := pd/pn + 1
		return raW2HProblem(kp,
			fmt.Sprintf("A propriedade arquimediana diz que para todo número real B existe um inteiro N com N > B. Para B = %d/%d, qual é o menor N nessas condições? (insira um número inteiro)", pd, pn),
			strconv.Itoa(answer),
			fmt.Sprintf("O número real B é %d/%d. Tomar o piso e somar um dá o menor inteiro estritamente maior que B, que é %d.", pd, pn, answer),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "kind": "integer_above"})
	default:
		answer := pd / pn
		return raW2HProblem(kp,
			fmt.Sprintf("Para ε = %d/%d, qual é o maior inteiro positivo N com 1/N ≥ ε? (insira um número inteiro)", pn, pd),
			strconv.Itoa(answer),
			fmt.Sprintf("A desigualdade 1/N ≥ %d/%d é o mesmo que N ≤ %d/%d. O maior inteiro menor ou igual a %d/%d é %d, e para esse N o recíproco ainda é pelo menos ε.", pn, pd, pd, pn, pd, pn, answer),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "kind": "largest_reciprocal"})
	}
}

// ---------------------------------------------------------------------------
// Monotone convergence
// ---------------------------------------------------------------------------

func raW2HMonotone(kp int) generator.Problem {
	switch kp {
	case 1:
		limit := raW2HRange(2, 20)
		a := limit * (limit - 1)
		return raW2HProblem(kp,
			fmt.Sprintf("A sequência crescente x_1 = 0, x_{n+1} = sqrt(%d + x_n) é limitada superiormente e converge. Seu limite L satisfaz L = sqrt(%d + L). Qual é L? (insira um decimal)", a, a),
			strconv.Itoa(limit),
			fmt.Sprintf("Elevar ao quadrado L = sqrt(%d + L) dá L² − L − %d = 0, cuja raiz positiva é (1 + sqrt(1 + %d))/2 = %d. A sequência crescente começando em zero converge para essa raiz.", a, a, 4*a, limit),
			map[string]string{"a": strconv.Itoa(a), "kind": "sqrt_linear"})
	case 2:
		limit := raW2HRange(2, 12)
		b := raW2HRange(1, 3)
		a := limit*limit - b*limit
		if a <= 0 {
			b = 1
			a = limit * (limit - 1)
		}
		return raW2HProblem(kp,
			fmt.Sprintf("A sequência crescente x_1 = 0, x_{n+1} = sqrt(%d + %d·x_n) é limitada superiormente e converge. Seu limite L satisfaz L = sqrt(%d + %d·L). Qual é L? (insira um decimal)", a, b, a, b),
			strconv.Itoa(limit),
			fmt.Sprintf("Elevar ao quadrado dá L² − %d·L − %d = 0. A raiz positiva é (%d + sqrt(%d + %d))/2 = %d, e a sequência crescente converge para ela.", b, a, b, b*b, 4*a, limit),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "kind": "sqrt_affine"})
	default:
		limit := raW2HRange(2, 20)
		q := raW2HRange(3, 5)
		c := (q - 1) * limit
		start := limit - raW2HRange(1, 8)
		return raW2HProblem(kp,
			fmt.Sprintf("A sequência x_1 = %d, x_{n+1} = (x_n + %d)/%d é crescente e limitada superiormente. Qual é seu limite? (insira um decimal)", start, c, q),
			strconv.Itoa(limit),
			fmt.Sprintf("Um limite L deve satisfazer L = (L + %d)/%d, então %d·L = %d e L = %d. A monotonicidade e a cota superior mostram que a sequência realmente converge para ele.", c, q, q-1, c, limit),
			map[string]string{"start": strconv.Itoa(start), "c": strconv.Itoa(c), "q": strconv.Itoa(q), "limit": strconv.Itoa(limit), "kind": "affine_average"})
	}
}

// ---------------------------------------------------------------------------
// Series and partial sums
// ---------------------------------------------------------------------------

func raW2HSeries(kp int) generator.Problem {
	switch kp {
	case 1:
		a := raW2HRange(1, 6)
		pd := raW2HRange(2, 9)
		pn, pd := raW2HReduce(raW2HRange(1, pd-1), pd)
		n := raW2HRange(3, 8)
		r := float64(pn) / float64(pd)
		sum := float64(a) * (1 - math.Pow(r, float64(n))) / (1 - r)
		answer := decimal6(sum)
		return raW2HProblem(kp,
			fmt.Sprintf("Para a série geométrica com primeiro termo %d e razão r = %d/%d, qual é a soma de seus primeiros %d termos? (insira um decimal)", a, pn, pd, n),
			answer,
			fmt.Sprintf("A soma parcial é a(1 − r^n)/(1 − r). Aqui a = %d, r = %d/%d e n = %d, o que dá %s.", a, pn, pd, n, answer),
			map[string]string{"a": strconv.Itoa(a), "pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "n": strconv.Itoa(n), "kind": "partial_sum"})
	case 2:
		a := raW2HRange(1, 8)
		pd := raW2HRange(2, 10)
		pn, pd := raW2HReduce(raW2HRange(1, pd-1), pd)
		answer := decimal6(float64(a) * float64(pd) / float64(pd-pn))
		return raW2HProblem(kp,
			fmt.Sprintf("A série geométrica com primeiro termo %d e razão r = %d/%d converge. Qual é sua soma? (insira um decimal)", a, pn, pd),
			answer,
			fmt.Sprintf("Uma série geométrica com |r| < 1 soma a/(1 − r). Aqui isso é %d/(1 − %d/%d) = %s.", a, pn, pd, answer),
			map[string]string{"a": strconv.Itoa(a), "pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "kind": "infinite_sum"})
	default:
		a := raW2HRange(1, 9)
		c := raW2HRange(1, 9)
		b := raW2HRange(0, 9)
		d := raW2HRange(1, 9)
		answer := decimal6(float64(a) / float64(c))
		return raW2HProblem(kp,
			fmt.Sprintf("A série tem termos a_n = (%d·n + %d)/(%d·n + %d). Os termos não tendem a zero, então aplica-se o teste da divergência. Qual é o limite de a_n? (insira um decimal)", a, b, c, d),
			answer,
			fmt.Sprintf("Dividir numerador e denominador por n deixa a razão dos coeficientes principais, %d/%d = %s. Uma série cujos termos tendem a um limite não nulo diverge.", a, c, answer),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "kind": "term_limit"})
	}
}

// ---------------------------------------------------------------------------
// The limit of a function
// ---------------------------------------------------------------------------

func raW2HFunctionLimit(kp int) generator.Problem {
	switch kp {
	case 1:
		m := raW2HRange(1, 9)
		en := raW2HRange(1, 5)
		ed := raW2HRange(1, 10)
		answer := decimal6((float64(en) / float64(ed)) / float64(m))
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = %s e seu limite em x = 0, o maior δ que faz |f(x) − f(0)| < ε sempre que |x − 0| < δ é ε dividido pela inclinação. Para ε = %d/%d, qual é δ? (insira um decimal)", raW2HLinear(m, 0), en, ed),
			answer,
			fmt.Sprintf("Aqui |f(x) − f(0)| = %d|x|, então a condição é %d|x| < %d/%d. O maior δ é ε/%d = %s.", m, m, en, ed, m, answer),
			map[string]string{"m": strconv.Itoa(m), "en": strconv.Itoa(en), "ed": strconv.Itoa(ed), "b": "0", "c": "0", "kind": "linear_at_zero"})
	case 2:
		m := raW2HRange(1, 9)
		b := raW2HRange(-6, 6)
		c := raW2HRange(-5, 5)
		en := raW2HRange(1, 5)
		ed := raW2HRange(1, 10)
		answer := decimal6((float64(en) / float64(ed)) / float64(m))
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = %s e seu limite em x = %d, o maior δ que faz |f(x) − f(%d)| < ε sempre que |x − %d| < δ é ε dividido pela inclinação. Para ε = %d/%d, qual é δ? (insira um decimal)", raW2HLinear(m, b), c, c, c, en, ed),
			answer,
			fmt.Sprintf("Como f é linear, |f(x) − f(%d)| = %d|x − %d|. A condição é, portanto, |x − %d| < ε/%d, e o maior δ é %s.", c, m, c, c, m, answer),
			map[string]string{"m": strconv.Itoa(m), "en": strconv.Itoa(en), "ed": strconv.Itoa(ed), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "kind": "linear_at_point"})
	default:
		a := raW2HRange(4, 12)
		if rand.Intn(2) == 0 {
			answer := 2 * a
			return raW2HProblem(kp,
				fmt.Sprintf("A função f(x) = (x² − %d)/(x − %d) é indefinida em x = %d, mas tem limite nesse ponto. Qual é o limite? (insira um decimal)", a*a, a, a),
				strconv.Itoa(answer),
				fmt.Sprintf("Fatore o numerador como (x − %d)(x + %d). Para x ≠ %d o quociente é x + %d, que tende a %d quando x tende a %d. Alterar o valor em %d não pode alterar o limite.", a, a, a, a, answer, a, a),
				map[string]string{"a": strconv.Itoa(a), "degree": "2", "kind": "factor_cancel"})
		}
		answer := 3 * a * a
		return raW2HProblem(kp,
			fmt.Sprintf("A função f(x) = (x³ − %d)/(x − %d) é indefinida em x = %d, mas tem limite nesse ponto. Qual é o limite? (insira um decimal)", a*a*a, a, a),
			strconv.Itoa(answer),
			fmt.Sprintf("Fatore o numerador como (x − %d)(x² + %dx + %d). Para x ≠ %d o quociente tende a %d quando x tende a %d. O valor em %d é irrelevante para o limite.", a, a, a*a, a, answer, a, a),
			map[string]string{"a": strconv.Itoa(a), "degree": "3", "kind": "factor_cancel"})
	}
}

// ---------------------------------------------------------------------------
// The mean value theorem
// ---------------------------------------------------------------------------

func raW2HMVT(kp int) generator.Problem {
	switch kp {
	case 1:
		b := raW2HRange(2, 20)
		answer := decimal6(float64(b) / 2)
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = x² no intervalo de 0 a %d, o teorema do valor médio fornece um ponto c com f'(c) igual à inclinação média. Qual é c? (insira um decimal)", b),
			answer,
			fmt.Sprintf("A inclinação média é (f(%d) − f(0))/%d = %d. Como f'(c) = 2c, a equação 2c = %d dá c = %s.", b, b, b, b, answer),
			map[string]string{"b": strconv.Itoa(b), "kind": "square_from_zero"})
	case 2:
		a := raW2HRange(-8, 8)
		b := a + raW2HRange(1, 12)
		answer := decimal6(float64(a+b) / 2)
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = x² no intervalo de %d a %d, o teorema do valor médio fornece um ponto c com f'(c) igual à inclinação média. Qual é c? (insira um decimal)", a, b),
			answer,
			fmt.Sprintf("A inclinação média é (f(%d) − f(%d))/(%d − %d) = %d. Como f'(c) = 2c, a equação 2c = %d dá c = %s.", b, a, b, a, a+b, a+b, answer),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "kind": "square_general"})
	default:
		m := raW2HRange(1, 9)
		a := raW2HRange(-6, 6)
		b := a + raW2HRange(1, 10)
		answer := m * (b - a)
		return raW2HProblem(kp,
			fmt.Sprintf("Uma função diferenciável em [%d, %d] tem |f'(x)| ≤ %d em todo o intervalo. Pelo teorema do valor médio, qual é o maior valor possível de |f(%d) − f(%d)|?", a, b, m, b, a),
			strconv.Itoa(answer),
			fmt.Sprintf("O teorema do valor médio dá f(%d) − f(%d) = f'(c)(%d − %d) para algum c. Tomando valores absolutos, a variação é limitada por %d·(%d − %d) = %d.", b, a, b, a, m, b, a, answer),
			map[string]string{"m": strconv.Itoa(m), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "kind": "derivative_bound"})
	}
}

// ---------------------------------------------------------------------------
// The chain rule
// ---------------------------------------------------------------------------

func raW2HChain(kp int) generator.Problem {
	switch kp {
	case 1:
		a := raW2HRange(1, 5)
		b := raW2HRange(-4, 4)
		n := raW2HRange(2, 5)
		x0 := raW2HRange(-3, 3)
		inner := a*x0 + b
		answer := decimal6(float64(n * a * raIntPow(inner, n-1)))
		return raW2HProblem(kp,
			fmt.Sprintf("Pela regra da cadeia, a derivada de f(x) = (%s)^%d é f'(x) = %d·%d·(%s)^%d. Qual é f'(x) em x = %d? (insira um decimal)", raW2HLinear(a, b), n, n, a, raW2HLinear(a, b), n-1, x0),
			answer,
			fmt.Sprintf("O valor interno é %d·%d + (%d) = %d. A derivada é %d·%d·%d^%d = %s.", a, x0, b, inner, n, a, inner, n-1, answer),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "n": strconv.Itoa(n), "x0": strconv.Itoa(x0), "kind": "power_of_linear"})
	case 2:
		s := raW2HRange(2, 10)
		a := raW2HRange(1, 6)
		x0 := raW2HRange(-2, 3)
		b := s*s - a*x0
		answer := decimal6(float64(a) / float64(2*s))
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = sqrt(%s), qual é f'(x) em x = %d? (insira um decimal)", raW2HLinear(a, b), x0),
			answer,
			fmt.Sprintf("A regra da cadeia dá f'(x) = %d/(2·sqrt(%s)). Em x = %d o valor interno é %d² = %d, então a derivada é %d/(2·%d) = %s.", a, raW2HLinear(a, b), x0, s, s*s, a, s, answer),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "x0": strconv.Itoa(x0), "inner": strconv.Itoa(s * s), "kind": "square_root"})
	default:
		b := raW2HRange(0, 4)
		n := raW2HRange(2, 3)
		c := raW2HRange(1, 5)
		m := raW2HRange(2, 3)
		x0 := raW2HRange(-2, 2)
		u := x0 + b
		v := raIntPow(u, n) + c
		answer := m * raIntPow(v, m-1) * n * raIntPow(u, n-1)
		return raW2HProblem(kp,
			fmt.Sprintf("Aplique a regra da cadeia duas vezes a h(x) = ((%s)^%d + %d)^%d. Qual é h'(x) em x = %d? (insira um número inteiro)", raW2HXShift(b), n, c, m, x0),
			strconv.Itoa(answer),
			fmt.Sprintf("Em x = %d a base interna é %d, então a potência interna é %d e a base externa é %d. As duas taxas são %d·%d^%d para a potência externa e %d·%d^%d para a potência interna, cujo produto é %d.", x0, u, raIntPow(u, n), v, m, v, m-1, n, u, n-1, answer),
			map[string]string{"b": strconv.Itoa(b), "n": strconv.Itoa(n), "c": strconv.Itoa(c), "m": strconv.Itoa(m), "x0": strconv.Itoa(x0), "kind": "double_chain"})
	}
}

// ---------------------------------------------------------------------------
// Taylor's theorem
// ---------------------------------------------------------------------------

func raW2HTaylor(kp int) generator.Problem {
	switch kp {
	case 1:
		a := raW2HRange(1, 6)
		k := raW2HRange(2, 5)
		answer := decimal6(float64(raIntPow(a, k)) / float64(raBridgeFactorial(k)))
		return raW2HProblem(kp,
			fmt.Sprintf("A série de Taylor em 0 de e^(%d·x) tem coeficiente de x^%d igual a a^k/k!. Para a = %d, qual é o coeficiente de x^%d? (insira um decimal)", a, k, a, k),
			answer,
			fmt.Sprintf("A %d-ésima derivada de e^(%d·x) em 0 é %d^%d, então o coeficiente é %d/%d! = %s.", k, a, a, k, raIntPow(a, k), k, answer),
			map[string]string{"a": strconv.Itoa(a), "k": strconv.Itoa(k), "kind": "exponential_coefficient"})
	case 2:
		a := raW2HRange(2, 20)
		c := raW2HRange(0, 5)
		answer := decimal6(1 / float64(a))
		center := "x"
		if c > 0 {
			center = fmt.Sprintf("(x − %d)", c)
		}
		return raW2HProblem(kp,
			fmt.Sprintf("Qual é o raio de convergência da série de potências com termos %d^n·%s^n? (insira um decimal)", a, center),
			answer,
			fmt.Sprintf("A razão dos coeficientes sucessivos tem módulo %d, então o teste da raiz dá raio 1/%d = %s. Deslocar o centro não altera o raio.", a, a, answer),
			map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c), "kind": "radius"})
	default:
		m := raW2HRange(6, 16)
		n := raW2HRange(2, 3)
		answer := raBridgeFactorial(m) / (raBridgeFactorial(n) * raBridgeFactorial(m-n))
		return raW2HProblem(kp,
			fmt.Sprintf("Na expansão de Taylor de (1 + x)^%d em 0, o coeficiente de x^%d é o coeficiente binomial m escolhe n. Para m = %d e n = %d, qual é esse coeficiente? (insira um número inteiro)", m, n, m, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Derivar (1 + x)^%d %d vezes em 0 dá %d!/(%d − %d)!, e dividir por %d! deixa o coeficiente binomial %d.", m, n, m, m, n, n, answer),
			map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n), "kind": "binomial_coefficient"})
	}
}

// ---------------------------------------------------------------------------
// L'Hopital's rule
// ---------------------------------------------------------------------------

func raW2HLHopital(kp int) generator.Problem {
	a := raW2HRange(3, 15)
	switch kp {
	case 1:
		answer := decimal6(float64(a*a) / 2)
		return raW2HProblem(kp,
			fmt.Sprintf("O limite de (1 − cos(%d·x))/x² quando x tende a 0 é a²/2, pela regra de L'Hôpital aplicada duas vezes. Para a = %d, qual é o limite? (insira um decimal)", a, a),
			answer,
			fmt.Sprintf("Tanto o numerador quanto o denominador tendem a zero. Derivar duas vezes dá %d²·cos(%d·x)/2, e cos(0) = 1, então o limite é %d/2 = %s.", a, a, a*a, answer),
			map[string]string{"a": strconv.Itoa(a), "kind": "cosine"})
	case 2:
		answer := decimal6(float64(a*a) / 2)
		return raW2HProblem(kp,
			fmt.Sprintf("Aplique a regra de L'Hôpital duas vezes ao limite de (e^(%d·x) − 1 − %d·x)/x² quando x tende a 0. Qual é o limite? (insira um decimal)", a, a),
			answer,
			fmt.Sprintf("A primeira derivação dá (%d·e^(%d·x) − %d)/(2x), ainda zero sobre zero. A segunda dá %d²·e^(%d·x)/2, cujo valor em zero é %d/2 = %s.", a, a, a, a, a, a*a, answer),
			map[string]string{"a": strconv.Itoa(a), "kind": "exponential_remainder"})
	default:
		answer := decimal6(float64(a*a*a) / 6)
		return raW2HProblem(kp,
			fmt.Sprintf("Aplicar a regra de L'Hôpital duas vezes a (%d·x − sin(%d·x))/x³ deixa uma forma indeterminada. Continuando mais uma vez, qual é o limite quando x tende a 0? (insira um decimal)", a, a),
			answer,
			fmt.Sprintf("As duas primeiras derivadas do numerador se anulam em zero e a terceira é %d³, enquanto a terceira derivada de x³ é 6. O limite é, portanto, %d/6 = %s.", a, a*a*a, answer),
			map[string]string{"a": strconv.Itoa(a), "kind": "sine_remainder"})
	}
}

// ---------------------------------------------------------------------------
// The Riemann integral
// ---------------------------------------------------------------------------

func raW2HRiemann(kp int) generator.Problem {
	switch kp {
	case 1:
		b := raW2HRange(2, 15)
		n := raW2HRange(2, 20)
		answer := decimal6(float64(b*b) * float64(n+1) / (2 * float64(n)))
		return raW2HProblem(kp,
			fmt.Sprintf("Use a soma de Riemann com extremos direitos e n = %d subintervalos iguais para aproximar a integral de f(x) = x no intervalo de 0 a %d. Qual é o valor da soma? (insira um decimal)", n, b),
			answer,
			fmt.Sprintf("Com passo %d/%d a soma é Σ (i·%d/%d)(%d/%d) para i de 1 a %d. Usando a soma triangular obtém-se %d²(%d + 1)/(2·%d) = %s.", b, n, b, n, b, n, n, b, n, n, answer),
			map[string]string{"b": strconv.Itoa(b), "n": strconv.Itoa(n), "kind": "right_endpoint_linear"})
	case 2:
		a := raW2HRange(-5, 5)
		b := a + raW2HRange(1, 10)
		n := raW2HRange(2, 12)
		answer := decimal6(float64((b-a)*(b-a)) / float64(n))
		return raW2HProblem(kp,
			fmt.Sprintf("Para f(x) = x em [%d, %d] com n = %d subintervalos iguais, qual é a diferença entre a soma superior e a soma inferior? (insira um decimal)", a, b, n),
			answer,
			fmt.Sprintf("Em cada subintervalo o máximo excede o mínimo pelo passo (%d − %d)/%d. Somando essa diferença ao longo de %d subintervalos obtém-se (%d − %d)²/%d = %s.", b, a, n, n, b, a, n, answer),
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "n": strconv.Itoa(n), "kind": "upper_lower_gap"})
	default:
		b := raW2HRange(2, 10)
		n := raW2HRange(2, 15)
		answer := decimal6(float64(b*b*b) * float64(n+1) * float64(2*n+1) / (6 * float64(n*n)))
		return raW2HProblem(kp,
			fmt.Sprintf("Use a soma de Riemann com extremos direitos e n = %d subintervalos iguais para aproximar a integral de f(x) = x² no intervalo de 0 a %d. Qual é o valor da soma? (insira um decimal)", n, b),
			answer,
			fmt.Sprintf("A soma é Σ (i·%d/%d)²(%d/%d). Usando a soma dos quadrados, obtém-se %d³(%d + 1)(2·%d + 1)/(6·%d²) = %s.", b, n, b, n, b, n, n, n, answer),
			map[string]string{"b": strconv.Itoa(b), "n": strconv.Itoa(n), "kind": "right_endpoint_square"})
	}
}

// ---------------------------------------------------------------------------
// Integration by parts
// ---------------------------------------------------------------------------

func raW2HParts(kp int) generator.Problem {
	switch kp {
	case 1:
		b := raW2HRange(1, 20)
		answer := decimal4(float64(b-1)*math.Exp(float64(b)) + 1)
		return raW2HProblem(kp,
			fmt.Sprintf("Use integração por partes para calcular a integral de 0 a %d de x·e^x em relação a x. Qual é o valor? (insira um decimal)", b),
			answer,
			fmt.Sprintf("Com u = x e dv = e^x dx, o termo de fronteira é [x·e^x] de 0 a %d e a integral restante é ∫ e^x dx. O valor é (%d − 1)e^%d + 1 = %s.", b, b, b, answer),
			map[string]string{"b": strconv.Itoa(b), "kind": "linear_times_exponential"})
	case 2:
		b := raW2HRange(1, 15)
		answer := decimal4(math.Exp(float64(b))*(float64(b*b)-2*float64(b)+2) - 2)
		return raW2HProblem(kp,
			fmt.Sprintf("Use integração por partes duas vezes para calcular a integral de 0 a %d de x²·e^x em relação a x. Qual é o valor? (insira um decimal)", b),
			answer,
			fmt.Sprintf("Duas rodadas de partes deixam a primitiva e^x(x² − 2x + 2). Calculando entre 0 e %d, obtém-se e^%d(%d² − 2·%d + 2) − 2 = %s.", b, b, b, b, answer),
			map[string]string{"b": strconv.Itoa(b), "kind": "quadratic_times_exponential"})
	default:
		b := raW2HRange(1, 12)
		answer := decimal4(math.Exp(float64(b))*(float64(b*b*b)-3*float64(b*b)+6*float64(b)-6) + 6)
		return raW2HProblem(kp,
			fmt.Sprintf("Use integração por partes tabular para calcular a integral de 0 a %d de x³·e^x em relação a x. Qual é o valor? (insira um decimal)", b),
			answer,
			fmt.Sprintf("A primitiva tabular é e^x(x³ − 3x² + 6x − 6). Calculando entre 0 e %d, obtém-se e^%d(%d³ − 3·%d² + 6·%d − 6) + 6 = %s.", b, b, b, b, b, answer),
			map[string]string{"b": strconv.Itoa(b), "kind": "cubic_times_exponential"})
	}
}

// ---------------------------------------------------------------------------
// Power series
// ---------------------------------------------------------------------------

func raW2HPowerSeries(kp int) generator.Problem {
	c := raW2HRange(2, 25)
	answer := decimal6(1 / float64(c))
	switch kp {
	case 1:
		return raW2HProblem(kp,
			fmt.Sprintf("Encontre o raio de convergência R da série de potências com termos %d^n·x^n. (insira um decimal)", c),
			answer,
			fmt.Sprintf("Pelo teste da raiz, a n-ésima raiz do módulo do coeficiente é %d, então a série converge para |x| < 1/%d e R = %s.", c, c, answer),
			map[string]string{"c": strconv.Itoa(c), "kind": "root_test"})
	case 2:
		return raW2HProblem(kp,
			fmt.Sprintf("A série de potências com termos %d^n·x^n é derivada termo a termo. Qual é o raio de convergência da derivada, cujos termos são n·%d^n·x^(n−1)? (insira um decimal)", c, c),
			answer,
			fmt.Sprintf("Derivar termo a termo não altera o raio. O teste da raiz ainda dá %d para os coeficientes, então R = 1/%d = %s.", c, c, answer),
			map[string]string{"c": strconv.Itoa(c), "kind": "term_by_term"})
	default:
		a := raW2HRange(1, 9)
		return raW2HProblem(kp,
			fmt.Sprintf("Encontre o raio de convergência R da série de potências com termos %d^n·(x − %d)^n. (insira um decimal)", c, a),
			answer,
			fmt.Sprintf("Deslocar o centro não altera o raio. O teste da razão dá |%d(x − %d)| < 1, então |x − %d| < 1/%d e R = %s.", c, a, a, c, answer),
			map[string]string{"c": strconv.Itoa(c), "a": strconv.Itoa(a), "kind": "shifted"})
	}
}

// ---------------------------------------------------------------------------
// The contraction mapping principle
// ---------------------------------------------------------------------------

func raW2HContraction(kp int) generator.Problem {
	pd := raW2HRange(3, 12)
	pn, pd := raW2HReduce(raW2HRange(1, pd-1), pd)
	a := float64(pn) / float64(pd)
	switch kp {
	case 1:
		b := raW2HRange(-9, 9)
		answer := decimal6(float64(b) / (1 - a))
		return raW2HProblem(kp,
			fmt.Sprintf("A contração T(x) = a·x + b com a = %d/%d e b = %d tem um único ponto fixo, o limite de suas iteradas a partir de qualquer valor inicial. Qual é o ponto fixo? (insira um decimal)", pn, pd, b),
			answer,
			fmt.Sprintf("O ponto fixo resolve x = a·x + b, então x = b/(1 − a) = %d/(1 − %d/%d) = %s.", b, pn, pd, answer),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "b": strconv.Itoa(b), "kind": "fixed_point"})
	case 2:
		k := raW2HRange(2, 5)
		answer := decimal6(math.Pow(a, float64(k)))
		return raW2HProblem(kp,
			fmt.Sprintf("Uma contração T tem razão a = %d/%d. Sua %d-ésima iterada também é uma contração. Qual é a razão de contração de T^%d? (insira um decimal)", pn, pd, k, k),
			answer,
			fmt.Sprintf("A k-ésima iterada multiplica o limite de distância pelo mesmo fator k vezes. Aqui o fator é (%d/%d)^%d = %s.", pn, pd, k, answer),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "k": strconv.Itoa(k), "kind": "error_rate"})
	default:
		b := raW2HRange(1, 12)
		start := raW2HRange(-10, 10)
		answer := decimal6(float64(b) / (1 - a))
		return raW2HProblem(kp,
			fmt.Sprintf("Partindo de x_0 = %d, as iteradas de T(x) = a·x + b com a = %d/%d e b = %d convergem para o ponto fixo. Qual é esse limite? (insira um decimal)", start, pn, pd, b),
			answer,
			fmt.Sprintf("O limite L resolve L = a·L + b, então L = b/(1 − a) = %d/(1 − %d/%d) = %s. O valor inicial não afeta o limite porque %d/%d é menor que um.", b, pn, pd, answer, pn, pd),
			map[string]string{"pn": strconv.Itoa(pn), "pd": strconv.Itoa(pd), "b": strconv.Itoa(b), "start": strconv.Itoa(start), "kind": "iterate_limit"})
	}
}

// ---------------------------------------------------------------------------
// The Cantor set
// ---------------------------------------------------------------------------

func raW2HCantorSet(kp int) generator.Problem {
	switch kp {
	case 1:
		k := raW2HRange(1, 12)
		if rand.Intn(2) == 0 {
			answer := 1 << k
			return raW2HProblem(kp,
				fmt.Sprintf("Partindo de [0, 1], a construção de Cantor remove o terço médio de cada intervalo restante em cada etapa. Quantos intervalos fechados restam após %d etapas? (insira um número)", k),
				strconv.Itoa(answer),
				fmt.Sprintf("Cada intervalo se divide em dois, então a contagem dobra %d vezes: 2^%d = %d intervalos.", k, k, answer),
				map[string]string{"k": strconv.Itoa(k), "kind": "remaining_intervals"})
		}
		answer := 1 << (k - 1)
		return raW2HProblem(kp,
			fmt.Sprintf("Na construção de Cantor, quantos intervalos abertos do terço médio são removidos na etapa %d, contando apenas os intervalos removidos nessa etapa? (insira um número)", k),
			strconv.Itoa(answer),
			fmt.Sprintf("Na etapa %d há 2^%d intervalos presentes antes da remoção, e cada um perde seu terço médio, então 2^%d = %d intervalos são removidos.", k, k-1, k-1, answer),
			map[string]string{"k": strconv.Itoa(k), "kind": "removed_intervals"})
	case 2:
		k := raW2HRange(1, 15)
		removed := 1 - math.Pow(2.0/3.0, float64(k))
		answer := decimal6(removed)
		return raW2HProblem(kp,
			fmt.Sprintf("Partindo de [0, 1], a construção de Cantor remove o terço médio em cada etapa. Qual comprimento total foi removido após %d etapas? (insira um decimal com 6 casas)", k),
			answer,
			fmt.Sprintf("O comprimento restante após %d etapas é (2/3)^%d, então o comprimento removido é 1 − (2/3)^%d = %s.", k, k, k, answer),
			map[string]string{"k": strconv.Itoa(k), "kind": "removed_length"})
	default:
		k := raW2HRange(1, 15)
		remaining := math.Pow(2.0/3.0, float64(k))
		answer := decimal6(remaining)
		return raW2HProblem(kp,
			fmt.Sprintf("Qual é o comprimento total dos intervalos restantes após %d etapas da construção de Cantor? (insira um decimal com 6 casas)", k),
			answer,
			fmt.Sprintf("Cada etapa mantém dois terços do comprimento, então após %d etapas o comprimento é (2/3)^%d = %s.", k, k, answer),
			map[string]string{"k": strconv.Itoa(k), "kind": "remaining_length"})
	}
}
