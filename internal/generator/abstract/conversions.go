package abstract

// The first batch of multiple-choice concepts turned into computed questions.
//
// The domain was recognition-shaped: forty-three of its forty-five concepts
// asked a learner to pick a statement. These ten have an exact answer that the
// generator can compute, an order in a cyclic group, an index, a count of
// generators, a group order, a field order, an orbit size, a kernel size, a
// count of automorphisms and a greatest common divisor, so the concept keeps
// its mathematical content and loses only the list of options.
//
// Every generator publishes the numbers its answer follows from, so the test
// recomputes the answer rather than trusting the arithmetic here, and a
// solution schema can interpolate the same facts.

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func abstractGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func abstractPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func abstractFactorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

// abstractTotient returns Euler's phi of n by counting the residues coprime to
// it. The numbers here are small, so counting is clearer than factoring.
func abstractTotient(n int) int {
	count := 0
	for k := 1; k <= n; k++ {
		if abstractGCD(k, n) == 1 {
			count++
		}
	}
	return count
}

// ---------------------------------------------------------------------------
// Order of an element in a cyclic group
// ---------------------------------------------------------------------------

type orderElementGen struct{}

func (g *orderElementGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	ns := []int{6, 8, 9, 10, 12, 15, 18, 20, 24, 30}
	n := ns[rand.Intn(len(ns))]
	a := 1 + rand.Intn(n-1)
	order := n / abstractGCD(a, n)
	return generator.Problem{
		Question: fmt.Sprintf("No grupo aditivo dos inteiros módulo %d, a ordem do elemento %d é o menor k positivo com k vezes %d congruente a 0 módulo %d. Qual é essa ordem?", n, a, a, n),
		Answer:   fmt.Sprintf("%d", order),
		Explanation: fmt.Sprintf("Os múltiplos de %d módulo %d se repetem com período %d dividido pelo máximo divisor comum de %d e %d, que é %d. Então a ordem é %d.",
			a, n, n, a, n, abstractGCD(a, n), order),
		Facts: map[string]string{
			"n": fmt.Sprintf("%d", n), "a": fmt.Sprintf("%d", a), "answer": fmt.Sprintf("%d", order),
		},
	}
}

// ---------------------------------------------------------------------------
// Lagrange's theorem: the index of a subgroup
// ---------------------------------------------------------------------------

type lagrangeIndexGen struct{}

func (g *lagrangeIndexGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	subgroup := 2 + rand.Intn(28)
	index := 2 + rand.Intn(18)
	for subgroup == index {
		subgroup = 2 + rand.Intn(28)
	}
	group := subgroup * index
	return generator.Problem{
		Question: fmt.Sprintf("Um grupo G tem ordem %d e H é um subgrupo de ordem %d. Pelo teorema de Lagrange, qual é o índice de H em G, ou seja, o número de classes laterais à esquerda distintas de H?", group, subgroup),
		Answer:   fmt.Sprintf("%d", index),
		Explanation: fmt.Sprintf("O teorema de Lagrange dá a ordem de G como o produto da ordem de H pelo número de classes laterais, então o índice é %d dividido por %d, que é %d.",
			group, subgroup, index),
		Facts: map[string]string{
			"group_order": fmt.Sprintf("%d", group), "subgroup_order": fmt.Sprintf("%d", subgroup),
			"answer": fmt.Sprintf("%d", index),
		},
	}
}

// ---------------------------------------------------------------------------
// Generators of a cyclic group
// ---------------------------------------------------------------------------

type cyclicGeneratorsGen struct{}

func (g *cyclicGeneratorsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 5 + rand.Intn(32)
	phi := abstractTotient(n)
	return generator.Problem{
		Question: fmt.Sprintf("O grupo cíclico de ordem %d é escrito aditivamente como os inteiros módulo %d. Quantos de seus elementos geram o grupo todo?", n, n),
		Answer:   fmt.Sprintf("%d", phi),
		Explanation: fmt.Sprintf("Um elemento gera o grupo cíclico exatamente quando é coprimo com %d, e a função totiente de Euler conta esses resíduos: há %d deles.",
			n, phi),
		Facts: map[string]string{
			"n": fmt.Sprintf("%d", n), "phi": fmt.Sprintf("%d", phi), "answer": fmt.Sprintf("%d", phi),
		},
	}
}

// ---------------------------------------------------------------------------
// Order of the symmetric group
// ---------------------------------------------------------------------------

type symmetricOrderGen struct{}

func (g *symmetricOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	ns := []int{3, 4, 5, 6, 7, 8, 9, 10}
	n := ns[rand.Intn(len(ns))]
	order := abstractFactorial(n)
	var q string
	switch rand.Intn(3) {
	case 0:
		q = fmt.Sprintf("Quantas permutações existem de um conjunto com %d elementos, ou seja, qual é a ordem do grupo simétrico em %d letras?", n, n)
	case 1:
		q = fmt.Sprintf("Qual é a ordem do grupo simétrico S_{%d} de todas as bijeções em um conjunto de %d elementos?", n, n)
	default:
		q = fmt.Sprintf("Em álgebra abstrata, o grupo simétrico em %d símbolos é denotado por S_{%d}. Quantos elementos S_{%d} contém?", n, n, n)
	}
	return generator.Problem{
		Question: q,
		Answer:   fmt.Sprintf("%d", order),
		Explanation: fmt.Sprintf("Uma permutação é um arranjo das %d letras, e há %d delas, então o grupo simétrico tem ordem %d.",
			n, order, order),
		Facts: map[string]string{
			"n": fmt.Sprintf("%d", n), "answer": fmt.Sprintf("%d", order),
		},
	}
}

// ---------------------------------------------------------------------------
// Order of a dihedral group
// ---------------------------------------------------------------------------

type dihedralOrderGen struct{}

func (g *dihedralOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 3 + rand.Intn(22)
	order := 2 * n
	return generator.Problem{
		Question: fmt.Sprintf("O grupo diedral de um %d-gono regular consiste em suas rotações e reflexões. Qual é a ordem desse grupo?", n),
		Answer:   fmt.Sprintf("%d", order),
		Explanation: fmt.Sprintf("Há %d rotações, uma para cada múltiplo do ângulo central, e %d reflexões, uma por cada vértice ou ponto médio de aresta, então a ordem é %d.",
			n, n, order),
		Facts: map[string]string{
			"n": fmt.Sprintf("%d", n), "answer": fmt.Sprintf("%d", order),
		},
	}
}

// ---------------------------------------------------------------------------
// Order of a finite field
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Orbit-stabilizer: the size of an orbit
// ---------------------------------------------------------------------------

type orbitSizeGen struct{}

func (g *orbitSizeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	stabilizer := 2 + rand.Intn(28)
	orbit := 2 + rand.Intn(18)
	for stabilizer == orbit {
		stabilizer = 2 + rand.Intn(28)
	}
	group := stabilizer * orbit
	return generator.Problem{
		Question: fmt.Sprintf("Um grupo de ordem %d age sobre um conjunto, e o estabilizador de um ponto tem ordem %d. Pelo teorema órbita-estabilizador, quantos pontos estão na órbita desse ponto?", group, stabilizer),
		Answer:   fmt.Sprintf("%d", orbit),
		Explanation: fmt.Sprintf("O teorema órbita-estabilizador diz que o tamanho do grupo é o tamanho da órbita vezes o tamanho do estabilizador, então a órbita tem %d dividido por %d pontos, que é %d.",
			group, stabilizer, orbit),
		Facts: map[string]string{
			"group_order": fmt.Sprintf("%d", group), "stabilizer_order": fmt.Sprintf("%d", stabilizer),
			"answer": fmt.Sprintf("%d", orbit),
		},
	}
}

// ---------------------------------------------------------------------------
// The first isomorphism theorem: the size of a kernel
// ---------------------------------------------------------------------------

type kernelSizeGen struct{}

func (g *kernelSizeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	image := 2 + rand.Intn(28)
	kernel := 2 + rand.Intn(18)
	for image == kernel {
		image = 2 + rand.Intn(28)
	}
	group := image * kernel
	return generator.Problem{
		Question: fmt.Sprintf("Um homomorfismo é definido em um grupo de ordem %d e sua imagem tem ordem %d. Qual é a ordem do seu núcleo?", group, image),
		Answer:   fmt.Sprintf("%d", kernel),
		Explanation: fmt.Sprintf("O primeiro teorema do isomorfismo identifica a imagem com o quociente pelo núcleo, então a ordem do grupo é a ordem do núcleo vezes a ordem da imagem. O núcleo, portanto, tem %d dividido por %d elementos, que é %d.",
			group, image, kernel),
		Facts: map[string]string{
			"group_order": fmt.Sprintf("%d", group), "image_order": fmt.Sprintf("%d", image),
			"answer": fmt.Sprintf("%d", kernel),
		},
	}
}

// ---------------------------------------------------------------------------
// Automorphisms of a cyclic group
// ---------------------------------------------------------------------------

type automorphismCountGen struct{}

func (g *automorphismCountGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 5 + rand.Intn(32)
	phi := abstractTotient(n)
	return generator.Problem{
		Question: fmt.Sprintf("Um automorfismo do grupo cíclico de ordem %d leva um gerador a outro gerador. Quantos automorfismos esse grupo tem?", n),
		Answer:   fmt.Sprintf("%d", phi),
		Explanation: fmt.Sprintf("Escolher a imagem de um gerador determina o automorfismo, e a imagem também deve ser um gerador, então a contagem é o número de geradores, que é a função totiente de Euler de %d, ou seja, %d.",
			n, phi),
		Facts: map[string]string{
			"n": fmt.Sprintf("%d", n), "phi": fmt.Sprintf("%d", phi), "answer": fmt.Sprintf("%d", phi),
		},
	}
}

// ---------------------------------------------------------------------------
// The Euclidean algorithm
// ---------------------------------------------------------------------------

type euclideanGCDGen struct{}

func (g *euclideanGCDGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	gFactor := 2 + rand.Intn(40)
	u := 2 + rand.Intn(25)
	v := 2 + rand.Intn(25)
	for abstractGCD(u, v) != 1 || u == v {
		v = 2 + rand.Intn(25)
	}
	a := u * gFactor
	b := v * gFactor
	divisor := gFactor
	return generator.Problem{
		Question: fmt.Sprintf("Use o algoritmo de Euclides para encontrar o máximo divisor comum de %d e %d.", a, b),
		Answer:   fmt.Sprintf("%d", divisor),
		Explanation: fmt.Sprintf("Substituindo o número maior pelo seu resto na divisão pelo menor, e repetindo, chega-se ao máximo divisor comum. Para %d e %d esse divisor é %d.",
			a, b, divisor),
		Facts: map[string]string{
			"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b), "answer": fmt.Sprintf("%d", divisor),
		},
	}
}

// ---------------------------------------------------------------------------
// Sylow p-subgroups (abstract.group.sylow)
// ---------------------------------------------------------------------------

type sylowSubgroupGen struct{}

func (g *sylowSubgroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(3)

	type sylowCase struct {
		groupOrder int
		p          int
		pk         int
		m          int
		forcedN    int
	}

	cases := []sylowCase{
		{12, 2, 4, 3, 0},
		{12, 3, 3, 4, 0},
		{15, 5, 5, 3, 1},
		{15, 3, 3, 5, 1},
		{20, 2, 4, 5, 0},
		{20, 5, 5, 4, 1},
		{21, 7, 7, 3, 1},
		{24, 2, 8, 3, 0},
		{24, 3, 3, 8, 0},
		{33, 11, 11, 3, 1},
		{35, 7, 7, 5, 1},
		{35, 5, 5, 7, 1},
		{40, 2, 8, 5, 0},
		{40, 5, 5, 8, 1},
		{45, 3, 9, 5, 1},
		{45, 5, 5, 9, 1},
		{54, 3, 27, 2, 0},
		{60, 2, 4, 15, 0},
		{60, 3, 3, 20, 0},
		{60, 5, 5, 12, 0},
		{72, 2, 8, 9, 0},
		{72, 3, 9, 8, 0},
		{77, 11, 11, 7, 1},
		{99, 11, 11, 9, 1},
		{100, 2, 4, 25, 0},
		{100, 5, 25, 4, 1},
	}

	if mode == 1 {
		var forcedCases []sylowCase
		for _, c := range cases {
			if c.forcedN == 1 {
				forcedCases = append(forcedCases, c)
			}
		}
		c := forcedCases[rand.Intn(len(forcedCases))]
		q := fmt.Sprintf("Um grupo G tem ordem %d (%d * %d). Pelos teoremas de Sylow, o número n_%d de %d-subgrupos de Sylow deve dividir %d e satisfazer n_%d ≡ 1 (mod %d). Quantos %d-subgrupos de Sylow G tem?",
			c.groupOrder, c.pk, c.m, c.p, c.p, c.m, c.p, c.p, c.p)
		exp := fmt.Sprintf("Pelo terceiro teorema de Sylow, n_%d divide %d e n_%d ≡ 1 (mod %d). O único divisor positivo de %d congruente a 1 módulo %d é 1, então G tem exatamente 1 %d-subgrupo de Sylow (que, portanto, é normal).",
			c.p, c.m, c.p, c.p, c.m, c.p, c.p)
		return generator.Problem{
			Question:    q,
			Answer:      "1",
			Explanation: exp,
			Facts: map[string]string{
				"group_order": fmt.Sprintf("%d", c.groupOrder),
				"p":           fmt.Sprintf("%d", c.p),
				"answer":      "1",
			},
		}
	}

	c := cases[rand.Intn(len(cases))]
	if mode == 0 {
		q := fmt.Sprintf("Um grupo finito G tem ordem %d. Pelo primeiro teorema de Sylow, qual é a ordem de um %d-subgrupo de Sylow de G?", c.groupOrder, c.p)
		exp := fmt.Sprintf("A fatoração em primos de %d tem %d^k = %d com mdc(%d, %d/%d) = 1. Pelo teorema de Sylow, um %d-subgrupo de Sylow tem ordem máxima de potência de primo %d.",
			c.groupOrder, c.p, c.pk, c.p, c.groupOrder, c.pk, c.p, c.pk)
		return generator.Problem{
			Question:    q,
			Answer:      fmt.Sprintf("%d", c.pk),
			Explanation: exp,
			Facts: map[string]string{
				"group_order": fmt.Sprintf("%d", c.groupOrder),
				"p":           fmt.Sprintf("%d", c.p),
				"sylow_order": fmt.Sprintf("%d", c.pk),
				"answer":      fmt.Sprintf("%d", c.pk),
			},
		}
	}

	// mode == 2: index [G : P]
	q := fmt.Sprintf("Um grupo G tem ordem %d e P é um %d-subgrupo de Sylow de ordem %d. Qual é o índice [G : P] de P em G?", c.groupOrder, c.p, c.pk)
	exp := fmt.Sprintf("Pelo teorema de Lagrange, o índice [G : P] é |G| / |P| = %d / %d = %d.", c.groupOrder, c.pk, c.m)
	return generator.Problem{
		Question:    q,
		Answer:      fmt.Sprintf("%d", c.m),
		Explanation: exp,
		Facts: map[string]string{
			"group_order": fmt.Sprintf("%d", c.groupOrder),
			"p":           fmt.Sprintf("%d", c.p),
			"sylow_order": fmt.Sprintf("%d", c.pk),
			"index":       fmt.Sprintf("%d", c.m),
			"answer":      fmt.Sprintf("%d", c.m),
		},
	}
}

// registerConversions registers the concepts of this batch that used to be
// multiple choice. The old registrations are removed from Register, because a
// concept id may be registered only once.
func registerConversions(reg *generator.Registry) {
	reg.Register("abstract.group.order", &orderElementGen{})
	reg.Register("abstract.group.lagrange", &lagrangeIndexGen{})
	reg.Register("abstract.group.cyclic", &cyclicGeneratorsGen{})
	reg.Register("abstract.group.symmetric", &symmetricOrderGen{})
	reg.Register("abstract.group.dihedral", &dihedralOrderGen{})
	reg.Register("abstract.field.finite", &finiteFieldOrderGen{})
	reg.Register("abstract.group.action", &orbitSizeGen{})
	reg.Register("abstract.group.homomorphism", &kernelSizeGen{})
	reg.Register("abstract.group.automorphism", &automorphismCountGen{})
	reg.Register("abstract.rings.euclidean", &euclideanGCDGen{})
	reg.Register("abstract.group.sylow", &sylowSubgroupGen{})
}
