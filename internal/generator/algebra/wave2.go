package algebra

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func waveKP(ctx generator.GeneratorContext) int {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}
	return kp
}

func binomCoef(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

// ---------------------------------------------------------------------------
// The binomial theorem
// ---------------------------------------------------------------------------

type binomialGen struct{}

func (g *binomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	n := rand.Intn(4) + 3 // 3..6
	a := rand.Intn(4) + 1 // 1..4

	var question, explanation string
	var answer int
	k := 0
	coefficient := 0
	switch kp {
	case 1:
		k = rand.Intn(n-1) + 1
		coefficient = binomCoef(n, k) * powInt(a, n-k)
		answer = coefficient
		question = fmt.Sprintf("No desenvolvimento de \\((x + %d)^{%d}\\), qual é o coeficiente de \\(x^{%d}\\)? (digite um número)", a, n, k)
		explanation = fmt.Sprintf("O termo \\(x^{%d}\\) é \\(\\binom{%d}{%d}x^{%d}%d^{%d}\\), então o coeficiente é %d × %d = %d.",
			k, n, k, k, a, n-k, binomCoef(n, k), powInt(a, n-k), coefficient)
	case 2:
		constant := powInt(a, n)
		answer = constant
		question = fmt.Sprintf("No desenvolvimento de \\((x + %d)^{%d}\\), qual é o termo constante? (digite um número)", a, n)
		explanation = fmt.Sprintf("O termo constante é o termo \\(x^0\\), que é \\(%d^{%d} = %d\\).", a, n, constant)
	default:
		total := powInt(a+1, n)
		answer = total
		question = fmt.Sprintf("Qual é a soma de todos os coeficientes no desenvolvimento de \\((x + %d)^{%d}\\)? (digite um número)", a, n)
		explanation = fmt.Sprintf("Substituindo \\(x = 1\\), obtém-se \\((%d + %d)^{%d} = %d\\), que é a soma dos coeficientes.", a, 1, n, total)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"n":           strconv.Itoa(n),
			"a":           strconv.Itoa(a),
			"k":           strconv.Itoa(k),
			"coefficient": strconv.Itoa(coefficient),
			"constant":    strconv.Itoa(powInt(a, n)),
			"sum":         strconv.Itoa(powInt(a+1, n)),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Infinite geometric series
// ---------------------------------------------------------------------------

type infiniteGeometricGen struct{}

func (g *infiniteGeometricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	d := rand.Intn(3) + 2 // ratio 1/d, d = 2..4
	a := (rand.Intn(5) + 1) * (d - 1)
	sum := a * d / (d - 1)

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = sum
		question = fmt.Sprintf("Uma série geométrica infinita tem primeiro termo %d e razão 1/%d. Qual é a sua soma? (digite um número)", a, d)
		explanation = fmt.Sprintf("A razão satisfaz \\(|r| < 1\\), então a soma é \\(a/(1-r) = %d/(1 - 1/%d) = %d\\).", a, d, sum)
	case 2:
		answer = d
		question = fmt.Sprintf("Uma progressão geométrica infinita tem primeiro termo %d e soma %d. Sua razão é 1/d. Qual é o valor de d? (digite um número)", a, sum)
		explanation = fmt.Sprintf("Como \\(%d/(1 - 1/d) = %d\\), resolvendo obtemos \\(d = %d\\).", a, sum, d)
	default:
		answer = a
		question = fmt.Sprintf("Uma progressão geométrica infinita com razão 1/%d tem soma %d. Qual é o seu primeiro termo? (digite um número)", d, sum)
		explanation = fmt.Sprintf("Use \\(a = S(1-r) = %d(1 - 1/%d) = %d\\).", sum, d, a)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"first": strconv.Itoa(a), "denominator": strconv.Itoa(d), "sum": strconv.Itoa(sum),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Exponential function through two points
// ---------------------------------------------------------------------------

type expFromPointsGen struct{}

func (g *expFromPointsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	a := rand.Intn(8) + 2 // 2..9
	b := rand.Intn(3) + 2 // 2..4

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = b
		question = fmt.Sprintf("Uma função exponencial \\(y = a b^x\\) passa por \\((0, %d)\\) e \\((1, %d)\\). Qual é o valor de b? (digite um número)", a, a*b)
		explanation = fmt.Sprintf("Em \\(x = 0\\), \\(y = a = %d\\). Em \\(x = 1\\), \\(y = ab = %d\\), então \\(b = %d\\).", a, a*b, b)
	case 2:
		answer = a
		question = fmt.Sprintf("Uma função exponencial \\(y = a b^x\\) passa por \\((1, %d)\\) e \\((2, %d)\\). Qual é o valor de a? (digite um número)", a*b, a*b*b)
		explanation = fmt.Sprintf("Divida os valores: \\(b = %d/%d = %d\\). Então \\(a = %d/%d = %d\\).", a*b*b, a*b, b, a*b, b, a)
	default:
		answer = a * b * b * b
		question = fmt.Sprintf("Uma função exponencial \\(y = a b^x\\) passa por \\((0, %d)\\) e \\((1, %d)\\). Qual é o valor de y quando x = 3? (digite um número)", a, a*b)
		explanation = fmt.Sprintf("Aqui \\(a = %d\\) e \\(b = %d\\), então \\(y(3) = %d × %d^3 = %d\\).", a, b, a, b, a*b*b*b)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "y3": strconv.Itoa(a * b * b * b),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Logarithmic scale
// ---------------------------------------------------------------------------

type logScaleGen struct{}

func (g *logScaleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	k := rand.Intn(14) + 1 // 1..14, so one ordinal supplies fourteen scales

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = k
		question = fmt.Sprintf("Duas medidas estão a um fator de %d de distância. Quantas ordens de grandeza as separam? (digite um número)", powInt(10, k))
		explanation = fmt.Sprintf("Uma ordem de grandeza é um fator de 10, e \\(10^{%d} = %d\\), então a diferença é de %d ordens de grandeza.", k, powInt(10, k), k)
	case 2:
		answer = powInt(10, k)
		question = fmt.Sprintf("Uma quantidade aumenta em %d décadas. Por qual fator ela cresce? (digite um número)", k)
		explanation = fmt.Sprintf("Uma década é um fator de 10, então %d décadas é um fator de \\(10^{%d} = %d\\).", k, k, powInt(10, k))
	default:
		answer = k
		question = fmt.Sprintf("Qual é o valor de \\(\\log_{10}(%d)\\)? (digite um número)", powInt(10, k))
		explanation = fmt.Sprintf("\\(\\log_{10}(%d) = %d\\) porque \\(10^{%d} = %d\\).", powInt(10, k), k, k, powInt(10, k))
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"exponent": strconv.Itoa(k), "value": strconv.Itoa(powInt(10, k))},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Least-squares regression line
// ---------------------------------------------------------------------------

type linearRegressionGen struct{}

func (g *linearRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	m := rand.Intn(4) + 1 // 1..4
	b := rand.Intn(7) - 3 // -3..3
	amp := rand.Intn(2) + 1
	xs := []int{-2, -1, 1, 2}
	noise := []int{1, -1, -1, 1}
	ys := make([]int, 4)
	for i, x := range xs {
		ys[i] = m*x + b + amp*noise[i]
	}

	var answer int
	var question, explanation string
	switch kp {
	case 1:
		answer = m
		question = fmt.Sprintf("Uma reta de mínimos quadrados é ajustada aos pontos \\((-2, %d)\\), \\((-1, %d)\\), \\((1, %d)\\) e \\((2, %d)\\). Qual é o seu coeficiente angular? (digite um número)",
			ys[0], ys[1], ys[2], ys[3])
		explanation = fmt.Sprintf("Os valores de x são simétricos e os resíduos se cancelam em pares, então o coeficiente angular de mínimos quadrados é o coeficiente angular subjacente %d. O cálculo direto dá \\(m = %d\\).", m, m)
	case 2:
		answer = b
		question = fmt.Sprintf("Uma reta de mínimos quadrados é ajustada aos pontos \\((-2, %d)\\), \\((-1, %d)\\), \\((1, %d)\\) e \\((2, %d)\\). Qual é o seu coeficiente linear? (digite um número)",
			ys[0], ys[1], ys[2], ys[3])
		explanation = fmt.Sprintf("Com o coeficiente angular %d, a reta passa pelo ponto médio \\((0, %d)\\), então o coeficiente linear é %d.", m, b, b)
	default:
		answer = 3*m + b
		question = fmt.Sprintf("Uma reta de mínimos quadrados é ajustada aos pontos \\((-2, %d)\\), \\((-1, %d)\\), \\((1, %d)\\) e \\((2, %d)\\). Qual valor a reta prevê em x = 3? (digite um número)",
			ys[0], ys[1], ys[2], ys[3])
		explanation = fmt.Sprintf("A reta ajustada é \\(y = %dx + %d\\), então em \\(x = 3\\) ela prevê %d.", m, b, answer)
	}

	facts := map[string]string{"slope": strconv.Itoa(m), "intercept": strconv.Itoa(b), "prediction": strconv.Itoa(3*m + b)}
	for i := range xs {
		facts[fmt.Sprintf("x%d", i+1)] = strconv.Itoa(xs[i])
		facts[fmt.Sprintf("y%d", i+1)] = strconv.Itoa(ys[i])
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Parabola focus and directrix
// ---------------------------------------------------------------------------

type parabolaFocusGen struct{}

func (g *parabolaFocusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	p := rand.Intn(18) + 1 // 1..18 focal distances; the ordinal asks a different quantity

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = p
		question = fmt.Sprintf("A parábola \\(y = x^2/%d\\) tem seu vértice na origem. Qual é a coordenada y do seu foco? (digite um número)", 4*p)
		explanation = fmt.Sprintf("Para \\(y = x^2/(4p)\\), o foco é \\((0, p)\\). Aqui \\(4p = %d\\), então \\(p = %d\\).", 4*p, p)
	case 2:
		answer = -p
		question = fmt.Sprintf("A parábola \\(y = x^2/%d\\) abre para cima. Qual é a coordenada y da sua diretriz? (digite um número)", 4*p)
		explanation = fmt.Sprintf("O foco é \\((0, %d)\\), e a diretriz está à mesma distância abaixo do vértice, então \\(y = %d\\).", p, -p)
	default:
		answer = 4 * p
		question = fmt.Sprintf("A parábola \\(y = x^2/%d\\) tem foco \\((0, %d)\\). Qual é o comprimento do seu latus rectum? (digite um número)", 4*p, p)
		explanation = fmt.Sprintf("O latus rectum tem comprimento \\(4p\\). Com \\(p = %d\\), o comprimento é %d.", p, 4*p)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"p": strconv.Itoa(p), "focus": strconv.Itoa(p), "directrix": strconv.Itoa(-p), "latus": strconv.Itoa(4 * p)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Ellipse foci
// ---------------------------------------------------------------------------

type ellipseFociGen struct{}

func (g *ellipseFociGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	// Every Pythagorean triple with legs m^2-n^2 and 2mn and hypotenuse
	// m^2+n^2 is an ellipse with a = m^2+n^2, so drawing m > n produces a
	// fresh ellipse per draw instead of repeating a table of eight. Both
	// assignments of the two legs to b and c are valid, because
	// 2mn < m^2+n^2 whenever m and n differ.
	m := rand.Intn(8) + 2 // 2..9
	n := rand.Intn(m-1) + 1
	leg1 := m*m - n*n
	leg2 := 2 * m * n
	type triple struct{ a, b, c int }
	t := triple{a: m*m + n*n, b: leg1, c: leg2}
	if rand.Intn(2) == 0 {
		t.b, t.c = leg2, leg1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = t.c
		question = fmt.Sprintf("A elipse \\(x^2/%d + y^2/%d = 1\\) tem focos no eixo x. Qual é o valor de c no foco \\((c, 0)\\)? (digite um número)", t.a*t.a, t.b*t.b)
		explanation = fmt.Sprintf("Para uma elipse, \\(c^2 = a^2 - b^2 = %d - %d = %d\\), então \\(c = %d\\).", t.a*t.a, t.b*t.b, t.c*t.c, t.c)
	case 2:
		answer = 2 * t.a
		question = fmt.Sprintf("A elipse \\(x^2/%d + y^2/%d = 1\\) tem focos \\((±c, 0)\\). Qual é a soma das distâncias de qualquer ponto da elipse aos dois focos? (digite um número)", t.a*t.a, t.b*t.b)
		explanation = fmt.Sprintf("A propriedade que define uma elipse dá uma soma constante de \\(2a\\). Aqui \\(a = %d\\), então a soma é %d.", t.a, 2*t.a)
	default:
		answer = t.c
		question = fmt.Sprintf("A elipse \\(x^2/%d + y^2/%d = 1\\) tem um foco em \\((c, 0)\\) com \\(c > 0\\). Qual é essa coordenada x? (digite um número)", t.a*t.a, t.b*t.b)
		explanation = fmt.Sprintf("\\(c^2 = a^2 - b^2 = %d - %d = %d\\), e \\(c > 0\\), então o foco direito está em \\(x = %d\\).", t.a*t.a, t.b*t.b, t.c*t.c, t.c)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(t.a), "b": strconv.Itoa(t.b), "c": strconv.Itoa(t.c), "sum": strconv.Itoa(2 * t.a)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Absolute-value inequalities on a number line
// ---------------------------------------------------------------------------

type absoluteInequalityGraphGen struct{}

func (g *absoluteInequalityGraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	h := rand.Intn(11) - 5 // -5..5
	r := rand.Intn(5) + 1  // 1..5

	centerText := "x"
	switch {
	case h > 0:
		centerText = fmt.Sprintf("x - %d", h)
	case h < 0:
		centerText = fmt.Sprintf("x + %d", -h)
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = h
		question = fmt.Sprintf("A inequação \\(|%s| ≤ %d\\) tem um intervalo solução. Qual é o seu centro? (digite um número)", centerText, r)
		explanation = fmt.Sprintf("A inequação significa que a distância de \\(x\\) a %d é no máximo %d, então o intervalo é \\([%d, %d]\\) e seu centro é %d.", h, r, h-r, h+r, h)
	case 2:
		answer = r
		question = fmt.Sprintf("A inequação \\(|%s| ≤ %d\\) tem um intervalo solução. Qual é o seu raio? (digite um número)", centerText, r)
		explanation = fmt.Sprintf("O limite %d é a distância do centro %d a qualquer um dos extremos, então o raio é %d.", r, h, r)
	default:
		answer = 2*r + 1
		question = fmt.Sprintf("Quantos inteiros satisfazem a inequação \\(|%s| ≤ %d\\)? (digite um número)", centerText, r)
		explanation = fmt.Sprintf("O intervalo é \\([%d, %d]\\), que contém \\(2(%d) + 1 = %d\\) inteiros.", h-r, h+r, r, 2*r+1)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"center": strconv.Itoa(h), "radius": strconv.Itoa(r), "count": strconv.Itoa(2*r + 1)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Zeros and multiplicity
// ---------------------------------------------------------------------------

type zerosMultiplicityGen struct{}

func (g *zerosMultiplicityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := waveKP(ctx)
	nRoots := rand.Intn(2) + 2 // 2..3
	used := map[int]bool{}
	roots := make([]int, 0, nRoots)
	for len(roots) < nRoots {
		r := rand.Intn(7) - 3 // -3..3
		if used[r] {
			continue
		}
		used[r] = true
		roots = append(roots, r)
	}
	mults := make([]int, nRoots)
	degree := 0
	for i := range roots {
		mults[i] = rand.Intn(3) + 1 // 1..3
		degree += mults[i]
	}

	parts := make([]string, nRoots)
	for i, r := range roots {
		factor := "x"
		switch {
		case r > 0:
			factor = fmt.Sprintf("(x - %d)", r)
		case r < 0:
			factor = fmt.Sprintf("(x + %d)", -r)
		}
		if mults[i] > 1 {
			factor = fmt.Sprintf("%s^%d", factor, mults[i])
		}
		parts[i] = factor
	}
	var polyBuilder strings.Builder
	for i, part := range parts {
		if i > 0 {
			polyBuilder.WriteString(" ")
		}
		polyBuilder.WriteString(part)
	}
	poly := polyBuilder.String()

	var question, explanation string
	var answer int
	askedRoot, askedMult := 0, 0
	switch kp {
	case 1:
		i := rand.Intn(nRoots)
		answer = mults[i]
		askedRoot, askedMult = roots[i], mults[i]
		question = fmt.Sprintf("O polinômio \\(f(x) = %s\\) tem um zero em \\(x = %d\\). Qual é a sua multiplicidade? (digite um número)", poly, roots[i])
		explanation = fmt.Sprintf("O fator \\((x - %d)\\) aparece %d %s, então o zero \\(x = %d\\) tem multiplicidade %d.", roots[i], mults[i], pluralWord(mults[i], "time", "times"), roots[i], mults[i])
	case 2:
		answer = degree
		question = fmt.Sprintf("Qual é o grau de \\(f(x) = %s\\)? (digite um número)", poly)
		explanation = fmt.Sprintf("Some os expoentes: %s = %d, então o grau é %d.", joinInts(mults, " + "), degree, degree)
	default:
		answer = nRoots
		question = fmt.Sprintf("Quantos zeros distintos tem \\(f(x) = %s\\)? (digite um número)", poly)
		explanation = fmt.Sprintf("Os zeros distintos são %s, então há %d.", joinInts(roots, ", "), nRoots)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"degree": strconv.Itoa(degree), "distinct": strconv.Itoa(nRoots),
			"multiplicities": joinInts(mults, ","), "roots": joinInts(roots, ","),
			"asked_root": strconv.Itoa(askedRoot), "asked_multiplicity": strconv.Itoa(askedMult),
		},
		KPOrdinal: kp,
	}
}

func joinInts(nums []int, sep string) string {
	var out strings.Builder
	for i, n := range nums {
		if i > 0 {
			out.WriteString(sep)
		}
		out.WriteString(strconv.Itoa(n))
	}
	return out.String()
}
