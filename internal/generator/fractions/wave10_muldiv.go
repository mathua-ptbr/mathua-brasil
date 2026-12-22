package fractions

// Wave 10 multiplication, division and mixed-number generators. Every answer is
// an integer: a reduced numerator, a reduced denominator, a whole part, a count
// or a yes/no code.

import (
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func w10MultWholeCancel(kp int) generator.Problem {
	w := w10R(2, 9)
	b := w10R(2, 9)
	a := w10R(1, b-1)
	n := w * a
	g := mathutil.GCD(n, b)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d vezes %d/%d e simplifique. Qual é o numerador?", w, a, b), n/g,
			fmt.Sprintf("Multiplique primeiro: %d vezes %d é %d. Dividir numerador e denominador por %d dá %d/%d.", w, a, n, g, n/g, b/g), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d vezes %d/%d e simplifique. Qual é o denominador?", w, a, b), b/g,
			fmt.Sprintf("O produto sem simplificar é %d/%d, e dividir ambos os termos por %d dá denominador %d.", n, b, g, b/g), "w", w, "a", a, "b", b)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira do produto %d vezes %d/%d?", w, a, b), n/b,
			fmt.Sprintf("O produto é %d/%d, que contém %d unidades inteiras de tamanho %d.", n, b, n/b, b), "w", w, "a", a, "b", b)
	}
}

func w10EstimateProduct(kp int) generator.Problem {
	draw := func() (a, b, c, d, num, den int) {
		b = []int{2, 3, 4, 6}[w10R(0, 3)]
		d = []int{2, 3, 4, 6}[w10R(0, 3)]
		a = w10R(1, b-1)
		c = w10R(1, d-1)
		return a, b, c, d, a * c, b * d
	}
	a, b, c, d, num, den := draw()
	switch kp {
	case 1:
		// Reports 495-497: the old code asked "closest to" but answered
		// "less than, equal to or greater than one half", so 3/8 was labelled
		// closest to 0. Compare distances to 0, 1/2 and 1, and redraw an exact
		// quarter or three quarters, where two benchmarks are equidistant.
		for 4*num == den || 4*num == 3*den {
			a, b, c, d, num, den = draw()
		}
		code := 0
		if 4*num > den {
			code = 1
		}
		if 4*num > 3*den {
			code = 2
		}
		label := []string{"0", "1/2", "1"}[code]
		return w10Problem(kp, fmt.Sprintf("%d/%d vezes %d/%d está mais perto de 0, 1/2 ou 1? Digite 0, 1 ou 2.", a, b, c, d), code,
			fmt.Sprintf("O produto é %d/%d, que está mais perto de %s.", num, den, label), "a", a, "b", b, "c", c, "d", d)
	case 2:
		code := 0
		if num*2 < den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d vezes %d/%d é menor que 1/2? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("O produto é %d/%d, que %s 1/2.", num, den, map[bool]string{true: "é menor que", false: "não é menor que"}[num*2 < den]), "a", a, "b", b, "c", c, "d", d)
	default:
		q := (num + den/2) / den
		return w10Problem(kp, fmt.Sprintf("Estime %d/%d vezes %d/%d como um número inteiro.", a, b, c, d), q,
			fmt.Sprintf("O produto é %d/%d, cujo número inteiro mais próximo é %d.", num, den, q), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10MultScaling(kp int) generator.Problem {
	w := w10R(2, 9)
	a := w10R(1, 9)
	b := w10R(2, 9)
	n := w * a
	g := mathutil.GCD(n, b)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Aplique a escala %d/%d a %d e simplifique. Qual é o numerador?", w, a, b), n/g,
			fmt.Sprintf("%d vezes %d é %d, e ambos os termos dividem por %d.", w, a, n, g), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Aplique a escala %d/%d a %d. Qual é a parte inteira do resultado?", w, a, b), n/b,
			fmt.Sprintf("O resultado é %d/%d, que contém %d unidades inteiras.", n, b, n/b), "w", w, "a", a, "b", b)
	default:
		code := 0
		if a > b {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("Multiplicar %d pela escala %d/%d dá um resultado maior que %d. Digite 1 se verdadeiro e 0 se falso.", w, a, b, w), code,
			fmt.Sprintf("O fator de escala %d/%d %s 1, logo o resultado %s o original.", a, b, map[bool]string{true: "é maior que", false: "não é maior que"}[a > b], map[bool]string{true: "é maior que", false: "não é maior que"}[a > b]), "w", w, "a", a, "b", b)
	}
}

func w10MultUnit(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(2, 9)
	num := a
	g := mathutil.GCD(num, b*c)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d por 1/%d e simplifique. Qual é o denominador?", a, b, c), b*c/g,
			fmt.Sprintf("O produto é %d/%d, e dividir ambos os termos por %d dá denominador %d.", a, b*c, g, b*c/g), "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d por 1/%d e simplifique. Qual é o numerador?", a, b, c), num/g,
			fmt.Sprintf("O produto é %d/%d, que se reduz ao numerador %d.", a, b*c, num/g), "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é o denominador do produto sem simplificar %d/%d vezes 1/%d?", a, b, c), b*c,
			fmt.Sprintf("Multiplicar os denominadores dá %d vezes %d, que é %d.", b, c, b*c), "a", a, "b", b, "c", c)
	}
}

func w10MultThree(kp int) generator.Problem {
	a := w10R(1, 8)
	b := w10R(2, 9)
	c := w10R(1, 8)
	d := w10R(2, 9)
	e := w10R(1, 8)
	f := w10R(2, 9)
	num := a * c * e
	den := b * d * f
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d vezes %d/%d vezes %d/%d e simplifique. Qual é o numerador?", a, b, c, d, e, f), num/g,
			fmt.Sprintf("O produto dos numeradores é %d e o dos denominadores é %d. Dividir ambos por %d dá %d/%d.", num, den, g, num/g, den/g), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d vezes %d/%d vezes %d/%d e simplifique. Qual é o denominador?", a, b, c, d, e, f), den/g,
			fmt.Sprintf("O produto sem simplificar é %d/%d, que se reduz ao denominador %d.", num, den, den/g), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	default:
		code := 0
		if num*2 < den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("O produto %d/%d vezes %d/%d vezes %d/%d é menor que 1/2? Digite 1 para sim e 0 para não.", a, b, c, d, e, f), code,
			fmt.Sprintf("O produto é %d/%d, que %s 1/2.", num, den, map[bool]string{true: "é menor que", false: "não é menor que"}[num*2 < den]), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	}
}

func w10MultMixedImproper(kp int) generator.Problem {
	b := w10R(2, 9)
	a := w10R(1, b-1)
	w := w10R(1, 6)
	c := w10R(1, 8)
	d := w10R(2, 9)
	improper := w*b + a
	num := improper * c
	den := b * d
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Antes de multiplicar %d %d/%d por %d/%d, escreva o número misto como fração imprópria. Qual é o numerador dela?", w, a, b, c, d), improper,
			fmt.Sprintf("%d vezes %d é %d, e somar %d dá %d.", w, b, w*b, a, improper), "w", w, "a", a, "b", b, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d %d/%d por %d/%d sobre o denominador %d. Qual é o numerador sem simplificar?", w, a, b, c, d, den), num,
			fmt.Sprintf("O numerador impróprio é %d, e multiplicar por %d dá %d.", improper, c, num), "w", w, "a", a, "b", b, "c", c, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira de %d %d/%d vezes %d/%d?", w, a, b, c, d), num/den,
			fmt.Sprintf("O produto é %d/%d, que contém %d unidades inteiras de tamanho %d.", num, den, num/den, den), "w", w, "a", a, "b", b, "c", c, "d", d)
	}
}

func w10MultDecimal(kp int) generator.Problem {
	b := []int{2, 4, 5, 10, 20, 25, 50}[w10R(0, 6)]
	a := w10R(1, b-1)
	dec := w10R(1, 99)
	num := a * dec
	den := b * 100
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d por 0.%02d e simplifique. Qual é o numerador?", a, b, dec), num/g,
			fmt.Sprintf("O produto é %d/%d, e dividir ambos os termos por %d dá numerador %d.", num, den, g, num/g), "a", a, "b", b, "dec", dec)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Multiplique %d/%d por 0.%02d e simplifique. Qual é o denominador?", a, b, dec), den/g,
			fmt.Sprintf("O produto sem simplificar é %d/%d, que se reduz ao denominador %d.", num, den, den/g), "a", a, "b", b, "dec", dec)
	default:
		code := 0
		if num*2 > den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d vezes 0.%02d é maior que 1/2? Digite 1 para sim e 0 para não.", a, b, dec), code,
			fmt.Sprintf("O produto é %d/%d, que %s 1/2.", num, den, map[bool]string{true: "é maior que", false: "não é maior que"}[num*2 > den]), "a", a, "b", b, "dec", dec)
	}
}

func w10MultPredict(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(1, 9)
	d := w10R(2, 9)
	for c == d {
		c = w10R(1, 9)
	}
	switch kp {
	case 1:
		code := 0
		if c > d {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("Sem fazer a conta, %d/%d vezes %d/%d é maior que %d/%d? Digite 1 para sim e 0 para não.", a, b, c, d, a, b), code,
			fmt.Sprintf("O segundo fator %s 1, logo o produto %s o primeiro fator.", map[bool]string{true: "é maior que", false: "é menor que"}[c > d], map[bool]string{true: "é maior que", false: "é menor que"}[c > d]), "a", a, "b", b, "c", c, "d", d)
	case 2:
		code := 0
		if a*c > b*d {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d vezes %d/%d é maior que 1? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("O produto é %d/%d, que %s 1.", a*c, b*d, map[bool]string{true: "é maior que", false: "não é maior que"}[a*c > b*d]), "a", a, "b", b, "c", c, "d", d)
	default:
		code := 0
		if a*c > b*d {
			code = 2
		} else if a*c == b*d {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("Classifique o produto %d/%d vezes %d/%d: digite 0 se for menor que 1, 1 se for igual a 1 e 2 se for maior que 1.", a, b, c, d), code,
			fmt.Sprintf("Compare %d com %d: o produto tem código %d.", a*c, b*d, code), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10DivReciprocal(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(1, 9)
	d := w10R(2, 9)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Para dividir %d/%d por %d/%d, inverta a segunda fração. Qual é o numerador do produto resultante?", a, b, c, d), a*d,
			fmt.Sprintf("Invertendo obtemos %d/%d, e o numerador é %d vezes %d, que dá %d.", d, c, a, d, a*d), "a", a, "b", b, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Após inverter %d/%d, qual é o denominador de %d/%d vezes %d/%d?", c, d, a, b, d, c), b*c,
			fmt.Sprintf("Multiplicar os denominadores dá %d vezes %d, que é %d.", b, c, b*c), "a", a, "b", b, "c", c, "d", d)
	default:
		num, den := a*d, b*c
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira de %d/%d dividido por %d/%d?", a, b, c, d), num/den,
			fmt.Sprintf("O quociente é %d/%d, que contém %d unidades inteiras.", num, den, num/den), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10EstimateQuotient(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(1, 9)
	d := w10R(2, 9)
	num, den := a*d, b*c
	switch kp {
	case 1:
		q := (num + den/2) / den
		return w10Problem(kp, fmt.Sprintf("Estime %d/%d dividido por %d/%d como um número inteiro.", a, b, c, d), q,
			fmt.Sprintf("O quociente é %d/%d, cujo número inteiro mais próximo é %d.", num, den, q), "a", a, "b", b, "c", c, "d", d)
	case 2:
		code := 0
		if num > den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d dividido por %d/%d é maior que 1? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("O quociente é %d/%d, que %s 1.", num, den, map[bool]string{true: "é maior que", false: "não é maior que"}[num > den]), "a", a, "b", b, "c", c, "d", d)
	default:
		code := 0
		if num*2 > den {
			code = 2
		} else if num*2 == den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("O quociente %d/%d dividido por %d/%d está mais perto de 0, 1/2 ou 1? Digite 0, 1 ou 2.", a, b, c, d), code,
			fmt.Sprintf("O quociente %d/%d está mais perto da referência de código %d.", num, den, code), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10ComplexSimplify(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(1, 9)
	d := w10R(2, 9)
	num, den := a*d, b*c
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Simplifique a fração complexa (%d/%d)/(%d/%d). Qual é o numerador?", a, b, c, d), num/g,
			fmt.Sprintf("Reescreva como %d/%d vezes %d/%d, obtendo %d/%d, que se reduz ao numerador %d.", a, b, d, c, num, den, num/g), "a", a, "b", b, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Simplifique a fração complexa (%d/%d)/(%d/%d). Qual é o denominador?", a, b, c, d), den/g,
			fmt.Sprintf("O quociente %d/%d se reduz ao denominador %d.", num, den, den/g), "a", a, "b", b, "c", c, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira de (%d/%d)/(%d/%d)?", a, b, c, d), num/den,
			fmt.Sprintf("O quociente é %d/%d, que contém %d unidades inteiras.", num, den, num/den), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10DivUnit(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(2, 9)
	num, den := a*c, b
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Divida %d/%d por 1/%d e simplifique. Qual é o numerador?", a, b, c), num/g,
			fmt.Sprintf("Multiplicar pelo inverso %d dá %d/%d, que se reduz ao numerador %d.", c, num, den, num/g), "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Divida %d/%d por 1/%d e simplifique. Qual é o denominador?", a, b, c), den/g,
			fmt.Sprintf("O quociente %d/%d se reduz ao denominador %d.", num, den, den/g), "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Quantas partes de 1/%d cabem em %d/%d? Dê a contagem sobre o denominador %d.", c, a, b, b), num,
			fmt.Sprintf("Dividir por 1/%d multiplica por %d, logo o numerador é %d vezes %d, que dá %d sobre %d.", c, c, a, c, num, b), "a", a, "b", b, "c", c)
	}
}

func w10DivMeasurement(kp int) generator.Problem {
	b := w10R(2, 9)
	a := w10R(1, b-1)
	w := w10R(1, 5)
	c := w10R(2, 6)
	total := w*b + a
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Quantos pedaços de 1/%d cabem em %d %d/%d? Digite a quantidade.", c, w, a, b), total*c/b,
			fmt.Sprintf("O número misto é %d/%d, e dividir por 1/%d multiplica por %d, resultando em %d pedaços.", total, b, c, c, total*c/b), "w", w, "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Quantos pedaços de 2/%d cabem em %d %d/%d? Digite a quantidade.", c, w, a, b), total*c/(2*b),
			fmt.Sprintf("Dividir %d/%d por 2/%d multiplica por %d/2, resultando em %d pedaços.", total, b, c, c, total*c/(2*b)), "w", w, "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Ao encaixar o máximo possível de pedaços de 1/%d em %d %d/%d, quantos pedaços cabem?", c, w, a, b), total*c/b,
			fmt.Sprintf("O numerador total sobre %d é %d, portanto cabem %d pedaços de tamanho 1/%d.", b, total, total*c/b, c), "w", w, "a", a, "b", b, "c", c)
	}
}

func w10DivPartitive(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(2, 9)
	num, den := a, b*c
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Reparta %d/%d igualmente entre %d pessoas e simplifique. Qual é o numerador de uma parte?", a, b, c), num/g,
			fmt.Sprintf("Cada parte é %d/(%d vezes %d), ou seja, %d/%d, que se reduz ao numerador %d.", a, b, c, num, den, num/g), "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Reparta %d/%d igualmente entre %d pessoas e simplifique. Qual é o denominador de uma parte?", a, b, c), den/g,
			fmt.Sprintf("Uma parte é %d/%d, que se reduz ao denominador %d.", num, den, den/g), "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Reparta %d/%d igualmente entre %d pessoas usando o denominador sem simplificar. Qual é o denominador de uma parte?", a, b, c), b*c,
			fmt.Sprintf("Dividir por %d multiplica o denominador: %d vezes %d dá %d.", c, b, c, b*c), "a", a, "b", b, "c", c)
	}
}

func w10DivThree(kp int) generator.Problem {
	a := w10R(1, 8)
	b := w10R(2, 9)
	c := w10R(1, 8)
	d := w10R(2, 9)
	e := w10R(1, 8)
	f := w10R(2, 9)
	num, den := a*d*f, b*c*e
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d dividido por %d/%d dividido por %d/%d e simplifique. Qual é o numerador?", a, b, c, d, e, f), num/g,
			fmt.Sprintf("Inverta os dois divisores e multiplique: o numerador é %d vezes %d vezes %d, que dá %d.", a, d, f, num), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d dividido por %d/%d dividido por %d/%d e simplifique. Qual é o denominador?", a, b, c, d, e, f), den/g,
			fmt.Sprintf("O denominador sem simplificar é %d vezes %d vezes %d, que é %d, e se reduz a %d.", b, c, e, den, den/g), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	default:
		code := 0
		if num > den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d dividido por %d/%d dividido por %d/%d é maior que 1? Digite 1 para sim e 0 para não.", a, b, c, d, e, f), code,
			fmt.Sprintf("O quociente é %d/%d, que %s 1.", num, den, map[bool]string{true: "é maior que", false: "não é maior que"}[num > den]), "a", a, "b", b, "c", c, "d", d, "e", e, "f", f)
	}
}

func w10DivZero(kp int) generator.Problem {
	switch kp {
	case 1:
		zeros := 1 + w10R(0, 2)
		parts := make([]string, 0, 3)
		for i := 0; i < 3; i++ {
			if i < zeros {
				parts = append(parts, fmt.Sprintf("x%d/0", i+1))
			} else {
				parts = append(parts, fmt.Sprintf("x%d/%d", i+1, w10R(2, 9)))
			}
		}
		return w10Problem(kp, fmt.Sprintf("Quantas destas expressões são indefinidas: %s?", strings.Join(parts, ", ")), zeros,
			fmt.Sprintf("Cada expressão com denominador zero é indefinida, e %d das três se enquadram.", zeros), "zeros", zeros)
	case 2:
		b := w10R(2, 12)
		return w10Problem(kp, fmt.Sprintf("Para qual valor de x a expressão 5/(x-%d) é indefinida?", b), b,
			fmt.Sprintf("O denominador é zero quando x é igual a %d.", b), "b", b)
	default:
		b := w10R(2, 9)
		return w10Problem(kp, fmt.Sprintf("Calcule 0 dividido por %d/%d. Digite o resultado.", b, w10R(2, 9)), 0,
			fmt.Sprintf("Zero dividido por qualquer fração não nula é zero."), "b", b)
	}
}

func w10MixedCompare(kp int) generator.Problem {
	w1 := w10R(1, 8)
	w2 := w10R(1, 8)
	b := w10R(2, 9)
	d := w10R(2, 9)
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	for w1 == w2 && a*d == c*b {
		w2 = w10R(1, 8)
	}
	switch kp {
	case 1:
		code := 1
		if w2 > w1 {
			code = 2
		}
		return w10Problem(kp, fmt.Sprintf("Compare %d %d/%d e %d %d/%d pela parte inteira primeiro. Qual parte inteira é maior? Digite 1 ou 2.", w1, a, b, w2, c, d), code,
			fmt.Sprintf("As partes inteiras são %d e %d, portanto a posição %d é maior.", w1, w2, code), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	case 2:
		left := (w1*b + a) * d
		right := (w2*d + c) * b
		code := 1
		if right > left {
			code = 2
		}
		return w10Problem(kp, fmt.Sprintf("Qual é maior, %d %d/%d ou %d %d/%d? Digite 1 ou 2.", w1, a, b, w2, c, d), code,
			fmt.Sprintf("A multiplicação cruzada dá %d contra %d, portanto a posição %d é maior.", left, right, code), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	default:
		diff := w1 - w2
		if diff < 0 {
			diff = -diff
		}
		return w10Problem(kp, fmt.Sprintf("Quantas unidades inteiras separam %d %d/%d e %d %d/%d?", w1, a, b, w2, c, d), diff,
			fmt.Sprintf("Subtraia as partes inteiras: a distância é de %d unidades inteiras.", diff), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	}
}

func w10MixedNegative(kp int) generator.Problem {
	b := w10R(2, 9)
	a := w10R(1, b-1)
	w := w10R(1, 6)
	improper := w*b + a
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Escreva -(%d %d/%d) como uma fração imprópria negativa sobre %d. Qual é o módulo do numerador?", w, a, b, b), improper,
			fmt.Sprintf("O número misto positivo tem numerador %d, logo a forma negativa tem módulo %d.", improper, improper), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Escreva -(%d %d/%d) como uma fração imprópria sobre %d. Qual é o numerador com sinal?", w, a, b, b), -improper,
			fmt.Sprintf("O número misto é %d/%d, portanto o negativo é -%d/%d.", improper, b, improper, b), "w", w, "a", a, "b", b)
	default:
		return w10Problem(kp, fmt.Sprintf("Quantas unidades inteiras há em -(%d %d/%d) quando escrito como número misto?", w, a, b), w,
			fmt.Sprintf("O módulo é %d e %d/%d, logo o número misto negativo tem parte inteira -%d.", w, a, b, w), "w", w, "a", a, "b", b)
	}
}

func w10MixedBorrowTwice(kp int) generator.Problem {
	b := w10R(3, 9)
	a := w10R(1, b-2)
	d := w10R(a+2, a+b)
	c := w10R(a+1, d-1)
	w2 := w10R(1, 5)
	w1 := w2 + w10R(1, 3)
	whole := w1 - w2 - 1
	num := a + b - c
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Após pedir um inteiro emprestado, qual é a parte inteira de %d %d/%d - %d %d/%d?", w1, a, b, w2, c, d), whole,
			fmt.Sprintf("O empréstimo transforma a parte fracionária em %d/%d, e a parte inteira passa a ser %d menos %d menos 1, que é %d.", a+b, b, w1, w2, whole), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é o numerador da parte fracionária de %d %d/%d - %d %d/%d sobre o denominador %d?", w1, a, b, w2, c, d, b), num,
			fmt.Sprintf("O numerador após o empréstimo é %d, e subtrair %d dá %d.", a+b, c, num), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Se %d %d/%d e %d %d/%d fossem escritos sobre o denominador comum %d, qual seria a diferença dos numeradores?", w1, a, b, w2, c, d, b), (w1-w2)*b+num,
			fmt.Sprintf("A diferença é %d unidades inteiras e %d/%d, resultando no numerador %d sobre %d.", whole, num, b, (w1-w2)*b+num, b), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	}
}

func w10MixedDivWhole(kp int) generator.Problem {
	b := w10R(2, 9)
	a := w10R(1, b-1)
	w := w10R(1, 6)
	c := w10R(2, 6)
	improper := w*b + a
	num, den := improper, b*c
	g := mathutil.GCD(num, den)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Divida %d %d/%d por %d e simplifique. Qual é o numerador?", w, a, b, c), num/g,
			fmt.Sprintf("O número misto é %d/%d, logo o quociente é %d/%d, que se reduz ao numerador %d.", improper, b, num, den, num/g), "w", w, "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Divida %d %d/%d por %d e simplifique. Qual é o denominador?", w, a, b, c), den/g,
			fmt.Sprintf("O quociente %d/%d se reduz ao denominador %d.", num, den, den/g), "w", w, "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira de %d %d/%d dividido por %d?", w, a, b, c), num/den,
			fmt.Sprintf("O quociente é %d/%d, que contém %d unidades inteiras.", num, den, num/den), "w", w, "a", a, "b", b, "c", c)
	}
}

func w10MixedEstimate(kp int) generator.Problem {
	w1 := w10R(1, 8)
	w2 := w10R(1, 8)
	b := w10R(2, 6)
	d := w10R(2, 6)
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	sum := float64(w1+w2) + float64(a)/float64(b) + float64(c)/float64(d)
	diff := float64(w1-w2) + float64(a)/float64(b) - float64(c)/float64(d)
	if diff < 0 {
		diff = -diff
	}
	round := func(v float64) int { return int(v + 0.5) }
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Estime %d %d/%d + %d %d/%d como um número inteiro.", w1, a, b, w2, c, d), round(sum),
			fmt.Sprintf("A soma é cerca de %.2f, que arredonda para %d.", sum, round(sum)), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Estime a diferença absoluta entre %d %d/%d e %d %d/%d como um número inteiro.", w1, a, b, w2, c, d), round(diff),
			fmt.Sprintf("A diferença é cerca de %.2f, que arredonda para %d.", diff, round(diff)), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	default:
		code := 0
		if sum > float64(w1+w2+1) {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d %d/%d + %d %d/%d é maior que %d? Digite 1 para sim e 0 para não.", w1, a, b, w2, c, d, w1+w2+1), code,
			fmt.Sprintf("A soma é cerca de %.2f, que %s %d.", sum, map[bool]string{true: "é maior que", false: "não é maior que"}[code == 1], w1+w2+1), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	}
}

func w10MixedPercent(kp int) generator.Problem {
	b := []int{2, 4, 5, 10, 20, 25, 50}[w10R(0, 6)]
	a := w10R(1, b-1)
	w := w10R(1, 6)
	improper := w*b + a
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Escreva %d %d/%d como porcentagem.", w, a, b), improper*100/b,
			fmt.Sprintf("O número misto é %d/%d, e multiplicar por 100 dá %d por cento.", improper, b, improper*100/b), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("A quantos por cento equivale a parte fracionária %d/%d?", a, b), a*100/b,
			fmt.Sprintf("A fração %d/%d é %d/100, o que dá %d por cento.", a, b, a*100/b, a*100/b), "a", a, "b", b)
	default:
		return w10Problem(kp, fmt.Sprintf("Escreva %d %d/%d como fração sobre 100. Qual é o numerador?", w, a, b), improper*100/b,
			fmt.Sprintf("A porcentagem é %d, logo o numerador sobre 100 é %d.", improper*100/b, improper*100/b), "w", w, "a", a, "b", b)
	}
}

func w10MixedWordCompare(kp int) generator.Problem {
	w1 := w10R(1, 6)
	w2 := w10R(1, 6)
	b := w10R(2, 8)
	d := w10R(2, 8)
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	for w1 == w2 && a*d == c*b {
		w2 = w10R(1, 6)
	}
	code := 1
	if float64(w2)+float64(c)/float64(d) > float64(w1)+float64(a)/float64(b) {
		code = 2
	}
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Um corredor completa %d %d/%d voltas e um segundo completa %d %d/%d. Quem percorre mais? Digite 1 ou 2.", w1, a, b, w2, c, d), code,
			fmt.Sprintf("Comparando os números mistos, a posição %d é maior.", code), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Duas jarras comportam %d %d/%d litros e %d %d/%d litros. Qual jarra comporta mais? Digite 1 ou 2.", w1, a, b, w2, c, d), code,
			fmt.Sprintf("A multiplicação cruzada das formas fracionárias mostra que a posição %d é maior.", code), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	default:
		diff := w1 - w2
		if diff < 0 {
			diff = -diff
		}
		return w10Problem(kp, fmt.Sprintf("Dois trilheiros caminham %d %d/%d km e %d %d/%d km. Quantos quilômetros inteiros os separam?", w1, a, b, w2, c, d), diff,
			fmt.Sprintf("As partes inteiras diferem em %d, logo as distâncias ficam a %d quilômetros inteiros uma da outra.", diff, diff), "w1", w1, "a", a, "b", b, "w2", w2, "c", c, "d", d)
	}
}
