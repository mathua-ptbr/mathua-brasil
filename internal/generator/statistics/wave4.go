package statistics

// Wave 4 statistics: ten concepts. Every family asks for an integer count,
// statistic or coded conclusion and publishes its operands in Facts.

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave4(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"stat.infer.bootstrap":          "bootstrap",
		"stat.test.permutation":         "permutation",
		"stat.test.wilcoxon":            "wilcoxon",
		"stat.test.mann_whitney":        "mann_whitney",
		"stat.infer.kaplan_meier":       "kaplan_meier",
		"stat.infer.credible_interval":  "credible_interval",
		"stat.reg.information_criteria": "information_criteria",
		"stat.reg.quantile":             "quantile_regression",
		"stat.reg.poisson":              "poisson_regression",
		"stat.data.missing":             "missing_data",
	} {
		reg.Register(id, &w4StatGen{kind: kind})
	}
}

type w4StatGen struct{ kind string }

func (g *w4StatGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "bootstrap":
		return w4Bootstrap(kp)
	case "permutation":
		return w4Permutation(kp)
	case "wilcoxon":
		return w4Wilcoxon(kp)
	case "mann_whitney":
		return w4MannWhitney(kp)
	case "kaplan_meier":
		return w4KaplanMeier(kp)
	case "credible_interval":
		return w4CredibleInterval(kp)
	case "information_criteria":
		return w4InformationCriteria(kp)
	case "quantile_regression":
		return w4QuantileRegression(kp)
	case "poisson_regression":
		return w4PoissonRegression(kp)
	case "missing_data":
		return w4MissingData(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w4S(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w4SI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w4SR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w4Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w4SSum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

func w4Bootstrap(kp int) generator.Problem {
	xs := []int{w4SR(1, 9), w4SR(1, 9), w4SR(1, 9), w4SR(1, 9)}
	f := map[string]string{}
	f["sample"] = fmt.Sprintf("%d,%d,%d,%d", xs[0], xs[1], xs[2], xs[3])
	switch kp {
	case 1:
		var idx []int
		var vals []int
		for {
			idx = []int{w4SR(0, 3), w4SR(0, 3), w4SR(0, 3), w4SR(0, 3)}
			vals = []int{xs[idx[0]], xs[idx[1]], xs[idx[2]], xs[idx[3]]}
			if w4SSum(vals)%4 == 0 {
				break
			}
		}
		f["indices"] = fmt.Sprintf("%d,%d,%d,%d", idx[0]+1, idx[1]+1, idx[2]+1, idx[3]+1)
		ans := w4SSum(vals) / 4
		return w4S(kp, fmt.Sprintf("Uma reamostragem bootstrap da amostra %v usa os índices %v. Qual é a média da reamostragem? (digite um número)", xs, []int{idx[0] + 1, idx[1] + 1, idx[2] + 1, idx[3] + 1}), strconv.Itoa(ans),
			fmt.Sprintf("Pegue os quatro valores indexados %v, some-os e divida por 4. A média é %d.", vals, ans), f)
	case 2:
		b := w4SR(100, 400)
		f["B"] = strconv.Itoa(b)
		idx := (b + 39) / 40
		return w4S(kp, fmt.Sprintf("Para B=%d réplicas bootstrap, o percentil 2,5 pelo método do posto mais próximo é qual estatística de ordem (base 1)? (digite um número)", b), strconv.Itoa(idx),
			fmt.Sprintf("Use ceil(0,025 B) = ceil(%d/40) = %d.", b, idx), f)
	default:
		v := w4SR(1, 9)
		f["sd"] = strconv.Itoa(v)
		return w4S(kp, fmt.Sprintf("Uma distribuição bootstrap tem desvio padrão %d. Qual é a sua variância? (digite um número)", v), strconv.Itoa(v*v),
			fmt.Sprintf("A variância é o quadrado do desvio padrão: %d ao quadrado é %d.", v, v*v), f)
	}
}

func w4Permutation(kp int) generator.Problem {
	var g1, g2 []int
	for {
		g1 = []int{w4SR(1, 9), w4SR(1, 9), w4SR(1, 9)}
		g2 = []int{w4SR(1, 9), w4SR(1, 9), w4SR(1, 9)}
		if w4SSum(g1)%3 == 0 && w4SSum(g2)%3 == 0 {
			break
		}
	}
	f := map[string]string{}
	f["group1"] = fmt.Sprintf("%d,%d,%d", g1[0], g1[1], g1[2])
	f["group2"] = fmt.Sprintf("%d,%d,%d", g2[0], g2[1], g2[2])
	diff := w4SSum(g1)/3 - w4SSum(g2)/3
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("A diferença observada entre as médias de %v e %v é média(grupo1) menos média(grupo2). Qual é? (digite um número)", g1, g2), strconv.Itoa(diff),
			fmt.Sprintf("A primeira média é %d e a segunda é %d, então a diferença é %d.", w4SSum(g1)/3, w4SSum(g2)/3, diff), f)
	case 2:
		n := w4SR(5, 8)
		r := w4SR(2, n-2)
		c := 1
		for i := 1; i <= r; i++ {
			c = c * (n - r + i) / i
		}
		f["n"] = strconv.Itoa(n)
		f["group_size"] = strconv.Itoa(r)
		return w4S(kp, fmt.Sprintf("Com %d observações divididas em um grupo de %d e um grupo de %d, quantas atribuições distintas de rótulos existem? (digite um número)", n, r, n-r), strconv.Itoa(c),
			fmt.Sprintf("Escolha as posições do grupo menor: C(%d,%d)=%d.", n, r, c), f)
	default:
		stats := []int{diff, diff + 1, -diff, diff - 1, 0, 2, -2}
		f["permutation_stats"] = fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d", stats[0], stats[1], stats[2], stats[3], stats[4], stats[5], stats[6])
		count := 0
		for _, s := range stats {
			if w4Abs(s) >= w4Abs(diff) {
				count++
			}
		}
		return w4S(kp, fmt.Sprintf("A diferença observada é %d. Sete diferenças permutadas são %v. Quantas são pelo menos tão extremas em valor absoluto? (digite um número)", diff, stats), strconv.Itoa(count),
			fmt.Sprintf("Conte as entradas cujo valor absoluto é pelo menos %d. Há %d.", w4Abs(diff), count), f)
	}
}

func w4Wilcoxon(kp int) generator.Problem {
	// Paired differences with distinct absolute values avoid tie handling.
	base := []int{1, 2, 3, 4, 5}
	diffs := make([]int, 5)
	for i := 0; i < 5; i++ {
		diffs[i] = base[i]
		if rand.Intn(2) == 0 {
			diffs[i] = -diffs[i]
		}
	}
	type pair struct {
		abs, sign int
	}
	ps := make([]pair, 5)
	for i, d := range diffs {
		a := d
		if a < 0 {
			a = -a
		}
		ps[i] = pair{a, d}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].abs < ps[j].abs })
	pos, neg := 0, 0
	for rank, p := range ps {
		if p.sign > 0 {
			pos += rank + 1
		} else {
			neg += rank + 1
		}
	}
	f := map[string]string{}
	f["differences"] = fmt.Sprintf("%d,%d,%d,%d,%d", diffs[0], diffs[1], diffs[2], diffs[3], diffs[4])
	w4SI(f, "positive_rank_sum", pos)
	w4SI(f, "negative_rank_sum", neg)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Para as diferenças pareadas %v, ordene os valores absolutos e some os postos das diferenças positivas. Qual é a soma? (digite um número)", diffs), strconv.Itoa(pos),
			fmt.Sprintf("A soma dos postos sinalizados positivos é %d.", pos), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Para as diferenças pareadas %v, qual é a soma dos postos das diferenças negativas? (digite um número)", diffs), strconv.Itoa(neg),
			fmt.Sprintf("A soma dos postos sinalizados negativos é %d.", neg), f)
	default:
		stat := pos
		if neg < stat {
			stat = neg
		}
		return w4S(kp, fmt.Sprintf("Para as diferenças pareadas %v, qual é a estatística do teste de postos sinalizados de Wilcoxon, a menor das duas somas de postos sinalizados? (digite um número)", diffs), strconv.Itoa(stat),
			fmt.Sprintf("A soma positiva é %d e a soma negativa é %d, então a menor é %d.", pos, neg, stat), f)
	}
}

func w4MannWhitney(kp int) generator.Problem {
	n1, n2 := 3, 4
	var g1 []int
	var g2 []int
	for {
		g1 = []int{w4SR(1, 12), w4SR(1, 12), w4SR(1, 12)}
		g2 = []int{w4SR(1, 12), w4SR(1, 12), w4SR(1, 12), w4SR(1, 12)}
		seen := map[int]bool{}
		ok := true
		for _, v := range append(append([]int{}, g1...), g2...) {
			if seen[v] {
				ok = false
				break
			}
			seen[v] = true
		}
		if ok {
			break
		}
	}
	type item struct {
		v  int
		g1 bool
	}
	var pooled []item
	for _, v := range g1 {
		pooled = append(pooled, item{v, true})
	}
	for _, v := range g2 {
		pooled = append(pooled, item{v, false})
	}
	sort.Slice(pooled, func(i, j int) bool { return pooled[i].v < pooled[j].v })
	r1 := 0
	for rank, it := range pooled {
		if it.g1 {
			r1 += rank + 1
		}
	}
	u1 := r1 - n1*(n1+1)/2
	u2 := n1*n2 - u1
	f := map[string]string{}
	f["group1"] = fmt.Sprintf("%d,%d,%d", g1[0], g1[1], g1[2])
	f["group2"] = fmt.Sprintf("%d,%d,%d,%d", g2[0], g2[1], g2[2], g2[3])
	w4SI(f, "rank_sum1", r1)
	w4SI(f, "u1", u1)
	w4SI(f, "u2", u2)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Junte as duas amostras %v e %v e ordene-as da menor para a maior. Qual é a soma dos postos do grupo 1? (digite um número)", g1, g2), strconv.Itoa(r1),
			fmt.Sprintf("O grupo 1 tem soma de postos %d.", r1), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Para as amostras %v e %v com soma de postos combinada %d para o grupo 1, qual é o U de Mann-Whitney para o grupo 1? (digite um número)", g1, g2, r1), strconv.Itoa(u1),
			fmt.Sprintf("U1 = R1 - n1(n1+1)/2 = %d - 6 = %d.", r1, u1), f)
	default:
		return w4S(kp, fmt.Sprintf("Para as amostras %v e %v, qual é U2 = n1 n2 - U1? (digite um número)", g1, g2), strconv.Itoa(u2),
			fmt.Sprintf("U2 = 3 vezes 4 menos %d = %d.", u1, u2), f)
	}
}

func w4KaplanMeier(kp int) generator.Problem {
	// Four observed event times, one censored observation, shifted together.
	shift := w4SR(0, 5)
	f := map[string]string{}
	f["times"] = fmt.Sprintf("%d,%d,%d,%d", shift+2, shift+4, shift+6, shift+8)
	f["censored"] = strconv.Itoa(shift + 5)
	switch kp {
	case 1:
		// S(2) = 3/4, ask the numerator.
		return w4S(kp, fmt.Sprintf("Para os tempos de evento %s com uma censura em %s, qual é o numerador de S(%d) quando a probabilidade de sobrevivência é escrita com denominador 4? (digite um número)", f["times"], f["censored"], shift+2), "3",
			fmt.Sprintf("No tempo %d, quatro sujeitos estão em risco e um evento ocorre, então a probabilidade de sobrevivência é 3/4. O numerador é 3.", shift+2), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Para os tempos de evento %s com uma censura em %s, quantos sujeitos estão em risco imediatamente antes do tempo %d? (digite um número)", f["times"], f["censored"], shift+4), "3",
			fmt.Sprintf("Um evento ocorreu no tempo %d, então três sujeitos permanecem em risco antes do tempo %d.", shift+2, shift+4), f)
	default:
		return w4S(kp, fmt.Sprintf("Para os tempos de evento %s com uma censura em %s, qual é o tempo de sobrevivência mediano? (digite um número)", f["times"], f["censored"]), strconv.Itoa(shift+4),
			fmt.Sprintf("A curva de sobrevivência cai para 0,5 ou menos pela primeira vez no tempo %d, então a mediana é %d.", shift+4, shift+4), f)
	}
}

func w4CredibleInterval(kp int) generator.Problem {
	a0, b0 := w4SR(1, 4), w4SR(1, 4)
	s, fcount := w4SR(2, 7), w4SR(2, 7)
	f := map[string]string{}
	w4SI(f, "prior_alpha", a0)
	w4SI(f, "prior_beta", b0)
	w4SI(f, "successes", s)
	w4SI(f, "failures", fcount)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Um prior Beta(%d,%d) é atualizado com %d sucessos. Qual é o alfa posterior? (digite um número)", a0, b0, s), strconv.Itoa(a0+s),
			fmt.Sprintf("O alfa posterior é o alfa do prior mais os sucessos: %d+%d=%d.", a0, s, a0+s), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Um prior Beta(%d,%d) é atualizado com %d fracassos. Qual é o beta posterior? (digite um número)", a0, b0, fcount), strconv.Itoa(b0+fcount),
			fmt.Sprintf("O beta posterior é o beta do prior mais os fracassos: %d+%d=%d.", b0, fcount, b0+fcount), f)
	default:
		return w4S(kp, fmt.Sprintf("Para o posterior Beta(%d,%d), qual é o denominador da média posterior alfa/(alfa+beta)? (digite um número)", a0+s, b0+fcount), strconv.Itoa(a0+s+b0+fcount),
			fmt.Sprintf("A média posterior tem denominador %d+%d=%d.", a0+s, b0+fcount, a0+s+b0+fcount), f)
	}
}

func w4InformationCriteria(kp int) generator.Problem {
	k := w4SR(2, 6)
	dev := w4SR(10, 40)
	f := map[string]string{}
	w4SI(f, "parameters", k)
	w4SI(f, "deviance", dev)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Um modelo tem %d parâmetros e -2 log da verossimilhança %d. Qual é o AIC? (insira um número)", k, dev), strconv.Itoa(dev+2*k),
			fmt.Sprintf("AIC = -2 log L + 2k = %d + %d = %d.", dev, 2*k, dev+2*k), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Para um modelo com %d parâmetros, qual é o termo de penalidade do AIC 2k? (insira um número)", k), strconv.Itoa(2*k),
			fmt.Sprintf("A penalidade do AIC é duas vezes o número de parâmetros: 2 vezes %d = %d.", k, 2*k), f)
	default:
		a, b := dev+2*k, dev+2*(k+1)
		f["aic_small"] = strconv.Itoa(a)
		f["aic_large"] = strconv.Itoa(b)
		return w4S(kp, fmt.Sprintf("Dois modelos aninhados têm AIC %d e %d. Qual tem o melhor AIC? Insira 1 para o primeiro e 2 para o segundo.", a, b), "1",
			fmt.Sprintf("Menor AIC é melhor. O primeiro modelo tem %d, que é menor que %d.", a, b), f)
	}
}

func w4QuantileRegression(kp int) generator.Problem {
	slope := w4SR(1, 4)
	intercept := w4SR(0, 6)
	x := w4SR(1, 5)
	f := map[string]string{}
	w4SI(f, "slope", slope)
	w4SI(f, "intercept", intercept)
	w4SI(f, "x", x)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Uma reta de regressão quantílica é y=%d x + %d. Qual é o valor previsto em x=%d? (insira um número)", slope, intercept, x), strconv.Itoa(slope*x+intercept),
			fmt.Sprintf("Substitua x=%d: %d vezes %d mais %d = %d.", x, slope, x, intercept, slope*x+intercept), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Uma reta de regressão quantílica é y=%d x + %d. Qual é o seu coeficiente angular? (insira um número)", slope, intercept), strconv.Itoa(slope),
			fmt.Sprintf("O coeficiente de x é o coeficiente angular, que é %d.", slope), f)
	default:
		return w4S(kp, fmt.Sprintf("Para a reta de regressão quantílica y=%d x + %d em x=%d, qual quantil é estimado minimizando a soma dos resíduos absolutos? Insira 2 para a mediana e 3 para o quartil superior.", slope, intercept, x), "2",
			"A perda check com tau=1/2 é metade do resíduo absoluto, então a mediana é o minimizador.", f)
	}
}

func w4PoissonRegression(kp int) generator.Problem {
	a := w4SR(-2, 2)
	b := w4SR(1, 3)
	x := w4SR(1, 4)
	f := map[string]string{}
	w4SI(f, "intercept", a)
	w4SI(f, "coefficient", b)
	w4SI(f, "x", x)
	switch kp {
	case 1:
		return w4S(kp, fmt.Sprintf("Uma regressão de Poisson tem log(taxa)=%d+%d x. Qual é o preditor linear em x=%d? (insira um número)", a, b, x), strconv.Itoa(a+b*x),
			fmt.Sprintf("Substitua x=%d: %d+%d vezes %d=%d.", x, a, b, x, a+b*x), f)
	case 2:
		return w4S(kp, fmt.Sprintf("Uma regressão de Poisson tem log(taxa)=%d+%d x. Em x=0 a taxa é e^a. Qual é a? (insira um número)", a, b), strconv.Itoa(a),
			fmt.Sprintf("Em x=0 o log da taxa é o intercepto %d, então a taxa é e elevado a %d.", a, a), f)
	default:
		return w4S(kp, fmt.Sprintf("Em log(taxa)=%d+%d x, a taxa é crescente ou decrescente em x? Insira 1 para crescente e 0 para decrescente.", a, b), "1",
			fmt.Sprintf("O coeficiente %d é positivo, então o log da taxa e a taxa aumentam com x.", b), f)
	}
}

func w4MissingData(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w4SR(3, 8)
		return w4S(kp, fmt.Sprintf("Um estudo mede %d variáveis e a ausência é independente tanto dos valores observados quanto dos não observados. Insira 1 para MCAR, 2 para MAR e 3 para MNAR.", n), "1",
			"MCAR é o mecanismo em que a ausência é independente dos valores dos dados.", map[string]string{"variables": strconv.Itoa(n)})
	case 2:
		m := w4SR(3, 8)
		step := 2 * w4SR(1, 3)
		vals := []int{m, m + step, m + 2*step, m + 3*step}
		mean := m + (3*step)/2
		f := map[string]string{"observed": fmt.Sprintf("%d,%d,%d,%d", vals[0], vals[1], vals[2], vals[3])}
		return w4S(kp, fmt.Sprintf("Uma variável tem valores observados %v e um valor ausente. Qual é a imputação pela média? (insira um número)", vals), strconv.Itoa(mean),
			fmt.Sprintf("A média observada é %d, então o valor ausente é preenchido com %d.", mean, mean), f)
	default:
		n := w4SR(2, 6)
		return w4S(kp, fmt.Sprintf("Em uma amostra de %d observações, os valores altos estão preferencialmente ausentes. A imputação pela média tende a subestimar a média populacional? Insira 1 para sim e 0 para não.", n), "1",
			"Descartar valores altos puxa a média observada para baixo, então a imputação pela média subestima a média verdadeira.", map[string]string{"n": strconv.Itoa(n)})
	}
}
