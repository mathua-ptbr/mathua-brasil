package abstract

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type cauchyGroupGen struct{}

func cauchyPrimes(n int) []int {
	out := []int{}
	for p := 2; p <= n; p++ {
		if n%p != 0 {
			continue
		}
		prime := true
		for d := 2; d*d <= p; d++ {
			if p%d == 0 {
				prime = false
				break
			}
		}
		if prime {
			out = append(out, p)
			for n%p == 0 {
				n /= p
			}
		}
	}
	return out
}

func (g *cauchyGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := abstractBridgeOrdinal(ctx)
	switch o {
	case 1:
		p := cauchyPrimes(13 + rand.Intn(30))
		prime := p[rand.Intn(len(p))]
		ans := prime - 1
		return generator.Problem{
			Question:    fmt.Sprintf("Um grupo cíclico tem ordem %d. Quantos de seus elementos têm ordem %d? (digite um número)", prime, prime),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("Um grupo cíclico de ordem prima %d tem %d elementos não identidade, e cada um tem ordem %d.", prime, ans, prime),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	case 2:
		n := 6 + rand.Intn(55)
		ps := cauchyPrimes(n)
		ans := len(ps)
		return generator.Problem{
			Question:    fmt.Sprintf("Um grupo tem ordem %d. O teorema de Cauchy garante um elemento de ordem prima para cada divisor primo distinto. Quantas dessas ordens primas são garantidas? (digite um número)", n),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("Os divisores primos distintos de %d são %v, então %d ordens primas são garantidas.", n, ps, ans),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	default:
		n := 6 + rand.Intn(55)
		ps := cauchyPrimes(n)
		ans := ps[len(ps)-1]
		return generator.Problem{
			Question:    fmt.Sprintf("Um grupo tem ordem %d. Qual é a maior ordem prima que o teorema de Cauchy garante? (digite um número)", n),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("Os divisores primos de %d são %v, e o maior é %d.", n, ps, ans),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	}
}
