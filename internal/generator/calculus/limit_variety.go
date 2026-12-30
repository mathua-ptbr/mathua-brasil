package calculus

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The limit concepts mix questions with one exact answer and questions that
// classify a theorem. A classification cannot be typed into a maths field, so
// those shapes are multiple choice and every pool contains both answers.

// limitChoice builds a multiple choice problem with an explanation, since a
// classification answer cannot be typed into a maths field.
func limitChoice(question, answer, explanation string, distractors ...string) generator.Problem {
	p := generator.MultipleChoice(question, answer, distractors...)
	p.Explanation = explanation
	return p
}

type limitInfinityGen struct{}

func (g *limitInfinityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		k := randRange(ctx.Difficulty, 2, 9)
		c := randRange(ctx.Difficulty, 2, 5)
		a := k * c
		b := randRange(ctx.Difficulty, 1, 9)
		d := randRange(ctx.Difficulty, 1, 9)
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question: fmt.Sprintf("Qual é \\(\\lim_{x\\to\\infty} \\frac{%dx^{%d}%+d}{%dx^{%d}%+d}\\)?", a, p, b, c, p, d),
			Answer:   strconv.Itoa(k),
			Explanation: fmt.Sprintf(
				"Ambos os polinômios têm grau %d, então o limite é a razão dos coeficientes principais: %d dividido por %d é %d. Os termos de menor ordem não podem alterar o comportamento no infinito.",
				p, a, c, k),
		}
	case 1:
		p := randRange(ctx.Difficulty, 1, 3)
		c := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{x\\to\\infty} \\frac{%d}{x^{%d}}\\)?", c, p),
			Answer:      "0",
			Explanation: fmt.Sprintf("À medida que \\(x\\) cresce, \\(x^{%d}\\) cresce sem limite, então %d dividido por ele tende a 0.", p, c),
		}
	default:
		c := randRange(ctx.Difficulty, 2, 9)
		k := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\lim_{x\\to\\infty} \\left(%d + \\frac{%d}{x}\\right)\\)?", c, k),
			Answer:      strconv.Itoa(c),
			Explanation: fmt.Sprintf("A fração \\(%d/x\\) tende a 0, então a expressão tende à constante %d.", k, c),
		}
	}
}

type limitAlgebraGen struct{}

func (g *limitAlgebraGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := randRange(ctx.Difficulty, 1, 9)
	b := randRange(ctx.Difficulty, 2, 6)
	c := randRange(ctx.Difficulty, 2, 5)
	switch rand.Intn(5) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(\\lim f(x)=%d\\) e \\(\\lim g(x)=%d\\), qual é \\(\\lim (f(x)+g(x))\\)?", a, b),
			Answer:      strconv.Itoa(a + b),
			Explanation: "O limite de uma soma é a soma dos limites, desde que ambos os limites existam: " + strconv.Itoa(a) + " plus " + strconv.Itoa(b) + ".",
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(\\lim f(x)=%d\\) e \\(\\lim g(x)=%d\\), qual é \\(\\lim f(x)g(x)\\)?", a, b),
			Answer:      strconv.Itoa(a * b),
			Explanation: "O limite de um produto é o produto dos limites: " + strconv.Itoa(a) + " times " + strconv.Itoa(b) + ".",
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(\\lim f(x)=%d\\), qual é \\(\\lim %df(x)\\)?", a, c),
			Answer:      strconv.Itoa(c * a),
			Explanation: fmt.Sprintf("Um múltiplo constante sai do limite, então a resposta é %d vezes %d.", c, a),
		}
	case 3:
		return generator.Problem{
			Question:    fmt.Sprintf("Se \\(\\lim f(x)=%d\\) e \\(\\lim g(x)=%d\\), qual é \\(\\lim \\frac{f(x)}{g(x)}\\)?", b*a, b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("O limite do denominador é %d, que é diferente de zero, então a regra do quociente se aplica: %d dividido por %d é %d.", b, b*a, b, a),
		}
	default:
		return limitChoice(
			"Se \\(\\lim g(x)=0\\), é sempre verdade que \\(\\lim \\frac{f(x)}{g(x)} = \\frac{\\lim f(x)}{\\lim g(x)}\\)?",
			"não",
			"Dividir por zero é indefinido, e a regra do quociente exige que o limite do denominador seja diferente de zero.",
			"sim",
		)
	}
}

type asymptotesGen struct{}

func (g *asymptotesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		a := randRange(ctx.Difficulty, 2, 9)
		c := randRange(ctx.Difficulty, 1, 5)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a assíntota vertical de \\(f(x)=\\frac{%d}{x%+d}\\)?", c, -a),
			Answer:      fmt.Sprintf("x=%d", a),
			Explanation: fmt.Sprintf("O denominador é zero em \\(x=%d\\) e o numerador não é, então o gráfico tende ao infinito nesse ponto.", a),
		}
	case 1:
		k := randRange(ctx.Difficulty, 2, 6)
		c := randRange(ctx.Difficulty, 2, 5)
		a := k * c
		b := randRange(ctx.Difficulty, 1, 9)
		d := randRange(ctx.Difficulty, 1, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a assíntota horizontal de \\(f(x)=\\frac{%dx%+d}{%dx%+d}\\)?", a, b, c, d),
			Answer:      fmt.Sprintf("y=%d", k),
			Explanation: fmt.Sprintf("Tanto o numerador quanto o denominador são lineares, então o comportamento no infinito é a razão dos coeficientes principais: %d sobre %d é %d.", a, c, k),
		}
	case 2:
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a assíntota horizontal de \\(f(x)=\\frac{1}{x^{%d}}\\)?", p),
			Answer:      "y=0",
			Explanation: "O denominador cresce sem limite, então os valores se aproximam de zero por cima: a assíntota horizontal é o eixo x.",
		}
	case 3:
		return limitChoice(
			"O gráfico de uma função pode cruzar sua assíntota horizontal?",
			"sim",
			"Uma assíntota descreve o comportamento no infinito, não uma barreira. Uma função pode cruzar a reta e ainda se aproximar dela à medida que x cresce.",
			"não",
		)
	case 4:
		return limitChoice(
			"\\(f(x)=\\frac{x^{2}+1}{x-3}\\) tem uma assíntota horizontal?",
			"não",
			"O numerador tem grau maior que o denominador, então os valores crescem sem limite em ambas as direções.",
			"sim",
		)
	default:
		a := randRange(ctx.Difficulty, 2, 7)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a assíntota vertical de \\(f(x)=\\frac{x+1}{x%+d}\\)?", -a),
			Answer:      fmt.Sprintf("x=%d", a),
			Explanation: fmt.Sprintf("O denominador se anula em \\(x=%d\\), e o numerador nesse ponto é %d, que não é zero, então a reta é uma assíntota vertical.", a, 1-a),
		}
	}
}

type lhopitalGen struct{}

func (g *lhopitalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := randRange(ctx.Difficulty, 2, 7)
	switch rand.Intn(6) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} \\frac{\\sin(%dx)}{x}\\) usando a regra de L'Hôpital.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Tanto o numerador quanto o denominador tendem a 0. Derivando, obtém-se \\(%d\\cos(%dx)\\) sobre 1, que tende a %d.", k, k, k),
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} \\frac{e^{%dx}-1}{x}\\) usando a regra de L'Hôpital.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Isto é 0 sobre 0. Derivando, obtém-se \\(%de^{%dx}\\) sobre 1, que tende a %d.", k, k, k),
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} \\frac{\\ln(1+%dx)}{x}\\) usando a regra de L'Hôpital.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Isto é 0 sobre 0. A derivada do numerador é \\(%d/(1+%dx)\\), que tende a %d sobre 1.", k, k, k),
		}
	case 3:
		p := randRange(ctx.Difficulty, 1, 3)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to\\infty} \\frac{x^{%d}}{e^{%dx}}\\) usando a regra de L'Hôpital.", p, k),
			Answer:      "0",
			Explanation: "A exponencial cresce mais rápido que qualquer potência, então após finitas aplicações o numerador se torna uma constante e o denominador mantém seu fator exponencial: o limite é 0.",
		}
	case 4:
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} \\frac{1-\\cos(%dx)}{x^{2}}\\) usando a regra de L'Hôpital.", k),
			Answer:      fmt.Sprintf("%d/2", k*k),
			Explanation: fmt.Sprintf("Duas aplicações: a primeira dá \\(%d\\sin(%dx)/(2x)\\) após reescrever, a segunda deixa \\(%d\\cos(%dx)/2\\), que é %d/2 em zero.", k, k, k*k, k, k*k),
		}
	default:
		return limitChoice(
			"A regra de L'Hôpital se aplica diretamente a um limite da forma \\(1/0\\)?",
			"não",
			"A regra exige uma forma indeterminada como 0/0 ou infinito sobre infinito. Um numerador não nulo sobre um denominador que se anula diverge.",
			"sim",
		)
	}
}

type squeezeGen struct{}

func (g *squeezeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		p := randRange(ctx.Difficulty, 1, 3)
		c := randRange(ctx.Difficulty, 1, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} %dx^{%d}\\sin(1/x)\\).", c, p),
			Answer:      "0",
			Explanation: fmt.Sprintf("O fator seno é limitado entre -1 e 1, então a expressão fica entre \\(-%dx^{%d}\\) e \\(%dx^{%d}\\). Ambos os limitantes tendem a 0, então o limite é 0.", c, p, c, p),
		}
	case 1:
		k := randRange(ctx.Difficulty, 2, 7)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} x\\cos(%d/x)\\).", k),
			Answer:      "0",
			Explanation: fmt.Sprintf("O fator cosseno permanece entre -1 e 1, então a expressão fica presa entre \\(-x\\) e \\(x\\), e ambos tendem a 0 quando \\(x\\to 0\\)."),
		}
	case 2:
		k := randRange(ctx.Difficulty, 2, 6)
		return generator.Problem{
			Question:    fmt.Sprintf("Calcule \\(\\lim_{x\\to 0} \\frac{\\sin(%dx)}{x}\\) por confronto entre cossenos.", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Para \\(x\\) pequeno, \\(\\cos(%dx)\\) prende \\(\\sin(%dx)/x\\) entre dois cossenos, e ambos tendem a %d quando \\(x\\to 0\\).", k, k, k),
		}
	case 3:
		return limitChoice(
			"Se \\(g(x)\\le f(x)\\le h(x)\\) e \\(\\lim g=\\lim h=L\\), \\(\\lim f\\) deve existir?",
			"sim",
			"Os dois limitantes forçam o valor: para qualquer tolerância, f fica presa dentro dela assim que ambos os limitantes ficam suficientemente próximos de L.",
			"não",
		)
	default:
		return limitChoice(
			"Se \\(\\lim g=1\\) e \\(\\lim h=2\\), o teorema do confronto pode concluir que \\(\\lim f\\) existe?",
			"não",
			"Os limitantes devem coincidir. Uma lacuna crescente a cobrir não diz nada sobre onde f se estabiliza.",
			"sim",
		)
	}
}

type supremumGen struct{}

func (g *supremumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		c := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o supremo do conjunto \\(\\{%d-%d/n : n \\in \\mathbb{N}\\}\\)?", c, c),
			Answer:      strconv.Itoa(c),
			Explanation: fmt.Sprintf("Todo elemento é menor que %d e os elementos se aproximam dele por baixo, então %d é a menor cota superior. Ele não pertence ao conjunto, pois nenhum \\(n\\) finito o atinge.", c, c),
		}
	case 1:
		c := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o ínfimo do conjunto \\(\\{%d/n : n \\in \\mathbb{N}\\}\\)?", c),
			Answer:      "0",
			Explanation: "Os elementos são positivos e diminuem em direção a 0, então 0 é a maior cota inferior. Ele não é atingido.",
		}
	case 2:
		a := randRange(ctx.Difficulty, 2, 12)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é \\(\\sup\\{x \\in \\mathbb{R} : x^{2}<%d\\}\\)? (insira como sqrt(...))", a),
			Answer:      fmt.Sprintf("sqrt(%d)", a),
			Explanation: fmt.Sprintf("O conjunto é o intervalo aberto entre \\(-\\sqrt{%d}\\) e \\(\\sqrt{%d}\\). A menor cota superior é \\(\\sqrt{%d}\\), que a desigualdade estrita exclui do conjunto.", a, a, a),
		}
	case 3:
		a := randRange(ctx.Difficulty, 1, 8)
		b := randRange(ctx.Difficulty, 2, 9)
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o ínfimo do conjunto \\(\\{%d+%d/n : n \\in \\mathbb{N}\\}\\)?", a, b),
			Answer:      strconv.Itoa(a),
			Explanation: fmt.Sprintf("Todo elemento excede %d, e os elementos se aproximam dele conforme \\(n\\) cresce, então %d é a maior cota inferior.", a, a),
		}
	case 4:
		return limitChoice(
			"O supremo de um conjunto é sempre um elemento do conjunto?",
			"não",
			"Um intervalo aberto tem supremo em seu extremo, e esse extremo não pertence ao conjunto.",
			"sim",
		)
	default:
		return limitChoice(
			"Se um conjunto tem máximo, esse máximo é igual ao seu supremo?",
			"sim",
			"Um máximo é uma cota superior que pertence ao conjunto, então nenhuma cota menor pode funcionar.",
			"não",
		)
	}
}
