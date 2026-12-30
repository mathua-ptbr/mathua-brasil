package calculus

import (
	"fmt"
	"math/rand"
)

// calcDistinct returns three distractors for correct that differ from it and
// from each other.
//
// generator.MultipleChoice caps at four options and dedupes, so a candidate
// equal to the answer drops the question to three options and fails the
// recognition-question test.
func calcDistinct(correct string, candidates ...string) []string {
	out := make([]string, 0, 3)
	seen := map[string]bool{correct: true}
	for _, c := range candidates {
		if len(out) == 3 {
			break
		}
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	for _, c := range []string{"0", "1", "-1", "nenhuma destas"} {
		if len(out) == 3 {
			break
		}
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// computedMultiClaims returns parameterised claims for the concepts whose pools
// held three fixed sentences.
func computedMultiClaims(id string) []calcMCClaim {
	switch id {
	case "calc.multi.iterated_limits":
		return iteratedLimitClaims()
	case "calc.vec.identities":
		return vectorIdentityClaims()
	}
	return nil
}

func iteratedLimitClaims() []calcMCClaim {
	a := 1 + rand.Intn(4)
	b := 1 + rand.Intn(4)
	p := 2 + rand.Intn(2)
	q := 2 + rand.Intn(2)
	sum := fmt.Sprintf("%d", powIntCalc(a, p)+powIntCalc(b, q))
	linear := fmt.Sprintf("%d", a+b)
	product := fmt.Sprintf("%d", a*b)
	return []calcMCClaim{
		{
			q:           fmt.Sprintf("Qual é o limite de f(x,y) = x^%d + y^%d quando (x,y) tende a (%d, %d)?", p, q, a, b),
			correct:     sum,
			distractors: calcDistinct(sum, fmt.Sprintf("%d", a+b), fmt.Sprintf("%d", a*p+b*q), fmt.Sprintf("%d", a*b)),
			reason:      fmt.Sprintf("Uma soma de potências é contínua, então a substituição dá %d^%d + %d^%d = %s.", a, p, b, q, sum),
		},
		{
			q:           fmt.Sprintf("Qual é o limite de (x^2 - y^2)/(x - y) quando (x,y) tende a (%d, %d)?", a, b),
			correct:     linear,
			distractors: calcDistinct(linear, fmt.Sprintf("%d", a-b), "0", fmt.Sprintf("%d", a*b)),
			reason:      fmt.Sprintf("O numerador fatora como (x - y)(x + y), então no domínio perfurado a função é x + y, que tende a %s.", linear),
		},
		{
			q:           fmt.Sprintf("Qual é o limite de f(x,y) = x y quando (x,y) tende a (%d, %d)?", a, b),
			correct:     product,
			distractors: calcDistinct(product, fmt.Sprintf("%d", a+b), fmt.Sprintf("%d", a-1), fmt.Sprintf("%d", 2*a*b)),
			reason:      fmt.Sprintf("O produto é contínuo, então o limite é %d * %d = %s.", a, b, product),
		},
	}
}

func vectorIdentityClaims() []calcMCClaim {
	p := 1 + rand.Intn(5)
	q := 1 + rand.Intn(5)
	r := 1 + rand.Intn(5)
	s := 1 + rand.Intn(5)
	k := 2 + rand.Intn(4)

	normSquared := fmt.Sprintf("%d", p*p+q*q)
	dotValue := p*r + q*s
	dot := fmt.Sprintf("%d", dotValue)
	scaled := fmt.Sprintf("%d", k*dotValue)
	return []calcMCClaim{
		{
			q:           fmt.Sprintf("Para o vetor v = (%d, %d), qual é |v|^2?", p, q),
			correct:     normSquared,
			distractors: calcDistinct(normSquared, fmt.Sprintf("%d", p+q), fmt.Sprintf("%d", (p+q)*(p+q)), fmt.Sprintf("%d", p*q)),
			reason:      fmt.Sprintf("A norma ao quadrado é a soma dos quadrados das componentes: %d + %d = %s.", p*p, q*q, normSquared),
		},
		{
			q:           fmt.Sprintf("Para u = (%d, %d) e v = (%d, %d), qual é u · v?", p, q, r, s),
			correct:     dot,
			distractors: calcDistinct(dot, fmt.Sprintf("%d", p*s+q*r), fmt.Sprintf("%d", p*r-q*s), fmt.Sprintf("%d", (p+r)*(q+s))),
			reason:      fmt.Sprintf("O produto escalar multiplica as componentes correspondentes e soma: %d*%d + %d*%d = %s.", p, r, q, s, dot),
		},
		{
			q:           fmt.Sprintf("Se u · v = %d, qual é (%du) · v?", dotValue, k),
			correct:     scaled,
			distractors: calcDistinct(scaled, fmt.Sprintf("%d", dotValue), fmt.Sprintf("%d", dotValue+k), fmt.Sprintf("%d", dotValue*dotValue)),
			reason:      fmt.Sprintf("O produto escalar é linear em cada argumento, então o fator %d multiplica o resultado: %s.", k, scaled),
		},
	}
}

// powIntCalc is base raised to exp for small non-negative exponents.
func powIntCalc(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}
