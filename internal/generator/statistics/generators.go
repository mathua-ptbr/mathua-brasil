package statistics

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("stat.data.read_table", &readTableGen{})
	reg.Register("stat.data.bar_graph", &barGraphGen{})
	reg.Register("stat.data.line_plot", &linePlotGen{})
	reg.Register("stat.data.mean", &meanGen{})
	reg.Register("stat.data.median", &medianGen{})
	reg.Register("stat.data.mode", &modeGen{})
	reg.Register("stat.data.range", &rangeGen{})
	reg.Register("stat.prob.sample_space", &sampleSpaceGen{})
	reg.Register("stat.prob.basic", &basicProbGen{})
	reg.Register("stat.prob.complement", &complementProbGen{})
	reg.Register("stat.prob.compound", &compoundProbGen{})
	reg.Register("stat.prob.counting", &countingGen{})

	reg.Register("stat.adv.covariance", &covarianceGen{})
	reg.Register("stat.adv.geometric_mean", &geometricMeanGen{})
	reg.Register("stat.adv.harmonic_mean", &harmonicMeanGen{})
	reg.Register("stat.adv.rms", &rmsGen{})
	reg.Register("stat.adv.variance", &varianceGen{})
	reg.Register("stat.dist.bernoulli", &bernoulliGen{})
	reg.Register("stat.dist.beta", &betaGen{})
	reg.Register("stat.dist.binomial", &binomialDistGen{})
	reg.Register("stat.dist.chi_square", &chiSquareGen{})
	reg.Register("stat.dist.exponential", &exponentialDistGen{})
	reg.Register("stat.dist.gamma", &gammaDistGen{})
	reg.Register("stat.dist.geometric", &geometricDistGen{})
	reg.Register("stat.dist.hypergeometric", &hypergeometricGen{})
	reg.Register("stat.dist.normal", &normalDistGen{})
	reg.Register("stat.func.gaussian", &gaussianFuncGen{})
	reg.Register("stat.dist.poisson", &poissonGen{})
	reg.Register("stat.dist.student_t", &studentTGen{})
	reg.Register("stat.dist.uniform", &uniformDistGen{})
	reg.Register("stat.dist.z_table", &zTableGen{})
	reg.Register("stat.infer.confidence", &confidenceGen{})
	reg.Register("stat.infer.sampling", &samplingGen{})
	reg.Register("stat.spread.std_dev", &stdDevGen{})
	reg.Register("stat.data.box_plot", &boxPlotGen{})
	reg.Register("stat.reg.correlation", &correlationGen{})
	reg.Register("stat.reg.least_squares", &leastSquaresGen{})
	reg.Register("stat.test.chi_square_independence", &chiSquareIndependenceGen{})
	reg.Register("stat.data.study_design", &studyDesignGen{})
	reg.Register("stat.sampling.methods", &samplingMethodsGen{})
	reg.Register("stat.data.measurement_levels", &measurementLevelsGen{})
	reg.Register("stat.infer.ttest_two", &twoSampleTGen{})
	reg.Register("stat.infer.paired", &pairedTGen{})
	reg.Register("stat.infer.proportion_test", &proportionZGen{})
	reg.Register("stat.reg.residual", &residualGen{})
	reg.Register("stat.spread.outlier", &outlierGen{})
	reg.Register("stat.dist.normal_approx", &normalApproxGen{})
	reg.Register("stat.dist.empirical_rule", &empiricalRuleGen{})
	reg.Register("stat.data.skew", &skewGen{})
	reg.Register("stat.infer.regression_slope", &regressionSlopeGen{})
	reg.Register("stat.reg.logistic", &logisticRegressionGen{})
	reg.Register("stat.prob.bayes", &bayesGen{})
	reg.Register("stat.prob.continuous_rv", &continuousRVGen{})
	reg.Register("stat.prob.discrete_rv", &discreteRVGen{})
	reg.Register("stat.prob.expected_value", &expectedValueGen{})
	registerNumeric(reg)
	registerBatch(reg)
	registerWave2(reg)
	registerWave4(reg)
	registerWave6(reg)
	registerWave7(reg)
}

type readTableGen struct{}

func (g *readTableGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	numRows := rand.Intn(max(1, scale/2)) + 3
	numCols := rand.Intn(max(1, scale/2)) + 2
	// Labels are drawn without replacement: two rows both called Mangoes makes
	// the table unanswerable, because the question asks for one row's total.
	items := []string{"Apples", "Oranges", "Bananas", "Grapes", "Mangoes", "Cherries", "Pears", "Plums"}
	rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
	rowLabels := append([]string(nil), items[:numRows]...)
	units := []string{"Semana 1", "Semana 2", "Semana 3", "Jan", "Feb", "Mar", "Mon", "Tue", "Wed"}
	rand.Shuffle(len(units), func(i, j int) { units[i], units[j] = units[j], units[i] })
	colLabels := append([]string(nil), units[:numCols]...)
	table := make([][]int, numRows)
	for i := 0; i < numRows; i++ {
		table[i] = make([]int, numCols)
		for j := 0; j < numCols; j++ {
			table[i][j] = rand.Intn(max(1, scale*4)) + 1
		}
	}
	pickRow := rand.Intn(numRows)
	sum := 0
	for j := 0; j < numCols; j++ {
		sum += table[pickRow][j]
	}
	// A pipe table, not padded columns. The question is markdown rendered through
	// remark-gfm, which collapses the runs of spaces that made the grid line up,
	// so a padded table arrived as one line of run-together words: the report of
	// "Feb Mar Mangoes 8" under an unanswerable question.
	var sb strings.Builder
	// The corner cell stays empty: the first column holds row labels, and a
	// header that starts with a label shifts every column one cell left.
	sb.WriteString("|  |")
	for _, label := range colLabels {
		sb.WriteString(" " + label + " |")
	}
	sb.WriteString("\n| --- |")
	for range colLabels {
		sb.WriteString(" --- |")
	}
	sb.WriteString("\n")
	for i := 0; i < numRows; i++ {
		sb.WriteString("| " + rowLabels[i] + " |")
		for j := 0; j < numCols; j++ {
			sb.WriteString(" " + strconv.Itoa(table[i][j]) + " |")
		}
		sb.WriteString("\n")
	}
	return generator.Problem{
		Question: fmt.Sprintf("De acordo com a tabela, quantos %s há no total?\n\n%s", rowLabels[pickRow], sb.String()),
		Answer:   strconv.Itoa(sum),
		Explanation: fmt.Sprintf("Soma de %s: %s = %d", rowLabels[pickRow], strings.Join(func() []string {
			vals := make([]string, numCols)
			for j, v := range table[pickRow] {
				vals[j] = strconv.Itoa(v)
			}
			return vals
		}(), " + "), sum),
	}
}

type barGraphGen struct{}

func (g *barGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(3) + 3
	labels := make([]string, n)
	values := make([]int, n)
	items := []string{"Cats", "Dogs", "Birds", "Fish", "Hamsters", "Rabbits", "Turtles", "Snakes"}
	chosen := make(map[string]bool)
	for i := 0; i < n; i++ {
		var label string
		for {
			label = items[rand.Intn(len(items))]
			if !chosen[label] {
				chosen[label] = true
				break
			}
		}
		labels[i] = label
		values[i] = rand.Intn(max(1, scale*6)) + 5
	}
	maxIdx, minIdx := 0, 0
	for i := 1; i < n; i++ {
		if values[i] > values[maxIdx] {
			maxIdx = i
		}
		if values[i] < values[minIdx] {
			minIdx = i
		}
	}
	dataParts := make([]string, n)
	for i := 0; i < n; i++ {
		dataParts[i] = fmt.Sprintf("%s: %d", labels[i], values[i])
	}
	data := strings.Join(dataParts, ", ")

	kind := rand.Intn(3)
	var question, answer, explanation, answerKind string
	switch kind {
	case 0:
		value := values[maxIdx] - values[minIdx]
		question = fmt.Sprintf("Em um gráfico de barras mostrando a popularidade de animais de estimação (%s), qual é a diferença entre o maior e o menor valor? (digite um número)", data)
		answer = strconv.Itoa(value)
		explanation = fmt.Sprintf("O maior valor é %d para %s e o menor é %d para %s, então a diferença é %d.", values[maxIdx], labels[maxIdx], values[minIdx], labels[minIdx], value)
		answerKind = "range"
	case 1:
		total := 0
		for _, v := range values {
			total += v
		}
		question = fmt.Sprintf("Em um gráfico de barras mostrando a popularidade de animais de estimação (%s), qual é o total de todos os valores? (digite um número)", data)
		answer = strconv.Itoa(total)
		explanation = fmt.Sprintf("Somando os %d valores, obtém-se %d.", n, total)
		answerKind = "total"
	default:
		threshold := values[minIdx] + rand.Intn(values[maxIdx]-values[minIdx]+1)
		count := 0
		for _, v := range values {
			if v >= threshold {
				count++
			}
		}
		question = fmt.Sprintf("Em um gráfico de barras mostrando a popularidade de animais de estimação (%s), quantos animais de estimação têm um valor de pelo menos %d? (digite um número)", data, threshold)
		answer = strconv.Itoa(count)
		explanation = fmt.Sprintf("Exatamente %d dos %d animais de estimação têm um valor de pelo menos %d.", count, n, threshold)
		answerKind = "count"
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"kind": answerKind, "answer": answer},
	}
}

type linePlotGen struct{}

func (g *linePlotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(3) + 4
	xs := make([]int, n)
	ys := make([]int, n)
	startX := rand.Intn(5) + 1
	startY := rand.Intn(max(1, scale*4)) + 5
	for i := 0; i < n; i++ {
		xs[i] = startX + i
		if i == 0 {
			ys[i] = startY
		} else {
			delta := rand.Intn(max(1, scale)) - 3
			ys[i] = ys[i-1] + delta
			if ys[i] < 0 {
				ys[i] = 0
			}
		}
	}
	minY, maxY := ys[0], ys[0]
	for _, y := range ys {
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}
	// Every point is printed in the stem, so asking for a listed coordinate
	// put the answer in the question (report 280). Ask for a value derived
	// from the plot instead. Keep the range non-zero so the question always
	// has something to read off the vertical spread.
	if maxY == minY {
		ys[n-1]++
		maxY++
	}
	points := make([]string, n)
	for i := 0; i < n; i++ {
		points[i] = fmt.Sprintf("(%d,%d)", xs[i], ys[i])
	}
	return generator.Problem{
		Question:    fmt.Sprintf("No gráfico de pontos com pontos %s, qual é a amplitude dos valores de y?", strings.Join(points, ", ")),
		Answer:      strconv.Itoa(maxY - minY),
		Explanation: fmt.Sprintf("O maior valor de y é %d e o menor é %d, então a amplitude é %d - %d = %d.", maxY, minY, maxY, minY, maxY-minY),
	}
}

type meanGen struct{}

func (g *meanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(4) + 4
	vals := make([]int, n)
	sum := 0
	for i := 0; i < n; i++ {
		vals[i] = rand.Intn(max(1, scale*8)) + 1
		sum += vals[i]
	}
	valStrs := make([]string, n)
	for i, v := range vals {
		valStrs[i] = strconv.Itoa(v)
	}
	gcd := mathutil.GCD(sum, n)
	answer := fmt.Sprintf("%d/%d", sum/gcd, n/gcd)
	if sum%n == 0 {
		answer = strconv.Itoa(sum / n)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a média de: %s (digite um número inteiro exato ou uma fração)", strings.Join(valStrs, ", ")),
		Answer:      answer,
		Explanation: fmt.Sprintf("Média = (%s) / %d = %d / %d = %s (aproximadamente %.1f)", strings.Join(valStrs, " + "), n, sum, n, answer, float64(sum)/float64(n)),
		Facts:       map[string]string{"sum": strconv.Itoa(sum), "n": strconv.Itoa(n), "answer": answer},
	}
}

type medianGen struct{}

func (g *medianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(5) + 5
	vals := make([]int, n)
	for i := 0; i < n; i++ {
		vals[i] = rand.Intn(max(1, scale*10)) + 1
	}
	sorted := make([]int, n)
	copy(sorted, vals)
	sort.Ints(sorted)
	var median string
	if n%2 == 1 {
		median = strconv.Itoa(sorted[n/2])
	} else {
		mid1, mid2 := sorted[n/2-1], sorted[n/2]
		avg := float64(mid1+mid2) / 2.0
		median = fmt.Sprintf("%.1f", avg)
	}
	valStrs := make([]string, n)
	for i, v := range vals {
		valStrs[i] = strconv.Itoa(v)
	}
	sortedStrs := make([]string, n)
	for i, v := range sorted {
		sortedStrs[i] = strconv.Itoa(v)
	}
	exp := fmt.Sprintf("Ordenado: %s. ", strings.Join(sortedStrs, ", "))
	if n%2 == 1 {
		exp += fmt.Sprintf("O valor do meio (posição %d) é %s.", n/2+1, median)
	} else {
		exp += fmt.Sprintf("Média dos dois valores do meio (%d e %d) = %s.", sorted[n/2-1], sorted[n/2], median)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a mediana de: %s", strings.Join(valStrs, ", ")),
		Answer:      median,
		Explanation: exp,
	}
}

type modeGen struct{}

func (g *modeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(5) + 5
	base := rand.Intn(max(1, scale*4)) + 1

	// Picking a value to repeat does not make it the mode: another random
	// value can repeat more often, and two values can tie. Report 264 showed
	// a stem that was bimodal while the key named one value. Draw until the
	// data has exactly one most-frequent value, then answer that value.
	var vals []int
	var modeVal, modeCount int
	for attempt := 0; attempt < generator.MaxDrawAttempts; attempt++ {
		candidate := base + rand.Intn(10)
		vals = make([]int, 0, n)
		candidateCount := rand.Intn(3) + 2
		for i := 0; i < candidateCount; i++ {
			vals = append(vals, candidate)
		}
		otherCount := n - candidateCount
		for i := 0; i < otherCount; i++ {
			v := rand.Intn(max(1, scale*6)) + 1
			for v == candidate {
				v = rand.Intn(max(1, scale*6)) + 1
			}
			vals = append(vals, v)
		}
		counts := map[int]int{}
		for _, v := range vals {
			counts[v]++
		}
		modeVal, modeCount = candidate, counts[candidate]
		unique := true
		for v, count := range counts {
			if v == candidate {
				continue
			}
			if count >= modeCount {
				unique = false
				break
			}
		}
		if unique {
			break
		}
		vals = nil
	}
	if vals == nil {
		// The retry ceiling is a safety valve, not a normal path. Fall back to
		// a deterministic set with one clear mode rather than returning a
		// question whose key is ambiguous.
		modeVal = base
		modeCount = 2
		vals = []int{modeVal, modeVal}
		for i := 2; i < n; i++ {
			vals = append(vals, modeVal+i)
		}
	}
	rand.Shuffle(len(vals), func(i, j int) { vals[i], vals[j] = vals[j], vals[i] })
	valStrs := make([]string, n)
	for i, v := range vals {
		valStrs[i] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a moda de: %s", strings.Join(valStrs, ", ")),
		Answer:      strconv.Itoa(modeVal),
		Explanation: fmt.Sprintf("%d aparece %d vezes, mais que qualquer outro valor.", modeVal, modeCount),
	}
}

type rangeGen struct{}

func (g *rangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(5) + 5
	vals := make([]int, n)
	minVal := rand.Intn(max(1, scale*4)) + 1
	maxVal := minVal + rand.Intn(max(1, scale*6)) + 10
	for i := 0; i < n; i++ {
		vals[i] = rand.Intn(maxVal-minVal+1) + minVal
	}
	actualMin, actualMax := vals[0], vals[0]
	for _, v := range vals {
		if v < actualMin {
			actualMin = v
		}
		if v > actualMax {
			actualMax = v
		}
	}
	r := actualMax - actualMin
	valStrs := make([]string, n)
	for i, v := range vals {
		valStrs[i] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a amplitude de: %s", strings.Join(valStrs, ", ")),
		Answer:      strconv.Itoa(r),
		Explanation: fmt.Sprintf("Amplitude = máx - mín = %d - %d = %d", actualMax, actualMin, r),
	}
}

// distinctColors returns n different colour names.
//
// The bag questions used to draw each colour independently, so a bag could read
// "2 blue, 11 blue, 11 yellow". That was not only odd prose: pick selected one
// of the two blue groups, so the stored answer was the probability of that group
// while a reader naturally sums both, and a correct answer was marked wrong.
func distinctColors(n int) []string {
	pool := []string{"vermelho", "azul", "verde", "amarelo", "orange", "purple"}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	if n > len(pool) {
		n = len(pool)
	}
	return pool[:n]
}

type basicProbGen struct{}

func (g *basicProbGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	colorNames := distinctColors(3)
	counts := make([]int, 3)
	total := 0
	for i := 0; i < 3; i++ {
		counts[i] = rand.Intn(max(4, scale*4)) + 1
		total += counts[i]
	}
	pick := rand.Intn(3)
	fav := counts[pick]
	gcd := mathutil.GCD(fav, total)
	bagParts := make([]string, 3)
	for i := 0; i < 3; i++ {
		bagParts[i] = fmt.Sprintf("%d %s", counts[i], colorNames[i])
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Uma urna contém %s. Qual é \\(P(%s)\\)?", strings.Join(bagParts, ", "), colorNames[pick]),
		Answer:      fmt.Sprintf("%d/%d", fav/gcd, total/gcd),
		Explanation: fmt.Sprintf("\\(P(%s) = \\frac{%d}{%d} = \\frac{%d}{%d}\\)", colorNames[pick], fav, total, fav/gcd, total/gcd),
	}
}

type complementProbGen struct{}

func (g *complementProbGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	colorNames := distinctColors(3)
	counts := make([]int, 3)
	total := 0
	for i := 0; i < 3; i++ {
		counts[i] = rand.Intn(max(4, scale*4)) + 1
		total += counts[i]
	}
	pick := rand.Intn(3)
	other := total - counts[pick]
	gcd := mathutil.GCD(other, total)
	bagParts := make([]string, 3)
	for i := 0; i < 3; i++ {
		bagParts[i] = fmt.Sprintf("%d %s", counts[i], colorNames[i])
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Uma urna contém %s. Qual é \\(P(\\text{não }%s)\\)?", strings.Join(bagParts, ", "), colorNames[pick]),
		Answer:      fmt.Sprintf("%d/%d", other/gcd, total/gcd),
		Explanation: fmt.Sprintf("\\(P(\\text{não }%s) = 1 - P(%s) = 1 - \\frac{%d}{%d} = \\frac{%d}{%d}\\)", colorNames[pick], colorNames[pick], counts[pick], total, other/gcd, total/gcd),
	}
}

type compoundProbGen struct{}

func (g *compoundProbGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	colorNames := distinctColors(3)
	counts := make([]int, 3)
	total := 0
	for i := 0; i < 3; i++ {
		counts[i] = rand.Intn(max(4, scale*4)) + 2
		total += counts[i]
	}
	pick1 := rand.Intn(3)
	pick2 := (pick1 + 1 + rand.Intn(2)) % 3
	c1, c2 := counts[pick1], counts[pick2]
	n1, n2 := colorNames[pick1], colorNames[pick2]
	num := c1 * c2
	den := total * (total - 1)
	gcd := mathutil.GCD(num, den)
	bagParts := make([]string, 3)
	for i := 0; i < 3; i++ {
		bagParts[i] = fmt.Sprintf("%d %s", counts[i], colorNames[i])
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Uma urna contém %s. Você retira uma bolinha e, em seguida, outra sem reposição. Qual é \\(P(%s \\text{ e depois } %s)\\)?", strings.Join(bagParts, ", "), n1, n2),
		Answer:      fmt.Sprintf("%d/%d", num/gcd, den/gcd),
		Explanation: fmt.Sprintf("\\(P(%s \\text{ e depois } %s) = \\frac{%d}{%d} \\times \\frac{%d}{%d} = \\frac{%d}{%d} = \\frac{%d}{%d}\\)", n1, n2, c1, total, c2, total-1, num, den, num/gcd, den/gcd),
	}
}

type countingGen struct{}

func (g *countingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	categories := []struct {
		name    string
		options []string
	}{
		{"shirts", []string{"3", "4", "5", "6", "7"}},
		{"pants", []string{"2", "3", "4", "5"}},
		{"hats", []string{"2", "3", "4"}},
		{"shoes", []string{"2", "3"}},
	}
	n := rand.Intn(2) + 2
	items := make([]struct{ name, count string }, n)
	chosen := make(map[int]bool)
	total := 1
	for i := 0; i < n; i++ {
		var idx int
		for {
			idx = rand.Intn(len(categories))
			if !chosen[idx] {
				chosen[idx] = true
				break
			}
		}
		opt := categories[idx].options[rand.Intn(len(categories[idx].options))]
		items[i] = struct{ name, count string }{categories[idx].name, opt}
		v, _ := strconv.Atoi(opt)
		total *= v
	}
	parts := make([]string, n)
	for i, item := range items {
		parts[i] = fmt.Sprintf("%s %s", item.count, item.name)
	}
	multParts := make([]string, n)
	for i, item := range items {
		multParts[i] = item.count
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Você tem %s. Quantas combinações diferentes de roupas você pode montar?", strings.Join(parts, ", ")),
		Answer:      strconv.Itoa(total),
		Explanation: fmt.Sprintf("Total de combinações = %s = %d", strings.Join(multParts, " x "), total),
	}
}

// ----- stat.adv.* (advanced measures) -----

type covarianceGen struct{}

func (g *covarianceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type covDefItem struct {
			ex  int
			ey  int
			exy int
			cov int
		}
		items := []covDefItem{
			{5, 6, 42, 12},
			{4, 7, 38, 10},
			{8, 5, 55, 15},
			{6, 9, 68, 14},
			{3, 10, 48, 18},
			{7, 8, 76, 20},
			{9, 4, 52, 16},
			{10, 5, 75, 25},
		}
		it := items[rand.Intn(len(items))]
		prod := it.ex * it.ey
		return generator.Problem{
			Question: fmt.Sprintf("As variáveis aleatórias \\(X\\) e \\(Y\\) satisfazem \\(E[X] = %d\\), \\(E[Y] = %d\\) e \\(E[XY] = %d\\). Calcule a covariância \\(\\operatorname{Cov}(X, Y)\\).", it.ex, it.ey, it.exy),
			Answer:   fmt.Sprintf("%d", it.cov),
			Explanation: fmt.Sprintf("Por definição, \\(\\operatorname{Cov}(X, Y) = E[XY] - E[X]E[Y] = %d - (%d \\cdot %d) = %d - %d = %d\\).",
				it.exy, it.ex, it.ey, it.exy, prod, it.cov),
		}
	case 1:
		type varSumItem struct {
			vx  int
			vy  int
			cov int
			v   int
		}
		items := []varSumItem{
			{15, 20, 6, 47},
			{18, 24, 5, 52},
			{25, 30, 8, 71},
			{12, 16, 4, 36},
			{32, 28, 10, 80},
			{40, 35, 12, 99},
			{22, 18, 7, 54},
			{50, 45, 15, 125},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X\\) e \\(Y\\) com variâncias \\(\\operatorname{Var}(X) = %d\\) e \\(\\operatorname{Var}(Y) = %d\\), e \\(\\operatorname{Cov}(X, Y) = %d\\). Determine \\(\\operatorname{Var}(X + Y)\\).", it.vx, it.vy, it.cov),
			Answer:   fmt.Sprintf("%d", it.v),
			Explanation: fmt.Sprintf("A variância de uma soma é \\(\\operatorname{Var}(X + Y) = \\operatorname{Var}(X) + \\operatorname{Var}(Y) + 2\\operatorname{Cov}(X, Y) = %d + %d + 2(%d) = %d\\).",
				it.vx, it.vy, it.cov, it.v),
		}
	case 2:
		type varDiffItem struct {
			vx  int
			vy  int
			cov int
			v   int
		}
		items := []varDiffItem{
			{20, 15, 4, 27},
			{30, 25, 6, 43},
			{40, 35, 10, 55},
			{28, 22, 5, 40},
			{50, 30, 12, 56},
			{45, 40, 15, 55},
			{36, 24, 8, 44},
			{60, 50, 20, 70},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Dados \\(\\operatorname{Var}(X) = %d\\), \\(\\operatorname{Var}(Y) = %d\\) e \\(\\operatorname{Cov}(X, Y) = %d\\), calcule \\(\\operatorname{Var}(X - Y)\\).", it.vx, it.vy, it.cov),
			Answer:   fmt.Sprintf("%d", it.v),
			Explanation: fmt.Sprintf("A variância de uma diferença é \\(\\operatorname{Var}(X - Y) = \\operatorname{Var}(X) + \\operatorname{Var}(Y) - 2\\operatorname{Cov}(X, Y) = %d + %d - 2(%d) = %d\\).",
				it.vx, it.vy, it.cov, it.v),
		}
	case 3:
		type scaleItem struct {
			cov int
			a   int
			b   int
			ans int
		}
		items := []scaleItem{
			{4, 3, 2, 24},
			{5, 2, 4, 40},
			{6, 3, 3, 54},
			{7, 4, 2, 56},
			{8, 2, 5, 80},
			{3, 5, 4, 60},
			{9, 2, 3, 54},
			{10, 3, 4, 120},
		}
		it := items[rand.Intn(len(items))]
		ab := it.a * it.b
		return generator.Problem{
			Question: fmt.Sprintf("Se \\(\\operatorname{Cov}(X, Y) = %d\\), calcule \\(\\operatorname{Cov}(%dX, %dY)\\).", it.cov, it.a, it.b),
			Answer:   fmt.Sprintf("%d", it.ans),
			Explanation: fmt.Sprintf("Pela propriedade bilinear da covariância, \\(\\operatorname{Cov}(%dX, %dY) = (%d \\cdot %d)\\operatorname{Cov}(X, Y) = %d \\cdot %d = %d\\).",
				it.a, it.b, it.a, it.b, ab, it.cov, it.ans),
		}
	default:
		type selfCovItem struct {
			v int
		}
		items := []selfCovItem{
			{9},
			{16},
			{25},
			{36},
			{49},
			{64},
			{81},
			{100},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) tem variância \\(\\operatorname{Var}(X) = %d\\). Qual é a covariância \\(\\operatorname{Cov}(X, X)\\)?", it.v),
			Answer:   fmt.Sprintf("%d", it.v),
			Explanation: fmt.Sprintf("A covariância de qualquer variável aleatória com ela mesma é igual à sua variância: \\(\\operatorname{Cov}(X, X) = \\operatorname{Var}(X) = %d\\).",
				it.v),
		}
	}
}

type geometricMeanGen struct{}

func (g *geometricMeanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	p := float64(a * b)
	gm := int(math.Sqrt(p))
	for gm*gm != a*b {
		a = rand.Intn(10) + 1
		b = rand.Intn(10) + 1
		p = float64(a * b)
		gm = int(math.Sqrt(p))
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a média geométrica de %d e %d.", a, b),
		Answer:      fmt.Sprintf("%d", gm),
		Explanation: fmt.Sprintf("\\(\\text{Média geométrica} = \\sqrt{%d \\times %d} = \\sqrt{%d} = %d\\)", a, b, a*b, gm),
	}
}

type harmonicMeanGen struct{}

func (g *harmonicMeanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := (rand.Intn(max(6, scale*4)) + 2) * 2
	b := (rand.Intn(max(6, scale*4)) + 2) * 2
	numer := 2 * a * b
	denom := a + b
	gcd := mathutil.GCD(numer, denom)
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a média harmônica de %d e %d.", a, b),
		Answer:      fmt.Sprintf("%d/%d", numer/gcd, denom/gcd),
		Explanation: fmt.Sprintf("\\(H = \\frac{2}{\\frac{1}{%d} + \\frac{1}{%d}} = \\frac{2}{\\frac{%d}{%d}} = \\frac{%d}{%d} = \\frac{%d}{%d}\\)", a, b, a+b, a*b, 2*a*b, a+b, numer/gcd, denom/gcd),
	}
}

type rmsGen struct{}

func (g *rmsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	sq := float64(a*a + b*b)
	p := int(sq / 2)
	rms := int(math.Sqrt(float64(p)))
	for rms*rms != p {
		a = rand.Intn(8) + 1
		b = a
		sq = float64(a*a + b*b)
		p = int(sq / 2)
		rms = int(math.Sqrt(float64(p)))
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a raiz da média dos quadrados (RMS) de %d e %d.", a, b),
		Answer:      fmt.Sprintf("%d", rms),
		Explanation: fmt.Sprintf("\\(\\text{RMS} = \\sqrt{\\frac{%d^{2}+%d^{2}}{2}} = \\sqrt{\\frac{%d+%d}{2}} = \\sqrt{%d} = %d\\)", a, b, a*a, b*b, p, rms),
	}
}

type varianceGen struct{}

func (g *varianceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	vals := make([]int, 5)
	sum := 0
	sumSq := 0
	for i := range vals {
		vals[i] = (rand.Intn(max(4, scale*4)) + 1) * 2
		sum += vals[i]
		sumSq += vals[i] * vals[i]
	}
	// The population variance of integers is a rational, not an integer. The
	// old answer used %.0f, so the set 24, 8, 18, 4, 12 was graded against 51
	// when its variance is 50.56, and the explanation rounded the numerator
	// too. Compute it as an exact fraction in lowest terms: the symbolic
	// grader accepts it and a learner can match the number in the working.
	n := len(vals)
	num := n*sumSq - sum*sum
	den := n * n
	div := varianceGCD(num, den)
	num /= div
	den /= div
	answer := strconv.Itoa(num)
	if den != 1 {
		answer = fmt.Sprintf("%d/%d", num, den)
	}
	valStrs := make([]string, len(vals))
	for i, v := range vals {
		valStrs[i] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question: fmt.Sprintf("Encontre a variância populacional (insira uma fração exata) de: %s", strings.Join(valStrs, ", ")),
		Answer:   answer,
		Explanation: fmt.Sprintf("\\(\\text{Média} = \\frac{%d}{%d} = %.2f\\). \\(\\text{Variância} = \\frac{\\Sigma(x_i - \\bar{x})^{2}}{n} = \\frac{%d}{%d} = %s \\approx %.2f\\)",
			sum, n, float64(sum)/float64(n), num, den, answer, float64(num)/float64(den)),
	}
}

func varianceGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// ----- stat.dist.* (probability distributions) -----

type bernoulliGen struct{}

func (g *bernoulliGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type param struct {
			n int
			p float64
		}
		params := []param{
			{20, 0.3},
			{50, 0.4},
			{40, 0.5},
			{100, 0.7},
			{80, 0.25},
			{60, 0.6},
		}
		item := params[rand.Intn(len(params))]
		expected := int(math.Round(float64(item.n) * item.p))
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1, X_2, \\dots, X_{%d}\\) variáveis aleatórias de Bernoulli independentes, cada uma com probabilidade de sucesso \\(p = %.2f\\). Calcule o número total esperado de sucessos \\(E[\\sum_{i=1}^{%d} X_i]\\).", item.n, item.p, item.n),
			Answer:   fmt.Sprintf("%d", expected),
			Explanation: fmt.Sprintf("Pela linearidade da esperança, o valor esperado de uma soma de variáveis de Bernoulli independentes é \\(E[\\sum X_i] = %d \\times %.2f = %d\\).",
				item.n, item.p, expected),
		}
	case 1:
		type varParam struct {
			n int
			p float64
			v int
		}
		varParams := []varParam{
			{40, 0.5, 10},
			{100, 0.5, 25},
			{100, 0.2, 16},
			{100, 0.1, 9},
			{50, 0.2, 8},
			{25, 0.2, 4},
		}
		vp := varParams[rand.Intn(len(varParams))]
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1, X_2, \\dots, X_{%d}\\) variáveis aleatórias de Bernoulli independentes com parâmetro \\(p = %.1f\\). Encontre a variância \\(\\operatorname{Var}(\\sum_{i=1}^{%d} X_i)\\).", vp.n, vp.p, vp.n),
			Answer:   fmt.Sprintf("%d", vp.v),
			Explanation: fmt.Sprintf("Para ensaios de Bernoulli independentes, a variância da soma é \\(\\operatorname{Var}(\\sum X_i) = %d \\times p(1-p) = %d \\times %.1f \\times %.1f = %d\\).",
				vp.n, vp.n, vp.p, 1-vp.p, vp.v),
		}
	case 2:
		pPct := 10 * (1 + rand.Intn(8))
		p := float64(pPct) / 100.0
		failPct := 100 - pPct
		return generator.Problem{
			Question: fmt.Sprintf("Um ensaio modelado como uma variável aleatória de Bernoulli tem sucesso com probabilidade \\(p = %.2f\\). Qual é a probabilidade (expressa como uma porcentagem inteira de 0 a 100) de que o ensaio falhe?", p),
			Answer:   fmt.Sprintf("%d", failPct),
			Explanation: fmt.Sprintf("A probabilidade de falha é \\(q = 1 - p = 1 - %.2f = %.2f\\), que equivale a %d por cento.",
				p, 1-p, failPct),
		}
	case 3:
		// The probability is printed as a fraction because the odds it implies
		// are then exact. Rounded to two decimals, 2/3 reads as 0.67, and a
		// learner who divides the printed numbers gets 2.03 for an answer of 2.
		oddsList := []int{1, 2, 3, 4, 9}
		k := oddsList[rand.Intn(len(oddsList))]
		return generator.Problem{
			Question: fmt.Sprintf("Um ensaio de Bernoulli tem probabilidade de sucesso \\(p = \\frac{%d}{%d}\\). Calcule as chances a favor do sucesso, definidas como a razão \\(\\frac{p}{1-p}\\).", k, k+1),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("\\(1-p = \\frac{1}{%d}\\), então \\(\\frac{p}{1-p} = \\frac{%d}{%d} \\div \\frac{1}{%d} = %d\\).",
				k+1, k, k+1, k+1, k),
		}
	default:
		type scaleParam struct {
			a   int
			p   float64
			ans int
		}
		scales := []scaleParam{
			{5, 0.4, 10},
			{10, 0.3, 30},
			{4, 0.5, 8},
			{6, 0.5, 18},
			{5, 0.2, 5},
			{10, 0.8, 80},
		}
		sp := scales[rand.Intn(len(scales))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Bernoulli}(%.1f)\\) e defina \\(Y = %d X\\). Encontre o segundo momento \\(E[Y^2]\\).", sp.p, sp.a),
			Answer:   fmt.Sprintf("%d", sp.ans),
			Explanation: fmt.Sprintf("Como \\(X \\in \\{0, 1\\}\\), \\(X^2 = X\\) e \\(E[X^2] = p = %.1f\\). Portanto \\(E[Y^2] = %d^2 E[X^2] = %d \\times %.1f = %d\\).",
				sp.p, sp.a, sp.a*sp.a, sp.p, sp.ans),
		}
	}
}

type betaGen struct{}

func (g *betaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type meanParam struct {
			a, b, pct int
		}
		params := []meanParam{
			{3, 7, 30},
			{1, 3, 25},
			{7, 13, 35},
			{3, 2, 60},
			{9, 16, 36},
			{1, 1, 50},
			{4, 1, 80},
		}
		p := params[rand.Intn(len(params))]
		return generator.Problem{
			Question: fmt.Sprintf("Para uma variável aleatória \\(X \\sim \\operatorname{Beta}(\\alpha = %d, \\beta = %d)\\), calcule o valor esperado \\(E[X]\\) expresso como uma porcentagem inteira de 0 a 100.", p.a, p.b),
			Answer:   fmt.Sprintf("%d", p.pct),
			Explanation: fmt.Sprintf("A média de uma distribuição Beta é \\(E[X] = \\frac{\\alpha}{\\alpha + \\beta} = \\frac{%d}{%d} = %.2f\\), que corresponde a %d por cento.",
				p.a, p.a+p.b, float64(p.pct)/100.0, p.pct),
		}
	case 1:
		type modeParam struct {
			a, b, pct int
		}
		params := []modeParam{
			{4, 8, 30},
			{2, 4, 25},
			{3, 4, 40},
			{8, 14, 35},
			{5, 2, 80},
			{3, 3, 50},
		}
		p := params[rand.Intn(len(params))]
		num := p.a - 1
		denom := p.a + p.b - 2
		return generator.Problem{
			Question: fmt.Sprintf("Para uma variável aleatória \\(X \\sim \\operatorname{Beta}(\\alpha = %d, \\beta = %d)\\) com \\(\\alpha, \\beta > 1\\), calcule a moda da distribuição expressa como uma porcentagem inteira de 0 a 100.", p.a, p.b),
			Answer:   fmt.Sprintf("%d", p.pct),
			Explanation: fmt.Sprintf("A moda de uma distribuição Beta com parâmetros maiores que 1 é \\(\\operatorname{Mode} = \\frac{\\alpha - 1}{\\alpha + \\beta - 2} = \\frac{%d}{%d} = %.2f\\), que equivale a %d por cento.",
				num, denom, float64(p.pct)/100.0, p.pct),
		}
	case 2:
		a0 := 1 + rand.Intn(6)
		b0 := 1 + rand.Intn(6)
		s := 2 + rand.Intn(10)
		f := 2 + rand.Intn(10)
		aPost := a0 + s
		return generator.Problem{
			Question: fmt.Sprintf("Um prior bayesiano é modelado como \\(\\operatorname{Beta}(\\alpha = %d, \\beta = %d)\\). Um experimento observa %d sucessos e %d fracassos em ensaios de Bernoulli independentes. Qual é o parâmetro atualizado \\(\\alpha_{\\text{post}}\\) da distribuição Beta a posteriori?", a0, b0, s, f),
			Answer:   fmt.Sprintf("%d", aPost),
			Explanation: fmt.Sprintf("Como o prior Beta é conjugado à verossimilhança de Bernoulli, o parâmetro a posteriori soma os sucessos observados: \\(\\alpha_{\\text{post}} = \\alpha_0 + s = %d + %d = %d\\).",
				a0, s, aPost),
		}
	case 3:
		a := 2 + rand.Intn(8)
		b := 2 + rand.Intn(8)
		total := a + b
		return generator.Problem{
			Question: fmt.Sprintf("Em estatística bayesiana com um prior \\(\\operatorname{Beta}(\\alpha = %d, \\beta = %d)\\), calcule o tamanho efetivo da pseudoamostra a priori \\(\\alpha + \\beta\\).", a, b),
			Answer:   fmt.Sprintf("%d", total),
			Explanation: fmt.Sprintf("A soma dos parâmetros de forma representa o tamanho efetivo da amostra a priori: \\(\\alpha + \\beta = %d + %d = %d\\).",
				a, b, total),
		}
	default:
		k := 2 + rand.Intn(6)
		b := 1 + rand.Intn(5)
		a := k * b
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Beta}(\\alpha = %d, \\beta = %d)\\). Encontre a razão dos valores esperados \\(\\frac{E[X]}{E[1 - X]}\\).", a, b),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Como \\(E[X] = \\frac{\\alpha}{\\alpha + \\beta}\\) e \\(E[1 - X] = \\frac{\\beta}{\\alpha + \\beta}\\), sua razão é \\(\\frac{E[X]}{E[1 - X]} = \\frac{\\alpha}{\\beta} = \\frac{%d}{%d} = %d\\).",
				a, b, k),
		}
	}
}

type binomialDistGen struct{}

func (g *binomialDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type item struct {
			n int
			p float64
		}
		items := []item{
			{20, 0.25},
			{50, 0.40},
			{60, 0.15},
			{80, 0.35},
			{45, 0.20},
			{30, 0.40},
			{75, 0.60},
			{120, 0.05},
		}
		it := items[rand.Intn(len(items))]
		mean := int(math.Round(float64(it.n) * it.p))
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Binomial}(%d, %.2f)\\). Calcule o valor esperado \\(E[X]\\).", it.n, it.p),
			Answer:   fmt.Sprintf("%d", mean),
			Explanation: fmt.Sprintf("O valor esperado de uma variável aleatória binomial é \\(E[X] = n p = %d \\times %.2f = %d\\).",
				it.n, it.p, mean),
		}
	case 1:
		type varItem struct {
			n int
			p float64
			v int
		}
		items := []varItem{
			{36, 0.50, 9},
			{64, 0.50, 16},
			{100, 0.50, 25},
			{144, 0.50, 36},
			{25, 0.20, 4},
			{50, 0.20, 8},
			{75, 0.20, 12},
			{100, 0.20, 16},
			{100, 0.10, 9},
			{200, 0.10, 18},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Binomial}(%d, %.2f)\\). Calcule a variância \\(\\operatorname{Var}(X)\\).", it.n, it.p),
			Answer:   fmt.Sprintf("%d", it.v),
			Explanation: fmt.Sprintf("A variância de uma variável aleatória binomial é \\(\\operatorname{Var}(X) = n p (1 - p) = %d \\times %.2f \\times %.2f = %d\\).",
				it.n, it.p, 1-it.p, it.v),
		}
	case 2:
		type sdItem struct {
			n  int
			p  float64
			v  int
			sd int
		}
		items := []sdItem{
			{36, 0.50, 9, 3},
			{64, 0.50, 16, 4},
			{100, 0.50, 25, 5},
			{144, 0.50, 36, 6},
			{25, 0.20, 4, 2},
			{100, 0.20, 16, 4},
			{225, 0.20, 36, 6},
			{100, 0.10, 9, 3},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) segue uma distribuição binomial \\(\\operatorname{Binomial}(%d, %.2f)\\). Encontre o desvio padrão \\(\\sigma\\).", it.n, it.p),
			Answer:   fmt.Sprintf("%d", it.sd),
			Explanation: fmt.Sprintf("O desvio padrão é \\(\\sigma = \\sqrt{n p (1 - p)} = \\sqrt{%d \\times %.2f \\times %.2f} = \\sqrt{%d} = %d\\).",
				it.n, it.p, 1-it.p, it.v, it.sd),
		}
	case 3:
		type combItem struct {
			n int
			k int
			c int
		}
		items := []combItem{
			{5, 2, 10},
			{6, 2, 15},
			{6, 3, 20},
			{7, 2, 21},
			{7, 3, 35},
			{8, 2, 28},
			{8, 3, 56},
			{9, 2, 36},
			{10, 2, 45},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Em um experimento binomial com \\(n = %d\\) ensaios, quantas sequências distintas contêm exatamente \\(k = %d\\) sucessos?", it.n, it.k),
			Answer:   fmt.Sprintf("%d", it.c),
			Explanation: fmt.Sprintf("O número de sequências é dado pelo coeficiente binomial \\(\\binom{n}{k} = \\binom{%d}{%d} = \\frac{%d!}{%d!(%d - %d)!} = %d\\).",
				it.n, it.k, it.n, it.k, it.n, it.k, it.c),
		}
	default:
		type sumItem struct {
			n1 int
			n2 int
			p  float64
			e  int
		}
		items := []sumItem{
			{30, 20, 0.40, 20},
			{45, 35, 0.25, 20},
			{25, 15, 0.50, 20},
			{40, 60, 0.30, 30},
			{70, 50, 0.15, 18},
			{50, 50, 0.10, 10},
		}
		it := items[rand.Intn(len(items))]
		nTotal := it.n1 + it.n2
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1 \\sim \\operatorname{Binomial}(%d, %.2f)\\) e \\(X_2 \\sim \\operatorname{Binomial}(%d, %.2f)\\) variáveis aleatórias independentes. Encontre o valor esperado de sua soma \\(E[X_1 + X_2]\\).", it.n1, it.p, it.n2, it.p),
			Answer:   fmt.Sprintf("%d", it.e),
			Explanation: fmt.Sprintf("Pela linearidade da esperança, \\(E[X_1 + X_2] = E[X_1] + E[X_2] = (n_1 + n_2)p = (%d + %d) \\times %.2f = %d \\times %.2f = %d\\).",
				it.n1, it.n2, it.p, nTotal, it.p, it.e),
		}
	}
}

type chiSquareGen struct{}

func (g *chiSquareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		kValues := []int{3, 5, 7, 9, 11, 13, 15, 20}
		k := kValues[rand.Intn(len(kValues))]
		v := 2 * k
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\chi^2(%d)\\) seguindo uma distribuição qui-quadrado com %d graus de liberdade. Calcule a variância \\(\\operatorname{Var}(X)\\).", k, k),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("A variância de uma distribuição qui-quadrado com \\(k\\) graus de liberdade é \\(\\operatorname{Var}(X) = 2k = 2 \\times %d = %d\\).",
				k, v),
		}
	case 1:
		type sdItem struct {
			k  int
			v  int
			sd int
		}
		items := []sdItem{
			{2, 4, 2},
			{8, 16, 4},
			{18, 36, 6},
			{32, 64, 8},
			{50, 100, 10},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) segue uma distribuição qui-quadrado com %d graus de liberdade: \\(X \\sim \\chi^2(%d)\\). Encontre o desvio padrão \\(\\sigma\\).", it.k, it.k),
			Answer:   fmt.Sprintf("%d", it.sd),
			Explanation: fmt.Sprintf("Para uma distribuição qui-quadrado, a variância é \\(\\operatorname{Var}(X) = 2k = 2 \\times %d = %d\\). O desvio padrão é \\(\\sigma = \\sqrt{2k} = \\sqrt{%d} = %d\\).",
				it.k, it.v, it.v, it.sd),
		}
	case 2:
		k1List := []int{4, 6, 8, 10, 12}
		k2List := []int{5, 7, 9, 11, 15}
		k1 := k1List[rand.Intn(len(k1List))]
		k2 := k2List[rand.Intn(len(k2List))]
		sumK := k1 + k2
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1 \\sim \\chi^2(%d)\\) e \\(X_2 \\sim \\chi^2(%d)\\) variáveis aleatórias qui-quadrado independentes. Encontre o valor esperado de sua soma \\(E[X_1 + X_2]\\).", k1, k2),
			Answer:   fmt.Sprintf("%d", sumK),
			Explanation: fmt.Sprintf("Pela independência e linearidade da esperança, \\(E[X_1 + X_2] = E[X_1] + E[X_2] = k_1 + k_2 = %d + %d = %d\\).",
				k1, k2, sumK),
		}
	case 3:
		kValues := []int{4, 6, 8, 10, 12, 16, 25}
		k := kValues[rand.Intn(len(kValues))]
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(Z_1, Z_2, \\dots, Z_{%d}\\) variáveis aleatórias normais padrão independentes. Qual é o parâmetro de graus de liberdade \\(k\\) da variável \\(W = \\sum_{i=1}^{%d} Z_i^2\\)?", k, k),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("A soma de \\(k\\) variáveis normais padrão ao quadrado independentes segue uma distribuição qui-quadrado \\(\\chi^2(k)\\). Aqui %d variáveis são somadas, então \\(k = %d\\).",
				k, k),
		}
	default:
		kValues := []int{3, 4, 5, 6, 7, 8, 10}
		k := kValues[rand.Intn(len(kValues))]
		m2 := k*k + 2*k
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\chi^2(%d)\\). Calcule o segundo momento \\(E[X^2]\\).", k),
			Answer:   fmt.Sprintf("%d", m2),
			Explanation: fmt.Sprintf("Usando a fórmula da variância \\(\\operatorname{Var}(X) = E[X^2] - (E[X])^2\\), encontramos \\(E[X^2] = \\operatorname{Var}(X) + (E[X])^2 = 2(%d) + (%d)^2 = %d + %d = %d\\).",
				k, k, 2*k, k*k, m2),
		}
	}
}

type exponentialDistGen struct{}

func (g *exponentialDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type rateItem struct {
			m      int
			lambda int
		}
		items := []rateItem{
			{5, 12},
			{6, 10},
			{10, 6},
			{12, 5},
			{15, 4},
			{20, 3},
			{30, 2},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("As chegadas de clientes seguem uma distribuição exponencial com tempo médio de espera de %d minutos. Qual é a taxa de chegada \\(\\lambda\\) em eventos por hora?", it.m),
			Answer:   fmt.Sprintf("%d", it.lambda),
			Explanation: fmt.Sprintf("Com 60 minutos por hora e média \\(E[X] = %d\\) minutos, o parâmetro de taxa por hora é \\(\\lambda = \\frac{60}{%d} = %d\\).",
				it.m, it.m, it.lambda),
		}
	case 1:
		type memItem struct {
			mu int
			s  int
		}
		items := []memItem{
			{4, 10},
			{5, 8},
			{6, 12},
			{8, 20},
			{10, 15},
			{12, 24},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("A vida útil de um componente segue uma distribuição exponencial com média \\(E[X] = %d\\) horas. Dado que o componente operou sem falhas por %d horas, qual é a vida útil restante esperada até a falha?", it.mu, it.s),
			Answer:   fmt.Sprintf("%d", it.mu),
			Explanation: fmt.Sprintf("Pela propriedade de ausência de memória da distribuição exponencial, o tempo de operação anterior não afeta a vida útil restante: \\(E[X - %d \\mid X > %d] = E[X] = %d\\).",
				it.s, it.s, it.mu),
		}
	case 2:
		l1List := []int{2, 3, 4, 5, 6}
		l2List := []int{3, 4, 5, 7, 8}
		l1 := l1List[rand.Intn(len(l1List))]
		l2 := l2List[rand.Intn(len(l2List))]
		sumL := l1 + l2
		return generator.Problem{
			Question: fmt.Sprintf("Dois sensores independentes monitoram uma máquina. O tempo até o sensor 1 disparar segue \\(\\operatorname{Exp}(\\lambda_1)\\) com taxa \\(\\lambda_1 = %d\\) por dia, e o sensor 2 segue \\(\\operatorname{Exp}(\\lambda_2)\\) com taxa \\(\\lambda_2 = %d\\) por dia. Qual é o parâmetro de taxa \\(\\lambda_{\\min}\\) do tempo do primeiro disparo \\(T = \\min(X_1, X_2)\\)?", l1, l2),
			Answer:   fmt.Sprintf("%d", sumL),
			Explanation: fmt.Sprintf("O mínimo de variáveis exponenciais independentes é exponencialmente distribuído com taxa igual à soma das taxas: \\(\\lambda_{\\min} = \\lambda_1 + \\lambda_2 = %d + %d = %d\\).",
				l1, l2, sumL),
		}
	case 3:
		muList := []int{3, 4, 5, 6, 7, 8, 10}
		mu := muList[rand.Intn(len(muList))]
		m2 := 2 * mu * mu
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Exp}(\\lambda)\\) com média \\(E[X] = %d\\). Calcule o segundo momento \\(E[X^2]\\).", mu),
			Answer:   fmt.Sprintf("%d", m2),
			Explanation: fmt.Sprintf("Para uma variável aleatória exponencial, \\(\\operatorname{Var}(X) = \\mu^2 = %d^2 = %d\\). Portanto, \\(E[X^2] = \\operatorname{Var}(X) + (E[X])^2 = %d + %d = %d\\).",
				mu, mu*mu, mu*mu, mu*mu, m2),
		}
	default:
		type sumItem struct {
			n  int
			mu int
		}
		items := []sumItem{
			{4, 5},
			{5, 6},
			{6, 7},
			{8, 5},
			{10, 4},
			{12, 3},
		}
		it := items[rand.Intn(len(items))]
		total := it.n * it.mu
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1, X_2, \\dots, X_{%d}\\) variáveis aleatórias exponenciais independentes, cada uma com média \\(E[X_i] = %d\\). Encontre o valor esperado de sua soma \\(E[\\sum_{i=1}^{%d} X_i]\\).", it.n, it.mu, it.n),
			Answer:   fmt.Sprintf("%d", total),
			Explanation: fmt.Sprintf("Pela linearidade da esperança, o valor esperado da soma é \\(E[\\sum_{i=1}^{%d} X_i] = %d \\times E[X_1] = %d \\times %d = %d\\).",
				it.n, it.n, it.n, it.mu, total),
		}
	}
}

type gammaDistGen struct{}

func (g *gammaDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type meanItem struct {
			k     int
			theta int
		}
		items := []meanItem{
			{3, 4},
			{4, 5},
			{5, 2},
			{6, 3},
			{7, 4},
			{8, 5},
		}
		it := items[rand.Intn(len(items))]
		mean := it.k * it.theta
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Gamma}(k, \\theta)\\) com parâmetro de forma \\(k = %d\\) e parâmetro de escala \\(\\theta = %d\\). Calcule o valor esperado \\(E[X]\\).", it.k, it.theta),
			Answer:   fmt.Sprintf("%d", mean),
			Explanation: fmt.Sprintf("O valor esperado de uma distribuição Gama com forma \\(k\\) e escala \\(\\theta\\) é \\(E[X] = k \\theta = %d \\times %d = %d\\).",
				it.k, it.theta, mean),
		}
	case 1:
		type varItem struct {
			k     int
			theta int
		}
		items := []varItem{
			{2, 3},
			{3, 4},
			{4, 3},
			{5, 2},
			{6, 4},
			{2, 5},
		}
		it := items[rand.Intn(len(items))]
		v := it.k * it.theta * it.theta
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Gamma}(k, \\theta)\\) com forma \\(k = %d\\) e escala \\(\\theta = %d\\). Calcule a variância \\(\\operatorname{Var}(X)\\).", it.k, it.theta),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("A variância de uma distribuição Gama com forma \\(k\\) e escala \\(\\theta\\) é \\(\\operatorname{Var}(X) = k \\theta^2 = %d \\times %d^2 = %d \\times %d = %d\\).",
				it.k, it.theta, it.k, it.theta*it.theta, v),
		}
	case 2:
		type sdItem struct {
			k     int
			theta int
			sd    int
		}
		items := []sdItem{
			{4, 3, 6},
			{4, 5, 10},
			{9, 2, 6},
			{9, 4, 12},
			{16, 2, 8},
			{16, 3, 12},
		}
		it := items[rand.Intn(len(items))]
		v := it.k * it.theta * it.theta
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) segue uma distribuição Gama com forma \\(k = %d\\) e escala \\(\\theta = %d\\). Encontre o desvio padrão \\(\\sigma\\).", it.k, it.theta),
			Answer:   fmt.Sprintf("%d", it.sd),
			Explanation: fmt.Sprintf("A variância é \\(\\operatorname{Var}(X) = k \\theta^2 = %d \\times %d^2 = %d\\). Portanto, o desvio padrão é \\(\\sigma = \\sqrt{k \\theta^2} = \\sqrt{%d} = %d\\).",
				it.k, it.theta, v, v, it.sd),
		}
	case 3:
		k1List := []int{2, 3, 4, 5}
		k2List := []int{3, 4, 5, 6}
		thetaList := []int{2, 3, 4}
		k1 := k1List[rand.Intn(len(k1List))]
		k2 := k2List[rand.Intn(len(k2List))]
		th := thetaList[rand.Intn(len(thetaList))]
		sumK := k1 + k2
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1 \\sim \\operatorname{Gamma}(%d, %d)\\) e \\(X_2 \\sim \\operatorname{Gamma}(%d, %d)\\) variáveis aleatórias independentes que compartilham o parâmetro de escala \\(\\theta = %d\\). Qual é o parâmetro de forma \\(k_{\\text{sum}}\\) da soma \\(S = X_1 + X_2\\)?", k1, th, k2, th, th),
			Answer:   fmt.Sprintf("%d", sumK),
			Explanation: fmt.Sprintf("A soma de variáveis Gama independentes que compartilham o mesmo parâmetro de escala tem parâmetro de forma igual à soma das formas individuais: \\(k_{\\text{sum}} = k_1 + k_2 = %d + %d = %d\\).",
				k1, k2, sumK),
		}
	default:
		type modeItem struct {
			k     int
			theta int
		}
		items := []modeItem{
			{4, 3},
			{5, 2},
			{6, 4},
			{3, 5},
			{7, 3},
			{8, 2},
		}
		it := items[rand.Intn(len(items))]
		mode := (it.k - 1) * it.theta
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X\\) uma variável com distribuição Gama com parâmetro de forma \\(k = %d\\) e parâmetro de escala \\(\\theta = %d\\). Encontre a moda de \\(X\\).", it.k, it.theta),
			Answer:   fmt.Sprintf("%d", mode),
			Explanation: fmt.Sprintf("Para o parâmetro de forma \\(k \\ge 1\\), a moda de \\(\\operatorname{Gamma}(k, \\theta)\\) é \\((k - 1)\\theta = (%d - 1) \\times %d = %d \\times %d = %d\\).",
				it.k, it.theta, it.k-1, it.theta, mode),
		}
	}
}

type geometricDistGen struct{}

func (g *geometricDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type item struct {
			p   float64
			exp int
		}
		items := []item{
			{0.50, 2},
			{0.25, 4},
			{0.20, 5},
			{0.10, 10},
			{0.05, 20},
			{0.04, 25},
			{0.02, 50},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X\\) uma variável com distribuição geométrica com probabilidade de sucesso \\(p = %.2f\\), contando tentativas até o primeiro sucesso. Encontre o valor esperado \\(E[X]\\).", it.p),
			Answer:   fmt.Sprintf("%d", it.exp),
			Explanation: fmt.Sprintf("O valor esperado de uma variável aleatória geométrica é \\(E[X] = \\frac{1}{p} = \\frac{1}{%.2f} = %d\\).",
				it.p, it.exp),
		}
	case 1:
		mList := []int{2, 3, 4, 5, 6, 10}
		m := mList[rand.Intn(len(mList))]
		v := m * (m - 1)
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Geometric}(p)\\) com probabilidade de sucesso \\(p = \\frac{1}{%d}\\). Calcule a variância \\(\\operatorname{Var}(X)\\).", m),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("A variância de uma distribuição geométrica é \\(\\operatorname{Var}(X) = \\frac{1-p}{p^2} = \\frac{1 - 1/%d}{(1/%d)^2} = \\frac{%d/%d}{1/%d} = %d \\times %d = %d\\).",
				m, m, m-1, m, m*m, m-1, m, v),
		}
	case 2:
		type cdfItem struct {
			p   float64
			k   int
			pct int
		}
		items := []cdfItem{
			{0.50, 1, 50},
			{0.50, 2, 75},
			{0.20, 1, 20},
			{0.20, 2, 36},
			{0.10, 1, 10},
			{0.10, 2, 19},
			{0.60, 2, 84},
			{0.70, 2, 91},
			{0.80, 2, 96},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Em ensaios de Bernoulli independentes, cada um com probabilidade de sucesso \\(p = %.2f\\), qual é a probabilidade (expressa como uma porcentagem inteira de 0 a 100) de que o primeiro sucesso ocorra até o ensaio \\(k = %d\\)?", it.p, it.k),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("A probabilidade acumulada é \\(P(X \\le %d) = 1 - (1-p)^{%d} = 1 - (%.2f)^{%d} = 1 - %.2f = %.2f\\), que equivale a %d por cento.",
				it.k, it.k, 1-it.p, it.k, float64(100-it.pct)/100.0, float64(it.pct)/100.0, it.pct),
		}
	case 3:
		type ratioItem struct {
			p float64
			r int
		}
		items := []ratioItem{
			{0.50, 2},
			{0.75, 4},
			{0.80, 5},
			{0.90, 10},
			{0.95, 20},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Geometric}(p)\\) com probabilidade de sucesso \\(p = %.2f\\). Calcule a razão de probabilidades \\(\\frac{P(X = 1)}{P(X = 2)}\\).", it.p),
			Answer:   fmt.Sprintf("%d", it.r),
			Explanation: fmt.Sprintf("Para uma distribuição geométrica, \\(P(X = 1) = p\\) e \\(P(X = 2) = (1-p)p\\). A razão é \\(\\frac{P(X = 1)}{P(X = 2)} = \\frac{1}{1-p} = \\frac{1}{1 - %.2f} = \\frac{1}{%.2f} = %d\\).",
				it.p, 1-it.p, it.r),
		}
	default:
		type memItem struct {
			p float64
			s int
			e int
		}
		items := []memItem{
			{0.20, 5, 5},
			{0.25, 4, 4},
			{0.10, 8, 10},
			{0.50, 3, 2},
			{0.05, 12, 20},
			{0.04, 15, 25},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória geométrica \\(X\\) tem probabilidade de sucesso \\(p = %.2f\\). Dado que os primeiros %d ensaios resultaram em fracasso, qual é o número esperado de ensaios adicionais necessários até o primeiro sucesso?", it.p, it.s),
			Answer:   fmt.Sprintf("%d", it.e),
			Explanation: fmt.Sprintf("Pela propriedade de ausência de memória da distribuição geométrica, os fracassos anteriores não afetam os ensaios futuros: \\(E[X - %d \\mid X > %d] = E[X] = \\frac{1}{p} = \\frac{1}{%.2f} = %d\\).",
				it.s, it.s, it.p, it.e),
		}
	}
}

type hypergeometricGen struct{}

func (g *hypergeometricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type expItem struct {
			nTotal int
			k      int
			n      int
		}
		items := []expItem{
			{20, 8, 5},
			{30, 12, 10},
			{40, 16, 15},
			{50, 20, 25},
			{24, 6, 12},
			{36, 9, 16},
			{50, 15, 20},
			{60, 24, 15},
		}
		it := items[rand.Intn(len(items))]
		mean := it.n * it.k / it.nTotal
		return generator.Problem{
			Question: fmt.Sprintf("Uma urna contém %d itens no total, incluindo %d itens marcados. Se uma amostra aleatória de %d itens for retirada sem reposição, encontre o número esperado de itens marcados \\(E[X]\\).", it.nTotal, it.k, it.n),
			Answer:   fmt.Sprintf("%d", mean),
			Explanation: fmt.Sprintf("O número esperado de itens marcados na amostragem hipergeométrica sem reposição é \\(E[X] = n \\frac{K}{N} = %d \\times \\frac{%d}{%d} = %d\\).",
				it.n, it.k, it.nTotal, mean),
		}
	case 1:
		type failItem struct {
			nTotal int
			k      int
			n      int
		}
		items := []failItem{
			{20, 8, 5},
			{30, 12, 10},
			{40, 16, 15},
			{50, 20, 25},
			{60, 24, 15},
		}
		it := items[rand.Intn(len(items))]
		nonDef := it.nTotal - it.k
		expNonDef := it.n * nonDef / it.nTotal
		return generator.Problem{
			Question: fmt.Sprintf("Um lote de %d itens contém %d itens defeituosos e %d itens não defeituosos. Se %d itens forem amostrados sem reposição, qual é o número esperado de itens não defeituosos na amostra?", it.nTotal, it.k, nonDef, it.n),
			Answer:   fmt.Sprintf("%d", expNonDef),
			Explanation: fmt.Sprintf("O número esperado de itens não defeituosos é \\(E[X_{\\text{non-def}}] = n \\frac{N - K}{N} = %d \\times \\frac{%d}{%d} = %d\\).",
				it.n, nonDef, it.nTotal, expNonDef),
		}
	case 2:
		type maxItem struct {
			nTotal int
			k      int
			n      int
			max    int
		}
		items := []maxItem{
			{25, 4, 8, 4},
			{30, 5, 9, 5},
			{20, 9, 6, 6},
			{40, 6, 12, 6},
			{35, 14, 8, 8},
			{50, 7, 15, 7},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("De uma população de \\(N = %d\\) contendo \\(K = %d\\) itens-alvo, uma amostra aleatória de \\(n = %d\\) é selecionada sem reposição. Qual é o número máximo teórico de itens-alvo que podem aparecer na amostra?", it.nTotal, it.k, it.n),
			Answer:   fmt.Sprintf("%d", it.max),
			Explanation: fmt.Sprintf("O número observado de itens-alvo não pode exceder o total de itens-alvo na população \\(K = %d\\) nem o tamanho da amostra \\(n = %d\\): \\(\\max(X) = \\min(n, K) = \\min(%d, %d) = %d\\).",
				it.k, it.n, it.n, it.k, it.max),
		}
	case 3:
		type minItem struct {
			nTotal int
			k      int
			n      int
			min    int
		}
		items := []minItem{
			{20, 15, 8, 3},
			{25, 20, 9, 4},
			{30, 24, 10, 4},
			{35, 28, 12, 5},
			{40, 32, 14, 6},
		}
		it := items[rand.Intn(len(items))]
		nonTarget := it.nTotal - it.k
		return generator.Problem{
			Question: fmt.Sprintf("Um comitê de %d membros contém %d veteranos e %d novatos. Se um subcomitê de %d membros for escolhido aleatoriamente sem reposição, qual é o número mínimo de veteranos que deve estar no subcomitê?", it.nTotal, it.k, nonTarget, it.n),
			Answer:   fmt.Sprintf("%d", it.min),
			Explanation: fmt.Sprintf("Mesmo que todos os %d novatos fossem selecionados, os assentos restantes devem ser preenchidos por veteranos: \\(\\min(X) = \\max(0, n - (N - K)) = %d - (%d - %d) = %d - %d = %d\\).",
				nonTarget, it.n, it.nTotal, it.k, it.n, nonTarget, it.min),
		}
	default:
		type combItem struct {
			nTotal int
			n      int
			comb   int
		}
		items := []combItem{
			{6, 2, 15},
			{7, 2, 21},
			{7, 3, 35},
			{8, 2, 28},
			{8, 3, 56},
			{9, 2, 36},
			{10, 2, 45},
			{10, 3, 120},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Em um experimento hipergeométrico com tamanho total da população \\(N = %d\\), quantas amostras não ordenadas distintas de tamanho \\(n = %d\\) podem ser retiradas sem reposição?", it.nTotal, it.n),
			Answer:   fmt.Sprintf("%d", it.comb),
			Explanation: fmt.Sprintf("O número total de amostras possíveis é dado pela fórmula de combinação \\(\\binom{N}{n} = \\binom{%d}{%d} = \\frac{%d!}{%d!(%d - %d)!} = %d\\).",
				it.nTotal, it.n, it.nTotal, it.n, it.nTotal, it.n, it.comb),
		}
	}
}

type normalDistGen struct{}

func (g *normalDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"Quantos parâmetros definem a distribuição Normal?", "2", "N(média, variância) é parametrizada por sua média e sua variância."},
		{"Aproximadamente qual proporção dos dados Normais está dentro de 2 desvios padrão da média? Responda como um decimal.", "0.95", "Aproximadamente 0,68 dentro de 1 desvio padrão, 0,95 dentro de 2 desvios padrão, 0,997 dentro de 3 desvios padrão."},
		{"Qual é a média de uma distribuição Normal padrão?", "0", "Normal padrão: N(0,1) com μ=0, σ=1."},
		{"Qual é a variância de uma distribuição Normal padrão?", "1", "Normal padrão: N(0,1) com μ=0, σ²=1."},
		{"Se X = 70 vem de uma população Normal com média 50 e desvio padrão 10, qual é o escore z?", "2", "Padronização: z = (x - média)/desvio padrão = 20/10."},
		{"A distribuição Normal é simétrica em relação à sua ____.", "mean", "A distribuição Normal é simétrica em relação a μ."},
		{"Qual é a forma da distribuição Normal?", "curva em sino", "A distribuição Normal tem a característica forma de curva em sino."},
		{"As médias amostrais se aproximam de uma distribuição Normal à medida que o tamanho da amostra cresce? (sim/não)", "sim", "TCL: as médias amostrais de variáveis independentes e idênticas se aproximam da Normal à medida que n cresce."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{
		Question:    e.question,
		Answer:      e.answer,
		Explanation: e.exp,
	}
}

type poissonGen struct{}

func (g *poissonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type sdItem struct {
			lambda int
			sd     int
		}
		items := []sdItem{
			{4, 2},
			{9, 3},
			{16, 4},
			{25, 5},
			{36, 6},
			{49, 7},
			{64, 8},
			{81, 9},
			{100, 10},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) segue uma distribuição de Poisson \\(\\operatorname{Poisson}(%d)\\). Encontre o desvio padrão \\(\\sigma\\).", it.lambda),
			Answer:   fmt.Sprintf("%d", it.sd),
			Explanation: fmt.Sprintf("Para uma distribuição de Poisson, a variância é igual ao parâmetro: \\(\\operatorname{Var}(X) = \\lambda = %d\\). Portanto, o desvio padrão é \\(\\sigma = \\sqrt{\\lambda} = \\sqrt{%d} = %d\\).",
				it.lambda, it.lambda, it.sd),
		}
	case 1:
		rates := []int{2, 3, 4, 5, 6, 7, 8}
		times := []int{2, 3, 4, 5}
		lambda := rates[rand.Intn(len(rates))]
		t := times[rand.Intn(len(times))]
		total := lambda * t
		return generator.Problem{
			Question: fmt.Sprintf("Eventos ocorrem segundo um processo de Poisson a uma taxa média de %d eventos por hora. Quantos eventos são esperados em um intervalo de %d horas?", lambda, t),
			Answer:   fmt.Sprintf("%d", total),
			Explanation: fmt.Sprintf("Para um processo de Poisson com taxa \\(\\lambda = %d\\), o número esperado de eventos em \\(t = %d\\) horas é \\(E[N(t)] = \\lambda t = %d \\times %d = %d\\).",
				lambda, t, lambda, t, total),
		}
	case 2:
		l1List := []int{3, 5, 7, 10, 12, 15}
		l2List := []int{4, 6, 8, 11, 14, 20}
		l1 := l1List[rand.Intn(len(l1List))]
		l2 := l2List[rand.Intn(len(l2List))]
		sum := l1 + l2
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X_1 \\sim \\operatorname{Poisson}(%d)\\) e \\(X_2 \\sim \\operatorname{Poisson}(%d)\\) variáveis aleatórias independentes. Encontre a variância da soma \\(\\operatorname{Var}(X_1 + X_2)\\).", l1, l2),
			Answer:   fmt.Sprintf("%d", sum),
			Explanation: fmt.Sprintf("Como \\(X_1\\) e \\(X_2\\) são independentes, \\(\\operatorname{Var}(X_1 + X_2) = \\operatorname{Var}(X_1) + \\operatorname{Var}(X_2) = \\lambda_1 + \\lambda_2 = %d + %d = %d\\).",
				l1, l2, sum),
		}
	case 3:
		type ratioItem struct {
			k      int
			lambda int
			ratio  int
		}
		items := []ratioItem{
			{2, 6, 3},
			{2, 8, 4},
			{2, 10, 5},
			{3, 12, 4},
			{3, 15, 5},
			{4, 20, 5},
			{4, 24, 6},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Poisson}(%d)\\). Encontre a razão de probabilidades \\(\\frac{P(X = %d)}{P(X = %d)}\\).", it.lambda, it.k, it.k-1),
			Answer:   fmt.Sprintf("%d", it.ratio),
			Explanation: fmt.Sprintf("Da função de probabilidade da Poisson, termos consecutivos satisfazem \\(\\frac{P(X = k)}{P(X = k-1)} = \\frac{\\lambda}{k}\\). Aqui \\(\\frac{P(X = %d)}{P(X = %d)} = \\frac{%d}{%d} = %d\\).",
				it.k, it.k-1, it.lambda, it.k, it.ratio),
		}
	default:
		lambdas := []int{2, 3, 4, 5, 6, 7, 8, 10}
		lam := lambdas[rand.Intn(len(lambdas))]
		m2 := lam + lam*lam
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Poisson}(%d)\\). Calcule o segundo momento \\(E[X^2]\\).", lam),
			Answer:   fmt.Sprintf("%d", m2),
			Explanation: fmt.Sprintf("Usando \\(\\operatorname{Var}(X) = E[X^2] - (E[X])^2\\), obtemos \\(E[X^2] = \\lambda + \\lambda^2 = %d + %d = %d\\).",
				lam, lam*lam, m2),
		}
	}
}

type studentTGen struct{}

func (g *studentTGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type oneSampleItem struct {
			n int
		}
		items := []oneSampleItem{
			{15},
			{20},
			{25},
			{30},
			{36},
			{45},
			{50},
			{60},
		}
		it := items[rand.Intn(len(items))]
		df := it.n - 1
		return generator.Problem{
			Question: fmt.Sprintf("Um pesquisador realiza um teste t de uma amostra usando uma amostra aleatória de \\(n = %d\\) observações. Quantos graus de liberdade \\(\\nu\\) tem a distribuição t de Student correspondente?", it.n),
			Answer:   fmt.Sprintf("%d", df),
			Explanation: fmt.Sprintf("Para uma única amostra de tamanho \\(n\\), os graus de liberdade são \\(\\nu = n - 1 = %d - 1 = %d\\).",
				it.n, df),
		}
	case 1:
		type twoSampleItem struct {
			n1 int
			n2 int
		}
		items := []twoSampleItem{
			{15, 20},
			{12, 18},
			{25, 25},
			{16, 24},
			{30, 20},
			{14, 21},
			{22, 18},
			{35, 25},
		}
		it := items[rand.Intn(len(items))]
		df := it.n1 + it.n2 - 2
		return generator.Problem{
			Question: fmt.Sprintf("Um teste t de duas amostras independentes compara dois grupos de tratamento com tamanhos amostrais \\(n_1 = %d\\) e \\(n_2 = %d\\). Assumindo variância agrupada, calcule o total de graus de liberdade \\(\\nu\\).", it.n1, it.n2),
			Answer:   fmt.Sprintf("%d", df),
			Explanation: fmt.Sprintf("Sob variância agrupada, os graus de liberdade são \\(\\nu = n_1 + n_2 - 2 = %d + %d - 2 = %d\\).",
				it.n1, it.n2, df),
		}
	case 2:
		type meanItem struct {
			nu int
		}
		items := []meanItem{
			{3},
			{5},
			{8},
			{12},
			{15},
			{20},
			{28},
			{35},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(T \\sim t(%d)\\) seguindo uma distribuição t de Student com \\(\\nu = %d\\) graus de liberdade. Qual é o valor esperado \\(E[T]\\)?", it.nu, it.nu),
			Answer:   "0",
			Explanation: fmt.Sprintf("Como a distribuição t de Student é simétrica em relação a zero e \\(\\nu = %d > 1\\), o valor esperado é \\(E[T] = 0\\).",
				it.nu),
		}
	case 3:
		type tStatItem struct {
			n    int
			xbar int
			mu0  int
			s    int
			t    int
		}
		items := []tStatItem{
			{16, 58, 50, 8, 4},
			{25, 115, 100, 15, 5},
			{36, 84, 75, 18, 3},
			{16, 46, 40, 12, 2},
			{64, 72, 60, 32, 3},
			{25, 130, 110, 20, 5},
			{36, 95, 85, 12, 5},
			{16, 66, 54, 16, 3},
		}
		it := items[rand.Intn(len(items))]
		diff := it.xbar - it.mu0
		se := diff / it.t
		return generator.Problem{
			Question: fmt.Sprintf("Uma amostra de tamanho \\(n = %d\\) tem média amostral \\(\\bar{x} = %d\\) e desvio padrão amostral \\(s = %d\\). Teste a hipótese \\(H_0: \\mu = %d\\) calculando a estatística t amostral \\(t\\).", it.n, it.xbar, it.s, it.mu0),
			Answer:   fmt.Sprintf("%d", it.t),
			Explanation: fmt.Sprintf("O erro padrão amostral é \\(SE = \\frac{s}{\\sqrt{n}} = \\frac{%d}{\\sqrt{%d}} = %d\\). A estatística de teste é \\(t = \\frac{\\bar{x} - \\mu_0}{SE} = \\frac{%d - %d}{%d} = %d\\).",
				it.s, it.n, se, it.xbar, it.mu0, se, it.t),
		}
	default:
		type pairedItem struct {
			n int
		}
		items := []pairedItem{
			{18},
			{25},
			{32},
			{40},
			{50},
			{15},
			{28},
			{45},
		}
		it := items[rand.Intn(len(items))]
		df := it.n - 1
		return generator.Problem{
			Question: fmt.Sprintf("Um experimento de amostras pareadas mede respostas antes e depois de \\(n = %d\\) participantes. Quais são os graus de liberdade \\(\\nu\\) para o teste t pareado?", it.n),
			Answer:   fmt.Sprintf("%d", df),
			Explanation: fmt.Sprintf("Um teste t pareado reduz o problema a %d escores de diferença, resultando em graus de liberdade \\(\\nu = n - 1 = %d - 1 = %d\\).",
				it.n, it.n, df),
		}
	}
}

type uniformDistGen struct{}

func (g *uniformDistGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type meanItem struct {
			a int
			b int
		}
		items := []meanItem{
			{4, 16},
			{10, 34},
			{6, 26},
			{12, 48},
			{5, 35},
			{8, 40},
			{14, 50},
		}
		it := items[rand.Intn(len(items))]
		mean := (it.a + it.b) / 2
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Uniform}(%d, %d)\\) uma variável aleatória uniforme contínua. Encontre o valor esperado \\(E[X]\\).", it.a, it.b),
			Answer:   fmt.Sprintf("%d", mean),
			Explanation: fmt.Sprintf("O valor esperado de uma variável aleatória uniforme no intervalo \\([a, b]\\) é \\(E[X] = \\frac{a + b}{2} = \\frac{%d + %d}{2} = %d\\).",
				it.a, it.b, mean),
		}
	case 1:
		type varItem struct {
			a int
			b int
		}
		items := []varItem{
			{0, 12},
			{2, 14},
			{1, 19},
			{0, 24},
			{4, 16},
			{5, 11},
			{10, 40},
			{7, 25},
		}
		it := items[rand.Intn(len(items))]
		diff := it.b - it.a
		v := diff * diff / 12
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Uniform}(%d, %d)\\). Calcule a variância \\(\\operatorname{Var}(X)\\).", it.a, it.b),
			Answer:   fmt.Sprintf("%d", v),
			Explanation: fmt.Sprintf("A variância de uma distribuição uniforme em \\([a, b]\\) é \\(\\operatorname{Var}(X) = \\frac{(b - a)^2}{12} = \\frac{(%d - %d)^2}{12} = \\frac{%d}{12} = %d\\).",
				it.b, it.a, diff*diff, v),
		}
	case 2:
		type cdfItem struct {
			a   int
			b   int
			x   int
			pct int
		}
		items := []cdfItem{
			{0, 20, 8, 40},
			{10, 50, 20, 25},
			{5, 25, 15, 50},
			{0, 50, 35, 70},
			{20, 60, 50, 75},
			{10, 35, 30, 80},
			{0, 40, 24, 60},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) é uniformemente distribuída no intervalo \\([%d, %d]\\). Qual é a probabilidade \\(P(X \\le %d)\\) expressa como uma porcentagem inteira de 0 a 100?", it.a, it.b, it.x),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("Para uma distribuição uniforme em \\([a, b]\\), a probabilidade acumulada é \\(P(X \\le %d) = \\frac{%d - %d}{%d - %d} = \\frac{%d}{%d} = %.2f\\), que equivale a %d por cento.",
				it.x, it.x, it.a, it.b, it.a, it.x-it.a, it.b-it.a, float64(it.pct)/100.0, it.pct),
		}
	case 3:
		type subItem struct {
			a   int
			b   int
			c   int
			d   int
			pct int
		}
		items := []subItem{
			{0, 100, 25, 65, 40},
			{10, 60, 20, 45, 50},
			{0, 50, 15, 30, 30},
			{20, 70, 30, 60, 60},
			{0, 80, 16, 56, 50},
			{0, 100, 15, 85, 70},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Uniform}(%d, %d)\\). Encontre a probabilidade \\(P(%d \\le X \\le %d)\\) expressa como uma porcentagem inteira de 0 a 100.", it.a, it.b, it.c, it.d),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("A probabilidade de \\(X\\) estar no subintervalo \\([%d, %d]\\) é \\(P(%d \\le X \\le %d) = \\frac{%d - %d}{%d - %d} = \\frac{%d}{%d} = %.2f\\), que equivale a %d por cento.",
				it.c, it.d, it.c, it.d, it.d, it.c, it.b, it.a, it.d-it.c, it.b-it.a, float64(it.pct)/100.0, it.pct),
		}
	default:
		type m2Item struct {
			a  int
			b  int
			m2 int
		}
		items := []m2Item{
			{0, 6, 12},
			{0, 9, 27},
			{0, 12, 48},
			{0, 15, 75},
			{3, 6, 21},
			{2, 8, 28},
			{3, 9, 39},
			{4, 10, 52},
		}
		it := items[rand.Intn(len(items))]
		sumSq := it.a*it.a + it.a*it.b + it.b*it.b
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X \\sim \\operatorname{Uniform}(%d, %d)\\). Calcule o segundo momento \\(E[X^2]\\).", it.a, it.b),
			Answer:   fmt.Sprintf("%d", it.m2),
			Explanation: fmt.Sprintf("O segundo momento de uma distribuição uniforme contínua em \\([a, b]\\) é \\(E[X^2] = \\frac{a^2 + ab + b^2}{3} = \\frac{%d}{3} = %d\\).",
				sumSq, it.m2),
		}
	}
}

type zTableGen struct{}

func (g *zTableGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type zScoreItem struct {
			x     int
			mu    int
			sigma int
			z     int
		}
		items := []zScoreItem{
			{85, 70, 5, 3},
			{116, 100, 8, 2},
			{42, 50, 4, -2},
			{135, 120, 5, 3},
			{65, 80, 5, -3},
			{148, 100, 12, 4},
			{76, 70, 3, 2},
			{55, 65, 5, -2},
		}
		it := items[rand.Intn(len(items))]
		diff := it.x - it.mu
		return generator.Problem{
			Question: fmt.Sprintf("Uma população com distribuição normal tem média \\(\\mu = %d\\) e desvio padrão \\(\\sigma = %d\\). Calcule o escore z para um valor observado \\(x = %d\\).", it.mu, it.sigma, it.x),
			Answer:   fmt.Sprintf("%d", it.z),
			Explanation: fmt.Sprintf("O escore z padroniza a observação: \\(z = \\frac{x - \\mu}{\\sigma} = \\frac{%d - %d}{%d} = \\frac{%d}{%d} = %d\\).",
				it.x, it.mu, it.sigma, diff, it.sigma, it.z),
		}
	case 1:
		type rawItem struct {
			mu    int
			sigma int
			z     int
			x     int
		}
		items := []rawItem{
			{100, 15, 2, 130},
			{75, 8, 3, 99},
			{50, 6, -2, 38},
			{80, 10, 3, 110},
			{120, 12, 2, 144},
			{60, 5, -3, 45},
			{90, 7, 4, 118},
			{70, 9, -2, 52},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um teste tem distribuição normal com média \\(\\mu = %d\\) e desvio padrão \\(\\sigma = %d\\). Encontre o escore bruto \\(x\\) correspondente a \\(z = %d\\).", it.mu, it.sigma, it.z),
			Answer:   fmt.Sprintf("%d", it.x),
			Explanation: fmt.Sprintf("Despadronizando o escore, obtemos \\(x = \\mu + z\\sigma = %d + (%d \\cdot %d) = %d + %d = %d\\).",
				it.mu, it.z, it.sigma, it.mu, it.z*it.sigma, it.x),
		}
	case 2:
		type empItem struct {
			mu    int
			sigma int
			k     int
			pct   int
		}
		items := []empItem{
			{100, 15, 1, 68},
			{50, 5, 2, 95},
			{70, 10, 1, 68},
			{120, 20, 2, 95},
			{80, 8, 1, 68},
			{90, 12, 2, 95},
			{60, 6, 1, 68},
			{110, 14, 2, 95},
		}
		it := items[rand.Intn(len(items))]
		low := it.mu - it.k*it.sigma
		high := it.mu + it.k*it.sigma
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável segue uma distribuição normal com média \\(\\mu = %d\\) e desvio padrão \\(\\sigma = %d\\). De acordo com a regra empírica, qual porcentagem inteira das observações está entre %d e %d?", it.mu, it.sigma, low, high),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("O intervalo \\([%d, %d]\\) corresponde a \\(\\mu \\pm %d\\sigma\\). Pela regra empírica, aproximadamente %d\\%% dos dados estão dentro de %d desvios padrão da média.",
				low, high, it.k, it.pct, it.k),
		}
	case 3:
		type centItem struct {
			query string
		}
		items := []centItem{
			{"mean"},
			{"median"},
			{"mode"},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Para uma distribuição normal padrão \\(Z \\sim \\mathcal{N}(0, 1)\\), qual é o valor de %s?", it.query),
			Answer:   "0",
			Explanation: fmt.Sprintf("Por simetria e definição da distribuição normal padrão, o %s é exatamente \\(z = 0\\).",
				it.query),
		}
	default:
		type stdNormItem struct {
			property string
			val      int
			symbol   string
		}
		items := []stdNormItem{
			{"variance", 1, "\\sigma^2"},
			{"desvio padrão", 1, "\\sigma"},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o %s da distribuição normal padrão \\(Z \\sim \\mathcal{N}(0, 1)\\)?", it.property),
			Answer:   fmt.Sprintf("%d", it.val),
			Explanation: fmt.Sprintf("Pela definição da distribuição normal padrão, o %s é \\(%s = %d\\).",
				it.property, it.symbol, it.val),
		}
	}
}

// ----- stat.infer.* (inference) -----

type confidenceGen struct{}

func (g *confidenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type marginItem struct {
			n     int
			sigma int
			z     int
			e     int
		}
		items := []marginItem{
			{25, 15, 2, 6},
			{36, 24, 2, 8},
			{64, 40, 2, 10},
			{100, 30, 3, 9},
			{100, 50, 2, 10},
			{144, 36, 2, 6},
			{144, 48, 3, 12},
			{225, 45, 2, 6},
		}
		it := items[rand.Intn(len(items))]
		se := it.e / it.z
		return generator.Problem{
			Question: fmt.Sprintf("Uma amostra aleatória de tamanho \\(n = %d\\) é retirada de uma população com desvio padrão \\(\\sigma = %d\\). Usando o valor crítico \\(z = %d\\), calcule a margem de erro \\(E\\).", it.n, it.sigma, it.z),
			Answer:   fmt.Sprintf("%d", it.e),
			Explanation: fmt.Sprintf("A margem de erro para um intervalo de confiança é \\(E = z \\cdot \\frac{\\sigma}{\\sqrt{n}} = %d \\cdot \\frac{%d}{\\sqrt{%d}} = %d \\cdot %d = %d\\).",
				it.z, it.sigma, it.n, it.z, se, it.e),
		}
	case 1:
		type sampleSizeItem struct {
			sigma int
			z     int
			e     int
			ratio int
			n     int
		}
		items := []sampleSizeItem{
			{10, 2, 4, 5, 25},
			{15, 2, 5, 6, 36},
			{20, 2, 5, 8, 64},
			{12, 2, 3, 8, 64},
			{30, 2, 6, 10, 100},
			{16, 2, 4, 8, 64},
			{24, 3, 6, 12, 144},
			{25, 2, 5, 10, 100},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um pesquisador exige uma margem de erro de \\(E = %d\\) com valor crítico \\(z = %d\\) de uma população com desvio padrão \\(\\sigma = %d\\). Determine o tamanho de amostra necessário \\(n\\).", it.e, it.z, it.sigma),
			Answer:   fmt.Sprintf("%d", it.n),
			Explanation: fmt.Sprintf("A fórmula do tamanho de amostra necessário é \\(n = \\left(\\frac{z\\sigma}{E}\\right)^2 = \\left(\\frac{%d \\cdot %d}{%d}\\right)^2 = %d^2 = %d\\).",
				it.z, it.sigma, it.e, it.ratio, it.n),
		}
	case 2:
		type midpointItem struct {
			lower int
			upper int
			mean  int
		}
		items := []midpointItem{
			{64, 76, 70},
			{42, 58, 50},
			{115, 145, 130},
			{82, 98, 90},
			{23, 37, 30},
			{180, 220, 200},
			{75, 105, 90},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um intervalo de confiança para a média populacional é calculado como \\([%d, %d]\\). Encontre a estimativa pontual da média amostral \\(\\bar{x}\\).", it.lower, it.upper),
			Answer:   fmt.Sprintf("%d", it.mean),
			Explanation: fmt.Sprintf("A média amostral é o ponto médio do intervalo de confiança: \\(\\bar{x} = \\frac{L + U}{2} = \\frac{%d + %d}{2} = \\frac{%d}{2} = %d\\).",
				it.lower, it.upper, it.lower+it.upper, it.mean),
		}
	case 3:
		type widthItem struct {
			lower  int
			upper  int
			margin int
		}
		items := []widthItem{
			{38, 62, 12},
			{85, 105, 10},
			{14, 26, 6},
			{55, 75, 10},
			{120, 150, 15},
			{63, 81, 9},
			{210, 250, 20},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um intervalo de confiança simétrico para um parâmetro populacional é dado por \\([%d, %d]\\). Qual é a margem de erro \\(E\\)?", it.lower, it.upper),
			Answer:   fmt.Sprintf("%d", it.margin),
			Explanation: fmt.Sprintf("A margem de erro é metade da largura do intervalo: \\(E = \\frac{U - L}{2} = \\frac{%d - %d}{2} = \\frac{%d}{2} = %d\\).",
				it.upper, it.lower, it.upper-it.lower, it.margin),
		}
	default:
		type totalWidthItem struct {
			e int
			w int
		}
		items := []totalWidthItem{
			{7, 14},
			{12, 24},
			{9, 18},
			{15, 30},
			{8, 16},
			{22, 44},
			{16, 32},
			{25, 50},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um relatório de pesquisa estabelece um intervalo de confiança com margem de erro \\(E = %d\\). Qual é a largura total \\(W\\) desse intervalo de confiança?", it.e),
			Answer:   fmt.Sprintf("%d", it.w),
			Explanation: fmt.Sprintf("A largura total de um intervalo de confiança que abrange \\([\\bar{x} - E, \\bar{x} + E]\\) é \\(W = 2E = 2 \\cdot %d = %d\\).",
				it.e, it.w),
		}
	}
}

type samplingGen struct{}

func (g *samplingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type seItem struct {
			n     int
			sigma int
			se    int
		}
		items := []seItem{
			{16, 20, 5},
			{25, 35, 7},
			{36, 42, 7},
			{64, 48, 6},
			{100, 80, 8},
			{144, 72, 6},
			{25, 15, 3},
			{36, 18, 3},
		}
		it := items[rand.Intn(len(items))]
		sqrtN := it.sigma / it.se
		return generator.Problem{
			Question: fmt.Sprintf("Uma população tem desvio padrão \\(\\sigma = %d\\). Se uma amostra aleatória de tamanho \\(n = %d\\) for retirada, calcule o erro padrão da média \\(\\sigma_{\\bar{x}}\\).", it.sigma, it.n),
			Answer:   fmt.Sprintf("%d", it.se),
			Explanation: fmt.Sprintf("O erro padrão da média é \\(\\sigma_{\\bar{x}} = \\frac{\\sigma}{\\sqrt{n}} = \\frac{%d}{\\sqrt{%d}} = \\frac{%d}{%d} = %d\\).",
				it.sigma, it.n, it.sigma, sqrtN, it.se),
		}
	case 1:
		type varItem struct {
			varPop int
			n      int
			v      int
		}
		items := []varItem{
			{120, 5, 24},
			{200, 8, 25},
			{180, 12, 15},
			{90, 6, 15},
			{144, 9, 16},
			{300, 15, 20},
			{160, 10, 16},
			{240, 16, 15},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória tem variância populacional \\(\\sigma^2 = %d\\). Uma amostra aleatória de tamanho \\(n = %d\\) é retirada. Qual é a variância da média amostral \\(\\operatorname{Var}(\\bar{X})\\)?", it.varPop, it.n),
			Answer:   fmt.Sprintf("%d", it.v),
			Explanation: fmt.Sprintf("A variância da média amostral é \\(\\operatorname{Var}(\\bar{X}) = \\frac{\\sigma^2}{n} = \\frac{%d}{%d} = %d\\).",
				it.varPop, it.n, it.v),
		}
	case 2:
		type meanItem struct {
			mu int
			n  int
		}
		items := []meanItem{
			{45, 25},
			{72, 36},
			{110, 50},
			{85, 100},
			{28, 16},
			{135, 64},
			{54, 40},
			{96, 60},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma população tem média \\(\\mu = %d\\). Se amostras aleatórias de tamanho \\(n = %d\\) são coletadas repetidamente, qual é o valor esperado da média amostral \\(E[\\bar{X}]\\)?", it.mu, it.n),
			Answer:   fmt.Sprintf("%d", it.mu),
			Explanation: fmt.Sprintf("A média amostral é um estimador não viesado da média populacional, então \\(E[\\bar{X}] = \\mu = %d\\).",
				it.mu),
		}
	case 3:
		type sampleSizeReqItem struct {
			sigma int
			se    int
			n     int
		}
		items := []sampleSizeReqItem{
			{24, 4, 36},
			{30, 5, 36},
			{40, 5, 64},
			{50, 5, 100},
			{36, 4, 81},
			{48, 6, 64},
			{60, 5, 144},
			{42, 6, 49},
		}
		it := items[rand.Intn(len(items))]
		ratio := it.sigma / it.se
		return generator.Problem{
			Question: fmt.Sprintf("Uma população tem desvio padrão \\(\\sigma = %d\\). Qual tamanho de amostra \\(n\\) é necessário para que o erro padrão da média seja igual a \\(\\sigma_{\\bar{x}} = %d\\)?", it.sigma, it.se),
			Answer:   fmt.Sprintf("%d", it.n),
			Explanation: fmt.Sprintf("Resolvendo \\(\\sigma_{\\bar{x}} = \\frac{\\sigma}{\\sqrt{n}}\\), obtém-se \\(n = \\left(\\frac{\\sigma}{\\sigma_{\\bar{x}}}\\right)^2 = \\left(\\frac{%d}{%d}\\right)^2 = %d^2 = %d\\).",
				it.sigma, it.se, ratio, it.n),
		}
	default:
		type totalItem struct {
			n   int
			mu  int
			sum int
		}
		items := []totalItem{
			{8, 15, 120},
			{12, 20, 240},
			{10, 35, 350},
			{6, 45, 270},
			{15, 14, 210},
			{9, 25, 225},
			{16, 30, 480},
			{7, 50, 350},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma amostra de tamanho \\(n = %d\\) é retirada de uma distribuição com média \\(\\mu = %d\\). Encontre o valor esperado do total amostral \\(E\\left[\\sum_{i=1}^n X_i\\right]\\).", it.n, it.mu),
			Answer:   fmt.Sprintf("%d", it.sum),
			Explanation: fmt.Sprintf("Pela linearidade da esperança, o total esperado das observações é \\(E\\left[\\sum_{i=1}^n X_i\\right] = n\\mu = %d \\cdot %d = %d\\).",
				it.n, it.mu, it.sum),
		}
	}
}

// ----- stat.prob.* (additional probability) -----

type bayesGen struct{}

func (g *bayesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type postItem struct {
			pA      int
			pBA     int
			pBAc    int
			postPct int
		}
		items := []postItem{
			{50, 80, 20, 80},
			{50, 60, 20, 75},
			{50, 90, 30, 75},
			{40, 90, 40, 60},
			{25, 60, 20, 50},
			{10, 90, 10, 50},
			{50, 60, 40, 60},
			{25, 90, 10, 75},
		}
		it := items[rand.Intn(len(items))]
		num := float64(it.pBA*it.pA) / 10000.0
		den := num + float64(it.pBAc*(100-it.pA))/10000.0
		return generator.Problem{
			Question: fmt.Sprintf("Em um teste de hipótese binário, o evento \\(A\\) tem probabilidade a priori \\(P(A) = %d\\%%\\). A evidência \\(B\\) ocorre com verossimilhança \\(P(B \\mid A) = %d\\%%\\) e probabilidade de falso alarme \\(P(B \\mid A^c) = %d\\%%\\). Calcule a probabilidade a posteriori \\(P(A \\mid B)\\) como porcentagem inteira.", it.pA, it.pBA, it.pBAc),
			Answer:   fmt.Sprintf("%d", it.postPct),
			Explanation: fmt.Sprintf("Pelo teorema de Bayes, \\(P(A \\mid B) = \\frac{P(B \\mid A)P(A)}{P(B \\mid A)P(A) + P(B \\mid A^c)P(A^c)} = \\frac{%.3f}{%.3f} = %d\\%%\\).",
				num, den, it.postPct),
		}
	case 1:
		type totalItem struct {
			pA1      int
			pA2      int
			pBA1     int
			pBA2     int
			totalPct int
		}
		items := []totalItem{
			{60, 40, 30, 80, 50},
			{70, 30, 40, 90, 55},
			{50, 50, 24, 66, 45},
			{80, 20, 25, 75, 35},
			{40, 60, 50, 20, 32},
			{30, 70, 80, 40, 52},
			{50, 50, 36, 84, 60},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(A_1\\) e \\(A_2\\) uma partição do espaço amostral com \\(P(A_1) = %d\\%%\\) e \\(P(A_2) = %d\\%%\\). Se \\(P(B \\mid A_1) = %d\\%%\\) e \\(P(B \\mid A_2) = %d\\%%\\), calcule a probabilidade total \\(P(B)\\) como porcentagem inteira.", it.pA1, it.pA2, it.pBA1, it.pBA2),
			Answer:   fmt.Sprintf("%d", it.totalPct),
			Explanation: fmt.Sprintf("Pela lei da probabilidade total, \\(P(B) = P(B \\mid A_1)P(A_1) + P(B \\mid A_2)P(A_2) = (%d\\%% \\cdot %d\\%%) + (%d\\%% \\cdot %d\\%%) = %d\\%%\\).",
				it.pBA1, it.pA1, it.pBA2, it.pA2, it.totalPct),
		}
	case 2:
		type oddsItem struct {
			priorOdds int
			lr        int
			postOdds  int
		}
		items := []oddsItem{
			{2, 3, 6},
			{3, 4, 12},
			{1, 5, 5},
			{4, 2, 8},
			{5, 3, 15},
			{2, 7, 14},
			{6, 3, 18},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma hipótese tem chances a priori de %d para 1 a favor de \\(A\\). A nova observação \\(B\\) produz uma razão de verossimilhança \\(\\frac{P(B \\mid A)}{P(B \\mid A^c)} = %d\\). Quais são as chances a posteriori atualizadas a favor de \\(A\\)?", it.priorOdds, it.lr),
			Answer:   fmt.Sprintf("%d", it.postOdds),
			Explanation: fmt.Sprintf("Na forma de chances, a regra de Bayes afirma \\(\\text{Chances a Posteriori} = \\text{Chances a Priori} \\cdot \\text{Razão de Verossimilhança} = %d \\cdot %d = %d\\).",
				it.priorOdds, it.lr, it.postOdds),
		}
	case 3:
		type fpItem struct {
			n    int
			spec int
			fp   int
		}
		items := []fpItem{
			{2000, 95, 100},
			{5000, 98, 100},
			{1000, 96, 40},
			{4000, 97, 120},
			{3000, 99, 30},
			{8000, 95, 400},
			{6000, 98, 120},
			{10000, 99, 100},
		}
		it := items[rand.Intn(len(items))]
		fpRate := 100 - it.spec
		return generator.Problem{
			Question: fmt.Sprintf("Um teste de triagem diagnóstica tem especificidade \\(%d\\%%\\). Em um grupo controle de %d indivíduos saudáveis, quantos resultados falso-positivos são esperados?", it.spec, it.n),
			Answer:   fmt.Sprintf("%d", it.fp),
			Explanation: fmt.Sprintf("A taxa de falso-positivos é \\(100\\%% - \\text{especificidade} = 100\\%% - %d\\%% = %d\\%%\\). Para %d indivíduos saudáveis, os falso-positivos esperados são \\(%d \\cdot %d\\%% = %d\\).",
				it.spec, fpRate, it.n, it.n, fpRate, it.fp),
		}
	default:
		type compItem struct {
			k int
		}
		items := []compItem{
			{75},
			{80},
			{60},
			{70},
			{85},
			{92},
			{65},
			{88},
		}
		it := items[rand.Intn(len(items))]
		comp := 100 - it.k
		return generator.Problem{
			Question: fmt.Sprintf("Após condicionar à observação \\(B\\), a probabilidade a posteriori é \\(P(A \\mid B) = %d\\%%\\). Qual é a probabilidade da hipótese complementar \\(P(A^c \\mid B)\\) como porcentagem inteira?", it.k),
			Answer:   fmt.Sprintf("%d", comp),
			Explanation: fmt.Sprintf("As probabilidades condicionais satisfazem a regra do complemento: \\(P(A^c \\mid B) = 100\\%% - P(A \\mid B) = 100\\%% - %d\\%% = %d\\%%\\).",
				it.k, comp),
		}
	}
}

type continuousRVGen struct{}

func (g *continuousRVGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type pointItem struct {
			c int
		}
		items := []pointItem{
			{3},
			{7},
			{12},
			{25},
			{40},
			{65},
			{80},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X\\) uma variável aleatória contínua com função densidade de probabilidade \\(f(x)\\). Qual é o valor exato de \\(P(X = %d)\\)?", it.c),
			Answer:   "0",
			Explanation: fmt.Sprintf("Para toda variável aleatória contínua, a probabilidade de assumir qualquer ponto exato é zero: \\(P(X = %d) = \\int_{%d}^{%d} f(x)\\,dx = 0\\).",
				it.c, it.c, it.c),
		}
	case 1:
		type triItem struct {
			b   int
			b2  int
			x0  int
			pct int
		}
		items := []triItem{
			{10, 100, 5, 25},
			{10, 100, 6, 36},
			{10, 100, 7, 49},
			{10, 100, 8, 64},
			{10, 100, 9, 81},
			{20, 400, 10, 25},
			{20, 400, 14, 49},
			{20, 400, 16, 64},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória contínua \\(X\\) tem função densidade de probabilidade \\(f(x) = \\frac{2x}{%d}\\) no intervalo \\([0, %d]\\). Calcule a probabilidade acumulada \\(P(X \\le %d)\\) como porcentagem inteira.", it.b2, it.b, it.x0),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("Integrando a função densidade, obtém-se \\(P(X \\le %d) = \\int_{0}^{%d} \\frac{2x}{%d}\\,dx = \\left[ \\frac{x^2}{%d} \\right]_{0}^{%d} = \\frac{%d}{%d} = %d\\%%\\).",
				it.x0, it.x0, it.b2, it.b2, it.x0, it.x0*it.x0, it.b2, it.pct),
		}
	case 2:
		type cdfDiffItem struct {
			a  int
			b  int
			fa int
			fb int
		}
		items := []cdfDiffItem{
			{2, 6, 25, 75},
			{1, 5, 15, 80},
			{3, 8, 30, 90},
			{2, 7, 20, 85},
			{0, 4, 10, 70},
			{4, 9, 35, 95},
			{1, 6, 18, 68},
			{2, 8, 22, 72},
		}
		it := items[rand.Intn(len(items))]
		diff := it.fb - it.fa
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória contínua \\(X\\) tem função de distribuição acumulada \\(F(x)\\). Se \\(F(%d) = %d\\%%\\) e \\(F(%d) = %d\\%%\\), qual é \\(P(%d \\le X \\le %d)\\) como porcentagem inteira?", it.a, it.fa, it.b, it.fb, it.a, it.b),
			Answer:   fmt.Sprintf("%d", diff),
			Explanation: fmt.Sprintf("Pela propriedade fundamental das funções de distribuição acumulada, \\(P(%d \\le X \\le %d) = F(%d) - F(%d) = %d\\%% - %d\\%% = %d\\%%\\).",
				it.a, it.b, it.b, it.a, it.fb, it.fa, diff),
		}
	case 3:
		type tailItem struct {
			x   int
			pct int
		}
		items := []tailItem{
			{5, 60},
			{8, 75},
			{10, 85},
			{4, 70},
			{12, 90},
			{7, 65},
			{9, 82},
			{15, 95},
		}
		it := items[rand.Intn(len(items))]
		comp := 100 - it.pct
		return generator.Problem{
			Question: fmt.Sprintf("Para uma variável aleatória contínua \\(X\\) com FDA \\(F(x)\\), a probabilidade \\(P(X \\le %d) = %d\\%%\\). Encontre a probabilidade da cauda \\(P(X > %d)\\) como uma porcentagem inteira.", it.x, it.pct, it.x),
			Answer:   fmt.Sprintf("%d", comp),
			Explanation: fmt.Sprintf("A regra do complemento para distribuições acumuladas dá \\(P(X > %d) = 100\\%% - P(X \\le %d) = 100\\%% - %d\\%% = %d\\%%\\).",
				it.x, it.x, it.pct, comp),
		}
	default:
		type unifItem struct {
			a   int
			b   int
			c   int
			d   int
			pct int
		}
		items := []unifItem{
			{0, 50, 10, 30, 40},
			{0, 40, 8, 28, 50},
			{10, 60, 25, 40, 30},
			{0, 100, 25, 75, 50},
			{20, 70, 35, 55, 40},
			{0, 25, 5, 15, 40},
			{10, 50, 18, 38, 50},
			{0, 20, 6, 14, 40},
		}
		it := items[rand.Intn(len(items))]
		lenSub := it.d - it.c
		lenTot := it.b - it.a
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável contínua \\(X\\) é uniformemente distribuída em \\([%d, %d]\\). Qual é a probabilidade \\(P(%d \\le X \\le %d)\\) como uma porcentagem inteira?", it.a, it.b, it.c, it.d),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("Para uma distribuição uniforme contínua, \\(P(%d \\le X \\le %d) = \\frac{%d - %d}{%d - %d} = \\frac{%d}{%d} = %d\\%%\\).",
				it.c, it.d, it.d, it.c, it.b, it.a, lenSub, lenTot, it.pct),
		}
	}
}

type discreteRVGen struct{}

func (g *discreteRVGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type missingItem struct {
			p1 int
			p2 int
			p3 int
			p4 int
		}
		items := []missingItem{
			{15, 25, 35, 25},
			{20, 30, 40, 10},
			{10, 45, 25, 20},
			{22, 18, 30, 30},
			{12, 28, 45, 15},
			{35, 15, 35, 15},
			{16, 24, 20, 40},
			{25, 25, 30, 20},
		}
		it := items[rand.Intn(len(items))]
		sum3 := it.p1 + it.p2 + it.p3
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória discreta \\(X\\) tem suporte \\(\\{1, 2, 3, 4\\}\\). Se \\(P(X = 1) = %d\\%%\\), \\(P(X = 2) = %d\\%%\\) e \\(P(X = 3) = %d\\%%\\), determine \\(P(X = 4)\\) como uma porcentagem inteira.", it.p1, it.p2, it.p3),
			Answer:   fmt.Sprintf("%d", it.p4),
			Explanation: fmt.Sprintf("As probabilidades de uma distribuição discreta devem somar 100\\%%: \\(P(X = 4) = 100\\%% - (%d\\%% + %d\\%% + %d\\%%) = 100\\%% - %d\\%% = %d\\%%\\).",
				it.p1, it.p2, it.p3, sum3, it.p4),
		}
	case 1:
		type cdfItem struct {
			p1  int
			p2  int
			p3  int
			p4  int
			k   int
			cdf int
		}
		items := []cdfItem{
			{20, 35, 25, 20, 2, 55},
			{15, 25, 40, 20, 2, 40},
			{30, 30, 20, 20, 3, 80},
			{10, 40, 30, 20, 3, 80},
			{25, 35, 15, 25, 2, 60},
			{18, 32, 26, 24, 2, 50},
			{12, 28, 35, 25, 3, 75},
			{22, 38, 25, 15, 2, 60},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória discreta \\(X\\) tem probabilidades \\(P(X = 1) = %d\\%%\\), \\(P(X = 2) = %d\\%%\\), \\(P(X = 3) = %d\\%%\\) e \\(P(X = 4) = %d\\%%\\). Calcule a probabilidade acumulada \\(F(%d) = P(X \\le %d)\\) como uma porcentagem inteira.", it.p1, it.p2, it.p3, it.p4, it.k, it.k),
			Answer:   fmt.Sprintf("%d", it.cdf),
			Explanation: fmt.Sprintf("A FDA é a soma das probabilidades até %d: \\(F(%d) = P(X \\le %d) = %d\\%%\\).",
				it.k, it.k, it.k, it.cdf),
		}
	case 2:
		type tailItem struct {
			p3 int
			p4 int
		}
		items := []tailItem{
			{30, 15},
			{25, 35},
			{40, 20},
			{35, 25},
			{20, 15},
			{50, 10},
			{15, 25},
			{32, 18},
		}
		it := items[rand.Intn(len(items))]
		tail := it.p3 + it.p4
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória assume valores em \\(\\{1, 2, 3, 4\\}\\). Se \\(P(X = 3) = %d\\%%\\) e \\(P(X = 4) = %d\\%%\\), calcule \\(P(X \\ge 3)\\) como uma porcentagem inteira.", it.p3, it.p4),
			Answer:   fmt.Sprintf("%d", tail),
			Explanation: fmt.Sprintf("Para valores discretos, \\(P(X \\ge 3) = P(X = 3) + P(X = 4) = %d\\%% + %d\\%% = %d\\%%\\).",
				it.p3, it.p4, tail),
		}
	case 3:
		type weightItem struct {
			w1      int
			w2      int
			w3      int
			targetX int
			targetW int
			ansPct  int
		}
		items := []weightItem{
			{2, 3, 5, 3, 5, 50},
			{3, 7, 10, 2, 7, 35},
			{4, 9, 12, 3, 12, 48},
			{1, 3, 6, 2, 3, 30},
			{5, 15, 30, 2, 15, 30},
			{7, 8, 10, 1, 7, 28},
			{2, 5, 13, 2, 5, 25},
			{6, 14, 30, 3, 30, 60},
		}
		it := items[rand.Intn(len(items))]
		totalW := it.w1 + it.w2 + it.w3
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória discreta \\(X \\in \\{1, 2, 3\\}\\) tem probabilidades proporcionais aos pesos \\(w_1 = %d\\), \\(w_2 = %d\\) e \\(w_3 = %d\\). Calcule \\(P(X = %d)\\) como uma porcentagem inteira.", it.w1, it.w2, it.w3, it.targetX),
			Answer:   fmt.Sprintf("%d", it.ansPct),
			Explanation: fmt.Sprintf("O peso total é \\(W = %d + %d + %d = %d\\). A probabilidade é \\(P(X = %d) = \\frac{%d}{%d} = %d\\%%\\).",
				it.w1, it.w2, it.w3, totalW, it.targetX, it.targetW, totalW, it.ansPct),
		}
	default:
		type unifItem struct {
			n   int
			m   int
			pct int
		}
		items := []unifItem{
			{10, 3, 30},
			{10, 7, 70},
			{20, 9, 45},
			{20, 13, 65},
			{25, 11, 44},
			{25, 16, 64},
			{50, 21, 42},
			{50, 37, 74},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Um ponteiro inteiro justo tem a mesma probabilidade de parar em qualquer inteiro de 1 a %d. Qual é a probabilidade de o resultado cair em um subconjunto designado de %d resultados distintos como uma porcentagem inteira?", it.n, it.m),
			Answer:   fmt.Sprintf("%d", it.pct),
			Explanation: fmt.Sprintf("Em uma distribuição uniforme discreta sobre %d elementos, qualquer subconjunto de tamanho %d tem probabilidade \\(\\frac{%d}{%d} = %d\\%%\\).",
				it.n, it.m, it.m, it.n, it.pct),
		}
	}
}

type expectedValueGen struct{}

func (g *expectedValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type linItem struct {
			ex  int
			a   int
			b   int
			ans int
		}
		items := []linItem{
			{4, 3, 5, 17},
			{6, 2, 7, 19},
			{5, 4, 3, 23},
			{8, 3, 6, 30},
			{7, 5, 4, 39},
			{9, 2, 8, 26},
			{10, 3, 12, 42},
			{12, 4, 5, 53},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(X\\) uma variável aleatória com valor esperado \\(E[X] = %d\\). Calcule \\(E[%dX + %d]\\).", it.ex, it.a, it.b),
			Answer:   fmt.Sprintf("%d", it.ans),
			Explanation: fmt.Sprintf("Pela linearidade do valor esperado, \\(E[%dX + %d] = %dE[X] + %d = (%d \\cdot %d) + %d = %d\\).",
				it.a, it.b, it.a, it.b, it.a, it.ex, it.b, it.ans),
		}
	case 1:
		type combItem struct {
			ex  int
			ey  int
			a   int
			b   int
			ans int
		}
		items := []combItem{
			{5, 8, 2, 3, 34},
			{4, 7, 3, 2, 26},
			{6, 9, 4, 3, 51},
			{10, 4, 2, 5, 40},
			{8, 6, 3, 4, 48},
			{7, 12, 5, 2, 59},
			{9, 5, 2, 6, 48},
			{3, 11, 4, 3, 45},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("As variáveis aleatórias \\(X\\) e \\(Y\\) têm valores esperados \\(E[X] = %d\\) e \\(E[Y] = %d\\). Calcule \\(E[%dX + %dY]\\).", it.ex, it.ey, it.a, it.b),
			Answer:   fmt.Sprintf("%d", it.ans),
			Explanation: fmt.Sprintf("Pela linearidade do valor esperado, \\(E[%dX + %dY] = %dE[X] + %dE[Y] = (%d \\cdot %d) + (%d \\cdot %d) = %d + %d = %d\\).",
				it.a, it.b, it.a, it.b, it.a, it.ex, it.b, it.ey, it.a*it.ex, it.b*it.ey, it.ans),
		}
	case 2:
		type momentItem struct {
			ex  int
			vx  int
			ex2 int
		}
		items := []momentItem{
			{3, 7, 16},
			{4, 9, 25},
			{5, 11, 36},
			{6, 13, 49},
			{7, 15, 64},
			{8, 17, 81},
			{10, 25, 125},
			{12, 20, 164},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória \\(X\\) tem valor esperado \\(E[X] = %d\\) e variância \\(\\operatorname{Var}(X) = %d\\). Calcule o segundo momento \\(E[X^2]\\).", it.ex, it.vx),
			Answer:   fmt.Sprintf("%d", it.ex2),
			Explanation: fmt.Sprintf("Usando a fórmula da variância \\(\\operatorname{Var}(X) = E[X^2] - (E[X])^2\\), encontramos \\(E[X^2] = \\operatorname{Var}(X) + (E[X])^2 = %d + %d^2 = %d + %d = %d\\).",
				it.vx, it.ex, it.vx, it.ex*it.ex, it.ex2),
		}
	case 3:
		type discreteItem struct {
			x1   int
			x2   int
			x3   int
			p1   float64
			p2   float64
			p3   float64
			mean int
		}
		items := []discreteItem{
			{2, 6, 10, 0.25, 0.50, 0.25, 6},
			{1, 5, 9, 0.20, 0.60, 0.20, 5},
			{3, 7, 11, 0.30, 0.40, 0.30, 7},
			{4, 8, 16, 0.25, 0.50, 0.25, 9},
			{0, 5, 10, 0.30, 0.40, 0.30, 5},
			{1, 6, 11, 0.40, 0.20, 0.40, 6},
			{2, 7, 12, 0.10, 0.80, 0.10, 7},
			{4, 10, 16, 0.30, 0.40, 0.30, 10},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma variável aleatória discreta \\(X\\) assume os valores %d, %d e %d com probabilidades %.2f, %.2f e %.2f, respectivamente. Calcule o valor esperado \\(E[X]\\).", it.x1, it.x2, it.x3, it.p1, it.p2, it.p3),
			Answer:   fmt.Sprintf("%d", it.mean),
			Explanation: fmt.Sprintf("O valor esperado é a soma ponderada pelas probabilidades \\(E[X] = \\sum x_i P(X = x_i) = (%d \\cdot %.2f) + (%d \\cdot %.2f) + (%d \\cdot %.2f) = %d\\).",
				it.x1, it.p1, it.x2, it.p2, it.x3, it.p3, it.mean),
		}
	default:
		type prodItem struct {
			ex   int
			ey   int
			prod int
		}
		items := []prodItem{
			{4, 7, 28},
			{5, 9, 45},
			{6, 8, 48},
			{3, 12, 36},
			{7, 8, 56},
			{9, 6, 54},
			{11, 5, 55},
			{12, 7, 84},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Sejam \\(X\\) e \\(Y\\) variáveis aleatórias independentes com \\(E[X] = %d\\) e \\(E[Y] = %d\\). Encontre o valor esperado do produto \\(E[XY]\\).", it.ex, it.ey),
			Answer:   fmt.Sprintf("%d", it.prod),
			Explanation: fmt.Sprintf("Para variáveis aleatórias independentes, o valor esperado do produto é o produto de seus valores esperados: \\(E[XY] = E[X]E[Y] = %d \\cdot %d = %d\\).",
				it.ex, it.ey, it.prod),
		}
	}
}

type gaussianFuncGen struct{}

func (g *gaussianFuncGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		type peakItem struct {
			a     int
			mu    int
			denom int
		}
		items := []peakItem{
			{5, 12, 18},
			{8, 25, 32},
			{3, 7, 8},
			{10, 40, 50},
			{4, 15, 18},
			{6, 30, 72},
			{9, 18, 50},
			{7, 22, 32},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("A curva gaussiana é dada por \\(f(x) = %d \\exp\\left(-\\frac{(x - %d)^2}{%d}\\right)\\). Em qual valor de \\(x\\) a função atinge seu pico máximo?", it.a, it.mu, it.denom),
			Answer:   fmt.Sprintf("%d", it.mu),
			Explanation: fmt.Sprintf("Uma função gaussiana atinge seu máximo global no centro de simetria \\(x = \\mu = %d\\).",
				it.mu),
		}
	case 1:
		type heightItem struct {
			a     int
			mu    int
			denom int
		}
		items := []heightItem{
			{24, 10, 18},
			{45, 15, 32},
			{80, 20, 50},
			{15, 8, 8},
			{60, 25, 72},
			{36, 12, 18},
			{50, 30, 98},
			{90, 16, 50},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma função gaussiana em forma de sino é definida como \\(f(x) = %d \\exp\\left(-\\frac{(x - %d)^2}{%d}\\right)\\). Qual é a altura máxima do pico \\(f(%d)\\)?", it.a, it.mu, it.denom, it.mu),
			Answer:   fmt.Sprintf("%d", it.a),
			Explanation: fmt.Sprintf("Avaliando na média, obtemos \\(f(%d) = %d \\exp(0) = %d \\cdot 1 = %d\\).",
				it.mu, it.a, it.a, it.a),
		}
	case 2:
		type convItem struct {
			v1 int
			v2 int
		}
		items := []convItem{
			{12, 13},
			{20, 16},
			{35, 29},
			{48, 52},
			{18, 31},
			{27, 54},
			{60, 84},
			{45, 55},
		}
		it := items[rand.Intn(len(items))]
		sumV := it.v1 + it.v2
		return generator.Problem{
			Question: fmt.Sprintf("Duas variáveis aleatórias gaussianas independentes têm variâncias \\(\\sigma_1^2 = %d\\) e \\(\\sigma_2^2 = %d\\). Sob convolução, qual é a variância de sua soma \\(\\sigma_{\\text{sum}}^2\\)?", it.v1, it.v2),
			Answer:   fmt.Sprintf("%d", sumV),
			Explanation: fmt.Sprintf("A convolução de duas gaussianas independentes resulta em uma gaussiana com variância igual à soma das variâncias: \\(\\sigma_{\\text{sum}}^2 = \\sigma_1^2 + \\sigma_2^2 = %d + %d = %d\\).",
				it.v1, it.v2, sumV),
		}
	case 3:
		type inflItem struct {
			sigma int
		}
		items := []inflItem{
			{3},
			{5},
			{8},
			{12},
			{15},
			{7},
			{9},
			{14},
		}
		it := items[rand.Intn(len(items))]
		dist := 2 * it.sigma
		return generator.Problem{
			Question: fmt.Sprintf("Uma distribuição gaussiana tem desvio padrão \\(\\sigma = %d\\). Qual é a distância entre seus dois pontos de inflexão em \\(x = \\mu - \\sigma\\) e \\(x = \\mu + \\sigma\\)?", it.sigma),
			Answer:   fmt.Sprintf("%d", dist),
			Explanation: fmt.Sprintf("A distância entre os pontos de inflexão é \\((\\mu + \\sigma) - (\\mu - \\sigma) = 2\\sigma = 2 \\cdot %d = %d\\).",
				it.sigma, dist),
		}
	default:
		type denomItem struct {
			mu    int
			d     int
			sigma int
		}
		items := []denomItem{
			{5, 8, 2},
			{10, 18, 3},
			{15, 32, 4},
			{20, 50, 5},
			{25, 72, 6},
			{30, 98, 7},
			{35, 128, 8},
			{40, 200, 10},
		}
		it := items[rand.Intn(len(items))]
		return generator.Problem{
			Question: fmt.Sprintf("Uma curva gaussiana tem a forma \\(f(x) = C \\exp\\left(-\\frac{(x - %d)^2}{%d}\\right)\\), onde o denominador representa \\(2\\sigma^2\\). Determine o desvio padrão \\(\\sigma\\).", it.mu, it.d),
			Answer:   fmt.Sprintf("%d", it.sigma),
			Explanation: fmt.Sprintf("Igualando \\(2\\sigma^2 = %d\\), obtemos \\(\\sigma^2 = %d\\), então \\(\\sigma = \\sqrt{%d} = %d\\).",
				it.d, it.d/2, it.d/2, it.sigma),
		}
	}
}
