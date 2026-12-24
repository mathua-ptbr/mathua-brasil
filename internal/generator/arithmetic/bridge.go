package arithmetic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// arithBridgeGen serves the concepts added by the 2026 content expansion.
// Every branch returns a number, and every knowledge point asks a different
// question rather than repeating the same shape with new digits.
type arithBridgeGen struct{ kind string }

func arithOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func arithProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func (g *arithBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := arithOrdinal(ctx)
	switch g.kind {
	case "mult_two_by_two":
		switch o {
		case 1:
			a := 12 + rand.Intn(87)
			b := 12 + rand.Intn(87)
			return arithProb(o, fmt.Sprintf("Quanto é %d vezes %d? (digite um número)", a, b), strconv.Itoa(a*b), fmt.Sprintf("Divida ambos os fatores: %d x %d = %d.", a, b, a*b))
		case 2:
			a := 12 + rand.Intn(40)
			b := 12 + rand.Intn(40)
			return arithProb(o, fmt.Sprintf("Um número vezes %d é igual a %d. Qual é o número? (digite um número)", a, a*b), strconv.Itoa(b), fmt.Sprintf("Divida o produto pelo fator conhecido: %d / %d = %d.", a*b, a, b))
		default:
			a := 12 + rand.Intn(30)
			b := 12 + rand.Intn(30)
			return arithProb(o, fmt.Sprintf("Um armazém tem %d caixas com %d itens em cada caixa. Quantos itens há no total? (digite um número)", a, b), strconv.Itoa(a*b), fmt.Sprintf("Multiplique as caixas pelos itens por caixa: %d x %d = %d.", a, b, a*b))
		}
	case "div_two_digit":
		switch o {
		case 1:
			b := 12 + rand.Intn(29)
			q := 3 + rand.Intn(10)
			return arithProb(o, fmt.Sprintf("Quanto é %d dividido por %d? (digite um número)", b*q, b), strconv.Itoa(q), fmt.Sprintf("O divisor vezes o quociente dá o dividendo: %d x %d = %d.", b, q, b*q))
		case 2:
			b := 12 + rand.Intn(29)
			q := 4 + rand.Intn(10)
			return arithProb(o, fmt.Sprintf("Um número dividido por %d é igual a %d. Qual é o número? (digite um número)", b, q), strconv.Itoa(b*q), fmt.Sprintf("Multiplique o divisor pelo quociente: %d x %d = %d.", b, q, b*q))
		default:
			b := 12 + rand.Intn(29)
			q := 3 + rand.Intn(8)
			r := 1 + rand.Intn(b-1)
			return arithProb(o, fmt.Sprintf("Qual é o resto quando %d é dividido por %d? (digite um número)", b*q+r, b), strconv.Itoa(r), fmt.Sprintf("%d = %d x %d + %d, então o resto é %d.", b*q+r, b, q, r, r))
		}
	case "divisibility":
		switch o {
		case 1:
			m := []int{2, 3, 4, 5, 6, 9, 10}[rand.Intn(7)]
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 20 + rand.Intn(280)
				if nums[i]%m == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("Quantos desses números são divisíveis por %d: %d, %d, %d e %d? (digite um número)", m, nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("Verifique cada número pela regra de divisibilidade por %d. Exatamente %d dos quatro são divisíveis.", m, count))
		case 2:
			a := 1 + rand.Intn(8)
			c := rand.Intn(10)
			d := (9 - (100*a+c)%9) % 9
			return arithProb(o, fmt.Sprintf("O número de três dígitos %d_%d é divisível por 9. Qual é o dígito que falta? (digite um número)", a, c), strconv.Itoa(d), fmt.Sprintf("A soma dos dígitos deve ser um múltiplo de 9. Com o dígito %d a soma é %d.", d, a+d+c))
		default:
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 30 + rand.Intn(270)
				if nums[i]%6 == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("Quantos desses números são divisíveis por 6: %d, %d, %d e %d? (digite um número)", nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("Um número é divisível por 6 quando é divisível por 2 e por 3 ao mesmo tempo. Exatamente %d dos quatro se qualificam.", count))
		}
	case "sub_zeros":
		switch o {
		case 1:
			a := 100 * (2 + rand.Intn(8))
			b := 11 + rand.Intn(a-20)
			return arithProb(o, fmt.Sprintf("Quanto é %d menos %d? (digite um número)", a, b), strconv.Itoa(a-b), fmt.Sprintf("Faça o empréstimo pelos zeros e depois subtraia: %d - %d = %d.", a, b, a-b))
		case 2:
			a := 100 * (2 + rand.Intn(8))
			c := 11 + rand.Intn(a-20)
			return arithProb(o, fmt.Sprintf("%d menos um número é igual a %d. Qual é o número? (digite um número)", a, c), strconv.Itoa(a-c), fmt.Sprintf("O subtraendo que falta é %d - %d = %d.", a, c, a-c))
		default:
			a := 100 * (3 + rand.Intn(7))
			b := 100 + rand.Intn(700)
			return arithProb(o, fmt.Sprintf("Uma arrecadação tem a meta de %d reais e já arrecadou %d reais. Quantos reais ainda são necessários? (digite um número)", a, b), strconv.Itoa(a-b), fmt.Sprintf("Subtraia o valor arrecadado da meta: %d - %d = %d.", a, b, a-b))
		}
	case "fact_families":
		switch o {
		case 1:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("Quanto é %d vezes %d? (digite um número)", a, b), strconv.Itoa(a*b), fmt.Sprintf("A família de fatos de %d e %d tem produto %d.", a, b, a*b))
		case 2:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("Na família de fatos com produto %d e um fator %d, qual é o outro fator? (digite um número)", a*b, a), strconv.Itoa(b), fmt.Sprintf("Divida o produto pelo fator conhecido: %d / %d = %d.", a*b, a, b))
		default:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("Usando a família de fatos de %d e %d, quanto é %d dividido por %d? (digite um número)", a, b, a*b, b), strconv.Itoa(a), fmt.Sprintf("A divisão relacionada é %d / %d = %d.", a*b, b, a))
		}
	case "place_millions":
		switch o {
		case 1:
			n := 1000000 + rand.Intn(8999999)
			places := []int{1000000, 100000, 10000, 1000, 100, 10, 1}
			names := []string{"milhões", "centenas de milhar", "dezenas de milhar", "milhares", "centenas", "dezenas", "unidades"}
			i := rand.Intn(7)
			d := (n / places[i]) % 10
			return arithProb(o, fmt.Sprintf("No número %d, qual é o valor do dígito na casa das %s? (digite um número)", n, names[i]), strconv.Itoa(d*places[i]), fmt.Sprintf("O dígito é %d e sua casa vale %d, então seu valor é %d.", d, places[i], d*places[i]))
		case 2:
			n := 1000000 + rand.Intn(8999999)
			return arithProb(o, fmt.Sprintf("Quantos milhões inteiros há em %d? (digite um número)", n), strconv.Itoa(n/1000000), fmt.Sprintf("O período dos milhões é o dígito inicial, que é %d.", n/1000000))
		default:
			n := 1000000 + rand.Intn(8999999)
			th := (n / 1000) % 1000
			return arithProb(o, fmt.Sprintf("No número %d, qual é o número de três dígitos formado pelo período dos milhares? (digite um número)", n), strconv.Itoa(th), fmt.Sprintf("Agrupe os dígitos de três em três a partir da direita; o período dos milhares é %03d.", th))
		}
	case "missing_addend":
		switch o {
		case 1:
			a := 2 + rand.Intn(48)
			b := 2 + rand.Intn(48)
			return arithProb(o, fmt.Sprintf("%d mais qual número é igual a %d? (digite um número)", a, a+b), strconv.Itoa(b), fmt.Sprintf("Subtraia a parcela conhecida do total: %d - %d = %d.", a+b, a, b))
		case 2:
			a := 100 + rand.Intn(800)
			b := 20 + rand.Intn(80)
			return arithProb(o, fmt.Sprintf("%d mais qual número é igual a %d? (digite um número)", a, a+b), strconv.Itoa(b), fmt.Sprintf("Use a operação inversa: %d - %d = %d.", a+b, a, b))
		default:
			need := 20 + rand.Intn(70)
			have := 3 + rand.Intn(need-3)
			return arithProb(o, fmt.Sprintf("Uma equipe precisa de %d pontos e já marcou %d. Quantos pontos a mais ela precisa? (digite um número)", need, have), strconv.Itoa(need-have), fmt.Sprintf("A parcela que falta é %d - %d = %d.", need, have, need-have))
		}
	case "estimate_quotient":
		switch o {
		case 1:
			b := 12 + rand.Intn(18)
			q := 4 + rand.Intn(20)
			// Keep the dividend above 100 so "nearest hundred" is meaningful
			// and the estimate is not rounded down to zero.
			a := 100 + b*q + rand.Intn(b)
			b0 := 10 * ((b + 5) / 10)
			a0 := 100 * ((a + 50) / 100)
			if b0 == 0 {
				b0 = 10
			}
			// A quotient of 500 by 30 is about 17, not 16. Truncating the
			// division made the stated estimate disagree with its own
			// explanation, which is what report 458 caught.
			est := (a0 + b0/2) / b0
			return arithProb(o, fmt.Sprintf("Estime %d dividido por %d arredondando o dividendo para a centena mais próxima e o divisor para a dezena mais próxima. Qual quociente você obtém? (digite um número)", a, b), strconv.Itoa(est), fmt.Sprintf("%d arredonda para %d e %d arredonda para %d, então a estimativa é %d dividido por %d, que é aproximadamente %d.", a, a0, b, b0, a0, b0, est))
		case 2:
			b := 11 + rand.Intn(20)
			q := 3 + rand.Intn(15)
			a := b * q
			b0 := 10 * ((b + 5) / 10)
			if b0 == 0 {
				b0 = 10
			}
			a0 := 10 * ((a + 5) / 10)
			est := (a0 + b0/2) / b0
			return arithProb(o, fmt.Sprintf("Estime %d dividido por %d arredondando ambos os números para a dezena mais próxima. Qual é o quociente estimado? (digite um número)", a, b), strconv.Itoa(est), fmt.Sprintf("O arredondamento resulta em %d e %d. O quociente deles é aproximadamente %d.", a0, b0, est))
		default:
			b := 12 + rand.Intn(20)
			q := 5 + rand.Intn(20)
			return arithProb(o, fmt.Sprintf("Qual é o quociente exato quando %d é dividido por %d? (digite um número)", b*q, b), strconv.Itoa(q), fmt.Sprintf("O produto %d x %d é %d, então o quociente é %d.", b, q, b*q, q))
		}
	case "factor_multiple":
		switch o {
		case 1:
			m := 3 + rand.Intn(9)
			n := 10 + rand.Intn(80)
			next := m * ((n + m - 1) / m)
			return arithProb(o, fmt.Sprintf("Qual é o menor múltiplo de %d que é maior ou igual a %d? (digite um número)", m, n), strconv.Itoa(next), fmt.Sprintf("Divida %d por %d e arredonde para cima, depois multiplique de volta: o próximo múltiplo é %d.", n, m, next))
		case 2:
			m := 3 + rand.Intn(8)
			lo := 10 + rand.Intn(40)
			hi := lo + 20 + rand.Intn(60)
			count := hi/m - (lo-1)/m
			return arithProb(o, fmt.Sprintf("Quantos múltiplos de %d existem entre %d e %d, inclusive? (digite um número)", m, lo, hi), strconv.Itoa(count), fmt.Sprintf("A contagem é floor(%d/%d) menos floor(%d/%d), que é %d.", hi, m, lo-1, m, count))
		default:
			a := 2 + rand.Intn(8)
			b := 3 + rand.Intn(9)
			lcm := a * b
			for d := 2; d <= a && d <= b; d++ {
				if a%d == 0 && b%d == 0 {
					lcm = a / d * b
					break
				}
			}
			return arithProb(o, fmt.Sprintf("Qual é o mínimo múltiplo comum de %d e %d? (digite um número)", a, b), strconv.Itoa(lcm), fmt.Sprintf("O menor múltiplo comum positivo de %d e %d é %d.", a, b, lcm))
		}
	case "neg_compare":
		switch o {
		case 1:
			a := -(1 + rand.Intn(30))
			b := -(1 + rand.Intn(30))
			if a == b {
				b--
			}
			larger := a
			if b > a {
				larger = b
			}
			return arithProb(o, fmt.Sprintf("Qual é maior, %d ou %d? (digite o número maior)", a, b), strconv.Itoa(larger), fmt.Sprintf("Na reta numérica, %d está à direita de %d, então %d é maior.", larger, a+b-larger, larger))
		case 2:
			k := -(1 + rand.Intn(20))
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = -30 + rand.Intn(60)
				if nums[i] < k {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("Quantos destes números são menores que %d: %d, %d, %d e %d? (digite um número)", k, nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("Um número é menor que %d quando está mais à esquerda. Exatamente %d dos quatro se qualificam.", k, count))
		default:
			a := -(1 + rand.Intn(20))
			return arithProb(o, fmt.Sprintf("Qual é o maior número inteiro que é menor que %d? (digite um número)", a), strconv.Itoa(a-1), fmt.Sprintf("Os inteiros diminuem para a esquerda, então o maior inteiro abaixo de %d é %d.", a, a-1))
		}
	case "even_odd":
		switch o {
		case 1:
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 10 + rand.Intn(90)
				if nums[i]%2 == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("Quantos destes números são pares: %d, %d, %d e %d? (digite um número)", nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("Um número é par quando seu último algarismo é 0, 2, 4, 6 ou 8. Exatamente %d dos quatro são pares.", count))
		case 2:
			a := 10 + rand.Intn(90)
			b := 10 + rand.Intn(90)
			parity := (a + b) % 2
			return arithProb(o, fmt.Sprintf("A soma %d + %d é par ou ímpar? Digite 0 para par e 1 para ímpar. (digite um número)", a, b), strconv.Itoa(parity), fmt.Sprintf("As paridades são %d e %d, então a soma tem paridade %d.", a%2, b%2, parity))
		default:
			a := 10 + rand.Intn(90)
			b := 10 + rand.Intn(90)
			parity := (a * b) % 2
			return arithProb(o, fmt.Sprintf("O produto %d vezes %d é par ou ímpar? Digite 0 para par e 1 para ímpar. (digite um número)", a, b), strconv.Itoa(parity), fmt.Sprintf("Um produto é ímpar apenas quando ambos os fatores são ímpares, então a paridade é %d.", parity))
		}
	case "standard_form":
		switch o {
		case 1:
			a := 2 + rand.Intn(8)
			b := 1 + rand.Intn(9)
			n := 3 + rand.Intn(5)
			val := (a*10 + b) * intPow10(n-1)
			return arithProb(o, fmt.Sprintf("Quanto é %d.%d vezes 10 elevado a %d na forma comum? (digite um número)", a, b, n), strconv.Itoa(val), fmt.Sprintf("Mova a vírgula %d casas para a direita: %d.%d se torna %d.", n, a, b, val))
		case 2:
			a := 2 + rand.Intn(8)
			b := 1 + rand.Intn(9)
			n := 3 + rand.Intn(5)
			val := (a*10 + b) * intPow10(n-1)
			return arithProb(o, fmt.Sprintf("Qual potência de dez pertence à forma padrão de %d? Escreva o número como %d.%d vezes dez elevado a essa potência. (digite um número)", val, a, b), strconv.Itoa(n), fmt.Sprintf("A vírgula se move %d casas para a esquerda, então o expoente é %d.", n, n))
		default:
			n := 2 + rand.Intn(6)
			return arithProb(o, fmt.Sprintf("Escreva 0.%0*d como uma potência de dez. Qual é o expoente? (digite um número)", n, 1), strconv.Itoa(-n), fmt.Sprintf("A vírgula se move %d casas para a direita, então o expoente é menos %d.", n, n))
		}
	}
	return generator.Problem{}
}

func intPow10(n int) int {
	v := 1
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}
