package machinelearning

// Wave 22 machine learning: probabilistic models, kernels, learning theory,
// robustness and causal inference. Every family returns an integer and
// publishes the parameters it drew, so the test can recompute the answer.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave22(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"ml.prob.gaussian_process":       "gp",
		"ml.prob.variational":            "vi",
		"ml.prob.mcmc":                   "mcmc",
		"ml.prob.hmc":                    "hmc",
		"ml.prob.bayes_opt":              "bo",
		"ml.prob.dirichlet":              "dirichlet",
		"ml.prob.latent":                 "latent",
		"ml.prob.gmm":                    "gmm",
		"ml.prob.bayesian_nn":            "bnn",
		"ml.kernel.gram":                 "gram",
		"ml.kernel.rbf":                  "rbf",
		"ml.kernel.polynomial":           "polykernel",
		"ml.kernel.mercer":               "mercer",
		"ml.kernel.rkhs":                 "rkhs",
		"ml.kernel.gp_regression":        "gpr",
		"ml.kernel.kpca":                 "kpca",
		"ml.kernel.mmd":                  "mmd",
		"ml.kernel.multiple":             "mkl",
		"ml.theory.vc":                   "vc",
		"ml.theory.shattering":           "shatter",
		"ml.theory.rademacher":           "rademacher",
		"ml.theory.pac":                  "pac",
		"ml.theory.no_free_lunch":        "nfl",
		"ml.theory.erm":                  "erm",
		"ml.theory.concentration":        "concentration",
		"ml.theory.stability":            "stability",
		"ml.theory.sample_complexity":    "sample",
		"ml.robust.adversarial":          "adversarial",
		"ml.robust.certified":            "certified",
		"ml.robust.poisoning":            "poisoning",
		"ml.robust.distribution_shift":   "shift",
		"ml.robust.domain_adaptation":    "domain",
		"ml.robust.ood":                  "ood",
		"ml.robust.fairness":             "fairness",
		"ml.robust.differential_privacy": "dp",
		"ml.robust.federated":            "federated",
		"ml.causal.dag":                  "dag",
		"ml.causal.confounding":          "confound",
		"ml.causal.do":                   "docalc",
		"ml.causal.iv":                   "iv",
		"ml.causal.propensity":           "propensity",
		"ml.causal.did":                  "did",
		"ml.causal.counterfactual":       "counterfactual",
		"ml.causal.backdoor":             "backdoor",
		"ml.causal.ate":                  "ate",
	} {
		reg.Register(id, &w22Gen{kind: kind})
	}
}

type w22Gen struct{ kind string }

func (g *w22Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "gp":
		return w22GP(kp)
	case "vi":
		return w22VI(kp)
	case "mcmc":
		return w22MCMC(kp)
	case "hmc":
		return w22HMC(kp)
	case "bo":
		return w22BO(kp)
	case "dirichlet":
		return w22Dirichlet(kp)
	case "latent":
		return w22Latent(kp)
	case "gmm":
		return w22GMM(kp)
	case "bnn":
		return w22BNN(kp)
	case "gram":
		return w22Gram(kp)
	case "rbf":
		return w22RBF(kp)
	case "polykernel":
		return w22PolyKernel(kp)
	case "mercer":
		return w22Mercer(kp)
	case "rkhs":
		return w22RKHS(kp)
	case "gpr":
		return w22GPR(kp)
	case "kpca":
		return w22KPCA(kp)
	case "mmd":
		return w22MMD(kp)
	case "mkl":
		return w22MKL(kp)
	case "vc":
		return w22VC(kp)
	case "shatter":
		return w22Shatter(kp)
	case "rademacher":
		return w22Rademacher(kp)
	case "pac":
		return w22PAC(kp)
	case "nfl":
		return w22NFL(kp)
	case "erm":
		return w22ERM(kp)
	case "concentration":
		return w22Concentration(kp)
	case "stability":
		return w22Stability(kp)
	case "sample":
		return w22Sample(kp)
	case "adversarial":
		return w22Adversarial(kp)
	case "certified":
		return w22Certified(kp)
	case "poisoning":
		return w22Poisoning(kp)
	case "shift":
		return w22Shift(kp)
	case "domain":
		return w22Domain(kp)
	case "ood":
		return w22OOD(kp)
	case "fairness":
		return w22Fairness(kp)
	case "dp":
		return w22DP(kp)
	case "federated":
		return w22Federated(kp)
	case "dag":
		return w22DAG(kp)
	case "confound":
		return w22Confound(kp)
	case "docalc":
		return w22DoCalc(kp)
	case "iv":
		return w22IV(kp)
	case "propensity":
		return w22Propensity(kp)
	case "did":
		return w22DID(kp)
	case "counterfactual":
		return w22Counterfactual(kp)
	case "backdoor":
		return w22Backdoor(kp)
	case "ate":
		return w22ATE(kp)
	}
	return w22P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w22N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w22P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w22I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w22GP(o int) generator.Problem {
	n := w22N(3, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um processo gaussiano é avaliado em %d entradas. Quantas entradas tem a matriz de covariância?", n), strconv.Itoa(n*n), "A matriz é n por n.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Quantas entradas independentes tem uma matriz de covariância simétrica de ordem %d antes de adicionar ruído?", n), strconv.Itoa(n*(n+1)/2), "A simetria identifica as entradas acima e abaixo da diagonal.", f)
	default:
		return w22P(o, fmt.Sprintf("A variância do ruído é adicionada à diagonal de uma matriz de covariância %d por %d. Quantas entradas da diagonal mudam?", n, n), strconv.Itoa(n), "Uma entrada por observação.", f)
	}
}

func w22VI(o int) generator.Problem {
	k := w22N(2, 30)
	m := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "m", m)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O limite inferior da evidência tem um termo de verossimilhança e um termo de divergência para uma dimensão latente de %d. Quantos termos são escritos explicitamente?", k), "2", "O limite é o log da verossimilhança esperado menos um termo KL.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Qual é o menor valor possível da divergência entre uma posterior aproximada de dimensão %d e a posterior verdadeira? (digite um número inteiro)", k), "0", "Uma divergência é não negativa e é zero na igualdade.", f)
	default:
		return w22P(o, fmt.Sprintf("Um gradiente reparametrizado usa %d amostras. Quantas avaliações de verossimilhança uma estimativa de gradiente precisa?", m), strconv.Itoa(m), "Uma avaliação por amostra.", f)
	}
}

func w22MCMC(o int) generator.Problem {
	n := w22N(3, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma cadeia de Markov tem %d estados. Quantas entradas tem sua matriz de transição?", n), strconv.Itoa(n*n), "Cada estado tem uma linha de n entradas.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Cada linha de uma matriz de transição de %d estados soma um. Qual é essa soma? (digite um número inteiro)", n), "1", "Uma matriz de transição é estocástica.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma cadeia descarta suas primeiras %d amostras como burn-in. Quantas amostras são descartadas?", n), strconv.Itoa(n), "O burn-in é descartado uma amostra por vez.", f)
	}
}

func w22HMC(o int) generator.Problem {
	l := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "l", l)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma trajetória hamiltoniana dá %d passos de leapfrog. Quantas avaliações de gradiente ela usa?", l), strconv.Itoa(l), "Cada passo de leapfrog avalia o gradiente uma vez.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Quantas atualizações de momento uma trajetória de leapfrog de %d passos realiza antes do teste de Metropolis?", l), "1", "O momento é atualizado uma vez no início da trajetória.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma trajetória de leapfrog de %d passos é aceita por um teste de Metropolis. Quantas decisões de aceitar ou rejeitar ela toma?", l), "1", "Uma decisão por trajetória, não por passo.", f)
	}
}

func w22BO(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("A otimização bayesiana executa %d rodadas. Quantas avaliações da função objetivo ela gasta, uma por rodada?", n), strconv.Itoa(n), "Uma avaliação por rodada.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Com %d observações, em quantos pontos a posterior substituta precisa ser atualizada após a próxima avaliação?", n), strconv.Itoa(n+1), "O novo ponto se junta ao conjunto de observações.", f)
	default:
		return w22P(o, fmt.Sprintf("Um estudo de otimização bayesiana começa com %d pontos aleatórios. Quantas avaliações iniciais são essas?", n), strconv.Itoa(n), "Cada ponto inicial custa uma avaliação.", f)
	}
}

func w22Dirichlet(o int) generator.Problem {
	k := w22N(2, 20)
	a := w22N(1, 9)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "a", a)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um prior de Dirichlet tem %d categorias. Quantos parâmetros ele tem?", k), strconv.Itoa(k), "Um parâmetro por categoria.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Cada um dos %d parâmetros de Dirichlet é igual a %d. Qual é a concentração total?", k, a), strconv.Itoa(k*a), "A concentração é a soma dos parâmetros.", f)
	default:
		return w22P(o, fmt.Sprintf("Cada um dos %d parâmetros de Dirichlet iguais vale %d. Qual é o numerador de cada média de componente sobre a concentração total?", k, a), strconv.Itoa(a), "A média é alpha_i sobre alpha_0.", f)
	}
}

func w22Latent(o int) generator.Problem {
	d := w22N(1, 20)
	m := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "d", d)
	w22I(f, "m", m)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um modelo de variável latente tem dimensão de observação %d e dimensão latente %d. Quantas coordenadas latentes cada observação carrega?", m, d), strconv.Itoa(d), "A dimensão latente conta as coordenadas.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um modelo latente linear mapeia %d coordenadas latentes para %d coordenadas observadas. Quantos parâmetros de matriz o mapa possui?", d, m), strconv.Itoa(d*m), "O mapa é uma matriz m por d.", f)
	default:
		return w22P(o, fmt.Sprintf("Marginalizar %d coordenadas latentes requer uma integral dessa dimensão. Qual é a dimensão da integral?", d), strconv.Itoa(d), "A integral percorre o espaço latente.", f)
	}
}

func w22GMM(o int) generator.Problem {
	k := w22N(2, 40)
	d := w22N(1, 10)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "d", d)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma mistura gaussiana tem %d componentes de covariância completa em %d dimensões. Quantos parâmetros as médias e covariâncias precisam no total?", k, d), strconv.Itoa(k*(2*d+1)), "Cada componente tem d médias e d(d+1)/2 entradas de covariância; a fórmula usa a contagem compacta 2d+1 por componente.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma mistura tem %d pesos de mistura que somam um. Quantos deles são livres?", k), strconv.Itoa(k-1), "O último peso é fixado pela soma.", f)
	default:
		return w22P(o, fmt.Sprintf("As responsabilidades de %d componentes da mistura são calculadas para um ponto. Quanto elas somam?", k), "1", "As responsabilidades são probabilidades a posteriori.", f)
	}
}

func w22BNN(o int) generator.Problem {
	m := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "m", m)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma rede neural bayesiana faz a média das previsões sobre %d amostras de pesos a posteriori. Quantas passagens diretas isso requer?", m), strconv.Itoa(m), "Uma passagem direta por amostra.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma variância preditiva é estimada a partir de %d amostras. Por qual fator seu erro de Monte Carlo diminui quando o número de amostras dobra de %d?", m, m), "2", "O erro padrão escala como um sobre a raiz quadrada do número de amostras.", f)
	default:
		return w22P(o, fmt.Sprintf("Cada uma das %d amostras a posteriori sorteia um vetor de pesos completo. Quantos vetores de pesos são sorteados?", m), strconv.Itoa(m), "Um vetor por amostra.", f)
	}
}

func w22Gram(o int) generator.Problem {
	n := w22N(3, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma matriz de Gram é construída a partir de %d pontos. Quantas entradas ela tem?", n), strconv.Itoa(n*n), "A matriz é n por n.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Quantas entradas devem ser armazenadas para uma matriz de Gram simétrica de ordem %d?", n), strconv.Itoa(n*(n+1)/2), "Armazene a diagonal e um triângulo.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma matriz de Gram de ordem %d tem quantas entradas diagonais?", n), strconv.Itoa(n), "Uma por ponto.", f)
	}
}

func w22RBF(o int) generator.Problem {
	sigma := w22N(1, 40)
	d2 := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "sigma", sigma)
	w22I(f, "d2", d2)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um kernel RBF é avaliado a distância zero com escala de comprimento %d. Qual é o seu valor? (insira um número inteiro)", sigma), "1", "O exponencial de zero é um.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um kernel RBF usa escala de comprimento %d. Qual é o denominador 2 sigma ao quadrado em seu expoente?", sigma), strconv.Itoa(2*sigma*sigma), "O expoente é menos a distância ao quadrado sobre 2 sigma ao quadrado.", f)
	default:
		return w22P(o, fmt.Sprintf("Dois pontos têm distância ao quadrado %d. Qual distância ao quadrado entra no expoente do RBF?", d2), strconv.Itoa(d2), "O kernel usa a distância ao quadrado diretamente.", f)
	}
}

func w22PolyKernel(o int) generator.Problem {
	n := w22N(1, 10)
	d := w22N(1, 20)
	c := w22N(0, 40)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "d", d)
	w22I(f, "c", c)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um kernel polinomial é elevado ao grau %d. Qual grau o monômio líder tem?", d), strconv.Itoa(d), "A potência fixa o grau.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Quantos monômios homogêneos de grau %d existem em %d variáveis?", d, n), strconv.Itoa(w22Binom(n+d-1, d)), "Estrelas e barras contam os monômios.", f)
	default:
		return w22P(o, fmt.Sprintf("Um kernel polinomial tem deslocamento %d. Quantos blocos de monômios de grau inferior o deslocamento adiciona?", c), "1", "Um deslocamento adiciona os termos de grau inferior como um bloco.", f)
	}
}

func w22Mercer(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um operador de kernel é discretizado em %d pontos amostrais. Quantos autovalores o problema discreto tem?", n), strconv.Itoa(n), "Um problema de autovalores n por n tem n autovalores.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um operador de kernel tem %d autovalores não negativos. Qual é o sinal da soma deles?", n), "1", "A soma de números não negativos é não negativa; digite 1 para sim.", f)
	default:
		return w22P(o, fmt.Sprintf("Quantas autofunções são necessárias para expandir exatamente um kernel de posto %d?", n), strconv.Itoa(n), "A expansão tem um termo por autovalor.", f)
	}
}

func w22RKHS(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O teorema do representante expande uma solução sobre %d pontos de dados. Quantos coeficientes a expansão tem?", n), strconv.Itoa(n), "Um coeficiente por ponto.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um modelo de RKHS avalia o kernel entre %d pontos de teste e %d pontos de treinamento. Quantos valores de kernel isso exige?", n, n), strconv.Itoa(n*n), "Cada par é avaliado.", f)
	default:
		return w22P(o, fmt.Sprintf("Um vetor de coeficientes de comprimento %d é aplicado a uma matriz de Gram de ordem %d. Qual é a dimensão da norma resultante?", n, n), "1", "A forma quadrática é um escalar.", f)
	}
}

func w22GPR(o int) generator.Problem {
	n := w22N(2, 30)
	s := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "s", s)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("A regressão por processo gaussiano tem %d pontos de treinamento. Qual é o comprimento do vetor de kernel para um ponto de teste?", n), strconv.Itoa(n), "Um valor de kernel por ponto de treinamento.", f)
	case 2:
		return w22P(o, fmt.Sprintf("A matriz de covariância de treinamento para %d pontos tem quantas entradas?", n), strconv.Itoa(n*n), "A matriz é n por n.", f)
	default:
		return w22P(o, fmt.Sprintf("A variância do ruído de observação é %d. Qual variância a posteriori tem em uma entrada de treinamento?", s), strconv.Itoa(s), "Em uma entrada observada, a variância a posteriori é igual à variância do ruído.", f)
	}
}

func w22KPCA(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O PCA por kernel é executado em %d pontos. Quantas entradas a matriz de Gram tem?", n), strconv.Itoa(n*n), "A matriz é n por n.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma matriz de Gram centrada de ordem %d é diagonalizada. Quantas componentes podem ser extraídas no máximo?", n), strconv.Itoa(n), "Há no máximo n autovetores.", f)
	default:
		return w22P(o, fmt.Sprintf("Um ponto de teste é projetado em uma componente de kernel construída a partir de %d pontos de treinamento. Quantas avaliações de kernel a projeção exige?", n), strconv.Itoa(n), "Uma avaliação por ponto de treinamento.", f)
	}
}

func w22MMD(o int) generator.Problem {
	m := w22N(2, 20)
	n := w22N(2, 20)
	f := map[string]string{}
	w22I(f, "m", m)
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Duas amostras têm %d e %d pontos. Quantos pontos entram no embedding da média empírica?", m, n), strconv.Itoa(m+n), "Junte as duas amostras para a contagem.", f)
	case 2:
		return w22P(o, fmt.Sprintf("O estimador de MMD viesado usa %d e %d pontos. Quantas avaliações de kernel ele exige?", m, n), strconv.Itoa(m*m+n*n+2*m*n), "Pares dentro da amostra e entre amostras contribuem todos.", f)
	default:
		return w22P(o, fmt.Sprintf("Duas distribuições com %d pontos cada têm embeddings de média idênticos em um RKHS. Qual é o MMD delas? (digite um inteiro)", m), "0", "Embeddings iguais dão distância zero.", f)
	}
}

func w22MKL(o int) generator.Problem {
	k := w22N(2, 15)
	n := w22N(2, 20)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O aprendizado de múltiplos kernels combina %d kernels base em %d pontos. Quantas entradas de Gram são armazenadas?", k, n), strconv.Itoa(k*n*n), "Uma matriz n por n por kernel.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Os %d pesos de combinação são restritos a somar um. Qual é a soma deles?", k), "1", "Os pesos formam uma combinação convexa.", f)
	default:
		return w22P(o, fmt.Sprintf("Um kernel combinado usa %d kernels base. Quantos pesos devem ser aprendidos?", k), strconv.Itoa(k), "Um peso por kernel base.", f)
	}
}

func w22VC(o int) generator.Problem {
	d := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "d", d)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Qual é a dimensão VC de intervalos em uma reta, testados em %d pontos?", d), "2", "Intervalos separam dois pontos, mas não três.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Qual é a dimensão VC de semiespaços afins em %d dimensões?", d), strconv.Itoa(d+1), "O viés adiciona um à dimensão.", f)
	default:
		return w22P(o, fmt.Sprintf("Qual é a dimensão VC de retângulos alinhados aos eixos no plano, testados em %d pontos?", d), "4", "Retângulos separam quatro pontos, mas não cinco.", f)
	}
}

func w22Shatter(o int) generator.Problem {
	n := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Quantas rotulações binárias tem um conjunto de %d pontos?", n), strconv.Itoa(1<<n), "Cada ponto dobra a contagem.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Quantos subconjuntos tem um conjunto de %d pontos?", n), strconv.Itoa(1<<n), "Um subconjunto é uma escolha binária por ponto.", f)
	default:
		return w22P(o, fmt.Sprintf("Separar %d pontos exige realizar todas as rotulações. Quantos pontos são rotulados?", n), strconv.Itoa(n), "O conjunto tem n elementos.", f)
	}
}

func w22Rademacher(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma média de Rademacher é estimada em %d pontos. Quantos vetores de sinais existem?", n), strconv.Itoa(1<<n), "Um sinal por ponto.", f)
	case 2:
		return w22P(o, fmt.Sprintf("O limite de generalização adiciona duas vezes a complexidade de Rademacher em %d pontos. Qual fator multiplica a complexidade?", n), "2", "O limite tem um fator de dois.", f)
	default:
		return w22P(o, fmt.Sprintf("O termo de confiança em um limite de Rademacher decai como um sobre a raiz quadrada do tamanho da amostra. Para %d amostras, qual denominador do expoente aparece?", n), "2", "Uma raiz quadrada é uma potência de um meio.", f)
	}
}

func w22PAC(o int) generator.Problem {
	n := w22N(2, 30)
	e := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "e", e)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma classe finita tem %d hipóteses. Quantos bits são necessários para indexar uma delas?", n), strconv.Itoa(w22CeilLog2(n)), "Um índice binário precisa do teto do logaritmo na base dois.", f)
	case 2:
		return w22P(o, fmt.Sprintf("O limite PAC divide pelo parâmetro de erro %d. Qual é esse denominador?", e), strconv.Itoa(e), "O limite é inverso em épsilon.", f)
	default:
		return w22P(o, fmt.Sprintf("O limite amostral PAC divide pelo erro %d e multiplica por um termo de classe para %d hipóteses. Quantos fatores de parâmetros existem?", e, n), "2", "Um fator de capacidade e um fator de acurácia.", f)
	}
}

func w22NFL(o int) generator.Problem {
	n := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Há %d entradas binárias. Quantas funções as mapeiam para rótulos binários?", n), strconv.Itoa(1<<n), "Cada entrada tem dois rótulos possíveis.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Em média uniforme sobre todos os objetivos em %d entradas, qual é a taxa de erro esperada de qualquer algoritmo, escrita como um numerador sobre dois?", n), "1", "A média é um meio.", f)
	default:
		return w22P(o, fmt.Sprintf("Um domínio finito tem %d pontos. Sobre quantos pontos se faz a média no enunciado do no free lunch?", n), strconv.Itoa(n), "A média percorre o domínio.", f)
	}
}

func w22ERM(o int) generator.Problem {
	n := w22N(2, 30)
	k := w22N(1, n-1)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "k", k)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um classificador comete %d erros em %d pontos de treinamento. Qual é o numerador do seu risco empírico 0-1?", k, n), strconv.Itoa(k), "O risco é erros sobre o tamanho da amostra.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma amostra de %d pontos contém %d pontos mal classificados. Quantos pontos corretos existem?", n, k), strconv.Itoa(n-k), "Os pontos corretos são o resto.", f)
	default:
		return w22P(o, fmt.Sprintf("O risco empírico calcula a média da perda sobre %d pontos. Quantos termos entram na média?", n), strconv.Itoa(n), "Uma perda por ponto.", f)
	}
}

func w22Concentration(o int) generator.Problem {
	n := w22N(2, 30)
	e := w22N(1, 9)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "e", e)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O expoente de Hoeffding contém 2n épsilon ao quadrado com n=%d e épsilon=%d. Qual é o numerador antes de dividir pela largura do intervalo?", n, e), strconv.Itoa(2*n*e*e), "Substitua os dois valores.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um expoente de concentração é menos dois n épsilon ao quadrado. Qual é o módulo do coeficiente de n épsilon ao quadrado para %d amostras?", n), "2", "O coeficiente é dois.", f)
	default:
		return w22P(o, fmt.Sprintf("Um limitante de união cobre %d eventos. Quantos eventos entram na união?", n), strconv.Itoa(n), "Um termo por evento.", f)
	}
}

func w22Stability(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("A estabilidade de substituição única altera um dos %d pontos de treinamento. Quantos pontos mudam?", n), "1", "Substituição única significa um único ponto.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um limitante de estabilidade dobra o parâmetro de estabilidade para %d pontos. Qual fator multiplica o parâmetro?", n), "2", "O limite tem um fator de dois.", f)
	default:
		return w22P(o, fmt.Sprintf("Um limitante de estabilidade é calculado por leave-one-out sobre %d pontos. Quantos ajustes isso exige?", n), strconv.Itoa(n), "Um ajuste por ponto omitido.", f)
	}
}

func w22Sample(o int) generator.Problem {
	n := w22N(2, 30)
	e := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "e", e)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma classe tem %d hipóteses. Quantos bits indexam uma hipótese?", n), strconv.Itoa(w22CeilLog2(n)), "Tome o teto do logaritmo na base dois.", f)
	case 2:
		return w22P(o, fmt.Sprintf("A complexidade amostral é inversa na acurácia %d. Qual é esse denominador?", e), strconv.Itoa(e), "A acurácia fica no denominador.", f)
	default:
		return w22P(o, fmt.Sprintf("O limitante amostral cresce com o logaritmo de uma classe de tamanho %d. Qual é o expoente de dois mais próximo desse logaritmo, arredondado para cima?", n), strconv.Itoa(w22CeilLog2(n)), "O logaritmo é a contagem de bits.", f)
	}
}

func w22Adversarial(o int) generator.Problem {
	e := w22N(1, 40)
	d := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "e", e)
	w22I(f, "d", d)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um orçamento adversarial é %d na norma infinito. Em quanto uma coordenada pode se mover?", e), strconv.Itoa(e), "A norma infinito limita cada coordenada.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma entrada tem %d coordenadas. Quantas coordenadas o atacante pode alterar sob um orçamento na norma infinito?", d), strconv.Itoa(d), "Toda coordenada pode se mover dentro do orçamento.", f)
	default:
		return w22P(o, fmt.Sprintf("O método do sinal do gradiente rápido dá um passo de tamanho %d. Quantas passagens backward esse passo exige?", e), "1", "Um gradiente fornece todos os sinais.", f)
	}
}

func w22Certified(o int) generator.Problem {
	k := w22N(1, 20)
	l := w22N(1, 10)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "l", l)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Uma margem de %d é dividida por uma constante de Lipschitz de %d. Qual é o raio certificado?", k*l, l), strconv.Itoa(k), "O raio é a margem sobre a constante de Lipschitz.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um classificador tem margem %d. Qual margem entra no certificado?", k*l), strconv.Itoa(k*l), "A margem é o numerador.", f)
	default:
		return w22P(o, fmt.Sprintf("A certificação é repetida em %d entradas de teste com %d amostras de ruído cada. Quantos certificados são produzidos?", k, l), strconv.Itoa(k), "Um certificado por entrada.", f)
	}
}

func w22Poisoning(o int) generator.Problem {
	n := w22N(2, 30)
	k := w22N(1, n-1)
	f := map[string]string{}
	w22I(f, "n", n)
	w22I(f, "k", k)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um atacante controla %d de %d pontos de treinamento. Qual é o numerador da fração de envenenamento?", k, n), strconv.Itoa(k), "A fração é pontos controlados sobre todos os pontos.", f)
	case 2:
		return w22P(o, fmt.Sprintf("De %d pontos de treinamento, %d estão envenenados. Quantos permanecem limpos?", n, k), strconv.Itoa(n-k), "Os pontos limpos são o resto.", f)
	default:
		return w22P(o, fmt.Sprintf("Um conjunto de treinamento tem %d pontos. Quantas estimativas de influência são necessárias para uma auditoria completa?", n), strconv.Itoa(n), "Uma influência por ponto.", f)
	}
}

func w22Shift(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Duas distribuições são idênticas em %d características. Qual é a distância de variação total entre elas? (insira um número inteiro)", n), "0", "Distribuições idênticas têm distância zero.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma correção de deslocamento de covariáveis repondera %d pontos de origem. Quantos pesos são estimados?", n), strconv.Itoa(n), "Um peso por ponto de origem.", f)
	default:
		return w22P(o, fmt.Sprintf("Um diagnóstico de deslocamento compara %d características de treinamento com seus valores de implantação. Quantas comparações ele faz?", n), strconv.Itoa(n), "Uma comparação por característica.", f)
	}
}

func w22Domain(o int) generator.Problem {
	m := w22N(2, 30)
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "m", m)
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("A adaptação de domínio usa %d pontos de origem e %d pontos de destino. Quantos pontos entram no objetivo combinado?", m, n), strconv.Itoa(m+n), "Ambos os conjuntos entram.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um domínio de origem tem %d pontos rotulados. Quantos rótulos estão disponíveis?", m), strconv.Itoa(m), "Todo ponto de origem é rotulado.", f)
	default:
		return w22P(o, fmt.Sprintf("Um domínio de destino tem %d pontos não rotulados. Quantos rótulos de destino estão disponíveis?", n), "0", "Os rótulos de destino estão ausentes por hipótese.", f)
	}
}

func w22OOD(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("A AUROC é calculada a partir de %d pontos na distribuição e %d pontos fora da distribuição. Quantos pares cruzados ela compara?", n, n), strconv.Itoa(n*n), "Todo ponto na distribuição é comparado com todo ponto fora da distribuição.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um limiar de escore OOD é colocado na posição %d de %d escores. Quantos escores estão abaixo dele?", n, n), strconv.Itoa(n-1), "Os primeiros n-1 escores ficam abaixo da última posição.", f)
	default:
		return w22P(o, fmt.Sprintf("Um estudo de detecção avalia %d entradas. Quantos escores ele calcula?", n), strconv.Itoa(n), "Um escore por entrada.", f)
	}
}

func w22Fairness(o int) generator.Problem {
	k := w22N(2, 40)
	g := w22N(0, 40)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "g", g)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("As taxas positivas de dois grupos diferem em %d pontos percentuais. Qual é a lacuna de paridade demográfica em pontos?", g), strconv.Itoa(g), "A lacuna é a diferença entre as taxas.", f)
	case 2:
		return w22P(o, fmt.Sprintf("A igualdade de oportunidades restringe duas taxas por grupo em %d grupos. Quantas taxas são restringidas?", k), strconv.Itoa(2*k), "Taxas de verdadeiros e falsos positivos.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma auditoria de justiça cobre %d grupos. Quantos grupos são comparados?", k), strconv.Itoa(k), "Uma comparação por grupo.", f)
	}
}

func w22DP(o int) generator.Problem {
	k := w22N(1, 20)
	e := w22N(1, 40)
	s := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "e", e)
	w22I(f, "s", s)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um mecanismo com épsilon %d é composto %d vezes. Qual é o épsilon composto?", e, k), strconv.Itoa(k*e), "A composição básica soma os orçamentos.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma consulta tem sensibilidade %d. Qual sensibilidade entra na escala de Laplace?", s), strconv.Itoa(s), "A escala é a sensibilidade dividida pelo épsilon.", f)
	default:
		return w22P(o, fmt.Sprintf("O mecanismo de Laplace é aplicado %d vezes. Quantas amostragens de ruído são necessárias?", k), strconv.Itoa(k), "Uma amostragem por mecanismo.", f)
	}
}

func w22Federated(o int) generator.Problem {
	k := w22N(2, 30)
	r := w22N(1, 20)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "r", r)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O aprendizado federado seleciona %d clientes por rodada durante %d rodadas. Quantas atualizações de clientes são enviadas?", k, r), strconv.Itoa(k*r), "Uma atualização por cliente por rodada.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Uma rodada federada agrega %d atualizações de clientes. Quantas atualizações são calculadas em média?", k), strconv.Itoa(k), "Uma atualização por cliente selecionado.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma execução federada realiza %d rodadas de comunicação. Quantas transmissões de modelo o servidor envia?", r), strconv.Itoa(r), "Uma transmissão por rodada.", f)
	}
}

func w22DAG(o int) generator.Problem {
	n := w22N(2, 15)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um grafo direcionado com %d nós tem no máximo quantas arestas direcionadas antes de qualquer restrição?", n), strconv.Itoa(n*(n-1)), "Cada par ordenado é uma aresta possível.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um grafo causal com %d nós deve ser acíclico. Quantos ciclos direcionados ele pode conter?", n), "0", "A aciclicidade proíbe todo ciclo.", f)
	default:
		return w22P(o, fmt.Sprintf("Uma ordenação topológica de um grafo causal com %d nós tem quantas posições?", n), strconv.Itoa(n), "Uma posição por nó.", f)
	}
}

func w22Confound(o int) generator.Problem {
	p := w22N(1, 40)
	k := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "p", p)
	w22I(f, "k", k)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um tratamento e um desfecho têm %d caminhos de porta dos fundos através de confundidores observados. Quantos caminhos devem ser bloqueados?", p), strconv.Itoa(p), "Todo caminho de porta dos fundos deve ser bloqueado.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um conjunto de ajuste válido contém %d covariáveis. Sobre quantas covariáveis se condiciona?", k), strconv.Itoa(k), "Uma por membro do conjunto.", f)
	default:
		return w22P(o, fmt.Sprintf("Comparar %d unidades tratadas com %d unidades de controle deixa quantos grupos para balancear?", p, k), "2", "Tratamento e controle são os dois grupos.", f)
	}
}

func w22DoCalc(o int) generator.Problem {
	k := w22N(1, 40)
	n := w22N(2, 15)
	f := map[string]string{}
	w22I(f, "k", k)
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("O cálculo do aplica-se a uma intervenção sobre %d variáveis e tem um número fixo de regras. Quantas regras existem?", k), "3", "As três regras são inserção, troca e exclusão.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Intervir sobre %d variáveis remove as arestas que entram nelas. Quantas variáveis perdem suas arestas de entrada?", k), strconv.Itoa(k), "Uma por variável intervencionada.", f)
	default:
		return w22P(o, fmt.Sprintf("Um grafo pós-intervenção tem %d variáveis observadas e %d variáveis intervencionadas. Quantas variáveis permanecem aleatórias?", n, k), strconv.Itoa(n-k), "Variáveis intervencionadas são fixas.", f)
	}
}

func w22IV(o int) generator.Problem {
	k := w22N(2, 40)
	f := map[string]string{}
	w22I(f, "k", k)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Mínimos quadrados em dois estágios com %d instrumentos usa quantos estágios de regressão?", k), "2", "O tratamento é predito, depois o desfecho é regredido.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um conjunto de instrumentos contém %d instrumentos. Quantos instrumentos são usados?", k), strconv.Itoa(k), "Um por instrumento.", f)
	default:
		return w22P(o, fmt.Sprintf("Variáveis instrumentais exigem relevância, exclusão e independência para %d instrumentos. Quantas condições são essas?", k), "3", "As três condições são nomeadas no conceito.", f)
	}
}

func w22Propensity(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um modelo de propensão é ajustado em %d unidades. Quantos escores de propensão são produzidos?", n), strconv.Itoa(n), "Um escore por unidade.", f)
	case 2:
		return w22P(o, fmt.Sprintf("A ponderação pelo inverso da probabilidade dá a cada uma das %d unidades tratadas um peso de um sobre sua propensão. Quantos pesos são calculados?", n), strconv.Itoa(n), "Um peso por unidade tratada.", f)
	default:
		return w22P(o, fmt.Sprintf("O pareamento por propensão do vizinho mais próximo emparelha %d unidades tratadas com controles. Quantos pares são formados?", n), strconv.Itoa(n), "Um par por unidade tratada.", f)
	}
}

func w22DID(o int) generator.Problem {
	n := w22N(2, 20)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um delineamento de diferenças em diferenças usa uma tabela dois por dois com %d unidades por célula. Quantas células a tabela tem?", n), "4", "Dois períodos e dois grupos.", f)
	case 2:
		return w22P(o, fmt.Sprintf("A estimativa de diferenças em diferenças combina quatro médias de células para %d unidades por célula. Quantas células entram com sinal positivo?", n), "2", "Tratado pós e controle pré são positivos.", f)
	default:
		return w22P(o, fmt.Sprintf("Um estudo em painel tem %d unidades observadas em dois períodos. Quantas observações unidade-período existem?", n), strconv.Itoa(2*n), "Cada unidade aparece duas vezes.", f)
	}
}

func w22Counterfactual(o int) generator.Problem {
	n := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "n", n)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Cada uma das %d unidades tem um resultado potencial tratado e um de controle. Quantos resultados potenciais existem?", n), strconv.Itoa(2*n), "Dois por unidade.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Para %d unidades, apenas um resultado potencial é observado por unidade. Quantos resultados são observados?", n), strconv.Itoa(n), "O outro resultado está ausente.", f)
	default:
		return w22P(o, fmt.Sprintf("Um efeito de tratamento individual é calculado para %d unidades. Quantos efeitos são definidos?", n), strconv.Itoa(n), "Um efeito por unidade.", f)
	}
}

func w22Backdoor(o int) generator.Problem {
	p := w22N(1, 40)
	f := map[string]string{}
	w22I(f, "p", p)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um tratamento tem %d caminhos de porta dos fundos. Quantos um conjunto de ajuste válido deve bloquear?", p), strconv.Itoa(p), "Todos eles.", f)
	case 2:
		return w22P(o, fmt.Sprintf("Um conjunto de ajuste para um tratamento com %d caminhos de porta dos fundos não pode conter descendentes. Quantos descendentes do tratamento ele pode conter?", p), "0", "Os descendentes carregam parte do efeito.", f)
	default:
		return w22P(o, fmt.Sprintf("Um conjunto de ajuste minimal é verificado em relação a %d caminhos de porta dos fundos. Quantos caminhos devem permanecer bloqueados após remover qualquer membro?", p), strconv.Itoa(p), "A minimalidade preserva todos os bloqueios.", f)
	}
}

func w22ATE(o int) generator.Problem {
	nt := w22N(2, 30)
	nc := w22N(2, 30)
	f := map[string]string{}
	w22I(f, "nt", nt)
	w22I(f, "nc", nc)
	switch o {
	case 1:
		return w22P(o, fmt.Sprintf("Um experimento tem %d unidades tratadas e %d unidades de controle. Quantas unidades entram na diferença de médias?", nt, nc), strconv.Itoa(nt+nc), "Ambos os grupos entram na estimativa.", f)
	case 2:
		return w22P(o, fmt.Sprintf("O efeito médio do tratamento subtrai a média do controle da média dos tratados para %d unidades tratadas e %d unidades de controle. Quantas médias são estimadas?", nt, nc), "2", "Uma média por grupo.", f)
	default:
		return w22P(o, fmt.Sprintf("Um efeito sobre os tratados usa apenas as %d unidades tratadas. Quantas unidades tratadas são calculadas na média?", nt), strconv.Itoa(nt), "O ATT restringe-se aos tratados.", f)
	}
}

func w22Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func w22CeilLog2(n int) int {
	out := 0
	v := 1
	for v < n {
		v *= 2
		out++
	}
	return out
}
