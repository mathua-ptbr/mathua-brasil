package trigonometry

// The raise that takes the domain from forty-eight concepts to the sixty-eight
// its target names. The existing surface taught the definitions, the special
// angles, the sum and difference formulas, the laws of sines and cosines and a
// first pass at equations and graphs. This batch fills the edges: periodicity
// and the two applications of angular measure, the product-to-sum and
// sum-to-product forms, the triple angle and the power-reduction identities,
// the variants of the Pythagorean identity, general solutions and linear
// equations, inequalities beyond the first quadrant, the tangent graph and the
// transformed, inverse and reciprocal graphs, the hyperbolic identities, their
// inverses and derivatives, and polar coordinates and vector projection.
//
// Nine concepts are numeric and eleven are multiple choice. Every numeric
// answer is an integer or an exact reduced fraction by construction: the period
// divides 360, the angular speed divides 360 times a whole number of turns, a
// bearing is a whole number of degrees, the triple angle and the power reduction
// are exact rationals from a Pythagorean triple, the hyperbolic inverse is the
// third side of a triple, the polar abscissa is a whole radius times a rational
// cosine, and the scalar projection is a dot product divided by a whole length.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerRaise(reg *generator.Registry) {
	// Angle measure and its applications.
	reg.Register("trig.basics.periodicity", &periodicityGen{})
	reg.Register("trig.basics.angular_velocity", &angularVelocityGen{})
	reg.Register("trig.basics.bearings", &bearingsGen{})
	// Identities.
	reg.Register("trig.ident.product_to_sum", &productToSumGen{})
	reg.Register("trig.ident.sum_to_product", &sumToProductGen{})
	reg.Register("trig.ident.triple_angle", &tripleAngleGen{})
	reg.Register("trig.ident.power_reduction", &powerReductionGen{})
	reg.Register("trig.ident.pythagorean_variants", &pythagoreanVariantsGen{})
	// Equations and inequalities.
	reg.Register("trig.eq.general_solution", &generalSolutionGen{})
	reg.Register("trig.eq.linear", &linearEqGen{})
	reg.Register("trig.ineq.advanced", &advancedIneqGen{})
	// Graphs.
	reg.Register("trig.graph.tan", &tanGraphGen{})
	reg.Register("trig.graph.transformations", &graphTransformGen{})
	reg.Register("trig.graph.inverse", &inverseGraphGen{})
	reg.Register("trig.graph.reciprocal", &reciprocalGraphGen{})
	// Hyperbolic functions.
	reg.Register("trig.hyperbolic.identities", &hyperbolicIdentGen{})
	reg.Register("trig.hyperbolic.inverse", &hyperbolicInverseGen{})
	reg.Register("trig.hyperbolic.derivative", &hyperbolicDerivGen{})
	// Advanced applications.
	reg.Register("trig.adv.polar", &polarGen{})
	reg.Register("trig.adv.vector_projection", &projectionGen{})
}

// trigFrac renders a reduced fraction, and a whole number when the denominator
// is one.
func trigFrac(num, den int) string {
	if den < 0 {
		num, den = -num, -den
	}
	d := gcd(num, den)
	num, den = num/d, den/d
	if den == 1 {
		return strconv.Itoa(num)
	}
	return strconv.Itoa(num) + "/" + strconv.Itoa(den)
}

type trigMCClaim struct {
	q           string
	correct     string
	distractors []string
	reason      string
}

func trigPickMC(claims []trigMCClaim) generator.Problem {
	c := claims[rand.Intn(len(claims))]
	p := generator.MultipleChoice(c.q, c.correct, c.distractors...)
	p.Explanation = c.reason
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["answer"] = c.correct
	return p
}

// ---------------------------------------------------------------------------
// Periodicity (numeric)
// ---------------------------------------------------------------------------

type periodicityGen struct{}

func (g *periodicityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	divisors := []int{2, 3, 4, 5, 6, 8, 9, 10, 12, 15, 18}
	b := divisors[rand.Intn(len(divisors))]
	period := 360 / b
	return generator.Problem{
		Question: fmt.Sprintf("A função \\(f(x) = \\sin(%d x)\\) é periódica. Qual é o seu período, em graus?", b),
		Answer:   strconv.Itoa(period),
		Explanation: fmt.Sprintf("Uma onda senoidal se repete a cada \\(360^{\\circ}\\) antes de o argumento ser escalado. Escalar o argumento por %d faz a onda completar %d ciclos nesse intervalo, então um ciclo leva \\(360^{\\circ}/%d = %d^{\\circ}\\). Multiplicar a entrada comprime o gráfico horizontalmente e encurta o período, por isso o período é uma divisão e não uma multiplicação.",
			b, b, b, period),
		Facts: map[string]string{"b": strconv.Itoa(b), "answer": strconv.Itoa(period)},
	}
}

// ---------------------------------------------------------------------------
// Angular velocity (numeric)
// ---------------------------------------------------------------------------

type angularVelocityGen struct{}

func (g *angularVelocityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	times := []int{2, 3, 4, 5, 6, 8, 10, 12}
	t := times[rand.Intn(len(times))]
	revs := 1 + rand.Intn(6)
	for (360*revs)%t != 0 {
		revs = 1 + rand.Intn(6)
	}
	rate := 360 * revs / t
	return generator.Problem{
		Question: fmt.Sprintf("Uma roda dá %d voltas completas em %d segundos. Qual é a sua velocidade angular, em graus por segundo?", revs, t),
		Answer:   strconv.Itoa(rate),
		Explanation: fmt.Sprintf("Uma volta completa varre \\(360^{\\circ}\\), então %d voltas varrem \\(%d \\times 360^{\\circ} = %d^{\\circ}\\). Dividir esse ângulo pelos %d segundos dá \\(%d^{\\circ}\\) por segundo. A velocidade angular mede o ângulo varrido por unidade de tempo e é independente do raio, enquanto a velocidade linear ao longo da borda é a velocidade angular vezes o raio.",
			revs, revs, 360*revs, t, rate),
		Facts: map[string]string{"revs": strconv.Itoa(revs), "seconds": strconv.Itoa(t), "answer": strconv.Itoa(rate)},
	}
}

// ---------------------------------------------------------------------------
// Bearings (numeric)
// ---------------------------------------------------------------------------

type bearingsGen struct{}

func (g *bearingsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	theta := 10 * (1 + rand.Intn(7)) // 10 to 70 degrees
	quadrant := rand.Intn(4)
	var description string
	var bearing int
	switch quadrant {
	case 0:
		description = fmt.Sprintf("%d graus a nordeste", theta)
		bearing = theta
	case 1:
		description = fmt.Sprintf("%d graus a sudeste", theta)
		bearing = 180 - theta
	case 2:
		description = fmt.Sprintf("%d graus a sudoeste", theta)
		bearing = 180 + theta
	default:
		description = fmt.Sprintf("%d graus a noroeste", theta)
		bearing = 360 - theta
	}
	return generator.Problem{
		Question: fmt.Sprintf("Um navio viaja no rumo %s. Qual é a direção (bearing) desse curso, em graus medidos no sentido horário a partir do norte?", description),
		Answer:   strconv.Itoa(bearing),
		Explanation: fmt.Sprintf("Uma direção (bearing) é medida no sentido horário a partir do norte, então o norte é 0 grau, o leste é 90, o sul é 180 e o oeste é 270. O curso %s fica a %d graus da linha norte-sul mais próxima desse lado, o que o coloca em %d graus. Escrever a direção como um único ângulo no sentido horário elimina a ambiguidade que uma frase de bússola deixa em aberto.",
			description, theta, bearing),
		Facts: map[string]string{"theta": strconv.Itoa(theta), "quadrant": strconv.Itoa(quadrant), "answer": strconv.Itoa(bearing)},
	}
}

// ---------------------------------------------------------------------------
// Triple angle (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Power reduction (numeric)
// ---------------------------------------------------------------------------

// powerCosPair returns a rational cosine in lowest terms with a denominator in
// [lo, hi]. Every rational between -1 and 1 is the cosine of some angle 2theta,
// so the value itself is the only parameter the question needs.
func powerCosPair(lo, hi int) (int, int) {
	if hi < lo {
		hi = lo
	}
	for attempt := 0; attempt < 40; attempt++ {
		den := lo + rand.Intn(hi-lo+1)
		num := trigSmallInt(-(den - 1), den-1)
		if gcd(num, den) == 1 {
			return num, den
		}
	}
	return 1, 2
}

type powerReductionGen struct{}

func (g *powerReductionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	var cosNum, cosDen int
	switch o {
	case 1:
		cosNum, cosDen = powerCosPair(2, 5)
	case 2:
		cosNum, cosDen = powerCosPair(5, 12)
	default:
		// A Pythagorean triple forces cos 2theta = (b^2-a^2)/(a^2+b^2), so the
		// doubled angle has an exact cosine that a learner can check against
		// the double-angle formula rather than a table.
		a, b, c := pythagoreanPair(9)
		num, den := b*b-a*a, c*c
		d := gcd(num, den)
		cosNum, cosDen = num/d, den/d
	}
	// sin^2 t = (1 - cos 2t)/2 = (den - num)/(2 den)
	answer := trigFrac(cosDen-cosNum, 2*cosDen)
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(\\cos(2\\theta) = %s\\), qual é \\(\\sin^2\\theta\\)? Dê uma fração exata.", trigFrac(cosNum, cosDen)),
		Answer:   answer,
		Explanation: fmt.Sprintf("A fórmula de redução de potência é \\(\\sin^2\\theta = (1 - \\cos(2\\theta))/2\\). Substituir o valor dado dá \\((1 - %s)/2 = %s\\). A identidade é a fórmula do arco duplo resolvida para o seno ao quadrado, e é o que transforma uma potência par de um seno em uma potência um de um cosseno para integração.",
			trigFrac(cosNum, cosDen), answer),
		Facts:     map[string]string{"cos_num": strconv.Itoa(cosNum), "cos_den": strconv.Itoa(cosDen), "answer": answer},
		KPOrdinal: o,
	}
}

// ---------------------------------------------------------------------------
// Linear equations (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// The tangent graph (multiple choice)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Graph transformations (multiple choice)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Inverse graphs (multiple choice)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Reciprocal graphs (multiple choice)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Hyperbolic inverses (numeric)
// ---------------------------------------------------------------------------

type hyperbolicInverseGen struct{}

func (g *hyperbolicInverseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	maxM := 6
	switch o {
	case 2:
		maxM = 8
	case 3:
		maxM = 10
	}
	// cosh^2 x - sinh^2 x = 1 has the shape of a Pythagorean triple, so the
	// triple supplies both the given hyperbolic sine and the exact cosine.
	opp, adj, hyp := pythagoreanPair(maxM)
	if rand.Intn(2) == 0 {
		opp, adj = adj, opp
	}
	answer := trigFrac(hyp, adj)
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(\\sinh x = %d/%d\\) e \\(x\\) é positivo, qual é \\(\\cosh x\\)? Dê uma fração exata.", opp, adj),
		Answer:   answer,
		Explanation: fmt.Sprintf("A identidade hiperbólica dá \\(\\cosh^2 x = 1 + \\sinh^2 x = 1 + %d/%d = %d/%d\\), então \\(\\cosh x = %s\\). Toma-se a raiz positiva porque o cosseno hiperbólico é pelo menos um para todo valor real de entrada, e o terno %d, %d, %d é a aritmética que torna a raiz exata.",
			opp*opp, adj*adj, hyp*hyp, adj*adj, answer, opp, adj, hyp),
		Facts:     map[string]string{"opp": strconv.Itoa(opp), "adj": strconv.Itoa(adj), "hyp": strconv.Itoa(hyp), "answer": answer},
		KPOrdinal: o,
	}
}

// ---------------------------------------------------------------------------
// Polar coordinates (numeric)
// ---------------------------------------------------------------------------

type polarGen struct{}

func (g *polarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		theta  int
		cosNum int
		cosDen int
	}
	claims := []claim{
		{0, 1, 1},
		{60, 1, 2},
		{90, 0, 1},
		{120, -1, 2},
		{180, -1, 1},
	}
	c := claims[rand.Intn(len(claims))]
	r := 2 * (1 + rand.Intn(9))
	for r%c.cosDen != 0 {
		r = 2 * (1 + rand.Intn(9))
	}
	x := r * c.cosNum / c.cosDen
	return generator.Problem{
		Question: fmt.Sprintf("Um ponto tem coordenadas polares \\(r = %d\\) e \\(\\theta = %d^{\\circ}\\). Qual é a sua coordenada x em coordenadas retangulares?", r, c.theta),
		Answer:   strconv.Itoa(x),
		Explanation: fmt.Sprintf("A conversão de polar para retangular é \\(x = r\\cos\\theta\\) e \\(y = r\\sin\\theta\\). Aqui \\(x = %d \\cdot \\cos(%d^{\\circ}) = %d \\cdot %s = %d\\). O raio é uma distância a partir da origem, então nunca é negativo, enquanto o ângulo carrega a direção e, portanto, o sinal de cada coordenada.",
			r, c.theta, r, trigFrac(c.cosNum, c.cosDen), x),
		Facts: map[string]string{"r": strconv.Itoa(r), "theta": strconv.Itoa(c.theta), "cos_num": strconv.Itoa(c.cosNum), "cos_den": strconv.Itoa(c.cosDen), "answer": strconv.Itoa(x)},
	}
}

// ---------------------------------------------------------------------------
// Vector projection (numeric)
// ---------------------------------------------------------------------------

// projectionPartner returns a second component that makes the scalar
// projection onto (3, 4) a whole number. The projection is
// (3 u1 + 4 u2)/5, so u2 is drawn from the values in range that satisfy the
// congruence rather than rejected after the fact.
func projectionPartner(u1, span int) int {
	candidates := make([]int, 0, 2*span+1)
	for u2 := -span; u2 <= span; u2++ {
		if (3*u1+4*u2)%5 == 0 {
			candidates = append(candidates, u2)
		}
	}
	if len(candidates) == 0 {
		return 0
	}
	return candidates[rand.Intn(len(candidates))]
}

type projectionGen struct{}

func (g *projectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	span := 9
	switch o {
	case 2:
		span = 25
	case 3:
		span = 99
	}
	u1 := trigSmallInt(-span, span)
	u2 := projectionPartner(u1, span)
	// v = (3, 4) has length 5, so the scalar projection is (3 u1 + 4 u2)/5.
	num := 3*u1 + 4*u2
	answer := num / 5
	question := fmt.Sprintf("Qual é a projeção escalar do vetor \\(\\mathbf{u} = (%d, %d)\\) sobre o vetor \\(\\mathbf{v} = (3, 4)\\)?", u1, u2)
	if o == 2 {
		question = fmt.Sprintf("Encontre a componente de \\(\\mathbf{u} = (%d, %d)\\) na direção de \\(\\mathbf{v} = (3, 4)\\).", u1, u2)
	}
	if o == 3 {
		question = fmt.Sprintf("Qual é o comprimento com sinal da sombra que \\(\\mathbf{u} = (%d, %d)\\) projeta sobre a reta que passa por \\(\\mathbf{v} = (3, 4)\\)?", u1, u2)
	}
	return generator.Problem{
		Question: question,
		Answer:   strconv.Itoa(answer),
		Explanation: fmt.Sprintf("A projeção escalar é o produto escalar dividido pelo módulo de \\(\\mathbf{v}\\): \\((%d)(3) + (%d)(4) = %d\\), e o módulo de \\(\\mathbf{v}\\) é \\(\\sqrt{9 + 16} = 5\\), então a projeção é \\(%d/5 = %d\\). O sinal do resultado indica se \\(\\mathbf{u}\\) aponta no mesmo sentido de \\(\\mathbf{v}\\) ou no sentido contrário.",
			u1, u2, num, num, answer),
		Facts:     map[string]string{"u1": strconv.Itoa(u1), "u2": strconv.Itoa(u2), "answer": strconv.Itoa(answer)},
		KPOrdinal: o,
	}
}
