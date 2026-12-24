package statistics

// The 2026-10-18 statistics batch: eleven concepts that take the domain from 44
// to the target of 55.
//
// The domain already computes means, spreads, probabilities and distributions,
// and it has sampling, confidence intervals, standard error and margin of
// error. What it did not have is the testing framework those tools feed: null
// and alternative hypotheses, z and t statistics, p-values, Type I and II
// errors, proportions, goodness of fit and ANOVA. The batch adds that spine,
// plus the coefficient of determination, histograms, and the nonparametric
// alternatives that do not assume normality.
//
// Several obvious additions were already taught and were not repeated: standard
// deviation and the correlation coefficient live in the variance/covariance
// lesson, sample size in confidence intervals, five-number summaries in the
// quartiles lesson, the regression line in machine learning, and the central
// limit theorem in sampling distributions.
//
// Six concepts are numeric and five are multiple choice. Every numeric
// generator publishes the facts its answer follows from, so the tests recompute
// the statistic (z, t, standard error, chi-square, F, R-squared, or a histogram
// count) instead of comparing a string with itself.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("stat.infer.hypothesis", &hypothesisGen{})
	reg.Register("stat.infer.ztest", &zTestGen{})
	reg.Register("stat.infer.ttest", &tTestGen{})
	reg.Register("stat.infer.pvalue", &pValueGen{})
	reg.Register("stat.infer.type_error", &typeErrorGen{})
	reg.Register("stat.infer.proportion", &proportionSEGen{})
	reg.Register("stat.test.chi_square", &chiSquareTestGen{})
	reg.Register("stat.test.anova", &anovaGen{})
	reg.Register("stat.reg.r2", &r2Gen{})
	reg.Register("stat.data.histogram", &histogramGen{})
	reg.Register("stat.infer.nonparametric", &nonparametricGen{})
}

// ---------------------------------------------------------------------------
// 1. Null and alternative hypotheses
// ---------------------------------------------------------------------------

type hypothesisGen struct{}

func (g *hypothesisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return hypothesisProblem()
}

// ---------------------------------------------------------------------------
// 2. The one-sample z statistic (numeric)
// ---------------------------------------------------------------------------

type zTestGen struct{}

func (g *zTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	nVals := []int{4, 9, 16, 25, 36, 64, 100}
	seVals := []int{1, 2, 4, 5}
	zSteps := []int{-7, -6, -5, -4, -3, -2, -1, 1, 2, 3, 4, 5, 6, 7}

	var question, answer, reason string
	var xbar, mu, sigma float64
	var n int

	// Bounded rather than open ended: see generator.MaxDrawAttempts. The
	// explanation is built on every draw so that the last iteration still
	// returns a complete problem if no draw avoids printing its answer.
	for attempt := 0; attempt < generator.MaxDrawAttempts; attempt++ {
		n = nVals[rand.Intn(len(nVals))]
		sqrtN := int(math.Round(math.Sqrt(float64(n))))

		se := seVals[rand.Intn(len(seVals))]
		sigma = float64(se * sqrtN)

		step := zSteps[rand.Intn(len(zSteps))]
		zVal := float64(step) * 0.5

		mu = float64((rand.Intn(15) + 5) * 10)
		xbar = mu + zVal*float64(se)

		answer = strconv.FormatFloat(zVal, 'f', -1, 64)
		qType := "um número"
		if strings.Contains(answer, ".") {
			qType = "um decimal"
		}
		question = fmt.Sprintf("A média amostral é %s, a média nula é %s, o desvio padrão populacional é %s e o tamanho da amostra é %d. Qual é a estatística z (xbar - mu)/(sigma/sqrt(n))? (digite %s)",
			strconv.FormatFloat(xbar, 'f', -1, 64),
			strconv.FormatFloat(mu, 'f', -1, 64),
			strconv.FormatFloat(sigma, 'f', -1, 64),
			n,
			qType,
		)

		xbarStr := strconv.FormatFloat(xbar, 'f', -1, 64)
		muStr := strconv.FormatFloat(mu, 'f', -1, 64)
		sigmaStr := strconv.FormatFloat(sigma, 'f', -1, 64)
		nStr := strconv.Itoa(n)

		reason = fmt.Sprintf("O erro padrão é %s/sqrt(%d) = %d, então z = (%s - %s)/%d = %s.",
			sigmaStr,
			n,
			se,
			xbarStr,
			muStr,
			se,
			answer,
		)

		if answer != xbarStr && answer != muStr && answer != sigmaStr && answer != nStr &&
			answer != "-"+xbarStr && answer != "-"+muStr && !strings.Contains(question, answer) {
			break
		}
	}

	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: reason,
		Facts: map[string]string{
			"xbar":   strconv.FormatFloat(xbar, 'g', -1, 64),
			"mu":     strconv.FormatFloat(mu, 'g', -1, 64),
			"sigma":  strconv.FormatFloat(sigma, 'g', -1, 64),
			"n":      strconv.Itoa(n),
			"answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 3. The one-sample t statistic (numeric)
// ---------------------------------------------------------------------------

type tTestGen struct{}

func (g *tTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		xbar     float64
		mu       float64
		s        float64
		n        int
		reason   string
	}
	claims := []claim{
		{
			question: "A média amostral é 52, a média nula é 50, o desvio padrão amostral é 4 e o tamanho da amostra é 4. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "1", xbar: 52, mu: 50, s: 4, n: 4,
			reason: "O erro padrão é 4/sqrt(4) = 2, então t = (52 - 50)/2 = 1.",
		},
		{
			question: "A média amostral é 54, a média nula é 50, o desvio padrão amostral é 6 e o tamanho da amostra é 9. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "2", xbar: 54, mu: 50, s: 6, n: 9,
			reason: "O erro padrão é 6/3 = 2, então t = 4/2 = 2.",
		},
		{
			question: "A média amostral é 47, a média nula é 50, o desvio padrão amostral é 4 e o tamanho da amostra é 16. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "-3", xbar: 47, mu: 50, s: 4, n: 16,
			reason: "O erro padrão é 4/4 = 1, então t = -3.",
		},
		{
			question: "A média amostral é 12, a média nula é 10, o desvio padrão amostral é 5 e o tamanho da amostra é 25. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "2", xbar: 12, mu: 10, s: 5, n: 25,
			reason: "O erro padrão é 5/5 = 1, então t = 2.",
		},
		{
			question: "A média amostral é 8, a média nula é 10, o desvio padrão amostral é 6 e o tamanho da amostra é 9. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "-1", xbar: 8, mu: 10, s: 6, n: 9,
			reason: "O erro padrão é 6/3 = 2, então t = -2/2 = -1.",
		},
		{
			question: "A média amostral é 21, a média nula é 20, o desvio padrão amostral é 4 e o tamanho da amostra é 16. Qual é a estatística t (xbar - mu)/(s/sqrt(n))? (digite um número)",
			answer:   "1", xbar: 21, mu: 20, s: 4, n: 16,
			reason: "O erro padrão é 4/4 = 1, então t = 1.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"xbar": strconv.FormatFloat(c.xbar, 'g', -1, 64),
			"mu":   strconv.FormatFloat(c.mu, 'g', -1, 64),
			"s":    strconv.FormatFloat(c.s, 'g', -1, 64),
			"n":    strconv.Itoa(c.n), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 4. p-values and significance
// ---------------------------------------------------------------------------

type pValueGen struct{}

func (g *pValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return pValueProblem()
}

// ---------------------------------------------------------------------------
// 5. Type I and II errors and power
// ---------------------------------------------------------------------------

type typeErrorGen struct{}

func (g *typeErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return typeErrorProblem()
}

// ---------------------------------------------------------------------------
// 6. Standard error of a proportion (numeric)
// ---------------------------------------------------------------------------

type proportionSEGen struct{}

func (g *proportionSEGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		p        float64
		n        int
		reason   string
	}
	claims := []claim{
		{
			question: "Uma pesquisa com 100 respondentes dá p-hat = 0.5. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.05", p: 0.5, n: 100,
			reason: "0.5(0.5)/100 = 0.0025, cuja raiz quadrada é 0.05.",
		},
		{
			question: "Uma pesquisa com 400 respondentes dá p-hat = 0.5. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.025", p: 0.5, n: 400,
			reason: "0.25/400 = 0.000625, cuja raiz quadrada é 0.025.",
		},
		{
			question: "Uma pesquisa com 100 respondentes dá p-hat = 0.2. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.04", p: 0.2, n: 100,
			reason: "0.2(0.8)/100 = 0.0016, cuja raiz quadrada é 0.04.",
		},
		{
			question: "Uma pesquisa com 100 respondentes dá p-hat = 0.8. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.04", p: 0.8, n: 100,
			reason: "0.8(0.2)/100 = 0.0016, cuja raiz quadrada é 0.04.",
		},
		{
			question: "Uma pesquisa com 25 respondentes dá p-hat = 0.2. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.08", p: 0.2, n: 25,
			reason: "0.2(0.8)/25 = 0.0064, cuja raiz quadrada é 0.08.",
		},
		{
			question: "Uma pesquisa com 64 respondentes dá p-hat = 0.5. Qual é o erro padrão sqrt(p-hat(1 - p-hat)/n)? (digite um decimal)",
			answer:   "0.0625", p: 0.5, n: 64,
			reason: "0.25/64 = 0.00390625, cuja raiz quadrada é 0.0625.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"p": strconv.FormatFloat(c.p, 'g', -1, 64), "n": strconv.Itoa(c.n), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 7. The chi-square goodness-of-fit test (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 8. One-way ANOVA (numeric)
// ---------------------------------------------------------------------------

type anovaGen struct{}

func (g *anovaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		groups   [][]int
		reason   string
	}
	claims := []claim{
		{
			question: "Uma ANOVA de um fator compara os grupos 1, 3 e 3, 5 e 5, 7. Qual é a estatística F? (digite um número)",
			answer:   "4", groups: [][]int{{1, 3}, {3, 5}, {5, 7}},
			reason: "As médias dos grupos são 2, 4 e 6 com média geral 4; SSB = 16 com 2 graus de liberdade e SSW = 6 com 3, então F = (16/2)/(6/3) = 4.",
		},
		{
			question: "Uma ANOVA de um fator compara os grupos 2, 4 e 6, 8. Qual é a estatística F? (digite um número)",
			answer:   "8", groups: [][]int{{2, 4}, {6, 8}},
			reason: "As médias dos grupos são 3 e 7 com média geral 5; SSB = 16 com 1 grau de liberdade e SSW = 4 com 2, então F = 16/(4/2) = 8.",
		},
		{
			question: "Uma ANOVA de um fator compara os grupos 1, 2, 3 e 2, 3, 4 e 3, 4, 5. Qual é a estatística F? (digite um número)",
			answer:   "3", groups: [][]int{{1, 2, 3}, {2, 3, 4}, {3, 4, 5}},
			reason: "As médias dos grupos são 2, 3 e 4 com média geral 3; SSB = 6 com 2 graus de liberdade e SSW = 6 com 6, então F = 3/1 = 3.",
		},
		{
			question: "Uma ANOVA de um fator compara os grupos 1, 3 e 3, 5. Qual é a estatística F? (digite um número)",
			answer:   "2", groups: [][]int{{1, 3}, {3, 5}},
			reason: "As médias dos grupos são 2 e 4 com média geral 3; SSB = 4 com 1 grau de liberdade e SSW = 4 com 2, então F = 4/2 = 2.",
		},
		{
			question: "Uma ANOVA de um fator compara os grupos 0, 2 e 2, 4 e 4, 6. Qual é a estatística F? (digite um número)",
			answer:   "4", groups: [][]int{{0, 2}, {2, 4}, {4, 6}},
			reason: "As médias dos grupos são 1, 3 e 5 com média geral 3; SSB = 16 com 2 graus de liberdade e SSW = 6 com 3, então F = 8/2 = 4.",
		},
		{
			question: "Uma ANOVA de um fator compara os grupos 1, 5 e 3, 7. Qual é a estatística F? (digite um decimal)",
			answer:   "0.5", groups: [][]int{{1, 5}, {3, 7}},
			reason: "As médias dos grupos são 3 e 5 com média geral 4; SSB = 4 com 1 grau de liberdade e SSW = 16 com 2, então F = 4/8 = 0.5.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	parts := make([]string, len(c.groups))
	for i, group := range c.groups {
		cells := make([]string, len(group))
		for j, v := range group {
			cells[j] = strconv.Itoa(v)
		}
		parts[i] = strings.Join(cells, ",")
	}
	question := fmt.Sprintf("Uma ANOVA de um fator compara os grupos %s (cada ponto e vírgula separa um grupo). Qual é a estatística F? (insira um número ou decimal)", strings.Join(parts, "; "))
	return generator.Problem{
		Question:    question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"groups": strings.Join(parts, ";"), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 9. The coefficient of determination (numeric)
// ---------------------------------------------------------------------------

type r2Gen struct{}

func (g *r2Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		sst, sse int
		reason   string
	}
	claims := []claim{
		{
			question: "Uma regressão tem soma de quadrados total 100 e soma de quadrados residual 25. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.75", sst: 100, sse: 25,
			reason: "1 - 25/100 = 0.75.",
		},
		{
			question: "Uma regressão tem soma de quadrados total 80 e soma de quadrados residual 8. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.9", sst: 80, sse: 8,
			reason: "1 - 8/80 = 0.9.",
		},
		{
			question: "Uma regressão tem soma de quadrados total 50 e soma de quadrados residual 10. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.8", sst: 50, sse: 10,
			reason: "1 - 10/50 = 0.8.",
		},
		{
			question: "Uma regressão tem soma de quadrados total 200 e soma de quadrados residual 50. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.75", sst: 200, sse: 50,
			reason: "1 - 50/200 = 0.75.",
		},
		{
			question: "Uma regressão tem soma de quadrados total 40 e soma de quadrados residual 4. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.9", sst: 40, sse: 4,
			reason: "1 - 4/40 = 0.9.",
		},
		{
			question: "Uma regressão tem soma de quadrados total 25 e soma de quadrados residual 16. Qual é R^2 = 1 - SSE/SST? (insira um decimal)",
			answer:   "0.36", sst: 25, sse: 16,
			reason: "1 - 16/25 = 0.36.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"sst": strconv.Itoa(c.sst), "sse": strconv.Itoa(c.sse), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 10. Histograms (numeric)
// ---------------------------------------------------------------------------

type histogramGen struct{}

func (g *histogramGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question  string
		answer    string
		values    []int
		low, high int
		reason    string
	}
	claims := []claim{
		{
			question: "Um histograma dos valores 5, 12, 14, 19, 22, 25 usa classes de largura 10. Quantos valores caem na classe [10, 20)? (insira um número)",
			answer:   "3", values: []int{5, 12, 14, 19, 22, 25}, low: 10, high: 20,
			reason: "Os valores 12, 14 e 19 estão em [10, 20); 5 está abaixo e 22, 25 estão acima.",
		},
		{
			question: "Um histograma dos valores 1, 3, 5, 7, 9 usa classes de largura 4. Quantos valores caem na classe [4, 8)? (insira um número)",
			answer:   "2", values: []int{1, 3, 5, 7, 9}, low: 4, high: 8,
			reason: "Os valores 5 e 7 estão em [4, 8); 1, 3 estão abaixo e 9 está acima.",
		},
		{
			question: "Um histograma dos valores 15, 16, 18, 21, 23, 25 usa classes de largura 5. Quantos valores caem na classe [15, 20)? (insira um número)",
			answer:   "3", values: []int{15, 16, 18, 21, 23, 25}, low: 15, high: 20,
			reason: "Os valores 15, 16 e 18 estão em [15, 20); 21, 23 e 25 estão acima.",
		},
		{
			question: "Um histograma dos valores 2, 4, 6, 8, 10, 12 usa classes de largura 6. Quantos valores caem na classe [4, 10)? (insira um número)",
			answer:   "3", values: []int{2, 4, 6, 8, 10, 12}, low: 4, high: 10,
			reason: "Os valores 4, 6 e 8 estão em [4, 10); 10 é excluído pela classe semiaberta.",
		},
		{
			question: "Um histograma dos valores 0, 5, 10, 15, 20, 25 usa classes de largura 15. Quantos valores caem na classe [5, 20)? (insira um número)",
			answer:   "3", values: []int{0, 5, 10, 15, 20, 25}, low: 5, high: 20,
			reason: "Os valores 5, 10 e 15 estão em [5, 20); 0 está abaixo e 20, 25 estão fora.",
		},
		{
			question: "Um histograma dos valores 3, 8, 13, 18, 23, 28 usa classes de largura 10. Quantos valores caem na classe [0, 10)? (insira um número)",
			answer:   "2", values: []int{3, 8, 13, 18, 23, 28}, low: 0, high: 10,
			reason: "Os valores 3 e 8 estão em [0, 10); os demais são 10 ou mais.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	vals := make([]string, len(c.values))
	for i, v := range c.values {
		vals[i] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"values": strings.Join(vals, ","), "low": strconv.Itoa(c.low),
			"high": strconv.Itoa(c.high), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 11. Nonparametric tests
// ---------------------------------------------------------------------------

type nonparametricGen struct{}

func (g *nonparametricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return nonparametricProblem()
}
