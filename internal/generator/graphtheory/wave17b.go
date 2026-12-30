package graphtheory

// Wave 17, second file: colouring refinements and spectral invariants.

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave17Rest(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"graph.choosability":         "choosability",
		"graph.grundy":               "grundy",
		"graph.achromatic":           "achromatic",
		"graph.fractional_coloring":  "fractional",
		"graph.circular_coloring":    "circular",
		"graph.defective_coloring":   "defective",
		"graph.acyclic_coloring":     "acyclic",
		"graph.total_coloring":       "total",
		"graph.hadwiger_number":      "hadwiger",
		"graph.complete_coloring":    "complete_coloring",
		"graph.incidence":            "incidence",
		"graph.normalized_laplacian": "normalized",
		"graph.signless_laplacian":   "signless",
		"graph.interlacing":          "interlacing",
		"graph.closed_walks":         "closed_walks",
		"graph.expander_mixing":      "expander",
		"graph.cheeger":              "cheeger",
		"graph.heat_kernel":          "heat",
		"graph.distance_matrix":      "distance",
		"graph.energy":               "energy",
		"graph.rotation_system":      "rotation",
		"graph.nonorientable_genus":  "nonorientable",
		"graph.toroidal":             "toroidal",
		"graph.one_planar":           "one_planar",
		"graph.book_embedding":       "book",
		"graph.page_number":          "page",
		"graph.queue_number":         "queue",
		"graph.bandwidth":            "bandwidth",
		"graph.planar_separator":     "separator",
		"graph.apex":                 "apex",
	} {
		reg.Register(id, &w17Gen{kind: kind})
	}
}

func w17RestGenerate(kind string, kp int) generator.Problem {
	switch kind {
	case "choosability":
		return w17Choosability(kp)
	case "grundy":
		return w17Grundy(kp)
	case "achromatic":
		return w17Achromatic(kp)
	case "fractional":
		return w17Fractional(kp)
	case "circular":
		return w17Circular(kp)
	case "defective":
		return w17Defective(kp)
	case "acyclic":
		return w17Acyclic(kp)
	case "total":
		return w17Total(kp)
	case "hadwiger":
		return w17Hadwiger(kp)
	case "complete_coloring":
		return w17CompleteColoring(kp)
	case "incidence":
		return w17Incidence(kp)
	case "normalized":
		return w17Normalized(kp)
	case "signless":
		return w17Signless(kp)
	case "interlacing":
		return w17Interlacing(kp)
	case "closed_walks":
		return w17ClosedWalks(kp)
	case "expander":
		return w17Expander(kp)
	case "cheeger":
		return w17Cheeger(kp)
	case "heat":
		return w17Heat(kp)
	case "distance":
		return w17Distance(kp)
	case "energy":
		return w17Energy(kp)
	case "rotation":
		return w17Rotation(kp)
	case "nonorientable":
		return w17Nonorientable(kp)
	case "toroidal":
		return w17Toroidal(kp)
	case "one_planar":
		return w17OnePlanar(kp)
	case "book":
		return w17Book(kp)
	case "page":
		return w17Page(kp)
	case "queue":
		return w17Queue(kp)
	case "bandwidth":
		return w17Bandwidth(kp)
	case "separator":
		return w17Separator(kp)
	case "apex":
		return w17Apex(kp)
	}
	return w17Handshake(kp)
}

// ---------------------------------------------------------------------------
// Colouring refinements
// ---------------------------------------------------------------------------

func w17Choosability(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é a escolhabilidade do grafo completo K_%d?", n),
			n,
			"Todas as listas podem ser idênticas, então a escolhabilidade é igual ao número cromático n.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		k := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("Qual é a escolhabilidade do ciclo par C_%d?", 2*k),
			2,
			"Duas cores sempre bastam a partir de listas de dois elementos em um ciclo par.",
			map[string]string{"k": strconv.Itoa(k)})
	default:
		k := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("Qual é a escolhabilidade do ciclo ímpar C_%d?", 2*k+1),
			3,
			"Listas de dois elementos podem falhar em um ciclo ímpar, e três cores sempre bastam.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Grundy(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Grundy do grafo completo K_%d?", n),
			n,
			"Qualquer que seja a ordem, cada vértice vê todas as cores anteriores, então uma nova cor é usada a cada vez.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 16)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Grundy de um caminho com %d vértices?", n),
			2,
			"Uma ordem que visita um vértice interno antes de seus vizinhos pode forçar duas cores, e nenhuma ordem força uma terceira.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Grundy de K_%d com uma aresta removida?", n),
			n-1,
			"Uma ordem gulosa pode forçar n-1 cores, e a aresta ausente impede a última.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Achromatic(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número acromático do grafo completo K_%d?", n),
			n,
			"Cada classe de cor é um único vértice, e todo par de classes se encontra em uma aresta.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é o número acromático de um caminho com %d vértices?", n),
			(n+1)/2,
			"Emparelhe os vértices em classes de cor de tamanho no máximo dois, e todo par de classes pode ser arranjado para se encontrar em uma aresta.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é o número acromático da estrela K(1,%d)?", n),
			2,
			"O centro e uma folha formam uma classe, as folhas restantes outra, e as duas classes são ligadas por uma aresta.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Fractional(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático fracionário do grafo completo K_%d?", n),
			n,
			"Todo conjunto independente é um único vértice, então cobrir cada vértice custa uma unidade.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		k := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("O ciclo ímpar C_%d tem número cromático fracionário (2k+1)/k. Qual é o denominador na forma irredutível?", 2*k+1),
			k,
			"A fração (2k+1)/k já está reduzida porque o numerador excede o dobro do denominador em uma unidade.",
			map[string]string{"k": strconv.Itoa(k)})
	default:
		m := w17N(2, 10)
		n := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático fracionário do grafo bipartido completo K(%d,%d)?", m, n),
			2,
			"Os dois lados são conjuntos independentes, e cobrir ambos custa exatamente dois.",
			map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n)})
	}
}

func w17Circular(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("O número cromático circular de C_%d é (2k+1)/k. Qual é o numerador?", 2*k+1),
			2*k+1,
			"A circunferência é o numerador e a lacuna é o denominador.",
			map[string]string{"k": strconv.Itoa(k)})
	case 2:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático circular do grafo completo K_%d?", n),
			n,
			"Vértices adjacentes precisam de todas as lacunas, então a razão atinge o número cromático inteiro.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		k := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático circular do ciclo par C_%d?", 2*k),
			2,
			"Um ciclo par é bipartido e tem número cromático circular dois.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Defective(kp int) generator.Problem {
	delta := w17N(3, 12)
	d := w17N(1, 4)
	switch kp {
	case 1:
		return w17P(kp,
			fmt.Sprintf("Um grafo tem grau máximo %d. Quantas cores a (k,d)-coloração gulosa com defeito %d precisa?", delta, d),
			w17CeilDiv(delta+1, d+1),
			"Escolha k de modo que k(d+1) atinja delta+1.",
			map[string]string{"delta": strconv.Itoa(delta), "d": strconv.Itoa(d)})
	case 2:
		n := 2 * w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Uma coloração defeituosa de %d vértices permite no máximo %d vizinhos de mesma cor por vértice. Qual é o maior número possível de arestas monocromáticas?", n, d),
			n*d/2,
			"Cada classe de cor tem grau máximo d, então contribui com no máximo n_c d/2 arestas, e a soma é nd/2.",
			map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d)})
	default:
		k := w17N(2, 6)
		return w17P(kp,
			fmt.Sprintf("Com %d cores e defeito %d, qual é o maior grau máximo que o limite guloso cobre?", k, d),
			k*(d+1)-1,
			"A condição é k(d+1) pelo menos delta+1, então o maior delta é k(d+1)-1.",
			map[string]string{"k": strconv.Itoa(k), "d": strconv.Itoa(d)})
	}
}

func w17Acyclic(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático acíclico de uma árvore com %d vértices?", n),
			2,
			"Duas cores tornam cada classe de cor independente, e sua união é a árvore inteira, que é uma floresta.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático acíclico do grafo completo K_%d?", n),
			n,
			"Quaisquer duas classes de cor se encontram em no máximo uma aresta, então cada vértice precisa de sua própria cor.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 16)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático acíclico do ciclo C_%d?", n),
			3,
			"Duas cores tornam o ciclo inteiro bicromático, então uma terceira cor é necessária para quebrá-lo.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Total(kp int) generator.Problem {
	switch kp {
	case 1:
		delta := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem grau máximo %d. Qual é o limite inferior do seu número cromático total?", delta),
			delta+1,
			"O vértice e suas arestas incidentes formam uma clique de conflito de tamanho delta+1.",
			map[string]string{"delta": strconv.Itoa(delta)})
	case 2:
		n := w17N(4, 12)
		answer := n
		if n%2 == 0 {
			answer = n + 1
		}
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático total do grafo completo K_%d?", n),
			answer,
			"Um grafo completo ímpar atinge n, e um par precisa de n+1 porque as cores das arestas não podem ser emparelhadas.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 16)
		return w17P(kp,
			fmt.Sprintf("Qual é o número cromático total de um caminho com %d vértices?", n),
			3,
			"Os dois vértices finais e suas arestas incidentes já forçam três cores, e três são suficientes.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Hadwiger(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Hadwiger do grafo completo K_%d?", n),
			n,
			"O grafo já é um grafo completo, então seu maior menor completo é ele mesmo.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 16)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Hadwiger do ciclo C_%d?", n),
			3,
			"Contrair um caminho deixa um triângulo, e nenhum ciclo tem um menor K_4.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 18)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de Hadwiger de uma árvore com %d vértices?", n),
			2,
			"Contrair arestas de uma árvore produz outra árvore, e o maior menor completo é uma única aresta.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17CompleteColoring(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Uma coloração completa tem %d classes de cor. Quantas arestas entre classes são necessárias no mínimo?", k),
			w17C2(k),
			"Cada par de classes precisa de uma aresta, então conte os pares.",
			map[string]string{"k": strconv.Itoa(k)})
	case 2:
		m := w17N(6, 60)
		k := 0
		for (k+1)*k/2 <= m {
			k++
		}
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Qual é o maior número de classes que uma coloração completa pode ter?", m),
			k,
			"Cada par de classes precisa de uma aresta, então o número de classes é limitado por k escolha dois no máximo m.",
			map[string]string{"m": strconv.Itoa(m)})
	default:
		k := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Refinar uma coloração para %d classes exige pelo menos quantas arestas dentro do grafo?", k),
			w17C2(k),
			"A completude exige uma aresta para cada par de classes.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

// ---------------------------------------------------------------------------
// Spectral graph theory
// ---------------------------------------------------------------------------

func w17Incidence(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 12)
		m := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d vértices e %d arestas. Quantas entradas tem sua matriz de incidência?", n, m),
			n*m,
			"A matriz de incidência tem uma linha por vértice e uma coluna por aresta.",
			map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m)})
	case 2:
		m := w17N(3, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Quantos dardos ele tem?", m),
			2*m,
			"Cada aresta tem dois dardos, um em cada direção.",
			map[string]string{"m": strconv.Itoa(m)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Um grafo conexo tem %d vértices. Qual é o posto de sua matriz de incidência sobre os reais?", n),
			n-1,
			"A matriz de incidência de um grafo conexo tem posto n-1, com o vetor de todos uns em seu espaço nulo.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Normalized(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("A laplaciana normalizada de um grafo com %d vértices tem traço n. Qual é a soma de seus autovalores?", n),
			n,
			"O traço é a soma dos autovalores, e é igual ao número de vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		c := w17N(1, 9)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d componentes conexas. Quantos autovalores nulos tem sua laplaciana normalizada?", c),
			c,
			"Cada componente contribui com exatamente um autovalor nulo.",
			map[string]string{"c": strconv.Itoa(c)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("O grafo completo K_%d tem segundo autovalor normalizado n/(n-1). Quanto é (n-1) vezes esse autovalor?", n),
			n,
			"Multiplique n/(n-1) por n-1 para recuperar n.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Signless(kp int) generator.Problem {
	switch kp {
	case 1:
		m := w17N(3, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Qual é o traço de sua laplaciana sem sinal?", m),
			2*m,
			"O traço é a soma dos graus, que é o dobro do número de arestas.",
			map[string]string{"m": strconv.Itoa(m)})
	case 2:
		d := w17N(1, 12)
		return w17P(kp,
			fmt.Sprintf("Um vértice tem grau %d. Qual é a soma correspondente da linha da laplaciana sem sinal?", d),
			d,
			"A laplaciana sem sinal é D+A, e cada linha soma o grau.",
			map[string]string{"d": strconv.Itoa(d)})
	default:
		n := w17N(4, 16)
		return w17P(kp,
			fmt.Sprintf("Um grafo bipartido conexo tem %d vértices. Quantos autovalores nulos tem sua laplaciana sem sinal?", n),
			1,
			"A bipartição faz o menor autovalor sem sinal ser zero, e a conexidade o torna simples.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Interlacing(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Quantos autovalores de adjacência tem um grafo com %d vértices?", n),
			n,
			"A matriz de adjacência é n por n, então tem n autovalores contados com multiplicidade.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(5, 16)
		k := w17N(1, n-2)
		return w17P(kp,
			fmt.Sprintf("Excluir %d vértices de um grafo com %d vértices deixa quantos autovalores de adjacência?", k, n),
			n-k,
			"O subgrafo induzido tem um autovalor por vértice restante.",
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)})
	default:
		k := w17N(1, 8)
		return w17P(kp,
			fmt.Sprintf("Após excluir %d vértices, o i-ésimo autovalor do subgrafo fica entre quais dois índices do espectro do grafo original?", k),
			k+1,
			"O entrelaçamento desloca o índice superior em k, então lambda_i do subgrafo é no máximo lambda_(i+k) do original.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17ClosedWalks(kp int) generator.Problem {
	switch kp {
	case 1:
		m := w17N(3, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Quantos passeios fechados de comprimento dois ele tem?", m),
			2*m,
			"Cada aresta sustenta dois passeios fechados de comprimento dois, um começando em cada direção.",
			map[string]string{"m": strconv.Itoa(m)})
	case 2:
		t := w17N(1, 10)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d triângulos. Quantos passeios fechados de comprimento três ele tem?", t),
			6*t,
			"Cada triângulo sustenta três vértices iniciais e duas direções.",
			map[string]string{"t": strconv.Itoa(t)})
	default:
		d := w17N(1, 12)
		return w17P(kp,
			fmt.Sprintf("Um vértice tem grau %d. Quantos passeios de comprimento dois começam nele?", d),
			d,
			"Um passeio de dois passos retorna ao vértice inicial através de um de seus d vizinhos.",
			map[string]string{"d": strconv.Itoa(d)})
	}
}

func w17Expander(kp int) generator.Problem {
	switch kp {
	case 1:
		n := 4 * w17N(2, 8)
		d := 2 * w17N(1, 6)
		return w17P(kp,
			fmt.Sprintf("Um grafo %d-regular com %d vértices tem conjuntos S e T de tamanho %d cada. Qual é o número esperado de arestas entre eles?", d, n, n/2),
			d*n/4,
			"A contagem esperada é d vezes o produto dos tamanhos dos conjuntos dividido por n.",
			map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d)})
	case 2:
		lambda := w17N(1, 4)
		s := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Dois conjuntos de tamanho %d cada se intersectam em no máximo lambda vezes a raiz quadrada do produto de seus tamanhos. Com lambda %d, qual é esse limite?", s, lambda),
			lambda*s,
			"A raiz quadrada de s ao quadrado é s, então o limite é lambda vezes s.",
			map[string]string{"lambda": strconv.Itoa(lambda), "s": strconv.Itoa(s)})
	default:
		n := 4 * w17N(2, 8)
		d := 4 * w17N(1, 5)
		return w17P(kp,
			fmt.Sprintf("Um grafo %d-regular com %d vértices tem um conjunto T de %d vértices. Quantas arestas por vértice saem do conjunto em expectativa?", d, n, n/4),
			d/4,
			"O grau esperado em T é d vezes a fração de vértices em T.",
			map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d)})
	}
}

func w17Cheeger(kp int) generator.Problem {
	switch kp {
	case 1:
		n := 2 * w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("O grafo completo K_%d tem constante de Cheeger n/2. Qual é o dobro dessa constante?", n),
			n,
			"Multiplique n/2 por dois.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := 2 * w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("O conjunto que realiza a constante de Cheeger de K_%d tem qual tamanho?", n),
			n/2,
			"Corte metade dos vértices, então o lado menor tem n/2 vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		k := w17N(1, 8)
		s := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Um conjunto de %d vértices tem expansão %d. Quantas arestas de fronteira ele tem?", s, k),
			k*s,
			"A expansão é o tamanho da fronteira dividido pelo tamanho do conjunto, então multiplique de volta.",
			map[string]string{"k": strconv.Itoa(k), "s": strconv.Itoa(s)})
	}
}

func w17Heat(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("No tempo zero, o núcleo de calor em um grafo com %d vértices tem qual traço?", n),
			n,
			"O núcleo de calor é a identidade no tempo zero, cujo traço é o número de vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		h := w17N(5, 60)
		return w17P(kp,
			fmt.Sprintf("Uma função em um grafo tem calor total %d. A equação do calor conserva o calor total. Qual é o total após um longo tempo?", h),
			h,
			"A difusão move calor entre vértices, mas nunca altera o total.",
			map[string]string{"h": strconv.Itoa(h)})
	default:
		c := w17N(1, 6)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d componentes conexas. Quantos autovalores do laplaciano são zero e, portanto, quantos modos de calor estacionários existem?", c),
			c,
			"Cada componente conexa contribui com um modo estacionário constante.",
			map[string]string{"c": strconv.Itoa(c)})
	}
}

func w17Distance(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d vértices. Quantas entradas tem sua matriz de distâncias?", n),
			n*n,
			"A matriz de distâncias é quadrada, com uma linha e uma coluna por vértice.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é a soma de todas as distâncias par a par em um caminho com %d vértices?", n),
			n*(n*n-1)/6,
			"A soma clássica do caminho é n(n ao quadrado menos um) dividido por seis.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 24)
		return w17P(kp,
			fmt.Sprintf("Qual é o diâmetro de um caminho com %d vértices?", n),
			n-1,
			"Os extremos estão o mais distante possível, à distância n-1.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Energy(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é a energia do grafo completo K_%d?", n),
			2*(n-1),
			"Os autovalores são n-1 uma vez e -1 com multiplicidade n-1, então a soma dos valores absolutos é 2(n-1).",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		a := w17N(2, 6)
		b := w17N(2, 6)
		return w17P(kp,
			fmt.Sprintf("Qual é a energia do grafo bipartido completo K(%d,%d), cujos autovalores não nulos são mais e menos a raiz quadrada de mn?", a*a, b*b),
			2*a*b,
			"A raiz quadrada de a ao quadrado vezes b ao quadrado é ab, e ambos os sinais contribuem.",
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
	default:
		a := w17N(2, 8)
		b := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("Um grafo é a união disjunta de K_%d e K_%d. Qual é sua energia?", a, b),
			2*(a-1)+2*(b-1),
			"A energia é aditiva sobre uniões disjuntas, e um grafo completo contribui com duas vezes um menos que sua ordem.",
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
	}
}

// ---------------------------------------------------------------------------
// Planarity and layouts
// ---------------------------------------------------------------------------

func w17Rotation(kp int) generator.Problem {
	switch kp {
	case 1:
		m := w17N(4, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Quantos dardos seu sistema de rotação ordena?", m),
			2*m,
			"Cada aresta tem dois dardos, e o sistema de rotação ordena os dardos em cada vértice.",
			map[string]string{"m": strconv.Itoa(m)})
	case 2:
		n := w17N(4, 16)
		m := w17N(n-1, 3*n-6)
		return w17P(kp,
			fmt.Sprintf("Um grafo planar conexo tem %d vértices e %d arestas. Quantas faces tem o mergulho?", n, m),
			m-n+2,
			"A fórmula de Euler para o plano dá faces igual a arestas menos vértices mais dois.",
			map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m)})
	default:
		d := w17N(1, 12)
		return w17P(kp,
			fmt.Sprintf("Um vértice tem grau %d. Quantos dardos saem dele no sistema de rotação?", d),
			d,
			"Um dardo por aresta incidente, ordenados ciclicamente ao redor do vértice.",
			map[string]string{"d": strconv.Itoa(d)})
	}
}

func w17Nonorientable(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 16)
		m := w17N(n, 3*n)
		f := w17N(2, 12)
		return w17P(kp,
			fmt.Sprintf("Um grafo conexo sobre uma superfície não orientável tem %d vértices, %d arestas e %d faces. Quantos crosscaps a superfície tem?", n, m, f),
			2-n+m-f,
			"Resolva n-m+f=2-k para o número de crosscaps k.",
			map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m), "f": strconv.Itoa(f)})
	case 2:
		k := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("O plano projetivo tem número de crosscaps 1, e a soma conexa de %d planos projetivos soma os números de crosscaps. Qual é o número de crosscaps da soma?", k),
			k,
			"Os números de crosscaps se somam na soma conexa, então k cópias do plano projetivo dão número de crosscaps k.",
			map[string]string{"k": strconv.Itoa(k)})
	default:
		k := w17N(1, 3)
		n := w17N(4, 14)
		m := w17N(n, 3*n)
		return w17P(kp,
			fmt.Sprintf("Um grafo conexo sobre uma superfície com %d crosscaps tem %d vértices e %d arestas. Quantas faces tem o mergulho?", k, n, m),
			m-n+2-k,
			"A fórmula de Euler sobre uma superfície não orientável dá f = m-n+2-k.",
			map[string]string{"k": strconv.Itoa(k), "n": strconv.Itoa(n), "m": strconv.Itoa(m)})
	}
}

func w17Toroidal(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo toroidal simples tem %d vértices. Qual é o maior número possível de arestas?", n),
			3*n,
			"O toro dá um limite de arestas de 3n, um fator de n a mais que o limite planar.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Uma triangulação do toro tem %d vértices e atinge o limite de 3n arestas. Quantas arestas ela tem?", n),
			3*n,
			"Uma triangulação toroidal gasta todo o orçamento de 3n arestas.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 16)
		return w17P(kp,
			fmt.Sprintf("Um grafo toroidal tem %d vértices e atinge o limite de 3n arestas. Quantas faces tem o mergulho?", n),
			2*n,
			"A fórmula de Euler no toro é n-3n+f=0, então f=2n.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17OnePlanar(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 24)
		return w17P(kp,
			fmt.Sprintf("Um grafo 1-planar simples tem %d vértices. Qual é o seu número máximo de arestas?", n),
			4*n-8,
			"Planarizar cada cruzamento adiciona um vértice de grau quatro e produz o limite 4n-8.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Para %d vértices, em quanto o limite de arestas 1-planar excede o limite planar?", n),
			n-2,
			"Subtraia 3n-6 de 4n-8 para obter n-2.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 12)
		return w17P(kp,
			fmt.Sprintf("Quantas arestas tem K_%d, o grafo usado para testar o limite 1-planar?", n),
			w17C2(n),
			"Conte os pares de vértices em um grafo completo.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Book(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é a espessura de livro do grafo completo K_%d?", n),
			w17CeilDiv(n, 2),
			"O limite inferior é metade da ordem arredondada para cima, e o mesmo número de páginas é suficiente.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é a espessura de livro de um grafo outerplanar com %d vértices?", n),
			1,
			"Um grafo outerplanar cabe em uma página com todos os vértices na lombada.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		k := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("Para uma ordem par 2k com k=%d, quantas páginas K_2k precisa?", k),
			k,
			"A espessura de livro de K_n é metade da ordem arredondada para cima, que é k para n par.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Page(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de páginas de um caminho com %d vértices?", n),
			1,
			"Um caminho é outerplanar, então uma página é suficiente.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Que limite superior o número de páginas de um grafo planar com %d vértices satisfaz?", n),
			4,
			"Todo grafo planar tem número de páginas no máximo quatro, independentemente da ordem.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de páginas do grafo completo K_%d?", n),
			w17CeilDiv(n, 2),
			"O grafo completo precisa de metade da sua ordem arredondada para cima em páginas.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Queue(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de filas de um caminho com %d vértices?", n),
			1,
			"Um caminho pode ser disposto em uma linha com todas as arestas em uma única fila.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de filas de uma árvore com %d vértices?", n),
			1,
			"Árvores admitem um layout de uma fila ordenando os vértices por uma busca em profundidade.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é o número de filas do grafo completo K_%d?", n),
			n/2,
			"O grafo completo precisa da metade de sua ordem, arredondada para baixo, em filas.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Bandwidth(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é a largura de banda de um caminho com %d vértices?", n),
			1,
			"Ordenar os vértices ao longo do caminho faz com que cada aresta una posições consecutivas.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 20)
		return w17P(kp,
			fmt.Sprintf("Qual é a largura de banda de um ciclo com %d vértices?", n),
			2,
			"Dois arcos opostos ao redor do ciclo forçam alguma aresta a abranger duas posições, e dois são suficientes.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Qual é a largura de banda do grafo completo K_%d?", n),
			n-1,
			"O primeiro e o último vértices são adjacentes, então cada aresta abrange no máximo n-1 posições.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Separator(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 60)
		bound := int(math.Ceil(2 * math.Sqrt(2*float64(n))))
		return w17P(kp,
			fmt.Sprintf("O teorema do separador planar fornece um separador de no máximo 2 vezes a raiz quadrada de 2n. Para n=%d, qual é esse limite arredondado para cima?", n),
			bound,
			"Calcule 2 sqrt(2n) e arredonde para cima até um inteiro.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 60)
		return w17P(kp,
			fmt.Sprintf("Um separador planar deixa componentes com no máximo 2n/3 vértices. Para n=%d, qual é esse limite?", n),
			2*n/3,
			"Multiplique a ordem por dois e divida por três, arredondando para baixo.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		k := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Uma grade quadrada tem k por k vértices com k=%d. Qual tamanho de separador sua linha do meio fornece?", k),
			k,
			"Remova uma linha completa da grade, que tem k vértices.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Apex(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(5, 16)
		return w17P(kp,
			fmt.Sprintf("Quantos vértices devem ser removidos de K_%d para deixar um grafo planar?", n),
			n-4,
			"K_5 é o menor grafo completo não planar, então remover n-4 vértices deixa K_4.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(5, 16)
		return w17P(kp,
			fmt.Sprintf("Remover um vértice de K_%d deixa quantas arestas?", n),
			w17C2(n-1),
			"O grafo restante é K_(n-1), que tem (n-1)(n-2)/2 arestas.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(5, 20)
		return w17P(kp,
			fmt.Sprintf("Um grafo ápice com %d vértices remove um vértice para se tornar planar. Qual é o seu número máximo de arestas?", n),
			3*(n-1)-6,
			"O grafo planar restante tem no máximo 3(n-1)-6 arestas.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}
