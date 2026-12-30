// Package optimization generates the Wave 11 Optimization domain. Every
// family computes a number, so no family asks a learner to name a theorem and
// no family has a fixed yes or no answer.
package optimization

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func ordinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return rand.Intn(3) + 1
}

func at(kp int, question string, answer int, explanation string) generator.Problem {
	value := strconv.Itoa(answer)
	return generator.Problem{
		Question:    question,
		Answer:      value,
		Explanation: explanation,
		Facts:       map[string]string{"answer": value},
		KPOrdinal:   kp,
	}
}

func limit(low, high int) int { return low + rand.Intn(high-low+1) }

// ---------------------------------------------------------------------------
// Anatomy of an optimization problem
// ---------------------------------------------------------------------------

type anatomyGen struct{}

func (g *anatomyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b := limit(2, 9), limit(2, 9)
		x, y := limit(1, 6), limit(1, 6)
		answer := a*x*x + b*y
		return at(kp, fmt.Sprintf("Um modelo maximiza f(x, y) = %d x^2 + %d y. Avalie a função objetivo em (x, y) = (%d, %d). (informe um número)", a, b, x, y), answer,
			fmt.Sprintf("Substitua ambos os valores: %d·%d² + %d·%d = %d.", a, x, b, y, answer))
	case 2:
		a, b := limit(2, 9), limit(2, 9)
		x, y := limit(1, 7), limit(1, 7)
		c := limit(5, 40)
		answer := a*x + b*y
		return at(kp, fmt.Sprintf("Um modelo tem a restrição %d x + %d y ≤ %d. Para o ponto (%d, %d), quanto o lado esquerdo fica abaixo do limite? Use um número negativo quando o ponto viola a restrição. (digite um número)", a, b, c, x, y), c-(a*x+b*y),
			fmt.Sprintf("O lado esquerdo é %d·%d + %d·%d = %d, então a folga é %d - %d = %d.", a, x, b, y, answer, c, answer, c-answer))
	default:
		a, b, c := limit(2, 8), limit(2, 8), limit(1, 9)
		x, y, z := limit(1, 5), limit(1, 5), limit(1, 5)
		answer := a*x + b*y + c*z
		return at(kp, fmt.Sprintf("Um plano de produção escolhe x, y e z para maximizar %d x + %d y + %d z. Calcule o valor da função objetivo em (%d, %d, %d). (digite um número)", a, b, c, x, y, z), answer,
			fmt.Sprintf("Cada coeficiente multiplica sua própria variável: %d·%d + %d·%d + %d·%d = %d.", a, x, b, y, c, z, answer))
	}
}

// ---------------------------------------------------------------------------
// Feasible and infeasible sets
// ---------------------------------------------------------------------------

type feasibleSetGen struct{}

func (g *feasibleSetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b := limit(2, 9), limit(2, 9)
		x, y := limit(1, 8), limit(1, 8)
		c := limit(10, 60)
		return at(kp, fmt.Sprintf("Teste o ponto (%d, %d) contra a única restrição %d x + %d y ≤ %d calculando a folga. (digite um número)", x, y, a, b, c), c-(a*x+b*y),
			fmt.Sprintf("A folga é %d - (%d·%d + %d·%d) = %d. Uma folga negativa significa que o ponto é inviável.", c, a, x, b, y, c-a*x-b*y))
	case 2:
		low := limit(1, 10)
		width := limit(4, 30)
		return at(kp, fmt.Sprintf("Um conjunto viável em uma variável é definido por 2x ≥ %d e 2x ≤ %d. Qual é a largura do intervalo viável em unidades de x? (digite um número)", 2*low, 2*(low+width)), width,
			fmt.Sprintf("Divida ambos os limites por 2: o intervalo é [%d, %d], cuja largura é %d.", low, low+width, width))
	default:
		a, b := limit(2, 9), limit(10, 60)
		return at(kp, fmt.Sprintf("Um conjunto viável é x ≥ 0 e %d x ≤ %d com x um número inteiro. Quantos valores inteiros de x são viáveis? (digite um número)", a, b), b/a+1,
			fmt.Sprintf("O maior inteiro viável é ⌊%d / %d⌋ = %d, e x = 0 é permitido, então há %d valores.", b, a, b/a, b/a+1))
	}
}

// ---------------------------------------------------------------------------
// Local and global minima
// ---------------------------------------------------------------------------

type localGlobalGen struct{}

func (g *localGlobalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		h, a := limit(1, 8), limit(1, 6)
		p, q := limit(1, 10), limit(1, 10)
		diff := a * ((p-h)*(p-h) - (q-h)*(q-h))
		return at(kp, fmt.Sprintf("Para f(x) = %d (x - %d)^2, calcule f(%d) - f(%d). (digite um número)", a, h, p, q), diff,
			fmt.Sprintf("Os quadrados são %d e %d, então a diferença é %d·(%d - %d) = %d.", (p-h)*(p-h), (q-h)*(q-h), a, (p-h)*(p-h), (q-h)*(q-h), diff))
	case 2:
		h, k := limit(1, 9), limit(1, 12)
		answer := k
		return at(kp, fmt.Sprintf("Uma função tem a forma f(x) = 4 (x - %d)^2 + %d. Qual é o valor mínimo global? (digite um número)", h, k), answer,
			fmt.Sprintf("O quadrado nunca é negativo, então o menor valor é a constante %d, atingida em x = %d.", k, h))
	default:
		a, b, c := limit(1, 4), limit(1, 4), limit(1, 4)
		base := limit(1, 6)
		values := []int{a, b, c}
		best := values[0]
		for _, v := range values {
			if v < best {
				best = v
			}
		}
		return at(kp, fmt.Sprintf("Uma função assume os valores %d, %d e %d em três pontos candidatos numerados de 1 a 3. Qual é o menor valor entre eles? (digite um número)", a+base, b+base, c+base), best+base,
			fmt.Sprintf("O menor valor listado é %d, então esse candidato é o melhor dos três.", best+base))
	}
}

// ---------------------------------------------------------------------------
// Convex sets
// ---------------------------------------------------------------------------

type convexSetGen struct{}

func (g *convexSetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		mx, my := limit(2, 12), limit(2, 12)
		dx, dy := limit(1, 6), limit(1, 6)
		x1, y1 := mx-dx, my-dy
		x2, y2 := mx+dx, my+dy
		return at(kp, fmt.Sprintf("Tome a combinação convexa de (%d, %d) e (%d, %d) com peso 0,5 no primeiro ponto. Qual é a soma das duas coordenadas do resultado? (digite um número)", x1, y1, x2, y2), mx+my,
			fmt.Sprintf("O ponto médio é ((%d+%d)/2, (%d+%d)/2) = (%d, %d). A soma de suas coordenadas é %d.", x1, x2, y1, y2, mx, my, mx+my))
	case 2:
		a, b := limit(2, 9), limit(2, 9)
		x, y := limit(1, 8), limit(1, 8)
		return at(kp, fmt.Sprintf("A reta %d x + %d y = c separa um conjunto de um ponto. Para o ponto (%d, %d), qual é o valor do lado esquerdo? (digite um número)", a, b, x, y), a*x+b*y,
			fmt.Sprintf("Substitua o ponto: %d·%d + %d·%d = %d.", a, x, b, y, a*x+b*y))
	default:
		a, b := limit(1, 9), limit(1, 9)
		x, y := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Um conjunto consiste em todos os pontos de um lado de %d x + %d y ≤ 12. Calcule o lado esquerdo em (%d, %d) e informe quanto espaço o ponto tem até a fronteira. (digite um número)", a, b, x, y), 12-(a*x+b*y),
			fmt.Sprintf("A margem é 12 - (%d·%d + %d·%d) = %d. Uma margem não negativa coloca o ponto dentro.", a, x, b, y, 12-a*x-b*y))
	}
}

// ---------------------------------------------------------------------------
// Strict convexity and uniqueness
// ---------------------------------------------------------------------------

type strictConvexityGen struct{}

func (g *strictConvexityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a := limit(2, 40)
		return at(kp, fmt.Sprintf("Uma função duas vezes diferenciável tem segunda derivada constante %d em um intervalo. Qual é sua segunda derivada no ponto médio? (digite um número)", a), a,
			fmt.Sprintf("Uma segunda derivada constante permanece %d em todos os pontos do intervalo, e um valor positivo torna a função estritamente convexa.", a))
	case 2:
		h, k := limit(1, 12), limit(1, 12)
		return at(kp, fmt.Sprintf("Para f(x) = 7 (x - %d)^2 + %d, em qual x ocorre o minimizador único? (digite um número)", h, k), h,
			fmt.Sprintf("O termo ao quadrado é zero apenas em x = %d, e é positivo em todos os outros pontos, então o minimizador é único.", h))
	default:
		a, gap := limit(1, 9), limit(1, 9)
		b := a + 2*gap
		mid := a + gap
		answer := -gap * gap
		return at(kp, fmt.Sprintf("Para f(x) = x^2 no intervalo de %d a %d, calcule f(ponto médio) menos a média dos valores nos extremos. (digite um número)", a, b), answer,
			fmt.Sprintf("O ponto médio é %d, então f(meio) = %d e a média dos extremos é (%d + %d)/2 = %d. A diferença é %d.", mid, mid*mid, a*a, b*b, (a*a+b*b)/2, answer))
	}
}

// ---------------------------------------------------------------------------
// Subgradients
// ---------------------------------------------------------------------------

type subgradientGen struct{}

func (g *subgradientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, x := limit(1, 9), limit(1, 9)
		g := limit(-4, 4)
		margin := g*(x-a) - absInt(x-a)
		return at(kp, fmt.Sprintf("Para f(x) = |x - %d| e o ponto x = %d, teste g = %d calculando g(x - a) - |x - a|. (digite um número)", a, x, g), margin,
			fmt.Sprintf("O teste da reta de suporte é g(x-a) - |x-a| = %d·%d - %d = %d. Um valor não positivo significa que g é um subgradiente válido.", g, x-a, absInt(x-a), margin))
	case 2:
		a, c := limit(1, 9), limit(1, 6)
		return at(kp, fmt.Sprintf("Para f(x) = %d |x - %d|, qual é o maior subgradiente em x = %d? (digite um número)", c, a, a), c,
			fmt.Sprintf("No ponto anguloso o subdiferencial é o intervalo [-%d, %d], então o maior elemento é %d.", c, c, c))
	default:
		a := limit(1, 10)
		x := a + limit(1, 8)
		return at(kp, fmt.Sprintf("Para f(x) = |x - %d| no ponto x = %d, a reta de suporte tem inclinação 1. Qual é seu intercepto, f(x) - 1·x? (digite um número)", a, x), absInt(x-a)-x,
			fmt.Sprintf("O valor é %d e o intercepto é %d - %d = %d.", absInt(x-a), absInt(x-a), x, absInt(x-a)-x))
	}
}

// ---------------------------------------------------------------------------
// Epigraphs and sublevel sets
// ---------------------------------------------------------------------------

type epigraphGen struct{}

func (g *epigraphGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		x, t := limit(-5, 5), limit(-5, 15)
		return at(kp, fmt.Sprintf("Para f(x) = x^2, a que altura acima do gráfico está o ponto (%d, %d)? Calcule t - x^2. (digite um número)", x, t), t-x*x,
			fmt.Sprintf("Em x = %d o valor do gráfico é %d, então t - f(x) = %d. Um resultado não negativo coloca o ponto no epígrafo.", x, x*x, t-x*x))
	case 2:
		r := limit(4, 100)
		answer := 0
		for (answer+1)*(answer+1) <= r {
			answer++
		}
		return at(kp, fmt.Sprintf("O conjunto de subnível é x^2 ≤ %d. Qual é o maior número inteiro x nele? (digite um número)", r), answer,
			fmt.Sprintf("O maior quadrado que não excede %d é %d·%d, então o maior x inteiro é %d.", r, answer, answer, answer))
	default:
		a, b := limit(2, 9), limit(2, 9)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 + %d x, calcule a segunda diferença f(1) + f(-1) - 2 f(0). (digite um número)", a, b), 2*a,
			fmt.Sprintf("f(1) + f(-1) = %d + %d e 2 f(0) = 0, então a segunda diferença é %d.", a+b, a-b, 2*a))
	}
}

// ---------------------------------------------------------------------------
// Coercivity and existence
// ---------------------------------------------------------------------------

type coercivityGen struct{}

func (g *coercivityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a := limit(2, 40)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 + 3x - 7, qual é o limite de f(x)/x^2 quando |x| cresce sem limite? (digite um número)", a), a,
			fmt.Sprintf("Dividindo por x^2 resta %d + 3/x - 7/x^2, cujo limite é %d. Um limite positivo confirma a coercividade.", a, a))
	case 2:
		a, c := limit(1, 6), limit(1, 10)
		h := limit(1, 8)
		answer := c
		return at(kp, fmt.Sprintf("Para f(x) = %d (x - %d)^2 + %d, qual é o valor mínimo? (digite um número)", a, h, c), answer,
			fmt.Sprintf("O quadrado se anula em x = %d e é positivo nos demais pontos, então o mínimo é %d.", h, c))
	default:
		a, k, m := limit(1, 6), limit(1, 10), limit(1, 30)
		x := 0
		for a*x*x+k <= m {
			x++
		}
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 + %d com x ≥ 0, qual é o menor x inteiro para o qual f(x) supera %d? (digite um número)", a, k, m), x,
			fmt.Sprintf("O menor x com %d x^2 + %d > %d é %d.", a, k, m, x))
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// ---------------------------------------------------------------------------
// First-order optimality
// ---------------------------------------------------------------------------

type firstOrderGen struct{}

func (g *firstOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b := limit(1, 9), limit(1, 9)
		x, y := limit(1, 6), limit(1, 6)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d y^2, qual é a primeira componente do gradiente em (%d, %d)? (digite um número)", a, b, x, y), 2*a*x,
			fmt.Sprintf("A derivada parcial em x é %d x, que em x = %d vale %d.", 2*a, x, 2*a*x))
	case 2:
		a, k := limit(1, 8), limit(1, 10)
		b := 2 * a * k
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 - %d x, em qual x o gradiente se anula? (digite um número)", a, b), k,
			fmt.Sprintf("Igualando %d x - %d = 0 obtém-se x = %d.", 2*a, b, k))
	default:
		gx, gy := limit(-6, 6), limit(-6, 6)
		dx, dy := limit(-4, 4), limit(-4, 4)
		return at(kp, fmt.Sprintf("Em um ponto o gradiente é (%d, %d). Para a direção (%d, %d), qual é a derivada direcional? (digite um número)", gx, gy, dx, dy), gx*dx+gy*dy,
			fmt.Sprintf("A derivada direcional é o produto escalar %d·%d + %d·%d = %d. Um valor negativo significa que a direção desce.", gx, dx, gy, dy, gx*dx+gy*dy))
	}
}

// ---------------------------------------------------------------------------
// Second-order optimality and saddle points
// ---------------------------------------------------------------------------

type secondOrderGen struct{}

func (g *secondOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d y^2, qual é a entrada do hessiano na linha x e coluna x em qualquer ponto? (digite um número)", a, b), 2*a,
			fmt.Sprintf("A segunda derivada parcial em x é %d, então essa entrada do hessiano é %d em todo lugar.", 2*a, 2*a))
	case 2:
		a, b := limit(1, 9), limit(1, 9)
		det := 4 * a * b
		return at(kp, fmt.Sprintf("Em um ponto estacionário de f(x, y) = %d x^2 + %d y^2, calcule o determinante do hessiano. (digite um número)", a, b), det,
			fmt.Sprintf("O hessiano é diagonal com entradas %d e %d, então seu determinante é %d.", 2*a, 2*b, det))
	default:
		a, b, x, y := limit(1, 6), limit(1, 6), limit(1, 5), limit(1, 5)
		answer := a*x*x - b*y*y
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 - %d y^2, avalie f no ponto (%d, %d). (digite um número)", a, b, x, y), answer,
			fmt.Sprintf("Substitua ambas as coordenadas: %d·%d² - %d·%d² = %d. O hessiano tem um autovalor positivo e um negativo, então a origem é um ponto de sela.", a, x, b, y, answer))
	}
}

func Register(reg *generator.Registry) {
	registerFoundations(reg)
	registerUnconstrained(reg)
	registerConvex(reg)
	registerConstrained(reg)
	registerDiscrete(reg)
	registerWave12(reg)
	registerWave13(reg)
	registerWave14(reg)
}

func registerFoundations(reg *generator.Registry) {
	reg.Register("optim.problem.anatomy", &anatomyGen{})
	reg.Register("optim.feasible.set", &feasibleSetGen{})
	reg.Register("optim.local_global", &localGlobalGen{})
	reg.Register("optim.convex_set", &convexSetGen{})
	reg.Register("optim.strict_convexity", &strictConvexityGen{})
	reg.Register("optim.subgradient", &subgradientGen{})
	reg.Register("optim.epigraph", &epigraphGen{})
	reg.Register("optim.coercivity", &coercivityGen{})
	reg.Register("optim.first_order", &firstOrderGen{})
	reg.Register("optim.second_order", &secondOrderGen{})
}
