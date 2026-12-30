package graphtheory

// The second graph-theory batch: twenty concepts that take the domain past its
// introductory material into planarity and minors, spectral graph theory,
// extremal and random graphs, and flows and digraphs.
//
// Ten concepts are multiple choice and ten are numeric. Every numeric generator
// publishes the graph parameters its answer follows from, so the tests recompute
// the answer from those facts rather than trusting the author's arithmetic.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Kuratowski's theorem (multiple choice)
// ---------------------------------------------------------------------------

type kuratowskiGen struct{}

func (g *kuratowskiGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return kuratowskiProblem()
}

// ---------------------------------------------------------------------------
// Graph minors (multiple choice)
// ---------------------------------------------------------------------------

type minorGen struct{}

func (g *minorGen) Generate(ctx generator.GeneratorContext) generator.Problem { return minorProblem() }

// ---------------------------------------------------------------------------
// Treewidth (numeric)
// ---------------------------------------------------------------------------

type treewidthGen struct{}

// Generate draws the graph whose treewidth is asked for: trees, paths and cycles
// at the first ordinal, the worked cycles at the second, and grids, complete
// bipartite graphs and complete graphs at the third, where a bounded-width
// dynamic program is the subject.
func (g *treewidthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	treeClaim := func() {
		n := graphRange(4, 15)
		kind, ans = "tree", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a largura de árvore de uma árvore com %d vértices? (insira um número)", n)
		reason = fmt.Sprintf("Sacos que contêm cada um uma aresta, encadeados ao longo da árvore, formam uma decomposição em árvore de largura 1, e as %d arestas da árvore forçam largura pelo menos 1.", n-1)
	}
	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a largura de árvore do caminho P_%d? (insira um número)", n)
		reason = fmt.Sprintf("Um caminho é uma árvore com %d vértices, logo encadear um saco por aresta dá largura 1, e um grafo com uma aresta nunca tem largura 0.", n)
	}
	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 2
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a largura de árvore do ciclo C_%d? (insira um número)", n)
		reason = fmt.Sprintf("Os sacos {1, 2, 3}, {1, 3, 4} até {1, %d - 1, %d} contêm todas as arestas de C_%d, encadeiam-se ao longo de um caminho e mantêm consecutivos os sacos que contêm cada vértice, logo a largura é 2; C_%d não é uma floresta, logo a largura não pode ser 1.", n, n, n, n)
	}
	completeClaim := func() {
		n := graphRange(3, 12)
		kind, ans = "complete", n-1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a largura de árvore do grafo completo K_%d? (insira um número)", n)
		reason = fmt.Sprintf("Todo par dos %d vértices de K_%d é adjacente, então uma bolsa deve conter todos eles e a largura é %d - 1 = %d.", n, n, n, ans)
	}
	gridClaim := func() {
		r := graphRange(3, 8)
		c := graphRange(3, 8)
		m := graphMin(r, c)
		kind, ans = "grid", m
		facts["rows"], facts["cols"] = strconv.Itoa(r), strconv.Itoa(c)
		question = fmt.Sprintf("Qual é a largura de árvore do grafo grade %d por %d? (digite um número)", r, c)
		reason = fmt.Sprintf("Uma grade r por c tem largura de árvore min(r, c), e as bolsas ao longo de uma coluna formam uma decomposição que a atinge, então a largura de árvore da grade %d por %d é %d.", r, c, ans)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 6)
		b := graphRange(2, 7)
		m := graphMin(a, b)
		kind, ans = "bipartite", m
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Qual é a largura de árvore do grafo bipartido completo K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("K_{a,b} tem largura de árvore min(a, b) para a e b positivos, e o lado menor de K_{%d,%d} tem %d vértices, então a largura de árvore é %d.", a, b, m, ans)
	}

	switch o {
	case 1:
		switch rand.Intn(3) {
		case 0:
			treeClaim()
		case 1:
			pathClaim()
		default:
			cycleClaim()
		}
	case 2:
		if rand.Intn(3) == 0 {
			pathClaim()
		} else {
			cycleClaim()
		}
	default:
		switch rand.Intn(3) {
		case 0:
			gridClaim()
		case 1:
			bipartiteClaim()
		default:
			completeClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Graph genus (numeric)
// ---------------------------------------------------------------------------

type genusGen struct{}

// Generate draws the graph whose genus is asked for: cycles and planar graphs at
// the first ordinal, the complete graphs that leave the sphere at the second,
// and the complete and complete bipartite graphs of the genus formulas at the
// third.
func (g *genusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 0
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o gênero do ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("C_%d tem um desenho sem cruzamentos no plano, e o plano é a esfera de gênero 0, então seu gênero é 0.", n)
	}
	planarClaim := func() {
		v := graphRange(4, 15)
		e := v - 1 + rand.Intn(3*v-6-(v-1)+1)
		kind, ans = "planar", 0
		facts["n"] = strconv.Itoa(v)
		facts["m"] = strconv.Itoa(e)
		question = fmt.Sprintf("Um grafo planar conexo tem %d vértices e %d arestas. Qual é o seu gênero? (digite um número)", v, e)
		reason = fmt.Sprintf("O grafo é planar, então ele se imerge na esfera, cujo gênero é 0. Suas %d arestas estão dentro do limite planar 3V - 6 = %d para %d vértices, como um grafo planar deve estar.", e, 3*v-6, v)
	}
	completeClaim := func() {
		n := graphRange(3, 14)
		kind, ans = "complete", graphCeil((n-3)*(n-4), 12)
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o gênero do grafo completo K_%d? (digite um número)", n)
		reason = fmt.Sprintf("A fórmula de Ringel dá gênero(K_n) = ceil((n-3)(n-4)/12), então K_%d tem gênero ceil(%d * %d / 12) = %d.", n, n-3, n-4, ans)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 7)
		b := graphRange(2, 8)
		kind, ans = "bipartite", graphCeil((a-2)*(b-2), 4)
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Qual é o gênero do grafo bipartido completo K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("A fórmula de Ringel para grafos bipartidos completos dá ceil((a-2)(b-2)/4), então K_{%d,%d} tem gênero ceil(%d * %d / 4) = %d.", a, b, a-2, b-2, ans)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			cycleClaim()
		} else {
			planarClaim()
		}
	case 2:
		if rand.Intn(2) == 0 {
			completeClaim()
		} else {
			cycleClaim()
		}
	default:
		if rand.Intn(2) == 0 {
			completeClaim()
		} else {
			bipartiteClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// graphCeil divides a non-negative numerator by a positive denominator and
// rounds up, which is what the genus formulas ask for.
func graphCeil(a, b int) int {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}

// ---------------------------------------------------------------------------
// Outerplanar graphs (numeric)
// ---------------------------------------------------------------------------

type outerplanarGen struct{}

// Generate draws the polygon whose triangulation bounds the edge count. The
// three ordinals ask the same arithmetic through the three routes the section
// takes: the edge bound itself, the polygon-and-diagonals count and the maximal
// outerplanar graph.
func (g *outerplanarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	n := graphRange(3, 15)
	ans := 2*n - 3
	facts := map[string]string{"n": strconv.Itoa(n)}

	var question, reason string
	switch o {
	case 1:
		question = fmt.Sprintf("Um grafo simples é outerplanar quando pode ser desenhado no plano com todos os vértices na face externa. Qual é o número máximo de arestas de um grafo outerplanar com %d vértices? (digite um número)", n)
		reason = fmt.Sprintf("Um grafo outerplanar maximal com n vértices tem 2n - 3 arestas, então com n = %d o máximo é 2 * %d - 3 = %d.", n, n, ans)
	case 2:
		question = fmt.Sprintf("Um polígono triangulado tem %d vértices. Ele usa seus %d lados e então adiciona diagonais que não se cruzam até que nenhuma mais caiba. Quantas arestas tem a triangulação? (digite um número)", n, n)
		reason = fmt.Sprintf("Uma triangulação de um n-gono tem n lados e n - 3 diagonais, então com n = %d há %d + %d = %d arestas.", n, n, n-3, ans)
	default:
		question = fmt.Sprintf("Um grafo outerplanar maximal com %d vértices é um polígono triangulado. Quantas arestas ele tem? (digite um número)", n)
		reason = fmt.Sprintf("Adicionar qualquer aresta a um grafo outerplanar maximal quebraria a outerplanaridade, e o polígono triangulado com %d vértices tem 2 * %d - 3 = %d arestas.", n, n, ans)
	}

	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Adjacency matrix (numeric)
// ---------------------------------------------------------------------------

type adjacencyGen struct{}

func (g *adjacencyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	walkClaim := func(kindName, symbol string, n, length int) {
		from := rand.Intn(n)
		to := rand.Intn(n)
		kind = kindName
		ans = graphWalks(kindName, n, from, to, length)
		facts["n"] = strconv.Itoa(n)
		facts["i"] = strconv.Itoa(from + 1)
		facts["j"] = strconv.Itoa(to + 1)
		facts["length"] = strconv.Itoa(length)
		label := graphGraphName(kindName, n)
		question = fmt.Sprintf("Em %s, quantos passeios de comprimento %d vão do vértice %d ao vértice %d? (digite um número)", label, length, from+1, to+1)
		if length == 1 {
			reason = fmt.Sprintf("Um passeio de comprimento 1 é uma única aresta, então a contagem é a entrada (%d,%d) da matriz de adjacência de %s_%d, que é %d.", from+1, to+1, symbol, n, ans)
		} else {
			reason = fmt.Sprintf("A entrada (%d,%d) de A^%d conta os passeios de comprimento %d do vértice %d ao vértice %d em %s_%d, e somando as contagens um passo de cada vez obtém-se %d.", from+1, to+1, length, length, from+1, to+1, symbol, n, ans)
		}
	}

	// A closed walk of length two is the row sum of the adjacency matrix, so the
	// first ordinal asks for the matrix and its row sums through one count.
	degreeClaim := func(kindName, symbol string, n int) {
		v := rand.Intn(n)
		kind = kindName
		ans = graphWalks(kindName, n, v, v, 2)
		facts["n"] = strconv.Itoa(n)
		facts["i"] = strconv.Itoa(v + 1)
		facts["j"] = strconv.Itoa(v + 1)
		facts["length"] = "2"
		question = fmt.Sprintf("Em %s, quantos passeios de comprimento 2 começam e terminam no vértice %d? (digite um número)", graphGraphName(kindName, n), v+1)
		reason = fmt.Sprintf("Cada vizinho do vértice %d dá um passeio de ida e volta, então a contagem é o seu grau, que também é a entrada (%d,%d) de A^2 e a soma da linha %d de A: %d.", v+1, v+1, v+1, v+1, ans)
	}

	switch o {
	case 1:
		switch rand.Intn(3) {
		case 0:
			degreeClaim("path", "P", graphRange(3, 12))
		case 1:
			degreeClaim("cycle", "C", graphRange(3, 12))
		default:
			degreeClaim("complete", "K", graphRange(3, 12))
		}
	case 2:
		switch rand.Intn(3) {
		case 0:
			walkClaim("path", "P", graphRange(3, 12), 2)
		case 1:
			walkClaim("cycle", "C", graphRange(3, 12), 2)
		default:
			walkClaim("complete", "K", graphRange(3, 12), 2)
		}
	default:
		if rand.Intn(2) == 0 {
			walkClaim("cycle", "C", graphRange(3, 12), 3)
		} else {
			walkClaim("complete", "K", graphRange(3, 10), 2)
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// graphGraphName renders a named graph family for a question stem.
func graphGraphName(kindName string, n int) string {
	switch kindName {
	case "path":
		return fmt.Sprintf("o caminho P_%d", n)
	case "cycle":
		return fmt.Sprintf("o ciclo C_%d", n)
	default:
		return fmt.Sprintf("o grafo completo K_%d", n)
	}
}

// ---------------------------------------------------------------------------
// Laplacian matrix (numeric)
// ---------------------------------------------------------------------------

type laplacianGen struct{}

// Generate draws the graph whose Laplacian is inspected. The zero eigenvalue
// count is the number of connected components, so a connected graph answers 1
// and a disjoint union answers the number of pieces. The first ordinal asks for
// a connected graph, the second for a disjoint union, and the third for the
// connected families the later section uses.
func (g *laplacianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantos autovalores do laplaciano do caminho P_%d são iguais a zero? (digite um número)", n)
		reason = fmt.Sprintf("P_%d é conexo, e um grafo conexo tem exatamente um autovalor zero do laplaciano, então a multiplicidade é 1.", n)
	}
	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantos autovalores do laplaciano do ciclo C_%d são iguais a zero? (digite um número)", n)
		reason = fmt.Sprintf("C_%d é conexo, então o núcleo do seu laplaciano é gerado pelo vetor de todos os uns e o autovalor zero tem multiplicidade 1.", n)
	}
	treeClaim := func() {
		n := graphRange(4, 15)
		kind, ans = "tree", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantos autovalores do laplaciano de uma árvore com %d vértices são iguais a zero? (digite um número)", n)
		reason = fmt.Sprintf("Toda árvore é conexa, e com %d vértices o laplaciano tem exatamente um autovalor zero.", n)
	}
	completeClaim := func() {
		n := graphRange(3, 12)
		kind, ans = "complete", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantos autovalores do laplaciano do grafo completo K_%d são iguais a zero? (digite um número)", n)
		reason = fmt.Sprintf("K_%d é conexo com autovalores do laplaciano 0 e %d repetido %d vezes, então exatamente um autovalor é zero.", n, n, n-1)
	}
	disjointClaim := func() {
		k := graphRange(2, 7)
		m := graphRange(3, 10)
		kind, ans = "disjoint", k
		facts["components"] = strconv.Itoa(k)
		facts["m"] = strconv.Itoa(m)
		question = fmt.Sprintf("Quantos autovalores do Laplaciano de %d cópias disjuntas do ciclo C_%d são iguais a zero? (digite um número)", k, m)
		reason = fmt.Sprintf("Cada componente conexa contribui com exatamente um autovalor zero, e %d ciclos disjuntos têm %d componentes, então a multiplicidade é %d.", k, k, ans)
	}

	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			pathClaim()
		} else {
			completeClaim()
		}
	case 2:
		disjointClaim()
	default:
		switch rand.Intn(3) {
		case 0:
			treeClaim()
		case 1:
			cycleClaim()
		default:
			completeClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Matrix-tree theorem (numeric)
// ---------------------------------------------------------------------------

type matrixTreeGen struct{}

// Generate draws the graph whose spanning-tree count the matrix-tree theorem
// supplies: cycles and paths at the first ordinal, complete graphs under
// Cayley's formula at the second, and complete and complete bipartite graphs at
// the third.
func (g *matrixTreeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", n
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantas árvores geradoras tem o ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("Toda árvore geradora de C_%d é o ciclo com uma aresta removida, então as %d arestas dão %d árvores geradoras.", n, n, ans)
	}
	pathClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "path", 1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantas árvores geradoras tem o caminho P_%d? (digite um número)", n)
		reason = fmt.Sprintf("P_%d já é uma árvore e gera a si mesmo, então tem exatamente 1 árvore geradora.", n)
	}
	completeClaim := func() {
		n := graphRange(3, 9)
		kind, ans = "complete", graphIntPow(n, n-2)
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Quantas árvores geradoras tem o grafo completo K_%d? (digite um número)", n)
		reason = fmt.Sprintf("A fórmula de Cayley dá n^(n-2) árvores geradoras, então K_%d tem %d^%d = %d.", n, n, n-2, ans)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 6)
		b := graphRange(2, 7)
		kind, ans = "bipartite", graphIntPow(a, b-1)*graphIntPow(b, a-1)
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Quantas árvores geradoras tem o grafo bipartido completo K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("K_{a,b} tem a^(b-1) b^(a-1) árvores geradoras, então K_{%d,%d} tem %d^%d * %d^%d = %d.", a, b, a, b-1, b, a-1, ans)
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
			completeClaim()
		} else {
			bipartiteClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Spectral radius (numeric)
// ---------------------------------------------------------------------------

type spectralRadiusGen struct{}

// Generate draws the graph whose spectral radius is asked for. The first ordinal
// takes the bound through complete graphs, the second through the regular
// families the section works, and the third through the Perron-Frobenius bounds
// on regular graphs of a drawn degree.
func (g *spectralRadiusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	completeClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "complete", n-1
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o raio espectral do grafo completo K_%d? (digite um número)", n)
		reason = fmt.Sprintf("K_%d é %d-regular, e o vetor de todos os uns é autovetor de todo grafo regular com autovalor igual ao seu grau, então o raio espectral é %d.", n, n-1, ans)
	}
	cycleClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "cycle", 2
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é o raio espectral do ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("C_%d é 2-regular, então o vetor de todos os uns é autovetor com autovalor 2 e o raio espectral é 2.", n)
	}
	bipartiteClaim := func() {
		d := graphRange(2, 13)
		kind, ans = "regular", d
		facts["d"] = strconv.Itoa(d)
		question = fmt.Sprintf("Qual é o raio espectral do grafo bipartido completo K_{%d,%d}? (digite um número)", d, d)
		reason = fmt.Sprintf("K_{%d,%d} é %d-regular, então o vetor de todos os uns é autovetor com autovalor %d e o raio espectral é %d.", d, d, d, d, ans)
	}
	hypercubeClaim := func() {
		d := graphRange(2, 12)
		kind, ans = "regular", d
		facts["d"] = strconv.Itoa(d)
		question = fmt.Sprintf("Qual é o raio espectral do hipercubo %d-dimensional Q_%d? (digite um número)", d, d)
		reason = fmt.Sprintf("Q_%d é %d-regular: cada vértice troca uma de suas %d coordenadas, então tem %d vizinhos e o raio espectral é %d.", d, d, d, d, ans)
	}

	switch o {
	case 1:
		completeClaim()
	case 2:
		if rand.Intn(2) == 0 {
			bipartiteClaim()
		} else {
			cycleClaim()
		}
	default:
		if rand.Intn(2) == 0 {
			hypercubeClaim()
		} else {
			bipartiteClaim()
		}
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Algebraic connectivity (numeric)
// ---------------------------------------------------------------------------

type spectralGapGen struct{}

// Generate draws the graph whose algebraic connectivity is asked for: complete
// graphs at the first ordinal, the cycles whose cosine formula is exact at
// lengths 4 and 6 together with the stars that bottleneck at 1 at the second,
// and complete bipartite graphs at the third.
//
// The cycle question is restricted to lengths 4 and 6 on purpose. For other
// lengths 2 - 2cos(2pi/n) is not an integer, and an integer answer would be a
// rounding of the truth rather than the truth.
func (g *spectralGapGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}
	var kind, question, reason string
	ans := 0

	completeClaim := func() {
		n := graphRange(3, 15)
		kind, ans = "complete", n
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a conectividade algébrica do grafo completo K_%d? (digite um número)", n)
		reason = fmt.Sprintf("Os autovalores do Laplaciano de K_n são 0 e n repetido n - 1 vezes, então o segundo menor autovalor de K_%d é %d.", n, ans)
	}
	cycleClaim := func() {
		n := 4
		if rand.Intn(2) == 0 {
			n = 6
		}
		kind, ans = "cycle", 1
		if n == 4 {
			ans = 2
		}
		facts["n"] = strconv.Itoa(n)
		question = fmt.Sprintf("Qual é a conectividade algébrica do ciclo C_%d? (digite um número)", n)
		reason = fmt.Sprintf("Para C_n o segundo menor autovalor do Laplaciano é 2 - 2cos(2pi/n), e em n = %d ele é %d.", n, ans)
	}
	starClaim := func() {
		k := graphRange(3, 14)
		kind, ans = "star", 1
		facts["n"] = strconv.Itoa(k)
		question = fmt.Sprintf("Qual é a conectividade algébrica da estrela K_{1,%d}? (digite um número)", k)
		reason = fmt.Sprintf("Os autovalores do Laplaciano de K_{1,%d} são 0, 1 repetido %d vezes, e %d, então o segundo menor é 1.", k, k-1, k+1)
	}
	bipartiteClaim := func() {
		a := graphRange(2, 7)
		b := graphRange(2, 8)
		m := graphMin(a, b)
		kind, ans = "bipartite", m
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question = fmt.Sprintf("Qual é a conectividade algébrica do grafo bipartido completo K_{%d,%d}? (digite um número)", a, b)
		reason = fmt.Sprintf("Os autovalores do Laplaciano de K_{a,b} são 0, a, b e a + b, então o segundo menor é min(a, b) = %d aqui.", m)
	}

	switch o {
	case 1:
		completeClaim()
	case 2:
		if rand.Intn(2) == 0 {
			cycleClaim()
		} else {
			starClaim()
		}
	default:
		bipartiteClaim()
	}

	facts["kind"] = kind
	return graphNumeric(o, question, ans, reason, facts)
}

// ---------------------------------------------------------------------------
// Mantel's theorem (numeric)
// ---------------------------------------------------------------------------

type mantelGen struct{}

func (g *mantelGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 3 + rand.Intn(22)
	max := n * n / 4
	left := n / 2
	right := n - left
	answer := strconv.Itoa(max)
	return generator.Problem{
		Question: fmt.Sprintf("Pelo teorema de Mantel, qual é o número máximo de arestas em um grafo sem triângulos com %d vértices? (digite um número)", n),
		Answer:   answer,
		Explanation: fmt.Sprintf("O limite é floor(n^2/4), atingido pelo grafo bipartido completo balanceado: floor(%d^2/4) = %d, com partes de tamanhos %d e %d, então %d vezes %d arestas.",
			n, max, left, right, left, right),
		Facts: map[string]string{"n": strconv.Itoa(n), "answer": answer},
	}
}

// ---------------------------------------------------------------------------
// Turán's theorem (numeric)
// ---------------------------------------------------------------------------

type turanGen struct{}

// Generate draws n and r for the Turán graph. The first ordinal takes r = 2,
// where the bound is Mantel's, the second r = 3, the case the worked example
// uses, and the third the general r of the quadratic formula. r stays at most 6
// because the balanced part sizes must give exactly (r-1)n^2/(2r) edges, and
// that identity holds for every n only up to r = 7.
func (g *turanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	var n, r int
	switch o {
	case 1:
		r = 2
		n = graphRange(4, 16)
	case 2:
		r = 3
		n = graphRange(5, 17)
	default:
		r = graphRange(4, 6)
		n = graphRange(r+1, 19)
	}
	// The balanced complete r-partite graph has parts as equal as possible; its
	// edge count is what Turán's theorem asserts is maximal.
	base, extra := n/r, n%r
	edges := 0
	for i := 0; i < r; i++ {
		for j := i + 1; j < r; j++ {
			left, right := base, base
			if i < extra {
				left++
			}
			if j < extra {
				right++
			}
			edges += left * right
		}
	}
	parts := make([]string, 0, r)
	for i := 0; i < r; i++ {
		size := base
		if i < extra {
			size++
		}
		parts = append(parts, strconv.Itoa(size))
	}
	question := fmt.Sprintf("Pelo teorema de Turán, qual é o número máximo de arestas em um grafo com %d vértices que não contém K_%d? (digite um número)", n, r+1)
	reason := fmt.Sprintf("O grafo de Turán T_%d(%d) divide os %d vértices em %d partes de tamanhos %s e liga cada par de vértices em partes diferentes, dando %d arestas, e nenhum grafo sem K_%d com %d vértices tem mais.", r, n, n, r, strings.Join(parts, ", "), edges, r+1, n)
	return graphNumeric(o, question, edges, reason, map[string]string{"n": strconv.Itoa(n), "r": strconv.Itoa(r)})
}

// ---------------------------------------------------------------------------
// Ramsey numbers (numeric)
// ---------------------------------------------------------------------------

// graphRamseyValues holds the Ramsey numbers whose exact value is known for
// every pair this generator draws. The two-argument family is the elementary
// identity R(2, k) = k, computed rather than listed, so only the pairs with both
// arguments at least 3 need a table.
var graphRamseyValues = map[[2]int]int{
	{3, 3}: 6, {3, 4}: 9, {3, 5}: 14, {3, 6}: 18, {3, 7}: 23, {3, 8}: 28,
	{4, 4}: 18, {4, 5}: 25,
}

// graphRamseyPairs lists the pairs above in a fixed order, so the draw is
// reproducible without sorting a map's keys.
var graphRamseyPairs = [][2]int{{3, 3}, {3, 4}, {3, 5}, {3, 6}, {3, 7}, {3, 8}, {4, 4}, {4, 5}}

type ramseyGen struct{}

// Generate draws a Ramsey question in one of three families: the identity
// R(2, k) = k, the small exact values of R(3, k) and R(4, k), and the
// Erdős-Szekeres upper bound R(a, b) <= C(a+b-2, a-1), which is what a learner
// can actually compute for the pairs whose exact value is still open.
func (g *ramseyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	facts := map[string]string{}

	switch o {
	case 1:
		k := graphRange(3, 14)
		facts["kind"] = "two"
		facts["a"], facts["b"] = "2", strconv.Itoa(k)
		question := fmt.Sprintf("Qual é o número de Ramsey R(2,%d), o menor n tal que toda coloração em vermelho e azul das arestas de K_n contém um K_2 vermelho ou um K_%d azul? (digite um número)", k, k)
		reason := fmt.Sprintf("R(2,k) = k: uma coloração de K_%d sem aresta vermelha é totalmente azul, e então contém um K_%d azul, enquanto K_%d ainda pode ser colorido todo de azul sem um K_%d azul, então %d é o menor n assim.", k, k, k-1, k, k)
		return graphNumeric(o, question, k, reason, facts)
	case 2:
		// R(a,b) = R(b,a): swapping the two colours turns a red K_a into a blue
		// K_a, so both orders of the same pair are the same number and the two
		// orders are two different questions.
		pair := graphRamseyPairs[rand.Intn(len(graphRamseyPairs))]
		a, b := pair[0], pair[1]
		if a != b && rand.Intn(2) == 0 {
			a, b = b, a
		}
		answer := graphRamseyValues[pair]
		facts["kind"] = "exact"
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question := fmt.Sprintf("Qual é o número de Ramsey R(%d,%d), o menor n tal que toda coloração em vermelho e azul das arestas de K_n contém um K_%d vermelho ou um K_%d azul? (digite um número)", a, b, a, b)
		reason := fmt.Sprintf("R(%d,%d) = %d: alguma coloração em vermelho e azul de K_%d evita tanto um K_%d vermelho quanto um K_%d azul, e toda coloração de K_%d contém um deles, então %d é o menor n assim. O valor é simétrico, R(a,b) = R(b,a), porque trocar as duas cores troca as duas cliques.", a, b, answer, answer-1, a, b, answer, answer)
		return graphNumeric(o, question, answer, reason, facts)
	default:
		a := graphRange(3, 6)
		b := graphRange(3, 6)
		bound := graphChoose(a+b-2, a-1)
		facts["kind"] = "bound"
		facts["a"], facts["b"] = strconv.Itoa(a), strconv.Itoa(b)
		question := fmt.Sprintf("Pelo limite de Erdős-Szekeres R(a,b) <= C(a+b-2, a-1), qual limite superior ele dá para R(%d,%d)? (digite um número)", a, b)
		reason := fmt.Sprintf("Substitua a = %d e b = %d: C(%d + %d - 2, %d - 1) = C(%d, %d) = %d, então R(%d,%d) é no máximo %d.", a, b, a, b, a, a+b-2, a-1, bound, a, b, bound)
		return graphNumeric(o, question, bound, reason, facts)
	}
}

// ---------------------------------------------------------------------------
// Random graph thresholds (multiple choice)
// ---------------------------------------------------------------------------

type randomThresholdGen struct{}

func (g *randomThresholdGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return randomThresholdProblem()
}

// ---------------------------------------------------------------------------
// Moore bound (numeric)
// ---------------------------------------------------------------------------

type mooreBoundGen struct{}

// Generate draws the degree the Moore bound is evaluated at. The three ordinals
// ask it as the degree-and-diameter count, as the Petersen graph worked example
// and as the definition of a Moore graph.
func (g *mooreBoundGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	var question, reason string
	var d int
	switch o {
	case 1:
		d = graphRange(1, 14)
		question = fmt.Sprintf("Qual é a cota de Moore d^2 + 1 sobre o número de vértices de um grafo com grau máximo %d e diâmetro 2? (digite um número)", d)
		reason = fmt.Sprintf("Conte o próprio vértice, seus %d vizinhos e os no máximo %d * %d vértices a distância dois: 1 + %d + %d = %d.", d, d, d-1, d, d*(d-1), d*d+1)
	case 2:
		d = graphRange(2, 14)
		question = fmt.Sprintf("Um grafo tem grau máximo %d e diâmetro 2. Quantos vértices ele pode ter no máximo, pela cota de Moore? (digite um número)", d)
		reason = fmt.Sprintf("A distância 0 há 1 vértice, a distância 1 no máximo %d, e a distância 2 no máximo %d * %d, então a cota é 1 + %d + %d = %d.", d, d, d-1, d, d*(d-1), d*d+1)
	default:
		d = graphRange(2, 14)
		question = fmt.Sprintf("Qual é a cota de Moore para um grafo de grau máximo %d e diâmetro 2? Um grafo de Moore é um grafo que atinge a cota exatamente. (digite um número)", d)
		reason = fmt.Sprintf("A cota conta o próprio vértice, seus %d vizinhos e no máximo %d * %d vértices a distância dois: 1 + %d + %d = %d. Um grafo de Moore atinge essa cota com igualdade.", d, d, d-1, d, d*(d-1), d*d+1)
	}
	return graphNumeric(o, question, d*d+1, reason, map[string]string{"d": strconv.Itoa(d)})
}

// ---------------------------------------------------------------------------
// Max-flow min-cut (numeric)
// ---------------------------------------------------------------------------

type maxFlowGen struct{}

// Generate draws a small layered network and computes its maximum flow with
// Edmonds-Karp, so the answer is derived from the drawn capacities rather than
// read from a table. The three ordinals draw networks of different shapes: a
// chain with few chords, a pair of parallel paths and a denser layered network.
func (g *maxFlowGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	var nodes, chords, minCap, maxCap int
	switch o {
	case 1:
		nodes, chords, minCap, maxCap = graphRange(3, 5), graphRange(0, 2), 2, 9
	case 2:
		nodes, chords, minCap, maxCap = graphRange(3, 4), graphRange(2, 3), 1, 9
	default:
		nodes, chords, minCap, maxCap = graphRange(4, 6), graphRange(3, 6), 1, 9
	}
	sink := nodes - 1
	edges := make([][3]int, 0, nodes+chords)
	seen := map[[2]int]bool{}
	put := func(u, v, c int) {
		if u >= v || seen[[2]int{u, v}] {
			return
		}
		seen[[2]int{u, v}] = true
		edges = append(edges, [3]int{u, v, c})
	}
	// A chain from source to sink keeps the flow positive and the network
	// connected; the chords add the alternative routes that make the cut
	// interesting.
	for i := 0; i < sink; i++ {
		put(i, i+1, graphRange(minCap, maxCap))
	}
	for i := 0; i < chords; i++ {
		u := rand.Intn(nodes)
		v := rand.Intn(nodes)
		if u == v {
			continue
		}
		if u > v {
			u, v = v, u
		}
		put(u, v, graphRange(minCap, maxCap))
	}
	answer := graphMaxFlowValue(nodes, edges)

	parts := make([]string, 0, len(edges))
	specs := make([]string, 0, len(edges))
	for _, e := range edges {
		parts = append(parts, fmt.Sprintf("%d->%d (%d)", e[0], e[1], e[2]))
		specs = append(specs, fmt.Sprintf("%d,%d,%d", e[0], e[1], e[2]))
	}
	question := fmt.Sprintf("Uma rede tem fonte 0, sumidouro %d e arestas %s. Qual é o fluxo máximo? (digite um número)", sink, strings.Join(parts, ", "))
	reason := fmt.Sprintf("Aumentar ao longo de caminhos residuais até que nenhum reste envia %d unidades da fonte 0 ao sumidouro %d, e pelo teorema do fluxo máximo-corte mínimo nenhum corte desta rede tem capacidade menor, então o fluxo máximo é %d.", answer, sink, answer)
	return graphNumeric(o, question, answer, reason, map[string]string{
		"nodes": strconv.Itoa(nodes),
		"edges": strings.Join(specs, ";"),
		"s":     "0",
		"t":     strconv.Itoa(sink),
	})
}

// ---------------------------------------------------------------------------
// Tournaments (numeric)
// ---------------------------------------------------------------------------

type tournamentGen struct{}

// Generate draws the order of the tournament. The first ordinal counts its
// games, the second orients them and raises two to that count, and the third
// reads the score sequence, whose total is the same game count.
func (g *tournamentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := graphOrdinal(ctx)
	var question, reason, kind string
	var n, answer int
	switch o {
	case 1:
		n = graphRange(3, 15)
		kind, answer = "games", n*(n-1)/2
		question = fmt.Sprintf("Um torneio em %d vértices orienta cada aresta de K_%d. Quantos jogos ele decide? (digite um número)", n, n)
		reason = fmt.Sprintf("Cada um dos %d jogos é uma aresta de K_%d, e K_%d tem %d * %d / 2 = %d arestas.", answer, n, n, n, n-1, answer)
	case 2:
		if rand.Intn(2) == 0 {
			n = graphRange(1, 8)
			kind, answer = "count", graphIntPow(2, n*(n-1)/2)
			question = fmt.Sprintf("Um torneio orienta cada aresta de K_n. Quantos torneios distintos existem em %d vértices rotulados? (digite um número)", n)
			reason = fmt.Sprintf("K_%d tem %d * %d / 2 = %d jogos e cada um é orientado de uma de duas maneiras, então há 2^%d = %d torneios.", n, n, n-1, n*(n-1)/2, n*(n-1)/2, answer)
		} else {
			n = graphRange(3, 6)
			kind, answer = "transitive", graphFactorial(n)
			question = fmt.Sprintf("Um torneio é transitivo quando seus vértices podem ser listados de modo que cada aresta aponte de um vértice anterior para um posterior. Quantos torneios transitivos existem em %d vértices rotulados? (digite um número)", n)
			reason = fmt.Sprintf("Um torneio transitivo é determinado pela ordem linear de seus %d vértices, e duas ordens não dão a mesma orientação, então há %d! = %d deles.", n, n, answer)
		}
	default:
		n = graphRange(3, 15)
		if rand.Intn(2) == 0 {
			kind, answer = "scores", n*(n-1)/2
			question = fmt.Sprintf("Um torneio em %d vértices tem um grau de saída por vértice, chamado de pontuação. Qual é a soma de todas as %d pontuações? (digite um número)", n, n)
			reason = fmt.Sprintf("Cada um dos %d jogos adiciona exatamente um a exatamente uma pontuação, então as pontuações somam o número de jogos, %d * %d / 2 = %d.", n*(n-1)/2, n, n-1, answer)
		} else {
			kind, answer = "path", n-1
			question = fmt.Sprintf("Todo torneio tem um caminho hamiltoniano, um caminho direcionado que visita cada vértice uma vez. Quantas arestas tem esse caminho em um torneio com %d vértices? (digite um número)", n)
			reason = fmt.Sprintf("Um caminho que visita %d vértices uma vez usa uma aresta entre cada par consecutivo, então tem %d - 1 = %d arestas.", n, n, answer)
		}
	}
	return graphNumeric(o, question, answer, reason, map[string]string{"n": strconv.Itoa(n), "kind": kind})
}

// ---------------------------------------------------------------------------
// Strong connectivity (multiple choice)
// ---------------------------------------------------------------------------

type strongConnectivityGen struct{}

func (g *strongConnectivityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return strongConnectivityProblem()
}

// ---------------------------------------------------------------------------
// Topological sort (multiple choice)
// ---------------------------------------------------------------------------

type topologicalSortGen struct{}

func (g *topologicalSortGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return topologicalSortProblem()
}

// ---------------------------------------------------------------------------
// Counting paths in a DAG (numeric)
// ---------------------------------------------------------------------------

type dagPathsGen struct{}

func (g *dagPathsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// A layered DAG: edges only run from one layer to the next, ending at a
	// single sink, so the path count is computed by dynamic programming rather
	// than read from a table.
	layers := 2 + rand.Intn(3)
	width := 1 + rand.Intn(3)
	nodes := layers*width + 1
	sink := nodes - 1
	counts := make([]int, width)
	for i := range counts {
		counts[i] = 1
	}
	edges := [][2]int{}
	for l := 0; l < layers-1; l++ {
		next := make([]int, width)
		for j := 0; j < width; j++ {
			for i := 0; i < width; i++ {
				if rand.Intn(4) == 0 {
					continue
				}
				edges = append(edges, [2]int{l*width + i, (l+1)*width + j})
				next[j] += counts[i]
			}
			if next[j] == 0 {
				i := rand.Intn(width)
				edges = append(edges, [2]int{l*width + i, (l+1)*width + j})
				next[j] += counts[i]
			}
		}
		counts = next
	}
	total := 0
	for j := 0; j < width; j++ {
		edges = append(edges, [2]int{(layers-1)*width + j, sink})
		total += counts[j]
	}
	parts := make([]string, 0, len(edges))
	for _, e := range edges {
		parts = append(parts, strconv.Itoa(e[0])+","+strconv.Itoa(e[1]))
	}
	// Count only paths that start at vertex 0. Edges were appended layer by
	// layer, so a single forward sweep is a topological order.
	paths := make([]int, nodes)
	paths[0] = 1
	for _, e := range edges {
		paths[e[1]] += paths[e[0]]
	}
	total = paths[sink]
	return generator.Problem{
		Question: fmt.Sprintf("No DAG com vértices 0..%d e arestas %s, quantos caminhos direcionados vão de 0 a %d? (digite um número)", sink, edgeList(parts), sink),
		Answer:   strconv.Itoa(total),
		Explanation: "Uma programação dinâmica sobre uma ordem topológica soma as contagens de caminhos dos predecessores de cada vértice, " +
			"então cada caminho é contado exatamente uma vez.",
		Facts: map[string]string{
			"nodes": strconv.Itoa(nodes), "edges": strings.Join(parts, ";"),
			"s": "0", "t": strconv.Itoa(sink), "answer": strconv.Itoa(total),
		},
	}
}

// edgeList renders edges for the question text, e.g. 0->1, 1->2.
func edgeList(parts []string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.Replace(p, ",", "->", 1))
	}
	return strings.Join(out, ", ")
}
