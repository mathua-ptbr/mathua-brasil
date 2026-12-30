package functionalanalysis

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.compact_fredholm.compact_operators ----

func genCompactOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		k := limit(1, 20)
		ans := fmt2(float64(a) / float64(k+1))
		q := fmt.Sprintf("Um operador diagonal compacto em $\\ell^2$ tem valores singulares $a/n$ com $a=%d$. Calcule o erro de sua melhor aproximação de posto $k$ em $k=%d$, arredondado para duas casas decimais.", a, k)
		ex := fmt.Sprintf("Os valores singulares decrescem para 0, então o erro da melhor aproximação de posto %d é o próximo valor singular $a/(k+1)=%d/%d$, que arredonda para %s.", k, a, k+1, ans)
		return mkProblem("compact_diag_approx_error", kp, q, ans, ex, map[string]int{"a": a, "k": k})
	case 2:
		a := limit(1, 20)
		n := limit(2, 20)
		ans := fmt2(float64(a) / float64(n*n))
		q := fmt.Sprintf("Para o operador diagonal compacto com valores singulares $a/n^2$ e $a=%d$, calcule o valor singular no índice $n=%d$ arredondado para duas casas decimais.", a, n)
		ex := fmt.Sprintf("O $n$-ésimo valor singular é $a/n^2=%d/%d^2=%d/%d$, que arredonda para %s.", a, n, a, n*n, ans)
		return mkProblem("compact_singular_value", kp, q, ans, ex, map[string]int{"a": a, "n": n})
	default:
		a := limit(1, 15)
		d := limit(3, 35)
		ans := d - 1
		q := fmt.Sprintf("Um operador diagonal compacto tem valores singulares $a/n$ com $a=%d$. Calcule o número de valores singulares estritamente maiores que o limiar $a/d$ com $d=%d$.", a, d)
		ex := fmt.Sprintf("A desigualdade $a/n>a/%d$ é equivalente a $n<%d$. Os índices inteiros positivos são $n=1$ até %d, dando %d valores singulares.", d, d, d-1, ans)
		return mkProblem("compact_eigenvalue_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.finite_rank ----

func genFiniteRank(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(1, 20)
		s := limit(1, 20)
		ans := minInt(r, s)
		q := fmt.Sprintf("Um operador de posto finito $A$ tem posto $r=%d$ e um operador limitado $B$ tem posto $s=%d$. Calcule a cota superior universal exata $\\min(r,s)$ para o posto do produto $AB$.", r, s)
		ex := fmt.Sprintf("A imagem de $AB$ está contida na imagem de $A$, então $\\operatorname{rank}(AB)\\le \\operatorname{rank}(A)=%d$. A imagem também está contida na imagem de $B$ reempacotada por $A$, então $\\operatorname{rank}(AB)\\le \\operatorname{rank}(B)=%d$. Portanto $\\operatorname{rank}(AB)\\le \\min(%d,%d)=%d$.", r, s, r, s, ans)
		return mkProblem("fr_product_rank_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "s": s})
	case 2:
		n := limit(5, 30)
		r := limit(1, 15)
		s := limit(1, 15)
		ans := minInt(n, r+s)
		q := fmt.Sprintf("Em um espaço $n$-dimensional com $n=%d$, operadores de posto finito $A$ e $B$ têm postos $r=%d$ e $s=%d$. Calcule a cota superior universal exata $\\min(n,r+s)$ para $\\operatorname{rank}(A+B)$.", n, r, s)
		ex := fmt.Sprintf("A imagem de $A+B$ está contida na soma das imagens, cuja dimensão é no máximo $r+s=%d$. Ela também está contida no espaço ambiente de dimensão $n=%d$. Portanto $\\operatorname{rank}(A+B)\\le \\min(%d,%d)=%d$.", r+s, n, r+s, n, ans)
		return mkProblem("fr_sum_rank_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r, "s": s})
	default:
		sc := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		t := limit(1, 12)
		ans := sc * h * t
		// Ensure the leg values appear explicitly in the stem.
		q := fmt.Sprintf("O operador de posto um $T(x)=\\langle x,u\\rangle v$ tem $u=s\\cdot(p,q)$ com escala $s=%d$ e par de catetos inteiros $p=%d$, $q=%d$; $v$ tem comprimento $t=%d$. Calcule a norma de operador de $T$.", sc, p, qLeg, t)
		ex := fmt.Sprintf("Para um operador de posto um, a norma de operador é $\\|u\\|\\cdot\\|v\\|$. Aqui $\\|u\\|=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$, então a norma é $%d\\cdot %d=%d$.", sc, p, qLeg, sc, h, sc*h, sc*h, t, ans)
		return mkProblem("fr_rank1_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": sc, "p": p, "q": qLeg, "t": t})
	}
}

// ---- fa.compact_fredholm.riesz_schauder ----

func genRieszSchauder(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		d := limit(2, 30)
		ans := int(math.Floor(math.Sqrt(float64(a*d)) + 1e-9))
		q := fmt.Sprintf("Um operador compacto autoadjunto tem autovalores $a/n^2$ com $a=%d$. Calcule o número de autovalores com módulo pelo menos $1/d$ para $d=%d$.", a, d)
		ex := fmt.Sprintf("A condição $a/n^2\\ge 1/%d$ é equivalente a $n^2\\le %d\\cdot %d=%d$. O número de soluções inteiras positivas é $\\lfloor\\sqrt{%d}\\rfloor=%d$.", d, a, d, a*d, a*d, ans)
		return mkProblem("rs_spectrum_threshold_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	case 2:
		d := limit(3, 60)
		ans := d * (d + 1)
		q := fmt.Sprintf("Um operador compacto $K$ tem autovalores não nulos $1/n$. Para $\\lambda=1/d$ com $d=%d$, calcule o recíproco da distância de $\\lambda$ ao ponto espectral não nulo mais próximo.", d)
		ex := fmt.Sprintf("Os autovalores não nulos mais próximos de $1/%d$ são $1/(%d-1)$ e $1/(%d+1)$. O mais próximo é $1/(%d+1)$. A diferença é $1/%d-1/(%d+1)=1/(%d\\cdot(%d+1))$, cujo recíproco é $%d\\cdot %d=%d$.", d, d, d, d, d, d+1, d, d, d, d+1, ans)
		return mkProblem("rs_resolvent_gap_reciprocal", kp, q, fmt.Sprint(ans), ex, map[string]int{"d": d})
	default:
		a := limit(1, 10)
		d := limit(1, 18)
		m := a * d
		ans := m * (m + 1) / 2
		q := fmt.Sprintf("Um operador compacto autoadjunto tem autovalor $a/n$ com $a=%d$ repetido $n$ vezes para todo inteiro positivo $n$. Calcule a multiplicidade total dos autovalores pelo menos $1/d$ para $d=%d$.", a, d)
		ex := fmt.Sprintf("O valor $a/n$ é pelo menos $1/%d$ precisamente quando $n\\le %d\\cdot %d=%d$. Somando as multiplicidades $n$ para $n=1$ até %d obtém-se $%d\\cdot %d/2=%d$.", d, a, d, m, m, m, m+1, ans)
		return mkProblem("rs_multiplicity_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.essential_spectrum ----

func genEssentialSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		c := limit(1, 12)
		m := limit(1, 20)
		ans := c * m
		q := fmt.Sprintf("Em $\\ell^2$, considere o operador diagonal $A$ com entradas $a+c/n$, onde $c=%d$. Para o ponto $a$, calcule o menor índice $n$ tal que $\\|(A-a)e_n\\|\\le 1/m$ com $m=%d$, produzindo uma sequência de Weyl para o espectro essencial.", c, m)
		ex := fmt.Sprintf("O vetor $e_n$ tem $\\|(A-a)e_n\\|=c/n=%d/n$. Exigir $%d/n\\le 1/%d$ é equivalente a $n\\ge %d\\cdot %d=%d$, então o menor índice é %d.", c, c, m, c, m, ans, ans)
		return mkProblem("es_weyl_min_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"c": c, "m": m})
	case 2:
		k := limit(2, 45)
		r := limit(1, k-1)
		ans := k - r
		q := fmt.Sprintf("O espectro essencial de $r$ vezes o deslocamento unilateral $S$ com $r=%d$ é a circunferência de raio $r$ em $\\mathbb{C}$. Calcule a distância do ponto real $k=%d$ a esse espectro essencial.", r, k)
		ex := fmt.Sprintf("A distância do ponto real %d à circunferência de raio %d centrada em 0 é $%d-%d=%d$.", k, r, k, r, ans)
		return mkProblem("es_shift_distance", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "r": r})
	default:
		a := limit(1, 12)
		d := limit(1, 20)
		ans := a * d
		q := fmt.Sprintf("Um operador diagonal tem cada valor $a/k$ com $a=%d$ repetido infinitas vezes para $k=1,2,3$ e assim por diante. Calcule o número de pontos de seu espectro essencial que são pelo menos $1/d$ para $d=%d$.", a, d)
		ex := fmt.Sprintf("A multiplicidade infinita coloca cada $a/k$ no espectro essencial. A condição $a/k\\ge 1/%d$ é equivalente a $k\\le %d\\cdot %d=%d$, então há %d tais pontos.", d, a, d, ans, ans)
		return mkProblem("es_infinite_mult_count", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "d": d})
	}
}

// ---- fa.compact_fredholm.fredholm_operators ----

func genFredholmOperators(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 100)
		ans := -k
		q := fmt.Sprintf("O deslocamento unilateral $S$ em $\\ell^2$ é Fredholm de índice -1. Calcule o índice de Fredholm da $k$-ésima potência $S^k$ com $k=%d$.", k)
		ex := fmt.Sprintf("O índice é aditivo sob composição, então $\\operatorname{index}(S^k)=k\\operatorname{index}(S)=%d\\cdot(-1)=%d$.", k, ans)
		return mkProblem("fo_shift_power_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k})
	case 2:
		a := limit(0, 40)
		b := limit(0, 40)
		ans := b - a
		q := fmt.Sprintf("Em $\\ell^2$, tome a soma direta de $a=%d$ cópias do deslocamento unilateral $S$ e $b=%d$ cópias de seu adjunto $S^*$. Calcule o índice de Fredholm dessa soma direta.", a, b)
		ex := fmt.Sprintf("O índice de uma soma direta é a soma dos índices. Como $S$ tem índice -1 e $S^*$ tem índice +1, o total é $-%d+%d=%d$.", a, b, ans)
		return mkProblem("fo_direct_sum_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a + b
		q := fmt.Sprintf("Operadores de Fredholm $T$ e $S$ têm índices $a=%d$ e $b=%d$. Pelo teorema de Atkinson, calcule o índice do produto $TS$.", a, b)
		ex := fmt.Sprintf("O índice de Fredholm é aditivo sob composição, então $\\operatorname{index}(TS)=\\operatorname{index}(T)+\\operatorname{index}(S)=%d+%d=%d$.", a, b, ans)
		return mkProblem("fo_product_index", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.compact_fredholm.fredholm_index ----

func genFredholmIndex(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(0, 25)
		b := limit(0, 25)
		ans := a - b
		q := fmt.Sprintf("Um operador de Fredholm tem dimensão do núcleo $a=%d$ e dimensão do co-núcleo $b=%d$. Calcule seu índice de Fredholm $\\dim\\ker - \\dim\\operatorname{coker}$.", a, b)
		ex := fmt.Sprintf("O índice de Fredholm é $\\dim\\ker - \\dim\\operatorname{coker}=%d-%d=%d$.", a, b, ans)
		return mkProblem("fi_kernel_cokernel", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		m := limit(3, 25)
		n := limit(3, 25)
		r := limit(1, minInt(m, n))
		ans := m - n
		q := fmt.Sprintf("Um operador linear $T$ de $V$ em $W$ tem $\\dim V=m=%d$, $\\dim W=n=%d$ e posto $r=%d$. Calcule seu índice de Fredholm.", m, n, r)
		ex := fmt.Sprintf("O teorema do posto e da nulidade dá $\\dim\\ker T=%d-%d$ e $\\dim\\operatorname{coker} T=%d-%d$. Tomando a diferença, o posto se cancela: $(%d-%d)-(%d-%d)=%d-%d=%d$.", m, r, n, r, m, r, n, r, m, n, ans)
		return mkProblem("fi_dims_rank", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "n": n, "r": r})
	default:
		a := limit(2, 25)
		c := limit(-8, a)
		ans := a - c
		q := fmt.Sprintf("Um operador de Fredholm tem dimensão do núcleo $a=%d$ e índice $c=%d$. Calcule a dimensão de seu co-núcleo.", a, c)
		ex := fmt.Sprintf("O índice satisfaz $\\operatorname{index}=\\dim\\ker - \\dim\\operatorname{coker}$, então $\\dim\\operatorname{coker}=\\dim\\ker - \\operatorname{index}=%d-%d=%d$.", a, c, ans)
		return mkProblem("fi_nullity_corank", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	}
}

// ---- fa.compact_fredholm.hilbert_schmidt ----

func genHilbertSchmidt(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 15)
		b := limit(1, 15)
		c := limit(1, 15)
		ans := a*a + b*b + c*c
		q := fmt.Sprintf("Um operador de Hilbert-Schmidt tem valores singulares $a=%d$, $b=%d$ e $c=%d$. Calcule o quadrado de sua norma de Hilbert-Schmidt.", a, b, c)
		ex := fmt.Sprintf("O quadrado da norma de Hilbert-Schmidt é a soma dos quadrados dos valores singulares: $%d^2+%d^2+%d^2=%d$.", a, b, c, ans)
		return mkProblem("hs_diag_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		s := limit(1, 20)
		t := limit(1, 20)
		ans := s * t
		q := fmt.Sprintf("Um operador limitado $S$ tem norma $\\|S\\|=%d$ e um operador de Hilbert-Schmidt $T$ tem norma de Hilbert-Schmidt %d. Calcule a cota superior ideal $\\|S\\|\\cdot\\|T\\|_{HS}$ para $\\|ST\\|_{HS}$.", s, t)
		ex := fmt.Sprintf("A norma de Hilbert-Schmidt é uma norma de ideal bilateral submultiplicativa em relação à norma de operador, então $\\|ST\\|_{HS}\\le \\|S\\|\\cdot\\|T\\|_{HS}=%d\\cdot %d=%d$.", s, t, ans)
		return mkProblem("hs_ideal_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "t": t})
	default:
		a := limit(0, 8)
		b := limit(0, 8)
		c := limit(0, 8)
		d := limit(0, 8)
		ans := a*a + b*b + c*c + d*d
		q := fmt.Sprintf("A matriz 2 por 2 $A=\\begin{pmatrix}a&b\\\\c&d\\end{pmatrix}$ tem entradas $a=%d$, $b=%d$, $c=%d$ e $d=%d$. Calcule o quadrado de sua norma de Hilbert-Schmidt.", a, b, c, d)
		ex := fmt.Sprintf("O quadrado da norma de Hilbert-Schmidt de uma matriz é a soma dos quadrados de todas as entradas: $%d^2+%d^2+%d^2+%d^2=%d$.", a, b, c, d, ans)
		return mkProblem("hs_matrix_sq", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
}

// ---- fa.compact_fredholm.trace_class ----

func genTraceClass(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		ans := a + b + c
		q := fmt.Sprintf("Um operador de classe traço tem autovalores $a=%d$, $b=%d$ e $c=%d$ sem outros valores espectrais não nulos. Calcule seu traço.", a, b, c)
		ex := fmt.Sprintf("Para um operador de classe traço, o traço é a soma de seus autovalores: $%d+%d+%d=%d$.", a, b, c, ans)
		return mkProblem("tc_diag_trace_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		k := limit(2, 6)
		m := limit(1, 30)
		a := (k - 1) * m
		ans := a * k / (k - 1)
		q := fmt.Sprintf("Um operador diagonal de classe traço tem valores singulares $a$, $a/k$, $a/k^2$ e assim por diante, com $a=%d$ e $k=%d$. Calcule sua norma de traço, a soma de todos os valores singulares.", a, k)
		ex := fmt.Sprintf("Os valores singulares formam uma série geométrica de razão $1/%d$, então sua soma é $a/(1-1/k)=a k/(k-1)=%d\\cdot %d/%d=%d$.", k, a, k, k-1, ans)
		return mkProblem("tc_geometric_trace_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "k": k})
	default:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		d := limit(-10, 10)
		ans := a*c + b*d
		q := fmt.Sprintf("O operador de posto um $T(x)=\\langle x,u\\rangle v$ tem $u=(%d,%d)$ e $v=(%d,%d)$. Calcule o traço de $T$ como operador de classe traço.", a, b, c, d)
		ex := fmt.Sprintf("O traço do operador de posto um $u\\otimes v$ é o produto interno $\\langle v,u\\rangle=%d\\cdot %d+%d\\cdot %d=%d$.", a, c, b, d, ans)
		return mkProblem("tc_rank1_trace", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d})
	}
}

// ---- fa.compact_fredholm.schatten_classes ----

func genSchattenClasses(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 25)
		b := limit(1, 25)
		c := limit(1, 25)
		ans := maxInt(a, maxInt(b, c))
		q := fmt.Sprintf("Um operador de classe Schatten tem valores singulares $a=%d$, $b=%d$ e $c=%d$. Calcule sua norma Schatten infinito.", a, b, c)
		ex := fmt.Sprintf("A norma Schatten infinito é a norma de operador, o supremo dos valores singulares: $\\max(%d,%d,%d)=%d$.", a, b, c, ans)
		return mkProblem("sc_op_norm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		s := limit(1, 10)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		q := fmt.Sprintf("Um operador diagonal tem valores singulares $s p$ e $s q$ com escala $s=%d$ e componentes inteiras $p=%d$ e $q=%d$. Calcule sua norma Schatten 2.", s, p, qLeg)
		ex := fmt.Sprintf("A norma Schatten 2 é a raiz quadrada da soma dos quadrados dos valores singulares: $\\sqrt{(%d\\cdot %d)^2+(%d\\cdot %d)^2}=%d\\sqrt{%d^2+%d^2}=%d\\cdot %d=%d$.", s, p, s, qLeg, s, p, qLeg, s, h, ans)
		return mkProblem("sc_hs_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	default:
		p := limit(2, 8)
		m := limit(2, 25)
		ans := fmt2(float64(m*p) / float64(p-1))
		q := fmt.Sprintf("O expoente conjugado de uma classe Schatten $p$ com $p=%d$ é $q=p/(p-1)$. Calcule $q$ vezes %d arredondado para duas casas decimais.", p, m)
		ex := fmt.Sprintf("Com $p=%d$ temos $q=%d/%d$. Multiplicando por %d obtemos $%d\\cdot %d/%d$, que arredonda para %s.", p, p, p-1, m, m, p, p-1, ans)
		return mkProblem("sc_dual_exponent", kp, q, ans, ex, map[string]int{"p": p, "m": m})
	}
}

// ---- fa.compact_fredholm.compact_svd ----

func genCompactSVD(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Um operador compacto diagonal tem entradas diagonais $a=%d$, $b=%d$ e $c=%d$. Calcule seu maior valor singular a partir da decomposição em valores singulares.", a, b, c)
		ex := fmt.Sprintf("Os valores singulares de um operador diagonal são os valores absolutos de suas entradas diagonais. O maior é $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("svd_max_singular", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(0, 9)
		b := limit(0, 9)
		c := limit(0, 9)
		ans := 0
		for _, v := range []int{a, b, c} {
			if v != 0 {
				ans++
			}
		}
		q := fmt.Sprintf("Um operador compacto diagonal tem entradas diagonais $a=%d$, $b=%d$ e $c=%d$. Calcule o número de valores singulares não nulos, que é igual ao posto.", a, b, c)
		ex := fmt.Sprintf("Contar as entradas não nulas entre %d, %d e %d dá %d, que é o número de valores singulares não nulos e o posto.", a, b, c, ans)
		return mkProblem("svd_rank_nonzero", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		ans := iabs(a) + iabs(b) + iabs(c)
		q := fmt.Sprintf("Um operador compacto diagonal tem entradas diagonais $a=%d$, $b=%d$ e $c=%d$. Calcule sua norma nuclear, a soma de seus valores singulares.", a, b, c)
		ex := fmt.Sprintf("Os valores singulares são os valores absolutos das entradas diagonais, então a norma nuclear é $|%d|+|%d|+|%d|=%d$.", a, b, c, ans)
		return mkProblem("svd_nuclear_sum", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}
