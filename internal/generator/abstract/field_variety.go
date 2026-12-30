package abstract

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The field and structure generators below share one defect: every row of their
// pools answered "yes", and the computed branch returned a bare answer with no
// options even though the corpus grades these concepts multiple_choice. Both
// make the question unanswerable in the client. Each pool now carries genuine
// false propositions, and every computed shape is offered as multiple choice.

// ----- characteristic -----

type characteristicGen struct{}

// The test recomputes the expected characteristic from kind, prime and order,
// so those facts must stay published even though the answer is a single number.
func (g *characteristicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19}
	p := primes[rand.Intn(len(primes))]
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a característica do corpo F_%d (equivalentemente Z/%dZ)? (digite um número)", p, p),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("Somando o elemento neutro 1 em F_%d obtém-se 0 após %d adições e não antes, então a característica é %d.", p, p, p),
			Facts: map[string]string{
				"kind": "F_p", "prime": strconv.Itoa(p), "order": strconv.Itoa(p), "answer": strconv.Itoa(p),
			},
		}
	case 1:
		n := 2 + rand.Intn(2)
		order := abstractPow(p, n)
		return generator.Problem{
			Question:    fmt.Sprintf("O corpo F_%d tem %d = %d^%d elementos. Qual é a sua característica? (digite um número)", order, order, p, n),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("F_%d contém uma cópia de F_%d, então somar 1 exatamente %d vezes dá 0. A ordem do corpo %d não é a característica.", order, p, p, order),
			Facts: map[string]string{
				"kind": "F_pn", "prime": strconv.Itoa(p), "order": strconv.Itoa(order), "answer": strconv.Itoa(p),
			},
		}
	default:
		fields := []struct{ name, reason string }{
			{"Q", "Nenhum múltiplo positivo de 1 é igual a 0 nos racionais."},
			{"R", "Nenhum múltiplo positivo de 1 é igual a 0 nos reais."},
			{"C", "Os números complexos contêm Q e nenhum múltiplo positivo de 1 se anula."},
			{"Q(√2)", "Q(√2) contém Q, cuja característica é 0."},
			{"Q(√3)", "Q(√3) contém Q, cuja característica é 0."},
			{"Q(√5)", "Q(√5) contém Q, cuja característica é 0."},
			{"Q(√7)", "Q(√7) contém Q, cuja característica é 0."},
			{"Q(√2,√3)", "Um composto de extensões de característica 0 ainda contém Q."},
		}
		f := fields[rand.Intn(len(fields))]
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a característica do corpo %s? (digite um número)", f.name),
			Answer:      "0",
			Explanation: f.reason,
			Facts: map[string]string{
				"kind": "char0", "prime": "0", "order": "0", "answer": "0",
			},
		}
	}
}

// ----- finite field order -----

type finiteFieldOrderGen struct{}

func (g *finiteFieldOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{2, 3, 5, 7, 11, 13}
	p := primes[rand.Intn(len(primes))]
	n := 1 + rand.Intn(4)
	order := abstractPow(p, n)
	return generator.Problem{
		Question: fmt.Sprintf("Todo corpo finito tem p elevado a n elementos para um primo p e um inteiro positivo n. Para p = %d e n = %d, quantos elementos o corpo tem?", p, n),
		Answer:   strconv.Itoa(order),
		Explanation: fmt.Sprintf("O corpo é um espaço vetorial de dimensão %d sobre seu corpo primo com %d elementos, então tem %d elevado a %d elementos, que é %d.",
			n, p, p, n, order),
		Facts: map[string]string{
			"p": strconv.Itoa(p), "n": strconv.Itoa(n), "answer": strconv.Itoa(order),
		},
	}
}

// ----- field extension -----

type fieldExtensionGen struct{}

func (g *fieldExtensionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return fieldExtensionsProblem()
}

// ----- Galois theory -----

type galoisGen struct{}

func (g *galoisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return galoisTheoryProblem()
}

// ----- Galois group of a specific polynomial -----

type galoisGroupGen struct{}

func (g *galoisGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return galoisGroupsProblem()
}

// ----- exact sequences -----

type exactSequenceGen struct{}

func (g *exactSequenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return exactSequencesProblem()
}

// ----- modules -----

type moduleGen struct{}

func (g *moduleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return moduleAxiomsProblem()
}

// ----- tensor products -----

type tensorGen struct{}

func (g *tensorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return tensorProductsProblem()
}

// fieldGCD is the greatest common divisor used for the order of a tensor
// product of cyclic groups.
func fieldGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
