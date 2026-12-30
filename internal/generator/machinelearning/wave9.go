package machinelearning

// Wave 9 machine-learning concept: log loss as a proper scoring rule. The
// generator uses base-2 probabilities of the form 1/2^k so every answer is an
// exact integer number of bits.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave9(reg *generator.Registry) {
	reg.Register("ml.eval.log_loss", &w9LogLossGen{})
}

type w9LogLossGen struct{}

func (g *w9LogLossGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	k := 1 + rand.Intn(20)
	n := 2 + rand.Intn(8)
	f := map[string]string{}
	w9MI(f, "k", k)
	w9MI(f, "n", n)
	switch kp {
	case 1:
		return w9MP(kp, fmt.Sprintf("Um exemplo positivo é previsto com probabilidade 1/%d. Qual é a sua perda logarítmica em bits? (digite um número)", 1<<k), strconv.Itoa(k),
			fmt.Sprintf("Para um rótulo positivo, a perda logarítmica é -log2(p). Com p=1/%d, o valor é %d bits.", 1<<k, k), f)
	case 2:
		bitWord := "bits"
		if k == 1 {
			bitWord = "bit"
		}
		return w9MP(kp, fmt.Sprintf("%d exemplos positivos são previstos, cada um com probabilidade 1/%d. Qual é a perda logarítmica total em bits? (digite um número)", n, 1<<k), strconv.Itoa(n*k),
			fmt.Sprintf("Cada exemplo contribui com %d %s, então %d exemplos contribuem com %d bits.", k, bitWord, n, n*k), f)
	default:
		return w9MP(kp, fmt.Sprintf("Em %d exemplos positivos, o modelo A sempre prevê 1/2 e o modelo B prevê 1/%d. Quantos bits extras o modelo B usa no total? (digite um número)", n, 1<<k), strconv.Itoa((k-1)*n),
			fmt.Sprintf("O modelo A usa %d bits e o modelo B usa %d bits. O extra é %d bits.", n, k*n, (k-1)*n), f)
	}
}

func w9MI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9MP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}
