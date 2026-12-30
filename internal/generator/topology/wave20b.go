package topology

// Wave 20 topology, second batch: homology, knot invariants and geometric
// group theory. Each family publishes its parameters in Facts and returns a
// single integer.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave20Rest(reg *generator.Registry) {
	reg.Register("topo.hom.chain_complex", &w20Family{gen: w20HomChainComplex})
	reg.Register("topo.hom.exact_sequence", &w20Family{gen: w20HomExactSequence})
	reg.Register("topo.hom.snake_lemma", &w20Family{gen: w20HomSnakeLemma})
	reg.Register("topo.hom.five_lemma", &w20Family{gen: w20HomFiveLemma})
	reg.Register("topo.hom.kunneth", &w20Family{gen: w20HomKunneth})
	reg.Register("topo.hom.universal_coefficient", &w20Family{gen: w20HomUniversalCoefficient})
	reg.Register("topo.hom.euler_poincare", &w20Family{gen: w20HomEulerPoincare})
	reg.Register("topo.hom.sphere", &w20Family{gen: w20HomSphere})
	reg.Register("topo.hom.projective", &w20Family{gen: w20HomProjective})
	reg.Register("topo.hom.torus", &w20Family{gen: w20HomTorus})
	reg.Register("topo.knot.crossing", &w20Family{gen: w20KnotCrossing})
	reg.Register("topo.knot.unknotting", &w20Family{gen: w20KnotUnknotting})
	reg.Register("topo.knot.seifert_genus", &w20Family{gen: w20KnotSeifertGenus})
	reg.Register("topo.knot.alexander", &w20Family{gen: w20KnotAlexander})
	reg.Register("topo.knot.skein", &w20Family{gen: w20KnotSkein})
	reg.Register("topo.knot.torus_knot", &w20Family{gen: w20KnotTorusKnot})
	reg.Register("topo.knot.connected_sum", &w20Family{gen: w20KnotConnectedSum})
	reg.Register("topo.knot.bracket", &w20Family{gen: w20KnotBracket})
	reg.Register("topo.knot.writhe", &w20Family{gen: w20KnotWrithe})
	reg.Register("topo.knot.linking", &w20Family{gen: w20KnotLinking})
	reg.Register("topo.geo.cayley", &w20Family{gen: w20GeoCayley})
	reg.Register("topo.geo.growth", &w20Family{gen: w20GeoGrowth})
	reg.Register("topo.geo.quasi_isometry", &w20Family{gen: w20GeoQuasiIsometry})
	reg.Register("topo.geo.ends", &w20Family{gen: w20GeoEnds})
	reg.Register("topo.geo.svarc_milnor", &w20Family{gen: w20GeoSvarcMilnor})
	reg.Register("topo.geo.hyperbolic", &w20Family{gen: w20GeoHyperbolic})
	reg.Register("topo.geo.boundary", &w20Family{gen: w20GeoBoundary})
	reg.Register("topo.geo.dehn", &w20Family{gen: w20GeoDehn})
	reg.Register("topo.geo.amenable", &w20Family{gen: w20GeoAmenable})
	reg.Register("topo.geo.property_t", &w20Family{gen: w20GeoPropertyT})
}

func w20KnotPrimes() []int { return []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47} }

func w20KnotPair() (int, int) {
	primes := w20KnotPrimes()
	p := primes[rand.Intn(len(primes))]
	q := primes[rand.Intn(len(primes))]
	for q == p {
		q = primes[rand.Intn(len(primes))]
	}
	return p, q
}

func w20Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func w20Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ----- homology -----

func w20HomChainComplex(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(2, 30)
		w20I(f, "n", n)
		maps := n
		return w20T(kp, fmt.Sprintf("Um complexo de cadeias tem grupos \\(C_0,\\dots,C_{%d}\\). Quantas aplicações de bordo ele tem?", n),
			strconv.Itoa(maps), fmt.Sprintf("Há uma aplicação \\(\\partial_k:C_k\\to C_{k-1}\\) para cada \\(k=1,\\dots,%d\\), então %d aplicações.", n, maps), f)
	case 2:
		n := w20R(2, 8)
		w20I(f, "n", n)
		ranks := make([]int, n+1)
		sum := 0
		for k := 0; k <= n; k++ {
			ranks[k] = w20R(1, 6)
			w20I(f, fmt.Sprintf("c%d", k), ranks[k])
			if k%2 == 0 {
				sum += ranks[k]
			} else {
				sum -= ranks[k]
			}
		}
		return w20T(kp, fmt.Sprintf("Um complexo de cadeias tem grupos de postos %v. Qual é a soma alternada \\(\\sum_k (-1)^k \\operatorname{rank} C_k\\)?", ranks),
			strconv.Itoa(sum), fmt.Sprintf("Some os postos pares e subtraia os ímpares: a soma alternada é %d.", sum), f)
	default:
		c := w20R(5, 20)
		r1 := w20R(0, c-1)
		r2 := w20R(0, c-r1)
		w20I(f, "c", c)
		w20I(f, "r1", r1)
		w20I(f, "r2", r2)
		b := c - r1 - r2
		return w20T(kp, fmt.Sprintf("Em um complexo de cadeias, \\(C_k\\) tem posto %d, a aplicação que entra nele tem posto %d e a aplicação que sai dele tem posto %d. Qual é o número de Betti \\(b_k\\)?", c, r1, r2),
			strconv.Itoa(b), fmt.Sprintf("A homologia é \\(\\ker/\\operatorname{im}\\), então \\(b_k=c_k-\\operatorname{rank} d_k-\\operatorname{rank} d_{k+1}=%d-%d-%d=%d\\).", c, r1, r2, b), f)
	}
}

func w20HomExactSequence(kp int) generator.Problem {
	f := map[string]string{}
	a := w20R(1, 30)
	c := w20R(1, 30)
	w20I(f, "a", a)
	w20I(f, "c", c)
	switch kp {
	case 1:
		b := a + c
		return w20T(kp, fmt.Sprintf("Uma sequência exata curta \\(0\\to A\\to B\\to C\\to 0\\) de espaços vetoriais de dimensão finita tem \\(\\dim A=%d\\) e \\(\\dim C=%d\\). Qual é \\(\\dim B\\)?", a, c),
			strconv.Itoa(b), fmt.Sprintf("A exatidão dá \\(\\dim B=\\dim A+\\dim C=%d+%d=%d\\).", a, c, b), f)
	case 2:
		b := a + c
		w20I(f, "b", b)
		return w20T(kp, fmt.Sprintf("Uma sequência exata curta \\(0\\to A\\to B\\to C\\to 0\\) tem \\(\\dim B=%d\\) e \\(\\dim A=%d\\). Qual é \\(\\dim C\\)?", b, a),
			strconv.Itoa(c), fmt.Sprintf("Reorganize \\(\\dim B=\\dim A+\\dim C\\) para obter \\(\\dim C=%d-%d=%d\\).", b, a, c), f)
	default:
		b := a + c
		w20I(f, "b", b)
		return w20T(kp, fmt.Sprintf("Uma sequência exata curta \\(0\\to A\\to B\\to C\\to 0\\) tem \\(\\dim B=%d\\) e \\(\\dim C=%d\\). Qual é \\(\\dim A\\)?", b, c),
			strconv.Itoa(a), fmt.Sprintf("Reorganize \\(\\dim B=\\dim A+\\dim C\\) para obter \\(\\dim A=%d-%d=%d\\).", b, c, a), f)
	}
}

func w20HomSnakeLemma(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w20R(1, 30)
		w20I(f, "k", k)
		terms := 3 * k
		return w20T(kp, fmt.Sprintf("A sequência exata longa de um par é escrita para %d graus consecutivos, três grupos por grau. Quantos grupos são exibidos?", k),
			strconv.Itoa(terms), fmt.Sprintf("Cada grau contribui com três grupos, então \\(3\\cdot %d=%d\\).", k, terms), f)
	case 2:
		n := w20R(5, 15)
		k := w20R(1, 4)
		w20I(f, "n", n)
		w20I(f, "k", k)
		degree := n - k
		return w20T(kp, fmt.Sprintf("Partindo de \\(H_{%d}\\), a aplicação de conexão é aplicada %d vezes. Qual grau é alcançado?", n, k),
			strconv.Itoa(degree), fmt.Sprintf("Cada aplicação de conexão diminui o grau em um, então \\(%d-%d=%d\\).", n, k, degree), f)
	default:
		k := w20R(1, 30)
		w20I(f, "k", k)
		maps := k
		return w20T(kp, fmt.Sprintf("Uma sequência exata longa é dividida em %d segmentos, cada um com uma aplicação de conexão. Quantas aplicações de conexão existem?", k),
			strconv.Itoa(maps), fmt.Sprintf("Uma aplicação de conexão por segmento dá %d.", maps), f)
	}
}

func w20HomFiveLemma(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(3, 40)
	w20I(f, "n", n)
	switch kp {
	case 1:
		objects := 2 * n
		return w20T(kp, fmt.Sprintf("Uma escada comutativa tem %d colunas, cada uma com um objeto superior e um inferior. Quantos objetos há no diagrama?", n),
			strconv.Itoa(objects), fmt.Sprintf("Duas linhas de %d objetos dão %d objetos.", n, objects), f)
	case 2:
		squares := n - 1
		return w20T(kp, fmt.Sprintf("Uma escada comutativa tem %d colunas de objetos. Quantas faces quadradas o diagrama tem?", n),
			strconv.Itoa(squares), fmt.Sprintf("Cada par adjacente de colunas forma um quadrado, então há \\(%d-1=%d\\).", n, squares), f)
	default:
		arrows := 2 * (n - 1)
		return w20T(kp, fmt.Sprintf("Uma escada comutativa tem %d colunas. Quantas setas horizontais ela contém?", n),
			strconv.Itoa(arrows), fmt.Sprintf("Cada uma das duas linhas tem %d setas, dando %d no total.", n-1, arrows), f)
	}
}

func w20HomKunneth(kp int) generator.Problem {
	f := map[string]string{}
	m, n := w20R(1, 10), w20R(1, 10)
	w20I(f, "m", m)
	w20I(f, "n", n)
	switch kp {
	case 1:
		b1 := m + n
		return w20T(kp, fmt.Sprintf("A fórmula de Kunneth dá a homologia de \\(T^{%d}\\times T^{%d}=T^{%d}\\). Qual é o seu primeiro número de Betti?", m, n, m+n),
			strconv.Itoa(b1), fmt.Sprintf("O primeiro número de Betti de \\(T^{m+n}\\) é \\(m+n=%d+%d=%d\\).", m, n, b1), f)
	case 2:
		total := 1 << (m + n)
		return w20T(kp, fmt.Sprintf("Qual é o posto total da homologia do toro \\(T^{%d}\\times T^{%d}\\)?", m, n),
			strconv.Itoa(total), fmt.Sprintf("O produto é \\(T^{%d}\\), cujos números de Betti somam \\(2^{%d}=%d\\).", m+n, m+n, total), f)
	default:
		b2 := w20Binom(m+n, 2)
		return w20T(kp, fmt.Sprintf("Qual é o segundo número de Betti do toro \\(T^{%d}\\times T^{%d}\\)?", m, n),
			strconv.Itoa(b2), fmt.Sprintf("O segundo número de Betti de \\(T^{%d}\\) é \\(\\binom{%d}{2}=%d\\).", m+n, m+n, b2), f)
	}
}

func w20HomUniversalCoefficient(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		r := w20R(1, 20)
		w20I(f, "r", r)
		return w20T(kp, fmt.Sprintf("Um espaço tem \\(H_n(X;\\mathbb{Z})\\cong\\mathbb{Z}^{%d}\\). Qual é o posto livre de \\(H^n(X;\\mathbb{Z})\\)?", r),
			strconv.Itoa(r), fmt.Sprintf("O teorema dos coeficientes universais preserva a parte livre, então o posto é %d.", r), f)
	case 2:
		k := w20R(2, 40)
		w20I(f, "k", k)
		return w20T(kp, fmt.Sprintf("Qual é a ordem do grupo \\(\\operatorname{Ext}(\\mathbb{Z}/%d\\mathbb{Z},\\mathbb{Z})\\)?", k),
			strconv.Itoa(k), fmt.Sprintf("A sequência dos coeficientes universais dá \\(\\operatorname{Ext}(\\mathbb{Z}/k,\\mathbb{Z})\\cong\\mathbb{Z}/k\\), de ordem \\(k=%d\\).", k), f)
	default:
		k := w20R(2, 40)
		w20I(f, "k", k)
		return w20T(kp, fmt.Sprintf("O espaço lenticular \\(L(%d,1)\\) tem \\(H_1\\cong\\mathbb{Z}/%d\\mathbb{Z}\\). Qual é a ordem de \\(H^2(L(%d,1);\\mathbb{Z})\\)?", k, k, k),
			strconv.Itoa(k), fmt.Sprintf("O teorema dos coeficientes universais coloca a torção de \\(H_1\\) em \\(H^2\\), então a ordem é %d.", k), f)
	}
}

func w20HomEulerPoincare(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 12)
		w20I(f, "n", n)
		chi := 1
		if n%2 == 0 {
			chi = 2
		}
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler \\(\\sum_k(-1)^k b_k\\) da esfera \\(S^{%d}\\)?", n),
			strconv.Itoa(chi), fmt.Sprintf("Apenas \\(b_0\\) e \\(b_n\\) são não nulos, então \\(\\chi=1+(-1)^n=%d\\) para \\(n=%d\\).", chi, n), f)
	case 2:
		n := w20R(1, 30)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler do toro \\(T^{%d}\\)?", n),
			"0", fmt.Sprintf("Os números de Betti de \\(T^{%d}\\) são \\(\\binom{%d}{k}\\), e sua soma alternada se anula.", n, n), f)
	default:
		g := w20R(1, 30)
		w20I(f, "g", g)
		chi := 2 - 2*g
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler da superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(chi), fmt.Sprintf("Seus números de Betti são \\(1, 2g, 1\\), então \\(\\chi=2-2g=2-2\\cdot %d=%d\\).", g, chi), f)
	}
}

func w20HomSphere(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(2, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Qual é o posto total \\(\\sum_k \\operatorname{rank} H_k(S^{%d};\\mathbb{Z})\\)?", n),
			"2", fmt.Sprintf("Apenas \\(H_0\\) e \\(H_{%d}\\) são não nulos, cada um de posto um, então o total é 2.", n), f)
	case 2:
		return w20T(kp, fmt.Sprintf("Qual é o posto de \\(H_{%d}(S^{%d};\\mathbb{Z})\\)?", n, n),
			"1", fmt.Sprintf("A homologia superior de uma %d-variedade conexa, fechada e orientável é \\(\\mathbb{Z}\\), de posto um.", n), f)
	default:
		chi := 1
		if n%2 == 0 {
			chi = 2
		}
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler de \\(S^{%d}\\)?", n),
			strconv.Itoa(chi), fmt.Sprintf("\\(\\chi(S^n)=1+(-1)^n\\), que é igual a %d para \\(n=%d\\).", chi, n), f)
	}
}

func w20HomProjective(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(2, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		summands := 1
		if n%2 == 1 {
			summands = 2
		}
		return w20T(kp, fmt.Sprintf("Quantas parcelas cíclicas infinitas \\(H_*(\\mathbb{RP}^{%d};\\mathbb{Z})\\) contém?", n),
			strconv.Itoa(summands), fmt.Sprintf("O grupo é \\(\\mathbb{Z}\\) em grau 0, e também \\(\\mathbb{Z}\\) em grau %d quando esse grau é ímpar; aqui a contagem é %d.", n, summands), f)
	case 2:
		chi := 0
		if n%2 == 0 {
			chi = 1
		}
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler de \\(\\mathbb{RP}^{%d}\\)?", n),
			strconv.Itoa(chi), fmt.Sprintf("A homologia racional se anula em graus positivos quando \\(n\\) é ímpar, então \\(\\chi\\) é %d para \\(n=%d\\).", chi, n), f)
	default:
		torsion := n / 2
		return w20T(kp, fmt.Sprintf("Quantas parcelas \\(\\mathbb{Z}/2\\mathbb{Z}\\) \\(H_*(\\mathbb{RP}^{%d};\\mathbb{Z})\\) contém?", n),
			strconv.Itoa(torsion), fmt.Sprintf("A torção aparece nos graus ímpares abaixo de %d, dando \\(\\lfloor %d/2\\rfloor=%d\\) parcelas.", n, n, torsion), f)
	}
}

func w20HomTorus(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(1, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Qual é o primeiro número de Betti do toro \\(T^{%d}\\)?", n),
			strconv.Itoa(n), fmt.Sprintf("O toro tem \\(n\\) direções circulares independentes, então \\(b_1=n=%d\\).", n), f)
	case 2:
		total := 1 << n
		return w20T(kp, fmt.Sprintf("Qual é o posto total de \\(H_*(T^{%d};\\mathbb{Z})\\)?", n),
			strconv.Itoa(total), fmt.Sprintf("Os números de Betti são \\(\\binom{n}{k}\\), cuja soma é \\(2^n=2^{%d}=%d\\).", n, total), f)
	default:
		b2 := w20Binom(n, 2)
		return w20T(kp, fmt.Sprintf("Qual é o segundo número de Betti de \\(T^{%d}\\)?", n),
			strconv.Itoa(b2), fmt.Sprintf("Escolha duas das %d direções circulares: \\(\\binom{%d}{2}=%d\\).", n, n, b2), f)
	}
}

// ----- knots -----

func w20KnotCrossing(kp int) generator.Problem {
	f := map[string]string{}
	p, q := w20KnotPair()
	w20I(f, "p", p)
	w20I(f, "q", q)
	switch kp {
	case 1:
		crossings := p*q - w20Max(p, q)
		return w20T(kp, fmt.Sprintf("Qual é o número de cruzamentos do nó tórico \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(crossings), fmt.Sprintf("Para \\(T(p,q)\\) o número de cruzamentos é \\(pq-\\max(p,q)=%d\\cdot %d-%d=%d\\).", p, q, w20Max(p, q), crossings), f)
	case 2:
		return w20T(kp, fmt.Sprintf("Qual é o número de cruzamentos do nó tórico \\(T(2,%d)\\)?", q),
			strconv.Itoa(q), fmt.Sprintf("\\(T(2,q)\\) é o nó tórico \\((2,q)\\) com número de cruzamentos \\(q=%d\\).", q), f)
	default:
		return w20T(kp, fmt.Sprintf("Qual é o número de cruzamentos do nó tórico \\(T(%d,2)\\)?", p),
			strconv.Itoa(p), fmt.Sprintf("\\(T(p,2)\\) tem número de cruzamentos \\(p=%d\\).", p), f)
	}
}

func w20KnotUnknotting(kp int) generator.Problem {
	f := map[string]string{}
	p, q := w20KnotPair()
	w20I(f, "p", p)
	w20I(f, "q", q)
	switch kp {
	case 1:
		u := (p - 1) * (q - 1) / 2
		return w20T(kp, fmt.Sprintf("Qual é o número de desenlaçamento do nó tórico \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(u), fmt.Sprintf("Para \\(T(p,q)\\) o número de desenlaçamento é \\((p-1)(q-1)/2=%d\\).", u), f)
	case 2:
		u := (q - 1) / 2
		return w20T(kp, fmt.Sprintf("Qual é o número de desenlaçamento de \\(T(2,%d)\\)?", q),
			strconv.Itoa(u), fmt.Sprintf("Substitua \\(p=2\\): \\((2-1)(%d-1)/2=%d\\).", q, u), f)
	default:
		u := q - 1
		return w20T(kp, fmt.Sprintf("Qual é o número de desenlaçamento de \\(T(3,%d)\\)?", q),
			strconv.Itoa(u), fmt.Sprintf("Substitua \\(p=3\\): \\((3-1)(%d-1)/2=%d\\).", q, u), f)
	}
}

func w20KnotSeifertGenus(kp int) generator.Problem {
	f := map[string]string{}
	p, q := w20KnotPair()
	w20I(f, "p", p)
	w20I(f, "q", q)
	switch kp {
	case 1:
		g := (p - 1) * (q - 1) / 2
		return w20T(kp, fmt.Sprintf("Qual é o gênero de Seifert do nó toroidal \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(g), fmt.Sprintf("O gênero é \\((p-1)(q-1)/2=%d\\).", g), f)
	case 2:
		g := (q - 1) / 2
		return w20T(kp, fmt.Sprintf("Qual é o gênero de Seifert de \\(T(2,%d)\\)?", q),
			strconv.Itoa(g), fmt.Sprintf("Com \\(p=2\\), o gênero é \\((2-1)(%d-1)/2=%d\\).", q, g), f)
	default:
		twice := (p - 1) * (q - 1)
		return w20T(kp, fmt.Sprintf("Para \\(T(%d,%d)\\), qual é o dobro do gênero de Seifert?", p, q),
			strconv.Itoa(twice), fmt.Sprintf("O dobro do gênero é \\((p-1)(q-1)=%d\\).", twice), f)
	}
}

func w20KnotAlexander(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		p, q := w20KnotPair()
		w20I(f, "p", p)
		w20I(f, "q", q)
		degree := (p - 1) * (q - 1)
		return w20T(kp, fmt.Sprintf("Qual é o grau do polinômio de Alexander de \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(degree), fmt.Sprintf("O polinômio de Alexander tem grau \\((p-1)(q-1)=%d\\).", degree), f)
	case 2:
		q := w20R(2, 13)
		w20I(f, "q", q)
		degree := q - 1
		return w20T(kp, fmt.Sprintf("Qual é o grau do polinômio de Alexander de \\(T(2,%d)\\)?", q),
			strconv.Itoa(degree), fmt.Sprintf("Com \\(p=2\\), o grau é \\((2-1)(%d-1)=%d\\).", q, degree), f)
	default:
		d1, d2 := w20R(1, 12), w20R(1, 12)
		w20I(f, "d1", d1)
		w20I(f, "d2", d2)
		sum := d1 + d2
		return w20T(kp, fmt.Sprintf("Dois nós têm polinômios de Alexander de graus %d e %d. Qual é o grau do polinômio de Alexander da soma conexa deles?", d1, d2),
			strconv.Itoa(sum), fmt.Sprintf("Os polinômios de Alexander se multiplicam, então seus graus se somam: \\(%d+%d=%d\\).", d1, d2, sum), f)
	}
}

func w20KnotSkein(kp int) generator.Problem {
	f := map[string]string{}
	c := w20R(3, 20)
	w20I(f, "c", c)
	switch kp {
	case 1:
		states := 1 << c
		return w20T(kp, fmt.Sprintf("Uma árvore de skein suaviza cada cruzamento de duas maneiras. Um diagrama tem %d cruzamentos. Quantas folhas a árvore tem?", c),
			strconv.Itoa(states), fmt.Sprintf("Cada cruzamento dobra o número de folhas: \\(2^{%d}=%d\\).", c, states), f)
	case 2:
		k := w20R(0, c)
		w20I(f, "k", k)
		terms := w20Binom(c, k)
		return w20T(kp, fmt.Sprintf("Em uma árvore de skein com %d cruzamentos, quantas folhas têm exatamente %d cruzamentos suavizados de uma maneira?", c, k),
			strconv.Itoa(terms), fmt.Sprintf("Escolha quais %d dos %d cruzamentos são suavizados dessa maneira: \\(\\binom{%d}{%d}=%d\\).", k, c, c, k, terms), f)
	default:
		nodes := (1 << c) - 1
		return w20T(kp, fmt.Sprintf("Uma árvore de skein binária completa tem %d níveis de cruzamentos. Quantos nós internos ela contém?", c),
			strconv.Itoa(nodes), fmt.Sprintf("Uma árvore binária completa com \\(2^{%d}\\) folhas tem \\(2^{%d}-1=%d\\) nós internos.", c, c, nodes), f)
	}
}

func w20KnotTorusKnot(kp int) generator.Problem {
	f := map[string]string{}
	p, q := w20KnotPair()
	w20I(f, "p", p)
	w20I(f, "q", q)
	switch kp {
	case 1:
		braid := w20Min(p, q)
		return w20T(kp, fmt.Sprintf("Qual é o índice de trança do nó toroidal \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(braid), fmt.Sprintf("O índice de trança de \\(T(p,q)\\) é \\(\\min(p,q)=%d\\).", braid), f)
	case 2:
		crossings := p*q - w20Max(p, q)
		return w20T(kp, fmt.Sprintf("Quantos cruzamentos tem o diagrama padrão de \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(crossings), fmt.Sprintf("Os cruzamentos são \\(pq-\\max(p,q)=%d\\).", crossings), f)
	default:
		g := (p - 1) * (q - 1) / 2
		return w20T(kp, fmt.Sprintf("Qual é o gênero de \\(T(%d,%d)\\)?", p, q),
			strconv.Itoa(g), fmt.Sprintf("O gênero é \\((p-1)(q-1)/2=%d\\).", g), f)
	}
}

func w20KnotConnectedSum(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		g1, g2 := w20R(1, 8), w20R(1, 8)
		w20I(f, "g1", g1)
		w20I(f, "g2", g2)
		g := g1 + g2
		return w20T(kp, fmt.Sprintf("Nós de gêneros %d e %d são somados por soma conexa. Qual é o gênero do resultado?", g1, g2),
			strconv.Itoa(g), fmt.Sprintf("O gênero é aditivo sob soma conexa: \\(%d+%d=%d\\).", g1, g2, g), f)
	case 2:
		c1, c2 := w20R(3, 20), w20R(3, 20)
		w20I(f, "c1", c1)
		w20I(f, "c2", c2)
		c := c1 + c2
		return w20T(kp, fmt.Sprintf("Nós com números de cruzamentos %d e %d são somados por soma conexa. Qual é o número de cruzamentos do resultado?", c1, c2),
			strconv.Itoa(c), fmt.Sprintf("O número de cruzamentos é aditivo para somas conexas de nós: \\(%d+%d=%d\\).", c1, c2, c), f)
	default:
		d1, d2 := w20R(1, 12), w20R(1, 12)
		w20I(f, "d1", d1)
		w20I(f, "d2", d2)
		d := d1 + d2
		return w20T(kp, fmt.Sprintf("Polinômios de Alexander de graus %d e %d são multiplicados sob soma conexa. Qual é o grau do produto?", d1, d2),
			strconv.Itoa(d), fmt.Sprintf("Os graus se somam quando os polinômios se multiplicam: \\(%d+%d=%d\\).", d1, d2, d), f)
	}
}

func w20KnotBracket(kp int) generator.Problem {
	f := map[string]string{}
	c := w20R(3, 20)
	w20I(f, "c", c)
	switch kp {
	case 1:
		states := 1 << c
		return w20T(kp, fmt.Sprintf("O colchete de Kauffman é uma soma de estados sobre suavizações. Um diagrama com %d cruzamentos tem quantos estados?", c),
			strconv.Itoa(states), fmt.Sprintf("Duas escolhas por cruzamento dão \\(2^{%d}=%d\\) estados.", c, states), f)
	case 2:
		p, n := w20R(0, 12), w20R(0, 12)
		w20I(f, "P", p)
		w20I(f, "N", n)
		writhe := p - n
		return w20T(kp, fmt.Sprintf("Um diagrama tem %d cruzamentos positivos e %d negativos. Qual é sua torção (writhe)?", p, n),
			strconv.Itoa(writhe), fmt.Sprintf("A torção é positivos menos negativos: \\(%d-%d=%d\\).", p, n, writhe), f)
	default:
		p, n := w20R(0, 12), w20R(0, 12)
		w20I(f, "P", p)
		w20I(f, "N", n)
		return w20T(kp, fmt.Sprintf("Um diagrama tem %d cruzamentos positivos e %d negativos. Quantos cruzamentos ele tem no total?", p, n),
			strconv.Itoa(p+n), fmt.Sprintf("O total é a soma das duas contagens: \\(%d+%d=%d\\).", p, n, p+n), f)
	}
}

func w20KnotWrithe(kp int) generator.Problem {
	f := map[string]string{}
	p, n := w20R(0, 15), w20R(0, 15)
	w20I(f, "P", p)
	w20I(f, "N", n)
	switch kp {
	case 1:
		writhe := p - n
		return w20T(kp, fmt.Sprintf("Um diagrama de nó tem %d cruzamentos positivos e %d negativos. Qual é a sua torção (writhe)?", p, n),
			strconv.Itoa(writhe), fmt.Sprintf("A torção é \\(P-N=%d-%d=%d\\).", p, n, writhe), f)
	case 2:
		total := p + n
		return w20T(kp, fmt.Sprintf("Um diagrama de nó tem %d cruzamentos positivos e %d negativos. Quantos cruzamentos há no total?", p, n),
			strconv.Itoa(total), fmt.Sprintf("Some as duas contagens: \\(%d+%d=%d\\).", p, n, total), f)
	default:
		k := w20R(1, 10)
		w20I(f, "k", k)
		writhe := p + k - n
		return w20T(kp, fmt.Sprintf("Um diagrama tem %d cruzamentos positivos e %d negativos. Adicionando %d laçadas positivas de Reidemeister I, qual é a torção resultante?", p, n, k),
			strconv.Itoa(writhe), fmt.Sprintf("Cada laçada positiva acrescenta um: \\(%d+%d-%d=%d\\).", p, k, n, writhe), f)
	}
}

func w20KnotLinking(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 12)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("Qual é o número de enlaçamento do enlace toroidal \\(T(2,2\\cdot %d)\\)?", n),
			strconv.Itoa(n), fmt.Sprintf("O enlace toroidal \\((2,2n)\\) tem número de enlaçamento \\(n=%d\\).", n), f)
	case 2:
		l := w20R(-6, 6)
		p := w20R(0, 12)
		n := p - 2*l
		if n < 0 {
			n = 0
			p = 2 * l
			if p < 0 {
				p = 0
				l = 0
			}
		}
		w20I(f, "P", p)
		w20I(f, "N", n)
		w20I(f, "L", l)
		return w20T(kp, fmt.Sprintf("Um diagrama de enlace de duas componentes tem %d cruzamentos positivos e %d negativos entre as componentes. Qual é o seu número de enlaçamento?", p, n),
			strconv.Itoa(l), fmt.Sprintf("O número de enlaçamento é metade da soma com sinal: \\((P-N)/2=(%d-%d)/2=%d\\).", p, n, l), f)
	default:
		n := w20R(0, 12)
		l := w20R(-5, 5)
		w20I(f, "N", n)
		w20I(f, "L", l)
		p := n + 2*l
		return w20T(kp, fmt.Sprintf("Um diagrama de enlace tem %d cruzamentos negativos e \\(P\\) positivos entre componentes, com número de enlaçamento %d. Qual é \\(P\\)?", n, l),
			strconv.Itoa(p), fmt.Sprintf("Resolva \\((P-N)/2=L\\): \\(P=N+2L=%d+2\\cdot %d=%d\\).", n, l, p), f)
	}
}

// ----- geometric group theory -----

func w20GeoCayley(kp int) generator.Problem {
	f := map[string]string{}
	n, k := w20R(3, 30), w20R(1, 6)
	w20I(f, "n", n)
	w20I(f, "k", k)
	switch kp {
	case 1:
		degree := 2 * k
		return w20T(kp, fmt.Sprintf("O grafo de Cayley de \\(\\mathbb{Z}/%d\\mathbb{Z}\\) usa %d geradores e seus inversos, sem gerador de ordem dois. Qual é o seu grau?", n, k),
			strconv.Itoa(degree), fmt.Sprintf("Cada gerador contribui com dois vizinhos, então o grau é \\(2k=2\\cdot %d=%d\\).", k, degree), f)
	case 2:
		return w20T(kp, fmt.Sprintf("Quantos vértices tem o grafo de Cayley de \\(\\mathbb{Z}/%d\\mathbb{Z}\\) com %d geradores?", n, k),
			strconv.Itoa(n), fmt.Sprintf("O grafo de Cayley tem um vértice por elemento do grupo, então tem %d vértices.", n), f)
	default:
		edges := n * k
		return w20T(kp, fmt.Sprintf("O grafo de Cayley de \\(\\mathbb{Z}/%d\\mathbb{Z}\\) com %d pares de geradores fechados por inverso tem quantas arestas?", n, k),
			strconv.Itoa(edges), fmt.Sprintf("O grau é \\(2k\\) em %d vértices, então a contagem de arestas é \\(n\\cdot 2k/2=nk=%d\\cdot %d=%d\\).", n, n, k, edges), f)
	}
}

func w20GeoGrowth(kp int) generator.Problem {
	f := map[string]string{}
	k := w20R(2, 30)
	w20I(f, "k", k)
	switch kp {
	case 1:
		words := 2 * k
		return w20T(kp, fmt.Sprintf("O grupo livre \\(F_{%d}\\) tem %d geradores. Quantas palavras reduzidas de comprimento 1 existem?", k, k),
			strconv.Itoa(words), fmt.Sprintf("Cada um dos %d geradores e seu inverso dá uma palavra, então \\(2\\cdot %d=%d\\).", k, k, words), f)
	case 2:
		words := 2 * k * (2*k - 1)
		return w20T(kp, fmt.Sprintf("Quantas palavras reduzidas de comprimento 2 tem o grupo livre \\(F_{%d}\\)?", k),
			strconv.Itoa(words), fmt.Sprintf("Após a primeira letra, o inverso da letra anterior é proibido, restando \\(2k-1\\) escolhas: \\(2\\cdot %d\\cdot %d=%d\\).", k, 2*k-1, words), f)
	default:
		rate := 2*k - 1
		return w20T(kp, fmt.Sprintf("O número de palavras reduzidas de comprimento \\(n\\) em \\(F_{%d}\\) cresce como \\(C\\lambda^n\\). Qual é \\(\\lambda\\)?", k),
			strconv.Itoa(rate), fmt.Sprintf("Cada passo tem \\(2k-1\\) escolhas, então a taxa de crescimento é \\(2\\cdot %d-1=%d\\).", k, rate), f)
	}
}

func w20GeoQuasiIsometry(kp int) generator.Problem {
	f := map[string]string{}
	n, k := w20R(1, 12), w20R(2, 30)
	w20I(f, "n", n)
	w20I(f, "k", k)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("O subgrupo \\(%d\\mathbb{Z}\\) tem índice finito em \\(\\mathbb{Z}\\). Qual é esse índice?", n),
			strconv.Itoa(n), fmt.Sprintf("O quociente \\(\\mathbb{Z}/%d\\mathbb{Z}\\) tem %d elementos, então o índice é %d.", n, n, n), f)
	case 2:
		return w20T(kp, fmt.Sprintf("O grupo \\(\\mathbb{Z}^{%d}\\) é quase-isométrico a \\(\\mathbb{R}^{%d}\\). Qual é a dimensão da quase-isometria?", n, n),
			strconv.Itoa(n), fmt.Sprintf("A dimensão é preservada por quase-isometria, então é %d.", n), f)
	default:
		return w20T(kp, fmt.Sprintf("A árvore regular \\(T_{%d}\\) tem %d ramos em cada vértice. Qual é o seu fator de ramificação?", k, k),
			strconv.Itoa(k), fmt.Sprintf("Cada vértice tem %d vizinhos além daquele de onde veio, então o fator de ramificação é %d.", k, k), f)
	}
}

func w20GeoEnds(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 30)
		w20I(f, "n", n)
		ends := 1
		if n == 1 {
			ends = 2
		}
		return w20T(kp, fmt.Sprintf("Quantas pontas tem \\(\\mathbb{Z}^{%d}\\)?", n),
			strconv.Itoa(ends), fmt.Sprintf("Uma reta tem duas pontas, enquanto \\(\\mathbb{Z}^n\\) para \\(n\\ge 2\\) tem uma; aqui \\(n=%d\\), então a resposta é %d.", n, ends), f)
	case 2:
		k := w20R(2, 30)
		w20I(f, "k", k)
		ends := 2 * k
		return w20T(kp, fmt.Sprintf("Quantas pontas tem o grupo livre \\(F_{%d}\\)?", k),
			strconv.Itoa(ends), fmt.Sprintf("Um grupo livre de posto \\(k\\ge 2\\) tem \\(2k\\) pontas, então \\(2\\cdot %d=%d\\).", k, ends), f)
	default:
		m, n := w20R(1, 8), w20R(1, 8)
		w20I(f, "m", m)
		w20I(f, "n", n)
		ends := 1
		if m+n == 1 {
			ends = 2
		}
		return w20T(kp, fmt.Sprintf("Quantos fins tem \\(\\mathbb{Z}^{%d}\\times\\mathbb{Z}^{%d}\\)?", m, n),
			strconv.Itoa(ends), fmt.Sprintf("O produto é \\(\\mathbb{Z}^{%d}\\), que tem %d fim(ns).", m+n, ends), f)
	}
}

func w20GeoSvarcMilnor(kp int) generator.Problem {
	f := map[string]string{}
	m, n := w20R(1, 20), w20R(1, 20)
	w20I(f, "m", m)
	w20I(f, "n", n)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Qual é o grau de crescimento de \\(\\mathbb{Z}^{%d}\\)?", m),
			strconv.Itoa(m), fmt.Sprintf("Uma bola de raio \\(r\\) em \\(\\mathbb{Z}^{%d}\\) tem cerca de \\(r^{%d}\\) pontos, então o grau de crescimento é %d.", m, m, m), f)
	case 2:
		degree := m + n
		return w20T(kp, fmt.Sprintf("Qual é o grau de crescimento de \\(\\mathbb{Z}^{%d}\\times\\mathbb{Z}^{%d}\\)?", m, n),
			strconv.Itoa(degree), fmt.Sprintf("O produto é \\(\\mathbb{Z}^{%d}\\), de grau de crescimento \\(%d+%d=%d\\).", m+n, m, n, degree), f)
	default:
		return w20T(kp, fmt.Sprintf("\\(\\mathbb{Z}^{%d}\\) é quase-isométrico a \\(\\mathbb{R}^{n}\\) apenas para um valor de \\(n\\). Qual é esse valor?", m),
			strconv.Itoa(m), fmt.Sprintf("Uma quase-isometria preserva a dimensão, então \\(\\mathbb{Z}^{%d}\\) corresponde a \\(\\mathbb{R}^{%d}\\), e o valor é %d.", m, m, m), f)
	}
}

func w20GeoHyperbolic(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(2, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		dim := n - 1
		return w20T(kp, fmt.Sprintf("A fronteira visual do espaço hiperbólico \\(\\mathbb{H}^{%d}\\) é uma esfera. Qual é a sua dimensão?", n),
			strconv.Itoa(dim), fmt.Sprintf("A fronteira de \\(\\mathbb{H}^n\\) é \\(S^{n-1}\\), de dimensão \\(n-1=%d\\).", dim), f)
	case 2:
		rate := n - 1
		return w20T(kp, fmt.Sprintf("Os volumes das bolas em \\(\\mathbb{H}^{%d}\\) crescem exponencialmente. Qual é o expoente \\(\\lambda\\) em \\(\\operatorname{Vol}(B_r)\\sim e^{\\lambda r}\\)?", n),
			strconv.Itoa(rate), fmt.Sprintf("O expoente de crescimento do volume de \\(\\mathbb{H}^n\\) é \\(n-1=%d\\).", rate), f)
	default:
		dim := n - 1
		return w20T(kp, fmt.Sprintf("Qual é a dimensão de recobrimento da esfera fronteira de \\(\\mathbb{H}^{%d}\\)?", n),
			strconv.Itoa(dim), fmt.Sprintf("A fronteira é \\(S^{%d}\\), cuja dimensão de recobrimento é %d.", n-1, dim), f)
	}
}

func w20GeoBoundary(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 12)
		w20I(f, "n", n)
		dim := n - 1
		return w20T(kp, fmt.Sprintf("A fronteira visual de \\(\\mathbb{H}^{%d}\\) é uma esfera. Qual é a sua dimensão?", n),
			strconv.Itoa(dim), fmt.Sprintf("A fronteira é \\(S^{%d}\\), então a dimensão é %d.", n-1, dim), f)
	case 2:
		n := w20R(1, 30)
		w20I(f, "n", n)
		ends := 1
		if n == 1 {
			ends = 2
		}
		return w20T(kp, fmt.Sprintf("Quantos fins a fronteira de \\(\\mathbb{Z}^{%d}\\) detecta?", n),
			strconv.Itoa(ends), fmt.Sprintf("O número de fins de \\(\\mathbb{Z}^{%d}\\) é %d.", n, ends), f)
	default:
		m, n := w20R(1, 8), w20R(1, 8)
		w20I(f, "m", m)
		w20I(f, "n", n)
		ends := 1
		if m+n == 1 {
			ends = 2
		}
		return w20T(kp, fmt.Sprintf("Quantos fins tem \\(\\mathbb{Z}^{%d}\\times\\mathbb{Z}^{%d}\\)?", m, n),
			strconv.Itoa(ends), fmt.Sprintf("O produto é \\(\\mathbb{Z}^{%d}\\), com %d fim(ns).", m+n, ends), f)
	}
}

func w20GeoDehn(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 30)
		w20I(f, "n", n)
		degree := 1
		return w20T(kp, fmt.Sprintf("A função de Dehn de \\(\\mathbb{Z}^{%d}\\) é linear. Qual é o seu grau polinomial?", n),
			strconv.Itoa(degree), "A função de Dehn de um grupo hiperbólico, e de \\(\\mathbb{Z}\\), é linear, de grau 1.", f)
	case 2:
		n := w20R(2, 30)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("Qual é o grau polinomial da função de Dehn de \\(\\mathbb{Z}^{%d}\\)?", n),
			"2", fmt.Sprintf("Para \\(n\\ge 2\\), \\(\\mathbb{Z}^n\\) tem função de Dehn quadrática, de grau 2; aqui \\(n=%d\\).", n), f)
	default:
		c := w20R(1, 30)
		w20I(f, "c", c)
		return w20T(kp, fmt.Sprintf("Um grupo hiperbólico tem função de Dehn limitada por %d n. Qual é o seu grau polinomial?", c),
			"1", fmt.Sprintf("Uma cota linear \\(%d n\\) tem grau 1.", c), f)
	}
}

func w20GeoAmenable(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 30)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("\\(\\mathbb{Z}^{%d}\\) é ameno? Digite 1 para sim e 0 para não.", n),
			"1", "Todo grupo abeliano é ameno, e \\(\\mathbb{Z}^n\\) é abeliano.", f)
	case 2:
		k := w20R(2, 30)
		w20I(f, "k", k)
		return w20T(kp, fmt.Sprintf("O grupo livre \\(F_{%d}\\) é ameno? Digite 1 para sim e 0 para não.", k),
			"0", "Um grupo livre de posto pelo menos dois contém um subgrupo livre sobre dois geradores, e \\(F_2\\) não é ameno.", f)
	default:
		m, k := w20R(1, 12), w20R(2, 12)
		w20I(f, "m", m)
		w20I(f, "k", k)
		return w20T(kp, fmt.Sprintf("\\(\\mathbb{Z}^{%d}\\times F_{%d}\\) é ameno? Digite 1 para sim e 0 para não.", m, k),
			"0", "Um grupo que contém \\(F_2\\) não é ameno, e \\(F_k\\) para \\(k\\ge 2\\) contém uma cópia de \\(F_2\\).", f)
	}
}

func w20GeoPropertyT(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 30)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("\\(\\mathbb{Z}^{%d}\\) tem a propriedade (T)? Digite 1 para sim e 0 para não.", n),
			"0", "Grupos abelianos não têm a propriedade (T); eles têm vetores quase invariantes para suas representações regulares.", f)
	case 2:
		n := w20R(3, 30)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("\\(\\mathrm{SL}(%d,\\mathbb{Z})\\) tem a propriedade (T)? Digite 1 para sim e 0 para não.", n),
			"1", fmt.Sprintf("Para \\(n\\ge 3\\), \\(\\mathrm{SL}(n,\\mathbb{Z})\\) tem a propriedade (T); aqui \\(n=%d\\).", n), f)
	default:
		n := w20R(2, 24)
		w20I(f, "n", n)
		return w20T(kp, fmt.Sprintf("Um grupo finito de ordem %d tem a propriedade (T)? Digite 1 para sim e 0 para não.", n),
			"1", "Todo grupo finito tem a propriedade (T), pois sua representação regular não possui vetores quase invariantes.", f)
	}
}
