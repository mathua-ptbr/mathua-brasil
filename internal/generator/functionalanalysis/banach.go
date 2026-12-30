package functionalanalysis

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.banach_algebras.banach_algebra ----

func genBanachAlgebra(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 40)
		b := limit(2, 40)
		ans := a * b
		q := fmt.Sprintf("Em uma álgebra de Banach com unidade, dois elementos têm normas $\\|A\\|=%d$ e $\\|B\\|=%d$. Calcule a cota superior submultiplicativa exata $\\|A\\|\\cdot\\|B\\|$ para $\\|AB\\|$.", a, b)
		ex := fmt.Sprintf("A submultiplicatividade dá $\\|AB\\|\\le \\|A\\|\\cdot\\|B\\|=%d\\cdot %d=%d$.", a, b, ans)
		return mkProblem("ba_submultiplicative", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		d := limit(2, 20)
		k := limit(1, 30)
		a := d * k
		b := d * (k + 1)
		ans := b / (b - a)
		q := fmt.Sprintf("Em uma álgebra de Banach com unidade, um elemento $x$ tem norma $\\|x\\|=a/b=%d/%d$, que é estritamente menor que 1. Calcule a cota $b/(b-a)$ para $\\|(1-x)^{-1}\\|$ a partir da série de Neumann.", a, b)
		ex := fmt.Sprintf("A série de Neumann dá $\\|(1-x)^{-1}\\|\\le 1/(1-a/b)=b/(b-a)$. Com $a=%d$ e $b=%d$ isso é igual a $%d/%d=%d$.", a, b, b, b-a, ans)
		return mkProblem("ba_inverse_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		n := limit(2, 40)
		k := limit(1, 10)
		ans := k * n * (n + 1) / 2
		q := fmt.Sprintf("Considere a soma direta de $k=%d$ cópias da álgebra das matrizes reais triangulares superiores $n$ por $n$ com $n=%d$. Calcule a dimensão dessa álgebra de Banach de dimensão finita.", k, n)
		ex := fmt.Sprintf("Uma matriz triangular superior $n$ por $n$ é determinada por sua diagonal e seu triângulo superior, o que dá $n(n+1)/2$ entradas. Com $n=%d$ isso é %d entradas. Tomando $k=%d$ cópias, obtém-se $%d\\cdot %d=%d$.", n, n*(n+1)/2, k, k, n*(n+1)/2, ans)
		return mkProblem("ba_upper_triangular_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	}
}

// ---- fa.banach_algebras.units_group ----

func genUnitsGroup(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 20)
		k := limit(1, 30)
		a := d * k
		b := d * (k + 1)
		ans := b / (b - a)
		q := fmt.Sprintf("Um elemento $u$ do grupo de unidades de uma álgebra de Banach com unidade satisfaz $\\|1-u\\|=a/b=%d/%d$ com $a=%d$ e $b=%d$. Calcule a cota $b/(b-a)$ da série de Neumann para $\\|u^{-1}\\|$.", a, b, a, b)
		ex := fmt.Sprintf("Escreva $u=1-(1-u)$. Como $\\|1-u\\|=%d/%d<1$, $u$ é invertível e $u^{-1}=\\sum (1-u)^n$, logo $\\|u^{-1}\\|\\le 1/(1-%d/%d)=%d/%d=%d$.", a, b, a, b, b, b-a, ans)
		return mkProblem("unit_neumann_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	case 2:
		a := limit(1, 9)
		d := limit(1, 9)
		m := limit(1, 10)
		b := a * d * m
		ans := -(b / (a * d))
		q := fmt.Sprintf("A matriz triangular superior $A=\\begin{pmatrix}a&b\\\\0&d\\end{pmatrix}$ é invertível com $a=%d$, $b=%d$ e $d=%d$. Calcule a entrada $(1,2)$ de $A^{-1}$.", a, b, d)
		ex := fmt.Sprintf("Para uma matriz triangular superior 2 por 2 invertível, a inversa é $\\begin{pmatrix}1/a&-b/(ad)\\\\0&1/d\\end{pmatrix}$. Assim, a entrada $(1,2)$ é $-%d/(%d\\cdot %d)=%d$.", b, a, d, ans)
		return mkProblem("unit_triangular_inverse", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d})
	default:
		k := limit(1, 8)
		n := limit(2, 40)
		ans := k * n * n
		q := fmt.Sprintf("Calcule a dimensão do grupo de invertíveis da álgebra de Banach formada por $k=%d$ cópias da álgebra matricial completa $M_n(\\mathbb{R})$ com $n=%d$.", k, n)
		ex := fmt.Sprintf("O grupo linear geral $GL_n(\\mathbb{R})$ é um subconjunto aberto de $M_n(\\mathbb{R})$, então sua dimensão é $n^2=%d$. Tomando $k=%d$ cópias, obtém-se $%d\\cdot %d=%d$.", n*n, k, k, n*n, ans)
		return mkProblem("unit_group_dimension", kp, q, fmt.Sprint(ans), ex, map[string]int{"k": k, "n": n})
	}
}

// ---- fa.banach_algebras.spectrum ----

func genSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := a + b + c
		q := fmt.Sprintf("Uma matriz triangular superior 3 por 3 $A$ tem entradas diagonais $a=%d$, $b=%d$ e $c=%d$. Calcule a soma dos autovalores no espectro de $A$.", a, b, c)
		ex := fmt.Sprintf("Os autovalores de uma matriz triangular superior são suas entradas diagonais %d, %d e %d. A soma deles é $%d+%d+%d=%d$.", a, b, c, a, b, c, ans)
		return mkProblem("spec_sum_eigenvalues", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		a := limit(-12, 12)
		b := limit(-12, 12)
		ans := maxInt(a*a, b*b)
		q := fmt.Sprintf("Uma matriz triangular superior 2 por 2 $A$ tem autovalores $a=%d$ e $b=%d$. Pelo teorema do mapeamento espectral, calcule o raio espectral de $A^2$.", a, b)
		ex := fmt.Sprintf("O espectro de $A^2$ é o quadrado de cada valor espectral, então contém $%d^2=%d$ e $%d^2=%d$. O raio espectral é o máximo dos módulos, ou seja, %d.", a, a*a, b, b*b, ans)
		return mkProblem("spec_mapping_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(1, 6)
		b := limit(1, 6)
		c := limit(1, 6)
		ans := 1
		if b != a {
			ans++
		}
		if c != a && c != b {
			ans++
		}
		q := fmt.Sprintf("Uma matriz diagonal 3 por 3 tem entradas diagonais $a=%d$, $b=%d$ e $c=%d$. Calcule o número de pontos distintos em seu espectro.", a, b, c)
		ex := fmt.Sprintf("O espectro de uma matriz diagonal é o conjunto de suas entradas diagonais distintas. Comparando $a=%d$, $b=%d$ e $c=%d$, obtém-se %d valores espectrais distintos.", a, b, c, ans)
		return mkProblem("spec_distinct_eigenvalues", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	}
}

// ---- fa.banach_algebras.resolvent ----

func genResolvent(kp int) generator.Problem {
	switch kp {
	case 1:
		lam := limit(-12, 12)
		a := limit(-12, 12)
		b := limit(-12, 12)
		ans := minInt(iabs(lam-a), iabs(lam-b))
		q := fmt.Sprintf("Uma matriz triangular superior 2 por 2 $A$ tem autovalores $a=%d$ e $b=%d$. Calcule a distância de $\\lambda=%d$ ao espectro de $A$.", a, b, lam)
		ex := fmt.Sprintf("A distância ao espectro é o mínimo entre $|\\lambda-a|$ e $|\\lambda-b|$, ou seja, $\\min(|%d-%d|,|%d-%d|)=\\min(%d,%d)=%d$.", lam, a, lam, b, iabs(lam-a), iabs(lam-b), ans)
		return mkProblem("res_distance_spectrum", kp, q, fmt.Sprint(ans), ex, map[string]int{"lam": lam, "a": a, "b": b})
	case 2:
		d := limit(2, 15)
		k := limit(1, 25)
		r := d * k
		m := d * (k + 1)
		ans := r / (m - r)
		q := fmt.Sprintf("Um operador tem norma $\\|A\\|=r=%d$ e o ponto do resolvente satisfaz $|\\lambda|=M=%d$ com $M>r$. Calcule a cota do tipo Hille-Yosida $r/(M-r)$ para $\\|A\\|\\cdot\\|(\\lambda I-A)^{-1}\\|$.", r, m)
		ex := fmt.Sprintf("A série de Neumann dá $\\|(\\lambda I-A)^{-1}\\|\\le 1/(M-r)$. Multiplicando por $r=%d$, obtém-se $r/(M-r)=%d/%d=%d$.", r, r, m-r, ans)
		return mkProblem("res_neumann_ratio", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "m": m})
	default:
		lam := limit(-10, 10)
		a := limit(-10, 10)
		b := limit(-10, 10)
		ans := (lam - a) * (lam - b)
		q := fmt.Sprintf("Seja $A$ uma matriz triangular superior 2 por 2 com entradas diagonais $a=%d$ e $b=%d$. Para $\\lambda=%d$, calcule o determinante de $\\lambda I-A$, o denominador do resolvente.", a, b, lam)
		ex := fmt.Sprintf("A matriz $\\lambda I-A$ é triangular superior com entradas diagonais $\\lambda-a=%d-%d=%d$ e $\\lambda-b=%d-%d=%d$. Seu determinante é $%d\\cdot %d=%d$.", lam, a, lam-a, lam, b, lam-b, lam-a, lam-b, ans)
		return mkProblem("res_triangular_det", kp, q, fmt.Sprint(ans), ex, map[string]int{"lam": lam, "a": a, "b": b})
	}
}

// ---- fa.banach_algebras.spectral_radius ----

func genSpectralRadius(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(2, 12)
		k := limit(2, 6)
		ans := ipow(r, k)
		q := fmt.Sprintf("Um elemento de uma álgebra de Banach tem raio espectral $\\rho(A)=r=%d$. Calcule o raio espectral de $A^k$ para $k=%d$.", r, k)
		ex := fmt.Sprintf("O raio espectral é multiplicativo sob potências: $\\rho(A^k)=\\rho(A)^k=%d^%d=%d$.", r, k, ans)
		return mkProblem("sr_matrix_power_radius", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r, "k": k})
	case 2:
		n := limit(2, 6)
		r := limit(2, 12)
		p := ipow(r, n)
		ans := int(math.Round(math.Pow(float64(p), 1.0/float64(n))))
		q := fmt.Sprintf("Para um elemento $A$, a $n$-ésima potência tem norma $\\|A^n\\|=p=%d$ com $n=%d$. Calcule a $n$-ésima raiz de $p$, que é o valor candidato do raio espectral pela fórmula de Gelfand.", p, n)
		ex := fmt.Sprintf("A fórmula de Gelfand toma a $n$-ésima raiz de $\\|A^n\\|$. Como $%d^%d=%d$, a $n$-ésima raiz de $p=%d$ é %d.", r, n, p, p, ans)
		return mkProblem("sr_power_root", kp, q, fmt.Sprint(ans), ex, map[string]int{"p": p, "n": n})
	default:
		a := limit(-12, 12)
		b := limit(1, 25)
		d := limit(-12, 12)
		ans := maxInt(iabs(a), iabs(d))
		q := fmt.Sprintf("A matriz triangular superior $\\begin{pmatrix}a&b\\\\0&d\\end{pmatrix}$ tem $a=%d$, entrada fora da diagonal $b=%d$ e $d=%d$. Calcule seu raio espectral.", a, b, d)
		ex := fmt.Sprintf("O espectro é $\\{a,d\\}=\\{%d,%d\\}$, então o raio espectral é $\\max(|%d|,|%d|)=%d$. A entrada fora da diagonal %d não afeta o espectro.", a, d, a, d, ans, b)
		return mkProblem("sr_offdiag_irrelevance", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "d": d})
	}
}

// ---- fa.banach_algebras.gelfand_transform ----

func genGelfandTransform(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		j := limit(1, 3)
		vals := []int{a, b, c}
		ans := vals[j-1]
		q := fmt.Sprintf("Na álgebra de Banach comutativa $\\mathbb{C}^3$ com produto ponto a ponto, os caracteres são as avaliações nas coordenadas. Para o elemento $(%d,%d,%d)$, calcule o valor da transformada de Gelfand no caractere da coordenada $j=%d$.", a, b, c, j)
		ex := fmt.Sprintf("O caractere na coordenada $j=%d$ leva o elemento à sua %d-ésima entrada, que é %d.", j, j, ans)
		return mkProblem("gt_char_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "j": j})
	case 2:
		a := limit(-18, 18)
		b := limit(-18, 18)
		c := limit(-18, 18)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Na álgebra de Banach comutativa $\\mathbb{C}^3$, a norma da transformada de Gelfand é igual ao raio espectral. Para o elemento $(%d,%d,%d)$, calcule a norma do supremo de sua transformada de Gelfand.", a, b, c)
		ex := fmt.Sprintf("Os valores da transformada de Gelfand são %d, %d e %d, então sua norma do supremo é $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, a, b, c, ans)
		return mkProblem("gt_norm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		n := limit(2, 60)
		ans := n - 1
		q := fmt.Sprintf("A álgebra $\\mathbb{C}[x]/(x^n)$ com $n=%d$ é uma álgebra de Banach comutativa de dimensão finita cujo único caractere avalia em 0. Calcule a dimensão do núcleo de sua transformada de Gelfand, o radical.", n)
		ex := fmt.Sprintf("$\\mathbb{C}[x]/(x^%d)$ tem dimensão %d e sua transformada de Gelfand envia um polinômio ao seu termo constante. O núcleo é o ideal $(x)$, gerado por $x$ até $x^{n-1}$, então sua dimensão é $%d-1=%d$.", n, n, n, ans)
		return mkProblem("gt_radical_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	}
}

// ---- fa.banach_algebras.characters ----

func genCharacters(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 70)
		ans := n
		q := fmt.Sprintf("Seja $X$ um espaço compacto com $n=%d$ pontos. Calcule o número de homomorfismos de álgebra complexa não nulos (caracteres) da álgebra de Banach comutativa $C(X)$.", n)
		ex := fmt.Sprintf("Todo caráter de $C(X)$ é a avaliação em um ponto de $X$. Como $X$ tem %d pontos, $C(X)$ tem %d caracteres.", n, ans)
		return mkProblem("char_count_points", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := iabs(a - b)
		q := fmt.Sprintf("Uma matriz diagonal 2 por 2 $A$ tem autovalores $a=%d$ e $b=%d$. Os dois caracteres de sua álgebra comutativa gerada avaliam nesses valores espectrais. Calcule a distância entre os dois valores dos caracteres.", a, b)
		ex := fmt.Sprintf("Os valores dos caracteres são %d e %d, então sua distância é $|%d-%d|=%d$.", a, b, a, b, ans)
		return mkProblem("char_spectrum_gap", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		a := limit(-12, 12)
		c := limit(-15, 15)
		ans := a*a + c
		q := fmt.Sprintf("Um caráter $\\phi$ de uma álgebra de Banach comutativa satisfaz $\\phi(A)=a=%d$. Para um escalar $c=%d$ calcule $\\phi(A^2+cI)$ usando multiplicatividade e linearidade.", a, c)
		ex := fmt.Sprintf("Caracteres preservam produtos e enviam a identidade para 1, então $\\phi(A^2+cI)=\\phi(A)^2+c=%d^2+%d=%d$.", a, c, ans)
		return mkProblem("char_polynomial_relation", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "c": c})
	}
}

// ---- fa.banach_algebras.functional_calculus ----

func genFunctionalCalculus(kp int) generator.Problem {
	switch kp {
	case 1:
		lam := limit(-5, 5)
		k := limit(2, 5)
		ans := k * ipow(lam, k-1)
		q := fmt.Sprintf("Seja $J$ o bloco de Jordan 2 por 2 com autovalor $\\lambda=%d$ e um acima da diagonal. Para a função holomorfa $f(z)=z^k$ com $k=%d$ calcule a entrada $(1,2)$ de $f(J)$.", lam, k)
		ex := fmt.Sprintf("Para um bloco de Jordan, $f(J)$ tem $f(\\lambda)=\\lambda^k$ na diagonal e $f'(\\lambda)=k\\lambda^{k-1}$ acima da diagonal. Aqui a entrada $(1,2)$ é $%d\\cdot %d^{%d}=%d$.", k, lam, k-1, ans)
		return mkProblem("fc_jordan_derivative", kp, q, fmt.Sprint(ans), ex, map[string]int{"lam": lam, "k": k})
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		ans := a*a + b*b
		q := fmt.Sprintf("Seja $A$ um operador diagonal com autovalores $a=%d$ e $b=%d$. Usando o cálculo funcional holomorfo para $f(z)=z^2$ calcule o traço de $f(A)$.", a, b)
		ex := fmt.Sprintf("O cálculo funcional avalia $f$ no espectro, então $f(A)$ tem autovalores $%d^2$ e $%d^2$. Seu traço é $%d+%d=%d$.", a, b, a*a, b*b, ans)
		return mkProblem("fc_trace_poly", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	default:
		lam := limit(-12, 12)
		d := pickInt([]int{2, 4, 5, 10, 20, 25, 50, 100})
		ans := fmt2(1.0 / float64(d))
		c := lam - d
		q := fmt.Sprintf("Um operador diagonal tem autovalor $\\lambda=%d$. Para a função racional $f(z)=1/(z-c)$ com $c=%d$ e lacuna $d=%d$, que é holomorfa perto de $\\lambda$, calcule $f(\\lambda)$ arredondado para duas casas decimais.", lam, c, d)
		ex := fmt.Sprintf("Substituindo $\\lambda=%d$ em $f$ obtém-se $1/(%d-%d)=1/%d$, que é igual a %s com duas casas decimais.", lam, lam, c, d, ans)
		return mkProblem("fc_resolvent_eval", kp, q, ans, ex, map[string]int{"lam": lam, "d": d})
	}
}

// ---- fa.banach_algebras.cstar_algebra ----

func genCStarAlgebra(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(1, 80)
		ans := r * r
		q := fmt.Sprintf("Em uma álgebra C-star um elemento $a$ tem norma $\\|a\\|=r=%d$. Usando a identidade C-star calcule $\\|a^*a\\|$.", r)
		ex := fmt.Sprintf("A identidade C-star afirma que $\\|a^*a\\|=\\|a\\|^2$. Com $\\|a\\|=%d$ isso dá $%d^2=%d$.", r, r, ans)
		return mkProblem("cstar_norm_square", kp, q, fmt.Sprint(ans), ex, map[string]int{"r": r})
	case 2:
		n := limit(2, 60)
		ans := n * n
		q := fmt.Sprintf("A álgebra de matrizes completas $M_n(\\mathbb{C})$ com $n=%d$ é uma álgebra C-star com unidade sob a involução transposta conjugada. Calcule sua dimensão complexa.", n)
		ex := fmt.Sprintf("Uma matriz complexa $n$ por $n$ tem $n^2$ entradas complexas independentes, então $\\dim M_{%d}(\\mathbb{C})=%d^2=%d$.", n, n, ans)
		return mkProblem("cstar_matrix_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	default:
		a := limit(1, 14)
		b := limit(1, 10)
		if a >= 2*b {
			a = 2*b - 1
		}
		ans := fmt2(float64(a*a) / float64(4*b))
		q := fmt.Sprintf("Na álgebra C-star $C([0,1])$ considere $f(t)=a t-b t^2$ com $a=%d$ e $b=%d$, onde $0<a<2b$. Calcule a norma do supremo de $f$ arredondada para duas casas decimais.", a, b)
		ex := fmt.Sprintf("O máximo de $a t-b t^2$ ocorre em $t=a/(2b)=%d/%d$ e tem valor $a^2/(4b)=%d/%d$, que arredonda para %s.", a, 2*b, a*a, 4*b, ans)
		return mkProblem("cstar_poly_sup_norm", kp, q, ans, ex, map[string]int{"a": a, "b": b})
	}
}

// ---- fa.banach_algebras.gelfand_naimark ----

func genGelfandNaimark(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-20, 20)
		b := limit(-20, 20)
		c := limit(-20, 20)
		ans := maxAbs3(a, b, c)
		q := fmt.Sprintf("Em uma álgebra C-star comutativa com unidade, Gelfand-Naimark identifica a álgebra com funções contínuas em seu espaço de caracteres. Um elemento tem valores de caracteres %d, %d e %d. Calcule sua norma.", a, b, c)
		ex := fmt.Sprintf("A transformada de Gelfand é uma isometria, então a norma é o supremo dos valores absolutos dos caracteres: $\\max(|%d|,|%d|,|%d|)=%d$.", a, b, c, ans)
		return mkProblem("gn_norm_max_values", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	case 2:
		n := limit(2, 60)
		ans := n - 1
		q := fmt.Sprintf("Para a álgebra $C(X)$ com $X$ um conjunto finito de $n=%d$ pontos, calcule a dimensão do ideal maximal de funções que se anulam em um ponto escolhido.", n)
		ex := fmt.Sprintf("O ideal maximal de avaliação é o núcleo de um caráter sobrejetor sobre $\\mathbb{C}$, então sua codimensão é 1. Na álgebra %d-dimensional $C(X)$ sua dimensão é $%d-1=%d$.", n, n, ans)
		return mkProblem("gn_maximal_ideal_codim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	default:
		n := limit(2, 60)
		ans := n
		q := fmt.Sprintf("Seja $X$ um espaço de Hausdorff compacto finito com $n=%d$ pontos. Pelo teorema de Gelfand-Naimark a álgebra C-star comutativa $C(X)$ é a álgebra de todas as funções complexas em $X$. Calcule sua dimensão sobre $\\mathbb{C}$.", n)
		ex := fmt.Sprintf("Uma função em um conjunto com %d pontos é determinada por seus %d valores, então $C(X)$ tem dimensão %d.", n, n, ans)
		return mkProblem("gn_commutative_dim_points", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	}
}
