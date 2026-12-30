package numerical

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func numKP(ctx generator.GeneratorContext) int {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = rand.Intn(3) + 1
	}
	return kp
}

// ---------------------------------------------------------------------------
// Aitken acceleration
// ---------------------------------------------------------------------------

type aitkenGen struct{}

func (g *aitkenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	a := rand.Intn(6) + 1
	b := 4 * (rand.Intn(3) + 1)
	x0, x1, x2 := a+b, a+b/2, a+b/4

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = a
		question = fmt.Sprintf("Três iterados são \\(x_0 = %d\\), \\(x_1 = %d\\) e \\(x_2 = %d\\). Qual limite o método Δ² de Aitken estima? (digite um número)", x0, x1, x2)
		explanation = fmt.Sprintf("Os erros diminuem por um fator de 1/2, então a aceleração de Aitken remove a cauda geométrica e dá \\(x_0 - (Δx_0)^2/Δ^2x_0 = %d\\).", a)
	case 2:
		answer = b
		question = fmt.Sprintf("Três iterados são \\(x_0 = %d\\), \\(x_1 = %d\\) e \\(x_2 = %d\\). O método de Aitken estima o limite %d. De quanto ele corrige \\(x_0\\)? (digite um número)", x0, x1, x2, a)
		explanation = fmt.Sprintf("A estimativa é %d, então a correção a partir de \\(x_0 = %d\\) é %d.", a, x0, b)
	default:
		answer = b / 4
		question = fmt.Sprintf("Para os iterados \\(x_0 = %d\\), \\(x_1 = %d\\) e \\(x_2 = %d\\), qual é \\(Δ^2x_0 = x_2 - 2x_1 + x_0\\)? (digite um número)", x0, x1, x2)
		explanation = fmt.Sprintf("\\(Δ^2x_0 = %d - 2(%d) + %d = %d\\).", x2, x1, x0, b/4)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1), "x2": strconv.Itoa(x2), "limit": strconv.Itoa(a)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Muller's method
// ---------------------------------------------------------------------------

type mullerGen struct{}

func (g *mullerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	y1 := rand.Intn(7) - 3
	u := rand.Intn(4) + 1
	w := rand.Intn(3) - 1
	v := u + 2*w
	if u == v {
		v = u + 2
	}
	y0, y2 := y1+u, y1+v
	aa := (y0 + y2 - 2*y1) / 2
	bb := (y2 - y0) / 2
	cc := y1

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = aa
		question = fmt.Sprintf("O método de Muller ajusta uma quadrática passando por \\((-1, %d)\\), \\((0, %d)\\) e \\((1, %d)\\). Qual é seu coeficiente líder? (digite um número)", y0, y1, y2)
		explanation = fmt.Sprintf("Escreva a quadrática como \\(ax^2 + bx + c\\). A partir dos três valores, \\(a = (%d + %d - 2·%d)/2 = %d\\).", y0, y2, y1, aa)
	case 2:
		answer = 4*aa + 2*bb + cc
		question = fmt.Sprintf("O método de Muller ajusta uma quadrática passando por \\((-1, %d)\\), \\((0, %d)\\) e \\((1, %d)\\). Qual é o valor dessa quadrática em x = 2? (digite um número)", y0, y1, y2)
		explanation = fmt.Sprintf("A quadrática é \\(%dx^2%s + %d\\). Em \\(x = 2\\) ela vale %d.", aa, signedXTerm(bb), cc, answer)
	default:
		answer = bb*bb - 4*aa*cc
		question = fmt.Sprintf("O método de Muller ajusta uma quadrática passando por \\((-1, %d)\\), \\((0, %d)\\) e \\((1, %d)\\). Qual é seu discriminante? (digite um número)", y0, y1, y2)
		explanation = fmt.Sprintf("A quadrática é \\(%dx^2%s + %d\\), então o discriminante é \\(%d^2 - 4(%d)(%d) = %d\\).", aa, signedXTerm(bb), cc, bb, aa, cc, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(aa), "b": strconv.Itoa(bb), "c": strconv.Itoa(cc)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Barycentric interpolation
// ---------------------------------------------------------------------------

type barycentricGen struct{}

func (g *barycentricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	n := rand.Intn(7) + 2 // 2..8
	k := rand.Intn(n + 1)
	ys := make([]int, n+1)
	for i := range ys {
		ys[i] = rand.Intn(9) + 1
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = factorial(k) * factorial(n-k)
		question = fmt.Sprintf("A interpolação usa os nós igualmente espaçados \\(x_i = i\\) para i = 0, 1, ..., %d. Qual é o valor absoluto do denominador no peso baricêntrico para o nó %d? (digite um número)", n, k)
		explanation = fmt.Sprintf("O peso é \\(1/∏_{j≠%d}(x_%d - x_j)\\). Para nós igualmente espaçados, seu denominador absoluto é \\(%d!·%d! = %d\\).", k, k, k, n-k, answer)
	case 2:
		answer = ys[k]
		question = fmt.Sprintf("A interpolação baricêntrica usa os nós 0, 1, ..., %d com valores %s. Que valor o interpolante assume no nó %d? (digite um número)", n, intList(ys), k)
		explanation = fmt.Sprintf("Um interpolante passa por todos os pontos de dados, então em \\(x_%d = %d\\) seu valor é exatamente %d.", k, k, ys[k])
	default:
		answer = n + 1
		question = fmt.Sprintf("Quantos nós de interpolação são necessários para determinar unicamente um polinômio de grau %d? (digite um número)", n)
		explanation = fmt.Sprintf("Um polinômio de grau %d tem %d coeficientes, então precisa de %d nós.", n, n+1, n+1)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k), "value": strconv.Itoa(ys[k])},
		KPOrdinal:   kp,
	}
}

func factorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func intList(nums []int) string {
	var out strings.Builder
	for i, n := range nums {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(strconv.Itoa(n))
	}
	return out.String()
}

// ---------------------------------------------------------------------------
// Runge phenomenon
// ---------------------------------------------------------------------------

type rungeGen struct{}

func (g *rungeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	n := rand.Intn(9) + 4 // 4..12

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = n + 1
		question = fmt.Sprintf("O exemplo de Runge usa %d subintervalos igualmente espaçados em [-1, 1]. Quantos nós de interpolação existem? (digite um número)", n)
		explanation = fmt.Sprintf("Cada subintervalo contribui com um novo nó após o primeiro, então %d subintervalos fornecem %d nós.", n, n+1)
	case 2:
		answer = n - 1
		question = fmt.Sprintf("Um polinômio interpolador usa %d nós igualmente espaçados em [-1, 1], incluindo ambos os extremos. Quantos nós ficam estritamente dentro do intervalo? (digite um número)", n+1)
		explanation = fmt.Sprintf("Os dois extremos são excluídos, restando \\(%d - 2 = %d\\) nós interiores.", n+1, n-1)
	default:
		answer = 1
		question = fmt.Sprintf("Para a função de Runge em [-1, 1] com %d nós igualmente espaçados, o erro de interpolação oscila mais fortemente perto de qual local? Digite 1 para os extremos e 0 para o centro.", n+1)
		explanation = "Nós igualmente espaçados se agrupam perto do centro e deixam os extremos mal resolvidos, então as maiores oscilações aparecem perto dos extremos."
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"nodes": strconv.Itoa(n + 1), "intervals": strconv.Itoa(n)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Piecewise linear interpolation
// ---------------------------------------------------------------------------

type piecewiseLinearGen struct{}

func (g *piecewiseLinearGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	x0 := rand.Intn(5)
	step := 2 * (rand.Intn(3) + 1)
	x1 := x0 + step
	y0 := rand.Intn(9) - 4
	j := rand.Intn(7) - 3
	y1 := y0 + step*j

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = y0 + step*j/2
		question = fmt.Sprintf("Um interpolante linear por partes passa por \\((%d, %d)\\) e \\((%d, %d)\\). Qual é seu valor no ponto médio x = %d? (digite um número)", x0, y0, x1, y1, x0+step/2)
		explanation = fmt.Sprintf("O valor no ponto médio é a média dos valores nos extremos: \\((%d + %d)/2 = %d\\).", y0, y1, answer)
	case 2:
		answer = j
		question = fmt.Sprintf("Um interpolante linear por partes passa por \\((%d, %d)\\) e \\((%d, %d)\\). Qual é sua inclinação nesse intervalo? (digite um número)", x0, y0, x1, y1)
		explanation = fmt.Sprintf("A inclinação é \\((%d - (%d))/(%d - %d) = %d\\).", y1, y0, x1, x0, j)
	default:
		answer = x0
		question = fmt.Sprintf("Um interpolante linear por partes tem nós em x = %d e x = %d. Um ponto de consulta x = %d fica entre eles. Qual é o extremo esquerdo de seu intervalo? (digite um número)", x0, x1, x0+1)
		explanation = fmt.Sprintf("O ponto %d está em \\([%d, %d]\\), então o extremo esquerdo é %d.", x0+1, x0, x1, x0)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1), "y0": strconv.Itoa(y0), "y1": strconv.Itoa(y1)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Boole's rule
// ---------------------------------------------------------------------------

type booleGen struct{}

func (g *booleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	f := make([]int, 5)
	for i := range f {
		f[i] = rand.Intn(10)
	}
	weighted := 7*f[0] + 32*f[1] + 12*f[2] + 32*f[3] + 7*f[4]

	var question, explanation string
	var answer int
	panels := 0
	switch kp {
	case 1:
		answer = weighted
		question = fmt.Sprintf("A regra de Boole usa os pesos 7, 32, 12, 32, 7. Para os valores \\(f_0 = %d\\), \\(f_1 = %d\\), \\(f_2 = %d\\), \\(f_3 = %d\\) e \\(f_4 = %d\\), qual é a soma ponderada? (digite um número)", f[0], f[1], f[2], f[3], f[4])
		explanation = fmt.Sprintf("A soma ponderada é 7(%d) + 32(%d) + 12(%d) + 32(%d) + 7(%d) = %d.", f[0], f[1], f[2], f[3], f[4], weighted)
	case 2:
		answer = 2 * weighted
		question = fmt.Sprintf("Aplique a regra de Boole com passo h = 45 aos valores \\(f_0 = %d\\), \\(f_1 = %d\\), \\(f_2 = %d\\), \\(f_3 = %d\\) e \\(f_4 = %d\\). Qual é a estimativa da integral? (digite um número)", f[0], f[1], f[2], f[3], f[4])
		explanation = fmt.Sprintf("A regra é \\((2h/45)(7f_0 + 32f_1 + 12f_2 + 32f_3 + 7f_4)\\). Com h = 45 o fator é 2, e a soma ponderada é %d, então a estimativa é %d.", weighted, 2*weighted)
	default:
		m := rand.Intn(5) + 1
		panels = m
		answer = 4*m + 1
		question = fmt.Sprintf("A regra de Boole é aplicada a %d painéis, cada um formado por quatro subintervalos. Quantos valores da função são necessários? (digite um número)", m)
		explanation = fmt.Sprintf("Painéis vizinhos compartilham extremos, então %d painéis precisam de \\(4(%d) + 1 = %d\\) valores.", m, m, 4*m+1)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"weighted": strconv.Itoa(weighted), "panels": strconv.Itoa(panels)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Gauss-Kronrod quadrature
// ---------------------------------------------------------------------------

type gaussKronrodGen struct{}

func (g *gaussKronrodGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	left := rand.Intn(5) - 2
	right := left + rand.Intn(4) + 2

	var question, explanation string
	var answer int
	panels := 0
	switch kp {
	case 1:
		answer = 15
		question = fmt.Sprintf("Uma regra de Gauss-Kronrod 7-15 é aplicada em \\([%d, %d]\\). Quantos nós a regra de Kronrod usa? (digite um número)", left, right)
		explanation = "A extensão de Kronrod da regra de Gauss de 7 pontos tem 15 nós, dispostos simetricamente em relação ao ponto médio."
	case 2:
		answer = 7
		question = fmt.Sprintf("Um par de Gauss-Kronrod 7-15 é aplicado em \\([%d, %d]\\). Quantos dos 15 nós pertencem à regra de Gauss embutida? (digite um número)", left, right)
		explanation = "A regra embutida é a regra de Gauss de 7 pontos original. Seus nós são um subconjunto dos 15 nós de Kronrod, então 8 nós são novos."
	default:
		n := rand.Intn(6) + 1
		panels = n
		answer = 15 * n
		question = fmt.Sprintf("Uma regra composta de Gauss-Kronrod 7-15 usa %d painéis em \\([%d, %d]\\). Quantas avaliações da função são necessárias no total? (digite um número)", n, left, right)
		explanation = fmt.Sprintf("Cada painel avalia a função em seus 15 nós, então %d painéis precisam de \\(15 × %d = %d\\) avaliações.", n, n, 15*n)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"nodes": "15", "gauss_nodes": "7", "panels": strconv.Itoa(panels)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Gauss-Jordan elimination
// ---------------------------------------------------------------------------

type gaussJordanGen struct{}

func (g *gaussJordanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	x := rand.Intn(9) - 4
	y := rand.Intn(9) - 4
	var a, b, c, d int
	for {
		a = rand.Intn(7) - 3
		b = rand.Intn(7) - 3
		c = rand.Intn(7) - 3
		d = rand.Intn(7) - 3
		if a*d-b*c != 0 && a != 0 && c != 0 {
			break
		}
	}
	e := a*x + b*y
	f := c*x + d*y

	var answer int
	var asked, question, explanation string
	switch kp {
	case 1:
		answer = x
		asked = "x"
	case 2:
		answer = y
		asked = "y"
	default:
		answer = a*d - b*c
		asked = "o determinante da matriz de coeficientes"
	}
	question = fmt.Sprintf("Use a eliminação de Gauss-Jordan em \\(%s\\) e \\(%s\\). Qual é %s? (digite um número)",
		formatSystemRow(a, b, e), formatSystemRow(c, d, f), asked)
	explanation = fmt.Sprintf("A eliminação fornece o sistema reduzido \\(x = %d\\), \\(y = %d\\). O determinante dos coeficientes é \\((%d)(%d) - (%d)(%d) = %d\\).",
		x, y, a, d, b, c, a*d-b*c)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d),
			"e": strconv.Itoa(e), "f": strconv.Itoa(f), "x": strconv.Itoa(x), "y": strconv.Itoa(y),
			"det": strconv.Itoa(a*d - b*c),
		},
		KPOrdinal: kp,
	}
}

func signedXTerm(coef int) string {
	switch {
	case coef == 0:
		return ""
	case coef == 1:
		return " + x"
	case coef == -1:
		return " - x"
	case coef > 0:
		return fmt.Sprintf(" + %dx", coef)
	default:
		return fmt.Sprintf(" - %dx", -coef)
	}
}

func formatSystemRow(a, b, c int) string {
	out := fmt.Sprintf("%dx", a)
	switch {
	case a == 1:
		out = "x"
	case a == -1:
		out = "-x"
	}
	switch {
	case b == 1:
		out += " + y"
	case b == -1:
		out += " - y"
	case b > 0:
		out += fmt.Sprintf(" + %dy", b)
	case b < 0:
		out += fmt.Sprintf(" - %dy", -b)
	}
	return fmt.Sprintf("%s = %d", out, c)
}

// ---------------------------------------------------------------------------
// Thomas algorithm
// ---------------------------------------------------------------------------

type thomasGen struct{}

func (g *thomasGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	off := rand.Intn(2) + 2
	diag := rand.Intn(4) + 4
	x1 := rand.Intn(7) - 3
	x2 := rand.Intn(7) - 3
	x3 := rand.Intn(7) - 3
	d1 := diag*x1 + off*x2
	d2 := off*x1 + diag*x2 + off*x3
	d3 := off*x2 + diag*x3

	var answer int
	var asked string
	switch kp {
	case 1:
		answer = x1
		asked = "x1"
	case 2:
		answer = x2
		asked = "x2"
	default:
		answer = x3
		asked = "x3"
	}

	question := fmt.Sprintf("O sistema tridiagonal tem as equações \\(%dx_1 + %dx_2 = %d\\), \\(%dx_1 + %dx_2 + %dx_3 = %d\\) e \\(%dx_2 + %dx_3 = %d\\). Use o algoritmo de Thomas. Qual é %s? (digite um número)",
		diag, off, d1, off, diag, off, d2, off, diag, d3, asked)
	explanation := fmt.Sprintf("A eliminação progressiva seguida da substituição regressiva fornece \\(x_1 = %d\\), \\(x_2 = %d\\) e \\(x_3 = %d\\).", x1, x2, x3)

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts: map[string]string{
			"diag": strconv.Itoa(diag), "off": strconv.Itoa(off),
			"x1": strconv.Itoa(x1), "x2": strconv.Itoa(x2), "x3": strconv.Itoa(x3),
			"d1": strconv.Itoa(d1), "d2": strconv.Itoa(d2), "d3": strconv.Itoa(d3),
		},
		KPOrdinal: kp,
	}
}

// ---------------------------------------------------------------------------
// Matrix condition number
// ---------------------------------------------------------------------------

type matrixConditionGen struct{}

func (g *matrixConditionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	var vals []int
	var cond int
	for {
		s := rand.Intn(3) + 1 // smallest entry 1..3
		q := rand.Intn(3) + 2 // condition number 2..4
		largest := s * q
		if largest-s < 2 {
			continue // no room for a distinct middle entry
		}
		middle := s + rand.Intn(largest-s-1) + 1
		vals = []int{s, middle, largest}
		cond = q
		break
	}
	cond2 := cond
	cond3 := cond

	var question, explanation string
	var answer int
	condExp := 0
	switch kp {
	case 1:
		answer = cond2
		question = fmt.Sprintf("Para a matriz diagonal \\(A = \\operatorname{diag}(%d, %d)\\), qual é o número de condição na norma 2? (digite um número)", vals[0], vals[2])
		explanation = fmt.Sprintf("Para uma matriz diagonal o número de condição é a maior entrada diagonal dividida pela menor: \\(%d/%d = %d\\).", vals[2], vals[0], cond2)
	case 2:
		answer = cond3
		question = fmt.Sprintf("Para a matriz diagonal \\(A = \\operatorname{diag}(%d, %d, %d)\\), qual é o número de condição na norma 2? (digite um número)", vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf("As maiores e menores entradas diagonais são %d e %d, então o número de condição é \\(%d/%d = %d\\).", vals[2], vals[0], vals[2], vals[0], cond3)
	default:
		k := rand.Intn(7) + 1
		condExp = k
		answer = k
		question = fmt.Sprintf("Uma matriz tem número de condição na norma 2 igual a \\(10^{%d}\\). Aproximadamente quantos dígitos decimais de precisão podem ser perdidos ao resolver um sistema com ela? (digite um número)", k)
		explanation = fmt.Sprintf("Um número de condição de \\(10^{%d}\\) pode amplificar o erro relativo por esse fator, o que corresponde a cerca de %d dígitos decimais perdidos.", k, k)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"condition": strconv.Itoa(cond3), "exponent": strconv.Itoa(condExp)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Inverse power iteration
// ---------------------------------------------------------------------------

type inversePowerGen struct{}

func (g *inversePowerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	vals := make([]int, 0, 3)
	for len(vals) < 3 {
		v := rand.Intn(9) + 1
		dup := false
		for _, old := range vals {
			if old == v {
				dup = true
			}
		}
		if !dup {
			vals = append(vals, v)
		}
	}
	sort.Ints(vals)
	shift := vals[0]
	closest := vals[0]
	for {
		shift = vals[0] + rand.Intn(vals[2]-vals[0]+1)
		closest = vals[0]
		tie := false
		for _, v := range vals[1:] {
			d := absInt(v - shift)
			best := absInt(closest - shift)
			switch {
			case d < best:
				closest = v
			case d == best:
				tie = true
			}
		}
		if !tie {
			break
		}
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = vals[0]
		question = fmt.Sprintf("A iteração inversa de potências com deslocamento 0 é aplicada a \\(A = \\operatorname{diag}(%d, %d, %d)\\). Para qual autovalor ela converge? (digite um número)", vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf("A iteração inversa com deslocamento 0 converge para o autovalor de menor módulo. As entradas são %d, %d e %d, então a resposta é %d.", vals[0], vals[1], vals[2], vals[0])
	case 2:
		answer = closest
		question = fmt.Sprintf("A iteração inversa de potências com deslocamento \\(σ = %d\\) é aplicada a \\(A = \\operatorname{diag}(%d, %d, %d)\\). Para qual autovalor ela converge? (digite um número)", shift, vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf("O método converge para o autovalor mais próximo de %d. As distâncias são %d, %d e %d, então o autovalor mais próximo é %d.", shift, absInt(vals[0]-shift), absInt(vals[1]-shift), absInt(vals[2]-shift), closest)
	default:
		answer = vals[2]
		question = fmt.Sprintf("O método das potências é aplicado a \\(A = \\operatorname{diag}(%d, %d, %d)\\). Para qual autovalor ele converge? (digite um número)", vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf("O método das potências converge para o autovalor de maior módulo, que é %d.", vals[2])
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"smallest": strconv.Itoa(vals[0]), "middle": strconv.Itoa(vals[1]), "largest": strconv.Itoa(vals[2]), "shift": strconv.Itoa(shift), "closest": strconv.Itoa(closest)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Discrete Fourier transform
// ---------------------------------------------------------------------------

type dftGen struct{}

func (g *dftGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	n := []int{4, 6, 8, 10, 12}[rand.Intn(5)]
	x := make([]int, n)
	for i := range x {
		x[i] = rand.Intn(6)
	}
	sum := 0
	alt := 0
	for i, v := range x {
		sum += v
		if i%2 == 0 {
			alt += v
		} else {
			alt -= v
		}
	}

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = sum
		question = fmt.Sprintf("Um sinal de comprimento %d é \\(x = (%s)\\). Qual é o coeficiente da DFT \\(X_0\\)? (digite um número)", n, intList(x))
		explanation = fmt.Sprintf("\\(X_0\\) é a soma das amostras: %d.", sum)
	case 2:
		answer = alt
		question = fmt.Sprintf("Um sinal de comprimento %d é \\(x = (%s)\\). Qual é o coeficiente da DFT \\(X_{%d}\\)? (digite um número)", n, intList(x), n/2)
		explanation = fmt.Sprintf("Em \\(k = %d\\) a exponencial alterna de sinal, então \\(X_{%d}\\) é a soma alternada %d.", n/2, n/2, alt)
	default:
		answer = n * n
		question = fmt.Sprintf("Uma DFT direta de comprimento %d é calculada sem a FFT. Quantas multiplicações complexas a soma direta exige? (digite um número)", n)
		explanation = fmt.Sprintf("Cada uma das %d saídas soma %d termos, então o cálculo direto usa \\(%d × %d = %d\\) multiplicações complexas.", n, n, n, n, n*n)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"n": strconv.Itoa(n), "sum": strconv.Itoa(sum), "alternating": strconv.Itoa(alt)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Aliasing
// ---------------------------------------------------------------------------

type aliasingGen struct{}

func (g *aliasingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	fs := (rand.Intn(7) + 4) * 2 // 8..20, even
	alias := rand.Intn(fs/2-1) + 1
	f := fs + alias

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = fs / 2
		question = fmt.Sprintf("Um sinal é amostrado a %d Hz. Qual é a frequência de Nyquist? (digite um número)", fs)
		explanation = fmt.Sprintf("A frequência de Nyquist é metade da taxa de amostragem: \\(%d/2 = %d\\) Hz.", fs, fs/2)
	case 2:
		answer = alias
		question = fmt.Sprintf("Uma senoide de %d Hz é amostrada a %d Hz. Qual frequência de alias é observada? (digite um número)", f, fs)
		explanation = fmt.Sprintf("A frequência amostrada é \\(|%d - %d| = %d\\) Hz, que fica abaixo de Nyquist.", f, fs, alias)
	default:
		answer = 2 * f
		question = fmt.Sprintf("Um sinal contém uma componente de %d Hz. Qual é a taxa de amostragem mínima que evita o alias dela? (digite um número)", f)
		explanation = fmt.Sprintf("A taxa de amostragem deve exceder o dobro da maior frequência: \\(2 × %d = %d\\) Hz.", f, 2*f)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"fs": strconv.Itoa(fs), "f": strconv.Itoa(f), "alias": strconv.Itoa(alias)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Pade approximants
// ---------------------------------------------------------------------------

type padeGen struct{}

func (g *padeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	m := rand.Intn(3) + 1
	n := rand.Intn(3) + 1

	var question, explanation string
	var answer int
	padeX := 0
	switch kp {
	case 1:
		answer = m + n + 1
		question = fmt.Sprintf("Um aproximante de Padé do tipo \\([%d/%d]\\) é construído. Quantos coeficientes livres ele tem no total? (digite um número)", m, n)
		explanation = fmt.Sprintf("O numerador tem %d coeficientes e o denominador tem %d, com uma normalização, então \\(%d + %d + 1 = %d\\) são livres.", m+1, n+1, m, n, m+n+1)
	case 2:
		answer = m + n
		question = fmt.Sprintf("Um aproximante de Padé do tipo \\([%d/%d]\\) é ajustado a uma série de Taylor em 0. Até que grau ele coincide? (digite um número)", m, n)
		explanation = fmt.Sprintf("O aproximante de Padé \\([%d/%d]\\) coincide com a série de Taylor até o grau \\(%d + %d = %d\\).", m, n, m, n, m+n)
	default:
		x := 2 * (rand.Intn(9) + 1)
		padeX = x
		answer = 1 + x/2
		question = fmt.Sprintf("O aproximante de Padé \\([1/1]\\) de \\(e^x\\) é \\((1 + x/2)/(1 - x/2)\\). Qual é o seu numerador em x = %d? (digite um número)", x)
		explanation = fmt.Sprintf("O numerador é \\(1 + %d/2 = %d\\).", x, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n), "x": strconv.Itoa(padeX)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Finite differences
// ---------------------------------------------------------------------------

type numDiffGen struct{}

func (g *numDiffGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	x := rand.Intn(6) + 1
	h := rand.Intn(3) + 1

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = 2*x + h
		question = fmt.Sprintf("Para \\(f(x) = x^2\\), qual é a diferença avançada \\((f(%d + %d) - f(%d))/%d\\)? (digite um número)", x, h, x, h)
		explanation = fmt.Sprintf("\\(f(%d) = %d\\) e \\(f(%d) = %d\\), então o quociente é \\((%d - %d)/%d = %d\\).", x, x*x, x+h, (x+h)*(x+h), (x+h)*(x+h), x*x, h, answer)
	case 2:
		answer = 2 * x
		question = fmt.Sprintf("Para \\(f(x) = x^2\\), qual é a diferença central \\((f(%d + %d) - f(%d - %d))/(2·%d)\\)? (digite um número)", x, h, x, h, h)
		explanation = fmt.Sprintf("A diferença central de \\(x^2\\) é exata: \\(((%d)^2 - (%d)^2)/(2·%d) = %d\\).", x+h, x-h, h, answer)
	default:
		answer = 2 * h * h
		question = fmt.Sprintf("Para \\(f(x) = x^2\\), qual é a segunda diferença \\(f(%d + %d) - 2f(%d) + f(%d - %d)\\)? (digite um número)", x, h, x, x, h)
		explanation = fmt.Sprintf("A segunda diferença de \\(x^2\\) com passo %d é \\(2·%d^2 = %d\\).", h, h, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"x": strconv.Itoa(x), "h": strconv.Itoa(h)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Richardson extrapolation
// ---------------------------------------------------------------------------

type richardsonGen struct{}

func (g *richardsonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	t := rand.Intn(9) + 1
	k := rand.Intn(3) + 1
	d1 := t + 4*k
	d2 := t + k

	var question, explanation string
	var answer int
	p := 0
	switch kp {
	case 1:
		answer = t
		question = fmt.Sprintf("Duas aproximações com erro \\(O(h^2)\\) são \\(D(h) = %d\\) e \\(D(h/2) = %d\\). Qual é o valor extrapolado de Richardson? (digite um número)", d1, d2)
		explanation = fmt.Sprintf("Para erro de segunda ordem, \\(D_{ext} = (4D(h/2) - D(h))/3 = (4·%d - %d)/3 = %d\\).", d2, d1, t)
	case 2:
		answer = d2 - d1
		question = fmt.Sprintf("Duas aproximações com erro \\(O(h^2)\\) são \\(D(h) = %d\\) e \\(D(h/2) = %d\\). Quanto é \\(D(h/2) - D(h)\\)? (digite um número)", d1, d2)
		explanation = fmt.Sprintf("Subtraia as aproximações: \\(%d - %d = %d\\). O termo de erro diminuiu por um fator de quatro.", d2, d1, answer)
	default:
		p = rand.Intn(7) + 2
		answer = 1 << p
		question = fmt.Sprintf("A extrapolação de Richardson combina duas aproximações cujo erro é \\(O(h^{%d})\\). Por qual fator o erro diminui quando h é reduzido à metade? (digite um número)", p)
		explanation = fmt.Sprintf("O erro escala como \\((h/2)^{%d}/h^{%d} = 1/2^{%d}\\), então a correção usa o fator \\(2^{%d} = %d\\).", p, p, p, p, answer)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"extrapolated": strconv.Itoa(t), "d1": strconv.Itoa(d1), "d2": strconv.Itoa(d2), "p": strconv.Itoa(p)},
		KPOrdinal:   kp,
	}
}

// ---------------------------------------------------------------------------
// Line search
// ---------------------------------------------------------------------------

type lineSearchGen struct{}

func (g *lineSearchGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := numKP(ctx)
	center := rand.Intn(8) + 1
	x0 := rand.Intn(7) - 3
	dir := 1
	if rand.Intn(2) == 0 {
		dir = -1
	}
	alpha := (center - x0) * dir

	var question, explanation string
	var answer int
	switch kp {
	case 1:
		answer = alpha
		question = fmt.Sprintf("Uma busca linear exata minimiza \\(f(x) = (x - %d)^2\\) a partir de \\(x_0 = %d\\) ao longo da direção \\(d = %d\\). Qual passo α é ótimo? (digite um número)", center, x0, dir)
		explanation = fmt.Sprintf("A derivada em \\(x_0\\) é \\(2(%d - %d)\\). Igualando \\(x_0 + αd = %d\\), obtém-se \\(α = %d\\).", x0, center, center, alpha)
	case 2:
		answer = center
		question = fmt.Sprintf("Uma busca linear exata minimiza \\(f(x) = (x - %d)^2\\) a partir de \\(x_0 = %d\\) ao longo de \\(d = %d\\). Em qual x ela para? (digite um número)", center, x0, dir)
		explanation = fmt.Sprintf("O mínimo de \\(f\\) está em \\(x = %d\\), e o passo o alcança exatamente.", center)
	default:
		answer = 2
		question = fmt.Sprintf("Uma busca linear para \\(f(x) = (x - %d)^2\\) começa em \\(x_0 = %d\\). As condições fortes de Wolfe combinam uma condição de decréscimo suficiente de Armijo e uma condição de curvatura. Quantas desigualdades são? (digite um número)", center, x0)
		explanation = "As condições fortes de Wolfe são duas desigualdades: decréscimo suficiente e um limite para o módulo da derivada direcional."
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       map[string]string{"center": strconv.Itoa(center), "x0": strconv.Itoa(x0), "alpha": strconv.Itoa(alpha)},
		KPOrdinal:   kp,
	}
}
