package numtheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ntBridgeGen serves the number theory concepts added by the 2026 content
// expansion. Each concept has three knowledge points and every point draws its
// own parameters, so the stem changes with the ordinal and with the seed.
type ntBridgeGen struct{ kind string }

func (g *ntBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "fta":
		return ftaProblem(o)
	case "arithmetic_functions":
		return arithmeticFunctionsProblem(o)
	case "gaussian_integers":
		return gaussianIntegersProblem(o)
	case "four_squares":
		return fourSquaresProblem(o)
	case "hensel":
		return henselProblem(o)
	case "farey":
		return fareyProblem(o)
	case "key_exchange":
		return keyExchangeProblem(o)
	case "quadratic_forms":
		return quadraticFormsProblem(o)
	case "valuation":
		return valuationProblem(o)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func ntBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func ntBridgeModPow(base, exp, mod int) int {
	if mod == 1 {
		return 0
	}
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

func ntBridgeGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func ntBridgePhi(n int) int {
	count := 0
	for k := 1; k <= n; k++ {
		if ntBridgeGCD(k, n) == 1 {
			count++
		}
	}
	return count
}

func ntBridgePrimeFactors(n int) []int {
	var factors []int
	for d := 2; d*d <= n; d++ {
		for n%d == 0 {
			factors = append(factors, d)
			n /= d
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	return factors
}

func ntBridgeOmega(n int) int { return len(ntBridgePrimeFactors(n)) }

func ntBridgeDistinct(n int) int {
	count := 0
	last := 0
	for _, p := range ntBridgePrimeFactors(n) {
		if p != last {
			count++
			last = p
		}
	}
	return count
}

func ntBridgeSigma(n int) int {
	sum := 0
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			sum += d
		}
	}
	return sum
}

func ntBridgeSigma2(n int) int {
	sum := 0
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			sum += d * d
		}
	}
	return sum
}

func ntBridgeTau(n int) int {
	count := 0
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			count++
		}
	}
	return count
}

func ntBridgeMinSquares(n int) int {
	limit := 1
	for (limit+1)*(limit+1) <= n {
		limit++
	}
	for a := 0; a <= limit; a++ {
		if a*a == n {
			return 1
		}
	}
	for a := 0; a <= limit; a++ {
		for b := 0; b <= limit; b++ {
			if a*a+b*b == n {
				return 2
			}
		}
	}
	for a := 0; a <= limit; a++ {
		for b := 0; b <= limit; b++ {
			for c := 0; c <= limit; c++ {
				if a*a+b*b+c*c == n {
					return 3
				}
			}
		}
	}
	return 4
}

func ntBridgeR2(n int) int {
	count := 0
	limit := 1
	for limit*limit < n {
		limit++
	}
	for x := -limit; x <= limit; x++ {
		for y := -limit; y <= limit; y++ {
			if x*x+y*y == n {
				count++
			}
		}
	}
	return count
}

func ntBridgeR4(n int) int {
	sum := 0
	for d := 1; d <= n; d++ {
		if n%d == 0 && d%4 != 0 {
			sum += d
		}
	}
	return 8 * sum
}

func ntBridgeInvMod(a, p int) int {
	a %= p
	if a < 0 {
		a += p
	}
	for x := 1; x < p; x++ {
		if a*x%p == 1 {
			return x
		}
	}
	return 1
}

func ntBridgeLegendre(a, p int) int {
	if a%p == 0 {
		return 0
	}
	r := ntBridgeModPow(a%p, (p-1)/2, p)
	if r == 1 {
		return 1
	}
	return -1
}

func ftaProblem(o int) generator.Problem {
	n := 12 + rand.Intn(189)
	switch o {
	case 1:
		k := ntBridgeOmega(n)
		return ntBridgeProblem(o, fmt.Sprintf("Quantos fatores primos %d tem, contados com multiplicidade? (digite um número)", n), strconv.Itoa(k), fmt.Sprintf("%d se fatora como %v, então há %d fatores primos com multiplicidade.", n, ntBridgePrimeFactors(n), k))
	case 2:
		k := ntBridgeDistinct(n)
		return ntBridgeProblem(o, fmt.Sprintf("Quantos fatores primos distintos %d tem? (digite um número)", n), strconv.Itoa(k), fmt.Sprintf("%d tem os fatores primos distintos %v.", n, ntBridgePrimeFactors(n)))
	default:
		f := ntBridgePrimeFactors(n)
		largest := f[len(f)-1]
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o maior fator primo de %d? (digite um número)", n), strconv.Itoa(largest), fmt.Sprintf("%d se fatora como %v, então o maior fator primo é %d.", n, f, largest))
	}
}

func arithmeticFunctionsProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(29)
		v := ntBridgeSigma2(n)
		return ntBridgeProblem(o, fmt.Sprintf("Qual é a soma dos quadrados dos divisores positivos de %d? (digite um número)", n), strconv.Itoa(v), fmt.Sprintf("Os divisores de %d são somados após a quadratura, resultando em %d.", n, v))
	case 2:
		n := 2 + rand.Intn(39)
		v := ntBridgeSigma(n)
		return ntBridgeProblem(o, fmt.Sprintf("A função sigma soma os divisores positivos de um inteiro. Qual é sigma(%d)? (digite um número)", n), strconv.Itoa(v), fmt.Sprintf("Os divisores positivos de %d somam %d, que é a convolução de Dirichlet da identidade com a função constante um.", n, v))
	default:
		primes := []int{2, 3, 5, 7}
		pi := rand.Intn(len(primes))
		qi := rand.Intn(len(primes) - 1)
		if qi >= pi {
			qi++
		}
		p, q := primes[pi], primes[qi]
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(3)
		v := (a + 1) * (b + 1)
		return ntBridgeProblem(o, fmt.Sprintf("Quantos divisores positivos tem %d^%d * %d^%d? (digite um número)", p, a, q, b), strconv.Itoa(v), fmt.Sprintf("Um divisor escolhe um expoente de 0 a %d para %d e de 0 a %d para %d, então há %d escolhas.", a, p, b, q, v))
	}
}

func gaussianIntegersProblem(o int) generator.Problem {
	a := rand.Intn(11) - 5
	b := rand.Intn(11) - 5
	if a == 0 && b == 0 {
		a = 1
	}
	c := rand.Intn(11) - 5
	d := rand.Intn(11) - 5
	switch o {
	case 1:
		v := a*a + b*b
		return ntBridgeProblem(o, fmt.Sprintf("Qual é a norma do inteiro gaussiano %d + %d i? (digite um número)", a, b), strconv.Itoa(v), fmt.Sprintf("A norma é a ao quadrado mais b ao quadrado: %d + %d = %d.", a*a, b*b, v))
	case 2:
		v := a*c - b*d
		return ntBridgeProblem(o, fmt.Sprintf("Qual é a parte real de (%d + %d i)(%d + %d i)? (digite um número)", a, b, c, d), strconv.Itoa(v), fmt.Sprintf("Multiplique: a parte real é a c menos b d, que é %d.", v))
	default:
		v := a*d + b*c
		return ntBridgeProblem(o, fmt.Sprintf("Qual é a parte imaginária de (%d + %d i)(%d + %d i)? (digite um número)", a, b, c, d), strconv.Itoa(v), fmt.Sprintf("Multiplique: a parte imaginária é a d mais b c, que é %d.", v))
	}
}

func fourSquaresProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(100)
		k := ntBridgeMinSquares(n)
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o menor número de quadrados não nulos necessários para escrever %d como soma de quadrados? (digite um número)", n), strconv.Itoa(k), fmt.Sprintf("Pelos critérios dos três quadrados e dos dois quadrados, %d precisa de %d quadrados e não menos.", n, k))
	case 2:
		n := 1 + rand.Intn(50)
		v := ntBridgeR2(n)
		return ntBridgeProblem(o, fmt.Sprintf("Quantos pares ordenados de inteiros (x, y) satisfazem x^2 + y^2 = %d? (digite um número)", n), strconv.Itoa(v), fmt.Sprintf("Contando sinais e ordem, há %d tais pares para %d.", v, n))
	default:
		n := 1 + rand.Intn(15)
		v := ntBridgeR4(n)
		return ntBridgeProblem(o, fmt.Sprintf("Quantas quádruplas ordenadas de inteiros (a, b, c, d) satisfazem a^2 + b^2 + c^2 + d^2 = %d? (digite um número)", n), strconv.Itoa(v), fmt.Sprintf("A contagem de representações como soma de quatro quadrados é oito vezes a soma dos divisores de %d que não são divisíveis por quatro, resultando em %d.", n, v))
	}
}

func henselProblem(o int) generator.Problem {
	primes := []int{3, 5, 7, 11}
	p := primes[rand.Intn(len(primes))]
	r := 1 + rand.Intn(p-1)
	a := r * r % p
	f := r*r - a
	correction := (f / p) * ntBridgeInvMod(2*r, p) % p
	t := (p - correction) % p
	lift := (r + p*t) % (p * p)
	switch o {
	case 1:
		return ntBridgeProblem(o, fmt.Sprintf("A congruência x^2 = %d (mod %d) tem a raiz %d. Use o lema de Hensel para encontrar a raiz módulo %d que se reduz a %d. (digite um número)", a, p, r, p*p, r), strconv.Itoa(lift), fmt.Sprintf("O levantamento é r - (f(r)/p) vezes o inverso de 2r módulo p, o que dá %d módulo %d.", lift, p*p))
	case 2:
		roots := 0
		switch ntBridgeLegendre(a, p) {
		case 0:
			roots = 1
		case 1:
			roots = 2
		default:
			roots = 0
		}
		return ntBridgeProblem(o, fmt.Sprintf("Quantas raízes tem x^2 = %d (mod %d)? (digite um número)", a, p), strconv.Itoa(roots), fmt.Sprintf("O símbolo de Legendre decide a contagem: um resíduo nulo tem uma raiz, um resíduo quadrático tem duas e um não resíduo não tem nenhuma. Aqui a contagem é %d.", roots))
	default:
		return ntBridgeProblem(o, fmt.Sprintf("No levantamento de Hensel da raiz %d de x^2 = %d (mod %d), o levantamento tem a forma %d + %d t. Qual é a correção t módulo %d? (digite um número)", r, a, p, r, p, p), strconv.Itoa(t), fmt.Sprintf("A correção resolve (f(r)/p) + 2r t = 0 módulo p, o que dá t = %d.", t))
	}
}

func fareyProblem(o int) generator.Problem {
	n := 2 + rand.Intn(11)
	switch o {
	case 1:
		length := 1
		for m := 1; m <= n; m++ {
			length += ntBridgePhi(m)
		}
		return ntBridgeProblem(o, fmt.Sprintf("Quantas frações há na sequência de Farey de ordem %d? (digite um número)", n), strconv.Itoa(length), fmt.Sprintf("O comprimento é um mais a soma de phi(m) para m de um a %d, que é %d.", n, length))
	case 2:
		m := 2 + rand.Intn(29)
		v := ntBridgePhi(m)
		return ntBridgeProblem(o, fmt.Sprintf("Quantas frações em termos mínimos com denominador exatamente %d estão entre zero e um? (digite um número)", m), strconv.Itoa(v), fmt.Sprintf("Exatamente phi(%d) = %d numeradores são coprimos com %d.", m, v, m))
	default:
		sum := 0
		for m := 1; m <= n; m++ {
			sum += ntBridgePhi(m)
		}
		return ntBridgeProblem(o, fmt.Sprintf("Qual é a soma de phi(m) para m de 1 a %d? (digite um número)", n), strconv.Itoa(sum), fmt.Sprintf("Somando as funções totientes de um a %d obtém-se %d, um a menos que o comprimento de Farey.", n, sum))
	}
}

func keyExchangeProblem(o int) generator.Problem {
	primes := []int{17, 19, 23, 29, 31, 37}
	p := primes[rand.Intn(len(primes))]
	gens := []int{2, 3, 5, 7}
	g := gens[rand.Intn(len(gens))]
	a := 2 + rand.Intn(p-3)
	b := 2 + rand.Intn(p-3)
	c := 2 + rand.Intn(p-3)
	switch o {
	case 1:
		v := ntBridgeModPow(g, a*b, p)
		return ntBridgeProblem(o, fmt.Sprintf("Diffie-Hellman usa o primo %d e o gerador %d. Alice tem expoente privado %d e Bob tem expoente privado %d. Qual é o segredo compartilhado deles módulo %d? (digite um número)", p, g, a, b, p), strconv.Itoa(v), fmt.Sprintf("O segredo compartilhado é g elevado a a b módulo p, que é %d.", v))
	case 2:
		v := ntBridgeModPow(g, a, p)
		return ntBridgeProblem(o, fmt.Sprintf("Com primo %d e gerador %d, o expoente privado de Alice é %d. Qual valor público ela envia? (digite um número)", p, g, a), strconv.Itoa(v), fmt.Sprintf("Alice envia g elevado a a módulo p, que é %d.", v))
	default:
		v := ntBridgeModPow(g, a*b*c, p)
		return ntBridgeProblem(o, fmt.Sprintf("Três partes usam o primo %d e o gerador %d com expoentes privados %d, %d e %d. Qual é o segredo comum deles módulo %d? (digite um número)", p, g, a, b, c, p), strconv.Itoa(v), fmt.Sprintf("O segredo comum é g elevado a a b c módulo p, que é %d.", v))
	}
}

func quadraticFormsProblem(o int) generator.Problem {
	a := rand.Intn(7) - 3
	if a == 0 {
		a = 1
	}
	c := rand.Intn(7) - 3
	if c == 0 {
		c = -1
	}
	b := rand.Intn(9) - 4
	disc := b*b - 4*a*c
	if disc == 0 {
		b++
		disc = b*b - 4*a*c
	}
	switch o {
	case 1:
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o discriminante da forma quadrática binária %d x^2 + %d x y + %d y^2? (digite um número)", a, b, c), strconv.Itoa(disc), fmt.Sprintf("O discriminante é b ao quadrado menos quatro a c: %d - %d = %d.", b*b, 4*a*c, disc))
	case 2:
		kind := 0
		if disc < 0 {
			if a > 0 {
				kind = 1
			} else {
				kind = -1
			}
		}
		return ntBridgeProblem(o, fmt.Sprintf("Classifique a forma %d x^2 + %d x y + %d y^2. Digite 1 para definida positiva, -1 para definida negativa e 0 para indefinida. (digite um número)", a, b, c), strconv.Itoa(kind), fmt.Sprintf("O discriminante é %d, então a forma é %s.", disc, map[int]string{1: "definida positiva", -1: "definida negativa", 0: "indefinite"}[kind]))
	default:
		x := rand.Intn(7) - 3
		y := rand.Intn(7) - 3
		v := a*x*x + b*x*y + c*y*y
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o valor de %d x^2 + %d x y + %d y^2 em x = %d e y = %d? (digite um número)", a, b, c, x, y), strconv.Itoa(v), fmt.Sprintf("Substitua e some: %d.", v))
	}
}

func valuationProblem(o int) generator.Problem {
	primes := []int{2, 3, 5, 7}
	p := primes[rand.Intn(len(primes))]
	switch o {
	case 1:
		e := 1 + rand.Intn(5)
		m := 1 + rand.Intn(20)
		for m%p == 0 {
			m++
		}
		n := 1
		for i := 0; i < e; i++ {
			n *= p
		}
		n *= m
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o expoente de %d na fatoração em primos de %d? (digite um número)", p, n), strconv.Itoa(e), fmt.Sprintf("%d divide %d exatamente %d vezes e %d não divide o fator restante %d.", p, n, e, p, m))
	case 2:
		n := 5 + rand.Intn(96)
		sum := 0
		for q := n / p; q > 0; q /= p {
			sum += q
		}
		return ntBridgeProblem(o, fmt.Sprintf("Qual é o expoente de %d na fatoração em primos de %d! ? (digite um número)", p, n), strconv.Itoa(sum), fmt.Sprintf("A fórmula de Legendre soma os pisos de n sobre p, p ao quadrado e potências maiores, resultando em %d.", sum))
	default:
		e := 1 + rand.Intn(5)
		m := 1 + rand.Intn(20)
		for m%p == 0 {
			m++
		}
		n := 1
		for i := 0; i < e; i++ {
			n *= p
		}
		n *= m
		k := 2 + rand.Intn(4)
		v := e * k
		return ntBridgeProblem(o, fmt.Sprintf("Se o expoente de %d em %d é %d, qual é o expoente de %d em %d^%d? (digite um número)", p, n, e, p, n, k), strconv.Itoa(v), fmt.Sprintf("As valorações se somam sob potências, então o expoente é %d vezes %d, que é %d.", k, e, v))
	}
}
