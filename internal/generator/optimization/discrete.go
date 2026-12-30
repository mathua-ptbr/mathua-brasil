package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Discrete optimization. The instances are small enough to solve exactly, and
// every answer is the optimum, a bound or the value of one table entry.

// ---------------------------------------------------------------------------
// Integer programming
// ---------------------------------------------------------------------------

type integerProgramGen struct{}

func (g *integerProgramGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		whole, frac := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Um programa linear tem o ótimo contínuo %d.%d. Informe o menor inteiro que não é inferior a ele.", whole, frac), whole+1,
			fmt.Sprintf("O valor está estritamente entre %d e %d, então o menor inteiro maior ou igual a ele é %d.", whole, whole+1, whole+1))
	case 2:
		whole, frac := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Uma solução é %d.%d. Informe sua parte fracionária em décimos, como um inteiro de 0 a 9.", whole, frac), frac,
			fmt.Sprintf("A parte fracionária é 0.%d, que é %d décimos, então a solução não é inteira.", frac, frac))
	default:
		a, b := limit(2, 9), limit(2, 9)
		x, y := limit(1, 8), limit(1, 8)
		return at(kp, fmt.Sprintf("Um programa inteiro maximiza %d x + %d y. Informe o objetivo no ponto inteiro (%d, %d).", a, b, x, y), a*x+b*y,
			fmt.Sprintf("O valor é %d·%d + %d·%d = %d.", a, x, b, y, a*x+b*y))
	}
}

// ---------------------------------------------------------------------------
// LP relaxation
// ---------------------------------------------------------------------------

type lpRelaxationGen struct{}

func (g *lpRelaxationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b := limit(2, 6), limit(2, 6)
		c, d := a*limit(2, 8), b*limit(2, 8)
		return at(kp, fmt.Sprintf("Maximize x + y sujeito a %d x ≤ %d e %d y ≤ %d. Informe o ótimo relaxado.", a, c, b, d), c/a+d/b,
			fmt.Sprintf("As restrições dão x = %d e y = %d, então o ótimo relaxado é %d.", c/a, d/b, c/a+d/b))
	case 2:
		relaxed := limit(10, 40)
		integer := relaxed - limit(1, 5)
		return at(kp, fmt.Sprintf("O ótimo da relaxação LP é %d e o ótimo inteiro é %d. Informe a lacuna de integralidade.", relaxed, integer), relaxed-integer,
			fmt.Sprintf("A lacuna é %d - %d = %d.", relaxed, integer, relaxed-integer))
	default:
		relaxed, gap := limit(10, 50), limit(1, 7)
		return at(kp, fmt.Sprintf("Um programa inteiro tem valor de relaxação %d. Informe o ótimo inteiro quando a lacuna de integralidade é %d.", relaxed, gap), relaxed-gap,
			fmt.Sprintf("O ótimo inteiro é %d - %d = %d.", relaxed, gap, relaxed-gap))
	}
}

// ---------------------------------------------------------------------------
// Branch and bound
// ---------------------------------------------------------------------------

type branchBoundGen struct{}

func (g *branchBoundGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		whole, frac := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("O branch and bound ramifica em x = %d.%d. Informe o limite do ramo inferior, o maior inteiro que não é superior ao valor.", whole, frac), whole,
			fmt.Sprintf("O filho inferior mantém x ≤ %d.%d, então seu limite inteiro é %d.", whole, frac, whole))
	case 2:
		whole, frac := limit(10, 40), limit(1, 9)
		return at(kp, fmt.Sprintf("Um nó tem valor de relaxação fracionário %d.%d. O branch and bound arredonda o valor para baixo para obter um limite superior inteiro. Informe esse limite.", whole, frac), whole,
			fmt.Sprintf("Arredondar %d.%d para baixo dá %d, que o nó repassa como seu limite superior inteiro.", whole, frac, whole))
	default:
		incumbent, bound := limit(20, 60), limit(1, 15)
		return at(kp, fmt.Sprintf("Um incumbente é %d e o limite de um nó é %d. Informe em quanto o incumbente supera o limite.", incumbent, incumbent-bound), bound,
			fmt.Sprintf("O incumbente supera o limite em %d, então o nó pode ser podado.", bound))
	}
}

// ---------------------------------------------------------------------------
// Cutting planes
// ---------------------------------------------------------------------------

type cuttingPlaneGen struct{}

func (g *cuttingPlaneGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, x, b := limit(1, 5), limit(1, 8), 0
		slack := limit(1, 8)
		b = a*x + slack
		return at(kp, fmt.Sprintf("Um corte é %d x ≤ %d e o ponto atual é x = %d. Informe a folga do corte.", a, b, x), slack,
			fmt.Sprintf("O lado esquerdo é %d, então a folga é %d - %d = %d.", a*x, b, a*x, slack))
	case 2:
		whole, frac := limit(1, 8), limit(1, 9)
		return at(kp, fmt.Sprintf("Uma solução fracionária é x = %d.%d. Um corte de arredondamento toma o piso do valor. Informe esse piso.", whole, frac), whole,
			fmt.Sprintf("O maior inteiro que não supera %d.%d é %d.", whole, frac, whole))
	default:
		a, x, b := limit(1, 5), limit(1, 8), 0
		extra := limit(1, 9)
		b = a*x - extra
		return at(kp, fmt.Sprintf("Um corte é %d x ≤ %d e o ponto atual é x = %d. Informe a violação, que é o lado esquerdo menos o lado direito.", a, b, x), a*x-b,
			fmt.Sprintf("O lado esquerdo é %d e o lado direito é %d, então o corte é violado em %d.", a*x, b, a*x-b))
	}
}

// ---------------------------------------------------------------------------
// The knapsack problem
// ---------------------------------------------------------------------------

type knapsackGen struct{}

func (g *knapsackGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		w1, w2, v1, v2 := limit(1, 4), limit(1, 4), limit(2, 8), limit(2, 8)
		capacity := w1 + w2 - limit(0, 1)
		best := 0
		if w1 <= capacity {
			best = maxInt(best, v1)
		}
		if w2 <= capacity {
			best = maxInt(best, v2)
		}
		if w1+w2 <= capacity {
			best = maxInt(best, v1+v2)
		}
		return at(kp, fmt.Sprintf("Uma mochila tem itens (peso %d, valor %d) e (peso %d, valor %d) com capacidade %d. Cada item é tomado no máximo uma vez. Informe o valor máximo.", w1, v1, w2, v2, capacity), best,
			fmt.Sprintf("A melhor seleção viável tem valor %d.", best))
	case 2:
		old, candidate := limit(5, 20), limit(2, 25)
		return at(kp, fmt.Sprintf("Uma entrada da tabela da mochila é antiga = %d. Incluir o item dá a alternativa %d. Informe a entrada atualizada, o maior dos dois.", old, candidate), maxInt(old, candidate),
			fmt.Sprintf("A atualização toma o maior entre %d e %d, que é %d.", old, candidate, maxInt(old, candidate)))
	default:
		weight, value, capacity := limit(2, 5), limit(2, 9), limit(1, 4)
		full := capacity / weight
		remainder := capacity - full*weight
		fraction := remainder * value / weight
		return at(kp, fmt.Sprintf("Um item tem peso %d e valor %d e a capacidade é %d. A mochila fracionária toma cópias inteiras e uma fração da próxima. Informe o valor fracionário, arredondado para baixo.", weight, value, capacity), full*value+fraction,
			fmt.Sprintf("As cópias inteiras dão %d, e a capacidade restante %d acrescenta %d, então o limite é %d.", full*value, remainder, fraction, full*value+fraction))
	}
}

// ---------------------------------------------------------------------------
// The transportation problem
// ---------------------------------------------------------------------------

type transportationGen struct{}

func (g *transportationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		supply, demand := limit(10, 40), limit(1, 9)
		return at(kp, fmt.Sprintf("Uma tabela de transporte tem oferta total %d e demanda total %d. Informe a quantidade que deve ser adicionada para equilibrar a tabela.", supply, supply-demand), demand,
			fmt.Sprintf("A tabela está faltando %d - %d = %d, então uma demanda fictícia absorve isso.", supply, supply-demand, demand))
	case 2:
		supply, demand := limit(5, 20), limit(5, 20)
		return at(kp, fmt.Sprintf("Uma regra do canto noroeste aloca o menor entre oferta %d e demanda %d. Informe essa alocação.", supply, demand), minInt(supply, demand),
			fmt.Sprintf("A alocação é a menor entrada, %d.", minInt(supply, demand)))
	default:
		amount, cost := limit(2, 12), limit(2, 9)
		return at(kp, fmt.Sprintf("Uma alocação de %d unidades percorre uma rota com custo unitário %d. Informe o custo da rota.", amount, cost), amount*cost,
			fmt.Sprintf("O custo é %d·%d = %d.", amount, cost, amount*cost))
	}
}

// ---------------------------------------------------------------------------
// Set cover
// ---------------------------------------------------------------------------

type setCoverGen struct{}

func (g *setCoverGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		covered, missing := limit(1, 30), limit(1, 30)
		total := covered + missing
		return at(kp, fmt.Sprintf("Um universo tem %d elementos e uma coleção proposta cobre %d deles. Informe o número que fica descoberto.", total, covered), total-covered,
			fmt.Sprintf("A contagem de descobertos é %d - %d = %d, então a coleção não é uma cobertura.", total, covered, total-covered))
	case 2:
		a, b := limit(3, 40), limit(3, 40)
		overlap := limit(1, minInt(a, b)-1)
		return at(kp, fmt.Sprintf("Dois conjuntos de tamanhos %d e %d compartilham %d elementos. Informe o tamanho da união deles.", a, b, overlap), a+b-overlap,
			fmt.Sprintf("O tamanho da união é %d + %d - %d = %d.", a, b, overlap, a+b-overlap))
	default:
		cover, vertex := limit(2, 8), limit(2, 8)
		return at(kp, fmt.Sprintf("Uma cobertura de conjuntos tem tamanho %d e a cobertura de vértices correspondente tem tamanho %d. Informe a diferença do maior menos o menor.", cover, vertex), absInt(cover-vertex),
			fmt.Sprintf("A diferença é |%d - %d| = %d.", cover, vertex, absInt(cover-vertex)))
	}
}

// ---------------------------------------------------------------------------
// The integrality gap
// ---------------------------------------------------------------------------

type integralityGapGen struct{}

func (g *integralityGapGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		relaxed, integer := limit(12, 50), limit(1, 9)
		return at(kp, fmt.Sprintf("Um valor de relaxação é %d e o ótimo inteiro é %d. Informe a lacuna de integralidade.", relaxed, relaxed-integer), integer,
			fmt.Sprintf("A lacuna é %d - %d = %d.", relaxed, relaxed-integer, integer))
	case 2:
		g1, g2 := limit(4, 30), limit(1, 4)
		return at(kp, fmt.Sprintf("Duas formulações têm lacunas de integralidade %d e %d. Informe a diferença do maior menos o menor.", g1, g1-g2), g2,
			fmt.Sprintf("A maior folga é %d e a menor é %d, então a diferença é %d.", g1, g1-g2, g2))
	default:
		relaxed, gap := limit(10, 40), limit(1, 6)
		return at(kp, fmt.Sprintf("Um valor de relaxação é %d e o ótimo inteiro é %d menor. Arredondar a relaxação para cima dá um limite superior. Informe a diferença entre esse limite e o ótimo inteiro.", relaxed, gap), gap,
			fmt.Sprintf("O limite arredondado é %d e o ótimo inteiro é %d, então a diferença é %d.", relaxed, relaxed-gap, gap))
	}
}

func registerDiscrete(reg *generator.Registry) {
	reg.Register("optim.integer_program", &integerProgramGen{})
	reg.Register("optim.lp_relaxation", &lpRelaxationGen{})
	reg.Register("optim.branch_bound", &branchBoundGen{})
	reg.Register("optim.cutting_plane", &cuttingPlaneGen{})
	reg.Register("optim.knapsack", &knapsackGen{})
	reg.Register("optim.transportation", &transportationGen{})
	reg.Register("optim.set_cover", &setCoverGen{})
	reg.Register("optim.integrality_gap", &integralityGapGen{})
}
