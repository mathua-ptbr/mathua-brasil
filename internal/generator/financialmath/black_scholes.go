package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func bsParams() (s, k int, rPct, sigmaPct, t int, rf, sigma float64) {
	s = limit(60, 140)
	k = limit(60, 140)
	rPct = limit(1, 8)
	sigmaPct = limit(15, 45)
	t = limit(1, 3)
	return s, k, rPct, sigmaPct, t, float64(rPct) / 100.0, float64(sigmaPct) / 100.0
}

// 31. finmath.bs.gbm

func genGBMKP1(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	muPct := limit(3, 12)
	t := limit(1, 5)
	er := float64(s0) * math.Exp(float64(muPct)/100.0*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e seu retorno esperado com capitalização contínua é de %d por cento ao ano. Sob movimento browniano geométrico, qual é o preço esperado da ação após %d anos em dólares, arredondado para 2 casas decimais?", s0, muPct, t)
	ex := fmt.Sprintf("Para o movimento browniano geométrico $E[S_T] = S_0 e^{\\mu T} = %d e^{%d/100\\times %d} = %s$ dólares.", s0, muPct, t, ans)
	return mkProblem(cid, "gbm_expected_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "muPct": itoa(muPct), "T": itoa(t),
	}, finMeta{"USD", "Preço esperado do movimento browniano geométrico sob o drift físico", "Drift e volatilidade constantes com preço da ação lognormal", "Quando T é zero, o preço esperado é igual ao preço atual"})
}

func genGBMKP2(cid string, kp int) generator.Problem {
	muPct := limit(5, 12)
	sigmaPct := limit(10, 30)
	t := limit(1, 5)
	mean := (float64(muPct) - 0.5*float64(sigmaPct)*float64(sigmaPct)/100.0) * float64(t)
	ans := fmt2(mean)
	q := fmt.Sprintf("Um movimento browniano geométrico tem drift aritmético de %d por cento e volatilidade de %d por cento ao ano. Qual é o retorno logarítmico esperado com capitalização contínua ao longo de %d anos em por cento, arredondado para 2 casas decimais?", muPct, sigmaPct, t)
	ex := fmt.Sprintf("Sob o movimento browniano geométrico, $\\ln(S_T/S_0)$ tem média $(\\mu-\\frac{1}{2}\\sigma^2)T$. Em por cento, isso é $(%d-\\frac{1}{2}\\times %d^2/100)\\times %d = %s$ por cento.", muPct, sigmaPct, t, ans)
	return mkProblem(cid, "gbm_log_mean_pct", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Média do retorno logarítmico lognormal ao longo do horizonte T", "Movimento browniano geométrico com drift aritmético e volatilidade constantes", "Volatilidade zero faz o retorno logarítmico esperado ser igual ao drift aritmético vezes T"})
}

func genGBMKP3(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	muPct := limit(5, 12)
	sigmaPct := limit(10, 30)
	t := limit(1, 4)
	median := float64(s0) * math.Exp((float64(muPct)/100.0-0.5*math.Pow(float64(sigmaPct)/100.0, 2))*float64(t))
	ans := fmt2(median)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares. Sob movimento browniano geométrico com drift de %d por cento e volatilidade de %d por cento ao ano, qual é o preço mediano da ação após %d anos em dólares, arredondado para 2 casas decimais?", s0, muPct, sigmaPct, t)
	ex := fmt.Sprintf("A mediana de um preço lognormal é $S_0 e^{(\\mu-\\frac{1}{2}\\sigma^2)T} = %d e^{(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d} = %s$ dólares.", s0, muPct, sigmaPct, t, ans)
	return mkProblem(cid, "gbm_median_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Preço mediano lognormal sob movimento browniano geométrico", "Drift e volatilidade constantes ao longo do horizonte", "Volatilidade zero faz a mediana ser igual à trajetória exponencial determinística"})
}

// 32. finmath.bs.pde_derivation

func genBS_PDEKP1(cid string, kp int) generator.Problem {
	contracts := limit(1, 50)
	delta, deltaStr := decimalChoice(3, 8)
	shares := float64(contracts) * 100.0 * delta
	ans := fmt2(shares)
	q := fmt.Sprintf("Uma posição vendida em %d contratos de opção de compra, cada um cobrindo 100 ações, tem delta da opção %s por ação. Quantas ações devem ser compradas para fazer o hedge delta da posição, arredondado para 2 casas decimais?", contracts, deltaStr)
	ex := fmt.Sprintf("Cada contrato precisa de $100\\Delta$ ações, então o hedge é $%d\\times 100\\times %s = %s$ ações.", contracts, deltaStr, ans)
	return mkProblem(cid, "bspde_hedge_shares", kp, q, ans, ex, map[string]string{
		"N": itoa(contracts), "delta": deltaStr,
	}, finMeta{"shares", "Número de ações no hedge delta com contratos de opção de 100 ações", "Rebalanceamento contínuo e delta da opção linear no preço atual", "Um delta de um exige uma ação por ação da opção; o hedge delta elimina o risco de preço de primeira ordem"})
}

func genBS_PDEKP2(cid string, kp int) generator.Problem {
	v := limit(50, 150)
	delta, deltaStr := decimalChoice(3, 8)
	s := limit(50, 150)
	rPct := limit(1, 8)
	carry := float64(rPct) / 100.0 * (float64(v) - delta*float64(s))
	ans := fmt2(carry)
	q := fmt.Sprintf("Uma opção tem valor %d dólares, delta %s e a ação subjacente é negociada a %d dólares. A taxa livre de risco anual é de %d por cento. Na EDP de Black-Scholes, teta mais um meio sigma ao quadrado S ao quadrado gama é igual a r vezes V menos delta vezes S; qual é esse termo de carregamento em dólares, arredondado para 2 casas decimais?", v, deltaStr, s, rPct)
	ex := fmt.Sprintf("O termo de carregamento é $r(V-\\Delta S) = %d/100\\times(%d-%s\\times %d) = %s$ dólares.", rPct, v, deltaStr, s, ans)
	return mkProblem(cid, "bspde_carry_term", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "delta": deltaStr, "S": itoa(s), "rPct": itoa(rPct),
	}, finMeta{"USD por ano", "Termo de carregamento de financiamento na EDP de Black-Scholes", "Carteira autofinanciada com hedge delta sob taxa constante", "A taxa zero, o termo de carregamento se anula; um hedge financiado pela venda de ações muda de sinal"})
}

func genBS_PDEKP3(cid string, kp int) generator.Problem {
	sigmaPct := limit(15, 45)
	s := limit(50, 150)
	gammaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04"})
	sigma := float64(sigmaPct) / 100.0
	gamma := mustFloat(gammaStr)
	term := 0.5 * sigma * sigma * float64(s*s) * gamma
	ans := fmt2(term)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares com volatilidade de %d por cento. Uma opção tem gama %s. Qual é o termo de convexidade um meio sigma ao quadrado S ao quadrado gama na EDP de Black-Scholes, em dólares por ano arredondado para 2 casas decimais?", s, sigmaPct, gammaStr)
	ex := fmt.Sprintf("O termo de convexidade é $\\frac{1}{2}\\sigma^2 S^2 \\Gamma = \\frac{1}{2}(%d/100)^2\\times %d^2\\times %s = %s$ dólares por ano.", sigmaPct, s, gammaStr, ans)
	return mkProblem(cid, "bspde_convexity_term", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "S": itoa(s), "gamma": gammaStr,
	}, finMeta{"USD por ano", "Termo de convexidade gama na EDP de Black-Scholes", "Volatilidade constante e gama da opção positivo", "Com gama zero, o termo de convexidade se anula; maior volatilidade ou gama o aumenta"})
}

// 33. finmath.bs.closed_form

func genBSClosedFormKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	c := float64(s)*normCDF(d1) - float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(c)
	q := fmt.Sprintf("Uma ação que não paga dividendos é negociada a %d dólares. Uma opção de compra europeia tem preço de exercício de %d dólares e %d anos até o vencimento. A taxa livre de risco é de %d por cento e a volatilidade é de %d por cento. Qual é o preço da opção de compra de Black-Scholes em dólares, arredondado para 2 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Com $d_1 = \\frac{\\ln(S/K)+(r+\\frac{1}{2}\\sigma^2)T}{\\sigma\\sqrt{T}} = %s$ e $d_2 = d_1-\\sigma\\sqrt{T} = %s$, o preço da opção de compra é $S N(d_1)-K e^{-rT}N(d_2) = %s$ dólares.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "bs_call_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Preço da opção de compra europeia de Black-Scholes-Merton", "Taxa e volatilidade constantes com ativo subjacente lognormal e sem dividendos", "À medida que a volatilidade se aproxima de zero, o preço se aproxima do valor intrínseco descontado"})
}

func genBSClosedFormKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	p := float64(k)*math.Exp(-r*float64(t))*normCDF(-d2) - float64(s)*normCDF(-d1)
	ans := fmt2(p)
	q := fmt.Sprintf("Uma ação que não paga dividendos é negociada a %d dólares. Uma put europeia tem preço de exercício de %d dólares e %d anos até o vencimento. A taxa livre de risco é de %d por cento e a volatilidade é de %d por cento. Qual é o preço da put de Black-Scholes em dólares, arredondado para 2 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Calculando $d_1=%s$ e $d_2=%s$, a simetria put-call dá $P = K e^{-rT}N(-d_2)-S N(-d_1) = %s$ dólares.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "bs_put_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Preço de uma put europeia de Black-Scholes-Merton", "Taxa e volatilidade constantes com ativo subjacente lognormal e sem dividendos", "À medida que a volatilidade se aproxima de zero, o preço da put se aproxima do valor intrínseco descontado"})
}

func genBSClosedFormKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	ans := fmt4(d1)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e uma opção europeia tem preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o parâmetro d1 de Black-Scholes, arredondado para 4 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("$d_1 = \\frac{\\ln(%d/%d)+(%d/100+\\frac{1}{2}(%d/100)^2)\\times %d}{%d/100\\times\\sqrt{%d}} = %s$.", s, k, rPct, sigmaPct, t, sigmaPct, t, ans)
	return mkProblem(cid, "bs_d1", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"dimensionless", "Parâmetro de moneyness d1 de Black-Scholes", "Taxa e volatilidade constantes com tempo até o vencimento positivo", "No dinheiro com taxa zero, d1 é aproximadamente metade da volatilidade vezes a raiz quadrada de T"})
}

// 34. finmath.bs.girsanov_numeraire

func genGirsanovKP1(cid string, kp int) generator.Problem {
	muPct := limit(6, 15)
	rPct := limit(1, 4)
	sigmaPct := limit(10, 35)
	lambda := float64(muPct-rPct) / float64(sigmaPct)
	ans := fmt2(lambda)
	q := fmt.Sprintf("Uma ação tem retorno esperado de %d por cento, volatilidade de %d por cento e a taxa livre de risco é de %d por cento. Pelo teorema de Girsanov, qual é o preço de mercado do risco, a razão (mu menos r) sobre sigma, arredondado para 2 casas decimais?", muPct, sigmaPct, rPct)
	ex := fmt.Sprintf("O preço de mercado do risco é $\\lambda = \\frac{\\mu-r}{\\sigma} = \\frac{(%d-%d)/100}{%d/100} = %s$.", muPct, rPct, sigmaPct, ans)
	return mkProblem(cid, "girsanov_market_price_risk", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "Preço de mercado do risco de Girsanov", "Drift, volatilidade e taxa constantes no modelo de Black-Scholes", "Quando o retorno esperado é igual à taxa livre de risco, o preço de mercado do risco é zero"})
}

func genGirsanovKP2(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	rPct := limit(1, 8)
	qPct := limit(0, 4)
	t := limit(1, 5)
	er := float64(s0) * math.Exp(float64(rPct-qPct)/100.0*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("Uma ação negociada a %d dólares paga um rendimento de dividendos contínuo de %d por cento. A taxa livre de risco composta continuamente é de %d por cento. Sob a medida neutra ao risco, qual é o preço esperado da ação após %d anos em dólares, arredondado para 2 casas decimais?", s0, qPct, rPct, t)
	ex := fmt.Sprintf("Sob a medida neutra ao risco, o drift com rendimento de dividendos é $r-q$, então $E^Q[S_T] = S_0 e^{(r-q)T} = %d e^{(%d-%d)/100\\times %d} = %s$ dólares.", s0, rPct, qPct, t, ans)
	return mkProblem(cid, "girsanov_rn_expected_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "qPct": itoa(qPct), "T": itoa(t),
	}, finMeta{"USD", "Preço esperado da ação neutro ao risco com rendimento de dividendos", "Mudança de medida para o numerário do mercado monetário", "Quando a taxa é igual ao rendimento de dividendos, o preço esperado permanece no valor à vista"})
}

func genGirsanovKP3(cid string, kp int) generator.Problem {
	lambda, lambdaStr := decimalChoice(1, 8)
	wt := limit(-2, 2)
	t := limit(1, 3)
	zeta := math.Exp(-lambda*float64(wt) - 0.5*lambda*lambda*float64(t))
	ans := fmt4(zeta)
	q := fmt.Sprintf("Um movimento browniano tem valor terminal %d ao longo de %d anos e o preço de mercado do risco é %s. Qual é a densidade de Radon-Nikodym exp(-lambda W menos um meio lambda ao quadrado T), onde W é o valor browniano terminal, arredondada para 4 casas decimais?", wt, t, lambdaStr)
	ex := fmt.Sprintf("A densidade martingal exponencial é $\\zeta_T = e^{-\\lambda W_T-\\frac{1}{2}\\lambda^2 T} = e^{-%s\\times %d-\\frac{1}{2}\\times %s^2\\times %d} = %s$.", lambdaStr, wt, lambdaStr, t, ans)
	return mkProblem(cid, "girsanov_rn_density", kp, q, ans, ex, map[string]string{
		"lambda": lambdaStr, "WT": itoa(wt), "T": itoa(t),
	}, finMeta{"density", "Densidade de Radon-Nikodym de Girsanov no horizonte T", "Preço de mercado do risco constante com um movimento browniano unidimensional", "Quando o preço de mercado do risco é zero, a densidade é identicamente um"})
}

// 35. finmath.bs.delta_gamma

func genDeltaGammaKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	delta := normCDF(d1)
	ans := fmt4(delta)
	q := fmt.Sprintf("Uma call europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu delta de Black-Scholes, arredondado para 4 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O delta da call é $\\Delta = N(d_1)$ onde $d_1=%s$, resultando no delta %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_call_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"ações por opção", "Delta de uma call europeia de Black-Scholes", "Taxa e volatilidade constantes sem dividendos", "Calls profundamente dentro do dinheiro se aproximam de delta um; calls profundamente fora do dinheiro se aproximam de zero"})
}

func genDeltaGammaKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	gamma := normPDF(d1) / (float64(s) * sigma * math.Sqrt(float64(t)))
	ans := fmt4(gamma)
	q := fmt.Sprintf("Uma call europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu gama de Black-Scholes, arredondado para 4 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O gama é $\\Gamma = N'(d_1)/(S\\sigma\\sqrt{T})$ com $d_1=%s$, resultando no gama %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_gamma", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"1/USD", "Gama de uma call europeia de Black-Scholes", "Taxa e volatilidade constantes com tempo até o vencimento positivo", "O gama é maior próximo do dinheiro e decai à medida que o vencimento se aproxima"})
}

func genDeltaGammaKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	delta := normCDF(d1) - 1.0
	ans := fmt4(delta)
	q := fmt.Sprintf("Uma put europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu delta de Black-Scholes, arredondado para 4 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O delta da put é igual ao delta da call menos um: $\\Delta_p = N(d_1)-1$ com $d_1=%s$, resultando em %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_put_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"ações por opção", "Delta de put europeia de Black-Scholes", "Taxa e volatilidade constantes sem dividendos", "O delta da put está entre menos um e zero e é igual ao delta da call menos um"})
}

// 36. finmath.bs.vega_theta_rho

func genVegaThetaRhoKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	vega := float64(s) * normPDF(d1) * math.Sqrt(float64(t))
	ans := fmt2(vega)
	q := fmt.Sprintf("Uma call europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu vega de Black-Scholes por unidade de volatilidade em dólares, arredondado para 2 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O vega é $\\nu = S N'(d_1)\\sqrt{T}$ com $d_1=%s$, resultando em %s dólares por unidade de volatilidade.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_vega", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD por unidade de volatilidade", "Vega de call europeia de Black-Scholes", "Taxa e volatilidade constantes sem dividendos", "O vega atinge o pico próximo do dinheiro e aumenta com o tempo até o vencimento"})
}

func genVegaThetaRhoKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	theta := -float64(s)*normPDF(d1)*sigma/(2.0*math.Sqrt(float64(t))) - r*float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(theta)
	q := fmt.Sprintf("Uma call europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu theta de Black-Scholes por ano em dólares, arredondado para 2 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O theta da call é $-\\frac{S N'(d_1)\\sigma}{2\\sqrt{T}}-rK e^{-rT}N(d_2)$ com $d_1=%s$ e $d_2=%s$, resultando em %s dólares por ano.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "greeks_call_theta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD por ano", "Theta de call europeia de Black-Scholes", "Taxa e volatilidade constantes sem dividendos", "O theta é tipicamente negativo para uma call comprada e torna-se mais negativo próximo do vencimento"})
}

func genVegaThetaRhoKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d2 := d2Value(float64(s), float64(k), r, sigma, float64(t))
	rho := float64(k) * float64(t) * math.Exp(-r*float64(t)) * normCDF(d2)
	ans := fmt2(rho)
	q := fmt.Sprintf("Uma call europeia é escrita sobre uma ação negociada a %d dólares com preço de exercício de %d dólares, %d anos até o vencimento, taxa livre de risco de %d por cento e volatilidade de %d por cento. Qual é o seu rho de Black-Scholes por unidade de taxa em dólares, arredondado para 2 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("O rho da call é $\\rho = K T e^{-rT}N(d_2)$ com $d_2=%s$, resultando em %s dólares por unidade de taxa.", fmt4(d2), ans)
	return mkProblem(cid, "greeks_call_rho", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD por unidade de taxa", "Rho de call europeia de Black-Scholes", "Taxa e volatilidade constantes sem dividendos", "O rho da call é positivo e aumenta com o tempo até o vencimento e com o preço de exercício"})
}

// 37. finmath.bs.delta_gamma_hedging

func genDeltaGammaHedgingKP1(cid string, kp int) generator.Problem {
	gh := pickInt([]int{20, 25, 40, 50})
	mult := limit(1, 10)
	gp := gh * mult
	dp := limit(20, 200)
	dh := limit(10, 60)
	contracts := -gp / gh
	shares := -(dp + contracts*dh)
	ans := fmt2(float64(shares))
	q := fmt.Sprintf("Uma carteira tem delta de %d ações e gama de %d. Uma opção de hedge tem delta de %d ações por contrato e gama de %d por contrato. Após escolher contratos de opção para tornar o gama da carteira zero, quantas ações do ativo subjacente devem ser negociadas para completar o hedge delta-gama, arredondado para 2 casas decimais?", dp, gp, dh, gh)
	ex := fmt.Sprintf("A neutralidade de gama requer $%d+n\\times %d=0$, então $n=%d$ contratos. O delta restante é $%d+(%d)\\times %d = %d$ ações, então a negociação de ações é $-%d = %s$ ações.", gp, gh, contracts, dp, contracts, dh, dp+contracts*dh, dp+contracts*dh, ans)
	return mkProblem(cid, "dgh_shares_after_gamma_hedge", kp, q, ans, ex, map[string]string{
		"Dp": itoa(dp), "Gp": itoa(gp), "Dh": itoa(dh), "Gh": itoa(gh),
	}, finMeta{"shares", "Negociação de ações no hedge delta-gama após posição de opção neutra em gama", "Gregas da carteira conhecidas e gama da opção de hedge diferente de zero", "Se a posição com hedge de gama já tem delta zero, a negociação de ações é zero"})
}

func genDeltaGammaHedgingKP2(cid string, kp int) generator.Problem {
	gp := limit(100, 2000)
	gh := limit(20, 200)
	contracts := -float64(gp) / float64(gh)
	ans := fmt2(contracts)
	q := fmt.Sprintf("Uma carteira tem gama %d e um contrato de opção de hedge tem gama %d. Quantos contratos de opção, com um valor negativo denotando uma posição vendida, tornam o gama total zero? Arredonde para 2 casas decimais.", gp, gh)
	ex := fmt.Sprintf("A neutralidade de gama requer $n = -G_p/G_h = -%d/%d = %s$ contratos.", gp, gh, ans)
	return mkProblem(cid, "dgh_gamma_contracts", kp, q, ans, ex, map[string]string{
		"Gp": itoa(gp), "Gh": itoa(gh),
	}, finMeta{"contracts", "Número de contratos de opção para neutralidade de gama", "Única opção de hedge com gama positivo por contrato", "Um gama de carteira zero requer zero contratos de hedge"})
}

func genDeltaGammaHedgingKP3(cid string, kp int) generator.Problem {
	dp := limit(50, 250)
	n := limit(1, 20)
	delta, deltaStr := decimalChoice(2, 8)
	net := float64(dp) - float64(n)*100.0*delta
	ans := fmt2(net)
	q := fmt.Sprintf("Uma carteira tem delta de %d ações. Um investidor vende %d contratos de opção de compra, cada um cobrindo 100 ações com delta de %s por ação. Qual é o delta líquido da carteira em ações após a posição vendida em call, arredondado para 2 casas decimais?", dp, n, deltaStr)
	ex := fmt.Sprintf("Cada contrato de call vendida contribui com $-100\\Delta$ ações de delta. O delta líquido é $%d-%d\\times 100\\times %s = %s$ ações.", dp, n, deltaStr, ans)
	return mkProblem(cid, "dgh_net_delta", kp, q, ans, ex, map[string]string{
		"Dp": itoa(dp), "N": itoa(n), "delta": deltaStr,
	}, finMeta{"shares", "Delta líquido da carteira após vender contratos de call", "Aproximação linear de delta com multiplicador de contrato de 100 ações", "Vender calls suficientes pode tornar o delta da carteira negativo"})
}

// 38. finmath.bs.implied_volatility

func genImpliedVolKP1(cid string, kp int) generator.Problem {
	sigma0Pct := limit(18, 42)
	vega := limit(10, 50)
	move := limit(-15, 15)
	priceDiff := round2(float64(-vega) * (float64(move) / 10.0) / 100.0)
	sigma1 := float64(sigma0Pct) - 100.0*priceDiff/float64(vega)
	ans := fmt2(sigma1)
	q := fmt.Sprintf("Uma opção europeia tem uma volatilidade inicial de Black-Scholes de %d por cento, o preço de mercado excede o preço do modelo em %s dólares e o vega é %d dólares por unidade de volatilidade. Usando um passo de Newton sigma_new = sigma_old menos diferença de preço sobre vega, qual é a volatilidade atualizada em porcentagem, arredondada para 2 casas decimais?", sigma0Pct, fmt2(priceDiff), vega)
	ex := fmt.Sprintf("Uma atualização de Newton dá $\\sigma_{new} = %d - 100\\times\\frac{%s}{%d} = %s$ por cento, porque a mudança percentual da volatilidade é cem vezes a mudança decimal da volatilidade.", sigma0Pct, fmt2(priceDiff), vega, ans)
	return mkProblem(cid, "iv_newton_step", kp, q, ans, ex, map[string]string{
		"sigma0Pct": itoa(sigma0Pct), "priceDiff": fmt2(priceDiff), "vega": itoa(vega),
	}, finMeta{"percent", "Um passo de Newton-Raphson em direção à volatilidade implícita", "Aproximação linear local do vega em torno da volatilidade atual", "Diferença de preço nula deixa a volatilidade inalterada; a convergência é quadrática perto da raiz"})
}

func genImpliedVolKP2(cid string, kp int) generator.Problem {
	putVol := limit(15, 45)
	callVol := limit(10, 40)
	skew := float64(putVol - callVol)
	ans := fmt2(skew)
	q := fmt.Sprintf("Para um dado vencimento, a volatilidade implícita da put de 25 deltas é %d por cento e a volatilidade implícita da call de 25 deltas é %d por cento. Qual é o skew de volatilidade definido como volatilidade da put menos volatilidade da call em pontos percentuais, arredondado para 2 casas decimais?", putVol, callVol)
	ex := fmt.Sprintf("O skew é $\\sigma_{put}-\\sigma_{call} = %d-%d = %s$ pontos percentuais.", putVol, callVol, ans)
	return mkProblem(cid, "iv_smile_skew", kp, q, ans, ex, map[string]string{
		"volPutPct": itoa(putVol), "volCallPct": itoa(callVol),
	}, finMeta{"pontos percentuais", "Skew de volatilidade como volatilidade implícita da put menos a da call", "Mesmo vencimento e convenção de delta para ambas as cotações de opção", "Um smile simétrico tem skew zero; volatilidade da put maior dá skew positivo"})
}

func genImpliedVolKP3(cid string, kp int) generator.Problem {
	putVol := limit(15, 45)
	atmVol := limit(12, 40)
	callVol := limit(15, 45)
	butterfly := 0.5*float64(putVol+callVol) - float64(atmVol)
	ans := fmt2(butterfly)
	q := fmt.Sprintf("A volatilidade implícita da put de 25 deltas é %d por cento, a volatilidade implícita at-the-money é %d por cento e a volatilidade implícita da call de 25 deltas é %d por cento. Qual é o butterfly spread definido como a média das volatilidades das asas menos a volatilidade at-the-money em pontos percentuais, arredondado para 2 casas decimais?", putVol, atmVol, callVol)
	ex := fmt.Sprintf("O butterfly é $\\frac{\\sigma_{put}+\\sigma_{call}}{2}-\\sigma_{atm} = \\frac{%d+%d}{2}-%d = %s$ pontos percentuais.", putVol, callVol, atmVol, ans)
	return mkProblem(cid, "iv_smile_butterfly", kp, q, ans, ex, map[string]string{
		"volPutPct": itoa(putVol), "volATMPct": itoa(atmVol), "volCallPct": itoa(callVol),
	}, finMeta{"pontos percentuais", "Medida de convexidade do butterfly do smile de volatilidade", "Volatilidades implícitas cotadas com vencimento e deltas das asas correspondentes", "Volatilidade das asas igual à volatilidade at-the-money dá butterfly zero"})
}

// 39. finmath.bs.feynman_kac

func genFeynmanKacKP1(cid string, kp int) generator.Problem {
	rPct := limit(1, 10)
	t := limit(1, 10)
	price := 100.0 * math.Exp(-float64(rPct)/100.0*float64(t))
	ans := fmt2(price)
	q := fmt.Sprintf("Um título de cupom zero livre de risco de default paga 100 dólares em %d anos. A taxa livre de risco composta continuamente é %d por cento. Pela representação de Feynman-Kac da EDP do título, qual é o preço do título hoje em dólares, arredondado para 2 casas decimais?", t, rPct)
	ex := fmt.Sprintf("O preço do título é o payoff terminal descontado $P(0,T) = E^Q[e^{-rT}\\times 100] = 100e^{-%d/100\\times %d} = %s$ dólares.", rPct, t, ans)
	return mkProblem(cid, "fk_zero_bond_price", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Preço de título de cupom zero como esperança de Feynman-Kac", "Taxa curta constante e payoff terminal livre de default", "A taxa zero o preço do título é igual ao valor de face; vencimento maior reduz o preço"})
}

func genFeynmanKacKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d2 := d2Value(float64(s), float64(k), r, sigma, float64(t))
	price := math.Exp(-r*float64(t)) * normCDF(d2)
	ans := fmt4(price)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares. Uma call digital cash-or-nothing paga 1 dólar se a ação terminar acima do strike de %d dólares após %d anos. A taxa livre de risco é %d por cento e a volatilidade é %d por cento. Qual é o preço da call digital em dólares, arredondado para 4 casas decimais?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("A esperança de Feynman-Kac do payoff digital descontado é $e^{-rT}Q(S_T>K) = e^{-rT}N(d_2)$ com $d_2=%s$, resultando em %s dólares.", fmt4(d2), ans)
	return mkProblem(cid, "fk_digital_call", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Call digital cash-or-nothing via Feynman-Kac", "Movimento browniano geométrico neutro ao risco com taxa e volatilidade constantes", "Digital deep in-the-money se aproxima do fator de desconto; deep out-of-the-money se aproxima de zero"})
}

func genFeynmanKacKP3(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	rPct := limit(1, 8)
	sigmaPct := limit(10, 35)
	t := limit(1, 5)
	meanLog := math.Log(float64(s0)) + (float64(rPct)/100.0-0.5*math.Pow(float64(sigmaPct)/100.0, 2))*float64(t)
	ans := fmt4(meanLog)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares. Sob a medida neutra ao risco, a taxa composta continuamente é %d por cento e a volatilidade é %d por cento. Qual é o logaritmo esperado do preço da ação após %d anos, arredondado para 4 casas decimais?", s0, rPct, sigmaPct, t)
	ex := fmt.Sprintf("Sob movimento browniano geométrico neutro ao risco, $E^Q[\\ln S_T] = \\ln S_0+(r-\\frac{1}{2}\\sigma^2)T = \\ln %d+(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d = %s$.", s0, rPct, sigmaPct, t, ans)
	return mkProblem(cid, "fk_expected_log_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"log USD", "Logaritmo esperado do preço neutro ao risco via Feynman-Kac", "Movimento browniano geométrico com taxa neutra ao risco e volatilidade constantes", "Volatilidade zero faz o logaritmo esperado do preço ser igual ao log do preço à vista mais a taxa vezes T"})
}

// 40. finmath.bs.merton_dividends

func mertonD1D2(s, k, r, q, sigma, t float64) (float64, float64) {
	vol := sigma * math.Sqrt(t)
	d1 := (math.Log(s/k) + (r-q+0.5*sigma*sigma)*t) / vol
	return d1, d1 - vol
}

func genMertonDividendsKP1(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	rPct := limit(1, 8)
	qPct := limit(1, 4)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	q := float64(qPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), r, q, sigma, float64(t))
	c := float64(s)*math.Exp(-q*float64(t))*normCDF(d1) - float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(c)
	qtext := fmt.Sprintf("Uma ação é negociada a %d dólares e paga um dividend yield contínuo de %d por cento. Uma call europeia tem strike de %d dólares e %d anos até o vencimento. A taxa livre de risco é %d por cento e a volatilidade é %d por cento. Qual é o preço da call de Merton com dividend yield em dólares, arredondado para 2 casas decimais?", s, qPct, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("A fórmula de Merton usa $d_1=%s$ e $d_2=%s$ com drift $r-q$, resultando em $C = S e^{-qT}N(d_1)-K e^{-rT}N(d_2) = %s$ dólares.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "merton_call_price", kp, qtext, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "qPct": itoa(qPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Call europeia de Merton com dividend yield contínuo", "Taxa, dividend yield e volatilidade constantes com ação lognormal", "Quando o dividend yield é igual à taxa livre de risco, a call se comporta como uma call sobre um ativo sem dividendos com taxa zero"})
}

func gkParams() (s, k, rdPct, rfPct, sigmaPct, t int) {
	s = limit(60, 140)
	k = limit(60, 140)
	rdPct = limit(2, 8)
	rfPct = limit(1, 5)
	sigmaPct = limit(10, 35)
	t = limit(1, 3)
	return
}

func genMertonDividendsKP2(cid string, kp int) generator.Problem {
	s, k, rdPct, rfPct, sigmaPct, t := gkParams()
	rd := float64(rdPct) / 100.0
	rf := float64(rfPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), rd, rf, sigma, float64(t))
	c := float64(s)*math.Exp(-rf*float64(t))*normCDF(d1) - float64(k)*math.Exp(-rd*float64(t))*normCDF(d2)
	ans := fmt2(c)
	q := fmt.Sprintf("A taxa de câmbio à vista é de %d unidades de moeda doméstica por unidade estrangeira. Uma call de Garman-Kohlhagen tem strike %d, taxa doméstica %d por cento, taxa estrangeira %d por cento, volatilidade %d por cento e vencimento %d anos. Qual é o preço da call em unidades de moeda doméstica, arredondado para 2 casas decimais?", s, k, rdPct, rfPct, sigmaPct, t)
	ex := fmt.Sprintf("Garman-Kohlhagen trata a taxa estrangeira como um rendimento de dividendos: $d_1=%s$ e $d_2=%s$, então $C = S e^{-r_f T}N(d_1)-K e^{-r_d T}N(d_2) = %s$.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "gk_fx_call_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rdPct": itoa(rdPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"moeda doméstica", "Preço de call de câmbio de Garman-Kohlhagen", "Taxas doméstica e estrangeira constantes com taxa de câmbio lognormal", "Taxas doméstica e estrangeira iguais reduzem a fórmula a Black-Scholes com rendimento de dividendos zero"})
}

func genMertonDividendsKP3(cid string, kp int) generator.Problem {
	s, k, rdPct, rfPct, sigmaPct, t := gkParams()
	rd := float64(rdPct) / 100.0
	rf := float64(rfPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), rd, rf, sigma, float64(t))
	p := float64(k)*math.Exp(-rd*float64(t))*normCDF(-d2) - float64(s)*math.Exp(-rf*float64(t))*normCDF(-d1)
	ans := fmt2(p)
	q := fmt.Sprintf("A taxa de câmbio à vista é de %d unidades de moeda doméstica por unidade estrangeira. Uma put de Garman-Kohlhagen tem strike %d, taxa doméstica %d por cento, taxa estrangeira %d por cento, volatilidade %d por cento e vencimento %d anos. Qual é o preço da put em unidades de moeda doméstica, arredondado para 2 casas decimais?", s, k, rdPct, rfPct, sigmaPct, t)
	ex := fmt.Sprintf("Com $d_1=%s$ e $d_2=%s$, o preço da put de câmbio é $P = K e^{-r_d T}N(-d_2)-S e^{-r_f T}N(-d_1) = %s$.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "gk_fx_put_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rdPct": itoa(rdPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"moeda doméstica", "Preço de put de câmbio de Garman-Kohlhagen", "Taxas doméstica e estrangeira constantes com taxa de câmbio lognormal", "Uma put de câmbio satisfaz a paridade put-call com os dois títulos livres de risco"})
}
