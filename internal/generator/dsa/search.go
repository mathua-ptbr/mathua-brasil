package dsa

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func binarySearchProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			k := pick(3, 7)
			n := 1<<k - 1
			return problem(
				fmt.Sprintf("A busca binária é executada em um vetor ordenado de n = %d elementos. Qual é o número máximo de comparações necessárias?", n),
				num(k),
				fmt.Sprintf("Como n = 2^%d - 1, cada comparação divide o intervalo restante pela metade e o máximo é k = %d comparações. Em geral, o limitante é floor(log2 n) + 1.", k, k))
		}
		n := pick(5, 100)
		return problem(
			fmt.Sprintf("A busca binária é executada em um vetor ordenado de n = %d elementos. Qual é o número máximo de comparações necessárias?", n),
			num(floorLog2(n)+1),
			fmt.Sprintf("Cada comparação descarta metade dos candidatos, então o máximo é floor(log2 %d) + 1 = %d. Esta é a contagem no pior caso, não uma média sobre buscas bem-sucedidas.", n, floorLog2(n)+1))

	case 2:
		n := pick(16, 80)
		k := pick(1, 4)
		answer := ceilDiv(n, 1<<k)
		return problem(
			fmt.Sprintf("Um laço de busca binária tem n = %d posições candidatas. Após %d divisões pela metade, qual é o maior número possível de candidatos ainda dentro do invariante do limitante?", n, k),
			num(answer),
			fmt.Sprintf("O comprimento do intervalo é dividido por 2 a cada passo, então é no máximo ceil(%d/2^%d) = ceil(%d/%d) = %d. O invariante diz que o alvo, se presente, permanece dentro desses candidatos.", n, k, n, 1<<k, answer))

	default:
		n := pick(8, 12)
		arr := make([]int, n)
		for i := range arr {
			arr[i] = pick(1, 5)
		}
		sort.Ints(arr)
		target := arr[pick(0, n-1)]
		first, last, insertion := -1, -1, 0
		for i, v := range arr {
			if v == target {
				if first < 0 {
					first = i
				}
				last = i
			}
			if v < target {
				insertion = i + 1
			}
		}
		switch rand.Intn(3) {
		case 0:
			return problem(
				fmt.Sprintf("Um vetor ordenado é A = [%s]. Uma busca binária adaptada para encontrar a primeira ocorrência de %d registra cada correspondência e continua buscando à esquerda. Dê o índice (base 1) da primeira ocorrência.", nums(arr), target),
				num(first+1),
				fmt.Sprintf("Parar na primeira correspondência não é suficiente porque duplicatas podem estar à sua esquerda. O invariante passa a ser \"a primeira ocorrência está em [lo, hi]\", e a correspondência registrada estreita o lado esquerdo até que a fronteira seja encontrada no índice %d.", first+1))
		case 1:
			return problem(
				fmt.Sprintf("Um vetor ordenado é A = [%s]. Uma busca binária adaptada para encontrar a última ocorrência de %d registra cada correspondência e continua buscando à direita. Dê o índice (base 1) da última ocorrência.", nums(arr), target),
				num(last+1),
				fmt.Sprintf("A última ocorrência é a fronteira direita do bloco de %d valores. Continuar à direita após uma correspondência preserva o invariante de que a última ocorrência permanece no intervalo, e a correspondência final registrada está no índice %d.", target, last+1))
		default:
			return problem(
				fmt.Sprintf("Um vetor ordenado é A = [%s]. Uma busca binária encontra o ponto de inserção de %d, o primeiro índice cujo valor é pelo menos %d. Dê essa posição (base 1), ou %d se todos os valores forem menores.", nums(arr), target, target, n+1),
				num(insertion+1),
				fmt.Sprintf("O ponto de inserção é a primeira posição cujo valor é pelo menos %d. Aqui isso é o índice %d, encontrado pelo mesmo invariante de divisão pela metade com o caso de igualdade resolvido para a esquerda.", target, insertion+1))
		}
	}
}

func hashingProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		alphas := []struct {
			alpha float64
			n     int
			m     int
		}{
			{0.5, 10, 20},
			{0.6, 12, 20},
			{0.75, 15, 20},
			{0.8, 16, 20},
		}
		c := alphas[rand.Intn(len(alphas))]
		switch rand.Intn(3) {
		case 0:
			answer := (1 + 1/((1-c.alpha)*(1-c.alpha))) / 2
			return problem(
				fmt.Sprintf("Uma tabela hash com endereçamento aberto e sondagem linear contém n = %d chaves em m = %d baldes. Dê a aproximação padrão da sondagem linear para o número esperado de sondagens em uma busca malsucedida, arredondado para duas casas decimais.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("O fator de carga é alpha = %d/%d = %.2f. A sondagem linear precisa de cerca de (1/2)(1 + 1/(1-alpha)^2) sondagens quando a chave está ausente, que é %.2f aqui. A fórmula de hashing uniforme 1/(1-alpha) é um modelo diferente.", c.n, c.m, c.alpha, answer))
		case 1:
			answer := (1 + 1/(1-c.alpha)) / 2
			return problem(
				fmt.Sprintf("Uma tabela hash com endereçamento aberto e sondagem linear contém n = %d chaves em m = %d baldes. Dê a aproximação padrão da sondagem linear para o número esperado de sondagens em uma busca bem-sucedida, arredondado para duas casas decimais.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("O fator de carga é alpha = %.2f. Uma busca bem-sucedida faz em média cerca de (1/2)(1 + 1/(1-alpha)) sondagens, que é %.2f aqui. Este é um custo esperado sob o modelo de sondagem linear.", c.alpha, answer))
		default:
			answer := c.alpha
			return problem(
				fmt.Sprintf("Uma tabela hash com encadeamento separado contém n = %d chaves em m = %d baldes. Sob hashing uniforme, dê o número esperado de comparações de chaves em uma busca malsucedida, arredondado para duas casas decimais.", c.n, c.m),
				fmt.Sprintf("%.2f", answer),
				fmt.Sprintf("O comprimento esperado da cadeia é alpha = %.2f. Uma busca malsucedida percorre a cadeia inteira, então faz alpha = %.2f comparações de chaves; o início do balde é travessia de ponteiro, não comparação de chaves.", c.alpha, answer))
		}

	case 2:
		n := pick(8, 15)
		m := pick(5, 9)
		perm := rand.Perm(40)
		keys := make([]int, n)
		for i := range keys {
			keys[i] = perm[i] + 1
		}
		buckets := make([]int, m)
		for _, k := range keys {
			buckets[k%m]++
		}
		nonempty := 0
		collisions := 0
		for _, size := range buckets {
			if size > 0 {
				nonempty++
			}
			collisions += size * (size - 1) / 2
		}
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("As chaves [%s] são inseridas em uma tabela com m = %d baldes usando h(k) = k mod %d. Quantos pares em colisão existem, contando duas chaves como um par em colisão quando compartilham um balde?", nums(keys), m, m),
				num(collisions),
				fmt.Sprintf("As contagens por balde são %s. Um balde de tamanho s contribui com s(s-1)/2 pares em colisão, e somando sobre os baldes obtém-se %d colisões. Este é o custo que o encadeamento deve absorver.", fmtBucketCounts(buckets), collisions))
		}
		return problem(
			fmt.Sprintf("As chaves [%s] são inseridas em uma tabela com m = %d baldes usando h(k) = k mod %d. Quantos baldes permanecem vazios?", nums(keys), m, m),
			num(m-nonempty),
			fmt.Sprintf("As contagens dos baldes são %s, então %d dos %d baldes estão ocupados e %d estão vazios. Uma distribuição aparentemente uniforme é uma suposição sobre o hash, não uma garantia para todo conjunto de chaves.", fmtBucketCounts(buckets), nonempty, m, m-nonempty))

	default:
		switch rand.Intn(3) {
		case 0:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Uma tabela hash começa com capacidade 1 e dobra quando fica cheia. Ao longo de n = %d inserções, quantas chaves são reinseridas no total?", n),
				num(n-1),
				fmt.Sprintf("O redimensionamento copia 1, 2, 4, ..., %d chaves, o que soma %d = n - 1. O total é linear, então o custo amortizado por inserção é constante, embora um redimensionamento seja linear.", n/2, n-1))
		case 1:
			k := pick(3, 7)
			return problem(
				fmt.Sprintf("Uma tabela hash começa com capacidade 1 e dobra quando fica cheia. Antes de conter pela primeira vez 2^%d chaves, quantos redimensionamentos ela realiza?", k),
				num(k),
				fmt.Sprintf("A capacidade passa por 1, 2, 4, ..., 2^%d, então há %d duplicações. Cada redimensionamento é Theta(n), mas o total geométrico é Theta(n).", k, k))
		default:
			k := pick(3, 7)
			n := 1 << k
			return problem(
				fmt.Sprintf("Uma tabela hash com capacidade n = %d está cheia. A próxima inserção dobra a capacidade e re-hasheia todas as chaves armazenadas. Quantas chaves são re-hasheadas por essa única inserção?", n),
				num(n),
				fmt.Sprintf("Todas as %d chaves armazenadas se movem para a nova tabela. Este é o custo no pior caso de uma inserção; o custo amortizado ao longo de uma sequência de duplicações é constante.", n))
		}
	}
}

func fmtBucketCounts(buckets []int) string {
	return fmt.Sprintf("[%s]", nums(buckets))
}
