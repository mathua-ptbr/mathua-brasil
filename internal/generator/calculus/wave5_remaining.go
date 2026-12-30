package calculus

// Wave 5 Calculus III, remaining twenty-one concepts. The finite and polynomial
// examples keep the theorem-heavy topics computational: each family asks for a
// coefficient, an area, a boundary value or a finite sum, and publishes the
// operands in Facts for independent recomputation.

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
		"calc.vec.general_stokes":         "general_stokes",
		"calc.vec.pullback":               "pullback",
		"calc.vec.closed_exact":           "closed_exact",
		"calc.vec.vector_potential":       "vector_potential",
		"calc.vec.helmholtz":              "helmholtz",
		"calc.vec.gauge":                  "gauge",
		"calc.multi.harmonic":             "harmonic",
		"calc.multi.mean_value":           "mean_value",
		"calc.multi.maximum_principle":    "maximum_principle",
		"calc.multi.poisson":              "poisson",
		"calc.multi.dirichlet":            "dirichlet",
		"calc.multi.neumann":              "neumann",
		"calc.vec.greens_identity":        "greens_identity",
		"calc.multi.fundamental_solution": "fundamental_solution",
		"calc.vec.euler_lagrange":         "euler_lagrange",
		"calc.vec.first_variation":        "first_variation",
		"calc.vec.geodesic":               "geodesic",
		"calc.vec.minimal_surface":        "minimal_surface",
		"calc.multi.surface_measure":      "surface_measure",
		"calc.multi.fourier":              "fourier",
		"calc.multi.convolution":          "convolution",
	} {
		reg.Register(id, &w5CalcRemainingGen{kind: kind})
	}
}

type w5CalcRemainingGen struct{ kind string }

func (g *w5CalcRemainingGen) Generate(ctx generator.GeneratorContext) (p generator.Problem) {
	defer func() {
		p.Question = w5Clean(p.Question)
		p.Explanation = w5Clean(p.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "general_stokes":
		return w5GeneralStokes(kp)
	case "pullback":
		return w5Pullback(kp)
	case "closed_exact":
		return w5ClosedExact(kp)
	case "vector_potential":
		return w5VectorPotential(kp)
	case "helmholtz":
		return w5Helmholtz(kp)
	case "gauge":
		return w5Gauge(kp)
	case "harmonic":
		return w5Harmonic(kp)
	case "mean_value":
		return w5MeanValue(kp)
	case "maximum_principle":
		return w5MaximumPrinciple(kp)
	case "poisson":
		return w5Poisson(kp)
	case "dirichlet":
		return w5Dirichlet(kp)
	case "neumann":
		return w5Neumann(kp)
	case "greens_identity":
		return w5GreensIdentity(kp)
	case "fundamental_solution":
		return w5FundamentalSolution(kp)
	case "euler_lagrange":
		return w5EulerLagrange(kp)
	case "first_variation":
		return w5FirstVariation(kp)
	case "geodesic":
		return w5Geodesic(kp)
	case "minimal_surface":
		return w5MinimalSurface(kp)
	case "surface_measure":
		return w5SurfaceMeasure(kp)
	case "fourier":
		return w5Fourier(kp)
	case "convolution":
		return w5Convolution(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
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

type w5Term struct {
	coef int
	body string
}

func w5SignedTerm(coef int, body string) string {
	if coef == 0 {
		return ""
	}
	sign := "+"
	mag := coef
	if mag < 0 {
		sign = "-"
		mag = -mag
	}
	core := body
	if mag != 1 || core == "" {
		core = fmt.Sprintf("%d%s", mag, core)
	}
	return sign + " " + core
}

func w5Poly(terms ...w5Term) string {
	var b strings.Builder
	for _, t := range terms {
		if t.coef == 0 {
			continue
		}
		part := w5SignedTerm(t.coef, t.body)
		if b.Len() == 0 {
			part = strings.TrimPrefix(part, "+ ")
			b.WriteString(part)
		} else {
			b.WriteString(" " + part)
		}
	}
	if b.Len() == 0 {
		return "0"
	}
	return b.String()
}

func w5Sum(vals ...int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		if v < 0 {
			parts[i] = fmt.Sprintf("(%d)", v)
		} else {
			parts[i] = strconv.Itoa(v)
		}
	}
	return strings.Join(parts, " + ")
}

func w5Prod(a, b int) string { return fmt.Sprintf("(%d)(%d)", a, b) }

func w5SumParts(parts ...string) string { return strings.Join(parts, " + ") }

func w5PlusTerm(coef int, body string) string {
	if coef == 0 {
		return ""
	}
	return " " + w5SignedTerm(coef, body)
}

func w5GeneralStokes(kp int) generator.Problem {
	a, b := w5CR(1, 4), w5CR(1, 4)
	p, q := w5CNZ(-3, 3), w5CNZ(-3, 3)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "p", p)
	w5CI(f, "q", q)
	form := w5Poly(w5Term{coef: p, body: " y\\,dx"}, w5Term{coef: q, body: " x\\,dy"})
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para o retângulo \\([0,%d]\\times[0,%d]\\) com a fronteira no sentido anti-horário, qual é \\(\\int_{\\partial R} x\\,dy\\)? (insira um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("Stokes fornece a integral dupla de \\(dx\\wedge dy\\) sobre o retângulo, que é sua área: %s.", w5Prod(a, b)), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(\\omega=%s\\), qual é o coeficiente de \\(dx\\wedge dy\\) em \\(d\\omega\\)? (insira um número)", form), strconv.Itoa(q-p),
			fmt.Sprintf("Derive os coeficientes e alterne. O coeficiente é %d.", q-p), f)
	default:
		ans := (q - p) * a * b
		return w5C(kp, fmt.Sprintf("Verifique Stokes em \\([0,%d]\\times[0,%d]\\) para \\(\\omega=%s\\). Qual é \\(\\int_{\\partial R}\\omega\\)? (insira um número)", a, b, form), strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente de \\(dx\\wedge dy\\) em \\(d\\omega\\) é %d e o retângulo tem área %d, então a integral de fronteira é %d.", q-p, a*b, ans), f)
	}
}

func w5Pullback(kp int) generator.Problem {
	a, b := w5CR(1, 5), w5CR(1, 5)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(\\phi(u,v)=(%d u,%d v)\\), qual é o coeficiente de \\(du\\) em \\(\\phi^*(dx)\\)? (insira um número)", a, b), strconv.Itoa(a),
			fmt.Sprintf("Puxe de volta \\(x=%d u\\), então \\(dx=%d\\,du\\). O coeficiente é %d.", a, a, a), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(\\phi(u,v)=(%d u,%d v)\\), qual é o coeficiente de \\(du\\wedge dv\\) em \\(\\phi^*(dx\\wedge dy)\\)? (insira um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O pullback multiplica os diferenciais de coordenadas: \\(dx\\wedge dy=(%d\\,du)\\wedge(%d\\,dv)=%d\\,du\\wedge dv\\).", a, b, a*b), f)
	default:
		return w5C(kp, fmt.Sprintf("Para a aplicação linear \\(\\phi(u,v)=(%d u,%d v)\\), por qual fator ela escala a área? (insira um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O determinante jacobiano é \\(%d\\cdot%d=%d\\), então as áreas escalam por %d.", a, b, a*b, a*b), f)
	}
}

func w5ClosedExact(kp int) generator.Problem {
	a, b := w5CNZ(-4, 4), w5CNZ(-4, 4)
	x, y := w5CNZ(-4, 4), w5CNZ(-4, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "x", x)
	w5CI(f, "y", y)
	form := w5Poly(w5Term{coef: a, body: " y\\,dx"}, w5Term{coef: b, body: " x\\,dy"})
	potential := w5Poly(w5Term{coef: a, body: " x"}, w5Term{coef: b, body: " y"})
	switch kp {
	case 1:
		is := 0
		if a == b {
			is = 1
		}
		return w5C(kp, fmt.Sprintf("Para \\(\\omega=%s\\), \\(\\omega\\) é fechada? Insira 1 para sim e 0 para não.", form), strconv.Itoa(is),
			fmt.Sprintf("O coeficiente de \\(dx\\wedge dy\\) em \\(d\\omega\\) é %d. Uma forma é fechada exatamente quando esse coeficiente é zero, então a resposta é %d.", b-a, is), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para a forma exata \\(\\omega=%d\\,dx+%d\\,dy\\), um potencial é \\(f=%s\\). Qual é \\(f\\) em \\((%d,%d)\\)? (insira um número)", a, b, potential, x, y), strconv.Itoa(a*x+b*y),
			fmt.Sprintf("Substitua o ponto em \\(%s\\): o valor é %s.", potential, w5SumParts(w5Prod(a, x), w5Prod(b, y))), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(\\omega=%s\\), qual é o coeficiente de \\(dx\\wedge dy\\) em \\(d\\omega\\)? (insira um número)", form), strconv.Itoa(b-a),
			fmt.Sprintf("Derive os coeficientes e alterne: o coeficiente é %d.", b-a), f)
	}
}

func w5VectorPotential(kp int) generator.Problem {
	c := w5CNZ(-6, 6)
	x := w5CR(1, 4)
	lam := w5CNZ(-3, 3)
	f := map[string]string{}
	w5CI(f, "c", c)
	w5CI(f, "x", x)
	w5CI(f, "lambda", lam)
	switch kp {
	case 1:
		ay := w5Poly(w5Term{coef: c, body: " x"})
		return w5C(kp, fmt.Sprintf("Para \\(F=(0,0,%d)\\), o potencial vetorial tem componente y \\(%s\\). Qual é essa componente em \\(x=%d\\)? (insira um número)", c, ay, x), strconv.Itoa(c*x),
			fmt.Sprintf("A componente y é %s, que é igual a %d em \\(x=%d\\).", ay, c*x, x), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(A=(0,%d x,0)\\), qual é a componente z de \\(\\operatorname{curl} A\\)? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A componente z é \\(\\partial_x A_y=%d\\).", c), f)
	default:
		ans := (c + lam) * x
		return w5C(kp, fmt.Sprintf("Adicione o termo de calibre \\(\\nabla(%d x y)\\) a \\(A=(0,%d x,0)\\). Qual é a nova componente y em \\(x=%d\\)? (digite um número)", lam, c, x), strconv.Itoa(ans),
			fmt.Sprintf("O gradiente adiciona \\(%d x\\) à componente y, então o novo valor é %s.", lam, w5Prod(c+lam, x)), f)
	}
}

func w5Helmholtz(kp int) generator.Problem {
	a, b, c := w5CNZ(-4, 4), w5CNZ(-4, 4), w5CNZ(-4, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "c", c)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(F=(%d x,%d y,%d z)\\), qual é \\(\\nabla\\cdot F\\)? (digite um número)", a, b, c), strconv.Itoa(a+b+c),
			fmt.Sprintf("Some os coeficientes: %s = %d.", w5Sum(a, b, c), a+b+c), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(F=(%d y,%d x,0)\\), qual é a componente z de \\(\\operatorname{curl} F\\)? (digite um número)", a, b), strconv.Itoa(b-a),
			fmt.Sprintf("A componente z é a derivada em x da componente y menos a derivada em y da componente x: %d.", b-a), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(F=(%d y,%d x,0)\\), \\(F\\) tem divergente nulo? Digite 1 para sim e 0 para não.", a, b), "1",
			"O divergente é zero, então a resposta é 1.", f)
	}
}

func w5Gauge(kp int) generator.Problem {
	a, b, c := w5CNZ(-3, 3), w5CNZ(-3, 3), w5CNZ(-3, 3)
	lam := w5CNZ(-3, 3)
	x, y, z := w5CR(1, 4), w5CR(1, 4), w5CR(1, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "c", c)
	w5CI(f, "lambda", lam)
	w5CI(f, "x", x)
	w5CI(f, "y", y)
	w5CI(f, "z", z)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(A=(%d x,%d y,%d z)\\) e função de calibre \\(g=%d(x+y+z)\\), qual é a nova componente x? (digite um número)", a, b, c, lam), strconv.Itoa(a+lam),
			fmt.Sprintf("O gradiente adiciona %d à componente x, então ela se torna %s.", lam, w5Sum(a, lam)), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Adicionar \\(\\nabla g\\) a \\(A=(%d x,%d y,%d z)\\) altera o campo magnético \\(\\nabla\\times A\\)? Digite 1 para sim e 0 para não.", a, b, c), "0",
			"Um gradiente tem rotacional nulo, então o rotacional do potencial não muda. A resposta é 0.", f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(g=%d(x+y+z)\\), qual é \\(g(%d,%d,%d)\\)? (digite um número)", lam, x, y, z), strconv.Itoa(lam*(x+y+z)),
			fmt.Sprintf("Substitua as coordenadas: %s = %d.", w5Prod(lam, x+y+z), lam*(x+y+z)), f)
	}
}

func w5Harmonic(kp int) generator.Problem {
	a, b := w5CNZ(-6, 6), w5CNZ(-6, 6)
	c := w5CNZ(-6, 6)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "c", c)
	poly := w5Poly(w5Term{coef: a, body: " x^2"}, w5Term{coef: b, body: " y^2"}, w5Term{coef: c, body: " z^2"})
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(f=%s\\), qual é \\(\\Delta f\\)? (digite um número)", poly), strconv.Itoa(2*(a+b+c)),
			fmt.Sprintf("O laplaciano é o dobro da soma dos coeficientes: 2(%s) = %d.", w5Sum(a, b, c), 2*(a+b+c)), f)
	case 2:
		partial := w5Poly(w5Term{coef: a, body: " x^2"}, w5Term{coef: b, body: " y^2"}) + " + c z^2"
		return w5C(kp, fmt.Sprintf("Para \\(f=%s\\), qual valor de \\(c\\) torna \\(f\\) harmônica? (digite um número)", partial), strconv.Itoa(-(a + b)),
			fmt.Sprintf("Harmônica significa 2(%s + c) = 0, então \\(c=%d\\).", w5Sum(a, b), -(a+b)), f)
	default:
		plane := w5Poly(w5Term{coef: a, body: " x^2"}, w5Term{coef: 1, body: " b y^2"})
		return w5C(kp, fmt.Sprintf("Para \\(f=%s\\) no plano, qual valor de \\(b\\) torna \\(f\\) harmônica? (digite um número)", plane), strconv.Itoa(-a),
			fmt.Sprintf("O laplaciano é 2(%s), que é zero quando \\(b=%d\\).", w5Sum(a, 0), -a), f)
	}
}

func w5MeanValue(kp int) generator.Problem {
	a, b, c := w5CNZ(-3, 3), w5CNZ(-3, 3), w5CNZ(-3, 3)
	x0, y0 := w5CNZ(-3, 3), w5CNZ(-3, 3)
	r := w5CR(1, 3)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "c", c)
	w5CI(f, "x0", x0)
	w5CI(f, "y0", y0)
	w5CI(f, "r", r)
	poly := w5Poly(w5Term{coef: a, body: " x"}, w5Term{coef: b, body: " y"}, w5Term{coef: c})
	ans := a*x0 + b*y0 + c
	value := w5SumParts(w5Prod(a, x0), w5Prod(b, y0), strconv.Itoa(c)) + " = " + strconv.Itoa(ans)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para a função harmônica \\(f=%s\\), qual é a sua média na circunferência de raio %d centrada em \\((%d,%d)\\)? (digite um número)", poly, r, x0, y0), strconv.Itoa(ans),
			fmt.Sprintf("A propriedade do valor médio fornece o valor no centro: %s.", value), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(f=%s\\), qual é \\(f(%d,%d)\\)? (digite um número)", poly, x0, y0), strconv.Itoa(ans),
			fmt.Sprintf("Substitua o ponto: %s.", value), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(f=%s\\), qual é a média dos seus valores nos quatro pontos cardeais da circunferência de raio %d centrada em \\((%d,%d)\\)? (digite um número)", poly, r, x0, y0), strconv.Itoa(ans),
			fmt.Sprintf("Os quatro desvios se cancelam, então a média é o valor no centro %d.", ans), f)
	}
}

func w5MaximumPrinciple(kp int) generator.Problem {
	bnd := w5CR(1, 10)
	c := w5CNZ(-5, 5)
	f := map[string]string{}
	w5CI(f, "boundary", bnd)
	w5CI(f, "constant", c)
	quad := w5Poly(w5Term{coef: -4, body: " x^2"}, w5Term{coef: -2, body: " y^2"})
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Uma função harmônica não constante em um disco tem máximo %d na fronteira. Qual é o seu máximo no disco fechado? (digite um número)", bnd), strconv.Itoa(bnd),
			"O princípio do máximo diz que o máximo no disco fechado é atingido na fronteira, então é o máximo dado na fronteira.", f)
	case 2:
		return w5C(kp, fmt.Sprintf("Uma função harmônica em um disco tem máximo %d na fronteira e atinge seu máximo em um ponto interior. Ela é constante? Digite 1 para sim e 0 para não.", bnd), "1",
			"Se uma função harmônica atinge um máximo interior, o princípio do máximo força que ela seja constante. A resposta é 1.", f)
	default:
		return w5C(kp, fmt.Sprintf("Uma função harmônica constante é igual a %d em todos os pontos. Qual é o seu máximo no disco fechado? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("Uma função constante tem o mesmo valor em todos os pontos, então o máximo é %d. O exemplo quadrático %s não está envolvido aqui.", c, quad), f)
	}
}

func w5Poisson(kp int) generator.Problem {
	a, b := w5CNZ(-4, 4), w5CNZ(-4, 4)
	x, y := w5CNZ(-3, 3), w5CNZ(-3, 3)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "x", x)
	w5CI(f, "y", y)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(u=%d x^2+%d y^2\\), qual é \\(\\Delta u\\)? (digite um número)", a, b), strconv.Itoa(2*(a+b)),
			fmt.Sprintf("O laplaciano é \\(2(%d+%d)=%d\\).", a, b, 2*(a+b)), f)
	case 2:
		c := 4 * w5CR(1, 10)
		w5CI(f, "constant", c)
		return w5C(kp, fmt.Sprintf("Para \\(\\Delta u=%d\\), uma solução particular é \\(u=k(x^2+y^2)\\). Qual é \\(k\\)? (digite um número)", c), strconv.Itoa(c/4),
			fmt.Sprintf("\\(\\Delta(k(x^2+y^2))=4k\\), então \\(k=%d/4=%d\\).", c, c/4), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(u=%d x^2+%d y^2\\), qual é \\(u_{xx}+u_{yy}\\) em \\((%d,%d)\\)? (digite um número)", a, b, x, y), strconv.Itoa(2*(a+b)),
			fmt.Sprintf("As derivadas segundas são constantes, então o valor é \\(2(%d+%d)=%d\\).", a, b, 2*(a+b)), f)
	}
}

func w5Dirichlet(kp int) generator.Problem {
	c := w5CNZ(-5, 5)
	k := w5CNZ(-3, 3)
	x, y := w5CR(1, 4), w5CR(1, 4)
	f := map[string]string{}
	w5CI(f, "boundary", c)
	w5CI(f, "shift", k)
	w5CI(f, "x", x)
	w5CI(f, "y", y)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("O problema de Dirichlet em um disco tem valor de fronteira constante %d. Qual é o valor no centro? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A extensão harmônica única de um valor de fronteira constante é a mesma constante, %d.", c), f)
	case 2:
		return w5C(kp, fmt.Sprintf("O problema de Dirichlet em um disco tem valor de fronteira constante %d. Qual é o valor no ponto interior \\((%d,%d)\\)? (digite um número)", c, x, y), strconv.Itoa(c),
			fmt.Sprintf("A solução é constante %d, então todo valor interior é %d.", c, c), f)
	default:
		return w5C(kp, fmt.Sprintf("Duas funções harmônicas em um disco têm os mesmos dados de fronteira. Se uma é igual a %d em um ponto, quanto deve valer a outra nesse ponto? (digite um número)", c), strconv.Itoa(c),
			fmt.Sprintf("A unicidade força as duas soluções a serem iguais, então o outro valor é %d.", c), f)
	}
}

func w5Neumann(kp int) generator.Problem {
	a := w5CNZ(-6, 6)
	c, k := w5CNZ(-4, 4), w5CNZ(-3, 3)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "c", c)
	w5CI(f, "shift", k)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Um problema de Neumann homogêneo em \\([0,1]\\) tem \\(u'(0)=%d\\). Para que exista solução, quanto deve ser \\(u'(1)\\)? (digite um número)", a), strconv.Itoa(a),
			fmt.Sprintf("A condição de compatibilidade é \\(u'(1)-u'(0)=0\\), então \\(u'(1)=%d\\).", a), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para os dados de Neumann \\(u'(0)=%d\\) e \\(u'(1)=%d\\), qual é a diferença de compatibilidade \\(u'(1)-u'(0)\\)? (digite um número)", a, a), "0",
			fmt.Sprintf("As duas derivadas de fronteira são iguais, então a diferença é zero. A resposta é 0."), f)
	default:
		return w5C(kp, fmt.Sprintf("Um problema de Neumann tem soluções que diferem por uma constante. Se uma solução tem valor %d em 0 e o deslocamento é %d, qual é o outro valor em 0? (digite um número)", c, k), strconv.Itoa(c+k),
			fmt.Sprintf("Somando o deslocamento constante, obtém-se %s.", w5Sum(c, k)), f)
	}
}

func w5GreensIdentity(kp int) generator.Problem {
	a, b := w5CNZ(-4, 4), w5CNZ(-4, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(u=%d x\\) e \\(v=%d x\\) no quadrado unitário, qual é \\(\\int_{\\partial R}u\\,\\partial v/\\partial n\\)? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("A primeira identidade de Green dá a integral de área de \\(\\nabla u\\cdot\\nabla v=%d\\), então o termo de fronteira é %d.", a*b, a*b), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para os mesmos \\(u=%d x\\) e \\(v=%d x\\), qual é o termo de fronteira na primeira identidade de Green? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O termo de fronteira é igual a \\(\\int_R\\nabla u\\cdot\\nabla v=%d\\).", a*b), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(u=%d x\\) e \\(v=%d x\\), o termo de fronteira é simétrico quando u e v são trocados? Digite 1 para sim e 0 para não.", a, b), "1",
			"O produto \\(\\nabla u\\cdot\\nabla v\\) é simétrico, então o termo de fronteira não muda. A resposta é 1.", f)
	}
}

func w5FundamentalSolution(kp int) generator.Problem {
	n := w5CR(3, 12)
	q := w5CNZ(-5, 5)
	f := map[string]string{}
	w5CI(f, "n", n)
	w5CI(f, "source", q)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Na dimensão \\(n=%d\\), a solução fundamental do laplaciano é proporcional a \\(r^p\\). Qual é \\(p=2-n\\)? (digite um número)", n), strconv.Itoa(2-n),
			fmt.Sprintf("\\(p=2-%d=%d\\).", n, 2-n), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Uma fonte pontual tem intensidade %d. Qual é o fluxo total através de um pequeno círculo ao seu redor? (digite um número)", q), strconv.Itoa(q),
			fmt.Sprintf("O fluxo através de qualquer curva fechada ao redor de uma fonte pontual é igual à intensidade da fonte, %d.", q), f)
	default:
		return w5C(kp, fmt.Sprintf("Uma fonte pontual tem intensidade %d. Qual é o fluxo total através de uma pequena esfera ao seu redor em três dimensões? (digite um número)", q), strconv.Itoa(q),
			fmt.Sprintf("O fluxo através de qualquer superfície fechada ao redor de uma fonte pontual é igual à intensidade da fonte, %d.", q), f)
	}
}

func w5EulerLagrange(kp int) generator.Problem {
	a := 2 * w5CNZ(-6, 6)
	x := w5CR(1, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "x", x)
	lag := "\\tfrac12(y')^2" + w5PlusTerm(a, " y")
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(L=%s\\), a equação de Euler-Lagrange é \\(y''=a\\). Qual é \\(a\\)? (digite um número)", lag), strconv.Itoa(a),
			fmt.Sprintf("A equação de Euler-Lagrange dá \\(y''=%d\\).", a), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Resolva \\(y''=%d\\) com \\(y(0)=0\\) e \\(y'(0)=0\\). A solução é \\(y=kx^2\\). Qual é \\(k\\)? (digite um número)", a), strconv.Itoa(a/2),
			fmt.Sprintf("Integrando duas vezes, obtém-se \\(y=(%d/2)x^2\\), então \\(k=%d\\).", a, a/2), f)
	default:
		is := 0
		if a == 0 {
			is = 1
		}
		return w5C(kp, fmt.Sprintf("Para \\(L=%s\\), toda reta \\(y=mx+b\\) é solução da equação de Euler-Lagrange? Digite 1 para sim e 0 para não.", lag), strconv.Itoa(is),
			fmt.Sprintf("A equação de Euler-Lagrange é \\(y''=%d\\). Uma reta tem derivada segunda nula, então a resposta é %d.", a, is), f)
	}
}

func w5FirstVariation(kp int) generator.Problem {
	a := 2 * w5CNZ(-6, 6)
	m := w5CNZ(-3, 3)
	x1 := w5CR(1, 4)
	y1 := m * x1
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "slope", m)
	w5CI(f, "x1", x1)
	w5CI(f, "y1", y1)
	integrand := "(y')^2" + w5PlusTerm(a, " y")
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(J[y]=\\int(%s)\\,dx\\), a primeira variação fornece \\(2y''=a\\). Qual é o valor de \\(a\\)? (insira um número)", integrand), strconv.Itoa(a),
			fmt.Sprintf("A equação de Euler-Lagrange é \\(2y''=%d\\), logo \\(a=%d\\).", a, a), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Um caminho estacionário para \\(J[y]=\\int(y')^2\\,dx\\) vai de \\((0,0)\\) até \\((%d,%d)\\). Qual é o seu coeficiente angular constante? (insira um número)", x1, y1), strconv.Itoa(y1/x1),
			fmt.Sprintf("O caminho estacionário é reto, então o coeficiente angular é %d dividido por %d, que é %d.", y1, x1, y1/x1), f)
	default:
		return w5C(kp, fmt.Sprintf("Para \\(J[y]=\\int(%s)\\,dx\\), a primeira variação tem o termo de fronteira \\([y'\\delta y]\\) nos extremos. Se \\(\\delta y\\) se anula em ambos os extremos, qual é esse termo de fronteira? (insira um número)", integrand), "0",
			"A variação se anula nos extremos, então o termo de fronteira é zero. A resposta é 0.", f)
	}
}

func w5Geodesic(kp int) generator.Problem {
	triples := [][3]int{{3, 4, 5}, {4, 3, 5}, {5, 12, 13}, {12, 5, 13}, {8, 15, 17}, {15, 8, 17}}
	t := triples[rand.Intn(len(triples))]
	p, q := t[0], t[1]
	hyp := t[2]
	k := w5CR(1, 4)
	f := map[string]string{}
	w5CI(f, "leg1", p)
	w5CI(f, "leg2", q)
	w5CI(f, "hypotenuse", hyp)
	w5CI(f, "scale", k)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Qual é a distância em linha reta de \\((0,0)\\) até \\((%d,%d)\\)? (insira um número)", p*k, q*k), strconv.Itoa(hyp*k),
			fmt.Sprintf("O deslocamento tem catetos %d e %d, então a distância é %d.", p*k, q*k, hyp*k), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para a métrica \\(ds^2=%d^2 dx^2+%d^2 dy^2\\), qual é o comprimento do segmento horizontal de \\((0,0)\\) até \\((1,0)\\)? (insira um número)", p*k, q*k), strconv.Itoa(p*k),
			fmt.Sprintf("Ao longo do segmento horizontal \\(dy=0\\), então o comprimento é %d.", p*k), f)
	default:
		return w5C(kp, fmt.Sprintf("Para a métrica \\(ds^2=%d^2 dx^2+%d^2 dy^2\\), qual é o comprimento do segmento de \\((0,0)\\) até \\((1,1)\\)? (insira um número)", p*k, q*k), strconv.Itoa(hyp*k),
			fmt.Sprintf("O comprimento é a raiz quadrada da soma dos quadrados de %d e %d, que é %d.", p*k, q*k, hyp*k), f)
	}
}

func w5MinimalSurface(kp int) generator.Problem {
	legs := [][3]int{{2, 2, 3}, {2, -2, 3}, {4, 8, 9}, {8, 4, 9}}
	pair := legs[rand.Intn(len(legs))]
	a, b, factor := pair[0], pair[1], pair[2]
	if kp != 1 {
		a, b, factor = w5CNZ(-7, 7), w5CNZ(-7, 7), 0
	}
	w, h := w5CR(1, 4), w5CR(1, 4)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "factor", factor)
	w5CI(f, "w", w)
	w5CI(f, "h", h)
	plane := w5Poly(w5Term{coef: a, body: " x"}, w5Term{coef: b, body: " y"})
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para o gráfico \\(z=%s\\) sobre um retângulo de área %d, qual é a área da superfície? (insira um número)", plane, w*h), strconv.Itoa(factor*w*h),
			fmt.Sprintf("O elemento de área tem coeficiente %d, então a área é %d vezes %d, que é %d.", factor, factor, w*h, factor*w*h), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para a equação da superfície mínima, o coeficiente de \\(z_{xx}\\) é \\(1+z_y^2\\). Para \\(z=%s\\), qual é esse coeficiente? (insira um número)", plane), strconv.Itoa(1+b*b),
			fmt.Sprintf("Aqui \\(z_y=%d\\), então o coeficiente é 1 mais o quadrado de %d, que é %d.", b, b, 1+b*b), f)
	default:
		return w5C(kp, fmt.Sprintf("O plano \\(z=%s\\) é uma superfície mínima? Insira 1 para sim e 0 para não.", plane), "1",
			"Um plano tem curvatura média nula, então é uma superfície mínima. A resposta é 1.", f)
	}
}

func w5SurfaceMeasure(kp int) generator.Problem {
	a, b := w5CR(1, 4), w5CR(1, 4)
	m, n := w5CR(1, 4), w5CR(1, 4)
	c, d := w5CR(1, 3), w5CR(1, 3)
	f := map[string]string{}
	w5CI(f, "a", a)
	w5CI(f, "b", b)
	w5CI(f, "m", m)
	w5CI(f, "n", n)
	w5CI(f, "c", c)
	w5CI(f, "d", d)
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para \\(r(u,v)=(%d u,%d v,0)\\), qual é o coeficiente do elemento de área \\(|r_u\\times r_v|\\)? (insira um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O produto vetorial tem comprimento %d.", a*b), f)
	case 2:
		return w5C(kp, fmt.Sprintf("Para \\(r(u,v)=(%d u,%d v,0)\\) sobre \\([0,%d]\\times[0,%d]\\), qual é a área da superfície? (insira um número)", a, b, m, n), strconv.Itoa(a*b*m*n),
			fmt.Sprintf("A área é %d vezes a área do domínio dos parâmetros %d, que é %d.", a*b, m*n, a*b*m*n), f)
	default:
		return w5C(kp, fmt.Sprintf("Se os parâmetros forem reescalados por \\(u\\mapsto %d u\\) e \\(v\\mapsto %d v\\), por qual fator o elemento de área é escalado? (insira um número)", c, d), strconv.Itoa(c*d),
			fmt.Sprintf("Ambos os vetores tangentes são escalados, então o elemento de área é escalado por %d.", c*d), f)
	}
}

func w5Fourier(kp int) generator.Problem {
	f := [2][2]int{}
	for i := range f {
		for j := range f[i] {
			f[i][j] = w5CR(-3, 3)
		}
	}
	ff := map[string]string{}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			w5CI(ff, fmt.Sprintf("f%d%d", i, j), f[i][j])
		}
	}
	switch kp {
	case 1:
		s := f[0][0] + f[0][1] + f[1][0] + f[1][1]
		return w5C(kp, fmt.Sprintf("Para o arranjo 2x2 \\(f=%v\\), o coeficiente de Fourier \\(F(0,0)\\) é igual à soma de todas as entradas? (insira um número)", f), strconv.Itoa(s),
			fmt.Sprintf("O coeficiente de frequência zero é a soma das entradas, que é %d.", s), ff)
	case 2:
		s := f[0][0] - f[0][1] + f[1][0] - f[1][1]
		return w5C(kp, fmt.Sprintf("Para o arranjo 2x2 \\(f=%v\\), qual é o coeficiente \\(F(0,1)=f_{00}-f_{01}+f_{10}-f_{11}\\)? (insira um número)", f), strconv.Itoa(s),
			fmt.Sprintf("Substitua as entradas: a soma alternada é %d.", s), ff)
	default:
		s := f[0][0] - f[0][1] - f[1][0] + f[1][1]
		return w5C(kp, fmt.Sprintf("Para o arranjo 2x2 \\(f=%v\\), qual é o coeficiente \\(F(1,1)=f_{00}-f_{01}-f_{10}+f_{11}\\)? (insira um número)", f), strconv.Itoa(s),
			fmt.Sprintf("Substitua as entradas: o resultado é %d.", s), ff)
	}
}

func w5Convolution(kp int) generator.Problem {
	f := [2][2]int{}
	g := [2][2]int{}
	for i := range f {
		for j := range f[i] {
			f[i][j] = w5CR(-2, 2)
			g[i][j] = w5CR(-2, 2)
		}
	}
	facts := map[string]string{}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			w5CI(facts, fmt.Sprintf("f%d%d", i, j), f[i][j])
			w5CI(facts, fmt.Sprintf("g%d%d", i, j), g[i][j])
		}
	}
	h := [2][2]int{}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for a := 0; a < 2; a++ {
				for b := 0; b < 2; b++ {
					h[i][j] += f[a][b] * g[(i-a+2)%2][(j-b+2)%2]
				}
			}
		}
	}
	switch kp {
	case 1:
		return w5C(kp, fmt.Sprintf("Para os arranjos 2x2 \\(f=%v\\) e \\(g=%v\\), qual é a convolução circular \\(h(0,0)\\)? (insira um número)", f, g), strconv.Itoa(h[0][0]),
			fmt.Sprintf("Some os quatro produtos que contribuem para \\(h(0,0)\\): o valor é %d.", h[0][0]), facts)
	case 2:
		return w5C(kp, fmt.Sprintf("Para os mesmos arranjos \\(f=%v\\) e \\(g=%v\\), qual é \\(h(1,1)\\)? (insira um número)", f, g), strconv.Itoa(h[1][1]),
			fmt.Sprintf("A convolução com envolvimento dá \\(h(1,1)=%d\\).", h[1][1]), facts)
	default:
		s := h[0][0] + h[0][1] + h[1][0] + h[1][1]
		return w5C(kp, fmt.Sprintf("Para os mesmos arranjos \\(f=%v\\) e \\(g=%v\\), qual é a soma de todas as quatro entradas da convolução? (insira um número)", f, g), strconv.Itoa(s),
			fmt.Sprintf("A soma total da convolução é o produto das somas totais, que é %d.", s), facts)
	}
}
