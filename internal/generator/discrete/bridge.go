package discrete

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// discBridgeGen serves the concepts added by the 2026 content expansion.
// Every branch is numeric and honours the knowledge-point ordinal so that
// each lesson section asks about the material taught in that section.
type discBridgeGen struct{ kind string }

func discOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func discProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func (g *discBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := discOrdinal(ctx)
	switch g.kind {
	case "master_theorem":
		return masterTheoremProblem(o)
	case "boolean_functions":
		return booleanFunctionsProblem(o)
	case "burnside":
		return burnsideProblem(o)
	case "egf":
		return egfProblem(o)
	case "resolution":
		return resolutionProblem(o)
	case "relation_closure":
		return relationClosureProblem(o)
	case "fsm":
		return fsmProblem(o)
	case "proof_cases":
		return proofCasesProblem(o)
	case "hamming":
		return hammingProblem(o)
	}
	return discProblem(o, "Quanto é 1 + 1? (digite um número)", "2", "Um mais um é dois.")
}

func masterTheoremProblem(o int) generator.Problem {
	return w2gMasterTheorem(o)
}

func booleanFunctionsProblem(o int) generator.Problem {
	return w2gBooleanFunctions(o)
}

func burnsideProblem(o int) generator.Problem {
	return w2gBurnside(o)
}

func egfProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 2 + rand.Intn(2)
		n := 1 + rand.Intn(5)
		ans := 1
		for i := 0; i < n; i++ {
			ans *= k
		}
		return discProblem(o,
			fmt.Sprintf("A função geradora exponencial é e^(%d x). Qual é o coeficiente a_n para n = %d em soma a_n x^n/n!? (digite um número)", k, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Expandindo e^(%d x), obtém-se o coeficiente %d^%d = %d.", k, k, n, ans))
	case 2:
		n := 1 + rand.Intn(5)
		ans := 1
		for i := 2; i <= n; i++ {
			ans *= i
		}
		return discProblem(o,
			fmt.Sprintf("A função geradora exponencial é 1/(1-x). Qual é o coeficiente a_n para n = %d em soma a_n x^n/n!? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente ordinário é 1, então a_n = n! = %d.", ans))
	default:
		n := 1 + rand.Intn(6)
		return discProblem(o,
			fmt.Sprintf("A função geradora exponencial é x e^x. Qual é o coeficiente a_n para n = %d em soma a_n x^n/n!? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("x e^x tem coeficiente a_n = n, então para n = %d a resposta é %d.", n, n))
	}
}

func resolutionProblem(o int) generator.Problem {
	return w2gResolution(o)
}

func relationClosureProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(4)
		have := rand.Intn(n + 1)
		ans := n - have
		return discProblem(o,
			fmt.Sprintf("Uma relação sobre um conjunto de %d elementos já contém %d dos pares (a, a). Quantos pares devem ser adicionados para formar o fecho reflexivo? (digite um número)", n, have),
			strconv.Itoa(ans),
			fmt.Sprintf("O fecho reflexivo precisa de todos os %d pares diagonais, então adiciona %d - %d = %d.", n, n, have, ans))
	case 2:
		m := 1 + rand.Intn(5)
		return discProblem(o,
			fmt.Sprintf("Uma relação consiste em %d pares ordenados, e nenhum par tem seu reverso presente. Quantos pares devem ser adicionados para formar o fecho simétrico? (digite um número)", m),
			strconv.Itoa(m),
			fmt.Sprintf("Cada um dos %d pares contribui com um reverso ausente, então o fecho simétrico adiciona %d pares.", m, m))
	default:
		n := 2 + rand.Intn(5)
		ans := n * (n - 1) / 2
		return discProblem(o,
			fmt.Sprintf("Sobre os vértices 1 a %d, a relação contém apenas os pares (i, i+1) para i de 1 a %d. Quantos pares ordenados há em seu fecho transitivo? (digite um número)", n, n-1),
			strconv.Itoa(ans),
			fmt.Sprintf("A cadeia alcança todo vértice posterior, então o fecho tem %d escolha 2 = %d pares.", n, ans))
	}
}

func fsmProblem(o int) generator.Problem {
	switch o {
	case 1:
		m := 2 + rand.Intn(5)
		s := rand.Intn(m)
		k := 1 + rand.Intn(12)
		ans := (s + k) % m
		return discProblem(o,
			fmt.Sprintf("Uma máquina tem estados de 0 a %d e avança um estado módulo %d a cada entrada. Começando no estado %d, qual estado é alcançado após %d passo(s)? (digite um número)", m-1, m, s, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Some %d a %d e reduza módulo %d: o resultado é %d.", k, s, m, ans))
	case 2:
		m := 2 + rand.Intn(5)
		n := 2 + rand.Intn(5)
		return discProblem(o,
			fmt.Sprintf("Uma máquina tem %d estados e outra tem %d estados. Quantos estados tem a máquina produto delas? (digite um número)", m, n),
			strconv.Itoa(m*n),
			fmt.Sprintf("Uma máquina produto emparelha cada estado da primeira com cada estado da segunda: %d x %d = %d.", m, n, m*n))
	default:
		a := 2 + rand.Intn(2)
		n := 2 + rand.Intn(4)
		ans := 1
		for i := 0; i < n; i++ {
			ans *= a
		}
		return discProblem(o,
			fmt.Sprintf("Um alfabeto tem %d símbolos. Quantas cadeias de entrada de comprimento %d existem? (digite um número)", a, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada uma das %d posições tem %d escolhas, então há %d^%d = %d cadeias.", n, a, a, n, ans))
	}
}

func proofCasesProblem(o int) generator.Problem {
	return w2gProofCases(o)
}

func hammingProblem(o int) generator.Problem {
	type pair struct{ m, r int }
	pairs := []pair{{1, 2}, {2, 3}, {3, 3}, {4, 3}, {5, 4}, {6, 4}, {7, 4}, {8, 4}, {9, 4}, {10, 4}, {11, 4}}
	p := pairs[rand.Intn(len(pairs))]
	switch o {
	case 1:
		return discProblem(o,
			fmt.Sprintf("Um código de Hamming carrega %d bits de dados. Qual é o menor número de bits de paridade r com 2^r pelo menos %d + r + 1? (digite um número)", p.m, p.m),
			strconv.Itoa(p.r),
			fmt.Sprintf("Testando r a partir de um, o primeiro valor com 2^r pelo menos %d é %d.", p.m+p.r+1, p.r))
	case 2:
		return discProblem(o,
			fmt.Sprintf("Um código de Hamming tem %d bits de dados e %d bits de paridade. Qual é o comprimento total da palavra-código? (digite um número)", p.m, p.r),
			strconv.Itoa(p.m+p.r),
			fmt.Sprintf("O comprimento do código é a soma dos bits de dados com os bits de paridade: %d + %d = %d.", p.m, p.r, p.m+p.r))
	default:
		d := 3 + 2*rand.Intn(6)
		ans := (d - 1) / 2
		return discProblem(o,
			fmt.Sprintf("Um código tem distância de Hamming mínima %d. Quantos erros de bit ele pode corrigir? (digite um número)", d),
			strconv.Itoa(ans),
			fmt.Sprintf("Um código com distância %d corrige floor((%d - 1)/2) = %d erros.", d, d, ans))
	}
}
