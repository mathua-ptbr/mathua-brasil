package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 21 adds six calculus concepts: the reciprocal rule, the Leibniz rule,
// the linear-approximation error, Stolz-Cesaro, recursive sequences and
// integrals of periodic functions.

func registerWave21(reg *generator.Registry) {
	reg.Register("calc.deriv.reciprocal", &w21Gen{kind: "reciprocal"})
	reg.Register("calc.deriv.leibniz_rule", &w21Gen{kind: "leibniz"})
	reg.Register("calc.deriv.linear_error", &w21Gen{kind: "linear_error"})
	reg.Register("calc.limit.stolz", &w21Gen{kind: "stolz"})
	reg.Register("calc.seq.recursive", &w21Gen{kind: "recursive"})
	reg.Register("calc.integral.periodic", &w21Gen{kind: "periodic"})
}

type w21Gen struct{ kind string }

func w21N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w21P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w21I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w21Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - i + 1) / i
	}
	return r
}

func (g *w21Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "reciprocal":
		return w21Reciprocal(kp)
	case "leibniz":
		return w21Leibniz(kp)
	case "linear_error":
		return w21LinearError(kp)
	case "stolz":
		return w21Stolz(kp)
	case "recursive":
		return w21Recursive(kp)
	default:
		return w21Periodic(kp)
	}
}

func w21Reciprocal(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w21N(1, 30)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("Qual é o módulo do coeficiente na derivada de 1/x^%d? (insira um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("A derivada é -%d/x^%d, então o coeficiente tem módulo %d.", n, n+1, n), f)
	case 2:
		a := w21N(1, 20)
		w21I(f, "a", a)
		return w21P(kp,
			fmt.Sprintf("Para g(x)=x, a derivada de 1/g em x=%d é -1/a^2. Quanto é a^2? (insira um número)", a),
			strconv.Itoa(a*a),
			fmt.Sprintf("Em x=%d o denominador ao quadrado é %d.", a, a*a), f)
	default:
		q := w21N(1, 30)
		w21I(f, "q", q)
		return w21P(kp,
			fmt.Sprintf("Em um ponto onde u=1 e u'=%d, a derivada de 1/u é -q. Quanto é q? (insira um número)", q),
			strconv.Itoa(q),
			fmt.Sprintf("A regra do recíproco dá -u'/u^2 = -%d, então q=%d.", q, q), f)
	}
}

func w21Leibniz(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w21N(1, 20)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("Quantos termos tem a %d-ésima derivada de um produto? (insira um número)", n),
			strconv.Itoa(n+1),
			fmt.Sprintf("As ordens se dividem de 0 até %d, dando %d termos.", n, n+1), f)
	case 2:
		n := w21N(2, 15)
		k := w21N(1, n-1)
		w21I(f, "n", n)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("Na %d-ésima derivada de um produto, qual é o coeficiente do termo com %d derivadas no segundo fator? (insira um número)", n, k),
			strconv.Itoa(w21Binom(n, k)),
			fmt.Sprintf("O coeficiente é C(%d,%d), que é %d.", n, k, w21Binom(n, k)), f)
	default:
		d := w21N(1, 20)
		w21I(f, "d", d)
		return w21P(kp,
			fmt.Sprintf("Um fator é um polinômio de grau %d. Quantos termos sobrevivem em uma expansão de Leibniz de ordem alta? (insira um número)", d),
			strconv.Itoa(d+1),
			fmt.Sprintf("O polinômio contribui com derivadas de ordem 0 até %d, então %d termos sobrevivem.", d, d+1), f)
	}
}

func w21LinearError(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		m := w21N(1, 15)
		d := w21N(1, 12)
		w21I(f, "m", m)
		w21I(f, "d", d)
		return w21P(kp,
			fmt.Sprintf("Uma função tem limitante da segunda derivada %d e o passo é %d. O limitante do erro é M d^2/2. Qual é o limitante? (insira um número)", 2*m, d),
			strconv.Itoa(m*d*d),
			fmt.Sprintf("M d^2/2 = %d * %d^2 / 2 = %d.", 2*m, d, m*d*d), f)
	case 2:
		bigM := 2 * w21N(1, 10)
		d := w21N(1, 12)
		w21I(f, "m", bigM)
		w21I(f, "d", d)
		return w21P(kp,
			fmt.Sprintf("O limitante da segunda derivada é %d e o passo é %d. Qual é o limitante do erro da aproximação linear? (insira um número)", bigM, d),
			strconv.Itoa(bigM*d*d/2),
			fmt.Sprintf("%d * %d^2 / 2 = %d.", bigM, d, bigM*d*d/2), f)
	default:
		k := w21N(2, 12)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("O passo é multiplicado por %d. Por qual fator o limitante do erro da aproximação linear muda? (insira um número)", k),
			strconv.Itoa(k*k),
			fmt.Sprintf("O erro escala com o quadrado do passo, então o fator é %d^2 = %d.", k, k*k), f)
	}
}

func w21Stolz(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		p := w21N(2, 20)
		w21I(f, "p", p)
		return w21P(kp,
			fmt.Sprintf("Para a_n=n^p e b_n=n^(p+1), a razão das diferenças tende a p/(p+1). Quanto é p+1? p é %d. (insira um número)", p),
			strconv.Itoa(p+1),
			fmt.Sprintf("O expoente do numerador é %d, então o expoente do denominador é %d.", p, p+1), f)
	case 2:
		k := w21N(1, 20)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("Para b_n=n^%d, a razão das diferenças tende a k+1. Quanto é k+1? (insira um número)", k),
			strconv.Itoa(k+1),
			fmt.Sprintf("O expoente do denominador é %d, então o limite é %d.", k, k+1), f)
	default:
		p := w21N(2, 9)
		q := p + w21N(1, 6)
		w21I(f, "p", p)
		w21I(f, "q", q)
		return w21P(kp,
			fmt.Sprintf("Para a_n=%d^n e b_n=%d^n, a razão das diferenças tende a q/p. Quanto é q? (insira um número)", q, p),
			strconv.Itoa(q),
			fmt.Sprintf("A base do numerador é %d, então q=%d.", q, q), f)
	}
}

func w21Recursive(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := 1 << w21N(1, 10)
		w21I(f, "k", k)
		steps := 0
		for v := k; v >= 1; v /= 2 {
			steps++
		}
		// steps counts k, k/2, ... down to 1; halvings needed to drop below 1.
		return w21P(kp,
			fmt.Sprintf("A sequência começa em %d e se divide pela metade a cada passo. Quantas divisões pela metade são necessárias para cair abaixo de 1? (insira um número)", k),
			strconv.Itoa(steps),
			fmt.Sprintf("Dividindo %d pela metade repetidamente: %d divisões pela metade chegam a 1 e mais uma o deixa abaixo disso.", k, steps-1), f)
	case 2:
		a := w21N(1, 30)
		w21I(f, "a", a)
		return w21P(kp,
			fmt.Sprintf("A recursão é x(n+1)=(x(n)+%d)/2. Qual é o limite? (insira um número)", a),
			strconv.Itoa(a),
			fmt.Sprintf("O ponto fixo resolve x=(x+%d)/2, então x=%d.", a, a), f)
	default:
		c := w21N(1, 30)
		w21I(f, "c", c)
		return w21P(kp,
			fmt.Sprintf("A recursão é x(n+1)=x(n)/2+%d. Qual é o limite? (insira um número)", c),
			strconv.Itoa(2*c),
			fmt.Sprintf("O ponto fixo é c/(1-1/2)=2c, que é %d.", 2*c), f)
	}
}

func w21Periodic(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		i := w21N(1, 30)
		k := w21N(2, 20)
		w21I(f, "i", i)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("Uma função periódica tem integral %d em um período. Qual é a sua integral em %d períodos? (insira um número)", i, k),
			strconv.Itoa(k*i),
			fmt.Sprintf("Cada período contribui com %d, então %d períodos contribuem com %d.", i, k, k*i), f)
	case 2:
		i := w21N(2, 40)
		j := w21N(1, i-1)
		w21I(f, "i", i)
		w21I(f, "j", j)
		return w21P(kp,
			fmt.Sprintf("Em um período completo a integral é %d e na primeira metade é %d. Qual é a integral na segunda metade? (insira um número)", i, j),
			strconv.Itoa(i-j),
			fmt.Sprintf("As metades somam o todo, então a segunda metade contribui com %d-%d=%d.", i, j, i-j), f)
	default:
		t := w21N(1, 10)
		q := w21N(1, 12)
		i := t * q
		w21I(f, "i", i)
		w21I(f, "t", t)
		return w21P(kp,
			fmt.Sprintf("Uma função periódica tem período %d e integral %d nesse período. Qual é o seu valor médio? (insira um número)", t, i),
			strconv.Itoa(q),
			fmt.Sprintf("A média é a integral dividida pelo período: %d/%d=%d.", i, t, q), f)
	}
}
