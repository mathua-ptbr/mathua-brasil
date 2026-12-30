package calculus

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

// conceptClaim is a multiple-choice claim whose answer is short enough to be
// read as a word, a verdict or a small number.
type conceptClaim struct {
	question    string
	correct     string
	reason      string
	distractors []string
}

// conceptDistinct keeps three distractors that differ from the answer and from
// each other.
//
// generator.MultipleChoice dedupes options and stops at four letters, so one
// collision silently turns a recognition question into a three-way guess.
func conceptDistinct(correct string, candidates ...string) []string {
	out := make([]string, 0, 3)
	seen := map[string]bool{correct: true}
	for _, c := range candidates {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
		if len(out) == 3 {
			return out
		}
	}
	for _, spare := range []string{"sim", "não", "nenhuma destas", "0", "1", "2"} {
		if len(out) == 3 {
			break
		}
		if !seen[spare] {
			seen[spare] = true
			out = append(out, spare)
		}
	}
	return out
}

// conceptPickMC renders one claim of the pool as a question. A verdict claim
// keeps the two options it actually has, because padding yes/no with "none of
// these" or "0" turns a clear question into a four-way guess with two decoys
// that cannot be true.
func conceptPickMC(claims []conceptClaim) generator.Problem {
	c := claims[rand.Intn(len(claims))]
	var p generator.Problem
	if len(c.distractors) == 1 && opposite(c.correct) == c.distractors[0] {
		p = generator.MultipleChoice(c.question, c.correct, c.distractors[0])
	} else {
		p = generator.MultipleChoice(c.question, c.correct, conceptDistinct(c.correct, c.distractors...)...)
	}
	p.Explanation = c.reason
	return p
}

// opposite returns the other verdict of a yes/no claim, and an empty string for
// anything else so a numeric answer never receives a yes/no distractor.
func opposite(answer string) string {
	switch answer {
	case "yes":
		return "não"
	case "no":
		return "sim"
	}
	return ""
}

// computedConceptClaims builds claims from drawn parameters. A concept whose
// table holds four fixed sentences gives a learner the whole supply in four
// questions, which is why each of these returns three computed claims that the
// table could not state.
func computedConceptClaims(id string) []conceptClaim {
	switch id {
	case "calc.integral.riemann_criteria":
		p := 2 + rand.Intn(5)
		a := 2 + rand.Intn(6)
		b := a + 1 + rand.Intn(6)
		jumps := 2 + rand.Intn(7)
		d := 2 + rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("f(x) = x^{%d} é integrável à Riemann em [0, 1]?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("x^{%d} é contínua no intervalo fechado [0, 1], logo é integrável à Riemann.", p),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("f(x) = 1/(x - %d)^{%d} é integrável à Riemann em [%d, %d]?", a, d, a, b),
				correct:     "não",
				reason:      fmt.Sprintf("Ela é ilimitada perto de x = %d, então nenhuma soma de Riemann pode convergir.", a),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("Uma função limitada com exatamente %d descontinuidades em [0, 1] é integrável à Riemann?", jumps),
				correct:     "sim",
				reason:      fmt.Sprintf("Uma quantidade finita de descontinuidades, aqui %d, não pode impedir a integrabilidade de uma função limitada.", jumps),
				distractors: []string{"não"},
			},
		}
	case "calc.limit.little_o":
		p := 1 + rand.Intn(5)
		d := 1 + rand.Intn(3)
		c := 2 + rand.Intn(7)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("x^{%d} = o(x^{%d}) quando x → ∞?", p, p+d),
				correct:     "sim",
				reason:      fmt.Sprintf("x^{%d}/x^{%d} = 1/x^{%d} → 0, que é exatamente o que o o-pequeno exige.", p, p+d, d),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("x^{%d} = o(x^{%d}) quando x → ∞?", p+d, p),
				correct:     "não",
				reason:      fmt.Sprintf("A razão x^{%d}/x^{%d} = x^{%d} cresce sem limite, então não é limitada, muito menos tende a 0.", p+d, p, d),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("Se f = o(g) quando x → ∞, então f = O(g) quando x → ∞ para g(x) = x^{%d}?", c),
				correct:     "sim",
				reason:      "Uma razão que tende a 0 é limitada, e razão limitada é a definição de O-grande.",
				distractors: []string{"não"},
			},
		}
	case "calc.limit.weierstrass":
		p := 2 + rand.Intn(4)
		a := 1 + rand.Intn(6)
		b := a + 1 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("O teorema do valor extremo se aplica a f(x) = x^{%d} em [%d, %d]?", p, a, b),
				correct:     "sim",
				reason:      fmt.Sprintf("x^{%d} é contínua e [%d, %d] é fechado e limitado, então o máximo e o mínimo são atingidos.", p, a, b),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("O teorema do valor extremo se aplica a f(x) = 1/(x - %d) em (%d, %d]?", a, a, b),
				correct:     "não",
				reason:      fmt.Sprintf("O intervalo (%d, %d] não é fechado, e a função é ilimitada perto de %d.", a, b, a),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("O teorema do valor extremo se aplica a f(x) = |x - %d| em [%d, %d]?", a, a, b),
				correct:     "sim",
				reason:      fmt.Sprintf("|x - %d| é contínua no intervalo fechado e limitado [%d, %d], então ela atinge ambos os extremos.", a, a, b),
				distractors: []string{"não"},
			},
		}
	case "calc.seq.cauchy":
		n := 2 + rand.Intn(8)
		p := 1 + rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A sequência a_n = 1/n^{%d} é de Cauchy?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("1/n^{%d} converge para 0, e toda sequência convergente é de Cauchy.", p),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n = n^{%d} é de Cauchy?", p),
				correct:     "não",
				reason:      fmt.Sprintf("Os termos de n^{%d} se separam sem limite, então nenhuma cauda permanece dentro de um épsilon fixo.", p),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n = (%d n + 1)/n é de Cauchy?", n),
				correct:     "sim",
				reason:      fmt.Sprintf("(%d n + 1)/n tende a %d, logo converge e, portanto, é de Cauchy.", n, n),
				distractors: []string{"não"},
			},
		}
	case "calc.seq.bounded":
		n := 2 + rand.Intn(8)
		p := 1 + rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A sequência a_n = (-1)^n/%d é limitada?", n),
				correct:     "sim",
				reason:      fmt.Sprintf("Cada termo está entre -1/%d e 1/%d.", n, n),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n = n^{%d} é limitada?", p),
				correct:     "não",
				reason:      fmt.Sprintf("n^{%d} cresce sem limite, então nenhuma constante a limita.", p),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n = %d sin(n)/n é limitada?", n),
				correct:     "sim",
				reason:      fmt.Sprintf("|%d sin(n)/n| ≤ %d, então a sequência é limitada e, de fato, tende a 0.", n, n),
				distractors: []string{"não"},
			},
		}
	case "calc.series.function_series":
		p := 2 + rand.Intn(4)
		r := 1 + rand.Intn(4)
		m := 2 + rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Σ x^n/n^{%d} converge uniformemente em [-%d, %d]?", p, r, r),
				correct:     "sim",
				reason:      fmt.Sprintf("Em [-%d, %d] os termos são limitados por %d^n/n^{%d}, cuja soma converge, então o teste M se aplica.", r, r, r, p),
				distractors: []string{"não"},
			},
			{
				question:    "Σ x^n converge uniformemente em [0, 1]?",
				correct:     "não",
				reason:      "As somas parciais convergem ponto a ponto, mas o resto perto de x = 1 permanece grande, então a convergência não é uniforme.",
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("Σ 1/n^{%d} converge, como o teste M exige?", m),
				correct:     "sim",
				reason:      fmt.Sprintf("É uma p-série com expoente %d > 1, logo converge.", m),
				distractors: []string{"não"},
			},
		}
	case "calc.integral.p_test":
		p := 1 + rand.Intn(6)
		q := 1 + rand.Intn(3)
		lower := 2 + rand.Intn(7)
		verdict, because := "sim", "converges"
		if p == 1 {
			verdict, because = "não", "diverges"
		}
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A integral de x^{-%d} em [%d, ∞) converge?", p, lower),
				correct:     verdict,
				reason:      fmt.Sprintf("A p-integral converge exatamente quando o expoente é maior que 1; aqui ele é %d, então ela %s.", p, because),
				distractors: []string{opposite(verdict)},
			},
			{
				question:    fmt.Sprintf("A integral de x^{-%d} em (0, 1] converge?", q),
				correct:     "sim",
				reason:      fmt.Sprintf("No extremo 0 a integral converge quando o expoente é menor que 1; aqui ele é %d.", q),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A integral de x^{-%d} em (0, 1] converge?", q+2),
				correct:     "não",
				reason:      fmt.Sprintf("Um expoente de %d é maior que 1, e perto de 0 isso faz a integral divergir.", q+2),
				distractors: []string{"sim"},
			},
		}
	}
	return nil
}

// computedCurveSketchClaims adds curve-sketching questions whose numbers vary
// with the draw. The fixed table answers the same four questions every time.
func computedCurveSketchClaims() []conceptClaim {
	n := 2 + rand.Intn(5)
	a := 1 + rand.Intn(6)
	claims := []conceptClaim{
		{
			question: fmt.Sprintf("Onde está o ponto de inflexão de \\(f(x)=x^{3}+%dx^{2}\\)?", 3*a),
			correct:  fmt.Sprintf("-%d", a),
			distractors: conceptDistinct(fmt.Sprintf("-%d", a),
				"0", fmt.Sprintf("%d", a), fmt.Sprintf("%d", 3*a)),
			reason: fmt.Sprintf("\\(f''(x) = 6x + %d\\), que se anula em \\(x=%d\\) e troca de sinal nesse ponto.", 6*a, -a),
		},
		{
			question: fmt.Sprintf("\\(f(x)=x^{%d}\\) é crescente em \\((0, \\infty)\\)?", n),
			correct:  "sim",
			distractors: conceptDistinct("sim",
				"não"),
			reason: fmt.Sprintf("\\(f'(x) = %dx^{%d} > 0\\) para \\(x>0\\), então a função é crescente nesse intervalo.", n, n-1),
		},
		{
			question: fmt.Sprintf("\\(f(x)=1/(x-%d)\\) tem uma assíntota vertical em \\(x=%d\\)?", a, a),
			correct:  "sim",
			distractors: conceptDistinct("sim",
				"não"),
			reason: fmt.Sprintf("Quando \\(x \\to %d\\) o denominador tende a zero e os valores crescem sem limite, então \\(x=%d\\) é uma assíntota vertical.", a, a),
		},
	}
	return claims
}
