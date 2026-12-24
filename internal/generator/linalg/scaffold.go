package linalg

import (
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Ensure generators implement generator.ScaffoldProblem.
var (
	_ generator.ScaffoldProblem = (*eigenComputeGen)(nil)
	_ generator.ScaffoldProblem = (*diagonalizationGen)(nil)
	_ generator.ScaffoldProblem = (*cramerGen)(nil)
	_ generator.ScaffoldProblem = (*luGen)(nil)
	_ generator.ScaffoldProblem = (*qrGen)(nil)
	_ generator.ScaffoldProblem = (*svdGen)(nil)
	_ generator.ScaffoldProblem = (*jordanGen)(nil)
)

func (g *eigenComputeGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	// Representative 2x2 matrix with distinct integer eigenvalues lambda1 = 1, lambda2 = 4
	// Characteristic equation: lambda^2 - 5*lambda + 4 = 0
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Encontre o traço da matriz \\(A = \\begin{pmatrix} 2 & 2 \\\\ 1 & 3 \\end{pmatrix}\\).",
			Answer:        "5",
			Explanation:   "O traço de uma matriz é a soma das entradas da diagonal: 2 + 3 = 5.",
			PrereqConcept: "linalg.matrix.add",
		},
		{
			Ordinal:       2,
			Prompt:        "Encontre o determinante da matriz \\(A = \\begin{pmatrix} 2 & 2 \\\\ 1 & 3 \\end{pmatrix}\\).",
			Answer:        "4",
			Explanation:   "O determinante de uma matriz 2x2 é ad - bc: (2)(3) - (2)(1) = 6 - 2 = 4.",
			PrereqConcept: "linalg.det.2x2",
		},
		{
			Ordinal:       3,
			Prompt:        "Encontre o menor autovalor a partir da equação característica \\(\\lambda^2 - 5\\lambda + 4 = 0\\).",
			Answer:        "1",
			Explanation:   "Fatorando, obtém-se (lambda - 1)(lambda - 4) = 0, então o menor autovalor é 1.",
			PrereqConcept: "alg.quad.formula",
		},
	}
}

func (g *diagonalizationGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para uma matriz diagonalizável \\(A = PDP^{-1}\\) com autovalores 1, 2 e 3, calcule o traço \\(\\operatorname{tr}(A)\\).",
			Answer:        "6",
			Explanation:   "O traço é igual à soma dos autovalores: 1 + 2 + 3 = 6.",
			PrereqConcept: "linalg.eigen.compute",
		},
		{
			Ordinal:       2,
			Prompt:        "Para a mesma matriz, calcule o determinante \\(\\det(A)\\).",
			Answer:        "6",
			Explanation:   "O determinante é igual ao produto dos autovalores: (1)(2)(3) = 6.",
			PrereqConcept: "linalg.det.2x2",
		},
		{
			Ordinal:       3,
			Prompt:        "Qual é o raio espectral \\(\\rho(A) = \\max_i |\\lambda_i|\\)?",
			Answer:        "3",
			Explanation:   "O raio espectral é o maior módulo de autovalor: max(1, 2, 3) = 3.",
			PrereqConcept: "linalg.eigen.compute",
		},
	}
}

func (g *cramerGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para o sistema linear \\(2x + y = 5\\) e \\(x + 3y = 5\\), calcule o determinante dos coeficientes \\(\\det(A)\\).",
			Answer:        "5",
			Explanation:   "O determinante dos coeficientes é (2)(3) - (1)(1) = 6 - 1 = 5.",
			PrereqConcept: "linalg.det.2x2",
		},
		{
			Ordinal:       2,
			Prompt:        "Calcule o determinante modificado \\(\\det(A_x)\\) substituindo a primeira coluna pelos termos constantes \\(\\begin{pmatrix} 5 \\\\ 5 \\end{pmatrix}\\).",
			Answer:        "10",
			Explanation:   "O determinante modificado é (5)(3) - (1)(5) = 15 - 5 = 10.",
			PrereqConcept: "linalg.det.2x2",
		},
		{
			Ordinal:       3,
			Prompt:        "Aplique a regra de Cramer \\(x = \\frac{\\det(A_x)}{\\det(A)}\\) para encontrar \\(x\\).",
			Answer:        "2",
			Explanation:   "Dividindo os determinantes, obtém-se x = 10 / 5 = 2.",
			PrereqConcept: "alg.systems.substitution",
		},
	}
}

func (g *luGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para \\(A = \\begin{pmatrix} 2 & 1 \\\\ 6 & 7 \\end{pmatrix}\\), qual multiplicador de eliminação \\(m_{21} = A_{21}/A_{11}\\) zera a entrada abaixo do pivô?",
			Answer:        "3",
			Explanation:   "Dividindo as entradas, obtém-se m_21 = 6 / 2 = 3.",
			PrereqConcept: "linalg.matrix.mult",
		},
		{
			Ordinal:       2,
			Prompt:        "Calcule o segundo pivô \\(U_{22} = A_{22} - m_{21} A_{12}\\).",
			Answer:        "4",
			Explanation:   "Substituindo, obtém-se U_22 = 7 - 3(1) = 4.",
			PrereqConcept: "linalg.matrix.mult",
		},
		{
			Ordinal:       3,
			Prompt:        "Calcule \\(\\det(A)\\) usando o produto da diagonal de \\(U = \\begin{pmatrix} 2 & 1 \\\\ 0 & 4 \\end{pmatrix}\\).",
			Answer:        "8",
			Explanation:   "O determinante é U_11 * U_22 = 2 * 4 = 8.",
			PrereqConcept: "linalg.det.2x2",
		},
	}
}

func (g *qrGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para o vetor coluna \\(a_1 = \\begin{pmatrix} 3 \\\\ 4 \\end{pmatrix}\\), calcule sua norma euclidiana \\(r_{11} = \\|a_1\\|\\).",
			Answer:        "5",
			Explanation:   "A norma é sqrt(3^2 + 4^2) = sqrt(9 + 16) = sqrt(25) = 5.",
			PrereqConcept: "linalg.inner_product",
		},
		{
			Ordinal:       2,
			Prompt:        "Dados o vetor unitário \\(q_1 = \\begin{pmatrix} 3/5 \\\\ 4/5 \\end{pmatrix}\\) e \\(a_2 = \\begin{pmatrix} 5 \\\\ 0 \\end{pmatrix}\\), calcule o produto interno da projeção \\(r_{12} = q_1 \\cdot a_2\\).",
			Answer:        "3",
			Explanation:   "O produto escalar é (3/5)(5) + (4/5)(0) = 3.",
			PrereqConcept: "linalg.inner_product",
		},
		{
			Ordinal:       3,
			Prompt:        "Subtraia a projeção \\(u_2 = a_2 - r_{12} q_1 = \\begin{pmatrix} 5 - 9/5 \\\\ -12/5 \\end{pmatrix} = \\begin{pmatrix} 16/5 \\\\ -12/5 \\end{pmatrix}\\). Calcule a norma \\(r_{22} = \\|u_2\\|\\).",
			Answer:        "4",
			Explanation:   "A norma é sqrt((16/5)^2 + (-12/5)^2) = sqrt(400/25) = sqrt(16) = 4.",
			PrereqConcept: "linalg.decomp.lu",
		},
	}
}

func (g *svdGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Para a matriz diagonal \\(\\Sigma = \\operatorname{diag}(4, 3)\\), calcule o traço de Gram \\(\\operatorname{tr}(A^T A) = \\sigma_1^2 + \\sigma_2^2\\).",
			Answer:        "25",
			Explanation:   "Elevando ao quadrado e somando os valores singulares, obtém-se 4^2 + 3^2 = 16 + 9 = 25.",
			PrereqConcept: "linalg.matrix.mult",
		},
		{
			Ordinal:       2,
			Prompt:        "Calcule o determinante de Gram \\(\\det(A^T A) = \\sigma_1^2 \\sigma_2^2\\).",
			Answer:        "144",
			Explanation:   "Multiplicando os valores singulares ao quadrado, obtém-se 16 * 9 = 144.",
			PrereqConcept: "linalg.det.2x2",
		},
		{
			Ordinal:       3,
			Prompt:        "Qual é o número de condição \\(\\kappa(A) = \\sigma_1 / \\sigma_2\\) se \\(\\sigma_1 = 6\\) e \\(\\sigma_2 = 2\\)?",
			Answer:        "3",
			Explanation:   "Dividindo o maior pelo menor valor singular, obtém-se 6 / 2 = 3.",
			PrereqConcept: "linalg.eigen.compute",
		},
	}
}

func (g *jordanGen) ScaffoldSteps(ctx generator.GeneratorContext) []generator.ScaffoldStep {
	return []generator.ScaffoldStep{
		{
			Ordinal:       1,
			Prompt:        "Uma matriz 3x3 tem forma de Jordan com autovalor \\(\\lambda = 2\\) de multiplicidade algébrica 3. Qual é \\(\\operatorname{tr}(A)\\)?",
			Answer:        "6",
			Explanation:   "O traço é igual à soma dos autovalores contados com multiplicidade algébrica: 2 + 2 + 2 = 6.",
			PrereqConcept: "linalg.eigen.compute",
		},
		{
			Ordinal:       2,
			Prompt:        "Se \\(A - 2I\\) tem posto 2, qual é a multiplicidade geométrica \\(\\dim \\ker(A - 2I)\\)?",
			Answer:        "1",
			Explanation:   "Pelo teorema do posto e da nulidade, nulidade = 3 - posto = 3 - 2 = 1.",
			PrereqConcept: "linalg.rank.nullity",
		},
		{
			Ordinal:       3,
			Prompt:        "Com multiplicidade algébrica 3 e multiplicidade geométrica 1, qual é o tamanho do único bloco de Jordan?",
			Answer:        "3",
			Explanation:   "Um único autovetor corresponde a um bloco de Jordan que abrange toda a multiplicidade algébrica de 3.",
			PrereqConcept: "linalg.decomp.svd",
		},
	}
}

// formatInt is a helper to format integer answers cleanly.
func formatInt(n int) string {
	return strconv.Itoa(n)
}
