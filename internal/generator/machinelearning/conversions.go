package machinelearning

// The second batch of multiple-choice concepts turned into computed questions.
//
// Machine learning asked a learner to recognise a definition twenty-nine times
// out of forty-five. These ten have an answer that is a number, so they keep
// their content and lose only the option list: a mean squared error, a
// perceptron's predictions, a rectified forward pass, one gradient-descent
// step, an L2 penalty, a fold size, a one-hot width, a convolutional
// parameter count, an expected calibration error and one momentum update.
//
// Every generator publishes the numbers its answer follows from, so the test
// recomputes the answer rather than trusting the arithmetic here.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---------------------------------------------------------------------------
// Mean squared error
// ---------------------------------------------------------------------------

type mseConvertedGen struct{}

func (g *mseConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	for attempt := 0; attempt < 100; attempt++ {
		t0 := rand.Intn(10) + 2
		t1 := rand.Intn(10) + 2
		t2 := rand.Intn(10) + 2

		d0 := rand.Intn(13) - 6
		d1 := rand.Intn(13) - 6
		d2 := rand.Intn(13) - 6
		sumSq := d0*d0 + d1*d1 + d2*d2
		if sumSq == 0 || sumSq%3 != 0 {
			continue
		}

		p0 := t0 + d0
		p1 := t1 + d1
		p2 := t2 + d2
		if p0 < 0 || p1 < 0 || p2 < 0 {
			continue
		}

		mse := sumSq / 3
		if p0 == mse || p1 == mse || p2 == mse || t0 == mse || t1 == mse || t2 == mse {
			continue
		}

		ansStr := strconv.Itoa(mse)
		return generator.Problem{
			Question: fmt.Sprintf("Um modelo prevê %d, %d e %d para três alvos que são %d, %d e %d. Qual é o erro quadrático médio?",
				p0, p1, p2, t0, t1, t2),
			Answer: ansStr,
			Explanation: fmt.Sprintf("Os erros são %d, %d e %d. Seus quadrados somam %d, e dividir pelas três amostras dá um erro quadrático médio de %d.",
				d0, d1, d2, sumSq, mse),
			Facts: map[string]string{
				"predictions": fmt.Sprintf("%d, %d, %d", p0, p1, p2),
				"targets":     fmt.Sprintf("%d, %d, %d", t0, t1, t2),
				"answer":      ansStr,
			},
		}
	}

	return generator.Problem{
		Question:    "Um modelo prevê 1, 6 e 0 para três alvos que são 3, 5 e 2. Qual é o erro quadrático médio?",
		Answer:      "3",
		Explanation: "Os erros são -2, 1 e -2. Seus quadrados somam 9, e dividindo por três obtém-se um erro quadrático médio de 3.",
		Facts: map[string]string{
			"predictions": "1, 6, 0",
			"targets":     "3, 5, 2",
			"answer":      "3",
		},
	}
}

// ---------------------------------------------------------------------------
// Perceptron predictions
// ---------------------------------------------------------------------------

type perceptronConvertedGen struct{}

func (g *perceptronConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	w1 := smallInt(-3, 3)
	w2 := smallInt(-3, 3)
	b := smallInt(-2, 2)
	type point struct{ x1, x2 int }
	points := []point{{x1: 1, x2: 1}, {x1: 2, x2: 1}, {x1: 1, x2: 2}}
	positives := 0
	for _, p := range points {
		if w1*p.x1+w2*p.x2+b > 0 {
			positives++
		}
	}
	return generator.Problem{
		Question: fmt.Sprintf("Um perceptron tem pesos %d e %d e viés %d, e prevê +1 quando a soma ponderada mais o viés é positiva. Para quantos dos pontos (1, 1), (2, 1) e (1, 2) ele prevê +1?",
			w1, w2, b),
		Answer: fmt.Sprintf("%d", positives),
		Explanation: fmt.Sprintf("As somas ponderadas mais o viés em (1, 1), (2, 1) e (1, 2) são %d, %d e %d, então %d dos três são positivas.",
			w1+w2+b, 2*w1+w2+b, w1+2*w2+b, positives),
		Facts: map[string]string{
			"weights": fmt.Sprintf("%d, %d", w1, w2),
			"bias":    fmt.Sprintf("%d", b),
			"answer":  fmt.Sprintf("%d", positives),
		},
	}
}

// ---------------------------------------------------------------------------
// A rectified forward pass
// ---------------------------------------------------------------------------

type forwardPassConvertedGen struct{}

func (g *forwardPassConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	w1 := smallInt(-2, 3)
	w2 := smallInt(-2, 3)
	x1 := smallInt(1, 3)
	x2 := smallInt(1, 3)
	b := smallInt(-3, 2)
	raw := w1*x1 + w2*x2 + b
	out := raw
	if out < 0 {
		out = 0
	}
	return generator.Problem{
		Question: fmt.Sprintf("Um neurônio calcula \\(%d \\cdot %d + %d \\cdot %d + %d\\) e então aplica o retificador, que substitui um valor negativo por zero. Qual é a sua saída?",
			w1, x1, w2, x2, b),
		Answer: fmt.Sprintf("%d", out),
		Explanation: fmt.Sprintf("A soma ponderada mais o viés é %d. O retificador a deixa inalterada quando é positiva e retorna zero caso contrário, então a saída é %d.",
			raw, out),
		Facts: map[string]string{
			"weights": fmt.Sprintf("%d, %d", w1, w2),
			"inputs":  fmt.Sprintf("%d, %d", x1, x2),
			"bias":    fmt.Sprintf("%d", b),
			"answer":  fmt.Sprintf("%d", out),
		},
	}
}

// ---------------------------------------------------------------------------
// One gradient-descent step
// ---------------------------------------------------------------------------

type gradientDescentConvertedGen struct{}

func (g *gradientDescentConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	weight := smallInt(4, 20)
	gradient := smallInt(1, 5)
	rate := smallInt(1, 3)
	next := weight - rate*gradient
	return generator.Problem{
		Question: fmt.Sprintf("Um peso é %d, o gradiente da perda em relação a ele é %d, e a taxa de aprendizado é %d. Qual é o peso após um passo de descida do gradiente?",
			weight, gradient, rate),
		Answer: fmt.Sprintf("%d", next),
		Explanation: fmt.Sprintf("A descida do gradiente subtrai a taxa de aprendizado vezes o gradiente, então o novo peso é %d menos %d vezes %d, que é %d.",
			weight, rate, gradient, next),
		Facts: map[string]string{
			"weight":        fmt.Sprintf("%d", weight),
			"gradient":      fmt.Sprintf("%d", gradient),
			"learning_rate": fmt.Sprintf("%d", rate),
			"answer":        fmt.Sprintf("%d", next),
		},
	}
}

// ---------------------------------------------------------------------------
// The L2 penalty
// ---------------------------------------------------------------------------

type regularizationConvertedGen struct{}

func (g *regularizationConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	lambda := smallInt(1, 4)
	w1 := smallInt(-4, 4)
	w2 := smallInt(-4, 4)
	penalty := lambda * (w1*w1 + w2*w2)
	return generator.Problem{
		Question: fmt.Sprintf("A regularização L2 com força %d adiciona a penalidade \\(\\lambda (w_1^2 + w_2^2)\\) à perda. Para pesos %d e %d, qual é a penalidade adicionada?",
			lambda, w1, w2),
		Answer: fmt.Sprintf("%d", penalty),
		Explanation: fmt.Sprintf("Os pesos ao quadrado são %d e %d. Sua soma é %d, e multiplicando pela força %d obtém-se uma penalidade de %d.",
			w1*w1, w2*w2, w1*w1+w2*w2, lambda, penalty),
		Facts: map[string]string{
			"lambda":  fmt.Sprintf("%d", lambda),
			"weights": fmt.Sprintf("%d, %d", w1, w2),
			"answer":  fmt.Sprintf("%d", penalty),
		},
	}
}

// ---------------------------------------------------------------------------
// Fold size in cross-validation
// ---------------------------------------------------------------------------

type validationConvertedGen struct{}

func (g *validationConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	folds := smallInt(3, 10)
	perFold := smallInt(8, 40)
	samples := folds * perFold
	return generator.Problem{
		Question: fmt.Sprintf("Um conjunto de dados tem %d exemplos e é dividido em %d partições de tamanho igual para validação cruzada. Quantos exemplos há em cada partição?",
			samples, folds),
		Answer: fmt.Sprintf("%d", perFold),
		Explanation: fmt.Sprintf("Partições iguais dividem os %d exemplos em %d grupos, então cada partição contém %d exemplos.",
			samples, folds, perFold),
		Facts: map[string]string{
			"samples":   fmt.Sprintf("%d", samples),
			"folds":     fmt.Sprintf("%d", folds),
			"fold_size": fmt.Sprintf("%d", perFold),
			"answer":    fmt.Sprintf("%d", perFold),
		},
	}
}

// ---------------------------------------------------------------------------
// One-hot width with drop-first
// ---------------------------------------------------------------------------

type oneHotConvertedGen struct{}

func (g *oneHotConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	categories := smallInt(4, 12)
	columns := categories - 1
	return generator.Problem{
		Question: fmt.Sprintf("Uma característica categórica tem %d categorias. A codificação one-hot com drop-first mantém uma coluna a menos que o número de categorias, para que as colunas não sejam colineares. Quantas colunas ela usa?",
			categories),
		Answer: fmt.Sprintf("%d", columns),
		Explanation: fmt.Sprintf("Sem drop-first haveria %d colunas, uma por categoria. Removendo a primeira categoria restam %d colunas.",
			categories, columns),
		Facts: map[string]string{
			"categories": fmt.Sprintf("%d", categories),
			"columns":    fmt.Sprintf("%d", columns),
			"answer":     fmt.Sprintf("%d", columns),
		},
	}
}

// ---------------------------------------------------------------------------
// Parameters in a convolutional layer
// ---------------------------------------------------------------------------

type cnnConvertedGen struct{}

func (g *cnnConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kernel := 3
	if rand.Intn(2) == 1 {
		kernel = 5
	}
	inChannels := smallInt(1, 4)
	outChannels := smallInt(4, 32)
	parameters := (kernel*kernel*inChannels + 1) * outChannels
	return generator.Problem{
		Question: fmt.Sprintf("Uma camada convolucional tem um kernel %d por %d, %d canais de entrada, %d canais de saída e um viés por canal de saída. Quantos parâmetros treináveis ela tem?",
			kernel, kernel, inChannels, outChannels),
		Answer: fmt.Sprintf("%d", parameters),
		Explanation: fmt.Sprintf("Cada canal de saída possui um kernel por canal de entrada, então tem %d vezes %d pesos mais um viés, que é %d. Em %d canais de saída isso dá %d parâmetros.",
			kernel*kernel, inChannels, kernel*kernel*inChannels+1, outChannels, parameters),
		Facts: map[string]string{
			"kernel":       fmt.Sprintf("%d", kernel),
			"in_channels":  fmt.Sprintf("%d", inChannels),
			"out_channels": fmt.Sprintf("%d", outChannels),
			"answer":       fmt.Sprintf("%d", parameters),
		},
	}
}

// ---------------------------------------------------------------------------
// Expected calibration error
// ---------------------------------------------------------------------------

type calibrationConvertedGen struct{}

func (g *calibrationConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The gap and the bin weights are drawn, and the answer is the weighted average of the
	// gaps, so the arithmetic is exact: the weights are multiples of 20 out of 100 and the
	// gaps are multiples of 5, which keeps the division integral.
	gaps := []int{5, 10, 15, 20, 25}
	confs := []int{70, 75, 80, 85, 90, 95}
	k := rand.Intn(4) + 1 // bin one holds 20k of the 100 examples
	n1, n2 := 20*k, 100-20*k
	g1 := gaps[rand.Intn(len(gaps))]
	g2 := gaps[rand.Intn(len(gaps))]
	conf1 := confs[rand.Intn(len(confs))]
	conf2 := confs[rand.Intn(len(confs))]
	acc1 := conf1 - g1
	acc2 := conf2 - g2
	if acc1 <= 0 || acc2 <= 0 {
		acc1, acc2 = conf1, conf2
		g1, g2 = 0, 0
	}
	weighted := n1*g1 + n2*g2
	ece := weighted / 100
	return generator.Problem{
		Question: fmt.Sprintf("Um modelo é verificado em duas faixas de confiança. A primeira contém %d exemplos com %d por cento de acurácia a %d por cento de confiança; a segunda contém %d exemplos com %d por cento de acurácia a %d por cento de confiança. Qual é o erro de calibração esperado, em pontos percentuais?",
			n1, acc1, conf1, n2, acc2, conf2),
		Answer: fmt.Sprintf("%d", ece),
		Explanation: fmt.Sprintf("As diferenças entre acurácia e confiança são %d e %d pontos. Ponderando-as pelos %d e %d exemplos e dividindo por %d obtém-se um erro de calibração esperado de %d pontos.",
			g1, g2, n1, n2, n1+n2, ece),
		Facts: map[string]string{
			"bin_one": fmt.Sprintf("%d examples, %d accuracy, %d confidence", n1, acc1, conf1),
			"bin_two": fmt.Sprintf("%d examples, %d accuracy, %d confidence", n2, acc2, conf2),
			"samples": fmt.Sprintf("%d", n1+n2),
			"answer":  fmt.Sprintf("%d", ece),
		},
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// ---------------------------------------------------------------------------
// One momentum update
// ---------------------------------------------------------------------------

type momentumConvertedGen struct{}

func (g *momentumConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	velocity := 2 * smallInt(1, 5)
	gradient := smallInt(1, 4)
	weight := smallInt(6, 20)
	rate := smallInt(1, 2)
	nextVelocity := velocity/2 + gradient
	next := weight - rate*nextVelocity
	return generator.Problem{
		Question: fmt.Sprintf("O momento com fator 0,5 mantém uma velocidade de %d, o novo gradiente é %d, a taxa de aprendizado é %d e o peso atual é %d. Com a atualização \\(v \\leftarrow 0.5v + g\\) e \\(w \\leftarrow w - \\alpha v\\), qual é o novo peso?",
			velocity, gradient, rate, weight),
		Answer: fmt.Sprintf("%d", next),
		Explanation: fmt.Sprintf("A velocidade se torna metade de %d mais %d, que é %d. O peso então cai %d vezes %d, então se torna %d.",
			velocity, gradient, nextVelocity, rate, nextVelocity, next),
		Facts: map[string]string{
			"velocity":      fmt.Sprintf("%d", velocity),
			"gradient":      fmt.Sprintf("%d", gradient),
			"momentum":      "0.5",
			"learning_rate": fmt.Sprintf("%d", rate),
			"weight":        fmt.Sprintf("%d", weight),
			"answer":        fmt.Sprintf("%d", next),
		},
	}
}

// registerConversions registers the concepts of this batch that used to be
// multiple choice. Their old registrations are removed from Register, because
// a concept id may be registered only once.
func registerConversions(reg *generator.Registry) {
	reg.Register("ml.loss.mse", &mseConvertedGen{})
	reg.Register("ml.perceptron", &perceptronConvertedGen{})
	reg.Register("ml.forward_pass", &forwardPassConvertedGen{})
	reg.Register("ml.gradient_descent", &gradientDescentConvertedGen{})
	reg.Register("ml.regularization", &regularizationConvertedGen{})
	reg.Register("ml.validation", &validationConvertedGen{})
	reg.Register("ml.data.onehot", &oneHotConvertedGen{})
	reg.Register("ml.arch.cnn", &cnnConvertedGen{})
	reg.Register("ml.eval.calibration", &calibrationConvertedGen{})
	reg.Register("ml.optim.momentum", &momentumConvertedGen{})
}
