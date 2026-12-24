package precalculus

// Count and parameter questions for the precalculus concepts that used to be
// recognition questions. The count form asks how many of eight listed
// statements are true, with the answer drawn uniformly from zero to eight so
// every value appears. The parameter forms ask for one number that follows
// from the stated model, so the learner computes rather than recognises.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type precalcVerdict struct {
	label string
	yes   bool
	note  string
}

const precalcDraw = 8

func countPrecalcVerdicts(lead string, pool []precalcVerdict) generator.Problem {
	var trueItems, falseItems []precalcVerdict
	for _, v := range pool {
		if v.yes {
			trueItems = append(trueItems, v)
		} else {
			falseItems = append(falseItems, v)
		}
	}

	var chosen []precalcVerdict
	var question string
	count := 0
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(precalcDraw + 1)
		rand.Shuffle(len(trueItems), func(i, j int) {
			trueItems[i], trueItems[j] = trueItems[j], trueItems[i]
		})
		rand.Shuffle(len(falseItems), func(i, j int) {
			falseItems[i], falseItems[j] = falseItems[j], falseItems[i]
		})
		chosen = append(chosen[:0], trueItems[:count]...)
		chosen = append(chosen, falseItems[:precalcDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) {
			chosen[i], chosen[j] = chosen[j], chosen[i]
		})

		var b strings.Builder
		b.WriteString(lead)
		for i, v := range chosen {
			fmt.Fprintf(&b, "\n\n(%c) %s", 'a'+i, v.label)
		}
		b.WriteString("\n\n(digite um número)")
		question = b.String()
		if !strings.Contains(question, strconv.Itoa(count)) {
			break
		}
	}

	var explanation strings.Builder
	fmt.Fprintf(&explanation, "Exatamente %d das %d afirmações são verdadeiras.", count, precalcDraw)
	for _, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		fmt.Fprintf(&explanation, "\n- %s: %s. %s", v.label, verdict, v.note)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(count),
		Explanation: explanation.String(),
		Facts:       map[string]string{"count": strconv.Itoa(count)},
	}
}

func polarCircleProblem() generator.Problem {
	pool := []precalcVerdict{
		{`\(r = a\)`, true, "Este é o círculo centrado no polo com raio a."},
		{`\(r = -a\)`, true, "Raio negativo traça o mesmo círculo que r = a."},
		{`\(r = a\cos\theta\)`, true, "Este é um círculo de diâmetro a que passa pelo polo, centrado no eixo polar."},
		{`\(r = a\sin\theta\)`, true, "Este é um círculo de diâmetro a que passa pelo polo, centrado na reta theta = 90 graus."},
		{`\(r = 2a\cos\theta\)`, true, "Este é um círculo de diâmetro 2a que passa pelo polo, centrado no eixo polar."},
		{`\(r = 2a\sin\theta\)`, true, "Este é um círculo de diâmetro 2a que passa pelo polo, centrado na reta theta = 90 graus."},
		{`\(r = a\cos(\theta - \alpha)\)`, true, "Este é um círculo que passa pelo polo, rotacionado pelo ângulo fixo alfa."},
		{`\(r = a\sin(\theta + \alpha)\)`, true, "Este é um círculo que passa pelo polo, rotacionado pelo ângulo fixo alfa."},
		{`\(\theta = \alpha\)`, false, "Um ângulo fixo é uma reta que passa pelo polo."},
		{`\(r = a\theta\)`, false, "Esta é uma espiral de Arquimedes."},
		{`\(r = a(1 + \cos\theta)\)`, false, "Este é um cardióide, não um círculo."},
		{`\(r = a\cos 2\theta\)`, false, "Esta é uma rosa de quatro pétalas."},
		{`\(r^2 = a^2\cos 2\theta\)`, false, "Esta é uma lemniscata."},
		{`\(r = a\sec\theta\)`, false, "Esta é a reta vertical x = a."},
		{`\(r = a\csc\theta\)`, false, "Esta é a reta horizontal y = a."},
		{`\(r = e^{a\theta}\)`, false, "Esta é uma espiral logarítmica."},
	}
	return countPrecalcVerdicts(
		`Nestas equações \(a > 0\) e \(\alpha\) é um ângulo fixo. Quantas representam um círculo?`,
		pool)
}

func parametricParabolaProblem() generator.Problem {
	pool := []precalcVerdict{
		{`\(x = t,\ y = t^2\)`, true, "Eliminando t, obtém-se y = x^2, uma parábola com concavidade para cima."},
		{`\(x = t^2,\ y = t\)`, true, "Eliminando t, obtém-se x = y^2, uma parábola com concavidade para a direita."},
		{`\(x = t + h,\ y = (t + h)^2\)`, true, "Com u = t + h, isto é y = u^2, uma parábola com concavidade para cima."},
		{`\(x = t^2 + h,\ y = t\)`, true, "Com u = t e x = u^2 + h, isto é uma parábola com concavidade para a direita."},
		{`\(x = kt,\ y = k^2 t^2\)`, true, "Eliminando t, obtém-se y = x^2, uma parábola com concavidade para cima."},
		{`\(x = k t^2,\ y = k t\)`, true, "Eliminando t, obtém-se x = y^2/k, uma parábola com concavidade para a direita."},
		{`\(x = (t + h)^2,\ y = t + h\)`, true, "Com u = t + h, isto é x = u^2, uma parábola com concavidade para a direita."},
		{`\(x = t^2,\ y = kt\)`, true, "Eliminando t, obtém-se y^2 = k^2 x, uma parábola com concavidade para a direita."},
		{`\(x = t,\ y = kt\)`, false, "Eliminando t, obtém-se y = kx, uma reta."},
		{`\(x = a\cos t,\ y = a\sin t\)`, false, "Este é o círculo x^2 + y^2 = a^2."},
		{`\(x = a\cos t,\ y = b\sin t\)`, false, "Esta é uma elipse, não uma parábola."},
		{`\(x = a\sec t,\ y = b\tan t\)`, false, "Esta é uma hipérbole."},
		{`\(x = t,\ y = t^n\)`, false, "Com n maior que dois, esta é uma curva de grau mais alto, não uma parábola."},
		{`\(x = t,\ y = e^t\)`, false, "Esta é uma curva exponencial."},
		{`\(x = t\cos t,\ y = t\sin t\)`, false, "Esta é uma espiral."},
		{`\(x = a,\ y = t\)`, false, "Esta é a reta vertical x = a."},
	}
	return countPrecalcVerdicts(
		`Nestas parametrizações, \(h\), \(k\), \(a\) e \(b\) são constantes não nulas e \(n\) é um inteiro maior que dois. Quantas representam uma parábola?`,
		pool)
}

func transformationPointProblem(ctx generator.GeneratorContext) generator.Problem {
	limit := 2 + int(ctx.Difficulty*4)
	h := 1 + rand.Intn(limit)
	k := 1 + rand.Intn(limit)
	a := 2 + rand.Intn(3)
	p := -4 + rand.Intn(9)
	q := -4 + rand.Intn(9)

	var form, coordinate, reason string
	answer := 0
	switch rand.Intn(6) {
	case 0:
		form = fmt.Sprintf(`\(g(x) = f(x - %d)\)`, h)
		coordinate = "x"
		answer = p + h
		reason = fmt.Sprintf("O gráfico se desloca para a direita em %d, então a coordenada x se torna %d + %d = %d.", h, p, h, answer)
	case 1:
		form = fmt.Sprintf(`\(g(x) = f(x + %d)\)`, h)
		coordinate = "x"
		answer = p - h
		reason = fmt.Sprintf("O gráfico se desloca para a esquerda em %d, então a coordenada x se torna %d - %d = %d.", h, p, h, answer)
	case 2:
		form = fmt.Sprintf(`\(g(x) = f(x) + %d\)`, k)
		coordinate = "y"
		answer = q + k
		reason = fmt.Sprintf("O gráfico se desloca para cima em %d, então a coordenada y se torna %d + %d = %d.", k, q, k, answer)
	case 3:
		form = fmt.Sprintf(`\(g(x) = f(x) - %d\)`, k)
		coordinate = "y"
		answer = q - k
		reason = fmt.Sprintf("O gráfico se desloca para baixo em %d, então a coordenada y se torna %d - %d = %d.", k, q, k, answer)
	case 4:
		form = fmt.Sprintf(`\(g(x) = %d f(x)\)`, a)
		coordinate = "y"
		answer = a * q
		reason = fmt.Sprintf("Uma dilatação vertical por %d multiplica a coordenada y: %d vezes %d é %d.", a, a, q, answer)
	default:
		form = `\(g(x) = f(-x)\)`
		coordinate = "x"
		answer = -p
		reason = fmt.Sprintf("Refletir em relação ao eixo y leva a coordenada x %d para %d.", p, answer)
	}

	return generator.Problem{
		Question: fmt.Sprintf(
			`O ponto \((%d, %d)\) pertence ao gráfico de \(f\). O gráfico de %s é uma transformação do gráfico de \(f\). Qual é a coordenada %s do ponto correspondente no gráfico de \(g\)? (insira um número)`,
			p, q, form, coordinate),
		Answer:      strconv.Itoa(answer),
		Explanation: reason,
		Facts: map[string]string{
			"x": strconv.Itoa(p), "y": strconv.Itoa(q), "answer": strconv.Itoa(answer),
		},
	}
}

func precalcDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func continuousCompoundingProblem(ctx generator.GeneratorContext) generator.Problem {
	principal := 500 * (1 + rand.Intn(8))
	rate := float64(1+rand.Intn(9)) / 100
	years := 1 + rand.Intn(10)
	rateText := precalcDecimal(rate)

	switch rand.Intn(3) {
	case 0:
		exponent := rate * float64(years)
		return generator.Problem{
			Question: fmt.Sprintf(
				`Uma conta cresce de acordo com \(A(t) = P e^{rt}\). Com \(r = %s\) e \(t = %d\), qual é o expoente \(rt\)? (insira um decimal)`,
				rateText, years),
			Answer: precalcDecimal(exponent),
			Explanation: fmt.Sprintf(
				"Multiplique a taxa pelo tempo: %s vezes %d é igual a %s.", rateText, years, precalcDecimal(exponent)),
			Facts: map[string]string{
				"principal": strconv.Itoa(principal), "rate": rateText, "years": strconv.Itoa(years),
			},
		}
	case 1:
		return generator.Problem{
			Question: fmt.Sprintf(
				`Uma conta cresce de acordo com \(A(t) = P e^{rt}\) com principal \(P = %d\). Qual é \(A(0)\)? (insira um número)`,
				principal),
			Answer: strconv.Itoa(principal),
			Explanation: fmt.Sprintf(
				"Em t = 0, o fator exponencial é 1, então A(0) é igual ao principal, %d.", principal),
			Facts: map[string]string{
				"principal": strconv.Itoa(principal), "rate": rateText, "years": strconv.Itoa(years),
			},
		}
	default:
		return generator.Problem{
			Question: fmt.Sprintf(
				`Um investimento é modelado por \(A(t) = P e^{rt}\), e o expoente é \(%st\). Qual é a taxa anual \(r\) como decimal? (insira um decimal)`,
				rateText),
			Answer: rateText,
			Explanation: fmt.Sprintf(
				"O expoente tem a forma rt, então o coeficiente de t é a taxa, %s.", rateText),
			Facts: map[string]string{
				"principal": strconv.Itoa(principal), "rate": rateText, "years": strconv.Itoa(years),
			},
		}
	}
}

func coolingTemperatureProblem(ctx generator.GeneratorContext) generator.Problem {
	ambient := 10 + 5*rand.Intn(5)
	excess := 40 + 10*rand.Intn(6)
	initial := ambient + excess
	k := float64(1+rand.Intn(5)) / 10
	formula := fmt.Sprintf(`\(T(t) = %d + %d e^{-%st}\)`, ambient, excess, precalcDecimal(k))

	var ask, reason string
	answer := 0
	switch rand.Intn(5) {
	case 0:
		ask = "Qual é a temperatura ambiente?"
		answer = ambient
		reason = fmt.Sprintf("O termo constante é a temperatura ambiente, %d.", ambient)
	case 1:
		ask = `Qual é a temperatura em \(t = 0\)?`
		answer = initial
		reason = fmt.Sprintf("Em t = 0 a exponencial é 1, então T(0) = %d + %d = %d.", ambient, excess, initial)
	case 2:
		ask = "Qual é o excesso de temperatura inicial em relação à temperatura ambiente?"
		answer = excess
		reason = fmt.Sprintf("O coeficiente da exponencial é o excesso inicial, %d.", excess)
	case 3:
		ask = "A que temperatura o objeto se aproxima após um longo tempo?"
		answer = ambient
		reason = fmt.Sprintf("O termo exponencial decai para zero, restando a temperatura ambiente %d.", ambient)
	default:
		ask = "Qual é o coeficiente que multiplica a exponencial?"
		answer = excess
		reason = fmt.Sprintf("O coeficiente na frente da exponencial é %d.", excess)
	}

	return generator.Problem{
		Question: fmt.Sprintf(
			`Um corpo esfria de acordo com %s, onde t está em minutos. %s (insira um número)`,
			formula, ask),
		Answer:      strconv.Itoa(answer),
		Explanation: reason,
		Facts: map[string]string{
			"ambient": strconv.Itoa(ambient), "initial": strconv.Itoa(initial),
			"excess": strconv.Itoa(excess), "k": precalcDecimal(k),
		},
	}
}
