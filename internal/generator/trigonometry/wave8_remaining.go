package trigonometry

// Wave 8 trigonometry remaining concepts. Every answer is an integer; rational
// results are requested as a numerator, a denominator or a reduced component.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave8Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"trig.ident.law_tangents":    "law_tangents",
		"trig.ident.mollweide":       "mollweide",
		"trig.adv.half_side":         "half_side",
		"trig.adv.napier":            "napier",
		"trig.spherical.law_sines":   "spherical_sines",
		"trig.spherical.law_cosines": "spherical_cosines",
		"trig.spherical.excess":      "spherical_excess",
		"trig.spherical.haversine":   "haversine",
		"trig.basics.exsecant":       "exsecant",
		"trig.adv.gudermannian":      "gudermannian",
		"trig.adv.weierstrass":       "weierstrass",
		"trig.adv.chebyshev_second":  "chebyshev_second",
		"trig.adv.ptolemy":           "ptolemy",
		"trig.adv.brahmagupta":       "brahmagupta",
		"trig.adv.machin":            "machin",
		"trig.adv.phasor":            "phasor",
	} {
		reg.Register(id, &w8TrigRemainingGen{kind: kind})
	}
}

type w8TrigRemainingGen struct{ kind string }

func (g *w8TrigRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "law_tangents":
		return w8LawTangents(kp)
	case "mollweide":
		return w8Mollweide(kp)
	case "half_side":
		return w8HalfSide(kp)
	case "napier":
		return w8Napier(kp)
	case "spherical_sines":
		return w8SphericalSines(kp)
	case "spherical_cosines":
		return w8SphericalCosines(kp)
	case "spherical_excess":
		return w8SphericalExcess(kp)
	case "haversine":
		return w8Haversine(kp)
	case "exsecant":
		return w8Exsecant(kp)
	case "gudermannian":
		return w8Gudermannian(kp)
	case "weierstrass":
		return w8Weierstrass(kp)
	case "chebyshev_second":
		return w8ChebyshevSecond(kp)
	case "ptolemy":
		return w8Ptolemy(kp)
	case "brahmagupta":
		return w8Brahmagupta(kp)
	case "machin":
		return w8Machin(kp)
	case "phasor":
		return w8Phasor(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w8RTrig(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w8RRightTriple() (int, int, int) {
	triples := [][3]int{{3, 4, 5}, {4, 3, 5}, {5, 12, 13}, {12, 5, 13}, {8, 15, 17}, {15, 8, 17}, {7, 24, 25}, {24, 7, 25}, {9, 40, 41}, {40, 9, 41}}
	t := triples[rand.Intn(len(triples))]
	return t[0], t[1], t[2]
}

func w8RGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func w8RI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w8LawTangents(kp int) generator.Problem {
	a, b, c := w8RRightTriple()
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "c", c)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para um triângulo retângulo com catetos opostos %d e %d, a lei das tangentes dá \\(\\tan((A-B)/2)=(a-b)/(a+b)\\). Qual é o numerador \\(a-b\\)? (digite um número)", a, b), strconv.Itoa(a-b),
			fmt.Sprintf("\\(a-b=%d-%d=%d\\).", a, b, a-b), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo triângulo com catetos opostos %d e %d, qual é o denominador \\(a+b\\)? (digite um número)", a, b), strconv.Itoa(a+b),
			fmt.Sprintf("\\(a+b=%d+%d=%d\\).", a, b, a+b), f)
	default:
		code := 2
		if a > b {
			code = 1
		}
		return w8RTrig(kp, fmt.Sprintf("Para os dois lados %d e %d, qual é oposto ao maior ângulo? Digite 1 para o primeiro e 2 para o segundo.", a, b), strconv.Itoa(code),
			fmt.Sprintf("O maior lado é oposto ao maior ângulo. A resposta é %d.", code), f)
	}
}

func w8Mollweide(kp int) generator.Problem {
	a, b, c := w8RRightTriple()
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "c", c)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para um triângulo retângulo com catetos %d e %d e hipotenusa %d, a fórmula de Mollweide dá \\((a+b)/c\\). Qual é o numerador \\(a+b\\)? (digite um número)", a, b, c), strconv.Itoa(a+b),
			fmt.Sprintf("\\(a+b=%d+%d=%d\\).", a, b, a+b), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com catetos %d e %d e hipotenusa %d, qual é o denominador \\(c\\) em \\((a+b)/c\\)? (digite um número)", a, b, c), strconv.Itoa(c),
			fmt.Sprintf("A hipotenusa é %d.", c), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com lados %d, %d e %d, qual é \\(a-b\\)? (digite um número)", a, b, c), strconv.Itoa(a-b),
			fmt.Sprintf("\\(a-b=%d-%d=%d\\).", a, b, a-b), f)
	}
}

func w8HalfSide(kp int) generator.Problem {
	a, b, c := w8RRightTriple()
	s := (a + b + c) / 2
	r := (a + b - c) / 2
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "c", c)
	w8RI(f, "s", s)
	w8RI(f, "r", r)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para um triângulo com lados %d, %d e %d, qual é o semiperímetro \\(s\\)? (digite um número)", a, b, c), strconv.Itoa(s),
			fmt.Sprintf("\\(s=(%d+%d+%d)/2=%d\\).", a, b, c, s), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com lados %d, %d e %d, qual é \\(s-a\\)? (digite um número)", a, b, c), strconv.Itoa(s-a),
			fmt.Sprintf("\\(s-a=%d-%d=%d\\).", s, a, s-a), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo retângulo com catetos %d e %d e hipotenusa %d, qual é o raio da circunferência inscrita \\(r=(a+b-c)/2\\)? (digite um número)", a, b, c), strconv.Itoa(r),
			fmt.Sprintf("\\(r=(%d+%d-%d)/2=%d\\).", a, b, c, r), f)
	}
}

func w8Napier(kp int) generator.Problem {
	a, b, c := w8RRightTriple()
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "c", c)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("A analogia de Napier para um triângulo retângulo dá \\(\\tan((A-B)/2)=(a-b)/(a+b)\\). Para os lados %d e %d, qual é o numerador \\(a-b\\)? (digite um número)", a, b), strconv.Itoa(a-b),
			fmt.Sprintf("\\(a-b=%d-%d=%d\\).", a, b, a-b), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com lados %d e %d, qual é o denominador \\(a+b\\)? (digite um número)", a, b), strconv.Itoa(a+b),
			fmt.Sprintf("\\(a+b=%d+%d=%d\\).", a, b, a+b), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para os lados %d, %d e %d, qual é \\(a+b+c\\)? (digite um número)", a, b, c), strconv.Itoa(a+b+c),
			fmt.Sprintf("\\(%d+%d+%d=%d\\).", a, b, c, a+b+c), f)
	}
}

func w8SphericalSines(kp int) generator.Problem {
	type sineCase struct {
		aN, aD, AN, AD, BN, BD, rN, rD int
	}
	cases := []sineCase{
		{3, 5, 4, 5, 5, 13, 15, 52},
		{4, 5, 3, 5, 5, 13, 20, 39},
		{3, 5, 5, 13, 3, 5, 117, 125},
		{5, 13, 3, 5, 4, 5, 20, 39},
		{5, 13, 4, 5, 3, 5, 15, 52},
		{4, 5, 5, 13, 5, 13, 4, 5},
		{3, 5, 8, 17, 5, 13, 51, 104},
		{4, 5, 8, 17, 5, 13, 17, 26},
		{3, 5, 7, 25, 5, 13, 75, 91},
		{3, 5, 5, 13, 5, 13, 3, 5},
	}
	c := cases[rand.Intn(len(cases))]
	f := map[string]string{}
	w8RI(f, "sin_a_num", c.aN)
	w8RI(f, "sin_a_den", c.aD)
	w8RI(f, "sin_A_num", c.AN)
	w8RI(f, "sin_A_den", c.AD)
	w8RI(f, "sin_B_num", c.BN)
	w8RI(f, "sin_B_den", c.BD)
	w8RI(f, "result_num", c.rN)
	w8RI(f, "result_den", c.rD)
	q := fmt.Sprintf("Em um triângulo esférico, \\(\\sin A=%d/%d\\), \\(\\sin a=%d/%d\\) e \\(\\sin B=%d/%d\\). A lei dos senos esférica dá \\(\\sin b=\\sin B\\sin a/\\sin A\\).", c.AN, c.AD, c.aN, c.aD, c.BN, c.BD)
	switch kp {
	case 1:
		return w8RTrig(kp, q+" Qual é o numerador de \\(\\sin b\\) na forma irredutível? (digite um número)", strconv.Itoa(c.rN),
			fmt.Sprintf("O valor reduzido é \\(%d/%d\\).", c.rN, c.rD), f)
	case 2:
		return w8RTrig(kp, q+" Qual é o denominador de \\(\\sin b\\) na forma irredutível? (digite um número)", strconv.Itoa(c.rD),
			fmt.Sprintf("O valor reduzido é \\(%d/%d\\).", c.rN, c.rD), f)
	default:
		return w8RTrig(kp, q+" Qual é o numerador reduzido de \\(\\sin b\\)? (digite um número)", strconv.Itoa(c.rN),
			fmt.Sprintf("O numerador reduzido é %d.", c.rN), f)
	}
}

func w8SphericalCosines(kp int) generator.Problem {
	type cosCase struct {
		caN, caD, saN, saD int
		cbN, cbD, sbN, sbD int
		cCN, cCD           int
		rcN, rcD           int
	}
	cases := []cosCase{
		{3, 5, 4, 5, 5, 13, 12, 13, 1, 2, 39, 65},
		{0, 1, 1, 1, 3, 5, 4, 5, 1, 2, 2, 5},
		{3, 5, 4, 5, 3, 5, 4, 5, 0, 1, 9, 25},
		{3, 5, 4, 5, 5, 13, 12, 13, -1, 2, -9, 65},
		{5, 13, 12, 13, 5, 13, 12, 13, 1, 2, 97, 169},
		{0, 1, 1, 1, 5, 13, 12, 13, 0, 1, 0, 1},
		{4, 5, 3, 5, 3, 5, 4, 5, 1, 2, 18, 25},
		{0, 1, 1, 1, 5, 13, 12, 13, 1, 1, 12, 13},
		{3, 5, 4, 5, 0, 1, 1, 1, 1, 2, 2, 5},
		{5, 13, 12, 13, 3, 5, 4, 5, -1, 2, -9, 65},
	}
	c := cases[rand.Intn(len(cases))]
	f := map[string]string{}
	w8RI(f, "cos_a_num", c.caN)
	w8RI(f, "cos_a_den", c.caD)
	w8RI(f, "sin_a_num", c.saN)
	w8RI(f, "sin_a_den", c.saD)
	w8RI(f, "cos_b_num", c.cbN)
	w8RI(f, "cos_b_den", c.cbD)
	w8RI(f, "sin_b_num", c.sbN)
	w8RI(f, "sin_b_den", c.sbD)
	w8RI(f, "cos_C_num", c.cCN)
	w8RI(f, "cos_C_den", c.cCD)
	w8RI(f, "cos_c_num", c.rcN)
	w8RI(f, "cos_c_den", c.rcD)
	q := fmt.Sprintf("Em um triângulo esférico, cos a=%d/%d, sin a=%d/%d, cos b=%d/%d, sin b=%d/%d e cos C=%d/%d.", c.caN, c.caD, c.saN, c.saD, c.cbN, c.cbD, c.sbN, c.sbD, c.cCN, c.cCD)
	switch kp {
	case 1:
		return w8RTrig(kp, q+" A lei dos cossenos esférica dá cos c. Qual é o numerador de cos c na forma irredutível? (digite um número)", strconv.Itoa(c.rcN),
			fmt.Sprintf("A lei dos cossenos esférica dá cos c = %d/%d.", c.rcN, c.rcD), f)
	case 2:
		return w8RTrig(kp, q+" Qual é o denominador de cos c na forma irredutível? (digite um número)", strconv.Itoa(c.rcD),
			fmt.Sprintf("O valor reduzido é \\(%d/%d\\).", c.rcN, c.rcD), f)
	default:
		code := 0
		if c.rcN < 0 {
			code = 1
		}
		return w8RTrig(kp, q+" cos c é negativo? Digite 1 para sim e 0 para não.", strconv.Itoa(code),
			fmt.Sprintf("O numerador reduzido é %d, então a resposta é %d.", c.rcN, code), f)
	}
}

func w8SphericalExcess(kp int) generator.Problem {
	A := w8TR(50, 100)
	B := w8TR(50, 100)
	C := w8TR(50, 100)
	sum := A + B + C
	if sum <= 180 {
		C += 181 - sum
		sum = A + B + C
	}
	E := sum - 180
	f := map[string]string{}
	w8RI(f, "A", A)
	w8RI(f, "B", B)
	w8RI(f, "C", C)
	w8RI(f, "sum", sum)
	w8RI(f, "excess", E)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Um triângulo esférico tem ângulos %d, %d e %d graus. Qual é o seu excesso esférico em graus? (digite um número)", A, B, C), strconv.Itoa(E),
			fmt.Sprintf("\\(E=A+B+C-180=%d\\).", E), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo esférico com ângulos %d, %d e %d, quanto é \\(A+B+C\\)? (digite um número)", A, B, C), strconv.Itoa(sum),
			fmt.Sprintf("\\(%d+%d+%d=%d\\).", A, B, C, sum), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo triângulo com excesso %d graus e \\(A+B=%d\\), quanto é \\(C\\)? (digite um número)", E, A+B), strconv.Itoa(C),
			fmt.Sprintf("\\(C=180+E-(A+B)=180+%d-%d=%d\\).", E, A+B, C), f)
	}
}

func w8Haversine(kp int) generator.Problem {
	angles := []int{0, 60, 90, 120, 180, 240, 270, 300, 360}
	fourHav := []int{0, 1, 2, 3, 4, 3, 2, 1, 0}
	i := rand.Intn(len(angles))
	theta := angles[i]
	m := w8TR(1, 2)
	f := map[string]string{}
	w8RI(f, "angle", theta)
	w8RI(f, "four_hav", fourHav[i])
	w8RI(f, "scale", m)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Quanto é \\(%d\\times4\\operatorname{hav}(%d^\\circ)\\)? (digite um número)", m, theta), strconv.Itoa(m*fourHav[i]),
			fmt.Sprintf("Quatro vezes o haversine é %d, então %d vezes ele é %d.", fourHav[i], m, m*fourHav[i]), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo ângulo \\(%d^\\circ\\), quanto é \\(%d\\times8\\operatorname{hav}(%d^\\circ)\\)? (digite um número)", theta, m, theta), strconv.Itoa(m*2*fourHav[i]),
			fmt.Sprintf("Oito vezes o haversine é %d, então %d vezes ele é %d.", 2*fourHav[i], m, m*2*fourHav[i]), f)
	default:
		code := 0
		if fourHav[i] >= 2 {
			code = 1
		}
		return w8RTrig(kp, fmt.Sprintf("Para \\(%d^\\circ\\), \\(\\operatorname{hav}(%d^\\circ)\\ge 1/2\\)? Digite 1 para sim e 0 para não.", theta, theta), strconv.Itoa(code),
			fmt.Sprintf("Quatro vezes o haversine é %d, então a resposta é %d.", fourHav[i], code), f)
	}
}

func w8Exsecant(kp int) generator.Problem {
	a, b, c := w8RRightTriple()
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "c", c)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para um triângulo retângulo com cateto adjacente %d e hipotenusa %d, qual é o numerador da exsecante \\(c-a\\)? (digite um número)", a, c), strconv.Itoa(c-a),
			fmt.Sprintf("\\(\\operatorname{exsec}\\theta=\\sec\\theta-1=(c-a)/a=%d/%d\\), então o numerador é %d.", c-a, a, c-a), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com cateto adjacente %d e hipotenusa %d, qual é o denominador da exsecante \\(a\\)? (digite um número)", a, c), strconv.Itoa(a),
			fmt.Sprintf("O denominador é o cateto adjacente %d.", a), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o triângulo com cateto adjacente %d e hipotenusa %d, quanto é \\(a\\) vezes a exsecante? (digite um número)", a, c), strconv.Itoa(c-a),
			fmt.Sprintf("\\(a(\\sec\\theta-1)=c-a=%d\\).", c-a), f)
	}
}

func w8Gudermannian(kp int) generator.Problem {
	k := w8TR(2, 20)
	f := map[string]string{}
	w8RI(f, "k", k)
	w8RI(f, "num", k*k-1)
	w8RI(f, "den", 2*k)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para \\(x=\\ln %d\\), qual é o numerador de \\(\\tan(\\operatorname{gd} x)\\) na forma irredutível? (digite um número)", k), strconv.Itoa(k*k-1),
			fmt.Sprintf("\\(\\tan(\\operatorname{gd} x)=\\sinh x=(%d-1/%d)/2=(%d)/%d\\), então o numerador é %d.", k, k, k*k-1, 2*k, k*k-1), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo \\(x=\\ln %d\\), qual é o denominador de \\(\\tan(\\operatorname{gd} x)\\)? (digite um número)", k), strconv.Itoa(2*k),
			fmt.Sprintf("O denominador é \\(2k=2\\times%d=%d\\).", k, 2*k), f)
	default:
		code := 0
		if k*k-1 > 2*k {
			code = 1
		}
		return w8RTrig(kp, fmt.Sprintf("Para \\(x=\\ln %d\\), \\(\\tan(\\operatorname{gd} x)>1\\)? Digite 1 para sim e 0 para não.", k), strconv.Itoa(code),
			fmt.Sprintf("Compare o numerador %d com o denominador %d. A resposta é %d.", k*k-1, 2*k, code), f)
	}
}

func w8Weierstrass(kp int) generator.Problem {
	t := w8TR(1, 20)
	f := map[string]string{}
	w8RI(f, "t", t)
	w8RI(f, "den", 1+t*t)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Com \\(t=\\tan(x/2)=%d\\), a substituição de Weierstrass dá \\(\\sin x=2t/(1+t^2)\\). Qual é o numerador \\(2t\\)? (digite um número)", t), strconv.Itoa(2*t),
			fmt.Sprintf("\\(2t=2\\times%d=%d\\).", t, 2*t), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo \\(t=%d\\), qual é o numerador \\(1-t^2\\) de \\(\\cos x\\)? (digite um número)", t), strconv.Itoa(1-t*t),
			fmt.Sprintf("\\(1-t^2=1-%d^2=%d\\).", t, 1-t*t), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o mesmo \\(t=%d\\), qual é o denominador comum \\(1+t^2\\)? (digite um número)", t), strconv.Itoa(1+t*t),
			fmt.Sprintf("\\(1+t^2=1+%d^2=%d\\).", t, 1+t*t), f)
	}
}

func w8ChebyshevSecond(kp int) generator.Problem {
	n := w8TR(1, 20)
	x := w8TR(-2, 2)
	f := map[string]string{}
	w8RI(f, "n", n)
	w8RI(f, "x", x)
	u := func(n, x int) int {
		if n == 0 {
			return 1
		}
		if n == 1 {
			return 2 * x
		}
		a, b := 1, 2*x
		for k := 2; k <= n; k++ {
			a, b = b, 2*x*b-a
		}
		return b
	}
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Para \\(U_n(x)\\) definido por \\(U_0=1\\), \\(U_1=2x\\) e \\(U_{n+1}=2xU_n-U_{n-1}\\), quanto é \\(U_{%d}(%d)\\)? (digite um número)", n, x), strconv.Itoa(u(n, x)),
			fmt.Sprintf("Aplique a recorrência até chegar a \\(U_{%d}(%d)=%d\\).", n, x, u(n, x)), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Qual é o coeficiente líder de \\(U_{%d}(x)\\)? (digite um número)", n), strconv.Itoa(1<<n),
			fmt.Sprintf("O termo líder de \\(U_n\\) é \\(2^n x^n\\), então o coeficiente é \\(2^{%d}=%d\\).", n, 1<<n), f)
	default:
		ans := n + 1
		if n%2 == 1 {
			ans = -(n + 1)
		}
		return w8RTrig(kp, fmt.Sprintf("Quanto é \\(U_{%d}(-1)\\)? (digite um número)", n), strconv.Itoa(ans),
			fmt.Sprintf("\\(U_n(-1)=(-1)^n(n+1)\\). Com \\(n=%d\\) o valor é %d.", n, ans), f)
	}
}

func w8Ptolemy(kp int) generator.Problem {
	a := w8TR(2, 12)
	b := w8TR(2, 12)
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Um retângulo tem lados %d e %d. O teorema de Ptolomeu diz que o produto de suas diagonais é \\(a^2+b^2\\). Quanto é esse produto? (digite um número)", a, b), strconv.Itoa(a*a+b*b),
			fmt.Sprintf("\\(%d^2+%d^2=%d+%d=%d\\).", a, b, a*a, b*b, a*a+b*b), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o retângulo com lados %d e %d, quanto é \\(ab\\)? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("\\(%d\\times%d=%d\\).", a, b, a*b), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o retângulo com lados %d e %d, quanto é \\((a^2+b^2)-ab\\)? (digite um número)", a, b), strconv.Itoa(a*a+b*b-a*b),
			fmt.Sprintf("\\(%d-%d=%d\\).", a*a+b*b, a*b, a*a+b*b-a*b), f)
	}
}

func w8Brahmagupta(kp int) generator.Problem {
	a := w8TR(2, 12)
	b := w8TR(2, 12)
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Um quadrilátero cíclico tem lados %d, %d, %d e %d. A fórmula de Brahmagupta dá sua área. Qual é a área? (digite um número)", a, b, a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O semiperímetro é %d. A área é \\(\\sqrt{%d\\cdot%d\\cdot%d\\cdot%d}=%d\\).", a+b, b, a, a, b, a*b), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o quadrilátero cíclico com lados %d, %d, %d e %d, qual é o semiperímetro? (digite um número)", a, b, a, b), strconv.Itoa(a+b),
			fmt.Sprintf("\\(s=(%d+%d+%d+%d)/2=%d\\).", a, b, a, b, a+b), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o quadrilátero cíclico com lados %d, %d, %d e %d, quanto é \\(s-a\\)? (digite um número)", a, b, a, b), strconv.Itoa(b),
			fmt.Sprintf("\\(s-a=(%d)-%d=%d\\).", a+b, a, b), f)
	}
}

func w8Machin(kp int) generator.Problem {
	type machinForm struct {
		k, a, b, sign int
	}
	forms := []machinForm{{4, 5, 239, -1}, {1, 2, 3, 1}, {2, 3, 7, 1}}
	form := forms[rand.Intn(len(forms))]
	k, a, b, sign := form.k, form.a, form.b, form.sign
	m := w8TR(1, 4)
	op := "+"
	if sign < 0 {
		op = "-"
	}
	f := map[string]string{}
	w8RI(f, "k", k)
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "sign", sign)
	w8RI(f, "scale", m)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Na fórmula do tipo Machin \\(\\pi/4=%d\\arctan(1/%d)%s\\arctan(1/%d)\\), quanto é %d vezes o coeficiente \\(k\\)? (digite um número)", k, a, op, b, m), strconv.Itoa(m*k),
			fmt.Sprintf("O coeficiente de \\(\\arctan(1/%d)\\) é %d.", a, k), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para \\(\\pi/4=%d\\arctan(1/%d)%s\\arctan(1/%d)\\), quanto é %d vezes a+b? (digite um número)", k, a, op, b, m), strconv.Itoa(m*(a+b)),
			fmt.Sprintf("\\(a+b=%d+%d=%d\\).", a, b, a+b), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para a fórmula \\(\\pi/4=%d\\arctan(1/%d)%s\\arctan(1/%d)\\), quanto é %d vezes k*a? (digite um número)", k, a, op, b, m), strconv.Itoa(m*k*a),
			fmt.Sprintf("\\(k\\times a=%d\\times%d=%d\\).", k, a, k*a), f)
	}
}

func w8Phasor(kp int) generator.Problem {
	a, b, r := w8RRightTriple()
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "r", r)
	switch kp {
	case 1:
		return w8RTrig(kp, fmt.Sprintf("Um fasor é \\(%d+%di\\). Qual é o seu módulo? (digite um número)", a, b), strconv.Itoa(r),
			fmt.Sprintf("\\(\\sqrt{%d^2+%d^2}=\\sqrt{%d}=%d\\).", a, b, a*a+b*b, r), f)
	case 2:
		return w8RTrig(kp, fmt.Sprintf("Para o fasor \\(%d+%di\\), qual é a sua parte real? (digite um número)", a, b), strconv.Itoa(a),
			fmt.Sprintf("A parte real é %d.", a), f)
	default:
		return w8RTrig(kp, fmt.Sprintf("Para o fasor \\(%d+%di\\), qual é a sua parte imaginária? (digite um número)", a, b), strconv.Itoa(b),
			fmt.Sprintf("A parte imaginária é %d.", b), f)
	}
}
