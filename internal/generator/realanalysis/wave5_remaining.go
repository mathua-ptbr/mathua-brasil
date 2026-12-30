package realanalysis

// Wave 5 real analysis, remaining nineteen concepts. The generators use finite
// measure spaces, finite grids, polynomials and small sequences so every answer
// is an integer and every assumption can be checked in the Facts.

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave5Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ra.seq.double_series":              "double_series",
		"ra.seq.fourier_convergence":        "fourier_convergence",
		"ra.measure.measurable_sets":        "measurable_sets",
		"ra.measure.measurable_functions":   "measurable_functions",
		"ra.measure.lebesgue_integral":      "lebesgue_integral",
		"ra.measure.monotone_convergence":   "monotone_convergence",
		"ra.measure.fatou":                  "fatou",
		"ra.measure.dominated_convergence":  "dominated_convergence",
		"ra.measure.product":                "product",
		"ra.measure.fubini_tonelli":         "fubini_tonelli",
		"ra.metric.lp_space":                "lp_space",
		"ra.metric.holder":                  "holder",
		"ra.metric.minkowski":               "minkowski",
		"ra.metric.banach":                  "banach",
		"ra.metric.hilbert":                 "hilbert",
		"ra.metric.bounded_operator":        "bounded_operator",
		"ra.metric.riesz_representation":    "riesz_representation",
		"ra.deriv.absolute_continuity":      "absolute_continuity",
		"ra.deriv.lebesgue_differentiation": "lebesgue_differentiation",
	} {
		reg.Register(id, &w5RARemainingGen{kind: kind})
	}
}

type w5RARemainingGen struct{ kind string }

func (g *w5RARemainingGen) Generate(ctx generator.GeneratorContext) (p generator.Problem) {
	defer func() {
		p.Question = w5Clean(p.Question)
		p.Explanation = w5Clean(p.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "double_series":
		return w5DoubleSeries(kp)
	case "fourier_convergence":
		return w5FourierConvergence(kp)
	case "measurable_sets":
		return w5MeasurableSets(kp)
	case "measurable_functions":
		return w5MeasurableFunctions(kp)
	case "lebesgue_integral":
		return w5LebesgueIntegral(kp)
	case "monotone_convergence":
		return w5MonotoneConvergence(kp)
	case "fatou":
		return w5Fatou(kp)
	case "dominated_convergence":
		return w5DominatedConvergence(kp)
	case "product":
		return w5ProductMeasure(kp)
	case "fubini_tonelli":
		return w5Fubini(kp)
	case "lp_space":
		return w5LpSpace(kp)
	case "holder":
		return w5Holder(kp)
	case "minkowski":
		return w5Minkowski(kp)
	case "banach":
		return w5Banach(kp)
	case "hilbert":
		return w5Hilbert(kp)
	case "bounded_operator":
		return w5BoundedOperator(kp)
	case "riesz_representation":
		return w5Riesz(kp)
	case "absolute_continuity":
		return w5AbsoluteContinuity(kp)
	case "lebesgue_differentiation":
		return w5LebesgueDifferentiation(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (insira um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

var w5PureNumber = regexp.MustCompile(`\\\((-?\d+)\\\)`)
var w5UnitCoefficient = regexp.MustCompile(`(^|[^0-9])1 ([a-zA-Z])`)
var w5UnitParen = regexp.MustCompile(`(^|[^0-9])1\(`)

// w5Clean removes presentation artefacts that are not part of the mathematics:
// pure numbers wrapped as math, unit coefficients and doubled signs.
func w5Clean(s string) string {
	s = w5PureNumber.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "+-", "-")
	s = strings.ReplaceAll(s, "--", "+")
	s = w5UnitCoefficient.ReplaceAllString(s, "${1}${2}")
	s = w5UnitParen.ReplaceAllString(s, "${1}(")
	s = strings.ReplaceAll(s, "  ", " ")
	return s
}

func w5Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w5DoubleSeries(kp int) generator.Problem {
	m, n := w5RR(2, 5), w5RR(2, 5)
	f := map[string]string{}
	w5RI(f, "m", m)
	w5RI(f, "n", n)
	switch kp {
	case 1:
		s := n*m*(m+1)/2 + m*n*(n+1)/2
		return w5R(kp, fmt.Sprintf("Para \\(a_{ij}=i+j\\) em \\(1\\le i\\le %d\\), \\(1\\le j\\le %d\\), qual é a soma dupla finita? (digite um número)", m, n), strconv.Itoa(s),
			fmt.Sprintf("Some as somas das linhas: o total é %d.", s), f)
	case 2:
		s := (m * (m + 1) / 2) * (n * (n + 1) / 2)
		return w5R(kp, fmt.Sprintf("Para \\(a_{ij}=ij\\) em \\(1\\le i\\le %d\\), \\(1\\le j\\le %d\\), qual é a soma dupla finita? (digite um número)", m, n), strconv.Itoa(s),
			fmt.Sprintf("A soma se fatora como \\((1+\\cdots+%d)(1+\\cdots+%d)=%d\\).", m, n, s), f)
	default:
		s := 0
		for i := 1; i <= m; i++ {
			for j := 1; j <= n; j++ {
				s += i + j
			}
		}
		return w5R(kp, fmt.Sprintf("Para \\(a_{ij}=i+j\\) em \\(1\\le i\\le %d\\), \\(1\\le j\\le %d\\), qual é a soma dos valores absolutos? (digite um número)", m, n), strconv.Itoa(s),
			fmt.Sprintf("Todos os termos são positivos aqui, então a soma dos valores absolutos é igual à soma comum, %d.", s), f)
	}
}

func w5FourierConvergence(kp int) generator.Problem {
	c, n, p := w5RR(1, 5), w5RR(1, 10), w5RR(1, 3)
	f := map[string]string{}
	w5RI(f, "coefficient", c)
	w5RI(f, "index", n)
	w5RI(f, "power", p)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Um coeficiente de Fourier tem a forma \\(a_n=a/n^p\\). Para \\(a=%d\\), \\(n=%d\\) e \\(p=%d\\), qual é \\(a_n n^p\\)? (digite um número)", c, n, p), strconv.Itoa(c),
			fmt.Sprintf("Multiplicar por \\(n^p\\) cancela o denominador e deixa o numerador %d.", c), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para o núcleo de Dirichlet \\(D_n(0)\\), qual é o seu valor em zero quando \\(n=%d\\)? (digite um número)", n), strconv.Itoa(2*n+1),
			fmt.Sprintf("\\(D_n(0)=2n+1=2(%d)+1=%d\\).", n, 2*n+1), f)
	default:
		a := w5RR(-3, 3)
		b := w5RR(-3, 3)
		w5RI(f, "a0", a)
		w5RI(f, "a1", b)
		return w5R(kp, fmt.Sprintf("Um polinômio de Fourier finito tem \\(f(0)=a_0+a_1\\) com \\(a_0=%d\\) e \\(a_1=%d\\). Qual é o valor de \\(f(0)\\)? (digite um número)", a, b), strconv.Itoa(a+b),
			fmt.Sprintf("Substitua os coeficientes: \\(%d+%d=%d\\).", a, b, a+b), f)
	}
}

func w5MeasurableSets(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w5RR(1, 10)
		w5RI(f, "atoms", k)
		return w5R(kp, fmt.Sprintf("Uma sigma-álgebra finita é gerada por uma partição em %d átomos. Quantos conjuntos mensuráveis ela contém? (digite um número)", k), strconv.Itoa(1<<k),
			fmt.Sprintf("Cada átomo é incluído ou excluído, então a contagem é \\(2^{%d}=%d\\).", k, 1<<k), f)
	case 2:
		n := w5RR(3, 9)
		r := w5RR(0, 2)
		count := 0
		for i := 1; i <= n; i++ {
			if i%3 == r {
				count++
			}
		}
		w5RI(f, "n", n)
		w5RI(f, "residue", r)
		verb := fmt.Sprintf("há %d", count)
		if count == 1 {
			verb = "há 1"
		}
		return w5R(kp, fmt.Sprintf("Para \\(f(i)=i\\bmod 3\\) em \\(\\{1,\\ldots,%d\\}\\), quantos pontos estão na pré-imagem do resíduo \\(%d\\)? (digite um número)", n, r), strconv.Itoa(count),
			fmt.Sprintf("Conte os inteiros no intervalo com esse resíduo: %s.", verb), f)
	case 3:
		a, b, c := w5RR(1, 4), w5RR(1, 4), w5RR(1, 4)
		w5RI(f, "m1", a)
		w5RI(f, "m2", b)
		w5RI(f, "m3", c)
		return w5R(kp, fmt.Sprintf("Três conjuntos mensuráveis disjuntos têm medidas %d, %d e %d. Qual é a medida da união deles? (digite um número)", a, b, c), strconv.Itoa(a+b+c),
			fmt.Sprintf("A aditividade dá \\(%d+%d+%d=%d\\).", a, b, c, a+b+c), f)
	}
	return generator.Problem{}
}

func w5MeasurableFunctions(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		x := w5RR(1, 8)
		thr := w5RR(1, 8)
		val := 0
		if x >= thr {
			val = 1
		}
		w5RI(f, "x", x)
		w5RI(f, "threshold", thr)
		return w5R(kp, fmt.Sprintf("Para a indicadora \\(1_{[%d,\\infty)}(x)\\), qual é o seu valor em \\(x=%d\\)? (digite um número)", thr, x), strconv.Itoa(val),
			fmt.Sprintf("O ponto está %s do limiar, então a indicadora é %d.", map[int]string{0: "below", 1: "no limiar ou acima"}[val], val), f)
	case 2:
		x := w5RR(1, 6)
		a := w5RR(1, 4)
		w5RI(f, "x", x)
		w5RI(f, "scale", a)
		return w5R(kp, fmt.Sprintf("Para a função mensurável \\(f(x)=%d x\\) e a função contínua \\(g(y)=y+1\\), qual é o valor de \\(g(f(%d))\\)? (digite um número)", a, x), strconv.Itoa(a*x+1),
			fmt.Sprintf("\\(f(%d)=%d\\), e somando 1 obtém-se %d.", x, a*x, a*x+1), f)
	default:
		x := w5RR(1, 6)
		a, b := w5RR(-4, 4), w5RR(-4, 4)
		ans := a * x
		if b*x > ans {
			ans = b * x
		}
		w5RI(f, "x", x)
		w5RI(f, "a", a)
		w5RI(f, "b", b)
		return w5R(kp, fmt.Sprintf("Para as funções mensuráveis \\(f(x)=%d x\\) e \\(g(x)=%d x\\), qual é o valor de \\(\\max(f,g)\\) em \\(x=%d\\)? (digite um número)", a, b, x), strconv.Itoa(ans),
			fmt.Sprintf("Compare %d e %d; o maior é %d.", a*x, b*x, ans), f)
	}
}

func w5LebesgueIntegral(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		c1, c2 := w5RR(1, 5), w5RR(1, 5)
		l1, l2 := w5RR(1, 4), w5RR(1, 4)
		w5RI(f, "c1", c1)
		w5RI(f, "c2", c2)
		w5RI(f, "l1", l1)
		w5RI(f, "l2", l2)
		return w5R(kp, fmt.Sprintf("Uma função escada vale %d em um conjunto de medida %d e %d em um conjunto disjunto de medida %d. Qual é a sua integral? (digite um número)", c1, l1, c2, l2), strconv.Itoa(c1*l1+c2*l2),
			fmt.Sprintf("A integral é \\(%d\\cdot%d+%d\\cdot%d=%d\\).", c1, l1, c2, l2, c1*l1+c2*l2), f)
	case 2:
		c := w5RR(1, 6)
		l := w5RR(1, 6)
		w5RI(f, "c", c)
		w5RI(f, "length", l)
		return w5R(kp, fmt.Sprintf("Para a função constante %d em um intervalo de comprimento %d, qual é a integral de Lebesgue? (digite um número)", c, l), strconv.Itoa(c*l),
			fmt.Sprintf("As integrais de Riemann e de Lebesgue coincidem aqui: \\(%d\\cdot%d=%d\\).", c, l, c*l), f)
	default:
		c1, c2, c3 := w5RR(1, 5), w5RR(1, 5), w5RR(1, 5)
		w1, w2, w3 := w5RR(1, 3), w5RR(1, 3), w5RR(1, 3)
		w5RI(f, "c1", c1)
		w5RI(f, "c2", c2)
		w5RI(f, "c3", c3)
		w5RI(f, "w1", w1)
		w5RI(f, "w2", w2)
		w5RI(f, "w3", w3)
		return w5R(kp, fmt.Sprintf("Sob a medida de contagem com pesos %d, %d e %d, uma função tem valores %d, %d e %d. Qual é a sua integral? (digite um número)", w1, w2, w3, c1, c2, c3), strconv.Itoa(c1*w1+c2*w2+c3*w3),
			fmt.Sprintf("A integral é \\(%d\\cdot%d+%d\\cdot%d+%d\\cdot%d=%d\\).", c1, w1, c2, w2, c3, w3, c1*w1+c2*w2+c3*w3), f)
	}
}

func w5MonotoneConvergence(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		c := w5RR(1, 12)
		w5RI(f, "limit", c)
		return w5R(kp, fmt.Sprintf("Uma sequência crescente de funções converge pontualmente para a constante %d em um conjunto de medida 1. Qual é o limite das integrais? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A convergência monótona dá a integral do limite, \\(%d\\cdot1=%d\\).", c, c), f)
	case 2:
		n := w5RR(2, 11)
		w5RI(f, "n", n)
		return w5R(kp, fmt.Sprintf("As indicadoras \\(1_{[0,1-1/%d]}\\) crescem para \\(1_{[0,1]}\\). Qual é o limite das suas integrais? (digite um número)", n), "1",
			"A indicadora limite é 1 em [0,1], cuja integral é 1. A resposta é 1.", f)
	default:
		c, m := w5RR(1, 5), w5RR(1, 5)
		w5RI(f, "value", c)
		w5RI(f, "measure", m)
		return w5R(kp, fmt.Sprintf("Funções que crescem para a constante %d em um conjunto de medida %d têm integrais tendendo a qual valor? (digite um número)", c, m), strconv.Itoa(c*m),
			fmt.Sprintf("A integral limite é \\(%d\\cdot%d=%d\\).", c, m, c*m), f)
	}
}

func w5Fatou(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		b := w5RR(1, 10)
		w5RI(f, "pointwise", b)
		return w5R(kp, fmt.Sprintf("O lema de Fatou dá a cota inferior \\(\\liminf\\int f_n\\ge\\int\\liminf f_n\\). Se o lado direito é %d, qual é a cota inferior do lado esquerdo? (digite um número)", b), strconv.Itoa(b),
			fmt.Sprintf("A cota inferior é a integral do liminf pontual, %d.", b), f)
	case 2:
		n := w5RR(2, 11)
		w5RI(f, "n", n)
		return w5R(kp, fmt.Sprintf("Para \\(f_n=%d\\) em \\([0,1/%d]\\) e zero fora, qual é o valor de \\(\\int f_n\\)? (digite um número)", n, n), "1",
			fmt.Sprintf("O retângulo tem altura %d e largura 1/%d, então a integral é 1.", n, n), f)
	default:
		c := w5RR(1, 6)
		w5RI(f, "c", c)
		return w5R(kp, fmt.Sprintf("Para a função constante não negativa %d em \\([0,1]\\), qual é a sua integral? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A integral é \\(%d\\cdot1=%d\\).", c, c), f)
	}
}

func w5DominatedConvergence(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		c := w5RR(1, 12)
		w5RI(f, "limit", c)
		return w5R(kp, fmt.Sprintf("As funções \\(f_n\\) convergem pontualmente para a constante %d em \\([0,1]\\) e são dominadas por uma função integrável. Qual é o limite de suas integrais? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A convergência dominada fornece a integral do limite, \\(%d\\cdot1=%d\\).", c, c), f)
	case 2:
		g := w5RR(1, 8)
		w5RI(f, "bound", g)
		return w5R(kp, fmt.Sprintf("Se \\(|f_n|\\le g\\) e \\(\\int g=%d\\), qual é o maior valor possível de \\(\\int|f_n|\\)? (digite um número)", g), strconv.Itoa(g),
			fmt.Sprintf("A cota fornece \\(\\int|f_n|\\le\\int g=%d\\).", g), f)
	default:
		n := w5RR(2, 11)
		w5RI(f, "n", n)
		return w5R(kp, fmt.Sprintf("As funções \\(1_{[0,1-1/%d]}\\) são dominadas por 1 e convergem para 1. Qual é o limite de suas integrais? (digite um número)", n), "1",
			"A função limite é 1 em [0,1], cuja integral é 1. A resposta é 1.", f)
	}
}

func w5ProductMeasure(kp int) generator.Problem {
	a, b := w5RR(1, 5), w5RR(1, 5)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Um retângulo tem lados de comprimentos %d e %d. Qual é a sua medida produto? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("A medida produto é \\(%d\\cdot%d=%d\\).", a, b, a*b), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Uma sigma-álgebra produto finita é gerada por %d conjuntos no primeiro fator e %d no segundo. Quantos retângulos mensuráveis ela possui? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("Cada conjunto do primeiro fator se emparelha com cada conjunto do segundo fator, resultando em \\(%d\\cdot%d=%d\\).", a, b, a*b), f)
	default:
		m, n := w5RR(1, 4), w5RR(1, 4)
		w5RI(f, "m", m)
		w5RI(f, "n", n)
		return w5R(kp, fmt.Sprintf("Um conjunto produto tem medida %d no primeiro fator e %d no segundo. Qual é a sua medida produto? (digite um número)", m, n), strconv.Itoa(m*n),
			fmt.Sprintf("A medida produto é \\(%d\\cdot%d=%d\\).", m, n, m*n), f)
	}
}

func w5Fubini(kp int) generator.Problem {
	a, b, c := w5RR(1, 4), w5RR(1, 4), w5RR(1, 4)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para a função constante %d em um retângulo de área %d, qual é a integral iterada? (digite um número)", c, a*b), strconv.Itoa(c*a*b),
			fmt.Sprintf("A integral é \\(%d\\cdot%d=%d\\).", c, a*b, c*a*b), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para a função constante %d em um retângulo de área %d, qual é a integral após trocar a ordem? (digite um número)", c, a*b), strconv.Itoa(c*a*b),
			fmt.Sprintf("Fubini fornece o mesmo valor, \\(%d\\cdot%d=%d\\).", c, a*b, c*a*b), f)
	default:
		s := 0
		for i := 1; i <= a; i++ {
			for j := 1; j <= b; j++ {
				s += i * c
			}
		}
		return w5R(kp, fmt.Sprintf("Para \\(f(i,j)=%d i\\) na grade \\(1\\le i\\le %d\\), \\(1\\le j\\le %d\\), qual é a soma dupla finita? (digite um número)", c, a, b), strconv.Itoa(s),
			fmt.Sprintf("Some as linhas: o total é %d.", s), f)
	}
}

func w5LpSpace(kp int) generator.Problem {
	a, b := w5RNZ(-5, 5), w5RNZ(-5, 5)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para o vetor \\((%d,%d)\\), qual é a sua norma \\(\\ell^1\\)? (digite um número)", a, b), strconv.Itoa(w5Abs(a)+w5Abs(b)),
			fmt.Sprintf("A norma \\(\\ell^1\\) é \\(|%d|+|%d|=%d\\).", a, b, w5Abs(a)+w5Abs(b)), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para o vetor \\((%d,%d)\\), qual é o quadrado da sua norma \\(\\ell^2\\)? (digite um número)", a, b), strconv.Itoa(a*a+b*b),
			fmt.Sprintf("O quadrado é \\((%d)^2+(%d)^2=%d\\).", a, b, a*a+b*b), f)
	default:
		return w5R(kp, fmt.Sprintf("Para o vetor \\((%d,%d)\\), qual é a sua norma \\(\\ell^\\infty\\)? (digite um número)", a, b), strconv.Itoa(w5Max(w5Abs(a), w5Abs(b))),
			fmt.Sprintf("A maior componente em valor absoluto é %d.", w5Max(w5Abs(a), w5Abs(b))), f)
	}
}

func w5Holder(kp int) generator.Problem {
	a, b := w5RNZ(-4, 4), w5RNZ(-4, 4)
	c, d := w5RNZ(-4, 4), w5RNZ(-4, 4)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	w5RI(f, "d", d)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é o produto escalar? (digite um número)", a, b, c, d), strconv.Itoa(a*c+b*d),
			fmt.Sprintf("O produto escalar é \\((%d)(%d)+(%d)(%d)=%d\\).", a, c, b, d, a*c+b*d), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=%d x\\), qual valor de \\(c\\) torna \\(y=c x\\)? (digite um número)", a, b, 2), "2",
			"O segundo vetor é o dobro do primeiro, então a constante de igualdade é 2.", f)
	default:
		left := (a*a + b*b) * (c*c + d*d)
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é \\(\\|x\\|^2\\|y\\|^2\\)? (digite um número)", a, b, c, d), strconv.Itoa(left),
			fmt.Sprintf("Multiplique as normas ao quadrado: \\(((%d)^2+(%d)^2)((%d)^2+(%d)^2)=%d\\).", a, b, c, d, left), f)
	}
}

func w5Minkowski(kp int) generator.Problem {
	a, b := w5RNZ(-4, 4), w5RNZ(-4, 4)
	c, d := w5RNZ(-4, 4), w5RNZ(-4, 4)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	w5RI(f, "d", d)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é o quadrado de \\(\\|x+y\\|_2\\)? (digite um número)", a, b, c, d), strconv.Itoa((a+c)*(a+c)+(b+d)*(b+d)),
			fmt.Sprintf("Some os vetores e eleve as componentes ao quadrado: o resultado é %d.", (a+c)*(a+c)+(b+d)*(b+d)), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), qual é \\(\\|x+y\\|_1\\)? (digite um número)", a, b, c, d), strconv.Itoa(w5Abs(a+c)+w5Abs(b+d)),
			fmt.Sprintf("A norma \\(\\ell^1\\) da soma é %d.", w5Abs(a+c)+w5Abs(b+d)), f)
	default:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=%d x\\), qual valor de \\(c\\) torna \\(y=c x\\)? (digite um número)", a, b, 3), "3",
			"O segundo vetor é o triplo do primeiro, então a constante de igualdade é 3.", f)
	}
}

func w5Banach(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w5RR(1, 10)
		w5RI(f, "n", n)
		return w5R(kp, fmt.Sprintf("\\(\\mathbb{R}^{%d}\\) é completo com a métrica euclidiana? Digite 1 para sim e 0 para não.", n), "1",
			"Todo espaço euclidiano de dimensão finita é completo. A resposta é 1.", f)
	case 2:
		l := w5RNZ(-5, 5)
		w5RI(f, "limit", l)
		return w5R(kp, fmt.Sprintf("A sequência de Cauchy \\(a_n=%d+1/n\\) tem qual limite? (digite um número)", l), strconv.Itoa(l),
			fmt.Sprintf("A sequência converge para %d.", l), f)
	default:
		n := w5RR(2, 11)
		w5RI(f, "dimension", n)
		return w5R(kp, fmt.Sprintf("Qual é a dimensão do espaço de Banach de dimensão finita \\(\\mathbb{R}^{%d}\\)? (digite um número)", n), strconv.Itoa(n),
			fmt.Sprintf("A dimensão é %d.", n), f)
	}
}

func w5Hilbert(kp int) generator.Problem {
	a, b := w5RNZ(-4, 4), w5RNZ(-4, 4)
	c, d := w5RNZ(-4, 4), w5RNZ(-4, 4)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	w5RI(f, "d", d)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), quanto é \\(\\langle x,y\\rangle\\)? (digite um número)", a, b, c, d), strconv.Itoa(a*c+b*d),
			fmt.Sprintf("O produto interno é \\((%d)(%d)+(%d)(%d)=%d\\).", a, c, b, d, a*c+b*d), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\) e \\(y=(%d,%d)\\), eles são ortogonais? Digite 1 para sim e 0 para não.", a, b, c, d), strconv.Itoa(func() int {
			if a*c+b*d == 0 {
				return 1
			}
			return 0
		}()),
			"Eles são ortogonais exatamente quando o produto escalar é zero.", f)
	default:
		return w5R(kp, fmt.Sprintf("Para \\(x=(%d,%d)\\), qual é o quadrado da sua norma de Hilbert? (digite um número)", a, b), strconv.Itoa(a*a+b*b),
			fmt.Sprintf("A norma ao quadrado é \\((%d)^2+(%d)^2=%d\\).", a, b, a*a+b*b), f)
	}
}

func w5BoundedOperator(kp int) generator.Problem {
	a, b := w5RNZ(-5, 5), w5RNZ(-5, 5)
	x, y := w5RNZ(-4, 4), w5RNZ(-4, 4)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "x", x)
	w5RI(f, "y", y)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para o operador diagonal \\(T(x,y)=(%d x,%d y)\\), qual é a sua norma de operador? (digite um número)", a, b), strconv.Itoa(w5Max(w5Abs(a), w5Abs(b))),
			fmt.Sprintf("A norma de operador é a maior magnitude diagonal, %d.", w5Max(w5Abs(a), w5Abs(b))), f)
	case 2:
		return w5R(kp, fmt.Sprintf("O operador matricial finito \\(T(x,y)=(%d x,%d y)\\) é limitado em \\(\\mathbb{R}^2\\)? Digite 1 para sim e 0 para não.", a, b), "1",
			"Toda matriz finita define um operador linear limitado. A resposta é 1.", f)
	default:
		return w5R(kp, fmt.Sprintf("Para \\(T(x,y)=(%d x,%d y)\\), qual é a primeira componente de \\(T(%d,%d)\\)? (digite um número)", a, b, x, y), strconv.Itoa(a*x),
			fmt.Sprintf("A primeira componente é \\((%d)(%d)=%d\\).", a, x, a*x), f)
	}
}

func w5Riesz(kp int) generator.Problem {
	a, b := w5RNZ(-4, 4), w5RNZ(-4, 4)
	x, y := w5RNZ(-3, 3), w5RNZ(-3, 3)
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "x", x)
	w5RI(f, "y", y)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("O funcional \\(f(x,y)=%d x+%d y\\) é representado por qual vetor? Qual é a sua primeira componente? (digite um número)", a, b), strconv.Itoa(a),
			fmt.Sprintf("O representante é \\((%d,%d)\\), então a primeira componente é %d.", a, b, a), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para o funcional \\(f(x,y)=%d x+%d y\\) e o ponto \\((%d,%d)\\), quanto é \\(f(%d,%d)\\)? (digite um número)", a, b, x, y, x, y), strconv.Itoa(a*x+b*y),
			fmt.Sprintf("Substitua o ponto: \\((%d)(%d)+(%d)(%d)=%d\\).", a, x, b, y, a*x+b*y), f)
	default:
		return w5R(kp, fmt.Sprintf("O funcional \\(f(x,y)=%d x+%d y\\) é representado por \\((%d,%d)\\). Qual é o quadrado da norma do representante? (digite um número)", a, b, a, b), strconv.Itoa(a*a+b*b),
			fmt.Sprintf("A norma ao quadrado é \\((%d)^2+(%d)^2=%d\\).", a, b, a*a+b*b), f)
	}
}

func w5AbsoluteContinuity(kp int) generator.Problem {
	a, b, c, d := w5RNZ(-6, 6), w5RNZ(-6, 6), w5RNZ(-4, 4), w5RNZ(-4, 4)
	if c > d {
		c, d = d, c
	}
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	w5RI(f, "d", d)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para \\(f(x)=%d x+%d\\), quanto é \\(f(%d)-f(%d)\\)? (digite um número)", a, b, d, c), strconv.Itoa(a*(d-c)),
			fmt.Sprintf("A constante se cancela e a diferença é \\((%d)((%d)-(%d))=%d\\).", a, d, c, a*(d-c)), f)
	case 2:
		return w5R(kp, fmt.Sprintf("No intervalo \\([%d,%d]\\), a função de Cantor é contínua e não decrescente, mas sua derivada é zero quase em toda parte. Ela é absolutamente contínua aí? Digite 1 para sim e 0 para não.", c, d), "0",
			"Uma função cuja derivada é zero quase em toda parte mas que não é constante falha a continuidade absoluta. A resposta é 0.", f)
	default:
		return w5R(kp, fmt.Sprintf("Para \\(f(x)=%d x+%d\\) no intervalo \\([%d,%d]\\), qual é a sua variação total? (digite um número)", a, b, c, d), strconv.Itoa(w5Abs(a)*(d-c)),
			fmt.Sprintf("Uma função linear tem variação total \\(|%d|(%d-%d)=%d\\).", a, d, c, w5Abs(a)*(d-c)), f)
	}
}

func w5LebesgueDifferentiation(kp int) generator.Problem {
	a, b, c, d := w5RNZ(-6, 6), w5RNZ(-6, 6), w5RNZ(-4, 4), w5RNZ(-4, 4)
	if c > d {
		c, d = d, c
	}
	if (c+d)%2 != 0 {
		d++
	}
	f := map[string]string{}
	w5RI(f, "a", a)
	w5RI(f, "b", b)
	w5RI(f, "c", c)
	w5RI(f, "d", d)
	switch kp {
	case 1:
		return w5R(kp, fmt.Sprintf("Para \\(f(x)=%d x+%d\\), qual é a sua média em \\([%d,%d]\\)? (digite um número)", a, b, c, d), strconv.Itoa(a*(c+d)/2+b),
			fmt.Sprintf("A média de uma função linear é o seu valor no ponto médio, \\((%d)((%d)+(%d))/2+(%d)=%d\\).", a, c, d, b, a*(c+d)/2+b), f)
	case 2:
		return w5R(kp, fmt.Sprintf("Para \\(f(t)=%d\\), qual é a derivada de \\(F(x)=\\int_0^x f(t)\\,dt\\)? (digite um número)", a), strconv.Itoa(a),
			fmt.Sprintf("O teorema fundamental dá \\(F'(x)=f(x)=%d\\).", a), f)
	default:
		return w5R(kp, fmt.Sprintf("Para \\(f(x)=%d x+%d\\), qual é o valor no ponto de Lebesgue \\(x=%d\\)? (digite um número)", a, b, c), strconv.Itoa(a*c+b),
			fmt.Sprintf("O valor é \\((%d)(%d)+(%d)=%d\\).", a, c, b, a*c+b), f)
	}
}
