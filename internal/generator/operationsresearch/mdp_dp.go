package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func mdpDPConcepts() []orGen {
	return []orGen{
		{id: "or.mdp.finite_dp", label: "Programação dinâmica de horizonte finito e recursão de Bellman", gen: genFiniteDP},
		{id: "or.mdp.discounted_mdp", label: "Processos de decisão de Markov com desconto e horizonte infinito", gen: genDiscountedMDP},
		{id: "or.mdp.value_iteration", label: "Iteração de valor e limites de erro por contração", gen: genValueIteration},
		{id: "or.mdp.policy_iteration", label: "Avaliação de política e iteração de política de Howard", gen: genPolicyIteration},
		{id: "or.mdp.lp_mdp", label: "Formulação de programação linear de MDPs com desconto", gen: genLPMDP},
		{id: "or.mdp.average_reward", label: "MDPs com recompensa média e iteração de valor relativa", gen: genAverageReward},
		{id: "or.mdp.optimal_stopping", label: "Parada ótima e o problema da secretária", gen: genOptimalStopping},
		{id: "or.mdp.multi_armed_bandits", label: "Bandidos com múltiplos braços e limites inferiores de arrependimento", gen: genBandits},
		{id: "or.mdp.gittins_ucb", label: "Índice de Gittins e algoritmos de limite superior de confiança", gen: genGittinsUCB},
		{id: "or.mdp.approximate_dp", label: "Programação dinâmica aproximada e maldição da dimensionalidade", gen: genApproximateDP},
	}
}

func genFiniteDP(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 50)
		v1 := limit(0, 100)
		r2 := limit(1, 50)
		v2 := limit(0, 100)
		best := maxInt(r1+v1, r2+v2)
		q := fmt.Sprintf("Em um estado de programação dinâmica de horizonte finito, a ação A produz recompensa imediata %d e valor de continuação %d, enquanto a ação B produz recompensa imediata %d e valor de continuação %d. Pela recursão de Bellman, qual é o valor ótimo?", r1, v1, r2, v2)
		ex := fmt.Sprintf("A ação A tem valor %d + %d = %d e a ação B tem valor %d + %d = %d. O máximo de Bellman é %d.", r1, v1, r1+v1, r2, v2, r2+v2, best)
		return mkInt("fdp_max_two_actions", kp, q, best, ex, map[string]int{"r1": r1, "v1": v1, "r2": r2, "v2": v2}, "reward")
	case 2:
		p := limit(10, 90)
		r := limit(0, 50)
		V1 := limit(0, 100)
		V2 := limit(0, 100)
		val := float64(r) + float64(p)*float64(V1)/100.0 + float64(100-p)*float64(V2)/100.0
		q := fmt.Sprintf("Um backup de Bellman de horizonte finito recebe recompensa imediata %d. Com probabilidade de %d por cento o próximo estado tem valor de continuação %d e, caso contrário, o valor de continuação é %d. Calcule o valor esperado do backup.", r, p, V1, V2)
		ex := fmt.Sprintf("A esperança é %d + (%d/100) vezes %d + (%d/100) vezes %d = %.2f.", r, p, V1, 100-p, V2, val)
		return mkF2("fdp_expectation_backup", kp, q, val, ex, map[string]int{"r": r, "p": p, "V1": V1, "V2": V2}, "reward")
	default:
		r := limit(10, 100)
		T := limit(1, 10)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := float64(r) * (1.0 - math.Pow(beta, float64(T))) / (1.0 - beta)
		q := fmt.Sprintf("Um problema de horizonte finito rende recompensa constante %d por período durante %d períodos, com fator de desconto %d/100 por período. Calcule o valor presente descontado $r(1-\\beta^T)/(1-\\beta)$.", r, T, b)
		ex := fmt.Sprintf("Com $\\beta = %d/100 = %.2f$ e T = %d, a soma geométrica é %d vezes (1 - %.2f^%d)/(1 - %.2f) = %.2f.", b, beta, T, r, beta, T, beta, val)
		return mkF2("fdp_finite_geometric", kp, q, val, ex, map[string]int{"r": r, "T": T, "b": b}, "reward")
	}
}

func genDiscountedMDP(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := (float64(r1) + beta*float64(r2)) / (1.0 - beta*beta)
		q := fmt.Sprintf("Uma política estacionária com desconto alterna entre recompensa %d no estado 1 e recompensa %d no estado 2, retornando ao estado 1 após o estado 2. O fator de desconto é %d/100. Calcule o valor do estado 1, $V_1 = (r_1 + \\beta r_2)/(1-\\beta^2)$.", r1, r2, b)
		ex := fmt.Sprintf("Escrevendo $V_1 = r_1 + \\beta r_2 + \\beta^2 V_1$ com $\\beta = %.2f$ obtém-se $V_1 = (%d + %.2f \\times %d)/(1 - %.2f^2) = %.2f$.", beta, r1, beta, r2, beta, val)
		return mkF2("dmdp_alternating_value", kp, q, val, ex, map[string]int{"r1": r1, "r2": r2, "b": b}, "reward")
	case 2:
		r1 := limit(1, 100)
		V1 := limit(0, 200)
		r2 := limit(1, 100)
		V2 := limit(0, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		q1 := float64(r1) + beta*float64(V1)
		q2 := float64(r2) + beta*float64(V2)
		best := math.Max(q1, q2)
		q := fmt.Sprintf("Em um backup de MDP com desconto, a ação A dá recompensa %d e transita para um estado com valor %d, enquanto a ação B dá recompensa %d e transita para um estado com valor %d. O fator de desconto é %d/100. Calcule o valor de otimalidade de Bellman $\\max_a [r(s,a) + \\beta V(s')]$.", r1, V1, r2, V2, b)
		ex := fmt.Sprintf("A ação A dá %.2f + %.2f vezes %.0f = %.2f e a ação B dá %.2f + %.2f vezes %.0f = %.2f. O máximo é %.2f.", float64(r1), beta, float64(V1), q1, float64(r2), beta, float64(V2), q2, best)
		return mkF2("dmdp_bellman_max", kp, q, best, ex, map[string]int{"r1": r1, "V1": V1, "r2": r2, "V2": V2, "b": b}, "reward")
	default:
		r := limit(100, 2000)
		b := limit(5, 50)
		T := limit(1, 8)
		beta := float64(100-b) / 100.0
		val := float64(r) * math.Pow(beta, float64(T))
		q := fmt.Sprintf("Um fluxo de caixa de %d é recebido em %d períodos. Com taxa de desconto por período de %d por cento, então $\\beta = (100-%d)/100$, calcule seu valor presente descontado.", r, T, b, b)
		ex := fmt.Sprintf("O fator de desconto é %.2f. O valor presente é %d vezes %.2f^%d = %.2f.", beta, r, beta, T, val)
		return mkF2("dmdp_discounted_cashflow", kp, q, val, ex, map[string]int{"r": r, "b": b, "T": T}, "value")
	}
}

func genValueIteration(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(20, 80)
		k := limit(1, 10)
		delta := limit(1, 20)
		beta := float64(b) / 100.0
		bound := math.Pow(beta, float64(k)) / (1.0 - beta) * float64(delta)
		q := fmt.Sprintf("A iteração de valor para um MDP com desconto tem fator de desconto %d/100, resíduo de Bellman inicial %d e completou %d iterações. Usando o limite de erro do resíduo, calcule $\\beta^k \\delta / (1-\\beta)$.", b, delta, k)
		ex := fmt.Sprintf("O fator de contração é %.2f^%d = %.4f. Multiplicando pelo resíduo %d e dividindo por 1 - %.2f, obtém-se %.4f.", beta, k, math.Pow(beta, float64(k)), delta, beta, bound)
		return mkF4("vi_error_residual_bound", kp, q, bound, ex, map[string]int{"b": b, "k": k, "delta": delta}, "erro de valor")
	case 2:
		b := limit(20, 80)
		k := limit(1, 10)
		D := limit(1, 100)
		beta := float64(b) / 100.0
		bound := math.Pow(beta, float64(k)) * float64(D)
		q := fmt.Sprintf("Dois vetores de valor diferem em no máximo %d na norma do supremo. Após %d aplicações do operador de Bellman com fator de desconto %d/100, qual é o limite superior de contração $\\beta^k D$ sobre a nova diferença?", D, k, b)
		ex := fmt.Sprintf("O operador de Bellman é uma $\\beta$-contração, então a diferença é no máximo %.2f^%d vezes %d = %.4f.", beta, k, D, bound)
		return mkF4("vi_contraction_bound", kp, q, bound, ex, map[string]int{"b": b, "k": k, "D": D}, "erro de valor")
	default:
		var b, delta, epsMilli, iters int
		for {
			b = limit(30, 85)
			delta = limit(1, 20)
			epsMilli = limit(10, 300)
			beta := float64(b) / 100.0
			eps := float64(epsMilli) / 1000.0
			ratio := eps * (1.0 - beta) / float64(delta)
			if ratio > 0 && ratio < 1 {
				iters = int(math.Ceil(math.Log(ratio) / math.Log(beta)))
				break
			}
		}
		if iters < 1 {
			iters = 1
		}
		q := fmt.Sprintf("A iteração de valor começa com resíduo de Bellman %d e fator de desconto %d/100. Quantas iterações são necessárias para que o limite de erro do resíduo $\\beta^k \\delta/(1-\\beta)$ seja no máximo %.3f?", delta, b, float64(epsMilli)/1000.0)
		ex := fmt.Sprintf("Resolva $(%d/100)^k \\times %d / (1 - %d/100) \\le %.3f$. Aplicando logaritmos, obtém-se $k \\ge \\ln(\\epsilon(1-\\beta)/\\delta)/\\ln(\\beta) = %.4f$, então o menor inteiro é %d.", b, delta, b, float64(epsMilli)/1000.0, math.Log(float64(epsMilli)/1000.0*(1.0-float64(b)/100.0)/float64(delta))/math.Log(float64(b)/100.0), iters)
		return mkInt("vi_iterations_to_tolerance", kp, q, iters, ex, map[string]int{"b": b, "delta": delta, "epsMilli": epsMilli}, "iterations")
	}
}

func genPolicyIteration(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(10, 100)
		b := limit(10, 90)
		pStay := limit(10, 90)
		beta := float64(b) / 100.0
		p := float64(pStay) / 100.0
		val := float64(r) / (1.0 - beta*p)
		q := fmt.Sprintf("A avaliação de política para um MDP descontado de um único estado tem recompensa imediata %d, fator de desconto %d/100 e probabilidade de auto-laço de %d por cento. Resolva a equação linear $V = r + \\beta p V$ para $V$.", r, b, pStay)
		ex := fmt.Sprintf("Reorganizando, obtém-se $V = r/(1 - \\beta p) = %d/(1 - %.2f \\times %.2f) = %.2f$.", r, beta, p, val)
		return mkF2("pi_policy_evaluation_loop", kp, q, val, ex, map[string]int{"r": r, "b": b, "pStay": pStay}, "value")
	case 2:
		r1 := limit(1, 100)
		V1 := limit(0, 200)
		r2 := limit(1, 100)
		V2 := limit(0, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		adv := (float64(r1) + beta*float64(V1)) - (float64(r2) + beta*float64(V2))
		q := fmt.Sprintf("Em um passo de melhoria de política, a ação A tem recompensa %d e valor do próximo estado %d, enquanto a ação B tem recompensa %d e valor do próximo estado %d. Com fator de desconto %d/100, calcule a vantagem de A sobre B.", r1, V1, r2, V2, b)
		ex := fmt.Sprintf("Os valores das ações são %.2f e %.2f, então a vantagem de A sobre B é %.2f.", float64(r1)+beta*float64(V1), float64(r2)+beta*float64(V2), adv)
		return mkF2("pi_advantage_comparison", kp, q, adv, ex, map[string]int{"r1": r1, "V1": V1, "r2": r2, "V2": V2, "b": b}, "reward")
	default:
		A := limit(2, 8)
		S := limit(2, 17)
		ctx := pickStr([]string{"controlador de robô", "política de precificação", "agendador de manutenção", "política de roteamento", "controlador de estoque", "substituição de máquina", "roteamento de chamadas", "despacho de energia", "plano de tratamento", "política de publicidade"})
		count := powInt(A, S)
		q := fmt.Sprintf("Um MDP descontado finito tem %d estados e %d ações disponíveis em cada estado, com um %s regido por uma política determinística estacionária. Quantas políticas determinísticas estacionárias existem?", S, A, ctx)
		ex := fmt.Sprintf("Cada um dos %d estados escolhe independentemente uma das %d ações, resultando em %d^%d = %d políticas.", S, A, A, S, count)
		return mkInt("pi_policy_count", kp, q, count, ex, map[string]int{"A": A, "S": S}, "policies")
	}
}

func genLPMDP(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 25)
		m := limit(2, 10)
		ctx := pickStr([]string{"MDP", "modelo de controle estocástico", "modelo de decisão de Markov", "modelo de decisão dinâmica", "modelo de decisão sequencial", "ambiente de aprendizado por reforço", "modelo de controle ótimo", "problema de projeto de política"})
		constraints := n * m
		q := fmt.Sprintf("Um %s descontado tem %d estados e %d ações por estado. No programa linear primal de Bellman que minimiza $\\sum_s V(s)$, uma desigualdade $V(s) \\ge r(s,a) + \\beta\\sum_{s'}P(s'|s,a)V(s')$ é escrita para cada par estado-ação. Quantas restrições existem?", ctx, n, m)
		ex := fmt.Sprintf("Cada um dos %d estados se combina com cada uma das %d ações, resultando em %d vezes %d = %d restrições de Bellman.", n, m, n, m, constraints)
		return mkInt("lpmdp_constraint_count", kp, q, constraints, ex, map[string]int{"n": n, "m": m}, "constraints")
	case 2:
		V := limit(50, 150)
		r := limit(1, 50)
		Vnext := limit(0, 100)
		b := limit(10, 90)
		slack := float64(V) - (float64(r) + float64(b)*float64(Vnext)/100.0)
		q := fmt.Sprintf("Uma função de valor candidata fornece valor de estado %d. Para uma ação com recompensa imediata %d e valor do próximo estado %d, a desigualdade de Bellman exige $V(s) \\ge r + \\beta V(s')$ com fator de desconto %d/100. Calcule a folga $V(s) - r - \\beta V(s')$.", V, r, Vnext, b)
		ex := fmt.Sprintf("O lado direito é %d + %.2f vezes %d = %.2f, então a folga é %d - %.2f = %.2f.", r, float64(b)/100.0, Vnext, float64(r)+float64(b)*float64(Vnext)/100.0, V, float64(r)+float64(b)*float64(Vnext)/100.0, slack)
		return mkF2("lpmdp_bellman_slack", kp, q, slack, ex, map[string]int{"V": V, "r": r, "Vnext": Vnext, "b": b}, "value")
	default:
		r := limit(10, 200)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		val := float64(r) / (1.0 - beta)
		q := fmt.Sprintf("Uma política estacionária em um MDP descontado ganha recompensa constante %d a cada período para sempre. O programa linear dual de ocupação soma recompensas esperadas descontadas com fator de desconto %d/100. Calcule a recompensa total descontada $r/(1-\\beta)$.", r, b)
		ex := fmt.Sprintf("A série geométrica soma %d/(1 - %.2f) = %d/(%.2f) = %.2f.", r, beta, r, 1.0-beta, val)
		return mkF2("lpmdp_dual_total_reward", kp, q, val, ex, map[string]int{"r": r, "b": b}, "reward")
	}
}

func genAverageReward(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		r3 := limit(1, 100)
		g := float64(r1+r2+r3) / 3.0
		q := fmt.Sprintf("Uma política determinística de recompensa média segue um ciclo de três estados com recompensas %d, %d e %d por visita. Calcule sua recompensa média de longo prazo por período.", r1, r2, r3)
		ex := fmt.Sprintf("Ao longo de um ciclo, a política ganha %d + %d + %d = %d em 3 períodos, então a recompensa média é %.2f.", r1, r2, r3, r1+r2+r3, g)
		return mkF2("avg_reward_cycle_mean", kp, q, g, ex, map[string]int{"r1": r1, "r2": r2, "r3": r3}, "recompensa por período")
	case 2:
		h1 := limit(0, 100)
		h2 := limit(0, 100)
		h3 := limit(0, 100)
		span := maxInt(h1, maxInt(h2, h3)) - minInt(h1, minInt(h2, h3))
		q := fmt.Sprintf("A iteração de valor relativo produz o vetor de valor relativo (%d, %d, %d). Calcule sua amplitude $\\max_i h(i) - \\min_i h(i)$, que é usada para testar a convergência.", h1, h2, h3)
		ex := fmt.Sprintf("O máximo é %d e o mínimo é %d, então a amplitude é %d.", maxInt(h1, maxInt(h2, h3)), minInt(h1, minInt(h2, h3)), span)
		return mkInt("avg_reward_relative_span", kp, q, span, ex, map[string]int{"h1": h1, "h2": h2, "h3": h3}, "value")
	default:
		p := limit(10, 90)
		r1 := limit(1, 100)
		r2 := limit(1, 100)
		g := (float64(p)/100.0)*float64(r1) + (1.0-float64(p)/100.0)*float64(r2)
		q := fmt.Sprintf("Uma cadeia de recompensa média de dois estados passa %d por cento de seu tempo estacionário no estado 1 e o restante no estado 2. As recompensas dos estados são %d e %d. Calcule a recompensa média de longo prazo.", p, r1, r2)
		ex := fmt.Sprintf("Ponderar as recompensas pelas probabilidades estacionárias dá (%d/100) vezes %d + (%d/100) vezes %d = %.2f.", p, r1, 100-p, r2, g)
		return mkF2("avg_reward_stationary_weighted", kp, q, g, ex, map[string]int{"p": p, "r1": r1, "r2": r2}, "recompensa por período")
	}
}

func secretaryP(n, r int) float64 {
	sum := 0.0
	for j := r; j <= n-1; j++ {
		sum += 1.0 / float64(j)
	}
	return float64(r) / float64(n) * sum
}

func genOptimalStopping(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(10, 80)
		r := limit(1, n-1)
		p := secretaryP(n, r)
		q := fmt.Sprintf("Em um problema da secretária com %d candidatos, a política rejeita os primeiros %d candidatos e então aceita o próximo recorde. Qual é a probabilidade de selecionar o melhor candidato?", n, r)
		ex := fmt.Sprintf("O melhor candidato deve estar após a posição %d e ser o melhor entre os primeiros j para sua posição j. Somando, obtém-se $(%d/%d)\\sum_{j=%d}^{%d} 1/j = %.4f$.", r, r, n, r, n-1, p)
		return mkF4("optimal_stop_fixed_threshold", kp, q, p, ex, map[string]int{"n": n, "r": r}, "probability")
	case 2:
		n := limit(5, 60)
		bestR := 1
		bestP := -1.0
		for r := 1; r < n; r++ {
			p := secretaryP(n, r)
			if p > bestP+1e-15 {
				bestP = p
				bestR = r
			}
		}
		ctx := pickStr([]string{"comitê de contratação", "missão de satélite", "painel de bolsas", "busca de pesquisa", "observação de torneio", "fluxo de aquisições", "seleção de residência", "entrevista de engenharia", "triagem de investimentos", "revisão de compras", "competição de design", "amostragem de auditoria"})
		q := fmt.Sprintf("Para um problema da secretária com %d candidatos, o %s quer rejeitar um bloco inicial de r candidatos e então selecionar o primeiro recorde. Calcule o ponto de corte inteiro r em {1,...,n-1} que maximiza a probabilidade de selecionar o melhor candidato.", n, ctx)
		ex := fmt.Sprintf("Avaliar $(r/%d)\\sum_{j=r}^{%d} 1/j$ para cada ponto de corte inteiro r dá o máximo em r = %d com probabilidade %.4f.", n, n-1, bestR, bestP)
		return mkInt("optimal_stop_best_cutoff", kp, q, bestR, ex, map[string]int{"n": n}, "cutoff")
	default:
		v := limit(1, 100)
		a := limit(1, 100)
		b := limit(1, 100)
		c := limit(1, 100)
		cont := float64(a+b+c) / 3.0
		val := math.Max(float64(v), cont)
		q := fmt.Sprintf("Em um problema de parada ótima de dois estágios, uma oferta atual é %d. Se o tomador de decisão continuar, a oferta final é igualmente provável de ser %d, %d ou %d. Por indução retroativa, qual é o retorno esperado ótimo?", v, a, b, c)
		ex := fmt.Sprintf("O valor de continuação é (%d + %d + %d)/3 = %.2f. Comparar com a oferta atual %d dá max(%d, %.2f) = %.2f.", a, b, c, cont, v, v, cont, val)
		return mkF2("optimal_stop_two_stage", kp, q, val, ex, map[string]int{"v": v, "a": a, "b": b, "c": c}, "payoff")
	}
}

func genBandits(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(5, 95)
		q := limit(5, 95)
		for p == q {
			q = limit(5, 95)
		}
		pf := float64(p) / 100.0
		qf := float64(q) / 100.0
		kl := pf*math.Log(pf/qf) + (1.0-pf)*math.Log((1.0-pf)/(1.0-qf))
		qtext := fmt.Sprintf("Uma análise de bandit compara dois braços de Bernoulli com probabilidades de sucesso de %d por cento e %d por cento. Calcule a divergência de Kullback-Leibler $D_{\\mathrm{KL}}(p\\|q)$ em nats.", p, q)
		ex := fmt.Sprintf("$D_{\\mathrm{KL}}(p\\|q) = %.2f\\ln(%.2f/%.2f) + %.2f\\ln(%.2f/%.2f) = %.4f$ nats.", pf, pf, qf, 1.0-pf, 1.0-pf, 1.0-qf, kl)
		return mkF4("bandit_kl_divergence", kp, qtext, kl, ex, map[string]int{"p": p, "q": q}, "nats")
	case 2:
		T := limit(100, 1000)
		n1 := limit(1, T-1)
		d1 := limit(1, 10)
		d2 := limit(1, 10)
		regret := n1*d1 + (T-n1)*d2
		q := fmt.Sprintf("Um bandit de dois braços é puxado %d vezes no total. O primeiro braço é puxado %d vezes e perde %d de recompensa por puxada em relação ao ótimo; o segundo braço é puxado nas vezes restantes e perde %d por puxada. Qual é o arrependimento acumulado?", T, n1, d1, d2)
		ex := fmt.Sprintf("O arrependimento é %d vezes %d mais (%d - %d) vezes %d = %d.", n1, d1, T, n1, d2, regret)
		return mkInt("bandit_cumulative_regret", kp, q, regret, ex, map[string]int{"T": T, "n1": n1, "d1": d1, "d2": d2}, "regret")
	default:
		T := limit(20, 1000)
		n := limit(1, minInt(50, T))
		bonus := math.Sqrt(2.0 * math.Log(float64(T)) / float64(n))
		q := fmt.Sprintf("Um bandit UCB1 jogou um braço %d vezes após um horizonte total de %d puxadas. Calcule seu bônus de exploração $\\sqrt{2\\ln T/n}$.", n, T)
		ex := fmt.Sprintf("O bônus é $\\sqrt{2\\ln(%d)/%d} = \\sqrt{%.4f} = %.4f$.", T, n, 2.0*math.Log(float64(T))/float64(n), bonus)
		return mkF4("bandit_ucb1_bonus", kp, q, bonus, ex, map[string]int{"T": T, "n": n}, "reward")
	}
}

func genGittinsUCB(kp int) generator.Problem {
	switch kp {
	case 1:
		T := limit(20, 1000)
		n := limit(1, minInt(60, T))
		s := limit(0, n)
		score := float64(s)/float64(n) + math.Sqrt(2.0*math.Log(float64(T))/float64(n))
		q := fmt.Sprintf("Um braço tem %d sucessos em %d puxadas no horizonte total %d. Calcule seu índice UCB1 $s/n + \\sqrt{2\\ln T/n}$.", s, n, T)
		ex := fmt.Sprintf("A média empírica é %d/%d = %.4f e o bônus de exploração é %.4f, dando índice %.4f.", s, n, float64(s)/float64(n), math.Sqrt(2.0*math.Log(float64(T))/float64(n)), score)
		return mkF4("gittins_ucb_index", kp, q, score, ex, map[string]int{"s": s, "n": n, "T": T}, "index")
	case 2:
		r0 := limit(1, 100)
		r1 := limit(1, 100)
		b := limit(10, 90)
		beta := float64(b) / 100.0
		avg := (float64(r0) + beta*float64(r1)) / (1.0 + beta)
		idx := math.Max(float64(r0), avg)
		q := fmt.Sprintf("Um fluxo de recompensa determinístico de dois períodos paga %d agora e %d no próximo período. Com fator de desconto %d/100, calcule o índice de Gittins $\\max(r_0, (r_0 + \\beta r_1)/(1+\\beta))$.", r0, r1, b)
		ex := fmt.Sprintf("Parar após um período dá %d; continuar dá (%d + %.2f vezes %d)/(1 + %.2f) = %.2f. O índice de Gittins é %.2f.", r0, r0, beta, r1, beta, avg, idx)
		return mkF2("gittins_two_period_index", kp, q, idx, ex, map[string]int{"r0": r0, "r1": r1, "b": b}, "index")
	default:
		T := limit(20, 1000)
		n1 := limit(1, minInt(40, T))
		n2 := limit(1, minInt(40, T))
		m1 := limit(0, 100)
		m2 := limit(0, 100)
		score1 := float64(m1) + math.Sqrt(2.0*math.Log(float64(T))/float64(n1))
		score2 := float64(m2) + math.Sqrt(2.0*math.Log(float64(T))/float64(n2))
		diff := score1 - score2
		q := fmt.Sprintf("Dois braços têm médias empíricas %d e %d com contagens de puxadas %d e %d no horizonte %d. Calcule a diferença dos escores UCB1 $m_1 + \\sqrt{2\\ln T/n_1} - (m_2 + \\sqrt{2\\ln T/n_2})$.", m1, m2, n1, n2, T)
		ex := fmt.Sprintf("O braço 1 tem índice %.4f e o braço 2 tem índice %.4f, então a diferença é %.4f.", score1, score2, diff)
		return mkF4("gittins_ucb_difference", kp, q, diff, ex, map[string]int{"m1": m1, "m2": m2, "n1": n1, "n2": n2, "T": T}, "index")
	}
}

func genApproximateDP(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(2, 8)
		k := limit(2, 15)
		ctx := pickStr([]string{"grade de agregação de estados", "tabela de programação dinâmica", "grade de características", "modelo de alocação de recursos", "espaço de estados de roteamento", "modelo de controle de estoque", "modelo de despacho de energia", "modelo de controle de rede", "espaço de estados de escalonamento", "modelo de resposta de marketing"})
		states := powInt(m, k)
		q := fmt.Sprintf("Um modelo de programação dinâmica aproximada discretiza um %s com %d variáveis de estado, cada uma assumindo %d valores possíveis. Quantos estados conjuntos a tabela completa contém?", ctx, k, m)
		ex := fmt.Sprintf("Cada uma das %d variáveis de estado tem %d escolhas, então o espaço de estados completo tem %d^%d = %d estados.", k, m, m, k, states)
		return mkInt("adp_state_space_size", kp, q, states, ex, map[string]int{"m": m, "k": k}, "states")
	case 2:
		n := limit(2, 20)
		d := limit(2, 6)
		ctx := pickStr([]string{"aproximação de função de valor", "modelo de superfície de resposta", "aproximação de política", "modelo de valor de recurso", "modelo de custo-para-ir", "dicionário de características", "política substituta", "expansão de base"})
		basis := chooseInt(n+d, d)
		q := fmt.Sprintf("Uma %s de programação dinâmica aproximada usa todos os monômios em %d variáveis de estado de grau total no máximo %d. Quantas funções de base existem?", ctx, n, d)
		ex := fmt.Sprintf("O número de monômios de grau no máximo %d em %d variáveis é C(%d + %d, %d) = %d.", d, n, n, d, d, basis)
		return mkInt("adp_polynomial_basis_count", kp, q, basis, ex, map[string]int{"n": n, "d": d}, "funções de base")
	default:
		s := limit(5, 50)
		M := limit(4, 100)
		se := float64(s) / math.Sqrt(float64(M))
		q := fmt.Sprintf("Uma estimativa de valor aproximada calcula a média de %d amostras de Monte Carlo independentes cujo desvio padrão amostral é %d. Calcule o erro padrão $s/\\sqrt{M}$.", M, s)
		ex := fmt.Sprintf("O erro padrão é %d / sqrt(%d) = %.3f.", s, M, se)
		return mkF3("adp_monte_carlo_standard_error", kp, q, se, ex, map[string]int{"s": s, "M": M}, "value")
	}
}
