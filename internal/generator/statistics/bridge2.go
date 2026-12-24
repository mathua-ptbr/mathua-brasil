package statistics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The remaining descriptive and inferential concepts each have three knowledge
// points that ask for different work: a definition or direct reading, a formula
// applied to given numbers, and an interpretation or a count over examples.
// Every generator reads KPOrdinal so the question matches the section shown.

func statFormat(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

type measurementLevelsGen struct{}

func (g *measurementLevelsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	type item struct {
		id    string
		level int
	}
	pool := []item{
		{"cor dos olhos", 1},
		{"país de nascimento", 1},
		{"número de telefone", 1},
		{"satisfação de ruim a excelente", 2},
		{"nível de escolaridade do fundamental ao doutorado", 2},
		{"posição de chegada em uma corrida", 2},
		{"temperatura em graus Celsius", 3},
		{"ano civil", 3},
		{"pontuação em um teste de QI padronizado", 3},
		{"altura em centímetros", 4},
		{"renda anual em reais", 4},
		{"número de irmãos", 4},
	}
	switch o {
	case 1:
		x := pool[rand.Intn(len(pool))]
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável registra %s. Qual é o nível de mensuração? (digite 1 nominal, 2 ordinal, 3 intervalar, 4 razão)", x.id),
			Answer:      strconv.Itoa(x.level),
			Explanation: fmt.Sprintf("A variável é medida no nível %d da escala nominal-ordinal-intervalar-razão.", x.level),
			Facts:       map[string]string{"kind": "level", "answer": strconv.Itoa(x.level)},
		}
	case 2:
		perm := rand.Perm(len(pool))[:6]
		parts := make([]string, 0, 6)
		levels := make([]string, 0, 6)
		count := 0
		for i, j := range perm {
			parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, pool[j].id))
			levels = append(levels, fmt.Sprintf("%s: nível %d", pool[j].id, pool[j].level))
			if pool[j].level >= 2 {
				count++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas dessas variáveis são medidas no nível ordinal ou superior (ordinal, intervalar ou razão)? %s (digite um número)", strings.Join(parts, " ")),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Exatamente %d das seis variáveis são ordinais, intervalares ou de razão; as demais são nominais. %s.", count, strings.Join(levels, "; ")),
			Facts:       map[string]string{"kind": "at_least_ordinal", "answer": strconv.Itoa(count)},
		}
	default:
		perm := rand.Perm(len(pool))[:6]
		parts := make([]string, 0, 6)
		count := 0
		for i, j := range perm {
			parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, pool[j].id))
			if pool[j].level == 4 {
				count++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas dessas variáveis são medidas no nível de razão? %s (digite um número)", strings.Join(parts, " ")),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Exatamente %d das seis variáveis têm zero verdadeiro e intervalos iguais, o que as torna variáveis de razão.", count),
			Facts:       map[string]string{"kind": "ratio", "answer": strconv.Itoa(count)},
		}
	}
}

type twoSampleTGen struct{}

func (g *twoSampleTGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	pairs := [][2]int{{3, 4}, {6, 8}, {5, 12}, {8, 15}, {9, 12}, {7, 24}}
	switch o {
	case 1:
		n1 := 4 + rand.Intn(17)
		n2 := 4 + rand.Intn(17)
		df := n1 + n2 - 2
		return generator.Problem{
			Question:    fmt.Sprintf("Um teste t para duas amostras usa amostras de tamanho %d e %d. Quais são os graus de liberdade combinados? (digite um número)", n1, n2),
			Answer:      strconv.Itoa(df),
			Explanation: fmt.Sprintf("Graus de liberdade combinados = n1 + n2 - 2 = %d + %d - 2 = %d.", n1, n2, df),
			Facts:       map[string]string{"kind": "df", "answer": strconv.Itoa(df)},
		}
	case 2:
		p := pairs[rand.Intn(len(pairs))]
		n1 := []int{4, 9, 16, 25}[rand.Intn(4)]
		n2 := []int{4, 9, 16, 25}[rand.Intn(4)]
		s1 := p[0] * int(math.Sqrt(float64(n1)))
		s2 := p[1] * int(math.Sqrt(float64(n2)))
		se := math.Sqrt(float64(p[0]*p[0] + p[1]*p[1]))
		return generator.Problem{
			Question:    fmt.Sprintf("Duas amostras independentes têm tamanhos %d e %d e desvios padrão %d e %d. Qual é o erro padrão da diferença entre as médias? (digite um número)", n1, n2, s1, s2),
			Answer:      statFormat(se),
			Explanation: fmt.Sprintf("EP = sqrt(s1^2/n1 + s2^2/n2) = sqrt(%d/%d + %d/%d) = sqrt(%d + %d) = %s.", s1*s1, n1, s2*s2, n2, p[0]*p[0], p[1]*p[1], statFormat(se)),
			Facts:       map[string]string{"kind": "se", "answer": statFormat(se)},
		}
	default:
		p := pairs[rand.Intn(len(pairs))]
		se := math.Sqrt(float64(p[0]*p[0] + p[1]*p[1]))
		k := 1 + rand.Intn(3)
		diff := int(math.Round(se)) * k
		return generator.Problem{
			Question:    fmt.Sprintf("Um teste para duas amostras encontra uma diferença entre as médias de %d e um erro padrão de %s. Qual é a estatística t? (digite um número)", diff, statFormat(se)),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("t = (diferença entre as médias) / EP = %d / %s = %d.", diff, statFormat(se), k),
			Facts:       map[string]string{"kind": "t", "answer": strconv.Itoa(k)},
		}
	}
}

type pairedTGen struct{}

func (g *pairedTGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	type pair struct{ before, after int }
	pairs := make([]pair, 5)
	m := -2 + rand.Intn(7)
	for i := range pairs {
		offset := []int{-2, -1, 0, 1, 2}[i]
		pairs[i] = pair{10 + 3*i + rand.Intn(3), 10 + 3*i + rand.Intn(3) + m + offset}
	}
	diffs := make([]int, len(pairs))
	sum := 0
	for i, p := range pairs {
		diffs[i] = p.after - p.before
		sum += diffs[i]
	}
	mean := float64(sum) / float64(len(diffs))
	switch o {
	case 1:
		parts := make([]string, len(pairs))
		for i, p := range pairs {
			parts[i] = fmt.Sprintf("(%d, %d)", p.before, p.after)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Cinco unidades são medidas antes e depois de um tratamento como %s. Qual é a diferença média depois menos antes? (digite um número)", strings.Join(parts, ", ")),
			Answer:      statFormat(mean),
			Explanation: fmt.Sprintf("As diferenças são %v, cuja média é %s.", diffs, statFormat(mean)),
			Facts:       map[string]string{"kind": "mean_diff", "answer": statFormat(mean)},
		}
	case 2:
		ss := 0.0
		for _, d := range diffs {
			ss += (float64(d) - mean) * (float64(d) - mean)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("As diferenças em um estudo pareado são %v. Qual é a soma dos desvios quadrados em relação à média? (digite um número)", diffs),
			Answer:      statFormat(ss),
			Explanation: fmt.Sprintf("A diferença média é %s. Elevar cada desvio ao quadrado e somar dá %s.", statFormat(mean), statFormat(ss)),
			Facts:       map[string]string{"kind": "ss", "answer": statFormat(ss)},
		}
	default:
		variance := 0.0
		for _, d := range diffs {
			variance += (float64(d) - mean) * (float64(d) - mean)
		}
		variance /= float64(len(diffs) - 1)
		sd := math.Sqrt(variance)
		t := mean / (sd / math.Sqrt(float64(len(diffs))))
		return generator.Problem{
			Question:    fmt.Sprintf("As diferenças em um estudo pareado são %v. Qual é a estatística t pareada? (digite um decimal com duas casas)", diffs),
			Answer:      statFormat(t),
			Explanation: fmt.Sprintf("A diferença média é %s e o desvio padrão é %s, então t = %s / (%s / sqrt(5)) = %s.", statFormat(mean), statFormat(sd), statFormat(mean), statFormat(sd), statFormat(t)),
			Facts:       map[string]string{"kind": "t", "answer": statFormat(t)},
		}
	}
}

type proportionZGen struct{}

func (g *proportionZGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		n := []int{20, 25, 40, 50, 100, 200}[rand.Intn(6)]
		x := 1 + rand.Intn(n-1)
		phat := float64(x) / float64(n)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma amostra de %d tem %d sucessos. Qual é a proporção amostral? (digite um decimal)", n, x),
			Answer:      statFormat(phat),
			Explanation: fmt.Sprintf("A proporção amostral é x / n = %d / %d = %s.", x, n, statFormat(phat)),
			Facts:       map[string]string{"kind": "phat", "answer": statFormat(phat)},
		}
	case 2:
		type seCase struct {
			p  float64
			n  int
			se float64
		}
		cases := []seCase{{0.5, 100, 0.05}, {0.2, 100, 0.04}, {0.8, 100, 0.04}, {0.5, 400, 0.025}, {0.2, 400, 0.02}, {0.5, 900, 1.0 / 60.0}}
		c := cases[rand.Intn(len(cases))]
		return generator.Problem{
			Question:    fmt.Sprintf("Um teste z para uma proporção usa proporção nula %.1f e tamanho de amostra %d. Qual é o erro padrão sob a hipótese nula? (digite um decimal)", c.p, c.n),
			Answer:      statFormat(c.se),
			Explanation: fmt.Sprintf("EP = sqrt(p0(1-p0)/n) = sqrt(%.1f x %.1f / %d) = %s.", c.p, 1-c.p, c.n, statFormat(c.se)),
			Facts:       map[string]string{"kind": "se", "answer": statFormat(c.se)},
		}
	default:
		p0 := []float64{0.2, 0.25, 0.4, 0.5, 0.6, 0.75}[rand.Intn(6)]
		n := []int{100, 200, 400}[rand.Intn(3)]
		se := math.Sqrt(p0 * (1 - p0) / float64(n))
		delta := []float64{0.03, -0.04, 0.05, -0.06}[rand.Intn(4)]
		phat := p0 + delta
		z := (phat - p0) / se
		return generator.Problem{
			Question:    fmt.Sprintf("Um teste tem proporção nula %.2f, tamanho de amostra %d e proporção amostral %.2f. Qual é a estatística z? (digite um decimal com duas casas)", p0, n, phat),
			Answer:      statFormat(z),
			Explanation: fmt.Sprintf("EP = sqrt(%.2f x %.2f / %d) = %s, então z = (%.2f - %.2f) / %s = %s.", p0, 1-p0, n, statFormat(se), phat, p0, statFormat(se), statFormat(z)),
			Facts:       map[string]string{"kind": "z", "answer": statFormat(z)},
		}
	}
}

type residualGen struct{}

func (g *residualGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	m := 1 + rand.Intn(4)
	b := -5 + rand.Intn(11)
	switch o {
	case 1:
		x := 1 + rand.Intn(8)
		pred := m*x + b
		e := -4 + rand.Intn(9)
		obs := pred + e
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta ajustada é y = %dx + %d. Uma observação em x = %d tem y = %d. Qual é o seu resíduo? (digite um número)", m, b, x, obs),
			Answer:      strconv.Itoa(e),
			Explanation: fmt.Sprintf("O valor previsto é %d, então o resíduo é observado menos previsto: %d - %d = %d.", pred, obs, pred, e),
			Facts:       map[string]string{"kind": "residual", "answer": strconv.Itoa(e)},
		}
	case 2:
		xs := rand.Perm(8)[:3]
		es := []int{-3 + rand.Intn(7), -3 + rand.Intn(7), -3 + rand.Intn(7)}
		parts := make([]string, 3)
		sse := 0
		for i, x0 := range xs {
			x := x0 + 1
			pred := m*x + b
			parts[i] = fmt.Sprintf("(%d, %d)", x, pred+es[i])
			sse += es[i] * es[i]
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta ajustada é y = %dx + %d. As observações são %s. Qual é a soma dos quadrados dos resíduos? (digite um número)", m, b, strings.Join(parts, ", ")),
			Answer:      strconv.Itoa(sse),
			Explanation: fmt.Sprintf("Os resíduos são %v. Seus quadrados somam %d.", es, sse),
			Facts:       map[string]string{"kind": "sse", "answer": strconv.Itoa(sse)},
		}
	default:
		xs := rand.Perm(9)[:5]
		es := []int{-3 + rand.Intn(7), -3 + rand.Intn(7), -3 + rand.Intn(7), -3 + rand.Intn(7), -3 + rand.Intn(7)}
		parts := make([]string, 5)
		positive := 0
		for i, x0 := range xs {
			x := x0 + 1
			pred := m*x + b
			parts[i] = fmt.Sprintf("(%d, %d)", x, pred+es[i])
			if es[i] > 0 {
				positive++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta ajustada é y = %dx + %d. As observações são %s. Quantos resíduos são positivos? (digite um número)", m, b, strings.Join(parts, ", ")),
			Answer:      strconv.Itoa(positive),
			Explanation: fmt.Sprintf("Os resíduos são %v, e %d deles são positivos.", es, positive),
			Facts:       map[string]string{"kind": "positive", "answer": strconv.Itoa(positive)},
		}
	}
}

type outlierGen struct{}

func (g *outlierGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	q1 := 5 + rand.Intn(16)
	iqr := 2 * (2 + rand.Intn(7))
	q3 := q1 + iqr
	switch o {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Um conjunto de dados tem primeiro quartil %d e terceiro quartil %d. Qual é o intervalo interquartil? (digite um número)", q1, q3),
			Answer:      strconv.Itoa(iqr),
			Explanation: fmt.Sprintf("IIQ = Q3 - Q1 = %d - %d = %d.", q3, q1, iqr),
			Facts:       map[string]string{"kind": "iqr", "answer": strconv.Itoa(iqr)},
		}
	case 2:
		upper := q3 + 3*iqr/2
		return generator.Problem{
			Question:    fmt.Sprintf("Um conjunto de dados tem primeiro quartil %d e terceiro quartil %d. Qual é o limite superior de 1,5 IIQ? (digite um número)", q1, q3),
			Answer:      strconv.Itoa(upper),
			Explanation: fmt.Sprintf("O IIQ é %d, então o limite superior é %d + 1,5 x %d = %d.", iqr, q3, iqr, upper),
			Facts:       map[string]string{"kind": "upper_fence", "answer": strconv.Itoa(upper)},
		}
	default:
		base := q1 + iqr/2
		vals := []int{q1 - iqr, q1, base, q3, q3 + iqr, q3 + 2*iqr, q3 + 3*iqr}
		rand.Shuffle(len(vals), func(i, j int) { vals[i], vals[j] = vals[j], vals[i] })
		low := q1 - 3*iqr/2
		high := q3 + 3*iqr/2
		count := 0
		for _, v := range vals {
			if v < low || v > high {
				count++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Um conjunto de dados tem primeiro quartil %d, terceiro quartil %d e valores %v. Usando a regra de 1,5 IIQ, quantos valores estão fora dos limites? (digite um número)", q1, q3, vals),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Os limites são %d e %d, e %d valores ficam fora deles.", low, high, count),
			Facts:       map[string]string{"kind": "outliers", "answer": strconv.Itoa(count)},
		}
	}
}

type normalApproxGen struct{}

func (g *normalApproxGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	type approxCase struct {
		n    int
		p    float64
		mean float64
		sd   float64
	}
	cases := []approxCase{{100, 0.5, 50, 5}, {100, 0.2, 20, 4}, {100, 0.8, 80, 4}, {400, 0.5, 200, 10}, {400, 0.2, 80, 8}, {400, 0.8, 320, 8}}
	c := cases[rand.Intn(len(cases))]
	switch o {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma contagem binomial tem %d tentativas e probabilidade de sucesso %.1f. Qual é a sua média? (insira um número)", c.n, c.p),
			Answer:      statFormat(c.mean),
			Explanation: fmt.Sprintf("Média = np = %d x %.1f = %s.", c.n, c.p, statFormat(c.mean)),
			Facts:       map[string]string{"kind": "mean", "answer": statFormat(c.mean)},
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma contagem binomial tem %d tentativas e probabilidade de sucesso %.1f. Qual é o seu desvio padrão? (insira um número)", c.n, c.p),
			Answer:      statFormat(c.sd),
			Explanation: fmt.Sprintf("Variância = np(1-p) = %d x %.1f x %.1f = %s, então o desvio padrão é %s.", c.n, c.p, 1-c.p, statFormat(c.sd*c.sd), statFormat(c.sd)),
			Facts:       map[string]string{"kind": "sd", "answer": statFormat(c.sd)},
		}
	default:
		k := int(c.mean) + rand.Intn(3) - 1
		z := (float64(k) + 0.5 - c.mean) / c.sd
		return generator.Problem{
			Question:    fmt.Sprintf("Uma contagem binomial tem %d tentativas e probabilidade de sucesso %.1f. Usando a correção de continuidade, qual valor z aproxima P(X <= %d)? (insira um decimal com duas casas)", c.n, c.p, k),
			Answer:      statFormat(z),
			Explanation: fmt.Sprintf("z = (k + 0.5 - np) / sd = (%d + 0.5 - %s) / %s = %s.", k, statFormat(c.mean), statFormat(c.sd), statFormat(z)),
			Facts:       map[string]string{"kind": "z", "answer": statFormat(z)},
		}
	}
}

type empiricalRuleGen struct{}

func (g *empiricalRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		type ruleCase struct {
			k    int
			pct  float64
			word string
		}
		cases := []ruleCase{{1, 68, "inside"}, {2, 95, "inside"}, {3, 99.7, "inside"}, {1, 32, "outside"}, {2, 5, "outside"}, {3, 0.3, "outside"}}
		c := cases[rand.Intn(len(cases))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para uma distribuição normal, qual porcentagem das observações fica %s %d desvio(s) padrão da média? (insira um número)", c.word, c.k),
			Answer:      statFormat(c.pct),
			Explanation: fmt.Sprintf("A regra empírica dá %s por cento %s %d desvio(s) padrão da média.", statFormat(c.pct), c.word, c.k),
			Facts:       map[string]string{"kind": "percent", "answer": statFormat(c.pct)},
		}
	case 2:
		mean := 40 + rand.Intn(41)
		sd := 2 + rand.Intn(9)
		k := 1 + rand.Intn(3)
		lower := mean - k*sd
		upper := mean + k*sd
		if rand.Intn(2) == 0 {
			return generator.Problem{
				Question:    fmt.Sprintf("Uma distribuição normal tem média %d e desvio padrão %d. Qual é o extremo inferior do intervalo dentro de %d desvio(s) padrão da média? (insira um número)", mean, sd, k),
				Answer:      strconv.Itoa(lower),
				Explanation: fmt.Sprintf("O extremo inferior é média - %d x sd = %d - %d = %d.", k, mean, k*sd, lower),
				Facts:       map[string]string{"kind": "lower", "answer": strconv.Itoa(lower)},
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Uma distribuição normal tem média %d e desvio padrão %d. Qual é o extremo superior do intervalo dentro de %d desvio(s) padrão da média? (insira um número)", mean, sd, k),
			Answer:      strconv.Itoa(upper),
			Explanation: fmt.Sprintf("O extremo superior é média + %d x sd = %d + %d = %d.", k, mean, k*sd, upper),
			Facts:       map[string]string{"kind": "upper", "answer": strconv.Itoa(upper)},
		}
	default:
		n := 1000 * (1 + rand.Intn(3))
		k := 1 + rand.Intn(3)
		inside := true
		if rand.Intn(2) == 0 {
			inside = false
		}
		pct := 68.0
		if k == 2 {
			pct = 95.0
		} else if k == 3 {
			pct = 99.7
		}
		if !inside {
			pct = 100 - pct
		}
		count := int(math.Round(float64(n) * pct / 100))
		word := "inside"
		if !inside {
			word = "outside"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Uma amostra normal tem %d observações. Aproximadamente quantas ficam %s %d desvio(s) padrão da média? (insira um número)", n, word, k),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Aproximadamente %s por cento de %d é %d observações.", statFormat(pct), n, count),
			Facts:       map[string]string{"kind": "count", "answer": strconv.Itoa(count)},
		}
	}
}

type skewGen struct{}

func (g *skewGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	type item struct {
		text string
		skew int
	}
	pool := []item{
		{"Preços de casas, onde algumas mansões estão muito acima das demais.", 1},
		{"Rendas anuais, onde alguns assalariados ganham muito mais que a maioria.", 1},
		{"Tempos de espera, onde a maioria das esperas é curta e algumas são muito longas.", 1},
		{"Notas de provas com um teto rígido, onde a maioria dos alunos tira notas próximas do máximo.", -1},
		{"Idades de aposentadoria, onde a maioria se aposenta perto da mesma idade e alguns se aposentam muito cedo.", -1},
		{"Tamanhos de sapatos em uma amostra mista de adultos, agrupados em torno de um tamanho central.", 0},
		{"Alturas em uma grande amostra de adultos, com caudas semelhantes nos dois lados.", 0},
		{"Vendas diárias, onde a maioria dos dias é modesta e alguns dias de promoção são enormes.", 1},
	}
	switch o {
	case 1:
		x := pool[rand.Intn(len(pool))]
		return generator.Problem{
			Question:    fmt.Sprintf("%s Em qual direção está a assimetria? (insira 1 para assimetria à direita, -1 para assimetria à esquerda, ou 0 para simétrica)", x.text),
			Answer:      strconv.Itoa(x.skew),
			Explanation: fmt.Sprintf("A cauda mais longa aponta para %s, então o valor da assimetria é %d.", map[int]string{1: "a direita", -1: "a esquerda", 0: "nenhuma direção"}[x.skew], x.skew),
			Facts:       map[string]string{"kind": "direction", "answer": strconv.Itoa(x.skew)},
		}
	case 2:
		x := pool[rand.Intn(len(pool))]
		answer := x.skew
		return generator.Problem{
			Question:    fmt.Sprintf("%s Qual é maior: a média ou a mediana? (insira 1 para a média, -1 para a mediana, ou 0 se forem aproximadamente iguais)", x.text),
			Answer:      strconv.Itoa(answer),
			Explanation: fmt.Sprintf("Uma distribuição %s puxa a média em direção à sua cauda mais longa, então a resposta é %d.", map[int]string{1: "assimétrica à direita", -1: "assimétrica à esquerda", 0: "symmetric"}[x.skew], answer),
			Facts:       map[string]string{"kind": "mean_vs_median", "answer": strconv.Itoa(answer)},
		}
	default:
		perm := rand.Perm(len(pool))[:6]
		parts := make([]string, 6)
		count := 0
		for i, j := range perm {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, pool[j].text)
			if pool[j].skew == 1 {
				count++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantas dessas distribuições são assimétricas à direita? %s (insira um número)", strings.Join(parts, " ")),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Exatamente %d das seis descrições têm uma cauda direita mais longa.", count),
			Facts:       map[string]string{"kind": "count_right", "answer": strconv.Itoa(count)},
		}
	}
}

type regressionSlopeGen struct{}

func (g *regressionSlopeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	type seCase struct{ s, sxx, se int }
	cases := []seCase{{2, 4, 1}, {3, 9, 1}, {4, 16, 1}, {6, 4, 3}, {10, 25, 2}, {12, 36, 2}, {8, 16, 2}, {15, 9, 5}}
	c := cases[rand.Intn(len(cases))]
	switch o {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma regressão tem desvio padrão residual %d e soma dos desvios quadrados de x %d. Qual é o erro padrão da inclinação? (insira um número)", c.s, c.sxx),
			Answer:      strconv.Itoa(c.se),
			Explanation: fmt.Sprintf("EP(b1) = s / sqrt(Sxx) = %d / sqrt(%d) = %d.", c.s, c.sxx, c.se),
			Facts:       map[string]string{"kind": "se", "answer": strconv.Itoa(c.se)},
		}
	case 2:
		k := 1 + rand.Intn(3)
		b1 := k * c.se
		return generator.Problem{
			Question:    fmt.Sprintf("A inclinação de uma regressão é %d e seu erro padrão é %d. Qual é a estatística t para testar inclinação zero? (insira um número)", b1, c.se),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("t = b1 / EP(b1) = %d / %d = %d.", b1, c.se, k),
			Facts:       map[string]string{"kind": "t", "answer": strconv.Itoa(k)},
		}
	default:
		n := 5 + rand.Intn(26)
		df := n - 2
		return generator.Problem{
			Question:    fmt.Sprintf("Uma regressão linear simples usa %d observações. Quantos graus de liberdade tem o teste da inclinação? (insira um número)", n),
			Answer:      strconv.Itoa(df),
			Explanation: fmt.Sprintf("Uma regressão simples gasta um grau de liberdade no intercepto e um na inclinação, deixando n - 2 = %d - 2 = %d.", n, df),
			Facts:       map[string]string{"kind": "df", "answer": strconv.Itoa(df)},
		}
	}
}
