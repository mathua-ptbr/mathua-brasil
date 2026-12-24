package trigonometry

// Wave 9 trigonometry: the twenty-two concepts that take the domain to one
// hundred and twenty. Every answer is an integer, every operand is published
// in Facts so wave9_test.go can recompute the answer independently, and every
// ordinal draws wide enough ranges to keep five distinct questions in twelve
// draws.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave9(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"trig.eq.factoring":            "factoring",
		"trig.eq.reciprocal":           "reciprocal",
		"trig.eq.mixed_angles":         "mixed_angles",
		"trig.eq.extraneous":           "extraneous",
		"trig.eq.absolute":             "absolute",
		"trig.func.higher_derivatives": "higher_derivatives",
		"trig.func.taylor":             "taylor",
		"trig.func.power_integrals":    "power_integrals",
		"trig.graph.damping":           "damping",
		"trig.graph.envelope":          "envelope",
		"trig.graph.beats":             "beats",
		"trig.hyperbolic.catenary":     "catenary",
		"trig.hyperbolic.gudermannian": "gudermannian",
		"trig.hyperbolic.addition":     "hyperbolic_addition",
		"trig.hyperbolic.integral":     "hyperbolic_integral",
		"trig.spherical.right":         "spherical_right",
		"trig.spherical.polar":         "spherical_polar",
		"trig.spherical.polygon":       "spherical_polygon",
		"trig.basics.gradian":          "gradian",
		"trig.basics.signed":           "signed",
		"trig.ident.conditional":       "conditional",
		"trig.ident.tangent_triple":    "tangent_triple",
	} {
		reg.Register(id, &w9TrigGen{kind: kind})
	}
}

type w9TrigGen struct{ kind string }

func (g *w9TrigGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "factoring":
		return w9Factoring(kp)
	case "reciprocal":
		return w9Reciprocal(kp)
	case "mixed_angles":
		return w9MixedAngles(kp)
	case "extraneous":
		return w9Extraneous(kp)
	case "absolute":
		return w9Absolute(kp)
	case "higher_derivatives":
		return w9HigherDerivatives(kp)
	case "taylor":
		return w9Taylor(kp)
	case "power_integrals":
		return w9PowerIntegrals(kp)
	case "damping":
		return w9Damping(kp)
	case "envelope":
		return w9Envelope(kp)
	case "beats":
		return w9Beats(kp)
	case "catenary":
		return w9Catenary(kp)
	case "gudermannian":
		return w9Gudermannian(kp)
	case "hyperbolic_addition":
		return w9HyperbolicAddition(kp)
	case "hyperbolic_integral":
		return w9HyperbolicIntegral(kp)
	case "spherical_right":
		return w9SphericalRight(kp)
	case "spherical_polar":
		return w9SphericalPolar(kp)
	case "spherical_polygon":
		return w9SphericalPolygon(kp)
	case "gradian":
		return w9Gradian(kp)
	case "signed":
		return w9Signed(kp)
	case "conditional":
		return w9Conditional(kp)
	case "tangent_triple":
		return w9TangentTriple(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w9P(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w9I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w9R(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w9Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w9Degrees(rad float64) int { return int(math.Round(rad * 180 / math.Pi)) }

func w9Factoring(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w9R(3, 12)
		f := map[string]string{}
		w9I(f, "N", n)
		return w9P(kp,
			fmt.Sprintf("A equação (sen x)(cos x) = 0 é resolvida em [0, %d graus). Quantas soluções existem? (digite um número)", 360*n),
			strconv.Itoa(4*n),
			fmt.Sprintf("sen x = 0 dá %d soluções e cos x = 0 dá mais %d, totalizando %d.", 2*n, 2*n, 4*n), f)
	case 2:
		n := w9R(5, 20)
		f := map[string]string{}
		w9I(f, "N", n)
		return w9P(kp,
			fmt.Sprintf("A equação (tg x)(sen x) = 0 é resolvida em [0, %d graus). Quantas soluções existem? (digite um número)", 360*n),
			strconv.Itoa(2*n),
			fmt.Sprintf("Ambos os fatores se anulam nos mesmos pontos, 0 e 180 graus em cada volta, então há %d soluções.", 2*n), f)
	default:
		n := w9R(5, 20)
		f := map[string]string{}
		w9I(f, "N", n)
		return w9P(kp,
			fmt.Sprintf("A equação (sen x - 1)(cos x - 1) = 0 é resolvida em [0, %d graus). Quantas soluções existem? (digite um número)", 360*n),
			strconv.Itoa(n),
			fmt.Sprintf("sen x = 1 e cos x = 1 coincidem no início de cada volta, então as %d voltas dão %d soluções.", n, n), f)
	}
}

func w9Reciprocal(kp int) generator.Problem {
	// A Pythagorean triple keeps the ratio, the two legs and the hypotenuse
	// consistent, which is what the authored solution schema reads.
	a, b, h := pythagoreanPair(9)
	if rand.Intn(2) == 0 {
		a, b = b, a
	}
	f := map[string]string{}
	w9I(f, "a", a)
	w9I(f, "b", b)
	w9I(f, "h", h)
	switch kp {
	case 1:
		return w9P(kp,
			fmt.Sprintf("Se sec(theta) = %d/%d, qual é o numerador de cos(theta) na forma irredutível? (digite um número)", h, a),
			strconv.Itoa(a),
			fmt.Sprintf("cos(theta) = 1/sec(theta) = %d/%d, então o numerador é %d.", a, h, a), f)
	case 2:
		return w9P(kp,
			fmt.Sprintf("Se cossec(theta) = %d/%d, qual é o numerador de sen(theta) na forma irredutível? (digite um número)", h, b),
			strconv.Itoa(b),
			fmt.Sprintf("sen(theta) = 1/cossec(theta) = %d/%d, então o numerador é %d.", b, h, b), f)
	default:
		return w9P(kp,
			fmt.Sprintf("Se cotg(theta) = %d/%d, qual é o numerador de tg(theta) na forma irredutível? (digite um número)", a, b),
			strconv.Itoa(b),
			fmt.Sprintf("tg(theta) = 1/cotg(theta) = %d/%d, então o numerador é %d.", b, a, b), f)
	}
}

func w9MixedAngles(kp int) generator.Problem {
	m := w9R(2, 7)
	n := w9R(3, 9)
	f := map[string]string{}
	w9I(f, "m", m)
	w9I(f, "N", n)
	switch kp {
	case 1:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem sen(%dx) = 0 em [0, %d graus)? (digite um número)", m, 360*n),
			strconv.Itoa(2*m*n),
			fmt.Sprintf("sen(%dx) = 0 quando %dx = 180k, então x = 180k/%d. Há %d desses pontos.", m, m, m, 2*m*n), f)
	case 2:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem cos(%dx) = 0 em [0, %d graus)? (digite um número)", m, 360*n),
			strconv.Itoa(2*m*n),
			fmt.Sprintf("cos(%dx) = 0 quando %dx = 90 + 180k, o que dá %d soluções no intervalo.", m, m, 2*m*n), f)
	default:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem sen(%dx) = 1 em [0, %d graus)? (digite um número)", m, 360*n),
			strconv.Itoa(m*n),
			fmt.Sprintf("sen(%dx) = 1 quando %dx = 90 + 360k, o que dá %d soluções.", m, m, m*n), f)
	}
}

func w9Extraneous(kp int) generator.Problem {
	n := w9R(3, 12)
	f := map[string]string{}
	w9I(f, "N", n)
	fn := "sin"
	if kp == 2 {
		fn = "cos"
	}
	if kp == 3 {
		fn = "tan"
	}
	f["fn"] = fn
	return w9P(kp,
		fmt.Sprintf("Elevar ao quadrado %s x = c, com 0 < c < 1, dá %s^2 x = c^2 em [0, %d graus). A equação original tem %d soluções. Quantas soluções estranhas a elevação ao quadrado acrescenta? (digite um número)", fn, fn, 360*n, 2*n),
		strconv.Itoa(2*n),
		fmt.Sprintf("A equação elevada ao quadrado também admite %s x = -c, o que dobra as soluções para %d; %d delas são estranhas.", fn, 4*n, 2*n), f)
}

func w9Absolute(kp int) generator.Problem {
	n := w9R(3, 15)
	f := map[string]string{}
	w9I(f, "N", n)
	switch kp {
	case 1:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem |sen x| = 1/2 em [0, %d graus)? (digite um número)", 360*n),
			strconv.Itoa(4*n),
			fmt.Sprintf("Cada volta contribui com quatro soluções, então %d voltas dão %d.", n, 4*n), f)
	case 2:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem |sen x| = 1 em [0, %d graus)? (digite um número)", 360*n),
			strconv.Itoa(2*n),
			fmt.Sprintf("|sen x| = 1 no topo e na base de cada volta, então %d voltas dão %d.", n, 2*n), f)
	default:
		return w9P(kp,
			fmt.Sprintf("Quantas soluções tem |tg x| = 1 em [0, %d graus)? (digite um número)", 180*n),
			strconv.Itoa(2*n),
			fmt.Sprintf("tg x = 1 e tg x = -1 ocorrem cada uma uma vez a cada 180 graus, então o intervalo contém %d.", 2*n), f)
	}
}

func w9HigherDerivatives(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w9R(2, 7)
		w9I(f, "a", a)
		ans := -a * a * a
		return w9P(kp,
			fmt.Sprintf("Para f(x) = sen(%dx), a terceira derivada em x = 0 é -a^3 com a = %d. Dê f'''(0). (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivar três vezes dá -%d^3 = %d.", a, ans), f)
	case 2:
		a := w9R(1, 6)
		w9I(f, "a", a)
		ans := a * a * a * a
		return w9P(kp,
			fmt.Sprintf("Para f(x) = cos(%dx), a quarta derivada em x = 0 é a^4 com a = %d. Dê f''''(0). (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A quarta derivada de cos(ax) é a^4 cos(ax), que é %d em zero.", ans), f)
	default:
		a := w9R(2, 12)
		w9I(f, "a", a)
		ans := 2 * a
		return w9P(kp,
			fmt.Sprintf("Para f(x) = x sen(%dx), a segunda derivada em x = 0 é 2a com a = %d. Dê f''(0). (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A regra do produto e a regra da cadeia deixam 2a, que é %d.", ans), f)
	}
}

func w9Taylor(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w9R(1, 9)
		w9I(f, "n", n)
		if rand.Intn(2) == 0 {
			f["want"] = "denominator"
			ans := w9Fact(2*n + 1)
			return w9P(kp,
				fmt.Sprintf("A série de Taylor de sen x tem termo x^(2n+1)/(2n+1)!. Dê o denominador para n = %d. (digite um número)", n),
				strconv.Itoa(ans),
				fmt.Sprintf("(2n+1)! = %d! = %d.", 2*n+1, ans), f)
		}
		f["want"] = "exponent"
		ans := 2*n + 1
		return w9P(kp,
			fmt.Sprintf("A série de Taylor de sen x tem termo x^(2n+1)/(2n+1)!. Dê o expoente de x para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("2n+1 = 2(%d) + 1 = %d, então as potências de x são ímpares.", n, ans), f)
	case 2:
		n := w9R(1, 9)
		w9I(f, "n", n)
		if rand.Intn(2) == 0 {
			f["want"] = "denominator"
			ans := w9Fact(2 * n)
			return w9P(kp,
				fmt.Sprintf("A série de Taylor de cos x tem termo x^(2n)/(2n)!. Dê o denominador para n = %d. (digite um número)", n),
				strconv.Itoa(ans),
				fmt.Sprintf("(2n)! = %d! = %d.", 2*n, ans), f)
		}
		f["want"] = "exponent"
		ans := 2 * n
		return w9P(kp,
			fmt.Sprintf("A série de Taylor de cos x tem termo x^(2n)/(2n)!. Dê o expoente de x para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("2n = 2(%d) = %d, então as potências de x são pares.", n, ans), f)
	default:
		a := w9R(2, 20)
		w9I(f, "a", a)
		ans := a * a * a
		return w9P(kp,
			fmt.Sprintf("O coeficiente de x^3 em sen(%dx) é -a^3/6 com a = %d. Dê o numerador do seu módulo. (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("O módulo é %d^3/6, então o numerador é %d.", a, ans), f)
	}
}

func w9DoubleFact(n int) int {
	out := 1
	for i := n; i > 0; i -= 2 {
		out *= i
	}
	return out
}

func w9PowerIntegrals(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := 1 + 2*rand.Intn(16)
		w9I(f, "n", n)
		ans := w9DoubleFact(n - 1)
		// The odd case contributes no factor of pi/2, and the value is
		// (n-1)!!/n!!: the double factorial of n-1 is the numerator.
		return w9P(kp,
			fmt.Sprintf("Para n ímpar, a integral de 0 a pi/2 de sen^n x dx é igual a (n-1)!!/n!!. Dê o numerador (n-1)!! para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("(%d-1)!! = %d, e o denominador n!! é %d, então a integral é %d/%d.", n, ans, w9DoubleFact(n), ans, w9DoubleFact(n)), f)
	case 2:
		n := 2 + 2*rand.Intn(15)
		w9I(f, "n", n)
		ans := w9DoubleFact(n)
		return w9P(kp,
			fmt.Sprintf("Para n par, a integral de 0 a pi/2 de sen^n x dx é igual a ((n-1)!!/n!!)(pi/2). Dê o denominador n!! para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("%d!! = %d.", n, ans), f)
	default:
		n := 4 + 2*rand.Intn(13)
		w9I(f, "n", n)
		// I_n = ((n-1)!!/n!!)(pi/2) for even n. The fraction is reported in
		// lowest terms, so the numerator is the raw double factorial divided by
		// its common factor with n!!.
		rawNum, rawDen := w9DoubleFact(n-1), w9DoubleFact(n)
		d := gcd(rawNum, rawDen)
		ans := rawNum / d
		return w9P(kp,
			fmt.Sprintf("Sendo I_n a integral de 0 a pi/2 de sen^n x dx, I_n = ((n-1)/n) I_(n-2). Dê o numerador do fator racional de I_%d após reduzir o produto de todos os fatores. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O fator racional de I_%d é %d/%d, que se reduz a %d/%d, então o numerador é %d.", n, rawNum, rawDen, rawNum/d, rawDen/d, ans), f)
	}
}

func w9Damping(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		h := w9R(2, 5)
		m := w9R(2, 9)
		w9I(f, "h", h)
		w9I(f, "m", m)
		return w9P(kp,
			fmt.Sprintf("Uma onda amortecida perde metade de sua amplitude a cada %d segundos. Quantas meias-vidas passam em %d segundos? (digite um número)", h, h*m),
			strconv.Itoa(m),
			fmt.Sprintf("%d segundos divididos pela meia-vida de %d segundos é %d.", h*m, h, m), f)
	case 2:
		m := w9R(2, 8)
		w9I(f, "m", m)
		ans := 1 << m
		return w9P(kp,
			fmt.Sprintf("Após m meias-vidas a amplitude é A/2^m. Dê o denominador quando m = %d. (digite um número)", m),
			strconv.Itoa(ans),
			fmt.Sprintf("2^%d = %d.", m, ans), f)
	default:
		k := w9R(1, 6)
		t := w9R(2, 9)
		w9I(f, "k", k)
		w9I(f, "t", t)
		ans := k * t
		return w9P(kp,
			fmt.Sprintf("Uma envoltória amortecida é e^(-kt). Dê o expoente em t = %d quando k = %d. (digite um número)", t, k),
			strconv.Itoa(ans),
			fmt.Sprintf("kt = %d vezes %d = %d.", k, t, ans), f)
	}
}

func w9Envelope(kp int) generator.Problem {
	a := w9R(3, 12)
	b := w9R(1, 7)
	f := map[string]string{}
	w9I(f, "a", a)
	w9I(f, "b", b)
	switch kp {
	case 1:
		ans := a + b
		return w9P(kp,
			fmt.Sprintf("Uma onda tem envoltória A(t) = %d + %d cos t. Dê seu máximo. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O máximo de cos t é 1, então o máximo é %d + %d = %d.", a, b, ans), f)
	case 2:
		ans := a - b
		return w9P(kp,
			fmt.Sprintf("Uma onda tem envoltória A(t) = %d + %d cos t. Dê seu mínimo. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O mínimo de cos t é -1, então o mínimo é %d - %d = %d.", a, b, ans), f)
	default:
		ans := 2 * b
		return w9P(kp,
			fmt.Sprintf("Uma onda tem envoltória A(t) = %d + %d cos t. Dê a diferença entre seu máximo e seu mínimo. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A diferença é (a+b) - (a-b) = 2b = %d.", ans), f)
	}
}

func w9Beats(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		f1 := w9R(200, 600)
		d := w9R(2, 12)
		w9I(f, "f1", f1)
		w9I(f, "f2", f1+d)
		return w9P(kp,
			fmt.Sprintf("Dois tons de %d Hz e %d Hz soam juntos. Dê a frequência de batimento em Hz. (digite um número)", f1, f1+d),
			strconv.Itoa(d),
			fmt.Sprintf("A frequência de batimento é a diferença, %d Hz.", d), f)
	case 2:
		rate := w9R(2, 12)
		secs := w9R(2, 10)
		w9I(f, "f", rate)
		w9I(f, "m", secs)
		ans := rate * secs
		return w9P(kp,
			fmt.Sprintf("Uma frequência de batimento de %d Hz dura %d segundos. Quantos batimentos ocorrem? (digite um número)", rate, secs),
			strconv.Itoa(ans),
			fmt.Sprintf("%d batimentos por segundo vezes %d segundos é %d.", rate, secs, ans), f)
	default:
		base := w9R(300, 500)
		d := w9R(2, 9)
		w9I(f, "f1", base)
		w9I(f, "f2", base+d)
		ans := 10 * d
		return w9P(kp,
			fmt.Sprintf("Dois tons de %d Hz e %d Hz soam juntos por 10 segundos. Quantos batimentos ocorrem? (digite um número)", base, base+d),
			strconv.Itoa(ans),
			fmt.Sprintf("A frequência de batimento é %d Hz, então 10 segundos contêm %d batimentos.", d, ans), f)
	}
}

func w9Catenary(kp int) generator.Problem {
	var a int
	f := map[string]string{}
	switch kp {
	case 1:
		a = w9R(2, 15)
	case 2:
		a = w9R(3, 20)
	default:
		a = w9R(2, 25)
	}
	w9I(f, "a", a)
	switch kp {
	case 1:
		ans := int(math.Round(float64(a) * math.Cosh(1)))
		return w9P(kp,
			fmt.Sprintf("Uma corrente pende como y = %d cosh(x/%d). Dê sua altura em x = %d, arredondada para a unidade mais próxima. (digite um número)", a, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("y = %d cosh(1) = %.3f, que arredonda para %d.", a, float64(a)*math.Cosh(1), ans), f)
	case 2:
		ans := int(math.Round(float64(a) * math.Cosh(0.5)))
		return w9P(kp,
			fmt.Sprintf("Uma corrente pende como y = %d cosh(x/%d). Dê sua altura em x = %d/2, arredondada para a unidade mais próxima. (digite um número)", a, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("y = %d cosh(0.5) = %.3f, que arredonda para %d.", a, float64(a)*math.Cosh(0.5), ans), f)
	default:
		ans := int(math.Round(2 * float64(a) * math.Sinh(1)))
		return w9P(kp,
			fmt.Sprintf("O comprimento de arco de y = %d cosh(x/%d) de x = -%d a x = %d é 2a senh(1). Dê o comprimento arredondado para a unidade mais próxima. (digite um número)", a, a, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("2 vezes %d vezes senh(1) é %.3f, que arredonda para %d.", a, 2*float64(a)*math.Sinh(1), ans), f)
	}
}

func w9Gudermannian(kp int) generator.Problem {
	x := w9R(1, 6)
	f := map[string]string{}
	w9I(f, "x", x)
	switch kp {
	case 1:
		ans := int(math.Round(math.Sinh(float64(x))))
		return w9P(kp,
			fmt.Sprintf("O ângulo de Gudermann satisfaz tan(gd x) = senh x. Dê senh %d arredondado para o inteiro mais próximo. (digite um número)", x),
			strconv.Itoa(ans),
			fmt.Sprintf("senh %d é aproximadamente %.3f, que arredonda para %d.", x, math.Sinh(float64(x)), ans), f)
	case 2:
		gd := 2*math.Atan(math.Exp(float64(x))) - math.Pi/2
		ans := w9Degrees(gd)
		return w9P(kp,
			fmt.Sprintf("Dê o ângulo de Gudermann gd(%d) em graus, arredondado para o grau mais próximo. (digite um número)", x),
			strconv.Itoa(ans),
			fmt.Sprintf("gd(%d) é aproximadamente %d graus.", x, ans), f)
	default:
		k := w9R(2, 12)
		w9I(f, "x", k)
		return w9P(kp,
			fmt.Sprintf("Se senh x = %d, qual é tan(gd x)? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("tan(gd x) é igual a senh x, então a resposta é %d.", k), f)
	}
}

func w9HyperbolicAddition(kp int) generator.Problem {
	triples := [][2]int{{3, 5}, {5, 13}, {8, 17}, {7, 25}, {9, 41}, {20, 29}}
	if kp == 3 {
		one := triples[rand.Intn(len(triples))]
		two := triples[rand.Intn(len(triples))]
		f := map[string]string{}
		w9I(f, "s1", one[0])
		w9I(f, "c1", one[1])
		w9I(f, "s2", two[0])
		w9I(f, "c2", two[1])
		ans := one[0]*two[1] + one[1]*two[0]
		return w9P(kp,
			fmt.Sprintf("Se senh x = %d, cosh x = %d, senh y = %d e cosh y = %d, dê senh(x+y). (digite um número)", one[0], one[1], two[0], two[1]),
			strconv.Itoa(ans),
			fmt.Sprintf("senh(x+y) = senh x cosh y + cosh x senh y = %d.", ans), f)
	}
	t := triples[rand.Intn(len(triples))]
	f := map[string]string{}
	w9I(f, "s", t[0])
	w9I(f, "c", t[1])
	if kp == 1 {
		ans := 2 * t[0] * t[1]
		return w9P(kp,
			fmt.Sprintf("Se senh x = %d e cosh x = %d, dê senh(2x). (digite um número)", t[0], t[1]),
			strconv.Itoa(ans),
			fmt.Sprintf("senh(2x) = 2 senh x cosh x = %d.", ans), f)
	}
	ans := t[0]*t[0] + t[1]*t[1]
	return w9P(kp,
		fmt.Sprintf("Se senh x = %d e cosh x = %d, dê cosh(2x). (digite um número)", t[0], t[1]),
		strconv.Itoa(ans),
		fmt.Sprintf("cosh(2x) = cosh^2 x + senh^2 x = %d.", ans), f)
}

func w9HyperbolicIntegral(kp int) generator.Problem {
	a := w9R(1, 6)
	f := map[string]string{}
	w9I(f, "a", a)
	switch kp {
	case 1:
		ans := int(math.Round(math.Sinh(float64(a))))
		return w9P(kp,
			fmt.Sprintf("A integral de 0 a %d de cosh x dx é igual a senh %d. Dê seu valor arredondado para o inteiro mais próximo. (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("senh %d é aproximadamente %.3f, que arredonda para %d.", a, math.Sinh(float64(a)), ans), f)
	case 2:
		ans := int(math.Round(math.Cosh(float64(a)) - 1))
		return w9P(kp,
			fmt.Sprintf("A integral de 0 a %d de senh x dx é igual a cosh %d - 1. Dê seu valor arredondado para o inteiro mais próximo. (digite um número)", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("cosh %d - 1 é aproximadamente %.3f, que arredonda para %d.", a, math.Cosh(float64(a))-1, ans), f)
	default:
		k := w9R(2, 12)
		w9I(f, "a", k)
		return w9P(kp,
			fmt.Sprintf("A integral de senh(%dx) dx é cosh(%dx)/%d + C. Dê o denominador. (digite um número)", k, k, k),
			strconv.Itoa(k),
			fmt.Sprintf("A regra da cadeia divide por %d, então o denominador é %d.", k, k), f)
	}
}

func w9SphericalRight(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w9R(40, 80)
		b := w9R(40, 80)
		w9I(f, "A", a)
		w9I(f, "B", b)
		ans := a + b
		return w9P(kp,
			fmt.Sprintf("Um triângulo esférico retângulo tem ângulos A = %d graus e B = %d graus além do ângulo reto. Dê A+B em graus. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("%d + %d = %d.", a, b, ans), f)
	case 2:
		a := w9R(30, 80)
		b := w9R(30, 80)
		w9I(f, "a", a)
		w9I(f, "b", b)
		c := math.Acos(math.Cos(float64(a)*math.Pi/180) * math.Cos(float64(b)*math.Pi/180))
		ans := w9Degrees(c)
		return w9P(kp,
			fmt.Sprintf("Em um triângulo esférico retângulo, cos c = cos a cos b. Dê a hipotenusa c em graus para a = %d e b = %d, arredondada para o grau mais próximo. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("cos c é aproximadamente %.3f, então c é aproximadamente %d graus.", math.Cos(c), ans), f)
	default:
		a := w9R(30, 70)
		b := w9R(30, 80)
		w9I(f, "a", a)
		w9I(f, "B", b)
		val := math.Cos(float64(a)*math.Pi/180) * math.Sin(float64(b)*math.Pi/180)
		ans := w9Degrees(math.Acos(val))
		return w9P(kp,
			fmt.Sprintf("Em um triângulo esférico retângulo, cos A = cos a sen B. Dê A em graus para a = %d e B = %d, arredondado para o grau mais próximo. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("cos A é aproximadamente %.3f, então A é aproximadamente %d graus.", val, ans), f)
	}
}

func w9SphericalPolar(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w9R(30, 120)
		w9I(f, "a", a)
		ans := 180 - a
		return w9P(kp,
			fmt.Sprintf("O triângulo polar de um triângulo esférico tem ângulo 180 - a oposto ao lado a. Dê esse ângulo para a = %d graus. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("180 - %d = %d.", a, ans), f)
	case 2:
		a := w9R(30, 120)
		w9I(f, "A", a)
		ans := 180 - a
		return w9P(kp,
			fmt.Sprintf("O triângulo polar tem lado 180 - A oposto ao ângulo A. Dê esse lado para A = %d graus. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("180 - %d = %d.", a, ans), f)
	default:
		a := w9R(40, 80)
		b := w9R(40, 80)
		c := w9R(40, 80)
		w9I(f, "A", a)
		w9I(f, "B", b)
		w9I(f, "C", c)
		ans := 540 - (a + b + c)
		return w9P(kp,
			fmt.Sprintf("Um triângulo esférico tem ângulos %d, %d e %d graus. Seu triângulo polar tem lados 180-A, 180-B e 180-C. Dê a soma desses três lados em graus. (digite um número)", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("540 - (%d + %d + %d) = %d.", a, b, c, ans), f)
	}
}

func w9SphericalPolygon(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := 4
		a := w9R(100, 140)
		w9I(f, "n", n)
		w9I(f, "A", a)
		ans := n*a - (n-2)*180
		return w9P(kp,
			fmt.Sprintf("Um quadrilátero esférico tem quatro ângulos iguais de %d graus. Seu excesso em graus é nA - (n-2)180 com n = 4. Dê o excesso. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("4 vezes %d menos 360 é %d.", a, ans), f)
	case 2:
		n := 5
		a := w9R(115, 140)
		w9I(f, "n", n)
		w9I(f, "A", a)
		ans := n*a - (n-2)*180
		return w9P(kp,
			fmt.Sprintf("Um pentágono esférico tem cinco ângulos iguais de %d graus. Seu excesso em graus é nA - (n-2)180 com n = 5. Dê o excesso. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("5 vezes %d menos 540 é %d.", a, ans), f)
	default:
		n := 6
		a := w9R(125, 150)
		w9I(f, "n", n)
		w9I(f, "A", a)
		ans := n*a - (n-2)*180
		return w9P(kp,
			fmt.Sprintf("Um hexágono esférico tem seis ângulos iguais de %d graus. Seu excesso em graus é nA - (n-2)180 com n = 6. Dê o excesso. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("6 vezes %d menos 720 é %d.", a, ans), f)
	}
}

func w9Gradian(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w9R(1, 12)
		w9I(f, "k", k)
		ans := 9 * k
		return w9P(kp,
			fmt.Sprintf("Converta %d grados para graus, usando 100 grados = 90 graus. (digite um número)", 10*k),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada 10 grados é 9 graus, então %d grados é %d graus.", 10*k, ans), f)
	case 2:
		k := w9R(1, 15)
		w9I(f, "k", k)
		ans := 10 * k
		return w9P(kp,
			fmt.Sprintf("Converta %d graus para grados, usando 90 graus = 100 grados. (digite um número)", 9*k),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada 9 graus é 10 grados, então %d graus é %d grados.", 9*k, ans), f)
	default:
		k := w9R(1, 6)
		w9I(f, "k", k)
		deg := 45 * k
		ans := 10 * deg / 9
		return w9P(kp,
			fmt.Sprintf("Converta %d graus para grados. (digite um número)", deg),
			strconv.Itoa(ans),
			fmt.Sprintf("%d vezes 10/9 é %d grados.", deg, ans), f)
	}
}

func w9Signed(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w9R(1, 35) * 10
		w9I(f, "k", k)
		ans := 360 - k
		return w9P(kp,
			fmt.Sprintf("Um ângulo mede -%d graus. Dê seu ângulo côngruo positivo em [0, 360). (digite um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Adicione uma volta completa: 360 - %d = %d.", k, ans), f)
	case 2:
		k := w9R(1, 35) * 10
		w9I(f, "k", k)
		return w9P(kp,
			fmt.Sprintf("Uma rotação no sentido horário de %d graus tem medida com sinal -k. Dê o módulo k. (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("O módulo é %d graus.", k), f)
	default:
		k := w9R(37, 100) * 10
		w9I(f, "k", k)
		ans := (360 - k%360) % 360
		return w9P(kp,
			fmt.Sprintf("Um ângulo mede -%d graus. Dê seu menor ângulo côngruo positivo em [0, 360). (digite um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Subtraia voltas completas e adicione uma se necessário: o resultado é %d graus.", ans), f)
	}
}

func w9Conditional(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w9R(10, 80)
		w9I(f, "A", a)
		ans := 90 - a
		return w9P(kp,
			fmt.Sprintf("Se A + B = 90 graus e A = %d graus, dê B. (digite um número)", a),
			strconv.Itoa(ans),
			fmt.Sprintf("B = 90 - %d = %d.", a, ans), f)
	case 2:
		a := w9R(30, 90)
		b := w9R(30, 90)
		w9I(f, "A", a)
		w9I(f, "B", b)
		ans := 180 - a - b
		return w9P(kp,
			fmt.Sprintf("Em um triângulo A + B + C = 180 graus. Se A = %d e B = %d, dê C. (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("C = 180 - %d - %d = %d.", a, b, ans), f)
	default:
		b := w9R(10, 80)
		w9I(f, "B", b)
		ans := 90 - b
		return w9P(kp,
			fmt.Sprintf("Se A + B = 90 graus e B + C = 90 graus, então A = C. Dê A quando B = %d graus. (digite um número)", b),
			strconv.Itoa(ans),
			fmt.Sprintf("A = 90 - %d = %d.", b, ans), f)
	}
}

func w9TangentTriple(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w9R(2, 20)
		w9I(f, "n", n)
		ans := 3*n*n - 1
		return w9P(kp,
			fmt.Sprintf("Se tan(theta) = 1/n e tan(3theta) = (3n^2-1)/(n(n^2-3)), dê o numerador para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("3 vezes %d ao quadrado menos 1 é %d.", n, ans), f)
	case 2:
		n := w9R(2, 20)
		w9I(f, "n", n)
		ans := n * (n*n - 3)
		return w9P(kp,
			fmt.Sprintf("Se tan(theta) = 1/n e tan(3theta) = (3n^2-1)/(n(n^2-3)), dê o denominador para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("%d vezes (%d ao quadrado menos 3) é %d.", n, n, ans), f)
	default:
		n := w9R(2, 20)
		w9I(f, "n", n)
		ans := 3*n - n*n*n
		return w9P(kp,
			fmt.Sprintf("Se tan(theta) = n, então tan(3theta) = (3n-n^3)/(1-3n^2). Dê o numerador para n = %d. (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("3 vezes %d menos %d ao cubo é %d.", n, n, ans), f)
	}
}
