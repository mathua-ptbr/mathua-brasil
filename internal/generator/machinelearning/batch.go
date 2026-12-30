package machinelearning

// The 2026-10-18 machine-learning batch: twelve concepts that take the domain
// from 33 to the target of 45.
//
// The survey found that the domain's missing pieces are not more named
// architectures: the CNN lesson already teaches output-size arithmetic, the
// validation lesson already teaches leakage, the gradient-descent lesson
// already teaches the learning-rate trade, the overfitting lesson already
// teaches capacity, and the transformer lesson already teaches softmax
// attention. The batch therefore fills the gaps those lessons point at but do
// not own: the sigmoid and log loss family behind logistic regression, the
// absolute-error counterpart to MSE, the confusion matrix and F1 that the
// accuracy/precision/recall lessons name but never build, feature scaling and
// one-hot encoding, class imbalance, k-means, and the decision-tree family
// (Gini impurity and bagging).
//
// Seven of the twelve are numeric, which raises the domain from 24 of 33
// multiple-choice to 29 of 45. Every numeric generator publishes the facts its
// answer follows from, so the tests recompute the answer from those facts
// instead of comparing a string with itself. The multiple-choice generators
// use generator.MultipleChoice, so every distractor is a real option the router
// has to reject.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("ml.activation.sigmoid", &sigmoidGen{})
	reg.Register("ml.logistic.regression", &logisticRegressionGen{})
	reg.Register("ml.grad.vanishing", &vanishingGradientGen{})
	reg.Register("ml.loss.mae", &maeGen{})
	reg.Register("ml.eval.confusion", &confusionMatrixGen{})
	reg.Register("ml.eval.f1", &f1Gen{})
	reg.Register("ml.cluster.kmeans", &kmeansGen{})
	reg.Register("ml.data.scaling", &scalingGen{})
	reg.Register("ml.data.imbalance", &imbalanceGen{})
	reg.Register("ml.tree.gini", &giniGen{})
	reg.Register("ml.tree.ensemble", &ensembleGen{})
}

// ---------------------------------------------------------------------------
// 1. Sigmoid activation
// ---------------------------------------------------------------------------

type sigmoidGen struct{}

func (g *sigmoidGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if rand.Intn(5) == 0 {
		return generator.Problem{
			Question:    "A sigmoide é sigma(x) = 1/(1+e^-x). Qual é o limite de sigma(x) quando x tende ao infinito? (digite um número)",
			Answer:      "1",
			Explanation: "À medida que x cresce, e^-x tende a 0, então a fração tende a 1.",
			Facts: map[string]string{
				"kind":   "limit",
				"x":      "0",
				"answer": "1",
			},
		}
	}

	cleanK := []int{1, 3, 4, 7, 9, 15, 19, 24, 39, 49, 99}
	k := cleanK[rand.Intn(len(cleanK))]

	if k == 1 {
		return generator.Problem{
			Question:    "A sigmoide é sigma(x) = 1/(1+e^-x). Qual é sigma(0)? (digite um decimal)",
			Answer:      "0.5",
			Explanation: "e^0 = 1, então sigma(0) = 1/(1+1) = 0,5.",
			Facts: map[string]string{
				"kind":   "value",
				"x":      "0",
				"answer": "0.5",
			},
		}
	}

	isPositive := rand.Intn(2) == 1
	var xVal, val float64
	var q, ex string
	if isPositive {
		xVal = math.Log(float64(k))
		val = float64(k) / float64(k+1)
		ansStr := strconv.FormatFloat(val, 'g', -1, 64)
		q = fmt.Sprintf("A sigmoide é sigma(x) = 1/(1+e^-x). Qual é sigma(ln %d)? (digite um decimal)", k)
		ex = fmt.Sprintf("e^(-ln %d) = 1/%d, então sigma(ln %d) = 1/(1+1/%d) = %d/%d = %s.", k, k, k, k, k, k+1, ansStr)
		return generator.Problem{
			Question:    q,
			Answer:      ansStr,
			Explanation: ex,
			Facts: map[string]string{
				"kind":   "value",
				"x":      strconv.FormatFloat(xVal, 'g', -1, 64),
				"answer": ansStr,
			},
		}
	}

	xVal = -math.Log(float64(k))
	val = 1.0 / float64(1+k)
	ansStr := strconv.FormatFloat(val, 'g', -1, 64)
	q = fmt.Sprintf("A sigmoide é sigma(x) = 1/(1+e^-x). Qual é sigma(-ln %d)? (digite um decimal)", k)
	ex = fmt.Sprintf("e^(ln %d) = %d, então sigma(-ln %d) = 1/(1+%d) = 1/%d = %s.", k, k, k, k, k+1, ansStr)
	return generator.Problem{
		Question:    q,
		Answer:      ansStr,
		Explanation: ex,
		Facts: map[string]string{
			"kind":   "value",
			"x":      strconv.FormatFloat(xVal, 'g', -1, 64),
			"answer": ansStr,
		},
	}
}

// ---------------------------------------------------------------------------
// 2. Logistic regression
// ---------------------------------------------------------------------------

type logisticRegressionGen struct{}

func (g *logisticRegressionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return logisticRegressionProblem()
}

// ---------------------------------------------------------------------------
// 3. Vanishing and exploding gradients
// ---------------------------------------------------------------------------

type vanishingGradientGen struct{}

func (g *vanishingGradientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return vanishingGradientProblem()
}

// ---------------------------------------------------------------------------
// 4. Mean absolute error (numeric)
// ---------------------------------------------------------------------------

type maeGen struct{}

func (g *maeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question  string
		answer    string
		residuals []int
		reason    string
	}
	claims := []claim{
		{
			question: "Um modelo tem resíduos 1, -2, 3 e 0. Qual é o erro absoluto médio? (digite um decimal)",
			answer:   "1.5", residuals: []int{1, -2, 3, 0},
			reason: "Os resíduos absolutos são 1, 2, 3 e 0, cuja soma é 6; dividindo por 4, obtém-se 1,5.",
		},
		{
			question: "Um modelo tem resíduos 2, -2, 4 e -4. Qual é o erro absoluto médio? (digite um número)",
			answer:   "3", residuals: []int{2, -2, 4, -4},
			reason: "Os resíduos absolutos são 2, 2, 4 e 4, cuja soma é 12; dividindo por 4, obtém-se 3.",
		},
		{
			question: "As previsões são 3 e 5 e os valores-alvo são 1 e 5. Qual é o erro absoluto médio? (digite um número)",
			answer:   "1", residuals: []int{2, 0},
			reason: "Os resíduos são 2 e 0, então o erro absoluto médio é (2 + 0)/2 = 1.",
		},
		{
			question: "Um modelo tem resíduos -1, 3 e 2. Qual é o erro absoluto médio? (digite um número)",
			answer:   "2", residuals: []int{-1, 3, 2},
			reason: "Os resíduos absolutos são 1, 3 e 2, cuja soma é 6; dividindo por 3, obtém-se 2.",
		},
		{
			question: "Um modelo tem resíduos 0, 0, 0 e 8. Qual é o erro absoluto médio? (digite um número)",
			answer:   "2", residuals: []int{0, 0, 0, 8},
			reason: "Os resíduos absolutos somam 8, e dividindo por 4 obtém-se 2.",
		},
		{
			question: "Um modelo tem resíduos 5 e -5. Qual é o erro absoluto médio? (digite um número)",
			answer:   "5", residuals: []int{5, -5},
			reason: "Ambos os resíduos absolutos são 5, então a média deles é 5.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	parts := make([]string, len(c.residuals))
	for i, r := range c.residuals {
		parts[i] = strconv.Itoa(r)
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"residuals": strings.Join(parts, ","), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 5. The confusion matrix (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 6. The F1 score (numeric)
// ---------------------------------------------------------------------------

type f1Gen struct{}

func (g *f1Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question  string
		answer    string
		precision float64
		recall    float64
		reason    string
	}
	claims := []claim{
		{
			question: "Um classificador tem precisão 1 e revocação 0,6. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.75", precision: 1, recall: 0.6,
			reason: "F1 = 2*1*0.6/(1+0.6) = 1.2/1.6 = 0.75.",
		},
		{
			question: "Um classificador tem precisão 0,6 e revocação 0,4. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.48", precision: 0.6, recall: 0.4,
			reason: "F1 = 2*0.6*0.4/(0.6+0.4) = 0.48/1.0 = 0.48.",
		},
		{
			question: "Um classificador tem precisão 0,6 e revocação 0,9. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.72", precision: 0.6, recall: 0.9,
			reason: "F1 = 2*0.6*0.9/(0.6+0.9) = 1.08/1.5 = 0.72.",
		},
		{
			question: "Um classificador tem precisão 0,5 e revocação 0,75. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.6", precision: 0.5, recall: 0.75,
			reason: "F1 = 2*0.5*0.75/(0.5+0.75) = 0.75/1.25 = 0.6.",
		},
		{
			question: "Um classificador tem precisão 0,25 e revocação 1. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.4", precision: 0.25, recall: 1,
			reason: "F1 = 2*0.25*1/(0.25+1) = 0.5/1.25 = 0.4.",
		},
		{
			question: "Um classificador tem precisão 0,3 e revocação 0,7. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.42", precision: 0.3, recall: 0.7,
			reason: "F1 = 2*0.3*0.7/(0.3+0.7) = 0.42/1.0 = 0.42.",
		},
		{
			question: "Um classificador tem precisão 0,2 e revocação 0,8. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.32", precision: 0.2, recall: 0.8,
			reason: "F1 = 2*0.2*0.8/(0.2+0.8) = 0.32/1.0 = 0.32.",
		},
		{
			question: "Um classificador tem precisão 0,1 e revocação 0,9. Qual é a sua pontuação F1? (digite um decimal)",
			answer:   "0.18", precision: 0.1, recall: 0.9,
			reason: "F1 = 2*0.1*0.9/(0.1+0.9) = 0.18/1.0 = 0.18.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"precision": strconv.FormatFloat(c.precision, 'g', -1, 64),
			"recall":    strconv.FormatFloat(c.recall, 'g', -1, 64),
			"answer":    c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 7. k-means clustering (numeric)
// ---------------------------------------------------------------------------

type kmeansGen struct{}

func (g *kmeansGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		points   [][2]int
		axis     string
		reason   string
	}
	claims := []claim{
		{
			question: "Os pontos (0, 0) e (2, 4) são atribuídos a um agrupamento de k-médias. Qual é a coordenada x do novo centroide? (digite um número)",
			answer:   "1", points: [][2]int{{0, 0}, {2, 4}}, axis: "x",
			reason: "O centroide calcula a média de cada coordenada: (0 + 2)/2 = 1 para x.",
		},
		{
			question: "Os pontos (0, 0) e (2, 4) são atribuídos a um agrupamento de k-médias. Qual é a coordenada y do novo centroide? (digite um número)",
			answer:   "2", points: [][2]int{{0, 0}, {2, 4}}, axis: "y",
			reason: "O centroide calcula a média de cada coordenada: (0 + 4)/2 = 2 para y.",
		},
		{
			question: "Os pontos (1, 1), (3, 5) e (5, 3) são atribuídos a um agrupamento de k-médias. Qual é a coordenada x do novo centroide? (digite um número)",
			answer:   "3", points: [][2]int{{1, 1}, {3, 5}, {5, 3}}, axis: "x",
			reason: "As coordenadas x 1, 3 e 5 têm média (1 + 3 + 5)/3 = 3.",
		},
		{
			question: "Os pontos (1, 1), (3, 5) e (5, 3) são atribuídos a um agrupamento de k-médias. Qual é a coordenada y do novo centroide? (digite um número)",
			answer:   "3", points: [][2]int{{1, 1}, {3, 5}, {5, 3}}, axis: "y",
			reason: "As coordenadas y 1, 5 e 3 têm média (1 + 5 + 3)/3 = 3.",
		},
		{
			question: "Os pontos (2, 2) e (4, 6) são atribuídos a um agrupamento k-means. Qual é a coordenada y do novo centroide? (digite um número)",
			answer:   "4", points: [][2]int{{2, 2}, {4, 6}}, axis: "y",
			reason: "As coordenadas y 2 e 6 têm média (2 + 6)/2 = 4.",
		},
		{
			question: "Os pontos (0, 4), (2, 0) e (4, 2) são atribuídos a um agrupamento k-means. Qual é a coordenada x do novo centroide? (digite um número)",
			answer:   "2", points: [][2]int{{0, 4}, {2, 0}, {4, 2}}, axis: "x",
			reason: "As coordenadas x 0, 2 e 4 têm média (0 + 2 + 4)/3 = 2.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	parts := make([]string, len(c.points))
	for i, p := range c.points {
		parts[i] = strconv.Itoa(p[0]) + "," + strconv.Itoa(p[1])
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"points": strings.Join(parts, ";"), "axis": c.axis, "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 8. Feature scaling (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 9. One-hot encoding
// ---------------------------------------------------------------------------

type oneHotGen struct{}

func (g *oneHotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question    string
		correct     string
		distractors []string
		reason      string
	}
	claims := []claim{
		{
			question:    "Uma característica categórica tem 4 categorias e a codificação one-hot mantém todas as colunas. Quantas colunas resultam?",
			correct:     "4",
			distractors: []string{"3", "1", "2"},
			reason:      "É criada uma coluna por categoria, então quatro categorias geram quatro colunas.",
		},
		{
			question:    "A codificação one-hot representa uma categoria como...",
			correct:     "um vetor com um único 1 e zeros nas demais posições",
			distractors: []string{"seu posto inteiro", "a média dos rótulos", "um vetor de todos uns"},
			reason:      "A categoria ativa recebe 1 e todas as outras colunas recebem 0, então nenhuma ordenação é implicada.",
		},
		{
			question:    "Por que descartar uma coluna na codificação one-hot antes de um modelo linear com intercepto?",
			correct:     "para evitar colinearidade perfeita",
			distractors: []string{"para reduzir o número de categorias", "para tornar os valores contínuos", "para remover valores ausentes"},
			reason:      "A coluna descartada é a soma das outras, então mantê-la torna a matriz de delineamento com posto deficiente em relação ao intercepto.",
		},
		{
			question:    "A codificação one-hot é destinada a qual entrada?",
			correct:     "uma característica categórica",
			distractors: []string{"uma característica contínua", "um alvo de regressão", "um valor ausente"},
			reason:      "A codificação existe porque as categorias não têm ordem numérica, ao contrário de uma característica contínua.",
		},
		{
			question:    "Para três categorias, o que o vetor one-hot [0, 1, 0] representa?",
			correct:     "a segunda categoria",
			distractors: []string{"a primeira categoria", "a terceira categoria", "todas as três categorias"},
			reason:      "O 1 está na segunda posição, então o vetor seleciona a segunda categoria.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	p := generator.MultipleChoice(c.question, c.correct, c.distractors...)
	p.Explanation = c.reason
	return p
}

// ---------------------------------------------------------------------------
// 10. Class imbalance
// ---------------------------------------------------------------------------

type imbalanceGen struct{}

func (g *imbalanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return imbalanceProblem()
}

// ---------------------------------------------------------------------------
// 11. Gini impurity (numeric)
// ---------------------------------------------------------------------------

type giniGen struct{}

func (g *giniGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		counts   []int
		reason   string
	}
	claims := []claim{
		{
			question: "Um nó de árvore de decisão contém 1 exemplo de uma classe e 1 de outra. Qual é sua impureza de Gini, 1 - soma(p_i^2)? (digite um decimal)",
			answer:   "0.5", counts: []int{1, 1},
			reason: "Cada classe tem probabilidade 1/2, então a impureza é 1 - (1/4 + 1/4) = 0,5.",
		},
		{
			question: "Um nó de árvore de decisão contém 3 exemplos de uma classe e 1 de outra. Qual é sua impureza de Gini, 1 - soma(p_i^2)? (digite um decimal)",
			answer:   "0.375", counts: []int{3, 1},
			reason: "As probabilidades são 3/4 e 1/4, então a impureza é 1 - (9/16 + 1/16) = 6/16 = 0,375.",
		},
		{
			question: "Um nó de árvore de decisão é puro: todos os 4 exemplos têm a mesma classe. Qual é a sua impureza de Gini, 1 - soma(p_i^2)? (digite um número)",
			answer:   "0", counts: []int{4, 0},
			reason: "Uma classe tem probabilidade 1 e o restante 0, então a impureza é 1 - 1 = 0.",
		},
		{
			question: "Um nó de árvore de decisão contém 2 exemplos de uma classe, 1 de uma segunda classe e 1 de uma terceira. Qual é a sua impureza de Gini, 1 - soma(p_i^2)? (digite um decimal)",
			answer:   "0.625", counts: []int{2, 1, 1},
			reason: "As probabilidades são 1/2, 1/4 e 1/4, então a impureza é 1 - (1/4 + 1/16 + 1/16) = 10/16 = 0,625.",
		},
		{
			question: "Um nó de árvore de decisão contém 3 exemplos de uma classe e 3 de outra. Qual é a sua impureza de Gini, 1 - soma(p_i^2)? (digite um decimal)",
			answer:   "0.5", counts: []int{3, 3},
			reason: "Cada classe tem probabilidade 1/2, então a impureza é 1 - (1/4 + 1/4) = 0,5.",
		},
		{
			question: "Um nó de árvore de decisão contém 2 exemplos de uma classe e 2 de outra. Qual é a sua impureza de Gini, 1 - soma(p_i^2)? (digite um decimal)",
			answer:   "0.5", counts: []int{2, 2},
			reason: "Cada classe tem probabilidade 1/2, então a impureza é 1 - (1/4 + 1/4) = 0,5.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	parts := make([]string, len(c.counts))
	for i, n := range c.counts {
		parts[i] = strconv.Itoa(n)
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"counts": strings.Join(parts, ","), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 12. Bagging and random forests
// ---------------------------------------------------------------------------

type ensembleGen struct{}

func (g *ensembleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return ensembleProblem()
}
