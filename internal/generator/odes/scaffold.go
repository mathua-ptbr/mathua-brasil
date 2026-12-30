package odes

import (
	"github.com/chuma-beep/mathua/internal/generator"
)

// Ensure generators implement generator.ScaffoldProblem.
var (
	_ generator.ScaffoldProblem = (*separableGen)(nil)
	_ generator.ScaffoldProblem = (*linearFirstGen)(nil)
	_ generator.ScaffoldProblem = (*exactGen)(nil)
	_ generator.ScaffoldProblem = (*homogeneousGen)(nil)
	_ generator.ScaffoldProblem = (*nonhomogeneousGen)(nil)
	_ generator.ScaffoldProblem = (*variationParamsGen)(nil)
)

func (g *separableGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\(y \\frac{dy}{dx} = 2x\\), separe as variáveis e integre o lado do \\(x\\): avalie \\(\\int_0^3 2x \\, dx\\).",
			Answer:        "9",
			Explanation:   "Integrando 2x obtém-se x^2; avaliando de 0 a 3 resulta 3^2 - 0 = 9.",
			PrereqConcept: "calc.integral.power_rule",
		},
		{
			Ordinal:       2,
			Prompt:        "Dada a condição inicial \\(y(0) = 4\\), avalie a constante de integração inicial \\([y(0)]^2\\).",
			Answer:        "16",
			Explanation:   "Elevando ao quadrado o valor inicial obtém-se 4^2 = 16.",
			PrereqConcept: "ode.basics.concept",
		},
		{
			Ordinal:       3,
			Prompt:        "Combine para encontrar \\([y(3)]^2 = 9 + 16\\).",
			Answer:        "25",
			Explanation:   "Somando a integral separada à constante obtém-se 9 + 16 = 25.",
			PrereqConcept: "calc.integral.substitution",
		},
	}
}

func (g *linearFirstGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\(y' + 2y = 4\\), encontre o coeficiente do expoente \\(k\\) no fator integrante \\(\\mu(x) = e^{kx}\\).",
			Answer:        "2",
			Explanation:   "O fator integrante é exp(integral 2 dx) = exp(2x), resultando no coeficiente do expoente 2.",
			PrereqConcept: "calc.deriv.exp_log",
		},
		{
			Ordinal:       2,
			Prompt:        "Multiplique por \\(\\mu\\) e integre \\(\\int 4 e^{2x} \\, dx = A e^{2x}\\). Qual é \\(A\\)?",
			Answer:        "2",
			Explanation:   "Integrando obtém-se (4/2) e^(2x) = 2 e^(2x), então A = 2.",
			PrereqConcept: "calc.integral.power_rule",
		},
		{
			Ordinal:       3,
			Prompt:        "Para a solução geral \\(y(x) = 2 + C e^{-2x}\\) com \\(y(0) = 5\\), resolva para \\(C\\).",
			Answer:        "3",
			Explanation:   "Fazendo x = 0 obtém-se 2 + C = 5, logo C = 3.",
			PrereqConcept: "ode.first_order.separable",
		},
	}
}

func (g *exactGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\((3x^2 y + 2x) dx + (x^3 + 4y) dy = 0\\), calcule \\(\\frac{\\partial M}{\\partial y}\\) em \\((1, 1)\\).",
			Answer:        "3",
			Explanation:   "Derivando M = 3x^2 y + 2x em relação a y, tratando x como constante, obtém-se 3x^2 = 3(1)^2 = 3.",
			PrereqConcept: "calc.deriv.implicit",
		},
		{
			Ordinal:       2,
			Prompt:        "Integre \\(M(x, y)\\) em relação a \\(x\\) para obter a função potencial \\(\\Psi(x, y) = x^3 y + x^2 + 2y^2\\). Avalie \\(\\Psi(1, 1)\\).",
			Answer:        "4",
			Explanation:   "Substituindo (1, 1) obtém-se (1)^3(1) + (1)^2 + 2(1)^2 = 1 + 1 + 2 = 4.",
			PrereqConcept: "calc.integral.indefinite",
		},
		{
			Ordinal:       3,
			Prompt:        "Dada a condição inicial \\(y(1) = 1\\), qual é a primeira constante de integração \\(C = \\Psi(1, 1)\\)?",
			Answer:        "4",
			Explanation:   "A primeira integral é Psi(x, y) = C, então C = Psi(1, 1) = 4.",
			PrereqConcept: "ode.first_order.linear",
		},
	}
}

func (g *homogeneousGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Calcule o discriminante \\(\\Delta = b^2 - 4ac\\) para a equação característica de \\(y'' - 5y' + 6y = 0\\).",
			Answer:        "1",
			Explanation:   "Aqui a = 1, b = -5, c = 6. O discriminante é (-5)^2 - 4(1)(6) = 25 - 24 = 1.",
			PrereqConcept: "alg.quad.formula",
		},
		{
			Ordinal:       2,
			Prompt:        "Encontre a menor raiz de \\(r^2 - 5r + 6 = 0\\).",
			Answer:        "2",
			Explanation:   "Fatorando obtém-se (r - 2)(r - 3) = 0, então as raízes são 2 e 3; a menor raiz é 2.",
			PrereqConcept: "alg.quad.formula",
		},
		{
			Ordinal:       3,
			Prompt:        "Encontre a maior raiz de \\(r^2 - 5r + 6 = 0\\).",
			Answer:        "3",
			Explanation:   "A maior raiz é 3.",
			PrereqConcept: "ode.first_order.linear",
		},
	}
}

func (g *nonhomogeneousGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Em qual frequência angular \\(\\omega_0\\) ocorre ressonância pura para \\(y'' + 16y = \\cos(\\omega t)\\)?",
			Answer:        "4",
			Explanation:   "A ressonância ocorre quando omega = omega_0 = sqrt(16) = 4.",
			PrereqConcept: "ode.second_order.homogeneous",
		},
		{
			Ordinal:       2,
			Prompt:        "Encontre a solução particular constante \\(y_p\\) para \\(y'' + 3y' + 2y = 8\\).",
			Answer:        "4",
			Explanation:   "Para y_p constante, as derivadas se anulam: 2*y_p = 8, logo y_p = 4.",
			PrereqConcept: "alg.eq.vars_both_sides",
		},
		{
			Ordinal:       3,
			Prompt:        "Para \\(y(x) = C_1 \\cos(4x) + y_p\\) com \\(y_p = 4\\) e condição inicial \\(y(0) = 9\\), determine \\(C_1\\).",
			Answer:        "5",
			Explanation:   "Em x = 0, y(0) = C_1 + 4 = 9, logo C_1 = 9 - 4 = 5.",
			PrereqConcept: "ode.second_order.homogeneous",
		},
	}
}

func (g *variationParamsGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Calcule o wronskiano \\(W(e^{2x}, e^{5x})\\) avaliado em \\(x = 0\\).",
			Answer:        "3",
			Explanation:   "W = y1 y2' - y1' y2 = (1)(5) - (2)(1) = 5 - 2 = 3.",
			PrereqConcept: "ode.wronskian",
		},
		{
			Ordinal:       2,
			Prompt:        "Na variação dos parâmetros com \\(W = 3\\) e função forçante \\(g(x) = 6\\), calcule o módulo da derivada do parâmetro \\(|u_1'(0)| = |-y_2(0) g(0) / W|\\).",
			Answer:        "2",
			Explanation:   "A avaliação resulta em |-(1)(6) / 3| = |-2| = 2.",
			PrereqConcept: "ode.second_order.homogeneous",
		},
		{
			Ordinal:       3,
			Prompt:        "Se \\(u_1(x) = -2x\\) e \\(y_1(x) = 1\\), calcule o módulo da componente da solução particular \\(u_1(1) y_1(1)\\).",
			Answer:        "2",
			Explanation:   "|-2(1)(1)| = 2.",
			PrereqConcept: "ode.second_order.nonhomogeneous",
		},
	}
}
