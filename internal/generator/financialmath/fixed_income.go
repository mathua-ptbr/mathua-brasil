package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. finmath.fi.compounding

func genCompoundingKP1(cid string, kp int) generator.Problem {
	p := limit(500, 5000)
	rPct := limit(2, 12)
	m := pickInt([]int{2, 4, 12, 365})
	t := limit(1, 10)
	fv := float64(p) * math.Pow(1.0+float64(rPct)/(100.0*float64(m)), float64(m*t))
	ans := fmt2(fv)
	q := fmt.Sprintf("Um depósito de %d dólares rende uma taxa nominal anual de %d por cento capitalizada %d vezes por ano durante %d anos. Qual é o seu valor futuro em dólares, arredondado para 2 casas decimais?", p, rPct, m, t)
	ex := fmt.Sprintf("A taxa periódica é $r/m = %d/(100\\times %d)$ e o número de períodos é $mt = %d\\times %d$. Assim $FV = %d(1+\\frac{%d}{100\\times %d})^{%d\\times %d} = %s$ dólares.", rPct, m, m, t, p, rPct, m, m, t, ans)
	return mkProblem(cid, "comp_fv_discrete", kp, q, ans, ex, map[string]string{
		"P": itoa(p), "rPct": itoa(rPct), "m": itoa(m), "t": itoa(t),
	}, finMeta{"USD", "Capitalização periódica discreta", "Taxa nominal constante e períodos de capitalização inteiros", "m=1 recupera a capitalização anual; m maior se aproxima da capitalização contínua"})
}

func genCompoundingKP2(cid string, kp int) generator.Problem {
	p := limit(500, 5000)
	rPct := limit(2, 12)
	t := limit(1, 10)
	fv := float64(p) * math.Exp(float64(rPct)*float64(t)/100.0)
	ans := fmt2(fv)
	q := fmt.Sprintf("Um depósito de %d dólares rende uma taxa capitalizada continuamente de %d por cento ao ano durante %d anos. Qual é o seu valor futuro em dólares, arredondado para 2 casas decimais?", p, rPct, t)
	ex := fmt.Sprintf("A capitalização contínua dá $FV = Pe^{rt} = %d e^{%d\\times %d/100} = %s$ dólares.", p, rPct, t, ans)
	return mkProblem(cid, "comp_fv_continuous", kp, q, ans, ex, map[string]string{
		"P": itoa(p), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Capitalização exponencial contínua", "Força de juros constante ao longo de todo o horizonte", "r=0 dá FV=P; r pequeno concorda com juros simples em primeira ordem"})
}

func genCompoundingKP3(cid string, kp int) generator.Problem {
	rPct := limit(2, 15)
	m := pickInt([]int{2, 4, 12, 365})
	ear := (math.Pow(1.0+float64(rPct)/(100.0*float64(m)), float64(m)) - 1.0) * 100.0
	ans := fmt2(ear)
	q := fmt.Sprintf("Uma conta poupança anuncia uma taxa nominal anual de %d por cento capitalizada %d vezes por ano. Qual é a sua taxa efetiva anual em por cento, arredondada para 2 casas decimais?", rPct, m)
	ex := fmt.Sprintf("A taxa efetiva anual é $EAR = 100\\left[(1+\\frac{%d}{100\\times %d})^{%d}-1\\right] = %s$ por cento.", rPct, m, m, ans)
	return mkProblem(cid, "comp_ear", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "m": itoa(m),
	}, finMeta{"por cento ao ano", "Taxa efetiva anual a partir da taxa nominal periódica", "Mesma taxa nominal e frequência de capitalização ao longo do ano", "O limite contínuo dá EAR = 100(e^{r/100}-1)"})
}

// 2. finmath.fi.pv_cashflows

func genPVCashflowsKP1(cid string, kp int) generator.Problem {
	c := limit(500, 5000)
	rPct := limit(2, 12)
	t := limit(1, 10)
	pv := float64(c) / math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(pv)
	q := fmt.Sprintf("Um único fluxo de caixa de %d dólares chega em %d anos e a taxa de desconto anual é de %d por cento. Qual é o seu valor presente em dólares, arredondado para 2 casas decimais?", c, t, rPct)
	ex := fmt.Sprintf("Descontar um fluxo de caixa dá $PV = \\frac{%d}{(1+%d/100)^{%d}} = %s$ dólares.", c, rPct, t, ans)
	return mkProblem(cid, "pv_single", kp, q, ans, ex, map[string]string{
		"C": itoa(c), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Desconto discreto anual", "Taxa anual constante com fluxo de caixa no final do ano t", "r=0 dá PV=C; t grande leva PV para zero"})
}

func genPVCashflowsKP2(cid string, kp int) generator.Problem {
	c := limit(100, 2000)
	rPct := limit(2, 12)
	n := limit(2, 20)
	r := float64(rPct) / 100.0
	pv := float64(c) * (1.0 - math.Pow(1.0+r, -float64(n))) / r
	ans := fmt2(pv)
	q := fmt.Sprintf("Uma anuidade ordinária paga %d dólares no final de cada ano durante %d anos e a taxa de desconto anual é de %d por cento. Qual é o valor presente da anuidade em dólares, arredondado para 2 casas decimais?", c, n, rPct)
	ex := fmt.Sprintf("O fator de anuidade é $\\frac{1-(1+%d/100)^{-%d}}{%d/100}$, então $PV = %d\\times\\frac{1-(1+%d/100)^{-%d}}{%d/100} = %s$ dólares.", rPct, n, rPct, c, rPct, n, rPct, ans)
	return mkProblem(cid, "pv_annuity", kp, q, ans, ex, map[string]string{
		"C": itoa(c), "rPct": itoa(rPct), "n": itoa(n),
	}, finMeta{"USD", "Anuidade ordinária com pagamentos no final do ano", "Pagamentos constantes e taxa de desconto positiva constante", "r -> 0 dá PV -> nC; n -> infinito dá PV -> C/r"})
}

func genPVCashflowsKP3(cid string, kp int) generator.Problem {
	c0 := limit(1000, 5000)
	c1 := limit(300, 2500)
	c2 := limit(300, 2500)
	rPct := limit(2, 12)
	r := float64(rPct) / 100.0
	npv := -float64(c0) + float64(c1)/(1.0+r) + float64(c2)/math.Pow(1.0+r, 2)
	ans := fmt2(npv)
	q := fmt.Sprintf("Um projeto custa %d dólares hoje e paga %d dólares após 1 ano e %d dólares após 2 anos. A taxa de desconto anual é de %d por cento. Qual é o valor presente líquido em dólares, arredondado para 2 casas decimais?", c0, c1, c2, rPct)
	ex := fmt.Sprintf("Somar os fluxos de caixa descontados dá $NPV = -%d + \\frac{%d}{1+%d/100} + \\frac{%d}{(1+%d/100)^2} = %s$ dólares.", c0, c1, rPct, c2, rPct, ans)
	return mkProblem(cid, "npv_two", kp, q, ans, ex, map[string]string{
		"C0": itoa(c0), "C1": itoa(c1), "C2": itoa(c2), "rPct": itoa(rPct),
	}, finMeta{"USD", "Valor presente líquido de fluxos de caixa datados", "Os fluxos de caixa são certos e descontados a uma única taxa anual constante", "Taxa de desconto zero dá NPV = -C0 + C1 + C2"})
}

// 3. finmath.fi.bond_pricing

func genBondPricingKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 15)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := coupon*(1.0-math.Pow(1.0+y, -float64(n)))/y + float64(f)*math.Pow(1.0+y, -float64(n))
	ans := fmt2(price)
	q := fmt.Sprintf("Um título com cupom anual tem valor de face de %d dólares, taxa de cupom de %d por cento e %d anos até o vencimento. Se o seu rendimento até o vencimento é de %d por cento, qual é o seu preço em dólares, arredondado para 2 casas decimais?", f, cPct, n, yPct)
	ex := fmt.Sprintf("Os cupons anuais são de %d dólares, então $P = %d\\frac{1-(1+%d/100)^{-%d}}{%d/100} + \\frac{%d}{(1+%d/100)^{%d}} = %s$ dólares.", int(coupon), int(coupon), yPct, n, yPct, f, yPct, n, ans)
	return mkProblem(cid, "bond_price_annual", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"USD", "Desconto de cupom anual pelo rendimento até o vencimento", "Cupom e rendimento fixos, sem inadimplência ou opções embutidas", "Cupom igual ao rendimento precifica ao par; vencimento mais longo aumenta a sensibilidade do preço"})
}

func genBondPricingKP2(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(1, 10)
	y2 := float64(yPct) / 200.0
	periods := 2 * n
	coupon := float64(f) * float64(cPct) / 200.0
	price := coupon*(1.0-math.Pow(1.0+y2, -float64(periods)))/y2 + float64(f)*math.Pow(1.0+y2, -float64(periods))
	ans := fmt2(price)
	q := fmt.Sprintf("Um título com cupom semestral tem valor de face de %d dólares, taxa de cupom anual de %d por cento e %d anos até o vencimento. Se o rendimento composto semestralmente é de %d por cento ao ano, qual é o seu preço em dólares, arredondado para 2 casas decimais?", f, cPct, n, yPct)
	ex := fmt.Sprintf("Há %d períodos semestrais, cada cupom é de %s dólares e o rendimento periódico é $%d/200$. Assim, $P = %s\\frac{1-(1+%d/200)^{-%d}}{%d/200} + \\frac{%d}{(1+%d/200)^{%d}} = %s$ dólares.", periods, fmt2(coupon), yPct, fmt2(coupon), yPct, periods, yPct, f, yPct, periods, ans)
	return mkProblem(cid, "bond_price_semiannual", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"USD", "Desconto de cupom semestral pelo rendimento nominal dividido por dois", "Os cupons ocorrem a cada semestre e o rendimento é cotado com capitalização semestral", "Ao par, a taxa de cupom semestral é igual ao rendimento periódico"})
}

func genBondPricingKP3(cid string, kp int) generator.Problem {
	f := pickInt([]int{500, 1000, 5000})
	cPct := limit(2, 10)
	dPeriod := pickInt([]int{182, 360, 365})
	dAcc := limit(1, dPeriod-1)
	accrued := float64(f) * float64(cPct) / 100.0 * float64(dAcc) / float64(dPeriod)
	ans := fmt2(accrued)
	q := fmt.Sprintf("Um título com valor de face de %d dólares paga um cupom anual de %d por cento. Há %d dias no período de cupom atual e %d dias se passaram desde o último cupom. Qual é o juro acumulado em dólares usando a convenção real-sobre-período, arredondado para 2 casas decimais?", f, cPct, dPeriod, dAcc)
	ex := fmt.Sprintf("O cupom anual é $%d\\times %d/100$ dólares. O juro acumulado o rateia por $%d/%d$, resultando em $%s$ dólares.", f, cPct, dAcc, dPeriod, ans)
	return mkProblem(cid, "bond_accrued", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "dPeriod": itoa(dPeriod), "dAccrued": itoa(dAcc),
	}, finMeta{"USD", "Juro acumulado linear dentro do período de cupom", "Dias reais decorridos divididos pelos dias no período de cupom", "Na data do cupom o juro acumulado é zero; no final do período é igual ao cupom integral"})
}

// 4. finmath.fi.ytm

func genYTMKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	p := limit(f*6/10, f*95/100)
	n := limit(1, 10)
	y := (math.Pow(float64(f)/float64(p), 1.0/float64(n)) - 1.0) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("Um título de cupom zero com valor de face de %d dólares vence em %d anos e é negociado hoje a %d dólares. Qual é o seu rendimento anual até o vencimento em por cento, arredondado para 2 casas decimais?", f, n, p)
	ex := fmt.Sprintf("Um título de cupom zero satisfaz $P = F/(1+y)^n$, então $y = 100\\left[(%d/%d)^{1/%d}-1\\right] = %s$ por cento.", f, p, n, ans)
	return mkProblem(cid, "ytm_zero", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "P": itoa(p), "n": itoa(n),
	}, finMeta{"por cento ao ano", "Rendimento efetivo anual até o vencimento", "Título de cupom zero mantido até o vencimento, sem inadimplência", "P=F dá y=0; vencimento mais longo reduz o rendimento anual para um desconto fixo"})
}

func genYTMKP2(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	p := limit(f*85/100, f*105/100)
	coupon := float64(f) * float64(cPct) / 100.0
	y := (coupon + float64(f) - float64(p)) / float64(p) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("Um título de um ano tem valor de face de %d dólares, taxa de cupom anual de %d por cento e preço atual de %d dólares. Qual é o seu rendimento até o vencimento em por cento, arredondado para 2 casas decimais?", f, cPct, p)
	ex := fmt.Sprintf("O cupom é $%d\\times %d/100 = %s$ dólares. Com um ano restante, $y = 100\\times\\frac{%s+%d-%d}{%d} = %s$ por cento.", f, cPct, fmt2(coupon), fmt2(coupon), f, p, p, ans)
	return mkProblem(cid, "ytm_one_year", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "P": itoa(p),
	}, finMeta{"por cento ao ano", "Rendimento de carregamento de um ano incluindo cupom e convergência de preço", "Uma data de cupom restante e pagamento certo", "Ao par, com cupom igual ao rendimento, a fórmula retorna a taxa de cupom"})
}

func genYTMKP3(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	p := limit(f*85/100, f*105/100)
	coupon := float64(f) * float64(cPct) / 100.0
	pf := float64(p)
	x := (coupon + math.Sqrt(coupon*coupon+4.0*pf*(coupon+float64(f)))) / (2.0 * pf)
	y := (x - 1.0) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("Um título de dois anos com cupom anual tem valor de face de %d dólares, taxa de cupom de %d por cento e preço de %d dólares. Qual é o seu rendimento até o vencimento em por cento, arredondado para 2 casas decimais?", f, cPct, p)
	ex := fmt.Sprintf("Com cupom $C=%s$ dólares, $P = C/(1+y) + (C+F)/(1+y)^2$. Fazendo $x=1+y$, obtém-se $%d x^2 - %s x - %s = 0$, logo $x = %s$ e $y = %s$ por cento.", fmt2(coupon), p, fmt2(coupon), fmt2(coupon+float64(f)), fmt4(x), ans)
	return mkProblem(cid, "ytm_two_year", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "P": itoa(p),
	}, finMeta{"por cento ao ano", "Taxa interna de retorno a partir dos fluxos de caixa anuais do título", "Dois fluxos de caixa datados e uma única taxa de desconto positiva", "À medida que o preço se aproxima do valor de face, o rendimento se aproxima da taxa de cupom"})
}

// 5. finmath.fi.duration

func genDurationKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 8)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := 0.0
	weighted := 0.0
	for t := 1; t <= n; t++ {
		cf := coupon
		if t == n {
			cf += float64(f)
		}
		pv := cf / math.Pow(1.0+y, float64(t))
		price += pv
		weighted += float64(t) * pv
	}
	dur := weighted / price
	ans := fmt2(dur)
	q := fmt.Sprintf("Um título com cupom anual tem valor de face de %d dólares, taxa de cupom de %d por cento, rendimento de %d por cento e %d anos até o vencimento. Qual é a sua duração de Macaulay em anos, arredondada para 2 casas decimais?", f, cPct, yPct, n)
	ex := fmt.Sprintf("Desconte cada fluxo de caixa a %d por cento, pondere seu tempo pela sua participação no valor presente e divida pelo preço do título. A duração de Macaulay é $D = \\sum t w_t = %s$ anos.", yPct, ans)
	return mkProblem(cid, "duration_macaulay", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"years", "Tempo médio ponderado pelo valor presente até os fluxos de caixa", "Fluxos de caixa anuais fixos descontados a uma curva de rendimento plana", "O limite de cupom zero dá duração igual ao vencimento; uma perpetuidade se aproxima de (1+y)/y"})
}

func genDurationKP2(cid string, kp int) generator.Problem {
	dMac := limit(2, 15)
	yPct := limit(2, 12)
	dMod := float64(dMac) / (1.0 + float64(yPct)/100.0)
	ans := fmt2(dMod)
	q := fmt.Sprintf("Um título tem duração de Macaulay de %d anos e rendimento até o vencimento anual de %d por cento. Qual é a sua duração modificada em anos, arredondada para 2 casas decimais?", dMac, yPct)
	ex := fmt.Sprintf("A duração modificada é $D_{mod} = D_{Mac}/(1+y) = %d/(1+%d/100) = %s$ anos.", dMac, yPct, ans)
	return mkProblem(cid, "duration_modified", kp, q, ans, ex, map[string]string{
		"Dmac": itoa(dMac), "yPct": itoa(yPct),
	}, finMeta{"years", "Duração modificada a partir da duração de Macaulay anual e do rendimento", "Capitalização anual e deslocamento plano do rendimento", "Rendimento zero deixa a duração modificada igual à duração de Macaulay"})
}

func genDurationKP3(cid string, kp int) generator.Problem {
	dMod := limit(2, 12)
	dyPct := limit(1, 5)
	pctChange := -float64(dMod) * float64(dyPct)
	ans := fmt2(pctChange)
	q := fmt.Sprintf("Uma carteira de títulos tem duração modificada de %d anos. Se o seu rendimento subir %d pontos percentuais, qual é a variação percentual aproximada de primeira ordem do preço, arredondada para 2 casas decimais?", dMod, dyPct)
	ex := fmt.Sprintf("A aproximação linear pela duração é $\\frac{\\Delta P}{P} \\approx -D_{mod}\\Delta y = -%d\\times\\frac{%d}{100} = %s$ como decimal, então a variação percentual é %s por cento.", dMod, dyPct, fmt4(-float64(dMod)*float64(dyPct)/100.0), ans)
	return mkProblem(cid, "duration_price_move", kp, q, ans, ex, map[string]string{
		"Dmod": itoa(dMod), "dyPct": itoa(dyPct),
	}, finMeta{"percent", "Sensibilidade de preço de primeira ordem pela duração modificada", "Pequeno deslocamento paralelo do rendimento com fluxos de caixa inalterados", "Variação zero do rendimento dá variação de preço de primeira ordem zero"})
}

// 6. finmath.fi.convexity_immunization

func genConvexityKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 8)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := 0.0
	weighted := 0.0
	for t := 1; t <= n; t++ {
		cf := coupon
		if t == n {
			cf += float64(f)
		}
		price += cf / math.Pow(1.0+y, float64(t))
		weighted += float64(t) * float64(t+1) * cf / math.Pow(1.0+y, float64(t+2))
	}
	conv := weighted / price
	ans := fmt2(conv)
	q := fmt.Sprintf("Um título com cupom anual tem valor de face de %d dólares, taxa de cupom de %d por cento, rendimento de %d por cento e %d anos até o vencimento. Qual é a sua convexidade anual, arredondada para 2 casas decimais?", f, cPct, yPct, n)
	ex := fmt.Sprintf("A convexidade anual é $C = \\frac{1}{P}\\sum_{t=1}^{%d} \\frac{t(t+1)CF_t}{(1+%d/100)^{t+2}} = %s$.", n, yPct, ans)
	return mkProblem(cid, "convexity_bond", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"anos ao quadrado", "Convexidade de título com capitalização anual", "Fluxos de caixa fixos e curva de rendimento plana", "A convexidade é positiva para títulos sem opções e cresce com o vencimento"})
}

func genConvexityKP2(cid string, kp int) generator.Problem {
	dMod := limit(2, 12)
	conv := limit(2, 20)
	dyPct := limit(1, 5)
	pct := -float64(dMod)*float64(dyPct) + 0.5*float64(conv)*float64(dyPct)*float64(dyPct)/100.0
	ans := fmt2(pct)
	q := fmt.Sprintf("Uma carteira de títulos tem duração modificada de %d anos e convexidade %d. Se os rendimentos subirem %d pontos percentuais, qual é a variação percentual de preço estimada por duração mais convexidade, arredondada para 2 casas decimais?", dMod, conv, dyPct)
	ex := fmt.Sprintf("Com $\\Delta y = %d/100$, a estimativa é $100(-D_{mod}\\Delta y + \\frac{1}{2}C\\Delta y^2) = -%d\\times %d + \\frac{1}{2}\\times %d\\times %d^2/100 = %s$ por cento.", dyPct, dMod, dyPct, conv, dyPct, ans)
	return mkProblem(cid, "convexity_price_adjust", kp, q, ans, ex, map[string]string{
		"Dmod": itoa(dMod), "Cx": itoa(conv), "dyPct": itoa(dyPct),
	}, finMeta{"percent", "Sensibilidade de preço de Taylor de segunda ordem", "Deslocamento paralelo do rendimento com duração e convexidade fixas", "Com variação zero no rendimento, ambos os termos se anulam; a convexidade adiciona uma correção positiva"})
}

func genConvexityKP3(cid string, kp int) generator.Problem {
	d1 := limit(2, 6)
	d2 := limit(9, 15)
	dl := limit(d1+1, d2-1)
	w1 := float64(d2-dl) / float64(d2-d1) * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("Uma carteira de passivos tem duration de %d anos. Dois títulos imunizantes têm durations de %d anos e %d anos. Qual porcentagem do valor da carteira deve ser alocada no primeiro título para igualar a duration do passivo, arredondada para 2 casas decimais?", dl, d1, d2)
	ex := fmt.Sprintf("A imunização por duration exige $w_1(%d)+(1-w_1)(%d)=%d$, então $w_1 = \\frac{%d-%d}{%d-%d} = %s$ como decimal, o que equivale a %s por cento.", d1, d2, dl, d2, dl, d2, d1, fmt4(float64(d2-dl)/float64(d2-d1)), ans)
	return mkProblem(cid, "immunization_weight", kp, q, ans, ex, map[string]string{
		"D1": itoa(d1), "D2": itoa(d2), "DL": itoa(dl),
	}, finMeta{"por cento da carteira", "Imunização de duration com dois títulos", "Dois títulos de duration positiva delimitam a duration do passivo", "Duration do passivo igual a D1 dá w1=100 por cento; igual a D2 dá w1=0"})
}

// 7. finmath.fi.spot_rates

func genSpotRatesKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	sPct := limit(2, 10)
	t := limit(1, 10)
	price := float64(f) / math.Pow(1.0+float64(sPct)/100.0, float64(t))
	ans := fmt2(price)
	q := fmt.Sprintf("Um título de cupom zero com valor de face de %d dólares vence em %d anos. A taxa à vista de %d anos é de %d por cento com capitalização anual. Qual é o preço do título em dólares, arredondado para 2 casas decimais?", f, t, t, sPct)
	ex := fmt.Sprintf("O fator de desconto à vista é $(1+%d/100)^{-%d}$, então $P = %d(1+%d/100)^{-%d} = %s$ dólares.", sPct, t, f, sPct, t, ans)
	return mkProblem(cid, "spot_zero_price", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "sPct": itoa(sPct), "t": itoa(t),
	}, finMeta{"USD", "Desconto pela taxa à vista anual", "Título de cupom zero sem risco de inadimplência mantido até o vencimento", "s=0 dá preço igual ao valor de face; taxa ou vencimento maiores reduzem o preço"})
}

func genSpotRatesKP2(cid string, kp int) generator.Problem {
	s1Pct := limit(2, 10)
	cPct := limit(2, 10)
	c := float64(cPct)
	s1 := float64(s1Pct) / 100.0
	denom := 100.0 - c/(1.0+s1)
	s2 := (math.Sqrt((100.0+c)/denom) - 1.0) * 100.0
	ans := fmt2(s2)
	q := fmt.Sprintf("Um título de cupom zero de 1 ano tem taxa à vista de %d por cento e um título ao par de 2 anos com cupom anual tem taxa de cupom de %d por cento e é negociado ao valor de face 100. Qual é a taxa à vista de 2 anos em por cento, arredondada para 2 casas decimais?", s1Pct, cPct)
	ex := fmt.Sprintf("A precificação ao par dá $100 = \\frac{%d}{1+%d/100} + \\frac{100+%d}{(1+s_2)^2}$. Resolvendo, obtém-se $(1+s_2)^2 = \\frac{100+%d}{100-%d/(1+%d/100)}$ e $s_2 = %s$ por cento.", cPct, s1Pct, cPct, cPct, cPct, s1Pct, ans)
	return mkProblem(cid, "spot_bootstrap_s2", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "cPct": itoa(cPct),
	}, finMeta{"por cento ao ano", "Bootstrapping da taxa à vista de 2 anos a partir de um título ao par", "Cupons anuais e precificação de título ao par sem risco de inadimplência", "Se o cupom ao par for igual à taxa à vista de 1 ano, a taxa à vista de 2 anos será igual a ela"})
}

func genSpotRatesKP3(cid string, kp int) generator.Problem {
	dPct := limit(78, 98)
	t := limit(1, 5)
	s := (math.Pow(100.0/float64(dPct), 1.0/float64(t)) - 1.0) * 100.0
	ans := fmt2(s)
	q := fmt.Sprintf("Um título de cupom zero que paga valor de face de 100 dólares no vencimento em %d anos é negociado hoje a %d dólares. Qual é a taxa à vista anual implícita em por cento, arredondada para 2 casas decimais?", t, dPct)
	ex := fmt.Sprintf("De $%d = 100/(1+s)^{%d}$ obtemos $s = 100\\left[(100/%d)^{1/%d}-1\\right] = %s$ por cento.", dPct, t, dPct, t, ans)
	return mkProblem(cid, "spot_from_discount", kp, q, ans, ex, map[string]string{
		"dPct": itoa(dPct), "t": itoa(t),
	}, finMeta{"por cento ao ano", "Taxa à vista anual implícita por um preço de cupom zero", "Fator de desconto positivo abaixo do par e capitalização anual", "Preço tendendo a 100 dá taxa à vista tendendo a zero; t maior atenua a taxa anualizada"})
}

// 8. finmath.fi.forward_rates

func genForwardRatesKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	f := (math.Pow(1.0+s2, 2)/(1.0+s1) - 1.0) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("A taxa à vista de 1 ano é %d por cento e a taxa à vista de 2 anos é %d por cento, ambas anuais. Qual é a taxa a termo implícita de 1 ano daqui a um ano em por cento, arredondada para 2 casas decimais?", s1Pct, s2Pct)
	ex := fmt.Sprintf("A ausência de arbitragem exige $(1+%d/100)(1+f)=(1+%d/100)^2$, então $f = 100\\left[(1+%d/100)^2/(1+%d/100)-1\\right] = %s$ por cento.", s1Pct, s2Pct, s2Pct, s1Pct, ans)
	return mkProblem(cid, "forward_1y1y", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"por cento ao ano", "Taxa a termo por ausência de arbitragem com capitalização discreta anual", "Taxas de cupom zero sem risco de inadimplência com capitalização anual", "Curva à vista plana dá taxa a termo igual à taxa à vista"})
}

func genForwardRatesKP2(cid string, kp int) generator.Problem {
	t1 := limit(1, 3)
	t2 := limit(t1+1, 6)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	f := (math.Pow((math.Pow(1.0+s2, float64(t2))/math.Pow(1.0+s1, float64(t1))), 1.0/float64(t2-t1)) - 1.0) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("A taxa à vista de %d anos é %d por cento e a taxa à vista de %d anos é %d por cento, ambas anuais. Qual é a taxa a termo implícita para o período do ano %d ao ano %d em por cento, arredondada para 2 casas decimais?", t1, s1Pct, t2, s2Pct, t1, t2)
	ex := fmt.Sprintf("Igualando os fatores de crescimento, obtém-se $(1+%d/100)^{%d}(1+f)^{%d}=(1+%d/100)^{%d}$, logo $f = %s$ por cento.", s1Pct, t1, t2-t1, s2Pct, t2, ans)
	return mkProblem(cid, "forward_general", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "t1": itoa(t1), "t2": itoa(t2),
	}, finMeta{"por cento ao ano", "Taxa a termo com capitalização discreta anual em um intervalo intermediário", "Taxas de cupom zero em dois vencimentos sem arbitragem", "Quando t2-t1=1, isso se reduz à fórmula padrão da taxa a termo de 1 ano"})
}

func genForwardRatesKP3(cid string, kp int) generator.Problem {
	t1 := limit(1, 2)
	t2 := limit(t1+1, 6)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	price := 100.0 * math.Pow(1.0+float64(s1Pct)/100.0, float64(t1)) / math.Pow(1.0+float64(s2Pct)/100.0, float64(t2))
	ans := fmt2(price)
	q := fmt.Sprintf("A taxa à vista de %d anos é %d por cento e a taxa à vista de %d anos é %d por cento, ambas anuais. Qual é o preço a termo hoje, por ausência de arbitragem, de um título de cupom zero que paga 100 dólares no ano %d e é comprado no ano %d, arredondado para 2 casas decimais?", t1, s1Pct, t2, s2Pct, t2, t1)
	ex := fmt.Sprintf("O preço a termo do cupom zero é $100(1+%d/100)^{%d}/(1+%d/100)^{%d} = %s$ dólares por ausência de arbitragem.", s1Pct, t1, s2Pct, t2, ans)
	return mkProblem(cid, "forward_zero_price", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "t1": itoa(t1), "t2": itoa(t2),
	}, finMeta{"USD", "Preço a termo por ausência de arbitragem de um título de cupom zero", "Taxas spot anuais livres de risco e um contrato a termo fixo", "Se a curva spot for plana, o preço a termo é igual ao preço spot"})
}

// 9. finmath.fi.interest_rate_swaps

func genSwapsKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	df1 := 1.0 / (1.0 + float64(s1Pct)/100.0)
	df2 := 1.0 / math.Pow(1.0+float64(s2Pct)/100.0, 2)
	par := (1.0 - df2) / (df1 + df2) * 100.0
	ans := fmt2(par)
	q := fmt.Sprintf("A taxa spot de 1 ano é %d por cento e a taxa spot de 2 anos é %d por cento, ambas anuais. Qual é a taxa par de swap anual para um swap de taxa de juros de 2 anos em por cento, arredondada para 2 casas decimais?", s1Pct, s2Pct)
	ex := fmt.Sprintf("Os fatores de desconto são $d_1 = 1/(1+%d/100)$ e $d_2 = 1/(1+%d/100)^2$. A taxa par de swap é $100(1-d_2)/(d_1+d_2) = %s$ por cento.", s1Pct, s2Pct, ans)
	return mkProblem(cid, "swap_par_2y", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"por cento ao ano", "Taxa par de swap anual fixa versus flutuante", "Desconto livre de risco com datas de pagamento anuais e sem spread", "Curva plana resulta em taxa par de swap igual à taxa spot"})
}

func genSwapsKP2(cid string, kp int) generator.Problem {
	notional := pickInt([]int{1000, 5000, 10000, 100000})
	cPct := limit(2, 8)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	df1 := 1.0 / (1.0 + float64(s1Pct)/100.0)
	df2 := 1.0 / math.Pow(1.0+float64(s2Pct)/100.0, 2)
	c := float64(cPct) / 100.0
	val := float64(notional) * (1.0 - c*df1 - (1.0+c)*df2)
	ans := fmt2(val)
	q := fmt.Sprintf("Um swap de taxa de juros de 2 anos sobre notional de %d dólares tem o pagador da taxa fixa pagando %d por cento ao ano e recebendo flutuante. As taxas spot de 1 ano e 2 anos são %d por cento e %d por cento. Qual é o valor do swap para o pagador da taxa fixa na data de início em dólares, arredondado para 2 casas decimais?", notional, cPct, s1Pct, s2Pct)
	ex := fmt.Sprintf("A perna flutuante vale o notional e a perna fixa vale $N[c d_1 + (1+c)d_2]$. Assim, $V = %d[1 - %d\\times d_1 - (1+%d/100)d_2] = %s$ dólares com $d_1 = 1/(1+%d/100)$ e $d_2 = 1/(1+%d/100)^2$.", notional, cPct, cPct, ans, s1Pct, s2Pct)
	return mkProblem(cid, "swap_value_fixed_payer", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "cPct": itoa(cPct), "s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"USD", "Valor do swap como perna flutuante menos perna fixa", "Duas datas de liquidação anuais sobre fatores de desconto livres de risco", "Cupom fixo igual à taxa par de swap resulta em valor zero na data de início"})
}

func genSwapsKP3(cid string, kp int) generator.Problem {
	notional := limit(100, 1000) * 1000
	cPct := limit(1, 9)
	fPct := limit(1, 10)
	days := pickInt([]int{90, 180, 270, 360})
	net := float64(notional) * float64(fPct-cPct) / 100.0 * float64(days) / 360.0
	ans := fmt2(net)
	q := fmt.Sprintf("Um swap sobre notional de %d dólares tem uma taxa fixa de %d por cento e uma taxa flutuante de %d por cento para um período de accrual de %d dias na base actual/360. Qual é o pagamento líquido recebido pelo pagador da taxa fixa em dólares, arredondado para 2 casas decimais?", notional, cPct, fPct, days)
	ex := fmt.Sprintf("O pagador da taxa fixa recebe flutuante e paga fixo, então o fluxo de caixa líquido é $%d\\times(%d-%d)/100\\times %d/360 = %s$ dólares.", notional, fPct, cPct, days, ans)
	return mkProblem(cid, "swap_net_payment", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "cPct": itoa(cPct), "fPct": itoa(fPct), "days": itoa(days),
	}, finMeta{"USD", "Liquidação de swap de período único na base actual/360", "Um período de accrual com taxas fixa e flutuante conhecidas", "Flutuante igual a fixo resulta em pagamento líquido zero; um valor negativo significa que o pagador da taxa fixa deve"})
}

// 10. finmath.fi.fra_futures

func genFRAKP1(cid string, kp int) generator.Problem {
	notional := pickInt([]int{500000, 1000000, 2000000, 5000000})
	rkPct := limit(1, 8)
	rmPct := limit(rkPct+1, rkPct+4)
	days := pickInt([]int{90, 180, 270, 360})
	dt := float64(days) / 360.0
	settle := float64(notional) * (float64(rmPct-rkPct) / 100.0) * dt / (1.0 + float64(rmPct)/100.0*dt)
	ans := fmt2(settle)
	q := fmt.Sprintf("Um contrato a termo de taxa de juros sobre notional de %d dólares estabelece uma taxa fixa de %d por cento por %d dias na base actual/360. Na liquidação, a taxa de mercado é %d por cento. A posição comprada recebe flutuante e paga fixo. Qual é a liquidação recebida pela posição comprada em dólares, arredondada para 2 casas decimais?", notional, rkPct, days, rmPct)
	ex := fmt.Sprintf("O ganho não descontado é $N(R_m-R_k)\\frac{d}{360} = %d\\times(%d-%d)/100\\times %d/360$. Descontando para a liquidação, obtém-se $\\frac{%d\\times(%d-%d)/100\\times %d/360}{1+%d/100\\times %d/360} = %s$ dólares.", notional, rmPct, rkPct, days, notional, rmPct, rkPct, days, rmPct, days, ans)
	return mkProblem(cid, "fra_settlement", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "rkPct": itoa(rkPct), "rmPct": itoa(rmPct), "days": itoa(days),
	}, finMeta{"USD", "Liquidação em dinheiro de contrato a termo de taxa de juros na base actual/360", "Período único de accrual com ganho positivo para a posição comprada", "Quando o mercado é igual à taxa contratada, a liquidação é zero; um movimento de 1 ponto-base escala com o notional e os dias"})
}

func genFRAKP2(cid string, kp int) generator.Problem {
	q := limit(90, 98)
	notional := limit(1, 10) * 500000
	interest := float64(notional) * float64(100-q) / 100.0 * 90.0 / 360.0
	ans := fmt2(interest)
	qtext := fmt.Sprintf("Um contrato futuro de Eurodólar de 90 dias cota um preço de %d. Usando a convenção de que a taxa implícita é igual a 100 menos a cotação em por cento, qual é o juro implícito de 90 dias sobre um notional de %d dólares na base actual/360, arredondado para 2 casas decimais?", q, notional)
	ex := fmt.Sprintf("A taxa simples implícita é $100-%d = %d$ por cento. Para 90 dias na base actual/360, o juro é $%d\\times %d/100\\times 90/360 = %s$ dólares.", q, 100-q, notional, 100-q, ans)
	return mkProblem(cid, "fra_eurodollar_interest", kp, qtext, ans, ex, map[string]string{
		"Q": itoa(q), "N": itoa(notional),
	}, finMeta{"USD", "Taxa implícita de futuros de Eurodólar e accrual actual/360", "Período de mercado monetário de 90 dias com accrual linear", "Uma cotação 0,01 maior reduz a taxa implícita em 1 ponto-base"})
}

func genFRAKP3(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 8)
	s2Pct := limit(s1Pct+1, s1Pct+6)
	d1 := limit(1, 3) * 90
	d2 := d1 + limit(1, 3)*90
	a := 1.0 + float64(s1Pct)/100.0*float64(d1)/360.0
	b := 1.0 + float64(s2Pct)/100.0*float64(d2)/360.0
	f := (b/a - 1.0) * 360.0 / float64(d2-d1) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("A taxa spot de mercado monetário de %d dias é %d por cento e a taxa spot de %d dias é %d por cento na base actual/360. Qual é a taxa a termo simples implícita para o período do dia %d ao dia %d em por cento, arredondada para 2 casas decimais?", d1, s1Pct, d2, s2Pct, d1, d2)
	ex := fmt.Sprintf("A ausência de arbitragem iguala os fatores de crescimento: $(1+%d/100\\times %d/360)(1+f\\times %d/360)=1+%d/100\\times %d/360$. Resolvendo, obtém-se $f = %s$ por cento.", s1Pct, d1, d2-d1, s2Pct, d2, ans)
	return mkProblem(cid, "fra_implied_forward", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "d1": itoa(d1), "d2": itoa(d2),
	}, finMeta{"por cento ao ano", "Taxa de contrato a termo de taxa de juros simples na base actual/360", "Accrual de mercado monetário sem capitalização dentro de cada período", "Taxas spot com inclinação ascendente produzem uma taxa a termo acima da taxa spot mais longa"})
}
