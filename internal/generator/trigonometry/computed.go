package trigonometry

// The computed trigonometry concepts the domain was missing. The first wave was a coterminal angle,
// the quadrant of an angle, arc length and sector area as multiples of pi, the sine and cosine of a
// doubled angle, the cofunction of an angle, a triangle's area from its three sides and the
// amplitude of a sine wave. The second wave, which takes the domain to the forty-eight its target
// names, is the sum and difference formulas, the half-angle formulas, a quadratic in a ratio, the
// ambiguous case of the law of sines, an area from two sides and an included angle, a vector's
// length and its dot product, and a sinusoid's phase shift.
//
// The domain was thirty-two concepts and, before this, its `numeric` surface was built from
// Pythagorean triples read off a table: given a ratio, name the other one. These compute an answer
// from parameters the learner has not seen, which is the shift section 4.2 of
// docs/content-expansion.md measures.
//
// Every answer is an integer, an exact reduced fraction or a count by construction: the coterminal
// angle is the remainder the turn count leaves, the quadrant is the count of quarter-turns, the
// radius is a multiple of the angle's denominator so the pi cancels, the doubled angle's fraction
// reduces by a gcd, the cofunction complements to 90 degrees, Heron's formula is used only on
// triples whose area is whole, and the amplitude is the absolute value of a coefficient. The second
// wave reaches the same guarantee by other routes: a product of denominators that cancels, a
// half-angle radicand that is the square of the numerator over the square of the hypotenuse, a
// scaled triple for a vector's length, and factors whose solutions in the first turn are counted.
import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerComputed(reg *generator.Registry) {
	reg.Register("trig.basics.coterminal", &coterminalGen{})
	reg.Register("trig.basics.quadrant", &quadrantGen{})
	reg.Register("trig.basics.arc_length", &arcLengthGen{})
	reg.Register("trig.basics.sector_area", &sectorAreaGen{})
	reg.Register("trig.ident.double_angle", &doubleAngleGen{})
	reg.Register("trig.ident.cofunction", &cofunctionGen{})
	reg.Register("trig.adv.heron_area", &heronAreaGen{})
	reg.Register("trig.graph.amplitude", &amplitudeGen{})
	reg.Register("trig.ident.sum_diff", &sumDiffGen{})
	reg.Register("trig.ident.half_angle", &halfAngleGen{})
	reg.Register("trig.eq.quadratic", &quadraticEqGen{})
	reg.Register("trig.adv.ambiguous_case", &ambiguousCaseGen{})
	reg.Register("trig.adv.area_sas", &areaSASGen{})
	reg.Register("trig.adv.vector_magnitude", &vectorMagnitudeGen{})
	reg.Register("trig.adv.vector_dot", &vectorDotGen{})
	reg.Register("trig.graph.phase_shift", &phaseShiftGen{})
}

func trigSmallInt(lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// piFrac renders k*pi/m in the compact form the corpus uses, with the coefficient only when it is
// not one.
func piFrac(k, m int) string {
	if m == 1 {
		if k == 1 {
			return "\\pi"
		}
		return fmt.Sprintf("%d\\pi", k)
	}
	if k == 1 {
		return fmt.Sprintf("\\pi/%d", m)
	}
	return fmt.Sprintf("%d\\pi/%d", k, m)
}

// coterminalGen reduces an angle the learner is handed outside the first turn.
type coterminalGen struct{}

func (g *coterminalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	turns := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	base := 1 + rand.Intn(359)
	angle := base + 360*turns
	dir := "positivo"
	if rand.Intn(2) == 0 {
		angle = base - 360*turns
		dir = "negativo"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Encontre o ângulo em \\([0^{\\circ}, 360^{\\circ})\\) que é côngruo a \\(%d^{\\circ}\\).", angle),
		Answer:   strconv.Itoa(base),
		Explanation: fmt.Sprintf("Um ângulo %s de %d graus e %d graus diferem por %d voltas completas, e arcos côngruos diferem por voltas inteiras. Somar ou subtrair \\(360^{\\circ}\\) repetidamente deixa %d\\(^{\\circ}\\) na primeira volta, então esse é o ângulo côngruo.",
			dir, angle, base, turns, base),
		Facts: map[string]string{
			"value": strconv.Itoa(base),
			"given": strconv.Itoa(angle),
			"turns": strconv.Itoa(turns),
		},
	}
}

// quadrantGen counts the quarter-turns an angle crosses.
type quadrantGen struct{}

func (g *quadrantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	angle := 1 + rand.Intn(359)
	for angle%90 == 0 {
		angle = 1 + rand.Intn(359)
	}
	q := angle/90 + 1
	return generator.Problem{
		Question: fmt.Sprintf("Em qual quadrante termina um ângulo de \\(%d^{\\circ}\\)? Responda 1, 2, 3 ou 4.", angle),
		Answer:   strconv.Itoa(q),
		Explanation: fmt.Sprintf("Os limites dos quadrantes são os múltiplos de 90 graus, e %d graus está entre %d e %d, que é o quadrante %d. O ângulo é medido no sentido anti-horário a partir do eixo x positivo, então o primeiro quadrante vai de 0 a 90 graus e cada quadrante seguinte acrescenta mais 90.",
			angle, (q-1)*90, q*90, q),
		Facts: map[string]string{"value": strconv.Itoa(q), "angle": strconv.Itoa(angle)},
	}
}

// arcLengthGen uses s = r * theta with theta a fraction of pi a radius is chosen to cancel.
type arcLengthGen struct{}

func (g *arcLengthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	dens := []int{2, 3, 4, 6}
	m := dens[rand.Intn(len(dens))]
	k := 1 + rand.Intn(m-1)
	for gcd(k, m) != 1 {
		k = 1 + rand.Intn(m-1)
	}
	t := 1 + rand.Intn(4+int(ctx.Difficulty*4))
	r := m * t // chosen so r*k/m is whole and the pi stays symbolic
	n := k * t
	frac := piFrac(k, m)
	return generator.Problem{
		Question: fmt.Sprintf("Um círculo tem raio %d. Um ângulo central de \\(%s\\) subentende um arco. Qual é o comprimento do arco, escrito como múltiplo de \\(\\pi\\)?", r, frac),
		Answer:   strconv.Itoa(n),
		Explanation: fmt.Sprintf("O comprimento do arco é \\(s = r\\theta\\), e em radianos isso é o raio vezes o ângulo. Aqui \\(s = %d \\times %s = %d\\pi\\), então o comprimento do arco é \\(%d\\pi\\) e o multiplicador é %d. O radiano é a unidade que faz essa fórmula não ter fator de conversão, por isso o comprimento de arco é dado em radianos e não em graus.",
			r, frac, n, n, n),
		Facts: map[string]string{"value": strconv.Itoa(n), "r": strconv.Itoa(r), "num": strconv.Itoa(k), "den": strconv.Itoa(m), "frac": frac},
	}
}

// sectorAreaGen uses A = r^2 theta / 2 with the same radius trick.
type sectorAreaGen struct{}

func (g *sectorAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	dens := []int{2, 4, 6}
	m := dens[rand.Intn(len(dens))]
	k := 1 + rand.Intn(m-1)
	for gcd(k, m) != 1 {
		k = 1 + rand.Intn(m-1)
	}
	t := 1 + rand.Intn(3+int(ctx.Difficulty*3))
	r := m * t
	n := (m / 2) * t * t * k // A = (1/2) r^2 (k pi / m) = m t^2 k pi / 2
	frac := piFrac(k, m)
	return generator.Problem{
		Question: fmt.Sprintf("Um círculo tem raio %d. Um setor tem ângulo central \\(%s\\). Qual é a área do setor, escrita como múltiplo de \\(\\pi\\)?", r, frac),
		Answer:   strconv.Itoa(n),
		Explanation: fmt.Sprintf("A área do setor é metade do raio ao quadrado vezes o ângulo em radianos: \\(A = \\tfrac{1}{2} r^2 \\theta\\). Aqui \\(A = \\tfrac{1}{2}(%d)^2 \\cdot %s = %d\\pi\\), então o multiplicador é %d. O fator um meio é o mesmo que faz um triângulo ser metade do retângulo que o contém, e o círculo inteiro é o caso especial em que o ângulo é \\(2\\pi\\) e a área é \\(\\pi r^2\\).",
			r, frac, n, n),
		Facts: map[string]string{"value": strconv.Itoa(n), "r": strconv.Itoa(r), "num": strconv.Itoa(k), "den": strconv.Itoa(m), "frac": frac},
	}
}

// doubleAngleGen applies sin(2t) = 2 sin t cos t and cos(2t) = cos^2 t - sin^2 t to a triple.
type doubleAngleGen struct{}

func (g *doubleAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type triple struct{ opp, adj, hyp int }
	triples := []triple{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {20, 21, 29}, {7, 24, 25}, {9, 40, 41}}
	tr := triples[rand.Intn(len(triples))]
	if rand.Intn(2) == 0 { // sin(2t) = 2 sin t cos t
		num := 2 * tr.opp * tr.adj
		den := tr.hyp * tr.hyp
		d := gcd(num, den)
		return generator.Problem{
			Question: fmt.Sprintf("Se \\(\\sin\\theta = %d/%d\\) e \\(\\theta\\) é agudo, qual é \\(\\sin(2\\theta)\\), como fração?", tr.opp, tr.hyp),
			Answer:   fmt.Sprintf("%d/%d", num/d, den/d),
			Explanation: fmt.Sprintf("A fórmula do arco duplo é \\(\\sin(2\\theta) = 2\\sin\\theta\\cos\\theta\\). O cateto oposto é %d e a hipotenusa é %d, então o cateto adjacente é %d e \\(\\cos\\theta = %d/%d\\). Então \\(\\sin(2\\theta) = 2 \\cdot %d/%d \\cdot %d/%d = %d/%d\\). Como \\(\\theta\\) é agudo, ambas as razões são positivas, o que fixa o sinal do produto.",
				tr.opp, tr.hyp, tr.adj, tr.adj, tr.hyp, tr.opp, tr.hyp, tr.adj, tr.hyp, num/d, den/d),
			Facts: map[string]string{"num": strconv.Itoa(num / d), "den": strconv.Itoa(den / d), "sin_num": strconv.Itoa(tr.opp), "sin_den": strconv.Itoa(tr.hyp)},
		}
	}
	// cos(2t) = cos^2 t - sin^2 t
	cn := tr.adj*tr.adj - tr.opp*tr.opp
	sign := ""
	if cn < 0 {
		sign = "-"
		cn = -cn
	}
	den := tr.hyp * tr.hyp
	d := gcd(cn, den)
	cn, den = cn/d, den/d
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(\\sin\\theta = %d/%d\\) e \\(\\theta\\) é agudo, qual é \\(\\cos(2\\theta)\\), como fração?", tr.opp, tr.hyp),
		Answer:   fmt.Sprintf("%s%d/%d", sign, cn, den),
		Explanation: fmt.Sprintf("A fórmula do arco duplo é \\(\\cos(2\\theta) = \\cos^2\\theta - \\sin^2\\theta\\). Com oposto %d e hipotenusa %d, o cateto adjacente é %d, então \\(\\cos\\theta = %d/%d\\). Então \\(\\cos(2\\theta) = %d/%d - %d/%d = %s%d/%d\\). O sinal vem da fórmula e não do ângulo agudo: dobrar pode levar \\(2\\theta\\) além de 90 graus, onde o cosseno fica negativo.",
			tr.opp, tr.hyp, tr.adj, tr.adj, tr.hyp, tr.adj*tr.adj, tr.hyp*tr.hyp, tr.opp*tr.opp, tr.hyp*tr.hyp, sign, cn, den),
		Facts: map[string]string{"num": sign + strconv.Itoa(cn), "den": strconv.Itoa(den), "sin_num": strconv.Itoa(tr.opp), "sin_den": strconv.Itoa(tr.hyp)},
	}
}

// cofunctionGen uses the fact that the sine of an angle is the cosine of its complement.
type cofunctionGen struct{}

func (g *cofunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	theta := 1 + rand.Intn(88) // 1..88 keeps the complement strictly inside (0, 90)
	phi := 90 - theta
	return generator.Problem{
		Question: fmt.Sprintf("Dado que \\(\\sin(%d^{\\circ}) = \\cos(\\varphi)\\) com \\(0^{\\circ} < \\varphi < 90^{\\circ}\\), qual é \\(\\varphi\\)?", theta),
		Answer:   strconv.Itoa(phi),
		Explanation: fmt.Sprintf("A identidade de cofunções diz que uma função trigonométrica de um ângulo é igual à cofunção do seu complemento: \\(\\sin\\theta = \\cos(90^{\\circ} - \\theta)\\). Aqui \\(90 - %d = %d\\), então \\(\\varphi = %d^{\\circ}\\). Esse complemento é a razão de o cosseno ser o co-seno do seno, e é uma afirmação sobre os dois ângulos agudos de um triângulo retângulo somarem 90 graus.",
			theta, phi, phi),
		Facts: map[string]string{"value": strconv.Itoa(phi), "theta": strconv.Itoa(theta)},
	}
}

// pythagoreanPair returns a primitive Pythagorean triple by Euclid's formula.
// The legs are m^2-n^2 and 2mn and the hypotenuse is m^2+n^2, with m and n
// coprime and of opposite parity so that the triple is primitive. The bounded
// retry is a guard rather than the normal path: n = m-1 always satisfies both
// conditions.
func pythagoreanPair(maxM int) (int, int, int) {
	if maxM < 2 {
		maxM = 2
	}
	for attempt := 0; attempt < 40; attempt++ {
		m := 2 + rand.Intn(maxM-1)
		n := 1 + rand.Intn(m-1)
		if gcd(m, n) != 1 || (m-n)%2 == 0 {
			continue
		}
		return m*m - n*n, 2 * m * n, m*m + n*n
	}
	return 3, 4, 5
}

// heronAreaGen uses Heronian triangles: integer sides with an integer area. The
// three knowledge points build them from three different constructions rather
// than from a fixed table, because a table of nine was the whole supply a
// learner could meet.
type heronAreaGen struct{}

func (g *heronAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := trigOrdinal(ctx)
	var a, b, c, area int
	switch o {
	case 1:
		// A primitive right triangle. One leg is even, so half their product,
		// which is the area, is already an integer.
		a, b, c = pythagoreanPair(9)
		area = a * b / 2
	case 2:
		// The same construction scaled by k. Scaling multiplies the area by
		// k squared, which keeps it whole.
		x, y, z := pythagoreanPair(7)
		k := 1 + rand.Intn(5)
		a, b, c = k*x, k*y, k*z
		area = k * k * x * y / 2
	default:
		// Gluing a right triangle to its mirror image across a leg gives an
		// isosceles triangle with sides c, c and 2a, height b and area ab.
		x, y, z := pythagoreanPair(9)
		if rand.Intn(2) == 0 {
			a, b, c = z, z, 2*x
			area = x * y
		} else {
			a, b, c = z, z, 2*y
			area = x * y
		}
	}
	semi := (a + b + c) / 2
	return generator.Problem{
		Question: fmt.Sprintf("Um triângulo tem lados de comprimentos %d, %d e %d. Qual é a sua área?", a, b, c),
		Answer:   strconv.Itoa(area),
		Explanation: fmt.Sprintf("A fórmula de Heron é \\(A = \\sqrt{s(s-a)(s-b)(s-c)}\\) com \\(s\\) o semiperímetro. Aqui o semiperímetro é %d, então \\(A = \\sqrt{%d \\cdot %d \\cdot %d \\cdot %d} = %d\\). Três lados determinam o triângulo, então a área pode ser obtida a partir deles mesmo sem altura dada; a lei dos cossenos é o que permite deduzir a fórmula de Heron a partir dos lados.",
			semi, semi, semi-a, semi-b, semi-c, area),
		Facts:     map[string]string{"value": strconv.Itoa(area), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)},
		KPOrdinal: o,
	}
}

// amplitudeGen reads the amplitude off the coefficient, sign and all.
type amplitudeGen struct{}

func (g *amplitudeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := trigSmallInt(2, 8+int(ctx.Difficulty*4))
	sign := ""
	if rand.Intn(2) == 0 {
		a = -a
		sign = "-"
	}
	fn := "sin"
	if rand.Intn(2) == 0 {
		fn = "cos"
	}
	amp := a
	if amp < 0 {
		amp = -amp
	}
	return generator.Problem{
		Question: fmt.Sprintf("Qual é a amplitude de \\(y = %s%d\\,%s(x)\\)?", sign, amp, fn),
		Answer:   strconv.Itoa(amp),
		Explanation: fmt.Sprintf("A amplitude é a distância da linha média até um pico, que é o valor absoluto do coeficiente: \\(|%d| = %d\\). O sinal não faz parte da amplitude porque uma reflexão em relação ao eixo muda onde a onda começa, não o quanto ela oscila. O coeficiente também nunca muda o período, que é definido apenas pelo multiplicador de \\(x\\).",
			a, amp),
		Facts: map[string]string{"value": strconv.Itoa(amp), "a": strconv.Itoa(a), "fn": fn, "fnmath": "\\" + fn},
	}
}

// -------------------------------------------------------------------------------------------------
// The second wave: eight more computed concepts, each needing a formula rather than a look-up, two
// angles combined, an angle halved, a quadratic in a ratio, the triangles the law of sines leaves
// open, an area from two sides and an included angle, a vector's length and dot product, and a
// sinusoid's horizontal shift.

// computedTriples are the primitive Pythagorean triples the second wave draws from. A triple is what
// gives an acute angle an exact rational sine and cosine at once, and every one of these answers
// needs both: a sum of two ratios, a half-angle radicand, or a vector's length.
var computedTriples = [][3]int{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {20, 21, 29}, {9, 40, 41}}

// sumDiffGen applies the sum and difference formulas to two triples. The two stated ratios are a sine
// and a cosine of an acute angle, so the formulas' other two terms come from the same triples and
// every answer is a fraction over the product of the two hypotenuses that reduces by a gcd.
type sumDiffGen struct{}

func (g *sumDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Bounded rather than open ended: see generator.MaxDrawAttempts. A draw that
	// still prints its answer is retried, and after the ceiling the problem is
	// returned as generated so that a leak stays a leak instead of a hang.
	for attempt := 0; ; attempt++ {
		t1 := computedTriples[rand.Intn(len(computedTriples))]
		t2 := computedTriples[rand.Intn(len(computedTriples))]
		sinA, cosA := t1[0], t1[1]
		sinB, cosB := t2[0], t2[1]
		fn, expr := "\\sin", "\\alpha+\\beta"
		term1, term2 := sinA*cosB, cosA*sinB
		if rand.Intn(2) == 0 {
			fn, expr = "\\cos", "\\alpha-\\beta"
			term1, term2 = cosA*cosB, sinA*sinB
		}
		sum, rawDen := term1+term2, t1[2]*t2[2]
		d := gcd(sum, rawDen)
		num, den := sum/d, rawDen/d
		ans := fmt.Sprintf("%d/%d", num, den)
		q := fmt.Sprintf("Se \\(\\sin\\alpha = %d/%d\\) e \\(\\cos\\beta = %d/%d\\), com ambos os ângulos agudos, qual é \\(%s(%s)\\), como fração?", sinA, t1[2], cosB, t2[2], fn, expr)
		if strings.Contains(q, ans) && attempt < generator.MaxDrawAttempts {
			continue
		}
		return generator.Problem{
			Question: q,
			Answer:   ans,
			Explanation: fmt.Sprintf("As fórmulas de soma e diferença expandem um ângulo combinado em produtos das razões individuais. O primeiro trio dá \\(\\sin\\alpha = %d/%d\\) e \\(\\cos\\alpha = %d/%d\\); o segundo dá \\(\\cos\\beta = %d/%d\\) e \\(\\sin\\beta = %d/%d\\). Então \\(%s(%s) = %d/%d + %d/%d = %d/%d\\), que é \\(%d/%d\\) na forma irredutível. Ambos os ângulos serem agudos é o que mantém todos os termos positivos e os sinais sem problemas.",
				sinA, t1[2], cosA, t1[2], cosB, t2[2], sinB, t2[2], fn, expr, term1, rawDen, term2, rawDen, sum, rawDen, num, den),
			Facts: map[string]string{
				"num": strconv.Itoa(num), "den": strconv.Itoa(den),
				"sum": strconv.Itoa(sum), "raw_den": strconv.Itoa(rawDen),
				"term1": strconv.Itoa(term1), "term2": strconv.Itoa(term2),
				"fn": fn, "expr": expr,
				"sin_a_num": strconv.Itoa(sinA), "sin_a_den": strconv.Itoa(t1[2]),
				"cos_b_num": strconv.Itoa(cosB), "cos_b_den": strconv.Itoa(t2[2]),
			},
		}
	}
}

// halfAngleGen applies the half-angle formulas to a cosine a triple determines. Writing the cosine
// as (q^2 - 2p^2)/q^2 makes (1 - cos)/2 the square of p/q and (1 + cos)/2 the square of the triple's
// other leg over q, so the root is exact and no approximation enters.
type halfAngleGen struct{}

func (g *halfAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	t := computedTriples[rand.Intn(len(computedTriples))]
	p, b, q := t[0], t[1], t[2]
	cosNum, cosDen := q*q-2*p*p, q*q
	op, radNum, num := "-", p*p, p
	half := "\\sin(\\theta/2)"
	if rand.Intn(2) == 0 {
		op, radNum, num = "+", b*b, b
		half = "\\cos(\\theta/2)"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Se \\(\\cos\\theta = %d/%d\\) com \\(0^{\\circ} < \\theta < 90^{\\circ}\\), qual é \\(%s\\), como fração?", cosNum, cosDen, half),
		Answer:   fmt.Sprintf("%d/%d", num, q),
		Explanation: fmt.Sprintf("As fórmulas do arco metade dão o seno da metade de um ângulo como a raiz quadrada de \\((1-\\cos\\theta)/2\\) e o cosseno como a raiz quadrada de \\((1+\\cos\\theta)/2\\). Dividir um ângulo entre 0 e 90 graus pela metade deixa a metade entre 0 e 45, ainda no primeiro quadrante, então a raiz positiva é a que deve ser tomada. Aqui \\((1 %s %d/%d)/2 = %d/%d\\), e a raiz quadrada disso é \\(%d/%d\\). Uma proporção é um triângulo, e é por isso que a resposta é uma razão que o trio já continha.",
			op, cosNum, cosDen, radNum, cosDen, num, q),
		Facts: map[string]string{
			"num": strconv.Itoa(num), "den": strconv.Itoa(q),
			"cos_num": strconv.Itoa(cosNum), "cos_den": strconv.Itoa(cosDen),
			"op": op, "half": half,
			"rad_num": strconv.Itoa(radNum), "rad_den": strconv.Itoa(cosDen),
		},
	}
}

// trigQuadratic renders a quadratic in sin x the way the corpus writes one: the square first, then
// the linear term and the constant only when they are there, and a coefficient of one unwritten. A
// builder rather than repeated concatenation, because the term loop is what make lint-go rejects.
func trigQuadratic(a, b, c int) string {
	var s strings.Builder
	if a == 1 {
		s.WriteString("\\sin^{2}x")
	} else {
		fmt.Fprintf(&s, "%d\\sin^{2}x", a)
	}
	for _, t := range []struct {
		coef int
		body string
	}{{b, "\\sin x"}, {c, ""}} {
		if t.coef == 0 {
			continue
		}
		sign := " + "
		n := t.coef
		if n < 0 {
			sign, n = " - ", -n
		}
		s.WriteString(sign)
		if n == 1 && t.body != "" {
			s.WriteString(t.body)
			continue
		}
		fmt.Fprintf(&s, "%d%s", n, t.body)
	}
	return s.String()
}

// trigSineFactor renders one factor of a factored quadratic: the sine term, then the constant with
// the sign that makes the root come out.
func trigSineFactor(n, d int) string {
	var s strings.Builder
	if d == 1 {
		s.WriteString("\\sin x")
	} else {
		fmt.Fprintf(&s, "%d\\sin x", d)
	}
	switch {
	case n == 0:
	case n > 0:
		fmt.Fprintf(&s, " - %d", n)
	default:
		fmt.Fprintf(&s, " + %d", -n)
	}
	return "(" + s.String() + ")"
}

// trigSineRootString writes a root as the corpus writes a ratio.
func trigSineRootString(n, d int) string {
	if d == 1 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d/%d", n, d)
}

// quadraticEqGen asks how many angles solve a quadratic in sin x, which is the shape the factoring
// decides: a root whose sine is a turning point is reached once in the first turn and every other
// root twice.
type quadraticEqGen struct{}

func (g *quadraticEqGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type root struct {
		n, d  int
		angle string
		count int
	}
	roots := []root{
		{-1, 1, "270^{\\circ}", 1},
		{-1, 2, "210^{\\circ} e 330^{\\circ}", 2},
		{0, 1, "0^{\\circ} e 180^{\\circ}", 2},
		{1, 2, "30^{\\circ} e 150^{\\circ}", 2},
		{1, 1, "90^{\\circ}", 1},
	}
	r1 := roots[rand.Intn(len(roots))]
	r2 := roots[rand.Intn(len(roots))]
	for r2.n == r1.n && r2.d == r1.d {
		r2 = roots[rand.Intn(len(roots))]
	}
	a := r1.d * r2.d
	b := -(r1.n*r2.d + r2.n*r1.d)
	c := r1.n * r2.n
	if d := gcd(gcd(a, b), c); d != 1 {
		a, b, c = a/d, b/d, c/d
	}
	eq := trigQuadratic(a, b, c)
	factored := trigSineFactor(r1.n, r1.d) + trigSineFactor(r2.n, r2.d)
	count := r1.count + r2.count
	noun := "solutions"
	if count == 1 {
		noun = "solution"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Quantas soluções tem \\(%s = 0\\) para \\(0^{\\circ} \\le x < 360^{\\circ}\\)?", eq),
		Answer:   strconv.Itoa(count),
		Explanation: fmt.Sprintf("Uma equação quadrática em uma razão fatora como qualquer outra, então \\(%s = 0\\) é \\(%s = 0\\). Isso exige \\(\\sin x = %s\\) ou \\(\\sin x = %s\\). Na primeira volta, esses valores são atingidos em %s, e em %s, o que dá %d %s no total. Uma raiz que o seno atinge em um ponto de retorno dá um ângulo e qualquer outra raiz dá dois, porque uma reta horizontal abaixo do pico cruza a onda duas vezes.",
			eq, factored, trigSineRootString(r1.n, r1.d), trigSineRootString(r2.n, r2.d), r1.angle, r2.angle, count, noun),
		Facts: map[string]string{
			"value": strconv.Itoa(count), "noun": noun, "eq": eq, "factored": factored,
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c),
			"r1": trigSineRootString(r1.n, r1.d), "r2": trigSineRootString(r2.n, r2.d),
			"s1": r1.angle, "s2": r2.angle,
		},
	}
}

// ambiguousCaseGen counts the triangles a side-side-angle triple leaves open. The angle is fixed at
// 30 degrees so the height is exactly half of the second side, and the side opposite the angle is
// then drawn below, at, between or above the height and that second side.
type ambiguousCaseGen struct{}

func (g *ambiguousCaseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := 2 * (3 + rand.Intn(4+int(ctx.Difficulty*6))) // 6..20, so b sin 30 is a whole number
	h := b / 2
	var a int
	switch rand.Intn(4) {
	case 0:
		a = 1 + rand.Intn(h-1) // shorter than the height
	case 1:
		a = h // exactly the height
	case 2:
		a = h + 1 + rand.Intn(b-h-1) // between the height and b
	default:
		a = b + rand.Intn(5) // at least b
	}
	count := 0
	switch {
	case a < h:
		count = 0
	case a == h:
		count = 1
	case a < b:
		count = 2
	default:
		count = 1
	}
	return generator.Problem{
		Question: fmt.Sprintf("Em um triângulo \\(A = 30^{\\circ}\\), o lado \\(a = %d\\) oposto a \\(A\\) e o lado \\(b = %d\\) oposto a \\(B\\). Quantos triângulos têm essas medidas? Responda 0, 1 ou 2.", a, b),
		Answer:   strconv.Itoa(count),
		Explanation: fmt.Sprintf("A lei dos senos deixa um triplo lado-lado-ângulo em aberto porque dois ângulos diferentes podem ter o mesmo seno. O par \\(b = %d\\) e \\(A = 30^{\\circ}\\) fixa uma altura \\(h = b\\sin A = %d\\) acima do raio distante, e o lado \\(a\\) encontra esse raio conforme sua comparação com \\(h\\) e com \\(b\\): abaixo da altura nunca encontra, entre eles encontra duas vezes, e em ou acima de \\(b\\) encontra uma vez. Aqui \\(a = %d\\), então %s.",
			b, h, a, map[int]string{0: "não há triângulo", 1: "há exatamente um triângulo", 2: "há dois triângulos"}[count]),
		Facts: map[string]string{
			"value": strconv.Itoa(count), "a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"h": strconv.Itoa(h), "angle": "30",
		},
	}
}

// areaSASGen uses A = ab sin C / 2 with the sides chosen to clear the sine, which is 1/2 at the two
// angles where the sine of a whole number of degrees is rational and beyond that only at 90.
type areaSASGen struct{}

func (g *areaSASGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	angle, sinNum, sinDen := 30+120*rand.Intn(2), 1, 2
	if rand.Intn(3) == 0 {
		angle, sinNum, sinDen = 90, 1, 1
	}
	a := 2 * (2 + rand.Intn(3+int(ctx.Difficulty*4)))
	if sinDen == 2 {
		a *= 2 // so that a*b/4 stays whole
	}
	b := 3 + rand.Intn(3+int(ctx.Difficulty*5))
	area := a * b * sinNum / (2 * sinDen)
	sinVal := fmt.Sprintf("%d/%d", sinNum, sinDen)
	if sinDen == 1 {
		sinVal = "1"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Um triângulo tem dois lados de comprimentos %d e %d com um ângulo entre eles de \\(%d^{\\circ}\\). Qual é a sua área?", a, b, angle),
		Answer:   strconv.Itoa(area),
		Explanation: fmt.Sprintf("Dois lados e o ângulo entre eles são suficientes para a área porque esse ângulo fixa a altura: \\(A = \\tfrac{1}{2}ab\\sin C\\). Aqui \\(A = \\tfrac{1}{2} \\cdot %d \\cdot %d \\cdot %s = %d\\). Ambos os lados são usados, e apenas um ângulo, e é por isso que essa fórmula não depende do terceiro lado nem dos outros dois ângulos.",
			a, b, sinVal, area),
		Facts: map[string]string{
			"value": strconv.Itoa(area), "a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"angle": strconv.Itoa(angle), "sin_val": sinVal,
		},
	}
}

// vectorMagnitudeGen measures a scaled triple, so the length the Pythagorean theorem produces is
// exact and the signs of the components are removed by the squaring.
type vectorMagnitudeGen struct{}

func (g *vectorMagnitudeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	t := computedTriples[rand.Intn(len(computedTriples))]
	k := 1 + rand.Intn(2+int(ctx.Difficulty*3))
	x, y := k*t[0], k*t[1]
	if rand.Intn(2) == 0 {
		x = -x
	}
	if rand.Intn(2) == 0 {
		y = -y
	}
	mag := k * t[2]
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o módulo do vetor \\(\\langle %d, %d \\rangle\\)?", x, y),
		Answer:   strconv.Itoa(mag),
		Explanation: fmt.Sprintf("O módulo de um vetor é o comprimento da seta da origem até sua ponta, que é a hipotenusa de um triângulo retângulo sobre suas componentes: \\(|\\langle x, y \\rangle| = \\sqrt{x^2 + y^2}\\). Aqui isso é \\(\\sqrt{%d + %d} = \\sqrt{%d} = %d\\). Elevar ao quadrado primeiro é o que torna os sinais das componentes irrelevantes: um vetor apontando para outro quadrante está à mesma distância da origem.",
			x*x, y*y, x*x+y*y, mag),
		Facts: map[string]string{
			"value": strconv.Itoa(mag), "x": strconv.Itoa(x), "y": strconv.Itoa(y),
			"x2": strconv.Itoa(x * x), "y2": strconv.Itoa(y * y), "sum": strconv.Itoa(x*x + y*y),
		},
	}
}

// vectorDotGen multiplies matching components and adds, which needs no triple and no formula: the
// answer is an integer for any pair of integer vectors, and it is negative exactly when the two
// point more away from each other than along.
type vectorDotGen struct{}

func (g *vectorDotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rng := 2 + 2*rand.Intn(1+int(ctx.Difficulty*3))
	a := trigSmallInt(-rng, rng)
	b := trigSmallInt(-rng, rng)
	if a == 0 && b == 0 {
		a = 1 // the question asks about two vectors, and one of them has to be there
	}
	c := trigSmallInt(-rng, rng)
	d := trigSmallInt(-rng, rng)
	// A zero dot product is left out: the vectors would be perpendicular, which the schema has no
	// step for. Both of the second vector's components have to move, because a zero product on
	// either side is enough to keep the sum at zero whatever the other one does.
	for i := 0; i < 20 && a*c+b*d == 0; i++ {
		c = trigSmallInt(-rng, rng)
		d = trigSmallInt(-rng, rng)
	}
	t1, t2 := a*c, b*d
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o produto escalar \\(\\langle %d, %d \\rangle \\cdot \\langle %d, %d \\rangle\\)?", a, b, c, d),
		Answer:   strconv.Itoa(t1 + t2),
		Explanation: fmt.Sprintf("O produto escalar multiplica as componentes correspondentes e soma os produtos: \\(\\langle a, b \\rangle \\cdot \\langle c, d \\rangle = ac + bd\\). Aqui \\((%d)(%d) + (%d)(%d) = %d + (%d) = %d\\). É um único número, e não um vetor, e seu sinal indica se os dois apontam amplamente no mesmo sentido ou em sentidos opostos.",
			a, c, b, d, t1, t2, t1+t2),
		Facts: map[string]string{
			"value": strconv.Itoa(t1 + t2), "a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"c": strconv.Itoa(c), "d": strconv.Itoa(d), "t1": strconv.Itoa(t1), "t2": strconv.Itoa(t2),
		},
	}
}

// phaseShiftGen reads a horizontal shift off a sinusoid whose constant is a whole multiple of the
// coefficient on x, so the quotient is exact and the answer is an integer number of degrees.
type phaseShiftGen struct{}

func (g *phaseShiftGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := 2 + rand.Intn(4+int(ctx.Difficulty*4))
	shift := 5 * (1 + rand.Intn(11))
	c := b * shift
	cc, dir, signed := strconv.Itoa(c), "direita", shift
	inner := fmt.Sprintf("%dx - %d^{\\circ}", b, c)
	if rand.Intn(2) == 0 {
		cc, dir, signed = "-"+strconv.Itoa(c), "esquerda", -shift
		inner = fmt.Sprintf("%dx + %d^{\\circ}", b, c)
	}
	a := 2 + rand.Intn(4)
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o deslocamento de fase de \\(y = %d\\sin(%s)\\), em graus? Dê um deslocamento para a direita como positivo e um deslocamento para a esquerda como negativo.", a, inner),
		Answer:   strconv.Itoa(signed),
		Explanation: fmt.Sprintf("O deslocamento de fase é o deslocamento horizontal da onda, e é onde o argumento do seno se anula. Igualando \\(%s = 0\\), obtemos \\(%dx = %s^{\\circ}\\), então \\(x = %d^{\\circ}\\): o gráfico está %d graus à %s. Dividir a constante pelo coeficiente de \\(x\\) é o que separa o deslocamento do período, que é determinado apenas pelo coeficiente.",
			inner, b, cc, signed, shift, dir),
		Facts: map[string]string{
			"value": strconv.Itoa(signed), "a": strconv.Itoa(a), "b": strconv.Itoa(b),
			"c_signed": cc, "shift": strconv.Itoa(shift), "dir": dir, "inner": inner,
		},
	}
}
