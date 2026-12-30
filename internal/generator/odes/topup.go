package odes

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type forcedOscillationGen struct{}

func (g *forcedOscillationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := odeBridgeOrdinal(ctx)
	s := 2 + rand.Intn(5)
	m := 1 + rand.Intn(4)
	switch o {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Um oscilador não amortecido tem massa %d e rigidez %d. Qual é a sua frequência natural? (digite um número)", m, m*s*s),
			Answer:      strconv.Itoa(s),
			Explanation: fmt.Sprintf("A frequência natural é a raiz quadrada de k/m, que é a raiz quadrada de %d, igual a %d.", s*s, s),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(s)},
		}
	case 2:
		ans := 2 / float64(s)
		return generator.Problem{
			Question:    fmt.Sprintf("Um oscilador tem frequência natural %d. Qual é o coeficiente de pi em seu período natural? (digite um decimal)", s),
			Answer:      odeDecimal(ans),
			Explanation: fmt.Sprintf("O período é 2pi dividido por %d, então o coeficiente de pi é %s.", s, odeDecimal(ans)),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": odeDecimal(ans)},
		}
	default:
		ans := 2 * s
		return generator.Problem{
			Question:    fmt.Sprintf("Na ressonância com frequência natural %d, a solução particular contém t sin(%d t) dividido por uma constante. Qual é essa constante? (digite um número)", s, s),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("A solução particular ressonante carrega o fator 1/(2 omega), então o denominador é 2 vezes %d, igual a %d.", s, ans),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	}
}
