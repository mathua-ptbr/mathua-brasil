package financialmath

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func decimalChoice(lo, hi int) (float64, string) {
	// One decimal place between lo and hi tenths.
	t := limit(lo, hi)
	return float64(t) / 10.0, fmt.Sprintf("%.1f", float64(t)/10.0)
}

func decimalChoice2(lo, hi int) (float64, string) {
	// Two decimal places between lo and hi hundredths.
	t := limit(lo, hi)
	return float64(t) / 100.0, fmt.Sprintf("%.2f", float64(t)/100.0)
}

func mustFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// 11. finmath.port.return_risk

func genReturnRiskKP1(cid string, kp int) generator.Problem {
	w1Pct := limit(10, 90)
	r1Pct := limit(2, 12)
	r2Pct := limit(2, 12)
	er := (float64(w1Pct)*float64(r1Pct) + float64(100-w1Pct)*float64(r2Pct)) / 100.0
	ans := fmt2(er)
	q := fmt.Sprintf("Uma carteira coloca %d por cento da riqueza no ativo 1 com retorno esperado de %d por cento e o restante no ativo 2 com retorno esperado de %d por cento. Qual é o retorno esperado da carteira em por cento, arredondado para 2 casas decimais?", w1Pct, r1Pct, r2Pct)
	ex := fmt.Sprintf("O retorno esperado ponderado dá $E[R_p] = \\frac{%d}{100}(%d)+\\frac{%d}{100}(%d) = %s$ por cento.", w1Pct, r1Pct, 100-w1Pct, r2Pct, ans)
	return mkProblem(cid, "port_expected_return", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "r1Pct": itoa(r1Pct), "r2Pct": itoa(r2Pct),
	}, finMeta{"percent", "Retorno esperado da carteira como média ponderada", "Dois ativos com retornos esperados conhecidos e pesos totalmente investidos", "Os pesos somam um; retornos iguais dão à carteira o mesmo retorno esperado"})
}

func genReturnRiskKP2(cid string, kp int) generator.Problem {
	w1Pct := limit(10, 90)
	s1Pct := limit(5, 30)
	s2Pct := limit(5, 30)
	rhoPct := limit(-40, 80)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	variance := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	vol := math.Sqrt(variance) * 100.0
	ans := fmt2(vol)
	q := fmt.Sprintf("Uma carteira mantém %d por cento no ativo 1 e o restante no ativo 2. As volatilidades dos ativos são %d por cento e %d por cento e a correlação entre eles é %d por cento. Qual é a volatilidade da carteira em por cento, arredondada para 2 casas decimais?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("A variância da carteira é $w_1^2\\sigma_1^2+w_2^2\\sigma_2^2+2w_1w_2\\rho\\sigma_1\\sigma_2$, que com $w_2=%d/100$ dá volatilidade %s por cento.", 100-w1Pct, ans)
	return mkProblem(cid, "port_volatility", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent", "Volatilidade de carteira de dois ativos a partir da matriz de covariância", "Pesos constantes e segundos momentos com correlação no intervalo válido", "Correlação de menos um pode fazer a volatilidade se anular para os pesos certos; vol zero é o limite"})
}

func genReturnRiskKP3(cid string, kp int) generator.Problem {
	s1Pct := limit(5, 30)
	s2Pct := limit(5, 30)
	rhoPct := limit(-40, 80)
	cov := float64(rhoPct) * float64(s1Pct) * float64(s2Pct) / 100.0
	ans := fmt2(cov)
	q := fmt.Sprintf("Dois ativos têm volatilidades %d por cento e %d por cento e correlação %d por cento. Qual é a covariância entre eles em por cento ao quadrado, arredondada para 2 casas decimais?", s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("A covariância é igual a $\\rho\\sigma_1\\sigma_2$, então em unidades de por cento ao quadrado $%d/100\\times %d\\times %d = %s$.", rhoPct, s1Pct, s2Pct, ans)
	return mkProblem(cid, "port_covariance", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"por cento ao quadrado", "Covariância a partir de volatilidades e correlação", "Variâncias finitas com correlação entre menos um e um", "Correlação zero dá covariância zero; correlação perfeita dá o produto das volatilidades"})
}

// 12. finmath.port.mean_variance

func genMeanVarianceKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(15, 25)
	s2Pct := limit(s1Pct, 30)
	rhoPct := limit(0, 50)
	s1 := float64(s1Pct)
	s2 := float64(s2Pct)
	rho := float64(rhoPct) / 100.0
	denom := s1*s1 + s2*s2 - 2.0*rho*s1*s2
	w1 := (s2*s2 - rho*s1*s2) / denom * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("Dois ativos têm volatilidades %d por cento e %d por cento e correlação %d por cento. Qual peso em por cento no ativo 1 dá a carteira de variância mínima global desses dois ativos com pesos apenas comprados, arredondado para 2 casas decimais?", s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("O peso de variância mínima é $w_1^* = \\frac{\\sigma_2^2-\\rho\\sigma_1\\sigma_2}{\\sigma_1^2+\\sigma_2^2-2\\rho\\sigma_1\\sigma_2} = %s$ como decimal, então o peso percentual é %s.", fmt4((s2*s2-rho*s1*s2)/denom), ans)
	return mkProblem(cid, "mv_minvar_weight", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent", "Peso de variância mínima global de dois ativos", "Dois ativos de risco com limites apenas comprados satisfeitos pelos parâmetros", "Se as volatilidades são iguais e a correlação é zero, o peso é 50 por cento"})
}

func genMeanVarianceKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	spread := limit(4, 10)
	muPct := rfPct + spread
	sigmaPct := limit(16, 30)
	a := limit(4, 10)
	w := (float64(spread) / 100.0) / (float64(a) * math.Pow(float64(sigmaPct)/100.0, 2)) * 100.0
	ans := fmt2(w)
	q := fmt.Sprintf("Um ativo de risco tem retorno esperado de %d por cento e volatilidade de %d por cento, enquanto a taxa livre de risco é %d por cento. Um investidor tem aversão ao risco média-variância %d. Qual é o peso ótimo da carteira no ativo de risco em por cento, arredondado para 2 casas decimais?", muPct, sigmaPct, rfPct, a)
	ex := fmt.Sprintf("Maximizar $w(\\mu-r_f)-\\frac{1}{2}A w^2\\sigma^2$ dá $w^* = \\frac{\\mu-r_f}{A\\sigma^2} = \\frac{%d/100}{%d\\times(%d/100)^2} = %s$ como decimal, que é igual a %s por cento.", spread, a, sigmaPct, fmt4(w/100.0), ans)
	return mkProblem(cid, "mv_optimal_weight_cra", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Peso ótimo em ativo de risco sem restrições com média-variância", "Utilidade quadrática com excesso de retorno esperado e variância conhecidos", "Excesso de retorno zero resulta em peso zero; maior aversão ao risco reduz o peso"})
}

func genMeanVarianceKP3(cid string, kp int) generator.Problem {
	wPct := limit(20, 80)
	rfPct := limit(1, 4)
	spread := limit(4, 12)
	muPct := rfPct + spread
	sigmaPct := limit(10, 30)
	a := limit(2, 10)
	w := float64(wPct) / 100.0
	utilPct := w*float64(muPct) + (1.0-w)*float64(rfPct) - 0.5*float64(a)*w*w*float64(sigmaPct)*float64(sigmaPct)/100.0
	ans := fmt2(utilPct)
	q := fmt.Sprintf("Uma carteira aloca %d por cento em um ativo de risco com retorno esperado de %d por cento e volatilidade de %d por cento e o restante em um ativo livre de risco com rendimento de %d por cento. Com aversão ao risco média-variância %d, qual é a utilidade equivalente de certeza em por cento, arredondada para 2 casas decimais?", wPct, muPct, sigmaPct, rfPct, a)
	ex := fmt.Sprintf("O objetivo $w\\mu+(1-w)r_f-\\frac{1}{2}Aw^2\\sigma^2$ avaliado em unidades percentuais resulta em $%s$ por cento.", ans)
	return mkProblem(cid, "mv_utility", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "muPct": itoa(muPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Objetivo equivalente de certeza média-variância", "Ativo único de risco mais ativo livre de risco com utilidade quadrática", "No peso ótimo a utilidade é maximizada; com peso zero em risco ela é igual à taxa livre de risco"})
}

// 13. finmath.port.efficient_frontier

func genEfficientFrontierKP1(cid string, kp int) generator.Problem {
	wPct := limit(20, 90)
	rfPct := limit(1, 4)
	muPct := rfPct + limit(4, 12)
	er := float64(rfPct) + float64(wPct)/100.0*float64(muPct-rfPct)
	ans := fmt2(er)
	q := fmt.Sprintf("Uma linha de alocação de capital combina um ativo livre de risco com rendimento de %d por cento com uma carteira tangente com retorno esperado de %d por cento. Se um investidor aloca %d por cento da riqueza na carteira tangente, qual é o retorno esperado da carteira em por cento, arredondado para 2 casas decimais?", rfPct, muPct, wPct)
	ex := fmt.Sprintf("Ao longo da linha de alocação de capital $E[R] = r_f + w(\\mu-r_f) = %d + \\frac{%d}{100}(%d-%d) = %s$ por cento.", rfPct, wPct, muPct, rfPct, ans)
	return mkProblem(cid, "ef_cal_return", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "rfPct": itoa(rfPct), "muPct": itoa(muPct),
	}, finMeta{"percent", "Separação em dois fundos ao longo da linha de alocação de capital", "Taxa livre de risco abaixo do retorno esperado da tangente com pesos entre zero e um", "Alocação total no ativo livre de risco resulta na taxa livre de risco; alocação total na tangente resulta em seu retorno esperado"})
}

func genEfficientFrontierKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	muPct := rfPct + limit(5, 12)
	targetPct := limit(rfPct+1, muPct-1)
	y := float64(targetPct-rfPct) / float64(muPct-rfPct) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("Um ativo livre de risco rende %d por cento e uma carteira tangente tem retorno esperado de %d por cento. Qual porcentagem da riqueza deve ser alocada na carteira tangente para atingir um retorno esperado alvo de %d por cento, arredondada para 2 casas decimais?", rfPct, muPct, targetPct)
	ex := fmt.Sprintf("A separação em dois fundos exige $r_f + y(\\mu-r_f) = R$, então $y = \\frac{%d-%d}{%d-%d} = %s$ como decimal, o que equivale a %s por cento.", targetPct, rfPct, muPct, rfPct, fmt4(float64(targetPct-rfPct)/float64(muPct-rfPct)), ans)
	return mkProblem(cid, "ef_two_fund_weight", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "muPct": itoa(muPct), "targetPct": itoa(targetPct),
	}, finMeta{"percent", "Peso da separação em dois fundos para um retorno esperado alvo", "O alvo está entre a taxa livre de risco e o retorno da tangente", "Alvo igual à taxa livre de risco resulta em peso zero; igual à tangente resulta em 100 por cento"})
}

func genEfficientFrontierKP3(cid string, kp int) generator.Problem {
	yPct := limit(20, 90)
	sigmaPct := limit(8, 30)
	vol := float64(yPct) / 100.0 * float64(sigmaPct)
	ans := fmt2(vol)
	q := fmt.Sprintf("Uma carteira tangente tem volatilidade de %d por cento e o ativo livre de risco tem volatilidade zero. Se um investidor aloca %d por cento da riqueza na carteira tangente, qual é a volatilidade da carteira em por cento, arredondada para 2 casas decimais?", sigmaPct, yPct)
	ex := fmt.Sprintf("Com volatilidade zero do ativo livre de risco, a volatilidade da linha de alocação de capital é $\\sigma_p = y\\sigma_t = \\frac{%d}{100}\\times %d = %s$ por cento.", yPct, sigmaPct, ans)
	return mkProblem(cid, "ef_cal_volatility", kp, q, ans, ex, map[string]string{
		"yPct": itoa(yPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"percent", "Volatilidade da carteira de dois fundos na linha de alocação de capital", "O ativo livre de risco tem volatilidade zero e nenhuma restrição de empréstimo altera a fórmula", "Alocação zero resulta em volatilidade zero; alocação de 100 por cento resulta na volatilidade da tangente"})
}

// 14. finmath.port.capm

func genCAPMKP1(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	rmPct := rfPct + limit(4, 10)
	beta, betaStr := decimalChoice(5, 16)
	er := float64(rfPct) + beta*float64(rmPct-rfPct)
	ans := fmt2(er)
	q := fmt.Sprintf("A taxa livre de risco é %d por cento, o retorno esperado do mercado é %d por cento e um ativo tem beta %s. De acordo com o modelo de precificação de ativos de capital, qual é o retorno esperado do ativo em por cento, arredondado para 2 casas decimais?", rfPct, rmPct, betaStr)
	ex := fmt.Sprintf("O CAPM fornece $E[R_i] = r_f + \\beta(E[R_m]-r_f) = %d + %s(%d-%d) = %s$ por cento.", rfPct, betaStr, rmPct, rfPct, ans)
	return mkProblem(cid, "capm_expected_return", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "rmPct": itoa(rmPct), "beta": betaStr,
	}, finMeta{"percent", "Modelo de precificação de ativos de capital com um único fator de mercado", "Retornos esperados de um período com beta e prêmio de mercado dados", "Beta zero resulta na taxa livre de risco; beta um resulta no retorno esperado do mercado"})
}

func genCAPMKP2(cid string, kp int) generator.Problem {
	cov := limit(30, 180)
	varMkt := limit(100, 400)
	beta := float64(cov) / float64(varMkt)
	ans := fmt2(beta)
	q := fmt.Sprintf("Um ativo tem covariância com o mercado de %d por cento ao quadrado e a variância da carteira de mercado é %d por cento ao quadrado. Qual é seu beta de mercado, arredondado para 2 casas decimais?", cov, varMkt)
	ex := fmt.Sprintf("O beta de mercado é $\\beta = \\frac{Cov(R_i,R_m)}{Var(R_m)} = \\frac{%d}{%d} = %s$.", cov, varMkt, ans)
	return mkProblem(cid, "capm_beta", kp, q, ans, ex, map[string]string{
		"covPct2": itoa(cov), "varMktPct2": itoa(varMkt),
	}, finMeta{"dimensionless", "Beta de mercado como covariância dividida pela variância do mercado", "Relação linear de fator único entre os excessos de retorno do ativo e do mercado", "Covariância igual à variância do mercado resulta em beta um; covariância zero resulta em beta zero"})
}

func genCAPMKP3(cid string, kp int) generator.Problem {
	riPct := limit(4, 15)
	rfPct := limit(1, 4)
	rmPct := rfPct + limit(4, 10)
	beta, betaStr := decimalChoice(5, 16)
	alpha := float64(riPct) - (float64(rfPct) + beta*float64(rmPct-rfPct))
	ans := fmt2(alpha)
	q := fmt.Sprintf("Um ativo retornou %d por cento no período. A taxa livre de risco foi %d por cento, o retorno do mercado foi %d por cento e o beta do ativo é %s. Qual é o alfa de Jensen em por cento, arredondado para 2 casas decimais?", riPct, rfPct, rmPct, betaStr)
	ex := fmt.Sprintf("O retorno previsto pelo CAPM é $%d+%s(%d-%d)$ por cento. O alfa de Jensen é $%d - [%d+%s(%d-%d)] = %s$ por cento.", rfPct, betaStr, rmPct, rfPct, riPct, rfPct, betaStr, rmPct, rfPct, ans)
	return mkProblem(cid, "capm_alpha", kp, q, ans, ex, map[string]string{
		"riPct": itoa(riPct), "rfPct": itoa(rfPct), "rmPct": itoa(rmPct), "beta": betaStr,
	}, finMeta{"percent", "Alfa de Jensen em relação à linha do mercado de títulos", "Retorno realizado de período único comparado ao retorno exigido pelo CAPM", "Retorno realizado igual à previsão do CAPM resulta em alfa zero"})
}

// 15. finmath.port.sharpe_sortino

func genSharpeSortinoKP1(cid string, kp int) generator.Problem {
	rPct := limit(4, 20)
	rfPct := limit(1, 5)
	sigmaPct := limit(5, 35)
	ratio := float64(rPct-rfPct) / float64(sigmaPct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Uma carteira obteve retorno de %d por cento com volatilidade de %d por cento. A taxa livre de risco é %d por cento. Qual é o seu índice de Sharpe, arredondado para 2 casas decimais?", rPct, sigmaPct, rfPct)
	ex := fmt.Sprintf("O índice de Sharpe é $\\frac{R_p-r_f}{\\sigma_p} = \\frac{%d-%d}{%d} = %s$.", rPct, rfPct, sigmaPct, ans)
	return mkProblem(cid, "sharpe_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "Excesso de retorno por unidade de volatilidade total", "Excesso de retorno esperado e volatilidade constantes ao longo do horizonte de medição", "Excesso de retorno igual a zero resulta em índice de Sharpe zero"})
}

func genSharpeSortinoKP2(cid string, kp int) generator.Problem {
	rPct := limit(4, 20)
	rfPct := limit(1, 5)
	downsidePct := limit(4, 25)
	ratio := float64(rPct-rfPct) / float64(downsidePct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Uma carteira obteve %d por cento enquanto a taxa livre de risco é %d por cento e o desvio negativo é %d por cento. Qual é o seu índice de Sortino, arredondado para 2 casas decimais?", rPct, rfPct, downsidePct)
	ex := fmt.Sprintf("O índice de Sortino é $\\frac{R_p-r_f}{\\sigma_{down}} = \\frac{%d-%d}{%d} = %s$.", rPct, rfPct, downsidePct, ans)
	return mkProblem(cid, "sortino_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rfPct": itoa(rfPct), "downsidePct": itoa(downsidePct),
	}, finMeta{"dimensionless", "Excesso de retorno por unidade de desvio negativo", "Desvio negativo medido em relação ao retorno-alvo", "Desvio negativo maior reduz o índice; excesso de retorno zero resulta em zero"})
}

func genSharpeSortinoKP3(cid string, kp int) generator.Problem {
	rPct := limit(4, 22)
	rbPct := limit(3, 15)
	tePct := limit(1, 12)
	ratio := float64(rPct-rbPct) / float64(tePct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Um fundo obteve retorno de %d por cento enquanto seu benchmark obteve %d por cento. O erro de rastreamento foi de %d por cento. Qual é o índice de informação, arredondado para 2 casas decimais?", rPct, rbPct, tePct)
	ex := fmt.Sprintf("O índice de informação é $\\frac{R_p-R_b}{TE} = \\frac{%d-%d}{%d} = %s$.", rPct, rbPct, tePct, ans)
	return mkProblem(cid, "information_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rbPct": itoa(rbPct), "tePct": itoa(tePct),
	}, finMeta{"dimensionless", "Retorno ativo por unidade de erro de rastreamento", "Retorno relativo ao benchmark e erro de rastreamento não nulo", "Retorno ativo igual a zero resulta em índice de informação zero"})
}

// 16. finmath.port.apt_factors

func genAPTKP1(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	lam1Pct := limit(1, 6)
	lam2Pct := limit(1, 6)
	b1, b1Str := decimalChoice(4, 16)
	b2, b2Str := decimalChoice(4, 16)
	er := float64(rfPct) + b1*float64(lam1Pct) + b2*float64(lam2Pct)
	ans := fmt2(er)
	q := fmt.Sprintf("Um modelo de precificação por arbitragem de dois fatores tem taxa livre de risco de %d por cento, prêmios de risco dos fatores de %d por cento e %d por cento, além de sensibilidades do ativo %s e %s. Qual é o retorno esperado em por cento, arredondado para 2 casas decimais?", rfPct, lam1Pct, lam2Pct, b1Str, b2Str)
	ex := fmt.Sprintf("O APT fornece $E[R] = r_f + \\beta_1\\lambda_1 + \\beta_2\\lambda_2 = %d + %s\\times %d + %s\\times %d = %s$ por cento.", rfPct, b1Str, lam1Pct, b2Str, lam2Pct, ans)
	return mkProblem(cid, "apt_two_factor", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "lam1Pct": itoa(lam1Pct), "lam2Pct": itoa(lam2Pct), "beta1": b1Str, "beta2": b2Str,
	}, finMeta{"percent", "Modelo linear de precificação por arbitragem de dois fatores", "Carteira bem diversificada sem prêmio de risco idiossincrático", "Sensibilidades fatoriais nulas resultam na taxa livre de risco"})
}

func genAPTKP2(cid string, kp int) generator.Problem {
	wPct := limit(20, 80)
	b1, b1Str := decimalChoice(4, 18)
	b2, b2Str := decimalChoice(4, 18)
	bp := float64(wPct)/100.0*b1 + float64(100-wPct)/100.0*b2
	ans := fmt2(bp)
	q := fmt.Sprintf("Uma carteira coloca %d por cento do seu peso no ativo 1 com beta fatorial %s e o peso restante no ativo 2 com beta fatorial %s. Qual é o beta fatorial da carteira, arredondado para 2 casas decimais?", wPct, b1Str, b2Str)
	ex := fmt.Sprintf("O beta fatorial da carteira é a média ponderada $\\beta_p = \\frac{%d}{100}(%s)+\\frac{%d}{100}(%s) = %s$.", wPct, b1Str, 100-wPct, b2Str, ans)
	return mkProblem(cid, "apt_portfolio_beta", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "beta1": b1Str, "beta2": b2Str,
	}, finMeta{"dimensionless", "Exposição fatorial da carteira como betas ponderados dos ativos", "Modelo fatorial linear com pesos de carteira constantes", "Betas de ativos iguais resultam no mesmo beta de carteira independentemente dos pesos"})
}

func genAPTKP3(cid string, kp int) generator.Problem {
	bA, bAStr := decimalChoice2(100, 600)
	bB, bBStr := decimalChoice2(10, 90)
	wA := -bB / (bA - bB) * 100.0
	ans := fmt2(wA)
	q := fmt.Sprintf("O ativo A tem beta fatorial %s e o ativo B tem beta fatorial %s. Qual peso em por cento no ativo A cria uma carteira de dois ativos fatorialmente neutra, em que um peso negativo denota posição vendida? Arredonde para 2 casas decimais.", bAStr, bBStr)
	ex := fmt.Sprintf("A neutralidade exige $w_A(%s)+(1-w_A)(%s)=0$, então $w_A = \\frac{-%s}{%s-%s} = %s$ como decimal, o que equivale a %s por cento.", bAStr, bBStr, bBStr, bAStr, bBStr, fmt4(-bB/(bA-bB)), ans)
	return mkProblem(cid, "apt_factor_neutral_weight", kp, q, ans, ex, map[string]string{
		"betaA": bAStr, "betaB": bBStr,
	}, finMeta{"percent", "Peso de carteira fatorialmente neutra com posições compradas e vendidas", "Dois ativos com betas fatoriais positivos distintos e venda a descoberto permitida", "Betas iguais tornam a neutralidade exata impossível sem um instrumento adicional"})
}

// 17. finmath.port.utility_risk_aversion

func genUtilityKP1(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	eu := p*math.Log(float64(w1)) + (1.0-p)*math.Log(float64(w2))
	ans := fmt4(eu)
	q := fmt.Sprintf("Uma aposta paga %d dólares com probabilidade de %d por cento e %d dólares caso contrário. Usando utilidade logarítmica natural, qual é a utilidade esperada, arredondada para 4 casas decimais?", w1, pPct, w2)
	ex := fmt.Sprintf("A utilidade esperada é $E[\\ln W] = \\frac{%d}{100}\\ln(%d)+\\frac{%d}{100}\\ln(%d) = %s$.", pPct, w1, 100-pPct, w2, ans)
	return mkProblem(cid, "util_log_expected", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"utils", "Utilidade esperada sob utilidade logarítmica", "Dois resultados de riqueza positivos com probabilidades conhecidas", "Resultados de riqueza iguais reduzem a utilidade esperada ao logaritmo dessa riqueza"})
}

func genUtilityKP2(cid string, kp int) generator.Problem {
	gamma, gammaStr := decimalChoice(10, 40)
	wealth := limit(20, 200)
	ara := gamma / float64(wealth)
	ans := fmt4(ara)
	q := fmt.Sprintf("Um investidor tem coeficiente de aversão relativa ao risco constante %s e riqueza atual de %d dólares. Qual é o coeficiente de aversão absoluta ao risco sob utilidade potência, arredondado para 4 casas decimais?", gammaStr, wealth)
	ex := fmt.Sprintf("Para utilidade potência $A(w) = -u''(w)/u'(w) = \\gamma/w = %s/%d = %s$.", gammaStr, wealth, ans)
	return mkProblem(cid, "util_ara_crra", kp, q, ans, ex, map[string]string{
		"gamma": gammaStr, "wealth": itoa(wealth),
	}, finMeta{"1/USD", "Aversão absoluta ao risco de Arrow-Pratt para utilidade CRRA", "Utilidade potência com aversão relativa ao risco positiva e riqueza positiva", "Maior riqueza reduz a aversão absoluta ao risco enquanto a aversão relativa ao risco permanece constante"})
}

func genUtilityKP3(cid string, kp int) generator.Problem {
	gamma, gammaStr := decimalChoice(10, 40)
	wealth := limit(50, 500)
	sigma := limit(5, 40)
	ara := gamma / float64(wealth)
	premium := 0.5 * ara * float64(sigma*sigma)
	ans := fmt2(premium)
	q := fmt.Sprintf("Um investidor tem aversão relativa ao risco %s e riqueza de %d dólares. Para uma pequena aposta de média zero com desvio padrão de %d dólares, qual é o prêmio de risco de Arrow-Pratt em dólares, arredondado para 2 casas decimais?", gammaStr, wealth, sigma)
	ex := fmt.Sprintf("A aversão absoluta ao risco é $A = %s/%d$. O prêmio de risco de segunda ordem é $\\pi \\approx \\frac{1}{2}A\\sigma^2 = \\frac{1}{2}\\times %s\\times %d^2 = %s$ dólares.", gammaStr, wealth, fmt4(ara), sigma, ans)
	return mkProblem(cid, "util_risk_premium", kp, q, ans, ex, map[string]string{
		"gamma": gammaStr, "wealth": itoa(wealth), "sigma": itoa(sigma),
	}, finMeta{"USD", "Prêmio de risco de pequena aposta de Arrow-Pratt", "Pequena aposta de média zero com utilidade CRRA na riqueza atual", "Volatilidade zero da aposta dá prêmio de risco zero; maior riqueza reduz o prêmio"})
}

// 18. finmath.port.certainty_equivalent

func genCertaintyKP1(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	ce := math.Pow(float64(w1), p) * math.Pow(float64(w2), 1.0-p)
	ans := fmt2(ce)
	q := fmt.Sprintf("Uma aposta paga %d dólares com probabilidade de %d por cento e %d dólares caso contrário. Sob utilidade logarítmica, qual é o equivalente certo em dólares, arredondado para 2 casas decimais?", w1, pPct, w2)
	ex := fmt.Sprintf("O equivalente certo sob utilidade logarítmica é $CE = \\exp(\\frac{%d}{100}\\ln %d + \\frac{%d}{100}\\ln %d) = %d^{%d/100}\\,%d^{%d/100} = %s$ dólares.", pPct, w1, 100-pPct, w2, w1, pPct, w2, 100-pPct, ans)
	return mkProblem(cid, "ce_log", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"USD", "Equivalente certo sob utilidade logarítmica", "Dois resultados de riqueza determinísticos positivos com probabilidades conhecidas", "Resultados iguais dão equivalente certo igual a essa riqueza; o equivalente certo fica abaixo do valor esperado"})
}

func genCertaintyKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	muPct := rfPct + limit(6, 12)
	sigmaPct := limit(8, 16)
	a := limit(2, 5)
	ce := float64(muPct) - 0.5*float64(a)*float64(sigmaPct)*float64(sigmaPct)/100.0
	ans := fmt2(ce)
	q := fmt.Sprintf("Uma carteira tem retorno esperado de %d por cento e volatilidade de %d por cento. Um investidor com aversão ao risco média-variância %d a avalia pelo equivalente certo. Qual é o equivalente certo em por cento, arredondado para 2 casas decimais?", muPct, sigmaPct, a)
	ex := fmt.Sprintf("O equivalente certo média-variância é $CE = \\mu - \\frac{1}{2}A\\sigma^2 = %d - \\frac{1}{2}\\times %d\\times(%d/100)^2$, que em por cento é %s por cento.", muPct, a, sigmaPct, ans)
	return mkProblem(cid, "ce_mean_variance", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Equivalente certo média-variância", "Aproximação por utilidade normal ou quadrática com média e variância conhecidas", "Volatilidade zero dá equivalente certo igual ao retorno esperado"})
}

func genCertaintyKP3(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	ev := p*float64(w1) + (1.0-p)*float64(w2)
	ce := math.Pow(float64(w1), p) * math.Pow(float64(w2), 1.0-p)
	rp := ev - ce
	ans := fmt2(rp)
	q := fmt.Sprintf("Uma aposta paga %d dólares com probabilidade de %d por cento e %d dólares caso contrário. Sob utilidade logarítmica, qual é o prêmio de risco em dólares, definido como valor esperado menos equivalente certo, arredondado para 2 casas decimais?", w1, pPct, w2)
	ex := fmt.Sprintf("O valor esperado é $%d$ dólares e o equivalente certo sob utilidade logarítmica é $%d^{%d/100}%d^{%d/100}$ dólares. A diferença entre eles é %s dólares.", int(math.Round(ev)), w1, pPct, w2, 100-pPct, ans)
	return mkProblem(cid, "ce_risk_premium", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"USD", "Prêmio de risco como valor esperado menos equivalente certo", "Utilidade logarítmica côncava sobre dois resultados positivos", "Resultados iguais dão prêmio de risco zero; maior dispersão aumenta o prêmio"})
}

// 19. finmath.port.kelly_criterion

func genKellyKP1(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	fPct := f * 100.0
	ans := fmt2(fPct)
	q := fmt.Sprintf("Uma aposta binária ganha com probabilidade de %d por cento e paga chances líquidas de %s para 1, perdendo a aposta caso contrário. Qual é a fração de Kelly completa do bankroll em por cento, arredondada para 2 casas decimais?", pPct, bStr)
	ex := fmt.Sprintf("A fração de Kelly é $f^* = \\frac{bp-(1-p)}{b} = \\frac{%s\\times %d/100-(1-%d/100)}{%s} = %s$ como decimal, que equivale a %s por cento.", bStr, pPct, pPct, bStr, fmt4(f), ans)
	return mkProblem(cid, "kelly_binary", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr,
	}, finMeta{"por cento do bankroll", "Aposta de Kelly completa para uma aposta binária com chances líquidas b", "Apostas repetidas independentes com probabilidade de vitória conhecida e sem limite de tamanho da aposta", "Vantagem zero dá aposta zero; chances maiores aumentam a fração ótima"})
}

func genKellyKP2(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	g := p*math.Log(1.0+b*f) + (1.0-p)*math.Log(1.0-f)
	gPct := g * 100.0
	ans := fmt2(gPct)
	q := fmt.Sprintf("Uma aposta binária ganha com probabilidade de %d por cento a chances líquidas de %s para 1. Na fração de Kelly completa, qual é a taxa de crescimento logarítmico esperada por aposta em por cento, arredondada para 2 casas decimais?", pPct, bStr)
	ex := fmt.Sprintf("Com $f^* = \\frac{bp-(1-p)}{b}$, o crescimento logarítmico esperado é $p\\ln(1+bf^*)+(1-p)\\ln(1-f^*) = %s$, então a taxa de crescimento percentual é %s por cento.", fmt4(g), ans)
	return mkProblem(cid, "kelly_growth_rate", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr,
	}, finMeta{"por cento por aposta", "Crescimento logarítmico esperado com aposta Kelly integral", "Apostas independentes repetidas com odds fixas e probabilidade de vitória", "Com vantagem zero a taxa de crescimento é zero; ultrapassar Kelly reduz o crescimento"})
}

func genKellyKP3(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	kPct := pickInt([]int{25, 50, 75})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	stake := f * float64(kPct) / 100.0 * 100.0
	ans := fmt2(stake)
	q := fmt.Sprintf("Uma aposta binária vence com probabilidade de %d por cento a odds líquidas de %s para 1. Um investidor adota uma estratégia de Kelly fracionário usando %d por cento da fração de Kelly integral. Qual porcentagem do banca é apostada, arredondada para 2 casas decimais?", pPct, bStr, kPct)
	ex := fmt.Sprintf("O Kelly integral é $f^* = \\frac{%s\\times %d/100-(1-%d/100)}{%s} = %s$. O Kelly fracionário aposta $%d/100\\times f^*$, que é %s por cento da banca.", bStr, pPct, pPct, bStr, fmt4(f), kPct, ans)
	return mkProblem(cid, "kelly_fractional_fraction", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr, "kPct": itoa(kPct),
	}, finMeta{"por cento do bankroll", "Aposta de Kelly fracionário como proporção do Kelly integral", "Escalonamento constante da fração de Kelly integral", "Um multiplicador de 100 por cento recupera o Kelly integral; multiplicador zero significa nenhuma aposta"})
}

// 20. finmath.port.risk_parity

func genRiskParityKP1(cid string, kp int) generator.Problem {
	w1Pct := limit(20, 80)
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	rhoPct := limit(0, 70)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	varP := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	mrc := w * (w*s1*s1 + (1-w)*rho*s1*s2)
	share := mrc / varP * 100.0
	ans := fmt2(share)
	q := fmt.Sprintf("Uma carteira de dois ativos tem %d por cento no ativo 1 e o restante no ativo 2. Suas volatilidades são %d por cento e %d por cento com correlação de %d por cento. Qual porcentagem da variância total da carteira vem do ativo 1, arredondada para 2 casas decimais?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("A contribuição do ativo 1 é $w_1(w_1\\sigma_1^2+w_2\\rho\\sigma_1\\sigma_2)/\\sigma_p^2$. Avaliando a matriz de covariância, obtém-se uma participação na variância de %s por cento.", ans)
	return mkProblem(cid, "rp_marginal_contribution_pct", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"por cento da variância", "Contribuição de risco de Euler de um ativo para a variância total", "Dois ativos de risco com variâncias positivas e correlação válida", "As participações na variância dos ativos somam 100 por cento entre os dois ativos"})
}

func genRiskParityKP2(cid string, kp int) generator.Problem {
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	for s1Pct == s2Pct {
		s2Pct = limit(8, 25)
	}
	w1 := float64(s2Pct) / float64(s1Pct+s2Pct) * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("Dois ativos não correlacionados têm volatilidades de %d por cento e %d por cento. Qual peso em porcentagem no primeiro ativo iguala suas contribuições de risco, arredondado para 2 casas decimais?", s1Pct, s2Pct)
	ex := fmt.Sprintf("Para ativos não correlacionados, contribuições de risco iguais exigem $w_1\\sigma_1=w_2\\sigma_2$. Logo $w_1 = \\sigma_2/(\\sigma_1+\\sigma_2) = %d/(%d+%d)$, que é %s por cento.", s2Pct, s1Pct, s2Pct, ans)
	return mkProblem(cid, "rp_equal_risk_weight", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct),
	}, finMeta{"percent", "Peso de contribuição de risco igual para dois ativos não correlacionados", "Correlação zero e volatilidades positivas", "Volatilidades iguais dão uma divisão 50-50; maior volatilidade recebe menos peso"})
}

func genRiskParityKP3(cid string, kp int) generator.Problem {
	w1Pct := limit(20, 80)
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	rhoPct := limit(0, 70)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	varP := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	weighted := w*s1 + (1-w)*s2
	ratio := weighted / math.Sqrt(varP)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Uma carteira de dois ativos tem %d por cento no ativo 1. Os ativos têm volatilidades de %d por cento e %d por cento com correlação de %d por cento. Qual é a razão de diversificação, volatilidade média ponderada dividida pela volatilidade da carteira, arredondada para 2 casas decimais?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("A volatilidade média ponderada é $w_1\\sigma_1+w_2\\sigma_2$ e a volatilidade da carteira é a raiz quadrada de $w_1^2\\sigma_1^2+w_2^2\\sigma_2^2+2w_1w_2\\rho\\sigma_1\\sigma_2$. A razão entre elas é %s.", ans)
	return mkProblem(cid, "rp_diversification_ratio", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"ratio", "Razão de diversificação como volatilidade ponderada sobre volatilidade da carteira", "Dois ativos de variância positiva com correlação menor que um", "Correlação positiva perfeita dá razão um; correlação menor aumenta a razão"})
}
