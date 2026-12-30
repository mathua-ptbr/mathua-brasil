package calculus

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// calc2BridgeGen serves the calculus II concepts added by the content
// expansion. The kind selects the concept and KPOrdinal selects the lesson
// section.
type calc2BridgeGen struct{ kind string }

func (g *calc2BridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch g.kind {
	case "maclaurin":
		switch o {
		case 1:
			n := 3 + rand.Intn(5)
			return calcBridgeProblem(o,
				fmt.Sprintf("A série de Maclaurin para \\(e^x\\) tem coeficiente \\(1/n!\\). Qual é \\(n!\\) quando \\(n=%d\\)? (digite um número)", n),
				strconv.Itoa(calcFactorial(n)),
				fmt.Sprintf("O coeficiente é 1/%d!, e %d! = %d.", n, n, calcFactorial(n)),
				map[string]string{"kind": "factorial", "n": strconv.Itoa(n)})
		case 2:
			n := []int{3, 5, 7, 9, 11}[rand.Intn(5)]
			return calcBridgeProblem(o,
				fmt.Sprintf("Na série de Maclaurin para \\(\\sin x\\), o termo que contém \\(x^{%d}\\) tem denominador \\(n!\\). Qual é \\(n!\\)? (digite um número)", n),
				strconv.Itoa(calcFactorial(n)),
				fmt.Sprintf("As potências ímpares seguem os denominadores fatoriais, e %d! = %d.", n, calcFactorial(n)),
				map[string]string{"kind": "denominador-do-seno", "n": strconv.Itoa(n)})
		default:
			k := 1 + rand.Intn(6)
			v := 1 << k
			return calcBridgeProblem(o,
				fmt.Sprintf("Substitua \\(2x\\) em \\(1/(1-x)\\). Qual é o coeficiente de \\(x^{%d}\\) na série resultante? (digite um número)", k),
				strconv.Itoa(v),
				fmt.Sprintf("A série se torna a soma de (2x)^m, então o coeficiente de x^%d é 2^%d = %d.", k, k, v),
				map[string]string{"kind": "substitution", "k": strconv.Itoa(k)})
		}
	case "inverse_trig":
		switch o {
		case 1:
			h := rand.Intn(5) + 1
			k := 1 + rand.Intn(4)
			b := 2 * h
			c := h*h + k
			return calcBridgeProblem(o,
				fmt.Sprintf("Escreva \\(x^2+%dx+%d\\) como \\((x+h)^2+k\\). Qual é \\(k\\)? (digite um número)", b, c),
				strconv.Itoa(k),
				fmt.Sprintf("Um quadrado perfeito usa %d, então a constante se torna %d - %d = %d.", h, c, h*h, k),
				map[string]string{"kind": "completar-quadrado", "k": strconv.Itoa(k)})
		case 2:
			pairs := [][2]string{{"1/2", "30"}, {"\\sqrt{3}/2", "60"}, {"1/\\sqrt{2}", "45"}, {"0", "0"}, {"1", "90"}}
			p := pairs[rand.Intn(len(pairs))]
			return calcBridgeProblem(o,
				fmt.Sprintf("Usando \\(x=a\\sin\\theta\\), em qual ângulo \\(\\theta\\) em graus temos \\(x/a=%s\\)? (insira um número)", p[0]),
				p[1],
				fmt.Sprintf("O ângulo satisfaz \\(x/a=%s\\), então \\(\\theta\\) é %s graus.", p[0], p[1]),
				map[string]string{"kind": "angle", "angle": p[1]})
		default:
			as := []int{1, 2, 4, 5, 10}
			a := as[rand.Intn(len(as))]
			v := math.Pi / (4 * float64(a))
			return calcBridgeProblem(o,
				fmt.Sprintf("Calcule \\(\\int_0^{%d} \\frac{dx}{x^2+%d}\\) exatamente e insira o valor decimal. (insira um número)", a, a*a),
				calcBridgeDecimal(v),
				fmt.Sprintf("A integral é (1/a)arctan(x/a) calculada em a, que é igual a pi/(4a) = %s.", calcBridgeDecimal(v)),
				map[string]string{"kind": "arctan-definida", "a": strconv.Itoa(a)})
		}
	case "probability_density":
		switch o {
		case 1:
			bs := []int{2, 4, 5, 8, 10}
			b := bs[rand.Intn(len(bs))]
			v := 1 / float64(b)
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma densidade uniforme é constante no intervalo de 0 a %d e zero fora dele. Qual é a sua altura? (insira um decimal)", b),
				calcBridgeDecimal(v),
				fmt.Sprintf("A área deve ser um, então a altura é 1/%d = %s.", b, calcBridgeDecimal(v)),
				map[string]string{"kind": "altura-uniforme", "b": strconv.Itoa(b)})
		case 2:
			lam := 1 + rand.Intn(3)
			t := 1 + rand.Intn(2)
			v := math.Exp(-float64(lam) * float64(t))
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma densidade exponencial com taxa %d tem sobrevivência \\(P(X>t)=e^{-\\lambda t}\\). Qual é \\(P(X>%d)\\)? (insira um decimal arredondado para 4 casas)", lam, t),
				calcBridgeDecimal(v),
				fmt.Sprintf("Substitua a taxa e o tempo: e^(-%d*%d) = %s.", lam, t, calcBridgeDecimal(v)),
				map[string]string{"kind": "cauda-exponencial", "lambda": strconv.Itoa(lam), "t": strconv.Itoa(t)})
		default:
			type rule struct {
				k   int
				pct string
			}
			rules := []rule{{1, "68"}, {2, "95"}, {3, "99.7"}}
			r := rules[rand.Intn(len(rules))]
			outside := rand.Intn(2) == 1
			if outside {
				tails := map[int]string{1: "32", 2: "5", 3: "0.3"}
				return calcBridgeProblem(o,
					fmt.Sprintf("Uma distribuição normal segue a regra empírica. Qual porcentagem das observações está a mais de %d desvios padrão da média? (insira um número)", r.k),
					tails[r.k],
					fmt.Sprintf("A regra deixa 100 - %s = %s por cento fora de %d desvios padrão.", r.pct, tails[r.k], r.k),
					map[string]string{"kind": "empirica-fora", "k": strconv.Itoa(r.k)})
			}
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma distribuição normal segue a regra empírica. Qual porcentagem das observações está dentro de %d desvios padrão da média? (insira um número)", r.k),
				r.pct,
				fmt.Sprintf("A regra empírica dá %s por cento dentro de %d desvios padrão.", r.pct, r.k),
				map[string]string{"kind": "empirica-dentro", "k": strconv.Itoa(r.k)})
		}
	case "series_estimate":
		switch o {
		case 1:
			ns := []int{10, 20, 50, 100, 1000}
			n := ns[rand.Intn(len(ns))]
			v := 1 / float64(n)
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma série alternada tem termos de tamanho \\(1/n\\). Após somar até \\(n=%d\\), o resto é no máximo o próximo termo. Qual é esse limite? (insira um decimal)", n),
				calcBridgeDecimal(v),
				fmt.Sprintf("O próximo termo é 1/%d = %s, que limita o resto.", n+1, calcBridgeDecimal(1/float64(n+1))),
				map[string]string{"kind": "resto-alternada", "n": strconv.Itoa(n)})
		case 2:
			ns := []int{10, 20, 50, 100, 1000}
			n := ns[rand.Intn(len(ns))]
			v := 1 / float64(n)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para a p-série com \\(p=2\\), a cauda após \\(N=%d\\) é limitada superiormente por \\(1/N\\). Qual é esse limite superior? (insira um decimal)", n),
				calcBridgeDecimal(v),
				fmt.Sprintf("O teste da integral dá 1/N = 1/%d = %s como limite superior.", n, calcBridgeDecimal(v)),
				map[string]string{"kind": "resto-integral", "n": strconv.Itoa(n)})
		default:
			type tol struct {
				t string
				n int
			}
			tols := []tol{{"0.05", 4}, {"0.01", 5}, {"0.005", 5}, {"0.001", 6}, {"0.0001", 7}}
			x := tols[rand.Intn(len(tols))]
			return calcBridgeProblem(o,
				fmt.Sprintf("O resto de Taylor para \\(e^x\\) em \\(x=1\\) é limitado por \\(e/(n+1)!\\). Qual é o menor \\(n\\) que faz o limite ficar abaixo de %s? (insira um número)", x.t),
				strconv.Itoa(x.n),
				fmt.Sprintf("Calcule e/(n+1)! até que ele caia abaixo de %s pela primeira vez; o primeiro n assim é %d.", x.t, x.n),
				map[string]string{"kind": "termos-taylor", "n": strconv.Itoa(x.n)})
		}
	case "integral_log":
		switch o {
		case 1:
			ks := []int{2, 3, 4, 5, 10}
			k := ks[rand.Intn(len(ks))]
			v := 1 / float64(k)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\int \\frac{dx}{%dx}\\), a primitiva é \\(c\\ln|x|\\). Qual é \\(c\\)? (insira um decimal)", k),
				calcBridgeDecimal(v),
				fmt.Sprintf("Colocando a constante em evidência, obtém-se (1/%d) ln|x|, então c = %s.", k, calcBridgeDecimal(v)),
				map[string]string{"kind": "coeficiente-log", "k": strconv.Itoa(k)})
		case 2:
			n := 1 + rand.Intn(6)
			d := (n + 1) * (n + 1)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\int x^{%d}\\ln x\\,dx\\), o segundo termo é \\(-x^{%d}/d\\). Qual é \\(d\\)? (insira um número)", n, n+1),
				strconv.Itoa(d),
				fmt.Sprintf("A integração por partes dá denominador (n+1)^2 = %d^2 = %d.", n+1, d),
				map[string]string{"kind": "log-partes", "n": strconv.Itoa(n)})
		default:
			m := 1 + rand.Intn(6)
			v := 1 / float64(m+1)
			return calcBridgeProblem(o,
				fmt.Sprintf("Para \\(\\int \\frac{(\\ln x)^{%d}}{x}\\,dx\\), a primitiva é \\(c(\\ln x)^{%d}\\). Qual é \\(c\\)? (insira um decimal)", m, m+1),
				calcBridgeDecimal(v),
				fmt.Sprintf("A regra da potência em ln x dá coeficiente 1/(%d+1) = %s.", m, calcBridgeDecimal(v)),
				map[string]string{"kind": "log-potência", "m": strconv.Itoa(m)})
		}
	case "rationalizing":
		switch o {
		case 1:
			k := 2 + rand.Intn(5)
			return calcBridgeProblem(o,
				fmt.Sprintf("Substitua \\(t=\\sqrt[%d]{x+a}\\), então \\(x=t^{%d}-a\\). Qual é o expoente de \\(t\\) em \\(dx\\)? (digite um número)", k, k),
				strconv.Itoa(k-1),
				fmt.Sprintf("Derivar t^%d dá %d t^%d, então o expoente é %d.", k, k, k-1, k-1),
				map[string]string{"kind": "raiz-potência", "k": strconv.Itoa(k)})
		case 2:
			bs := []int{4, 9, 16, 25, 36}
			b := bs[rand.Intn(len(bs))]
			v := 2 * (int(math.Sqrt(float64(b))) - 1)
			return calcBridgeProblem(o,
				fmt.Sprintf("Calcule \\(\\int_1^{%d} \\frac{dx}{\\sqrt{x}}\\). (digite um número)", b),
				strconv.Itoa(v),
				fmt.Sprintf("A primitiva é 2 sqrt(x); em %d e 1 a diferença é %d.", b, v),
				map[string]string{"kind": "integral-sqrt", "b": strconv.Itoa(b)})
		default:
			bs := []int{1, 4, 9, 16, 25}
			b := bs[rand.Intn(len(bs))]
			u := math.Sqrt(float64(b))
			v := 2 * (u - math.Log(1+u))
			return calcBridgeProblem(o,
				fmt.Sprintf("Com \\(u=\\sqrt{x}\\), \\(\\int_0^{%d} \\frac{dx}{1+\\sqrt{x}}\\) se torna \\(\\int_0^{%d} \\frac{2u}{1+u}\\,du\\). Digite seu valor decimal. (digite um número)", b, int(u)),
				calcBridgeDecimal(v),
				fmt.Sprintf("A primitiva é 2(u - ln(1+u)); em u=%d isso é %s.", int(u), calcBridgeDecimal(v)),
				map[string]string{"kind": "definida-racionalizada", "b": strconv.Itoa(b)})
		}
	}
	return calcBridgeProblem(o, "Calcule a expressão. (insira um número)", "0", "A expressão resulta em zero.", nil)
}

func (g *calc2BridgeGen) String() string { return "calc2BridgeGen(" + g.kind + ")" }
