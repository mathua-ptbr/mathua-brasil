package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func reliabilitySimConcepts() []orGen {
	return []orGen{
		{id: "or.rel.coherent_systems", label: "Sistemas de confiabilidade coerentes e funções de estrutura", gen: genCoherentSystems},
		{id: "or.rel.k_out_of_n", label: "Confiabilidade de sistemas em série, em paralelo e k-de-n", gen: genKOutOfN},
		{id: "or.rel.birnbaum_importance", label: "Importância de Birnbaum e análise de árvore de falhas", gen: genBirnbaum},
		{id: "or.rel.renewal_reward", label: "Teorema da renovação-recompensa e substituição por idade", gen: genRenewalReward},
		{id: "or.rel.block_maintenance", label: "Políticas de substituição em bloco e inspeção", gen: genBlockMaintenance},
		{id: "or.rel.des_architecture", label: "Simulação de eventos discretos e agendamento por calendário de eventos", gen: genDESArchitecture},
		{id: "or.rel.inverse_transform", label: "Amostragem por transformação inversa e por aceitação-rejeição", gen: genInverseTransform},
		{id: "or.rel.crn_antithetic", label: "Números aleatórios comuns e variáveis antitéticas", gen: genCRNAntithetic},
		{id: "or.rel.control_stratified", label: "Variáveis de controle e amostragem estratificada em simulação", gen: genControlStratified},
		{id: "or.rel.steady_state_sim", label: "Viés de aquecimento, médias em lotes e intervalos de confiança de saída", gen: genSteadyStateSim},
	}
}

func genCoherentSystems(kp int) generator.Problem {
	switch kp {
	case 1:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		rel := float64(p1*p2*p3) / 10000.0
		q := fmt.Sprintf("Um sistema em série tem três componentes independentes com confiabilidades %d, %d e %d por cento. Qual é a confiabilidade do sistema em por cento?", p1, p2, p3)
		ex := fmt.Sprintf("Um sistema em série funciona apenas se todos os componentes funcionarem, então a confiabilidade é $(%d/100)(%d/100)(%d/100)\\times 100 = %.2f$ por cento.", p1, p2, p3, rel)
		return mkF2("coherent_series_three", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	case 2:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		rel := 100.0 - float64((100-p1)*(100-p2)*(100-p3))/10000.0
		q := fmt.Sprintf("Um sistema em paralelo tem três componentes independentes com confiabilidades %d, %d e %d por cento. Qual é a confiabilidade do sistema em por cento?", p1, p2, p3)
		ex := fmt.Sprintf("O sistema falha apenas se todos os três componentes falharem: $100 - (1 - %d/100)(1 - %d/100)(1 - %d/100)\\times 100 = %.2f$ por cento.", p1, p2, p3, rel)
		return mkF2("coherent_parallel_three", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	default:
		p1 := limit(1, 99)
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		r1 := float64(p1) / 100.0
		r2 := float64(p2) / 100.0
		r3 := float64(p3) / 100.0
		rel := 100.0 * (1.0 - (1.0-r1*r2)*(1.0-r3))
		q := fmt.Sprintf("Um sistema coerente tem dois ramos em paralelo. O primeiro ramo consiste em componentes com confiabilidades %d e %d por cento em série; o segundo ramo é um único componente com confiabilidade %d por cento. Supondo independência, calcule a confiabilidade do sistema em por cento.", p1, p2, p3)
		ex := fmt.Sprintf("A confiabilidade do ramo 1 é $%d/100 \\times %d/100 = %.4f$. Combinando-a em paralelo com o ramo 2, obtém-se $1 - (1 - %.4f)(1 - %.2f) = %.4f$ ou %.2f por cento.", p1, p2, r1*r2, r1*r2, r3, 1.0-(1.0-r1*r2)*(1.0-r3), rel)
		return mkF2("coherent_series_parallel", kp, q, rel, ex, map[string]int{"p1": p1, "p2": p2, "p3": p3}, "percent")
	}
}

func genKOutOfN(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 8)
		k := limit(1, n)
		p := limit(10, 90)
		pf := float64(p) / 100.0
		rel := 0.0
		for i := k; i <= n; i++ {
			rel += float64(chooseInt(n, i)) * math.Pow(pf, float64(i)) * math.Pow(1.0-pf, float64(n-i))
		}
		q := fmt.Sprintf("Um sistema %d-de-%d consiste em %d componentes idênticos e independentes, cada um funcionando com probabilidade %d por cento. Calcule a probabilidade de o sistema funcionar.", k, n, n, p)
		ex := fmt.Sprintf("O sistema funciona se pelo menos %d dos %d componentes independentes tiverem sucesso. Somando as probabilidades binomiais $\\sum_{i=%d}^{%d} C(%d,i)(%.2f)^i(%.2f)^{%d-i}$ obtém-se %.4f.", k, n, k, n, n, pf, 1.0-pf, n, rel)
		return mkF4("kon_reliability_binomial", kp, q, rel, ex, map[string]int{"n": n, "k": k, "p": p}, "probability")
	case 2:
		n := limit(2, 100)
		p := limit(1, 99)
		expected := float64(n*p) / 100.0
		q := fmt.Sprintf("Um sistema contém %d componentes independentes, cada um funcionando com probabilidade %d por cento. Calcule o número esperado de componentes em funcionamento.", n, p)
		ex := fmt.Sprintf("Pela linearidade da esperança, o número esperado é $%d \\times %d/100 = %.2f$ componentes.", n, p, expected)
		return mkF2("kon_expected_working", kp, q, expected, ex, map[string]int{"n": n, "p": p}, "components")
	default:
		n := limit(3, 100)
		k := limit(1, n)
		failures := n - k
		q := fmt.Sprintf("Um sistema k-de-n tem %d componentes e exige que pelo menos %d deles funcionem. Quantos componentes podem falhar enquanto o sistema ainda opera?", n, k)
		ex := fmt.Sprintf("A sobrevivência exige pelo menos %d componentes em funcionamento, então no máximo %d - %d = %d componentes podem falhar.", k, n, k, failures)
		return mkInt("kon_failure_tolerance", kp, q, failures, ex, map[string]int{"n": n, "k": k}, "components")
	}
}

func genBirnbaum(kp int) generator.Problem {
	switch kp {
	case 1:
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		imp := float64(p2*p3) / 10000.0
		q := fmt.Sprintf("Em um sistema em série de três componentes, os outros dois componentes têm confiabilidades %d e %d por cento. Calcule a importância de Birnbaum do componente restante.", p2, p3)
		ex := fmt.Sprintf("Para um sistema em série, a importância de Birnbaum de um componente é igual ao produto das confiabilidades dos outros componentes: $(%d/100)(%d/100) = %.4f$.", p2, p3, imp)
		return mkF4("birnbaum_series_importance", kp, q, imp, ex, map[string]int{"p2": p2, "p3": p3}, "probability")
	case 2:
		p2 := limit(1, 99)
		p3 := limit(1, 99)
		imp := float64((100-p2)*(100-p3)) / 10000.0
		q := fmt.Sprintf("Em um sistema em paralelo de três componentes, os outros dois componentes têm confiabilidades %d e %d por cento. Calcule a importância de Birnbaum do componente restante.", p2, p3)
		ex := fmt.Sprintf("Para um sistema em paralelo, a importância de Birnbaum de um componente é o produto das probabilidades de falha dos outros componentes: $((100-%d)/100)((100-%d)/100) = %.4f$.", p2, p3, imp)
		return mkF4("birnbaum_parallel_importance", kp, q, imp, ex, map[string]int{"p2": p2, "p3": p3}, "probability")
	default:
		p := limit(5, 95)
		ctx := pickStr([]string{"bloco de redundância em árvore de falhas", "subsistema de votação", "controlador modular triplo", "trio redundante de sensores", "bloco de lógica de maioria", "grupo de intertravamento de segurança"})
		pf := float64(p) / 100.0
		imp := 6.0 * pf * (1.0 - pf)
		q := fmt.Sprintf("Um %s é um sistema coerente 2-de-3 no qual cada componente funciona com probabilidade de %d por cento. Calcule a importância de Birnbaum de um componente, $\\partial R/\\partial p_i = 6p(1-p)$.", ctx, p)
		ex := fmt.Sprintf("A confiabilidade é $R(p) = 3p^2 - 2p^3$, cuja derivada é $6p(1-p)$. Com p = %.2f, isso é $6 \\times %.2f \\times %.2f = %.4f$.", pf, pf, 1.0-pf, imp)
		return mkF4("birnbaum_voting_importance", kp, q, imp, ex, map[string]int{"p": p}, "probability")
	}
}

func genRenewalReward(kp int) generator.Problem {
	switch kp {
	case 1:
		R := limit(10, 500)
		L := limit(1, 50)
		ctx := pickStr([]string{"ciclo de revisão de máquina", "ciclo de renovação de equipamento", "ciclo de contrato de serviço", "ciclo de substituição de veículo", "ciclo de manutenção de bomba", "ciclo de renovação de frota"})
		rate := float64(R) / float64(L)
		q := fmt.Sprintf("Um %s se repete de forma independente, gerando recompensa %d a cada renovação e durando %d períodos em média. Pelo teorema da recompensa de renovação, calcule a recompensa média de longo prazo por período.", ctx, R, L)
		ex := fmt.Sprintf("O teorema da recompensa de renovação dá $R/L = %d/%d = %.2f$ por período.", R, L, rate)
		return mkF2("renewal_reward_rate", kp, q, rate, ex, map[string]int{"R": R, "L": L}, "recompensa por período")
	case 2:
		qSurv := limit(20, 95)
		T := limit(1, 8)
		cp := limit(10, 80)
		cf := limit(100, 800)
		qf := float64(qSurv) / 100.0
		qT := math.Pow(qf, float64(T))
		expCost := float64(cf)*(1.0-qT) + float64(cp)*qT
		expLen := (1.0 - qT) / (1.0 - qf)
		rate := expCost / expLen
		q := fmt.Sprintf("Uma política de substituição por idade substitui uma unidade na idade de %d períodos ou em caso de falha. A cada período ela sobrevive com probabilidade de %d por cento, independentemente da idade. A substituição preventiva custa %d e a substituição por falha custa %d. Calcule o custo médio de substituição de longo prazo por período.", T, qSurv, cp, cf)
		ex := fmt.Sprintf("A sobrevivência ao longo de %d períodos tem probabilidade $%.2f^{%d} = %.4f$. O custo esperado por ciclo é $%d(1-%.4f) + %d(%.4f) = %.2f$ e o comprimento esperado do ciclo é $(1-%.4f)/(1-%.2f) = %.4f$. A taxa de custo é %.2f.", T, qf, T, qT, cf, qT, cp, qT, expCost, qT, qf, expLen, rate)
		return mkF2("renewal_age_replacement_rate", kp, q, rate, ex, map[string]int{"q": qSurv, "T": T, "cp": cp, "cf": cf}, "custo por período")
	default:
		t := limit(20, 200)
		L := limit(2, minInt(30, t))
		R := limit(5, 100)
		rewards := (t / L) * R
		q := fmt.Sprintf("Uma recompensa de renovação de %d é coletada a cada ciclo determinístico de comprimento %d períodos. Começando no tempo zero, qual recompensa acumulada foi coletada até o tempo %d?", R, L, t)
		ex := fmt.Sprintf("Há floor(%d/%d) = %d ciclos completos até o tempo %d, cada um gerando %d, para um total de %d.", t, L, t/L, t, R, rewards)
		return mkInt("renewal_cumulative_reward", kp, q, rewards, ex, map[string]int{"t": t, "L": L, "R": R}, "reward")
	}
}

func genBlockMaintenance(kp int) generator.Problem {
	switch kp {
	case 1:
		cp := limit(20, 200)
		cf := limit(50, 500)
		f := limit(1, 5)
		T := limit(5, 30)
		rate := (float64(cp) + float64(cf*f)) / float64(T)
		q := fmt.Sprintf("Uma política de substituição em bloco substitui todos os itens a cada %d períodos. Cada substituição em bloco custa %d e %d falhas esperadas ocorrem durante um bloco ao custo de %d cada. Calcule o custo médio de longo prazo por período.", T, cp, f, cf)
		ex := fmt.Sprintf("O custo esperado por bloco é %d + %d vezes %d = %d, então a taxa de custo é %d/%d = %.2f por período.", cp, cf, f, cp+cf*f, cp+cf*f, T, rate)
		return mkF2("block_replacement_cost_rate", kp, q, rate, ex, map[string]int{"cp": cp, "cf": cf, "f": f, "T": T}, "custo por período")
	case 2:
		H := limit(20, 200)
		T := limit(5, 30)
		ci := limit(10, 200)
		count := H / T
		total := count * ci
		q := fmt.Sprintf("Uma política de inspeção verifica o equipamento nos tempos %d, %d e assim por diante até o horizonte %d. Cada inspeção custa %d. Qual é o custo total de inspeção ao longo do horizonte?", T, 2*T, H, ci)
		ex := fmt.Sprintf("O número de inspeções programadas é floor(%d/%d) = %d, então o custo total é %d vezes %d = %d.", H, T, count, count, ci, total)
		return mkInt("inspection_total_cost", kp, q, total, ex, map[string]int{"H": H, "T": T, "ci": ci}, "cost")
	default:
		H := limit(20, 200)
		T := limit(5, 30)
		cp := limit(20, 300)
		count := H / T
		total := count * cp
		q := fmt.Sprintf("Um cronograma de substituição em bloco realiza uma substituição preventiva a cada %d períodos ao longo de um horizonte de %d períodos. Cada substituição preventiva custa %d. Qual é o custo total de substituição preventiva ao longo do horizonte?", T, H, cp)
		ex := fmt.Sprintf("Há floor(%d/%d) = %d substituições preventivas, custando %d cada, para um custo total de %d.", H, T, count, cp, total)
		return mkInt("block_preventive_total_cost", kp, q, total, ex, map[string]int{"H": H, "T": T, "cp": cp}, "cost")
	}
}

func genDESArchitecture(kp int) generator.Problem {
	switch kp {
	case 1:
		T := limit(10, 1000)
		d := limit(1, minInt(20, T))
		arrivals := T / d
		q := fmt.Sprintf("Uma simulação de eventos discretos agenda chegadas a cada %d unidades de tempo, começando com a primeira chegada no tempo %d. Quantas chegadas ocorrem em tempos que não excedem o tempo de simulação %d?", d, d, T)
		ex := fmt.Sprintf("As chegadas ocorrem nos tempos %d, %d, %d e assim por diante. A contagem que não excede %d é floor(%d/%d) = %d.", d, 2*d, 3*d, T, T, d, arrivals)
		return mkInt("des_deterministic_arrivals", kp, q, arrivals, ex, map[string]int{"T": T, "d": d}, "arrivals")
	case 2:
		r1 := limit(1, 50)
		r2 := limit(1, 50)
		H := limit(1, 20)
		events := (r1 + r2) * H
		q := fmt.Sprintf("Um modelo de eventos discretos combina dois fluxos de eventos de Poisson independentes com taxas de %d e %d eventos por hora ao longo de um horizonte de %d horas. Qual é o número total esperado de eventos?", r1, r2, H)
		ex := fmt.Sprintf("O fluxo combinado tem taxa de %d + %d = %d eventos por hora, então ao longo de %d horas a contagem esperada é %d.", r1, r2, r1+r2, H, events)
		return mkInt("des_merged_event_count", kp, q, events, ex, map[string]int{"r1": r1, "r2": r2, "H": H}, "events")
	default:
		a1 := limit(0, 30)
		a2 := a1 + limit(0, 30)
		s := limit(1, 20)
		start2 := maxInt(a2, a1+s)
		finish2 := start2 + s
		q := fmt.Sprintf("Um modelo de eventos discretos de servidor único atende clientes por ordem de chegada. O cliente 1 chega no tempo %d, o cliente 2 chega no tempo %d e cada um requer %d unidades de tempo de serviço. Em que momento o cliente 2 conclui o serviço?", a1, a2, s)
		ex := fmt.Sprintf("O cliente 1 termina em %d + %d = %d. O cliente 2 começa em max(%d, %d) = %d e termina em %d + %d = %d.", a1, s, a1+s, a2, a1+s, start2, start2, s, finish2)
		return mkInt("des_fcfs_completion_time", kp, q, finish2, ex, map[string]int{"a1": a1, "a2": a2, "s": s}, "unidades de tempo")
	}
}

func genInverseTransform(kp int) generator.Problem {
	switch kp {
	case 1:
		u := limit(1, 99)
		lam := limit(1, 20)
		ctx := pickStr([]string{"tempo entre chegadas", "tempo de serviço", "tempo até a falha", "tempo de reparo", "atraso da demanda no prazo de entrega", "tempo de vida do componente"})
		x := -math.Log(float64(u)/100.0) / float64(lam)
		q := fmt.Sprintf("A amostragem por transformação inversa sorteia uma variável uniforme $U = %d/100$ para gerar uma %s exponencial com taxa %d. Calcule a amostra $X = -\\ln(U)/\\lambda$.", u, ctx, lam)
		ex := fmt.Sprintf("A transformação fornece $-\\ln(%d/100)/%d = %.4f$.", u, lam, x)
		return mkF4("invtransform_exponential", kp, q, x, ex, map[string]int{"u": u, "lam": lam}, "time")
	case 2:
		u := limit(1, 99)
		n := limit(2, 100)
		ctx := pickStr([]string{"demanda discreta", "tamanho do lote", "quantidade do pedido", "contagem de sinistros"})
		x := int(math.Ceil(float64(u) * float64(n) / 100.0))
		q := fmt.Sprintf("A amostragem por transformação inversa mapeia $U = %d/100$ para uma %s uniforme nos inteiros de 1 a %d usando $X = \\lceil U n \\rceil$. Qual valor inteiro é gerado?", u, ctx, n)
		ex := fmt.Sprintf("O produto é %.2f, cujo teto é %d.", float64(u)*float64(n)/100.0, x)
		return mkInt("invtransform_discrete_uniform", kp, q, x, ex, map[string]int{"u": u, "n": n}, "integer")
	default:
		p := limit(5, 95)
		r := limit(1, 20)
		ctx := pickStr([]string{"região alvo", "faixa de aceitação", "envelope de proposta", "amostrador por rejeição"})
		proposals := 100.0 * float64(r) / float64(p)
		q := fmt.Sprintf("Um amostrador por aceitação-rejeição aceita cada proposta de forma independente com probabilidade de %d por cento e usa uma %s que para após %d aceitações. Qual é o número esperado de propostas necessárias?", p, ctx, r)
		ex := fmt.Sprintf("Cada proposta tem sucesso com probabilidade %d/100, então a contagem esperada para %d sucessos é $%d/(%d/100) = %.2f$.", p, r, r, p, proposals)
		return mkF2("invtransform_expected_proposals", kp, q, proposals, ex, map[string]int{"p": p, "r": r}, "proposals")
	}
}

func genCRNAntithetic(kp int) generator.Problem {
	switch kp {
	case 1:
		v := limit(1, 100)
		m := limit(10, 90)
		rho := -float64(m) / 100.0
		variance := float64(v) * (1.0 + rho) / 2.0
		q := fmt.Sprintf("Um par antitético calcula a média de dois resultados que têm variância %d e correlação -%d/100. Calcule a variância da média do par $(X_1+X_2)/2$.", v, m)
		ex := fmt.Sprintf("Para a média de dois resultados correlacionados, $\\mathrm{Var}((X_1+X_2)/2) = (2v + 2v\\rho)/4 = v(1+\\rho)/2 = %d \\times (1 - %d/100)/2 = %.4f$.", v, m, variance)
		return mkF4("crn_antithetic_pair_variance", kp, q, variance, ex, map[string]int{"v": v, "m": m}, "variance")
	case 2:
		v := limit(1, 100)
		r := limit(10, 95)
		variance := 2.0 * float64(v) * (1.0 - float64(r)/100.0)
		q := fmt.Sprintf("Duas variáveis de resposta têm variância %d cada e são amostradas com números aleatórios comuns, de modo que sua correlação é %d/100. Calcule a variância da diferença $X-Y$.", v, r)
		ex := fmt.Sprintf("$\\mathrm{Var}(X-Y) = 2v(1-\\rho) = 2 \\times %d \\times (1 - %d/100) = %.4f$. Números aleatórios comuns com correlação positiva reduzem a variância da diferença em relação à amostragem independente.", v, r, variance)
		return mkF4("crn_difference_variance", kp, q, variance, ex, map[string]int{"v": v, "r": r}, "variance")
	default:
		v := limit(1, 100)
		m := limit(10, 90)
		N := limit(5, 100)
		se := math.Sqrt(float64(v) * (1.0 - float64(m)/100.0) / (2.0 * float64(N)))
		q := fmt.Sprintf("Uma simulação forma %d pares antitéticos independentes. Cada resultado tem variância %d e a correlação do par é -%d/100. Calcule o erro padrão da média amostral antitética.", N, v, m)
		ex := fmt.Sprintf("Cada média de par tem variância $v(1+\\rho)/2 = %d(1-%d/100)/2 = %.4f$. A média de %d pares fornece variância %.4f e erro padrão %.4f.", v, m, float64(v)*(1.0-float64(m)/100.0)/2.0, N, float64(v)*(1.0-float64(m)/100.0)/(2.0*float64(N)), se)
		return mkF4("crn_antithetic_standard_error", kp, q, se, ex, map[string]int{"v": v, "m": m, "N": N}, "erro padrão")
	}
}

func genControlStratified(kp int) generator.Problem {
	switch kp {
	case 1:
		Ybar := limit(10, 200)
		b := limit(10, 120)
		muX := limit(1, 100)
		Xbar := limit(1, 100)
		adj := float64(Ybar) + float64(b)/100.0*(float64(muX)-float64(Xbar))
		q := fmt.Sprintf("Um estimador por variável de controle tem média amostral bruta %d para a resposta, média de controle %d e expectativa de controle conhecida %d. Usando coeficiente %d/100, calcule a estimativa ajustada $\\bar Y + \\beta(\\mu_X - \\bar X)$.", Ybar, Xbar, muX, b)
		ex := fmt.Sprintf("O ajuste é $(%d/100)(%d - %d) = %.2f$, fornecendo estimativa ajustada %d + %.2f = %.2f.", b, muX, Xbar, float64(b)/100.0*(float64(muX)-float64(Xbar)), Ybar, float64(b)/100.0*(float64(muX)-float64(Xbar)), adj)
		return mkF2("control_variate_adjusted_mean", kp, q, adj, ex, map[string]int{"Ybar": Ybar, "b": b, "muX": muX, "Xbar": Xbar}, "response")
	case 2:
		v := limit(10, 200)
		r := limit(10, 95)
		resVar := float64(v) * (1.0 - math.Pow(float64(r)/100.0, 2))
		q := fmt.Sprintf("Uma resposta tem variância %d e se correlaciona com uma variável de controle no nível %d/100. Usando o coeficiente ótimo exato, calcule a variância residual $v(1-\\rho^2)$.", v, r)
		ex := fmt.Sprintf("A variância residual é $%d \\times (1 - (%.2f)^2) = %.2f$.", v, float64(r)/100.0, resVar)
		return mkF2("control_variate_residual_variance", kp, q, resVar, ex, map[string]int{"v": v, "r": r}, "variance")
	default:
		v := limit(10, 200)
		K := limit(2, 20)
		ni := limit(2, 50)
		se := math.Sqrt(float64(v) / (float64(K) * float64(ni)))
		q := fmt.Sprintf("Um estimador estratificado divide uma população em %d estratos de igual probabilidade e retira %d amostras por estrato. Dentro de cada estrato a variância é %d. Calcule o erro padrão da média estratificada.", K, ni, v)
		ex := fmt.Sprintf("A variância da média estratificada é $v/(K n_i) = %d/(%d \\times %d) = %.4f$, então o erro padrão é %.4f.", v, K, ni, float64(v)/(float64(K)*float64(ni)), se)
		return mkF4("stratified_standard_error", kp, q, se, ex, map[string]int{"v": v, "K": K, "ni": ni}, "erro padrão")
	}
}

func genSteadyStateSim(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 100)
		b := limit(4, 50)
		ctx := pickStr([]string{"execução de médias em lote", "análise de saída em regime estacionário", "simulação de filas", "simulação de estoque", "banco de testes de confiabilidade", "modelo de linha de produção"})
		se := float64(s) / math.Sqrt(float64(b))
		q := fmt.Sprintf("Uma %s forma %d médias em lote cujo desvio padrão amostral é %d. Calcule o erro padrão das médias em lote $s/\\sqrt{b}$ da média geral.", ctx, b, s)
		ex := fmt.Sprintf("O erro padrão é %d / sqrt(%d) = %.4f.", s, b, se)
		return mkF4("steady_batch_means_se", kp, q, se, ex, map[string]int{"s": s, "b": b}, "mean")
	case 2:
		s := limit(1, 100)
		b := limit(4, 50)
		ctx := pickStr([]string{"estimativa de fila em estado estacionário", "média de saída do aquecimento", "estimativa por médias de lotes", "estimativa de vazão da simulação", "estimativa de estoque médio"})
		half := 1.96 * float64(s) / math.Sqrt(float64(b))
		q := fmt.Sprintf("Um %s usa %d lotes com desvio padrão das médias de lotes %d. Calcule a semi-largura $1.96 s/\\sqrt{b}$ do intervalo de confiança aproximado de 95 por cento para a média em estado estacionário.", ctx, b, s)
		ex := fmt.Sprintf("A semi-largura é $1.96 \\times %d / \\sqrt{%d} = %.3f$.", s, b, half)
		return mkF3("steady_confidence_halfwidth", kp, q, half, ex, map[string]int{"s": s, "b": b}, "mean")
	default:
		B := limit(10, 200)
		rho := limit(30, 90)
		w := limit(1, 5)
		remaining := float64(B) * math.Pow(float64(rho)/100.0, float64(w))
		q := fmt.Sprintf("Uma simulação começa com viés transitório inicial %d. Cada período de aquecimento reduz o viés restante por um fator %d/100. Qual viés permanece após %d períodos de aquecimento?", B, rho, w)
		ex := fmt.Sprintf("O decaimento geométrico deixa $%d \\times (%.2f)^{%d} = %.4f$.", B, float64(rho)/100.0, w, remaining)
		return mkF4("steady_warmup_bias_decay", kp, q, remaining, ex, map[string]int{"B": B, "rho": rho, "w": w}, "bias")
	}
}
