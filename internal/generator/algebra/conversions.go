package algebra

// Seven table-driven concepts turned into computed questions.
//
// Each of these used to be a fixed question with a fixed answer. The answer is
// a number that follows from the parameters the question shows, so the
// generator now chooses the parameters, computes the answer and publishes both.
// That is what makes an authored solution schema possible: the schema
// interpolates the same facts the test recomputes from.
//
// The remaining fixed questions in the domain stay exempt. The Dirichlet
// function's continuity, the parity of a named function and the sigmoid's
// limit are statements rather than computations, and a schema that interpolated
// nothing would be a constant string dressed as a solution.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func convInt(n int) string { return strconv.Itoa(n) }

// ---------------------------------------------------------------------------
// The domain of a square root or a reciprocal
// ---------------------------------------------------------------------------

type domainConvertedGen struct{}

func (g *domainConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The shape is fixed by the authored walkthrough in data/lessons/solutions,
	// which describes \sqrt{x - k} and names the facts k and answer, so variety
	// comes from the shift rather than from a second family of functions.
	k := 1 + rand.Intn(60)
	return generator.Problem{
		Question: fmt.Sprintf("A função \\(f(x) = \\sqrt{x - %d}\\) está definida nos reais apenas onde o radicando não é negativo. Qual é o menor inteiro em seu domínio?", k),
		Answer:   convInt(k),
		Explanation: fmt.Sprintf("O radicando \\(x - %d\\) deve ser pelo menos zero, então \\(x \\ge %d\\). O menor inteiro que satisfaz isso é %d, e todo inteiro menor torna o radicando negativo.",
			k, k, k),
		Facts: map[string]string{"k": convInt(k), "answer": convInt(k)},
	}
}

// ---------------------------------------------------------------------------
// Square roots of perfect squares and cube roots of perfect cubes
// ---------------------------------------------------------------------------

type irrationalConvertedGen struct{}

func (g *irrationalConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	pickSquare := rand.Intn(2) == 0
	if ctx.KPOrdinal == 1 {
		pickSquare = true
	} else if ctx.KPOrdinal >= 2 {
		pickSquare = false
	}
	if pickSquare {
		n := 4 + rand.Intn(22)
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o valor de \\(\\sqrt{%d}\\)?", n*n),
			Answer:   convInt(n),
			Explanation: fmt.Sprintf("O radicando é o quadrado de %d, pois \\(%d \\times %d = %d\\). A raiz quadrada de um quadrado perfeito é um inteiro, então o valor é %d.",
				n, n, n, n*n, n),
			Facts: map[string]string{"radicand": convInt(n * n), "root": "square", "answer": convInt(n)},
		}
	}
	n := 2 + rand.Intn(9)
	return generator.Problem{
		Question: fmt.Sprintf("Quanto é \\(\\sqrt[3]{%d}\\)?", n*n*n),
		Answer:   convInt(n),
		Explanation: fmt.Sprintf("O radicando é o cubo de %d, pois \\(%d \\times %d \\times %d = %d\\). A raiz cúbica de um cubo perfeito é um número inteiro, então o valor é %d.",
			n, n, n, n, n*n*n, n),
		Facts: map[string]string{"radicand": convInt(n * n * n), "root": "cube", "answer": convInt(n)},
	}
}

// ---------------------------------------------------------------------------
// Powers with a positive integer exponent
// ---------------------------------------------------------------------------

type powerConvertedGen struct{}

func (g *powerConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	base := 2 + rand.Intn(9)
	exponent := 2 + rand.Intn(4)
	value := 1
	for i := 0; i < exponent; i++ {
		value *= base
	}
	return generator.Problem{
		Question: fmt.Sprintf("Quanto é \\(%d^{%d}\\)?", base, exponent),
		Answer:   convInt(value),
		Explanation: fmt.Sprintf("Uma potência é uma multiplicação repetida: %d usado como fator %d vezes. Esse produto é %d.",
			base, exponent, value),
		Facts: map[string]string{
			"base": convInt(base), "exponent": convInt(exponent), "answer": convInt(value),
		},
	}
}

// ---------------------------------------------------------------------------
// Reading a point off a line
// ---------------------------------------------------------------------------

type graphAnalysisConvertedGen struct{}

func (g *graphAnalysisConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	slope := 2 + rand.Intn(5)
	intercept := slope * (rand.Intn(9) - 4)
	xIntercept := -intercept / slope
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(f(x) = %dx + (%d)\\), em qual valor de \\(x\\) o gráfico cruza o eixo horizontal?", slope, intercept),
		Answer:   convInt(xIntercept),
		Explanation: fmt.Sprintf("O eixo horizontal é onde \\(f(x) = 0\\). Resolvendo \\(%dx + (%d) = 0\\), obtemos \\(x = %d\\), e o coeficiente angular não é zero, então o cruzamento é único.",
			slope, intercept, xIntercept),
		Facts: map[string]string{"slope": convInt(slope), "intercept": convInt(intercept), "answer": convInt(xIntercept)},
	}
}

// ---------------------------------------------------------------------------
// The extraneous candidate from squaring a radical equation
// ---------------------------------------------------------------------------

type extraneousRootsConvertedGen struct{}

func (g *extraneousRootsConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := 3 + rand.Intn(8)
	// p is the candidate below b, so squaring produced it but the original
	// equation cannot hold there; q is the candidate at or above b.
	maxP := 3
	if b-1 < maxP {
		maxP = b - 1
	}
	p := 1 + rand.Intn(maxP)
	q := 2*b + 1 - p
	a := b*b - p*q
	if a < 1 {
		// Fall back to the smallest p, which always yields a positive a.
		p = 1
		q = 2*b + 1 - p
		a = b*b - p*q
	}
	return generator.Problem{
		Question: fmt.Sprintf("Elevar ao quadrado ambos os lados de \\(\\sqrt{x + %d} = x - %d\\) produz os candidatos \\(x = %d\\) e \\(x = %d\\). Qual candidato satisfaz a equação original?",
			a, b, p, q),
		Answer: convInt(q),
		Explanation: fmt.Sprintf("A equação original exige \\(x - %d \\ge 0\\), então \\(x \\ge %d\\). O candidato %d está abaixo desse limite, e substituí-lo igualaria uma raiz quadrada, que nunca é negativa, a um número negativo. O candidato %d satisfaz o limite e a equação.",
			b, b, p, q),
		Facts: map[string]string{
			"a": convInt(a), "b": convInt(b),
			"candidates": fmt.Sprintf("%d, %d", p, q),
			"answer":     convInt(q),
		},
	}
}

// ---------------------------------------------------------------------------
// Solving an easy linear system
// ---------------------------------------------------------------------------

type systemsConvertedGen struct{}

func (g *systemsConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	x := 2 + rand.Intn(19)
	y := 1 + rand.Intn(15)
	s := x + y
	d := x - y
	return generator.Problem{
		Question: fmt.Sprintf("Resolva o sistema \\(x + y = %d\\) e \\(x - y = %d\\). Qual é o valor de \\(x\\)?", s, d),
		Answer:   convInt(x),
		Explanation: fmt.Sprintf("Somando as duas equações, \\(y\\) se cancela: \\(2x = %d\\), então \\(x = %d\\). Subtraindo-as, obtemos \\(2y = %d\\), então \\(y = %d\\), e o par satisfaz ambas as equações.",
			s+d, x, s-d, y),
		Facts: map[string]string{"s": convInt(s), "d": convInt(d), "answer": convInt(x)},
	}
}

// ---------------------------------------------------------------------------
// Counting injective functions
// ---------------------------------------------------------------------------

type injectivityConvertedGen struct{}

type injectivityClaim struct {
	body      string
	injective bool
}

var injectivityClaims = []injectivityClaim{
	{"2x + 3", true},
	{"-4x + 1", true},
	{"5x - 2", true},
	{"x^3", true},
	{"x^2", false},
	{"|x|", false},
	{"x^2 + 1", false},
	{"x^4", false},
}

func (g *injectivityConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	order := rand.Perm(len(injectivityClaims))
	picked := []injectivityClaim{
		injectivityClaims[order[0]],
		injectivityClaims[order[1]],
		injectivityClaims[order[2]],
	}
	names := []string{"f", "g", "h"}
	parts := make([]string, 3)
	count := 0
	for i, c := range picked {
		parts[i] = fmt.Sprintf("%s(x) = %s", names[i], c.body)
		if c.injective {
			count++
		}
	}
	return generator.Problem{
		Question: fmt.Sprintf("Considere \\(%s\\), \\(%s\\) e \\(%s\\) na reta real. Quantas das três são injetoras?",
			parts[0], parts[1], parts[2]),
		Answer: convInt(count),
		Explanation: fmt.Sprintf("Uma função é injetora quando dois valores de entrada diferentes não compartilham a mesma saída. Uma função afim com coeficiente angular não nulo e uma potência ímpar são injetoras na reta real, enquanto \\(x^2\\), \\(|x|\\), \\(x^2 + 1\\) e \\(x^4\\) não são, pois entradas opostas compartilham a mesma saída. Das três listadas, %d são injetoras.",
			count),
		Facts: map[string]string{
			"functions": fmt.Sprintf("%s; %s; %s", parts[0], parts[1], parts[2]),
			"answer":    convInt(count),
		},
	}
}

// ---------------------------------------------------------------------------
// The factor theorem (alg.poly.factor_theorem)
// ---------------------------------------------------------------------------

type factorTheoremConvertedGen struct{}

func (g *factorTheoremConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	roots := []int{-3, -2, -1, 1, 2, 3}
	r := roots[rand.Intn(len(roots))]
	a := rand.Intn(9) - 4
	k := rand.Intn(17) - 8
	c := -(r*r*r + a*r*r + k*r)
	if c == 0 {
		k += 2
		c = -(r*r*r + a*r*r + k*r)
	}

	factorStr := fmt.Sprintf("x - %d", r)
	if r < 0 {
		factorStr = fmt.Sprintf("x + %d", -r)
	}

	constTerm := r*r*r + a*r*r + c
	rhs := -constTerm

	q := fmt.Sprintf("O polinômio linear \\(%s\\) é um fator de \\(p(x) = x^3 + (%d)x^2 + kx + (%d)\\). Pelo teorema do fator, qual é o valor de \\(k\\)?",
		factorStr, a, c)
	exp := fmt.Sprintf("Pelo teorema do fator, \\(%s\\) divide \\(p(x)\\) exatamente quando \\(p(%d) = 0\\). Calculando \\(p(%d) = (%d)^3 + (%d)(%d)^2 + k(%d) + (%d) = 0\\), obtemos \\(%d + (%d)k = 0\\), então \\(%dk = %d\\) e \\(k = %d\\).",
		factorStr, r, r, r, a, r, r, c, constTerm, r, r, rhs, k)

	return generator.Problem{
		Question:    q,
		Answer:      convInt(k),
		Explanation: exp,
		Facts: map[string]string{
			"factor": factorStr,
			"root":   convInt(r),
			"a":      convInt(a),
			"c":      convInt(c),
			"rhs":    convInt(rhs),
			"answer": convInt(k),
		},
	}
}

// registerConversions registers the concepts of this batch that used to be
// table-driven. Their old registrations are removed from Register, because a
// concept id may be registered only once.
func registerConversions(reg *generator.Registry) {
	reg.Register("alg.func.domain", &domainConvertedGen{})
	reg.Register("alg.func.irrational", &irrationalConvertedGen{})
	reg.Register("alg.func.power", &powerConvertedGen{})
	reg.Register("alg.func.graph_analysis", &graphAnalysisConvertedGen{})
	reg.Register("alg.eq.extraneous_roots", &extraneousRootsConvertedGen{})
	reg.Register("alg.systems.concept", &systemsConvertedGen{})
	reg.Register("alg.func.injectivity", &injectivityConvertedGen{})
	reg.Register("alg.poly.factor_theorem", &factorTheoremConvertedGen{})
}
