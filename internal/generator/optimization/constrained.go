package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Constrained optimization. The families compute steps, multipliers, residual
// penalties and gaps from small integer instances so every answer is exact.

// ---------------------------------------------------------------------------
// Equality-constrained optimization
// ---------------------------------------------------------------------------

type equalityLagrangeGen struct{}

func (g *equalityLagrangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		c := 2 * limit(1, 40)
		return at(kp, fmt.Sprintf("Minimize x^2 + y^2 sujeito a x + y = %d. Insira o x ótimo.", c), c/2,
			fmt.Sprintf("A condição de Lagrange dá 2x = 2y, então x = y e 2x = %d, logo x = %d.", c, c/2))
	case 2:
		x, a, mult := limit(1, 9), limit(1, 9), limit(1, 6)
		return at(kp, fmt.Sprintf("Para f(x) = x^2 e a restrição x - %d = 0, o resíduo de estacionariedade é 2x + λ. Em x = %d e λ = %d, insira o resíduo.", a, x, mult), 2*x+mult,
			fmt.Sprintf("O resíduo é 2·%d + %d = %d; um ótimo com restrição exige que ele se anule.", x, mult, 2*x+mult))
	default:
		c := 2 * limit(1, 40)
		return at(kp, fmt.Sprintf("Minimize x^2 + y^2 sujeito a x + y = %d. Insira o multiplicador de Lagrange λ no ótimo.", c), c,
			fmt.Sprintf("A estacionariedade dá 2x = 2y = λ, então λ = x + y = %d.", c))
	}
}

// ---------------------------------------------------------------------------
// Active and inactive constraints
// ---------------------------------------------------------------------------

type activeConstraintGen struct{}

func (g *activeConstraintGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b, x, y := limit(1, 5), limit(1, 5), limit(1, 8), limit(1, 8)
		slack := limit(0, 6)
		return at(kp, fmt.Sprintf("A restrição é %d x + %d y ≤ %d e o candidato é (%d, %d). Insira sua folga.", a, b, a*x+b*y+slack, x, y), slack,
			fmt.Sprintf("ax + by = %d, então a folga é %d - %d = %d.", a*x+b*y, a*x+b*y+slack, a*x+b*y, slack))
	case 2:
		x, y := limit(1, 6), limit(1, 6)
		s1 := limit(1, 5) + x + y
		s2 := limit(1, 5) + 2*x + y
		answer := minInt(s1-(x+y), s2-(2*x+y))
		return at(kp, fmt.Sprintf("Em (%d, %d) as restrições x + y ≤ %d e 2x + y ≤ %d são testadas. Insira a menor folga, que mede a restrição mais apertada.", x, y, s1, s2), answer,
			fmt.Sprintf("As folgas são %d e %d, então a menor é %d.", s1-(x+y), s2-(2*x+y), answer))
	default:
		a, x := limit(2, 9), limit(1, 7)
		return at(kp, fmt.Sprintf("A restrição %d x ≤ b está ativa em x = %d. Insira b.", a, x), a*x,
			fmt.Sprintf("Ativa significa igualdade, então b = %d·%d = %d.", a, x, a*x))
	}
}

// ---------------------------------------------------------------------------
// Quadratic penalty method
// ---------------------------------------------------------------------------

type penaltyGen struct{}

func (g *penaltyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		x, a, mu := limit(1, 6), limit(2, 10), limit(1, 5)
		violation := x - a
		answer := x*x + mu*violation*violation
		return at(kp, fmt.Sprintf("Um método de penalidade avalia f(x) + μ g(x)^2 com f(x) = x^2, g(x) = x - %d e μ = %d. Em x = %d, insira o valor penalizado.", a, mu, x), answer,
			fmt.Sprintf("x^2 = %d e g = %d, então o valor é %d + %d·%d = %d.", x*x, violation, x*x, mu, violation*violation, answer))
	case 2:
		a := 2 * limit(1, 30)
		return at(kp, fmt.Sprintf("Minimize x^2 + (x - %d)^2 com μ = 1. Insira o minimizador.", a), a/2,
			fmt.Sprintf("A derivada 2x + 2(x - %d) se anula em x = %d.", a, a/2))
	default:
		a := limit(4, 40)
		return at(kp, fmt.Sprintf("Minimize x^2 sujeito a x = %d com a penalidade μ(x - %d)^2. O minimizador é %d μ/(1 + μ), então a violação da restrição é %d/(1 + μ). Insira o menor inteiro μ que torna a violação no máximo 1.", a, a, a, a), a-1,
			fmt.Sprintf("A violação %d/(1 + μ) é no máximo 1 quando μ ≥ %d, então o menor inteiro é %d.", a, a-1, a-1))
	}
}

// ---------------------------------------------------------------------------
// Logarithmic barrier method
// ---------------------------------------------------------------------------

type barrierGen struct{}

func (g *barrierGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		mu := limit(1, 40)
		return at(kp, fmt.Sprintf("Minimize x sujeito a x ≥ 1 com a barreira -μ log(x - 1). O ponto central é x = 1 + μ. Para μ = %d, insira x.", mu), 1+mu,
			fmt.Sprintf("Igualar a derivada 1 - μ/(x - 1) a zero dá x - 1 = %d, então x = %d.", mu, 1+mu))
	case 2:
		x, lambda := limit(2, 10), limit(1, 8)
		return at(kp, fmt.Sprintf("No caminho central o multiplicador e a distância até a fronteira satisfazem λ(x - 1) = μ. Em x = %d e λ = %d, insira μ.", x, lambda), lambda*(x-1),
			fmt.Sprintf("μ = %d·%d = %d.", lambda, x-1, lambda*(x-1)))
	default:
		x, lambda := limit(2, 12), limit(1, 9)
		return at(kp, fmt.Sprintf("Uma iteração de barreira tem x = %d e multiplicador λ = %d. Insira o produto do caminho central λ(x - 1).", x, lambda), lambda*(x-1),
			fmt.Sprintf("O produto é %d·%d = %d, que é igual ao parâmetro de barreira no caminho central.", lambda, x-1, lambda*(x-1)))
	}
}

// ---------------------------------------------------------------------------
// Augmented Lagrangian
// ---------------------------------------------------------------------------

type augmentedLagrangianGen struct{}

func (g *augmentedLagrangianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		lambda, rho, gvalue := limit(1, 9), limit(1, 5), limit(-6, 6)
		return at(kp, fmt.Sprintf("Uma atualização do lagrangiano aumentado é λ_new = λ + ρ g(x). Em λ = %d, ρ = %d e g = %d, insira λ_new.", lambda, rho, gvalue), lambda+rho*gvalue,
			fmt.Sprintf("λ_new = %d + %d·%d = %d.", lambda, rho, gvalue, lambda+rho*gvalue))
	case 2:
		x, lambda, rho, gvalue := limit(1, 9), limit(1, 5), 2*limit(1, 4), limit(-5, 5)
		answer := x*x + lambda*gvalue + (rho/2)*gvalue*gvalue
		return at(kp, fmt.Sprintf("Avalie f + λ g + (ρ/2) g^2 com f = x^2, x = %d, λ = %d, ρ = %d e g = %d.", x, lambda, rho, gvalue), answer,
			fmt.Sprintf("O valor é %d + %d·%d + %d·%d = %d.", x*x, lambda, gvalue, rho/2, gvalue*gvalue, answer))
	default:
		gvalue := limit(-30, 30)
		return at(kp, fmt.Sprintf("O termo aumentado é (ρ/2) g^2. Insira 2/ρ vezes esse termo quando g = %d.", gvalue), gvalue*gvalue,
			fmt.Sprintf("(2/ρ)·(ρ/2)g^2 = g^2 = %d.", gvalue*gvalue))
	}
}

// ---------------------------------------------------------------------------
// Projected gradient descent
// ---------------------------------------------------------------------------

type projectedGradientGen struct{}

func (g *projectedGradientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		low, high := limit(1, 5), limit(6, 15)
		x := limit(-6, 20)
		answer := minInt(maxInt(x, low), high)
		return at(kp, fmt.Sprintf("Projete x = %d no intervalo [%d, %d]. Insira o valor projetado.", x, low, high), answer,
			fmt.Sprintf("A projeção limita por baixo em %d e por cima em %d, então %d se torna %d.", low, high, x, answer))
	case 2:
		low, high := limit(0, 4), limit(8, 15)
		x, grad, t := limit(1, 12), limit(1, 6), limit(1, 3)
		raw := x - t*grad
		answer := minInt(maxInt(raw, low), high)
		return at(kp, fmt.Sprintf("Dê um passo de gradiente projetado a partir de x = %d com gradiente %d e tamanho de passo %d, projetando em [%d, %d]. Insira o novo ponto.", x, grad, t, low, high), answer,
			fmt.Sprintf("O passo bruto dá %d, que se projeta em %d.", raw, answer))
	default:
		low, high := limit(0, 4), limit(8, 15)
		x := limit(16, 30)
		return at(kp, fmt.Sprintf("Projete x = %d em [%d, %d] e insira a distância que a projeção move o ponto.", x, low, high), x-high,
			fmt.Sprintf("A projeção é %d, então o deslocamento é %d - %d = %d.", high, x, high, x-high))
	}
}

// ---------------------------------------------------------------------------
// Active-set methods
// ---------------------------------------------------------------------------

type activeSetGen struct{}

func (g *activeSetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		x, y := limit(1, 8), limit(1, 8)
		b1, b2 := x+limit(-4, 4), y+limit(-4, 4)
		answer := maxInt(x-b1, y-b2)
		return at(kp, fmt.Sprintf("Em (%d, %d) o conjunto de trabalho testa x ≤ %d e y ≤ %d. Insira o maior entre x - %d e y - %d, que é positivo quando um limite é excedido.", x, y, b1, b2, b1, b2), answer,
			fmt.Sprintf("As diferenças são %d e %d, então a maior é %d.", x-b1, y-b2, answer))
	case 2:
		c := 2 * limit(1, 40)
		return at(kp, fmt.Sprintf("Um passo de conjunto ativo resolve o subproblema com restrição de igualdade: minimizar x^2 + y^2 sujeito a x + y = %d. Informe x.", c), c/2,
			fmt.Sprintf("As duas variáveis são iguais no ótimo, então x = %d/2 = %d.", c, c/2))
	default:
		a, b, x, y := limit(1, 5), limit(1, 5), limit(1, 8), limit(1, 8)
		return at(kp, fmt.Sprintf("Em uma face com y fixado em %d, a função objetivo é f(x, y) = x^2 + %d x + %d y. Informe a derivada parcial na direção livre x em x = %d.", y, a, b, x), 2*x+a,
			fmt.Sprintf("A parcial em x é 2·%d + %d = %d; zero tornaria o ponto ótimo na face.", x, a, 2*x+a))
	}
}

// ---------------------------------------------------------------------------
// The trust-region subproblem
// ---------------------------------------------------------------------------

type trustRegionSubproblemGen struct{}

func (g *trustRegionSubproblemGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, k, delta := limit(2, 9), limit(-6, 6), limit(1, 6)
		free := -k
		answer := minInt(maxInt(free, -delta), delta)
		return at(kp, fmt.Sprintf("Minimize (%d/2)x^2 + %d x sobre |x| ≤ %d. Informe x.", a, a*k, delta), answer,
			fmt.Sprintf("O minimizador irrestrito é -%d/%d = %d, e a restrição |x| ≤ %d mantém %d.", a*k, a, free, delta, answer))
	case 2:
		a1, k := limit(1, 6), limit(1, 6)
		grad := -k * (a1 + 1)
		return at(kp, fmt.Sprintf("Minimize (%d/2)x^2 + %d x com multiplicador λ = 1. A solução é x = -g/(a + λ). Informe x.", a1, grad), k,
			fmt.Sprintf("x = -(%d)/(%d + 1) = %d.", grad, a1, k))
	default:
		p, q := limit(1, 8), limit(1, 8)
		return at(kp, fmt.Sprintf("Uma solução de fronteira tem componentes %d e %d. Informe o quadrado do raio da região de confiança.", p, q), p*p+q*q,
			fmt.Sprintf("A norma ao quadrado é %d^2 + %d^2 = %d, que o raio deve igualar.", p, q, p*p+q*q))
	}
}

// ---------------------------------------------------------------------------
// The KKT matrix
// ---------------------------------------------------------------------------

type kktMatrixGen struct{}

func (g *kktMatrixGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		h1, h2 := limit(2, 9), limit(2, 9)
		return at(kp, fmt.Sprintf("Uma matriz KKT tem bloco hessiano diag(%d, %d), uma linha de igualdade (1, 1) e um canto zero. Informe seu traço.", h1, h2), h1+h2,
			fmt.Sprintf("O traço é a soma das entradas diagonais: %d + %d + 0 = %d.", h1, h2, h1+h2))
	case 2:
		h1, h2 := limit(2, 9), limit(2, 9)
		return at(kp, fmt.Sprintf("A matriz KKT é [[%d, 0, 1], [0, %d, 1], [1, 1, 0]]. Informe seu determinante.", h1, h2), -(h1 + h2),
			fmt.Sprintf("Expandindo pela última coluna, obtém-se -(%d + %d) = %d, então a matriz é não singular.", h1, h2, -(h1+h2)))
	default:
		x1, x2 := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Um sistema KKT tem linha de igualdade (1, 1) com lado direito %d. Informe a primeira componente primal x1 quando a segunda componente é %d.", x1+x2, x2), x1,
			fmt.Sprintf("A igualdade fixa x1 + x2 = %d, então x1 = %d - %d = %d.", x1+x2, x1+x2, x2, x1))
	}
}

// ---------------------------------------------------------------------------
// The duality gap
// ---------------------------------------------------------------------------

type dualityGapGen struct{}

func (g *dualityGapGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		p, gap := limit(30, 90), limit(1, 15)
		return at(kp, fmt.Sprintf("Um valor primal é %d e a folga é %d. Informe o valor dual.", p, gap), p-gap,
			fmt.Sprintf("folga = primal - dual, então dual = %d - %d = %d.", p, gap, p-gap))
	case 2:
		k := limit(2, 40)
		return at(kp, fmt.Sprintf("Uma regra de parada divide a folga pela metade a cada iteração. Partindo de uma folga de %d e parando em uma tolerância de 1, informe o número de divisões pela metade necessárias.", 1<<k), k,
			fmt.Sprintf("%d dividido pela metade %d vezes chega a 1, porque 2^%d = %d.", 1<<k, k, k, 1<<k))
	default:
		g1, g2 := limit(5, 40), limit(1, 5)
		return at(kp, fmt.Sprintf("Dois pares candidatos têm folgas %d e %d. Informe a diferença entre a maior e a menor.", g1, g1-g2), g2,
			fmt.Sprintf("A maior folga é %d e a menor é %d, então a diferença é %d.", g1, g1-g2, g2))
	}
}

func registerConstrained(reg *generator.Registry) {
	reg.Register("optim.equality_lagrange", &equalityLagrangeGen{})
	reg.Register("optim.active_constraint", &activeConstraintGen{})
	reg.Register("optim.penalty", &penaltyGen{})
	reg.Register("optim.barrier", &barrierGen{})
	reg.Register("optim.augmented_lagrangian", &augmentedLagrangianGen{})
	reg.Register("optim.projected_gradient", &projectedGradientGen{})
	reg.Register("optim.active_set", &activeSetGen{})
	reg.Register("optim.trust_region_subproblem", &trustRegionSubproblemGen{})
	reg.Register("optim.kkt_matrix", &kktMatrixGen{})
	reg.Register("optim.duality_gap", &dualityGapGen{})
}
