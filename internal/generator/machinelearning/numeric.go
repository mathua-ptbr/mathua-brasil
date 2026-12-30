package machinelearning

// The numeric machine-learning concepts: least-squares slope and prediction,
// accuracy, precision and recall from classification counts, the ridge penalty,
// explained variance percentage in principal component analysis and nearest-neighbour distance.
//
// Converted to parametric generators scaling with ctx.Difficulty using mathutil primitives
// and structured three-subgoal cognitive derivations in explanations.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerNumeric(reg *generator.Registry) {
	reg.Register("ml.linreg.least_squares", &leastSquaresGen{})
	reg.Register("ml.linreg.predict", &predictGen{})
	reg.Register("ml.eval.accuracy", &accuracyGen{})
	reg.Register("ml.eval.precision", &precisionGen{})
	reg.Register("ml.eval.recall", &recallGen{})
	reg.Register("ml.reg.ridge_penalty", &ridgePenaltyGen{})
	reg.Register("ml.pca.variance_percent", &variancePercentGen{})
	reg.Register("ml.knn.nearest_distance", &nearestDistanceGen{})
}

func smallInt(lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return lo + rand.Intn(hi-lo+1)
}

// leastSquaresGen fits a line to three non-collinear points using ordinary least squares.
type leastSquaresGen struct{}

func (g *leastSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxM := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	m := 1 + rand.Intn(maxM)
	maxB := mathutil.ScaleInt(ctx.Difficulty, 5, 20)
	b := rand.Intn(2*maxB+1) - maxB

	deltas := []int{-2, -1, 1, 2}
	delta := deltas[rand.Intn(len(deltas))]

	y0 := b
	y1 := m + b + delta
	y2 := 2*m + b

	// Ensure the slope is not read off from any coordinate. A printed coordinate
	// equal to the slope, or to its negative, repeats the answer in the stem: the
	// answer 10 next to a point (1, -10) is a leak even though no coordinate is
	// the slope itself.
	for b == 0 || y0 == m || y1 == m || y2 == m || y0 == -m || y1 == -m || y2 == -m {
		b = rand.Intn(2*maxB+1) - maxB
		delta = deltas[rand.Intn(len(deltas))]
		y0 = b
		y1 = m + b + delta
		y2 = 2*m + b
	}
	ans := strconv.Itoa(m)

	q := fmt.Sprintf("Ajuste uma reta aos pontos \\((0,%d)\\), \\((1,%d)\\) e \\((2,%d)\\). Qual é o coeficiente angular por mínimos quadrados?", y0, y1, y2)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. O coeficiente angular por mínimos quadrados ordinários para pontos (x_i, y_i) é m = Cov(x, y) / Var(x) = [Σ(x_i - x̄)(y_i - ȳ)] / [Σ(x_i - x̄)^2]. Para as coordenadas x (0, 1, 2), a média é x̄ = 1 e a soma das variâncias é Σ(x_i - 1)^2 = (-1)^2 + 0^2 + 1^2 = 2. A covariância se reduz a (y_2 - y_0) / 2.\n\nSubobjetivo 2: Substituir os parâmetros. Para as coordenadas (0, %d), (1, %d) e (2, %d), substitua os extremos y_0 = %d e y_2 = %d na fórmula dos mínimos quadrados: m = (%d - (%d)) / 2.\n\nSubobjetivo 3: Calcular e simplificar. Calcule a diferença %d - (%d) = %d. Dividindo por 2, obtém-se o coeficiente angular por mínimos quadrados m = %d / 2 = %d.",
		y0, y1, y2, y0, y2, y2, y0, y2, y0, y2-y0, y2-y0, m)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"b":      strconv.Itoa(y0),
			"y1":     strconv.Itoa(y1),
			"y2":     strconv.Itoa(y2),
			"answer": ans,
		},
	}
}

// predictGen evaluates the fitted regression line at a given query point.
type predictGen struct{}

func (g *predictGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxM := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	m := 1 + rand.Intn(maxM)
	maxB := mathutil.ScaleInt(ctx.Difficulty, 5, 20)
	b := rand.Intn(2*maxB+1) - maxB
	maxX := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
	x := 2 + rand.Intn(maxX)
	pred := m*x + b
	// A prediction equal to the slope or to the input can be read off the
	// question instead of computed, which happens for intercepts like b = -3 with
	// m = 2 and x = 3. Redraw the intercept until the prediction is its own
	// number.
	for pred == m || pred == x {
		b = rand.Intn(2*maxB+1) - maxB
		pred = m*x + b
	}
	ans := strconv.Itoa(pred)

	q := fmt.Sprintf("Um modelo foi ajustado como \\(\\hat{y} = %dx %+d\\). Encontre o valor previsto de \\(\\hat{y}\\) quando \\(x = %d\\).", m, b, x)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A previsão em um modelo linear univariado ajustado ŷ = mx + b é avaliada substituindo diretamente o ponto de consulta x na equação.\n\nSubobjetivo 2: Substituir os parâmetros. Insira o coeficiente angular m = %d, o intercepto b = %d e o valor de consulta x = %d: ŷ = %d(%d) %+d.\n\nSubobjetivo 3: Calcular e simplificar. Multiplique e some: ŷ = %d %+d = %d.",
		m, b, x, m, x, b, m*x, b, pred)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"m":      strconv.Itoa(m),
			"b":      strconv.Itoa(b),
			"x":      strconv.Itoa(x),
			"answer": ans,
		},
	}
}

// accuracyGen evaluates classification accuracy as an exact integer percentage.
type accuracyGen struct{}

func (g *accuracyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	denoms := []int{10, 20, 25, 50}
	total := denoms[rand.Intn(len(denoms))]
	correct := 2 + rand.Intn(total-3)
	pct := 100 * correct / total

	tp := 1 + rand.Intn(correct-1)
	tn := correct - tp
	incorrect := total - correct
	fp := 1
	if incorrect > 1 {
		fp = 1 + rand.Intn(incorrect-1)
	}
	fn := incorrect - fp
	ans := strconv.Itoa(pct)

	q := fmt.Sprintf("Um classificador binário tem %d verdadeiros positivos, %d verdadeiros negativos, %d falsos positivos e %d falsos negativos. Qual é a sua acurácia, em porcentagem inteira?", tp, tn, fp, fn)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A acurácia de classificação é igual à proporção de previsões corretas em relação ao total de instâncias: Acurácia = [(VP + VN) / (VP + VN + FP + FN)] · 100%%.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua VP = %d, VN = %d, FP = %d e FN = %d: Acurácia = [(%d + %d) / (%d + %d + %d + %d)] · 100%%.\n\nSubobjetivo 3: Calcular e simplificar. O total de previsões corretas é %d + %d = %d em %d amostras totais. Divida para encontrar a acurácia: (%d / %d) · 100%% = %d%%.",
		tp, tn, fp, fn, tp, tn, tp, tn, fp, fn, tp, tn, correct, total, correct, total, pct)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"tp":     strconv.Itoa(tp),
			"tn":     strconv.Itoa(tn),
			"fp":     strconv.Itoa(fp),
			"fn":     strconv.Itoa(fn),
			"answer": ans,
		},
	}
}

// precisionGen evaluates precision as an exact whole percentage.
type precisionGen struct{}

func (g *precisionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	denoms := []int{10, 20, 25, 50}
	total := denoms[rand.Intn(len(denoms))]
	tp := 1 + rand.Intn(total-1)
	fp := total - tp
	pct := 100 * tp / total
	ans := strconv.Itoa(pct)

	q := fmt.Sprintf("Um classificador produz %d verdadeiros positivos e %d falsos positivos. Qual é a sua precisão, em porcentagem inteira?", tp, fp)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A precisão mede a proporção de previsões positivas que são realmente positivas: Precisão = [VP / (VP + FP)] · 100%%.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua os verdadeiros positivos VP = %d e os falsos positivos FP = %d: Precisão = [%d / (%d + %d)] · 100%%.\n\nSubobjetivo 3: Calcular e simplificar. O total de previsões positivas é %d + %d = %d. Calcule a precisão: (%d / %d) · 100%% = %d%%.",
		tp, fp, tp, tp, fp, tp, fp, total, tp, total, pct)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"tp":     strconv.Itoa(tp),
			"fp":     strconv.Itoa(fp),
			"answer": ans,
		},
	}
}

// recallGen evaluates recall as an exact whole percentage.
type recallGen struct{}

func (g *recallGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	denoms := []int{10, 20, 25, 50}
	total := denoms[rand.Intn(len(denoms))]
	tp := 1 + rand.Intn(total-1)
	fn := total - tp
	pct := 100 * tp / total
	ans := strconv.Itoa(pct)

	q := fmt.Sprintf("Dos casos positivos em um conjunto de teste, %d foram encontrados e %d foram perdidos. Qual é a revocação, em porcentagem inteira?", tp, fn)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A revocação mede a proporção de casos positivos reais detectados com sucesso: Revocação = [VP / (VP + FN)] · 100%%.\n\nSubobjetivo 2: Substituir os parâmetros. Substitua os positivos detectados VP = %d e os positivos perdidos FN = %d: Revocação = [%d / (%d + %d)] · 100%%.\n\nSubobjetivo 3: Calcular e simplificar. O total de casos positivos reais é %d + %d = %d. Calcule a revocação: (%d / %d) · 100%% = %d%%.",
		tp, fn, tp, tp, fn, tp, fn, total, tp, total, pct)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"tp":     strconv.Itoa(tp),
			"fn":     strconv.Itoa(fn),
			"answer": ans,
		},
	}
}

// ridgePenaltyGen computes the L2 penalty term lambda * (w1^2 + w2^2).
type ridgePenaltyGen struct{}

func (g *ridgePenaltyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	maxLambda := mathutil.ScaleInt(ctx.Difficulty, 3, 10)
	lambda := 1 + rand.Intn(maxLambda)
	maxW := mathutil.ScaleInt(ctx.Difficulty, 3, 8)
	w1 := 1 + rand.Intn(maxW)
	w2 := 1 + rand.Intn(maxW)
	penalty := lambda * (w1*w1 + w2*w2)
	ans := strconv.Itoa(penalty)

	q := fmt.Sprintf("Uma regressão ridge tem pesos %d e %d e força de penalidade %d. Qual é o valor do termo de penalidade L2 \\(\\lambda(w_1^2 + w_2^2)\\)?", w1, w2, lambda)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. O termo de penalidade de regularização L2 ridge é definido como R(w) = λ · (w_1^2 + w_2^2).\n\nSubobjetivo 2: Substituir os parâmetros. Substitua a força de penalidade λ = %d e os pesos w_1 = %d e w_2 = %d: R(w) = %d · ((%d)^2 + (%d)^2).\n\nSubobjetivo 3: Calcular e simplificar. Calcule os pesos ao quadrado (%d)^2 + (%d)^2 = %d + %d = %d. Multiplique pela força de penalidade: R(w) = %d · %d = %d.",
		lambda, w1, w2, lambda, w1, w2, w1, w2, w1*w1, w2*w2, w1*w1+w2*w2, lambda, w1*w1+w2*w2, penalty)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"w1":     strconv.Itoa(w1),
			"w2":     strconv.Itoa(w2),
			"lambda": strconv.Itoa(lambda),
			"answer": ans,
		},
	}
}

// variancePercentGen computes PCA explained variance percentage.
type variancePercentGen struct{}

func (g *variancePercentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Draw the answer first, then build eigenvalues that produce it exactly. A
	// fixed pool of seven ratios made this concept serve seven answers however
	// often a learner met it.
	pct := 10 + rand.Intn(81)
	k := 2 + rand.Intn(mathutil.ScaleInt(ctx.Difficulty, 1, 4))
	// λ2 = k(100 - pct); it equals pct at pct = 80, k = 4, which would print the
	// answer as an eigenvalue.
	for k*(100-pct) == pct {
		k++
	}
	lam1 := k * pct
	lam2 := k * (100 - pct)
	ans := strconv.Itoa(pct)

	q := fmt.Sprintf("Uma análise de componentes principais encontra dois autovalores, %d e %d. Qual porcentagem da variância total é explicada pela primeira componente?", lam1, lam2)
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. Na análise de componentes principais, a porcentagem da variância total explicada pela primeira componente é Variância Explicada = [λ_1 / (λ_1 + λ_2)] · 100%%.\n\nSubobjetivo 2: Substituir os parâmetros. Insira os autovalores λ_1 = %d e λ_2 = %d: Variância Explicada = [%d / (%d + %d)] · 100%%.\n\nSubobjetivo 3: Calcular e simplificar. A variância total é %d + %d = %d. Calcule a porcentagem: (%d / %d) · 100%% = %d%%.",
		lam1, lam2, lam1, lam1, lam2, lam1, lam2, lam1+lam2, lam1, lam1+lam2, pct)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"lam1":   strconv.Itoa(lam1),
			"lam2":   strconv.Itoa(lam2),
			"answer": ans,
		},
	}
}

// nearestDistanceGen evaluates squared Euclidean distance to the nearest training point.
type nearestDistanceGen struct{}

func (g *nearestDistanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	best := 1 << 30
	var bx, by int
	pts := [][2]int{}
	dists := []int{}
	for i := 0; i < 3; i++ {
		x := smallInt(-6, 6)
		y := smallInt(-6, 6)
		if x == 0 && y == 0 {
			x = 1
		}
		pts = append(pts, [2]int{x, y})
		d := x*x + y*y
		dists = append(dists, d)
		if d < best {
			best, bx, by = d, x, y
		}
	}
	ans := strconv.Itoa(best)

	q := fmt.Sprintf("Um classificador de vizinho mais próximo possui os pontos de treino \\((%d,%d)\\), \\((%d,%d)\\) e \\((%d,%d)\\). Qual é a distância ao quadrado da origem até o mais próximo deles?",
		pts[0][0], pts[0][1], pts[1][0], pts[1][1], pts[2][0], pts[2][1])
	exp := fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula geral. A distância euclidiana ao quadrado da origem (0, 0) até o ponto (x, y) é d^2 = x^2 + y^2. Um classificador de vizinho mais próximo seleciona o ponto que minimiza essa distância ao quadrado.\n\nSubobjetivo 2: Substituir os parâmetros. Calcule a distância ao quadrado até cada ponto candidato: d_1^2 = (%d)^2 + (%d)^2 = %d, d_2^2 = (%d)^2 + (%d)^2 = %d e d_3^2 = (%d)^2 + (%d)^2 = %d.\n\nSubobjetivo 3: Calcular e simplificar. Comparando as distâncias ao quadrado, min(%d, %d, %d) resulta no valor mínimo %d no ponto mais próximo (%d, %d).",
		pts[0][0], pts[0][1], dists[0], pts[1][0], pts[1][1], dists[1], pts[2][0], pts[2][1], dists[2], dists[0], dists[1], dists[2], best, bx, by)

	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: exp,
		Facts: map[string]string{
			"answer": ans,
		},
	}
}
