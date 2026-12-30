package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Convex optimization and duality. Every family computes a bound, a primal or
// dual value, a gap or a tableau entry from drawn coefficients.

// ---------------------------------------------------------------------------
// Linear programming standard form
// ---------------------------------------------------------------------------

type lpStandardFormGen struct{}

func (g *lpStandardFormGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b, x, y := limit(1, 6), limit(1, 6), limit(1, 6), limit(1, 6)
		c := a*x + b*y + limit(1, 9)
		return at(kp, fmt.Sprintf("A restrição %d x + %d y ≤ %d é reescrita na forma padrão com uma variável de folga s. Em (x, y) = (%d, %d), informe s.", a, b, c, x, y), c-a*x-b*y,
			fmt.Sprintf("A folga é c - ax - by = %d - %d - %d = %d.", c, a*x, b*y, c-a*x-b*y))
	case 2:
		vars, ineq := limit(2, 6), limit(1, 5)
		return at(kp, fmt.Sprintf("Um programa linear tem %d variáveis de decisão e %d restrições de desigualdade. Converter para a forma padrão adiciona uma variável de folga por desigualdade. Informe o número de variáveis na forma padrão.", vars, ineq), vars+ineq,
			fmt.Sprintf("%d variáveis de decisão mais %d variáveis de folga resultam em %d variáveis.", vars, ineq, vars+ineq))
	default:
		n, m := limit(6, 20), limit(2, 4)
		return at(kp, fmt.Sprintf("Um programa linear na forma padrão tem %d variáveis e %d restrições de igualdade, com matriz de restrições de posto completo. Informe o número de variáveis não básicas.", n, m), n-m,
			fmt.Sprintf("Uma solução básica define n - m variáveis como zero, então %d - %d = %d variáveis são não básicas.", n, m, n-m))
	}
}

// ---------------------------------------------------------------------------
// Basic feasible solutions
// ---------------------------------------------------------------------------

type basicSolutionGen struct{}

func (g *basicSolutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, c, d := limit(1, 4), limit(1, 3), limit(1, 4)
		x, y := limit(1, 9), limit(1, 9)
		b1, b2 := a*x, c*x+d*y
		return at(kp, fmt.Sprintf("Uma base produz as equações %d x = %d e %d x + %d y = %d. Informe a variável básica x.", a, b1, c, d, b2), x,
			fmt.Sprintf("A primeira equação dá x = %d / %d = %d, e a segunda então dá y = %d.", b1, a, x, y))
	case 2:
		a, b, x, y := limit(2, 6), limit(1, 5), limit(1, 9), limit(1, 9)
		slack := limit(0, 9)
		return at(kp, fmt.Sprintf("Uma solução básica tem x = %d e y = %d, e a restrição é %d x + %d y ≤ %d. Informe sua folga.", x, y, a, b, a*x+b*y+slack), slack,
			fmt.Sprintf("ax + by = %d·%d + %d·%d = %d, então a folga é %d - %d = %d.", a, x, b, y, a*x+b*y, a*x+b*y+slack, a*x+b*y, slack))
	default:
		n, m := limit(4, 13), limit(2, 4)
		return at(kp, fmt.Sprintf("Um PL na forma padrão tem %d variáveis e %d restrições. Informe o número de bases, ou seja, o número de maneiras de escolher %d colunas básicas.", n, m, m), binomial(n, m),
			fmt.Sprintf("Escolher %d colunas entre %d dá %d bases.", m, n, binomial(n, m)))
	}
}

// ---------------------------------------------------------------------------
// The simplex pivot
// ---------------------------------------------------------------------------

type simplexPivotGen struct{}

func (g *simplexPivotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		worst := -limit(1, 9)
		return at(kp, fmt.Sprintf("Os custos reduzidos de três candidatos a entrar são %d, %d e %d. Informe o custo reduzido mais negativo, que a regra de pivoteamento seleciona.", worst, worst+limit(0, 4), worst+limit(0, 6)), worst,
			fmt.Sprintf("O coeficiente mais negativo é %d, então essa coluna entra na base.", worst))
	case 2:
		a, b, val := limit(1, 4), limit(1, 5), limit(1, 9)
		return at(kp, fmt.Sprintf("Em um teste de razão, a linha tem entradas %d e %d, e o lado direito é %d. Insira a razão para a primeira entrada, arredondada para baixo.", a, b, val), val/a,
			fmt.Sprintf("A razão é %d / %d, que arredonda para baixo como %d.", val, a, val/a))
	default:
		pivot, factor, entry := limit(2, 6), limit(1, 4), limit(1, 9)
		return at(kp, fmt.Sprintf("Um pivô divide sua linha por %d. Outra linha é atualizada como nova = antiga - %d·linha_pivô. Sua entrada atual na coluna do pivô é %d, então nova = antiga - %d·1. Insira a nova entrada quando antiga = %d.", pivot, factor, factor, factor, entry), entry-factor,
			fmt.Sprintf("A atualização é %d - %d·1 = %d.", entry, factor, entry-factor))
	}
}

// ---------------------------------------------------------------------------
// The dual linear program
// ---------------------------------------------------------------------------

type lpDualGen struct{}

func (g *lpDualGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		b := limit(2, 20)
		return at(kp, fmt.Sprintf("Um problema primal de maximização tem o lado direito b = (%d, %d). Seu dual minimiza bᵀy. Insira o coeficiente de y1 na função objetivo dual.", b, limit(2, 20)), b,
			fmt.Sprintf("A função objetivo dual é %d y1 + ... então o coeficiente de y1 é %d.", b, b))
	case 2:
		m := limit(3, 30)
		return at(kp, fmt.Sprintf("Um problema primal tem %d restrições de desigualdade. Insira o número de variáveis duais.", m), m,
			fmt.Sprintf("Cada variável dual pertence a uma restrição primal, então há %d.", m))
	default:
		n, m := limit(2, 6), limit(7, 20)
		return at(kp, fmt.Sprintf("Um problema primal tem %d variáveis e %d restrições. Insira o número de variáveis duais menos o número de variáveis primais.", n, m), m-n,
			fmt.Sprintf("O dual tem %d variáveis, então %d - %d = %d.", m, m, n, m-n))
	}
}

// ---------------------------------------------------------------------------
// The Lagrange dual function
// ---------------------------------------------------------------------------

type dualFunctionGen struct{}

func (g *dualFunctionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		c, y, a, x, b := limit(2, 9), limit(1, 5), limit(1, 3), limit(1, 8), limit(1, 9)
		return at(kp, fmt.Sprintf("Para L(x, y) = %d x - %d(%d x - %d) com x = %d, insira L.", c, y, a, b, x), c*x-y*(a*x-b),
			fmt.Sprintf("L = %d·%d - %d(%d·%d - %d) = %d.", c, x, y, a, x, b, c*x-y*(a*x-b)))
	case 2:
		c, b := limit(2, 9), limit(1, 20)
		y := c
		return at(kp, fmt.Sprintf("O lagrangiano é %d x - y(x - %d) sobre x ≥ 0. No y dual-ótimo = %d o coeficiente de x se anula e o valor dual é y b. Insira esse valor.", c, b, y), y*b,
			fmt.Sprintf("Com y = %d o valor é %d·%d = %d.", y, y, b, y*b))
	default:
		p, d := limit(10, 60), limit(1, 9)
		return at(kp, fmt.Sprintf("Um valor primal viável é %d e um valor dual viável é %d. Insira a lacuna de dualidade p - d.", p, p-d), d,
			fmt.Sprintf("A lacuna é %d - %d = %d, que a dualidade fraca mantém não negativa.", p, p-d, d))
	}
}

// ---------------------------------------------------------------------------
// Weak duality
// ---------------------------------------------------------------------------

type weakDualityGen struct{}

func (g *weakDualityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		p, d := limit(20, 90), limit(1, 15)
		return at(kp, fmt.Sprintf("Um objetivo primal viável é %d e um objetivo dual viável é %d. Insira a lacuna.", p, p-d), d,
			fmt.Sprintf("%d - %d = %d, e a dualidade fraca diz que a lacuna não pode ser negativa.", p, p-d, d))
	case 2:
		a := limit(1, 4)
		c := a*limit(1, 5) + limit(0, 4)
		y := limit(1, c/a)
		return at(kp, fmt.Sprintf("Um y dual-viável tem Aᵀy ≤ c. Para uma coluna com a = %d, y = %d e c = %d, insira o custo reduzido c - a y.", a, y, c), c-a*y,
			fmt.Sprintf("O custo reduzido é %d - %d·%d = %d, que a viabilidade dual mantém não negativo.", c, a, y, c-a*y))
	default:
		p, d := limit(30, 80), limit(2, 20)
		return at(kp, fmt.Sprintf("Para uma minimização, um limite inferior dual viável é %d e um valor primal viável é %d. Insira a lacuna.", d, d+p), p,
			fmt.Sprintf("A lacuna é %d - %d = %d.", d+p, d, p))
	}
}

// ---------------------------------------------------------------------------
// Strong duality
// ---------------------------------------------------------------------------

type strongDualityGen struct{}

func (g *strongDualityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		opt := limit(10, 80)
		return at(kp, fmt.Sprintf("Um problema convexo satisfaz a condição de Slater. Seu ótimo dual é %d e a dualidade forte vale. Insira o ótimo primal.", opt), opt,
			fmt.Sprintf("A dualidade forte faz os dois ótimos serem iguais, então o ótimo primal é %d.", opt))
	case 2:
		y, b := limit(1, 6), limit(2, 20)
		return at(kp, fmt.Sprintf("Em um ótimo primal-dual o multiplicador y = %d é positivo e a restrição é a x - %d ≤ 0. A folga complementar força que ela seja ativa. Insira a x.", y, b), b,
			fmt.Sprintf("Um multiplicador positivo força folga zero, então a x = %d.", b))
	default:
		p, d := limit(20, 60), limit(1, 8)
		return at(kp, fmt.Sprintf("Um valor primal é %d e um valor dual é %d. Insira a lacuna como porcentagem do valor primal, arredondada para baixo.", p, p-d), d*100/p,
			fmt.Sprintf("A lacuna é %d, que é %d por cento de %d.", d, d*100/p, p))
	}
}

// ---------------------------------------------------------------------------
// Complementary slackness
// ---------------------------------------------------------------------------

type complementarySlacknessGen struct{}

func (g *complementarySlacknessGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		slack, mult := limit(0, 6), limit(1, 5)
		return at(kp, fmt.Sprintf("Em um ponto candidato uma restrição tem folga %d e multiplicador %d. Insira o produto multiplicador·folga, que a folga complementar exige ser zero em um ótimo.", slack, mult), mult*slack,
			fmt.Sprintf("O produto é %d·%d = %d. Em um ótimo ele deve se anular, então um produto não nulo rejeita o candidato.", mult, slack, mult*slack))
	case 2:
		tight, slack := limit(1, 6), limit(1, 9)
		return at(kp, fmt.Sprintf("Em um ótimo candidato uma restrição é ativa com multiplicador %d e outra tem folga positiva %d. A folga complementar força o segundo multiplicador a zero. Insira a soma dos dois multiplicadores.", tight, slack), tight,
			fmt.Sprintf("A restrição ativa contribui com %d e a restrição com folga contribui com 0, então a soma é %d.", tight, tight))
	default:
		a, y, x, slack := limit(1, 4), limit(1, 5), limit(1, 6), limit(0, 9)
		b := a*x + slack
		return at(kp, fmt.Sprintf("Um multiplicador é y = %d, a restrição é %d x ≤ %d e x = %d. Insira y·(%d - %d x).", y, a, b, x, b, a), y*slack,
			fmt.Sprintf("A folga é %d - %d·%d = %d, então o termo complementar é %d·%d = %d.", b, a, x, slack, y, slack, y*slack))
	}
}

// ---------------------------------------------------------------------------
// Shadow prices
// ---------------------------------------------------------------------------

type shadowPriceGen struct{}

func (g *shadowPriceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		opt, price, delta := limit(20, 70), limit(1, 6), limit(1, 5)
		return at(kp, fmt.Sprintf("Uma restrição tem preço sombra %d e seu lado direito aumenta em %d. Insira o novo objetivo ótimo quando o ótimo antigo era %d.", price, delta, opt), opt+price*delta,
			fmt.Sprintf("O objetivo aumenta em %d·%d = %d, então o novo valor é %d.", price, delta, price*delta, opt+price*delta))
	case 2:
		opt, price, delta := limit(15, 60), limit(1, 5), limit(1, 4)
		return at(kp, fmt.Sprintf("Um lado direito diminui em %d e seu preço-sombra é %d. Informe a variação do objetivo ótimo, usando um número negativo para uma diminuição, quando o ótimo antigo era %d.", delta, price, opt), -price*delta,
			fmt.Sprintf("A variação é -%d·%d = %d, resultando em um objetivo de %d.", price, delta, -price*delta, opt-price*delta))
	default:
		p1, p2 := limit(2, 9), limit(1, 8)
		return at(kp, fmt.Sprintf("Uma restrição tem preço-sombra %d e outra tem preço-sombra %d. Informe a diferença do maior menos o menor.", p1, p2), absInt(p1-p2),
			fmt.Sprintf("O maior preço é %d, o menor é %d e a diferença é %d.", maxInt(p1, p2), minInt(p1, p2), absInt(p1-p2)))
	}
}

// ---------------------------------------------------------------------------
// Sensitivity ranges
// ---------------------------------------------------------------------------

type lpSensitivityGen struct{}

func (g *lpSensitivityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		low, high := limit(1, 9), limit(10, 20)
		return at(kp, fmt.Sprintf("O intervalo admissível para um lado direito é [%d, %d]. Informe sua largura.", low, high), high-low,
			fmt.Sprintf("A largura é %d - %d = %d.", high, low, high-low))
	case 2:
		c, a, y := limit(2, 8), limit(1, 4), limit(1, 5)
		newC := c + limit(1, 6)
		return at(kp, fmt.Sprintf("Um custo reduzido é c - a y com c = %d, a = %d e y = %d. Depois que c aumenta para %d, informe o novo custo reduzido.", c, a, y, newC), newC-a*y,
			fmt.Sprintf("O novo custo reduzido é %d - %d·%d = %d. Um valor negativo faria a variável entrar na base.", newC, a, y, newC-a*y))
	default:
		opt, price, delta := limit(10, 50), limit(1, 5), limit(1, 4)
		return at(kp, fmt.Sprintf("Uma mudança de coeficiente aumenta o objetivo ótimo em preço-sombra %d vezes uma variação do lado direito de %d. Informe o novo ótimo quando o ótimo antigo era %d.", price, delta, opt), opt+price*delta,
			fmt.Sprintf("O aumento é %d·%d = %d, então o novo ótimo é %d.", price, delta, price*delta, opt+price*delta))
	}
}

// ---------------------------------------------------------------------------
// Karush-Kuhn-Tucker conditions
// ---------------------------------------------------------------------------

type kktGen struct{}

func (g *kktGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		gradF, mult, gradG := limit(2, 12), limit(1, 5), limit(1, 6)
		return at(kp, fmt.Sprintf("Um candidato tem gradiente do objetivo igual a %d e multiplicador %d vezes um gradiente de restrição de %d. Informe o resíduo de estacionariedade grad f + mult·grad g.", gradF, mult, gradG), gradF+mult*gradG,
			fmt.Sprintf("O resíduo é %d + %d·%d = %d; as condições KKT exigem que ele seja zero.", gradF, mult, gradG, gradF+mult*gradG))
	case 2:
		a, k := limit(2, 9), limit(1, 9)
		lambda := k * a
		return at(kp, fmt.Sprintf("A estacionariedade para um candidato KKT é %d x + %d = 0, onde o segundo termo é um multiplicador vezes um gradiente de restrição. Informe a solução inteira x.", a, lambda), -k,
			fmt.Sprintf("Resolvendo %d x = -%d obtém-se x = %d.", a, lambda, -k))
	default:
		mult, slack := limit(1, 5), limit(0, 6)
		return at(kp, fmt.Sprintf("Um candidato KKT tem multiplicador %d e a folga da restrição correspondente %d. Informe o produto complementar.", mult, slack), mult*slack,
			fmt.Sprintf("O produto é %d·%d = %d. Em um ótimo, a folga complementar o força a zero, então um produto positivo indica que este candidato falha na condição.", mult, slack, mult*slack))
	}
}

// ---------------------------------------------------------------------------
// Slater's condition
// ---------------------------------------------------------------------------

type slaterGen struct{}

func (g *slaterGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a := limit(3, 40)
		return at(kp, fmt.Sprintf("Uma restrição é x < %d e x deve ser um inteiro. Informe o maior inteiro x que a satisfaz estritamente.", a), a-1,
			fmt.Sprintf("O maior inteiro abaixo de %d é %d.", a, a-1))
	case 2:
		a, x := limit(2, 15), limit(1, 5)
		return at(kp, fmt.Sprintf("Uma restrição é %d - x > 0 e o candidato é x = %d. Informe sua margem de viabilidade estrita.", a, x), a-x,
			fmt.Sprintf("A margem é %d - %d = %d; um valor positivo significa que o ponto é estritamente viável.", a, x, a-x))
	default:
		left, gap := limit(1, 9), limit(1, 5)
		right := left + 2*gap
		mid := left + gap
		return at(kp, fmt.Sprintf("Um conjunto viável convexo contém os dois pontos %d e %d. Informe o ponto médio inteiro dos dois extremos, que é estritamente interior.", left, right), mid,
			fmt.Sprintf("O ponto médio é (%d + %d)/2 = %d, que está estritamente entre os extremos.", left, right, mid))
	}
}

// binomial counts the ways to choose k of n columns, which is the number of
// candidate bases in a standard-form linear program.
func binomial(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	result := 1
	for i := 1; i <= k; i++ {
		result = result * (n - k + i) / i
	}
	return result
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func registerConvex(reg *generator.Registry) {
	reg.Register("optim.lp_standard_form", &lpStandardFormGen{})
	reg.Register("optim.basic_solution", &basicSolutionGen{})
	reg.Register("optim.simplex_pivot", &simplexPivotGen{})
	reg.Register("optim.lp_dual", &lpDualGen{})
	reg.Register("optim.dual_function", &dualFunctionGen{})
	reg.Register("optim.weak_duality", &weakDualityGen{})
	reg.Register("optim.strong_duality", &strongDualityGen{})
	reg.Register("optim.complementary_slackness", &complementarySlacknessGen{})
	reg.Register("optim.shadow_price", &shadowPriceGen{})
	reg.Register("optim.lp_sensitivity", &lpSensitivityGen{})
	reg.Register("optim.kkt", &kktGen{})
	reg.Register("optim.slater", &slaterGen{})
}
