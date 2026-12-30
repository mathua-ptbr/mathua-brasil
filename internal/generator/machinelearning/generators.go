package machinelearning

import (
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func Register(reg *generator.Registry) {
	reg.Register("ml.backpropagation", &backpropGen{})
	reg.Register("ml.loss.cross_entropy", &crossEntropyGen{})
	reg.Register("ml.overfitting", &overfittingGen{})
	reg.Register("ml.regularization.dropout", &dropoutGen{})
	reg.Register("ml.arch.rnn", &rnnGen{})
	reg.Register("ml.optim.batchnorm", &batchNormGen{})
	reg.Register("ml.eval.roc", &rocGen{})
	reg.Register("ml.arch.transformer", &transformerGen{})
	reg.Register("ml.arch.gan", &ganGen{})
	reg.Register("ml.optim.adam", &adamDetailsGen{})
	reg.Register("ml.data.augmentation", &augmentationGen{})
	reg.Register("ml.nlp.transformer", &nlpTransformerGen{})
	reg.Register("ml.reinforcement.qlearning", &qlearningGen{})
	reg.Register("ml.reinforcement.policy_gradient", &policyGradientGen{})
	reg.Register("ml.nlp.bert", &bertGen{})
	reg.Register("ml.reinforcement.actor_critic", &actorCriticGen{})
	registerNumeric(reg)
	registerBatch(reg)
	registerConversions(reg)
	for id, kind := range mlBridgeKinds {
		reg.Register(id, &mlBridgeGen{kind: kind})
	}
	registerWave7(reg)
	registerWave7Remaining(reg)
	registerWave9(reg)
	registerWave9Remaining(reg)
	registerWave10(reg)
	registerWave22(reg)
}

type backpropGen struct{}

func (g *backpropGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{
			"Na retropropagação, qual regra do cálculo é usada para calcular gradientes através de múltiplas camadas?",
			"regra da cadeia",
			"A retropropagação aplica a regra da cadeia para calcular o gradiente da perda em relação a cada peso.",
		},
		{
			"A passagem direta calcula a ____ dados os dados de entrada.",
			"output",
			"A passagem direta propaga a entrada por cada camada para calcular a saída ou previsão da rede.",
		},
		{
			"A passagem reversa calcula o ____ da perda em relação a cada peso.",
			"gradient",
			"A passagem reversa usa a regra da cadeia para calcular o quanto cada peso contribuiu para o erro.",
		},
		{
			"Qual algoritmo de otimização usa os gradientes calculados pela retropropagação para atualizar os pesos?",
			"descida do gradiente",
			"A descida do gradiente atualiza os pesos na direção oposta ao gradiente para minimizar a perda.",
		},
		{
			"Em uma rede neural com ativação sigmoide, a derivada em x=0 é σ(0)(1-σ(0)). Qual é o valor? (digite um número)",
			"0.25",
			"A derivada da função sigmoide é \\(\\sigma(x)(1-\\sigma(x))\\); em x=0: 0,5·0,5=0,25, o que torna a retropropagação eficiente.",
		},
		{
			"O que a taxa de aprendizado controla na descida do gradiente com retropropagação?",
			"tamanho do passo",
			"A taxa de aprendizado determina o quão grande é o passo dado na direção do gradiente negativo.",
		},
		{
			"A retropropagação é uma aplicação da regra da ____ do cálculo multivariável.",
			"chain",
			"A regra da cadeia multivariável permite calcular como as mudanças em cada peso afetam a perda final.",
		},
		{
			"Qual é o nome do problema em que os gradientes se tornam muito pequenos em redes profundas, tornando o aprendizado lento?",
			"gradiente desvanecente",
			"Gradientes desvanecentes ocorrem quando os gradientes ficam progressivamente menores à medida que são retropropagados por muitas camadas.",
		},
		{
			"Qual função de ativação ajuda a mitigar o problema do gradiente desvanecente em comparação com a sigmoide?",
			"ReLU",
			"A ReLU (Unidade Linear Retificada) tem derivada 1 para entradas positivas, ajudando os gradientes a fluir por redes profundas.",
		},
		{
			"Na retropropagação, o gradiente de cada camada é calculado a partir do gradiente da camada que vem ____ dela na passagem direta. (digite uma palavra)",
			"after",
			"O gradiente de cada camada é calculado a partir do gradiente da camada que vem depois dela na passagem direta, então a informação do erro flui para trás a partir da saída.",
		},
	}
	e := entries[rand.Intn(len(entries))]

	return generator.Problem{
		Question:    e.question,
		Answer:      e.answer,
		Explanation: e.exp,
	}
}

type perceptronGen struct{}

func (g *perceptronGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"O que um perceptron calcula? (soma ponderada + ativação / convolução)", "soma ponderada + ativação", "Um perceptron calcula uma soma ponderada das entradas mais o viés, e então aplica uma função de ativação."},
		{"Um perceptron com pesos [0,5, -0,5] e viés 0, entradas [1,1] dá soma ponderada?", "0", "0.5*1 + (-0.5)*1 + 0 = 0."},
		{"A ativação do perceptron é tipicamente uma função ____.", "degrau (ou sinal)", "O perceptron original usa uma função degrau para produzir 0 ou 1."},
		{"Um único perceptron é capaz de resolver o XOR? (sim/não)", "não", "XOR não é linearmente separável, então um único perceptron não consegue resolvê-lo; precisa de uma rede multicamadas."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type mseGen struct{}

func (g *mseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"O erro quadrático médio entre a previsão 2 e o alvo 3 é?", "1", "MSE = (2-3)^2 = 1. A média sobre uma amostra é 1."},
		{"O MSE entre as previsões [0,1] e os alvos [1,1] é?", "0.5", "((0-1)^2 + (1-1)^2)/2 = (1+0)/2 = 0.5."},
		{"O MSE é apropriado para tarefas de ____.", "regression", "O erro quadrático médio mede a distância para alvos contínuos de regressão."},
		{"A derivada do MSE (1/2)(y-t)^2 em relação a y é?", "y - t", "d/dy 1/2(y-t)^2 = y-t."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type forwardPassGen struct{}

func (g *forwardPassGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"Em uma passagem direta, o que é calculado camada por camada?", "ativações (ou saídas)", "A passagem direta propaga a entrada pelos pesos e pela ativação de cada camada para calcular a saída."},
		{"A passagem direta de uma camada linear com W=[[1,0],[0,1]] e x=[2,3] resulta em?", "[2,3]", "A matriz identidade deixa a entrada inalterada: Wx = x."},
		{"Qual operação segue a soma ponderada em cada neurônio?", "activation", "Após calcular a soma ponderada mais o viés, aplica-se uma função de ativação."},
		{"A passagem direta é feita antes ou depois da retropropagação? (antes/depois)", "before", "A passagem direta calcula as previsões; a retropropagação então calcula os gradientes."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type gradientDescentGen struct{}

func (g *gradientDescentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		question string
		answer   string
		exp      string
	}
	entries := []entry{
		{"O gradiente descendente atualiza os pesos na direção do gradiente ____.", "negativo (ou oposto)", "Os pesos são movidos no sentido oposto ao do gradiente para minimizar a perda."},
		{"O que a taxa de aprendizado controla no gradiente descendente?", "tamanho do passo", "A taxa de aprendizado escala o passo do gradiente; muito grande diverge, muito pequena é lenta."},
		{"Com gradiente 2 e taxa de aprendizado 0,1, qual é a magnitude da atualização do peso?", "0.2", "Atualização = taxa_de_aprendizado * gradiente = 0,1*2 = 0,2."},
		{"Qual variante do gradiente descendente usa uma única amostra por atualização?", "estocástico (ou SGD)", "O gradiente descendente estocástico atualiza após cada amostra, enquanto o em lote usa todo o conjunto de dados."},
	}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type regularizationGen struct{}

func (g *regularizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct{ question, answer, exp string }
	entries := []entry{{"A regularização L2 adiciona λ||w||² à perda. O que λ controla? (força da regularização)", "força da regularização", "λ faz o equilíbrio."}, {"A regularização L2 encolhe os pesos em direção a zero? (sim/não)", "sim", "O gradiente 2λw puxa."}, {"Qual é o gradiente de λ||w||² em relação a w? (2λw)", "2λw", "d/dw λw² = 2λw."}, {"A regularização é usada para reduzir o overfitting? (sim/não)", "sim", "Penalizar pesos grandes."}}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type validationGen struct{}

func (g *validationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct{ question, answer, exp string }
	entries := []entry{{"Qual é o propósito de um conjunto de validação?", "ajustar hiperparâmetros (ou seleção de modelo)", "Validação para hiperparâmetros."}, {"A validação cruzada k-fold com k=5 divide os dados em quantas partições?", "5", "k partições."}, {"O conjunto de teste deve ser usado para ajustar hiperparâmetros? (sim/não)", "não", "Vazamento."}, {"A validação cruzada fornece uma estimativa mais confiável do que uma única divisão? (sim/não)", "sim", "Média."}}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type momentumGen struct{}

func (g *momentumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct{ question, answer, exp string }
	entries := []entry{{"Atualização do momento: v_{t+1}=β v_t + g_t. O que β controla? (momento / decaimento)", "momentum", "β controla a persistência."}, {"Adam combina momento e escala ____.", "adaptativa (ou RMSProp)", "Adaptativa."}, {"O momento ajuda a escapar de mínimos locais rasos? (sim/não)", "sim", "A velocidade carrega."}, {"Com β=0.9, o horizonte de memória efetivo é de aproximadamente quantos passos? (10)", "10", "Horizonte ≈1/(1-β)."}}
	e := entries[rand.Intn(len(entries))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type dropoutGen struct{}

func (g *dropoutGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return dropoutProblem()
}

type cnnGen struct{}

func (g *cnnGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct{ question, answer, exp string }
	easy := []entry{{"CNNs usam camadas ____ para detectar padrões locais.", "convolutional", "Convoluções."}, {"O compartilhamento de pesos em CNNs reduz parâmetros em comparação com camadas totalmente conectadas? (sim/não)", "sim", "O mesmo filtro é reutilizado."}, {"Qual operação segue a convolução em um bloco de CNN? (ativação + pooling)", "activation", "Após a convolução, ativação."}}
	hard := []entry{{"Para uma entrada 5x5, filtro 3x3, stride 1, sem padding, qual é o tamanho da saída? (3x3)", "3x3", "(5-3)/1+1=3."}, {"O max-pooling fornece invariância à translação? (sim/não)", "sim", "Robusto a deslocamentos."}, {"As CNNs são especialmente adequadas para dados de imagem? (sim/não)", "sim", "Conectividade local."}}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.exp}
}

type rnnGen struct{}

func (g *rnnGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return rnnProblem()
}

type batchNormGen struct{}

func (g *batchNormGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return batchNormProblem()
}

type rocGen struct{}

func (g *rocGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return rocProblem()
}

type transformerGen struct{}

func (g *transformerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return transformerProblem()
}

type ganGen struct{}

func (g *ganGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return ganProblem()
}

type adamDetailsGen struct{}

func (g *adamDetailsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return adamProblem()
}

type augmentationGen struct{}

func (g *augmentationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return augmentationProblem()
}

type nlpTransformerGen struct{}

func (g *nlpTransformerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return nlpTransformerProblem()
}

type qlearningGen struct{}

func (g *qlearningGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return qlearningProblem()
}

type policyGradientGen struct{}

func (g *policyGradientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return policyGradientProblem()
}

type bertGen struct{}

func (g *bertGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return bertProblem()
}

type actorCriticGen struct{}

func (g *actorCriticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return actorCriticProblem()
}
