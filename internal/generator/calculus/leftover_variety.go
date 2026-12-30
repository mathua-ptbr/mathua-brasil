package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Five concepts that were short literal tables. Each draws a parameter and
// derives its answer, and the classification shapes are multiple choice
// because a yes or no cannot be typed into a maths field.

type trigSubstitutionGen struct{}

func (g *trigSubstitutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 2, 9)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int \\frac{1}{\\sqrt{%d-x^{2}}} \\, dx\\).", a*a),
			Answer:      fmt.Sprintf("arcsen(x/%d)+C", a),
			Explanation: fmt.Sprintf("Com \\(x=%d\\sin(\\theta)\\) o radical se torna \\(%d\\cos(\\theta)\\) e \\(dx\\) contribui com o mesmo fator, então a integral é \\(\\theta+C\\) com \\(\\theta=\\arcsin(x/%d)\\).", a, a, a),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int \\frac{1}{%d+x^{2}} \\, dx\\).", a*a),
			Answer:      fmt.Sprintf("(1/%d)arctg(x/%d)+C", a, a),
			Explanation: fmt.Sprintf("Com \\(x=%d\\tan(\\theta)\\) o denominador se torna \\(%d\\sec^{2}(\\theta)\\), que cancela \\(dx\\), restando \\((1/%d)\\theta+C\\).", a, a*a, a),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int \\frac{1}{x\\sqrt{x^{2}-%d}} \\, dx\\) para \\(x>%d\\).", a*a, a),
			Answer:      fmt.Sprintf("(1/%d)arcsec(x/%d)+C", a, a),
			Explanation: fmt.Sprintf("Com \\(x=%d\\sec(\\theta)\\) o radical se torna \\(%d\\tan(\\theta)\\) e o integrando se reduz a \\((1/%d)\\,d\\theta\\).", a, a, a),
		}
	default:
		return limitChoice(
			fmt.Sprintf("Qual substituição elimina o radical de \\(\\sqrt{%d-x^{2}}\\)?", a*a),
			fmt.Sprintf("x = %d\\sin(\\theta)", a),
			fmt.Sprintf("A identidade \\(1-\\sin^{2}(\\theta)=\\cos^{2}(\\theta)\\) transforma \\(%d-x^{2}\\) em um quadrado perfeito quando \\(x=%d\\sin(\\theta)\\).", a*a, a),
			fmt.Sprintf("x = %d\\tan(\\theta)", a),
			fmt.Sprintf("x = %d\\sec(\\theta)", a),
		)
	}
}

type eulerSeqGen struct{}

func (g *eulerSeqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 2, 12)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{n\\to\\infty} \\left(1+\\frac{%d}{n}\\right)^{n}\\)?", k),
			Answer:      fmt.Sprintf("e^%d", k),
			Explanation: fmt.Sprintf("O limite padrão \\((1+1/n)^{n}\\to e\\) se generaliza: \\((1+%d/n)^{n} = \\left((1+%d/n)^{n/%d}\\right)^{%d} \\to e^{%d}\\).", k, k, k, k, k),
		}
	case 1:
		d := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{n\\to\\infty} \\left(1+\\frac{1}{%dn}\\right)^{n}\\)?", d),
			Answer:      fmt.Sprintf("e^(1/%d)", d),
			Explanation: fmt.Sprintf("Escreva o expoente como \\(n = (%dn)/%d\\) para que a expressão se torne \\((1+1/(%dn))^{%dn/%d}\\), que tende a \\(e^{1/%d}\\).", d, d, d, d, d, d),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{n\\to\\infty} \\left(1+\\frac{1}{n}\\right)^{%dn}\\)?", k),
			Answer:      fmt.Sprintf("e^%d", k),
			Explanation: fmt.Sprintf("A base tende a \\(e\\) e o expoente extra %d é constante em relação a \\(n\\), então o limite é \\(e^{%d}\\).", k, k),
		}
	default:
		return limitChoice(
			"O número de Euler \\(e\\) é racional?",
			"não",
			"e é irracional e transcendente: nenhuma razão de inteiros é igual a ele.",
			"sim",
		)
	}
}

type integralImproperCompareGen struct{}

func (g *integralImproperCompareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 2, 9)
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\int_{1}^{\\infty} \\frac{1}{x^{%d}} \\, dx\\).", p),
			Answer:      fmt.Sprintf("1/%d", p-1),
			Explanation: fmt.Sprintf("A primitiva é \\(x^{%d}/(%d)\\) com expoente negativo, e seu valor no infinito é zero, restando \\(1/%d\\).", 1-p, 1-p, p-1),
		}
	case 1:
		return limitChoice(
			fmt.Sprintf("\\(\\int_{1}^{\\infty} \\frac{1}{x^{%d}} \\, dx\\) converge?", p),
			"sim",
			fmt.Sprintf("A p-integral converge exatamente quando p é maior que 1, e aqui p é %d.", p),
			"não",
		)
	default:
		return limitChoice(
			fmt.Sprintf("\\(\\int_{1}^{\\infty} \\frac{1}{x^{1/%d}} \\, dx\\) converge?", p),
			"não",
			fmt.Sprintf("O expoente 1/%d é no máximo 1, então a integral diverge como no caso harmônico. Apenas expoentes maiores que 1 convergem.", p),
			"sim",
		)
	}
}

type curvatureGen struct{}

func (g *curvatureGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 2, 12)
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre a curvatura de \\(y = %dx^{2}\\) em \\(x = 0\\).", a),
			Answer:      strconv.Itoa(2 * a),
			Explanation: fmt.Sprintf("A curvatura é \\(|y''|/(1+(y')^{2})^{3/2}\\). Aqui \\(y'=%dx\\) se anula em zero, então apenas \\(y''=%d\\) permanece.", 2*a, 2*a),
			Facts:       map[string]string{"a": strconv.Itoa(a), "curvature": strconv.Itoa(2 * a)},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre a curvatura de \\(y = %dx^{3}\\) em \\(x = 0\\).", a),
			Answer:      "0",
			Explanation: fmt.Sprintf("Aqui \\(y'' = %dx\\), que é zero na origem. A curva é reta ali, então a curvatura é 0.", 6*a),
			Facts:       map[string]string{"a": strconv.Itoa(a), "curvature": "0"},
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre a curvatura da reta \\(y = %dx + %d\\).", a, a+1),
			Answer:      "0",
			Explanation: "Uma reta tem segunda derivada nula em todos os pontos, então sua curvatura é 0 em cada ponto.",
			Facts:       map[string]string{"a": strconv.Itoa(a), "curvature": "0"},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre a curvatura de \\(y = -%dx^{2}\\) em \\(x = 0\\) (digite um número não negativo).", a),
			Answer:      strconv.Itoa(2 * a),
			Explanation: fmt.Sprintf("A curvatura usa o valor absoluto da segunda derivada, então a concavidade para baixo tem \\(|y''|=%d\\) no vértice e a mesma curvatura que a concavidade para cima.", 2*a),
			Facts:       map[string]string{"a": strconv.Itoa(a), "curvature": strconv.Itoa(2 * a)},
		}
	}
}

type parametricDerivativeGen struct{}

func (g *parametricDerivativeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(4) {
	case 0:
		k := randRange(ctx.Difficulty, 2, 8)
		t := 2 * k
		return generator.Problem{
			Question:    fmt.Sprintf("Para a curva \\(x = t^{2},\\ y = t^{3}\\), encontre \\(\\frac{dy}{dx}\\) em \\(t = %d\\).", t),
			Answer:      strconv.Itoa(3 * k),
			Explanation: fmt.Sprintf("Divida as derivadas: \\(dy/dx = 3t^{2}/(2t) = 3t/2\\). Em \\(t=%d\\) isso é %d.", t, 3*k),
			Facts:       map[string]string{"t": strconv.Itoa(t), "slope": strconv.Itoa(3 * k)},
		}
	case 1:
		t := randRange(ctx.Difficulty, 2, 12)
		return generator.Problem{
			Question:    fmt.Sprintf("Para a curva \\(x = t^{2},\\ y = t^{4}\\), encontre \\(\\frac{dy}{dx}\\) em \\(t = %d\\).", t),
			Answer:      strconv.Itoa(2 * t * t),
			Explanation: fmt.Sprintf("As derivadas são \\(dx/dt = 2t\\) e \\(dy/dt = 4t^{3}\\), então \\(dy/dx = 2t^{2}\\). Em \\(t=%d\\) isso é %d.", t, 2*t*t),
			Facts:       map[string]string{"t": strconv.Itoa(t), "slope": strconv.Itoa(2 * t * t)},
		}
	case 2:
		m := randRange(ctx.Difficulty, 1, 6)
		t := 3 * m
		return generator.Problem{
			Question:    fmt.Sprintf("Para a curva \\(x = t^{3},\\ y = t^{5}\\), encontre \\(\\frac{dy}{dx}\\) em \\(t = %d\\).", t),
			Answer:      strconv.Itoa(15 * m * m),
			Explanation: fmt.Sprintf("\\(dy/dx = 5t^{4}/(3t^{2}) = (5/3)t^{2}\\). Em \\(t=%d\\) isso é \\((5/3)\\cdot%d = %d\\).", t, t*t, 15*m*m),
			Facts:       map[string]string{"t": strconv.Itoa(t), "slope": strconv.Itoa(15 * m * m)},
		}
	default:
		t := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Para a curva \\(x = t^{2},\\ y = t^{6}\\), encontre \\(\\frac{dy}{dx}\\) em \\(t = %d\\).", t),
			Answer:      strconv.Itoa(3 * intPow(t, 4)),
			Explanation: fmt.Sprintf("\\(dy/dx = 6t^{5}/(2t) = 3t^{4}\\). Em \\(t=%d\\) isso é %d.", t, 3*intPow(t, 4)),
			Facts:       map[string]string{"t": strconv.Itoa(t), "slope": strconv.Itoa(3 * intPow(t, 4))},
		}
	}
}
