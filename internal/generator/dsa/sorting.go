package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func lowerBoundProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(3, 8)
		f := factorial(n)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("Uma ordenação por comparação sobre %d chaves distintas deve distinguir todas as permutações de entrada. Quantas folhas sua árvore de decisão deve ter no mínimo?", n),
				num(f),
				fmt.Sprintf("Há %d! = %d permutações, e duas permutações não podem compartilhar uma folha, então a árvore precisa de pelo menos %d folhas.", n, f, f))
		}
		h := ceilLog2(f)
		return problem(
			fmt.Sprintf("Uma ordenação por comparação sobre %d chaves distintas precisa de uma árvore de decisão com pelo menos %d folhas. Qual é a altura mínima possível dessa árvore?", n, f),
			num(h),
			fmt.Sprintf("Uma árvore binária de altura h tem no máximo 2^h folhas. Como 2^%d = %d < %d <= %d = 2^%d, a menor altura é %d.", h-1, 1<<(h-1), f, 1<<h, h, h))

	case 2:
		h := pick(3, 9)
		leaves := 1 << h
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("Uma árvore de decisão de comparação tem altura %d. Qual é o maior número de folhas que ela pode ter?", h),
				num(leaves),
				fmt.Sprintf("Uma árvore binária de altura %d tem no máximo 2^%d = %d folhas, que é o máximo de permutações de entrada que ela pode distinguir.", h, h, leaves))
		}
		n := pick(3, 8)
		f := factorial(n)
		answer := ceilLog2(f)
		return problem(
			fmt.Sprintf("Para n = %d chaves distintas, a árvore de decisão precisa de pelo menos n! = %d folhas. Dê a menor altura h com 2^h >= %d.", n, f, f),
			num(answer),
			fmt.Sprintf("Dobrar a partir de 1 chega a 2^%d = %d, que é a primeira potência de dois pelo menos %d. Logo h = %d.", answer, 1<<answer, f, answer))

	default:
		switch rand.Intn(3) {
		case 0:
			n := pick(3, 8)
			return problem(
				fmt.Sprintf("Quantas permutações de entrada uma ordenação por comparação sobre %d chaves distintas precisa distinguir?", n),
				num(factorial(n)),
				fmt.Sprintf("Há %d! = %d ordens de %d chaves distintas, então a árvore de decisão precisa dessa quantidade de folhas. Este é o passo de contagem por trás do limite Omega(n log n).", n, factorial(n), n))
		case 1:
			h := pick(4, 10)
			return problem(
				fmt.Sprintf("Qual é o maior número de folhas que uma árvore de decisão binária de altura %d pode ter?", h),
				num(1<<h),
				fmt.Sprintf("Cada um dos %d níveis pode ramificar de duas maneiras, então no máximo 2^%d = %d folhas são possíveis.", h, h, 1<<h))
		default:
			n := pick(3, 8)
			f := factorial(n)
			return problem(
				fmt.Sprintf("Para n = %d chaves distintas, dê a menor altura h de uma árvore binária com pelo menos n! = %d folhas.", n, f),
				num(ceilLog2(f)),
				fmt.Sprintf("A altura deve satisfazer 2^h >= %d. A primeira potência de dois assim é 2^%d = %d, então h = %d, que é o limite inferior de comparação para este n.", f, ceilLog2(f), 1<<ceilLog2(f), ceilLog2(f)))
		}
	}
}

func mergeSortProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		left := sortedRun(pick(2, 4))
		right := sortedRun(pick(2, 4))
		merged, comparisons := mergeCount(left, right)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("Uma intercalação das sequências ordenadas L = [%s] e R = [%s] compara os dois elementos da frente até que uma sequência fique vazia. Quantas comparações ela realiza?", nums(left), nums(right)),
				num(comparisons),
				fmt.Sprintf("A intercalação pega o menor da frente a cada vez e realiza %d comparações antes que uma sequência se esgote. Em seguida, anexa o restante sem comparar, então o resultado é [%s] em Theta(n) escritas.", comparisons, nums(merged)))
		}
		return tupleProblem(
			fmt.Sprintf("Intercale as sequências ordenadas L = [%s] e R = [%s], pegando o elemento da sequência esquerda quando os da frente forem iguais. Dê o vetor intercalado separado por vírgulas.", nums(left), nums(right)),
			nums(merged),
			fmt.Sprintf("O invariante da intercalação mantém a saída ordenada e contém uma permutação das duas sequências. O resultado estável é [%s].", nums(merged)))

	case 2:
		switch rand.Intn(3) {
		case 0:
			k := pick(2, 5)
			n := 1 << k
			return problem(
				fmt.Sprintf("O merge sort satisfaz T(1) = 0 e T(n) = 2T(n/2) + n. Para n = %d, dê o número total de comparações T(n).", n),
				num(n*k),
				fmt.Sprintf("Há %d níveis e cada nível intercala um total de %d elementos, então T(%d) = %d*%d = %d. O teorema mestre dá Theta(n log n).", k, n, n, n, k, n*k))
		case 1:
			k := pick(2, 5)
			return problem(
				fmt.Sprintf("Uma recursão de merge sort tem %d níveis de divisão acima dos vetores de um elemento. Contando o nível das folhas como um nível, quantos níveis de trabalho há no total?", k),
				num(k+1),
				fmt.Sprintf("As divisões formam os níveis 0 até %d, e as folhas são o nível %d. Incluindo ambos os extremos, dá %d níveis, e é por isso que a solução carrega um fator log n.", k, k, k+1))
		default:
			k := pick(2, 5)
			n := 1 << k
			c := pick(2, 5)
			return problem(
				fmt.Sprintf("O merge sort satisfaz T(1) = 0 e T(n) = 2T(n/2) + %d n. Para n = %d, dê T(n).", c, n),
				num(c*n*k),
				fmt.Sprintf("Cada um dos %d níveis custa %d*%d = %d, então T(%d) = %d. O fator constante muda, mas a classe Theta(n log n) não.", k, c, n, c*n, n, c*n*k))
		}

	default:
		switch rand.Intn(3) {
		case 0:
			arr := rand.Perm(pick(5, 7))
			answer := inversionCount(arr)
			return problem(
				fmt.Sprintf("Quantas inversões tem o vetor [%s]? Uma inversão é um par i < j com A[i] > A[j].", nums(arr)),
				num(answer),
				fmt.Sprintf("O merge sort conta uma inversão sempre que pega um elemento da sequência direita antes de um elemento restante da sequência esquerda. Uma contagem direta dá %d inversões para este vetor.", answer))
		case 1:
			n := pick(4, 7)
			arr := rand.Perm(n)
			keyIndex := pick(1, n-1)
			key := arr[keyIndex]
			answer := 0
			for _, v := range arr {
				if v < key {
					answer++
				}
			}
			return problem(
				fmt.Sprintf("Uma intercalação estável ordena o vetor [%s]. A chave %d está na posição %d na entrada. Quantos elementos a precedem na saída ordenada?", nums(arr), key, keyIndex+1),
				num(answer),
				fmt.Sprintf("Uma ordenação estável coloca as %d chaves menores antes de %d e mantém chaves iguais na ordem de entrada. Há %d chaves menores, então %d elementos a precedem.", answer, key, answer, answer))
		default:
			left := sortedRun(pick(2, 4))
			right := sortedRun(pick(2, 4))
			merged, inversions := mergeCount(left, right)
			_ = inversions
			return tupleProblem(
				fmt.Sprintf("Mescle L = [%s] e R = [%s] de forma estável, pegando o da esquerda na frente quando as chaves forem iguais. Dê o resultado separado por vírgulas.", nums(left), nums(right)),
				nums(merged),
				fmt.Sprintf("A estabilidade exige o da esquerda na frente em caso de empate. O invariante da mesclagem então dá [%s], e chaves iguais mantêm sua ordem esquerda-antes-de-direita.", nums(merged)))
		}
	}
}

func sortedRun(n int) []int {
	start := pick(1, 20)
	out := make([]int, n)
	for i := range out {
		out[i] = start + i
	}
	return out
}

func mergeCount(left, right []int) ([]int, int) {
	merged := make([]int, 0, len(left)+len(right))
	i, j, comparisons := 0, 0, 0
	for i < len(left) && j < len(right) {
		comparisons++
		if left[i] <= right[j] {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}
	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	return merged, comparisons
}

func inversionCount(arr []int) int {
	count := 0
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i] > arr[j] {
				count++
			}
		}
	}
	return count
}

func quickSortProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		arr := rand.Perm(n)
		for i := range arr {
			arr[i]++
		}
		after, pivotIndex := lomuto(arr)
		if rand.Intn(2) == 0 {
			return tupleProblem(
				fmt.Sprintf("Particione [%s] com o esquema de Lomuto usando o último elemento como pivô. Dê o vetor após a partição, separado por vírgulas.", nums(arr)),
				nums(after),
				fmt.Sprintf("Toda chave menor ou igual ao pivô se move para antes da fronteira e toda chave maior permanece depois dela. O pivô %d termina na posição %d (base 1), e o vetor particionado é [%s].", arr[len(arr)-1], pivotIndex+1, nums(after)))
		}
		return problem(
			fmt.Sprintf("Particione [%s] com o esquema de Lomuto usando o último elemento como pivô. Em qual posição (base 1) o pivô termina?", nums(arr)),
			num(pivotIndex+1),
			fmt.Sprintf("Após a varredura, a fronteira contém toda chave menor ou igual ao pivô. A troca final coloca o pivô %d na posição %d, com chaves menores ou iguais à sua esquerda e chaves maiores à sua direita.", arr[len(arr)-1], pivotIndex+1))

	case 2:
		switch rand.Intn(2) {
		case 0:
			n := pick(5, 12)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("O quicksort sempre escolhe o último elemento como pivô e recebe um vetor já ordenado de %d chaves distintas. Quantas comparações a sequência de partições no pior caso realiza?", n),
				num(answer),
				fmt.Sprintf("A primeira partição compara o pivô com %d chaves e deixa um subvetor de tamanho %d. O total é (n-1) + (n-2) + ... + 1 = %d*%d/2 = %d, que é Theta(n^2).", n-1, n-1, n, n-1, answer))
		default:
			n := pick(5, 12)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("O quicksort satisfaz T(1) = 0 e T(n) = T(n-1) + (n-1) em seu caso mais desbalanceado. Dê T(%d).", n),
				num(answer),
				fmt.Sprintf("A recorrência soma os custos de partição 1 + 2 + ... + %d = %d. Este é o pior caso quadrático, atingido por uma entrada ordenada com pivô na extremidade.", n-1, answer))
		}

	default:
		switch rand.Intn(3) {
		case 0:
			cases := map[int]string{3: "8/3", 4: "29/6", 5: "37/5", 6: "103/10"}
			n := choose(3, 4, 5, 6)
			return problem(
				fmt.Sprintf("O quicksort aleatorizado usa um pivô uniformemente aleatório. O número esperado de comparações em %d chaves distintas é C(%d) = 2(n+1)H_n - 4n. Dê C(%d) como uma fração.", n, n, n),
				cases[n],
				fmt.Sprintf("Com H_%d = 1 + 1/2 + ... + 1/%d, a fórmula resulta em %s. O limite esperado é Theta(n log n); o pior caso quadrático ainda existe, mas tem baixa probabilidade.", n, n, cases[n]))
		case 1:
			return problem(
				"O quicksort aleatorizado escolhe um pivô uniformemente do subvetor atual. Qual é a probabilidade de que o pivô esteja na metade central da ordem ordenada, de modo que ambos os lados tenham no máximo três quartos das chaves?",
				"1/2",
				"A metade central é metade das posições, então um pivô uniforme cai ali com probabilidade 1/2. Um pivô ali divide o vetor em duas partes de tamanho no máximo 3n/4, e é por isso que a profundidade esperada da recursão é logarítmica.")
		default:
			n := pick(3, 6)
			return problem(
				fmt.Sprintf("O número esperado de comparações no quicksort aleatorizado é assintoticamente c n ln n para uma constante c. Para n = %d, qual é c?", n),
				"2",
				"O coeficiente de n ln n é 2, que é aproximadamente 1,39 n log2 n. O coeficiente é uma constante, então a classe é Theta(n log n), embora a contagem exata de comparações dependa de n.")
		}
	}
}

func lomuto(arr []int) ([]int, int) {
	a := append([]int(nil), arr...)
	pivot := a[len(a)-1]
	i := -1
	for j := 0; j < len(a)-1; j++ {
		if a[j] <= pivot {
			i++
			a[i], a[j] = a[j], a[i]
		}
	}
	a[i+1], a[len(a)-1] = a[len(a)-1], a[i+1]
	return a, i + 1
}

func heapProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(3) {
		case 0:
			i := pick(2, 15)
			return problem(
				fmt.Sprintf("Um heap binário é armazenado em um vetor indexado a partir de 1. Qual é o índice do pai do nó no índice %d?", i),
				num(i/2),
				fmt.Sprintf("O pai do índice i é floor(i/2), então o pai de %d é %d.", i, i/2))
		case 1:
			i := pick(1, 7)
			return tupleProblem(
				fmt.Sprintf("Um heap binário é armazenado em um vetor indexado a partir de 1. Dê os dois índices dos filhos do nó no índice %d, separados por uma vírgula.", i),
				fmt.Sprintf("%d,%d", 2*i, 2*i+1),
				fmt.Sprintf("Os filhos do índice i são 2i e 2i+1, então os filhos de %d são %d e %d.", i, 2*i, 2*i+1))
		default:
			n := pick(8, 63)
			return problem(
				fmt.Sprintf("Um heap binário completo contém n = %d nós. Qual é a altura do heap, contando arestas a partir da raiz?", n),
				num(floorLog2(n)),
				fmt.Sprintf("Uma árvore binária completa de altura h contém entre 2^h e 2^(h+1)-1 nós, então n = %d dá h = floor(log2 n) = %d.", n, floorLog2(n)))
		}

	case 2:
		n := pick(6, 10)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		heap := make([]int, 0, n)
		for _, v := range values {
			heap = heapInsert(heap, v)
		}
		oldRoot := heap[0]
		heap[0] = 0
		siftDown(heap, 0)
		return tupleProblem(
			fmt.Sprintf("O vetor [%s] é um max-heap válido. Sua raiz %d é substituída por 0, e então o sift-down repara o heap. Dê o vetor resultante separado por vírgulas.", nums(heapBefore(values)), oldRoot),
			nums(heap),
			fmt.Sprintf("O novo 0 é menor que ambos os filhos, então ele troca com o filho maior em cada nível até chegar a uma folha. A propriedade de heap é restaurada ao longo desse único caminho, dando [%s].", nums(heap)))

	default:
		switch rand.Intn(4) {
		case 0:
			n := pick(8, 31)
			answer := n - n/2
			return problem(
				fmt.Sprintf("Um heap binário completo contém n = %d nós. Quantas folhas ele tem?", n),
				num(answer),
				fmt.Sprintf("Os nós com filhos são os índices de 1 até floor(n/2), então as folhas são n - floor(n/2) = %d.", answer))
		case 1:
			n := pick(8, 31)
			return problem(
				fmt.Sprintf("Uma construção de heap de baixo para cima faz sift-down em cada nó interno de um heap de n nós. Para n = %d, quantas operações de sift-down ela realiza?", n),
				num(n/2),
				fmt.Sprintf("Exatamente floor(n/2) = %d nós têm pelo menos um filho, e apenas esses podem fazer sift-down. A maioria está perto da base, e é por isso que o trabalho total é O(n) em vez de O(n log n).", n/2))
		case 2:
			n := pick(8, 63)
			return problem(
				fmt.Sprintf("No pior caso, um sift-down realiza duas comparações por nível. Para um heap de n = %d nós, qual é o número máximo de comparações em um sift-down?", n),
				num(2*floorLog2(n)),
				fmt.Sprintf("O caminho tem no máximo floor(log2 %d) = %d arestas. Cada nível compara os dois filhos e depois compara o filho maior com a chave, então o limite é 2*%d = %d.", n, floorLog2(n), floorLog2(n), 2*floorLog2(n)))
		default:
			n := pick(8, 31)
			return problem(
				fmt.Sprintf("O heapsort remove o máximo de um heap de n = %d nós até que reste um elemento. Quantas operações de extrair-máximo ele realiza?", n),
				num(n-1),
				fmt.Sprintf("Cada remoção diminui o heap em um e a ordenação para no único elemento restante, então há %d remoções. Cada uma custa O(log n), o que dá o limite O(n log n) do heapsort.", n-1))
		}
	}
}

func heapBefore(values []int) []int {
	heap := make([]int, 0, len(values))
	for _, v := range values {
		heap = heapInsert(heap, v)
	}
	return heap
}

func heapInsert(heap []int, v int) []int {
	heap = append(heap, v)
	i := len(heap) - 1
	for i > 0 && heap[(i-1)/2] < heap[i] {
		heap[(i-1)/2], heap[i] = heap[i], heap[(i-1)/2]
		i = (i - 1) / 2
	}
	return heap
}

func siftDown(heap []int, i int) {
	for {
		largest := i
		left := 2*i + 1
		right := 2*i + 2
		if left < len(heap) && heap[left] > heap[largest] {
			largest = left
		}
		if right < len(heap) && heap[right] > heap[largest] {
			largest = right
		}
		if largest == i {
			return
		}
		heap[i], heap[largest] = heap[largest], heap[i]
		i = largest
	}
}
