package algebra

import (
	"fmt"
	"math/rand"
)

// algDistinct returns three distractors for correct that are distinct from it
// and from each other.
//
// generator.MultipleChoice caps at four options and dedupes, so a candidate
// equal to the answer silently drops the question to three options and fails
// TestRaiseMultipleChoiceRejectsEveryDistractor.
// signedConst renders a shift so a stem reads "+ 3" or "- 2" rather than "+ -2".
func signedConst(k int) string {
	if k < 0 {
		return fmt.Sprintf(" - %d", -k)
	}
	return fmt.Sprintf(" + %d", k)
}

func algDistinct(correct string, candidates ...string) []string {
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
	for _, c := range []string{"0", "1", "-1", "nenhuma dessas"} {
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

// computedAlgClaims returns parameterised claims for the concepts whose pools
// held three fixed sentences.
func computedAlgClaims(id string) []algMCClaim {
	switch id {
	case "alg.func.inverse_domain":
		return inverseDomainClaims()
	case "alg.log.graph":
		return logGraphClaims()
	case "alg.seq.induction":
		return inductionClaims()
	case "alg.systems.matrices":
		return matrixClaims()
	}
	return nil
}

func inverseDomainClaims() []algMCClaim {
	a := 1 + rand.Intn(4)
	b := a + 1 + rand.Intn(4)
	c := 1 + rand.Intn(5)
	d := c + 1 + rand.Intn(5)
	base := 2 + rand.Intn(5)
	p := 1 + rand.Intn(6)
	q := 1 + rand.Intn(9)

	rangeAnswer := fmt.Sprintf("[%d, %d]", c, d)
	squareAnswer := fmt.Sprintf("[0, %d]", base*base)
	preimageAnswer := fmt.Sprintf("%d", p)
	return []algMCClaim{
		{
			q:           fmt.Sprintf("Se f tem domínio [%d, %d) e imagem [%d, %d], qual é o domínio de sua inversa?", a, b, c, d),
			correct:     rangeAnswer,
			distractors: algDistinct(rangeAnswer, fmt.Sprintf("[%d, %d)", a, b), "[0, infinito)", fmt.Sprintf("[%d, %d]", c, c)),
			reason:      "A inversa toma as saídas de f como entradas, então seu domínio é a imagem de f.",
		},
		{
			q:           fmt.Sprintf("Se f(x) = x^2 é restrita ao intervalo [0, %d], qual é o domínio de sua inversa?", base),
			correct:     squareAnswer,
			distractors: algDistinct(squareAnswer, fmt.Sprintf("[0, %d]", base), "(-infinito, infinito)", fmt.Sprintf("[0, %d]", 2*base)),
			reason:      fmt.Sprintf("Nesse intervalo, os valores de x^2 vão de 0 a %d, então a inversa está definida exatamente aí.", base*base),
		},
		{
			q:           fmt.Sprintf("Uma função injetora satisfaz f(%d) = %d. Qual é f^{-1}(%d)?", p, q, q),
			correct:     preimageAnswer,
			distractors: algDistinct(preimageAnswer, fmt.Sprintf("%d", q), "-1", fmt.Sprintf("%d", p+q)),
			reason:      fmt.Sprintf("A inversa leva a saída %d de volta à entrada que a produziu, que é %d.", q, p),
		},
	}
}

func logGraphClaims() []algMCClaim {
	base := 2 + rand.Intn(4)
	h := 1 + rand.Intn(5)
	k := -3 + rand.Intn(7)
	value := 1 + rand.Intn(4)

	asymptote := fmt.Sprintf("%d", h)
	through := fmt.Sprintf("(1, %d)", k)
	atValue := fmt.Sprintf("%d", powInt(base, value))
	return []algMCClaim{
		{
			q:           fmt.Sprintf("O gráfico de y = log_%d(x - %d) tem uma assíntota vertical em qual valor de x?", base, h),
			correct:     asymptote,
			distractors: algDistinct(asymptote, "0", fmt.Sprintf("%d", base), fmt.Sprintf("%d", -h)),
			reason:      fmt.Sprintf("O logaritmo é indefinido em x - %d = 0, então o gráfico explode aí.", h),
		},
		{
			q:           fmt.Sprintf("O gráfico de y = log_%d(x)%s passa por qual ponto?", base, signedConst(k)),
			correct:     through,
			distractors: algDistinct(through, fmt.Sprintf("(%d, 1)", k), fmt.Sprintf("(0, %d)", k), "(0, 1)"),
			reason:      fmt.Sprintf("Em x = 1 o logaritmo é 0, então a altura é a constante %d.", k),
		},
		{
			q:           fmt.Sprintf("Para y = log_%d(x), em qual x temos y igual a %d?", base, value),
			correct:     atValue,
			distractors: algDistinct(atValue, fmt.Sprintf("%d", base*value), fmt.Sprintf("%d", value), fmt.Sprintf("%d", base+value)),
			reason:      fmt.Sprintf("log_%d(x) = %d significa x = %d^%d = %d.", base, value, base, value, powInt(base, value)),
		},
	}
}

func inductionClaims() []algMCClaim {
	first := 1 + rand.Intn(5)
	step := 2 * (1 + rand.Intn(3))
	n := 3 + rand.Intn(8)
	m := 2 + rand.Intn(6)

	nthTerm := fmt.Sprintf("%d", first+(n-1)*step)
	nextTerm := fmt.Sprintf("%d", m+1)
	sumFirst := fmt.Sprintf("%d", n*(2*first+(n-1)*step)/2)
	return []algMCClaim{
		{
			q:           fmt.Sprintf("Uma sequência tem a_1 = %d e aumenta %d a cada passo. Qual é a_%d?", first, step, n),
			correct:     nthTerm,
			distractors: algDistinct(nthTerm, fmt.Sprintf("%d", first+n*step), fmt.Sprintf("%d", first+(n-1))),
			reason:      fmt.Sprintf("O passo de indução soma a razão %d exatamente %d vezes, dando %d + %d * %d.", step, n-1, first, n-1, step),
		},
		{
			q:           "Em uma indução que prova uma fórmula para a soma dos n primeiros termos, o passo de m para m + 1 soma qual único termo?",
			correct:     nextTerm,
			distractors: algDistinct(nextTerm, fmt.Sprintf("%d", m), "m", fmt.Sprintf("%d", m+2)),
			reason:      fmt.Sprintf("Passar da soma dos %d primeiros termos para os %d primeiros adiciona o termo de número %d.", m, m+1, m+1),
		},
		{
			q:           fmt.Sprintf("Uma progressão aritmética começa em %d e aumenta %d. Qual é a soma dos seus %d primeiros termos?", first, step, n),
			correct:     sumFirst,
			distractors: algDistinct(sumFirst, fmt.Sprintf("%d", n*first), fmt.Sprintf("%d", n*(2*first+(n-1)*step))),
			reason:      fmt.Sprintf("A soma é n(2a + (n-1)d)/2, que com n = %d, a = %d e d = %d é %s.", n, first, step, sumFirst),
		},
	}
}

func matrixClaims() []algMCClaim {
	rows := 2 + rand.Intn(3)
	cols := 2 + rand.Intn(3)
	a := 2 + rand.Intn(4)
	c := 2 + rand.Intn(4)
	rhs1 := 1 + rand.Intn(9)
	rhs2 := 1 + rand.Intn(9)

	columns := fmt.Sprintf("%d", cols+1)
	determinant := fmt.Sprintf("%d", 1-a*c)
	return []algMCClaim{
		{
			q:           fmt.Sprintf("Um sistema de %d equações em %d incógnitas tem uma matriz aumentada com quantas colunas?", rows, cols),
			correct:     columns,
			distractors: algDistinct(columns, fmt.Sprintf("%d", cols), fmt.Sprintf("%d", rows), fmt.Sprintf("%d", rows*cols)),
			reason:      "A matriz aumentada tem uma coluna por incógnita mais uma coluna final para os termos constantes.",
		},
		{
			q:           fmt.Sprintf("A matriz dos coeficientes de um sistema com %d equações e %d incógnitas tem quantas linhas?", rows, cols),
			correct:     fmt.Sprintf("%d", rows),
			distractors: algDistinct(fmt.Sprintf("%d", rows), fmt.Sprintf("%d", cols), fmt.Sprintf("%d", cols+1), fmt.Sprintf("%d", rows*cols)),
			reason:      "Cada equação contribui com uma linha, qualquer que seja o número de incógnitas.",
		},
		{
			q:           fmt.Sprintf("Qual é o determinante da matriz dos coeficientes de x + %d y = %d e %d x + y = %d?", a, rhs1, c, rhs2),
			correct:     determinant,
			distractors: algDistinct(determinant, fmt.Sprintf("%d", a*c), fmt.Sprintf("%d", 1+a*c), "-1"),
			reason:      fmt.Sprintf("O determinante de [[1, %d], [%d, 1]] é 1*1 - %d*%d = %s.", a, c, a, c, determinant),
		},
	}
}

// powInt is base raised to exp for small non-negative exponents.
func powInt(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

// computedDirichletClaims asks the same questions about the Dirichlet function
// with drawn points, because four fixed sentences give a learner the whole
// supply in four questions.
func computedDirichletClaims() []algMCClaim {
	r := 1 + rand.Intn(9)
	s := r + 1 + rand.Intn(5)
	return []algMCClaim{
		{
			q:           fmt.Sprintf("Qual é D(%d/%d) para a função de Dirichlet, 1 nos racionais e 0 nos irracionais?", r, s),
			correct:     "1",
			reason:      fmt.Sprintf("%d/%d é racional, então D assume o valor 1 aí.", r, s),
			distractors: []string{"0", "1/2", "2"},
		},
		{
			q:           fmt.Sprintf("Onde a função de Dirichlet é contínua quando testada em x = sqrt(%d)?", r+1),
			correct:     "nowhere",
			reason:      "A função de Dirichlet é descontínua em todo número real, racional ou irracional.",
			distractors: []string{"everywhere", "apenas nos racionais", "apenas nos irracionais"},
		},
		{
			q:           fmt.Sprintf("Quantos intervalos da forma [%d, %d] admitem uma integral de Riemann da função de Dirichlet?", r, s),
			correct:     "nenhum",
			reason:      "Em qualquer intervalo a soma superior é a largura e a soma inferior é 0, então as duas nunca se encontram.",
			distractors: []string{"todos eles", "apenas aqueles de comprimento inteiro", "apenas aqueles que começam em zero"},
		},
	}
}

// computedTransformationClaims adds transformation questions whose shifts
// vary with the draw, instead of the same four fixed shifts.
func computedTransformationClaims() []algMCClaim {
	k := 2 + rand.Intn(7)
	m := 2 + rand.Intn(4)
	return []algMCClaim{
		{
			q:           fmt.Sprintf("Comparado com o gráfico de y = f(x), o gráfico de y = f(x) + %d é...", k),
			correct:     fmt.Sprintf("deslocado %d unidades para cima", k),
			distractors: algDistinct(fmt.Sprintf("deslocado %d unidades para cima", k), fmt.Sprintf("deslocado %d unidades para baixo", k), fmt.Sprintf("deslocado %d unidades para a direita", k), fmt.Sprintf("esticado verticalmente por um fator de %d", k)),
			reason:      fmt.Sprintf("Somar %d fora da função eleva cada saída em %d, então o gráfico sobe nessa quantidade.", k, k),
		},
		{
			q:           fmt.Sprintf("O gráfico de y = f(x - %d) é o gráfico de y = f(x)...", k),
			correct:     fmt.Sprintf("deslocado %d unidades para a direita", k),
			distractors: algDistinct(fmt.Sprintf("deslocado %d unidades para a direita", k), fmt.Sprintf("deslocado %d unidades para a esquerda", k), fmt.Sprintf("deslocado %d unidades para cima", k), fmt.Sprintf("esticado horizontalmente por um fator de %d", k)),
			reason:      fmt.Sprintf("A entrada %d agora produz a saída que o argumento 0 produzia antes, então o gráfico se move %d para a direita.", k, k),
		},
		{
			q:           fmt.Sprintf("O gráfico de y = f(%dx) é o gráfico de y = f(x)...", m),
			correct:     fmt.Sprintf("comprimido horizontalmente por um fator de %d", m),
			distractors: algDistinct(fmt.Sprintf("comprimido horizontalmente por um fator de %d", m), fmt.Sprintf("esticado horizontalmente por um fator de %d", m), fmt.Sprintf("comprimido verticalmente por um fator de %d", m), fmt.Sprintf("deslocado %d unidades para a direita", m)),
			reason:      fmt.Sprintf("Multiplicar a entrada por %d faz cada saída ocorrer %d vezes mais cedo, o que comprime o gráfico horizontalmente.", m, m),
		},
		{
			q:           fmt.Sprintf("O gráfico de y = f(x) - %d é o gráfico de y = f(x)...", k),
			correct:     fmt.Sprintf("deslocado %d unidades para baixo", k),
			distractors: algDistinct(fmt.Sprintf("deslocado %d unidades para baixo", k), fmt.Sprintf("deslocado %d unidades para cima", k), fmt.Sprintf("deslocado %d unidades para a esquerda", k), fmt.Sprintf("esticado verticalmente por um fator de %d", k)),
			reason:      fmt.Sprintf("Subtrair %d fora da função diminui cada saída em %d, então o gráfico se move para baixo.", k, k),
		},
	}
}
