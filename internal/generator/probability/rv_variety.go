package probability

import (
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type varianceGen struct{}

func (g *varianceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 2 + rand.Intn(2)
	values := make([]int, n)
	weights := make([]int, n)
	for i := 0; i < n; i++ {
		values[i] = rand.Intn(6)
	}
	for i := 0; i < n-1; i++ {
		weights[i] = 1 + rand.Intn(8)
	}
	// The last weight closes the total to a round number, which keeps the
	// arithmetic exact in integers.
	used := 0
	for i := 0; i < n-1; i++ {
		used += weights[i]
	}
	weights[n-1] = 10 - used%10
	if weights[n-1] <= 0 {
		weights[n-1] += 10
	}
	den := 0
	for _, w := range weights {
		den += w
	}

	sw, sw2 := 0, 0
	for i := 0; i < n; i++ {
		sw += values[i] * weights[i]
		sw2 += values[i] * values[i] * weights[i]
	}
	num := den*sw2 - sw*sw
	answer := decimal6(float64(num) / float64(den*den))

	vals := make([]string, n)
	wts := make([]string, n)
	for i := 0; i < n; i++ {
		vals[i] = strconv.Itoa(values[i])
		wts[i] = strconv.Itoa(weights[i])
	}
	return generator.Problem{
		Question: "Uma variável aleatória discreta X assume os valores " + strings.Join(vals, ", ") +
			" com probabilidades proporcionais aos pesos " + strings.Join(wts, ", ") +
			" (os pesos somam " + strconv.Itoa(den) + "). Qual é Var(X) = E[X²] − (E[X])²? (insira um decimal)",
		Answer: answer,
		Explanation: "E[X] é a média ponderada " + strconv.Itoa(sw) + "/" + strconv.Itoa(den) +
			", e E[X²] é " + strconv.Itoa(sw2) + "/" + strconv.Itoa(den) +
			". Subtraindo o quadrado da média, obtém-se " + answer + ".",
		Facts: map[string]string{
			"values":  strings.Join(vals, ","),
			"weights": strings.Join(wts, ","),
			"den":     strconv.Itoa(den),
			"answer":  answer,
		},
	}
}
