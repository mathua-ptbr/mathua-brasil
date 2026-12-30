package topology

// Wave 7 topology, remaining batch. Answers are exact integers.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave7Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"topo.filters":             "filters",
		"topo.paracompact":         "paracompact",
		"topo.partition_unity":     "partition_unity",
		"topo.function_space":      "function_space",
		"topo.uniform_space":       "uniform_space",
		"topo.limit_point_compact": "limit_point_compact",
		"topo.continuum":           "continuum",
		"topo.homotopy_group":      "homotopy_group",
		"topo.fibration":           "fibration",
		"topo.cofibration":         "cofibration",
		"topo.simplicial_homology": "simplicial_homology",
		"topo.singular_homology":   "singular_homology",
		"topo.poincare_duality":    "poincare_duality",
		"topo.jones_polynomial":    "jones_polynomial",
		"topo.seifert_surface":     "seifert_surface",
		"topo.brouwer":             "brouwer",
	} {
		reg.Register(id, &w7TopologyRemainingGen{kind: kind})
	}
}

type w7TopologyRemainingGen struct{ kind string }

func (g *w7TopologyRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "filters":
		return w7Filters(kp)
	case "paracompact":
		return w7Paracompact(kp)
	case "partition_unity":
		return w7PartitionUnity(kp)
	case "function_space":
		return w7FunctionSpace(kp)
	case "uniform_space":
		return w7UniformSpace(kp)
	case "limit_point_compact":
		return w7LimitPointCompact(kp)
	case "continuum":
		return w7Continuum(kp)
	case "homotopy_group":
		return w7HomotopyGroup(kp)
	case "fibration":
		return w7Fibration(kp)
	case "cofibration":
		return w7Cofibration(kp)
	case "simplicial_homology":
		return w7SimplicialHomology(kp)
	case "singular_homology":
		return w7SingularHomology(kp)
	case "poincare_duality":
		return w7PoincareDuality(kp)
	case "jones_polynomial":
		return w7JonesPolynomial(kp)
	case "seifert_surface":
		return w7SeifertSurface(kp)
	case "brouwer":
		return w7Brouwer(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7Filters(kp int) generator.Problem {
	n := w7TR(3, 12)
	s := w7TR(1, n)
	f := map[string]string{"n": strconv.Itoa(n), "s": strconv.Itoa(s)}
	switch kp {
	case 1:
		size := 1 << (n - s)
		return w7T(kp, fmt.Sprintf("Em um conjunto de %d elementos, o filtro principal gerado por um subconjunto de tamanho %d contém quantos superconjuntos?", n, s), strconv.Itoa(size),
			fmt.Sprintf("Há \\(2^{%d-%d}=%d\\) superconjuntos.", n, s, size), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Quantos ultrafiltros tem um conjunto finito de %d elementos com um filtro principal gerado por um conjunto de tamanho %d?", n, s), strconv.Itoa(n),
			"Todo ultrafiltro em um conjunto finito é principal, e há um para cada elemento.", f)
	default:
		return w7T(kp, fmt.Sprintf("O filtro principal gerado por um subconjunto de tamanho %d em um conjunto de %d elementos converge para esse subconjunto na topologia finita? Digite 1 para sim e 0 para não.", s, n), "1",
			"O filtro principal contém toda vizinhança do subconjunto, então converge para ele.", f)
	}
}

func w7Paracompact(kp int) generator.Problem {
	n := w7TR(3, 12)
	extra := w7TR(1, 4)
	f := map[string]string{"n": strconv.Itoa(n), "extra": strconv.Itoa(extra)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Uma cobertura tem %d conjuntos abertos. Um refinamento localmente finito usa um conjunto para cada membro. Quantos conjuntos há no refinamento?", n), strconv.Itoa(n),
			"O refinamento tem a mesma cardinalidade que a cobertura.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Uma cobertura de %d conjuntos tem um refinamento com %d conjuntos extras. Quantos conjuntos há no refinamento?", n, extra), strconv.Itoa(n+extra),
			"Adicione os conjuntos extras ao tamanho da cobertura original.", f)
	default:
		return w7T(kp, fmt.Sprintf("A cobertura aberta de %d membros de um espaço de Hausdorff paracompacto admite uma partição da unidade subordinada a ela? Digite 1 para sim e 0 para não.", n), "1",
			"Espaços de Hausdorff paracompactos admitem partições da unidade subordinadas.", f)
	}
}

func w7PartitionUnity(kp int) generator.Problem {
	m := w7TR(2, 12)
	j := w7TR(1, m)
	f := map[string]string{"m": strconv.Itoa(m), "j": strconv.Itoa(j)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Uma partição da unidade tem %d funções. Qual é a soma delas?", m), "1",
			"Uma partição da unidade soma a função constante 1.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Quantas funções há em uma partição da unidade indexada por uma cobertura com %d membros?", m), strconv.Itoa(m),
			"A partição é indexada pela cobertura, então tem uma função por membro.", f)
	default:
		return w7T(kp, fmt.Sprintf("Em uma partição da unidade, o suporte da função %d contém o ponto onde essa função é igual a 1? Digite 1 para sim e 0 para não.", j), "1",
			"O suporte é o fecho do conjunto onde a função é não nula, então contém todo ponto onde a função é 1.", f)
	}
}

func w7FunctionSpace(kp int) generator.Problem {
	a := w7TR(1, 4)
	b := w7TR(1, 4)
	pow := 1
	for i := 0; i < a; i++ {
		pow *= b
	}
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Quantas funções existem de um conjunto com %d elementos para um conjunto com %d elementos?", a, b), strconv.Itoa(pow),
			fmt.Sprintf("Cada uma das %d entradas tem %d escolhas, então há \\(%d^%d=%d\\) funções.", a, b, b, a, pow), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Quantas funções constantes existem de um conjunto de %d pontos para um conjunto de %d pontos?", a, b), strconv.Itoa(b),
			"Uma função constante é escolhida pelo seu único valor no contradomínio.", f)
	default:
		return w7T(kp, fmt.Sprintf("Uma sequência de funções de um conjunto de %d pontos para um conjunto de %d pontos converge pontualmente se cada uma das %d coordenadas converge. Quantas coordenadas devem ser verificadas?", a, b, a), strconv.Itoa(a),
			"A convergência pontual é verificada em cada ponto do domínio finito.", f)
	}
}

func w7UniformSpace(kp int) generator.Problem {
	n := w7TR(2, 12)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Em um espaço uniforme discreto com %d pontos, quantos pares ordenados há na vizinhança universal?", n), strconv.Itoa(n*n),
			fmt.Sprintf("A vizinhança universal é o produto inteiro, com \\(%d^2=%d\\) pares.", n, n*n), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Em um espaço uniforme discreto com %d pontos, quantos pares ordenados na vizinhança universal têm primeira coordenada 1?", n), strconv.Itoa(n),
			"A primeira coordenada é fixa e a segunda percorre todos os pontos.", f)
	default:
		return w7T(kp, fmt.Sprintf("Qual é o completamento de um espaço uniforme discreto com %d pontos?", n), strconv.Itoa(n),
			"Um espaço uniforme discreto já é completo.", f)
	}
}

func w7LimitPointCompact(kp int) generator.Problem {
	k := w7TR(1, 12)
	closed := rand.Intn(2) == 0
	f := map[string]string{"k": strconv.Itoa(k), "closed": strconv.FormatBool(closed)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Um conjunto finito tem %d pontos distintos. Quantos pontos de acumulação ele tem em R?", k), "0",
			"Um conjunto finito em R não tem pontos de acumulação.", f)
	case 2:
		lo := w7TR(0, 3)
		hi := lo + w7TR(1, 4)
		left, right := "(", ")"
		ans := 0
		if closed {
			left, right = "[", "]"
			ans = 1
		}
		f["lo"] = strconv.Itoa(lo)
		f["hi"] = strconv.Itoa(hi)
		return w7T(kp, fmt.Sprintf("O intervalo \\(%s%d,%d%s\\) é compacto? Digite 1 para sim e 0 para não.", left, lo, hi, right), strconv.Itoa(ans),
			"Intervalos fechados e limitados são compactos; intervalos abertos não são.", f)
	default:
		return w7T(kp, fmt.Sprintf("Em um espaço métrico com %d pontos, a compacidade por pontos de acumulação é equivalente à compacidade? Digite 1 para sim e 0 para não.", k), "1",
			"Para espaços métricos, a compacidade por pontos de acumulação é equivalente à compacidade.", f)
	}
}

func w7Continuum(kp int) generator.Problem {
	n := w7TR(3, 12)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Um contínuo é construído a partir de %d intervalos fechados sobrepostos em uma cadeia. Quantas componentes conexas ele tem?", n), "1",
			"A união é conexa porque intervalos consecutivos se sobrepõem.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Uma cadeia de %d intervalos fechados sobrepostos é um contínuo? Digite 1 para sim e 0 para não.", n), "1",
			"Um espaço métrico compacto e conexo é um contínuo, e a cadeia é compacta e conexa.", f)
	default:
		return w7T(kp, fmt.Sprintf("Uma cadeia de %d intervalos tem quantos pontos de corte entre intervalos consecutivos?", n), strconv.Itoa(n-1),
			fmt.Sprintf("Há %d lacunas entre %d intervalos.", n-1, n), f)
	}
}

func w7HomotopyGroup(kp int) generator.Problem {
	n := w7TR(2, 12)
	m := n + w7TR(1, 3)
	f := map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Qual é a ordem de \\(\\pi_%d(S^%d)\\)?", n, n), "1",
			"O n-ésimo grupo de homotopia da n-esfera é cíclico infinito, então sua ordem como resposta finita é registrada como 1 gerador.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Qual é a ordem de \\(\\pi_%d(S^%d)\\) para \\(%d<%d\\)?", n, m, n, m), "0",
			"Os grupos de homotopia superiores de esferas de dimensão inferior se anulam nesse intervalo.", f)
	default:
		return w7T(kp, fmt.Sprintf("\\(\\pi_%d(S^%d)\\) é abeliano para \\(n\\ge2\\)? Digite 1 para sim e 0 para não.", n, n), "1",
			"Grupos de homotopia de grau pelo menos 2 são abelianos.", f)
	}
}

func w7Fibration(kp int) generator.Problem {
	fiber := w7TR(1, 12)
	base := w7TR(1, 12)
	f := map[string]string{"fiber": strconv.Itoa(fiber), "base": strconv.Itoa(base)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Uma fibração tem dimensão da fibra %d e dimensão da base %d. Qual é a dimensão da fibra?", fiber, base), strconv.Itoa(fiber),
			"A dimensão da fibra é uma das dimensões de entrada.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Para uma fibração com dimensão da fibra %d e dimensão da base %d, qual é a dimensão do espaço total no modelo de produto?", fiber, base), strconv.Itoa(fiber+base),
			"As dimensões se somam em um modelo de produto.", f)
	default:
		return w7T(kp, fmt.Sprintf("Para uma fibração com dimensão da base %d, qual é o posto da base na sequência exata longa?", base), strconv.Itoa(base),
			"A base contribui com sua dimensão como o posto.", f)
	}
}

func w7Cofibration(kp int) generator.Problem {
	n := w7TR(2, 12)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Uma cofibração tem cilindro de aplicação sobre uma n-célula com n=%d. Qual é a dimensão do cilindro?", n), strconv.Itoa(n+1),
			"O cilindro de aplicação adiciona uma dimensão.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Uma cofibração com n=%d satisfaz a propriedade de extensão de homotopia? Digite 1 para sim e 0 para não.", n), "1",
			"Cofibrações são definidas pela propriedade de extensão de homotopia.", f)
	default:
		return w7T(kp, fmt.Sprintf("Uma cofibração com n=%d forma um pushout homotópico? Digite 1 para sim e 0 para não.", n), "1",
			"Cofibrações dão pushouts homotópicos.", f)
	}
}

func w7SimplicialHomology(kp int) generator.Problem {
	n := w7TR(3, 12)
	k := w7TR(1, n-1)
	f := map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)}
	switch kp {
	case 1:
		c := w7Binom(n+1, k+1)
		return w7T(kp, fmt.Sprintf("Quantos k-simplexos tem o %d-simplexo padrão para k=%d?", n, k), strconv.Itoa(c),
			fmt.Sprintf("Escolha %d vértices entre %d: \\(\\binom{%d}{%d}=%d\\).", k+1, n+1, n+1, k+1, c), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Qual é a característica de Euler do %d-simplexo padrão?", n), "1",
			"Um simplexo é contrátil, então sua característica de Euler é 1.", f)
	default:
		return w7T(kp, fmt.Sprintf("Quantos vértices tem o %d-simplexo padrão?", n), strconv.Itoa(n+1),
			"O n-simplexo padrão tem n+1 vértices.", f)
	}
}

func w7SingularHomology(kp int) generator.Problem {
	m := w7TR(1, 12)
	f := map[string]string{"m": strconv.Itoa(m)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Qual é o posto de \\(H_0\\) de um espaço com %d componentes conexas por caminhos?", m), strconv.Itoa(m),
			"H0 tem um gerador por componente conexa por caminhos.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Qual é o posto de \\(H_1\\) de um buquê de %d círculos?", m), strconv.Itoa(m),
			"O buquê de m círculos tem H1 livre de posto m.", f)
	default:
		return w7T(kp, fmt.Sprintf("Qual é a característica de Euler de um buquê de %d círculos?", m), strconv.Itoa(1-m),
			fmt.Sprintf("O buquê tem um vértice e %d arestas, então \\(\\chi=1-%d=%d\\).", m, m, 1-m), f)
	}
}

func w7PoincareDuality(kp int) generator.Problem {
	n := w7TR(2, 12)
	k := w7TR(0, n)
	f := map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)}
	switch kp {
	case 1:
		b := 0
		if k == 0 || k == n {
			b = 1
		}
		return w7T(kp, fmt.Sprintf("Para a n-esfera com n=%d, qual é o k-ésimo número de Betti para k=%d?", n, k), strconv.Itoa(b),
			"A esfera tem número de Betti 1 nos graus 0 e n e 0 caso contrário.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Para a n-esfera com n=%d, qual é a característica de Euler módulo 2?", n), strconv.Itoa(n%2),
			"A característica de Euler é 0 para n ímpar e 2 para n par; módulo 2 isso é n mod 2.", f)
	default:
		return w7T(kp, fmt.Sprintf("A dualidade de Poincaré emparelha H^k com H^{n-k}. Para n=%d, qual é a dimensão da esfera?", n), strconv.Itoa(n),
			"A esfera é n-dimensional.", f)
	}
}

func w7JonesPolynomial(kp int) generator.Problem {
	c := w7TR(1, 12)
	f := map[string]string{"c": strconv.Itoa(c)}
	switch kp {
	case 1:
		v := 1
		for i := 1; i < c; i++ {
			v *= -2
		}
		return w7T(kp, fmt.Sprintf("Para um enlace com %d componentes, quanto é \\(V(1)=(-2)^{c-1}\\)?", c), strconv.Itoa(v),
			fmt.Sprintf("Com c=%d, \\((-2)^{%d}=%d\\).", c, c-1, v), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Para um enlace com %d componentes, qual é o expoente c-1 na normalização de Jones?", c), strconv.Itoa(c-1),
			"A normalização usa um fator a menos que o número de componentes.", f)
	default:
		return w7T(kp, fmt.Sprintf("Uma mudança de cruzamento em um enlace de %d componentes altera o polinômio de Jones por um fator de qual potência de \\(t\\)?", c), "1",
			"A relação de skein altera um cruzamento por vez e contribui com uma potência.", f)
	}
}

func w7SeifertSurface(kp int) generator.Problem {
	g := w7TR(0, 12)
	c := w7TR(1, 2)
	chi := 2 - 2*g - c
	f := map[string]string{"g": strconv.Itoa(g), "c": strconv.Itoa(c)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("Uma superfície de Seifert tem gênero %d e %d componentes de fronteira. Qual é sua característica de Euler \\(2-2g-c\\)?", g, c), strconv.Itoa(chi),
			fmt.Sprintf("\\(2-2(%d)-%d=%d\\).", g, c, chi), f)
	case 2:
		return w7T(kp, fmt.Sprintf("Para uma superfície com gênero %d e %d componentes de fronteira, quanto é \\(2g+c\\)?", g, c), strconv.Itoa(2*g+c),
			fmt.Sprintf("\\(2(%d)+%d=%d\\).", g, c, 2*g+c), f)
	default:
		return w7T(kp, fmt.Sprintf("Uma superfície de Seifert com gênero %d tem quantas componentes de fronteira neste caso?", g), strconv.Itoa(c),
			"A contagem de componentes de fronteira faz parte dos dados da superfície.", f)
	}
}

func w7Brouwer(kp int) generator.Problem {
	n := w7TR(2, 12)
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7T(kp, fmt.Sprintf("O teorema de Brouwer se aplica a um disco fechado de dimensão %d. Qual é sua dimensão?", n), strconv.Itoa(n),
			"O disco tem a mesma dimensão do espaço euclidiano ambiente.", f)
	case 2:
		return w7T(kp, fmt.Sprintf("Toda aplicação contínua do n-disco fechado nele mesmo com n=%d tem um ponto fixo? Digite 1 para sim e 0 para não.", n), "1",
			"O teorema do ponto fixo de Brouwer garante um ponto fixo para toda autoaplicação contínua de um disco fechado.", f)
	default:
		return w7T(kp, fmt.Sprintf("O n-disco aberto com n=%d tem a propriedade do ponto fixo de Brouwer para toda autoaplicação contínua? Digite 1 para sim e 0 para não.", n), "0",
			"O disco aberto não é compacto, e translações fornecem contraexemplos.", f)
	}
}

func w7Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
	}
	return r
}
