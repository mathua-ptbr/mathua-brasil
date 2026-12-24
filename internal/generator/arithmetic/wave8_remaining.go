package arithmetic

// Wave 8 arithmetic remaining concepts. Every answer is an integer and every
// operand needed to recompute it is published in Facts.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave8Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"arith.place.base_five":           "base_five",
		"arith.place.roman":               "roman",
		"arith.place.tally":               "tally",
		"arith.ops.doubling_halving":      "doubling_halving",
		"arith.ops.compensation":          "compensation",
		"arith.ops.near_doubles":          "near_doubles",
		"arith.div.partial_quotients":     "partial_quotients",
		"arith.mult.area_model":           "area_model",
		"arith.mult.lattice":              "lattice",
		"arith.factor.square_numbers":     "square_numbers",
		"arith.factor.triangular_numbers": "triangular_numbers",
		"arith.ops.factorial_notation":    "factorial",
		"arith.factor.gcf_lcm_word":       "gcf_lcm",
		"arith.time.elapsed":              "elapsed",
		"arith.money.change":              "change",
	} {
		reg.Register(id, &w8ArithRemainingGen{kind: kind})
	}
}

type w8ArithRemainingGen struct{ kind string }

func (g *w8ArithRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "base_five":
		return w8BaseFive(kp)
	case "roman":
		return w8Roman(kp)
	case "tally":
		return w8Tally(kp)
	case "doubling_halving":
		return w8DoublingHalving(kp)
	case "compensation":
		return w8Compensation(kp)
	case "near_doubles":
		return w8NearDoubles(kp)
	case "partial_quotients":
		return w8PartialQuotients(kp)
	case "area_model":
		return w8AreaModel(kp)
	case "lattice":
		return w8Lattice(kp)
	case "square_numbers":
		return w8SquareNumbers(kp)
	case "triangular_numbers":
		return w8TriangularNumbers(kp)
	case "factorial":
		return w8Factorial(kp)
	case "gcf_lcm":
		return w8GCFLCM(kp)
	case "elapsed":
		return w8Elapsed(kp)
	case "change":
		return w8Change(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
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

func w8R(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w8RI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w8RR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w8BaseString(n, base int) string {
	if n == 0 {
		return "0"
	}
	digits := "0123456789"
	var b strings.Builder
	for n > 0 {
		b.WriteByte(digits[n%base])
		n /= base
	}
	s := b.String()
	r := []byte(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func w8BaseFive(kp int) generator.Problem {
	n := w8RR(5, 124)
	numeral := w8BaseString(n, 5)
	f := map[string]string{"numeral": numeral}
	w8RI(f, "n", n)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Qual é o numeral de base cinco \\(%s_5\\) em decimal? (digite um número)", numeral), strconv.Itoa(n),
			fmt.Sprintf("Os valores posicionais são potências de cinco. Os algarismos de %s resultam em %d.", numeral, n), f)
	case 2:
		p := 1
		for p*5 <= n {
			p *= 5
		}
		w8RI(f, "power", p)
		return w8R(kp, fmt.Sprintf("Qual é a maior potência de cinco que é no máximo %d? (digite um número)", n), strconv.Itoa(p),
			fmt.Sprintf("Multiplique por cinco até que a próxima potência ultrapasse %d. A maior potência é %d.", n, p), f)
	default:
		sum := 0
		for _, r := range numeral {
			sum += int(r - '0')
		}
		w8RI(f, "digit_sum", sum)
		return w8R(kp, fmt.Sprintf("Qual é a soma dos algarismos do numeral de base cinco \\(%s_5\\)? (digite um número)", numeral), strconv.Itoa(sum),
			fmt.Sprintf("Os algarismos de %s somam %d.", numeral, sum), f)
	}
}

func w8RomanString(n int) string {
	vals := []int{100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

func w8Roman(kp int) generator.Problem {
	n := w8RR(4, 399)
	roman := w8RomanString(n)
	f := map[string]string{"roman": roman}
	w8RI(f, "n", n)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Qual é o valor do numeral romano %s? (digite um número)", roman), strconv.Itoa(n),
			fmt.Sprintf("Leia o numeral da esquerda para a direita com pares subtrativos. %s é %d.", roman, n), f)
	case 2:
		count := strings.Count(roman, "X")
		w8RI(f, "x_count", count)
		return w8R(kp, fmt.Sprintf("Quantos símbolos X há no numeral romano %s? (digite um número)", roman), strconv.Itoa(count),
			fmt.Sprintf("Conte a letra X em %s: %s %d.", roman, map[bool]string{true: "é", false: "são"}[count == 1], count), f)
	default:
		code := 0
		for _, pair := range []string{"IV", "IX", "XL", "XC", "CD", "CM"} {
			if strings.Contains(roman, pair) {
				code = 1
				break
			}
		}
		w8RI(f, "subtractive", code)
		return w8R(kp, fmt.Sprintf("O numeral romano %s usa um par subtrativo? Digite 1 para sim e 0 para não.", roman), strconv.Itoa(code),
			fmt.Sprintf("Um par subtrativo é um dos seguintes: IV, IX, XL, XC, CD ou CM. A resposta para %s é %d.", roman, code), f)
	}
}

func w8Tally(kp int) generator.Problem {
	n := w8RR(6, 99)
	groups := n / 5
	rem := n % 5
	f := map[string]string{}
	w8RI(f, "n", n)
	w8RI(f, "groups", groups)
	w8RI(f, "remainder", rem)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Uma contagem por agrupamento tem %d grupos completos de cinco e %d marcas extras. Quantas marcas são no total? (digite um número)", groups, rem), strconv.Itoa(n),
			fmt.Sprintf("\\(%d\\times5+%d=%d\\).", groups, rem, n), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Quantos grupos completos de cinco há em uma contagem por agrupamento de %d marcas? (digite um número)", n), strconv.Itoa(groups),
			fmt.Sprintf("\\(%d/5=%d\\) grupos completos, com %d %s restantes.", n, groups, rem, map[bool]string{true: "mark", false: "marks"}[rem == 1]), f)
	default:
		return w8R(kp, fmt.Sprintf("Depois de agrupar %d marcas de contagem em grupos de cinco, quantas marcas restam? (digite um número)", n), strconv.Itoa(rem),
			fmt.Sprintf("\\(%d=%d\\times5+%d\\), então o resto é %d.", n, groups, rem, rem), f)
	}
}

func w8DoublingHalving(kp int) generator.Problem {
	a := w8RR(2, 30)
	b := w8RR(2, 12)
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Use o dobro de %d para encontrar \\(%d+%d\\). (digite um número)", a, a, a+1), strconv.Itoa(2*a+1),
			fmt.Sprintf("Este é um quase dobro: \\(%d+%d=2\\times%d+1=%d\\).", a, a+1, a, 2*a+1), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Qual é a metade de %d? (digite um número)", 2*a), strconv.Itoa(a),
			fmt.Sprintf("A metade de \\(2\\times%d\\) é %d.", a, a), f)
	default:
		return w8R(kp, fmt.Sprintf("Use a estratégia de dobrar e dividir pela metade para calcular \\(%d\\times%d\\). Qual é o produto? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("Dobre um fator enquanto divide o outro pela metade até que a divisão pela metade seja fácil. O produto é %d.", a*b), f)
	}
}

func w8Compensation(kp int) generator.Problem {
	a := w8RR(20, 90)
	// The question asks what to subtract after deliberately adding 10, so the
	// amount being added must be below 10: at 10 there is nothing to
	// compensate and the answer would be zero, which is not the strategy.
	delta := w8RR(7, 9)
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "delta", delta)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Para somar %d a %d por compensação, primeiro some 10. Quanto deve ser subtraído? (digite um número)", delta, a), strconv.Itoa(10-delta),
			fmt.Sprintf("Somar 10 ultrapassa em \\(10-%d=%d\\).", delta, 10-delta), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Quanto é \\(%d+%d\\)? (digite um número)", a, delta), strconv.Itoa(a+delta),
			fmt.Sprintf("Some dez para obter %d, depois subtraia %d para obter %d.", a+10, 10-delta, a+delta), f)
	default:
		return w8R(kp, fmt.Sprintf("Somar 10 a %d dá quanto? (digite um número)", a), strconv.Itoa(a+10),
			fmt.Sprintf("\\(%d+10=%d\\).", a, a+10), f)
	}
}

func w8NearDoubles(kp int) generator.Problem {
	a := w8RR(2, 20)
	f := map[string]string{}
	w8RI(f, "a", a)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Use o dobro de %d para encontrar \\(%d+%d\\). (digite um número)", a, a, a+1), strconv.Itoa(2*a+1),
			fmt.Sprintf("Este é um quase dobro: \\(%d+%d=2\\times%d+1=%d\\).", a, a+1, a, 2*a+1), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Use um quase dobro para encontrar \\(%d+%d\\). (digite um número)", a+1, a+2), strconv.Itoa(2*a+3),
			fmt.Sprintf("\\(%d+%d=2\\times%d+1=%d\\).", a+1, a+2, a+1, 2*a+3), f)
	default:
		return w8R(kp, fmt.Sprintf("Quanto mais que o dobro de %d é \\(%d+%d\\)? (digite um número)", a, a, a+1), "1",
			fmt.Sprintf("\\(%d+%d\\) é um a mais que \\(2\\times%d\\).", a, a+1, a), f)
	}
}

func w8PartialQuotients(kp int) generator.Problem {
	divisor := w8RR(3, 9)
	q := w8RR(3, 25)
	rem := w8RR(0, divisor-1)
	dividend := divisor*q + rem
	f := map[string]string{}
	w8RI(f, "dividend", dividend)
	w8RI(f, "divisor", divisor)
	w8RI(f, "quotient", q)
	w8RI(f, "remainder", rem)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Na divisão por quocientes parciais de %d por %d, qual é o quociente final? (digite um número)", dividend, divisor), strconv.Itoa(q),
			fmt.Sprintf("\\(%d=%d\\times%d+%d\\), então o quociente é %d.", dividend, divisor, q, rem, q), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Qual é o resto quando %d é dividido por %d? (digite um número)", dividend, divisor), strconv.Itoa(rem),
			fmt.Sprintf("\\(%d=%d\\times%d+%d\\), então o resto é %d.", dividend, divisor, q, rem, rem), f)
	default:
		return w8R(kp, fmt.Sprintf("Qual é \\(%d\\times%d\\) no cálculo por quocientes parciais para %d dividido por %d? (digite um número)", divisor, q, dividend, divisor), strconv.Itoa(divisor*q),
			fmt.Sprintf("\\(%d\\times%d=%d\\), deixando resto %d.", divisor, q, divisor*q, rem), f)
	}
}

func w8AreaModel(kp int) generator.Problem {
	a := w8RR(2, 12)
	b := w8RR(2, 12)
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Um retângulo tem lados de comprimento %d e %d. Qual é a sua área? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("\\(%d\\times%d=%d\\).", a, b, a*b), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Um retângulo tem área %d e um lado de comprimento %d. Qual é o comprimento do outro lado? (digite um número)", a*b, a), strconv.Itoa(b),
			fmt.Sprintf("\\(%d/%d=%d\\).", a*b, a, b), f)
	default:
		return w8R(kp, fmt.Sprintf("Qual é o fator que falta em \\(%d\\times\\square=%d\\)? (digite um número)", a, a*b), strconv.Itoa(b),
			fmt.Sprintf("O fator que falta é \\(%d/%d=%d\\).", a*b, a, b), f)
	}
}

func w8Lattice(kp int) generator.Problem {
	t := w8RR(1, 8)
	u := w8RR(1, 9)
	v := w8RR(1, 8)
	w := w8RR(1, 9)
	a := 10*t + u
	b := 10*v + w
	cross := t*w + u*v
	units := u * w
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "cross", cross)
	w8RI(f, "units", units)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Para a multiplicação em grade de %d por %d, qual é a soma da diagonal cruzada \\(t w+u v\\)? (digite um número)", a, b), strconv.Itoa(cross),
			fmt.Sprintf("Os termos cruzados são \\(%d\\times%d+%d\\times%d=%d\\).", t, w, u, v, cross), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Para a multiplicação em grade de %d por %d, qual é a soma da diagonal das unidades \\(u w\\)? (digite um número)", a, b), strconv.Itoa(units),
			fmt.Sprintf("O termo das unidades é \\(%d\\times%d=%d\\).", u, w, units), f)
	default:
		return w8R(kp, fmt.Sprintf("Use a multiplicação em grade para calcular \\(%d\\times%d\\). Qual é o produto? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("As diagonais da grade se combinam para dar \\(%d\\times%d=%d\\).", a, b, a*b), f)
	}
}

func w8SquareNumbers(kp int) generator.Problem {
	n := w8RR(2, 20)
	f := map[string]string{}
	w8RI(f, "n", n)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Qual é \\(%d^2\\)? (digite um número)", n), strconv.Itoa(n*n),
			fmt.Sprintf("\\(%d\\times%d=%d\\).", n, n, n*n), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Qual é \\(\\sqrt{%d}\\)? (digite um número)", n*n), strconv.Itoa(n),
			fmt.Sprintf("\\(%d\\times%d=%d\\), então a raiz quadrada é %d.", n, n, n*n, n), f)
	default:
		return w8R(kp, fmt.Sprintf("Qual é a diferença \\(( %d+1)^2-%d^2\\)? (digite um número)", n, n), strconv.Itoa(2*n+1),
			fmt.Sprintf("A diferença de quadrados consecutivos é \\(2n+1=2\\times%d+1=%d\\).", n, 2*n+1), f)
	}
}

func w8TriangularNumbers(kp int) generator.Problem {
	n := w8RR(2, 20)
	f := map[string]string{}
	w8RI(f, "n", n)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Qual é o %dº número triangular \\(T_{%d}\\)? (digite um número)", n, n), strconv.Itoa(n*(n+1)/2),
			fmt.Sprintf("Os números triangulares contam os pontos em um triângulo com n linhas: \\(T_n=n(n+1)/2=%d\\times%d/2=%d\\).", n, n+1, n*(n+1)/2), f)
	case 2:
		return w8R(kp, fmt.Sprintf("O número triangular %d tem qual índice? (digite um número)", n*(n+1)/2), strconv.Itoa(n),
			fmt.Sprintf("Resolva \\(k(k+1)/2=%d\\). A solução inteira positiva é %d.", n*(n+1)/2, n), f)
	default:
		return w8R(kp, fmt.Sprintf("Qual é a soma dos primeiros %d inteiros positivos? (digite um número)", n), strconv.Itoa(n*(n+1)/2),
			fmt.Sprintf("A soma é o número triangular \\(T_{%d}=%d\\).", n, n*(n+1)/2), f)
	}
}

func w8Factorial(kp int) generator.Problem {
	n := w8RR(3, 8)
	fact := 1
	for i := 2; i <= n; i++ {
		fact *= i
	}
	f := map[string]string{}
	w8RI(f, "n", n)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Quanto é \\(%d!\\)? (digite um número)", n), strconv.Itoa(fact),
			fmt.Sprintf("\\(%d!=1\\times2\\times\\cdots\\times%d=%d\\).", n, n, fact), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Quanto é \\(%d!/(%d-1)!\\)? (digite um número)", n, n), strconv.Itoa(n),
			fmt.Sprintf("Todos os fatores exceto %d se cancelam, restando %d.", n, n), f)
	default:
		return w8R(kp, fmt.Sprintf("Quanto é \\(%d!/(%d-2)!\\)? (digite um número)", n, n), strconv.Itoa(n*(n-1)),
			fmt.Sprintf("Os dois últimos fatores permanecem: \\(%d\\times%d=%d\\).", n, n-1, n*(n-1)), f)
	}
}

func w8GCFLCM(kp int) generator.Problem {
	a := w8RR(4, 24)
	b := w8RR(4, 24)
	g := w8RGCD(a, b)
	l := a / g * b
	f := map[string]string{}
	w8RI(f, "a", a)
	w8RI(f, "b", b)
	w8RI(f, "gcd", g)
	w8RI(f, "lcm", l)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Qual é o máximo divisor comum de %d e %d? (digite um número)", a, b), strconv.Itoa(g),
			fmt.Sprintf("O maior inteiro que divide tanto %d quanto %d é %d.", a, b, g), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Qual é o mínimo múltiplo comum de %d e %d? (digite um número)", a, b), strconv.Itoa(l),
			fmt.Sprintf("\\(\\operatorname{lcm}(%d,%d)=%d\\times%d/%d=%d\\).", a, b, a, b, g, l), f)
	default:
		return w8R(kp, fmt.Sprintf("Para %d e %d, quanto é \\(\\gcd\\times\\operatorname{lcm}\\)? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("O produto do mdc e do mmc é o produto dos números: \\(%d\\times%d=%d\\).", a, b, a*b), f)
	}
}

func w8Elapsed(kp int) generator.Problem {
	start := w8RR(0, 20) * 60
	duration := w8RR(20, 180)
	end := start + duration
	f := map[string]string{}
	w8RI(f, "start", start)
	w8RI(f, "duration", duration)
	w8RI(f, "end", end)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Um evento começa às %02d:%02d e termina às %02d:%02d. Quantos minutos ele dura? (digite um número)", start/60, start%60, end/60, end%60), strconv.Itoa(duration),
			fmt.Sprintf("De %02d:%02d até %02d:%02d são %d minutos.", start/60, start%60, end/60, end%60, duration), f)
	case 2:
		return w8R(kp, fmt.Sprintf("Um evento começa às %02d:%02d e dura %d minutos. Qual é o horário de término em minutos após a meia-noite? (digite um número)", start/60, start%60, duration), strconv.Itoa(end),
			fmt.Sprintf("\\(%d+%d=%d\\) minutos após a meia-noite.", start, duration, end), f)
	default:
		return w8R(kp, fmt.Sprintf("Um evento termina às %02d:%02d após durar %d minutos. Qual era o horário de início em minutos após a meia-noite? (digite um número)", end/60, end%60, duration), strconv.Itoa(start),
			fmt.Sprintf("\\(%d-%d=%d\\) minutos após a meia-noite.", end, duration, start), f)
	}
}

func w8Change(kp int) generator.Problem {
	price := w8RR(1, 9)*100 + w8RR(0, 99)
	paid := price + w8RR(1, 20)*25
	change := paid - price
	f := map[string]string{}
	w8RI(f, "price", price)
	w8RI(f, "paid", paid)
	w8RI(f, "change", change)
	switch kp {
	case 1:
		return w8R(kp, fmt.Sprintf("Um item custa $%d.%02d e o cliente paga $%d.%02d. Qual é o troco em centavos? (digite um número)", price/100, price%100, paid/100, paid%100), strconv.Itoa(change),
			fmt.Sprintf("\\(%d-%d=%d\\) centavos.", paid, price, change), f)
	case 2:
		return w8R(kp, fmt.Sprintf("O troco é %d centavos. Quantas moedas de 25 centavos são? (digite um número)", change), strconv.Itoa(change/25),
			fmt.Sprintf("\\(%d/25=%d\\) moedas de 25 centavos, com %d centavos sobrando.", change, change/25, change%25), f)
	default:
		return w8R(kp, fmt.Sprintf("Um item custa $%d.%02d e o troco é %d centavos. Quanto o cliente pagou, em centavos? (digite um número)", price/100, price%100, change), strconv.Itoa(paid),
			fmt.Sprintf("\\(%d+%d=%d\\) centavos.", price, change, paid), f)
	}
}
