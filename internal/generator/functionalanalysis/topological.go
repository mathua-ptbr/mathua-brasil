package functionalanalysis

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ---- fa.topological_vs.locally_convex ----

func genLocallyConvex(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := maxInt(iabs(u), iabs(v))
		q := fmt.Sprintf("Em $\\mathbb{R}^2$ com a seminorma da caixa $p(x,y)=\\max(|x|/a,|y|/b)$, onde $a=%d$ e $b=%d$, avalie o funcional de Minkowski da caixa unitária em $(x,y)=(%d,%d)$ em coordenadas escalonadas $(x,y)=(a\\cdot %d,b\\cdot %d)$. Calcule o valor da gauge.", a, b, a*u, b*v, u, v)
		ex := fmt.Sprintf("O funcional de Minkowski da caixa $|x|\\le %d$ e $|y|\\le %d$ é $p(x,y)=\\max(|x|/%d,|y|/%d)$. Em $(%d,%d)$ isso é $\\max(%d,%d)=%d$.", a, b, a, b, a*u, b*v, iabs(u), iabs(v), ans)
		return mkProblem("lc_box_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	case 2:
		a := limit(1, 8)
		b := limit(1, 8)
		p, q, h := pythagoreanLegs()
		ans := h
		x := a * p
		y := b * q
		qq := fmt.Sprintf("Para a bola unitária elipsoidal $x^2/a^2+y^2/b^2\\le 1$ com semieixos $a=%d$ e $b=%d$, calcule o funcional de Minkowski no ponto $(x,y)=(a\\cdot %d,b\\cdot %d)$, que é igual a $(%d,%d)$.", a, b, p, q, x, y)
		ex := fmt.Sprintf("A gauge do elipsoide é $\\sqrt{x^2/a^2+y^2/b^2}$. Substituindo $x=%d$ e $y=%d$, obtém-se $\\sqrt{%d^2+%d^2}=%d$.", x, y, p, q, ans)
		return mkProblem("lc_ellipse_gauge", kp, qq, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "p": p, "q": q})
	default:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := iabs(u) + iabs(v)
		q := fmt.Sprintf("Para o losango ponderado $|x|/a+|y|/b\\le 1$ com $a=%d$ e $b=%d$, calcule o funcional de Minkowski no ponto escalonado $(x,y)=(a\\cdot u,b\\cdot v)$ com $u=%d$ e $v=%d$, ou seja, $(%d,%d)$.", a, b, u, v, a*u, b*v)
		ex := fmt.Sprintf("A gauge do losango ponderado é $|x|/%d+|y|/%d$. No ponto escalonado, isso se torna $|%d|+|%d|=%d$.", a, b, u, v, ans)
		return mkProblem("lc_diamond_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	}
}

// ---- fa.topological_vs.seminorms ----

func genSeminorms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 9)
		u := limit(-10, 10)
		v := limit(-12, 12)
		raw := a*u - v
		ans := iabs(raw)
		q := fmt.Sprintf("A função $p(x,y)=|a x-y|$ em $\\mathbb{R}^2$ é uma seminorma quando $a=%d$. Avalie $p$ no ponto $(x,y)=(%d,%d)$.", a, u, v)
		ex := fmt.Sprintf("Calcule $a x-y = %d\\cdot %d-%d = %d$, então $p=|%d|=%d$.", a, u, v, raw, raw, ans)
		return mkProblem("sem_linear_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "u": u, "v": v})
	case 2:
		a := limit(1, 9)
		b := limit(1, 9)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := maxInt(iabs(u), iabs(v))
		q := fmt.Sprintf("Uma seminorma em $\\mathbb{R}^2$ é a gauge $p(x,y)=\\max(|x|/a,|y|/b)$ da caixa ponderada com $a=%d$ e $b=%d$. Avalie-a no ponto escalonado $(x,y)=(a\\cdot u,b\\cdot v)$ com $u=%d$ e $v=%d$, ou seja, $(%d,%d)$.", a, b, u, v, a*u, b*v)
		ex := fmt.Sprintf("Substitua as coordenadas escalonadas: $|x|/%d=|%d|$ e $|y|/%d=|%d|$. O máximo delas é %d.", a, u, b, v, ans)
		return mkProblem("sem_weighted_box_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		a := limit(2, 8)
		b := limit(2, 8)
		u := limit(-12, 12)
		v := limit(-12, 12)
		ans := a*iabs(u) + b*iabs(v)
		q := fmt.Sprintf("Em $\\mathbb{R}^2$, defina a seminorma $\\ell^1$ ponderada $p(x,y)=a|x|+b|y|$ com $a=%d$ e $b=%d$. Calcule $p$ em $(x,y)=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("Os valores são $a|x|=%d\\cdot %d=%d$ e $b|y|=%d\\cdot %d=%d$. Somando-os, obtém-se %d.", a, iabs(u), a*iabs(u), b, iabs(v), b*iabs(v), ans)
		return mkProblem("sem_weighted_l1_gauge", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	}
}

// ---- fa.topological_vs.frechet ----

func genFrechet(kp int) generator.Problem {
	switch kp {
	case 1:
		r := limit(2, 9)
		n := limit(2, 12)
		scaled := ipow(r, n) - 1
		q := fmt.Sprintf("Em um espaço de Frechet, a métrica invariante por translação é $d(x,y)=\\sum_{k\\ge 1} r^{-k}\\min(1,p_k(x-y))$ com $r=%d$. Se $p_k=1$ para $k=1$ até $n=%d$ e $p_k=0$ para $k>n$, calcule $r^n(r-1)$ vezes a distância $d(x,y)$.", r, n)
		ex := fmt.Sprintf("A distância é a soma geométrica truncada $\\sum_{k=1}^{%d} %d^{-k} = (%d^{%d}-1)/(%d^{%d}\\cdot(%d-1))$. Multiplicando por $%d^{%d}\\cdot(%d-1)$, resta $%d^{%d}-1=%d$.", n, r, r, n, r, n, r, r, n, r, r, n, scaled)
		return mkProblem("frechet_scaled_metric", kp, q, fmt.Sprint(scaled), ex, map[string]int{"r": r, "n": n})
	case 2:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		ans := iabs(a) + iabs(b) + iabs(c)
		q := fmt.Sprintf("Para o espaço de sequências $s$ com seminormas $p_k(x)=\\sum_{i=1}^k |x_i|$, calcule $p_3$ no vetor $x=(%d,%d,%d)$.", a, b, c)
		ex := fmt.Sprintf("A seminorma $p_3$ soma os valores absolutos das três primeiras coordenadas: $|%d|+|%d|+|%d|=%d$.", a, b, c, ans)
		return mkProblem("frechet_seminorm_p3", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		d := limit(3, 25)
		k := limit(1, minInt(4, d))
		ans := 1
		for i := 0; i < k; i++ {
			ans *= d - i
		}
		q := fmt.Sprintf("Em $C^\\infty([0,1])$, use as seminormas das derivadas $p_k(f)=\\sup|f^{(k)}|$. Para $f(t)=t^d$ com $d=%d$, calcule $p_k(f)$ em $k=%d$.", d, k)
		ex := fmt.Sprintf("A $k$-ésima derivada de $t^%d$ é $%d!/(%d-%d)!$ vezes $t^{%d-%d}$. Seu valor em $t=1$ é o fatorial decrescente $%d = %d$.", d, d, d, k, d, k, ans, ans)
		return mkProblem("frechet_deriv_seminorm", kp, q, fmt.Sprint(ans), ex, map[string]int{"d": d, "k": k})
	}
}

// ---- fa.topological_vs.dual_pairs ----

func genDualPairs(kp int) generator.Problem {
	switch kp {
	case 1:
		a1 := limit(-8, 8)
		a2 := limit(-8, 8)
		a3 := limit(-8, 8)
		b1 := limit(-8, 8)
		b2 := limit(-8, 8)
		b3 := limit(-8, 8)
		ans := a1*b1 + a2*b2 + a3*b3
		q := fmt.Sprintf("No par dual $(\\mathbb{R}^3,\\mathbb{R}^3)$ com o emparelhamento bilinear padrão, avalie o emparelhamento de $x=(%d,%d,%d)$ e $f=(%d,%d,%d)$.", a1, a2, a3, b1, b2, b3)
		ex := fmt.Sprintf("O emparelhamento é a soma das coordenadas $%d\\cdot %d+%d\\cdot %d+%d\\cdot %d = %d$.", a1, b1, a2, b2, a3, b3, ans)
		return mkProblem("dual_pairing_value", kp, q, fmt.Sprint(ans), ex, map[string]int{"a1": a1, "a2": a2, "a3": a3, "b1": b1, "b2": b2, "b3": b3})
	case 2:
		a := limit(1, 12)
		b := limit(1, 12)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := a*iabs(u) + b*iabs(v)
		q := fmt.Sprintf("Seja $A=\\{x\\in\\mathbb{R}^2: |x_1|\\le a,\\ |x_2|\\le b\\}$ com $a=%d$ e $b=%d$. Calcule a função suporte $h_A(f)$ de seu emparelhamento polar em $f=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("A função suporte da caixa é $h_A(f)=%d|f_1|+%d|f_2|$. No $f$ dado, isso é $%d\\cdot %d+%d\\cdot %d=%d$.", a, b, a, iabs(u), b, iabs(v), ans)
		return mkProblem("dual_polar_support", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	default:
		p := limit(2, 9)
		m := limit(2, 20)
		val := float64(m*p) / float64(p-1)
		ans := fmt2(val)
		q := fmt.Sprintf("Para o expoente dual $q=p/(p-1)$ com $p=%d$, calcule $q$ vezes %d arredondado para duas casas decimais.", p, m)
		ex := fmt.Sprintf("Substituindo $p=%d$ obtém-se $q=%d/%d$. Multiplicando por %d resulta em $%d\\cdot %d/%d$, que arredonda para %s.", p, p, p-1, m, m, p, p-1, ans)
		return mkProblem("dual_holder_conjugate", kp, q, ans, ex, map[string]int{"p": p, "m": m})
	}
}

// ---- fa.topological_vs.weak_topology ----

func genWeakTopology(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		d := limit(-9, 9)
		n := limit(1, 4)
		vals := []int{a, b, c, d}
		ans := iabs(vals[n-1])
		q := fmt.Sprintf("Em $\\ell^2$, a base padrão $e_n$ converge fracamente para $0$. Contra o vetor fixo $f=(%d,%d,%d,%d)$, calcule $|\\langle e_n,f\\rangle|$ em $n=%d$.", a, b, c, d, n)
		ex := fmt.Sprintf("A $n$-ésima coordenada de $f$ é a $n$-ésima entrada na posição %d, então $|\\langle e_%d,f\\rangle|=|%d|=%d$.", n, n, vals[n-1], ans)
		return mkProblem("weak_coord_pairing", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "n": n})
	case 2:
		a := limit(-6, 6)
		b := limit(-6, 6)
		c := limit(-6, 6)
		d := limit(-6, 6)
		u := limit(-8, 8)
		v := limit(-8, 8)
		f1 := a*u + b*v
		f2 := c*u + d*v
		ans := maxInt(iabs(f1), iabs(f2))
		q := fmt.Sprintf("A topologia fraca em $\\mathbb{R}^2$ é gerada por $f_1(x,y)=a x+b y$ e $f_2(x,y)=c x+d y$ com $a=%d$, $b=%d$, $c=%d$ e $d=%d$. Calcule a seminorma fraca $\\max(|f_1(x)|,|f_2(x)|)$ em $x=(%d,%d)$.", a, b, c, d, u, v)
		ex := fmt.Sprintf("Calcule $f_1=%d\\cdot %d+%d\\cdot %d=%d$ e $f_2=%d\\cdot %d+%d\\cdot %d=%d$. O máximo de seus valores absolutos é %d.", a, u, b, v, f1, c, u, d, v, f2, ans)
		return mkProblem("weak_family_seminorm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c, "d": d, "u": u, "v": v})
	default:
		n := limit(2, 30)
		a := limit(2, 9)
		ans := n
		q := fmt.Sprintf("Em $\\mathbb{R}^n$ de dimensão finita, a topologia fraca é igual à topologia da norma. Para o vetor $x$ com $n=%d$ coordenadas todas iguais a $a=%d$, calcule a razão $(\\|x\\|_1)^2/(\\|x\\|_2)^2$.", n, a)
		ex := fmt.Sprintf("A norma $\\ell^1$ é $%d\\cdot %d=%d$ e a norma $\\ell^2$ ao quadrado é $%d\\cdot %d^2$. A norma $\\ell^1$ ao quadrado é $%d^2\\cdot %d^2$, então a razão é %d.", n, a, n*a, n, a, n, a, ans)
		return mkProblem("weak_finite_dim_ratio", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a})
	}
}

// ---- fa.topological_vs.weak_star_topology ----

func genWeakStarTopology(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-10, 10)
		b := limit(-10, 10)
		u := limit(-10, 10)
		v := limit(-10, 10)
		ans := a*u + b*v
		q := fmt.Sprintf("A topologia fraca-* em $(\\mathbb{R}^2)^*$ é gerada por avaliações pontuais. Calcule o funcional $f=(%d,%d)$ no vetor $x=(%d,%d)$.", a, b, u, v)
		ex := fmt.Sprintf("A avaliação pontual dá $f(x)=%d\\cdot %d+%d\\cdot %d=%d$.", a, u, b, v, ans)
		return mkProblem("ws_eval", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "u": u, "v": v})
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		val1 := a
		val2 := a*c + b
		ans := maxInt(iabs(val1), iabs(val2))
		q := fmt.Sprintf("Em $\\mathbb{R}^2$, use as seminormas de avaliação fraca-* em $x_1=(1,0)$ e $x_2=(c,1)$ com $c=%d$. Para o funcional $f=(a,b)$ com $a=%d$ e $b=%d$, calcule $\\max(|f(x_1)|,|f(x_2)|)$.", c, a, b)
		ex := fmt.Sprintf("Calcule $f(x_1)=%d$ e $f(x_2)=%d\\cdot %d+%d=%d$. O máximo dos valores absolutos é %d.", val1, a, c, b, val2, ans)
		return mkProblem("ws_seminorm_max", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b, "c": c})
	default:
		n := limit(2, 12)
		m := limit(1, 9)
		ans := ipow(2, n)
		q := fmt.Sprintf("Pela compacidade fraca-*, a bola fechada de raio $m=%d$ em $\\ell_\\infty^n$ com $n=%d$ é compacta. Calcule o número de pontos extremos da bola unitária de $\\ell_\\infty^n$ que determinam seus vértices.", m, n)
		ex := fmt.Sprintf("Cada uma das %d coordenadas de um ponto extremo deve ter valor absoluto 1 com um sinal independente, então há $2^%d=%d$ vetores de sinais. O raio %d escala suas coordenadas sem alterar a contagem.", n, n, ans, m)
		return mkProblem("ws_extreme_signs", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	}
}

// ---- fa.topological_vs.alaoglu ----

func genAlaoglu(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 25)
		r := limit(1, 25)
		ans := m * r
		q := fmt.Sprintf("Banach-Alaoglu mantém a bola dual fechada compacta. Se $\\|f\\|\\le M=%d$ e $\\|x\\|\\le R=%d$, calcule a cota superior garantida $M\\cdot R$ para $|f(x)|$.", m, r)
		ex := fmt.Sprintf("Pela definição da norma dual, $|f(x)|\\le \\|f\\|\\cdot\\|x\\|\\le %d\\cdot %d=%d$.", m, r, ans)
		return mkProblem("alaoglu_dual_bound", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "r": r})
	case 2:
		n := limit(2, 12)
		m := limit(1, 9)
		ans := ipow(2, n)
		q := fmt.Sprintf("Considere a bola fechada de raio $m=%d$ no dual de $\\ell^1_n$ com $n=%d$, que é compacta por Banach-Alaoglu. Calcule o número de pontos extremos da bola unitária desse espaço dual $\\ell_\\infty^n$.", m, n)
		ex := fmt.Sprintf("Os pontos extremos da bola unitária de $\\ell_\\infty^n$ são os %d vetores de sinais com cada coordenada igual a mais ou menos um, dando $2^%d=%d$ pontos extremos. Reescalar por %d não altera seu número.", n, n, ans, m)
		return mkProblem("alaoglu_extreme_signs", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "m": m})
	default:
		n := limit(2, 20)
		a := limit(1, 15)
		m := limit(1, 12)
		ans := m * n * a
		q := fmt.Sprintf("Seja $x\\in\\ell^1_n$ com $n=%d$ coordenadas cada uma igual a $a=%d$. Calcule o máximo de $|f(x)|$ sobre a bola dual $\\|f\\|_\\infty\\le m$ com $m=%d$, cuja compacidade é a forma de dimensão finita de Banach-Alaoglu.", n, a, m)
		ex := fmt.Sprintf("A norma dual de $\\ell^1$ é a norma $\\ell^\\infty$, então $\\max |f(x)|=\\|f\\|_\\infty\\cdot\\|x\\|_1=%d\\cdot(%d\\cdot %d)=%d$.", m, n, a, ans)
		return mkProblem("alaoglu_support_ones", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a, "m": m})
	}
}

// ---- fa.topological_vs.krein_milman ----

func genKreinMilman(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 35)
		r := limit(1, 12)
		ans := 2 * n
		q := fmt.Sprintf("A bola de raio $r=%d$ em $\\ell^1_n$ com $n=%d$ é a envoltória convexa fechada de seus pontos extremos. Calcule o número de pontos extremos dessa bola.", r, n)
		ex := fmt.Sprintf("Os pontos extremos da bola $\\ell^1$ são os vetores coordenados mais e menos $r e_i$ para $i=1$ até %d, o que dá $2\\cdot %d=%d$. O raio positivo $r=%d$ apenas escala suas coordenadas.", n, n, ans, r)
		return mkProblem("km_l1_ball_extremes", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	case 2:
		n := limit(2, 35)
		r := limit(1, 12)
		ans := n + 1
		q := fmt.Sprintf("O simplex $\\{x\\in\\mathbb{R}^n: x_i\\ge 0,\\ \\sum x_i\\le r\\}$ tem $n=%d$ e $r=%d$. Calcule o número de pontos extremos desse simplex.", n, r)
		ex := fmt.Sprintf("Os vértices do simplex são 0 e os %d vetores $r e_i$, dando $1+%d=%d$ pontos extremos. O raio positivo $r=%d$ não altera a contagem.", n, n, ans, r)
		return mkProblem("km_simplex_extremes", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "r": r})
	default:
		n := limit(2, 15)
		k := limit(1, n-1)
		a := limit(1, 9)
		b := limit(1, 9)
		ans := k*a + (n-k)*b
		q := fmt.Sprintf("O segmento entre os pontos extremos $P=(n A,0)$ e $Q=(0,n B)$ com $n=%d$, $A=%d$ e $B=%d$ é um conjunto convexo compacto. No peso baricêntrico $k/n$ sobre $P$ com $k=%d$, calcule a soma das coordenadas do ponto resultante.", n, a, b, k)
		ex := fmt.Sprintf("A combinação convexa é $(k A,(n-k)B)=(%d,%d)$. Sua soma de coordenadas é $%d+%d=%d$.", k*a, (n-k)*b, k*a, (n-k)*b, ans)
		return mkProblem("km_segment_combination", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k, "a": a, "b": b})
	}
}

// ---- fa.topological_vs.extreme_points ----

func genExtremePoints(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 12)
		a := limit(1, 9)
		ans := n * ipow(2, n-1)
		q := fmt.Sprintf("O cubo $[0,a]^n$ com $n=%d$ e comprimento de lado $a=%d$ é um politopo cujas faces são determinadas por seus pontos extremos. Calcule o número de arestas desse cubo $n$-dimensional.", n, a)
		ex := fmt.Sprintf("Um cubo em dimensão %d tem $2^%d$ vértices e cada vértice tem %d arestas incidentes, então o número de arestas é $%d\\cdot 2^%d = %d$. O comprimento do lado %d não afeta a combinatória.", n, n-1, n, n, n-1, ans, a)
		return mkProblem("ext_cube_edges", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "a": a})
	case 2:
		n := limit(2, 16)
		k := limit(1, n-1)
		a := limit(1, 9)
		ans := n - k
		q := fmt.Sprintf("No cubo $[0,a]^n$ com $n=%d$ e $a=%d$, considere a face obtida fixando $k=%d$ coordenadas em vértices escolhidos. Calcule a dimensão dessa face.", n, a, k)
		ex := fmt.Sprintf("Fixar %d das %d coordenadas deixa %d coordenadas livres, então a face tem dimensão $%d-%d=%d$.", k, n, n-k, n, k, ans)
		return mkProblem("ext_cube_face_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n, "k": k, "a": a})
	default:
		m := limit(2, 20)
		a := limit(1, 9)
		ans := 4 * m
		q := fmt.Sprintf("Tome o produto da bola unitária $\\ell^1$ em $\\mathbb{R}^m$ com $m=%d$ e o intervalo $[0,a]$ com $a=%d$. Calcule o número de pontos extremos desse conjunto convexo produto.", m, a)
		ex := fmt.Sprintf("A bola $\\ell^1$ em $\\mathbb{R}^%d$ tem $2\\cdot %d=%d$ pontos extremos e o intervalo tem 2 extremidades. Os pontos extremos do produto são pares de pontos extremos, dando $2\\cdot %d\\cdot 2=%d$.", m, m, 2*m, m, ans)
		return mkProblem("ext_product_vertices", kp, q, fmt.Sprint(ans), ex, map[string]int{"m": m, "a": a})
	}
}

// ---- fa.topological_vs.reflexive ----

func genReflexive(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 60)
		ans := n
		q := fmt.Sprintf("Seja $X$ um espaço de Banach de dimensão finita $n=%d$ sobre $\\mathbb{R}$. Calcule a dimensão de seu bidual $X^{**}$ sob o mapa de avaliação canônico.", n)
		ex := fmt.Sprintf("Um espaço de dimensão finita é isomorfo ao seu dual, então $\\dim X^*=\\dim X=%d$ e $\\dim X^{**}=\\dim X^*=%d$. O mapa canônico é um isomorfismo, confirmando a reflexividade.", n, ans)
		return mkProblem("refl_double_dual_dim", kp, q, fmt.Sprint(ans), ex, map[string]int{"n": n})
	case 2:
		s := limit(1, 12)
		p, qLeg, h := pythagoreanLegs()
		ans := s * h
		y1 := s * p
		y2 := s * qLeg
		q := fmt.Sprintf("Em um espaço de Hilbert, o funcional de Riesz $f_y(x)=\\langle x,y\\rangle$ tem norma $\\|y\\|$. Para o vetor $y=(%d,%d)$ escrito como $s\\cdot(p,q)$ com $s=%d$, $p=%d$ e $q=%d$, calcule a norma de $f_y$.", y1, y2, s, p, qLeg)
		ex := fmt.Sprintf("O vetor é %d vezes $(%d,%d)$, cujo comprimento é %d. Assim, $\\|y\\|=%d\\cdot %d=%d$.", s, p, qLeg, h, s, h, ans)
		return mkProblem("refl_riesz_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"s": s, "p": p, "q": qLeg})
	default:
		a := limit(-15, 15)
		b := limit(-15, 15)
		ans := maxInt(iabs(a), iabs(b))
		q := fmt.Sprintf("No espaço reflexivo $\\mathbb{R}^2$ com a norma $\\ell^1$, considere o funcional linear $f(x,y)=a x+b y$ com $a=%d$ e $b=%d$. Calcule a norma dual de $f$ em $\\ell^\\infty$.", a, b)
		ex := fmt.Sprintf("A norma dual de um funcional linear em $\\ell^1_2$ é o máximo dos valores absolutos de seus coeficientes, então $\\max(|%d|,|%d|)=%d$.", a, b, ans)
		return mkProblem("refl_dual_l1_norm", kp, q, fmt.Sprint(ans), ex, map[string]int{"a": a, "b": b})
	}
}
