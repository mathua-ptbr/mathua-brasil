package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. sigctrl.ss.realizations

func genRealizationsKP1(cid string, kp int) generator.Problem {
	decay := limit(1, 5)
	tT := limit(1, 10)
	x0 := limit(1, 50)
	val := float64(x0) * math.Exp(-float64(decay*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("Uma equação de estado escalar é $\\dot{x} = -%d x$ com estado inicial $x(0) = %d$. Usando a exponencial matricial $e^{At}$, encontre $x(%d)$ arredondado para 2 casas decimais.", decay, x0, tT)
	ex := fmt.Sprintf("Aqui $A = -%d$, então $e^{At} = e^{-%d t}$. Em $t = %d$ o estado é $%d e^{-%d} = %s$.", decay, decay, tT, x0, decay*tT, ans)
	return mkProblem(cid, "ss_scalar_decay", kp, q, ans, ex, meta("unidades de estado", "state", "transição de estado contínua x(t) = exp(At) x(0)", "(t, x(t))", "sistema linear escalar autônomo estável", "taxa de decaimento maior leva o estado a zero mais rápido"), map[string]string{"a": strconv.Itoa(decay), "T": strconv.Itoa(tT), "x0": strconv.Itoa(x0)})
}

func genRealizationsKP2(cid string, kp int) generator.Problem {
	x0 := limit(1, 50)
	w := limit(1, 10)
	tT := limit(1, 10)
	val := float64(x0) * math.Cos(float64(w*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("Um oscilador em espaço de estados tem $A = \\begin{pmatrix}0 & 1 \\\\ -%d^2 & 0\\end{pmatrix}$ e estado inicial $x(0) = [%d, 0]^T$. Encontre a primeira componente de estado $x_1(%d)$ arredondada para 2 casas decimais.", w, x0, tT)
	ex := fmt.Sprintf("A exponencial matricial deste oscilador é $\\begin{pmatrix}\\cos(%d t) & \\sin(%d t)/%d \\\\ -%d\\sin(%d t) & \\cos(%d t)\\end{pmatrix}$. Assim, $x_1(%d) = %d\\cos(%d \\times %d) = %s$.", w, w, w, w, w, w, tT, x0, w, tT, ans)
	return mkProblem(cid, "ss_oscillator_cos", kp, q, ans, ex, meta("unidades de estado", "state", "a matriz de estado harmônica rotaciona o plano de fase", "(t, x(t))", "oscilador linear sem amortecimento com velocidade inicial nula", "em t = 0 o valor é igual à posição inicial"), map[string]string{"x0": strconv.Itoa(x0), "w": strconv.Itoa(w), "T": strconv.Itoa(tT)})
}

func genRealizationsKP3(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	c := limit(1, 20)
	level := limit(1, 20)
	val := float64(c*b*level) / float64(a)
	ans := fmt2(val)
	q := fmt.Sprintf("Um modelo em espaço de estados é $\\dot{x} = -%d x + %d u$ com saída $y = %d x$. Para uma entrada constante $u = %d$, encontre a saída em regime permanente arredondada para 2 casas decimais.", a, b, c, level)
	ex := fmt.Sprintf("O regime permanente exige $\\dot{x} = 0$, então $x_{ss} = \\frac{%d \\times %d}{%d} = %s$. A saída é $y_{ss} = %d x_{ss} = %s$.", b, level, a, fmtClean(float64(b*level)/float64(a)), c, ans)
	return mkProblem(cid, "ss_dc_gain", kp, q, ans, ex, meta("unidades de saída", "amplitude de saída", "o regime permanente constante resolve 0 = Ax + Bu", "(t, x(t))", "equação de estado linear estável com entrada constante", "transmissão direta nula coloca toda a saída CC através do estado"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "u": strconv.Itoa(level)})
}

// 42. sigctrl.ss.similarity_canonical

func genSimilarityKP1(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	tr := a + d
	det := a*d - b*c
	ans := tr*tr - 2*det
	q := fmt.Sprintf("Uma matriz de estado $2 \\times 2$ é $A = \\begin{pmatrix}%d & %d \\\\ %d & %d\\end{pmatrix}$. Encontre o traço de $A^2$, que é invariante sob transformações de similaridade.", a, b, c, d)
	ex := fmt.Sprintf("Para qualquer matriz $2 \\times 2$, $\\operatorname{tr}(A^2) = (\\operatorname{tr} A)^2 - 2\\det A$. Aqui $\\operatorname{tr} A = %d$ e $\\det A = %d\\times%d - %d\\times%d = %d$, então $\\operatorname{tr}(A^2) = %d^2 - 2(%d) = %d$.", tr, a, d, b, c, det, tr, det, ans)
	return mkProblem(cid, "sim_trace_a2", kp, q, strconv.Itoa(ans), ex, meta("trace", "dimensionless", "o traço de A^2 é igual à soma dos autovalores ao quadrado", "(espaço de estados)", "matriz de estado real 2x2 sob similaridade", "uma matriz diagonal fornece a soma dos quadrados das entradas diagonais"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

func genSimilarityKP2(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	ans := -(a + d)
	q := fmt.Sprintf("Uma matriz de estado $2 \\times 2$ é $A = \\begin{pmatrix}%d & %d \\\\ %d & %d\\end{pmatrix}$. Encontre o coeficiente de $s$ no polinômio característico $\\det(sI - A)$.", a, b, c, d)
	ex := fmt.Sprintf("Para uma matriz $2 \\times 2$, $\\det(sI - A) = s^2 - (\\operatorname{tr} A)s + \\det A$. O coeficiente de $s$ é $-(%d + %d) = %d$.", a, d, ans)
	return mkProblem(cid, "sim_char_s_coeff", kp, q, strconv.Itoa(ans), ex, meta("coefficient", "coeficiente do polinômio", "o coeficiente de s é igual ao negativo do traço", "(espaço de estados)", "matriz de estado real 2x2", "traço nulo torna o polinômio característico par em s"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

func genSimilarityKP3(cid string, kp int) generator.Problem {
	a2 := limit(-5, 20)
	a1 := limit(-5, 20)
	a0 := limit(-5, 20)
	ans := -a2
	q := fmt.Sprintf("Uma realização canônica controlável de terceira ordem tem polinômio característico $s^3 + (%d)s^2 + (%d)s + (%d)$. Sua matriz de estado é a matriz companheira com uns na superdiagonal e coeficientes negativos na última linha. Encontre o traço dessa matriz de estado.", a2, a1, a0)
	ex := fmt.Sprintf("A matriz companheira tem entradas diagonais $0$, $0$ e $-(%d)$ porque o coeficiente de $s^2$ entra na última entrada diagonal. Logo, o traço é igual a $-(%d) = %d$, coincidindo com o invariante negativo da soma dos autovalores.", a2, a2, ans)
	return mkProblem(cid, "canon_companion_trace", kp, q, strconv.Itoa(ans), ex, meta("trace", "dimensionless", "a última linha da matriz companheira contém os coeficientes negativos do polinômio", "(espaço de estados)", "polinômio característico cúbico mônico com coeficientes reais", "o traço é sempre igual ao negativo do coeficiente quadrático para qualquer realização similar"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1), "a0": strconv.Itoa(a0)})
}

// 43. sigctrl.ss.controllability

func genControllabilityKP1(cid string, kp int) generator.Problem {
	b1 := pickNonZero(-9, 9)
	b2 := pickNonZero(-9, 9)
	l1 := limit(-5, 5)
	l2 := l1 + limit(1, 8)
	ans := b1 * b2 * (l2 - l1)
	q := fmt.Sprintf("Um sistema diagonal de dois estados tem $A = \\operatorname{diag}(%d, %d)$ e vetor de entrada $B = [%d, %d]^T$. Encontre o determinante da matriz de controlabilidade de Kalman $[B\\; AB]$.", l1, l2, b1, b2)
	ex := fmt.Sprintf("Aqui $AB = [%d \\times %d, %d \\times %d]^T$. O determinante da matriz de controlabilidade é $%d \\times %d \\times (%d - %d) = %d$.", l1, b1, l2, b2, b1, b2, l2, l1, ans)
	return mkProblem(cid, "ctl_diag_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "as colunas da matriz de controlabilidade são B, AB", "(espaço de estados)", "sistema diagonal com autovalores distintos e entradas de entrada não nulas", "uma entrada de entrada nula anula o determinante e perde um modo"), map[string]string{"b1": strconv.Itoa(b1), "b2": strconv.Itoa(b2), "l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2)})
}

func genControllabilityKP2(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	val := float64(b*b) / float64(2*a)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema de estado escalar tem $A = -%d$ e $B = %d$. Encontre a gramiana de controlabilidade de horizonte infinito $W_c = \\int_0^{\\infty}e^{At}B^2e^{At}\\,dt$ arredondada para 2 casas decimais.", a, b)
	ex := fmt.Sprintf("Como $e^{At} = e^{-%d t}$, $W_c = \\int_0^{\\infty}%d^2 e^{-%d t}\\,dt = \\frac{%d}{%d} = %s$.", a, b, 2*a, b*b, 2*a, ans)
	return mkProblem(cid, "ctl_gramian_scalar", kp, q, ans, ex, meta("estado^2*tempo", "gramian", "a gramiana mede a energia mínima de controle", "(espaço de estados)", "sistema escalar contínuo estável", "um ganho de entrada maior aumenta a gramiana quadraticamente"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genControllabilityKP3(cid string, kp int) generator.Problem {
	a := limit(-5, 8)
	b := limit(-5, 8)
	c := limit(-5, 8)
	p := pickNonZero(-6, 8)
	ans := p * (b - a - c*p)
	q := fmt.Sprintf("Um sistema de dois estados tem $A = \\begin{pmatrix}%d & %d \\\\ 0 & %d\\end{pmatrix}$ e $B = [1, %d]^T$. Encontre o determinante da matriz de controlabilidade de Kalman $[B\\; AB]$ para o teste de posto.", a, c, b, p)
	ex := fmt.Sprintf("Aqui $AB = [%d + (%d)(%d), %d \\times %d]^T$. O determinante é $1 \\times (%d)(%d) - (%d)(%d + (%d)(%d)) = %d$.", a, c, p, b, p, b, p, p, a, c, p, ans)
	return mkProblem(cid, "ctl_triangular_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "a matriz de controlabilidade é [B, AB]", "(espaço de estados)", "matriz de estado triangular superior com vetor de entrada [1, p]^T", "um determinante nulo significa que o par falha no teste de posto"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "p": strconv.Itoa(p)})
}

// 44. sigctrl.ss.observability

func genObservabilityKP1(cid string, kp int) generator.Problem {
	c1 := pickNonZero(-9, 9)
	c2 := pickNonZero(-9, 9)
	l1 := limit(-5, 5)
	l2 := l1 + limit(1, 8)
	ans := c1 * c2 * (l2 - l1)
	q := fmt.Sprintf("Um sistema diagonal de dois estados tem $A = \\operatorname{diag}(%d, %d)$ e linha de saída $C = [%d, %d]$. Encontre o determinante da matriz de observabilidade $[C; CA]$ usada no teste de posto de observabilidade.", l1, l2, c1, c2)
	ex := fmt.Sprintf("As duas linhas da matriz de observabilidade são $[%d, %d]$ e $[%d \\times %d, %d \\times %d]$. Seu determinante é $%d \\times %d \\times (%d - %d) = %d$.", c1, c2, c1, l1, c2, l2, c1, c2, l2, l1, ans)
	return mkProblem(cid, "obs_diag_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "as linhas da matriz de observabilidade são C e CA", "(espaço de estados)", "sistema diagonal com autovalores distintos e entradas de saída não nulas", "uma entrada de saída nula torna um modo não observável"), map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2)})
}

func genObservabilityKP2(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	c := limit(1, 20)
	val := float64(c*c) / float64(2*a)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema de estado escalar tem $A = -%d$ e saída $y = %d x$. Encontre a gramiana de observabilidade $W_o = \\int_0^{\\infty}e^{A^T t}C^T C e^{At}\\,dt$ arredondada para 2 casas decimais.", a, c)
	ex := fmt.Sprintf("Com $A = -%d$ e $C = %d$, o integrando é $%d^2 e^{-%d t}$. Integrando, obtém-se $\\frac{%d}{%d} = %s$.", a, c, c, 2*a, c*c, 2*a, ans)
	return mkProblem(cid, "obs_gramian_scalar", kp, q, ans, ex, meta("estado^2*tempo", "gramian", "o gramiano de observabilidade é dual ao gramiano de controlabilidade", "(espaço de estados)", "sistema escalar contínuo estável", "um ganho de saída maior melhora a observabilidade quadraticamente"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c)})
}

func genObservabilityKP3(cid string, kp int) generator.Problem {
	a := limit(-5, 8)
	b := limit(-5, 8)
	c := limit(-5, 8)
	p := limit(-5, 8)
	qval := pickNonZero(-6, 8)
	ans := qval * (p*(b-a) - qval*c)
	q := fmt.Sprintf("Um sistema de dois estados tem $A = \\begin{pmatrix}%d & 0 \\\\ %d & %d\\end{pmatrix}$ e linha de saída $C = [%d, %d]$. Encontre o determinante da matriz de observabilidade $[C; CA]$ para o teste de posto de observabilidade.", a, c, b, p, qval)
	ex := fmt.Sprintf("Aqui $CA = [%d \\times %d + %d \\times %d, %d \\times %d]$. O determinante da matriz de observabilidade de duas linhas é $%d \\times %d \\times (%d - %d) - %d \\times %d \\times %d = %d$.", p, a, qval, c, qval, b, p, qval, b, a, qval, qval, c, ans)
	return mkProblem(cid, "obs_triangular_det", kp, q, strconv.Itoa(ans), ex, meta("determinant", "dimensionless", "a matriz de observabilidade empilha C e CA", "(espaço de estados)", "matriz de estados triangular inferior com dois pesos de saída", "determinante nulo significa que existe um modo não observável"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "p": strconv.Itoa(p), "q": strconv.Itoa(qval)})
}

// 45. sigctrl.ss.kalman_decomp

func genKalmanDecompKP1(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := a + limit(1, 10)
	m := limit(1, 4)
	k := m + limit(1, 4)
	l := limit(1, 4)
	ans := k - m + l
	q := fmt.Sprintf("Uma função de transferência tem a forma fatorada $H(s) = \\frac{(s + %d)^%d}{(s + %d)^%d(s + %d)^%d}$ com números positivos distintos %d e %d. Após cancelar fatores comuns, encontre a ordem de uma realização minimal.", a, m, a, k, b, l, a, b)
	ex := fmt.Sprintf("O fator comum $(s + %d)$ cancela, deixando $(s + %d)^{%d}$ no denominador mais $(s + %d)^{%d}$. A ordem minimal é $(%d - %d) + %d = %d$.", a, a, k-m, b, l, k, m, l, ans)
	return mkProblem(cid, "kd_pole_cancel_order", kp, q, strconv.Itoa(ans), ex, meta("states", "order", "a ordem minimal conta os fatores do denominador não cancelados", "(s, H(s))", "função de transferência racional escalar com fatores reais repetidos", "remover todos os fatores canceláveis resulta no grau de McMillan"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "m": strconv.Itoa(m), "k": strconv.Itoa(k), "l": strconv.Itoa(l)})
}

func genKalmanDecompKP2(cid string, kp int) generator.Problem {
	n := limit(2, 12)
	r := limit(1, n-1)
	ans := n - r
	q := fmt.Sprintf("Um sistema linear tem dimensão de estado $n = %d$ e posto da matriz de observabilidade $r = %d$. Encontre a dimensão do subespaço não observável em sua decomposição de Kalman.", n, r)
	ex := fmt.Sprintf("A matriz de observabilidade mapeia o espaço de estados para o histórico de saídas. Seu núcleo tem dimensão $n - r = %d - %d = %d$, que é o subespaço não observável.", n, r, ans)
	return mkProblem(cid, "kd_unobs_dim", kp, q, strconv.Itoa(ans), ex, meta("states", "count", "o subespaço não observável é o núcleo da matriz de observabilidade", "(espaço de estados)", "sistema linear de dimensão finita com dimensão de estado n", "posto de observabilidade completo r = n deixa zero estados não observáveis"), map[string]string{"n": strconv.Itoa(n), "r": strconv.Itoa(r)})
}

func genKalmanDecompKP3(cid string, kp int) generator.Problem {
	b1 := limit(-3, 3)
	b2 := limit(-3, 3)
	b3 := limit(-3, 3)
	b4 := limit(-3, 3)
	c1 := limit(-3, 3)
	c2 := limit(-3, 3)
	c3 := limit(-3, 3)
	c4 := limit(-3, 3)
	count := 0
	if b1 != 0 && c1 != 0 {
		count++
	}
	if b2 != 0 && c2 != 0 {
		count++
	}
	if b3 != 0 && c3 != 0 {
		count++
	}
	if b4 != 0 && c4 != 0 {
		count++
	}
	q := fmt.Sprintf("Uma realização diagonal de quatro estados tem $A = \\operatorname{diag}(-1, -2, -3, -4)$, vetor de entrada $B = [%d, %d, %d, %d]^T$ e linha de saída $C = [%d, %d, %d, %d]$. Encontre a ordem de sua realização minimal.", b1, b2, b3, b4, c1, c2, c3, c4)
	ex := fmt.Sprintf("Cada modo diagonal $i$ aparece na função de transferência apenas quando tanto $b_i$ quanto $c_i$ são não nulos. Os modos 1 a 4 têm produtos %d, %d, %d e %d, então a ordem minimal é %d.", b1*c1, b2*c2, b3*c3, b4*c4, count)
	return mkProblem(cid, "kd_diag_minimal_modes", kp, q, strconv.Itoa(count), ex, meta("states", "order", "a ordem minimal conta os modos controláveis e observáveis", "(espaço de estados)", "realização diagonal com polos distintos e entrada e saída escalares", "um modo com entrada nula ou saída nula desaparece da função de transferência"), map[string]string{"b1": strconv.Itoa(b1), "b2": strconv.Itoa(b2), "b3": strconv.Itoa(b3), "b4": strconv.Itoa(b4), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "c3": strconv.Itoa(c3), "c4": strconv.Itoa(c4)})
}

// 46. sigctrl.ss.pole_placement

func genPolePlacementKP1(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	b := limit(1, 10)
	p := a + limit(1, 15)
	val := float64(p-a) / float64(b)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema escalar de estados é $\\dot{x} = -%d x + %d u$ com realimentação de estados $u = -k x$. Encontre o ganho de realimentação $k$ que posiciona o polo de malha fechada em $s = -%d$ arredondado para 2 casas decimais.", a, b, p)
	ex := fmt.Sprintf("O polo de malha fechada satisfaz $-(%d + %d k) = -%d$. Resolvendo, obtém-se $k = \\frac{%d - %d}{%d} = %s$.", a, b, p, p, a, b, ans)
	return mkProblem(cid, "pp_scalar_gain", kp, q, ans, ex, meta("gain", "entrada/estado", "a realimentação de estados usa u = -k x", "(t, x(t))", "sistema contínuo escalar controlável", "o posicionamento de polos exige um ganho de entrada b não nulo"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "p": strconv.Itoa(p)})
}

func genPolePlacementKP2(cid string, kp int) generator.Problem {
	a0 := limit(1, 20)
	a1 := limit(1, 20)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	ans := p1*p2 - a0
	q := fmt.Sprintf("Um sistema canônico controlável tem $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ e $B = [0, 1]^T$. A realimentação de estados $u = -k_1 x_1 - k_2 x_2$ deve posicionar os polos de malha fechada em $s = -%d$ e $s = -%d$. Encontre $k_1$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("O polinômio característico desejado é $(s + %d)(s + %d) = s^2 + %ds + %d$. Igualando o termo constante a $%d + k_1$, obtém-se $k_1 = %d - %d = %d$.", p1, p2, p1+p2, p1*p2, a0, p1*p2, a0, ans)
	return mkProblem(cid, "pp_companion_k1", kp, q, strconv.Itoa(ans), ex, meta("gain", "entrada/estado", "a realimentação de estados subtrai K da última linha da forma companheira", "(espaço de estados)", "par companheiro controlável com polos reais estáveis desejados", "definir os polos desejados como os valores de malha aberta retorna k1 e k2 a zero"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

func genPolePlacementKP3(cid string, kp int) generator.Problem {
	a0 := limit(1, 20)
	a1 := limit(1, 20)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	ans := p1 + p2 - a1
	q := fmt.Sprintf("Um sistema canônico controlável tem $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ e $B = [0, 1]^T$. A realimentação de estados $u = -k_1 x_1 - k_2 x_2$ deve posicionar os polos de malha fechada em $s = -%d$ e $s = -%d$. Encontre $k_2$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("O polinômio característico desejado é $s^2 + %ds + %d$. Igualando o coeficiente linear a $%d + k_2$, obtemos $k_2 = %d - %d = %d$.", p1+p2, p1*p2, a1, p1+p2, a1, ans)
	return mkProblem(cid, "pp_companion_k2", kp, q, strconv.Itoa(ans), ex, meta("gain", "entrada/estado", "a realimentação de estados desloca o traço da matriz companheira em k2", "(espaço de estados)", "par companheiro controlável com polos reais estáveis desejados", "uma soma de decaimento desejada maior aumenta k2"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

// 47. sigctrl.ss.luenberger_observer

func genLuenbergerKP1(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	c := limit(1, 10)
	p := a + limit(1, 15)
	val := float64(p-a) / float64(c)
	ans := fmt2(val)
	q := fmt.Sprintf("Uma planta escalar tem $\\dot{x} = -%d x + b u$ e medição $y = %d x$. Um observador de Luenberger usa ganho $L = l$. Encontre $l$ para que o polo do erro de estimação esteja em $s = -%d$, arredondado para 2 casas decimais.", a, c, p)
	ex := fmt.Sprintf("A dinâmica do erro tem taxa $-(%d + %d l)$. Igualando $%d + %d l = %d$, obtemos $l = \\frac{%d - %d}{%d} = %s$.", a, c, a, c, p, p, a, c, ans)
	return mkProblem(cid, "obs_scalar_gain", kp, q, ans, ex, meta("gain", "correção do observador", "a dinâmica do erro é A - LC", "(espaço de estados)", "planta escalar observável com ganho de saída não nulo", "um polo de erro mais rápido exige um ganho de observador maior"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c), "p": strconv.Itoa(p)})
}

func genLuenbergerKP2(cid string, kp int) generator.Problem {
	e0 := limit(1, 50)
	lam := limit(1, 6)
	tT := limit(1, 6)
	val := float64(e0) * math.Exp(-float64(lam*tT))
	ans := fmt2(val)
	q := fmt.Sprintf("Um observador de Luenberger tem erro de estimação inicial %d e taxa de decaimento do erro de %d por segundo. Encontre a magnitude do erro no instante %d s, arredondada para 2 casas decimais.", e0, lam, tT)
	ex := fmt.Sprintf("O erro de estimação evolui como $e(t) = %d e^{-%d t}$. Em $t = %d$ s, isso dá $%d e^{-%d} = %s$.", e0, lam, tT, e0, lam*tT, ans)
	return mkProblem(cid, "obs_error_decay", kp, q, ans, ex, meta("unidades de estado", "erro de estimação", "o erro do observador decai exponencialmente quando A - LC é estável", "(t, e(t))", "dinâmica estável do erro do observador com taxa escalar desacoplada", "um decaimento mais rápido reduz o erro em direção a zero mais cedo"), map[string]string{"e0": strconv.Itoa(e0), "lam": strconv.Itoa(lam), "T": strconv.Itoa(tT)})
}

func genLuenbergerKP3(cid string, kp int) generator.Problem {
	a0 := limit(1, 15)
	a1 := limit(1, 15)
	p1 := limit(1, 10)
	p2 := limit(1, 10)
	l1 := p1 + p2 - a1
	ans := p1*p2 - a0 - l1*a1
	q := fmt.Sprintf("Uma planta companheira tem $A = \\begin{pmatrix}0 & 1 \\\\ -%d & -%d\\end{pmatrix}$ e $C = [1, 0]$. Um observador de Luenberger com ganho $L = [l_1, l_2]^T$ deve posicionar os polos do erro em $s = -%d$ e $s = -%d$. Encontre $l_2$.", a0, a1, p1, p2)
	ex := fmt.Sprintf("O polinômio característico do erro é $s^2 + (%d + l_1)s + l_1 \\times %d + %d + l_2$. Igualando, obtemos $l_1 = %d + %d - %d = %d$, então $l_2 = %d \\times %d - %d - %d \\times %d = %d$.", a1, a1, a0, p1, p2, a1, l1, p1, p2, a0, l1, a1, ans)
	return mkProblem(cid, "obs_companion_l2", kp, q, strconv.Itoa(ans), ex, meta("gain", "correção do observador", "o ganho do observador posiciona os polos de A - LC", "(espaço de estados)", "planta companheira observável com medição no primeiro estado", "um observador com polos nos polos da planta reduz a correção a zero"), map[string]string{"a0": strconv.Itoa(a0), "a1": strconv.Itoa(a1), "p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2)})
}

// 48. sigctrl.ss.separation_principle

func genSeparationKP1(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	ans := -(p1 + p2 + q1 + q2)
	q := fmt.Sprintf("Pelo princípio da separação, a realimentação de estados posiciona os polos do controlador em $s = -%d$ e $s = -%d$, enquanto um observador posiciona os polos do erro de estimação em $s = -%d$ e $s = -%d$. Encontre a soma de todos os quatro autovalores de malha fechada.", p1, p2, q1, q2)
	ex := fmt.Sprintf("O polinômio característico combinado é o produto $(s + %d)(s + %d)(s + %d)(s + %d)$. Seus autovalores são $- %d$, $- %d$, $- %d$ e $- %d$, cuja soma é $%d$.", p1, p2, q1, q2, p1, p2, q1, q2, ans)
	return mkProblem(cid, "sep_pole_sum", kp, q, strconv.Itoa(ans), ex, meta("soma dos autovalores", "1/s", "os autovalores são os opostos das taxas de decaimento listadas", "(espaço de estados)", "controlador e observador projetados independentemente para a mesma planta", "o espectro combinado é a união dos espectros do controlador e do observador"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genSeparationKP2(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	minRate := p1
	if p2 < minRate {
		minRate = p2
	}
	if q1 < minRate {
		minRate = q1
	}
	if q2 < minRate {
		minRate = q2
	}
	q := fmt.Sprintf("Um controlador por realimentação de saída posiciona os polos de realimentação de estados em $s = -%d$ e $s = -%d$ e os polos do observador em $s = -%d$ e $s = -%d$. Encontre a menor distância em 1/s de qualquer autovalor combinado de malha fechada ao eixo imaginário.", p1, p2, q1, q2)
	ex := fmt.Sprintf("Os polos combinados são a união dos dois conjuntos pelo princípio da separação. A menor taxa de decaimento entre %d, %d, %d e %d é %d, dando distância %d do eixo imaginário.", p1, p2, q1, q2, minRate, minRate)
	return mkProblem(cid, "sep_margin_min", kp, q, strconv.Itoa(minRate), ex, meta("1/s", "taxa de decaimento", "a distância ao eixo imaginário é a menor magnitude de polo", "(espaço de estados)", "espectros estáveis de controlador e observador projetados separadamente", "o polo mais lento determina a taxa de acomodação assintótica"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genSeparationKP3(cid string, kp int) generator.Problem {
	p1 := limit(1, 15)
	p2 := limit(1, 15)
	q1 := limit(1, 15)
	q2 := limit(1, 15)
	ans := p1 * p2 * q1 * q2
	q := fmt.Sprintf("Um sistema por realimentação de saída combina polos de realimentação de estados em $s = -%d$ e $s = -%d$ com polos do observador em $s = -%d$ e $s = -%d$. Encontre o termo constante do polinômio característico combinado de quarta ordem.", p1, p2, q1, q2)
	ex := fmt.Sprintf("O polinômio combinado é $(s + %d)(s + %d)(s + %d)(s + %d)$. Seu termo constante é o produto $%d \\times %d \\times %d \\times %d = %d$.", p1, p2, q1, q2, p1, p2, q1, q2, ans)
	return mkProblem(cid, "sep_char_constant", kp, q, strconv.Itoa(ans), ex, meta("termo constante", "1/s^4", "termo constante é igual ao produto dos módulos dos polos", "(espaço de estados)", "realimentação de saída com polos do controlador e do observador posicionados independentemente", "todos os polos no eixo imaginário tornam o termo constante nulo"), map[string]string{"p1": strconv.Itoa(p1), "p2": strconv.Itoa(p2), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

// 49. sigctrl.ss.lyapunov_control

func genLyapunovKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	q := limit(1, 30)
	val := float64(q) / float64(2*a)
	ans := fmt2(val)
	qstr := fmt.Sprintf("Um sistema escalar estável tem $A = -%d$. Resolva a equação de Lyapunov contínua $A^T P + P A = -Q$ para $P$ quando $Q = %d > 0$, arredondado para 2 casas decimais.", a, q)
	ex := fmt.Sprintf("Com grandezas escalares, $-2 \\times %d P = -%d$, logo $P = \\frac{%d}{2 \\times %d} = %s$.", a, q, q, a, ans)
	return mkProblem(cid, "lyap_scalar_p", kp, qstr, ans, ex, meta("matriz solução", "estado^2", "P positiva definida certifica estabilidade assintótica", "(espaço de estados)", "sistema escalar contínuo estável com Q positivo", "Q maior ou amortecimento mais fraco aumenta a solução de Lyapunov P"), map[string]string{"a": strconv.Itoa(a), "q": strconv.Itoa(q)})
}

func genLyapunovKP2(cid string, kp int) generator.Problem {
	a := limit(1, 15)
	b := limit(1, 15)
	q1 := limit(1, 20)
	q2 := limit(1, 20)
	val := float64(q1)/float64(2*a) + float64(q2)/float64(2*b)
	ans := fmt2(val)
	q := fmt.Sprintf("Um sistema diagonal estável tem $A = \\operatorname{diag}(-%d, -%d)$ e $Q = \\operatorname{diag}(%d, %d)$ em $A^T P + P A = -Q$. Encontre o traço da matriz solução simétrica $P$ arredondado para 2 casas decimais.", a, b, q1, q2)
	ex := fmt.Sprintf("As entradas diagonais resolvem $P_{11} = \\frac{%d}{2 \\times %d}$ e $P_{22} = \\frac{%d}{2 \\times %d}$. A soma delas é $%s$.", q1, a, q2, b, ans)
	return mkProblem(cid, "lyap_diag_trace", kp, q, ans, ex, meta("matriz solução", "estado^2", "P é simétrica e positiva definida para A diagonal estável", "(espaço de estados)", "sistema de dois estados desacoplado e estável com Q diagonal", "um modo com peso q nulo deixa sua entrada diagonal nula"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "q1": strconv.Itoa(q1), "q2": strconv.Itoa(q2)})
}

func genLyapunovKP3(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	q := limit(1, 40)
	val := float64(q) / (1.0 - a*a)
	ans := fmt2(val)
	qstr := fmt.Sprintf("Um sistema escalar de tempo discreto tem $A = %s$ com $|A| < 1$. Resolva a equação de Lyapunov discreta $A P A^T - P = -Q$ para $P$ quando $Q = %d > 0$, arredondado para 2 casas decimais.", aStr, q)
	ex := fmt.Sprintf("A equação escalar fornece $(%s^2 - 1)P = -%d$, logo $P = \\frac{%d}{1 - %s^2} = %s$.", aStr, q, q, aStr, ans)
	return mkProblem(cid, "lyap_discrete_p", kp, qstr, ans, ex, meta("matriz solução", "estado^2", "a equação de Lyapunov discreta usa A P A^T - P = -Q", "(espaço de estados)", "sistema escalar de tempo discreto estável com |A| < 1", "A se aproximando de um faz a solução P divergir"), map[string]string{"a": aStr, "q": strconv.Itoa(q)})
}

// 50. sigctrl.ss.kalman_hinf

func genKalmanHinfKP1(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := limit(1, 10)
	q := limit(1, 20)
	r := limit(1, 20)
	val := (float64(r) / float64(b*b)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(b*b*q)/float64(r)))
	ans := fmt2(val)
	qstr := fmt.Sprintf("Um problema LQR escalar de tempo contínuo tem $A = -%d$, $B = %d$, peso de estado $Q = %d$ e peso de controle $R = %d$. Resolva a equação de Riccati algébrica escalar $-2 \\times %d P - \\frac{%d^2}{%d}P^2 + %d = 0$ para sua solução positiva $P$ arredondada para 2 casas decimais.", a, b, q, r, a, b, r, q)
	ex := fmt.Sprintf("A raiz positiva é $P = \\frac{R}{B^2}\\left(-A + \\sqrt{A^2 + \\frac{B^2 Q}{R}}\\right) = \\frac{%d}{%d}\\left(%d + \\sqrt{%d + \\frac{%d \\times %d}{%d}}\\right) = %s$.", r, b*b, a, a*a, b*b, q, r, ans)
	return mkProblem(cid, "hinf_care_scalar", kp, qstr, ans, ex, meta("solução de Riccati", "peso do custo futuro", "solução estabilizante positiva da equação de Riccati algébrica", "(espaço de estados)", "LQR escalar com pesos de estado e controle positivos", "aumentar o peso de controle R diminui a solução de Riccati"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

func genKalmanHinfKP2(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	c := limit(1, 10)
	q := limit(1, 20)
	r := limit(1, 20)
	val := (float64(r) / float64(c*c)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(c*c*q)/float64(r)))
	ans := fmt2(val)
	qstr := fmt.Sprintf("Um filtro de Kalman-Bucy escalar de tempo contínuo tem planta $A = -%d$, ganho de medição $C = %d$, intensidade de ruído de processo $Q = %d$ e intensidade de ruído de medição $R = %d$. Resolva a equação de Riccati de regime permanente $-2 \\times %d P - \\frac{%d^2}{%d}P^2 + %d = 0$ para a variância do erro de estimação $P$ arredondada para 2 casas decimais.", a, c, q, r, a, c, r, q)
	ex := fmt.Sprintf("A variância positiva de regime permanente é $P = \\frac{R}{C^2}\\left(-A + \\sqrt{A^2 + \\frac{C^2 Q}{R}}\\right) = \\frac{%d}{%d}\\left(%d + \\sqrt{%d + \\frac{%d \\times %d}{%d}}\\right) = %s$.", r, c*c, a, a*a, c*c, q, r, ans)
	return mkProblem(cid, "hinf_kalman_var", kp, qstr, ans, ex, meta("variance", "estado^2", "a variância do erro de estimação em regime permanente resolve a equação de Riccati do filtro", "(espaço de estados)", "planta linear gaussiana com ruído branco de processo e de medição", "ruído de medição R menor diminui a variância do erro"), map[string]string{"a": strconv.Itoa(a), "c": strconv.Itoa(c), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

func genKalmanHinfKP3(cid string, kp int) generator.Problem {
	ms10 := limit(11, 50)
	ms := float64(ms10) / 10.0
	msStr := fmtClean(ms)
	val := 1.0 / ms
	ans := fmt2(val)
	q := fmt.Sprintf("Um laço de realimentação tem magnitude de sensibilidade de pico $M_s = %s$. Pela condição de robustez do pequeno ganho, encontre a maior norma de incerteza multiplicativa que garante estabilidade robusta, arredondada para 2 casas decimais.", msStr)
	ex := fmt.Sprintf("A estabilidade robusta exige que a norma da incerteza fique abaixo de $1/M_s$, então o limite é $1/%s = %s$.", msStr, ans)
	return mkProblem(cid, "hinf_uncertainty_limit", kp, q, ans, ex, meta("gain", "dimensionless", "o teorema do pequeno ganho limita a incerteza pelo recíproco do ganho de malha fechada", "(ômega, M_s)", "malha nominal estável com sensibilidade de pico limitada", "uma sensibilidade de pico maior permite menos incerteza de modelo"), map[string]string{"Ms": msStr})
}
