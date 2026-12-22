package fractions

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// fracBridgeGen serves the fraction concepts added by the 2026 content
// expansion. Each knowledge point asks a different question, and the answer is
// always an exact whole number or a reduced fraction.
type fracBridgeGen struct{ kind string }

func fracOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func fracProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func fracAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func fracText(n, d int) string {
	if d < 0 {
		n, d = -n, -d
	}
	g := mathutil.GCD(fracAbs(n), d)
	if g > 1 {
		n, d = n/g, d/g
	}
	if d == 1 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d/%d", n, d)
}

func fracValue(n, d int) string {
	return fracText(n, d)
}

func (g *fracBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := fracOrdinal(ctx)
	switch g.kind {
	case "negative":
		switch o {
		case 1:
			b := 2 + rand.Intn(8)
			d := 2 + rand.Intn(8)
			for d == b {
				d = 2 + rand.Intn(8)
			}
			a := 1 + rand.Intn(8)
			c := 1 + rand.Intn(8)
			num := -a*d + c*b
			den := b * d
			return fracProb(o, fmt.Sprintf("Quanto é menos %d/%d mais %d/%d? (digite uma fração irredutível)", a, b, c, d), fracValue(num, den), fmt.Sprintf("Use o denominador comum %d: menos %d/%d mais %d/%d = %d/%d = %s.", den, a, b, c, d, num, den, fracValue(num, den)))
		case 2:
			a := 1 + rand.Intn(8)
			b := 2 + rand.Intn(8)
			c := 1 + rand.Intn(8)
			d := 2 + rand.Intn(8)
			return fracProb(o, fmt.Sprintf("Quanto é menos %d/%d vezes %d/%d? (digite uma fração irredutível)", a, b, c, d), fracValue(-a*c, b*d), fmt.Sprintf("Multiplique os módulos e mantenha um sinal negativo: %d/%d.", a*c, b*d))
		default:
			terms := make([]string, 4)
			count := 0
			for i := range terms {
				a := 1 + rand.Intn(7)
				b := 2 + rand.Intn(7)
				c := 1 + rand.Intn(7)
				d := 2 + rand.Intn(7)
				if d == b {
					d++
				}
				terms[i] = fmt.Sprintf("(-%d/%d) + %d/%d", a, b, c, d)
				if -a*d+c*b < 0 {
					count++
				}
			}
			return fracProb(o, fmt.Sprintf("Quantas destas expressões são negativas: %s, %s, %s e %s? (digite um número)", terms[0], terms[1], terms[2], terms[3]), strconv.Itoa(count), fmt.Sprintf("Compare os dois termos após achar o denominador comum. Exatamente %d das quatro somas são negativas.", count))
		}
	case "repeating":
		type period struct{ n, p int }
		table := []period{{3, 1}, {7, 6}, {9, 1}, {11, 2}, {13, 6}, {17, 16}, {19, 18}, {21, 6}, {23, 22}}
		switch o {
		case 1:
			t := table[rand.Intn(len(table))]
			return fracProb(o, fmt.Sprintf("Quantos dígitos há no período da dízima periódica de 1/%d? (digite um número)", t.n), strconv.Itoa(t.p), fmt.Sprintf("Os restos na divisão longa de 1/%d se repetem com período %d.", t.n, t.p))
		case 2:
			denoms := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 16, 20, 25}
			chosen := make([]int, 4)
			count := 0
			for i := range chosen {
				chosen[i] = denoms[rand.Intn(len(denoms))]
				n := chosen[i]
				for n%2 == 0 {
					n /= 2
				}
				for n%5 == 0 {
					n /= 5
				}
				if n == 1 {
					count++
				}
			}
			return fracProb(o, fmt.Sprintf("Quantas destas frações têm representação decimal exata: 1/%d, 1/%d, 1/%d e 1/%d? (digite um número)", chosen[0], chosen[1], chosen[2], chosen[3]), strconv.Itoa(count), fmt.Sprintf("Uma fração tem decimal exato quando o denominador possui apenas os fatores 2 e 5. Exatamente %d das quatro têm.", count))
		default:
			t := table[rand.Intn(len(table))]
			m := 2 + rand.Intn(5)
			return fracProb(o, fmt.Sprintf("Quantos dígitos há no período da dízima periódica de %d/%d? (digite um número)", m, t.n), strconv.Itoa(t.p), fmt.Sprintf("O numerador não altera o tamanho do ciclo, logo o período tem %d dígitos.", t.p))
		}
	case "mixed_borrow":
		switch o {
		case 1:
			w := 3 + rand.Intn(7)
			m := 1 + rand.Intn(w-1)
			d := 2 + rand.Intn(7)
			f := 1 + rand.Intn(d-1)
			num := w*d - (m*d + f)
			return fracProb(o, fmt.Sprintf("Quanto é %d menos %d %d/%d? (digite uma fração irredutível)", w, m, f, d), fracValue(num, d), fmt.Sprintf("Peça um inteiro emprestado: %d = %d %d/%d. Subtraia para obter %d/%d = %s.", w, w-1, d, d, num, d, fracValue(num, d)))
		case 2:
			w := 4 + rand.Intn(6)
			d := 3 + rand.Intn(5)
			f := 1 + rand.Intn(d-1)
			m := 1 + rand.Intn(w-2)
			e := 2 + rand.Intn(5)
			g2 := 1 + rand.Intn(e-1)
			for e == d && g2 >= f {
				e = 2 + rand.Intn(5)
				g2 = 1 + rand.Intn(e-1)
			}
			first := w*d + f
			second := m*e + g2
			num := first*e - second*d
			den := d * e
			return fracProb(o, fmt.Sprintf("Quanto é %d %d/%d menos %d %d/%d? (digite uma fração irredutível)", w, f, d, m, g2, e), fracValue(num, den), fmt.Sprintf("Converta ambos para frações impróprias, subtraia e simplifique: %d/%d - %d/%d = %s.", first, d, second, e, fracValue(num, den)))
		default:
			w := 5 + rand.Intn(6)
			m := 2 + rand.Intn(w-2)
			d := 3 + rand.Intn(6)
			f := 1 + rand.Intn(d-1)
			num := w*d - (m*d + f)
			return fracProb(o, fmt.Sprintf("Uma tábua tem %d metros de comprimento. Corta-se um pedaço de %d %d/%d metros. Quantos metros restam? (digite uma fração irredutível)", w, m, f, d), fracValue(num, d), fmt.Sprintf("Subtraia com empréstimo ou converta para frações impróprias: o restante é %s metros.", fracValue(num, d)))
		}
	case "estimate":
		switch o {
		case 1:
			b := 3 + rand.Intn(7)
			d := 3 + rand.Intn(7)
			a := 1 + rand.Intn(b-1)
			c := 1 + rand.Intn(d-1)
			sum := a*d + c*b
			den := b * d
			nearest := (2*sum + den) / (2 * den)
			return fracProb(o, fmt.Sprintf("Estime %d/%d mais %d/%d arredondando cada fração para 0, 1/2 ou 1 e dê o número inteiro mais próximo. (digite um número)", a, b, c, d), strconv.Itoa(nearest), fmt.Sprintf("A soma exata é %s, cujo número inteiro mais próximo é %d.", fracValue(sum, den), nearest))
		case 2:
			b := 3 + rand.Intn(7)
			d := 3 + rand.Intn(7)
			a := 1 + rand.Intn(b-1)
			c := 1 + rand.Intn(d-1)
			diff := a*d - c*b
			den := b * d
			nearest := (2*fracAbs(diff) + den) / (2 * den)
			return fracProb(o, fmt.Sprintf("Estime %d/%d menos %d/%d arredondando cada fração para 0, 1/2 ou 1 e dê o número inteiro mais próximo. (digite um número)", a, b, c, d), strconv.Itoa(nearest), fmt.Sprintf("A diferença é %s, cujo valor é mais próximo de %d.", fracValue(diff, den), nearest))
		default:
			vals := make([]int, 4)
			count := 0
			for i := range vals {
				den := 5 + rand.Intn(8)
				num := 1 + rand.Intn(den-1)
				vals[i] = num * 100 / den
				// Closer to 1 than to 1/2 means above the midpoint 3/4, not
				// merely above 1/2. Reports 454 and 460 both answered 57/100
				// and 1 correctly and were marked wrong by the old test.
				if 4*vals[i] > 300 {
					count++
				}
			}
			return fracProb(o, fmt.Sprintf("Quantas destas frações estão mais perto de 1 do que de 1/2: %d/100, %d/100, %d/100 e %d/100? (digite um número)", vals[0], vals[1], vals[2], vals[3]), strconv.Itoa(count), fmt.Sprintf("Uma fração fica mais perto de 1 quando passa de 3/4. Exatamente %d das quatro passam.", count))
		}
	case "word_multi_step":
		switch o {
		case 1:
			a := 3 + rand.Intn(5)
			b := a + 1 + rand.Intn(4)
			num := a*b - b - a
			den := a * b
			return fracProb(o, fmt.Sprintf("Um tanque é enchido até 1/%d da capacidade e depois mais 1/%d. Que fração do tanque ainda está vazia? (digite uma fração irredutível)", a, b), fracValue(num, den), fmt.Sprintf("A parte preenchida é %s, logo a parte vazia é 1 - %s = %s.", fracValue(a+b, den), fracValue(a+b, den), fracValue(num, den)))
		case 2:
			a := 2 + rand.Intn(4)
			b := 2 + rand.Intn(5)
			num := (a - 1) * (b - 1)
			den := a * b
			return fracProb(o, fmt.Sprintf("Uma estudante gasta 1/%d de suas economias e depois 1/%d do que restou. Que fração das economias iniciais sobrou? (digite uma fração irredutível)", a, b), fracValue(num, den), fmt.Sprintf("Após o primeiro gasto, resta %d/%d. Tirar 1/%d disso deixa %s.", a-1, a, b, fracValue(num, den)))
		default:
			a := 3 + rand.Intn(4)
			b := 3 + rand.Intn(4)
			num := (a - 1) * (b - 1)
			den := a * b
			return fracProb(o, fmt.Sprintf("Um cano enche 1/%d de uma piscina, um ralo esvazia 1/%d do que há nela e depois o fluxo para. Que fração da piscina fica cheia? (digite uma fração irredutível)", a, b), fracValue(num, den), fmt.Sprintf("Após encher, há 1/%d na piscina. Retirar 1/%d disso deixa %s da piscina.", a, b, fracValue(num, den)))
		}
	case "div_by_whole":
		switch o {
		case 1:
			a := 1 + rand.Intn(8)
			b := 2 + rand.Intn(8)
			n := 2 + rand.Intn(8)
			return fracProb(o, fmt.Sprintf("Quanto é %d/%d dividido por %d? (digite uma fração irredutível)", a, b, n), fracValue(a, b*n), fmt.Sprintf("Multiplicar o denominador por %d resulta em %d/%d, que se reduz a %s.", n, a, b*n, fracValue(a, b*n)))
		case 2:
			a := 1 + rand.Intn(8)
			b := 2 + rand.Intn(8)
			n := 2 + rand.Intn(8)
			return fracProb(o, fmt.Sprintf("A fração %d/%d é repartida igualmente em partes de %s. Quantas partes há? (digite um número)", a, b, fracValue(a, b*n)), strconv.Itoa(n), fmt.Sprintf("Cada parte é a fração original dividida por %d, portanto há %d partes.", n, n))
		default:
			a := 1 + rand.Intn(5)
			n := 2 + rand.Intn(5)
			return fracProb(o, fmt.Sprintf("Uma receita usa 1/%d de um pacote de farinha e é feita em %d fornadas iguais. Que fração do pacote vai em cada fornada? (digite uma fração irredutível)", a, n), fracValue(1, a*n), fmt.Sprintf("Divida 1/%d em %d partes: 1/(%d x %d) = 1/%d.", a, n, a, n, a*n))
		}
	case "compare_forms":
		switch o {
		case 1:
			vals := make([]string, 4)
			count := 0
			for i := range vals {
				switch rand.Intn(3) {
				case 0:
					den := 4 + rand.Intn(9)
					num := 1 + rand.Intn(den-1)
					vals[i] = fmt.Sprintf("%d/%d", num, den)
					if num*10 > 6*den {
						count++
					}
				case 1:
					v := 10 + rand.Intn(80)
					vals[i] = fmt.Sprintf("0.%02d", v)
					if v > 60 {
						count++
					}
				default:
					v := 20 + rand.Intn(70)
					vals[i] = fmt.Sprintf("%d%%", v)
					if v > 60 {
						count++
					}
				}
			}
			return fracProb(o, fmt.Sprintf("Quantos destes valores são maiores que 0,6: %s, %s, %s e %s? (digite um número)", vals[0], vals[1], vals[2], vals[3]), strconv.Itoa(count), fmt.Sprintf("Converta cada valor para decimal. Exatamente %d dos quatro superam 0,6.", count))
		case 2:
			p := 10 + rand.Intn(80)
			return fracProb(o, fmt.Sprintf("Escreva %d por cento como uma fração sobre 100, na forma irredutível. Qual é o numerador? (digite um número)", p), strconv.Itoa(p/mathutil.GCD(p, 100)), fmt.Sprintf("%d/100 se reduz a %s, cujo numerador é %d.", p, fracValue(p, 100), p/mathutil.GCD(p, 100)))
		default:
			b := []int{4, 5, 10, 20, 25}[rand.Intn(5)]
			a := 1 + rand.Intn(b-1)
			d := 50 + rand.Intn(40)
			diff := a*100 - d*b
			return fracProb(o, fmt.Sprintf("Em quantos centésimos %d/%d é maior que 0.%02d? (digite um número)", a, b, d), strconv.Itoa(diff/b), fmt.Sprintf("Ambos os valores em centésimos: %d/%d são %d centésimos e 0.%02d são %d centésimos, uma diferença de %d centésimos.", a, b, a*100/b, d, d, diff/b))
		}
	}
	return generator.Problem{}
}
