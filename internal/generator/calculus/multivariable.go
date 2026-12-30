package calculus

// The multivariable and vector-calculus block.
//
// `calculus.advanced` already holds the multivariable *derivatives* -- partials, the gradient, the
// Jacobian, Clairaut -- so what the domain was missing is what you integrate over a region or along
// a curve: multiple integrals, the arc length of a parametrised curve, curvature, line integrals,
// and the Jacobian evaluated as a change of measure. Those are the concepts a third calculus course
// is built from, and their absence is why a hundred of the domain's concepts have no course path.
//
// Every concept here is `numeric` and every answer is an exact integer by construction: the
// parameters are chosen so that the curvature, the arc length, the Jacobian determinant and the
// multiple integrals come out whole. That is also what keeps the easy pool discriminating, since
// each parameter still varies.
import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerMultivariable(reg *generator.Registry) {
	reg.Register("calc.vec.parametric_derivative", &parametricDerivativeGen{})
	reg.Register("calc.vec.arc_length", &arcLengthParametricGen{})
	reg.Register("calc.vec.curvature", &curvatureGen{})
	reg.Register("calc.vec.line_integral", &lineIntegralGen{})
	reg.Register("calc.vec.jacobian_value", &jacobianValueGen{})
	reg.Register("calc.multi.double_integral_rect", &doubleIntegralRectGen{})
	reg.Register("calc.multi.triple_integral_box", &tripleIntegralBoxGen{})
}

// pickMV returns a random int in [0, n), and never panics for n < 1, so a difficulty of 0 yields a
// one-element range rather than a panic inside rand.Intn.
func pickMV(n int) int {
	if n < 1 {
		n = 1
	}
	return rand.Intn(n)
}

// scaleMV widens an integer range with difficulty: `floor` is the easy-pool width and the range
// grows by up to `extra` more at difficulty 1.
func scaleMV(difficulty float64, floor, extra int) int {
	return floor + int(difficulty*float64(extra))
}

// parametricDerivativeGen asks for dy/dx on x = t^2, y = t^3 at an even t, where it is 3t/2 = 3k.

// arcLengthParametricGen uses a Pythagorean direction, so the length of the segment comes out whole.
type arcLengthParametricGen struct{}

func (g *arcLengthParametricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Three directions at every difficulty: the practice feed asks for three questions, so a
	// bank of two cannot fill one request.
	easy := [][3]int{{3, 4, 5}, {6, 8, 10}, {9, 12, 15}, {12, 16, 20}}
	hard := [][3]int{{5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {20, 21, 29}, {9, 40, 41}}
	triples := hard
	if ctx.Difficulty < 0.45 {
		triples = easy
	}
	tr := triples[pickMV(len(triples))]
	t0 := 1 + pickMV(3)
	length := tr[2] * t0
	return generator.Problem{
		Question: fmt.Sprintf("Encontre o comprimento de arco da curva \\(x = %dt,\\ y = %dt\\) para \\(0 \\le t \\le %d\\).", tr[0], tr[1], t0),
		Answer:   fmt.Sprintf("%d", length),
		Explanation: fmt.Sprintf("O comprimento de arco é a integral de sqrt((dx/dt)^2 + (dy/dt)^2), e aqui o integrando é a constante sqrt(%d^2 + %d^2) = %d, então em um intervalo de comprimento %d o comprimento é %d.",
			tr[0], tr[1], tr[2], t0, length),
		Facts: map[string]string{"dx": fmt.Sprintf("%d", tr[0]), "dy": fmt.Sprintf("%d", tr[1]),
			"length": fmt.Sprintf("%d", length)},
	}
}

// curvatureGen asks for the curvature of y = a x^2 at the origin, where y' = 0 and so the curvature
// is just |y”| = 2a.

// lineIntegralGen integrates the field (x, y) -- the gradient of (x^2 + y^2)/2 -- along a straight
// segment from the origin. Both offsets are even, so the potential difference is whole.
type lineIntegralGen struct{}

func (g *lineIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 2 * (1 + pickMV(scaleMV(ctx.Difficulty, 2, 4)))
	b := 2 * (1 + pickMV(scaleMV(ctx.Difficulty, 2, 4)))
	v := (a*a + b*b) / 2
	return generator.Problem{
		Question: fmt.Sprintf("Calcule a integral de linha \\(\\int x\\,dx + y\\,dy\\) ao longo do segmento de reta de \\((0,0)\\) até \\((%d,%d)\\).", a, b),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("O campo é o gradiente de (x^2 + y^2)/2, então a integral é a diferença de potencial entre os extremos: (%d^2 + %d^2)/2 = %d.",
			a, b, v),
		Facts: map[string]string{"x1": fmt.Sprintf("%d", a), "y1": fmt.Sprintf("%d", b),
			"value": fmt.Sprintf("%d", v)},
	}
}

// jacobianValueGen evaluates a Jacobian determinant at a sample point. The
// answer is always a whole number: polar gives r, a scaled polar map gives
// ab r, and spherical at the equator gives r squared.
type jacobianValueGen struct{}

func (g *jacobianValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := 1 + pickMV(scaleMV(ctx.Difficulty, 3, 5))
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question: fmt.Sprintf("Para a mudança de variáveis \\(x = r\\cos\\theta,\\ y = r\\sin\\theta\\), calcule o determinante jacobiano \\(\\frac{\\partial(x,y)}{\\partial(r,\\theta)}\\) em \\(r = %d\\).", r),
			Answer:   fmt.Sprintf("%d", r),
			Explanation: fmt.Sprintf("A matriz das derivadas parciais tem determinante (cos t)(r cos t) - (-r sin t)(sin t) = r(sin^2 t + cos^2 t) = r, então em r = %d ele é %d -- o que também explica por que um elemento de área em coordenadas polares carrega um fator r.",
				r, r),
			Facts: map[string]string{"r": fmt.Sprintf("%d", r), "jacobian": fmt.Sprintf("%d", r)},
		}
	case 1:
		a := 2 + rand.Intn(2)
		b := 2 + rand.Intn(2)
		j := a * b * r
		return generator.Problem{
			Question:    fmt.Sprintf("Para a mudança de variáveis \\(x = %d r\\cos\\theta,\\ y = %d r\\sin\\theta\\), calcule o determinante jacobiano \\(\\frac{\\partial(x,y)}{\\partial(r,\\theta)}\\) em \\(r = %d\\).", a, b, r),
			Answer:      fmt.Sprintf("%d", j),
			Explanation: fmt.Sprintf("A transformação é uma transformação polar escalada por %d em x e %d em y, então o determinante é o produto das escalas vezes r: %d * %d * %d = %d.", a, b, a, b, r, j),
			Facts:       map[string]string{"r": fmt.Sprintf("%d", r), "jacobian": fmt.Sprintf("%d", j)},
		}
	default:
		j := r * r
		return generator.Problem{
			Question:    fmt.Sprintf("Para coordenadas esféricas \\(x = r\\sin\\phi\\cos\\theta,\\ y = r\\sin\\phi\\sin\\theta,\\ z = r\\cos\\phi\\), calcule o determinante jacobiano \\(\\frac{\\partial(x,y,z)}{\\partial(r,\\phi,\\theta)}\\) em \\(\\phi = \\pi/2\\) e \\(r = %d\\).", r),
			Answer:      fmt.Sprintf("%d", j),
			Explanation: fmt.Sprintf("O jacobiano esférico é r^2 sin(phi). Em phi = pi/2, sin(phi) = 1, então o determinante é r^2 = %d.", j),
			Facts:       map[string]string{"r": fmt.Sprintf("%d", r), "jacobian": fmt.Sprintf("%d", j)},
		}
	}
}

// doubleIntegralRectGen integrates x + y over a rectangle; a is even, so ab(a+b)/2 is whole.
type doubleIntegralRectGen struct{}

func (g *doubleIntegralRectGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 2 * (1 + pickMV(scaleMV(ctx.Difficulty, 2, 3)))
	b := 1 + pickMV(scaleMV(ctx.Difficulty, 2, 4))
	v := a * b * (a + b) / 2
	return generator.Problem{
		Question: fmt.Sprintf("Calcule \\(\\int_0^{%d}\\!\\int_0^{%d} (x + y)\\,dy\\,dx\\).", a, b),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("Integre primeiro em y: [xy + y^2/2] de 0 a %d é %dx + %d^2/2. Integrando isso em x de 0 a %d obtém-se %d.",
			b, b, b, a, v),
		Facts: map[string]string{"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b),
			"value": fmt.Sprintf("%d", v)},
	}
}

// tripleIntegralBoxGen integrates x over a box; a is even, so a^2 b c / 2 is whole.
type tripleIntegralBoxGen struct{}

func (g *tripleIntegralBoxGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 2 * (1 + pickMV(scaleMV(ctx.Difficulty, 2, 3)))
	b := 1 + pickMV(scaleMV(ctx.Difficulty, 2, 3))
	c := 1 + pickMV(scaleMV(ctx.Difficulty, 2, 3))
	v := a * a * b * c / 2
	return generator.Problem{
		Question: fmt.Sprintf("Calcule \\(\\int_0^{%d}\\!\\int_0^{%d}\\!\\int_0^{%d} x\\,dz\\,dy\\,dx\\).", a, b, c),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("O integrando depende apenas de x, então as duas integrais internas contribuem com seus comprimentos %d e %d, restando %d vezes a integral de x de 0 a %d, que é %d * %d = %d.",
			c, b, c*b, a, c*b, a*a/2, v),
		Facts: map[string]string{"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b),
			"c": fmt.Sprintf("%d", c), "value": fmt.Sprintf("%d", v)},
	}
}
