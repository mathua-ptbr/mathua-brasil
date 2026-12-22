package fractions

// Wave 10 addition and subtraction generators. Answers are numerators,
// denominators, whole parts or yes/no codes so every result is an integer.

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func w10AddWhole(kp int) generator.Problem {
	w := w10R(1, 9)
	b := w10R(2, 9)
	a := w10R(1, b-1)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Escreva %d + %d/%d como fração imprópria sobre %d. Qual é o numerador?", w, a, b, b), w*b+a,
			fmt.Sprintf("Converta o número inteiro para %d/%d e depois some o numerador: %d mais %d dá %d.", w*b, b, w*b, a, w*b+a), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira de %d + %d/%d?", w, a, b), w,
			fmt.Sprintf("A parte fracionária é menor que um inteiro, portanto a parte inteira continua %d.", w), "w", w, "a", a, "b", b)
	default:
		n := w*b + 2*b + a
		return w10Problem(kp, fmt.Sprintf("Escreva %d + %d/%d, onde a fração é imprópria, como uma fração imprópria sobre %d. Qual é o numerador?", w, 2*b+a, b, b), n,
			fmt.Sprintf("A parte fracionária é %d/%d, que equivale a 2 e %d/%d, logo o numerador total sobre %d é %d.", 2*b+a, b, a, b, b, n), "w", w, "b", b, "a", a)
	}
}

func w10EstimateSum(kp int) generator.Problem {
	b := []int{2, 3, 4, 6}[w10R(0, 3)]
	d := []int{2, 3, 4, 6}[w10R(0, 3)]
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	num := a*d + c*b
	den := b * d
	switch kp {
	case 1:
		q := (num + den/2) / den
		return w10Problem(kp, fmt.Sprintf("Estime %d/%d + %d/%d arredondando para o número inteiro mais próximo.", a, b, c, d), q,
			fmt.Sprintf("A soma exata é %d/%d, que está mais próxima de %d.", num, den, q), "a", a, "b", b, "c", c, "d", d)
	case 2:
		code := 0
		if num > den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d + %d/%d é maior que 1? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("A soma é %d/%d, que %s 1.", num, den, map[bool]string{true: "é maior que", false: "não é maior que"}[num > den]), "a", a, "b", b, "c", c, "d", d)
	default:
		b = w10R(4, 9)
		d = w10R(4, 9)
		a = w10R(1, b-1)
		c = w10R(1, d-1)
		num = a*d + c*b
		den = b * d
		q := (num + den/2) / den
		return w10Problem(kp, fmt.Sprintf("Estime %d/%d + %d/%d arredondando para o número inteiro mais próximo.", a, b, c, d), q,
			fmt.Sprintf("A soma exata é %d/%d, e o número inteiro mais próximo dela é %d.", num, den, q), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10AddRegroup(kp int) generator.Problem {
	b := w10R(3, 9)
	a := w10R(2, b-1)
	c := w10R(b-a+1, b-1)
	carry := (a + c) / b
	rem := (a + c) % b
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("%d/%d + %d/%d dá uma soma imprópria. Qual é o transporte inteiro?", a, b, c, b), carry,
			fmt.Sprintf("Os numeradores somam %d, o que contém %d inteiros de %d partes.", a+c, carry, b), "a", a, "b", b, "c", c)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Após reagrupar %d/%d + %d/%d, qual é o numerador da parte fracionária sobre %d?", a, b, c, b, b), rem,
			fmt.Sprintf("Os numeradores somam %d. Reagrupar %d unidades inteiras deixa %d sobre %d.", a+c, carry, rem, b), "a", a, "b", b, "c", c)
	default:
		return w10Problem(kp, fmt.Sprintf("Escreva %d/%d + %d/%d como uma única fração imprópria sobre %d. Qual é o numerador?", a, b, c, b, b), a+c,
			fmt.Sprintf("Com um denominador comum, some os numeradores: %d mais %d dá %d.", a, c, a+c), "a", a, "b", b, "c", c)
	}
}

func w10AddUnit(kp int) generator.Problem {
	a := w10R(2, 8)
	b := a * w10R(2, 6)
	num := b/a + 1
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Some 1/%d + 1/%d sobre o denominador comum %d. Qual é o numerador?", a, b, b), num,
			fmt.Sprintf("A primeira fração fica %d/%d, e somar 1 dá %d.", b/a, b, num), "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é o menor denominador comum de 1/%d e 1/%d?", a, b), b,
			fmt.Sprintf("Como %d é múltiplo de %d, o menor denominador comum é %d.", b, a, b), "a", a, "b", b)
	default:
		n := w10R(2, 9)
		return w10Problem(kp, fmt.Sprintf("Quantas cópias da fração unitária 1/%d formam um inteiro?", n), n,
			fmt.Sprintf("Um inteiro se divide em %d partes iguais de tamanho 1/%d.", n, n), "n", n)
	}
}

func w10MissingAddend(kp int) generator.Problem {
	switch kp {
	case 1:
		b := w10R(2, 9)
		a := w10R(1, b-1)
		c := w10R(a+1, b)
		return w10Problem(kp, fmt.Sprintf("Encontre o numerador desconhecido: %d/%d + x/%d = %d/%d.", a, b, b, c, b), c-a,
			fmt.Sprintf("Os denominadores são iguais, então subtraia o numerador conhecido: %d menos %d dá %d.", c, a, c-a), "a", a, "b", b, "c", c)
	case 2:
		b := w10R(2, 7)
		d := b + w10R(1, 4)
		a := w10R(1, b-1)
		c := w10R(1, d-1)
		num := c*b - a*d
		for num <= 0 {
			c = w10R(1, d-1)
			num = c*b - a*d
		}
		return w10Problem(kp, fmt.Sprintf("Resolva %d/%d + x = %d/%d. Qual é o numerador de x sobre o denominador comum %d?", a, b, c, d, b*d), num,
			fmt.Sprintf("Converta as duas frações para o denominador %d e subtraia: %d menos %d dá %d.", b*d, c*b, a*d, num), "a", a, "b", b, "c", c, "d", d)
	default:
		b := w10R(2, 9)
		a := w10R(1, b-1)
		w := w10R(2, 6)
		c := a + w*b
		return w10Problem(kp, fmt.Sprintf("Encontre o número inteiro: w + %d/%d = %d/%d.", a, b, c, b), w,
			fmt.Sprintf("Subtraia o numerador da fração: %d menos %d dá %d, que corresponde a %d inteiros de tamanho %d.", c, a, c-a, w, b), "a", a, "b", b, "c", c, "w", w)
	}
}

func w10AddAssociative(kp int) generator.Problem {
	b := w10R(3, 9)
	a := w10R(1, b-1)
	c := w10R(1, b-1)
	e := w10R(1, b-1)
	total := a + c + e
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Some %d/%d + %d/%d + %d/%d. Qual é o numerador sobre %d?", a, b, c, b, e, b, b), total,
			fmt.Sprintf("Os denominadores são iguais, então some os numeradores em qualquer ordem: %d + %d + %d dá %d.", a, c, e, total), "a", a, "b", b, "c", c, "e", e)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d + %d/%d + %d/%d. Qual é a parte inteira?", a, b, c, b, e, b), total/b,
			fmt.Sprintf("Os numeradores somam %d, o que contém %d unidades inteiras de tamanho %d.", total, total/b, b), "a", a, "b", b, "c", c, "e", e)
	default:
		return w10Problem(kp, fmt.Sprintf("Agrupe os dois primeiros termos de %d/%d + %d/%d + %d/%d. Qual é o numerador dessa primeira soma sobre %d?", a, b, c, b, e, b, b), a+c,
			fmt.Sprintf("O agrupamento não altera o valor, e o primeiro par soma %d/%d.", a+c, b), "a", a, "b", b, "c", c, "e", e)
	}
}

func w10AddSameNumerator(kp int) generator.Problem {
	a := w10R(1, 8)
	b := w10R(2, 9)
	d := w10R(2, 9)
	for d == b {
		d = w10R(2, 9)
	}
	l := lcm(b, d)
	num := a * (l/b + l/d)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Some %d/%d + %d/%d. Qual é o numerador sobre o denominador comum %d?", a, b, a, d, l), num,
			fmt.Sprintf("O numerador comum %d é multiplicado por %d e por %d, resultando em %d sobre %d.", a, l/b, l/d, num, l), "a", a, "b", b, "d", d, "l", l)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é o menor denominador comum de %d/%d e %d/%d?", a, b, a, d), l,
			fmt.Sprintf("O mínimo múltiplo comum de %d e %d é %d.", b, d, l), "a", a, "b", b, "d", d)
	default:
		code := 0
		if num > l {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d + %d/%d é maior que 1? Digite 1 para sim e 0 para não.", a, b, a, d), code,
			fmt.Sprintf("A soma é %d/%d, que %s 1.", num, l, map[bool]string{true: "é maior que", false: "não é maior que"}[num > l]), "a", a, "b", b, "d", d)
	}
}

func w10AddDecimal(kp int) generator.Problem {
	b := []int{2, 4, 5, 10, 20, 25, 50}[w10R(0, 6)]
	a := w10R(1, b-1)
	fracHundred := a * 100 / b
	dec := w10R(1, 99)
	sum := fracHundred + dec
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Some %d/%d + 0.%02d. Dê o numerador sobre 100.", a, b, dec), sum,
			fmt.Sprintf("A fração é %d/100, e somar 0.%02d dá %d/100.", fracHundred, dec, sum), "a", a, "b", b, "dec", dec)
	case 2:
		g := mathutil.GCD(sum, 100)
		return w10Problem(kp, fmt.Sprintf("Some %d/%d + 0.%02d e simplifique. Qual é o numerador?", a, b, dec), sum/g,
			fmt.Sprintf("A soma é %d/100, e dividir ambos os termos por %d deixa %d/%d.", sum, g, sum/g, 100/g), "a", a, "b", b, "dec", dec)
	default:
		code := 0
		if sum > 100 {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d + 0.%02d é maior que 1? Digite 1 para sim e 0 para não.", a, b, dec), code,
			fmt.Sprintf("A soma é %d/100, que %s 1.", sum, map[bool]string{true: "é maior que", false: "não é maior que"}[sum > 100]), "a", a, "b", b, "dec", dec)
	}
}

func w10MissingMinuend(kp int) generator.Problem {
	switch kp {
	case 1:
		b := w10R(2, 9)
		a := w10R(1, b-1)
		c := w10R(1, b-1)
		return w10Problem(kp, fmt.Sprintf("Resolva x - %d/%d = %d/%d. Qual é o numerador de x sobre %d?", a, b, c, b, b), a+c,
			fmt.Sprintf("Some o subtraendo e a diferença: %d mais %d dá %d.", a, c, a+c), "a", a, "b", b, "c", c)
	case 2:
		b := w10R(2, 8)
		d := w10R(2, 8)
		a := w10R(1, b-1)
		c := w10R(1, d-1)
		return w10Problem(kp, fmt.Sprintf("Resolva x - %d/%d = %d/%d. Qual é o numerador de x sobre %d?", a, b, c, d, b*d), a*d+c*b,
			fmt.Sprintf("Converta as duas frações para o denominador %d e some: %d mais %d dá %d.", b*d, a*d, c*b, a*d+c*b), "a", a, "b", b, "c", c, "d", d)
	default:
		b := w10R(2, 9)
		a := w10R(1, b-1)
		w := w10R(1, 6)
		return w10Problem(kp, fmt.Sprintf("Resolva x - %d/%d = %d. Qual é o numerador de x sobre %d?", a, b, w, b), w*b+a,
			fmt.Sprintf("Some o número inteiro e a fração: %d inteiros equivalem a %d/%d, e somar %d dá %d.", w, w*b, b, a, w*b+a), "a", a, "b", b, "w", w)
	}
}

func w10MissingSubtrahend(kp int) generator.Problem {
	switch kp {
	case 1:
		b := w10R(3, 9)
		a := w10R(2, b-1)
		c := w10R(1, a-1)
		return w10Problem(kp, fmt.Sprintf("Resolva %d/%d - x = %d/%d. Qual é o numerador de x sobre %d?", a, b, c, b, b), a-c,
			fmt.Sprintf("Os denominadores são iguais, então subtraia o numerador da diferença: %d menos %d dá %d.", a, c, a-c), "a", a, "b", b, "c", c)
	case 2:
		b := w10R(2, 7)
		d := b + w10R(1, 4)
		a := w10R(2, b-1)
		c := w10R(1, d-1)
		num := a*d - c*b
		for num <= 0 {
			c = w10R(1, d-1)
			num = a*d - c*b
		}
		return w10Problem(kp, fmt.Sprintf("Resolva %d/%d - x = %d/%d. Qual é o numerador de x sobre %d?", a, b, c, d, b*d), num,
			fmt.Sprintf("O denominador comum %d resulta em %d menos %d, que é %d.", b*d, a*d, c*b, num), "a", a, "b", b, "c", c, "d", d)
	default:
		b := w10R(2, 9)
		a := w10R(2, b-1)
		w := w10R(1, 4)
		num := a - w*b
		for num <= 0 {
			w = w10R(0, 3)
			num = a - w*b
		}
		return w10Problem(kp, fmt.Sprintf("Resolva %d/%d - x = %d. Qual é o numerador de x sobre %d?", a, b, w, b), num,
			fmt.Sprintf("Escreva %d como %d/%d e depois subtraia os numeradores: %d menos %d dá %d.", w, w*b, b, a, w*b, num), "a", a, "b", b, "w", w)
	}
}

func w10EstimateDiff(kp int) generator.Problem {
	b := []int{2, 3, 4, 6}[w10R(0, 3)]
	d := []int{2, 3, 4, 6}[w10R(0, 3)]
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	num := a*d - c*b
	if num < 0 {
		num = -num
	}
	den := b * d
	switch kp {
	case 1:
		code := 0
		if num*2 > den {
			code = 2
		} else if num*2 == den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("A diferença %d/%d - %d/%d está mais perto de 0, 1/2 ou 1? Digite 0, 1 ou 2.", a, b, c, d), code,
			fmt.Sprintf("A diferença absoluta é %d/%d, que está mais próxima da referência de código %d.", num, den, code), "a", a, "b", b, "c", c, "d", d)
	case 2:
		q := (num + den/2) / den
		return w10Problem(kp, fmt.Sprintf("Estime a diferença %d/%d - %d/%d como um número inteiro.", a, b, c, d), q,
			fmt.Sprintf("A diferença absoluta é %d/%d, que arredonda para %d.", num, den, q), "a", a, "b", b, "c", c, "d", d)
	default:
		code := 0
		if num*2 < den {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("A diferença %d/%d - %d/%d é menor que 1/2? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("A diferença absoluta é %d/%d, que %s 1/2.", num, den, map[bool]string{true: "é menor que", false: "não é menor que"}[num*2 < den]), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10SubRegroupWhole(kp int) generator.Problem {
	w := w10R(2, 9)
	b := w10R(2, 9)
	a := w10R(1, b-1)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Reescreva %d - %d/%d pedindo um inteiro emprestado. Qual é a nova parte inteira?", w, a, b), w-1,
			fmt.Sprintf("Peça um emprestado de %d e transforme em %d/%d, deixando a parte inteira igual a %d.", w, b, b, w-1), "w", w, "a", a, "b", b)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Após pedir um inteiro emprestado, qual é o numerador da parte fracionária de %d - %d/%d sobre %d?", w, a, b, b), b-a,
			fmt.Sprintf("O inteiro emprestado vira %d/%d, e subtrair %d deixa %d.", b, b, a, b-a), "w", w, "a", a, "b", b)
	default:
		return w10Problem(kp, fmt.Sprintf("Escreva %d - %d/%d como fração imprópria sobre %d. Qual é o numerador?", w, a, b, b), w*b-a,
			fmt.Sprintf("Converta %d para %d/%d e depois subtraia %d para obter %d.", w, w*b, b, a, w*b-a), "w", w, "a", a, "b", b)
	}
}

func w10SubNegative(kp int) generator.Problem {
	b := w10R(2, 7)
	d := b + w10R(1, 4)
	a := w10R(1, b-1)
	c := w10R(1, d-1)
	for a*d >= c*b {
		c = w10R(1, d-1)
	}
	num := a*d - c*b
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d - %d/%d sobre o denominador comum %d. Qual é o numerador (com sinal)?", a, b, c, d, b*d), num,
			fmt.Sprintf("Converta as duas frações: %d menos %d dá %d.", a*d, c*b, num), "a", a, "b", b, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("%d/%d - %d/%d é negativo? Digite 1 para sim e 0 para não.", a, b, c, d), 1,
			fmt.Sprintf("O numerador %d é menor que %d, portanto a diferença é negativa.", a*d, c*b), "a", a, "b", b, "c", c, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Qual é o módulo da diferença %d/%d - %d/%d como numerador sobre %d?", a, b, c, d, b*d), c*b-a*d,
			fmt.Sprintf("O numerador com sinal é %d, portanto o módulo é %d.", num, c*b-a*d), "a", a, "b", b, "c", c, "d", d)
	}
}

func w10SubThree(kp int) generator.Problem {
	b := w10R(4, 9)
	a := w10R(3, b-1)
	c := w10R(1, a-2)
	e := w10R(1, a-c-1)
	num := a - c - e
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d - %d/%d - %d/%d. Qual é o numerador sobre %d?", a, b, c, b, e, b, b), num,
			fmt.Sprintf("Os denominadores são iguais, então subtraia em ordem: %d menos %d menos %d dá %d.", a, c, e, num), "a", a, "b", b, "c", c, "e", e)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d - %d/%d - %d/%d. Qual é a parte inteira?", a, b, c, b, e, b), num/b,
			fmt.Sprintf("O numerador %d contém %d unidades inteiras de tamanho %d.", num, num/b, b), "a", a, "b", b, "c", c, "e", e)
	default:
		return w10Problem(kp, fmt.Sprintf("Após %d/%d - %d/%d - %d/%d, qual é o numerador restante sobre %d?", a, b, c, b, e, b, b), num%b,
			fmt.Sprintf("O numerador %d deixa resto %d após retirar unidades inteiras de tamanho %d.", num, num%b, b), "a", a, "b", b, "c", c, "e", e)
	}
}

func w10SubDecimal(kp int) generator.Problem {
	b := []int{2, 4, 5, 10, 20, 25, 50}[w10R(0, 6)]
	a := w10R(1, b-1)
	fracHundred := a * 100 / b
	dec := w10R(1, fracHundred-1)
	diff := fracHundred - dec
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d - 0.%02d. Dê o numerador sobre 100.", a, b, dec), diff,
			fmt.Sprintf("A fração é %d/100, e subtrair %d deixa %d.", fracHundred, dec, diff), "a", a, "b", b, "dec", dec)
	case 2:
		g := mathutil.GCD(diff, 100)
		return w10Problem(kp, fmt.Sprintf("Calcule %d/%d - 0.%02d e simplifique. Qual é o numerador?", a, b, dec), diff/g,
			fmt.Sprintf("A diferença é %d/100, e dividir ambos os termos por %d deixa %d/%d.", diff, g, diff/g, 100/g), "a", a, "b", b, "dec", dec)
	default:
		return w10Problem(kp, fmt.Sprintf("%d/%d - 0.%02d é positivo? Digite 1 para sim e 0 para não.", a, b, dec), 1,
			fmt.Sprintf("A fração é %d/100 e o decimal é %d/100, portanto a diferença é positiva.", fracHundred, dec), "a", a, "b", b, "dec", dec)
	}
}

func w10SubDistance(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	c := w10R(1, 9)
	d := w10R(2, 9)
	l := lcm(b, d)
	num := a*(l/b) - c*(l/d)
	if num < 0 {
		num = -num
	}
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Qual é o menor denominador comum de %d/%d e %d/%d?", a, b, c, d), l,
			fmt.Sprintf("O mínimo múltiplo comum de %d e %d é %d.", b, d, l), "a", a, "b", b, "c", c, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é a distância entre %d/%d e %d/%d como numerador sobre %d?", a, b, c, d, l), num,
			fmt.Sprintf("Converta ambos para o denominador %d e subtraia o menor numerador do maior: o numerador da distância é %d.", l, num), "a", a, "b", b, "c", c, "d", d)
	default:
		code := 0
		if num*2 > l {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("A distância entre %d/%d e %d/%d é maior que 1/2? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("A distância é %d/%d, que %s 1/2.", num, l, map[bool]string{true: "é maior que", false: "não é maior que"}[num*2 > l]), "a", a, "b", b, "c", c, "d", d)
	}
}
