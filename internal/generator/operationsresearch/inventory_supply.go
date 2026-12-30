package operationsresearch

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func inventorySupplyConcepts() []orGen {
	return []orGen{
		{id: "or.inv.eoq", label: "Lote econômico de compra e lei da raiz quadrada", gen: genEOQ},
		{id: "or.inv.eoq_discounts", label: "Tamanho do lote de produção e descontos por quantidade", gen: genEOQDiscounts},
		{id: "or.inv.wagner_whitin", label: "Dimensionamento dinâmico de lotes e propriedade de Wagner-Whitin", gen: genWagnerWhitin},
		{id: "or.inv.newsvendor", label: "Modelo do jornaleiro de período único e fractil crítico", gen: genNewsvendor},
		{id: "or.inv.base_stock", label: "Políticas de estoque-base com revisão periódica", gen: genBaseStock},
		{id: "or.inv.s_s_policy", label: "Custos fixos de pedido e políticas de estoque (s, S)", gen: genSSPolicy},
		{id: "or.inv.qr_safety_stock", label: "Políticas (Q, R) com revisão contínua e estoque de segurança", gen: genQRSafetyStock},
		{id: "or.inv.risk_pooling", label: "Compartilhamento de risco de estoque e consolidação pela raiz quadrada", gen: genRiskPooling},
		{id: "or.inv.multi_echelon", label: "Cadeias de suprimentos seriais multiescalonadas e Clark-Scarf", gen: genMultiEchelon},
		{id: "or.inv.bullwhip", label: "Distorção de informação e efeito chicote", gen: genBullwhip},
	}
}

func genEOQ(kp int) generator.Problem {
	switch kp {
	case 1:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		qopt := math.Sqrt(2 * float64(D) * float64(K) / float64(h))
		q := fmt.Sprintf("Um varejista enfrenta demanda anual de %d, custo fixo de pedido de %d por pedido e custo de manutenção de %d por unidade por ano. Calcule o lote econômico de compra $\\sqrt{2DK/h}$.", D, K, h)
		ex := fmt.Sprintf("A lei da raiz quadrada dá $\\sqrt{2 \\times %d \\times %d / %d} = %.2f$ unidades por pedido.", D, K, h, qopt)
		return mkF2("eoq_order_quantity", kp, q, qopt, ex, map[string]int{"D": D, "K": K, "h": h}, "units")
	case 2:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		cost := math.Sqrt(2 * float64(D) * float64(K) * float64(h))
		q := fmt.Sprintf("A demanda anual é de %d unidades, o custo de pedido é de %d por pedido e o custo de manutenção é de %d por unidade por ano. No lote econômico de compra, qual é o custo anual combinado de pedido e manutenção $\\sqrt{2DKh}$?", D, K, h)
		ex := fmt.Sprintf("No LEC os componentes de pedido e manutenção são iguais, então a soma é $\\sqrt{2 \\times %d \\times %d \\times %d} = %.2f$ por ano.", D, K, h, cost)
		return mkF2("eoq_total_variable_cost", kp, q, cost, ex, map[string]int{"D": D, "K": K, "h": h}, "custo por ano")
	default:
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		orders := math.Sqrt(float64(D) * float64(h) / (2 * float64(K)))
		q := fmt.Sprintf("Com demanda anual de %d, custo de pedido de %d por pedido e custo de manutenção de %d por unidade por ano, quantos pedidos por ano são feitos sob a política do lote econômico de compra?", D, K, h)
		ex := fmt.Sprintf("O comprimento ótimo do ciclo é $Q/D$, então os pedidos por ano são $D/Q = \\sqrt{Dh/(2K)} = \\sqrt{%d \\times %d / (2 \\times %d)} = %.2f$.", D, h, K, orders)
		return mkF2("eoq_orders_per_year", kp, q, orders, ex, map[string]int{"D": D, "K": K, "h": h}, "pedidos por ano")
	}
}

func genEOQDiscounts(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(5, 50)
		p := d + limit(1, 50)
		D := limit(100, 5000)
		K := limit(10, 200)
		h := limit(1, 50)
		epq := math.Sqrt(2 * float64(D) * float64(K) * float64(p) / (float64(h) * float64(p-d)))
		q := fmt.Sprintf("Um lote de produção tem demanda anual de %d, taxa de demanda diária de %d, taxa de produção diária de %d, custo de preparação de %d e custo de manutenção de %d por unidade por ano. Calcule o lote econômico de produção $\\sqrt{2DKp/(h(p-d))}$.", D, d, p, K, h)
		ex := fmt.Sprintf("O fator de produção $p/(p-d) = %d/(%d - %d)$ escala o custo de preparação, resultando em $\\sqrt{2 \\times %d \\times %d \\times %d / (%d \\times %d)} = %.2f$ unidades.", p, p, d, D, K, p, h, p-d, epq)
		return mkF2("lot_epq", kp, q, epq, ex, map[string]int{"D": D, "d": d, "p": p, "K": K, "h": h}, "units")
	case 2:
		D := limit(100, 5000)
		P := limit(5, 100)
		K := limit(10, 200)
		h := limit(1, 30)
		Q := limit(10, 500)
		total := float64(D*P) + float64(K*D)/float64(Q) + (float64(h)/100.0)*float64(P)*float64(Q)/2.0
		q := fmt.Sprintf("Um desconto por quantidade para todas as unidades oferece preço unitário de %d. A demanda anual é de %d, o custo de pedido é de %d e a taxa anual de manutenção é de %d por cento do valor do item. Para um tamanho de pedido de %d unidades, calcule o custo anual total de compra mais pedido mais manutenção.", P, D, K, h, Q)
		ex := fmt.Sprintf("O custo de compra é %d vezes %d = %d, o custo de pedido é %d vezes %d / %d = %.2f e o custo de manutenção é (%d/100) vezes %d vezes %d / 2 = %.2f. O total é %.2f.", D, P, D*P, K, D, Q, float64(K*D)/float64(Q), h, P, Q, (float64(h)/100.0)*float64(P)*float64(Q)/2.0, total)
		return mkF2("lot_discount_total_cost", kp, q, total, ex, map[string]int{"D": D, "P": P, "K": K, "h": h, "Q": Q}, "custo por ano")
	default:
		D := limit(100, 5000)
		Qmin := limit(10, 500)
		K := limit(10, 200)
		orders := (D + Qmin - 1) / Qmin
		cost := orders * K
		q := fmt.Sprintf("Um desconto por quantidade exige pedir pelo menos %d unidades por pedido. A demanda anual é de %d e cada pedido custa %d para ser feito. Qual é o custo anual mínimo de pedido que se qualifica para o desconto?", Qmin, D, K)
		ex := fmt.Sprintf("São necessários pelo menos ceil(%d / %d) = %d pedidos, então o custo de pedido é %d vezes %d = %d.", D, Qmin, orders, orders, K, cost)
		return mkInt("lot_discount_ordering_cost", kp, q, cost, ex, map[string]int{"D": D, "Qmin": Qmin, "K": K}, "custo por ano")
	}
}

func genWagnerWhitin(kp int) generator.Problem {
	switch kp {
	case 1:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		d3 := limit(1, 30)
		K := limit(20, 200)
		h := limit(1, 10)
		planA := 3 * K
		planB := 2*K + h*d2
		planC := 2*K + h*d3
		planD := K + h*d2 + 2*h*d3
		best := planA
		if planB < best {
			best = planB
		}
		if planC < best {
			best = planC
		}
		if planD < best {
			best = planD
		}
		q := fmt.Sprintf("Um problema de dimensionamento de lotes de três períodos tem demandas %d, %d e %d, custo de preparação de %d por período de produção e custo de manutenção de %d por unidade por período. Sem estoque inicial e sem atrasos, qual é o custo total mínimo de preparação e manutenção?", d1, d2, d3, K, h)
		ex := fmt.Sprintf("Os cronogramas de pedido candidatos custam: todo período 3 vezes %d = %d; pedido nos períodos 1 e 2 custa %d + %d vezes %d = %d; pedido nos períodos 1 e 3 custa %d + %d vezes %d = %d; pedido apenas no período 1 custa %d + %d vezes %d + 2 vezes %d vezes %d = %d. O mínimo é %d.", K, planA, 2*K, h, d2, planB, 2*K, h, d3, planC, K, h, d2, h, d3, planD, best)
		return mkInt("ww_three_period_cost", kp, q, best, ex, map[string]int{"d1": d1, "d2": d2, "d3": d3, "K": K, "h": h}, "cost")
	case 2:
		d1 := limit(1, 30)
		d2 := limit(1, 30)
		K := limit(20, 200)
		h := limit(1, 10)
		cost := K + h*d2
		q := fmt.Sprintf("Um plano de dimensionamento de lotes pede o suficiente no período 1 para cobrir as demandas %d no período 1 e %d no período 2. O custo de preparação é %d e o custo de manutenção é %d por unidade por período. Quais são os custos de preparação e manutenção desse plano?", d1, d2, K, h)
		ex := fmt.Sprintf("Uma preparação custa %d e as %d unidades para o período 2 são mantidas por um período a um custo de %d vezes %d = %d. O custo total é %d.", K, d2, h, d2, h*d2, cost)
		return mkInt("ww_two_period_plan_cost", kp, q, cost, ex, map[string]int{"d1": d1, "d2": d2, "K": K, "h": h}, "cost")
	default:
		T := limit(6, 40)
		k := limit(2, 6)
		if k > T {
			k = T
		}
		ctx := pickStr([]string{"plano de dimensionamento de lotes", "cronograma de produção", "calendário de pedidos", "plano de estoque", "cronograma de reabastecimento"})
		count := chooseInt(T-1, k-1)
		q := fmt.Sprintf("Em um %s de %d períodos com estoque inicial zero, um pedido deve ocorrer no período 1. Quantos cronogramas com pedidos apenas quando o estoque é zero contêm exatamente %d períodos de pedido no total?", ctx, T, k)
		ex := fmt.Sprintf("O período 1 é fixado como período de pedido, então escolha os %d períodos de pedido restantes entre os outros %d períodos: C(%d, %d) = %d.", k-1, T-1, T-1, k-1, count)
		return mkInt("ww_order_schedule_count", kp, q, count, ex, map[string]int{"T": T, "k": k}, "schedules")
	}
}

func genNewsvendor(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(5, 100)
		s := limit(0, c-1)
		p := c + limit(1, 100)
		fractile := float64(p-c) / float64(p-s)
		q := fmt.Sprintf("Um jornaleiro compra a um custo unitário de %d, vende a um preço de %d e recupera unidades não vendidas por %d. Calcule o fractil crítico $C_u/(C_u + C_o)$.", c, p, s)
		ex := fmt.Sprintf("O custo de falta é %d - %d = %d e o custo de excesso é %d - %d = %d. O fractil crítico é %d / (%d + %d) = %.4f.", p, c, p-c, c, s, c-s, p-c, p-c, c-s, fractile)
		return mkF4("newsvendor_fractile", kp, q, fractile, ex, map[string]int{"c": c, "p": p, "s": s}, "dimensionless")
	case 2:
		N := limit(10, 80)
		c := limit(5, 100)
		s := limit(0, c-1)
		p := c + limit(1, 100)
		fractile := float64(p-c) / float64(p-s)
		Q := int(math.Ceil(float64(N) * fractile))
		q := fmt.Sprintf("A demanda tem igual probabilidade de ser qualquer inteiro de 1 a %d. O custo unitário é %d, o preço de venda é %d e o valor de recuperação é %d. Usando o fractil crítico, qual quantidade de pedido é ótima?", N, c, p, s)
		ex := fmt.Sprintf("O fractil crítico é (%d - %d)/(%d - %d) = %.4f. Multiplicando por %d e arredondando para cima, obtém-se ceil(%.2f) = %d unidades.", p, c, p, s, fractile, N, float64(N)*fractile, Q)
		return mkInt("newsvendor_uniform_quantity", kp, q, Q, ex, map[string]int{"N": N, "c": c, "p": p, "s": s}, "units")
	default:
		N := limit(5, 60)
		Q := limit(2, N)
		co := limit(1, 50)
		cost := float64(co) * float64(Q*(Q-1)) / (2 * float64(N))
		q := fmt.Sprintf("A demanda é uniformemente distribuída nos inteiros de 1 a %d. Um jornaleiro pede %d unidades e incorre em um custo de excesso de %d por unidade não vendida. Qual é o custo de excesso esperado?", N, Q, co)
		ex := fmt.Sprintf("Para demanda uniforme de 1 a %d, as unidades remanescentes esperadas são $Q(Q-1)/(2N) = %d \\times %d / (2 \\times %d) = %.4f$. Multiplicando pelo custo de excesso %d, obtém-se %.2f.", N, Q, Q-1, N, float64(Q*(Q-1))/(2*float64(N)), co, cost)
		return mkF2("newsvendor_expected_overage", kp, q, cost, ex, map[string]int{"N": N, "Q": Q, "co": co}, "cost")
	}
}

func genBaseStock(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(5, 100)
		L := limit(1, 12)
		sigma := limit(2, 30)
		z := limit(1, 3)
		S := float64(d*L) + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("Uma política de estoque-base com revisão periódica enfrenta demanda determinística de %d por período, lead time de %d períodos, desvio padrão da demanda de %d por período e fator de segurança %d. Calcule o nível de estoque-base $dL + z\\sigma\\sqrt{L}$.", d, L, sigma, z)
		ex := fmt.Sprintf("A demanda durante o lead time é %d vezes %d = %d e o estoque de segurança é %d vezes %d vezes sqrt(%d) = %.2f. A soma deles é %.2f.", d, L, d*L, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), S)
		return mkF2("basestock_level_stochastic", kp, q, S, ex, map[string]int{"d": d, "L": L, "sigma": sigma, "z": z}, "units")
	case 2:
		S := limit(50, 500)
		H := limit(0, S-1)
		P := limit(0, S-1-H)
		order := S - H - P
		q := fmt.Sprintf("Uma política de estoque-base tem nível de reposição de %d. O estoque disponível atual é de %d unidades e %d unidades já estão em pedido no pipeline. Qual quantidade deve ser pedida agora?", S, H, P)
		ex := fmt.Sprintf("A posição de estoque é o disponível mais o pipeline, %d + %d = %d. Pedir até %d requer %d - %d = %d unidades.", H, P, H+P, S, S, H+P, order)
		return mkInt("basestock_order_quantity", kp, q, order, ex, map[string]int{"S": S, "H": H, "P": P}, "units")
	default:
		d := limit(5, 100)
		L := limit(1, 12)
		R := limit(1, 6)
		S := d * (L + R)
		q := fmt.Sprintf("Uma política de estoque-base determinística com revisão periódica tem demanda de %d por período, lead time de %d períodos e período de revisão de %d períodos. Qual nível de reposição cobre todo o período de risco?", d, L, R)
		ex := fmt.Sprintf("O período de risco é L + R = %d + %d = %d períodos, então o nível de estoque-base é %d vezes %d = %d unidades.", L, R, L+R, d, L+R, S)
		return mkInt("basestock_deterministic_level", kp, q, S, ex, map[string]int{"d": d, "L": L, "R": R}, "units")
	}
}

func genSSPolicy(kp int) generator.Problem {
	switch kp {
	case 1:
		x := limit(10, 100)
		s := x + limit(1, 50)
		S := s + limit(1, 100)
		order := S - x
		q := fmt.Sprintf("Uma política de estoque (s, S) tem ponto de reposição %d e nível de reposição %d. A posição de estoque atual é %d e uma revisão de demanda dispara um pedido. Quantas unidades são pedidas?", s, S, x)
		ex := fmt.Sprintf("Como %d está abaixo do ponto de reposição %d, a política pede até %d, resultando em %d - %d = %d unidades.", x, s, S, S, x, order)
		return mkInt("ss_order_quantity", kp, q, order, ex, map[string]int{"s": s, "S": S, "x": x}, "units")
	case 2:
		d := limit(5, 100)
		L := limit(1, 12)
		ss := limit(0, 100)
		s := d*L + ss
		q := fmt.Sprintf("Uma política (s, S) de revisão contínua define o ponto de reposição a partir da demanda durante o lead time mais o estoque de segurança. A demanda é de %d unidades por período, o lead time é de %d períodos e o estoque de segurança é de %d unidades. Calcule o ponto de reposição $s$.", d, L, ss)
		ex := fmt.Sprintf("A demanda durante o lead time é %d vezes %d = %d, então o ponto de reposição é %d + %d = %d.", d, L, d*L, d*L, ss, s)
		return mkInt("ss_reorder_point", kp, q, s, ex, map[string]int{"d": d, "L": L, "ss": ss}, "units")
	default:
		K := limit(10, 200)
		D := limit(100, 5000)
		Q := limit(10, 500)
		cost := float64(K*D) / float64(Q)
		q := fmt.Sprintf("Uma política de estoque pede %d unidades por vez. A demanda anual é %d e cada pedido tem custo fixo %d. Calcule o custo anual de pedidos $KD/Q$.", Q, D, K)
		ex := fmt.Sprintf("Os pedidos por ano são %d / %d = %.4f, cada um custando %d, então o custo anual de pedidos é %.2f.", D, Q, float64(D)/float64(Q), K, cost)
		return mkF2("ss_annual_ordering_cost", kp, q, cost, ex, map[string]int{"K": K, "D": D, "Q": Q}, "custo por ano")
	}
}

func genQRSafetyStock(kp int) generator.Problem {
	switch kp {
	case 1:
		z := limit(1, 3)
		sigma := limit(2, 30)
		L := limit(1, 16)
		ss := float64(z*sigma) * math.Sqrt(float64(L))
		q := fmt.Sprintf("Uma política (Q, R) de revisão contínua usa fator de segurança %d, desvio padrão da demanda por período %d e lead time de %d períodos. Calcule o estoque de segurança $z\\sigma\\sqrt{L}$.", z, sigma, L)
		ex := fmt.Sprintf("O desvio padrão durante o lead time é $\\sigma\\sqrt{L} = %d\\sqrt{%d} = %.2f$, então o estoque de segurança é %d vezes isso, ou %.2f unidades.", sigma, L, float64(sigma)*math.Sqrt(float64(L)), z, ss)
		return mkF2("qr_safety_stock", kp, q, ss, ex, map[string]int{"z": z, "sigma": sigma, "L": L}, "units")
	case 2:
		d := limit(5, 100)
		L := limit(1, 12)
		z := limit(1, 3)
		sigma := limit(2, 30)
		R := float64(d*L) + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("Uma política (Q, R) tem demanda média de %d por período, lead time de %d períodos, desvio padrão da demanda de %d por período e fator de segurança %d. Calcule o ponto de reposição $R = dL + z\\sigma\\sqrt{L}$.", d, L, sigma, z)
		ex := fmt.Sprintf("A demanda durante o lead time é %d vezes %d = %d e o estoque de segurança é %d vezes %d vezes sqrt(%d) = %.2f, então R = %.2f.", d, L, d*L, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), R)
		return mkF2("qr_reorder_point", kp, q, R, ex, map[string]int{"d": d, "L": L, "z": z, "sigma": sigma}, "units")
	default:
		Q := limit(20, 500)
		z := limit(1, 3)
		sigma := limit(2, 30)
		L := limit(1, 12)
		avg := float64(Q)/2.0 + float64(z*sigma)*math.Sqrt(float64(L))
		q := fmt.Sprintf("Uma política (Q, R) pede %d unidades por vez e mantém estoque de segurança com fator %d, desvio padrão por período %d e lead time de %d períodos. Calcule o estoque médio $Q/2 + z\\sigma\\sqrt{L}$.", Q, z, sigma, L)
		ex := fmt.Sprintf("O estoque de ciclo é %d / 2 = %.2f e o estoque de segurança é %d vezes %d vezes sqrt(%d) = %.2f, resultando em estoque médio de %.2f.", Q, float64(Q)/2.0, z, sigma, L, float64(z*sigma)*math.Sqrt(float64(L)), avg)
		return mkF2("qr_average_inventory", kp, q, avg, ex, map[string]int{"Q": Q, "z": z, "sigma": sigma, "L": L}, "units")
	}
}

func genRiskPooling(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(2, 25)
		z := limit(1, 3)
		sigma := limit(5, 100)
		ss := float64(z*sigma) * math.Sqrt(float64(k))
		q := fmt.Sprintf("Uma empresa consolida %d locais idênticos e independentes. Cada local tem desvio padrão da demanda %d e a empresa usa fator de segurança %d. Calcule o estoque de segurança agrupado $z\\sigma\\sqrt{k}$.", k, sigma, z)
		ex := fmt.Sprintf("O desvio padrão da demanda agrupada é $\\sigma\\sqrt{k} = %d\\sqrt{%d} = %.2f$, então o estoque de segurança é %d vezes isso, ou %.2f unidades.", sigma, k, float64(sigma)*math.Sqrt(float64(k)), z, ss)
		return mkF2("pooling_safety_stock", kp, q, ss, ex, map[string]int{"k": k, "z": z, "sigma": sigma}, "units")
	case 2:
		k := limit(2, 25)
		z := limit(1, 3)
		sigma := limit(5, 100)
		saving := float64(z*sigma) * (float64(k) - math.Sqrt(float64(k)))
		q := fmt.Sprintf("Uma empresa consolida %d locais idênticos e independentes, cada um com desvio padrão da demanda %d, usando fator de segurança %d. Quanto estoque de segurança é economizado pelo agrupamento em comparação com manter estoques de segurança separados em cada local?", k, sigma, z)
		ex := fmt.Sprintf("O estoque de segurança separado é %d vezes %d vezes %d = %.2f, o estoque de segurança agrupado é %d vezes %d vezes sqrt(%d) = %.2f e a economia é de %.2f unidades.", k, z, sigma, float64(k*z*sigma), z, sigma, k, float64(z*sigma)*math.Sqrt(float64(k)), saving)
		return mkF2("pooling_safety_saving", kp, q, saving, ex, map[string]int{"k": k, "z": z, "sigma": sigma}, "units")
	default:
		k := limit(2, 25)
		sigma := limit(5, 100)
		mu := limit(50, 500)
		cv := 100.0 * float64(sigma) / (float64(mu) * math.Sqrt(float64(k)))
		q := fmt.Sprintf("A demanda em cada um de %d locais independentes tem média %d e desvio padrão %d. Após agrupar todos os locais, qual é o coeficiente de variação da demanda agrupada, expresso em porcentagem?", k, mu, sigma)
		ex := fmt.Sprintf("A média agrupada é %d vezes %d e o desvio padrão agrupado é %d vezes sqrt(%d). O coeficiente de variação agrupado é %.2f por cento.", k, mu, sigma, k, cv)
		return mkF2("pooling_cv_percent", kp, q, cv, ex, map[string]int{"k": k, "mu": mu, "sigma": sigma}, "percent")
	}
}

func genMultiEchelon(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := limit(1, 20)
		l2 := limit(1, 20)
		l3 := limit(1, 20)
		total := l1 + l2 + l3
		q := fmt.Sprintf("Uma cadeia de suprimentos serial de três escalões tem lead times de estágio de %d, %d e %d períodos. Qual é o lead time total da cadeia de suprimentos, da matéria-prima ao cliente?", l1, l2, l3)
		ex := fmt.Sprintf("Os lead times se somam ao longo de uma cadeia serial, então o total é %d + %d + %d = %d períodos.", l1, l2, l3, total)
		return mkInt("echelon_total_lead_time", kp, q, total, ex, map[string]int{"l1": l1, "l2": l2, "l3": l3}, "periods")
	case 2:
		d := limit(5, 100)
		l1 := limit(1, 15)
		l2 := limit(1, 15)
		pipe := d * (l1 + l2)
		q := fmt.Sprintf("Uma cadeia de suprimentos serial de dois estágios carrega demanda constante de %d unidades por período. O lead time do estágio a montante é de %d períodos e o do estágio a jusante é de %d períodos. Quantas unidades estão no pipeline ao longo de ambos os estágios?", d, l1, l2)
		ex := fmt.Sprintf("O lead time total é %d + %d = %d períodos, então o estoque em pipeline é %d vezes %d = %d unidades.", l1, l2, l1+l2, d, l1+l2, pipe)
		return mkInt("echelon_pipeline_inventory", kp, q, pipe, ex, map[string]int{"d": d, "l1": l1, "l2": l2}, "units")
	default:
		z := limit(1, 3)
		v1 := limit(1, 40)
		L1 := limit(1, 12)
		v2 := limit(1, 40)
		L2 := limit(1, 12)
		varSum := float64(v1*L1 + v2*L2)
		S := float64(z) * math.Sqrt(varSum)
		q := fmt.Sprintf("Uma cadeia serial de dois escalões tem variâncias independentes da taxa de demanda de estágio %d e %d com lead times correspondentes de %d e %d períodos. Com fator de segurança %d, calcule o estoque de segurança total do escalão $z\\sqrt{v_1L_1 + v_2L_2}$.", v1, v2, L1, L2, z)
		ex := fmt.Sprintf("A variância da demanda no lead time é %d vezes %d mais %d vezes %d = %.0f, cuja raiz quadrada é %.2f. Multiplicando pelo fator de segurança %d obtém-se %.2f unidades.", v1, L1, v2, L2, varSum, math.Sqrt(varSum), z, S)
		return mkF2("echelon_safety_stock", kp, q, S, ex, map[string]int{"z": z, "v1": v1, "L1": L1, "v2": v2, "L2": L2}, "units")
	}
}

func genBullwhip(kp int) generator.Problem {
	switch kp {
	case 1:
		L := limit(1, 20)
		p := limit(2, 30)
		ratio := 1.0 + 2.0*float64(L)/float64(p) + 2.0*float64(L*L)/float64(p*p)
		ctx := pickStr([]string{"cadeia de suprimentos do varejo", "canal de distribuição", "pipeline de manufatura", "rede de atacado", "canal logístico"})
		q := fmt.Sprintf("Em um %s, uma política de reposição até o nível-alvo usa uma previsão de média móvel de %d períodos e um lead time de %d períodos. Pela fórmula do efeito chicote de Chen $1 + 2L/p + 2L^2/p^2$, qual é a razão de amplificação da variância dos pedidos em relação à demanda?", ctx, p, L)
		ex := fmt.Sprintf("Substituindo p = %d e L = %d obtém-se $1 + 2(%d)/%d + 2(%d)^2/%d^2 = %.2f$.", p, L, L, p, L, p, ratio)
		return mkF2("bullwhip_ma_ratio", kp, q, ratio, ex, map[string]int{"L": L, "p": p}, "ratio")
	case 2:
		a := limit(10, 90)
		d := limit(10, 200)
		f := limit(10, 200)
		next := (float64(a*d) + float64((100-a)*f)) / 100.0
		q := fmt.Sprintf("Uma previsão por suavização exponencial tem parâmetro de suavização de %d por cento. A demanda atual é %d unidades e a previsão anterior era %d unidades. Calcule a previsão atualizada $\\alpha D_t + (1-\\alpha)F_{t-1}$.", a, d, f)
		ex := fmt.Sprintf("A atualização é (%d/100) vezes %d mais (%d/100) vezes %d = %.2f unidades.", a, d, 100-a, f, next)
		return mkF2("bullwhip_exp_smoothing", kp, q, next, ex, map[string]int{"a": a, "d": d, "f": f}, "units")
	default:
		v := limit(10, 200)
		L := limit(1, 20)
		p := limit(2, 30)
		orderVar := float64(v) * (1.0 + 2.0*float64(L)/float64(p) + 2.0*float64(L*L)/float64(p*p))
		q := fmt.Sprintf("A variância da demanda por período é %d. Uma média móvel de %d períodos alimenta uma política de reposição até o nível-alvo com lead time de %d períodos. Calcule a variância dos pedidos usando a fórmula de amplificação $v(1 + 2L/p + 2L^2/p^2)$.", v, p, L)
		ex := fmt.Sprintf("O fator de amplificação é $1 + 2(%d)/%d + 2(%d)^2/%d^2 = %.4f$. Multiplicando pela variância da demanda %d obtém-se %.2f.", L, p, L, p, 1.0+2.0*float64(L)/float64(p)+2.0*float64(L*L)/float64(p*p), v, orderVar)
		return mkF2("bullwhip_order_variance", kp, q, orderVar, ex, map[string]int{"v": v, "L": L, "p": p}, "variance")
	}
}
