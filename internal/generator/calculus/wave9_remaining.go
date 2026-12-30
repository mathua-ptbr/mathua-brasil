package calculus

// Wave 9 remaining calculus: eleven Calculus I concepts and six Calculus II
// concepts. Every family is exact, integer-valued and publishes its operands.

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

var w9rPureNumber = regexp.MustCompile(`\\\((-?\d+)\\\)`)
var w9rUnitCoefficient = regexp.MustCompile(`(^|[^0-9])1 ?([xyzuvtr])([^A-Za-z]|$)`)
var w9rUnitParen = regexp.MustCompile(`(^|[^0-9])1\(`)
var w9rSpaces = regexp.MustCompile(`[ \t]+`)

// w9rClean removes rendering defects that a learner should not have to read.
func w9rClean(s string) string {
	s = w9rPureNumber.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "+-", "-")
	s = strings.ReplaceAll(s, "--", "+")
	s = w9rSpaces.ReplaceAllString(s, " ")
	s = w9rUnitCoefficient.ReplaceAllString(s, "${1}${2}${3}")
	s = w9rUnitParen.ReplaceAllString(s, "${1}(")
	return s
}

func registerWave9Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"calc.limit.continuity_composition": "continuity_composition",
		"calc.limit.continuity_inverse":     "continuity_inverse",
		"calc.limit.continuity_extension":   "continuity_extension",
		"calc.deriv.absolute":               "deriv_absolute",
		"calc.deriv.floor":                  "deriv_floor",
		"calc.deriv.sign":                   "deriv_sign",
		"calc.deriv.related_rates_shadow":   "shadow",
		"calc.deriv.related_rates_angle":    "angle",
		"calc.deriv.optimization_distance":  "optimization_distance",
		"calc.deriv.optimization_cylinder":  "optimization_cylinder",
		"calc.integral.floor":               "integral_floor",
		"calc.series.abel_theorem":          "abel_theorem",
		"calc.series.asymptotic":            "asymptotic_series",
		"calc.series.euler_maclaurin":       "euler_maclaurin",
		"calc.series.borel":                 "borel",
		"calc.series.taubian":               "taubian",
		"calc.series.lambert":               "lambert",
	} {
		reg.Register(id, &w9rCalcGen{kind: kind})
	}
}

type w9rCalcGen struct{ kind string }

func (g *w9rCalcGen) Generate(ctx generator.GeneratorContext) (prob generator.Problem) {
	defer func() {
		prob.Question = w9rClean(prob.Question)
		prob.Explanation = w9rClean(prob.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "continuity_composition":
		return w9rContinuityComposition(kp)
	case "continuity_inverse":
		return w9rContinuityInverse(kp)
	case "continuity_extension":
		return w9rContinuityExtension(kp)
	case "deriv_absolute":
		return w9rDerivAbsolute(kp)
	case "deriv_floor":
		return w9rDerivFloor(kp)
	case "deriv_sign":
		return w9rDerivSign(kp)
	case "shadow":
		return w9rShadow(kp)
	case "angle":
		return w9rAngle(kp)
	case "optimization_distance":
		return w9rOptimizationDistance(kp)
	case "optimization_cylinder":
		return w9rOptimizationCylinder(kp)
	case "integral_floor":
		return w9rIntegralFloor(kp)
	case "abel_theorem":
		return w9rAbel(kp)
	case "asymptotic_series":
		return w9rAsymptoticSeries(kp)
	case "euler_maclaurin":
		return w9rEulerMaclaurin(kp)
	case "borel":
		return w9rBorel(kp)
	case "taubian":
		return w9rTaubian(kp)
	case "lambert":
		return w9rLambert(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w9rC(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w9rCI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9rCR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w9rCIPow(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}

func w9rContinuityComposition(kp int) generator.Problem {
	a := w9rCR(-4, 4)
	x0 := w9rCR(-3, 3)
	gx := x0 + a
	f := map[string]string{}
	w9rCI(f, "a", a)
	w9rCI(f, "x0", x0)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(g(x)=x+%d\\) e \\(f(x)=x^2\\), qual é \\(\\lim_{x\\to %d} f(g(x))\\)? (insira um número)", a, x0), strconv.Itoa(gx*gx),
			fmt.Sprintf("O limite interno é \\(g(%d)=%d\\), e \\(f(%d)=%d\\).", x0, gx, gx, gx*gx), f)
	case 2:
		inner := x0*x0 + a
		return w9rC(kp, fmt.Sprintf("Para \\(g(x)=x+%d\\) e \\(f(x)=x^2\\), qual é \\(g(f(%d))\\)? (insira um número)", a, x0), strconv.Itoa(inner),
			fmt.Sprintf("\\(f(%d)=%d\\), então \\(g(%d)=%d+%d=%d\\).", x0, x0*x0, x0*x0, x0*x0, a, inner), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\(g(x)=x+%d\\) e \\(f(x)=x^2\\), quanto é \\(g(%d)\\)? (digite um número)", a, x0), strconv.Itoa(gx),
			fmt.Sprintf("\\(g(%d)=%d\\).", x0, gx), f)
	}
}

func w9rContinuityInverse(kp int) generator.Problem {
	r := w9rCR(-4, 4)
	a := w9rCR(-4, 4)
	y := r*r*r + a
	f := map[string]string{}
	w9rCI(f, "a", a)
	w9rCI(f, "y", y)
	w9rCI(f, "r", r)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=x^3+%d\\), quanto é \\(f^{-1}(%d)\\)? (digite um número)", a, y), strconv.Itoa(r),
			fmt.Sprintf("Resolva \\(x^3+%d=%d\\), então \\(x^3=%d\\) e \\(x=%d\\).", a, y, r*r*r, r), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=x^3+%d\\) e \\(y=%d\\), quanto é \\(f^{-1}(y)+1\\)? (digite um número)", a, y), strconv.Itoa(r+1),
			fmt.Sprintf("O valor inverso é \\(%d\\), então somando 1 obtemos %d.", r, r+1), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=x^3+%d\\), quanto é \\(f'(%d)\\)? (digite um número)", a, r), strconv.Itoa(3*r*r),
			fmt.Sprintf("\\(f'(x)=3x^2\\), então \\(f'(%d)=3(%d)^2=%d\\).", r, r, 3*r*r), f)
	}
}

func w9rContinuityExtension(kp int) generator.Problem {
	a := w9rCR(1, 20)
	f := map[string]string{}
	w9rCI(f, "a", a)
	// A cubic numerator gives a different continuous extension, x^2+ax+a^2,
	// with the same removable factor x-a.
	if rand.Intn(2) == 0 {
		f["family"] = "cubic"
		cube := a * a * a
		switch kp {
		case 1:
			return w9rC(kp, fmt.Sprintf("Para \\(f(x)=(x^3-%d)/(x-%d)\\), quanto é \\(\\lim_{x\\to %d}f(x)\\)? (digite um número)", cube, a, a), strconv.Itoa(3*a*a),
				fmt.Sprintf("Fatore o numerador como \\((x-%d)(x^2+%dx+%d)\\), então o limite é \\(3\\cdot%d^2=%d\\).", a, a, a*a, a, 3*a*a), f)
		case 2:
			return w9rC(kp, fmt.Sprintf("Qual valor em \\(x=%d\\) torna \\(f(x)=(x^3-%d)/(x-%d)\\) contínua? (digite um número)", a, cube, a), strconv.Itoa(3*a*a),
				fmt.Sprintf("O valor da extensão contínua é o limite \\(3\\cdot%d^2=%d\\).", a, 3*a*a), f)
		default:
			value := 3*a*a + 3*a + 1
			return w9rC(kp, fmt.Sprintf("Para \\(f(x)=(x^3-%d)/(x-%d)\\), quanto é \\(f(%d)\\) após preencher a descontinuidade removível? (digite um número)", cube, a, a+1), strconv.Itoa(value),
				fmt.Sprintf("Após cancelar o fator comum a função é \\(x^2+%dx+%d\\), então em \\(x=%d\\) o valor é %d.", a, a*a, a+1, value), f)
		}
	}
	f["family"] = "quadratic"
	square := a * a
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=(x^2-%d)/(x-%d)\\), quanto é \\(\\lim_{x\\to %d}f(x)\\)? (digite um número)", square, a, a), strconv.Itoa(2*a),
			fmt.Sprintf("Fatore o numerador como \\((x-%d)(x+%d)\\), então o limite é \\(2\\cdot%d=%d\\).", a, a, a, 2*a), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Qual valor em \\(x=%d\\) torna \\(f(x)=(x^2-%d)/(x-%d)\\) contínua? (digite um número)", a, square, a), strconv.Itoa(2*a),
			fmt.Sprintf("O valor da extensão contínua é o limite \\(2\\cdot%d=%d\\).", a, 2*a), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=(x^2-%d)/(x-%d)\\), quanto é \\(f(%d)\\) após preencher a descontinuidade removível? (digite um número)", square, a, a+1), strconv.Itoa(2*a+1),
			fmt.Sprintf("Após cancelar o fator comum a função é \\(x+%d\\), então em \\(x=%d\\) o valor é %d.", a, a+1, 2*a+1), f)
	}
}

func w9rDerivAbsolute(kp int) generator.Problem {
	a := w9rCR(-5, 5)
	f := map[string]string{}
	w9rCI(f, "a", a)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=|x-%d|\\), quanto é a derivada à esquerda em \\(x=%d\\)? (digite um número)", a, a), "-1",
			"À esquerda do bico o valor absoluto é o negativo do seu argumento linear, então sua derivada é -1.", f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=|x-%d|\\), quanto é a derivada à direita em \\(x=%d\\)? (digite um número)", a, a), "1",
			"À direita do bico o valor absoluto é o seu argumento linear, então sua derivada é 1.", f)
	default:
		return w9rC(kp, fmt.Sprintf("\\(f(x)=|x-%d|\\) é diferenciável em \\(x=%d\\)? Digite 1 para sim e 0 para não.", a, a), "0",
			"As derivadas à esquerda e à direita são diferentes, então a função não é diferenciável no bico.", f)
	}
}

func w9rDerivFloor(kp int) generator.Problem {
	a := w9rCR(-5, 5)
	f := map[string]string{}
	w9rCI(f, "a", a)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=\\lfloor x\\rfloor\\), quanto é \\(f'(x)\\) no intervalo \\((%d,%d)\\)? (digite um número)", a, a+1), "0",
			"A função piso é constante entre inteiros consecutivos.", f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=\\lfloor x\\rfloor\\), quanto é \\(f(%d)\\)? (digite um número)", a), strconv.Itoa(a),
			fmt.Sprintf("Como %d é um inteiro, \\(\\lfloor %d\\rfloor=%d\\).", a, a, a), f)
	default:
		return w9rC(kp, fmt.Sprintf("\\(f(x)=\\lfloor x\\rfloor\\) é diferenciável em \\(x=%d\\)? Digite 1 para sim e 0 para não.", a), "0",
			"A função piso tem uma descontinuidade de salto em todo inteiro, então não é diferenciável nesses pontos.", f)
	}
}

func w9rDerivSign(kp int) generator.Problem {
	a := w9rCR(-5, 5)
	f := map[string]string{}
	w9rCI(f, "a", a)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=\\operatorname{sgn}(x-%d)\\), quanto é \\(f'(x)\\) para \\(x>%d\\)? (digite um número)", a, a), "0",
			"A função sinal é constante em cada lado do salto.", f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=\\operatorname{sgn}(x-%d)\\), quanto é \\(f(%d)\\)? (digite um número)", a, a+1), "1",
			"À direita do salto o sinal é 1.", f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\(g(x)=(x-%d)\\operatorname{sgn}(x-%d)=|x-%d|\\), qual é \\(g'(x)\\) para \\(x>%d\\)? (insira um número)", a, a, a, a), "1",
			"No lado direito o sinal é 1, então a derivada do produto é 1.", f)
	}
}

func w9rShadow(kp int) generator.Problem {
	h := w9rCR(2, 4)
	H := 3 * h
	x := 2 * w9rCR(2, 8)
	rate := 2 * w9rCR(1, 5)
	f := map[string]string{}
	for key, v := range map[string]int{"h": h, "H": H, "x": x, "rate": rate} {
		w9rCI(f, key, v)
	}
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Uma pessoa com %d unidades de altura se afasta de um poste de %d unidades a %d unidades por segundo. Com que velocidade o comprimento da sombra está aumentando? (insira um número)", h, H, rate), strconv.Itoa(h*rate/(H-h)),
			fmt.Sprintf("A taxa da sombra é \\(h\\,dx/dt/(H-h)=%d\\cdot%d/%d=%d\\).", h, rate, H-h, h*rate/(H-h)), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Com uma pessoa de %d unidades de altura e um poste de %d unidades de altura, a pessoa está a %d unidades do poste. Qual é o comprimento da sombra? (insira um número)", h, H, x), strconv.Itoa(h*x/(H-h)),
			fmt.Sprintf("Triângulos semelhantes dão \\(s=hx/(H-h)=%d\\cdot%d/%d=%d\\).", h, x, H-h, h*x/(H-h)), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para uma pessoa de %d unidades de altura e um poste de %d unidades de altura, com a pessoa a %d unidades do poste, qual é a distância da pessoa até a ponta da sombra? (insira um número)", h, H, x), strconv.Itoa(3*x/2),
			fmt.Sprintf("O comprimento da sombra é %d, então a ponta está a \\(%d+%d=%d\\) unidades da pessoa.", x/2, x, x/2, 3*x/2), f)
	}
}

func w9rAngle(kp int) generator.Problem {
	h := w9rCR(2, 8)
	x := w9rCR(3, 10)
	rate := w9rCR(1, 5)
	f := map[string]string{}
	w9rCI(f, "h", h)
	w9rCI(f, "x", x)
	w9rCI(f, "rate", rate)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Um observador está a %d unidades de uma torre de %d unidades de altura. Quanto é \\(x+h\\)? (insira um número)", x, h), strconv.Itoa(x+h),
			fmt.Sprintf("\\(x+h=%d+%d=%d\\).", x, h, x+h), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Um observador está a %d unidades de uma torre de %d unidades de altura. Quanto é \\(x^2+h^2\\)? (insira um número)", x, h), strconv.Itoa(x*x+h*h),
			fmt.Sprintf("\\(%d^2+%d^2=%d\\).", x, h, x*x+h*h), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para a mesma geometria com \\(dx/dt=%d\\), qual é o numerador da taxa do ângulo \\(|d\\theta/dt|\\) antes de dividir por \\(x^2+h^2\\)? (insira um número)", rate), strconv.Itoa(h*rate),
			fmt.Sprintf("\\(|d\\theta/dt|=h\\,dx/dt/(x^2+h^2)\\), então o numerador é \\(%d\\cdot%d=%d\\).", h, rate, h*rate), f)
	}
}

func w9rOptimizationDistance(kp int) generator.Problem {
	// The nearest point on y=x is the projection ((p+q)/2, (p+q)/2). Choosing
	// p and q with the same parity keeps that coordinate whole.
	p := w9rCR(1, 20)
	q := w9rCR(0, 20)
	if (p+q)%2 != 0 {
		q++
	}
	x0 := (p + q) / 2
	f := map[string]string{}
	w9rCI(f, "p", p)
	w9rCI(f, "q", q)
	w9rCI(f, "x0", x0)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Qual é a coordenada x do ponto sobre \\(y=x\\) mais próximo de \\((%d,%d)\\)? (insira um número)", p, q), strconv.Itoa(x0),
			fmt.Sprintf("Minimize \\((x-%d)^2+(x-%d)^2\\). A derivada dá \\(x=(%d+%d)/2=%d\\).", p, q, p, q, x0), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\((%d,%d)\\), qual é a distância quadrada mínima até a reta \\(y=x\\)? (insira um número)", p, q), strconv.Itoa((p-q)*(p-q)/2),
			fmt.Sprintf("Em \\(x=%d\\), a distância quadrada é \\((%d-%d)^2/2=%d\\).", x0, p, q, (p-q)*(p-q)/2), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\((%d,%d)\\) e a reta \\(y=x\\), quanto é \\(x+y\\) no ponto mais próximo? (insira um número)", p, q), strconv.Itoa(p+q),
			fmt.Sprintf("O ponto mais próximo é \\((%d,%d)\\), então \\(x+y=%d+%d=%d\\).", x0, x0, x0, x0, p+q), f)
	}
}

func w9rOptimizationCylinder(kp int) generator.Problem {
	r := w9rCR(1, 15)
	// A closed cylinder minimises surface area at h = 2r; removing the lid
	// changes the optimum to h = r and the volume to pi r^3.
	kind := "closed"
	h := 2 * r
	volume := 2 * r * r * r
	if rand.Intn(2) == 0 {
		kind = "sem tampa"
		h = r
		volume = r * r * r
	}
	f := map[string]string{}
	w9rCI(f, "r", r)
	w9rCI(f, "h", h)
	w9rCI(f, "volume", volume)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Um cilindro %s com volume \\(%d\\pi\\) é projetado para minimizar a área de superfície. Qual é o seu raio? (insira um número)", kind, volume), strconv.Itoa(r),
			fmt.Sprintf("A condição ótima é \\(h=%s\\) com \\(V=%s\\pi=%d\\pi\\), então \\(r=%d\\).", cylinderHeightRule(kind), cylinderVolumeTerm(volume/(r*r*r)), volume, r), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para o cilindro %s ótimo com raio %d, qual é a sua altura? (insira um número)", kind, r), strconv.Itoa(h),
			fmt.Sprintf("A área de superfície é minimizada quando \\(h=%s\\), então \\(h=%d\\).", cylinderHeightRule(kind), h), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para o cilindro %s ótimo com raio %d, quanto é \\(V/\\pi\\)? (insira um número)", kind, r), strconv.Itoa(volume),
			fmt.Sprintf("\\(V/\\pi=%s=%d\\).", cylinderVolumeTerm(volume/(r*r*r)), volume), f)
	}
}

// cylinderVolumeTerm renders the volume-to-pi ratio of an optimal cylinder:
// 2r^3 for a closed can and r^3 when the top is open.
func cylinderVolumeTerm(mult int) string {
	if mult == 1 {
		return "r^3"
	}
	return fmt.Sprintf("%d r^3", mult)
}

// cylinderHeightRule names the height-to-radius ratio at the optimal cylinder,
// which is 2 for a closed can and 1 when the top is open.
func cylinderHeightRule(kind string) string {
	if kind == "open-topped" {
		return "r"
	}
	return "2r"
}

func w9rIntegralFloor(kp int) generator.Problem {
	n := w9rCR(2, 20)
	a := w9rCR(0, 12)
	sum := a*n + n*(n-1)/2
	f := map[string]string{}
	w9rCI(f, "n", n)
	w9rCI(f, "a", a)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Quanto é \\(\\int_%d^{%d}\\lfloor x\\rfloor\\,dx\\)? (insira um número)", a, a+n), strconv.Itoa(sum),
			fmt.Sprintf("A integral é \\(%d+%d+\\cdots+(%d)=%d\\).", a, a+1, a+n-1, sum), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Quanto é \\(\\sum_{k=%d}^{%d}\\lfloor k\\rfloor\\)? (insira um número)", a, a+n-1), strconv.Itoa(sum),
			fmt.Sprintf("A soma é \\(%d+%d+\\cdots+(%d)=%d\\).", a, a+1, a+n-1, sum), f)
	default:
		if n-1 == 1 {
			return w9rC(kp, fmt.Sprintf("Quantas descontinuidades de salto \\(\\lfloor x\\rfloor\\) tem em \\((%d,%d)\\)? (insira um número)", a, a+n), strconv.Itoa(n-1),
				fmt.Sprintf("A função piso salta uma vez, no único inteiro estritamente entre %d e %d.", a, a+n), f)
		}
		return w9rC(kp, fmt.Sprintf("Quantas descontinuidades de salto \\(\\lfloor x\\rfloor\\) tem em \\((%d,%d)\\)? (insira um número)", a, a+n), strconv.Itoa(n-1),
			fmt.Sprintf("A função piso salta em cada inteiro estritamente entre %d e %d, então há %d saltos.", a, a+n, n-1), f)
	}
}

func w9rAbel(kp int) generator.Problem {
	k := w9rCR(2, 15)
	f := map[string]string{}
	w9rCI(f, "k", k)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(\\sum (1/%d)^n x^n\\), qual é o denominador da soma de fronteira de Abel em \\(x=%d\\)? (insira um número)", k, k), strconv.Itoa(k-1),
			fmt.Sprintf("A soma de fronteira é \\(1/(1-1/%d)=%d/%d\\), cujo denominador é %d.", k, k, k-1, k-1), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(\\sum (1/%d)^n x^n\\), qual é o numerador da soma de fronteira de Abel em \\(x=%d\\)? (insira um número)", k, k), strconv.Itoa(k),
			fmt.Sprintf("A soma na fronteira é \\(%d/%d\\), então o numerador é %d.", k, k-1, k), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para a série de potências \\(\\sum (1/%d)^n x^n\\), qual é a sua soma em \\(x=%d/2\\)? (insira um número)", k, k), "2",
			fmt.Sprintf("A razão é \\(1/2\\), então a soma é \\(1/(1-1/2)=2\\)."), f)
	}
}

func w9rAsymptoticSeries(kp int) generator.Problem {
	n := w9rCR(2, 8)
	c := w9rCR(1, 5)
	f := map[string]string{}
	w9rCI(f, "n", n)
	w9rCI(f, "c", c)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Uma série assintótica começa com \\(%d-%d!/x+\\cdots\\). Qual é o seu coeficiente líder? (insira um número)", c, c), strconv.Itoa(c),
			fmt.Sprintf("Quando \\(x\\to\\infty\\), o termo constante %d domina.", c), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Uma série assintótica é truncada após %d termos fatoriais. Incluindo a constante líder, quantos termos são mantidos? (insira um número)", n), strconv.Itoa(n+1),
			fmt.Sprintf("Há %d termos fatoriais mais o termo constante, então %d termos.", n, n+1), f)
	default:
		return w9rC(kp, fmt.Sprintf("Se a série assintótica é truncada após %d termos fatoriais, qual é a ordem do primeiro termo omitido em potências de \\(1/x\\)? (insira um número)", n), strconv.Itoa(n+1),
			fmt.Sprintf("O primeiro termo omitido é proporcional a \\(x^{-(%d)}\\).", n+1), f)
	}
}

func w9rEulerMaclaurin(kp int) generator.Problem {
	n := w9rCR(2, 12)
	f := map[string]string{}
	w9rCI(f, "n", n)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=2x\\) e \\(n=%d\\), qual é a correção de extremidade de Euler-Maclaurin \\((f(1)+f(n))/2\\)? (insira um número)", n), strconv.Itoa(n+1),
			fmt.Sprintf("A correção é \\((2+2n)/2=n+1=%d\\).", n+1), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=2x\\) e \\(n=%d\\), qual é \\(\\sum_{k=1}^n f(k)-\\int_1^n f(x)\\,dx\\)? (insira um número)", n), strconv.Itoa(n+1),
			fmt.Sprintf("A soma é \\(n(n+1)\\) e a integral é \\(n^2-1\\); a diferença é \\(n+1=%d\\).", n+1), f)
	default:
		return w9rC(kp, fmt.Sprintf("Para \\(f(x)=2x\\) e \\(n=%d\\), qual é \\(\\int_1^n 2x\\,dx\\)? (insira um número)", n), strconv.Itoa(n*n-1),
			fmt.Sprintf("\\(\\int_1^n 2x\\,dx=n^2-1=%d\\).", n*n-1), f)
	}
}

func w9rBorel(kp int) generator.Problem {
	n := w9rCR(2, 6)
	k := w9rCR(2, 12)
	f := map[string]string{}
	w9rCI(f, "n", n)
	w9rCI(f, "k", k)
	switch kp {
	case 1:
		fact := 1
		for i := 2; i <= n; i++ {
			fact *= i
		}
		return w9rC(kp, fmt.Sprintf("Qual é o coeficiente \\(n!\\) para \\(n=%d\\) na transformada de Borel de \\(\\sum n!x^n\\)? (insira um número)", n), strconv.Itoa(fact),
			fmt.Sprintf("\\(%d!=%d\\).", n, fact), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(\\sum n!x^n\\), a soma de Borel em \\(x=1/%d\\) tem denominador \\(%d-1\\). Qual é esse denominador? (insira um número)", k, k), strconv.Itoa(k-1),
			fmt.Sprintf("O denominador é \\(%d-1=%d\\).", k, k-1), f)
	default:
		return w9rC(kp, fmt.Sprintf("A série de potências \\(\\sum n!x^n\\) converge em \\(x=1/%d\\)? Insira 1 para sim e 0 para não.", k), "0",
			"Os coeficientes fatoriais crescem mais rápido que qualquer potência fixa, então o raio de convergência é zero.", f)
	}
}

func w9rTaubian(kp int) generator.Problem {
	c := w9rCR(1, 9)
	n := w9rCR(2, 9)
	p := 1 + rand.Intn(2)
	f := map[string]string{}
	w9rCI(f, "c", c)
	w9rCI(f, "n", n)
	w9rCI(f, "p", p)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Para \\(a_n=%d/%d\\), qual é \\(n a_n\\)? (insira um número)", c, n), strconv.Itoa(c),
			fmt.Sprintf("\\(n a_n=%d\\).", c), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Para \\(a_n=%d/%d\\), \\(n a_n\\to0\\) quando \\(n\\to\\infty\\)? Insira 1 para sim e 0 para não.", c, n), "0",
			fmt.Sprintf("\\(n a_n=%d\\), que não tende a zero.", c), f)
	default:
		code := 0
		if p == 2 {
			code = 1
		}
		return w9rC(kp, fmt.Sprintf("Para \\(a_n=%d/n^%d\\), \\(\\sum a_n\\) converge? Insira 1 para sim e 0 para não.", c, p), strconv.Itoa(code),
			fmt.Sprintf("A série é um múltiplo constante da p-série com p=%d, então ela converge exatamente quando p>1.", p), f)
	}
}

func w9rLambert(kp int) generator.Problem {
	n := w9rCR(2, 12)
	tau, sigma, sigma2 := 0, 0, 0
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			tau++
			sigma += d
			sigma2 += d * d
		}
	}
	f := map[string]string{}
	w9rCI(f, "n", n)
	switch kp {
	case 1:
		return w9rC(kp, fmt.Sprintf("Na série de Lambert com \\(a_k=1\\), qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", n), strconv.Itoa(tau),
			fmt.Sprintf("O coeficiente é o número de divisores de %d, que é %d.", n, tau), f)
	case 2:
		return w9rC(kp, fmt.Sprintf("Na série de Lambert com \\(a_k=k\\), qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", n), strconv.Itoa(sigma),
			fmt.Sprintf("O coeficiente é a soma dos divisores de %d, que é %d.", n, sigma), f)
	default:
		return w9rC(kp, fmt.Sprintf("Na série de Lambert com \\(a_k=k^2\\), qual é o coeficiente de \\(x^{%d}\\)? (insira um número)", n), strconv.Itoa(sigma2),
			fmt.Sprintf("O coeficiente é a soma dos quadrados dos divisores de %d, que é %d.", n, sigma2), f)
	}
}
