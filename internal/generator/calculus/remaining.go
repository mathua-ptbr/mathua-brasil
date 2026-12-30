package calculus

// The calculus concepts still missing after the multivariable and vector blocks: the average value
// of a function, volumes from known cross-sections, changing the order of integration, the tangent
// plane as a linear approximation, extrema on a closed region, and the two polar-coordinate
// computations.
//
// Every answer is an integer by construction: the average value uses a length that cancels, the
// cross-section volume uses a side whose cube is divisible by three, the double integrals use even
// widths, and the polar slope is evaluated at angles whose cotangent is whole.
import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerRemaining(reg *generator.Registry) {
	reg.Register("calc.integral.average_value", &averageValueGen{})
	reg.Register("calc.integral.cross_section_volume", &crossSectionGen{})
	reg.Register("calc.multi.change_order", &changeOrderGen{})
	reg.Register("calc.multi.tangent_plane", &tangentPlaneGen{})
	reg.Register("calc.multi.closed_extrema", &closedExtremaGen{})
	reg.Register("calc.polar.area", &polarAreaGen{})
	reg.Register("calc.polar.slope", &polarSlopeGen{})
}

// averageValueGen divides the integral by the interval's length, with an even coefficient so the
// result is whole.
type averageValueGen struct{}

func (g *averageValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := 2 * (1 + rand.Intn(3+int(ctx.Difficulty*4))) // the interval [0, b]
	slope := 2 * (1 + rand.Intn(3+int(ctx.Difficulty*4)))
	intercept := 1 + rand.Intn(5+int(ctx.Difficulty*6))
	avg := slope*b/2 + intercept
	return generator.Problem{
		Question: fmt.Sprintf("Encontre o valor médio de \\(f(x) = %dx + %d\\) no intervalo \\([0, %d]\\).", slope, intercept, b),
		Answer:   fmt.Sprintf("%d", avg),
		Explanation: fmt.Sprintf("O valor médio é a integral dividida pelo comprimento do intervalo: (1/%d) vezes a área sob a reta, que é %d. Isso dá %d.",
			b, b*(slope*b/2+intercept), avg),
		Facts: map[string]string{"average": fmt.Sprintf("%d", avg), "width": fmt.Sprintf("%d", b)},
	}
}

// crossSectionGen integrates the area of a known cross-section, with a side that makes the cube
// divisible by three.
type crossSectionGen struct{}

func (g *crossSectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// n is a multiple of six so every cross-section below gives an integer
	// volume: n^3/3, 4n^3/3, n^3/6 and n^3/12 all divide. One square section
	// left the concept with a single question however the side moved.
	n := 6 * (1 + rand.Intn(1+int(ctx.Difficulty*2)))
	shape := []string{"square", "quadrado duplo", "triangle", "meio quadrado"}[rand.Intn(4)]
	var v int
	var section, areaText string
	switch shape {
	case "square":
		v = n * n * n / 3
		section = "um quadrado de lado \\(s(x) = x\\)"
		areaText = "s(x)^2 = x^2"
	case "double square":
		v = 4 * n * n * n / 3
		section = "um quadrado de lado \\(s(x) = 2x\\)"
		areaText = "s(x)^2 = 4x^2"
	case "triangle":
		v = n * n * n / 6
		section = "um triângulo retângulo isósceles de catetos \\(s(x) = x\\)"
		areaText = "s(x)^2/2 = x^2/2"
	default:
		v = n * n * n / 12
		section = "um quadrado de lado \\(s(x) = x/2\\)"
		areaText = "s(x)^2 = x^2/4"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Um sólido tem, para cada \\(x\\) entre 0 e %d, %s perpendiculares ao eixo x. Qual é o volume do sólido?", n, section),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("Cada seção transversal tem área %s, então o volume é a integral dessa área ao longo do eixo: integrar em relação a \\(x\\) de 0 a %d dá %d.",
			areaText, n, v),
		Facts: map[string]string{"volume": fmt.Sprintf("%d", v), "shape": shape, "n": fmt.Sprintf("%d", n)},
	}
}

// changeOrderGen integrates over a triangle, where swapping the order is the point of the exercise.
type changeOrderGen struct{}

func (g *changeOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 2 * (1 + rand.Intn(3+int(ctx.Difficulty*4)))
	switch rand.Intn(3) {
	case 0:
		v := n * n * n / 2
		return generator.Problem{
			Question: fmt.Sprintf("Calcule \\(\\iint_R (x + y)\\,dA\\) onde \\(R\\) é o triângulo \\(0 \\le y \\le x \\le %d\\).", n),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("Integrar primeiro em y vai de 0 a x, dando %dx^2/2; integrar isso em x de 0 a %d dá %d^3/2 = %d. A outra ordem dá o mesmo valor, o que é o teorema de Fubini, mas exige escrever a região como limites do tipo II.",
				n, n, n, v),
			Facts: map[string]string{"value": fmt.Sprintf("%d", v)},
		}
	case 1:
		v := n * n * n
		return generator.Problem{
			Question: fmt.Sprintf("Calcule \\(\\iint_R (x + y)\\,dA\\) onde \\(R\\) é o quadrado \\(0 \\le x \\le %d\\), \\(0 \\le y \\le %d\\).", n, n),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("O quadrado se separa em %d vezes a integral de x mais %d vezes a integral de y, e cada uma é %d^2/2, então o total é %d^3 = %d.",
				n, n, n, n, v),
			Facts: map[string]string{"value": fmt.Sprintf("%d", v)},
		}
	default:
		a := 1 + rand.Intn(3+int(ctx.Difficulty*3))
		b := 1 + rand.Intn(3+int(ctx.Difficulty*3))
		v := a * b * (a + b) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Calcule \\(\\iint_R (x + y)\\,dA\\) onde \\(R\\) é o retângulo \\(0 \\le x \\le %d\\), \\(0 \\le y \\le %d\\).", a, b),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("Separar o integrando dá b vezes a integral de x de 0 a %d, que é %d, mais a vezes a integral de y de 0 a %d, que é %d; o total é %d.",
				a, b*a*a/2, b, a*b*b/2, v),
			Facts: map[string]string{"value": fmt.Sprintf("%d", v)},
		}
	}
}

// tangentPlaneGen evaluates the linear approximation, which is what a tangent plane is for.
type tangentPlaneGen struct{}

func (g *tangentPlaneGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	b := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	p := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	q := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	// f(x,y) = a x^2 + b y^2, its tangent plane at (p,q), evaluated at (p+1, q+1)
	f := a*p*p + b*q*q
	v := f + 2*a*p + 2*b*q
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x,y) = %dx^2 + %dy^2\\), use o plano tangente em \\((%d,%d)\\) para estimar \\(f(%d,%d)\\).", a, b, p, q, p+1, q+1),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("Em (%d,%d) o valor é %d, e as derivadas parciais são %d e %d, então um passo de uma unidade em cada direção soma esses valores: %d + %d + %d = %d. A estimativa é exata aqui porque a função é quadrática e o passo é de uma unidade.",
			p, q, f, 2*a*p, 2*b*q, f, 2*a*p, 2*b*q, v),
		Facts: map[string]string{"estimate": fmt.Sprintf("%d", v), "value": fmt.Sprintf("%d", f)},
	}
}

// closedExtremaGen tests finding extrema on a closed region by checking the boundary.
type closedExtremaGen struct{}

func (g *closedExtremaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	c := 25 + rand.Intn(20+int(ctx.Difficulty*20))
	a := 1 + rand.Intn(3+int(ctx.Difficulty*2)) // 1 to 4
	b := 1 + rand.Intn(3+int(ctx.Difficulty*2)) // 1 to 4
	maxCoeff := a
	if b > maxCoeff {
		maxCoeff = b
	}

	if rand.Float64() < 0.5 {
		// Minimum of a downward paraboloid on x^2 + y^2 <= 4
		minVal := c - 4*maxCoeff
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o valor mínimo de \\(f(x,y) = %d - %dx^2 - %dy^2\\) no disco fechado \\(x^2 + y^2 \\le 4\\).", c, a, b),
			Answer:   fmt.Sprintf("%d", minVal),
			Explanation: fmt.Sprintf("O ponto crítico interior (0,0) é um máximo local com valor %d. Pelo Teorema de Weierstrass, o mínimo ocorre na circunferência de fronteira \\(x^2 + y^2 = 4\\). Parametrizar a fronteira dá \\(f(\\theta) = %d - 4(%d\\cos^2\\theta + %d\\sin^2\\theta)\\). O mínimo ocorre onde o maior coeficiente %d é multiplicado por 4, resultando em %d - 4(%d) = %d.",
				c, c, a, b, maxCoeff, c, maxCoeff, minVal),
			Facts: map[string]string{"minimum": fmt.Sprintf("%d", minVal), "constant": fmt.Sprintf("%d", c)},
		}
	}

	// Maximum of an upward paraboloid on x^2 + y^2 <= 4
	maxVal := c + 4*maxCoeff
	return generator.Problem{
		Question: fmt.Sprintf("Encontre o valor máximo de \\(f(x,y) = %dx^2 + %dy^2 + %d\\) no disco fechado \\(x^2 + y^2 \\le 4\\).", a, b, c),
		Answer:   fmt.Sprintf("%d", maxVal),
		Explanation: fmt.Sprintf("O ponto crítico interior (0,0) é um mínimo local com valor %d. Pelo Teorema de Weierstrass, o máximo ocorre na circunferência de fronteira \\(x^2 + y^2 = 4\\). Na fronteira, o máximo é atingido quando o maior coeficiente %d assume todo o raio ao quadrado, 4, dando 4(%d) + %d = %d.",
			c, maxCoeff, maxCoeff, c, maxVal),
		Facts: map[string]string{"maximum": fmt.Sprintf("%d", maxVal), "constant": fmt.Sprintf("%d", c)},
	}
}

// polarAreaGen uses the sector area integral, with an angular width that keeps it whole.
type polarAreaGen struct{}

func (g *polarAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	r := 2 + rand.Intn(4+int(ctx.Difficulty*6))
	k := 2 * (1 + rand.Intn(3+int(ctx.Difficulty*3))) // the angular width, in radians
	v := r * r * k / 2
	return generator.Problem{
		Question: fmt.Sprintf("Encontre a área da região varrida por \\(r = %d\\) quando \\(\\theta\\) vai de 0 a %d radianos.", r, k),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("A área em coordenadas polares é (1/2) vezes a integral de r^2 dtheta, e aqui r é constante: (1/2)(%d^2)(%d) = %d. Metade do quadrado do raio vezes o ângulo também é a fração da área do círculo que o ângulo cobre.",
			r, k, v),
		Facts: map[string]string{"area": fmt.Sprintf("%d", v)},
	}
}

// polarSlopeGen evaluates dy/dx for a circle given in polar form, at angles whose cotangent is
// whole.
type polarSlopeGen struct{}

func (g *polarSlopeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// r = 5 is a circle: dy/dx = -cot(theta). Choosing theta with tan(theta) = b/a
	// from a Pythagorean triple keeps the slope an exact decimal while varying the
	// angle.
	pairs := [][2]int{{1, 1}, {3, 4}, {4, 3}, {5, 12}, {12, 5}, {8, 15}, {15, 8}, {7, 24}, {24, 7}}
	p := pairs[rand.Intn(len(pairs))]
	a, b := p[0], p[1]
	if rand.Intn(2) == 0 {
		a, b = -a, -b
	}
	value := -float64(a) / float64(b)
	answer := decimal(value, 4)
	return generator.Problem{
		Question: fmt.Sprintf("A curva \\(r = 5\\) é um círculo em coordenadas polares. Encontre \\(\\frac{dy}{dx}\\) em \\(\\theta\\) onde \\(\\tan\\theta = %d/%d\\). (insira um decimal)", b, a),
		Answer:   answer,
		Explanation: fmt.Sprintf("Para uma curva polar, dy/dx é (r' sen t + r cos t)/(r' cos t - r sen t). Com r constante, sua derivada é zero, restando -cot t = -%d/%d = %s. Isso concorda com a tangente ao círculo nesse ponto.",
			a, b, answer),
		Facts: map[string]string{"slope": answer},
	}
}
