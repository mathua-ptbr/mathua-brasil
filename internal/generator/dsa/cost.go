package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func costProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(5) {
		case 0:
			n := pick(6, 18)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("Um laço duplo executa uma vez para cada par 1 <= i < j <= n. Para n = %d, quantas iterações ele realiza?", n),
				num(answer),
				fmt.Sprintf("Os pares são contados por C(%d,2) = %d*%d/2 = %d.", n, n, n-1, answer))
		case 1:
			n := pick(6, 18)
			answer := n * (n + 1) / 2
			return problem(
				fmt.Sprintf("Um laço duplo executa uma vez para cada par 1 <= i <= j <= n. Para n = %d, quantas iterações ele realiza?", n),
				num(answer),
				fmt.Sprintf("Incluir i = j adiciona os %d pares diagonais, então a contagem é %d*%d/2 = %d.", n, n, n+1, answer))
		case 2:
			n := pick(7, 40)
			return problem(
				fmt.Sprintf("Um laço com contador i = 1, 2, 4, 8, ... executa enquanto i <= n. Para n = %d, quantas iterações ele realiza?", n),
				num(floorLog2(n)+1),
				fmt.Sprintf("O contador assume os valores de 1 até a maior potência de dois no máximo %d, que é %d, então há %d iterações.", n, 1<<floorLog2(n), floorLog2(n)+1))
		case 3:
			n := pick(8, 30)
			return problem(
				fmt.Sprintf("Um único laço sobre n itens realiza uma comparação por item. Para n = %d, quantas comparações ele realiza?", n),
				num(n),
				fmt.Sprintf("Uma comparação para cada um dos %d itens dá %d comparações.", n, n))
		default:
			n := pick(6, 16)
			answer := n + n*(n-1)/2
			return problem(
				fmt.Sprintf("Um algoritmo primeiro percorre n itens uma vez, depois executa um laço duplo sobre todos os pares 1 <= i < j <= n. Para n = %d, quantas iterações ele realiza no total?", n),
				num(answer),
				fmt.Sprintf("A varredura custa %d e o laço de pares custa %d*%d/2 = %d, então o total é %d.", n, n, n-1, n*(n-1)/2, answer))
		}

	case 2:
		if rand.Intn(2) == 0 {
			a := pick(2, 6)
			b := a + pick(1, 15)
			n0 := ceilDiv(b, a)
			return problem(
				fmt.Sprintf("Para T(n) = %d n^3 + %d n^2, encontre o menor inteiro N tal que %d n^2 <= %d n^3 para todo n >= N.", a, b, b, a),
				num(n0),
				fmt.Sprintf("Divida por n^2: a desigualdade é %d <= %d n, então n >= %d/%d. O menor inteiro é %d. Uma vez que n é tão grande, o termo n^3 domina e T(n) é Theta(n^3).", b, a, b, a, n0))
		}
		a := pick(2, 7)
		n := pick(4, 12)
		b := pick(3, 9)
		answer := a*n*n + b*n
		return problem(
			fmt.Sprintf("O corpo de um laço custa %d operações e executa n vezes, enquanto um laço externo sobre n valores adiciona %d operações por valor. Para n = %d, quantas operações o algoritmo realiza?", a, b, n),
			num(answer),
			fmt.Sprintf("O termo dominante é %d n^2 e o termo de ordem inferior é %d n. Em n = %d a contagem exata é %d*%d + %d*%d = %d, que é Theta(n^2).", a, b, n, a, n*n, b, n, answer))

	default:
		switch rand.Intn(4) {
		case 0:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Um vetor dinâmico começa vazio e dobra sua capacidade sempre que fica cheio. Quantas cópias de elementos ocorrem ao longo de n = %d inserções?", n),
				num(n-1),
				fmt.Sprintf("As cópias ocorrem quando a capacidade cresce de 1, 2, 4, ..., %d, e 1 + 2 + ... + %d = %d = n - 1. A pior inserção individual é Theta(n), mas o custo amortizado é constante.", n/2, n/2, n-1))
		case 1:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Um vetor dinâmico tem capacidade %d e está cheio. A próxima inserção dobra a capacidade e copia todos os elementos armazenados. Quantos elementos são copiados por essa única inserção?", n),
				num(n),
				fmt.Sprintf("O vetor contém %d elementos e o redimensionamento copia todos os %d deles. Este é o custo no pior caso de uma inserção, não o custo amortizado.", n, n))
		case 2:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Ao longo de n = %d inserções, um vetor que dobra de tamanho realiza n - 1 cópias de elementos no total. Qual é o número amortizado de cópias por inserção, arredondado para o inteiro mais próximo?", n),
				num(1),
				fmt.Sprintf("O total é %d cópias ao longo de %d inserções, então o custo amortizado é pouco menos de 1 cópia por inserção, o que arredonda para 1. Esta é uma afirmação amortizada sobre a sequência, não um limite para cada inserção.", n-1, n))
		default:
			k := pick(3, 7)
			return problem(
				fmt.Sprintf("Um vetor dinâmico começa com capacidade 1 e dobra quando fica cheio. Quantos redimensionamentos ocorrem antes de ele conter pela primeira vez 2^%d elementos?", k),
				num(k),
				fmt.Sprintf("A capacidade passa por 1, 2, 4, ..., 2^%d, então há %d dobragens. O trabalho total copiado é geométrico, embora o último redimensionamento seja grande.", k, k))
		}
	}
}
