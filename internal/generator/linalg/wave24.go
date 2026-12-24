package linalg

// Wave 24 linear algebra: multilinear and functional structure, iterative
// solvers and numerical stability. Every family returns an integer and
// publishes the parameters it drew, so the test can recompute the answer.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave24(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"linalg.ml.tensor_space":         "tensor",
		"linalg.ml.symmetric_square":     "symsquare",
		"linalg.ml.exterior_square":      "extsquare",
		"linalg.ml.wedge":                "wedge",
		"linalg.ml.alternating":          "alternating",
		"linalg.ml.pfaffian":             "pfaffian",
		"linalg.ml.bilinear_rank":        "bilrank",
		"linalg.ml.quadratic_rank":       "quadrank",
		"linalg.ml.inertia":              "inertia",
		"linalg.ml.polarization":         "polarization",
		"linalg.func.dual":               "dual",
		"linalg.func.annihilator":        "annihilator",
		"linalg.func.quotient":           "quotient",
		"linalg.func.exact":              "exact",
		"linalg.func.adjoint":            "adjoint",
		"linalg.func.riesz":              "riesz",
		"linalg.func.invariant":          "invariant",
		"linalg.func.cyclic":             "cyclic",
		"linalg.func.minimal_polynomial": "minimal",
		"linalg.func.direct_sum":         "directsum",
		"linalg.itr.jacobi":              "jacobi",
		"linalg.itr.gauss_seidel":        "gauss",
		"linalg.itr.sor":                 "sor",
		"linalg.itr.residual":            "residual",
		"linalg.itr.convergence":         "convergence",
		"linalg.itr.krylov":              "krylov",
		"linalg.itr.arnoldi":             "arnoldi",
		"linalg.itr.gmres":               "gmres",
		"linalg.itr.cg":                  "cg",
		"linalg.itr.preconditioner":      "precond",
		"linalg.stab.forward_error":      "forward",
		"linalg.stab.backward_error":     "backward",
		"linalg.stab.machine_epsilon":    "epsilon",
		"linalg.stab.growth":             "growth",
		"linalg.stab.pivoting":           "pivoting",
		"linalg.stab.condition_error":    "conderr",
		"linalg.stab.residual_bound":     "resbound",
		"linalg.stab.componentwise":      "component",
		"linalg.stab.perturbation":       "perturb",
		"linalg.stab.rank_revealing":     "rankreveal",
	} {
		reg.Register(id, &w24Gen{kind: kind})
	}
}

type w24Gen struct{ kind string }

func (g *w24Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "tensor":
		return w24Tensor(kp)
	case "symsquare":
		return w24SymSquare(kp)
	case "extsquare":
		return w24ExtSquare(kp)
	case "wedge":
		return w24Wedge(kp)
	case "alternating":
		return w24Alternating(kp)
	case "pfaffian":
		return w24Pfaffian(kp)
	case "bilrank":
		return w24BilRank(kp)
	case "quadrank":
		return w24QuadRank(kp)
	case "inertia":
		return w24Inertia(kp)
	case "polarization":
		return w24Polarization(kp)
	case "dual":
		return w24Dual(kp)
	case "annihilator":
		return w24Annihilator(kp)
	case "quotient":
		return w24Quotient(kp)
	case "exact":
		return w24Exact(kp)
	case "adjoint":
		return w24Adjoint(kp)
	case "riesz":
		return w24Riesz(kp)
	case "invariant":
		return w24Invariant(kp)
	case "cyclic":
		return w24Cyclic(kp)
	case "minimal":
		return w24Minimal(kp)
	case "directsum":
		return w24DirectSum(kp)
	case "jacobi":
		return w24Jacobi(kp)
	case "gauss":
		return w24Gauss(kp)
	case "sor":
		return w24SOR(kp)
	case "residual":
		return w24Residual(kp)
	case "convergence":
		return w24Convergence(kp)
	case "krylov":
		return w24Krylov(kp)
	case "arnoldi":
		return w24Arnoldi(kp)
	case "gmres":
		return w24GMRES(kp)
	case "cg":
		return w24CG(kp)
	case "precond":
		return w24Precond(kp)
	case "forward":
		return w24Forward(kp)
	case "backward":
		return w24Backward(kp)
	case "epsilon":
		return w24Epsilon(kp)
	case "growth":
		return w24Growth(kp)
	case "pivoting":
		return w24Pivoting(kp)
	case "conderr":
		return w24CondErr(kp)
	case "resbound":
		return w24ResBound(kp)
	case "component":
		return w24Component(kp)
	case "perturb":
		return w24Perturb(kp)
	case "rankreveal":
		return w24RankReveal(kp)
	}
	return w24P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w24N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w24P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w24I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w24Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func w24Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w24Pow(a, b int) int {
	out := 1
	for i := 0; i < b; i++ {
		out *= a
	}
	return out
}

func w24Tensor(kp int) generator.Problem {
	m, n := w24N(2, 60), w24N(2, 60)
	f := map[string]string{}
	w24I(f, "m", m)
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um espaço de dimensão %d é tensorializado com um espaço de dimensão %d. Qual é a dimensão do produto tensorial?", m, n), strconv.Itoa(m*n), "As dimensões dos tensores se multiplicam.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Quantos elementos de base tem o produto tensorial de espaços de dimensões %d e %d?", m, n), strconv.Itoa(m*n), "Os pares de base fornecem a base.", f)
	default:
		return w24P(kp, fmt.Sprintf("Quantas aplicações bilineares em um espaço de dimensão %d e um espaço de dimensão %d a propriedade universal converte em aplicações lineares?", m, n), "1", "A propriedade universal fornece uma única aplicação linear.", f)
	}
}

func w24SymSquare(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Qual é a dimensão do quadrado simétrico de um espaço de dimensão %d?", n), strconv.Itoa(n*(n+1)/2), "Conte pares não ordenados, incluindo repetições.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Quantos elementos de base do quadrado simétrico de um espaço de dimensão %d vêm de vetores de base repetidos?", n), strconv.Itoa(n), "Um par repetido por vetor de base.", f)
	default:
		return w24P(kp, fmt.Sprintf("Qual é a dimensão do quadrado simétrico de um espaço de dimensão %d, contada como pares não ordenados de vetores de base?", n), strconv.Itoa(n*(n+1)/2), "A fórmula é n(n+1)/2.", f)
	}
}

func w24ExtSquare(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Qual é a dimensão do quadrado exterior de um espaço de dimensão %d?", n), strconv.Itoa(n*(n-1)/2), "Conte pares não ordenados de vetores de base distintos.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Quantos elementos de base tem o quadrado exterior de um espaço de dimensão %d, um por par distinto?", n), strconv.Itoa(n*(n-1)/2), "A fórmula é n(n-1)/2.", f)
	default:
		return w24P(kp, fmt.Sprintf("Qual é o produto wedge de um vetor de dimensão %d com ele mesmo?", n), "0", "A alternância força o quadrado a se anular.", f)
	}
}

func w24Wedge(kp int) generator.Problem {
	n, k := w24N(2, 60), 0
	k = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Quantos 2-vetores de base tem o quadrado exterior de um espaço de dimensão %d?", n), strconv.Itoa(w24Binom(n, 2)), "Conte pares de índices distintos.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Qual é a dimensão da potência exterior de grau %d de um espaço de dimensão %d?", k, n), strconv.Itoa(w24Binom(n, k)), "A dimensão é C(n,k).", f)
	default:
		return w24P(kp, fmt.Sprintf("Um wedge de %d vetores em um espaço de dimensão %d é testado quanto à dependência. Que valor o wedge assume quando dois argumentos coincidem?", k, n), "0", "Argumentos repetidos fazem uma forma alternante se anular.", f)
	}
}

func w24Alternating(kp int) generator.Problem {
	n, k := w24N(2, 60), 0
	k = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Quantas %d-formas alternantes independentes existem em um espaço de dimensão %d?", k, n), strconv.Itoa(w24Binom(n, k)), "A dimensão é C(n,k).", f)
	case 2:
		k = w24N(2, 12)
		q := w24N(2, 40)
		w24I(f, "k", k)
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("Uma %d-forma alternante sobre um corpo de %d elementos tem quantas ordenações de seus %d argumentos?", k, q, k), strconv.Itoa(w24Fact(k)), "Os argumentos podem ser permutados de k fatorial maneiras.", f)
	default:
		return w24P(kp, fmt.Sprintf("Qual é a dimensão do espaço de %d-formas alternantes em um espaço de dimensão %d, quando a forma tem grau máximo?", n, n), "1", "A potência exterior máxima é unidimensional.", f)
	}
}

func w24Pfaffian(kp int) generator.Problem {
	m := w24N(1, 12)
	f := map[string]string{}
	w24I(f, "m", m)
	double := 1
	for i := 1; i <= 2*m-1; i += 2 {
		double *= i
	}
	switch kp {
	case 1:
		k := w24N(1, 40)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("Um Pfaffiano é definido para uma matriz alternante de ordem 2k com k=%d. Qual é a ordem?", k), strconv.Itoa(2*k), "A ordem é o dobro de k.", f)
	case 2:
		q := w24N(2, 40)
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("Quantos emparelhamentos perfeitos pareiam os %d índices de uma matriz alternante de ordem %d sobre um corpo de %d elementos?", 2*m, 2*m, q), strconv.Itoa(double), "A contagem é o fatorial duplo (2m-1)!!.", f)
	default:
		q := w24N(2, 40)
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("O Pfaffiano de uma matriz alternante de ordem %d sobre um corpo de %d elementos é elevado ao quadrado. Qual potência do Pfaffiano é igual ao determinante?", 2*m, q), "2", "O quadrado do Pfaffiano é o determinante.", f)
	}
}

func w24BilRank(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma forma bilinear em um espaço de dimensão %d tem posto %d. Qual é o seu posto?", n, r), strconv.Itoa(r), "O posto é dado pela matriz representante.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma forma bilinear de posto %d atua em um espaço de dimensão %d. Qual é a sua nulidade?", r, n), strconv.Itoa(n-r), "Posto mais nulidade é igual à dimensão.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma forma bilinear não degenerada em um espaço de dimensão %d tem posto %d. Em quanto uma mudança de base altera o posto?", n, r), "1", "O posto é invariante; digite 1 para inalterado.", f)
	}
}

func w24QuadRank(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma forma quadrática em um espaço de dimensão %d tem posto %d. Qual é o seu posto?", n, r), strconv.Itoa(r), "O posto é o número de quadrados não nulos.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma forma quadrática de posto %d é polarizada em uma forma bilinear simétrica. Qual fator relaciona os dois postos?", r), "2", "A polarização carrega um fator de dois.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma forma quadrática de posto %d em um espaço de dimensão %d tem quantas direções diagonais nulas?", r, n), strconv.Itoa(n-r), "A nulidade é a dimensão menos o posto.", f)
	}
}

func w24Inertia(kp int) generator.Problem {
	n := w24N(3, 20)
	p := w24N(1, n-1)
	q := w24N(1, n-p)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "p", p)
	w24I(f, "q", q)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma forma quadrática real tem %d quadrados positivos e %d negativos. Qual é o seu posto?", p, q), strconv.Itoa(p+q), "O posto é a soma das contagens não nulas.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma forma quadrática real tem %d quadrados positivos e %d negativos. Qual é a sua assinatura?", p, q), strconv.Itoa(p-q), "A assinatura subtrai a contagem negativa.", f)
	default:
		return w24P(kp, fmt.Sprintf("A lei de Sylvester fixa %d quadrados positivos para uma forma de posto %d. Quantos quadrados positivos toda forma diagonal tem?", p, p+q), strconv.Itoa(p), "O índice positivo é invariante.", f)
	}
}

func w24Polarization(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A identidade de polarização em dimensão %d combina quantas normas ao quadrado no caso complexo?", n), "4", "Quatro normas com sinais.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A identidade de polarização real em dimensão %d usa quantas normas ao quadrado?", n), "2", "Duas normas bastam sobre os reais.", f)
	default:
		return w24P(kp, fmt.Sprintf("Quantas formas bilineares simétricas em um espaço de dimensão %d correspondem a uma forma quadrática?", n), "1", "A polarização é uma bijeção fora da característica dois.", f)
	}
}

func w24Dual(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um espaço vetorial tem dimensão %d. Qual é a dimensão do seu dual?", n), strconv.Itoa(n), "O dual tem a mesma dimensão finita.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma base de um espaço de dimensão %d tem quantos funcionais da base dual?", n), strconv.Itoa(n), "Um funcional por vetor da base.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um espaço de dimensão %d é mapeado canonicamente em seu duplo dual. Qual é a dimensão da imagem?", n), strconv.Itoa(n), "O mapa canônico é um isomorfismo em dimensão finita.", f)
	}
}

func w24Annihilator(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n-1)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um subespaço de dimensão %d está dentro de um espaço de dimensão %d. Qual é a dimensão do seu anulador?", k, n), strconv.Itoa(n-k), "O anulador tem a codimensão.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("O anulador de todo o espaço de dimensão %d tem qual dimensão?", n), "0", "Apenas o funcional nulo se anula em todos os pontos.", f)
	default:
		return w24P(kp, fmt.Sprintf("O anulador de um subespaço de dimensão %d de um espaço de dimensão %d é tomado duas vezes. Qual é a dimensão do duplo anulador?", k, n), strconv.Itoa(k), "O duplo anulador recupera o subespaço.", f)
	}
}

func w24Quotient(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n-1)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um espaço de dimensão %d é quocientado por um subespaço de dimensão %d. Qual é a dimensão do quociente?", n, k), strconv.Itoa(n-k), "A dimensão do quociente é a codimensão.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um quociente de um espaço de dimensão %d tem dimensão %d. Qual é a dimensão do subespaço quocientado?", n, k), strconv.Itoa(k), "A codimensão é a dimensão do quociente.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um espaço de dimensão %d é quocientado por um subespaço de dimensão %d. Quantas dimensões o mapa quociente esquece?", n, k), strconv.Itoa(k), "O núcleo tem dimensão k.", f)
	}
}

func w24Exact(kp int) generator.Problem {
	a, b, c := w24N(1, 50), w24N(1, 50), w24N(1, 50)
	f := map[string]string{}
	w24I(f, "a", a)
	w24I(f, "b", b)
	w24I(f, "c", c)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma sequência exata curta tem dimensão central %d e dimensões finais %d e %d. Qual é a soma alternada das dimensões?", b, a, c), "0", "A exatidão faz a soma alternada se anular.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma sequência exata curta tem dimensões finais %d e %d. Qual é a dimensão do espaço central?", a, c), strconv.Itoa(a+c), "A dimensão central é a soma das extremidades.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma sequência exata curta tem %d aplicações entre seus três espaços não nulos. Quantas aplicações ela contém?", a+b+c), "3", "Duas inclusões e uma aplicação quociente.", f)
	}
}

func w24Adjoint(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma transformação linear em um espaço de dimensão %d tem posto %d. Qual é o posto de sua adjunta?", n, n), strconv.Itoa(n), "A adjunta tem o mesmo posto.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma transformação em um espaço de dimensão %d é representada por uma matriz. Quantas entradas tem a matriz adjunta?", n), strconv.Itoa(n*n), "A adjunta é representada pela transposta conjugada.", f)
	default:
		return w24P(kp, fmt.Sprintf("O núcleo da adjunta de uma transformação em um espaço de dimensão %d é ortogonal à imagem. Qual é a dimensão do núcleo quando a transformação é invertível?", n), "0", "Uma transformação invertível tem posto completo e núcleo nulo.", f)
	}
}

func w24Riesz(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um funcional linear em um espaço com produto interno de dimensão %d é representado por quantos vetores?", n), "1", "A representação de Riesz fornece um vetor único.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A aplicação de Riesz em um espaço com produto interno de dimensão %d tem qual dimensão como seu domínio?", n), strconv.Itoa(n), "O domínio é o próprio espaço.", f)
	default:
		return w24P(kp, fmt.Sprintf("Quantos produtos internos em um espaço de dimensão %d correspondem ao mesmo funcional através da aplicação de Riesz?", n), "1", "O vetor representante é único.", f)
	}
}

func w24Invariant(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma transformação linear em um espaço de dimensão %d preserva um subespaço de dimensão %d. Qual é a dimensão do domínio da restrição?", k, n), strconv.Itoa(k), "A restrição atua sobre o subespaço invariante.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um subespaço invariante de dimensão %d é gerado por quantos autovetores quando é um autoespaço?", k), "1", "Um autoespaço é o gerado por um autovetor por autovalor distinto; para um único autovalor, a contagem de retas é uma.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um subespaço invariante de dimensão %d está contido em um espaço de dimensão %d. Qual é a dimensão de um subespaço invariante complementar no caso semissimples?", n, k), strconv.Itoa(n-k), "O complemento tem a dimensão restante.", f)
	}
}

func w24Cyclic(kp int) generator.Problem {
	n := w24N(2, 60)
	d := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "d", d)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um subespaço cíclico de um espaço de dimensão %d tem dimensão %d. Qual é a sua dimensão?", n, d), strconv.Itoa(d), "A dimensão é o grau da primeira relação.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um subespaço cíclico de dimensão %d é representado por um bloco companheiro. Qual é a ordem do bloco?", d), strconv.Itoa(d), "O bloco tem a dimensão do subespaço.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um vetor cíclico em um espaço de dimensão %d gera um subespaço de dimensão %d. Qual é a dimensão do espaço todo?", n, d), strconv.Itoa(n), "A dimensão ambiente é n.", f)
	}
}

func w24Minimal(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, 50)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma matriz de ordem %d tem um polinômio minimal. Qual é o maior grau possível?", n), strconv.Itoa(n), "O grau é no máximo a ordem.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um polinômio minimal tem %d raízes distintas. Quantos autovalores a matriz tem?", k), strconv.Itoa(k), "As raízes são os autovalores.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma matriz de ordem %d tem polinômio minimal de grau %d. Quantos fatores o polinômio característico compartilha com ele?", n, k), "1", "O polinômio minimal divide o polinômio característico.", f)
	}
}

func w24DirectSum(kp int) generator.Problem {
	n, m := w24N(2, 60), w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "m", m)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um espaço de dimensão %d é a soma direta de um espaço de dimensão %d e um complemento. Qual é a dimensão do complemento?", n, m), strconv.Itoa(n-m), "As dimensões da soma direta se subtraem.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Dois subespaços de dimensões %d e %d formam uma soma direta. Qual é a dimensão da interseção entre eles?", m, n), "0", "Uma soma direta tem interseção trivial.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma soma direta de %d parcelas fornece quantas projeções sobre as parcelas?", m), strconv.Itoa(m), "Uma projeção por parcela.", f)
	}
}

func w24Jacobi(kp int) generator.Problem {
	n := w24N(2, 90)
	k := w24N(1, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma varredura de Jacobi em um sistema %d por %d atualiza quantas coordenadas?", n, n), strconv.Itoa(n), "Uma atualização por coordenada.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma iteração de Jacobi realiza %d varreduras. Quantas varreduras são essas?", k), strconv.Itoa(k), "Um produto matriz-vetor por varredura.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma varredura de Jacobi em um sistema %d por %d usa quantos produtos matriz-vetor?", n, n), "1", "A varredura inteira aplica a matriz uma vez.", f)
	}
}

func w24Gauss(kp int) generator.Problem {
	n := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma varredura de Gauss-Seidel em um sistema %d por %d atualiza quantas coordenadas?", n, n), strconv.Itoa(n), "Uma atualização por coordenada.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma varredura de Gauss-Seidel usa quantas substituições triangulares em um sistema %d por %d?", n, n), "2", "Uma substituição direta e uma retroativa estão implícitas na varredura.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma varredura de Gauss-Seidel em um sistema %d por %d usa quantos produtos matriz-vetor?", n, n), "1", "A estrutura triangular é aplicada uma vez.", f)
	}
}

func w24SOR(kp int) generator.Problem {
	n := w24N(2, 90)
	k := w24N(1, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um parâmetro SOR é escrito como uma fração com denominador %d. Qual é o numerador da fórmula do valor ótimo para raio espectral zero?", n), "1", "Com raio espectral zero, o ômega ótimo é um.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma iteração SOR realiza %d varreduras. Quantas varreduras são essas?", k), strconv.Itoa(k), "Uma varredura de relaxação por passo.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma varredura SOR em um sistema %d por %d atualiza quantas coordenadas?", n, n), strconv.Itoa(n), "Uma atualização por coordenada.", f)
	}
}

func w24Residual(kp int) generator.Problem {
	n := w24N(2, 90)
	m := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "m", m)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um resíduo é calculado para um sistema com %d incógnitas. Quantas entradas tem o vetor resíduo?", n), strconv.Itoa(n), "O resíduo corresponde ao lado direito.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um resíduo relativo divide pela norma de um lado direito com %d entradas. Quantas entradas essa norma considera?", m), strconv.Itoa(m), "A norma percorre todas as entradas.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma recursão de resíduo é executada por %d iterações em um sistema %d por %d. Quantas recursões são atualizadas por iteração?", n, n, n), "1", "Um vetor resíduo por iteração.", f)
	}
}

func w24Convergence(kp int) generator.Problem {
	k := w24N(2, 90)
	d := w24N(1, 6)
	f := map[string]string{}
	w24I(f, "k", k)
	w24I(f, "d", d)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma iteração estacionária executa %d passos. Quantas aplicações da matriz de iteração são essas?", k), strconv.Itoa(k), "Uma por passo.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Cada iteração ganha %d dígitos decimais e o método executa %d passos. Quantos dígitos são ganhos?", d, k), strconv.Itoa(d*k), "Multiplique os dígitos por passo pelos passos.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um método tem fator de convergência menor que um e executa %d passos. Quantas reduções de erro ocorrem?", k), strconv.Itoa(k), "Uma redução por passo.", f)
	}
}

func w24Krylov(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um subespaço de Krylov de ordem %d é gerado por quantos vetores antes do truncamento?", k), strconv.Itoa(k), "Um vetor por potência.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("O subespaço de Krylov de ordem %d é construído a partir de uma matriz e um vetor. Qual é o expoente da última potência da matriz usada?", k), strconv.Itoa(k-1), "As potências vão de zero a k-1.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um método de Krylov de ordem %d realiza quantos produtos matriz-vetor para construir sua base?", k), strconv.Itoa(k), "Um produto por vetor da base.", f)
	}
}

func w24Arnoldi(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("O processo de Arnoldi é executado por %d passos. Quantos vetores de base ortonormais ele produz?", k), strconv.Itoa(k), "Uma por passo.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma matriz de Arnoldi após %d passos é Hessenberg superior. Quantas entradas subdiagonais não nulas ela tem?", k), strconv.Itoa(k-1), "Todos os passos, exceto o último, produzem uma entrada subdiagonal.", f)
	default:
		return w24P(kp, fmt.Sprintf("O passo %d do Arnoldi ortogonaliza em relação a quantos vetores de base anteriores?", k), strconv.Itoa(k), "Todos os vetores anteriores são usados.", f)
	}
}

func w24GMRES(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("O GMRES melhora seu resíduo a cada passo. Quantas minimizações de resíduo ele resolve em %d passos?", k), strconv.Itoa(k), "Uma por passo.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("O GMRES completo após %d passos armazena quantos vetores de base?", k), strconv.Itoa(k), "Uma por passo.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um GMRES reiniciado mantém %d vetores por ciclo. Quantos vetores ele armazena?", k), strconv.Itoa(k), "O comprimento do reinício é o armazenamento.", f)
	}
}

func w24CG(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("O gradiente conjugado dá %d passos. Quantos produtos matriz-vetor ele usa?", k), strconv.Itoa(k), "Uma por passo.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Em aritmética exata, o gradiente conjugado termina em no máximo n passos. Quantos passos para um sistema de ordem %d?", k), strconv.Itoa(k), "A terminação é limitada pela ordem.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um passo do gradiente conjugado de ordem %d mantém quantas direções de busca?", k), "1", "A recorrência curta mantém uma direção.", f)
	}
}

func w24Precond(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um pré-condicionador reduz o número de condição de %d para um. Por qual fator ele é reduzido?", k), strconv.Itoa(k), "O fator é o número de condição original.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um pré-condicionador é aplicado uma vez por iteração durante %d iterações. Quantas aplicações são essas?", k), strconv.Itoa(k), "Uma por iteração.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um pré-condicionador identidade em um sistema %d por %d altera o espectro por qual fator?", k, k), "1", "A identidade deixa o espectro inalterado.", f)
	}
}

func w24Forward(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um vetor calculado difere do vetor exato em %d entradas. Quantas entradas carregam o erro direto absoluto?", n), strconv.Itoa(n), "Toda entrada pode diferir.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um erro direto relativo divide pela norma de uma solução com %d entradas.", n), strconv.Itoa(n), "A norma percorre todas as entradas.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um limitante do erro direto multiplica o número de condição pelo erro reverso para um problema de ordem %d. Quantos fatores o limitante contém?", n), "2", "Condição e erro reverso.", f)
	}
}

func w24Backward(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um erro reverso perturba %d entradas de dados. Quantas entradas são perturbadas?", n), strconv.Itoa(n), "Toda entrada pode se mover.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Para um problema de ordem %d, a análise reversa de primeira ordem limita o erro por uma constante vezes o épsilon de máquina. Qual é o expoente do épsilon de máquina?", n), "1", "Digite 1 para primeira ordem em épsilon.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um limitante do erro reverso para um sistema %d por %d mede a perturbação em quantas entradas da matriz?", n, n), strconv.Itoa(n*n), "Toda entrada pode ser perturbada.", f)
	}
}

func w24Epsilon(kp int) generator.Problem {
	b := w24N(30, 90)
	f := map[string]string{}
	w24I(f, "b", b)
	digits := int(float64(b) * 0.30103)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Um formato de ponto flutuante tem %d bits de significando. Qual é o expoente de dois para a lacuna em um?", b), strconv.Itoa(b-1), "A lacuna em um é dois elevado a menos (b-1).", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um formato tem %d bits de significando. Aproximadamente quantos dígitos decimais ele carrega?", b), strconv.Itoa(digits), "Multiplique os bits pelo log de base dez de dois.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um formato tem %d bits de significando. Qual é o expoente de dois para o erro de arredondamento unitário?", b), strconv.Itoa(b), "O erro de arredondamento unitário é metade da lacuna, então o expoente aumenta em um.", f)
	}
}

func w24Growth(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A eliminação de Gauss sem pivoteamento em uma matriz de ordem %d tem um fator de crescimento no pior caso de dois elevado a qual expoente?", n), strconv.Itoa(n-1), "O pior caso é dois elevado a n menos um.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um fator de crescimento de dois elevado à potência %d é reportado. Qual é o expoente?", n-1), strconv.Itoa(n-1), "O expoente é n menos um.", f)
	default:
		return w24P(kp, fmt.Sprintf("O pivoteamento parcial em uma matriz de ordem %d mantém os multiplicadores limitados por qual inteiro?", n), "1", "O pivoteamento parcial limita os multiplicadores por um.", f)
	}
}

func w24Pivoting(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("O pivoteamento parcial em uma matriz de ordem %d realiza quantas trocas de linhas no pior caso?", n), strconv.Itoa(n-1), "Uma troca por etapa de eliminação.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("O pivoteamento completo em uma matriz de ordem %d mantém os multiplicadores limitados por qual número inteiro?", n), "1", "O pivoteamento completo também limita os multiplicadores por um.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma permutação de %d linhas pode ser escolhida de quantas maneiras?", n), strconv.Itoa(w24Fact(n)), "Conte as permutações.", f)
	}
}

func w24CondErr(kp int) generator.Problem {
	k := w24N(2, 60)
	d := w24N(1, 12)
	f := map[string]string{}
	w24I(f, "k", k)
	w24I(f, "d", d)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma matriz tem número de condição %d. Por qual fator uma perturbação relativa nos dados pode ser amplificada?", k), strconv.Itoa(k), "O número de condição é o fator de amplificação.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um número de condição tem %d dígitos decimais e a precisão de trabalho tem %d dígitos a mais. Quantos dígitos a resposta pode perder?", d, k), strconv.Itoa(d), "Os dígitos do número de condição são a perda.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um problema de ordem %d tem número de condição %d. Quantos dígitos de precisão podem ser perdidos no pior caso?", k, d), strconv.Itoa(d), "O número de condição controla a perda.", f)
	}
}

func w24ResBound(kp int) generator.Problem {
	n := w24N(2, 60)
	m := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "m", m)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma cota para o resíduo de um sistema com %d incógnitas limita quantas entradas do erro?", n), strconv.Itoa(n), "A cota cobre todo o vetor.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um solucionador retroestável controla o resíduo até a primeira ordem em épsilon para um sistema com %d equações. Que ordem é essa?", m), "1", "Digite 1 para primeira ordem.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma cota para o resíduo multiplica a norma da inversa pelo resíduo para um sistema %d por %d. Quantas normas de matriz entram?", n, n), "2", "A norma da inversa e a norma do resíduo.", f)
	}
}

func w24Component(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma cota por componente acompanha %d entradas separadamente. Quantas cotas por entrada são calculadas?", n), strconv.Itoa(n), "Uma por entrada.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um erro reverso por componente mede perturbações relativas de %d entradas dos dados. Quantos erros relativos são medidos?", n), strconv.Itoa(n), "Uma por entrada.", f)
	default:
		return w24P(kp, fmt.Sprintf("Um número de condição por componente respeita as unidades de %d entradas. Quantas escolhas de escala o escalonamento de linhas acrescenta?", n), strconv.Itoa(n), "Uma escala por linha.", f)
	}
}

func w24Perturb(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma matriz normal de ordem %d é perturbada por uma matriz de norma um. No máximo, quanto cada autovalor pode se deslocar?", n), "1", "Matrizes normais deslocam os autovalores no máximo pela norma da perturbação.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Uma matriz de ordem %d tem quantos autovalores contados com multiplicidade?", n), strconv.Itoa(n), "O polinômio característico tem grau n.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma cota para o autovetor de uma matriz de ordem %d divide pela lacuna espectral. Quantas lacunas entre autovalores são consideradas?", n), strconv.Itoa(n), "Uma lacuna por autovalor.", f)
	}
}

func w24RankReveal(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Uma fatoração reveladora de posto de uma matriz de ordem %d mantém %d valores singulares grandes. Qual é o posto numérico?", n, r), strconv.Itoa(r), "O posto numérico conta os valores grandes.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Um valor singular de uma matriz de ordem %d é comparado com uma tolerância. Quantos limiares são aplicados?", n), "1", "Um limiar separa o posto da nulidade.", f)
	default:
		return w24P(kp, fmt.Sprintf("Uma matriz de ordem %d de posto numérico %d é truncada. Quantos valores singulares pequenos são descartados?", n, r), strconv.Itoa(n-r), "Os valores descartados são o restante.", f)
	}
}
