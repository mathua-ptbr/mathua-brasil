package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 11. sigctrl.tr.ctft

func genCTFTKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	ans := fmt2(float64(2*amp) / float64(decay))
	q := fmt.Sprintf("Um sinal de tempo contínuo é $x(t) = %d e^{-%d|t|}$. Encontre o valor de sua transformada de Fourier $X(\\omega) = \\int_{-\\infty}^{\\infty}x(t)e^{-j\\omega t}\\,dt$ em $\\omega = 0$ arredondado para 2 casas decimais.", amp, decay)
	ex := fmt.Sprintf("Na frequência zero a transformada é a área total: $X(0) = 2\\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{2 \\times %d}{%d} = %s$.", amp, decay, amp, decay, ans)
	return mkProblem(cid, "ctft_exp_dc", kp, q, ans, ex, meta("sinal*tempo", "amplitude*tempo", "transformada em frequência angular com e^{-j ômega t}", "(t, x(t); ômega, X(ômega))", "exponencial bilateral absolutamente integrável", "um decaimento maior estreita o espectro e diminui o valor DC"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genCTFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	scale := limit(1, 12)
	ans := fmt2(float64(amp) / float64(scale))
	q := fmt.Sprintf("Um sinal de tempo contínuo é $x(t) = %d\\,\\mathrm{sinc}(%d t)$ onde $\\mathrm{sinc}(u) = \\sin(\\pi u)/(\\pi u)$. Usando a propriedade da dualidade, encontre $X(0)$, a transformada de Fourier na frequência zero, arredondada para 2 casas decimais.", amp, scale)
	ex := fmt.Sprintf("A transformada retangular do sinc escalonado tem altura $\\frac{%d}{%d}$ na frequência zero porque $\\int_{-\\infty}^{\\infty}\\mathrm{sinc}(a t)\\,dt = 1/a$. Assim $X(0) = %s$.", amp, scale, ans)
	return mkProblem(cid, "ctft_sinc_dc", kp, q, ans, ex, meta("sinal*tempo", "amplitude*tempo", "convenção de sinc normalizada sin(pi u)/(pi u)", "(t, x(t); f, X(f))", "pulso sinc de banda limitada com área finita", "uma escala maior comprime o pulso no tempo e aumenta sua área"), map[string]string{"amp": strconv.Itoa(amp), "scale": strconv.Itoa(scale)})
}

func genCTFTKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	decay := limit(1, 10)
	w := limit(1, 15)
	val := float64(amp*w) / math.Sqrt(float64(decay*decay+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sinal causal é $x(t) = %d e^{-%d t}u(t)$. Usando a propriedade da derivada da transformada de Fourier de tempo contínuo, encontre o módulo da transformada de $dx/dt$ na frequência angular $\\omega = %d$ arredondado para 2 casas decimais.", amp, decay, w)
	ex := fmt.Sprintf("Como $X(\\omega) = \\frac{%d}{%d + j\\omega}$, derivar multiplica por $j\\omega$. Seu módulo é $\\frac{%d \\times %d}{\\sqrt{%d^2 + %d^2}} = %s$.", amp, decay, amp, w, decay, w, ans)
	return mkProblem(cid, "ctft_derivative_mag", kp, q, ans, ex, meta("sinal/tempo", "amplitude*frequência angular", "a derivada multiplica a transformada por j ômega", "(t, x(t); ômega, X(ômega))", "exponencial causal diferenciável com valor zero em t = 0", "ômega = 0 faz a transformada da derivada se anular"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "w": strconv.Itoa(w)})
}

// 12. sigctrl.tr.dtft

func genDTFTKP1(cid string, kp int) generator.Problem {
	amp := limit(-10, 25)
	length := limit(2, 30)
	ans := amp * length
	q := fmt.Sprintf("Uma sequência discreta no tempo de comprimento $%d$ é igual a $%d$ para $0 \\le n \\le %d$ e zero caso contrário. Encontre sua transformada de Fourier de tempo discreto $X(e^{j\\Omega})$ em $\\Omega = 0$.", length, amp, length-1)
	ex := fmt.Sprintf("Em $\\Omega = 0$ cada fator exponencial é igual a um, então $X(e^{j0}) = \\sum_{n=0}^{%d}%d = %d \\times %d = %d$.", length-1, amp, amp, length, ans)
	return mkProblem(cid, "dtft_dc_sum", kp, q, strconv.Itoa(ans), ex, meta("unidades de sinal", "amplitude", "DTFT avaliada na circunferência unitária z = e^{j ômega}", "(n, x[n]; ômega, X(e^{j ômega}))", "sequência retangular finita com espectro 2pi-periódico", "o valor DC é a soma de todas as amostras"), map[string]string{"amp": strconv.Itoa(amp), "len": strconv.Itoa(length)})
}

func genDTFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) / (1.0 + r))
	q := fmt.Sprintf("Uma sequência causal é $x[n] = %d r^n u[n]$ com $r = %s$. Encontre o valor real de sua transformada de Fourier de tempo discreto em $\\Omega = \\pi$ arredondado para 2 casas decimais.", amp, rStr)
	ex := fmt.Sprintf("Em $\\Omega = \\pi$ o fator $e^{-j\\pi n}$ é igual a $(-1)^n$, então a soma é a série geométrica alternada $\\frac{%d}{1 + %s} = %s$.", amp, rStr, ans)
	return mkProblem(cid, "dtft_geo_pi", kp, q, ans, ex, meta("unidades de sinal", "amplitude", "DTFT em ômega = pi alterna os sinais das amostras", "(n, x[n]; ômega, X(e^{j ômega}))", "sequência geométrica causal com 0 < r < 1", "r = 0 deixa a única amostra de amplitude em n = 0"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

func genDTFTKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	b := limit(1, 20)
	val := math.Sqrt(float64(amp*amp + b*b))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma sequência finita é $x[n] = %d\\delta[n-1] + %d\\delta[n-2]$. Usando a periodicidade $2\\pi$ da transformada de Fourier de tempo discreto, encontre $|X(e^{j\\Omega})|$ em $\\Omega = 5\\pi/2$ arredondado para 2 casas decimais.", amp, b)
	ex := fmt.Sprintf("A periodicidade substitui $5\\pi/2$ por $\\pi/2$. Então $X = %d e^{-j\\pi/2} + %d e^{-j\\pi} = -%d - j%d$, cujo módulo é $\\sqrt{%d^2 + %d^2} = %s$.", amp, b, b, amp, amp, b, ans)
	return mkProblem(cid, "dtft_period_eval", kp, q, ans, ex, meta("unidades de sinal", "amplitude", "A DTFT é periódica com período 2pi em ômega", "(n, x[n]; ômega, X(e^{j ômega}))", "sequência finita de duas amostras", "reduzir Ômega módulo 2pi deixa a DTFT inalterada"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 13. sigctrl.tr.dft

func genDFTKP1(cid string, kp int) generator.Problem {
	n := limit(4, 16)
	amp := limit(1, 20)
	slope := limit(0, 5)
	sum := n*amp + slope*n*(n-1)/2
	q := fmt.Sprintf("Uma sequência de $%d$ pontos é $x[n] = %d + %d n$ para $0 \\le n \\le %d$. Encontre o coeficiente de frequência zero da transformada discreta de Fourier $X[0]$.", n, amp, slope, n-1)
	ex := fmt.Sprintf("Em $k = 0$ todo fator de rotação é um, então $X[0] = \\sum_{n=0}^{%d}(%d + %d n) = %d \\times %d + %d \\times \\frac{%d \\times %d}{2} = %d$.", n-1, amp, slope, n, amp, slope, n, n-1, sum)
	return mkProblem(cid, "dft_dc_bin", kp, q, strconv.Itoa(sum), ex, meta("unidades de amostra", "amplitude*comprimento", "a DFT usa e^{-2pi i k n/N} com k = 0 somando as amostras", "(n, x[n]; k, X[k])", "sequência finita de N pontos com amostras em rampa linear", "uma sequência constante concentra toda a energia no bin DC"), map[string]string{"N": strconv.Itoa(n), "amp": strconv.Itoa(amp), "slope": strconv.Itoa(slope)})
}

func genDFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	b := limit(1, 20)
	val := math.Sqrt(float64(amp*amp + b*b))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma sequência de quatro pontos é $x[0] = %d$, $x[1] = %d$ e $x[2] = x[3] = 0$. Encontre o módulo $|X[1]|$ de sua transformada discreta de Fourier arredondado para 2 casas decimais.", amp, b)
	ex := fmt.Sprintf("Para $N = 4$ e $k = 1$, $X[1] = %d - j%d$, então $|X[1]| = \\sqrt{%d^2 + %d^2} = %s$.", amp, b, amp, b, ans)
	return mkProblem(cid, "dft_two_tap_mag", kp, q, ans, ex, meta("unidades de amostra", "amplitude", "os bins da DFT usam raízes da unidade de ordem quatro", "(n, x[n]; k, X[k])", "sequência de quatro pontos com duas amostras não nulas", "um único impulso tem módulo unitário em todos os bins"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

func genDFTKP3(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	ans := a*c + b*d
	q := fmt.Sprintf("Duas sequências de comprimento dois são $x[0] = %d$, $x[1] = %d$ e $h[0] = %d$, $h[1] = %d$. Elas são convoluídas circularmente com comprimento de DFT $N = 2$. Encontre a amostra da convolução circular $y[0]$.", a, b, c, d)
	ex := fmt.Sprintf("Para $N = 2$, $y[0] = x[0]h[0] + x[1]h[(0-1)\\bmod 2] = x[0]h[0] + x[1]h[1] = (%d)(%d) + (%d)(%d) = %d$.", a, c, b, d, ans)
	return mkProblem(cid, "dft_circular_pair", kp, q, strconv.Itoa(ans), ex, meta("unidades de saída", "amplitude de saída", "a convolução circular envolve os termos de índice alto módulo N", "(n, y[n])", "convolução circular de comprimento dois sobre dois bins", "preencher com zeros até o comprimento três restaura a convolução linear"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

// 14. sigctrl.tr.fft

func genFFTKP1(cid string, kp int) generator.Problem {
	m := limit(1, 12)
	batch := limit(1, 40)
	n := 1 << m
	total := batch * m * (n / 2)
	q := fmt.Sprintf("Uma FFT radix-2 de Cooley-Tukey calcula uma transformada de comprimento $2^%d$ usando $%d$ borboletas por estágio em todos os estágios. Se %d transformadas independentes são processadas, encontre o número total de borboletas radix-2.", m, n/2, batch)
	ex := fmt.Sprintf("Uma transformada de comprimento $2^%d$ tem $%d$ estágios com $%d$ borboletas cada, dando %d por transformada e $%d \\times %d = %d$ no total.", m, m, n/2, m*(n/2), batch, m*(n/2), total)
	return mkProblem(cid, "fft_butterflies", kp, q, strconv.Itoa(total), ex, meta("butterflies", "contagem de operações", "uma borboleta emparelha duas entradas com um fator de rotação", "(m, contagem de operações)", "comprimento potência de dois com decimação radix-2", "m = 1 tem uma única borboleta por transformada"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

func genFFTKP2(cid string, kp int) generator.Problem {
	m := limit(2, 10)
	batch := limit(1, 40)
	n := 1 << m
	direct := n * n
	fft := (n / 2) * m
	savings := batch * (direct - fft)
	q := fmt.Sprintf("Para uma transformada de comprimento $2^%d$, a avaliação direta da DFT custa $N^2$ multiplicações complexas e a FFT radix-2 custa $(N/2)\\log_2 N$. Para %d transformadas, encontre o número total de multiplicações complexas economizadas ao usar a FFT em vez da DFT direta.", m, batch)
	ex := fmt.Sprintf("Aqui $N = %d$. O custo direto por transformada é $%d^2 = %d$ e o custo da FFT é $\\frac{%d}{2} \\times %d = %d$. A economia por transformada é $%d$, e ao longo de %d transformadas a economia total é $%d$.", n, n, direct, n, m, fft, direct-fft, batch, savings)
	return mkProblem(cid, "fft_mult_savings", kp, q, strconv.Itoa(savings), ex, meta("multiplications", "contagem de operações", "comparação da contagem de multiplicações complexas", "(m, contagem de operações)", "comprimento potência de dois com modelo de custo radix-2", "m = 2 dá economia igual ou pequena enquanto m maior aumenta a razão"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

func genFFTKP3(cid string, kp int) generator.Problem {
	m := limit(1, 10)
	batch := limit(1, 40)
	n := 1 << m
	total := batch * n * m
	q := fmt.Sprintf("Uma FFT radix-2 de Cooley-Tukey de comprimento $2^%d$ realiza $N\\log_2 N$ adições complexas no total porque cada uma das $N/2$ borboletas por estágio precisa de duas adições. Para %d transformadas, encontre o número total de adições complexas.", m, batch)
	ex := fmt.Sprintf("Com $N = %d$ e $\\log_2 N = %d$, uma transformada usa $%d \\times %d = %d$ adições complexas. Para %d transformadas o total é $%d$.", n, m, n, m, n*m, batch, total)
	return mkProblem(cid, "fft_additions", kp, q, strconv.Itoa(total), ex, meta("additions", "contagem de operações", "cada borboleta radix-2 usa duas adições complexas", "(m, contagem de operações)", "comprimento potência de dois com decomposição radix-2", "m = 1 tem duas adições por transformada"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

// 15. sigctrl.tr.parseval_energy

func genParsevalKP1(cid string, kp int) generator.Problem {
	n := pickInt([]int{2, 4, 5, 8, 10, 20})
	bins := limit(1, n)
	amp := limit(1, 30)
	val := float64(bins*amp*amp) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma transformada discreta de Fourier de $%d$ pontos tem magnitude $|X[k]| = %d$ em exatamente %d bins e zero em todos os outros bins. Usando a relação de Parseval, encontre a energia no domínio do tempo $\\sum_n |x[n]|^2$ arredondada para 2 casas decimais.", n, amp, bins)
	ex := fmt.Sprintf("A relação de Parseval dá $\\sum_n |x[n]|^2 = \\frac{1}{%d}\\sum_k |X[k]|^2 = \\frac{%d \\times %d^2}{%d} = %s$.", n, bins, amp, n, ans)
	return mkProblem(cid, "parseval_dft_bins", kp, q, ans, ex, meta("energy", "amostra^2", "a energia é invariante a menos da normalização 1/N da DFT", "(n, x[n]; k, X[k])", "sequência finita de N pontos com magnitudes de DFT especificadas", "um único bin unitário espalha a energia 1/N pelas amostras no tempo"), map[string]string{"N": strconv.Itoa(n), "bins": strconv.Itoa(bins), "amp": strconv.Itoa(amp)})
}

func genParsevalKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	val := float64(amp*amp) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sinal de tempo contínuo é $x(t) = %d e^{-%d|t|}$. Encontre sua energia total $\\int_{-\\infty}^{\\infty}|x(t)|^2\\,dt$ arredondada para 2 casas decimais; pelo teorema de Plancherel isso é igual à energia escalonada de sua transformada de Fourier.", amp, decay)
	ex := fmt.Sprintf("Integrando o sinal ao quadrado em ambas as caudas obtém-se $E = 2\\int_0^{\\infty} %d^2 e^{-%d t}\\,dt = \\frac{%d^2}{%d} = %s$.", amp, 2*decay, amp, decay, ans)
	return mkProblem(cid, "parseval_two_sided_exp", kp, q, ans, ex, meta("energy", "amplitude^2*tempo", "Plancherel relaciona a energia no tempo com a energia na frequência", "(t, x(t))", "exponencial bilateral absolutamente integrável", "decaimento maior concentra a energia perto da origem"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genParsevalKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	b := limit(1, 25)
	val := float64(amp*amp+b*b) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("Um sinal periódico de tempo discreto é $x[n] = %d\\cos(\\Omega n) + %d\\sin(\\Omega n)$ com $0 < \\Omega < \\pi$. Encontre sua potência média $\\lim_{N\\to\\infty}\\frac{1}{N}\\sum_{n=0}^{N-1}|x[n]|^2$ arredondada para 2 casas decimais.", amp, b)
	ex := fmt.Sprintf("Cosseno e seno na mesma frequência são ortogonais com valor quadrático médio $1/2$, então a potência média é $\\frac{%d^2}{2} + \\frac{%d^2}{2} = %s$.", amp, b, ans)
	return mkProblem(cid, "parseval_quadrature_power", kp, q, ans, ex, meta("power", "amplitude^2", "a potência quadrática média é igual à soma de Parseval das amplitudes espectrais ao quadrado", "(n, x[n])", "sinal trigonométrico periódico com fase em quadratura distinta", "um termo que se anula reduz pela metade a contribuição de potência"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 16. sigctrl.tr.laplace_roc

func genLaplaceROCKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 10)
	s0 := limit(0, 20)
	ans := fmt2(float64(amp) / float64(s0+decay))
	q := fmt.Sprintf("Um sinal causal é $x(t) = %d e^{-%d t}u(t)$, cuja transformada de Laplace bilateral tem região de convergência $\\mathrm{Re}(s) > -%d$. Encontre o valor da transformada $X(s)$ em $s = %d$ arredondado para 2 casas decimais.", amp, decay, decay, s0)
	ex := fmt.Sprintf("Na região de convergência $X(s) = \\frac{%d}{s + %d}$. Em $s = %d$ isso dá $\\frac{%d}{%d + %d} = %s$.", amp, decay, s0, amp, s0, decay, ans)
	return mkProblem(cid, "laplace_eval_real", kp, q, ans, ex, meta("sinal*tempo", "amplitude*tempo", "transformada de Laplace bilateral com Re(s) na ROC", "(t, x(t); s, X(s))", "exponencial causal com Re(s) > -decaimento", "aproximar-se da fronteira da ROC faz a transformada crescer sem limite"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "s0": strconv.Itoa(s0)})
}

func genLaplaceROCKP2(cid string, kp int) generator.Problem {
	ampA := limit(1, 20)
	ampB := limit(1, 20)
	a := limit(1, 15)
	b := limit(1, 15)
	ans := a + b
	q := fmt.Sprintf("Um sinal bilateral é $x(t) = %d e^{-%d t}u(t) + %d e^{%d t}u(-t)$. Encontre a largura de sua faixa de convergência no plano complexo $s$.", ampA, a, ampB, b)
	ex := fmt.Sprintf("O termo à direita converge para $\\mathrm{Re}(s) > -%d$ e o termo à esquerda converge para $\\mathrm{Re}(s) < %d$. A faixa tem largura $%d - (-%d) = %d$.", a, b, b, a, ans)
	return mkProblem(cid, "laplace_roc_width", kp, q, strconv.Itoa(ans), ex, meta("frequency", "taxa de decaimento", "o termo da esquerda define o limite superior e o termo da direita define o limite inferior", "(t, x(t); s, X(s))", "exponencial bilateral com faixa de convergência não vazia", "remover uma cauda torna a ROC um semiplano em vez de uma faixa"), map[string]string{"ampA": strconv.Itoa(ampA), "ampB": strconv.Itoa(ampB), "a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genLaplaceROCKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	decay := limit(1, 10)
	s0 := limit(0, 15)
	ans := fmt2(float64(amp) / float64((s0+decay)*(s0+decay)))
	q := fmt.Sprintf("Um sinal é $x(t) = %d e^{-%d t}u(t)$. Usando a propriedade de multiplicação por $t$ da transformada de Laplace, encontre a transformada de $t x(t)$ em $s = %d$ arredondada para 2 casas decimais.", amp, decay, s0)
	ex := fmt.Sprintf("Como $\\mathcal{L}\\{x(t)\\} = \\frac{%d}{s + %d}$ com ROC $\\mathrm{Re}(s) > -%d$, multiplicar por $t$ dá $-dX/ds = \\frac{%d}{(s + %d)^2}$. Em $s = %d$ o valor é $%s$.", amp, decay, decay, amp, decay, s0, ans)
	return mkProblem(cid, "laplace_t_mul", kp, q, ans, ex, meta("sinal*tempo", "amplitude*tempo^2", "multiplicação por t diferencia e nega a transformada", "(t, x(t); s, X(s))", "exponencial causal em sua região de convergência", "multiplicação por t eleva a ordem do polo em um"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "s0": strconv.Itoa(s0)})
}

// 17. sigctrl.tr.z_transform

func genZTransformKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	z0 := limit(2, 15)
	ans := fmt2(float64(amp) * float64(z0) / (float64(z0) - r))
	q := fmt.Sprintf("Uma sequência causal é $x[n] = %d r^n u[n]$ com $r = %s$, então sua transformada Z converge para $|z| > %s$. Encontre $X(z)$ em $z = %d$ arredondado para 2 casas decimais.", amp, rStr, rStr, z0)
	ex := fmt.Sprintf("A transformada é $X(z) = \\frac{%d}{1 - %s z^{-1}}$ em $|z| > %s$. Em $z = %d$ isso é igual a $\\frac{%d \\times %d}{%d - %s} = %s$.", amp, rStr, rStr, z0, amp, z0, z0, rStr, ans)
	return mkProblem(cid, "z_eval_real", kp, q, ans, ex, meta("unidades de amostra", "amplitude", "a transformada Z soma x[n] z^{-n} em sua ROC", "(n, x[n]; z, X(z))", "sequência geométrica causal com 0 < r < 1", "a avaliação fora da ROC ignora a região de convergência declarada"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr, "z0": strconv.Itoa(z0)})
}

func genZTransformKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	n := limit(2, 12)
	z0 := limit(2, 8)
	val := float64(amp) * (1.0 - math.Pow(float64(z0), -float64(n))) / (1.0 - 1.0/float64(z0))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma sequência finita de comprimento $%d$ é igual a $%d$ para $0 \\le n \\le %d$ e zero fora disso. Encontre o valor de sua transformada Z em $z = %d$ arredondado para 2 casas decimais.", n, amp, n-1, z0)
	ex := fmt.Sprintf("A soma geométrica finita dá $X(z) = %d\\frac{1 - z^{-%d}}{1 - z^{-1}}$. Em $z = %d$ isso é $%s$.", amp, n, z0, ans)
	return mkProblem(cid, "z_finite_eval", kp, q, ans, ex, meta("unidades de amostra", "amplitude", "a soma finita não tem restrição de convergência exceto z = 0", "(n, x[n]; z, X(z))", "sequência retangular finita de comprimento N", "à medida que N cresce com |z| > 1 o valor se aproxima de amp z/(z-1)"), map[string]string{"amp": strconv.Itoa(amp), "len": strconv.Itoa(n), "z0": strconv.Itoa(z0)})
}

func genZTransformKP3(cid string, kp int) generator.Problem {
	amp := limit(-10, 20)
	b := limit(-10, 20)
	z0 := limit(2, 10)
	val := float64(amp)/float64(z0) + float64(b)/float64(z0*z0)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma sequência finita é $x[n] = %d\\delta[n-1] + (%d)\\delta[n-2]$. Usando a propriedade de deslocamento temporal da transformada Z, encontre $X(z)$ em $z = %d$ arredondado para 2 casas decimais.", amp, b, z0)
	ex := fmt.Sprintf("A propriedade de atraso dá $X(z) = %d z^{-1} + (%d)z^{-2}$. Em $z = %d$ isso é $\\frac{%d}{%d} + \\frac{%d}{%d^2} = %s$.", amp, b, z0, amp, z0, b, z0, ans)
	return mkProblem(cid, "z_delay_eval", kp, q, ans, ex, meta("unidades de amostra", "amplitude", "um atraso de uma amostra multiplica a transformada por z^{-1}", "(n, x[n]; z, X(z))", "sequência finita com suporte em atrasos positivos", "em z = 1 a transformada se reduz à soma dos coeficientes"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b), "z0": strconv.Itoa(z0)})
}

// 18. sigctrl.tr.inverse_z

func genInverseZKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 8)
	p := limit(1, 4)
	q := p + limit(1, 4)
	n := limit(1, 5)
	ans := amp * (ipowInt(q, n) - ipowInt(p, n)) / (q - p)
	qstr := fmt.Sprintf("Uma sequência causal tem transformada Z $X(z) = \\frac{%d z}{(z - %d)(z - %d)}$ com região de convergência $|z| > %d$. Encontre o valor da sequência $x[%d]$.", amp, p, q, q, n)
	ex := fmt.Sprintf("Frações parciais dão $X(z) = \\frac{%d}{%d - %d}\\left(\\frac{z}{z - %d} - \\frac{z}{z - %d}\\right)$ para $|z| > %d$. Invertendo cada polo causal obtém-se $x[%d] = \\frac{%d}{%d - %d}(%d^{%d} - %d^{%d}) = %d$.", amp, q, p, q, p, q, n, amp, q, p, q, n, p, n, ans)
	return mkProblem(cid, "iz_two_causal_poles", kp, qstr, strconv.Itoa(ans), ex, meta("unidades de amostra", "amplitude", "ROC causal fora do polo externo dá exponenciais à direita", "(n, x[n]; z, X(z))", "transformada racional com dois polos reais simples", "polos iguais exigem a forma de polo repetido com fator n"), map[string]string{"amp": strconv.Itoa(amp), "p": strconv.Itoa(p), "q": strconv.Itoa(q), "N": strconv.Itoa(n)})
}

func genInverseZKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	n := limit(1, 8)
	val := float64(amp) * float64(n) * math.Pow(r, float64(n-1))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma sequência causal tem transformada Z $X(z) = \\frac{%d z}{(z - %s)^2}$ com região de convergência $|z| > %s$. Encontre o valor da sequência $x[%d]$ arredondado para 2 casas decimais.", amp, rStr, rStr, n)
	ex := fmt.Sprintf("Um par de polos causais repetidos dá $x[n] = %d n (%s)^{n-1}$ para $n \\ge 1$. Em $n = %d$ isso é $%d \\times %d \\times (%s)^{%d} = %s$.", amp, rStr, n, amp, n, rStr, n-1, ans)
	return mkProblem(cid, "iz_repeated_pole", kp, q, ans, ex, meta("unidades de amostra", "amplitude", "polo repetido contribui com um fator linear em n", "(n, x[n]; z, X(z))", "polo duplo causal dentro do círculo unitário", "n = 0 recupera o coeficiente principal amp"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr, "N": strconv.Itoa(n)})
}

func genInverseZKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 12)
	p := limit(1, 4)
	q := p + limit(1, 4)
	n := limit(2, 6)
	ans := amp * (ipowInt(p, n-1) - ipowInt(q, n-1)) / (p - q)
	qstr := fmt.Sprintf("Uma sequência causal tem transformada Z $X(z) = \\frac{%d}{(z - %d)(z - %d)}$ com região de convergência $|z| > %d$. Usando resíduos ou frações parciais, encontre $x[%d]$.", amp, p, q, q, n)
	ex := fmt.Sprintf("O coeficiente é a soma dos resíduos de $X(z)z^{%d}$: $x[%d] = \\frac{%d}{%d - %d}(%d^{%d} - %d^{%d}) = %d$.", n-1, n, amp, p, q, p, n-1, q, n-1, ans)
	return mkProblem(cid, "iz_residue_coeff", kp, qstr, strconv.Itoa(ans), ex, meta("unidades de amostra", "amplitude", "soma de resíduos sobre os polos dentro do contorno da ROC causal", "(n, x[n]; z, X(z))", "transformada racional com zero no infinito e dois polos simples", "uma transformada com três polos precisa de resíduos em cada polo envolvido"), map[string]string{"amp": strconv.Itoa(amp), "p": strconv.Itoa(p), "q": strconv.Itoa(q), "N": strconv.Itoa(n)})
}

// 19. sigctrl.tr.poles_zeros

func genPolesZerosKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 30)
	pole := limit(1, 12)
	w := limit(1, 15)
	val := float64(gain) / math.Sqrt(float64(pole*pole+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema passa-baixas de primeira ordem tem função de transferência $H(s) = \\frac{%d}{s + %d}$. Encontre a magnitude geométrica $|H(j\\omega)|$ em $\\omega = %d$ arredondada para 2 casas decimais.", gain, pole, w)
	ex := fmt.Sprintf("A magnitude é o ganho dividido pela distância de $j\\omega$ ao polo em $s = -%d$: $|H(j%d)| = \\frac{%d}{\\sqrt{%d^2 + %d^2}} = %s$.", pole, w, gain, pole, w, ans)
	return mkProblem(cid, "pz_first_order_mag", kp, q, ans, ex, meta("gain", "saída/entrada", "a magnitude é o ganho sobre a distância geométrica ao polo", "(ômega, H(j ômega))", "polo estável de primeira ordem no semiplano esquerdo", "baixa frequência se aproxima do ganho DC gain/pole"), map[string]string{"gain": strconv.Itoa(gain), "pole": strconv.Itoa(pole), "w": strconv.Itoa(w)})
}

func genPolesZerosKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 20)
	zero := limit(1, 12)
	pole := limit(1, 12)
	w := limit(1, 12)
	val := float64(gain) * math.Sqrt(float64(zero*zero+w*w)) / math.Sqrt(float64(pole*pole+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma rede de avanço tem função de transferência $H(s) = %d\\frac{s + %d}{s + %d}$. Encontre a magnitude geométrica $|H(j\\omega)|$ em $\\omega = %d$ arredondada para 2 casas decimais.", gain, zero, pole, w)
	ex := fmt.Sprintf("A magnitude é o ganho vezes a distância do zero ao ponto sobre a distância do polo ao ponto: $%d \\times \\frac{\\sqrt{%d^2 + %d^2}}{\\sqrt{%d^2 + %d^2}} = %s$.", gain, zero, w, pole, w, ans)
	return mkProblem(cid, "pz_lead_mag", kp, q, ans, ex, meta("gain", "saída/entrada", "a distância ao zero escala a magnitude e a distância ao polo a divide", "(ômega, H(j ômega))", "rede de avanço de fase mínima com zero e polo reais", "baixa frequência se aproxima de ganho*zero/polo e alta frequência se aproxima de ganho"), map[string]string{"gain": strconv.Itoa(gain), "zero": strconv.Itoa(zero), "pole": strconv.Itoa(pole), "w": strconv.Itoa(w)})
}

func genPolesZerosKP3(cid string, kp int) generator.Problem {
	gain := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	val := float64(gain) / (1.0 + r)
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro causal de tempo discreto é $H(z) = \\frac{%d}{1 - %s z^{-1}}$ com polo em $z = %s$. Encontre o módulo $|H(e^{j\\Omega})|$ na frequência normalizada $\\Omega = \\pi$ arredondado para 2 casas decimais.", gain, rStr, rStr)
	ex := fmt.Sprintf("Em $\\Omega = \\pi$ o ponto $z = e^{j\\pi} = -1$ está a uma distância $1 + %s$ do polo. Assim, $|H(-1)| = \\frac{%d}{1 + %s} = %s$.", rStr, gain, rStr, ans)
	return mkProblem(cid, "pz_discrete_pi_mag", kp, q, ans, ex, meta("gain", "saída/entrada", "distância geométrica no plano z", "(Omega, H(e^{j Omega}))", "polo real estável dentro do círculo unitário", "em Omega = 0 o módulo é ganho/(1 - r)"), map[string]string{"gain": strconv.Itoa(gain), "r": rStr})
}

// 20. sigctrl.tr.allpass_minphase

func genAllpassMinphaseKP1(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	n := limit(1, 8)
	val := (1.0 - a*a) * math.Pow(a, float64(n-1))
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema passa-tudo causal de primeira ordem é $H(z) = \\frac{z^{-1} - %s}{1 - %s z^{-1}}$ com região de convergência $|z| > %s$. Encontre a amostra da resposta ao impulso $h[%d]$ arredondada para 2 casas decimais.", aStr, aStr, aStr, n)
	ex := fmt.Sprintf("Reescrevendo, obtém-se $H(z) = -%s + \\frac{1 - %s^2}{1 - %s z^{-1}} z^{-1}$. Portanto, para $n \\ge 1$, $h[n] = (1 - %s^2)%s^{n-1}$. Em $n = %d$ isso é $%s$.", aStr, aStr, aStr, aStr, aStr, n, ans)
	return mkProblem(cid, "allpass_impulse", kp, q, ans, ex, meta("unidades de amostra", "dimensionless", "passa-tudo estável e causal A(z) = (z^{-1} - a)/(1 - a z^{-1})", "(n, h[n])", "coeficiente real com |a| < 1", "a = 0 resulta em um atraso de uma amostra"), map[string]string{"a": aStr, "N": strconv.Itoa(n)})
}

func genAllpassMinphaseKP2(cid string, kp int) generator.Problem {
	anum := limit(-80, 80)
	if anum == 0 {
		anum = 25
	}
	a := float64(anum) / 100.0
	aStr := fmtClean(a)
	val := (1.0 + a) / (1.0 - a)
	ans := fmt2(val)
	q := fmt.Sprintf("Um filtro passa-tudo de primeira ordem é $H(z) = \\frac{z^{-1} - %s}{1 - %s z^{-1}}$ com $|%s| < 1$. Encontre seu atraso de grupo na frequência normalizada $\\Omega = 0$ arredondado para 2 casas decimais.", aStr, aStr, aStr)
	ex := fmt.Sprintf("O atraso de grupo desta seção passa-tudo é $\\tau(\\Omega) = \\frac{1 - %s^2}{1 - 2%s\\cos\\Omega + %s^2}$. Em $\\Omega = 0$ isso simplifica para $\\frac{1 + %s}{1 - %s} = %s$.", aStr, aStr, aStr, aStr, aStr, ans)
	return mkProblem(cid, "allpass_group_delay_dc", kp, q, ans, ex, meta("samples", "tempo/amostra", "atraso de grupo positivo segue a convenção de sinal padrão", "(Omega, tau(Omega))", "seção passa-tudo de primeira ordem com coeficiente real estável", "a se aproximando de 1 faz o atraso de grupo divergir em DC"), map[string]string{"a": aStr})
}

func genAllpassMinphaseKP3(cid string, kp int) generator.Problem {
	zero := limit(2, 20)
	pnum := limit(1, 9)
	p := float64(pnum) / 10.0
	pStr := fmtClean(p)
	val := float64(zero-1) / (1.0 - p)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema de tempo discreto de fase não mínima tem função de transferência $H(z) = \\frac{1 - %d z^{-1}}{1 - %s z^{-1}}$. Sua substituição de fase mínima mantém a mesma resposta de módulo no círculo unitário. Encontre o ganho em DC do sistema de fase mínima em $z = 1$ arredondado para 2 casas decimais.", zero, pStr)
	ex := fmt.Sprintf("O zero em $z = %d$ fora do círculo unitário é refletido para $1/%d$ com fator de escala $%d$. O numerador de fase mínima é $%d(1 - \\frac{1}{%d}z^{-1})$, então o ganho em DC é $\\frac{%d - 1}{1 - %s} = %s$.", zero, zero, zero, zero, zero, zero, pStr, ans)
	return mkProblem(cid, "minphase_dc_gain", kp, q, ans, ex, meta("gain", "saída/entrada", "a reflexão de fase mínima mantém o módulo no círculo unitário", "(Omega, H(e^{j Omega}))", "um zero fora e um polo dentro", "um zero se aproximando do círculo unitário reduz a escala necessária"), map[string]string{"zero": strconv.Itoa(zero), "pole": pStr})
}
