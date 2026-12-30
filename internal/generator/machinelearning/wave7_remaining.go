package machinelearning

// Wave 7 machine learning, remaining batch. Answers are exact integers.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave7Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ml.reg.elastic_net":          "elastic_net",
		"ml.reg.polynomial":           "polynomial",
		"ml.svm.soft_margin":          "soft_margin",
		"ml.cluster.dbscan":           "dbscan",
		"ml.cluster.hierarchical":     "hierarchical",
		"ml.unsupervised.autoencoder": "autoencoder",
		"ml.optim.sgd":                "sgd",
		"ml.data.leakage":             "leakage",
	} {
		reg.Register(id, &w7MLRemainingGen{kind: kind})
	}
}

type w7MLRemainingGen struct{ kind string }

func (g *w7MLRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "elastic_net":
		return w7MRElastic(kp)
	case "polynomial":
		return w7Polynomial(kp)
	case "soft_margin":
		return w7SoftMargin(kp)
	case "dbscan":
		return w7DBSCAN(kp)
	case "hierarchical":
		return w7Hierarchical(kp)
	case "autoencoder":
		return w7Autoencoder(kp)
	case "sgd":
		return w7SGD(kp)
	case "leakage":
		return w7Leakage(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w7MRElastic(kp int) generator.Problem {
	l1 := w7MR(1, 5)
	l2 := w7MR(1, 5)
	w := w7MR(-3, 3)
	f := map[string]string{"l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2), "w": strconv.Itoa(w)}
	switch kp {
	case 1:
		ans := l1*w7Abs(w) + l2*w*w
		return w7M(kp, fmt.Sprintf("Um modelo elastic-net tem \\(\\lambda_1=%d\\), \\(\\lambda_2=%d\\) e peso \\(w=%d\\). Qual é a penalidade combinada \\(\\lambda_1|w|+\\lambda_2w^2\\)?", l1, l2, w), strconv.Itoa(ans),
			"O termo L1 é linear em |w| e o termo L2 é quadrático.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("Para \\(\\lambda_1=%d\\) e \\(\\lambda_2=%d\\), qual é o denominador de mistura \\(\\lambda_1+\\lambda_2\\)?", l1, l2), strconv.Itoa(l1+l2),
			"O parâmetro de mistura é a razão de uma penalidade pela soma.", f)
	default:
		c := w7MR(-5, 5)
		lambda := l1 + l2
		ans := c - lambda
		if c < 0 {
			ans = c + lambda
		}
		if w7Abs(c) <= lambda {
			ans = 0
		}
		f["c"] = strconv.Itoa(c)
		f["lambda"] = strconv.Itoa(lambda)
		return w7M(kp, fmt.Sprintf("Para uma correlação elastic-net \\(c=%d\\) e penalidade combinada \\(\\lambda=%d\\), qual é o coeficiente com limiar suave?", c, lambda), strconv.Itoa(ans),
			"A penalidade combinada é a soma das penalidades L1 e L2.", f)
	}
}

func w7Polynomial(kp int) generator.Problem {
	x := w7MR(-3, 3)
	d := w7MR(1, 12)
	w := w7MR(-3, 3)
	pow := 1
	for i := 0; i < d; i++ {
		pow *= x
	}
	f := map[string]string{"x": strconv.Itoa(x), "d": strconv.Itoa(d), "w": strconv.Itoa(w)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("Qual é a característica polinomial \\(x^d\\) para \\(x=%d\\) e \\(d=%d\\)?", x, d), strconv.Itoa(pow),
			fmt.Sprintf("\\(%d^%d=%d\\).", x, d, pow), f)
	case 2:
		return w7M(kp, fmt.Sprintf("Uma regressão polinomial usa características até o grau %d. Qual é o grau do modelo?", d), strconv.Itoa(d),
			"O maior grau das características é o grau do modelo.", f)
	default:
		return w7M(kp, fmt.Sprintf("Um modelo polinomial com coeficiente \\(w=%d\\) prevê \\(w x^d\\) para \\(x=%d\\) e \\(d=%d\\). Qual é a previsão?", w, x, d), strconv.Itoa(w*pow),
			fmt.Sprintf("\\((%d)(%d)=%d\\).", w, pow, w*pow), f)
	}
}

func w7SoftMargin(kp int) generator.Problem {
	n := w7MR(1, 4)
	slacks := make([]int, 3)
	sum := 0
	for i := range slacks {
		slacks[i] = w7MR(0, 4)
		sum += slacks[i]
	}
	norms := []int{1, 2, 4, 5, 10}
	norm := norms[rand.Intn(len(norms))]
	C := w7MR(1, 12)
	f := map[string]string{"sum": strconv.Itoa(sum), "norm": strconv.Itoa(norm), "C": strconv.Itoa(C), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("Uma SVM de margem suave tem valores de folga %v. Qual é a folga total?", slacks), strconv.Itoa(sum),
			"Some as variáveis de folga individuais.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("Uma SVM de margem suave tem norma do peso %d. Qual é 10 vezes a margem geométrica \\(2/\\|w\\|\\)?", norm), strconv.Itoa(20/norm),
			fmt.Sprintf("\\(2/%d=%d\\).", norm, 2/norm), f)
	default:
		return w7M(kp, fmt.Sprintf("Em uma SVM de margem suave com C=%d, qual C produz a margem menor: o C atual ou um C maior? Digite 1 para o atual e 2 para o maior.", C), "2",
			"Um C maior penaliza mais a folga e geralmente produz uma margem menor.", f)
	}
}

func w7DBSCAN(kp int) generator.Problem {
	n := w7MR(4, 8)
	labels := make([]int, n)
	clusters := w7MR(1, 3)
	noise := 0
	for i := range labels {
		if rand.Intn(4) == 0 {
			labels[i] = -1
			noise++
		} else {
			labels[i] = rand.Intn(clusters)
		}
	}
	f := map[string]string{"n": strconv.Itoa(n), "clusters": strconv.Itoa(clusters), "noise": strconv.Itoa(noise)}
	f["labels"] = fmt.Sprintf("%v", labels)
	switch kp {
	case 1:
		minPts := w7MR(2, 4)
		neighbors := w7MR(0, 5)
		is := 0
		if neighbors >= minPts {
			is = 1
		}
		f["minPts"] = strconv.Itoa(minPts)
		f["neighbors"] = strconv.Itoa(neighbors)
		return w7M(kp, fmt.Sprintf("Um ponto do DBSCAN tem %d vizinhos e minPts=%d. Ele é um ponto central? Digite 1 para sim e 0 para não.", neighbors, minPts), strconv.Itoa(is),
			"Um ponto é um ponto central quando o tamanho da sua vizinhança é pelo menos minPts.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("Uma execução do DBSCAN rotula %d pontos como %v. Quantos agrupamentos estão presentes, ignorando o ruído?", n, labels), strconv.Itoa(clusters),
			"Conte os rótulos não negativos distintos.", f)
	default:
		return w7M(kp, fmt.Sprintf("Uma execução do DBSCAN rotula %d pontos como %v. Quantos pontos de ruído existem?", n, labels), strconv.Itoa(noise),
			"Pontos de ruído são rotulados com -1.", f)
	}
}

func w7Hierarchical(kp int) generator.Problem {
	d1 := w7MR(1, 4)
	d2 := d1 + w7MR(1, 4)
	d3 := d2 + w7MR(1, 4)
	f := map[string]string{"d1": strconv.Itoa(d1), "d2": strconv.Itoa(d2), "d3": strconv.Itoa(d3)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("Um agrupamento hierárquico faz fusões nas distâncias %d, %d e %d. Qual é a distância da primeira fusão?", d1, d2, d3), strconv.Itoa(d1),
			"A primeira fusão usa a menor distância.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("Para as distâncias de fusão %d, %d e %d, qual é a altura do dendrograma?", d1, d2, d3), strconv.Itoa(d3),
			"A fusão mais alta define a altura do dendrograma.", f)
	default:
		return w7M(kp, fmt.Sprintf("Se um dendrograma é cortado na distância %d, quantos agrupamentos restam após as fusões em %d e %d?", d2, d1, d2), "2",
			"Cortar entre a segunda e a terceira fusão deixa os dois grupos formados pelas duas primeiras fusões.", f)
	}
}

func w7Autoencoder(kp int) generator.Problem {
	n := w7MR(3, 6)
	b := w7MR(1, n-1)
	h := w7MR(2, 5)
	f := map[string]string{"n": strconv.Itoa(n), "b": strconv.Itoa(b), "h": strconv.Itoa(h)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("Um autoencoder tem dimensão de entrada %d e dimensão de gargalo %d. Qual é a dimensão do gargalo?", n, b), strconv.Itoa(b),
			"O gargalo é a menor camada oculta.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("Um autoencoder tem dimensão de entrada %d e largura oculta %d. Se o codificador tem uma matriz de pesos, quantos pesos ele tem?", n, h), strconv.Itoa(n*h),
			"Uma camada densa tem pesos iguais à entrada vezes a saída.", f)
	default:
		errs := []int{w7MR(-2, 2), w7MR(-2, 2), w7MR(-2, 2)}
		sum := 0
		for _, e := range errs {
			sum += e * e
		}
		f["errs"] = fmt.Sprintf("%v", errs)
		return w7M(kp, fmt.Sprintf("Um autoencoder tem erros de reconstrução %v. Qual é a perda de reconstrução quadrática?", errs), strconv.Itoa(sum),
			"Eleve cada erro ao quadrado e some.", f)
	}
}

func w7SGD(kp int) generator.Problem {
	w := w7MR(-5, 5)
	g := w7MR(1, 12)
	k := w7MR(1, 6)
	for g%k != 0 {
		g = w7MR(1, 12)
	}
	f := map[string]string{"w": strconv.Itoa(w), "g": strconv.Itoa(g), "k": strconv.Itoa(k)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("Uma atualização do SGD tem peso %d, gradiente %d e taxa de aprendizado 1/%d. Qual é o peso atualizado \\(w-g/k\\)?", w, g, k), strconv.Itoa(w-g/k),
			fmt.Sprintf("\\(%d-%d/%d=%d\\).", w, g, k, w-g/k), f)
	case 2:
		g1 := w7MR(1, 6)
		g2 := w7MR(1, 6)
		if (g1+g2)%2 != 0 {
			g2++
		}
		f["g1"] = strconv.Itoa(g1)
		f["g2"] = strconv.Itoa(g2)
		return w7M(kp, fmt.Sprintf("Um minilote tem gradientes %d e %d. Qual é o gradiente do minilote?", g1, g2), strconv.Itoa((g1+g2)/2),
			"Faça a média dos gradientes por exemplo.", f)
	default:
		return w7M(kp, fmt.Sprintf("Um passo do SGD usa taxa de aprendizado 1/%d. Qual é o denominador da taxa de aprendizado?", k), strconv.Itoa(k),
			"O denominador é o número de passos iguais.", f)
	}
}

func w7Leakage(kp int) generator.Problem {
	scenarios := []struct {
		text string
		leak int
		bad  int
	}{
		{"Padronizar o conjunto de dados completo antes da divisão", 1, 1},
		{"Usar apenas as linhas de treino para ajustar um escalonador", 0, 0},
		{"Adicionar a coluna alvo como característica", 1, 1},
		{"Selecionar características no conjunto de teste", 1, 1},
		{"Ajustar o pré-processamento dentro da validação cruzada", 0, 0},
	}
	s := scenarios[rand.Intn(len(scenarios))]
	f := map[string]string{"leak": strconv.Itoa(s.leak), "bad": strconv.Itoa(s.bad)}
	switch kp {
	case 1:
		return w7M(kp, fmt.Sprintf("O pipeline a seguir vaza informação de teste: %s? Digite 1 para sim e 0 para não.", s.text), strconv.Itoa(s.leak),
			"O vazamento ocorre quando informações de fora da dobra de treino afetam o treinamento.", f)
	case 2:
		return w7M(kp, fmt.Sprintf("O pipeline \"%s\" contamina uma característica com informação de teste? Digite 1 para sim e 0 para não.", s.text), strconv.Itoa(s.bad),
			"Características contaminadas carregam informação que não estará disponível no momento da predição.", f)
	default:
		return w7M(kp, fmt.Sprintf("O pipeline \"%s\" mantém as transformações de treino e teste separadas? Digite 1 para sim e 0 para não.", s.text), strconv.Itoa(1-s.bad),
			"Um pipeline limpo ajusta toda transformação apenas com os dados de treino.", f)
	}
}
