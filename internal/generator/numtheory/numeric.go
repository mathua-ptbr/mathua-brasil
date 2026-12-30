package numtheory

// The numeric number-theory concepts the domain was missing: the divisor count and divisor sum, the
// exponent of a prime in a factorial, solving a linear congruence, the hypotenuse of a primitive
// Pythagorean triple, the number of quadratic residues, and reading a numeral in another base.
//
// The domain had twenty-five concepts and most of them `multiple_choice`, which is the
// recognition-shaped surface section 4.2 of docs/content-expansion.md measures. These seven are
// computed, and the two that already existed as multiple-choice questions -- divisibility and the
// Legendre symbol -- are extended rather than repeated: a divisibility question is "does it divide",
// and the divisor count is the arithmetic that follows from a factorisation.
//
// Every answer is an integer by construction: the numbers are built from known prime powers, the
// congruence is solved with a unit coefficient so the solution is unique, the triple is primitive by
// construction, and the quadratic-residue count is half of one less than the modulus.
import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerNumeric(reg *generator.Registry) {
	reg.Register("nt.divisor.count", &divisorCountGen{})
	reg.Register("nt.divisor.sum", &divisorSumGen{})
	reg.Register("nt.prime.exponent", &primeExponentGen{})
	reg.Register("nt.congruence.linear", &linearCongruenceGen{})
	reg.Register("nt.pythagorean.hypotenuse", &pythagoreanGen{})
	reg.Register("nt.residue.count", &residueCountGen{})
	reg.Register("nt.base.convert", &baseConvertGen{})
}

func smallInt(lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return lo + rand.Intn(hi-lo+1)
}

// primePower is one term of a factorisation.
type primePower struct {
	p, e int
}

// factorisation builds a number from small prime powers and returns it with its factorisation.
func factorisation(ctx generator.GeneratorContext) (int, []primePower) {
	primes := []int{2, 3, 5, 7}
	n := 1
	var fs []primePower
	for _, p := range primes {
		if rand.Intn(3) == 0 {
			continue
		}
		e := 1 + rand.Intn(1+int(ctx.Difficulty*3))
		n *= powInt(p, e)
		fs = append(fs, primePower{p: p, e: e})
	}
	if len(fs) == 0 {
		n = 4
		fs = []primePower{{p: 2, e: 2}}
	}
	return n, fs
}

func powInt(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}

// factorString renders a factorisation for the explanation. A builder rather than repeated
// concatenation: make lint-go rejects a quadratic string build (AIL071), and this loop is one.
func factorString(fs []primePower) string {
	var b strings.Builder
	for i, f := range fs {
		if i > 0 {
			b.WriteString(" * ")
		}
		fmt.Fprintf(&b, "%d^%d", f.p, f.e)
	}
	return b.String()
}

// divisorCountGen counts divisors from the exponents: the count is the product of one more than each.
type divisorCountGen struct{}

func (g *divisorCountGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n, fs := factorisation(ctx)
	count := 1
	for _, f := range fs {
		count *= f.e + 1
	}
	return generator.Problem{
		Question: fmt.Sprintf("Quantos divisores positivos tem o número %d?", n),
		Answer:   fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Fatore primeiro: %d = %s. Todo divisor é formado escolhendo um expoente para cada primo, então as escolhas se multiplicam: cada expoente aqui oferece uma opção a mais que o seu valor, e o produto é %d.",
			n, factorString(fs), count),
		Facts: map[string]string{"count": fmt.Sprintf("%d", count), "n": fmt.Sprintf("%d", n)},
	}
}

// divisorSumGen sums the divisors from the same factorisation, each prime contributing a geometric
// series.
type divisorSumGen struct{}

func (g *divisorSumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n, fs := factorisation(ctx)
	sum := 1
	for _, f := range fs {
		// 1 + p + ... + p^e
		term := 0
		for i := 0; i <= f.e; i++ {
			term += powInt(f.p, i)
		}
		sum *= term
	}
	return generator.Problem{
		Question: fmt.Sprintf("Qual é a soma dos divisores positivos de %d?", n),
		Answer:   fmt.Sprintf("%d", sum),
		Explanation: fmt.Sprintf("Com %d = %s, cada primo contribui com a série 1 + p + ... + p^e, e as séries se multiplicam: o produto delas é %d. Escolher um termo de cada série é o mesmo que escolher um divisor.",
			n, factorString(fs), sum),
		Facts: map[string]string{"sum": fmt.Sprintf("%d", sum), "n": fmt.Sprintf("%d", n)},
	}
}

// primeExponentGen applies Legendre's formula, which sums the floors of n divided by the powers of p.
type primeExponentGen struct{}

func (g *primeExponentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := []int{2, 3, 5, 7}[rand.Intn(4)]
	n := 5 + rand.Intn(40+int(ctx.Difficulty*120))
	exp := 0
	for q := p; q <= n; q *= p {
		exp += n / q
	}
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o expoente de %d na fatoração em primos de %d! ?", p, n),
		Answer:   fmt.Sprintf("%d", exp),
		Explanation: fmt.Sprintf("Conte quantos múltiplos de cada potência de %d existem em %d!: o piso de %d/%d, mais o piso de %d/%d^2, e assim por diante até a potência ultrapassar %d. O total é %d, e os pisos são contados porque um múltiplo de p^2 contribui com dois fatores de p.",
			p, n, n, p, n, p, n, exp),
		Facts: map[string]string{"exponent": fmt.Sprintf("%d", exp), "prime": fmt.Sprintf("%d", p), "n": fmt.Sprintf("%d", n)},
	}
}

// linearCongruenceGen uses a unit coefficient, so the solution is unique modulo the modulus.
type linearCongruenceGen struct{}

func (g *linearCongruenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 5 + rand.Intn(10+int(ctx.Difficulty*20))
	a := smallInt(2, m-1)
	for gcdInt(a, m) != 1 {
		a = smallInt(2, m-1)
	}
	x := smallInt(0, m-1)
	b := (a * x) % m
	return generator.Problem{
		Question: fmt.Sprintf("Resolva a congruência \\\\(%dx \\equiv %d \\pmod{%d}\\\\), dando a menor solução não negativa.", a, b, m),
		Answer:   fmt.Sprintf("%d", x),
		Explanation: fmt.Sprintf("O coeficiente %d é coprimo com %d, então ele tem inverso módulo %d e a solução é única. Multiplicando ambos os lados por esse inverso obtemos x ≡ %d (mod %d), e esse resíduo é o menor não negativo.",
			a, m, m, x, m),
		Facts: map[string]string{"solution": fmt.Sprintf("%d", x), "modulus": fmt.Sprintf("%d", m)},
	}
}

// pythagoreanGen builds a primitive triple from Euclid's formula.
type pythagoreanGen struct{}

func (g *pythagoreanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 2 + rand.Intn(4+int(ctx.Difficulty*5))
	n := 1 + rand.Intn(m-1)
	for (m-n)%2 == 0 || gcdInt(m, n) != 1 {
		n = 1 + rand.Intn(m-1)
		if m-n == 0 {
			m++
		}
	}
	odd := m*m - n*n
	even := 2 * m * n
	hyp := m*m + n*n
	return generator.Problem{
		Question: fmt.Sprintf("A fórmula de Euclides gera um terno pitagórico primitivo a partir de %d e %d. Qual é a sua hipotenusa?", m, n),
		Answer:   fmt.Sprintf("%d", hyp),
		Explanation: fmt.Sprintf("A fórmula é (m^2 - n^2, 2mn, m^2 + n^2): aqui isso é (%d, %d, %d), e %d^2 + %d^2 = %d^2. As condições sobre m e n -- coprimos e de paridades opostas -- são o que torna o terno primitivo em vez de um múltiplo de um menor.",
			odd, even, hyp, odd, even, hyp),
		Facts: map[string]string{"hypotenuse": fmt.Sprintf("%d", hyp), "leg_odd": fmt.Sprintf("%d", odd), "leg_even": fmt.Sprintf("%d", even)},
	}
}

// residueCountGen uses an odd prime, where exactly half of the non-zero residues are squares.
type residueCountGen struct{}

func (g *residueCountGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{7, 11, 13, 17, 19, 23, 29, 31}
	p := primes[rand.Intn(len(primes))]
	count := (p - 1) / 2
	return generator.Problem{
		Question: fmt.Sprintf("Quantos resíduos quadráticos não nulos existem módulo %d?", p),
		Answer:   fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Elevar ao quadrado emparelha os resíduos não nulos: k e -k têm o mesmo quadrado, então os %d resíduos não nulos formam %d pares e cada par dá um quadrado. É por isso que exatamente metade dos resíduos não nulos são quadráticos, e por isso o símbolo de Legendre é definido como é.",
			p, count),
		Facts: map[string]string{"count": fmt.Sprintf("%d", count), "prime": fmt.Sprintf("%d", p)},
	}
}

// baseConvertGen asks for the value of a numeral in another base.
type baseConvertGen struct{}

func (g *baseConvertGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	base := 2 + rand.Intn(8)
	digits := 2 + rand.Intn(3+int(ctx.Difficulty*3))
	val := 0
	var b strings.Builder
	for i := 0; i < digits; i++ {
		d := rand.Intn(base)
		if i == 0 && d == 0 {
			d = 1
		}
		val = val*base + d
		fmt.Fprintf(&b, "%d", d)
	}
	numeral := b.String()
	return generator.Problem{
		Question: fmt.Sprintf("Qual é o valor do numeral %s na base %d, escrito na base dez?", numeral, base),
		Answer:   fmt.Sprintf("%d", val),
		Explanation: fmt.Sprintf("O numeral %s na base %d se expande como %s = %d. Cada dígito é um coeficiente sobre uma potência da base, a mesma regra de valor posicional da base dez, com potências de %d em vez de potências de dez.",
			numeral, base, baseConvertExpansion(numeral, base), val, base),
		Facts: map[string]string{"value": fmt.Sprintf("%d", val), "base": fmt.Sprintf("%d", base)},
	}
}

// baseConvertExpansion spells out the place-value sum, so the explanation
// shows the arithmetic rather than only describing it.
func baseConvertExpansion(numeral string, base int) string {
	var b strings.Builder
	for i, ch := range numeral {
		if i > 0 {
			b.WriteString(" + ")
		}
		digit := int(ch - '0')
		place := 1
		for j := 0; j < len(numeral)-1-i; j++ {
			place *= base
		}
		fmt.Fprintf(&b, "%d×%d", digit, place)
	}
	return b.String()
}

// gcdInt is the Euclidean algorithm, used for the coprimality conditions.
func gcdInt(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}
