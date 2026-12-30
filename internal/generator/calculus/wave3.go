package calculus

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// ---------------------------------------------------------------------------
// Shared exact-arithmetic helpers for the Wave 2 Calculus II batch.
//
// The answers here are integers or reduced fractions. A small rational type
// keeps the generator and its explanation from rounding, and the test rebuilds
// the same value through math/big.Rat rather than through this type.
// ---------------------------------------------------------------------------

type w3Frac struct {
	num int
	den int
}

func w3AbsInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func w3MakeFrac(num, den int) w3Frac {
	if den == 0 {
		return w3Frac{num: 0, den: 1}
	}
	if den < 0 {
		num, den = -num, -den
	}
	g := mathutil.GCD(w3AbsInt(num), den)
	if g == 0 {
		g = 1
	}
	return w3Frac{num: num / g, den: den / g}
}

func (f w3Frac) add(o w3Frac) w3Frac {
	return w3MakeFrac(f.num*o.den+o.num*f.den, f.den*o.den)
}

func (f w3Frac) sub(o w3Frac) w3Frac {
	return w3MakeFrac(f.num*o.den-o.num*f.den, f.den*o.den)
}

func (f w3Frac) mul(o w3Frac) w3Frac {
	return w3MakeFrac(f.num*o.num, f.den*o.den)
}

func (f w3Frac) div(o w3Frac) w3Frac {
	return w3MakeFrac(f.num*o.den, f.den*o.num)
}

func (f w3Frac) String() string {
	if f.den == 1 {
		return strconv.Itoa(f.num)
	}
	return fmt.Sprintf("%d/%d", f.num, f.den)
}

func w3FracTex(num, den int) string {
	f := w3MakeFrac(num, den)
	if f.den == 1 {
		return strconv.Itoa(f.num)
	}
	return fmt.Sprintf("\\frac{%d}{%d}", f.num, f.den)
}

func w3Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	res := 1
	for i := 1; i <= k; i++ {
		res = res * (n - k + i) / i
	}
	return res
}

func w3Factorial(n int) int {
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
	}
	return res
}

func w3Fixed(x float64, places int) string {
	return strconv.FormatFloat(x, 'f', places, 64)
}

func w3Round(x float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(x*scale) / scale
}

func w3FloatFactorial(n int) float64 {
	res := 1.0
	for i := 2; i <= n; i++ {
		res *= float64(i)
	}
	return res
}

// w3FresnelSeries sums the Maclaurin series of the Fresnel cosine or sine
// integral. The caller states that the answer is an approximation and how many
// terms were used.
func w3FresnelSeries(x float64, sine bool) float64 {
	sum := 0.0
	sign := 1.0
	for n := 0; n < 30; n++ {
		var term float64
		if sine {
			term = sign * math.Pow(math.Pi/2, float64(2*n+1)) * math.Pow(x, float64(4*n+3)) /
				(w3FloatFactorial(2*n+1) * float64(4*n+3))
		} else {
			term = sign * math.Pow(math.Pi/2, float64(2*n)) * math.Pow(x, float64(4*n+1)) /
				(w3FloatFactorial(2*n) * float64(4*n+1))
		}
		sum += term
		sign = -sign
	}
	return sum
}

func w3EllipticCoefficient(n int) float64 {
	num := w3FloatFactorial(2 * n)
	den := math.Pow(2, float64(2*n)) * math.Pow(w3FloatFactorial(n), 2)
	a := num / den
	return a * a
}

func w3EllipticK(k float64) float64 {
	sum := 0.0
	for n := 0; n < 30; n++ {
		sum += w3EllipticCoefficient(n) * math.Pow(k, float64(2*n))
	}
	return math.Pi / 2 * sum
}

func w3EllipticE(k float64) float64 {
	sum := 1.0
	for n := 1; n < 30; n++ {
		sum -= w3EllipticCoefficient(n) * math.Pow(k, float64(2*n)) / float64(2*n-1)
	}
	return math.Pi / 2 * sum
}

func w3AGM(a, b float64) float64 {
	for i := 0; i < 100; i++ {
		nextA := (a + b) / 2
		nextB := math.Sqrt(a * b)
		if math.Abs(nextA-nextB) < 1e-15 {
			return (nextA + nextB) / 2
		}
		a, b = nextA, nextB
	}
	return (a + b) / 2
}

func w3Choice(kp int, question, correct, wrong, explanation string, facts map[string]string) generator.Problem {
	p := generator.MultipleChoice(question, correct, wrong)
	p.Explanation = explanation
	p.Facts = facts
	p.KPOrdinal = kp
	return p
}

// ---------------------------------------------------------------------------
// Cauchy condensation test
// ---------------------------------------------------------------------------

type w3CauchyCondensationGen struct{}

func (g *w3CauchyCondensationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	p := rand.Intn(30) + 2 // 2..31
	switch kp {
	case 1:
		exponent := 1 - p
		question := fmt.Sprintf("Para \\(a_n=1/n^{%d}\\), a condensação de Cauchy dá o termo \\(b_n=2^n a_{2^n}=2^{k n}\\). Qual é \\(k\\)?", p)
		explanation := fmt.Sprintf("Substitua \\(a_{2^n}=1/(2^n)^{%d}=2^{-%d n}\\). Então \\(b_n=2^n\\cdot2^{-%d n}=2^{%d n}\\), logo \\(k=%d\\).", p, p, p, 1-p, 1-p)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(exponent),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "exponent": strconv.Itoa(exponent)},
			KPOrdinal:   kp,
		}
	case 2:
		m := mathutil.IntPow(2, p-1)
		question := fmt.Sprintf("Para \\(a_n=1/n^{%d}\\), a série condensada é geométrica com razão \\(1/m\\). Qual é \\(m\\)?", p)
		explanation := fmt.Sprintf("O termo condensado é \\(2^n a_{2^n}=2^n/2^{%d n}=2^{%d n}\\), cuja razão é \\(2^{%d}=1/%d\\). Portanto \\(m=%d\\).", p, 1-p, 1-p, m, m)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(m),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "ratio_denominator": strconv.Itoa(m)},
			KPOrdinal:   kp,
		}
	default:
		num := mathutil.IntPow(2, p-1)
		den := num - 1
		sum := w3MakeFrac(num, den)
		question := fmt.Sprintf("Para \\(a_n=1/n^{%d}\\), a série condensada é geométrica. Qual é a sua soma \\(S\\)? (informe uma fração ou um inteiro)", p)
		explanation := fmt.Sprintf("O primeiro termo condensado é \\(b_0=a_1=1\\) e a razão é \\(r=2^{%d}=1/%d\\). A soma geométrica é \\(1/(1-r)=%s\\).", 1-p, num, sum.String())
		return generator.Problem{
			Question:    question,
			Answer:      sum.String(),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "numerator": strconv.Itoa(num), "denominator": strconv.Itoa(den)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Raabe's test
// ---------------------------------------------------------------------------

type w3RaabeGen struct{}

func (g *w3RaabeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		p := rand.Intn(20) + 1
		question := fmt.Sprintf("Aplique o teste de Raabe à série de termos positivos com \\(a_n=1/n^{%d}\\) e calcule o limite \\(L=\\lim_{n\\to\\infty} n(1-a_{n+1}/a_n)\\).", p)
		explanation := fmt.Sprintf("\\(a_{n+1}/a_n=(n/(n+1))^{%d}=(1+1/n)^{-%d}=1-%d/n+O(1/n^2)\\). Assim \\(n(1-a_{n+1}/a_n)\\to %d\\), logo \\(L=%d\\).", p, p, p, p, p)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(p),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "q": "0"},
			KPOrdinal:   kp,
		}
	case 2:
		p := rand.Intn(5) + 2
		q := rand.Intn(2)
		limit := p - q
		term := fmt.Sprintf("1/n^{%d}", p)
		if q == 1 {
			term = fmt.Sprintf("(n+1)/n^{%d}", p)
		}
		question := fmt.Sprintf("Para a série de termos positivos com \\(a_n=%s\\), calcule o limite de Raabe \\(L=\\lim_{n\\to\\infty} n(1-a_{n+1}/a_n)\\).", term)
		explanation := fmt.Sprintf("\\(a_{n+1}/a_n=(1+1/n)^{-%d}\\), então \\(n(1-a_{n+1}/a_n)\\to %d\\). Portanto \\(L=%d\\).", p, p, limit)
		if q == 1 {
			explanation = fmt.Sprintf("Escreva \\(a_n=(n+1)/n^{%d}\\). Então \\(a_{n+1}/a_n=\\frac{n+2}{n+1}(1+1/n)^{-%d}=1-%d/n+O(1/n^2)\\), logo \\(n(1-a_{n+1}/a_n)\\to %d\\). Portanto \\(L=%d\\).", p, p, p-1, limit, limit)
		}
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(q), "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	default:
		p := rand.Intn(20)
		limit := p + 1
		question := fmt.Sprintf("Para a série de termos positivos com \\(a_n=1/(n^{%d}(n+1))\\), calcule o limite de Raabe \\(L=\\lim_{n\\to\\infty} n(1-a_{n+1}/a_n)\\).", p)
		explanation := fmt.Sprintf("\\(a_{n+1}/a_n=(1+1/n)^{%d}(n+1)/(n+2)\\). O primeiro fator contribui com \\(%d/n\\) e o segundo com \\(1/n\\), então \\(L=%d+1=%d\\).", p, p, p, limit)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Bertrand's test
// ---------------------------------------------------------------------------

type w3BertrandGen struct{}

func (g *w3BertrandGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		p := rand.Intn(20) + 1
		question := fmt.Sprintf("Para \\(a_n=1/(n(\\ln n)^{%d})\\) e \\(n\\ge2\\), calcule o limite de Bertrand \\(L=\\lim_{n\\to\\infty}\\ln n\\,[n(1-a_{n+1}/a_n)-1]\\).", p)
		explanation := fmt.Sprintf("Expandir \\(a_{n+1}/a_n\\) dá \\(n(1-a_{n+1}/a_n)=1+%d/\\ln n+O(1/n)\\). Subtrair 1 e multiplicar por \\(\\ln n\\) deixa %d, logo \\(L=%d\\).", p, p, p)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(p),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "form": "log_denominator"},
			KPOrdinal:   kp,
		}
	case 2:
		p := rand.Intn(20) + 1
		limit := -p
		question := fmt.Sprintf("Para \\(a_n=(\\ln n)^{%d}/n\\) e \\(n\\ge2\\), calcule o limite de Bertrand \\(L=\\lim_{n\\to\\infty}\\ln n\\,[n(1-a_{n+1}/a_n)-1]\\).", p)
		explanation := fmt.Sprintf("Aqui \\(n(1-a_{n+1}/a_n)=1-%d/\\ln n+O(1/n)\\). Subtrair 1 e multiplicar por \\(\\ln n\\) dá \\(-%d\\), logo \\(L=%d\\).", p, p, limit)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "form": "log_numerator", "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	default:
		p := rand.Intn(5) + 1
		c := rand.Intn(3) + 2
		question := fmt.Sprintf("Para \\(a_n=%d/(n(\\ln n)^{%d})\\) e \\(n\\ge2\\), calcule o limite de Bertrand \\(L=\\lim_{n\\to\\infty}\\ln n\\,[n(1-a_{n+1}/a_n)-1]\\).", c, p)
		explanation := fmt.Sprintf("O fator constante %d se cancela em \\(a_{n+1}/a_n\\). O denominador logarítmico contribui com \\(%d/\\ln n\\) em \\(n(1-a_{n+1}/a_n)\\), então após subtrair 1 e multiplicar por \\(\\ln n\\) o limite é %d.", c, p, p)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(p),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "c": strconv.Itoa(c), "form": "scaled_log_denominator"},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Kummer's test
// ---------------------------------------------------------------------------

type w3KummerGen struct{}

func (g *w3KummerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		p := rand.Intn(5) + 2
		c := rand.Intn(4) + 1
		limit := c * (p - 1)
		bn := fmt.Sprintf("%dn", c)
		if c == 1 {
			bn = "n"
		}
		question := fmt.Sprintf("O teste de Kummer usa \\(b_n=%s\\) e \\(a_n=1/n^{%d}\\). Calcule \\(L=\\lim_{n\\to\\infty}(b_n a_n/a_{n+1}-b_{n+1})\\).", bn, p)
		explanation := fmt.Sprintf("\\(b_n a_n/a_{n+1}=%s(1+1/n)^{%d}=%s+%d+O(1/n)\\), enquanto \\(b_{n+1}=%s+%d\\). A diferença tende a \\(%d(%d-1)=%d\\).", bn, p, bn, c*p, bn, c, c, p, limit)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "c": strconv.Itoa(c), "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	case 2:
		p := rand.Intn(5) + 2
		c := rand.Intn(3) + 2
		limit := c * (p - 1)
		question := fmt.Sprintf("O teste de Kummer usa \\(b_n=%dn\\ln n\\) e \\(a_n=1/(n(\\ln n)^{%d})\\). Calcule \\(L=\\lim_{n\\to\\infty}(b_n a_n/a_{n+1}-b_{n+1})\\).", c, p)
		explanation := fmt.Sprintf("\\(a_n/a_{n+1}=(1+1/n)(\\ln(n+1)/\\ln n)^{%d}=1+1/n+%d/(n\\ln n)+O(1/n^2)\\). Multiplicar por \\(%dn\\ln n\\) e subtrair \\(%d(n+1)\\ln(n+1)\\) deixa \\(%d(%d-1)=%d\\).", p, p, c, c, c, p, limit)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "c": strconv.Itoa(c), "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	default:
		p := rand.Intn(5) + 2
		c := rand.Intn(3) + 2
		limit := c * p
		question := fmt.Sprintf("O teste de Kummer usa \\(b_n=%dn\\) e \\(a_n=1/(n^{%d}(n+1))\\). Calcule \\(L=\\lim_{n\\to\\infty}(b_n a_n/a_{n+1}-b_{n+1})\\).", c, p)
		explanation := fmt.Sprintf("\\(a_n/a_{n+1}=\\frac{n+2}{n}(1+1/n)^{%d-1}=1+%d/n+O(1/n^2)\\). Multiplicando por \\(%dn\\) e subtraindo \\(%d(n+1)\\), resta \\(%d\\cdot%d=%d\\).", p, p+1, c, c, c, p, limit)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(limit),
			Explanation: explanation,
			Facts:       map[string]string{"p": strconv.Itoa(p), "c": strconv.Itoa(c), "limit": strconv.Itoa(limit)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Gauss's test
// ---------------------------------------------------------------------------

type w3GaussGen struct{}

func (g *w3GaussGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		p := rand.Intn(30) + 1
		question := fmt.Sprintf("O teste de Gauss escreve \\(a_n/a_{n+1}=1+h/n+O(1/n^2)\\). Para \\(a_n=1/n^{%d}\\), qual é \\(h\\)?", p)
		explanation := fmt.Sprintf("\\(a_n/a_{n+1}=(1+1/n)^{%d}=1+%d/n+O(1/n^2)\\), logo \\(h=%d\\).", p, p, p)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(p),
			Explanation: explanation,
			Facts:       map[string]string{"h": strconv.Itoa(p), "p": strconv.Itoa(p), "form": "power"},
			KPOrdinal:   kp,
		}
	case 2:
		alpha := rand.Intn(5) + 1
		h := rand.Intn(5) + 1
		beta := alpha + h
		question := fmt.Sprintf("Para \\(a_n=\\Gamma(n+%d)/\\Gamma(n+%d)\\), o teste de Gauss escreve \\(a_n/a_{n+1}=1+h/n+O(1/n^2)\\). Qual é \\(h\\)?", alpha, beta)
		explanation := fmt.Sprintf("\\(a_n/a_{n+1}=(n+%d)/(n+%d)=1+%d/(n+%d)=1+%d/n+O(1/n^2)\\), logo \\(h=%d\\).", beta, alpha, beta-alpha, alpha, h, h)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(h),
			Explanation: explanation,
			Facts:       map[string]string{"alpha": strconv.Itoa(alpha), "beta": strconv.Itoa(beta), "h": strconv.Itoa(h), "form": "gamma_ratio"},
			KPOrdinal:   kp,
		}
	default:
		d := rand.Intn(5) + 2
		alpha := rand.Intn(5) + 1
		h := d - 1
		question := fmt.Sprintf("Para \\(a_n=(n+%d)/(n+1)^{%d}\\), o teste de Gauss escreve \\(a_n/a_{n+1}=1+h/n+O(1/n^2)\\). Qual é \\(h\\)?", alpha, d)
		explanation := fmt.Sprintf("O numerador contribui com \\(-1/n\\) para o logaritmo da razão e o denominador contribui com \\(%d/n\\), então o coeficiente de \\(1/n\\) é \\(%d-1=%d\\).", d, d, h)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(h),
			Explanation: explanation,
			Facts:       map[string]string{"d": strconv.Itoa(d), "alpha": strconv.Itoa(alpha), "h": strconv.Itoa(h), "form": "rational"},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Abel's test
// ---------------------------------------------------------------------------

type w3AbelGen struct{}

func (g *w3AbelGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		factors := []string{
			"1/n", "1/\\sqrt{n}", "1/(n+1)", "e^{-n}", "1/(n^2+1)", "2^{-n}", "1/(n+3)",
		}
		b := factors[rand.Intn(len(factors))]
		question := fmt.Sprintf("Suponha que \\(\\sum a_n\\) converge e \\(b_n=%s\\), que é limitada e monótona. O que você pode concluir sobre \\(\\sum a_n b_n\\)?", b)
		explanation := "O teste de Abel se aplica: uma série convergente multiplicada termo a termo por um fator limitado e monótono ainda converge."
		return w3Choice(kp, question, "converges", "diverges", explanation, map[string]string{
			"a_converges": "1", "b_bounded": "1", "b_monotone": "1", "b_form": b,
		})
	case 2:
		factors := []string{
			"1+1/n", "3-1/n", "2+1/n^2", "1+1/\\sqrt{n}", "4-1/n^2", "5-2/n",
			"6-1/n^3", "2-1/(n+1)", "7-3/n",
		}
		b := factors[rand.Intn(len(factors))]
		question := fmt.Sprintf("Suponha que \\(\\sum a_n\\) converge e \\(b_n=%s\\), que é limitada e monótona. O que você pode concluir sobre \\(\\sum a_n b_n\\)?", b)
		explanation := "Um fator limitado e monótono não precisa tender a zero. O teste de Abel ainda se aplica, pois apenas a limitação e a monotonicidade são exigidas, então a série produto converge."
		return w3Choice(kp, question, "converges", "diverges", explanation, map[string]string{
			"a_converges": "1", "b_bounded": "1", "b_monotone": "1", "b_form": b,
		})
	default:
		type factor struct {
			text     string
			bounded  bool
			monotone bool
		}
		factors := []factor{
			{"1/n", true, true},
			{"n", false, true},
			{"(-1)^n", true, false},
			{"\\sin n", true, false},
			{"1+1/n", true, true},
			{"\\arctan n", true, true},
			{"(-1)^n/n", true, false},
			{"n/(n+1)", true, true},
			{"1/n^2", true, true},
			{"(-1)^n n", false, false},
		}
		f := factors[rand.Intn(len(factors))]
		correct := "não"
		if f.bounded && f.monotone {
			correct = "sim"
		}
		question := fmt.Sprintf("\\(b_n=%s\\) é limitada e monótona para \\(n\\ge1\\)?", f.text)
		explanation := "O teste de Abel precisa das duas propriedades. Um fator que é ilimitado, ou que muda de direção, não satisfaz a hipótese."
		if correct == "yes" {
			explanation = "A sequência permanece dentro de um intervalo finito e se move em uma única direção, então é limitada e monótona e o teste de Abel se aplica."
		}
		bounded := "0"
		if f.bounded {
			bounded = "1"
		}
		monotone := "0"
		if f.monotone {
			monotone = "1"
		}
		return w3Choice(kp, question, correct, map[string]string{"yes": "não", "no": "sim"}[correct], explanation, map[string]string{
			"b_form": f.text, "bounded": bounded, "monotone": monotone,
		})
	}
}

// ---------------------------------------------------------------------------
// Uniform convergence
// ---------------------------------------------------------------------------

type w3UniformConvergenceGen struct{}

func (g *w3UniformConvergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		type seqCase struct {
			fn       string
			interval string
			sup      string
		}
		cases := []seqCase{
			{"x^n", "[0,1]", "1"},
			{"x^n", "[0,1/2]", "0"},
			{"x^n", "[0,1/3]", "0"},
			{"x^n", "[0,3/4]", "0"},
			{"x/n", "[0,1]", "0"},
			{"x/n", "[0,\\infty)", "inf"},
			{"\\sin(x)/n", "\\mathbb{R}", "0"},
			{"\\cos(x)/n", "[0,1]", "0"},
			{"\\sin(nx)/n", "\\mathbb{R}", "0"},
			{"x/(1+nx)", "[0,1]", "0"},
			{"1/(1+nx)", "(0,1]", "1"},
		}
		c := cases[rand.Intn(len(cases))]
		correct := "não"
		if c.sup == "0" {
			correct = "sim"
		}
		question := fmt.Sprintf("\\(f_n(x)=%s\\) converge uniformemente em \\(%s\\)? Digite sim ou não.", c.fn, c.interval)
		explanation := fmt.Sprintf("O supremo de \\(|f_n(x)-f(x)|\\) no intervalo se comporta como %s. A convergência uniforme exige que esse supremo tenda a 0, então a resposta é %s.", c.sup, correct)
		return w3Choice(kp, question, correct, map[string]string{"yes": "não", "no": "sim"}[correct], explanation, map[string]string{
			"sup_limit": c.sup, "fn": c.fn, "interval": c.interval,
		})
	case 2:
		type seriesCase struct {
			id       string
			series   string
			interval string
			uniform  string
		}
		cases := []seriesCase{
			{"power_half", "\\sum_{n=0}^{\\infty} x^n", "[0,1/2]", "1"},
			{"power_third", "\\sum_{n=0}^{\\infty} x^n", "[0,1/3]", "1"},
			{"power_unit", "\\sum_{n=0}^{\\infty} x^n", "[0,1)", "0"},
			{"p2", "\\sum_{n=1}^{\\infty} x^n/n^2", "[0,1]", "1"},
			{"harmonic_open", "\\sum_{n=1}^{\\infty} x^n/n", "[0,1)", "0"},
			{"alt_harmonic", "\\sum_{n=1}^{\\infty} (-1)^n x^n/n", "[0,1]", "1"},
			{"p3", "\\sum_{n=1}^{\\infty} x^n/n^3", "[0,1]", "1"},
			{"p4", "\\sum_{n=1}^{\\infty} x^n/n^4", "[0,1]", "1"},
		}
		c := cases[rand.Intn(len(cases))]
		correct := "não"
		if c.uniform == "1" {
			correct = "sim"
		}
		question := fmt.Sprintf("\\(%s\\) converge uniformemente em \\(%s\\)? Digite sim ou não.", c.series, c.interval)
		explanation := ""
		switch c.id {
		case "power_half", "power_third":
			explanation = "Neste intervalo \\(|x|\\) é limitado abaixo de 1, então o resto geométrico é limitado por uma constante vezes a potência correspondente do extremo. A cota é independente de \\(x\\) e tende a 0."
		case "power_unit":
			explanation = "Em \\([0,1)\\) a soma geométrica é \\(1/(1-x)\\), que é ilimitada quando \\(x\\) se aproxima de 1. A convergência uniforme forçaria uma soma limitada, então a convergência não é uniforme."
		case "harmonic_open":
			explanation = "A soma se comporta como \\(-\\ln(1-x)\\), que é ilimitada quando \\(x\\) se aproxima de 1. A convergência uniforme manteria a soma limitada, então a convergência não é uniforme."
		case "alt_harmonic":
			explanation = "Para cada \\(x\\in[0,1]\\) a série alternada tem termos decrescentes. Seu resto é no máximo o primeiro termo omitido, \\(x^{n+1}/(n+1)\\le 1/(n+1)\\), uma cota independente de \\(x\\) que tende a 0."
		default:
			explanation = "Para todo \\(x\\in[0,1]\\) os termos satisfazem \\(|x^n/n^p|\\le 1/n^p\\), e \\(\\sum 1/n^p\\) converge. O teste M de Weierstrass, portanto, se aplica."
		}
		explanation += fmt.Sprintf(" A resposta é %s.", correct)
		return w3Choice(kp, question, correct, map[string]string{"yes": "não", "no": "sim"}[correct], explanation, map[string]string{
			"kind": c.id, "interval": c.interval,
		})
	default:
		bounds := []string{"1/n^2", "1/2^n", "1/n^3", "1/(n^2+1)", "1/n!", "1/3^n", "1/n^4", "1/4^n", "1/(n^2+n)"}
		m := bounds[rand.Intn(len(bounds))]
		question := fmt.Sprintf("Uma série \\(\\sum f_n\\) em um conjunto satisfaz \\(|f_n(x)|\\le M_n=%s\\) para todo \\(n\\) e \\(x\\). A série converge uniformemente no conjunto? Digite sim ou não.", m)
		explanation := "A série limitante é convergente, então o teste M de Weierstrass se aplica e a série converge uniformemente."
		return w3Choice(kp, question, "sim", "não", explanation, map[string]string{
			"m_series": m, "m_converges": "1",
		})
	}
}

// ---------------------------------------------------------------------------
// Euler's transformation of series
// ---------------------------------------------------------------------------

type w3EulerTransformGen struct{}

func (g *w3EulerTransformGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		type ratio struct{ num, den int }
		ratios := []ratio{{1, 2}, {1, 3}, {2, 3}, {1, 4}, {3, 4}}
		r := ratios[rand.Intn(len(ratios))]
		k := rand.Intn(3)
		coef := w3MakeFrac(mathutil.IntPow(r.den-r.num, k), mathutil.IntPow(r.den, k)*mathutil.IntPow(2, k+1))
		question := fmt.Sprintf("A transformação de Euler escreve \\(\\sum_{n\\ge0}(-1)^n a_n=\\sum_{k\\ge0}c_k\\). Para \\(a_n=(%s)^n\\), qual é \\(c_{%d}\\)?", w3FracTex(r.num, r.den), k)
		explanation := fmt.Sprintf("Para um termo geométrico, \\(\\Delta^k a_0=(1-r)^k\\), logo \\(c_k=(1-r)^k/2^{k+1}\\). Com \\(r=%s\\) e \\(k=%d\\), \\(c_k=%s\\).", w3FracTex(r.num, r.den), k, coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"r_num": strconv.Itoa(r.num), "r_den": strconv.Itoa(r.den), "k": strconv.Itoa(k)},
			KPOrdinal:   kp,
		}
	case 2:
		type ratio struct{ num, den int }
		ratios := []ratio{{1, 2}, {1, 3}, {2, 3}, {1, 4}, {3, 4}, {1, 5}}
		r := ratios[rand.Intn(len(ratios))]
		sum := w3MakeFrac(r.den, r.den+r.num)
		question := fmt.Sprintf("Para \\(a_n=(%s)^n\\), a transformação de Euler soma \\(1/(1+r)\\). Qual é a soma?", w3FracTex(r.num, r.den))
		explanation := fmt.Sprintf("A série geométrica transformada tem razão \\((1-r)/2=%s\\), então sua soma é \\(1/(1-(1-r)/2)=1/(1+r)=%s\\).", w3FracTex(r.den-r.num, 2*r.den), sum.String())
		return generator.Problem{
			Question:    question,
			Answer:      sum.String(),
			Explanation: explanation,
			Facts:       map[string]string{"r_num": strconv.Itoa(r.num), "r_den": strconv.Itoa(r.den)},
			KPOrdinal:   kp,
		}
	default:
		k := rand.Intn(30)
		coef := w3MakeFrac(1, (k+1)*mathutil.IntPow(2, k+1))
		question := fmt.Sprintf("Para a série harmônica alternada \\(\\sum_{n\\ge0}(-1)^n/(n+1)\\), a transformação de Euler dá \\(c_k=1/((k+1)2^{k+1})\\). Qual é \\(c_{%d}\\)?", k)
		explanation := fmt.Sprintf("As diferenças finitas progressivas de \\(a_n=1/(n+1)\\) são \\(\\Delta^k a_0=1/(k+1)\\). Dividindo por \\(2^{k+1}\\): \\(c_k=1/((k+1)2^{k+1})=%s\\).", coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"k": strconv.Itoa(k)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Integrating power series
// ---------------------------------------------------------------------------

type w3PowerIntegrationGen struct{}

func (g *w3PowerIntegrationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		n := rand.Intn(5) + 1
		k := rand.Intn(4) + 1
		c := k * (n + 1)
		question := fmt.Sprintf("Uma série de potências \\(\\sum a_m x^m\\) tem \\(a_{%d}=%d\\). A integração termo a termo dá o coeficiente de \\(x^{%d}\\) igual a \\(k\\). Qual é \\(k\\)?", n, c, n+1)
		explanation := fmt.Sprintf("\\(\\int a_n x^n\\,dx=a_n x^{n+1}/(n+1)\\). Com \\(a_{%d}=%d\\) o coeficiente é \\(%d/%d=%d\\), então \\(k=%d\\).", n, c, c, n+1, k, k)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(k),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "c": strconv.Itoa(c)},
			KPOrdinal:   kp,
		}
	case 2:
		m := rand.Intn(30) + 2
		coef := w3MakeFrac(1, m)
		question := fmt.Sprintf("Integrando \\(\\sum_{n\\ge0}x^n=1/(1-x)\\) termo a termo obtém-se \\(-\\ln(1-x)=\\sum_{m\\ge1}x^m/m\\). Qual é o coeficiente de \\(x^{%d}\\)?", m)
		explanation := fmt.Sprintf("Integrando \\(x^{m-1}\\) obtém-se \\(x^m/m\\), então o coeficiente de \\(x^{%d}\\) é \\(1/%d=%s\\).", m, m, coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"m": strconv.Itoa(m)},
			KPOrdinal:   kp,
		}
	default:
		k := rand.Intn(30)
		coef := w3MakeFrac(1, 2*k+1)
		question := fmt.Sprintf("Integrando \\(\\sum_{n\\ge0}x^{2n}=1/(1-x^2)\\) termo a termo obtém-se \\(\\sum_{n\\ge0}x^{2n+1}/(2n+1)\\). Qual é o coeficiente de \\(x^{%d}\\)?", 2*k+1)
		explanation := fmt.Sprintf("O termo com \\(2n=%d\\) é \\(x^{%d}/%d\\), então o coeficiente é \\(1/%d=%s\\).", 2*k, 2*k+1, 2*k+1, 2*k+1, coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"k": strconv.Itoa(k)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Differentiating power series
// ---------------------------------------------------------------------------

type w3PowerDifferentiationGen struct{}

func (g *w3PowerDifferentiationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		n := rand.Intn(6) + 1
		c := rand.Intn(5) + 1
		coef := n * c
		question := fmt.Sprintf("Uma série de potências \\(\\sum a_m x^m\\) tem \\(a_{%d}=%d\\). A diferenciação termo a termo dá o coeficiente de \\(x^{%d}\\) igual a \\(k\\). Qual é o valor de \\(k\\)?", n, c, n-1)
		explanation := fmt.Sprintf("Derivando \\(a_n x^n\\) obtém-se \\(n a_n x^{n-1}\\), então o coeficiente é \\(%d\\cdot%d=%d\\).", n, c, coef)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(coef),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "c": strconv.Itoa(c)},
			KPOrdinal:   kp,
		}
	case 2:
		k := rand.Intn(30)
		coef := k + 1
		question := fmt.Sprintf("Derivando \\(\\sum_{n\\ge0}x^n=1/(1-x)\\) obtém-se \\(\\sum_{n\\ge1}n x^{n-1}=1/(1-x)^2\\). Qual é o coeficiente de \\(x^{%d}\\)?", k)
		explanation := fmt.Sprintf("O coeficiente de \\(x^{%d}\\) vem de \\(n=%d\\), então é %d.", k, k+1, coef)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(coef),
			Explanation: explanation,
			Facts:       map[string]string{"k": strconv.Itoa(k)},
			KPOrdinal:   kp,
		}
	default:
		k := rand.Intn(30) + 1
		coef := 2 * k
		question := fmt.Sprintf("Derivando \\(\\sum_{n\\ge0}x^{2n}=1/(1-x^2)\\) obtém-se \\(\\sum_{n\\ge1}2n x^{2n-1}=2x/(1-x^2)^2\\). Qual é o coeficiente de \\(x^{%d}\\)?", 2*k-1)
		explanation := fmt.Sprintf("O coeficiente de \\(x^{2n-1}\\) é \\(2n\\). Com \\(2n-1=%d\\) temos \\(n=%d\\), então o coeficiente é %d.", 2*k-1, k, coef)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(coef),
			Explanation: explanation,
			Facts:       map[string]string{"k": strconv.Itoa(k)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Lagrange inversion
// ---------------------------------------------------------------------------

type w3LagrangeInversionGen struct{}

func (g *w3LagrangeInversionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		n := rand.Intn(8) + 1
		p := rand.Intn(4) + 1
		coef := w3Binom(p*n, n-1) / n
		question := fmt.Sprintf("A inversão de Lagrange dá \\([z^n]w(z)=\\frac1n[t^{n-1}]\\phi(t)^n\\). Se \\(w=z(1+w)^{%d}\\), qual é o coeficiente de \\(z^{%d}\\)?", p, n)
		explanation := fmt.Sprintf("\\(\\phi(t)^n=(1+t)^{%d}\\), cujo coeficiente de \\(t^{%d}\\) é \\(\\binom{%d}{%d}=%d\\). Dividindo por \\(n=%d\\): o coeficiente é %d.", p*n, n-1, p*n, n-1, w3Binom(p*n, n-1), n, coef)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(coef),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "p": strconv.Itoa(p)},
			KPOrdinal:   kp,
		}
	case 2:
		n := rand.Intn(15) + 1
		coef := w3MakeFrac(mathutil.IntPow(n, n-1), w3Factorial(n))
		question := fmt.Sprintf("Para \\(w=z e^w\\), a inversão de Lagrange dá \\([z^n]w=n^{n-1}/n!\\). Qual é o coeficiente de \\(z^{%d}\\)?", n)
		explanation := fmt.Sprintf("\\(n^{n-1}/n!=%d/%d=%s\\).", mathutil.IntPow(n, n-1), w3Factorial(n), coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n)},
			KPOrdinal:   kp,
		}
	default:
		n := rand.Intn(16)
		coef := w3Binom(2*n, n) / (n + 1)
		question := fmt.Sprintf("Para \\(w=z/(1-w)\\), o coeficiente \\([z^n]w\\) é o \\(n\\)-ésimo número de Catalan. Calcule-o para \\(n=%d\\).", n)
		explanation := fmt.Sprintf("O número de Catalan é \\(\\binom{2n}{n}/(n+1)=\\binom{%d}{%d}/%d=%d/%d=%d\\).", 2*n, n, n+1, w3Binom(2*n, n), n+1, coef)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(coef),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Romberg integration
// ---------------------------------------------------------------------------

type w3RombergGen struct{}

func (g *w3RombergGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		t1 := rand.Intn(20) + 1
		t2 := rand.Intn(20) + 1
		if t1 == t2 {
			t2 = t1%20 + 1
		}
		r := w3MakeFrac(4*t2-t1, 3)
		question := fmt.Sprintf("Uma tabela de Romberg tem \\(T(h)=%d\\) e \\(T(h/2)=%d\\). O primeiro valor extrapolado é \\(R_{1,1}=T(h/2)+[T(h/2)-T(h)]/3\\). Qual é o valor de \\(R_{1,1}\\)?", t1, t2)
		explanation := fmt.Sprintf("\\(R_{1,1}=%d+(%d-%d)/3=(4\\cdot%d-%d)/3=%s\\).", t2, t2, t1, t2, t1, r.String())
		return generator.Problem{
			Question:    question,
			Answer:      r.String(),
			Explanation: explanation,
			Facts:       map[string]string{"t_h": strconv.Itoa(t1), "t_half": strconv.Itoa(t2)},
			KPOrdinal:   kp,
		}
	case 2:
		r1 := rand.Intn(20) + 1
		r2 := rand.Intn(20) + 1
		if r1 == r2 {
			r2 = r1%20 + 1
		}
		r := w3MakeFrac(16*r2-r1, 15)
		question := fmt.Sprintf("Uma tabela de Romberg tem \\(R_{k-1,1}=%d\\) e \\(R_{k,1}=%d\\). A próxima coluna é \\(R_{k,2}=R_{k,1}+(R_{k,1}-R_{k-1,1})/15\\). Qual é o valor de \\(R_{k,2}\\)?", r1, r2)
		explanation := fmt.Sprintf("\\(R_{k,2}=%d+(%d-%d)/15=(16\\cdot%d-%d)/15=%s\\).", r2, r2, r1, r2, r1, r.String())
		return generator.Problem{
			Question:    question,
			Answer:      r.String(),
			Explanation: explanation,
			Facts:       map[string]string{"r_prev": strconv.Itoa(r1), "r_cur": strconv.Itoa(r2)},
			KPOrdinal:   kp,
		}
	default:
		t0 := rand.Intn(12) + 1
		t1 := rand.Intn(12) + 1
		t2 := rand.Intn(12) + 1
		r11 := w3MakeFrac(4*t1-t0, 3)
		r21 := w3MakeFrac(4*t2-t1, 3)
		r22 := r21.add(r21.sub(r11).div(w3MakeFrac(15, 1)))
		question := fmt.Sprintf("Uma tabela de Romberg começa com \\(T(h)=%d\\), \\(T(h/2)=%d\\) e \\(T(h/4)=%d\\). Calcule \\(R_{2,2}\\) na ordem \\(R_{1,1}\\), \\(R_{2,1}\\), depois \\(R_{2,2}=R_{2,1}+(R_{2,1}-R_{1,1})/15\\).", t0, t1, t2)
		explanation := fmt.Sprintf("\\(R_{1,1}=(4\\cdot%d-%d)/3=%s\\) e \\(R_{2,1}=(4\\cdot%d-%d)/3=%s\\). Portanto \\(R_{2,2}=%s+(%s-(%s))/15=%s\\).", t1, t0, r11.String(), t2, t1, r21.String(), r21.String(), r21.String(), r11.String(), r22.String())
		return generator.Problem{
			Question:    question,
			Answer:      r22.String(),
			Explanation: explanation,
			Facts:       map[string]string{"t_h": strconv.Itoa(t0), "t_half": strconv.Itoa(t1), "t_quarter": strconv.Itoa(t2)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Monte Carlo integration
// ---------------------------------------------------------------------------

type w3MonteCarloGen struct{}

func (g *w3MonteCarloGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		n := rand.Intn(3) + 3
		a := rand.Intn(3)
		b := a + rand.Intn(4) + 1
		values := make([]int, n)
		sum := 0
		parts := make([]string, n)
		for i := range values {
			values[i] = rand.Intn(9) + 1
			sum += values[i]
			parts[i] = strconv.Itoa(values[i])
		}
		estimate := w3MakeFrac((b-a)*sum, n)
		question := fmt.Sprintf("Uma estimativa de Monte Carlo de \\(\\int_{%d}^{%d} f(x)\\,dx\\) usa %d amostras uniformes com valores %s. A estimativa é \\(\\frac{b-a}{N}\\sum f(x_i)\\). Calcule-a.", a, b, n, strings.Join(parts, ", "))
		explanation := fmt.Sprintf("A soma das amostras é %d e o intervalo tem comprimento %d, então a estimativa é \\((b-a)\\cdot\\text{sum}/N=%d\\cdot%d/%d=%s\\).", sum, b-a, b-a, sum, n, estimate.String())
		return generator.Problem{
			Question:    question,
			Answer:      estimate.String(),
			Explanation: explanation,
			Facts: map[string]string{
				"a": strconv.Itoa(a), "b": strconv.Itoa(b), "n": strconv.Itoa(n), "samples": strings.Join(parts, ","),
			},
			KPOrdinal: kp,
		}
	case 2:
		type pair struct{ n, m int }
		pairs := []pair{
			{1000, 785}, {1000, 786}, {500, 392}, {500, 393}, {400, 314},
			{400, 315}, {250, 196}, {250, 197}, {200, 157}, {200, 158},
		}
		p := pairs[rand.Intn(len(pairs))]
		estimate := w3Fixed(w3Round(4*float64(p.m)/float64(p.n), 3), 3)
		question := fmt.Sprintf("Em uma estimativa de Monte Carlo de \\(\\pi\\), %d de %d pontos aleatórios caem dentro de um quarto de círculo. A estimativa é \\(4m/N\\). Calcule-a com três casas decimais.", p.m, p.n)
		explanation := fmt.Sprintf("\\(4m/N=4\\cdot%d/%d=%s\\), arredondado para três casas decimais. Esta é uma aproximação por amostragem, não um valor exato de \\(\\pi\\).", p.m, p.n, estimate)
		return generator.Problem{
			Question:    question,
			Answer:      estimate,
			Explanation: explanation,
			Facts:       map[string]string{"m": strconv.Itoa(p.m), "n": strconv.Itoa(p.n)},
			KPOrdinal:   kp,
		}
	default:
		s := rand.Intn(5) + 1
		sizes := []int{10, 20, 50, 100, 200}
		n := sizes[rand.Intn(len(sizes))]
		se := w3Fixed(w3Round(float64(s)/math.Sqrt(float64(n)), 3), 3)
		question := fmt.Sprintf("Uma média de Monte Carlo tem desvio padrão amostral \\(s=%d\\) e \\(N=%d\\) amostras. Seu erro padrão é \\(s/\\sqrt{N}\\). Calcule-o com três casas decimais.", s, n)
		explanation := fmt.Sprintf("\\(s/\\sqrt{N}=%d/\\sqrt{%d}=%s\\), arredondado para três casas decimais. A raiz quadrada é irracional, então a resposta é uma aproximação.", s, n, se)
		return generator.Problem{
			Question:    question,
			Answer:      se,
			Explanation: explanation,
			Facts:       map[string]string{"s": strconv.Itoa(s), "n": strconv.Itoa(n)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Gauss-Legendre quadrature
// ---------------------------------------------------------------------------

type w3GaussLegendreGen struct{}

func (g *w3GaussLegendreGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		a := rand.Intn(30) + 1
		value := w3MakeFrac(2*a*a*a, 3)
		question := fmt.Sprintf("Aplique a regra de Gauss-Legendre de dois pontos, com nós \\(\\pm1/\\sqrt3\\), a \\(f(x)=x^2\\) em \\([-%d,%d]\\). Que valor a regra retorna?", a, a)
		explanation := fmt.Sprintf("Em \\([-%d,%d]\\) os nós são \\(\\pm %d/\\sqrt3\\) e cada peso é %d. Cada nó contribui com \\(%d\\cdot %d^2/3=%s\\), então a regra retorna \\(2\\cdot%s=%s\\).", a, a, a, a, a, a, w3MakeFrac(a*a*a, 3).String(), w3MakeFrac(a*a*a, 3).String(), value.String())
		return generator.Problem{
			Question:    question,
			Answer:      value.String(),
			Explanation: explanation,
			Facts:       map[string]string{"a": strconv.Itoa(a), "points": "2"},
			KPOrdinal:   kp,
		}
	case 2:
		a := rand.Intn(30) + 1
		value := w3MakeFrac(2*mathutil.IntPow(a, 5), 5)
		question := fmt.Sprintf("Aplique a regra de Gauss-Legendre de três pontos, com nós \\(-\\sqrt{3/5},0,\\sqrt{3/5}\\) e pesos \\(5/9,8/9,5/9\\), a \\(f(x)=x^4\\) em \\([-%d,%d]\\). Que valor a regra retorna?", a, a)
		explanation := fmt.Sprintf("Em \\([-%d,%d]\\) cada nó externo contribui com \\(%d\\cdot(5/9)\\cdot(%d^4\\cdot9/25)=%s\\), e o termo central é zero. A regra retorna \\(2\\cdot%s=%s\\).", a, a, a, a, w3MakeFrac(mathutil.IntPow(a, 5), 5).String(), w3MakeFrac(mathutil.IntPow(a, 5), 5).String(), value.String())
		return generator.Problem{
			Question:    question,
			Answer:      value.String(),
			Explanation: explanation,
			Facts:       map[string]string{"a": strconv.Itoa(a), "points": "3"},
			KPOrdinal:   kp,
		}
	default:
		a := rand.Intn(4) + 1
		b := a + rand.Intn(5) + 1
		value := w3MakeFrac((b-a)*(a+b), 2)
		question := fmt.Sprintf("Aplique a regra de Gauss-Legendre de dois pontos a \\(f(x)=x\\) em \\([%d,%d]\\). Que valor a regra retorna?", a, b)
		explanation := fmt.Sprintf("O ponto médio é %d e cada peso é \\(%d/2\\). Os dois nós são simétricos, então a regra retorna \\((b-a)(a+b)/2=%d\\cdot%d/2=%s\\).", (a+b)/2, b-a, b-a, a+b, value.String())
		return generator.Problem{
			Question:    question,
			Answer:      value.String(),
			Explanation: explanation,
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "points": "2"},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Fresnel integrals
// ---------------------------------------------------------------------------

type w3FresnelGen struct{}

func (g *w3FresnelGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	xs := []float64{0.2, 0.4, 0.5, 0.8, 1.0, 1.2, 1.5, 1.8, 2.0, 2.5}
	switch kp {
	case 1:
		x := xs[rand.Intn(len(xs))]
		value := w3Fixed(w3Round(w3FresnelSeries(x, false), 4), 4)
		question := fmt.Sprintf("A integral cosseno de Fresnel é \\(C(x)=\\int_0^x\\cos(\\pi t^2/2)\\,dt\\). Calcule \\(C(%s)\\) com quatro casas decimais.", w3Fixed(x, 1))
		explanation := fmt.Sprintf("Somando a série de Maclaurin \\(C(x)=\\sum_{n\\ge0}(-1)^n(\\pi/2)^{2n}x^{4n+1}/((2n)!(4n+1))\\) até trinta termos em \\(x=%s\\) obtém-se %s. A resposta é uma aproximação numérica.", w3Fixed(x, 1), value)
		return generator.Problem{
			Question:    question,
			Answer:      value,
			Explanation: explanation,
			Facts:       map[string]string{"x": w3Fixed(x, 1), "function": "C", "terms": "30"},
			KPOrdinal:   kp,
		}
	case 2:
		x := xs[rand.Intn(len(xs))]
		value := w3Fixed(w3Round(w3FresnelSeries(x, true), 4), 4)
		question := fmt.Sprintf("A integral seno de Fresnel é \\(S(x)=\\int_0^x\\sin(\\pi t^2/2)\\,dt\\). Calcule \\(S(%s)\\) com quatro casas decimais.", w3Fixed(x, 1))
		explanation := fmt.Sprintf("Somar a série de Maclaurin \\(S(x)=\\sum_{n\\ge0}(-1)^n(\\pi/2)^{2n+1}x^{4n+3}/((2n+1)!(4n+3))\\) até trinta termos em \\(x=%s\\) dá %s. A resposta é uma aproximação numérica.", w3Fixed(x, 1), value)
		return generator.Problem{
			Question:    question,
			Answer:      value,
			Explanation: explanation,
			Facts:       map[string]string{"x": w3Fixed(x, 1), "function": "S", "terms": "30"},
			KPOrdinal:   kp,
		}
	default:
		n := rand.Intn(6)
		value := math.Pow(-1, float64(n)) * math.Pow(math.Pi/2, float64(2*n)) /
			(w3FloatFactorial(2*n) * float64(4*n+1))
		out := w3Fixed(w3Round(value, 6), 6)
		question := fmt.Sprintf("A série de Maclaurin de \\(C(x)\\) é \\(\\sum_{n\\ge0}(-1)^n(\\pi/2)^{2n}x^{4n+1}/((2n)!(4n+1))\\). Qual é o coeficiente de \\(x^{%d}\\) com seis casas decimais?", 4*n+1)
		explanation := fmt.Sprintf("Substitua \\(n=%d\\) em \\((-1)^n(\\pi/2)^{2n}/((2n)!(4n+1))\\): o valor é %s. Ele é escrito com seis casas decimais porque envolve potências de \\(\\pi\\).", n, out)
		return generator.Problem{
			Question:    question,
			Answer:      out,
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "terms": "30"},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Elliptic integrals
// ---------------------------------------------------------------------------

type w3EllipticGen struct{}

func (g *w3EllipticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	ks := []float64{
		0.10, 0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.45, 0.50,
		0.55, 0.60, 0.65, 0.70, 0.75, 0.80, 0.85, 0.90,
	}
	switch kp {
	case 1:
		k := ks[rand.Intn(len(ks))]
		value := w3Fixed(w3Round(w3EllipticK(k), 4), 4)
		question := fmt.Sprintf("A integral elíptica completa de primeira espécie é \\(K(k)=\\int_0^{\\pi/2}d\\theta/\\sqrt{1-k^2\\sin^2\\theta}\\). Calcule \\(K(%s)\\) com quatro casas decimais.", w3Fixed(k, 2))
		explanation := fmt.Sprintf("Somar \\(K(k)=\\frac{\\pi}{2}\\sum_{n\\ge0}\\left(\\frac{(2n)!}{2^{2n}(n!)^2}\\right)^2k^{2n}\\) até trinta termos em \\(k=%s\\) dá %s. A resposta é uma aproximação numérica.", w3Fixed(k, 2), value)
		return generator.Problem{
			Question:    question,
			Answer:      value,
			Explanation: explanation,
			Facts:       map[string]string{"k": w3Fixed(k, 2), "kind": "K", "terms": "30"},
			KPOrdinal:   kp,
		}
	case 2:
		k := ks[rand.Intn(len(ks))]
		value := w3Fixed(w3Round(w3EllipticE(k), 4), 4)
		question := fmt.Sprintf("A integral elíptica completa de segunda espécie é \\(E(k)=\\int_0^{\\pi/2}\\sqrt{1-k^2\\sin^2\\theta}\\,d\\theta\\). Calcule \\(E(%s)\\) com quatro casas decimais.", w3Fixed(k, 2))
		explanation := fmt.Sprintf("Somar \\(E(k)=\\frac{\\pi}{2}\\left[1-\\sum_{n\\ge1}\\left(\\frac{(2n)!}{2^{2n}(n!)^2}\\right)^2\\frac{k^{2n}}{2n-1}\\right]\\) até trinta termos em \\(k=%s\\) dá %s. A resposta é uma aproximação numérica.", w3Fixed(k, 2), value)
		return generator.Problem{
			Question:    question,
			Answer:      value,
			Explanation: explanation,
			Facts:       map[string]string{"k": w3Fixed(k, 2), "kind": "E", "terms": "30"},
			KPOrdinal:   kp,
		}
	default:
		k := ks[rand.Intn(len(ks))]
		agm := w3AGM(1, math.Sqrt(1-k*k))
		value := w3Fixed(w3Round(math.Pi/(2*agm), 4), 4)
		question := fmt.Sprintf("Usando a média aritmético-geométrica, \\(K(k)=\\pi/(2\\,\\mathrm{AGM}(1,\\sqrt{1-k^2}))\\). Calcule \\(K(%s)\\) com quatro casas decimais.", w3Fixed(k, 2))
		explanation := fmt.Sprintf("Iterar \\(a_{n+1}=(a_n+b_n)/2\\) e \\(b_{n+1}=\\sqrt{a_nb_n}\\) a partir de \\((1,\\sqrt{1-k^2})\\) em \\(k=%s\\) dá \\(\\mathrm{AGM}=%s\\). Então \\(K=\\pi/(2\\cdot%s)=%s\\), uma aproximação numérica.", w3Fixed(k, 2), w3Fixed(agm, 10), w3Fixed(agm, 10), value)
		return generator.Problem{
			Question:    question,
			Answer:      value,
			Explanation: explanation,
			Facts:       map[string]string{"k": w3Fixed(k, 2), "kind": "AGM", "agm": w3Fixed(agm, 10)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Wallis integrals
// ---------------------------------------------------------------------------

type w3WallisGen struct{}

func (g *w3WallisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		m := rand.Intn(13)
		n := 2*m + 1
		value := w3MakeFrac(1, 1)
		for j := 1; j <= m; j++ {
			value = value.mul(w3MakeFrac(2*j, 2*j+1))
		}
		question := fmt.Sprintf("A integral de Wallis é \\(W_n=\\int_0^{\\pi/2}\\sin^n x\\,dx\\). Calcule \\(W_{%d}\\).", n)
		explanation := fmt.Sprintf("Para \\(n=2m+1\\) ímpar, \\(W_n=\\prod_{j=1}^{m}\\frac{2j}{2j+1}\\). Com \\(m=%d\\) o produto é %s.", m, value.String())
		return generator.Problem{
			Question:    question,
			Answer:      value.String(),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m), "parity": "odd"},
			KPOrdinal:   kp,
		}
	case 2:
		m := rand.Intn(13) + 1
		n := 2 * m
		coef := w3MakeFrac(1, 2)
		for j := 1; j <= m; j++ {
			coef = coef.mul(w3MakeFrac(2*j-1, 2*j))
		}
		question := fmt.Sprintf("Para a integral de Wallis \\(W_n=\\int_0^{\\pi/2}\\sin^n x\\,dx\\), \\(W_{%d}=c\\pi\\). Qual é \\(c\\)?", n)
		explanation := fmt.Sprintf("Para \\(n=2m\\) par, \\(W_n=\\frac{\\pi}{2}\\prod_{j=1}^{m}\\frac{2j-1}{2j}\\). Com \\(m=%d\\) o coeficiente é %s.", m, coef.String())
		return generator.Problem{
			Question:    question,
			Answer:      coef.String(),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m), "parity": "even"},
			KPOrdinal:   kp,
		}
	default:
		n := rand.Intn(29) + 2
		factor := w3MakeFrac(n-1, n)
		question := fmt.Sprintf("A recorrência de Wallis é \\(W_n=\\frac{n-1}{n}W_{n-2}\\). Para \\(n=%d\\), qual é o fator que multiplica \\(W_{n-2}\\)?", n)
		explanation := fmt.Sprintf("Substitua \\(n=%d\\) em \\((n-1)/n\\): o fator é \\(%d/%d=%s\\).", n, n-1, n, factor.String())
		return generator.Problem{
			Question:    question,
			Answer:      factor.String(),
			Explanation: explanation,
			Facts:       map[string]string{"n": strconv.Itoa(n)},
			KPOrdinal:   kp,
		}
	}
}

// ---------------------------------------------------------------------------
// Centroid of a curve
// ---------------------------------------------------------------------------

type w3CentroidCurveGen struct{}

func (g *w3CentroidCurveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	switch kp {
	case 1:
		x1 := rand.Intn(9) + 1
		x2 := x1 + rand.Intn(9) + 1
		y1 := rand.Intn(12) + 1
		y2 := rand.Intn(12) + 1
		xbar := w3MakeFrac(x1+x2, 2)
		question := fmt.Sprintf("Uma curva reta vai de \\((%d,%d)\\) a \\((%d,%d)\\). A coordenada \\(x\\) do seu centroide é a média das coordenadas \\(x\\) dos extremos. Calcule \\(\\bar x\\).", x1, y1, x2, y2)
		explanation := fmt.Sprintf("O segmento é uma reta, então seu centroide é seu ponto médio. Assim, \\(\\bar x=(%d+%d)/2=%s\\).", x1, x2, xbar.String())
		return generator.Problem{
			Question:    question,
			Answer:      xbar.String(),
			Explanation: explanation,
			Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2)},
			KPOrdinal:   kp,
		}
	case 2:
		x1 := rand.Intn(12) + 1
		x2 := rand.Intn(12) + 1
		y1 := rand.Intn(9) + 1
		y2 := y1 + rand.Intn(9) + 1
		ybar := w3MakeFrac(y1+y2, 2)
		question := fmt.Sprintf("Uma curva reta vai de \\((%d,%d)\\) a \\((%d,%d)\\). A coordenada \\(y\\) do seu centroide é a média das coordenadas \\(y\\) dos extremos. Calcule \\(\\bar y\\).", x1, y1, x2, y2)
		explanation := fmt.Sprintf("O centroide de um segmento de reta é seu ponto médio. Assim, \\(\\bar y=(%d+%d)/2=%s\\).", y1, y2, ybar.String())
		return generator.Problem{
			Question:    question,
			Answer:      ybar.String(),
			Explanation: explanation,
			Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2)},
			KPOrdinal:   kp,
		}
	default:
		type triple struct{ a, b, c int }
		triples := []triple{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}}
		t := triples[rand.Intn(len(triples))]
		scale := rand.Intn(3) + 1
		dx := scale * t.a
		dy := scale * t.b
		length := scale * t.c
		x1 := rand.Intn(9) + 1
		y1 := rand.Intn(9) + 1
		question := fmt.Sprintf("Uma curva reta vai de \\((%d,%d)\\) a \\((%d,%d)\\). Calcule seu comprimento de arco.", x1, y1, x1+dx, y1+dy)
		explanation := fmt.Sprintf("O deslocamento é \\((%d,%d)\\), cujo comprimento é \\(\\sqrt{%d^2+%d^2}=\\sqrt{%d}=%d\\). A fórmula do centroide divide por esse comprimento.", dx, dy, dx, dy, dx*dx+dy*dy, length)
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(length),
			Explanation: explanation,
			Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "dx": strconv.Itoa(dx), "dy": strconv.Itoa(dy)},
			KPOrdinal:   kp,
		}
	}
}
