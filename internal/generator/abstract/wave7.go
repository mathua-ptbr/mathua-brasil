package abstract

// Wave 7 abstract algebra, first batch: semidirect products, group
// representations, symmetric polynomials and Ext/Tor. Every answer is an
// integer computed from published facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerWave7(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"abstract.group.semidirect":   "semidirect",
		"abstract.rep.representation": "representation",
		"abstract.poly.symmetric":     "symmetric",
		"abstract.structures.ext":     "ext",
	} {
		reg.Register(id, &w7AbstractGen{kind: kind})
	}
}

type w7AbstractGen struct{ kind string }

func (g *w7AbstractGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "semidirect":
		return w7Semidirect(kp)
	case "representation":
		return w7Representation(kp)
	case "symmetric":
		return w7Symmetric(kp)
	case "ext":
		return w7Ext(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7A(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w7AI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w7AR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w7APhi(n int) int {
	c := 0
	for k := 1; k <= n; k++ {
		if mathutil.GCD(k, n) == 1 {
			c++
		}
	}
	return c
}

func w7Semidirect(kp int) generator.Problem {
	primes := []int{3, 5, 7, 11}
	n := primes[rand.Intn(len(primes))]
	f := map[string]string{}
	w7AI(f, "n", n)
	switch kp {
	case 1:
		n = w7AR(3, 15)
		w7AI(f, "n", n)
		return w7A(kp, fmt.Sprintf("Sejam \\(N=C_{%d}\\) e \\(H=C_2\\), com \\(H\\) agindo por inversão. Qual é \\(|N\\rtimes H|\\)?", n), strconv.Itoa(2*n),
			fmt.Sprintf("O produto semidireto tem \\(|N||H|=%d\\cdot2=%d\\) elementos.", n, 2*n), f)
	case 2:
		a := w7AR(0, n-1)
		b := w7AR(0, n-1)
		h1 := rand.Intn(2)
		h2 := rand.Intn(2)
		w7AI(f, "a", a)
		w7AI(f, "b", b)
		w7AI(f, "h1", h1)
		w7AI(f, "h2", h2)
		comp := (a + b) % n
		if h1 == 1 {
			comp = (a - b + n) % n
		}
		return w7A(kp, fmt.Sprintf("Em \\(C_{%d}\\rtimes C_2\\) com ação por inversão, multiplique \\((a,h_1)=(%d,%d)\\) por \\((b,h_2)=(%d,%d)\\). Qual é a componente em \\(N\\) do produto?", n, a, h1, b, h2), strconv.Itoa(comp),
			fmt.Sprintf("O produto é \\((a+(-1)^{h_1}b,h_1+h_2)\\). A componente em \\(N\\) é %d.", comp), f)
	default:
		n = w7AR(3, 15)
		w7AI(f, "n", n)
		fixed := 1
		if n%2 == 0 {
			fixed = 2
		}
		return w7A(kp, fmt.Sprintf("O grupo \\(C_2\\) age sobre \\(C_{%d}\\) por inversão. Quantos elementos de \\(C_{%d}\\) são fixados pela inversão?", n, n), strconv.Itoa(fixed),
			fmt.Sprintf("Resolva \\(-x=x\\pmod{%d}\\), equivalentemente \\(2x=0\\). O número de soluções é \\(\\gcd(2,%d)=%d\\).", n, n, fixed), f)
	}
}

func w7Representation(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w7AR(2, 12)
		w7AI(f, "order", n)
		return w7A(kp, fmt.Sprintf("A representação regular de um grupo finito de ordem %d age sobre a álgebra do grupo. Qual é o seu grau?", n), strconv.Itoa(n),
			"A representação regular age sobre um espaço vetorial com um elemento de base por elemento do grupo, então seu grau é a ordem do grupo.", f)
	case 2:
		a, b, c := w7AR(1, 5), w7AR(1, 5), w7AR(1, 5)
		w7AI(f, "a", a)
		w7AI(f, "b", b)
		w7AI(f, "c", c)
		return w7A(kp, fmt.Sprintf("Uma representação é a soma direta de três representações de graus %d, %d e %d. Qual é o caráter da soma direta na identidade?", a, b, c), strconv.Itoa(a+b+c),
			"O caráter na identidade é o grau, e os graus se somam na soma direta.", f)
	default:
		n := w7AR(3, 15)
		w7AI(f, "n", n)
		return w7A(kp, fmt.Sprintf("Na representação de permutação natural de \\(S_{%d}\\) sobre %d pontos, qual é o valor do caráter em uma transposição?", n, n), strconv.Itoa(n-2),
			fmt.Sprintf("Uma transposição fixa %d pontos e troca dois, então o caráter da permutação é %d.", n-2, n-2), f)
	}
}

func w7Symmetric(kp int) generator.Problem {
	a := w7AR(-4, 4)
	b := w7AR(-4, 4)
	c := w7AR(-4, 4)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)}
	switch kp {
	case 1:
		ans := a*b + a*c + b*c
		return w7A(kp, fmt.Sprintf("Para as variáveis \\(a=%d\\), \\(b=%d\\) e \\(c=%d\\), qual é o polinômio simétrico elementar \\(e_2=ab+ac+bc\\)?", a, b, c), strconv.Itoa(ans),
			fmt.Sprintf("Os produtos dois a dois são %d, %d e %d; a soma deles é %d.", a*b, a*c, b*c, ans), f)
	case 2:
		ans := a*a + b*b + c*c
		return w7A(kp, fmt.Sprintf("Para \\(a=%d\\), \\(b=%d\\) e \\(c=%d\\), qual é a soma de potências \\(p_2=a^2+b^2+c^2\\)?", a, b, c), strconv.Itoa(ans),
			fmt.Sprintf("Os quadrados são %d, %d e %d; a soma deles é %d.", a*a, b*b, c*c, ans), f)
	default:
		ans := a * b * c
		return w7A(kp, fmt.Sprintf("Para \\(a=%d\\), \\(b=%d\\) e \\(c=%d\\), qual é \\(e_3=abc\\)?", a, b, c), strconv.Itoa(ans),
			fmt.Sprintf("O produto é \\((%d)(%d)(%d)=%d\\).", a, b, c, ans), f)
	}
}

func w7Ext(kp int) generator.Problem {
	m := w7AR(2, 9)
	n := w7AR(2, 9)
	f := map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		ans := mathutil.GCD(m, n)
		return w7A(kp, fmt.Sprintf("Sobre \\(\\mathbb{Z}\\), qual é o tamanho de \\(\\operatorname{Ext}^1(\\mathbb{Z}/%d\\mathbb{Z},\\mathbb{Z}/%d\\mathbb{Z})\\)?", m, n), strconv.Itoa(ans),
			fmt.Sprintf("O grupo Ext é cíclico de ordem \\(\\gcd(%d,%d)=%d\\).", m, n, ans), f)
	case 2:
		ans := mathutil.GCD(m, n)
		return w7A(kp, fmt.Sprintf("Sobre \\(\\mathbb{Z}\\), qual é o tamanho de \\(\\operatorname{Tor}_1(\\mathbb{Z}/%d\\mathbb{Z},\\mathbb{Z}/%d\\mathbb{Z})\\)?", m, n), strconv.Itoa(ans),
			fmt.Sprintf("O grupo Tor é cíclico de ordem \\(\\gcd(%d,%d)=%d\\).", m, n, ans), f)
	default:
		a, b := w7AR(1, 6), w7AR(1, 6)
		f["dimA"] = strconv.Itoa(a)
		f["dimC"] = strconv.Itoa(b)
		return w7A(kp, fmt.Sprintf("Para uma sequência exata curta \\(0\\to A\\to B\\to C\\to 0\\) de espaços vetoriais com \\(\\dim A=%d\\) e \\(\\dim C=%d\\), qual é \\(\\dim B\\)?", a, b), strconv.Itoa(a+b),
			"As dimensões se somam em uma sequência exata curta de espaços vetoriais.", f)
	}
}
