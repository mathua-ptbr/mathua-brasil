package optimization

import (
	"fmt"
)

// wave14FamiliesC covers the numerical kernels a solver relies on.
var wave14FamiliesC = map[string][3]func() trio{
	"optim.kkt_solver": {
		func() trio {
			constraints := limit(2, 40)
			return mk(fmt.Sprintf("Um sistema KKT tem %d restrições de igualdade. Digite a ordem do complemento de Schur nos multiplicadores.", constraints), constraints,
				fmt.Sprintf("Eliminar o bloco primal deixa uma equação por restrição, então a ordem é %d.", constraints))
		},
		func() trio {
			variables, constraints := limit(4, 12), limit(1, 4)
			return mk(fmt.Sprintf("Uma matriz KKT tem %d variáveis primais e %d restrições. Digite sua ordem.", variables, constraints), variables+constraints,
				fmt.Sprintf("%d + %d = %d.", variables, constraints, variables+constraints))
		},
		func() trio {
			negative, positive := limit(1, 4), limit(1, 6)
			return mk(fmt.Sprintf("Uma fatoração simétrica reporta %d autovalores negativos e %d positivos. Informe a contagem de negativos.", negative, positive), negative,
				fmt.Sprintf("A fatoração reporta %d autovalores negativos diretamente.", negative))
		},
	},
	"optim.inertia_correction": {
		func() trio {
			negative, shift := limit(1, 4), limit(1, 20)
			return mk(fmt.Sprintf("Um hessiano reduzido tem menor autovalor -%d e a correção adiciona um deslocamento de %d. Informe o menor autovalor deslocado.", negative, shift), shift-negative,
				fmt.Sprintf("-%d + %d = %d.", negative, shift, shift-negative))
		},
		func() trio {
			expected, found := limit(2, 20), limit(0, 3)
			return mk(fmt.Sprintf("Uma região de confiança espera %d autovalores negativos e a fatoração reporta %d. Informe a contagem que falta.", expected, found), expected-found,
				fmt.Sprintf("%d - %d = %d.", expected, found, expected-found))
		},
		func() trio {
			attempts := limit(2, 40)
			return mk(fmt.Sprintf("Uma correção de inércia refatora %d vezes e a primeira tentativa é contada. Informe os deslocamentos tentados após a primeira.", attempts), attempts-1,
				fmt.Sprintf("%d - 1 = %d deslocamentos adicionais.", attempts, attempts-1))
		},
	},
	"optim.regularized_newton": {
		func() trio {
			hessian, damping, step := limit(2, 6), limit(1, 4), limit(1, 5)
			return mk(fmt.Sprintf("Um passo de Newton amortecido resolve (h + μ) s = -g com h = %d, μ = %d e g = %d·(h + μ). Informe a magnitude do passo.", hessian, damping, step), step,
				fmt.Sprintf("s = %d·%d/%d = %d.", step, hessian+damping, hessian+damping, step))
		},
		func() trio {
			increase, rounds := limit(2, 20), limit(1, 3)
			value := 1
			for i := 0; i < rounds; i++ {
				value *= increase
			}
			return mk(fmt.Sprintf("Um parâmetro de amortecimento de 1 é multiplicado por %d em cada um dos %d passos falhos. Informe o amortecimento final.", increase, rounds), value,
				fmt.Sprintf("%d^%d = %d.", increase, rounds, value))
		},
		func() trio {
			gradient, curvature := limit(2, 9), limit(1, 5)
			return mk(fmt.Sprintf("Um passo de Levenberg-Marquardt é -g/(h + μ) com g = %d·(h + μ) e h + μ = %d. Informe a magnitude.", gradient, curvature), gradient,
				fmt.Sprintf("%d·%d/%d = %d.", gradient, curvature, curvature, gradient))
		},
	},
	"optim.iterative_refinement": {
		func() trio {
			digits, perRound, rounds := limit(12, 16), limit(2, 4), limit(1, 3)
			return mk(fmt.Sprintf("Uma resolução tem %d dígitos exatos e cada refinamento recupera %d. Informe os dígitos após %d rodadas.", digits, perRound, rounds), digits+perRound*rounds,
				fmt.Sprintf("%d + %d·%d = %d.", digits, perRound, rounds, digits+perRound*rounds))
		},
		func() trio {
			residual, correction := limit(4, 12), limit(1, 5)
			return mk(fmt.Sprintf("Um resíduo de %d é reduzido em %d após uma correção. Informe o resíduo restante.", residual, correction), residual-correction,
				fmt.Sprintf("%d - %d = %d.", residual, correction, residual-correction))
		},
		func() trio {
			rounds, solves := limit(2, 20), limit(1, 3)
			return mk(fmt.Sprintf("Cada uma das %d rodadas de refinamento usa %d resoluções com a mesma fatoração. Informe as resoluções.", rounds, solves), rounds*solves,
				fmt.Sprintf("%d·%d = %d.", rounds, solves, rounds*solves))
		},
	},
	"optim.finite_difference": {
		func() trio {
			variables := limit(2, 40)
			return mk(fmt.Sprintf("Um gradiente por diferença avançada precisa de uma avaliação extra por variável para %d variáveis. Informe as avaliações incluindo o ponto base.", variables), variables+1,
				fmt.Sprintf("%d + 1 = %d avaliações.", variables, variables+1))
		},
		func() trio {
			variables := limit(2, 40)
			return mk(fmt.Sprintf("Um gradiente por diferença central avalia a função duas vezes por variável para %d variáveis. Informe as avaliações.", variables), 2*variables,
				fmt.Sprintf("2·%d = %d.", variables, 2*variables))
		},
		func() trio {
			digits := limit(6, 40)
			return mk(fmt.Sprintf("Os erros de truncamento e de arredondamento de uma diferença avançada se equilibram perto de 10^-%d. Informe o expoente do melhor passo.", digits), digits,
				fmt.Sprintf("O equilíbrio fica perto de 10^-%d, então o expoente é %d.", digits, digits))
		},
	},
	"optim.complex_step": {
		func() trio {
			variables, directions := limit(2, 40), 1
			return mk(fmt.Sprintf("Um gradiente por passo complexo usa uma avaliação por variável para %d variáveis. Informe as avaliações.", variables), variables*directions,
				fmt.Sprintf("%d·%d = %d avaliações.", variables, directions, variables*directions))
		},
		func() trio {
			digits := limit(10, 40)
			return mk(fmt.Sprintf("Um passo complexo pode ser tão pequeno quanto 10^-%d antes que o termo de segunda ordem domine. Informe o expoente.", digits), digits,
				fmt.Sprintf("O expoente utilizável é %d.", digits))
		},
		func() trio {
			variables := limit(2, 40)
			return mk(fmt.Sprintf("Um gradiente por passo complexo avalia %d variáveis uma vez cada. Informe as avaliações.", variables), variables,
				fmt.Sprintf("Uma avaliação por variável dá %d.", variables))
		},
	},
	"optim.autodiff": {
		func() trio {
			operations := limit(4, 40)
			return mk(fmt.Sprintf("Uma computação tem %d operações elementares e a passagem reversa custa cerca do dobro disso. Informe as operações reversas.", operations), 2*operations,
				fmt.Sprintf("2·%d = %d.", operations, 2*operations))
		},
		func() trio {
			directions, operations := limit(2, 6), limit(4, 15)
			return mk(fmt.Sprintf("Uma varredura em modo direto calcula %d direções ao longo de %d operações. Informe a contagem de operações.", directions, operations), directions*operations,
				fmt.Sprintf("%d·%d = %d.", directions, operations, directions*operations))
		},
		func() trio {
			checkpoints, segments := limit(2, 6), limit(1, 4)
			return mk(fmt.Sprintf("O checkpointing divide um grafo em %d segmentos com %d checkpoints cada. Informe os estados armazenados.", segments, checkpoints), segments*checkpoints,
				fmt.Sprintf("%d·%d = %d.", segments, checkpoints, segments*checkpoints))
		},
	},
	"optim.jfnk": {
		func() trio {
			outer, inner := limit(2, 6), limit(3, 8)
			return mk(fmt.Sprintf("Uma resolução de Newton-Krylov leva %d iterações externas com %d avaliações de resíduo cada. Informe as avaliações.", outer, inner), outer*inner,
				fmt.Sprintf("%d·%d = %d.", outer, inner, outer*inner))
		},
		func() trio {
			digits, forcing := limit(3, 30), limit(1, 3)
			return mk(fmt.Sprintf("Um termo de forçamento aperta a tolerância linear em %d dígitos ao longo de %d estágios. Informe os dígitos apertados no total.", digits, forcing), digits*forcing,
				fmt.Sprintf("%d·%d = %d.", digits, forcing, digits*forcing))
		},
		func() trio {
			krylov, preconditioner := limit(4, 10), limit(2, 4)
			return mk(fmt.Sprintf("Uma resolução de Krylov precisa de %d iterações e um pré-condicionador as reduz por um fator de %d. Informe a nova contagem de iterações.", krylov, preconditioner), krylov/preconditioner,
				fmt.Sprintf("%d dividido por %d é %d.", krylov, preconditioner, krylov/preconditioner))
		},
	},
	"optim.lbfgs": {
		func() trio {
			pairs, vectors := limit(2, 40), 2
			return mk(fmt.Sprintf("A memória limitada mantém %d pares de atualização e cada par precisa de %d vetores. Informe os vetores armazenados.", pairs, vectors), pairs*vectors,
				fmt.Sprintf("%d·%d = %d.", pairs, vectors, pairs*vectors))
		},
		func() trio {
			pairs := limit(2, 40)
			return mk(fmt.Sprintf("Uma recursão de dois laços sobre %d pares realiza dois produtos internos por par. Informe os produtos internos.", pairs), 2*pairs,
				fmt.Sprintf("2·%d = %d.", pairs, 2*pairs))
		},
		func() trio {
			pairs, dimension := limit(2, 6), limit(20, 90)
			return mk(fmt.Sprintf("Uma memória de %d pares armazena %d vetores em vez de uma matriz densa de ordem %d. Informe os vetores armazenados.", pairs, 2, dimension), 2*pairs,
				fmt.Sprintf("Dois vetores por par ao longo de %d pares é %d, independente da dimensão %d.", pairs, 2*pairs, dimension))
		},
	},
	"optim.line_search_interp": {
		func() trio {
			slope, curvature, step := limit(2, 8), limit(1, 4), limit(1, 4)
			return mk(fmt.Sprintf("Um modelo quadrático tem inclinação -%d e curvatura %d na origem. Informe o numerador do passo de teste %d/(2·%d).", slope*curvature*step, curvature, slope*curvature*step, curvature), slope,
				fmt.Sprintf("O minimizador é %d/(2·%d), então o numerador é %d.", slope*curvature*step, curvature, slope*curvature*step))
		},
		func() trio {
			trials := limit(1, 40)
			return mk(fmt.Sprintf("Uma busca linear avalia o ponto base e depois %d pontos de teste. Informe as avaliações de teste.", trials), trials,
				fmt.Sprintf("Cada tentativa é uma avaliação, então a contagem é %d.", trials))
		},
		func() trio {
			accepted, rejected := limit(2, 6), limit(1, 4)
			return mk(fmt.Sprintf("Uma busca linear aceita %d tentativas e rejeita %d. Insira as avaliações após a primeira.", accepted, rejected), accepted+rejected-1,
				fmt.Sprintf("%d + %d - 1 = %d avaliações após o ponto base.", accepted, rejected, accepted+rejected-1))
		},
	},
}
