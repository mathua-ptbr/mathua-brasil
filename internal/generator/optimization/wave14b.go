package optimization

import (
	"fmt"
)

// wave14FamiliesB covers learning-oriented optimisation and integer models.
var wave14FamiliesB = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Learning-oriented optimisation
	// -----------------------------------------------------------------------
	"optim.implicit_diff": {
		func() trio {
			slope, hidden := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Uma camada resolve %d y + %d = 0. Informe a solução inteira y.", slope, -slope*hidden), hidden,
				fmt.Sprintf("y = -(%d)/%d = %d.", -slope*hidden, slope, hidden))
		},
		func() trio {
			jacobian, rhs := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Uma derivada implícita resolve %d z = %d. Informe z.", jacobian, jacobian*rhs), rhs,
				fmt.Sprintf("z = %d/%d = %d.", jacobian*rhs, jacobian, rhs))
		},
		func() trio {
			iterations, rhs := limit(2, 40), limit(1, 6)
			return mk(fmt.Sprintf("Uma resolução direta executou %d iterações e a passagem para trás reutiliza uma fatoração para %d lados direitos. Informe as resoluções para trás.", iterations, rhs), rhs,
				fmt.Sprintf("Uma fatoração serve %d lados direitos, então a contagem é %d independentemente das %d iterações diretas.", rhs, rhs, iterations))
		},
	},
	"optim.bilevel": {
		func() trio {
			outer, inner := limit(2, 6), limit(2, 6)
			return mk(fmt.Sprintf("Uma busca bilevel testa %d candidatos externos e resolve %d opções internas para cada um. Informe as resoluções internas.", outer, inner), outer*inner,
				fmt.Sprintf("%d·%d = %d.", outer, inner, outer*inner))
		},
		func() trio {
			innerBest, penalty := limit(4, 15), limit(1, 6)
			return mk(fmt.Sprintf("Um problema interno retorna seu ótimo %d e o externo adiciona uma penalidade de %d. Informe o objetivo externo.", innerBest, penalty), innerBest+penalty,
				fmt.Sprintf("%d + %d = %d.", innerBest, penalty, innerBest+penalty))
		},
		func() trio {
			constraints, variables := limit(1, 4), limit(2, 6)
			return mk(fmt.Sprintf("Um problema interno tem %d restrições de igualdade e %d variáveis. Informe a contagem de multiplicadores em sua forma de nível único.", constraints, variables), constraints,
				fmt.Sprintf("Um multiplicador por restrição resulta em %d.", constraints))
		},
	},
	"optim.meta_gradient": {
		func() trio {
			steps, parameters := limit(2, 8), limit(2, 9)
			return mk(fmt.Sprintf("Um meta-gradiente desenrola %d passos de treinamento com %d parâmetros. Informe as unidades de ativação armazenadas.", steps, parameters), steps*parameters,
				fmt.Sprintf("%d passos vezes %d parâmetros é %d.", steps, parameters, steps*parameters))
		},
		func() trio {
			rate, loss := limit(1, 5), limit(2, 9)
			return mk(fmt.Sprintf("Um meta-objetivo muda %d por unidade de taxa de aprendizado e a taxa muda %d. Informe a mudança de primeira ordem.", rate, loss), rate*loss,
				fmt.Sprintf("%d·%d = %d.", rate, loss, rate*loss))
		},
		func() trio {
			steps, checkpoint := limit(4, 16), limit(1, 4)
			return mk(fmt.Sprintf("Uma passagem desenrolada sobre %d passos salva checkpoints a cada %d passos. Informe os checkpoints armazenados.", steps, checkpoint), steps/checkpoint,
				fmt.Sprintf("%d dividido por %d é %d checkpoints.", steps, checkpoint, steps/checkpoint))
		},
	},
	"optim.hypergradient": {
		func() trio {
			hessian, gradient := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Um hipergradiente resolve h·z = g com h = %d e g = %d. Informe z.", hessian, hessian*gradient), gradient,
				fmt.Sprintf("z = %d/%d = %d.", hessian*gradient, hessian, gradient))
		},
		func() trio {
			parameters, products := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Um hipergradiente precisa de %d produtos hessiano-vetor para cada um de %d lotes de validação. Informe os produtos.", parameters, products), parameters*products,
				fmt.Sprintf("%d·%d = %d.", parameters, products, parameters*products))
		},
		func() trio {
			rate, weight := limit(1, 5), limit(2, 9)
			return mk(fmt.Sprintf("Um peso de regularização %d é reduzido em %d por passo de hipergradiente. Informe o novo peso.", weight, rate), weight-rate,
				fmt.Sprintf("%d - %d = %d.", weight, rate, weight-rate))
		},
	},
	"optim.diff_layers": {
		func() trio {
			value, low, high := limit(-6, 12), 0, limit(1, 9)
			clamped := value
			if clamped < low {
				clamped = low
			}
			if clamped > high {
				clamped = high
			}
			return mk(fmt.Sprintf("Uma camada de projeção sobre [%d, %d] recebe %d. Informe a saída.", low, high, value), clamped,
				fmt.Sprintf("Limitar %d a [%d, %d] resulta em %d.", value, low, high, clamped))
		},
		func() trio {
			inputs, outputs := limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("Uma camada resolve um problema com %d entradas e %d saídas. Informe as entradas do jacobiano.", inputs, outputs), inputs*outputs,
				fmt.Sprintf("%d·%d = %d entradas.", inputs, outputs, inputs*outputs))
		},
		func() trio {
			regulariser, scale := limit(1, 6), limit(2, 9)
			return mk(fmt.Sprintf("Uma camada adiciona um regularizador %d vezes a norma ao quadrado %d. Informe o termo adicionado.", regulariser, scale), regulariser*scale,
				fmt.Sprintf("%d·%d = %d.", regulariser, scale, regulariser*scale))
		},
	},
	"optim.influence": {
		func() trio {
			gradient, curvature := limit(1, 9), limit(2, 9)
			return mk(fmt.Sprintf("Uma estimativa de influência é -g/h com g = %d e h = %d. Informe-a como um inteiro.", gradient*curvature, curvature), -gradient,
				fmt.Sprintf("-(%d·%d)/%d = %d.", gradient, curvature, curvature, -gradient))
		},
		func() trio {
			points, products := limit(2, 8), limit(1, 5)
			return mk(fmt.Sprintf("Um estudo de influência pontua %d pontos de treinamento e usa %d produtos hessiano-vetor em cada. Informe os produtos.", points, products), points*products,
				fmt.Sprintf("%d·%d = %d.", points, products, points*products))
		},
		func() trio {
			weight, change := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Remover um ponto de peso %d altera a perda em %d por unidade de influência. Informe a variação total.", weight, change), weight*change,
				fmt.Sprintf("%d·%d = %d.", weight, change, weight*change))
		},
	},
	"optim.sam": {
		func() trio {
			point, radius := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Um passo de nitidez perturba um parâmetro %d por um raio de %d ao longo de seu gradiente. Informe o valor perturbado.", point, radius), point+radius,
				fmt.Sprintf("%d + %d = %d.", point, radius, point+radius))
		},
		func() trio {
			steps, gradients := limit(2, 40), 2
			return mk(fmt.Sprintf("Cada um de %d passos de nitidez avalia o gradiente %d vezes. Informe as avaliações.", steps, gradients), steps*gradients,
				fmt.Sprintf("%d·%d = %d.", steps, gradients, steps*gradients))
		},
		func() trio {
			loss, increase := limit(3, 12), limit(1, 4)
			return mk(fmt.Sprintf("A pior perda dentro de uma bola é %d e a perda limpa é %d. Informe a diferença de nitidez.", loss+increase, increase), increase,
				fmt.Sprintf("%d - %d = %d.", loss+increase, loss, increase))
		},
	},
	"optim.adversarial_training": {
		func() trio {
			input, epsilon, sign := limit(2, 9), limit(1, 3), limit(-1, 1)
			if sign == 0 {
				sign = 1
			}
			return mk(fmt.Sprintf("Um ataque de um passo move uma entrada %d em %d vezes o sinal %d. Informe a entrada perturbada.", input, epsilon, sign), input+epsilon*sign,
				fmt.Sprintf("%d + %d·%d = %d.", input, epsilon, sign, input+epsilon*sign))
		},
		func() trio {
			steps, batch := limit(2, 6), limit(1, 5)
			return mk(fmt.Sprintf("Um ataque realiza %d passos de subida sobre um lote de %d exemplos. Informe as avaliações do gradiente.", steps, batch), steps*batch,
				fmt.Sprintf("%d·%d = %d.", steps, batch, steps*batch))
		},
		func() trio {
			clean, drop := limit(6, 15), limit(1, 4)
			return mk(fmt.Sprintf("Um modelo robusto pontua %d em dados limpos e %d abaixo disso em dados perturbados. Informe a pontuação perturbada.", clean, drop), clean-drop,
				fmt.Sprintf("%d - %d = %d.", clean, drop, clean-drop))
		},
	},
	"optim.dro": {
		func() trio {
			loss, worst, radius := limit(2, 9), limit(2, 9), limit(1, 3)
			return mk(fmt.Sprintf("Um risco robusto é (1 - r)L + r W com L = %d, W = %d e r = 1/%d. Informe o numerador do risco ponderado antes de dividir por %d.", loss, worst, radius, radius), (radius-1)*loss+worst,
				fmt.Sprintf("(%d - 1)·%d + %d = %d, e dividir por %d dá o risco.", radius, loss, worst, (radius-1)*loss+worst, radius))
		},
		func() trio {
			radius, shift := limit(2, 6), limit(1, 5)
			return mk(fmt.Sprintf("Um raio de Wasserstein de %d é escalado por %d. Informe a penalidade efetiva.", radius, shift), radius*shift,
				fmt.Sprintf("%d·%d = %d.", radius, shift, radius*shift))
		},
		func() trio {
			average, gap := limit(2, 9), limit(1, 6)
			return mk(fmt.Sprintf("Um risco empírico é %d e o risco de pior caso é %d maior. Informe o risco de pior caso.", average, gap), average+gap,
				fmt.Sprintf("%d + %d = %d.", average, gap, average+gap))
		},
	},
	"optim.gradient_penalty": {
		func() trio {
			loss, weight, gradient := limit(2, 9), limit(1, 4), limit(1, 5)
			return mk(fmt.Sprintf("Um objetivo penalizado é L + λ||g||² com L = %d, λ = %d e ||g|| = %d. Informe-o.", loss, weight, gradient), loss+weight*gradient*gradient,
				fmt.Sprintf("%d + %d·%d² = %d.", loss, weight, gradient, loss+weight*gradient*gradient))
		},
		func() trio {
			points, cost := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("Uma penalidade é avaliada em %d pontos amostrados custando %d cada. Informe as avaliações.", points, cost), points*cost,
				fmt.Sprintf("%d·%d = %d.", points, cost, points*cost))
		},
		func() trio {
			slope, weight := limit(2, 20), limit(1, 3)
			return mk(fmt.Sprintf("Um modelo linear tem inclinação %d e um peso de penalidade de %d. Informe a penalidade sobre a inclinação.", slope, weight), weight*slope*slope,
				fmt.Sprintf("%d·%d² = %d.", weight, slope, weight*slope*slope))
		},
	},
	// -----------------------------------------------------------------------
	// Integer models
	// -----------------------------------------------------------------------
	"optim.branch_cut": {
		func() trio {
			depth := limit(2, 40)
			total := 1
			for i := 0; i < depth; i++ {
				total *= 2
			}
			return mk(fmt.Sprintf("Uma árvore de ramificação binária completa tem profundidade %d. Informe seu número de nós.", depth), total-1,
				fmt.Sprintf("Uma árvore completa de profundidade %d tem 2^%d - 1 = %d nós.", depth, depth, total-1))
		},
		func() trio {
			cuts, nodes := limit(1, 4), limit(2, 9)
			return mk(fmt.Sprintf("Cada um de %d nós adiciona %d cortes. Informe os cortes adicionados.", nodes, cuts), cuts*nodes,
				fmt.Sprintf("%d·%d = %d.", cuts, nodes, cuts*nodes))
		},
		func() trio {
			bound, incumbent := limit(8, 20), limit(1, 6)
			return mk(fmt.Sprintf("Um limite de nó é %d e o incumbente é %d abaixo dele. Informe o valor do incumbente.", bound, incumbent), bound-incumbent,
				fmt.Sprintf("%d - %d = %d.", bound, incumbent, bound-incumbent))
		},
	},
	"optim.lagrangian_relaxation": {
		func() trio {
			cost, multiplier, residual := limit(2, 9), limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("Um lagrangiano é custo %d mais multiplicador %d vezes resíduo %d. Informe seu valor.", cost, multiplier, residual), cost+multiplier*residual,
				fmt.Sprintf("%d + %d·%d = %d.", cost, multiplier, residual, cost+multiplier*residual))
		},
		func() trio {
			relaxed, penalty := limit(6, 15), limit(1, 4)
			return mk(fmt.Sprintf("Um valor relaxado é %d e um reparo de viabilidade aumenta o custo em %d. Informe o custo reparado.", relaxed, penalty), relaxed+penalty,
				fmt.Sprintf("%d + %d = %d.", relaxed, penalty, relaxed+penalty))
		},
		func() trio {
			constraints, blocks := limit(1, 3), limit(2, 20)
			return mk(fmt.Sprintf("Relaxar %d restrições de acoplamento deixa %d blocos independentes. Informe o total de subproblemas.", constraints, blocks), blocks,
				fmt.Sprintf("Os %d blocos restantes são resolvidos independentemente, então a contagem é %d.", blocks, blocks))
		},
	},
	"optim.subgradient_lagrangian": {
		func() trio {
			multiplier, step, residual := limit(1, 5), limit(1, 4), limit(1, 6)
			return mk(fmt.Sprintf("Uma atualização dual é λ + t·r com λ = %d, t = %d e r = %d. Informe o novo multiplicador.", multiplier, step, residual), multiplier+step*residual,
				fmt.Sprintf("%d + %d·%d = %d.", multiplier, step, residual, multiplier+step*residual))
		},
		func() trio {
			start, decrease := limit(8, 20), limit(1, 5)
			return mk(fmt.Sprintf("Um valor dual sobe de %d em %d em um passo. Informe o novo valor.", start, decrease), start+decrease,
				fmt.Sprintf("%d + %d = %d.", start, decrease, start+decrease))
		},
		func() trio {
			iterations, perStep := limit(2, 9), limit(1, 3)
			return mk(fmt.Sprintf("Uma busca de multiplicador executa %d iterações e usa %d avaliações de subgradiente em cada. Informe as avaliações.", iterations, perStep), iterations*perStep,
				fmt.Sprintf("%d·%d = %d.", iterations, perStep, iterations*perStep))
		},
	},
	"optim.gomory_cut": {
		func() trio {
			whole, fraction := limit(1, 8), limit(1, 9)
			return mk(fmt.Sprintf("O lado direito de um tableau é %d,%d. Digite sua parte inteira.", whole, fraction), whole,
				fmt.Sprintf("A parte inteira de %d,%d é %d.", whole, fraction, whole))
		},
		func() trio {
			basic, fractional := limit(2, 20), limit(1, 3)
			return mk(fmt.Sprintf("Uma base tem %d variáveis básicas e %d delas são fracionárias. Digite as básicas inteiras.", basic, fractional), basic-fractional,
				fmt.Sprintf("%d - %d = %d.", basic, fractional, basic-fractional))
		},
		func() trio {
			rounds, cuts := limit(1, 4), limit(1, 5)
			return mk(fmt.Sprintf("Um solver adiciona %d cortes por rodada ao longo de %d rodadas. Digite os cortes adicionados.", cuts, rounds), cuts*rounds,
				fmt.Sprintf("%d·%d = %d.", cuts, rounds, cuts*rounds))
		},
	},
	"optim.cutting_stock": {
		func() trio {
			pieces, length, roll := limit(2, 6), limit(2, 6), 10
			return mk(fmt.Sprintf("Um pedido precisa de %d peças de comprimento %d a partir de rolos de comprimento %d. Digite os rolos necessários quando não há desperdício.", pieces, length, roll), (pieces*length+roll-1)/roll,
				fmt.Sprintf("%d·%d = %d unidades, e %d rolos comportam %d.", pieces, length, pieces*length, (pieces*length+roll-1)/roll, ((pieces*length+roll-1)/roll)*roll))
		},
		func() trio {
			pieces, perPattern := limit(2, 20), limit(1, 3)
			return mk(fmt.Sprintf("Um padrão produz %d peças e %d padrões são usados. Digite as peças produzidas.", perPattern, pieces), pieces*perPattern,
				fmt.Sprintf("%d·%d = %d.", pieces, perPattern, pieces*perPattern))
		},
		func() trio {
			demand, perRoll, rolls := limit(4, 12), limit(2, 5), limit(2, 5)
			return mk(fmt.Sprintf("Um estoque de %d rolos comporta %d peças cada e a demanda é %d. Digite as peças excedentes.", rolls, perRoll, demand), rolls*perRoll-demand,
				fmt.Sprintf("%d·%d - %d = %d.", rolls, perRoll, demand, rolls*perRoll-demand))
		},
	},
	"optim.facility_location": {
		func() trio {
			fixed, open, assign, customers := limit(3, 9), limit(1, 3), limit(1, 4), limit(2, 6)
			return mk(fmt.Sprintf("%d instalações custam %d cada para abrir e %d clientes custam %d cada para atribuir. Digite o custo total.", open, fixed, customers, assign), open*fixed+customers*assign,
				fmt.Sprintf("%d·%d + %d·%d = %d.", open, fixed, customers, assign, open*fixed+customers*assign))
		},
		func() trio {
			customers, open := limit(4, 12), limit(1, 4)
			return mk(fmt.Sprintf("%d clientes são atendidos por %d instalações abertas. Digite as atribuições.", customers, open), customers,
				fmt.Sprintf("Cada cliente recebe exatamente uma atribuição, então a contagem é %d.", customers))
		},
		func() trio {
			open, closed := limit(1, 20), limit(1, 4)
			return mk(fmt.Sprintf("Uma rede tem %d instalações abertas e %d fechadas. Digite o total de instalações.", open, closed), open+closed,
				fmt.Sprintf("%d + %d = %d.", open, closed, open+closed))
		},
	},
	"optim.tsp_relaxation": {
		func() trio {
			cities := limit(3, 40)
			return mk(fmt.Sprintf("Um tour visita %d cidades e retorna ao início. Digite seu número de arestas.", cities), cities,
				fmt.Sprintf("Um ciclo por %d cidades tem %d arestas.", cities, cities))
		},
		func() trio {
			cities := limit(3, 40)
			return mk(fmt.Sprintf("A relaxação de grau dá duas arestas por cidade para %d cidades. Digite o total de extremidades de arestas.", cities), 2*cities,
				fmt.Sprintf("2·%d = %d extremidades, o que corresponde a %d arestas.", cities, 2*cities, cities))
		},
		func() trio {
			cycles, each := limit(2, 4), limit(2, 20)
			return mk(fmt.Sprintf("Uma solução relaxada divide %d cidades em %d ciclos disjuntos de %d cidades. Digite as arestas nos ciclos.", cycles*each, each, each), cycles*each,
				fmt.Sprintf("%d ciclos de %d cidades carregam %d arestas no total.", cycles, each, cycles*each))
		},
	},
	"optim.quadratic_assignment": {
		func() trio {
			flow, distance, pairs := limit(1, 5), limit(1, 5), limit(2, 5)
			return mk(fmt.Sprintf("Uma atribuição quadrática tem %d pares com fluxo %d e distância %d. Digite seu custo.", pairs, flow, distance), pairs*flow*distance,
				fmt.Sprintf("%d·%d·%d = %d.", pairs, flow, distance, pairs*flow*distance))
		},
		func() trio {
			facilities := limit(2, 40)
			return mk(fmt.Sprintf("Uma atribuição de %d instalações a %d locais é escrita como uma matriz de permutação. Digite o número de uns.", facilities, facilities), facilities,
				fmt.Sprintf("Uma matriz de permutação de ordem %d tem %d uns.", facilities, facilities))
		},
		func() trio {
			pairs, variables := limit(2, 4), limit(2, 20)
			return mk(fmt.Sprintf("Uma linearização usa %d variáveis de par para cada um de %d pares de locais. Digite as variáveis.", pairs, variables), pairs*variables,
				fmt.Sprintf("%d·%d = %d.", pairs, variables, pairs*variables))
		},
	},
	"optim.big_m": {
		func() trio {
			upper, rhs := limit(6, 15), limit(1, 5)
			return mk(fmt.Sprintf("A atividade de uma restrição é limitada por %d e seu lado direito é %d. Digite o menor M válido.", upper, rhs), upper-rhs,
				fmt.Sprintf("%d - %d = %d.", upper, rhs, upper-rhs))
		},
		func() trio {
			value, offset := limit(1, 9), limit(1, 5)
			return mk(fmt.Sprintf("Uma restrição com chaveamento lê x + M z ≤ b com x = %d e M = %d. Digite o lado esquerdo quando z = 1 e b é o limite %d.", value, offset, value+offset), value+offset,
				fmt.Sprintf("%d + %d = %d, o que atende ao limite.", value, offset, value+offset))
		},
		func() trio {
			constraints, binaries := limit(2, 6), limit(1, 4)
			return mk(fmt.Sprintf("Um modelo tem %d restrições com chaveamento e %d chaves binárias. Digite as variáveis binárias.", constraints, binaries), binaries,
				fmt.Sprintf("Uma binária serve cada linha com chaveamento, então a contagem é %d.", binaries))
		},
	},
	"optim.sos1": {
		func() trio {
			sets, members := limit(1, 20), limit(2, 9)
			return mk(fmt.Sprintf("Um modelo tem %d conjuntos SOS1 de %d membros cada. Digite o total de membros.", sets, members), sets*members,
				fmt.Sprintf("%d·%d = %d.", sets, members, sets*members))
		},
		func() trio {
			alternatives := limit(3, 40)
			return mk(fmt.Sprintf("Uma escolha entre %d alternativas precisa de %d binárias em um modelo big-M e um conjunto SOS1. Digite as binárias que o conjunto economiza.", alternatives, alternatives), alternatives-1,
				fmt.Sprintf("%d binárias são substituídas por um conjunto, economizando %d.", alternatives, alternatives-1))
		},
		func() trio {
			breakpoints := limit(2, 40)
			return mk(fmt.Sprintf("Uma função linear por partes tem %d pontos de quebra. Digite os segmentos em sua formulação SOS1.", breakpoints), breakpoints-1,
				fmt.Sprintf("%d pontos de quebra dão %d segmentos.", breakpoints, breakpoints-1))
		},
	},
}
