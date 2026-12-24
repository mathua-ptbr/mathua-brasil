package trigonometry

// The six right-triangle ratios turned into computed questions.
//
// Each of these concepts used to be a fixed question with a fixed answer. The
// ratio itself is the definition, so the honest computed question is not "what
// is the ratio" but "given the ratio, what is the side": a triangle similar to
// one of the Pythagorean triples fixes the ratio and a scale factor fixes the
// side, so the answer is always an exact integer rather than a rounded decimal.
// Every generator publishes the ratio, the side it starts from and the answer,
// which is what the solution schema interpolates.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type ratioTriple struct {
	a, b, hyp int
}

var ratioTriples = []ratioTriple{
	{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25},
	{9, 40, 41}, {20, 21, 29}, {12, 35, 37}, {28, 45, 53},
	{11, 60, 61}, {13, 84, 85}, {16, 63, 65}, {33, 56, 65},
	{36, 77, 85}, {39, 80, 89},
}

// pickRightTriangle returns the leg opposite the angle, the leg adjacent to
// it, the hypotenuse of the primitive triple and a dynamic scale factor.
// The triangle actually presented is the triple multiplied by the scale.
func pickRightTriangle(difficulty float64) (opposite, adjacent, hypotenuse, scale int) {
	maxTriples := 3 + int(difficulty*float64(len(ratioTriples)-3))
	if maxTriples > len(ratioTriples) {
		maxTriples = len(ratioTriples)
	}
	t := ratioTriples[rand.Intn(maxTriples)]
	if rand.Intn(2) == 0 {
		opposite, adjacent = t.a, t.b
	} else {
		opposite, adjacent = t.b, t.a
	}
	hypotenuse = t.hyp
	maxScale := 4 + int(difficulty*12)
	scale = 2 + rand.Intn(maxScale)
	return opposite, adjacent, hypotenuse, scale
}

func ratioProblem(question, answer, explanation string, facts map[string]string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
	}
}

// ----- sine: opposite over hypotenuse -----

type sineRatioGen struct{}

func (g *sineRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	opposite, _, hypotenuse, scale := pickRightTriangle(ctx.Difficulty)
	given := hypotenuse * scale
	answer := opposite * scale
	for answer == opposite || answer == hypotenuse || answer == given {
		scale++
		given = hypotenuse * scale
		answer = opposite * scale
	}
	ratio := fmt.Sprintf("%d/%d", opposite, hypotenuse)
	return ratioProblem(
		fmt.Sprintf("Um triângulo retângulo tem \\(\\sin\\theta = \\frac{%d}{%d}\\). Se sua hipotenusa é %d, qual é o comprimento do cateto oposto a \\(\\theta\\)?",
			opposite, hypotenuse, given),
		strconv.Itoa(answer),
		fmt.Sprintf("O seno de um ângulo é definido como cateto oposto sobre hipotenusa: \\(\\sin\\theta = \\frac{\\text{oposto}}{\\text{hipotenusa}}\\). Dado \\(\\sin\\theta = \\frac{%d}{%d}\\) com hipotenusa %d, resolva para o cateto oposto: \\(\\text{oposto} = \\frac{%d}{%d} \\times %d\\). Avaliando a expressão, obtém-se %d.",
			opposite, hypotenuse, given, opposite, hypotenuse, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// ----- cosine: adjacent over hypotenuse -----

type cosineRatioGen struct{}

func (g *cosineRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	_, adjacent, hypotenuse, scale := pickRightTriangle(ctx.Difficulty)
	given := hypotenuse * scale
	answer := adjacent * scale
	for answer == adjacent || answer == hypotenuse || answer == given {
		scale++
		given = hypotenuse * scale
		answer = adjacent * scale
	}
	ratio := fmt.Sprintf("%d/%d", adjacent, hypotenuse)
	return ratioProblem(
		fmt.Sprintf("Um triângulo retângulo tem \\(\\cos\\theta = \\frac{%d}{%d}\\). Se sua hipotenusa é %d, qual é o comprimento do cateto adjacente a \\(\\theta\\)?",
			adjacent, hypotenuse, given),
		strconv.Itoa(answer),
		fmt.Sprintf("O cosseno de um ângulo é definido como cateto adjacente sobre hipotenusa: \\(\\cos\\theta = \\frac{\\text{adjacente}}{\\text{hipotenusa}}\\). Dado \\(\\cos\\theta = \\frac{%d}{%d}\\) com hipotenusa %d, resolva para o cateto adjacente: \\(\\text{adjacente} = \\frac{%d}{%d} \\times %d\\). Avaliando a expressão, obtém-se %d.",
			adjacent, hypotenuse, given, adjacent, hypotenuse, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// ----- tangent: opposite over adjacent -----

type tangentRatioGen struct{}

func (g *tangentRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	opposite, adjacent, _, scale := pickRightTriangle(ctx.Difficulty)
	given := adjacent * scale
	answer := opposite * scale
	for answer == opposite || answer == adjacent || answer == given {
		scale++
		given = adjacent * scale
		answer = opposite * scale
	}
	ratio := fmt.Sprintf("%d/%d", opposite, adjacent)
	return ratioProblem(
		fmt.Sprintf("Em um triângulo retângulo, um ângulo agudo \\(\\theta\\) tem \\(\\tan(\\theta) = \\frac{%d}{%d}\\). Se o cateto adjacente a \\(\\theta\\) mede %d unidades, qual é o comprimento do cateto oposto a \\(\\theta\\)?",
			opposite, adjacent, given),
		strconv.Itoa(answer),
		fmt.Sprintf("A tangente de um ângulo é definida como cateto oposto sobre cateto adjacente: \\(\\tan\\theta = \\frac{\\text{oposto}}{\\text{adjacente}}\\). Dado \\(\\tan\\theta = \\frac{%d}{%d}\\) com cateto adjacente %d, resolva para o cateto oposto: \\(\\text{oposto} = \\frac{%d}{%d} \\times %d\\). Avaliando a expressão, obtém-se %d.",
			opposite, adjacent, given, opposite, adjacent, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// ----- secant: hypotenuse over adjacent -----

type secantRatioGen struct{}

func (g *secantRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	_, adjacent, hypotenuse, scale := pickRightTriangle(ctx.Difficulty)
	given := adjacent * scale
	answer := hypotenuse * scale
	for answer == hypotenuse || answer == adjacent || answer == given {
		scale++
		given = adjacent * scale
		answer = hypotenuse * scale
	}
	ratio := fmt.Sprintf("%d/%d", hypotenuse, adjacent)
	return ratioProblem(
		fmt.Sprintf("Um triângulo retângulo tem \\(\\sec\\theta = \\frac{%d}{%d}\\). Se o cateto adjacente a \\(\\theta\\) mede %d, qual é a hipotenusa?",
			hypotenuse, adjacent, given),
		strconv.Itoa(answer),
		fmt.Sprintf("A secante de um ângulo é a recíproca do cosseno, definida como hipotenusa sobre cateto adjacente: \\(\\sec\\theta = \\frac{\\text{hipotenusa}}{\\text{adjacente}}\\). Dado \\(\\sec\\theta = \\frac{%d}{%d}\\) com cateto adjacente %d, resolva para a hipotenusa: \\(\\text{hipotenusa} = \\frac{%d}{%d} \\times %d\\). Calculando a expressão, obtém-se %d.",
			hypotenuse, adjacent, given, hypotenuse, adjacent, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// ----- cosecant: hypotenuse over opposite -----

type cosecantRatioGen struct{}

func (g *cosecantRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	opposite, _, hypotenuse, scale := pickRightTriangle(ctx.Difficulty)
	given := opposite * scale
	answer := hypotenuse * scale
	for answer == hypotenuse || answer == opposite || answer == given {
		scale++
		given = opposite * scale
		answer = hypotenuse * scale
	}
	ratio := fmt.Sprintf("%d/%d", hypotenuse, opposite)
	return ratioProblem(
		fmt.Sprintf("Um triângulo retângulo tem \\(\\csc\\theta = \\frac{%d}{%d}\\). Se o cateto oposto a \\(\\theta\\) mede %d, qual é a hipotenusa?",
			hypotenuse, opposite, given),
		strconv.Itoa(answer),
		fmt.Sprintf("A cossecante de um ângulo é a recíproca do seno, definida como hipotenusa sobre cateto oposto: \\(\\csc\\theta = \\frac{\\text{hipotenusa}}{\\text{oposto}}\\). Dado \\(\\csc\\theta = \\frac{%d}{%d}\\) com cateto oposto %d, resolva para a hipotenusa: \\(\\text{hipotenusa} = \\frac{%d}{%d} \\times %d\\). Calculando a expressão, obtém-se %d.",
			hypotenuse, opposite, given, hypotenuse, opposite, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// ----- cotangent: adjacent over opposite -----

type cotangentRatioGen struct{}

func (g *cotangentRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	opposite, adjacent, _, scale := pickRightTriangle(ctx.Difficulty)
	given := opposite * scale
	answer := adjacent * scale
	for answer == adjacent || answer == opposite || answer == given {
		scale++
		given = opposite * scale
		answer = adjacent * scale
	}
	ratio := fmt.Sprintf("%d/%d", adjacent, opposite)
	return ratioProblem(
		fmt.Sprintf("Um triângulo retângulo tem \\(\\cot\\theta = \\frac{%d}{%d}\\). Se o cateto oposto a \\(\\theta\\) mede %d, qual é o comprimento do cateto adjacente?",
			adjacent, opposite, given),
		strconv.Itoa(answer),
		fmt.Sprintf("A cotangente de um ângulo é a recíproca da tangente, definida como cateto adjacente sobre cateto oposto: \\(\\cot\\theta = \\frac{\\text{adjacente}}{\\text{oposto}}\\). Dado \\(\\cot\\theta = \\frac{%d}{%d}\\) com cateto oposto %d, resolva para o cateto adjacente: \\(\\text{adjacente} = \\frac{%d}{%d} \\times %d\\). Calculando a expressão, obtém-se %d.",
			adjacent, opposite, given, adjacent, opposite, given, answer),
		map[string]string{
			"ratio":  ratio,
			"given":  strconv.Itoa(given),
			"answer": strconv.Itoa(answer),
		},
	)
}

// registerFuncRatios registers the six ratio concepts that used to be fixed
// questions. The old registrations are removed from Register, because a concept
// id may be registered only once.
func registerFuncRatios(reg *generator.Registry) {
	reg.Register("trig.func.sine", &sineRatioGen{})
	reg.Register("trig.func.cosine", &cosineRatioGen{})
	reg.Register("trig.func.tangent", &tangentRatioGen{})
	reg.Register("trig.func.secant", &secantRatioGen{})
	reg.Register("trig.func.cosecant", &cosecantRatioGen{})
	reg.Register("trig.func.cotangent", &cotangentRatioGen{})
}
