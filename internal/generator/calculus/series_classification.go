package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Series classification is the natural question for these concepts, and a
// classification answer cannot be typed into a maths field, so the
// yes/no shapes are multiple choice. Every pool mixes answers in both
// directions: an easy pool where every answer is "yes" lets a learner score
// without reading the question, which the pool discrimination test rejects.

func (g *seriesConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 9)
	d := 2 * randRange(ctx.Difficulty, 1, 3) // even, so the partial sum is an integer
	n := randRange(ctx.Difficulty, 3, 12)
	if rand.Intn(2) == 0 {
		sum := n * (2*a + (n-1)*d) / 2
		return generator.Problem{
			Question:    fmt.Sprintf("Uma progressão aritmética começa em %d com razão %d. Qual é a sua soma parcial S_%d? (digite um número)", a, d, n),
			Answer:      strconv.Itoa(sum),
			Explanation: fmt.Sprintf("S_%d = %d/2 vezes (2·%d + %d·%d) = %d. Uma soma parcial é a soma dos primeiros %d termos e, para uma progressão aritmética, é o número de termos vezes a média do primeiro e do último termos.", n, n, a, n-1, d, sum, n),
			Facts:       map[string]string{"a": strconv.Itoa(a), "d": strconv.Itoa(d), "n": strconv.Itoa(n), "sum": strconv.Itoa(sum)},
		}
	}
	if rand.Intn(2) == 0 {
		r := generator.MultipleChoice("Uma série converge exatamente quando sua sequência de somas parciais converge?", "sim", "não")
		r.Explanation = "A soma de uma série é definida como o limite de suas somas parciais. Se esse limite existe e é finito, a série converge, então a pergunta e a resposta são a mesma afirmação."
		return r
	}
	r := generator.MultipleChoice("Toda série converge?", "não", "sim")
	r.Explanation = "Não. A série harmônica tem termos que tendem a zero e ainda assim diverge, então nem um termo pequeno nem uma longa lista deles força a convergência."
	return r
}

func (g *harmonicSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 1, 6)
	if rand.Intn(3) == 0 {
		converges := p > 1
		answer, other := "sim", "não"
		if !converges {
			answer, other = "não", "sim"
		}
		r := generator.MultipleChoice(fmt.Sprintf("A p-série \\(\\sum 1/n^{%d}\\) converge?", p), answer, other)
		if converges {
			r.Explanation = fmt.Sprintf("Com p = %d > 1, os termos diminuem rápido o suficiente para que a soma permaneça limitada, então a p-série converge.", p)
		} else {
			r.Explanation = "Com p = 1, esta é a série harmônica. Seus termos tendem a zero, mas as somas parciais crescem como o logaritmo natural, então ela diverge. p = 1 é o caso limite."
		}
		return r
	}
	if rand.Intn(3) == 0 {
		n := randRange(ctx.Difficulty, 2, 4)
		h := []string{"", "", "3/2", "11/6", "25/12"}[n]
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o número harmônico H_%d? (insira uma fração)", n),
			Answer:      h,
			Explanation: fmt.Sprintf("H_%d é a soma de 1/k para k de 1 a %d, que é %s. Essas somas parciais continuam crescendo, lentamente, sem limite.", n, n, h),
			Facts:       map[string]string{"n": strconv.Itoa(n), "h": h},
		}
	}
	if rand.Intn(2) == 0 {
		c := randRange(ctx.Difficulty, 2, 9)
		answer, other := "sim", "não"
		if p <= 1 {
			answer, other = "não", "sim"
		}
		r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum %d/n^{%d}\\) converge?", c, p), answer, other)
		r.Explanation = "Um fator constante não altera a convergência, então isso se comporta exatamente como a p-série com o mesmo expoente."
		return r
	}
	if rand.Intn(2) == 0 {
		r := generator.MultipleChoice("Os números harmônicos H_n permanecem limitados conforme n cresce?", "não", "sim")
		r.Explanation = "Não. H_n cresce como o logaritmo natural, então aumenta sem limite mesmo que cada termo adicionado fique menor."
		return r
	}
	r := generator.MultipleChoice("Se os termos de uma série tendem a zero, a série deve convergir?", "não", "sim")
	r.Explanation = "Não. Os termos tenderem a zero é necessário, mas não suficiente, e a série harmônica é o contraexemplo padrão."
	return r
}

func (g *alternatingSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 1, 3)
	switch rand.Intn(3) {
	case 0:
		r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum (-1)^{n}/n^{%d}\\) converge?", p), "sim", "não")
		r.Explanation = fmt.Sprintf("Os módulos 1/n^%d decrescem até zero, então o teste das séries alternadas se aplica e a série converge.", p)
		return r
	case 1:
		r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum (-1)^{n}n^{%d}\\) converge?", p), "não", "sim")
		r.Explanation = fmt.Sprintf("Os termos crescem em módulo como n^%d, então não tendem a zero. Uma série cujos termos não tendem a zero diverge pelo teste do termo geral.", p)
		return r
	}
	if rand.Intn(2) == 0 {
		n := randRange(ctx.Difficulty, 4, 20)
		r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum (-1)^{n}/(n+%d)\\) converge?", n), "sim", "não")
		r.Explanation = "Os módulos 1/(n+%d) decrescem até zero, então o teste das séries alternadas se aplica."
		return r
	}
	if rand.Intn(2) == 0 {
		n := randRange(ctx.Difficulty, 4, 20)
		p := randRange(ctx.Difficulty, 1, 3)
		den := intPow(n+1, p)
		answer := fmt.Sprintf("1/%d", den)
		if den == 1 {
			answer = "1"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Parar \\(\\sum (-1)^{n}/n^{%d}\\) após o termo com n = %d deixa um erro limitado por qual primeiro termo omitido? (insira uma fração)", p, n),
			Answer:      answer,
			Explanation: fmt.Sprintf("Para uma série alternada convergente com módulos decrescentes, o erro é no máximo o primeiro termo omitido, \\(1/%d^{%d}\\).", n+1, p),
			Facts:       map[string]string{"n": fmt.Sprintf("%d", n), "p": fmt.Sprintf("%d", p)},
		}
	}
	r := generator.MultipleChoice("O teste das séries alternadas exige que os módulos decresçam até zero?", "sim", "não")
	r.Explanation = "Sim. Duas condições são necessárias: os módulos decrescem monotonicamente e tendem a zero. Perder qualquer uma delas deixa o teste inconclusivo."
	return r
}

func (g *integralTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 1, 6)
	if rand.Intn(2) == 0 {
		answer, other := "sim", "não"
		if p <= 1 {
			answer, other = "não", "sim"
		}
		r := generator.MultipleChoice(fmt.Sprintf("Usando o teste da integral, \\(\\sum 1/n^{%d}\\) converge?", p), answer, other)
		if p > 1 {
			r.Explanation = fmt.Sprintf("A integral de 1/x^%d de 1 ao infinito é finita, então a série converge. A função é positiva, contínua e decrescente no intervalo que o teste exige.", p)
		} else {
			r.Explanation = "A integral de 1/x de 1 ao infinito diverge, então a série diverge. O teste da integral transfere a questão para uma integral imprópria que pode ser calculada diretamente."
		}
		return r
	}
	if rand.Intn(2) == 0 {
		c := randRange(ctx.Difficulty, 2, 7)
		r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum \\frac{1}{(n+%d)^{%d}}\\) converge?", c, p), "sim", "não")
		r.Explanation = fmt.Sprintf("Deslocar o índice não altera a convergência, então isso se comporta como a p-série com p = %d, que converge porque %d > 1.", p, p)
		return r
	}
	// The integral itself, which is the quantity the test actually evaluates.
	q := fmt.Sprintf("Calcule \\(\\int_{1}^{\\infty} \\frac{1}{x^{%d}}\\,dx\\). (insira uma fração ou um número)", p)
	if p == 1 {
		r := generator.MultipleChoice("\\(\\int_{1}^{\\infty} \\frac{1}{x}\\,dx\\) converge?", "não", "sim")
		r.Explanation = "A primitiva é o logaritmo natural, que cresce sem limite, então a integral imprópria diverge. É exatamente por isso que a série harmônica diverge."
		return r
	}
	answer := fmt.Sprintf("1/%d", p-1)
	if p == 2 {
		answer = "1"
	}
	return generator.Problem{
		Question:    q,
		Answer:      answer,
		Explanation: fmt.Sprintf("A primitiva é \\(x^{%d}/(%d)\\), e no infinito ela se anula, enquanto em 1 contribui com 1/(%d).", 1-p, 1-p, p-1),
		Facts:       map[string]string{"p": strconv.Itoa(p)},
	}
}

func (g *nthTermGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	c := randRange(ctx.Difficulty, 2, 5)
	k := randRange(ctx.Difficulty, 1, 4)
	a := c * k
	b := randRange(ctx.Difficulty, 1, 9)
	d := randRange(ctx.Difficulty, 1, 9)
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{n\\to\\infty} \\frac{%dn+%d}{%dn+%d}\\)? (insira um número)", a, b, c, d),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Tanto o numerador quanto o denominador crescem como n, então o limite é a razão dos coeficientes principais, %d/%d = %d.", a, c, k),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "l": strconv.Itoa(k)},
		}
	case 1:
		r := generator.MultipleChoice("Se os termos de uma série tendem a um limite não nulo, a série diverge?", "sim", "não")
		r.Explanation = "Sim. A convergência força os termos a tenderem a zero, então um limite não nulo é suficiente para concluir a divergência pelo teste do termo geral."
		return r
	}
	r := generator.MultipleChoice(fmt.Sprintf("\\(\\sum \\frac{%dn+%d}{%dn+%d}\\) converge?", a, b, c, d), "não", "sim")
	r.Explanation = fmt.Sprintf("Os termos tendem a %d, não a zero, então a série diverge pelo teste do termo geral, independentemente de como os primeiros termos se comportam.", k)
	return r
}

func (g *absoluteConvergenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	p := randRange(ctx.Difficulty, 1, 4)
	options := []string{"absolutamente convergente", "condicionalmente convergente", "divergent"}
	switch rand.Intn(4) {
	case 0:
		// p >= 2: the absolute series is a convergent p-series.
		r := generator.MultipleChoice(fmt.Sprintf("Classifique \\(\\sum (-1)^{n}/n^{%d}\\).", p+1), options[0], options[1], options[2])
		r.Explanation = fmt.Sprintf("A série dos valores absolutos é a p-série com p = %d > 1, que converge, então a série original converge absolutamente.", p+1)
		return r
	case 1:
		r := generator.MultipleChoice("Classifique \\(\\sum (-1)^{n}/n\\).", options[1], options[0], options[2])
		r.Explanation = "A série converge pelo teste das séries alternadas, mas a série dos valores absolutos é harmônica e diverge. Convergente sem convergência absoluta é convergência condicional."
		return r
	case 2:
		r := generator.MultipleChoice(fmt.Sprintf("Classifique \\(\\sum (-1)^{n}n^{%d}\\).", p), options[2], options[0], options[1])
		r.Explanation = fmt.Sprintf("Os termos crescem em módulo como n^%d, então não tendem a zero e a série diverge. Nem convergência absoluta nem condicional se aplicam.", p)
		return r
	}
	r := generator.MultipleChoice("A convergência absoluta implica convergência?", "sim", "não")
	r.Explanation = "Sim. Se a série dos valores absolutos converge, então a série original converge, logo a convergência absoluta é a condição mais forte das duas."
	return r
}
