package complex

// Wave 4 complex analysis: twenty concepts. Every family asks for an integer
// invariant or a small exact value, and publishes the parameters in Facts so
// wave4_test.go can recompute the answer.
//
// Each knowledge point draws its own parameters and, where the mathematics
// offers more than one honest question, its own wording. The three ordinals
// therefore pose different problems instead of the same three problems under
// three labels, and one ordinal alone supplies well over ten distinct
// questions.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave4(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"complex.adv.roots_unity":               "roots_unity",
		"complex.adv.branches":                  "branches",
		"complex.adv.complex_powers":            "complex_powers",
		"complex.adv.trig_zeros":                "trig_zeros",
		"complex.adv.harmonic_conjugate":        "harmonic_conjugate",
		"complex.adv.poisson_kernel":            "poisson_kernel",
		"complex.adv.rouche":                    "rouche",
		"complex.adv.open_mapping":              "open_mapping",
		"complex.adv.casorati":                  "casorati",
		"complex.adv.picard":                    "picard",
		"complex.adv.analytic_continuation":     "analytic_continuation",
		"complex.adv.monodromy":                 "monodromy",
		"complex.adv.riemann_surface":           "riemann_surface",
		"complex.adv.elliptic":                  "elliptic",
		"complex.adv.modular_forms":             "modular_forms",
		"complex.adv.gamma":                     "gamma",
		"complex.adv.weierstrass_factorization": "weierstrass_factorization",
		"complex.adv.mittag_leffler":            "mittag_leffler",
		"complex.adv.schwarz_christoffel":       "schwarz_christoffel",
		"complex.adv.jensen":                    "jensen",
	} {
		reg.Register(id, &w4ComplexGen{kind: kind})
	}
}

type w4ComplexGen struct{ kind string }

func (g *w4ComplexGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "roots_unity":
		return w4RootsUnity(kp)
	case "branches":
		return w4Branches(kp)
	case "complex_powers":
		return w4ComplexPowers(kp)
	case "trig_zeros":
		return w4TrigZeros(kp)
	case "harmonic_conjugate":
		return w4HarmonicConjugate(kp)
	case "poisson_kernel":
		return w4PoissonKernel(kp)
	case "rouche":
		return w4Rouche(kp)
	case "open_mapping":
		return w4OpenMapping(kp)
	case "casorati":
		return w4Casorati(kp)
	case "picard":
		return w4Picard(kp)
	case "analytic_continuation":
		return w4AnalyticContinuation(kp)
	case "monodromy":
		return w4Monodromy(kp)
	case "riemann_surface":
		return w4RiemannSurface(kp)
	case "elliptic":
		return w4Elliptic(kp)
	case "modular_forms":
		return w4ModularForms(kp)
	case "gamma":
		return w4Gamma(kp)
	case "weierstrass_factorization":
		return w4Weierstrass(kp)
	case "mittag_leffler":
		return w4MittagLeffler(kp)
	case "schwarz_christoffel":
		return w4SchwarzChristoffel(kp)
	case "jensen":
		return w4Jensen(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4.", KPOrdinal: kp}
}

func w4C(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w4CI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w4CR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w4Phi(n int) int {
	c := 0
	for k := 1; k <= n; k++ {
		if gcdInt(k, n) == 1 {
			c++
		}
	}
	return c
}

func w4Fact(n int) int {
	r := 1
	for i := 2; i <= n; i++ {
		r *= i
	}
	return r
}

// w4Point writes a complex point without decoration the reader does not need:
// 3, 4i, -4i, 3+4i or 3-4i.
func w4Point(re, im int) string {
	switch {
	case im == 0:
		return strconv.Itoa(re)
	case re == 0:
		if im > 0 {
			return fmt.Sprintf("%di", im)
		}
		return fmt.Sprintf("-%di", -im)
	default:
		return fmtComplex(re, im)
	}
}

// w4SinZ writes sin z or sin(a z), keeping a unit coefficient implicit.
func w4SinZ(a int) string {
	if a == 1 {
		return "sen z"
	}
	return fmt.Sprintf("sin(%d z)", a)
}

// w4ZPow writes z or z^a, keeping a unit exponent implicit.
func w4ZPow(a int) string {
	if a == 1 {
		return "z"
	}
	return fmt.Sprintf("z^{%d}", a)
}

// w4PiMul writes pi or a pi, keeping a unit coefficient implicit.
func w4PiMul(a int) string {
	if a == 1 {
		return "pi"
	}
	return fmt.Sprintf("%d pi", a)
}

func w4RootsUnity(kp int) generator.Problem {
	n := w4CR(3, 16)
	f := map[string]string{}
	w4CI(f, "n", n)
	switch kp {
	case 1:
		if rand.Intn(2) == 0 {
			return w4C(kp, fmt.Sprintf("Quantas raízes n-ésimas da unidade distintas existem para n=%d? (insira um número)", n), strconv.Itoa(n),
				fmt.Sprintf("A equação z^{%d}=1 tem exatamente %d raízes distintas no plano complexo.", n, n), f)
		}
		return w4C(kp, fmt.Sprintf("As raízes %d-ésimas da unidade são os vértices de um polígono regular. Quantos vértices esse polígono tem? (insira um número)", n), strconv.Itoa(n),
			fmt.Sprintf("Cada uma das %d raízes é um vértice, e as raízes estão igualmente espaçadas ao redor do círculo unitário.", n), f)
	case 2:
		if rand.Intn(2) == 0 {
			return w4C(kp, fmt.Sprintf("Para n=%d, qual é a soma de todas as raízes n-ésimas da unidade? (insira um número)", n), "0",
				"As raízes são os vértices de um polígono regular centrado na origem, então sua soma vetorial é 0.", f)
		}
		product := 1
		if n%2 == 0 {
			product = -1
		}
		w4CI(f, "product", product)
		return w4C(kp, fmt.Sprintf("Para n=%d, qual é o produto de todas as raízes n-ésimas da unidade? (insira um número)", n), strconv.Itoa(product),
			fmt.Sprintf("As raízes são as raízes de z^{%d}-1, então seu produto é (-1)^{%d+1}=%d.", n, n, product), f)
	default:
		p := w4Phi(n)
		return w4C(kp, fmt.Sprintf("Para n=%d, quantas raízes n-ésimas da unidade são primitivas? (insira um número)", n), strconv.Itoa(p),
			fmt.Sprintf("Uma raiz primitiva tem ordem exatamente %d. Seu número é a função totiente de Euler phi(%d)=%d.", n, n, p), f)
	}
}

// w4Dirs lists points on the eight compass directions of the complex plane and
// the principal argument of each, in degrees. Principal arguments lie in
// (-180, 180].
var w4Dirs = []struct{ re, im, deg int }{
	{1, 0, 0},
	{1, 1, 45},
	{0, 1, 90},
	{-1, 1, 135},
	{-1, 0, 180},
	{-1, -1, -135},
	{0, -1, -90},
	{1, -1, -45},
}

func w4Branches(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		d := w4Dirs[rand.Intn(len(w4Dirs))]
		r := w4CR(2, 9)
		re, im := r*d.re, r*d.im
		w4CI(f, "n", r)
		w4CI(f, "re", re)
		w4CI(f, "im", im)
		return w4C(kp, fmt.Sprintf("Qual é o argumento principal de %s, em graus? (insira um número)", w4Point(re, im)), strconv.Itoa(d.deg),
			fmt.Sprintf("O ponto %s está a %d graus do eixo real positivo, dentro do intervalo principal (-180, 180], então seu argumento principal é %d graus.", w4Point(re, im), d.deg, d.deg), f)
	case 2:
		if rand.Intn(2) == 0 {
			r := w4CR(2, 14)
			w4CI(f, "n", r)
			return w4C(kp, fmt.Sprintf("No círculo |z|=%d, quantos pontos estão no corte de ramificação principal de Log? (insira um número)", r), "1",
				"O logaritmo principal tem corte ao longo do eixo real negativo. Esse raio encontra o círculo em exatamente um ponto, z=-"+strconv.Itoa(r)+".", f)
		}
		d := w4Dirs[rand.Intn(len(w4Dirs))]
		r := w4CR(2, 9)
		re, im := r*d.re, r*d.im
		onCut := 0
		if d.deg == 180 {
			onCut = 1
		}
		w4CI(f, "n", r)
		w4CI(f, "re", re)
		w4CI(f, "im", im)
		w4CI(f, "on_cut", onCut)
		place := "não está sobre"
		if onCut == 1 {
			place = "está sobre"
		}
		return w4C(kp, fmt.Sprintf("Para o Log principal, o ponto %s está no corte de ramificação? Insira 1 para sim e 0 para não.", w4Point(re, im)), strconv.Itoa(onCut),
			fmt.Sprintf("O corte é o eixo real negativo. O ponto %s %s esse raio.", w4Point(re, im), place), f)
	default:
		r := w4CR(2, 14)
		k := w4CR(1, 5)
		w4CI(f, "n", r)
		w4CI(f, "k", k)
		return w4C(kp, fmt.Sprintf("Para z=-%d+%di e z=-%d-%di, o logaritmo principal é contínuo através do corte? Insira 1 para sim e 0 para não.", r, k, r, k), "0",
			"Os argumentos principais se aproximam de +180 graus por cima do corte e de -180 graus por baixo, então os valores saltam 2 pi i e a função não é contínua através dele.", f)
	}
}

func w4ComplexPowers(kp int) generator.Problem {
	n := w4CR(1, 14)
	f := map[string]string{}
	w4CI(f, "n", n)
	re, im := 0, 0
	for k := 0; k <= n; k++ {
		c := 1
		for i := 1; i <= k; i++ {
			c = c * (n - i + 1) / i
		}
		switch k % 4 {
		case 0:
			re += c
		case 1:
			im += c
		case 2:
			re -= c
		case 3:
			im -= c
		}
	}
	w4CI(f, "real", re)
	w4CI(f, "imag", im)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Qual é a parte real de (1+i)^{%d}? (insira um número)", n), strconv.Itoa(re),
			fmt.Sprintf("Use (1+i)^2=2i e expanda. A parte real é %d.", re), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Qual é a parte imaginária de (1+i)^{%d}? (insira um número)", n), strconv.Itoa(im),
			fmt.Sprintf("Use (1+i)^2=2i e expanda. A parte imaginária é %d.", im), f)
	default:
		return w4C(kp, fmt.Sprintf("Qual é o módulo ao quadrado de (1+i)^{%d}? (insira um número)", n), strconv.Itoa(1<<n),
			fmt.Sprintf("O módulo de 1+i é sqrt(2), então o módulo ao quadrado da potência é 2^{%d}=%d.", n, 1<<n), f)
	}
}

func w4TrigZeros(kp int) generator.Problem {
	k := w4CR(1, 14)
	f := map[string]string{}
	w4CI(f, "k", k)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quantos zeros sin z tem no intervalo [-%s, %s]? (insira um número)", w4PiMul(k), w4PiMul(k)), strconv.Itoa(2*k+1),
			fmt.Sprintf("Os zeros são os múltiplos inteiros de pi. Há %d deles nesse intervalo.", 2*k+1), f)
	case 2:
		period := "2 pi"
		if k > 1 {
			period = fmt.Sprintf("2 pi/%d", k)
		}
		return w4C(kp, fmt.Sprintf("Quantos períodos completos de %s cabem no intervalo [0, 2 pi]? (insira um número)", w4SinZ(k)), strconv.Itoa(k),
			fmt.Sprintf("O período de %s é %s, então exatamente %d deles cabem em um intervalo de comprimento 2 pi.", w4SinZ(k), period, k), f)
	default:
		return w4C(kp, fmt.Sprintf("Quantos zeros cos z tem no intervalo [0, %d pi]? (digite um número)", 2*k), strconv.Itoa(2*k),
			fmt.Sprintf("Os zeros do cosseno são pi/2 mais múltiplos inteiros de pi. Há %d no intervalo.", 2*k), f)
	}
}

// w4HarmCase is one candidate for the harmonicity check. Every expression takes
// exactly one integer parameter, and the Laplacian quoted in why decides the
// answer.
type w4HarmCase struct {
	expr     string
	harmonic bool
	why      string
}

var w4HarmCases = []w4HarmCase{
	{"%d(x^2-y^2)", true, "u_xx=2a e u_yy=-2a, então o laplaciano é zero."},
	{"%d(x^2+y^2)", false, "u_xx=2a e u_yy=2a, então o laplaciano é 4a, que não é zero."},
	{"%dxy", true, "u_xx=0 e u_yy=0, então o laplaciano é zero."},
	{"%d(x^3-3xy^2)", true, "u_xx=6ax e u_yy=-6ax, então o laplaciano é zero."},
	{"%d(x^3+y^3)", false, "u_xx=6ax e u_yy=6ay, então o laplaciano é 6a(x+y), não identicamente zero."},
	{"%dx^2y", false, "u_xx=2ay, então o laplaciano não é identicamente zero."},
	{"%de^x sin y", true, "u_xx=a e^x sin y e u_yy=-a e^x sin y, então o laplaciano é zero."},
	{"%de^x cos y", true, "u_xx=a e^x cos y e u_yy=-a e^x cos y, então o laplaciano é zero."},
	{"%dx^2y^2", false, "u_xx=2ay^2 e u_yy=2ax^2, então o laplaciano não é identicamente zero."},
}

func w4HarmonicConjugate(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w4CR(1, 14)
		w4CI(f, "a", a)
		return w4C(kp, fmt.Sprintf("Para u=%d(x^2-y^2), qual é o coeficiente de xy em um conjugado harmônico v? (digite um número)", a), strconv.Itoa(2*a),
			fmt.Sprintf("As equações de Cauchy-Riemann dão v=2*%d xy mais uma constante, então o coeficiente é %d.", a, 2*a), f)
	case 2:
		a := w4CR(1, 12)
		c := w4HarmCases[rand.Intn(len(w4HarmCases))]
		expr := fmt.Sprintf(c.expr, a)
		w4CI(f, "a", a)
		if c.harmonic {
			w4CI(f, "harmonic", 1)
		} else {
			w4CI(f, "harmonic", 0)
		}
		answer := "0"
		if c.harmonic {
			answer = "1"
		}
		return w4C(kp, fmt.Sprintf("u=%s é harmônica? Digite 1 para sim e 0 para não.", expr), answer,
			fmt.Sprintf("Escreva a=%d. Então %s", a, c.why), f)
	default:
		a := w4CR(1, 6)
		x0 := w4CR(1, 4)
		y0 := w4CR(1, 4)
		v := 2 * a * x0 * y0
		w4CI(f, "a", a)
		w4CI(f, "x0", x0)
		w4CI(f, "y0", y0)
		return w4C(kp, fmt.Sprintf("Para u=%d(x^2-y^2), um conjugado harmônico é v=2*%d xy. Qual é v(%d,%d)? (digite um número)", a, a, x0, y0), strconv.Itoa(v),
			fmt.Sprintf("Substitua x=%d e y=%d: v=2*%d*%d*%d=%d.", x0, y0, a, x0, y0, v), f)
	}
}

func w4PoissonKernel(kp int) generator.Problem {
	rs := [][2]int{{1, 3}, {1, 2}, {3, 5}, {2, 3}, {5, 7}, {3, 4}, {4, 5}}
	r := rs[w4CR(0, len(rs)-1)]
	c := w4CR(1, 5)
	f := map[string]string{}
	w4CI(f, "r_num", r[0])
	w4CI(f, "r_den", r[1])
	w4CI(f, "scale", c)
	p0 := (r[1] + r[0]) / (r[1] - r[0])
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Qual é o núcleo de Poisson P_r(0) para r=%d/%d? (digite um número)", r[0], r[1]), strconv.Itoa(p0),
			fmt.Sprintf("Em theta=0, P_r=(1-r^2)/(1-r)^2=(1+r)/(1-r)=%d.", p0), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Para r=%d/%d, a qual valor tende a integral de Poisson do valor de fronteira constante %d? (digite um número)", r[0], r[1], c), strconv.Itoa(c),
			fmt.Sprintf("O núcleo de Poisson é uma identidade aproximada, então a integral tende ao valor de fronteira %d.", c), f)
	default:
		return w4C(kp, fmt.Sprintf("Para r=%d/%d, qual é a integral de %d P_r ao longo de uma volta completa? (digite um número)", r[0], r[1], c), strconv.Itoa(c),
			fmt.Sprintf("O núcleo de Poisson integra para 1, então multiplicá-lo por %d dá integral %d.", c, c), f)
	}
}

func w4Rouche(kp int) generator.Problem {
	n := w4CR(4, 7)
	m := w4CR(1, 2)
	a := w4CR(2, 4)
	f := map[string]string{}
	w4CI(f, "n", n)
	w4CI(f, "m", m)
	w4CI(f, "a", a)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Em |z|=1, temos |z^{%d}| < |%d z^{%d}|? Digite 1 para sim e 0 para não.", n, a, m), "1",
			fmt.Sprintf("No círculo unitário, |z^{%d}|=1 enquanto |%d z^{%d}|=%d, que é maior.", n, a, m, a), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Quantos zeros z^{%d}+%d z^{%d} tem dentro de |z|<1? (digite um número)", n, a, m), strconv.Itoa(m),
			fmt.Sprintf("O teorema de Rouché compara a função com %d z^{%d}, que tem um zero de ordem %d em 0.", a, m, m), f)
	default:
		return w4C(kp, fmt.Sprintf("O teorema de Rouché diz que z^{%d}+%d z^{%d} tem o mesmo número de zeros dentro de |z|<1 que qual monômio? Digite seu expoente.", n, a, m), strconv.Itoa(m),
			fmt.Sprintf("O termo dominante no círculo é %d z^{%d}, então a contagem de zeros é %d.", a, m, m), f)
	}
}

// w4AnalyticForms are entire nonconstant functions with one integer parameter.
var w4AnalyticForms = []string{
	"z^2+%d", "z^3+%dz", "e^z+%d", "sin z+%d", "cos z+%d", "z^4-%dz^2", "e^{%dz}",
}

// w4NonAnalyticForms are functions that fail the hypothesis of the open mapping
// theorem because they are not analytic.
var w4NonAnalyticForms = []string{"conjugado de z", "|z|^2", "Re z", "Im z+%d"}

func w4OpenMapping(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w4CR(1, 12)
		expr := fmt.Sprintf(w4AnalyticForms[rand.Intn(len(w4AnalyticForms))], a)
		w4CI(f, "a", a)
		w4CI(f, "applies", 1)
		return w4C(kp, fmt.Sprintf("Para a função analítica não constante f(z)=%s, a imagem de um conjunto aberto é aberta? Digite 1 para sim e 0 para não.", expr), "1",
			"O teorema da aplicação aberta diz que toda função analítica não constante leva conjuntos abertos em conjuntos abertos.", f)
	case 2:
		a := w4CR(1, 9)
		if rand.Intn(2) == 0 {
			a = -a
		}
		w4CI(f, "a", a)
		return w4C(kp, fmt.Sprintf("Para a função constante f(z)=%d, a imagem do disco unitário aberto é aberta? Digite 1 para sim e 0 para não.", a), "0",
			fmt.Sprintf("Uma aplicação constante leva o disco ao único ponto %d, e um ponto não é aberto no plano.", a), f)
	default:
		a := w4CR(1, 12)
		applies := 0
		forms := w4NonAnalyticForms
		why := "A função não é analítica, então a hipótese do teorema da aplicação aberta falha."
		if rand.Intn(2) == 0 {
			forms = w4AnalyticForms
			applies = 1
			why = "A função é não constante e analítica, então o teorema se aplica."
		}
		expr := fmt.Sprintf(forms[rand.Intn(len(forms))], a)
		w4CI(f, "a", a)
		w4CI(f, "applies", applies)
		return w4C(kp, fmt.Sprintf("O teorema da aplicação aberta se aplica a f(z)=%s no disco unitário? Digite 1 para sim e 0 para não.", expr), strconv.Itoa(applies), why, f)
	}
}

// w4SingCase is one function with an isolated singularity at 0. omitZero says
// whether 0 is missing from its image near 0.
type w4SingCase struct {
	expr     string
	omitZero bool
	why      string
}

var w4CasoratiCases = []w4SingCase{
	{"e^{%d/z}", true, "A exponencial nunca é zero."},
	{"%de^{1/z}", true, "Um múltiplo não nulo da exponencial nunca é zero."},
	{"e^{1/(%dz)}", true, "A exponencial nunca é zero."},
	{"e^{%d/z}+1", false, "Ela atinge zero onde e^{%d/z}=-1."},
	{"e^{%d/z}-1", false, "Ela atinge zero onde e^{%d/z}=1."},
	{"e^{%d/z}+i", false, "Ela atinge zero onde e^{%d/z}=-i."},
	{"sin(%d/z)", false, "Ela atinge zero sempre que %d/z é um múltiplo inteiro de pi."},
	{"cos(%d/z)", false, "Ela atinge zero sempre que %d/z é pi/2 mais um múltiplo inteiro de pi."},
	{"sinh(%d/z)", false, "Ela atinge zero sempre que %d/z é um múltiplo inteiro de pi i."},
}

func w4Casorati(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		a := w4CR(1, 14)
		w4CI(f, "a", a)
		w4CI(f, "coeff", a)
		if rand.Intn(2) == 0 {
			return w4C(kp, fmt.Sprintf("A expansão de Laurent de f(z)=e^{%d/z} em torno de 0 tem coeficiente de z^{-1} igual a quê? (digite um número)", a), strconv.Itoa(a),
				fmt.Sprintf("A expansão contém o termo %d/z, então o coeficiente de z^{-1} é %d.", a, a), f)
		}
		return w4C(kp, fmt.Sprintf("A expansão de Laurent de f(z)=%de^{1/z} em torno de 0 tem coeficiente de z^{-1} igual a quê? (digite um número)", a), strconv.Itoa(a),
			fmt.Sprintf("A expansão contém o termo %d/z, então o coeficiente de z^{-1} é %d.", a, a), f)
	case 2:
		a := w4CR(1, 14)
		c := w4CasoratiCases[rand.Intn(len(w4CasoratiCases))]
		expr := fmt.Sprintf(c.expr, a)
		w4CI(f, "a", a)
		if c.omitZero {
			w4CI(f, "omit_zero", 1)
		} else {
			w4CI(f, "omit_zero", 0)
		}
		answer := "0"
		if c.omitZero {
			answer = "1"
		}
		return w4C(kp, fmt.Sprintf("f(z)=%s omite o valor 0 perto de 0? Digite 1 para sim e 0 para não.", expr), answer, c.why, f)
	default:
		a := w4CR(1, 14)
		c := w4CasoratiCases[rand.Intn(len(w4CasoratiCases))]
		expr := fmt.Sprintf(c.expr, a)
		w4CI(f, "a", a)
		return w4C(kp, fmt.Sprintf("Pelo teorema de Casorati-Weierstrass, a imagem de uma vizinhança perfurada de 0 por f(z)=%s é densa no plano? Digite 1 para sim e 0 para não.", expr), "1",
			"A função tem uma singularidade essencial em 0, então Casorati-Weierstrass diz que sua imagem em toda vizinhança perfurada é densa.", f)
	}
}

// w4PicardCases lists functions near an isolated singularity and how many
// values each omits there.
type w4PicardCase struct {
	expr    string
	omitted int
	why     string
}

var w4PicardCases = []w4PicardCase{
	{"e^{%d/z}", 1, "A exponencial omite apenas 0."},
	{"%de^{1/z}", 1, "Um múltiplo não nulo da exponencial omite apenas 0."},
	{"e^{1/(%dz)}", 1, "A exponencial omite apenas 0."},
	{"e^{%d/z}+1", 1, "A exponencial deslocada omite apenas 1."},
	{"e^{%d/z}-1", 1, "A exponencial deslocada omite apenas -1."},
	{"e^{%d/z}+i", 1, "A exponencial deslocada omite apenas -i."},
	{"sin(%d/z)", 0, "O seno é sobrejetor no plano, então não omite nenhum valor."},
	{"cos(%d/z)", 0, "O cosseno é sobrejetor no plano, então não omite nenhum valor."},
	{"sinh(%d/z)", 0, "O seno hiperbólico é sobrejetor no plano, então não omite nenhum valor."},
	{"cosh(%d/z)", 0, "O cosseno hiperbólico é sobrejetor no plano, então não omite nenhum valor."},
}

func w4Picard(kp int) generator.Problem {
	a := w4CR(1, 14)
	c := w4PicardCases[rand.Intn(len(w4PicardCases))]
	expr := fmt.Sprintf(c.expr, a)
	f := map[string]string{}
	w4CI(f, "a", a)
	w4CI(f, "omitted", c.omitted)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("O grande teorema de Picard diz que perto da singularidade essencial de f(z)=%s, a função omite no máximo quantos valores? (digite um número)", expr), "1",
			"No máximo um valor pode ser omitido em toda vizinhança perfurada de uma singularidade essencial.", f)
	case 2:
		return w4C(kp, fmt.Sprintf("Quantos valores f(z)=%s omite perto de 0? (digite um número)", expr), strconv.Itoa(c.omitted), c.why, f)
	default:
		return w4C(kp, fmt.Sprintf("f(z)=%s pode omitir dois valores distintos perto de 0? Digite 1 para sim e 0 para não.", expr), "0",
			"O teorema de Picard permite no máximo um valor omitido perto de uma singularidade essencial, então dois não podem ser omitidos.", f)
	}
}

func w4AnalyticContinuation(kp int) generator.Problem {
	a := w4CR(2, 15)
	f := map[string]string{}
	w4CI(f, "a", a)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Qual é o raio de convergência em torno de 0 de 1/(1-z/%d)? (digite um número)", a), strconv.Itoa(a),
			fmt.Sprintf("A singularidade mais próxima é o polo em z=%d, então o raio é %d.", a, a), f)
	case 2:
		return w4C(kp, fmt.Sprintf("A continuação analítica de 1/(1-z/%d) é avaliada em z=%d. Qual é o valor? (digite um número)", a, a+1), strconv.Itoa(-a),
			fmt.Sprintf("1/(1-(%d)/%d)=1/(-1/%d)=-%d.", a+1, a, a, a), f)
	default:
		return w4C(kp, fmt.Sprintf("1/(1-z/%d) pode ser continuada analiticamente por todo ponto do círculo |z|=%d exceto z=%d? Digite 1 para sim e 0 para não.", a, a, a), "1",
			fmt.Sprintf("A única obstrução no círculo é o polo em z=%d, então todo outro ponto do círculo é um ponto regular da continuação.", a), f)
	}
}

func w4Monodromy(kp int) generator.Problem {
	m := w4CR(1, 14)
	n := w4CR(1, 14)
	f := map[string]string{}
	w4CI(f, "m", m)
	w4CI(f, "n", n)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quando log(z^%d) é continuado uma vez ao redor da origem, por quantas vezes 2 pi i ele varia? (digite um número)", m), strconv.Itoa(m),
			fmt.Sprintf("log(z^%d)=%d log z mais uma constante, então uma volta acrescenta %d vezes 2 pi i.", m, m, m), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Após %d voltas ao redor da origem, quantas vezes 2 pi i log z varia? (digite um número)", n), strconv.Itoa(n),
			fmt.Sprintf("Cada volta acrescenta 2 pi i, então %d voltas acrescentam %d vezes 2 pi i.", n, n), f)
	default:
		return w4C(kp, fmt.Sprintf("log(z^%d) retorna ao seu ramo original após uma volta ao redor da origem? Digite 1 para sim e 0 para não.", m), "0",
			fmt.Sprintf("Uma volta acrescenta %d vezes 2 pi i, que é diferente de zero, então a monodromia é não trivial.", m), f)
	}
}

// w4RootExpr writes z^{1/n} or (z-a)^{1/n}, omitting a zero shift.
func w4RootExpr(a, n int) string {
	if a == 0 {
		return fmt.Sprintf("z^{1/%d}", n)
	}
	return fmt.Sprintf("(z-%d)^{1/%d}", a, n)
}

func w4RiemannSurface(kp int) generator.Problem {
	n := w4CR(2, 15)
	a := w4CR(0, 9)
	f := map[string]string{}
	w4CI(f, "n", n)
	w4CI(f, "a", a)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quantas folhas tem a superfície de Riemann de %s? (digite um número)", w4RootExpr(a, n)), strconv.Itoa(n),
			fmt.Sprintf("Continuar %s uma vez ao redor de seu ponto de ramificação o multiplica por uma raiz %d-ésima primitiva da unidade, então %d folhas são necessárias.", w4RootExpr(a, n), n, n), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Para %s, em qual ponto real está o ponto de ramificação? (digite a coordenada)", w4RootExpr(a, n)), strconv.Itoa(a),
			fmt.Sprintf("A função %s é singular no ponto onde seu argumento se anula, ou seja, z=%d.", w4RootExpr(a, n), a), f)
	default:
		model := fmt.Sprintf("w^{%d}=z", n)
		where := "a origem"
		if a != 0 {
			model = fmt.Sprintf("w^{%d}=z-%d", n, a)
			where = fmt.Sprintf("z=%d", a)
		}
		return w4C(kp, fmt.Sprintf("Para o modelo local %s próximo ao ponto de ramificação %s, a projeção para z é quantas-para-uma longe do ponto de ramificação? (digite um número)", model, where), strconv.Itoa(n),
			fmt.Sprintf("O modelo local é uma cobertura de %d folhas, então a projeção é %d-para-uma longe do ponto de ramificação.", n, n), f)
	}
}

// w4EllCases lists nonconstant elliptic functions and the order of their pole in
// one fundamental parallelogram.
type w4EllCase struct {
	expr  string
	poles int
}

var w4EllCases = []w4EllCase{
	{"wp(z)+%d", 2},
	{"wp(z)^2+%d", 4},
	{"wp'(z)^2+%d", 6},
	{"wp(z)wp'(z)+%d", 5},
	{"%dwp(z)", 2},
	{"wp(z)^3+%d", 6},
}

func w4Elliptic(kp int) generator.Problem {
	a := w4CR(1, 12)
	c := w4EllCases[rand.Intn(len(w4EllCases))]
	expr := fmt.Sprintf(c.expr, a)
	f := map[string]string{}
	w4CI(f, "a", a)
	w4CI(f, "poles", c.poles)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quantos períodos independentes tem a função elíptica não constante %s? (digite um número)", expr), "2",
			"Uma função elíptica é duplamente periódica, então sua rede de períodos tem posto 2.", f)
	case 2:
		return w4C(kp, fmt.Sprintf("Qual é a soma dos resíduos de %s em um paralelogramo fundamental? (digite um número)", expr), "0",
			"A soma dos resíduos é zero porque as integrais de fronteira se cancelam em pares.", f)
	default:
		return w4C(kp, fmt.Sprintf("Contando a multiplicidade, quantos polos tem %s em um paralelogramo fundamental? (digite um número)", expr), strconv.Itoa(c.poles),
			fmt.Sprintf("wp tem um polo duplo em cada ponto da rede e wp' tem um polo triplo, então esta combinação tem um polo de ordem %d.", c.poles), f)
	}
}

// w4WeightForm writes a modular form such as E4, E6 or Delta and omits a unit
// exponent.
func w4WeightForm(base string, n int) string {
	if n == 1 {
		return base
	}
	return fmt.Sprintf("%s^{%d}", base, n)
}

func w4ModularForms(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w4CR(1, 14)
		w4CI(f, "k", k)
		expr := w4WeightForm("E4", k)
		why := "E4 tem peso 4."
		if k > 1 {
			why = fmt.Sprintf("Cada E4 tem peso 4, então a %d-ésima potência tem peso %d.", k, 4*k)
		}
		return w4C(kp, fmt.Sprintf("Qual é o peso de %s? (digite um número)", expr), strconv.Itoa(4*k), why, f)
	case 2:
		p := w4CR(0, 4)
		q := w4CR(1, 12)
		w4CI(f, "p", p)
		w4CI(f, "q", q)
		expr := w4WeightForm("E6", q)
		if p > 0 {
			expr = w4WeightForm("E4", p) + " " + w4WeightForm("E6", q)
		}
		weight := 4*p + 6*q
		return w4C(kp, fmt.Sprintf("Qual é o peso de %s? (digite um número)", expr), strconv.Itoa(weight),
			fmt.Sprintf("E4 tem peso 4 e E6 tem peso 6, então o produto tem peso 4*%d+6*%d=%d.", p, q, weight), f)
	default:
		k := w4CR(1, 12)
		m := w4CR(0, 3)
		w4CI(f, "k", k)
		w4CI(f, "m", m)
		expr := w4WeightForm("Delta", k)
		if m > 0 {
			expr = w4WeightForm("Delta", k) + " " + w4WeightForm("E4", m)
		}
		weight := 12*k + 4*m
		return w4C(kp, fmt.Sprintf("Qual é o peso de %s? (digite um número)", expr), strconv.Itoa(weight),
			fmt.Sprintf("Delta tem peso 12 e E4 tem peso 4, então o produto tem peso 12*%d+4*%d=%d.", k, m, weight), f)
	}
}

func w4Gamma(kp int) generator.Problem {
	n := w4CR(1, 12)
	k := w4CR(1, 14)
	f := map[string]string{}
	w4CI(f, "n", n)
	w4CI(f, "k", k)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quanto é Gamma(%d)? (digite um número)", n), strconv.Itoa(w4Fact(n-1)),
			fmt.Sprintf("Para um inteiro positivo n, Gamma(n)=(n-1)!. Aqui Gamma(%d)=%d.", n, w4Fact(n-1)), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Quantos polos Gamma tem no conjunto {0,-1,...,-%d}? (digite um número)", k), strconv.Itoa(k+1),
			fmt.Sprintf("Gamma tem um polo simples em todo inteiro não positivo. O conjunto contém %d deles.", k+1), f)
	default:
		return w4C(kp, fmt.Sprintf("Qual é a ordem do polo de Gamma em z=-%d? (digite um número)", k), "1",
			"Todo polo de Gamma é simples, então a ordem é 1.", f)
	}
}

func w4Weierstrass(kp int) generator.Problem {
	a := w4CR(1, 12)
	f := map[string]string{}
	w4CI(f, "a", a)
	switch kp {
	case 1:
		m := w4CR(1, 3)
		w4CI(f, "m", m)
		expr := w4SinZ(a)
		if m > 1 {
			expr = fmt.Sprintf("%s^%d", w4SinZ(a), m)
		}
		return w4C(kp, fmt.Sprintf("Qual é a ordem do zero de %s em z=0? (digite um número)", expr), strconv.Itoa(m),
			fmt.Sprintf("%s tem um zero simples em 0, então sua %d-ésima potência tem um zero de ordem %d.", w4SinZ(a), m, m), f)
	case 2:
		k := w4CR(1, 4)
		w4CI(f, "k", k)
		count := 2*k*a - 1
		zeroWord := "zeros"
		if count == 1 {
			zeroWord = "zero"
		}
		disk := "pi"
		if k > 1 {
			disk = fmt.Sprintf("%d pi", k)
		}
		return w4C(kp, fmt.Sprintf("Quantos zeros %s tem em |z|<%s? (digite um número)", w4SinZ(a), disk), strconv.Itoa(count),
			fmt.Sprintf("Os zeros são m pi/%d com |m|<%d, então há %d %s.", a, k*a, count, zeroWord), f)
	default:
		return w4C(kp, fmt.Sprintf("Para %s, o fator elementar para o zero em 0 é z. Digite 1 para sim e 0 para não.", w4SinZ(a)), "1",
			"O primeiro fator elementar de Weierstrass para um zero em 0 é z.", f)
	}
}

func w4MittagLeffler(kp int) generator.Problem {
	k := w4CR(1, 14)
	f := map[string]string{}
	w4CI(f, "k", k)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Quantos polos csc z tem em [-%s, %s]? (digite um número)", w4PiMul(k), w4PiMul(k)), strconv.Itoa(2*k+1),
			fmt.Sprintf("Os polos são os múltiplos inteiros de pi. Há %d deles no intervalo.", 2*k+1), f)
	case 2:
		res := 1
		if k%2 == 1 {
			res = -1
		}
		return w4C(kp, fmt.Sprintf("Qual é o resíduo de csc z em z=%s? (digite um número)", w4PiMul(k)), strconv.Itoa(res),
			fmt.Sprintf("O resíduo de csc z em um múltiplo inteiro k pi é (-1)^k. Aqui k=%d, então o resíduo é %d.", k, res), f)
	default:
		return w4C(kp, fmt.Sprintf("Para o intervalo dobrado [-%s, %s], quantos polos csc z tem? (digite um número)", w4PiMul(2*k), w4PiMul(2*k)), strconv.Itoa(4*k+1),
			fmt.Sprintf("Os múltiplos inteiros de pi no intervalo dão %d polos.", 4*k+1), f)
	}
}

func w4SchwarzChristoffel(kp int) generator.Problem {
	n := w4CR(3, 15)
	m := w4CR(2, 13)
	f := map[string]string{}
	w4CI(f, "n", n)
	w4CI(f, "m", m)
	switch kp {
	case 1:
		return w4C(kp, fmt.Sprintf("Uma transformação de Schwarz-Christoffel envia o semiplano superior para um polígono com %d lados. Qual é a soma de seus ângulos internos em unidades de pi? (digite um número)", n), strconv.Itoa(n-2),
			fmt.Sprintf("Um polígono com %d lados tem ângulos internos que somam (%d-2) pi, o que é %d unidades de pi.", n, n, n-2), f)
	case 2:
		return w4C(kp, fmt.Sprintf("Para um ângulo interno pi/%d em um vértice, o expoente de Schwarz-Christoffel é alpha/pi-1=(1-%d)/%d. Qual é o seu denominador? (digite um número)", m, m, m), strconv.Itoa(m),
			fmt.Sprintf("O expoente é 1/%d-1=(1-%d)/%d, e essa fração está na forma irredutível, então seu denominador é %d.", m, m, m, m), f)
	default:
		return w4C(kp, fmt.Sprintf("Para um polígono com %d vértices, qual é a soma dos expoentes de Schwarz-Christoffel alpha/pi-1? (digite um número)", n), "-2",
			"A soma dos ângulos externos é 2 pi, então a soma dos expoentes é -2.", f)
	}
}

func w4Jensen(kp int) generator.Problem {
	a := w4CR(1, 12)
	f := map[string]string{}
	w4CI(f, "a", a)
	switch kp {
	case 1:
		zeroWord := "zeros"
		if a == 1 {
			zeroWord = "zero"
		}
		return w4C(kp, fmt.Sprintf("Quantos zeros %s(z-1) tem dentro de |z|<1/2? (digite um número)", w4ZPow(a)), strconv.Itoa(a),
			fmt.Sprintf("O fator %s contribui com %d %s em 0, enquanto z-1 não tem zero dentro do pequeno disco.", w4ZPow(a), a, zeroWord), f)
	case 2:
		r := w4CR(1, 14)
		w4CI(f, "r", r)
		return w4C(kp, fmt.Sprintf("Se uma função analítica não tem zeros em |z|<%d, a fórmula de Jensen se reduz a log|f(0)| = a média de log|f(%d e^{i theta})|? Digite 1 para sim e 0 para não.", r, r), "1",
			"Sem zeros, a soma sobre os zeros é vazia, então a fórmula se reduz à identidade do valor médio.", f)
	default:
		b := w4CR(2, 6)
		w4CI(f, "b", b)
		return w4C(kp, fmt.Sprintf("Quantos zeros %s(z-1) tem dentro de |z|<%d? (digite um número)", w4ZPow(a), b), strconv.Itoa(a+1),
			fmt.Sprintf("O fator %s contribui com %d zeros e z-1 contribui com mais um, todos dentro do disco de raio %d.", w4ZPow(a), a, b), f)
	}
}
