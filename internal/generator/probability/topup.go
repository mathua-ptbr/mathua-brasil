package probability

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

type geometricDistributionGen struct{}

func (g *geometricDistributionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := probBridgeOrdinal(ctx)
	ps := []float64{0.05, 0.1, 0.15, 0.2, 0.25, 0.4, 0.5, 0.75}
	p := ps[rand.Intn(len(ps))]
	switch o {
	case 1:
		k := 1 + rand.Intn(5)
		ans := math.Pow(1-p, float64(k-1)) * p
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória geométrica tem probabilidade de sucesso %s. Qual é P(X = %d)? (insira um decimal)", probDecimal4(p), k),
			Answer:      probDecimal4(ans),
			Explanation: fmt.Sprintf("Os primeiros %d ensaios falham e o seguinte tem sucesso: (%s)^%d vezes %s é igual a %s.", k-1, probDecimal4(1-p), k-1, probDecimal4(p), probDecimal4(ans)),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": probDecimal4(ans)},
		}
	case 2:
		ans := 1 / p
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória geométrica tem probabilidade de sucesso %s. Qual é a sua média? (insira um decimal)", probDecimal4(p)),
			Answer:      probDecimal4(ans),
			Explanation: fmt.Sprintf("A média de uma contagem geométrica é 1/p, então 1 dividido por %s é igual a %s.", probDecimal4(p), probDecimal4(ans)),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": probDecimal4(ans)},
		}
	default:
		ans := (1 - p) / (p * p)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória geométrica tem probabilidade de sucesso %s. Qual é a sua variância? (insira um decimal)", probDecimal4(p)),
			Answer:      probDecimal4(ans),
			Explanation: fmt.Sprintf("A variância é (1-p)/p^2: %s dividido por %s ao quadrado é igual a %s.", probDecimal4(1-p), probDecimal4(p), probDecimal4(ans)),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": probDecimal4(ans)},
		}
	}
}
