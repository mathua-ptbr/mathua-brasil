package abstract

// The 2026-10-18 abstract-algebra batch: thirteen concepts that take the domain
// from 32 to the target of 45.
//
// The batch fills the gaps between the group, ring, field and module concepts
// already in the corpus: the center of a group, automorphisms, simplicity and
// composition series, p-groups, zero divisors and integral domains, prime and
// maximal ideals, Euclidean domains, the characteristic of a field, algebraic
// elements, submodules and module homomorphisms. Every concept has at least one
// prerequisite already in the corpus, and several form short chains rather than
// standing alone (center -> p-group, zero divisor -> integral domain -> prime
// ideal, field extension -> algebraic element, module -> submodule/module
// homomorphism).
//
// The theoretical concepts are multiple choice with three or more options built
// by generator.MultipleChoice, so every distractor is a real option the choice
// grader has to reject. The two computed concepts, p-group and characteristic,
// are numeric and publish the facts their answer follows from, so a test can
// recompute the answer instead of comparing a string with itself.
//
// Two conventions are stated wherever they matter. Prime and maximal ideals are
// taught for a commutative ring with identity, because that is the setting in
// which "R/P is an integral domain" and "R/M is a field" hold. The
// characteristic is kept distinct from the field order: F_{p^n} has
// characteristic p, not p^n, and that distinction is a question in its own right.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("abstract.group.center", &groupCenterGen{})
	reg.Register("abstract.group.simple", &simpleGroupGen{})
	reg.Register("abstract.group.p_group", &pGroupGen{})
	reg.Register("abstract.group.composition_series", &compositionSeriesGen{})
	reg.Register("abstract.rings.zero_divisor", &zeroDivisorGen{})
	reg.Register("abstract.rings.integral_domain", &integralDomainGen{})
	reg.Register("abstract.rings.prime_ideal", &primeIdealGen{})
	reg.Register("abstract.field.characteristic", &characteristicGen{})
	reg.Register("abstract.field.algebraic", &algebraicElementGen{})
	reg.Register("abstract.structures.submodule", &submoduleGen{})
	reg.Register("abstract.structures.module_hom", &moduleHomGen{})
}

// ---------------------------------------------------------------------------
// 1. Center of a group
// ---------------------------------------------------------------------------

type groupCenterGen struct{}

func (g *groupCenterGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type centerCase struct {
		group  string
		order  int
		reason string
	}
	var c centerCase
	switch rand.Intn(7) {
	case 0:
		c = centerCase{"S_3", 1, "Apenas a identidade comuta com toda permutação, então o centro de S_3 é trivial."}
	case 1:
		n := 3 + rand.Intn(8)
		if n%2 == 0 {
			c = centerCase{fmt.Sprintf("D_%d", n), 2, fmt.Sprintf("A meia-volta r^(%d/2) comuta com toda rotação e toda reflexão, e nenhum outro elemento diferente da identidade o faz.", n)}
		} else {
			c = centerCase{fmt.Sprintf("D_%d", n), 1, fmt.Sprintf("Para n ímpar, o grupo diedral D_%d tem centro trivial.", n)}
		}
	case 2:
		n := 2 + rand.Intn(11)
		c = centerCase{fmt.Sprintf("Z_%d", n), n, fmt.Sprintf("Z_%d é cíclico, logo abeliano, então todo elemento é central e o centro é o grupo inteiro.", n)}
	case 3:
		n := 3 + rand.Intn(4)
		c = centerCase{fmt.Sprintf("S_%d", n), 1, fmt.Sprintf("Para n >= 3, o centro de S_%d é trivial.", n)}
	case 4:
		p := []int{2, 3, 5}[rand.Intn(3)]
		c = centerCase{fmt.Sprintf("GL(2,%d)", p), p - 1, fmt.Sprintf("O centro de GL(2,%d) é o conjunto das matrizes escalares não nulas lambda I, então tem ordem %d.", p, p-1)}
	case 5:
		c = centerCase{"Q_8", 2, "Apenas 1 e -1 comutam com todo elemento do grupo dos quatérnios, então o centro tem ordem 2."}
	default:
		c = centerCase{"V_4", 4, "V_4 é abeliano, então todo elemento é central e o centro é o grupo inteiro."}
	}
	answer := strconv.Itoa(c.order)
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é a ordem do centro Z(%s)? (digite um número)", c.group),
		Answer:      answer,
		Explanation: c.reason,
		Facts:       map[string]string{"group": c.group, "order": answer},
	}
}

// ---------------------------------------------------------------------------
// 2. Group automorphisms
// ---------------------------------------------------------------------------

type automorphismGen struct{}

func (g *automorphismGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question    string
		correct     string
		distractors []string
		reason      string
	}
	claims := []claim{
		{
			question:    "Quantos automorfismos tem o grupo cíclico Z_5? (digite um número)",
			correct:     "4",
			distractors: []string{"5", "1", "2"},
			reason:      "Aut(Z_n) tem ordem phi(n), e phi(5) = 4.",
		},
		{
			question:    "Quantos automorfismos tem o grupo cíclico Z_6? (digite um número)",
			correct:     "2",
			distractors: []string{"6", "1", "4"},
			reason:      "Aut(Z_n) tem ordem phi(n), e phi(6) = 2.",
		},
		{
			question:    "Quantos automorfismos tem o grupo cíclico Z_2? (digite um número)",
			correct:     "1",
			distractors: []string{"2", "0", "4"},
			reason:      "O único automorfismo de Z_2 fixa a identidade e o elemento diferente da identidade, então Aut(Z_2) é trivial.",
		},
		{
			question:    "A qual grupo Aut(Z_3) é isomorfo?",
			correct:     "Z_2",
			distractors: []string{"Z_3", "o grupo trivial", "S_3"},
			reason:      "Aut(Z_n) é isomorfo ao grupo das unidades (Z/nZ)^x, que tem ordem phi(3) = 2.",
		},
		{
			question:    "Para um grupo G, os automorfismos internos formam um subgrupo isomorfo a qual grupo?",
			correct:     "G/Z(G)",
			distractors: []string{"o grupo inteiro G", "Aut(G)", "Z(G)"},
			reason:      "A conjugação por g e por h coincidem exatamente quando gh^-1 é central, então o núcleo de G -> Aut(G) é Z(G) e a imagem é G/Z(G).",
		},
		{
			question:    "Qual afirmação sobre os automorfismos internos de um grupo G é verdadeira?",
			correct:     "Eles formam um subgrupo normal de Aut(G)",
			distractors: []string{"Eles sempre são iguais a Aut(G)", "Eles são exatamente os automorfismos de ordem 2", "Eles formam o centro de Aut(G)"},
			reason:      "Inn(G) é fechado sob composição e é preservado pela conjugação por qualquer automorfismo, então é normal em Aut(G).",
		},
	}
	c := claims[rand.Intn(len(claims))]
	p := generator.MultipleChoice(c.question, c.correct, c.distractors...)
	p.Explanation = c.reason
	return p
}

// ---------------------------------------------------------------------------
// 3. Simple groups
// ---------------------------------------------------------------------------

type simpleGroupGen struct{}

func (g *simpleGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return simpleGroupsProblem()
}

// ---------------------------------------------------------------------------
// 4. p-groups (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 5. Composition series
// ---------------------------------------------------------------------------

type compositionSeriesGen struct{}

func (g *compositionSeriesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type seriesCase struct {
		group  string
		length int
		reason string
	}
	n := 2 + rand.Intn(29)
	omega := 0
	for m := n; m > 1; {
		d := 2
		for m%d != 0 {
			d++
		}
		omega++
		m /= d
	}
	cases := []seriesCase{
		{fmt.Sprintf("Z_%d", n), omega, fmt.Sprintf("%d se fatora em %d primos contados com multiplicidade, então Z_%d tem uma série de composição de comprimento %d.", n, omega, n, omega)},
		{"S_3", 2, "S_3 > A_3 > {e} tem dois fatores."},
		{"S_4", 4, "S_4 > A_4 > V_4 > C_2 > {e} tem quatro fatores."},
		{"S_5", 2, "S_5 > A_5 > {e} tem dois fatores porque A_5 é simples."},
		{"D_4", 3, "D_4 > <r> > <r^2> > {e} tem três fatores."},
		{"Q_8", 3, "Q_8 > <i> > <-1> > {e} tem três fatores."},
		{"V_4", 2, "V_4 > C_2 > {e} tem dois fatores."},
	}
	c := cases[rand.Intn(len(cases))]
	return generator.Problem{
		Question:    fmt.Sprintf("Quantos fatores tem uma série de composição de %s? (digite um número)", c.group),
		Answer:      strconv.Itoa(c.length),
		Explanation: c.reason,
		Facts:       map[string]string{"group": c.group, "length": strconv.Itoa(c.length)},
	}
}

// ---------------------------------------------------------------------------
// 6. Zero divisors and cancellation
// ---------------------------------------------------------------------------

type zeroDivisorGen struct{}

func (g *zeroDivisorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 4 + rand.Intn(27)
	phi := 0
	for a := 1; a <= n; a++ {
		if intGCD(a, n) == 1 {
			phi++
		}
	}
	count := n - phi - 1
	return generator.Problem{
		Question:    fmt.Sprintf("Quantos divisores de zero não nulos Z_%d tem? (digite um número)", n),
		Answer:      strconv.Itoa(count),
		Explanation: fmt.Sprintf("Z_%d tem %d unidades e o elemento zero, então os outros %d elementos não nulos são divisores de zero.", n, phi, count),
		Facts:       map[string]string{"n": strconv.Itoa(n), "count": strconv.Itoa(count)},
	}
}

func intGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// ---------------------------------------------------------------------------
// 7. Integral domains
// ---------------------------------------------------------------------------

type integralDomainGen struct{}

func (g *integralDomainGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type ringCase struct {
		name     string
		isDomain bool
		reason   string
	}
	rings := []ringCase{
		{"Z_6", false, "2 * 3 = 0 em Z_6"},
		{"Z_7", true, "Z_7 é um corpo"},
		{"Z_8", false, "2 * 4 = 0 em Z_8"},
		{"Z_10", false, "2 * 5 = 0 em Z_10"},
		{"Z_12", false, "3 * 4 = 0 em Z_12"},
		{"M_2(R)", false, "as unidades matriciais E_11 e E_22 se multiplicam resultando em zero"},
		{"Z[x]", true, "um anel de polinômios sobre um domínio de integridade é um domínio de integridade"},
		{"Q", true, "Q é um corpo"},
		{"R", true, "R é um corpo"},
		{"C", true, "C é um corpo"},
		{"Z_4", false, "2 * 2 = 0 em Z_4"},
		{"F_5", true, "F_5 é um corpo"},
		{"Z_2[x]", true, "um anel de polinômios sobre um corpo é um domínio de integridade"},
		{"Z_2 x Z_2", false, "(1,0) * (0,1) = (0,0)"},
		{"Z[i]", true, "os inteiros gaussianos estão contidos em C e não têm divisores de zero"},
		{"Z_5[x]", true, "um anel de polinômios sobre um corpo é um domínio de integridade"},
	}
	idx := rand.Perm(len(rings))[:4]
	chosen := make([]ringCase, 0, 4)
	parts := make([]string, 0, 4)
	count := 0
	for i, j := range idx {
		chosen = append(chosen, rings[j])
		parts = append(parts, fmt.Sprintf("(%s) %s", string(rune('a'+i)), rings[j].name))
		if rings[j].isDomain {
			count++
		}
	}
	explainParts := make([]string, 0, 4)
	for _, r := range chosen {
		if r.isDomain {
			explainParts = append(explainParts, fmt.Sprintf("%s é um domínio de integridade porque %s", r.name, r.reason))
		} else {
			explainParts = append(explainParts, fmt.Sprintf("%s não é um domínio de integridade porque %s", r.name, r.reason))
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quantos desses anéis são domínios de integridade? %s (digite um número)", strings.Join(parts, " ")),
		Answer:      strconv.Itoa(count),
		Explanation: strings.Join(explainParts, "; ") + ".",
		Facts:       map[string]string{"count": strconv.Itoa(count), "rings": strings.Join(parts, " ")},
	}
}

// ---------------------------------------------------------------------------
// 8. Prime and maximal ideals
// ---------------------------------------------------------------------------

type primeIdealGen struct{}

func (g *primeIdealGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 2 + rand.Intn(59)
	primes := distinctPrimeFactors(n)
	kind := "prime"
	if rand.Intn(2) == 0 {
		kind = "maximal"
	}
	factors := make([]string, 0, len(primes))
	for _, p := range primes {
		factors = append(factors, fmt.Sprintf("(%d)", p))
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Quantos ideais %s Z_%d tem? (digite um número)", kind, n),
		Answer:      strconv.Itoa(len(primes)),
		Explanation: fmt.Sprintf("Os ideais %s de Z_%d correspondem aos divisores primos distintos de %d, a saber %s.", kind, n, n, strings.Join(factors, ", ")),
		Facts:       map[string]string{"n": strconv.Itoa(n), "count": strconv.Itoa(len(primes)), "kind": kind},
	}
}

func distinctPrimeFactors(n int) []int {
	factors := make([]int, 0, 4)
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			factors = append(factors, d)
			for n%d == 0 {
				n /= d
			}
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	return factors
}

// ---------------------------------------------------------------------------
// 9. Euclidean domains
// ---------------------------------------------------------------------------

type euclideanGen struct{}

func (g *euclideanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question    string
		correct     string
		distractors []string
		reason      string
	}
	claims := []claim{
		{
			question:    "Em um domínio euclidiano com função euclidiana N, o algoritmo da divisão escreve a = qb + r com...",
			correct:     "r = 0 ou N(r) < N(b)",
			distractors: []string{"r = 0 ou N(r) < N(a)", "sempre r = 0", "N(a) < N(b)"},
			reason:      "O resto é zero ou estritamente menor que o divisor, medido por N.",
		},
		{
			question:    "Qual destes é um domínio euclidiano?",
			correct:     "o anel dos inteiros Z",
			distractors: []string{"o anel de polinômios Z[x]", "o anel Z[sqrt(-5)]", "o anel das matrizes reais 2x2"},
			reason:      "Z é euclidiano com N igual ao valor absoluto; Z[x] não é um DIP, Z[sqrt(-5)] não é um DFU, e o anel de matrizes tem divisores de zero.",
		},
		{
			question:    "Domínio euclidiano implica...",
			correct:     "domínio de ideais principais",
			distractors: []string{"um DFU, mas não necessariamente um DIP", "um corpo", "um anel com divisores de zero"},
			reason:      "O algoritmo da divisão produz um único gerador para todo ideal, então um domínio euclidiano é um DIP e, portanto, um DFU.",
		},
		{
			question:    "Nos inteiros, a função euclidiana padrão é...",
			correct:     "o valor absoluto",
			distractors: []string{"o número de fatores primos", "o resto módulo 2", "o quadrado do elemento"},
			reason:      "N(a) = |a| faz com que o resto seja estritamente menor em valor absoluto que o divisor.",
		},
		{
			question:    "Qual cadeia de implicações é correta?",
			correct:     "Euclidiano implica DIP implica DFU",
			distractors: []string{"DFU implica DIP implica Euclidiano", "DIP implica Euclidiano implica DFU", "Euclidiano implica corpo implica DFU"},
			reason:      "Euclidiano fornece ideais principais, e um DIP tem fatoração única; as implicações reversas falham em geral.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	p := generator.MultipleChoice(c.question, c.correct, c.distractors...)
	p.Explanation = c.reason
	return p
}

// ---------------------------------------------------------------------------
// 10. Characteristic of a field (numeric)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 11. Algebraic and transcendental elements
// ---------------------------------------------------------------------------

type algebraicElementGen struct{}

func (g *algebraicElementGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return algebraicElementsProblem()
}

// ---------------------------------------------------------------------------
// 12. Submodules and quotient modules
// ---------------------------------------------------------------------------

type submoduleGen struct{}

func (g *submoduleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(4) {
	case 0:
		n := 2 + rand.Intn(29)
		count := 0
		for d := 1; d <= n; d++ {
			if n%d == 0 {
				count++
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Quantos submódulos tem o Z-módulo Z_%d? (digite um número)", n),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Os submódulos de Z_%d correspondem aos divisores de %d, e %d tem %d divisores.", n, n, n, count),
			Facts:       map[string]string{"n": strconv.Itoa(n), "count": strconv.Itoa(count)},
		}
	case 1:
		n := 6 + rand.Intn(19)
		var divisors []int
		for d := 1; d <= n; d++ {
			if n%d == 0 {
				divisors = append(divisors, d)
			}
		}
		d := divisors[rand.Intn(len(divisors))]
		size := n / d
		return generator.Problem{
			Question:    fmt.Sprintf("Quantos elementos tem o submódulo gerado por %d em Z_%d? (digite um número)", d, n),
			Answer:      strconv.Itoa(size),
			Explanation: fmt.Sprintf("O submódulo é o conjunto dos múltiplos de %d módulo %d, que tem %d elementos.", d, n, size),
			Facts:       map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d), "size": strconv.Itoa(size)},
		}
	case 2:
		n := 6 + rand.Intn(19)
		var divisors []int
		for d := 1; d <= n; d++ {
			if n%d == 0 {
				divisors = append(divisors, d)
			}
		}
		d := divisors[rand.Intn(len(divisors))]
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a ordem do quociente Z_%d / <%d>? (digite um número)", n, d),
			Answer:      strconv.Itoa(d),
			Explanation: fmt.Sprintf("O subgrupo <%d> tem %d elementos, então o quociente tem %d / %d = %d elementos.", d, n/d, n, n/d, d),
			Facts:       map[string]string{"n": strconv.Itoa(n), "d": strconv.Itoa(d), "order": strconv.Itoa(d)},
		}
	default:
		m := 2 + rand.Intn(2)
		k := 1 + rand.Intn(m)
		var vecs []string
		for j := 0; j < k; j++ {
			parts := make([]string, m)
			for i := 0; i < m; i++ {
				if i == j {
					parts[i] = "1"
				} else {
					parts[i] = "0"
				}
			}
			vecs = append(vecs, fmt.Sprintf("(%s)", strings.Join(parts, ", ")))
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a dimensão do subespaço de R^%d gerado por %s? (digite um número)", m, joinWithAnd(vecs)),
			Answer:      strconv.Itoa(k),
			Explanation: fmt.Sprintf("Os %d vetores da base canônica escolhidos são linearmente independentes, então geram um subespaço de dimensão %d.", k, k),
			Facts:       map[string]string{"m": strconv.Itoa(m), "dimension": strconv.Itoa(k)},
		}
	}
}

func joinWithAnd(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " e " + parts[len(parts)-1]
}

// ---------------------------------------------------------------------------
// 13. Module homomorphisms
// ---------------------------------------------------------------------------

type moduleHomGen struct{}

func (g *moduleHomGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		m := 2 + rand.Intn(11)
		n := 2 + rand.Intn(11)
		count := intGCD(m, n)
		return generator.Problem{
			Question:    fmt.Sprintf("Quantos homomorfismos de Z-módulos existem de Z_%d para Z_%d? (digite um número)", m, n),
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Um homomorfismo é determinado pela imagem a de 1, que deve satisfazer %d a = 0 em Z_%d; existem mdc(%d, %d) = %d tais a.", m, n, m, n, count),
			Facts:       map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n), "count": strconv.Itoa(count)},
		}
	case 1:
		m := 1 + rand.Intn(5)
		n := 1 + rand.Intn(5)
		dim := m * n
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a dimensão de Hom_R(R^%d, R^%d) como espaço vetorial? (digite um número)", m, n),
			Answer:      strconv.Itoa(dim),
			Explanation: fmt.Sprintf("Uma transformação linear de R^%d para R^%d é uma matriz %d por %d, e o espaço de tais matrizes tem dimensão %d.", m, n, m, n, dim),
			Facts:       map[string]string{"m": strconv.Itoa(m), "n": strconv.Itoa(n), "dim": strconv.Itoa(dim)},
		}
	default:
		m := 2 + rand.Intn(9)
		rank := rand.Intn(m + 1)
		nullity := m - rank
		return generator.Problem{
			Question:    fmt.Sprintf("Uma transformação linear de R^%d para R^%d tem posto %d. Qual é a dimensão do seu núcleo? (digite um número)", m, m, rank),
			Answer:      strconv.Itoa(nullity),
			Explanation: fmt.Sprintf("Pelo teorema do núcleo e da imagem, dim núcleo = %d - %d = %d.", m, rank, nullity),
			Facts:       map[string]string{"m": strconv.Itoa(m), "rank": strconv.Itoa(rank), "nullity": strconv.Itoa(nullity)},
		}
	}
}
