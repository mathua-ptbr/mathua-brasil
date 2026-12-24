package probability

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// probBridgeOrdinal returns the requested knowledge point, or a random one when
// the caller is drawing unguided practice.

func probBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func chooseInt(n, k int) int {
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

// ---------------------------------------------------------------------------
// Conditional probability (numeric)
// ---------------------------------------------------------------------------

type conditionalDefinitionGen struct{}

func (g *conditionalDefinitionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		nPool := []int{20, 24, 25, 30, 40, 50, 60, 80}
		bPool := []int{4, 5, 8, 10, 20, 25, 40, 50}
		n := nPool[rand.Intn(len(nPool))]
		b := bPool[rand.Intn(len(bPool))]
		if b >= n {
			b = n / 2
		}
		a := 1 + rand.Intn(b-1)
		ans := decimal6(float64(a) / float64(b))
		return generator.Problem{
			Question: fmt.Sprintf("Um espaço amostral tem %d resultados igualmente prováveis. O evento B contém %d resultados, e %d deles também estão no evento A. Qual é P(A | B)? (insira um decimal)", n, b, a),
			Answer:   ans,
			Explanation: fmt.Sprintf("Condicione em B: o denominador são os %d resultados em B, não os %d totais. Os resultados conjuntos são %d, então P(A | B) = %d/%d = %s.",
				b, n, a, a, b, ans),
			Facts: map[string]string{"n": strconv.Itoa(n), "b": strconv.Itoa(b), "both": strconv.Itoa(a), "answer": ans},
		}
	case 2:
		pbPool := []float64{0.2, 0.25, 0.4, 0.5, 0.8}
		qPool := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.75}
		pb := pbPool[rand.Intn(len(pbPool))]
		q := qPool[rand.Intn(len(qPool))]
		pab := pb * q
		pabS := decimal6(pab)
		pbS := decimal6(pb)
		ans := decimal6(q)
		return generator.Problem{
			Question:    fmt.Sprintf("Para os eventos A e B, P(A e B) = %s e P(B) = %s. Qual é P(A | B)? (insira um decimal)", pabS, pbS),
			Answer:      ans,
			Explanation: fmt.Sprintf("Por definição P(A | B) = P(A e B)/P(B) = %s/%s = %s.", pabS, pbS, ans),
			Facts:       map[string]string{"joint": pabS, "condition": pbS, "answer": ans},
		}
	default:
		nPool := []int{60, 80, 100, 120}
		n := nPool[rand.Intn(len(nPool))]
		a := 12 + rand.Intn(19)
		b := 12 + rand.Intn(19)
		both := 1 + rand.Intn(11)
		if both >= a || both >= b {
			both = 1
		}
		if a+b-both > n {
			n = a + b - both + 10
		}
		kind := rand.Intn(2)
		var num, den int
		var symbol string
		if kind == 0 {
			num, den, symbol = both, b, "P(A | B)"
		} else {
			num, den, symbol = both, a, "P(B | A)"
		}
		ans := decimal6(float64(num) / float64(den))
		return generator.Problem{
			Question: fmt.Sprintf("Uma pesquisa tem %d pessoas. %d têm a propriedade A, %d têm a propriedade B, e %d têm ambas as propriedades. Qual é %s? (insira um decimal)", n, a, b, both, symbol),
			Answer:   ans,
			Explanation: fmt.Sprintf("O evento condicionante fornece o denominador. Aqui %s = %d/%d = %s, então apenas as pessoas do grupo condicionante são contadas.",
				symbol, num, den, ans),
			Facts: map[string]string{"n": strconv.Itoa(n), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "both": strconv.Itoa(both), "answer": ans},
		}
	}
}

// ---------------------------------------------------------------------------
// Convolution of random variables (numeric)
// ---------------------------------------------------------------------------

type convolutionGen struct{}

func (g *convolutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		kind := rand.Intn(5)
		switch kind {
		case 0:
			l1 := 1 + rand.Intn(5)
			l2 := 1 + rand.Intn(5)
			ans := l1 + l2
			return generator.Problem{
				Question:    fmt.Sprintf("X é Poisson com taxa %d e Y é Poisson com taxa %d, independentemente. A soma X + Y é Poisson com qual taxa? (insira um número)", l1, l2),
				Answer:      strconv.Itoa(ans),
				Explanation: fmt.Sprintf("Taxas de Poisson independentes se somam, então a taxa de X + Y é %d + %d = %d.", l1, l2, ans),
				Facts:       map[string]string{"l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2), "answer": strconv.Itoa(ans)},
			}
		case 1:
			m1 := -3 + rand.Intn(7)
			m2 := -3 + rand.Intn(7)
			ans := m1 + m2
			return generator.Problem{
				Question:    fmt.Sprintf("X é normal com média %d e Y é normal com média %d, independentemente. Qual é a média de X + Y? (insira um número)", m1, m2),
				Answer:      strconv.Itoa(ans),
				Explanation: fmt.Sprintf("As médias se somam independentemente da dependência; aqui a média é %d + %d = %d.", m1, m2, ans),
				Facts:       map[string]string{"m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2), "answer": strconv.Itoa(ans)},
			}
		case 2:
			v1 := 1 + rand.Intn(6)
			v2 := 1 + rand.Intn(6)
			ans := v1 + v2
			return generator.Problem{
				Question:    fmt.Sprintf("Variáveis independentes X e Y têm variâncias %d e %d. Qual é a variância de X + Y? (insira um número)", v1, v2),
				Answer:      strconv.Itoa(ans),
				Explanation: fmt.Sprintf("As variâncias se somam para variáveis independentes, então Var(X + Y) = %d + %d = %d.", v1, v2, ans),
				Facts:       map[string]string{"v1": strconv.Itoa(v1), "v2": strconv.Itoa(v2), "answer": strconv.Itoa(ans)},
			}
		case 3:
			n1 := 2 + rand.Intn(8)
			n2 := 2 + rand.Intn(8)
			ans := n1 + n2
			return generator.Problem{
				Question:    fmt.Sprintf("X é binomial com %d tentativas e Y é binomial com %d tentativas, independentemente, e ambos usam a mesma probabilidade de sucesso. A soma X + Y é binomial com quantas tentativas? (insira um número)", n1, n2),
				Answer:      strconv.Itoa(ans),
				Explanation: fmt.Sprintf("As tentativas se concatenam, então o número de tentativas de X + Y é %d + %d = %d.", n1, n2, ans),
				Facts:       map[string]string{"n1": strconv.Itoa(n1), "n2": strconv.Itoa(n2), "answer": strconv.Itoa(ans)},
			}
		default:
			m := 1 + rand.Intn(8)
			ans := m
			return generator.Problem{
				Question:    fmt.Sprintf("X e Y são independentes e cada um é uniformemente distribuído nos inteiros de 1 a %d. A soma X + Y assume o valor %d em quantos pares ordenados? (insira um número)", m, m+1),
				Answer:      strconv.Itoa(ans),
				Explanation: fmt.Sprintf("Os pares que somam %d são (1,%d), (2,%d), e assim por diante até (%d,1), o que dá %d pares.", m+1, m, m-1, m, ans),
				Facts:       map[string]string{"m": strconv.Itoa(m), "answer": strconv.Itoa(ans)},
			}
		}
	case 2:
		if rand.Intn(3) == 0 {
			pPool := []float64{0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}
			p := pPool[rand.Intn(len(pPool))]
			ans := decimal6(2 * p * (1 - p))
			return generator.Problem{
				Question:    fmt.Sprintf("X e Y são variáveis de Bernoulli independentes com probabilidade de sucesso %s. Qual é P(X + Y = 1)? (insira um decimal)", decimal6(p)),
				Answer:      ans,
				Explanation: fmt.Sprintf("A soma é 1 nas duas ordens (1,0) e (0,1), então a probabilidade é 2(%s)(%s) = %s.", decimal6(p), decimal6(1-p), ans),
				Facts:       map[string]string{"p": decimal6(p), "answer": ans},
			}
		}
		m := 4 + rand.Intn(7)
		ans := decimal6(1 / float64(m))
		return generator.Problem{
			Question:    fmt.Sprintf("X e Y são independentes e cada um é uniforme nos inteiros de 1 a %d. Qual é P(X + Y = %d)? (insira um decimal)", m, m+1),
			Answer:      ans,
			Explanation: fmt.Sprintf("Há %d pares no total e %d pares somam %d, então a probabilidade é %d/%d = %s.", m*m, m, m+1, m, m*m, ans),
			Facts:       map[string]string{"m": strconv.Itoa(m), "answer": ans},
		}
	default:
		if rand.Intn(3) == 0 {
			lPool := []float64{0.5, 1, 2}
			l := lPool[rand.Intn(len(lPool))]
			ans := decimal6(l / math.E)
			return generator.Problem{
				Question:    fmt.Sprintf("X e Y são variáveis exponenciais independentes com taxa %s. Sua soma tem densidade f(z) = z e^{-z} escalada para a taxa. Qual é a densidade em z = %s? (insira um decimal)", decimal6(l), decimal6(1/l)),
				Answer:      ans,
				Explanation: fmt.Sprintf("A soma é Gamma(2, taxa %s), com densidade (taxa^2) z e^(-taxa z). Em z = %s o valor é %s.", decimal6(l), decimal6(1/l), ans),
				Facts:       map[string]string{"rate": decimal6(l), "z": decimal6(1 / l), "answer": ans},
			}
		}
		xPool := []float64{0.25, 0.5, 0.75}
		x := xPool[rand.Intn(len(xPool))]
		upper := rand.Intn(2) == 0
		z := x
		ans := x
		if upper {
			z = 2 - x
			ans = 2 - z
		}
		ansS := decimal6(ans)
		return generator.Problem{
			Question:    fmt.Sprintf("X e Y são variáveis uniformes independentes no intervalo de 0 a 1. A densidade de X + Y em z = %s é qual? (insira um decimal)", decimal6(z)),
			Answer:      ansS,
			Explanation: fmt.Sprintf("A soma tem densidade triangular: f(z) = z abaixo de 1 e f(z) = 2 - z acima de 1. Em z = %s a densidade é %s.", decimal6(z), ansS),
			Facts:       map[string]string{"z": decimal6(z), "answer": ansS},
		}
	}
}

// ---------------------------------------------------------------------------
// The binomial distribution (numeric)
// ---------------------------------------------------------------------------

type binomialDistributionGen struct{}

func (g *binomialDistributionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		n := 2 + rand.Intn(5)
		k := rand.Intn(n + 1)
		ans := decimal6(float64(chooseInt(n, k)) / math.Pow(2, float64(n)))
		return generator.Problem{
			Question: fmt.Sprintf("Uma moeda honesta é lançada %d vezes. Qual é a probabilidade de exatamente %d caras? (insira um decimal)", n, k),
			Answer:   ans,
			Explanation: fmt.Sprintf("Há %d sequências igualmente prováveis, e %d delas têm exatamente %d caras, então a probabilidade é %d/%d = %s.",
				int(math.Pow(2, float64(n))), chooseInt(n, k), k, chooseInt(n, k), int(math.Pow(2, float64(n))), ans),
			Facts: map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k), "answer": ans},
		}
	case 2:
		n := 3 + rand.Intn(4)
		k := rand.Intn(n + 1)
		pPool := []float64{0.2, 0.25, 0.4, 0.5, 0.6, 0.75, 0.8}
		p := pPool[rand.Intn(len(pPool))]
		prob := float64(chooseInt(n, k)) * math.Pow(p, float64(k)) * math.Pow(1-p, float64(n-k))
		ans := decimal6(prob)
		return generator.Problem{
			Question: fmt.Sprintf("Um experimento binomial tem %d tentativas independentes com probabilidade de sucesso %s. Qual é a probabilidade de exatamente %d sucessos? (insira um decimal)", n, decimal6(p), k),
			Answer:   ans,
			Explanation: fmt.Sprintf("Use C(%d,%d) p^k (1-p)^(n-k) = %d vezes (%s)^%d vezes (%s)^%d = %s.",
				n, k, chooseInt(n, k), decimal6(p), k, decimal6(1-p), n-k, ans),
			Facts: map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k), "p": decimal6(p), "answer": ans},
		}
	default:
		n := 5 + rand.Intn(16)
		pPool := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}
		p := pPool[rand.Intn(len(pPool))]
		kind := rand.Intn(3)
		switch kind {
		case 0:
			ans := decimal6(float64(n) * p)
			return generator.Problem{
				Question:    fmt.Sprintf("Uma variável binomial tem %d tentativas e probabilidade de sucesso %s. Qual é sua média? (insira um decimal)", n, decimal6(p)),
				Answer:      ans,
				Explanation: fmt.Sprintf("A média de uma variável binomial é np = %d vezes %s = %s.", n, decimal6(p), ans),
				Facts:       map[string]string{"n": strconv.Itoa(n), "p": decimal6(p), "answer": ans},
			}
		case 1:
			ans := decimal6(float64(n) * p * (1 - p))
			return generator.Problem{
				Question:    fmt.Sprintf("Uma variável binomial tem %d tentativas e probabilidade de sucesso %s. Qual é a sua variância? (insira um decimal)", n, decimal6(p)),
				Answer:      ans,
				Explanation: fmt.Sprintf("A variância de uma variável binomial é np(1-p) = %d vezes %s vezes %s = %s.", n, decimal6(p), decimal6(1-p), ans),
				Facts:       map[string]string{"n": strconv.Itoa(n), "p": decimal6(p), "answer": ans},
			}
		default:
			ans := decimal6(math.Sqrt(float64(n) * p * (1 - p)))
			return generator.Problem{
				Question:    fmt.Sprintf("Uma variável binomial tem %d tentativas e probabilidade de sucesso %s. Qual é o seu desvio padrão? (insira um decimal)", n, decimal6(p)),
				Answer:      ans,
				Explanation: fmt.Sprintf("O desvio padrão é a raiz quadrada de np(1-p) = %d vezes %s vezes %s, que é %s.", n, decimal6(p), decimal6(1-p), ans),
				Facts:       map[string]string{"n": strconv.Itoa(n), "p": decimal6(p), "answer": ans},
			}
		}
	}
}
