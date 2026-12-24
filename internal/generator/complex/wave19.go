package complex

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 19 adds Gaussian arithmetic and plane geometry. Every family publishes
// the drawn parameters in Facts, so wave19_test.go can recompute the answer
// instead of trusting the generator.

func registerWave19(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"complex.gauss.norm":         "gauss_norm",
		"complex.gauss.units":        "gauss_units",
		"complex.gauss.division":     "gauss_division",
		"complex.gauss.gcd":          "gauss_gcd",
		"complex.gauss.primes":       "gauss_primes",
		"complex.gauss.two_squares":  "gauss_two_squares",
		"complex.gauss.associates":   "gauss_associates",
		"complex.gauss.pythagorean":  "gauss_pythagorean",
		"complex.gauss.theta":        "gauss_theta",
		"complex.gauss.eisenstein":   "gauss_eisenstein",
		"complex.geom.rotation":      "geom_rotation",
		"complex.geom.area":          "geom_area",
		"complex.geom.circle":        "geom_circle",
		"complex.geom.reflection":    "geom_reflection",
		"complex.geom.spiral":        "geom_spiral",
		"complex.geom.ptolemy":       "geom_ptolemy",
		"complex.geom.triangle":      "geom_triangle",
		"complex.geom.centroid":      "geom_centroid",
		"complex.geom.perpendicular": "geom_perpendicular",
		"complex.geom.lattice":       "geom_lattice",
	} {
		reg.Register(id, &w19Gen{kind: kind})
	}
	registerWave19Rest(reg)
}

type w19Gen struct{ kind string }

func (g *w19Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "gauss_norm":
		return w19GaussNorm(o)
	case "gauss_units":
		return w19GaussUnits(o)
	case "gauss_division":
		return w19GaussDivision(o)
	case "gauss_gcd":
		return w19GaussGCD(o)
	case "gauss_primes":
		return w19GaussPrimes(o)
	case "gauss_two_squares":
		return w19GaussTwoSquares(o)
	case "gauss_associates":
		return w19GaussAssociates(o)
	case "gauss_pythagorean":
		return w19GaussPythagorean(o)
	case "gauss_theta":
		return w19GaussTheta(o)
	case "gauss_eisenstein":
		return w19GaussEisenstein(o)
	case "geom_rotation":
		return w19GeomRotation(o)
	case "geom_area":
		return w19GeomArea(o)
	case "geom_circle":
		return w19GeomCircle(o)
	case "geom_reflection":
		return w19GeomReflection(o)
	case "geom_spiral":
		return w19GeomSpiral(o)
	case "geom_ptolemy":
		return w19GeomPtolemy(o)
	case "geom_triangle":
		return w19GeomTriangle(o)
	case "geom_centroid":
		return w19GeomCentroid(o)
	case "geom_perpendicular":
		return w19GeomPerpendicular(o)
	case "geom_lattice":
		return w19GeomLattice(o)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w19N(lo, hi int) int {
	return lo + rand.Intn(hi-lo+1)
}

func w19P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w19I(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w19I64(m map[string]string, k string, v int64) { m[k] = strconv.FormatInt(v, 10) }

func w19IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func w19Prime(residue, lo, hi int, allowTwo bool) int {
	var pool []int
	for n := lo; n <= hi; n++ {
		if !w19IsPrime(n) {
			continue
		}
		if n == 2 && !allowTwo {
			continue
		}
		if residue == 0 || n%4 == residue {
			pool = append(pool, n)
		}
	}
	return pool[rand.Intn(len(pool))]
}

// w19DivisorCounts returns the number of divisors of n congruent to 1 and to 3
// modulo four.
func w19DivisorCounts(n int) (int, int) {
	var one, three int
	for d := 1; d <= n; d++ {
		if n%d != 0 {
			continue
		}
		switch d % 4 {
		case 1:
			one++
		case 3:
			three++
		}
	}
	return one, three
}

func w19MinSquares(n int) int {
	for a := 0; a*a <= n; a++ {
		if a*a == n {
			return 1
		}
	}
	for a := 0; a*a <= n; a++ {
		for b := 0; a*a+b*b <= n; b++ {
			if a*a+b*b == n {
				return 2
			}
		}
	}
	for a := 0; a*a <= n; a++ {
		for b := 0; a*a+b*b <= n; b++ {
			for c := 0; a*a+b*b+c*c <= n; c++ {
				if a*a+b*b+c*c == n {
					return 3
				}
			}
		}
	}
	return 4
}

func w19GaussNorm(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(1, 15), w19N(1, 15)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Para z = %d+%di, qual é N(z)? (digite um inteiro)", a, b),
			strconv.Itoa(a*a+b*b), fmt.Sprintf("N(z)=a^2+b^2=%d^2+%d^2=%d.", a, b, a*a+b*b), f)
	case 2:
		a, b, c, d := w19N(1, 9), w19N(1, 9), w19N(1, 9), w19N(1, 9)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		ans := (a*a + b*b) * (c*c + d*d)
		return w19P(o, fmt.Sprintf("Qual é N((%d+%di)(%d+%di))? (digite um inteiro)", a, b, c, d),
			strconv.Itoa(ans), "A norma é multiplicativa, então multiplique as duas normas.", f)
	default:
		a, b := w19N(1, 12), w19N(1, 12)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Qual é N(z)+N(conj z) para z = %d+%di? (digite um inteiro)", a, b),
			strconv.Itoa(2*(a*a+b*b)), "A conjugação preserva a norma, então a soma é o dobro da norma.", f)
	}
}

func w19GaussUnits(o int) generator.Problem {
	a, b := w19N(1, 10), w19N(1, 10)
	k := rand.Intn(4)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	w19I(f, "k", k)
	re := [4]int{a, -b, -a, b}
	im := [4]int{b, a, -b, -a}
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Para z = %d+%di, qual é a parte real de i^%d z? (digite um inteiro)", a, b, k),
			strconv.Itoa(re[k]), "A multiplicação por i é um quarto de volta, então aplique-a k vezes.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Para z = %d+%di, qual é a parte imaginária de i^%d z? (digite um inteiro)", a, b, k),
			strconv.Itoa(im[k]), "Acompanhe as coordenadas ao longo de k quartos de volta.", f)
	default:
		return w19P(o, fmt.Sprintf("Qual é a norma de i^%d(%d+%di)? (digite um inteiro)", k, a, b),
			strconv.Itoa(a*a+b*b), "Uma unidade tem norma um, então a multiplicação por ela preserva a norma.", f)
	}
}

func w19GaussDivision(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(2, 9)
		a := w19N(-20, 20)
		w19I(f, "n", n)
		w19I(f, "a", a)
		q := int(math.Round(float64(a) / float64(n)))
		return w19P(o, fmt.Sprintf("Arredonde %d/%d para o inteiro mais próximo. (digite um número inteiro)", a, n),
			strconv.Itoa(q), "A divisão gaussiana arredonda ambas as coordenadas para o inteiro mais próximo.", f)
	case 2:
		n := w19N(2, 9)
		a, b := w19N(-20, 20), w19N(-20, 20)
		w19I(f, "n", n)
		w19I(f, "a", a)
		w19I(f, "b", b)
		q := int(math.Round(float64(a) / float64(n)))
		rem := (a-q*n)*(a-q*n) + b*b
		return w19P(o, fmt.Sprintf("Após arredondar o quociente de %d+%di por %d, qual é N(resto)? (digite um número inteiro)", a, b, n),
			strconv.Itoa(rem), "O resto é z menos o quociente arredondado vezes o divisor.", f)
	default:
		n := w19N(2, 40)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Para um divisor de norma %d, qual é a maior cota inteira para N(resto)? (digite um número inteiro)", n),
			strconv.Itoa(n/2), "O resto gaussiano satisfaz N(r) <= N(w)/2.", f)
	}
}

func w19GaussGCD(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(1, 12), w19N(1, 12)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Qual é a norma de mdc(%d+%di, i(%d+%di))? (digite um número inteiro)", a, b, a, b),
			strconv.Itoa(a*a+b*b), "z e iz são associados, então o mdc é z a menos de uma unidade.", f)
	case 2:
		p := w19Prime(3, 3, 199, false)
		w19I(f, "p", p)
		return w19P(o, fmt.Sprintf("Qual é a norma de mdc(%d, %d(1+i))? (digite um número inteiro)", p, p),
			strconv.Itoa(p*p), "Um primo 3 mod 4 é um primo gaussiano, então ele é o mdc.", f)
	default:
		a, b := w19N(1, 12), w19N(1, 12)
		for w19GCD(a, b) != 1 {
			a, b = w19N(1, 12), w19N(1, 12)
		}
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Qual é a norma de mdc(%d+%di, %d-%di)? (digite um número inteiro)", a, b, a, b),
			"1", "Coordenadas coprimas tornam os dois conjugados coprimos, então o mdc é uma unidade de norma um.", f)
	}
}

func w19GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func w19GaussPrimes(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(20, 200)
		w19I(f, "n", n)
		count := 0
		for p := 3; p <= n; p += 4 {
			if w19IsPrime(p) {
				count++
			}
		}
		return w19P(o, fmt.Sprintf("Quantos primos congruentes a 3 mod 4 são no máximo %d? (digite um número inteiro)", n),
			strconv.Itoa(count), "Conte os primos p <= n com p = 3 mod 4.", f)
	case 2:
		p := w19Prime(0, 5, 200, false)
		w19I(f, "p", p)
		split := 0
		if p%4 == 1 {
			split = 1
		}
		return w19P(o, fmt.Sprintf("O primo %d se decompõe nos inteiros gaussianos? (digite 1 para sim, 0 para não)", p),
			strconv.Itoa(split), "Um primo se decompõe exatamente quando é 1 mod 4.", f)
	default:
		p := w19Prime(1, 5, 200, false)
		w19I(f, "p", p)
		return w19P(o, fmt.Sprintf("Cada primo gaussiano sobre %d tem qual norma? (digite um número inteiro)", p),
			strconv.Itoa(p), "Os dois fatores conjugados de um primo que se decompõe têm ambos norma p.", f)
	}
}

func w19GaussTwoSquares(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(1, 200)
		w19I(f, "n", n)
		one, three := w19DivisorCounts(n)
		return w19P(o, fmt.Sprintf("Qual é r2(%d), o número de representações ordenadas com sinal como soma de dois quadrados? (digite um número inteiro)", n),
			strconv.Itoa(4*(one-three)), "r2(n) é quatro vezes o excesso dos divisores 1 mod 4 sobre os divisores 3 mod 4.", f)
	case 2:
		n := w19N(1, 200)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual é o menor número de quadrados necessário para escrever %d? (digite um número inteiro)", n),
			strconv.Itoa(w19MinSquares(n)), "Verifique um, dois e três quadrados, depois use o teorema dos quatro quadrados de Lagrange.", f)
	default:
		p := w19Prime(1, 5, 150, false)
		w19I(f, "p", p)
		return w19P(o, fmt.Sprintf("Quantas representações ordenadas com sinal de %d como soma de dois quadrados existem? (digite um número inteiro)", p),
			"8", "Um primo que se decompõe tem uma representação positiva não ordenada, dando oito ordenadas com sinal.", f)
	}
}

func w19GaussAssociates(o int) generator.Problem {
	f := map[string]string{}
	a, b := w19N(1, 12), w19N(1, 12)
	w19I(f, "a", a)
	w19I(f, "b", b)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Quantos associados %d+%di tem? (digite um número inteiro)", a, b),
			"4", "As quatro unidades dão quatro associados.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é a norma de cada associado de %d+%di? (digite um número inteiro)", a, b),
			strconv.Itoa(a*a+b*b), "As unidades têm norma um, então os associados compartilham a norma.", f)
	default:
		return w19P(o, fmt.Sprintf("Qual é a parte real de (1+i)(%d+%di)? (digite um número inteiro)", a, b),
			strconv.Itoa(a-b), "Multiplique e colete a parte real.", f)
	}
}

func w19GaussPythagorean(o int) generator.Problem {
	a, b := w19N(1, 12), w19N(1, 12)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("O quadrado de %d+%di dá um terno pitagórico. Qual é a sua hipotenusa? (digite um número inteiro)", a, b),
			strconv.Itoa(a*a+b*b), "A hipotenusa é N(a+bi).", f)
	case 2:
		leg := a*a - b*b
		if leg < 0 {
			leg = -leg
		}
		return w19P(o, fmt.Sprintf("O quadrado de %d+%di dá um terno pitagórico. Qual é a diferença absoluta dos catetos? (digite um número inteiro)", a, b),
			strconv.Itoa(leg), "Um cateto é |a^2-b^2| e o outro é 2ab.", f)
	default:
		leg := a*a - b*b
		if leg < 0 {
			leg = -leg
		}
		perim := a*a + b*b + leg + 2*a*b
		return w19P(o, fmt.Sprintf("Qual é o perímetro do terno obtido ao elevar %d+%di ao quadrado? (digite um número inteiro)", a, b),
			strconv.Itoa(perim), "Some os dois catetos e a hipotenusa.", f)
	}
}

func w19GaussTheta(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		k := w19N(1, 40)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("Quantos termos da série teta têm |n| <= %d? (digite um número inteiro)", k),
			strconv.Itoa(2*k+1), "Os índices vão de -k a k, inclusive.", f)
	case 2:
		n := w19N(1, 15)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Qual expoente de q o termo q^(n^2) carrega quando n = %d? (digite um número inteiro)", n),
			strconv.Itoa(n*n), "A série teta soma q^{n^2}.", f)
	default:
		n := w19N(1, 200)
		w19I(f, "n", n)
		one, three := w19DivisorCounts(n)
		return w19P(o, fmt.Sprintf("Qual é o coeficiente de q^%d na série teta da rede quadrada? (digite um número inteiro)", n),
			strconv.Itoa(4*(one-three)), "O coeficiente é r2(n), calculado a partir dos divisores módulo quatro.", f)
	}
}

func w19GaussEisenstein(o int) generator.Problem {
	f := map[string]string{}
	a, b := w19N(-12, 12), w19N(-12, 12)
	for a == 0 && b == 0 {
		a, b = w19N(-12, 12), w19N(-12, 12)
	}
	w19I(f, "a", a)
	w19I(f, "b", b)
	switch o {
	case 1:
		n := a*a - a*b + b*b
		return w19P(o, fmt.Sprintf("Qual é a norma de %d+%dω nos inteiros de Eisenstein? (digite um número inteiro)", a, b),
			strconv.Itoa(n), "A norma é a^2-ab+b^2.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Quantas unidades tem o anel de Eisenstein? (digite um número inteiro) [a=%d, b=%d]", a, b),
			"6", "As seis unidades são as raízes sextas da unidade.", f)
	default:
		aa := w19N(1, 15)
		w19I(f, "aa", aa)
		return w19P(o, fmt.Sprintf("Qual é a norma de %d+%dω? (digite um número inteiro)", aa, aa),
			strconv.Itoa(aa*aa), "Substitua a=b em a^2-ab+b^2.", f)
	}
}

func w19GeomRotation(o int) generator.Problem {
	a, b := w19N(1, 12), w19N(1, 12)
	k := rand.Intn(5)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	w19I(f, "k", k)
	re := [5]int{a, -b, -a, b, a}
	im := [5]int{b, a, -b, -a, b}
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é a parte real de i^%d(%d+%di)? (digite um número inteiro)", k, a, b),
			strconv.Itoa(re[k]), "Cada fator de i é um quarto de volta.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é a parte imaginária de i^%d(%d+%di)? (digite um número inteiro)", k, a, b),
			strconv.Itoa(im[k]), "Acompanhe as coordenadas ao longo de k quartos de volta.", f)
	default:
		return w19P(o, fmt.Sprintf("Após %d quartos de volta, qual é a parte real da imagem de %d+%di? (digite um número inteiro)", k, a, b),
			strconv.Itoa(re[k]), "Quatro voltas restauram o ponto, então reduza k módulo quatro.", f)
	}
}

func w19GeomArea(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(-6, 6), w19N(-6, 6)
		c, d := w19N(-6, 6), w19N(-6, 6)
		e, g := w19N(-6, 6), w19N(-6, 6)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		w19I(f, "e", e)
		w19I(f, "f", g)
		det := (c-a)*(g-b) - (d-b)*(e-a)
		if det < 0 {
			det = -det
		}
		return w19P(o, fmt.Sprintf("Qual é o dobro da área do triângulo com vértices (%d,%d), (%d,%d), (%d,%d)? (digite um número inteiro)", a, b, c, d, e, g),
			strconv.Itoa(det), "O dobro da área é o determinante em valor absoluto dos dois vetores das arestas.", f)
	case 2:
		p := 2 * w19N(1, 8)
		q := w19N(1, 10)
		w19I(f, "p", p)
		w19I(f, "q", q)
		return w19P(o, fmt.Sprintf("Um triângulo retângulo tem catetos %d e %d. Qual é a sua área? (digite um número inteiro)", p, q),
			strconv.Itoa(p*q/2), "A área é metade do produto dos catetos.", f)
	default:
		a, b := w19N(-5, 5), w19N(-5, 5)
		c, d := w19N(-5, 5), w19N(-5, 5)
		e, g := a+2*(c-a), b+2*(d-b)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		w19I(f, "e", e)
		w19I(f, "f", g)
		return w19P(o, fmt.Sprintf("Qual é o dobro da área do triângulo com vértices (%d,%d), (%d,%d), (%d,%d)? (digite um número inteiro)", a, b, c, d, e, g),
			"0", "O terceiro ponto está sobre a reta que passa pelos dois primeiros, então os pontos são colineares.", f)
	}
}

func w19GeomCircle(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(-8, 8), w19N(-8, 8)
		c, d := w19N(-8, 8), w19N(-8, 8)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é o raio ao quadrado da circunferência de centro em (%d,%d) que passa por (%d,%d)? (digite um número inteiro)", a, b, c, d),
			strconv.Itoa((c-a)*(c-a)+(d-b)*(d-b)), "O raio ao quadrado é a distância ao quadrado até o centro.", f)
	case 2:
		p, q := w19N(-8, 8), w19N(-8, 8)
		r, s := w19N(-8, 8), w19N(-8, 8)
		w19I(f, "p", p)
		w19I(f, "q", q)
		w19I(f, "r", r)
		w19I(f, "s", s)
		return w19P(o, fmt.Sprintf("Um diâmetro tem extremidades (%d,%d) e (%d,%d). Qual é o dobro da coordenada real do centro? (digite um número inteiro)", p, q, r, s),
			strconv.Itoa(p+r), "O centro é o ponto médio, então sua coordenada real é (p+r)/2.", f)
	default:
		a, b := w19N(-8, 8), w19N(-8, 8)
		c, d := w19N(-8, 8), w19N(-8, 8)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é |z-c|^2 para z = (%d,%d) e c = (%d,%d)? (digite um número inteiro)", c, d, a, b),
			strconv.Itoa((c-a)*(c-a)+(d-b)*(d-b)), "Eleve ao quadrado as diferenças das coordenadas e some.", f)
	}
}

func w19GeomReflection(o int) generator.Problem {
	a, b := w19N(1, 12), w19N(1, 12)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é a parte imaginária da reflexão de %d+%di em relação ao eixo real? (digite um número inteiro)", a, b),
			strconv.Itoa(-b), "A reflexão em relação ao eixo real conjuga o ponto.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é a parte real da reflexão de %d+%di em relação ao eixo imaginário? (digite um número inteiro)", a, b),
			strconv.Itoa(-a), "A reflexão em relação ao eixo imaginário leva z a -conj(z).", f)
	default:
		return w19P(o, fmt.Sprintf("Qual é a parte real da reflexão de %d+%di em relação à reta y=x? (digite um número inteiro)", a, b),
			strconv.Itoa(b), "A reflexão em y=x troca as coordenadas.", f)
	}
}

func w19GeomSpiral(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		p, q := w19N(1, 9), w19N(1, 9)
		k := w19N(1, 5)
		w19I(f, "p", p)
		w19I(f, "q", q)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("O segmento de 0 a %d+%di é multiplicado por %di. Qual é o fator de escala? (digite um número inteiro)", p, q, k),
			strconv.Itoa(k), "A multiplicação por ki escala por |k|.", f)
	case 2:
		k := w19N(1, 15)
		w19I(f, "k", k)
		return w19P(o, fmt.Sprintf("A multiplicação por %di gira o plano em quantos graus? (digite um número inteiro)", k),
			strconv.Itoa(90*k), "Cada fator de i é um quarto de volta, então k fatores dão 90k graus.", f)
	default:
		k1, k2 := w19N(1, 4), w19N(1, 4)
		w19I(f, "k1", k1)
		w19I(f, "k2", k2)
		return w19P(o, fmt.Sprintf("Uma espiral de escala %d é seguida por uma de escala %d. Qual é a escala da composição? (digite um número inteiro)", k1, k2),
			strconv.Itoa(k1*k2), "Compor semelhanças multiplica seus fatores de escala.", f)
	}
}

func w19GeomPtolemy(o int) generator.Problem {
	p, q := w19N(1, 12), w19N(1, 12)
	f := map[string]string{}
	w19I(f, "p", p)
	w19I(f, "q", q)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Um retângulo tem lados %d e %d. Qual é o produto de suas diagonais? (digite um número inteiro)", p, q),
			strconv.Itoa(p*p+q*q), "Cada diagonal tem comprimento ao quadrado p^2+q^2, então o produto é esse valor.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Um retângulo tem lados %d e %d. Qual é AB*CD + BC*DA na desigualdade de Ptolomeu? (digite um número inteiro)", p, q),
			strconv.Itoa(2*p*q), "Os dois produtos adjacentes são ambos pq.", f)
	default:
		return w19P(o, fmt.Sprintf("Para o mesmo retângulo de lados %d e %d, qual é a diferença entre os dois lados da relação de Ptolomeu? (insira um número inteiro)", p, q),
			strconv.Itoa((p-q)*(p-q)), "A diferença de igualdade é a diferença dos quadrados dos lados.", f)
	}
}

func w19GeomTriangle(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(1, 20), w19N(1, 20)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Para z = %d e w = %di, qual é |z|+|w|? (insira um número inteiro)", a, b),
			strconv.Itoa(a+b), "Os módulos são as duas coordenadas positivas.", f)
	case 2:
		a, b := w19N(1, 10), w19N(1, 10)
		c, d := w19N(1, 10), w19N(1, 10)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Para z = %d+%di e w = %d+%di, qual é |z+w|^2? (insira um número inteiro)", a, b, c, d),
			strconv.Itoa((a+c)*(a+c)+(b+d)*(b+d)), "Some as coordenadas, depois eleve ao quadrado e some.", f)
	default:
		a, b := w19N(1, 12), w19N(1, 12)
		w19I(f, "a", a)
		w19I(f, "b", b)
		return w19P(o, fmt.Sprintf("Para z = %d+%di, qual é |z|^2? (insira um número inteiro)", a, b),
			strconv.Itoa(a*a+b*b), "O módulo ao quadrado é a soma dos quadrados das partes.", f)
	}
}

func w19GeomCentroid(o int) generator.Problem {
	a, b, c := w19N(1, 9), w19N(1, 9), w19N(1, 9)
	d, e, g := w19N(1, 9), w19N(1, 9), w19N(1, 9)
	f := map[string]string{}
	w19I(f, "a", a)
	w19I(f, "b", b)
	w19I(f, "c", c)
	w19I(f, "d", d)
	w19I(f, "e", e)
	w19I(f, "f", g)
	switch o {
	case 1:
		return w19P(o, fmt.Sprintf("Qual é o triplo da coordenada real do baricentro de (%d,%d), (%d,%d), (%d,%d)? (insira um número inteiro)", a, b, c, d, e, g),
			strconv.Itoa(a+c+e), "O baricentro faz a média das coordenadas, então o triplo dele é a soma delas.", f)
	case 2:
		return w19P(o, fmt.Sprintf("Qual é o triplo da coordenada imaginária do baricentro de (%d,%d), (%d,%d), (%d,%d)? (insira um número inteiro)", a, b, c, d, e, g),
			strconv.Itoa(b+d+g), "Faça a média das coordenadas imaginárias e multiplique por três.", f)
	default:
		return w19P(o, fmt.Sprintf("Qual é a soma das coordenadas reais dos vértices (%d,%d), (%d,%d), (%d,%d)? (insira um número inteiro)", a, b, c, d, e, g),
			strconv.Itoa(a+c+e), "Some as partes reais antes de dividir.", f)
	}
}

func w19GeomPerpendicular(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		a, b := w19N(1, 10), w19N(1, 10)
		c, d := w19N(1, 10), w19N(1, 10)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é o produto escalar de (%d,%d) e (%d,%d)? (insira um número inteiro)", a, b, c, d),
			strconv.Itoa(a*c+b*d), "O produto escalar é ac+bd.", f)
	case 2:
		a, b := w19N(1, 10), w19N(1, 10)
		c, d := w19N(1, 10), w19N(1, 10)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é o determinante de (%d,%d) e (%d,%d)? (insira um número inteiro)", a, b, c, d),
			strconv.Itoa(a*d-b*c), "O determinante é ad-bc.", f)
	default:
		p, q := w19N(1, 12), w19N(1, 12)
		w19I(f, "p", p)
		w19I(f, "q", q)
		return w19P(o, fmt.Sprintf("Quantos ângulos retos tem um retângulo de %d por %d? (insira um número inteiro)", p, q),
			"4", "Todo retângulo tem quatro ângulos retos.", f)
	}
}

func w19GeomLattice(o int) generator.Problem {
	f := map[string]string{}
	switch o {
	case 1:
		n := w19N(1, 30)
		w19I(f, "n", n)
		return w19P(o, fmt.Sprintf("Quantos pontos da rede pertencem ao quadrado fechado [0,%d] x [0,%d]? (insira um número inteiro)", n, n),
			strconv.Itoa((n+1)*(n+1)), "Cada eixo tem n+1 coordenadas inteiras.", f)
	case 2:
		a, b := w19N(0, 12), w19N(0, 12)
		c, d := w19N(0, 12), w19N(0, 12)
		w19I(f, "a", a)
		w19I(f, "b", b)
		w19I(f, "c", c)
		w19I(f, "d", d)
		return w19P(o, fmt.Sprintf("Qual é a distância ao quadrado entre (%d,%d) e (%d,%d)? (insira um número inteiro)", a, b, c, d),
			strconv.Itoa((c-a)*(c-a)+(d-b)*(d-b)), "A distância ao quadrado é a norma da diferença.", f)
	default:
		w, h := w19N(1, 15), w19N(1, 15)
		w19I(f, "w", w)
		w19I(f, "h", h)
		return w19P(o, fmt.Sprintf("Qual é a área do retângulo da rede [0,%d] x [0,%d]? (insira um número inteiro)", w, h),
			strconv.Itoa(w*h), "Um retângulo da rede tem área inteira w*h.", f)
	}
}
