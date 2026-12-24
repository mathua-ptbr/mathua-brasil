package linalg

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

var matrixRe = regexp.MustCompile(`\[\[([^\]]+)\],\[([^\]]+)\]\]`)

func Register(reg *generator.Registry) {
	reg.Register("linalg.vector.concept", &vectorConceptGen{})
	reg.Register("linalg.vector.add", &vectorAddGen{})
	reg.Register("linalg.vector.dot", &vectorDotGen{})
	reg.Register("linalg.matrix.concept", &matrixConceptGen{})
	reg.Register("linalg.matrix.add", &matrixAddGen{})
	reg.Register("linalg.matrix.mult", &matrixMultGen{})
	reg.Register("linalg.matrix.identity", &matrixIdentityGen{})
	reg.Register("linalg.det.2x2", &det2x2Gen{})
	reg.Register("linalg.det.3x3", &det3x3Gen{})
	reg.Register("linalg.systems.matrix", &systemsMatrixGen{})
	reg.Register("linalg.systems.row_reduction", &rowReductionGen{})
	reg.Register("linalg.systems.homogeneous", &homogeneousSystemsGen{})
	reg.Register("linalg.apps.leontief", &leontiefGen{})
	reg.Register("linalg.sys.cramer", &cramerGen{})
	reg.Register("linalg.eigen.concept", &eigenConceptGen{})
	reg.Register("linalg.eigen.compute", &eigenComputeGen{})
	reg.Register("linalg.eigen.eigenspace", &eigenspaceGen{})
	reg.Register("linalg.matrix.transpose", &transposeGen{})
	reg.Register("linalg.det.properties", &determinantPropertiesGen{})
	reg.Register("linalg.invertible.theorem", &invertibleTheoremGen{})
	reg.Register("linalg.eigen.similar", &similarMatricesGen{})
	reg.Register("linalg.eigen.complex", &complexEigenGen{})
	reg.Register("linalg.vector.plane", &planeEquationGen{})
	reg.Register("linalg.orth.least_squares", &leastSquaresGen{})
	reg.Register("linalg.lintrans.concept", &transformationsGen{})
	reg.Register("linalg.vec.span", &spanGen{})
	reg.Register("linalg.vec.basis", &basisGen{})

	reg.Register("linalg.eigen.diagonalization", &diagonalizationGen{})
	reg.Register("linalg.matrix.rank", &rankGen{})
	reg.Register("linalg.matrix.fundamental_subspaces", &fundamentalSubspacesGen{})
	reg.Register("linalg.vector.cosine_similarity", &cosineSimilarityGen{})
	reg.Register("linalg.vector.parametric", &parametricGen{})
	reg.Register("linalg.inner_product", &innerProductGen{})
	reg.Register("linalg.orth.gram_schmidt", &gramSchmidtGen{})
	reg.Register("linalg.decomp.lu", &luGen{})
	reg.Register("linalg.decomp.qr", &qrGen{})
	reg.Register("linalg.transform.matrix", &transformMatrixGen{})
	reg.Register("linalg.decomp.svd", &svdGen{})
	reg.Register("linalg.decomp.jordan", &jordanGen{})
	reg.Register("linalg.subspace", &subspaceGen{})
	registerFoundations(reg)
	registerBatch(reg)
	registerWave3(reg)
	registerWave24(reg)
}

func containsWord(q, word string) bool {
	fields := strings.FieldsFunc(q, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	})
	for _, f := range fields {
		if f == word {
			return true
		}
	}
	return false
}

// retryable reports whether another redraw is allowed. A generator guard that
// can never be satisfied must cost a weaker problem, never a request that never
// returns.
func retryable(attempt int) bool { return attempt < generator.MaxDrawAttempts }

type vectorConceptGen struct{}

// The concept has three knowledge points: the geometric picture, components
// and unit direction, and vector operations. Practice passes the current
// knowledge-point ordinal, so each rung must ask its own question rather than
// repeating the magnitude prompt from the first rung.
func (g *vectorConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch ctx.KPOrdinal {
	case 2:
		return vectorComponentProblem(ctx)
	case 3:
		return vectorOperationProblem(ctx)
	default:
		return vectorMagnitudeProblem(ctx)
	}
}

func vectorMagnitudeProblem(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var x, y, mag int
	var q, ex string
	for attempt := 0; ; attempt++ {
		m := smallInt(2, 4+tier*2)
		n := smallInt(1, m-1)
		k := smallInt(1, 2+tier)
		x = k * (m*m - n*n)
		y = k * (2 * m * n)
		mag = k * (m*m + n*n)
		if rand.Intn(2) == 0 {
			x, y = y, x
		}
		if tier > 0 && rand.Intn(2) == 0 {
			x = -x
		}
		if tier > 0 && rand.Intn(2) == 0 {
			y = -y
		}
		ansStr := strconv.Itoa(mag)
		q = fmt.Sprintf("Qual é o módulo do vetor \\((%d,%d)\\)?", x, y)
		if mag == x || mag == -x || mag == y || mag == -y || containsWord(q, ansStr) {
			if retryable(attempt) {
				continue
			}
		}
		ex = fmt.Sprintf("Subobjetivo 1: Enunciar a definição euclidiana do módulo de um vetor \\(\\|(x,y)\\| = \\sqrt{x^2 + y^2}\\).\n"+
			"Subobjetivo 2: Substituir as componentes \\(x = %d\\) e \\(y = %d\\): \\(\\sqrt{(%d)^2 + (%d)^2}\\).\n"+
			"Subobjetivo 3: Calcular os quadrados e a raiz: \\(\\sqrt{%d + %d} = \\sqrt{%d} = %d\\).",
			x, y, x, y, x*x, y*y, x*x+y*y, mag)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(mag),
		Explanation: ex,
		Facts: map[string]string{
			"x":      strconv.Itoa(x),
			"y":      strconv.Itoa(y),
			"answer": strconv.Itoa(mag),
		},
	}
}

// vectorComponentProblem asks for one component after the direction vector is
// scaled to a given magnitude. It keeps the answer an integer while exercising
// the unit-direction subgoal from the components knowledge point.
func vectorComponentProblem(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		m := smallInt(2, 4+tier*2)
		n := smallInt(1, m-1)
		k := smallInt(1, 2+tier)
		x := k * (m*m - n*n)
		y := k * (2 * m * n)
		mag := k * (m*m + n*n)
		if rand.Intn(2) == 0 {
			x, y = y, x
		}
		if tier > 0 && rand.Intn(2) == 0 {
			x = -x
		}
		if tier > 0 && rand.Intn(2) == 0 {
			y = -y
		}
		scale := smallInt(2, 4+tier)
		wanted := x * scale
		question := fmt.Sprintf("Um vetor de módulo \\(%d\\) aponta na direção de \\((%d,%d)\\). Qual é a sua componente \\(x\\)?", mag*scale, x, y)
		if containsWord(question, strconv.Itoa(wanted)) {
			if retryable(attempt) {
				continue
			}
		}
		return generator.Problem{
			Question: question,
			Answer:   strconv.Itoa(wanted),
			Explanation: fmt.Sprintf("O vetor direção \\((%d,%d)\\) tem magnitude \\(%d\\). Escalá-lo para magnitude \\(%d\\) multiplica cada componente por \\(%d/%d = %d\\), então a componente \\(x\\) é \\(%d \\cdot %d = %d\\).",
				x, y, mag, mag*scale, mag*scale, mag, scale, scale, x, wanted),
			Facts: map[string]string{
				"x":         strconv.Itoa(x),
				"y":         strconv.Itoa(y),
				"magnitude": strconv.Itoa(mag),
				"scale":     strconv.Itoa(scale),
				"answer":    strconv.Itoa(wanted),
			},
		}
	}
}

// vectorOperationProblem asks for one coordinate of a sum. The concept is
// graded as a number, so the question targets a single component rather than
// the tuple that the separate vector-addition concept uses.
func vectorOperationProblem(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	bound := 3 + tier*3
	for attempt := 0; ; attempt++ {
		a := smallInt(1, bound)
		b := smallInt(1, bound)
		c := smallInt(1, bound)
		d := smallInt(1, bound)
		if rand.Intn(2) == 0 {
			a = -a
		}
		if rand.Intn(2) == 0 {
			b = -b
		}
		if rand.Intn(2) == 0 {
			c = -c
		}
		if rand.Intn(2) == 0 {
			d = -d
		}
		answer := a + c
		question := fmt.Sprintf("Dados \\(\\mathbf{u}=(%d,%d)\\) e \\(\\mathbf{v}=(%d,%d)\\), qual é a componente \\(x\\) de \\(\\mathbf{u}+\\mathbf{v}\\)?", a, b, c, d)
		if containsWord(question, strconv.Itoa(answer)) {
			if retryable(attempt) {
				continue
			}
		}
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(answer),
			Explanation: fmt.Sprintf("Some as componentes \\(x\\): \\(%d + (%d) = %d\\). As componentes \\(y\\) somam-se independentemente: \\(%d + (%d) = %d\\).", a, c, answer, b, d, b+d),
			Facts: map[string]string{
				"u1":     strconv.Itoa(a),
				"u2":     strconv.Itoa(b),
				"v1":     strconv.Itoa(c),
				"v2":     strconv.Itoa(d),
				"answer": strconv.Itoa(answer),
			},
		}
	}
}

type vectorAddGen struct{}

func (g *vectorAddGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a, b := rand.Intn(max(1, scale*2))-scale, rand.Intn(max(1, scale*2))-scale
	c, d := rand.Intn(max(1, scale*2))-scale, rand.Intn(max(1, scale*2))-scale
	if rand.Intn(2) == 0 {
		sumX, sumY := a+c, b+d
		return generator.Problem{
			Question:    fmt.Sprintf("Some os vetores: \\((%d,%d) + (%d,%d) =\\) ?", a, b, c, d),
			Answer:      fmt.Sprintf("(%d,%d)", sumX, sumY),
			Explanation: fmt.Sprintf("(%d,%d) + (%d,%d) = (%d,%d)", a, b, c, d, sumX, sumY),
		}
	}
	scalar := rand.Intn(max(1, scale)) + 2
	if rand.Intn(2) == 0 {
		scalar = -scalar
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule a multiplicação por escalar: \\(%d \\cdot (%d,%d) =\\) ?", scalar, a, b),
		Answer:      fmt.Sprintf("(%d,%d)", scalar*a, scalar*b),
		Explanation: fmt.Sprintf("%d * (%d,%d) = (%d,%d)", scalar, a, b, scalar*a, scalar*b),
	}
}

type vectorDotGen struct{}

func (g *vectorDotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b, c, d, dot int
	var q, ex string
	for attempt := 0; ; attempt++ {
		bound := 4 + tier*3
		a = smallInt(1, bound)
		b = smallInt(1, bound)
		c = smallInt(1, bound)
		d = smallInt(1, bound)
		if tier > 0 && rand.Intn(2) == 0 {
			a = -a
		}
		if tier > 0 && rand.Intn(2) == 0 {
			b = -b
		}
		if tier > 0 && rand.Intn(2) == 0 {
			c = -c
		}
		if tier > 0 && rand.Intn(2) == 0 {
			d = -d
		}
		dot = a*c + b*d
		ansStr := strconv.Itoa(dot)
		q = fmt.Sprintf("Calcule o produto escalar \\((%d,%d) \\cdot (%d,%d)\\).", a, b, c, d)
		if dot == a || dot == -a || dot == b || dot == -b || dot == c || dot == -c || dot == d || dot == -d || containsWord(q, ansStr) {
			if retryable(attempt) {
				continue
			}
		}
		ex = fmt.Sprintf("Subobjetivo 1: Enuncie a definição do produto escalar em \\(\\mathbb{R}^2\\): \\((u_1, u_2) \\cdot (v_1, v_2) = u_1 v_1 + u_2 v_2\\).\n"+
			"Subobjetivo 2: Substitua os vetores \\((%d,%d)\\) e \\((%d,%d)\\): \\((%d)(%d) + (%d)(%d)\\).\n"+
			"Subobjetivo 3: Calcule os produtos e some: \\(%d + (%d) = %d\\).",
			a, b, c, d, a, c, b, d, a*c, b*d, dot)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(dot),
		Explanation: ex,
		Facts: map[string]string{
			"u1":     strconv.Itoa(a),
			"u2":     strconv.Itoa(b),
			"v1":     strconv.Itoa(c),
			"v2":     strconv.Itoa(d),
			"answer": strconv.Itoa(dot),
		},
	}
}

type matrixConceptGen struct{}

func (g *matrixConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	var rows, cols int
	if rand.Intn(2) == 0 {
		rows, cols = 2, 2
	} else {
		rows, cols = 3, 3
	}
	m := make([][]int, rows)
	for i := range m {
		m[i] = make([]int, cols)
		for j := range m[i] {
			m[i][j] = rand.Intn(max(1, scale*3)) + 1
		}
	}
	r := rand.Intn(rows) + 1
	c := rand.Intn(cols) + 1
	answer := m[r-1][c-1]
	return generator.Problem{
		Question:    fmt.Sprintf("Na matriz \\(%s\\), qual é a entrada \\((%d,%d)\\)?", formatMatrix(m), r, c),
		Answer:      fmt.Sprintf("%d", answer),
		Explanation: fmt.Sprintf("A entrada na linha %d, coluna %d é %d.", r, c, answer),
	}
}

type matrixAddGen struct{}

// A matrix answer is written with brackets and commas. The concept is numeric,
// so the field offered digits only: the syntax existed in the accepted answer
// and nowhere in the interface.
func (g *matrixAddGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Matriz com linhas entre colchetes, por exemplo [[1,2],[3,4]]", InputMode: "text"}
}

func (g *matrixAddGen) Grade(expected, userAnswer string) grader.Result {
	return gradeMatrix(expected, userAnswer)
}

func (g *matrixAddGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := make([][]int, 2)
	b := make([][]int, 2)
	for i := range a {
		a[i] = make([]int, 2)
		b[i] = make([]int, 2)
		for j := range a[i] {
			a[i][j] = rand.Intn(max(1, scale*2)) - scale
			b[i][j] = rand.Intn(max(1, scale*2)) - scale
		}
	}
	if rand.Intn(2) == 0 {
		sum := make([][]int, 2)
		for i := range sum {
			sum[i] = make([]int, 2)
			for j := range sum[i] {
				sum[i][j] = a[i][j] + b[i][j]
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Some as matrizes: \\(%s + %s =\\) ?", formatMatrix(a), formatMatrix(b)),
			Answer:      formatMatrix(sum),
			Explanation: fmt.Sprintf("%s + %s = %s (some as entradas correspondentes)", formatMatrix(a), formatMatrix(b), formatMatrix(sum)),
		}
	}
	scalar := rand.Intn(max(1, scale)) + 2
	if rand.Intn(2) == 0 {
		scalar = -scalar
	}
	prod := make([][]int, 2)
	for i := range prod {
		prod[i] = make([]int, 2)
		for j := range prod[i] {
			prod[i][j] = scalar * a[i][j]
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Calcule a multiplicação por escalar: \\(%d \\cdot %s =\\) ?", scalar, formatMatrix(a)),
		Answer:      formatMatrix(prod),
		Explanation: fmt.Sprintf("%d * %s = %s", scalar, formatMatrix(a), formatMatrix(prod)),
	}
}

type matrixMultGen struct{}

func (g *matrixMultGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Matriz com linhas entre colchetes, por exemplo [[1,2],[3,4]]", InputMode: "text"}
}

func (g *matrixMultGen) Grade(expected, userAnswer string) grader.Result {
	return gradeMatrix(expected, userAnswer)
}

func (g *matrixMultGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := make([][]int, 2)
	b := make([][]int, 2)
	for i := range a {
		a[i] = make([]int, 2)
		b[i] = make([]int, 2)
		for j := range a[i] {
			a[i][j] = rand.Intn(max(1, scale*2)) - scale
			b[i][j] = rand.Intn(max(1, scale*2)) - scale
		}
	}
	c := make([][]int, 2)
	for i := range c {
		c[i] = make([]int, 2)
	}
	c[0][0] = a[0][0]*b[0][0] + a[0][1]*b[1][0]
	c[0][1] = a[0][0]*b[0][1] + a[0][1]*b[1][1]
	c[1][0] = a[1][0]*b[0][0] + a[1][1]*b[1][0]
	c[1][1] = a[1][0]*b[0][1] + a[1][1]*b[1][1]
	return generator.Problem{
		Question:    fmt.Sprintf("Multiplique as matrizes: \\(%s \\times %s =\\) ?", formatMatrix(a), formatMatrix(b)),
		Answer:      formatMatrix(c),
		Explanation: fmt.Sprintf("%s × %s = %s", formatMatrix(a), formatMatrix(b), formatMatrix(c)),
	}
}

type matrixIdentityGen struct{}

func (g *matrixIdentityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Identity vector multiplication I_2 v = v
		v1 := mathutil.ScaleInt(ctx.Difficulty, 1, 10)
		v2 := mathutil.ScaleInt(ctx.Difficulty, 1, 10)
		if rand.Intn(2) == 0 {
			v1 = -v1
		}
		if rand.Intn(2) == 0 {
			v2 = -v2
		}
		comp := 1
		ans := v1
		if rand.Intn(2) == 0 {
			comp = 2
			ans = v2
		}
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(I_2\\) a matriz identidade \\(2 \\times 2\\) e \\(v = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\). Encontre a componente %d do vetor produto \\(I_2 v\\).", v1, v2, comp),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a propriedade fundamental da matriz identidade: \\(I_n v = v\\) para qualquer vetor \\(v\\).\n"+
				"Subobjetivo 2: Substitua as componentes do vetor: \\(I_2 \\begin{pmatrix} %d \\\\ %d \\end{pmatrix} = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\).\n"+
				"Subobjetivo 3: Extraia a componente %d, obtendo %d.", v1, v2, v1, v2, comp, ans),
		}
	case 1:
		// Determinant of scaled identity det(c * I_n) = c^n
		n := 2
		if ctx.Difficulty > 0.5 {
			n = 3
		}
		c := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		ans := 1
		for i := 0; i < n; i++ {
			ans *= c
		}
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o determinante da matriz identidade escalonada \\(%d \\times %d\\) \\(%d I_%d\\).", n, n, c, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a identidade de escalonamento do determinante para matrizes identidade: \\(\\det(c I_n) = c^n\\).\n"+
				"Subobjetivo 2: Substitua a dimensão \\(n = %d\\) e o escalar \\(c = %d\\): \\((%d)^{%d}\\).\n"+
				"Subobjetivo 3: Calcule a potência para obter %d.", n, c, c, n, ans),
		}
	case 2:
		// Trace of identity matrix tr(I_n) = n
		n := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule o traço da matriz identidade \\(%d \\times %d\\) \\(I_%d\\).", n, n, n),
			Answer:   fmt.Sprintf("%d", n),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a definição de traço como a soma de todos os elementos da diagonal: \\(\\operatorname{tr}(A) = \\sum_{i=1}^n a_{ii}\\).\n"+
				"Subobjetivo 2: Substitua os elementos da diagonal de \\(I_%d\\), cada um igual a 1: \\(\\sum_{i=1}^{%d} 1\\).\n"+
				"Subobjetivo 3: Calcule a soma para encontrar \\(\\operatorname{tr}(I_%d) = %d\\).", n, n, n, n),
		}
	case 3:
		// Unimodular matrix inverse entry
		rng := rand.New(rand.NewSource(rand.Int63()))
		mat := mathutil.RandomUnimodular2x2(rng, 1+int(ctx.Difficulty*2))
		if mat.Det() == -1 {
			mat.A = -mat.A
			mat.B = -mat.B
		}
		inv, _ := mat.Inverse()
		pos := rand.Intn(4)
		row, col, ans := 1, 1, inv.A
		switch pos {
		case 1:
			row, col, ans = 1, 2, inv.B
		case 2:
			row, col, ans = 2, 1, inv.C
		case 3:
			row, col, ans = 2, 2, inv.D
		}
		return generator.Problem{
			Question: fmt.Sprintf("Para a matriz invertível \\(A = %s\\) com \\(\\det(A) = 1\\), qual é a entrada \\((%d,%d)\\) de sua inversa \\(A^{-1}\\)?", mat.LaTeX(), row, col),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula da inversa de uma matriz \\(2 \\times 2\\): \\(A^{-1} = \\frac{1}{\\det(A)} \\begin{pmatrix} d & -b \\\\ -c & a \\end{pmatrix}\\).\n"+
				"Subobjetivo 2: Substitua os parâmetros da matriz com \\(\\det(A) = 1\\) para construir \\(A^{-1} = %s\\).\n"+
				"Subobjetivo 3: Leia a entrada \\((%d,%d)\\), que é igual a %d.", inv.LaTeX(), row, col, ans),
		}
	default:
		// Determinant of inverse matrix reciprocal
		d := mathutil.ScaleInt(ctx.Difficulty, 2, 7)
		if rand.Intn(2) == 0 {
			d = -d
		}
		return generator.Problem{
			Question: fmt.Sprintf("Se uma matriz invertível \\(A\\) tem \\(\\det(A) = %d\\), calcule o valor de \\(%d \\cdot \\det(A^{-1})\\).", d, d),
			Answer:   "1",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a regra do recíproco do determinante para matrizes invertíveis: \\(\\det(A^{-1}) = \\frac{1}{\\det(A)}\\).\n"+
				"Subobjetivo 2: Substitua \\(\\det(A) = %d\\) na identidade: \\(\\det(A^{-1}) = \\frac{1}{%d}\\).\n"+
				"Subobjetivo 3: Multiplique por %d: \\(%d \\cdot \\frac{1}{%d} = 1\\).", d, d, d, d, d),
		}
	}
}

type det2x2Gen struct{}

func (g *det2x2Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 3, 12)
	a := rand.Intn(2*span+1) - span
	b := rand.Intn(2*span+1) - span
	c := rand.Intn(2*span+1) - span
	d := rand.Intn(2*span+1) - span
	det := a*d - b*c
	return generator.Problem{
		Question: fmt.Sprintf("Encontre o determinante da matriz \\(%s\\).", formatMatrix2([][]int{{a, b}, {c, d}})),
		Answer:   fmt.Sprintf("%d", det),
		Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do determinante de uma matriz \\(2 \\times 2\\): \\(\\det(A) = ad - bc\\).\n"+
			"Subobjetivo 2: Substitua os parâmetros da matriz \\(a = %d, b = %d, c = %d, d = %d\\): \\((%d)(%d) - (%d)(%d)\\).\n"+
			"Subobjetivo 3: Calcule os produtos e subtraia: %d - (%d) = %d.", a, b, c, d, a, d, b, c, a*d, b*c, det),
	}
}

type det3x3Gen struct{}

func (g *det3x3Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	span := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
	for attempt := 0; ; attempt++ {
		m := make([][]int, 3)
		for i := range m {
			m[i] = make([]int, 3)
			for j := range m[i] {
				m[i][j] = rand.Intn(2*span+1) - span
			}
		}
		a, b, c := m[0][0], m[0][1], m[0][2]
		d, e, f := m[1][0], m[1][1], m[1][2]
		gVal, h, i := m[2][0], m[2][1], m[2][2]
		m11 := e*i - f*h
		m12 := d*i - f*gVal
		m13 := d*h - e*gVal
		det := a*m11 - b*m12 + c*m13
		ansStr := fmt.Sprintf("%d", det)
		matStr := formatMatrix(m)
		if det == 0 || containsWord(matStr, ansStr) {
			if retryable(attempt) {
				continue
			}
		}
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o determinante da matriz \\(%s\\).", matStr),
			Answer:   ansStr,
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a expansão de Laplace por cofatores ao longo da primeira linha: \\(\\det(A) = a(ei - fh) - b(di - fg) + c(dh - eg)\\).\n"+
				"Subobjetivo 2: Substitua as entradas da linha e calcule os menores \\(2 \\times 2\\): \\(M_{11} = %d, M_{12} = %d, M_{13} = %d\\).\n"+
				"Subobjetivo 3: Combine com sinais alternados: \\(%d(%d) - (%d)(%d) + (%d)(%d) = %d\\).", m11, m12, m13, a, m11, b, m12, c, m13, det),
		}
	}
}

type systemsMatrixGen struct{}

// randomMatrixCoefficients returns a 2x2 coefficient matrix with a non-zero
// determinant. A singular matrix has either no solution or infinitely many
// solutions, so it cannot be represented by the single tuple this generator
// asks for. The two zero-row fallbacks keep the question non-degenerate, and
// the final fixed matrix guarantees termination even if the sampled range were
// to contain no invertible pair.
func randomMatrixCoefficients(scale int) (a, b, c, d int) {
	span := max(1, scale*2)
	for i := 0; i < 100; i++ {
		a, b = rand.Intn(span)-scale, rand.Intn(span)-scale
		c, d = rand.Intn(span)-scale, rand.Intn(span)-scale
		if a == 0 && c == 0 {
			a = 1
			c = 2
		}
		if b == 0 && d == 0 {
			b = 1
			d = 3
		}
		if a*d-b*c != 0 {
			return a, b, c, d
		}
	}
	return 1, 1, 1, 2
}

func (g *systemsMatrixGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	x := rand.Intn(max(1, scale*2)) - scale
	y := rand.Intn(max(1, scale*2)) - scale
	a, b, c, d := randomMatrixCoefficients(scale)
	e1 := a*x + b*y
	e2 := c*x + d*y
	return generator.Problem{
		Question:    fmt.Sprintf("Resolva o sistema linear usando matrizes: \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\)", a, b, e1, c, d, e2),
		Answer:      fmt.Sprintf("(%d,%d)", x, y),
		Explanation: fmt.Sprintf("A solução é x=%d, y=%d.", x, y),
	}
}

type cramerGen struct{}

func (g *cramerGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rng := rand.New(rand.NewSource(rand.Int63()))
	for attempt := 0; attempt < 100; attempt++ {
		mat := mathutil.RandomUnimodular2x2(rng, 1+int(ctx.Difficulty*3))
		a, b := mat.A, mat.B
		c, d := mat.C, mat.D
		if b == 0 || c == 0 {
			continue
		}
		detA := a*d - b*c

		x := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		y := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		if rand.Intn(2) == 0 {
			x = -x
		}
		if rand.Intn(2) == 0 {
			y = -y
		}
		e1 := a*x + b*y
		e2 := c*x + d*y

		askX := rand.Intn(2) == 0
		if askX {
			detX := e1*d - b*e2
			valX := detX / detA
			ansStr := fmt.Sprintf("%d", valX)
			q := fmt.Sprintf("Use a regra de Cramer para encontrar \\(x\\) no sistema linear: \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\).", a, b, e1, c, d, e2)
			if strings.Contains(q, ansStr) || valX == e1 || valX == e2 || valX == a || valX == b || valX == c || valX == d {
				continue
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a regra de Cramer para a coordenada \\(x\\): \\(x = \\frac{\\det(A_x)}{\\det(A)}\\).\n"+
				"Subobjetivo 2: Calcule o determinante dos coeficientes \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d\\) e o determinante modificado \\(\\det(A_x) = (%d)(%d) - (%d)(%d) = %d\\).\n"+
				"Subobjetivo 3: Divida os determinantes: \\(x = \\frac{%d}{%d} = %d\\).", a, d, b, c, detA, e1, d, b, e2, detX, detX, detA, valX)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
			}
		}
		detY := a*e2 - e1*c
		valY := detY / detA
		ansStr := fmt.Sprintf("%d", valY)
		q := fmt.Sprintf("Use a regra de Cramer para encontrar \\(y\\) no sistema linear: \\(%dx + %dy = %d\\), \\(%dx + %dy = %d\\).", a, b, e1, c, d, e2)
		if strings.Contains(q, ansStr) || valY == e1 || valY == e2 || valY == a || valY == b || valY == c || valY == d {
			continue
		}
		ex := fmt.Sprintf("Subobjetivo 1: Enuncie a regra de Cramer para a coordenada \\(y\\): \\(y = \\frac{\\det(A_y)}{\\det(A)}\\).\n"+
			"Subobjetivo 2: Calcule o determinante dos coeficientes \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d\\) e o determinante modificado \\(\\det(A_y) = (%d)(%d) - (%d)(%d) = %d\\).\n"+
			"Subobjetivo 3: Divida os determinantes: \\(y = \\frac{%d}{%d} = %d\\).", a, d, b, c, detA, a, e2, e1, c, detY, detY, detA, valY)
		return generator.Problem{
			Question:    q,
			Answer:      ansStr,
			Explanation: ex,
		}
	}
	return generator.Problem{
		Question:    "Use a regra de Cramer para encontrar \\(x\\) no sistema linear: \\(2x + 1y = 7\\), \\(1x + 1y = 4\\).",
		Answer:      "3",
		Explanation: "det(A) = 1, det(Ax) = 3, logo x = 3.",
	}
}

type eigenConceptGen struct{}

func (g *eigenConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Av = lambda v
		lambda := smallInt(1, 5+int(ctx.Difficulty*3))
		k := smallInt(1, 3)
		b := smallInt(-2, 3)
		a := lambda - b*k
		d := smallInt(-2, 3)
		c := k * (lambda - d)
		return generator.Problem{
			Question:    fmt.Sprintf("O vetor \\(v = \\begin{pmatrix} 1 \\\\ %d \\end{pmatrix}\\) é um autovetor da matriz \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\). Encontre o autovalor correspondente \\(\\lambda\\).", k, a, b, c, d),
			Answer:      fmt.Sprintf("%d", lambda),
			Explanation: fmt.Sprintf("Um autovetor satisfaz \\(Av = \\lambda v\\). Calculando a primeira componente de \\(Av\\), obtemos \\(%d(1) + (%d)(%d) = %d\\). Portanto \\(\\lambda = %d\\).", a, b, k, lambda, lambda),
		}
	case 1:
		// tr(A) = lambda1 + lambda2, with A = P diag(lambda1, lambda2) P^-1 for
		// P = [[1,1],[1,2]]. Building A this way makes the stated lambda1 an
		// actual eigenvalue; arbitrary entries would make the premise false.
		l1 := smallInt(-4, 4)
		l2 := smallInt(-4, 4)
		a := 2*l1 - l2
		b := l2 - l1
		c := 2*l1 - 2*l2
		d := 2*l2 - l1
		tr := a + d
		return generator.Problem{
			Question:    fmt.Sprintf("A matriz \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\) tem um autovalor \\(\\lambda_1 = %d\\). Usando a fórmula do traço \\(\\operatorname{tr}(A) = \\lambda_1 + \\lambda_2\\), calcule o segundo autovalor \\(\\lambda_2\\).", a, b, c, d, l1),
			Answer:      fmt.Sprintf("%d", l2),
			Explanation: fmt.Sprintf("O traço de uma matriz quadrada é a soma de seus autovalores: \\(\\operatorname{tr}(A) = %d + (%d) = %d\\). Assim, \\(\\lambda_2 = \\operatorname{tr}(A) - \\lambda_1 = %d - (%d) = %d\\).", a, d, tr, tr, l1, l2),
		}
	case 2:
		// det(A) = lambda1 * lambda2
		a := smallInt(-4, 4)
		d := smallInt(-4, 4)
		b := smallInt(-3, 3)
		c := smallInt(-3, 3)
		det := a*d - b*c
		return generator.Problem{
			Question:    fmt.Sprintf("Para a matriz \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\), qual é o produto de seus autovalores \\(\\lambda_1 \\lambda_2\\)?", a, b, c, d),
			Answer:      fmt.Sprintf("%d", det),
			Explanation: fmt.Sprintf("O produto de todos os autovalores de uma matriz é igual ao seu determinante: \\(\\lambda_1 \\lambda_2 = \\det(A) = (%d)(%d) - (%d)(%d) = %d\\).", a, d, b, c, det),
		}
	case 3:
		// c * lambda
		lambda := smallInt(-5, 5)
		for lambda == 0 {
			lambda = smallInt(-5, 5)
		}
		c := smallInt(2, 5)
		ans := c * lambda
		return generator.Problem{
			Question:    fmt.Sprintf("Se a matriz \\(A\\) tem um autovalor \\(\\lambda = %d\\), qual é o autovalor correspondente da matriz escalonada \\(%d A\\)?", lambda, c),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Para qualquer escalar \\(c\\), os autovalores de \\(cA\\) são \\(c\\lambda\\). Aqui \\(%d \\cdot (%d) = %d\\).", c, lambda, ans),
		}
	default:
		// lambda + c
		lambda := smallInt(-5, 5)
		c := smallInt(-5, 5)
		for c == 0 {
			c = smallInt(-5, 5)
		}
		ans := lambda + c
		return generator.Problem{
			Question:    fmt.Sprintf("Se a matriz \\(A\\) tem um autovalor \\(\\lambda = %d\\), qual é o autovalor correspondente da matriz deslocada \\(A + %d I\\)?", lambda, c),
			Answer:      fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Se \\(Av = \\lambda v\\), então \\((A + %d I)v = Av + %d v = (%d + %d)v = %d v\\). O autovalor é %d.", c, c, lambda, c, ans, ans),
		}
	}
}

type eigenComputeGen struct{}

func (g *eigenComputeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	shears := [][4]int{
		{1, 1, 0, 1},
		{1, -1, 0, 1},
		{1, 0, 1, 1},
		{1, 0, -1, 1},
		{1, 2, 0, 1},
		{1, 0, 2, 1},
		{1, 3, 0, 1},
		{1, 0, 3, 1},
		{1, 0, -2, 1},
		{1, -2, 0, 1},
	}

	for attempt := 0; ; attempt++ {
		if ctx.Difficulty >= 0.4 {
			rng := rand.New(rand.NewSource(rand.Int63()))
			l1 := rand.Intn(5) - 3 // -3 to 1
			if l1 == 0 {
				l1 = -2
			}
			l2 := l1 + 1 + rand.Intn(3)
			if l2 == 0 {
				l2 = 1
			}
			l3 := l2 + 1 + rand.Intn(3)
			if l3 == 0 {
				l3 = 2
			}
			mat3, _, ok := mathutil.IntegerEigenvalues3x3(rng, l1, l2, l3, 2)
			if ok {
				ansStr := fmt.Sprintf("%d,%d,%d", l1, l2, l3)
				tr := mat3.Trace()
				det := mat3.Det()
				cof := mat3.CofactorMatrix()
				c1 := cof.Entry[0][0] + cof.Entry[1][1] + cof.Entry[2][2]
				return generator.Problem{
					Question: fmt.Sprintf("Encontre os autovalores da matriz \\(%s\\). (Insira separados por vírgulas)", mat3.LaTeX()),
					Answer:   ansStr,
					Explanation: fmt.Sprintf(
						"O polinômio característico é \\(p(\\lambda) = \\det(A - \\lambda I) = -\\lambda^3 + \\operatorname{tr}(A)\\lambda^2 - c_1\\lambda + \\det(A) = 0\\). "+
							"Aqui \\(\\operatorname{tr}(A) = %d\\), a soma dos menores principais é \\(c_1 = %d\\) e \\(\\det(A) = %d\\). "+
							"A fatoração resulta em \\(-(\\lambda - %d)(\\lambda - %d)(\\lambda - %d) = 0\\), fornecendo os autovalores %d, %d e %d.",
						tr, c1, det, l1, l2, l3, l1, l2, l3,
					),
				}
			}
		}

		// Pick distinct integer eigenvalues
		l1 := rand.Intn(7) - 3 // -3 to 3
		if l1 == 0 {
			l1 = -2
		}
		l2 := l1 + rand.Intn(4) + 1
		if l2 == 0 {
			l2 = 2
		}
		if l1 == l2 {
			l2 = l1 + 1
		}
		if l1 > l2 {
			l1, l2 = l2, l1
		}

		s1 := shears[rand.Intn(len(shears))]
		s2 := shears[rand.Intn(len(shears))]
		p := s1[0]*s2[0] + s1[1]*s2[2]
		q := s1[0]*s2[1] + s1[1]*s2[3]
		r := s1[2]*s2[0] + s1[3]*s2[2]
		s := s1[2]*s2[1] + s1[3]*s2[3]

		// A = P * D * P^{-1} with det(P) = 1
		a11 := p*s*l1 - q*r*l2
		a12 := p * q * (l2 - l1)
		a21 := r * s * (l1 - l2)
		a22 := -q*r*l1 + p*s*l2

		// Reject triangular matrices or matrices where eigenvalues match any entry
		if a12 == 0 || a21 == 0 {
			if retryable(attempt) {
				continue
			}
		}
		if a11 == l1 || a11 == l2 || a22 == l1 || a22 == l2 || a12 == l1 || a12 == l2 || a21 == l1 || a21 == l2 {
			if retryable(attempt) {
				continue
			}
		}
		if mathutil.Abs(a11) > 25 || mathutil.Abs(a22) > 25 || mathutil.Abs(a12) > 25 || mathutil.Abs(a21) > 25 {
			if retryable(attempt) {
				continue
			}
		}

		ansStr := fmt.Sprintf("%d,%d", l1, l2)
		matStr := formatMatrix2([][]int{{a11, a12}, {a21, a22}})
		if strings.Contains(matStr, ansStr) {
			if retryable(attempt) {
				continue
			}
		}

		tr := a11 + a22
		det := a11*a22 - a12*a21

		return generator.Problem{
			Question: fmt.Sprintf("Encontre os autovalores da matriz \\(%s\\). (Insira do menor para o maior separados por vírgula)", matStr),
			Answer:   ansStr,
			Explanation: fmt.Sprintf(
				"A equação característica é \\(\\det(A - \\lambda I) = \\lambda^2 - \\operatorname{tr}(A)\\lambda + \\det(A) = 0\\). "+
					"Aqui \\(\\operatorname{tr}(A) = %d + %d = %d\\) e \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d\\). "+
					"Resolvendo \\(\\lambda^2 - %d\\lambda + %d = (\\lambda - %d)(\\lambda - %d) = 0\\), obtemos os autovalores %d e %d.",
				a11, a22, tr, a11, a22, a12, a21, det, tr, det, l1, l2, l1, l2,
			),
		}
	}
}

type transformationsGen struct{}

func (g *transformationsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a, b := rand.Intn(max(1, scale*2))+1, rand.Intn(max(1, scale*2))+1
	x, y := rand.Intn(max(1, scale*2))-scale, rand.Intn(max(1, scale*2))-scale
	return generator.Problem{
		Question:    fmt.Sprintf("Sob a transformação linear \\(T(x,y) = (%dx,%dy)\\), para onde o ponto \\((%d,%d)\\) é levado?", a, b, x, y),
		Answer:      fmt.Sprintf("(%d,%d)", a*x, b*y),
		Explanation: fmt.Sprintf("T(%d,%d) = (%d*%d, %d*%d) = (%d,%d)", x, y, a, x, b, y, a*x, b*y),
	}
}

type spanGen struct{}

func (g *spanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Dimension of span of two vectors in R^2
			dependent := rand.Intn(2) == 0
			if dependent {
				v1 := smallInt(2, 5+tier*2)
				v2 := smallInt(2, 5+tier*2)
				m := smallInt(2, 3+tier)
				w1 := m * v1
				w2 := m * v2
				q := fmt.Sprintf("Qual é a dimensão do subespaço \\(\\operatorname{span}\\{(%d,%d), (%d,%d)\\}\\) em \\(\\mathbb{R}^2\\)?", v1, v2, w1, w2)
				ex := fmt.Sprintf("Subobjetivo 1: Enuncie o critério de dependência linear para o gerador em \\(\\mathbb{R}^2\\): dois vetores não nulos geram uma reta de dimensão 1 se forem proporcionais.\n"+
					"Subobjetivo 2: Observe que o vetor \\((%d,%d)\\) é igual a %d vezes o vetor \\((%d,%d)\\).\n"+
					"Subobjetivo 3: Conclua que os vetores são linearmente dependentes, então a dimensão do subespaço é 1.",
					w1, w2, m, v1, v2)
				return generator.Problem{
					Question:    q,
					Answer:      "1",
					Explanation: ex,
					Facts: map[string]string{
						"v1":     strconv.Itoa(v1),
						"v2":     strconv.Itoa(v2),
						"w1":     strconv.Itoa(w1),
						"w2":     strconv.Itoa(w2),
						"answer": "1",
					},
				}
			}
			v1 := smallInt(2, 6+tier*2)
			w2 := smallInt(2, 6+tier*2)
			q := fmt.Sprintf("Qual é a dimensão do subespaço \\(\\operatorname{span}\\{(%d,0), (0,%d)\\}\\) em \\(\\mathbb{R}^2\\)?", v1, w2)
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie o critério de independência linear para o gerador em \\(\\mathbb{R}^2\\): dois vetores ortogonais não nulos geram todo o espaço de dimensão 2.\n"+
				"Subobjetivo 2: Calcule o determinante da matriz \\(\\begin{pmatrix} %d & 0 \\\\ 0 & %d \\end{pmatrix}\\), obtendo \\((%d)(%d) - 0 = %d \\ne 0\\).\n"+
				"Subobjetivo 3: Conclua que os vetores são linearmente independentes, logo a dimensão do subespaço é 2.",
				v1, w2, v1, w2, v1*w2)
			return generator.Problem{
				Question:    q,
				Answer:      "2",
				Explanation: ex,
				Facts: map[string]string{
					"v1":     strconv.Itoa(v1),
					"w2":     strconv.Itoa(w2),
					"answer": "2",
				},
			}
		case 1:
			// Linear combination scalar c
			c := smallInt(2, 5+tier*3)
			x := smallInt(2, 6+tier*2)
			y := smallInt(2, 6+tier*2)
			cx := c * x
			cy := c * y
			ansStr := strconv.Itoa(c)
			q := fmt.Sprintf("Encontre o escalar \\(c\\) tal que \\((%d,%d) = c(%d,%d)\\), mostrando que \\((%d,%d)\\) pertence a \\(\\operatorname{span}\\{(%d,%d)\\}\\).", cx, cy, x, y, cx, cy, x, y)
			if c == x || c == y || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a condição de multiplicação escalar coordenada a coordenada \\((%d,%d) = c(%d,%d)\\), exigindo \\(%d = c(%d)\\) e \\(%d = c(%d)\\).\n"+
				"Subobjetivo 2: Resolva a equação da primeira coordenada para o escalar: \\(c = \\frac{%d}{%d}\\).\n"+
				"Subobjetivo 3: Calcule o quociente para encontrar \\(c = %d\\).",
				cx, cy, x, y, cx, x, cy, y, cx, x, c)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"cx":     strconv.Itoa(cx),
					"cy":     strconv.Itoa(cy),
					"x":      strconv.Itoa(x),
					"y":      strconv.Itoa(y),
					"answer": ansStr,
				},
			}
		case 2:
			// Parameter k making vectors linearly dependent
			a := smallInt(2, 5+tier*2)
			b := smallInt(2, 5+tier*2)
			m := smallInt(2, 4+tier)
			cVal := m * a
			k := m * b
			ansStr := strconv.Itoa(k)
			q := fmt.Sprintf("Para qual valor inteiro de \\(k\\) os vetores \\(v = (%d,%d)\\) e \\(w = (%d,k)\\) deixam de gerar \\(\\mathbb{R}^2\\)?", a, b, cVal)
			if k == a || k == b || k == cVal || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a condição de geração: dois vetores em \\(\\mathbb{R}^2\\) deixam de gerar se e somente se seu determinante se anula: \\((%d)(k) - (%d)(%d) = 0\\).\n"+
				"Subobjetivo 2: Substitua os parâmetros na equação linear: \\(%d k - %d = 0\\), logo \\(%d k = %d\\).\n"+
				"Subobjetivo 3: Divida pelo coeficiente para resolver para \\(k\\): \\(k = \\frac{%d}{%d} = %d\\).",
				a, b, cVal, a, b*cVal, a, b*cVal, b*cVal, a, k)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"c":      strconv.Itoa(cVal),
					"answer": ansStr,
				},
			}
		case 3:
			// Dimension of 3 vectors with 0 in z coordinate
			x := smallInt(2, 7+tier*3)
			y := smallInt(2, 7+tier*3)
			q := fmt.Sprintf("Considere os vetores \\(v_1 = (1,0,0)\\), \\(v_2 = (0,1,0)\\) e \\(v_3 = (%d,%d,0)\\). Qual é a dimensão de \\(\\operatorname{span}\\{v_1, v_2, v_3\\}\\)?", x, y)
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a restrição ao subespaço: os três vetores têm componente \\(z\\) nula e, portanto, pertencem ao plano \\(xy\\).\n"+
				"Subobjetivo 2: Observe que \\(v_1 = (1,0,0)\\) e \\(v_2 = (0,1,0)\\) formam uma base ortonormal para o plano \\(xy\\), enquanto \\(v_3 = %d v_1 + %d v_2\\) é uma combinação linear deles.\n"+
				"Subobjetivo 3: Conclua que o subespaço gerado é igual ao plano \\(xy\\) bidimensional, logo a dimensão é 2.",
				x, y)
			return generator.Problem{
				Question:    q,
				Answer:      "2",
				Explanation: ex,
				Facts: map[string]string{
					"x":      strconv.Itoa(x),
					"y":      strconv.Itoa(y),
					"answer": "2",
				},
			}
		default:
			// Span of k standard basis vectors in R^n: dimension of orthogonal complement
			k := smallInt(2, 4+tier*2)
			n := k + smallInt(2, 4+tier)
			ans := n - k
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Seja \\(S\\) um subconjunto de %d vetores distintos da base canônica unitária em \\(\\mathbb{R}^{%d}\\). Qual é a dimensão do complemento ortogonal \\((\\operatorname{span}(S))^\\perp\\)?", k, n)
			if ans == k || ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie o teorema da dimensão do complemento ortogonal: \\(\\dim(W^\\perp) = n - \\dim(W)\\) em \\(\\mathbb{R}^n\\).\n"+
				"Subobjetivo 2: Substitua a dimensão do espaço ambiente \\(n = %d\\) e a dimensão do subespaço gerado \\(\\dim(\\operatorname{span}(S)) = %d\\): %d - %d.\n"+
				"Subobjetivo 3: Calcule a dimensão: %d.",
				n, k, n, k, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"k":      strconv.Itoa(k),
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		}
	}
}

type basisGen struct{}

func (g *basisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Polynomial space P_n
			n := smallInt(2, 6+tier*4)
			ans := n + 1
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do espaço vetorial \\(\\mathcal{P}_{%d}\\) dos polinômios reais de grau no máximo %d?", n, n)
			if ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a base monomial padrão para \\(\\mathcal{P}_{%d}\\): \\(\\{1, x, x^2, \\dots, x^{%d}\\}\\).\n"+
				"Subobjetivo 2: Conte os elementos da base: %d termos de grau mais 1 termo constante: %d + 1.\n"+
				"Subobjetivo 3: Conclua que \\(\\dim(\\mathcal{P}_{%d}) = %d\\).",
				n, n, n, n, n, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		case 1:
			// Matrix space M_{m x n}
			m := smallInt(2, 4+tier*2)
			n := smallInt(2, 4+tier*2)
			ans := m * n
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do espaço vetorial \\(\\mathcal{M}_{%d \\times %d}(\\mathbb{R})\\) de todas as matrizes reais %d por %d?", m, n, m, n)
			if ans == m || ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a base canônica de matrizes unitárias \\(E_{ij}\\) para \\(\\mathcal{M}_{%d \\times %d}(\\mathbb{R})\\).\n"+
				"Subobjetivo 2: Multiplique as dimensões de linha e coluna: \\((%d) \\times (%d)\\).\n"+
				"Subobjetivo 3: Calcule o produto para encontrar \\(\\dim = %d\\).",
				m, n, m, n, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"m":      strconv.Itoa(m),
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		case 2:
			// Trace-zero diagonal matrices
			n := smallInt(3, 7+tier*3)
			ans := n - 1
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do subespaço de todas as matrizes diagonais %d por %d com traço zero em \\(\\mathcal{M}_{%d \\times %d}(\\mathbb{R})\\)?", n, n, n, n)
			if ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a restrição de traço sobre matrizes diagonais: uma matriz diagonal \\(n \\times n\\) tem \\(n\\) entradas diagonais livres e a condição de traço \\(d_{11} + \\dots + d_{nn} = 0\\) impõe 1 restrição linear.\n"+
				"Subobjetivo 2: Subtraia a restrição linear da dimensão diagonal total: %d - 1.\n"+
				"Subobjetivo 3: Calcule a dimensão: %d.",
				n, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		case 3:
			// Coordinates with respect to an upper triangular basis
			a := smallInt(2, 4+tier)
			c1 := smallInt(2, 6+tier*3)
			c2 := smallInt(2, 5+tier*2)
			w1 := c1 + a*c2
			w2 := c2
			ansStr := strconv.Itoa(c1)
			q := fmt.Sprintf("Dada a base ordenada \\(\\mathcal{B} = \\{(1,0), (%d,1)\\}\\), encontre a primeira coordenada \\(c_1\\) do vetor \\((%d,%d)\\) em relação a \\(\\mathcal{B}\\).", a, w1, w2)
			if c1 == a || c1 == w1 || c1 == w2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Monte a equação vetorial \\(c_1(1,0) + c_2(%d,1) = (%d,%d)\\).\n"+
				"Subobjetivo 2: Resolva a segunda componente para \\(c_2 = %d\\) e substitua na primeira equação: \\(c_1 + (%d)(%d) = %d\\).\n"+
				"Subobjetivo 3: Resolva para a primeira coordenada: \\(c_1 = %d - %d = %d\\).",
				a, w1, w2, w2, a, w2, w1, w1, a*w2, c1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"w1":     strconv.Itoa(w1),
					"w2":     strconv.Itoa(w2),
					"answer": ansStr,
				},
			}
		default:
			// Symmetric matrices Sym_n
			n := smallInt(2, 5+tier*2)
			ans := n * (n + 1) / 2
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do subespaço de todas as matrizes reais simétricas %d por %d em \\(\\mathcal{M}_{%d \\times %d}(\\mathbb{R})\\)?", n, n, n, n)
			if ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie o teorema da dimensão das matrizes simétricas: \\(\\dim(\\operatorname{Sym}_n) = \\frac{n(n+1)}{2}\\).\n"+
				"Subobjetivo 2: Substitua a dimensão da matriz \\(n = %d\\): \\(\\frac{(%d)(%d + 1)}{2} = \\frac{(%d)(%d)}{2}\\).\n"+
				"Subobjetivo 3: Calcule o produto e divida por 2: \\(\\frac{%d}{2} = %d\\).",
				n, n, n, n, n+1, n*(n+1), ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		}
	}
}

func formatMatrix(m [][]int) string {
	if len(m) == 2 && len(m[0]) == 2 {
		return formatMatrix2(m)
	}
	if len(m) == 3 && len(m[0]) == 3 {
		return formatMatrix3(m)
	}
	return fmt.Sprintf("%v", m)
}

func formatMatrix2(m [][]int) string {
	return fmt.Sprintf("[[%d,%d],[%d,%d]]", m[0][0], m[0][1], m[1][0], m[1][1])
}

func formatMatrix3(m [][]int) string {
	return fmt.Sprintf("[[%d,%d,%d],[%d,%d,%d],[%d,%d,%d]]",
		m[0][0], m[0][1], m[0][2],
		m[1][0], m[1][1], m[1][2],
		m[2][0], m[2][1], m[2][2])
}

func parseMatrix(s string) ([][]int, bool) {
	s = strings.TrimSpace(s)
	// Strip outer math delimiters
	s = strings.TrimPrefix(s, `\(`)
	s = strings.TrimSuffix(s, `\)`)
	s = strings.TrimPrefix(s, "$")
	s = strings.TrimSuffix(s, "$")
	s = strings.TrimSpace(s)

	// Replace unicode minus and LaTeX minus commands
	s = strings.ReplaceAll(s, "−", "-")
	s = strings.ReplaceAll(s, `\minus`, "-")

	// 1. Check for LaTeX environments: \begin{pmatrix} ... \end{pmatrix}, etc.
	var content string
	for _, env := range []string{"pmatrix", "bmatrix", "matrix", "vmatrix", "Vmatrix"} {
		begin := `\begin{` + env + `}`
		end := `\end{` + env + `}`
		if idx := strings.Index(s, begin); idx != -1 {
			if endIdx := strings.Index(s, end); endIdx > idx {
				content = s[idx+len(begin) : endIdx]
				break
			}
		}
	}

	// Also check \left[ ... \right] or \left( ... \right)
	if content == "" {
		if strings.HasPrefix(s, `\left[`) && strings.HasSuffix(s, `\right]`) {
			content = s[len(`\left[`) : len(s)-len(`\right]`)]
		} else if strings.HasPrefix(s, `\left(`) && strings.HasSuffix(s, `\right)`) {
			content = s[len(`\left(`) : len(s)-len(`\right)`)]
		}
	}

	if content != "" {
		content = strings.ReplaceAll(content, `\cr`, `\\`)
		rawRows := strings.Split(content, `\\`)
		var rows [][]int
		for _, rStr := range rawRows {
			rStr = strings.TrimSpace(rStr)
			if rStr == "" {
				continue
			}
			var rawEntries []string
			if strings.Contains(rStr, "&") {
				rawEntries = strings.Split(rStr, "&")
			} else {
				rawEntries = strings.Split(rStr, ",")
			}
			var row []int
			for _, entry := range rawEntries {
				entry = strings.TrimSpace(entry)
				if entry == "" {
					continue
				}
				val, err := strconv.Atoi(entry)
				if err != nil {
					return nil, false
				}
				row = append(row, val)
			}
			if len(row) > 0 {
				rows = append(rows, row)
			}
		}
		if len(rows) > 0 {
			cols := len(rows[0])
			for _, r := range rows[1:] {
				if len(r) != cols {
					return nil, false
				}
			}
			return rows, true
		}
	}

	// 2. Check for bracketed format: [[1, 2], [3, 4]] or [[1, 2, 3], [4, 5, 6], [7, 8, 9]]
	if strings.Contains(s, "[") && strings.Contains(s, "]") {
		rowRegex := regexp.MustCompile(`\[([^\[\]]+)\]`)
		matches := rowRegex.FindAllStringSubmatch(s, -1)
		if len(matches) > 0 {
			var rows [][]int
			for _, m := range matches {
				part := m[1]
				parts := strings.Split(part, ",")
				if len(parts) == 1 && strings.Contains(part, " ") {
					parts = strings.Fields(part)
				}
				var row []int
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p == "" {
						continue
					}
					val, err := strconv.Atoi(p)
					if err != nil {
						return nil, false
					}
					row = append(row, val)
				}
				if len(row) > 0 {
					rows = append(rows, row)
				}
			}
			if len(rows) > 0 {
				cols := len(rows[0])
				for _, r := range rows[1:] {
					if len(r) != cols {
						return nil, false
					}
				}
				return rows, true
			}
		}
	}

	// 3. Raw LaTeX rows with & and \\ without begin/end: e.g. "1 & 2 \\ 3 & 4"
	if strings.Contains(s, `\\`) || strings.Contains(s, "&") {
		rawRows := strings.Split(s, `\\`)
		var rows [][]int
		for _, rStr := range rawRows {
			rStr = strings.TrimSpace(rStr)
			if rStr == "" {
				continue
			}
			rawEntries := strings.Split(rStr, "&")
			var row []int
			for _, entry := range rawEntries {
				entry = strings.TrimSpace(entry)
				if entry == "" {
					continue
				}
				val, err := strconv.Atoi(entry)
				if err != nil {
					return nil, false
				}
				row = append(row, val)
			}
			if len(row) > 0 {
				rows = append(rows, row)
			}
		}
		if len(rows) > 0 {
			cols := len(rows[0])
			for _, r := range rows[1:] {
				if len(r) != cols {
					return nil, false
				}
			}
			return rows, true
		}
	}

	return nil, false
}

func gradeMatrix(expected, userAnswer string) grader.Result {
	eMat, ok := parseMatrix(expected)
	if !ok {
		return grader.Result{Correct: false, Score: 0, Feedback: "Formato de matriz inválido"}
	}
	aMat, ok := parseMatrix(userAnswer)
	if !ok {
		return grader.Result{Correct: false, Score: 0, Feedback: "Formato de matriz inválido"}
	}
	if len(eMat) != len(aMat) || len(eMat[0]) != len(aMat[0]) {
		return grader.Result{Correct: false, Score: 0, Feedback: "Incompatibilidade de dimensões da matriz"}
	}
	for i := range eMat {
		for j := range eMat[i] {
			if eMat[i][j] != aMat[i][j] {
				return grader.Result{Correct: false, Score: 0, Feedback: fmt.Sprintf("Incompatibilidade em (%d,%d)", i+1, j+1)}
			}
		}
	}
	return grader.Result{Correct: true, Score: 1}
}

// Diagonalization: algebraic properties of diagonalizable matrices PDP⁻¹
type diagonalizationGen struct{}

func (g *diagonalizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rng := rand.New(rand.NewSource(rand.Int63()))

	for attempt := 0; attempt < 50; attempt++ {
		if ctx.Difficulty >= 0.4 {
			l1 := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
			l2 := l1 + 1 + rand.Intn(3)
			l3 := l2 + 1 + rand.Intn(3)
			if rand.Intn(2) == 0 {
				l1 = -l1
			}
			mat3, _, ok := mathutil.IntegerEigenvalues3x3(rng, l1, l2, l3, 2)
			if ok {
				mode := rand.Intn(4)
				switch mode {
				case 0:
					// Trace of diagonal matrix D
					tr := l1 + l2 + l3
					ansStr := fmt.Sprintf("%d", tr)
					q := fmt.Sprintf("A matriz 3x3 \\(A = %s\\) é diagonalizável como \\(A = PDP^{-1}\\) com \\(D\\) diagonal. Qual é o traço de \\(D\\)?", mat3.LaTeX())
					if strings.Contains(q, ansStr) {
						continue
					}
					return generator.Problem{
						Question: q,
						Answer:   ansStr,
						Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a invariância do traço por semelhança: \\(\\operatorname{tr}(D) = \\operatorname{tr}(A) = \\lambda_1 + \\lambda_2 + \\lambda_3\\).\n"+
							"Subobjetivo 2: Calcule o traço de \\(A\\) somando suas entradas diagonais: %d + %d + %d.\n"+
							"Subobjetivo 3: Avalie a soma para encontrar \\(\\operatorname{tr}(D) = %d\\).", mat3.Entry[0][0], mat3.Entry[1][1], mat3.Entry[2][2], tr),
					}
				case 1:
					// Determinant of diagonal matrix D
					det := l1 * l2 * l3
					ansStr := fmt.Sprintf("%d", det)
					q := fmt.Sprintf("A matriz 3x3 \\(A = %s\\) é diagonalizável como \\(A = PDP^{-1}\\) com \\(D\\) diagonal. Qual é o determinante de \\(D\\)?", mat3.LaTeX())
					if strings.Contains(q, ansStr) {
						continue
					}
					return generator.Problem{
						Question: q,
						Answer:   ansStr,
						Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a invariância do determinante por semelhança: \\(\\det(D) = \\det(A) = \\lambda_1 \\lambda_2 \\lambda_3\\).\n"+
							"Subobjetivo 2: Calcule \\(\\det(A) = %d\\).\n"+
							"Subobjetivo 3: Conclua que \\(\\det(D) = %d\\).", det, det),
					}
				case 2:
					// Power trace tr(A^2)
					ans := l1*l1 + l2*l2 + l3*l3
					ansStr := fmt.Sprintf("%d", ans)
					q := fmt.Sprintf("Seja \\(A = PDP^{-1}\\) uma matriz 3x3 diagonalizável com matriz diagonal \\(D = \\operatorname{diag}(%d, %d, %d)\\). Calcule \\(\\operatorname{tr}(A^2)\\).", l1, l2, l3)
					if strings.Contains(q, ansStr) {
						continue
					}
					return generator.Problem{
						Question: q,
						Answer:   ansStr,
						Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do traço da potência: \\(\\operatorname{tr}(A^2) = \\operatorname{tr}(D^2) = \\lambda_1^2 + \\lambda_2^2 + \\lambda_3^2\\).\n"+
							"Subobjetivo 2: Substitua os autovalores: \\((%d)^2 + (%d)^2 + (%d)^2\\).\n"+
							"Subobjetivo 3: Avalie os quadrados e some: %d + %d + %d = %d.", l1, l2, l3, l1*l1, l2*l2, l3*l3, ans),
					}
				default:
					// Largest eigenvalue
					larger := l1
					if l2 > larger {
						larger = l2
					}
					if l3 > larger {
						larger = l3
					}
					ansStr := fmt.Sprintf("%d", larger)
					q := fmt.Sprintf("A matriz 3x3 \\(A = %s\\) tem autovalores inteiros distintos. Encontre seu maior autovalor.", mat3.LaTeX())
					if strings.Contains(q, ansStr) {
						continue
					}
					return generator.Problem{
						Question: q,
						Answer:   ansStr,
						Explanation: fmt.Sprintf("Subobjetivo 1: Calcule o polinômio característico \\(\\det(A - \\lambda I) = 0\\) para encontrar os autovalores \\(\\lambda_1 = %d, \\lambda_2 = %d\\) e \\(\\lambda_3 = %d\\).\n"+
							"Subobjetivo 2: Compare os autovalores para identificar o máximo.\n"+
							"Subobjetivo 3: Selecione o maior autovalor: %d.", l1, l2, l3, larger),
					}
				}
			}
		}
	}

	for attempt2 := 0; attempt2 < 50; attempt2++ {
		l1 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		l2 := l1 + mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		if rand.Intn(2) == 0 {
			l1 = -l1
		}
		mat := mathutil.IntegerEigenvalues2x2(rng, l1, l2, 1+int(ctx.Difficulty*2))

		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Trace of diagonal matrix D
			tr := l1 + l2
			ansStr := fmt.Sprintf("%d", tr)
			q := fmt.Sprintf("A matriz \\(A = %s\\) é diagonalizável como \\(A = PDP^{-1}\\) com \\(D\\) diagonal. Qual é o traço de \\(D\\)?", mat.LaTeX())
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a invariância do traço por semelhança: \\(\\operatorname{tr}(D) = \\operatorname{tr}(A) = \\lambda_1 + \\lambda_2\\).\n"+
					"Subobjetivo 2: Calcule o traço de \\(A\\) somando suas entradas diagonais: \\((%d) + (%d)\\).\n"+
					"Subobjetivo 3: Avalie a soma para encontrar \\(\\operatorname{tr}(D) = %d\\).", mat.A, mat.D, tr),
			}
		case 1:
			// Determinant of diagonal matrix D
			det := l1 * l2
			ansStr := fmt.Sprintf("%d", det)
			q := fmt.Sprintf("A matriz \\(A = %s\\) é diagonalizável como \\(A = PDP^{-1}\\) com \\(D\\) diagonal. Qual é o determinante de \\(D\\)?", mat.LaTeX())
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a invariância do determinante por semelhança: \\(\\det(D) = \\det(A) = \\lambda_1 \\lambda_2\\).\n"+
					"Subobjetivo 2: Calcule o determinante de \\(A\\): \\((%d)(%d) - (%d)(%d)\\).\n"+
					"Subobjetivo 3: Avalie os produtos para encontrar \\(\\det(D) = %d\\).", mat.A, mat.D, mat.B, mat.C, det),
			}
		case 2:
			// Power trace tr(A^2)
			ans := l1*l1 + l2*l2
			ansStr := fmt.Sprintf("%d", ans)
			q := fmt.Sprintf("Seja \\(A = PDP^{-1}\\) diagonalizável com matriz diagonal \\(D = \\begin{pmatrix} %d & 0 \\\\ 0 & %d \\end{pmatrix}\\). Calcule \\(\\operatorname{tr}(A^2)\\).", l1, l2)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do traço da potência: \\(\\operatorname{tr}(A^2) = \\operatorname{tr}(D^2) = \\lambda_1^2 + \\lambda_2^2\\).\n"+
					"Subobjetivo 2: Substitua os autovalores \\(\\lambda_1 = %d\\) e \\(\\lambda_2 = %d\\): \\((%d)^2 + (%d)^2\\).\n"+
					"Subobjetivo 3: Avalie os quadrados e some: %d + %d = %d.", l1, l2, l1, l2, l1*l1, l2*l2, ans),
			}
		case 3:
			// Larger eigenvalue of diagonalizable matrix
			larger := l1
			if l2 > larger {
				larger = l2
			}
			ansStr := fmt.Sprintf("%d", larger)
			q := fmt.Sprintf("A matriz \\(A = %s\\) tem autovalores inteiros distintos. Encontre seu maior autovalor.", mat.LaTeX())
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a equação característica \\(\\det(A - \\lambda I) = \\lambda^2 - \\operatorname{tr}(A)\\lambda + \\det(A) = 0\\).\n"+
					"Subobjetivo 2: Substitua \\(\\operatorname{tr}(A) = %d\\) e \\(\\det(A) = %d\\) para resolver as raízes \\(\\lambda_1 = %d\\) e \\(\\lambda_2 = %d\\).\n"+
					"Subobjetivo 3: Selecione a maior raiz: %d.", mat.Trace(), mat.Det(), l1, l2, larger),
			}
		default:
			// Shifted determinant det(A - c I)
			c := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
			ans := (l1 - c) * (l2 - c)
			ansStr := fmt.Sprintf("%d", ans)
			q := fmt.Sprintf("Uma matriz diagonalizável \\(A\\) tem autovalores \\(\\lambda_1 = %d\\) e \\(\\lambda_2 = %d\\). Calcule \\(\\det(A - %d I)\\).", l1, l2, c)
			if strings.Contains(q, ansStr) {
				continue
			}
			return generator.Problem{
				Question: q,
				Answer:   ansStr,
				Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a propriedade do deslocamento espectral: os autovalores de \\(A - cI\\) são \\(\\lambda_1 - c\\) e \\(\\lambda_2 - c\\), logo \\(\\det(A - cI) = (\\lambda_1 - c)(\\lambda_2 - c)\\).\n"+
					"Subobjetivo 2: Substitua os autovalores e o escalar de deslocamento: \\((%d - %d)(%d - %d)\\).\n"+
					"Subobjetivo 3: Multiplique os fatores deslocados para obter %d.", l1, c, l2, c, ans),
			}
		}
	}

	return generator.Problem{
		Question:    "Seja \\(A = PDP^{-1}\\) diagonalizável com matriz diagonal \\(D = \\begin{pmatrix} 2 & 0 \\\\ 0 & 5 \\end{pmatrix}\\). Calcule \\(\\operatorname{tr}(A)\\).",
		Answer:      "7",
		Explanation: "O traço de D é 2 + 5 = 7.",
	}
}

// Rank of a matrix
type rankGen struct{}

func (g *rankGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rng := rand.New(rand.NewSource(rand.Int63()))
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Full rank 2x2 matrix via RandomUnimodular2x2
		mat := mathutil.RandomUnimodular2x2(rng, 1+int(ctx.Difficulty*2))
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o posto da matriz \\(%s\\)?", mat.LaTeX()),
			Answer:   "2",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o critério de posto completo: uma matriz \\(n \\times n\\) tem posto \\(n\\) se e somente se \\(\\det(A) \\ne 0\\).\n"+
				"Subobjetivo 2: Calcule \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d \\ne 0\\).\n"+
				"Subobjetivo 3: Concluir que ambas as linhas são linearmente independentes, logo \\(\\operatorname{rank}(A) = 2\\).", mat.A, mat.D, mat.B, mat.C, mat.Det()),
		}
	case 1:
		// Rank 1 outer product 2x2 matrix
		u1 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		u2 := mathutil.ScaleInt(ctx.Difficulty, 1, 5)
		k := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		if rand.Intn(2) == 0 {
			k = -k
		}
		m := [][]int{{u1, u2}, {k * u1, k * u2}}
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o posto da matriz \\(%s\\)?", formatMatrix2(m)),
			Answer:   "1",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a definição de posto como a contagem de linhas linearmente independentes.\n"+
				"Subobjetivo 2: Observar que a linha 2 é um múltiplo escalar da linha 1 (razão %d).\n"+
				"Subobjetivo 3: Concluir que há apenas 1 linha linearmente independente, logo \\(\\operatorname{rank}(A) = 1\\).", k),
		}
	case 2:
		// Upper triangular 3x3 matrix with controlled pivots
		pivots := []int{mathutil.ScaleInt(ctx.Difficulty, 1, 4), mathutil.ScaleInt(ctx.Difficulty, 1, 4), mathutil.ScaleInt(ctx.Difficulty, 1, 4)}
		targetRank := 1 + rand.Intn(3)
		for i := targetRank; i < 3; i++ {
			pivots[i] = 0
		}
		m := [][]int{
			{pivots[0], smallInt(0, 3), smallInt(0, 3)},
			{0, pivots[1], smallInt(0, 3)},
			{0, 0, pivots[2]},
		}
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o posto da matriz triangular superior \\(%s\\)?", formatMatrix(m)),
			Answer:   fmt.Sprintf("%d", targetRank),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a propriedade do posto na forma escalonada: para uma matriz triangular superior, o posto é igual à contagem de pivôs diagonais não nulos.\n"+
				"Subobjetivo 2: Inspecionar as entradas diagonais: %d, %d e %d.\n"+
				"Subobjetivo 3: Contar os %d pivô(s) não nulo(s) para determinar \\(\\operatorname{rank}(A) = %d\\).", pivots[0], pivots[1], pivots[2], targetRank, targetRank),
		}
	case 3:
		// Rank-Nullity theorem application
		n := mathutil.ScaleInt(ctx.Difficulty, 3, 6)
		nullity := 1 + rand.Intn(n-1)
		rank := n - nullity
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(T: \\mathbb{R}^{%d} \\to \\mathbb{R}^{%d}\\) uma transformação linear com nulidade \\(\\dim(\\ker(T)) = %d\\). Qual é o posto \\(\\dim(\\operatorname{im}(T))\\)?", n, n, nullity),
			Answer:   fmt.Sprintf("%d", rank),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar o teorema do posto e da nulidade: \\(\\operatorname{rank}(T) + \\operatorname{nullity}(T) = n\\), em que \\(n\\) é a dimensão do domínio.\n"+
				"Subobjetivo 2: Substituir a dimensão do domínio \\(n = %d\\) e a nulidade = %d: \\(\\operatorname{rank}(T) + %d = %d\\).\n"+
				"Subobjetivo 3: Resolver para o posto: \\(%d - %d = %d\\).", n, nullity, nullity, n, n, nullity, rank),
		}
	default:
		// Collinear 3x3 rows
		a, b, cVal := smallInt(1, 3), smallInt(1, 3), smallInt(1, 3)
		m := [][]int{
			{a, b, cVal},
			{2 * a, 2 * b, 2 * cVal},
			{3 * a, 3 * b, 3 * cVal},
		}
		return generator.Problem{
			Question: fmt.Sprintf("Qual é o posto da matriz \\(%s\\)?", formatMatrix(m)),
			Answer:   "1",
			Explanation: fmt.Sprintf("Subobjetivo 1: Lembrar que o posto é a dimensão do subespaço gerado pelos vetores linha.\n" +
				"Subobjetivo 2: Observar que linha 2 = 2 \\times linha 1 e linha 3 = 3 \\times linha 1, ou seja, todas as linhas são múltiplos escalares da linha 1.\n" +
				"Subobjetivo 3: Concluir que o espaço linha é 1-dimensional, logo \\(\\operatorname{rank}(A) = 1\\)."),
		}
	}
}

// Cosine similarity between two vectors
type cosineSimilarityGen struct{}

func (g *cosineSimilarityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	switch mode {
	case 0:
		// Parallel vectors with positive scalar k > 0
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		k := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		uStr := fmt.Sprintf("(%d,%d)", a, b)
		vStr := fmt.Sprintf("(%d,%d)", k*a, k*b)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a similaridade do cosseno entre \\(u=%s\\) e \\(v=%s\\).", uStr, vStr),
			Answer:   "1",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula da similaridade do cosseno: \\(\\cos(\\theta) = \\frac{u \\cdot v}{\\|u\\| \\|v\\|}\\).\n"+
				"Subobjetivo 2: Notar que \\(v = %d u\\) com escalar positivo \\(k = %d\\), logo \\(u\\) e \\(v\\) apontam na mesma direção (\\(\\theta = 0\\)).\n"+
				"Subobjetivo 3: Calcular \\(\\cos(0) = 1\\).", k, k),
		}
	case 1:
		// Anti-parallel vectors with negative scalar k < 0
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		k := -mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		uStr := fmt.Sprintf("(%d,%d)", a, b)
		vStr := fmt.Sprintf("(%d,%d)", k*a, k*b)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a similaridade do cosseno entre \\(u=%s\\) e \\(v=%s\\).", uStr, vStr),
			Answer:   "-1",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula da similaridade do cosseno: \\(\\cos(\\theta) = \\frac{u \\cdot v}{\\|u\\| \\|v\\|}\\).\n"+
				"Subobjetivo 2: Notar que \\(v = %d u\\) com escalar negativo \\(k = %d\\), logo \\(u\\) e \\(v\\) apontam em direções opostas (\\(\\theta = \\pi\\)).\n"+
				"Subobjetivo 3: Calcular \\(\\cos(\\pi) = -1\\).", k, k),
		}
	case 2:
		// Orthogonal 2D vectors (a, b) and (-b, a)
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 8)
		uStr := fmt.Sprintf("(%d,%d)", a, b)
		vStr := fmt.Sprintf("(%d,%d)", -b, a)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a similaridade do cosseno entre os vetores ortogonais \\(u=%s\\) e \\(v=%s\\).", uStr, vStr),
			Answer:   "0",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula da similaridade do cosseno: \\(\\cos(\\theta) = \\frac{u \\cdot v}{\\|u\\| \\|v\\|}\\).\n"+
				"Subobjetivo 2: Calcular o produto escalar: \\(u \\cdot v = (%d)(%d) + (%d)(%d) = %d + (%d) = 0\\).\n"+
				"Subobjetivo 3: Dividir o numerador zero pelas normas não nulas para obter \\(\\cos(\\theta) = 0\\).", a, -b, b, a, -a*b, a*b),
		}
	case 3:
		// Orthogonal 3D vectors
		a := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		b := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		cVal := mathutil.ScaleInt(ctx.Difficulty, 1, 6)
		uStr := fmt.Sprintf("(%d,0,0)", a)
		vStr := fmt.Sprintf("(0,%d,%d)", b, cVal)
		return generator.Problem{
			Question: fmt.Sprintf("Calcule a similaridade do cosseno entre os vetores \\(u=%s\\) e \\(v=%s\\).", uStr, vStr),
			Answer:   "0",
			Explanation: fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula da similaridade do cosseno: \\(\\cos(\\theta) = \\frac{u \\cdot v}{\\|u\\| \\|v\\|}\\).\n"+
				"Subobjetivo 2: Calcular o produto escalar: \\((%d)(0) + (0)(%d) + (0)(%d) = 0\\).\n"+
				"Subobjetivo 3: Calcular \\(\\frac{0}{\\|u\\| \\|v\\|} = 0\\).", a, b, cVal),
		}
	default:
		// Identical standard unit vectors
		return generator.Problem{
			Question: "Calcule a similaridade do cosseno entre os vetores unitários \\(u=(1,0)\\) e \\(v=(1,0)\\).",
			Answer:   "1",
			Explanation: "Subobjetivo 1: Enunciar a fórmula da similaridade do cosseno para vetores unitários idênticos: \\(\\cos(\\theta) = \\frac{u \\cdot v}{\\|u\\| \\|v\\|}\\).\n" +
				"Subobjetivo 2: Calcular \\(u \\cdot v = (1)(1) + (0)(0) = 1\\) e \\(\\|u\\| = 1, \\|v\\| = 1\\).\n" +
				"Subobjetivo 3: Calcular \\(\\frac{1}{1 \\times 1} = 1\\).",
		}
	}
}

// Parametric form of a line
type parametricGen struct{}

// parametricEquation writes the coordinate equation with the sign of the
// direction component folded into the term. A bare "%d+%dt" produced
// "x=3+-2t" while the learner typed the equivalent "x=3-2t".
func parametricEquation(start, direction int) string {
	if direction < 0 {
		return fmt.Sprintf("%d-%dt", start, -direction)
	}
	return fmt.Sprintf("%d+%dt", start, direction)
}

func (g *parametricGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Ambas as equações, por exemplo x=3-2t, y=2+t", InputMode: "text"}
}

func (g *parametricGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var x0, y0, dx, dy int
	var q, ans, ex string
	for attempt := 0; ; attempt++ {
		x0 = smallInt(1, 4+tier*3)
		y0 = smallInt(1, 4+tier*3)
		dx = smallInt(1, 3+tier*2)
		dy = smallInt(1, 3+tier*2)
		if tier > 0 && rand.Intn(2) == 0 {
			x0 = -x0
		}
		if tier > 0 && rand.Intn(2) == 0 {
			y0 = -y0
		}
		if rand.Intn(2) == 0 {
			dx = -dx
		}
		if rand.Intn(2) == 0 {
			dy = -dy
		}
		q = fmt.Sprintf("Encontre as equações paramétricas da reta que passa por \\((%d,%d)\\) com vetor diretor \\((%d,%d)\\).", x0, y0, dx, dy)
		xEq := parametricEquation(x0, dx)
		yEq := parametricEquation(y0, dy)
		ans = fmt.Sprintf("x=%s,y=%s", xEq, yEq)
		ex = fmt.Sprintf("Subobjetivo 1: Enunciar a forma vetorial de uma reta: \\(\\mathbf{r}(t) = \\mathbf{r}_0 + t \\mathbf{v}\\).\n"+
			"Subobjetivo 2: Substituir o ponto inicial \\((%d,%d)\\) e o vetor diretor \\((%d,%d)\\): \\((x,y) = (%d,%d) + t(%d,%d)\\).\n"+
			"Subobjetivo 3: Separar em equações de coordenadas: \\(x = %s\\) e \\(y = %s\\).",
			x0, y0, dx, dy, x0, y0, dx, dy, xEq, yEq)
		break
	}
	return generator.Problem{
		Question:    q,
		Answer:      ans,
		Explanation: ex,
		Facts: map[string]string{
			"x0":     strconv.Itoa(x0),
			"y0":     strconv.Itoa(y0),
			"dx":     strconv.Itoa(dx),
			"dy":     strconv.Itoa(dy),
			"answer": ans,
		},
	}
}

type innerProductGen struct{}

func (g *innerProductGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Weighted inner product
			w1 := smallInt(2, 4+tier)
			w2 := smallInt(2, 4+tier)
			u1 := smallInt(1, 4+tier*2)
			u2 := smallInt(1, 4+tier*2)
			v1 := smallInt(1, 4+tier*2)
			v2 := smallInt(1, 4+tier*2)
			ans := w1*u1*v1 + w2*u2*v2
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Calcule o produto interno ponderado \\(\\langle u, v \\rangle = %d u_1 v_1 + %d u_2 v_2\\) para \\(u = (%d,%d)\\) e \\(v = (%d,%d)\\).", w1, w2, u1, u2, v1, v2)
			if ans == w1 || ans == w2 || ans == u1 || ans == u2 || ans == v1 || ans == v2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enunciar a definição do produto interno ponderado: \\(\\langle u, v \\rangle = %d u_1 v_1 + %d u_2 v_2\\).\n"+
				"Subobjetivo 2: Substituir as componentes: \\((%d)(%d)(%d) + (%d)(%d)(%d)\\).\n"+
				"Subobjetivo 3: Calcular os produtos e a soma: %d + %d = %d.",
				w1, w2, w1, u1, v1, w2, u2, v2, w1*u1*v1, w2*u2*v2, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"w1":     strconv.Itoa(w1),
					"w2":     strconv.Itoa(w2),
					"u1":     strconv.Itoa(u1),
					"u2":     strconv.Itoa(u2),
					"v1":     strconv.Itoa(v1),
					"v2":     strconv.Itoa(v2),
					"answer": ansStr,
				},
			}
		case 1:
			// Orthogonality parameter k
			a := smallInt(2, 5+tier*2)
			b := smallInt(2, 5+tier*2)
			m := smallInt(2, 4+tier)
			c := m * b
			k := -m * a
			ansStr := strconv.Itoa(k)
			q := fmt.Sprintf("Para qual valor inteiro de \\(k\\) os vetores \\(u = (%d,%d)\\) e \\(v = (%d,k)\\) são ortogonais sob o produto escalar padrão?", a, b, c)
			if k == a || k == -a || k == b || k == -b || k == c || k == -c || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a condição de ortogonalidade sob o produto escalar: \\(u \\cdot v = (%d)(%d) + (%d)(k) = 0\\).\n"+
				"Subobjetivo 2: Monte a equação linear: %d + %d k = 0, logo %d k = -%d.\n"+
				"Subobjetivo 3: Divida pelo coeficiente para resolver: \\(k = \\frac{-%d}{%d} = %d\\).",
				a, c, b, a*c, b, b, a*c, a*c, b, k)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"c":      strconv.Itoa(c),
					"answer": ansStr,
				},
			}
		case 2:
			// Matrix-induced inner product
			d1 := smallInt(2, 4+tier)
			d2 := smallInt(2, 4+tier)
			u1 := smallInt(1, 4+tier)
			u2 := smallInt(1, 4+tier)
			v1 := smallInt(1, 4+tier)
			v2 := smallInt(1, 4+tier)
			ans := d1*u1*v1 + d2*u2*v2
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Para a matriz diagonal \\(A = \\begin{pmatrix} %d & 0 \\\\ 0 & %d \\end{pmatrix}\\), calcule o produto interno induzido \\(\\langle u, v \\rangle_A = u^T A v\\) para \\(u = (%d,%d)\\) e \\(v = (%d,%d)\\).", d1, d2, u1, u2, v1, v2)
			if ans == d1 || ans == d2 || ans == u1 || ans == u2 || ans == v1 || ans == v2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a definição de produto interno induzido por matriz: \\(\\langle u, v \\rangle_A = u^T A v\\).\n"+
				"Subobjetivo 2: Expanda a forma quadrática para \\(A\\) diagonal: \\((%d)(%d)(%d) + (%d)(%d)(%d)\\).\n"+
				"Subobjetivo 3: Calcule os produtos e some: %d + %d = %d.",
				d1, u1, v1, d2, u2, v2, d1*u1*v1, d2*u2*v2, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"d1":     strconv.Itoa(d1),
					"d2":     strconv.Itoa(d2),
					"u1":     strconv.Itoa(u1),
					"u2":     strconv.Itoa(u2),
					"v1":     strconv.Itoa(v1),
					"v2":     strconv.Itoa(v2),
					"answer": ansStr,
				},
			}
		case 3:
			// Polynomial inner product
			m := smallInt(2, 5+tier*2)
			a := 2 * m
			b := smallInt(2, 5+tier*2)
			ans := m * b
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("No espaço vetorial dos polinômios com produto interno \\(\\langle f, g \\rangle = \\int_0^1 f(x) g(x) \\, dx\\), calcule \\(\\langle %d x, %d \\rangle\\).", a, b)
			if ans == a || ans == b || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a integral do produto interno de polinômios: \\(\\langle f, g \\rangle = \\int_0^1 (%d x)(%d) \\, dx = %d \\int_0^1 x \\, dx\\).\n"+
				"Subobjetivo 2: Calcule a primitiva nos limites unitários: \\(%d \\left[\\frac{x^2}{2}\\right]_0^1 = %d \\left(\\frac{1}{2}\\right)\\).\n"+
				"Subobjetivo 3: Calcule o produto: \\(%d \\times \\frac{1}{2} = %d\\).",
				a, b, a*b, a*b, a*b, a*b, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"answer": ansStr,
				},
			}
		default:
			// Orthogonal projection coefficient
			v1 := smallInt(2, 4+tier)
			v2 := smallInt(2, 4+tier)
			vNormSq := v1*v1 + v2*v2
			m := smallInt(2, 5+tier*2)
			u1 := m * v1
			u2 := m * v2
			dot := u1*v1 + u2*v2
			ansStr := strconv.Itoa(m)
			q := fmt.Sprintf("Encontre o coeficiente de projeção escalar \\(c = \\frac{\\langle u, v \\rangle}{\\langle v, v \\rangle}\\) de \\(u = (%d,%d)\\) sobre \\(v = (%d,%d)\\) sob o produto escalar padrão.", u1, u2, v1, v2)
			if m == u1 || m == u2 || m == v1 || m == v2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a definição do coeficiente de projeção: \\(c = \\frac{\\langle u, v \\rangle}{\\|v\\|^2}\\).\n"+
				"Subobjetivo 2: Calcule os produtos internos: \\(\\langle u, v \\rangle = (%d)(%d) + (%d)(%d) = %d\\) e \\(\\|v\\|^2 = (%d)^2 + (%d)^2 = %d\\).\n"+
				"Subobjetivo 3: Divida os produtos internos: \\(c = \\frac{%d}{%d} = %d\\).",
				u1, v1, u2, v2, dot, v1, v2, vNormSq, dot, vNormSq, m)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"u1":     strconv.Itoa(u1),
					"u2":     strconv.Itoa(u2),
					"v1":     strconv.Itoa(v1),
					"v2":     strconv.Itoa(v2),
					"answer": ansStr,
				},
			}
		}
	}
}

type luGen struct{}

func (g *luGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// det(A) = det(U)
			u11 := smallInt(2, 4+tier)
			u22 := smallInt(2, 4+tier)
			u33 := smallInt(2, 4+tier)
			ans := u11 * u22 * u33
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Uma matriz \\(n \\times n\\) \\(A\\) tem fatoração LU \\(A = LU\\) em que \\(L\\) é triangular inferior unitária e \\(U\\) tem entradas diagonais %d, %d e %d. Calcule \\(\\det(A)\\).", u11, u22, u33)
			if ans == u11 || ans == u22 || ans == u33 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a propriedade de fatoração do determinante: \\(\\det(A) = \\det(L)\\det(U)\\), com \\(\\det(L) = 1\\) para \\(L\\) triangular unitária.\n"+
				"Subobjetivo 2: Substitua as entradas diagonais da triangular superior na fórmula do produto: \\((%d)(%d)(%d)\\).\n"+
				"Subobjetivo 3: Multiplique as entradas diagonais: \\(\\det(A) = %d \\times %d \\times %d = %d\\).",
				u11, u22, u33, u11, u22, u33, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"u11":    strconv.Itoa(u11),
					"u22":    strconv.Itoa(u22),
					"u33":    strconv.Itoa(u33),
					"answer": ansStr,
				},
			}
		case 1:
			// Forward solve Ly = b
			l21 := smallInt(2, 4+tier)
			b1 := smallInt(2, 5+tier*2)
			y2 := smallInt(2, 5+tier*2)
			b2 := l21*b1 + y2
			ansStr := strconv.Itoa(y2)
			q := fmt.Sprintf("Ao resolver \\(Ax = b\\) via \\(A = LU\\), resolva \\(Ly = b\\) para \\(y_2\\) em que \\(L = \\begin{pmatrix} 1 & 0 \\\\ %d & 1 \\end{pmatrix}\\) e \\(b = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\).", l21, b1, b2)
			if y2 == l21 || y2 == b1 || y2 == b2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie as equações da substituição direta: \\(y_1 = b_1 = %d\\) e \\(%d y_1 + y_2 = b_2 = %d\\).\n"+
				"Subobjetivo 2: Substitua \\(y_1 = %d\\) na equação da segunda linha: \\((%d)(%d) + y_2 = %d\\), logo \\(%d + y_2 = %d\\).\n"+
				"Subobjetivo 3: Subtraia para resolver \\(y_2\\): \\(y_2 = %d - %d = %d\\).",
				b1, l21, b2, b1, l21, b1, b2, l21*b1, b2, b2, l21*b1, y2)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"l21":    strconv.Itoa(l21),
					"b1":     strconv.Itoa(b1),
					"b2":     strconv.Itoa(b2),
					"answer": ansStr,
				},
			}
		case 2:
			// Back substitution Ux = y
			u11 := smallInt(2, 4+tier)
			u12 := smallInt(1, 3+tier)
			u22 := smallInt(2, 4+tier)
			x2 := smallInt(2, 5+tier*2)
			y2 := u22 * x2
			x1 := smallInt(2, 5+tier*2)
			y1 := u11*x1 + u12*x2
			ansStr := strconv.Itoa(x2)
			q := fmt.Sprintf("Na etapa de substituição reversa da resolução de \\(Ax = b\\), resolva \\(Ux = y\\) para \\(x_2\\) em que \\(U = \\begin{pmatrix} %d & %d \\\\ 0 & %d \\end{pmatrix}\\) e \\(y = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\).", u11, u12, u22, y1, y2)
			if x2 == u11 || x2 == u12 || x2 == u22 || x2 == y1 || x2 == y2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a equação da segunda linha no sistema triangular superior: \\(%d x_2 = y_2 = %d\\).\n"+
				"Subobjetivo 2: Monte a divisão pelo pivô: \\(x_2 = \\frac{%d}{%d}\\).\n"+
				"Subobjetivo 3: Calcule o quociente para obter \\(x_2 = %d\\).",
				u22, y2, y2, u22, x2)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"u11":    strconv.Itoa(u11),
					"u12":    strconv.Itoa(u12),
					"u22":    strconv.Itoa(u22),
					"y1":     strconv.Itoa(y1),
					"y2":     strconv.Itoa(y2),
					"answer": ansStr,
				},
			}
		case 3:
			// Multiplier l_{21} in Gaussian elimination
			a11 := smallInt(2, 4+tier)
			m := smallInt(2, 4+tier)
			a21 := m * a11
			a12 := smallInt(2, 5+tier)
			a22 := smallInt(2, 6+tier*2)
			ansStr := strconv.Itoa(m)
			q := fmt.Sprintf("Ao calcular a fatoração LU \\(A = LU\\) de \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\) sem pivoteamento, qual é a entrada \\(l_{21}\\) do fator triangular inferior unitário \\(L\\)?", a11, a12, a21, a22)
			if m == a11 || m == a12 || m == a21 || m == a22 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula do multiplicador de linha da eliminação: \\(l_{21} = \\frac{a_{21}}{a_{11}}\\).\n"+
				"Subobjetivo 2: Substitua as entradas da primeira coluna \\(a_{21} = %d\\) e o pivô \\(a_{11} = %d\\): \\(\\frac{%d}{%d}\\).\n"+
				"Subobjetivo 3: Calcule o quociente para encontrar \\(l_{21} = %d\\).",
				a21, a11, a21, a11, m)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a11":    strconv.Itoa(a11),
					"a12":    strconv.Itoa(a12),
					"a21":    strconv.Itoa(a21),
					"a22":    strconv.Itoa(a22),
					"answer": ansStr,
				},
			}
		default:
			// Diagonal entry u_{22} in U
			l21 := smallInt(2, 4+tier)
			u11 := smallInt(2, 4+tier)
			u12 := smallInt(2, 4+tier)
			u22 := smallInt(2, 5+tier*2)
			a11 := u11
			a12 := u12
			a21 := l21 * u11
			a22 := l21*u12 + u22
			ansStr := strconv.Itoa(u22)
			q := fmt.Sprintf("Ao calcular a fatoração LU \\(A = LU\\) de \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\) em que \\(L = \\begin{pmatrix} 1 & 0 \\\\ %d & 1 \\end{pmatrix}\\), qual é a entrada diagonal \\(u_{22}\\)?", a11, a12, a21, a22, l21)
			if u22 == a11 || u22 == a12 || u22 == a21 || u22 == a22 || u22 == l21 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a identidade do produto de matrizes para a entrada \\((2,2)\\): \\(a_{22} = l_{21} u_{12} + u_{22}\\).\n"+
				"Subobjetivo 2: Substitua os valores conhecidos da matriz: \\(%d = (%d)(%d) + u_{22} = %d + u_{22}\\).\n"+
				"Subobjetivo 3: Subtraia para resolver \\(u_{22}\\): \\(u_{22} = %d - %d = %d\\).",
				a22, l21, u12, l21*u12, a22, l21*u12, u22)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a11":    strconv.Itoa(a11),
					"a12":    strconv.Itoa(a12),
					"a21":    strconv.Itoa(a21),
					"a22":    strconv.Itoa(a22),
					"l21":    strconv.Itoa(l21),
					"answer": ansStr,
				},
			}
		}
	}
}

type qrGen struct{}

func (g *qrGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		m := smallInt(2, 4+tier*2)
		n := smallInt(1, m-1)
		k := smallInt(1, 2+tier)
		a := k * (m*m - n*n)
		b := k * (2 * m * n)
		r := k * (m*m + n*n)
		if rand.Intn(2) == 0 {
			a, b = b, a
		}
		u := smallInt(2, 4+tier)
		v := smallInt(2, 4+tier)
		c := u*a - v*b
		d := u*b + v*a

		mode := rand.Intn(5)
		switch mode {
		case 0:
			ansStr := strconv.Itoa(r)
			q := fmt.Sprintf("A primeira coluna da matriz real \\(A\\) é \\(a_1 = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\). Na decomposição QR \\(A = QR\\), encontre a entrada diagonal \\(r_{11} = \\|a_1\\|\\).", a, b)
			if r == a || r == -a || r == b || r == -b || strings.Contains(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Subobjetivo 1: Enuncie a propriedade da norma da primeira coluna na fatoração QR: \\(r_{11} = \\|a_1\\| = \\sqrt{a_{11}^2 + a_{21}^2}\\).\n"+
				"Subobjetivo 2: Substitua as entradas da coluna: \\(\\sqrt{(%d)^2 + (%d)^2} = \\sqrt{%d + %d}\\).\n"+
				"Subobjetivo 3: Calcule a raiz quadrada para obter a entrada diagonal: \\(\\sqrt{%d} = %d\\).",
				a, b, a*a, b*b, a*a+b*b, r)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"answer": ansStr,
				},
			}
		case 1:
			r12 := u * r
			ansStr := strconv.Itoa(r12)
			q := fmt.Sprintf("Considere a matriz \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\) com colunas \\(a_1\\) e \\(a_2\\). Na fatoração QR \\(A = QR\\), calcule a entrada superior \\(r_{12} = q_1^T a_2\\).", a, c, b, d)
			if r12 == a || r12 == -a || r12 == b || r12 == -b || r12 == c || r12 == -c || r12 == d || r12 == -d || strings.Contains(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a fórmula da projeção de Gram-Schmidt para \\(r_{12}\\): \\(r_{12} = q_1 \\cdot a_2 = \\frac{1}{r_{11}} (a_1 \\cdot a_2)\\).\n"+
				"Meta 2: Calcule o produto interno com a norma da primeira coluna \\(r_{11} = %d\\): \\(\\frac{1}{%d} ((%d)(%d) + (%d)(%d)) = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule o quociente para obter \\(r_{12} = %d\\).",
				r, r, a, c, b, d, a*c+b*d, r, r12)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"c":      strconv.Itoa(c),
					"d":      strconv.Itoa(d),
					"answer": ansStr,
				},
			}
		case 2:
			r22 := v * r
			ansStr := strconv.Itoa(r22)
			q := fmt.Sprintf("Considere a matriz \\(A = \\begin{pmatrix} %d & %d \\\\ %d & %d \\end{pmatrix}\\). Na decomposição QR \\(A = QR\\) com entradas diagonais positivas, encontre \\(r_{22}\\).", a, c, b, d)
			if r22 == a || r22 == -a || r22 == b || r22 == -b || r22 == c || r22 == -c || r22 == d || r22 == -d || strings.Contains(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a definição da segunda entrada diagonal: \\(r_{22} = \\|a_2 - r_{12} q_1\\|\\).\n"+
				"Meta 2: Calcule a componente ortogonal \\(v_2 = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\) e tome seu comprimento euclidiano: \\(\\sqrt{(%d)^2 + (%d)^2}\\).\n"+
				"Meta 3: Calcule a norma para obter \\(r_{22} = %d\\).",
				-v*b, v*a, -v*b, v*a, r22)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"c":      strconv.Itoa(c),
					"d":      strconv.Itoa(d),
					"answer": ansStr,
				},
			}
		case 3:
			d1 := smallInt(2, 4+tier)
			d2 := smallInt(2, 4+tier)
			d3 := smallInt(2, 4+tier)
			detR := d1 * d2 * d3
			ansStr := strconv.Itoa(detR)
			q := fmt.Sprintf("Uma matriz \\(3 \\times 3\\) \\(A\\) tem decomposição QR \\(A = QR\\), em que \\(Q\\) é uma matriz ortogonal com \\(\\det(Q) = 1\\) e \\(R\\) tem entradas diagonais %d, %d e %d. Encontre \\(\\det(A)\\).", d1, d2, d3)
			if detR == d1 || detR == d2 || detR == d3 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a fórmula do produto dos determinantes: \\(\\det(A) = \\det(Q) \\det(R)\\).\n"+
				"Meta 2: Calcule o determinante triangular \\(\\det(R) = (%d)(%d)(%d)\\) e substitua \\(\\det(Q) = 1\\).\n"+
				"Meta 3: Multiplique os fatores: \\(\\det(A) = 1 \\times (%d \\times %d \\times %d) = %d\\).",
				d1, d2, d3, d1, d2, d3, detR)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"d1":     strconv.Itoa(d1),
					"d2":     strconv.Itoa(d2),
					"d3":     strconv.Itoa(d3),
					"answer": ansStr,
				},
			}
		default:
			r11 := smallInt(2, 4+tier)
			r12 := smallInt(2, 4+tier)
			r22 := smallInt(2, 4+tier)
			x2 := smallInt(2, 5+tier*2)
			x1 := smallInt(2, 5+tier*2)
			c2 := r22 * x2
			c1 := r11*x1 + r12*x2
			ansStr := strconv.Itoa(x1)
			q := fmt.Sprintf("Para resolver o problema de mínimos quadrados \\(Ax = b\\) via decomposição QR \\(Rx = Q^T b\\), seja \\(R = \\begin{pmatrix} %d & %d \\\\ 0 & %d \\end{pmatrix}\\) e \\(Q^T b = \\begin{pmatrix} %d \\\\ %d \\end{pmatrix}\\). Encontre \\(x_1\\).", r11, r12, r22, c1, c2)
			if x1 == r11 || x1 == r12 || x1 == r22 || x1 == c1 || x1 == c2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie as equações da substituição regressiva: \\(%d x_2 = %d\\) e \\(%d x_1 + %d x_2 = %d\\).\n"+
				"Meta 2: Resolva a segunda linha para \\(x_2 = \\frac{%d}{%d} = %d\\) e substitua na linha 1: \\(%d x_1 + (%d)(%d) = %d\\).\n"+
				"Meta 3: Isole e resolva para \\(x_1\\): \\(%d x_1 = %d - %d = %d\\), logo \\(x_1 = \\frac{%d}{%d} = %d\\).",
				r22, c2, r11, r12, c1, c2, r22, x2, r11, r12, x2, c1, r11, c1, r12*x2, c1-r12*x2, c1-r12*x2, r11, x1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"r11":    strconv.Itoa(r11),
					"r12":    strconv.Itoa(r12),
					"r22":    strconv.Itoa(r22),
					"c1":     strconv.Itoa(c1),
					"c2":     strconv.Itoa(c2),
					"answer": ansStr,
				},
			}
		}
	}
}

type svdGen struct{}

func (g *svdGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Largest singular value sigma_1 of symmetric matrix A = [[a, b], [b, a]]
			// with a > b > 0. Gramian eigenvalues are (a+b)^2 and (a-b)^2, so sigma_1 = a+b.
			b := smallInt(1, 4+tier)
			a := b + smallInt(1, 4+tier)
			sig1 := a + b
			ansStr := strconv.Itoa(sig1)
			matStr := formatMatrix2([][]int{{a, b}, {b, a}})
			q := fmt.Sprintf("Encontre o maior valor singular \\(\\sigma_1\\) da matriz \\(A = %s\\).", matStr)
			if containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Forme a matriz de Gram \\(A^T A = %s\\).\n"+
				"Meta 2: Calcule seus autovalores \\(\\lambda_1 = (%d + %d)^2 = %d\\) e \\(\\lambda_2 = (%d - %d)^2 = %d\\).\n"+
				"Meta 3: Calcule a raiz quadrada principal \\(\\sigma_1 = \\sqrt{%d} = %d\\).",
				formatMatrix2([][]int{{a*a + b*b, 2 * a * b}, {2 * a * b, a*a + b*b}}),
				a, b, sig1*sig1, a, b, (a-b)*(a-b),
				sig1*sig1, sig1)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"answer": ansStr,
				},
			}
		case 1:
			// Spectral norm ||A||_2 of matrix A = [[a, b], [b, a]]
			b := smallInt(1, 3+tier)
			a := b + smallInt(1, 4+tier)
			ans := a + b
			ansStr := strconv.Itoa(ans)
			matStr := formatMatrix2([][]int{{a, b}, {b, a}})
			q := fmt.Sprintf("Encontre a norma espectral \\(\\|A\\|_2\\) da matriz \\(A = %s\\).", matStr)
			if containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Lembre-se de que a norma 2 de matriz é igual ao seu maior valor singular: \\(\\|A\\|_2 = \\sigma_{\\max}(A)\\).\n"+
				"Meta 2: Para \\(A = %s\\) simétrica, os autovalores de \\(A^T A\\) são \\((%d + %d)^2 = %d\\) e \\((%d - %d)^2 = %d\\).\n"+
				"Meta 3: Tome a raiz quadrada principal do maior autovalor: \\(\\|A\\|_2 = %d\\).",
				matStr, a, b, ans*ans, a, b, (a-b)*(a-b), ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"answer": ansStr,
				},
			}
		case 2:
			// Squared Frobenius norm ||A||_F^2 = a^2 + b^2 + c^2 + d^2
			a := smallInt(1, 3+tier)
			b := smallInt(1, 3+tier)
			c := smallInt(1, 3+tier)
			d := smallInt(1, 3+tier)
			frobSq := a*a + b*b + c*c + d*d
			ansStr := strconv.Itoa(frobSq)
			matStr := formatMatrix2([][]int{{a, b}, {c, d}})
			q := fmt.Sprintf("Calcule a norma de Frobenius ao quadrado \\(\\|A\\|_F^2\\) da matriz \\(A = %s\\).", matStr)
			if containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a fórmula entrada a entrada da norma de Frobenius: \\(\\|A\\|_F^2 = \\sum_{i,j} a_{ij}^2\\).\n"+
				"Meta 2: Some os quadrados de todas as entradas da matriz: \\((%d)^2 + (%d)^2 + (%d)^2 + (%d)^2 = %d + %d + %d + %d\\).\n"+
				"Meta 3: Calcule a soma para encontrar \\(\\|A\\|_F^2 = %d\\).",
				a, b, c, d, a*a, b*b, c*c, d*d, frobSq)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(a),
					"b":      strconv.Itoa(b),
					"c":      strconv.Itoa(c),
					"d":      strconv.Itoa(d),
					"answer": ansStr,
				},
			}
		case 3:
			// Condition number kappa_2(A) = sigma_max / sigma_min for A = [[a, b], [b, a]]
			// We select integer pairs (a, b) such that (a+b)/(a-b) = k exactly.
			type condPair struct{ a, b, k int }
			pairs := []condPair{
				{3, 1, 2},
				{6, 2, 2},
				{2, 1, 3},
				{4, 2, 3},
				{5, 3, 4},
				{3, 2, 5},
				{6, 4, 5},
			}
			p := pairs[rand.Intn(len(pairs))]
			ansStr := strconv.Itoa(p.k)
			matStr := formatMatrix2([][]int{{p.a, p.b}, {p.b, p.a}})
			q := fmt.Sprintf("Encontre o número de condição 2 \\(\\kappa_2(A) = \\frac{\\sigma_{\\max}}{\\sigma_{\\min}}\\) da matriz \\(A = %s\\).", matStr)
			if containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			sigMax := p.a + p.b
			sigMin := p.a - p.b
			ex := fmt.Sprintf("Meta 1: Encontre os valores singulares de \\(A\\): \\(\\sigma_{\\max} = %d + %d = %d\\) e \\(\\sigma_{\\min} = %d - %d = %d\\).\n"+
				"Meta 2: Substitua na fórmula do número de condição: \\(\\kappa_2(A) = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule o quociente para encontrar \\(\\kappa_2(A) = %d\\).",
				p.a, p.b, sigMax, p.a, p.b, sigMin, sigMax, sigMin, p.k)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"a":      strconv.Itoa(p.a),
					"b":      strconv.Itoa(p.b),
					"answer": ansStr,
				},
			}
		default:
			// Rank / non-zero singular values of A
			isFullRank := rand.Intn(2) == 1
			var a, b, c, d, rank int
			if isFullRank {
				a = smallInt(1, 4)
				b = smallInt(1, 4)
				c = smallInt(1, 4)
				d = smallInt(1, 4)
				if a*d-b*c == 0 {
					d += 2
				}
				rank = 2
			} else {
				a = smallInt(1, 3)
				b = smallInt(1, 3)
				m := smallInt(2, 3)
				c = m * a
				d = m * b
				rank = 1
			}
			ansStr := strconv.Itoa(rank)
			matStr := formatMatrix2([][]int{{a, b}, {c, d}})
			q := fmt.Sprintf("Quantos valores singulares não nulos tem a matriz \\(A = %s\\)?", matStr)
			if containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie o teorema do posto da SVD: o número de valores singulares não nulos é igual ao posto da matriz \\(\\operatorname{rank}(A)\\).\n"+
				"Meta 2: Determine o determinante da matriz: \\(\\det(A) = (%d)(%d) - (%d)(%d) = %d\\).\n"+
				"Meta 3: Conclua que \\(\\operatorname{rank}(A) = %d\\), logo há %d valores singulares não nulos.",
				a, d, b, c, a*d-b*c, rank, rank)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"answer": ansStr,
				},
			}
		}
	}
}

type jordanGen struct{}

func (g *jordanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	rng := rand.New(rand.NewSource(rand.Int63()))

	for attempt := 0; ; attempt++ {
		if ctx.Difficulty >= 0.3 {
			lambda := smallInt(2, 4+tier)
			mu := lambda + 1 + rand.Intn(3)
			singleBlock := (rand.Intn(2) == 0)
			mat3, _, ok := mathutil.JordanMatrix3x3(rng, lambda, mu, singleBlock, 2)
			if ok {
				mode := rand.Intn(3)
				switch mode {
				case 0:
					// Determinant of non-triangular matrix with Jordan canonical form
					det := lambda * lambda * mu
					if singleBlock {
						det = lambda * lambda * lambda
					}
					ansStr := strconv.Itoa(det)
					q := fmt.Sprintf("Calcule o determinante \\(\\det(A)\\) da matriz \\(A = %s\\).", mat3.LaTeX())
					if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
						if retryable(attempt) {
							continue
						}
					}
					ex := fmt.Sprintf("Meta 1: Enuncie que o determinante é invariante por semelhança: \\(\\det(A) = \\det(J)\\), o produto dos autovalores da diagonal.\n"+
						"Meta 2: Multiplique as entradas diagonais da forma canônica de Jordan: \\((%d)(%d)(%d)\\).\n"+
						"Meta 3: Calcule o produto para encontrar \\(\\det(A) = %d\\).",
						lambda, lambda, mu, det)
					return generator.Problem{
						Question:    q,
						Answer:      ansStr,
						Explanation: ex,
						Facts: map[string]string{
							"answer": ansStr,
						},
					}
				case 1:
					// Power trace tr(A^2)
					trSq := 2*lambda*lambda + mu*mu
					if singleBlock {
						trSq = 3 * lambda * lambda
					}
					ansStr := strconv.Itoa(trSq)
					q := fmt.Sprintf("Para a matriz \\(A = %s\\) com autovalores da forma canônica de Jordan \\(\\lambda_1 = %d, \\lambda_2 = %d\\) e \\(\\lambda_3 = %d\\), calcule \\(\\operatorname{tr}(A^2)\\).", mat3.LaTeX(), lambda, lambda, mu)
					if singleBlock {
						q = fmt.Sprintf("Para a matriz \\(A = %s\\) com autovalor \\(\\lambda = %d\\) de multiplicidade algébrica 3, calcule \\(\\operatorname{tr}(A^2)\\).", mat3.LaTeX(), lambda)
					}
					if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
						if retryable(attempt) {
							continue
						}
					}
					ex := fmt.Sprintf("Meta 1: Enuncie que o traço de \\(A^2\\) é igual à soma dos quadrados de seus autovalores: \\(\\operatorname{tr}(A^2) = \\sum \\lambda_i^2\\).\n"+
						"Meta 2: Substitua os autovalores na soma dos quadrados.\n"+
						"Meta 3: Calcule a soma para encontrar \\(\\operatorname{tr}(A^2) = %d\\).", trSq)
					return generator.Problem{
						Question:    q,
						Answer:      ansStr,
						Explanation: ex,
						Facts: map[string]string{
							"answer": ansStr,
						},
					}
				default:
					// Trace of A
					tr := mat3.Trace()
					ansStr := strconv.Itoa(tr)
					q := fmt.Sprintf("Calcule o traço \\(\\operatorname{tr}(A)\\) da matriz \\(A = %s\\).", mat3.LaTeX())
					if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
						if retryable(attempt) {
							continue
						}
					}
					ex := fmt.Sprintf("Meta 1: Enuncie a propriedade do traço: \\(\\operatorname{tr}(A)\\) é a soma das entradas da diagonal principal.\n"+
						"Meta 2: Some as entradas da diagonal: %d + %d + %d.\n"+
						"Meta 3: Calcule a soma para encontrar \\(\\operatorname{tr}(A) = %d\\).",
						mat3.Entry[0][0], mat3.Entry[1][1], mat3.Entry[2][2], tr)
					return generator.Problem{
						Question:    q,
						Answer:      ansStr,
						Explanation: ex,
						Facts: map[string]string{
							"answer": ansStr,
						},
					}
				}
			}
		}

		mode := rand.Intn(3)
		switch mode {
		case 0:
			// Trace of Jordan matrix
			l1 := smallInt(2, 4+tier)
			l2 := smallInt(3, 5+tier)
			l3 := smallInt(4, 6+tier)
			tr := l1 + l2 + l3
			ansStr := strconv.Itoa(tr)
			mat := [][]int{
				{l1, 1, 0},
				{0, l2, 1},
				{0, 0, l3},
			}
			matStr := formatMatrix3(mat)
			q := fmt.Sprintf("Calcule o traço \\(\\operatorname{tr}(J)\\) da matriz triangular superior na forma de Jordan \\(J = %s\\).", matStr)
			if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a propriedade do traço: \\(\\operatorname{tr}(J)\\) é a soma de todas as entradas da diagonal.\n"+
				"Meta 2: Some as entradas da diagonal: %d + %d + %d.\n"+
				"Meta 3: Calcule a soma para encontrar \\(\\operatorname{tr}(J) = %d\\).",
				l1, l2, l3, tr)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"l1":     strconv.Itoa(l1),
					"l2":     strconv.Itoa(l2),
					"l3":     strconv.Itoa(l3),
					"answer": ansStr,
				},
			}
		case 1:
			// Determinant of Jordan matrix
			l1 := smallInt(2, 3+tier)
			l2 := smallInt(2, 3+tier)
			l3 := smallInt(3, 4+tier)
			detA := l1 * l2 * l3
			ansStr := strconv.Itoa(detA)
			mat := [][]int{
				{l1, 1, 0},
				{0, l2, 0},
				{0, 0, l3},
			}
			matStr := formatMatrix3(mat)
			q := fmt.Sprintf("Encontre o determinante \\(\\det(J)\\) da matriz triangular superior na forma canônica de Jordan \\(J = %s\\).", matStr)
			if strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a propriedade do determinante triangular: \\(\\det(J)\\) é o produto de todas as entradas da diagonal.\n"+
				"Meta 2: Multiplique as entradas da diagonal: (%d)(%d)(%d).\n"+
				"Meta 3: Calcule o produto para encontrar \\(\\det(J) = %d\\).",
				l1, l2, l3, detA)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"l1":     strconv.Itoa(l1),
					"l2":     strconv.Itoa(l2),
					"l3":     strconv.Itoa(l3),
					"answer": ansStr,
				},
			}
		default:
			// Defect in Jordan chain basis
			alg := smallInt(4, 6+tier*2)
			geom := smallInt(1, 2)
			defect := alg - geom
			eig := smallInt(2, 5+tier)
			ansStr := strconv.Itoa(defect)
			q := fmt.Sprintf("Um autoespaço para o autovalor \\(\\lambda = %d\\) tem multiplicidade algébrica %d e multiplicidade geométrica %d. Quantos autovetores generalizados que não são autovetores comuns são necessários para completar uma base de cadeia de Jordan para esse autoespaço?", eig, alg, geom)
			if defect == eig || defect == alg || defect == geom || strings.Contains(q, ansStr) || strings.Contains(q, strings.TrimPrefix(ansStr, "-")) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a fórmula do defeito para autovetores generalizados: \\(\\text{defeito} = \\text{multiplicidade algébrica} - \\text{multiplicidade geométrica}\\).\n"+
				"Meta 2: Substitua as multiplicidades: %d - %d.\n"+
				"Meta 3: Calcule a diferença para encontrar %d autovetor(es) generalizado(s) não comum(ns) necessário(s).",
				alg, geom, defect)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"eig":    strconv.Itoa(eig),
					"alg":    strconv.Itoa(alg),
					"geom":   strconv.Itoa(geom),
					"answer": ansStr,
				},
			}
		}
	}
}

// ----- subspace -----

type subspaceGen struct{}

func (g *subspaceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	for attempt := 0; ; attempt++ {
		mode := rand.Intn(5)
		switch mode {
		case 0:
			// Grassmann's dimension formula: dim(U + W) = dim(U) + dim(W) - dim(U cap W)
			d12 := smallInt(1, 3+tier)
			d1 := d12 + smallInt(1, 3+tier*2)
			d2 := d12 + smallInt(1, 3+tier*2)
			ans := d1 + d2 - d12
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Dois subespaços \\(U\\) e \\(W\\) de um espaço vetorial satisfazem \\(\\dim(U) = %d\\), \\(\\dim(W) = %d\\) e \\(\\dim(U \\cap W) = %d\\). Qual é \\(\\dim(U + W)\\)?", d1, d2, d12)
			if ans == d1 || ans == d2 || ans == d12 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie a fórmula da dimensão de Grassmann: \\(\\dim(U + W) = \\dim(U) + \\dim(W) - \\dim(U \\cap W)\\).\n"+
				"Meta 2: Substitua as dimensões: \\((%d) + (%d) - (%d)\\).\n"+
				"Meta 3: Calcule a aritmética: %d + %d - %d = %d.",
				d1, d2, d12, d1, d2, d12, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"dimU":   strconv.Itoa(d1),
					"dimW":   strconv.Itoa(d2),
					"dimCap": strconv.Itoa(d12),
					"answer": ansStr,
				},
			}
		case 1:
			// Direct sum: dim(U \oplus W) = dim(U) + dim(W)
			d1 := smallInt(2, 5+tier*2)
			d2 := smallInt(2, 5+tier*2)
			ans := d1 + d2
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Se \\(V = U \\oplus W\\) é a soma direta dos subespaços \\(U\\) e \\(W\\) com \\(\\dim(U) = %d\\) e \\(\\dim(W) = %d\\), qual é \\(\\dim(V)\\)?", d1, d2)
			if ans == d1 || ans == d2 || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie o teorema da dimensão da soma direta: \\(\\dim(U \\oplus W) = \\dim(U) + \\dim(W)\\).\n"+
				"Meta 2: Substitua as dimensões dos subespaços: \\((%d) + (%d)\\).\n"+
				"Meta 3: Some as dimensões para encontrar \\(\\dim(V) = %d\\).",
				d1, d2, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"dimU":   strconv.Itoa(d1),
					"dimW":   strconv.Itoa(d2),
					"answer": ansStr,
				},
			}
		case 2:
			// Orthogonal complement dimension: dim(W^\perp) = n - dim(W)
			n := smallInt(4, 7+tier*3)
			dimW := smallInt(1, n-2)
			ans := n - dimW
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Em \\(\\mathbb{R}^{%d}\\), seja \\(W\\) um subespaço de dimensão %d. Qual é a dimensão do complemento ortogonal \\(W^\\perp\\)?", n, dimW)
			if ans == n || ans == dimW || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie o teorema da dimensão do complemento ortogonal: \\(\\dim(W) + \\dim(W^\\perp) = n\\).\n"+
				"Meta 2: Substitua a dimensão do espaço ambiente \\(n = %d\\) e a dimensão do subespaço \\(\\dim(W) = %d\\): \\((%d) - (%d)\\).\n"+
				"Meta 3: Subtraia para calcular \\(\\dim(W^\\perp) = %d\\).",
				n, dimW, n, dimW, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"dimW":   strconv.Itoa(dimW),
					"answer": ansStr,
				},
			}
		case 3:
			// Hyperplane defined by a single linear constraint
			n := smallInt(4, 8+tier*3)
			ans := n - 1
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do subespaço em \\(\\mathbb{R}^{%d}\\) definido pela única equação \\(x_1 + x_2 + \\dots + x_{%d} = 0\\)?", n, n)
			if ans == n || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie o teorema da codimensão do hiperplano: uma única equação linear homogênea não trivial define um subespaço de codimensão 1.\n"+
				"Meta 2: Subtraia 1 restrição da dimensão do espaço ambiente \\(n = %d\\): %d - 1.\n"+
				"Subobjetivo 3: Calcule a dimensão: %d.",
				n, n, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"answer": ansStr,
				},
			}
		default:
			// k independent linear equations
			n := smallInt(5, 8+tier*2)
			k := smallInt(2, n-2)
			ans := n - k
			ansStr := strconv.Itoa(ans)
			q := fmt.Sprintf("Qual é a dimensão do subespaço em \\(\\mathbb{R}^{%d}\\) definido por %d equações lineares homogêneas linearmente independentes?", n, k)
			if ans == n || ans == k || containsWord(q, ansStr) {
				if retryable(attempt) {
					continue
				}
			}
			ex := fmt.Sprintf("Meta 1: Enuncie o teorema da codimensão das restrições: \\(k\\) restrições linearmente independentes reduzem a dimensão em \\(k\\): \\(\\dim = n - k\\).\n"+
				"Meta 2: Substitua a dimensão do espaço ambiente \\(n = %d\\) e o número de restrições \\(k = %d\\): %d - %d.\n"+
				"Meta 3: Subtraia para calcular a dimensão: %d.",
				n, k, n, k, ans)
			return generator.Problem{
				Question:    q,
				Answer:      ansStr,
				Explanation: ex,
				Facts: map[string]string{
					"n":      strconv.Itoa(n),
					"k":      strconv.Itoa(k),
					"answer": ansStr,
				},
			}
		}
	}
}
