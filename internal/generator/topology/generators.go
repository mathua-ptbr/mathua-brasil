package topology

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("topo.basics.metric", &metricGen{})
	reg.Register("topo.basics.open_closed", &openClosedGen{})
	reg.Register("topo.basics.continuous", &continuousGen{})
	reg.Register("topo.compact", &compactGen{})
	reg.Register("topo.connected", &connectedGen{})
	reg.Register("topo.hausdorff", &hausdorffGen{})
	reg.Register("topo.quotient", &quotientGen{})
	reg.Register("topo.product", &productGen{})
	reg.Register("topo.urysohn", &urysohnGen{})
	reg.Register("topo.metrization", &metrizationGen{})
	reg.Register("topo.connected.path", &pathConnectedGen{})
	reg.Register("topo.compact.local", &localCompactGen{})
	reg.Register("topo.separation.tietze", &tietzeGen{})
	reg.Register("topo.homotopy", &homotopyGen{})
	reg.Register("topo.manifold", &manifoldGen{})
	reg.Register("topo.connected.local_path", &localPathGen{})
	reg.Register("topo.compact.one_point", &onePointGen{})
	reg.Register("topo.separation.completely_regular", &completelyRegularGen{})
	reg.Register("topo.homotopy.fundamental", &fundamentalGen{})
	reg.Register("topo.manifold.orientability", &orientabilityGen{})
	reg.Register("topo.embedding", &embeddingGen{})
	reg.Register("topo.knot", &knotGen{})
	reg.Register("topo.cohomology", &cohomologyGen{})
	reg.Register("topo.compactification.stone_cech", &stoneCechGen{})
	reg.Register("topo.dimension", &dimensionGen{})
	reg.Register("topo.covering", &coveringGen{})
	reg.Register("topo.fundamental.van_kampen", &vanKampenGen{})
	reg.Register("topo.fiber_bundle", &fiberBundleGen{})
	reg.Register("topo.homology.cellular", &cellularHomologyGen{})
	reg.Register("topo.cohomology.de_rham", &deRhamGen{})
	registerBatch(reg)
	for id, kind := range topoBridgeKinds {
		reg.Register(id, &topoBridgeGen{kind: kind})
	}
	registerWave7(reg)
	registerWave7Remaining(reg)
	registerWave20(reg)
}

// ----- 1. metric -----

type metricGen struct{}

func (g *metricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for attempt := 0; attempt < 100; attempt++ {
		mode := rand.Intn(3)
		switch mode {
		case 0:
			// Taxicab L1 distance in R^2
			x1 := rand.Intn(7) + 1
			y1 := rand.Intn(7) + 1
			dx := rand.Intn(6) + 2
			dy := rand.Intn(6) + 2
			x2 := x1 + dx
			y2 := y1 + dy
			dist := dx + dy
			ansStr := strconv.Itoa(dist)
			q := fmt.Sprintf("Sob a métrica do táxi \\(d_1(P, Q) = |x_1 - x_2| + |y_1 - y_2|\\) em \\(\\mathbb{R}^2\\), calcule a distância entre os pontos \\((%d, %d)\\) e \\((%d, %d)\\).", x1, y1, x2, y2)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("As diferenças das coordenadas são \\(|%d - %d| = %d\\) e \\(|%d - %d| = %d\\). Somando-as, obtém-se \\(d_1 = %d + %d = %d\\).",
				x1, x2, dx, y1, y2, dy, dx, dy, dist)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"x1":     strconv.Itoa(x1),
					"y1":     strconv.Itoa(y1),
					"x2":     strconv.Itoa(x2),
					"y2":     strconv.Itoa(y2),
					"answer": ansStr,
				},
			}
		case 1:
			// Discrete metric ball cardinality for radius > 1
			n := rand.Intn(15) + 6 // 6 to 20
			ansStr := strconv.Itoa(n)
			q := fmt.Sprintf("Seja \\(X\\) um conjunto finito com %d elementos distintos munido da métrica discreta. Quantos pontos estão contidos na bola aberta \\(B_2(x_0) = \\{y \\in X : d(x_0, y) < 2\\}\\)?", n)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("Na métrica discreta, quaisquer dois elementos distintos têm distância 1, e todo elemento tem distância 0 de si mesmo. Como o raio 2 excede 1, todo ponto de \\(X\\) satisfaz \\(d(x_0, y) < 2\\). Assim, a bola é igual ao conjunto inteiro \\(X\\), contendo %d elementos.", n)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		default:
			// Triangle inequality maximum bound
			dXY := rand.Intn(10) + 4
			dYZ := rand.Intn(8) + 3
			for dXY == dYZ {
				dYZ = rand.Intn(8) + 3
			}
			maxBound := dXY + dYZ
			ansStr := strconv.Itoa(maxBound)
			q := fmt.Sprintf("Em um espaço métrico \\((X, d)\\), três pontos satisfazem \\(d(x, y) = %d\\) e \\(d(y, z) = %d\\). Qual é o valor máximo possível da distância \\(d(x, z)\\)?", dXY, dYZ)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("Pela desigualdade triangular, \\(d(x, z) \\le d(x, y) + d(y, z)\\). Substituindo, obtém-se \\(d(x, z) \\le %d + %d = %d\\).", dXY, dYZ, maxBound)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"d_xy":   strconv.Itoa(dXY),
					"d_yz":   strconv.Itoa(dYZ),
					"answer": ansStr,
				},
			}
		}
	}
	return generator.Problem{
		Question:    "Sob a métrica do táxi em \\(\\mathbb{R}^2\\), calcule a distância entre \\((1, 1)\\) e \\((4, 5)\\).",
		Answer:      "7",
		Explanation: "A soma das diferenças absolutas é 3 + 4 = 7.",
	}
}

// ----- 2. open_closed -----

type openClosedGen struct{}

func (g *openClosedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return openClosedProblem()
}

// ----- 3. continuous -----

type continuousGen struct{}

func (g *continuousGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return continuousProblem()
}

// ----- 4. compact -----

type compactGen struct{}

func (g *compactGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return compactProblem()
}

// ----- 5. connected -----

type connectedGen struct{}

func (g *connectedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return connectedProblem()
}

// ----- 19. fundamental group calculations -----

type fundamentalGen struct{}

func (g *fundamentalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(6)

	switch mode {
	case 0:
		// n-torus T^n = (S^1)^n, pi_1(T^n) = Z^n (rank n).
		n := rand.Intn(5) + 2
		q := fmt.Sprintf("Qual é o posto (número de fatores \\(\\mathbb{Z}\\) independentes) do grupo fundamental \\(\\pi_1(T^{%d})\\) do toro %d-dimensional \\(T^{%d} = (S^1)^{%d}\\)?",
			n, n, n, n)
		exp := fmt.Sprintf("O toro %d-dimensional é o produto de %d círculos, então \\(\\pi_1(T^{%d}) \\cong \\pi_1(S^1)^{%d} \\cong \\mathbb{Z}^{%d}\\). O posto de \\(\\mathbb{Z}^{%d}\\) é %d.",
			n, n, n, n, n, n, n)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(n),
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "torus",
				"n":      strconv.Itoa(n),
				"answer": strconv.Itoa(n),
			},
		}

	case 1:
		// Wedge of k circles, pi_1 = F_k (free group of rank k).
		k := rand.Intn(6) + 2
		q := fmt.Sprintf("Pelo teorema de Seifert-van Kampen, o grupo fundamental de uma soma wedge de %d círculos \\(\\bigvee_{i=1}^{%d} S^1\\) é o grupo livre \\(F_{%d}\\). Qual é o posto (número de geradores livres) de \\(\\pi_1\\left(\\bigvee_{i=1}^{%d} S^1\\right)\\)?",
			k, k, k, k)
		exp := fmt.Sprintf("Uma wedge de %d círculos em um ponto base comum tem grupo fundamental isomorfo ao produto livre de %d cópias de \\(\\pi_1(S^1) \\cong \\mathbb{Z}\\), que é o grupo livre em %d geradores. O posto é %d.",
			k, k, k, k)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(k),
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "wedge_circles",
				"k":      strconv.Itoa(k),
				"answer": strconv.Itoa(k),
			},
		}

	case 2:
		// Punctured plane R^2 \ {p_1, ..., p_k}, deformation retracts to wedge of k circles.
		k := rand.Intn(6) + 2
		q := fmt.Sprintf("O plano euclidiano menos %d pontos distintos, \\(\\mathbb{R}^2 \\setminus \\{p_1, \\dots, p_{%d}\\}\\), retrai por deformação sobre uma soma wedge de círculos. Qual é o posto de seu grupo fundamental?",
			k, k)
		exp := fmt.Sprintf("Remover %d pontos de \\(\\mathbb{R}^2\\) deixa um espaço homotopicamente equivalente a um buquê de %d círculos. Seu grupo fundamental é o grupo livre em %d geradores, então o posto é %d.",
			k, k, k, k)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(k),
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "punctured_plane",
				"points": strconv.Itoa(k),
				"answer": strconv.Itoa(k),
			},
		}

	case 3:
		// Lens space L(p, q), pi_1 = Z_p (order p).
		primes := []int{2, 3, 5, 7, 11, 13}
		p := primes[rand.Intn(len(primes))]
		qVal := 1
		for qCandidate := 2; qCandidate < p; qCandidate++ {
			a, b := p, qCandidate
			for b != 0 {
				a, b = b, a%b
			}
			if a == 1 {
				qVal = qCandidate
				break
			}
		}
		q := fmt.Sprintf("O espaço lenticular tridimensional \\(L(%d, %d)\\) tem grupo fundamental isomorfo ao grupo cíclico \\(\\mathbb{Z}/%d\\mathbb{Z}\\). Qual é a ordem de \\(\\pi_1(L(%d, %d))\\)?",
			p, qVal, p, p, qVal)
		exp := fmt.Sprintf("Por definição, o espaço lenticular \\(L(%d, %d)\\) é o quociente de \\(S^3\\) por uma ação livre de \\(\\mathbb{Z}/%d\\mathbb{Z}\\). Como \\(S^3\\) é simplesmente conexo, \\(\\pi_1(L(%d, %d)) \\cong \\mathbb{Z}/%d\\mathbb{Z}\\), que tem ordem %d.",
			p, qVal, p, p, qVal, p, p)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(p),
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "lens_space",
				"p":      strconv.Itoa(p),
				"q":      strconv.Itoa(qVal),
				"answer": strconv.Itoa(p),
			},
		}

	case 4:
		// Surface of genus g, rank of abelianized fundamental group is 2g.
		gVal := rand.Intn(5) + 1
		rank := 2 * gVal
		q := fmt.Sprintf("Para uma superfície fechada, conexa e orientável \\(\\Sigma_{%d}\\) de gênero %d, qual é o posto do grupo fundamental abelianizado \\(\\pi_1(\\Sigma_{%d})^{ab} \\cong H_1(\\Sigma_{%d}, \\mathbb{Z})\\)?",
			gVal, gVal, gVal, gVal)
		exp := fmt.Sprintf("O grupo fundamental de uma superfície de gênero %d tem %d pares de geradores \\(a_i, b_i\\) sujeitos a uma única relação \\(\\prod [a_i, b_i] = 1\\). Na abelianização, todos os comutadores se tornam triviais, restando \\(\\mathbb{Z}^{2g} = \\mathbb{Z}^{%d}\\) de posto %d.",
			gVal, gVal, rank, rank)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(rank),
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "surface_genus",
				"genus":  strconv.Itoa(gVal),
				"answer": strconv.Itoa(rank),
			},
		}

	default:
		// Sphere S^n for n >= 2, simply connected, order of pi_1 is 1.
		n := rand.Intn(5) + 2
		q := fmt.Sprintf("Para a esfera %d-dimensional \\(S^{%d}\\), qual é a ordem do grupo fundamental \\(\\pi_1(S^{%d})\\)?",
			n, n, n)
		exp := fmt.Sprintf("Toda esfera \\(S^n\\) com \\(n \\ge 2\\) é simplesmente conexa: todo laço pode ser homotopado para longe de um ponto e contraído até o ponto base. O grupo fundamental é trivial (ordem 1).")
		return generator.Problem{
			Question:    q,
			Answer:      "1",
			Explanation: exp,
			Facts: map[string]string{
				"kind":   "sphere",
				"n":      strconv.Itoa(n),
				"answer": "1",
			},
		}
	}
}

// ----- 20. orientability -----

type orientabilityGen struct{}

func (g *orientabilityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return orientabilityProblem()
}

type embeddingGen struct{}

func (g *embeddingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return embeddingProblem()
}

type knotGen struct{}

func (g *knotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return knotProblem()
}

type cohomologyGen struct{}

func (g *cohomologyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return cohomologyProblem()
}

type stoneCechGen struct{}

func (g *stoneCechGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return stoneCechProblem()
}

// dimensionGen asks for the Lebesgue covering dimension of a space whose
// dimension is a definite integer, and publishes the space, the dimension and
// the rule that fixes it as facts so the authored schema in
// data/lessons/solutions can explain any instance.
//
// It replaced a table of yes/no recognition rows. Covering dimension is a
// number, so the learner should produce the number rather than pick "yes" from
// a list, which is the recognition-without-production shape the pool ratchet
// exists to catch.
type dimensionGen struct{}

func (g *dimensionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The ambient dimension offered grows with difficulty: 1 at the easy end,
	// up to 5 once the learner is answering well.
	n := rand.Intn(int(1+ctx.Difficulty*4)) + 1

	type family struct {
		space string // LaTeX body, without the surrounding delimiters
		dim   int
		rule  string
	}
	families := []family{
		{fmt.Sprintf(`\mathbb{R}^{%d}`, n), n,
			fmt.Sprintf(`O espaço euclidiano n-dimensional tem dimensão de recobrimento n, e aqui n é %d`, n)},
		{fmt.Sprintf(`S^{%d}`, n), n,
			fmt.Sprintf(`uma n-esfera é uma variedade n-dimensional, e aqui n é %d`, n)},
		{fmt.Sprintf(`T^{%d}`, n), n,
			fmt.Sprintf(`um n-toro tem n direções circulares independentes, e aqui n é %d`, n)},
		{`\text{o conjunto de Cantor}`, 0,
			`o conjunto de Cantor é totalmente desconexo, e um espaço métrico compacto totalmente desconexo tem dimensão de recobrimento 0`},
	}
	f := families[rand.Intn(len(families))]

	return generator.Problem{
		Question:    fmt.Sprintf(`Qual é a dimensão de recobrimento de Lebesgue de \(%s\)? (digite um número)`, f.space),
		Answer:      strconv.Itoa(f.dim),
		Explanation: fmt.Sprintf(`A dimensão de recobrimento de \(%s\) é %d: %s.`, f.space, f.dim, f.rule),
		Facts: map[string]string{
			"space": f.space,
			"dim":   strconv.Itoa(f.dim),
			"rule":  f.rule,
		},
	}
}

type coveringGen struct{}

func (g *coveringGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return coveringProblem()
}

type vanKampenGen struct{}

func (g *vanKampenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return vanKampenProblem()
}

type fiberBundleGen struct{}

func (g *fiberBundleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return fiberBundleProblem()
}

type cellularHomologyGen struct{}

func (g *cellularHomologyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for attempt := 0; attempt < 100; attempt++ {
		mode := rand.Intn(4)
		switch mode {
		case 0:
			// Closed orientable surface of genus g: b_1 = 2g
			gVal := rand.Intn(6) + 2 // 2 to 7
			b1 := 2 * gVal
			ansStr := strconv.Itoa(b1)
			q := fmt.Sprintf("Qual é o primeiro número de Betti \\(b_1 = \\operatorname{rank} H_1(\\Sigma_{%d}; \\mathbb{Z})\\) de uma superfície fechada orientável de gênero %d?", gVal, gVal)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("Uma superfície fechada orientável de gênero \\(g\\) tem decomposição CW com 1 0-célula, \\(2g\\) 1-células e 1 2-célula. A palavra de fronteira da 2-célula é um produto de comutadores \\(\\prod [a_i, b_i]\\), que se abelianiza para 0 em \\(H_1\\). Assim, \\(H_1(\\Sigma_g) \\cong \\mathbb{Z}^{2g}\\), e \\(b_1 = 2 \\times %d = %d\\).", gVal, b1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"genus":  strconv.Itoa(gVal),
					"answer": ansStr,
				},
			}
		case 1:
			// Punctured surface Sigma_{g, p}: b_1 = 2g + p - 1
			gVal := rand.Intn(4) + 1 // 1 to 4
			pVal := rand.Intn(3) + 1 // 1 to 3
			b1 := 2*gVal + pVal - 1
			ansStr := strconv.Itoa(b1)
			q := fmt.Sprintf("Considere uma superfície orientável de gênero %d com %d punctura(s). Qual é o seu primeiro número de Betti \\(b_1 = \\operatorname{rank} H_1(S; \\mathbb{Z})\\)?", gVal, pVal)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("Uma superfície orientável de gênero \\(g\\) com \\(p \\ge 1\\) puncturas se retrai por deformação a um complexo CW 1-dimensional (um buquê de círculos). Sua característica de Euler é \\(\\chi = 2 - 2g - p\\). Como \\(H_2(S) = 0\\) e \\(H_0(S) \\cong \\mathbb{Z}\\), temos \\(1 - b_1 = 2 - 2g - p\\), o que dá \\(b_1 = 2g + p - 1 = 2(%d) + %d - 1 = %d\\).", gVal, pVal, b1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"genus":     strconv.Itoa(gVal),
					"punctures": strconv.Itoa(pVal),
					"answer":    ansStr,
				},
			}
		case 2:
			// Connected sum of k real projective planes: b_1 = k - 1
			kVal := rand.Intn(5) + 2 // 2 to 6
			b1 := kVal - 1
			ansStr := strconv.Itoa(b1)
			q := fmt.Sprintf("Qual é o posto livre (primeiro número de Betti \\(b_1\\)) do grupo de homologia integral \\(H_1(N_{%d}; \\mathbb{Z})\\) para a soma conexa de %d planos projetivos reais?", kVal, kVal)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("A primeira homologia da superfície não orientável \\(N_k = k \\mathbb{RP}^2\\) é \\(H_1(N_k; \\mathbb{Z}) \\cong \\mathbb{Z}^{k-1} \\oplus \\mathbb{Z}_2\\). O posto livre de torção é o número de Betti \\(b_1 = k - 1 = %d - 1 = %d\\).", kVal, b1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"k":      strconv.Itoa(kVal),
					"answer": ansStr,
				},
			}
		default:
			// Explicit cellular boundary matrix reduction via Smith Normal Form over Z
			c0 := 2
			c1 := 4
			c2 := 2
			d1 := mathutil.NewIntMatrix(c0, c1)
			d2 := mathutil.NewIntMatrix(c1, c2)
			// d1: C1 -> C0 has rank 1 (maps e1, e2, e3, e4 to v2 - v1)
			d1.Data[0][0] = -1
			d1.Data[1][0] = 1
			d1.Data[0][1] = -1
			d1.Data[1][1] = 1
			// d2: C2 -> C1 maps 2-cells into ker(d1)
			d2.Data[0][0] = 1
			d2.Data[1][0] = -1
			d2.Data[2][1] = 1
			d2.Data[3][1] = -1
			_, b1, _ := mathutil.CellularBettiNumbers(c0, c1, c2, d1, d2)
			ansStr := strconv.Itoa(b1)
			q := fmt.Sprintf("Um complexo CW tem %d 0-células, %d 1-células e %d 2-células. A redução à forma normal de Smith nas matrizes de bordo fornece \\(\\operatorname{rank}(d_1) = 1\\) e \\(\\operatorname{rank}(d_2) = 2\\). Qual é o primeiro número de Betti \\(b_1 = \\operatorname{rank} H_1(X; \\mathbb{Z})\\)?", c0, c1, c2)
			if strings.Contains(q, ansStr) {
				continue
			}
			ex := fmt.Sprintf("A forma normal de Smith sobre \\(\\mathbb{Z}\\) calcula \\(\\dim \\ker(d_1) = c_1 - \\operatorname{rank}(d_1) = %d - 1 = 3\\). Subtraindo \\(\\operatorname{rank}(d_2) = 2\\), obtém-se o primeiro número de Betti \\(b_1 = 3 - 2 = %d\\).",
				c1, b1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"c0":     strconv.Itoa(c0),
					"c1":     strconv.Itoa(c1),
					"c2":     strconv.Itoa(c2),
					"rank1":  "1",
					"rank2":  "2",
					"answer": ansStr,
				},
			}
		}
	}
	return generator.Problem{
		Question:    "Qual é o primeiro número de Betti \\(b_1\\) de uma superfície fechada orientável de gênero 3?",
		Answer:      "6",
		Explanation: "O primeiro número de Betti de uma superfície fechada de gênero g é 2g = 6.",
	}
}

type deRhamGen struct{}

func (g *deRhamGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(4)
	switch mode {
	case 0:
		// Poincare lemma: H^k_dR(R^n) = 0 for k >= 1
		k := rand.Intn(3) + 2 // 2 to 4
		n := k + rand.Intn(3) + 1
		ansStr := "0"
		q := fmt.Sprintf("Pelo lema de Poincaré, qual é a dimensão do grupo de cohomologia de de Rham \\(H^{%d}_{\\mathrm{dR}}(\\mathbb{R}^{%d})\\)?", k, n)
		ex := fmt.Sprintf("Como \\(\\mathbb{R}^{%d}\\) é contrátil, o lema de Poincaré implica que toda %d-forma fechada em \\(\\mathbb{R}^{%d}\\) é exata para %d \\ge 1, logo \\(H^{%d}_{\\mathrm{dR}}(\\mathbb{R}^{%d}) = 0\\).", n, k, n, k, k, n)
		return generator.Problem{
			Question:    q,
			Answer:      ansStr,
			Explanation: ex,
			Facts: map[string]string{
				"k":      strconv.Itoa(k),
				"n":      strconv.Itoa(n),
				"answer": ansStr,
			},
		}
	case 1:
		// Second Betti number b_2 of 4-manifold with b_1 = 0
		// chi = 1 - 0 + b_2 - 0 + 1 = b_2 + 2 => b_2 = chi - 2
		type b2Case struct {
			chi, b2 int
		}
		cases := []b2Case{
			{7, 5},
			{8, 6},
			{10, 8},
		}
		c := cases[rand.Intn(len(cases))]
		ansStr := strconv.Itoa(c.b2)
		q := fmt.Sprintf("Seja \\(M\\) uma variedade suave 4-dimensional conexa, compacta e orientável com característica de Euler \\(\\chi(M) = %d\\) e \\(\\dim H^1_{\\mathrm{dR}}(M) = 0\\). Qual é o segundo número de Betti \\(b_2 = \\dim H^2_{\\mathrm{dR}}(M)\\)?", c.chi)
		ex := fmt.Sprintf("Pela dualidade de Poincaré, \\(b_0 = b_4 = 1\\) e \\(b_3 = b_1 = 0\\). A característica de Euler é \\(\\chi(M) = b_0 - b_1 + b_2 - b_3 + b_4 = 1 - 0 + b_2 - 0 + 1 = b_2 + 2\\). Portanto \\(b_2 = %d - 2 = %d\\).", c.chi, c.b2)
		return generator.Problem{
			Question:    q,
			Answer:      ansStr,
			Explanation: ex,
			Facts: map[string]string{
				"chi":    strconv.Itoa(c.chi),
				"answer": ansStr,
			},
		}
	case 2:
		// Sum of Betti numbers of 2-torus: b0=1, b1=2, b2=1 => sum = 4
		ansStr := "4"
		q := "Qual é a soma total de todas as dimensões da cohomologia de de Rham \\(\\sum_{k=0}^2 \\dim H^k_{\\mathrm{dR}}(T^2)\\) para o toro 2-dimensional \\(T^2\\)?"
		ex := "Os números de Betti do toro 2-dimensional são \\(b_0 = 1\\), \\(b_1 = 2\\) e \\(b_2 = 1\\). A soma deles é \\(1 + 2 + 1 = 4\\)."
		return generator.Problem{
			Question:    q,
			Answer:      ansStr,
			Explanation: ex,
			Facts: map[string]string{
				"answer": ansStr,
			},
		}
	default:
		// Top de Rham cohomology of sphere S^n
		type sphereCase struct {
			dim int
			ans string
		}
		cases := []sphereCase{
			{2, "1"},
			{3, "1"},
			{4, "1"},
		}
		c := cases[rand.Intn(len(cases))]
		q := fmt.Sprintf("Qual é a dimensão do grupo de cohomologia de de Rham de dimensão máxima \\(H^{%d}_{\\mathrm{dR}}(S^{%d})\\) da esfera suave %d-dimensional?", c.dim, c.dim, c.dim)
		ex := fmt.Sprintf("A esfera %d-dimensional é uma variedade %d-dimensional conexa, compacta e orientável, então pela dualidade de Poincaré \\(H^{%d}_{\\mathrm{dR}}(S^{%d}) \\cong \\mathbb{R}\\), que tem dimensão 1.", c.dim, c.dim, c.dim, c.dim)
		return generator.Problem{
			Question:    q,
			Answer:      c.ans,
			Explanation: ex,
			Facts: map[string]string{
				"dim":    strconv.Itoa(c.dim),
				"answer": c.ans,
			},
		}
	}
}
