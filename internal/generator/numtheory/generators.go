package numtheory

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("nt.basics.divisibility", &divisibilityGen{})
	reg.Register("nt.basics.gcd_euclidean", &gcdEuclideanGen{})
	reg.Register("nt.basics.modular", &modularGen{})
	reg.Register("nt.basics.congruence", &congruenceGen{})
	reg.Register("nt.adv.fermat_little", &fermatLittleGen{})
	reg.Register("nt.adv.euler_phi", &eulerPhiGen{})
	reg.Register("nt.adv.diophantine", &diophantineGen{})
	reg.Register("nt.app.crypto", &cryptoGen{})
	reg.Register("nt.basics.bezout", &bezoutGen{})
	reg.Register("nt.basics.crt", &crtGen{})
	reg.Register("nt.adv.wilson", &wilsonGen{})
	reg.Register("nt.basics.prime_inf", &primeInfGen{})
	reg.Register("nt.adv.quadratic_reciprocity", &quadraticReciprocityGen{})
	reg.Register("nt.adv.primitive_root", &primitiveRootGen{})
	reg.Register("nt.analytic.prime_number_theorem", &pntGen{})
	reg.Register("nt.adv.dirichlet", &dirichletGen{})
	reg.Register("nt.adv.sieve", &sieveGen{})
	reg.Register("nt.analytic.zeta", &zetaGen{})
	reg.Register("nt.adv.chebyshev", &chebyshevGen{})
	reg.Register("nt.adv.elliptic_curve", &ellipticCurveGen{})
	reg.Register("nt.adv.continued_fractions", &continuedFractionsGen{})
	reg.Register("nt.adv.class_number", &classNumberGen{})
	for id, kind := range map[string]string{
		"nt.basics.fta":               "fta",
		"nt.adv.arithmetic_functions": "arithmetic_functions",
		"nt.adv.gaussian_integers":    "gaussian_integers",
		"nt.adv.four_squares":         "four_squares",
		"nt.adv.hensel":               "hensel",
		"nt.adv.farey":                "farey",
		"nt.app.key_exchange":         "key_exchange",
		"nt.adv.quadratic_forms":      "quadratic_forms",
		"nt.adv.valuation":            "valuation",
	} {
		reg.Register(id, &ntBridgeGen{kind: kind})
	}
	registerNumeric(reg)
	registerBatch(reg)
	registerConversions(reg)
	registerWave3(reg)
	registerWave18(reg)
	registerWave18Rest(reg)
}

type divisibilityGen struct{}

func (g *divisibilityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	d := 2 + rand.Intn(scale*10-1)
	q := 2 + rand.Intn(scale*12-1)
	a := d * q
	return generator.Problem{
		Question:    fmt.Sprintf("Quanto é %d / %d? (digite um número)", a, d),
		Answer:      fmt.Sprintf("%d", q),
		Explanation: fmt.Sprintf("%d / %d = %d porque %d = %d x %d.", a, d, q, a, d, q),
		Facts:       map[string]string{"a": fmt.Sprintf("%d", a), "d": fmt.Sprintf("%d", d), "quotient": fmt.Sprintf("%d", q)},
	}
}

type gcdEuclideanGen struct{}

func (g *gcdEuclideanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*37)) + 12
	b := rand.Intn(max(1, scale*37)) + 12
	gcd := mathutil.GCD(a, b)
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o MDC de %d e %d usando o algoritmo de Euclides.", a, b),
		Answer:      fmt.Sprintf("%d", gcd),
		Explanation: fmt.Sprintf("MDC(%d, %d) = %d (calculado pelo algoritmo de Euclides).", a, b, gcd),
	}
}

type modularGen struct{}

func (g *modularGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*30)) + 5
	m := rand.Intn(max(1, scale*16)) + 2
	ans := a % m
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule \\(%d \\bmod %d\\).", a, m),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("%d mod %d = %d porque %d = %d x %d + %d.", a, m, ans, a, m, a/m, ans),
	}
}

type congruenceGen struct{}

func (g *congruenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 2 + rand.Intn(29)
	a := rand.Intn(500)
	r := ((a % m) + m) % m
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é o menor resíduo de %d mod %d? (digite um número)", a, m),
		Answer:      fmt.Sprintf("%d", r),
		Explanation: fmt.Sprintf("%d = %d x %d + %d, então o menor resíduo é %d.", a, m, (a-r)/m, r, r),
		Facts:       map[string]string{"a": fmt.Sprintf("%d", a), "m": fmt.Sprintf("%d", m), "residue": fmt.Sprintf("%d", r)},
	}
}

type fermatLittleGen struct{}

func (g *fermatLittleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{3, 5, 7, 11, 13}
	p := primes[rand.Intn(len(primes))]
	a := rand.Intn(p-2) + 2
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Pelo pequeno teorema de Fermat, quanto é \\(%d^{%d} \\bmod %d\\)?", a, p-1, p),
			Answer:      "1",
			Explanation: fmt.Sprintf("Fermat: \\(a^{p-1} \\equiv 1 \\pmod{p}\\) para \\(a\\) coprimo com \\(p=%d\\).", p),
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Pelo pequeno teorema de Fermat, quanto é \\(%d^{%d} \\bmod %d\\)?", a, p, p),
		Answer:      fmt.Sprintf("%d", a),
		Explanation: fmt.Sprintf("Multiplique Fermat por \\(a\\): \\(a^{p} \\equiv a \\pmod{%d}\\), então a resposta é %d.", p, a),
	}
}

type eulerPhiGen struct{}

func (g *eulerPhiGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(max(1, scale*23)) + 8
	phi := 0
	for k := 1; k <= n; k++ {
		if mathutil.GCD(k, n) == 1 {
			phi++
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quanto é \\(\\varphi(%d)\\) (função totiente de Euler)?", n),
		Answer:      fmt.Sprintf("%d", phi),
		Explanation: fmt.Sprintf("\\(\\varphi(%d) = %d\\) (números \\(1 \\ldots %d\\) coprimos com %d).", n, phi, n, n),
	}
}

type diophantineGen struct{}

func (g *diophantineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	x := 1 + rand.Intn(scale*10)
	y := 1 + rand.Intn(scale*10)
	c := 3*x + 5*y
	return generator.Problem{
		Question:    fmt.Sprintf("Uma solução de 3x + 5y = %d tem x = %d. Qual é o valor de y? (digite um número)", c, x),
		Answer:      fmt.Sprintf("%d", y),
		Explanation: fmt.Sprintf("Substitua x = %d: 3 x %d + 5y = %d, então 5y = %d e y = %d.", x, x, c, c-3*x, y),
		Facts:       map[string]string{"c": fmt.Sprintf("%d", c), "x": fmt.Sprintf("%d", x), "y": fmt.Sprintf("%d", y)},
	}
}

type cryptoGen struct{}

func (g *cryptoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{3, 5, 7, 11, 13}
	p := primes[rand.Intn(len(primes))]
	q := primes[rand.Intn(len(primes))]
	for q == p {
		q = primes[rand.Intn(len(primes))]
	}
	n := p * q
	return generator.Problem{
		Question:    fmt.Sprintf("No RSA, se \\(p=%d\\) e \\(q=%d\\), qual é o valor de \\(n\\)?", p, q),
		Answer:      fmt.Sprintf("%d", n),
		Explanation: fmt.Sprintf("n = p x q = %d x %d = %d.", p, q, n),
	}
}

type bezoutGen struct{}

func (g *bezoutGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*12)) + 6
	b := rand.Intn(max(1, scale*12)) + 6
	gcd := mathutil.GCD(a, b)
	return generator.Problem{
		Question:    fmt.Sprintf("Pela identidade de Bézout, o menor inteiro positivo da forma \\(%d x + %d y\\) é \\(\\gcd(%d,%d)\\). Qual é ele?", a, b, a, b),
		Answer:      fmt.Sprintf("%d", gcd),
		Explanation: fmt.Sprintf("O conjunto \\(\\{%d x + %d y\\}\\) contém exatamente os múltiplos de \\(\\gcd(%d,%d)=%d\\).", a, b, a, b, gcd),
	}
}

type crtGen struct{}

func (g *crtGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mods := [][2]int{{3, 5}, {3, 7}, {4, 9}, {5, 7}, {5, 9}}
	pair := mods[rand.Intn(len(mods))]
	m1, m2 := pair[0], pair[1]
	if m1 == 4 && m2 == 9 {
		// keep coprime
	}
	r1 := rand.Intn(m1)
	r2 := rand.Intn(m2)
	// brute solve
	M := m1 * m2
	sol := 0
	for x := 0; x < M; x++ {
		if x%m1 == r1 && x%m2 == r2 {
			sol = x
			break
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o menor \\(x \\ge 0\\) com \\(x \\equiv %d \\pmod{%d}\\) e \\(x \\equiv %d \\pmod{%d}\\).", r1, m1, r2, m2),
		Answer:      fmt.Sprintf("%d", sol),
		Explanation: fmt.Sprintf("Pesquise \\(0 \\le x < %d\\): \\(x=%d\\) satisfaz ambas as congruências.", M, sol),
	}
}

type wilsonGen struct{}

func (g *wilsonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Any prime works: the factorial is computed modulo p rather than recalled,
	// so the answer is derived for each draw. The list spans small primes where
	// Wilson is checkable by hand up to 29 where it is not.
	primes := []int{3, 5, 7, 11, 13, 17, 19, 23, 29}
	p := primes[rand.Intn(len(primes))]
	// (p-1)! mod p = p-1 by Wilson
	fact := 1
	for i := 2; i <= p-1; i++ {
		fact = (fact * i) % p
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Pelo teorema de Wilson, qual é o valor de \\((%d-1)! \\bmod %d\\)? (p=%d é primo)", p, p, p),
		Answer:      fmt.Sprintf("%d", fact),
		Explanation: fmt.Sprintf("Wilson: \\((p-1)! \\equiv -1 \\equiv %d \\pmod{%d}\\).", p-1, p),
	}
}

type primeInfGen struct{}

func (g *primeInfGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Vary which primes Euclid multiplies, not just the arithmetic. The KP
	// ordinal sets the size of the set so all three branches stay distinct.
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19}
	size := 2
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		size = ctx.KPOrdinal + 1
	} else if ctx.KPOrdinal == 0 {
		size = 2 + rand.Intn(3)
	}
	perm := rand.Perm(len(primes))
	chosen := make([]int, 0, size)
	for _, i := range perm[:size] {
		chosen = append(chosen, primes[i])
	}
	sort.Ints(chosen)
	prod := 1
	for _, p := range chosen {
		prod *= p
	}
	n := prod + 1
	return generator.Problem{
		Question:    fmt.Sprintf("A construção de Euclides começa com os primos \\(%s\\). Multiplique-os e some 1. Qual é o valor de \\(N\\)? (digite um número)", joinProd(chosen)),
		Answer:      fmt.Sprintf("%d", n),
		Explanation: fmt.Sprintf("Os primos são \\(%s\\). O produto deles é %d, e somando 1 obtemos \\(N = %d\\).", joinProd(chosen), prod, n),
		Facts:       map[string]string{"product": fmt.Sprintf("%d", prod), "N": fmt.Sprintf("%d", n)},
	}
}

func joinProd(primes []int) string {
	var s strings.Builder
	for i, p := range primes {
		if i > 0 {
			s.WriteString("\\times ")
		}
		fmt.Fprintf(&s, "%d", p)
	}
	return s.String()
}

type quadraticReciprocityGen struct{}

func (g *quadraticReciprocityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return quadraticReciprocityProblem()
}

type primitiveRootGen struct{}

func (g *primitiveRootGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return primitiveRootProblem()
}

type pntGen struct{}

func (g *pntGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return primeNumberTheoremProblem()
}

type sieveGen struct{}

func (g *sieveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return sieveProblem()
}

type zetaGen struct{}

func (g *zetaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return zetaProblem()
}

type classNumberGen struct{}

func (g *classNumberGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return classNumberProblem()
}
