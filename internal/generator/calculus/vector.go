package calculus

// The vector-calculus theorems and the coordinate changes that make the multiple integrals of
// multivariable.go computable.
//
// These are the concepts that connect an integral over a region to an integral over its boundary
// (Green's theorem), and the two differential operators that decide whether a field is a gradient
// (curl and divergence). Every answer is an exact integer by construction, and every generator
// offers at least three distinct question texts at difficulty 0.3, because the practice feed asks
// for three questions at a time and the bank test gates on the smallest of the difficulties it
// sweeps rather than on the average.
import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"unicode"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerVector(reg *generator.Registry) {
	reg.Register("calc.vec.curl", &curlGen{})
	reg.Register("calc.vec.divergence", &divergenceGen{})
	reg.Register("calc.vec.conservative_test", &conservativeTestGen{})
	reg.Register("calc.vec.greens_theorem", &greensTheoremGen{})
	reg.Register("calc.multi.transform_jacobian", &transformJacobianGen{})
	reg.Register("calc.multi.double_integral_region", &doubleIntegralRegionGen{})
	reg.Register("calc.multi.saddle_test", &saddleTestGen{})
	reg.Register("calc.multi.lagrange", &lagrangeGen{})
}

func containsWord(s, word string) bool {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.'
	})
	for _, f := range fields {
		if f == word {
			return true
		}
	}
	return false
}

// small returns a random int in [lo, hi], and never panics when hi < lo.
func small(lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return lo + rand.Intn(hi-lo+1)
}

// curlGen asks for the scalar curl of a linear field, which is the constant dQ/dx - dP/dy.
type curlGen struct{}

func (g *curlGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, curlVal int
	var q, ex string
	for {
		maxBound := 6 + tier*4
		a = small(1, maxBound)
		b = small(1, maxBound)
		if tier > 0 && rand.Intn(2) == 0 {
			a = -a
		}
		if tier > 0 && rand.Intn(2) == 0 {
			b = -b
		}
		curlVal = b - a
		ansStr := strconv.Itoa(curlVal)
		q = fmt.Sprintf("Para o campo \\(\\mathbf{F} = (%dy,\\ %dx)\\), encontre o rotacional escalar \\(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y}\\).", a, b)
		if curlVal == a || curlVal == -a || curlVal == b || curlVal == -b || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("O rotacional escalar de um campo vetorial plano \\(\\mathbf{F} = (P, Q)\\) é definido como \\(\\operatorname{curl} \\mathbf{F} = \\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y}\\). Calcule as derivadas parciais das funções componentes \\(P(x,y) = %dy\\) e \\(Q(x,y) = %dx\\), obtendo \\(\\frac{\\partial P}{\\partial y} = %d\\) e \\(\\frac{\\partial Q}{\\partial x} = %d\\). Substitua na definição do rotacional para calcular \\(\\operatorname{curl} \\mathbf{F} = %d - (%d) = %d\\).",
			a, b, a, b, b, a, curlVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(curlVal),
		Explanation: ex,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"curl":   strconv.Itoa(curlVal),
			"answer": strconv.Itoa(curlVal),
		},
	}
}

// divergenceGen asks for the divergence of a linear field, which is a + b.
type divergenceGen struct{}

func (g *divergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, divVal int
	var q, ex string
	for {
		maxBound := 3 + tier*3
		a = small(1, maxBound)
		b = small(1, maxBound)
		if tier > 0 && rand.Intn(2) == 0 {
			a = -a
		}
		if tier > 0 && rand.Intn(2) == 0 {
			b = -b
		}
		divVal = a + b
		ansStr := strconv.Itoa(divVal)
		q = fmt.Sprintf("Para o campo \\(\\mathbf{F} = (%dx,\\ %dy)\\), encontre o divergente \\(\\frac{\\partial P}{\\partial x} + \\frac{\\partial Q}{\\partial y}\\).", a, b)
		if divVal == a || divVal == -a || divVal == b || divVal == -b || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("O divergente de um campo vetorial plano \\(\\mathbf{F} = (P, Q)\\) mede a densidade de fluxo líquido para fora: \\(\\operatorname{div} \\mathbf{F} = \\nabla \\cdot \\mathbf{F} = \\frac{\\partial P}{\\partial x} + \\frac{\\partial Q}{\\partial y}\\). Calcule as derivadas parciais das componentes \\(P(x,y) = %dx\\) e \\(Q(x,y) = %dy\\), obtendo \\(\\frac{\\partial P}{\\partial x} = %d\\) e \\(\\frac{\\partial Q}{\\partial y} = %d\\). Some as derivadas diagonais para obter \\(\\operatorname{div} \\mathbf{F} = %d + (%d) = %d\\).",
			a, b, a, b, a, b, divVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(divVal),
		Explanation: ex,
		Facts: map[string]string{
			"a":          strconv.Itoa(a),
			"b":          strconv.Itoa(b),
			"divergence": strconv.Itoa(divVal),
			"answer":     strconv.Itoa(divVal),
		},
	}
}

// conservativeTestGen asks for the cross-partial difference, which is zero exactly for a gradient.
type conservativeTestGen struct{}

func (g *conservativeTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var b, c, diffVal int
	var q, ex string
	for {
		maxBound := 6 + tier*4
		b = small(1, maxBound)
		c = small(1, maxBound)
		if tier > 0 && rand.Intn(2) == 0 {
			b = -b
		}
		if tier > 0 && rand.Intn(2) == 0 {
			c = -c
		}
		diffVal = c - b
		ansStr := strconv.Itoa(diffVal)
		q = fmt.Sprintf("Para \\(\\mathbf{F} = (2x %+dy,\\ %dx + 5y)\\), calcule \\(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y}\\). Um valor igual a zero significa que o campo é conservativo.", b, c)
		if diffVal == b || diffVal == -b || diffVal == c || diffVal == -c || diffVal == 2 || diffVal == 5 || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("Um campo continuamente diferenciável \\(\\mathbf{F} = (P, Q)\\) em um domínio simplesmente conexo é conservativo se, e somente se, \\(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y} = 0\\). Derive as componentes \\(P = 2x %+dy\\) em relação a y e \\(Q = %dx + 5y\\) em relação a x: \\(\\frac{\\partial P}{\\partial y} = %d\\) e \\(\\frac{\\partial Q}{\\partial x} = %d\\). Calcule a diferença das derivadas cruzadas \\(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y} = %d - (%d) = %d\\).",
			b, c, b, c, c, b, diffVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(diffVal),
		Explanation: ex,
		Facts: map[string]string{
			"b":          strconv.Itoa(b),
			"c":          strconv.Itoa(c),
			"difference": strconv.Itoa(diffVal),
			"answer":     strconv.Itoa(diffVal),
		},
	}
}

// greensTheoremGen uses Green's theorem to turn a boundary integral into an area, which for a
// rectangle is the product of the sides.
type greensTheoremGen struct{}

func (g *greensTheoremGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, areaVal int
	var q, ex string
	for {
		maxBound := 3 + tier*3
		a = small(2, maxBound)
		b = small(2, maxBound+1)
		areaVal = a * b
		ansStr := strconv.Itoa(areaVal)
		q = fmt.Sprintf("Use o Teorema de Green para calcular \\(\\oint_C x\\,dy\\) no sentido anti-horário ao longo do retângulo com vértices \\((0,0)\\), \\((%d,0)\\), \\((%d,%d)\\) e \\((0,%d)\\).", a, a, b, b)
		if areaVal == a || areaVal == b || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("Pelo Teorema de Green no plano, \\(\\oint_C P\\,dx + Q\\,dy = \\iint_R \\left(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y}\\right)\\,dA\\). Com \\(P = 0\\) e \\(Q = x\\), o integrando é \\(\\frac{\\partial Q}{\\partial x} - \\frac{\\partial P}{\\partial y} = 1 - 0 = 1\\), reduzindo a circulação na fronteira à área delimitada \\(\\iint_R 1\\,dA\\). Calcule a área do retângulo com largura %d e altura %d para obter \\(%d \\times %d = %d\\).",
			a, b, a, b, areaVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(areaVal),
		Explanation: ex,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"area":   strconv.Itoa(areaVal),
			"answer": strconv.Itoa(areaVal),
		},
	}
}

// transformJacobianGen asks for the determinant of a linear change of variables, which is ad - bc.
type transformJacobianGen struct{}

func (g *transformJacobianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, c, d, det int
	var q, ex string
	for {
		maxBound := 5 + tier*3
		a = small(1, maxBound)
		b = small(1, maxBound)
		c = small(1, maxBound)
		d = small(1, maxBound)
		det = a*d - b*c
		if det == 0 {
			continue
		}
		ansStr := strconv.Itoa(det)
		q = fmt.Sprintf("Para a mudança de variáveis \\(x = %du + %dv,\\ y = %du + %dv\\), encontre \\(\\frac{\\partial(x,y)}{\\partial(u,v)}\\).", a, b, c, d)
		if det == a || det == -a || det == b || det == -b || det == c || det == -c || det == d || det == -d || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("O determinante jacobiano da transformação \\((u, v) \\mapsto (x, y)\\) é dado por \\(\\frac{\\partial(x,y)}{\\partial(u,v)} = \\det \\begin{pmatrix} x_u & x_v \\\\ y_u & y_v \\end{pmatrix} = x_u y_v - x_v y_u\\). Calcule as derivadas parciais de \\(x = %du + %dv\\) e \\(y = %du + %dv\\), obtendo as entradas da matriz \\(x_u = %d\\), \\(x_v = %d\\), \\(y_u = %d\\) e \\(y_v = %d\\). Calcule o determinante \\((%d)(%d) - (%d)(%d) = %d - %d = %d\\).",
			a, b, c, d, a, b, c, d, a, d, b, c, a*d, b*c, det)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(det),
		Explanation: ex,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"d":      strconv.Itoa(d),
			"det":    strconv.Itoa(det),
			"answer": strconv.Itoa(det),
		},
	}
}

// doubleIntegralRegionGen integrates 1 over a triangle whose area is a^2/2, with a even so the
// answer is whole.
type doubleIntegralRegionGen struct{}

func (g *doubleIntegralRegionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, areaVal int
	var q, ex string
	for {
		maxBound := 7 + tier*4
		k := small(2, maxBound)
		a = 2 * k
		areaVal = a * a / 2
		ansStr := strconv.Itoa(areaVal)
		q = fmt.Sprintf("Calcule \\(\\iint_R 1\\,dA\\) onde R é o triângulo \\(0 \\le y \\le x \\le %d\\).", a)
		if areaVal == a || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("Monte a integral iterada sobre a região triangular \\(R\\): \\(\\iint_R 1\\,dA = \\int_0^{%d} \\int_0^x 1\\,dy\\,dx\\). Calcule a integral interna \\(\\int_0^x 1\\,dy = [y]_0^x = x\\), reduzindo o problema a \\(\\int_0^{%d} x\\,dx\\). Integre em relação a x: \\(\\left[\\frac{x^2}{2}\\right]_0^{%d} = \\frac{(%d)^2}{2} = \\frac{%d}{2} = %d\\).",
			a, a, a, a, a*a, areaVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(areaVal),
		Explanation: ex,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"area":   strconv.Itoa(areaVal),
			"answer": strconv.Itoa(areaVal),
		},
	}
}

// saddleTestGen asks for the second-derivative discriminant of f = a x^2 + b y^2 at its critical
// point, which is 4ab.
type saddleTestGen struct{}

func (g *saddleTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, discVal int
	var q, ex string
	for {
		maxBound := 5 + tier*3
		a = small(1, maxBound)
		b = small(1, maxBound)
		if tier > 0 && rand.Intn(2) == 0 {
			b = -b
		}
		discVal = 4 * a * b
		ansStr := strconv.Itoa(discVal)
		q = fmt.Sprintf("Para \\(f(x,y) = %dx^2 %+dy^2\\), calcule o discriminante \\(D = f_{xx}f_{yy} - (f_{xy})^2\\) na origem.", a, b)
		if discVal == a || discVal == -a || discVal == b || discVal == -b || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("O discriminante no Teste da Segunda Derivada é dado por \\(D = f_{xx} f_{yy} - (f_{xy})^2\\). Calcule as derivadas parciais de segunda ordem para \\(f(x,y) = %dx^2 %+dy^2\\): \\(f_{xx} = %d\\), \\(f_{yy} = %d\\) e \\(f_{xy} = 0\\). Calcule o produto do discriminante na origem: \\(D = (%d)(%d) - (0)^2 = %d\\).",
			a, b, 2*a, 2*b, 2*a, 2*b, discVal)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(discVal),
		Explanation: ex,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"D":      strconv.Itoa(discVal),
			"answer": strconv.Itoa(discVal),
		},
	}
}

// lagrangeGen generates constrained optimization problems with Lagrange multipliers.
type lagrangeGen struct{}

func (g *lagrangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; attempt < 100; attempt++ {
		mode := rand.Intn(4)
		switch mode {
		case 0:
			// Quadratic form f(x, y) = a x^2 + b y^2 on circle x^2 + y^2 = R^2 with a > b > 0
			b := rand.Intn(4) + 2
			a := b + rand.Intn(5) + 2
			r := rand.Intn(3) + 2 + tier
			r2 := r * r
			maxVal := a * r2
			ansStr := strconv.Itoa(maxVal)
			q := fmt.Sprintf("Use multiplicadores de Lagrange para encontrar o valor máximo de \\(f(x, y) = %d x^2 + %d y^2\\) sobre a circunferência \\(x^2 + y^2 = %d\\).", a, b, r2)
			if containsWord(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("As equações dos multiplicadores de Lagrange \\(\\nabla f = \\lambda \\nabla g\\) para a restrição \\(g(x,y) = x^2 + y^2 = %d\\) são \\(2(%d)x = 2\\lambda x\\) e \\(2(%d)y = 2\\lambda y\\). Como \\(%d \\neq %d\\), ou \\(y = 0\\) com \\(x = \\pm %d\\), dando \\(f = %d(%d) = %d\\), ou \\(x = 0\\) com \\(y = \\pm %d\\), dando \\(f = %d(%d) = %d\\). O valor máximo é %d.",
				r2, a, b, a, b, r, a, r2, maxVal, r, b, r2, b*r2, maxVal)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":       strconv.Itoa(a),
					"b":       strconv.Itoa(b),
					"r2":      strconv.Itoa(r2),
					"maximum": ansStr,
					"answer":  ansStr,
				},
			}
		case 1:
			// Linear function f(x, y) = a x + b y on circle x^2 + y^2 = R^2 using Pythagorean triples
			type pyth struct{ a, b, c int }
			triples := []pyth{
				{3, 4, 5},
				{4, 3, 5},
				{5, 12, 13},
				{12, 5, 13},
				{8, 15, 17},
			}
			pt := triples[rand.Intn(len(triples))]
			r := rand.Intn(4) + 2
			r2 := r * r
			maxVal := r * pt.c
			ansStr := strconv.Itoa(maxVal)
			q := fmt.Sprintf("Use multiplicadores de Lagrange para encontrar o valor máximo de \\(f(x, y) = %d x + %d y\\) sujeito a \\(x^2 + y^2 = %d\\).", pt.a, pt.b, r2)
			if containsWord(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("A condição de Lagrange \\(\\nabla f = \\lambda \\nabla g\\) fornece \\(%d = 2\\lambda x\\) e \\(%d = 2\\lambda y\\), então \\((x, y)\\) é paralelo a \\((%d, %d)\\). Normalizado para o raio \\(R = %d\\), o ponto ótimo é \\((x, y) = \\frac{%d}{%d}(%d, %d)\\). Calculando \\(f\\), obtém-se o valor máximo \\(R \\sqrt{%d^2 + %d^2} = %d \\times %d = %d\\).",
				pt.a, pt.b, pt.a, pt.b, r, r, pt.c, pt.a, pt.b, pt.a, pt.b, r, pt.c, maxVal)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":       strconv.Itoa(pt.a),
					"b":       strconv.Itoa(pt.b),
					"r2":      strconv.Itoa(r2),
					"maximum": ansStr,
					"answer":  ansStr,
				},
			}
		case 2:
			// Scaled product f(x, y) = c xy subject to x + y = s
			c := rand.Intn(4) + 2
			maxBound := 6 + tier*4
			k := small(3, maxBound)
			s := 2 * k
			halfS := s / 2
			maxVal := c * halfS * halfS
			ansStr := strconv.Itoa(maxVal)
			q := fmt.Sprintf("Use multiplicadores de Lagrange para encontrar o maior valor de \\(%d xy\\) sujeito a \\(x + y = %d\\) com \\(x, y > 0\\).", c, s)
			if containsWord(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("O sistema de Lagrange \\(\\nabla f = \\lambda \\nabla g\\) para \\(f(x,y) = %d xy\\) e \\(g(x,y) = x + y = %d\\) fornece \\(%d y = \\lambda\\) e \\(%d x = \\lambda\\), resultando em \\(x = y\\). Substituindo na restrição, obtém-se \\(2x = %d\\), logo \\(x = y = %d\\). O valor máximo é \\(%d(%d)(%d) = %d\\).",
				c, s, c, c, s, halfS, c, halfS, halfS, maxVal)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"c":       strconv.Itoa(c),
					"s":       strconv.Itoa(s),
					"maximum": ansStr,
					"answer":  ansStr,
				},
			}
		default:
			// Product under fixed sum x + y = s
			maxBound := 8 + tier*5
			k := small(3, maxBound)
			s := 2 * k
			halfS := s / 2
			maxVal := halfS * halfS
			ansStr := strconv.Itoa(maxVal)
			q := fmt.Sprintf("Use multiplicadores de Lagrange para encontrar o maior valor de \\(xy\\) sujeito a \\(x + y = %d\\) com \\(x, y > 0\\).", s)
			if maxVal == s || containsWord(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("Formule a condição de Lagrange \\(\\nabla f = \\lambda \\nabla g\\) para o objetivo \\(f(x,y) = xy\\) e a restrição \\(g(x,y) = x + y = %d\\), obtendo o sistema \\(y = \\lambda\\) e \\(x = \\lambda\\). Igualando as componentes, obtém-se \\(x = y\\); substitua na restrição para obter \\(2x = %d\\), logo \\(x = y = %d\\). Calcule o produto máximo: \\(f(%d, %d) = %d \\times %d = %d\\).",
				s, s, halfS, halfS, halfS, halfS, halfS, maxVal)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"s":       strconv.Itoa(s),
					"maximum": ansStr,
					"answer":  ansStr,
				},
			}
		}
	}
	return generator.Problem{
		Question:    "Use multiplicadores de Lagrange para encontrar o maior valor de \\(xy\\) sujeito a \\(x + y = 10\\) com \\(x, y > 0\\).",
		Answer:      "25",
		Explanation: "Fazendo x = y = 5, obtém-se xy = 25.",
		Facts: map[string]string{
			"s":       "10",
			"maximum": "25",
			"answer":  "25",
		},
	}
}
