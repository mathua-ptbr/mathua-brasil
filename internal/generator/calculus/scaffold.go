package calculus

import (
	"github.com/chuma-beep/mathua/internal/generator"
)

// Ensure generators implement generator.ScaffoldProblem.
var (
	_ generator.ScaffoldProblem = (*integralSubstitutionGen)(nil)
	_ generator.ScaffoldProblem = (*integralPartsGen)(nil)
	_ generator.ScaffoldProblem = (*integralPartialFractionsGen)(nil)
	_ generator.ScaffoldProblem = (*derivOptimizationGen)(nil)
	_ generator.ScaffoldProblem = (*derivRelatedRatesGen)(nil)
	_ generator.ScaffoldProblem = (*lhopitalGen)(nil)
	_ generator.ScaffoldProblem = (*lagrangeGen)(nil)
)

func (g *integralSubstitutionGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\(\\int 3x^2 e^{x^3} \\, dx\\), escolha a substituição \\(u = x^3\\). Qual é o expoente \\(p\\) em \\(du = 3x^p \\, dx\\)?",
			Answer:        "2",
			Explanation:   "Derivar u = x^3 dá du/dx = 3x^2, então o expoente é 2.",
			PrereqConcept: "calc.deriv.power_rule",
		},
		{
			Ordinal:       2,
			Prompt:        "A integral se transforma em \\(\\int e^u \\, du = e^u + C\\). Calcule \\(e^u\\) em \\(u = 0\\).",
			Answer:        "1",
			Explanation:   "e^0 = 1.",
			PrereqConcept: "calc.integral.power_rule",
		},
		{
			Ordinal:       3,
			Prompt:        "Substitua de volta para obter \\(e^{x^k} + C\\). Qual é o expoente \\(k\\)?",
			Answer:        "3",
			Explanation:   "Substituir u = x^3 dá e^(x^3) + C, então k = 3.",
			PrereqConcept: "calc.deriv.chain_rule",
		},
	}
}

func (g *integralPartsGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Na integração por partes para \\(\\int x e^{2x} \\, dx\\), escolha \\(u = x\\). Qual é \\(du/dx\\)?",
			Answer:        "1",
			Explanation:   "Derivar x dá 1.",
			PrereqConcept: "calc.deriv.product_rule",
		},
		{
			Ordinal:       2,
			Prompt:        "Para \\(dv = e^{2x} dx\\), integre para encontrar \\(v = \\frac{1}{m} e^{2x}\\). Qual é \\(m\\)?",
			Answer:        "2",
			Explanation:   "Integrar e^(2x) dá (1/2) e^(2x), então m = 2.",
			PrereqConcept: "calc.integral.power_rule",
		},
		{
			Ordinal:       3,
			Prompt:        "Calcule o termo de fronteira \\(u v = \\frac{x}{2} e^{2x}\\) em \\(x = 2\\) dividido por \\(e^4\\).",
			Answer:        "1",
			Explanation:   "Em x = 2, (2/2) e^(2*2) = 1 e^4; dividir por e^4 dá 1.",
			PrereqConcept: "calc.integral.substitution",
		},
	}
}

func (g *integralPartialFractionsGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Fatore o denominador \\(x^2 - 1 = (x - r)(x + r)\\). Qual é a raiz positiva \\(r\\)?",
			Answer:        "1",
			Explanation:   "x^2 - 1 = (x - 1)(x + 1), então r = 1.",
			PrereqConcept: "alg.factor.trinomial",
		},
		{
			Ordinal:       2,
			Prompt:        "Em \\(\\frac{1}{x^2 - 1} = \\frac{A}{x - 1} + \\frac{B}{x + 1}\\), elimine os denominadores: \\(1 = A(x+1) + B(x-1)\\). Fazendo \\(x = 1\\), obtém-se \\(2A = ?\\)",
			Answer:        "1",
			Explanation:   "Fazendo x = 1, obtém-se 1 = A(1 + 1) + B(0) = 2A, então 2A = 1.",
			PrereqConcept: "alg.eq.multi_step",
		},
		{
			Ordinal:       3,
			Prompt:        "Fazendo \\(x = -1\\), obtém-se \\(-2B = ?\\)",
			Answer:        "1",
			Explanation:   "Fazendo x = -1, obtém-se 1 = A(0) + B(-1 - 1) = -2B, então -2B = 1.",
			PrereqConcept: "calc.integral.parts",
		},
	}
}

func (g *derivOptimizationGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Um retângulo com perímetro 20 tem largura \\(w\\) e altura \\(10 - w\\). A área é \\(A(w) = w(10 - w) = C w - w^2\\). Qual é o valor de \\(C\\)?",
			Answer:        "10",
			Explanation:   "Expandindo w(10 - w), obtém-se 10w - w^2, então C = 10.",
			PrereqConcept: "calc.deriv.power_rule",
		},
		{
			Ordinal:       2,
			Prompt:        "Calcule a derivada \\(A'(w) = 10 - 2w = 0\\) para encontrar a largura crítica \\(w\\).",
			Answer:        "5",
			Explanation:   "Resolvendo 10 - 2w = 0, obtém-se 2w = 10, então w = 5.",
			PrereqConcept: "alg.eq.multi_step",
		},
		{
			Ordinal:       3,
			Prompt:        "Calcule a área máxima \\(A(5) = 5 \\times 5\\).",
			Answer:        "25",
			Explanation:   "5 * 5 = 25.",
			PrereqConcept: "calc.deriv.optimization",
		},
	}
}

func (g *derivRelatedRatesGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para a área \\(A = \\pi r^2\\), derive em relação a \\(r\\): \\(\\frac{dA}{dr} = k \\pi r\\). Qual é o valor de \\(k\\)?",
			Answer:        "2",
			Explanation:   "A regra da potência dá d/dr(pi r^2) = 2 pi r, então k = 2.",
			PrereqConcept: "calc.deriv.power_rule",
		},
		{
			Ordinal:       2,
			Prompt:        "Usando a regra da cadeia \\(\\frac{dA}{dt} = \\frac{dA}{dr} \\frac{dr}{dt} = 2\\pi r \\frac{dr}{dt}\\), calcule o multiplicador escalar \\(2 r \\frac{dr}{dt}\\) quando \\(r = 5\\) e \\(\\frac{dr}{dt} = 3\\).",
			Answer:        "30",
			Explanation:   "2 * 5 * 3 = 30.",
			PrereqConcept: "calc.deriv.chain_rule",
		},
		{
			Ordinal:       3,
			Prompt:        "Qual é a taxa de crescimento da área \\(\\frac{dA}{dt}\\) em unidades de \\(\\pi\\) cm\\(^2\\)/s?",
			Answer:        "30",
			Explanation:   "A taxa é 30 pi cm^2/s, o que dá o escalar 30.",
			PrereqConcept: "calc.deriv.related_rates",
		},
	}
}

func (g *lhopitalGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\(\\lim_{x \\to 0} \\frac{\\sin(x)}{x}\\), qual é o valor do numerador \\(\\sin(0)\\)?",
			Answer:        "0",
			Explanation:   "sin(0) = 0, confirmando a forma indeterminada 0/0.",
			PrereqConcept: "calc.limit.concept",
		},
		{
			Ordinal:       2,
			Prompt:        "Derive o denominador \\(g(x) = x\\): qual é \\(g'(x)\\)?",
			Answer:        "1",
			Explanation:   "A derivada de x é 1.",
			PrereqConcept: "calc.deriv.power_rule",
		},
		{
			Ordinal:       3,
			Prompt:        "Aplique a regra de L'Hôpital \\(\\lim_{x \\to 0} \\frac{\\cos(x)}{1}\\). Qual é o valor de \\(\\cos(0)\\)?",
			Answer:        "1",
			Explanation:   "cos(0) = 1, então o limite é 1.",
			PrereqConcept: "calc.limit.lhopital",
		},
	}
}

func (g *lagrangeGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Maximize \\(f(x, y) = xy\\) sujeito a \\(x + y = 10\\). A condição de Lagrange \\(\\nabla f = \\lambda \\nabla g\\) dá \\(y = \\lambda\\) e \\(x = \\lambda\\), então \\(x = y\\). Qual é a razão \\(x/y\\)?",
			Answer:        "1",
			Explanation:   "Como x = y, a razão é 1.",
			PrereqConcept: "calc.deriv.partial",
		},
		{
			Ordinal:       2,
			Prompt:        "Substitua \\(x = y\\) na restrição \\(x + y = 10\\) para encontrar a coordenada ótima \\(x\\).",
			Answer:        "5",
			Explanation:   "2x = 10 implica x = 5.",
			PrereqConcept: "alg.eq.multi_step",
		},
		{
			Ordinal:       3,
			Prompt:        "Calcule o produto máximo \\(f(5, 5) = 5 \\times 5\\).",
			Answer:        "25",
			Explanation:   "5 * 5 = 25.",
			PrereqConcept: "calc.deriv.optimization",
		},
	}
}
