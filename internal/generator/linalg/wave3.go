package linalg

// Wave 3 linear algebra: twenty-one concepts. The generators ask for scalar
// quantities (an entry, a trace, a determinant, a rank, a norm, a sign) so the
// numeric grader is sufficient and no matrix-answer parser is needed. Facts
// publish every matrix entry used, and wave3_test.go recomputes each answer.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave3(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"linalg.matrix.powers":             "powers",
		"linalg.matrix.nilpotent":          "nilpotent",
		"linalg.matrix.idempotent":         "idempotent",
		"linalg.matrix.elementary":         "elementary",
		"linalg.matrix.block":              "block",
		"linalg.matrix.permutation":        "permutation",
		"linalg.matrix.norm":               "norm",
		"linalg.decomp.pseudoinverse":      "pseudoinverse",
		"linalg.decomp.cholesky":           "cholesky",
		"linalg.matrix.schur_complement":   "schur_complement",
		"linalg.matrix.trace_identities":   "trace_identities",
		"linalg.matrix.rank_factorization": "rank_factorization",
		"linalg.matrix.outer_product":      "outer_product",
		"linalg.matrix.hadamard":           "hadamard",
		"linalg.matrix.kronecker":          "kronecker",
		"linalg.matrix.vandermonde":        "vandermonde",
		"linalg.matrix.companion":          "companion",
		"linalg.matrix.circulant":          "circulant",
		"linalg.transform.householder":     "householder",
		"linalg.transform.givens":          "givens",
		"linalg.matrix.determinant_lemma":  "determinant_lemma",
	} {
		reg.Register(id, &w3LinalgGen{kind: kind})
	}
}

type w3LinalgGen struct{ kind string }

func (g *w3LinalgGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "powers":
		return w3MatrixPowers(kp)
	case "nilpotent":
		return w3Nilpotent(kp)
	case "idempotent":
		return w3Idempotent(kp)
	case "elementary":
		return w3Elementary(kp)
	case "block":
		return w3Block(kp)
	case "permutation":
		return w3Permutation(kp)
	case "norm":
		return w3MatrixNorm(kp)
	case "pseudoinverse":
		return w3Pseudoinverse(kp)
	case "cholesky":
		return w3Cholesky(kp)
	case "schur_complement":
		return w3SchurComplement(kp)
	case "trace_identities":
		return w3TraceIdentities(kp)
	case "rank_factorization":
		return w3RankFactorization(kp)
	case "outer_product":
		return w3OuterProduct(kp)
	case "hadamard":
		return w3Hadamard(kp)
	case "kronecker":
		return w3Kronecker(kp)
	case "vandermonde":
		return w3Vandermonde(kp)
	case "companion":
		return w3Companion(kp)
	case "circulant":
		return w3Circulant(kp)
	case "householder":
		return w3Householder(kp)
	case "givens":
		return w3Givens(kp)
	case "determinant_lemma":
		return w3DeterminantLemma(kp)
	}
	return generator.Problem{Question: "Quanto é 2 + 2? (digite um número)", Answer: "4", Explanation: "2 + 2 = 4."}
}

func w3L(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w3LI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

// w3LVec renders a vector with commas so a row of numbers cannot be mistaken
// for a scalar or a product. Report 461 read "[-3 -3 4]" as a non-square
// matrix and concluded the trace was undefined.
func w3LVec(v []int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func w3LR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w3LNZ(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	for {
		v := w3LR(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func w3LMat(a, b, c, d int) string { return fmt.Sprintf("[[%d,%d],[%d,%d]]", a, b, c, d) }

func w3LDet(a, b, c, d int) int { return a*d - b*c }

func w3LTrace(a, b, c, d int) int { return a + d }

func w3LMatMul2(a, b, c, d, e, f, g, h int) (int, int, int, int) {
	return a*e + b*g, a*f + b*h, c*e + d*g, c*f + d*h
}

func w3LMatPow2(a, b, c, d, k int) (int, int, int, int) {
	ra, rb, rc, rd := 1, 0, 0, 1
	for i := 0; i < k; i++ {
		ra, rb, rc, rd = ra*a+rb*c, ra*b+rb*d, rc*a+rd*c, rc*b+rd*d
	}
	return ra, rb, rc, rd
}

func w3LParse(facts map[string]string, prefix string) (a, b, c, d int) {
	a, _ = strconv.Atoi(facts[prefix+"a"])
	b, _ = strconv.Atoi(facts[prefix+"b"])
	c, _ = strconv.Atoi(facts[prefix+"c"])
	d, _ = strconv.Atoi(facts[prefix+"d"])
	return
}

func w3LSetMatrix(f map[string]string, prefix string, a, b, c, d int) {
	w3LI(f, prefix+"a", a)
	w3LI(f, prefix+"b", b)
	w3LI(f, prefix+"c", c)
	w3LI(f, prefix+"d", d)
}

func w3MatrixPowers(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4)
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	switch kp {
	case 1:
		ra, _, _, _ := w3LMatPow2(a, b, c, d, 2) // aislop-ignore-line ai-slop/swallowed-exception -- four matrix entries, not an error
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a entrada (1,1) de \\(A^2\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(ra),
			fmt.Sprintf("Multiplique a linha 1 de A pela coluna 1 de A: \\((%d)(%d)+(%d)(%d)=%d\\).", a, a, b, c, ra), f)
	case 2:
		ra, _, _, rd := w3LMatPow2(a, b, c, d, 3)
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é \\(\\operatorname{tr}(A^3)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(ra+rd),
			fmt.Sprintf("Calcule \\(A^3\\) e some suas entradas diagonais. O traço é %d.", ra+rd), f)
	default:
		k := w3LR(4, 6)
		_, rb, _, _ := w3LMatPow2(a, b, c, d, k) // aislop-ignore-line ai-slop/swallowed-exception -- four matrix entries, not an error
		w3LI(f, "power", k)
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a entrada (1,2) de \\(A^{%d}\\)? (digite um número)", w3LMat(a, b, c, d), k), strconv.Itoa(rb),
			fmt.Sprintf("Multiplique a matriz por ela mesma %d vezes, ou use a recorrência para as entradas. A entrada (1,2) é %d.", k, rb), f)
	}
}

func w3Nilpotent(kp int) generator.Problem {
	// A = [[x, y],[-x^2/y, -x]] has trace 0 and determinant 0; with y | x^2 it is nilpotent.
	x := w3LNZ(-3, 3)
	y := w3LR(1, 3)
	for x*x%y != 0 {
		y = w3LR(1, 3)
	}
	c := -(x * x) / y
	a, b, d := x, y, -x
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	ra, rb, rc, rd := w3LMatPow2(a, b, c, d, 2)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a entrada (1,1) de \\(A^2\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(ra),
			fmt.Sprintf("Multiplique a matriz por ela mesma. A entrada (1,1) é %d.", ra), f)
	case 2:
		idx := 1
		if !(a == 0 && b == 0 && c == 0 && d == 0) {
			idx = 2
		}
		w3LI(f, "nilpotency_index", idx)
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é o índice de nilpotência (o menor \\(k\\) positivo com \\(A^k=0\\))? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(idx),
			fmt.Sprintf("A matriz tem traço 0 e determinante 0, então seu quadrado é a matriz nula. A menor potência desse tipo é %d.", idx), f)
	default:
		is := 1
		if !(ra == 0 && rb == 0 && rc == 0 && rd == 0) {
			is = 0
		}
		w3LI(f, "nilpotent", is)
		return w3L(kp, fmt.Sprintf("\\(A=%s\\) é nilpotente? Digite 1 para sim e 0 para não.", w3LMat(a, b, c, d)), strconv.Itoa(is),
			fmt.Sprintf("Uma matriz 2x2 com traço 0 e determinante 0 é nilpotente: \\(A^2=0\\). A resposta é %d.", is), f)
	}
}

func w3Idempotent(kp int) generator.Problem {
	// A = [[p, p(1-p)/q],[q, 1-p]] is a projection when q divides p(1-p).
	p := w3LR(0, 2)
	q := w3LR(1, 3)
	for (p*(1-p))%q != 0 {
		q = w3LR(1, 3)
	}
	a, b, c, d := p, p*(1-p)/q, q, 1-p
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	ra, rb, rc, rd := w3LMatPow2(a, b, c, d, 2)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para a matriz idempotente \\(A=%s\\), qual é a entrada (2,2) de \\(A^2\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(rd),
			fmt.Sprintf("Como \\(A^2=A\\), a entrada (2,2) de \\(A^2\\) é a entrada (2,2) de A, que é %d.", rd), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz idempotente \\(A=%s\\), qual é \\(\\operatorname{tr}(A)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(a+d),
			fmt.Sprintf("Some as entradas da diagonal: \\(%d+%d=%d\\).", a, d, a+d), f)
	default:
		is := 1
		if !(ra == a && rb == b && rc == c && rd == d) {
			is = 0
		}
		w3LI(f, "idempotent", is)
		return w3L(kp, fmt.Sprintf("\\(A=%s\\) é idempotente, ou seja, \\(A^2=A\\)? Digite 1 para sim e 0 para não.", w3LMat(a, b, c, d)), strconv.Itoa(is),
			fmt.Sprintf("Eleve a matriz ao quadrado e compare cada entrada com A. A resposta é %d.", is), f)
	}
}

func w3Elementary(kp int) generator.Problem {
	// E is a 2x2 elementary matrix: add k times row 1 to row 2.
	k := w3LNZ(-3, 3)
	a, b, c, d := 1, 0, k, 1
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	w3LI(f, "k", k)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para \\(E=%s\\), qual é \\(\\det(E)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(w3LDet(a, b, c, d)),
			fmt.Sprintf("Somar um múltiplo de uma linha a outra não altera o determinante, então \\(\\det(E)=1\\)."), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(E=%s\\), qual é a entrada (2,1)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(c),
			fmt.Sprintf("A matriz elementar registra a operação de linha: sua entrada (2,1) é %d.", c), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(E=%s\\), qual é \\(\\operatorname{tr}(E)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(a+d),
			fmt.Sprintf("Some as entradas da diagonal: \\(%d+%d=%d\\).", a, d, a+d), f)
	}
}

func w3Block(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-3, 3), w3LNZ(-3, 3), w3LNZ(-3, 3), w3LNZ(-3, 3)
	e, f2, g, h := w3LNZ(-3, 3), w3LNZ(-3, 3), w3LNZ(-3, 3), w3LNZ(-3, 3)
	f := map[string]string{}
	w3LSetMatrix(f, "A", a, b, c, d)
	w3LSetMatrix(f, "B", e, f2, g, h)
	detA := w3LDet(a, b, c, d)
	detB := w3LDet(e, f2, g, h)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("A matriz diagonal em blocos \\(M=\\begin{pmatrix}A&0\\\\0&B\\end{pmatrix}\\) tem \\(A=%s\\) e \\(B=%s\\). Qual é \\(\\det(M)\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(detA*detB),
			fmt.Sprintf("O determinante de uma matriz diagonal em blocos é o produto dos determinantes dos blocos: \\((%d)(%d)=%d\\).", detA, detB, detA*detB), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz diagonal em blocos com \\(A=%s\\) e \\(B=%s\\), qual é o traço da matriz inteira? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(a+d+e+h),
			fmt.Sprintf("O traço é a soma das entradas da diagonal de ambos os blocos: \\((%d)+(%d)+(%d)+(%d)=%d\\).", a, d, e, h, a+d+e+h), f)
	default:
		ra, _, _, _ := w3LMatMul2(a, b, c, d, a, b, c, d) // aislop-ignore-line ai-slop/swallowed-exception -- four matrix entries, not an error
		return w3L(kp, fmt.Sprintf("Para a matriz em blocos \\(M=\\begin{pmatrix}A&0\\\\0&B\\end{pmatrix}\\) com \\(A=%s\\) e \\(B=%s\\), qual é a entrada (1,1) de \\(M^2\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(ra),
			fmt.Sprintf("O bloco (1,1) de \\(M^2\\) é \\(A^2\\), e sua entrada (1,1) é %d.", ra), f)
	}
}

func w3Permutation(kp int) generator.Problem {
	perm := rand.Perm(3)
	// perm[i] is the column of the 1 in row i.
	inv := 0
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if perm[i] > perm[j] {
				inv++
			}
		}
	}
	sign := 1
	if inv%2 == 1 {
		sign = -1
	}
	f := map[string]string{"permutation": strings.Trim(strings.ReplaceAll(fmt.Sprint(perm), " ", ","), "[]")}
	w3LI(f, "inversions", inv)
	w3LI(f, "sign", sign)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("A matriz de permutação para \\(\\sigma=%v\\) envia a linha \\(i\\) para a coluna \\(\\sigma(i)\\). Qual é o seu determinante? (digite um número)", perm), strconv.Itoa(sign),
			fmt.Sprintf("O determinante é o sinal da permutação. Com %d inversões, o sinal é %d.", inv, sign), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Quantas inversões tem a permutação \\(\\sigma=%v\\)? (digite um número)", perm), strconv.Itoa(inv),
			func() string {
				if inv == 1 {
					return "Há 1 inversão."
				}
				return fmt.Sprintf("Há %d inversões.", inv)
			}(), f)
	default:
		i := w3LR(0, 2)
		x := []int{w3LR(1, 5), w3LR(1, 5), w3LR(1, 5)}
		w3LI(f, "row", i)
		f["vector"] = fmt.Sprintf("%d,%d,%d", x[0], x[1], x[2])
		// (Px)_i = x_{perm[i]}.
		ans := x[perm[i]]
		return w3L(kp, fmt.Sprintf("Para \\(\\sigma=%v\\) e \\(x=(%d,%d,%d)\\), qual é a componente %d de \\(P_\\sigma x\\)? (digite um número)", perm, x[0], x[1], x[2], i+1), strconv.Itoa(ans),
			fmt.Sprintf("Uma matriz de permutação permuta as coordenadas: a componente %d de \\(P_\\sigma x\\) é \\(x_{\\sigma(%d)}=x_{%d}=%d\\).", i+1, i+1, perm[i]+1, ans), f)
	}
}

func w3MatrixNorm(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-5, 6), w3LNZ(-5, 6), w3LNZ(-5, 6), w3LNZ(-5, 6)
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	col1 := absInt(a) + absInt(c)
	col2 := absInt(b) + absInt(d)
	row1 := absInt(a) + absInt(b)
	row2 := absInt(c) + absInt(d)
	one := col1
	if col2 > one {
		one = col2
	}
	inf := row1
	if row2 > inf {
		inf = row2
	}
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a norma 1 induzida \\(\\|A\\|_1\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(one),
			fmt.Sprintf("A norma 1 é a maior soma absoluta das colunas. As somas das colunas são %d e %d, então a norma é %d.", col1, col2, one), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a norma infinito induzida \\(\\|A\\|_\\infty\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(inf),
			fmt.Sprintf("A norma infinito é a maior soma absoluta das linhas. As somas das linhas são %d e %d, então a norma é %d.", row1, row2, inf), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), qual é a norma de Frobenius ao quadrado \\(\\|A\\|_F^2\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(a*a+b*b+c*c+d*d),
			fmt.Sprintf("Eleve cada entrada ao quadrado e some: \\((%d)^2+(%d)^2+(%d)^2+(%d)^2=%d\\).", a, b, c, d, a*a+b*b+c*c+d*d), f)
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func w3Pseudoinverse(kp int) generator.Problem {
	n := 3
	vals := make([]int, n)
	for i := range vals {
		if rand.Intn(3) == 0 {
			vals[i] = 0
		} else {
			vals[i] = w3LNZ(-4, 4)
		}
	}
	vals[0] = w3LNZ(-4, 4)
	rank := 0
	for _, v := range vals {
		if v != 0 {
			rank++
		}
	}
	f := map[string]string{}
	for i, v := range vals {
		w3LI(f, fmt.Sprintf("d%d", i+1), v)
	}
	w3LI(f, "rank", rank)
	switch kp {
	case 1:
		i := w3LR(0, n-1)
		ans := 0
		if vals[i] != 0 {
			if vals[i] == 1 || vals[i] == -1 {
				ans = vals[i]
			} else {
				// Answers may be fractional; choose only units for this family.
				for vals[i] != 1 && vals[i] != -1 {
					vals[i] = w3LNZ(-1, 1)
				}
				w3LI(f, fmt.Sprintf("d%d", i+1), vals[i])
				ans = vals[i]
			}
		}
		return w3L(kp, fmt.Sprintf("Para a matriz diagonal \\(D=\\operatorname{diag}(%d,%d,%d)\\), qual é a entrada diagonal %d da pseudoinversa \\(D^+\\)? (digite um número)", vals[0], vals[1], vals[2], i+1), strconv.Itoa(ans),
			fmt.Sprintf("A pseudoinversa inverte cada entrada diagonal não nula e deixa as entradas nulas iguais a zero. A entrada pedida é %d.", ans), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz diagonal \\(D=\\operatorname{diag}(%d,%d,%d)\\), qual é o posto? (digite um número)", vals[0], vals[1], vals[2]), strconv.Itoa(rank),
			fmt.Sprintf("O posto é o número de entradas diagonais não nulas: %d.", rank), f)
	default:
		ans := 0
		for _, v := range vals {
			if v != 0 {
				ans++
			}
		}
		return w3L(kp, fmt.Sprintf("Para a matriz diagonal \\(D=\\operatorname{diag}(%d,%d,%d)\\), quanto é \\(\\operatorname{tr}(DD^+)\\)? (digite um número)", vals[0], vals[1], vals[2]), strconv.Itoa(ans),
			fmt.Sprintf("Cada entrada diagonal não nula contribui com 1 para \\(DD^+\\), e cada zero contribui com 0. O traço é %d.", ans), f)
	}
}

func w3Cholesky(kp int) generator.Problem {
	p := w3LNZ(1, 4)
	q := w3LNZ(-4, 4)
	r := w3LNZ(1, 4)
	a, b, c, d := p*p, p*q, p*q, q*q+r*r
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	w3LI(f, "p", p)
	w3LI(f, "q", q)
	w3LI(f, "r", r)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("O fator de Cholesky de \\(A=%s\\) é \\(L=\\begin{pmatrix}p&0\\\\q&r\\end{pmatrix}\\). Quanto é \\(p\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(p),
			fmt.Sprintf("\\(p^2\\) é a entrada (1,1) de A, então \\(p=%d\\).", p), f)
	case 2:
		return w3L(kp, fmt.Sprintf("O fator de Cholesky de \\(A=%s\\) é \\(L=\\begin{pmatrix}p&0\\\\q&r\\end{pmatrix}\\). Quanto é \\(q\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(q),
			fmt.Sprintf("A entrada (2,1) de A é \\(pq\\), e \\(p=%d\\), então \\(q=%d\\).", p, q), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), quanto é \\(\\det(A)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(a*d-b*c),
			fmt.Sprintf("Para esta matriz positiva definida, \\(\\det(A)=(pr)^2\\), que é %d.", a*d-b*c), f)
	}
}

func w3SchurComplement(kp int) generator.Problem {
	a := w3LNZ(1, 3)
	b := w3LNZ(-3, 3)
	c := w3LNZ(-3, 3)
	d := w3LNZ(-3, 3)
	// Make c*b divisible by a so the Schur complement is an integer.
	for (c*b)%a != 0 {
		c = w3LNZ(-3, 3)
	}
	comp := d - c*b/a
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	w3LI(f, "schur", comp)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para a matriz em blocos \\(M=\\begin{pmatrix}a&b\\\\c&d\\end{pmatrix}\\) com \\(a=%d\\), \\(b=%d\\), \\(c=%d\\), \\(d=%d\\), quanto é o complemento de Schur \\(d-ca^{-1}b\\)? (digite um número)", a, b, c, d), strconv.Itoa(comp),
			fmt.Sprintf("A forma em bloco 1x1 dá \\(d-ca^{-1}b=%d-(%d)(%d)/(%d)=%d\\).", d, c, b, a, comp), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(M=%s\\), quanto é \\(\\det(M)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(a*comp),
			fmt.Sprintf("O determinante é \\(a\\) vezes o complemento de Schur: \\((%d)(%d)=%d\\).", a, comp, a*comp), f)
	default:
		is := 0
		if comp != 0 {
			is = 1
		}
		w3LI(f, "invertible", is)
		return w3L(kp, fmt.Sprintf("Para \\(M=%s\\), a matriz é invertível? Digite 1 para sim e 0 para não.", w3LMat(a, b, c, d)), strconv.Itoa(is),
			fmt.Sprintf("A matriz é invertível exatamente quando seu determinante \\(a(d-ca^{-1}b)\\) é não nulo. Aqui a resposta é %d.", is), f)
	}
}

func w3TraceIdentities(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5)
	e, f2, g, h := w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5)
	f := map[string]string{}
	w3LSetMatrix(f, "A", a, b, c, d)
	w3LSetMatrix(f, "B", e, f2, g, h)
	switch kp {
	case 1:
		ra, _, _, rd := w3LMatMul2(a, b, c, d, e, f2, g, h)
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), quanto é \\(\\operatorname{tr}(AB)\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(ra+rd),
			fmt.Sprintf("O traço de um produto é \\(\\sum_{i,j}A_{ij}B_{ji}\\). Aqui é %d.", ra+rd), f)
	case 2:
		ra, _, _, rd := w3LMatMul2(a, b, c, d, a, b, c, d)
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\), quanto é \\(\\operatorname{tr}(A^2)\\)? (digite um número)", w3LMat(a, b, c, d)), strconv.Itoa(ra+rd),
			fmt.Sprintf("Eleve A ao quadrado e some suas entradas diagonais. O traço é %d.", ra+rd), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), quanto é \\(\\operatorname{tr}(A+B)\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(a+d+e+h),
			fmt.Sprintf("O traço é linear: \\(\\operatorname{tr}(A+B)=%d+%d=%d\\).", a+d, e+h, a+d+e+h), f)
	}
}

func w3RankFactorization(kp int) generator.Problem {
	u1, u2 := w3LNZ(-4, 4), w3LNZ(-4, 4)
	v1, v2 := w3LNZ(-4, 4), w3LNZ(-4, 4)
	a, b := u1*v1, u1*v2
	c, d := u2*v1, u2*v2
	f := map[string]string{}
	w3LSetMatrix(f, "", a, b, c, d)
	w3LI(f, "u1", u1)
	w3LI(f, "u2", u2)
	w3LI(f, "v1", v1)
	w3LI(f, "v2", v2)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("A matriz \\(A=%s\\) tem fatoração de posto um \\(A=uv^T\\) com \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\). Quanto é \\(\\operatorname{rank}(A)\\)? (digite um número)", w3LMat(a, b, c, d), u1, u2, v1, v2), "1",
			"O produto externo de dois vetores não nulos tem posto 1.", f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(A=uv^T\\) com \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), quanto é \\(\\operatorname{tr}(A)\\)? (digite um número)", u1, u2, v1, v2), strconv.Itoa(a+d),
			fmt.Sprintf("O traço de \\(uv^T\\) é o produto escalar \\(u\\cdot v=%d\\).", a+d), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=uv^T\\) com \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), quanto é a soma das quatro entradas de A? (digite um número)", u1, u2, v1, v2), strconv.Itoa(a+b+c+d),
			fmt.Sprintf("As entradas somam \\((u_1+u_2)(v_1+v_2)=%d\\).", a+b+c+d), f)
	}
}

func w3OuterProduct(kp int) generator.Problem {
	u := []int{w3LNZ(-4, 4), w3LNZ(-4, 4), w3LNZ(-4, 4)}
	v := []int{w3LNZ(-4, 4), w3LNZ(-4, 4), w3LNZ(-4, 4)}
	f := map[string]string{}
	for i := 0; i < 3; i++ {
		w3LI(f, fmt.Sprintf("u%d", i+1), u[i])
		w3LI(f, fmt.Sprintf("v%d", i+1), v[i])
	}
	switch kp {
	case 1:
		i, j := w3LR(0, 2), w3LR(0, 2)
		w3LI(f, "row", i+1)
		w3LI(f, "col", j+1)
		return w3L(kp, fmt.Sprintf("Para \\(u=%s\\) e \\(v=%s\\), quanto é a entrada (%d,%d) de \\(uv^T\\)? (digite um número)", w3LVec(u), w3LVec(v), i+1, j+1), strconv.Itoa(u[i]*v[j]),
			fmt.Sprintf("A entrada (i,j) de um produto externo é \\(u_i v_j=(%d)(%d)=%d\\).", u[i], v[j], u[i]*v[j]), f)
	case 2:
		dot := u[0]*v[0] + u[1]*v[1] + u[2]*v[2]
		return w3L(kp, fmt.Sprintf("Para \\(u=%s\\) e \\(v=%s\\), quanto é \\(\\operatorname{tr}(uv^T)\\)? (digite um número)", w3LVec(u), w3LVec(v)), strconv.Itoa(dot),
			fmt.Sprintf("O traço de um produto externo é \\(u\\cdot v=%d\\).", dot), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(u=%s\\) e \\(v=%s\\) não nulos, quanto é \\(\\operatorname{rank}(uv^T)\\)? (digite um número)", w3LVec(u), w3LVec(v)), "1",
			"Todo produto externo não nulo é uma matriz de posto um.", f)
	}
}

func w3Hadamard(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5)
	e, f2, g, h := w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5), w3LNZ(-4, 5)
	f := map[string]string{}
	w3LSetMatrix(f, "A", a, b, c, d)
	w3LSetMatrix(f, "B", e, f2, g, h)
	switch kp {
	case 1:
		i, j := w3LR(0, 1), w3LR(0, 1)
		w3LI(f, "row", i+1)
		w3LI(f, "col", j+1)
		valsA := [][]int{{a, b}, {c, d}}
		valsB := [][]int{{e, f2}, {g, h}}
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), quanto é a entrada (%d,%d) do produto de Hadamard \\(A\\circ B\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h), i+1, j+1), strconv.Itoa(valsA[i][j]*valsB[i][j]),
			fmt.Sprintf("O produto de Hadamard multiplica as entradas correspondentes: \\((%d)(%d)=%d\\).", valsA[i][j], valsB[i][j], valsA[i][j]*valsB[i][j]), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), quanto é \\(\\operatorname{tr}(A\\circ B)\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(a*e+d*h),
			fmt.Sprintf("Apenas as entradas diagonais contribuem: \\((%d)(%d)+(%d)(%d)=%d\\).", a, e, d, h, a*e+d*h), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), quanto é a soma das quatro entradas de \\(A\\circ B\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(a*e+b*f2+c*g+d*h),
			fmt.Sprintf("As entradas do produto de Hadamard são %d, %d, %d, %d; sua soma é %d.", a*e, b*f2, c*g, d*h, a*e+b*f2+c*g+d*h), f)
	}
}

func w3Kronecker(kp int) generator.Problem {
	a, b, c, d := w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4)
	e, f2, g, h := w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4)
	f := map[string]string{}
	w3LSetMatrix(f, "A", a, b, c, d)
	w3LSetMatrix(f, "B", e, f2, g, h)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), ambas 2x2, qual é a dimensão da matriz quadrada \\(A\\otimes B\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), "4",
			"O produto de Kronecker de uma matriz \\(m\\times n\\) e uma matriz \\(p\\times q\\) tem dimensões \\((mp)\\times(nq)\\), aqui 4x4.", f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), qual é a entrada (1,1) de \\(A\\otimes B\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa(a*e),
			fmt.Sprintf("A entrada (1,1) é \\(a_{11}b_{11}=(%d)(%d)=%d\\).", a, e, a*e), f)
	default:
		return w3L(kp, fmt.Sprintf("Para \\(A=%s\\) e \\(B=%s\\), qual é \\(\\operatorname{tr}(A\\otimes B)\\)? (digite um número)", w3LMat(a, b, c, d), w3LMat(e, f2, g, h)), strconv.Itoa((a+d)*(e+h)),
			fmt.Sprintf("O traço de um produto de Kronecker é o produto dos traços: \\((%d)(%d)=%d\\).", a+d, e+h, (a+d)*(e+h)), f)
	}
}

func w3Vandermonde(kp int) generator.Problem {
	x, y, z := w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4)
	for y == x || z == x || z == y {
		y, z = w3LNZ(-3, 4), w3LNZ(-3, 4)
	}
	f := map[string]string{}
	w3LI(f, "x", x)
	w3LI(f, "y", y)
	w3LI(f, "z", z)
	switch kp {
	case 1:
		det := (y - x) * (z - x) * (z - y)
		return w3L(kp, fmt.Sprintf("Para a matriz de Vandermonde com nós %d, %d e %d, qual é o seu determinante? (digite um número)", x, y, z), strconv.Itoa(det),
			fmt.Sprintf("O determinante de Vandermonde é \\((y-x)(z-x)(z-y)=%d\\).", det), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz de Vandermonde com nós %d, %d e %d, qual é a entrada (2,3)? (digite um número)", x, y, z), strconv.Itoa(z*z),
			fmt.Sprintf("As linhas usam potências 0,1,2. A entrada (2,3) é \\(z^2=%d\\).", z*z), f)
	default:
		return w3L(kp, fmt.Sprintf("Para a matriz de Vandermonde com nós %d, %d e %d (todos distintos), qual é o seu posto? (digite um número)", x, y, z), "3",
			"Nós distintos dão um determinante de Vandermonde não nulo, então a matriz 3x3 tem posto 3.", f)
	}
}

func w3Companion(kp int) generator.Problem {
	b := w3LNZ(-4, 4)
	c := w3LNZ(-4, 4)
	a, bb, cc, d := 0, 1, -c, -b
	f := map[string]string{}
	w3LSetMatrix(f, "", a, bb, cc, d)
	w3LI(f, "b", b)
	w3LI(f, "c", c)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para a matriz companheira \\(C=%s\\), qual é \\(\\det(C)\\)? (digite um número)", w3LMat(a, bb, cc, d)), strconv.Itoa(c),
			fmt.Sprintf("O determinante de \\(\\begin{pmatrix}0&1\\\\-c&-b\\end{pmatrix}\\) é \\(c=%d\\).", c), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz companheira \\(C=%s\\), qual é \\(\\operatorname{tr}(C)\\)? (digite um número)", w3LMat(a, bb, cc, d)), strconv.Itoa(-b),
			fmt.Sprintf("O traço é \\(0+(-b)=%d\\).", -b), f)
	default:
		return w3L(kp, fmt.Sprintf("A matriz companheira \\(C=%s\\) tem polinômio característico \\(\\lambda^2+b\\lambda+c\\). Qual é o seu termo constante \\(c\\)? (digite um número)", w3LMat(a, bb, cc, d)), strconv.Itoa(c),
			fmt.Sprintf("O termo constante é o determinante, que é %d.", c), f)
	}
}

func w3Circulant(kp int) generator.Problem {
	a, b, c := w3LNZ(-3, 4), w3LNZ(-3, 4), w3LNZ(-3, 4)
	// Rows are cyclic shifts of (a,b,c).
	f := map[string]string{}
	w3LI(f, "a", a)
	w3LI(f, "b", b)
	w3LI(f, "c", c)
	switch kp {
	case 1:
		det := a*a*a + b*b*b + c*c*c - 3*a*b*c
		return w3L(kp, fmt.Sprintf("Para a matriz circulante com primeira linha \\((a,b,c)=(%d,%d,%d)\\), qual é o seu determinante? (digite um número)", a, b, c), strconv.Itoa(det),
			fmt.Sprintf("Uma circulante 3x3 tem determinante \\(a^3+b^3+c^3-3abc=%d\\).", det), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz circulante com primeira linha \\((a,b,c)=(%d,%d,%d)\\), qual é o seu traço? (digite um número)", a, b, c), strconv.Itoa(3*a),
			fmt.Sprintf("Toda entrada diagonal de uma circulante com primeira linha \\((a,b,c)\\) é \\(a\\), então o traço é \\(3a=%d\\).", 3*a), f)
	default:
		return w3L(kp, fmt.Sprintf("Para a matriz circulante com primeira linha \\((a,b,c)=(%d,%d,%d)\\), qual é a entrada (1,2)? (digite um número)", a, b, c), strconv.Itoa(b),
			fmt.Sprintf("A primeira linha é \\((a,b,c)\\), então a entrada (1,2) é \\(b=%d\\).", b), f)
	}
}

func w3Householder(kp int) generator.Problem {
	if kp == 2 || kp == 3 {
		// The determinant and symmetry do not need the integer matrix. Draw a
		// wider set of direction vectors so both families have enough variety.
		vv := [][2]int{
			{1, 0}, {0, 1}, {1, 1}, {1, -1},
			{2, 1}, {2, -1}, {1, 2}, {1, -2},
			{3, 1}, {3, -1}, {1, 3}, {1, -3},
			{3, 2}, {3, -2}, {2, 3}, {2, -3},
			{4, 1}, {4, -1}, {1, 4}, {1, -4},
			{4, 3}, {4, -3}, {3, 4}, {3, -4},
		}
		v := vv[rand.Intn(len(vv))]
		f := map[string]string{}
		w3LI(f, "v1", v[0])
		w3LI(f, "v2", v[1])
		if kp == 2 {
			return w3L(kp, fmt.Sprintf("Para a reflexão de Householder definida por \\(v=(%d,%d)\\), qual é \\(\\det(H)\\)? (digite um número)", v[0], v[1]), "-1",
				"Uma reflexão de Householder é uma reflexão ortogonal, então seu determinante é -1.", f)
		}
		return w3L(kp, fmt.Sprintf("Para a reflexão de Householder definida por \\(v=(%d,%d)\\), \\(H\\) é simétrica? Digite 1 para sim e 0 para não.", v[0], v[1]), "1",
			"Uma matriz de Householder é simétrica: \\(H^T=H\\). A resposta é 1.", f)
	}
	// For the reflected-component family, keep v among the four directions
	// whose Householder matrix has integer entries.
	vs := [][2]int{{1, 1}, {1, -1}, {1, 0}, {0, 1}}
	v := vs[rand.Intn(len(vs))]
	vv := v[0]*v[0] + v[1]*v[1]
	// H = I - 2 vv^T/(v^Tv)
	h11 := 1 - 2*v[0]*v[0]/vv
	h12 := -2 * v[0] * v[1] / vv
	h21 := h12
	h22 := 1 - 2*v[1]*v[1]/vv
	x, y := w3LNZ(-5, 5), w3LNZ(-5, 5)
	f := map[string]string{}
	w3LSetMatrix(f, "", h11, h12, h21, h22)
	w3LI(f, "x", x)
	w3LI(f, "y", y)
	switch kp {
	case 1:
		ans := h11*x + h12*y
		return w3L(kp, fmt.Sprintf("A reflexão de Householder para \\(v=(%d,%d)\\) é \\(H=%s\\). Qual é a primeira componente de \\(H(x,y)\\) para \\((x,y)=(%d,%d)\\)? (digite um número)", v[0], v[1], w3LMat(h11, h12, h21, h22), x, y), strconv.Itoa(ans),
			fmt.Sprintf("Multiplique a primeira linha de H pelo vetor: \\((%d)(%d)+(%d)(%d)=%d\\).", h11, x, h12, y, ans), f)
	case 2:
		return w3L(kp, fmt.Sprintf("A reflexão de Householder para \\(v=(%d,%d)\\) é \\(H=%s\\). Qual é \\(\\det(H)\\)? (digite um número)", v[0], v[1], w3LMat(h11, h12, h21, h22)), strconv.Itoa(w3LDet(h11, h12, h21, h22)),
			"Uma reflexão de Householder é uma reflexão ortogonal, então seu determinante é -1.", f)
	default:
		is := 1
		if h12 != h21 {
			is = 0
		}
		w3LI(f, "symmetric", is)
		return w3L(kp, fmt.Sprintf("A reflexão de Householder para \\(v=(%d,%d)\\) é \\(H=%s\\). H é simétrica? Digite 1 para sim e 0 para não.", v[0], v[1], w3LMat(h11, h12, h21, h22)), strconv.Itoa(is),
			fmt.Sprintf("Uma matriz de Householder é simétrica: \\(H^T=H\\). A resposta é %d.", is), f)
	}
}

func w3Givens(kp int) generator.Problem {
	pairs := [][3]int{
		{3, 4, 5}, {4, 3, 5},
		{5, 12, 13}, {12, 5, 13},
		{8, 15, 17}, {15, 8, 17},
		{7, 24, 25}, {24, 7, 25},
		{20, 21, 29}, {21, 20, 29},
		{9, 40, 41}, {40, 9, 41},
		{28, 45, 53}, {45, 28, 53},
	}
	pair := pairs[rand.Intn(len(pairs))]
	c, s, k := pair[0], pair[1], pair[2]
	if rand.Intn(2) == 0 {
		s = -s
	}
	x, y := w3LR(-4, 4), w3LR(-4, 4)
	f := map[string]string{}
	w3LI(f, "c", c)
	w3LI(f, "s", s)
	w3LI(f, "k", k)
	w3LI(f, "x", x)
	w3LI(f, "y", y)
	g11 := fmt.Sprintf("%d/%d", c, k)
	g12 := fmt.Sprintf("%d/%d", -s, k)
	g21 := fmt.Sprintf("%d/%d", s, k)
	g22 := g11
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para a matriz de Givens \\(G=\\begin{pmatrix}%s&%s\\\\%s&%s\\end{pmatrix}\\), qual é \\(\\det(G)\\)? (digite um número)", g11, g12, g21, g22), "1",
			"Uma rotação de Givens é uma rotação ortogonal, então seu determinante é 1.", f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para a matriz de Givens \\(G=\\begin{pmatrix}%s&%s\\\\%s&%s\\end{pmatrix}\\), qual é a entrada (2,1) de \\(%dG\\)? (digite um número)", g11, g12, g21, g22, k), strconv.Itoa(s),
			fmt.Sprintf("Multiplique cada entrada por %d: a entrada (2,1) se torna \\(s=%d\\).", k, s), f)
	default:
		ans := c*x - s*y
		return w3L(kp, fmt.Sprintf("Para a rotação de Givens \\(G=\\begin{pmatrix}%s&%s\\\\%s&%s\\end{pmatrix}\\) e \\((x,y)=(%d,%d)\\), qual é %d vezes a primeira componente de \\(G(x,y)\\)? (digite um número)", g11, g12, g21, g22, x, y, k), strconv.Itoa(ans),
			fmt.Sprintf("A primeira componente é \\((%d)(%d)-(%d)(%d)\\) dividida por %d, então %d vezes ela é %d.", c, x, s, y, k, k, ans), f)
	}
}

func w3DeterminantLemma(kp int) generator.Problem {
	a, d := w3LR(1, 4), w3LR(1, 4)
	u1, u2 := w3LR(-4, 4), w3LR(-4, 4)
	v1, v2 := w3LR(-4, 4), w3LR(-4, 4)
	// v^T A^{-1} u = v1*u1/a + v2*u2/d. Choose multiples so it is integer.
	u1 *= a
	u2 *= d
	scalar := v1*u1/a + v2*u2/d
	f := map[string]string{}
	w3LI(f, "a", a)
	w3LI(f, "d", d)
	w3LI(f, "u1", u1)
	w3LI(f, "u2", u2)
	w3LI(f, "v1", v1)
	w3LI(f, "v2", v2)
	detA := a * d
	detNew := detA * (1 + scalar)
	switch kp {
	case 1:
		return w3L(kp, fmt.Sprintf("Para \\(A=\\operatorname{diag}(%d,%d)\\), \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), qual é \\(v^T A^{-1}u\\)? (digite um número)", a, d, u1, u2, v1, v2), strconv.Itoa(scalar),
			fmt.Sprintf("\\(A^{-1}=\\operatorname{diag}(1/%d,1/%d)\\), então o produto é \\((%d)(%d)/(%d) + (%d)(%d)/(%d) = %d\\).", a, d, v1, u1, a, v2, u2, d, scalar), f)
	case 2:
		return w3L(kp, fmt.Sprintf("Para \\(A=\\operatorname{diag}(%d,%d)\\), \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), qual é \\(\\det(A+uv^T)\\)? (digite um número)", a, d, u1, u2, v1, v2), strconv.Itoa(detNew),
			fmt.Sprintf("O lema do determinante de matrizes dá \\(\\det(A)(1+v^TA^{-1}u)=%d\\cdot(1+(%d))=%d\\).", detA, scalar, detNew), f)
	default:
		diff := detNew - detA
		w3LI(f, "difference", diff)
		return w3L(kp, fmt.Sprintf("Para \\(A=\\operatorname{diag}(%d,%d)\\), \\(u=(%d,%d)\\) e \\(v=(%d,%d)\\), em quanto o determinante muda quando o termo de posto um \\(uv^T\\) é adicionado? (digite um número)", a, d, u1, u2, v1, v2), strconv.Itoa(diff),
			fmt.Sprintf("O novo determinante é %d e o antigo determinante é %d, então a mudança é %d.", detNew, detA, diff), f)
	}
}

// Keep strings imported for the facts helpers even if a future family stops
// using it directly.
var _ = strings.TrimSpace
