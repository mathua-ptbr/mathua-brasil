package calculus

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// calc1BridgeGen serves the single-variable calculus concepts added by the
// content expansion. The kind selects the concept and KPOrdinal selects the
// lesson section.
type calc1BridgeGen struct{ kind string }

func (g *calc1BridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := calcBridgeOrdinal(ctx)
	switch g.kind {
	case "integral_properties":
		return integralPropertiesProblem(o)
	case "deriv_definition":
		return derivDefinitionProblem(o)
	case "initial_value":
		return initialValueProblem(o)
	case "deriv_rate":
		return derivativeRateProblem(o)
	case "graph_reading":
		return graphReadingProblem(o)
	case "integral_symmetry":
		return integralSymmetryProblem(o)
	case "limit_trig":
		return trigLimitProblem(o)
	}
	return calcBridgeProblem(o, "Calcule a expressão. (insira um número)", "0", "A expressão resulta em zero.", nil)
}

func integralPropertiesProblem(o int) generator.Problem {
	a := 1 + rand.Intn(4)
	b := a + 2 + rand.Intn(5)
	switch o {
	case 1:
		c := 2 + rand.Intn(4)
		d := 2 + rand.Intn(4)
		fv := 2 + rand.Intn(8)
		gv := 2 + rand.Intn(8)
		ans := c*fv + d*gv
		return calcBridgeProblem(o,
			fmt.Sprintf("Para uma função f, a integral de %d a %d é %d. Para uma função g no mesmo intervalo a integral é %d. Qual é a integral de %df + %dg nesse intervalo? (insira um número)", a, b, fv, gv, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A linearidade dá %d vezes %d mais %d vezes %d, que é %d.", c, fv, d, gv, ans),
			map[string]string{"kind": "linearity"})
	case 2:
		c := b + 2 + rand.Intn(4)
		part := 3 + rand.Intn(15)
		whole := part + 3 + rand.Intn(15)
		return calcBridgeProblem(o,
			fmt.Sprintf("A integral de f de %d a %d é %d e a integral de %d a %d é %d. Qual é a integral de %d a %d? (insira um número)", a, b, part, b, c, whole, a, c),
			strconv.Itoa(part+whole),
			fmt.Sprintf("A aditividade de intervalos dá %d + %d = %d.", part, whole, part+whole),
			map[string]string{"kind": "additivity"})
	default:
		even := 2 * (1 + rand.Intn(9))
		if rand.Intn(2) == 0 {
			return calcBridgeProblem(o,
				fmt.Sprintf("Uma função f é par e sua integral de -%d a %d é %d. Qual é sua integral de 0 a %d? (insira um número)", a, a, even, a),
				strconv.Itoa(even/2),
				fmt.Sprintf("A metade direita carrega metade da integral simétrica, então a resposta é %d.", even/2),
				map[string]string{"kind": "par"})
		}
		c := 2 + rand.Intn(5)
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função f é par com integral de 0 a %d igual a %d. Qual é a integral de %df de -%d a %d? (insira um número)", a, even/2, c, a, a),
			strconv.Itoa(c*even),
			fmt.Sprintf("A integral simétrica de f é %d, e a constante a multiplica por %d para dar %d.", even, c, c*even),
			map[string]string{"kind": "par-escalonada"})
	}
}

func derivDefinitionProblem(o int) generator.Problem {
	a := 1 + rand.Intn(6)
	switch o {
	case 1:
		return calcBridgeProblem(o,
			fmt.Sprintf("Use a definição de limite para encontrar a derivada de f(x)=x^2 em x=%d. (insira um número)", a),
			strconv.Itoa(2*a),
			fmt.Sprintf("O quociente de diferenças simplifica para 2x+h, e quando h tende a zero ele se torna 2x. Em x=%d isso é %d.", a, 2*a),
			map[string]string{"x": strconv.Itoa(a)})
	case 2:
		return calcBridgeProblem(o,
			fmt.Sprintf("Use a definição de limite para encontrar a derivada de f(x)=x^3 em x=%d. (insira um número)", a),
			strconv.Itoa(3*a*a),
			fmt.Sprintf("O quociente de diferenças simplifica para 3x^2+3xh+h^2, cujo limite é 3x^2. Em x=%d isso é %d.", a, 3*a*a),
			map[string]string{"x": strconv.Itoa(a)})
	default:
		k := 2 + rand.Intn(4)
		return calcBridgeProblem(o,
			fmt.Sprintf("Use a definição de limite para encontrar a derivada de f(x)=%dx^2 em x=%d. (insira um número)", k, a),
			strconv.Itoa(2*k*a),
			fmt.Sprintf("A derivada é %dx, e em x=%d ela é igual a %d.", 2*k, a, 2*k*a),
			map[string]string{"x": strconv.Itoa(a), "k": strconv.Itoa(k)})
	}
}

func initialValueProblem(o int) generator.Problem {
	c := rand.Intn(7) - 3
	switch o {
	case 1:
		k := 2 + rand.Intn(6)
		n := 1 + rand.Intn(6)
		ans := k*n + c
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função satisfaz f'(x)=%d e f(0)=%d. Qual é f(%d)? (insira um número)", k, c, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A primitiva é %dx mais a constante. Usando f(0)=%d obtemos f(x)=%dx%+d, então f(%d)=%d.", k, c, k, c, n, ans),
			map[string]string{"kind": "taxa-constante"})
	case 2:
		n := 1 + rand.Intn(4)
		q := 1 + rand.Intn(4)
		a := q * (n + 1)
		ans := q + c
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função satisfaz f'(x)=%dx^%d e f(0)=%d. Qual é f(1)? (insira um número)", a, n, c),
			strconv.Itoa(ans),
			fmt.Sprintf("A primitiva é %dx^%d mais a constante. Com f(0)=%d, f(1)=%d.", q, n+1, c, ans),
			map[string]string{"kind": "power"})
	default:
		k := 2 * (1 + rand.Intn(3))
		p := rand.Intn(7) - 3
		t := 1 + rand.Intn(4)
		ans := k*t*t/2 + p*t + c
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função satisfaz f''(x)=%d, f'(0)=%d e f(0)=%d. Qual é f(%d)? (insira um número)", k, p, c, t),
			strconv.Itoa(ans),
			fmt.Sprintf("Integrando duas vezes obtemos f(x)=%dx^2/2%+dx%+d. Em x=%d o valor é %d.", k, p, c, t, ans),
			map[string]string{"kind": "segunda-ordem"})
	}
}

func derivativeRateProblem(o int) generator.Problem {
	a := 1 + rand.Intn(5)
	b := a + 1 + rand.Intn(5)
	switch o {
	case 1:
		return calcBridgeProblem(o,
			fmt.Sprintf("Qual é a taxa de variação média de f(x)=x^2 no intervalo [%d,%d]? (insira um número)", a, b),
			strconv.Itoa(a+b),
			fmt.Sprintf("A taxa média é (b^2-a^2)/(b-a)=a+b, que é %d.", a+b),
			map[string]string{"kind": "average"})
	case 2:
		return calcBridgeProblem(o,
			fmt.Sprintf("Qual é a taxa de variação instantânea de f(x)=x^2 em x=%d? (insira um número)", a),
			strconv.Itoa(2*a),
			fmt.Sprintf("A derivada é 2x, então em x=%d a taxa é %d.", a, 2*a),
			map[string]string{"kind": "instantaneous"})
	default:
		k := 1 + rand.Intn(4)
		v := 2 + rand.Intn(6)
		t := 1 + rand.Intn(4)
		ans := 2*k*t + v
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma partícula tem posição s(t)=%dt^2+%dt. Qual é sua velocidade em t=%d? (insira um número)", k, v, t),
			strconv.Itoa(ans),
			fmt.Sprintf("A velocidade é a derivada %dt+%d. Em t=%d ela é %d.", 2*k, v, t, ans),
			map[string]string{"kind": "velocity"})
	}
}

func graphReadingProblem(o int) generator.Problem {
	switch o {
	case 1:
		b := rand.Intn(9) - 4
		c := rand.Intn(9) - 4
		return calcBridgeProblem(o,
			fmt.Sprintf("O gráfico de f(x)=x^2%+dx%+d tem uma tangente em x=0. Qual é o coeficiente angular dessa tangente? (insira um número)", b, c),
			strconv.Itoa(b),
			fmt.Sprintf("A derivada é 2x%+d, e em x=0 o coeficiente angular é %d.", b, b),
			map[string]string{"kind": "tangente-em-zero"})
	case 2:
		k := 1 + rand.Intn(5)
		return calcBridgeProblem(o,
			fmt.Sprintf("O gráfico de f' cruza o eixo x em %d pontos distintos e muda de sinal em cada um deles. Quantos pontos de inflexão tem o gráfico de f? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("Cada mudança de sinal de f' produz um ponto de inflexão de f, então há %d.", k),
			map[string]string{"kind": "pontos-de-inflexão"})
	default:
		n := 5
		signs := make([]string, n)
		for i := range signs {
			if rand.Intn(2) == 0 {
				signs[i] = "+"
			} else {
				signs[i] = "-"
			}
		}
		maxima := 0
		for i := 1; i < n; i++ {
			if signs[i-1] == "+" && signs[i] == "-" {
				maxima++
			}
		}
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma derivada muda de sinal ao longo de cinco intervalos consecutivos na ordem %s. Quantos máximos locais a função tem? (digite um número)", strings.Join(signs, " ")),
			strconv.Itoa(maxima),
			fmt.Sprintf("Um máximo local exige uma mudança de positivo para negativo. A ordem dada tem %d dessas mudanças.", maxima),
			map[string]string{"kind": "quadro-de-sinais"})
	}
}

func integralSymmetryProblem(o int) generator.Problem {
	a := 1 + rand.Intn(5)
	switch o {
	case 1:
		k := 1 + rand.Intn(9)
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função par f tem integral de -%d a %d igual a %d. Qual é a sua integral de 0 a %d? (digite um número)", a, a, 2*k, a),
			strconv.Itoa(k),
			fmt.Sprintf("Para uma função par, a integral simétrica é o dobro da meia integral, então a resposta é %d.", k),
			map[string]string{"kind": "par"})
	case 2:
		names := []string{"x^3", "x^5", "sin(x)", "tan(x)", "x cos(x)"}
		name := names[rand.Intn(len(names))]
		return calcBridgeProblem(o,
			fmt.Sprintf("Qual é a integral da função ímpar %s de -%d a %d? (digite um número)", name, a, a),
			"0",
			"As áreas com sinal dos dois lados se cancelam porque a função é ímpar.",
			map[string]string{"kind": "ímpar"})
	default:
		c := 2 + rand.Intn(5)
		e := 1 + rand.Intn(8)
		return calcBridgeProblem(o,
			fmt.Sprintf("Uma função par f tem integral de 0 a %d igual a %d. Qual é a integral de %df de -%d a %d? (digite um número)", a, e, c, a, a),
			strconv.Itoa(2*c*e),
			fmt.Sprintf("A integral simétrica de f é %d, e multiplicar por %d dá %d.", 2*e, c, 2*c*e),
			map[string]string{"kind": "par-escalonada"})
	}
}

func trigLimitProblem(o int) generator.Problem {
	k := 2 + rand.Intn(8)
	switch o {
	case 1:
		return calcBridgeProblem(o,
			fmt.Sprintf("Calcule o limite de sin(%dx)/x quando x tende a 0. (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("O seno de %dx dividido por x tende a %d.", k, k),
			map[string]string{"kind": "sine"})
	case 2:
		m := 2 + rand.Intn(4)
		ans := calcBridgeDecimal(float64(k) / float64(m))
		return calcBridgeProblem(o,
			fmt.Sprintf("Calcule o limite de sin(%dx)/(%dx) quando x tende a 0. (digite um decimal)", k, m),
			ans,
			fmt.Sprintf("O limite é a razão dos coeficientes, %d/%d = %s.", k, m, ans),
			map[string]string{"kind": "seno-escalonado"})
	default:
		if rand.Intn(2) == 0 {
			return calcBridgeProblem(o,
				fmt.Sprintf("Calcule o limite de tan(%dx)/x quando x tende a 0. (digite um número)", k),
				strconv.Itoa(k),
				fmt.Sprintf("A tangente de %dx dividida por x tem o mesmo limite que o seno, ou seja, %d.", k, k),
				map[string]string{"kind": "tangent"})
		}
		ans := calcBridgeDecimal(float64(k*k) / 2)
		return calcBridgeProblem(o,
			fmt.Sprintf("Calcule o limite de (1-cos(%dx))/x^2 quando x tende a 0. (digite um decimal)", k),
			ans,
			fmt.Sprintf("O limite é %d ao quadrado dividido por dois, que é %s.", k, ans),
			map[string]string{"kind": "cosine"})
	}
}

func (g *calc1BridgeGen) String() string { return "calc1BridgeGen(" + g.kind + ")" }
