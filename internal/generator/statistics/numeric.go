package statistics

// The numeric statistics concepts: spread, quartiles, z-scores, the standard error and margin of
// error and conditional probability.
//
// Converted to parametric generators scaling with ctx.Difficulty using mathutil primitives
// and structured three-subgoal cognitive derivations in explanations.

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerNumeric(reg *generator.Registry) {
	reg.Register("stat.spread.mad", &madGen{})
	reg.Register("stat.spread.iqr", &iqrGen{})
	reg.Register("stat.quartile.value", &quartileGen{})
	reg.Register("stat.zscore.value", &zscoreGen{})
	reg.Register("stat.sampling.se", &standardErrorGen{})
	reg.Register("stat.infer.margin", &marginGen{})
	reg.Register("stat.prob.conditional", &conditionalGen{})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// madGen asks for the mean absolute deviation of an integer data set.
type madGen struct{}

func (g *madGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxMu := mathutil.ScaleInt(ctx.Difficulty, 30, 150)
	mu := 20 + rand.Intn(maxMu-19)
	maxMad := mathutil.ScaleInt(ctx.Difficulty, 4, 25)
	mad := 2 + rand.Intn(maxMad-1)

	n := 4
	if ctx.Difficulty >= 0.5 {
		n = 6
	}

	var data []int
	var expSub2, expSub3 string
	if n == 4 {
		delta := rand.Intn(minInt(mad, 4))
		d1 := mad + delta
		d2 := mad - delta
		for d2 <= 0 {
			mad++
			d1 = mad + delta
			d2 = mad - delta
		}
		if mu <= d1 {
			mu = d1 + 5 + rand.Intn(10)
		}
		data = []int{mu - d1, mu - d2, mu + d2, mu + d1}
		for slices.Contains(data, mad) {
			mu += 3
			data = []int{mu - d1, mu - d2, mu + d2, mu + d1}
		}
		sumDev := 2 * (d1 + d2)
		expSub2 = fmt.Sprintf("Primeiro encontre a média: \\(\\mu = (%d + %d + %d + %d)/4 = %d/4 = %d\\). Em seguida, calcule a distância absoluta de cada observação em relação a \\(\\mu\\): \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\) e \\(|%d - %d| = %d\\).",
			data[0], data[1], data[2], data[3], 4*mu, mu,
			data[0], mu, d1, data[1], mu, d2, data[2], mu, d2, data[3], mu, d1)
		expSub3 = fmt.Sprintf("Some os desvios absolutos e divida por n = 4: \\(\\text{MAD} = (%d + %d + %d + %d)/4 = %d/4 = %d\\).",
			d1, d2, d2, d1, sumDev, mad)
	} else {
		delta := rand.Intn(minInt(mad, 3))
		d1 := mad + delta
		d2 := mad
		d3 := mad - delta
		for d3 <= 0 {
			mad++
			d1 = mad + delta
			d2 = mad
			d3 = mad - delta
		}
		if mu <= d1 {
			mu = d1 + 5 + rand.Intn(10)
		}
		data = []int{mu - d1, mu - d2, mu - d3, mu + d3, mu + d2, mu + d1}
		for slices.Contains(data, mad) {
			mu += 3
			data = []int{mu - d1, mu - d2, mu - d3, mu + d3, mu + d2, mu + d1}
		}
		sumDev := 2 * (d1 + d2 + d3)
		expSub2 = fmt.Sprintf("Primeiro encontre a média: \\(\\mu = (%d + %d + %d + %d + %d + %d)/6 = %d/6 = %d\\). Em seguida, calcule a distância absoluta de cada observação em relação a \\(\\mu\\): \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\), \\(|%d - %d| = %d\\) e \\(|%d - %d| = %d\\).",
			data[0], data[1], data[2], data[3], data[4], data[5], 6*mu, mu,
			data[0], mu, d1, data[1], mu, d2, data[2], mu, d3, data[3], mu, d3, data[4], mu, d2, data[5], mu, d1)
		expSub3 = fmt.Sprintf("Some os desvios absolutos e divida por n = 6: \\(\\text{MAD} = (%d + %d + %d + %d + %d + %d)/6 = %d/6 = %d\\).",
			d1, d2, d3, d3, d2, d1, sumDev, mad)
	}

	ans := strconv.Itoa(mad)
	q := fmt.Sprintf("Encontre o desvio médio absoluto do conjunto de dados \\(\\{%s\\}\\).", joinInts(data))
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O desvio médio absoluto (DMA) mede a distância média dos valores de dados em relação à sua média aritmética: \\(\\text{DMA} = \\frac{1}{n} \\sum_{i=1}^n |x_i - \\mu|\\), em que \\(\\mu = \\frac{1}{n} \\sum_{i=1}^n x_i\\).\n\nSubobjetivo 2: Substituir os parâmetros. %s\n\nSubobjetivo 3: Calcular e simplificar. %s", expSub2, expSub3)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"answer": ans,
		},
	}
}

// iqrGen asks for the interquartile range of a sorted sample.
type iqrGen struct{}

func (g *iqrGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 8
	if ctx.Difficulty >= 0.5 {
		n = 12
	}
	m := n / 2

	maxStep := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	base := mathutil.ScaleInt(ctx.Difficulty, 4, 30)

	var vals []int
	var q1, q3, iqr int
	for {
		vals = make([]int, n)
		cur := base + rand.Intn(10)
		for i := 0; i < n; i++ {
			vals[i] = cur
			cur += 1 + rand.Intn(maxStep)
		}
		if (vals[m/2-1]+vals[m/2])%2 != 0 {
			vals[m/2]++
		}
		if (vals[m+m/2-1]+vals[m+m/2])%2 != 0 {
			vals[m+m/2]++
		}
		sort.Ints(vals)
		q1 = (vals[m/2-1] + vals[m/2]) / 2
		q3 = (vals[m+m/2-1] + vals[m+m/2]) / 2
		iqr = q3 - q1
		if iqr > 0 && !slices.Contains(vals, iqr) {
			break
		}
		base += 5
	}

	lower := vals[:m]
	upper := vals[m:]
	ans := strconv.Itoa(iqr)
	q := fmt.Sprintf("Encontre o intervalo interquartil do conjunto de dados ordenado \\(\\{%s\\}\\).", joinInts(vals))
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O intervalo interquartil (IIQ) mede a dispersão estatística da metade central de um conjunto de dados ordenado: \\(\\text{IIQ} = Q_3 - Q_1\\), em que \\(Q_1\\) é o quartil inferior e \\(Q_3\\) é o quartil superior.\n\nSubobjetivo 2: Substituir os parâmetros. O conjunto de dados ordenado contém %d valores. Divida os dados em duas metades iguais: a metade inferior é \\(\\{%s\\}\\) com mediana \\(Q_1 = (%d + %d)/2 = %d\\) e a metade superior é \\(\\{%s\\}\\) com mediana \\(Q_3 = (%d + %d)/2 = %d\\).\n\nSubobjetivo 3: Calcular e simplificar. Subtraia o quartil inferior do quartil superior: \\(\\text{IIQ} = %d - %d = %d\\).",
		n, joinInts(lower), vals[m/2-1], vals[m/2], q1,
		joinInts(upper), vals[m+m/2-1], vals[m+m/2], q3,
		q3, q1, iqr)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"answer": ans,
		},
	}
}

// quartileGen asks for either the lower or upper quartile of a sorted sample.
type quartileGen struct{}

func (g *quartileGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 8
	if ctx.Difficulty >= 0.5 {
		n = 12
	}
	m := n / 2

	step := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	base := mathutil.ScaleInt(ctx.Difficulty, 4, 30)

	var vals []int
	var q1, q3, want int
	which := "inferior"
	if rand.Intn(2) == 1 {
		which = "superior"
	}

	for {
		vals = make([]int, n)
		cur := (base/2)*2 + 2
		for i := 0; i < n; i++ {
			vals[i] = cur
			cur += 2 * (1 + rand.Intn(step))
		}
		vals[m/2] = vals[m/2-1] + 2
		vals[m+m/2] = vals[m+m/2-1] + 2
		sort.Ints(vals)

		q1 = (vals[m/2-1] + vals[m/2]) / 2
		q3 = (vals[m+m/2-1] + vals[m+m/2]) / 2
		if which == "inferior" {
			want = q1
		} else {
			want = q3
		}

		if !slices.Contains(vals, want) {
			break
		}
		base += 6
	}

	lower := vals[:m]
	upper := vals[m:]
	half := lower
	midA, midB := vals[m/2-1], vals[m/2]
	if which == "superior" {
		half = upper
		midA, midB = vals[m+m/2-1], vals[m+m/2]
	}

	ans := strconv.Itoa(want)
	q := fmt.Sprintf("Encontre o quartil %s do conjunto de dados ordenado \\(\\{%s\\}\\).", which, joinInts(vals))
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. Os quartis dividem um conjunto de dados ordenado em quatro partes iguais. O quartil inferior \\(Q_1\\) é a mediana da metade inferior dos dados e o quartil superior \\(Q_3\\) é a mediana da metade superior.\n\nSubobjetivo 2: Substituir os parâmetros. O conjunto de dados ordenado contém %d valores. Divida os dados em duas metades iguais. A metade %s compreende os %d valores \\(\\{%s\\}\\).\n\nSubobjetivo 3: Calcular e simplificar. Localize o par central da metade %s: %d e %d. Calcule a mediana deles: \\(Q = (%d + %d)/2 = %d/2 = %d\\).",
		n, which, m, joinInts(half),
		which, midA, midB, midA, midB, midA+midB, want)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"answer": ans,
		},
	}
}

// zscoreGen asks for the z-score of an observed value.
type zscoreGen struct{}

func (g *zscoreGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxMu := mathutil.ScaleInt(ctx.Difficulty, 40, 150)
	mean := 30 + rand.Intn(maxMu-29)
	maxSd := mathutil.ScaleInt(ctx.Difficulty, 3, 15)
	sd := 2 + rand.Intn(maxSd-1)

	maxK := 3
	if ctx.Difficulty >= 0.5 {
		maxK = 5
	}
	k := 1 + rand.Intn(maxK)
	if rand.Intn(2) == 0 {
		k = -k
	}

	for k == sd || k == -sd || k == mean || k == -mean {
		sd++
	}

	x := mean + k*sd
	for x == k || x <= 0 {
		mean += 10
		x = mean + k*sd
	}

	ans := strconv.Itoa(k)
	q := fmt.Sprintf("Uma distribuição tem média %d e desvio padrão %d. Encontre o escore z do valor %d.", mean, sd, x)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O escore padrão ou escore z transforma um valor observado \\(x\\) em unidades de desvio padrão em relação à média da distribuição \\(\\mu\\): \\(z = \\frac{x - \\mu}{\\sigma}\\).\n\nSubobjetivo 2: Substituir os parâmetros. Dados a média \\(\\mu = %d\\), o desvio padrão \\(\\sigma = %d\\) e o valor \\(x = %d\\), substitua na fórmula: \\(z = \\frac{%d - %d}{%d}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule o desvio no numerador \\(%d - %d = %d\\) e divida pelo desvio padrão: \\(z = \\frac{%d}{%d} = %d\\). Um valor acima da média tem escore z positivo e um valor abaixo da média tem escore z negativo.",
		mean, sd, x, x, mean, sd,
		x, mean, x-mean, x-mean, sd, k)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"mean":   strconv.Itoa(mean),
			"sd":     strconv.Itoa(sd),
			"x":      strconv.Itoa(x),
			"answer": ans,
		},
	}
}

// standardErrorGen asks for the standard error of the mean for a sample of square size.
type standardErrorGen struct{}

func (g *standardErrorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxR := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	r := 2 + rand.Intn(maxR-1)
	n := r * r

	// The standard error is the whole answer here, so the multiplier is the
	// answer space. It used to stop at 20, which left this concept serving 19
	// distinct answers where the fixed table it replaced served 33.
	maxMult := mathutil.ScaleInt(ctx.Difficulty, 8, 40)
	mult := 2 + rand.Intn(maxMult-1)
	for mult == n || mult == r {
		mult++
	}

	s := r * mult
	ans := strconv.Itoa(mult)

	q := fmt.Sprintf("Uma amostra de tamanho %d tem desvio padrão %d. Encontre o erro padrão da média.", n, s)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. O erro padrão da média (EP) mede a dispersão das médias amostrais em amostras repetidas de tamanho n: \\(\\text{EP} = \\frac{\\sigma}{\\sqrt{n}}\\), em que \\(\\sigma\\) é o desvio padrão e \\(n\\) é o tamanho da amostra.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua o tamanho da amostra \\(n = %d\\) e o desvio padrão amostral \\(s = %d\\) na fórmula: \\(\\text{EP} = \\frac{%d}{\\sqrt{%d}}\\).\n\nSubobjetivo 3: Calcular e simplificar. Calcule a raiz quadrada no denominador \\(\\sqrt{%d} = %d\\) e divida: \\(\\text{EP} = \\frac{%d}{%d} = %d\\).",
		n, s, s, n,
		n, r, s, r, mult)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"size":   strconv.Itoa(n),
			"sd":     strconv.Itoa(s),
			"answer": ans,
		},
	}
}

// marginGen asks for the margin of error given a critical value and standard error.
type marginGen struct{}

func (g *marginGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	z := 2
	if rand.Intn(2) == 1 {
		z = 3
	}
	maxSe := mathutil.ScaleInt(ctx.Difficulty, 4, 30)
	se := 2 + rand.Intn(maxSe-1)
	margin := z * se
	ans := strconv.Itoa(margin)

	q := fmt.Sprintf("Um intervalo de confiança usa um valor crítico de %d e um erro padrão de %d. Encontre a margem de erro.", z, se)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A margem de erro (E) determina a semilargura de um intervalo de confiança em torno de uma estimativa pontual: \\(E = z^* \\cdot \\text{EP}\\), em que \\(z^*\\) é o valor crítico e \\(\\text{EP}\\) é o erro padrão.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua o valor crítico \\(z^* = %d\\) e o erro padrão \\(\\text{EP} = %d\\) no produto: \\(E = %d \\times %d\\).\n\nSubobjetivo 3: Calcular e simplificar. Multiplique os fatores para obter \\(E = %d\\).",
		z, se, z, se, margin)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"z":      strconv.Itoa(z),
			"se":     strconv.Itoa(se),
			"answer": ans,
		},
	}
}

// conditionalGen asks for a conditional probability given joint and marginal probabilities.
type conditionalGen struct{}

func (g *conditionalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxD := mathutil.ScaleInt(ctx.Difficulty, 8, 30)
	d := 6 + rand.Intn(maxD-5)

	var both, b, num, den, gcdVal int
	for {
		b = 2 + rand.Intn(d-2)
		both = 1 + rand.Intn(b-1)
		if b*b != both*d {
			gcdVal = mathutil.GCD(both, b)
			num = both / gcdVal
			den = b / gcdVal
			break
		}
	}

	ans := fmt.Sprintf("%d/%d", num, den)
	q := fmt.Sprintf("Para dois eventos, \\(P(A \\text{ e } B) = \\frac{%d}{%d}\\) e \\(P(B) = \\frac{%d}{%d}\\). Encontre \\(P(A \\mid B)\\).", both, d, b, d)

	var expSub3 string
	if gcdVal > 1 {
		expSub3 = fmt.Sprintf("Cancele o denominador comum %d para obter \\(\\frac{%d}{%d}\\) e simplifique dividindo o numerador e o denominador pelo seu máximo divisor comum %d: \\(P(A \\mid B) = \\frac{%d}{%d}\\).",
			d, both, b, gcdVal, num, den)
	} else {
		expSub3 = fmt.Sprintf("Cancele o denominador comum %d para obter a fração irredutível \\(P(A \\mid B) = \\frac{%d}{%d}\\).",
			d, num, den)
	}

	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula que rege o problema. A probabilidade condicional do evento A dado o evento B é a razão entre a probabilidade conjunta e a probabilidade marginal do evento condicionante: \\(P(A \\mid B) = \\frac{P(A \\text{ e } B)}{P(B)}\\), em que \\(P(B) > 0\\).\n\nSubobjetivo 2: Substituir os parâmetros. Dadas a probabilidade conjunta \\(P(A \\text{ e } B) = \\frac{%d}{%d}\\) e a probabilidade condicionante \\(P(B) = \\frac{%d}{%d}\\), substitua-as na fórmula: \\(P(A \\mid B) = \\frac{%d/%d}{%d/%d}\\).\n\nSubobjetivo 3: Calcular e simplificar. %s",
		both, d, b, d, both, d, b, d, expSub3)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"both":   strconv.Itoa(both),
			"b":      strconv.Itoa(b),
			"d":      strconv.Itoa(d),
			"answer": ans,
		},
	}
}

// joinInts renders a slice of integers for a question's data set.
func joinInts(v []int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}
