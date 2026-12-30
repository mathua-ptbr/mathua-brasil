package dsa

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type invariantClaim struct {
	text string
	true bool
}

func arrayInvariantProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(6, 10)
		k := pick(1, n-2)
		pool := []invariantClaim{
			{fmt.Sprintf("As primeiras %d entradas estão ordenadas.", k+1), true},
			{fmt.Sprintf("As primeiras %d entradas são uma permutação das primeiras %d entradas originais.", k+1, k+1), true},
			{fmt.Sprintf("As entradas após a posição %d permanecem inalteradas em relação à entrada.", k+1), true},
			{"O número de inserções ainda a realizar é um inteiro não negativo que diminui.", true},
			{fmt.Sprintf("Toda chave nas primeiras %d entradas é no máximo toda chave nas entradas restantes.", k+1), false},
			{"O vetor inteiro está ordenado.", false},
			{fmt.Sprintf("As primeiras %d entradas são as %d maiores chaves do vetor.", k+1, k+1), false},
			{"As entradas após o prefixo ordenado estão, elas mesmas, ordenadas.", false},
		}
		order := rand.Perm(len(pool))
		chosen := make([]invariantClaim, 0, 4)
		truths := 0
		for _, idx := range order[:4] {
			chosen = append(chosen, pool[idx])
			if pool[idx].true {
				truths++
			}
		}
		lines := make([]string, 4)
		for i, c := range chosen {
			lines[i] = fmt.Sprintf("(%c) %s", rune('a'+i), c.text)
		}
		explain := make([]string, 4)
		for i, c := range chosen {
			verdict := "falso"
			if c.true {
				verdict = "verdadeiro"
			}
			explain[i] = fmt.Sprintf("(%c) é %s", rune('a'+i), verdict)
		}
		return problem(
			fmt.Sprintf("A ordenação por inserção completou %d iterações, então o prefixo de comprimento %d está ordenado. Quantas dessas afirmações são garantidas?\n%s", k, k+1, joinLines(lines)),
			num(truths),
			fmt.Sprintf("Exatamente %d são garantidas: %s. O prefixo ordenado é uma permutação dos mesmos elementos de entrada e o sufixo não foi tocado, mas o prefixo não é uma barreira contra chaves menores no sufixo e o sufixo não está ordenado.", truths, joinStrings(explain, ", ")))

	case 2:
		n := pick(5, 8)
		arr := rand.Perm(n)
		for i := range arr {
			arr[i]++
		}
		k := pick(1, n-1)
		after := append([]int(nil), arr...)
		for i := 1; i <= k; i++ {
			key := after[i]
			j := i - 1
			for j >= 0 && after[j] > key {
				after[j+1] = after[j]
				j--
			}
			after[j+1] = key
		}
		return tupleProblem(
			fmt.Sprintf("A ordenação por inserção começa com %s e realiza %d iterações externas. Dê o vetor após essas iterações, como valores em ordem de índice separados por vírgulas.", describeSequence("A", arr), k),
			nums(after),
			fmt.Sprintf("Após %d inserções, as primeiras %d entradas estão ordenadas e contêm as primeiras %d entradas originais. As entradas restantes permanecem inalteradas, então o vetor é [%s].", k, k+1, k+1, nums(after)))

	default:
		switch rand.Intn(3) {
		case 0:
			length := pick(6, 25)
			answer := length / 2
			return problem(
				fmt.Sprintf("Um laço começa com i = 1 e j = %d e executa enquanto i < j, aumentando i em 1 e diminuindo j em 1 a cada iteração. Quantas iterações ele realiza?", length),
				num(answer),
				fmt.Sprintf("A diferença j-i começa em %d e cai 2 a cada vez. Ela atinge no máximo 0 após ceil(%d/2) = %d iterações, então a variante limita o laço.", length-1, length-1, answer))
		case 1:
			n := pick(9, 60)
			answer := floorLog2(n)
			return problem(
				fmt.Sprintf("Um laço executa enquanto n > 1 e substitui n por floor(n/2). Começando de n = %d, quantas iterações ele realiza?", n),
				num(answer),
				fmt.Sprintf("O valor é dividido pela metade a cada vez, então ele atinge 1 após floor(log2 %d) = %d iterações. O valor n é uma variante inteira não negativa que diminui a cada passagem.", n, answer))
		default:
			length := pick(7, 28)
			answer := ceilDiv(length-1, 3)
			return problem(
				fmt.Sprintf("Um laço começa com uma diferença de %d e diminui a diferença em 3 a cada iteração, parando quando a diferença é no máximo 0. Quantas iterações ele realiza?", length-1),
				num(answer),
				fmt.Sprintf("A diferença cai 3 por iteração, então o número de iterações é ceil(%d/3) = %d. Uma variante deve ser não negativa e estritamente decrescente, e esta é até o laço terminar.", length-1, answer))
		}
	}
}

func joinLines(lines []string) string {
	var out strings.Builder
	for i, line := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(line)
	}
	return out.String()
}

func joinStrings(values []string, sep string) string {
	var out strings.Builder
	for i, v := range values {
		if i > 0 {
			out.WriteString(sep)
		}
		out.WriteString(v)
	}
	return out.String()
}
