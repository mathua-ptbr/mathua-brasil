package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 31. sigctrl.cc.feedback_sensitivity

func genFeedbackSensitivityKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 80)
	fb := limit(1, 10)
	ans := fmt2(float64(gain) / float64(1+gain*fb))
	q := fmt.Sprintf("Um loop de realimentação negativa tem ganho DC direto $G = %d$ e ganho de realimentação $H = %d$. Encontre o ganho DC de malha fechada $T = G/(1 + GH)$ arredondado para 2 casas decimais.", gain, fb)
	ex := fmt.Sprintf("Substituindo, obtém-se $T = \\frac{%d}{1 + %d \\times %d} = \\frac{%d}{%d} = %s$.", gain, gain, fb, gain, 1+gain*fb, ans)
	return mkProblem(cid, "fb_closed_gain", kp, q, ans, ex, meta("gain", "saída/entrada", "a realimentação negativa subtrai o sinal de retorno", "(s, T(s))", "loop estável com ganhos constantes positivos", "ganho de malha grande faz T tender a 1/H"), map[string]string{"G": strconv.Itoa(gain), "H": strconv.Itoa(fb)})
}

func genFeedbackSensitivityKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 25)
	fb := limit(1, 4)
	ans := fmt2(1.0 / float64(1+gain*fb))
	q := fmt.Sprintf("Um loop de realimentação negativa unitária tem ganho DC direto $G = %d$ e ganho de realimentação $H = %d$. Encontre a sensibilidade $S = 1/(1 + GH)$ arredondada para 2 casas decimais.", gain, fb)
	ex := fmt.Sprintf("O ganho de malha é $GH = %d \\times %d = %d$, então $S = \\frac{1}{1 + %d} = %s$.", gain, fb, gain*fb, gain*fb, ans)
	return mkProblem(cid, "fb_sensitivity_dc", kp, q, ans, ex, meta("sensitivity", "dimensionless", "a sensibilidade é o recíproco de um mais o ganho de malha", "(s, S(s))", "realimentação unitária estável com ganhos positivos", "ganho de malha grande leva a sensibilidade a zero"), map[string]string{"G": strconv.Itoa(gain), "H": strconv.Itoa(fb)})
}

func genFeedbackSensitivityKP3(cid string, kp int) generator.Problem {
	plant := limit(1, 40)
	ctrl := limit(1, 20)
	dist := limit(1, 20)
	val := float64(plant*dist) / float64(1+plant*ctrl)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma planta com ganho DC $P = %d$ é controlada por um controlador com ganho DC $C = %d$ em realimentação negativa unitária. Uma perturbação constante de amplitude %d entra na entrada da planta. Encontre a contribuição estacionária da perturbação na saída arredondada para 2 casas decimais.", plant, ctrl, dist)
	ex := fmt.Sprintf("A função de transferência da perturbação para a saída é $\\frac{P}{1 + PC}$, então a saída estacionária é $\\frac{%d \\times %d}{1 + %d \\times %d} = %s$.", plant, dist, plant, ctrl, ans)
	return mkProblem(cid, "fb_disturbance_gain", kp, q, ans, ex, meta("unidades de saída", "amplitude de saída", "perturbação na entrada da planta é atenuada por um mais o ganho de malha", "(s, Y(s))", "loop linear estável com perturbação constante e ganhos positivos", "aumentar o ganho do controlador reduz a passagem da perturbação"), map[string]string{"P": strconv.Itoa(plant), "C": strconv.Itoa(ctrl), "D": strconv.Itoa(dist)})
}

// 32. sigctrl.cc.steady_state_error

func genSteadyStateErrorKP1(cid string, kp int) generator.Problem {
	kv := limit(1, 100)
	step := limit(1, 12)
	ans := fmt2(float64(step) / float64(1+kv))
	q := fmt.Sprintf("Uma planta tipo 0 com realimentação unitária tem $G(s) = \\frac{%d}{s + 1}$ e é excitada por uma entrada degrau de altura %d. Encontre o erro de rastreamento em regime permanente arredondado para 2 casas decimais.", kv, step)
	ex := fmt.Sprintf("Para uma planta tipo 0, a constante de erro de posição é $K_p = \\lim_{s\\to0}G(s) = %d$. O erro ao degrau é $e_{ss} = \\frac{%d}{1 + K_p} = %s$.", kv, step, ans)
	return mkProblem(cid, "sse_type0_step", kp, q, ans, ex, meta("unidades de saída", "amplitude do erro", "o erro com realimentação unitária é a referência menos a saída", "(s, E(s))", "planta tipo 0 estável com ganho DC proporcional", "ganho DC infinito leva o erro ao degrau tipo 0 a zero"), map[string]string{"K": strconv.Itoa(kv), "step": strconv.Itoa(step)})
}

func genSteadyStateErrorKP2(cid string, kp int) generator.Problem {
	kv := limit(2, 100)
	slope := limit(1, 12)
	ans := fmt2(float64(slope) / float64(kv))
	q := fmt.Sprintf("Uma planta tipo 1 com realimentação unitária tem $G(s) = \\frac{%d}{s(s + 1)}$ e é excitada por uma entrada rampa $r(t) = %d t$. Encontre o erro de rastreamento em regime permanente arredondado para 2 casas decimais.", kv, slope)
	ex := fmt.Sprintf("A constante de erro de velocidade é $K_v = \\lim_{s\\to0}sG(s) = %d$. Uma rampa de inclinação %d produz $e_{ss} = \\frac{%d}{K_v} = %s$.", kv, slope, slope, ans)
	return mkProblem(cid, "sse_type1_ramp", kp, q, ans, ex, meta("unidades de saída", "amplitude do erro", "o erro de rampa com realimentação unitária é a inclinação dividida pela constante de velocidade", "(s, E(s))", "planta tipo 1 estável rastreando uma rampa de inclinação finita", "adicionar um segundo integrador dá erro de rampa zero"), map[string]string{"K": strconv.Itoa(kv), "R": strconv.Itoa(slope)})
}

func genSteadyStateErrorKP3(cid string, kp int) generator.Problem {
	ka := limit(2, 100)
	scale := limit(1, 10)
	ans := fmt2(float64(scale) / float64(ka))
	q := fmt.Sprintf("Uma planta tipo 2 com realimentação unitária tem $G(s) = \\frac{%d}{s^2(s + 1)}$ e é excitada pela entrada parabólica $r(t) = %d t^2/2$. Encontre o erro de rastreamento em regime permanente arredondado para 2 casas decimais.", ka, scale)
	ex := fmt.Sprintf("A constante de erro de aceleração é $K_a = \\lim_{s\\to0}s^2G(s) = %d$. O erro parabólico é $e_{ss} = \\frac{%d}{K_a} = %s$.", ka, scale, ans)
	return mkProblem(cid, "sse_type2_parabola", kp, q, ans, ex, meta("unidades de saída", "amplitude do erro", "o erro parabólico com realimentação unitária é a escala dividida pela constante de aceleração", "(s, E(s))", "planta tipo 2 estável rastreando uma entrada quadrática", "adicionar um terceiro integrador remove o erro parabólico"), map[string]string{"K": strconv.Itoa(ka), "C": strconv.Itoa(scale)})
}

// 33. sigctrl.cc.routh_hurwitz

func genRouthHurwitzKP1(cid string, kp int) generator.Problem {
	a2 := limit(1, 20)
	a1 := limit(1, 20)
	ans := a2 * a1
	q := fmt.Sprintf("Um polinômio característico de malha fechada é $s^3 + %d s^2 + %d s + K$. Encontre o ganho crítico $K$ no qual a primeira coluna de Routh se anula e o par de raízes atinge o eixo imaginário.", a2, a1)
	ex := fmt.Sprintf("O arranjo de Routh tem entradas na primeira coluna $1$, $%d$ e $\\frac{%d \\times %d - K}{%d}$. Igualando a terceira entrada a zero, obtém-se $K = %d \\times %d = %d$.", a2, a2, a1, a2, a2, a1, ans)
	return mkProblem(cid, "routh_third_critical_k", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "a estabilidade exige que toda entrada da primeira coluna tenha o mesmo sinal", "(s, polinômio característico)", "cúbico mônico com coeficientes quadrático e linear positivos", "um K menor mantém todas as raízes no semiplano esquerdo quando os coeficientes fixos são positivos"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1)})
}

func genRouthHurwitzKP2(cid string, kp int) generator.Problem {
	a2 := limit(2, 15)
	a1 := limit(1, 20)
	a0 := limit(1, 40)
	val := float64(a2*a1-a0) / float64(a2)
	ans := fmt2(val)
	q := fmt.Sprintf("Um polinômio de terceiro grau é $s^3 + %d s^2 + %d s + %d$. Encontre a entrada da primeira coluna $b_1 = (a_2 a_1 - a_0)/a_2$ de sua linha de Routh correspondente a $s^1$, arredondada para 2 casas decimais.", a2, a1, a0)
	ex := fmt.Sprintf("Substituindo os coeficientes, obtém-se $b_1 = \\frac{%d \\times %d - %d}{%d} = \\frac{%d}{%d} = %s$.", a2, a1, a0, a2, a2*a1-a0, a2, ans)
	return mkProblem(cid, "routh_first_column_entry", kp, q, ans, ex, meta("coefficient", "coeficiente do polinômio", "o arranjo de Routh pressupõe coeficiente líder positivo", "(s, polinômio)", "cúbico mônico com coeficiente líder positivo", "b1 nulo indica estabilidade marginal com raízes no eixo imaginário"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1), "a0": strconv.Itoa(a0)})
}

func genRouthHurwitzKP3(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := limit(1, 10)
	ans := a * b * (a + b)
	q := fmt.Sprintf("Um sistema em malha fechada com realimentação unitária tem planta $G(s) = \\frac{K}{s(s + %d)(s + %d)}$. Encontre o ganho máximo $K_{\\max}$ para a estabilidade em malha fechada.", a, b)
	ex := fmt.Sprintf("O polinômio característico é $s^3 + %d s^2 + %d s + K$. A condição de Routh exige $K < (%d)(%d)(%d + %d) = %d$.", a+b, a*b, a, b, a, b, ans)
	return mkProblem(cid, "routh_gain_margin", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "K positivo e coeficientes positivos tornam a desigualdade de Routh exata", "(s, polinômio característico)", "malha com dois polos estáveis da planta e um integrador", "aumentar qualquer uma das constantes de tempo dos polos aumenta a margem de estabilidade"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

// 34. sigctrl.cc.root_locus

func genRootLocusKP1(cid string, kp int) generator.Problem {
	p := limit(1, 15)
	q := limit(1, 15)
	z := limit(1, 15)
	val := float64(z-p-q) / 2.0
	ans := fmt2(val)
	qstr := fmt.Sprintf("Um lugar das raízes tem polos de malha aberta em $s = 0$, $s = -%d$ e $s = -%d$, com um zero de malha aberta em $s = -%d$. Encontre o centróide das assíntotas arredondado para 2 casas decimais.", p, q, z)
	ex := fmt.Sprintf("Com $n = 3$ polos e $m = 1$ zero, o centróide é $\\sigma_a = \\frac{\\sum p_i - \\sum z_i}{n - m} = \\frac{0 - %d - %d + %d}{2} = %s$.", p, q, z, ans)
	return mkProblem(cid, "rl_centroid", kp, qstr, ans, ex, meta("1/s", "rate", "o centróide usa as posições dos polos menos as posições dos zeros, dividido por n menos m", "(s, lugar das raízes)", "três polos reais e um zero real", "posicionar o zero bem à esquerda desloca o centróide para a esquerda"), map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(q), "z": strconv.Itoa(z)})
}

func genRootLocusKP2(cid string, kp int) generator.Problem {
	n := limit(2, 7)
	m := limit(0, n-1)
	branches := n - m
	k := limit(0, branches-1)
	val := float64(2*k+1) * 180.0 / float64(branches)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma função de transferência de malha aberta tem %d polos e %d zeros. Encontre o ângulo em graus do ramo de assíntota do lugar das raízes de índice %d, em que o ramo zero corresponde a $k = 0$ e o ângulo é $(2k+1)180^\\circ/(n-m)$, arredondado para 2 casas decimais.", n, m, k)
	ex := fmt.Sprintf("Há $n - m = %d$ assíntotas. Para $k = %d$, o ângulo é $\\frac{(2 \\times %d + 1)180^\\circ}{%d} = %s^\\circ$.", branches, k, k, branches, ans)
	return mkProblem(cid, "rl_asymptote_angle", kp, q, ans, ex, meta("deg", "angle", "as assíntotas são espaçadas uniformemente ao redor do centróide", "(s, lugar das raízes)", "n polos e m zeros com n > m", "mais ramos reduzem o espaçamento angular entre assíntotas adjacentes"), map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m), "k": strconv.Itoa(k)})
}

func genRootLocusKP3(cid string, kp int) generator.Problem {
	p := limit(1, 10)
	q := p + limit(1, 10)
	r := q + limit(1, 10)
	ans := (r - p) * (r - q)
	qstr := fmt.Sprintf("Um lugar das raízes tem função de transferência de malha aberta $L(s) = \\frac{K}{(s + %d)(s + %d)}$ com um ponto de teste $s = -%d$ no eixo real entre os polos. Usando a condição de magnitude, encontre o ganho $K$ nesse ponto.", p, q, r)
	ex := fmt.Sprintf("A condição de magnitude exige $K = |s + %d||s + %d|$ em $s = -%d$, logo $K = (%d - %d)(%d - %d) = %d$.", p, q, r, r, p, r, q, ans)
	return mkProblem(cid, "rl_real_axis_gain", kp, qstr, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "a condição de magnitude é |L(s)| = 1 ao longo do lugar", "(s, lugar das raízes)", "dois polos reais no semiplano esquerdo e ponto de teste real", "um ponto de teste em um polo faz o ganho necessário se anular"), map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

// 35. sigctrl.cc.bode_plots

func genBodePlotsKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 50)
	ratio10 := limit(1, 20)
	ratio := float64(ratio10) / 10.0
	ratioStr := fmtClean(ratio)
	val := 20.0 * math.Log10(float64(gain)/math.Sqrt(1.0+ratio*ratio))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema passa-baixas de primeira ordem é $H(s) = \\frac{%d}{1 + s/\\omega_c}$. Encontre a magnitude exata em dB em $\\omega = %s\\omega_c$, arredondada para 2 casas decimais.", gain, ratioStr)
	ex := fmt.Sprintf("Na frequência indicada, a magnitude é $\\frac{%d}{\\sqrt{1 + %s^2}}$, então $20\\log_{10}$ desse valor é $%s$ dB.", gain, ratioStr, ans)
	return mkProblem(cid, "bode_first_order_db", kp, q, ans, ex, meta("dB", "decibels", "20 log10 da magnitude linear", "(omega, |H(j omega)|)", "filtro passa-baixas de primeira ordem de fase mínima em sua transição da banda de passagem para a banda de rejeição", "na frequência de canto a resposta exata fica 3 dB abaixo do valor de CC"), map[string]string{"K": strconv.Itoa(gain), "ratio": ratioStr})
}

func genBodePlotsKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 50)
	ratio := limit(2, 20)
	val := 20.0 * math.Log10(float64(gain)/float64(ratio))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema passa-baixas de primeira ordem tem ganho de CC %d e frequência de canto $\\omega_c$. Usando a assíntota de magnitude para altas frequências $|H| \\approx K\\omega_c/\\omega$, encontre a magnitude assintótica em dB em $\\omega = %d\\omega_c$ arredondada para 2 casas decimais.", gain, ratio)
	ex := fmt.Sprintf("A assíntota de altas frequências dá $|H| \\approx \\frac{%d}{%d} = %s$, então em dB o valor é $20\\log_{10}(%s) = %s$ dB.", gain, ratio, fmtClean(float64(gain)/float64(ratio)), fmtClean(float64(gain)/float64(ratio)), ans)
	return mkProblem(cid, "bode_asymptote_db", kp, q, ans, ex, meta("dB", "decibels", "assíntota de Bode em linha reta além da frequência de canto", "(omega, |H(j omega)|)", "frequência pelo menos uma oitava acima do canto", "no canto a assíntota cruza a resposta real"), map[string]string{"K": strconv.Itoa(gain), "ratio": strconv.Itoa(ratio)})
}

func genBodePlotsKP3(cid string, kp int) generator.Problem {
	fc := limit(1, 50)
	f := limit(1, 200)
	val := -math.Atan(float64(f)/float64(fc)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema passa-baixas de primeira ordem tem frequência de canto %d Hz. Encontre a defasagem em graus em %d Hz arredondada para 2 casas decimais.", fc, f)
	ex := fmt.Sprintf("Para $H(s) = K/(1 + s/\\omega_c)$ a fase é $-\\arctan(f/f_c) = -\\arctan(%d/%d)$. Convertendo para graus obtém-se $%s^\\circ$.", f, fc, ans)
	return mkProblem(cid, "bode_phase_deg", kp, q, ans, ex, meta("deg", "angle", "a fase é negativa para um atraso de passa-baixas causal", "(f, fase)", "filtro passa-baixas de primeira ordem de fase mínima", "na frequência de canto a fase é igual a -45 graus"), map[string]string{"fc": strconv.Itoa(fc), "f": strconv.Itoa(f)})
}

// 36. sigctrl.cc.nyquist_stability

func genNyquistStabilityKP1(cid string, kp int) generator.Problem {
	p := limit(0, 20)
	z := limit(0, 15)
	ans := z - p
	q := fmt.Sprintf("Uma análise de Nyquist usa $Z = P + N$, onde $P$ é o número de polos de malha aberta no semiplano direito, $Z$ é o número de polos de malha fechada no semiplano direito e $N$ é o número de envolvimentos no sentido horário de $-1$. Para $P = %d$ e $Z = %d$ desejado, encontre o número necessário de envolvimentos no sentido horário $N$.", p, z)
	ex := fmt.Sprintf("Reorganizando $Z = P + N$ obtém-se $N = Z - P = %d - %d = %d$.", z, p, ans)
	return mkProblem(cid, "nyq_encirclements_needed", kp, q, strconv.Itoa(ans), ex, meta("encirclements", "count", "N positivo conta envolvimentos no sentido horário de -1", "(s, L(s))", "o contorno fechado envolve o semiplano direito", "uma planta de malha aberta estável precisa de zero envolvimentos para a estabilidade de malha fechada"), map[string]string{"P": strconv.Itoa(p), "Z": strconv.Itoa(z)})
}

func genNyquistStabilityKP2(cid string, kp int) generator.Problem {
	p := limit(0, 20)
	n := limit(-p, 5)
	z := p + n
	q := fmt.Sprintf("Um sistema de malha aberta tem $P = %d$ polos no semiplano direito. Seu diagrama de Nyquist de $L(s)$ envolve $-1$ com contagem no sentido horário $N = %d$. Usando $Z = P + N$, encontre o número de polos de malha fechada no semiplano direito $Z$.", p, n)
	ex := fmt.Sprintf("Substituindo no critério de Nyquist obtém-se $Z = %d + (%d) = %d$.", p, n, z)
	return mkProblem(cid, "nyq_result_poles", kp, q, strconv.Itoa(z), ex, meta("poles", "count", "envolvimentos no sentido horário são positivos na convenção adotada", "(s, L(s))", "o contorno de Nyquist mapeia o eixo imaginário e um semicírculo grande no semiplano direito", "nenhum envolvimento deixa a contagem de polos de malha fechada no semiplano direito igual à de malha aberta"), map[string]string{"P": strconv.Itoa(p), "N": strconv.Itoa(n)})
}

func genNyquistStabilityKP3(cid string, kp int) generator.Problem {
	p := limit(1, 250)
	ans := p
	q := fmt.Sprintf("Uma função de transferência de malha aberta $L(s) = \\frac{K}{s - %d}$ tem um polo no semiplano direito. Com realimentação unitária negativa, encontre o ganho crítico $K$ no qual o polo de malha fechada cruza o eixo imaginário.", p)
	ex := fmt.Sprintf("O polinômio característico de malha fechada é $s - %d + K = 0$, cuja raiz é $s = %d - K$. A raiz cruza zero em $K = %d$.", p, p, ans)
	return mkProblem(cid, "nyq_unstable_pole_threshold", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "a realimentação negativa estabiliza apenas quando o ganho de malha excede a magnitude do polo no semiplano direito", "(s, L(s))", "um polo instável de malha aberta com ganho constante", "ganho abaixo do limiar deixa um polo de malha fechada no semiplano direito"), map[string]string{"p": strconv.Itoa(p)})
}

// 37. sigctrl.cc.gain_phase_margins

func genGainPhaseMarginsKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	wc := limit(1, 20)
	val := 90.0 - math.Atan(float64(wc)/float64(a))*180.0/math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("Uma função de transferência de malha $L(s) = \\frac{K}{s(s + %d)}$ é ajustada de modo que sua frequência de cruzamento de ganho seja $%d$ rad/s. Encontre a margem de fase em graus arredondada para 2 casas decimais.", a, wc)
	ex := fmt.Sprintf("No cruzamento a fase é $-90^\\circ - \\arctan(%d/%d)$. A margem de fase é $180^\\circ$ mais essa fase, resultando em $90^\\circ - \\arctan(%d/%d) = %s^\\circ$.", wc, a, wc, a, ans)
	return mkProblem(cid, "gm_pm_phase_margin", kp, q, ans, ex, meta("deg", "angle", "a margem de fase é 180 graus mais a fase de malha no cruzamento de ganho", "(omega, L(j omega))", "malha com um integrador e um polo real estável", "aumento da frequência de cruzamento reduz a margem de fase"), map[string]string{"a": strconv.Itoa(a), "wc": strconv.Itoa(wc)})
}

func genGainPhaseMarginsKP2(cid string, kp int) generator.Problem {
	magPct := limit(5, 95)
	wpc := limit(1, 50)
	val := -20.0 * math.Log10(float64(magPct)/100.0)
	ans := fmt2(val)
	q := fmt.Sprintf("Em sua frequência de cruzamento de fase de %d rad/s, uma malha tem magnitude de %d por cento da unidade. Encontre a margem de ganho em dB arredondada para 2 casas decimais.", wpc, magPct)
	ex := fmt.Sprintf("A magnitude linear no cruzamento de fase é %s. A margem de ganho é $-20\\log_{10}(%s) = %s$ dB.", fmtClean(float64(magPct)/100.0), fmtClean(float64(magPct)/100.0), ans)
	return mkProblem(cid, "gm_pm_gain_margin_db", kp, q, ans, ex, meta("dB", "decibels", "margem de ganho positiva significa que a magnitude está abaixo de um no cruzamento de fase", "(omega, L(j omega))", "malha de fase mínima cruzando o eixo real negativo uma vez", "magnitude igual à unidade no cruzamento de fase dá margem de zero dB"), map[string]string{"mag_pct": strconv.Itoa(magPct), "wpc": strconv.Itoa(wpc)})
}

func genGainPhaseMarginsKP3(cid string, kp int) generator.Problem {
	pm := limit(10, 70)
	wc := limit(1, 20)
	val := (float64(pm) * math.Pi / 180.0) / float64(wc)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma malha tem margem de fase de %d graus na frequência de cruzamento de ganho de %d rad/s. Supondo que um atraso de tempo puro seja o único atraso adicional, encontre a margem de atraso em segundos arredondada para 2 casas decimais.", pm, wc)
	ex := fmt.Sprintf("Converter a margem de fase para radianos dá %s rad. O atraso de fase adicional máximo é $\\tau\\omega_c$, então $\\tau_{\\max} = \\frac{%s}{%d} = %s$ s.", fmtClean(float64(pm)*math.Pi/180.0), fmtClean(float64(pm)*math.Pi/180.0), wc, ans)
	return mkProblem(cid, "gm_pm_delay_margin", kp, q, ans, ex, meta("s", "time", "o atraso adiciona defasagem proporcional à frequência", "(ômega, fase)", "margem de fase interpretada como um atraso de fase adicional admissível", "uma frequência de cruzamento maior faz a mesma margem de fase tolerar menos atraso"), map[string]string{"PM": strconv.Itoa(pm), "wc": strconv.Itoa(wc)})
}

// 38. sigctrl.cc.lead_lag

func genLeadLagKP1(cid string, kp int) generator.Problem {
	zero := limit(1, 30)
	pole := zero + limit(1, 60)
	val := math.Asin(float64(pole-zero)/float64(pole+zero)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("Um compensador de avanço tem função de transferência $C(s) = \\frac{s + %d}{s + %d}$ com polo mais à esquerda que o zero. Encontre seu avanço de fase máximo em graus arredondado para 2 casas decimais.", zero, pole)
	ex := fmt.Sprintf("O avanço de fase máximo satisfaz $\\sin\\phi_{\\max} = \\frac{p - z}{p + z} = \\frac{%d - %d}{%d + %d}$. Assim, $\\phi_{\\max} = %s^\\circ$.", pole, zero, pole, zero, ans)
	return mkProblem(cid, "lead_max_phase_deg", kp, q, ans, ex, meta("deg", "angle", "o compensador de avanço coloca seu zero à direita de seu polo", "(ômega, C(j ômega))", "rede de avanço real com zero e polo positivos", "zero e polo amplamente separados se aproximam de 90 graus de avanço"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

func genLeadLagKP2(cid string, kp int) generator.Problem {
	zero := limit(1, 50)
	pole := zero + limit(1, 80)
	val := math.Sqrt(float64(zero * pole))
	ans := fmt2(val)
	q := fmt.Sprintf("Um compensador de avanço tem função de transferência $C(s) = \\frac{s + %d}{s + %d}$. Encontre a frequência angular em rad/s na qual seu avanço de fase é máximo, arredondada para 2 casas decimais.", zero, pole)
	ex := fmt.Sprintf("O avanço de fase máximo ocorre na média geométrica do zero e do polo: $\\omega_m = \\sqrt{%d \\times %d} = %s$ rad/s.", zero, pole, ans)
	return mkProblem(cid, "lead_center_freq", kp, q, ans, ex, meta("rad/s", "frequency", "a frequência da média geométrica centraliza o pico de avanço", "(ômega, C(j ômega))", "rede de avanço real com zero e polo no eixo real negativo", "mover ambas as singularidades para mais alto desloca a frequência de pico para cima"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

func genLeadLagKP3(cid string, kp int) generator.Problem {
	zero := limit(2, 80)
	pole := limit(1, zero-1)
	val := 20.0 * math.Log10(float64(zero)/float64(pole))
	ans := fmt2(val)
	q := fmt.Sprintf("Um compensador de atraso tem função de transferência $C(s) = \\frac{s + %d}{s + %d}$ com polo mais próximo da origem que seu zero. Encontre seu ganho de baixa frequência em dB arredondado para 2 casas decimais.", zero, pole)
	ex := fmt.Sprintf("Em CC o ganho do compensador é $C(0) = \\frac{%d}{%d}$. Em decibéis isso é $20\\log_{10}(%d/%d) = %s$ dB.", zero, pole, zero, pole, ans)
	return mkProblem(cid, "lag_dc_gain_db", kp, q, ans, ex, meta("dB", "decibels", "o compensador de atraso atenua altas frequências em relação às baixas frequências", "(ômega, C(j ômega))", "rede de atraso real com zero e polo no eixo real negativo", "quando o zero se aproxima do polo o ganho retorna para zero dB"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

// 39. sigctrl.cc.pid_control

func genPIDKP1(cid string, kp int) generator.Problem {
	kpGain := limit(1, 20)
	ki := limit(1, 20)
	kd := limit(1, 10)
	w := limit(1, 10)
	imag := float64(w*kd) - float64(ki)/float64(w)
	val := math.Sqrt(float64(kpGain*kpGain) + imag*imag)
	ans := fmt2(val)
	q := fmt.Sprintf("Um controlador PID tem $C(s) = %d + \\frac{%d}{s} + %d s$. Encontre sua magnitude $|C(j\\omega)|$ em $\\omega = %d$ rad/s arredondada para 2 casas decimais.", kpGain, ki, kd, w)
	ex := fmt.Sprintf("Em $s = j%d$ o controlador é $%d + j(%d \\times %d - %d/%d)$. Sua magnitude é $\\sqrt{%d^2 + (%s)^2} = %s$.", w, kpGain, kd, w, ki, w, kpGain, fmtClean(imag), ans)
	return mkProblem(cid, "pid_parallel_mag", kp, q, ans, ex, meta("gain", "dimensionless", "o PID paralelo soma os termos proporcional, integral e derivativo", "(ômega, C(j ômega))", "controlador PID ideal avaliado longe da frequência zero", "na frequência em que os termos integral e derivativo se cancelam, resta apenas o ganho proporcional"), map[string]string{"Kp": strconv.Itoa(kpGain), "Ki": strconv.Itoa(ki), "Kd": strconv.Itoa(kd), "w": strconv.Itoa(w)})
}

func genPIDKP2(cid string, kp int) generator.Problem {
	tau := limit(1, 20)
	kpGain := limit(1, 20)
	val := float64(tau) / float64(1+kpGain)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma planta de primeira ordem $G(s) = \\frac{1}{%d s + 1}$ é controlada por um controlador proporcional com ganho %d em realimentação negativa unitária. Encontre a constante de tempo de malha fechada em segundos, arredondada para 2 casas decimais.", tau, kpGain)
	ex := fmt.Sprintf("A função de transferência de malha fechada é $\\frac{%d}{%d s + 1 + %d}$, então a constante de tempo de malha fechada é $\\frac{%d}{1 + %d} = %s$ s.", kpGain, tau, kpGain, tau, kpGain, ans)
	return mkProblem(cid, "pid_closed_loop_tau", kp, q, ans, ex, meta("s", "time", "a realimentação negativa unitária divide a constante de tempo por um mais o ganho", "(t, y(t))", "planta linear de primeira ordem com controle proporcional", "um ganho proporcional maior torna a resposta de malha fechada mais rápida"), map[string]string{"tau": strconv.Itoa(tau), "Kp": strconv.Itoa(kpGain)})
}

func genPIDKP3(cid string, kp int) generator.Problem {
	kpGain := limit(1, 20)
	ki := limit(1, 40)
	val := float64(ki) / float64(kpGain)
	ans := fmt2(val)
	q := fmt.Sprintf("Um controlador PI tem $C(s) = %d + \\frac{%d}{s}$. Encontre a frequência angular em rad/s na qual os termos integral e proporcional têm mesma magnitude, arredondada para 2 casas decimais.", kpGain, ki)
	ex := fmt.Sprintf("Magnitudes iguais exigem $\\frac{%d}{\\omega} = %d$, então a frequência de quebra é $\\omega = \\frac{%d}{%d} = %s$ rad/s.", ki, kpGain, ki, kpGain, ans)
	return mkProblem(cid, "pid_break_freq", kp, q, ans, ex, meta("rad/s", "frequency", "o termo integral domina abaixo da frequência de quebra", "(ômega, C(j ômega))", "controlador PI ideal com ganhos positivos", "aumentar o ganho integral desloca a frequência de quebra para cima"), map[string]string{"Kp": strconv.Itoa(kpGain), "Ki": strconv.Itoa(ki)})
}

// 40. sigctrl.cc.delay_nonmin

func genDelayNonminKP1(cid string, kp int) generator.Problem {
	f := limit(1, 100)
	delayMs := limit(1, 100)
	val := -360.0 * float64(f) * float64(delayMs) / 1000.0
	ans := fmt2(val)
	q := fmt.Sprintf("Um atraso puro de %d ms atua sobre um sinal senoidal na frequência de %d Hz. Encontre a defasagem em graus nessa frequência, arredondada para 2 casas decimais.", delayMs, f)
	ex := fmt.Sprintf("Um atraso $T_d$ adiciona fase $-360^\\circ f T_d$. Com $T_d = %d/1000$ s e $f = %d$ Hz, isso dá $%s^\\circ$.", delayMs, f, ans)
	return mkProblem(cid, "delay_phase_deg", kp, q, ans, ex, meta("deg", "angle", "a fase do atraso é negativa e cresce linearmente com a frequência", "(f, fase)", "atraso puro ideal $e^{-sT_d}$", "atraso nulo dá defasagem nula"), map[string]string{"f": strconv.Itoa(f), "Td_ms": strconv.Itoa(delayMs)})
}

func genDelayNonminKP2(cid string, kp int) generator.Problem {
	pm0 := limit(20, 80)
	f := limit(1, 100)
	delayMs := limit(1, 50)
	extra := 360.0 * float64(f) * float64(delayMs) / 1000.0
	val := float64(pm0) - extra
	ans := fmt2(val)
	q := fmt.Sprintf("Uma malha sem atraso tem margem de fase de %d graus em sua frequência de cruzamento de ganho de %d Hz. Um atraso computacional de %d ms é inserido. Encontre a margem de fase restante em graus, arredondada para 2 casas decimais.", pm0, f, delayMs)
	ex := fmt.Sprintf("O atraso adiciona $360^\\circ f T_d = 360^\\circ \\times %d \\times %d/1000 = %s$ graus de atraso. A margem restante é $%d - %s = %s$ graus.", f, delayMs, fmtClean(extra), pm0, fmtClean(extra), ans)
	return mkProblem(cid, "delay_pm_loss", kp, q, ans, ex, meta("deg", "angle", "o atraso subtrai fase da margem sem atraso", "(f, fase)", "atraso pequeno o suficiente para avaliar a fase no cruzamento sem atraso", "uma margem restante negativa significa que a malha com atraso é instável"), map[string]string{"PM0": strconv.Itoa(pm0), "f": strconv.Itoa(f), "Td_ms": strconv.Itoa(delayMs)})
}

func genDelayNonminKP3(cid string, kp int) generator.Problem {
	zero := limit(1, 20)
	w := limit(1, 30)
	val := -math.Atan(float64(w)/float64(zero)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("Um zero no semiplano direito contribui com o fator $1 - s/%d$. Encontre sua fase em graus na frequência angular $\\omega = %d$ rad/s, arredondada para 2 casas decimais.", zero, w)
	ex := fmt.Sprintf("Em $s = j%d$ o fator é igual a $1 - j\\frac{%d}{%d}$, cuja fase é $-\\arctan(%d/%d) = %s^\\circ$.", w, w, zero, w, zero, ans)
	return mkProblem(cid, "rph_zero_phase_deg", kp, q, ans, ex, meta("deg", "angle", "um zero no semiplano direito contribui com atraso em vez de avanço", "(ômega, fase)", "magnitude de fase mínima com um fator de zero no semiplano direito", "baixa frequência torna o atraso de fase pequeno, enquanto alta frequência se aproxima de -90 graus"), map[string]string{"z": strconv.Itoa(zero), "w": strconv.Itoa(w)})
}
