package discrete

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func Register(reg *generator.Registry) {
	// Concepts added by the 2026 content expansion.
	for id, kind := range map[string]string{
		"discrete.recurrence.master_theorem": "master_theorem",
		"discrete.logic.boolean_functions":   "boolean_functions",
		"discrete.combinatorics.burnside":    "burnside",
		"discrete.combinatorics.egf":         "egf",
		"discrete.logic.resolution":          "resolution",
		"discrete.sets.relation_closure":     "relation_closure",
		"discrete.automata.fsm":              "fsm",
		"discrete.proof.cases":               "proof_cases",
		"discrete.coding.hamming":            "hamming",
	} {
		reg.Register(id, &discBridgeGen{kind: kind})
	}
	reg.Register("discrete.logic.propositions", &propositionsGen{})
	reg.Register("discrete.logic.connectives", &connectivesGen{})
	reg.Register("discrete.logic.truth_tables", &truthTablesGen{})
	reg.Register("discrete.logic.quantifiers", &quantifiersGen{})
	reg.Register("discrete.sets.operations", &setOpsGen{})
	reg.Register("discrete.sets.venn", &vennGen{})
	reg.Register("discrete.combinatorics.permutations", &permutationsGen{})
	reg.Register("discrete.combinatorics.combinations", &combinationsGen{})
	reg.Register("discrete.combinatorics.pascal", &pascalGen{})
	reg.Register("discrete.graphs.basics", &graphBasicsGen{})
	reg.Register("discrete.graphs.paths", &graphPathsGen{})
	reg.Register("discrete.graphs.trees", &treesGen{})
	reg.Register("discrete.sequences.recurrence", &recurrenceGen{})
	reg.Register("discrete.proof.induction", &inductionGen{})

	reg.Register("discrete.combinatorics.binomial_theorem", &binomialTheoremGen{})
	reg.Register("discrete.logic.equivalence", &equivalenceGen{})
	reg.Register("discrete.sets.relations", &relationsGen{})
	reg.Register("discrete.combinatorics.pigeonhole", &pigeonholeConvertedGen{})
	reg.Register("discrete.graphs.eulerian", &eulerianGen{})
	reg.Register("discrete.proof.strong_induction", &strongInductionGen{})
	reg.Register("discrete.combinatorics.stars_bars", &starsBarsConvertedGen{})
	reg.Register("discrete.graphs.coloring", &coloringGen{})
	reg.Register("discrete.proof.contradiction", &contradictionGen{})
	reg.Register("discrete.sets.inclusion_exclusion", &inclusionExclusionConvertedGen{})
	reg.Register("discrete.sequences.generating_functions", &generatingFunctionsGen{})

	registerBatch(reg)
	registerCombinatoricsBatch(reg)
	registerWave6(reg)
	registerWave6Remaining(reg)
	registerWave27(reg)
}

// ----- 1. propositions -----

type propositionsGen struct{}

func (g *propositionsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		statement string
		isProp    string
		reason    string
	}
	table := []entry{
		{"2 + 2 = 4", "sim", "É uma declaração declarativa com um valor-verdade definido (verdadeiro)."},
		{"O céu é azul.", "sim", "É uma declaração declarativa com um valor-verdade definido (verdadeiro)."},
		{"x é grande.", "não", "É ambíguo, 'grande' não está bem definido sem contexto."},
		{"5 é um número par.", "sim", "É uma declaração declarativa com um valor-verdade definido (falso)."},
		{"Que horas são?", "não", "É uma pergunta, não uma declaração declarativa."},
		{"Por favor, sente-se.", "não", "É um comando, não uma declaração declarativa."},
		{"1 + 1 = 3", "sim", "É uma declaração declarativa com um valor-verdade definido (falso)."},
		{"Esta frase é falsa.", "não", "É um paradoxo, não pode ter um valor-verdade consistente."},
	}
	// Production question: count propositions in a random sample of 3-5
	// statements, so every draw has a typed numeric answer.
	k := 3 + rand.Intn(3)
	idx := rand.Perm(len(table))[:k]
	count := 0
	parts := make([]string, k)
	for i, j := range idx {
		if table[j].isProp == "sim" {
			count++
		}
		parts[i] = fmt.Sprintf("(%s) '%s'", string(rune('a'+i)), table[j].statement)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quantas destas são proposições? %s (digite um número)", strings.Join(parts, " ")),
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("%d das %d declarações são declarativas com um valor-verdade definido.", count, k),
	}
}

// ----- 2. connectives -----

type connectivesGen struct{}

func (g *connectivesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type conn struct {
		expr string
		fn   func(p, q bool) bool
	}
	conns := []conn{
		{"p E q", func(p, q bool) bool { return p && q }},
		{"p OU q", func(p, q bool) bool { return p || q }},
		{"p NAND q", func(p, q bool) bool { return !(p && q) }},
		{"p NOR q", func(p, q bool) bool { return !(p || q) }},
		{"p XOR q", func(p, q bool) bool { return p != q }},
		{"NÃO p", func(p, q bool) bool { return !p }},
		{"p -> q", func(p, q bool) bool { return !p || q }},
		{"p <-> q", func(p, q bool) bool { return p == q }},
		{"NÃO q", func(p, q bool) bool { return !q }},
		{"p E NÃO q", func(p, q bool) bool { return p && !q }},
		{"NÃO p E q", func(p, q bool) bool { return !p && q }},
		{"NÃO p OU q", func(p, q bool) bool { return !p || q }},
		{"p OU NÃO q", func(p, q bool) bool { return p || !q }},
		{"p XNOR q", func(p, q bool) bool { return p == q }},
	}
	c := conns[rand.Intn(len(conns))]
	count := 0
	for p := 0; p < 2; p++ {
		for q := 0; q < 2; q++ {
			if c.fn(p == 1, q == 1) {
				count++
			}
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Das quatro atribuições de p e q, para quantas %s é verdadeira? (digite um número)", c.expr),
		Answer:      strconv.Itoa(count),
		Explanation: fmt.Sprintf("Exatamente %d das quatro atribuições tornam %s verdadeira.", count, c.expr),
	}
}

func boolStr(b bool) string {
	if b {
		return "verdadeiro"
	}
	return "falso"
}

// ----- 3. truth_tables -----

type truthTablesGen struct{}

func (g *truthTablesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type expr struct {
		name        string
		description string
	}
	exprs := []expr{
		{"p E q", "\\(p \\land q\\)"},
		{"p OU q", "\\(p \\lor q\\)"},
		{"NÃO p", "\\(\\lnot p\\)"},
		{"p XOR q", "\\(p \\oplus q\\)"},
	}
	e := exprs[rand.Intn(len(exprs))]

	vars := 1
	if e.name != "NOT p" {
		vars = 2
	}

	rows := 1 << vars
	trueRows := 0
	for mask := 0; mask < rows; mask++ {
		p := mask&1 != 0
		q := mask&2 != 0
		var v bool
		switch e.name {
		case "p AND q":
			v = p && q
		case "p OR q":
			v = p || q
		case "NOT p":
			v = !p
		case "p XOR q":
			v = p != q
		}
		if v {
			trueRows++
		}
	}
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas linhas há em uma tabela-verdade para %s?", e.description),
			Answer:      fmt.Sprintf("%d", rows),
			Explanation: fmt.Sprintf("Com %d variável(is), há 2^%d = %d linhas.", vars, vars, rows),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas das %d linhas na tabela-verdade para %s são verdadeiras?", rows, e.description),
			Answer:      fmt.Sprintf("%d", trueRows),
			Explanation: fmt.Sprintf("%s é verdadeira em %d das %d linhas.", e.description, trueRows, rows),
		}
	default:
		falseRows := rows - trueRows
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas das %d linhas na tabela-verdade para %s são falsas?", rows, e.description),
			Answer:      fmt.Sprintf("%d", falseRows),
			Explanation: fmt.Sprintf("%s é falsa em %d das %d linhas.", e.description, falseRows, rows),
		}
	}
}

// ----- 4. quantifiers -----

type quantifiersGen struct{}

func (g *quantifiersGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	sets := [][]int{
		{1, 2, 3},
		{2, 4, 6},
		{1, 3, 5, 7},
		{-2, -1, 0, 1, 2},
		{3, 6, 9, 12},
	}
	s := sets[rand.Intn(len(sets))]
	setStr := formatSet(s)

	type qEntry struct {
		cond func(x int) bool
		desc string
	}
	entries := []qEntry{
		{func(x int) bool { return x > 0 }, "> 0"},
		{func(x int) bool { return x > 5 }, "> 5"},
		{func(x int) bool { return x < 10 }, "< 10"},
		{func(x int) bool { return x == 0 }, "= 0"},
		{func(x int) bool { return x%2 == 0 }, "é par"},
	}
	e := entries[rand.Intn(len(entries))]
	count := 0
	for _, v := range s {
		if e.cond(v) {
			count++
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quantos elementos de %s satisfazem x %s? (digite um número)", setStr, e.desc),
		Answer:      strconv.Itoa(count),
		Explanation: fmt.Sprintf("Contando os elementos de %s com x %s obtém-se %d.", setStr, e.desc, count),
	}
}

// ----- 5. set_operations -----

type setOpsGen struct{}

func (g *setOpsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return setOperationsProblem()
}

func union(a, b []int) []int {
	m := make(map[int]bool)
	for _, v := range a {
		m[v] = true
	}
	for _, v := range b {
		m[v] = true
	}
	r := make([]int, 0, len(m))
	for v := range m {
		r = append(r, v)
	}
	sortInts(r)
	return r
}

func intersection(a, b []int) []int {
	mb := make(map[int]bool)
	for _, v := range b {
		mb[v] = true
	}
	var r []int
	for _, v := range a {
		if mb[v] {
			r = append(r, v)
		}
	}
	sortInts(r)
	return r
}

func complement(a, u []int) []int {
	ma := make(map[int]bool)
	for _, v := range a {
		ma[v] = true
	}
	var r []int
	for _, v := range u {
		if !ma[v] {
			r = append(r, v)
		}
	}
	sortInts(r)
	return r
}

func difference(a, b []int) []int {
	mb := make(map[int]bool)
	for _, v := range b {
		mb[v] = true
	}
	var r []int
	for _, v := range a {
		if !mb[v] {
			r = append(r, v)
		}
	}
	sortInts(r)
	return r
}

func sortInts(s []int) {
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			if s[i] > s[j] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}

func formatSet(s []int) string {
	if len(s) == 0 {
		return "∅"
	}
	parts := make([]string, len(s))
	for i, v := range s {
		parts[i] = strconv.Itoa(v)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// ----- 6. venn -----

type vennGen struct{}

func (g *vennGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type scenario struct {
		a, b, both, universe int
	}
	scenarios := []scenario{
		{10, 15, 5, 30},
		{8, 12, 3, 25},
		{6, 9, 4, 20},
		{15, 10, 6, 30},
		{12, 8, 2, 25},
	}
	s := scenarios[rand.Intn(len(scenarios))]

	unionSize := s.a + s.b - s.both
	compUnion := s.universe - unionSize
	onlyA := s.a - s.both
	onlyB := s.b - s.both

	type qType struct {
		question string
		answer   int
		exp      string
	}
	questions := []qType{
		{
			fmt.Sprintf("Dados \\(|A|=%d\\), \\(|B|=%d\\), \\(|A \\cap B|=%d\\), \\(|U|=%d\\), quantos elementos há em \\(A \\cup B\\)?", s.a, s.b, s.both, s.universe),
			unionSize,
			fmt.Sprintf("|A∪B| = |A| + |B| − |A∩B| = %d + %d − %d = %d", s.a, s.b, s.both, unionSize),
		},
		{
			fmt.Sprintf("Dados \\(|A|=%d\\), \\(|B|=%d\\), \\(|A \\cap B|=%d\\), \\(|U|=%d\\), quantos elementos há no complemento de \\(A \\cup B\\)?", s.a, s.b, s.both, s.universe),
			compUnion,
			fmt.Sprintf("|(A∪B)'| = |U| − |A∪B| = %d − %d = %d", s.universe, unionSize, compUnion),
		},
		{
			fmt.Sprintf("Dados \\(|A|=%d\\), \\(|B|=%d\\), \\(|A \\cap B|=%d\\), quantos elementos há apenas em \\(A\\) (não em \\(B\\))?", s.a, s.b, s.both),
			onlyA,
			fmt.Sprintf("|A apenas| = |A| − |A∩B| = %d − %d = %d", s.a, s.both, onlyA),
		},
		{
			fmt.Sprintf("Dados \\(|A|=%d\\), \\(|B|=%d\\), \\(|A \\cap B|=%d\\), quantos elementos há apenas em \\(B\\) (não em \\(A\\))?", s.a, s.b, s.both),
			onlyB,
			fmt.Sprintf("|B apenas| = |B| − |A∩B| = %d − %d = %d", s.b, s.both, onlyB),
		},
	}

	q := questions[rand.Intn(len(questions))]
	return generator.Problem{
		Question:    q.question,
		Answer:      fmt.Sprintf("%d", q.answer),
		Explanation: q.exp,
	}
}

// ----- 7. permutations -----

type permutationsGen struct{}

func (g *permutationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w2gPermutations(discOrdinal(ctx))
}

// ----- 8. combinations -----

type combinationsGen struct{}

func (g *combinationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type combo struct {
		n, k, result int
	}
	combos := []combo{
		{5, 2, 10},
		{5, 3, 10},
		{6, 2, 15},
		{6, 3, 20},
		{7, 2, 21},
		{4, 2, 6},
		{8, 2, 28},
		{7, 3, 35},
		{10, 2, 45},
		{9, 2, 36},
		{4, 3, 4},
		{5, 4, 5},
	}

	type scenario struct {
		question string
		combo    combo
	}
	scenarios := []scenario{
		{"De quantas maneiras podemos escolher %d coberturas entre %d?", combo{}},
		{"De quantas maneiras podemos selecionar %d alunos de um grupo de %d?", combo{}},
		{"Quantas comissões de %d podem ser formadas a partir de %d pessoas?", combo{}},
	}

	si := scenarios[rand.Intn(len(scenarios))]
	c := combos[rand.Intn(len(combos))]
	si.combo = c

	return generator.Problem{
		Question:    fmt.Sprintf(si.question, c.k, c.n),
		Answer:      fmt.Sprintf("%d", c.result),
		Explanation: fmt.Sprintf("C(%d,%d) = %d! / (%d!(%d−%d)!) = %d", c.n, c.k, c.n, c.k, c.n, c.k, c.result),
	}
}

// ----- 9. pascal -----

type pascalGen struct{}

func (g *pascalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w2gPascal(discOrdinal(ctx))
}

func pascalRow(n int) []int {
	row := []int{1}
	for i := 1; i <= n; i++ {
		next := make([]int, i+1)
		next[0] = 1
		next[i] = 1
		for j := 1; j < i; j++ {
			next[j] = row[j-1] + row[j]
		}
		row = next
	}
	return row
}

// ----- 10. graph_basics -----

type graphBasicsGen struct{}

func (g *graphBasicsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	vertices := []string{"A", "B", "C", "D", "E"}
	n := len(vertices)

	numEdges := rand.Intn(max(1, scale)) + 3

	type edge struct {
		from, to int
	}
	edges := make([]edge, 0, numEdges)
	adj := make([][]int, n)
	for i := range adj {
		adj[i] = make([]int, n)
	}

	for len(edges) < numEdges {
		a := rand.Intn(n)
		b := rand.Intn(n)
		if a == b || adj[a][b] == 1 {
			continue
		}
		adj[a][b] = 1
		adj[b][a] = 1
		edges = append(edges, edge{a, b})
	}

	edgeStrs := make([]string, len(edges))
	for i, e := range edges {
		edgeStrs[i] = fmt.Sprintf("%s-%s", vertices[e.from], vertices[e.to])
	}
	graphDesc := fmt.Sprintf("Vértices: %s. Arestas: %s",
		strings.Join(vertices, ","), strings.Join(edgeStrs, ","))

	type qType struct {
		question string
		answer   string
		exp      string
	}
	questions := []qType{
		{
			fmt.Sprintf("Um grafo tem vértices {%s} e arestas {%s}. Quantos vértices ele tem?", strings.Join(vertices, ","), strings.Join(edgeStrs, ",")),
			fmt.Sprintf("%d", n),
			fmt.Sprintf("O grafo tem %d vértices: %s", n, strings.Join(vertices, ", ")),
		},
		{
			fmt.Sprintf("Um grafo tem vértices {%s} e arestas {%s}. Quantas arestas ele tem?", strings.Join(vertices, ","), strings.Join(edgeStrs, ",")),
			fmt.Sprintf("%d", len(edges)),
			fmt.Sprintf("O grafo tem %d arestas: %s", len(edges), strings.Join(edgeStrs, ", ")),
		},
	}
	vIdx := rand.Intn(n)
	deg := 0
	for j := 0; j < n; j++ {
		deg += adj[vIdx][j]
	}
	questions = append(questions, qType{
		fmt.Sprintf("Em um grafo com %s, qual é o grau do vértice %s?", graphDesc, vertices[vIdx]),
		fmt.Sprintf("%d", deg),
		fmt.Sprintf("O vértice %s está conectado a %d aresta(s).", vertices[vIdx], deg),
	})

	q := questions[rand.Intn(len(questions))]
	return generator.Problem{
		Question:    q.question,
		Answer:      q.answer,
		Explanation: q.exp,
	}
}

// ----- 11. graph_paths -----

type graphPathsGen struct{}

func (g *graphPathsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 4
	if ctx.Difficulty > 0.6 {
		n = 5
	}
	verts := []string{"A", "B", "C", "D", "E"}[:n]
	type edge struct{ u, v int }
	var pairs []edge
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			pairs = append(pairs, edge{i, j})
		}
	}
	rand.Shuffle(len(pairs), func(a, b int) { pairs[a], pairs[b] = pairs[b], pairs[a] })
	adj := make([][]int, n)
	addEdge := func(u, v int) {
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	hasEdge := func(u, v int) bool {
		for _, w := range adj[u] {
			if w == v {
				return true
			}
		}
		return false
	}
	if rand.Intn(2) == 0 {
		// Connected: random spanning tree over all vertices plus extras.
		perm := rand.Perm(n)
		for i := 1; i < n; i++ {
			addEdge(perm[i-1], perm[i])
		}
		for _, e := range pairs {
			if rand.Intn(3) == 0 && !hasEdge(e.u, e.v) {
				addEdge(e.u, e.v)
			}
		}
	} else {
		// Disconnected: split vertices into two nonempty groups,
		// edges only within groups so no path crosses the cut.
		cut := 1 + rand.Intn(n-1)
		var within []edge
		for _, e := range pairs {
			if (e.u < cut) == (e.v < cut) {
				within = append(within, e)
			}
		}
		for _, e := range within[:1+rand.Intn(len(within))] {
			addEdge(e.u, e.v)
		}
	}
	var edgeStrs []string
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if hasEdge(i, j) {
				edgeStrs = append(edgeStrs, verts[i]+"-"+verts[j])
			}
		}
	}
	graphStr := fmt.Sprintf("{%s}", strings.Join(edgeStrs, ", "))
	// BFS distances and parents from verts[0].
	dist := make([]int, n)
	parent := make([]int, n)
	for i := range dist {
		dist[i] = -1
		parent[i] = -1
	}
	dist[0] = 0
	queue := []int{0}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range adj[v] {
			if dist[w] == -1 {
				dist[w] = dist[v] + 1
				parent[w] = v
				queue = append(queue, w)
			}
		}
	}
	// Connected components via BFS.
	comp := make([]int, n)
	ncomp := 0
	for i := 0; i < n; i++ {
		if comp[i] != 0 {
			continue
		}
		ncomp++
		comp[i] = ncomp
		q := []int{i}
		for len(q) > 0 {
			v := q[0]
			q = q[1:]
			for _, w := range adj[v] {
				if comp[w] == 0 {
					comp[w] = ncomp
					q = append(q, w)
				}
			}
		}
	}
	src, dst := verts[0], verts[n-1]
	var pathStr string
	if dist[n-1] != -1 {
		var rev []string
		for v := n - 1; v != -1; v = parent[v] {
			rev = append([]string{verts[v]}, rev...)
		}
		pathStr = strings.Join(rev, "-")
	}
	compSize := 0
	for i := 0; i < n; i++ {
		if comp[i] == comp[0] {
			compSize++
		}
	}
	switch rand.Intn(3) {
	case 0:
		if dist[n-1] == -1 {
			return generator.Problem{
				Question:    fmt.Sprintf("No grafo com arestas %s, qual é o comprimento do caminho mais curto de %s a %s? (digite -1 se não houver caminho)", graphStr, src, dst),
				Answer:      "-1",
				Explanation: fmt.Sprintf("Não há caminho de %s a %s (o grafo é desconexo).", src, dst),
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("No grafo com arestas %s, qual é o comprimento do caminho mais curto de %s a %s?", graphStr, src, dst),
			Answer:      fmt.Sprintf("%d", dist[n-1]),
			Explanation: fmt.Sprintf("O caminho mais curto é %s (%d arestas).", pathStr, dist[n-1]),
		}
	case 1:
		var parts []string
		for c := 1; c <= ncomp; c++ {
			var vs []string
			for i := 0; i < n; i++ {
				if comp[i] == c {
					vs = append(vs, verts[i])
				}
			}
			parts = append(parts, "{"+strings.Join(vs, ", ")+"}")
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas componentes conexas tem o grafo com arestas %s? (digite um número)", graphStr),
			Answer:      fmt.Sprintf("%d", ncomp),
			Explanation: fmt.Sprintf("As componentes são %s, então há %d.", strings.Join(parts, " e "), ncomp),
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("No grafo com arestas %s, quantos vértices há na componente conexa que contém %s?", graphStr, src),
			Answer:      fmt.Sprintf("%d", compSize),
			Explanation: fmt.Sprintf("A componente que contém %s tem %d vértices.", src, compSize),
		}
	}
}

// ----- 12. trees -----

type treesGen struct{}

func (g *treesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 2 + rand.Intn(39)
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Uma árvore tem %d vértices. Quantas arestas ela tem?", n),
			Answer:      strconv.Itoa(n - 1),
			Explanation: fmt.Sprintf("Uma árvore com n vértices sempre tem n-1 arestas: %d - 1 = %d, pois um grafo conexo e acíclico com n vértices tem exatamente n-1 arestas.", n, n-1),
			Facts:       map[string]string{"vertices": strconv.Itoa(n), "edges": strconv.Itoa(n - 1)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Uma árvore tem %d arestas. Quantos vértices ela tem?", n-1),
		Answer:      strconv.Itoa(n),
		Explanation: fmt.Sprintf("Uma árvore com m arestas tem m+1 vértices: %d + 1 = %d.", n-1, n),
		Facts:       map[string]string{"vertices": strconv.Itoa(n), "edges": strconv.Itoa(n - 1)},
	}
}

// ----- 13. recurrence -----

type recurrenceGen struct{}

func (g *recurrenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w2gRecurrence(discOrdinal(ctx))
}

// ----- 14. binomial theorem -----

type binomialTheoremGen struct{}

func (g *binomialTheoremGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		n, k  int
		coeff int
	}
	entries := []entry{
		{4, 2, 6},
		{5, 2, 10},
		{5, 3, 10},
		{6, 2, 15},
		{6, 3, 20},
		{7, 2, 21},
		{7, 3, 35},
		{8, 2, 28},
		{8, 3, 56},
		{4, 1, 4},
		{4, 3, 4},
		{5, 1, 5},
		{5, 4, 5},
	}
	if rand.Intn(2) == 0 {
		e := entries[rand.Intn(len(entries))]
		return generator.Problem{
			Question:    fmt.Sprintf("Usando o teorema binomial, qual é o coeficiente de \\(x^{%d} y^{%d}\\) em \\((x+y)^{%d}\\)?", e.k, e.n-e.k, e.n),
			Answer:      fmt.Sprintf("%d", e.coeff),
			Explanation: fmt.Sprintf("C(%d,%d) = %d!/(%d!(%d-%d)!) = %d", e.n, e.k, e.n, e.k, e.n, e.k, e.coeff),
		}
	}
	e2 := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é \\(C(%d,%d)\\) na expansão de \\((x+y)^{%d}\\)?", e2.n, e2.k, e2.n),
		Answer:      fmt.Sprintf("%d", e2.coeff),
		Explanation: fmt.Sprintf("C(%d,%d) = %d", e2.n, e2.k, e2.coeff),
	}
}

// ----- 15. induction -----

type inductionGen struct{}

func (g *inductionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return inductionProblem()
}

// ----- equivalence -----

type equivalenceGen struct{}

func (g *equivalenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return equivalenceProblem()
}

// ----- relations -----

type relationsGen struct{}

func (g *relationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return relationsProblem()
}

// ----- pigeonhole -----

type pigeonholeGen struct{}

func (g *pigeonholeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q string
		a string
		e string
	}
	easy := []entry{
		{"Entre 13 pessoas, quantas devem compartilhar um mês de nascimento? (digite um número)", "2", "13 pombos, 12 casas: ceil(13/12) = 2 compartilham um mês."},
		{"Entre 25 pessoas, quantas devem compartilhar um mês de nascimento? (digite um número)", "3", "ceil(25/12) = 3: 2 por mês comporta apenas 24 < 25."},
		{"Se 30 alunos recebem 4 notas possíveis, quantos devem compartilhar uma nota? (digite um número)", "8", "ceil(30/4) = 8: 7 por nota comporta apenas 28 < 30."},
		{"Se 10 meias são pretas ou brancas, qual é o maior k tal que k meias devem compartilhar uma cor? (digite um número)", "5", "O pior caso divide 5-5, então 5 de uma cor é garantido, mas 6 não é."},
		{"Entre 5 pontos em um quadrado unitário, dois devem estar a uma distância de √2/2? (sim/não)", "sim", "Divida o quadrado em 4 quadrantes (lado 0,5); 5 pombos → um quadrante tem 2 pontos, diagonal √2/2."},
		{"Se 10 meias são pretas ou brancas, 6 devem ser da mesma cor? (sim/não)", "não", "Pior caso divide 5-5, então 10 não garante 6 de uma cor (precisa de 11)."},
	}
	hard := []entry{
		{"Quanto é ⌈100/12⌉? (digite um número)", "9", "Teto de 100/12 ≈8,33 →9 pombos em um buraco."},
		{"Entre n+1 inteiros, dois devem ter o mesmo resto mod n? (sim/não)", "sim", "n restos possíveis, n+1 números → princípio da casa dos pombos."},
		{"Se 30 alunos têm 4 notas possíveis, ≥8 devem compartilhar uma nota? (sim/não)", "sim", "⌈30/4⌉=8."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

// ----- eulerian -----

type eulerianGen struct{}

func (g *eulerianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return eulerianProblem()
}

// ----- strong induction -----

type strongInductionGen struct{}

func (g *strongInductionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return strongInductionProblem()
}

type starsBarsGen struct{}

func (g *starsBarsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q string
		a string
		e string
	}
	easy := []entry{
		{"Quantas soluções não negativas tem x1+x2=3? (digite um número)", "4", "C(3+2-1,2-1)=C(4,1)=4: (3,0),(2,1),(1,2),(0,3)."},
		{"Quantas soluções não negativas tem x1+x2=4? (digite um número)", "5", "C(4+2-1,2-1)=C(5,1)=5: x1 = 0..4 com x2 forçado."},
		{"Quantas soluções tem x1+x2+x3=2 com xi≥0? (digite um número)", "6", "C(2+3-1,3-1)=C(4,2)=6."},
		{"De quantas maneiras podemos colocar 2 bolas idênticas em 2 caixas? (digite um número)", "3", "C(2+2-1,2-1)=C(3,1)=3: (2,0),(1,1),(0,2)."},
		{"Estrelas e barras conta distribuições de n objetos idênticos em k caixas? (sim/não)", "sim", "C(n+k-1,k-1)."},
	}
	hard := []entry{
		{"Quantas soluções tem x1+x2+x3=5 com xi≥1? (digite um número)", "6", "Faça yi=xi-1: y1+y2+y3=2 → C(4,2)=6."},
		{"De quantas maneiras podemos colocar 4 bolas idênticas em 3 caixas? (digite um número)", "15", "C(4+3-1,3-1)=C(6,2)=15."},
		{"Estrelas e barras usa C(n+k-1,k-1)? (sim/não)", "sim", "Fórmula."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type coloringGen struct{}

func (g *coloringGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return coloringProblem()
}

type contradictionGen struct{}

func (g *contradictionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return contradictionProblem()
}

type inclusionExclusionGen struct{}

func (g *inclusionExclusionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q string
		a string
		e string
	}
	easy := []entry{
		{"Para |A|=3,|B|=4,|A∩B|=1, quanto é |A∪B|? (digite um número)", "6", "|A∪B|=|A|+|B|-|A∩B|=3+4-1=6."},
		{"Para |A|=5,|B|=4,|A∩B|=2, quanto é |A∪B|? (digite um número)", "7", "|A∪B|=5+4-2=7."},
		{"Para |A|=8,|B|=12,|A∩B|=3, quanto é |A∪B|? (digite um número)", "17", "|A∪B|=8+12-3=17."},
		{"Quantos inteiros ≤6 não são divisíveis nem por 2 nem por 3? (digite um número)", "2", "6-floor(6/2)-floor(6/3)+floor(6/6)=6-3-2+1=2 (1 e 5)."},
		{"|A∪B|=|A|+|B|-|A∩B|? (sim/não)", "sim", "Dois conjuntos: some ambos, subtraia a interseção contada duas vezes."},
		{"|A∪B| = |A|+|B| para conjuntos com interseção? (sim/não)", "não", "Conjuntos com interseção contam a interseção duas vezes; subtraia-a uma vez."},
	}
	hard := []entry{
		{"Quantos inteiros ≤10 não são divisíveis por 2 nem por 3? (digite um número)", "3", "10 - floor(10/2)-floor(10/3)+floor(10/6)=3 (1,5,7)."},
		{"A contagem de desarranjos usa o princípio da inclusão-exclusão? (sim/não)", "sim", "Conte permutações sem ponto fixo."},
		{"O princípio é: |∪ Ai| = Σ|Ai| - Σ|Ai∩Aj| + ...? (sim/não)", "sim", "Fórmula geral."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type generatingFunctionsGen struct{}

func (g *generatingFunctionsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return generatingFunctionsProblem()
}
