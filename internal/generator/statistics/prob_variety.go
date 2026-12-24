package statistics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// statTrim renders a chi-square value without trailing zeros, so an exact zero
// reads 0 rather than 0.000000.
func statTrim(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e6)/1e6, 'f', -1, 64)
}

type sampleSpaceGen struct{}

func (g *sampleSpaceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		sides := 4 + rand.Intn(17)
		return generator.Problem{
			Question:    fmt.Sprintf("Um dado tem %d faces. Quantos resultados há no espaço amostral ao lançá-lo uma vez?", sides),
			Answer:      strconv.Itoa(sides),
			Explanation: fmt.Sprintf("Cada face é um resultado, então o espaço amostral tem %d elementos.", sides),
		}
	case 1:
		flips := 1 + rand.Intn(5)
		n := 1 << flips
		return generator.Problem{
			Question:    fmt.Sprintf("Uma moeda é lançada %d vezes. Quantos resultados há no espaço amostral?", flips),
			Answer:      strconv.Itoa(n),
			Explanation: fmt.Sprintf("Cada lançamento dobra a contagem, então %d lançamentos dão 2^%d = %d resultados ordenados.", flips, flips, n),
		}
	case 2:
		sides := 4 + rand.Intn(9)
		n := 2 * sides
		return generator.Problem{
			Question:    fmt.Sprintf("Um dado com %d lados é lançado e uma moeda é jogada. Quantos resultados há no espaço amostral?", sides),
			Answer:      strconv.Itoa(n),
			Explanation: fmt.Sprintf("O dado fornece %d resultados e a moeda fornece 2, então pelo princípio multiplicativo há %d.", sides, n),
		}
	case 3:
		suits := 2 + rand.Intn(3)
		ranks := 6 + rand.Intn(8)
		n := suits * ranks
		return generator.Problem{
			Question:    fmt.Sprintf("Um baralho tem %d naipes e %d valores. Quantas cartas distintas existem?", suits, ranks),
			Answer:      strconv.Itoa(n),
			Explanation: fmt.Sprintf("Cada naipe contém cada valor, então o baralho tem %d vezes %d = %d cartas.", suits, ranks, n),
		}
	default:
		sections := 3 + rand.Intn(10)
		return generator.Problem{
			Question:    fmt.Sprintf("Um ponteiro giratório tem %d setores igualmente prováveis. Quantos resultados há no espaço amostral de um giro?", sections),
			Answer:      strconv.Itoa(sections),
			Explanation: fmt.Sprintf("Cada setor é um resultado, então há %d.", sections),
		}
	}
}

type chiSquareTestGen struct{}

func (g *chiSquareTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + rand.Intn(4)
	expected := 10
	observed := make([]int, k)
	total := 0
	for i := 0; i < k-1; i++ {
		d := rand.Intn(9) - 4
		if d == 0 {
			d = 3
		}
		observed[i] = expected + d
		total += observed[i]
	}
	observed[k-1] = expected*k - total

	chi := 0.0
	parts := make([]string, k)
	for i := 0; i < k; i++ {
		diff := observed[i] - expected
		chi += float64(diff*diff) / float64(expected)
		parts[i] = fmt.Sprintf("%d", diff*diff)
	}
	obsParts := make([]string, len(observed))
	for i, o := range observed {
		obsParts[i] = strconv.Itoa(o)
	}
	obs := strings.Join(obsParts, ", ")
	return generator.Problem{
		Question: fmt.Sprintf("Um teste de aderência compara as contagens observadas %s com %d contagens esperadas de %d cada. Qual é o qui-quadrado = soma (O - E)^2/E?", obs, k, expected),
		Answer:   statTrim(chi),
		Explanation: fmt.Sprintf(
			"Subtraia a contagem esperada de cada contagem observada, eleve ao quadrado e divida por %d. As diferenças ao quadrado são %s, então a soma é %s.",
			expected, joinStrings(parts), statTrim(chi)),
		Facts: map[string]string{
			"k":        strconv.Itoa(k),
			"expected": repeatInt(expected, k),
			"observed": obs,
			"answer":   statTrim(chi),
		},
	}
}

// repeatInt renders the same count k times, which is what the batch test reads
// to recompute chi-square independently.
func repeatInt(v, k int) string {
	parts := make([]string, k)
	for i := range parts {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

// joinStrings joins with commas for the explanation text.
func joinStrings(parts []string) string {
	return strings.Join(parts, ", ")
}
