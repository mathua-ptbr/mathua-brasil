package graphtheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// graphOrdinal returns the knowledge-point ordinal this draw serves: the one the
// engine asked for, or a uniform draw when the caller named none. The registry
// passes 0 outside a lesson, and every concept here still owes that caller a
// question from one of its three branches.
func graphOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

// graphRange draws an integer from lo to hi inclusive.
func graphRange(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

// graphNumeric builds a numeric-answer problem from drawn parameters. It records
// the ordinal and the answer, so every number in the answer can be recomputed
// from Facts.
func graphNumeric(o int, question string, answer int, explanation string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	s := strconv.Itoa(answer)
	facts["answer"] = s
	return generator.Problem{Question: question, Answer: s, Explanation: explanation, Facts: facts, KPOrdinal: o}
}

// graphIntPow raises base to exp for the small non-negative exponents the
// counting formulas use.
func graphIntPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

// graphWalks counts the walks of the given length from one vertex to another in
// a path, cycle or complete graph, 0-based. The adjacency entry (A^length)_{ij}
// is the number asked for, so the count is computed rather than asserted.
func graphWalks(kind string, n, from, to, length int) int {
	adjacent := func(i, j int) bool {
		if i == j {
			return false
		}
		switch kind {
		case "complete":
			return true
		case "path":
			return j == i+1 || j == i-1
		case "cycle":
			return j == (i+1)%n || j == (i+n-1)%n
		}
		return false
	}
	counts := make([]int, n)
	counts[from] = 1
	for step := 0; step < length; step++ {
		next := make([]int, n)
		for i := 0; i < n; i++ {
			if counts[i] == 0 {
				continue
			}
			for j := 0; j < n; j++ {
				if adjacent(i, j) {
					next[j] += counts[i]
				}
			}
		}
		counts = next
	}
	return counts[to]
}

// graphMaxFlowValue runs Edmonds-Karp on an integer capacity list, so a drawn
// network's answer is computed rather than tabulated. Parallel edges are summed,
// matching the way the capacity list is read back.
func graphMaxFlowValue(nodes int, edges [][3]int) int {
	capacity := make([][]int, nodes)
	for i := range capacity {
		capacity[i] = make([]int, nodes)
	}
	for _, e := range edges {
		capacity[e[0]][e[1]] += e[2]
	}
	flow := 0
	for {
		parent := make([]int, nodes)
		for i := range parent {
			parent[i] = -1
		}
		parent[0] = 0
		queue := []int{0}
		for len(queue) > 0 && parent[nodes-1] == -1 {
			u := queue[0]
			queue = queue[1:]
			for v := 0; v < nodes; v++ {
				if parent[v] == -1 && capacity[u][v] > 0 {
					parent[v] = u
					queue = append(queue, v)
				}
			}
		}
		if parent[nodes-1] == -1 {
			return flow
		}
		bottleneck := 1 << 30
		for v := nodes - 1; v != 0; v = parent[v] {
			if capacity[parent[v]][v] < bottleneck {
				bottleneck = capacity[parent[v]][v]
			}
		}
		for v := nodes - 1; v != 0; v = parent[v] {
			capacity[parent[v]][v] -= bottleneck
			capacity[v][parent[v]] += bottleneck
		}
		flow += bottleneck
	}
}

// graphClaim is the shape the graph-theory generators use for a recognition
// question. It is declared once at package level so a computed claim can be
// appended from another file; the generators previously declared their own
// local copy, which made the pools unreachable from anywhere else.
type graphClaim struct {
	question    string
	correct     string
	distractors []string
	reason      string
}

// graphDistinct drops candidates that repeat the answer or each other and tops
// the list up to three, because generator.MultipleChoice deduplicates its
// options and a collision silently costs the question one choice.
func graphDistinct(correct string, candidates ...string) []string {
	seen := map[string]bool{correct: true}
	out := make([]string, 0, 3)
	for _, c := range candidates {
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	pool := []string{"0", "1", "2", "nenhuma destas"}
	for _, c := range pool {
		if len(out) == 3 {
			break
		}
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// computedGraphClaims returns parameterised claims for the concept id, so the
// learner meets a drawn graph rather than one of the four sentences every
// textbook prints. Concepts without computed claims return nil and keep their
// written pool unchanged.
func computedGraphClaims(id string) []graphClaim {
	switch id {
	case "graph.brooks":
		n := 3 + rand.Intn(8)
		even := n%2 == 0
		chi := "3"
		why := fmt.Sprintf("C_%d é um ciclo ímpar, que é uma das duas exceções, então precisa de 3 cores.", n)
		if even {
			chi = "2"
			why = fmt.Sprintf("C_%d é um ciclo par, então duas cores se alternam ao longo dele.", n)
		}
		k := 3 + rand.Intn(6)
		return []graphClaim{
			{
				question:    fmt.Sprintf("Qual é o número cromático do ciclo C_%d?", n),
				correct:     chi,
				distractors: graphDistinct(chi, "1", "4", fmt.Sprintf("%d", n)),
				reason:      why,
			},
			{
				question:    fmt.Sprintf("Quantas cores o grafo completo K_%d precisa?", k),
				correct:     fmt.Sprintf("%d", k),
				distractors: graphDistinct(fmt.Sprintf("%d", k), fmt.Sprintf("%d", k-1), "2", "3"),
				reason:      fmt.Sprintf("Cada par dos %d vértices é adjacente, então todos os %d precisam de cores diferentes.", k, k),
			},
		}
	case "graph.subgraph":
		n := 4 + rand.Intn(7)
		edges := n * (n - 1) / 2
		v := 5 + rand.Intn(9)
		return []graphClaim{
			{
				question:    fmt.Sprintf("Quantas arestas tem o grafo completo K_%d?", n),
				correct:     fmt.Sprintf("%d", edges),
				distractors: graphDistinct(fmt.Sprintf("%d", edges), fmt.Sprintf("%d", n*(n-1)), fmt.Sprintf("%d", edges-n), fmt.Sprintf("%d", n*n)),
				reason:      fmt.Sprintf("Cada um dos %d vértices se liga aos outros %d, e cada aresta é contada duas vezes, então %d * %d / 2 = %d.", n, n-1, n, n-1, edges),
			},
			{
				question:    fmt.Sprintf("Uma árvore com %d vértices tem quantas arestas?", v),
				correct:     fmt.Sprintf("%d", v-1),
				distractors: graphDistinct(fmt.Sprintf("%d", v-1), fmt.Sprintf("%d", v), fmt.Sprintf("%d", v*(v-1)/2), fmt.Sprintf("%d", v+1)),
				reason:      fmt.Sprintf("Uma árvore é conexa e sem ciclo, então ela mantém uma aresta a menos que o número de vértices: %d - 1 = %d.", v, v-1),
			},
		}
	case "graph.random_threshold":
		n := 20 + rand.Intn(30)
		// The threshold for a giant component is 1/n; for connectivity it is
		// log(n)/n. Both are reported as a count of expected edges per vertex.
		pGiant := fmt.Sprintf("1/%d", n)
		pConn := fmt.Sprintf("ln(%d)/%d", n, n)
		return []graphClaim{
			{
				question:    fmt.Sprintf("Em G(%d, p), qual valor de p é o limiar para o surgimento de uma componente gigante?", n),
				correct:     pGiant,
				distractors: graphDistinct(pGiant, pConn, "1/2", fmt.Sprintf("%d/%d", n, n)),
				reason:      fmt.Sprintf("A componente gigante aparece em torno de p = 1/n, aqui 1/%d; a conectividade precisa do valor maior ln(n)/n.", n),
			},
			{
				question:    fmt.Sprintf("Em G(%d, p), qual valor de p é o limiar para o grafo se tornar conexo?", n),
				correct:     pConn,
				distractors: graphDistinct(pConn, pGiant, "1/2", fmt.Sprintf("%d/ln(%d)", n, n)),
				reason:      fmt.Sprintf("Vértices isolados desaparecem apenas acima de p = ln(n)/n, que aqui é ln(%d)/%d.", n, n),
			},
		}
	case "graph.kuratowski":
		n := 4 + rand.Intn(6)
		m := 3 + rand.Intn(4)
		return []graphClaim{
			{question: fmt.Sprintf("K_%d contém uma subdivisão de K_5?", n), correct: yn(n >= 5), distractors: graphDistinct(yn(n >= 5), yn(n < 5), "apenas quando n é par"), reason: fmt.Sprintf("K_%d contém K_5 como subgrafo exatamente quando n é pelo menos 5, e um subgrafo é uma subdivisão de comprimento zero.", n)},
			{question: fmt.Sprintf("K_3,3 aparece como subgrafo de K_%d,%d?", n, m), correct: yn(n >= 3 && m >= 3), distractors: graphDistinct(yn(n >= 3 && m >= 3), yn(n < 3 || m < 3), "apenas quando n é igual a m"), reason: "K_3,3 precisa de pelo menos três vértices de cada lado."},
			{question: "Qual par de grafos o teorema de Kuratowski nomeia como as obstruções à planaridade?", correct: "K_5 e K_3,3", distractors: graphDistinct("K_5 e K_3,3", "K_4 e K_3,3", "K_5 e K_4"), reason: "Um grafo é planar exatamente quando não tem subdivisão de K_5 nem de K_3,3."},
		}
	case "graph.menger":
		k := 2 + rand.Intn(5)
		return []graphClaim{
			{question: fmt.Sprintf("Se cada par de vértices não adjacentes de um grafo é ligado por %d caminhos internamente disjuntos, qual é a conectividade de vértices no mínimo?", k), correct: fmt.Sprintf("%d", k), distractors: graphDistinct(fmt.Sprintf("%d", k), fmt.Sprintf("%d", k-1), fmt.Sprintf("%d", k+1)), reason: "O teorema de Menger iguala o número máximo de caminhos internamente disjuntos ao tamanho de um menor conjunto separador."},
			{question: "O teorema de Menger relaciona a conectividade a qual quantidade?", correct: "o número máximo de caminhos internamente disjuntos", distractors: graphDistinct("o número máximo de caminhos internamente disjuntos", "o número de arestas", "o número cromático"), reason: "O corte mínimo é igual ao número máximo de caminhos disjuntos."},
			{question: "Para um grafo com grau mínimo d, qual é a conectividade de arestas no máximo?", correct: "d", distractors: graphDistinct("d", "d+1", "2d"), reason: "Isolar um vértice corta exatamente suas d arestas incidentes, então a conectividade de arestas não pode exceder o grau mínimo."},
		}
	case "graph.minor":
		n := 4 + rand.Intn(6)
		return []graphClaim{
			{question: fmt.Sprintf("Quantas arestas tem K_%d?", n), correct: fmt.Sprintf("%d", n*(n-1)/2), distractors: graphDistinct(fmt.Sprintf("%d", n*(n-1)/2), fmt.Sprintf("%d", n*(n-1)), fmt.Sprintf("%d", n*n)), reason: fmt.Sprintf("Cada um dos %d vértices se liga aos outros %d, e cada aresta é contada duas vezes.", n, n-1)},
			{question: "Um grafo tem um menor K_5 exatamente quando pode ser reduzido a K_5 por quais operações?", correct: "deletar arestas, deletar vértices e contrair arestas", distractors: graphDistinct("deletar arestas, deletar vértices e contrair arestas", "subdividir arestas", "adicionar apenas vértices"), reason: "Menores permitem deleção e contração, não subdivisão."},
			{question: "Todo grafo planar exclui quais dois menores?", correct: "K_5 e K_3,3", distractors: graphDistinct("K_5 e K_3,3", "K_4 e C_5", "K_6 e K_3,3"), reason: "A forma de Wagner do teorema de Kuratowski enuncia a planaridade como a exclusão desses dois menores."},
		}
	case "graph.perfect_graph":
		n := 3 + rand.Intn(5)
		return []graphClaim{
			{question: fmt.Sprintf("O grafo bipartido completo K_%d,%d é perfeito?", n, n+1), correct: "sim", distractors: graphDistinct("sim", "não", "somente quando as duas partes são iguais"), reason: "Grafos bipartidos são perfeitos: seu número cromático é igual ao seu número de clique, que é 2."},
			{question: "Qual subgrafo induzido faz um ciclo ímpar de comprimento cinco não ser perfeito?", correct: "o próprio ciclo, cujo número cromático 3 excede seu número de clique 2", distractors: graphDistinct("o próprio ciclo, cujo número cromático 3 excede seu número de clique 2", "seu complemento", "sua árvore geradora"), reason: "Um buraco ímpar é a obstrução padrão à perfeição."},
			{question: "O complemento de um grafo perfeito é perfeito?", correct: "sim", distractors: graphDistinct("sim", "não", "somente para grafos bipartidos"), reason: "O teorema forte dos grafos perfeitos garante a perfeição também para o complemento."},
		}
	case "graph.perfect_matching":
		k := 2 + rand.Intn(5)
		return []graphClaim{
			{question: fmt.Sprintf("Quantas arestas tem um emparelhamento perfeito de K_%d?", 2*k), correct: fmt.Sprintf("%d", k), distractors: graphDistinct(fmt.Sprintf("%d", k), fmt.Sprintf("%d", 2*k), fmt.Sprintf("%d", k+1)), reason: fmt.Sprintf("Os %d vértices se emparelham, então há %d arestas.", 2*k, k)},
			{question: "Qual grafo não tem emparelhamento perfeito?", correct: "um caminho com um número ímpar de vértices", distractors: graphDistinct("um caminho com um número ímpar de vértices", "um ciclo de comprimento par", "K_4"), reason: "Um emparelhamento perfeito cobre todos os vértices, o que um número ímpar de vértices impede."},
			{question: "Pelo teorema de Tutte, um emparelhamento perfeito existe exatamente quando qual condição vale?", correct: "todo conjunto de vértices S deixa no máximo |S| componentes ímpares", distractors: graphDistinct("todo conjunto de vértices S deixa no máximo |S| componentes ímpares", "o grafo é bipartido", "todo vértice tem grau par"), reason: "A condição de Tutte conta as componentes ímpares restantes após remover S."},
		}
	case "graph.strong_connectivity":
		n := 3 + rand.Intn(6)
		return []graphClaim{
			{question: fmt.Sprintf("O ciclo C_%d é fortemente conexo?", n), correct: "sim", distractors: graphDistinct("sim", "não", "apenas quando n é par"), reason: "Percorrer o ciclo em uma direção alcança todo vértice a partir de qualquer outro."},
			{question: "Um caminho com três ou mais vértices é fortemente conexo?", correct: "não", distractors: graphDistinct("não", "sim", "somente quando tem um número par de arestas"), reason: "Os vértices finais não podem ser alcançados a partir da outra extremidade, pois as arestas apontam em uma única direção."},
			{question: fmt.Sprintf("Quantas arestas tem o menor dígrafo fortemente conexo com %d vértices?", n), correct: fmt.Sprintf("%d", n), distractors: graphDistinct(fmt.Sprintf("%d", n), fmt.Sprintf("%d", n-1), fmt.Sprintf("%d", 2*n)), reason: "Um ciclo direcionado sobre todos os vértices é mínimo, e tem uma aresta por vértice."},
		}
	case "graph.topological_sort":
		n := 3 + rand.Intn(7)
		return []graphClaim{
			{question: "Qual grafo sempre admite uma ordenação topológica?", correct: "um grafo direcionado acíclico", distractors: graphDistinct("um grafo direcionado acíclico", "qualquer grafo direcionado", "qualquer grafo conexo"), reason: "Um ciclo não tem ordem linear consistente com todas as suas arestas."},
			{question: fmt.Sprintf("Quantas ordenações topológicas tem um caminho direcionado com %d vértices?", n), correct: "1", distractors: graphDistinct("1", fmt.Sprintf("%d", n), fmt.Sprintf("%d", n*(n-1)/2)), reason: "Todo vértice exceto o primeiro tem um predecessor, então a ordem é forçada."},
			{question: "Todo DAG finito tem pelo menos um vértice de qual tipo?", correct: "uma fonte sem arestas de entrada", distractors: graphDistinct("uma fonte sem arestas de entrada", "um vértice de grau zero", "um vértice com grau de saída um"), reason: "Seguir as arestas de entrada para trás deve parar, e para em uma fonte."},
		}
	case "graph.homomorphism":
		n := 3 + rand.Intn(5)
		return []graphClaim{
			{question: fmt.Sprintf("K_%d admite um homomorfismo para K_%d?", n+1, n), correct: "sim", distractors: graphDistinct("sim", "não", "somente quando os grafos são isomorfos"), reason: "Um homomorfismo pode identificar vértices adjacentes, então um grafo completo maior mapeia sobre um menor."},
			{question: "Um grafo admite um homomorfismo para K_2 exatamente quando ele é...", correct: "bipartite", distractors: graphDistinct("bipartite", "planar", "regular"), reason: "Uma duas-coloração é precisamente um homomorfismo para K_2."},
			{question: "Todo homomorfismo de grafos é injetivo nos vértices?", correct: "não", distractors: graphDistinct("não", "sim", "somente entre grafos completos"), reason: "Homomorfismos preservam arestas, e podem colapsar vértices distintos."},
		}
	case "graph.isomorphism":
		n := 3 + rand.Intn(6)
		return []graphClaim{
			{question: fmt.Sprintf("K_%d e K_%d são isomorfos quando os números diferem?", n, n), correct: "sim", distractors: graphDistinct("sim", "não", "apenas quando n é par"), reason: "Grafos completos da mesma ordem são determinados por sua ordem."},
			{question: fmt.Sprintf("Para qual m, C_%d é isomorfo a C_m?", n), correct: fmt.Sprintf("somente m = %d", n), distractors: graphDistinct(fmt.Sprintf("somente m = %d", n), "todo m da mesma paridade", "nenhum m"), reason: "Ciclos são determinados por seu comprimento a menos de rotação e reflexão."},
			{question: "Duas árvores com a mesma sequência de graus são...", correct: "não necessariamente isomorfas", distractors: graphDistinct("não necessariamente isomorfas", "sempre isomorfas", "isomorfas somente quando ambas são caminhos"), reason: "A sequência de graus não registra como os ramos estão arranjados."},
		}
	}
	return nil
}

// yn renders a verdict as the answer string the pools use.
func yn(ok bool) string {
	if ok {
		return "sim"
	}
	return "não"
}
