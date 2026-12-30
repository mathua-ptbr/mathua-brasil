package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func calcKP(ctx generator.GeneratorContext) int {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}
	return kp
}

// ---------------------------------------------------------------------------
// Limits by conjugates
// ---------------------------------------------------------------------------

type conjugateLimitGen struct{}

func (g *conjugateLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	m := rand.Intn(5) + 2 // 2..6
	a := rand.Intn(m*m-1) + 1
	k := m*m - a

	var question, explanation string
	var answer int
	base := 0
	switch kp {
	case 1:
		answer = m
		question = fmt.Sprintf("O limite \\(\\lim_{x→%d}(\\sqrt{x + %d} - %d)/(x - %d)\\) é igual a \\(1/(2m)\\). Qual é m? (digite um número)", a, k, m, a)
		explanation = fmt.Sprintf("Multiplique pelo conjugado. O limite é \\(1/(2\\sqrt{%d}) = 1/(2·%d)\\), então \\(m = %d\\).", m*m, m, m)
	case 2:
		answer = 2 * m
		question = fmt.Sprintf("Calcule \\(\\lim_{x→%d}(\\sqrt{x + %d} - %d)/(x - %d)\\) na forma \\(1/k\\). Qual é k? (digite um número)", a, k, m, a)
		explanation = fmt.Sprintf("Após multiplicar pelo conjugado, o limite é \\(1/(2·%d) = 1/%d\\), então \\(k = %d\\).", m, 2*m, 2*m)
	default:
		base = rand.Intn(5) + 2
		answer = 2 * base
		question = fmt.Sprintf("Calcule \\(\\lim_{x→%d}(x - %d)/(\\sqrt{x} - %d)\\). (digite um número)", base*base, base*base, base)
		explanation = fmt.Sprintf("Fatore \\(x - %d = (\\sqrt{x} - %d)(\\sqrt{x} + %d)\\). O quociente tende a \\(2·%d = %d\\).", base*base, base, base, base, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"m": strconv.Itoa(m), "a": strconv.Itoa(a), "base": strconv.Itoa(base)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Limits of complex fractions
// ---------------------------------------------------------------------------

type complexFractionLimitGen struct{}

func (g *complexFractionLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := randRange(ctx.Difficulty, 2, 20)

	var question, explanation string
	answer := a * a
	b := 0
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			question = fmt.Sprintf("Calcule \\(\\lim_{x→%d}(1/x - 1/%d)/(x - %d)\\). O limite é \\(-1/k\\). Qual é o valor de k? (digite um número)", a, a, a)
			explanation = fmt.Sprintf("Combine as frações: \\((1/x - 1/%d)/(x - %d) = -1/(%d x)\\), cujo limite é \\(-1/%d\\).", a, a, a, a*a)
		} else {
			// A squared reciprocal has a steeper singular part, so the limit is
			// -2/a^3. The denominator a is even, which keeps k = a^3/2 whole.
			b = 2 * randRange(ctx.Difficulty, 1, 10)
			answer = b * b * b / 2
			question = fmt.Sprintf("Calcule \\(\\lim_{x→%d}(1/x^2 - 1/%d^2)/(x - %d)\\). O limite é \\(-1/k\\). Qual é o valor de k? (digite um número)", b, b, b)
			explanation = fmt.Sprintf("Fatore \\(1/x^2 - 1/%d^2 = -(x - %d)(x + %d)/(%d^2x^2)\\). Após cancelar \\(x - %d\\), o limite é \\(-2/%d^3 = -1/%d\\).", b, b, b, b, b, b, answer)
		}
	case 2:
		if rand.Intn(2) == 0 {
			question = fmt.Sprintf("Calcule \\(\\lim_{x→0}(1/(x + %d) - 1/%d)/x\\). O limite é \\(-1/k\\). Qual é o valor de k? (digite um número)", a, a)
			explanation = fmt.Sprintf("Combine o numerador sobre \\(%d(x + %d)\\) e depois divida por x. O limite é \\(-1/%d\\).", a, a, a*a)
		} else {
			b = 2 * randRange(ctx.Difficulty, 1, 10)
			answer = b * b * b / 2
			question = fmt.Sprintf("Calcule \\(\\lim_{x→0}(1/(x + %d)^2 - 1/%d^2)/x\\). O limite é \\(-1/k\\). Qual é o valor de k? (digite um número)", b, b)
			explanation = fmt.Sprintf("O numerador é \\(-%d(2x + %d)/(%d^2(x + %d)^2)\\). Dividindo por x, resta \\(-2/%d^3 = -1/%d\\) no limite.", b, b, b, b, b, answer)
		}
	default:
		if rand.Intn(2) == 0 {
			question = fmt.Sprintf("Calcule \\(\\lim_{x→0}(1/(x - %d) + 1/%d)/x\\). O limite é \\(-1/k\\). Qual é o valor de k? (digite um número)", a, a)
			explanation = fmt.Sprintf("O numerador é \\(x/(%d(x - %d))\\). Dividindo por x, resta \\(1/(%d(x - %d))\\), cujo limite é \\(-1/%d\\).", a, a, a, a, a*a)
		} else {
			// The mirror-image difference quotient is positive, so the sign in
			// the question changes but the denominator k is still a squared.
			question = fmt.Sprintf("Calcule \\(\\lim_{x→0}(1/(%d - x) - 1/%d)/x\\). O limite é \\(1/k\\). Qual é o valor de k? (digite um número)", a, a)
			explanation = fmt.Sprintf("O numerador é \\(x/(%d(%d - x))\\). Dividindo por x, resta \\(1/(%d(%d - x))\\), cujo limite é \\(1/%d\\).", a, a, a, a, a*a)
		}
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": strconv.Itoa(answer)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Limits with absolute values
// ---------------------------------------------------------------------------

type absoluteValueLimitGen struct{}

func (g *absoluteValueLimitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := randRange(ctx.Difficulty, 1, 20)
	// The mirrored quotient |x-a|/(a-x) reverses which side is positive, so a
	// branch that fixes the side still asks about a different function.
	mirrored := rand.Intn(2) == 0

	var question, explanation string
	var answer int
	form := "quotient"
	switch kp {
	case 1:
		answer = -1
		if mirrored {
			answer = 1
		}
		form := "|x - %d|/(x - %d)"
		if mirrored {
			form = "|x - %d|/(%d - x)"
		}
		question = fmt.Sprintf("Para \\(f(x) = "+form+"\\), qual é o limite lateral à esquerda quando \\(x → %d\\)? (digite um número)", a, a, a)
		if mirrored {
			explanation = fmt.Sprintf("Para \\(x < %d\\), \\(|x - %d| = %d - x\\), então o quociente é 1 em todo o lado esquerdo.", a, a, a)
		} else {
			explanation = fmt.Sprintf("Para \\(x < %d\\), \\(|x - %d| = -(x - %d)\\), então o quociente é -1 em todo o lado esquerdo.", a, a, a)
		}
	case 2:
		answer = 1
		if mirrored {
			answer = -1
		}
		form := "|x - %d|/(x - %d)"
		if mirrored {
			form = "|x - %d|/(%d - x)"
		}
		question = fmt.Sprintf("Para \\(f(x) = "+form+"\\), qual é o limite lateral à direita quando \\(x → %d\\)? (digite um número)", a, a, a)
		if mirrored {
			explanation = fmt.Sprintf("Para \\(x > %d\\), \\(|x - %d| = x - %d\\), então o quociente é -1 em todo o lado direito.", a, a, a)
		} else {
			explanation = fmt.Sprintf("Para \\(x > %d\\), \\(|x - %d| = x - %d\\), então o quociente é 1 em todo o lado direito.", a, a, a)
		}
	default:
		switch rand.Intn(3) {
		case 0:
			form = "jump"
			question = fmt.Sprintf("Para \\(f(x) = |x - %d|/(x - %d)\\), o limite bilateral quando \\(x → %d\\) existe? Digite 1 para sim e 0 para não.", a, a, a)
			explanation = "O limite à esquerda é -1 e o limite à direita é 1. Eles são diferentes, então o limite bilateral não existe."
		case 1:
			// The absolute value itself is continuous, so this limit exists even
			// though the quotient above jumps.
			answer = 0
			form = "continuous"
			question = fmt.Sprintf("Para \\(f(x) = |x - %d|\\), qual é o limite bilateral quando \\(x → %d\\)? (digite um número)", a, a)
			explanation = fmt.Sprintf("O valor absoluto é contínuo em \\(x = %d\\), então o limite é \\(f(%d) = 0\\).", a, a)
		default:
			// Away from the corner the ratio of the two absolute values is
			// identically one, so the hole does not affect the limit.
			answer = 1
			form = "ratio"
			question = fmt.Sprintf("Para \\(f(x) = |x - %d|/|x - %d|\\) com \\(x \\ne %d\\), qual é o limite bilateral quando \\(x → %d\\)? (digite um número)", a, a, a, a)
			explanation = "Em todo ponto diferente do vértice, os dois valores absolutos coincidem, então o quociente é 1 e o limite é 1."
		}
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "mirrored": strconv.FormatBool(mirrored), "form": form},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Slopes of normal lines
// ---------------------------------------------------------------------------

type normalLineGen struct{}

func (g *normalLineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := randRange(ctx.Difficulty, 1, 15)

	var question, explanation string
	answer := 2 * a
	fn := "x^2"
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			question = fmt.Sprintf("Para \\(f(x) = x^2\\), qual é o coeficiente angular da reta tangente em \\(x = %d\\)? (digite um número)", a)
			explanation = fmt.Sprintf("\\(f'(x) = 2x\\), então em \\(x = %d\\) o coeficiente angular da tangente é %d.", a, 2*a)
		} else {
			fn = "x^3"
			answer = 3 * a * a
			question = fmt.Sprintf("Para \\(f(x) = x^3\\), qual é o coeficiente angular da reta tangente em \\(x = %d\\)? (digite um número)", a)
			explanation = fmt.Sprintf("\\(f'(x) = 3x^2\\), então em \\(x = %d\\) o coeficiente angular da tangente é \\(3·%d^2 = %d\\).", a, a, answer)
		}
	case 2:
		if rand.Intn(2) == 0 {
			question = fmt.Sprintf("Para \\(f(x) = x^2\\) em \\(x = %d\\), a reta normal tem coeficiente angular \\(-1/k\\). Qual é o valor de k? (digite um número)", a)
			explanation = fmt.Sprintf("O coeficiente angular da tangente é \\(2·%d = %d\\). O coeficiente angular da normal é o oposto do inverso, \\(-1/%d\\), então \\(k = %d\\).", a, 2*a, 2*a, 2*a)
		} else {
			fn = "x^2+x"
			answer = 2*a + 1
			question = fmt.Sprintf("Para \\(f(x) = x^2 + x\\) em \\(x = %d\\), a reta normal tem coeficiente angular \\(-1/k\\). Qual é o valor de k? (digite um número)", a)
			explanation = fmt.Sprintf("\\(f'(x) = 2x + 1\\), então o coeficiente angular da tangente em \\(x = %d\\) é \\(2·%d + 1 = %d\\). O coeficiente angular da normal é \\(-1/%d\\).", a, a, answer, answer)
		}
	default:
		if rand.Intn(2) == 0 {
			fn = "x^3"
			answer = 3 * a * a
			question = fmt.Sprintf("Para \\(f(x) = x^3\\) em \\(x = %d\\), a reta normal tem coeficiente angular \\(-1/k\\). Qual é o valor de k? (digite um número)", a)
			explanation = fmt.Sprintf("\\(f'(x) = 3x^2\\), então o coeficiente angular da tangente em \\(x = %d\\) é \\(3·%d^2 = %d\\). O coeficiente angular da normal é \\(-1/%d\\).", a, a, answer, answer)
		} else {
			fn = "x^4"
			answer = 4 * a * a * a
			question = fmt.Sprintf("Para \\(f(x) = x^4\\) em \\(x = %d\\), a reta normal tem coeficiente angular \\(-1/k\\). Qual é o valor de k? (digite um número)", a)
			explanation = fmt.Sprintf("\\(f'(x) = 4x^3\\), então o coeficiente angular da reta tangente em \\(x = %d\\) é \\(4·%d^3 = %d\\). O coeficiente angular da reta normal é \\(-1/%d\\).", a, a, answer, answer)
		}
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "function": fn},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Derivatives of piecewise functions
// ---------------------------------------------------------------------------

type piecewiseDerivativeGen struct{}

func (g *piecewiseDerivativeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	boundary := rand.Intn(4) + 1
	a := rand.Intn(5) + 1
	c := rand.Intn(5) + 1
	b := rand.Intn(9) - 4
	d := rand.Intn(9) - 4
	if kp == 3 {
		c = a
		d = (a-c)*boundary + b
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = a
		question = fmt.Sprintf("Para \\(f(x) = %s\\) quando \\(x < %d\\), e \\(f(x) = %s\\) quando \\(x ≥ %d\\), qual é a derivada à esquerda em \\(x = %d\\)? (digite um número)",
			formatCalcLine(a, b), boundary, formatCalcLine(c, d), boundary, boundary)
		explanation = fmt.Sprintf("O ramo da esquerda tem coeficiente angular %d, então a derivada à esquerda é %d.", a, a)
	case 2:
		answer = c
		question = fmt.Sprintf("Para \\(f(x) = %s\\) quando \\(x < %d\\), e \\(f(x) = %s\\) quando \\(x ≥ %d\\), qual é a derivada à direita em \\(x = %d\\)? (digite um número)",
			formatCalcLine(a, b), boundary, formatCalcLine(c, d), boundary, boundary)
		explanation = fmt.Sprintf("O ramo da direita tem coeficiente angular %d, então a derivada à direita é %d.", c, c)
	case 3:
		answer = b
		question = fmt.Sprintf("Para \\(f(x) = %s\\) quando \\(x < %d\\), e \\(f(x) = %s + c\\) quando \\(x ≥ %d\\), qual valor de c torna f diferenciável em \\(x = %d\\)? (digite um número)",
			formatCalcLine(a, b), boundary, formatCalcLine(a, 0), boundary, boundary)
		explanation = fmt.Sprintf("Em \\(x = %d\\) os ramos devem se encontrar: \\(%d·%d + (%d) = %d·%d + c\\), então c = %d. Seus coeficientes angulares já são ambos %d.", boundary, a, boundary, b, a, boundary, b, a)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "boundary": strconv.Itoa(boundary),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Fence optimization
// ---------------------------------------------------------------------------

type fenceOptimizationGen struct{}

func (g *fenceOptimizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	k := randRange(ctx.Difficulty, 2, 25)
	perimeter := 4 * k
	// Two pen layouts share the same fence budget: three sides against a river,
	// or a divided pen whose river side and internal divider both need fence.
	divided := rand.Intn(2) == 0
	width := k
	length := 2 * k
	area := 2 * k * k
	layout := "Um cercado retangular é construído junto a um rio, então apenas três lados precisam de cerca."
	if divided {
		length = k
		area = k * k
		layout = "Um cercado retangular é construído junto a um rio com uma cerca interna paralela ao rio, dividindo-o em duas faixas iguais."
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = width
		question = fmt.Sprintf("%s A cerca tem %d metros de comprimento. Qual largura perpendicular ao rio maximiza a área? (digite um número)", layout, perimeter)
		explanation = fmt.Sprintf("Se os dois lados perpendiculares ao rio são x, o trecho cercado paralelo ao rio é \\(%d - 2x\\). A área \\(A = x(%d - 2x)\\) é maximizada em \\(x = %d/4 = %d\\).", perimeter, perimeter, perimeter, width)
	case 2:
		answer = length
		question = fmt.Sprintf("%s A cerca tem %d metros de comprimento. Na área máxima, qual é o comprimento do lado paralelo ao rio? (digite um número)", layout, perimeter)
		if divided {
			explanation = fmt.Sprintf("A largura perpendicular ótima é \\(%d/4 = %d\\), e o trecho paralelo também é %d porque os dois lados paralelos cercados dividem o orçamento igualmente.", perimeter, width, length)
		} else {
			explanation = fmt.Sprintf("A largura perpendicular ótima é \\(%d/4 = %d\\), então o lado paralelo é \\(%d - 2(%d) = %d\\).", perimeter, width, perimeter, width, length)
		}
	default:
		answer = area
		question = fmt.Sprintf("%s A cerca tem %d metros de comprimento. Qual é a área máxima? (digite um número)", layout, perimeter)
		explanation = fmt.Sprintf("O ótimo tem largura %d e comprimento %d, então a área máxima é \\(%d × %d = %d\\).", width, length, width, length, area)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"perimeter": strconv.Itoa(perimeter), "width": strconv.Itoa(width), "length": strconv.Itoa(length), "area": strconv.Itoa(area), "divided": strconv.FormatBool(divided)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Revenue optimization
// ---------------------------------------------------------------------------

type revenueOptimizationGen struct{}

func (g *revenueOptimizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	b := rand.Intn(3) + 1
	k := rand.Intn(5) + 2
	price := b * k
	intercept := 2 * b * b * k
	quantity := b * b * k
	revenue := b * b * b * k * k

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = price
		question = fmt.Sprintf("A demanda é \\(q = %s\\), onde p é o preço. Qual preço maximiza a receita? (digite um número)", demandText(intercept, b))
		explanation = fmt.Sprintf("A receita é \\(R = p(%d - %dp)\\). Sua derivada é zero em \\(p = %d/(2·%d) = %d\\).", intercept, b, intercept, b, price)
	case 2:
		answer = quantity
		question = fmt.Sprintf("A demanda é \\(q = %s\\). No preço que maximiza a receita, qual quantidade é vendida? (digite um número)", demandText(intercept, b))
		explanation = fmt.Sprintf("O preço ótimo é %d, então \\(q = %d - %d(%d) = %d\\).", price, intercept, b, price, quantity)
	default:
		answer = revenue
		question = fmt.Sprintf("A demanda é \\(q = %s\\). Qual é a receita máxima? (digite um número)", demandText(intercept, b))
		explanation = fmt.Sprintf("No preço ótimo %d a quantidade é %d, então a receita é \\(%d × %d = %d\\).", price, quantity, price, quantity, revenue)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"b": strconv.Itoa(b), "intercept": strconv.Itoa(intercept), "price": strconv.Itoa(price), "quantity": strconv.Itoa(quantity), "revenue": strconv.Itoa(revenue)},
		KPOrdinal:   kp,
	}
}

func demandText(intercept, b int) string {
	if b == 1 {
		return fmt.Sprintf("%d - p", intercept)
	}
	return fmt.Sprintf("%d - %dp", intercept, b)
}

// ---------------------------------------------------------------------------
// Related rates: sliding ladder
// ---------------------------------------------------------------------------

type ladderRateGen struct{}

func (g *ladderRateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	type triple struct{ x, y, l int }
	triples := []triple{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {9, 12, 15}}
	t := triples[rand.Intn(len(triples))]
	// The primitive triple is scaled and the sliding rate is a multiple of the
	// base distance, which keeps every speed an integer.
	scale := randRange(ctx.Difficulty, 1, 3)
	factor := randRange(ctx.Difficulty, 1, 4)
	t.x *= scale
	t.y *= scale
	t.l *= scale

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		rate := t.x * factor
		answer = t.y * factor
		question = fmt.Sprintf("Uma escada de %d pés se apoia em uma parede com sua base a %d pés da parede. O topo desliza para baixo a %d pés por segundo. Com que velocidade a base se afasta da parede? (digite um número)", t.l, t.x, rate)
		explanation = fmt.Sprintf("Com \\(x^2 + y^2 = %d^2\\), derivando obtém-se \\(x dx/dt + y dy/dt = 0\\). Aqui \\(y = %d\\) e \\(dy/dt = -%d\\), então \\(dx/dt = \\) %d pés por segundo.", t.l, t.y, rate, answer)
	case 2:
		if rand.Intn(2) == 0 {
			answer = 1
			question = fmt.Sprintf("Uma escada de %d pés se apoia com sua base a %d pés da parede e o topo a %d pés de altura. O topo desce enquanto a base permanece no chão. Digite 1 se a base se afasta da parede e -1 se ela se aproxima da parede.", t.l, t.x, t.y)
			explanation = "À medida que o topo desce, a base deve se afastar da parede para manter o comprimento da escada constante, então o sinal é positivo."
		} else {
			answer = -1
			question = fmt.Sprintf("Uma escada de %d pés se apoia com sua base a %d pés da parede e o topo a %d pés de altura. O topo é empurrado para cima enquanto a base permanece no chão. Digite 1 se a base se afasta da parede e -1 se ela se aproxima da parede.", t.l, t.x, t.y)
			explanation = "À medida que o topo sobe, a base deve se aproximar da parede para manter o comprimento da escada constante, então o sinal é negativo."
		}
	default:
		rate := t.y * factor
		answer = t.x * factor
		question = fmt.Sprintf("Uma escada de %d pés tem sua base a %d pés da parede e se move para fora a %d pés por segundo. Com que velocidade o topo desliza para baixo? (digite um número)", t.l, t.x, rate)
		explanation = fmt.Sprintf("\\(x^2 + y^2 = %d^2\\) dá \\(x dx/dt + y dy/dt = 0\\). Com \\(y = %d\\) e \\(dx/dt = %d\\), o topo se move a %d pés por segundo.", t.l, t.y, rate, answer)
	}

	facts := map[string]string{"x": strconv.Itoa(t.x), "y": strconv.Itoa(t.y), "ladder": strconv.Itoa(t.l), "factor": strconv.Itoa(factor)}
	if kp == 2 {
		facts["sign"] = strconv.Itoa(answer)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Related rates: conical tank
// ---------------------------------------------------------------------------

type coneRateGen struct{}

func (g *coneRateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	// The tank's surface radius is either half or one third of its depth. The
	// rate coefficient c = h^2 dh / ratio^2 is an integer because h is a
	// multiple of the radius ratio.
	ratio := 2
	h := 2 * randRange(ctx.Difficulty, 1, 6)
	if rand.Intn(2) == 0 {
		ratio = 3
		h = 3 * randRange(ctx.Difficulty, 1, 5)
	}
	dh := randRange(ctx.Difficulty, 1, 8)
	c := h * h * dh / (ratio * ratio)
	relation := "half"
	if ratio == 3 {
		relation = "um terço"
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = dh
		question = fmt.Sprintf("A água flui para um cone a %dπ unidades cúbicas por minuto. O raio da superfície da água é %s sua profundidade. Quando a profundidade é %d, com que velocidade a profundidade sobe? (digite um número)", c, relation, h)
		explanation = fmt.Sprintf("Com \\(r = h/%d\\), \\(V = πh^3/%d\\) e \\(dV/dt = (πh^2/%d) dh/dt\\). Assim \\(%dπ = (π·%d/%d) dh/dt\\), então \\(dh/dt = %d\\).", ratio, 3*ratio*ratio, ratio*ratio, c, h*h, ratio*ratio, dh)
	case 2:
		answer = c
		question = fmt.Sprintf("Um tanque cônico tem raio da superfície %s sua profundidade. Quando a profundidade é %d e sobe a %d unidades por minuto, a que taxa a água entra, em unidades de π unidades cúbicas por minuto? (insira o coeficiente de π)", relation, h, dh)
		explanation = fmt.Sprintf("\\(dV/dt = (πh^2/%d) dh/dt = (π·%d/%d)(%d) = %dπ\\), então o coeficiente é %d.", ratio*ratio, h*h, ratio*ratio, dh, c, c)
	default:
		answer = h
		question = fmt.Sprintf("Um tanque cônico tem raio da superfície %s sua profundidade. A água entra a %dπ unidades cúbicas por minuto e, em certa profundidade, o nível da água sobe a %d unidades por minuto. Qual é essa profundidade? (insira um número)", relation, c, dh)
		explanation = fmt.Sprintf("\\(V = πh^3/%d\\) dá \\(dV/dt = (πh^2/%d) dh/dt\\). Então \\(%dπ = (πh^2/%d)(%d)\\), o que dá \\(h^2 = %d\\) e \\(h = %d\\).", 3*ratio*ratio, ratio*ratio, c, ratio*ratio, dh, h*h, h)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"h": strconv.Itoa(h), "c": strconv.Itoa(c), "dh": strconv.Itoa(dh), "ratio": strconv.Itoa(ratio)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Total distance from velocity
// ---------------------------------------------------------------------------

type totalDistanceGen struct{}

func (g *totalDistanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := 2 * randRange(ctx.Difficulty, 1, 12)
	b := a + 2*randRange(ctx.Difficulty, 1, 8)
	left := a * a / 2
	right := (b - a) * (b - a) / 2

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = a
		question = fmt.Sprintf("Uma partícula tem velocidade \\(v(t) = t - %d\\) em \\([0, %d]\\). Em que instante ela inverte o sentido? (insira um número)", a, b)
		explanation = fmt.Sprintf("\\(v(t) = 0\\) em \\(t = %d\\), e a velocidade muda de sinal nesse ponto.", a)
	case 2:
		answer = left
		question = fmt.Sprintf("Uma partícula tem velocidade \\(v(t) = t - %d\\) em \\([0, %d]\\). Que distância ela percorre enquanto \\(v ≤ 0\\)? (insira um número)", a, b)
		explanation = fmt.Sprintf("Em \\([0, %d]\\) o módulo da velocidade é \\(%d - t\\), então a distância é \\(\\int_0^{%d}(%d - t)dt = %d\\).", a, a, a, a, left)
	default:
		answer = left + right
		question = fmt.Sprintf("Uma partícula tem velocidade \\(v(t) = t - %d\\) em \\([0, %d]\\). Qual é a distância total percorrida? (insira um número)", a, b)
		explanation = fmt.Sprintf("O movimento inverte em \\(t = %d\\). As duas distâncias são %d e %d, então o total é %d.", a, left, right, left+right)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "distance": strconv.Itoa(left + right)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Integrals of piecewise functions
// ---------------------------------------------------------------------------

type piecewiseIntegralGen struct{}

func (g *piecewiseIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := rand.Intn(6) + 1
	b := rand.Intn(6) + 1
	c := rand.Intn(5) + 1
	d := c + rand.Intn(4) + 1
	left := a * c
	right := b * (d - c)

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = left
		question = fmt.Sprintf("Para \\(f(x) = %d\\) quando \\(x < %d\\) e \\(f(x) = %d\\) quando \\(x ≥ %d\\), qual é \\(\\int_0^{%d} f(x)dx\\)? (insira um número)", a, c, b, c, c)
		explanation = fmt.Sprintf("Em \\([0, %d]\\) a função é constantemente %d, então a integral é \\(%d × %d = %d\\).", c, a, a, c, left)
	case 2:
		answer = right
		question = fmt.Sprintf("Para \\(f(x) = %d\\) quando \\(x < %d\\) e \\(f(x) = %d\\) quando \\(x ≥ %d\\), qual é \\(\\int_%d^{%d} f(x)dx\\)? (insira um número)", a, c, b, c, c, d)
		explanation = fmt.Sprintf("Em \\([%d, %d]\\) a função é constantemente %d, então a integral é \\(%d × %d = %d\\).", c, d, b, b, d-c, right)
	default:
		answer = left + right
		question = fmt.Sprintf("Para \\(f(x) = %d\\) quando \\(x < %d\\) e \\(f(x) = %d\\) quando \\(x ≥ %d\\), qual é \\(\\int_0^{%d} f(x)dx\\)? (insira um número)", a, c, b, c, d)
		explanation = fmt.Sprintf("Divida em %d: a parte da esquerda é %d e a da direita é %d, então o total é %d.", c, left, right, left+right)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Integrals of absolute value
// ---------------------------------------------------------------------------

type absoluteIntegralGen struct{}

func (g *absoluteIntegralGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := 2 * randRange(ctx.Difficulty, 1, 12) // even, so half-integers stay whole
	shift := randRange(ctx.Difficulty, 0, 10)

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = a * a
		if shift == 0 {
			question = fmt.Sprintf("Qual é \\(\\int_{-%d}^{%d} |x|dx\\)? (insira um número)", a, a)
			explanation = fmt.Sprintf("Por simetria, a integral é o dobro da metade \\(\\int_0^{%d}x dx = %d/2\\), então o total é %d.", a, a*a, a*a)
		} else {
			question = fmt.Sprintf("Qual é \\(\\int_{%d}^{%d} |x - %d|dx\\)? (insira um número)", shift-a, shift+a, shift)
			explanation = fmt.Sprintf("Desloque o centro para a origem. A integral se torna \\(\\int_{-%d}^{%d}|u|du\\), que é o dobro da metade \\(\\int_0^{%d}u du = %d/2\\), então o total é %d.", a, a, a, a*a, a*a)
		}
	case 2:
		if shift == 0 {
			answer = a * a / 2
			question = fmt.Sprintf("Qual é \\(\\int_0^{%d} |x|dx\\)? (insira um número)", a)
			explanation = fmt.Sprintf("Em \\([0, %d]\\), \\(|x| = x\\), então a integral é \\(%d^2/2 = %d\\).", a, a, answer)
		} else {
			answer = a*a/2 + shift*a
			question = fmt.Sprintf("Qual é \\(\\int_0^{%d} |x + %d|dx\\)? (insira um número)", a, shift)
			explanation = fmt.Sprintf("Em \\([0, %d]\\) o argumento é não negativo, então \\(|x + %d| = x + %d\\). A integral é \\(%d^2/2 + %d·%d = %d\\).", a, shift, shift, a, shift, a, answer)
		}
	default:
		answer = a * a / 2
		if shift == 0 {
			question = fmt.Sprintf("Qual é \\(\\int_{-%d}^0 |x|dx\\)? (insira um número)", a)
			explanation = fmt.Sprintf("Em \\([-%d, 0]\\), \\(|x| = -x\\), então a integral é \\(%d^2/2 = %d\\).", a, a, answer)
		} else {
			answer = a*a/2 + a*shift
			question = fmt.Sprintf("Qual é \\(\\int_{%d}^{%d} |x|dx\\)? (insira um número)", -a-shift, -shift)
			explanation = fmt.Sprintf("O intervalo está à esquerda da origem, onde \\(|x| = -x\\). Então \\(\\int_{%d}^{%d}(-x)dx = \\frac{(%d)^2 - (%d)^2}{2} = %d\\).", -a-shift, -shift, a+shift, shift, answer)
		}
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "area": strconv.Itoa(a * a), "shift": strconv.Itoa(shift)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Accumulation functions
// ---------------------------------------------------------------------------

type accumulationGen struct{}

func (g *accumulationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	a := rand.Intn(4) + 1
	b := a + rand.Intn(6) + 1

	var question, explanation string
	var answer int
	solveX := 0
	target := 0
	switch kp {
	case 1:
		answer = b*b - a*a
		question = fmt.Sprintf("Seja \\(F(x) = \\int_%d^x 2t\\,dt\\). Qual é \\(F(%d)\\)? (insira um número)", a, b)
		explanation = fmt.Sprintf("\\(F(x) = x^2 - %d^2\\), então \\(F(%d) = %d - %d = %d\\).", a, b, b*b, a*a, answer)
	case 2:
		answer = 2 * b
		question = fmt.Sprintf("Seja \\(F(x) = \\int_%d^x 2t\\,dt\\). Qual é \\(F'(%d)\\)? (insira um número)", a, b)
		explanation = fmt.Sprintf("Pelo Teorema Fundamental do Cálculo, \\(F'(x) = 2x\\), então \\(F'(%d) = %d\\).", b, 2*b)
	default:
		c := a + rand.Intn(4) + 1
		solveX = c
		answer = c
		v := c*c - a*a
		target = v
		question = fmt.Sprintf("Seja \\(F(x) = \\int_%d^x 2t\\,dt\\). Para qual \\(x > %d\\) tem-se \\(F(x) = %d\\)? (insira um número)", a, a, v)
		explanation = fmt.Sprintf("\\(F(x) = x^2 - %d\\), então \\(x^2 = %d + %d = %d\\) e \\(x = %d\\).", a*a, v, a*a, c*c, c)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "solve_x": strconv.Itoa(solveX), "target": strconv.Itoa(target)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Motion problems
// ---------------------------------------------------------------------------

type motionGen struct{}

func (g *motionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	b := rand.Intn(5)
	a := rand.Intn(4)
	c := a + rand.Intn(5) + 1
	velocity := 2*c + b
	displacement := (c*c - a*a) + b*(c-a)
	average := (c + a) + b

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = velocity
		question = fmt.Sprintf("Uma partícula tem posição \\(s(t) = t^2 + %dt\\). Qual é sua velocidade em \\(t = %d\\)? (insira um número)", b, c)
		explanation = fmt.Sprintf("\\(v(t) = s'(t) = 2t + %d\\), então \\(v(%d) = %d\\).", b, c, velocity)
	case 2:
		answer = displacement
		question = fmt.Sprintf("Uma partícula tem posição \\(s(t) = t^2 + %dt\\). Qual é o seu deslocamento de \\(t = %d\\) a \\(t = %d\\)? (insira um número)", b, a, c)
		explanation = fmt.Sprintf("\\(s(%d) - s(%d) = (%d + %d) - (%d + %d) = %d\\).", c, a, c*c, b*c, a*a, b*a, displacement)
	default:
		answer = average
		question = fmt.Sprintf("Uma partícula tem posição \\(s(t) = t^2 + %dt\\). Qual é a sua velocidade média em \\([%d, %d]\\)? (insira um número)", b, a, c)
		explanation = fmt.Sprintf("A velocidade média é o deslocamento dividido pelo tempo decorrido: \\(%d/%d = %d\\).", displacement, c-a, average)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)},
		KPOrdinal:   kp,
	}
}
