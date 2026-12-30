package abstract

// Wave 7 abstract algebra, remaining batch. Every family returns an integer
// computed from published facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerWave7Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"abstract.group.wreath":           "wreath",
		"abstract.group.free_product":     "free_product",
		"abstract.group.extension":        "extension",
		"abstract.rep.character":          "character",
		"abstract.rep.maschke":            "maschke",
		"abstract.rep.schur":              "schur",
		"abstract.rep.induced":            "induced",
		"abstract.poly.resultant":         "resultant",
		"abstract.poly.discriminant":      "discriminant",
		"abstract.poly.eisenstein":        "eisenstein",
		"abstract.rings.fractional_ideal": "fractional_ideal",
		"abstract.rings.dedekind":         "dedekind",
		"abstract.rings.valuation":        "valuation",
		"abstract.rings.primary":          "primary",
		"abstract.structures.nakayama":    "nakayama",
		"abstract.structures.exterior":    "exterior",
	} {
		reg.Register(id, &w7AbstractRemainingGen{kind: kind})
	}
}

type w7AbstractRemainingGen struct{ kind string }

func (g *w7AbstractRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "wreath":
		return w7Wreath(kp)
	case "free_product":
		return w7FreeProduct(kp)
	case "extension":
		return w7Extension(kp)
	case "character":
		return w7Character(kp)
	case "maschke":
		return w7Maschke(kp)
	case "schur":
		return w7Schur(kp)
	case "induced":
		return w7Induced(kp)
	case "resultant":
		return w7Resultant(kp)
	case "discriminant":
		return w7Discriminant(kp)
	case "eisenstein":
		return w7Eisenstein(kp)
	case "fractional_ideal":
		return w7FractionalIdeal(kp)
	case "dedekind":
		return w7Dedekind(kp)
	case "valuation":
		return w7Valuation(kp)
	case "primary":
		return w7Primary(kp)
	case "nakayama":
		return w7Nakayama(kp)
	case "exterior":
		return w7Exterior(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7RA(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w7RAI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w7Linear(a, b int) string {
	s := fmt.Sprintf("%d x", a)
	if a == 1 {
		s = "x"
	} else if a == -1 {
		s = "-x"
	}
	if b > 0 {
		s += fmt.Sprintf("+%d", b)
	} else if b < 0 {
		s += strconv.Itoa(b)
	}
	return s
}

func w7Quadratic(a, b, c int) string {
	s := fmt.Sprintf("%d x^2", a)
	if a == 1 {
		s = "x^2"
	} else if a == -1 {
		s = "-x^2"
	}
	if b != 0 {
		term := fmt.Sprintf("%d x", b)
		if b == 1 {
			term = "x"
		} else if b == -1 {
			term = "-x"
		}
		if b > 0 {
			s += "+" + term
		} else {
			s += term
		}
	}
	if c > 0 {
		s += fmt.Sprintf("+%d", c)
	} else if c < 0 {
		s += strconv.Itoa(c)
	}
	return s
}

func w7Wreath(kp int) generator.Problem {
	m := w7RA(2, 5)
	n := w7RA(2, 4)
	base := 1
	for i := 0; i < n; i++ {
		base *= m
	}
	f := map[string]string{}
	w7RAI(f, "m", m)
	w7RAI(f, "n", n)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Para o produto entrelaçado \\(C_%d \\wr S_%d\\), qual é a ordem \\(m^n n\\)?", m, n), strconv.Itoa(base*n),
			fmt.Sprintf("\\(|C_%d|^%d\\cdot %d=%d\\).", m, n, n, base*n), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Para \\(C_%d \\wr S_%d\\), qual é o tamanho do grupo base \\(C_%d^%d\\)?", m, n, m, n), strconv.Itoa(base),
			fmt.Sprintf("\\(%d^%d=%d\\).", m, n, base), f)
	default:
		return w7A(kp, fmt.Sprintf("Para \\(C_%d \\wr S_%d\\), sobre quantas coordenadas o grupo base age?", m, n), strconv.Itoa(n),
			"O grupo base tem uma cópia do grupo cíclico para cada uma das n coordenadas.", f)
	}
}

func w7FreeProduct(kp int) generator.Problem {
	r := w7RA(1, 4)
	s := w7RA(1, 4)
	f := map[string]string{}
	w7RAI(f, "r", r)
	w7RAI(f, "s", s)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("O produto livre \\(C_%d * C_%d\\) é gerado pelos dois fatores cíclicos. Qual é o número mínimo de geradores?", r, s), strconv.Itoa(r+s),
			fmt.Sprintf("O produto livre de grupos de postos %d e %d tem posto %d.", r, s, r+s), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Qual é o posto da abelianização de \\(C_%d * C_%d\\)?", r, s), strconv.Itoa(r+s),
			"Abelianizar um produto livre dá a soma direta das abelianizações, então os postos se somam.", f)
	default:
		return w7A(kp, fmt.Sprintf("Para o produto livre \\(C_%d * C_%d\\) com posto da abelianização %d, qual é sua característica de Euler \\(1-r\\)?", r, s, r+s), strconv.Itoa(1-(r+s)),
			fmt.Sprintf("\\(1-(%d)=%d\\).", r+s, 1-(r+s)), f)
	}
}

func w7Extension(kp int) generator.Problem {
	n := w7RA(2, 6)
	m := w7RA(2, 6)
	f := map[string]string{}
	w7RAI(f, "n", n)
	w7RAI(f, "m", m)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Uma extensão de grupos \\(1\\to N\\to G\\to Q\\to 1\\) tem \\(|N|=%d\\) e \\(|Q|=%d\\). Qual é \\(|G|\\)?", n, m), strconv.Itoa(n*m),
			"A ordem do grupo do meio é o produto das ordens do núcleo e do quociente.", f)
	case 2:
		return w7A(kp, fmt.Sprintf("Para um subgrupo normal \\(N\\) de ordem %d em um grupo \\(G\\) de ordem %d, qual é o índice \\([G:N]\\)?", n, n*m), strconv.Itoa(m),
			fmt.Sprintf("\\([G:N]=|G|/|N|=%d/%d=%d\\).", n*m, n, m), f)
	default:
		is := 0
		if mathutil.GCD(n, m) == 1 {
			is = 1
		}
		w7RAI(f, "split", is)
		return w7A(kp, fmt.Sprintf("Para um produto semidireto \\(N\\rtimes Q\\) com \\(|N|=%d\\) e \\(|Q|=%d\\), a extensão é cindida quando as ordens são coprimas? Digite 1 para sim e 0 para não.", n, m), strconv.Itoa(is),
			fmt.Sprintf("A extensão é cindida quando a ação é compatível e as ordens são coprimas. Aqui \\(\\gcd(%d,%d)=%d\\), então a resposta é %d.", n, m, mathutil.GCD(n, m), is), f)
	}
}

func w7Character(kp int) generator.Problem {
	n := w7RA(2, 6)
	a := w7RA(1, 5)
	b := w7RA(1, 5)
	f := map[string]string{}
	w7RAI(f, "n", n)
	w7RAI(f, "a", a)
	w7RAI(f, "b", b)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Uma representação de um grupo de ordem %d tem dimensão %d. Qual é o valor do caráter na identidade?", n, a), strconv.Itoa(a),
			"O caráter na identidade é o traço da matriz identidade, que é a dimensão.", f)
	case 2:
		return w7A(kp, fmt.Sprintf("Uma representação é a soma direta de representações de dimensões %d e %d. Qual é o valor do caráter na identidade?", a, b), strconv.Itoa(a+b),
			"As dimensões se somam na soma direta, então o caráter na identidade é a soma das dimensões.", f)
	default:
		return w7A(kp, fmt.Sprintf("Um grupo abeliano de ordem %d tem uma representação de dimensão %d. Quantos caracteres complexos irredutíveis o grupo tem?", n, a), strconv.Itoa(n),
			"Toda representação complexa irredutível de um grupo abeliano finito é unidimensional, e há uma para cada elemento do grupo.", f)
	}
}

func w7Maschke(kp int) generator.Problem {
	n := w7RA(2, 10)
	primes := []int{2, 3, 5, 7}
	p := primes[rand.Intn(len(primes))]
	f := map[string]string{}
	w7RAI(f, "n", n)
	w7RAI(f, "p", p)
	switch kp {
	case 1:
		is := 1
		if n%p == 0 {
			is = 0
		}
		w7RAI(f, "invertible", is)
		return w7A(kp, fmt.Sprintf("O teorema de Maschke sobre um corpo de característica %d se aplica a um grupo finito de ordem %d quando a característica não divide a ordem. Digite 1 se se aplica e 0 caso contrário.", p, n), strconv.Itoa(is),
			fmt.Sprintf("A característica %d divide a ordem do grupo %d? A resposta é %d.", p, n, is), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Para um grupo de ordem %d sobre característica %d, qual é a ordem usada no argumento de média do teorema de Maschke?", n, p), strconv.Itoa(n),
			"A soma de média percorre todos os elementos do grupo, então o denominador é a ordem do grupo.", f)
	default:
		return w7A(kp, fmt.Sprintf("Para um grupo de ordem %d sobre característica %d, qual é a ordem do grupo módulo a característica?", n, p), strconv.Itoa(n%p),
			fmt.Sprintf("\\(%d\\bmod %d=%d\\).", n, p, n%p), f)
	}
}

func w7Schur(kp int) generator.Problem {
	d := w7RA(2, 8)
	typ := rand.Intn(3)
	f := map[string]string{}
	w7RAI(f, "d", d)
	w7RAI(f, "type", typ)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Para uma representação complexa irredutível de dimensão %d e tipo real %s, qual é a dimensão da sua álgebra de endomorfismos sobre C?", d, []string{"real", "complex", "quaternionic"}[typ]), "1",
			"O lema de Schur diz que a álgebra de endomorfismos é unidimensional sobre os números complexos.", f)
	case 2:
		dim := []int{1, 2, 4}[typ]
		return w7A(kp, fmt.Sprintf("Para uma representação real irredutível de dimensão %d e tipo %s, qual é a dimensão da sua álgebra de divisão sobre R?", d, []string{"real", "complex", "quaternionic"}[typ]), strconv.Itoa(dim),
			"As três álgebras de divisão reais têm dimensões 1, 2 e 4.", f)
	default:
		is := rand.Intn(2)
		w7RAI(f, "intertwiner", is)
		return w7A(kp, fmt.Sprintf("Para representações complexas irredutíveis não isomorfas de dimensão %d e tipo real %s, quantos operadores de entrelaçamento linearmente independentes existem? Digite 0 ou 1.", d, []string{"real", "complex", "quaternionic"}[typ]), "0",
			"O lema de Schur diz que não há operadores de entrelaçamento não nulos entre irredutíveis não isomorfas.", f)
	}
}

func w7Induced(kp int) generator.Problem {
	index := w7RA(2, 5)
	degree := w7RA(1, 4)
	f := map[string]string{}
	w7RAI(f, "index", index)
	w7RAI(f, "degree", degree)
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Uma representação de um subgrupo tem grau %d e índice %d. Qual é o grau da representação induzida?", degree, index), strconv.Itoa(index*degree),
			"O grau de uma representação induzida é o índice vezes o grau.", f)
	case 2:
		return w7A(kp, fmt.Sprintf("Para uma representação induzida de índice %d e grau %d, qual é o valor do seu caráter na identidade?", index, degree), strconv.Itoa(index*degree),
			"Na identidade, o caráter induzido é o índice vezes o grau original.", f)
	default:
		mult := rand.Intn(2)
		w7RAI(f, "multiplicity", mult)
		return w7A(kp, fmt.Sprintf("Para uma representação induzida de índice %d e grau %d, pela reciprocidade de Frobenius uma irredutível ocorre com multiplicidade 0 ou 1. Se ela ocorre uma vez, qual é a multiplicidade? Digite 1.", index, degree), "1",
			"A reciprocidade de Frobenius transforma a questão da multiplicidade em um produto interno comum.", f)
	}
}

func w7Resultant(kp int) generator.Problem {
	a := w7RA(-4, 4)
	if a == 0 {
		a = 1
	}
	b := w7RA(-4, 4)
	c := w7RA(-4, 4)
	if c == 0 {
		c = 1
	}
	d := w7RA(-4, 4)
	det := a*d - b*c
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Qual é o resultante dos polinômios lineares \\(a x+b\\) e \\(c x+d\\) com \\(a=%d\\), \\(b=%d\\), \\(c=%d\\), \\(d=%d\\)?", a, b, c, d), strconv.Itoa(det),
			fmt.Sprintf("O resultante é \\(ad-bc=%d\\).", det), f)
	case 2:
		is := 0
		if det == 0 {
			is = 1
		}
		w7RAI(f, "common_root", is)
		return w7A(kp, fmt.Sprintf("Os polinômios lineares \\(%s\\) e \\(%s\\) têm uma raiz comum? Digite 1 para sim e 0 para não.", w7Linear(a, b), w7Linear(c, d)), strconv.Itoa(is),
			fmt.Sprintf("Uma raiz comum existe exatamente quando o resultante \\(ad-bc=%d\\) é zero.", det), f)
	default:
		return w7A(kp, fmt.Sprintf("Para \\(a=%d\\) e \\(c=%d\\), qual é o produto dos coeficientes líderes na fórmula do resultante?", a, c), strconv.Itoa(a*c),
			fmt.Sprintf("Os coeficientes líderes se multiplicam como \\((%d)(%d)=%d\\).", a, c, a*c), f)
	}
}

func w7Discriminant(kp int) generator.Problem {
	a := w7RA(1, 4)
	b := w7RA(-4, 4)
	c := w7RA(-4, 4)
	disc := b*b - 4*a*c
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Qual é o discriminante \\(b^2-4ac\\) de \\(%s\\)?", w7Quadratic(a, b, c)), strconv.Itoa(disc),
			fmt.Sprintf("\\((%d)^2-4(%d)(%d)=%d\\).", b, a, c, disc), f)
	case 2:
		is := 0
		if disc == 0 {
			is = 1
		}
		w7RAI(f, "repeated", is)
		return w7A(kp, fmt.Sprintf("\\(%s\\) tem uma raiz repetida? Digite 1 para sim e 0 para não.", w7Quadratic(a, b, c)), strconv.Itoa(is),
			"Uma raiz repetida ocorre exatamente quando o discriminante é zero.", f)
	default:
		sign := 0
		if disc > 0 {
			sign = 1
		} else if disc < 0 {
			sign = -1
		}
		w7RAI(f, "sign", sign)
		return w7A(kp, fmt.Sprintf("Para a quadrática \\(%s\\), digite 1 se o discriminante for positivo, 0 se for zero e -1 se for negativo.", w7Quadratic(a, b, c)), strconv.Itoa(sign),
			fmt.Sprintf("O discriminante é %d, então seu código de sinal é %d.", disc, sign), f)
	}
}

func w7Eisenstein(kp int) generator.Problem {
	p := []int{2, 3, 5, 7}[rand.Intn(4)]
	degree := w7RA(3, 4)
	coefs := make([]int, degree+1)
	coefs[degree] = 1
	for i := 0; i < degree; i++ {
		coefs[i] = p * w7RA(1, 3)
	}
	coefs[0] = p * w7RA(1, 3)
	f := map[string]string{"p": strconv.Itoa(p), "degree": strconv.Itoa(degree)}
	f["coefs"] = fmt.Sprintf("%v", coefs)
	switch kp {
	case 1:
		count := 0
		for i := 0; i < degree; i++ {
			if coefs[i]%p == 0 {
				count++
			}
		}
		return w7A(kp, fmt.Sprintf("Para o polinômio com coeficientes %v e primo \\(p=%d\\), quantos coeficientes não líderes são divisíveis por p?", coefs, p), strconv.Itoa(count),
			"Todo coeficiente não líder é um múltiplo positivo de p.", f)
	case 2:
		return w7A(kp, fmt.Sprintf("O polinômio com coeficientes %v é de Eisenstein em \\(p=%d\\). Ele é irredutível sobre Q? Digite 1 para sim e 0 para não.", coefs, p), "1",
			"O critério de Eisenstein fornece a irredutibilidade diretamente.", f)
	default:
		is := 0
		if coefs[0]%(p*p) == 0 {
			is = 1
		}
		w7RAI(f, "p_squared_divides_constant", is)
		return w7A(kp, fmt.Sprintf("Para o coeficiente constante %d e \\(p=%d\\), \\(p^2\\) divide a constante? Digite 1 para sim e 0 para não.", coefs[0], p), strconv.Itoa(is),
			fmt.Sprintf("\\(%d^2=%d\\), e a constante é %d.", p, p*p, coefs[0]), f)
	}
}

func w7FractionalIdeal(kp int) generator.Problem {
	a, b := w7RA(1, 5), w7RA(2, 5)
	c, d := w7RA(1, 5), w7RA(2, 5)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("O ideal fracionário \\((a/b)\\) tem \\(a=%d\\) e \\(b=%d\\). Qual é o numerador do seu inverso \\((b/a)\\)?", a, b), strconv.Itoa(b),
			fmt.Sprintf("O inverso de \\((a/b)\\) é \\((b/a)\\), cujo numerador é %d.", b), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Multiplique os ideais fracionários \\((a/b)\\) e \\((c/d)\\) com \\(a=%d\\), \\(b=%d\\), \\(c=%d\\), \\(d=%d\\). Qual é o numerador do produto?", a, b, c, d), strconv.Itoa(a*c),
			fmt.Sprintf("O produto é \\((ac)/(bd)\\), com numerador \\((%d)(%d)=%d\\).", a, c, a*c), f)
	default:
		is := 0
		if b == 1 {
			is = 1
		}
		w7RAI(f, "integral", is)
		return w7A(kp, fmt.Sprintf("O ideal fracionário \\((a/b)\\) com \\(a=%d\\) e \\(b=%d\\) é integral, ou seja, está contido no anel dos inteiros? Digite 1 para sim e 0 para não.", a, b), strconv.Itoa(is),
			"Neste modelo o ideal é integral exatamente quando seu denominador é 1.", f)
	}
}

func w7Dedekind(kp int) generator.Problem {
	n := w7RA(6, 30)
	count := 0
	m := n
	for p := 2; p*p <= m; p++ {
		for m%p == 0 {
			count++
			m /= p
		}
	}
	if m > 1 {
		count++
	}
	f := map[string]string{"n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Quantos fatores primos %d tem, contados com multiplicidade?", n), strconv.Itoa(count),
			fmt.Sprintf("Fatore %d e conte os fatores com multiplicidade: %d.", n, count), f)
	case 2:
		distinct := 0
		m2 := n
		for q := 2; q <= m2; q++ {
			if m2%q == 0 {
				distinct++
				for m2%q == 0 {
					m2 /= q
				}
			}
		}
		w7RAI(f, "distinct_primes", distinct)
		return w7A(kp, fmt.Sprintf("Quantos ideais primos distintos aparecem na fatoração do ideal gerado por %d?", n), strconv.Itoa(distinct),
			"Primos distintos na fatoração de n dão ideais primos distintos.", f)
	default:
		return w7A(kp, fmt.Sprintf("Se %d tem %d fatores primos contados com multiplicidade, quantos tem %d ao quadrado?", n, count, n), strconv.Itoa(2*count),
			"Elevar ao quadrado dobra cada expoente, então a contagem total dobra.", f)
	}
}

func w7Valuation(kp int) generator.Problem {
	p := []int{2, 3, 5, 7}[rand.Intn(4)]
	a := w7RA(1, 4)
	b := w7RA(1, 4)
	na := 1
	nb := 1
	for i := 0; i < a; i++ {
		na *= p
	}
	for i := 0; i < b; i++ {
		nb *= p
	}
	f := map[string]string{"p": strconv.Itoa(p), "a": strconv.Itoa(a), "b": strconv.Itoa(b)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Qual é a valuação p-ádica \\(v_%d(%d)\\)?", p, na), strconv.Itoa(a),
			fmt.Sprintf("\\(%d=%d^%d\\), então a valuação é %d.", na, p, a, a), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Qual é \\(v_%d(%d)+v_%d(%d)\\)?", p, na, p, nb), strconv.Itoa(a+b),
			fmt.Sprintf("As valuações se somam: \\(%d+%d=%d\\).", a, b, a+b), f)
	default:
		is := 0
		if a >= 0 {
			is = 1
		}
		w7RAI(f, "in_ring", is)
		return w7A(kp, fmt.Sprintf("%d está no anel de valuação de \\(v_%d\\)? Digite 1 para sim e 0 para não.", na, p), strconv.Itoa(is),
			"O anel de valuação contém exatamente os elementos de valuação não negativa.", f)
	}
}

func w7Primary(kp int) generator.Problem {
	p := []int{2, 3, 5, 7}[rand.Intn(4)]
	n := w7RA(1, 4)
	f := map[string]string{"p": strconv.Itoa(p), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("O ideal \\((p^n)\\) em Z tem \\(p=%d\\) e \\(n=%d\\). Qual é o expoente do seu radical?", p, n), strconv.Itoa(n),
			fmt.Sprintf("O radical de \\((p^n)\\) é \\((p)\\), e seu expoente no ideal original é %d.", n), f)
	case 2:
		return w7A(kp, fmt.Sprintf("O ideal \\((p^n)\\) com \\(p=%d\\) e \\(n=%d\\) é primário? Digite 1 para sim e 0 para não.", p, n), "1",
			fmt.Sprintf("Uma potência de um ideal primo é primária; aqui o primo é %d.", p), f)
	default:
		return w7A(kp, fmt.Sprintf("Quantos primos minimais o ideal \\((p^n)\\) com \\(p=%d\\) e \\(n=%d\\) tem?", p, n), "1",
			"O radical é o único ideal primo (p).", f)
	}
}

func w7Nakayama(kp int) generator.Problem {
	d := w7RA(3, 8)
	j := w7RA(0, d)
	f := map[string]string{"d": strconv.Itoa(d), "j": strconv.Itoa(j)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Um módulo finitamente gerado M tem dimensão %d e JM tem dimensão %d. Qual é o número mínimo de geradores de M?", d, j), strconv.Itoa(d-j),
			fmt.Sprintf("Nakayama diz que o número mínimo é \\(\\dim M/JM=%d-%d=%d\\).", d, j, d-j), f)
	case 2:
		is := 0
		if j < d {
			is = 1
		}
		w7RAI(f, "hypothesis", is)
		return w7A(kp, fmt.Sprintf("Para M de dimensão %d com JM de dimensão %d, a hipótese de Nakayama de que JM é um sub-módulo próprio vale? Digite 1 para sim e 0 para não.", d, j), strconv.Itoa(is),
			"JM é próprio exatamente quando sua dimensão é menor que a dimensão de M.", f)
	default:
		return w7A(kp, fmt.Sprintf("Para M de dimensão %d com JM de dimensão %d, qual é a dimensão de M/JM?", d, j), strconv.Itoa(d-j),
			fmt.Sprintf("\\(\\dim M/JM=%d-%d=%d\\).", d, j, d-j), f)
	}
}

func w7Exterior(kp int) generator.Problem {
	n := w7RA(3, 7)
	k := w7RA(1, n-1)
	f := map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)}
	switch kp {
	case 1:
		return w7A(kp, fmt.Sprintf("Qual é a dimensão de \\(\\Lambda^k\\mathbb{R}^%d\\) para \\(k=%d\\)?", n, k), strconv.Itoa(w7Binom(n, k)),
			fmt.Sprintf("A dimensão é \\(\\binom{%d}{%d}=%d\\).", n, k, w7Binom(n, k)), f)
	case 2:
		return w7A(kp, fmt.Sprintf("Quantos k-vetores da base de \\(\\Lambda^k\\mathbb{R}^%d\\) com k=%d contêm a primeira coordenada?", n, k), strconv.Itoa(w7Binom(n-1, k-1)),
			"Escolha as k-1 coordenadas restantes entre as outras n-1 coordenadas.", f)
	default:
		total := 1
		for i := 0; i < n; i++ {
			total *= 2
		}
		return w7A(kp, fmt.Sprintf("Qual é a dimensão total da álgebra exterior \\(\\Lambda\\mathbb{R}^%d\\)?", n), strconv.Itoa(total),
			fmt.Sprintf("A álgebra exterior tem um elemento de base para cada subconjunto das %d coordenadas, então sua dimensão é \\(2^%d=%d\\).", n, n, total), f)
	}
}

func w7Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
	}
	return r
}
