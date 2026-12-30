package operationsresearch

import (
	"fmt"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func networkFlowConcepts() []orGen {
	return []orGen{
		{id: "or.net.min_cost_flow", label: "Fluxo em redes de custo mínimo e unimodularidade total", gen: genMinCostFlow},
		{id: "or.net.network_simplex", label: "Bases de árvore geradora e simplex de rede", gen: genNetworkSimplex},
		{id: "or.net.transportation_assign", label: "Problemas de transporte e designação", gen: genTransportationAssign},
		{id: "or.net.multicommodity", label: "Fluxo multicommodity e relaxações de PL", gen: genMulticommodity},
		{id: "or.net.cpm_scheduling", label: "Método do caminho crítico e folga de atividades", gen: genCPMScheduling},
		{id: "or.net.pert_uncertainty", label: "Programação estocástica de projetos PERT", gen: genPERTUncertainty},
		{id: "or.net.time_cost_crashing", label: "Compressão de projetos e tradeoffs de tempo-custo", gen: genTimeCostCrashing},
		{id: "or.net.facility_location", label: "Localização de instalações sem e com capacidade", gen: genFacilityLocation},
		{id: "or.net.tsp_vrp", label: "Formulações do caixeiro viajante e de roteamento de veículos", gen: genTSPVRP},
		{id: "or.net.steiner_network_design", label: "Projeto de rede com custo fixo e desigualdades de corte", gen: genSteinerDesign},
	}
}

func genMinCostFlow(kp int) generator.Problem {
	switch kp {
	case 1:
		cA := limit(1, 20)
		cB := cA + limit(1, 20)
		uA := limit(5, 30)
		uB := limit(5, 30)
		F := limit(1, uA+uB)
		cost := 0
		if F <= uA {
			cost = cA * F
		} else {
			cost = cA*uA + cB*(F-uA)
		}
		q := fmt.Sprintf("Uma instância de fluxo de custo mínimo deve enviar $F = %d$ unidades da origem ao destino por dois arcos paralelos. O arco A tem capacidade %d e custo unitário %d, enquanto o arco B tem capacidade %d e custo unitário %d. Qual é o custo total mínimo de roteamento?", F, uA, cA, uB, cB)
		ex := fmt.Sprintf("O arco A é mais barato (%d < %d), então preencha-o primeiro. Enviar %d unidades custa %d vezes %d mais %d vezes %d = %d quando o arco A se esgota e %d quando todas as unidades cabem no arco A.", cA, cB, F, cA, minInt(F, uA), cB, maxInt(F-uA, 0), cost, cost)
		return mkInt("mcf_parallel_arc_cost", kp, q, cost, ex, map[string]int{"F": F, "uA": uA, "cA": cA, "uB": uB, "cB": cB}, "cost")
	case 2:
		c := limit(1, 60)
		piU := limit(-20, 20)
		piV := limit(-20, 20)
		rc := c + piU - piV
		q := fmt.Sprintf("No método simplex de rede, um arco do nó $u$ ao nó $v$ tem custo unitário %d. Os potenciais atuais dos nós são $\\pi_u = %d$ e $\\pi_v = %d$. Calcule o custo reduzido $c_{uv} + \\pi_u - \\pi_v$ desse arco.", c, piU, piV)
		ex := fmt.Sprintf("Substitua os dados: %d + (%d) - (%d) = %d. Um custo reduzido negativo tornaria o arco um candidato promissor para entrar na base.", c, piU, piV, rc)
		return mkInt("mcf_reduced_cost", kp, q, rc, ex, map[string]int{"c": c, "piU": piU, "piV": piV}, "custo reduzido")
	default:
		outflow := limit(5, 50)
		demand := limit(5, 40)
		inflow := limit(1, outflow+demand-1)
		supply := outflow + demand - inflow
		q := fmt.Sprintf("Em um nó de transbordo de uma rede de fluxo de custo mínimo, o fluxo atual entra com %d unidades, sai com %d unidades e satisfaz a demanda local %d. Usando o balanço de conservação de fluxo, quantas unidades externas devem ser fornecidas ao nó?", inflow, outflow, demand)
		ex := fmt.Sprintf("A conservação exige entrada + fornecimento externo = saída + demanda, então o fornecimento externo é %d + %d - %d = %d. Fornecimentos e demandas inteiros mantêm a matriz de restrições nó-arco integral sob unimodularidade total.", outflow, demand, inflow, supply)
		return mkInt("mcf_node_supply", kp, q, supply, ex, map[string]int{"inflow": inflow, "outflow": outflow, "demand": demand}, "units")
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func genNetworkSimplex(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 20)
		extra := limit(1, 15)
		m := n - 1 + extra
		k := limit(0, extra)
		nonbasic := m - (n - 1) - k
		q := fmt.Sprintf("Uma rede conexa tem %d nós e %d arcos. Uma base de árvore geradora do simplex de rede tem %d arcos da árvore e %d dos arcos não básicos estão atualmente fixados em seus limites superiores. Quantos arcos não básicos permanecem em seus limites inferiores?", n, m, n-1, k)
		ex := fmt.Sprintf("Uma árvore geradora em %d nós usa %d arcos, deixando %d - %d = %d arcos não básicos. Desses, %d estão nos limites superiores, então %d - %d = %d permanecem nos limites inferiores.", n, n-1, m, n-1, m-(n-1), k, m-(n-1), k, nonbasic)
		return mkInt("nsimplex_nonbasic_lower", kp, q, nonbasic, ex, map[string]int{"n": n, "m": m, "k": k}, "arcs")
	case 2:
		cEnter := limit(2, 50)
		cLeave := limit(1, 40)
		theta := limit(1, 20)
		delta := theta * (cEnter - cLeave)
		q := fmt.Sprintf("Um pivô do simplex de rede empurra %d unidades de fluxo ao longo de um ciclo fundamental. O arco que entra tem custo unitário %d e o reverso do arco que sai tem custo unitário %d. Calcule a variação no custo objetivo total após o pivô.", theta, cEnter, cLeave)
		ex := fmt.Sprintf("Cada unidade deslocada no ciclo altera o custo em %d - %d = %d, então a variação total é %d vezes %d = %d. Um valor negativo é um pivô promissor.", cEnter, cLeave, cEnter-cLeave, theta, cEnter-cLeave, delta)
		return mkInt("nsimplex_pivot_delta", kp, q, delta, ex, map[string]int{"theta": theta, "cEnter": cEnter, "cLeave": cLeave}, "cost")
	default:
		F := limit(1, 20)
		c1 := limit(1, 30)
		c2 := limit(1, 30)
		c3 := limit(1, 30)
		cost := F * (c1 + c2 + c3)
		q := fmt.Sprintf("Em uma base de árvore geradora, o caminho único na árvore da origem ao destino percorre três arcos com custos unitários %d, %d e %d. O caminho transporta %d unidades de fluxo. Qual é o custo total desse fluxo no caminho?", c1, c2, c3, F)
		ex := fmt.Sprintf("O custo unitário do caminho é %d + %d + %d = %d e multiplicar pelo fluxo %d dá %d.", c1, c2, c3, c1+c2+c3, F, cost)
		return mkInt("nsimplex_tree_path_cost", kp, q, cost, ex, map[string]int{"F": F, "c1": c1, "c2": c2, "c3": c3}, "cost")
	}
}

func genTransportationAssign(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(2, 60)
		n := limit(2, 60)
		basic := m + n - 1
		q := fmt.Sprintf("Um problema de transporte balanceado tem %d fontes de oferta e %d destinos de demanda. Quantas células básicas tem uma solução básica viável não degenerada no quadro de transporte?", m, n)
		ex := fmt.Sprintf("Uma base de transporte abrange as %d + %d linhas e colunas de nós, então tem %d + %d - 1 = %d células básicas.", m, n, m, n, basic)
		return mkInt("transport_basic_cells", kp, q, basic, ex, map[string]int{"m": m, "n": n}, "cells")
	case 2:
		n := limit(6, 45)
		k := limit(2, 5)
		assign := 1
		for i := 0; i < k; i++ {
			assign *= n - i
		}
		noun := pickStr([]string{"workers", "inspectors", "crews", "analysts", "technicians"})
		task := pickStr([]string{"jobs", "sites", "projects", "machines", "routes"})
		q := fmt.Sprintf("Um modelo de designação deve colocar %d %s distintos em %d %s distintos, com no máximo um item designado a cada posição. Quantas designações injetoras são possíveis?", k, noun, n, task)
		ex := fmt.Sprintf("O primeiro item tem %d escolhas e o segundo tem %d. Continuando por %d fatores, obtém-se o fatorial decrescente %d vezes %d e assim por diante = %d.", n, n-1, k, n, n-1, assign)
		return mkInt("assign_injections", kp, q, assign, ex, map[string]int{"n": n, "k": k}, "assignments")
	default:
		s1 := limit(5, 50)
		s2 := limit(5, 50)
		d := limit(5, s1+s2-1)
		dummy := s1 + s2 - d
		q := fmt.Sprintf("Um problema de transporte tem duas fontes com ofertas %d e %d e demanda total dos destinos %d. Para balancear o quadro, quanta demanda um destino fictício deve absorver?", s1, s2, d)
		ex := fmt.Sprintf("A oferta total é %d + %d = %d, que excede a demanda %d em %d. O destino fictício recebe exatamente %d unidades.", s1, s2, s1+s2, d, dummy, dummy)
		return mkInt("transport_dummy_demand", kp, q, dummy, ex, map[string]int{"s1": s1, "s2": s2, "d": d}, "units")
	}
}

func genMulticommodity(kp int) generator.Problem {
	switch kp {
	case 1:
		d1 := limit(1, 50)
		d2 := limit(1, 50)
		C := limit(1, 120)
		best := minInt(d1+d2, C)
		q := fmt.Sprintf("Duas commodities exigem %d e %d unidades de fluxo por um arco compartilhado cuja capacidade é %d. Na relaxação linear da formulação de fluxo multicommodity, qual é o fluxo total máximo que o arco compartilhado pode transportar?", d1, d2, C)
		ex := fmt.Sprintf("A demanda total é %d + %d = %d e a capacidade compartilhada é %d, então o fluxo no arco compartilhado não pode exceder min(%d, %d) = %d.", d1, d2, d1+d2, C, d1+d2, C, best)
		return mkInt("mcf_shared_arc_cap", kp, q, best, ex, map[string]int{"d1": d1, "d2": d2, "C": C}, "units")
	case 2:
		inflow := limit(5, 50)
		supply := limit(5, 30)
		demand := limit(1, inflow+supply-1)
		outflow := inflow + supply - demand
		q := fmt.Sprintf("Para a commodity $k$ em um nó comum, o fluxo de entrada é %d unidades e o nó injeta oferta %d. Se a retirada local é %d, qual fluxo de saída mantém a conservação da commodity $k$ satisfeita?", inflow, supply, demand)
		ex := fmt.Sprintf("A conservação para a commodity $k$ dá saída = entrada + oferta - demanda = %d + %d - %d = %d.", inflow, supply, demand, outflow)
		return mkInt("mcf_commodity_balance", kp, q, outflow, ex, map[string]int{"inflow": inflow, "supply": supply, "demand": demand}, "units")
	default:
		d1 := limit(1, 40)
		d2 := limit(1, 40)
		c1 := limit(1, 30)
		c2 := limit(1, 30)
		cost := d1*c1 + d2*c2
		q := fmt.Sprintf("Uma solução de fluxo de duas commodities roteia %d unidades da commodity 1 a custo unitário %d e %d unidades da commodity 2 a custo unitário %d sem custo de acoplamento no arco compartilhado. Qual é o custo variável total?", d1, c1, d2, c2)
		ex := fmt.Sprintf("O custo variável total é aditivo entre as commodities: %d vezes %d mais %d vezes %d = %d.", d1, c1, d2, c2, cost)
		return mkInt("mcf_two_commodity_cost", kp, q, cost, ex, map[string]int{"d1": d1, "d2": d2, "c1": c1, "c2": c2}, "cost")
	}
}

func genCPMScheduling(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 40)
		b := limit(2, 40)
		c := limit(2, 40)
		d := limit(2, 40)
		proj := maxInt(a+b, c+d)
		q := fmt.Sprintf("Uma rede de projeto tem dois caminhos paralelos do início ao fim. O primeiro caminho contém atividades de durações %d e %d; o segundo contém atividades de durações %d e %d. Qual é o tempo de conclusão do projeto?", a, b, c, d)
		ex := fmt.Sprintf("Os comprimentos dos caminhos são %d + %d = %d e %d + %d = %d. O caminho crítico é o mais longo, então a duração do projeto é max(%d, %d) = %d.", a, b, a+b, c, d, c+d, a+b, c+d, proj)
		return mkInt("cpm_parallel_makespan", kp, q, proj, ex, map[string]int{"a": a, "b": b, "c": c, "d": d}, "unidades de tempo")
	case 2:
		ES := limit(0, 30)
		d := limit(2, 20)
		slack := limit(0, 15)
		LF := ES + d + slack
		q := fmt.Sprintf("Em uma rede CPM, uma atividade tem início mais cedo %d, duração %d e término mais tarde %d. Calcule sua folga total $LF - EF$.", ES, d, LF)
		ex := fmt.Sprintf("Seu término mais cedo é EF = %d + %d = %d, então a folga total é LF - EF = %d - %d = %d, coincidindo com LF - d - ES.", ES, d, ES+d, LF, ES+d, slack)
		return mkInt("cpm_activity_slack", kp, q, slack, ex, map[string]int{"ES": ES, "d": d, "LF": LF}, "unidades de tempo")
	default:
		a := limit(2, 40)
		b := limit(2, 40)
		c := limit(2, 40)
		proj := maxInt(a+b, c)
		slack := proj - c
		q := fmt.Sprintf("Um projeto tem dois caminhos paralelos: um com durações de atividades %d e %d em série, o outro uma única atividade de duração %d. Quanto o caminho de atividade única pode ser atrasado antes de alterar o tempo de conclusão do projeto?", a, b, c)
		ex := fmt.Sprintf("O caminho em série dura %d + %d = %d e a atividade única dura %d. O tempo do projeto é max(%d, %d) = %d, então a atividade única tem folga %d - %d = %d.", a, b, a+b, c, a+b, c, proj, proj, c, slack)
		return mkInt("cpm_short_path_slack", kp, q, slack, ex, map[string]int{"a": a, "b": b, "c": c}, "unidades de tempo")
	}
}

func genPERTUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 30)
		b := a + limit(2, 30)
		m := limit(a, b)
		te := (float64(a) + 4*float64(m) + float64(b)) / 6.0
		q := fmt.Sprintf("Uma atividade PERT tem tempo otimista %d, tempo mais provável %d e tempo pessimista %d. Calcule sua duração esperada $(a + 4m + b)/6$.", a, m, b)
		ex := fmt.Sprintf("A média ponderada é (%d + 4 vezes %d + %d) dividido por 6 = %.2f.", a, m, b, te)
		return mkF2("pert_expected_time", kp, q, te, ex, map[string]int{"a": a, "m": m, "b": b}, "unidades de tempo")
	case 2:
		a1 := limit(1, 30)
		b1 := a1 + limit(2, 30)
		a2 := limit(1, 30)
		b2 := a2 + limit(2, 30)
		v1 := (float64(b1-a1) / 6.0) * (float64(b1-a1) / 6.0)
		v2 := (float64(b2-a2) / 6.0) * (float64(b2-a2) / 6.0)
		v := v1 + v2
		q := fmt.Sprintf("Um caminho PERT contém duas atividades independentes com intervalos otimista e pessimista (%d, %d) e (%d, %d). Usando $((b-a)/6)^2$ para a variância de cada atividade, calcule a variância da duração do caminho.", a1, b1, a2, b2)
		ex := fmt.Sprintf("As variâncias das atividades são ((%d - %d)/6)^2 = %.4f e ((%d - %d)/6)^2 = %.4f. A independência as soma para %.4f.", b1, a1, v1, b2, a2, v2, v)
		return mkF4("pert_path_variance", kp, q, v, ex, map[string]int{"a1": a1, "b1": b1, "a2": a2, "b2": b2}, "tempo^2")
	default:
		a := limit(1, 30)
		b := a + limit(2, 30)
		m := limit(a, b)
		T := limit(1, 60)
		mean := (float64(a) + 4*float64(m) + float64(b)) / 6.0
		sd := float64(b-a) / 6.0
		z := (float64(T) - mean) / sd
		q := fmt.Sprintf("Uma atividade crítica PERT tem tempo otimista %d, tempo mais provável %d e tempo pessimista %d. Para uma duração alvo %d, calcule o escore z padronizado $(T - (a+4m+b)/6)/((b-a)/6)$.", a, m, b, T)
		ex := fmt.Sprintf("A média é (%.2f), o desvio padrão é %.2f e z = (%d - %.2f)/%.2f = %.2f.", mean, sd, T, mean, sd, z)
		return mkF2("pert_z_score", kp, q, z, ex, map[string]int{"a": a, "m": m, "b": b, "T": T}, "dimensionless")
	}
}

func genTimeCostCrashing(kp int) generator.Problem {
	switch kp {
	case 1:
		normalCost := limit(50, 500)
		c := limit(5, 50)
		x := limit(1, 10)
		total := normalCost + c*x
		q := fmt.Sprintf("Uma atividade tem custo normal %d e pode ser comprimida em %d unidades de tempo a um custo de compressão linear de %d por unidade. Qual é o custo total após comprimir nessa quantidade?", normalCost, x, c)
		ex := fmt.Sprintf("A compressão adiciona %d vezes %d = %d ao custo normal, resultando em %d + %d = %d.", c, x, c*x, normalCost, c*x, total)
		return mkInt("crash_linear_cost", kp, q, total, ex, map[string]int{"normalCost": normalCost, "c": c, "x": x}, "cost")
	case 2:
		nt := limit(5, 30)
		ct := limit(1, nt-1)
		nc := limit(20, 100)
		slope := limit(5, 50)
		cc := nc + slope*(nt-ct)
		q := fmt.Sprintf("Uma atividade tem tempo normal %d a um custo %d e tempo de compressão %d a um custo %d. Calcule sua inclinação de custo de compressão linear (custo de compressão menos custo normal) dividida por (tempo normal menos tempo de compressão).", nt, nc, ct, cc)
		ex := fmt.Sprintf("O aumento de custo é %d - %d = %d e a redução de tempo é %d - %d = %d, então a inclinação é %d / %d = %d por unidade de tempo.", cc, nc, cc-nc, nt, ct, nt-ct, cc-nc, nt-ct, slope)
		return mkInt("crash_slope", kp, q, slope, ex, map[string]int{"nt": nt, "ct": ct, "nc": nc, "cc": cc}, "custo por unidade de tempo")
	default:
		costs := []int{}
		seen := map[int]bool{}
		for len(costs) < 3 {
			v := limit(5, 60)
			if !seen[v] {
				seen[v] = true
				costs = append(costs, v)
			}
		}
		c1, c2, c3 := costs[0], costs[1], costs[2]
		a1 := limit(1, 6)
		a2 := limit(1, 6)
		a3 := limit(1, 6)
		r := limit(1, a1+a2+a3)
		type act struct{ cost, cap int }
		acts := []act{{c1, a1}, {c2, a2}, {c3, a3}}
		sort.Slice(acts, func(i, j int) bool { return acts[i].cost < acts[j].cost })
		rem := r
		total := 0
		for _, a := range acts {
			if rem == 0 {
				break
			}
			take := minInt(a.cap, rem)
			total += take * a.cost
			rem -= take
		}
		q := fmt.Sprintf("Três atividades em série podem ser comprimidas: a atividade 1 custa %d por dia e permite no máximo %d dias, a atividade 2 custa %d por dia e permite no máximo %d dias e a atividade 3 custa %d por dia e permite no máximo %d dias. Qual é o custo mínimo para encurtar o projeto em %d dias?", c1, a1, c2, a2, c3, a3, r)
		ex := fmt.Sprintf("Ordene os custos de compressão do mais barato ao mais caro (%d, %d, %d) e comprima até cada capacidade até que todos os %d dias sejam recuperados. O custo mínimo de compressão é %d.", acts[0].cost, acts[1].cost, acts[2].cost, r, total)
		return mkInt("crash_greedy_min_cost", kp, q, total, ex, map[string]int{"c1": c1, "c2": c2, "c3": c3, "a1": a1, "a2": a2, "a3": a3, "r": r}, "cost")
	}
}

func genFacilityLocation(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 10)
		f := limit(50, 500)
		d := limit(10, 100)
		c := limit(1, 20)
		total := k*f + d*c
		q := fmt.Sprintf("Uma solução de localização de instalações sem capacidade abre %d instalações. Cada instalação aberta tem custo fixo %d e a demanda total %d é enviada a um custo de transporte unitário %d. Qual é o custo total?", k, f, d, c)
		ex := fmt.Sprintf("O custo fixo é %d vezes %d = %d e o custo de transporte é %d vezes %d = %d, então o custo total é %d + %d = %d.", k, f, k*f, d, c, d*c, k*f, d*c, total)
		return mkInt("facloc_ucfl_cost", kp, q, total, ex, map[string]int{"k": k, "f": f, "d": d, "c": c}, "cost")
	case 2:
		d := limit(10, 200)
		cap := limit(5, 40)
		f := limit(50, 500)
		need := (d + cap - 1) / cap
		total := need * f
		q := fmt.Sprintf("Um modelo de localização de instalações com capacidade deve atender à demanda %d usando instalações idênticas de capacidade %d e custo fixo de abertura %d cada. Qual é o custo fixo total mínimo?", d, cap, f)
		ex := fmt.Sprintf("Cada instalação cobre %d unidades, então pelo menos ceil(%d / %d) = %d instalações estão abertas. Seu custo fixo é %d vezes %d = %d.", cap, d, cap, need, need, f, total)
		return mkInt("facloc_capacitated_cost", kp, q, total, ex, map[string]int{"d": d, "cap": cap, "f": f}, "cost")
	default:
		fA := limit(50, 400)
		cA := limit(1, 20)
		fB := limit(50, 400)
		cB := limit(1, 20)
		d := limit(10, 100)
		costA := fA + cA*d
		costB := fB + cB*d
		best := minInt(costA, costB)
		q := fmt.Sprintf("Uma empresa compara dois locais para uma única instalação que atende à demanda %d. O local A tem custo fixo %d e custo de transporte unitário %d; o local B tem custo fixo %d e custo de transporte unitário %d. Qual é o custo total mínimo?", d, fA, cA, fB, cB)
		ex := fmt.Sprintf("O local A custa %d + %d vezes %d = %d e o local B custa %d + %d vezes %d = %d. O menor total é %d.", fA, cA, d, costA, fB, cB, d, costB, best)
		return mkInt("facloc_two_site_choice", kp, q, best, ex, map[string]int{"fA": fA, "cA": cA, "fB": fB, "cB": cB, "d": d}, "cost")
	}
}

func genTSPVRP(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(8, 45)
		k := limit(2, 6)
		ways := chooseInt(n, k)
		noun := pickStr([]string{"customers", "stops", "deliveries", "sites", "clients"})
		q := fmt.Sprintf("Uma instância de roteamento de veículos tem %d %s. Quantas escolhas diferentes existem para o subconjunto de %d clientes atribuídos ao primeiro veículo?", n, noun, k)
		ex := fmt.Sprintf("O primeiro veículo recebe um subconjunto não ordenado de tamanho %d de %d clientes, resultando no coeficiente binomial C(%d, %d) = %d.", k, n, n, k, ways)
		return mkInt("vrp_subset_choices", kp, q, ways, ex, map[string]int{"n": n, "k": k}, "subsets")
	case 2:
		n := limit(4, 16)
		cons := powInt(2, n-1) - n - 1
		ctx := pickStr([]string{"roteamento métrico", "projeto de tour simétrico", "roteamento de veículos", "inspeção de rede", "agendamento de entregas", "planejamento de circuito", "roteamento de serviço de campo", "layout de cabos"})
		q := fmt.Sprintf("Para uma formulação simétrica do TSP em %d cidades em %s, quantas desigualdades distintas de eliminação de subciclos não triviais são necessárias quando subconjuntos de tamanho 1, %d, n-1 e n são excluídos e subconjuntos complementares são identificados?", n, ctx, n)
		ex := fmt.Sprintf("Há 2^%d subconjuntos no total; removendo o conjunto vazio, %d singletons, %d co-singletons e o conjunto completo, restam 2^%d - 2 - 2(%d) subconjuntos. Emparelhar cada subconjunto com seu complemento divide por dois, resultando em 2^(%d) - %d - 1 = %d.", n, n, n, n, n, n-1, n, cons)
		return mkInt("vrp_subtour_constraints", kp, q, cons, ex, map[string]int{"n": n}, "inequalities")
	default:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		d3 := limit(1, 30)
		Q := limit(5, 50)
		vehicles := (d1 + d2 + d3 + Q - 1) / Q
		q := fmt.Sprintf("Três clientes exigem entregas de %d, %d e %d unidades. Cada veículo tem capacidade %d e pode atender qualquer subconjunto de clientes. Qual é o número mínimo de veículos necessários?", d1, d2, d3, Q)
		ex := fmt.Sprintf("A demanda total é %d + %d + %d = %d, então pelo menos ceil(%d / %d) = %d veículos são necessários.", d1, d2, d3, d1+d2+d3, d1+d2+d3, Q, vehicles)
		return mkInt("vrp_min_vehicles", kp, q, vehicles, ex, map[string]int{"d1": d1, "d2": d2, "d3": d3, "Q": Q}, "vehicles")
	}
}

func genSteinerDesign(kp int) generator.Problem {
	switch kp {
	case 1:
		f1 := limit(50, 300)
		f2 := limit(50, 300)
		c1 := limit(1, 20)
		d := limit(5, 60)
		total := f1 + f2 + c1*d
		q := fmt.Sprintf("Um projeto de rede com custo fixo abre dois arcos com custos fixos %d e %d. Ele envia %d unidades de fluxo no primeiro arco a um custo unitário %d e nenhum fluxo no segundo. Qual é o custo total de projeto e fluxo?", f1, f2, d, c1)
		ex := fmt.Sprintf("Os custos fixos somam %d + %d = %d e o custo de fluxo é %d vezes %d = %d, resultando no custo total %d.", f1, f2, f1+f2, d, c1, d*c1, total)
		return mkInt("steiner_fixed_charge_cost", kp, q, total, ex, map[string]int{"f1": f1, "f2": f2, "c1": c1, "d": d}, "cost")
	case 2:
		a := limit(2, 45)
		b := limit(2, 45)
		edges := a * b
		kind := pickStr([]string{"um grafo completo", "uma rede de transporte densa", "um grafo de comunicação entre todos os pares", "um grafo de instalações totalmente conectado"})
		q := fmt.Sprintf("Em %s com um conjunto de nós de tamanho %d e um segundo conjunto de nós de tamanho %d, quantas arestas cruzam o corte que separa os dois conjuntos?", kind, a, b)
		ex := fmt.Sprintf("Cada nó do primeiro conjunto pode se emparelhar com cada nó do segundo, então o corte contém %d vezes %d = %d arestas de cruzamento.", a, b, edges)
		return mkInt("steiner_cut_edges", kp, q, edges, ex, map[string]int{"a": a, "b": b}, "edges")
	default:
		d := limit(10, 200)
		u := limit(5, 40)
		f := limit(50, 500)
		arcs := (d + u - 1) / u
		total := arcs * f
		q := fmt.Sprintf("Um projeto de rede com custo fixo deve transportar demanda %d por arcos candidatos paralelos, cada um com capacidade %d e custo fixo de abertura %d. Qual é o custo mínimo de abertura se os fluxos nos arcos puderem ser divididos?", d, u, f)
		ex := fmt.Sprintf("Pela capacidade, são necessários pelo menos ceil(%d / %d) = %d arcos e cada um custa %d para abrir, então o custo fixo mínimo é %d.", d, u, arcs, f, total)
		return mkInt("steiner_capacity_expansion", kp, q, total, ex, map[string]int{"d": d, "u": u, "f": f}, "cost")
	}
}
