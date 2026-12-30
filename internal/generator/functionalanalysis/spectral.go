package functionalanalysis

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.spectral_theory.adjoint_operator ----

func genAdjointOperator(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-6, 6)
		b := limit(-6, 6)
		c := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-6, 6)
		v := limit(-6, 6)
		r := limit(-6, 6)
		s := limit(-6, 6)
		ax1 := a*u + b*v
		ax2 := c*u + d*v
		ans := ax1*r + ax2*s
		q := fmt.Sprintf("Uma matriz $A$ 2 por 2 tem entradas $a=%d$, $b=%d$, $c=%d$ e $d=%d$. Para $x=(%d,%d)$ e $y=(%d,%d)$ calcule o produto interno $\\langle Ax,y\\rangle$ para verificar a identidade do adjunto $\\langle Ax,y\\rangle=\\langle x,A^*y\\rangle$.", a, b, c, d, u, v, r, s)
		ex := fmt.Sprintf("Primeiro $Ax=(%d\\cdot %d+%d\\cdot %d,%d\\cdot %d+%d\\cdot %d)=(%d,%d)$. O emparelhamento com $y=(%d,%d)$ dá $%d\\cdot %d+%d\\cdot %d=%d$, que é igual a $\\langle x,A^*y\\rangle$.", a, u, b, v, c, u, d, v, ax1, ax2, r, s, ax1, r, ax2, s, ans)
		return mkProblem("adj_inner_product_identity", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "u": u, "v": v, "r": r, "s": s})
	case 2:
		m := limit(3, 25)
		n := limit(3, 25)
		r := limit(1, minInt(m, n))
		ans := m - r
		q := fmt.Sprintf("Um operador $A$ de $\\mathbb{C}^n$ em $\\mathbb{C}^m$ tem $n=%d$, $m=%d$ e posto $r=%d$. Calcule a dimensão do núcleo do adjunto $A^*$ pela identidade do anulador $\\ker A^*=(\\operatorname{ran} A)^\\perp$.", n, m, r)
		ex := fmt.Sprintf("O adjunto $A^*$ leva $\\mathbb{C}^%d$ em $\\mathbb{C}^%d$ com o mesmo posto %d. Pelo teorema do posto e da nulidade, a dimensão do seu núcleo é $m-r=%d-%d=%d$.", m, n, r, m, r, ans)
		return mkProblem("adj_kernel_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n, "r": r})
	default:
		r := limit(1, 100)
		ans := r * r
		q := fmt.Sprintf("Um operador limitado $A$ tem norma $\\|A\\|=r=%d$. Usando a identidade do adjunto $\\|A^*A\\|=\\|A\\|^2$, calcule $\\|A^*A\\|$.", r)
		ex := fmt.Sprintf("A norma de operador satisfaz $\\|A^*A\\|=\\|A\\|^2$, então com $r=%d$ o valor é $%d^2=%d$.", r, r, ans)
		return mkProblem("adj_norm_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r})
	}
}

// ---- fa.spectral_theory.self_adjoint ----

func genSelfAdjoint(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-15, 15)
		b := limit(-15, 15)
		d := limit(-15, 15)
		ans := a + d
		q := fmt.Sprintf("A matriz autoadjunta 2 por 2 $A=\\begin{pmatrix}a&b\\\\b&d\\end{pmatrix}$ tem $a=%d$, $b=%d$ e $d=%d$. Calcule o traço de $A$, que é igual à soma de seus autovalores reais.", a, b, d)
		ex := fmt.Sprintf("O traço é a soma das entradas diagonais $a+d=%d+%d=%d$. Ele é igual à soma dos dois autovalores reais.", a, d, ans)
		return mkProblem("sa_trace_eigenvalues", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d})
	case 2:
		a := limit(-6, 6)
		b := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-6, 6)
		v := limit(-6, 6)
		ans := a*u*u + 2*b*u*v + d*v*v
		q := fmt.Sprintf("Para a matriz autoadjunta $A=\\begin{pmatrix}a&b\\\\b&d\\end{pmatrix}$ com $a=%d$, $b=%d$ e $d=%d$, calcule a forma quadrática $\\langle Ax,x\\rangle$ em $x=(%d,%d)$.", a, b, d, u, v)
		ex := fmt.Sprintf("Expandindo $\\langle Ax,x\\rangle=a u^2+2b u v+d v^2$ obtém-se $%d\\cdot %d^2+2\\cdot %d\\cdot %d\\cdot %d+%d\\cdot %d^2=%d$.", a, u, b, u, v, d, v, ans)
		return mkProblem("sa_quadratic_form", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d, "u": u, "v": v})
	default:
		a := limit(-25, 25)
		b := limit(-25, 25)
		c := limit(-25, 25)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Um operador autoadjunto diagonal tem autovalores $a=%d$, $b=%d$ e $c=%d$. Calcule sua norma de operador, que é igual ao raio espectral.", a, b, c)
		ex := fmt.Sprintf("Um operador autoadjunto tem norma igual ao maior valor espectral em módulo: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("sa_norm_max_abs", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.normal_operators ----

func genNormalOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 20)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("A matriz real $\\begin{pmatrix}a&b\\\\-b&a\\end{pmatrix}$ é normal com $a=s p$, $b=s q$ onde $s=%d$, $p=%d$ e $q=%d$. Calcule sua norma de operador.", s, p, qLeg)
		ex := fmt.Sprintf("A matriz é $s$ vezes uma rotação-escala com $a^2+b^2=s^2(p^2+q^2)$. Sua norma é $s\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", p, qLeg, s, h, ans)
		return mkProblem("normal_norm_pythagorean", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		r := limit(2, 20)
		c := limit(2, 15)
		k := limit(2, 6)
		ans := c * ipow(r, k)
		q := fmt.Sprintf("Um operador normal $T$ tem norma $\\|T\\|=r=%d$ e escalar $c=%d$. Usando $\\|T^k\\|=\\|T\\|^k$ calcule a norma de $c T^k$ em $k=%d$.", r, c, k)
		ex := fmt.Sprintf("A normalidade faz o raio espectral ser igual à norma, então $\\|T^k\\|=\\|T\\|^k=%d^%d=%d$. Multiplicando por $c=%d$ obtém-se $%d\\cdot %d=%d$.", r, k, ipow(r, k), c, c, ipow(r, k), ans)
		return mkProblem("normal_power_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "c": c, "k": k})
	default:
		a := limit(-25, 25)
		b := limit(-25, 25)
		ans := 2 * (a*a + b*b)
		q := fmt.Sprintf("A matriz normal $\\begin{pmatrix}a&b\\\\-b&a\\end{pmatrix}$ tem $a=%d$ e $b=%d$. Calcule o quadrado de sua norma de Frobenius, que é igual à soma dos quadrados dos módulos dos autovalores.", a, b)
		ex := fmt.Sprintf("A norma de Frobenius ao quadrado é a soma dos quadrados das quatro entradas: $2a^2+2b^2=2(%d^2+%d^2)=%d$.", a, b, ans)
		return mkProblem("normal_frobenius_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.spectral_theory.unitary_operators ----

func genUnitaryOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("Um operador unitário $U$ age sobre o vetor $x=s\\cdot(p,q)$ com $s=%d$, $p=%d$ e $q=%d$. Calcule $\\|Ux\\|$, que é igual a $\\|x\\|$.", s, p, qLeg)
		ex := fmt.Sprintf("Operadores unitários preservam normas, então $\\|Ux\\|=\\|x\\|=s\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", p, qLeg, s, h, ans)
		return mkProblem("uni_norm_preserve", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		k := limit(1, 8)
		n := limit(2, 40)
		ans := k * n * n
		q := fmt.Sprintf("O grupo unitário $U(n)$ tem dimensão real $n^2$. Calcule a dimensão real do produto direto de $k=%d$ cópias de $U(n)$ com $n=%d$.", k, n)
		ex := fmt.Sprintf("Cada cópia $U(%d)$ tem dimensão real $%d^2=%d$, então $k=%d$ cópias têm dimensão $%d\\cdot %d=%d$.", n, n, n*n, k, k, n*n, ans)
		return mkProblem("uni_group_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	default:
		n := limit(5, 40)
		m := limit(1, n-1)
		ans := n - m
		q := fmt.Sprintf("Um operador unitário $U$ em $\\mathbb{C}^n$ com $n=%d$ tem autovalor 1 de multiplicidade $m=%d$. Calcule a dimensão da imagem de $U-I$, que é o complemento ortogonal do subespaço fixo.", n, m)
		ex := fmt.Sprintf("O subespaço fixo de $U$ tem dimensão %d. Seu complemento ortogonal no espaço de dimensão %d tem dimensão $%d-%d=%d$; $U-I$ tem imagem sobre ele.", m, n, n, m, ans)
		return mkProblem("uni_moving_subspace_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	}
}

// ---- fa.spectral_theory.symmetric_domain ----

func genSymmetricDomain(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		d := limit(-10, 10)
		ans := a*b - c*d
		q := fmt.Sprintf("Para o operador derivada $d/dx$ em $L^2(0,1)$ a integração por partes produz o termo de fronteira $f(1)g(1)-f(0)g(0)$. Calcule-o para $f(1)=a=%d$, $g(1)=b=%d$, $f(0)=c=%d$ e $g(0)=d=%d$.", a, b, c, d)
		ex := fmt.Sprintf("Substituindo os valores de fronteira obtém-se $ab-cd=%d\\cdot %d-%d\\cdot %d=%d$.", a, b, c, d, ans)
		return mkProblem("sd_boundary_term", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	case 2:
		m := limit(1, 30)
		n := limit(1, 30)
		ans := m + n
		q := fmt.Sprintf("Um operador simétrico fechado tem índices de deficiência $m=%d$ e $n=%d$. Calcule a dimensão do quociente $\\operatorname{dom}(T^*)/\\operatorname{dom}(T)$.", m, n)
		ex := fmt.Sprintf("Para um operador simétrico fechado o quociente $\\operatorname{dom}(T^*)/\\operatorname{dom}(T)$ tem dimensão igual à soma dos índices de deficiência: $%d+%d=%d$.", m, n, ans)
		return mkProblem("sd_domain_quotient_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n})
	default:
		m := limit(1, 30)
		n := limit(1, 30)
		p := m + n
		ans := p * p
		q := fmt.Sprintf("Um operador simétrico tem índices de deficiência $(m+n,m+n)$ onde $m=%d$ e $n=%d$. Calcule a dimensão real do espaço de suas extensões autoadjuntas, que é parametrizado por $U(m+n)$.", m, n)
		ex := fmt.Sprintf("O índice de deficiência total é $p=m+n=%d+%d=%d$. As extensões autoadjuntas são parametrizadas pelo grupo unitário $U(%d)$, cuja dimensão real é $p^2=%d^2=%d$.", m, n, p, p, p, ans)
		return mkProblem("sd_extension_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n})
	}
}

// ---- fa.spectral_theory.spectral_self_adjoint ----

func genSpectralSelfAdjoint(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-15, 15)
		d := limit(1, 5)
		v1 := d*a*a + c
		v2 := d*b*b + c
		ans := maxInt(iabs(v1), iabs(v2))
		q := fmt.Sprintf("Um operador autoadjunto limitado $A$ tem autovalores $a=%d$ e $b=%d$. Para o polinômio $p(t)=d t^2+c$ com $d=%d$ e $c=%d$ calcule a norma de $p(A)$ pelo cálculo funcional contínuo.", a, b, d, c)
		ex := fmt.Sprintf("O cálculo funcional contínuo dá $\\|p(A)\\|=\\sup |p(\\lambda)|$ sobre o espectro. Os valores são $p(a)=%d$ e $p(b)=%d$, então a norma é $\\max(|%d|,|%d|)=%d$.", v1, v2, v1, v2, ans)
		return mkProblem("ssa_poly_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		u := limit(-8, 8)
		v := limit(-8, 8)
		ans := a*u*u + b*v*v
		q := fmt.Sprintf("Um operador diagonal autoadjunto tem autovalores $a=%d$ e $b=%d$. Para $x=(%d,%d)$ calcule a forma quadrática $\\langle Ax,x\\rangle$ a partir da integral espectral.", a, b, u, v)
		ex := fmt.Sprintf("A integral espectral avalia a função identidade contra a medida espectral de $x$, dando $a u^2+b v^2=%d\\cdot %d^2+%d\\cdot %d^2=%d$.", a, u, b, v, ans)
		return mkProblem("ssa_quadratic_form", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("Um operador autoadjunto tem autovalores $a=%d$, $b=%d$ e $c=%d$. Usando o teorema espectral para $f(t)=t^2$ calcule o traço de $A^2$.", a, b, c)
		ex := fmt.Sprintf("O teorema espectral faz $f(A)$ ter autovalores $f(%d)$, $f(%d)$ e $f(%d)$. A soma deles é $%d^2+%d^2+%d^2=%d$.", a, b, c, a, b, c, ans)
		return mkProblem("ssa_trace_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.spectral_normal ----

func genSpectralNormal(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Um operador diagonal normal tem autovalores $a=%d$, $b=%d$ e $c=%d$. Calcule sua norma usando o teorema espectral para operadores normais.", a, b, c)
		ex := fmt.Sprintf("Para um operador normal a norma é o maior módulo em seu espectro: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("sn_spectral_norm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-15, 15)
		d := limit(1, 5)
		v1 := d*a*a + c
		v2 := d*b*b + c
		ans := maxInt(iabs(v1), iabs(v2))
		q := fmt.Sprintf("Um operador normal $T$ tem autovalores reais $a=%d$ e $b=%d$. Para $p(t)=d t^2+c$ com $d=%d$ e $c=%d$ calcule $\\|p(T)\\|$ pelo teorema espectral para operadores normais.", a, b, d, c)
		ex := fmt.Sprintf("O teorema espectral dá $\\|p(T)\\|=\\sup |p(\\lambda)|$. Os dois valores espectrais são %d e %d, então o valor absoluto máximo é %d.", v1, v2, ans)
		return mkProblem("sn_poly_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("Um operador normal tem autovalores $a=%d$, $b=%d$ e $c=%d$. Calcule o quadrado de sua norma de Hilbert-Schmidt, que é igual à soma dos quadrados dos módulos dos autovalores.", a, b, c)
		ex := fmt.Sprintf("A diagonalização unitária preserva a norma de Hilbert-Schmidt, então a norma ao quadrado é $a^2+b^2+c^2=%d^2+%d^2+%d^2=%d$.", a, b, c, ans)
		return mkProblem("sn_frobenius_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.projection_valued ----

func genProjectionValued(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := a + b
		q := fmt.Sprintf("Uma medida a valores de projeção associa projeções ortogonais $P(E)$ e $P(F)$ a conjuntos de Borel disjuntos $E$ e $F$, com postos $a=%d$ e $b=%d$. Calcule o posto de $P(E\\cup F)$.", a, b)
		ex := fmt.Sprintf("A disjunção dá $P(E\\cup F)=P(E)+P(F)$ com parcelas ortogonais, então os postos se somam: $%d+%d=%d$.", a, b, ans)
		return mkProblem("pvm_rank_union", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		n := limit(2, 40)
		r := limit(1, n)
		ans := n - r
		q := fmt.Sprintf("Em $\\mathbb{C}^n$ com $n=%d$ uma projeção espectral $P(E)$ tem posto $r=%d$. Como $P(X\\setminus E)=I-P(E)$ calcule o posto da projeção complementar.", n, r)
		ex := fmt.Sprintf("A projeção complementar é $I-P(E)$, cujo posto é $n-r=%d-%d=%d$.", n, r, ans)
		return mkProblem("pvm_rank_complement", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	default:
		var n, a, b, c int
		for {
			n = limit(4, 30)
			a = limit(1, n-1)
			b = limit(1, n-1)
			c = limit(1, minInt(a, b))
			if a+b-c <= n {
				break
			}
		}
		ans := a + b - c
		q := fmt.Sprintf("Em $\\mathbb{C}^n$ com $n=%d$, dois conjuntos de Borel $E$ e $F$ têm projeções espectrais de postos $a=%d$ e $b=%d$; a interseção deles tem posto $c=%d$. Calcule o posto de $P(E\\cup F)$.", n, a, b, c)
		ex := fmt.Sprintf("Para uma medida com valores em projeções, as projeções comutam e $P(E\\cup F)=P(E)+P(F)-P(E\\cap F)$. O posto é $%d+%d-%d=%d$, que é no máximo $n=%d$.", a, b, c, ans, n)
		return mkProblem("pvm_rank_union_intersection", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a, "b": b, "c": c})
	}
}

// ---- fa.spectral_theory.unbounded_operators ----

func genUnboundedOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		s := limit(1, 10)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("No produto interno do gráfico de um operador ilimitado $T$, um vetor satisfaz $\\|x\\|=s p$ e $\\|Tx\\|=s q$ com $s=%d$, $p=%d$ e $q=%d$. Calcule a norma do gráfico $\\|x\\|_G=\\sqrt{\\|x\\|^2+\\|Tx\\|^2}$.", s, p, qLeg)
		ex := fmt.Sprintf("A norma do gráfico é $s\\sqrt{p^2+q^2}=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", s, p, qLeg, s, h, ans)
		return mkProblem("uo_graph_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	case 2:
		a := limit(1, 25)
		b := limit(1, 25)
		ans := a * b
		q := fmt.Sprintf("Considere o operador de multiplicação pela função $f(t)=a t$ em $L^2(0,b)$ com $a=%d$ e $b=%d$. Calcule sua norma de operador, que é o supremo essencial de $|f|$ no intervalo.", a, b)
		ex := fmt.Sprintf("A função $a t$ é crescente e atinge seu máximo em $t=%d$, então o supremo essencial é $%d\\cdot %d=%d$.", b, a, b, ans)
		return mkProblem("uo_mult_norm_product", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		k := limit(1, 20)
		n := limit(1, 12)
		ans := 2 * k * n
		q := fmt.Sprintf("Tome a soma direta de $k=%d$ cópias do operador minimal $d^n/dx^n$ em um intervalo com domínio $C_c^\\infty$, onde $n=%d$. Calcule a soma de seus índices de deficiência.", k, n)
		ex := fmt.Sprintf("Cada cópia de $d^n/dx^n$ com $n=%d$ tem índices de deficiência $(%d,%d)$, cuja soma é %d. Com $k=%d$ cópias, a soma total das deficiências é $%d\\cdot %d=%d$.", n, n, n, 2*n, k, k, 2*n, ans)
		return mkProblem("uo_deficiency_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	}
}

// ---- fa.spectral_theory.stone_theorem ----

func genStoneTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		t := limit(1, 20)
		g := limit(1, 20)
		ans := t * g
		q := fmt.Sprintf("Um grupo unitário fortemente contínuo $U(t)=\\exp(i t A)$ tem gerador $A$. Para $t=%d$ e um vetor com $\\|A x\\|=%d$, calcule a cota superior de deslocamento de Stone $|t|\\|A x\\|$ para $\\|U(t)x-x\\|$.", t, g)
		ex := fmt.Sprintf("Integrando a derivada de $U(s)x$ de 0 a $t$, obtém-se $\\|U(%d)x-x\\|\\le |%d|\\|A x\\|=%d\\cdot %d=%d$.", t, t, t, g, ans)
		return mkProblem("stone_displacement_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"t": t, "g": g})
	case 2:
		lam := limit(-20, 20)
		mu := limit(-20, 20)
		ans := lam + mu
		q := fmt.Sprintf("Dois grupos unitários fortemente contínuos têm geradores autoadjuntos que comutam $A$ e $B$. Em um vetor $x$ com $Ax=\\lambda x$ em $\\lambda=%d$ e $Bx=\\mu x$ em $\\mu=%d$, calcule o autovalor de $A+B$.", lam, mu)
		ex := fmt.Sprintf("Os geradores comutam e agem diagonalmente em um autovetor comum, então $(A+B)x=(\\lambda+\\mu)x=(%d+%d)x=%d x$.", lam, mu, ans)
		return mkProblem("stone_generator_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"lam": lam, "mu": mu})
	default:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Um gerador autoadjunto $A$ de um grupo unitário tem autovalores $a=%d$, $b=%d$ e $c=%d$. Calcule a norma de $A$, o supremo dos módulos em seu espectro.", a, b, c)
		ex := fmt.Sprintf("O teorema de Stone identifica $A$ como autoadjunto, então sua norma é o raio espectral: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("stone_generator_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}
