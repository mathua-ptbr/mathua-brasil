package machinelearning

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The 2026 content expansion adds ten concepts whose questions are computed
// rather than recalled. Each concept carries one generator with three
// section-aware shapes, selected by GeneratorContext.KPOrdinal.
var mlBridgeKinds = map[string]string{
	"ml.svm.margin":           "svm_margin",
	"ml.svm.kernel":           "svm_kernel",
	"ml.naive_bayes":          "naive_bayes",
	"ml.bias_variance":        "bias_variance",
	"ml.mdp.bellman":          "bellman",
	"ml.cluster.em":           "cluster_em",
	"ml.feature.selection":    "feature_selection",
	"ml.multiclass":           "multiclass",
	"ml.nlp.embedding":        "nlp_embedding",
	"ml.optim.early_stopping": "early_stopping",
}

type mlBridgeGen struct{ kind string }

func (g *mlBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "svm_margin":
		return mlSVMarginProblem(o)
	case "svm_kernel":
		return mlSVMKernelProblem(o)
	case "naive_bayes":
		return mlNaiveBayesProblem(o)
	case "bias_variance":
		return mlBiasVarianceProblem(o)
	case "bellman":
		return mlBellmanProblem(o)
	case "cluster_em":
		return mlClusterEMProblem(o)
	case "feature_selection":
		return mlFeatureSelectionProblem(o)
	case "multiclass":
		return mlMulticlassProblem(o)
	case "nlp_embedding":
		return mlNLPEmbeddingProblem(o)
	case "early_stopping":
		return mlEarlyStoppingProblem(o)
	}
	return mlBridgeProblem(o, "Quanto é 2 + 2? (digite um número)", "4", "Dois mais dois é quatro.")
}

func mlBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		KPOrdinal:   o,
		Facts:       map[string]string{"answer": answer},
	}
}

func mlBridgeDecimal(v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		s = "0"
	}
	return s
}

func mlBridgePow(base, exp int) int {
	r := 1
	for i := 0; i < exp; i++ {
		r *= base
	}
	return r
}

func mlSVMarginProblem(o int) generator.Problem {
	switch o {
	case 1:
		triples := [][2]int{{3, 4}, {5, 12}, {8, 15}, {7, 24}, {20, 21}, {9, 40}}
		t := triples[rand.Intn(len(triples))]
		norm := math.Sqrt(float64(t[0]*t[0] + t[1]*t[1]))
		ans := 2 / norm
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma máquina de vetores de suporte tem vetor de pesos w = (%d, %d). Qual é a largura da sua margem, 2 dividido pela norma de w? (digite um decimal)", t[0], t[1]),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("A norma de w é a raiz quadrada de %d ao quadrado mais %d ao quadrado, então a largura da margem é 2 dividido por essa norma, aproximadamente %s.", t[0], t[1], mlBridgeDecimal(ans, 4)))
	case 2:
		a := 1 + rand.Intn(8)
		b := 1 + rand.Intn(8)
		ans := a*a + b*b
		return mlBridgeProblem(o,
			fmt.Sprintf("Para o vetor de pesos w = (%d, %d), qual é a norma ao quadrado de w? (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A norma ao quadrado é a soma dos quadrados: %d ao quadrado mais %d ao quadrado é igual a %d.", a, b, ans))
	default:
		widths := []string{"0.25", "0.4", "0.5", "1", "2", "4"}
		w := widths[rand.Intn(len(widths))]
		width, _ := strconv.ParseFloat(w, 64)
		ans := 2 / width
		return mlBridgeProblem(o,
			fmt.Sprintf("Um classificador de margem máxima tem largura de margem %s. Qual é a norma do seu vetor de pesos? (digite um decimal)", w),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("Como a largura da margem é 2 dividido pela norma, a norma é 2 dividido por %s, que é %s.", w, mlBridgeDecimal(ans, 4)))
	}
}

func mlSVMKernelProblem(o int) generator.Problem {
	switch o {
	case 1:
		x1, x2 := 1+rand.Intn(3), 1+rand.Intn(3)
		y1, y2 := 1+rand.Intn(3), 1+rand.Intn(3)
		c := rand.Intn(3)
		d := 2 + rand.Intn(2)
		dot := x1*y1 + x2*y2
		ans := mlBridgePow(dot+c, d)
		return mlBridgeProblem(o,
			fmt.Sprintf("Para o kernel polinomial (x escalar y + %d)^%d, avalie-o em x = (%d, %d) e y = (%d, %d). (digite um número)", c, d, x1, x2, y1, y2),
			strconv.Itoa(ans),
			fmt.Sprintf("O produto escalar é %d. Somando %d obtém-se %d, e elevando à potência %d obtém-se %d.", dot, c, dot+c, d, ans))
	case 2:
		x1, x2 := 1+rand.Intn(6), 1+rand.Intn(6)
		y1, y2 := 1+rand.Intn(6), 1+rand.Intn(6)
		ans := (x1-y1)*(x1-y1) + (x2-y2)*(x2-y2)
		return mlBridgeProblem(o,
			fmt.Sprintf("Um kernel RBF usa a distância ao quadrado entre x = (%d, %d) e y = (%d, %d). Qual é essa distância ao quadrado? (digite um número)", x1, x2, y1, y2),
			strconv.Itoa(ans),
			fmt.Sprintf("Subtraia as coordenadas para obter (%d, %d), depois some os quadrados: %d ao quadrado mais %d ao quadrado é igual a %d.", x1-y1, x2-y2, x1-y1, x2-y2, ans))
	default:
		n := 3 + rand.Intn(10)
		ans := n * (n + 1) / 2
		return mlBridgeProblem(o,
			fmt.Sprintf("Quantas entradas distintas há na matriz de kernel para %d pontos de treinamento? (digite um número)", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz é simétrica, então tem n ao quadrado entradas, mas apenas n vezes n mais um dividido por dois distintas, que é %d.", ans))
	}
}

func mlNaiveBayesProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 5 + rand.Intn(16)
		count := rand.Intn(n + 1)
		k := 2 + rand.Intn(4)
		ans := float64(count+1) / float64(n+k)
		return mlBridgeProblem(o,
			fmt.Sprintf("Um valor de atributo ocorre %d vezes em %d tentativas e tem %d valores possíveis. Usando suavização de Laplace, qual é a probabilidade estimada? (digite um decimal)", count, n, k),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("A suavização de Laplace adiciona um à contagem e %d ao denominador, resultando em %d dividido por %d, aproximadamente %s.", k, count+1, n+k, mlBridgeDecimal(ans, 4)))
	case 2:
		k := 2 + rand.Intn(3)
		d := 2 + rand.Intn(5)
		v := 2 + rand.Intn(4)
		ans := k * d * v
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo de naive Bayes multinomial tem %d classes, %d atributos e %d valores por atributo. Quantas probabilidades condicionais ele armazena? (digite um número)", k, d, v),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada par classe e atributo precisa de uma probabilidade por valor, então a contagem é %d vezes %d vezes %d, que é igual a %d.", k, d, v, ans))
	default:
		k := 2 + rand.Intn(3)
		d := 2 + rand.Intn(6)
		ans := k * (2*d + 1)
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo de naive Bayes de Bernoulli tem %d classes e %d atributos binários. Quantos parâmetros ele armazena, incluindo as probabilidades a priori das classes? (digite um número)", k, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada classe armazena duas probabilidades por atributo mais uma probabilidade a priori, então o total é %d vezes a quantidade 2 vezes %d mais 1, que é %d.", k, d, ans))
	}
}

func mlBiasVarianceProblem(o int) generator.Problem {
	switch o {
	case 1:
		b := float64(1+rand.Intn(5)) / 10
		v := float64(1+rand.Intn(5)) / 10
		noise := float64(1+rand.Intn(3)) / 10
		ans := b*b + v + noise
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo tem viés %s, variância %s e ruído irredutível %s. Qual é o seu erro quadrático esperado? (digite um decimal)", mlBridgeDecimal(b, 1), mlBridgeDecimal(v, 1), mlBridgeDecimal(noise, 1)),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("O erro é o viés ao quadrado mais a variância mais o ruído: %s ao quadrado mais %s mais %s é igual a %s.", mlBridgeDecimal(b, 1), mlBridgeDecimal(v, 1), mlBridgeDecimal(noise, 1), mlBridgeDecimal(ans, 4)))
	case 2:
		b := float64(1+rand.Intn(5)) / 10
		ans := b * b
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo tem viés %s. Qual é o seu viés ao quadrado? (digite um decimal)", mlBridgeDecimal(b, 1)),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("Elevar o viés ao quadrado dá %s ao quadrado, que é %s.", mlBridgeDecimal(b, 1), mlBridgeDecimal(ans, 4)))
	default:
		v := 1 + rand.Intn(9)
		n := 2 + rand.Intn(4)
		ans := float64(v) / float64(n)
		return mlBridgeProblem(o,
			fmt.Sprintf("Cada uma de %d previsões independentes tem variância %d. Qual é a variância da sua média? (digite um decimal)", n, v),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("A média divide a variância pelo número de previsões, então o resultado é %d dividido por %d, que é %s.", v, n, mlBridgeDecimal(ans, 4)))
	}
}

func mlBellmanProblem(o int) generator.Problem {
	switch o {
	case 1:
		r1 := 1 + rand.Intn(20)
		v1 := 2 * (1 + rand.Intn(10))
		r2 := 1 + rand.Intn(20)
		v2 := 2 * (1 + rand.Intn(10))
		a1 := float64(r1) + 0.5*float64(v1)
		a2 := float64(r2) + 0.5*float64(v2)
		ans := math.Max(a1, a2)
		return mlBridgeProblem(o,
			fmt.Sprintf("Um estado tem duas ações. A ação um dá recompensa %d e depois valor %d. A ação dois dá recompensa %d e depois valor %d. Com fator de desconto 0,5, qual é o valor ótimo? (digite um decimal)", r1, v1, r2, v2),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("Os dois valores das ações são %s e %s, e o ótimo de Bellman é o maior deles, %s.", mlBridgeDecimal(a1, 4), mlBridgeDecimal(a2, 4), mlBridgeDecimal(ans, 4)))
	case 2:
		r0 := 1 + rand.Intn(10)
		r1 := 1 + rand.Intn(10)
		r2 := 1 + rand.Intn(10)
		ans := float64(r0) + 0.5*float64(r1) + 0.25*float64(r2)
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma cadeia determinística dá recompensas %d, depois %d, depois %d. Com fator de desconto 0,5, qual é o valor do primeiro estado? (digite um decimal)", r0, r1, r2),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("Some as recompensas com fatores de desconto um, um meio e um quarto para obter %s.", mlBridgeDecimal(ans, 4)))
	default:
		s := 2 + rand.Intn(9)
		a := 2 + rand.Intn(8)
		ans := s * a
		return mlBridgeProblem(o,
			fmt.Sprintf("Um processo de decisão de Markov tabular tem %d estados e %d ações. Quantos valores de estado-ação ele armazena? (digite um número)", s, a),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada par estado e ação precisa de um valor, então a tabela tem %d vezes %d igual a %d entradas.", s, a, ans))
	}
}

func mlClusterEMProblem(o int) generator.Problem {
	switch o {
	case 1:
		vals := []int{1, 2, 4, 5, 10}
		p := vals[rand.Intn(len(vals))]
		q := vals[rand.Intn(len(vals))]
		for q == p {
			q = vals[rand.Intn(len(vals))]
		}
		ans := float64(p) / float64(p+q)
		return mlBridgeProblem(o,
			fmt.Sprintf("Dois componentes de mistura com pesos iguais têm densidades %d e %d em um ponto. Qual é a responsabilidade do primeiro componente? (digite um decimal)", p, q),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("A responsabilidade é a primeira densidade dividida pela soma, %d dividido por %d, que é %s.", p, p+q, mlBridgeDecimal(ans, 4)))
	case 2:
		k := 2 + rand.Intn(3)
		d := 1 + rand.Intn(4)
		cov := d * (d + 1) / 2
		ans := k*(d+cov) + (k - 1)
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma mistura gaussiana tem %d componentes em %d dimensões com covariâncias completas. Quantos parâmetros livres ela tem? (digite um número)", k, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada componente precisa de %d médias, %d entradas de covariância e um peso. Com um peso fixado, o total é %d vezes %d mais %d, igual a %d.", d, cov, k, d+cov, k-1, ans))
	default:
		k := 2 + rand.Intn(4)
		d := 2 + rand.Intn(4)
		ans := k * d * (d + 1) / 2
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma mistura gaussiana tem %d componentes em %d dimensões com matrizes de covariância completas. Quantas entradas de covariância ela armazena? (digite um número)", k, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada covariância completa tem d vezes d mais um dividido por dois entradas, então o total é %d vezes %d vezes %d dividido por dois, que é %d.", k, d, d+1, ans))
	}
}

func mlFeatureSelectionProblem(o int) generator.Problem {
	switch o {
	case 1:
		d := 2 + rand.Intn(11)
		ans := 1 << d
		return mlBridgeProblem(o,
			fmt.Sprintf("Quantos subconjuntos de características podem ser formados a partir de %d características? (digite um número)", d),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada característica é incluída ou excluída, então há 2 elevado a %d igual a %d subconjuntos.", d, ans))
	case 2:
		d := 3 + rand.Intn(13)
		ans := d * (d - 1) / 2
		return mlBridgeProblem(o,
			fmt.Sprintf("Quantos pares distintos de características existem entre %d características? (digite um número)", d),
			strconv.Itoa(ans),
			fmt.Sprintf("Escolha duas de %d sem considerar a ordem: %d vezes %d dividido por dois igual a %d.", d, d, d-1, ans))
	default:
		rs := []string{"0", "0.5", "0.75", "0.8", "0.9", "0.95"}
		r := rs[rand.Intn(len(rs))]
		rf, _ := strconv.ParseFloat(r, 64)
		ans := 1 / (1 - rf)
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma característica tem correlação múltipla ao quadrado %s com as outras características. Qual é o seu fator de inflação de variância? (digite um decimal)", r),
			mlBridgeDecimal(ans, 4),
			fmt.Sprintf("O fator de inflação de variância é um dividido por um menos %s, que é %s.", r, mlBridgeDecimal(ans, 4)))
	}
}

func mlMulticlassProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 3 + rand.Intn(8)
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma estratégia um-contra-todos lida com %d classes. Quantos classificadores binários ela treina? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("Um classificador separa cada classe do restante, então %d classes precisam de %d classificadores.", k, k))
	case 2:
		k := 3 + rand.Intn(8)
		ans := k * (k - 1) / 2
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma estratégia um-contra-um lida com %d classes. Quantos classificadores binários ela treina? (digite um número)", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Há um classificador por par não ordenado de classes, então a contagem é %d vezes %d dividido por dois igual a %d.", k, k-1, ans))
	default:
		n := 4 + rand.Intn(20)
		k := 3 + rand.Intn(8)
		ans := n * k
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo softmax pontua %d exemplos em %d classes. Quantas pontuações ele produz? (digite um número)", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada exemplo recebe uma pontuação por classe, então o total é %d vezes %d igual a %d.", n, k, ans))
	}
}

func mlNLPEmbeddingProblem(o int) generator.Problem {
	switch o {
	case 1:
		v := 100 + rand.Intn(4901)
		dims := []int{50, 100, 200, 300}
		d := dims[rand.Intn(len(dims))]
		ans := v * d
		return mlBridgeProblem(o,
			fmt.Sprintf("Uma tabela de embeddings cobre %d tokens com vetores de dimensão %d. Quantos números ela armazena? (digite um número)", v, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada token tem um vetor, então a tabela tem %d vezes %d igual a %d entradas.", v, d, ans))
	case 2:
		w := 1 + rand.Intn(5)
		n := 10 + rand.Intn(41)
		ans := 2 * w * n
		return mlBridgeProblem(o,
			fmt.Sprintf("Um modelo skip-gram usa tamanho de janela %d sobre %d tokens. Aproximadamente quantos pares centro-contexto ele forma, ignorando efeitos de borda? (digite um número)", w, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada token forma par com até %d tokens de cada lado, então a contagem é 2 vezes %d vezes %d igual a %d.", w, w, n, ans))
	default:
		d1 := 50 + 50*rand.Intn(5)
		d2 := 50 + 50*rand.Intn(5)
		ans := d1 + d2
		return mlBridgeProblem(o,
			fmt.Sprintf("Dois espaços de embedding têm dimensões %d e %d. Após concatená-los, qual é a dimensão do vetor? (digite um número)", d1, d2),
			strconv.Itoa(ans),
			fmt.Sprintf("A concatenação coloca os vetores lado a lado, então as dimensões se somam: %d mais %d igual a %d.", d1, d2, ans))
	}
}

func mlEarlyStoppingProblem(o int) generator.Problem {
	switch o {
	case 1:
		b := 5 + rand.Intn(26)
		p := 2 + rand.Intn(9)
		ans := b + p
		return mlBridgeProblem(o,
			fmt.Sprintf("A melhor época de validação é %d e a paciência é %d. Em qual época o early stopping é acionado? (digite um número)", b, p),
			strconv.Itoa(ans),
			fmt.Sprintf("O treinamento continua por %d épocas sem melhora após a época %d, então ele para na época %d.", p, b, ans))
	case 2:
		total := 40 + rand.Intn(61)
		b := 5 + rand.Intn(26)
		p := 2 + rand.Intn(9)
		if b+p >= total {
			total = b + p + 10
		}
		ans := total - b - p
		return mlBridgeProblem(o,
			fmt.Sprintf("O treinamento tem orçamento para %d épocas, a melhor época é %d e a paciência é %d. Quantas épocas orçadas são economizadas? (digite um número)", total, b, p),
			strconv.Itoa(ans),
			fmt.Sprintf("A parada ocorre na época %d, então %d menos %d igual a %d épocas do orçamento não são executadas.", b+p, total, b+p, ans))
	default:
		b := 5 + rand.Intn(31)
		return mlBridgeProblem(o,
			fmt.Sprintf("O early stopping seleciona a época com a melhor métrica de validação. Se essa época é %d, qual checkpoint é restaurado? (digite o número da época)", b),
			strconv.Itoa(b),
			fmt.Sprintf("O checkpoint da época %d é restaurado porque teve o melhor desempenho de validação.", b))
	}
}
