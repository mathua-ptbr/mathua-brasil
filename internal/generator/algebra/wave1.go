package algebra

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Piecewise function graphs
// ---------------------------------------------------------------------------

type piecewiseGraphGen struct{}

func (g *piecewiseGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	boundary := rand.Intn(5) + 1 // 1..5
	m1 := rand.Intn(4) + 1
	m2 := rand.Intn(4) + 1
	b1 := rand.Intn(11) - 5
	b2 := rand.Intn(11) - 5

	var x, value int
	var branch string
	switch kp {
	case 1:
		x = boundary - 1 - rand.Intn(3)
		value = m1*x + b1
		branch = "para a esquerda"
	case 2:
		x = boundary + rand.Intn(3)
		value = m2*x + b2
		branch = "para a direita"
	default:
		x = boundary
		value = m2*x + b2
		branch = "para a direita"
	}

	question := fmt.Sprintf("Para f(x) = %s quando x < %d, e f(x) = %s quando x ≥ %d, qual é f(%d)? (digite um número)",
		formatLine(m1, b1), boundary, formatLine(m2, b2), boundary, x)
	explanation := fmt.Sprintf("A entrada %d satisfaz x %s %d, então use o ramo %s: %s = %d.",
		x, map[bool]string{true: "<", false: "≥"}[branch == "left"], boundary,
		branch, formatLine(map[string]int{"left": m1, "right": m2}[branch], map[string]int{"left": b1, "right": b2}[branch]), value)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(value),
		Explanation: explanation,
		Facts: map[string]string{
			"x": strconv.Itoa(x), "value": strconv.Itoa(value), "branch": branch,
			"boundary": strconv.Itoa(boundary),
		},
		KPOrdinal: kp,
	}
}

// formatLine renders y = mx + b without a leading plus sign.
func formatLine(m, b int) string {
	var coef string
	switch m {
	case 1:
		coef = "x"
	case -1:
		coef = "-x"
	default:
		coef = fmt.Sprintf("%dx", m)
	}
	if b == 0 {
		return coef
	}
	if b < 0 {
		return fmt.Sprintf("%s - %d", coef, -b)
	}
	return fmt.Sprintf("%s + %d", coef, b)
}

// ---------------------------------------------------------------------------
// Solving systems by graphing
// ---------------------------------------------------------------------------

type systemsGraphingGen struct{}

func (g *systemsGraphingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	x0 := rand.Intn(9) - 4
	y0 := rand.Intn(9) - 4
	m1 := rand.Intn(4) + 1
	m2 := -rand.Intn(4) - 1
	if rand.Intn(2) == 0 {
		m1, m2 = -m1, -m2
	}
	b1 := y0 - m1*x0
	b2 := y0 - m2*x0

	var answer int
	var asked string
	switch kp {
	case 1:
		answer = x0
		asked = "coordenada x"
	case 2:
		answer = y0
		asked = "coordenada y"
	default:
		answer = x0 + y0
		asked = "soma das coordenadas"
	}

	question := fmt.Sprintf("As retas y = %s e y = %s se intersectam em um ponto. Qual é a %s da interseção? (digite um número)",
		formatLine(m1, b1), formatLine(m2, b2), asked)
	explanation := fmt.Sprintf("Iguale as expressões: %s = %s dá x = %d. Substituindo de volta, obtém-se y = %d, então o ponto é (%d, %d).",
		formatLine(m1, b1), formatLine(m2, b2), x0, y0, x0, y0)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"x": strconv.Itoa(x0), "y": strconv.Itoa(y0),
			"sum": strconv.Itoa(x0 + y0),
			"m1":  strconv.Itoa(m1), "b1": strconv.Itoa(b1),
			"m2": strconv.Itoa(m2), "b2": strconv.Itoa(b2),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Cramer's rule
// ---------------------------------------------------------------------------

type cramerGen struct{}

func (g *cramerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	x0 := rand.Intn(9) - 4
	y0 := rand.Intn(9) - 4
	var a, b, c, d int
	for {
		a = rand.Intn(7) - 3
		b = rand.Intn(7) - 3
		c = rand.Intn(7) - 3
		d = rand.Intn(7) - 3
		if a*d-b*c != 0 && a != 0 && c != 0 {
			break
		}
	}
	e := a*x0 + b*y0
	f := c*x0 + d*y0

	var answer int
	var asked string
	switch kp {
	case 1:
		answer = a*d - b*c
		asked = "determinante da matriz dos coeficientes"
	case 2:
		answer = x0
		asked = "valor de x"
	default:
		answer = y0
		asked = "valor de y"
	}

	question := fmt.Sprintf("Para o sistema %s e %s, qual é a %s? (digite um número)",
		formatEquation(a, "x", b, "y", e), formatEquation(c, "x", d, "y", f), asked)
	explanation := fmt.Sprintf("O determinante dos coeficientes é (%d)(%d) - (%d)(%d) = %d. Resolvendo, obtém-se x = %d e y = %d.",
		a, d, b, c, a*d-b*c, x0, y0)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d),
			"e": strconv.Itoa(e), "f": strconv.Itoa(f),
			"det": strconv.Itoa(a*d - b*c), "x": strconv.Itoa(x0), "y": strconv.Itoa(y0),
		},
		KPOrdinal: kp,
	}
}

// formatEquation renders ax + by = c with readable signs.
func formatEquation(a int, xv string, b int, yv string, c int) string {
	var out string
	switch a {
	case 1:
		out = xv
	case -1:
		out = "-" + xv
	default:
		out = fmt.Sprintf("%d%s", a, xv)
	}
	if b != 0 {
		mag := b
		switch mag {
		case 1:
			out += " + " + yv
		case -1:
			out += " - " + yv
		default:
			if mag < 0 {
				out += fmt.Sprintf(" - %d%s", -mag, yv)
			} else {
				out += fmt.Sprintf(" + %d%s", mag, yv)
			}
		}
	}
	return fmt.Sprintf("%s = %d", out, c)
}

// formatFactor renders a divisor of the form x - a without a double sign.
func formatFactor(a int) string {
	switch {
	case a == 0:
		return "x"
	case a > 0:
		return fmt.Sprintf("x - %d", a)
	default:
		return fmt.Sprintf("x + %d", -a)
	}
}

// ---------------------------------------------------------------------------
// The remainder theorem
// ---------------------------------------------------------------------------

type polyRemainderGen struct{}

func (g *polyRemainderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	degree := 2 + rand.Intn(3) // 2..4
	terms := make([]polyTerm, 0, degree+1)
	coefs := make([]int, degree+1)
	for d := degree; d >= 0; d-- {
		c := rand.Intn(7) - 3
		if d == degree && c == 0 {
			c = 2
		}
		coefs[d] = c
		terms = append(terms, polyTerm{c, d})
	}
	poly := formatPoly(terms...)
	a := rand.Intn(9) - 4
	remainder := 0
	for d, c := range coefs {
		remainder += c * powInt(a, d)
	}

	var question string
	divisor := formatFactor(a)
	switch kp {
	case 1:
		question = fmt.Sprintf("Qual é o resto quando f(x) = %s é dividido por %s? (digite um número)", poly, divisor)
	case 2:
		question = fmt.Sprintf("Para f(x) = %s, qual é f(%d)? (digite um número)", poly, a)
	default:
		question = fmt.Sprintf("Pelo teorema do resto, dividir f(x) = %s por %s deixa qual resto? (digite um número)", poly, divisor)
	}
	explanation := fmt.Sprintf("O teorema do resto diz que o resto é f(%d). Substituindo, obtém-se %d.", a, remainder)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(remainder),
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "poly": poly, "remainder": strconv.Itoa(remainder),
		},
		KPOrdinal: kp,
	}
}
