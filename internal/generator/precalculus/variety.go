package precalculus

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// conicText prints a conic without the clutter a format string produces: no
// unit coefficients, no zero terms, and a leading positive term with no sign.
func conicText(a, b, c, d, e, f int) string {
	parts := []string{}
	add := func(coef int, suffix string) {
		if coef == 0 {
			return
		}
		core := suffix
		mag := coef
		if mag < 0 {
			mag = -mag
		}
		if mag != 1 || suffix == "" {
			core = strconv.Itoa(mag) + suffix
		}
		if len(parts) == 0 {
			if coef < 0 {
				parts = append(parts, "-"+core)
			} else {
				parts = append(parts, core)
			}
			return
		}
		if coef < 0 {
			parts = append(parts, " - "+core)
		} else {
			parts = append(parts, " + "+core)
		}
	}
	add(a, "x^2")
	add(b, "xy")
	add(c, "y^2")
	add(d, "x")
	add(e, "y")
	add(f, "")
	return strings.Join(parts, "")
}

type decompositionGen struct{}

type generalConicGen struct{}

func shiftString(a int) string {
	if a >= 0 {
		return "x+" + strconv.Itoa(a)
	}
	return "x-" + strconv.Itoa(-a)
}

// decompositionGen draws the inner function and asks for it back, publishing
// the drawn parameters so the batch test can rebuild the expected expression
// rather than compare against a table.
func (g *decompositionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		a := rand.Intn(9) + 1
		inner := shiftString(a)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = (%s)^2 como f(g(x)) com f(x) = x^2. Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("A função interna é o que está elevado ao quadrado, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "square_shift", "a": strconv.Itoa(a), "answer": inner},
		}
	case 1:
		a := rand.Intn(9) + 1
		inner := fmt.Sprintf("x^2+%d", a)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = sqrt(%s) como f(g(x)) com f(x) = sqrt(x). Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("A função interna é o radicando, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "sqrt", "a": strconv.Itoa(a), "answer": inner},
		}
	case 2:
		a := rand.Intn(9) + 1
		inner := shiftString(-a)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = 1/(%s) como f(g(x)) com f(x) = 1/x. Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("A função interna é o denominador, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "reciprocal", "a": strconv.Itoa(-a), "answer": inner},
		}
	case 3:
		k := rand.Intn(7) + 2
		inner := fmt.Sprintf("%d*x", k)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = e^(%s) como f(g(x)) com f(x) = e^x. Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("O expoente é a função interna, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "exp", "k": strconv.Itoa(k), "answer": inner},
		}
	case 4:
		a := rand.Intn(9) + 1
		inner := shiftString(a)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = (%s)^3 como f(g(x)) com f(x) = x^3. Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("A função interna é o que está elevado ao cubo, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "cube", "a": strconv.Itoa(a), "answer": inner},
		}
	default:
		k := rand.Intn(4) + 2
		inner := fmt.Sprintf("x^%d", k)
		return generator.Problem{
			Question:    fmt.Sprintf("Escreva h(x) = ln(%s) como f(g(x)) com f(x) = ln(x). Qual é g(x)? (insira uma expressão)", inner),
			Answer:      inner,
			Explanation: fmt.Sprintf("O argumento do logaritmo é a função interna, então g(x) = %s.", inner),
			Facts:       map[string]string{"kind": "log", "k": strconv.Itoa(k), "answer": inner},
		}
	}
}

// generalConicGen prints a conic from drawn coefficients and asks for the
// discriminant, so the classification follows from the arithmetic rather than
// from five remembered examples.
func (g *generalConicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := rand.Intn(3) + 1
	c := rand.Intn(3) + 1
	if rand.Intn(3) == 0 {
		c = -c
	}
	b := rand.Intn(4)
	d := rand.Intn(7) - 3
	e := rand.Intn(7) - 3
	f := rand.Intn(7) - 3

	disc := b*b - 4*a*c
	kind := "ellipse"
	switch {
	case disc > 0:
		kind = "hyperbola"
	case disc == 0:
		kind = "parabola"
	case a == c && b == 0:
		kind = "circle"
	}

	return generator.Problem{
		Question: fmt.Sprintf("Para a cônica %s = 0, qual é o discriminante B^2 - 4AC? (digite um número)", conicText(a, b, c, d, e, f)),
		Answer:   strconv.Itoa(disc),
		Explanation: fmt.Sprintf(
			"Aqui A = %d, B = %d e C = %d. B^2 é %d e 4AC é %d, então o discriminante é %d, o que torna a cônica %s.",
			a, b, c, b*b, 4*a*c, disc, kind),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "answer": strconv.Itoa(disc),
		},
	}
}
