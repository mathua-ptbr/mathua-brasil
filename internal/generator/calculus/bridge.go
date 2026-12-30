package calculus

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// registerBridge registers the calculus concepts added by the content
// expansion. Each generator uses KPOrdinal to match the lesson section.
func registerBridge(reg *generator.Registry) {
	reg.Register("calc.integral.riemann_sums", &riemannSumsGen{})
	reg.Register("calc.series.taylor_error", &taylorErrorGen{})
	reg.Register("calc.series.termwise", &termwiseSeriesGen{})
	reg.Register("calc.multi.functions_several", &functionsSeveralGen{})
	reg.Register("calc.multi.level_curves", &levelCurvesGen{})
	reg.Register("calc.vec.vector_function", &vectorFunctionGen{})
	for id, kind := range map[string]string{
		"calc.integral.properties":    "integral_properties",
		"calc.deriv.definition":       "deriv_definition",
		"calc.integral.initial_value": "initial_value",
		"calc.deriv.rate":             "deriv_rate",
		"calc.deriv.graph_reading":    "graph_reading",
		"calc.integral.symmetry":      "integral_symmetry",
		"calc.limit.trig":             "limit_trig",
	} {
		reg.Register(id, &calc1BridgeGen{kind: kind})
	}
	for id, kind := range map[string]string{
		"calc.series.maclaurin":       "maclaurin",
		"calc.integral.inverse_trig":  "inverse_trig",
		"calc.integral.probability":   "probability_density",
		"calc.series.estimate":        "series_estimate",
		"calc.integral.log":           "integral_log",
		"calc.integral.rationalizing": "rationalizing",
	} {
		reg.Register(id, &calc2BridgeGen{kind: kind})
	}
	for id, kind := range map[string]string{
		"calc.multi.quadric_surfaces":       "quadric_surfaces",
		"calc.multi.triple_integral_region": "triple_integral_region",
		"calc.vec.vector_field":             "vector_field",
		"calc.vec.surface_tangent":          "surface_tangent",
		"calc.multi.continuity":             "multi_continuity",
		"calc.multi.moments_3d":             "moments_3d",
		"calc.vec.normal_line":              "normal_line",
	} {
		reg.Register(id, &calc3BridgeGen{kind: kind})
	}
}

func calcBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return rand.Intn(3) + 1
}

func calcBridgeProblem(ordinal int, question, answer, explanation string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = answer
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   ordinal,
	}
}

func calcBridgeDecimal(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

func calcFactorial(n int) int {
	p := 1
	for i := 2; i <= n; i++ {
		p *= i
	}
	return p
}

type riemannSumsGen struct{}

func (g *riemannSumsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 2 + rand.Intn(6)
		a := 1 + rand.Intn(3)
		if rand.Intn(2) == 0 {
			sum := a * n * (n + 1) / 2
			return calcBridgeProblem(o,
				fmt.Sprintf("Use %d subintervalos unitários em \\([0,%d]\\) e o extremo direito de cada um. Para \\(f(x)=%dx\\), qual é a soma de Riemann? (insira um número)", n, n, a),
				strconv.Itoa(sum),
				fmt.Sprintf("Os extremos direitos são de 1 até %d, então a soma é %d(1+...+%d) = %d.", n, a, n, sum),
				map[string]string{"n": strconv.Itoa(n), "kind": "linear-direita"})
		}
		sum := a * n * (n + 1) * (2*n + 1) / 6
		return calcBridgeProblem(o,
			fmt.Sprintf("Use %d subintervalos unitários em \\([0,%d]\\) e o extremo direito de cada um. Para \\(f(x)=%dx^{2}\\), qual é a soma de Riemann? (insira um número)", n, n, a),
			strconv.Itoa(sum),
			fmt.Sprintf("Os extremos direitos são de 1 até %d, então a soma é %d(1^2+...+%d^2) = %d.", n, a, n, sum),
			map[string]string{"n": strconv.Itoa(n), "kind": "quadrática-direita"})
	case 2:
		n := 2 + rand.Intn(6)
		a := 1 + rand.Intn(3)
		if rand.Intn(2) == 0 {
			sum := a * n * (n - 1) / 2
			return calcBridgeProblem(o,
				fmt.Sprintf("Use %d subintervalos unitários em \\([0,%d]\\) e o extremo esquerdo de cada um. Para \\(f(x)=%dx\\), qual é a soma de Riemann? (insira um número)", n, n, a),
				strconv.Itoa(sum),
				fmt.Sprintf("Os extremos esquerdos são de 0 até %d, então a soma é %d(0+...+%d) = %d.", n-1, a, n-1, sum),
				map[string]string{"n": strconv.Itoa(n), "kind": "linear-esquerda"})
		}
		sum := a * n * (n + 1) * (2*n + 1) / 6
		sum -= a * n * n
		return calcBridgeProblem(o,
			fmt.Sprintf("Use %d subintervalos unitários em \\([0,%d]\\) e o extremo esquerdo de cada um. Para \\(f(x)=%dx^{2}\\), qual é a soma de Riemann? (insira um número)", n, n, a),
			strconv.Itoa(sum),
			fmt.Sprintf("Os extremos esquerdos são de 0 até %d, então a soma é %d(0^2+...+%d^2) = %d.", n-1, a, n-1, sum),
			map[string]string{"n": strconv.Itoa(n), "kind": "quadrática-esquerda"})
	default:
		a := 1 + rand.Intn(3)
		b := 2 * (1 + rand.Intn(3))
		if rand.Intn(2) == 0 {
			ans := a * b * b / 2
			return calcBridgeProblem(o,
				fmt.Sprintf("À medida que o número de subintervalos tende ao infinito, as somas de Riemann à direita de \\(f(x)=%dx\\) em \\([0,%d]\\) se aproximam de um limite. Qual é o limite? (insira um número)", a, b),
				strconv.Itoa(ans),
				fmt.Sprintf("O limite é a integral definida: %d vezes a área de um triângulo de base %d e altura %d, então o limite é %d.", a, b, a*b, ans),
				map[string]string{"kind": "limite-linear"})
		}
		b = 3 * (1 + rand.Intn(2))
		ans := a * b * b * b / 3
		return calcBridgeProblem(o,
			fmt.Sprintf("À medida que o número de subintervalos tende ao infinito, as somas de Riemann à direita de \\(f(x)=%dx^{2}\\) em \\([0,%d]\\) se aproximam de um limite. Qual é o limite? (insira um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O limite é a integral definida de %dx^2 de 0 a %d, que é igual a %d.", a, b, ans),
			map[string]string{"kind": "limite-quadrática"})
	}
}

type taylorErrorGen struct{}

func (g *taylorErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		b := []float64{0.5, 1, 1.5}[rand.Intn(3)]
		n := 1 + rand.Intn(3)
		bound := math.Exp(b) * math.Pow(b, float64(n+1)) / float64(calcFactorial(n+1))
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x)=e^{x}\\) em \\(a=0\\), limite \\(|R_{%d}(x)|\\) em \\([0,%s]\\) usando o resto de Lagrange. Qual é o limite? (insira um decimal)", n, calcBridgeDecimal(b)),
			calcBridgeDecimal(bound),
			fmt.Sprintf("A derivada é limitada por M = e^{%s}. O limite de Lagrange é M|b|^{n+1}/(n+1)! com n=%d, que é %s.", calcBridgeDecimal(b), n, calcBridgeDecimal(bound)),
			map[string]string{"kind": "limite-exp", "n": strconv.Itoa(n)})
	case 2:
		b := []float64{0.5, 1, 2}[rand.Intn(3)]
		n := 1 + rand.Intn(4)
		bound := math.Pow(b, float64(n+1)) / float64(calcFactorial(n+1))
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x)=\\sin x\\) em \\(a=0\\), limite \\(|R_{%d}(x)|\\) em \\([0,%s]\\) usando o resto de Lagrange. Qual é o limite? (insira um decimal)", n, calcBridgeDecimal(b)),
			calcBridgeDecimal(bound),
			fmt.Sprintf("Todas as derivadas do seno têm módulo no máximo 1, então a cota é |b|^{n+1}/(n+1)! com b=%s e n=%d, que é %s.", calcBridgeDecimal(b), n, calcBridgeDecimal(bound)),
			map[string]string{"kind": "cota-seno", "n": strconv.Itoa(n)})
	default:
		tols := []float64{0.05, 0.01, 0.005, 0.001, 0.0005, 0.0001, 0.00001}
		tol := tols[rand.Intn(len(tols))]
		n := 0
		for math.E/float64(calcFactorial(n+1)) > tol {
			n++
		}
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(e^{x}\\) em \\([0,1]\\), qual é o menor grau de Taylor \\(n\\) cuja cota de Lagrange é no máximo %s? (digite um número)", calcBridgeDecimal(tol)),
			strconv.Itoa(n),
			fmt.Sprintf("A cota é e/(n+1)!. Aumentando n até e/(n+1)! <= %s obtém-se n=%d.", calcBridgeDecimal(tol), n),
			map[string]string{"kind": "tolerance", "n": strconv.Itoa(n)})
	}
}

type termwiseSeriesGen struct{}

func (g *termwiseSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 2 + rand.Intn(5)
		c := 2 + rand.Intn(5)
		ans := n * c
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma série de potências tem coeficiente %d em \\(x^{%d}\\). Qual é o coeficiente de \\(x^{%d}\\) em sua derivada termo a termo? (digite um número)", c, n, n-1),
			strconv.Itoa(ans),
			fmt.Sprintf("A derivação termo a termo multiplica o coeficiente de x^n por n, então o novo coeficiente é %d vezes %d = %d.", n, c, ans),
			map[string]string{"kind": "primeira-derivada", "n": strconv.Itoa(n)})
	case 2:
		n := 1 + rand.Intn(5)
		k := 1 + rand.Intn(5)
		a := k * (n + 1)
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma série de potências tem coeficiente %d em \\(x^{%d}\\). Qual é o coeficiente de \\(x^{%d}\\) em sua integral termo a termo? (digite um número)", a, n, n+1),
			strconv.Itoa(k),
			fmt.Sprintf("A integração termo a termo divide o coeficiente de x^n por n+1, então %d dividido por %d é %d.", a, n+1, k),
			map[string]string{"kind": "integral", "n": strconv.Itoa(n)})
	default:
		n := 3 + rand.Intn(4)
		c := 2 + rand.Intn(4)
		ans := n * (n - 1) * c
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma série de potências tem coeficiente %d em \\(x^{%d}\\). Qual é o coeficiente de \\(x^{%d}\\) em sua segunda derivada termo a termo? (digite um número)", c, n, n-2),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivar duas vezes multiplica por n(n-1), então %d vezes %d vezes %d = %d.", n, n-1, c, ans),
			map[string]string{"kind": "segunda-derivada", "n": strconv.Itoa(n)})
	}
}

type functionsSeveralGen struct{}

func (g *functionsSeveralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(4)
		c := rand.Intn(5)
		x := 1 + rand.Intn(3)
		y := 1 + rand.Intn(3)
		ans := a*x*x + b*y + c
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=%dx^{2}+%dy+%d\\), qual é \\(f(%d,%d)\\)? (digite um número)", a, b, c, x, y),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua x=%d e y=%d: %d(%d)^2+%d(%d)+%d = %d.", x, y, a, x, b, y, c, ans),
			map[string]string{"kind": "evaluate"})
	case 2:
		a := 3 + rand.Intn(6)
		if rand.Intn(2) == 0 {
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(f(x,y)=\\sqrt{%d-x-y}\\), qual é o maior valor inteiro de \\(x+y\\) para o qual f está definida? (digite um número)", a),
				strconv.Itoa(a),
				fmt.Sprintf("A raiz quadrada exige %d-x-y >= 0, então x+y <= %d. O maior inteiro é %d.", a, a, a),
				map[string]string{"kind": "domínio-raiz"})
		}
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=\\ln(%d-x-y)\\), qual é o maior valor inteiro de \\(x+y\\) para o qual f está definida? (digite um número)", a),
			strconv.Itoa(a-1),
			fmt.Sprintf("O logaritmo exige %d-x-y > 0, então x+y < %d. O maior inteiro estritamente menor que %d é %d.", a, a, a, a-1),
			map[string]string{"kind": "domínio-log"})
	default:
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(3)
		x := 1 + rand.Intn(4)
		y := 1 + rand.Intn(4)
		ans := a*x*x + b*y*y
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=%dx^{2}+%dy^{2}\\), qual é o valor da curva de nível que passa por \\((%d,%d)\\)? (digite um número)", a, b, x, y),
			strconv.Itoa(ans),
			fmt.Sprintf("O valor de nível é f(%d,%d) = %d(%d)^2+%d(%d)^2 = %d.", x, y, a, x, b, y, ans),
			map[string]string{"kind": "valor-de-nível"})
	}
}

type levelCurvesGen struct{}

func (g *levelCurvesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		r := 2 + rand.Intn(5)
		ans := r * r
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=x^{2}+y^{2}\\), qual valor de nível \\(k\\) dá um círculo de raio %d? (digite um número)", r),
			strconv.Itoa(ans),
			fmt.Sprintf("A curva de nível x^2+y^2=k tem raio sqrt(k), então k = %d^2 = %d.", r, ans),
			map[string]string{"kind": "raio-do-círculo"})
	case 2:
		k := 1 + rand.Intn(9)
		x := k + 2 + rand.Intn(5)
		y2 := x*x - k
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=x^{2}-y^{2}\\), o ponto \\((%d,y)\\) está na curva de nível \\(f=%d\\). Qual é \\(y^{2}\\)? (digite um número)", x, k),
			strconv.Itoa(y2),
			fmt.Sprintf("Substitua x=%d e f=%d: %d - y^2 = %d, então y^2 = %d.", x, k, x*x, k, y2),
			map[string]string{"kind": "hyperbola"})
	default:
		k := 2 + rand.Intn(10)
		x := 1 + rand.Intn(6)
		ans := k - x
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(f(x,y)=x+y\\), o ponto \\((%d,y)\\) está na curva de nível \\(f=%d\\). Qual é \\(y\\)? (digite um número)", x, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua x=%d: %d+y=%d, então y=%d.", x, x, k, ans),
			map[string]string{"kind": "line"})
	}
}

type vectorFunctionGen struct{}

func (g *vectorFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 2 + rand.Intn(4)
		tChoice := rand.Intn(3)
		tName := []string{"0", "\\pi/2", "\\pi"}[tChoice]
		component := rand.Intn(2)
		var ans int
		if component == 0 {
			ans = []int{a, 0, -a}[tChoice]
		} else {
			ans = []int{0, a, 0}[tChoice]
		}
		name := "x"
		if component == 1 {
			name = "y"
		}
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(\\mathbf r(t)=\\langle %d\\cos t,%d\\sin t,4t\\rangle\\), qual é a componente %s em \\(t=%s\\)? (digite um número)", a, a, name, tName),
			strconv.Itoa(ans),
			fmt.Sprintf("Em \\(t=%s\\), a componente %s é %d.", tName, name, ans),
			map[string]string{"kind": "evaluate"})
	case 2:
		a := 2 + rand.Intn(4)
		tChoice := rand.Intn(3)
		tName := []string{"0", "\\pi/2", "\\pi"}[tChoice]
		component := rand.Intn(3)
		var ans int
		switch component {
		case 0:
			ans = []int{0, -a, 0}[tChoice]
		case 1:
			ans = []int{a, 0, -a}[tChoice]
		default:
			ans = 4
		}
		name := []string{"x'", "y'", "z'"}[component]
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(\\mathbf r(t)=\\langle %d\\cos t,%d\\sin t,4t\\rangle\\), qual é \\(%s(t)\\) em \\(t=%s\\)? (digite um número)", a, a, name, tName),
			strconv.Itoa(ans),
			fmt.Sprintf("A derivação fornece a componente indicada e, em \\(t=%s\\), seu valor é %d.", tName, ans),
			map[string]string{"kind": "derivative"})
	default:
		triples := [][2]int{{3, 4}, {6, 8}, {5, 12}, {8, 15}, {9, 12}, {7, 24}, {20, 21}, {9, 40}}
		pair := triples[rand.Intn(len(triples))]
		ans := int(math.Sqrt(float64(pair[0]*pair[0] + pair[1]*pair[1])))
		return calcBridgeProblem(o,
			fmt.Sprintf("Para \\(\\mathbf r(t)=\\langle %d\\cos t,%d\\sin t,%dt\\rangle\\), qual é o módulo da velocidade? (digite um número)", pair[0], pair[0], pair[1]),
			strconv.Itoa(ans),
			fmt.Sprintf("A velocidade tem módulo sqrt(%d^2+%d^2) = %d.", pair[0], pair[1], ans),
			map[string]string{"kind": "speed"})
	}
}
