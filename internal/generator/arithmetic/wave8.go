package arithmetic

// Wave 8 arithmetic: the first three review concepts. Every answer is an
// integer and every operand is published in Facts so wave8_test.go can
// recompute it independently.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave8(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"arith.place.binary":          "binary",
		"arith.ops.making_ten":        "making_ten",
		"arith.mult.partial_products": "partial_products",
	} {
		reg.Register(id, &w8ArithGen{kind: kind})
	}
}

type w8ArithGen struct{ kind string }

func (g *w8ArithGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "binary":
		return w8Binary(kp)
	case "making_ten":
		return w8MakingTen(kp)
	case "partial_products":
		return w8PartialProducts(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w8A(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w8AI(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w8AR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w8BinaryString(n int) string {
	if n == 0 {
		return "0"
	}
	var b strings.Builder
	// Build from the highest power down.
	start := 1
	for start<<1 <= n {
		start <<= 1
	}
	for p := start; p > 0; p >>= 1 {
		if n&p != 0 {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}

func w8Binary(kp int) generator.Problem {
	switch kp {

	case 1:
		// Converting a numeral (4-bit range: place values 1, 2, 4, 8)
		n := w8AR(3, 15)
		bin := w8BinaryString(n)
		f := map[string]string{"binary": bin}
		w8AI(f, "n", n)

		var steps []string
		var values []string
		for power, m := 0, n; m > 0; power, m = power+1, m>>1 {
			bit := m & 1
			val := bit * (1 << power)
			steps = append(steps, fmt.Sprintf("\\(%d \\times 2^{%d} = %d\\)", bit, power, val))
			values = append(values, strconv.Itoa(val))
		}

		explanation := fmt.Sprintf(
			"Lendo da direita para a esquerda: %s. Somando os resultados obtém-se \\(%s = %d\\).",
			strings.Join(steps, ", "),
			strings.Join(values, " + "),
			n,
		)

		return w8A(
			kp,
			fmt.Sprintf("Qual é o numeral binário \\(%s_2\\) em decimal? (digite um número)", bin),
			strconv.Itoa(n),
			explanation,
			f,
		)

	case 2:
		// Powers of two as places (up to 5-bit range: powers 1, 2, 4, 8, 16)
		n := w8AR(5, 31)
		bin := w8BinaryString(n)
		f := map[string]string{"binary": bin}
		w8AI(f, "n", n)

		p := 1
		var seq []string
		for p <= n {
			seq = append(seq, strconv.Itoa(p))
			p <<= 1
		}
		ans := p >> 1
		seq = append(seq, strconv.Itoa(p))
		w8AI(f, "power", ans)

		explanation := fmt.Sprintf(
			"Dobre 1 repetidamente: \\(%s\\). Como \\(%d \\le %d\\) e \\(%d > %d\\), a maior potência de dois é %d.",
			strings.Join(seq, ", "),
			ans, n, p, n, ans,
		)

		return w8A(
			kp,
			fmt.Sprintf("Qual é a maior potência de dois que é no máximo %d? (digite um número)", n),
			strconv.Itoa(ans),
			explanation,
			f,
		)

	default:
		// Counting one bits (up to 5-bit range)
		n := w8AR(5, 31)
		bin := w8BinaryString(n)
		f := map[string]string{"binary": bin}
		w8AI(f, "n", n)

		bits := 0
		var divSteps []string
		for m := n; m > 0; m >>= 1 {
			rem := m & 1
			bits += rem
			divSteps = append(divSteps, fmt.Sprintf("\\(%d \\div 2 = %d\\) resto %d", m, m>>1, rem))
		}
		w8AI(f, "ones", bits)

		explanation := fmt.Sprintf(
			"Divida pela metade repetidamente: %s. Lendo os restos de baixo para cima obtém-se \\(%s_2\\), que tem %d uns.",
			strings.Join(divSteps, "; "),
			bin,
			bits,
		)

		return w8A(
			kp,
			fmt.Sprintf("Quantos bits 1 há na expansão binária de %d? (digite um número)", n),
			strconv.Itoa(bits),
			explanation,
			f,
		)
	}
}

func w8MakingTen(kp int) generator.Problem {
	a := w8AR(1, 10)
	b := w8AR(11-a, 18)
	f := map[string]string{}
	w8AI(f, "a", a)
	w8AI(f, "b", b)
	switch kp {
	case 1:
		return w8A(kp, fmt.Sprintf("Quanto falta a %d para chegar a 10? (digite um número)", a), strconv.Itoa(10-a),
			fmt.Sprintf("A parcela que falta é \\(10-%d=%d\\).", a, 10-a), f)
	case 2:
		return w8A(kp, fmt.Sprintf("Quanto é \\(%d+%d\\)? (digite um número)", a, b), strconv.Itoa(a+b),
			fmt.Sprintf("Faça dez primeiro: \\(%d+%d=10\\), depois some o restante \\(%d-%d=%d\\). O total é %d.", a, 10-a, b, 10-a, b-(10-a), a+b), f)
	default:
		return w8A(kp, fmt.Sprintf("Depois de fazer dez a partir de %d, quanto de %d resta acima de dez? (digite um número)", a, b), strconv.Itoa(a+b-10),
			fmt.Sprintf("A quantidade acima de dez é \\(%d+%d-10=%d\\).", a, b, a+b-10), f)
	}
}

func w8PartialProducts(kp int) generator.Problem {
	t := w8AR(1, 8)
	u := w8AR(1, 9)
	v := w8AR(1, 8)
	w := w8AR(1, 9)
	a := 10*t + u
	b := 10*v + w
	f := map[string]string{}
	w8AI(f, "a", a)
	w8AI(f, "b", b)
	w8AI(f, "t", t)
	w8AI(f, "u", u)
	w8AI(f, "v", v)
	w8AI(f, "w", w)
	switch kp {
	case 1:
		return w8A(kp, fmt.Sprintf("Para \\(%d\\times%d\\), decomponha apenas %d em %d0 + %d. Qual é o produto parcial das dezenas \\(%d0\\times%d\\)? (digite um número)", a, b, a, t, u, t, b), strconv.Itoa(10*t*b),
			fmt.Sprintf("Apenas %d se decompõe: sua parte das dezenas é %d0, enquanto %d permanece inteiro, então \\(%d0\\times%d=%d\\).", a, t, b, t, b, 10*t*b), f)
	case 2:
		return w8A(kp, fmt.Sprintf("Para \\(%d\\times%d\\), qual é o produto parcial das unidades \\(%d\\times%d\\)? (digite um número)", a, b, u, b), strconv.Itoa(u*b),
			fmt.Sprintf("O algarismo das unidades de %d é %d, então o produto parcial é \\(%d\\times%d=%d\\).", a, u, u, b, u*b), f)
	default:
		return w8A(kp, fmt.Sprintf("Quanto é \\(%d\\times%d\\)? (digite um número)", a, b), strconv.Itoa(a*b),
			fmt.Sprintf("Some os produtos parciais: \\(%d0\\times%d=%d\\) e \\(%d\\times%d=%d\\), obtendo %d.", t, b, 10*t*b, u, b, u*b, a*b), f)
	}
}
