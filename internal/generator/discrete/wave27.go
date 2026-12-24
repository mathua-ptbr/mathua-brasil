package discrete

// Wave 27 discrete mathematics: algorithms, coding theory, complexity,
// recurrences, finite sets and proof techniques. Every family answers an
// integer and publishes the parameters it drew.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave27(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"discrete.alg.quicksort":            "quicksort",
		"discrete.alg.merge_sort":           "mergesort",
		"discrete.alg.binary_search":        "binsearch",
		"discrete.alg.dijkstra":             "dijkstra",
		"discrete.alg.huffman":              "huffman",
		"discrete.alg.backtracking":         "backtrack",
		"discrete.alg.branch_bound":         "branchbound",
		"discrete.coding.entropy":           "entropy",
		"discrete.coding.convolutional":     "convolutional",
		"discrete.coding.ldpc":              "ldpc",
		"discrete.coding.bch":               "bch",
		"discrete.coding.singleton":         "singleton",
		"discrete.complexity.space":         "space",
		"discrete.complexity.hierarchy":     "hierarchy",
		"discrete.complexity.conp":          "conp",
		"discrete.complexity.pspace":        "pspace",
		"discrete.complexity.approximation": "approx",
		"discrete.complexity.fpt":           "fpt",
		"discrete.seq.homogeneous":          "homogeneous",
		"discrete.seq.characteristic":       "characteristic",
		"discrete.seq.nonhomogeneous":       "nonhomogeneous",
		"discrete.seq.zeckendorf":           "zeckendorf",
		"discrete.seq.continued_fraction":   "cf",
		"discrete.seq.ackermann":            "ackermann",
		"discrete.sets.cardinality":         "cardinality",
		"discrete.sets.cartesian":           "cartesian",
		"discrete.sets.equivalence_classes": "classes",
		"discrete.sets.lattice":             "lattice",
		"discrete.proof.invariant":          "invariant",
		"discrete.proof.diagonal":           "diagonal",
		"discrete.proof.descent":            "descent",
		"discrete.proof.constructive":       "constructive",
		"discrete.proof.nonconstructive":    "nonconstructive",
	} {
		reg.Register(id, &w27Gen{kind: kind})
	}
}

type w27Gen struct{ kind string }

func (g *w27Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "quicksort":
		return w27QuickSort(kp)
	case "mergesort":
		return w27MergeSort(kp)
	case "binsearch":
		return w27BinarySearch(kp)
	case "dijkstra":
		return w27Dijkstra(kp)
	case "huffman":
		return w27Huffman(kp)
	case "backtrack":
		return w27Backtracking(kp)
	case "branchbound":
		return w27BranchBound(kp)
	case "entropy":
		return w27Entropy(kp)
	case "convolutional":
		return w27Convolutional(kp)
	case "ldpc":
		return w27LDPC(kp)
	case "bch":
		return w27BCH(kp)
	case "singleton":
		return w27Singleton(kp)
	case "space":
		return w27Space(kp)
	case "hierarchy":
		return w27Hierarchy(kp)
	case "conp":
		return w27CoNP(kp)
	case "pspace":
		return w27PSPACE(kp)
	case "approx":
		return w27Approx(kp)
	case "fpt":
		return w27FPT(kp)
	case "homogeneous":
		return w27Homogeneous(kp)
	case "characteristic":
		return w27Characteristic(kp)
	case "nonhomogeneous":
		return w27Nonhomogeneous(kp)
	case "zeckendorf":
		return w27Zeckendorf(kp)
	case "cf":
		return w27ContinuedFraction(kp)
	case "ackermann":
		return w27Ackermann(kp)
	case "cardinality":
		return w27Cardinality(kp)
	case "cartesian":
		return w27Cartesian(kp)
	case "classes":
		return w27Classes(kp)
	case "lattice":
		return w27Lattice(kp)
	case "invariant":
		return w27Invariant(kp)
	case "diagonal":
		return w27Diagonal(kp)
	case "descent":
		return w27Descent(kp)
	case "constructive":
		return w27Constructive(kp)
	case "nonconstructive":
		return w27Nonconstructive(kp)
	}
	return w27P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w27N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w27P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w27I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w27Pow(b, e int) int {
	out := 1
	for i := 0; i < e; i++ {
		out *= b
	}
	return out
}

func w27CeilLog2(n int) int {
	out := 0
	v := 1
	for v < n {
		v *= 2
		out++
	}
	return out
}

func w27QuickSort(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O pior caso do quicksort em %d elementos compara cada par. Quantas comparações são essas?", n), strconv.Itoa(n*(n-1)/2), "Cada par é comparado uma vez.", f)
	case 2:
		return w27P(o, fmt.Sprintf("O quicksort balanceado em %d elementos recursa até qual profundidade na base dois?", n), strconv.Itoa(w27CeilLog2(n)), "Dividindo pela metade até restar um elemento.", f)
	default:
		return w27P(o, fmt.Sprintf("A recursão do pior caso do quicksort em %d elementos tem qual profundidade de pilha?", n), strconv.Itoa(n), "O pior caso remove um elemento por nível.", f)
	}
}

func w27MergeSort(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O mergesort em %d elementos tem quantos níveis de divisão pela metade?", n), strconv.Itoa(w27CeilLog2(n)), "Cada nível divide o tamanho do problema pela metade.", f)
	case 2:
		return w27P(o, fmt.Sprintf("O mergesort em %d elementos realiza quantas intercalações no total?", n), strconv.Itoa(n-1), "Cada intercalação reduz o número de sequências em um.", f)
	default:
		return w27P(o, fmt.Sprintf("O mergesort em %d elementos copia quantos elementos por nível?", n), strconv.Itoa(n), "Cada nível percorre todos os elementos uma vez.", f)
	}
}

func w27BinarySearch(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("A busca binária em %d itens ordenados precisa de no máximo quantas comparações?", n), strconv.Itoa(w27CeilLog2(n)), "Cada comparação divide o intervalo pela metade.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma busca binária divide pela metade um intervalo de %d itens. Quantas divisões pela metade são necessárias no pior caso?", n), strconv.Itoa(w27CeilLog2(n)), "O intervalo se reduz a um único item.", f)
	default:
		return w27P(o, fmt.Sprintf("A busca binária em um vetor de %d itens pode retornar qual maior índice?", n), strconv.Itoa(n-1), "Os índices começam em zero.", f)
	}
}

func w27Dijkstra(o int) generator.Problem {
	n := w27N(2, 60)
	m := w27N(1, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "m", m)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O algoritmo de Dijkstra tem %d vértices para finalizar. Quantos vértices são extraídos?", n), strconv.Itoa(n), "Cada vértice é extraído uma vez.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um grafo processado por Dijkstra tem %d arestas. Quantos relaxamentos de aresta ele pode tentar?", m), strconv.Itoa(m), "Cada aresta é relaxada a partir de seu extremo já fixado.", f)
	default:
		return w27P(o, fmt.Sprintf("O algoritmo de Dijkstra fixa %d vértices um de cada vez. Quantos passos de fixação existem?", n), strconv.Itoa(n), "Um passo por vértice.", f)
	}
}

func w27Huffman(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um código de Huffman tem %d símbolos. Quantos nós folha tem sua árvore?", n), strconv.Itoa(n), "Uma folha por símbolo.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma árvore de Huffman com %d folhas tem quantos nós internos?", n), strconv.Itoa(n-1), "Uma árvore binária com L folhas tem L-1 nós internos.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma árvore de Huffman com %d folhas tem quantos nós no total?", n), strconv.Itoa(2*n-1), "Folhas mais nós internos.", f)
	}
}

func w27Backtracking(o int) generator.Problem {
	n := w27N(2, 60)
	k := w27N(2, 12)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O backtracking busca em uma árvore de decisão de profundidade %d. Qual é a profundidade da recursão?", n), strconv.Itoa(n), "Um nível por decisão.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma árvore de busca tem profundidade %d e %d escolhas por nível. Quantas folhas ela tem?", n, k), strconv.Itoa(w27Pow(k, n)), "Cada nível multiplica as folhas.", f)
	default:
		return w27P(o, fmt.Sprintf("Um ponto de decisão oferece %d escolhas. Quantos ramos saem dele?", k), strconv.Itoa(k), "Um ramo por escolha.", f)
	}
}

func w27BranchBound(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O branch and bound explora uma árvore de profundidade %d e poda um ramo por nível. Quantos níveis são explorados?", n), strconv.Itoa(n), "Cada nível é visitado antes da poda.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um nó de branch-and-bound tem %d filhos. Quantos limitantes são avaliados?", n), strconv.Itoa(n), "Um limitante por filho.", f)
	default:
		return w27P(o, fmt.Sprintf("Um limitante poda uma subárvore na profundidade %d. Qual é o menor número de nós que esse limitante pode remover?", n), "1", "Uma subárvore podada contém sua raiz.", f)
	}
}

func w27Entropy(o int) generator.Problem {
	return w2gEntropy(o)
}

func w27Convolutional(o int) generator.Problem {
	k := w27N(2, 12)
	f := map[string]string{}
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um código convolucional tem comprimento de restrição %d. Quantos bits de entrada influenciam uma janela de saída?", k), strconv.Itoa(k), "O comprimento de restrição conta a janela.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um codificador convolucional tem memória %d. Quantos bits de entrada anteriores são retidos?", k), strconv.Itoa(k), "Memória é o número de bits armazenados.", f)
	default:
		return w27P(o, fmt.Sprintf("Um codificador com %d bits de memória tem quantos estados?", k), strconv.Itoa(w27Pow(2, k)), "Cada bit de memória dobra os estados.", f)
	}
}

func w27LDPC(o int) generator.Problem {
	n := w27N(6, 60)
	m := w27N(2, 30)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "m", m)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um código LDPC tem %d linhas de verificação de paridade. Quantas verificações são realizadas?", m), strconv.Itoa(m), "Uma verificação por linha.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um código de comprimento de bloco %d tem %d verificações de paridade. Quantos bits de informação restam?", n, m), strconv.Itoa(n-m), "Os bits de informação são o comprimento do bloco menos as verificações.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma matriz de verificação de paridade tem %d linhas. Quantas equações de paridade ela representa?", m), strconv.Itoa(m), "Uma equação por linha.", f)
	}
}

func w27BCH(o int) generator.Problem {
	t := w27N(1, 30)
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "t", t)
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um código BCH corrige %d erros. Quantos erros ele pode corrigir por bloco?", t), strconv.Itoa(t), "A distância de projeto fornece a quantidade de correção.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um código BCH com distância de projeto %d usa quantos símbolos de paridade no mínimo?", 2*t+1), strconv.Itoa(2*t), "A distância mínima excede o dobro da quantidade de correção.", f)
	default:
		return w27P(o, fmt.Sprintf("Um código BCH tem comprimento de bloco %d. Quantos símbolos há em um bloco?", n), strconv.Itoa(n), "O comprimento do bloco conta os símbolos.", f)
	}
}

func w27Singleton(o int) generator.Problem {
	n := w27N(3, 60)
	k := w27N(1, 29)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("A cota de Singleton para um código de comprimento %d com %d símbolos de informação dá distância no máximo igual a qual valor?", n, k), strconv.Itoa(n-k+1), "A cota é n-k+1.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um código de comprimento %d carrega %d símbolos de informação. Quantos símbolos redundantes ele tem?", n, k), strconv.Itoa(n-k), "A redundância é a diferença.", f)
	default:
		return w27P(o, fmt.Sprintf("Um código MDS de comprimento %d atinge a cota de Singleton com igualdade. Quantos símbolos separam a distância da redundância?", n), "1", "A distância é igual à redundância mais um.", f)
	}
}

func w27Space(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um algoritmo armazena %d valores. Quantas células sua memória de trabalho usa?", n), strconv.Itoa(n), "Uma célula por valor.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um algoritmo de espaço logarítmico executa sobre uma entrada de tamanho %d. Qual é o logaritmo na base dois arredondado para cima?", n), strconv.Itoa(w27CeilLog2(n)), "O espaço logarítmico conta bits.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma entrada de %d bits é lida uma vez. Quantos bits de entrada devem ser armazenados?", n), strconv.Itoa(n), "Algoritmos de streaming mantêm a entrada apenas uma vez.", f)
	}
}

func w27Hierarchy(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O teorema da hierarquia de tempo compara o tempo %d com o tempo %d log %d. Quantos fatores logarítmicos são adicionados?", n, n, n), "1", "Um fator logarítmico separa as classes.", f)
	case 2:
		return w27P(o, fmt.Sprintf("O teorema da hierarquia de tempo separa duas classes de tempo no tamanho de entrada %d. Quantas classes ele compara?", n), "2", "O teorema compara uma classe de tempo menor e uma maior.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma separação no tamanho de entrada %d é estrita quando o limite maior excede o menor. Digite 1 quando as classes são distintas.", n), "1", "Mais tempo compra estritamente mais problemas.", f)
	}
}

func w27CoNP(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma linguagem em coNP tem complementos cujos certificados são verificados para %d entradas. Quantas linguagens são complementadas?", n), strconv.Itoa(n), "Um complemento por linguagem.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um certificado coNP para uma entrada de tamanho %d é verificado em quantas passagens sobre o certificado?", n), "1", "A verificação é uma passagem polinomial.", f)
	default:
		return w27P(o, fmt.Sprintf("coNP é a classe complementar de NP para uma entrada de tamanho %d. Quantas classes são emparelhadas nessa definição?", n), "2", "NP e coNP são duas classes.", f)
	}
}

func w27PSPACE(o int) generator.Problem {
	k := w27N(1, 12)
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "k", k)
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma máquina de espaço polinomial usa n elevado a %d células sobre entrada de tamanho %d. Qual é o expoente?", k, n), strconv.Itoa(k), "O expoente é fixo.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma fórmula booleana quantificada com %d alternâncias de quantificadores é avaliada em espaço polinomial. Quantos tipos de alternância existem?", k), "2", "Os quantificadores são universais ou existenciais.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma computação em PSPACE com tamanho de entrada %d tem um limite polinomial de grau %d. Quantos termos o polinômio pode ter no máximo?", n, k), strconv.Itoa(k+1), "Um polinômio de grau k tem k+1 coeficientes.", f)
	}
}

func w27Approx(o int) generator.Problem {
	r := w27N(2, 30)
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "r", r)
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma garantia de aproximação é um fator de %d. Qual fator multiplica o ótimo?", r), strconv.Itoa(r), "A garantia é a razão.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma 2-aproximação em uma instância com %d itens retorna um valor dentro de qual fator do ótimo?", n), "2", "O fator é fixado pelo algoritmo.", f)
	default:
		return w27P(o, fmt.Sprintf("Um esquema com razão de aproximação %d é executado em %d instâncias. Quantas razões são calculadas?", n, n), strconv.Itoa(n), "Uma razão por instância.", f)
	}
}

func w27FPT(o int) generator.Problem {
	k := w27N(1, 12)
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "k", k)
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um algoritmo FPT é executado em f(k) n^c com parâmetro %d. Qual é o valor do parâmetro?", k), strconv.Itoa(k), "O parâmetro é k.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um tempo de execução FPT de f(%d) n^c confina o custo exponencial ao parâmetro. Qual é o parâmetro?", k), strconv.Itoa(k), "O expoente é uma função de k.", f)
	default:
		return w27P(o, fmt.Sprintf("Um algoritmo FPT em %d vértices com parâmetro %d tem grau polinomial c. Quantos fatores constantes multiplicam o polinômio?", n, k), "1", "O fator polinomial é n elevado a uma potência constante.", f)
	}
}

func w27Homogeneous(o int) generator.Problem {
	k := w27N(1, 12)
	f := map[string]string{}
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma relação de recorrência linear homogênea tem %d termos anteriores. Qual é a sua ordem?", k), strconv.Itoa(k), "A ordem conta os termos anteriores.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma recorrência homogênea de ordem %d precisa de quantas condições iniciais?", k), strconv.Itoa(k), "Uma condição por ordem.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma recorrência homogênea de ordem %d tem um polinômio característico de qual grau?", k), strconv.Itoa(k), "O grau característico é igual à ordem.", f)
	}
}

func w27Characteristic(o int) generator.Problem {
	r := w27N(1, 12)
	m := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "r", r)
	w27I(f, "m", m)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um polinômio característico tem %d raízes distintas. Quantas soluções exponenciais independentes ele fornece?", r), strconv.Itoa(r), "Uma solução por raiz distinta.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma raiz de multiplicidade %d contribui com um fator polinomial de qual grau?", m), strconv.Itoa(m-1), "A multiplicidade m dá grau m-1.", f)
	default:
		return w27P(o, fmt.Sprintf("Um polinômio característico de grau %d tem quantas raízes contadas com multiplicidade?", r), strconv.Itoa(r), "O grau conta as raízes com multiplicidade.", f)
	}
}

func w27Nonhomogeneous(o int) generator.Problem {
	k := w27N(1, 12)
	d := w27N(1, 12)
	f := map[string]string{}
	w27I(f, "k", k)
	w27I(f, "d", d)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma recorrência não homogênea de ordem %d tem quantas soluções particulares em sua solução geral?", k), "1", "Uma solução particular é adicionada à parte homogênea.", f)
	case 2:
		return w27P(o, fmt.Sprintf("A parte homogênea de uma recorrência tem ordem %d. Quantas constantes arbitrárias ela contém?", k), strconv.Itoa(k), "Uma constante por ordem.", f)
	default:
		return w27P(o, fmt.Sprintf("Um termo forçante é um polinômio de grau %d. Quantos coeficientes tem a solução tentativa?", d), strconv.Itoa(d+1), "Um polinômio de grau d tem d+1 coeficientes.", f)
	}
}

func w27Zeckendorf(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma representação de Zeckendorf usa %d números de Fibonacci. Quantas parcelas existem?", n), strconv.Itoa(n), "Uma parcela por número escolhido.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma representação de Zeckendorf de %d usa números de Fibonacci não consecutivos. Quantos pares consecutivos podem aparecer?", n), "0", "Dois números escolhidos não são adjacentes.", f)
	default:
		return w27P(o, fmt.Sprintf("Todo inteiro positivo no máximo %d tem quantas representações de Zeckendorf?", n), "1", "A representação é única.", f)
	}
}

func w27ContinuedFraction(o int) generator.Problem {
	n := w27N(1, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma fração continuada é truncada após %d termos. Quantos convergentes o truncamento produz?", n), strconv.Itoa(n), "Um convergente por termo.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma fração continuada tem %d quocientes parciais. Quantos quocientes parciais são registrados?", n), strconv.Itoa(n), "Um quociente por termo.", f)
	default:
		return w27P(o, fmt.Sprintf("Convergentes consecutivos de uma fração continuada com %d termos têm determinante de qual valor absoluto?", n), "1", "A identidade do determinante dá um.", f)
	}
}

func w27Ackermann(o int) generator.Problem {
	m := w27N(0, 3)
	n := w27N(0, 4)
	f := map[string]string{}
	w27I(f, "m", m)
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("A função de Ackermann A(%d,%d) é definida por quantos ramos recursivos?", m, n), "2", "Um ramo reduz o primeiro argumento, outro o segundo.", f)
	case 2:
		return w27P(o, fmt.Sprintf("A função de Ackermann A(%d,%d) recebe quantos argumentos?", m, n), "2", "Ackermann é uma função de dois argumentos.", f)
	default:
		return w27P(o, fmt.Sprintf("Avaliar A(%d,%d) aninha chamadas até o primeiro argumento chegar a zero. Qual valor do primeiro argumento encerra a recursão?", m, n), "0", "O caso base tem primeiro argumento zero.", f)
	}
}

func w27Cardinality(o int) generator.Problem {
	n := w27N(1, 20)
	m := w27N(1, 20)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "m", m)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um conjunto finito tem %d elementos. Quantos subconjuntos ele tem?", n), strconv.Itoa(w27Pow(2, n)), "Cada elemento está dentro ou fora.", f)
	case 2:
		return w27P(o, fmt.Sprintf("O conjunto A tem %d elementos e o conjunto B tem %d. Quantos pares ordenados A vezes B contém?", n, m), strconv.Itoa(n*m), "Multiplique os tamanhos.", f)
	default:
		return w27P(o, fmt.Sprintf("Um conjunto finito tem %d elementos. Qual é a sua cardinalidade?", n), strconv.Itoa(n), "A cardinalidade conta os elementos.", f)
	}
}

func w27Cartesian(o int) generator.Problem {
	n := w27N(1, 20)
	m := w27N(1, 20)
	f := map[string]string{}
	w27I(f, "n", n)
	w27I(f, "m", m)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um conjunto produto é construído a partir de conjuntos de tamanhos %d e %d. Quantos pares ele contém?", n, m), strconv.Itoa(n*m), "O produto tem n vezes m pares.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um par ordenado construído a partir de um conjunto de tamanho %d tem quantas coordenadas?", n), "2", "Um par tem duas coordenadas.", f)
	default:
		return w27P(o, fmt.Sprintf("O conjunto das partes de um produto de tamanho %d tem quantos membros?", n*m), strconv.Itoa(w27Pow(2, n*m)), "Um conjunto de tamanho k tem 2^k subconjuntos.", f)
	}
}

func w27Classes(o int) generator.Problem {
	k := w27N(2, 30)
	f := map[string]string{}
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um conjunto é particionado em %d classes de equivalência. Quantas classes existem?", k), strconv.Itoa(k), "A partição lista todas as classes.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma relação de equivalência particiona seu conjunto em %d blocos. Quantas partes a partição tem?", k), strconv.Itoa(k), "Uma parte por classe.", f)
	default:
		return w27P(o, fmt.Sprintf("Todo elemento de um conjunto com %d classes está relacionado consigo mesmo. Quantos pares reflexivos por elemento?", k), "1", "A reflexividade relaciona um elemento consigo mesmo uma vez.", f)
	}
}

func w27Lattice(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um reticulado tem %d elementos. Quantos elementos pertencem a ele?", n), strconv.Itoa(n), "A ordem é a contagem de elementos.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Cada par em um reticulado de %d elementos tem um ínfimo e um supremo. Quantas operações binárias isso define?", n), "2", "Ínfimo e supremo são duas operações.", f)
	default:
		return w27P(o, fmt.Sprintf("Um reticulado limitado tem %d limites. Quantos limites existem?", n), "2", "Um mínimo e um máximo.", f)
	}
}

func w27Invariant(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Um invariante de laço é verificado antes e depois de cada uma das %d iterações. Quantas verificações isso faz?", n), strconv.Itoa(2*n), "Duas verificações por iteração.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um invariante de laço vale inicialmente e após cada uma das %d iterações. Quantos estados invariantes são provados?", n+1), strconv.Itoa(n+1), "O estado inicial mais um por iteração.", f)
	default:
		return w27P(o, fmt.Sprintf("Um invariante é preservado por cada um dos %d corpos de laço. Quantos passos de preservação são provados?", n), strconv.Itoa(n), "Um passo por iteração.", f)
	}
}

func w27Diagonal(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("O argumento diagonal de Cantor altera o %d-ésimo dígito do %d-ésimo número listado. Quantos dígitos são inspecionados?", n, n), strconv.Itoa(n), "Um dígito por número listado.", f)
	case 2:
		return w27P(o, fmt.Sprintf("A construção diagonal difere de uma listagem de %d números em quantas posições?", n), strconv.Itoa(n), "Ela difere em todas as posições diagonais.", f)
	default:
		return w27P(o, fmt.Sprintf("O argumento de Cantor com %d números listados mostra que os reais não podem ser listados. Digite 1 quando os reais são não enumeráveis.", n), "1", "Nenhuma listagem esgota os reais.", f)
	}
}

func w27Descent(o int) generator.Problem {
	k := w27N(1, 60)
	f := map[string]string{}
	w27I(f, "k", k)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma prova por descida infinita constrói uma sequência estritamente decrescente de %d números naturais. Quantos passos ela pode descer?", k), strconv.Itoa(k), "Ela desce enquanto permanece não negativa.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma sequência estritamente decrescente de %d números naturais tem quantas caudas infinitas?", k), "0", "A boa ordenação proíbe uma descida infinita.", f)
	default:
		return w27P(o, fmt.Sprintf("Um argumento de descida reduz o contraexemplo após %d passos. Quantos passos são dados antes da contradição?", k), strconv.Itoa(k), "Uma redução por passo.", f)
	}
}

func w27Constructive(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma prova construtiva exibe uma testemunha para cada um dos %d casos. Quantas testemunhas são produzidas?", n), strconv.Itoa(n), "Uma testemunha por caso.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Uma prova construtiva de existência constrói %d objetos. Quantos objetos são construídos?", n), strconv.Itoa(n), "A prova constrói cada objeto.", f)
	default:
		return w27P(o, fmt.Sprintf("Uma construção executa por %d passos e retorna um objeto. Quantos objetos são retornados?", n), "1", "O algoritmo retorna uma única testemunha.", f)
	}
}

func w27Nonconstructive(o int) generator.Problem {
	n := w27N(2, 60)
	f := map[string]string{}
	w27I(f, "n", n)
	switch o {
	case 1:
		return w27P(o, fmt.Sprintf("Uma prova não construtiva mostra a existência por contradição sobre %d casos. Quantas testemunhas são exibidas?", n), "0", "A existência é mostrada sem uma testemunha.", f)
	case 2:
		return w27P(o, fmt.Sprintf("Um argumento não construtivo assume a negação e deriva uma contradição em %d passos. Quantas contradições são derivadas?", n), "1", "Uma única contradição é suficiente.", f)
	default:
		return w27P(o, fmt.Sprintf("Um argumento de contagem mostra que %d objetos não podem todos evitar uma propriedade. Quantos objetos devem ter a propriedade no mínimo?", n), "1", "Pelo menos um objeto a tem.", f)
	}
}
