package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 14 extends the optimization domain to two hundred concepts. The
// families reuse the Wave 12 adapter: three integer-valued closures per
// concept, selected by the ordinal, so the numeric grader can check every
// answer.
var wave14Families = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Saddle-point methods
	// -----------------------------------------------------------------------
	"optim.minimax": {
		func() trio {
			slope, bound := limit(2, 12), limit(1, 9)
			return mk(fmt.Sprintf("Um problema interno de minimax maximiza %d x sobre 0 ≤ x ≤ %d. Insira o máximo.", slope, bound), slope*bound,
				fmt.Sprintf("Uma função linear é máxima no limite superior: %d·%d = %d.", slope, bound, slope*bound))
		},
		func() trio {
			x, y := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Para f(x, y) = x^2 - y^2, insira f no ponto (%d, %d).", x, y), x*x-y*y,
				fmt.Sprintf("%d² - %d² = %d, que é o valor de sela nesse ponto.", x, y, x*x-y*y))
		},
		func() trio {
			rows, cols := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Um jogo matricial tem %d estratégias de linha e %d estratégias de coluna. Insira o número de pares de estratégias puras.", rows, cols), rows*cols,
				fmt.Sprintf("%d linhas vezes %d colunas é %d pares puros.", rows, cols, rows*cols))
		},
	},
	"optim.saddle_point": {
		func() trio {
			a, b, x, y := limit(1, 6), limit(1, 6), limit(1, 5), limit(1, 5)
			return mk(fmt.Sprintf("Para f(x, y) = %d x^2 - %d y^2, insira f em (%d, %d).", a, b, x, y), a*x*x-b*y*y,
				fmt.Sprintf("%d·%d² - %d·%d² = %d.", a, x, b, y, a*x*x-b*y*y))
		},
		func() trio {
			positive, negative := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um hessiano de sela tem %d autovalores positivos e %d negativos. Insira a contagem com curvatura positiva.", positive, negative), positive,
				fmt.Sprintf("Os autovalores positivos são exatamente %d dos %d totais.", positive, positive+negative))
		},
		func() trio {
			ux, uy := limit(2, 12), limit(2, 12)
			return mk(fmt.Sprintf("Em uma sela, o passo horizontal altera o valor em %d e o passo vertical em -%d. Insira a soma das duas alterações.", ux, uy), ux-uy,
				fmt.Sprintf("%d + (-%d) = %d, e nenhuma alteração isolada melhora ambos os blocos.", ux, uy, ux-uy))
		},
	},
	"optim.zero_sum_game": {
		func() trio {
			entry, pnum, pden := limit(1, 9), limit(1, 4), limit(2, 5)
			return mk(fmt.Sprintf("Uma matriz de payoff tem todas as entradas iguais a %d. Uma estratégia mista pondera uma coluna por %d/%d. Insira o numerador do payoff esperado sobre o denominador %d.", entry, pnum, pden, pden), entry*pnum,
				fmt.Sprintf("Toda coluna paga %d, então o payoff ponderado é %d·%d/%d, com numerador %d.", entry, entry, pnum, pden, entry*pnum))
		},
		func() trio {
			floorValue, cols := limit(2, 12), limit(2, 4)
			return mk(fmt.Sprintf("O jogador de linha garante %d contra cada uma das %d colunas puras. Insira a garantia total entre as colunas.", floorValue, cols), floorValue*cols,
				fmt.Sprintf("%d por coluna ao longo de %d colunas é %d.", floorValue, cols, floorValue*cols))
		},
		func() trio {
			payoff, count := limit(1, 6), limit(2, 5)
			return mk(fmt.Sprintf("Uma mistura uniforme sobre %d colunas, cada uma pagando %d, tem payoff esperado p/%d. Insira o numerador p.", count, payoff, count), payoff*count,
				fmt.Sprintf("A média é %d·%d/%d, então o numerador é %d.", payoff, count, count, payoff*count))
		},
	},
	"optim.robust_minimax": {
		func() trio {
			nominal, radius, count := limit(5, 20), limit(1, 4), limit(2, 5)
			return mk(fmt.Sprintf("Uma perda nominal é %d e o raio de incerteza é %d em cada uma das %d direções independentes. Insira a perda no pior caso.", nominal, radius, count), nominal+radius*count,
				fmt.Sprintf("%d + %d·%d = %d no pior vértice.", nominal, radius, count, nominal+radius*count))
		},
		func() trio {
			low, high := limit(1, 10), limit(2, 8)
			return mk(fmt.Sprintf("Um conjunto de incerteza em caixa vai de %d a %d em uma coordenada. Insira sua largura.", low, low+high), high,
				fmt.Sprintf("%d - %d = %d.", low+high, low, high))
		},
		func() trio {
			average, worst, weight := limit(2, 12), limit(2, 12), limit(1, 4)
			return mk(fmt.Sprintf("Um objetivo robusto mistura a perda média %d com a perda no pior caso %d com peso 1/%d no pior caso. Insira o termo do pior caso escalonado.", average, worst, weight), worst,
				fmt.Sprintf("O termo do pior caso entra como %d/%d, então seu numerador é %d.", worst, weight, worst))
		},
	},
	"optim.primal_dual_saddle": {
		func() trio {
			cost, multiplier, slack := limit(2, 12), limit(1, 5), limit(0, 6)
			return mk(fmt.Sprintf("Um lagrangiano é c·x + λ(b - a·x) com c·x = %d, λ = %d e resíduo b - a·x = %d. Insira seu valor.", cost, multiplier, slack), cost+multiplier*slack,
				fmt.Sprintf("%d + %d·%d = %d.", cost, multiplier, slack, cost+multiplier*slack))
		},
		func() trio {
			primal, dualValue := limit(5, 20), limit(1, 5)
			return mk(fmt.Sprintf("Um problema convexo tem valor primal %d e valor dual %d abaixo dele. Insira a lacuna de dualidade.", primal, dualValue), dualValue,
				fmt.Sprintf("A lacuna é %d - %d = %d.", primal, primal-dualValue, dualValue))
		},
		func() trio {
			constraints, variables := limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("Um método primal-dual atualiza %d variáveis primais e %d multiplicadores por passo. Insira o total de coordenadas atualizadas.", variables, constraints), variables+constraints,
				fmt.Sprintf("%d + %d = %d coordenadas.", variables, constraints, variables+constraints))
		},
	},
	"optim.extragradient": {
		func() trio {
			steps, evaluations := limit(2, 40), 2
			return mk(fmt.Sprintf("Uma execução do extragradiente dá %d passos e cada passo avalia o gradiente %d vezes. Insira as avaliações.", steps, evaluations), steps*evaluations,
				fmt.Sprintf("%d passos vezes %d avaliações é %d.", steps, evaluations, steps*evaluations))
		},
		func() trio {
			gradient, overshoot := limit(2, 10), limit(1, 4)
			return mk(fmt.Sprintf("Um ponto de teste se move %d unidades ao longo do gradiente e a correção remove %d unidades de excesso. Insira o movimento corrigido.", gradient, overshoot), gradient-overshoot,
				fmt.Sprintf("%d - %d = %d.", gradient, overshoot, gradient-overshoot))
		},
		func() trio {
			lipschitz, divisor := limit(2, 40), limit(2, 3)
			return mk(fmt.Sprintf("O limite do passo é 1/L com L = %d. Insira o numerador de um passo escrito como %d/L com o mesmo denominador.", lipschitz, divisor-1), divisor-1,
				fmt.Sprintf("Um passo de %d/%d fica abaixo de 1/L, então o numerador é %d.", divisor-1, lipschitz, divisor-1))
		},
	},
	"optim.optimistic_gradient": {
		func() trio {
			current, previous := limit(2, 12), limit(1, 6)
			return mk(fmt.Sprintf("Uma direção otimista é 2g - g_prev com g = %d e g_prev = %d. Informe seu valor.", current, previous), 2*current-previous,
				fmt.Sprintf("2·%d - %d = %d.", current, previous, 2*current-previous))
		},
		func() trio {
			steps, memory := limit(3, 40), 1
			return mk(fmt.Sprintf("Cada um dos %d passos otimistas mantém %d gradiente anterior. Informe o total de gradientes anteriores mantidos.", steps, memory), steps*memory,
				fmt.Sprintf("%d passos vezes %d vetor é %d vetores.", steps, memory, steps*memory))
		},
		func() trio {
			g1, g2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Dois gradientes consecutivos são %d e depois %d. Informe o valor extrapolado 2g2 - g1.", g1, g2), 2*g2-g1,
				fmt.Sprintf("2·%d - %d = %d.", g2, g1, 2*g2-g1))
		},
	},
	"optim.mirror_descent": {
		func() trio {
			dimension, value := limit(2, 6), limit(1, 9)
			return mk(fmt.Sprintf("Uma distribuição uniforme sobre %d coordenadas, cada uma com peso %d, tem peso total p/%d. Informe o numerador p.", dimension, value, dimension), value*dimension,
				fmt.Sprintf("%d·%d/%d tem numerador %d.", value, dimension, dimension, value*dimension))
		},
		func() trio {
			gradient, rate, base := limit(2, 9), limit(1, 3), limit(2, 6)
			return mk(fmt.Sprintf("Um passo dual adiciona %d·log(%d) com gradiente %d. Informe o incremento dual usando o valor inteiro do logaritmo %d.", gradient, base, rate, rate), gradient*rate,
				fmt.Sprintf("%d·%d = %d.", gradient, rate, gradient*rate))
		},
		func() trio {
			entropy, count := limit(2, 9), limit(2, 8)
			return mk(fmt.Sprintf("Um termo de entropia soma %d termos, cada um igual a -%d log(1/%d). Informe a soma dos fatores constantes antes dos logaritmos.", entropy, count, count), entropy*count,
				fmt.Sprintf("%d termos de %d dão %d.", count, entropy, entropy*count))
		},
	},
	"optim.dual_averaging": {
		func() trio {
			gradients, each := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("A média dual acumula %d gradientes de valor %d. Informe a soma acumulada.", gradients, each), gradients*each,
				fmt.Sprintf("%d·%d = %d.", gradients, each, gradients*each))
		},
		func() trio {
			sum, count, extra := limit(2, 12), limit(2, 6), limit(0, 5)
			total := sum*count + extra
			return mk(fmt.Sprintf("Uma soma dual acumulada de %d é dividida por %d passos. Informe a parte inteira da média.", total, count), sum,
				fmt.Sprintf("%d dividido por %d é %d com resto %d.", total, count, sum, extra))
		},
		func() trio {
			penalty, scale := limit(1, 6), limit(2, 5)
			return mk(fmt.Sprintf("Uma penalidade de média dual é %d·|x| com |x| = %d. Informe seu valor.", penalty, scale), penalty*scale,
				fmt.Sprintf("%d·%d = %d.", penalty, scale, penalty*scale))
		},
	},
	"optim.saddle_gap": {
		func() trio {
			upper, lower := limit(8, 25), limit(1, 6)
			return mk(fmt.Sprintf("Um par candidato tem valores de melhor resposta %d e %d. Informe a lacuna de sela.", upper, upper-lower), lower,
				fmt.Sprintf("%d - %d = %d.", upper, upper-lower, lower))
		},
		func() trio {
			first, second := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Duas resoluções de bloco único dão valor primal %d e valor dual %d. Informe a lacuna.", first, second), first-second,
				fmt.Sprintf("%d - %d = %d.", first, second, first-second))
		},
		func() trio {
			value, tolerance := limit(5, 30), limit(1, 4)
			return mk(fmt.Sprintf("Uma lacuna de sela de %d é comparada com uma tolerância de %d. Informe a folga antes de a tolerância ser atingida.", value, tolerance), value-tolerance,
				fmt.Sprintf("%d - %d = %d.", value, tolerance, value-tolerance))
		},
	},
	// -----------------------------------------------------------------------
	// Optimal control
	// -----------------------------------------------------------------------
	"optim.optimal_control": {
		func() trio {
			rate, horizon, terminal := limit(2, 9), limit(2, 9), limit(1, 6)
			return mk(fmt.Sprintf("Um custo corrente de %d por unidade de tempo acumula ao longo de %d unidades, mais um custo terminal de %d. Informe o custo total.", rate, horizon, terminal), rate*horizon+terminal,
				fmt.Sprintf("%d·%d + %d = %d.", rate, horizon, terminal, rate*horizon+terminal))
		},
		func() trio {
			steps, controls := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Um horizonte é dividido em %d passos e cada passo carrega %d parâmetros de controle. Informe o número de variáveis de decisão.", steps, controls), steps*controls,
				fmt.Sprintf("%d·%d = %d parâmetros.", steps, controls, steps*controls))
		},
		func() trio {
			state, control, coupling := limit(2, 6), limit(2, 6), limit(1, 5)
			return mk(fmt.Sprintf("Um estado custa %d e um controle custa %d por passo, com %d unidades de acoplamento. Informe o custo total de um passo.", state, control, coupling), state+control+coupling,
				fmt.Sprintf("%d + %d + %d = %d.", state, control, coupling, state+control+coupling))
		},
	},
	"optim.control_hamiltonian": {
		func() trio {
			run, costate, velocity := limit(2, 9), limit(1, 6), limit(1, 6)
			return mk(fmt.Sprintf("Um Hamiltoniano é custo corrente %d mais costado %d vezes velocidade %d. Informe seu valor.", run, costate, velocity), run+costate*velocity,
				fmt.Sprintf("%d + %d·%d = %d.", run, costate, velocity, run+costate*velocity))
		},
		func() trio {
			cost, multiplier, control := limit(2, 10), limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("Minimize %d + %d u em 0 ≤ u ≤ %d. Informe o controle ótimo.", cost, multiplier, control), control,
				fmt.Sprintf("O coeficiente de controle %d é positivo, então o mínimo está em u = %d.", multiplier, control))
		},
		func() trio {
			costate, stateDerivative := limit(1, 8), limit(1, 8)
			return mk(fmt.Sprintf("Uma equação de costado subtrai %d vezes a derivada do estado %d. Informe a magnitude da variação.", costate, stateDerivative), costate*stateDerivative,
				fmt.Sprintf("%d·%d = %d.", costate, stateDerivative, costate*stateDerivative))
		},
	},
	"optim.hjb": {
		func() trio {
			gradient, timeStep := limit(2, 8), limit(1, 5)
			return mk(fmt.Sprintf("Uma função valor muda em %d por unidade de estado ao longo de um passo de %d. Informe a diminuição no valor.", gradient, timeStep), gradient*timeStep,
				fmt.Sprintf("%d·%d = %d.", gradient, timeStep, gradient*timeStep))
		},
		func() trio {
			states, steps := limit(2, 6), limit(2, 6)
			return mk(fmt.Sprintf("Uma grade de Bellman tem %d estados e %d passos de tempo. Informe o número de valores da grade.", states, steps), states*steps,
				fmt.Sprintf("%d·%d = %d valores.", states, steps, states*steps))
		},
		func() trio {
			terminal, cost := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um valor terminal de %d é comparado com um custo de controle de %d. Informe o custo restante ótimo.", terminal, cost), terminal+cost,
				fmt.Sprintf("%d + %d = %d.", terminal, cost, terminal+cost))
		},
	},
	"optim.lqr": {
		func() trio {
			stateWeight, state, controlWeight, control := limit(1, 5), limit(1, 5), limit(1, 5), limit(1, 5)
			return mk(fmt.Sprintf("Um custo de regulador é %d x^2 + %d u^2 com x = %d e u = %d. Informe o custo.", stateWeight, controlWeight, state, control), stateWeight*state*state+controlWeight*control*control,
				fmt.Sprintf("%d·%d² + %d·%d² = %d.", stateWeight, state, controlWeight, control, stateWeight*state*state+controlWeight*control*control))
		},
		func() trio {
			gain, state := limit(1, 6), limit(1, 9)
			return mk(fmt.Sprintf("Uma lei de realimentação define u = -%d x com x = %d. Informe o controle com sinal.", gain, state), -gain*state,
				fmt.Sprintf("u = -%d·%d = %d.", gain, state, -gain*state))
		},
		func() trio {
			weight, pairs := limit(2, 8), limit(1, 4)
			return mk(fmt.Sprintf("Um regulador pondera %d pares de estado a %d cada. Informe a penalidade total do estado.", pairs, weight), pairs*weight,
				fmt.Sprintf("%d·%d = %d.", pairs, weight, pairs*weight))
		},
	},
	"optim.riccati": {
		func() trio {
			previous := limit(4, 40)
			return mk(fmt.Sprintf("Um passo de Riccati divide P^2 por P + 1 com P = %d. Informe a parte inteira do quociente.", previous), (previous*previous)/(previous+1),
				fmt.Sprintf("%d dividido por %d é %d com o resto descartado.", previous*previous, previous+1, (previous*previous)/(previous+1)))
		},
		func() trio {
			a, b, r := limit(2, 6), limit(2, 6), limit(2, 6)
			return mk(fmt.Sprintf("Uma iteração de Riccati adiciona %d²/(P + %d) a um termo constante, com P = %d. Informe a parte inteira do termo adicionado.", b, r, a), (b*b)/(a+r),
				fmt.Sprintf("%d dividido por (%d + %d) é %d com o resto descartado.", b*b, a, r, (b*b)/(a+r)))
		},
		func() trio {
			terminal, steps := limit(1, 6), limit(2, 9)
			return mk(fmt.Sprintf("Uma recursão de Riccati começa com peso terminal %d e executa %d passos para trás. Informe o número de matrizes que ela produz.", terminal, steps), steps,
				fmt.Sprintf("Uma matriz por passo para trás resulta em %d.", steps))
		},
	},
	"optim.mpc": {
		func() trio {
			horizon, states, inputs := limit(2, 6), limit(1, 4), limit(1, 3)
			return mk(fmt.Sprintf("Um controlador preditivo otimiza %d passos com %d variáveis de estado e %d de entrada por passo. Informe as variáveis de decisão.", horizon, states, inputs), horizon*(states+inputs),
				fmt.Sprintf("%d·(%d + %d) = %d.", horizon, states, inputs, horizon*(states+inputs)))
		},
		func() trio {
			horizon, applied := limit(2, 40), 1
			return mk(fmt.Sprintf("Um controlador planeja %d movimentos e aplica %d antes de replanejar. Informe os movimentos descartados.", horizon, applied), horizon-applied,
				fmt.Sprintf("%d - %d = %d.", horizon, applied, horizon-applied))
		},
		func() trio {
			constraints, horizon := limit(1, 20), limit(2, 6)
			return mk(fmt.Sprintf("Cada um dos %d passos carrega %d restrições de limite. Informe as restrições no programa.", horizon, constraints), horizon*constraints,
				fmt.Sprintf("%d·%d = %d.", horizon, constraints, horizon*constraints))
		},
	},
	"optim.shooting": {
		func() trio {
			parameters := limit(3, 40)
			return mk(fmt.Sprintf("O tiro simples tem %d parâmetros de controle e avalia o custo uma vez por tentativa. Informe as avaliações para um gradiente por diferenças avançadas.", parameters), parameters+1,
				fmt.Sprintf("%d + 1 = %d avaliações.", parameters, parameters+1))
		},
		func() trio {
			horizon, stages := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Uma simulação de tiro integra %d estágios ao longo de um horizonte de %d. Informe os passos simulados.", stages, horizon), stages*horizon,
				fmt.Sprintf("%d·%d = %d passos.", stages, horizon, stages*horizon))
		},
		func() trio {
			sensitivity, step := limit(2, 9), limit(1, 5)
			return mk(fmt.Sprintf("Uma mudança inicial de controle de %d é amplificada por %d ao longo do horizonte. Informe a mudança final de estado.", sensitivity, step), sensitivity*step,
				fmt.Sprintf("%d·%d = %d.", sensitivity, step, sensitivity*step))
		},
	},
	"optim.collocation": {
		func() trio {
			intervals, degree := limit(2, 8), limit(1, 3)
			return mk(fmt.Sprintf("Uma malha de colocação tem %d intervalos com %d nós dentro de cada um. Informe os nós interiores.", intervals, degree), intervals*degree,
				fmt.Sprintf("%d·%d = %d.", intervals, degree, intervals*degree))
		},
		func() trio {
			intervals, shared := limit(2, 40), limit(1, 2)
			return mk(fmt.Sprintf("Uma malha tem %d intervalos e %d nós compartilhados entre vizinhos. Informe os nós distintos.", intervals, shared+1), intervals+shared,
				fmt.Sprintf("%d + %d = %d nós.", intervals, shared, intervals+shared))
		},
		func() trio {
			variables, constraints := limit(4, 20), limit(2, 10)
			return mk(fmt.Sprintf("Um problema transcrito tem %d variáveis e %d restrições de igualdade. Informe os graus de liberdade.", variables, constraints), variables-constraints,
				fmt.Sprintf("%d - %d = %d.", variables, constraints, variables-constraints))
		},
	},
	"optim.costate": {
		func() trio {
			weight, finalState := limit(1, 6), limit(1, 6)
			return mk(fmt.Sprintf("Um custo terminal é %d x^2 com x = %d. Informe o coestado terminal 2·%d·x.", weight, finalState, weight), 2*weight*finalState,
				fmt.Sprintf("2·%d·%d = %d.", weight, finalState, 2*weight*finalState))
		},
		func() trio {
			rate, horizon := limit(1, 6), limit(2, 8)
			return mk(fmt.Sprintf("Um coestado decai a uma taxa de %d ao longo de %d passos para trás. Informe a diminuição total.", rate, horizon), rate*horizon,
				fmt.Sprintf("%d·%d = %d.", rate, horizon, rate*horizon))
		},
		func() trio {
			jump, costate := limit(1, 5), limit(1, 9)
			return mk(fmt.Sprintf("Uma restrição de estado ativa adiciona um salto de %d a um coestado de %d. Informe o coestado após o salto.", jump, costate), costate+jump,
				fmt.Sprintf("%d + %d = %d.", costate, jump, costate+jump))
		},
	},
	"optim.bang_bang": {
		func() trio {
			lower, upper, switches := limit(0, 4), limit(5, 9), limit(1, 3)
			return mk(fmt.Sprintf("Um controle é limitado entre %d e %d e alterna %d vezes a partir do limite inferior. Informe o valor final.", lower, upper, switches), upper,
				fmt.Sprintf("Cada alternância move entre %d e %d, então o valor é %d.", lower, upper, upper))
		},
		func() trio {
			switches, horizon := limit(1, 6), limit(2, 9)
			return mk(fmt.Sprintf("Uma função de comutação cruza zero %d vezes ao longo de um horizonte de %d intervalos. Informe os arcos bang-bang.", switches, horizon), switches+1,
				fmt.Sprintf("%d cruzamentos dividem o horizonte em %d arcos.", switches, switches+1))
		},
		func() trio {
			timeAtBound, count := limit(2, 7), limit(2, 5)
			return mk(fmt.Sprintf("Uma trajetória bang-bang passa %d unidades em cada um dos %d limites. Informe o tempo total.", timeAtBound, count), timeAtBound*count,
				fmt.Sprintf("%d·%d = %d.", timeAtBound, count, timeAtBound*count))
		},
	},
}

func registerWave14(reg *generator.Registry) {
	for id, families := range wave14Families {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave14FamiliesB {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave14FamiliesC {
		reg.Register(id, &w12Gen{families: families})
	}
}
