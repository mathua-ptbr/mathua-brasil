package algebra

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// turningPointsGen asks about the relationship between a polynomial's degree
// and the number of turning points. Every family publishes the same two facts,
// degree and turning_points, so one written solution covers all three.
type turningPointsGen struct{}

func (g *turningPointsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}

	var question, explanation string
	var degree, turning, answer int

	switch kp {
	case 1:
		degree = rand.Intn(8) + 2 // 2..9
		turning = degree - 1
		answer = turning
		question = fmt.Sprintf("Um polinômio tem grau %d. Qual é o maior número possível de pontos de extremo? (digite um número)", degree)
		explanation = fmt.Sprintf("A derivada de um polinômio de grau %d tem grau %d, então \\(f'(x) = 0\\) tem no máximo %d %s reais. Cada solução simples é um ponto de extremo, então há no máximo %d %s.", degree, degree-1, degree-1, pluralWord(degree-1, "solution", "solutions"), turning, pluralWord(turning, "point", "points"))

	case 2:
		degree = rand.Intn(5) + 2 // 2..6
		lead := rand.Intn(8) - 4
		if lead == 0 {
			lead = 3
		}
		terms := []polyTerm{{lead, degree}}
		for d := degree - 1; d >= 0; d-- {
			terms = append(terms, polyTerm{rand.Intn(9) - 4, d})
		}
		poly := formatPoly(terms...)
		turning = degree - 1
		answer = turning
		question = fmt.Sprintf("Qual é o maior número possível de pontos de extremo de \\(f(x) = %s\\)? (digite um número)", poly)
		explanation = fmt.Sprintf("O grau é %d, então a derivada tem grau %d e \\(f'(x) = 0\\) tem no máximo %d %s reais. Os termos de menor ordem não podem elevar esse limite.", degree, degree-1, turning, pluralWord(turning, "solution", "solutions"))

	default:
		turning = rand.Intn(7) + 1 // 1..7
		intercept := rand.Intn(11) - 5
		degree = turning + 1
		answer = degree
		question = fmt.Sprintf("Um polinômio tem exatamente %d pontos de extremo e seu gráfico passa por \\((0, %d)\\). Qual é o menor grau possível? (digite um número)", turning, intercept)
		explanation = fmt.Sprintf("Um polinômio com %d pontos de extremo precisa de uma derivada com pelo menos %d %s reais, então seu grau é no mínimo %d. A interseção com o eixo y não afeta o grau.", turning, turning, pluralWord(turning, "zero", "zeros"), degree)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"degree":            strconv.Itoa(degree),
			"derivative_degree": strconv.Itoa(degree - 1),
			"turning_points":    strconv.Itoa(turning),
		},
		KPOrdinal: kp,
	}
}

// pluralWord picks the singular or plural noun for a count.
func pluralWord(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
