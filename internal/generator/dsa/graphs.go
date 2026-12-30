package dsa

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

type ugraph struct {
	n   int
	adj [][]int
}

func newConnectedGraph(n, extra int) *ugraph {
	g := &ugraph{n: n, adj: make([][]int, n)}
	add := func(a, b int) {
		for _, v := range g.adj[a] {
			if v == b {
				return
			}
		}
		g.adj[a] = append(g.adj[a], b)
		g.adj[b] = append(g.adj[b], a)
	}
	for v := 1; v < n; v++ {
		add(v, rand.Intn(v))
	}
	for i := 0; i < extra; i++ {
		a, b := rand.Intn(n), rand.Intn(n)
		if a != b {
			add(a, b)
		}
	}
	for i := range g.adj {
		sort.Ints(g.adj[i])
	}
	return g
}

func (g *ugraph) edges() [][2]int {
	out := make([][2]int, 0)
	for u := 0; u < g.n; u++ {
		for _, v := range g.adj[u] {
			if u < v {
				out = append(out, [2]int{u, v})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func (g *ugraph) bfs(start int) []int {
	seen := make([]bool, g.n)
	seen[start] = true
	queue := []int{start}
	order := make([]int, 0, g.n)
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		for _, v := range g.adj[u] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	return order
}

func (g *ugraph) dfs(start int) []int {
	seen := make([]bool, g.n)
	order := make([]int, 0, g.n)
	var visit func(int)
	visit = func(u int) {
		seen[u] = true
		order = append(order, u)
		for _, v := range g.adj[u] {
			if !seen[v] {
				visit(v)
			}
		}
	}
	visit(start)
	return order
}

func graphLines(g *ugraph) string {
	edges := g.edges()
	lines := make([]string, len(edges))
	for i, e := range edges {
		lines[i] = fmt.Sprintf("%s-%s", string(rune('A'+e[0])), string(rune('A'+e[1])))
	}
	return joinStrings(lines, ", ")
}

func orderLetters(order []int) string {
	parts := make([]string, len(order))
	for i, v := range order {
		parts[i] = string(rune('A' + v))
	}
	return joinStrings(parts, ",")
}

func traversalProblem(kp int) generator.Problem {
	n := pick(5, 7)
	g := newConnectedGraph(n, pick(1, 3))
	start := rand.Intn(n)
	switch kp {
	case 1:
		order := g.bfs(start)
		return orderingProblem(
			fmt.Sprintf("A busca em largura começa em %s no grafo não direcionado com arestas %s. Os vizinhos são visitados em ordem alfabética. Dê a ordem de visita da BFS como letras separadas por vírgulas.", string(rune('A'+start)), graphLines(g)),
			orderLetters(order),
			fmt.Sprintf("A BFS marca o início, enfileira %s e visita todo vértice a distância d antes de qualquer um a distância d+1. Com ordem alfabética dos vizinhos, a sequência de visita é %s. A fila é o que torna a ordem em largura.", string(rune('A'+start)), orderLetters(order)))
	case 2:
		order := g.dfs(start)
		return orderingProblem(
			fmt.Sprintf("A busca em profundidade começa em %s no grafo não direcionado com arestas %s. Os vizinhos são visitados em ordem alfabética. Dê a pré-ordem da DFS como letras separadas por vírgulas.", string(rune('A'+start)), graphLines(g)),
			orderLetters(order),
			fmt.Sprintf("A DFS segue o primeiro vizinho não visitado até o fim antes de retroceder, então a pré-ordem é %s. Os tempos de descoberta e término delimitam os descendentes de cada vértice, o que torna a floresta DFS útil para argumentos de ciclo e conectividade.", orderLetters(order)))
	default:
		e := len(g.edges())
		if rand.Intn(2) == 0 {
			return numericProblem(
				fmt.Sprintf("Um grafo não direcionado tem V = %d vértices e E = %d arestas e é armazenado como listas de adjacência. Uma BFS completa examina cada entrada de adjacência uma vez. Quantas entradas ela examina?", n, e),
				num(2*e),
				fmt.Sprintf("Cada aresta não direcionada aparece duas vezes, uma na lista de cada extremidade, então as listas contêm 2E = 2*%d = %d entradas. O custo da travessia é Theta(V+E), não Theta(V^2).", e, 2*e))
		}
		return numericProblem(
			fmt.Sprintf("Um grafo tem V = %d vértices e é armazenado como matriz de adjacência. Uma BFS completa verifica todos os possíveis vizinhos de cada vértice. Quantas entradas da matriz ela inspeciona?", n),
			num(n*n),
			fmt.Sprintf("A matriz tem V^2 = %d entradas e uma travessia que varre uma linha por vértice inspeciona todas elas. Isso é pior que listas de adjacência quando o grafo é esparso, o que é a metade da representação na afirmação de custo.", n*n))
	}
}

type wedge struct {
	from, to, weight int
}

func dijkstraGraph() (int, []wedge) {
	n := pick(4, 5)
	edges := make([]wedge, 0)
	for i := 0; i < n-1; i++ {
		edges = append(edges, wedge{from: i, to: i + 1, weight: pick(1, 9)})
	}
	for i := 0; i < n; i++ {
		for j := i + 2; j < n; j++ {
			if rand.Intn(3) != 0 {
				edges = append(edges, wedge{from: i, to: j, weight: pick(1, 9)})
			}
		}
	}
	return n, edges
}

func dijkstra(n int, edges []wedge, source int) []int {
	const inf = 1 << 30
	dist := make([]int, n)
	for i := range dist {
		dist[i] = inf
	}
	dist[source] = 0
	settled := make([]bool, n)
	for {
		u := -1
		for i := 0; i < n; i++ {
			if !settled[i] && dist[i] < inf && (u == -1 || dist[i] < dist[u]) {
				u = i
			}
		}
		if u == -1 {
			break
		}
		settled[u] = true
		for _, e := range edges {
			if e.from == u && dist[u]+e.weight < dist[e.to] {
				dist[e.to] = dist[u] + e.weight
			}
		}
	}
	return dist
}

func shortestPathProblem(kp int) generator.Problem {
	n, edges := dijkstraGraph()
	dist := dijkstra(n, edges, 0)
	switch kp {
	case 1:
		lines := make([]string, len(edges))
		for i, e := range edges {
			lines[i] = fmt.Sprintf("%s->%s (%d)", string(rune('A'+e.from)), string(rune('A'+e.to)), e.weight)
		}
		return tupleProblem(
			fmt.Sprintf("Um grafo direcionado tem vértices de A até %s e arestas %s. Execute o algoritmo de Dijkstra a partir de A e dê as distâncias mais curtas para todos os vértices na ordem A, B, ..., separadas por vírgulas.", string(rune('A'+n-1)), joinStrings(lines, ", ")),
			nums(dist),
			fmt.Sprintf("O algoritmo de Dijkstra fixa o vértice não fixado mais próximo e então relaxa suas arestas de saída. Toda aresta tem peso não negativo, então uma distância fixada não pode melhorar depois. O vetor de distâncias final é [%s].", nums(dist)))

	case 2:
		wAC := pick(6, 10)
		delta := pick(1, 3)
		wAB := wAC + delta
		neg := delta + pick(1, 4)
		return numericProblem(
			fmt.Sprintf("Considere um grafo direcionado com origem A e arestas A->C (%d), A->B (%d) e B->C (%d). Como B->C é negativa, o algoritmo de Dijkstra fixa C primeiro com distância %d. Qual é a verdadeira distância mais curta de A até C?", wAC, wAB, -neg, wAC),
			num(wAB-neg),
			fmt.Sprintf("O algoritmo de Dijkstra exige pesos de aresta não negativos para que, uma vez que um vértice é fixado, sua distância não possa diminuir. Aqui A->C tem custo %d, então C é fixado antes de B (%d), perdendo o caminho A->B->C de custo %d + (%d) = %d.", wAC, wAB, wAB, -neg, wAB-neg))

	default:
		e := len(edges)
		switch rand.Intn(4) {
		case 0:
			return numericProblem(
				fmt.Sprintf("Um grafo direcionado tem V = %d vértices e E = %d arestas. O algoritmo de Dijkstra com um heap binário realiza uma extração de mínimo por vértice. Quantas operações de extração de mínimo ele realiza?", n, e),
				num(n),
				fmt.Sprintf("Cada um dos %d vértices é extraído uma vez, resultando em %d operações de extração de mínimo. Cada extração custa O(log V), o que contribui com a parte V log V de O((V+E) log V).", n, n))
		case 1:
			return numericProblem(
				fmt.Sprintf("Um grafo direcionado tem V = %d vértices e E = %d arestas. Quantas tentativas de relaxamento de aresta o algoritmo de Dijkstra faz no pior caso, uma por aresta de saída?", n, e),
				num(e),
				fmt.Sprintf("Cada aresta direcionada é examinada uma vez quando sua cauda é fixada, então há E = %d relaxamentos. Cada relaxamento pode atualizar o heap em O(log V), dando a parte E log V do limite.", e))
		case 2:
			return numericProblem(
				fmt.Sprintf("Um grafo direcionado tem V = %d vértices. Um algoritmo de Dijkstra baseado em vetor varre todas as V distâncias para encontrar o mínimo em cada extração. Quantas varreduras de distância ele realiza ao longo de toda a execução?", n),
				num(n*n),
				fmt.Sprintf("Há V = %d extrações e cada uma varre V = %d distâncias, então as varreduras totalizam V^2 = %d. É por isso que a implementação com vetor é Theta(V^2), o que pode superar um heap em um grafo denso.", n, n, n*n))
		default:
			return numericProblem(
				fmt.Sprintf("Um grafo direcionado tem V = %d vértices e E = %d arestas. O algoritmo de Bellman-Ford relaxa cada aresta uma vez por rodada durante V-1 rodadas. Quantas tentativas de relaxamento ele faz?", n, e),
				num(e*(n-1)),
				fmt.Sprintf("Cada rodada examina todas as E = %d arestas e há V-1 = %d rodadas, então o total é %d. O Bellman-Ford paga esse fator extra para tolerar arestas negativas, o que o algoritmo de Dijkstra não pode.", e, n-1, e*(n-1)))
		}
	}
}

type mstEdge struct {
	id, u, v, weight int
}

func mstGraph() (int, []mstEdge) {
	n := pick(4, 6)
	edges := make([]mstEdge, 0)
	seen := map[[2]int]bool{}
	add := func(a, b int) {
		if a > b {
			a, b = b, a
		}
		if a == b || seen[[2]int{a, b}] {
			return
		}
		seen[[2]int{a, b}] = true
		edges = append(edges, mstEdge{u: a, v: b})
	}
	for v := 1; v < n; v++ {
		add(v, rand.Intn(v))
	}
	extra := pick(1, 3)
	for i := 0; i < extra; i++ {
		add(rand.Intn(n), rand.Intn(n))
	}
	weights := rand.Perm(len(edges))
	for i := range edges {
		edges[i].id = i + 1
		edges[i].weight = weights[i] + 1
	}
	return n, edges
}

func kruskal(n int, edges []mstEdge) (chosen []int, total, examined int) {
	order := make([]int, len(edges))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return edges[order[i]].weight < edges[order[j]].weight })
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			x = parent[x]
		}
		return x
	}
	chosen = make([]int, 0, n-1)
	for _, idx := range order {
		examined++
		e := edges[idx]
		ru, rv := find(e.u), find(e.v)
		if ru != rv {
			parent[ru] = rv
			chosen = append(chosen, idx)
			total += e.weight
			if len(chosen) == n-1 {
				break
			}
		}
	}
	return chosen, total, examined
}

func mstProblem(kp int) generator.Problem {
	n, edges := mstGraph()
	chosen, total, examined := kruskal(n, edges)
	lines := make([]string, len(edges))
	for i, e := range edges {
		lines[i] = fmt.Sprintf("e%d: %s-%s peso %d", e.id, string(rune('A'+e.u)), string(rune('A'+e.v)), e.weight)
	}
	list := joinStrings(lines, ", ")
	switch kp {
	case 1:
		return problem(
			fmt.Sprintf("Um grafo ponderado não direcionado tem vértices de A até %s e arestas %s. Dê o peso total de uma árvore geradora mínima.", string(rune('A'+n-1)), list),
			num(total),
			fmt.Sprintf("O algoritmo de Kruskal ordena as arestas por peso e aceita uma aresta exatamente quando ela une dois componentes diferentes. As arestas aceitas têm peso total %d, e a propriedade do corte garante que nenhuma árvore geradora pode fazer melhor.", total))
	case 2:
		ids := make([]string, len(chosen))
		for i, idx := range chosen {
			ids[i] = fmt.Sprintf("e%d", edges[idx].id)
		}
		return orderingProblem(
			fmt.Sprintf("Um grafo ponderado não direcionado tem vértices de A até %s e arestas %s. O algoritmo de Kruskal processa as arestas em ordem crescente de peso. Dê as arestas aceitas na ordem em que Kruskal as aceita, como rótulos e separados por vírgulas.", string(rune('A'+n-1)), list),
			joinStrings(ids, ","),
			fmt.Sprintf("O algoritmo de Kruskal examina as arestas da mais leve à mais pesada e aceita uma quando a união e busca indica que suas extremidades estão em componentes diferentes. As escolhas seguras são %s, e rejeitar todas as outras dá uma árvore geradora de peso total mínimo.", joinStrings(ids, ", ")))
	default:
		switch rand.Intn(2) {
		case 0:
			return problem(
				fmt.Sprintf("Um grafo ponderado não direcionado tem vértices de A até %s e arestas %s. Kruskal processa as arestas em ordem crescente de peso. Quantas arestas ele examina antes que a árvore geradora esteja completa?", string(rune('A'+n-1)), list),
				num(examined),
				fmt.Sprintf("Kruskal examina as arestas em ordem de peso e para assim que %d arestas forem aceitas. Isso acontece após %d exames, incluindo as arestas rejeitadas por fecharem um ciclo. A parada é segura porque toda aresta aceita era segura para o corte que ela cruzava.", n-1, examined))
		default:
			return problem(
				fmt.Sprintf("Um grafo ponderado não direcionado tem vértices de A até %s, %d arestas e uma árvore geradora mínima com %d arestas. Kruskal examina %d arestas em ordem de peso. Quantas arestas ele rejeita por fecharem um ciclo?", string(rune('A'+n-1)), len(edges), n-1, examined),
				num(examined-(n-1)),
				fmt.Sprintf("Das %d arestas examinadas, %d são aceitas e formam a árvore. As %d restantes são rejeitadas porque suas extremidades já estão conectadas. A propriedade do ciclo explica por que rejeitá-las não pode perder uma árvore geradora mínima.", examined, n-1, examined-(n-1)))
		}
	}
}
