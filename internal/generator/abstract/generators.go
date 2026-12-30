package abstract

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// batchLCM returns the least common multiple of two positive integers.
//
// The batch conversions need the order of a product of disjoint cycles and the
// order of a product of cyclic groups, both of which are least common
// multiples. mathutil exports GCD only, so this is defined here rather than
// widening that package's surface for one caller.
func batchLCM(a, b int) int { return a / mathutil.GCD(a, b) * b }

func Register(reg *generator.Registry) {
	reg.Register("abstract.group.def", &groupDefGen{})
	reg.Register("abstract.group.examples", &groupExamplesGen{})
	reg.Register("abstract.group.subgroup", &subgroupGen{})
	reg.Register("abstract.rings.def", &ringGen{})
	reg.Register("abstract.structures.field", &fieldGen{})
	reg.Register("abstract.structures.module", &moduleGen{})
	reg.Register("abstract.rings.ideal", &idealGen{})
	reg.Register("abstract.rings.quotient", &quotientGen{})
	reg.Register("abstract.group.normal", &normalSubgroupGen{})
	reg.Register("abstract.group.quotient_group", &quotientGroupGen{})
	reg.Register("abstract.rings.polynomial", &polynomialRingGen{})
	reg.Register("abstract.rings.ufd", &ufdGen{})
	reg.Register("abstract.field.extension", &fieldExtensionGen{})
	reg.Register("abstract.structures.galois", &galoisGen{})
	reg.Register("abstract.rings.localization", &localizationGen{})
	reg.Register("abstract.group.nilpotent", &nilpotentGen{})
	reg.Register("abstract.structures.tensor", &tensorGen{})
	reg.Register("abstract.group.solvable", &solvableGen{})
	reg.Register("abstract.group.free", &freeGroupGen{})
	reg.Register("abstract.rings.noetherian", &noetherianGen{})
	reg.Register("abstract.field.galois_group", &galoisGroupGen{})
	reg.Register("abstract.structures.exact_sequence", &exactSequenceGen{})
	reg.Register("abstract.group.commutator", &commutatorGen{})
	for id, kind := range abstractBridgeKinds {
		reg.Register(id, &abstractBridgeGen{kind: kind})
	}
	reg.Register("abstract.group.cauchy", &cauchyGroupGen{})
	registerBatch(reg)
	registerConversions(reg)
	registerWave7(reg)
	registerWave7Remaining(reg)
	registerWave23(reg)
}

// ----- 1. group.def -----

type groupDefGen struct{}

func (g *groupDefGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return groupDefProblem()
}

// ----- 2. group.examples -----

type groupExamplesGen struct{}

func (g *groupExamplesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return groupExamplesProblem()
}

// ----- 3. subgroup -----

type subgroupGen struct{}

func (g *subgroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// Cyclic subgroup <d> in Z_n where n = d * k -> order is k
		d := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		k := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		n := d * k
		return generator.Problem{
			Question: fmt.Sprintf("No grupo cíclico aditivo \\(\\mathbb{Z}_{%d}\\), encontre a ordem do subgrupo \\(\\langle %d \\rangle\\).", n, d),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege: a ordem de \\(\\langle d \\rangle\\) em \\(\\mathbb{Z}_n\\) é \\(\\frac{n}{\\gcd(d, n)}\\).\n"+
				"Subobjetivo 2: Substitua \\(n = %d\\) e \\(d = %d\\), e \\(\\gcd(%d, %d) = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", n, d, d, n, d, n, d, k),
		}
	case 1:
		// Number of left cosets [G:H] = |G| / |H|
		hOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		index := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := hOrder * index
		return generator.Problem{
			Question: fmt.Sprintf("Um grupo finito \\(G\\) de ordem %d contém um subgrupo \\(H\\) de ordem %d. Quantas classes laterais à esquerda distintas de \\(H\\) existem em \\(G\\)?", gOrder, hOrder),
			Answer:   fmt.Sprintf("%d", index),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Teorema de Lagrange: o número de classes laterais à esquerda distintas é o índice \\([G:H] = \\frac{|G|}{|H|}\\).\n"+
				"Subobjetivo 2: Substitua \\(|G| = %d\\) e \\(|H| = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", gOrder, hOrder, gOrder, hOrder, index),
		}
	case 2:
		// A product of disjoint cycles has order lcm of the cycle lengths.
		a := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		b := a + mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		n := a + b + mathutil.ScaleInt(ctx.Difficulty, 0, 3)
		ans := batchLCM(a, b)
		return generator.Problem{
			Question: fmt.Sprintf("No grupo simétrico \\(S_{%d}\\), encontre a ordem do subgrupo cíclico gerado por uma permutação que é o produto de dois ciclos disjuntos de comprimentos %d e %d.", n, a, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege: ciclos disjuntos comutam, então a ordem do produto deles é o \\(\\operatorname{lcm}\\) dos comprimentos dos ciclos.\n"+
				"Subobjetivo 2: Substitua os comprimentos %d e %d.\n"+
				"Subobjetivo 3: Calcule: \\(\\operatorname{lcm}(%d, %d) = %d\\).", a, b, a, b, ans),
		}
	case 3:
		// Number of generators of the subgroup of prime order p is phi(p) = p - 1.
		primes := []int{2, 3, 5, 7, 11, 13}
		p := primes[rand.Intn(len(primes))]
		m := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		n := p * m
		ans := p - 1
		return generator.Problem{
			Question: fmt.Sprintf("Em \\(\\mathbb{Z}_{%d}\\), quantos elementos distintos geram o único subgrupo de ordem prima %d?", n, p),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Um grupo cíclico de ordem \\(m\\) tem \\(\\phi(m)\\) geradores.\n"+
				"Subobjetivo 2: Para ordem prima \\(p = %d\\), \\(\\phi(p) = p - 1\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\phi(%d) = %d\\).", p, p, ans),
		}
	default:
		// Order of an element a in Z_n is n / gcd(a, n).
		a := mathutil.ScaleInt(ctx.Difficulty, 2, 12)
		n := mathutil.ScaleInt(ctx.Difficulty, 4, 24)
		ans := n / mathutil.GCD(a, n)
		return generator.Problem{
			Question: fmt.Sprintf("No grupo aditivo \\(\\mathbb{Z}_{%d}\\), encontre a ordem do elemento %d.", n, a),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a fórmula que rege: a ordem de \\(a\\) em \\(\\mathbb{Z}_n\\) é \\(\\frac{n}{\\gcd(a, n)}\\).\n"+
				"Subobjetivo 2: Substitua \\(n = %d\\) e \\(a = %d\\), e \\(\\gcd(%d, %d) = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", n, a, a, n, mathutil.GCD(a, n), n, mathutil.GCD(a, n), ans),
		}
	}
}

// ----- 4. ring -----

type ringGen struct{}

func (g *ringGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return ringAxiomsProblem()
}

// ----- 5. homomorphism -----

type homomorphismGen struct{}

func (g *homomorphismGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		f        string
		domain   string
		codomain string
		isHomo   string
		reason   string
	}
	table := []entry{
		{"f(x)=2x", "Z", "Z", "sim", "f(a+b)=2(a+b)=2a+2b=f(a)+f(b), então preserva a operação do grupo."},
		{"f(x)=x+1", "Z", "Z", "não", "f(a+b)=a+b+1, mas f(a)+f(b)=(a+1)+(b+1)=a+b+2. Esses valores não são iguais."},
		{"f(x)=0", "Z", "Z", "sim", "f(a+b)=0 e f(a)+f(b)=0+0=0, então é o homomorfismo trivial."},
		{"f(x)=−x", "Z", "Z", "sim", "f(a+b)=−(a+b)=−a−b=(−a)+(−b)=f(a)+f(b)."},
		{"f(x)=|x|", "Z", "Z", "não", "f(1+(−1))=f(0)=0, mas f(1)+f(−1)=1+1=2. Esses valores não são iguais."},
		{"f(x)=x²", "Z", "Z", "não", "f(a+b)=(a+b)²=a²+2ab+b², mas f(a)+f(b)=a²+b². Esses valores diferem a menos que 2ab=0."},
		{"f(x)=eˣ", "R", "R⁺", "sim", "f(a+b)=e^{a+b}=e^a·e^b, então mapeia o grupo aditivo de R no grupo multiplicativo de R⁺."},
		{"f(x)=ln(x)", "R⁺", "R", "sim", "f(ab)=ln(ab)=ln(a)+ln(b), então mapeia o grupo multiplicativo de R⁺ no grupo aditivo de R."},
		{"f(x)=det(x)", "GL(2,R)", "R\\{0}", "sim", "det(AB)=det(A)det(B), então é um homomorfismo de grupos de GL(2,R) em R\\{0}."},
		{"f(x)=x mod 2", "Z", "Z₂", "sim", "f(a+b)=(a+b) mod 2 = (a mod 2)+(b mod 2) mod 2 = f(a)+f(b)."},
	}
	e := table[rand.Intn(len(table))]
	if rand.Intn(3) == 0 {
		// production: evaluate a homomorphism at a point.
		type evalEntry struct {
			f      string
			point  string
			value  string
			reason string
		}
		evalTable := []evalEntry{
			{"f(x)=2x de Z em Z", "3", "6", "f(3)=2·3=6."},
			{"f(x)=x mod 2 de Z em Z_2", "5", "1", "5 mod 2 = 1."},
			{"f(x)=det(x) em GL(2,R)", "I (identidade)", "1", "det(I)=1."},
		}
		v := evalTable[rand.Intn(len(evalTable))]
		return generator.Problem{
			Question:    fmt.Sprintf("Para %s, qual é f(%s)? (insira o valor)", v.f, v.point),
			Answer:      v.value,
			Explanation: v.reason,
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("%s de %s para %s é um homomorfismo de grupos? (sim/não)", e.f, e.domain, e.codomain),
		Answer:      e.isHomo,
		Explanation: e.reason,
	}
}

// ----- 6. field -----

type fieldGen struct{}

func (g *fieldGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return fieldExamplesProblem()
}

// ----- 7. module -----

// ----- 8. cyclic -----

type cyclicGen struct{}

func (g *cyclicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		group  string
		cyclic string
		reason string
	}
	table := []entry{
		{"Z_n (inteiros módulo n)", "sim", "Z_n sob adição é cíclico, gerado por 1."},
		{"Z (inteiros sob adição)", "sim", "Z é cíclico, gerado por 1 (ou -1)."},
		{"Grupo de Klein V_4", "não", "V_4 não é cíclico: todo elemento diferente da identidade tem ordem 2, nenhum gera o grupo todo."},
		{"Z_2 × Z_2", "não", "O produto direto de dois grupos cíclicos de ordem 2 não é cíclico (não há elemento de ordem 4)."},
		{"S_3 (grupo simétrico em 3)", "não", "S_3 não é cíclico: nenhum elemento tem ordem 6; a ordem máxima é 3."},
		{"U(5) = {1,2,3,4} sob multiplicação módulo 5", "sim", "U(5) é cíclico de ordem 4, gerado por 2 (2^1=2, 2^2=4, 2^3=3, 2^4=1)."},
		{"Q sob adição", "não", "Q não é cíclico: nenhum racional sozinho gera todos os racionais."},
	}
	e := table[rand.Intn(len(table))]
	if rand.Intn(3) == 0 {
		// production: orders and generators in cyclic groups.
		type cycEntry struct {
			question string
			answer   string
			reason   string
		}
		cycTable := []cycEntry{
			{"U(5) = {1,2,3,4} sob multiplicação módulo 5 é cíclico. Indique um gerador (insira um número de 1 a 4)", "2", "2^1=2, 2^2=4, 2^3=3, 2^4=1: 2 gera todo o U(5)."},
			{"Qual é a ordem do grupo de Klein V_4? (insira um número)", "4", "V_4 = {e,a,b,ab} tem 4 elementos."},
			{"S_3 não é cíclico. Qual é a maior ordem de elemento em S_3? (insira um número)", "3", "Os 3-ciclos têm ordem 3; nada tem ordem 6."},
		}
		c := cycTable[rand.Intn(len(cycTable))]
		return generator.Problem{Question: c.question, Answer: c.answer, Explanation: c.reason}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("O grupo %s é cíclico? (sim/não)", e.group),
		Answer:      e.cyclic,
		Explanation: e.reason,
	}
}

// ----- 9. order -----

type orderGen struct{}

func (g *orderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		elem   string
		group  string
		order  string
		reason string
	}
	table := []entry{
		{"2", "Z_6 (adição módulo 6)", "3", "2+2=4, 2+2+2=0 módulo 6, então a ordem de 2 é 3."},
		{"3", "Z_6 (adição módulo 6)", "2", "3+3=0 módulo 6, então a ordem de 3 é 2."},
		{"1", "Z_6 (adição módulo 6)", "6", "1 gera Z_6, então sua ordem é 6."},
		{"2", "Z_4 (adição módulo 4)", "2", "2+2=0 módulo 4, então a ordem é 2."},
		{"(1 2)", "S_3", "2", "A transposição (1 2) tem ordem 2: aplicada duas vezes retorna a identidade."},
		{"(1 2 3)", "S_3", "3", "O 3-ciclo (1 2 3) tem ordem 3."},
		{"-1", "Z (adição)", "infinite", "Nenhum n finito dá n*(-1)=0 em Z (exceto 0), então a ordem é infinita."},
	}
	e := table[rand.Intn(len(table))]
	return generator.Problem{
		Question:    fmt.Sprintf("Qual é a ordem de %s em %s?", e.elem, e.group),
		Answer:      e.order,
		Explanation: e.reason,
	}
}

// ----- 10. ideal -----

type idealGen struct{}

func (g *idealGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// |(d)| in Z_n where n = d * k is k
		d := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		k := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		n := d * k
		return generator.Problem{
			Question: fmt.Sprintf("No anel comutativo \\(\\mathbb{Z}_{%d}\\), quantos elementos pertencem ao ideal principal \\((%d)\\)?", n, d),
			Answer:   fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Meta 1: O ideal \\((%d)\\) em \\(\\mathbb{Z}_{%d}\\) é formado pelos múltiplos de %d, então tem \\(\\frac{n}{\\gcd(d, n)}\\) elementos.\n"+
				"Meta 2: Aqui \\(%d \\mid %d\\), então \\(\\gcd(%d, %d) = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", d, n, d, d, n, d, n, d, n, d, k),
		}
	case 1:
		// Index of (d) in Z_n when d does not divide n is gcd(d, n).
		d := mathutil.ScaleInt(ctx.Difficulty, 3, 9)
		n := mathutil.ScaleInt(ctx.Difficulty, 4, 20)
		for n%d == 0 {
			n++
		}
		ans := mathutil.GCD(d, n)
		return generator.Problem{
			Question: fmt.Sprintf("Encontre o número de classes laterais distintas (índice) do ideal \\((%d)\\) no anel \\(\\mathbb{Z}_{%d}\\).", d, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: O índice de \\(I\\) em \\(R\\) é \\(|R/I|\\), e \\(|\\mathbb{Z}_n / (d)| = \\gcd(d, n)\\).\n"+
				"Meta 2: Substitua \\(d = %d\\) e \\(n = %d\\); observe que %d não divide %d, então o índice não é %d.\n"+
				"Meta 3: Calcule: \\(\\gcd(%d, %d) = %d\\).", d, n, d, n, d, d, n, ans),
		}
	case 2:
		// |(a)| in Z_n is n / gcd(a, n)
		a := mathutil.ScaleInt(ctx.Difficulty, 2, 10)
		n := mathutil.ScaleInt(ctx.Difficulty, 5, 24)
		ans := n / mathutil.GCD(a, n)
		return generator.Problem{
			Question: fmt.Sprintf("Quantos elementos pertencem ao ideal principal \\((%d)\\) no anel \\(\\mathbb{Z}_{%d}\\)?", a, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: O ideal \\((%d)\\) é o conjunto dos múltiplos de %d módulo %d, que é o subgrupo gerado por \\(\\gcd(a, n)\\).\n"+
				"Meta 2: Seu tamanho é \\(\\frac{n}{\\gcd(a, n)} = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule: %d elementos.", a, a, n, n, mathutil.GCD(a, n), ans),
		}
	case 3:
		// Sum of ideals (a) + (b) = (gcd(a, b)) in Z
		g := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		x := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		y := mathutil.ScaleInt(ctx.Difficulty, 3, 7)
		for mathutil.GCD(x, y) != 1 {
			y++
		}
		a := g * x
		b := g * y
		return generator.Problem{
			Question: fmt.Sprintf("No domínio de ideais principais \\(\\mathbb{Z}\\), encontre o gerador positivo \\(d\\) do ideal soma \\((%d) + (%d) = (d)\\).", a, b),
			Answer:   fmt.Sprintf("%d", g),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege as somas de ideais em DIP: \\((a) + (b) = (\\gcd(a, b))\\).\n"+
				"Meta 2: Substitua \\(a = %d\\) e \\(b = %d\\).\n"+
				"Meta 3: Calcule: \\(\\gcd(%d, %d) = %d\\).", a, b, a, b, g),
		}
	default:
		// Intersection of ideals (a) cap (b) = (lcm(a, b)) in Z
		g := mathutil.ScaleInt(ctx.Difficulty, 1, 4)
		x := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		y := mathutil.ScaleInt(ctx.Difficulty, 3, 5)
		for mathutil.GCD(x, y) != 1 {
			y++
		}
		a := g * x
		b := g * y
		ans := g * x * y
		return generator.Problem{
			Question: fmt.Sprintf("No anel dos inteiros \\(\\mathbb{Z}\\), encontre o gerador positivo \\(m\\) do ideal interseção \\((%d) \\cap (%d) = (m)\\).", a, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enuncie a fórmula que rege: \\((a) \\cap (b) = (\\operatorname{lcm}(a, b))\\).\n"+
				"Meta 2: Calcule \\(\\operatorname{lcm}(%d, %d) = \\frac{%d \\cdot %d}{%d}\\).\n"+
				"Meta 3: Calcule: %d.", a, b, a, b, g, ans),
		}
	}
}

// ----- 11. quotient -----

type quotientGen struct{}

func (g *quotientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// |Z_n / (d)| = gcd(d, n), and d does not divide n so this is not d.
		d := mathutil.ScaleInt(ctx.Difficulty, 3, 9)
		n := mathutil.ScaleInt(ctx.Difficulty, 4, 20)
		for n%d == 0 {
			n++
		}
		ans := mathutil.GCD(d, n)
		return generator.Problem{
			Question: fmt.Sprintf("Quantos elementos há no anel quociente \\(\\mathbb{Z}_{%d} / (%d)\\)?", n, d),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Para um ideal \\((%d)\\) em \\(\\mathbb{Z}_n\\), o quociente tem \\(\\gcd(d, n)\\) elementos.\n"+
				"Meta 2: Substitua \\(d = %d\\) e \\(n = %d\\); como %d não divide %d, a resposta não é %d.\n"+
				"Meta 3: Calcule: \\(\\gcd(%d, %d) = %d\\).", d, d, n, d, n, d, d, n, ans),
		}
	case 1:
		// The characteristic of a product of rings is the lcm of the characteristics.
		m := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		n := m + 1
		for mathutil.GCD(m, n) != 1 {
			n++
		}
		ans := m * n
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a característica do anel \\(\\mathbb{Z}_{%d} \\times \\mathbb{Z}_{%d}\\)?", m, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: A característica de um produto é o mínimo múltiplo comum das características de seus fatores.\n"+
				"Meta 2: Os fatores têm característica %d e %d, e \\(\\gcd(%d, %d) = 1\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\operatorname{lcm}(%d, %d) = %d\\).", m, n, m, n, m, n, ans),
		}
	case 2:
		// Z[x]/(x^2 + 1, p) is F_p[x]/(x^2 + 1), so it has p^2 elements.
		primes := []int{2, 3, 5}
		p := primes[rand.Intn(len(primes))]
		ans := p * p
		return generator.Problem{
			Question: fmt.Sprintf("Quantos elementos pertencem ao anel \\(\\mathbb{Z}[x] / (x^{2} + 1, %d)\\)?", p),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Reduzir módulo %d leva \\(\\mathbb{Z}[x]\\) a \\(\\mathbb{F}_{%d}[x]\\).\n"+
				"Meta 2: O quociente pelo polinômio mônico de grau dois \\(x^2 + 1\\) é um espaço vetorial bidimensional sobre \\(\\mathbb{F}_{%d}\\).\n"+
				"Meta 3: Calcule: \\(%d^{2} = %d\\) elementos.", p, p, p, p, ans),
		}
	case 3:
		// F_p[x]/(f) with deg f = d has p^d elements.
		primes := []int{2, 3, 5}
		p := primes[rand.Intn(len(primes))]
		d := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		ans := 1
		for i := 0; i < d; i++ {
			ans *= p
		}
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(f(x)\\) um polinômio irredutível de grau %d sobre \\(\\mathbb{Z}_{%d}\\). Quantos elementos pertencem a \\(\\mathbb{Z}_{%d}[x] / (f(x))\\)?", d, p, p),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: O quociente de \\(\\mathbb{F}_p[x]\\) por um polinômio irredutível de grau \\(d\\) é um corpo de ordem \\(p^d\\).\n"+
				"Meta 2: Substitua \\(p = %d\\) e \\(d = %d\\).\n"+
				"Meta 3: Calcule: \\(%d^{%d} = %d\\).", p, d, p, d, ans),
		}
	default:
		// The coset m + (d) lies in Z_n/(d) = Z_d, so its additive order is d/gcd(m, d).
		d := mathutil.ScaleInt(ctx.Difficulty, 3, 12)
		m := mathutil.ScaleInt(ctx.Difficulty, 1, 9)
		n := d * mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		ans := d / mathutil.GCD(m, d)
		return generator.Problem{
			Question: fmt.Sprintf("No anel quociente \\(\\mathbb{Z}_{%d} / (%d)\\), qual é a ordem aditiva da classe lateral \\(%d + (%d)\\)?", n, d, m, d),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: O quociente é isomorfo a \\(\\mathbb{Z}_{%d}\\), onde a classe lateral corresponde ao resíduo %d.\n"+
				"Subobjetivo 2: A ordem aditiva de um resíduo é \\(\\frac{d}{\\gcd(m, d)} = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule: %d.", d, m, d, mathutil.GCD(m, d), ans),
		}
	}
}

// ----- 12. normal subgroup -----

type normalSubgroupGen struct{}

func (g *normalSubgroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// |A_n| = n!/2. A_n varies with n, so this is not a constant answer.
		n := 4 + rand.Intn(3)
		fact := 1
		for i := 2; i <= n; i++ {
			fact *= i
		}
		ans := fact / 2
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem do grupo alternado \\(A_{%d}\\)?", n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: \\(A_n\\) é o núcleo do homomorfismo de sinal, então \\([S_n : A_n] = 2\\).\n"+
				"Subobjetivo 2: \\(|S_{%d}| = %d! = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(|A_{%d}| = \\frac{%d}{2} = %d\\).", n, n, fact, n, fact, ans),
		}
	case 1:
		// Orbit-stabiliser: the number of conjugates of H is |G| / |N_G(H)|.
		cOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		conj := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		gOrder := cOrder * conj
		return generator.Problem{
			Question: fmt.Sprintf("Um subgrupo \\(H\\) de um grupo \\(G\\) de ordem %d tem normalizador \\(N_G(H)\\) de ordem %d. Quantos conjugados distintos \\(H\\) possui?", gOrder, cOrder),
			Answer:   fmt.Sprintf("%d", conj),
			Explanation: fmt.Sprintf("Subobjetivo 1: Os conjugados de \\(H\\) são a órbita de \\(H\\) sob conjugação, cujo estabilizador é \\(N_G(H)\\).\n"+
				"Subobjetivo 2: Pela órbita-estabilizador, o número de conjugados é \\(\\frac{|G|}{|N_G(H)|} = \\frac{%d}{%d}\\).\n"+
				"Subobjetivo 3: Calcule: %d conjugados distintos.", gOrder, cOrder, conj),
		}
	case 2:
		// |N| = |G| / |G/N|
		qOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		nOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := qOrder * nOrder
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(N\\) um subgrupo normal de um grupo \\(G\\) de ordem %d. Se o grupo quociente \\(G/N\\) tem ordem %d, encontre a ordem de \\(N\\).", gOrder, qOrder),
			Answer:   fmt.Sprintf("%d", nOrder),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie a relação de Lagrange para grupos quociente: \\(|G/N| = \\frac{|G|}{|N|}\\).\n"+
				"Subobjetivo 2: Substitua \\(|G| = %d\\) e \\(|G/N| = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(|N| = \\frac{%d}{%d} = %d\\).", gOrder, qOrder, gOrder, qOrder, nOrder),
		}
	case 3:
		// [G : Z(G)] = |G| / |Z(G)|
		zOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		index := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := zOrder * index
		return generator.Problem{
			Question: fmt.Sprintf("Um grupo finito \\(G\\) de ordem %d tem centro \\(Z(G)\\) de ordem %d. Encontre o índice \\([G : Z(G)]\\).", gOrder, zOrder),
			Answer:   fmt.Sprintf("%d", index),
			Explanation: fmt.Sprintf("Subobjetivo 1: A fórmula do índice dá \\([G : Z(G)] = \\frac{|G|}{|Z(G)|}\\).\n"+
				"Subobjetivo 2: Substitua \\(|G| = %d\\) e \\(|Z(G)| = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", gOrder, zOrder, gOrder, zOrder, index),
		}
	default:
		// The conjugacy class of g has size |G| / |C_G(g)|.
		cOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		cls := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		gOrder := cOrder * cls
		return generator.Problem{
			Question: fmt.Sprintf("Um elemento \\(g\\) de um grupo de ordem %d tem centralizador de ordem %d. Qual é o tamanho de sua classe de conjugação?", gOrder, cOrder),
			Answer:   fmt.Sprintf("%d", cls),
			Explanation: fmt.Sprintf("Subobjetivo 1: A classe de conjugação de \\(g\\) é sua órbita sob conjugação, estabilizada por \\(C_G(g)\\).\n"+
				"Subobjetivo 2: Pela órbita-estabilizador, o tamanho da classe é \\(\\frac{|G|}{|C_G(g)|} = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule: %d.", gOrder, cOrder, cls),
		}
	}
}

// ----- 13. lagrange -----

type lagrangeGen struct{}

func (g *lagrangeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type qa struct {
		orderH string
		orderG string
		valid  string
		reason string
	}
	tableSmall := []qa{
		{"2", "6", "sim", "Lagrange: |H| divide |G|, e 2 divide 6."},
		{"3", "6", "sim", "3 divide 6, então um subgrupo de ordem 3 pode ocorrer em um grupo de ordem 6."},
		{"3", "7", "não", "3 não divide 7, então não há subgrupo de ordem 3 em um grupo de ordem 7."},
		{"4", "6", "não", "4 não divide 6, violando Lagrange."},
	}
	tableLarge := []qa{
		{"12", "24", "sim", "12 divide 24."},
		{"8", "24", "sim", "8 divide 24."},
		{"5", "24", "não", "5 não divide 24."},
		{"6", "18", "sim", "6 divide 18."},
	}
	pool := tableSmall
	if scale > 3 {
		pool = append(tableSmall, tableLarge...)
	}
	e := pool[rand.Intn(len(pool))]
	if rand.Intn(3) == 0 {
		// production: subgroup indices from Lagrange (unique answers).
		type idxEntry struct {
			orderG string
			orderH string
			index  string
			reason string
		}
		idxTable := []idxEntry{
			{"12", "4", "3", "Índice [G:H] = |G|/|H| = 12/4 = 3."},
			{"12", "3", "4", "Índice = 12/3 = 4."},
			{"24", "8", "3", "Índice = 24/8 = 3."},
		}
		v := idxTable[rand.Intn(len(idxTable))]
		return generator.Problem{
			Question:    fmt.Sprintf("Um grupo G tem ordem %s e um subgrupo H de ordem %s. Qual é o índice [G:H]? (digite um número)", v.orderG, v.orderH),
			Answer:      v.index,
			Explanation: v.reason,
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Um grupo de ordem %s pode ter um subgrupo de ordem %s? (sim/não)", e.orderG, e.orderH),
		Answer:      e.valid,
		Explanation: e.reason,
	}
}

// ----- 14. quotient group -----

type quotientGroupGen struct{}

func (g *quotientGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// |G/N| = |G| / |N|
		nOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		qOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := nOrder * qOrder
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(G\\) um grupo de ordem %d e seja \\(N\\) um subgrupo normal de ordem %d. Qual é a ordem do grupo quociente \\(G/N\\)?", gOrder, nOrder),
			Answer:   fmt.Sprintf("%d", qOrder),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Teorema de Lagrange para grupos quociente: \\(|G/N| = \\frac{|G|}{|N|}\\).\n"+
				"Subobjetivo 2: Substitua \\(|G| = %d\\) e \\(|N| = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", gOrder, nOrder, gOrder, nOrder, qOrder),
		}
	case 1:
		// |Z_n / <d>| = gcd(d, n), and d does not divide n so this is not d.
		d := mathutil.ScaleInt(ctx.Difficulty, 3, 9)
		n := mathutil.ScaleInt(ctx.Difficulty, 4, 20)
		for n%d == 0 {
			n++
		}
		ans := mathutil.GCD(d, n)
		return generator.Problem{
			Question: fmt.Sprintf("No grupo cíclico aditivo \\(\\mathbb{Z}_{%d}\\), encontre a ordem do grupo quociente \\(\\mathbb{Z}_{%d} / \\langle %d \\rangle\\).", n, n, d),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: O subgrupo tem ordem \\(\\frac{n}{\\gcd(d, n)}\\), então o quociente tem ordem \\(\\gcd(d, n)\\).\n"+
				"Subobjetivo 2: Substitua \\(n = %d\\) e \\(d = %d\\); observe que %d não divide %d.\n"+
				"Meta 3: Calcule: \\(\\gcd(%d, %d) = %d\\).", n, d, d, n, d, n, ans),
		}
	case 2:
		// The coset m + N has order d / gcd(m, d) in Z_n / <d>.
		// Ensure gcd(m, d) > 1 so ans < d, preventing read-off of d from the stem.
		gVal := mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		k := mathutil.ScaleInt(ctx.Difficulty, 2, 5)
		d := gVal * k
		m := gVal * (rand.Intn(3) + 1)
		for mathutil.GCD(m, d) != gVal {
			m = gVal * (rand.Intn(3) + 1)
		}
		n := d * mathutil.ScaleInt(ctx.Difficulty, 2, 4)
		ans := d / mathutil.GCD(m, d)
		return generator.Problem{
			Question: fmt.Sprintf("No grupo quociente \\(\\mathbb{Z}_{%d} / \\langle %d \\rangle\\), qual é a ordem da classe lateral \\(%d + \\langle %d \\rangle\\)?", n, d, m, d),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: O quociente é cíclico de ordem %d, e a classe lateral corresponde ao resíduo %d.\n"+
				"Subobjetivo 2: A ordem desse resíduo é \\(\\frac{%d}{\\gcd(%d, %d)} = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule: %d.", d, m, d, m, d, mathutil.GCD(m, d), ans, ans),
		}
	case 3:
		// First Isomorphism Theorem: |G / ker(phi)| = |im(phi)| = |H|
		kOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		hOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := kOrder * hOrder
		return generator.Problem{
			Question: fmt.Sprintf("Seja \\(\\phi: G \\to H\\) um homomorfismo de grupos sobrejetivo de um grupo de ordem %d. Se \\(|\\ker(\\phi)| = %d\\), encontre a ordem de \\(H\\).", gOrder, kOrder),
			Answer:   fmt.Sprintf("%d", hOrder),
			Explanation: fmt.Sprintf("Subobjetivo 1: Enuncie o Primeiro Teorema do Isomorfismo: \\(G / \\ker(\\phi) \\cong \\operatorname{im}(\\phi) = H\\).\n"+
				"Subobjetivo 2: Iguale as ordens: \\(|H| = \\frac{|G|}{|\\ker(\\phi)|}\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{%d} = %d\\).", gOrder, kOrder, hOrder),
		}
	default:
		// |A_n| = n!/2, which varies with n.
		n := 4 + rand.Intn(3)
		fact := 1
		for i := 2; i <= n; i++ {
			fact *= i
		}
		ans := fact / 2
		return generator.Problem{
			Question: fmt.Sprintf("O grupo alternado \\(A_{%d}\\) é um subgrupo normal de \\(S_{%d}\\). Qual é a ordem de \\(A_{%d}\\)?", n, n, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: \\(|S_{%d}| = %d! = %d\\).\n"+
				"Subobjetivo 2: \\(A_{%d}\\) é o núcleo do homomorfismo de sinal, então tem metade dos elementos de \\(S_{%d}\\).\n"+
				"Subobjetivo 3: Calcule: \\(\\frac{%d}{2} = %d\\).", n, n, fact, n, n, fact, ans),
		}
	}
}

// ----- 15. polynomial ring -----

type polynomialRingGen struct{}

func (g *polynomialRingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return polynomialRingsProblem()
}

// ----- 16. group action -----

type groupActionGen struct{}

func (g *groupActionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	easy := []entry{
		{"Uma ação de grupo de G sobre X particiona X em órbitas? (sim/não)", "sim", "As órbitas são classes de equivalência sob x~y se, e somente se, gx=y para algum g."},
		{"O teorema órbita-estabilizador dá |G| = |Orb(x)|·|Stab(x)|? (sim/não)", "sim", "A bijeção G/Stab(x) ≅ Orb(x) fornece a fórmula."},
		{"A ação de S_n sobre {1..n} é transitiva? (sim/não)", "sim", "Qualquer i pode ser levado a qualquer j por uma permutação."},
		{"A ação trivial tem todas as órbitas de tamanho 1? (sim/não)", "sim", "gx=x para todo g dá órbitas {x}."},
		{"Órbitas diferentes de uma mesma ação sempre têm o mesmo tamanho? (sim/não)", "não", "Os tamanhos das órbitas dividem |G|, mas variam: pontos fixos têm tamanho 1, outros são maiores."},
	}
	hard := []entry{
		{"A ação por conjugação de G sobre si mesmo tem órbitas = classes de conjugação? (sim/não)", "sim", "As órbitas gxg^{-1} são classes de conjugação."},
		{"O lema de Burnside |X/G| = (1/|G|)∑_g|Fix(g)| é verdadeiro? (sim/não)", "sim", "Conta órbitas calculando a média dos pontos fixos."},
		{"A ação de D_4 sobre os vértices do quadrado tem órbita de tamanho 4? (sim/não)", "sim", "Todos os 4 vértices são equivalentes sob as simetrias diedrais."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	if rand.Intn(3) == 0 {
		// production: orbit-stabilizer arithmetic (unique answers).
		type orbEntry struct {
			question string
			answer   string
			reason   string
		}
		orbTable := []orbEntry{
			{"G age transitivamente sobre 5 pontos e |Stab(x)|=3. Qual é |G|? (digite um número)", "15", "Órbita-estabilizador: |G| = 5·3 = 15."},
			{"D_4 age sobre os 4 vértices em uma órbita. Se |Stab|=2, qual é |D_4|? (digite um número)", "8", "Órbita-estabilizador: 4·2 = 8."},
			{"S_3 age sobre {1,2,3} transitivamente. O estabilizador de 3 tem ordem 2. Qual é |S_3|? (digite um número)", "6", "Órbita-estabilizador: 3·2 = 6."},
		}
		o := orbTable[rand.Intn(len(orbTable))]
		return generator.Problem{Question: o.question, Answer: o.answer, Explanation: o.reason}
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}

// ----- 17. sylow -----

// ----- 17. sylow -----

type sylowGen struct{}

func (g *sylowGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q string
		a string
		e string
	}
	easy := []entry{
		{"Um grupo de ordem 12=2^2·3 tem um 2-subgrupo de Sylow de ordem 4? (sim/não)", "sim", "Existência de Sylow: subgrupo de ordem p^k onde p^k||G|."},
		{"n_p ≡ 1 mod p para p-subgrupos de Sylow? (sim/não)", "sim", "Condição de congruência: número de p-subgrupos de Sylow ≡1 mod p."},
		{"Sylow garante que n_p divide |G|? (sim/não)", "sim", "n_p divide |G|/p^k."},
	}
	hard := []entry{
		{"Se |G|=12, n_3 deve dividir 4 e ≡1 mod 3, então n_3∈{1,4}? (sim/não)", "sim", "n_3 divide 4 e ≡1 mod 3."},
		{"Um grupo de ordem 15=3·5 tem um 5-subgrupo de Sylow normal? (sim/não)", "sim", "n_5 divide 3 e ≡1 mod5 → n_5=1."},
		{"Se n_p=1, o p-subgrupo de Sylow é normal? (sim/não)", "sim", "Sylow único é característico, logo normal."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	if rand.Intn(3) == 0 {
		// production: pin down n_p from the divisibility + congruence constraints.
		type sylEntry struct {
			question string
			answer   string
			reason   string
		}
		sylTable := []sylEntry{
			{"|G|=15=3·5. n_5 divide 3 e é 1 mod 5. Qual é n_5? (digite um número)", "1", "Divisores de 3: 1, 3. Apenas 1 é 1 mod 5."},
			{"|G|=21=3·7. n_7 divide 3 e é 1 mod 7. Qual é n_7? (digite um número)", "1", "Divisores de 3: 1, 3. Apenas 1 é 1 mod 7."},
			{"|G|=12. n_3 divide 4 e é 1 mod 3. Quantos valores n_3 pode assumir? (digite um número)", "2", "n_3 ∈ {1, 4}: duas possibilidades."},
		}
		s := sylTable[rand.Intn(len(sylTable))]
		return generator.Problem{Question: s.question, Answer: s.answer, Explanation: s.reason}
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

// ----- 18. UFD -----

type ufdGen struct{}

func (g *ufdGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return ufdProblem()
}

// ----- 19. field extension -----

// ----- 20. Galois -----

type localizationGen struct{}

func (g *localizationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return localizationProblem()
}

type finiteFieldGen struct{}

func (g *finiteFieldGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		q string
		a string
		e string
	}
	easy := []entry{
		{"F_p é corpo com p primo? (sim/não)", "sim", "Z/pZ é corpo se, e somente se, p é primo."},
		{"O corpo finito F_{p^n} tem p^n elementos? (sim/não)", "sim", "Extensão de grau n sobre F_p."},
		{"O grupo multiplicativo de um corpo finito é cíclico? (sim/não)", "sim", "F_{p^n}^× cíclico."},
	}
	hard := []entry{
		{"Existe um corpo com 4 elementos? (sim/não)", "sim", "F_4 = F_2[x]/(x^2+x+1)."},
		{"Existe um corpo com 6 elementos? (sim/não)", "não", "A ordem deve ser potência de primo."},
		{"O Frobenius x→x^p dá um automorfismo de F_{p^n}? (sim/não)", "sim", "Frobenius."},
	}
	pool := easy
	if scale > 3 {
		pool = append(easy, hard...)
	}
	if rand.Intn(3) == 0 {
		// production: orders and degrees in finite fields (unique answers).
		type finEntry struct {
			question string
			answer   string
			reason   string
		}
		finTable := []finEntry{
			{"Quantos elementos F_8 tem? (digite um número)", "8", "F_8 tem grau 3 sobre F_2: 2^3 = 8."},
			{"F_4^× é cíclico. Qual é a sua ordem? (digite um número)", "3", "4-1 = 3 elementos não nulos."},
			{"Um corpo de ordem 9 tem grau n sobre F_3. Qual é n? (digite um número)", "2", "9 = 3^2, então n = 2."},
		}
		v := finTable[rand.Intn(len(finTable))]
		return generator.Problem{Question: v.question, Answer: v.answer, Explanation: v.reason}
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.q, Answer: e.a, Explanation: e.e}
}

type nilpotentGen struct{}

func (g *nilpotentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return nilpotentGroupsProblem()
}

type solvableGen struct{}

func (g *solvableGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return solvableGroupsProblem()
}

type freeGroupGen struct{}

func (g *freeGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return freeGroupsProblem()
}

type noetherianGen struct{}

func (g *noetherianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return noetherianRingsProblem()
}

type commutatorGen struct{}

func (g *commutatorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	switch rand.Intn(6) {
	case 0:
		// [S_n, S_n] = A_n, so the derived subgroup has order n!/2.
		n := 3 + rand.Intn(4) // 3 to 6
		fact := 1
		for i := 2; i <= n; i++ {
			fact *= i
		}
		ans := fact / 2
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem do subgrupo dos comutadores \\([S_{%d}, S_{%d}]\\)?", n, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: O subgrupo derivado de \\(S_n\\) é \\(A_n\\) para \\(n \\ge 3\\).\n"+
				"Subobjetivo 2: Substitua \\(|S_{%d}| = %d! = %d\\).\n"+
				"Subobjetivo 3: Calcule: \\(|A_{%d}| = \\frac{%d}{2} = %d\\).", n, n, fact, n, fact, ans),
		}
	case 1:
		// Dihedral group commutator subgroup [D_{2k}, D_{2k}] = <r^2> has order k.
		// Use even n = 2k with k in [3, 9] so the answer k is never printed in the stem.
		k := mathutil.ScaleInt(ctx.Difficulty, 3, 9)
		n := 2 * k
		ans := k
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem do subgrupo dos comutadores \\([D_{%d}, D_{%d}]\\) do grupo diedral \\(D_{%d}\\)?", n, n, n),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: No grupo diedral \\(D_n\\) das simetrias de um \\(n\\)-ágono regular, o subgrupo dos comutadores é gerado pelo quadrado da rotação: \\([D_n, D_n] = \\langle r^2 \\rangle\\).\n"+
				"Subobjetivo 2: A rotação \\(r\\) tem ordem %d. Como \\(n = 2(%d)\\) é par, a ordem de \\(r^2\\) é \\(\\frac{%d}{2} = %d\\).\n"+
				"Meta 3: Calcule: %d.", n, k, n, k, ans),
		}
	case 2:
		// Order of the abelianization G / [G, G] given |G| and |[G, G]|
		derOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 6)
		abOrder := mathutil.ScaleInt(ctx.Difficulty, 2, 8)
		gOrder := derOrder * abOrder
		return generator.Problem{
			Question: fmt.Sprintf("Um grupo finito \\(G\\) de ordem %d tem subgrupo dos comutadores \\([G, G]\\) de ordem %d. Encontre a ordem da abelianização \\(G / [G, G]\\).", gOrder, derOrder),
			Answer:   fmt.Sprintf("%d", abOrder),
			Explanation: fmt.Sprintf("Subobjetivo 1: A abelianização é \\(G / [G, G]\\).\n"+
				"Subobjetivo 2: Pelo Teorema de Lagrange, \\(|G / [G, G]| = \\frac{|G|}{|[G, G]|} = \\frac{%d}{%d}\\).\n"+
				"Meta 3: Calcule: %d.", gOrder, derOrder, abOrder),
		}
	case 3:
		// Matrix group commutator: [GL_2(F_p), GL_2(F_p)] = SL_2(F_p) of order p(p^2 - 1)
		primes := []int{3, 5}
		p := primes[rand.Intn(len(primes))]
		ans := p * (p*p - 1)
		return generator.Problem{
			Question: fmt.Sprintf("Para o corpo finito \\(\\mathbb{F}_{%d}\\), qual é a ordem do subgrupo dos comutadores \\([\\operatorname{GL}_2(\\mathbb{F}_{%d}), \\operatorname{GL}_2(\\mathbb{F}_{%d})]\\)?", p, p, p),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: O subgrupo dos comutadores do grupo linear geral \\(\\operatorname{GL}_2(\\mathbb{F}_p)\\) é o grupo linear especial \\(\\operatorname{SL}_2(\\mathbb{F}_p)\\) formado pelas matrizes com determinante 1.\n"+
				"Subobjetivo 2: A ordem de \\(\\operatorname{SL}_2(\\mathbb{F}_p)\\) é \\(p(p^2 - 1)\\).\n"+
				"Subobjetivo 3: Calcule para \\(p = %d\\): \\(%d(%d^2 - 1) = %d(%d) = %d\\).", p, p, p, p, p*p-1, ans),
		}
	case 4:
		// Quaternion group Q_8 commutator subgroup has order 2, abelianization has order 4
		sub := rand.Intn(2)
		if sub == 0 {
			return generator.Problem{
				Question: "Qual é a ordem do subgrupo dos comutadores \\([Q_8, Q_8]\\) do grupo dos quatérnios \\(Q_8\\)?",
				Answer:   "2",
				Explanation: "Subobjetivo 1: No grupo dos quatérnios \\(Q_8\\), o comutador de dois elementos quaisquer que não comutam é \\([i, j] = i j i^{-1} j^{-1} = -1\\).\n" +
					"Subobjetivo 2: O subgrupo dos comutadores é o centro \\(Z(Q_8) = \\{1, -1\\}\\).\n" +
					"Subobjetivo 3: Calcule: a ordem é 2.",
			}
		} else {
			return generator.Problem{
				Question: "Qual é a ordem da abelianização \\(Q_8 / [Q_8, Q_8]\\) do grupo dos quatérnios \\(Q_8\\)?",
				Answer:   "4",
				Explanation: "Subobjetivo 1: A abelianização é o quociente \\(Q_8 / [Q_8, Q_8]\\).\n" +
					"Subobjetivo 2: O grupo dos quatérnios tem ordem 8 e seu subgrupo dos comutadores tem ordem 2.\n" +
					"Subobjetivo 3: Calcule: \\(\\frac{8}{2} = 4\\) (isomorfo ao grupo de Klein \\(V_4\\)).",
			}
		}
	default:
		// (S_n x Z_m)^ab = Z_2 x Z_m, of order 2m.
		m := mathutil.ScaleInt(ctx.Difficulty, 2, 9)
		ans := 2 * m
		return generator.Problem{
			Question: fmt.Sprintf("Qual é a ordem da abelianização de \\(S_3 \\times \\mathbb{Z}_{%d}\\)?", m),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Subobjetivo 1: A abelianização de um produto é o produto das abelianizações, e \\(S_3^{ab} \\cong \\mathbb{Z}_2\\).\n"+
				"Subobjetivo 2: A abelianização é \\(\\mathbb{Z}_2 \\times \\mathbb{Z}_{%d}\\), que tem \\(2 \\cdot %d\\) elementos.\n"+
				"Meta 3: Calcule: %d.", m, m, ans),
		}
	}
}

// ----- symmetric group -----

type symmetricGroupGen struct{}

func (g *symmetricGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	tableEasy := []entry{
		{"Qual é a ordem de S_3? (digite um número)", "6", "3! = 6 permutações."},
		{"Qual é a ordem de S_4? (digite um número)", "24", "4! = 24."},
		{"Qual é a ordem de (1 2 3) em S_3? (digite um número)", "3", "Ciclos de comprimento 3 têm ordem 3."},
		{"S_3 é abeliano? (sim/não)", "não", "σ∘τ ≠ τ∘σ em geral: (1 3) vs (2 3)."},
		{"Toda permutação se decompõe em ciclos disjuntos? (sim/não)", "sim", "Siga as órbitas até que se fechem; a decomposição é única a menos da ordem."},
	}
	tableHard := []entry{
		{"Qual é |A_4|? (digite um número)", "12", "Índice 2 em S_4: 24/2 = 12."},
		{"Quantas classes de conjugação S_4 possui? (digite um número)", "5", "Cinco partições de 4: identidade, transposições, transposições duplas, 3-ciclos, 4-ciclos."},
		{"S_n é não abeliano para n≥3? (sim/não)", "sim", "Incorpore o par S_3 que fixa 4..n."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}

// ----- dihedral group -----

type dihedralGroupGen struct{}

func (g *dihedralGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*4)
	type entry struct {
		question string
		answer   string
		reason   string
	}
	tableEasy := []entry{
		{"Qual é a ordem de D_3? (digite um número)", "6", "3 rotações + 3 reflexões; D_3 ≅ S_3."},
		{"Qual é a ordem de D_4? (digite um número)", "8", "4 rotações + 4 reflexões."},
		{"Em D_5, qual é a ordem da rotação r? (digite um número)", "5", "As rotações formam um subgrupo cíclico de ordem n."},
		{"D_3 é isomorfo a S_3? (sim/não)", "sim", "Ambos de ordem 6 com a mesma estrutura: rotações como 3-ciclos, reflexões como transposições."},
		{"Todas as reflexões em D_n têm ordem 2? (sim/não)", "sim", "Cada reflexão é uma involução."},
		{"D_4 é abeliano? (sim/não)", "não", "Rotações e reflexões não comutam: sr = r^-1 s."},
	}
	tableHard := []entry{
		{"Quantos elementos centrais D_4 possui? (digite um número)", "2", "A identidade mais a meia-volta r^2."},
		{"Quantos subgrupos D_6 possui? (digite um número)", "16", "τ(6) + σ(6) = 4 + 12."},
		{"Em D_n, srs é igual a qual expressão de potência? (digite como r^-1)", "r^-1", "Mover uma rotação através de uma reflexão a inverte."},
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	e := pool[rand.Intn(len(pool))]
	return generator.Problem{Question: e.question, Answer: e.answer, Explanation: e.reason}
}
