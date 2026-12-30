package graphtheory

// Wave 10 graph theory, part two. Every branch publishes a, b, c and answer.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave10Rest(reg *generator.Registry) {
	reg.Register("graph.feedback_arc_set", &w10gFeedbackArcGen{})
	reg.Register("graph.arboricity", &w10gArboricityGen{})
	reg.Register("graph.thickness", &w10gThicknessGen{})
	reg.Register("graph.crossing_number", &w10gCrossingGen{})
	reg.Register("graph.clique_cover", &w10gCliqueCoverGen{})
}

func w10gP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10gI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w10gArcDisplay(edges [][2]int) string {
	if len(edges) == 0 {
		return "empty"
	}
	return w10gArcString(edges)
}

func w10gArcString(edges [][2]int) string {
	parts := make([]string, len(edges))
	for i, e := range edges {
		parts[i] = fmt.Sprintf("%d>%d", e[0], e[1])
	}
	return strings.Join(parts, ", ")
}

type w10gFeedbackArcGen struct{}

func (g *w10gFeedbackArcGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	k := 1 + rand.Intn(3)
	var edges [][2]int
	var cycles [][]int
	next := 0
	totalEdges := 0
	for c := 0; c < k; c++ {
		length := 3 + rand.Intn(3)
		vs := make([]int, length)
		for i := 0; i < length; i++ {
			vs[i] = next
			next++
		}
		cycles = append(cycles, vs)
		for i := 0; i < length; i++ {
			edges = append(edges, [2]int{vs[i], vs[(i+1)%length]})
			totalEdges++
		}
	}
	proposed := make([][2]int, 0, k)
	remainingCycles := 0
	for _, vs := range cycles {
		if o != 2 || rand.Intn(2) == 0 {
			i := rand.Intn(len(vs))
			proposed = append(proposed, [2]int{vs[i], vs[(i+1)%len(vs)]})
		} else {
			remainingCycles++
		}
	}
	facts := map[string]string{}
	w10gI(facts, "a", k)
	w10gI(facts, "b", remainingCycles)
	w10gI(facts, "c", totalEdges-k)
	facts["edges"] = w10gArcString(edges)
	facts["proposed"] = w10gArcString(proposed)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um grafo direcionado é uma união disjunta de %d ciclos direcionados com arcos %s. Qual é o número mínimo de arcos a remover para torná-lo acíclico?", k, w10gArcString(edges)), strconv.Itoa(k), fmt.Sprintf("Cada ciclo direcionado precisa de pelo menos um arco removido, e um por ciclo é suficiente. O mínimo é %d.", k), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um grafo direcionado é uma união disjunta de %d ciclos direcionados com arcos %s. Um conjunto de retroalimentação de arcos proposto é %s. Quantos ciclos direcionados permanecem?", k, w10gArcString(edges), w10gArcDisplay(proposed)), strconv.Itoa(remainingCycles), fmt.Sprintf("Verifique cada ciclo direcionado em busca de um arco removido. O número que permanece intacto é %d.", remainingCycles), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um grafo direcionado é uma união disjunta de %d ciclos direcionados com %d arcos. Após remover um arco de cada ciclo, quantos arcos permanecem?", k, totalEdges), strconv.Itoa(totalEdges-k), fmt.Sprintf("Remova um arco por ciclo: %d - %d = %d.", totalEdges, k, totalEdges-k), facts)
	}
}

type w10gArboricityGen struct{}

func (g *w10gArboricityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	n := 2 + rand.Intn(14)
	m := n - 1 + rand.Intn(3*n)
	bound := (m + n - 2) / (n - 1)
	complete := (n + 1) / 2
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", m)
	w10gI(facts, "c", bound)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um grafo tem %d vértices e %d arestas. Qual é o limite inferior de arboricidade ceil(m/(n-1))?", n, m), strconv.Itoa(bound), fmt.Sprintf("Divida as arestas pelos vértices menos um e arredonde para cima: %d/%d arredonda para %d.", m, n-1, bound), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Qual é a arboricidade do grafo completo K_%d?", n), strconv.Itoa(complete), fmt.Sprintf("A arboricidade de K_n é ceil(n/2): ceil(%d/2) = %d.", n, complete), facts)
	default:
		return w10gP(o, fmt.Sprintf("Uma floresta com %d vértices tem quantas arestas no máximo?", n), strconv.Itoa(n-1), fmt.Sprintf("Uma floresta com n vértices tem no máximo n-1 arestas: %d - 1 = %d.", n, n-1), facts)
	}
}

type w10gThicknessGen struct{}

func (g *w10gThicknessGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	n := 4 + rand.Intn(17)
	if o == 2 {
		n = 5 + rand.Intn(6)
	}
	m := 3*n + rand.Intn(5*n)
	bound := (m + 3*n - 7) / (3*n - 6)
	complete := 2
	if n >= 9 {
		complete = 3
	}
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", m)
	w10gI(facts, "c", bound)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um grafo tem %d vértices e %d arestas. Qual é o limite inferior de espessura planar ceil(m/(3n-6))?", n, m), strconv.Itoa(bound), fmt.Sprintf("Use 3n-6 = %d e arredonde o quociente para cima: %d.", 3*n-6, bound), facts)
	case 2:
		claimed := complete + rand.Intn(4)
		facts["claimed"] = strconv.Itoa(claimed)
		return w10gP(o, fmt.Sprintf("Uma decomposição alegada de K_%d usa %d camadas planares. Qual é sua espessura?", n, claimed), strconv.Itoa(complete), fmt.Sprintf("Para este grafo completo a espessura é %d, então a decomposição alegada não é mínima.", complete), facts)
	default:
		return w10gP(o, fmt.Sprintf("Qual é o número máximo de arestas em um grafo planar com %d vértices?", n), strconv.Itoa(3*n-6), fmt.Sprintf("Use 3n-6 = 3(%d) - 6 = %d.", n, 3*n-6), facts)
	}
}

type w10gCrossingGen struct{}

func (g *w10gCrossingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	n := 4 + rand.Intn(5)
	cr := map[int]int{5: 1, 6: 3, 7: 9, 8: 18}[n]
	claimed := cr + 1 + rand.Intn(8)
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", cr)
	w10gI(facts, "c", claimed)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um desenho de K_%d é alegado ter %d cruzamentos. Qual é seu número de cruzamentos?", n, claimed), strconv.Itoa(cr), fmt.Sprintf("O número de cruzamentos de K_%d é %d.", n, cr), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um desenho de K_{3,3} é alegado ter %d cruzamentos. Qual é seu número de cruzamentos?", claimed), "1", "K_{3,3} tem número de cruzamentos 1, então o desenho alegado não é mínimo.", facts)
	default:
		return w10gP(o, fmt.Sprintf("Um desenho alegado de K_%d tem %d cruzamentos. Quantos cruzamentos acima do mínimo isso representa?", n, claimed), strconv.Itoa(claimed-cr), fmt.Sprintf("Subtraia o número de cruzamentos %d: %d - %d = %d.", cr, claimed, cr, claimed-cr), facts)
	}
}

type w10gCliqueCoverGen struct{}

func (g *w10gCliqueCoverGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	n := 3 + rand.Intn(18)
	m := 2 + rand.Intn(5)
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", m)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Qual é a cobertura mínima por cliques de K_%d?", n), "1", "O grafo completo inteiro é uma clique, então o número de cobertura é 1.", facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Qual é a cobertura mínima por cliques do grafo vazio com %d vértices?", n), strconv.Itoa(n), "Nenhum par de vértices é adjacente, então cada vértice precisa de sua própria clique.", facts)
	default:
		return w10gP(o, fmt.Sprintf("Qual é a cobertura mínima por cliques do grafo bipartido completo K_{%d,%d}?", m, n), "2", "Cada lado é um conjunto independente, e o complemento são duas cliques, então o número de cobertura é 2.", facts)
	}
}
