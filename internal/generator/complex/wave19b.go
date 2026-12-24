package complex

import (
	"fmt"
	"math/big"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 19, remaining families: polynomials, residue bookkeeping and special
// functions. Every answer is an integer or an integer count so the grader and
// the test share one representation.

func registerWave19Rest(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"complex.poly.fta":               "poly_fta",
		"complex.poly.vieta_sum":         "poly_vieta_sum",
		"complex.poly.vieta_product":     "poly_vieta_product",
		"complex.poly.unity_sum":         "poly_unity_sum",
		"complex.poly.cyclotomic":        "poly_cyclotomic",
		"complex.poly.chebyshev":         "poly_chebyshev",
		"complex.poly.discriminant":      "poly_discriminant",
		"complex.poly.conjugate_pairs":   "poly_conjugate_pairs",
		"complex.poly.multiplicity":      "poly_multiplicity",
		"complex.poly.resultant":         "poly_resultant",
		"complex.meth.simple_pole":       "meth_simple_pole",
		"complex.meth.higher_pole":       "meth_higher_pole",
		"complex.meth.partial_fractions": "meth_partial_fractions",
		"complex.meth.residue_sum":       "meth_residue_sum",
		"complex.meth.winding":           "meth_winding",
		"complex.meth.pole_count":        "meth_pole_count",
		"complex.meth.zero_count":        "meth_zero_count",
		"complex.meth.order":             "meth_order",
		"complex.meth.jordan":            "meth_jordan",
		"complex.meth.branch_cut":        "meth_branch_cut",
		"complex.spec.gamma_half":        "spec_gamma_half",
		"complex.spec.beta":              "spec_beta",
		"complex.spec.zeta_even":         "spec_zeta_even",
		"complex.spec.theta":             "spec_theta",
		"complex.spec.bessel":            "spec_bessel",
		"complex.spec.airy":              "spec_airy",
		"complex.spec.hypergeometric":    "spec_hypergeometric",
		"complex.spec.polygamma":         "spec_polygamma",
		"complex.spec.erf":               "spec_erf",
		"complex.spec.polylog":           "spec_polylog",
	} {
		reg.Register(id, &w19RestGen{kind: kind})
	}
}

type w19RestGen struct{ kind string }

func (g *w19RestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "poly_fta":
		return w19PolyFTA(o)
	case "poly_vieta_sum":
		return w19PolyVietaSum(o)
	case "poly_vieta_product":
		return w19PolyVietaProduct(o)
	case "poly_unity_sum":
		return w19PolyUnitySum(o)
	case "poly_cyclotomic":
		return w19PolyCyclotomic(o)
	case "poly_chebyshev":
		return w19PolyChebyshev(o)
	case "poly_discriminant":
		return w19PolyDiscriminant(o)
	case "poly_conjugate_pairs":
		return w19PolyConjugatePairs(o)
	case "poly_multiplicity":
		return w19PolyMultiplicity(o)
	case "poly_resultant":
		return w19PolyResultant(o)
	case "meth_simple_pole":
		return w19MethSimplePole(o)
	case "meth_higher_pole":
		return w19MethHigherPole(o)
	case "meth_partial_fractions":
		return w19MethPartialFractions(o)
	case "meth_residue_sum":
		return w19MethResidueSum(o)
	case "meth_winding":
		return w19MethWinding(o)
	case "meth_pole_count":
		return w19MethPoleCount(o)
	case "meth_zero_count":
		return w19MethZeroCount(o)
	case "meth_order":
		return w19MethOrder(o)
	case "meth_jordan":
		return w19MethJordan(o)
	case "meth_branch_cut":
		return w19MethBranchCut(o)
	case "spec_gamma_half":
		return w19SpecGammaHalf(o)
	case "spec_beta":
		return w19SpecBeta(o)
	case "spec_zeta_even":
		return w19SpecZetaEven(o)
	case "spec_theta":
		return w19SpecTheta(o)
	case "spec_bessel":
		return w19SpecBessel(o)
	case "spec_airy":
		return w19SpecAiry(o)
	case "spec_hypergeometric":
		return w19SpecHypergeometric(o)
	case "spec_polygamma":
		return w19SpecPolygamma(o)
	case "spec_erf":
		return w19SpecErf(o)
	case "spec_polylog":
		return w19SpecPolylog(o)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w19PolyFTA(o int) generator.Problem {
	d := w19N(2, 60)
	f := map[string]string{}
	w19I(f, "d", d)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Quantas raízes complexas, contadas com multiplicidade, tem um polinômio de grau %d? (insira um número inteiro)", d),
			strconv.Itoa(d), "O teorema fundamental dá uma raiz por grau.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é o menor número de raízes que um polinômio não constante de grau %d deve ter? (insira um número inteiro)", d),
			"1", "Todo polinômio complexo não constante tem pelo menos uma raiz.", f)
	default:
		return w19P(o, fmt.Sprintf("Um polinômio de grau %d se fatora em quantos fatores lineares sobre os números complexos? (insira um número inteiro)", d),
			strconv.Itoa(d), "Cada fator linear corresponde a um grau.", f)
	}
}

func w19PolyVietaSum(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		b := w19N(-12, 12)
		c := w19N(-12, 12)
		w19I(f, "b", b)
		w19I(f, "c", c)
		return w19P(o, fmt.Sprintf("Para z^2 + (%d)z + (%d) = 0, qual é a soma das raízes? (insira um número inteiro)", b, c),
			strconv.Itoa(-b), "A soma das raízes é menos o coeficiente de z.", f)
	case 2:
		a := w19N(2, 9)
		b := a * w19N(-6, 6)
		c := w19N(-12, 12)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		return w19P(o, fmt.Sprintf("Para %dz^2 + (%d)z + (%d) = 0, qual é a soma das raízes? (insira um número inteiro)", a, b, c),
			strconv.Itoa(-b/a), "A soma das raízes é -b/a.", f)
	default:
		n := w19N(2, 20)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é a soma de todas as raízes %d-ésimas da unidade? (insira um número inteiro)", n),
			"0", "As raízes são as raízes de z^n-1, cujo coeficiente de z^{n-1} é zero.", f)
	}
}

func w19PolyVietaProduct(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		b := w19N(-12, 12)
		c := w19N(-12, 12)
		w19I(f, "b", b)
		w19I(f, "c", c)
		return w19P(o, fmt.Sprintf("Para z^2 + (%d)z + (%d) = 0, qual é o produto das raízes? (insira um número inteiro)", b, c),
			strconv.Itoa(c), "Para uma quadrática mônica, o produto das raízes é o termo constante.", f)
	case 2:
		b := w19N(-9, 9)
		c := w19N(-9, 9)
		d := w19N(-9, 9)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Para z^3 + (%d)z^2 + (%d)z + (%d) = 0, qual é o produto das raízes? (digite um número inteiro)", b, c, d),
			strconv.Itoa(-d), "Para uma cúbica mônica, o produto é menos o termo constante.", f)
	default:
		n := w19N(2, 20)
		w19I(f, "n", n)
		prod := 1
		if n%2 == 0 {
			prod = -1
		}
		return w19P(o, fmt.Sprintf("Qual é o produto de todas as raízes %d-ésimas da unidade? (digite um número inteiro)", n),
			strconv.Itoa(prod), "O produto é (-1)^{n+1} a partir do termo constante de z^n-1.", f)
	}
}

func w19PolyUnitySum(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(2, 24)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Quantas raízes n-ésimas da unidade existem para n = %d? (digite um número inteiro)", n),
			strconv.Itoa(n), "Há uma raiz para cada resíduo módulo n.", f)
	case 2:
		n := w19N(2, 24)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é a soma das primeiras potências de todas as raízes %d-ésimas da unidade? (digite um número inteiro)", n),
			"0", "Um conjunto completo de raízes soma zero.", f)
	default:
		n := w19N(2, 12)
		j := w19N(1, 30)
		w19I(f, "n", n)
		w19I(f, "j", j)
		ans := 0
		if j%n == 0 {
			ans = n
		}
		return w19P(o, fmt.Sprintf("Qual é a soma das potências %d-ésimas de todas as raízes %d-ésimas da unidade? (digite um número inteiro)", j, n),
			strconv.Itoa(ans), "A soma é n quando n divide o expoente e zero caso contrário.", f)
	}
}

func w19Totient(n int) int {
	count := 0
	for k := 1; k <= n; k++ {
		if w19GCD(k, n) == 1 {
			count++
		}
	}
	return count
}

func w19PolyCyclotomic(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(2, 60)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é o grau do %d-ésimo polinômio ciclotômico? (digite um número inteiro)", n),
			strconv.Itoa(w19Totient(n)), "O grau é a função totiente de Euler de n.", f)
	case 2:
		p := w19Prime(0, 3, 97, false)
		w19I(f, "p", p)
		return w19P(o, fmt.Sprintf("Qual é o grau do %d-ésimo polinômio ciclotômico para o primo %d? (digite um número inteiro)", p, p),
			strconv.Itoa(p-1), "Para um primo p, o grau é p-1.", f)
	default:
		n := w19N(2, 60)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é a soma dos graus dos primeiros %d polinômios ciclotômicos? (digite um número inteiro)", n),
			strconv.Itoa(n), "Os graus somam n porque cada raiz da unidade tem uma ordem.", f)
	}
}

func w19PolyChebyshev(o int) generator.Problem {
	n := w19N(1, 20)
	f := map[string]string{}
	w19I(f, "n", n)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é T_%d(1) para o polinômio de Chebyshev de primeiro tipo? (digite um número inteiro)", n),
			"1", "T_n(cos theta)=cos(n theta), e cos(0)=1.", f)
	case 2:
		ans := 1
		if n%2 == 1 {
			ans = -1
		}
		return w19P(o, fmt.Sprintf("Qual é T_%d(-1)? (digite um número inteiro)", n),
			strconv.Itoa(ans), "O valor é (-1)^n.", f)
	default:
		ans := 0
		if n%2 == 0 {
			ans = 1
			if (n/2)%2 == 1 {
				ans = -1
			}
		}
		return w19P(o, fmt.Sprintf("Qual é T_%d(0)? (digite um número inteiro)", n),
			strconv.Itoa(ans), "Grau ímpar dá zero, e grau par dá (-1)^{n/2}.", f)
	}
}

func w19PolyDiscriminant(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a := w19N(1, 6)
		b := w19N(-10, 10)
		c := w19N(-10, 10)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		return w19P(o, fmt.Sprintf("Para %dz^2 + (%d)z + (%d) = 0, qual é o discriminante? (digite um número inteiro)", a, b, c),
			strconv.Itoa(b*b-4*a*c), "O discriminante é b^2-4ac.", f)
	case 2:
		k := w19N(1, 30)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("z^2 - (%d)z + (%d) tem uma raiz dupla? (digite 1 para sim, 0 para não)", 2*k, k*k),
			"1", "O discriminante é (2k)^2-4k^2=0, então a raiz é dupla.", f)
	default:
		a := 1
		b := w19N(-10, 10)
		c := w19N(-10, 10)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		disc := b*b - 4*a*c
		roots := 0
		if disc > 0 {
			roots = 2
		} else if disc == 0 {
			roots = 1
		}
		return w19P(o, fmt.Sprintf("Quantas raízes reais distintas tem z^2 + (%d)z + (%d)? (digite um número inteiro)", b, c),
			strconv.Itoa(roots), "O sinal do discriminante dá duas, uma ou nenhuma raiz real.", f)
	}
}

func w19PolyConjugatePairs(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		d := w19N(3, 12)
		r := w19N(1, d-2)
		w19I(f, "d", d)
		w19I(f, "r", r)
		return w19P(o, fmt.Sprintf("Um polinômio real de grau %d tem %d raízes reais. Quantas raízes não reais ele tem? (digite um número inteiro)", d, r),
			strconv.Itoa(d-r), "As raízes restantes são não reais e vêm em pares.", f)
	case 2:
		d := 2*w19N(1, 15) + 1
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é o menor número de raízes não reais que um polinômio real de grau ímpar %d pode ter? (digite um número inteiro)", d),
			"1", "Um grau ímpar força pelo menos uma raiz real, e o restante forma pares.", f)
	default:
		r := w19N(0, 4)
		pairs := w19N(1, 5)
		d := r + 2*pairs
		w19I(f, "d", d)
		w19I(f, "r", r)
		return w19P(o, fmt.Sprintf("Um polinômio real de grau %d tem %d raízes reais. Quantos pares conjugados de raízes não reais ele tem? (digite um número inteiro)", d, r),
			strconv.Itoa((d-r)/2), "Divida a contagem de não reais por dois.", f)
	}
}

func w19PolyMultiplicity(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 30)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Qual é a multiplicidade da raiz 1 de (z-1)^%d? (digite um número inteiro)", k),
			strconv.Itoa(k), "O expoente é a multiplicidade.", f)
	case 2:
		d := w19N(3, 12)
		k := w19N(2, d)
		w19I(f, "d", d)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Um polinômio de grau %d tem uma raiz de multiplicidade %d e todas as outras raízes simples. Quantas raízes distintas ele tem? (digite um número inteiro)", d, k),
			strconv.Itoa(d-k+1), "Uma raiz repetida responde por k do grau.", f)
	default:
		d := w19N(3, 15)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Para um polinômio de grau %d, qual é a soma das multiplicidades de todas as suas raízes? (digite um número inteiro)", d),
			strconv.Itoa(d), "As multiplicidades somam o grau.", f)
	}
}

func w19PolyResultant(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b, c := w19N(-7, 7), w19N(-7, 7), w19N(-7, 7)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		return w19P(o, fmt.Sprintf("Qual é a resultante de (z-%d)(z-%d) e (z-%d)? (insira um número inteiro)", a, b, c),
			strconv.Itoa((a-c)*(b-c)), "A resultante é o produto de todas as diferenças das raízes.", f)
	case 2:
		a, b := w19N(-9, 9), w19N(-9, 9)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Qual é a resultante de (z-%d) e (z-%d)? (insira um número inteiro)", a, b),
			strconv.Itoa(a-b), "Para dois fatores lineares, a resultante é a única diferença entre as raízes.", f)
	default:
		a, b, c := w19N(-5, 5), w19N(-5, 5), w19N(-5, 5)
		if rand.Intn(2) == 0 {
			c = a
		}
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		shared := 0
		if c == a || c == b {
			shared = 1
		}
		return w19P(o, fmt.Sprintf("(z-%d)(z-%d) e (z-%d) compartilham uma raiz? (insira 1 para sim, 0 para não)", a, b, c),
			strconv.Itoa(shared), "Uma raiz compartilhada faz a resultante ser zero.", f)
	}
}

func w19MethSimplePole(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a := w19N(-9, 9)
		b := w19N(1, 9)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Qual é o resíduo em z=%d de (z+%d)/(z-%d)? (insira um número inteiro)", b, a, b),
			strconv.Itoa(a+b), "Para um polo simples, o resíduo é o numerador avaliado no polo.", f)
	case 2:
		c := w19N(-9, 9)
		d := w19N(1, 9)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é o resíduo em z=%d de (z^2+%d)/(z-%d)? (insira um número inteiro)", d, c, d),
			strconv.Itoa(d*d+c), "Avalie o numerador no polo.", f)
	default:
		a, b := w19N(-9, 9), w19N(-9, 9)
		for b == a {
			b = w19N(-9, 9)
		}
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Quantos polos simples tem 1/((z-%d)(z-%d))? (insira um número inteiro)", a, b),
			"2", "Os dois fatores lineares distintos dão dois polos simples.", f)
	}
}

func w19MethHigherPole(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		m := w19N(1, 30)
		w19I(f, "m", m)
		return w19P(o, fmt.Sprintf("Qual é a ordem do polo em z=0 de z^(-%d)? (insira um número inteiro)", m),
			strconv.Itoa(m), "A ordem é o expoente do denominador.", f)
	case 2:
		a := w19N(-9, 9)
		w19I(f, "a", a)
		return w19P(o, fmt.Sprintf("Qual é o resíduo em z=%d de 1/(z-%d)? (insira um número inteiro)", a, a),
			"1", "Um polo simples com numerador unitário tem resíduo um.", f)
	default:
		m := w19N(2, 30)
		w19I(f, "m", m)
		return w19P(o, fmt.Sprintf("Para um polo de ordem %d, qual expoente de Laurent carrega o resíduo? (insira o expoente)", m),
			strconv.Itoa(-1), "O resíduo é sempre o coeficiente de (z-c)^{-1}.", f)
	}
}

func w19MethPartialFractions(o int) generator.Problem {
	a := w19N(-8, 8)
	b := w19N(-8, 8)
	for b == a {
		b = w19N(-8, 8)
	}
	coefA := w19N(-8, 8)
	coefB := w19N(-8, 8)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	w19I(f, "coefA", coefA)
	w19I(f, "coefB", coefB)
	n1 := coefA + coefB
	n0 := -(coefA*b + coefB*a)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Nas frações parciais de (%dz + (%d))/((z-%d)(z-%d)), qual é o coeficiente de 1/(z-%d)? (insira um número inteiro)", n1, n0, a, b, a),
			strconv.Itoa(coefA), "O coeficiente é o resíduo naquele polo.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Nas frações parciais de (%dz + (%d))/((z-%d)(z-%d)), qual é o coeficiente de 1/(z-%d)? (insira um número inteiro)", n1, n0, a, b, b),
			strconv.Itoa(coefB), "O coeficiente é o resíduo no segundo polo.", f)
	default:
		return w19P(o, fmt.Sprintf("Nas frações parciais de (%dz + (%d))/((z-%d)(z-%d)), qual é a soma dos dois coeficientes? (insira um número inteiro)", n1, n0, a, b),
			strconv.Itoa(coefA+coefB), "A soma é o coeficiente líder do numerador.", f)
	}
}

func w19MethResidueSum(o int) generator.Problem {
	a := w19N(-9, 9)
	b := w19N(-9, 9)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Dois resíduos finitos são %d e %d. Qual é a soma deles? (insira um número inteiro)", a, b),
			strconv.Itoa(a+b), "Some os resíduos finitos.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Dois resíduos finitos são %d e %d. Qual é o resíduo no infinito? (insira um número inteiro)", a, b),
			strconv.Itoa(-(a + b)), "O resíduo no infinito equilibra a soma finita.", f)
	default:
		return w19P(o, fmt.Sprintf("Dois resíduos finitos são %d e %d. Qual é a soma de todos os resíduos, incluindo o infinito? (insira um número inteiro)", a, b),
			"0", "Os resíduos somam zero na esfera.", f)
	}
}

func w19MethWinding(o int) generator.Problem {
	k := w19N(1, 15)
	f := map[string]string{}
	w19I(f, "k", k)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é o número de enrolamento do círculo unitário em torno de 0, percorrido %d vez(es) no sentido anti-horário? (insira um número inteiro)", k),
			strconv.Itoa(k), "Cada volta no sentido anti-horário adiciona um.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é o número de enrolamento de um círculo percorrido %d vezes no sentido horário? (insira um número inteiro)", k),
			strconv.Itoa(-k), "Voltas no sentido horário contam negativo.", f)
	default:
		return w19P(o, fmt.Sprintf("Um contorno é percorrido %d vezes no sentido horário e depois %d vezes no sentido anti-horário. Qual é o seu número de enrolamento? (insira um número inteiro)", k, k),
			"0", "As duas contribuições se cancelam.", f)
	}
}

func w19MethPoleCount(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(2, 60)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Quantos polos tem 1/(z^%d-1) dentro de um círculo de raio 3? (insira um número inteiro)", n),
			strconv.Itoa(n), "Todas as n raízes de z^n=1 estão sobre o círculo unitário.", f)
	case 2:
		r := w19N(2, 40)
		w19I(f, "r", r)
		return w19P(o, fmt.Sprintf("Quantos polos tem 1/(z^2+1) dentro de |z|<%d? (digite um número inteiro)", r),
			"2", "As duas raízes são i e -i, ambas dentro de qualquer raio maior que um.", f)
	default:
		r := w19N(2, 40)
		w19I(f, "r", r)
		return w19P(o, fmt.Sprintf("Quantos polos tem 1/(z^2+1) fora de |z|>%d? (digite um número inteiro)", r),
			"0", "Ambos os polos estão sobre a circunferência unitária, dentro de qualquer raio maior que um.", f)
	}
}

func w19MethZeroCount(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(2, 60)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Quantos zeros tem um polinômio de grau %d dentro de um contorno que contém todas as suas raízes? (digite um número inteiro)", n),
			strconv.Itoa(n), "Conte com multiplicidade.", f)
	case 2:
		n := w19N(2, 60)
		r := w19N(2, 8)
		w19I(f, "n", n)
		w19I(f, "r", r)
		return w19P(o, fmt.Sprintf("Quantos zeros tem z^%d-1 dentro de |z|<%d? (digite um número inteiro)", n, r),
			strconv.Itoa(n), "Todas as n raízes estão sobre a circunferência unitária.", f)
	default:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quantos zeros tem e^(%dz) no plano complexo? (digite um número inteiro)", k),
			"0", "A exponencial nunca se anula.", f)
	}
}

func w19MethOrder(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Qual é a ordem do zero em z=0 de z^%d? (digite um número inteiro)", k),
			strconv.Itoa(k), "O expoente é a ordem.", f)
	case 2:
		k1, k2 := w19N(1, 20), w19N(1, 20)
		w19I(f, "k1", k1)
		w19I(f, "k2", k2)
		return w19P(o, fmt.Sprintf("Uma função tem um zero de ordem %d e outra de ordem %d. Qual é a ordem do produto delas no mesmo ponto? (digite um número inteiro)", k1, k2),
			strconv.Itoa(k1+k2), "As ordens se somam na multiplicação.", f)
	default:
		k1 := w19N(4, 40)
		k2 := w19N(1, k1-1)
		w19I(f, "k1", k1)
		w19I(f, "k2", k2)
		return w19P(o, fmt.Sprintf("Uma função tem um zero de ordem %d e um polo de ordem %d no mesmo ponto. Qual é a ordem do quociente? (digite um número inteiro)", k1, k2),
			strconv.Itoa(k1-k2), "As ordens se subtraem na divisão.", f)
	}
}

func w19MethJordan(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		dn, nn := w19N(2, 60), w19N(0, 1)
		w19I(f, "dn", dn)
		w19I(f, "nn", nn)
		return w19P(o, fmt.Sprintf("O denominador tem grau %d e o numerador grau %d. Qual é a diferença de graus? (digite um número inteiro)", dn, nn),
			strconv.Itoa(dn-nn), "Subtraia o grau do numerador do grau do denominador.", f)
	case 2:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Para um contorno de Jordan com denominador z^2+%d e numerador 1, qual é a diferença de graus? (digite um número inteiro)", k),
			"2", "A diferença é 2-0.", f)
	default:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quantos polos de 1/(z^2+%d) estão no semiplano superior? (digite um número inteiro)", k),
			"1", "Apenas a raiz imaginária positiva está acima do eixo real.", f)
	}
}

func w19MethBranchCut(o int) generator.Problem {
	f := map[string]string{}
	k := w19N(1, 40)
	w19I(f, "k", k)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Quantos pontos de ramificação tem log(z^%d) na esfera de Riemann? (digite um número inteiro)", k),
			"2", "O logaritmo se ramifica em zero e no infinito.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Quantos pontos de ramificação tem sqrt(z^%d) na esfera de Riemann? (digite um número inteiro)", k),
			"2", "Zero e infinito são os pontos de ramificação.", f)
	default:
		return w19P(o, fmt.Sprintf("Quantos cortes de ramificação o logaritmo principal de z^%d precisa? (digite um número inteiro)", k),
			"1", "Um corte une os dois pontos de ramificação.", f)
	}
}

func w19Fact(n int) int64 {
	out := int64(1)
	for i := 2; i <= n; i++ {
		out *= int64(i)
	}
	return out
}

func w19GCD64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func w19SpecGammaHalf(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(1, 20)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é o valor de Gama(%d) para o inteiro %d? (digite um número inteiro)", n+1, n+1),
			strconv.FormatInt(w19Fact(n), 10), "Gama(n+1)=n!.", f)
	case 2:
		n := w19N(1, 12)
		w19I(f, "n", n)
		num := new(big.Int).MulRange(1, int64(2*n))
		den := new(big.Int).Lsh(big.NewInt(1), uint(2*n))
		den.Mul(den, new(big.Int).MulRange(1, int64(n)))
		g := new(big.Int).GCD(nil, nil, num, den)
		den.Div(den, g)
		return w19P(o, fmt.Sprintf("O valor Gama(%d/2) é igual a sqrt(pi) vezes um número racional. Qual é o denominador desse número racional na forma irredutível? (digite um número inteiro)", 2*n+1),
			den.String(), "O fator racional é (2n)!/(4^n n!), reduzido.", f)
	default:
		n := w19N(1, 20)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é o valor de Gama(%d)? (digite um número inteiro)", n),
			strconv.FormatInt(w19Fact(n-1), 10), "Gama(n)=(n-1)!.", f)
	}
}

func w19SpecBeta(o int) generator.Problem {
	m := w19N(2, 9)
	n := w19N(2, 9)
	f := map[string]string{}
	w19I(f, "m", m)
	w19I(f, "n", n)
	num := w19Fact(m-1) * w19Fact(n-1)
	den := w19Fact(m + n - 1)
	g := w19GCD64(num, den)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é o numerador de B(%d,%d) antes da redução, como produto de fatoriais? (digite um número inteiro)", m, n),
			strconv.FormatInt(num, 10), "O numerador é (m-1)!(n-1)!.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é o denominador de B(%d,%d) antes da redução, como um fatorial? (digite um número inteiro)", m, n),
			strconv.FormatInt(den, 10), "O denominador é (m+n-1)!.", f)
	default:
		return w19P(o, fmt.Sprintf("Qual é o denominador de B(%d,%d) na forma irredutível? (digite um número inteiro)", m, n),
			strconv.FormatInt(den/g, 10), "Reduza a razão de fatoriais pelo seu mdc.", f)
	}
}

func w19SpecZetaEven(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 8)
		m := w19N(1, 5)
		w19I(f, "k", k)
		w19I(f, "m", m)
		den := []int64{6, 90, 945, 9450, 93555, 638512875, 18243225, 325641566250}[k-1]
		return w19P(o, fmt.Sprintf("Se zeta(%d) é pi^%d dividido por um inteiro d, quanto é %d*d? (digite um número)", 2*k, 2*k, m),
			strconv.FormatInt(int64(m)*den, 10), "Multiplique o denominador de Bernoulli pelo fator indicado.", f)
	case 2:
		k := w19N(1, 20)
		m := w19N(1, 5)
		w19I(f, "k", k)
		w19I(f, "m", m)
		return w19P(o, fmt.Sprintf("Se zeta(0) é escrita com denominador %d, qual é o seu numerador? (digite um inteiro)", 2*k*m),
			strconv.Itoa(-k*m), "zeta(0) é -1/2, então o numerador é -k*m sobre o denominador 2km.", f)
	default:
		k := w19N(1, 15)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quanto é zeta(-%d)? (digite um inteiro)", 2*k),
			"0", "Inteiros pares negativos são zeros triviais.", f)
	}
}

func w19SpecTheta(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 30)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quantos termos da série teta têm |n| <= %d? (digite um número inteiro)", k),
			strconv.Itoa(2*k+1), "Os índices vão de -k a k.", f)
	case 2:
		n := w19N(1, 12)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Na soma q^(n^2), qual expoente vem de n = %d? (digite um inteiro)", n),
			strconv.Itoa(n*n), "Eleve o índice ao quadrado.", f)
	default:
		n := w19N(1, 200)
		w19I(f, "n", n)
		one, three := w19DivisorCounts(n)
		return w19P(o, fmt.Sprintf("Qual é o coeficiente de q^%d na série teta da rede quadrada? (digite um inteiro)", n),
			strconv.Itoa(4*(one-three)), "O coeficiente é r2(n).", f)
	}
}

func w19SpecBessel(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(0, 15)
		w19I(f, "n", n)
		ans := 0
		if n == 0 {
			ans = 1
		}
		return w19P(o, fmt.Sprintf("Quanto é J_%d(0)? (digite um inteiro)", n),
			strconv.Itoa(ans), "Apenas J_0 é não nula na origem.", f)
	case 2:
		n := w19N(1, 15)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Quanto é J_(-%d)(0)? (digite um inteiro)", n),
			"0", "Toda ordem negativa também se anula em zero.", f)
	default:
		n := w19N(1, 15)
		w19I(f, "n", n)
		den := int64(1)
		for i := 0; i < n; i++ {
			den *= 2
		}
		den *= w19Fact(n)
		return w19P(o, fmt.Sprintf("Qual é o denominador do coeficiente principal de J_%d(z)? (digite um número)", n),
			strconv.FormatInt(den, 10), "O termo principal é z^n/(2^n n!).", f)
	}
}

func w19SpecAiry(o int) generator.Problem {
	f := map[string]string{}
	k := w19N(1, 40)
	w19I(f, "k", k)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é a ordem da equação diferencial y'' = x^%d y? (digite um inteiro)", k),
			"2", "A derivada de maior ordem é a segunda.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é a dimensão do espaço de soluções de y'' = x^%d y? (digite um inteiro)", k),
			"2", "Uma equação linear de segunda ordem tem espaço de soluções bidimensional.", f)
	default:
		return w19P(o, fmt.Sprintf("O wronskiano de Ai e Bi é zero em x = %d? (digite 1 para sim, 0 para não)", k),
			"0", "O wronskiano é uma constante não nula, então nunca se anula.", f)
	}
}

func w19SpecHypergeometric(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(2, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quanto é 1F0(1;;1-1/%d)? (digite um inteiro)", k),
			strconv.Itoa(k), "1F0(1;;z)=1/(1-z), que é k em z=1-1/k.", f)
	case 2:
		p := w19N(1, 60)
		w19I(f, "p", p)
		return w19P(o, fmt.Sprintf("Quantos parâmetros de numerador tem uma função pFq quando p = %d? (digite um inteiro)", p),
			strconv.Itoa(p), "Os parâmetros antes do ponto e vírgula são parâmetros de numerador.", f)
	default:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Qual é a %d-ésima derivada de 0F0(;;z) em zero? (digite um inteiro)", k),
			"1", "Toda derivada de exp em zero é um.", f)
	}
}

func w19SpecPolygamma(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(1, 60)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é o denominador de psi(%d)-psi(1) como número harmônico? (digite um inteiro)", n+1),
			strconv.Itoa(n), "A diferença é H_n, cujo denominador pode ser n.", f)
	case 2:
		k := w19N(1, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quanto é %d vezes (psi(%d)-psi(%d+1))? (digite um inteiro)", k, k, k),
			"-1", "A diferença é -1/k, então k vezes ela é -1.", f)
	default:
		n := w19N(0, 30)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é a ordem do polo de psi em z=-%d? (digite um inteiro)", n),
			"1", "Todo inteiro não positivo é um polo simples.", f)
	}
}

func w19SpecErf(o int) generator.Problem {
	f := map[string]string{}
	k := w19N(1, 40)
	w19I(f, "k", k)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Quanto é erf(0) para a gaussiana e^(-%d x^2)? (digite um inteiro)", k),
			"0", "A integral de zero a zero se anula.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é o limite de erf(%dx) quando x tende ao infinito? (digite um inteiro)", k),
			"1", "A função erro é normalizada para massa total um.", f)
	default:
		return w19P(o, fmt.Sprintf("A integral de e^(-%d x^2) sobre a reta real é igual a c*sqrt(pi/%d). Quanto é c? (digite um inteiro)", k, k),
			"1", "A integral gaussiana é sqrt(pi/k).", f)
	}
}

func w19SpecPolylog(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 30)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quanto é Li_%d(0)? (insira um número inteiro)", k),
			"0", "Todo polilogaritmo se anula na origem.", f)
	case 2:
		k := w19N(2, 60)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Li_1(1-1/%d) é igual a c*log %d. Quanto é c? (insira um número inteiro)", k, k),
			"1", "Li_1(z)=-log(1-z), então o valor é log k.", f)
	default:
		k := w19N(1, 8)
		m := w19N(1, 5)
		w19I(f, "k", k)
		w19I(f, "m", m)
		den := []int64{6, 90, 945, 9450, 93555, 638512875, 18243225, 325641566250}[k-1]
		return w19P(o, fmt.Sprintf("Se Li_%d(1) é pi^%d dividido por um inteiro d, quanto é %d*d? (insira um número)", 2*k, 2*k, m),
			strconv.FormatInt(int64(m)*den, 10), "Li_s(1)=zeta(s), então multiplique o denominador da zeta.", f)
	}
}
