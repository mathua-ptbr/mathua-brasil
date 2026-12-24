package statistics

// Wave 7 statistics: data summaries, counting rules, further distributions,
// exact tests and regression diagnostics. Every answer is an integer and every
// operand is published in Facts so wave7_test.go can recompute it.

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave7(reg *generator.Registry) {
	kinds := map[string]string{
		"stat.data.two_way_table":        "two_way_table",
		"stat.data.stem_leaf":            "stem_leaf",
		"stat.data.cumulative_frequency": "cumulative_frequency",
		"stat.data.percentile":           "percentile",
		"stat.data.trimmed_mean":         "trimmed_mean",
		"stat.data.midrange":             "midrange",
		"stat.prob.union":                "union",
		"stat.prob.tree":                 "tree",
		"stat.prob.total_probability":    "total_probability",
		"stat.prob.permutations":         "permutations",
		"stat.prob.combinations":         "combinations",
		"stat.prob.odds":                 "odds",
		"stat.dist.weibull":              "weibull",
		"stat.dist.cauchy":               "cauchy",
		"stat.dist.triangular":           "triangular",
		"stat.dist.pareto":               "pareto",
		"stat.infer.fisher_exact":        "fisher_exact",
		"stat.infer.mcnemar":             "mcnemar",
		"stat.infer.sign_test":           "sign_test",
		"stat.reg.cooks_distance":        "cooks_distance",
		"stat.reg.polynomial":            "polynomial",
		"stat.reg.ridge":                 "ridge",
	}
	for id, kind := range kinds {
		reg.Register(id, &w7StatGen{kind: kind})
	}
}

type w7StatGen struct{ kind string }

func (g *w7StatGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "two_way_table":
		return w7TwoWayTable(kp)
	case "stem_leaf":
		return w7StemLeaf(kp)
	case "cumulative_frequency":
		return w7CumulativeFrequency(kp)
	case "percentile":
		return w7Percentile(kp)
	case "trimmed_mean":
		return w7TrimmedMean(kp)
	case "midrange":
		return w7Midrange(kp)
	case "union":
		return w7Union(kp)
	case "tree":
		return w7Tree(kp)
	case "total_probability":
		return w7TotalProbability(kp)
	case "permutations":
		return w7Permutations(kp)
	case "combinations":
		return w7Combinations(kp)
	case "odds":
		return w7Odds(kp)
	case "weibull":
		return w7Weibull(kp)
	case "cauchy":
		return w7Cauchy(kp)
	case "triangular":
		return w7Triangular(kp)
	case "pareto":
		return w7Pareto(kp)
	case "fisher_exact":
		return w7FisherExact(kp)
	case "mcnemar":
		return w7McNemar(kp)
	case "sign_test":
		return w7SignTest(kp)
	case "cooks_distance":
		return w7CooksDistance(kp)
	case "polynomial":
		return w7Polynomial(kp)
	case "ridge":
		return w7Ridge(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7S(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w7I(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w7R(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w7Join(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func w7TwoWayTable(kp int) generator.Problem {
	a, b := w7R(5, 20), w7R(5, 20)
	c, d := w7R(5, 20), w7R(5, 20)
	row1, row2 := a+b, c+d
	col1, col2 := a+c, b+d
	total := row1 + row2
	f := map[string]string{}
	for k, v := range map[string]int{"a": a, "b": b, "c": c, "d": d, "row1": row1, "row2": row2, "col1": col1, "col2": col2, "total": total} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma tabela de dupla entrada tem a=%d e b=%d na primeira linha, e c=%d e d=%d na segunda linha. Qual é o total da primeira linha? (insira um número)", a, b, c, d), strconv.Itoa(row1),
			fmt.Sprintf("O total da primeira linha é a+b = %d+%d = %d.", a, b, row1), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma tabela de dupla entrada tem a=%d e b=%d na primeira linha, e c=%d e d=%d na segunda linha. Qual é o total da segunda coluna? (insira um número)", a, b, c, d), strconv.Itoa(col2),
			fmt.Sprintf("O total da segunda coluna é b+d = %d+%d = %d.", b, d, col2), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma tabela de dupla entrada tem a=%d e b=%d na primeira linha, e c=%d e d=%d na segunda linha. Qual é o total geral? (insira um número)", a, b, c, d), strconv.Itoa(total),
			fmt.Sprintf("O total geral é a soma das quatro células: %d+%d+%d+%d = %d.", a, b, c, d, total), f)
	}
}

func w7StemLeaf(kp int) generator.Problem {
	n := w7R(10, 20)
	vals := make([]int, n)
	for i := range vals {
		vals[i] = w7R(10, 99)
	}
	sort.Ints(vals)
	parts := []string{}
	for _, v := range vals {
		parts = append(parts, fmt.Sprintf("%d|%d", v/10, v%10))
	}
	f := map[string]string{"values": w7Join(vals), "stems": strings.Join(parts, " ")}
	w7I(f, "n", n)
	w7I(f, "min", vals[0])
	w7I(f, "max", vals[n-1])
	median := vals[n/2]
	w7I(f, "median", median)
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Um diagrama de ramo e folha contém os valores %s. Quantos valores há? (insira um número)", w7Join(vals)), strconv.Itoa(n),
			fmt.Sprintf("Conte as folhas em todos os ramos: há %d valores.", n), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Um diagrama de ramo e folha contém os valores %s. Qual é a amplitude? (insira um número)", w7Join(vals)), strconv.Itoa(vals[n-1]-vals[0]),
			fmt.Sprintf("A amplitude é o máximo menos o mínimo: %d-%d = %d.", vals[n-1], vals[0], vals[n-1]-vals[0]), f)
	default:
		return w7S(kp, fmt.Sprintf("Um diagrama de ramo e folha contém os valores %s. Qual é a mediana? (insira um número)", w7Join(vals)), strconv.Itoa(median),
			fmt.Sprintf("Com %d valores ordenados, a mediana é o valor na posição %d, que é %d.", n, n/2+1, median), f)
	}
}

func w7CumulativeFrequency(kp int) generator.Problem {
	k := w7R(4, 5)
	freq := make([]int, k)
	for i := range freq {
		freq[i] = w7R(2, 12)
	}
	cum := make([]int, k)
	run := 0
	for i, v := range freq {
		run += v
		cum[i] = run
	}
	pick := w7R(1, k-1)
	f := map[string]string{"frequencies": w7Join(freq), "cumulative": w7Join(cum)}
	for i, v := range freq {
		w7I(f, fmt.Sprintf("f%d", i+1), v)
	}
	for i, v := range cum {
		w7I(f, fmt.Sprintf("c%d", i+1), v)
	}
	w7I(f, "classes", k)
	w7I(f, "pick", pick)
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("As frequências das classes são %s. Qual é a frequência acumulada após as primeiras %d classes? (insira um número)", w7Join(freq), pick), strconv.Itoa(cum[pick-1]),
			fmt.Sprintf("Some as primeiras %d frequências: o total acumulado é %d.", pick, cum[pick-1]), f)
	case 2:
		return w7S(kp, fmt.Sprintf("As frequências das classes são %s. Qual é a frequência total? (insira um número)", w7Join(freq)), strconv.Itoa(run),
			fmt.Sprintf("O total é a soma de todas as frequências das classes, que é %d.", run), f)
	default:
		before := 0
		if pick > 1 {
			before = cum[pick-2]
		}
		return w7S(kp, fmt.Sprintf("As frequências acumuladas após as classes 1 a %d são %s. Qual é a frequência apenas da classe %d? (insira um número)", k, w7Join(cum), pick), strconv.Itoa(freq[pick-1]),
			fmt.Sprintf("Subtraia o total acumulado anterior: %d-%d = %d.", cum[pick-1], before, freq[pick-1]), f)
	}
}

func w7Percentile(kp int) generator.Problem {
	n := w7R(10, 20)
	vals := make([]int, n)
	for i := range vals {
		vals[i] = w7R(10, 99)
	}
	sort.Ints(vals)
	ps := []int{10, 25, 50, 75, 90}
	p := ps[rand.Intn(len(ps))]
	idx := (p*n + 99) / 100
	if idx < 1 {
		idx = 1
	}
	if idx > n {
		idx = n
	}
	value := vals[idx-1]
	f := map[string]string{"values": w7Join(vals)}
	w7I(f, "n", n)
	w7I(f, "p", p)
	w7I(f, "rank", idx)
	w7I(f, "value", value)
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados ordenado tem %d valores. Usando o método da posição mais próxima, qual é a posição do %dº percentil? (insira um número)", n, p), strconv.Itoa(idx),
			fmt.Sprintf("A posição pelo método da posição mais próxima é ceil(%d/100 * %d) = %d.", p, n, idx), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados ordenado tem %d valores: %s. Usando o método da posição mais próxima, qual é o %dº percentil? (insira um número)", n, w7Join(vals), p), strconv.Itoa(value),
			fmt.Sprintf("A posição é %d, então o %dº percentil é %d.", idx, p, value), f)
	default:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados ordenado tem %d valores: %s. Usando o método da posição mais próxima, quantos valores estão abaixo do %dº percentil? (insira um número)", n, w7Join(vals), p), strconv.Itoa(idx-1),
			fmt.Sprintf("O percentil está na posição %d, então %d valores estão abaixo dele.", idx, idx-1), f)
	}
}

func w7TrimmedMean(kp int) generator.Problem {
	base := w7R(5, 40)
	vals := make([]int, 9)
	for i := range vals {
		vals[i] = base + 2*i
	}
	sumRetained := 5*base + 40
	sumRemoved := 4*base + 32
	mean := base + 8
	f := map[string]string{"values": w7Join(vals)}
	for k, v := range map[string]int{"base": base, "sum_retained": sumRetained, "sum_removed": sumRemoved, "mean": mean} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Os valores são %s. Remova os dois menores e os dois maiores. Qual é a soma dos cinco valores restantes? (insira um número)", w7Join(vals)), strconv.Itoa(sumRetained),
			fmt.Sprintf("Os cinco valores do meio somam %d.", sumRetained), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Os valores são %s. Remova os dois menores e os dois maiores. Qual é a soma dos quatro valores removidos? (insira um número)", w7Join(vals)), strconv.Itoa(sumRemoved),
			fmt.Sprintf("Os dois menores mais os dois maiores somam %d.", sumRemoved), f)
	default:
		return w7S(kp, fmt.Sprintf("Os valores são %s. Remova os dois menores e os dois maiores. Qual é a média dos valores restantes? (insira um número)", w7Join(vals)), strconv.Itoa(mean),
			fmt.Sprintf("Os cinco valores restantes somam %d, então sua média é %d.", sumRetained, mean), f)
	}
}

func w7Midrange(kp int) generator.Problem {
	min := w7R(10, 60)
	max := min + 2*w7R(1, 20)
	mid := (min + max) / 2
	f := map[string]string{}
	for k, v := range map[string]int{"min": min, "max": max, "midrange": mid, "range": max - min} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados tem mínimo %d e máximo %d. Qual é o ponto médio do intervalo? (insira um número)", min, max), strconv.Itoa(mid),
			fmt.Sprintf("O ponto médio do intervalo é (%d+%d)/2 = %d.", min, max, mid), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados tem mínimo %d e ponto médio do intervalo %d. Qual é o seu máximo? (insira um número)", min, mid), strconv.Itoa(max),
			fmt.Sprintf("O máximo é 2*%d-%d = %d.", mid, min, max), f)
	default:
		return w7S(kp, fmt.Sprintf("Um conjunto de dados tem mínimo %d e máximo %d. Qual é a sua amplitude? (insira um número)", min, max), strconv.Itoa(max-min),
			fmt.Sprintf("A amplitude é %d-%d = %d.", max, min, max-min), f)
	}
}

func w7Union(kp int) generator.Problem {
	pa := w7R(20, 60)
	pb := w7R(20, 60)
	inter := w7R(5, minInt(pa, pb)-5)
	union := pa + pb - inter
	f := map[string]string{}
	for k, v := range map[string]int{"pa": pa, "pb": pb, "intersection": inter, "union": union} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("P(A)=%d%% e P(B)=%d%%, com P(A e B)=%d%%. Qual é P(A ou B), em porcentagem? (insira um número)", pa, pb, inter), strconv.Itoa(union),
			fmt.Sprintf("A regra da adição dá %d+%d-%d = %d por cento.", pa, pb, inter, union), f)
	case 2:
		return w7S(kp, fmt.Sprintf("P(A)=%d%%, P(B)=%d%% e P(A ou B)=%d%%. Qual é P(A e B), em porcentagem? (insira um número)", pa, pb, union), strconv.Itoa(inter),
			fmt.Sprintf("Reorganize a regra da adição: %d+%d-%d = %d por cento.", pa, pb, union, inter), f)
	default:
		return w7S(kp, fmt.Sprintf("P(A)=%d%%, P(A e B)=%d%% e P(A ou B)=%d%%. Qual é P(B), em porcentagem? (insira um número)", pa, inter, union), strconv.Itoa(pb),
			fmt.Sprintf("Reorganize a regra da adição: %d-%d+%d = %d por cento.", union, pa, inter, pb), f)
	}
}

func w7Tree(kp int) generator.Problem {
	p := w7R(2, 9) * 10
	q := w7R(2, 9) * 10
	r := w7R(2, 9) * 10
	s := w7R(2, 9) * 10
	path1 := p * q / 100
	path2 := r * s / 100
	total := path1 + path2
	complement := 100 - path1
	f := map[string]string{}
	for k, v := range map[string]int{"p": p, "q": q, "r": r, "s": s, "path1": path1, "path2": path2, "total": total, "complement": complement} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Um experimento de dois estágios segue um primeiro ramo com probabilidade %d%% e depois um segundo ramo com probabilidade %d%%. Qual é a probabilidade desse caminho, em porcentagem? (insira um número)", p, q), strconv.Itoa(path1),
			fmt.Sprintf("Multiplique ao longo do caminho: %d/100 * %d/100 = %d/100, ou %d por cento.", p, q, path1, path1), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma árvore tem um caminho com probabilidades %d%% e %d%%, e um segundo caminho com probabilidades %d%% e %d%%. Qual é a probabilidade combinada dos dois caminhos, em porcentagem? (insira um número)", p, q, r, s), strconv.Itoa(total),
			fmt.Sprintf("Os caminhos contribuem com %d e %d por cento, então juntos contribuem com %d por cento.", path1, path2, total), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma árvore tem um caminho com probabilidades %d%% e %d%%. Qual é a probabilidade de não seguir esse caminho, em porcentagem? (insira um número)", p, q), strconv.Itoa(complement),
			fmt.Sprintf("O caminho tem probabilidade %d por cento, então seu complemento é %d por cento.", path1, complement), f)
	}
}

func w7TotalProbability(kp int) generator.Problem {
	p1 := w7R(1, 4) * 10
	p2 := w7R(1, 4) * 10
	p3 := w7R(1, 4) * 10
	q := w7R(2, 8) * 10
	sum := p1 + p2 + p3
	if sum > 100 {
		p3 = 100 - p1 - p2
		if p3 <= 0 {
			p1, p2, p3 = 20, 30, 50
		}
		sum = p1 + p2 + p3
	}
	if sum != 100 {
		p3 = 100 - p1 - p2
	}
	contrib1 := p1 * q / 100
	f := map[string]string{}
	for k, v := range map[string]int{"p1": p1, "p2": p2, "p3": p3, "q": q, "contribution1": contrib1} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma partição tem probabilidades %d%%, %d%% e %d%%. Dentro de cada parte, o evento tem probabilidade condicional %d%%. Qual é a probabilidade total do evento, em porcentagem? (insira um número)", p1, p2, p3, q), strconv.Itoa(q),
			fmt.Sprintf("Cada parte contribui com p_i*q/100, e as partes somam 100 por cento, então o total é %d por cento.", q), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma partição tem probabilidades %d%%, %d%% e %d%%. Dentro da primeira parte, o evento tem probabilidade condicional %d%%. Qual é a contribuição dessa parte para a probabilidade total, em porcentagem? (digite um número)", p1, p2, p3, q), strconv.Itoa(contrib1),
			fmt.Sprintf("A primeira parte contribui com %d/100 * %d = %d por cento.", p1, q, contrib1), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma partição tem três partes. A primeira é %d%% e a segunda é %d%%. Qual é a terceira parte, em porcentagem? (digite um número)", p1, p2), strconv.Itoa(p3),
			fmt.Sprintf("Uma partição soma 100 por cento, então a terceira parte é 100-%d-%d = %d por cento.", p1, p2, p3), f)
	}
}

func w7Permutations(kp int) generator.Problem {
	n := w7R(5, 12)
	f := map[string]string{}
	w7I(f, "n", n)
	switch kp {
	case 1:
		v := n * (n - 1)
		w7I(f, "r", 2)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantos arranjos ordenados de 2 itens podem ser escolhidos entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("P(%d,2) = %d*%d = %d.", n, n, n-1, v), f)
	case 2:
		v := n * (n - 1) * (n - 2)
		w7I(f, "r", 3)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantos arranjos ordenados de 3 itens podem ser escolhidos entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("P(%d,3) = %d*%d*%d = %d.", n, n, n-1, n-2, v), f)
	default:
		v := n * (n - 1) * (n - 2) * (n - 3)
		w7I(f, "r", 4)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantos arranjos ordenados de 4 itens podem ser escolhidos entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("P(%d,4) = %d*%d*%d*%d = %d.", n, n, n-1, n-2, n-3, v), f)
	}
}

func w7Combinations(kp int) generator.Problem {
	n := w7R(6, 15)
	f := map[string]string{}
	w7I(f, "n", n)
	switch kp {
	case 1:
		v := n * (n - 1) / 2
		w7I(f, "r", 2)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantas seleções não ordenadas de 2 itens podem ser feitas entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("C(%d,2) = %d*%d/2 = %d.", n, n, n-1, v), f)
	case 2:
		v := n * (n - 1) * (n - 2) / 6
		w7I(f, "r", 3)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantas seleções não ordenadas de 3 itens podem ser feitas entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("C(%d,3) = %d*%d*%d/6 = %d.", n, n, n-1, n-2, v), f)
	default:
		v := n * (n - 1) * (n - 2) * (n - 3) / 24
		w7I(f, "r", 4)
		w7I(f, "value", v)
		return w7S(kp, fmt.Sprintf("Quantas seleções não ordenadas de 4 itens podem ser feitas entre %d itens distintos? (digite um número)", n), strconv.Itoa(v),
			fmt.Sprintf("C(%d,4) = %d*%d*%d*%d/24 = %d.", n, n, n-1, n-2, n-3, v), f)
	}
}

func w7Odds(kp int) generator.Problem {
	pairs := [][2]int{{1, 3}, {2, 3}, {1, 4}, {3, 7}, {2, 8}, {4, 6}, {1, 9}, {5, 5}, {3, 2}, {7, 3}, {9, 1}, {2, 2}, {3, 3}, {1, 1}, {4, 1}, {6, 4}}
	pair := pairs[rand.Intn(len(pairs))]
	a, b := pair[0], pair[1]
	prob := a * 100 / (a + b)
	against := b * 100 / (a + b)
	f := map[string]string{}
	for k, v := range map[string]int{"favourable": a, "unfavourable": b, "probability": prob, "against": against} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("As chances a favor de um evento são de %d para %d. Qual é a sua probabilidade, em porcentagem? (digite um número)", a, b), strconv.Itoa(prob),
			fmt.Sprintf("A probabilidade é %d/(%d+%d) = %d por cento.", a, a, b, prob), f)
	case 2:
		return w7S(kp, fmt.Sprintf("As chances a favor de um evento são de %d para %d. Qual é a probabilidade contra ele, em porcentagem? (digite um número)", a, b), strconv.Itoa(against),
			fmt.Sprintf("A probabilidade contra é o complemento, %d por cento.", against), f)
	default:
		return w7S(kp, fmt.Sprintf("Um evento tem probabilidade %d%% e %d resultados favoráveis. Quantos resultados desfavoráveis existem? (digite um número)", prob, a), strconv.Itoa(b),
			fmt.Sprintf("As chances são de %d para b com %d/(%d+b) = %d por cento, então b = %d.", a, a, a, prob, b), f)
	}
}

func w7Weibull(kp int) generator.Problem {
	k := w7R(2, 6)
	ratio := w7R(2, 8)
	value := 1
	for i := 0; i < k; i++ {
		value *= ratio
	}
	f := map[string]string{}
	for key, v := range map[string]int{"k": k, "ratio": ratio, "value": value} {
		w7I(f, key, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Em um modelo de Weibull (t/lambda)=%d e a forma é k=%d. Quanto é (t/lambda)^k? (digite um número)", ratio, k), strconv.Itoa(value),
			fmt.Sprintf("Eleve a razão à forma: %d^%d = %d.", ratio, k, value), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Em um modelo de Weibull (t/lambda)=%d e (t/lambda)^k=%d. Qual é a forma k? (digite um número)", ratio, value), strconv.Itoa(k),
			fmt.Sprintf("A razão %d elevada a k dá %d, então k = %d.", ratio, value, k), f)
	default:
		return w7S(kp, fmt.Sprintf("Em um modelo de Weibull a forma é k=%d e (t/lambda)^k=%d. Quanto é t/lambda? (digite um número)", k, value), strconv.Itoa(ratio),
			fmt.Sprintf("Tome a raiz k-ésima: %d^(1/%d) = %d.", value, k, ratio), f)
	}
}

func w7Cauchy(kp int) generator.Problem {
	location := w7R(0, 20)
	scale := w7R(1, 10)
	iqr := 2 * scale
	f := map[string]string{}
	for k, v := range map[string]int{"location": location, "scale": scale, "iqr": iqr, "q1": location - scale, "q3": location + scale, "sum_quartiles": 2 * location} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Cauchy tem escala %d. Qual é o seu intervalo interquartil? (digite um número)", scale), strconv.Itoa(iqr),
			fmt.Sprintf("Para uma distribuição de Cauchy o intervalo interquartil é 2*escala = 2*%d = %d.", scale, iqr), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Cauchy tem intervalo interquartil %d. Qual é a sua escala? (digite um número)", iqr), strconv.Itoa(scale),
			fmt.Sprintf("A escala é metade do intervalo interquartil: %d/2 = %d.", iqr, scale), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Cauchy tem locação %d e escala %d. Qual é a soma dos seus dois quartis? (digite um número)", location, scale), strconv.Itoa(2*location),
			fmt.Sprintf("Os quartis são %d e %d, cuja soma é %d.", location-scale, location+scale, 2*location), f)
	}
}

func w7Triangular(kp int) generator.Problem {
	a := w7R(1, 10)
	b := a + w7R(2, 12)
	delta := 1
	for i := 0; i < 12; i++ {
		d := w7R(1, 12)
		if (a+b+d)%3 == 0 {
			delta = d
			break
		}
	}
	c := b + delta
	mean := (a + b + c) / 3
	f := map[string]string{}
	for k, v := range map[string]int{"a": a, "b": b, "c": c, "mean": mean, "range": c - a, "mode": c} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma distribuição triangular tem mínimo %d, máximo %d e moda %d. Qual é a sua média? (digite um número)", a, c, c), strconv.Itoa(mean),
			fmt.Sprintf("A média é (a+b+c)/3 = (%d+%d+%d)/3 = %d.", a, b, c, mean), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma distribuição triangular tem mínimo %d e máximo %d. Qual é a largura do seu suporte? (digite um número)", a, c), strconv.Itoa(c-a),
			fmt.Sprintf("A largura do suporte é %d-%d = %d.", c, a, c-a), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma distribuição triangular tem mínimo %d, máximo %d e média %d. Qual é a sua moda? (digite um número)", a, c, mean), strconv.Itoa(c),
			fmt.Sprintf("A moda dessa distribuição triangular é o pico em %d.", c), f)
	}
}

func w7Pareto(kp int) generator.Problem {
	alpha := w7R(2, 6)
	var xm int
	switch alpha {
	case 2:
		xm = w7R(2, 20)
	case 3:
		xm = 2 * w7R(2, 15)
	case 4:
		xm = 3 * w7R(2, 10)
	case 5:
		xm = 4 * w7R(2, 10)
	default:
		xm = 5 * w7R(2, 10)
	}
	mean := alpha * xm / (alpha - 1)
	f := map[string]string{}
	for k, v := range map[string]int{"alpha": alpha, "xm": xm, "mean": mean} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Pareto tem forma alpha=%d e mínimo x_m=%d. Qual é a sua média? (digite um número)", alpha, xm), strconv.Itoa(mean),
			fmt.Sprintf("A média é alpha*x_m/(alpha-1) = %d*%d/%d = %d.", alpha, xm, alpha-1, mean), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Pareto tem forma alpha=%d e média %d. Qual é o seu mínimo x_m? (digite um número)", alpha, mean), strconv.Itoa(xm),
			fmt.Sprintf("Reorganize a média: x_m = média*(alpha-1)/alpha = %d*%d/%d = %d.", mean, alpha-1, alpha, xm), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma distribuição de Pareto tem mínimo x_m=%d e média %d. Qual é a sua forma alpha? (digite um número)", xm, mean), strconv.Itoa(alpha),
			fmt.Sprintf("Com média %d e mínimo %d, a razão é %d/2, o que dá alpha = %d.", mean, xm, mean/xm, alpha), f)
	}
}

func w7FisherExact(kp int) generator.Problem {
	row1 := w7R(8, 20)
	row2 := w7R(8, 20)
	total := row1 + row2
	col1 := w7R(8, total-8)
	col2 := total - col1
	maxA := minInt(row1, col1)
	minA := row1 - col2
	if minA < 0 {
		minA = 0
	}
	f := map[string]string{}
	for k, v := range map[string]int{"row1": row1, "row2": row2, "col1": col1, "col2": col2, "total": total, "max_a": maxA, "min_a": minA} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma tabela 2x2 tem total da primeira linha %d, total da segunda linha %d, total da primeira coluna %d e total da segunda coluna %d. No teste exato de Fisher, qual é o maior valor possível da célula superior esquerda? (digite um número)", row1, row2, col1, col2), strconv.Itoa(maxA),
			fmt.Sprintf("A célula superior esquerda não pode exceder nem o total de sua linha nem o total de sua coluna, então seu máximo é min(%d,%d) = %d.", row1, col1, maxA), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma tabela 2x2 tem total da primeira linha %d, total da segunda linha %d, total da primeira coluna %d e total da segunda coluna %d. No teste exato de Fisher, qual é o menor valor possível da célula superior esquerda? (digite um número)", row1, row2, col1, col2), strconv.Itoa(minA),
			fmt.Sprintf("A célula superior esquerda deve ser pelo menos linha1-coluna2 = %d-%d = %d.", row1, col2, minA), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma tabela 2x2 tem total da primeira linha %d, total da segunda linha %d, total da primeira coluna %d e total da segunda coluna %d. Qual é o total geral? (digite um número)", row1, row2, col1, col2), strconv.Itoa(total),
			fmt.Sprintf("O total geral é a soma dos totais das linhas: %d+%d = %d, que coincide com os totais das colunas.", row1, row2, total), f)
	}
}

func w7McNemar(kp int) generator.Problem {
	s := w7R(3, 7)
	t := w7R(0, 3)
	d := t * s
	if (s*s+d)%2 != 0 {
		d += s
	}
	b := (s*s + d) / 2
	c := (s*s - d) / 2
	f := map[string]string{}
	for k, v := range map[string]int{"b": b, "c": c, "discordant": b + c, "difference": b - c, "numerator": (b - c) * (b - c)} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma tabela de McNemar tem contagens discordantes b=%d e c=%d. Qual é o numerador (b-c)^2 da estatística de teste? (digite um número)", b, c), strconv.Itoa((b-c)*(b-c)),
			fmt.Sprintf("A diferença é %d, cujo quadrado é %d.", b-c, (b-c)*(b-c)), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Uma tabela de McNemar tem contagens discordantes b=%d e c=%d. Qual é o número de pares discordantes? (digite um número)", b, c), strconv.Itoa(b+c),
			fmt.Sprintf("Os pares discordantes são b+c = %d+%d = %d.", b, c, b+c), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma tabela de McNemar tem contagens discordantes b=%d e c=%d. Quanto é b-c? (digite um número)", b, c), strconv.Itoa(b-c),
			fmt.Sprintf("Subtraia as contagens discordantes: %d-%d = %d.", b, c, b-c), f)
	}
}

func w7SignTest(kp int) generator.Problem {
	n := w7R(8, 15)
	vals := make([]int, n)
	k := 0
	for i := range vals {
		if rand.Intn(2) == 0 {
			vals[i] = -w7R(1, 9)
		} else {
			vals[i] = w7R(1, 9)
			k++
		}
	}
	f := map[string]string{"differences": w7Join(vals)}
	for key, v := range map[string]int{"n": n, "positive": k, "negative": n - k, "statistic": minInt(k, n-k)} {
		w7I(f, key, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("As diferenças em uma amostra pareada são %s. Quantas são positivas? (digite um número)", w7Join(vals)), strconv.Itoa(k),
			fmt.Sprintf("Conte os valores acima de zero: há %d.", k), f)
	case 2:
		return w7S(kp, fmt.Sprintf("As diferenças em uma amostra pareada são %s. Usando o teste dos sinais, qual é a menor entre as contagens de positivos e negativos? (digite um número)", w7Join(vals)), strconv.Itoa(minInt(k, n-k)),
			fmt.Sprintf("Há %d diferenças positivas e %d negativas, então a menor contagem é %d.", k, n-k, minInt(k, n-k)), f)
	default:
		return w7S(kp, fmt.Sprintf("As diferenças em uma amostra pareada são %s. Quantas são negativas? (digite um número)", w7Join(vals)), strconv.Itoa(n-k),
			fmt.Sprintf("Há %d diferenças no total e %d são positivas, então %d são negativas.", n, k, n-k), f)
	}
}

func w7CooksDistance(kp int) generator.Problem {
	ns := []int{10, 16, 20, 25, 40, 50, 80, 100}
	n := ns[rand.Intn(len(ns))]
	threshold := 400 / n
	vals := make([]int, 8)
	for i := range vals {
		vals[i] = w7R(1, maxInt(2*threshold, 20))
	}
	count, maxIdx := 0, 0
	for i, v := range vals {
		if v > threshold {
			count++
		}
		if v > vals[maxIdx] {
			maxIdx = i
		}
	}
	f := map[string]string{"distances": w7Join(vals)}
	for key, v := range map[string]int{"n": n, "threshold_hundredths": threshold, "exceeding": count, "max_index": maxIdx + 1} {
		w7I(f, key, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Uma regressão tem n=%d observações. Oito distâncias de Cook, em centésimos, são %s. Usando o corte 4/n, quantas o excedem? (digite um número)", n, w7Join(vals)), strconv.Itoa(count),
			fmt.Sprintf("O corte é 4/%d = %.2f, e %d das oito distâncias o excedem.", n, 4.0/float64(n), count), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Oito distâncias de Cook, em centésimos, são %s. Qual observação tem a maior distância? Dê sua posição a partir de 1. (digite um número)", w7Join(vals)), strconv.Itoa(maxIdx+1),
			fmt.Sprintf("A maior distância é %d na posição %d.", vals[maxIdx], maxIdx+1), f)
	default:
		return w7S(kp, fmt.Sprintf("Uma regressão tem n=%d observações. Qual é o corte 4/n para a distância de Cook, em centésimos? (digite um número)", n), strconv.Itoa(threshold),
			fmt.Sprintf("O corte é 4/%d = %.2f, que é %d centésimos.", n, 4.0/float64(n), threshold), f)
	}
}

func w7Polynomial(kp int) generator.Problem {
	d := w7R(2, 6)
	coeffs := d + 1
	interactions := d * (d - 1) / 2
	f := map[string]string{}
	for k, v := range map[string]int{"degree": d, "coefficients": coeffs, "predictors": d, "with_interactions": d + interactions} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Ajusta-se uma regressão polinomial de grau %d em uma variável. Quantos coeficientes o modelo tem? (digite um número)", d), strconv.Itoa(coeffs),
			fmt.Sprintf("Um polinômio de grau %d tem %d coeficientes, do termo constante até o termo de grau %d.", d, coeffs, d), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Ajusta-se uma regressão polinomial de grau %d em uma variável. Quantos termos preditores carregam uma potência da variável? (digite um número)", d), strconv.Itoa(d),
			fmt.Sprintf("As potências vão de 1 a %d, então há %d termos preditores.", d, d), f)
	default:
		return w7S(kp, fmt.Sprintf("Ajusta-se uma regressão polinomial de grau %d em %d variáveis e inclui-se toda interação aos pares. Quantos parâmetros há, contando o intercepto? (digite um número)", d, d), strconv.Itoa(d+interactions+1),
			fmt.Sprintf("Há %d efeitos principais, %d interações aos pares e um intercepto, então %d parâmetros.", d, interactions, d+interactions+1), f)
	}
}

func w7Ridge(kp int) generator.Problem {
	sxx := w7R(20, 60)
	lambda := w7R(5, 30)
	beta := w7R(2, 9)
	sxy := beta * (sxx + lambda)
	f := map[string]string{}
	for k, v := range map[string]int{"sxx": sxx, "lambda": lambda, "beta": beta, "sxy": sxy} {
		w7I(f, k, v)
	}
	switch kp {
	case 1:
		return w7S(kp, fmt.Sprintf("Em uma regressão ridge padronizada, Sxx=%d, lambda=%d e Sxy=%d. A estimativa ridge é Sxy/(Sxx+lambda). Qual é? (digite um número)", sxx, lambda, sxy), strconv.Itoa(beta),
			fmt.Sprintf("A estimativa é %d/(%d+%d) = %d.", sxy, sxx, lambda, beta), f)
	case 2:
		return w7S(kp, fmt.Sprintf("Em uma regressão ridge padronizada, Sxx=%d, Sxy=%d e a estimativa ridge é %d. Qual é lambda? (digite um número)", sxx, sxy, beta), strconv.Itoa(lambda),
			fmt.Sprintf("Reorganize Sxy/(Sxx+lambda)=beta: lambda = %d/%d-%d = %d.", sxy, beta, sxx, lambda), f)
	default:
		return w7S(kp, fmt.Sprintf("Em uma regressão ridge padronizada, lambda=%d, Sxy=%d e a estimativa ridge é %d. Qual é Sxx? (digite um número)", lambda, sxy, beta), strconv.Itoa(sxx),
			fmt.Sprintf("Reorganize: Sxx = %d/%d-%d = %d.", sxy, beta, lambda, sxx), f)
	}
}
