package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 21. sigctrl.sf.nyquist_shannon

func genNyquistKP1(cid string, kp int) generator.Problem {
	fmax := limit(1, 500)
	ans := 2 * fmax
	q := fmt.Sprintf("Um sinal de valor real é limitado em banda a uma frequência máxima de %d kHz. Encontre a taxa de amostragem mínima em kHz necessária para reconstrução exata segundo o teorema de Nyquist-Shannon.", fmax)
	ex := fmt.Sprintf("A taxa de Nyquist é o dobro da frequência mais alta: $f_s = 2 \\times %d = %d$ kHz.", fmax, ans)
	return mkProblem(cid, "nyquist_min_rate", kp, q, strconv.Itoa(ans), ex, meta("kHz", "frequency", "sinal de banda base real com espectro bilateral", "(f, X(f))", "sinal estritamente limitado em banda amostrado acima da taxa de Nyquist", "um sinal exatamente na metade da taxa de amostragem exige que a condição de amostragem seja enunciada com cuidado"), map[string]string{"fmax": strconv.Itoa(fmax)})
}

func genNyquistKP2(cid string, kp int) generator.Problem {
	fmax := limit(1, 100)
	tms := limit(1, 50)
	ans := 2 * fmax * tms
	q := fmt.Sprintf("Um sinal limitado em banda tem frequência mais alta %d kHz e é amostrado em sua taxa de Nyquist mínima por uma duração de %d ms. Encontre o número de amostras coletadas.", fmax, tms)
	ex := fmt.Sprintf("A taxa mínima é $2 \\times %d = %d$ mil amostras por segundo. Em %d ms a contagem é $%d \\times %d = %d$ amostras.", fmax, 2*fmax, tms, 2*fmax, tms, ans)
	return mkProblem(cid, "nyquist_samples_count", kp, q, strconv.Itoa(ans), ex, meta("samples", "count", "amostragem exatamente no dobro da borda de banda", "(n, tempo)", "intervalo de observação finito na taxa de Nyquist", "dobrar a duração dobra a contagem de amostras"), map[string]string{"fmax": strconv.Itoa(fmax), "T_ms": strconv.Itoa(tms)})
}

func genNyquistKP3(cid string, kp int) generator.Problem {
	fmax := limit(1, 100)
	fs := 2*fmax + limit(1, 3*fmax)
	val := float64(fs) / float64(2*fmax)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sinal com frequência máxima de %d kHz é amostrado a %d kHz. Encontre a taxa de sobreamostragem $f_s / (2 f_{\\max})$ arredondada para 2 casas decimais.", fmax, fs)
	ex := fmt.Sprintf("A taxa mínima é $2 \\times %d = %d$ kHz, então a taxa de sobreamostragem é $\\frac{%d}{%d} = %s$.", fmax, 2*fmax, fs, 2*fmax, ans)
	return mkProblem(cid, "nyquist_oversampling_ratio", kp, q, ans, ex, meta("ratio", "dimensionless", "a taxa é pelo menos uma acima da taxa de Nyquist", "(f, X(f))", "taxa de amostragem acima do dobro da frequência máxima do sinal", "amostrar na taxa de Nyquist dá taxa igual a um"), map[string]string{"fmax": strconv.Itoa(fmax), "fs": strconv.Itoa(fs)})
}

// 22. sigctrl.sf.aliasing

func genAliasingKP1(cid string, kp int) generator.Problem {
	fs := 2 * limit(2, 20)
	f0 := limit(1, 4*fs)
	for f0%fs == 0 {
		f0++
	}
	rem := f0 % fs
	alias := rem
	if rem > fs/2 {
		alias = fs - rem
	}
	q := fmt.Sprintf("Uma senoide contínua a %d Hz é amostrada a $f_s = %d$ Hz sem filtro anti-aliasing. Encontre sua frequência de alias aparente em $[0, f_s/2]$ em Hz.", f0, fs)
	ex := fmt.Sprintf("Reduzir módulo $f_s$ dá %d Hz. Dobrar uma frequência acima de $f_s/2 = %d$ Hz dá $f_s - %d = %d$ Hz.", rem, fs/2, rem, alias)
	return mkProblem(cid, "alias_folded_freq", kp, q, strconv.Itoa(alias), ex, meta("Hz", "frequency", "aliases dobram em torno de múltiplos inteiros da taxa de amostragem", "(f, X(f))", "amostragem ideal pontual sem filtro anti-aliasing", "um tom abaixo da metade da taxa de amostragem não dobra"), map[string]string{"f0": strconv.Itoa(f0), "fs": strconv.Itoa(fs)})
}

func genAliasingKP2(cid string, kp int) generator.Problem {
	fs := 2*limit(2, 25) + 1
	f0 := limit(1, 4*fs)
	for f0%fs == 0 {
		f0++
	}
	rem := f0 % fs
	val := float64(rem)
	if rem > fs/2 {
		val = float64(fs - rem)
	}
	ans := fmt2(val)
	q := fmt.Sprintf("Um tom a %d Hz é amostrado na taxa ímpar $f_s = %d$ Hz. Encontre a frequência de alias dobrada em Hz arredondada para 2 casas decimais.", f0, fs)
	ex := fmt.Sprintf("O resto módulo $f_s$ é %d Hz. Como a frequência de Nyquist é %s Hz, o alias é $\\min(%d, %d - %d) = %s$ Hz.", rem, fmtClean(float64(fs)/2.0), rem, fs, rem, ans)
	return mkProblem(cid, "alias_fold_odd", kp, q, ans, ex, meta("Hz", "frequency", "o dobramento mapeia tons para o intervalo [0, fs/2]", "(f, X(f))", "amostragem pontual com taxa de amostragem inteira ímpar", "um resto igual a fs/2 fica na fronteira de dobramento"), map[string]string{"f0": strconv.Itoa(f0), "fs": strconv.Itoa(fs)})
}

func genAliasingKP3(cid string, kp int) generator.Problem {
	fs := 2 * limit(5, 30)
	guard := limit(1, fs/2-1)
	ans := fs/2 - guard
	q := fmt.Sprintf("Um sistema de aquisição de dados amostra a %d kHz e requer uma banda de guarda de transição de %d kHz entre a frequência mais alta da banda passante e a frequência de Nyquist. Encontre a frequência mais alta da banda passante permitida em kHz.", fs, guard)
	ex := fmt.Sprintf("A frequência de Nyquist é $%d/2 = %d$ kHz. Reservar %d kHz para a transição anti-aliasing deixa $%d - %d = %d$ kHz.", fs, fs/2, guard, fs/2, guard, ans)
	return mkProblem(cid, "alias_guard_max_freq", kp, q, strconv.Itoa(ans), ex, meta("kHz", "frequency", "a borda da banda passante fica abaixo da frequência de Nyquist pela banda de guarda", "(f, X(f))", "banda de guarda finita requer amostragem acima da taxa de Nyquist", "banda de guarda zero coloca a borda da banda passante no limite de Nyquist"), map[string]string{"fs": strconv.Itoa(fs), "guard": strconv.Itoa(guard)})
}

// 23. sigctrl.sf.windowing_leakage

func genWindowingKP1(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	ans := fmt2(float64(fs) / float64(n))
	q := fmt.Sprintf("Uma transformada discreta de Fourier de $%d$ amostras é calculada a partir de dados amostrados a %d kHz. Encontre o espaçamento de frequência entre bins adjacentes da DFT em kHz arredondado para 2 casas decimais.", n, fs)
	ex := fmt.Sprintf("Uma observação de comprimento $%d$ abrange $%d/%d$ ms, então o espaçamento entre bins é $\\Delta f = \\frac{%d}{%d} = %s$ kHz.", n, n, fs, fs, n, ans)
	return mkProblem(cid, "window_bin_spacing", kp, q, ans, ex, meta("kHz", "frequency", "janela de observação retangular de comprimento N", "(f, X(f))", "amostras uniformes em uma janela retangular finita", "observação mais longa estreita o espaçamento entre bins"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

func genWindowingKP2(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	val := 4.0 * float64(fs) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma janela de Hann de comprimento $%d$ amostras é aplicada a dados amostrados a %d kHz antes de uma DFT. Encontre a largura do lóbulo principal de nulo a nulo em kHz arredondada para 2 casas decimais.", n, fs)
	ex := fmt.Sprintf("O lóbulo principal da janela de Hann é duas vezes mais largo que o da janela retangular: $W = \\frac{4 f_s}{N} = \\frac{4 \\times %d}{%d} = %s$ kHz.", fs, n, ans)
	return mkProblem(cid, "window_hann_width", kp, q, ans, ex, meta("kHz", "frequency", "a janela de Hann reduz os lóbulos laterais ao custo de um lóbulo principal mais largo", "(f, W(f))", "janela de Hann simétrica de N amostras", "a janela retangular teria metade desta largura de lóbulo principal"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

func genWindowingKP3(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	val := 1.5 * float64(fs) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma janela de Hann de comprimento $%d$ amostras é usada a uma taxa de amostragem de %d kHz. Encontre sua largura de banda de ruído equivalente em kHz arredondada para 2 casas decimais.", n, fs)
	ex := fmt.Sprintf("Uma janela de Hann tem uma largura de banda de ruído equivalente de $1.5$ bins da DFT. Cada bin é $f_s/N$, então $\\mathrm{ENBW} = 1.5 \\times \\frac{%d}{%d} = %s$ kHz.", fs, n, ans)
	return mkProblem(cid, "window_hann_enbw", kp, q, ans, ex, meta("kHz", "frequency", "a largura de banda de ruído equivalente integra a potência da janela", "(f, W(f))", "janela de Hann com ganho coerente de um meio", "janela retangular tem ENBW igual a um bin"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

// 24. sigctrl.sf.fir_design

func genFIRKP1(cid string, kp int) generator.Problem {
	length := limit(3, 41)
	ans := fmt2(float64(length-1) / 2.0)
	q := fmt.Sprintf("Um filtro FIR de fase linear tem resposta ao impulso simétrica de comprimento $%d$ amostras. Encontre o atraso de grupo em amostras arredondado para 2 casas decimais.", length)
	ex := fmt.Sprintf("A simetria em relação ao ponto médio dá atraso de grupo $\\tau = (N - 1)/2 = (%d - 1)/2 = %s$ amostras.", length, ans)
	return mkProblem(cid, "fir_group_delay", kp, q, ans, ex, meta("samples", "time", "coeficientes simétricos dão atraso de grupo constante", "(n, h[n])", "filtro FIR de fase linear do tipo I ou tipo II", "comprimento ímpar dá atraso inteiro e comprimento par dá atraso de meio período de amostragem"), map[string]string{"L": strconv.Itoa(length)})
}

func genFIRKP2(cid string, kp int) generator.Problem {
	fnum := limit(1, 4)
	fc := float64(fnum) / 10.0
	fcStr := fmtClean(fc)
	length := 2*limit(2, 25) + 1
	val := 2.0 * fc
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro passa-baixas ideal com frequência de corte normalizada $f_c = %s$ ciclos por amostra é truncado para uma resposta ao impulso FIR simétrica de comprimento $%d$. Encontre o coeficiente central $h[(L-1)/2]$ arredondado para 2 casas decimais.", fcStr, length)
	ex := fmt.Sprintf("No índice central a fórmula do sinc assume seu valor de pico $h = 2 f_c = 2 \\times %s = %s$.", fcStr, ans)
	return mkProblem(cid, "fir_center_tap", kp, q, ans, ex, meta("valor do coeficiente", "dimensionless", "a resposta ao impulso passa-baixas ideal é 2 fc sinc(2 fc n)", "(n, h[n])", "truncamento simétrico de comprimento ímpar de uma resposta passa-baixas ideal", "uma frequência de corte nula remove todo coeficiente não nulo"), map[string]string{"fc": fcStr, "L": strconv.Itoa(length)})
}

func genFIRKP3(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	length := limit(2, 32)
	ans := fmt2(float64(fs) / float64(length))
	q := fmt.Sprintf("Um filtro FIR de média móvel com $%d$ coeficientes opera a uma taxa de amostragem de %d kHz. Encontre a frequência em kHz de seu primeiro nulo espectral positivo arredondada para 2 casas decimais.", length, fs)
	ex := fmt.Sprintf("A resposta em frequência da média móvel é um núcleo de Dirichlet com primeiro nulo em $f = f_s/L = \\frac{%d}{%d} = %s$ kHz.", fs, length, ans)
	return mkProblem(cid, "fir_ma_null", kp, q, ans, ex, meta("kHz", "frequency", "pesos uniformes criam nulos espectrais periódicos", "(f, H(e^{j 2pi f/fs}))", "filtro FIR de média móvel causal em taxa de amostragem uniforme", "média mais longa desloca o primeiro nulo para baixo"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(length)})
}

// 25. sigctrl.sf.iir_design

func genIIRKP1(cid string, kp int) generator.Problem {
	ratio10 := limit(11, 50)
	ratio := float64(ratio10) / 10.0
	ratioStr := fmtClean(ratio)
	order := limit(1, 6)
	val := 10.0 * math.Log10(1.0+math.Pow(ratio, float64(2*order)))
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro passa-baixas de Butterworth tem ordem $N = %d$. Encontre sua atenuação em dB na frequência $\\omega = %s\\omega_c$ arredondada para 2 casas decimais.", order, ratioStr)
	ex := fmt.Sprintf("Para $|H(j\\omega)|^2 = \\frac{1}{1 + (\\omega/\\omega_c)^{2N}}$ e $N = %d$, a atenuação é $10\\log_{10}(1 + %s^{%d}) = %s$ dB.", order, ratioStr, 2*order, ans)
	return mkProblem(cid, "iir_butter_atten_db", kp, q, ans, ex, meta("dB", "attenuation", "atenuação positiva significa magnitude abaixo da unidade", "(ômega, H(j ômega))", "protótipo analógico de Butterworth com todos os polos no semiplano esquerdo", "ordem zero dá atenuação zero em todas as frequências"), map[string]string{"ratio": ratioStr, "N": strconv.Itoa(order)})
}

func genIIRKP2(cid string, kp int) generator.Problem {
	rd10 := limit(5, 60)
	ripple := float64(rd10) / 10.0
	rippleStr := fmtClean(ripple)
	val := math.Sqrt(math.Pow(10.0, ripple/10.0) - 1.0)
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro de Chebyshev do tipo I tem ondulação na banda de passagem $R = %s$ dB. Encontre o parâmetro de ondulação $\\varepsilon = \\sqrt{10^{R/10} - 1}$ arredondado para 2 casas decimais.", rippleStr)
	ex := fmt.Sprintf("Substituindo $R = %s$ dB obtém-se $\\varepsilon = \\sqrt{10^{0.1 \\times %s} - 1} = %s$.", rippleStr, rippleStr, ans)
	return mkProblem(cid, "iir_cheby_epsilon", kp, q, ans, ex, meta("parâmetro de ondulação", "dimensionless", "a magnitude na banda de passagem atinge picos em 1/sqrt(1+epsilon^2)", "(ômega, H(j ômega))", "banda de passagem equiripple de Chebyshev tipo I", "ondulação nula leva epsilon a zero e recupera uma resposta de Butterworth"), map[string]string{"R_dB": rippleStr})
}

func genIIRKP3(cid string, kp int) generator.Problem {
	fs := limit(100, 1000)
	m := limit(1, 5)
	val := (float64(fs) / math.Pi) * math.Tan(math.Pi*float64(m)/12.0)
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro digital passa-baixas tem frequência de corte $f_d = %d/12$ de sua taxa de amostragem $f_s = %d$ Hz. Usando a fórmula de pré-distorção da transformada bilinear, encontre a frequência de corte do protótipo analógico em Hz arredondada para 2 casas decimais.", m, fs)
	ex := fmt.Sprintf("A transformada bilinear pré-distorce de acordo com $f_a = \\frac{f_s}{\\pi}\\tan(\\frac{\\pi f_d}{f_s}) = \\frac{%d}{\\pi}\\tan(\\frac{%d\\pi}{12}) = %s$ Hz.", fs, m, ans)
	return mkProblem(cid, "iir_bilinear_prewarp", kp, q, ans, ex, meta("Hz", "frequency", "a distorção de frequência bilinear mapeia o infinito analógico para a frequência de Nyquist digital", "(f_d, f_a)", "protótipo analógico pré-distorcido antes da substituição bilinear", "frequência de corte digital pequena mantém tan(x) próximo de x e o mapeamento quase linear"), map[string]string{"fs": strconv.Itoa(fs), "m": strconv.Itoa(m)})
}

// 26. sigctrl.sf.psd_wiener_khinchin

func genPSDKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	ans := fmt2(float64(2*amp) / float64(decay))
	q := fmt.Sprintf("Um processo estacionário no sentido amplo tem autocorrelação $R(\\tau) = %d e^{-%d|\\tau|}$. Usando o teorema de Wiener-Khinchin, encontre sua densidade espectral de potência $S(\\omega)$ em $\\omega = 0$ arredondada para 2 casas decimais.", amp, decay)
	ex := fmt.Sprintf("A transformada de Fourier de $R(\\tau)$ é $S(\\omega) = \\frac{2 \\times %d \\times %d}{%d^2 + \\omega^2}$. Em $\\omega = 0$ isso é $\\frac{2 \\times %d}{%d} = %s$.", amp, decay, decay, amp, decay, ans)
	return mkProblem(cid, "psd_exp_dc", kp, q, ans, ex, meta("potência/Hz", "densidade espectral de potência", "autocorrelação e DEP são pares de transformada de Fourier", "(tau, R(tau); omega, S(omega))", "processo contínuo no tempo estacionário em sentido amplo com autocorrelação exponencial", "DEP integrada é igual a R(0) = amp"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genPSDKP2(cid string, kp int) generator.Problem {
	n0 := limit(1, 50)
	band := limit(1, 200)
	ans := n0 * band
	q := fmt.Sprintf("O ruído branco tem densidade espectral de potência bilateral $S(f) = %d/2$ mV$^2$/Hz em todas as frequências. Encontre a potência total de ruído em mV$^2$ que passa por um filtro passa-faixa ideal cobrindo $[-%d, %d]$ Hz.", n0, band, band)
	ex := fmt.Sprintf("Integrar a DEP bilateral constante em uma largura de banda de $2 \\times %d = %d$ Hz dá $\\frac{%d}{2} \\times %d = %d$ mV$^2$.", band, 2*band, n0, 2*band, ans)
	return mkProblem(cid, "psd_flat_power", kp, q, strconv.Itoa(ans), ex, meta("mV^2", "power", "o parâmetro da DEP bilateral n0/2 integra sobre as bandas positiva e negativa", "(f, S(f))", "ruído branco bilateral ideal limitado por um filtro passa-faixa retangular", "reduzir a largura de banda reduz a potência total de ruído proporcionalmente"), map[string]string{"N0": strconv.Itoa(n0), "B": strconv.Itoa(band)})
}

func genPSDKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	b := limit(1, 25)
	val := float64(amp*amp+b*b) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("Um processo estacionário é a soma de duas senoides de fase aleatória independentes com amplitudes %d e %d em frequências distintas. Encontre sua potência média a partir do valor da autocorrelação $R(0)$ arredondado para 2 casas decimais.", amp, b)
	ex := fmt.Sprintf("Cada senoide de fase aleatória contribui com a amplitude ao quadrado sobre dois para $R(0)$, então o total é $\\frac{%d^2 + %d^2}{2} = %s$.", amp, b, ans)
	return mkProblem(cid, "psd_sinusoid_power", kp, q, ans, ex, meta("unidades de potência", "amplitude^2", "R(0) é igual à potência quadrática média total", "(tau, R(tau))", "soma estacionária de senoides de fase aleatória não correlacionadas", "remover uma senoide reduz pela metade a contribuição restante"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 27. sigctrl.sf.wiener_filter

func genWienerKP1(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	ans := fmt2(float64(sxx) / float64(sxx+snn))
	q := fmt.Sprintf("Um sinal de banda estreita tem densidade espectral de potência $S_{xx} = %d$ e o ruído aditivo tem $S_{nn} = %d$ na mesma frequência. Encontre o ganho ótimo do filtro de Wiener não causal $H = S_{xx}/(S_{xx} + S_{nn})$ arredondado para 2 casas decimais.", sxx, snn)
	ex := fmt.Sprintf("Substituindo, obtém-se $H = \\frac{%d}{%d + %d} = %s$.", sxx, sxx, snn, ans)
	return mkProblem(cid, "wiener_gain_dc", kp, q, ans, ex, meta("gain", "dimensionless", "DEPs reais não negativas dão um ganho entre zero e um", "(omega, H(omega))", "ruído aditivo não correlacionado com DEPs conhecidas", "ruído nulo leva o ganho a um e ruído muito forte o leva a zero"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

func genWienerKP2(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	val := float64(sxx*snn) / float64(sxx+snn)
	ans := fmt2(val)
	q := fmt.Sprintf("Em uma frequência, um sinal e o ruído aditivo têm densidades espectrais de potência $S_{xx} = %d$ e $S_{nn} = %d$. Encontre a DEP do erro residual $S_{ee} = S_{xx}S_{nn}/(S_{xx} + S_{nn})$ após a filtragem de Wiener não causal ótima, arredondada para 2 casas decimais.", sxx, snn)
	ex := fmt.Sprintf("A DEP do erro mínimo é $\\frac{S_{xx}S_{nn}}{S_{xx} + S_{nn}} = \\frac{%d \\times %d}{%d + %d} = %s$.", sxx, snn, sxx, snn, ans)
	return mkProblem(cid, "wiener_residual_psd", kp, q, ans, ex, meta("potência/Hz", "densidade espectral de potência", "a DEP do erro é uma combinação do tipo harmônica das DEPs do sinal e do ruído", "(omega, S_ee(omega))", "filtro de Wiener não causal com densidades espectrais de potência conhecidas", "ruído nulo dá erro residual nulo"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

func genWienerKP3(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	val := float64(snn) / float64(sxx+snn)
	ans := fmt2(val)
	q := fmt.Sprintf("Em uma frequência onde a DEP do sinal é $S_{xx} = %d$ e a DEP do ruído é $S_{nn} = %d$, encontre o erro quadrático médio normalizado $S_{ee}/S_{xx}$ do filtro de Wiener não causal ótimo, arredondado para 2 casas decimais.", sxx, snn)
	ex := fmt.Sprintf("Como $S_{ee} = \\frac{S_{xx}S_{nn}}{S_{xx} + S_{nn}}$, dividir por $S_{xx}$ dá $\\frac{S_{nn}}{S_{xx} + S_{nn}} = \\frac{%d}{%d + %d} = %s$.", snn, sxx, snn, ans)
	return mkProblem(cid, "wiener_nmse_fraction", kp, q, ans, ex, meta("ratio", "dimensionless", "o erro normalizado está entre zero e um", "(omega, razão de erro)", "filtro de Wiener não causal com densidades espectrais de potência conhecidas do sinal e do ruído", "alta relação sinal-ruído leva o erro normalizado a zero"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

// 28. sigctrl.sf.stft_spectrogram

func genSTFTKP1(cid string, kp int) generator.Problem {
	fs := limit(100, 8000)
	length := limit(16, 256)
	ans := fmt2(float64(fs) / float64(length))
	q := fmt.Sprintf("Uma transformada de Fourier de tempo curto usa uma janela de $%d$ amostras a uma taxa de amostragem de %d Hz. Encontre o espaçamento entre bins de frequência em Hz arredondado para 2 casas decimais.", length, fs)
	ex := fmt.Sprintf("Dentro de cada quadro, o espaçamento entre bins da DFT é $\\Delta f = \\frac{f_s}{L} = \\frac{%d}{%d} = %s$ Hz.", fs, length, ans)
	return mkProblem(cid, "stft_bin_spacing", kp, q, ans, ex, meta("Hz", "frequency", "DFT local sobre um comprimento de janela fixo L", "(t, f)", "quadro estacionário mais curto que a duração do sinal", "janelas mais curtas alargam os bins de frequência"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(length)})
}

func genSTFTKP2(cid string, kp int) generator.Problem {
	length := limit(16, 256)
	fsKHz := limit(2, 20)
	ans := fmt2(float64(length) / float64(fsKHz))
	q := fmt.Sprintf("Uma janela da STFT contém %d amostras e a taxa de amostragem é %d kHz. Encontre a duração temporal da janela em milissegundos arredondada para 2 casas decimais.", length, fsKHz)
	ex := fmt.Sprintf("A %d kHz há %d amostras por milissegundo, então a janela dura $L/f_s = \\frac{%d}{%d} = %s$ ms.", fsKHz, fsKHz, length, fsKHz, ans)
	return mkProblem(cid, "stft_window_ms", kp, q, ans, ex, meta("ms", "time", "a duração da janela é o comprimento dividido pela taxa de amostragem", "(t, f)", "amostragem uniforme com uma janela de análise fixa", "uma janela mais longa melhora a resolução em frequência e piora a resolução temporal"), map[string]string{"L": strconv.Itoa(length), "fs_kHz": strconv.Itoa(fsKHz)})
}

func genSTFTKP3(cid string, kp int) generator.Problem {
	n := limit(100, 500)
	length := limit(16, 64)
	hop := limit(1, 20)
	for n < length {
		n += length
	}
	frames := (n-length)/hop + 1
	q := fmt.Sprintf("Um sinal de %d amostras é analisado com uma janela de %d amostras e passo de %d amostras. Determine o número de quadros de análise completos formados.", n, length, hop)
	ex := fmt.Sprintf("O primeiro quadro começa na amostra zero e cada passo avança %d amostras. A contagem de quadros é $\\lfloor(%d - %d)/%d\\rfloor + 1 = %d$.", hop, n, length, hop, frames)
	return mkProblem(cid, "stft_frame_count", kp, q, strconv.Itoa(frames), ex, meta("frames", "count", "os inícios dos quadros avançam pelo passo até a janela sair do sinal", "(t, f)", "apenas janelas completas com passo uniforme", "um passo de um produz quase um quadro por amostra"), map[string]string{"N": strconv.Itoa(n), "L": strconv.Itoa(length), "H": strconv.Itoa(hop)})
}

// 29. sigctrl.sf.wavelets

func genWaveletsKP1(cid string, kp int) generator.Problem {
	a := limit(-40, 40)
	b := limit(-40, 40)
	if a == 0 && b == 0 {
		a = 3
	}
	val := float64(a+b) / math.Sqrt2
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro de análise de Haar de duas amostras recebe o par $x[0] = %d$ e $x[1] = %d$. Encontre o coeficiente de aproximação de nível um $(x[0] + x[1])/\\sqrt{2}$ arredondado para 2 casas decimais.", a, b)
	ex := fmt.Sprintf("O ramo passa-baixa de Haar faz a média com normalização $1/\\sqrt{2}$: $\\frac{%d + (%d)}{\\sqrt{2}} = %s$.", a, b, ans)
	return mkProblem(cid, "haar_approx", kp, q, ans, ex, meta("unidades do coeficiente", "amostra/adimensional", "o filtro de escala de Haar ortonormal preserva a energia", "(n, coeficiente)", "par finito com banco de filtros de Haar ortonormal", "amostras iguais reduzem-se a sqrt(2) vezes o valor comum"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genWaveletsKP2(cid string, kp int) generator.Problem {
	a := limit(-40, 40)
	b := limit(-40, 40)
	if a == 0 && b == 0 {
		b = 3
	}
	val := float64(a-b) / math.Sqrt2
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro de análise de Haar de duas amostras recebe o par $x[0] = %d$ e $x[1] = %d$. Encontre o coeficiente de detalhe de nível um $(x[0] - x[1])/\\sqrt{2}$ arredondado para 2 casas decimais.", a, b)
	ex := fmt.Sprintf("O ramo passa-alta de Haar subtrai com normalização $1/\\sqrt{2}$: $\\frac{%d - (%d)}{\\sqrt{2}} = %s$.", a, b, ans)
	return mkProblem(cid, "haar_detail", kp, q, ans, ex, meta("unidades do coeficiente", "amostra/adimensional", "o detalhe de Haar mede uma diferença entre amostras adjacentes", "(n, coeficiente)", "par finito com banco de filtros de Haar ortonormal", "amostras iguais têm coeficiente de detalhe zero"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genWaveletsKP3(cid string, kp int) generator.Problem {
	a := limit(-30, 30)
	b := limit(-30, 30)
	c := limit(-30, 30)
	d := limit(-30, 30)
	val := float64((a-b)*(a-b)+(c-d)*(c-d)) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("Um sinal de quatro amostras é $x = [%d, %d, %d, %d]$. Encontre a energia total de seus dois coeficientes de detalhe de Haar de nível um arredondada para 2 casas decimais.", a, b, c, d)
	ex := fmt.Sprintf("Os dois coeficientes de detalhe são $(%d - (%d))/\\sqrt{2}$ e $(%d - (%d))/\\sqrt{2}$. A soma de seus quadrados é $\\frac{(%d - (%d))^2 + (%d - (%d))^2}{2} = %s$.", a, b, c, d, a, b, c, d, ans)
	return mkProblem(cid, "haar_detail_energy", kp, q, ans, ex, meta("energy", "amostra^2", "a transformada de Haar ortogonal preserva a energia total entre sub-bandas", "(n, coeficiente)", "quatro amostras decompostas por um nível de análise de Haar", "um par constante contribui com energia de detalhe zero"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

// 30. sigctrl.sf.multirate

func genMultirateKP1(cid string, kp int) generator.Problem {
	factor := limit(2, 12)
	base := limit(8, 500)
	fs := base * factor
	q := fmt.Sprintf("Um sinal de tempo discreto amostrado a %d Hz passa por um decimador ideal com fator de subamostragem $M = %d$. Encontre a taxa de amostragem de saída em Hz.", fs, factor)
	ex := fmt.Sprintf("A decimação por $M$ mantém cada $M$-ésima amostra, então a taxa de saída é $f_s/M = %d/%d = %d$ Hz.", fs, factor, base)
	return mkProblem(cid, "multirate_decimate_rate", kp, q, strconv.Itoa(base), ex, meta("Hz", "frequency", "a decimação reduz a taxa de amostragem por um inteiro M", "(n, x[n])", "decimação precedida por um filtro passa-baixas ideal antialias", "fator um deixa a taxa inalterada"), map[string]string{"fs": strconv.Itoa(fs), "M": strconv.Itoa(factor)})
}

func genMultirateKP2(cid string, kp int) generator.Problem {
	factor := limit(2, 12)
	base := limit(8, 500)
	fs := base
	out := base * factor
	q := fmt.Sprintf("Um sinal de tempo discreto amostrado a %d Hz é interpolado inserindo zeros com fator $L = %d$ e depois filtrado passa-baixas. Encontre a taxa de amostragem final de saída em Hz.", fs, factor)
	ex := fmt.Sprintf("A interpolação por $L$ eleva a taxa de amostragem para $L f_s = %d \\times %d = %d$ Hz.", factor, fs, out)
	return mkProblem(cid, "multirate_interp_rate", kp, q, strconv.Itoa(out), ex, meta("Hz", "frequency", "a inserção de zeros eleva a taxa de amostragem por um inteiro L", "(n, x[n])", "interpolação com um filtro passa-baixas ideal de imagem", "fator um deixa a taxa inalterada"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(factor)})
}

func genMultirateKP3(cid string, kp int) generator.Problem {
	factor := limit(2, 8)
	perBranch := limit(4, 60)
	length := factor * perBranch
	q := fmt.Sprintf("Um filtro FIR de comprimento %d é implementado na forma polifásica para decimação por $M = %d$. Encontre o número de multiplicações por amostra de saída necessárias pela estrutura polifásica.", length, factor)
	ex := fmt.Sprintf("Os $%d$ coeficientes se dividem em $%d$ ramos polifásicos de comprimento $N/M = %d/%d = %d$, que é o trabalho por amostra de saída.", length, factor, length, factor, perBranch)
	return mkProblem(cid, "multirate_polyphase_mults", kp, q, strconv.Itoa(perBranch), ex, meta("multiplicações/amostra", "contagem/amostra", "o decimador polifásico calcula apenas os ramos que contribuem para cada saída", "(n, custo)", "comprimento do FIR divisível pelo fator de decimação", "fator um recupera o custo da forma direta N"), map[string]string{"N": strconv.Itoa(length), "M": strconv.Itoa(factor)})
}
