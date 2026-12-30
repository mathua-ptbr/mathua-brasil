package graphtheory

// Wave 17 graph theory: extremal bounds, flow duality and the classical
// threshold theorems. Every generator publishes the parameters it drew, so
// wave17_test.go can recompute each answer instead of trusting the arithmetic.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave17(reg *generator.Registry) {
	reg.Register("graph.handshake", &w17Gen{kind: "handshake"})
	reg.Register("graph.dirac", &w17Gen{kind: "dirac"})
	reg.Register("graph.ore", &w17Gen{kind: "ore"})
	reg.Register("graph.erdos_stone", &w17Gen{kind: "erdos_stone"})
	reg.Register("graph.cage", &w17Gen{kind: "cage"})
	reg.Register("graph.zarankiewicz", &w17Gen{kind: "zarankiewicz"})
	reg.Register("graph.critical", &w17Gen{kind: "critical"})
	reg.Register("graph.goodman", &w17Gen{kind: "goodman"})
	reg.Register("graph.friendship", &w17Gen{kind: "friendship"})
	reg.Register("graph.hajnal_szemeredi", &w17Gen{kind: "hajnal"})
	reg.Register("graph.hall", &w17Gen{kind: "hall"})
	reg.Register("graph.konig", &w17Gen{kind: "konig"})
	reg.Register("graph.min_cost_flow", &w17Gen{kind: "min_cost"})
	reg.Register("graph.circulation", &w17Gen{kind: "circulation"})
	reg.Register("graph.gomory_hu", &w17Gen{kind: "gomory_hu"})
	reg.Register("graph.multiway_cut", &w17Gen{kind: "multiway_cut"})
	reg.Register("graph.flow_integrality", &w17Gen{kind: "flow_integrality"})
	reg.Register("graph.edge_disjoint", &w17Gen{kind: "edge_disjoint"})
	reg.Register("graph.dinic", &w17Gen{kind: "dinic"})
	reg.Register("graph.push_relabel", &w17Gen{kind: "push_relabel"})
	registerWave17Rest(reg)
}

type w17Gen struct{ kind string }

func (g *w17Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := w17Ord(ctx)
	switch g.kind {
	case "handshake":
		return w17Handshake(kp)
	case "dirac":
		return w17Dirac(kp)
	case "ore":
		return w17Ore(kp)
	case "erdos_stone":
		return w17ErdosStone(kp)
	case "cage":
		return w17Cage(kp)
	case "zarankiewicz":
		return w17Zarankiewicz(kp)
	case "critical":
		return w17Critical(kp)
	case "goodman":
		return w17Goodman(kp)
	case "friendship":
		return w17Friendship(kp)
	case "hajnal":
		return w17Hajnal(kp)
	case "hall":
		return w17Hall(kp)
	case "konig":
		return w17Konig(kp)
	case "min_cost":
		return w17MinCost(kp)
	case "circulation":
		return w17Circulation(kp)
	case "gomory_hu":
		return w17GomoryHu(kp)
	case "multiway_cut":
		return w17MultiwayCut(kp)
	case "flow_integrality":
		return w17FlowIntegrality(kp)
	case "edge_disjoint":
		return w17EdgeDisjoint(kp)
	case "dinic":
		return w17Dinic(kp)
	case "push_relabel":
		return w17PushRelabel(kp)
	}
	return w17RestGenerate(g.kind, kp)
}

func w17Ord(ctx generator.GeneratorContext) int {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	return o
}

func w17N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w17P(o int, q string, a int, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	s := strconv.Itoa(a)
	facts["answer"] = s
	return generator.Problem{Question: q, Answer: s, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w17I(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w17C2(n int) int { return n * (n - 1) / 2 }

func w17CeilDiv(a, b int) int { return (a + b - 1) / b }

func w17Height(n int) int {
	if n%2 == 0 {
		return n / 2
	}
	return n/2 + 1
}

// ---------------------------------------------------------------------------
// Extremal graph theory
// ---------------------------------------------------------------------------

func w17Handshake(kp int) generator.Problem {
	switch kp {
	case 1:
		m := w17N(6, 30)
		return w17P(kp,
			fmt.Sprintf("Um grafo tem %d arestas. Qual é a soma dos graus de seus vértices?", m),
			2*m,
			fmt.Sprintf("Cada aresta contribui com dois para a soma dos graus, então o total é 2 vezes %d.", m),
			map[string]string{"m": strconv.Itoa(m)})
	case 2:
		sum := 2 * w17N(8, 30)
		return w17P(kp,
			fmt.Sprintf("Uma lista de graus soma %d. Quantas arestas o grafo tem?", sum),
			sum/2,
			fmt.Sprintf("O lema do aperto de mãos dá arestas iguais à metade da soma dos graus, então %d/2.", sum),
			map[string]string{"sum": strconv.Itoa(sum)})
	default:
		n := 2 * w17N(3, 9)
		avg := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Um grafo com %d vértices tem grau médio %d. Quantas arestas ele tem?", n, avg),
			n*avg/2,
			fmt.Sprintf("O número de arestas é metade do produto da ordem pelo grau médio, então %d vezes %d dividido por dois.", n, avg),
			map[string]string{"n": strconv.Itoa(n), "avg": strconv.Itoa(avg)})
	}
}

func w17Dirac(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 21)
		return w17P(kp,
			fmt.Sprintf("O teorema de Dirac se aplica a um grafo com %d vértices. Qual grau mínimo ele exige?", n),
			w17Height(n),
			"Dirac exige grau mínimo de pelo menos metade da ordem, arredondado para cima.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 21)
		deg := w17Height(n)
		total := n * deg
		if total%2 != 0 {
			total++
		}
		return w17P(kp,
			fmt.Sprintf("Um grafo com %d vértices atinge o grau mínimo de Dirac de %d. Qual é o menor número possível de arestas?", n, deg),
			total/2,
			"A soma dos graus é pelo menos a ordem vezes o grau mínimo, e cada aresta contribui com dois para essa soma.",
			map[string]string{"n": strconv.Itoa(n), "deg": strconv.Itoa(deg)})
	default:
		k := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Dois cliques disjuntos têm cada um %d vértices. Qual é o grau mínimo da união deles?", k),
			k-1,
			"Dentro de um clique de tamanho k, cada vértice se conecta aos outros k-1 vértices, e nenhuma aresta liga os dois cliques.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Ore(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 18)
		return w17P(kp,
			fmt.Sprintf("O teorema de Ore é aplicado a um grafo com %d vértices. Qual soma de graus todo par não adjacente deve atingir?", n),
			n,
			"Ore exige que os dois graus somem pelo menos a ordem.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		d1 := w17N(2, 10)
		d2 := w17N(2, 10)
		return w17P(kp,
			fmt.Sprintf("Dois vértices não adjacentes têm graus %d e %d. Qual é a soma dos graus deles?", d1, d2),
			d1+d2,
			"Some os dois graus, já que o par é não adjacente e nenhuma aresta já os liga.",
			map[string]string{"d1": strconv.Itoa(d1), "d2": strconv.Itoa(d2)})
	default:
		n := w17N(4, 18)
		return w17P(kp,
			fmt.Sprintf("A condição de Dirac em %d vértices é o caso especial da condição de Ore com qual grau mínimo?", n),
			w17Height(n),
			"Dois graus, cada um pelo menos metade da ordem, somam pelo menos a ordem, então o limite de Dirac implica o de Ore.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17ErdosStone(kp int) generator.Problem {
	switch kp {
	case 1:
		r := w17N(2, 7)
		return w17P(kp,
			fmt.Sprintf("Um grafo proibido tem número cromático %d. No fator de densidade de Erdős-Stone, a fração principal é (r-1)/r. Quanto é r-1?", r+1),
			r-1,
			"O fator de densidade para um grafo proibido de número cromático r+1 é 1 menos 1/r, cujo numerador é r-1.",
			map[string]string{"r": strconv.Itoa(r)})
	case 2:
		n := w17N(6, 24)
		r := w17N(2, 5)
		parts := make([]int, r)
		for i := 0; i < n; i++ {
			parts[i%r]++
		}
		edges := 0
		for i := 0; i < r; i++ {
			for j := i + 1; j < r; j++ {
				edges += parts[i] * parts[j]
			}
		}
		return w17P(kp,
			fmt.Sprintf("O grafo completo %d-partido balanceado tem %d vértices. Quantas arestas ele tem?", r, n),
			edges,
			"Conte cada par de vértices em partes diferentes, que é o que o grafo de Turán mantém.",
			map[string]string{"n": strconv.Itoa(n), "r": strconv.Itoa(r)})
	default:
		r := w17N(2, 7)
		return w17P(kp,
			fmt.Sprintf("Quantas cores o grafo completo K_(r+1) precisa quando r é %d?", r),
			r+1,
			"Todo par de vértices em um grafo completo é adjacente, então cada um precisa de sua própria cor.",
			map[string]string{"r": strconv.Itoa(r)})
	}
}

func w17Cage(kp int) generator.Problem {
	switch kp {
	case 1:
		r := w17N(3, 5)
		g := w17N(5, 12)
		levels := (g - 1) / 2
		total := 1
		term := r
		for i := 1; i <= levels; i++ {
			total += term
			term *= r - 1
		}
		return w17P(kp,
			fmt.Sprintf("Qual é o limite de Moore para um grafo de grau mínimo %d e cintura %d?", r, g),
			total,
			"Some os níveis da busca em largura ao redor de um vértice até que a cintura feche a árvore.",
			map[string]string{"r": strconv.Itoa(r), "g": strconv.Itoa(g), "levels": strconv.Itoa(levels)})
	case 2:
		v := 2 * w17N(5, 20)
		r := w17N(3, 5)
		return w17P(kp,
			fmt.Sprintf("Um grafo %d-regular tem %d vértices. Quantas arestas ele tem?", r, v),
			v*r/2,
			"Lema do aperto de mãos: a soma dos graus é v vezes r, e cada aresta conta duas vezes.",
			map[string]string{"v": strconv.Itoa(v), "r": strconv.Itoa(r)})
	default:
		type cage struct {
			r, g, v int
		}
		cages := []cage{
			{3, 5, 10}, {3, 6, 14}, {3, 7, 24}, {3, 8, 30},
			{3, 9, 58}, {3, 10, 70}, {3, 11, 112}, {3, 12, 126},
			{4, 5, 19}, {4, 6, 26}, {5, 5, 30},
		}
		pick := cages[rand.Intn(len(cages))]
		return w17P(kp,
			fmt.Sprintf("Quantos vértices tem a (%d,%d)-gaiola?", pick.r, pick.g),
			pick.v,
			"A gaiola é o menor grafo regular com o grau e a cintura dados, e sua ordem é classicamente conhecida.",
			map[string]string{"r": strconv.Itoa(pick.r), "g": strconv.Itoa(pick.g), "v": strconv.Itoa(pick.v)})
	}
}

func w17Zarankiewicz(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(5, 40)
		bound := int(math.Floor(float64(n) / 4 * (1 + math.Sqrt(float64(4*n-3)))))
		return w17P(kp,
			fmt.Sprintf("O limite de Reiman limita as arestas de um grafo livre de K(2,2) em %d vértices. Qual é esse limite?", n),
			bound,
			"Conte caminhos de comprimento dois e aplique convexidade para obter n/4 vezes um mais a raiz quadrada de 4n-3.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		s := w17N(2, 9)
		t := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Quantas arestas tem o grafo bipartido completo K(%d,%d)?", s, t),
			s*t,
			"Todo vértice de um lado se conecta a todo vértice do outro, então multiplique os tamanhos dos lados.",
			map[string]string{"s": strconv.Itoa(s), "t": strconv.Itoa(t)})
	default:
		n := w17N(3, 12)
		return w17P(kp,
			fmt.Sprintf("Quantos ciclos de comprimento quatro K(%d,%d) contém?", n, n),
			w17C2(n)*w17C2(n),
			"Um ciclo de comprimento quatro é uma escolha de dois vértices em cada lado da bipartição.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Critical(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w17N(3, 9)
		return w17P(kp,
			fmt.Sprintf("Um grafo é %d-crítico. Qual é o seu grau mínimo possível?", k),
			k-1,
			"Um vértice de grau abaixo de k-1 poderia ser removido, o restante colorido com k-1 cores, e o vértice recolorido.",
			map[string]string{"k": strconv.Itoa(k)})
	case 2:
		k := w17N(3, 9)
		n := w17N(k, 24)
		total := n * (k - 1)
		if total%2 != 0 {
			total++
		}
		return w17P(kp,
			fmt.Sprintf("Um grafo %d-crítico tem %d vértices. Qual é o menor número possível de arestas?", k, n),
			total/2,
			"O grau mínimo k-1 dá uma soma de graus de pelo menos n(k-1), e cada aresta contribui com dois.",
			map[string]string{"k": strconv.Itoa(k), "n": strconv.Itoa(n)})
	default:
		k := w17N(3, 9)
		return w17P(kp,
			fmt.Sprintf("Quantas arestas tem o grafo completo K_%d, o exemplo %d-crítico padrão?", k, k),
			w17C2(k),
			"Todo par de vértices é ligado, então a contagem de arestas é k escolhe dois.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Goodman(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 12)
		return w17P(kp,
			fmt.Sprintf("Quantos triângulos tem o grafo completo com %d vértices?", n),
			n*(n-1)*(n-2)/6,
			"Um triângulo é uma escolha de três vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 14)
		d := w17N(1, n-1)
		return w17P(kp,
			fmt.Sprintf("Em um grafo com %d vértices, um vértice tem grau %d. Quantos pares mistos de arestas incidentes e não-arestas passam por ele?", n, d),
			d*(n-1-d),
			"Escolha um dos d vizinhos e um dos n-1-d não-vizinhos, então multiplique as duas contagens.",
			map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d)})
	default:
		n := w17N(5, 12)
		mixed := 2 * w17N(2, 20)
		return w17P(kp,
			fmt.Sprintf("Uma bicoloração de K_%d tem %d pares mistos contados sobre todos os vértices. Quantos triângulos monocromáticos a fórmula de Goodman fornece?", n, mixed),
			n*(n-1)*(n-2)/6-mixed/2,
			"Subtraia metade dos pares mistos do número total de triângulos.",
			map[string]string{"n": strconv.Itoa(n), "mixed": strconv.Itoa(mixed)})
	}
}

func w17Friendship(kp int) generator.Problem {
	k := w17N(2, 12)
	switch kp {
	case 1:
		return w17P(kp,
			fmt.Sprintf("O grafo moinho F_%d é feito de %d triângulos compartilhando um vértice. Quantos vértices ele tem?", k, k),
			2*k+1,
			"Cada triângulo adiciona dois novos vértices ao redor do compartilhado, dando 2k+1.",
			map[string]string{"k": strconv.Itoa(k)})
	case 2:
		return w17P(kp,
			fmt.Sprintf("O grafo moinho F_%d tem %d triângulos compartilhando um vértice. Quantas arestas ele tem?", k, k),
			3*k,
			"Cada triângulo contribui com três arestas e os triângulos se encontram apenas no vértice compartilhado.",
			map[string]string{"k": strconv.Itoa(k)})
	default:
		return w17P(kp,
			fmt.Sprintf("Quantos triângulos tem o grafo moinho F_%d?", k),
			k,
			"Todo triângulo do moinho contém o vértice compartilhado, e há k deles.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17Hajnal(kp int) generator.Problem {
	delta := w17N(2, 9)
	k := delta + 1
	n := w17N(k, 40)
	switch kp {
	case 1:
		return w17P(kp,
			fmt.Sprintf("Um grafo tem grau máximo %d. Quantas cores o teorema de Hajnal-Szemeredi garante para uma coloração equitativa?", delta),
			k,
			"Uma cor a mais que o grau máximo é sempre suficiente.",
			map[string]string{"delta": strconv.Itoa(delta)})
	case 2:
		return w17P(kp,
			fmt.Sprintf("Uma coloração equitativa de %d vértices usa %d cores. Qual é o tamanho da maior classe?", n, k),
			w17CeilDiv(n, k),
			"Distribua os vértices o mais uniformemente possível, então a maior classe é n dividido por k arredondado para cima.",
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)})
	default:
		return w17P(kp,
			fmt.Sprintf("Uma coloração equitativa de %d vértices usa %d cores. Qual é o tamanho da menor classe?", n, k),
			n/k,
			"Distribua os vértices o mais uniformemente possível, então a menor classe é n dividido por k arredondado para baixo.",
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)})
	}
}

// ---------------------------------------------------------------------------
// Flows and matching duality
// ---------------------------------------------------------------------------

func w17Hall(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 10)
		k := w17N(2, 5)
		return w17P(kp,
			fmt.Sprintf("Um grafo bipartido %d-regular tem %d vértices de cada lado. Qual é o tamanho do emparelhamento perfeito garantido pelo teorema de Hall?", k, n),
			n,
			"A condição de Hall vale em um grafo bipartido regular, então todo vértice de um lado é emparelhado.",
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)})
	case 2:
		n := w17N(4, 12)
		best := w17N(2, n-1)
		return w17P(kp,
			fmt.Sprintf("Um lado de um grafo bipartido tem %d vértices e a maior vizinhança de qualquer subconjunto tem %d. Qual tamanho de emparelhamento a deficiência de Hall deixa?", n, best),
			n-best,
			"A deficiência é a pior falta entre um subconjunto e sua vizinhança.",
			map[string]string{"n": strconv.Itoa(n), "best": strconv.Itoa(best)})
	default:
		n := w17N(3, 7)
		f := 1
		for i := 2; i <= n; i++ {
			f *= i
		}
		return w17P(kp,
			fmt.Sprintf("Quantos emparelhamentos perfeitos tem K(%d,%d)?", n, n),
			f,
			"Um emparelhamento perfeito é uma permutação dos n vértices de um lado.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Konig(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 24)
		return w17P(kp,
			fmt.Sprintf("Um caminho com %d vértices tem quantas arestas em um emparelhamento máximo, pelo teorema de Konig igual à sua cobertura mínima por vértices?", n),
			n/2,
			"Um caminho pode ser emparelhado ao longo de arestas alternadas, deixando no máximo um vértice.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(4, 24)
		return w17P(kp,
			fmt.Sprintf("Um ciclo com %d vértices tem qual tamanho de emparelhamento máximo?", n),
			n/2,
			"Emparelhe vértices consecutivos ao redor do ciclo; para n ímpar um vértice permanece.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		m := w17N(2, 10)
		n := w17N(2, 10)
		best := m
		if n < best {
			best = n
		}
		return w17P(kp,
			fmt.Sprintf("Qual é o tamanho do emparelhamento máximo em K(%d,%d)?", m, n),
			best,
			"Um emparelhamento pareia vértices distintos entre os lados, então é limitado pelo lado menor.",
			map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n)})
	}
}

func w17MinCost(kp int) generator.Problem {
	switch kp {
	case 1:
		f := w17N(3, 40)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Um fluxo de %d unidades percorre uma aresta de custo unitário %d. Qual é o custo total?", f, c),
			f*c,
			"Multiplique o fluxo pelo custo por unidade.",
			map[string]string{"f": strconv.Itoa(f), "c": strconv.Itoa(c)})
	case 2:
		f1 := w17N(2, 20)
		c1 := w17N(2, 8)
		f2 := w17N(2, 20)
		c2 := w17N(2, 8)
		return w17P(kp,
			fmt.Sprintf("Um fluxo envia %d unidades a custo %d e %d unidades a custo %d. Qual é o custo total?", f1, c1, f2, c2),
			f1*c1+f2*c2,
			"Some os dois custos de aresta, cada fluxo multiplicado pelo seu próprio preço unitário.",
			map[string]string{"f1": strconv.Itoa(f1), "c1": strconv.Itoa(c1), "f2": strconv.Itoa(f2), "c2": strconv.Itoa(c2)})
	default:
		f := w17N(3, 30)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Cancelar %d unidades de fluxo em uma aresta de custo unitário %d economiza quanto custo?", f, c),
			f*c,
			"A aresta residual reversa carrega o negativo do custo original, então cancelar recupera o mesmo valor.",
			map[string]string{"f": strconv.Itoa(f), "c": strconv.Itoa(c)})
	}
}

func w17Circulation(kp int) generator.Problem {
	switch kp {
	case 1:
		in := w17N(4, 40)
		return w17P(kp,
			fmt.Sprintf("Em um vértice de uma circulação, a entrada é %d. Qual é a saída?", in),
			in,
			"A conservação força entrada e saída a se equilibrarem em cada vértice.",
			map[string]string{"in": strconv.Itoa(in)})
	case 2:
		k := w17N(3, 9)
		l := w17N(1, 6)
		return w17P(kp,
			fmt.Sprintf("Uma circulação tem %d arestas, cada uma com limite inferior %d. Qual é o total dos limites inferiores?", k, l),
			k*l,
			"Some o limite inferior uma vez para cada aresta.",
			map[string]string{"k": strconv.Itoa(k), "l": strconv.Itoa(l)})
	default:
		k := w17N(2, 6)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Um corte consiste em %d arestas de capacidade %d. Qual é a capacidade do corte?", k, c),
			k*c,
			"A capacidade de um corte é a soma das capacidades de suas arestas.",
			map[string]string{"k": strconv.Itoa(k), "c": strconv.Itoa(c)})
	}
}

func w17GomoryHu(kp int) generator.Problem {
	n := w17N(3, 14)
	switch kp {
	case 1:
		return w17P(kp,
			fmt.Sprintf("Quantas arestas tem uma árvore de Gomory-Hu para um grafo com %d vértices?", n),
			n-1,
			"Uma árvore com n vértices sempre tem n-1 arestas.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		return w17P(kp,
			fmt.Sprintf("Uma árvore de Gomory-Hu responde a todos os cortes mínimos entre pares de %d vértices. Quantos pares de vértices são esses?", n),
			w17C2(n),
			"Cada par não ordenado de vértices é uma consulta de corte mínimo.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		return w17P(kp,
			fmt.Sprintf("Construir uma árvore de Gomory-Hu para %d vértices precisa de quantos cálculos de fluxo máximo?", n),
			n-1,
			"Cada cálculo adiciona uma aresta à árvore, e a árvore precisa de n-1 arestas.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17MultiwayCut(kp int) generator.Problem {
	k := w17N(3, 15)
	switch kp {
	case 1:
		return w17P(kp,
			fmt.Sprintf("Uma estrela tem %d folhas, todas terminais. Remover todos os raios dá um corte multiway. Quantas arestas são essas?", k),
			k,
			"Um raio por folha, e nenhuma duas folhas permanecem conectadas quando todos os raios são removidos.",
			map[string]string{"k": strconv.Itoa(k)})
	case 2:
		return w17P(kp,
			fmt.Sprintf("A heurística de corte isolante para %d terminais está dentro de um fator de (2k-2)/k do ótimo. Qual é o numerador 2k-2?", k),
			2*k-2,
			"Substitua k em 2-2/k e leia o numerador sobre k.",
			map[string]string{"k": strconv.Itoa(k)})
	default:
		return w17P(kp,
			fmt.Sprintf("Quantas arestas tem o grafo completo em %d terminais?", k),
			w17C2(k),
			"Cada par de terminais é unido por uma aresta.",
			map[string]string{"k": strconv.Itoa(k)})
	}
}

func w17FlowIntegrality(kp int) generator.Problem {
	switch kp {
	case 1:
		c := w17N(3, 30)
		return w17P(kp,
			fmt.Sprintf("Uma única aresta com capacidade inteira %d carrega o fluxo máximo. Qual é esse valor de fluxo?", c),
			c,
			"A aresta é a única rota, então o fluxo máximo é igual à sua capacidade.",
			map[string]string{"c": strconv.Itoa(c)})
	case 2:
		k := w17N(2, 6)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("Um corte tem %d arestas de capacidade inteira %d. Qual é a sua capacidade?", k, c),
			k*c,
			"Some as capacidades inteiras ao longo do corte.",
			map[string]string{"k": strconv.Itoa(k), "c": strconv.Itoa(c)})
	default:
		d := w17N(2, 6)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("A fonte tem %d arestas de saída de capacidade %d. Qual é a capacidade total que sai da fonte?", d, c),
			d*c,
			"Nenhum fluxo pode exceder a capacidade total que sai da fonte.",
			map[string]string{"d": strconv.Itoa(d), "c": strconv.Itoa(c)})
	}
}

func w17EdgeDisjoint(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 12)
		return w17P(kp,
			fmt.Sprintf("A conectividade de arestas de K_%d é igual ao número de caminhos aresta-disjuntos entre quaisquer dois vértices. Qual é?", n),
			n-1,
			"Cada vértice tem n-1 arestas incidentes, e isso é tanto o corte mínimo quanto o empacotamento de caminhos.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("Um ciclo em %d vértices tem qual conectividade de arestas?", n),
			2,
			"Duas arestas devem ser removidas para quebrar um ciclo, e dois caminhos aresta-disjuntos unem qualquer par de vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	default:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("Uma árvore tem %d vértices. Quantos caminhos aresta-disjuntos ligam dois vértices em ramos diferentes?", n),
			1,
			"Toda aresta de uma árvore é uma ponte, então apenas um caminho pode ligar os dois vértices.",
			map[string]string{"n": strconv.Itoa(n)})
	}
}

func w17Dinic(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("O algoritmo de Dinic em um grafo com %d vértices tem no máximo quantas fases?", n),
			n-1,
			"A distância da fonte ao sorvedouro aumenta estritamente, e não pode exceder n-1.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		m := w17N(4, 60)
		root := int(math.Floor(math.Sqrt(float64(m))))
		return w17P(kp,
			fmt.Sprintf("Em uma rede de capacidade unitária com %d arestas, o algoritmo de Dinic precisa de cerca da raiz quadrada do número de arestas em fases. Qual é esse inteiro?", m),
			root,
			"O limite de capacidade unitária é O(sqrt(E)), então tome a raiz quadrada inteira.",
			map[string]string{"m": strconv.Itoa(m)})
	default:
		n := w17N(4, 10)
		m := w17N(4, 20)
		return w17P(kp,
			fmt.Sprintf("O limite geral de Dinic é O(V^2 E). Para V=%d e E=%d, quanto é V ao quadrado vezes E?", n, m),
			n*n*m,
			"Eleve o número de vértices ao quadrado e multiplique pelo número de arestas.",
			map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m)})
	}
}

func w17PushRelabel(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w17N(3, 14)
		return w17P(kp,
			fmt.Sprintf("O push-relabel rotula novamente cada vértice no máximo 2V-1 vezes. Para V=%d, qual é esse limite?", n),
			2*n-1,
			"Dobre o número de vértices e subtraia um.",
			map[string]string{"n": strconv.Itoa(n)})
	case 2:
		d := w17N(2, 6)
		c := w17N(2, 9)
		return w17P(kp,
			fmt.Sprintf("A fonte tem %d arestas de saída de capacidade %d, todas saturadas no início. Qual é o valor do pré-fluxo inicial?", d, c),
			d*c,
			"Saturar cada aresta da fonte envia a soma dessas capacidades para a rede.",
			map[string]string{"d": strconv.Itoa(d), "c": strconv.Itoa(c)})
	default:
		l := w17N(2, 12)
		return w17P(kp,
			fmt.Sprintf("Um caminho da fonte ao sorvedouro tem %d arestas. Quantos pushes são necessários para enviar uma unidade por ele?", l),
			l,
			"Cada push avança uma aresta, e a unidade termina no sorvedouro após a última aresta.",
			map[string]string{"l": strconv.Itoa(l)})
	}
}
