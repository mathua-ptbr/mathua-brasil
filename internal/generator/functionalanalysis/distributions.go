package functionalanalysis

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.distributions_sobolev.test_functions ----

func genTestFunctions(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(0, 40)
		b := a + limit(1, 25)
		ans := b - a
		q := fmt.Sprintf("Uma função teste em $C_c^\\infty(\\mathbb{R})$ tem suporte no intervalo compacto $[a,b]$ com $a=%d$ e $b=%d$. Calcule o comprimento de seu intervalo de suporte.", a, b)
		ex := fmt.Sprintf("O comprimento do intervalo é $b-a=%d-%d=%d$.", b, a, ans)
		return mkProblem("tf_support_length", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		a := limit(1, 8)
		b := limit(1, 8)
		e := limit(1, 6)
		ans := 4 * a * b * e * e
		q := fmt.Sprintf("Uma caixa de suporte de suavizador $[-a,a]\\times[-b,b]$ tem $a=%d$ e $b=%d$; ela é reescalada pelo fator $e=%d$ no plano. Calcule a área da caixa de suporte reescalada $[-e a,e a]\\times[-e b,e b]$.", a, b, e)
		ex := fmt.Sprintf("As meias-larguras reescaladas são $e a=%d$ e $e b=%d$, então a área da caixa é $(2e a)(2e b)=4\\cdot %d\\cdot %d\\cdot %d^2=%d$.", e*a, e*b, a, b, e, ans)
		return mkProblem("tf_mollifier_volume", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "e": e})
	default:
		e := limit(2, 5)
		n := limit(2, 3)
		k := limit(1, 20)
		peak := k * ipow(e, n)
		ans := peak / ipow(e, n)
		q := fmt.Sprintf("Em $\\mathbb{R}^n$ com $n=%d$ um suavizador tem pico não escalado $A=%d$ na origem e é reescalado pelo fator $e=%d$ como $\\eta_e(x)=e^{-n}\\eta(x/e)$. Calcule seu novo pico na origem.", n, peak, e)
		ex := fmt.Sprintf("O reescalonamento multiplica o pico por $e^{-n}$, então o novo pico é $A/e^n=%d/%d^%d=%d$.", peak, e, n, ans)
		return mkProblem("tf_mollifier_peak", kp, q, fmt.Sprint(ans), ex, map[string]int{"peak": peak, "e": e, "n": n})
	}
}

// ---- fa.distributions_sobolev.distributions ----

func genDistributions(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 9)
		b := limit(1, 9)
		c := limit(-10, 10)
		ans := a*c + b*(1+c)
		q := fmt.Sprintf("A distribuição $T=a\\delta_0+b\\delta_1$ tem $a=%d$ e $b=%d$. Calcule $T$ na função teste $\\phi(x)=x^2+c$ com $c=%d$.", a, b, c)
		ex := fmt.Sprintf("A avaliação dá $T(\\phi)=a\\phi(0)+b\\phi(1)=%d\\cdot %d+%d(1+%d)=%d$.", a, c, b, c, ans)
		return mkProblem("dist_linear_combination_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		k1 := limit(0, 20)
		k2 := limit(0, 20)
		ans := k1 + k2
		q := fmt.Sprintf("Em $\\mathbb{R}^2$ uma derivada parcial da distribuição de Dirac tem multi-índice $(k_1,k_2)=(%d,%d)$. Calcule a ordem da derivada distribucional resultante $D^{(k_1,k_2)}\\delta$.", k1, k2)
		ex := fmt.Sprintf("Cada derivada parcial aumenta a ordem da distribuição em um, então a ordem total é $k_1+k_2=%d+%d=%d$.", k1, k2, ans)
		return mkProblem("dist_multiindex_order", kp, q, fmt.Sprint(ans), ex, map[string]int{"k1": k1, "k2": k2})
	default:
		a := limit(-8, 8)
		b := limit(-12, 12)
		c := limit(-12, 12)
		ans := -b
		q := fmt.Sprintf("Calcule a distribuição $\\delta'$ na função teste $\\phi(x)=a x^2+b x+c$ com $a=%d$, $b=%d$ e $c=%d$.", a, b, c)
		ex := fmt.Sprintf("Por definição $\\langle \\delta',\\phi\\rangle=-\\phi'(0)$. Aqui $\\phi'(x)=2a x+b$ com $a=%d$, então $\\phi'(0)=%d$ e o valor é $-(%d)=%d$.", a, b, b, ans)
		return mkProblem("dist_delta_prime_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.distributions_sobolev.distributional_derivative ----

func genDistributionalDerivative(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := a*a + b*a + c
		q := fmt.Sprintf("A derivada da função de Heaviside deslocada $H(x-a)$ é $\\delta_a$. Para $a=%d$ calcule essa derivada distribucional em $\\phi(x)=x^2+b x+c$ com $b=%d$ e $c=%d$.", a, b, c)
		ex := fmt.Sprintf("A derivada atua por avaliação em $x=a$, então $\\phi(a)=a^2+b a+c=%d^2+%d\\cdot %d+%d=%d$.", a, b, a, c, ans)
		return mkProblem("dd_step_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := 2 * c
		q := fmt.Sprintf("A segunda derivada distribucional de $|x|$ é $2\\delta_0$. Calcule-a em $\\phi(x)=a x^2+b x+c$ com $a=%d$, $b=%d$ e $c=%d$.", a, b, c)
		ex := fmt.Sprintf("A distribuição $2\\delta_0$ avalia $\\phi$ em $0$ e multiplica por $2$, dando $2\\phi(0)=2\\cdot %d=%d$.", c, ans)
		return mkProblem("dd_abs_second", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := -a * b
		q := fmt.Sprintf("Seja $f(x)=x+a$ com $a=%d$. Calcule a ação da derivada distribucional de $f\\delta_0$ em $\\phi(x)=x^2+b x+c$ com $b=%d$ e $c=%d$.", a, b, c)
		ex := fmt.Sprintf("A multiplicação dá $f\\delta_0=f(0)\\delta_0=a\\delta_0$. Sua derivada é $a\\delta'$, cuja ação em $\\phi$ é $-a\\phi'(0)=-a b=-%d\\cdot %d=%d$. A constante $c$ em $\\phi$ desaparece porque apenas a derivada em 0 é testada.", a, b, ans)
		return mkProblem("dd_product_delta", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.distributions_sobolev.tempered_distributions ----

func genTemperedDistributions(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(1, 10)
		k := limit(0, 20)
		ans := n + k
		q := fmt.Sprintf("Em $\\mathbb{R}^n$ com $n=%d$ considere a derivada distribucional de ordem $k=%d$ da delta de Dirac. Calcule seu grau de escala sob dilatação.", n, k)
		ex := fmt.Sprintf("A distribuição delta em $\\mathbb{R}^n$ tem grau de escala $n$; cada derivada adiciona um, então o grau de escala é $n+k=%d+%d=%d$.", n, k, ans)
		return mkProblem("td_scaling_degree", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	case 2:
		k := limit(1, 3)
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		d := limit(-8, 8)
		ans := 0
		switch k {
		case 1:
			ans = -c
		case 2:
			ans = 2 * b
		case 3:
			ans = -6 * a
		}
		q := fmt.Sprintf("Avalie a distribuição temperada $\\delta^{(k)}$ com $k=%d$ sobre $\\phi(x)=a x^3+b x^2+c x+d$ com $a=%d$, $b=%d$, $c=%d$ e $d=%d$.", k, a, b, c, d)
		ex := fmt.Sprintf("A $k$-ésima derivada da delta age como $(-1)^k\\phi^{(k)}(0)$. Para $k=%d$ isso dá %d. Verifique a derivada do polinômio em 0 antes de aplicar o sinal.", k, ans)
		return mkProblem("td_delta_deriv_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "a": a, "b": b, "c": c, "d": d})
	default:
		a := limit(0, 12)
		b := limit(0, 12)
		ans := maxInt(a, b)
		q := fmt.Sprintf("Uma distribuição temperada $T$ tem ordem $a=%d$ e outra distribuição temperada $S$ tem ordem $b=%d$. Calcule a cota superior da ordem $\\max(a,b)$ garantida para a soma $T+S$.", a, b)
		ex := fmt.Sprintf("Testar $T+S$ em uma função de Schwartz dá $|(T+S)(\\phi)|\\le C_1 p_a(\\phi)+C_2 p_b(\\phi)$, então a ordem é no máximo $\\max(%d,%d)=%d$.", a, b, ans)
		return mkProblem("td_sum_order", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.distributions_sobolev.fourier_tempered ----

func genFourierTempered(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(1, 9)
		a := limit(1, 8)
		k := limit(1, 4)
		ans := c * ipow(a, k)
		q := fmt.Sprintf("Sob a convenção $F[T](\\xi)=\\langle T,\\exp(-i x\\xi)\\rangle$, a transformada de Fourier de $c\\delta^{(k)}$ com $c=%d$ e ordem de derivada $k=%d$ é $c(i\\xi)^k$. Calcule seu módulo em $\\xi=a=%d$.", c, k, a)
		ex := fmt.Sprintf("O fator $i^k$ tem módulo 1, então $|c(i\\xi)^k|=c|\\xi|^k=%d\\cdot %d^%d=%d$.", c, a, k, ans)
		return mkProblem("ft_delta_deriv_magnitude", kp, q, fmt.Sprint(ans), ex, map[string]int{"c": c, "a": a, "k": k})
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a + b
		q := fmt.Sprintf("Para distribuições de Dirac a convolução satisfaz $\\delta_a * \\delta_b=\\delta_{a+b}$. Calcule a localização de $\\delta_a * \\delta_b$ quando $a=%d$ e $b=%d$.", a, b)
		ex := fmt.Sprintf("A transformada de Fourier multiplica como $\\exp(-i a\\xi)\\exp(-i b\\xi)=\\exp(-i(a+b)\\xi)$, então a convolução é delta em $(%d+%d)=%d$.", a, b, ans)
		return mkProblem("ft_delta_convolution", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(1, 15)
		c := limit(1, 9)
		ans := 2 * a * c
		q := fmt.Sprintf("Usando $F[xT]=i\\,d/d\\xi\\,F[T]$ e $F[\\delta'']=(i\\xi)^2$, calcule o módulo em $\\xi=a=%d$ da transformada de Fourier de $c x\\delta''$ com $c=%d$.", a, c)
		ex := fmt.Sprintf("$F[c x\\delta'']=c i\\,d/d\\xi(-\\xi^2)=-2i c\\xi$, cujo módulo em $\\xi=%d$ é $2\\cdot %d\\cdot %d=%d$.", a, a, c, ans)
		return mkProblem("ft_x_delta_second", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	}
}

// ---- fa.distributions_sobolev.sobolev_spaces ----

func genSobolevSpaces(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		ans := 4*a*a + 3*a*b + 3*b*b
		q := fmt.Sprintf("Em $(0,1)$ a função $u(x)=a x+b$ tem $a=%d$ e $b=%d$. Calcule três vezes o quadrado de sua norma $H^1$, isto é, $3(\\|u\\|_2^2+\\|u'\\|_2^2)$.", a, b)
		ex := fmt.Sprintf("Calcular as integrais dá $\\|u\\|_2^2=%d^2/3+%d\\cdot %d+%d^2$ e $\\|u'\\|_2^2=%d^2$. Três vezes a soma é $4a^2+3ab+3b^2=4\\cdot %d^2+3\\cdot %d\\cdot %d+3\\cdot %d^2=%d$.", a, a, b, b, a, a, a, b, b, ans)
		return mkProblem("sob_h1_sq_scaled", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		c := limit(1, 15)
		a := limit(1, 12)
		ans := c * a * a
		q := fmt.Sprintf("No intervalo $(-a,a)$ com $a=%d$ a função $u(x)=c|x|$ tem $c=%d$. Sua derivada fraca é $c\\operatorname{sign}(x)$. Calcule a integral de $u'(x)x$ sobre $(-a,a)$.", a, c)
		ex := fmt.Sprintf("O integrando é $c|x|$, cuja integral sobre $(-%d,%d)$ é $c a^2=%d\\cdot %d^2=%d$.", a, a, c, a, ans)
		return mkProblem("sob_abs_weak_deriv_integral", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	default:
		n := limit(1, 12)
		k := limit(1, 12)
		ans := choose(n+k, k)
		q := fmt.Sprintf("Em $\\mathbb{R}^n$ com $n=%d$ a norma de Sobolev de ordem $k=%d$ em $W^{k,p}$ soma sobre todos os multi-índices $\\alpha$ com ordem total no máximo $k$. Calcule o número de tais multi-índices.", n, k)
		ex := fmt.Sprintf("O número de derivadas fracas na norma é a contagem de estrelas e barras $C(n+k,k)=C(%d+%d,%d)=%d$.", n, k, k, ans)
		return mkProblem("sob_multiindex_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	}
}

// ---- fa.distributions_sobolev.sobolev_embedding ----

func genSobolevEmbedding(kp int) generator.Problem {
	switch kp {
	case 1:
		for {
			n := limit(2, 15)
			k := limit(1, 3)
			p := limit(1, 5)
			if n-k*p <= 0 {
				continue
			}
			ans := fmt2(float64(n*p) / float64(n-k*p))
			q := fmt.Sprintf("Para o espaço de Sobolev $W^{k,p}(\\mathbb{R}^n)$ com $n=%d$, $k=%d$ e $p=%d$ satisfazendo $k p<n$, calcule o conjugado de Sobolev $p^*=n p/(n-k p)$ arredondado para duas casas decimais.", n, k, p)
			ex := fmt.Sprintf("Substituir os parâmetros dá $p^*=%d\\cdot %d/(%d-%d\\cdot %d)=%d/%d$, que arredonda para %s.", n, p, n, k, p, n*p, n-k*p, ans)
			return mkProblem("se_lebesgue_exponent", kp, q, ans, ex, map[string]int{"n": n, "k": k, "p": p})
		}
	case 2:
		n := limit(1, 15)
		p := n + limit(1, 8)
		ans := fmt2(1.0 - float64(n)/float64(p))
		q := fmt.Sprintf("Para $W^{1,p}(\\mathbb{R}^n)$ com $p>n$ a imersão de Morrey dá continuidade de Hölder com expoente $\\alpha=1-n/p$. Calcule $\\alpha$ arredondado para duas casas decimais para $n=%d$ e $p=%d$.", n, p)
		ex := fmt.Sprintf("Substituir $n=%d$ e $p=%d$ dá $\\alpha=1-%d/%d=%s$ com duas casas decimais.", n, p, n, p, ans)
		return mkProblem("se_holder_exponent", kp, q, ans, ex, map[string]int{"n": n, "p": p})
	default:
		k := limit(1, 5)
		m := limit(2, 20)
		n := k * m
		ans := n / k
		q := fmt.Sprintf("O expoente crítico de Sobolev para imersões $W^{k,p}$ é $p=n/k$. Calcule $p$ quando $n=%d$ e $k=%d$, de modo que ocorra o escalonamento crítico.", n, k)
		ex := fmt.Sprintf("Dividir $n=%d$ por $k=%d$ dá o expoente crítico $p=%d/%d=%d$.", n, k, n, k, ans)
		return mkProblem("se_critical_p", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k})
	}
}

// ---- fa.distributions_sobolev.rellich_kondrachov ----

func genRellichKondrachov(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 40)
		p := limit(1, n-1)
		pStar := float64(n*p) / float64(n-p)
		ans := int(math.Ceil(pStar)) - 1
		q := fmt.Sprintf("Para um domínio Lipschitz limitado em $\\mathbb{R}^n$ com $n=%d$, Rellich-Kondrachov dá imersão compacta $W^{1,p}$ em $L^q$ para $q<p^*=n p/(n-p)$. Calcule o maior inteiro $q$ que é estritamente menor que $p^*$ quando $p=%d$.", n, p)
		ex := fmt.Sprintf("Aqui $p^*=%d\\cdot %d/(%d-%d)=%d/%d$. O maior inteiro estritamente menor que $p^*$ é $\\lceil p^*\\rceil-1=%d$.", n, p, n, p, n*p, n-p, ans)
		return mkProblem("rk_max_integer_q", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "p": p})
	case 2:
		n := limit(2, 20)
		p := limit(1, n-1)
		qMax := limit(1, 12)
		pStar := float64(n*p) / float64(n-p)
		upper := int(math.Ceil(pStar)) - 1
		ans := minInt(qMax, upper)
		q := fmt.Sprintf("Em um domínio Lipschitz limitado em $\\mathbb{R}^n$ com $n=%d$ e $p=%d$, calcule o número de expoentes inteiros $q$ de 1 até $Q=%d$ que satisfazem $q<p^*$ e, portanto, dão imersão compacta por Rellich-Kondrachov.", n, p, qMax)
		ex := fmt.Sprintf("O expoente crítico é $p^*=%d\\cdot %d/(%d-%d)$. Os inteiros admissíveis são de 1 até %d. Intersectar com 1 até %d deixa %d expoentes admissíveis.", n, p, n, p, upper, qMax, ans)
		return mkProblem("rk_admissible_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "p": p, "qMax": qMax})
	default:
		n := limit(2, 40)
		p := limit(1, n-1)
		ans := fmt2(float64(n*p) / float64(n-p))
		q := fmt.Sprintf("No expoente crítico de Sobolev $p^*=n p/(n-p)$ a imersão em um domínio limitado é contínua, mas a compacidade pode falhar. Calcule $p^*$ arredondado para duas casas decimais para $n=%d$ e $p=%d$.", n, p)
		ex := fmt.Sprintf("O expoente crítico é $p^*=%d\\cdot %d/(%d-%d)=%d/%d$, que arredonda para %s.", n, p, n, p, n*p, n-p, ans)
		return mkProblem("rk_critical_exponent", kp, q, ans, ex, map[string]int{"n": n, "p": p})
	}
}

// ---- fa.distributions_sobolev.lax_milgram ----

func genLaxMilgram(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 30)
		d := limit(1, 20)
		ans := a * d
		q := fmt.Sprintf("Uma forma bilinear contínua coerciva tem constante de coercividade $\\alpha=1/d$ com $d=%d$ e o funcional linear tem norma $\\|f\\|=a=%d$. Pelo Lax-Milgram calcule a cota de estabilidade $\\|f\\|/\\alpha$ sobre a norma da solução.", d, a)
		ex := fmt.Sprintf("Lax-Milgram dá $\\|u\\|\\le \\|f\\|/\\alpha=a d=%d\\cdot %d=%d$.", a, d, ans)
		return mkProblem("lm_stability_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	case 2:
		b := limit(1, 40)
		c := limit(2, 15)
		ans := fmt2(float64(b*b) / float64(c))
		q := fmt.Sprintf("Em $\\mathbb{R}$ a forma simétrica coerciva $B(u,v)=c u v$ tem $c=%d$ e o funcional limitado é $f(v)=b v$ com $b=%d$. Calcule a energia $B(u,u)$ da solução de Lax-Milgram $u$ arredondada para duas casas decimais.", c, b)
		ex := fmt.Sprintf("A solução satisfaz $c u=b$, então $u=b/c=%d/%d$. Sua energia é $B(u,u)=c u^2=b^2/c=%d^2/%d$, que arredonda para %s.", b, c, b, c, ans)
		return mkProblem("lm_energy_identity", kp, q, ans, ex, map[string]int{"b": b, "c": c})
	default:
		a := limit(1, 10)
		d := limit(1, 10)
		k := limit(-9, 9)
		m := limit(-9, 9)
		r := a * k
		s := d * m
		ans := k + m
		q := fmt.Sprintf("Para a forma diagonal positiva definida com entradas diagonais $a=%d$ e $d=%d$, o lado direito é $(r,s)=(%d,%d)$. Calcule a soma das duas componentes da solução de Lax-Milgram $u$.", a, d, r, s)
		ex := fmt.Sprintf("O sistema diagonal dá $u=(r/a,s/d)=(%d/%d,%d/%d)=(%d,%d)$. A soma das componentes é $%d+%d=%d$.", r, a, s, d, k, m, k, m, ans)
		return mkProblem("lm_diag_solution", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d, "r": r, "s": s})
	}
}

// ---- fa.distributions_sobolev.semigroups_hille_yosida ----

func genSemigroupsHilleYosida(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 25)
		d := limit(1, 20)
		ans := fmt2(float64(m) / float64(d))
		q := fmt.Sprintf("Um semigrupo fortemente contínuo satisfaz a cota do resolvente de Hille-Yosida $\\|(\\lambda I-A)^{-1}\\|\\le M/(\\lambda-\\omega)$. Para $M=%d$ e $\\lambda-\\omega=d=%d$ calcule essa cota arredondada para duas casas decimais.", m, d)
		ex := fmt.Sprintf("Substituindo $M=%d$ e $\\lambda-\\omega=%d$ obtém-se a cota $%d/%d$, que arredonda para %s.", m, d, m, d, ans)
		return mkProblem("hy_resolvent_bound", kp, q, ans, ex, map[string]int{"m": m, "d": d})
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		ans := maxInt(a, b)
		q := fmt.Sprintf("Um semigrupo fortemente contínuo é gerado pelo operador diagonal com autovalores $a=%d$ e $b=%d$. Calcule a cota de crescimento exponencial $\\omega=\\max(a,b)$ do semigrupo.", a, b)
		ex := fmt.Sprintf("A cota de crescimento é o supremo das partes reais do espectro, logo $\\max(%d,%d)=%d$.", a, b, ans)
		return mkProblem("hy_growth_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := minInt(a, b)
		q := fmt.Sprintf("Um semigrupo de contração é gerado pelo operador diagonal com autovalores $-a$ e $-b$, onde $a=%d$ e $b=%d$. Calcule sua taxa de decaimento exponencial, o negativo da cota de crescimento.", a, b)
		ex := fmt.Sprintf("A cota de crescimento é $\\max(-%d,-%d)=-%d$, então a taxa de decaimento é $\\min(%d,%d)=%d$.", a, b, minInt(a, b), a, b, ans)
		return mkProblem("hy_decay_rate", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}
