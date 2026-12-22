package fractions

// Wave 10 concept and equivalence generators: density, whole numbers as
// fractions, proper and improper forms, equal parts, unit fractions, cross
// multiplication, lowest terms, equivalent chains, benchmarks and percent
// equivalents.

import (
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func w10Density(kp int) generator.Problem {
	d := w10R(4, 16)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Quantas frações com denominador %d estão estritamente entre 0 e 1?", d), d-1,
			fmt.Sprintf("Os numeradores de 1 a %d geram %d frações estritamente entre 0 e 1.", d-1, d-1), "d", d)
	case 2:
		n := d - 1 - d/2
		return w10Problem(kp, fmt.Sprintf("Quantas frações com denominador %d estão estritamente entre 1/2 e 1?", d), n,
			fmt.Sprintf("Os numeradores acima da metade são de %d a %d, totalizando %d frações.", d/2+1, d-1, n), "d", d)
	default:
		d = 4 * w10R(2, 6)
		n := d/2 - 1
		return w10Problem(kp, fmt.Sprintf("Quantas frações com denominador %d estão estritamente entre 1/4 e 3/4?", d), n,
			fmt.Sprintf("Os numeradores de %d a %d ficam estritamente dentro do intervalo, totalizando %d frações.", d/4+1, 3*d/4-1, n), "d", d)
	}
}

func w10WholeFraction(kp int) generator.Problem {
	w := w10R(2, 9)
	d := w10R(2, 9)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Escreva %d como fração com denominador %d. Qual é o numerador?", w, d), w*d,
			fmt.Sprintf("Multiplique o número inteiro pelo denominador: %d vezes %d dá %d.", w, d, w*d), "w", w, "d", d)
	case 2:
		n := w * d
		return w10Problem(kp, fmt.Sprintf("A fração %d/d é igual a %d. Qual é o valor de d?", n, w), d,
			fmt.Sprintf("Divida o numerador pelo número inteiro: %d dividido por %d é %d.", n, w, d), "w", w, "n", n)
	default:
		return w10Problem(kp, fmt.Sprintf("Quantas partes de 1/%d há em %d inteiros?", d, w), w*d,
			fmt.Sprintf("Cada inteiro contém %d delas, logo %d inteiros contêm %d vezes %d, que é %d.", d, w, w, d, w*d), "w", w, "d", d)
	}
}

func w10ProperImproper(kp int) generator.Problem {
	switch kp {
	case 1:
		d := w10R(2, 12)
		n := w10R(1, 2*d)
		if n == d {
			n++
		}
		code := 0
		word := "imprópria"
		if n < d {
			code = 1
			word = "própria"
		}
		return w10Problem(kp, fmt.Sprintf("Digite 1 se %d/%d é uma fração própria e 0 se for imprópria.", n, d), code,
			fmt.Sprintf("O numerador %d %s o denominador %d, portanto a fração é %s.", n, map[bool]string{true: "é menor que", false: "não é menor que"}[n < d], d, word), "n", n, "d", d)
	case 2:
		d := w10R(2, 9)
		m := w10R(1, 4)
		r := w10R(0, d-1)
		n := m*d + r
		return w10Problem(kp, fmt.Sprintf("Qual é a parte inteira da fração imprópria %d/%d?", n, d), m,
			fmt.Sprintf("%d dividido por %d dá %d com resto %d, logo a parte inteira é %d.", n, d, m, r, m), "n", n, "d", d)
	default:
		b := w10R(2, 9)
		a := w10R(1, b-1)
		w := w10R(1, 6)
		n := w*b + a
		return w10Problem(kp, fmt.Sprintf("Escreva %d %d/%d como fração imprópria. Qual é o numerador sobre %d?", w, a, b, b), n,
			fmt.Sprintf("Multiplique %d por %d para obter %d e depois some o numerador %d para obter %d.", w, b, w*b, a, n), "w", w, "a", a, "b", b)
	}
}

func w10ZeroDenominator(kp int) generator.Problem {
	switch kp {
	case 1:
		zeros := 0
		parts := make([]string, 0, 3)
		for i := 0; i < 3; i++ {
			if w10R(1, 2) == 1 {
				zeros++
				parts = append(parts, fmt.Sprintf("x%d/0", i+1))
			} else {
				parts = append(parts, fmt.Sprintf("x%d/%d", i+1, w10R(2, 9)))
			}
		}
		return w10Problem(kp, fmt.Sprintf("Quantas destas expressões são indefinidas: %s?", strings.Join(parts, ", ")), zeros,
			fmt.Sprintf("Uma fração é indefinida exatamente quando seu denominador é zero, e %d dos três denominadores são zero.", zeros), "zeros", zeros)
	case 2:
		k := w10R(2, 12)
		return w10Problem(kp, fmt.Sprintf("Para qual valor de x a expressão x/(x-%d) é indefinida?", k), k,
			fmt.Sprintf("O denominador x-%d é zero quando x é igual a %d.", k, k), "k", k)
	default:
		a := w10R(1, 12)
		b := w10R(2, 12)
		for b == a {
			b = w10R(2, 12)
		}
		return w10Problem(kp, fmt.Sprintf("Resolva (x-%d)/(x-%d) = 0. Digite o valor de x.", a, b), a,
			fmt.Sprintf("Uma fração é zero quando seu numerador é zero e seu denominador não é. O numerador zera em x = %d, onde o denominador vale %d.", a, a-b), "a", a, "b", b)
	}
}

func w10EqualParts(kp int) generator.Problem {
	switch kp {
	case 1:
		d := w10R(2, 12)
		return w10Problem(kp, fmt.Sprintf("Um inteiro é dividido em %d partes iguais. Quantas partes formam o inteiro?", d), d,
			fmt.Sprintf("Todas as %d partes iguais juntas recompõem o inteiro.", d), "d", d)
	case 2:
		d := w10R(3, 12)
		s := w10R(1, d-1)
		return w10Problem(kp, fmt.Sprintf("Uma faixa é dividida em %d partes iguais e %d estão sombreadas. Quantas partes não estão sombreadas?", d, s), d-s,
			fmt.Sprintf("O total sem sombreamento é %d menos as %d sombreadas, o que dá %d.", d, s, d-s), "d", d, "s", s)
	default:
		n := w10R(2, 9)
		w := w10R(2, 6)
		return w10Problem(kp, fmt.Sprintf("Quantos pedaços de tamanho 1/%d cabem em %d inteiros?", n, w), w*n,
			fmt.Sprintf("Cada inteiro contém %d pedaços, logo %d inteiros contêm %d vezes %d, ou seja, %d pedaços.", n, w, w, n, w*n), "n", n, "w", w)
	}
}

func w10UnitMeaning(kp int) generator.Problem {
	n := w10R(2, 9)
	k := w10R(2, 9)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Quanto é 1/%d de %d?", n, n*k), k,
			fmt.Sprintf("Dividir %d objetos em %d grupos iguais coloca %d em cada grupo.", n*k, n, k), "n", n, "total", n*k)
	case 2:
		n = w10R(3, 12)
		k = w10R(3, 12)
		return w10Problem(kp, fmt.Sprintf("Quanto é 1/%d de %d?", n, n*k), k,
			fmt.Sprintf("Uma parte de %d partes iguais de %d é %d.", n, n*k, k), "n", n, "total", n*k)
	default:
		w := w10R(2, 6)
		return w10Problem(kp, fmt.Sprintf("Quantas frações unitárias 1/%d são necessárias para formar %d inteiros?", n, w), w*n,
			fmt.Sprintf("Cada inteiro precisa de %d cópias, logo %d inteiros precisam de %d cópias.", n, w, w*n), "n", n, "w", w)
	}
}

func w10CrossCheck(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	k := w10R(2, 6)
	switch kp {
	case 1:
		equal := w10R(0, 1) == 1
		c := a * k
		d := b * k
		code := 1
		if !equal {
			d++
			code = 0
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d e %d/%d representam a mesma fração? Digite 1 para sim e 0 para não.", a, b, c, d), code,
			fmt.Sprintf("Multiplique cruzado: %d vezes %d é %d, e %d vezes %d é %d. Os produtos cruzados são %s.", a, d, a*d, c, b, c*b, map[bool]string{true: "iguais, logo as frações são equivalentes", false: "diferentes, logo as frações são diferentes"}[code == 1]), "a", a, "b", b, "c", c, "d", d)
	case 2:
		c := a * k
		d := b*k + 1
		return w10Problem(kp, fmt.Sprintf("Para %d/%d e %d/%d, qual é o produto cruzado a vezes d?", a, b, c, d), a*d,
			fmt.Sprintf("Multiplique o numerador da primeira fração pelo denominador da segunda: %d vezes %d dá %d.", a, d, a*d), "a", a, "b", b, "c", c, "d", d)
	default:
		c := a * k
		d := b * k
		return w10Problem(kp, fmt.Sprintf("Encontre d de modo que %d/%d = %d/d.", a, b, c), d,
			fmt.Sprintf("O numerador foi multiplicado por %d, então o denominador é %d vezes %d, que dá %d.", k, b, k, d), "a", a, "b", b, "c", c)
	}
}

func w10SimplifyGCF(kp int) generator.Problem {
	g := w10R(2, 9)
	p := w10R(1, 9)
	q := w10R(2, 12)
	for mathutil.GCD(p, q) != 1 || p >= q {
		p = w10R(1, 9)
		q = w10R(2, 12)
	}
	n, d := g*p, g*q
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Qual é o máximo divisor comum de %d e %d?", n, d), g,
			fmt.Sprintf("Ambos os números são múltiplos de %d, e os fatores restantes %d e %d são primos entre si, portanto o máximo divisor comum é %d.", g, p, q, g), "n", n, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Reduza %d/%d à forma irredutível. Qual é o numerador?", n, d), p,
			fmt.Sprintf("Divida ambos os termos pelo máximo divisor comum %d: %d vira %d e %d vira %d.", g, n, p, d, q), "n", n, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Reduza %d/%d à forma irredutível. Qual é o denominador?", n, d), q,
			fmt.Sprintf("Divida ambos os termos por %d: o numerador vira %d e o denominador vira %d.", g, p, q), "n", n, "d", d)
	}
}

func w10LowestTerms(kp int) generator.Problem {
	g := w10R(1, 9)
	p := w10R(1, 9)
	q := w10R(2, 12)
	for mathutil.GCD(p, q) != 1 || p >= q {
		p = w10R(1, 9)
		q = w10R(2, 12)
	}
	n, d := g*p, g*q
	switch kp {
	case 1:
		code := 0
		if g == 1 {
			code = 1
		}
		return w10Problem(kp, fmt.Sprintf("Digite 1 se %d/%d já está na forma irredutível e 0 caso contrário.", n, d), code,
			fmt.Sprintf("O máximo divisor comum de %d e %d é %d, portanto a fração %s está na forma irredutível.", n, d, g, map[bool]string{true: "já", false: "não"}[g == 1]), "n", n, "d", d)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Qual é o máximo divisor comum do numerador e do denominador de %d/%d?", n, d), g,
			fmt.Sprintf("O fator comum é %d, restando %d e %d, que não têm mais fatores em comum.", g, p, q), "n", n, "d", d)
	default:
		return w10Problem(kp, fmt.Sprintf("Escreva %d/%d na forma irredutível. Qual é o numerador?", n, d), p,
			fmt.Sprintf("Dividir numerador e denominador por %d deixa %d/%d.", g, p, q), "n", n, "d", d)
	}
}

func w10EquivChain(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	k := w10R(2, 6)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Complete o numerador: %d/%d = ?/%d.", a, b, b*k), a*k,
			fmt.Sprintf("O denominador aumentou por um fator de %d, logo o numerador aumenta pelo mesmo fator: %d vezes %d dá %d.", k, a, k, a*k), "a", a, "b", b, "k", k)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Complete o denominador: %d/%d = %d/?.", a, b, a*k), b*k,
			fmt.Sprintf("O numerador aumentou por um fator de %d, logo o denominador aumenta pelo mesmo fator: %d vezes %d dá %d.", k, b, k, b*k), "a", a, "b", b, "k", k)
	default:
		k2 := k + w10R(1, 4)
		return w10Problem(kp, fmt.Sprintf("Na sequência %d/%d = ?/%d = ?/%d, qual é o primeiro numerador que falta?", a, b, b*k, b*k2), a*k,
			fmt.Sprintf("A primeira fração equivalente multiplica ambos os termos por %d, então o numerador é %d vezes %d, que dá %d.", k, a, k, a*k), "a", a, "b", b, "k", k, "k2", k2)
	}
}

func w10MissingNumber(kp int) generator.Problem {
	a := w10R(1, 9)
	b := w10R(2, 9)
	k := w10R(2, 7)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("Encontre o numerador desconhecido: %d/%d = x/%d.", a, b, b*k), a*k,
			fmt.Sprintf("Multiplique numerador e denominador por %d: %d vezes %d dá %d.", k, a, k, a*k), "a", a, "b", b, "k", k)
	case 2:
		return w10Problem(kp, fmt.Sprintf("Encontre o denominador desconhecido: %d/%d = %d/x.", a, b, a*k), b*k,
			fmt.Sprintf("Multiplique numerador e denominador por %d: %d vezes %d dá %d.", k, b, k, b*k), "a", a, "b", b, "k", k)
	default:
		k = w10R(3, 9)
		return w10Problem(kp, fmt.Sprintf("Encontre o numerador desconhecido: %d/%d = x/%d.", a, b, b*k), a*k,
			fmt.Sprintf("O denominador é %d vezes %d, então o numerador é %d vezes %d, que dá %d.", k, b, k, a, a*k), "a", a, "b", b, "k", k)
	}
}

func w10BenchmarkChoice(kp int) generator.Problem {
	switch kp {
	case 1:
		d := w10R(4, 12)
		n := w10R(1, d-1)
		for 2*n == d {
			n = w10R(1, d-1)
		}
		code := 0
		word := "0"
		if 2*n > d {
			code = 1
			word = "1"
		}
		return w10Problem(kp, fmt.Sprintf("%d/%d está mais perto de 0 ou de 1? Digite 1 para 1 e 0 para 0.", n, d), code,
			fmt.Sprintf("O numerador %s metade do denominador, portanto a fração está mais perto de %s.", map[bool]string{true: "é maior que", false: "é menor que"}[2*n > d], word), "n", n, "d", d)
	case 2:
		d := w10R(4, 12)
		n := w10R(1, d-1)
		d0 := n
		d1 := 2*n - d
		if d1 < 0 {
			d1 = -d1
		}
		d2 := d - n
		code := 0
		if d1 <= d0 && d1 <= d2 {
			code = 1
		} else if d2 < d0 && d2 < d1 {
			code = 2
		}
		return w10Problem(kp, fmt.Sprintf("De qual referência %d/%d está mais perto? Digite 0 para 0, 1 para 1/2 e 2 para 1.", n, d), code,
			fmt.Sprintf("Compare as distâncias: até 0 é %d/%d, até 1/2 é %d/%d e até 1 é %d/%d. A menor indica a resposta.", d0, d, d1, d, d2, d), "n", n, "d", d)
	default:
		n := w10R(1, 7)
		gap := n - 4
		if gap < 0 {
			gap = -gap
		}
		return w10Problem(kp, fmt.Sprintf("Quantos oitavos separam %d/8 de 1/2?", n), gap,
			fmt.Sprintf("Metade é 4/8, e a distância de %d/8 até 4/8 é de %d oitavos.", n, gap), "n", n)
	}
}

func w10DecimalOrder(kp int) generator.Problem {
	// The three tenths must be distinct: a repeated value makes "which is
	// largest" ambiguous and "what position is 0.c" have two answers, which is
	// exactly the ambiguity report 462 described.
	a := w10R(1, 9)
	b := w10R(1, 9)
	for b == a {
		b = w10R(1, 9)
	}
	c := w10R(1, 9)
	for c == a || c == b {
		c = w10R(1, 9)
	}
	switch kp {
	case 1:
		count := 0
		for _, v := range []int{a, b, c} {
			if v < 5 {
				count++
			}
		}
		return w10Problem(kp, fmt.Sprintf("Quantas entre %d/10, %d/10 e %d/10 são menores que 0,5?", a, b, c), count,
			fmt.Sprintf("Um décimo fica abaixo de 0,5 exatamente quando seu numerador é menor que 5, e %d dos numeradores são.", count), "a", a, "b", b, "c", c)
	case 2:
		idx := 1
		if b > a {
			idx = 2
		}
		if c > []int{a, b}[idx-1] {
			idx = 3
		}
		return w10Problem(kp, fmt.Sprintf("Qual entre %d/10, %d/10 e %d/10 é maior? Digite 1, 2 ou 3.", a, b, c), idx,
			fmt.Sprintf("Compare os numeradores: o maior está na posição %d.", idx), "a", a, "b", b, "c", c)
	default:
		vals := []int{a, b, c}
		rank := 1
		for _, v := range vals {
			if v < vals[2] {
				rank++
			}
		}
		return w10Problem(kp, fmt.Sprintf("Ordene %d/10, %d/10 e 0.%d em ordem crescente. Qual é a posição de 0.%d?", a, b, c, c), rank,
			fmt.Sprintf("Em décimos, os valores são %d, %d e %d, e %d está na posição %d a partir do menor.", a, b, c, c, rank), "a", a, "b", b, "c", c)
	}
}

func w10PercentBench(kp int) generator.Problem {
	denoms := []int{2, 4, 5, 10, 20, 25, 50}
	b := denoms[w10R(0, len(denoms)-1)]
	a := w10R(1, b-1)
	switch kp {
	case 1:
		return w10Problem(kp, fmt.Sprintf("A quantos por cento equivale %d/%d?", a, b), a*100/b,
			fmt.Sprintf("Multiplique por 100: %d dividido por %d, vezes 100, dá %d por cento.", a, b, a*100/b), "a", a, "b", b)
	case 2:
		p := 5 * w10R(1, 19)
		g := mathutil.GCD(p, 100)
		return w10Problem(kp, fmt.Sprintf("Escreva %d por cento como fração na forma irredutível. Qual é o numerador?", p), p/g,
			fmt.Sprintf("%d por cento é %d/100, e dividir ambos os termos por %d deixa %d/%d.", p, p, g, p/g, 100/g), "p", p)
	default:
		return w10Problem(kp, fmt.Sprintf("Expresse %d/%d como porcentagem. Quantos por cento são?", a, b), a*100/b,
			fmt.Sprintf("Passe para centésimos: %d/%d é %d/100, o que dá %d por cento.", a, b, a*100/b, a*100/b), "a", a, "b", b)
	}
}
