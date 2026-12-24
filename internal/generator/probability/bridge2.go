package probability

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// probDecimal formats a probability or a transformed value without trailing
// zeros, so an exact integer does not read as a measurement with false
// precision.
func probDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func probDecimal4(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}

// ---------------------------------------------------------------------------
// Poisson distribution
// ---------------------------------------------------------------------------

type poissonDistributionGen struct{}

func (g *poissonDistributionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	lambda := 1 + rand.Intn(5)
	switch probBridgeOrdinal(ctx) {
	case 1:
		k := rand.Intn(5)
		p := math.Exp(-float64(lambda)) * math.Pow(float64(lambda), float64(k)) / float64(factorialInt(k))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória de Poisson tem taxa %d. Qual é P(X = %d)? (insira um decimal)", lambda, k),
			Answer:      probDecimal4(p),
			Explanation: fmt.Sprintf("P(X = %d) = e^(-%d) * %d^%d / %d! = %s.", k, lambda, lambda, k, k, probDecimal4(p)),
			Facts:       map[string]string{"lambda": strconv.Itoa(lambda), "k": strconv.Itoa(k), "answer": probDecimal4(p)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		kind := "mean"
		if rand.Intn(2) == 0 {
			kind = "variance"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória de Poisson tem taxa %d. Qual é a sua %s? (insira um número)", lambda, kind),
			Answer:      strconv.Itoa(lambda),
			Explanation: fmt.Sprintf("Para uma variável de Poisson, a média e a variância são ambas iguais à taxa, então a %s é %d.", kind, lambda),
			Facts:       map[string]string{"lambda": strconv.Itoa(lambda), "kind": kind, "answer": strconv.Itoa(lambda)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		p := 1 - math.Exp(-float64(lambda))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável aleatória de Poisson tem taxa %d. Qual é P(X >= 1)? (insira um decimal)", lambda),
			Answer:      probDecimal4(p),
			Explanation: fmt.Sprintf("P(X >= 1) = 1 - P(X = 0) = 1 - e^(-%d) = %s.", lambda, probDecimal4(p)),
			Facts:       map[string]string{"lambda": strconv.Itoa(lambda), "answer": probDecimal4(p)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

func factorialInt(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

// ---------------------------------------------------------------------------
// Normal distribution
// ---------------------------------------------------------------------------

type normalDistributionGen struct{}

func (g *normalDistributionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mu := -2 + rand.Intn(8)
	sigma := 1 + rand.Intn(4)
	switch probBridgeOrdinal(ctx) {
	case 1:
		d := -3 + rand.Intn(7)
		if d == 0 {
			d = 1
		}
		x := mu + d*sigma
		z := float64(d)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável normal tem média %d e desvio padrão %d. Qual é o escore z de x = %d? (insira um número)", mu, sigma, x),
			Answer:      probDecimal(z),
			Explanation: fmt.Sprintf("z = (x - mu) / sigma = (%d - %d) / %d = %s.", x, mu, sigma, probDecimal(z)),
			Facts:       map[string]string{"mu": strconv.Itoa(mu), "sigma": strconv.Itoa(sigma), "x": strconv.Itoa(x), "answer": probDecimal(z)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		k := 1 + rand.Intn(3)
		outside := rand.Intn(2) == 1
		percent := map[int]string{1: "68", 2: "95", 3: "99.7"}[k]
		if outside {
			percent = map[int]string{1: "32", 2: "5", 3: "0.3"}[k]
		}
		where := "within"
		if outside {
			where = "outside"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Usando a regra empírica, qual porcentagem de uma distribuição normal está %s %d desvios padrão da média? (insira um número)", where, k),
			Answer:      percent,
			Explanation: fmt.Sprintf("A regra empírica dá cerca de %s por cento %s %d desvios padrão.", percent, where, k),
			Facts:       map[string]string{"k": strconv.Itoa(k), "where": where, "answer": percent},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		k := 1 + rand.Intn(3)
		x := mu + k*sigma
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável normal tem média %d e desvio padrão %d. Qual é o extremo superior do intervalo dentro de %d desvios padrão? (insira um número)", mu, sigma, k),
			Answer:      strconv.Itoa(x),
			Explanation: fmt.Sprintf("O extremo superior é mu + %d sigma = %d + %d * %d = %d.", k, mu, k, sigma, x),
			Facts:       map[string]string{"mu": strconv.Itoa(mu), "sigma": strconv.Itoa(sigma), "k": strconv.Itoa(k), "answer": strconv.Itoa(x)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Skewness and kurtosis
// ---------------------------------------------------------------------------

type skewKurtosisGen struct{}

func (g *skewKurtosisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		type shape struct {
			text string
			code int
		}
		shapes := []shape{
			{"Uma distribuição tem uma cauda longa à direita e sua média excede sua mediana.", 1},
			{"Uma distribuição tem uma cauda longa à esquerda e sua mediana excede sua média.", -1},
			{"Uma distribuição é simétrica em relação ao seu centro.", 0},
			{"A maioria das observações fica próxima do extremo inferior, com alguns valores muito grandes.", 1},
			{"A maioria das observações fica próxima do extremo superior, com alguns valores muito pequenos.", -1},
			{"A média e a mediana coincidem e as duas caudas se espelham.", 0},
		}
		s := shapes[rand.Intn(len(shapes))]
		return generator.Problem{
			Question:    fmt.Sprintf("%s Qual é o sinal da assimetria? Insira 1 para positiva, -1 para negativa ou 0 para zero.", s.text),
			Answer:      strconv.Itoa(s.code),
			Explanation: fmt.Sprintf("A forma descrita tem sinal de assimetria %d.", s.code),
			Facts:       map[string]string{"answer": strconv.Itoa(s.code)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		type dist struct {
			name string
			val  string
		}
		ds := []dist{
			{"a distribuição normal", "0"},
			{"a distribuição uniforme em um intervalo", "-1.2"},
			{"a distribuição exponencial", "6"},
			{"a distribuição de Bernoulli com p = 0.5", "-2"},
			{"a distribuição de Laplace", "3"},
			{"a distribuição de Poisson com taxa 2", "0.5"},
		}
		d := ds[rand.Intn(len(ds))]
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a curtose em excesso de %s? (insira um decimal)", d.name),
			Answer:      d.val,
			Explanation: fmt.Sprintf("A curtose padronizada de %s dá curtose em excesso %s.", d.name, d.val),
			Facts:       map[string]string{"answer": d.val},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		skew := []string{"0.5", "-0.5", "1", "-1"}[rand.Intn(4)]
		sigma := 2 + rand.Intn(3)
		s, _ := strconv.ParseFloat(skew, 64)
		mu3 := s * math.Pow(float64(sigma), 3)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma distribuição tem assimetria %s e desvio padrão %d. Qual é o seu terceiro momento central? (insira um número)", skew, sigma),
			Answer:      probDecimal(mu3),
			Explanation: fmt.Sprintf("A assimetria é mu3 / sigma^3, então mu3 = %s * %d^3 = %s.", skew, sigma, probDecimal(mu3)),
			Facts:       map[string]string{"skew": skew, "sigma": strconv.Itoa(sigma), "answer": probDecimal(mu3)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Conditional densities
// ---------------------------------------------------------------------------

type conditionalDensityGen struct{}

func (g *conditionalDensityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	width := 2 + rand.Intn(4)
	y := 2 + rand.Intn(8)
	switch probBridgeOrdinal(ctx) {
	case 1:
		a := rand.Intn(5)
		val := 1 / float64(width)
		return generator.Problem{
			Question:    fmt.Sprintf("X é uniforme no intervalo de %d a %d dado Y = y. Qual é a densidade condicional f(x | y)? (insira um decimal)", a, a+width),
			Answer:      probDecimal4(val),
			Explanation: fmt.Sprintf("Uma densidade uniforme em um intervalo de largura %d tem altura 1/%d = %s.", width, width, probDecimal4(val)),
			Facts:       map[string]string{"width": strconv.Itoa(width), "lo": strconv.Itoa(a), "answer": probDecimal4(val)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		mean := float64(y) / 2
		return generator.Problem{
			Question:    fmt.Sprintf("Dado Y = %d, X é uniforme no intervalo de 0 a %d. Qual é E[X | Y = %d]? (insira um número)", y, y, y),
			Answer:      probDecimal(mean),
			Explanation: fmt.Sprintf("O ponto médio de [0, %d] é %d / 2 = %s.", y, y, probDecimal(mean)),
			Facts:       map[string]string{"y": strconv.Itoa(y), "answer": probDecimal(mean)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		c := 1 + rand.Intn(y)
		p := float64(c) / float64(y)
		return generator.Problem{
			Question:    fmt.Sprintf("Dado Y = %d, X é uniforme em [0, %d]. Qual é P(X <= %d | Y = %d)? (insira um decimal)", y, y, c, y),
			Answer:      probDecimal4(p),
			Explanation: fmt.Sprintf("A probabilidade condicional é o comprimento do intervalo %d dividido por %d, que é %s.", c, y, probDecimal4(p)),
			Facts:       map[string]string{"y": strconv.Itoa(y), "c": strconv.Itoa(c), "answer": probDecimal4(p)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Probability generating functions
// ---------------------------------------------------------------------------

type pgfGen struct{}

func (g *pgfGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		type model struct {
			name string
			p0   string
		}
		ms := []model{
			{"uma variável de Bernoulli com probabilidade de sucesso 0.3", "0.7"},
			{"uma variável de Bernoulli com probabilidade de sucesso 0.5", "0.5"},
			{"uma variável de Bernoulli com probabilidade de sucesso 0,8", "0.2"},
			{"uma variável geométrica com probabilidade de sucesso 0,25", "0.25"},
			{"uma variável geométrica com probabilidade de sucesso 0,5", "0.5"},
			{"uma variável de Poisson com taxa 1", "0.3679"},
			{"uma variável de Poisson com taxa 2", "0.1353"},
			{"uma variável de Poisson com taxa 3", "0.0498"},
		}
		m := ms[rand.Intn(len(ms))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para %s, qual é G(0) = P(X = 0)? (insira um decimal)", m.name),
			Answer:      m.p0,
			Explanation: fmt.Sprintf("G(0) mantém apenas o termo constante da função geradora, então é P(X = 0) = %s.", m.p0),
			Facts:       map[string]string{"answer": m.p0},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		p := 0.2 + 0.1*float64(rand.Intn(6))
		kind := rand.Intn(3)
		var mean float64
		var name string
		switch kind {
		case 0:
			name = fmt.Sprintf("uma variável de Bernoulli com p = %.1f", p)
			mean = p
		case 1:
			name = fmt.Sprintf("uma variável geométrica com p = %.1f", p)
			mean = (1 - p) / p
		default:
			lambda := 1 + rand.Intn(5)
			name = fmt.Sprintf("uma variável de Poisson com taxa %d", lambda)
			mean = float64(lambda)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Para %s, use G'(1) para encontrar a média. (insira um decimal)", name),
			Answer:      probDecimal(mean),
			Explanation: fmt.Sprintf("A derivada da função geradora em 1 é a média, que é %s.", probDecimal(mean)),
			Facts:       map[string]string{"answer": probDecimal(mean)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		p := 0.2 + 0.1*float64(rand.Intn(6))
		kind := rand.Intn(2)
		var variance float64
		var name string
		if kind == 0 {
			name = fmt.Sprintf("uma variável de Bernoulli com p = %.1f", p)
			variance = p * (1 - p)
		} else {
			name = fmt.Sprintf("uma variável geométrica com p = %.1f", p)
			variance = (1 - p) / (p * p)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Para %s, qual é a variância? (insira um decimal)", name),
			Answer:      probDecimal4(variance),
			Explanation: fmt.Sprintf("Usando os momentos fatoriais da função geradora, obtém-se a variância %s.", probDecimal4(variance)),
			Facts:       map[string]string{"answer": probDecimal4(variance)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Recurrence and return times
// ---------------------------------------------------------------------------

type recurrenceGen struct{}

func (g *recurrenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch probBridgeOrdinal(ctx) {
	case 1:
		self := []string{"0.25", "0.4", "0.5", "0.6", "0.75"}[rand.Intn(5)]
		return generator.Problem{
			Question:    fmt.Sprintf("Uma cadeia de Markov tem probabilidade de transição em um passo P(i, i) = %s. Qual é a probabilidade de retorno em um passo ao estado i? (insira um decimal)", self),
			Answer:      self,
			Explanation: fmt.Sprintf("A probabilidade de retorno em um passo é a entrada diagonal P(i, i) = %s.", self),
			Facts:       map[string]string{"answer": self},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		pi := []string{"0.05", "0.1", "0.125", "0.2", "0.25", "0.4", "0.5"}[rand.Intn(7)]
		p, _ := strconv.ParseFloat(pi, 64)
		mean := 1 / p
		return generator.Problem{
			Question:    fmt.Sprintf("Uma cadeia irredutível recorrente positiva tem probabilidade estacionária %s para o estado i. Qual é o tempo médio de retorno a i? (insira um número)", pi),
			Answer:      probDecimal(mean),
			Explanation: fmt.Sprintf("O tempo médio de retorno é 1 / pi_i = 1 / %s = %s.", pi, probDecimal(mean)),
			Facts:       map[string]string{"pi": pi, "answer": probDecimal(mean)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		a := []string{"0.2", "0.4", "0.5", "0.6", "0.8"}[rand.Intn(5)]
		b := []string{"0.3", "0.5", "0.7"}[rand.Intn(3)]
		av, _ := strconv.ParseFloat(a, 64)
		bv, _ := strconv.ParseFloat(b, 64)
		val := av*av + (1-av)*(1-bv)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma cadeia de dois estados tem P(1,1) = %s e P(2,1) = %s. Qual é a probabilidade de retorno em dois passos ao estado 1? (insira um decimal)", a, b),
			Answer:      probDecimal4(val),
			Explanation: fmt.Sprintf("(P^2)(1,1) = P(1,1)P(1,1) + P(1,2)P(2,1) = %s * %s + %s * %s = %s.", a, a, probDecimal(1-av), b, probDecimal4(val)),
			Facts:       map[string]string{"answer": probDecimal4(val)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Optional stopping
// ---------------------------------------------------------------------------

type stoppingGen struct{}

func (g *stoppingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 4 + rand.Intn(8)
	k := 1 + rand.Intn(n-1)
	switch probBridgeOrdinal(ctx) {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Um martingal começa em %d e é parado em um tempo de parada limitado T. Qual é E[X_T]? (insira um número)", k),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("A parada opcional dá E[X_T] = E[X_0] = %d quando suas hipóteses valem.", k),
			Facts:       map[string]string{"start": strconv.Itoa(k), "answer": strconv.Itoa(k)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		val := k * (n - k)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma caminhada aleatória simétrica começa em %d e para em 0 ou %d. Qual é o número esperado de passos até a absorção? (insira um número)", k, n),
			Answer:      strconv.Itoa(val),
			Explanation: fmt.Sprintf("O tempo esperado de absorção é k(N - k) = %d * %d = %d.", k, n-k, val),
			Facts:       map[string]string{"k": strconv.Itoa(k), "n": strconv.Itoa(n), "answer": strconv.Itoa(val)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		p := float64(k) / float64(n)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma caminhada aleatória simétrica começa em %d e para em 0 ou %d. Qual é a probabilidade de atingir %d antes de 0? (insira um decimal)", k, n, n),
			Answer:      probDecimal4(p),
			Explanation: fmt.Sprintf("A probabilidade de atingir é k / N = %d / %d = %s.", k, n, probDecimal4(p)),
			Facts:       map[string]string{"k": strconv.Itoa(k), "n": strconv.Itoa(n), "answer": probDecimal4(p)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

// ---------------------------------------------------------------------------
// Transformations of random vectors
// ---------------------------------------------------------------------------

type multivariateTransformGen struct{}

func (g *multivariateTransformGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 1 + rand.Intn(4)
	b := 1 + rand.Intn(4)
	c := 1 + rand.Intn(3)
	d := 1 + rand.Intn(4)
	det := a*d - b*c
	if det == 0 {
		det = a*d + 1
	}
	switch probBridgeOrdinal(ctx) {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma transformação linear tem matriz [[%d, %d], [%d, %d]]. Qual é o valor absoluto do seu determinante jacobiano? (insira um número)", a, b, c, d),
			Answer:      strconv.Itoa(absInt(det)),
			Explanation: fmt.Sprintf("O determinante é %d * %d - %d * %d = %d, cujo valor absoluto é %d.", a, d, b, c, det, absInt(det)),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "answer": strconv.Itoa(absInt(det))},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		val := 1 / float64(absInt(det))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma densidade uniforme de 1 no quadrado unitário é transformada por uma matriz com determinante %d. Qual é a densidade na região imagem? (insira um decimal)", absInt(det)),
			Answer:      probDecimal4(val),
			Explanation: fmt.Sprintf("As densidades escalam por 1 / |det|, então a nova densidade é 1 / %d = %s.", absInt(det), probDecimal4(val)),
			Facts:       map[string]string{"det": strconv.Itoa(absInt(det)), "answer": probDecimal4(val)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		p := 1 + rand.Intn(4)
		q := 1 + rand.Intn(4)
		j := absInt(p * q)
		return generator.Problem{
			Question:    fmt.Sprintf("A transformação u = %d x e v = %d y tem determinante jacobiano %d. Qual é o determinante absoluto usado na fórmula da densidade? (insira um número)", p, q, p*q),
			Answer:      strconv.Itoa(j),
			Explanation: fmt.Sprintf("O determinante da transformação diagonal é %d * %d = %d.", p, q, p*q),
			Facts:       map[string]string{"answer": strconv.Itoa(j)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ---------------------------------------------------------------------------
// Probability integral transform
// ---------------------------------------------------------------------------

type integralTransformGen struct{}

func (g *integralTransformGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	lambda := 1 + rand.Intn(3)
	x := 1 + rand.Intn(6)
	switch probBridgeOrdinal(ctx) {
	case 1:
		f := 1 - math.Exp(-float64(lambda*x))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável exponencial tem taxa %d. Qual é F(%d)? (insira um decimal)", lambda, x),
			Answer:      probDecimal4(f),
			Explanation: fmt.Sprintf("F(x) = 1 - e^(-lambda x) = 1 - e^(-%d * %d) = %s.", lambda, x, probDecimal4(f)),
			Facts:       map[string]string{"lambda": strconv.Itoa(lambda), "x": strconv.Itoa(x), "answer": probDecimal4(f)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	case 2:
		u := []string{"0.2", "0.35", "0.5", "0.7", "0.9"}[rand.Intn(5)]
		return generator.Problem{
			Question:    fmt.Sprintf("U = F(X) é a transformação integral de probabilidade de uma variável contínua. Qual é P(U <= %s)? (insira um decimal)", u),
			Answer:      u,
			Explanation: fmt.Sprintf("A transformação faz U ser uniforme em [0, 1], então P(U <= %s) = %s.", u, u),
			Facts:       map[string]string{"u": u, "answer": u},
			KPOrdinal:   ctx.KPOrdinal,
		}
	default:
		u := []string{"0.25", "0.5", "0.75"}[rand.Intn(3)]
		uv, _ := strconv.ParseFloat(u, 64)
		v := -math.Log(1-uv) / float64(lambda)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma variável exponencial tem taxa %d. Use a transformação inversa com U = %s. Qual é o valor simulado? (insira um decimal)", lambda, u),
			Answer:      probDecimal4(v),
			Explanation: fmt.Sprintf("x = -ln(1 - U) / lambda = -ln(%s) / %d = %s.", probDecimal(1-uv), lambda, probDecimal4(v)),
			Facts:       map[string]string{"lambda": strconv.Itoa(lambda), "u": u, "answer": probDecimal4(v)},
			KPOrdinal:   ctx.KPOrdinal,
		}
	}
}
