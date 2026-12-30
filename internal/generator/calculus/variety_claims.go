package calculus

// Variety claims for concepts whose generator table held only a handful of
// fixed sentences or one shape. The ratchet measures distinct question stems in
// 60 draws, so a table of five rows gives a learner the whole supply in five
// questions. Each case below draws its parameters, which makes the stem differ
// from draw to draw without changing what the concept asks.
//
// These claims are multiple choice on purpose. Some of the concepts ship as
// symbolic, and the calculus package already renders symbolic concepts as
// verdict questions, for example the Riemann integrability criteria.

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

// varietyWrap mixes computed claims with the concept's original generator. Two
// draws in three use a computed claim; the original still appears so the
// concept keeps the shape its lesson describes.
type varietyWrap struct {
	id    string
	inner generator.Generator
}

func (g *varietyWrap) Generate(ctx generator.GeneratorContext) generator.Problem {
	if claims := computedVarietyClaims(g.id); len(claims) > 0 && rand.Intn(3) != 0 {
		return conceptPickMC(claims)
	}
	return g.inner.Generate(ctx)
}

// computedVarietyClaims builds one draw's pool of claims for a thin concept.
func computedVarietyClaims(id string) []conceptClaim {
	switch id {
	case "calc.deriv.second_test":
		a := 2 + rand.Intn(6)
		b := 2 + rand.Intn(6)
		k := 1 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Para f(x)=%dx^2+%dx, o ponto crítico é um mínimo local?", a, b),
				correct:     "sim",
				reason:      fmt.Sprintf("f''(x)=%d é positivo, então a parábola tem concavidade para cima e o ponto crítico é um mínimo.", 2*a),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("Para f(x)=-%dx^2+%dx, o ponto crítico é um máximo local?", a, b),
				correct:     "sim",
				reason:      fmt.Sprintf("f''(x)=-%d é negativo, então a parábola tem concavidade para baixo e o ponto crítico é um máximo.", 2*a),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("Se f'(x0)=0 e f''(x0)=%d, o que o teste da segunda derivada identifica em x0?", k),
				correct:     "mínimo local",
				reason:      fmt.Sprintf("Uma segunda derivada positiva %d significa que o gráfico tem concavidade para cima em x0, então x0 é um mínimo local.", k),
				distractors: []string{"máximo local", "ponto de inflexão", "nenhuma destas"},
			},
			{
				question:    fmt.Sprintf("Se f'(x0)=0 e f''(x0)=-%d, o que o teste da segunda derivada identifica em x0?", k),
				correct:     "máximo local",
				reason:      fmt.Sprintf("Uma segunda derivada negativa -%d significa que o gráfico tem concavidade para baixo em x0, então x0 é um máximo local.", k),
				distractors: []string{"mínimo local", "ponto de inflexão", "nenhuma destas"},
			},
			{
				question:    "Se f'(x0)=0 e f''(x0)=0, o teste da segunda derivada decide o tipo de ponto crítico?",
				correct:     "não",
				reason:      "Uma segunda derivada nula deixa o teste inconclusivo, então outro método é necessário.",
				distractors: []string{"sim"},
			},
		}
	case "calc.limit.big_o":
		p := 1 + rand.Intn(5)
		d := 1 + rand.Intn(4)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("x^{%d} = O(x^{%d}) quando x → ∞?", p, p+d),
				correct:     "sim",
				reason:      fmt.Sprintf("x^{%d}/x^{%d} = 1/x^{%d}, que é limitado, então a potência menor é big-O da maior.", p, p+d, d),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("x^{%d} = O(x^{%d}) quando x → ∞?", p+d, p),
				correct:     "não",
				reason:      fmt.Sprintf("x^{%d}/x^{%d} = x^{%d} cresce sem limite, então não pode ser limitado por uma constante.", p+d, p, d),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("%dx^{%d}+x^{%d} = O(x^{%d}) quando x → ∞?", p, p, p+d, p+d),
				correct:     "sim",
				reason:      fmt.Sprintf("Ambos os termos são limitados por um múltiplo de x^{%d}, então a soma é O(x^{%d}).", p+d, p+d),
				distractors: []string{"não"},
			},
			{
				question:    "sin(x) = O(1) quando x → ∞?",
				correct:     "sim",
				reason:      "A função seno permanece entre -1 e 1, então uma constante a limita.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("x^{%d} = O(1) quando x → ∞?", p),
				correct:     "não",
				reason:      fmt.Sprintf("x^{%d} cresce sem limite, então nenhuma constante a limita.", p),
				distractors: []string{"sim"},
			},
		}
	case "calc.limit.uniform_continuity":
		p := 2 + rand.Intn(4)
		a := 1 + rand.Intn(5)
		b := a + 1 + rand.Intn(5)
		k := 2 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("f(x)=x^{%d} é uniformemente contínua em [%d, %d]?", p, a, b),
				correct:     "sim",
				reason:      fmt.Sprintf("x^{%d} é contínua no intervalo fechado e limitado [%d, %d], e continuidade em um conjunto compacto é uniforme.", p, a, b),
				distractors: []string{"não"},
			},
			{
				question:    "f(x)=x^2 é uniformemente contínua em [0, ∞)?",
				correct:     "não",
				reason:      "A diferença entre x^2 e (x+δ)^2 cresce com x, então um único δ não serve para todos os pontos.",
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("f(x)=1/(x-%d) é uniformemente contínua em (%d, %d]?", a, a, b),
				correct:     "não",
				reason:      fmt.Sprintf("A função é ilimitada perto de x=%d, então não pode ser uniformemente contínua ali.", a),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("f(x)=sin(%dx) é uniformemente contínua na reta real?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("Sua derivada %d cos(%dx) é limitada, então a função é Lipschitz e, portanto, uniformemente contínua.", k, k),
				distractors: []string{"não"},
			},
			{
				question:    "f(x)=x é uniformemente contínua na reta real?",
				correct:     "sim",
				reason:      "A função identidade é Lipschitz com constante 1, então δ=ε funciona em todo lugar.",
				distractors: []string{"não"},
			},
		}
	case "calc.seq.function_sequences":
		k := 2 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A sequência f_n(x)=x^n converge uniformemente em [0, 1/%d]?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("Em [0, 1/%d] o supremo de x^n é 1/%d^n, que tende a 0.", k, k),
				distractors: []string{"não"},
			},
			{
				question:    "A sequência f_n(x)=x^n converge uniformemente em [0, 1]?",
				correct:     "não",
				reason:      "O limite pontual salta em x=1, e o supremo do resto permanece 1.",
				distractors: []string{"sim"},
			},
			{
				question:    "A sequência f_n(x)=x/n converge uniformemente em [0, 1]?",
				correct:     "sim",
				reason:      "O supremo de |x/n| é 1/n, que tende a 0.",
				distractors: []string{"não"},
			},
			{
				question:    "A sequência f_n(x)=n x e^{-n x} converge uniformemente em [0, 1]?",
				correct:     "não",
				reason:      "O máximo é 1/e em x=1/n, então o supremo não tende a 0.",
				distractors: []string{"sim"},
			},
			{
				question:    "A sequência f_n(x)=x^n converge pontualmente em [0, 1]?",
				correct:     "sim",
				reason:      "Para cada x fixado em [0, 1), x^n tende a 0, e em x=1 permanece 1.",
				distractors: []string{"não"},
			},
		}
	case "calc.seq.monotone":
		k := 2 + rand.Intn(8)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A sequência a_n=n/(n+%d) é crescente?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("a_{n+1}-a_n = %d/((n+1+%d)(n+%d)) é positivo.", k, k, k),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n=%d/n é decrescente?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("Cada termo %d/n é maior que %d/(n+1).", k, k),
				distractors: []string{"não"},
			},
			{
				question:    "A sequência a_n=(-1)^n/n é monótona?",
				correct:     "não",
				reason:      "O sinal alterna, então a sequência sobe e desce em vez de seguir em uma única direção.",
				distractors: []string{"sim"},
			},
			{
				question:    "Toda sequência monótona limitada é convergente?",
				correct:     "sim",
				reason:      "O teorema da convergência monótona garante um limite para uma sequência monótona limitada.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n=(n+%d)/n é decrescente?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("(n+%d)/n = 1+%d/n, e %d/n decresce com n.", k, k, k),
				distractors: []string{"não"},
			},
		}
	case "calc.series.cauchy_criterion":
		p := 2 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Σ 1/n^{%d} satisfaz o critério de Cauchy?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("É uma p-série com expoente %d > 1, então suas somas parciais finais tendem a 0.", p),
				distractors: []string{"não"},
			},
			{
				question:    "Σ 1/n satisfaz o critério de Cauchy?",
				correct:     "não",
				reason:      "A série harmônica diverge, então suas somas parciais finais não tendem a 0.",
				distractors: []string{"sim"},
			},
			{
				question:    "Uma série converge exatamente quando suas somas parciais finais tendem a zero?",
				correct:     "sim",
				reason:      "Esse é o critério de Cauchy para séries, e é equivalente à convergência nos números reais.",
				distractors: []string{"não"},
			},
			{
				question:    "Σ (-1)^n/n converge?",
				correct:     "sim",
				reason:      "É a série harmônica alternada, que converge pelo teste das séries alternadas.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("Σ 1/(n^{%d}+1) satisfaz o critério de Cauchy?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("Os termos são limitados por 1/n^{%d}, cuja série converge, então o teste da comparação garante a convergência.", p),
				distractors: []string{"não"},
			},
		}
	case "calc.series.fourier":
		p := 1 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    "A série de Fourier de uma função ímpar é uma série de senos?",
				correct:     "sim",
				reason:      "Todos os coeficientes de cosseno se anulam para uma função ímpar, então restam apenas os termos em seno.",
				distractors: []string{"não"},
			},
			{
				question:    "A série de Fourier de uma função par é uma série de cossenos?",
				correct:     "sim",
				reason:      "Todos os coeficientes de seno se anulam para uma função par, então restam apenas os termos em cosseno.",
				distractors: []string{"não"},
			},
			{
				question:    "Os coeficientes de cosseno de uma função ímpar são nulos?",
				correct:     "sim",
				reason:      "Uma função ímpar multiplicada por um cosseno é ímpar, e sua integral em um intervalo simétrico é nula.",
				distractors: []string{"não"},
			},
			{
				question:    "Os coeficientes de seno de uma função par são nulos?",
				correct:     "sim",
				reason:      "Uma função par multiplicada por um seno é ímpar, e sua integral em um intervalo simétrico é nula.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A série de Fourier de f(x)=x^{%d} em (-π, π) contém termos em seno?", 2*p),
				correct:     "não",
				reason:      fmt.Sprintf("x^{%d} é par, então todo coeficiente de seno se anula.", 2*p),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("A série de Fourier de f(x)=x^{%d} em (-π, π) contém termos em cosseno?", 2*p+1),
				correct:     "não",
				reason:      fmt.Sprintf("x^{%d} é ímpar, então todo coeficiente de cosseno se anula.", 2*p+1),
				distractors: []string{"sim"},
			},
		}
	case "calc.series.power":
		p := 1 + rand.Intn(5)
		a := 1 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Qual é o raio de convergência de Σ x^n/n^{%d}?", p),
				correct:     "1",
				reason:      fmt.Sprintf("O teste da razão fornece |x|, então a série converge para |x|<1 independentemente do expoente %d.", p),
				distractors: []string{"0", "2", "infinito"},
			},
			{
				question:    fmt.Sprintf("Qual é o raio de convergência de Σ (x-%d)^n/n?", a),
				correct:     "1",
				reason:      fmt.Sprintf("A translação para x-%d não altera o limite da razão, que é 1.", a),
				distractors: []string{"0", "2", "infinito"},
			},
			{
				question:    "Qual é o raio de convergência de Σ n! x^n?",
				correct:     "0",
				reason:      "A razão é (n+1)|x|, que excede 1 para todo x não nulo, então apenas x=0 converge.",
				distractors: []string{"1", "2", "infinito"},
			},
			{
				question:    "Qual é o raio de convergência de Σ x^n/n!?",
				correct:     "infinito",
				reason:      "A razão é |x|/(n+1), que tende a 0 para todo x, então a série converge em toda parte.",
				distractors: []string{"0", "1", "2"},
			},
			{
				question:    "Qual é o raio de convergência de Σ (x/2)^n?",
				correct:     "2",
				reason:      "A razão é |x|/2, que é menor que 1 exatamente quando |x|<2.",
				distractors: []string{"0", "1", "infinito"},
			},
		}
	case "calc.series.ratio_test":
		r := 1 + rand.Intn(9)
		p := 1 + rand.Intn(4)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Se lim |a_{n+1}/a_n| = %d/10 < 1, Σ a_n converge?", r),
				correct:     "sim",
				reason:      fmt.Sprintf("Um limite da razão de %d/10 é menor que 1, que é exatamente o caso de convergência do teste da razão.", r),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("Se lim |a_{n+1}/a_n| = %d/10 > 1, Σ a_n converge?", 10+r),
				correct:     "não",
				reason:      fmt.Sprintf("Um limite da razão de %d/10 excede 1, então os termos crescem e a série diverge.", 10+r),
				distractors: []string{"sim"},
			},
			{
				question:    "Se lim |a_{n+1}/a_n| = 1, o teste da razão é conclusivo?",
				correct:     "não",
				reason:      "Um limite da razão de 1 é o caso inconclusivo; a série pode convergir ou divergir.",
				distractors: []string{"sim"},
			},
			{
				question:    "Σ n!/n^n converge pelo teste da razão?",
				correct:     "sim",
				reason:      "A razão tende a 1/e, que é menor que 1, então a série converge.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("Σ n^{%d} passa no teste da razão?", p),
				correct:     "não",
				reason:      "A razão tende a 1, que é o caso inconclusivo, então o teste da razão não dá resposta.",
				distractors: []string{"sim"},
			},
		}
	case "calc.series.taylor":
		n := 2 + rand.Intn(5)
		k := 1 + rand.Intn(3)
		nFact := calcFact(n)
		kFact := calcFact(2*k + 1)
		sign := ""
		otherSign := "-"
		if k%2 == 1 {
			sign = "-"
			otherSign = ""
		}
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Qual é o coeficiente de x^{%d} na série de Taylor de e^x em 0?", n),
				correct:     fmt.Sprintf("1/%d", nFact),
				reason:      fmt.Sprintf("O coeficiente é 1/n! com n=%d, que é 1/%d.", n, nFact),
				distractors: []string{fmt.Sprintf("1/%d", n+1), fmt.Sprintf("1/%d", n+2), fmt.Sprintf("%d", n)},
			},
			{
				question:    fmt.Sprintf("Qual é o coeficiente de x^{%d} na série de Taylor de sin(x) em 0?", 2*k+1),
				correct:     fmt.Sprintf("%s1/%d", sign, kFact),
				reason:      fmt.Sprintf("O coeficiente é (-1)^k/(2k+1)! com k=%d, que é %s1/%d.", k, sign, kFact),
				distractors: []string{fmt.Sprintf("%s1/%d", otherSign, kFact), "1", fmt.Sprintf("1/%d", 2*k+1)},
			},
			{
				question:    "Qual é a série de Taylor de 1/(1-x) em 0?",
				correct:     "soma x^n",
				reason:      "A série geométrica 1+x+x^2+... é igual a 1/(1-x) para |x|<1.",
				distractors: []string{"soma x^n/n!", "soma (-1)^n x^n", "soma x^n/n"},
			},
			{
				question:    "Qual é o termo constante da série de Taylor de cos(x) em 0?",
				correct:     "1",
				reason:      "cos(0)=1, então o termo constante é 1.",
				distractors: []string{"0", "-1", "1/2"},
			},
			{
				question:    "Qual é o coeficiente de x^2 na série de Taylor de cos(x) em 0?",
				correct:     "-1/2",
				reason:      "O coeficiente de x^2 é -1/2!, que é -1/2.",
				distractors: []string{"1/2", "-1", "1"},
			},
		}
	case "calc.limit.indeterminate":
		forms := []struct {
			form    string
			verdict string
			reason  string
		}{
			{"0/0", "sim", "Tanto o numerador quanto o denominador tendem a zero, então o quociente pode se aproximar de valores diferentes ao longo de caminhos diferentes."},
			{"∞/∞", "sim", "Ambas as partes crescem sem limite, e sua razão depende das taxas relativas."},
			{"0·∞", "sim", "Um fator diminui enquanto o outro cresce, e o produto pode se aproximar de qualquer valor."},
			{"∞-∞", "sim", "Os dois termos grandes podem se cancelar em graus diferentes, então a diferença não é determinada."},
			{"0^0", "sim", "A base e o expoente competem, e o limite depende de como cada um se aproxima de seu alvo."},
			{"1^∞", "sim", "A base se aproxima de um enquanto o expoente cresce, então o resultado depende das taxas."},
			{"∞+∞", "não", "Ambos os termos crescem sem limite, então sua soma também cresce sem limite."},
			{"0/1", "não", "O denominador tende a 1, então o quociente tende a 0."},
		}
		f := forms[rand.Intn(len(forms))]
		return []conceptClaim{
			{
				question:    fmt.Sprintf("%s é uma forma indeterminada?", f.form),
				correct:     f.verdict,
				reason:      f.reason,
				distractors: []string{opposite(f.verdict)},
			},
		}
	case "calc.multi.lagrange_two":
		s := 2 * (2 + rand.Intn(6))
		r := 1 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Maximize x+y sujeito a x^2+y^2=%d. Qual é o máximo?", r*r),
				correct:     fmt.Sprintf("%d√2", r),
				reason:      fmt.Sprintf("Lagrange fornece x=y=±%d/√2, então x+y atinge %d√2.", r, r),
				distractors: []string{fmt.Sprintf("%d", 2*r), fmt.Sprintf("%d", r), fmt.Sprintf("%d/2", r)},
			},
			{
				question:    fmt.Sprintf("Minimize x^2+y^2 sujeito a x+y=%d. Qual é o mínimo?", s),
				correct:     fmt.Sprintf("%d", s*s/2),
				reason:      fmt.Sprintf("O ponto mais próximo é x=y=%d, então x^2+y^2 = %d.", s/2, s*s/2),
				distractors: []string{fmt.Sprintf("%d", s*s), fmt.Sprintf("%d", s*s/4), fmt.Sprintf("%d", s)},
			},
			{
				question:    fmt.Sprintf("Maximize xy sujeito a x+y=%d. Qual é o máximo?", s),
				correct:     fmt.Sprintf("%d", s*s/4),
				reason:      fmt.Sprintf("O produto é maior em x=y=%d, resultando em %d.", s/2, s*s/4),
				distractors: []string{fmt.Sprintf("%d", s*s/2), fmt.Sprintf("%d", s), fmt.Sprintf("%d", s*s)},
			},
			{
				question:    "Maximize x+y sujeito a x^2+y^2=2. Qual é o máximo?",
				correct:     "2",
				reason:      "O máximo é √2·√2 = 2, atingido em x=y=1.",
				distractors: []string{"1", "√2", "4"},
			},
		}
	case "calc.seq.convergence":
		k := 2 + rand.Intn(8)
		p := 1 + rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("A sequência a_n=n/(n+%d) converge?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("Dividindo por n, obtém-se 1/(1+%d/n), que tende a 1.", k),
				distractors: []string{"não"},
			},
			{
				question:    "A sequência a_n=(-1)^n converge?",
				correct:     "não",
				reason:      "Os termos alternam entre 1 e -1, então não há um único limite.",
				distractors: []string{"sim"},
			},
			{
				question:    "A sequência a_n=(1+1/n)^n converge?",
				correct:     "sim",
				reason:      "Ela converge para e, a base do logaritmo natural.",
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n=n^{%d} converge?", p),
				correct:     "não",
				reason:      fmt.Sprintf("n^{%d} cresce sem limite, então a sequência diverge.", p),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("A sequência a_n=%d/n converge?", k),
				correct:     "sim",
				reason:      fmt.Sprintf("%d/n tende a 0 conforme n cresce.", k),
				distractors: []string{"não"},
			},
		}
	case "calc.integral.reduction":
		n := 2 + rand.Intn(5)
		m := 3 + rand.Intn(4)
		return []conceptClaim{
			{
				question: fmt.Sprintf("Qual fórmula de redução está correta para ∫x^%d e^x dx?", n),
				correct:  fmt.Sprintf("x^%d e^x - %d∫x^%d e^x dx", n, n, n-1),
				reason:   "Integre por partes com u=x^n e dv=e^x dx.",
				distractors: []string{
					fmt.Sprintf("x^%d e^x + %d∫x^%d e^x dx", n, n, n-1),
					fmt.Sprintf("%d x^%d e^x - ∫x^%d e^x dx", n, n, n-1),
					fmt.Sprintf("x^%d e^x - ∫x^%d e^x dx", n, n),
				},
			},
			{
				question: fmt.Sprintf("Qual fórmula de redução está correta para ∫(ln x)^%d dx?", n),
				correct:  fmt.Sprintf("x(ln x)^%d - %d∫(ln x)^%d dx", n, n, n-1),
				reason:   "Integre por partes com u=(ln x)^n e dv=dx.",
				distractors: []string{
					fmt.Sprintf("x(ln x)^%d + %d∫(ln x)^%d dx", n, n, n-1),
					fmt.Sprintf("(ln x)^%d/(%d)", n+1, n+1),
					fmt.Sprintf("x(ln x)^%d - %d∫(ln x)^%d dx", n-1, n, n),
				},
			},
			{
				question: fmt.Sprintf("Para n=%d, qual fórmula de redução está correta para ∫sin^n x dx?", m),
				correct:  fmt.Sprintf("-(1/%d)sin^%d x cos x + (%d/%d)∫sin^%d x dx", m, m-1, m-1, m, m-2),
				reason:   "Reescreva sin^n x como sin^(n-1)x sin x e integre por partes.",
				distractors: []string{
					fmt.Sprintf("(1/%d)sin^%d x cos x + (%d/%d)∫sin^%d x dx", m, m-1, m-1, m, m-2),
					fmt.Sprintf("-(1/%d)sin^%d x cos x - (%d/%d)∫sin^%d x dx", m, m-1, m-1, m, m-2),
					fmt.Sprintf("-(1/%d)sin^%d x cos x + (%d/%d)∫sin^%d x dx", m, m, m-1, m, m),
				},
			},
			{
				question: fmt.Sprintf("Para n=%d, qual fórmula de redução está correta para ∫cos^n x dx?", m),
				correct:  fmt.Sprintf("(1/%d)cos^%d x sin x + (%d/%d)∫cos^%d x dx", m, m-1, m-1, m, m-2),
				reason:   "Reescreva cos^n x como cos^(n-1)x cos x e integre por partes.",
				distractors: []string{
					fmt.Sprintf("-(1/%d)cos^%d x sin x + (%d/%d)∫cos^%d x dx", m, m-1, m-1, m, m-2),
					fmt.Sprintf("(1/%d)cos^%d x sin x - (%d/%d)∫cos^%d x dx", m, m-1, m-1, m, m-2),
					fmt.Sprintf("(1/%d)cos^%d x sin x + (%d/%d)∫cos^%d x dx", m, m, m-1, m, m),
				},
			},
			{
				question: fmt.Sprintf("Para n=%d, qual fórmula de redução está correta para ∫sec^n x dx?", m),
				correct:  fmt.Sprintf("(1/%d)sec^%d x tan x + (%d/%d)∫sec^%d x dx", m-1, m-2, m-2, m-1, m-2),
				reason:   "Separe sec^2 x e integre por partes.",
				distractors: []string{
					fmt.Sprintf("(1/%d)sec^%d x tan x + (%d/%d)∫sec^%d x dx", m-1, m-2, m-1, m-1, m-2),
					fmt.Sprintf("(1/%d)sec^%d x tan x + (%d/%d)∫sec^%d x dx", m, m-1, m-1, m, m-2),
					fmt.Sprintf("(1/%d)sec^%d x tan x + (%d/%d)∫sec^%d x dx", m-1, m-1, m-2, m-1, m-2),
				},
			},
		}
	case "calc.integral.strategy":
		a := 2 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    "Qual método é melhor para ∫x e^(x^2) dx?",
				correct:     "substitution",
				reason:      "Faça u=x^2, então du=2x dx.",
				distractors: []string{"integração por partes", "frações parciais", "substituição trigonométrica"},
			},
			{
				question:    fmt.Sprintf("Qual método é melhor para ∫1/(x^2+%d) dx?", a),
				correct:     "substituição trigonométrica",
				reason:      "Faça x=a tan θ para usar 1+tan^2 θ=sec^2 θ.",
				distractors: []string{"substitution", "frações parciais", "integração por partes"},
			},
			{
				question:    "Qual método é melhor para ∫x^2/(x+1) dx?",
				correct:     "divisão de polinômios",
				reason:      "Divida x^2 por x+1 primeiro, depois integre o quociente e o resto.",
				distractors: []string{"frações parciais", "substitution", "integração por partes"},
			},
			{
				question:    fmt.Sprintf("Qual método é melhor para ∫1/(x^2-%d) dx?", a),
				correct:     "frações parciais",
				reason:      "Fatore x^2-a^2 e separe em dois denominadores lineares.",
				distractors: []string{"substituição trigonométrica", "substitution", "integração por partes"},
			},
			{
				question:    "Qual método é melhor para ∫x ln x dx?",
				correct:     "integração por partes",
				reason:      "Tome u=ln x e dv=x dx.",
				distractors: []string{"substitution", "frações parciais", "substituição trigonométrica"},
			},
			{
				question:    "Qual método é melhor para ∫sin^3 x cos^2 x dx?",
				correct:     "identidade pitagórica",
				reason:      "Reescreva sin^3 x como sin x(1-cos^2 x) e substitua u=cos x.",
				distractors: []string{"integração por partes", "frações parciais", "substituição trigonométrica"},
			},
		}
	case "calc.integral.trig_integrals":
		m := 3 + 2*rand.Intn(2)
		nEven := 2 + 2*rand.Intn(3)
		nOdd := 3 + 2*rand.Intn(2)
		mEven := 2 + 2*rand.Intn(3)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Para ∫sin^%d x cos^%d x dx, qual substituição funciona?", m, nEven),
				correct:     "u=cos x",
				reason:      "A potência do seno é ímpar, então guarde um sin x para o du.",
				distractors: []string{"u=sin x", "identidades do arco metade", "integração por partes"},
			},
			{
				question:    fmt.Sprintf("Para ∫sin^%d x cos^%d x dx, qual substituição funciona?", mEven, nOdd),
				correct:     "u=sin x",
				reason:      "A potência do cosseno é ímpar, então guarde um cos x para o du.",
				distractors: []string{"u=cos x", "identidades do arco metade", "integração por partes"},
			},
			{
				question:    fmt.Sprintf("Para ∫sin^%d x cos^%d x dx, qual abordagem funciona?", mEven, nEven),
				correct:     "identidades do arco metade",
				reason:      "Ambas as potências são pares, então reduza o grau com sin^2 x=(1-cos 2x)/2.",
				distractors: []string{"u=sin x", "u=cos x", "integração por partes"},
			},
			{
				question:    fmt.Sprintf("Para ∫sin^%d x dx com n ímpar, qual é o primeiro passo?", m),
				correct:     "guarde um sin x e substitua u=cos x",
				reason:      "Então sin^2 x se torna 1-u^2.",
				distractors: []string{"guarde um cos x e substitua u=sin x", "use uma identidade do arco metade", "integre por partes"},
			},
			{
				question:    fmt.Sprintf("Para ∫cos^%d x dx com n par, qual é o primeiro passo?", nEven),
				correct:     "use uma identidade do arco metade",
				reason:      "cos^2 x=(1+cos 2x)/2 reduz a potência.",
				distractors: []string{"substitua u=sin x", "substitua u=cos x", "integre por partes"},
			},
		}
	case "calc.deriv.implicit_second":
		r := 2 + rand.Intn(6)
		k := 2 + rand.Intn(8)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Se x^2+y^2=%d, qual é y''?", r),
				correct:     fmt.Sprintf("-%d/y^3", r),
				reason:      "Derive implicitamente duas vezes e use x^2+y^2=r^2.",
				distractors: []string{fmt.Sprintf("-%d/y^2", r), fmt.Sprintf("%d/y^3", r), "-2x/y^3"},
			},
			{
				question:    fmt.Sprintf("Se x^2-y^2=%d, qual é y''?", r),
				correct:     fmt.Sprintf("-%d/y^3", r),
				reason:      "Derive duas vezes e use x^2-y^2=r^2.",
				distractors: []string{fmt.Sprintf("-%d/y^2", r), fmt.Sprintf("%d/y^3", r), "2x/y^3"},
			},
			{
				question:    fmt.Sprintf("Se xy=%d, qual é y''?", k),
				correct:     fmt.Sprintf("2*%d/x^3", k),
				reason:      "De y=k/x, derive duas vezes.",
				distractors: []string{fmt.Sprintf("-2*%d/x^3", k), fmt.Sprintf("%d/x^3", k), fmt.Sprintf("2*%d/x^2", k)},
			},
			{
				question:    fmt.Sprintf("Se x^2+y^2=%d, qual é y' em (0,%d)?", r, r),
				correct:     "0",
				reason:      "No topo do círculo a reta tangente é horizontal.",
				distractors: []string{"1", "-1", "indefinido"},
			},
			{
				question:    fmt.Sprintf("Se xy=%d, qual é y' em x=1?", k),
				correct:     fmt.Sprintf("-%d", k),
				reason:      "y=k/x, então y'=-k/x^2 e em x=1 é -k.",
				distractors: []string{fmt.Sprintf("%d", k), "0", fmt.Sprintf("-%d", k*k)},
			},
		}
	case "calc.integral.convergence":
		p := 2 + rand.Intn(4)
		q := 2 + rand.Intn(3)
		a := 2 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("∫_1^∞ 1/x^%d dx converge?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("p=%d é maior que 1, então a p-integral converge.", p),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("∫_0^1 1/x^%d dx converge?", q),
				correct:     "não",
				reason:      fmt.Sprintf("Para o intervalo (0,1], a convergência exige p<1, e p=%d.", q),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("∫_1^∞ e^(-%d x) dx converge?", a),
				correct:     "sim",
				reason:      fmt.Sprintf("A integral é igual a 1/%d, um valor finito.", a),
				distractors: []string{"não"},
			},
			{
				question:    fmt.Sprintf("∫_0^1 1/(1-x)^%d dx converge?", q),
				correct:     "não",
				reason:      fmt.Sprintf("A singularidade em x=1 se comporta como 1/t^%d com p=%d, então diverge.", q, q),
				distractors: []string{"sim"},
			},
			{
				question:    fmt.Sprintf("∫_2^∞ 1/(x(ln x)^%d) dx converge?", p),
				correct:     "sim",
				reason:      fmt.Sprintf("A substituição u=ln x dá uma p-integral com p=%d>1.", p),
				distractors: []string{"não"},
			},
		}
	case "calc.limit.continuity":
		a := 2 + rand.Intn(6)
		a2 := a * a
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Que tipo de descontinuidade f(x)=(x^2-%d)/(x-%d) tem em x=%d?", a2, a, a),
				correct:     "removable",
				reason:      "O fator x-a se cancela, deixando um buraco em x=a.",
				distractors: []string{"jump", "infinite", "continuous"},
			},
			{
				question:    fmt.Sprintf("Que tipo de descontinuidade f(x)=1/(x-%d) tem em x=%d?", a, a),
				correct:     "infinite",
				reason:      "O denominador tende a zero enquanto o numerador permanece 1.",
				distractors: []string{"removable", "jump", "continuous"},
			},
			{
				question:    fmt.Sprintf("Que tipo de descontinuidade f(x)=|x-%d|/(x-%d) tem em x=%d?", a, a, a),
				correct:     "jump",
				reason:      "Os limites laterais são -1 e 1.",
				distractors: []string{"removable", "infinite", "continuous"},
			},
			{
				question:    fmt.Sprintf("Que tipo de descontinuidade f(x)=1/(x-%d)^2 tem em x=%d?", a, a),
				correct:     "infinite",
				reason:      "A função cresce sem limite em ambos os lados.",
				distractors: []string{"removable", "jump", "continuous"},
			},
			{
				question:    fmt.Sprintf("Onde f(x)=x^2+%d é contínua?", a),
				correct:     "everywhere",
				reason:      "Todo polinômio é contínuo na reta real.",
				distractors: []string{fmt.Sprintf("somente em x=%d", a), "nowhere", "somente em x=0"},
			},
		}
	case "calc.series.root_test":
		k := 2 + rand.Intn(5)
		a := 1 + rand.Intn(4)
		b := 2 + rand.Intn(4)
		if a == b {
			b++
		}
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Aplique o teste da raiz a ∑(n/(%d n+1))^n. Qual é L?", k),
				correct:     fmt.Sprintf("1/%d", k),
				reason:      "A raiz n-ésima tende a 1/k, que é menor que 1.",
				distractors: []string{"1", fmt.Sprintf("%d", k), "0"},
			},
			{
				question:    "Aplique o teste da raiz a ∑(n/(n+1))^(n^2). Qual é L?",
				correct:     "1/e",
				reason:      "A raiz n-ésima é (n/(n+1))^n, que tende a 1/e.",
				distractors: []string{"1", "e", "0"},
			},
			{
				question:    "Aplique o teste da raiz a ∑(1/n)^n. Qual é L?",
				correct:     "0",
				reason:      "A raiz n-ésima é 1/n, que tende a 0.",
				distractors: []string{"1", "e", "infinite"},
			},
			{
				question:    fmt.Sprintf("Aplique o teste da raiz a ∑(%d n/(%d n+1))^n. Qual é L?", a, b),
				correct:     fmt.Sprintf("%d/%d", a, b),
				reason:      "A raiz n-ésima tende a a/b, a razão dos coeficientes líderes.",
				distractors: []string{"1", fmt.Sprintf("%d/%d", b, a), "0"},
			},
			{
				question:    "Se o teste da raiz dá L=1, o que você pode concluir?",
				correct:     "o teste é inconclusivo",
				reason:      "O teste da raiz só decide a convergência quando L não é 1.",
				distractors: []string{"a série converge", "a série diverge", "a série tem soma 1"},
			},
		}
	case "calc.integral.irrational":
		a := 2 + rand.Intn(6)
		a2 := a * a
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Qual é ∫dx/sqrt(%d-x^2)?", a2),
				correct:     fmt.Sprintf("arcsen(x/%d)+C", a),
				reason:      "Esta é a forma padrão do arco seno com a=%d.",
				distractors: []string{fmt.Sprintf("arcsen(x/%d)+C", a2), fmt.Sprintf("arctan(x/%d)+C", a), fmt.Sprintf("(1/%d)arcsin(x/%d)+C", a, a)},
			},
			{
				question:    fmt.Sprintf("Qual é ∫dx/(x^2+%d)?", a2),
				correct:     fmt.Sprintf("(1/%d)arctg(x/%d)+C", a, a),
				reason:      "Fatore a^2 e use a forma do arco tangente.",
				distractors: []string{fmt.Sprintf("arctan(x/%d)+C", a), fmt.Sprintf("(1/%d)arctg(x/%d)+C", a, a2), fmt.Sprintf("(1/%d)arcsin(x/%d)+C", a, a)},
			},
			{
				question:    fmt.Sprintf("Qual é ∫dx/sqrt(x^2+%d)?", a2),
				correct:     fmt.Sprintf("ln|x+sqrt(x^2+%d)|+C", a2),
				reason:      "Esta é a forma logarítmica padrão.",
				distractors: []string{fmt.Sprintf("ln|x+sqrt(x^2+%d)|+C", a), fmt.Sprintf("arcsen(x/%d)+C", a), fmt.Sprintf("(1/%d)ln|x+sqrt(x^2+%d)|+C", a, a2)},
			},
			{
				question: fmt.Sprintf("Qual é ∫sqrt(%d-x^2) dx?", a2),
				correct:  fmt.Sprintf("(x/2)sqrt(%d-x^2)+(%d/2)arcsin(x/%d)+C", a2, a2, a),
				reason:   "Use x=a sin θ e a identidade do arco duplo.",
				distractors: []string{
					fmt.Sprintf("(x/2)sqrt(%d-x^2)+(%d/2)arcsin(x/%d)+C", a2, a, a),
					fmt.Sprintf("(x/2)sqrt(%d-x^2)+(%d/2)arctan(x/%d)+C", a2, a2, a),
					fmt.Sprintf("x sqrt(%d-x^2)+%d arcsin(x/%d)+C", a2, a, a),
				},
			},
			{
				question:    fmt.Sprintf("Qual é ∫dx/(x sqrt(x^2-%d))?", a2),
				correct:     fmt.Sprintf("(1/%d)arcsec(x/%d)+C", a, a),
				reason:      "Use x=a sec θ, então sqrt(x^2-a^2)=a tan θ.",
				distractors: []string{fmt.Sprintf("arcsec(x/%d)+C", a), fmt.Sprintf("(1/%d)arcsin(x/%d)+C", a, a), fmt.Sprintf("(1/%d)arctg(x/%d)+C", a, a)},
			},
		}
	case "calc.series.absolute":
		p := 2 + rand.Intn(3)
		k := 2 + rand.Intn(6)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("∑(-1)^n/n^%d converge absolutamente, condicionalmente ou diverge?", p),
				correct:     "absolutely",
				reason:      fmt.Sprintf("A série dos valores absolutos é uma p-série com p=%d>1.", p),
				distractors: []string{"conditionally", "diverges"},
			},
			{
				question:    "∑(-1)^n/n converge absolutamente, condicionalmente ou diverge?",
				correct:     "conditionally",
				reason:      "Ela converge pelo teste das séries alternadas, mas a série harmônica diverge.",
				distractors: []string{"absolutely", "diverges"},
			},
			{
				question:    "∑(-1)^n/n^2 converge absolutamente, condicionalmente ou diverge?",
				correct:     "absolutely",
				reason:      "A série dos valores absolutos é a p-série convergente com p=2.",
				distractors: []string{"conditionally", "diverges"},
			},
			{
				question:    "∑(-1)^n/sqrt(n) converge absolutamente, condicionalmente ou diverge?",
				correct:     "conditionally",
				reason:      "A série alternada converge, mas a p-série com p=1/2 diverge.",
				distractors: []string{"absolutely", "diverges"},
			},
			{
				question:    fmt.Sprintf("∑(-1)^n/(n^2+%d) converge absolutamente, condicionalmente ou diverge?", k),
				correct:     "absolutely",
				reason:      "A série dos valores absolutos é comparável a 1/n^2.",
				distractors: []string{"conditionally", "diverges"},
			},
		}
	case "calc.limit.numeric":
		a := 2 + rand.Intn(5)
		k := 2 + rand.Intn(5)
		c := 2 + rand.Intn(4)
		m := 2 + rand.Intn(4)
		num := c * m
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Qual é lim_{x→%d} (x^2-%d)/(x-%d)?", a, a*a, a),
				correct:     fmt.Sprintf("%d", 2*a),
				reason:      "Fatore o numerador como (x-a)(x+a) e cancele x-a.",
				distractors: []string{fmt.Sprintf("%d", a), fmt.Sprintf("%d", a*a), "0"},
			},
			{
				question:    fmt.Sprintf("Qual é lim_{x→%d} (x^3-%d)/(x-%d)?", a, a*a*a, a),
				correct:     fmt.Sprintf("%d", 3*a*a),
				reason:      "Fatore x^3-a^3 e cancele x-a.",
				distractors: []string{fmt.Sprintf("%d", a*a), fmt.Sprintf("%d", a*a*a), "0"},
			},
			{
				question:    fmt.Sprintf("Qual é lim_{x→0} sin(%d x)/x?", k),
				correct:     fmt.Sprintf("%d", k),
				reason:      "Use sin(kx)/x = k·sin(kx)/(kx) e o limite fundamental.",
				distractors: []string{"1", fmt.Sprintf("%d", k*k), "0"},
			},
			{
				question:    fmt.Sprintf("Qual é lim_{x→0} (e^(%d x)-1)/x?", k),
				correct:     fmt.Sprintf("%d", k),
				reason:      "Esta é a derivada de e^(kx) em x=0.",
				distractors: []string{"1", "0", fmt.Sprintf("%d", k*k)},
			},
			{
				question:    fmt.Sprintf("Qual é lim_{x→∞} (%d x^2+3)/(%d x^2+1)?", num, c),
				correct:     fmt.Sprintf("%d", m),
				reason:      "A razão dos coeficientes líderes é a/c.",
				distractors: []string{fmt.Sprintf("%d", c), fmt.Sprintf("%d", num), "0"},
			},
		}
	case "calc.deriv.optimization":
		k := 2 + rand.Intn(5)
		return []conceptClaim{
			{
				question:    fmt.Sprintf("Um retângulo tem perímetro %d. Qual é sua área máxima?", 4*k),
				correct:     fmt.Sprintf("%d", k*k),
				reason:      "Um quadrado de lado k tem a maior área para um perímetro fixo.",
				distractors: []string{fmt.Sprintf("%d", 2*k), fmt.Sprintf("%d", 4*k), fmt.Sprintf("%d", k)},
			},
			{
				question:    fmt.Sprintf("Um quadrado tem área %d. Qual é seu perímetro mínimo?", k*k),
				correct:     fmt.Sprintf("%d", 4*k),
				reason:      "O lado é k, então o perímetro é 4k.",
				distractors: []string{fmt.Sprintf("%d", 2*k), fmt.Sprintf("%d", k*k), fmt.Sprintf("%d", 8*k)},
			},
			{
				question:    fmt.Sprintf("Uma caixa aberta é feita a partir de uma folha quadrada de lado %d, cortando-se quadrados de lado x em cada canto. Qual valor de x maximiza o volume?", 6*k),
				correct:     fmt.Sprintf("%d", k),
				reason:      "O volume é x(6k-2x)^2, cujo máximo ocorre em x=k.",
				distractors: []string{fmt.Sprintf("%d", 2*k), fmt.Sprintf("%d", 3*k), fmt.Sprintf("%d", 6*k)},
			},
			{
				question:    fmt.Sprintf("Uma cerca ao longo de um rio delimita um retângulo usando %d metros de cerca em três lados. Qual é a área máxima?", 4*k),
				correct:     fmt.Sprintf("%d", 2*k*k),
				reason:      "Se o lado ao longo do rio é 2k, os outros lados medem k cada.",
				distractors: []string{fmt.Sprintf("%d", k*k), fmt.Sprintf("%d", 4*k*k), fmt.Sprintf("%d", 2*k)},
			},
			{
				question:    fmt.Sprintf("Dois números positivos somam %d. Qual é o produto máximo deles?", 2*k),
				correct:     fmt.Sprintf("%d", k*k),
				reason:      "O produto é máximo quando os números são iguais.",
				distractors: []string{fmt.Sprintf("%d", 2*k), fmt.Sprintf("%d", 4*k), fmt.Sprintf("%d", k)},
			},
		}
	}
	return nil
}
