package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// 21. finmath.disc.forwards_futures

func genForwardsFuturesKP1(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	rPct := limit(1, 8)
	qPct := limit(0, 4)
	t := limit(1, 4)
	f := float64(s) * math.Exp(float64(rPct-qPct)/100.0*float64(t))
	ans := fmt2(f)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e paga um rendimento de dividendos contínuo de %d por cento. A taxa livre de risco com capitalização contínua é %d por cento. Qual é o preço a termo para entrega em %d anos em dólares, arredondado para 2 casas decimais?", s, qPct, rPct, t)
	ex := fmt.Sprintf("O preço pelo custo de carregamento com rendimento de dividendos contínuo dá $F = S e^{(r-q)T} = %d e^{(%d-%d)/100\\times %d} = %s$ dólares.", s, rPct, qPct, t, ans)
	return mkProblem(cid, "ff_forward_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "rPct": itoa(rPct), "qPct": itoa(qPct), "T": itoa(t),
	}, finMeta{"USD", "Preço a termo pelo custo de carregamento contínuo com rendimento de dividendos", "Mercado sem fricções com rendimento de dividendos contínuo e sem custo de armazenamento", "Taxa e rendimento de dividendos iguais dão preço a termo igual ao preço à vista"})
}

func genForwardsFuturesKP2(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	c := limit(1, 20)
	rPct := limit(1, 8)
	t := limit(1, 4)
	f := (float64(s) + float64(c)) * math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(f)
	q := fmt.Sprintf("O preço à vista de uma commodity é %d dólares e o valor presente dos custos de armazenamento é %d dólares. A taxa livre de risco anual é %d por cento com capitalização anual. Qual é o preço a termo de %d anos em dólares, arredondado para 2 casas decimais?", s, c, rPct, t)
	ex := fmt.Sprintf("O preço a termo é $(S+PV(C))(1+r)^T = (%d+%d)(1+%d/100)^{%d} = %s$ dólares.", s, c, rPct, t, ans)
	return mkProblem(cid, "ff_cost_of_carry_discrete", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "C": itoa(c), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Preço a termo pelo custo de carregamento com capitalização anual discreta", "Custo de armazenamento conhecido e capitalização anual ao longo de T anos", "Custo de armazenamento zero e taxa zero dão preço a termo igual ao preço à vista"})
}

func genForwardsFuturesKP3(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	rPct := limit(1, 8)
	t := limit(1, 4)
	fair := float64(s) * math.Pow(1.0+float64(rPct)/100.0, float64(t))
	fObs := int(math.Round(fair)) + limit(-15, 15)
	for fObs <= 5 {
		fObs += 10
	}
	mispricing := float64(fObs) - fair
	ans := fmt2(mispricing)
	q := fmt.Sprintf("Uma ação que não paga dividendos é negociada a %d dólares e a taxa livre de risco anual é %d por cento. Um contrato futuro com vencimento em %d anos é negociado a %d dólares. Qual é o erro de precificação com sinal, preço futuro observado menos valor justo de não arbitragem, em dólares arredondado para 2 casas decimais?", s, rPct, t, fObs)
	ex := fmt.Sprintf("O preço futuro justo é $S(1+r)^T = %d(1+%d/100)^{%d} = %s$ dólares. Observado menos justo é $%d-%s = %s$ dólares.", s, rPct, t, fmt2(fair), fObs, fmt2(fair), ans)
	return mkProblem(cid, "ff_mispricing", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "rPct": itoa(rPct), "T": itoa(t), "F": itoa(fObs),
	}, finMeta{"USD", "Erro de precificação de futuros com sinal em relação ao valor justo de cash-and-carry", "Sem dividendos, sem custos de transação e com capitalização discreta anual", "Erro de precificação zero significa nenhum lucro de arbitragem de cash-and-carry"})
}

// 22. finmath.disc.options_payoffs

func genOptionsPayoffsKP1(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := maxf(float64(s-k), 0)
	ans := fmt2(payoff)
	q := fmt.Sprintf("No vencimento, uma ação é negociada a %d dólares e uma opção de compra europeia tem strike %d dólares. Qual é o payoff da call por ação em dólares, arredondado para 2 casas decimais?", s, k)
	ex := fmt.Sprintf("O payoff da call é $\\max(S_T-K,0) = \\max(%d-%d,0) = %s$ dólares.", s, k, ans)
	return mkProblem(cid, "opt_call_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD por ação", "Payoff de call europeia no vencimento", "Payoff no vencimento antes do prêmio e dos custos de transação", "Calls fora do dinheiro pagam zero; calls dentro do dinheiro pagam o valor intrínseco"})
}

func genOptionsPayoffsKP2(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := maxf(float64(k-s), 0)
	ans := fmt2(payoff)
	q := fmt.Sprintf("No vencimento, uma ação é negociada a %d dólares e uma opção de venda europeia tem strike %d dólares. Qual é o payoff da put por ação em dólares, arredondado para 2 casas decimais?", s, k)
	ex := fmt.Sprintf("O payoff da put é $\\max(K-S_T,0) = \\max(%d-%d,0) = %s$ dólares.", k, s, ans)
	return mkProblem(cid, "opt_put_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD por ação", "Payoff de put europeia no vencimento", "Payoff no vencimento antes do prêmio e dos custos de transação", "Puts fora do dinheiro pagam zero; puts dentro do dinheiro pagam o strike menos a ação"})
}

func genOptionsPayoffsKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := math.Abs(float64(s - k))
	ans := fmt2(payoff)
	q := fmt.Sprintf("Um investidor mantém uma straddle comprada composta por uma call e uma put com o mesmo preço de exercício de %d dólares. No vencimento, a ação é negociada a %d dólares. Qual é o payoff total por ação em dólares, arredondado para 2 casas decimais?", k, s)
	ex := fmt.Sprintf("Uma straddle comprada paga $\\max(S_T-K,0)+\\max(K-S_T,0)=|S_T-K|=|%d-%d|=%s$ dólares.", s, k, ans)
	return mkProblem(cid, "opt_straddle_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD por ação", "Payoff da straddle comprada no vencimento", "Uma call comprada e uma put comprada com mesmo preço de exercício e vencimento", "No preço de exercício a straddle paga zero; afastar-se em qualquer direção aumenta o payoff"})
}

// 23. finmath.disc.put_call_parity

func genPutCallParityKP1(cid string, kp int) generator.Problem {
	c := limit(3, 20)
	k := limit(60, 140)
	s := limit(40, 120)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	p := float64(c) + float64(k)*df - float64(s)
	for p <= 0.5 {
		k += 15
		p = float64(c) + float64(k)*df - float64(s)
	}
	ans := fmt2(p)
	q := fmt.Sprintf("Uma call europeia com preço de exercício de %d dólares é negociada a %d dólares. O preço da ação é %d dólares, a taxa anual é %d por cento e o vencimento é de %d anos com capitalização anual. Qual é o preço da put europeia sem arbitragem em dólares, arredondado para 2 casas decimais?", k, c, s, rPct, t)
	ex := fmt.Sprintf("A paridade put-call dá $p = c + K/(1+r)^T - S = %d + %d(1+%d/100)^{-%d} - %d = %s$ dólares.", c, k, rPct, t, s, ans)
	return mkProblem(cid, "pcp_put_from_call", kp, q, ans, ex, map[string]string{
		"c": itoa(c), "K": itoa(k), "S": itoa(s), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Paridade put-call europeia com desconto discreto anual", "Opções europeias sobre ação que não paga dividendos com um vencimento", "Com volatilidade zero e taxa zero, a paridade se reduz à igualdade dos valores intrínsecos"})
}

func genPutCallParityKP2(cid string, kp int) generator.Problem {
	p := limit(3, 20)
	k := limit(60, 140)
	s := limit(40, 120)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	c := float64(p) + float64(s) - float64(k)*df
	for c <= 0.5 {
		s += 15
		c = float64(p) + float64(s) - float64(k)*df
	}
	ans := fmt2(c)
	q := fmt.Sprintf("Uma put europeia com preço de exercício de %d dólares é negociada a %d dólares. O preço da ação é %d dólares, a taxa anual é %d por cento e o vencimento é de %d anos com capitalização anual. Qual é o preço da call europeia sem arbitragem em dólares, arredondado para 2 casas decimais?", k, p, s, rPct, t)
	ex := fmt.Sprintf("A paridade put-call dá $c = p + S - K/(1+r)^T = %d + %d - %d(1+%d/100)^{-%d} = %s$ dólares.", p, s, k, rPct, t, ans)
	return mkProblem(cid, "pcp_call_from_put", kp, q, ans, ex, map[string]string{
		"p": itoa(p), "K": itoa(k), "S": itoa(s), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Preço da call europeia implícito pela paridade put-call", "Opções europeias sobre ação que não paga dividendos com desconto anual", "Quando o preço de exercício descontado excede o preço à vista, a call ainda satisfaz o limite inferior"})
}

func genPutCallParityKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	bound := maxf(float64(s)-float64(k)*df, 0)
	ans := fmt2(bound)
	q := fmt.Sprintf("Uma ação que não paga dividendos é negociada a %d dólares e uma call europeia tem preço de exercício de %d dólares com %d anos até o vencimento. A taxa anual é %d por cento com capitalização anual. Qual é o limite inferior sem arbitragem para o preço da call em dólares, arredondado para 2 casas decimais?", s, k, t, rPct)
	ex := fmt.Sprintf("O limite inferior da call é $\\max(S-K/(1+r)^T,0) = \\max(%d-%d(1+%d/100)^{-%d},0) = %s$ dólares.", s, k, rPct, t, ans)
	return mkProblem(cid, "pcp_call_lower_bound", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Limite inferior sem arbitragem para uma call europeia", "Ação que não paga dividendos e desconto discreto anual", "Calls muito fora do dinheiro têm limite inferior zero; calls muito dentro do dinheiro são negociadas próximas do valor intrínseco"})
}

// 24. finmath.disc.one_step_binomial

func binomParams() (rPct int, uStr, dStr string, u, d float64) {
	rPct = limit(2, 8)
	uStr = pickStr([]string{"1.20", "1.25", "1.30", "1.40", "1.50"})
	dStr = pickStr([]string{"0.70", "0.75", "0.80", "0.85", "0.90", "0.95"})
	u = mustFloat(uStr)
	d = mustFloat(dStr)
	return
}

func genOneStepBinomialKP1(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d) * 100.0
	ans := fmt2(p)
	q := fmt.Sprintf("Um modelo binomial de um passo tem taxa anual de %d por cento, fator de alta %s e fator de baixa %s. Qual é a probabilidade neutra ao risco do estado de alta em porcentagem, arredondada para 2 casas decimais?", rPct, uStr, dStr)
	ex := fmt.Sprintf("A probabilidade neutra ao risco satisfaz $p u+(1-p)d=1+r$, então $p = \\frac{1+%d/100-%s}{%s-%s} = %s$ como decimal, o que equivale a %s por cento.", rPct, dStr, uStr, dStr, fmt4((1.0+r-d)/(u-d)), ans)
	return mkProblem(cid, "bin_risk_neutral_prob", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"percent", "Probabilidade neutra ao risco em um modelo binomial de um passo", "Limites sem arbitragem d < 1+r < u com taxa constante", "Se 1+r é igual a d, a probabilidade de alta é zero; se é igual a u, é 100 por cento"})
}

func genOneStepBinomialKP2(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	k := limit(50, 150)
	uStr := pickStr([]string{"1.20", "1.25", "1.30", "1.40", "1.50"})
	dStr := pickStr([]string{"0.70", "0.75", "0.80", "0.85", "0.90", "0.95"})
	u := mustFloat(uStr)
	d := mustFloat(dStr)
	cu := maxf(float64(s)*u-float64(k), 0)
	cd := maxf(float64(s)*d-float64(k), 0)
	delta := (cu - cd) / (float64(s) * (u - d))
	ans := fmt4(delta)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e uma call de um passo tem preço de exercício de %d dólares. O fator de alta é %s e o fator de baixa é %s. Qual é o delta replicante da call, arredondado para 4 casas decimais?", s, k, uStr, dStr)
	ex := fmt.Sprintf("A call paga $%s$ no estado de alta e $%s$ no estado de baixa. O delta replicante é $\\frac{%s-%s}{%d(%s-%s)} = %s$.", fmt2(cu), fmt2(cd), fmt2(cu), fmt2(cd), s, uStr, dStr, ans)
	return mkProblem(cid, "bin_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "u": uStr, "d": dStr,
	}, finMeta{"ações por opção", "Delta replicante de um passo para uma call europeia", "Movimento binomial de dois estados da ação com preço de exercício conhecido", "O delta está entre zero e um; calls muito fora do dinheiro têm delta próximo de zero"})
}

func genOneStepBinomialKP3(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	k := limit(50, 150)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d)
	cu := maxf(float64(s)*u-float64(k), 0)
	cd := maxf(float64(s)*d-float64(k), 0)
	c := (p*cu + (1.0-p)*cd) / (1.0 + r)
	ans := fmt2(c)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e uma call europeia de um passo tem preço de exercício de %d dólares. A taxa anual é %d por cento com fator de alta %s e fator de baixa %s. Qual é o preço da call em dólares, arredondado para 2 casas decimais?", s, k, rPct, uStr, dStr)
	ex := fmt.Sprintf("A probabilidade neutra ao risco é $p=\\frac{1+%d/100-%s}{%s-%s}$. Com payoffs $%s$ e $%s$, o preço é $\\frac{p(%s)+(1-p)(%s)}{1+%d/100} = %s$ dólares.", rPct, dStr, uStr, dStr, fmt2(cu), fmt2(cd), fmt2(cu), fmt2(cd), rPct, ans)
	return mkProblem(cid, "bin_option_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Preço de opção binomial neutro ao risco de um passo", "Mercado completo de dois estados com uma ação e um título livre de risco", "Quando a opção está muito fora do dinheiro, seu preço se aproxima de zero"})
}

// 25. finmath.disc.risk_neutral

func genRiskNeutralKP1(cid string, kp int) generator.Problem {
	rPct := limit(1, 8)
	pPct := limit(20, 80)
	vu := limit(50, 150)
	vd := limit(20, 100)
	p := float64(pPct) / 100.0
	v := (p*float64(vu) + (1.0-p)*float64(vd)) / (1.0 + float64(rPct)/100.0)
	ans := fmt2(v)
	q := fmt.Sprintf("Um título paga %d dólares em um ano com probabilidade neutra ao risco de %d por cento e %d dólares caso contrário. A taxa livre de risco anual é %d por cento. Qual é o seu preço hoje em dólares, arredondado para 2 casas decimais?", vu, pPct, vd, rPct)
	ex := fmt.Sprintf("A precificação neutra ao risco desconta o payoff esperado: $V_0 = \\frac{%d/100\\times %d+(1-%d/100)\\times %d}{1+%d/100} = %s$ dólares.", pPct, vu, pPct, vd, rPct, ans)
	return mkProblem(cid, "rn_discounted_expectation", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "pPct": itoa(pPct), "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "Payoff esperado descontado neutro ao risco", "Título de dois estados em período único com probabilidade neutra ao risco conhecida", "À taxa zero o preço é igual ao payoff esperado neutro ao risco"})
}

func genRiskNeutralKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	g := 1.0 + float64(rPct)/100.0
	qPct := (float64(s0)*g - float64(sd)) / float64(su-sd) * 100.0
	ans := fmt2(qPct)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares. Em um período ela valerá %d dólares no estado de alta ou %d dólares no estado de baixa. A taxa livre de risco anual é %d por cento. Qual é a probabilidade neutra ao risco do estado de alta em porcentagem, arredondada para 2 casas decimais?", s0, su, sd, rPct)
	ex := fmt.Sprintf("A neutralidade ao risco exige $q(%d)+(1-q)(%d)=%d(1+%d/100)$. Resolvendo, obtém-se $q = \\frac{%s-%d}{%d-%d} = %s$ como decimal, que equivale a %s por cento.", su, sd, s0, rPct, fmt2(float64(s0)*g), sd, su, sd, fmt4((float64(s0)*g-float64(sd))/float64(su-sd)), ans)
	return mkProblem(cid, "rn_prob_from_prices", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct),
	}, finMeta{"percent", "Probabilidade neutra ao risco implícita pelos estados da ação", "Mercado completo de dois estados sem arbitragem e com probabilidades de estado positivas", "Aumentar o preço de alta reduz a probabilidade neutra ao risco exigida para o estado de alta"})
}

func genRiskNeutralKP3(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d)
	price := p / (1.0 + r)
	ans := fmt4(price)
	q := fmt.Sprintf("Um modelo binomial de um passo tem taxa anual de %d por cento, fator de alta %s e fator de baixa %s. Qual é o preço hoje de um título digital que paga 1 dólar no estado de alta e zero caso contrário, arredondado para 4 casas decimais?", rPct, uStr, dStr)
	ex := fmt.Sprintf("A probabilidade neutra ao risco de alta é $p=\\frac{1+%d/100-%s}{%s-%s}$. Um título digital que paga 1 no estado de alta custa $p/(1+%d/100) = %s$ dólares.", rPct, dStr, uStr, dStr, rPct, ans)
	return mkProblem(cid, "rn_digital_price", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Preço neutro ao risco de um título digital de um passo", "Mercado binomial completo de dois estados com fatores de alta e de baixa conhecidos", "O preço digital fica entre zero e um e aumenta com a probabilidade neutra ao risco de alta"})
}

// 26. finmath.disc.multi_step_binomial

func genMultiStepBinomialKP1(cid string, kp int) generator.Problem {
	sigmaPct := limit(10, 50)
	n := pickInt([]int{4, 12, 52, 252})
	u := math.Exp(float64(sigmaPct) / 100.0 * math.Sqrt(1.0/float64(n)))
	ans := fmt4(u)
	q := fmt.Sprintf("Uma árvore binomial de Cox-Ross-Rubinstein corresponde a uma volatilidade anual de %d por cento usando %d passos por ano. Qual é o fator de alta de um passo, arredondado para 4 casas decimais?", sigmaPct, n)
	ex := fmt.Sprintf("O fator de alta CRR é $u=e^{\\sigma\\sqrt{\\Delta t}}$ com $\\Delta t=1/%d$, logo $u=e^{%d/100\\times\\sqrt{1/%d}} = %s$.", n, sigmaPct, n, ans)
	return mkProblem(cid, "msb_crr_up", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "n": itoa(n),
	}, finMeta{"multiplier", "Fator de alta de Cox-Ross-Rubinstein a partir da volatilidade lognormal", "Limite de passos pequenos em que os retornos logarítmicos da ação têm a volatilidade anual dada", "À medida que os passos por ano aumentam, o fator de alta se aproxima de um"})
}

func genMultiStepBinomialKP2(cid string, kp int) generator.Problem {
	s := limit(80, 120)
	k := limit(80, 120)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	suu := float64(s) * u * u
	sud := float64(s) * u * d
	sdd := float64(s) * d * d
	cuu := maxf(suu-float64(k), 0)
	cud := maxf(sud-float64(k), 0)
	cdd := maxf(sdd-float64(k), 0)
	price := (q*q*cuu + 2.0*q*(1.0-q)*cud + (1.0-q)*(1.0-q)*cdd) / math.Pow(1.0+r, 2)
	ans := fmt2(price)
	qtext := fmt.Sprintf("Uma árvore binomial de dois passos começa com preço da ação de %d dólares. Cada passo tem fator de alta %s e fator de baixa %s com uma taxa anual de %d por cento. Uma call europeia tem strike de %d dólares e vence após dois passos. Qual é o preço da call em dólares, arredondado para 2 casas decimais?", s, uStr, dStr, rPct, k)
	ex := fmt.Sprintf("A probabilidade neutra ao risco é $q=\\frac{1+%d/100-%s}{%s-%s}$. Os payoffs terminais são $%s$, $%s$ e $%s$. Descontando a esperança neutra ao risco por $(1+%d/100)^2$ obtém-se %s dólares.", rPct, dStr, uStr, dStr, fmt2(cuu), fmt2(cud), fmt2(cdd), rPct, ans)
	return mkProblem(cid, "msb_two_step_call", kp, qtext, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Preço de call binomial recombinante de dois passos", "Fatores de alta e de baixa constantes com indução retroativa", "Um limite de um passo é recuperado quando resta apenas um passo; árvores mais profundas convergem para Black-Scholes"})
}

func genMultiStepBinomialKP3(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	prob := q * q * 100.0
	ans := fmt2(prob)
	qtext := fmt.Sprintf("Uma árvore binomial de dois passos tem taxa anual de %d por cento, fator de alta %s e fator de baixa %s. Qual é a probabilidade neutra ao risco de que a ação termine no nó alta-alta após dois passos, em porcentagem arredondada para 2 casas decimais?", rPct, uStr, dStr)
	ex := fmt.Sprintf("Cada passo tem probabilidade neutra ao risco de alta $q=\\frac{1+%d/100-%s}{%s-%s}$. A independência entre os passos dá $q^2 = %s$, que equivale a %s por cento.", rPct, dStr, uStr, dStr, fmt4(q*q), ans)
	return mkProblem(cid, "msb_up_up_prob_pct", kp, qtext, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"percent", "Probabilidade neutra ao risco do nó terminal alta-alta", "Dois passos binomiais independentes com probabilidade neutra ao risco constante", "A probabilidade de alta-alta tende a zero quando a probabilidade de alta tende a zero"})
}

// 27. finmath.disc.ftap_first

func genFTAPFirstKP1(cid string, kp int) generator.Problem {
	psiUStr := pickStr([]string{"0.40", "0.42", "0.44", "0.46", "0.48"})
	psiDStr := pickStr([]string{"0.40", "0.42", "0.44", "0.46", "0.48"})
	psiU := mustFloat(psiUStr)
	psiD := mustFloat(psiDStr)
	if psiU+psiD > 0.98 {
		psiD = 0.40
		psiDStr = "0.40"
	}
	rate := (1.0/(psiU+psiD) - 1.0) * 100.0
	ans := fmt2(rate)
	q := fmt.Sprintf("Um modelo de um período sem arbitragem tem preços de estado de Arrow-Debreu positivos %s para o estado de alta e %s para o estado de baixa. Qual é a taxa livre de risco anual implícita em porcentagem, arredondada para 2 casas decimais?", psiUStr, psiDStr)
	ex := fmt.Sprintf("O preço do título de cupom zero é $\\psi_u+\\psi_d = %s+%s$. Portanto $1+r = 1/(%s+%s)$ e $r = %s$ por cento.", psiUStr, psiDStr, psiUStr, psiDStr, ans)
	return mkProblem(cid, "ftap1_implied_rate", kp, q, ans, ex, map[string]string{
		"psiU": psiUStr, "psiD": psiDStr,
	}, finMeta{"por cento ao ano", "Taxa livre de risco implícita por preços de estado positivos", "Mercado completo de um período e dois estados com preços de estado estritamente positivos", "Preços de estado que somam um dão taxa livre de risco zero"})
}

func genFTAPFirstKP2(cid string, kp int) generator.Problem {
	psiUStr := pickStr([]string{"0.30", "0.35", "0.40", "0.45"})
	psiDStr := pickStr([]string{"0.30", "0.35", "0.40", "0.45"})
	psiU := mustFloat(psiUStr)
	psiD := mustFloat(psiDStr)
	vu := limit(20, 150)
	vd := limit(20, 150)
	price := psiU*float64(vu) + psiD*float64(vd)
	ans := fmt2(price)
	q := fmt.Sprintf("Um título de um período paga %d dólares no estado de alta e %d dólares no estado de baixa. Os preços de estado de Arrow-Debreu são %s e %s. Qual é o preço livre de arbitragem hoje em dólares, arredondado para 2 casas decimais?", vu, vd, psiUStr, psiDStr)
	ex := fmt.Sprintf("A precificação por preços de estado soma os preços de estado vezes os payoffs: $V_0 = %s\\times %d + %s\\times %d = %s$ dólares.", psiUStr, vu, psiDStr, vd, ans)
	return mkProblem(cid, "ftap1_state_price", kp, q, ans, ex, map[string]string{
		"psiU": psiUStr, "psiD": psiDStr, "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "Precificação por preços de estado de um payoff de dois estados", "Preços de estado positivos que satisfazem a condição de não arbitragem", "Payoff constante igual ao inverso da soma dos preços de estado precifica esse constante vezes o fator de desconto"})
}

func genFTAPFirstKP3(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	g := 1.0 + float64(rPct)/100.0
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	q := (float64(s0)*g - float64(sd)) / float64(su-sd)
	vu := limit(10, 80)
	vd := limit(10, 80)
	fair := (q*float64(vu) + (1.0-q)*float64(vd)) / g
	price := limit(10, 90)
	mis := float64(price) - fair
	ans := fmt2(mis)
	qtext := fmt.Sprintf("Uma ação é negociada a %d dólares e se move para %d dólares ou %d dólares em um período. A taxa anual é %d por cento. Um derivativo que paga %d dólares no estado de alta e %d dólares no estado de baixa é negociado a %d dólares. Qual é a precificação incorreta com sinal, preço de mercado menos preço livre de arbitragem, em dólares arredondada para 2 casas decimais?", s0, su, sd, rPct, vu, vd, price)
	ex := fmt.Sprintf("A probabilidade neutra ao risco é $q=\\frac{%d(1+%d/100)-%d}{%d-%d}$. O preço livre de arbitragem é $\\frac{q\\times %d+(1-q)\\times %d}{1+%d/100} = %s$ dólares. Mercado menos valor justo é $%d-%s = %s$ dólares.", s0, rPct, sd, su, sd, vu, vd, rPct, fmt2(fair), price, fmt2(fair), ans)
	return mkProblem(cid, "ftap1_mispricing", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct), "Vu": itoa(vu), "Vd": itoa(vd), "P": itoa(price),
	}, finMeta{"USD", "Precificação incorreta com sinal do derivativo a partir do primeiro teorema fundamental", "Mercado completo de um período sem arbitragem nos ativos primitivos", "Precificação incorreta zero significa que o derivativo é negociado ao seu preço neutro ao risco único"})
}

// 28. finmath.disc.ftap_second

func genFTAPSecondKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	c := limit(1, 20)
	d := limit(1, 20)
	rank := 2
	if a*d-b*c == 0 {
		rank = 1
	}
	ans := itoa(rank)
	q := fmt.Sprintf("Um mercado de dois estados tem dois ativos. O ativo 1 paga %d dólares no estado de alta e %d dólares no estado de baixa. O ativo 2 paga %d dólares no estado de alta e %d dólares no estado de baixa. Qual é o posto dessa matriz de payoffs dois por dois?", a, b, c, d)
	ex := fmt.Sprintf("A matriz de payoffs tem determinante $%d\\times %d-%d\\times %d = %d$. Um determinante não nulo dá posto 2 e um determinante nulo dá posto 1, então o posto é %s.", a, d, b, c, a*d-b*c, ans)
	return mkProblem(cid, "ftap2_payoff_rank", kp, q, ans, ex, map[string]string{
		"a": itoa(a), "b": itoa(b), "c": itoa(c), "d": itoa(d),
	}, finMeta{"rank", "Posto de uma matriz de payoffs de dois estados e dois ativos", "Dois ativos primitivos em dois estados sem hipótese de payoff nulo", "Posto 2 significa que todo título de dois estados é replicável; posto 1 deixa uma direção não hedgeável"})
}

func genFTAPSecondKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	g := 1.0 + float64(rPct)/100.0
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	qPct := (float64(s0)*g - float64(sd)) / float64(su-sd) * 100.0
	ans := fmt2(qPct)
	q := fmt.Sprintf("Um mercado de dois estados tem uma ação negociada a %d dólares que paga %d dólares no estado de alta e %d dólares no estado de baixa, junto com um título livre de risco rendendo %d por cento. Como o mercado é completo, a medida neutra ao risco é única. Qual é a sua probabilidade do estado de alta em por cento, arredondada para 2 casas decimais?", s0, su, sd, rPct)
	ex := fmt.Sprintf("A completude fixa a probabilidade neutra ao risco única a partir de $q(%d)+(1-q)(%d)=%d(1+%d/100)$, dando $q=%s$, que é igual a %s por cento.", su, sd, s0, rPct, fmt4((float64(s0)*g-float64(sd))/float64(su-sd)), ans)
	return mkProblem(cid, "ftap2_unique_q", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct),
	}, finMeta{"percent", "Probabilidade neutra ao risco única em um mercado completo de dois estados", "Dois estados e dois ativos primitivos linearmente independentes", "Adicionar um ativo redundante não altera a probabilidade neutra ao risco única"})
}

func genFTAPSecondKP3(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct, uStr, dStr, u, d := binomParams()
	vu := limit(20, 150)
	vd := limit(20, 150)
	su := float64(s0) * u
	sd := float64(s0) * d
	delta := (float64(vu) - float64(vd)) / (su - sd)
	bond := (float64(vu) - delta*su) / (1.0 + float64(rPct)/100.0)
	ans := fmt2(bond)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares com fator de alta %s, fator de baixa %s e taxa anual %d por cento. Um derivativo paga %d dólares no estado de alta e %d dólares no estado de baixa. Na carteira de replicação única que contém delta ações da ação e uma posição de título B, qual é B em dólares, arredondado para 2 casas decimais?", s0, uStr, dStr, rPct, vu, vd)
	ex := fmt.Sprintf("A replicação dá $\\Delta = \\frac{%d-%d}{%d(%s-%s)}$. A posição de título satisfaz $B(1+%d/100)=%d-\\Delta S_0 u$, então $B = %s$ dólares.", vu, vd, s0, uStr, dStr, rPct, vu, ans)
	return mkProblem(cid, "ftap2_replicating_bond", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "u": uStr, "d": dStr, "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "Posição de título na carteira de replicação única", "Mercado completo de dois estados com uma ação e um título livre de risco", "Um derivativo linear na ação replica com posição de título zero"})
}

// 29. finmath.disc.american_options

func genAmericanOptionsKP1(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	k := limit(80, 140)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	cont := (q*maxf(float64(k)-float64(s0)*u, 0) + (1.0-q)*maxf(float64(k)-float64(s0)*d, 0)) / (1.0 + r)
	exer := maxf(float64(k-s0), 0)
	val := maxf(exer, cont)
	ans := fmt2(val)
	qtext := fmt.Sprintf("Uma árvore binomial de um passo tem preço da ação %d dólares, taxa anual %d por cento, fator de alta %s e fator de baixa %s. Uma put americana tem strike %d dólares e vence após um passo. Qual é o seu valor hoje em dólares, arredondado para 2 casas decimais?", s0, rPct, uStr, dStr, k)
	ex := fmt.Sprintf("A probabilidade neutra ao risco é $q=\\frac{1+%d/100-%s}{%s-%s}$. O valor de continuação é $%s$ dólares e o exercício imediato é $%s$ dólares, então o valor americano é $\\max(%s,%s) = %s$ dólares.", rPct, dStr, uStr, dStr, fmt2(cont), fmt2(exer), fmt2(exer), fmt2(cont), ans)
	return mkProblem(cid, "amer_put_one_step", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Valor de uma put americana de um passo via parada ótima", "Árvore de dois estados com exercício permitido no tempo zero", "Se a continuação excede o exercício imediato, a put é mantida; caso contrário, é exercida antecipadamente"})
}

func genAmericanOptionsKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	k := limit(80, 140)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	cont := (q*maxf(float64(s0)*u-float64(k), 0) + (1.0-q)*maxf(float64(s0)*d-float64(k), 0)) / (1.0 + r)
	exer := maxf(float64(s0-k), 0)
	val := maxf(exer, cont)
	ans := fmt2(val)
	qtext := fmt.Sprintf("Uma árvore binomial de um passo tem preço da ação %d dólares, taxa anual %d por cento, fator de alta %s e fator de baixa %s. Uma call americana sobre uma ação que não paga dividendos tem strike %d dólares e vence após um passo. Qual é o seu valor hoje em dólares, arredondado para 2 casas decimais?", s0, rPct, uStr, dStr, k)
	ex := fmt.Sprintf("A probabilidade neutra ao risco é $q=\\frac{1+%d/100-%s}{%s-%s}$. O valor de continuação é $%s$ dólares e o exercício imediato é $%s$ dólares. Para uma ação que não paga dividendos, o valor da call americana é igual ao valor europeu de %s dólares.", rPct, dStr, uStr, dStr, fmt2(cont), fmt2(exer), ans)
	return mkProblem(cid, "amer_call_one_step", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Valor de uma call americana de um passo sem dividendos", "Árvore de dois estados e ação subjacente que não paga dividendos", "Com taxas positivas e sem dividendos, o exercício antecipado de uma call nunca é ótimo"})
}

func genAmericanOptionsKP3(cid string, kp int) generator.Problem {
	s := limit(70, 130)
	k := limit(70, 130)
	intrinsic := int(maxf(float64(k-s), 0))
	price := intrinsic + limit(1, 30)
	timeVal := float64(price) - maxf(float64(k-s), 0)
	ans := fmt2(timeVal)
	q := fmt.Sprintf("Uma put americana com preço de exercício de %d dólares é negociada a %d dólares enquanto o preço da ação é de %d dólares. Qual é o valor temporal da opção em dólares, definido como o preço da opção menos o valor intrínseco, arredondado para 2 casas decimais?", k, price, s)
	ex := fmt.Sprintf("O valor intrínseco da put é $\\max(K-S,0) = \\max(%d-%d,0) = %s$ dólares. O valor temporal é $%d-%s = %s$ dólares.", k, s, fmt2(maxf(float64(k-s), 0)), price, fmt2(maxf(float64(k-s), 0)), ans)
	return mkProblem(cid, "amer_time_value", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "P": itoa(price),
	}, finMeta{"USD", "Valor temporal de uma put americana acima do valor intrínseco", "Preço da opção pelo menos igual ao valor intrínseco com valor temporal não negativo", "No vencimento o valor temporal é zero e a opção é igual ao valor intrínseco"})
}

// 30. finmath.disc.discrete_dividends

func genDiscreteDividendsKP1(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	d := limit(1, 15)
	rPct := limit(1, 8)
	f := float64(s)*(1.0+float64(rPct)/100.0) - float64(d)
	ans := fmt2(f)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e pagará um dividendo em dinheiro de %d dólares no final do ano, pouco antes do vencimento de um contrato a termo de um ano. A taxa livre de risco anual é de %d por cento. Qual é o preço a termo em dólares, arredondado para 2 casas decimais?", s, d, rPct)
	ex := fmt.Sprintf("O dividendo é pago no vencimento, então o preço a termo é $F = S(1+r)-D = %d(1+%d/100)-%d = %s$ dólares.", s, rPct, d, ans)
	return mkProblem(cid, "div_forward_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "D": itoa(d), "rPct": itoa(rPct),
	}, finMeta{"USD", "Preço a termo de um ano com um dividendo discreto no vencimento", "Dividendo conhecido e taxa anual constante ao longo de um ano", "Um dividendo maior que os juros acumulados empurra o preço a termo abaixo do preço à vista"})
}

func genDiscreteDividendsKP2(cid string, kp int) generator.Problem {
	d := limit(1, 50)
	rPct := limit(1, 10)
	t := limit(1, 5)
	pv := float64(d) / math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(pv)
	q := fmt.Sprintf("Uma ação pagará um único dividendo de %d dólares em %d anos. A taxa de desconto anual é de %d por cento. Qual é o valor presente desse dividendo em dólares, arredondado para 2 casas decimais?", d, t, rPct)
	ex := fmt.Sprintf("O valor presente é $PV = D/(1+r)^t = %d/(1+%d/100)^{%d} = %s$ dólares.", d, rPct, t, ans)
	return mkProblem(cid, "div_pv_dividend", kp, q, ans, ex, map[string]string{
		"D": itoa(d), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Valor presente de um único dividendo discreto", "Valor do dividendo e data de pagamento em dinheiro conhecidos com desconto anual", "Taxa de desconto zero resulta em valor presente igual ao dividendo"})
}

func genDiscreteDividendsKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	d := limit(1, 15)
	rPct := limit(1, 8)
	t := limit(1, 4)
	p := limit(3, 20)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	c := float64(p) + float64(s) - (float64(k)+float64(d))*df
	for c <= 0.5 {
		p += 5
		c = float64(p) + float64(s) - (float64(k)+float64(d))*df
	}
	ans := fmt2(c)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e paga um dividendo discreto de %d dólares no vencimento da opção em %d anos. Uma put europeia com preço de exercício de %d dólares é negociada a %d dólares. A taxa anual é de %d por cento com capitalização anual. Qual é o preço da call europeia sem arbitragem em dólares, arredondado para 2 casas decimais?", s, d, t, k, p, rPct)
	ex := fmt.Sprintf("A paridade put-call com o dividendo pago no vencimento é $p+S = c+(K+D)/(1+r)^T$. Logo $c = %d+%d-(%d+%d)(1+%d/100)^{-%d} = %s$ dólares.", p, s, k, d, rPct, t, ans)
	return mkProblem(cid, "div_call_from_parity", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "D": itoa(d), "rPct": itoa(rPct), "T": itoa(t), "p": itoa(p),
	}, finMeta{"USD", "Preço da call europeia a partir da paridade com um dividendo discreto no vencimento", "Dividendo em dinheiro conhecido pago no vencimento da opção e desconto anual", "Sem o dividendo a fórmula se reduz à paridade put-call padrão"})
}
