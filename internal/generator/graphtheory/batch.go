package graphtheory

// The first graph-theory batch: twenty concepts that open the domain with
// isomorphism, basic constructions, connectivity, matching and coloring.
//
// The discrete-math domain already has graphs, paths, trees, Eulerian and
// Hamiltonian graphs, coloring, bipartite matchings, planarity, Cayley and
// degree sequences. This domain starts after those and goes deeper: it treats
// isomorphism and homomorphism as structure-preserving maps, counts distances
// and cuts, proves the matching/cover min-max pair, and develops chromatic and
// list coloring. The second batch will add planarity, spectral graph theory,
// extremal and random graphs, and flows.
//
// Ten concepts are numeric and ten are multiple choice. Every numeric
// generator publishes the graph parameters its answer follows from, so the
// tests recompute the answer from those facts.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// ---------------------------------------------------------------------------
// 1. Graph isomorphism
// ---------------------------------------------------------------------------

type isomorphismGen struct{}

func (g *isomorphismGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return isomorphismProblem()
}

// ---------------------------------------------------------------------------
// 2. The complement of a graph (numeric)
// ---------------------------------------------------------------------------

type complementGen struct{}

func (g *complementGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 4 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 6) // 4..12
	totalEdges := n * (n - 1) / 2
	m := 1 + rand.Intn(totalEdges-1)
	ans := totalEdges - m

	prompt := fmt.Sprintf("Um grafo simples tem %d vértices e %d arestas. Quantas arestas tem o seu complemento?", n, m)
	expl := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. O complemento de um grafo simples \\(G = (V, E)\\) com \\(n\\) vértices contém todas as arestas que não estão presentes em \\(G\\). Um grafo completo \\(K_n\\) tem \\(\\binom{n}{2} = \\frac{n(n - 1)}{2}\\) arestas, então o complemento tem \\(|E(\\overline{G})| = \\frac{n(n - 1)}{2} - |E(G)|\\) arestas.\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\) e \\(|E(G)| = %d\\), calcule o total de arestas possíveis: \\(\\frac{%d \\times %d}{2} = %d\\).\nSubobjetivo 3: Calcular e simplificar. Subtraia as arestas existentes: %d - %d = %d.", n, m, n, n-1, totalEdges, totalEdges, m, ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"n":      strconv.Itoa(n),
			"m":      strconv.Itoa(m),
			"answer": strconv.Itoa(ans),
		},
	}
}

// ---------------------------------------------------------------------------
// 3. Subgraphs and induced subgraphs
// ---------------------------------------------------------------------------

type subgraphGen struct{}

func (g *subgraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return subgraphProblem()
}

// ---------------------------------------------------------------------------
// 4. Graph homomorphisms
// ---------------------------------------------------------------------------

type homomorphismGen struct{}

func (g *homomorphismGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return homomorphismProblem()
}

// ---------------------------------------------------------------------------
// 5. Graph products (numeric)
// ---------------------------------------------------------------------------

type productGen struct{}

func (g *productGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n1 := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 3)
	maxM1 := n1 * (n1 - 1) / 2
	m1 := n1 - 1 + rand.Intn(maxM1-n1+2)

	n2 := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 3)
	maxM2 := n2 * (n2 - 1) / 2
	m2 := n2 - 1 + rand.Intn(maxM2-n2+2)

	ans := m1*n2 + n1*m2

	prompt := fmt.Sprintf("Os grafos G e H têm (%d vértices, %d arestas) e (%d vértices, %d arestas). Quantas arestas tem o seu produto cartesiano?", n1, m1, n2, m2)
	expl := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. O número de arestas no produto cartesiano \\(G \\square H\\) de dois grafos é dado por \\(|E(G \\square H)| = |E(G)| \\cdot |V(H)| + |V(G)| \\cdot |E(H)| = m_1 n_2 + n_1 m_2\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n_1 = %d\\), \\(m_1 = %d\\), \\(n_2 = %d\\) e \\(m_2 = %d\\), forme a expressão: (%d \\times %d) + (%d \\times %d).\nSubobjetivo 3: Calcular e simplificar. Multiplique e some os termos: %d + %d = %d.", n1, m1, n2, m2, m1, n2, n1, m2, m1*n2, n1*m2, ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"n1":     strconv.Itoa(n1),
			"m1":     strconv.Itoa(m1),
			"n2":     strconv.Itoa(n2),
			"m2":     strconv.Itoa(m2),
			"answer": strconv.Itoa(ans),
		},
	}
}

// ---------------------------------------------------------------------------
// 6. Distance and diameter (numeric)
// ---------------------------------------------------------------------------

type distanceGen struct{}

func (g *distanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(4)
	var prompt, expl, kind string
	var ans int
	facts := map[string]string{}

	switch mode {
	case 0:
		kind = "path"
		n := 4 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 4..11
		ans = n - 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o diâmetro do grafo caminho P_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. O diâmetro de um grafo conexo é a maior distância de caminho mínimo entre qualquer par de vértices. Para um grafo caminho \\(P_n\\), a distância máxima ocorre entre os dois vértices extremos (folhas) e é igual a \\(n - 1\\).\nSubobjetivo 2: Substituir os parâmetros. Com \\(n = %d\\), o caminho tem %d arestas entre os extremos.\nSubobjetivo 3: Calcular e simplificar. O diâmetro é %d - 1 = %d.", n, n-1, n, ans)

	case 1:
		kind = "cycle"
		n := 4 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 6) // 4..13
		ans = n / 2
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o diâmetro do grafo ciclo C_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Para um grafo ciclo \\(C_n\\), o caminho mínimo entre quaisquer dois vértices não pode exceder metade da circunferência do ciclo: \\(\\text{diam}(C_n) = \\lfloor n / 2 \\rfloor\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), calcule \\(\\lfloor %d / 2 \\rfloor\\).\nSubobjetivo 3: Calcular e simplificar. Calcule a divisão inteira: %d / 2 = %d.", n, n, n, ans)

	case 2:
		kind = "complete"
		n := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..10
		ans = 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o diâmetro do grafo completo K_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Em um grafo completo \\(K_n\\) com \\(n \\ge 2\\), todo par de vértices distintos é conectado por uma aresta de comprimento 1. Logo, a distância entre todo par distinto é 1, e \\(\\text{diam}(K_n) = 1\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(K_%d\\), todos os %d vértices são mutuamente adjacentes.\nSubobjetivo 3: Calcular e simplificar. O diâmetro de qualquer grafo completo com pelo menos 2 vértices é 1.", n, n)

	case 3:
		kind = "grid"
		r := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 3) // 2..6
		c := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 3) // 2..7
		ans = r + c - 2
		facts["rows"] = strconv.Itoa(r)
		facts["cols"] = strconv.Itoa(c)
		prompt = fmt.Sprintf("Qual é o diâmetro do grafo grade %d por %d?", r, c)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um grafo grade de dimensões \\(r \\times c\\) é o produto cartesiano \\(P_r \\square P_c\\). O diâmetro é a distância entre cantos opostos: \\(\\text{diam}(P_r \\square P_c) = (r - 1) + (c - 1) = r + c - 2\\).\nSubobjetivo 2: Substituir os parâmetros. Substitua \\(r = %d\\) e \\(c = %d\\): (%d - 1) + (%d - 1).\nSubobjetivo 3: Calcular e simplificar. Some as distâncias das coordenadas: %d + %d = %d.", r, c, r, c, r-1, c-1, ans)
	}

	facts["kind"] = kind
	facts["answer"] = strconv.Itoa(ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts:       facts,
	}
}

// ---------------------------------------------------------------------------
// 7. Cut vertices (numeric)
// ---------------------------------------------------------------------------

type cutVertexGen struct{}

func (g *cutVertexGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(4)
	var prompt, expl, kind string
	var ans int
	facts := map[string]string{}

	switch mode {
	case 0:
		kind = "path"
		n := 4 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 4..11
		ans = n - 2
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantos vértices de corte tem o grafo caminho P_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um vértice de corte é um vértice cuja remoção aumenta o número de componentes conexas. Em um grafo caminho \\(P_n\\), remover um extremo deixa um caminho conexo \\(P_{n-1}\\), enquanto remover qualquer um dos vértices internos desconecta o caminho em duas componentes. Total de vértices de corte: \\(n - 2\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), há 2 extremos e \\(%d - 2\\) vértices internos.\nSubobjetivo 3: Calcular e simplificar. Calcule o número de vértices internos: %d - 2 = %d.", n, n, n, ans)

	case 1:
		kind = "star"
		n := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..10
		ans = 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantos vértices de corte tem o grafo estrela K_{1,%d}?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um grafo estrela \\(K_{1,k}\\) consiste em um vértice central conectado a \\(k\\) folhas. Remover qualquer folha deixa a estrela restante conexa. Remover o vértice central isola todas as \\(k\\) folhas em componentes desconexas.\nSubobjetivo 2: Substituir os parâmetros. Em \\(K_{1,%d}\\), apenas o único vértice central desconecta o grafo.\nSubobjetivo 3: Calcular e simplificar. O grafo estrela tem exatamente 1 vértice de corte.", n)

	case 2:
		kind = "cycle"
		n := 3 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..11
		ans = 0
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantos vértices de corte tem o grafo ciclo C_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Em um grafo ciclo \\(C_n\\) com \\(n \\ge 3\\), remover qualquer vértice deixa um grafo caminho conexo \\(P_{n-1}\\). Como a remoção de nenhum vértice isolado desconecta o grafo, os ciclos não têm vértices de corte.\nSubobjetivo 2: Substituir os parâmetros. Para \\(C_%d\\), remover qualquer vértice deixa uma única componente conexa \\(P_%d\\).\nSubobjetivo 3: Calcular e simplificar. O número de vértices de corte em \\(C_%d\\) é 0.", n, n-1, n)

	case 3:
		kind = "bowtie"
		ans = 1
		prompt = "Quantos vértices de corte tem o grafo gravata borboleta (dois triângulos compartilhando exatamente um vértice comum)?"
		expl = "Subobjetivo 1: Enunciar a fórmula geral. Um vértice de corte é um vértice cuja remoção aumenta estritamente o número de componentes conexas.\nSubobjetivo 2: Substituir os parâmetros. O vértice central compartilhado pertence aos dois triângulos. Remover qualquer um dos quatro vértices não compartilhados deixa o restante conexo. Remover o vértice central compartilhado desconecta o grafo em duas arestas independentes (componentes).\nSubobjetivo 3: Calcular e simplificar. Exatamente 1 vértice (a junção central) é um vértice de corte."
	}

	facts["kind"] = kind
	facts["answer"] = strconv.Itoa(ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts:       facts,
	}
}

// ---------------------------------------------------------------------------
// 8. Bridges (numeric)
// ---------------------------------------------------------------------------

type bridgeGen struct{}

func (g *bridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(6)
	var prompt, expl, kind string
	var ans int
	facts := map[string]string{}

	switch mode {
	case 0:
		kind = "path"
		n := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..10
		ans = n - 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantas pontes tem o grafo caminho P_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Uma ponte (aresta de corte) é uma aresta cuja remoção aumenta o número de componentes conexas. Em qualquer árvore ou grafo caminho \\(P_n\\), remover qualquer aresta desconecta o grafo em duas componentes. Total de pontes: \\(n - 1\\).\nSubobjetivo 2: Substituir os parâmetros. Um caminho com \\(n = %d\\) vértices tem %d arestas no total.\nSubobjetivo 3: Calcular e simplificar. Como toda aresta de um caminho é uma ponte, o número total de pontes é %d - 1 = %d.", n, n-1, n, ans)

	case 1:
		kind = "cycle"
		n := 3 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..11
		ans = 0
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantas pontes tem o grafo ciclo C_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Pelo teorema das pontes de Whitney, uma aresta é uma ponte se e somente se não pertence a nenhum ciclo. Em um grafo ciclo \\(C_n\\), toda aresta está sobre o próprio ciclo.\nSubobjetivo 2: Substituir os parâmetros. Para \\(C_%d\\), toda aresta faz parte de um ciclo.\nSubobjetivo 3: Calcular e simplificar. O grafo ciclo contém 0 pontes.", n)

	case 2:
		kind = "star"
		n := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..10
		ans = n
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantas pontes tem o grafo estrela K_{1,%d}?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um grafo estrela \\(K_{1,k}\\) é uma árvore com \\(k\\) folhas conectadas a um vértice central. Remover qualquer aresta de folha isola aquela folha.\nSubobjetivo 2: Substituir os parâmetros. Em \\(K_{1,%d}\\), há %d arestas de folha incidentes ao vértice central.\nSubobjetivo 3: Calcular e simplificar. Como toda aresta de folha é uma ponte, há %d pontes.", n, n, ans)

	case 3:
		kind = "tree"
		n := 4 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 6) // 4..12
		ans = n - 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Quantas pontes tem uma árvore com %d vértices?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Uma árvore com \\(n\\) vértices é um grafo conexo acíclico contendo exatamente \\(n - 1\\) arestas. Como não contém ciclos, toda aresta de uma árvore é uma ponte.\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\) vértices, a árvore contém \\(%d - 1\\) arestas.\nSubobjetivo 3: Calcular e simplificar. Todas as %d arestas são pontes: %d - 1 = %d.", n, n, n-1, n, ans)

	case 4:
		kind = "join"
		ans = 1
		prompt = "Quantas pontes tem um grafo formado por dois grafos completos K_3 unidos por uma única aresta?"
		expl = "Subobjetivo 1: Enunciar a fórmula geral. Uma aresta é uma ponte se e somente se a sua remoção desconecta o grafo (ou, equivalentemente, se não pertence a nenhum ciclo).\nSubobjetivo 2: Substituir os parâmetros. Dentro de cada \\(K_3\\), toda aresta pertence a um ciclo de comprimento 3 e não pode ser uma ponte. A única aresta que conecta as duas cliques não pertence a nenhum ciclo e conecta duas componentes disjuntas.\nSubobjetivo 3: Calcular e simplificar. Apenas a aresta de conexão é uma ponte, então o grafo tem exatamente 1 ponte."

	case 5:
		kind = "chord"
		ans = 0
		prompt = "Quantas pontes tem um grafo ciclo quadrado com uma diagonal adicionada?"
		expl = "Subobjetivo 1: Enunciar a fórmula geral. Uma aresta é uma ponte se e somente se não pertence a nenhum ciclo.\nSubobjetivo 2: Substituir os parâmetros. Adicionar uma diagonal a um ciclo de comprimento 4 cria dois ciclos de comprimento 3 que compartilham a diagonal. Toda aresta do grafo pertence a pelo menos um ciclo de comprimento 3 ou ao ciclo externo de comprimento 4.\nSubobjetivo 3: Calcular e simplificar. Como toda aresta pertence a um ciclo, o grafo contém 0 pontes."
	}

	facts["kind"] = kind
	facts["answer"] = strconv.Itoa(ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts:       facts,
	}
}

// ---------------------------------------------------------------------------
// 9. Vertex and edge connectivity (numeric)
// ---------------------------------------------------------------------------

type connectivityGen struct{}

// Generate varies the graph and the invariant. The first ordinal asks for the
// vertex connectivity of a cycle, a path or a disconnected graph, the second for
// the complete and complete bipartite graphs the section works through, and the
// third for edge connectivity, where the chain kappa <= lambda <= delta is the
// subject.
func (g *connectivityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	switch o {
	case 1:
		switch rand.Intn(3) {
		case 0:
			n := graphRange(3, 14)
			kind, ans = "cycle", 2
			facts["n"] = strconv.Itoa(n)
			question = fmt.Sprintf("Qual é a conectividade de vértices kappa(C_%d)? (digite um número)", n)
			reason = fmt.Sprintf("Remover um vértice de C_%d deixa o caminho conexo P_%d, enquanto remover dois vértices não adjacentes desconecta o ciclo, então kappa(C_%d) = %d.", n, n-1, n, ans)
		case 1:
			n := graphRange(2, 14)
			kind, ans = "path", 1
			facts["n"] = strconv.Itoa(n)
			question = fmt.Sprintf("Qual é a conectividade de vértices kappa(P_%d)? (digite um número)", n)
			reason = fmt.Sprintf("Todo vértice interno de P_%d é um vértice de corte, então uma remoção desconecta o caminho e kappa(P_%d) = %d.", n, n, ans)
		default:
			k := graphRange(2, 5)
			n := 3*k + graphRange(0, 9)
			kind, ans = "disjoint", 0
			facts["n"] = strconv.Itoa(n)
			facts["components"] = strconv.Itoa(k)
			question = fmt.Sprintf("Um grafo com %d vértices é a união disjunta de %d ciclos. Qual é a sua conectividade de vértices? (digite um número)", n, k)
			reason = fmt.Sprintf("O grafo já tem %d componentes, e remover vértices não pode reuni-las, então a conectividade de vértices é %d.", k, ans)
		}
	case 2:
		if rand.Intn(2) == 0 {
			n := graphRange(3, 13)
			kind, ans = "complete", n-1
			facts["a"] = strconv.Itoa(n)
			question = fmt.Sprintf("Qual é a conectividade de vértices kappa(K_%d)? (digite um número)", n)
			reason = fmt.Sprintf("Remover quaisquer %d vértices de K_%d deixa um único vértice, e menos remoções deixam um grafo completo com pelo menos dois vértices, então kappa(K_%d) = %d - 1 = %d.", n-1, n, n, n, ans)
		} else {
			a := graphRange(2, 6)
			b := graphRange(2, 7)
			m := graphMin(a, b)
			kind, ans = "bipartite", m
			facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
			question = fmt.Sprintf("Qual é a conectividade de vértices kappa(K_{%d,%d})? (digite um número)", a, b)
			reason = fmt.Sprintf("Remover todo o lado de tamanho %d isola cada vértice do outro lado, e nenhum conjunto menor desconecta K_{%d,%d}, então kappa = %d.", m, a, b, ans)
		}
	default:
		switch rand.Intn(3) {
		case 0:
			n := graphRange(3, 13)
			kind, ans = "complete", n-1
			facts["a"] = strconv.Itoa(n)
			question = fmt.Sprintf("Qual é a conectividade de arestas lambda(K_%d)? (digite um número)", n)
			reason = fmt.Sprintf("Todas as %d arestas em um vértice devem ser cortadas para isolá-lo, e kappa <= lambda <= delta força a igualdade em %d para K_%d, então lambda(K_%d) = %d.", n-1, n-1, n, n, ans)
		case 1:
			n := graphRange(3, 15)
			kind, ans = "path", 1
			facts["n"] = strconv.Itoa(n)
			question = fmt.Sprintf("Qual é a conectividade de arestas lambda de uma árvore com %d vértices? (digite um número)", n)
			reason = "Toda aresta de uma árvore é uma ponte, então cortar uma aresta a desconecta e lambda = 1."
		default:
			a := graphRange(2, 6)
			b := graphRange(2, 7)
			m := graphMin(a, b)
			kind, ans = "bipartite", m
			facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
			question = fmt.Sprintf("Qual é a conectividade de arestas lambda(K_{%d,%d})? (digite um número)", a, b)
			reason = fmt.Sprintf("K_{%d,%d} tem grau mínimo %d e o grau mínimo é um limite superior para lambda, enquanto as %d arestas em um vértice do lado menor formam um corte, então lambda = %d.", a, b, m, m, ans)
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// 10. Menger's theorem
// ---------------------------------------------------------------------------

type mengerGen struct{}

func (g *mengerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return mengerProblem()
}

// ---------------------------------------------------------------------------
// 11. Matchings (numeric)
// ---------------------------------------------------------------------------

type matchingGen struct{}

func (g *matchingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(3)
	var prompt, expl, kind string
	var ans int
	facts := map[string]string{}

	switch mode {
	case 0:
		kind = "path"
		n := 3 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 6) // 3..12
		ans = n / 2
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o tamanho do emparelhamento máximo no grafo caminho P_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um emparelhamento é um conjunto de arestas duas a duas não adjacentes. Em um grafo caminho \\(P_n\\), cada aresta emparelhada cobre 2 vértices, e arestas alternadas produzem o emparelhamento máximo: \\(\\nu(P_n) = \\lfloor n / 2 \\rfloor\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), calcule \\(\\lfloor %d / 2 \\rfloor\\).\nSubobjetivo 3: Avaliar e simplificar. Avalie a divisão inteira: %d / 2 = %d.", n, n, n, ans)

	case 1:
		kind = "cycle"
		n := 3 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 6) // 3..12
		ans = n / 2
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o tamanho do emparelhamento máximo no grafo ciclo C_%d?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Em um grafo ciclo \\(C_n\\), escolher arestas alternadas ao redor do perímetro produz o tamanho do emparelhamento máximo: \\(\\nu(C_n) = \\lfloor n / 2 \\rfloor\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), calcule \\(\\lfloor %d / 2 \\rfloor\\).\nSubobjetivo 3: Avaliar e simplificar. Avalie a divisão inteira: %d / 2 = %d.", n, n, n, ans)

	case 2:
		kind = "star"
		n := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5) // 3..10
		ans = 1
		facts["n"] = strconv.Itoa(n)
		prompt = fmt.Sprintf("Qual é o tamanho do emparelhamento máximo no grafo estrela K_{1,%d}?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Um emparelhamento exige arestas que não compartilham nenhum vértice comum. Em um grafo estrela \\(K_{1,k}\\), toda aresta é incidente ao único vértice central.\nSubobjetivo 2: Substituir os parâmetros. Como quaisquer duas arestas compartilham o vértice central, nenhuma duas arestas podem ser incluídas no mesmo emparelhamento.\nSubobjetivo 3: Avaliar e simplificar. O tamanho do emparelhamento máximo de \\(K_{1,%d}\\) é 1.", n)
	}

	facts["kind"] = kind
	facts["answer"] = strconv.Itoa(ans)

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts:       facts,
	}
}

// ---------------------------------------------------------------------------
// 12. Perfect matchings
// ---------------------------------------------------------------------------

type perfectMatchingGen struct{}

func (g *perfectMatchingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return perfectMatchingProblem()
}

// ---------------------------------------------------------------------------
// 13. Tutte's theorem
// ---------------------------------------------------------------------------

type tutteGen struct{}

func (g *tutteGen) Generate(ctx generator.GeneratorContext) generator.Problem { return tutteProblem() }

// ---------------------------------------------------------------------------
// 14. Vertex covers (numeric)
// ---------------------------------------------------------------------------

type vertexCoverGen struct{}

// Generate draws the graph the cover belongs to: a path or a cycle at the first
// ordinal, the worked paths, stars and cycles at the second, and complete
// bipartite graphs, where Koenig's theorem gives the smaller side, at the third.
func (g *vertexCoverGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", n/2
		facts["a"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o tamanho da cobertura por vértices mínima do caminho P_%d? (digite um número)", n)
		reason = fmt.Sprintf("Escolher os vértices 2, 4 e assim por diante cobre todas as arestas de P_%d, e cada vértice escolhido cobre duas arestas, então o mínimo é %d / 2 = %d.", n, n, ans)
	}
	cycleClaim := func() {
		n := graphRange(4, 15)
		// A cover is the complement of an independent set, and the largest
		// independent set of C_n has floor(n/2) vertices, so the smallest cover
		// has n - floor(n/2) = ceil(n/2) vertices. On an odd cycle that is one
		// more than half.
		kind, ans = "cycle", (n+1)/2
		facts["a"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o tamanho da cobertura por vértices mínima do ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("Uma cobertura é o complemento de um conjunto independente, e o maior conjunto independente de C_%d tem floor(%d / 2) = %d vértices, então a menor cobertura tem %d - %d = %d.", n, n, n/2, n, n/2, ans)
	}
	starClaim := func() {
		k := graphRange(3, 14)
		kind, ans = "star", 1
		facts["a"] = strconv.Itoa(k)
		question = fmt.Sprintf("Qual é o tamanho da cobertura por vértices mínima da estrela K_{1,%d}? (digite um número)", k)
		reason = fmt.Sprintf("O centro encontra todas as %d arestas folha, e nenhuma cobertura pode ser menor que um vértice, então o mínimo é 1.", k)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 7)
		b := graphRange(2, 8)
		m := graphMin(a, b)
		kind, ans = "bipartite", m
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Qual é o tamanho da cobertura por vértices mínima de K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("O teorema de Koenig iguala a cobertura ao emparelhamento máximo, e um emparelhamento de K_{%d,%d} satura o lado menor, então o mínimo é %d.", a, b, m)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			pathClaim()
		} else {
			cycleClaim()
		}
	case 2:
		switch rand.Intn(3) {
		case 0:
			pathClaim()
		case 1:
			starClaim()
		default:
			cycleClaim()
		}
	default:
		if rand.Intn(3) == 0 {
			pathClaim()
		} else {
			bipartiteClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// 15. Independent sets (numeric)
// ---------------------------------------------------------------------------

type independentSetGen struct{}

// Generate draws the graph whose independence number is asked for: a path or a
// cycle at the first ordinal, the worked path, star and complete bipartite
// examples at the second, and the star, cycle and bipartite families that
// complement a cover at the third.
func (g *independentSetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", (n+1)/2
		facts["a"] = strconv.Itoa(n)
		question = fmt.Sprintf("Um conjunto independente não tem dois vértices adjacentes. Qual é o tamanho do conjunto independente máximo do caminho P_%d? (digite um número)", n)
		reason = fmt.Sprintf("Os vértices 1, 3, 5 e assim por diante são dois a dois não adjacentes, e nenhum conjunto independente de P_%d é maior, então o máximo é ceil(%d / 2) = %d.", n, n, ans)
	}
	cycleClaim := func() {
		n := graphRange(4, 15)
		kind, ans = "cycle", n/2
		facts["a"] = strconv.Itoa(n)
		question = fmt.Sprintf("Um conjunto independente não tem dois vértices adjacentes. Qual é o tamanho do conjunto independente máximo do ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("Nenhum conjunto independente de C_%d pode conter dois vértices adjacentes, e alternar ao redor do anel dá floor(%d / 2) = %d.", n, n, ans)
	}
	starClaim := func() {
		k := graphRange(3, 14)
		kind, ans = "star", k
		facts["a"] = strconv.Itoa(k)
		question = fmt.Sprintf("Um conjunto independente não tem dois vértices adjacentes. Qual é o tamanho do conjunto independente máximo da estrela K_{1,%d}? (digite um número)", k)
		reason = fmt.Sprintf("Todas as %d folhas são duas a duas não adjacentes, então elas formam um conjunto independente de tamanho %d, e o centro não pode juntar-se a elas.", k, ans)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 7)
		b := graphRange(2, 8)
		m := a
		if b > m {
			m = b
		}
		kind, ans = "bipartite", m
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Um conjunto independente não tem dois vértices adjacentes. Qual é o tamanho do conjunto independente máximo de K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("Todo vértice de um lado é não adjacente ao resto do seu próprio lado, então o lado maior de tamanho %d é independente e nenhum conjunto maior é.", m)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			pathClaim()
		} else {
			cycleClaim()
		}
	case 2:
		switch rand.Intn(3) {
		case 0:
			pathClaim()
		case 1:
			starClaim()
		default:
			bipartiteClaim()
		}
	default:
		switch rand.Intn(3) {
		case 0:
			starClaim()
		case 1:
			cycleClaim()
		default:
			bipartiteClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// 16. The chromatic polynomial (numeric)
// ---------------------------------------------------------------------------

type chromaticPolynomialGen struct{}

// Generate evaluates the chromatic polynomial at a drawn k for a drawn graph:
// a path at the first ordinal where the counting argument is the subject, the
// worked paths, cycles and complete graphs at the second, and complete graphs
// and trees at the third, where the polynomial is evaluated and factored.
func (g *chromaticPolynomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 10)
		k := graphRange(2, 5)
		kind, ans = "path", k*graphIntPow(k-1, n-1)
		facts["n"], facts["k"] = strconv.Itoa(n), strconv.Itoa(k)
		question = fmt.Sprintf("Qual é P(P_%d, %d), o polinômio cromático do caminho P_%d avaliado em %d? (insira um número)", n, k, n, k)
		reason = fmt.Sprintf("Um caminho é colorido a partir de uma extremidade: o primeiro vértice tem %d escolhas e cada um dos outros %d vértices tem %d uma vez fixado seu antecessor, logo P(P_%d, %d) = %d * %d^%d = %d.", k, n-1, k-1, n, k, k, k-1, n-1, ans)
	}
	cycleClaim := func() {
		n := graphRange(3, 9)
		k := graphRange(2, 4)
		sign := 1
		if n%2 == 1 {
			sign = -1
		}
		op := "+"
		if sign < 0 {
			op = "-"
		}
		kind, ans = "cycle", graphIntPow(k-1, n)+sign*(k-1)
		facts["n"], facts["k"] = strconv.Itoa(n), strconv.Itoa(k)
		question = fmt.Sprintf("Qual é P(C_%d, %d), o polinômio cromático do ciclo C_%d avaliado em %d? (insira um número)", n, k, n, k)
		reason = fmt.Sprintf("P(C_n, k) = (k-1)^n + (-1)^n (k-1), logo P(C_%d, %d) = %d^%d %s %d = %d.", n, k, k-1, n, op, k-1, ans)
	}
	completeClaim := func() {
		n := graphRange(3, 6)
		k := graphRange(n, n+4)
		term := 1
		parts := make([]string, 0, n)
		for j := 0; j < n; j++ {
			term *= k - j
			parts = append(parts, strconv.Itoa(k-j))
		}
		kind, ans = "complete", term
		facts["n"], facts["k"] = strconv.Itoa(n), strconv.Itoa(k)
		question = fmt.Sprintf("Qual é P(K_%d, %d), o polinômio cromático de K_%d avaliado em %d? (insira um número)", n, k, n, k)
		reason = fmt.Sprintf("Todo par de vértices de K_%d é adjacente, logo as cores devem ser todas distintas: %s = %d.", n, strings.Join(parts, " * "), ans)
	}
	treeClaim := func() {
		n := graphRange(3, 14)
		k := graphRange(2, 4)
		kind, ans = "tree", k*graphIntPow(k-1, n-1)
		facts["n"], facts["k"] = strconv.Itoa(n), strconv.Itoa(k)
		question = fmt.Sprintf("Qual é P(T_%d, %d), o polinômio cromático de uma árvore com %d vértices avaliado em %d? (insira um número)", n, k, n, k)
		reason = fmt.Sprintf("Uma árvore com %d vértices tem %d arestas e nenhum ciclo, logo o primeiro vértice tem %d escolhas e cada um dos outros %d vértices tem %d: %d * %d^%d = %d.", n, n-1, k, n-1, k-1, k, k-1, n-1, ans)
	}

	switch o {
	case 1:
		pathClaim()
	case 2:
		if rand.Intn(2) == 0 {
			cycleClaim()
		} else {
			completeClaim()
		}
	default:
		if rand.Intn(2) == 0 {
			completeClaim()
		} else {
			treeClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// 17. Brooks' theorem
// ---------------------------------------------------------------------------

type brooksGen struct{}

func (g *brooksGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return brooksProblem()
}

// ---------------------------------------------------------------------------
// 18. Edge coloring (numeric)
// ---------------------------------------------------------------------------

type edgeColoringGen struct{}

// Generate draws the graph whose edge chromatic number is asked for: a cycle or
// a path at the first ordinal, the worked complete graphs and cycles at the
// second, and the stars and paths of Vizing's classification at the third.
func (g *edgeColoringGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", 2
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o número cromático de arestas do caminho P_%d? (insira um número)", n)
		reason = fmt.Sprintf("Arestas consecutivas de P_%d compartilham um vértice e devem diferir, e alternar duas cores faz isso, logo o número cromático de arestas é 2.", n)
	}
	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 3
		if n%2 == 0 {
			ans = 2
			reason = fmt.Sprintf("C_%d é par, logo duas cores se alternam ao redor dele e uma cor não pode colorir duas arestas adjacentes: o número cromático de arestas é 2.", n)
		} else {
			reason = fmt.Sprintf("C_%d é ímpar, logo duas cores não podem se alternar por todo o percurso e três são necessárias: o número cromático de arestas é 3.", n)
		}
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o número cromático de arestas do ciclo C_%d? (insira um número)", n)
	}
	completeClaim := func() {
		n := graphRange(3, 14)
		kind = "complete"
		if n%2 == 0 {
			ans = n - 1
			reason = fmt.Sprintf("K_%d com %d par é 1-fatorável: suas %d arestas se dividem em %d emparelhamentos perfeitos, logo o número cromático de arestas é %d - 1 = %d.", n, n, n*(n-1)/2, n-1, n, ans)
		} else {
			ans = n
			reason = fmt.Sprintf("K_%d com %d ímpar tem %d arestas, e cada classe de cor é um emparelhamento de no máximo %d arestas, logo %d cores cobrem no máximo %d arestas e %d são necessárias; %d são suficientes, então a resposta é %d.", n, n, n*(n-1)/2, (n-1)/2, n-1, (n-1)*(n-1)/2, n, n, ans)
		}
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o número cromático de arestas de K_%d? (insira um número)", n)
	}
	starClaim := func() {
		k := graphRange(2, 14)
		kind, ans = "star", k
		facts["n"] = strconv.Itoa(k)
		question = fmt.Sprintf("Qual é o número cromático de arestas da estrela K_{1,%d}? (insira um número)", k)
		reason = fmt.Sprintf("Todas as %d arestas se encontram no centro, logo duas delas não podem compartilhar uma cor e o número cromático de arestas é %d.", k, ans)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			cycleClaim()
		} else {
			pathClaim()
		}
	case 2:
		if rand.Intn(2) == 0 {
			completeClaim()
		} else {
			cycleClaim()
		}
	default:
		if rand.Intn(2) == 0 {
			starClaim()
		} else {
			pathClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// 19. Perfect graphs
// ---------------------------------------------------------------------------

type perfectGraphGen struct{}

func (g *perfectGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return perfectGraphProblem()
}

// ---------------------------------------------------------------------------
// 20. List coloring (numeric)
// ---------------------------------------------------------------------------

type listColoringGen struct{}

// Generate draws the graph whose list chromatic number is asked for: paths and
// cycles at the first ordinal, the worked even and odd cycles at the second, and
// paths at the third.
func (g *listColoringGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", 2
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o número cromático de listas do caminho P_%d? (insira um número)", n)
		reason = fmt.Sprintf("Colora P_%d a partir de uma extremidade, sempre escolhendo uma cor da lista atual diferente da cor do vértice anterior; cada lista tem duas cores e apenas uma é proibida, logo duas bastam e uma não basta.", n)
	}
	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 3
		if n%2 == 0 {
			ans = 2
			reason = fmt.Sprintf("C_%d é par e todo ciclo par é 2-selecionável: alterne as cores ao redor do anel, e uma cor não pode cobrir duas listas adjacentes. O número cromático de listas é 2.", n)
		} else {
			reason = fmt.Sprintf("C_%d é ímpar, e um ciclo ímpar não é 2-selecionável, logo seu número cromático de listas é 3.", n)
		}
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o número cromático de listas do ciclo C_%d? (insira um número)", n)
	}
	evenOddClaim := func() {
		n := 2 * graphRange(2, 7)
		if rand.Intn(2) == 0 {
			n++
		}
		kind = "cycle"
		parity := "ímpar"
		if n%2 == 0 {
			parity = "par"
			ans = 2
			reason = fmt.Sprintf("C_%d é um ciclo par, e todo ciclo par é 2-selecionável, logo seu número cromático de listas é 2.", n)
		} else {
			ans = 3
			reason = fmt.Sprintf("C_%d é um ciclo ímpar, que não é 2-selecionável, logo seu número cromático de listas é 3.", n)
		}
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Um ciclo par é 2-selecionável e um ciclo ímpar não é. Qual é o número cromático de listas de C_%d, cujo comprimento é %s? (insira um número)", n, parity)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			pathClaim()
		} else {
			cycleClaim()
		}
	case 2:
		evenOddClaim()
	default:
		pathClaim()
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}
