package optimization

import (
	"fmt"
)

// Wave 13, nonsmooth optimization. Three integer families per concept, in the
// same adapter shape as the other Wave 13 files.
var wave13FamiliesC = map[string][3]func() trio{
	"optim.proximal_point": {
		func() trio {
			value, penalty := limit(3, 30), limit(1, 9)
			return mk(fmt.Sprintf("O operador proximal da penalidade %d no valor %d, com valor acima da penalidade, retorna v - λ. Informe-o.", penalty, value), value-penalty,
				fmt.Sprintf("%d - %d = %d.", value, penalty, value-penalty))
		},
		func() trio {
			value, shift := 2*limit(1, 15), 2*limit(1, 15)
			return mk(fmt.Sprintf("Com passo um, o ponto proximal é (v + a)/2 com v = %d e a = %d. Informe-o.", value, shift), (value+shift)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", value, shift, (value+shift)/2))
		},
		func() trio {
			steps, cost := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um método proximal dá %d passos a %d unidades de trabalho cada. Informe o trabalho.", steps, cost), steps*cost,
				fmt.Sprintf("%d vezes %d é %d.", steps, cost, steps*cost))
		},
	},
	"optim.moreau_envelope": {
		func() trio {
			distance := 2 * limit(1, 30)
			return mk(fmt.Sprintf("O envelope de Moreau com parâmetro um adiciona metade da distância ao quadrado %d². Informe a quantidade adicionada.", distance), distance*distance/2,
				fmt.Sprintf("%d/2 = %d.", distance*distance, distance*distance/2))
		},
		func() trio {
			first, second := limit(2, 40), limit(2, 40)
			return mk(fmt.Sprintf("Um envelope 1-Lipschitz assume os valores %d e %d. Informe a maior diferença possível.", first, second), absInt(first-second),
				fmt.Sprintf("|%d - %d| = %d.", first, second, absInt(first-second)))
		},
		func() trio {
			distance := limit(1, 20)
			return mk(fmt.Sprintf("O envelope com parâmetro dois adiciona metade de duas vezes a distância ao quadrado %d². Informe a quantidade adicionada.", distance), distance*distance,
				fmt.Sprintf("2·%d/2 = %d.", distance*distance, distance*distance))
		},
	},
	"optim.dual_smoothing": {
		func() trio {
			parameter, errorSize := limit(1, 20), limit(1, 12)
			return mk(fmt.Sprintf("A suavização adiciona um termo μ·ε com μ = %d e ε = %d. Informe o termo adicionado.", parameter, errorSize), parameter*errorSize,
				fmt.Sprintf("%d vezes %d é %d.", parameter, errorSize, parameter*errorSize))
		},
		func() trio {
			steps, parameter, left := limit(1, 15), limit(1, 9), limit(1, 10)
			start := steps*parameter + left
			return mk(fmt.Sprintf("Uma lacuna suavizada começa em %d e cai por uma suavização de %d a cada passo. Após %d passos, informe a lacuna.", start, parameter, steps), left,
				fmt.Sprintf("%d - %d·%d = %d.", start, steps, parameter, left))
		},
		func() trio {
			first, second := 2*limit(1, 20), 2*limit(1, 20)
			return mk(fmt.Sprintf("Dois valores suavizados %d e %d são calculados na média. Informe a média.", first, second), (first+second)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", first, second, (first+second)/2))
		},
	},
	"optim.smoothing_parameter": {
		func() trio {
			base, halvings := limit(1, 12), limit(1, 8)
			return mk(fmt.Sprintf("Um parâmetro de suavização de %d é dividido pela metade %d vezes. Informe o parâmetro final.", base<<halvings, halvings), base,
				fmt.Sprintf("%d dividido por %d é %d.", base<<halvings, 1<<halvings, base))
		},
		func() trio {
			ratio, parameter := limit(1, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um erro de suavização é ε/μ com ε = %d e μ = %d. Informe o erro.", ratio*parameter, parameter), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*parameter, parameter, ratio))
		},
		func() trio {
			ratio, steps := limit(1, 20), limit(2, 12)
			return mk(fmt.Sprintf("Um cronograma define μ_t = μ0/t com μ0 = %d e t = %d. Informe μ_t.", ratio*steps, steps), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*steps, steps, ratio))
		},
	},
	"optim.huber_loss": {
		func() trio {
			residual := 2 * limit(1, 25)
			return mk(fmt.Sprintf("Dentro da faixa de Huber, a perda é r²/2. Para resíduo %d, informe-a.", residual), residual*residual/2,
				fmt.Sprintf("%d/2 = %d.", residual*residual, residual*residual/2))
		},
		func() trio {
			delta, excess := 2*limit(1, 8), limit(1, 9)
			return mk(fmt.Sprintf("Fora da faixa, a perda de Huber é δ·k + δ²/2 com δ = %d e excesso %d. Informe-a.", delta, excess), delta*excess+delta*delta/2,
				fmt.Sprintf("%d·%d + %d/2 = %d.", delta, excess, delta*delta, delta*excess+delta*delta/2))
		},
		func() trio {
			first, second := 2*limit(1, 12), 2*limit(1, 12)
			return mk(fmt.Sprintf("Dois resíduos %d e %d estão ambos dentro da faixa. Informe metade da soma de seus quadrados.", first, second), (first*first+second*second)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", first*first, second*second, (first*first+second*second)/2))
		},
	},
	"optim.hinge_loss": {
		func() trio {
			margin := -limit(1, 25)
			return mk(fmt.Sprintf("Uma perda hinge é max(0, 1 - ywx) com margem ywx = %d. Informe a perda.", margin), 1-margin,
				fmt.Sprintf("1 - (%d) = %d.", margin, 1-margin))
		},
		func() trio {
			terms, each := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("%d termos hinge contribuem cada um com %d. Informe a soma deles.", terms, each), terms*each,
				fmt.Sprintf("%d vezes %d é %d.", terms, each, terms*each))
		},
		func() trio {
			threshold, margin := limit(2, 20), limit(-20, -1)
			return mk(fmt.Sprintf("Uma perda hinge é max(0, limiar - margem) com limiar %d e margem %d. Informe-a.", threshold, margin), threshold-margin,
				fmt.Sprintf("%d - (%d) = %d.", threshold, margin, threshold-margin))
		},
	},
	"optim.subgradient_method": {
		func() trio {
			ratio, step := limit(1, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um passo de subgradiente é η/g com η = %d e g = %d. Informe-o.", step, ratio*step), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", step, ratio*step, ratio))
		},
		func() trio {
			start, steps, size := limit(2, 60), limit(1, 9), limit(1, 6)
			return mk(fmt.Sprintf("Um método de subgradiente com passo constante começa em %d e subtrai %d por %d passos. Informe a iterada final.", start, size, steps), start-steps*size,
				fmt.Sprintf("%d - %d·%d = %d.", start, steps, size, start-steps*size))
		},
		func() trio {
			ratio, norm := limit(1, 20), limit(1, 12)
			return mk(fmt.Sprintf("Um passo de Polyak é (f - f*)/||g||² com f - f* = %d e norma ao quadrado %d. Informe-o.", ratio*norm, norm), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*norm, norm, ratio))
		},
	},
	"optim.polyak_step": {
		func() trio {
			ratio, norm := limit(1, 25), limit(1, 10)
			return mk(fmt.Sprintf("Um passo de Polyak usa lacuna %d e norma ao quadrado %d. Informe o passo.", ratio*norm, norm), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", ratio*norm, norm, ratio))
		},
		func() trio {
			target, norm := limit(1, 30), limit(1, 10)
			return mk(fmt.Sprintf("Um decréscimo alvo de %d com norma ao quadrado %d dá o passo. Informe-o.", target*norm, norm), target,
				fmt.Sprintf("%d dividido por %d é %d.", target*norm, norm, target))
		},
		func() trio {
			current, best := limit(20, 80), limit(1, 18)
			return mk(fmt.Sprintf("Um valor atual é %d e o melhor valor conhecido é %d. Informe a lacuna.", current, best), current-best,
				fmt.Sprintf("%d - %d = %d.", current, best, current-best))
		},
	},
	"optim.bundle_method": {
		func() trio {
			cuts, length := limit(2, 15), limit(2, 12)
			return mk(fmt.Sprintf("Um bundle armazena %d subgradientes de comprimento %d. Informe as entradas armazenadas.", cuts, length), cuts*length,
				fmt.Sprintf("%d vezes %d é %d.", cuts, length, cuts*length))
		},
		func() trio {
			cuts := limit(2, 30)
			return mk(fmt.Sprintf("Um master de bundle resolve um programa quadrático com uma variável por corte, e há %d cortes. Informe as variáveis.", cuts), cuts,
				fmt.Sprintf("Uma variável por corte dá %d.", cuts))
		},
		func() trio {
			added, iterations := limit(1, 9), limit(2, 20)
			return mk(fmt.Sprintf("%d cortes são adicionados por iteração ao longo de %d iterações. Insira os cortes adicionados.", added, iterations), added*iterations,
				fmt.Sprintf("%d vezes %d é %d.", added, iterations, added*iterations))
		},
	},
	"optim.nonsmooth_kkt": {
		func() trio {
			first, second := limit(-20, 20), limit(1, 20)
			return mk(fmt.Sprintf("Uma condição de estacionariedade não suave adiciona subgradientes %d e %d. Insira a soma.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
		func() trio {
			gradient, multiplier := limit(2, 30), limit(1, 12)
			return mk(fmt.Sprintf("Um multiplicador de limite %d é adicionado ao gradiente %d. Insira o resíduo KKT.", multiplier, gradient), gradient+multiplier,
				fmt.Sprintf("%d + %d = %d.", gradient, multiplier, gradient+multiplier))
		},
		func() trio {
			first, second := limit(1, 20), limit(1, 20)
			return mk(fmt.Sprintf("Duas restrições ativas carregam multiplicadores %d e %d. Insira a soma deles.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
	},
}
