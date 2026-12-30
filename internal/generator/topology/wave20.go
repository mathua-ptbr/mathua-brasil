package topology

// Wave 20 topology, first batch: surfaces and smooth manifolds. Every answer is
// an integer computed from the parameters published in Facts, so
// wave20_test.go can rebuild the formula without trusting the generator.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave20(reg *generator.Registry) {
	reg.Register("topo.surface.connected_sum", &w20Family{gen: w20SurfConnectedSum})
	reg.Register("topo.surface.crosscap", &w20Family{gen: w20SurfCrosscap})
	reg.Register("topo.surface.handle", &w20Family{gen: w20SurfHandle})
	reg.Register("topo.surface.euler", &w20Family{gen: w20SurfEuler})
	reg.Register("topo.surface.punctured", &w20Family{gen: w20SurfPunctured})
	reg.Register("topo.surface.boundary", &w20Family{gen: w20SurfBoundary})
	reg.Register("topo.surface.double_cover", &w20Family{gen: w20SurfDoubleCover})
	reg.Register("topo.surface.genus_formula", &w20Family{gen: w20SurfGenusFormula})
	reg.Register("topo.surface.boundary_connect", &w20Family{gen: w20SurfBoundaryConnect})
	reg.Register("topo.surface.triangulation", &w20Family{gen: w20SurfTriangulation})
	reg.Register("topo.diff.tangent_bundle", &w20Family{gen: w20DiffTangentBundle})
	reg.Register("topo.diff.vector_field", &w20Family{gen: w20DiffVectorField})
	reg.Register("topo.diff.critical_point", &w20Family{gen: w20DiffCriticalPoint})
	reg.Register("topo.diff.morse", &w20Family{gen: w20DiffMorse})
	reg.Register("topo.diff.sard", &w20Family{gen: w20DiffSard})
	reg.Register("topo.diff.transversality", &w20Family{gen: w20DiffTransversality})
	reg.Register("topo.diff.whitney", &w20Family{gen: w20DiffWhitney})
	reg.Register("topo.diff.tubular", &w20Family{gen: w20DiffTubular})
	reg.Register("topo.diff.degree", &w20Family{gen: w20DiffDegree})
	reg.Register("topo.diff.flow", &w20Family{gen: w20DiffFlow})
	registerWave20Rest(reg)
}

type w20Family struct {
	gen func(kp int) generator.Problem
}

func (g *w20Family) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return g.gen(kp)
}

func w20T(kp int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: kp}
}

func w20I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w20R(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w20ChiOrientable(g int) int { return 2 - 2*g }

func w20ChiNonorientable(k int) int { return 2 - k }

func w20Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

// ----- surfaces -----

func w20SurfConnectedSum(kp int) generator.Problem {
	f := map[string]string{}
	g1, g2 := w20R(1, 9), w20R(1, 9)
	w20I(f, "g1", g1)
	w20I(f, "g2", g2)
	switch kp {
	case 1:
		chi := 2 - 2*(g1+g2)
		return w20T(kp, fmt.Sprintf("Duas superfícies fechadas orientáveis têm gêneros %d e %d. Qual é a característica de Euler da soma conexa delas?", g1, g2),
			strconv.Itoa(chi), fmt.Sprintf("A soma conexa satisfaz \\(\\chi(S_1 \\# S_2)=\\chi(S_1)+\\chi(S_2)-2\\). Com \\(\\chi=2-2g\\) para cada superfície, os gêneros se somam: \\(\\chi=2-2(%d+%d)=%d\\).", g1, g2, chi), f)
	case 2:
		chi1, chi2 := 2-2*g1, 2-2*g2
		w20I(f, "chi1", chi1)
		w20I(f, "chi2", chi2)
		chi := chi1 + chi2 - 2
		return w20T(kp, fmt.Sprintf("Uma superfície com \\(\\chi=%d\\) é colada a outra com \\(\\chi=%d\\) por uma soma conexa. Qual é a característica de Euler do resultado?", chi1, chi2),
			strconv.Itoa(chi), fmt.Sprintf("A soma conexa remove um disco de cada superfície antes de colar, então \\(\\chi=\\chi_1+\\chi_2-2=%d+%d-2=%d\\).", chi1, chi2, chi), f)
	default:
		genus := g1 + g2
		return w20T(kp, fmt.Sprintf("Uma superfície de gênero %d é somada conexamente a uma de gênero %d. Qual é o gênero do resultado?", g1, g2),
			strconv.Itoa(genus), fmt.Sprintf("A soma conexa adiciona os gêneros orientáveis: \\(%d+%d=%d\\).", g1, g2, genus), f)
	}
}

func w20SurfCrosscap(kp int) generator.Problem {
	f := map[string]string{}
	k := w20R(1, 20)
	w20I(f, "k", k)
	switch kp {
	case 1:
		chi := 2 - k
		return w20T(kp, fmt.Sprintf("A superfície não orientável \\(N_{%d}\\) é a soma conexa de %d planos projetivos. Qual é a sua característica de Euler?", k, k),
			strconv.Itoa(chi), fmt.Sprintf("Uma soma conexa de \\(k\\) planos projetivos tem \\(\\chi=2-k=2-%d=%d\\).", k, chi), f)
	case 2:
		chi := 2 - k
		w20I(f, "chi", chi)
		return w20T(kp, fmt.Sprintf("Uma soma conexa de planos projetivos tem característica de Euler %d. Quantos planos projetivos ela contém?", chi),
			strconv.Itoa(k), fmt.Sprintf("Resolva \\(2-k=%d\\), então \\(k=2-%d=%d\\).", chi, chi, k), f)
	default:
		genus := k - 1
		return w20T(kp, fmt.Sprintf("Qual é o gênero do recobrimento duplo orientável de \\(N_{%d}\\), a soma conexa de %d planos projetivos?", k, k),
			strconv.Itoa(genus), fmt.Sprintf("O recobrimento duplo orientável de \\(N_k\\) é a superfície orientável de gênero \\(k-1=%d-1=%d\\).", k, genus), f)
	}
}

func w20SurfHandle(kp int) generator.Problem {
	f := map[string]string{}
	g := w20R(1, 15)
	w20I(f, "g", g)
	switch kp {
	case 1:
		oneHandles := 2 * g
		return w20T(kp, fmt.Sprintf("Uma superfície fechada orientável de gênero %d é construída a partir de uma 0-alça, algumas 1-alças e uma 2-alça. Quantas 1-alças são necessárias?", g),
			strconv.Itoa(oneHandles), fmt.Sprintf("Cada alça adiciona um ao gênero e contribui com duas 1-alças, então \\(2g=2\\cdot %d=%d\\).", g, oneHandles), f)
	case 2:
		total := 2*g + 2
		return w20T(kp, fmt.Sprintf("Uma decomposição em alças de gênero %d usa uma 0-alça, \\(2g\\) 1-alças e uma 2-alça. Quantas alças há no total?", g),
			strconv.Itoa(total), fmt.Sprintf("O total é \\(1+2g+1=2g+2=2\\cdot %d+2=%d\\).", g, total), f)
	default:
		chi := 1 - 2*g
		return w20T(kp, fmt.Sprintf("Uma superfície é construída a partir de uma 0-alça e %d 1-alças, sem 2-alça. Qual é a sua característica de Euler?", 2*g),
			strconv.Itoa(chi), fmt.Sprintf("As alças contribuem com sinal: \\(\\chi=1-(2g)=1-%d=%d\\).", 2*g, chi), f)
	}
}

func w20SurfEuler(kp int) generator.Problem {
	f := map[string]string{}
	g := w20R(1, 20)
	w20I(f, "g", g)
	switch kp {
	case 1:
		chi := 2 - 2*g
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler da superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(chi), fmt.Sprintf("Para uma superfície orientável fechada de gênero \\(g\\), \\(\\chi=2-2g=2-2\\cdot %d=%d\\).", g, chi), f)
	case 2:
		chi := 2 - 2*g
		w20I(f, "chi", chi)
		return w20T(kp, fmt.Sprintf("Uma superfície orientável fechada tem característica de Euler %d. Qual é o seu gênero?", chi),
			strconv.Itoa(g), fmt.Sprintf("Resolva \\(2-2g=%d\\), então \\(g=(2-%d)/2=%d\\).", chi, chi, g), f)
	default:
		b1 := 2 * g
		return w20T(kp, fmt.Sprintf("Qual é o primeiro número de Betti \\(b_1\\) da superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(b1), fmt.Sprintf("O primeiro número de Betti de uma superfície de gênero \\(g\\) é \\(2g=2\\cdot %d=%d\\).", g, b1), f)
	}
}

func w20SurfPunctured(kp int) generator.Problem {
	f := map[string]string{}
	g, p := w20R(0, 8), w20R(1, 30)
	w20I(f, "g", g)
	w20I(f, "p", p)
	switch kp {
	case 1:
		chi := 2 - 2*g - p
		return w20T(kp, fmt.Sprintf("Uma superfície orientável de gênero %d tem %d puncturas. Qual é a sua característica de Euler?", g, p),
			strconv.Itoa(chi), fmt.Sprintf("Cada punctura diminui \\(\\chi\\) em uma unidade: \\(\\chi=2-2g-p=2-2\\cdot %d-%d=%d\\).", g, p, chi), f)
	case 2:
		b1 := 2*g + p - 1
		return w20T(kp, fmt.Sprintf("Uma superfície orientável de gênero %d com %d puncturas se retrai a um buquê de círculos. Qual é o primeiro número de Betti?", g, p),
			strconv.Itoa(b1), fmt.Sprintf("Com \\(H_2=0\\), \\(\\chi=1-b_1\\), então \\(b_1=2g+p-1=2\\cdot %d+%d-1=%d\\).", g, p, b1), f)
	default:
		chi := 2 - p
		return w20T(kp, fmt.Sprintf("A esfera é punctada em %d pontos. Qual é a característica de Euler da superfície punctada?", p),
			strconv.Itoa(chi), fmt.Sprintf("Uma esfera tem \\(\\chi=2\\) e cada uma das %d puncturas subtrai uma unidade, resultando em \\(2-%d=%d\\).", p, p, chi), f)
	}
}

func w20SurfBoundary(kp int) generator.Problem {
	f := map[string]string{}
	g, b := w20R(0, 8), w20R(1, 12)
	w20I(f, "g", g)
	w20I(f, "b", b)
	switch kp {
	case 1:
		chi := 2 - 2*g - b
		return w20T(kp, fmt.Sprintf("Uma superfície orientável de gênero %d tem %d componentes de fronteira. Qual é a sua característica de Euler?", g, b),
			strconv.Itoa(chi), fmt.Sprintf("As componentes de fronteira subtraem como puncturas: \\(\\chi=2-2g-b=2-2\\cdot %d-%d=%d\\).", g, b, chi), f)
	case 2:
		b1 := 2*g + b - 1
		return w20T(kp, fmt.Sprintf("Uma superfície orientável de gênero %d com %d componentes de fronteira tem o tipo de homotopia de um buquê de círculos. Qual é o seu primeiro número de Betti?", g, b),
			strconv.Itoa(b1), fmt.Sprintf("Como \\(\\chi=1-b_1\\) para esta superfície, \\(b_1=2g+b-1=2\\cdot %d+%d-1=%d\\).", g, b, b1), f)
	default:
		chi := 2 - b
		return w20T(kp, fmt.Sprintf("Uma esfera tem %d discos abertos removidos. Qual é a característica de Euler da superfície com fronteira resultante?", b),
			strconv.Itoa(chi), fmt.Sprintf("Cada disco removido diminui \\(\\chi\\) em uma unidade, então \\(\\chi=2-b=2-%d=%d\\).", b, chi), f)
	}
}

func w20SurfDoubleCover(kp int) generator.Problem {
	f := map[string]string{}
	k := w20R(1, 20)
	w20I(f, "k", k)
	switch kp {
	case 1:
		genus := k - 1
		return w20T(kp, fmt.Sprintf("Qual é o gênero do recobrimento duplo orientável da superfície não orientável \\(N_{%d}\\)?", k),
			strconv.Itoa(genus), fmt.Sprintf("O recobrimento duplo de \\(N_k\\) é orientável de gênero \\(k-1=%d-1=%d\\).", k, genus), f)
	case 2:
		chi := 4 - 2*k
		return w20T(kp, fmt.Sprintf("A superfície não orientável \\(N_{%d}\\) tem característica de Euler \\(2-%d\\). Qual é a característica de Euler do seu recobrimento duplo orientável?", k, k),
			strconv.Itoa(chi), fmt.Sprintf("Um recobrimento duplo multiplica \\(\\chi\\) por dois: \\(2(2-k)=4-2\\cdot %d=%d\\).", k, chi), f)
	default:
		genus := k
		return w20T(kp, fmt.Sprintf("O recobrimento duplo orientável de uma superfície não orientável tem gênero %d. Quantos planos projetivos formam a superfície original?", genus),
			strconv.Itoa(k), fmt.Sprintf("O recobrimento de \\(N_k\\) tem gênero \\(k-1\\), então \\(k=%d+1=%d\\).", genus, k), f)
	}
}

func w20SurfGenusFormula(kp int) generator.Problem {
	f := map[string]string{}
	g, k := w20R(0, 8), w20R(1, 12)
	w20I(f, "g", g)
	w20I(f, "k", k)
	switch kp {
	case 1:
		chi := 2 - 2*g - k
		return w20T(kp, fmt.Sprintf("A superfície orientável de gênero %d é somada conexa com \\(N_{%d}\\). Qual é a característica de Euler do resultado?", g, k),
			strconv.Itoa(chi), fmt.Sprintf("Use \\(\\chi_1+\\chi_2-2=(2-2g)+(2-k)-2=2-2g-k=2-2\\cdot %d-%d=%d\\).", g, k, chi), f)
	case 2:
		genus := 2*g + k
		return w20T(kp, fmt.Sprintf("A superfície orientável de gênero %d é somada conexa com a soma conexa de %d planos projetivos. Qual é o gênero não orientável do resultado?", g, k),
			strconv.Itoa(genus), fmt.Sprintf("A soma é não orientável com gênero \\(2g+k=2\\cdot %d+%d=%d\\).", g, k, genus), f)
	default:
		chi := 2 - k
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler da soma conexa de %d planos projetivos?", k),
			strconv.Itoa(chi), fmt.Sprintf("Cada plano projetivo contribui com um crosscap, então \\(\\chi=2-k=2-%d=%d\\).", k, chi), f)
	}
}

func w20SurfBoundaryConnect(kp int) generator.Problem {
	f := map[string]string{}
	g1, g2 := w20R(1, 8), w20R(1, 8)
	b1, b2 := w20R(1, 4), w20R(1, 4)
	w20I(f, "g1", g1)
	w20I(f, "g2", g2)
	w20I(f, "b1", b1)
	w20I(f, "b2", b2)
	switch kp {
	case 1:
		chi1, chi2 := 2-2*g1-b1, 2-2*g2-b2
		w20I(f, "chi1", chi1)
		w20I(f, "chi2", chi2)
		chi := chi1 + chi2 - 1
		return w20T(kp, fmt.Sprintf("Duas superfícies com fronteira têm \\(\\chi=%d\\) e \\(\\chi=%d\\). Elas são unidas por uma soma conexa de fronteira. Qual é a característica de Euler?", chi1, chi2),
			strconv.Itoa(chi), fmt.Sprintf("Uma soma conexa de fronteira cola um intervalo de fronteira de cada uma, então \\(\\chi=\\chi_1+\\chi_2-1=%d+%d-1=%d\\).", chi1, chi2, chi), f)
	case 2:
		genus := g1 + g2
		return w20T(kp, fmt.Sprintf("Uma superfície de gênero %d com bordo é conectada por bordo a uma superfície de gênero %d com bordo. Qual é o gênero do resultado?", g1, g2),
			strconv.Itoa(genus), fmt.Sprintf("A soma conexa por bordo adiciona os gêneros: \\(%d+%d=%d\\).", g1, g2, genus), f)
	default:
		chi := 2 - 2*g1 - b1
		return w20T(kp, fmt.Sprintf("Qual é a característica de Euler de uma superfície orientável de gênero %d com %d componentes de bordo?", g1, b1),
			strconv.Itoa(chi), fmt.Sprintf("Use \\(\\chi=2-2g-b=2-2\\cdot %d-%d=%d\\).", g1, b1, chi), f)
	}
}

func w20SurfTriangulation(kp int) generator.Problem {
	f := map[string]string{}
	g := w20R(0, 6)
	chi := 2 - 2*g
	w20I(f, "g", g)
	w20I(f, "chi", chi)
	switch kp {
	case 1:
		v := w20R(5, 40)
		w20I(f, "V", v)
		edges := 3 * (v - chi)
		return w20T(kp, fmt.Sprintf("Uma superfície orientável fechada de característica de Euler %d é triangulada com %d vértices e cada face é um triângulo. Quantas arestas tem a triangulação?", chi, v),
			strconv.Itoa(edges), fmt.Sprintf("Como \\(3F=2E\\), substituindo em \\(V-E+F=\\chi\\) obtém-se \\(E=3(V-\\chi)=3(%d-%d)=%d\\).", v, chi, edges), f)
	case 2:
		v := w20R(5, 40)
		w20I(f, "V", v)
		faces := 2 * (v - chi)
		return w20T(kp, fmt.Sprintf("Uma triangulação de uma superfície com \\(\\chi=%d\\) tem %d vértices e todas as faces triangulares. Quantas faces existem?", chi, v),
			strconv.Itoa(faces), fmt.Sprintf("De \\(3F=2E\\) e \\(V-E+F=\\chi\\) obtém-se \\(F=2(V-\\chi)=2(%d-%d)=%d\\).", v, chi, faces), f)
	default:
		start := 4 - chi
		if start < 4 {
			start = 4
		}
		t := start + w20R(0, 15)
		v := t + chi
		w20I(f, "V", v)
		edges := 3 * t
		w20I(f, "E", edges)
		return w20T(kp, fmt.Sprintf("Uma superfície triangulada com \\(\\chi=%d\\) tem %d arestas. Quantos vértices tem a triangulação?", chi, edges),
			strconv.Itoa(v), fmt.Sprintf("As faces triangulares dão \\(E=3(V-\\chi)\\), logo \\(V=E/3+\\chi=%d/3+%d=%d\\).", edges, chi, v), f)
	}
}

// ----- differential topology -----

func w20DiffTangentBundle(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(1, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Qual é o posto do fibrado tangente \\(TM\\) de uma variedade suave %d-dimensional?", n),
			strconv.Itoa(n), fmt.Sprintf("A fibra \\(T_pM\\) é um espaço vetorial %d-dimensional, então o fibrado tem posto %d.", n, n), f)
	case 2:
		dim := 2 * n
		return w20T(kp, fmt.Sprintf("O fibrado tangente de uma variedade suave %d-dimensional é ele próprio uma variedade suave. Qual é a sua dimensão?", n),
			strconv.Itoa(dim), fmt.Sprintf("O espaço total tem dimensão \\(2n=2\\cdot %d=%d\\).", n, dim), f)
	default:
		dim := 2*n - 1
		return w20T(kp, fmt.Sprintf("Qual é a dimensão do fibrado tangente unitário de uma variedade suave %d-dimensional?", n),
			strconv.Itoa(dim), fmt.Sprintf("O fibrado tangente unitário é um fibrado de esferas de posto \\(n-1\\), então sua dimensão total é \\(n+(n-1)=2n-1=2\\cdot %d-1=%d\\).", n, dim), f)
	}
}

func w20DiffVectorField(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(2, 12)
		w20I(f, "n", n)
		index := 1 + (n % 2)
		if n%2 == 0 {
			index = 2
		} else {
			index = 0
		}
		// chi(S^n) = 1 + (-1)^n: 2 in even dimensions, 0 in odd.
		return w20T(kp, fmt.Sprintf("Qual é a soma dos índices dos zeros de um campo vetorial genérico na esfera \\(S^{%d}\\)?", n),
			strconv.Itoa(index), fmt.Sprintf("Pelo teorema de Poincaré-Hopf a soma dos índices é igual a \\(\\chi(S^n)=1+(-1)^n\\), que é %d para \\(n=%d\\).", index, n), f)
	case 2:
		sources, saddles := w20R(1, 8), w20R(1, 8)
		w20I(f, "sources", sources)
		w20I(f, "saddles", saddles)
		sum := sources - saddles
		return w20T(kp, fmt.Sprintf("Um campo vetorial em uma superfície fechada tem %d zeros de índice 1 e %d zeros de índice -1, e nenhum outro zero. Qual é a soma dos índices?", sources, saddles),
			strconv.Itoa(sum), fmt.Sprintf("Some os índices: \\(%d\\cdot 1+%d\\cdot(-1)=%d\\).", sources, saddles, sum), f)
	default:
		g := w20R(1, 30)
		w20I(f, "g", g)
		sum := 2 - 2*g
		return w20T(kp, fmt.Sprintf("Qual é a soma dos índices dos zeros de um campo vetorial genérico na superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(sum), fmt.Sprintf("A soma dos índices é igual a \\(\\chi=2-2g=2-2\\cdot %d=%d\\).", g, sum), f)
	}
}

func w20DiffCriticalPoint(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 20)
		w20I(f, "n", n)
		count := 1 << n
		return w20T(kp, fmt.Sprintf("Qual é o número mínimo de pontos críticos de uma função de Morse no toro \\(T^{%d}\\)?", n),
			strconv.Itoa(count), fmt.Sprintf("Uma função de Morse em \\(T^n\\) tem pelo menos \\(2^n\\) pontos críticos, um para cada célula do toro, então \\(2^{%d}=%d\\).", n, count), f)
	case 2:
		g := w20R(1, 30)
		w20I(f, "g", g)
		count := 2*g + 2
		return w20T(kp, fmt.Sprintf("Qual é o número mínimo de pontos críticos de uma função de Morse na superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(count), fmt.Sprintf("Tal superfície precisa de pelo menos \\(2g+2\\) pontos críticos, um máximo, um mínimo e dois pontos de sela por alça: \\(2\\cdot %d+2=%d\\).", g, count), f)
	default:
		n := w20R(2, 30)
		w20I(f, "n", n)
		count := 2
		return w20T(kp, fmt.Sprintf("Qual é o número mínimo de pontos críticos da função altura na esfera \\(S^{%d}\\)?", n),
			strconv.Itoa(count), "Uma função altura em uma esfera tem um máximo e um mínimo, então o mínimo é 2.", f)
	}
}

func w20DiffMorse(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w20R(1, 20)
		w20I(f, "n", n)
		total := 1 << n
		return w20T(kp, fmt.Sprintf("Qual é a soma dos números de Betti do toro \\(T^{%d}\\)?", n),
			strconv.Itoa(total), fmt.Sprintf("Os números de Betti de \\(T^n\\) são \\(\\binom{n}{k}\\), cuja soma é \\(2^n=2^{%d}=%d\\).", n, total), f)
	case 2:
		g := w20R(1, 30)
		w20I(f, "g", g)
		total := 2 + 2*g
		return w20T(kp, fmt.Sprintf("Qual é a soma dos números de Betti da superfície orientável fechada de gênero %d?", g),
			strconv.Itoa(total), fmt.Sprintf("Os números de Betti são \\(1, 2g, 1\\), cuja soma é \\(2+2g=2+2\\cdot %d=%d\\).", g, total), f)
	default:
		n := w20R(1, 20)
		w20I(f, "n", n)
		count := n + 1
		return w20T(kp, fmt.Sprintf("Uma função de Morse em uma variedade compacta %d-dimensional satisfaz as desigualdades de Morse em quantos graus?", n),
			strconv.Itoa(count), fmt.Sprintf("Há uma desigualdade para cada grau de 0 a %d, então há %d.", n, count), f)
	}
}

func w20DiffSard(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(2, 30)
	w20I(f, "n", n)
	switch kp {
	case 1:
		m := w20R(1, n)
		w20I(f, "m", m)
		dim := m - 1
		return w20T(kp, fmt.Sprintf("Uma aplicação suave \\(f:\\mathbb{R}^{%d}\\to\\mathbb{R}^{%d}\\) tem conjunto crítico de dimensão no máximo %d. Qual é a maior dimensão possível do seu conjunto de valores críticos?", m, n, dim),
			strconv.Itoa(dim), fmt.Sprintf("O teorema de Sard permite que os valores críticos tenham dimensão no máximo \\(m-1=%d-1=%d\\).", m, dim), f)
	case 2:
		m := w20R(1, n)
		w20I(f, "m", m)
		codim := n - m + 1
		return w20T(kp, fmt.Sprintf("Para uma aplicação suave \\(f:\\mathbb{R}^{%d}\\to\\mathbb{R}^{%d}\\), o conjunto dos valores críticos tem medida nula. Qual é a sua codimensão no contradomínio?", m, n),
			strconv.Itoa(codim), fmt.Sprintf("A imagem tem dimensão no máximo \\(m-1\\), então a codimensão é pelo menos \\(n-(m-1)=%d-%d+1=%d\\).", n, m, codim), f)
	default:
		dim := n
		return w20T(kp, fmt.Sprintf("Para uma aplicação suave \\(f:\\mathbb{R}^{%d}\\to\\mathbb{R}^{%d}\\), o teorema de Sard diz que o conjunto dos valores críticos tem medida nula. Qual é a dimensão do espaço de chegada?", n, n),
			strconv.Itoa(dim), fmt.Sprintf("O contradomínio é \\(\\mathbb{R}^{%d}\\), de dimensão %d.", n, n), f)
	}
}

func w20DiffTransversality(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(4, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		a := w20R(1, n-1)
		b := w20R(1, n-1)
		w20I(f, "a", a)
		w20I(f, "b", b)
		dim := a + b - n
		if dim < 0 {
			dim = 0
		}
		return w20T(kp, fmt.Sprintf("As subvariedades \\(A\\) e \\(B\\) de dimensões %d e %d se intersectam transversalmente em uma variedade de dimensão %d. Qual é a dimensão esperada de \\(A\\cap B\\)?", a, b, n),
			strconv.Itoa(dim), fmt.Sprintf("A transversalidade dá \\(\\dim(A\\cap B)=\\dim A+\\dim B-n=%d+%d-%d=%d\\), e um valor negativo significa que a interseção genérica é vazia.", a, b, n, dim), f)
	case 2:
		a := w20R(1, n-1)
		w20I(f, "a", a)
		codim := n - a
		return w20T(kp, fmt.Sprintf("Uma subvariedade \\(A\\) de dimensão %d está contida em uma variedade de dimensão %d. Qual é a sua codimensão?", a, n),
			strconv.Itoa(codim), fmt.Sprintf("A codimensão é \\(n-\\dim A=%d-%d=%d\\).", n, a, codim), f)
	default:
		a := w20R(1, n-1)
		b := w20R(1, n-1)
		w20I(f, "a", a)
		w20I(f, "b", b)
		codim := 2*n - a - b
		return w20T(kp, fmt.Sprintf("Subvariedades de dimensões %d e %d em uma variedade de dimensão %d se intersectam transversalmente. Qual é a codimensão da interseção delas?", a, b, n),
			strconv.Itoa(codim), fmt.Sprintf("As codimensões se somam: \\((n-a)+(n-b)=2n-a-b=2\\cdot %d-%d-%d=%d\\).", n, a, b, codim), f)
	}
}

func w20DiffWhitney(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(1, 12)
	w20I(f, "n", n)
	switch kp {
	case 1:
		dim := 2 * n
		return w20T(kp, fmt.Sprintf("Pelo teorema de imersão de Whitney, toda variedade suave de dimensão %d se mergulha em algum espaço euclidiano. Qual é a dimensão de mergulho garantida?", n),
			strconv.Itoa(dim), fmt.Sprintf("O teorema garante um mergulho em \\(\\mathbb{R}^{2n}\\), aqui \\(\\mathbb{R}^{%d}\\).", dim), f)
	case 2:
		dim := 2*n - 1
		return w20T(kp, fmt.Sprintf("Pelo teorema de imersão de Whitney, toda variedade suave de dimensão %d se imerge em algum espaço euclidiano. Qual é a dimensão de imersão garantida?", n),
			strconv.Itoa(dim), fmt.Sprintf("O teorema garante uma imersão em \\(\\mathbb{R}^{2n-1}\\), aqui \\(\\mathbb{R}^{%d}\\).", dim), f)
	default:
		codim := n
		return w20T(kp, fmt.Sprintf("Uma variedade suave de dimensão %d é mergulhada em \\(\\mathbb{R}^{2n}\\) pelo teorema de Whitney. Qual é a sua codimensão nesse mergulho?", n),
			strconv.Itoa(codim), fmt.Sprintf("A codimensão é \\(2n-n=n=%d\\).", codim), f)
	}
}

func w20DiffTubular(kp int) generator.Problem {
	f := map[string]string{}
	m := w20R(1, 8)
	n := m + w20R(1, 4)
	w20I(f, "m", m)
	w20I(f, "n", n)
	switch kp {
	case 1:
		rank := n - m
		return w20T(kp, fmt.Sprintf("Uma subvariedade de dimensão %d está contida em uma variedade de dimensão %d. Qual é o posto do seu fibrado normal?", m, n),
			strconv.Itoa(rank), fmt.Sprintf("O fibrado normal tem posto igual à codimensão, \\(n-m=%d-%d=%d\\).", n, m, rank), f)
	case 2:
		dim := n
		return w20T(kp, fmt.Sprintf("Uma vizinhança tubular de uma subvariedade de dimensão %d dentro de uma variedade de dimensão %d tem qual dimensão?", m, n),
			strconv.Itoa(dim), fmt.Sprintf("Uma vizinhança tubular é aberta na variedade ambiente, então sua dimensão é a dimensão ambiente %d.", n), f)
	default:
		dim := n
		return w20T(kp, fmt.Sprintf("Um fibrado normal de posto %d está sobre uma subvariedade de dimensão %d. Qual é a dimensão do espaço total do fibrado?", n-m, m),
			strconv.Itoa(dim), fmt.Sprintf("O espaço total tem dimensão \\(m+\\operatorname{rank}=%d+(%d-%d)=%d\\).", m, n, m, dim), f)
	}
}

func w20DiffDegree(kp int) generator.Problem {
	f := map[string]string{}
	k := w20R(1, 12)
	w20I(f, "k", k)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Qual é o grau da aplicação do círculo \\(z\\mapsto z^{%d}\\)?", k),
			strconv.Itoa(k), fmt.Sprintf("A aplicação dá %d voltas no círculo, então seu grau é %d.", k, k), f)
	case 2:
		n := w20R(1, 30)
		w20I(f, "n", n)
		degree := 1
		if n%2 == 0 {
			degree = -1
		}
		return w20T(kp, fmt.Sprintf("Qual é o grau da aplicação antípoda na esfera \\(S^{%d}\\)?", n),
			strconv.Itoa(degree), fmt.Sprintf("A aplicação antípoda em \\(S^n\\) tem grau \\((-1)^{n+1}\\), que é %d para \\(n=%d\\).", degree, n), f)
	default:
		degree := -k
		return w20T(kp, fmt.Sprintf("Qual é o grau da aplicação do círculo \\(z\\mapsto z^{-%d}\\)?", k),
			strconv.Itoa(degree), fmt.Sprintf("Inverter a orientação nega o número de voltas, então o grau é \\(-%d\\).", k), f)
	}
}

func w20DiffFlow(kp int) generator.Problem {
	f := map[string]string{}
	n := w20R(2, 30)
	w20I(f, "n", n)
	switch kp {
	case 1:
		return w20T(kp, fmt.Sprintf("Um campo vetorial suave em uma variedade de dimensão %d gera um fluxo. Qual é a dimensão do espaço de fases do fluxo?", n),
			strconv.Itoa(n), fmt.Sprintf("O fluxo move pontos dentro da variedade de dimensão %d, então o espaço de fases tem dimensão %d.", n, n), f)
	case 2:
		k := w20R(1, n-1)
		w20I(f, "k", k)
		return w20T(kp, fmt.Sprintf("Um campo vetorial linear em \\(\\mathbb{R}^{%d}\\) tem %d autovalores positivos e nenhum autovalor nulo. Qual é a dimensão da sua variedade instável?", n, k),
			strconv.Itoa(k), fmt.Sprintf("A variedade instável é gerada pelos autovetores dos autovalores positivos, então sua dimensão é %d.", k), f)
	default:
		k := w20R(1, n-1)
		w20I(f, "k", k)
		dim := n - k
		return w20T(kp, fmt.Sprintf("Um campo vetorial linear em \\(\\mathbb{R}^{%d}\\) tem %d autovalores positivos e nenhum autovalor nulo. Qual é a dimensão da sua variedade estável?", n, k),
			strconv.Itoa(dim), fmt.Sprintf("Os \\(n-k=%d-%d=%d\\) autovalores restantes são negativos, os quais geram a variedade estável.", n, k, dim), f)
	}
}
