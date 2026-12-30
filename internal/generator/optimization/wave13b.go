package optimization

import (
	"fmt"
)

// Wave 13, conic applications and decomposition. The families follow the same
// adapter as wave13.go: three closures, one per ordinal, each computing an
// integer from drawn parameters.
var wave13FamiliesB = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Conic applications
	// -----------------------------------------------------------------------
	"optim.lp_as_socp": {
		func() trio {
			constraints := limit(2, 40)
			return mk(fmt.Sprintf("Um programa linear tem %d restrições de desigualdade. Incorporando um cone de segunda ordem por restrição, insira o número de cones.", constraints), constraints,
				fmt.Sprintf("Cada desigualdade se torna um cone, então há %d cones.", constraints))
		},
		func() trio {
			free := limit(2, 30)
			return mk(fmt.Sprintf("Uma restrição de cone carrega %d coordenadas livres mais uma extra. Insira sua dimensão.", free), free+1,
				fmt.Sprintf("%d + 1 = %d.", free, free+1))
		},
		func() trio {
			base, scenarios := limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Um programa linear robusto mantém suas %d restrições base e adiciona uma por cenário de incerteza, com %d cenários. Insira o total de restrições.", base, scenarios), base+scenarios,
				fmt.Sprintf("%d + %d = %d.", base, scenarios, base+scenarios))
		},
	},
	"optim.qp_as_socp": {
		func() trio {
			vars := limit(2, 30)
			return mk(fmt.Sprintf("Um programa quadrático convexo tem %d variáveis. Sua formulação em cone de segunda ordem usa um cone de dimensão n + 2. Insira essa dimensão.", vars), vars+2,
				fmt.Sprintf("%d + 2 = %d.", vars, vars+2))
		},
		func() trio {
			n := limit(2, 30)
			return mk(fmt.Sprintf("Uma matriz simétrica de ordem %d tem n(n+1)/2 entradas independentes. Insira-as.", n), n*(n+1)/2,
				fmt.Sprintf("%d·%d/2 = %d.", n, n+1, n*(n+1)/2))
		},
		func() trio {
			cones := limit(2, 30)
			return mk(fmt.Sprintf("Um programa quadrático tem %d restrições lineares, cada uma elevada a um cone. Insira os cones.", cones), cones,
				fmt.Sprintf("Cada uma das %d restrições precisa de um cone.", cones))
		},
	},
	"optim.robust_lp": {
		func() trio {
			uncertain := limit(1, 20)
			return mk(fmt.Sprintf("Um conjunto de incerteza em caixa em %d coeficientes tem 2^k vértices. Insira sua contagem de vértices.", uncertain), 1<<uncertain,
				fmt.Sprintf("2^%d = %d vértices.", uncertain, 1<<uncertain))
		},
		func() trio {
			base, radius, coefficient := limit(2, 30), limit(1, 9), limit(2, 20)
			return mk(fmt.Sprintf("Um valor de pior caso é a + r|b| com a = %d, r = %d e b = %d. Insira-o.", base, radius, coefficient), base+radius*coefficient,
				fmt.Sprintf("%d + %d·%d = %d.", base, radius, coefficient, base+radius*coefficient))
		},
		func() trio {
			radius, norm := limit(1, 9), limit(2, 20)
			return mk(fmt.Sprintf("Uma restrição robusta desloca seu lado direito em r·||a|| com r = %d e ||a|| = %d. Insira o deslocamento.", radius, norm), radius*norm,
				fmt.Sprintf("%d vezes %d é %d.", radius, norm, radius*norm))
		},
	},
	"optim.portfolio_socp": {
		func() trio {
			assets, cap := limit(2, 20), limit(10, 40)
			return mk(fmt.Sprintf("Uma carteira contém %d ativos, cada um limitado a %d por cento. Insira o limite total em por cento.", assets, cap), assets*cap,
				fmt.Sprintf("%d vezes %d é %d por cento.", assets, cap, assets*cap))
		},
		func() trio {
			assets, scale := limit(2, 12), limit(1, 9)
			return mk(fmt.Sprintf("Pesos iguais sobre %d ativos com risco diagonal %d cada têm um risco de n·m quando a variância é n·m². Insira esse risco.", assets, scale*scale), assets*scale,
				fmt.Sprintf("A raiz quadrada de %d·%d é %d.", assets, scale*scale, assets*scale))
		},
		func() trio {
			ratio, budget := limit(1, 20), limit(2, 9)
			return mk(fmt.Sprintf("Uma meta de retorno e um orçamento de risco se equilibram ao longo de uma inclinação de r/s com r = %d e s = %d. Insira a inclinação.", ratio*budget, budget), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*budget, budget, ratio))
		},
	},
	"optim.sdp_relaxation": {
		func() trio {
			n := limit(2, 30)
			return mk(fmt.Sprintf("Uma relaxação semidefinida de ordem %d tem n(n+1)/2 variáveis. Insira-as.", n), n*(n+1)/2,
				fmt.Sprintf("%d·%d/2 = %d.", n, n+1, n*(n+1)/2))
		},
		func() trio {
			binary := limit(2, 25)
			return mk(fmt.Sprintf("Uma relaxação semidefinida de um problema com %d variáveis binárias usa uma matriz dessa ordem. Insira suas entradas.", binary), binary*binary,
				fmt.Sprintf("%d² = %d entradas.", binary, binary*binary))
		},
		func() trio {
			bound, order := limit(1, 9), limit(2, 15)
			return mk(fmt.Sprintf("Um limite de traço de %d vezes a identidade de ordem %d dá um traço total. Insira-o.", bound, order), bound*order,
				fmt.Sprintf("%d·%d = %d.", bound, order, bound*order))
		},
	},
	"optim.max_cut_sdp": {
		func() trio {
			nodes := limit(2, 25)
			return mk(fmt.Sprintf("Um grafo completo em %d nós tem n(n-1)/2 arestas. Insira as arestas.", nodes), nodes*(nodes-1)/2,
				fmt.Sprintf("%d·%d/2 = %d.", nodes, nodes-1, nodes*(nodes-1)/2))
		},
		func() trio {
			left, right := limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Um corte separa %d nós de %d nós em um grafo completo. Insira as arestas de cruzamento.", left, right), left*right,
				fmt.Sprintf("%d vezes %d é %d.", left, right, left*right))
		},
		func() trio {
			relaxed, rounded := limit(20, 80), limit(2, 15)
			return mk(fmt.Sprintf("Um limite semidefinido é %d e o arredondamento dá %d. Insira a diferença.", relaxed, relaxed-rounded), rounded,
				fmt.Sprintf("%d - %d = %d.", relaxed, relaxed-rounded, rounded))
		},
	},
	"optim.matrix_completion": {
		func() trio {
			rows, cols, known := limit(2, 20), limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Uma matriz %d por %d tem %d entradas observadas. Insira as entradas faltantes.", rows, cols, known), rows*cols-known,
				fmt.Sprintf("%d·%d - %d = %d.", rows, cols, known, rows*cols-known))
		},
		func() trio {
			rank, rows, cols := limit(1, 6), limit(2, 20), limit(2, 20)
			return mk(fmt.Sprintf("Uma completação de posto %d de uma matriz %d por %d armazena r(m + n) entradas de fatores. Insira-as.", rank, rows, cols), rank*(rows+cols),
				fmt.Sprintf("%d·(%d + %d) = %d.", rank, rows, cols, rank*(rows+cols)))
		},
		func() trio {
			rows, perRow := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Uma matriz com %d linhas tem %d entradas observadas por linha. Insira as entradas observadas.", rows, perRow), rows*perRow,
				fmt.Sprintf("%d vezes %d é %d.", rows, perRow, rows*perRow))
		},
	},
	"optim.certificate_check": {
		func() trio {
			primal, dual := limit(20, 90), limit(2, 18)
			return mk(fmt.Sprintf("Um valor primal é %d e um valor dual é %d. Insira a diferença de dualidade.", primal, primal-dual), dual,
				fmt.Sprintf("%d - %d = %d.", primal, primal-dual, dual))
		},
		func() trio {
			multipliers := limit(2, 30)
			return mk(fmt.Sprintf("Um certificado lista %d multiplicadores. Insira quantos devem ser não negativos.", multipliers), multipliers,
				fmt.Sprintf("Todos os %d multiplicadores de desigualdade são não negativos.", multipliers))
		},
		func() trio {
			primal, dual := limit(30, 80), limit(1, 25)
			return mk(fmt.Sprintf("Um certificado verifica a dualidade fraca com primal %d e dual %d. Insira a folga.", dual+primal, dual), primal,
				fmt.Sprintf("%d - %d = %d, que a dualidade fraca mantém não negativo.", dual+primal, dual, primal))
		},
	},
	"optim.conic_duality": {
		func() trio {
			dim := limit(2, 40)
			return mk(fmt.Sprintf("Um cone em R^%d e seu dual têm ambos dimensão n. Insira a dimensão combinada.", dim), 2*dim,
				fmt.Sprintf("2·%d = %d.", dim, 2*dim))
		},
		func() trio {
			cones, dim := limit(2, 15), limit(2, 15)
			return mk(fmt.Sprintf("Um problema tem %d cones autoduais de dimensão %d. Insira a dimensão combinada.", cones, dim), cones*dim,
				fmt.Sprintf("%d vezes %d é %d.", cones, dim, cones*dim))
		},
		func() trio {
			closed, halvings := limit(1, 20), limit(1, 8)
			return mk(fmt.Sprintf("Uma lacuna cônica de %d é dividida pela metade %d vezes. Insira a lacuna final.", closed<<halvings, halvings), closed,
				fmt.Sprintf("%d dividido por %d é %d.", closed<<halvings, 1<<halvings, closed))
		},
	},
	"optim.cone_membership": {
		func() trio {
			axis, norm := limit(3, 25), limit(1, 20)
			limitAxis := axis + norm
			return mk(fmt.Sprintf("Um ponto está no eixo em %d com norma perpendicular %d. Insira sua folga de cone de segunda ordem x0 - ||x||.", limitAxis, norm), axis,
				fmt.Sprintf("%d - %d = %d, que é não negativo, então o ponto está no cone.", limitAxis, norm, axis))
		},
		func() trio {
			axis, norm := limit(3, 20), limit(1, 15)
			return mk(fmt.Sprintf("Um ponto de cone de segunda ordem tem eixo %d e norma perpendicular ao quadrado %d². Insira a folga ao quadrado t² - ||x||².", axis, norm), axis*axis-norm*norm,
				fmt.Sprintf("%d - %d = %d.", axis*axis, norm*norm, axis*axis-norm*norm))
		},
		func() trio {
			dim := limit(2, 30)
			return mk(fmt.Sprintf("Um cone de segunda ordem de dimensão %d tem uma coordenada de eixo. Insira o número de coordenadas livres.", dim), dim-1,
				fmt.Sprintf("%d - 1 = %d.", dim, dim-1))
		},
	},

	// -----------------------------------------------------------------------
	// Decomposition methods
	// -----------------------------------------------------------------------
	"optim.dual_decomposition": {
		func() trio {
			problems, each := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("A decomposição dual divide um problema em %d subproblemas de %d variáveis. Insira o total de variáveis.", problems, each), problems*each,
				fmt.Sprintf("%d vezes %d é %d.", problems, each, problems*each))
		},
		func() trio {
			price, step, residual := limit(2, 20), limit(1, 5), limit(-6, 6)
			return mk(fmt.Sprintf("Um preço dual %d é atualizado por passo·resíduo com passo %d e resíduo %d. Insira o novo preço.", price, step, residual), price+step*residual,
				fmt.Sprintf("%d + %d·(%d) = %d.", price, step, residual, price+step*residual))
		},
		func() trio {
			problems, rounds := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("%d subproblemas são resolvidos %d vezes cada. Insira as resoluções.", problems, rounds), problems*rounds,
				fmt.Sprintf("%d vezes %d é %d.", problems, rounds, problems*rounds))
		},
	},
	"optim.primal_decomposition": {
		func() trio {
			blocks, size := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("A decomposição primal divide um problema em %d blocos de tamanho %d. Insira o total de variáveis.", blocks, size), blocks*size,
				fmt.Sprintf("%d vezes %d é %d.", blocks, size, blocks*size))
		},
		func() trio {
			coupling, blocks := limit(2, 20), limit(2, 12)
			return mk(fmt.Sprintf("Um problema tem %d restrições de acoplamento por bloco e %d blocos. Insira as linhas de acoplamento.", coupling, blocks), coupling*blocks,
				fmt.Sprintf("%d vezes %d é %d.", coupling, blocks, coupling*blocks))
		},
		func() trio {
			blocks, sweeps := limit(2, 12), limit(2, 10)
			return mk(fmt.Sprintf("Uma decomposição realiza %d varreduras sobre %d blocos. Insira as atualizações de bloco.", sweeps, blocks), sweeps*blocks,
				fmt.Sprintf("%d vezes %d é %d.", sweeps, blocks, sweeps*blocks))
		},
	},
	"optim.consensus_admm": {
		func() trio {
			agents := limit(2, 30)
			return mk(fmt.Sprintf("O ADMM de consenso roda sobre %d agentes, cada um mantendo uma cópia local. Insira as cópias.", agents), agents,
				fmt.Sprintf("Cada um dos %d agentes mantém uma cópia.", agents))
		},
		func() trio {
			first, second := 2*limit(1, 15), 2*limit(1, 15)
			return mk(fmt.Sprintf("Dois agentes mantêm %d e %d, e o consenso faz a média deles. Insira a média.", first, second), (first+second)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", first, second, (first+second)/2))
		},
		func() trio {
			dual, update := limit(1, 20), limit(-5, 5)
			return mk(fmt.Sprintf("Uma variável dual de consenso %d recebe a atualização %d. Insira seu novo valor.", dual, update), dual+update,
				fmt.Sprintf("%d + (%d) = %d.", dual, update, dual+update))
		},
	},
	"optim.alternating_direction": {
		func() trio {
			iterations := limit(2, 30)
			return mk(fmt.Sprintf("O ADMM realiza duas atualizações por iteração. Ao longo de %d iterações, insira as atualizações.", iterations), 2*iterations,
				fmt.Sprintf("2·%d = %d.", iterations, 2*iterations))
		},
		func() trio {
			rho, residual := 2*limit(1, 6), limit(1, 9)
			return mk(fmt.Sprintf("O termo aumentado é (ρ/2)r² com ρ = %d e resíduo %d. Insira-o.", rho, residual), rho*residual*residual/2,
				fmt.Sprintf("%d·%d/2 = %d.", rho, residual*residual, rho*residual*residual/2))
		},
		func() trio {
			primal, dual := limit(2, 30), limit(2, 30)
			return mk(fmt.Sprintf("Um resíduo primal é %d e um resíduo dual é %d. Insira o maior.", primal, dual), maxInt(primal, dual),
				fmt.Sprintf("O maior entre %d e %d é %d.", primal, dual, maxInt(primal, dual)))
		},
	},
	"optim.block_coordinate": {
		func() trio {
			blocks, size := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("A descida por coordenadas em blocos trabalha em %d blocos de %d variáveis. Insira o total de variáveis.", blocks, size), blocks*size,
				fmt.Sprintf("%d vezes %d é %d.", blocks, size, blocks*size))
		},
		func() trio {
			blocks, sweeps := limit(2, 12), limit(2, 12)
			return mk(fmt.Sprintf("Uma varredura atualiza %d blocos, e %d varreduras são feitas. Insira as atualizações.", blocks, sweeps), blocks*sweeps,
				fmt.Sprintf("%d vezes %d é %d.", blocks, sweeps, blocks*sweeps))
		},
		func() trio {
			blocks, size := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("Um método de blocos tem %d blocos de tamanho %d. Insira as variáveis.", blocks, size), blocks*size,
				fmt.Sprintf("%d vezes %d é %d.", blocks, size, blocks*size))
		},
	},
	"optim.jacobi_iteration": {
		func() trio {
			equations, sweeps := limit(2, 25), limit(2, 10)
			return mk(fmt.Sprintf("Uma resolução de Jacobi em %d equações leva %d varreduras. Insira as atualizações de equação.", equations, sweeps), equations*sweeps,
				fmt.Sprintf("%d vezes %d é %d.", equations, sweeps, equations*sweeps))
		},
		func() trio {
			offDiagonal, diagonal, step := limit(1, 20), limit(1, 9), limit(1, 6)
			right := offDiagonal + step*diagonal
			return mk(fmt.Sprintf("Uma atualização de Jacobi é (b - s)/d com soma fora da diagonal %d, diagonal %d e lado direito %d. Insira a atualização.", offDiagonal, diagonal, right), step,
				fmt.Sprintf("(%d - %d)/%d = %d.", right, offDiagonal, diagonal, step))
		},
		func() trio {
			unknowns := limit(2, 30)
			return mk(fmt.Sprintf("Uma varredura de Jacobi lê %d valores antigos e escreve %d novos. Insira o total de toques.", unknowns, unknowns), 2*unknowns,
				fmt.Sprintf("2·%d = %d.", unknowns, 2*unknowns))
		},
	},
	"optim.gauss_seidel": {
		func() trio {
			unknowns := limit(2, 40)
			return mk(fmt.Sprintf("Gauss-Seidel atualiza suas %d incógnitas em sequência. Insira as atualizações por varredura.", unknowns), unknowns,
				fmt.Sprintf("Cada uma das %d incógnitas é atualizada uma vez.", unknowns))
		},
		func() trio {
			unknowns, sweeps := limit(2, 20), limit(2, 12)
			return mk(fmt.Sprintf("%d incógnitas são atualizadas ao longo de %d varreduras. Insira o total de atualizações.", unknowns, sweeps), unknowns*sweeps,
				fmt.Sprintf("%d vezes %d é %d.", unknowns, sweeps, unknowns*sweeps))
		},
		func() trio {
			n := limit(2, 30)
			return mk(fmt.Sprintf("Uma matriz triangular inferior de ordem %d tem n(n+1)/2 entradas não nulas. Insira-as.", n), n*(n+1)/2,
				fmt.Sprintf("%d·%d/2 = %d.", n, n+1, n*(n+1)/2))
		},
	},
	"optim.column_generation": {
		func() trio {
			rows := limit(2, 40)
			return mk(fmt.Sprintf("Um problema mestre restrito tem %d linhas, cada uma com um preço dual. Insira os preços.", rows), rows,
				fmt.Sprintf("Um preço por linha dá %d.", rows))
		},
		func() trio {
			iterations, columns := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Cada uma das %d iterações adiciona %d colunas. Insira as colunas adicionadas.", iterations, columns), iterations*columns,
				fmt.Sprintf("%d vezes %d é %d.", iterations, columns, iterations*columns))
		},
		func() trio {
			master, added := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um master restrito de %d colunas é estendido por %d. Informe o total de colunas.", master, added), master+added,
				fmt.Sprintf("%d + %d = %d.", master, added, master+added))
		},
	},
	"optim.dantzig_wolfe": {
		func() trio {
			proposals := limit(2, 30)
			return mk(fmt.Sprintf("Um master de Dantzig-Wolfe tem %d propostas, cada uma com um peso. Informe os pesos.", proposals), proposals,
				fmt.Sprintf("Um peso por proposta dá %d.", proposals))
		},
		func() trio {
			iterations, columns := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Cada uma das %d iterações adiciona %d colunas. Insira as colunas adicionadas.", iterations, columns), iterations*columns,
				fmt.Sprintf("%d vezes %d é %d.", iterations, columns, iterations*columns))
		},
		func() trio {
			objective, reduced := limit(5, 60), limit(1, 20)
			return mk(fmt.Sprintf("Um objetivo master é %d e um subproblema retorna custo reduzido %d. Informe a soma deles.", objective, reduced), objective+reduced,
				fmt.Sprintf("%d + %d = %d.", objective, reduced, objective+reduced))
		},
	},
	"optim.benders": {
		func() trio {
			iterations := limit(2, 30)
			return mk(fmt.Sprintf("Benders adiciona um corte por iteração. Após %d iterações, informe os cortes.", iterations), iterations,
				fmt.Sprintf("Cada iteração adiciona um corte, então há %d.", iterations))
		},
		func() trio {
			vars, subproblems := limit(2, 20), limit(2, 15)
			return mk(fmt.Sprintf("Um master de Benders tem %d variáveis e aciona %d subproblemas. Informe o total.", vars, subproblems), vars+subproblems,
				fmt.Sprintf("%d + %d = %d.", vars, subproblems, vars+subproblems))
		},
		func() trio {
			upper, lower := limit(20, 90), limit(2, 18)
			return mk(fmt.Sprintf("Um limite superior é %d e um limite inferior é %d. Informe a lacuna.", upper, upper-lower), lower,
				fmt.Sprintf("%d - %d = %d.", upper, upper-lower, lower))
		},
	},
}
