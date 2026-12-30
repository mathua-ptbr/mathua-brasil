package graphtheory

// Wave 3 graph theory: nine exact-computation concepts. Every generator draws a
// small graph, publishes its vertices and edges in Facts, and asks for one
// integer: a discovery time, a distance, a component count, an optimum, a
// clique number or a domination number. wave3_test.go recomputes each answer
// from the published graph.

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave3(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"graph.dfs":             "dfs",
		"graph.bfs":             "bfs",
		"graph.bellman_ford":    "bellman_ford",
		"graph.floyd_warshall":  "floyd_warshall",
		"graph.union_find":      "union_find",
		"graph.assignment":      "assignment",
		"graph.stable_matching": "stable_matching",
		"graph.clique":          "clique",
		"graph.dominating_set":  "dominating_set",
	} {
		reg.Register(id, &w3GraphGen{kind: kind})
	}
}

type w3GraphGen struct{ kind string }

func (g *w3GraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "dfs":
		return w3DFS(kp)
	case "bfs":
		return w3BFS(kp)
	case "bellman_ford":
		return w3BellmanFord(kp)
	case "floyd_warshall":
		return w3FloydWarshall(kp)
	case "union_find":
		return w3UnionFind(kp)
	case "assignment":
		return w3Assignment(kp)
	case "stable_matching":
		return w3StableMatching(kp)
	case "clique":
		return w3Clique(kp)
	case "dominating_set":
		return w3DominatingSet(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w3G(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w3GI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w3GR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

type w3Edge struct {
	u, v, w int
}

type w3Graph struct {
	n     int
	edges []w3Edge
	dir   bool
}

func (g w3Graph) label() string {
	parts := make([]string, len(g.edges))
	for i, e := range g.edges {
		if g.dir {
			parts[i] = fmt.Sprintf("%d->%d (%d)", e.u, e.v, e.w)
		} else {
			parts[i] = fmt.Sprintf("%d-%d", e.u, e.v)
		}
	}
	return strings.Join(parts, ", ")
}

func (g w3Graph) facts(m map[string]string) {
	w3GI(m, "n", g.n)
	m["edges"] = g.label()
	m["directed"] = strconv.FormatBool(g.dir)
}

func (g w3Graph) adj() [][]int {
	out := make([][]int, g.n)
	for _, e := range g.edges {
		out[e.u] = append(out[e.u], e.v)
		if !g.dir {
			out[e.v] = append(out[e.v], e.u)
		}
	}
	for i := range out {
		sort.Ints(out[i])
	}
	return out
}

func w3RandomConnected(n int) w3Graph {
	var edges []w3Edge
	seen := map[[2]int]bool{}
	add := func(u, v int) {
		if u > v {
			u, v = v, u
		}
		if seen[[2]int{u, v}] {
			return
		}
		seen[[2]int{u, v}] = true
		edges = append(edges, w3Edge{u: u, v: v, w: 1})
	}
	perm := rand.Perm(n)
	for i := 1; i < n; i++ {
		add(perm[i], perm[rand.Intn(i)])
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if rand.Intn(4) == 0 {
				add(i, j)
			}
		}
	}
	return w3Graph{n: n, edges: edges}
}

func w3DFS(kp int) generator.Problem {
	g := w3RandomConnected(5)
	adj := g.adj()
	disc := make([]int, g.n)
	fin := make([]int, g.n)
	parent := make([]int, g.n)
	for i := range parent {
		parent[i] = -1
	}
	clock := 0
	var visit func(int)
	visit = func(u int) {
		clock++
		disc[u] = clock
		for _, v := range adj[u] {
			if disc[v] == 0 {
				parent[v] = u
				visit(v)
			}
		}
		clock++
		fin[u] = clock
	}
	visit(0)
	target := w3GR(0, g.n-1)
	f := map[string]string{}
	g.facts(f)
	w3GI(f, "start", 0)
	w3GI(f, "target", target)
	w3GI(f, "discovery", disc[target])
	w3GI(f, "parent", parent[target])
	w3GI(f, "finish", fin[target])
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Uma busca em profundidade começa no vértice 0 e visita os vizinhos em ordem crescente. O grafo tem vértices 0..%d e arestas %s. Qual é o tempo de descoberta do vértice %d? (digite um número)", g.n-1, g.label(), target), strconv.Itoa(disc[target]),
			fmt.Sprintf("O relógio incrementa na entrada. O vértice %d é descoberto no tempo %d.", target, disc[target]), f)
	case 2:
		p := parent[target]
		return w3G(kp, fmt.Sprintf("Para a mesma DFS nos vértices 0..%d com arestas %s começando em 0, qual é o pai do vértice %d? (digite -1 se for a raiz)", g.n-1, g.label(), target), strconv.Itoa(p),
			fmt.Sprintf("A árvore DFS registra o vértice a partir do qual %d foi alcançado pela primeira vez. Seu pai é %d.", target, p), f)
	default:
		return w3G(kp, fmt.Sprintf("Para a mesma DFS nos vértices 0..%d com arestas %s começando em 0, qual é o tempo de término do vértice %d? (digite um número)", g.n-1, g.label(), target), strconv.Itoa(fin[target]),
			fmt.Sprintf("Um vértice termina depois que todos os vértices alcançáveis a partir dele terminarem. O tempo de término de %d é %d.", target, fin[target]), f)
	}
}

func w3BFS(kp int) generator.Problem {
	g := w3RandomConnected(5)
	adj := g.adj()
	dist := make([]int, g.n)
	order := make([]int, 0, g.n)
	seen := make([]bool, g.n)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	seen[0] = true
	queue := []int{0}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		for _, v := range adj[u] {
			if !seen[v] {
				seen[v] = true
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	target := w3GR(0, g.n-1)
	f := map[string]string{}
	g.facts(f)
	w3GI(f, "start", 0)
	w3GI(f, "target", target)
	w3GI(f, "distance", dist[target])
	w3GI(f, "at_distance", dist[target])
	for i, v := range order {
		w3GI(f, fmt.Sprintf("ordem_%d", v), i+1)
	}
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Uma busca em largura começa no vértice 0. O grafo tem vértices 0..%d e arestas %s. Qual é a distância de 0 ao vértice %d? (digite um número)", g.n-1, g.label(), target), strconv.Itoa(dist[target]),
			fmt.Sprintf("A BFS explora em camadas. A distância de 0 a %d é %d.", target, dist[target]), f)
	case 2:
		count := 0
		for _, d := range dist {
			if d == dist[target] {
				count++
			}
		}
		if count == 1 {
			return w3G(kp, fmt.Sprintf("Para a mesma BFS nos vértices 0..%d com arestas %s começando em 0, quantos vértices estão à mesma distância que o vértice %d?", g.n-1, g.label(), target), "1",
				fmt.Sprintf("O vértice %d é o único vértice à distância %d.", target, dist[target]), f)
		}
		return w3G(kp, fmt.Sprintf("Para a mesma BFS nos vértices 0..%d com arestas %s começando em 0, quantos vértices estão à mesma distância que o vértice %d?", g.n-1, g.label(), target), strconv.Itoa(count),
			fmt.Sprintf("Os vértices à distância %d são contados na camada da BFS. Há %d.", dist[target], count), f)
	default:
		pos := 0
		for i, v := range order {
			if v == target {
				pos = i + 1
				break
			}
		}
		return w3G(kp, fmt.Sprintf("Para a mesma BFS nos vértices 0..%d com arestas %s começando em 0, qual é a posição (começando em 1) do vértice %d na ordem de visita da BFS?", g.n-1, g.label(), target), strconv.Itoa(pos),
			fmt.Sprintf("A BFS visita os vértices em distância não decrescente e ordem crescente de vizinhos. O vértice %d é visitado na posição %d.", target, pos), f)
	}
}

func w3BellmanFord(kp int) generator.Problem {
	n := 4
	w1, w2, w3, w4, w5 := w3GR(1, 9), w3GR(1, 9), w3GR(1, 9), w3GR(1, 9), w3GR(1, 9)
	edges := []w3Edge{{0, 1, w1}, {1, 2, w2}, {2, 3, w3}, {0, 2, w4}, {1, 3, w5}}
	hasNeg := false
	if kp == 3 && rand.Intn(2) == 0 {
		edges = append(edges, w3Edge{3, 0, -(w1 + w2 + w3) - w3GR(1, 4)})
		hasNeg = true
	}
	g := w3Graph{n: n, edges: edges, dir: true}
	dist := make([]int, n)
	prev := make([]int, n)
	for i := range dist {
		dist[i] = 1 << 30
		prev[i] = -1
	}
	dist[0] = 0
	for i := 0; i < n-1; i++ {
		for _, e := range edges {
			if dist[e.u] < 1<<30 && dist[e.u]+e.w < dist[e.v] {
				dist[e.v] = dist[e.u] + e.w
				prev[e.v] = e.u
			}
		}
	}
	f := map[string]string{}
	g.facts(f)
	w3GI(f, "start", 0)
	if kp == 3 {
		is := 0
		if hasNeg {
			is = 1
		}
		w3GI(f, "negative_cycle", is)
		return w3G(kp, fmt.Sprintf("Execute Bellman-Ford no grafo direcionado com vértices 0..%d e arestas %s. Ele contém um ciclo de peso negativo alcançável a partir de 0? Digite 1 para sim e 0 para não.", n-1, g.label()), strconv.Itoa(is),
			fmt.Sprintf("Relaxe cada aresta %d vezes. Uma melhoria adicional na passagem %d provaria um ciclo negativo. A resposta é %d.", n, n, is), f)
	}
	target := w3GR(1, n-1)
	pathLen := 0
	for v := target; prev[v] != -1; v = prev[v] {
		pathLen++
	}
	w3GI(f, "target", target)
	w3GI(f, "distance", dist[target])
	w3GI(f, "path_edges", pathLen)
	if kp == 1 {
		return w3G(kp, fmt.Sprintf("Execute Bellman-Ford a partir do vértice 0 no grafo direcionado com vértices 0..%d e arestas %s. Qual é a menor distância até o vértice %d?", n-1, g.label(), target), strconv.Itoa(dist[target]),
			fmt.Sprintf("Relaxe as arestas repetidamente. A menor distância de 0 até %d é %d.", target, dist[target]), f)
	}
	return w3G(kp, fmt.Sprintf("Para o grafo direcionado com vértices 0..%d e arestas %s, quantas arestas o caminho mais curto de Bellman-Ford de 0 até o vértice %d usa?", n-1, g.label(), target), strconv.Itoa(pathLen),
		fmt.Sprintf("Siga os ponteiros de predecessor de %d de volta até 0. O caminho usa %d arestas.", target, pathLen), f)
}

func w3FloydWarshall(kp int) generator.Problem {
	n := 4
	edges := []w3Edge{{0, 1, w3GR(1, 9)}, {1, 2, w3GR(1, 9)}, {2, 3, w3GR(1, 9)}, {3, 0, w3GR(1, 9)}}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i != j && rand.Intn(5) == 0 {
				edges = append(edges, w3Edge{i, j, w3GR(1, 9)})
			}
		}
	}
	bestEdge := map[[2]int]int{}
	var order [][2]int
	for _, e := range edges {
		key := [2]int{e.u, e.v}
		if _, ok := bestEdge[key]; !ok {
			order = append(order, key)
		}
		if old, ok := bestEdge[key]; !ok || e.w < old {
			bestEdge[key] = e.w
		}
	}
	edges = edges[:0]
	for _, key := range order {
		edges = append(edges, w3Edge{key[0], key[1], bestEdge[key]})
	}
	g := w3Graph{n: n, edges: edges, dir: true}
	const inf = 1 << 29
	d := make([][]int, n)
	for i := range d {
		d[i] = make([]int, n)
		for j := range d[i] {
			if i == j {
				d[i][j] = 0
			} else {
				d[i][j] = inf
			}
		}
	}
	for _, e := range edges {
		if e.w < d[e.u][e.v] {
			d[e.u][e.v] = e.w
		}
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if d[i][k]+d[k][j] < d[i][j] {
					d[i][j] = d[i][k] + d[k][j]
				}
			}
		}
	}
	f := map[string]string{}
	g.facts(f)
	switch kp {
	case 1:
		i, j := w3GR(0, n-1), w3GR(0, n-1)
		for i == j {
			j = w3GR(0, n-1)
		}
		w3GI(f, "from", i)
		w3GI(f, "to", j)
		ans := d[i][j]
		if ans >= inf {
			ans = -1
		}
		return w3G(kp, fmt.Sprintf("Use Floyd-Warshall no grafo direcionado com vértices 0..%d e arestas %s. Qual é a menor distância de %d até %d? (digite -1 se for inalcançável)", n-1, g.label(), i, j), strconv.Itoa(ans),
			fmt.Sprintf("Após considerar os vértices intermediários em ordem, a menor distância de %d até %d é %d.", i, j, ans), f)
	case 2:
		diam := 0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if d[i][j] < inf && d[i][j] > diam {
					diam = d[i][j]
				}
			}
		}
		return w3G(kp, fmt.Sprintf("Para o mesmo grafo direcionado com vértices 0..%d e arestas %s, qual é o diâmetro (a maior distância finita de caminho mais curto entre vértices distintos)?", n-1, g.label()), strconv.Itoa(diam),
			fmt.Sprintf("Tome o máximo das distâncias finitas de caminho mais curto. O diâmetro é %d.", diam), f)
	default:
		count := 0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i != j && d[i][j] < inf {
					count++
				}
			}
		}
		return w3G(kp, fmt.Sprintf("Para o mesmo grafo direcionado com vértices 0..%d e arestas %s, quantos pares ordenados de vértices distintos têm um caminho mais curto finito?", n-1, g.label()), strconv.Itoa(count),
			fmt.Sprintf("Conte as entradas finitas fora da diagonal da matriz de Floyd-Warshall. Há %d.", count), f)
	}
}

func w3UnionFind(kp int) generator.Problem {
	n := 6
	parent := make([]int, n)
	size := make([]int, n)
	for i := range parent {
		parent[i] = i
		size[i] = 1
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	var ops []string
	for k := 0; k < 4; k++ {
		a, b := w3GR(0, n-1), w3GR(0, n-1)
		ops = append(ops, fmt.Sprintf("união(%d,%d)", a, b))
		ra, rb := find(a), find(b)
		if ra != rb {
			if size[ra] < size[rb] {
				ra, rb = rb, ra
			}
			parent[rb] = ra
			size[ra] += size[rb]
		}
	}
	comps := 0
	for i := range parent {
		if find(i) == i {
			comps++
		}
	}
	target := w3GR(0, n-1)
	root := find(target)
	f := map[string]string{}
	w3GI(f, "n", n)
	f["operations"] = strings.Join(ops, "; ")
	w3GI(f, "components", comps)
	w3GI(f, "target", target)
	w3GI(f, "root", root)
	w3GI(f, "size", size[root])
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Uma estrutura de conjuntos disjuntos começa com %d conjuntos unitários. Aplique %s. Quantos componentes restam? (digite um número)", n, strings.Join(ops, ", ")), strconv.Itoa(comps),
			fmt.Sprintf("Cada união bem-sucedida reduz a contagem de componentes em um. Após as operações, restam %d componentes.", comps), f)
	case 2:
		return w3G(kp, fmt.Sprintf("Após as uniões %s nos vértices 0..%d, qual é o representante (raiz) do vértice %d?", strings.Join(ops, ", "), n-1, target), strconv.Itoa(root),
			fmt.Sprintf("Siga os ponteiros de pai a partir de %d até alcançar um pai de si mesmo. A raiz é %d.", target, root), f)
	default:
		return w3G(kp, fmt.Sprintf("Após as uniões %s nos vértices 0..%d, qual é o tamanho do componente que contém o vértice %d?", strings.Join(ops, ", "), n-1, target), strconv.Itoa(size[root]),
			fmt.Sprintf("O componente com raiz em %d contém %d vértices.", root, size[root]), f)
	}
}

func w3Assignment(kp int) generator.Problem {
	perms := [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	var cost [3][3]int
	var best int
	var bestPerm [3]int
	for {
		for i := range cost {
			for j := range cost[i] {
				cost[i][j] = w3GR(1, 9)
			}
		}
		best = 1 << 30
		optimal := 0
		for _, p := range perms {
			s := cost[0][p[0]] + cost[1][p[1]] + cost[2][p[2]]
			if s < best {
				best = s
				bestPerm = p
				optimal = 1
			} else if s == best {
				optimal++
			}
		}
		if optimal == 1 {
			break
		}
	}
	f := map[string]string{}
	w3GI(f, "n", 3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			w3GI(f, fmt.Sprintf("c%d%d", i+1, j+1), cost[i][j])
		}
	}
	w3GI(f, "minimum", best)
	for i := 0; i < 3; i++ {
		w3GI(f, fmt.Sprintf("atribuir_%d", i+1), bestPerm[i]+1)
	}
	f["matrix"] = fmt.Sprintf("[[%d,%d,%d],[%d,%d,%d],[%d,%d,%d]]", cost[0][0], cost[0][1], cost[0][2], cost[1][0], cost[1][1], cost[1][2], cost[2][0], cost[2][1], cost[2][2])
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Para a matriz de custo de atribuição 3x3 %s, qual é o custo total mínimo de um emparelhamento perfeito? (digite um número)", f["matrix"]), strconv.Itoa(best),
			fmt.Sprintf("Verifique todas as seis permutações das três colunas. O custo total mínimo é %d.", best), f)
	case 2:
		return w3G(kp, fmt.Sprintf("Para a matriz de atribuição %s, em um emparelhamento ótimo, qual coluna é atribuída à linha 1? (digite 1, 2 ou 3)", f["matrix"]), strconv.Itoa(bestPerm[0]+1),
			fmt.Sprintf("Uma atribuição ótima dá à linha 1 a coluna %d.", bestPerm[0]+1), f)
	default:
		p := perms[rand.Intn(len(perms))]
		total := cost[0][p[0]] + cost[1][p[1]] + cost[2][p[2]]
		ok := 0
		if total == best {
			ok = 1
		}
		f["candidate"] = fmt.Sprintf("%d,%d,%d", p[0]+1, p[1]+1, p[2]+1)
		return w3G(kp, fmt.Sprintf("Para a matriz de atribuição %s, a atribuição (linha1,linha2,linha3) = (%d,%d,%d) é ótima? Digite 1 para sim e 0 para não.", f["matrix"], p[0]+1, p[1]+1, p[2]+1), strconv.Itoa(ok),
			fmt.Sprintf("Seu custo é %d, enquanto o ótimo é %d, então a resposta é %d.", total, best, ok), f)
	}
}

func w3StableMatching(kp int) generator.Problem {
	n := 3
	if rand.Intn(2) == 0 {
		n = 4
	}
	men := make([][]int, n)
	women := make([][]int, n)
	for i := 0; i < n; i++ {
		men[i] = rand.Perm(n)
		women[i] = rand.Perm(n)
	}
	// Gale-Shapley with men proposing.
	next := make([]int, n)
	matchM := make([]int, n)
	matchW := make([]int, n)
	for i := range matchM {
		matchM[i] = -1
		matchW[i] = -1
	}
	rankW := make([][]int, n)
	for w := 0; w < n; w++ {
		rankW[w] = make([]int, n)
		for r, m := range women[w] {
			rankW[w][m] = r
		}
	}
	queue := make([]int, n)
	for i := range queue {
		queue[i] = i
	}
	proposals := 0
	var trace []string
	for len(queue) > 0 {
		m := queue[0]
		queue = queue[1:]
		if matchM[m] != -1 || next[m] >= n {
			continue
		}
		w := men[m][next[m]]
		next[m]++
		proposals++
		if matchW[w] == -1 {
			trace = append(trace, fmt.Sprintf("homem %d propõe à mulher %d e é aceito", m+1, w+1))
			matchM[m], matchW[w] = w, m
		} else if rankW[w][m] < rankW[w][matchW[w]] {
			old := matchW[w]
			trace = append(trace, fmt.Sprintf("homem %d propõe à mulher %d e substitui o homem %d", m+1, w+1, old+1))
			matchM[old] = -1
			queue = append(queue, old)
			matchM[m], matchW[w] = w, m
		} else {
			trace = append(trace, fmt.Sprintf("homem %d propõe à mulher %d e é rejeitado", m+1, w+1))
			queue = append(queue, m)
		}
	}
	f := map[string]string{}
	w3GI(f, "n", n)
	f["men"] = fmt.Sprintf("%v", men)
	f["women"] = fmt.Sprintf("%v", women)
	w3GI(f, "proposals", proposals)
	for i := 0; i < n; i++ {
		w3GI(f, fmt.Sprintf("parceiro_%d", i+1), matchM[i]+1)
	}
	switch kp {
	case 1:
		i := w3GR(0, n-1)
		w3GI(f, "asked_man", i+1)
		return w3G(kp, fmt.Sprintf("Execute Gale-Shapley com proposta dos homens com %d homens e %d mulheres. As preferências dos homens são %v e as das mulheres são %v (as colunas listam os homens em ordem de preferência). Quem é a parceira do homem %d? (digite 1..%d)", n, n, men, women, i+1, n), strconv.Itoa(matchM[i]+1),
			fmt.Sprintf("Trace as propostas. O homem %d termina com a mulher %d.", i+1, matchM[i]+1), f)
	case 2:
		return w3G(kp, fmt.Sprintf("Para a instância de emparelhamento estável com %d homens e %d mulheres, preferências dos homens %v e preferências das mulheres %v, quantas propostas são feitas antes de o algoritmo parar, contando toda proposta, incluindo as rejeitadas?", n, n, men, women), strconv.Itoa(proposals),
			fmt.Sprintf("Conte toda proposta, incluindo as rejeitadas. %s. O algoritmo faz %d propostas.", strings.Join(trace, "; "), proposals), f)
	default:
		i, j := w3GR(0, n-1), w3GR(0, n-1)
		w3GI(f, "asked_man", i+1)
		w3GI(f, "asked_woman", j+1)
		ok := 0
		if matchM[i] == j {
			ok = 1
		}
		return w3G(kp, fmt.Sprintf("Para o emparelhamento estável com preferências dos homens %v e preferências das mulheres %v, o homem %d está emparelhado com a mulher %d? Digite 1 para sim e 0 para não.", men, women, i+1, j+1), strconv.Itoa(ok),
			fmt.Sprintf("O emparelhamento estável dá ao homem %d a parceira %d, então a resposta é %d.", i+1, matchM[i]+1, ok), f)
	}
}

func w3Clique(kp int) generator.Problem {
	n := 5
	edges := []w3Edge{}
	adj := make([][]bool, n)
	for i := range adj {
		adj[i] = make([]bool, n)
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if rand.Intn(5) < 2 {
				edges = append(edges, w3Edge{i, j, 1})
				adj[i][j], adj[j][i] = true, true
			}
		}
	}
	isClique := func(sub []int) bool {
		for i := 0; i < len(sub); i++ {
			for j := i + 1; j < len(sub); j++ {
				if !adj[sub[i]][sub[j]] {
					return false
				}
			}
		}
		return true
	}
	best, count := 0, 0
	for mask := 1; mask < 1<<n; mask++ {
		var sub []int
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				sub = append(sub, i)
			}
		}
		if !isClique(sub) {
			continue
		}
		if len(sub) > best {
			best = len(sub)
			count = 1
		} else if len(sub) == best {
			count++
		}
	}
	g := w3Graph{n: n, edges: edges}
	f := map[string]string{}
	g.facts(f)
	w3GI(f, "clique_number", best)
	w3GI(f, "max_cliques", count)
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Para o grafo com vértices 0..%d e arestas %s, qual é o número de clique? (digite um número)", n-1, g.label()), strconv.Itoa(best),
			fmt.Sprintf("O maior conjunto de vértices dois a dois adjacentes tem tamanho %d.", best), f)
	case 2:
		size := w3GR(2, 4)
		sub := rand.Perm(n)[:size]
		ok := 0
		if isClique(sub) {
			ok = 1
		}
		f["subset"] = fmt.Sprintf("%v", sub)
		return w3G(kp, fmt.Sprintf("Para o grafo com arestas %s, o conjunto de vértices %v é uma clique? Digite 1 para sim e 0 para não.", g.label(), sub), strconv.Itoa(ok),
			fmt.Sprintf("Verifique cada par no conjunto. A resposta é %d.", ok), f)
	default:
		return w3G(kp, fmt.Sprintf("Para o grafo com vértices 0..%d e arestas %s, quantas cliques máximas existem?", n-1, g.label()), strconv.Itoa(count),
			fmt.Sprintf("Enumere todas as cliques e conte as de tamanho %d. Existem %d.", best, count), f)
	}
}

func w3DominatingSet(kp int) generator.Problem {
	n := 5
	edges := []w3Edge{}
	adj := make([][]bool, n)
	for i := range adj {
		adj[i] = make([]bool, n)
		adj[i][i] = true
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if rand.Intn(5) < 3 {
				edges = append(edges, w3Edge{i, j, 1})
				adj[i][j], adj[j][i] = true, true
			}
		}
	}
	dominates := func(sub []int) bool {
		covered := make([]bool, n)
		for _, u := range sub {
			for v := 0; v < n; v++ {
				if adj[u][v] {
					covered[v] = true
				}
			}
		}
		for _, c := range covered {
			if !c {
				return false
			}
		}
		return true
	}
	best := n + 1
	for mask := 1; mask < 1<<n; mask++ {
		var sub []int
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				sub = append(sub, i)
			}
		}
		if len(sub) < best && dominates(sub) {
			best = len(sub)
		}
	}
	g := w3Graph{n: n, edges: edges}
	f := map[string]string{}
	g.facts(f)
	w3GI(f, "domination_number", best)
	switch kp {
	case 1:
		return w3G(kp, fmt.Sprintf("Para o grafo com vértices 0..%d e arestas %s, qual é o número de dominação? (digite um número)", n-1, g.label()), strconv.Itoa(best),
			fmt.Sprintf("Encontre o menor conjunto cuja vizinhança fechada é todos os vértices. Seu tamanho é %d.", best), f)
	case 2:
		size := w3GR(1, 3)
		sub := rand.Perm(n)[:size]
		ok := 0
		if dominates(sub) {
			ok = 1
		}
		f["subset"] = fmt.Sprintf("%v", sub)
		return w3G(kp, fmt.Sprintf("Para o grafo com arestas %s, o conjunto %v domina o grafo? Digite 1 para sim e 0 para não.", g.label(), sub), strconv.Itoa(ok),
			fmt.Sprintf("Tome a união das vizinhanças fechadas do conjunto. A resposta é %d.", ok), f)
	default:
		v := w3GR(0, n-1)
		minWith := n + 1
		for mask := 1; mask < 1<<n; mask++ {
			if mask&(1<<v) == 0 {
				continue
			}
			var sub []int
			for i := 0; i < n; i++ {
				if mask&(1<<i) != 0 {
					sub = append(sub, i)
				}
			}
			if len(sub) < minWith && dominates(sub) {
				minWith = len(sub)
			}
		}
		f["vertex"] = strconv.Itoa(v)
		return w3G(kp, fmt.Sprintf("Para o grafo com arestas %s, qual é o menor tamanho de um conjunto dominante que contém o vértice %d?", g.label(), v), strconv.Itoa(minWith),
			fmt.Sprintf("Restrinja a busca a conjuntos que contêm %d. O menor tem tamanho %d.", v, minWith), f)
	}
}
