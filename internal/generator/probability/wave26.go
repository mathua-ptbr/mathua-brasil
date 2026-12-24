package probability

// Wave 26 probability: stochastic calculus, statistics, multivariate models,
// combinatorial probability and reliability. Every family answers an integer
// and publishes the parameters it drew.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave26(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"prob.stoch.quadratic_variation":       "qv",
		"prob.stoch.ito_formula":               "ito",
		"prob.stoch.ito_isometry":              "isometry",
		"prob.stoch.girsanov":                  "girsanov",
		"prob.stoch.fokker_planck":             "fokker",
		"prob.stoch.martingale_representation": "martrep",
		"prob.stoch.levy_characterisation":     "levy",
		"prob.stat.estimator":                  "estimator",
		"prob.stat.bias":                       "bias",
		"prob.stat.consistency":                "consistency",
		"prob.stat.sufficiency":                "sufficiency",
		"prob.stat.cramer_rao":                 "cramer",
		"prob.stat.mle":                        "mle",
		"prob.stat.confidence":                 "confidence",
		"prob.mv.normal":                       "mvnormal",
		"prob.mv.conditioning":                 "conditioning",
		"prob.mv.covariance":                   "covariance",
		"prob.mv.dirichlet":                    "mvdiri",
		"prob.mv.copula":                       "copula",
		"prob.mv.wishart":                      "wishart",
		"prob.mv.elliptical":                   "elliptical",
		"prob.comb.coupon":                     "coupon",
		"prob.comb.birthday":                   "birthday",
		"prob.comb.occupancy":                  "occupancy",
		"prob.comb.records":                    "records",
		"prob.comb.permutation":                "permutation",
		"prob.comb.hashing":                    "hashing",
		"prob.comb.bins":                       "bins",
		"prob.rel.hazard":                      "hazard",
		"prob.rel.survival":                    "survival",
		"prob.rel.weibull":                     "weibull",
		"prob.rel.function":                    "reliability",
		"prob.rel.mtbf":                        "mtbf",
		"prob.rel.series":                      "series",
		"prob.rel.parallel":                    "parallel",
	} {
		reg.Register(id, &w26Gen{kind: kind})
	}
}

type w26Gen struct{ kind string }

func (g *w26Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "qv":
		return w26QV(kp)
	case "ito":
		return w26Ito(kp)
	case "isometry":
		return w26Isometry(kp)
	case "girsanov":
		return w26Girsanov(kp)
	case "fokker":
		return w26Fokker(kp)
	case "martrep":
		return w26MartRep(kp)
	case "levy":
		return w26Levy(kp)
	case "estimator":
		return w26Estimator(kp)
	case "bias":
		return w26Bias(kp)
	case "consistency":
		return w26Consistency(kp)
	case "sufficiency":
		return w26Sufficiency(kp)
	case "cramer":
		return w26Cramer(kp)
	case "mle":
		return w26MLE(kp)
	case "confidence":
		return w26Confidence(kp)
	case "mvnormal":
		return w26MVNormal(kp)
	case "conditioning":
		return w26Conditioning(kp)
	case "covariance":
		return w26Covariance(kp)
	case "mvdiri":
		return w26Dirichlet(kp)
	case "copula":
		return w26Copula(kp)
	case "wishart":
		return w26Wishart(kp)
	case "elliptical":
		return w26Elliptical(kp)
	case "coupon":
		return w26Coupon(kp)
	case "birthday":
		return w26Birthday(kp)
	case "occupancy":
		return w26Occupancy(kp)
	case "records":
		return w26Records(kp)
	case "permutation":
		return w26Permutation(kp)
	case "hashing":
		return w26Hashing(kp)
	case "bins":
		return w26Bins(kp)
	case "hazard":
		return w26Hazard(kp)
	case "survival":
		return w26Survival(kp)
	case "weibull":
		return w26Weibull(kp)
	case "reliability":
		return w26Reliability(kp)
	case "mtbf":
		return w26MTBF(kp)
	case "series":
		return w26Series(kp)
	case "parallel":
		return w26Parallel(kp)
	}
	return w26P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w26N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w26P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w26I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w26Pow(b, e int) int {
	out := 1
	for i := 0; i < e; i++ {
		out *= b
	}
	return out
}

func w26Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w26Binom(n, k int) int {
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

func w26QV(o int) generator.Problem {
	t := w26N(1, 60)
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "t", t)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("O movimento browniano é observado até o tempo %d. Qual é a sua variação quadrática nesse intervalo?", t), strconv.Itoa(t), "A variação quadrática é igual ao tempo decorrido.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma partição de um intervalo usa %d subintervalos. Quantos incrementos ao quadrado entram na variação quadrática?", n), strconv.Itoa(n), "Um incremento ao quadrado por subintervalo.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma trajetória browniana é dividida em %d passos iguais. Quantos incrementos são somados?", n), strconv.Itoa(n), "Um incremento por passo.", f)
	}
}

func w26Ito(o int) generator.Problem {
	n := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("A fórmula de Itô para uma função suave do movimento browniano no passo %d tem um termo de correção com qual coeficiente na frente da segunda derivada?", n), "1", "A correção carrega um fator um meio, escrito aqui com coeficiente um sobre dois.", f)
	case 2:
		return w26P(o, fmt.Sprintf("A expansão de Itô de f no passo %d mantém quantos termos diferenciais no truncamento de segunda ordem?", n), "2", "Há um termo de deriva e um termo de difusão.", f)
	default:
		return w26P(o, fmt.Sprintf("A correção de Itô usa a derivada de que ordem para uma expansão truncada em %d termos?", n), "2", "O termo extra é de segunda ordem.", f)
	}
}

func w26Isometry(o int) generator.Problem {
	c := w26N(1, 30)
	t := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "c", c)
	w26I(f, "t", t)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um integrando tem valor constante %d. Qual é o quadrado da sua norma de isometria de Itô?", c), strconv.Itoa(c*c), "A norma eleva a constante ao quadrado.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma integral de Itô percorre um intervalo de comprimento %d. Qual é a sua variância quando o integrando é um?", t), strconv.Itoa(t), "A variância é o comprimento do intervalo.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma integral de Itô com integrando constante %d em um intervalo de comprimento %d tem qual variância?", c, t), strconv.Itoa(c*c*t), "A variância é o quadrado vezes o comprimento.", f)
	}
}

func w26Girsanov(o int) generator.Problem {
	theta := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "theta", theta)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("A densidade de Girsanov para um deslocamento de deriva de %d carrega o quadrado do deslocamento em um termo com qual coeficiente no numerador?", theta), "1", "O expoente é menos um meio vezes o quadrado.", f)
	case 2:
		return w26P(o, fmt.Sprintf("O expoente de Girsanov para um deslocamento de %d divide o deslocamento ao quadrado por qual número?", theta), "2", "O expoente divide o quadrado por dois.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma mudança de medida desloca o movimento browniano por uma deriva %d. Qual deriva o novo processo tem?", theta), strconv.Itoa(theta), "O deslocamento é adicionado à deriva.", f)
	}
}

func w26Fokker(o int) generator.Problem {
	d := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "d", d)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("A equação de Fokker-Planck em %d dimensões espaciais tem quantas componentes de deriva?", d), strconv.Itoa(d), "Uma componente de deriva por dimensão.", f)
	case 2:
		return w26P(o, fmt.Sprintf("O termo de difusão da equação de Fokker-Planck em %d dimensões é uma derivada de que ordem?", d), "2", "A difusão é um operador de segunda ordem.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma difusão em %d dimensões tem quantos coeficientes de difusão antes de usar a simetria?", d), strconv.Itoa(d*d), "Cada par de coordenadas contribui com um coeficiente.", f)
	}
}

func w26MartRep(o int) generator.Problem {
	n := w26N(1, 60)
	t := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "t", t)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um martingal é representado com %d integrandos independentes. Quantos integrandos a representação usa?", n), strconv.Itoa(n), "Um por fonte de aleatoriedade.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma representação de martingal em um espaço com %d geradores brownianos usa quantas integrais estocásticas?", n), strconv.Itoa(n), "Uma integral por gerador.", f)
	default:
		return w26P(o, fmt.Sprintf("Um martingal tem variação quadrática %d no tempo final. Qual é a sua variância?", t), strconv.Itoa(t), "A variância é a variação quadrática terminal.", f)
	}
}

func w26Levy(o int) generator.Problem {
	t := w26N(1, 60)
	n := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "t", t)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("A caracterização de Lévy testa um martingal local contínuo até o tempo %d. Qual variação quadrática identifica o movimento browniano?", t), strconv.Itoa(t), "A variação quadrática é igual ao tempo decorrido.", f)
	case 2:
		return w26P(o, fmt.Sprintf("A caracterização de Lévy em %d subintervalos exige que a variação quadrática cresça com qual inclinação?", n), "1", "A inclinação é um.", f)
	default:
		return w26P(o, fmt.Sprintf("Um martingal local contínuo com %d saltos unitários é testado. Quantos saltos ele pode ter para se qualificar como movimento browniano?", n), "0", "O movimento browniano é contínuo.", f)
	}
}

func w26Estimator(o int) generator.Problem {
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um estimador calcula a média de %d observações. Quantas observações entram na média?", n), strconv.Itoa(n), "Uma por observação.", f)
	case 2:
		return w26P(o, fmt.Sprintf("A média amostral de %d observações divide a soma por qual número?", n), strconv.Itoa(n), "A média divide pelo tamanho da amostra.", f)
	default:
		return w26P(o, fmt.Sprintf("A variância amostral não viesada de %d observações divide por qual número?", n), strconv.Itoa(n-1), "A não tendenciosidade usa n-1.", f)
	}
}

func w26Bias(o int) generator.Problem {
	n := w26N(2, 60)
	c := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "c", c)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um estimador tem viés %d em uma amostra de %d. Qual é o numerador do seu viés?", c, n), strconv.Itoa(c), "O viés é c sobre n.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um estimador tem viés %d em uma amostra de %d. Qual é o denominador do seu viés?", c, n), strconv.Itoa(n), "O tamanho da amostra é o denominador.", f)
	default:
		return w26P(o, fmt.Sprintf("Um estimador com viés %d em uma amostra de %d é não viesado quando o numerador é qual valor?", c, n), "0", "Viés zero significa não viesado.", f)
	}
}

func w26Consistency(o int) generator.Problem {
	n := w26N(2, 60)
	e := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "e", e)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um estimador consistente é baseado em %d observações. Com qual probabilidade ele converge para a verdade?", n), "1", "Consistência significa convergência em probabilidade para o parâmetro.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um estimador consistente com %d observações tem tolerância de erro 1/%d. Para qual erro ele converge?", n, e), "0", "O erro desaparece no limite.", f)
	default:
		return w26P(o, fmt.Sprintf("Um estimador consistente usa %d observações para atingir a tolerância 1/%d. Quantas observações a consistência exige no limite?", n, e), strconv.Itoa(n), "O tamanho da amostra cresce sem limite.", f)
	}
}

func w26Sufficiency(o int) generator.Problem {
	n := w26N(2, 60)
	k := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "k", k)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma estatística suficiente tem %d componentes. Quantas componentes ela mantém?", k), strconv.Itoa(k), "Uma por componente.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma amostra de %d observações é comprimida em uma estatística com %d componentes. Quantas componentes são descartadas?", n, k), strconv.Itoa(n-k), "O restante é descartado.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma estatística suficiente minimal para uma família de um parâmetro com %d observações tem quantas componentes?", k), "1", "Um parâmetro precisa de uma componente.", f)
	}
}

func w26Cramer(o int) generator.Problem {
	n := w26N(2, 60)
	info := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "info", info)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("O limite de Cramér-Rao para %d observações divide pelo tamanho da amostra. Qual é esse fator denominador?", n), strconv.Itoa(n), "O limite é inverso no tamanho da amostra.", f)
	case 2:
		return w26P(o, fmt.Sprintf("A informação de Fisher por observação é %d e há %d observações. Qual é a informação total?", info, n), strconv.Itoa(info*n), "A informação se soma entre observações independentes.", f)
	default:
		return w26P(o, fmt.Sprintf("O limite de variância de Cramér-Rao para %d observações tem qual numerador sobre a informação total?", info), "1", "O limite é um sobre a informação.", f)
	}
}

func w26MLE(o int) generator.Problem {
	n := w26N(2, 60)
	k := w26N(1, 20)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "k", k)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma verossimilhança com %d parâmetros fornece quantas equações de escore?", k), strconv.Itoa(k), "Uma equação por parâmetro.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um ajuste de máxima verossimilhança usa %d observações independentes. Quantas observações entram na verossimilhança?", n), strconv.Itoa(n), "Um fator por observação.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma verossimilhança de um parâmetro é maximizada sobre %d observações. Quantos maximizadores tem um log-verossimilhança estritamente côncava?", n), "1", "Concavidade estrita fornece um maximizador único.", f)
	}
}

func w26Confidence(o int) generator.Problem {
	level := w26N(80, 99)
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "level", level)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um procedimento de confiança tem cobertura de %d por cento. Qual porcentagem dos intervalos cobre o parâmetro em amostragens repetidas?", level), strconv.Itoa(level), "A cobertura é o nível nominal.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um nível de confiança de %d por cento deixa quantas caudas para dividir?", level), "2", "Um intervalo bilateral tem duas caudas.", f)
	default:
		return w26P(o, fmt.Sprintf("Um estudo calcula %d intervalos de confiança. Quantos intervalos são calculados?", n), strconv.Itoa(n), "Um intervalo por amostra.", f)
	}
}

func w26MVNormal(o int) generator.Problem {
	d := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "d", d)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma normal multivariada tem dimensão %d. Quantas coordenadas da média ela tem?", d), strconv.Itoa(d), "Uma média por dimensão.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma matriz de covariância em %d dimensões tem quantas entradas independentes?", d), strconv.Itoa(d*(d+1)/2), "A simetria reduz a contagem pela metade.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma normal multivariada em %d dimensões tem quantas entradas em seu vetor de médias?", d), strconv.Itoa(d), "Uma por dimensão.", f)
	}
}

func w26Conditioning(o int) generator.Problem {
	d := w26N(2, 30)
	k := w26N(1, 20)
	if k >= d {
		k = d - 1
	}
	f := map[string]string{}
	w26I(f, "d", d)
	w26I(f, "k", k)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um vetor gaussiano de dimensão %d é condicionado a %d coordenadas. Qual é a dimensão do complemento de Schur?", d, k), strconv.Itoa(d-k), "O condicionamento remove as coordenadas fixadas.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um vetor gaussiano de dimensão %d fixa %d coordenadas. Quantas coordenadas são fixadas?", d, k), strconv.Itoa(k), "Uma por coordenada condicionada.", f)
	default:
		return w26P(o, fmt.Sprintf("Um vetor gaussiano de dimensão %d é condicionado a %d coordenadas. Quantos blocos de covariância aparecem na partição?", d, k), "2", "A partição tem um bloco fixo e um bloco livre.", f)
	}
}

func w26Covariance(o int) generator.Problem {
	d := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "d", d)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma matriz de covariância em %d dimensões tem quantas entradas no total?", d), strconv.Itoa(d*d), "A matriz é d por d.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma matriz de covariância em %d dimensões tem quantas entradas na diagonal?", d), strconv.Itoa(d), "Uma variância por dimensão.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma matriz de covariância em %d dimensões tem quantas entradas fora da diagonal independentes?", d), strconv.Itoa(d*(d-1)/2), "Uma covariância por par.", f)
	}
}

func w26Dirichlet(o int) generator.Problem {
	k := w26N(2, 30)
	a := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "k", k)
	w26I(f, "a", a)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma distribuição de Dirichlet tem %d categorias. Quantos parâmetros de concentração ela tem?", k), strconv.Itoa(k), "Um por categoria.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Cada um dos %d parâmetros de Dirichlet é igual a %d. Qual é a concentração total?", k, a), strconv.Itoa(k*a), "A concentração é a soma.", f)
	default:
		return w26P(o, fmt.Sprintf("Um componente de Dirichlet tem parâmetro %d e concentração total %d. Qual é o numerador de sua média?", a, k*a), strconv.Itoa(a), "A média é alfa sobre o total.", f)
	}
}

func w26Copula(o int) generator.Problem {
	d := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "d", d)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma cópula em dimensão %d tem quantas distribuições marginais?", d), strconv.Itoa(d), "Uma por coordenada.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma cópula em dimensão %d é definida no cubo unitário de qual dimensão?", d), strconv.Itoa(d), "O cubo tem um eixo por coordenada.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma cópula em dimensão %d tem quantas marginais uniformes?", d), strconv.Itoa(d), "Toda marginal é uniforme.", f)
	}
}

func w26Wishart(o int) generator.Problem {
	d := w26N(1, 20)
	nu := w26N(d, 60)
	f := map[string]string{}
	w26I(f, "d", d)
	w26I(f, "nu", nu)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma matriz de Wishart tem %d graus de liberdade. Quantos graus de liberdade ela tem?", nu), strconv.Itoa(nu), "O parâmetro conta os graus de liberdade.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma matriz de Wishart em %d dimensões resume quantas variáveis?", d), strconv.Itoa(d), "Uma por dimensão.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma matriz de Wishart em %d dimensões tem quantas entradas independentes?", d), strconv.Itoa(d*(d+1)/2), "A matriz é simétrica.", f)
	}
}

func w26Elliptical(o int) generator.Problem {
	d := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "d", d)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma distribuição elíptica tem dimensão %d. Quantas coordenadas ela tem?", d), strconv.Itoa(d), "Uma por dimensão.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma distribuição elíptica em %d dimensões tem uma matriz de dispersão com quantas entradas independentes?", d), strconv.Itoa(d*(d+1)/2), "A matriz de dispersão é simétrica.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma distribuição elíptica em %d dimensões tem contornos em quantos níveis em sua densidade?", d), "1", "Um gerador radial fornece um nível de contorno.", f)
	}
}

func w26Coupon(o int) generator.Problem {
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um colecionador de cupons busca %d cupons distintos. Quantos cupons distintos devem ser coletados?", n), strconv.Itoa(n), "Todos eles.", f)
	case 2:
		return w26P(o, fmt.Sprintf("O tempo esperado do colecionador de cupons para %d cupons é n vezes o número harmônico H_n. Qual é o fator n?", n), strconv.Itoa(n), "O fator é o número de cupons.", f)
	default:
		return w26P(o, fmt.Sprintf("O número harmônico H_n para %d cupons tem quantos termos?", n), strconv.Itoa(n), "Um termo por cupom.", f)
	}
}

func w26Birthday(o int) generator.Problem {
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um problema do aniversário tem %d datas possíveis. Quantos pares de pessoas são comparados para encontrar uma data compartilhada?", n), strconv.Itoa(n*(n-1)/2), "Cada par é uma correspondência possível.", f)
	case 2:
		return w26P(o, fmt.Sprintf("O limiar do aniversário cresce como a raiz quadrada de %d. Qual é o denominador do expoente?", n), "2", "Uma raiz quadrada é uma potência de um meio.", f)
	default:
		return w26P(o, fmt.Sprintf("Um problema do aniversário com %d datas possíveis compara pessoas em pares. Quantas datas são possíveis?", n), strconv.Itoa(n), "Uma data por dia.", f)
	}
}

func w26Occupancy(o int) generator.Problem {
	m := w26N(1, 60)
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "m", m)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("%d bolas são colocadas em %d caixas. Qual é o número de caixas na contagem esperada de vazias?", m, n), strconv.Itoa(n), "A esperança conta sobre as caixas.", f)
	case 2:
		return w26P(o, fmt.Sprintf("%d bolas são colocadas em %d caixas. Quantas bolas são colocadas?", m, n), strconv.Itoa(m), "Uma por bola.", f)
	default:
		return w26P(o, fmt.Sprintf("%d bolas são colocadas em %d caixas. Quantas caixas estão disponíveis?", m, n), strconv.Itoa(n), "Uma por caixa.", f)
	}
}

func w26Records(o int) generator.Problem {
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma sequência tem %d observações. Os recordes esperados são iguais ao número harmônico H_n. Quantas observações existem?", n), strconv.Itoa(n), "Uma observação por posição.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma sequência tem %d posições. Quantos indicadores de recorde são definidos?", n), strconv.Itoa(n), "Um indicador por posição.", f)
	default:
		return w26P(o, fmt.Sprintf("Em uma sequência de %d observações, o número esperado de recordes é H_n. Qual é o coeficiente do número harmônico?", n), "1", "O coeficiente é um.", f)
	}
}

func w26Permutation(o int) generator.Problem {
	n := w26N(2, 20)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Quantas permutações tem um conjunto de %d elementos?", n), strconv.Itoa(w26Fact(n)), "Toda ordenação conta.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma permutação aleatória de %d elementos tem um número esperado de ciclos igual a H_n. Quantos elementos são permutados?", n), strconv.Itoa(n), "Um elemento por posição.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma permutação aleatória de %d elementos tem qual número esperado de pontos fixos?", n), "1", "O número esperado de pontos fixos é um.", f)
	}
}

func w26Hashing(o int) generator.Problem {
	m := w26N(2, 60)
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "m", m)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("%d chaves são mapeadas em %d posições por hashing. Quantos pares de chaves podem colidir?", m, n), strconv.Itoa(m*(m-1)/2), "Cada par de chaves é um candidato.", f)
	case 2:
		return w26P(o, fmt.Sprintf("%d chaves são mapeadas em %d posições por hashing. Quantas posições estão disponíveis?", m, n), strconv.Itoa(n), "Uma por posição.", f)
	default:
		return w26P(o, fmt.Sprintf("%d chaves são mapeadas em %d posições. Qual é o numerador da contagem esperada de colisões antes de dividir pelo número de posições?", m, n), strconv.Itoa(m*(m-1)/2), "Cada par colide com probabilidade um sobre n.", f)
	}
}

func w26Bins(o int) generator.Problem {
	m := w26N(1, 60)
	n := w26N(2, 60)
	f := map[string]string{}
	w26I(f, "m", m)
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("%d bolas são lançadas em %d caixas. Qual é a menor carga máxima possível?", m, n), strconv.Itoa((m+n-1)/n), "A carga é pelo menos a média, arredondada para cima.", f)
	case 2:
		return w26P(o, fmt.Sprintf("%d bolas são lançadas em %d caixas. Quantas bolas são lançadas?", m, n), strconv.Itoa(m), "Uma por bola.", f)
	default:
		return w26P(o, fmt.Sprintf("%d bolas são lançadas em %d caixas. Quantas caixas recebem bolas?", m, n), strconv.Itoa(n), "Há n caixas no total.", f)
	}
}

func w26Hazard(o int) generator.Problem {
	n := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um modelo de taxa de falha constante tem tempo de vida médio %d. Qual é o tempo de vida médio?", n), strconv.Itoa(n), "A média é o recíproco da taxa.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um modelo de taxa de falha constante tem tempo de vida médio %d. Qual é o numerador da taxa de falha?", n), "1", "A taxa é um sobre a média.", f)
	default:
		return w26P(o, fmt.Sprintf("Um modelo de taxa de falha constante tem tempo de vida médio %d. Qual é o denominador da taxa de falha?", n), strconv.Itoa(n), "A taxa é um sobre a média.", f)
	}
}

func w26Survival(o int) generator.Problem {
	n := w26N(1, 60)
	t := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "t", t)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma função de sobrevivência tem taxa de falha 1/%d. Qual é o denominador da taxa?", n), strconv.Itoa(n), "A taxa é um sobre a média.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma função de sobrevivência é igual a um no tempo zero para %d indivíduos. Qual é o seu valor no tempo zero?", n), "1", "Todo indivíduo começa vivo.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma função de sobrevivência com taxa de falha 1/%d é avaliada no tempo %d. Quantas unidades de tempo se passaram?", n, t), strconv.Itoa(t), "O tempo é medido a partir de zero.", f)
	}
}

func w26Weibull(o int) generator.Problem {
	k := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "k", k)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma distribuição de Weibull tem forma %d. Qual é o seu parâmetro de forma?", k), strconv.Itoa(k), "A forma é o expoente.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma distribuição de Weibull com forma %d se reduz à distribuição exponencial em qual valor de forma?", k), "1", "Forma um dá uma taxa de falha constante.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma taxa de falha de Weibull com forma %d tem uma potência de t com qual expoente?", k), strconv.Itoa(k-1), "A taxa de falha cresce como t elevado a k-1.", f)
	}
}

func w26Reliability(o int) generator.Problem {
	n := w26N(1, 60)
	t := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "t", t)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Uma função de confiabilidade é avaliada no tempo zero com %d componentes. Qual é o seu valor?", n), "1", "Nada falhou no tempo zero.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Uma função de confiabilidade tende a qual valor quando o tempo tende ao infinito com %d componentes?", n), "0", "Todo componente eventualmente falha.", f)
	default:
		return w26P(o, fmt.Sprintf("Uma função de confiabilidade é avaliada no tempo %d com %d componentes. Quantas unidades de tempo se passaram?", t, n), strconv.Itoa(t), "O tempo é medido a partir de zero.", f)
	}
}

func w26MTBF(o int) generator.Problem {
	n := w26N(1, 60)
	k := w26N(1, 30)
	f := map[string]string{}
	w26I(f, "n", n)
	w26I(f, "k", k)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um sistema tem taxa de falha 1/%d. Qual é o seu tempo médio entre falhas?", n), strconv.Itoa(n), "A média é o recíproco da taxa.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um sistema observa %d falhas ao longo de um longo período. Quantas falhas são contadas?", k), strconv.Itoa(k), "Uma por falha.", f)
	default:
		return w26P(o, fmt.Sprintf("Um sistema com %d falhas tem tempo médio entre falhas igual ao tempo total sobre qual número?", k), strconv.Itoa(k), "Divida pela contagem de falhas.", f)
	}
}

func w26Series(o int) generator.Problem {
	n := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um sistema em série tem %d componentes. Quantos componentes devem funcionar para o sistema funcionar?", n), strconv.Itoa(n), "Todo componente deve funcionar.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um sistema em série com %d componentes falha quando quantos componentes falham?", n), "1", "Uma falha quebra a corrente.", f)
	default:
		return w26P(o, fmt.Sprintf("Um sistema em série tem %d componentes, cada um com confiabilidade r. A confiabilidade do sistema é r elevado a qual potência?", n), strconv.Itoa(n), "As confiabilidades se multiplicam.", f)
	}
}

func w26Parallel(o int) generator.Problem {
	n := w26N(1, 60)
	f := map[string]string{}
	w26I(f, "n", n)
	switch o {
	case 1:
		return w26P(o, fmt.Sprintf("Um sistema em paralelo tem %d componentes. Quantos componentes devem falhar para o sistema falhar?", n), strconv.Itoa(n), "Todo componente deve falhar.", f)
	case 2:
		return w26P(o, fmt.Sprintf("Um sistema em paralelo com %d componentes sobrevive desde que quantos componentes funcionem pelo menos?", n), "1", "Um componente funcionando é suficiente.", f)
	default:
		return w26P(o, fmt.Sprintf("Um sistema em paralelo tem %d componentes, cada um com probabilidade de falha q. A probabilidade de falha é q elevado a qual potência?", n), strconv.Itoa(n), "As falhas se multiplicam.", f)
	}
}
