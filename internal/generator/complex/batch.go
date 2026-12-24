package complex

// The 2026-10-17 batch: sixteen concepts that take complex_numbers from 26 to the domain target of 42.
//
// Every answer is computed from the instance. Seven concepts answer with the `complex` grading type,
// whose path rewrites `i` to SymPy's `I` and compares expressions; the rest are exact integers or
// recognitions. Answers avoid polar form except where the angle is a whole number of degrees, because
// the grader's polar conversion only accepts integers.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("complex.basics.parts", &partsGen{})
	reg.Register("complex.basics.powers", &powersGen{})
	reg.Register("complex.basics.reciprocal", &reciprocalGen{})
	reg.Register("complex.basics.geometry", &planeDistanceGen{})
	reg.Register("complex.basics.loci", &lociGen{})
	reg.Register("complex.basics.arg_arithmetic", &argArithmeticGen{})
	reg.Register("complex.basics.equations", &complexEquationsGen{})
	reg.Register("complex.adv.conjugate_roots", &conjugateRootsGen{})
	reg.Register("complex.adv.trig_exponential", &trigExponentialGen{})
	reg.Register("complex.adv.hyperbolic", &hyperbolicGen{})
	reg.Register("complex.adv.geometric_series", &complexSeriesGen{})
	reg.Register("complex.adv.mobius_fixed", &mobiusFixedGen{})
	reg.Register("complex.adv.residue_simple", &simpleResidueGen{})
	reg.Register("complex.adv.cross_ratio", &crossRatioGen{})
	reg.Register("complex.topology.open_sets", &openSetGen{})
	reg.Register("complex.topology.domain", &domainGen{})
}

// ----- helpers -----

func gcdInt(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// fracStr renders n/d in lowest terms with a positive denominator.
func fracStr(n, d int) string {
	if d < 0 {
		n, d = -n, -d
	}
	g := gcdInt(n, d)
	if g > 1 {
		n, d = n/g, d/g
	}
	if d == 1 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d/%d", n, d)
}

// complexFrac renders (reN/reD) + (imN/imD)i, which is what a conjugate division produces.
func complexFrac(reN, reD, imN, imD int) string {
	re := fracStr(reN, reD)
	im := fracStr(imN, imD)
	im = strings.TrimPrefix(im, "-")
	if imN >= 0 {
		return re + "+" + im + "i"
	}
	return re + "-" + im + "i"
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// signed renders a leading sign for use inside a sum.
func signed(n int) string {
	if n >= 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ----- 1. parts -----

type partsGen struct{}

func (g *partsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 8, 30)
	a := rand.Intn(2*span+1) - span
	if a == 0 {
		a = 3
	}
	b := rand.Intn(2*span+1) - span
	if b == 0 {
		b = 5
	}
	left := fmt.Sprintf("x %s %di", map[bool]string{true: "+", false: "-"}[a >= 0], absInt(a))
	q := fmt.Sprintf("Os números complexos \\(%s\\) e \\(%d + yi\\) são iguais. Quanto vale \\(x + y\\)?", left, b)
	ans := strconv.Itoa(b + a)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"a":         strconv.Itoa(a),
			"b":         strconv.Itoa(b),
			"statement": fmt.Sprintf("%s = %d + yi", left, b),
			"x":         strconv.Itoa(b),
			"y":         strconv.Itoa(a),
			"value":     ans,
			"answer":    ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Dois números complexos são iguais se, e somente se, suas partes reais coincidem e suas partes imaginárias coincidem: Re(z₁) = Re(z₂) e Im(z₁) = Im(z₂).\n\nMeta 2: Substituir os parâmetros. Da igualdade %s = %d + yi, iguale as componentes reais para obter x = %d e as componentes imaginárias para obter y = %d.\n\nMeta 3: Calcular e simplificar. Calcule a soma pedida: x + y = %d + (%d) = %d.",
		left, b, b, a, b, a, b+a)
	return p
}

// ----- 2. powers -----

type powersGen struct{}

func (g *powersGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if rand.Intn(2) == 0 {
		k := mathutil.ScaleInt(ctx.Difficulty, 12, 320) + rand.Intn(4)
		answers := []string{"1", "i", "-1", "-i"}
		rem := k % 4
		ans := answers[rem]
		p := generator.Problem{
			Question: fmt.Sprintf("Quanto vale \\(i^{%d}\\)?", k),
			Answer:   ans,
			Facts: map[string]string{
				"base":     "i",
				"exponent": strconv.Itoa(k),
				"value":    ans,
				"answer":   ans,
				"method":   fmt.Sprintf("The powers of i repeat with period 4; %d leaves remainder %d on division by 4.", k, rem),
			},
		}
		p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. As potências da unidade imaginária i se repetem periodicamente com período 4: i⁰ = 1, i¹ = i, i² = -1 e i³ = -i, logo iᵏ = i^(k mod 4).\n\nMeta 2: Substituir os parâmetros. Divida o expoente %d por 4 para determinar o resto: %d = 4(%d) + %d, obtendo resto %d.\n\nMeta 3: Calcular e simplificar. Calcule a potência periódica: i^{%d} = i^{%d} = %s.",
			k, k, k/4, rem, rem, k, rem, ans)
		return p
	}
	maxCoeff := mathutil.ScaleInt(ctx.Difficulty, 4, 12)
	a := 1 + rand.Intn(maxCoeff)
	b := 1 + rand.Intn(maxCoeff)
	re := a*a - b*b
	im := 2 * a * b
	ans := fmtComplex(re, im)
	zStr := fmtComplex(a, b)
	p := generator.Problem{
		Question: fmt.Sprintf("Quanto vale \\((%s)^2\\)?", zStr),
		Answer:   ans,
		Facts: map[string]string{
			"base":     zStr,
			"exponent": "2",
			"value":    ans,
			"answer":   ans,
			"method":   fmt.Sprintf("Expand the square: (a+bi)^2 = a^2 - b^2 + 2abi, so with a = %d and b = %d the real part is %d - %d and the imaginary part is %d.", a, b, a*a, b*b, im),
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Expanda o quadrado de um binômio complexo usando a identidade (a + bi)² = a² - b² + 2abi, obtida de i² = -1.\n\nMeta 2: Substituir os parâmetros. Substitua a = %d e b = %d na expansão: (%d)² - (%d)² + 2(%d)(%d)i.\n\nMeta 3: Calcular e simplificar. Calcule a parte real %d - %d = %d e a parte imaginária %d para obter %s.",
		a, b, a, b, a, b, a*a, b*b, re, im, ans)
	return p
}

// ----- 3. reciprocal -----

type reciprocalGen struct{}

func (g *reciprocalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxCoeff := mathutil.ScaleInt(ctx.Difficulty, 4, 10)
	a := 1 + rand.Intn(maxCoeff)
	b := 1 + rand.Intn(maxCoeff)
	den := a*a + b*b
	ans := complexFrac(a, den, -b, den)
	zStr := fmtComplex(a, b)
	conjStr := fmtComplex(a, -b)
	p := generator.Problem{
		Question: fmt.Sprintf("Escreva \\(\\dfrac{1}{%s}\\) na forma \\(a + bi\\).", zStr),
		Answer:   ans,
		Facts: map[string]string{
			"a":         strconv.Itoa(a),
			"b":         strconv.Itoa(b),
			"den":       strconv.Itoa(den),
			"z":         zStr,
			"conjugate": conjStr,
			"real_num":  strconv.Itoa(a),
			"imag_num":  strconv.Itoa(-b),
			"value":     ans,
			"answer":    ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Para escrever 1/z na forma cartesiana a + bi, multiplique o numerador e o denominador pelo conjugado z̄ = a - bi: 1/z = z̄ / |z|² = (a - bi) / (a² + b²).\n\nMeta 2: Substituir os parâmetros. Para z = %s, o conjugado é z̄ = %s e o módulo ao quadrado é |z|² = %d² + %d² = %d.\n\nMeta 3: Calcular e simplificar. Distribua o denominador e reduza as frações real e imaginária à forma irredutível para obter %s.",
		zStr, conjStr, a, b, den, ans)
	return p
}

// ----- 4. distance in the plane -----

type planeDistanceGen struct{}

func (g *planeDistanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxM := mathutil.ScaleInt(ctx.Difficulty, 3, 5)
	m := 2 + rand.Intn(maxM-1)
	n := 1 + rand.Intn(m-1)
	for gcdInt(m, n) > 1 || (m%2 == 1 && n%2 == 1) {
		m = 2 + rand.Intn(maxM-1)
		n = 1 + rand.Intn(m-1)
	}
	da := m*m - n*n
	db := 2 * m * n
	dc := m*m + n*n
	k := 1 + rand.Intn(mathutil.ScaleInt(ctx.Difficulty, 1, 2))
	da *= k
	db *= k
	dc *= k
	if rand.Intn(2) == 0 {
		da, db = db, da
	}
	if rand.Intn(2) == 0 {
		da = -da
	}
	if rand.Intn(2) == 0 {
		db = -db
	}
	coordSpan := mathutil.ScaleInt(ctx.Difficulty, 6, 15)
	r1 := rand.Intn(2*coordSpan+1) - coordSpan
	i1 := rand.Intn(2*coordSpan+1) - coordSpan
	r2, i2 := r1+da, i1+db
	z1Str := fmtComplex(r1, i1)
	z2Str := fmtComplex(r2, i2)
	q := fmt.Sprintf("Encontre a distância no plano complexo entre \\(%s\\) e \\(%s\\).",
		z1Str, z2Str)
	ans := strconv.Itoa(dc)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"z1":     z1Str,
			"z2":     z2Str,
			"dx":     strconv.Itoa(da),
			"dy":     strconv.Itoa(db),
			"value":  ans,
			"answer": ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. A distância entre dois pontos complexos z₁ = x₁ + y₁i e z₂ = x₂ + y₂i é o módulo da diferença: d = |z₂ - z₁| = √((x₂ - x₁)² + (y₂ - y₁)²).\n\nMeta 2: Substituir os parâmetros. Substitua as coordenadas para calcular as diferenças: Δx = %d - (%d) = %d e Δy = %d - (%d) = %d.\n\nMeta 3: Calcular e simplificar. Calcule a norma euclidiana: √((%d)² + (%d)²) = √(%d) = %d.",
		r2, r1, da, i2, i1, db, da, db, da*da+db*db, dc)
	return p
}

// ----- 5. loci -----

type lociGen struct{}

func (g *lociGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return lociProblem()
}

// ----- 6. argument arithmetic -----

type argArithmeticGen struct{}

func (g *argArithmeticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	step := 30
	if ctx.Difficulty > 0.6 {
		step = 5
	} else if ctx.Difficulty > 0.3 {
		step = 15
	}
	numSteps := 360 / step
	a1 := step * rand.Intn(numSteps)
	a2 := step * rand.Intn(numSteps)
	sum := (a1 + a2) % 360
	q := fmt.Sprintf("O número complexo z tem argumento %d° e w tem argumento %d°. Dê o argumento de \\(zw\\) em graus, no intervalo \\([0, 360)\\).", a1, a2)
	ans := strconv.Itoa(sum)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"a1":     strconv.Itoa(a1),
			"a2":     strconv.Itoa(a2),
			"sum":    strconv.Itoa(a1 + a2),
			"value":  ans,
			"answer": ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Ao multiplicar dois números complexos z e w, seus módulos se multiplicam e seus argumentos se somam módulo 360°: arg(zw) ≡ arg(z) + arg(w) (mod 360°).\n\nMeta 2: Substituir os parâmetros. Substitua os argumentos dados arg(z) = %d° e arg(w) = %d° para encontrar a soma bruta: %d° + %d° = %d°.\n\nMeta 3: Calcular e simplificar. Reduza módulo 360° para o intervalo padrão [0, 360)°: %d mod 360 = %d.",
		a1, a2, a1, a2, a1+a2, a1+a2, sum)
	return p
}

// ----- 7. linear equations -----

type complexEquationsGen struct{}

func (g *complexEquationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	coeffMax := mathutil.ScaleInt(ctx.Difficulty, 3, 6)
	rootMax := mathutil.ScaleInt(ctx.Difficulty, 3, 7)
	a := 1 + rand.Intn(coeffMax)
	b := 1 + rand.Intn(coeffMax)
	if rand.Intn(2) == 0 {
		b = -b
	}
	// Choose the answer first so the coefficient equation is exact. Resample a
	// zero root: "(2 + 3i)z = 0" has the answer 0 + 0i for every coefficient,
	// which tests nothing and prints an answer a learner reads as a typo.
	pr := rand.Intn(2*rootMax+1) - rootMax
	pi := rand.Intn(2*rootMax+1) - rootMax
	for pr == 0 && pi == 0 {
		pr = rand.Intn(2*rootMax+1) - rootMax
		pi = rand.Intn(2*rootMax+1) - rootMax
	}
	c := a*pr - b*pi
	d := a*pi + b*pr
	ans := fmtComplex(pr, pi)
	lhsStr := fmtComplex(a, b)
	rhsStr := fmtComplex(c, d)
	conjStr := fmtComplex(a, -b)
	den := a*a + b*b
	q := fmt.Sprintf("Resolva \\((%s)z = %s\\) para o número complexo z.", lhsStr, rhsStr)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"d":      strconv.Itoa(d),
			"lhs":    lhsStr,
			"rhs":    rhsStr,
			"re":     strconv.Itoa(pr),
			"im":     strconv.Itoa(pi),
			"value":  ans,
			"answer": ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Para resolver a equação linear complexa (a + bi)z = c + di, divida ambos os lados por (a + bi) multiplicando o numerador e o denominador pelo conjugado (a - bi): z = (c + di)(a - bi) / (a² + b²).\n\nMeta 2: Substituir os parâmetros. Com a + bi = %s e c + di = %s, o conjugado é %s e o módulo ao quadrado é %d² + (%d)² = %d.\n\nMeta 3: Calcular e simplificar. Expanda o numerador (%s)(%s) = %d + (%d)i e divida por %d para obter z = %s.",
		lhsStr, rhsStr, conjStr, a, b, den, rhsStr, conjStr, den*pr, den*pi, den, ans)
	return p
}

// ----- 8. conjugate roots -----

type conjugateRootsGen struct{}

func (g *conjugateRootsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return conjugateRootsProblem()
}

// ----- 9. trig from exponentials -----

// ----- 10. hyperbolic on imaginary arguments -----

// ----- 11. complex geometric series -----

type complexSeriesGen struct{}

func (g *complexSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The answer is determined by k alone, so the number of distinct answers is
	// the size of this range. It used to stop at 8, which left the series as one
	// of the few concepts a learner could meet twice.
	maxK := mathutil.ScaleInt(ctx.Difficulty, 6, 14)
	k := 2 + rand.Intn(maxK-1) // ratio i/k, modulus 1/k < 1
	den := k*k + 1
	reN := k * k
	imN := k
	ans := complexFrac(reN, den, imN, den)
	r := fmt.Sprintf("i/%d", k)
	q := fmt.Sprintf("A série \\(1 + r + r^2 + \\cdots\\) tem razão \\(r = %s\\). Encontre sua soma como um número complexo.", r)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"k":        strconv.Itoa(k),
			"ratio":    r,
			"den":      strconv.Itoa(den),
			"real_num": strconv.Itoa(reN),
			"imag_num": strconv.Itoa(imN),
			"value":    ans,
			"answer":   ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Uma série geométrica infinita 1 + r + r² + ⋯ com razão complexa |r| < 1 converge para S = 1 / (1 - r).\n\nMeta 2: Substituir os parâmetros. Para a razão r = %s, o módulo é |r| = 1/%d < 1, logo S = 1 / (1 - i/%d) = %d / (%d - i).\n\nMeta 3: Calcular e simplificar. Multiplique o numerador e o denominador pelo conjugado (%d + i): S = %d(%d + i) / (%d² + 1²) = (%d + %di)/%d = %s.",
		r, k, k, k, k, k, k, k, k, reN, imN, den, ans)
	return p
}

// ----- 12. Mobius fixed points -----

type mobiusFixedGen struct{}

func (g *mobiusFixedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 3, 7)
	c := 1 + rand.Intn(mathutil.ScaleInt(ctx.Difficulty, 1, 2))
	rootA := rand.Intn(2*span+1) - span
	rootB := rand.Intn(2*span+1) - span
	for rootB == rootA {
		rootB = rand.Intn(2*span+1) - span
	}
	a := rand.Intn(2*span+1) - span
	b := -c * rootA * rootB // fixes the constant term of cz^2 + (d-a)z - b = 0
	d := a - c*(rootA+rootB)
	for a*d-b*c == 0 { // degenerate maps are not Mobius transformations
		a++
		d = a - c*(rootA+rootB)
	}
	lo, hi := rootA, rootB
	if lo > hi {
		lo, hi = hi, lo
	}
	ans := strconv.Itoa(hi)
	question := fmt.Sprintf("A transformação de Moebius é \\(f(z) = \\dfrac{%dz %s}{%dz %s}\\). Seus pontos fixos resolvem \\(z = f(z)\\). Dê o ponto fixo com a maior parte real.",
		a, signed(b), c, signed(d))
	pb := generator.Problem{
		Question: question,
		Answer:   ans,
		Facts: map[string]string{
			"a":      strconv.Itoa(a),
			"b":      strconv.Itoa(b),
			"c":      strconv.Itoa(c),
			"d":      strconv.Itoa(d),
			"fz":     fmt.Sprintf("(%dz %s)/(%dz %s)", a, signed(b), c, signed(d)),
			"root1":  strconv.Itoa(lo),
			"root2":  strconv.Itoa(hi),
			"value":  ans,
			"answer": ans,
		},
	}
	pb.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Um ponto fixo da transformação de Möbius f(z) = (az + b)/(cz + d) satisfaz z = f(z), o que, por multiplicação cruzada, leva a cz² + (d - a)z - b = 0.\n\nMeta 2: Substituir os parâmetros. Substitua os coeficientes a = %d, b = %d, c = %d e d = %d para formar %dz² %sz %s = 0, cujas raízes são z₁ = %d e z₂ = %d.\n\nMeta 3: Calcular e simplificar. Compare as raízes reais: o maior ponto fixo é %d.",
		a, b, c, d, c, signed(d-a), signed(-b), lo, hi, hi)
	return pb
}

// ----- 13. residue at a simple pole -----

type simpleResidueGen struct{}

func (g *simpleResidueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 3, 7)
	a := 1 + rand.Intn(mathutil.ScaleInt(ctx.Difficulty, 3, 6))
	p := rand.Intn(2*span+1) - span
	q := 1 + rand.Intn(span)
	u := rand.Intn(2*span+1) - span
	v := rand.Intn(2*span+1) - span
	z0 := fmtComplex(p, q)
	re := a*p + u
	im := a*q + v
	ans := fmtComplex(re, im)
	q2 := fmt.Sprintf("A função é \\(f(z) = \\dfrac{%dz %s}{z - (%s)}\\). Encontre o resíduo de f em \\(z = %s\\).",
		a, fmtSignedComplex(u, v), z0, z0)
	pb := generator.Problem{
		Question: q2,
		Answer:   ans,
		Facts: map[string]string{
			"a":        strconv.Itoa(a),
			"z0":       z0,
			"constant": fmtSignedComplex(u, v),
			"fz":       fmt.Sprintf("(%dz %s)/(z - (%s))", a, fmtSignedComplex(u, v), z0),
			"real":     strconv.Itoa(re),
			"imag":     strconv.Itoa(im),
			"value":    ans,
			"answer":   ans,
		},
	}
	pb.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Em um polo simples z₀, o resíduo de f(z) = g(z)/(z - z₀) é dado por Res(f, z₀) = lim_{z → z₀} (z - z₀)f(z) = g(z₀).\n\nMeta 2: Substituir os parâmetros. Aqui g(z) = %dz %s, onde o polo está localizado em z₀ = %s.\n\nMeta 3: Calcular e simplificar. Calcule o numerador em z₀: %d(%s) %s = %s.",
		a, fmtSignedComplex(u, v), z0, a, z0, fmtSignedComplex(u, v), ans)
	return pb
}

// fmtSignedComplex renders a complex constant with an explicit leading sign, for use inside a sum.
func fmtSignedComplex(r, i int) string {
	if i >= 0 {
		return fmt.Sprintf("%s + %di", signed(r), i)
	}
	return fmt.Sprintf("%s - %di", signed(r), -i)
}

// ----- 14. cross ratio -----

type crossRatioGen struct{}

func (g *crossRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	z1 := rand.Intn(span) - span/2
	gap1 := 1 + rand.Intn(span)
	gap2 := 1 + rand.Intn(span)
	gap3 := 1 + rand.Intn(span)
	z2 := z1 + gap1
	z3 := z2 + gap2
	z4 := z3 + gap3
	num := (z3 - z1) * (z4 - z2)
	den := (z3 - z2) * (z4 - z1)
	ans := fracStr(num, den)
	q := fmt.Sprintf("Para os pontos reais \\(z_1 = %d\\), \\(z_2 = %d\\), \\(z_3 = %d\\) e \\(z_4 = %d\\), calcule a razão cruzada \\(\\dfrac{(z_3 - z_1)(z_4 - z_2)}{(z_3 - z_2)(z_4 - z_1)}\\).",
		z1, z2, z3, z4)
	p := generator.Problem{
		Question: q,
		Answer:   ans,
		Facts: map[string]string{
			"z1":          strconv.Itoa(z1),
			"z2":          strconv.Itoa(z2),
			"z3":          strconv.Itoa(z3),
			"z4":          strconv.Itoa(z4),
			"numerator":   strconv.Itoa(num),
			"denominator": strconv.Itoa(den),
			"value":       ans,
			"answer":      ans,
		},
	}
	p.Explanation = fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. A razão cruzada (z₁, z₂; z₃, z₄) é definida como (z₃ - z₁)(z₄ - z₂) / ((z₃ - z₂)(z₄ - z₁)).\n\nMeta 2: Substituir os parâmetros. Substitua os pontos dados: o numerador é (%d - %d)(%d - %d) = (%d)(%d) = %d, enquanto o denominador é (%d - %d)(%d - %d) = (%d)(%d) = %d.\n\nMeta 3: Calcular e simplificar. Divida os termos e reduza a fração à forma irredutível: %d/%d = %s.",
		z3, z1, z4, z2, z3-z1, z4-z2, num, z3, z2, z4, z1, z3-z2, z4-z1, den, num, den, ans)
	return p
}

// ----- 15. open and closed sets -----

type openSetGen struct{}

func (g *openSetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return openSetsProblem()
}

// ----- 16. domains -----

type domainGen struct{}

func (g *domainGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return domainProblem()
}
