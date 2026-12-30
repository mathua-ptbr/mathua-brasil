package graphtheory

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// graphBridgeKinds maps the concepts added by the 2026 content expansion to
// the question family their generator serves.
var graphBridgeKinds = map[string]string{
	"graph.hamiltonian":   "hamiltonian",
	"graph.blocks":        "blocks",
	"graph.planar_dual":   "planar_dual",
	"graph.automorphism":  "automorphism",
	"graph.girth":         "girth",
	"graph.four_color":    "four_color",
	"graph.matroid":       "matroid",
	"graph.shortest_path": "shortest_path",
	"graph.degeneracy":    "degeneracy",
	"graph.mst":           "mst",
}

type graphBridgeGen struct{ kind string }

func graphBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func graphBridgeProblem(ordinal int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		KPOrdinal:   ordinal,
		Facts:       map[string]string{"answer": answer},
	}
}

func graphFactorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func graphChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func graphMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (g *graphBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphBridgeOrdinal(ctx)
	switch g.kind {
	case "hamiltonian":
		return hamiltonianProblem(o)
	case "blocks":
		return blocksProblem(o)
	case "planar_dual":
		return planarDualProblem(o)
	case "automorphism":
		return automorphismProblem(o)
	case "girth":
		return girthProblem(o)
	case "four_color":
		return fourColorProblem(o)
	case "matroid":
		return matroidProblem(o)
	case "shortest_path":
		return shortestPathProblem(o)
	case "degeneracy":
		return degeneracyProblem(o)
	default:
		return mstProblem(o)
	}
}

func hamiltonianProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(11)
		ans := graphFactorial(n-1) / 2
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos ciclos hamiltonianos distintos tem o grafo completo K_%d? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Fixe um vértice inicial, ordene os outros %d vértices e divida por dois para a direção: %d!/2 = %d.", n-1, n-1, ans))
	case 2:
		n := 2 * (2 + rand.Intn(12))
		ans := n / 2
		return graphBridgeProblem(o,
			fmt.Sprintf("A condição de Dirac garante um ciclo hamiltoniano em um grafo simples com %d vértices quando todo vértice tem grau pelo menos qual valor? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A cota de Dirac é metade do número de vértices: %d/2 = %d.", n, ans))
	default:
		n := 3 + rand.Intn(12)
		return graphBridgeProblem(o,
			fmt.Sprintf("O grafo ciclo C_%d é ele mesmo um ciclo hamiltoniano. Quantas arestas esse ciclo hamiltoniano contém? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("Um ciclo hamiltoniano em %d vértices usa todas as %d arestas de C_%d.", n, n, n))
	}
}

func blocksProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(10)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos blocos tem uma árvore com %d vértices? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("Cada aresta de uma árvore é uma ponte e, portanto, seu próprio bloco, então as %d arestas dão %d blocos.", n-1, n-1))
	case 2:
		n := 4 + rand.Intn(9)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos vértices de corte tem o grafo caminho P_%d? (digite um número)", n),
			strconv.Itoa(n-2),
			fmt.Sprintf("Os dois extremos não são vértices de corte, e remover qualquer vértice interno desconecta o caminho: %d - 2 = %d.", n, n-2))
	default:
		n := 3 + rand.Intn(10)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos blocos tem o grafo ciclo C_%d? (digite um número)", n),
			"1",
			fmt.Sprintf("C_%d é biconexo e não tem vértice de corte, então o ciclo inteiro é um único bloco.", n))
	}
}

func planarDualProblem(o int) generator.Problem {
	v := 4 + rand.Intn(7)
	maxEdges := 3*v - 6
	e := v - 1 + rand.Intn(maxEdges-(v-1)+1)
	faces := e - v + 2
	switch o {
	case 1:
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo planar conexo tem %d vértices e %d arestas. Quantas faces tem um desenho planar? (digite um número)", v, e),
			strconv.Itoa(faces),
			fmt.Sprintf("A fórmula de Euler dá F = E - V + 2 = %d - %d + 2 = %d.", e, v, faces))
	case 2:
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo planar conexo tem %d vértices e %d arestas. Quantos vértices tem seu dual planar? (digite um número)", v, e),
			strconv.Itoa(faces),
			fmt.Sprintf("Cada face se torna um vértice do dual, e F = E - V + 2 = %d - %d + 2 = %d.", e, v, faces))
	default:
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo planar conexo tem %d vértices e %d arestas. Quantas arestas tem seu dual planar? (digite um número)", v, e),
			strconv.Itoa(e),
			fmt.Sprintf("Cada aresta do grafo original corresponde a exatamente uma aresta do dual, então o dual também tem %d arestas.", e))
	}
}

func automorphismProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(5)
		ans := graphFactorial(n)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos automorfismos tem o grafo completo K_%d? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Toda permutação dos %d vértices preserva a adjacência, então há %d! = %d automorfismos.", n, n, ans))
	case 2:
		n := 3 + rand.Intn(8)
		ans := 2 * n
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos automorfismos tem o grafo ciclo C_%d? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Há %d rotações e %d reflexões, dando 2 x %d = %d automorfismos.", n, n, n, ans))
	default:
		m := 2 + rand.Intn(4)
		n := 2 + rand.Intn(4)
		for n == m {
			n = 2 + rand.Intn(4)
		}
		ans := graphFactorial(m) * graphFactorial(n)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos automorfismos tem o grafo bipartido completo K_%d,%d? (digite um número)", m, n),
			strconv.Itoa(ans),
			fmt.Sprintf("As partes têm tamanhos diferentes, então cada parte é levada em si mesma: %d! x %d! = %d.", m, n, ans))
	}
}

func girthProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(8)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a cintura do grafo ciclo C_%d? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("O único ciclo em C_%d tem comprimento %d, então a cintura é %d.", n, n, n))
	case 2:
		m := 2 + rand.Intn(5)
		n := 2 + rand.Intn(5)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a cintura do grafo bipartido completo K_%d,%d? (digite um número)", m, n),
			"4",
			"Dois vértices em uma parte e dois na outra formam um ciclo de comprimento 4, e grafos bipartidos não têm triângulos.")
	default:
		n := 3 + rand.Intn(6)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a cintura do grafo completo K_%d? (digite um número)", n),
			"3",
			fmt.Sprintf("Quaisquer três vértices de K_%d formam um triângulo, então o ciclo mais curto tem comprimento 3.", n))
	}
}

func fourColorProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(10)
		ans := graphMin(n, 4)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual número de cores é garantido para colorir todo grafo planar simples com %d vértices? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O teorema das quatro cores garante quatro cores, mas um grafo com %d vértices não pode precisar de mais que %d.", n, ans))
	case 2:
		n := 3 + rand.Intn(5)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é o número cromático do grafo completo K_%d? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("Todo par de vértices em K_%d é adjacente, então todas as %d cores devem ser distintas.", n, n))
	default:
		n := 3 + rand.Intn(10)
		ans := 3
		if n%2 == 0 {
			ans = 2
		}
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é o número cromático do grafo ciclo C_%d? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Um ciclo par é bipartido e precisa de 2 cores; um ciclo ímpar precisa de 3. C_%d é %s, então a resposta é %d.", n, map[bool]string{true: "par", false: "ímpar"}[n%2 == 0], ans))
	}
}

func matroidProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 4 + rand.Intn(6)
		r := 2 + rand.Intn(n-3)
		ans := graphChoose(n, r)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantas bases tem o matroide uniforme U_%d,%d? (digite um número)", r, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma base é qualquer subconjunto de %d elementos do conjunto base de %d elementos, então há C(%d,%d) = %d.", r, n, n, r, ans))
	case 2:
		n := 2 + rand.Intn(9)
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo conexo tem %d vértices. Qual é o posto de seu matroide gráfico? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("O posto é o tamanho de uma árvore geradora, que é %d - 1 = %d.", n, n-1))
	default:
		r := 1 + rand.Intn(6)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é o tamanho de todo circuito no matroide uniforme U_%d,%d? (digite um número)", r, r+4),
			strconv.Itoa(r+1),
			fmt.Sprintf("Todo conjunto com no máximo %d elementos é independente, então um conjunto dependente minimal tem %d elementos.", r, r+1))
	}
}

func shortestPathProblem(o int) generator.Problem {
	switch o {
	case 1:
		a := 1 + rand.Intn(8)
		b := 1 + rand.Intn(8)
		ans := a + b
		return graphBridgeProblem(o,
			fmt.Sprintf("Em uma grade com passos unitários horizontais e verticais, qual é o comprimento do caminho mais curto de (0,0) até (%d,%d)? (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O caminho precisa de %d passos horizontais e %d verticais, totalizando %d.", a, b, ans))
	case 2:
		n := 2 + rand.Intn(5)
		weights := make([]string, n)
		total := 0
		for i := 0; i < n; i++ {
			w := 1 + rand.Intn(5)
			total += w
			weights[i] = strconv.Itoa(w)
		}
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo caminho tem pesos de arestas consecutivos %s. Qual é a distância do caminho mais curto entre seus dois extremos? (digite um número)", strings.Join(weights, ", ")),
			strconv.Itoa(total),
			fmt.Sprintf("O único caminho entre os extremos usa todas as arestas, então seu comprimento é a soma %s = %d.", strings.Join(weights, " + "), total))
	default:
		a := 1 + rand.Intn(5)
		b := 1 + rand.Intn(5)
		ans := graphChoose(a+b, a)
		return graphBridgeProblem(o,
			fmt.Sprintf("Quantos caminhos monotônicos mais curtos vão de (0,0) a (%d,%d)? (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada caminho tem %d passos, dos quais %d são horizontais, então há C(%d,%d) = %d caminhos.", a+b, a, a+b, a, ans))
	}
}

func degeneracyProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(12)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a degenerescência do grafo completo K_%d? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("Todo subgrafo de K_%d é completo, então seu grau mínimo é no máximo %d, e o grafo todo atinge %d.", n, n-1, n-1))
	case 2:
		n := 3 + rand.Intn(12)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a degenerescência de uma árvore com %d vértices? (digite um número)", n),
			"1",
			"Todo subgrafo de uma árvore é uma floresta e tem uma folha, então o grau mínimo é no máximo 1, e uma aresta atinge 1.")
	default:
		n := 3 + rand.Intn(12)
		return graphBridgeProblem(o,
			fmt.Sprintf("Qual é a degenerescência do grafo ciclo C_%d? (digite um número)", n),
			"2",
			fmt.Sprintf("C_%d tem grau mínimo 2, e remover vértices deixa caminhos cujo grau mínimo é no máximo 2, então a degenerescência é 2.", n))
	}
}

func mstProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(8)
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo estrela com %d vértices tem pesos de aresta unitários. Qual é o peso de uma árvore geradora mínima? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("Toda árvore geradora da estrela usa todas as %d arestas, cada uma de peso 1, então o peso mínimo é %d.", n-1, n-1))
	case 2:
		n := 2 + rand.Intn(9)
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo conexo tem %d vértices. Quantas arestas tem toda árvore geradora mínima? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("Toda árvore geradora com %d vértices tem exatamente %d arestas.", n, n-1))
	default:
		n := 3 + rand.Intn(6)
		weights := make([]string, n-1)
		total := 0
		for i := range weights {
			w := 1 + rand.Intn(3)
			total += w
			weights[i] = strconv.Itoa(w)
		}
		return graphBridgeProblem(o,
			fmt.Sprintf("Um grafo caminho com %d vértices tem pesos de aresta consecutivos %s. Qual é o peso de sua árvore geradora mínima? (digite um número)", n, strings.Join(weights, ", ")),
			strconv.Itoa(total),
			fmt.Sprintf("O caminho já é uma árvore, então sua única árvore geradora usa todas as arestas: %s = %d.", strings.Join(weights, " + "), total))
	}
}
