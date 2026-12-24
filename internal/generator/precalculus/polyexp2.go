package precalculus

// The second precalculus block: polynomial theory, the oblique case, logarithms and interest,
// composition, and the distance formula.
//
// The first block covered what a zero is and how to find one. These are what the zeros tell you: a
// zero's multiplicity (how the graph meets the axis), Descartes' rule (how many positive ones to
// expect), the conjugate-root theorem (why the non-real ones come in pairs), and the oblique
// asymptote a rational function has when its numerator's degree is exactly one higher. The rest fill
// gaps the first block left: solving a logarithmic equation, compounding interest, composing two
// functions, and the distance between two points.
//
// Every answer is an integer by construction, as in the first block.
import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// smallInt lives in polyexp.go; this file uses it rather than defining a second copy.

// zerosMultiplicityGen asks for the multiplicity of one factor of a factored polynomial.
type zerosMultiplicityGen struct{}

func (g *zerosMultiplicityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(-4, 4)
	b := smallInt(-4, 4)
	if b == a {
		b = a + 1
	}
	k := 2 + rand.Intn(2+int(ctx.Difficulty*2)) // 2..5
	m := 1 + rand.Intn(2)
	return generator.Problem{
		Question: fmt.Sprintf("O polinômio \\(p(x) = (x - %d)^{%d}(x - %d)^{%d}\\) tem um zero em \\(x = %d\\). Qual é a sua multiplicidade?", a, k, b, m, a),
		Answer:   fmt.Sprintf("%d", k),
		Explanation: fmt.Sprintf("A multiplicidade de um zero é o expoente do seu fator, que é %d. O gráfico toca o eixo de forma achatada, como uma multiplicidade par proporciona, em vez de atravessá-lo.",
			k),
		Facts: map[string]string{"multiplicity": fmt.Sprintf("%d", k)},
	}
}

// descartesGen counts the sign changes in a polynomial's coefficients, which bounds its positive
// real roots.
type descartesGen struct{}

func (g *descartesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 3 + rand.Intn(1+int(ctx.Difficulty*2)) // 3 or 4 coefficients
	coeffs := make([]int, n)
	for i := range coeffs {
		c := smallInt(1, 6)
		if rand.Intn(2) == 0 {
			c = -c
		}
		coeffs[i] = c
	}
	changes := 0
	for i := 1; i < n; i++ {
		if (coeffs[i] > 0) != (coeffs[i-1] > 0) {
			changes++
		}
	}
	var poly []string
	for i, c := range coeffs {
		deg := n - 1 - i
		switch {
		case deg == 0:
			poly = append(poly, fmt.Sprintf("%d", c))
		case deg == 1:
			poly = append(poly, fmt.Sprintf("%dx", c))
		default:
			poly = append(poly, fmt.Sprintf("%dx^%d", c, deg))
		}
	}
	// Join the terms rather than accumulating into a string: appending inside a loop is quadratic in
	// the number of terms, which internal/lint flags, and there is no reason to pay it here.
	terms := make([]string, 0, len(poly))
	terms = append(terms, poly[0])
	for _, p := range poly[1:] {
		if p[0] == '-' {
			terms = append(terms, "- "+p[1:])
		} else {
			terms = append(terms, "+ "+p)
		}
	}
	joined := strings.Join(terms, " ")
	return generator.Problem{
		Question: fmt.Sprintf("A regra de sinais de Descartes conta as mudanças de sinal nos coeficientes de \\(p(x)\\). Para \\(p(x) = %s\\), quantas mudanças de sinal há?", joined),
		Answer:   fmt.Sprintf("%d", changes),
		Explanation: fmt.Sprintf("Lendo os coeficientes em ordem e contando onde o sinal muda, obtém-se %d mudanças, então o polinômio tem no máximo %d raízes reais positivas, e a contagem é reduzida por um número par a partir daí.",
			changes, changes),
		Facts: map[string]string{"changes": fmt.Sprintf("%d", changes)},
	}
}

// complexConjugateGen uses the conjugate-root theorem to recover a coefficient.
type complexConjugateGen struct{}

func (g *complexConjugateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 3+int(ctx.Difficulty*3))
	b := smallInt(1, 3+int(ctx.Difficulty*3))
	// roots a + bi and a - bi give x^2 - 2a x + (a^2 + b^2).
	return generator.Problem{
		Question: fmt.Sprintf("Um polinômio com coeficientes reais tem \\(%d + %di\\) como raiz. Ele também tem o conjugado como raiz. Qual é o coeficiente de \\(x\\) no fator quadrático \\(x^2 + Bx + C\\) construído a partir desse par?", a, b),
		Answer:   fmt.Sprintf("%d", -2*a),
		Explanation: fmt.Sprintf("O quadrático com essas duas raízes é (x - (%d + %di))(x - (%d - %di)) = x^2 - %dx + %d, então o coeficiente de x é %d.",
			a, b, a, b, 2*a, a*a+b*b, -2*a),
		Facts: map[string]string{"B": fmt.Sprintf("%d", -2*a)},
	}
}

// obliqueAsymptoteGen asks for the slope of an oblique asymptote, which is the quotient's leading
// coefficient.
type obliqueAsymptoteGen struct{}

func (g *obliqueAsymptoteGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 2+int(ctx.Difficulty*3))
	b := smallInt(-4, 4)
	c := smallInt(-5, 5)
	d := smallInt(1, 3+int(ctx.Difficulty*3))
	return generator.Problem{
		Question: fmt.Sprintf("A função \\(f(x) = \\frac{%dx^2 + %dx + %d}{x + %d}\\) tem uma assíntota oblíqua. Qual é o seu coeficiente angular?", a, b, c, d),
		Answer:   fmt.Sprintf("%d", a),
		Explanation: fmt.Sprintf("A divisão dá um quociente linear com coeficiente líder %d, e o resto se anula para x grande, então a assíntota oblíqua é \\(y = %dx + \\text{uma constante}\\) e seu coeficiente angular é %d.",
			a, a, a),
		Facts: map[string]string{"slope": fmt.Sprintf("%d", a)},
	}
}

// logEquationGen solves a logarithmic equation whose argument is an exact power of the base.
type logEquationGen struct{}

func (g *logEquationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	basePool := []int{2, 3, 5, 10}
	if tier == 1 {
		basePool = []int{2, 3, 4, 5, 6, 10}
	} else if tier == 2 {
		basePool = []int{2, 3, 4, 5, 6, 7, 8, 10}
	}
	var base, k, v int
	var q, ex string
	for {
		base = basePool[rand.Intn(len(basePool))]
		kMin := 2
		kMax := 3 + tier
		if base >= 8 {
			kMax = 3
		}
		k = smallInt(kMin, kMax)
		v = 1
		for i := 0; i < k; i++ {
			v *= base
		}
		ansStr := strconv.Itoa(v)
		q = fmt.Sprintf("Resolva \\(\\log_{%d} x = %d\\) para \\(x\\).", base, k)
		if v == base || v == k || containsWord(q, ansStr) {
			continue
		}
		ex = fmt.Sprintf("Pela definição de logaritmo, a equação logarítmica \\(\\log_b(x) = k\\) converte-se diretamente para a forma exponencial \\(x = b^k\\). Identifique a base \\(b = %d\\) e o expoente \\(k = %d\\), reescrevendo a equação como \\(x = %d^{%d}\\). Calcule a potência para encontrar \\(x\\): \\(%d^{%d} = %d\\). Assim, \\(x = %d\\).",
			base, k, base, k, base, k, v, v)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(v),
		Explanation: ex,
		Facts: map[string]string{
			"base":     strconv.Itoa(base),
			"exponent": strconv.Itoa(k),
			"x":        strconv.Itoa(v),
			"answer":   strconv.Itoa(v),
		},
	}
}

// compoundInterestGen uses a rate whose factor is a simple fraction, and a principal divisible by
// the denominator to that power, so the amount stays whole.
type compoundInterestGen struct{}

func (g *compoundInterestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rates := []struct {
		percent, num, den int
	}{{100, 2, 1}, {50, 3, 2}, {25, 5, 4}}
	r := rates[rand.Intn(len(rates))]
	t := 1 + rand.Intn(2+int(ctx.Difficulty*2))
	base := 1
	for i := 0; i < t; i++ {
		base *= r.den
	}
	principal := base * smallInt(1, 4+int(ctx.Difficulty*4))
	total := principal
	for i := 0; i < t; i++ {
		total = total / r.den * r.num
	}
	return generator.Problem{
		Question: fmt.Sprintf("%d reais são investidos a %d%% de juros compostos uma vez ao ano. Quanto valem após %d ano(s)?", principal, r.percent, t),
		Answer:   fmt.Sprintf("%d", total),
		Explanation: fmt.Sprintf("A cada ano o saldo é multiplicado por %d/%d, então após %d ano(s) o montante é %d * (%d/%d)^%d = %d.",
			r.num, r.den, t, principal, r.num, r.den, t, total),
		Facts: map[string]string{"amount": fmt.Sprintf("%d", total)},
	}
}

// compositionValueGen evaluates a composition at a point.
type compositionValueGen struct{}

func (g *compositionValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 3+int(ctx.Difficulty*3))
	b := smallInt(-5, 5)
	c := smallInt(-3, 3)
	d := smallInt(-5, 5)
	k := smallInt(-3, 3+int(ctx.Difficulty*3))
	v := a*(c*k+d) + b
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x) = %dx + %d\\) e \\(g(x) = %dx + %d\\), calcule \\((f \\circ g)(%d)\\).", a, b, c, d, k),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("Componha de dentro para fora: g(%d) = %d*%d + %d = %d, então f disso é %d*%d + %d = %d.",
			k, c, k, d, c*k+d, a, c*k+d, b, v),
		Facts: map[string]string{"value": fmt.Sprintf("%d", v)},
	}
}

// distanceGen uses a Pythagorean offset so the distance comes out whole.
type distanceGen struct{}

func (g *distanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	triples := [][3]int{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}, {8, 15, 17}}
	tr := triples[rand.Intn(len(triples))]
	x1 := smallInt(-5, 5)
	y1 := smallInt(-5, 5)
	sx, sy := 1, 1
	if rand.Intn(2) == 0 {
		sx = -1
	}
	if rand.Intn(2) == 0 {
		sy = -1
	}
	x2, y2 := x1+sx*tr[0], y1+sy*tr[1]
	return generator.Problem{
		Question: fmt.Sprintf("Encontre a distância entre \\((%d,%d)\\) e \\((%d,%d)\\).", x1, y1, x2, y2),
		Answer:   fmt.Sprintf("%d", tr[2]),
		Explanation: fmt.Sprintf("A fórmula da distância é o teorema de Pitágoras aplicado às diferenças de coordenadas: a diferença horizontal é %d e a vertical é %d, então a distância é sqrt(%d + %d) = %d.",
			tr[0], tr[1], tr[0]*tr[0], tr[1]*tr[1], tr[2]),
		Facts: map[string]string{"distance": fmt.Sprintf("%d", tr[2])},
	}
}
