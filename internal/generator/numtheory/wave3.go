package numtheory

// Wave 3 number theory: twenty concepts. Each concept has three knowledge
// points, and every knowledge point publishes the operands and the derived
// values its answer follows from. The tests in wave3_test.go recompute the
// answer from those facts rather than trusting the generator's own arithmetic.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave3(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"nt.basics.mod_power":      "mod_power",
		"nt.basics.mod_inverse":    "mod_inverse",
		"nt.basics.euler_theorem":  "euler_theorem",
		"nt.basics.decimal_period": "decimal_period",
		"nt.basics.digital_root":   "digital_root",
		"nt.adv.aliquot":           "aliquot",
		"nt.adv.perfect_numbers":   "perfect_numbers",
		"nt.adv.mersenne":          "mersenne",
		"nt.adv.fermat_numbers":    "fermat_numbers",
		"nt.adv.repunit":           "repunit",
		"nt.adv.prime_counting":    "prime_counting",
		"nt.adv.twin_primes":       "twin_primes",
		"nt.adv.goldbach":          "goldbach",
		"nt.adv.polygonal":         "polygonal",
		"nt.adv.pentagonal":        "pentagonal",
		"nt.adv.egyptian":          "egyptian",
		"nt.adv.highly_composite":  "highly_composite",
		"nt.adv.amicable":          "amicable",
		"nt.adv.happy":             "happy",
		"nt.adv.consecutive_sums":  "consecutive_sums",
	} {
		reg.Register(id, &w3NumberGen{kind: kind})
	}
}

type w3NumberGen struct{ kind string }

func (g *w3NumberGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "mod_power":
		return w3ModPower(kp)
	case "mod_inverse":
		return w3ModInverse(kp)
	case "euler_theorem":
		return w3EulerTheorem(kp)
	case "decimal_period":
		return w3DecimalPeriod(kp)
	case "digital_root":
		return w3DigitalRootProblem(kp)
	case "aliquot":
		return w3Aliquot(kp)
	case "perfect_numbers":
		return w3PerfectNumbers(kp)
	case "mersenne":
		return w3Mersenne(kp)
	case "fermat_numbers":
		return w3FermatNumbers(kp)
	case "repunit":
		return w3Repunit(kp)
	case "prime_counting":
		return w3PrimeCounting(kp)
	case "twin_primes":
		return w3TwinPrimes(kp)
	case "goldbach":
		return w3Goldbach(kp)
	case "polygonal":
		return w3Polygonal(kp)
	case "pentagonal":
		return w3Pentagonal(kp)
	case "egyptian":
		return w3Egyptian(kp)
	case "highly_composite":
		return w3HighlyComposite(kp)
	case "amicable":
		return w3Amicable(kp)
	case "happy":
		return w3Happy(kp)
	case "consecutive_sums":
		return w3ConsecutiveSums(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w3P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w3IntFact(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w3Small(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w3Divisors(n int) []int {
	var out []int
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			out = append(out, d)
		}
	}
	return out
}

func w3ProperDivisorSum(n int) int {
	sum := 0
	for _, d := range w3Divisors(n) {
		if d != n {
			sum += d
		}
	}
	return sum
}

func w3DivisorCount(n int) int { return len(w3Divisors(n)) }

func w3IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func w3PrimeList(limit int) []int {
	var out []int
	for n := 2; n <= limit; n++ {
		if w3IsPrime(n) {
			out = append(out, n)
		}
	}
	return out
}

func w3PowMod(base, exp, mod int) int {
	if mod == 1 {
		return 0
	}
	r := 1
	base %= mod
	for exp > 0 {
		if exp&1 == 1 {
			r = r * base % mod
		}
		base = base * base % mod
		exp >>= 1
	}
	return r
}

func w3Phi(n int) int {
	c := 0
	for k := 1; k <= n; k++ {
		if computeGCD(k, n) == 1 {
			c++
		}
	}
	return c
}

func w3Order10(n int) int {
	if n <= 1 {
		return 0
	}
	r := 10 % n
	for k := 1; k <= n; k++ {
		if r == 1 {
			return k
		}
		r = r * 10 % n
	}
	return 0
}

func w3DigitalRoot(n int) int {
	for n >= 10 {
		s := 0
		for n > 0 {
			s += n % 10
			n /= 10
		}
		n = s
	}
	return n
}

func w3IsPerfect(n int) bool   { return w3ProperDivisorSum(n) == n }
func w3IsAbundant(n int) bool  { return w3ProperDivisorSum(n) > n }
func w3IsDeficient(n int) bool { return w3ProperDivisorSum(n) < n }
func w3IsHighlyComposite(n int) bool {
	if n < 1 {
		return false
	}
	if n == 1 {
		return true
	}
	d := w3DivisorCount(n)
	for m := 1; m < n; m++ {
		if w3DivisorCount(m) >= d {
			return false
		}
	}
	return true
}

func w3IsAmicable(n int) bool {
	m := w3ProperDivisorSum(n)
	return m != n && w3ProperDivisorSum(m) == n
}

func w3IsHappy(n int) bool {
	seen := map[int]bool{}
	for n != 1 && !seen[n] {
		seen[n] = true
		s := 0
		for n > 0 {
			d := n % 10
			s += d * d
			n /= 10
		}
		n = s
	}
	return n == 1
}

func w3IsPrimePowerOfTwo(n int) bool {
	if n < 1 {
		return false
	}
	for n > 1 {
		if n%2 != 0 {
			return false
		}
		n /= 2
	}
	return true
}

func w3CountConsecutive(n int) int {
	count := 0
	// Length 1 is excluded, so the search starts at k = 2.
	for k := 2; k*(k+1)/2 <= n; k++ {
		// n = k(2a+k-1)/2 for a >= 1.
		if (2*n)%k != 0 {
			continue
		}
		if (2*n/k-k+1)%2 == 0 {
			count++
		}
	}
	return count
}

func w3ShortestConsecutive(n int) int {
	for k := 2; k*(k+1)/2 <= n; k++ {
		if (2*n)%k != 0 {
			continue
		}
		a := (2*n/k - k + 1) / 2
		if a >= 1 && (2*n/k-k+1)%2 == 0 {
			return k
		}
	}
	return 0
}

func w3ModPower(kp int) generator.Problem {
	a := w3Small(2, 19)
	e := w3Small(3, 12)
	m := w3Small(3, 23)
	f := map[string]string{}
	w3IntFact(f, "base", a)
	w3IntFact(f, "exponent", e)
	w3IntFact(f, "modulus", m)
	switch kp {
	case 1:
		ans := w3PowMod(a, e, m)
		return w3P(kp, fmt.Sprintf("Calcule \\(%d^{%d} \\bmod %d\\). (digite um número)", a, e, m), strconv.Itoa(ans),
			fmt.Sprintf("A exponenciação por quadrados dá \\(%d^{%d} \\bmod %d = %d\\).", a, e, m, ans), f)
	case 2:
		for computeGCD(a, m) != 1 {
			a = w3Small(2, 19)
		}
		w3IntFact(f, "base", a)
		big := e + 20*w3Small(1, 4)
		w3IntFact(f, "exponent", big)
		ans := w3PowMod(a, big, m)
		return w3P(kp, fmt.Sprintf("Use a redução do expoente para calcular \\(%d^{%d} \\bmod %d\\). (digite um número)", a, big, m), strconv.Itoa(ans),
			fmt.Sprintf("A exponenciação por quadrados, ou a redução de Fermat quando aplicável, dá \\(%d^{%d} \\bmod %d = %d\\).", a, big, m, ans), f)
	default:
		b := w3Small(2, 17)
		x := w3Small(2, 9)
		y := w3Small(2, 9)
		w3IntFact(f, "base2", b)
		w3IntFact(f, "exponent2", x)
		w3IntFact(f, "exponent3", y)
		ans := w3PowMod(w3PowMod(a, x, m)*w3PowMod(b, y, m), 1, m)
		return w3P(kp, fmt.Sprintf("Calcule \\(%d^{%d} \\cdot %d^{%d} \\bmod %d\\). (digite um número)", a, x, b, y, m), strconv.Itoa(ans),
			fmt.Sprintf("Reduza cada potência módulo %d, multiplique os resíduos e reduza novamente: o resultado é %d.", m, ans), f)
	}
}

func w3ModInverse(kp int) generator.Problem {
	m := w3Small(5, 29)
	a := w3Small(2, m-1)
	for computeGCD(a, m) != 1 {
		a = w3Small(2, m-1)
	}
	f := map[string]string{}
	w3IntFact(f, "a", a)
	w3IntFact(f, "modulus", m)
	inv := ntBridgeInvMod(a, m)
	w3IntFact(f, "inverse", inv)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Encontre o inverso de %d módulo %d, como menor resíduo. (digite um número)", a, m), strconv.Itoa(inv),
			fmt.Sprintf("Como \\(\\gcd(%d,%d)=1\\), o inverso existe. \\(%d \\cdot %d \\equiv 1 \\pmod{%d}\\), então o inverso é %d.", a, m, a, inv, m, inv), f)
	case 2:
		b := w3Small(1, m-1)
		w3IntFact(f, "b", b)
		ans := inv * b % m
		return w3P(kp, fmt.Sprintf("Resolva \\(%d x \\equiv %d \\pmod{%d}\\) para o menor \\(x\\) não negativo. (digite um número)", a, b, m), strconv.Itoa(ans),
			fmt.Sprintf("Multiplique pelo inverso %d: \\(x \\equiv %d \\cdot %d \\equiv %d \\pmod{%d}\\).", inv, inv, b, ans, m), f)
	default:
		b := w3Small(1, m-1)
		w3IntFact(f, "b", b)
		ans := inv * b % m
		return w3P(kp, fmt.Sprintf("Resolva a congruência \\(%d x \\equiv %d \\pmod{%d}\\) invertendo %d. (digite um número)", a, b, m, a), strconv.Itoa(ans),
			fmt.Sprintf("O inverso de %d módulo %d é %d, então \\(x \\equiv %d \\cdot %d = %d \\pmod{%d}\\).", a, m, inv, inv, b, ans, m), f)
	}
}

func w3EulerTheorem(kp int) generator.Problem {
	n := w3Small(6, 40)
	a := w3Small(2, n-1)
	for computeGCD(a, n) != 1 {
		a = w3Small(2, n-1)
	}
	phi := w3Phi(n)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	w3IntFact(f, "a", a)
	w3IntFact(f, "phi", phi)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Quanto é \\(\\varphi(%d)\\)? (digite um número)", n), strconv.Itoa(phi),
			fmt.Sprintf("Conte os inteiros de 1 a %d que são coprimos com %d: há %d.", n, n, phi), f)
	case 2:
		e := phi + w3Small(1, 15)
		w3IntFact(f, "exponent", e)
		ans := w3PowMod(a, e, n)
		return w3P(kp, fmt.Sprintf("O teorema de Euler diz que \\(%d^{\\varphi(%d)} \\equiv 1 \\pmod{%d}\\). Use-o para calcular \\(%d^{%d} \\bmod %d\\). (digite um número)", a, n, n, a, e, n), strconv.Itoa(ans),
			fmt.Sprintf("Como \\(\\varphi(%d)=%d\\), reduza o expoente módulo %d. O resíduo resultante é %d.", n, phi, phi, ans), f)
	default:
		e := w3Small(2, 9) * phi
		w3IntFact(f, "exponent", e)
		ans := w3PowMod(a, e, n)
		return w3P(kp, fmt.Sprintf("Calcule \\(%d^{%d} \\bmod %d\\) usando o teorema de Euler. (digite um número)", a, e, n), strconv.Itoa(ans),
			fmt.Sprintf("O expoente é um múltiplo de \\(\\varphi(%d)=%d\\), então a potência é \\(1 \\bmod %d\\).", n, phi, n), f)
	}
}

func w3DecimalPeriod(kp int) generator.Problem {
	n := w3Small(3, 37)
	if kp == 3 {
		// Keep a nonterminating core so the requested order is defined.
		for {
			m := n
			for m%2 == 0 {
				m /= 2
			}
			for m%5 == 0 {
				m /= 5
			}
			if m > 1 {
				break
			}
			n = w3Small(3, 60)
		}
	} else {
		for n%2 == 0 || n%5 == 0 {
			n = w3Small(3, 37)
		}
	}
	f := map[string]string{}
	w3IntFact(f, "denominator", n)
	period := w3Order10(n)
	w3IntFact(f, "period", period)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o período repetitivo da expansão decimal de \\(1/%d\\)? (digite um número)", n), strconv.Itoa(period),
			fmt.Sprintf("O período é a ordem multiplicativa de 10 módulo %d. O primeiro \\(k\\) positivo com \\(10^k \\equiv 1 \\pmod{%d}\\) é %d.", n, n, period), f)
	case 2:
		k := w3Small(1, n-1)
		for computeGCD(k, n) != 1 {
			k = w3Small(1, n-1)
		}
		w3IntFact(f, "numerator", k)
		p := w3Order10(n)
		return w3P(kp, fmt.Sprintf("Qual é o período repetitivo da expansão decimal de \\(%d/%d\\)? (digite um número)", k, n), strconv.Itoa(p),
			fmt.Sprintf("A fração já está reduzida, então o período é a ordem de 10 módulo %d, ou seja, %d.", n, p), f)
	default:
		twos, fives := 0, 0
		m := n
		for m%2 == 0 {
			twos++
			m /= 2
		}
		for m%5 == 0 {
			fives++
			m /= 5
		}
		w3IntFact(f, "twos", twos)
		w3IntFact(f, "fives", fives)
		w3IntFact(f, "core", m)
		p := w3Order10(m)
		if twos == 0 && fives == 0 {
			return w3P(kp, fmt.Sprintf("O denominador %d já não tem fatores 2 ou 5. Seu período decimal é a ordem de 10 módulo %d. Qual é essa ordem? (digite um número)", n, n), strconv.Itoa(p),
				fmt.Sprintf("O período é o menor k positivo com 10 elevado a k congruente a 1 módulo %d. Esse k é %d.", n, p), f)
		}
		twosText := fmt.Sprintf("%d fatores", twos)
		if twos == 1 {
			twosText = "1 fator"
		}
		fivesText := fmt.Sprintf("%d fatores", fives)
		if fives == 1 {
			fivesText = "1 fator"
		}
		return w3P(kp, fmt.Sprintf("Após remover os fatores 2 e 5 do denominador, o período decimal de \\(1/%d\\) é a ordem de 10 módulo %d. Qual é essa ordem? (digite um número)", n, m), strconv.Itoa(p),
			fmt.Sprintf("Há %s fatores 2 e %s fatores 5. Eles contribuem apenas com um prefixo finito. O período é a ordem de 10 módulo %d, que é %d.", twosText, fivesText, m, p), f)
	}
}

func w3DigitalRootProblem(kp int) generator.Problem {
	n := w3Small(12, 999)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	root := w3DigitalRoot(n)
	w3IntFact(f, "digital_root", root)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é a raiz digital de %d? (digite um número)", n), strconv.Itoa(root),
			fmt.Sprintf("Some os dígitos repetidamente até restar um único dígito. A raiz digital de %d é %d.", n, root), f)
	case 2:
		a := w3Small(10, 199)
		b := w3Small(10, 199)
		w3IntFact(f, "a", a)
		w3IntFact(f, "b", b)
		r := w3DigitalRoot(a + b)
		return w3P(kp, fmt.Sprintf("Qual é a raiz digital de \\(%d + %d\\)? (digite um número)", a, b), strconv.Itoa(r),
			fmt.Sprintf("Uma raiz digital é congruente ao número módulo 9. Aqui \\(%d + %d = %d\\), cuja raiz digital é %d.", a, b, a+b, r), f)
	default:
		r := n % 9
		if r == 0 {
			r = 9
		}
		return w3P(kp, fmt.Sprintf("Pela prova dos noves, qual é o menor resíduo positivo de %d módulo 9? (digite um número)", n), strconv.Itoa(r),
			fmt.Sprintf("Reduza a soma dos dígitos módulo 9. O menor resíduo positivo de %d módulo 9 é %d.", n, r), f)
	}
}

func w3Aliquot(kp int) generator.Problem {
	n := w3Small(10, 120)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	s := w3ProperDivisorSum(n)
	sigma := s + n
	w3IntFact(f, "aliquot_sum", s)
	w3IntFact(f, "sigma", sigma)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é a soma alíquota \\(s(%d)\\), a soma dos divisores próprios? (digite um número)", n), strconv.Itoa(s),
			fmt.Sprintf("Os divisores próprios de %d somam %d.", n, s), f)
	case 2:
		kind := 3
		if w3IsPerfect(n) {
			kind = 1
		} else if w3IsAbundant(n) {
			kind = 2
		}
		w3IntFact(f, "class", kind)
		return w3P(kp, fmt.Sprintf("Classifique %d: digite 1 para perfeito, 2 para abundante, 3 para deficiente.", n), strconv.Itoa(kind),
			fmt.Sprintf("Os divisores próprios somam %d. Comparado com %d, o número é %s.", s, n, []string{"", "perfect", "abundant", "deficient"}[kind]), f)
	default:
		return w3P(kp, fmt.Sprintf("Qual é \\(\\sigma(%d)\\), a soma de todos os divisores positivos? (digite um número)", n), strconv.Itoa(sigma),
			fmt.Sprintf("A soma de todos os divisores é a soma alíquota mais o próprio número: \\(%d + %d = %d\\).", s, n, sigma), f)
	}
}

func w3PerfectNumbers(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w3Small(10, 50)
		count := 0
		for m := 2; m <= n; m++ {
			if w3IsPerfect(m) {
				count++
			}
		}
		w3IntFact(f, "limit", n)
		return w3P(kp, fmt.Sprintf("Quantos números perfeitos existem no máximo até %d? (digite um número)", n), strconv.Itoa(count),
			fmt.Sprintf("Teste cada candidato até %d comparando a soma de seus divisores próprios com o número. A quantidade de números perfeitos é %d.", n, count), f)
	case 2:
		n := w3Small(20, 80)
		count := 0
		for m := 2; m <= n; m++ {
			if w3IsAbundant(m) {
				count++
			}
		}
		w3IntFact(f, "limit", n)
		return w3P(kp, fmt.Sprintf("Quantos números abundantes existem no máximo até %d? (digite um número)", n), strconv.Itoa(count),
			fmt.Sprintf("Teste cada número até %d comparando a soma de seus divisores próprios com o número. A quantidade de números abundantes é %d.", n, count), f)
	default:
		n := w3Small(10, 100)
		next := n + 1
		for !w3IsPerfect(next) {
			next++
		}
		w3IntFact(f, "after", n)
		return w3P(kp, fmt.Sprintf("Qual é o menor número perfeito maior que %d? (digite um número)", n), strconv.Itoa(next),
			fmt.Sprintf("Os números perfeitos são 6, 28, 496, ... O menor deles maior que %d é %d.", n, next), f)
	}
}

func w3Mersenne(kp int) generator.Problem {
	n := w3Small(2, 13)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	mn := (1 << n) - 1
	w3IntFact(f, "mersenne", mn)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o número de Mersenne \\(M_{%d} = 2^{%d}-1\\)? (digite um número)", n, n), strconv.Itoa(mn),
			fmt.Sprintf("\\(2^{%d}=%d\\), então \\(M_{%d}=%d\\).", n, 1<<n, n, mn), f)
	case 2:
		m := w3Small(3, 17)
		w3IntFact(f, "modulus", m)
		r := mn % m
		return w3P(kp, fmt.Sprintf("Qual é \\(M_{%d} \\bmod %d\\)? (digite um número)", n, m), strconv.Itoa(r),
			fmt.Sprintf("\\(M_{%d}=%d\\), e \\(%d \\bmod %d = %d\\).", n, mn, mn, m, r), f)
	default:
		is := 0
		if w3IsPrime(mn) {
			is = 1
		}
		w3IntFact(f, "prime", is)
		return w3P(kp, fmt.Sprintf("\\(M_{%d}=%d\\) é primo? Digite 1 para sim e 0 para não.", n, mn), strconv.Itoa(is),
			fmt.Sprintf("Um número de Mersenne \\(2^n-1\\) só pode ser primo quando \\(n\\) é primo, e nem todo expoente primo funciona. Para \\(n=%d\\), o número %d é %s.", n, mn, map[int]string{0: "composite", 1: "prime"}[is]), f)
	}
}

func w3FermatNumbers(kp int) generator.Problem {
	// F_5 is the first composite Fermat number, so the range must include it.
	n := w3Small(0, 5)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	fn := (1 << (1 << n)) + 1
	w3IntFact(f, "fermat", fn)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o número de Fermat \\(F_{%d}=2^{2^{%d}}+1\\)? (digite um número)", n, n), strconv.Itoa(fn),
			fmt.Sprintf("\\(2^{2^{%d}}=2^{%d}=%d\\), então \\(F_{%d}=%d\\).", n, 1<<n, 1<<(1<<n), n, fn), f)
	case 2:
		m := w3Small(3, 31)
		w3IntFact(f, "modulus", m)
		r := fn % m
		return w3P(kp, fmt.Sprintf("Qual é \\(F_{%d} \\bmod %d\\)? (digite um número)", n, m), strconv.Itoa(r),
			fmt.Sprintf("\\(F_{%d}=%d\\), e \\(%d \\bmod %d = %d\\).", n, fn, fn, m, r), f)
	default:
		is := 0
		if w3IsPrime(fn) {
			is = 1
		}
		w3IntFact(f, "prime", is)
		return w3P(kp, fmt.Sprintf("\\(F_{%d}=%d\\) é primo? Digite 1 para sim e 0 para não.", n, fn), strconv.Itoa(is),
			fmt.Sprintf("Os cinco primeiros números de Fermat \\(F_0\\) até \\(F_4\\) são primos, enquanto \\(F_5\\) é composto. Aqui \\(F_{%d}=%d\\) é %s.", n, fn, map[int]string{0: "composite", 1: "prime"}[is]), f)
	}
}

func w3Repunit(kp int) generator.Problem {
	n := w3Small(2, 9)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	r := 0
	for i := 0; i < n; i++ {
		r = r*10 + 1
	}
	w3IntFact(f, "repunit", r)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o repunit \\(R_{%d}\\) com %d dígitos? (digite um número)", n, n), strconv.Itoa(r),
			fmt.Sprintf("\\(R_{%d}\\) é o número formado por %d uns, ou seja, %d.", n, n, r), f)
	case 2:
		m := w3Small(3, 19)
		w3IntFact(f, "modulus", m)
		return w3P(kp, fmt.Sprintf("Qual é \\(R_{%d} \\bmod %d\\)? (digite um número)", n, m), strconv.Itoa(r%m),
			fmt.Sprintf("\\(R_{%d}=%d\\), então o resto módulo %d é %d.", n, r, m, r%m), f)
	default:
		return w3P(kp, fmt.Sprintf("Qual é a soma dos dígitos decimais de \\(R_{%d}\\)? (digite um número)", n), strconv.Itoa(n),
			fmt.Sprintf("Um repunit com %d dígitos tem %d uns, então a soma de seus dígitos é %d.", n, n, n), f)
	}
}

func w3PrimeCounting(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w3Small(10, 100)
		ps := w3PrimeList(n)
		w3IntFact(f, "limit", n)
		return w3P(kp, fmt.Sprintf("Qual é \\(\\pi(%d)\\), a quantidade de primos no máximo até %d? (digite um número)", n, n), strconv.Itoa(len(ps)),
			fmt.Sprintf("Liste os primos até %d e conte-os: há %d.", n, len(ps)), f)
	case 2:
		k := w3Small(3, 25)
		ps := w3PrimeList(200)
		w3IntFact(f, "k", k)
		return w3P(kp, fmt.Sprintf("Qual é o %dº primo? (digite um número)", k), strconv.Itoa(ps[k-1]),
			fmt.Sprintf("Contando os primos em ordem, o %dº primo é %d.", k, ps[k-1]), f)
	default:
		a := w3Small(10, 40)
		b := a + w3Small(10, 40)
		count := 0
		for n := a; n <= b; n++ {
			if w3IsPrime(n) {
				count++
			}
		}
		w3IntFact(f, "lo", a)
		w3IntFact(f, "hi", b)
		return w3P(kp, fmt.Sprintf("Quantos primos existem entre %d e %d, inclusive? (digite um número)", a, b), strconv.Itoa(count),
			fmt.Sprintf("Conte os primos no intervalo \\([%d,%d]\\): há %d.", a, b, count), f)
	}
}

func w3TwinPrimes(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w3Small(20, 120)
		count := 0
		for p := 2; p+2 <= n; p++ {
			if w3IsPrime(p) && w3IsPrime(p+2) {
				count++
			}
		}
		w3IntFact(f, "limit", n)
		return w3P(kp, fmt.Sprintf("Quantos pares de primos gêmeos \\((p,p+2)\\) têm ambos os membros no máximo %d? (digite um número)", n), strconv.Itoa(count),
			fmt.Sprintf("Percorra os primos até %d e conte os pares separados por 2: há %d.", n, count), f)
	case 2:
		n := w3Small(5, 80)
		p := n + 1
		for !(w3IsPrime(p) && w3IsPrime(p+2)) {
			p++
		}
		w3IntFact(f, "after", n)
		return w3P(kp, fmt.Sprintf("Qual é o menor membro do primeiro par de primos gêmeos cujo menor membro é maior que %d? (digite um número)", n), strconv.Itoa(p),
			fmt.Sprintf("Busque para cima a partir de %d um primo \\(p\\) com \\(p+2\\) também primo. O primeiro \\(p\\) assim é %d.", n+1, p), f)
	default:
		p := w3Small(3, 80)
		twin := 0
		if w3IsPrime(p) && w3IsPrime(p+2) {
			twin = 1
		}
		w3IntFact(f, "p", p)
		return w3P(kp, fmt.Sprintf("%d é o menor membro de um par de primos gêmeos? Digite 1 para sim e 0 para não.", p), strconv.Itoa(twin),
			fmt.Sprintf("Um par de primos gêmeos precisa que tanto %d quanto %d sejam primos. A resposta é %d.", p, p+2, twin), f)
	}
}

func w3Goldbach(kp int) generator.Problem {
	n := 2 * w3Small(5, 40)
	f := map[string]string{}
	w3IntFact(f, "par", n)
	var pairs [][2]int
	for p := 2; p <= n/2; p++ {
		if w3IsPrime(p) && w3IsPrime(n-p) {
			pairs = append(pairs, [2]int{p, n - p})
		}
	}
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Quantas partições de Goldbach não ordenadas %d possui? (digite um número)", n), strconv.Itoa(len(pairs)),
			fmt.Sprintf("Conte as maneiras de escrever %d como soma de dois primos, ignorando a ordem: há %d.", n, len(pairs)), f)
	case 2:
		if len(pairs) == 0 {
			return w3P(kp, fmt.Sprintf("Qual é o menor primo em uma partição de Goldbach de %d? (digite um número)", n), "0",
				fmt.Sprintf("Nenhuma partição foi encontrada, o que não deveria acontecer para este número par."), f)
		}
		return w3P(kp, fmt.Sprintf("Qual é o menor primo em uma partição de Goldbach de %d? (digite um número)", n), strconv.Itoa(pairs[0][0]),
			fmt.Sprintf("O menor primo que funciona é %d, pois %d também é primo.", pairs[0][0], pairs[0][1]), f)
	default:
		if len(pairs) == 0 {
			return w3P(kp, fmt.Sprintf("Qual é o maior primo em uma partição de Goldbach de %d? (digite um número)", n), "0",
				fmt.Sprintf("Nenhuma partição foi encontrada, o que não deveria acontecer para este número par."), f)
		}
		return w3P(kp, fmt.Sprintf("Qual é o maior primo em uma partição de Goldbach de %d? (digite um número)", n), strconv.Itoa(pairs[len(pairs)-1][1]),
			fmt.Sprintf("O maior primo em qualquer partição de Goldbach é %d, emparelhado com %d.", pairs[len(pairs)-1][1], pairs[len(pairs)-1][0]), f)
	}
}

func w3Polygonal(kp int) generator.Problem {
	s := w3Small(3, 9)
	n := w3Small(3, 15)
	f := map[string]string{}
	w3IntFact(f, "sides", s)
	w3IntFact(f, "n", n)
	p := ((s-2)*n*n - (s-4)*n) / 2
	w3IntFact(f, "polygonal", p)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o %dº número %d-gonal? (digite um número)", n, s), strconv.Itoa(p),
			fmt.Sprintf("Use \\(P(s,n)=((s-2)n^2-(s-4)n)/2\\) com \\(s=%d\\) e \\(n=%d\\): o valor é %d.", s, n, p), f)
	case 2:
		k := 1
		for ((s-2)*k*k-(s-4)*k)/2 < p {
			k++
		}
		w3IntFact(f, "index", k)
		return w3P(kp, fmt.Sprintf("O número %d-gonal %d corresponde a qual índice? (digite um número)", s, p), strconv.Itoa(k),
			fmt.Sprintf("Resolva \\(((%d-2)n^2-(%d-4)n)/2=%d\\). A solução inteira positiva é \\(n=%d\\).", s, s, p, k), f)
	default:
		diff := (s-2)*n + 1
		w3IntFact(f, "difference", diff)
		return w3P(kp, fmt.Sprintf("Para números %d-gonais, quanto é \\(P(%d,%d)-P(%d,%d)\\)? (digite um número)", s, s, n+1, s, n), strconv.Itoa(diff),
			fmt.Sprintf("Números poligonais consecutivos diferem por \\((s-2)n+1\\). Com \\(s=%d\\) e \\(n=%d\\), a diferença é %d.", s, n, diff), f)
	}
}

func w3Pentagonal(kp int) generator.Problem {
	n := w3Small(3, 20)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	p := n * (3*n - 1) / 2
	w3IntFact(f, "pentagonal", p)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é o %dº número pentagonal \\(P_{%d}\\)? (digite um número)", n, n), strconv.Itoa(p),
			fmt.Sprintf("\\(P_n=n(3n-1)/2\\). Com \\(n=%d\\), o valor é %d.", n, p), f)
	case 2:
		k := 1
		for k*(3*k-1)/2 < p {
			k++
		}
		w3IntFact(f, "index", k)
		return w3P(kp, fmt.Sprintf("O número pentagonal %d corresponde a qual índice? (digite um número)", p), strconv.Itoa(k),
			fmt.Sprintf("Resolva \\(n(3n-1)/2=%d\\). A solução inteira positiva é \\(n=%d\\).", p, k), f)
	default:
		count := 0
		for m := 1; m*(3*m-1)/2 <= p; m++ {
			count++
		}
		w3IntFact(f, "count", count)
		return w3P(kp, fmt.Sprintf("Quantos números pentagonais são no máximo %d? (digite um número)", p), strconv.Itoa(count),
			fmt.Sprintf("Os números pentagonais crescem quadraticamente. Os que são no máximo %d são os primeiros %d.", p, count), f)
	}
}

func w3Egyptian(kp int) generator.Problem {
	b := w3Small(5, 24)
	a := w3Small(2, b-1)
	for computeGCD(a, b) != 1 {
		a = w3Small(2, b-1)
	}
	f := map[string]string{}
	w3IntFact(f, "numerator", a)
	w3IntFact(f, "denominator", b)
	// Greedy Egyptian expansion: ceil(b/a).
	d1 := (b + a - 1) / a
	w3IntFact(f, "first_denominator", d1)
	// Remainder a/b - 1/d1 = (a*d1-b)/(b*d1), then reduce.
	rn := a*d1 - b
	rd := b * d1
	g := computeGCD(rn, rd)
	rn /= g
	rd /= g
	d2 := 0
	if rn > 0 {
		d2 = (rd + rn - 1) / rn
	}
	w3IntFact(f, "second_denominator", d2)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Para \\(%d/%d\\), qual é o primeiro denominador produzido pelo algoritmo guloso de frações egípcias? (digite um número)", a, b), strconv.Itoa(d1),
			fmt.Sprintf("O primeiro denominador é \\(\\lceil b/a \\rceil = \\lceil %d/%d \\rceil = %d\\).", b, a, d1), f)
	case 2:
		return w3P(kp, fmt.Sprintf("Após o primeiro passo guloso para \\(%d/%d\\), qual é o próximo denominador? (digite um número)", a, b), strconv.Itoa(d2),
			fmt.Sprintf("Subtraia \\(1/%d\\) de \\(%d/%d\\), simplifique e tome o teto do recíproco. O próximo denominador é %d.", d1, a, b, d2), f)
	default:
		n := w3Small(2, 15)
		w3IntFact(f, "identity_n", n)
		second := n * (n + 1)
		w3IntFact(f, "identity_second", second)
		return w3P(kp, fmt.Sprintf("Usando \\(1/n = 1/(n+1) + 1/(n(n+1))\\), qual é o maior denominador quando \\(n=%d\\)? (digite um número)", n), strconv.Itoa(second),
			fmt.Sprintf("A identidade dá \\(1/%d = 1/%d + 1/%d\\), então o maior denominador é %d.", n, n+1, second, second), f)
	}
}

func w3HighlyComposite(kp int) generator.Problem {
	n := w3Small(2, 240)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Quantos divisores positivos %d possui? (digite um número)", n), strconv.Itoa(w3DivisorCount(n)),
			fmt.Sprintf("Fatore %d e multiplique um mais cada expoente. A contagem de divisores é %d.", n, w3DivisorCount(n)), f)
	case 2:
		is := 0
		if w3IsHighlyComposite(n) {
			is = 1
		}
		w3IntFact(f, "highly_composite", is)
		return w3P(kp, fmt.Sprintf("O %d é altamente composto? Digite 1 para sim e 0 para não.", n), strconv.Itoa(is),
			fmt.Sprintf("Um número é altamente composto quando tem mais divisores do que todo inteiro positivo menor. A resposta para %d é %d.", n, is), f)
	default:
		next := n + 1
		for !w3IsHighlyComposite(next) {
			next++
		}
		w3IntFact(f, "next", next)
		return w3P(kp, fmt.Sprintf("Qual é o menor número altamente composto maior que %d? (digite um número)", n), strconv.Itoa(next),
			fmt.Sprintf("Busque para cima a partir de %d o primeiro número cuja quantidade de divisores supera a de todo número menor. Ele é %d.", n+1, next), f)
	}
}

func w3Amicable(kp int) generator.Problem {
	pairs := [][2]int{{220, 284}, {1184, 1210}, {2620, 2924}, {5020, 5564}, {6232, 6368}}
	pair := pairs[rand.Intn(len(pairs))]
	n, partner := pair[0], pair[1]
	if rand.Intn(2) == 0 {
		n, partner = partner, n
	}
	f := map[string]string{}
	w3IntFact(f, "n", n)
	s := w3ProperDivisorSum(n)
	w3IntFact(f, "aliquot_sum", s)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é a soma dos divisores próprios \\(s(%d)\\)? (digite um número)", n), strconv.Itoa(s),
			fmt.Sprintf("Os divisores próprios de %d somam %d.", n, s), f)
	case 2:
		is := 0
		if w3IsAmicable(n) {
			is = 1
		}
		w3IntFact(f, "amicable", is)
		return w3P(kp, fmt.Sprintf("O %d faz parte de um par amigável? Digite 1 para sim e 0 para não.", n), strconv.Itoa(is),
			fmt.Sprintf("Aplique a soma dos divisores próprios duas vezes. Para %d, a segunda aplicação retorna %d, então a resposta é %d.", n, n, is), f)
	default:
		return w3P(kp, fmt.Sprintf("Qual é o par amigável de %d? (digite um número, ou 0 se não tiver nenhum)", n), strconv.Itoa(partner),
			fmt.Sprintf("A soma dos divisores próprios de %d é %d, e a soma dos divisores próprios de %d é %d, então o par é %d.", n, s, s, n, partner), f)
	}
}

func w3Happy(kp int) generator.Problem {
	n := w3Small(10, 200)
	f := map[string]string{}
	w3IntFact(f, "n", n)
	sumSq := 0
	for m := n; m > 0; m /= 10 {
		d := m % 10
		sumSq += d * d
	}
	w3IntFact(f, "sum_squares", sumSq)
	switch kp {
	case 1:
		return w3P(kp, fmt.Sprintf("Qual é a soma dos quadrados dos dígitos de %d? (digite um número)", n), strconv.Itoa(sumSq),
			fmt.Sprintf("Eleve ao quadrado cada dígito de %d e some: a soma é %d.", n, sumSq), f)
	case 2:
		is := 0
		if w3IsHappy(n) {
			is = 1
		}
		w3IntFact(f, "happy", is)
		return w3P(kp, fmt.Sprintf("O %d é feliz? Digite 1 para sim e 0 para não.", n), strconv.Itoa(is),
			fmt.Sprintf("Itere a função soma dos quadrados dos dígitos a partir de %d. Ela chega a 1 se e somente se o número é feliz. A resposta é %d.", n, is), f)
	default:
		next := n
		for !w3IsHappy(next) {
			next++
		}
		w3IntFact(f, "next_happy", next)
		return w3P(kp, fmt.Sprintf("Qual é o menor número feliz maior ou igual a %d? (digite um número)", n), strconv.Itoa(next),
			fmt.Sprintf("Busque para cima a partir de %d. O primeiro número feliz é %d.", n, next), f)
	}
}

func w3ConsecutiveSums(kp int) generator.Problem {
	n := w3Small(9, 200)
	if kp != 3 {
		for w3IsPrimePowerOfTwo(n) {
			n++
		}
	}
	f := map[string]string{}
	w3IntFact(f, "n", n)
	switch kp {
	case 1:
		c := w3CountConsecutive(n)
		return w3P(kp, fmt.Sprintf("De quantas maneiras %d pode ser escrito como uma soma de dois ou mais inteiros positivos consecutivos? (digite um número)", n), strconv.Itoa(c),
			fmt.Sprintf("O número de tais representações é igual ao número de divisores ímpares de %d maiores que 1. Aqui essa contagem é %d.", n, c), f)
	case 2:
		k := w3ShortestConsecutive(n)
		return w3P(kp, fmt.Sprintf("Qual é o menor comprimento de uma soma de dois ou mais inteiros positivos consecutivos igual a %d? (digite um número)", n), strconv.Itoa(k),
			fmt.Sprintf("Tente comprimentos \\(k=2,3,\\ldots\\). O primeiro comprimento para o qual \\(n=k(2a+k-1)/2\\) tem um inteiro \\(a\\ge1\\) é %d.", k), f)
	default:
		is := 0
		if !w3IsPrimePowerOfTwo(n) {
			is = 1
		}
		w3IntFact(f, "representable", is)
		return w3P(kp, fmt.Sprintf("O %d pode ser escrito como uma soma de dois ou mais inteiros positivos consecutivos? Digite 1 para sim e 0 para não.", n), strconv.Itoa(is),
			fmt.Sprintf("Um inteiro positivo tem tal representação exatamente quando não é uma potência de dois. Para %d a resposta é %d.", n, is), f)
	}
}

// w3FormatInts is used by the tests and by a few explanations to keep list
// rendering consistent.
func w3FormatInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}
