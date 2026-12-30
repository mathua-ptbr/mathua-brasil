package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. sigctrl.lti.signals_energy

func genSignalsEnergyKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	decay := limit(1, 25)
	ans := fmt2(float64(amp*amp) / float64(2*decay))
	q := fmt.Sprintf("Um sinal de tempo contínuo é $x(t) = %d e^{-%d t}u(t)$, onde $u(t)$ é o degrau unitário. Encontre sua energia total $\\int_{-\\infty}^{\\infty}|x(t)|^2\\,dt$ arredondada para 2 casas decimais.", amp, decay)
	ex := fmt.Sprintf("Para $t \\ge 0$, $|x(t)|^2 = %d e^{-%d t}$. Integrando, obtém-se $E = \\frac{%d}{2 \\times %d} = %s$.", amp*amp, 2*decay, amp*amp, decay, ans)
	return mkProblem(cid, "sig_energy_exp", kp, q, ans, ex, meta("J", "amplitude^2*tempo", "a energia é não negativa", "(t, x(t))", "amplitude real e taxa de decaimento positiva", "a taxa de decaimento tende a zero e resulta em energia infinita"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genSignalsEnergyKP2(cid string, kp int) generator.Problem {
	amp := limit(2, 30)
	dc := limit(0, 20)
	ans := fmt2(float64(dc*dc) + float64(amp*amp)/2.0)
	q := fmt.Sprintf("Um sinal periódico é $x(t) = %d + %d\\cos(\\omega t + \\phi)$ com período $2\\pi/\\omega$. Encontre sua potência média em um período arredondada para 2 casas decimais.", dc, amp)
	ex := fmt.Sprintf("A componente DC contribui com $%d^2 = %d$ e a senoide contribui com $\\frac{%d^2}{2} = %s$. A soma delas é a potência média $%s$.", dc, dc*dc, amp, fmt2(float64(amp*amp)/2.0), ans)
	return mkProblem(cid, "sig_power_dc_tone", kp, q, ans, ex, meta("unidades de potência", "amplitude^2", "potência média em um período completo", "(t, x(t))", "sinal periódico com um tom senoidal", "a amplitude tende a zero e resta a potência DC"), map[string]string{"dc": strconv.Itoa(dc), "amp": strconv.Itoa(amp)})
}

func genSignalsEnergyKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp*amp) / (1.0 - r*r))
	q := fmt.Sprintf("Um sinal de tempo discreto é $x[n] = %d r^n u[n]$ com $r = %s$, onde $u[n]$ é o degrau unitário. Encontre sua energia total $\\sum_{n=0}^{\\infty}|x[n]|^2$ arredondada para 2 casas decimais.", amp, rStr)
	ex := fmt.Sprintf("Elevando ao quadrado, obtém-se $%d^2 r^{2n}$ e somando a série geométrica, obtém-se $E = \\frac{%d}{1 - %s^2} = %s$.", amp, amp*amp, rStr, ans)
	return mkProblem(cid, "sig_energy_discrete_geo", kp, q, ans, ex, meta("J", "amostra^2", "a energia discreta é não negativa", "(n, x[n])", "sequência geométrica causal decrescente com $0 < r < 1$", "r tende a 1 e faz a energia divergir"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 2. sigctrl.lti.impulse_step

func genImpulseStepKP1(cid string, kp int) generator.Problem {
	a := limit(1, 12)
	b := limit(1, 15)
	c := limit(-20, 20)
	t0 := limit(1, 12)
	ans := a*t0*t0 + b*t0 + c
	q := fmt.Sprintf("Usando a propriedade de peneiramento do impulso de Dirac, calcule $\\int_{-\\infty}^{\\infty}(%d t^2 + %d t + %d)\\delta(t - %d)\\,dt$.", a, b, c, t0)
	ex := fmt.Sprintf("O impulso $\\delta(t - %d)$ amostra o polinômio em $t = %d$: $%d(%d)^2 + %d(%d) + (%d) = %d$.", t0, t0, a, t0, b, t0, c, ans)
	return mkProblem(cid, "imp_sift_poly", kp, q, strconv.Itoa(ans), ex, meta("unidades de sinal", "valor do polinômio", "área unitária do impulso em t = t0", "(t, f(t))", "função de teste contínua no local do impulso", "função de teste constante resulta em seu valor constante"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t0": strconv.Itoa(t0)})
}

func genImpulseStepKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	jump := limit(-20, 20)
	t0 := limit(1, 15)
	span := limit(1, 15)
	tT := t0 + span
	ans := amp*tT + jump
	q := fmt.Sprintf("Um sinal de tempo contínuo é $x(t) = %d u(t) + (%d)\\delta(t - %d)$. Calcule a integral $\\int_{-\\infty}^{%d}x(t)\\,dt$.", amp, jump, t0, tT)
	ex := fmt.Sprintf("O degrau contribui com $%d \\times %d$ e o impulso contribui com $%d$, então a integral é $%d + (%d) = %d$.", amp, tT, jump, amp*tT, jump, ans)
	return mkProblem(cid, "step_delta_integral", kp, q, strconv.Itoa(ans), ex, meta("sinal*tempo", "amplitude*tempo", "a amplitude do degrau adiciona área e o impulso adiciona seu peso", "(t, x(t))", "o ponto final de integração está além do instante do impulso", "remover o impulso reduz a integral em seu peso"), map[string]string{"amp": strconv.Itoa(amp), "jump": strconv.Itoa(jump), "t0": strconv.Itoa(t0), "T": strconv.Itoa(tT)})
}

func genImpulseStepKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	mLen := limit(2, 12)
	jump := limit(-15, 15)
	k0 := limit(1, mLen+5)
	maxEnd := mLen
	if k0 > maxEnd {
		maxEnd = k0
	}
	nEnd := maxEnd + limit(1, 10)
	ans := amp*mLen + jump
	q := fmt.Sprintf("Um sinal de tempo discreto é igual a $%d$ para $0 \\le k \\le %d$, um bloco de comprimento $%d$, tem um impulso adicional de peso $%d$ em $k = %d$ e é zero nos demais pontos. Calcule a soma acumulada $\\sum_{k=-\\infty}^{%d}x[k]$.", amp, mLen-1, mLen, jump, k0, nEnd)
	ex := fmt.Sprintf("O bloco retangular contribui com $%d \\times %d = %d$ e o impulso adiciona $%d$, resultando em $%d$.", amp, mLen, amp*mLen, jump, ans)
	return mkProblem(cid, "imp_accumulate", kp, q, strconv.Itoa(ans), ex, meta("unidades de sinal", "amplitude", "o acúmulo soma cada amostra até N", "(k, x[k])", "o limite superior ultrapassa o suporte do sinal", "o limite superior antes do bloco omite a cauda"), map[string]string{"amp": strconv.Itoa(amp), "M": strconv.Itoa(mLen), "jump": strconv.Itoa(jump), "K": strconv.Itoa(k0), "N": strconv.Itoa(nEnd)})
}

// 3. sigctrl.lti.system_properties

func genSystemPropertiesKP1(cid string, kp int) generator.Problem {
	y1 := limit(-20, 30)
	y2 := limit(-20, 30)
	c1 := limit(2, 6)
	c2 := limit(-4, 4)
	ans := c1*y1 + c2*y2
	q := fmt.Sprintf("Um sistema LTI produz resposta $y_1(T) = %d$ para a entrada $x_1(t)$ e $y_2(T) = %d$ para a entrada $x_2(t)$. Pela linearidade, encontre a resposta em $t = T$ para a entrada $%d x_1(t) + (%d)x_2(t)$.", y1, y2, c1, c2)
	ex := fmt.Sprintf("A linearidade escala e soma as respostas: $%d \\times %d + (%d) \\times %d = %d$.", c1, y1, c2, y2, ans)
	return mkProblem(cid, "lti_superposition", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "estado inicial nulo e superposição linear", "(t, y(t))", "sistema LTI com estado nulo para ambas as entradas básicas", "anular um coeficiente isola a outra resposta"), map[string]string{"y1": strconv.Itoa(y1), "y2": strconv.Itoa(y2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)})
}

func genSystemPropertiesKP2(cid string, kp int) generator.Problem {
	a := limit(1, 8)
	b := limit(-20, 20)
	shift := limit(1, 8)
	span := limit(1, 10)
	tT := shift + span
	d := tT - shift
	ans := a*d*d + b
	q := fmt.Sprintf("Um sistema LTI tem resposta $y_1(t) = %d t^2 + (%d)$ para uma entrada $x_1(t)$. A invariância no tempo faz a resposta a $x_1(t - %d)$ ser igual a $y_1(t - %d)$. Encontre a saída da entrada deslocada em $t = %d$.", a, b, shift, shift, tT)
	ex := fmt.Sprintf("Calcule $y_1(%d - %d) = y_1(%d) = %d(%d)^2 + (%d) = %d$.", tT, shift, d, a, d, b, ans)
	return mkProblem(cid, "lti_shift_eval", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "o deslocamento temporal atrasa a resposta na mesma quantidade", "(t, y(t))", "sistema invariante no tempo com uma única resposta quadrática registrada", "deslocamento nulo recupera a resposta original"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "shift": strconv.Itoa(shift), "T": strconv.Itoa(tT)})
}

func genSystemPropertiesKP3(cid string, kp int) generator.Problem {
	h0 := limit(-5, 10)
	h1 := limit(-5, 10)
	h2 := limit(-5, 10)
	x0 := limit(-10, 20)
	x1 := limit(-10, 20)
	x2 := limit(-10, 20)
	ans := h0*x0 + h1*x1 + h2*x2
	q := fmt.Sprintf("Um sistema FIR causal de três coeficientes obedece a $y[n] = (%d)x[n] + (%d)x[n-1] + (%d)x[n-2]$. As entradas recentes são $x[10] = %d$, $x[9] = %d$ e $x[8] = %d$. Encontre $y[10]$.", h0, h1, h2, x0, x1, x2)
	ex := fmt.Sprintf("Substitua as entradas armazenadas: $y[10] = (%d)(%d) + (%d)(%d) + (%d)(%d) = %d$.", h0, x0, h1, x1, h2, x2, ans)
	return mkProblem(cid, "lti_fir_readout", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "os pesos dos coeficientes se aplicam às entradas presente e passadas", "(n, y[n])", "sistema FIR causal com duas amostras de memória", "um sistema de um coeficiente mantém apenas o termo h[0]"), map[string]string{"h0": strconv.Itoa(h0), "h1": strconv.Itoa(h1), "h2": strconv.Itoa(h2), "x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1), "x2": strconv.Itoa(x2)})
}

// 4. sigctrl.lti.discrete_convolution

func genDiscreteConvolutionKP1(cid string, kp int) generator.Problem {
	h0 := limit(-6, 9)
	h1 := limit(-6, 9)
	x0 := limit(-6, 9)
	x1 := limit(-6, 9)
	ans := h0*x1 + h1*x0
	q := fmt.Sprintf("As sequências de dois pontos são $h[0] = %d$, $h[1] = %d$, $x[0] = %d$ e $x[1] = %d$, com ambas as sequências nulas fora desses índices. Calcule a convolução $y[1] = \\sum_k h[k]x[1-k]$.", h0, h1, x0, x1)
	ex := fmt.Sprintf("Apenas $k = 0$ e $k = 1$ contribuem: $y[1] = (%d)(%d) + (%d)(%d) = %d$.", h0, x1, h1, x0, ans)
	return mkProblem(cid, "dconv_pair_n1", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "soma sobre todos os índices de atraso inteiros", "(n, y[n])", "sequências finitas de dois pontos de comprimento dois", "uma sequência reduzida a um impulso copia a outra"), map[string]string{"h0": strconv.Itoa(h0), "h1": strconv.Itoa(h1), "x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1)})
}

func genDiscreteConvolutionKP2(cid string, kp int) generator.Problem {
	a := limit(2, 4)
	b := a + limit(1, 3)
	n := limit(1, 6)
	scale := limit(1, 5)
	val := (ipowInt(b, n+1) - ipowInt(a, n+1)) / (b - a)
	ans := scale * val
	q := fmt.Sprintf("As sequências são $x[n] = %d a^n u[n]$ com $a = %d$ e $h[n] = b^n u[n]$ com $b = %d$, onde $a$ e $b$ são distintos. Encontre a soma de convolução $y[%d] = \\sum_{k=0}^{%d}x[k]h[%d-k]$.", scale, a, b, n, n, n)
	ex := fmt.Sprintf("A soma geométrica finita dá $y[%d] = %d \\sum_{k=0}^{%d}%d^k %d^{%d-k} = %d \\times \\frac{%d^{%d} - %d^{%d}}{%d - %d} = %d$.", n, scale, n, a, b, n, scale, b, n+1, a, n+1, b, a, ans)
	return mkProblem(cid, "dconv_geometric", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "convolução causal unilateral", "(n, y[n])", "razões geométricas positivas distintas com suporte causal", "n = 0 reduz a soma a um único produto"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "n": strconv.Itoa(n), "scale": strconv.Itoa(scale)})
}

func genDiscreteConvolutionKP3(cid string, kp int) generator.Problem {
	ampX := limit(1, 9)
	ampH := limit(1, 9)
	lenX := limit(2, 8)
	lenH := limit(2, 8)
	n0 := limit(0, lenX+lenH-2)
	lo := 0
	if n0-(lenH-1) > lo {
		lo = n0 - (lenH - 1)
	}
	hi := lenX - 1
	if n0 < hi {
		hi = n0
	}
	overlap := hi - lo + 1
	ans := ampX * ampH * overlap
	q := fmt.Sprintf("Uma sequência retangular $x[n] = %d$ para $0 \\le n \\le %d$ tem comprimento $%d$, e $h[n] = %d$ para $0 \\le n \\le %d$ tem comprimento $%d$; ambas são nulas nos demais pontos. Encontre o valor da convolução $y[%d]$.", ampX, lenX-1, lenX, ampH, lenH-1, lenH, n0)
	ex := fmt.Sprintf("A contagem de sobreposições em $n = %d$ é $%d$, então cada par sobreposto contribui com %d vezes %d e $y[%d] = %d$.", n0, overlap, ampX, ampH, n0, ans)
	return mkProblem(cid, "dconv_overlap", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "contagens de sobreposição de suporte finito para deslocamentos válidos", "(n, y[n])", "duas sequências retangulares finitas", "fora do suporte combinado a sobreposição é zero"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "lenX": strconv.Itoa(lenX), "lenH": strconv.Itoa(lenH), "n0": strconv.Itoa(n0)})
}

// 5. sigctrl.lti.continuous_convolution

func genContinuousConvolutionKP1(cid string, kp int) generator.Problem {
	ampX := limit(1, 9)
	ampH := limit(1, 9)
	lenX := limit(1, 8)
	lenH := limit(1, 8)
	t0 := limit(0, lenX+lenH)
	lo := 0.0
	if float64(t0-lenH) > lo {
		lo = float64(t0 - lenH)
	}
	hi := float64(lenX)
	if float64(t0) < hi {
		hi = float64(t0)
	}
	overlap := hi - lo
	if overlap < 0 {
		overlap = 0
	}
	ans := fmt2(float64(ampX*ampH) * overlap)
	q := fmt.Sprintf("Os pulsos são $x(t) = %d$ em $[0, %d]$ e $h(t) = %d$ em $[0, %d]$, zero em outros pontos. Calcule a integral de convolução em $t = %d$ arredondada para 2 casas decimais.", ampX, lenX, ampH, lenH, t0)
	ex := fmt.Sprintf("A integral de convolução é o comprimento da sobreposição vezes o produto das alturas. Em $t = %d$ o intervalo de sobreposição tem comprimento $%s$, então o valor é $%d \\times %d \\times %s = %s$.", t0, fmtClean(overlap), ampX, ampH, fmtClean(overlap), ans)
	return mkProblem(cid, "cconv_rect_overlap", kp, q, ans, ex, meta("sinal*tempo", "amplitude*tempo", "a integral de convolução integra x(tau)h(T-tau)", "(t, y(t))", "pulsos causais constantes por partes", "fora do intervalo de suporte a integral se anula"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "lenX": strconv.Itoa(lenX), "lenH": strconv.Itoa(lenH), "t0": strconv.Itoa(t0)})
}

func genContinuousConvolutionKP2(cid string, kp int) generator.Problem {
	ampX := limit(1, 20)
	ampH := limit(1, 20)
	decay := limit(1, 5)
	tT := limit(1, 8)
	val := float64(ampX*ampH) * (1.0 - math.Exp(-float64(decay*tT))) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("Os sinais são $x(t) = %d e^{-%d t}u(t)$ e $h(t) = %d u(t)$. Calcule a integral de convolução em $t = %d$ arredondada para 2 casas decimais.", ampX, decay, ampH, tT)
	ex := fmt.Sprintf("Para $t \\ge 0$, $y(t) = \\int_0^t %d \\times %d e^{-%d\\tau}\\,d\\tau = \\frac{%d}{%d}(1 - e^{-%d \\times %d}) = %s$.", ampX, ampH, decay, ampX*ampH, decay, decay, tT, ans)
	return mkProblem(cid, "cconv_exp_step", kp, q, ans, ex, meta("signal", "amplitude", "integral de convolução causal de zero a t", "(t, y(t))", "taxa de decaimento positiva com entrada exponencial causal", "t tende ao infinito dá a integral finita ampX*ampH/decay"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "decay": strconv.Itoa(decay), "T": strconv.Itoa(tT)})
}

func genContinuousConvolutionKP3(cid string, kp int) generator.Problem {
	ampX := limit(1, 20)
	ampH := limit(1, 20)
	a := limit(1, 6)
	b := limit(1, 6)
	for b == a {
		b = limit(1, 6)
	}
	tT := limit(1, 6)
	val := float64(ampX*ampH) * (math.Exp(-float64(a*tT)) - math.Exp(-float64(b*tT))) / float64(b-a)
	ans := fmt2(val)
	q := fmt.Sprintf("Os sinais são $x(t) = %d e^{-%d t}u(t)$ e $h(t) = %d e^{-%d t}u(t)$ com taxas distintas. Calcule a integral de convolução em $t = %d$ arredondada para 2 casas decimais.", ampX, a, ampH, b, tT)
	ex := fmt.Sprintf("Para $t \\ge 0$, a integral de convolução dá $y(t) = %d \\times %d \\times \\frac{e^{-%d t} - e^{-%d t}}{%d - %d}$. Em $t = %d$ o valor é $%s$.", ampX, ampH, a, b, b, a, tT, ans)
	return mkProblem(cid, "cconv_exp_exp", kp, q, ans, ex, meta("signal", "amplitude", "integral de convolução causal de zero a t", "(t, y(t))", "duas taxas de decaimento positivas distintas", "taxas de decaimento iguais exigem o limite de polo repetido t exp(-at)"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "T": strconv.Itoa(tT)})
}

// 6. sigctrl.lti.causality

func genCausalityKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 5)
	delay := limit(1, 5)
	span := limit(1, 10)
	tT := delay + span
	val := float64(amp) * (1.0 - math.Exp(-float64(decay*span))) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema LTI causal tem resposta ao impulso $h(t) = %d e^{-%d t}u(t)$. Sua entrada é o degrau atrasado $x(t) = u(t - %d)$. Encontre a saída em $t = %d$ arredondada para 2 casas decimais.", amp, decay, delay, tT)
	ex := fmt.Sprintf("A causalidade e a entrada atrasada mantêm o integrando zero até $\\tau = %d$ em relação ao tempo de saída. A saída é $\\frac{%d}{%d}(1 - e^{-%d \\times %d}) = %s$.", delay, amp, decay, decay, span, ans)
	return mkProblem(cid, "causal_delayed_step", kp, q, ans, ex, meta("unidades de saída", "amplitude", "a resposta ao impulso causal se anula para t < 0", "(t, y(t))", "a entrada começa em t = atraso e precede o tempo de observação", "observação antes do atraso resulta em saída zero"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "delay": strconv.Itoa(delay), "T": strconv.Itoa(tT)})
}

func genCausalityKP2(cid string, kp int) generator.Problem {
	amp := limit(2, 40)
	n0 := limit(1, 6)
	lag := limit(1, 5)
	nT := n0 + lag
	val := float64(amp) / math.Pow(2.0, float64(lag))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema LTI de tempo discreto causal tem resposta ao impulso $h[n] = %d/2^n$ para $n \\ge 0$ e zero para $n < 0$. Sua entrada é o impulso atrasado $\\delta[n - %d]$. Encontre a saída $y[%d]$.", amp, n0, nT)
	ex := fmt.Sprintf("A saída é $h[%d - %d] = %d/2^{%d} = %s$, e o índice da amostra é não negativo, então a causalidade permite essa resposta.", nT, n0, amp, lag, ans)
	return mkProblem(cid, "causal_delayed_impulse", kp, q, ans, ex, meta("unidades de saída", "amplitude", "a resposta ao impulso começa em n = 0", "(n, h[n])", "resposta ao impulso geométrica decrescente causal", "a saída antes de n0 é zero por causalidade"), map[string]string{"amp": strconv.Itoa(amp), "n0": strconv.Itoa(n0), "N": strconv.Itoa(nT)})
}

func genCausalityKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	lenH := limit(2, 8)
	nT := limit(1, 20)
	count := nT + 1
	if count > lenH {
		count = lenH
	}
	ans := amp * count
	q := fmt.Sprintf("Um sistema FIR causal de comprimento $%d$ tem $h[n] = 1$ para $0 \\le n \\le %d$ e zero caso contrário. A entrada é o degrau $x[n] = %d u[n]$. Encontre a saída $y[%d]$.", lenH, lenH-1, amp, nT)
	ex := fmt.Sprintf("A convolução causal mantém apenas entradas passadas e presentes. Em $n = %d$ há $%d$ coeficientes ativos, então $y[%d] = %d \\times %d = %d$.", nT, count, nT, amp, count, ans)
	return mkProblem(cid, "causal_sum_window", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude", "a janela causal usa apenas x[n-k] para k >= 0", "(n, y[n])", "resposta ao impulso finita de altura unitária com entrada degrau", "n grande satura em amp*lenH"), map[string]string{"amp": strconv.Itoa(amp), "L": strconv.Itoa(lenH), "N": strconv.Itoa(nT)})
}

// 7. sigctrl.lti.bibo_stability

func genBiboStabilityKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 50)
	decay := limit(1, 20)
	ans := fmt2(float64(amp) / float64(decay))
	q := fmt.Sprintf("Um sistema LTI causal tem resposta ao impulso $h(t) = %d e^{-%d t}u(t)$ com taxa de decaimento positiva. Encontre o ganho $L^1$ $\\int_{-\\infty}^{\\infty}|h(t)|\\,dt$, que limita a amplitude de saída BIBO para entradas de amplitude unitária, arredondado para 2 casas decimais.", amp, decay)
	ex := fmt.Sprintf("Como $h(t) \\ge 0$ para $t \\ge 0$, a integral do valor absoluto é $\\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{%d}{%d} = %s$.", amp, decay, amp, decay, ans)
	return mkProblem(cid, "bibo_l1_exp", kp, q, ans, ex, meta("gain", "saída/entrada", "norma L1 da resposta ao impulso causal", "(t, h(t))", "resposta ao impulso causal com decaimento exponencial", "taxa de decaimento nula faz a integral do valor absoluto divergir"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genBiboStabilityKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) / (1.0 - r))
	q := fmt.Sprintf("Um sistema LTI causal de tempo discreto tem resposta ao impulso $h[n] = %d r^n u[n]$ com $r = %s$. Encontre a soma dos valores absolutos $\\sum_{n=0}^{\\infty}|h[n]|$, o limitante do ganho BIBO, arredondado para 2 casas decimais.", amp, rStr)
	ex := fmt.Sprintf("Os termos são não negativos e geométricos, então a soma é $\\frac{%d}{1 - %s} = %s$.", amp, rStr, ans)
	return mkProblem(cid, "bibo_l1_geo", kp, q, ans, ex, meta("gain", "saída/entrada", "somabilidade absoluta da resposta ao impulso causal", "(n, h[n])", "resposta ao impulso geométrica com 0 < r < 1", "r tendendo a 1 faz o limitante do ganho divergir"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

func genBiboStabilityKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) * (1.0 + r) / (1.0 - r))
	q := fmt.Sprintf("Um sistema LTI de tempo discreto não causal tem resposta ao impulso $h[n] = %d r^{|n|}$ com $r = %s$. Encontre a soma dos valores absolutos $\\sum_{n=-\\infty}^{\\infty}|h[n]|$ arredondada para 2 casas decimais.", amp, rStr)
	ex := fmt.Sprintf("O termo $n = 0$ é $%d$ e as duas caudas contribuem cada uma com $%d \\times \\frac{%s}{1 - %s}$. O total é $%s$.", amp, amp, rStr, rStr, ans)
	return mkProblem(cid, "bibo_two_sided_geo", kp, q, ans, ex, meta("gain", "saída/entrada", "soma dos valores absolutos nas duas direções do tempo", "(n, h[n])", "resposta ao impulso geométrica bilateral com 0 < r < 1", "ambas as caudas devem decair para a soma convergir"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 8. sigctrl.lti.diff_equations

func genDiffEquationsKP1(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	drive := limit(1, 30)
	nT := limit(1, 10)
	val := float64(drive) * (1.0 - math.Pow(a, float64(nT+1))) / (1.0 - a)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma equação de diferenças de primeira ordem é $y[n] = %s\\,y[n-1] + %d x[n]$ com condição de repouso $y[-1] = 0$. Para a entrada degrau unitário $x[n] = u[n]$, encontre $y[%d]$ arredondado para 2 casas decimais.", aStr, drive, nT)
	ex := fmt.Sprintf("A resposta ao degrau acumula uma série geométrica: $y[%d] = %d \\times \\frac{1 - %s^{%d}}{1 - %s} = %s$.", nT, drive, aStr, nT+1, aStr, ans)
	return mkProblem(cid, "diffeq_first_step", kp, q, ans, ex, meta("unidades de saída", "amplitude", "condição inicial nula em n = -1", "(n, y[n])", "recorrência de primeira ordem estável com 0 < a < 1", "a = 0 colapsa para um degrau escalonado direto"), map[string]string{"a": aStr, "drive": strconv.Itoa(drive), "N": strconv.Itoa(nT)})
}

func genDiffEquationsKP2(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	initVal := limit(1, 40)
	nT := limit(1, 10)
	val := float64(initVal) * math.Pow(a, float64(nT))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma equação de diferenças homogênea é $y[n] = %s\\,y[n-1]$ com valor inicial $y[0] = %d$. Encontre $y[%d]$ arredondado para 2 casas decimais.", aStr, initVal, nT)
	ex := fmt.Sprintf("Iterando a recorrência obtém-se $y[%d] = %d \\times (%s)^{%d} = %s$.", nT, initVal, aStr, nT, ans)
	return mkProblem(cid, "diffeq_homogeneous", kp, q, ans, ex, meta("unidades de saída", "amplitude", "entrada nula e uma condição inicial", "(n, y[n])", "recorrência homogênea de primeira ordem com 0 < a < 1", "n = 0 recupera o valor inicial"), map[string]string{"a": aStr, "init": strconv.Itoa(initVal), "N": strconv.Itoa(nT)})
}

func genDiffEquationsKP3(cid string, kp int) generator.Problem {
	a := limit(1, 4)
	b := limit(-3, 5)
	ans := a*a*a + 2*a*b
	h2 := a*a + b
	q := fmt.Sprintf("Um sistema causal de segunda ordem obedece a $y[n] = %d\\,y[n-1] + (%d)y[n-2] + x[n]$ com condições de repouso $y[-1] = y[-2] = 0$. Para $x[n] = \\delta[n]$, encontre a amostra da resposta ao impulso $y[3]$.", a, b)
	ex := fmt.Sprintf("A resposta ao impulso começa com $y[0] = 1$ e $y[1] = %d$. Então $y[2] = %d$ e $y[3] = %d \\times %d + (%d) \\times %d = %d$.", a, h2, a, h2, b, a, ans)
	return mkProblem(cid, "diffeq_second_order_impulse", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude", "recorrência causal com repouso inicial nulo", "(n, y[n])", "recorrência de coeficientes constantes excitada por um impulso unitário", "forçamento nulo após n = 0 deixa a recorrência homogênea"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

// 9. sigctrl.lti.eigenfunctions

func genEigenfunctionsKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	decay := limit(1, 10)
	w := limit(1, 15)
	val := float64(amp) / math.Sqrt(float64(decay*decay+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema LTI causal tem resposta ao impulso $h(t) = %d e^{-%d t}u(t)$ e é excitado pela autofunção exponencial complexa $x(t) = e^{j %d t}$. Encontre o módulo $|H(j %d)|$ da resposta em frequência do sistema arredondado para 2 casas decimais.", amp, decay, w, w)
	ex := fmt.Sprintf("O autovalor é $H(j\\omega) = \\frac{%d}{%d + j\\omega}$, então em $\\omega = %d$ seu módulo é $\\frac{%d}{\\sqrt{%d^2 + %d^2}} = %s$.", amp, decay, w, amp, decay, w, ans)
	return mkProblem(cid, "eig_mag_first_order", kp, q, ans, ex, meta("gain", "saída/entrada", "a exponencial complexa é autofunção de todo sistema LTI estável", "(ômega, H(j ômega))", "sistema estável de primeira ordem com taxa de decaimento real", "o aumento da frequência leva o módulo a zero"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "w": strconv.Itoa(w)})
}

func genEigenfunctionsKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 10)
	level := limit(1, 20)
	val := float64(level*amp) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema LTI causal tem resposta ao impulso $h(t) = %d e^{-%d t}u(t)$. Uma entrada constante $x(t) = %d$ é autofunção em $s = 0$. Encontre a amplitude de saída em regime permanente arredondada para 2 casas decimais.", amp, decay, level)
	ex := fmt.Sprintf("Em $s = 0$ o autovalor é $H(0) = \\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{%d}{%d}$. A amplitude de saída é $%d \\times \\frac{%d}{%d} = %s$.", amp, decay, amp, decay, level, amp, decay, ans)
	return mkProblem(cid, "eig_dc_amplitude", kp, q, ans, ex, meta("unidades de saída", "amplitude", "entrada constante sonda o autovalor de frequência zero", "(t, y(t))", "sistema estável de primeira ordem com entrada de autofunção constante", "taxa de decaimento nula faz o ganho DC divergir"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "level": strconv.Itoa(level)})
}

func genEigenfunctionsKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	val := float64(amp) / math.Sqrt(1.0+r*r)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema LTI discreto causal tem resposta ao impulso $h[n] = %d r^n u[n]$ com $r = %s$. A entrada exponencial discreta $x[n] = e^{j\\Omega n}$ com $\\Omega = \\pi/2$ é uma autofunção. Encontre a magnitude da saída $|H(e^{j\\pi/2})|$ arredondada para 2 casas decimais.", amp, rStr)
	ex := fmt.Sprintf("O autovalor é $H(e^{j\\Omega}) = \\frac{%d}{1 - %s e^{-j\\Omega}}$. Em $\\Omega = \\pi/2$ sua magnitude é $\\frac{%d}{\\sqrt{1 + %s^2}} = %s$.", amp, rStr, amp, rStr, ans)
	return mkProblem(cid, "eig_discrete_mag", kp, q, ans, ex, meta("gain", "saída/entrada", "a exponencial discreta é uma autofunção de um sistema LTI estável", "(Omega, H(e^{j Omega}))", "resposta ao impulso geométrica causal com 0 < r < 1", "r tendendo a zero dá amplitude de ganho constante"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 10. sigctrl.lti.block_interconnect

func genBlockInterconnectKP1(cid string, kp int) generator.Problem {
	h1 := limit(-10, 15)
	if h1 == 0 {
		h1 = 2
	}
	h2 := limit(-10, 15)
	if h2 == 0 {
		h2 = 3
	}
	level := limit(1, 20)
	ans := level * h1 * h2
	q := fmt.Sprintf("Dois blocos LTI com ganhos $H_1 = %d$ e $H_2 = %d$ são conectados em série e excitados por uma entrada constante de amplitude %d. Encontre a amplitude de saída em regime permanente.", h1, h2, level)
	ex := fmt.Sprintf("A interconexão em série multiplica os ganhos dos blocos, então o ganho total é $%d \\times %d = %d$ e a saída é $%d \\times %d = %d$.", h1, h2, h1*h2, level, h1*h2, ans)
	return mkProblem(cid, "block_series_gain", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude", "blocos em série multiplicam as funções de transferência", "(s, H(s))", "ganhos de blocos sem memória ou em regime permanente", "um bloco com ganho unitário deixa a cadeia inalterada"), map[string]string{"H1": strconv.Itoa(h1), "H2": strconv.Itoa(h2), "level": strconv.Itoa(level)})
}

func genBlockInterconnectKP2(cid string, kp int) generator.Problem {
	h1 := limit(-15, 20)
	h2 := limit(-15, 20)
	level := limit(1, 20)
	ans := level * (h1 + h2)
	q := fmt.Sprintf("Dois blocos LTI com ganhos $H_1 = %d$ e $H_2 = %d$ são conectados em paralelo e excitados por uma entrada constante de amplitude %d. Encontre a amplitude de saída em regime permanente.", h1, h2, level)
	ex := fmt.Sprintf("A interconexão em paralelo soma os ganhos dos blocos, então $H = %d + (%d) = %d$ e a saída é $%d \\times %d = %d$.", h1, h2, h1+h2, level, h1+h2, ans)
	return mkProblem(cid, "block_parallel_gain", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude", "blocos em paralelo somam as funções de transferência", "(s, H(s))", "ganhos em regime permanente com uma entrada compartilhada", "um ramo com ganho zero não altera a saída"), map[string]string{"H1": strconv.Itoa(h1), "H2": strconv.Itoa(h2), "level": strconv.Itoa(level)})
}

func genBlockInterconnectKP3(cid string, kp int) generator.Problem {
	forward := limit(1, 40)
	feedback := limit(1, 10)
	ans := fmt2(float64(forward) / float64(1+forward*feedback))
	q := fmt.Sprintf("Um laço de realimentação negativa tem ganho DC direto $G = %d$ e ganho de realimentação $H = %d$. Encontre o ganho DC em malha fechada $G/(1 + GH)$ arredondado para 2 casas decimais.", forward, feedback)
	ex := fmt.Sprintf("Substituindo, obtém-se $\\frac{%d}{1 + %d \\times %d} = \\frac{%d}{%d} = %s$.", forward, forward, feedback, forward, 1+forward*feedback, ans)
	return mkProblem(cid, "block_feedback_dc", kp, q, ans, ex, meta("gain", "saída/entrada", "a realimentação negativa subtrai o sinal retornado", "(s, T(s))", "junção somadora estável de ganho unitário com ganhos positivos", "ganho direto grande se aproxima de 1/H"), map[string]string{"G": strconv.Itoa(forward), "H": strconv.Itoa(feedback)})
}
