// Wave 29 Data Structures and Algorithms II numeric generators.
// Every family computes a numeric quantity so the numeric grader can check every answer.

package dsa

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type w29Gen struct {
	id, label string
	kinds     [3]string
}

var w29Concepts = []w29Gen{
	{id: "dsa.ds.amortized_aggregate", label: "Análise amortizada: métodos agregado e contábil", kinds: [3]string{"sum_n", "linear", "power"}},
	{id: "dsa.ds.potential_method", label: "Método do potencial para limites amortizados", kinds: [3]string{"difference", "linear_two", "sum_n"}},
	{id: "dsa.ds.dynamic_arrays", label: "Vetores dinâmicos e duplicação geométrica de tabelas", kinds: [3]string{"power", "geo_sum", "linear"}},
	{id: "dsa.ds.deque_circular", label: "Buffers circulares, deques e filas monotônicas", kinds: [3]string{"multiples", "linear", "difference"}},
	{id: "dsa.ds.skip_lists", label: "Listas com saltos e torres de níveis aleatórios", kinds: [3]string{"power", "geo_sum", "subsets"}},
	{id: "dsa.ds.treaps", label: "Treaps aleatórios e operações de divisão e junção", kinds: [3]string{"factorial", "pairs", "linear"}},
	{id: "dsa.ds.avl_rotations", label: "Balanceamento de altura e rotações em árvores AVL", kinds: [3]string{"sum_n", "poly_dim", "difference"}},
	{id: "dsa.ds.red_black_trees", label: "Árvores rubro-negras e invariantes de altura preta", kinds: [3]string{"power", "difference", "linear"}},
	{id: "dsa.ds.order_statistic_trees", label: "Árvores de busca aumentadas com estatísticas de ordem", kinds: [3]string{"disjoint", "sum_three", "linear"}},
	{id: "dsa.ds.interval_trees", label: "Árvores de intervalos e consultas de sobreposição", kinds: [3]string{"pairs", "linear_two", "difference"}},
	{id: "dsa.ds.b_trees", label: "Árvores B e ramificação em memória externa", kinds: [3]string{"power", "geo_sum", "product_three"}},
	{id: "dsa.ds.b_plus_trees", label: "Árvores B+ e varreduras sequenciais de faixas nas folhas", kinds: [3]string{"power", "linear_two", "grid"}},
	{id: "dsa.ds.splay_trees", label: "Árvores splay e acesso autoajustável", kinds: [3]string{"sum_n", "linear", "pairs"}},
	{id: "dsa.ds.d_ary_heaps", label: "Heaps d-ários e heaps leftist meldáveis", kinds: [3]string{"power", "geo_sum", "linear"}},
	{id: "dsa.ds.binomial_heaps", label: "Árvores binomiais e heaps binomiais", kinds: [3]string{"subsets", "choose_k", "power"}},
	{id: "dsa.ds.fibonacci_heaps", label: "Heaps de Fibonacci e decrease-key amortizado O(1)", kinds: [3]string{"geo_sum", "difference", "linear_two"}},
	{id: "dsa.ds.pairing_heaps", label: "Heaps de emparelhamento e mesclagem multipasse", kinds: [3]string{"pairs", "sum_n", "linear"}},
	{id: "dsa.ds.dsu_ackermann", label: "Análise de Ackermann inversa da união e busca", kinds: [3]string{"power", "linear", "sum_n"}},
	{id: "dsa.ds.dsu_rollback", label: "Union-find com rollback e conectividade dinâmica offline", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.ds.link_cut_trees", label: "Decomposição pesada-leve e link-cut trees", kinds: [3]string{"sum_n", "pairs", "linear_two"}},
	{id: "dsa.hp.universal_hashing", label: "Famílias de hash universais e limites de colisão", kinds: [3]string{"pairs", "binom_small", "linear"}},
	{id: "dsa.hp.k_independent", label: "Funções de hash k-independentes", kinds: [3]string{"poly_dim", "power", "choose_k"}},
	{id: "dsa.hp.perfect_hashing", label: "Hashing perfeito estático FKS de dois níveis", kinds: [3]string{"sum_sq", "quadratic", "linear"}},
	{id: "dsa.hp.open_addressing", label: "Sondagens linear, quadrática e double hashing", kinds: [3]string{"linear", "quadratic", "pairs"}},
	{id: "dsa.hp.robin_hood", label: "Robin Hood hashing e variância da distância de sondagem", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.hp.cuckoo_hashing", label: "Cuckoo hashing e busca O(1) no pior caso", kinds: [3]string{"pairs", "power", "difference"}},
	{id: "dsa.hp.consistent_hashing", label: "Hashing consistente em um anel de hash", kinds: [3]string{"multiples", "linear", "pairs"}},
	{id: "dsa.hp.bloom_filters", label: "Filtros de Bloom e tradeoffs de falsos positivos", kinds: [3]string{"power", "linear_two", "pairs"}},
	{id: "dsa.hp.counting_cuckoo_filter", label: "Filtros de pertinência Counting Bloom e cuckoo", kinds: [3]string{"grid", "difference", "linear"}},
	{id: "dsa.hp.count_min_sketch", label: "Count-Min sketch para heavy hitters", kinds: [3]string{"grid", "pairs", "linear_two"}},
	{id: "dsa.hp.count_sketch", label: "Count Sketch e estimativas de mediana de sinais", kinds: [3]string{"grid", "sum_sq", "double_plus"}},
	{id: "dsa.hp.flajolet_martin", label: "Contagem de distintos e estimadores de zeros à direita", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.hp.hyperloglog", label: "Média estocástica do HyperLogLog", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.hp.minhash", label: "Sketches MinHash e similaridade de Jaccard", kinds: [3]string{"pairs", "disjoint", "difference"}},
	{id: "dsa.hp.lsh", label: "Hashing sensível à localidade para vizinhos mais próximos", kinds: [3]string{"grid", "power", "pairs"}},
	{id: "dsa.rs.prefix_sums", label: "Somas de prefixo unidimensionais e bidimensionais e vetores de diferença", kinds: [3]string{"sum_n", "grid", "difference"}},
	{id: "dsa.rs.fenwick_bit", label: "Árvores de Fenwick (árvores binárias indexadas)", kinds: [3]string{"power", "sum_n", "linear"}},
	{id: "dsa.rs.fenwick_2d", label: "Árvores de Fenwick com atualização de faixa e BITs 2D", kinds: [3]string{"grid", "linear_two", "pairs"}},
	{id: "dsa.rs.segment_tree", label: "Árvores de segmentos para consultas de faixa associativas", kinds: [3]string{"power", "double_plus", "sum_n"}},
	{id: "dsa.rs.lazy_propagation", label: "Árvores de segmentos com propagação preguiçosa de faixa", kinds: [3]string{"linear_two", "power", "pairs"}},
	{id: "dsa.rs.segment_beats", label: "Árvores de segmentos dinâmicas e implícitas esparsas", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "dsa.rs.sparse_table", label: "Tabelas esparsas e RMQ idempotente O(1)", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.rs.cartesian_rmq", label: "Árvores cartesianas e redução LCA-RMQ em espaço linear", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.rs.sqrt_decomp", label: "Decomposição por raiz quadrada e algoritmo offline de Mo", kinds: [3]string{"grid", "linear_two", "sum_sq"}},
	{id: "dsa.rs.persistent_segtree", label: "Cópia de caminho e árvores de segmentos persistentes", kinds: [3]string{"linear", "power", "pairs"}},
	{id: "dsa.rs.wavelet_trees", label: "Árvores wavelet para rank, quantil e contagem em intervalos", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.rs.kd_trees", label: "Árvores k-d para busca multidimensional de pontos", kinds: [3]string{"power", "grid", "linear"}},
	{id: "dsa.rs.quadtrees_octrees", label: "Quadtrees e octrees para subdivisão espacial", kinds: [3]string{"power", "geo_sum", "exponential"}},
	{id: "dsa.rs.range_trees", label: "Árvores de intervalo ortogonais e cascata fracionária", kinds: [3]string{"power", "linear_two", "pairs"}},
	{id: "dsa.rs.r_trees", label: "Árvores R e índices espaciais por caixas delimitadoras", kinds: [3]string{"grid", "power", "pairs"}},
	{id: "dsa.rs.euler_tour_trees", label: "Achatamento por passeio de Euler e consultas de intervalo em subárvores", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.rs.binary_lifting", label: "Elevação binária e menor ancestral comum em O(log n)", kinds: [3]string{"power", "grid", "difference"}},
	{id: "dsa.str.tries", label: "Tries de prefixo e árvores radix comprimidas", kinds: [3]string{"power", "linear", "geo_sum"}},
	{id: "dsa.str.kmp_prefix", label: "Função prefixo e casamento de Knuth-Morris-Pratt", kinds: [3]string{"disjoint", "linear", "difference"}},
	{id: "dsa.str.z_algorithm", label: "Z-array e busca de padrões em tempo linear", kinds: [3]string{"linear", "difference", "pairs"}},
	{id: "dsa.str.rabin_karp", label: "Hashes rolantes polinomiais e casamento de Rabin-Karp", kinds: [3]string{"power", "linear", "difference"}},
	{id: "dsa.str.boyer_moore", label: "Deslocamentos de caractere ruim e sufixo bom de Boyer-Moore", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.str.aho_corasick", label: "Autômato de múltiplos padrões de Aho-Corasick", kinds: [3]string{"disjoint", "sum_three", "linear"}},
	{id: "dsa.str.manacher", label: "Substrings palindrômicas em tempo linear de Manacher", kinds: [3]string{"double_plus", "sum_n", "linear"}},
	{id: "dsa.str.suffix_array", label: "Suffix arrays e construção por duplicação de prefixos", kinds: [3]string{"sum_n", "power", "linear"}},
	{id: "dsa.str.sa_is", label: "Ordenação induzida e suffix arrays em tempo linear", kinds: [3]string{"linear", "disjoint", "difference"}},
	{id: "dsa.str.lcp_kasai", label: "Arrays LCP e algoritmo de Kasai em tempo linear", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.str.suffix_trees", label: "Árvores de sufixo e construção online de Ukkonen", kinds: [3]string{"double_plus", "linear", "difference"}},
	{id: "dsa.str.suffix_automaton", label: "Autômato de sufixo e classes de equivalência endpos", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.str.bwt", label: "Transformada de Burrows-Wheeler e mapeamento LF", kinds: [3]string{"factorial", "linear", "pairs"}},
	{id: "dsa.str.fm_index", label: "FM-index e busca de strings comprimidas de trás para frente", kinds: [3]string{"linear", "pairs", "power"}},
	{id: "dsa.str.edit_distance_dp", label: "Distância de edição de Levenshtein e espaço linear de Hirschberg", kinds: [3]string{"grid", "linear_two", "sum_three"}},
	{id: "dsa.str.lyndon_duval", label: "Palavras de Lyndon e fatoração de Duval", kinds: [3]string{"linear", "pairs", "difference"}},
	{id: "dsa.str.bitap_approx", label: "Casamento de strings bit-paralelo e busca com k incompatibilidades", kinds: [3]string{"subsets", "multiples", "linear"}},
	{id: "dsa.gf.bellman_ford", label: "Bellman-Ford e detecção de ciclos negativos", kinds: [3]string{"pairs", "difference", "grid"}},
	{id: "dsa.gf.floyd_warshall", label: "Caminhos mais curtos entre todos os pares com Floyd-Warshall", kinds: [3]string{"product_three", "grid", "sum_sq"}},
	{id: "dsa.gf.johnson_apsp", label: "Reponderação de Johnson para caminhos mais curtos entre todos os pares em grafos esparsos", kinds: [3]string{"linear_two", "pairs", "grid"}},
	{id: "dsa.gf.topo_dag_dp", label: "Ordenação topológica e programação dinâmica em DAG", kinds: [3]string{"disjoint", "sum_n", "linear"}},
	{id: "dsa.gf.tarjan_scc", label: "Componentes fortemente conexas de Tarjan e Kosaraju", kinds: [3]string{"disjoint", "linear", "pairs"}},
	{id: "dsa.gf.bridges_articulation", label: "Pontes, vértices de corte e componentes biconexas", kinds: [3]string{"difference", "disjoint", "linear"}},
	{id: "dsa.gf.two_sat", label: "Grafos de implicação e 2-SAT em tempo linear", kinds: [3]string{"double_plus", "pairs", "subsets"}},
	{id: "dsa.gf.mst_boruvka", label: "Propriedade do corte, AGM de Boruvka e eliminação de ciclos", kinds: [3]string{"difference", "power", "linear"}},
	{id: "dsa.gf.ford_fulkerson", label: "Redes residuais e fluxo máximo de Ford-Fulkerson", kinds: [3]string{"sum_three", "difference", "linear_two"}},
	{id: "dsa.gf.edmonds_karp", label: "Caminhos aumentantes mais curtos de Edmonds-Karp", kinds: [3]string{"pairs", "quadratic", "product_three"}},
	{id: "dsa.gf.dinic_flow", label: "Grafos de nível e algoritmo de fluxo bloqueante de Dinic", kinds: [3]string{"quadratic", "grid", "linear_two"}},
	{id: "dsa.gf.push_relabel", label: "Algoritmos de pré-fluxo push-relabel para fluxo máximo", kinds: [3]string{"quadratic", "difference", "pairs"}},
	{id: "dsa.gf.min_cost_max_flow", label: "Caminhos mais curtos sucessivos para fluxo máximo de custo mínimo", kinds: [3]string{"linear_two", "pairs", "grid"}},
	{id: "dsa.gf.hopcroft_karp", label: "Emparelhamento bipartido de Hopcroft-Karp em O(E sqrt(V))", kinds: [3]string{"pairs", "grid", "difference"}},
	{id: "dsa.gf.hungarian_matching", label: "Algoritmo húngaro para atribuição bipartida ponderada", kinds: [3]string{"grid", "difference", "sum_n"}},
	{id: "dsa.gf.blossom_edmonds", label: "Algoritmo de blossom de Edmonds para emparelhamento geral", kinds: [3]string{"double_plus", "pairs", "difference"}},
	{id: "dsa.gf.eulerian_hierholzer", label: "Algoritmo de Hierholzer para passeios eulerianos", kinds: [3]string{"disjoint", "linear", "sum_n"}},
	{id: "dsa.gf.spfa_dial", label: "BFS 0-1, baldes de Dial e busca heurística A*", kinds: [3]string{"disjoint", "linear_two", "pairs"}},
	{id: "dsa.ga.orientation_predicates", label: "Orientação por produto vetorial e interseção de segmentos", kinds: [3]string{"pairs", "difference", "linear_two"}},
	{id: "dsa.ga.convex_hull", label: "Fecho convexo: varredura de Graham e cadeia monótona de Andrew", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.ga.rotating_calipers", label: "Paquímetro rotativo: diâmetro e caixa delimitadora mínima", kinds: [3]string{"pairs", "linear", "difference"}},
	{id: "dsa.ga.sweep_line", label: "Interseções de segmentos por varredura de linha de Bentley-Ottmann", kinds: [3]string{"binom_small", "disjoint", "pairs"}},
	{id: "dsa.ga.closest_pair", label: "Par de pontos mais próximos por divisão e conquista", kinds: [3]string{"pairs", "binom_small", "linear"}},
	{id: "dsa.ga.point_in_polygon", label: "Área de polígono, ponto em polígono e recorte de orelhas", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "dsa.ga.half_plane_inter", label: "Interseção de semiplanos e programação linear em 2D", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "dsa.ga.voronoi_delaunay", label: "Diagramas de Voronoi, triangulações de Delaunay e dualidade", kinds: [3]string{"double_plus", "difference", "linear"}},
	{id: "dsa.ga.fft_poly_mult", label: "Multiplicação de polinômios por FFT e NTT", kinds: [3]string{"power", "double_plus", "linear"}},
	{id: "dsa.ga.randomized_algs", label: "Algoritmos aleatorizados de Las Vegas e Monte Carlo", kinds: [3]string{"power", "subsets", "linear"}},
	{id: "dsa.ga.karger_min_cut", label: "Contração aleatorizada de Karger para corte mínimo global", kinds: [3]string{"binom_small", "pairs", "difference"}},
	{id: "dsa.ga.approx_vertex_cover", label: "Razões de aproximação: cobertura por vértices e TSP métrico", kinds: [3]string{"pairs", "linear", "difference"}},
	{id: "dsa.ga.greedy_set_cover", label: "Aproximação harmônica para cobertura de conjuntos e PTAS para mochila", kinds: [3]string{"sum_n", "linear_two", "pairs"}},
	{id: "dsa.ga.online_competitive", label: "Algoritmos online e análise competitiva", kinds: [3]string{"linear_two", "difference", "pairs"}},
	{id: "dsa.ga.streaming_reservoir", label: "Algoritmos de streaming: reservatório e Misra-Gries", kinds: [3]string{"choose_k", "linear", "difference"}},
	{id: "dsa.ga.cache_oblivious", label: "Modelo de E/S em memória externa e layout cache-oblivious", kinds: [3]string{"power", "grid", "multiples"}},
	{id: "dsa.ga.parallel_work_span", label: "Modelo paralelo de trabalho e profundidade e teorema de Brent", kinds: [3]string{"linear_two", "disjoint", "power"}},
	{id: "dsa.ga.bitmask_meet_middle", label: "Meet-in-the-middle e programação dinâmica com bitmask", kinds: [3]string{"subsets", "power", "linear"}},
}

func registerWave29(reg *generator.Registry) {
	for i := range w29Concepts {
		g := &w29Concepts[i]
		reg.Register(g.id, g)
	}
}

func (g *w29Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := w29Limit(2, 22)
		ans := w29Pow(2, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo finito para %s tem %d escolhas binárias independentes. Quantas configurações totais são possíveis? (digite um número)", label, n), ans, fmt.Sprintf("Cada uma das %d escolhas é selecionada ou não, então há 2 elevado a %d = %d configurações.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := w29Limit(2, 8)
		b := w29Limit(2, 8)
		ans := w29Pow(b, a)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo de estados finitos para %s tem %d posições de entrada e cada posição assume um de %d valores. Quantas funções existem? (digite um número)", label, a, b), ans, fmt.Sprintf("Cada uma das %d entradas escolhe um de %d valores independentemente, resultando em %d elevado a %d = %d funções.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := w29Limit(2, 16)
		b := w29Limit(2, 16)
		ans := a * b
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma construção emparelhada para %s oferece %d escolhas na primeira posição e %d escolhas na segunda. Quantos pares ordenados são possíveis? (digite um número)", label, a, b), ans, fmt.Sprintf("Escolhas independentes se multiplicam, resultando em %d vezes %d = %d pares ordenados.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := w29Limit(2, 12)
		b := w29Limit(1, 20)
		n := w29Limit(2, 25)
		ans := a*n + b
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma regra quantitativa para %s tem valor %d vezes um parâmetro mais %d. Qual é o valor quando o parâmetro é igual a %d? (digite um número)", label, a, b, n), ans, fmt.Sprintf("Substitua o valor do parâmetro %d: %d vezes %d mais %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := w29Limit(1, 7)
		b := w29Limit(1, 20)
		n := w29Limit(2, 18)
		ans := a*n*n + b
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo quadrático para %s tem valor %d vezes o quadrado de um parâmetro mais %d. Qual é o valor quando o parâmetro é igual a %d? (digite um número)", label, a, b, n), ans, fmt.Sprintf("Substitua o parâmetro %d: %d vezes %d ao quadrado mais %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := w29Limit(5, 45)
		ans := n * (n + 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma soma finita associada a %s adiciona os inteiros de 1 até %d. Qual é o total? (digite um número)", label, n), ans, fmt.Sprintf("A fórmula da soma aritmética dá %d vezes %d mais 1 dividido por 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := w29Limit(3, 22)
		ans := n * (n + 1) * (2*n + 1) / 6
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma contagem finita de energia para %s adiciona os quadrados dos primeiros %d inteiros positivos. Qual é o total? (digite um número)", label, n), ans, fmt.Sprintf("A soma dos primeiros %d quadrados é %d vezes %d mais 1 vezes duas vezes %d mais 1 dividido por 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := w29Limit(6, 22)
		k := w29Limit(2, 5)
		ans := w29Choose(n, k)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um conjunto finito em %s tem %d elementos rotulados. Quantos subconjuntos de tamanho %d ele contém? (digite um número)", label, n, k), ans, fmt.Sprintf("Escolher %d elementos de %d dá o coeficiente binomial %d escolhe %d, que é %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := w29Limit(2, 8)
		n := w29Limit(2, 9)
		ans := w29Pow(b, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma codificação finita para %s usa palavras de comprimento %d sobre um alfabeto de %d símbolos. Quantas palavras são possíveis? (digite um número)", label, n, b), ans, fmt.Sprintf("Cada uma das %d posições tem %d escolhas, dando %d elevado a %d = %d palavras.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := w29Limit(12, 120)
		d := w29Limit(2, 9)
		ans := n / d
		return w29Mk(kind, label, kp, fmt.Sprintf("Em um conjunto de índices finito de tamanho %d usado para %s, quantos índices positivos até %d são divisíveis por %d? (digite um número)", n, label, n, d), ans, fmt.Sprintf("Os índices divisíveis são os múltiplos de %d até %d, e há %d tais múltiplos.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := w29Limit(2, 24)
		b := w29Limit(2, 24)
		ans := a + b
		return w29Mk(kind, label, kp, fmt.Sprintf("Duas partes disjuntas de um modelo para %s têm tamanhos %d e %d. Qual é o tamanho da união delas? (digite um número)", label, a, b), ans, fmt.Sprintf("A disjunção faz o tamanho da união ser %d mais %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := w29Limit(8, 32)
		k := w29Limit(1, 5)
		ans := n - k
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo para %s tem %d graus de liberdade e %d restrições independentes são impostas. Quantos permanecem? (digite um número)", label, n, k), ans, fmt.Sprintf("Cada restrição independente remove um grau de liberdade, então %d menos %d = %d permanece.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := w29Limit(2, 14)
		b := w29Limit(2, 14)
		ans := a * b
		return w29Mk(kind, label, kp, fmt.Sprintf("Um vetor finito em um modelo para %s tem %d linhas e %d colunas. Quantas entradas ele contém? (digite um número)", label, a, b), ans, fmt.Sprintf("O vetor preenche %d linhas de %d entradas, dando %d vezes %d = %d entradas.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := w29Limit(2, 22)
		ans := n * (n + 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma tabela simétrica em um modelo finito para %s tem %d linhas e %d colunas. Quantas entradas independentes ela tem? (digite um número)", label, n, n), ans, fmt.Sprintf("Uma tabela simétrica é determinada por sua diagonal e triângulo superior, dando %d vezes %d mais 1 dividido por 2 = %d entradas.", n, n, ans), map[string]int{"n": n})
	case "skew":
		n := w29Limit(2, 20)
		ans := n * (n - 1) / 2
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma tabela antissimétrica em um modelo finito para %s tem %d linhas e %d colunas. Quantas entradas independentes ela tem? (digite um número)", label, n, n), ans, fmt.Sprintf("Uma tabela antissimétrica é determinada por seu triângulo superior estrito, dando %d vezes %d menos 1 dividido por 2 = %d entradas.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := w29Limit(2, 25)
		ans := n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("Um espaço de polinômios associado a %s permite grau no máximo %d. Qual é a sua dimensão? (digite um número)", label, n), ans, fmt.Sprintf("Os coeficientes vão do grau 0 até o grau %d, dando %d mais 1 = %d monômios da base.", n, n, ans), map[string]int{"n": n})
	case "rank_index":
		a := w29Limit(4, 18)
		b := w29Limit(1, 4)
		ans := a - b
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo linear finito para %s tem dimensão do domínio %d e dimensão do núcleo %d. Qual é o seu posto? (digite um número)", label, a, b), ans, fmt.Sprintf("O posto é igual à dimensão do domínio menos a dimensão do núcleo, então %d menos %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "double_plus":
		n := w29Limit(2, 25)
		ans := 2*n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma faixa de índices finita para %s vai de menos %d até %d. Quantos índices ela contém? (digite um número)", label, n, n), ans, fmt.Sprintf("Há %d índices negativos, um índice zero e %d índices positivos, dando 2 vezes %d mais 1 = %d índices.", n, n, n, ans), map[string]int{"n": n})
	case "exponential":
		a := w29Limit(2, 7)
		n := w29Limit(2, 8)
		ans := w29Pow(a, n)
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma construção iterada para %s se ramifica em %d ramos por %d estágios. Quantas folhas são produzidas? (digite um número)", label, a, n), ans, fmt.Sprintf("Cada um dos %d estágios multiplica a contagem por %d, dando %d elevado a %d = %d folhas.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := w29Limit(2, 6)
		n := w29Limit(2, 8)
		ans := (w29Pow(a, n) - 1) / (a - 1)
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma soma geométrica para %s adiciona as potências de %d do expoente 0 até o expoente %d menos 1. Qual é o total? (digite um número)", label, a, n), ans, fmt.Sprintf("A soma geométrica é um mais %d e assim por diante até %d elevado a %d menos 1, que é igual a %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "binom_small":
		n := w29Limit(4, 24)
		ans := w29Choose(n, 2)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo de escolha finito para %s seleciona um par não ordenado de %d itens rotulados. Quantos pares são possíveis? (digite um número)", label, n), ans, fmt.Sprintf("O número de pares não ordenados de %d itens é %d vezes %d menos 1 dividido por 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := w29Limit(3, 18)
		ans := n * (n + 1) * (n + 2) / 6
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma contagem finita de simplexos para %s escolhe uma tripla de inteiros não negativos que somam %d. Quantas triplas existem? (digite um número)", label, n), ans, fmt.Sprintf("Estrelas e barras para uma tripla que soma %d dá %d mais 2 escolhe 2, que é igual a %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := w29Limit(2, 22)
		ans := n*n + 1
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo finito para %s tem %d modos em cada uma de duas direções e um modo zero distinto. Quantos modos existem no total? (digite um número)", label, n), ans, fmt.Sprintf("As duas direções contribuem com %d vezes %d modos e o modo distinguido acrescenta um, resultando em %d modos.", n, n, ans), map[string]int{"n": n})
	case "sum_three":
		a := w29Limit(1, 12)
		b := w29Limit(1, 12)
		c := w29Limit(1, 12)
		ans := a + b + c
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma decomposição para %s tem três partes de tamanhos %d, %d e %d. Qual é o tamanho total? (digite um número)", label, a, b, c), ans, fmt.Sprintf("Os tamanhos se somam ao longo das três partes, então o total é %d mais %d mais %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := w29Limit(2, 9)
		b := w29Limit(2, 9)
		c := w29Limit(2, 9)
		ans := a * b * c
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma família finita para %s tem três conjuntos de rótulos independentes de tamanhos %d, %d e %d. Quantos rótulos combinados são possíveis? (digite um número)", label, a, b, c), ans, fmt.Sprintf("Escolhas independentes se multiplicam: %d vezes %d vezes %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "factorial":
		n := w29Limit(3, 12)
		ans := w29Fact(n)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo finito para %s ordena %d itens rotulados distintos em uma fila. Quantas ordenações são possíveis? (digite um número)", label, n), ans, fmt.Sprintf("O número de ordenações é %d fatorial, que é igual a %d.", n, ans), map[string]int{"n": n})
	case "injections":
		n := w29Limit(4, 14)
		k := w29Limit(2, 4)
		ans := w29Falling(n, k)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo de atribuição finito para %s mapeia %d entradas distintas injetivamente em %d saídas. Quantas atribuições são possíveis? (digite um número)", label, k, n), ans, fmt.Sprintf("As entradas recebem saídas distintas, dando %d vezes %d menos 1 e assim por diante para %d fatores, o que é igual a %d.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "sum_odd":
		n := w29Limit(2, 24)
		ans := n * n
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma decomposição finita para %s soma os primeiros %d inteiros ímpares positivos. Qual é o total? (digite um número)", label, n), ans, fmt.Sprintf("A soma dos primeiros %d inteiros ímpares é igual a %d ao quadrado, que é %d.", n, n, ans), map[string]int{"n": n})
	case "triple_choose":
		n := w29Limit(5, 22)
		ans := w29Choose(n, 3)
		return w29Mk(kind, label, kp, fmt.Sprintf("Um modelo finito para %s seleciona uma tripla não ordenada de %d modos rotulados. Quantas triplas são possíveis? (digite um número)", label, n), ans, fmt.Sprintf("Escolher uma tripla não ordenada de %d modos dá %d escolhe 3, que é igual a %d.", n, n, ans), map[string]int{"n": n})
	case "linear_two":
		a := w29Limit(2, 10)
		n := w29Limit(2, 20)
		b := w29Limit(2, 10)
		m := w29Limit(2, 14)
		ans := a*n + b*m
		return w29Mk(kind, label, kp, fmt.Sprintf("Uma contribuição de duas variáveis para %s é igual a %d vezes a primeira contagem mais %d vezes a segunda contagem. Qual é o total quando as contagens são %d e %d? (digite um número)", label, a, b, n, m), ans, fmt.Sprintf("Substitua as contagens: %d vezes %d mais %d vezes %d = %d.", a, n, b, m, ans), map[string]int{"a": a, "n": n, "b": b, "m": m})
	case "power_minus":
		b := w29Limit(2, 7)
		n := w29Limit(3, 8)
		ans := w29Pow(b, n) - n
		return w29Mk(kind, label, kp, fmt.Sprintf("Um espaço de estados finito para %s tem %d elevado a %d estados e exclui %d estados proibidos. Quantos estados permitidos restam? (digite um número)", label, b, n, n), ans, fmt.Sprintf("Subtraia os %d estados proibidos de %d elevado a %d, deixando %d estados permitidos.", n, b, n, ans), map[string]int{"b": b, "n": n})
	}
	return w29Mk(kind, g.label, kp, "Família desconhecida", 0, "Nenhuma família foi selecionada.", nil)
}

func w29Limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w29Pow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func w29Choose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func w29Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w29Falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func w29Mk(kind, label string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}
