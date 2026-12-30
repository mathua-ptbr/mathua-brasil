package numtheory

// The 2026-10-18 number-theory batch: ten concepts that take the domain from
// 32 to the target of 42.
//
// The domain already covers divisibility, gcd, congruences, Fermat, Euler phi,
// Wilson, Legendre, quadratic reciprocity, orders, primitive roots, Mobius, the
// prime number theorem, zeta, Chebyshev, elliptic curves, continued fractions,
// class numbers and RSA. Several obvious additions were already taught and were
// not repeated: modular inverses in the Bezout lesson, Euler's criterion in the
// Legendre lesson, perfect numbers and Mersenne primes in the divisor-sum
// lesson, twin primes and Brun's sieve in the sieve lesson, and Gaussian
// integers in the class-number lesson.
//
// The batch fills real gaps instead: the Jacobi symbol, discrete logarithms,
// square roots modulo a prime, sums of two squares, Pell's equation, Pisano
// periods, the Carmichael function, the Miller-Rabin test, prime gaps and
// Bertrand's postulate.
//
// Eight concepts are numeric and two are multiple choice. Every numeric
// generator publishes the facts its answer follows from, so the tests recompute
// the answer from those facts. The wiring is scoped: only the new concepts plus
// the course's advertised RSA and Diophantine topics are targeted, so the
// introductory course does not become a catalogue of zeta functions, elliptic
// curves and class numbers.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func computeJacobi(a, n int) int {
	if n <= 0 || n%2 == 0 {
		return 0
	}
	a %= n
	if a < 0 {
		a += n
	}
	result := 1
	for a != 0 {
		for a%2 == 0 {
			a /= 2
			if n%8 == 3 || n%8 == 5 {
				result = -result
			}
		}
		a, n = n, a
		if a%4 == 3 && n%4 == 3 {
			result = -result
		}
		a %= n
	}
	if n == 1 {
		return result
	}
	return 0
}

func computeGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func computeLCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return (a / computeGCD(a, b)) * b
}

func computeCarmichael(n int) int {
	if n <= 1 {
		return 1
	}
	result := 1
	m := n
	for p := 2; p*p <= m; p++ {
		if m%p != 0 {
			continue
		}
		e := 0
		pe := 1
		for m%p == 0 {
			m /= p
			e++
			pe *= p
		}
		var part int
		if p == 2 && e >= 3 {
			part = 1 << (e - 2)
		} else {
			part = (pe / p) * (p - 1)
		}
		result = computeLCM(result, part)
	}
	if m > 1 {
		result = computeLCM(result, m-1)
	}
	return result
}

func isPrime(n int) bool {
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

func computeNextPrime(n int) int {
	for c := n + 1; ; c++ {
		if isPrime(c) {
			return c
		}
	}
}

func powMod(base, exp, mod int) int {
	res := 1
	base %= mod
	if base < 0 {
		base += mod
	}
	for exp > 0 {
		if exp&1 == 1 {
			res = (res * base) % mod
		}
		base = (base * base) % mod
		exp >>= 1
	}
	return res
}

func findPrimitiveRoot(p int) int {
	if p == 2 {
		return 1
	}
	phi := p - 1
	n := phi
	var factors []int
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			factors = append(factors, d)
			for n%d == 0 {
				n /= d
			}
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	for g := 2; g < p; g++ {
		ok := true
		for _, q := range factors {
			if powMod(g, phi/q, p) == 1 {
				ok = false
				break
			}
		}
		if ok {
			return g
		}
	}
	return 2
}

func computePisano(n int) int {
	if n <= 1 {
		return 1
	}
	a, b := 0, 1
	period := 0
	for {
		a, b = b, (a+b)%n
		period++
		if a == 0 && b == 1 {
			return period
		}
	}
}

func registerBatch(reg *generator.Registry) {
	reg.Register("nt.adv.jacobi", &jacobiGen{})
	reg.Register("nt.adv.discrete_log", &discreteLogGen{})
	reg.Register("nt.adv.modular_sqrt", &modularSqrtGen{})
	reg.Register("nt.adv.two_squares", &twoSquaresGen{})
	reg.Register("nt.adv.pell", &pellGen{})
	reg.Register("nt.adv.pisano", &pisanoGen{})
	reg.Register("nt.adv.carmichael_function", &carmichaelFunctionGen{})
	reg.Register("nt.adv.miller_rabin", &millerRabinGen{})
	reg.Register("nt.adv.prime_gap", &primeGapGen{})
	reg.Register("nt.adv.bertrand", &bertrandGen{})
}

// ---------------------------------------------------------------------------
// 1. The Jacobi symbol (numeric)
// ---------------------------------------------------------------------------

type jacobiGen struct{}

func (g *jacobiGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	minN := mathutil.ScaleInt(ctx.Difficulty, 9, 35)
	maxN := mathutil.ScaleInt(ctx.Difficulty, 25, 105)
	if maxN <= minN {
		maxN = minN + 6
	}
	k := rand.Intn((maxN-minN)/2 + 1)
	n := minN + 2*k
	if n%2 == 0 {
		n++
	}

	var a int
	for attempts := 0; attempts < 100; attempts++ {
		a = rand.Intn(2*n) - n
		if a != 0 && computeGCD(mathutil.Abs(a), n) == 1 {
			break
		}
	}
	if a == 0 || computeGCD(mathutil.Abs(a), n) != 1 {
		a = 2
		if computeGCD(a, n) != 1 {
			a = -1
		}
	}

	ans := computeJacobi(a, n)
	ansStr := strconv.Itoa(ans)
	question := fmt.Sprintf("Calcule o símbolo de Jacobi (a/n) para a = %d e n = %d. (digite 1 ou -1)", a, n)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O símbolo de Jacobi (a/n) estende o símbolo de Legendre multiplicativamente pelos fatores primos do módulo ímpar n.\nSubobjetivo 2: Substituir os parâmetros. Substitua a = %d e n = %d nas identidades de reciprocidade quadrática e de redução.\nSubobjetivo 3: Avaliar e simplificar. A redução sucessiva resulta em (a/n) = %s.", a, n, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "n": strconv.Itoa(n), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 2. Discrete logarithms (numeric)
// ---------------------------------------------------------------------------

type discreteLogGen struct{}

var dlPrimesLow = []int{7, 11, 13, 17, 19, 23}
var dlPrimesMid = []int{29, 31, 37, 41}
var dlPrimesHigh = []int{43, 47, 53, 59}

func (g *discreteLogGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var primePool []int
	switch tier {
	case 0:
		primePool = dlPrimesLow
	case 1:
		primePool = dlPrimesMid
	default:
		primePool = dlPrimesHigh
	}
	p := primePool[rand.Intn(len(primePool))]

	baseRoot := findPrimitiveRoot(p)
	var roots []int
	for k := 1; k < p-1; k++ {
		if computeGCD(k, p-1) == 1 {
			roots = append(roots, powMod(baseRoot, k, p))
		}
	}
	if len(roots) == 0 {
		roots = []int{baseRoot}
	}
	gElem := roots[rand.Intn(len(roots))]

	x := 1 + rand.Intn(p-1)
	h := powMod(gElem, x, p)

	ansStr := strconv.Itoa(x)
	question := fmt.Sprintf("Módulo %d, o elemento %d é uma raiz primitiva. Encontre x com %d^x = %d (mod %d), onde 1 <= x <= %d. (digite um número)", p, gElem, gElem, h, p, p-1)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O logaritmo discreto x satisfaz g^x = h (mod p) para a raiz primitiva g módulo o primo p.\nSubobjetivo 2: Substituir os parâmetros. Defina a base geradora %d, o valor alvo %d e o módulo primo %d.\nSubobjetivo 3: Avaliar e simplificar. A exponenciação modular sucessiva dá %d^%d = %d (mod %d), logo x = %s.", gElem, h, p, gElem, x, h, p, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts: map[string]string{
			"p": strconv.Itoa(p), "g": strconv.Itoa(gElem), "h": strconv.Itoa(h), "answer": ansStr,
		},
	}
}

// ---------------------------------------------------------------------------
// 3. Square roots modulo a prime (numeric)
// ---------------------------------------------------------------------------

type modularSqrtGen struct{}

var modSqrtPrimesLow = []int{7, 11, 13, 17, 19}
var modSqrtPrimesMid = []int{23, 29, 31, 37, 41}
var modSqrtPrimesHigh = []int{43, 47, 53, 59, 61, 67, 71}

func (g *modularSqrtGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var primePool []int
	switch tier {
	case 0:
		primePool = modSqrtPrimesLow
	case 1:
		primePool = modSqrtPrimesMid
	default:
		primePool = modSqrtPrimesHigh
	}
	p := primePool[rand.Intn(len(primePool))]

	maxR := (p - 1) / 2
	r := 1 + rand.Intn(maxR)
	a := (r * r) % p

	ansStr := strconv.Itoa(r)
	question := fmt.Sprintf("Resolva x^2 = %d (mod %d) para a menor raiz x em 1..%d. (digite um número)", a, p, p-1)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A congruência quadrática x^2 = a (mod p) tem duas raízes r e p - r em 1..(p-1).\nSubobjetivo 2: Substituir os parâmetros. Substitua o resíduo a = %d e o módulo primo p = %d.\nSubobjetivo 3: Avaliar e simplificar. As raízes quadradas são %d e %d, com menor raiz x = %s.", a, p, r, p-r, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "p": strconv.Itoa(p), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 4. Sums of two squares (numeric)
// ---------------------------------------------------------------------------

type twoSquaresGen struct{}

func (g *twoSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	minN := mathutil.ScaleInt(ctx.Difficulty, 3, 25)
	maxN := mathutil.ScaleInt(ctx.Difficulty, 15, 80)
	if maxN <= minN {
		maxN = minN + 10
	}
	n := minN + rand.Intn(maxN-minN+1)

	count := 0
	for x := -n; x <= n; x++ {
		if x*x > n {
			continue
		}
		for y := -n; y <= n; y++ {
			if x*x+y*y == n {
				count++
			}
		}
	}

	ansStr := strconv.Itoa(count)
	question := fmt.Sprintf("Quantos pares de inteiros (x, y), contando sinais e ordem, satisfazem x^2 + y^2 = %d? (digite um número)", n)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Pelo teorema dos dois quadrados de Jacobi, r_2(n) = 4(d_1(n) - d_3(n)) conta pares ordenados com sinal (x, y) tais que x^2 + y^2 = n.\nSubobjetivo 2: Substituir os parâmetros. Substitua n = %d e teste os pontos de coordenadas inteiras da rede.\nSubobjetivo 3: Avaliar e simplificar. A enumeração dos pares com sinal válidos resulta em %s soluções.", n, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"n": strconv.Itoa(n), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 5. Pell's equation (numeric)
// ---------------------------------------------------------------------------

type pellGen struct{}

type pellCase struct {
	d int
	x int
	y int
}

var pellCasesLow = []pellCase{
	{d: 2, x: 3, y: 2},
	{d: 3, x: 2, y: 1},
	{d: 5, x: 9, y: 4},
	{d: 6, x: 5, y: 2},
	{d: 7, x: 8, y: 3},
	{d: 8, x: 3, y: 1},
	{d: 11, x: 10, y: 3},
	{d: 12, x: 7, y: 2},
	{d: 15, x: 4, y: 1},
	{d: 20, x: 9, y: 2},
	{d: 24, x: 5, y: 1},
	{d: 35, x: 6, y: 1},
	{d: 48, x: 7, y: 1},
}

var pellCasesMid = []pellCase{
	{d: 10, x: 19, y: 6},
	{d: 14, x: 15, y: 4},
	{d: 17, x: 33, y: 8},
	{d: 18, x: 17, y: 4},
	{d: 21, x: 55, y: 12},
	{d: 23, x: 24, y: 5},
	{d: 26, x: 51, y: 10},
	{d: 27, x: 26, y: 5},
	{d: 30, x: 11, y: 2},
	{d: 32, x: 17, y: 3},
	{d: 33, x: 23, y: 4},
	{d: 34, x: 35, y: 6},
	{d: 37, x: 73, y: 12},
	{d: 38, x: 37, y: 6},
	{d: 39, x: 25, y: 4},
	{d: 40, x: 19, y: 3},
	{d: 42, x: 13, y: 2},
	{d: 50, x: 99, y: 14},
	{d: 56, x: 15, y: 2},
	{d: 63, x: 8, y: 1},
}

var pellCasesHigh = []pellCase{
	{d: 13, x: 649, y: 180},
	{d: 19, x: 170, y: 39},
	{d: 22, x: 197, y: 42},
	{d: 28, x: 127, y: 24},
	{d: 31, x: 1520, y: 273},
	{d: 41, x: 2049, y: 320},
	{d: 43, x: 3482, y: 531},
	{d: 44, x: 199, y: 30},
	{d: 45, x: 161, y: 24},
	{d: 51, x: 50, y: 7},
	{d: 52, x: 649, y: 90},
	{d: 54, x: 485, y: 66},
	{d: 55, x: 89, y: 12},
	{d: 57, x: 151, y: 20},
	{d: 60, x: 31, y: 4},
	{d: 62, x: 63, y: 8},
	{d: 65, x: 129, y: 16},
	{d: 66, x: 65, y: 8},
	{d: 68, x: 33, y: 4},
	{d: 69, x: 7775, y: 936},
	{d: 70, x: 251, y: 30},
}

func (g *pellGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var pool []pellCase
	switch tier {
	case 0:
		pool = pellCasesLow
	case 1:
		pool = pellCasesMid
	default:
		pool = pellCasesHigh
	}
	c := pool[rand.Intn(len(pool))]

	ansStr := strconv.Itoa(c.x)
	question := fmt.Sprintf("Encontre o menor inteiro positivo x para o qual a equação de Pell x^2 - %d*y^2 = 1 tem uma solução inteira positiva y. (digite um número)", c.d)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A equação de Pell x^2 - d*y^2 = 1 tem solução fundamental (x_1, y_1) obtida a partir dos convergentes da fração continuada de sqrt(d).\nSubobjetivo 2: Substituir os parâmetros. Substitua d = %d para avaliar x^2 - %d*y^2 = 1.\nSubobjetivo 3: Avaliar e simplificar. A solução inteira positiva mínima é x = %s (com y = %d).", c.d, c.d, ansStr, c.y)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"d": strconv.Itoa(c.d), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 6. Pisano periods (numeric)
// ---------------------------------------------------------------------------

type pisanoGen struct{}

func (g *pisanoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	minN := mathutil.ScaleInt(ctx.Difficulty, 2, 7)
	maxN := mathutil.ScaleInt(ctx.Difficulty, 6, 20)
	if maxN <= minN {
		maxN = minN + 2
	}
	n := minN + rand.Intn(maxN-minN+1)

	period := computePisano(n)
	ansStr := strconv.Itoa(period)

	question := fmt.Sprintf("A sequência de Fibonacci começa com F0 = 0, F1 = 1 e satisfaz F(n) = F(n-1) + F(n-2). Qual é o seu período de Pisano módulo %d, o menor k > 0 com F(k) = 0 e F(k+1) = 1 mod %d? (digite um número)", n, n)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O período de Pisano pi(n) é o comprimento do ciclo de repetição dos números de Fibonacci módulo n.\nSubobjetivo 2: Substituir os parâmetros. Itere pares consecutivos de Fibonacci módulo %d começando de (0, 1).\nSubobjetivo 3: Avaliar e simplificar. O par inicial (0, 1) se repete pela primeira vez após %s passos, dando pi(%d) = %s.", n, ansStr, n, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"n": strconv.Itoa(n), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 7. The Carmichael function (numeric)
// ---------------------------------------------------------------------------

type carmichaelFunctionGen struct{}

func (g *carmichaelFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	minN := mathutil.ScaleInt(ctx.Difficulty, 8, 35)
	maxN := mathutil.ScaleInt(ctx.Difficulty, 30, 150)
	if maxN <= minN {
		maxN = minN + 5
	}
	n := minN + rand.Intn(maxN-minN+1)

	ans := computeCarmichael(n)
	ansStr := strconv.Itoa(ans)

	question := fmt.Sprintf("Qual é a função de Carmichael lambda(%d), o expoente do grupo multiplicativo módulo %d? (digite um número)", n, n)
	explanation := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A função de Carmichael lambda(n) é o mmc das componentes de potências de primos lambda(p^k), onde lambda(2^k) = 2^(k-2) para k >= 3 e lambda(p^k) = phi(p^k) para primos ímpares.\nSubobjetivo 2: Substituir os parâmetros. Fatore n = %d em potências de primos e calcule o expoente de cada componente.\nSubobjetivo 3: Avaliar e simplificar. Tomando o mínimo múltiplo comum de todas as componentes obtém-se lambda(%d) = %s.", n, n, ansStr)

	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"n": strconv.Itoa(n), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 8. The Miller-Rabin test
// ---------------------------------------------------------------------------

type millerRabinGen struct{}

func (g *millerRabinGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return millerRabinProblem()
}

// ---------------------------------------------------------------------------
// 9. Prime gaps and the next prime (numeric)
// ---------------------------------------------------------------------------

type primeGapGen struct{}

var smallPrimes = []int{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47,
	53, 59, 61, 67, 71, 73, 79, 83, 89, 97, 101, 103, 107, 109,
	113, 127, 131, 137, 139, 149, 151, 157, 163, 167, 173, 179,
	181, 191, 193, 197, 199, 211, 223, 227, 229, 233, 239, 241,
}

func (g *primeGapGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	kind := "gap"
	if rand.Intn(2) == 1 {
		kind = "next"
	}

	var pVal int
	var ans int
	var question string
	var explanation string

	if kind == "gap" {
		var primePool []int
		switch tier {
		case 0:
			primePool = smallPrimes[:15]
		case 1:
			primePool = smallPrimes[15:35]
		default:
			primePool = smallPrimes[25:]
		}
		pVal = primePool[rand.Intn(len(primePool))]
		next := computeNextPrime(pVal)
		ans = next - pVal
		ansStr := strconv.Itoa(ans)

		question = fmt.Sprintf("Qual é a lacuna entre %d e o próximo primo maior? (digite um número)", pVal)
		explanation = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Uma lacuna entre primos g = p_{n+1} - p_n mede a diferença entre primos consecutivos.\nSubobjetivo 2: Substituir os parâmetros. Identifique o primo imediatamente seguinte a %d.\nSubobjetivo 3: Avaliar e simplificar. O próximo primo após %d é %d, dando lacuna %d - %d = %s.", pVal, pVal, next, next, pVal, ansStr)
	} else {
		minVal := mathutil.ScaleInt(ctx.Difficulty, 10, 80)
		maxVal := mathutil.ScaleInt(ctx.Difficulty, 50, 250)
		if maxVal <= minVal {
			maxVal = minVal + 10
		}
		pVal = minVal + rand.Intn(maxVal-minVal+1)
		next := computeNextPrime(pVal)
		ans = next
		ansStr := strconv.Itoa(ans)

		question = fmt.Sprintf("Qual é o menor primo maior que %d? (digite um número)", pVal)
		explanation = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Encontre o menor inteiro p > n que não tem divisores positivos além de 1 e ele mesmo.\nSubobjetivo 2: Substituir os parâmetros. Teste inteiros sequenciais estritamente maiores que %d quanto à primalidade.\nSubobjetivo 3: Avaliar e simplificar. O primeiro primo encontrado acima de %d é %s.", pVal, pVal, ansStr)
	}

	ansStr := strconv.Itoa(ans)
	return generator.Problem{
		Question:    question,
		Answer:      ansStr,
		Explanation: explanation,
		Facts:       map[string]string{"kind": kind, "p": strconv.Itoa(pVal), "answer": ansStr},
	}
}

// ---------------------------------------------------------------------------
// 10. Bertrand's postulate
// ---------------------------------------------------------------------------

type bertrandGen struct{}

func (g *bertrandGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return bertrandProblem()
}
