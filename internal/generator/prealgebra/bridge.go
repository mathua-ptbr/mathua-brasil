package prealgebra

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// prealgBridgeGen serves the concepts added by the 2026 content expansion.
// Each kind switches on the knowledge-point ordinal so the question matches
// the section the learner is reading.
type prealgBridgeGen struct{ kind string }

func prealgOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func prealgProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func prealgDecimal(v float64) string {
	s := strconv.FormatFloat(v, 'f', 4, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func (g *prealgBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := prealgOrdinal(ctx)
	switch g.kind {
	case "ineq_negative":
		k := 1 + rand.Intn(8)
		a := 2 + rand.Intn(8)
		switch o {
		case 1:
			return prealgProb(o, fmt.Sprintf("Resolva para x: -%d x = %d. (digite um número)", a, a*k), strconv.Itoa(-k), fmt.Sprintf("Divida ambos os lados por -%d: x = -%d.", a, k))
		case 2:
			return prealgProb(o, fmt.Sprintf("Resolva para x: -%d x < %d. Qual é o valor limite de x? (digite um número)", a, -a*k), strconv.Itoa(k), fmt.Sprintf("Dividir por -%d inverte a inequação: x > %d, então o limite é %d.", a, k, k))
		default:
			return prealgProb(o, fmt.Sprintf("Qual é o maior número inteiro x que satisfaz -%d x >= %d? (digite um número)", a, -a*k), strconv.Itoa(k), fmt.Sprintf("Dividir por -%d dá x <= %d, então o maior número inteiro é %d.", a, k, k))
		}
	case "eq_fractions":
		a := 2 + rand.Intn(6)
		k := 2 + rand.Intn(8)
		b := 2 + rand.Intn(6)
		switch o {
		case 1:
			return prealgProb(o, fmt.Sprintf("Resolva para x: (1/%d) x = %d. (digite um número)", a, k), strconv.Itoa(a*k), fmt.Sprintf("Multiplique ambos os lados por %d: x = %d x %d = %d.", a, a, k, a*k))
		case 2:
			return prealgProb(o, fmt.Sprintf("Resolva para x: x/%d = %d. (digite um número)", a, k), strconv.Itoa(a*k), fmt.Sprintf("Multiplique ambos os lados por %d: x = %d x %d = %d.", a, a, k, a*k))
		default:
			m := 1 + rand.Intn(6)
			num := m * b * b
			den := a
			g := ratioGCD(num, den)
			num /= g
			den /= g
			ans := strconv.Itoa(num)
			if den != 1 {
				ans = fmt.Sprintf("%d/%d", num, den)
			}
			return prealgProb(o, fmt.Sprintf("Resolva para x: (%d/%d) x = %d. (digite um número)", a, b, m*b), ans, fmt.Sprintf("Multiplique ambos os lados por %d/%d: x = (%d/%d) x %d = %s.", b, a, b, a, m*b, ans))
		}
	case "prop_graph":
		k := 2 + rand.Intn(7)
		switch o {
		case 1:
			x := 1 + rand.Intn(9)
			return prealgProb(o, fmt.Sprintf("Uma relação proporcional tem constante 3.5. Qual é o valor de y quando x = %d? (digite um decimal)", x), prealgDecimal(3.5*float64(x)), fmt.Sprintf("Multiplique a constante pela entrada: 3.5 x %d = %s.", x, prealgDecimal(3.5*float64(x))))
		case 2:
			x := 1 + rand.Intn(8)
			return prealgProb(o, fmt.Sprintf("Um gráfico proporcional passa por (%d, %d). Qual é a constante de proporcionalidade? (digite um número)", x, k*x), strconv.Itoa(k), fmt.Sprintf("A constante é y/x = %d/%d = %d.", k*x, x, k))
		default:
			pts := [][2]int{{1, k}, {2, 2 * k}, {2, 2*k + 1}, {3, 3 * k}, {3, 3*k + 2}}
			perm := rand.Perm(len(pts))[:4]
			count := 0
			var parts []string
			for _, i := range perm {
				p := pts[i]
				parts = append(parts, fmt.Sprintf("(%d, %d)", p[0], p[1]))
				if p[1] == k*p[0] {
					count++
				}
			}
			return prealgProb(o, fmt.Sprintf("Uma relação proporcional tem constante %d. Quantos destes pontos estão no seu gráfico: %s? (digite um número)", k, strings.Join(parts, ", ")), strconv.Itoa(count), fmt.Sprintf("%d dos quatro pontos satisfazem y = %d x.", count, k))
		}
	case "func_table":
		a := 2 + rand.Intn(6)
		b := 1 + rand.Intn(9)
		switch o {
		case 1:
			x := 1 + rand.Intn(9)
			return prealgProb(o, fmt.Sprintf("Uma função segue a regra y = %d x + %d. Qual é a saída quando a entrada é %d? (digite um número)", a, b, x), strconv.Itoa(a*x+b), fmt.Sprintf("Substitua a entrada: %d x %d + %d = %d.", a, x, b, a*x+b))
		case 2:
			x := 1 + rand.Intn(9)
			return prealgProb(o, fmt.Sprintf("Uma função segue a regra y = %d x + %d. Qual entrada dá a saída %d? (digite um número)", a, b, a*x+b), strconv.Itoa(x), fmt.Sprintf("Resolva %d x + %d = %d, então x = %d.", a, b, a*x+b, x))
		default:
			count := 0
			var rows []string
			for i := 0; i < 5; i++ {
				x := 1 + rand.Intn(7)
				y := a*x + b
				if i == 2 {
					y += 1 + rand.Intn(3)
				}
				rows = append(rows, fmt.Sprintf("(%d, %d)", x, y))
				if y == a*x+b {
					count++
				}
			}
			return prealgProb(o, fmt.Sprintf("Uma função segue a regra y = %d x + %d. Quantas destas linhas correspondem à regra: %s? (digite um número)", a, b, strings.Join(rows, ", ")), strconv.Itoa(count), fmt.Sprintf("%d das cinco linhas satisfazem y = %d x + %d.", count, a, b))
		}
	case "graph_interpret":
		m := 1 + rand.Intn(6)
		b := rand.Intn(11) - 5
		switch o {
		case 1:
			x := rand.Intn(9) - 2
			return prealgProb(o, fmt.Sprintf("Uma reta é dada por y = %d x + %d. Qual é o valor de y quando x = %d? (digite um número)", m, b, x), strconv.Itoa(m*x+b), fmt.Sprintf("Substitua a entrada: %d x %d + %d = %d.", m, x, b, m*x+b))
		case 2:
			k := rand.Intn(9) - 4
			return prealgProb(o, fmt.Sprintf("Uma reta é dada por y = %d x + %d. Em qual valor de x a reta cruza o eixo horizontal? (digite um número)", m, -m*k), strconv.Itoa(k), fmt.Sprintf("Faça y = 0: %d x + %d = 0, então x = %d.", m, -m*k, k))
		default:
			x1 := rand.Intn(5)
			x2 := x1 + 1 + rand.Intn(4)
			y1 := m*x1 + b
			y2 := m*x2 + b
			return prealgProb(o, fmt.Sprintf("Uma reta passa por (%d, %d) e (%d, %d). Qual é a sua inclinação? (digite um número)", x1, y1, x2, y2), strconv.Itoa(m), fmt.Sprintf("A inclinação é a variação em y sobre a variação em x: (%d - %d)/(%d - %d) = %d.", y2, y1, x2, x1, m))
		}
	case "order_rational":
		base := 1 + rand.Intn(9)
		switch o {
		case 1:
			num := 2*base + 1
			return prealgProb(o, fmt.Sprintf("Qual é maior, %d/%d ou 0,%d? Digite 1 para a fração ou 2 para o decimal.", num, 2*base, base*10), "1", fmt.Sprintf("%d/%d = %s, que é maior que 0,%d.", num, 2*base, prealgDecimal(float64(num)/float64(2*base)), base))
		case 2:
			lo := float64(base)
			hi := lo + 2
			vals := []float64{lo - 0.5, lo + 0.25, lo + 1.5, hi - 0.25, hi + 0.5}
			count := 0
			var parts []string
			for _, v := range vals {
				parts = append(parts, prealgDecimal(v))
				if v > lo && v < hi {
					count++
				}
			}
			return prealgProb(o, fmt.Sprintf("Quantos desses números estão estritamente entre %d e %d: %s? (digite um número)", base, base+2, strings.Join(parts, ", ")), strconv.Itoa(count), fmt.Sprintf("%d dos cinco números estão estritamente entre %d e %d.", count, base, base+2))
		default:
			threshold := base + 1
			vals := []string{fmt.Sprintf("-%d", base+2), fmt.Sprintf("%d", base), fmt.Sprintf("%d", base+3), prealgDecimal(float64(base) + 0.5), prealgDecimal(float64(base) - 0.5)}
			count := 0
			for _, v := range vals {
				f, _ := strconv.ParseFloat(v, 64)
				if int(f) < threshold {
					count++
				}
			}
			return prealgProb(o, fmt.Sprintf("Quantos desses números são menores que %d: %s? (digite um número)", threshold, strings.Join(vals, ", ")), strconv.Itoa(count), fmt.Sprintf("%d dos cinco números são menores que %d.", count, threshold))
		}
	case "place_value":
		w := 1 + rand.Intn(90)
		d1 := rand.Intn(10)
		d2 := rand.Intn(10)
		d3 := rand.Intn(10)
		switch o {
		case 1:
			places := []string{"tenths", "hundredths", "thousandths"}
			digits := []int{d1, d2, d3}
			i := rand.Intn(3)
			return prealgProb(o, fmt.Sprintf("Em %d,%d%d%d, qual algarismo está na casa dos %s? (digite um número)", w, d1, d2, d3, places[i]), strconv.Itoa(digits[i]), fmt.Sprintf("Os algarismos após a vírgula são décimos, centésimos e milésimos, então o algarismo dos %s é %d.", places[i], digits[i]))
		case 2:
			places := []string{"tenths", "hundredths", "thousandths"}
			digits := []int{d1, d2, d3}
			i := rand.Intn(3)
			vals := []string{"0.1", "0.01", "0.001"}
			v, _ := strconv.ParseFloat(vals[i], 64)
			return prealgProb(o, fmt.Sprintf("Em %d,%d%d%d, qual é o valor do algarismo na casa dos %s? (digite um decimal)", w, d1, d2, d3, places[i]), prealgDecimal(float64(digits[i])*v), fmt.Sprintf("O algarismo dos %s é %d e seu valor posicional é %s, então o valor é %s.", places[i], digits[i], vals[i], prealgDecimal(float64(digits[i])*v)))
		default:
			return prealgProb(o, fmt.Sprintf("Em %d,%d%d%d, quantos algarismos estão à direita da vírgula decimal? (digite um número)", w, d1, d2, d3), "3", "A parte decimal tem três algarismos: décimos, centésimos e milésimos.")
		}
	case "powers_ten":
		a := 1 + rand.Intn(90)
		dec := float64(a) / 10
		k := 1 + rand.Intn(3)
		switch o {
		case 1:
			val := dec * float64(intPow10(k))
			return prealgProb(o, fmt.Sprintf("Calcule %s x 10^%d. (digite um decimal)", prealgDecimal(dec), k), prealgDecimal(val), fmt.Sprintf("Multiplicar por 10^%d desloca a vírgula decimal %d casa(s) para a direita: %s.", k, k, prealgDecimal(val)))
		case 2:
			val := dec / float64(intPow10(k))
			return prealgProb(o, fmt.Sprintf("Calcule %s / 10^%d. (digite um decimal)", prealgDecimal(dec), k), prealgDecimal(val), fmt.Sprintf("Dividir por 10^%d desloca a vírgula decimal %d casa(s) para a esquerda: %s.", k, k, prealgDecimal(val)))
		default:
			n := 1 + rand.Intn(8)
			return prealgProb(o, fmt.Sprintf("Em quantas casas a vírgula decimal se desloca quando um número é multiplicado por 10^%d? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("Cada potência de dez desloca a vírgula uma casa, então 10^%d a desloca %d casas.", n, n))
		}
	case "dimensional":
		switch o {
		case 1:
			feet := 2 + rand.Intn(9)
			return prealgProb(o, fmt.Sprintf("Quantas polegadas há em %d pés? (digite um número)", feet), strconv.Itoa(12*feet), fmt.Sprintf("Cada pé tem 12 polegadas, então 12 x %d = %d.", feet, 12*feet))
		case 2:
			hours := 1 + rand.Intn(5)
			return prealgProb(o, fmt.Sprintf("Quantos minutos há em %d horas? (digite um número)", hours), strconv.Itoa(60*hours), fmt.Sprintf("Cada hora tem 60 minutos, então 60 x %d = %d.", hours, 60*hours))
		default:
			hours := 1 + rand.Intn(10)
			return prealgProb(o, fmt.Sprintf("Quantos segundos há em %d horas? (digite um número)", hours), strconv.Itoa(3600*hours), fmt.Sprintf("Encadeie dois fatores: %d horas x 60 minutos/hora x 60 segundos/minuto = %d segundos.", hours, 3600*hours))
		}
	case "ratio_table":
		a := 2 + rand.Intn(7)
		b := 2 + rand.Intn(7)
		k := 2 + rand.Intn(6)
		switch o {
		case 1:
			return prealgProb(o, fmt.Sprintf("Uma tabela de razão mostra %d maçãs por %d reais. Na mesma taxa, quantos reais por %d maçãs? (digite um número)", a, b, a*k), strconv.Itoa(b*k), fmt.Sprintf("Multiplique ambas as colunas por %d: %d maçãs custam %d reais.", k, a*k, b*k))
		case 2:
			return prealgProb(o, fmt.Sprintf("Uma tabela de razão mostra %d itens por %d reais. Qual é o custo por item? (digite um decimal)", a, b), prealgDecimal(float64(b)/float64(a)), fmt.Sprintf("Divida o custo pela quantidade: %d/%d = %s.", b, a, prealgDecimal(float64(b)/float64(a))))
		default:
			pairs := [][2]int{{a, b}, {2 * a, 2 * b}, {2 * a, 2*b + 1}, {3 * a, 3 * b}, {3 * a, 3*b + 2}}
			perm := rand.Perm(len(pairs))[:4]
			count := 0
			var parts []string
			for _, i := range perm {
				p := pairs[i]
				parts = append(parts, fmt.Sprintf("(%d, %d)", p[0], p[1]))
				if p[0]*b == p[1]*a {
					count++
				}
			}
			return prealgProb(o, fmt.Sprintf("A razão %d para %d é dada. Quantos destes pares são equivalentes a ela: %s? (digite um número)", a, b, strings.Join(parts, ", ")), strconv.Itoa(count), fmt.Sprintf("%d dos quatro pares satisfazem a mesma razão.", count))
		}
	case "simplify_expr":
		a := 2 + rand.Intn(6)
		b := 2 + rand.Intn(6)
		c := 1 + rand.Intn(9)
		switch o {
		case 1:
			return prealgProb(o, fmt.Sprintf("Simplifique %d x + %d x. Qual é o coeficiente de x? (digite um número)", a, b), strconv.Itoa(a+b), fmt.Sprintf("Termos semelhantes somam seus coeficientes: %d + %d = %d.", a, b, a+b))
		case 2:
			return prealgProb(o, fmt.Sprintf("Expanda %d (x + %d). Qual é o termo constante? (digite um número)", a, c), strconv.Itoa(a*c), fmt.Sprintf("O fator multiplica ambos os termos, então a constante é %d x %d = %d.", a, c, a*c))
		default:
			x := 1 + rand.Intn(7)
			return prealgProb(o, fmt.Sprintf("Simplifique %d x + %d x, depois calcule o valor do resultado em x = %d. (digite um número)", a, b, x), strconv.Itoa((a+b)*x), fmt.Sprintf("A expressão simplificada é %d x, e em x = %d ela é igual a %d.", a+b, x, (a+b)*x))
		}
	}
	return prealgProb(o, "Simplifique 2 x + 3 x. Qual é o coeficiente de x? (digite um número)", "5", "Termos semelhantes somam seus coeficientes: 2 + 3 = 5.")
}

func intPow10(n int) int {
	p := 1
	for i := 0; i < n; i++ {
		p *= 10
	}
	return p
}
