package probability

// Wave 6 probability theory, remaining batch. The generator uses small exact
// models: renewal counts, two-state queues, Ito moments, finite Gaussians,
// HMMs, Kalman updates, concentration bounds, Bayes risks and entropy on
// powers of two. Every answer is an integer and every instance is in Facts.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave6Remaining(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"prob.process.renewal":       "renewal",
		"prob.process.queue":         "queue",
		"prob.process.ito":           "ito",
		"prob.process.sde":           "sde",
		"prob.process.gaussian":      "gaussian",
		"prob.process.hidden_markov": "hmm",
		"prob.process.kalman":        "kalman",
		"prob.conc.hoeffding":        "hoeffding",
		"prob.conc.bernstein":        "bernstein",
		"prob.conc.mcdiarmid":        "mcdiarmid",
		"prob.limit.lindeberg":       "lindeberg",
		"prob.limit.berry_esseen":    "berry",
		"prob.limit.local_clt":       "local_clt",
		"prob.bayes.conjugate":       "conjugate",
		"prob.bayes.predictive":      "predictive",
		"prob.decision.bayes_risk":   "bayes_risk",
		"prob.decision.minimax":      "minimax",
		"prob.info.entropy":          "entropy",
		"prob.info.kl":               "kl",
	} {
		reg.Register(id, &w6ProbRemainingGen{kind: kind})
	}
}

type w6ProbRemainingGen struct{ kind string }

func (g *w6ProbRemainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "renewal":
		return w6Renewal(kp)
	case "queue":
		return w6Queue(kp)
	case "ito":
		return w6Ito(kp)
	case "sde":
		return w6SDE(kp)
	case "gaussian":
		return w6Gaussian(kp)
	case "hmm":
		return w6HMM(kp)
	case "kalman":
		return w6Kalman(kp)
	case "hoeffding":
		return w6Hoeffding(kp)
	case "bernstein":
		return w6Bernstein(kp)
	case "mcdiarmid":
		return w6McDiarmid(kp)
	case "lindeberg":
		return w6Lindeberg(kp)
	case "berry":
		return w6Berry(kp)
	case "local_clt":
		return w6LocalCLT(kp)
	case "conjugate":
		return w6Conjugate(kp)
	case "predictive":
		return w6Predictive(kp)
	case "bayes_risk":
		return w6BayesRisk(kp)
	case "minimax":
		return w6Minimax(kp)
	case "entropy":
		return w6Entropy(kp)
	case "kl":
		return w6KL(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w6PM(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w6PRI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w6PRem(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w6Renewal(kp int) generator.Problem {
	mu := w6PRem(2, 12)
	t := mu * w6PRem(3, 9)
	f := map[string]string{"mu": strconv.Itoa(mu), "t": strconv.Itoa(t)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Um processo de renovação tem tempo entre chegadas determinístico %d. Quantas renovações ocorrem até o tempo %d?", mu, t), strconv.Itoa(t/mu),
			"Divida o horizonte pelo tempo entre chegadas.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um processo de renovação tem tempo entre chegadas determinístico %d. Qual é o tempo médio entre chegadas?", mu), strconv.Itoa(mu),
			"A média é o tempo entre chegadas determinístico.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Um processo de renovação tem tempo entre chegadas determinístico %d. Qual é o número esperado de renovações até o tempo %d?", mu, 2*t), strconv.Itoa(2*t/mu),
			"O dobro do horizonte anterior dá o dobro do número de renovações.", f)
	}
}

type w6QueuePair struct{ lambda, mu int }

func w6Queue(kp int) generator.Problem {
	pairs := []w6QueuePair{{1, 2}, {2, 4}, {3, 6}, {2, 3}, {3, 4}, {4, 5}, {1, 3}, {2, 5}, {3, 5}, {5, 6}, {1, 4}, {4, 6}}
	p := pairs[rand.Intn(len(pairs))]
	rho100 := 100 * p.lambda / p.mu
	empty100 := 100 - rho100
	L := p.lambda / (p.mu - p.lambda)
	f := map[string]string{"lambda": strconv.Itoa(p.lambda), "mu": strconv.Itoa(p.mu)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Uma fila M/M/1 tem taxa de chegada %d e taxa de serviço %d. Qual é 100 vezes sua intensidade de tráfego?", p.lambda, p.mu), strconv.Itoa(rho100),
			"A intensidade de tráfego é lambda/mu.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Uma fila M/M/1 tem taxa de chegada %d e taxa de serviço %d. Qual é 100 vezes a probabilidade estacionária de o sistema estar vazio?", p.lambda, p.mu), strconv.Itoa(empty100),
			"A probabilidade de estar vazio é 1-rho.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Uma fila M/M/1 tem taxa de chegada %d e taxa de serviço %d. Qual é o número esperado de clientes no sistema?", p.lambda, p.mu), strconv.Itoa(L),
			"O número médio no sistema é rho/(1-rho).", f)
	}
}

func w6Ito(kp int) generator.Problem {
	t := w6PRem(1, 6)
	c := w6PRem(1, 12)
	f := map[string]string{"t": strconv.Itoa(t), "c": strconv.Itoa(c)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Para a integral de Ito %d vezes a integral de 0 a %d de dB_s, qual é a média?", c, t), "0",
			"Integrais de Ito de integrandos determinísticos têm média zero.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para a integral de Ito %d vezes a integral de 0 a %d de dB_s, qual é a variância?", c, t), strconv.Itoa(c*c*t),
			"A variância é a integral do integrando ao quadrado.", f)
	default:
		return w6PM(kp, fmt.Sprintf("A fórmula de Ito dá B_t^2 = t + C vezes a integral de B_s dB_s. Qual é C para o processo %d B_t?", c), strconv.Itoa(2*c),
			"Para c B_t, elevar ao quadrado introduz o fator c^2 e o termo cruzado tem coeficiente 2c.", f)
	}
}

func w6SDE(kp int) generator.Problem {
	a := w6PRem(1, 5)
	b := w6PRem(1, 4)
	h := w6PRem(1, 4)
	x0 := w6PRem(0, 5)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "h": strconv.Itoa(h), "x0": strconv.Itoa(x0)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("A EDE dX_t = %d dt + %d dW_t tem qual coeficiente de deriva?", a, b), strconv.Itoa(a),
			"A deriva é o coeficiente de dt.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("A EDE dX_t = %d dt + %d dW_t tem qual coeficiente de difusão?", a, b), strconv.Itoa(b),
			"A difusão é o coeficiente de dW.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para dX_t = %d dt + %d dW_t com X_0=%d, qual é a média de Euler após o passo h=%d?", a, b, x0, h), strconv.Itoa(x0+a*h),
			"O incremento browniano tem média zero, então a média avança a*h.", f)
	}
}

func w6Gaussian(kp int) generator.Problem {
	s := w6PRem(1, 4)
	t := s + w6PRem(1, 5)
	n := w6PRem(2, 12)
	f := map[string]string{"s": strconv.Itoa(s), "t": strconv.Itoa(t), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Para o movimento browniano, quanto é Cov(B_%d,B_%d)?", s, t), strconv.Itoa(s),
			"A covariância é min(s,t).", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um processo gaussiano é observado em %d instantes de tempo. Qual é a dimensão de sua distribuição finito-dimensional?", n), strconv.Itoa(n),
			"Uma observação por instante de tempo dá um vetor gaussiano n-dimensional.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para o movimento browniano com s=%d e t=%d, E[B_t|B_s] é igual a (s/t) B_s. Quanto é t vezes o coeficiente s/t?", s, t), strconv.Itoa(s),
			"Multiplique o coeficiente por t.", f)
	}
}

func w6HMM(kp int) generator.Problem {
	k := w6PRem(2, 24)
	e00 := w6PRem(1, 99)
	e01 := w6PRem(1, 99)
	f := map[string]string{"states": strconv.Itoa(k), "emit00": strconv.Itoa(e00), "emit01": strconv.Itoa(e01)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Um modelo oculto de Markov tem %d estados. Quantos parâmetros de transição livres são necessários quando cada linha da matriz de transição soma um?", k), strconv.Itoa(k*(k-1)),
			"Cada uma das k linhas tem k-1 entradas livres.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para um HMM de dois estados, a probabilidade de emissão do símbolo 0 a partir do estado 0 é %d/100. Quanto é 100 vezes essa probabilidade?", e00), strconv.Itoa(e00),
			"A probabilidade já está expressa em centésimos.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para um HMM de dois estados, a probabilidade de emissão do símbolo 1 a partir do estado 0 é %d/100. Quanto é 100 vezes essa probabilidade?", e01), strconv.Itoa(e01),
			"A probabilidade já está expressa em centésimos.", f)
	}
}

func w6Kalman(kp int) generator.Problem {
	P := w6PRem(2, 6)
	Q := w6PRem(1, 4)
	R := w6PRem(1, 4)
	prior := w6PRem(0, 9)
	z := w6PRem(0, 9)
	f := map[string]string{"P": strconv.Itoa(P), "Q": strconv.Itoa(Q), "R": strconv.Itoa(R), "prior": strconv.Itoa(prior), "z": strconv.Itoa(z)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Um filtro de Kalman tem variância a priori %d e variância do ruído do processo %d. Qual é a variância prevista?", P, Q), strconv.Itoa(P+Q),
			"A variância prevista é P+Q.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Uma atualização de Kalman tem variância prevista %d e variância do ruído de medição %d. Quanto é (P+R) vezes o ganho P/(P+R)?", P, R), strconv.Itoa(P),
			"Multiplique o ganho por P+R.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Uma atualização de Kalman tem P=%d, R=%d, média a priori %d e medição %d. Quanto é (P+R) vezes a média a posteriori?", P, R, prior, z), strconv.Itoa(R*prior+P*z),
			"A média a posteriori é uma média ponderada com pesos R e P.", f)
	}
}

func w6Hoeffding(kp int) generator.Problem {
	n := 2 * w6PRem(1, 10)
	f := map[string]string{"n": strconv.Itoa(n), "eps": "1/2"}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Para n=%d e eps=1/2, o limite de Hoeffding é 2 exp(-2 n eps^2). Quanto é o expoente 2 n eps^2?", n), strconv.Itoa(n/2),
			"Substitua eps=1/2.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para n=%d e eps=1/2, qual é o expoente de Hoeffding após o tamanho da amostra ser dobrado?", n), strconv.Itoa(2*n),
			"O expoente é n/2 no tamanho de amostra n, então dobrar n dá expoente n.", f)
	default:
		t := w6PRem(1, 12)
		f["target"] = strconv.Itoa(t)
		return w6PM(kp, fmt.Sprintf("Para eps=1/2, qual tamanho de amostra faz o expoente de Hoeffding 2 n eps^2 ser igual a %d?", t), strconv.Itoa(2*t),
			"Resolva n/2=t.", f)
	}
}

func w6Bernstein(kp int) generator.Problem {
	v := w6PRem(1, 12) // variance numerator over 4
	n := w6PRem(2, 6)
	den := 3*v + 2
	f := map[string]string{"v_num": strconv.Itoa(v), "v_den": "4", "n": strconv.Itoa(n), "den": strconv.Itoa(den)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Para variância %d/4 e eps=1/2, o denominador de Bernstein é (3v+2)/6. Quanto é 12 vezes esse denominador?", v), strconv.Itoa(6*v+4),
			"Multiplique (3v+2)/6 por 12: 2(3v+2) = 6v+4.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para variância %d/4 e eps=1/2, quanto é 3v+2 no denominador do expoente de Bernstein?", v), strconv.Itoa(den),
			"Use o denominador escalado.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para variância %d/4, após a variância ser dobrada, qual é o numerador sobre 6 do denominador de Bernstein?", v), strconv.Itoa(6*v+2),
			"Dobre o termo da variância: 3(2v)+2 = 6v+2.", f)
	}
}

func w6McDiarmid(kp int) generator.Problem {
	n := 2 * w6PRem(2, 30)
	t := n / 2
	f := map[string]string{"n": strconv.Itoa(n), "t": strconv.Itoa(t)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Uma função de %d variáveis independentes tem diferenças limitadas todas iguais a 1. Qual é a soma dos limites ao quadrado?", n), strconv.Itoa(n),
			"Some n uns.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para n=%d e t=%d, o expoente de McDiarmid 2t^2/n é igual a qual inteiro?", n, t), strconv.Itoa(n/2),
			"Substitua t=n/2.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para n=%d e t=%d, por qual fator o expoente de McDiarmid muda quando t é dobrado?", n, t), "4",
			"O expoente é 2t^2/n, então dobrar t multiplica o expoente por 4.", f)
	}
}

func w6Lindeberg(kp int) generator.Problem {
	total := w6PRem(10, 20)
	max := w6PRem(1, total/4)
	f := map[string]string{"total": strconv.Itoa(total), "max": strconv.Itoa(max)}
	switch kp {
	case 1:
		ok := 0
		if max*10 < total {
			ok = 1
		}
		return w6PM(kp, fmt.Sprintf("Um arranjo triangular tem variância total %d e maior variância individual %d. A condição de Lindeberg de verificação pequena max*10 < total é válida? Digite 1 para sim e 0 para não.", total, max), strconv.Itoa(ok),
			"Compare a maior variância com um décimo do total.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um arranjo triangular tem variância total %d e maior variância individual %d. Qual é a razão inteira total/max?", total, max), strconv.Itoa(total/max),
			"Divida a variância total pela variância máxima.", f)
	default:
		fail := 0
		if max*10 >= total {
			fail = 1
		}
		return w6PM(kp, fmt.Sprintf("Para variância total %d e maior variância %d, a condição de Lindeberg de verificação pequena falha? Digite 1 para sim e 0 para não.", total, max), strconv.Itoa(fail),
			"A condição falha quando max*10 é pelo menos o total.", f)
	}
}

func w6Berry(kp int) generator.Problem {
	sigma := w6PRem(1, 10)
	n := w6PRem(4, 15)
	f := map[string]string{"sigma": strconv.Itoa(sigma), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		k := w6PRem(1, 8)
		rho := sigma * sigma * sigma * k
		f["rho"] = strconv.Itoa(rho)
		f["k"] = strconv.Itoa(k)
		return w6PM(kp, fmt.Sprintf("Um limite de Berry-Esseen tem sigma=%d e terceiro momento absoluto %d. O momento é sigma ao cubo vezes um inteiro k. Qual é k?", sigma, rho), strconv.Itoa(k),
			"Divida o terceiro momento absoluto por sigma ao cubo.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um limite de Berry-Esseen tem sigma=%d. Qual é sigma ao cubo?", sigma), strconv.Itoa(sigma*sigma*sigma),
			"Eleve sigma ao cubo.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Um limite de Berry-Esseen usa n=%d e sigma=%d. Qual é n vezes sigma ao cubo?", n, sigma), strconv.Itoa(n*sigma*sigma*sigma),
			"Multiplique o tamanho da amostra por sigma ao cubo.", f)
	}
}

func w6LocalCLT(kp int) generator.Problem {
	v := w6PRem(1, 10)
	n := w6PRem(1, 10)
	f := map[string]string{"v": strconv.Itoa(v), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Para uma amostra de tamanho n=%d, o fator de normalização do limite central local é proporcional a n elevado a qual denominador do expoente? Digite o denominador.", n), "2",
			"O fator é proporcional a n^(-1/2), então o denominador do expoente é 2.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Para %d variáveis de rede, cada uma com variância %d, qual é a variância da soma delas?", n, v), strconv.Itoa(n*v),
			"As variâncias se somam para variáveis independentes.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Para uma amostra de tamanho n=%d, o fator de normalização do limite central local é proporcional a n^(-1/2). Qual é o numerador positivo do expoente?", n), "1",
			"O fator é proporcional a n^(-1/2), então o numerador positivo é 1.", f)
	}
}

func w6Conjugate(kp int) generator.Problem {
	a := w6PRem(1, 5)
	b := w6PRem(1, 5)
	s := w6PRem(1, 5)
	fail := w6PRem(1, 5)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "successes": strconv.Itoa(s), "failures": strconv.Itoa(fail)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Um prior Beta(%d,%d) observa %d sucessos. Qual é o alfa a posteriori?", a, b, s), strconv.Itoa(a+s),
			"Some os sucessos ao alfa.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um prior Beta(%d,%d) observa %d fracassos. Qual é o beta a posteriori?", a, b, fail), strconv.Itoa(b+fail),
			"Some os fracassos ao beta.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Um prior Beta(%d,%d) observa %d sucessos e %d fracassos. Qual é a força total a posteriori?", a, b, s, fail), strconv.Itoa(a+b+s+fail),
			"Some as quatro contagens.", f)
	}
}

func w6Predictive(kp int) generator.Problem {
	a := w6PRem(1, 5)
	b := w6PRem(1, 5)
	s := w6PRem(1, 5)
	fail := w6PRem(1, 5)
	total := a + b + s + fail
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "successes": strconv.Itoa(s), "failures": strconv.Itoa(fail), "total": strconv.Itoa(total)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Um posterior Beta(%d,%d) após %d sucessos e %d fracassos é usado para prever o próximo ensaio. Qual é o numerador da probabilidade preditiva de sucesso?", a, b, s, fail), strconv.Itoa(a+s),
			"O numerador preditivo é alfa mais os sucessos.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Um prior Beta(%d,%d) observa %d sucessos e %d fracassos. Qual é o denominador da probabilidade preditiva de sucesso?", a, b, s, fail), strconv.Itoa(total),
			"O denominador é a força total a posteriori.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Um prior Beta(%d,%d) observa %d sucessos e %d fracassos. Qual é o numerador da probabilidade preditiva de fracasso?", a, b, s, fail), strconv.Itoa(b+fail),
			"O numerador de fracasso é beta mais os fracassos.", f)
	}
}

func w6BayesRisk(kp int) generator.Problem {
	p := w6PRem(2, 8)
	l1 := w6PRem(1, 6)
	l2 := w6PRem(1, 6)
	r1 := p * l1
	r2 := (10 - p) * l2
	f := map[string]string{"prior": strconv.Itoa(p), "loss1": strconv.Itoa(l1), "loss2": strconv.Itoa(l2)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("A hipótese 1 tem prior %d/10. A ação 1 perde %d sob a hipótese 1 e 0 caso contrário. Qual é 10 vezes o seu risco de Bayes?", p, l1), strconv.Itoa(r1),
			"O risco é o prior vezes a perda.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("A hipótese 2 tem prior (10-%d)/10. A ação 2 perde %d sob a hipótese 2 e 0 caso contrário. Qual é 10 vezes o seu risco de Bayes?", p, l2), strconv.Itoa(r2),
			"O risco é o prior vezes a perda.", f)
	default:
		action := 1
		if r2 < r1 {
			action = 2
		}
		return w6PM(kp, fmt.Sprintf("Para as duas ações com riscos escalonados %d e %d, qual ação é a ação de Bayes? Digite 1 ou 2.", r1, r2), strconv.Itoa(action),
			"Escolha a ação com o menor risco.", f)
	}
}

func w6Minimax(kp int) generator.Problem {
	a, b := w6PRem(1, 6), w6PRem(1, 6)
	c, d := w6PRem(1, 6), w6PRem(1, 6)
	r1, r2 := maxInt(a, b), maxInt(c, d)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)}
	switch kp {
	case 1:
		return w6PM(kp, fmt.Sprintf("Uma matriz de perdas 2x2 tem entradas %d e %d na linha 1. Qual é a perda máxima na linha 1?", a, b), strconv.Itoa(r1),
			"Tome a maior entrada da linha.", f)
	case 2:
		return w6PM(kp, fmt.Sprintf("Uma matriz de perdas 2x2 tem entradas %d e %d na linha 2. Qual é a perda máxima na linha 2?", c, d), strconv.Itoa(r2),
			"Tome a maior entrada da linha.", f)
	default:
		return w6PM(kp, fmt.Sprintf("Os dois máximos de linha são %d e %d. Qual é o valor minimax?", r1, r2), strconv.Itoa(minInt(r1, r2)),
			"O valor minimax é o menor máximo de linha.", f)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func w6Entropy(kp int) generator.Problem {
	probs := [][]int{
		{1, 1}, {2, 2}, {4, 4},
		{1, 1, 2}, {2, 2, 4}, {4, 4, 8},
		{1, 1, 1, 1}, {2, 2, 2, 2}, {4, 4, 4, 4},
		{1, 1, 1, 1, 1, 1, 1, 1},
		{2, 2, 2, 2, 2, 2, 2, 2},
	}
	p := probs[rand.Intn(len(probs))]
	f := map[string]string{"weights": joinInts(p)}
	switch kp {
	case 1:
		total := 0
		for _, w := range p {
			total += w
		}
		weighted := 0
		for _, w := range p {
			weighted += w * (log2Int(total) - log2Int(w))
		}
		twoH := 2 * weighted / total
		return w6PM(kp, fmt.Sprintf("Uma distribuição tem pesos %s sobre os resultados. Qual é 2 vezes a sua entropia em bits?", joinInts(p)), strconv.Itoa(twoH),
			"A entropia é a soma de p log2(1/p); multiplique o resultado por 2.", f)
	case 2:
		n := 1 << w6PRem(1, 16)
		f["n"] = strconv.Itoa(n)
		return w6PM(kp, fmt.Sprintf("Duas variáveis independentes têm %d resultados igualmente prováveis cada. Qual é 2 vezes a entropia do par em bits?", n), strconv.Itoa(2*log2Int(n*n)),
			"A entropia de variáveis independentes se soma.", f)
	default:
		n := 1 << w6PRem(1, 16)
		f["outcomes"] = strconv.Itoa(n)
		return w6PM(kp, fmt.Sprintf("Qual é a entropia máxima em bits de uma distribuição sobre %d resultados igualmente prováveis?", n), strconv.Itoa(log2Int(n)),
			"A distribuição uniforme maximiza a entropia.", f)
	}
}

func log2Int(n int) int {
	c := 0
	for n > 1 {
		n /= 2
		c++
	}
	return c
}

func joinInts(xs []int) string {
	var s strings.Builder
	for i, x := range xs {
		if i > 0 {
			s.WriteString(",")
		}
		s.WriteString(strconv.Itoa(x))
	}
	return s.String()
}

func w6KL(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w6PRem(2, 16)
		f["n"] = strconv.Itoa(n)
		return w6PM(kp, fmt.Sprintf("Qual é a divergência KL em bits de uma massa pontual para a distribuição uniforme sobre %d resultados?", n), strconv.Itoa(log2Int(n)),
			"A massa pontual atribui probabilidade 1 a um evento de probabilidade 1/n, resultando em log2 n.", f)
	case 2:
		n := w6PRem(2, 12)
		f["n"] = strconv.Itoa(n)
		return w6PM(kp, fmt.Sprintf("Duas variáveis justas independentes com %d resultados cada têm qual informação mútua em bits?", n), "0",
			"Variáveis independentes têm informação mútua zero.", f)
	default:
		a := w6PRem(1, 9)
		b := w6PRem(1, 9)
		f["a"] = strconv.Itoa(a)
		f["b"] = strconv.Itoa(b)
		return w6PM(kp, fmt.Sprintf("Para variáveis independentes, H(X,Y)=H(X)+H(Y). Se H(X)=%d e H(Y)=%d, qual é H(X,Y)?", a, b), strconv.Itoa(a+b),
			"Some as entropias.", f)
	}
}
