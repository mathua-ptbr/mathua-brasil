package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. finmath.rr.vasicek_cir

func genVasicekCIRKP1(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	thetaPct := limit(3, 8)
	kappa, kappaStr := decimalChoice(1, 8)
	t := limit(1, 5)
	er := float64(thetaPct) + float64(r0Pct-thetaPct)*math.Exp(-kappa*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("Um modelo de taxa curta de Vasicek tem taxa atual de %d por cento, média de longo prazo de %d por cento e velocidade de reversão à média %s. Qual é a taxa curta esperada após %d anos em porcentagem, arredondada para 2 casas decimais?", r0Pct, thetaPct, kappaStr, t)
	ex := fmt.Sprintf("A esperança condicional é $E[r_t] = \\theta+(r_0-\\theta)e^{-\\kappa t} = %d+(%d-%d)e^{-%s\\times %d} = %s$ por cento.", thetaPct, r0Pct, thetaPct, kappaStr, t, ans)
	return mkProblem(cid, "vasicek_expected_rate", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "thetaPct": itoa(thetaPct), "kappa": kappaStr, "t": itoa(t),
	}, finMeta{"percent", "Taxa curta média condicional de Vasicek", "Taxa curta de Ornstein-Uhlenbeck com parâmetros constantes", "À medida que t cresce, a taxa esperada converge para theta; em t=0 ela é igual à taxa atual"})
}

func genVasicekCIRKP2(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	thetaPct := limit(3, 8)
	kappa, kappaStr := decimalChoice(1, 8)
	sigmaPct := limit(1, 5)
	t := limit(1, 5)
	r0 := float64(r0Pct) / 100.0
	theta := float64(thetaPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	bigT := float64(t)
	b := (1.0 - math.Exp(-kappa*bigT)) / kappa
	lnA := (theta-sigma*sigma/(2.0*kappa*kappa))*(b-bigT) - sigma*sigma*b*b/(4.0*kappa)
	price := math.Exp(lnA - b*r0)
	ans := fmt4(price)
	q := fmt.Sprintf("Um modelo de Vasicek tem taxa curta atual de %d por cento, média de longo prazo de %d por cento, velocidade de reversão à média %s e volatilidade de %d por cento. Assumindo preço de mercado do risco zero, qual é o preço de um título de cupom zero com vencimento em %d anos por unidade de valor nominal, arredondado para 4 casas decimais?", r0Pct, thetaPct, kappaStr, sigmaPct, t)
	ex := fmt.Sprintf("Para o modelo afim de Vasicek $B=(1-e^{-\\kappa T})/\\kappa = %s$ e $\\ln A = (\\theta-\\sigma^2/(2\\kappa^2))(B-T)-\\sigma^2 B^2/(4\\kappa)$. Então $P(0,T) = A e^{-B r_0} = %s$.", fmt4(b), ans)
	return mkProblem(cid, "vasicek_bond_price", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "thetaPct": itoa(thetaPct), "kappa": kappaStr, "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"preço por unidade de valor nominal", "Preço de título de cupom zero afim de Vasicek", "Taxa curta gaussiana com preço de mercado do risco zero", "Com volatilidade zero o preço se simplifica para exp(-r0 T); conforme T cresce o preço converge para o rendimento de um título de longo prazo"})
}

func genVasicekCIRKP3(cid string, kp int) generator.Problem {
	kappa, kappaStr := decimalChoice(1, 8)
	thetaPct := limit(3, 8)
	sigmaPct := limit(10, 40)
	ratio := 2.0 * kappa * float64(thetaPct) / 100.0 / math.Pow(float64(sigmaPct)/100.0, 2)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Um modelo de taxa curta de Cox-Ingersoll-Ross tem velocidade de reversão à média %s, média de longo prazo %d por cento e volatilidade %d por cento. Qual é a razão de Feller 2 kappa theta sobre sigma ao quadrado, arredondada para 2 casas decimais?", kappaStr, thetaPct, sigmaPct)
	ex := fmt.Sprintf("A razão é $\\frac{2\\kappa\\theta}{\\sigma^2} = \\frac{2\\times %s\\times %d/100}{(%d/100)^2} = %s$. A condição de Feller exige que essa razão seja maior que um.", kappaStr, thetaPct, sigmaPct, ans)
	return mkProblem(cid, "cir_feller_ratio", kp, q, ans, ex, map[string]string{
		"kappa": kappaStr, "thetaPct": itoa(thetaPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "Razão da condição de Feller para CIR", "Difusão de raiz quadrada CIR com parâmetros positivos", "Valores abaixo de um violam a condição de contorno de Feller e permitem que zero seja atingido"})
}

// 42. finmath.rr.hull_white

func genHullWhiteKP1(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	bPct := limit(3, 8)
	a, aStr := decimalChoice(1, 8)
	t := limit(1, 5)
	er := float64(bPct) + float64(r0Pct-bPct)*math.Exp(-a*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("Um modelo de taxa curta de Hull-White tem taxa atual %d por cento, média de longo prazo %d por cento e parâmetro de reversão à média %s. Qual é a taxa curta esperada após %d anos em por cento, arredondada para 2 casas decimais?", r0Pct, bPct, aStr, t)
	ex := fmt.Sprintf("Com $dr = a(b-r)dt+\\sigma dW$, a esperança condicional é $E[r_t] = b+(r_0-b)e^{-at} = %d+(%d-%d)e^{-%s\\times %d} = %s$ por cento.", bPct, r0Pct, bPct, aStr, t, ans)
	return mkProblem(cid, "hw_expected_rate", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "bPct": itoa(bPct), "a": aStr, "t": itoa(t),
	}, finMeta{"percent", "Média condicional da taxa curta de Hull-White", "Reversão à média constante e alvo de longo prazo constante", "Conforme t cresce a taxa esperada se aproxima de b; em t=0 ela é igual à taxa atual"})
}

func genHullWhiteKP2(cid string, kp int) generator.Problem {
	a, aStr := decimalChoice(1, 8)
	f0Pct := limit(2, 6)
	slopePct := limit(-1, 4)
	theta0 := float64(slopePct) + a*float64(f0Pct)
	ans := fmt2(theta0)
	q := fmt.Sprintf("A curva forward instantânea inicial tem nível %d por cento e inclinação %d por cento ao ano. Em um modelo de Hull-White com reversão à média %s, qual é theta no tempo zero em por cento ao ano usando theta(0) igual à inclinação da curva forward mais a vezes a taxa forward inicial, arredondado para 2 casas decimais?", f0Pct, slopePct, aStr)
	ex := fmt.Sprintf("A calibração direta dá $\\theta(0) = f_t(0,0)+a f(0,0) = %d+%s\\times %d = %s$ por cento ao ano.", slopePct, aStr, f0Pct, ans)
	return mkProblem(cid, "hw_theta_from_curve", kp, q, ans, ex, map[string]string{
		"a": aStr, "f0Pct": itoa(f0Pct), "slopePct": itoa(slopePct),
	}, finMeta{"por cento ao ano", "Theta de Hull-White calibrado à curva forward inicial", "O termo de difusão se anula em t=0, então theta(0)=f_t(0,0)+a f(0,0)", "Uma inclinação forward nula reduz theta à reversão à média vezes a taxa forward"})
}

func genHullWhiteKP3(cid string, kp int) generator.Problem {
	a, aStr := decimalChoice(1, 8)
	f0Pct := limit(2, 6)
	slopePct := limit(-1, 4)
	r0Pct := limit(2, 8)
	drift := float64(slopePct) + a*float64(f0Pct-r0Pct)
	ans := fmt2(drift)
	q := fmt.Sprintf("Um modelo de Hull-White tem reversão à média %s, taxa curta inicial %d por cento, taxa forward instantânea inicial %d por cento e inclinação da curva forward %d por cento ao ano. Qual é o drift da taxa curta theta no tempo zero menos a r(0) em por cento ao ano, arredondado para 2 casas decimais?", aStr, r0Pct, f0Pct, slopePct)
	ex := fmt.Sprintf("A calibração dá $\\theta(0) = %d+%s\\times %d$. O drift no tempo zero é $\\theta(0)-a r_0 = %d+%s\\times(%d-%d) = %s$ por cento ao ano.", slopePct, aStr, f0Pct, slopePct, aStr, f0Pct, r0Pct, ans)
	return mkProblem(cid, "hw_initial_drift", kp, q, ans, ex, map[string]string{
		"a": aStr, "f0Pct": itoa(f0Pct), "slopePct": itoa(slopePct), "r0Pct": itoa(r0Pct),
	}, finMeta{"por cento ao ano", "Drift da taxa curta de Hull-White no tempo zero", "Curva forward inicial e taxa curta atual consistentes com calibração livre de arbitragem", "Quando a taxa forward é igual à taxa curta o drift se reduz à inclinação da curva forward"})
}

// 43. finmath.rr.hjm_framework

func genHJMKP1(cid string, kp int) generator.Problem {
	sigmaPct := limit(5, 30)
	t := limit(1, 10)
	drift := float64(sigmaPct) * float64(sigmaPct) * float64(t) / 100.0
	ans := fmt2(drift)
	q := fmt.Sprintf("Um modelo de Heath-Jarrow-Morton tem volatilidade da taxa forward constante %d por cento. Qual é o drift da taxa forward livre de arbitragem no tempo zero para vencimento %d anos em por cento ao ano, arredondado para 2 casas decimais?", sigmaPct, t)
	ex := fmt.Sprintf("HJM exige $\\alpha(0,T) = \\sigma(0,T)\\int_0^T \\sigma(0,s)ds = \\sigma^2 T$. Em por cento ao ano isso é $%d^2\\times %d/100 = %s$.", sigmaPct, t, ans)
	return mkProblem(cid, "hjm_constant_vol_drift", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"por cento ao ano", "Drift livre de arbitragem de HJM com volatilidade da taxa forward constante", "Volatilidade constante entre vencimentos e restrição de drift livre de arbitragem", "Com volatilidade zero o drift livre de arbitragem é zero"})
}

func genHJMKP2(cid string, kp int) generator.Problem {
	sigmaPct := limit(5, 25)
	t := limit(1, 4)
	bondVol := float64(sigmaPct) * float64(t)
	ans := fmt2(bondVol)
	q := fmt.Sprintf("Um modelo de Heath-Jarrow-Morton tem volatilidade da taxa forward constante %d por cento. Qual é a volatilidade logarítmica de um título de cupom zero com %d anos até o vencimento em por cento, arredondada para 2 casas decimais?", sigmaPct, t)
	ex := fmt.Sprintf("A volatilidade do preço do título é a integral das volatilidades das taxas forward, $\\int_0^T\\sigma ds = \\sigma T$. Em por cento isso é $%d\\times %d = %s$ por cento.", sigmaPct, t, ans)
	return mkProblem(cid, "hjm_bond_vol", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Volatilidade do retorno de título de cupom zero em HJM", "Volatilidade da taxa forward constante ao longo do intervalo de vencimento", "Um título com vencimento zero tem volatilidade zero; a volatilidade cresce linearmente com o vencimento"})
}

func genHJMKP3(cid string, kp int) generator.Problem {
	aPct := limit(5, 15)
	t := limit(1, 3)
	drift := float64(aPct) * float64(aPct) * float64(t*t*t) / 200.0
	ans := fmt2(drift)
	q := fmt.Sprintf("Um modelo de Heath-Jarrow-Morton tem volatilidade da taxa forward sigma(t,T) = a(T-t), onde a é igual a %d por cento ao ano. Qual é o drift livre de arbitragem no tempo zero para vencimento %d anos em por cento ao ano, arredondado para 2 casas decimais?", aPct, t)
	ex := fmt.Sprintf("A integral é $\\int_0^T a(T-s)ds = aT^2/2$, então $\\alpha = \\sigma\\times aT^2/2 = a^2T^3/2$. Em por cento ao ano isso é $%d^2\\times %d^3/200 = %s$.", aPct, t, ans)
	return mkProblem(cid, "hjm_linear_vol_drift", kp, q, ans, ex, map[string]string{
		"aPct": itoa(aPct), "T": itoa(t),
	}, finMeta{"por cento ao ano", "Condição de drift de HJM para volatilidade forward com decaimento linear", "Função de volatilidade sigma(t,T)=a(T-t) com a constante", "No vencimento zero o termo de deriva se anula; um a maior eleva a deriva cubicamente no horizonte"})
}

// 44. finmath.rr.exotics_barrier

func genBarrierKP1(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	b := limit(s0*11/10, s0*15/10)
	if b <= s0 {
		b = s0 + 10
	}
	sigmaPct := limit(15, 40)
	t := limit(1, 2)
	sigma := float64(sigmaPct) / 100.0
	prob := 2.0 * normCDF(-math.Log(float64(b)/float64(s0))/(sigma*math.Sqrt(float64(t)))) * 100.0
	ans := fmt2(prob)
	q := fmt.Sprintf("Uma ação é negociada a %d dólares e segue um movimento browniano geométrico com deriva zero e volatilidade de %d por cento. Qual é a probabilidade em por cento de que ela atinja uma barreira superior de %d dólares dentro de %d anos, arredondada para 2 casas decimais?", s0, sigmaPct, b, t)
	ex := fmt.Sprintf("Pelo princípio da reflexão para o movimento browniano logarítmico sem deriva, $P(\\max S_t\\ge B)=2N(-\\ln(B/S_0)/(\\sigma\\sqrt{T})) = 2N(-\\ln(%d/%d)/(%d/100\\times\\sqrt{%d})) = %s$ por cento.", b, s0, sigmaPct, t, ans)
	return mkProblem(cid, "exo_barrier_hit_prob", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "B": itoa(b), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Probabilidade de atingir a barreira superior para o MBG sem deriva", "Monitoramento contínuo com deriva neutra ao risco zero e volatilidade constante", "Uma barreira no preço à vista é atingida imediatamente; uma barreira distante tem probabilidade tendendo a zero"})
}

func genBarrierKP2(cid string, kp int) generator.Problem {
	k := limit(70, 140)
	b := limit(40, k-1)
	st := limit(40, 150)
	payoff := 0.0
	if st > b {
		payoff = maxf(float64(st-k), 0)
	}
	ans := fmt2(payoff)
	q := fmt.Sprintf("Uma call down-and-out tem preço de exercício de %d dólares e barreira de %d dólares, e a barreira é verificada apenas no vencimento. No vencimento a ação é negociada a %d dólares. Qual é o payoff da opção em dólares, arredondado para 2 casas decimais?", k, b, st)
	ex := fmt.Sprintf("Como a barreira é monitorada no vencimento aqui, o payoff é zero se $S_T\\le B$ e $\\max(S_T-K,0)$ caso contrário. Com $S_T=%d$, $B=%d$ e $K=%d$ o payoff é %s dólares.", st, b, k, ans)
	return mkProblem(cid, "exo_barrier_out_payoff", kp, q, ans, ex, map[string]string{
		"ST": itoa(st), "B": itoa(b), "K": itoa(k),
	}, finMeta{"USD", "Payoff terminal da call down-and-out com verificação discreta da barreira", "Condição de barreira verificada no vencimento neste item de payoff terminal", "Uma ação terminando no nível da barreira ou abaixo dela elimina a opção, resultando em payoff zero"})
}

func genBarrierKP3(cid string, kp int) generator.Problem {
	st := limit(60, 150)
	smin := limit(st*6/10, st-1)
	if smin >= st {
		smin = st - 1
	}
	payoff := float64(st - smin)
	ans := fmt2(payoff)
	q := fmt.Sprintf("Uma call lookback de preço de exercício flutuante paga o preço terminal da ação menos o preço mínimo observado ao longo de sua vida. Se o preço terminal é %d dólares e o preço mínimo observado é %d dólares, qual é o payoff em dólares, arredondado para 2 casas decimais?", st, smin)
	ex := fmt.Sprintf("O payoff da call lookback é $S_T-\\min_{t}S_t = %d-%d = %s$ dólares.", st, smin, ans)
	return mkProblem(cid, "exo_lookback_call_payoff", kp, q, ans, ex, map[string]string{
		"ST": itoa(st), "Smin": itoa(smin),
	}, finMeta{"USD", "Payoff da call lookback de preço de exercício flutuante", "Mínimo contínuo ou discreto registrado abaixo do preço terminal", "Se o preço terminal for igual ao mínimo corrente o payoff é zero"})
}

// 45. finmath.rr.asian_options

func genAsianKP1(cid string, kp int) generator.Problem {
	p1 := limit(50, 150)
	p2 := limit(50, 150)
	p3 := limit(50, 150)
	p4 := limit(50, 150)
	avg := float64(p1+p2+p3+p4) / 4.0
	ans := fmt2(avg)
	q := fmt.Sprintf("O preço de uma ação é observado em quatro datas a %d, %d, %d e %d dólares. Qual é o preço médio aritmético usado por uma opção asiática aritmética em dólares, arredondado para 2 casas decimais?", p1, p2, p3, p4)
	ex := fmt.Sprintf("A média aritmética é $\\frac{%d+%d+%d+%d}{4} = %s$ dólares.", p1, p2, p3, p4, ans)
	return mkProblem(cid, "asian_arithmetic_avg", kp, q, ans, ex, map[string]string{
		"P1": itoa(p1), "P2": itoa(p2), "P3": itoa(p3), "P4": itoa(p4),
	}, finMeta{"USD", "Média aritmética de observações discretas de preço", "Quatro datas de observação com pesos iguais", "Observações iguais em todas as datas dão uma média igual a esse preço constante"})
}

func genAsianKP2(cid string, kp int) generator.Problem {
	p1 := limit(50, 150)
	p2 := limit(50, 150)
	p3 := limit(50, 150)
	avg := math.Pow(float64(p1*p2*p3), 1.0/3.0)
	ans := fmt2(avg)
	q := fmt.Sprintf("O preço de uma ação é observado em três datas a %d, %d e %d dólares. Qual é o preço médio geométrico usado por uma opção asiática geométrica em dólares, arredondado para 2 casas decimais?", p1, p2, p3)
	ex := fmt.Sprintf("A média geométrica é $(%d\\times %d\\times %d)^{1/3} = %s$ dólares.", p1, p2, p3, ans)
	return mkProblem(cid, "asian_geometric_avg", kp, q, ans, ex, map[string]string{
		"P1": itoa(p1), "P2": itoa(p2), "P3": itoa(p3),
	}, finMeta{"USD", "Média geométrica de observações discretas de preço", "Três datas de observação com pesos iguais", "Pela desigualdade MA-MG a média geométrica nunca excede a média aritmética das mesmas observações"})
}

func genAsianKP3(cid string, kp int) generator.Problem {
	sigmaPct := limit(15, 40)
	n := pickInt([]int{2, 4, 6, 12})
	t := limit(1, 3)
	factor := math.Sqrt(float64((n+1)*(2*n+1)) / float64(6*n*n))
	std := float64(sigmaPct) * math.Sqrt(float64(t)) * factor
	ans := fmt2(std)
	q := fmt.Sprintf("Uma opção asiática geométrica calcula a média do logaritmo do preço da ação em %d observações igualmente espaçadas durante %d anos. Se a volatilidade anual é %d por cento, qual é o desvio padrão do logaritmo do preço médio em por cento sob movimento browniano geométrico, arredondado para 2 casas decimais?", n, t, sigmaPct)
	ex := fmt.Sprintf("Para $n=%d$ observações igualmente espaçadas ao longo de $T=%d$ anos o fator de variância do logaritmo da média é $\\frac{(n+1)(2n+1)}{6n^2}$, então $\\sigma_{avg} = %d\\sqrt{%d}\\sqrt{\\frac{(%d+1)(2\\times %d+1)}{6\\times %d^2}} = %s$ por cento.", n, t, sigmaPct, t, n, n, n, ans)
	return mkProblem(cid, "asian_geo_avg_vol", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "n": itoa(n), "T": itoa(t),
	}, finMeta{"percent", "Desvio padrão do logaritmo do preço médio para a asiática geométrica", "Volatilidade constante e observações igualmente espaçadas ao longo de uma trajetória de MBG", "À medida que n cresce sem limite o fator se aproxima de 1/3 em variância; n=1 recupera a volatilidade terminal vanilla"})
}

// 46. finmath.rr.local_vol_dupire

func genDupireKP1(cid string, kp int) generator.Problem {
	k := limit(80, 120)
	gammaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04"})
	gamma := mustFloat(gammaStr)
	localVolPct := limit(15, 40)
	dCdT := round2(0.5 * math.Pow(float64(localVolPct)/100.0, 2) * float64(k*k) * gamma)
	for dCdT <= 0.01 {
		dCdT = round2(dCdT + 0.05)
	}
	localVol := math.Sqrt(2.0*dCdT/(float64(k)*float64(k)*gamma)) * 100.0
	ans := fmt2(localVol)
	q := fmt.Sprintf("Em um cenário de volatilidade local de Dupire com taxa zero, uma call tem preço de exercício de %d dólares, derivada temporal dC/dT igual a %s dólares por ano e segunda derivada em relação ao preço de exercício d2C/dK2 igual a %s por dólar. Usando sigma_local ao quadrado igual a 2(dC/dT) dividido por K ao quadrado vezes d2C/dK2, qual é a volatilidade local em por cento arredondada para 2 casas decimais?", k, fmt2(dCdT), gammaStr)
	ex := fmt.Sprintf("A relação de Dupire dá $\\sigma_{loc}^2 = \\frac{2\\times %s}{%d^2\\times %s}$, então $\\sigma_{loc} = %s$ como decimal, o que equivale a %s por cento.", fmt2(dCdT), k, gammaStr, fmt4(localVol/100.0), ans)
	return mkProblem(cid, "dupire_local_vol", kp, q, ans, ex, map[string]string{
		"K": itoa(k), "dCdT": fmt2(dCdT), "gammaK": gammaStr,
	}, finMeta{"percent", "Volatilidade local de Dupire a partir das derivadas temporal e em relação ao preço de exercício da call", "Taxas zero e dividendos com superfície de compra suave", "Maior decaimento temporal da opção de compra em relação à convexidade do strike eleva a volatilidade local"})
}

func genDupireKP2(cid string, kp int) generator.Problem {
	bStr := pickStr([]string{"0.10", "0.15", "0.20", "0.25", "0.30", "0.35", "0.40", "0.45", "0.50", "0.60", "0.70", "0.80"})
	kStr := pickStr([]string{"-0.90", "-0.80", "-0.70", "-0.60", "-0.50", "-0.40", "-0.30", "-0.20", "0.20", "0.30", "0.40", "0.50", "0.60", "0.70", "0.80", "0.90"})
	b := mustFloat(bStr)
	k := mustFloat(kStr)
	slope := 2.0 * b * k
	ans := fmt4(slope)
	q := fmt.Sprintf("Uma curva de variância implícita total é parametrizada como w(k) = a + b k ao quadrado com b igual a %s, onde k é o log-moneyness. Qual é a inclinação dw/dk no log-moneyness k igual a %s, arredondada para 4 casas decimais?", bStr, kStr)
	ex := fmt.Sprintf("Derivando $w(k)=a+b k^2$ obtém-se $dw/dk = 2bk = 2\\times %s\\times(%s) = %s$.", bStr, kStr, ans)
	return mkProblem(cid, "dupire_smile_slope", kp, q, ans, ex, map[string]string{
		"b": bStr, "k": kStr,
	}, finMeta{"dimensionless", "Inclinação do sorriso de variância implícita total em log-moneyness", "Parametrização quadrática simétrica da variância total", "No log-moneyness zero a inclinação é zero; curvatura positiva dá inclinação negativa na asa de venda"})
}

func genDupireKP3(cid string, kp int) generator.Problem {
	gammaStr := pickStr([]string{"0.005", "0.008", "0.010", "0.015", "0.020", "0.025"})
	gamma := mustFloat(gammaStr)
	rPct := limit(1, 8)
	t := limit(1, 4)
	density := math.Exp(float64(rPct)/100.0*float64(t)) * gamma
	ans := fmt4(density)
	q := fmt.Sprintf("Uma superfície de preços de opções de compra europeias tem segunda derivada em relação ao strike d2C/dK2 igual a %s por dólar no strike K. A taxa anual composta continuamente é %d por cento e o vencimento é %d anos. Pela relação de Breeden-Litzenberger q(K) = exp(rT) d2C/dK2, qual é a densidade neutra ao risco em K, arredondada para 4 casas decimais?", gammaStr, rPct, t)
	ex := fmt.Sprintf("Breeden-Litzenberger dá $q(K) = e^{%d/100\\times %d}\\times %s = %s$.", rPct, t, gammaStr, ans)
	return mkProblem(cid, "dupire_risk_neutral_density", kp, q, ans, ex, map[string]string{
		"gammaK": gammaStr, "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"por USD", "Densidade neutra ao risco a partir da convexidade do strike dos preços de opções de compra", "Preço de opção de compra suave e duas vezes diferenciável em relação ao strike com desconto constante", "Um preço de opção de compra linear tem convexidade de strike nula e implica densidade nula"})
}

// 47. finmath.rr.stochastic_vol_heston

func genHestonKP1(cid string, kp int) generator.Problem {
	v0Str := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.08", "0.09", "0.10", "0.12"})
	thetaStr := pickStr([]string{"0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09", "0.10", "0.11", "0.12"})
	for thetaStr == v0Str {
		thetaStr = pickStr([]string{"0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09", "0.10", "0.11", "0.12"})
	}
	v0 := mustFloat(v0Str)
	theta := mustFloat(thetaStr)
	kappa, kappaStr := decimalChoice(1, 8)
	t := limit(1, 5)
	ev := theta + (v0-theta)*math.Exp(-kappa*float64(t))
	ans := fmt4(ev)
	q := fmt.Sprintf("Um modelo de Heston tem variância instantânea inicial %s, variância de longo prazo %s e velocidade de reversão à média da variância %s. Qual é a variância esperada no tempo %d, arredondada para 4 casas decimais?", v0Str, thetaStr, kappaStr, t)
	ex := fmt.Sprintf("O processo de variância é CIR, então $E[v_t] = \\theta+(v_0-\\theta)e^{-\\kappa t} = %s+(%s-%s)e^{-%s\\times %d} = %s$.", thetaStr, v0Str, thetaStr, kappaStr, t, ans)
	return mkProblem(cid, "heston_expected_variance", kp, q, ans, ex, map[string]string{
		"v0": v0Str, "theta": thetaStr, "kappa": kappaStr, "t": itoa(t),
	}, finMeta{"variance", "Variância esperada condicional de Heston", "Processo de variância CIR com reversão à média constante e parâmetros positivos", "À medida que t cresce, a variância esperada converge para theta; em t=0 ela é igual à variância inicial"})
}

func genHestonKP2(cid string, kp int) generator.Problem {
	kappa, kappaStr := decimalChoice(1, 12)
	thetaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09"})
	xiStr := pickStr([]string{"0.08", "0.10", "0.15", "0.20", "0.25", "0.30", "0.40"})
	theta := mustFloat(thetaStr)
	xi := mustFloat(xiStr)
	ratio := 2.0 * kappa * theta / (xi * xi)
	ans := fmt2(ratio)
	q := fmt.Sprintf("Um modelo de Heston tem velocidade de reversão à média da variância %s, variância de longo prazo %s e volatilidade da variância %s. Qual é a razão de Feller 2 kappa theta sobre xi ao quadrado, arredondada para 2 casas decimais?", kappaStr, thetaStr, xiStr)
	ex := fmt.Sprintf("A razão de Feller para o processo de variância é $\\frac{2\\kappa\\theta}{\\xi^2} = \\frac{2\\times %s\\times %s}{%s^2} = %s$.", kappaStr, thetaStr, xiStr, ans)
	return mkProblem(cid, "heston_feller_ratio", kp, q, ans, ex, map[string]string{
		"kappa": kappaStr, "theta": thetaStr, "xi": xiStr,
	}, finMeta{"dimensionless", "Razão da condição de Feller para a variância de Heston", "Processo de variância CIR com reversão à média positiva e volatilidade da variância", "Razões acima de um mantêm o processo de variância estritamente positivo"})
}

func genHestonKP3(cid string, kp int) generator.Problem {
	v0Str := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.08", "0.09", "0.10", "0.12"})
	xiStr := pickStr([]string{"0.08", "0.10", "0.15", "0.20", "0.25", "0.30", "0.40"})
	rhoStr := pickStr([]string{"-0.80", "-0.70", "-0.60", "-0.50", "-0.40", "-0.30", "-0.20", "0.20", "0.30", "0.50", "0.70"})
	v0 := mustFloat(v0Str)
	xi := mustFloat(xiStr)
	rho := mustFloat(rhoStr)
	cov := rho * xi * v0
	ans := fmt4(cov)
	q := fmt.Sprintf("Um modelo de Heston tem variância instantânea %s, volatilidade da variância %s e correlação %s entre os retornos da ação e os choques de variância. Qual é a covariância instantânea rho xi v entre os retornos da ação e as variações de variância, arredondada para 4 casas decimais?", v0Str, xiStr, rhoStr)
	ex := fmt.Sprintf("A covariância instantânea é $\\rho\\xi v = %s\\times %s\\times %s = %s$.", rhoStr, xiStr, v0Str, ans)
	return mkProblem(cid, "heston_covariance", kp, q, ans, ex, map[string]string{
		"v0": v0Str, "xi": xiStr, "rho": rhoStr,
	}, finMeta{"variância por unidade de retorno", "Covariância instantânea entre retorno e variância de Heston", "Correlação constante entre os movimentos brownianos que regem o preço e a variância", "Correlação zero torna os choques de retorno e de variância não correlacionados; correlação negativa produz efeito de alavancagem"})
}

// 48. finmath.rr.credit_merton

func genCreditMertonKP1(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	muPct := limit(4, 12)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	sigma := float64(sigmaPct) / 100.0
	dd := (math.Log(float64(v)/float64(d)) + (float64(muPct)/100.0-0.5*sigma*sigma)*float64(t)) / (sigma * math.Sqrt(float64(t)))
	ans := fmt2(dd)
	q := fmt.Sprintf("Um modelo estrutural de Merton tem valor dos ativos da firma %d dólares, valor nominal da dívida %d dólares, retorno esperado dos ativos %d por cento e volatilidade dos ativos %d por cento. Qual é a distância até o default ao longo de %d anos, arredondada para 2 casas decimais?", v, d, muPct, sigmaPct, t)
	ex := fmt.Sprintf("A distância até o default é $DD = \\frac{\\ln(V/D)+(\\mu-\\frac{1}{2}\\sigma^2)T}{\\sigma\\sqrt{T}} = \\frac{\\ln(%d/%d)+(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d}{%d/100\\times\\sqrt{%d}} = %s$.", v, d, muPct, sigmaPct, t, sigmaPct, t, ans)
	return mkProblem(cid, "merton_distance_default", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"desvios padrão", "Distância até o default de Merton", "Os ativos seguem movimento browniano geométrico e o default ocorre no vencimento da dívida", "Maior valor dos ativos ou menor volatilidade aumenta a distância até o default"})
}

func genCreditMertonKP2(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	rPct := limit(1, 6)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := d1d2(float64(v), float64(d), r, sigma, float64(t))
	equity := float64(v)*normCDF(d1) - float64(d)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(equity)
	q := fmt.Sprintf("Um modelo de Merton tem valor dos ativos da firma de %d dólares, valor de face da dívida de %d dólares, taxa livre de risco de %d por cento, volatilidade dos ativos de %d por cento e vencimento da dívida de %d anos. Qual é o valor do patrimônio líquido em dólares, arredondado para 2 casas decimais?", v, d, rPct, sigmaPct, t)
	ex := fmt.Sprintf("O patrimônio líquido é uma opção de compra sobre os ativos da firma: $E = V N(d_1)-D e^{-rT}N(d_2)$ com $d_1=%s$ e $d_2=%s$, resultando em %s dólares.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "merton_equity_value", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Valor do patrimônio líquido de Merton como opção de compra sobre os ativos da firma", "Os ativos da firma seguem movimento browniano geométrico e a dívida é um título de cupom zero", "Quando o valor dos ativos está muito acima da dívida, o patrimônio líquido se aproxima de V menos a dívida descontada"})
}

func genCreditMertonKP3(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	rPct := limit(1, 6)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	_, d2 := d1d2(float64(v), float64(d), r, sigma, float64(t))
	defaultPct := normCDF(-d2) * 100.0
	ans := fmt2(defaultPct)
	q := fmt.Sprintf("Um modelo de Merton tem valor dos ativos da firma de %d dólares, valor de face da dívida de %d dólares, taxa livre de risco de %d por cento, volatilidade dos ativos de %d por cento e vencimento de %d anos. Qual é a probabilidade de inadimplência neutra ao risco em por cento, arredondada para 2 casas decimais?", v, d, rPct, sigmaPct, t)
	ex := fmt.Sprintf("A inadimplência ocorre quando o valor dos ativos cai abaixo da dívida no vencimento, então a probabilidade neutra ao risco é $N(-d_2)$ com $d_2=%s$, resultando em %s por cento.", fmt4(d2), ans)
	return mkProblem(cid, "merton_default_prob", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Probabilidade de inadimplência neutra ao risco de Merton", "Os ativos da firma seguem movimento browniano geométrico neutro ao risco com dívida no vencimento", "Maior alavancagem ou volatilidade aumenta a probabilidade de inadimplência; maior valor dos ativos a reduz"})
}

// 49. finmath.rr.credit_intensity

func genCreditIntensityKP1(cid string, kp int) generator.Problem {
	lambdaPct := limit(2, 15)
	t := limit(1, 10)
	surv := math.Exp(-float64(lambdaPct)/100.0*float64(t)) * 100.0
	ans := fmt2(surv)
	q := fmt.Sprintf("Um emissor de crédito tem intensidade de inadimplência constante de %d por cento ao ano. Qual é a probabilidade de sobrevivência ao longo de %d anos em por cento, arredondada para 2 casas decimais?", lambdaPct, t)
	ex := fmt.Sprintf("Com tempo de inadimplência exponencial $P(\\tau>t)=e^{-\\lambda t}$, a sobrevivência é $100e^{-%d/100\\times %d} = %s$ por cento.", lambdaPct, t, ans)
	return mkProblem(cid, "credit_survival_prob", kp, q, ans, ex, map[string]string{
		"lambdaPct": itoa(lambdaPct), "t": itoa(t),
	}, finMeta{"percent", "Probabilidade de sobrevivência sob intensidade de inadimplência constante", "Tempo de inadimplência de Poisson com intensidade constante e recuperação zero, suposições não necessárias", "No horizonte zero a sobrevivência é 100 por cento; maior intensidade reduz a sobrevivência"})
}

func genCreditIntensityKP2(cid string, kp int) generator.Problem {
	lambdaPct := limit(2, 15)
	recoveryPct := limit(20, 60)
	spread := float64(lambdaPct) * float64(100-recoveryPct) / 100.0
	ans := fmt2(spread)
	q := fmt.Sprintf("Um credit default swap tem intensidade de inadimplência constante de %d por cento ao ano e taxa de recuperação de %d por cento. Usando a fórmula aproximada do spread par s = lambda vezes um menos a recuperação, qual é o spread em por cento, arredondado para 2 casas decimais?", lambdaPct, recoveryPct)
	ex := fmt.Sprintf("A taxa de perda esperada é $\\lambda(1-R) = %d/100\\times(1-%d/100)$, o que resulta em um spread de %s por cento.", lambdaPct, recoveryPct, ans)
	return mkProblem(cid, "credit_cds_spread", kp, q, ans, ex, map[string]string{
		"lambdaPct": itoa(lambdaPct), "recoveryPct": itoa(recoveryPct),
	}, finMeta{"por cento ao ano", "Spread par aproximado de CDS a partir da intensidade e da recuperação", "Aproximação de spread pequeno com intensidade e recuperação constantes", "Recuperação total resulta em spread zero; maior intensidade aumenta o spread"})
}

func genCreditIntensityKP3(cid string, kp int) generator.Problem {
	notional := pickInt([]int{100, 1000, 5000, 10000})
	lambdaPct := limit(2, 12)
	recoveryPct := limit(20, 60)
	rPct := limit(1, 6)
	t := limit(1, 5)
	lam := float64(lambdaPct) / 100.0
	rec := float64(recoveryPct) / 100.0
	r := float64(rPct) / 100.0
	lgd := 1.0 - rec
	el := float64(notional) * lgd * lam / (r + lam) * (1.0 - math.Exp(-(r+lam)*float64(t)))
	ans := fmt2(el)
	q := fmt.Sprintf("Um título com valor nominal de %d dólares tem intensidade de inadimplência constante de %d por cento ao ano, taxa de recuperação de %d por cento e é descontado a %d por cento com capitalização contínua ao longo de %d anos. Qual é o valor presente esperado das perdas de crédito LGD vezes inadimplência ao longo do horizonte, em dólares arredondado para 2 casas decimais?", notional, lambdaPct, recoveryPct, rPct, t)
	ex := fmt.Sprintf("Integrando a perda esperada descontada obtém-se $N(1-R)\\int_0^T e^{-(r+\\lambda)t}\\lambda dt = N(1-R)\\frac{\\lambda}{r+\\lambda}(1-e^{-(r+\\lambda)T}) = %s$ dólares.", ans)
	return mkProblem(cid, "credit_expected_loss_pv", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "lambdaPct": itoa(lambdaPct), "recoveryPct": itoa(recoveryPct), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Valor presente esperado de perdas de crédito de forma reduzida", "Taxa livre de risco constante, intensidade constante e perda dado o default constante", "Com recuperação zero e taxa de desconto zero, o valor é igual ao valor nominal vezes a probabilidade de inadimplência"})
}

// 50. finmath.rr.monte_carlo_pricing

func genMonteCarloKP1(cid string, kp int) generator.Problem {
	sampleStd := limit(2, 25)
	n := pickInt([]int{100, 225, 400, 900, 1600, 2500})
	se := float64(sampleStd) / math.Sqrt(float64(n))
	ans := fmt4(se)
	q := fmt.Sprintf("Um estimador de preço de opção por Monte Carlo usa %d caminhos independentes e tem desvio padrão amostral de %d dólares. Qual é o erro padrão do estimador em dólares, arredondado para 4 casas decimais?", n, sampleStd)
	ex := fmt.Sprintf("O erro padrão escala como $1/\\sqrt{n}$: $SE = s/\\sqrt{n} = %d/\\sqrt{%d} = %s$ dólares.", sampleStd, n, ans)
	return mkProblem(cid, "mc_standard_error", kp, q, ans, ex, map[string]string{
		"sampleStd": itoa(sampleStd), "n": itoa(n),
	}, finMeta{"USD", "Erro padrão do estimador de Monte Carlo", "Payoffs simulados independentes e identicamente distribuídos com variância finita", "Quadruplicar os caminhos reduz o erro padrão pela metade"})
}

func genMonteCarloKP2(cid string, kp int) generator.Problem {
	varSingle := limit(50, 400)
	rhoPct := pickInt([]int{-80, -60, -50, -40, -20})
	varPair := float64(varSingle) * (1.0 + float64(rhoPct)/100.0) / 2.0
	ans := fmt2(varPair)
	q := fmt.Sprintf("Um estimador de payoff de Monte Carlo de amostra única tem variância %d e o emparelhamento antitético produz correlação de %d por cento entre amostras emparelhadas. Qual é a variância da média de um par antitético, arredondada para 2 casas decimais?", varSingle, rhoPct)
	ex := fmt.Sprintf("Para duas amostras com variância $%d$ e correlação %d/100, a variância da média do par é $\\frac{1}{4}(2\\operatorname{Var}+2\\operatorname{Cov}) = \\operatorname{Var}\\frac{1+\\rho}{2} = %s$.", varSingle, rhoPct, ans)
	return mkProblem(cid, "mc_antithetic_variance", kp, q, ans, ex, map[string]string{
		"varSingle": itoa(varSingle), "rhoPct": itoa(rhoPct),
	}, finMeta{"variance", "Variância da média de um par antitético", "Amostras emparelhadas de um Gaussiano diretor simétrico com correlação conhecida", "Correlação menos um elimina a variância; correlação zero dá metade da variância de amostra única"})
}

func genMonteCarloKP3(cid string, kp int) generator.Problem {
	covYX := limit(10, 120)
	varX := limit(50, 400)
	beta := float64(covYX) / float64(varX)
	ans := fmt2(beta)
	q := fmt.Sprintf("Uma variável de controle X tem covariância %d com o payoff alvo Y e variância %d. Qual é o coeficiente beta da variável de controle que minimiza a variância, igual a Cov(Y,X) sobre Var(X), arredondado para 2 casas decimais?", covYX, varX)
	ex := fmt.Sprintf("O coeficiente ótimo da variável de controle é $\\beta^* = \\frac{Cov(Y,X)}{Var(X)} = \\frac{%d}{%d} = %s$.", covYX, varX, ans)
	return mkProblem(cid, "mc_control_variate_beta", kp, q, ans, ex, map[string]string{
		"covYX": itoa(covYX), "varX": itoa(varX),
	}, finMeta{"dimensionless", "Coeficiente ótimo da variável de controle", "Covariância conhecida entre o payoff alvo e a variável de controle com variância positiva", "Covariância zero faz o coeficiente ótimo ser zero; unidades correspondentes podem dar coeficiente um"})
}
