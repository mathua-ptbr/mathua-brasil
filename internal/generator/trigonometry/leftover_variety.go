package trigonometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type linearEqGen struct{}

func (g *linearEqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Only exact rational or radical sine values give an integer degree answer.
	// The ratio is carried as text so the solution walkthrough can cite it.
	type ref struct {
		num, den int
		ratio    string
		answer   int
	}
	// The radicals are absent on purpose: a sine of sqrt(2)/2 cannot be written
	// as an integer equation a sin x = b, so those angles would break the form
	// the solution walkthrough cites.
	refs := []ref{
		{1, 2, "1/2", 30},
		{-1, 2, "-1/2", 210},
		{1, 1, "1", 90},
		{-1, 1, "-1", 270},
		{0, 1, "0", 0},
	}
	r := refs[rand.Intn(len(refs))]
	k := 1 + rand.Intn(4)
	// The equation is (k*den) sin x = k*num, so dividing both sides leaves the
	// exact sine value the answer was built from.
	return generator.Problem{
		Question: fmt.Sprintf("Resolva \\(%d\\sin x = %d\\) para a menor solução não negativa em graus.", k*r.den, k*r.num),
		Answer:   strconv.Itoa(r.answer),
		Explanation: fmt.Sprintf("Dividir ambos os lados por %d deixa \\(\\sin x = %s\\). O menor ângulo não negativo com esse seno é \\(%d^{\\circ}\\), lido no círculo trigonométrico.",
			k*r.den, r.ratio, r.answer),
		Facts: map[string]string{
			"a":      strconv.Itoa(k * r.den),
			"b":      strconv.Itoa(k * r.num),
			"ratio":  r.ratio,
			"answer": strconv.Itoa(r.answer),
		},
	}
}

type tripleAngleGen struct{}

func (g *tripleAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// A Pythagorean triple from Euclid's formula, scaled so the hypotenuse stays
	// printable. The cosine leg is kept for the facts even though the question
	// asks for the sine identity the solution walkthrough derives.
	m := 2 + rand.Intn(6)
	n := 1 + rand.Intn(m-1)
	scale := 1 + rand.Intn(3)
	opp := scale * (m*m - n*n)
	adj := scale * 2 * m * n
	hyp := scale * (m*m + n*n)

	// sin(3t) = 3 sin t - 4 sin^3 t.
	num := 3*opp*hyp*hyp - 4*opp*opp*opp
	den := hyp * hyp * hyp
	answer := trigFrac(num, den)
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(\\sin\\theta = %d/%d\\) e \\(\\theta\\) é agudo, qual é \\(\\sin(3\\theta)\\)? Dê uma fração exata.", opp, hyp),
		Answer:   answer,
		Explanation: fmt.Sprintf("A identidade do arco triplo é \\(\\sin(3\\theta) = 3\\sin\\theta - 4\\sin^{3}\\theta\\). Com \\(\\sin\\theta = %d/%d\\), cada termo tem o mesmo denominador %d, então o resultado é \\(%s\\).",
			opp, hyp, den, answer),
		Facts: map[string]string{
			"opp":    strconv.Itoa(opp),
			"adj":    strconv.Itoa(adj),
			"hyp":    strconv.Itoa(hyp),
			"answer": answer,
		},
	}
}
