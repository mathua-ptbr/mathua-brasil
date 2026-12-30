package numtheory

// Wave 18 number theory: analytic number theory, applications, and Diophantine
// equations. Every family publishes the parameters it drew in Facts so
// wave18_test.go can recompute the answer.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave18(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"nt.analytic.dirichlet_series":    "dirichlet_series",
		"nt.analytic.euler_product":       "euler_product",
		"nt.analytic.continuation":        "continuation",
		"nt.analytic.functional_equation": "functional_equation",
		"nt.analytic.zero_count":          "zero_count",
		"nt.analytic.explicit_formula":    "explicit_formula",
		"nt.analytic.mertens":             "mertens",
		"nt.analytic.abel":                "abel",
		"nt.analytic.dirichlet_l":         "dirichlet_l",
		"nt.analytic.bias":                "bias",
		"nt.app.rsa_keygen":               "rsa_keygen",
		"nt.app.elgamal":                  "elgamal",
		"nt.app.secret_sharing":           "secret_sharing",
		"nt.app.checksum":                 "checksum",
		"nt.app.zero_knowledge":           "zero_knowledge",
		"nt.app.ecc":                      "ecc",
		"nt.app.primality_cert":           "primality_cert",
		"nt.app.reed_solomon":             "reed_solomon",
		"nt.app.factorization":            "factorization",
		"nt.app.universal_hashing":        "universal_hashing",
		"nt.dio.three_squares":            "three_squares",
		"nt.dio.waring":                   "waring",
		"nt.dio.markov":                   "markov",
		"nt.dio.mordell":                  "mordell",
		"nt.dio.catalan":                  "catalan",
		"nt.dio.abc":                      "abc",
		"nt.dio.taxicab":                  "taxicab",
		"nt.dio.frobenius":                "frobenius",
		"nt.dio.fermat_last":              "fermat_last",
		"nt.dio.four_cubes":               "four_cubes",
	} {
		reg.Register(id, &w18Gen{kind: kind})
	}
}

type w18Gen struct{ kind string }

func (g *w18Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "dirichlet_series":
		return w18DirichletSeries(o)
	case "euler_product":
		return w18EulerProduct(o)
	case "continuation":
		return w18Continuation(o)
	case "functional_equation":
		return w18FunctionalEquation(o)
	case "zero_count":
		return w18ZeroCount(o)
	case "explicit_formula":
		return w18ExplicitFormula(o)
	case "mertens":
		return w18Mertens(o)
	case "abel":
		return w18Abel(o)
	case "dirichlet_l":
		return w18DirichletL(o)
	case "bias":
		return w18Bias(o)
	case "rsa_keygen":
		return w18RSA(o)
	case "elgamal":
		return w18ElGamal(o)
	case "secret_sharing":
		return w18SecretSharing(o)
	case "checksum":
		return w18Checksum(o)
	case "zero_knowledge":
		return w18ZeroKnowledge(o)
	case "ecc":
		return w18ECC(o)
	case "primality_cert":
		return w18PrimalityCert(o)
	case "reed_solomon":
		return w18ReedSolomon(o)
	case "factorization":
		return w18Factorization(o)
	case "universal_hashing":
		return w18UniversalHashing(o)
	case "three_squares":
		return w18ThreeSquares(o)
	case "waring":
		return w18Waring(o)
	case "markov":
		return w18Markov(o)
	case "mordell":
		return w18Mordell(o)
	case "catalan":
		return w18Catalan(o)
	case "abc":
		return w18ABC(o)
	case "taxicab":
		return w18Taxicab(o)
	case "frobenius":
		return w18Frobenius(o)
	case "fermat_last":
		return w18FermatLast(o)
	case "four_cubes":
		return w18FourCubes(o)
	}
	return w18RestGenerate(g.kind, o)
}

func w18N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w18P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w18I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w18GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func w18ExtGCD(a, b int) (int, int) {
	oldR, r := a, b
	oldS, s := 1, 0
	for r != 0 {
		q := oldR / r
		oldR, r = r, oldR-q*r
		oldS, s = s, oldS-q*s
	}
	return oldR, oldS
}

func w18ModInverse(a, m int) int {
	g, x := w18ExtGCD(((a%m)+m)%m, m)
	if g != 1 {
		return 0
	}
	return ((x % m) + m) % m
}

func w18PowMod(base, exp, mod int) int {
	result := 1
	base %= mod
	for exp > 0 {
		if exp&1 == 1 {
			result = result * base % mod
		}
		base = base * base % mod
		exp >>= 1
	}
	return result
}

func w18IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n%2 == 0 {
		return n == 2
	}
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func w18PrimesUpTo(n int) []int {
	var out []int
	for i := 2; i <= n; i++ {
		if w18IsPrime(i) {
			out = append(out, i)
		}
	}
	return out
}

func w18FactorCounts(n int) map[int]int {
	out := map[int]int{}
	for d := 2; d*d <= n; d++ {
		for n%d == 0 {
			out[d]++
			n /= d
		}
	}
	if n > 1 {
		out[n]++
	}
	return out
}

func w18Omega(n int) int {
	total := 0
	for _, e := range w18FactorCounts(n) {
		total += e
	}
	return total
}

func w18DistinctFactors(n int) int { return len(w18FactorCounts(n)) }

func w18Totient(n int) int {
	count := 0
	for k := 1; k <= n; k++ {
		if w18GCD(k, n) == 1 {
			count++
		}
	}
	return count
}

func w18FloorSqrt(n int) int {
	r := int(math.Sqrt(float64(n)))
	for (r+1)*(r+1) <= n {
		r++
	}
	for r*r > n {
		r--
	}
	return r
}

func w18CeilSqrt(n int) int {
	r := w18FloorSqrt(n)
	if r*r < n {
		r++
	}
	return r
}

func w18Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func w18IPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func w18Mobius(n int) int {
	counts := w18FactorCounts(n)
	for _, e := range counts {
		if e > 1 {
			return 0
		}
	}
	if len(counts)%2 == 0 {
		return 1
	}
	return -1
}

func w18SquarefreeCount(n int) int {
	count := 0
	for k := 1; k <= n; k++ {
		if w18Mobius(k) != 0 {
			count++
		}
	}
	return count
}

// ---------------------------------------------------------------------------
// Analytic number theory
// ---------------------------------------------------------------------------

func w18DirichletSeries(o int) generator.Problem {
	switch o {
	case 1:
		p := []int{2, 3, 5, 7, 11}[rand.Intn(5)]
		a := w18N(1, 5)
		k := w18N(1, 4)
		ans := w18Binom(a+k-1, k-1)
		f := map[string]string{}
		w18I(f, "p", p)
		w18I(f, "a", a)
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Na série de Dirichlet para a k-ésima potência de zeta com k=%d, qual é o coeficiente de n^{-s} quando n é %d elevado à potência %d?", k, p, a), strconv.Itoa(ans), fmt.Sprintf("O fator local é (1 + p^{-s} + p^{-2s} + ...)^k, então o coeficiente em p^{-a s} é C(a+k-1, k-1) = %d.", ans), f)
	case 2:
		primes := []int{2, 3, 5, 7, 11}
		p := primes[rand.Intn(len(primes))]
		n := 1
		if rand.Intn(2) == 0 {
			n = w18IPow(p, w18N(1, 4))
		} else {
			q := primes[rand.Intn(len(primes))]
			for q == p {
				q = primes[rand.Intn(len(primes))]
			}
			n = p * q
			if rand.Intn(2) == 0 {
				r := primes[rand.Intn(len(primes))]
				for r == p || r == q {
					r = primes[rand.Intn(len(primes))]
				}
				n *= r
			}
		}
		mu := w18Mobius(n)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("O coeficiente de n^{-s} em 1/zeta(s) é o valor de Möbius mu(n). Qual é o valor de mu(%d)?", n), strconv.Itoa(mu), fmt.Sprintf("Fatore %d e conte seus primos distintos; mu é zero em um primo repetido, caso contrário é menos um elevado ao número de primos distintos.", n), f)
	default:
		p := []int{2, 3, 5}[rand.Intn(3)]
		a := w18N(1, 5)
		if rand.Intn(2) == 0 {
			n := w18IPow(p, a)
			ans := a + 1
			f := map[string]string{}
			w18I(f, "n", n)
			return w18P(o, fmt.Sprintf("O coeficiente de n^{-s} no quadrado de zeta é a contagem de divisores d(n). Qual é o valor de d(%d)?", n), strconv.Itoa(ans), fmt.Sprintf("A contagem de divisores de p^a é a+1, e aqui o expoente é %d.", a), f)
		}
		q := []int{3, 5, 7}[rand.Intn(3)]
		if q == p {
			q = 7
		}
		b := w18N(1, 3)
		n := w18IPow(p, a) * w18IPow(q, b)
		ans := (a + 1) * (b + 1)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("O coeficiente de n^{-s} no quadrado de zeta é a contagem de divisores d(n). Qual é o valor de d(%d)?", n), strconv.Itoa(ans), fmt.Sprintf("Fatore n e multiplique um mais cada expoente primo, obtendo %d.", ans), f)
	}
}

func w18EulerProduct(o int) generator.Problem {
	switch o {
	case 1:
		n := 10 + 5*w18N(0, 38)
		ans := len(w18PrimesUpTo(n))
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Truncar o produto de Euler nos primos até %d deixa um fator local por primo. Quantos fatores há?", n), strconv.Itoa(ans), fmt.Sprintf("Conte os primos até %d, que são %d.", n, ans), f)
	case 2:
		bound := []int{3, 5, 7, 11}[rand.Intn(4)]
		k := w18N(1, 4)
		primes := w18PrimesUpTo(bound)
		ans := 1
		for range primes {
			ans *= k + 1
		}
		f := map[string]string{}
		w18I(f, "bound", bound)
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("No produto de Euler truncado sobre os primos até %d, cada expoente varia de 0 a %d. Quantas escolhas de expoente existem?", bound, k), strconv.Itoa(ans), fmt.Sprintf("Cada um dos %d primos contribui com %d escolhas, então o produto é %d.", len(primes), k+1, ans), f)
	default:
		k := w18N(1, 20)
		ans := w18PrimesUpTo(100)[k]
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Se o produto de Euler for truncado após os primeiros %d primos, qual é o próximo primo omitido?", k), strconv.Itoa(ans), fmt.Sprintf("Liste os primos em ordem e tome a posição %d contando a partir de um.", k+1), f)
	}
}

func w18Continuation(o int) generator.Problem {
	switch o {
	case 1:
		m := w18N(1, 30)
		ans := 2 * m
		f := map[string]string{}
		w18I(f, "m", m)
		return w18P(o, fmt.Sprintf("O valor zeta(2m) é um múltiplo racional de pi elevado a alguma potência. Para m=%d, qual é esse expoente?", m), strconv.Itoa(ans), fmt.Sprintf("Os valores pares de zeta carregam pi elevado a 2m, que aqui é %d.", ans), f)
	case 2:
		m := w18N(1, 20)
		ans := 2 * m
		f := map[string]string{}
		w18I(f, "m", m)
		return w18P(o, fmt.Sprintf("O valor de zeta em menos %d é menos o número de Bernoulli B em 2m dividido por 2m, com m=%d. Qual é o divisor 2m, antes de qualquer cancelamento?", 2*m-1, m), strconv.Itoa(ans), fmt.Sprintf("Duas vezes %d é %d; o denominador reduzido divide esse valor.", m, ans), f)
	default:
		k := w18N(1, 40)
		ans := 2 * k
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("O k-ésimo zero trivial de zeta é o inteiro par negativo menos duas vezes k. Para k=%d, qual é o valor absoluto desse zero?", k), strconv.Itoa(ans), fmt.Sprintf("Os zeros triviais são menos 2, menos 4, menos 6 e assim por diante, então o valor absoluto é %d.", ans), f)
	}
}

func w18FunctionalEquation(o int) generator.Problem {
	switch o {
	case 1:
		s := w18N(2, 30)
		f := map[string]string{}
		w18I(f, "s", s)
		return w18P(o, fmt.Sprintf("A função zeta completada contém o fator pi elevado a menos s sobre dois. Para s=%d, escreva esse expoente como menos n sobre dois. Qual é n?", s), strconv.Itoa(s), fmt.Sprintf("O expoente é menos s/2, então n é igual a s, que é %d.", s), f)
	case 2:
		s := w18N(-20, 20)
		ans := 1 - s
		f := map[string]string{}
		w18I(f, "s", s)
		return w18P(o, fmt.Sprintf("A equação funcional relaciona a função zeta em s ao seu valor em 1 menos s. Para s=%d, qual é o argumento refletido?", s), strconv.Itoa(ans), fmt.Sprintf("Subtraia %d de um, obtendo %d.", s, ans), f)
	default:
		s := 2 * w18N(1, 30)
		ans := s / 2
		f := map[string]string{}
		w18I(f, "s", s)
		return w18P(o, fmt.Sprintf("O fator gama na função zeta completada é avaliado em s sobre dois. Para s=%d, qual é esse argumento?", s), strconv.Itoa(ans), fmt.Sprintf("Divida %d por dois para obter %d.", s, ans), f)
	}
}

func w18ZeroCount(o int) generator.Problem {
	switch o {
	case 1:
		k := w18N(2, 20)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Na altura T igual a 2 pi vezes %d, o fator principal T sobre 2 pi é igual a qual inteiro?", k), strconv.Itoa(k), fmt.Sprintf("Divida T por 2 pi, o que retorna %d.", k), f)
	case 2:
		k := w18N(2, 20)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Quantos zeros triviais da função zeta estão no eixo real entre menos duas vezes %d e zero, contando o extremo?", k), strconv.Itoa(k), fmt.Sprintf("Os zeros são menos 2, menos 4, até menos duas vezes %d, então há %d.", k, k), f)
	default:
		k := w18N(2, 20)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Os primeiros %d zeros não triviais acima do eixo real formam pares com seus conjugados abaixo dele. Quantos pares conjugados são esses?", k), strconv.Itoa(k), fmt.Sprintf("Cada zero acima forma par com exatamente um abaixo, então há %d pares.", k), f)
	}
}

func w18ExplicitFormula(o int) generator.Problem {
	switch o {
	case 1:
		k := w18N(1, 20)
		ans := w18IPow(10, k)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("A fórmula explícita tem termo principal x. Para x igual a dez elevado a %d, qual é o termo principal?", k), strconv.Itoa(ans), fmt.Sprintf("Dez elevado a %d é %d.", k, ans), f)
	case 2:
		k := w18N(1, 25)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Emparelhar os primeiros %d zeros não triviais com seus conjugados deixa quantos termos na soma dos zeros?", k), strconv.Itoa(k), fmt.Sprintf("Os pares conjugados se combinam em um termo real cada, então a contagem permanece %d.", k), f)
	default:
		k := 2 * w18N(1, 20)
		ans := w18IPow(10, k/2)
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Um zero na linha crítica contribui com um termo de tamanho x elevado a um meio. Para x igual a dez elevado a %d, qual é esse tamanho?", k), strconv.Itoa(ans), fmt.Sprintf("O expoente é metade de %d, então o valor é dez elevado a %d, que é %d.", k, k/2, ans), f)
	}
}

func w18Mertens(o int) generator.Problem {
	switch o {
	case 1:
		n := w18N(5, 40)
		sum := 0
		for k := 1; k <= n; k++ {
			sum += w18Mobius(k)
		}
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("A função de Mertens M(n) soma mu(k) para k de um até n. Qual é M(%d)?", n), strconv.Itoa(sum), fmt.Sprintf("Some os valores de Möbius até %d, cancelando inteiros livres de quadrados de paridade par contra paridade ímpar.", n), f)
	case 2:
		n := w18N(10, 60)
		ans := w18SquarefreeCount(n)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Quantos inteiros de um até %d são livres de quadrados?", n), strconv.Itoa(ans), fmt.Sprintf("Um inteiro é livre de quadrados exatamente quando seu valor de Möbius é diferente de zero. Faça a crivagem até %d e conte-os.", n), f)
	default:
		n := w18N(10, 120)
		ans := w18FloorSqrt(n)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("A cota elementar de Mertens mantém o valor absoluto de M(n) abaixo da raiz quadrada de n. Qual é o piso dessa cota para n=%d?", n), strconv.Itoa(ans), fmt.Sprintf("A raiz quadrada inteira de %d é %d.", n, ans), f)
	}
}

func w18Abel(o int) generator.Problem {
	switch o {
	case 1:
		n := w18N(5, 40)
		ans := n * (n + 1) / 2
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("A soma de Abel com coeficientes unitários e peso f(n)=n se reduz à soma de um mais dois até %d. Qual é essa soma?", n), strconv.Itoa(ans), fmt.Sprintf("A soma é n(n+1)/2, que é %d.", ans), f)
	case 2:
		n := w18N(3, 20)
		ans := n * (n + 1) * (2*n + 1) / 6
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Com coeficientes unitários e peso f(n)=n ao quadrado, a identidade de somatório dá a soma dos quadrados até %d. Qual é essa soma?", n), strconv.Itoa(ans), fmt.Sprintf("A soma dos quadrados é n(n+1)(2n+1)/6, que é %d.", ans), f)
	default:
		n := 2 * w18N(1, 25)
		ans := n * n / 2
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Aplicando a soma de Abel à soma de n até N=%d, substitui-se a soma pelo termo de fronteira N ao quadrado menos a integral de t de zero a N. Qual é o resultado?", n), strconv.Itoa(ans), fmt.Sprintf("A fronteira é N ao quadrado e a integral é N ao quadrado sobre dois, restando %d.", ans), f)
	}
}

func w18DirichletL(o int) generator.Problem {
	switch o {
	case 1:
		q := w18N(5, 40)
		ans := w18Totient(q)
		f := map[string]string{}
		w18I(f, "q", q)
		return w18P(o, fmt.Sprintf("Quantos caracteres de Dirichlet existem módulo %d?", q), strconv.Itoa(ans), fmt.Sprintf("O número de caracteres módulo q é a totiente de q, que é %d.", ans), f)
	case 2:
		q := 9 + 2*w18N(0, 90)
		omega := w18DistinctFactors(q)
		ans := 1 << omega
		f := map[string]string{}
		w18I(f, "q", q)
		return w18P(o, fmt.Sprintf("Para q ímpar=%d, o número de caracteres de Dirichlet reais módulo q é dois elevado ao número de fatores primos distintos. Qual é esse número?", q), strconv.Itoa(ans), fmt.Sprintf("O módulo tem %d fatores primos distintos, então há %d caracteres reais.", omega, ans), f)
	default:
		q := w18N(10, 200)
		ans := w18DistinctFactors(q)
		f := map[string]string{}
		w18I(f, "q", q)
		return w18P(o, fmt.Sprintf("O caractere principal módulo %d difere do caractere constante apenas nos primos que dividem o módulo. Quantos desses primos existem?", q), strconv.Itoa(ans), fmt.Sprintf("Fatore %d e conte os primos distintos, obtendo %d.", q, ans), f)
	}
}

func w18Bias(o int) generator.Problem {
	bound := 20 + 10*w18N(0, 58)
	primes := w18PrimesUpTo(bound)
	one, three := 0, 0
	for _, p := range primes {
		if p%4 == 1 {
			one++
		} else if p%4 == 3 {
			three++
		}
	}
	f := map[string]string{}
	w18I(f, "bound", bound)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Quantos primos até %d são congruentes a três módulo quatro?", bound), strconv.Itoa(three), fmt.Sprintf("Faça a crivo dos primos até %d e conte os congruentes a três módulo quatro, o que dá %d.", bound, three), f)
	case 2:
		return w18P(o, fmt.Sprintf("Quantos primos até %d são congruentes a um módulo quatro?", bound), strconv.Itoa(one), fmt.Sprintf("Faça a crivo dos primos até %d e conte os congruentes a um módulo quatro, o que dá %d.", bound, one), f)
	default:
		ans := three - one
		return w18P(o, fmt.Sprintf("Entre os primos até %d, qual é a contagem dos congruentes a três módulo quatro menos a contagem dos congruentes a um módulo quatro?", bound), strconv.Itoa(ans), fmt.Sprintf("As duas contagens são %d e %d, então a diferença é %d.", three, one, ans), f)
	}
}

// ---------------------------------------------------------------------------
// Applications
// ---------------------------------------------------------------------------

func w18RSA(o int) generator.Problem {
	primes := []int{11, 13, 17, 19, 23, 29, 31, 37, 41, 43}
	var p, q int
	for {
		p = primes[rand.Intn(len(primes))]
		q = primes[rand.Intn(len(primes))]
		if p != q {
			break
		}
	}
	n := p * q
	phi := (p - 1) * (q - 1)
	e := 17
	for w18GCD(e, phi) != 1 {
		q = primes[rand.Intn(len(primes))]
		if q == p {
			continue
		}
		n = p * q
		phi = (p - 1) * (q - 1)
	}
	f := map[string]string{}
	w18I(f, "p", p)
	w18I(f, "q", q)
	w18I(f, "e", e)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("RSA usa os primos p=%d e q=%d. Qual é o módulo público n?", p, q), strconv.Itoa(n), fmt.Sprintf("Multiplique os primos: %d vezes %d é %d.", p, q, n), f)
	case 2:
		return w18P(o, fmt.Sprintf("RSA usa os primos p=%d e q=%d. Qual é a totiente do módulo?", p, q), strconv.Itoa(phi), fmt.Sprintf("A totiente é (p-1)(q-1), que é %d.", phi), f)
	default:
		d := w18ModInverse(e, phi)
		return w18P(o, fmt.Sprintf("RSA usa p=%d e q=%d com expoente público %d. Qual é o expoente privado, o inverso de %d módulo a totiente?", p, q, e, e), strconv.Itoa(d), fmt.Sprintf("A totiente é %d, e o inverso de %d módulo ela é %d.", phi, e, d), f)
	}
}

func w18ElGamal(o int) generator.Problem {
	type params struct{ p, g int }
	all := []params{{23, 5}, {29, 2}, {31, 3}, {37, 2}, {41, 6}, {43, 3}, {47, 5}}
	pr := all[rand.Intn(len(all))]
	x := w18N(2, pr.p-2)
	k := w18N(2, pr.p-2)
	h := w18PowMod(pr.g, x, pr.p)
	c1 := w18PowMod(pr.g, k, pr.p)
	shared := w18PowMod(h, k, pr.p)
	f := map[string]string{}
	w18I(f, "p", pr.p)
	w18I(f, "g", pr.g)
	w18I(f, "x", x)
	w18I(f, "k", k)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("ElGamal usa o primo %d, gerador %d e expoente privado %d. Qual é o valor público g elevado a x módulo p?", pr.p, pr.g, x), strconv.Itoa(h), fmt.Sprintf("Eleve %d à potência %d módulo %d, obtendo %d.", pr.g, x, pr.p, h), f)
	case 2:
		return w18P(o, fmt.Sprintf("ElGamal usa o primo %d e gerador %d com expoente efêmero %d. Qual é o primeiro componente do texto cifrado g elevado a k módulo p?", pr.p, pr.g, k), strconv.Itoa(c1), fmt.Sprintf("Eleve %d à potência %d módulo %d, obtendo %d.", pr.g, k, pr.p, c1), f)
	default:
		return w18P(o, fmt.Sprintf("ElGamal usa o primo %d, gerador %d, expoente privado %d e expoente efêmero %d. Qual é o segredo compartilhado h elevado a k módulo p?", pr.p, pr.g, x, k), strconv.Itoa(shared), fmt.Sprintf("O valor público é %d, e elevá-lo a %d módulo %d dá %d.", h, k, pr.p, shared), f)
	}
}

func w18SecretSharing(o int) generator.Problem {
	p := []int{17, 19, 23, 29, 31}[rand.Intn(5)]
	switch o {
	case 1:
		n := w18N(3, 12)
		k := w18N(2, n)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Um esquema de compartilhamento de Shamir %d-de-%d é configurado. Quantas partes são necessárias para reconstruir o segredo?", k, n), strconv.Itoa(k), fmt.Sprintf("O limiar é o número de pontos que determinam o polinômio, que é %d.", k), f)
	case 2:
		s := w18N(1, p-1)
		a := w18N(1, p-1)
		f1 := (s + a) % p
		f2 := (s + 2*a) % p
		secret := ((2*f1-f2)%p + p) % p
		f := map[string]string{}
		w18I(f, "p", p)
		w18I(f, "f1", f1)
		w18I(f, "f2", f2)
		return w18P(o, fmt.Sprintf("Um esquema de compartilhamento 2-de-3 funciona módulo %d e dá a parte um igual a %d e a parte dois igual a %d. Qual é o segredo?", p, f1, f2), strconv.Itoa(secret), fmt.Sprintf("Interpole a reta em zero: duas vezes a primeira parte menos a segunda, módulo %d, dá %d.", p, secret), f)
	default:
		s := w18N(1, p-1)
		a := w18N(1, p-1)
		b := w18N(1, p-1)
		y1 := (s + a + b) % p
		y2 := (s + 2*a + 4*b) % p
		y3 := (s + 3*a + 9*b) % p
		secret := w18LagrangeAtZero([]int{1, 2, 3}, []int{y1, y2, y3}, p)
		f := map[string]string{}
		w18I(f, "p", p)
		w18I(f, "y1", y1)
		w18I(f, "y2", y2)
		w18I(f, "y3", y3)
		return w18P(o, fmt.Sprintf("Um esquema de compartilhamento 3-de-5 funciona módulo %d. As partes em x=1, x=2 e x=3 são %d, %d e %d. Qual é o segredo?", p, y1, y2, y3), strconv.Itoa(secret), fmt.Sprintf("A interpolação de Lagrange em zero módulo %d dá %d.", p, secret), f)
	}
}

func w18LagrangeAtZero(xs, ys []int, p int) int {
	total := 0
	for i := range xs {
		num, den := 1, 1
		for j := range xs {
			if i == j {
				continue
			}
			num = num * (-xs[j] % p) % p
			den = den * ((xs[i] - xs[j]) % p) % p
		}
		term := ys[i] * num % p * w18ModInverse(((den%p)+p)%p, p) % p
		total = (total + term) % p
	}
	return ((total % p) + p) % p
}

func w18Checksum(o int) generator.Problem {
	digits := make([]int, 12)
	for i := range digits {
		digits[i] = rand.Intn(10)
	}
	ds := make([]string, len(digits))
	for i, d := range digits {
		ds[i] = strconv.Itoa(d)
	}
	f := map[string]string{}
	f["digits"] = strings.Join(ds, "")
	switch o {
	case 1:
		sum := 0
		for i := 0; i < 9; i++ {
			sum += (10 - i) * digits[i]
		}
		check := (11 - sum%11) % 11
		return w18P(o, fmt.Sprintf("Para o prefixo ISBN-10 %s, qual é o dígito verificador? Digite 10 para X.", strings.Join(ds[:9], "")), strconv.Itoa(check), fmt.Sprintf("Pondere os nove dígitos de dez até dois, reduza módulo onze e complete a soma para zero, obtendo %d.", check), f)
	case 2:
		sum := 0
		for i := 0; i < 12; i++ {
			w := 1
			if i%2 == 1 {
				w = 3
			}
			sum += w * digits[i]
		}
		check := (10 - sum%10) % 10
		return w18P(o, fmt.Sprintf("Para o prefixo ISBN-13 %s, qual é o dígito verificador?", strings.Join(ds[:12], "")), strconv.Itoa(check), fmt.Sprintf("Pondere os dígitos alternados por um e três, reduza módulo dez e complete a soma, obtendo %d.", check), f)
	default:
		check := w18LuhnCheck(digits[:9])
		return w18P(o, fmt.Sprintf("Para o prefixo de nove dígitos %s, qual dígito verificador de Luhn completa um número válido?", strings.Join(ds[:9], "")), strconv.Itoa(check), fmt.Sprintf("Dobre cada segundo dígito a partir da direita, subtraia nove quando acima de nove e complete o total módulo dez, obtendo %d.", check), f)
	}
}

func w18LuhnCheck(prefix []int) int {
	full := append(append([]int{}, prefix...), 0)
	sum := 0
	for i, d := range full {
		pos := len(full) - 1 - i
		if pos%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - sum%10) % 10
}

func w18ZeroKnowledge(o int) generator.Problem {
	switch o {
	case 1:
		k := w18N(5, 40)
		ans := 1 << k
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Um protocolo de conhecimento zero extrai seu desafio de k bits com k=%d. Quantos valores de desafio são possíveis?", k), strconv.Itoa(ans), fmt.Sprintf("Há dois elevado a %d desafios, que é %d.", k, ans), f)
	case 2:
		k := w18N(5, 40)
		ans := 1 << k
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("Uma rodada de uma prova de conhecimento zero tem erro de solidez de um sobre dois elevado a k com k=%d. Qual é o denominador desse erro?", k), strconv.Itoa(ans), fmt.Sprintf("O denominador é dois elevado a %d, que é %d.", k, ans), f)
	default:
		t := w18N(10, 40)
		f := map[string]string{}
		w18I(f, "t", t)
		return w18P(o, fmt.Sprintf("Para atingir um erro de solidez abaixo de um sobre dois elevado a t com t=%d, quantas repetições independentes são necessárias?", t), strconv.Itoa(t), fmt.Sprintf("Cada repetição reduz o erro pela metade, então %d repetições dão o limite.", t), f)
	}
}

func w18ECC(o int) generator.Problem {
	small := w18PrimesUpTo(97)
	var curves []int
	for _, q := range small {
		if q >= 17 {
			curves = append(curves, q)
		}
	}
	p := curves[rand.Intn(len(curves))]
	a := w18N(1, p-1)
	b := w18N(1, p-1)
	x := w18N(0, p-1)
	f := map[string]string{}
	w18I(f, "p", p)
	w18I(f, "a", a)
	w18I(f, "b", b)
	w18I(f, "x", x)
	switch o {
	case 1:
		rhs := ((x*x%p)*x + a*x + b) % p
		rhs = ((rhs % p) + p) % p
		return w18P(o, fmt.Sprintf("Uma curva elíptica módulo %d tem equação y ao quadrado igual a x ao cubo mais %d x mais %d. Qual é o lado direito em x=%d?", p, a, b, x), strconv.Itoa(rhs), fmt.Sprintf("Avalie o cúbico módulo %d, obtendo %d.", p, rhs), f)
	case 2:
		num := (3*x*x + a) % p
		num = ((num % p) + p) % p
		return w18P(o, fmt.Sprintf("Para a curva y ao quadrado igual a x ao cubo mais %d x mais %d módulo %d, qual é o numerador da inclinação 3x ao quadrado mais a em x=%d?", a, b, p, x), strconv.Itoa(num), fmt.Sprintf("Substitua x=%d e reduza módulo %d, obtendo %d.", x, p, num), f)
	default:
		ans := int(math.Floor(2 * math.Sqrt(float64(p))))
		return w18P(o, fmt.Sprintf("O limite de Hasse diz que o número de pontos em uma curva elíptica módulo %d difere de %d em no máximo 2 vezes a raiz quadrada de %d. Qual é o piso dessa semi-largura?", p, p+1, p), strconv.Itoa(ans), fmt.Sprintf("Duas vezes a raiz quadrada de %d é aproximadamente %.2f, cujo piso é %d.", p, 2*math.Sqrt(float64(p)), ans), f)
	}
}

func w18PrimalityCert(o int) generator.Problem {
	primes := w18PrimesUpTo(997)
	p := primes[w18N(25, len(primes)-1)]
	counts := w18FactorCounts(p - 1)
	omega := len(counts)
	Omega := w18Omega(p - 1)
	largest := 0
	for q := range counts {
		if q > largest {
			largest = q
		}
	}
	f := map[string]string{}
	w18I(f, "p", p)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Um certificado de Pratt para o primo %d fatora p menos um. Quantos fatores primos distintos %d tem?", p, p-1), strconv.Itoa(omega), fmt.Sprintf("Fatorar %d dá %d primos distintos.", p-1, omega), f)
	case 2:
		return w18P(o, fmt.Sprintf("Um certificado de Pratt para o primo %d precisa do maior fator primo de p menos um. Qual é ele para %d?", p, p), strconv.Itoa(largest), fmt.Sprintf("Fatore %d e tome o maior fator primo, que é %d.", p-1, largest), f)
	default:
		return w18P(o, fmt.Sprintf("Contando a multiplicidade, quantos fatores primos %d tem?", p-1), strconv.Itoa(Omega), fmt.Sprintf("Fatore %d com multiplicidade; há %d fatores no total.", p-1, Omega), f)
	}
}

func w18ReedSolomon(o int) generator.Problem {
	fieldPrimes := w18PrimesUpTo(97)
	var candidates []int
	for _, q := range fieldPrimes {
		if q >= 17 {
			candidates = append(candidates, q)
		}
	}
	q := candidates[rand.Intn(len(candidates))]
	n := q - 1
	k := w18N(2, n-2)
	f := map[string]string{}
	w18I(f, "q", q)
	w18I(f, "k", k)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Um código Reed-Solomon sobre o corpo com %d elementos usa cada elemento não nulo do corpo como ponto de avaliação. Qual é o seu comprimento de bloco?", q), strconv.Itoa(n), fmt.Sprintf("O comprimento de bloco é q menos um, que é %d.", n), f)
	case 2:
		return w18P(o, fmt.Sprintf("Um código Reed-Solomon sobre %d elementos tem comprimento de bloco %d e dimensão %d. Quantos símbolos de paridade ele carrega?", q, n, k), strconv.Itoa(n-k), fmt.Sprintf("Subtraia a dimensão do comprimento de bloco: %d.", n-k), f)
	default:
		return w18P(o, fmt.Sprintf("Um código Reed-Solomon tem comprimento de bloco %d e dimensão %d. Quantos erros ele pode corrigir?", n, k), strconv.Itoa((n-k)/2), fmt.Sprintf("Metade da redundância, arredondada para baixo, é %d.", (n-k)/2), f)
	}
}

func w18Factorization(o int) generator.Problem {
	primes := []int{11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97}
	p := primes[rand.Intn(len(primes))]
	q := primes[rand.Intn(len(primes))]
	for q == p {
		q = primes[rand.Intn(len(primes))]
	}
	n := p * q
	a := w18CeilSqrt(n)
	b := w18FloorSqrt(a*a - n)
	small := p
	if q < small {
		small = q
	}
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("A fatoração de Fermat de %d começa com o teto de sua raiz quadrada. Qual é esse teto?", n), strconv.Itoa(a), fmt.Sprintf("A raiz quadrada inteira de %d arredondada para cima é %d.", n, a), f)
	case 2:
		return w18P(o, fmt.Sprintf("Para n=%d, o passo de Fermat escreve n como a ao quadrado menos b ao quadrado. Com a=%d, qual é b?", n, a), strconv.Itoa(b), fmt.Sprintf("Calcule a ao quadrado menos n e tome sua raiz quadrada, obtendo %d.", b), f)
	default:
		return w18P(o, fmt.Sprintf("Qual é o menor fator primo de %d?", n), strconv.Itoa(small), fmt.Sprintf("A fatoração é %d vezes %d, então o menor fator primo é %d.", p, q, small), f)
	}
}

func w18UniversalHashing(o int) generator.Problem {
	large := w18PrimesUpTo(200)
	var primes []int
	for _, q := range large {
		if q >= 100 {
			primes = append(primes, q)
		}
	}
	p := primes[rand.Intn(len(primes))]
	m := w18N(7, 40)
	a := w18N(1, p-1)
	b := w18N(0, p-1)
	x := w18N(0, p-1)
	h := ((a*x + b) % p) % m
	f := map[string]string{}
	w18I(f, "p", p)
	w18I(f, "m", m)
	w18I(f, "a", a)
	w18I(f, "b", b)
	w18I(f, "x", x)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Uma família de hash universal usa h(x) = ((%d x + %d) mod %d) mod %d. Qual é h(%d)?", a, b, p, m, x), strconv.Itoa(h), fmt.Sprintf("Reduza %d x mais %d módulo %d, depois reduza o resultado módulo %d, obtendo %d.", a, b, p, m, h), f)
	case 2:
		ans := p * (p - 1)
		return w18P(o, fmt.Sprintf("A família h(x) = ((a x + b) mod p) mod m usa um primo p=%d, um a não nulo e qualquer b. Quantas funções há na família?", p), strconv.Itoa(ans), fmt.Sprintf("Há p menos um escolhas para a e p escolhas para b, dando %d.", ans), f)
	default:
		return w18P(o, fmt.Sprintf("Em uma família universal com tamanho de tabela m=%d, qual é o limite superior da probabilidade de colisão de duas chaves distintas, escrito com denominador m?", m), strconv.Itoa(m), fmt.Sprintf("O limite é um sobre m, então o denominador é %d.", m), f)
	}
}

// ---------------------------------------------------------------------------
// Diophantine equations
// ---------------------------------------------------------------------------

func w18ThreeSquares(o int) generator.Problem {
	n := w18N(10, 200)
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Quanto é %d módulo oito?", n), strconv.Itoa(n%8), fmt.Sprintf("Divida %d por oito; o resto é %d.", n, n%8), f)
	case 2:
		m := n
		for m%4 == 0 {
			m /= 4
		}
		ans := 1
		if m%8 == 7 {
			ans = 0
		}
		return w18P(o, fmt.Sprintf("O teorema de Legendre diz que %d é uma soma de três quadrados a menos que sua parte ímpar seja sete módulo oito. Ele é representável? Responda 1 para sim e 0 para não.", n), strconv.Itoa(ans), fmt.Sprintf("Divida as potências de quatro, restando %d, cujo resíduo módulo oito é %d.", m, m%8), f)
	default:
		m := n
		for m%4 == 0 {
			m /= 4
		}
		return w18P(o, fmt.Sprintf("Depois de remover todos os fatores de quatro de %d, qual é o resíduo restante módulo oito?", n), strconv.Itoa(m%8), fmt.Sprintf("A parte ímpar é %d, e seu resíduo módulo oito é %d.", m, m%8), f)
	}
}

func w18Waring(o int) generator.Problem {
	k := w18N(2, 20)
	g := w18IPow(2, k) + w18IPow(3, k)/w18IPow(2, k) - 2
	f := map[string]string{}
	w18I(f, "k", k)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("A função de Waring g(k) é dois elevado a k mais o piso de três meios elevado a k menos dois. Quanto é g(%d)?", k), strconv.Itoa(g), fmt.Sprintf("Calcule dois elevado a %d mais o piso de três meios elevado a %d menos dois, obtendo %d.", k, k, g), f)
	case 2:
		ans := w18IPow(2, k)
		return w18P(o, fmt.Sprintf("Na fórmula para g(%d), quanto é dois elevado a k?", k), strconv.Itoa(ans), fmt.Sprintf("Dois elevado a %d é %d.", k, ans), f)
	default:
		ans := w18IPow(3, k) / w18IPow(2, k)
		return w18P(o, fmt.Sprintf("Na fórmula para g(%d), quanto é o piso de três meios elevado a k?", k), strconv.Itoa(ans), fmt.Sprintf("Três elevado a %d dividido por dois elevado a %d, arredondado para baixo, é %d.", k, k, ans), f)
	}
}

func w18Markov(o int) generator.Problem {
	triples := [][3]int{{1, 1, 1}, {1, 1, 2}, {1, 2, 5}, {1, 5, 13}, {2, 5, 29}, {1, 13, 34}, {1, 34, 89}, {5, 13, 194}, {2, 29, 169}, {5, 29, 433},
		{1, 89, 233}, {2, 169, 985}, {5, 433, 6466}, {13, 34, 1325}, {13, 194, 7561}, {1, 233, 610}}
	t := triples[rand.Intn(len(triples))]
	x, y, z := t[0], t[1], t[2]
	f := map[string]string{}
	w18I(f, "x", x)
	w18I(f, "y", y)
	w18I(f, "z", z)
	switch o {
	case 1:
		ans := x*x + y*y + z*z
		return w18P(o, fmt.Sprintf("Verifique o terno de Markov (%d, %d, %d): qual é a soma dos três quadrados?", x, y, z), strconv.Itoa(ans), fmt.Sprintf("Eleve cada entrada ao quadrado e some, obtendo %d.", ans), f)
	case 2:
		ans := 3 * x * y
		return w18P(o, fmt.Sprintf("Para o terno de Markov (%d, %d, %d), quanto é três vezes o produto das duas primeiras entradas, a quantidade que a terceira entrada deve dividir?", x, y, z), strconv.Itoa(ans), fmt.Sprintf("Três vezes %d vezes %d é %d.", x, y, ans), f)
	default:
		ans := 3*x*y - z
		return w18P(o, fmt.Sprintf("Partindo do terno de Markov (%d, %d, %d), o salto de Vieta fixa as duas primeiras entradas e substitui a terceira pela outra raiz. Qual é essa nova entrada?", x, y, z), strconv.Itoa(ans), fmt.Sprintf("As duas raízes somam 3xy = %d, então a outra raiz é %d.", 3*x*y, ans), f)
	}
}

func w18Mordell(o int) generator.Problem {
	k := w18N(1, 20)
	x := w18N(0, 30)
	f := map[string]string{}
	w18I(f, "k", k)
	w18I(f, "x", x)
	switch o {
	case 1:
		ans := x*x*x + k
		return w18P(o, fmt.Sprintf("Para a equação de Mordell y ao quadrado igual a x ao cubo mais %d, qual é o lado direito em x=%d?", k, x), strconv.Itoa(ans), fmt.Sprintf("%d ao cubo mais %d é %d.", x, k, ans), f)
	case 2:
		ans := 432 * k * k
		return w18P(o, fmt.Sprintf("O discriminante da curva elíptica y ao quadrado igual a x ao cubo mais %d tem valor absoluto 432 k ao quadrado. Quanto é?", k), strconv.Itoa(ans), fmt.Sprintf("Multiplique 432 por %d ao quadrado, obtendo %d.", k, ans), f)
	default:
		count := 0
		for xx := 0; xx <= 10; xx++ {
			v := xx*xx*xx + k
			r := w18FloorSqrt(v)
			if r*r == v {
				count++
			}
		}
		return w18P(o, fmt.Sprintf("Para k=%d e x de zero a dez, quantos valores de x fazem x ao cubo mais k ser um quadrado perfeito?", k), strconv.Itoa(count), fmt.Sprintf("Testando os onze valores e verificando cada quadrado, obtêm-se %d soluções.", count), f)
	}
}

func w18Catalan(o int) generator.Problem {
	a := w18N(2, 6)
	b := w18N(2, 5)
	f := map[string]string{}
	w18I(f, "a", a)
	w18I(f, "b", b)
	switch o {
	case 1:
		ans := w18IPow(a, 2)
		return w18P(o, fmt.Sprintf("Para a expressão do tipo Catalan a ao quadrado menos b ao cubo com a=%d e b=%d, quanto é a ao quadrado?", a, b), strconv.Itoa(ans), fmt.Sprintf("%d ao quadrado é %d.", a, ans), f)
	case 2:
		ans := w18IPow(b, 3)
		return w18P(o, fmt.Sprintf("Para a=%d e b=%d, quanto é b ao cubo?", a, b), strconv.Itoa(ans), fmt.Sprintf("%d ao cubo é %d.", b, ans), f)
	default:
		ans := w18IPow(a, 2) - w18IPow(b, 3)
		return w18P(o, fmt.Sprintf("Para a=%d e b=%d, quanto é a ao quadrado menos b ao cubo, a quantidade que a conjectura de Catalan controla?", a, b), strconv.Itoa(ans), fmt.Sprintf("%d menos %d é %d.", w18IPow(a, 2), w18IPow(b, 3), ans), f)
	}
}

func w18ABC(o int) generator.Problem {
	triples := [][3]int{{1, 8, 9}, {1, 15, 16}, {2, 25, 27}, {3, 125, 128}, {1, 48, 49}, {5, 27, 32}, {1, 80, 81}, {4, 121, 125}, {7, 9, 16}, {9, 16, 25},
		{1, 3, 4}, {1, 7, 8}, {2, 3, 5}, {1, 24, 25}, {1, 63, 64}, {3, 5, 8}, {8, 9, 17}}
	t := triples[rand.Intn(len(triples))]
	a, b, c := t[0], t[1], t[2]
	counts := map[int]int{}
	for _, v := range []int{a, b, c} {
		for p, e := range w18FactorCounts(v) {
			counts[p] += e
		}
	}
	rad := 1
	for p := range counts {
		rad *= p
	}
	f := map[string]string{}
	w18I(f, "a", a)
	w18I(f, "b", b)
	w18I(f, "c", c)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Para o terno %d mais %d igual a %d, qual é o radical do produto abc?", a, b, c), strconv.Itoa(rad), fmt.Sprintf("Multiplique os primos distintos que dividem %d, %d e %d, obtendo %d.", a, b, c, rad), f)
	case 2:
		ans := len(counts)
		return w18P(o, fmt.Sprintf("Para o terno %d mais %d igual a %d, quantos primos distintos dividem o produto abc?", a, b, c), strconv.Itoa(ans), fmt.Sprintf("Fatorar as três partes juntas dá %d primos distintos.", ans), f)
	default:
		ans := c - rad
		return w18P(o, fmt.Sprintf("Para o terno %d mais %d igual a %d, qual é c menos o radical de abc?", a, b, c), strconv.Itoa(ans), fmt.Sprintf("O radical é %d, então c menos ele é %d.", rad, ans), f)
	}
}

func w18Taxicab(o int) generator.Problem {
	pairs := [][2]int{{1, 12}, {9, 10}, {1, 6}, {2, 17}, {3, 10}, {4, 11},
		{2, 3}, {5, 7}, {8, 9}, {6, 10}, {7, 12}, {4, 13}, {5, 14}, {6, 11},
		{2, 5}, {3, 4}, {7, 8}, {1, 13}, {5, 12}, {9, 11}}
	pr := pairs[rand.Intn(len(pairs))]
	switch o {
	case 1:
		ans := pr[0]*pr[0]*pr[0] + pr[1]*pr[1]*pr[1]
		f := map[string]string{}
		w18I(f, "a", pr[0])
		w18I(f, "b", pr[1])
		return w18P(o, fmt.Sprintf("Quanto é %d ao cubo mais %d ao cubo?", pr[0], pr[1]), strconv.Itoa(ans), fmt.Sprintf("Os dois cubos somam %d.", ans), f)
	case 2:
		ans := pr[1]*pr[1]*pr[1] - pr[0]*pr[0]*pr[0]
		f := map[string]string{}
		w18I(f, "a", pr[0])
		w18I(f, "b", pr[1])
		return w18P(o, fmt.Sprintf("Na representação %d ao cubo mais %d ao cubo, qual é a diferença entre o cubo maior e o menor?", pr[0], pr[1]), strconv.Itoa(ans), fmt.Sprintf("O cubo de %d menos o cubo de %d é %d.", pr[1], pr[0], ans), f)
	default:
		ans := pr[1] - pr[0] - 1
		f := map[string]string{}
		w18I(f, "a", pr[0])
		w18I(f, "b", pr[1])
		return w18P(o, fmt.Sprintf("Quantos cubos perfeitos estão estritamente entre %d ao cubo e %d ao cubo?", pr[0], pr[1]), strconv.Itoa(ans), fmt.Sprintf("Os cubos são os dos inteiros de %d a %d exclusive, o que dá %d valores.", pr[0]+1, pr[1], ans), f)
	}
}

func w18Frobenius(o int) generator.Problem {
	a := w18N(2, 15)
	b := w18N(2, 15)
	for w18GCD(a, b) != 1 || a == b {
		b = w18N(2, 15)
	}
	f := map[string]string{}
	w18I(f, "a", a)
	w18I(f, "b", b)
	switch o {
	case 1:
		ans := a*b - a - b
		return w18P(o, fmt.Sprintf("Com valores de moedas coprimos %d e %d, qual é a maior quantia que não pode ser formada?", a, b), strconv.Itoa(ans), fmt.Sprintf("O número de Frobenius é ab menos a menos b, que é %d.", ans), f)
	case 2:
		ans := (a - 1) * (b - 1) / 2
		return w18P(o, fmt.Sprintf("Com valores de moedas coprimos %d e %d, quantas quantias positivas não podem ser formadas?", a, b), strconv.Itoa(ans), fmt.Sprintf("A contagem de lacunas é (a-1)(b-1)/2, que é %d.", ans), f)
	default:
		ans := a*b - a - b + 1
		return w18P(o, fmt.Sprintf("Com valores de moedas coprimos %d e %d, qual é a menor quantia acima da maior lacuna que pode ser formada?", a, b), strconv.Itoa(ans), fmt.Sprintf("O condutor é um a mais que o número de Frobenius, dando %d.", ans), f)
	}
}

func w18FermatLast(o int) generator.Problem {
	switch o {
	case 1:
		n := w18N(2, 30)
		ans := 0
		if n == 2 {
			ans = 1
		}
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("x elevado a %d mais y elevado a %d igual a z elevado a %d tem solução em inteiros positivos para o expoente %d? Responda 1 para sim e 0 para não.", n, n, n, n), strconv.Itoa(ans), fmt.Sprintf("Apenas o expoente dois tem soluções, então a resposta é %d.", ans), f)
	case 2:
		n := w18N(3, 40)
		ans := n - 2
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("O último teorema de Fermat exclui todos os expoentes de três a %d. Quantos expoentes isso elimina?", n), strconv.Itoa(ans), fmt.Sprintf("Os expoentes de três a %d são %d.", n, ans), f)
	default:
		z := w18N(10, 40)
		count := 0
		for x := 1; x <= z; x++ {
			for y := x + 1; y <= z; y++ {
				for zz := y + 1; zz <= z; zz++ {
					if x*x+y*y == zz*zz {
						count++
					}
				}
			}
		}
		f := map[string]string{}
		w18I(f, "z", z)
		return w18P(o, fmt.Sprintf("Quantos ternos pitagóricos com 1 <= x < y < z e z no máximo %d existem?", z), strconv.Itoa(count), fmt.Sprintf("Enumerar os ternos até a hipotenusa %d dá %d.", z, count), f)
	}
}

func w18FourCubes(o int) generator.Problem {
	switch o {
	case 1:
		n := w18N(1, 100)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Um cubo é congruente a zero, um ou menos um módulo nove. Qual é %d módulo nove?", n), strconv.Itoa(n%9), fmt.Sprintf("O resto de %d módulo nove é %d.", n, n%9), f)
	case 2:
		n := w18N(1, 100)
		ans := 0
		if n%9 == 4 || n%9 == 5 {
			ans = 1
		}
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("%d é excluído de ser uma soma de quatro cubos pela obstrução módulo nove? Responda 1 para sim e 0 para não.", n), strconv.Itoa(ans), fmt.Sprintf("O resíduo módulo nove é %d, e apenas quatro e cinco são excluídos.", n%9), f)
	default:
		x := w18N(-3, 3)
		y := w18N(-3, 3)
		z := w18N(-3, 3)
		w := w18N(-3, 3)
		ans := x*x*x + y*y*y + z*z*z + w*w*w
		f := map[string]string{}
		w18I(f, "x", x)
		w18I(f, "y", y)
		w18I(f, "z", z)
		w18I(f, "w", w)
		return w18P(o, fmt.Sprintf("Quanto é %d ao cubo mais %d ao cubo mais %d ao cubo mais %d ao cubo?", x, y, z, w), strconv.Itoa(ans), fmt.Sprintf("Os quatro cubos com sinal somam %d.", ans), f)
	}
}
