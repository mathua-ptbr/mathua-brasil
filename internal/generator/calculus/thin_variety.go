package calculus

import (
	"fmt"
	"math/rand"
	"strconv"
)

// computedThinClaims adds drawn claims to concepts whose pools held a handful
// of fixed sentences. Each generator keeps its authored claims and gains three
// computed ones, so the supply grows without contradicting what the fixed
// sentences teach.
func computedThinClaimsRaw(id string) []calcMCClaim {
	switch id {
	case "calc.limit.limsup":
		c := 1 + rand.Intn(5)
		// k must differ from c, or the distractor k repeats the answer and the
		// question collapses to three options after MultipleChoice dedupes.
		k := 2 + rand.Intn(5)
		for k == c {
			k = 2 + rand.Intn(5)
		}
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Para a sequência a_n = %d + (-1)^n, qual é o limite superior?", c),
				correct:     strconv.Itoa(c + 1),
				distractors: []string{strconv.Itoa(c - 1), strconv.Itoa(c), strconv.Itoa(c + 2)},
				reason:      fmt.Sprintf("Os termos pares são %d e os ímpares são %d, então toda cauda tem supremo %d.", c+1, c-1, c+1),
			},
			{
				q:           fmt.Sprintf("Para a sequência a_n = %d/(n+1) + %d, qual é o limite superior?", k, c),
				correct:     strconv.Itoa(c),
				distractors: []string{strconv.Itoa(c + 1), strconv.Itoa(c - 1), strconv.Itoa(k)},
				reason:      fmt.Sprintf("A fração tende a zero, então os supremos das caudas decrescem para %d.", c),
			},
			{
				q:           "Para a sequência a_n = (-1)^n(1 + 1/n), qual é o limite superior?",
				correct:     "1",
				distractors: []string{"-1", "0", "2"},
				reason:      "Os termos pares se aproximam de 1 por cima e os ímpares se aproximam de -1 por baixo, então o supremo eventual é 1.",
			},
		}
	case "calc.limit.oscillation":
		delta := 1 + rand.Intn(3)
		// A jump of one would make the distractor "1" repeat the answer.
		jump := 2 + rand.Intn(4)
		// A slope of one would make the answer equal to the width distractor.
		slope := 2 + rand.Intn(3)
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Uma função degrau salta em %d em um ponto. Qual é a sua oscilação ali?", jump),
				correct:     strconv.Itoa(jump),
				distractors: []string{"0", strconv.Itoa(2 * jump), "1"},
				reason:      fmt.Sprintf("Os limites laterais diferem em %d, e a oscilação é essa diferença para um salto.", jump),
			},
			{
				q:           fmt.Sprintf("Em um intervalo de largura %d, qual é a oscilação de f(x) = x?", 2*delta),
				correct:     strconv.Itoa(2 * delta),
				distractors: []string{strconv.Itoa(delta), "0", strconv.Itoa(2*delta + 1)},
				reason:      "Uma função linear de coeficiente angular um atinge o supremo e o ínfimo nos extremos, então a oscilação é igual à largura.",
			},
			{
				q:           fmt.Sprintf("Em um intervalo de largura %d, qual é a oscilação de f(x) = %dx?", delta, slope),
				correct:     strconv.Itoa(slope * delta),
				distractors: []string{strconv.Itoa(delta), strconv.Itoa(slope), strconv.Itoa(slope*delta + 1)},
				reason:      fmt.Sprintf("Os valores diferem pelo coeficiente angular vezes a largura, que é %d vezes %d.", slope, delta),
			},
		}
	case "calc.series.operations":
		s := 2 + rand.Intn(8)
		t := 2 + rand.Intn(8)
		k := 2 + rand.Intn(3)
		base := 2 + rand.Intn(4)
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Se uma série soma %d e outra soma %d, para quanto converge a soma termo a termo delas?", s, t),
				correct:     strconv.Itoa(s + t),
				distractors: []string{strconv.Itoa(s + t + 1), strconv.Itoa(s + t - 1), strconv.Itoa(s*t + 2)},
				reason:      fmt.Sprintf("Os limites se somam, então as somas parciais convergem para %d mais %d.", s, t),
			},
			{
				q:           fmt.Sprintf("Se uma série soma %d, o que resulta de multiplicar cada termo por %d?", s, k),
				correct:     strconv.Itoa(k * s),
				distractors: []string{strconv.Itoa(k*s + 1), strconv.Itoa(k + s), strconv.Itoa(s)},
				reason:      fmt.Sprintf("Cada soma parcial é multiplicada por %d, e o limite herda o fator.", k),
			},
			{
				q:           fmt.Sprintf("Qual é a soma da série geométrica de razão 1/%d?", base),
				correct:     fmt.Sprintf("1/%d", base-1),
				distractors: []string{fmt.Sprintf("1/%d", base), fmt.Sprintf("%d/%d", base, base+1), fmt.Sprintf("1/%d", base+1)},
				reason:      fmt.Sprintf("Uma série geométrica com primeiro termo 1 e razão r soma 1/(1-r), que aqui é 1/%d.", base-1),
			},
		}
	case "calc.series.p_series":
		p := 1 + rand.Intn(5)
		k := 2 + rand.Intn(4)
		converges := "sim"
		if p == 1 {
			converges = "não"
		}
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("A série com termos 1/n^%d converge?", p),
				correct:     converges,
				distractors: []string{otherVerdict(converges), "apenas para um número finito de termos", "ela converge para zero"},
				reason:      fmt.Sprintf("Uma p-série converge exatamente quando p é maior que 1, e aqui p é %d.", p),
			},
			{
				q:           fmt.Sprintf("Qual é a soma da série com termos 1/%d^n, começando em n = 1?", k),
				correct:     fmt.Sprintf("1/%d", k-1),
				distractors: []string{fmt.Sprintf("1/%d", k), fmt.Sprintf("1/%d", k+1), strconv.Itoa(k)},
				reason:      fmt.Sprintf("O primeiro termo é 1/%d e a razão é 1/%d, então a soma é 1/(%d-1).", k, k, k),
			},
			{
				q:           fmt.Sprintf("A série com termos 1/n^%d converge?", 2*p),
				correct:     "sim",
				distractors: []string{"não", "apenas quando n é par", "apenas para os primeiros termos"},
				reason:      fmt.Sprintf("Dobrar o expoente dá p igual a %d, que é maior que 1.", 2*p),
			},
		}
	case "calc.series.dirichlet_test":
		p := 1 + rand.Intn(5)
		q := 1 + rand.Intn(3)
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("A série com termos (-1)^n/n^%d converge?", p),
				correct:     "sim",
				distractors: []string{"não", "somente se os termos decrescerem mais rápido", "somente para n par"},
				reason:      fmt.Sprintf("Os sinais alternados têm somas parciais limitadas e 1/n^%d decresce para zero, o que é o teste de Dirichlet.", p),
			},
			{
				q:           fmt.Sprintf("A série com termos (-1)^n n^%d converge?", q),
				correct:     "não",
				distractors: []string{"sim", "sim, absolutamente", "somente quando n é ímpar"},
				reason:      fmt.Sprintf("Os termos n^%d crescem em vez de tender a zero, então a série não pode convergir.", q),
			},
			{
				q:           "No teste de Dirichlet, o segundo fator deve decrescer monotonicamente para zero. Qual série satisfaz isso?",
				correct:     fmt.Sprintf("a que tem termos 1/n^%d", p),
				distractors: []string{fmt.Sprintf("a que tem termos n^%d", q), "a que tem termos (-1)^n", "a que tem termos 1 + 1/n"},
				reason:      "Dirichlet exige que o fator não oscilante tenda a zero, o que uma potência negativa de n faz e uma potência positiva não.",
			},
		}
	case "calc.deriv.convex_jensen":
		p := 2 + rand.Intn(3)
		a := 2 + rand.Intn(3)
		second := p * (p - 1)
		for i := 0; i < p-2; i++ {
			second *= a
		}
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Qual é a segunda derivada de x^%d em x = %d?", p, a),
				correct:     strconv.Itoa(second),
				distractors: []string{strconv.Itoa(second + 1), strconv.Itoa(p * a), strconv.Itoa(second - 2)},
				reason:      fmt.Sprintf("A primeira derivada é %d x^%d e a segunda é %d x^%d, que em x = %d é %d.", p, p-1, second, p-2, a, second),
			},
			{
				q:           fmt.Sprintf("x^%d é convexa em toda a reta real?", 2+p%2),
				correct:     "sim",
				distractors: []string{"não", "somente para x positivo", "somente entre -1 e 1"},
				reason:      "Uma potência par tem segunda derivada não negativa em todos os pontos, que é exatamente a condição de convexidade.",
			},
			{
				q:           "x^3 é convexa em toda a reta real?",
				correct:     "não",
				distractors: []string{"sim", "somente para x positivo", "somente para x negativo"},
				reason:      "A segunda derivada 6x é negativa para x negativo, então o gráfico é côncavo ali e a convexidade falha em toda a reta.",
			},
		}
	case "calc.deriv.epsilon_delta_deriv":
		c := 2 + rand.Intn(5)
		a := 1 + rand.Intn(5)
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Para f(x) = %dx e épsilon = 1, qual delta prova a continuidade em todos os pontos?", c),
				correct:     fmt.Sprintf("1/%d", c),
				distractors: []string{strconv.Itoa(c), "1", fmt.Sprintf("1/%d", c+1)},
				reason:      fmt.Sprintf("O coeficiente angular é %d, então uma variação delta na entrada move o valor em %d delta, e %d delta = 1 dá delta = 1/%d.", c, c, c, c),
			},
			{
				q:           fmt.Sprintf("Para f(x) = x^2 em x = %d e épsilon = 1, qual delta funciona?", a),
				correct:     fmt.Sprintf("1/%d", 2*a+1),
				distractors: []string{fmt.Sprintf("1/%d", 2*a), "1", fmt.Sprintf("1/%d", a)},
				reason:      fmt.Sprintf("A diferença perto de x = %d é no máximo (2*%d + 1) delta, então a menor escolha segura é 1/%d.", a, a, 2*a+1),
			},
			{
				q:           "Qual função é uniformemente contínua em toda a reta real?",
				correct:     "uma função linear com coeficiente angular fixo",
				distractors: []string{"x^2", "e^x", "1/x"},
				reason:      "Um coeficiente angular fixo dá um único delta que funciona em todos os pontos, enquanto as outras precisam de um delta menor conforme o ponto se move.",
			},
		}
	case "calc.deriv.inverse_hyperbolic":
		a := 2 + rand.Intn(4)
		return []calcMCClaim{
			{
				q:           fmt.Sprintf("Qual é a derivada de arsinh(x/%d)?", a),
				correct:     fmt.Sprintf("1/sqrt(x^2 + %d)", a*a),
				distractors: []string{fmt.Sprintf("1/sqrt(x^2 - %d)", a*a), fmt.Sprintf("%d/sqrt(x^2 + 1)", a), fmt.Sprintf("1/(x^2 + %d)", a)},
				reason:      fmt.Sprintf("Pela regra da cadeia, a derivada é (1/%d) dividido por sqrt((x/%d)^2 + 1), que simplifica para 1/sqrt(x^2 + %d).", a, a, a*a),
			},
			{
				q:           fmt.Sprintf("Qual é a derivada de artanh(x/%d)?", a),
				correct:     fmt.Sprintf("%d/(%d - x^2)", a, a*a),
				distractors: []string{fmt.Sprintf("%d/(%d + x^2)", a, a*a), fmt.Sprintf("1/(%d - x^2)", a*a), "1/(1 + x^2)"},
				reason:      fmt.Sprintf("A derivada é (1/%d) dividido por (1 - (x/%d)^2), que é %d/(%d - x^2).", a, a, a, a*a),
			},
			{
				q:           fmt.Sprintf("Qual é a derivada de arcosh(x/%d) para x maior que %d?", a, a),
				correct:     fmt.Sprintf("1/sqrt(x^2 - %d)", a*a),
				distractors: []string{fmt.Sprintf("1/sqrt(x^2 + %d)", a*a), fmt.Sprintf("1/sqrt(%d - x^2)", a*a), fmt.Sprintf("%d/x", a)},
				reason:      fmt.Sprintf("A regra da cadeia dá (1/%d) dividido por sqrt((x/%d)^2 - 1), que é 1/sqrt(x^2 - %d).", a, a, a*a),
			},
		}
	}
	return nil
}

// otherVerdict flips a yes/no answer so a pool contains both.
func otherVerdict(answer string) string {
	if answer == "yes" {
		return "não"
	}
	return "sim"
}

// computedThinClaims adds drawn claims and guarantees that every one ships four
// distinct options. generator.MultipleChoice dedupes option text, so a
// parameter that coincides with a distractor silently shortens the question to
// three choices, which the batch test rejects.
func computedThinClaims(id string) []calcMCClaim {
	claims := computedThinClaimsRaw(id)
	for i := range claims {
		claims[i].distractors = thinDistractors(claims[i].correct, claims[i].distractors...)
	}
	return claims
}

// thinDistractors drops anything that repeats the answer or another option and
// tops the list up to three from a neutral pool.
func thinDistractors(correct string, candidates ...string) []string {
	seen := map[string]bool{correct: true}
	out := make([]string, 0, 3)
	for _, candidate := range candidates {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		out = append(out, candidate)
		if len(out) == 3 {
			return out
		}
	}
	for _, spare := range []string{"0", "-1", "1", "2", "3", "nenhuma destas"} {
		if seen[spare] {
			continue
		}
		seen[spare] = true
		out = append(out, spare)
		if len(out) == 3 {
			break
		}
	}
	return out
}
