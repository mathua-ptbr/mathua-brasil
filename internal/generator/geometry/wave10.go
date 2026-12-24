package geometry

// Wave 10 geometry: altitudes, the power of a point and the section formula.
// The three families of each concept share fact keys so a single authored
// solution schema resolves for every branch.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave10(reg *generator.Registry) {
	reg.Register("geo.triangle.altitude", &w10AltitudeGen{})
	reg.Register("geo.circle.power_point", &w10PowerPointGen{})
	reg.Register("geo.coord.section", &w10SectionGen{})
	registerWave10Rest(reg)
}

func w10GP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10GI(m map[string]string, k string, v int) {
	m[k] = strconv.Itoa(v)
}

func w10GOrd(ctx generator.GeneratorContext) int {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	return o
}

// ---------------------------------------------------------------------------
// 1. Altitudes of a triangle
// ---------------------------------------------------------------------------

type w10AltitudeGen struct{}

func (g *w10AltitudeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	base := 2 * (2 + rand.Intn(9))
	height := 2 + rand.Intn(15)
	area := base * height / 2
	facts := map[string]string{}
	w10GI(facts, "base", base)
	w10GI(facts, "height", height)
	w10GI(facts, "area", area)
	switch o {
	case 1:
		w10GI(facts, "offset", 0)
		w10GI(facts, "distance", base)
		return w10GP(o,
			fmt.Sprintf("Um triângulo tem área %d e base %d. Qual é a sua altura em relação a essa base?", area, base),
			strconv.Itoa(height),
			fmt.Sprintf("Use A = bh/2. Então h = 2A/b = 2(%d)/%d = %d.", area, base, height),
			facts)
	case 2:
		w10GI(facts, "offset", 0)
		w10GI(facts, "distance", base)
		return w10GP(o,
			fmt.Sprintf("Um triângulo tem base %d e altura %d. Qual é a sua área?", base, height),
			strconv.Itoa(area),
			fmt.Sprintf("A = bh/2 = (%d)(%d)/2 = %d.", base, height, area),
			facts)
	default:
		offset := 1 + rand.Intn(8)
		distance := base + offset
		w10GI(facts, "offset", offset)
		w10GI(facts, "distance", distance)
		return w10GP(o,
			fmt.Sprintf("Uma altura em relação à reta que contém a base de um triângulo é traçada a partir de um vértice obtuso. A base mede %d e o pé da altura está %d unidades além da extremidade mais próxima. Qual é a distância do pé da altura à extremidade mais distante?", base, offset),
			strconv.Itoa(distance),
			fmt.Sprintf("O pé da altura está fora da base, então a distância é a base mais o prolongamento: %d + %d = %d.", base, offset, distance),
			facts)
	}
}

// ---------------------------------------------------------------------------
// 2. Power of a point
// ---------------------------------------------------------------------------

type w10PowerPointGen struct{}

func (g *w10PowerPointGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	facts := map[string]string{}
	switch o {
	case 1:
		for {
			a := 2 + rand.Intn(7)
			b := 3 + rand.Intn(9)
			divisors := make([]int, 0, 4)
			for k := 1; k <= b; k++ {
				if b%k == 0 {
					divisors = append(divisors, k)
				}
			}
			k := divisors[rand.Intn(len(divisors))]
			c := a * k
			d := b / k
			if c == d {
				continue
			}
			product := a * b
			w10GI(facts, "product", product)
			w10GI(facts, "a", a)
			w10GI(facts, "b", b)
			w10GI(facts, "c", c)
			w10GI(facts, "d", d)
			facts["kind"] = "chord"
			return w10GP(o,
				fmt.Sprintf("Duas cordas se intersectam dentro de uma circunferência. Uma corda é dividida em segmentos %d e %d. A outra é dividida em segmentos %d e x. Qual é o valor de x?", a, b, c),
				strconv.Itoa(d),
				fmt.Sprintf("Cordas que se intersectam dão %d x %d = %d x x, então x = %d/%d = %d.", a, b, c, product, c, d),
				facts)
		}
	case 2:
		m := 2 + rand.Intn(6)
		n := m + 1 + rand.Intn(6)
		e := m * m
		total := n * n
		tangent := m * n
		product := e * total
		w10GI(facts, "product", product)
		w10GI(facts, "e", e)
		w10GI(facts, "total", total)
		w10GI(facts, "tangent", tangent)
		facts["kind"] = "tangent"
		return w10GP(o,
			fmt.Sprintf("Uma reta tangente e uma secante são traçadas a partir do mesmo ponto externo. A secante tem parte externa %d e comprimento total %d. Qual é o comprimento da tangente?", e, total),
			strconv.Itoa(tangent),
			fmt.Sprintf("O comprimento da tangente t satisfaz t^2 = %d x %d = %d, então t = %d.", e, total, product, tangent),
			facts)
	default:
		for tries := 0; tries < 100; tries++ {
			e1 := 2 + rand.Intn(6)
			total1 := e1 + 2 + rand.Intn(8)
			e2 := 2 + rand.Intn(6)
			product := e1 * total1
			if product%e2 != 0 {
				continue
			}
			total2 := product / e2
			internal2 := total2 - e2
			if internal2 <= 0 || internal2 == total1-e1 {
				continue
			}
			w10GI(facts, "product", product)
			facts["kind"] = "secant"
			w10GI(facts, "e1", e1)
			w10GI(facts, "total1", total1)
			w10GI(facts, "e2", e2)
			w10GI(facts, "internal2", internal2)
			return w10GP(o,
				fmt.Sprintf("Duas secantes são traçadas a partir do mesmo ponto externo. A primeira tem parte externa %d e comprimento total %d. A segunda tem parte externa %d e comprimento total %d. Qual é a parte interna da segunda secante?", e1, total1, e2, total2),
				strconv.Itoa(internal2),
				fmt.Sprintf("Potências iguais dão %d x %d = %d x %d = %d. A parte interna da segunda secante é %d - %d = %d.", e1, total1, e2, total2, product, total2, e2, internal2),
				facts)
		}
		// Fixed fallback with different internal lengths.
		e1, total1, e2, total2 := 3, 9, 2, 12
		product := e1 * total1
		internal2 := total2 - e2
		w10GI(facts, "product", product)
		facts["kind"] = "secant"
		w10GI(facts, "e1", e1)
		w10GI(facts, "total1", total1)
		w10GI(facts, "e2", e2)
		w10GI(facts, "internal2", internal2)
		return w10GP(o,
			fmt.Sprintf("Duas secantes são traçadas a partir do mesmo ponto externo. A primeira tem parte externa %d e comprimento total %d. A segunda tem parte externa %d e comprimento total %d. Qual é a parte interna da segunda secante?", e1, total1, e2, total2),
			strconv.Itoa(internal2),
			fmt.Sprintf("Potências iguais dão %d x %d = %d x %d = %d. A parte interna da segunda secante é %d - %d = %d.", e1, total1, e2, total2, product, total2, e2, internal2),
			facts)
	}
}

// ---------------------------------------------------------------------------
// 3. The section formula
// ---------------------------------------------------------------------------

type w10SectionGen struct{}

func w10GSectionPoint(ax, ay, m, n, dx, dy int) (int, int) {
	return ax + m*dx, ay + m*dy
}

func w10GSectionPair(p, q int) string {
	return fmt.Sprintf("(%d, %d)", p, q)
}

func w10GSectionPartWord(n int) string {
	if n == 1 {
		return "part"
	}
	return "parts"
}

func (g *w10SectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	m, n := 1, 1
	if o == 2 {
		m, n = 1, 1
	} else {
		pairs := [][2]int{{1, 2}, {1, 3}, {2, 1}, {2, 3}, {3, 1}, {3, 2}}
		pair := pairs[rand.Intn(len(pairs))]
		m, n = pair[0], pair[1]
	}
	ax := -8 + rand.Intn(17)
	ay := -8 + rand.Intn(17)
	dx := -4 + rand.Intn(9)
	dy := -4 + rand.Intn(9)
	if dx == 0 && dy == 0 {
		dx = 1
	}
	bx := ax + (m+n)*dx
	by := ay + (m+n)*dy
	px, py := w10GSectionPoint(ax, ay, m, n, dx, dy)
	answerPoint := w10GSectionPair(px, py)
	facts := map[string]string{}
	w10GI(facts, "ax", ax)
	w10GI(facts, "ay", ay)
	w10GI(facts, "bx", bx)
	w10GI(facts, "by", by)
	w10GI(facts, "px", px)
	w10GI(facts, "py", py)
	w10GI(facts, "m", m)
	w10GI(facts, "n", n)
	switch o {
	case 1:
		return w10GP(o,
			fmt.Sprintf("O ponto P divide o segmento AB na razão %d:%d, com A = %s e B = %s. Quais são as coordenadas de P?", m, n, w10GSectionPair(ax, ay), w10GSectionPair(bx, by)),
			answerPoint,
			fmt.Sprintf("A fórmula da secção dá P = ((n x1 + m x2)/(m+n), (n y1 + m y2)/(m+n)) = %s.", answerPoint),
			facts)
	case 2:
		return w10GP(o,
			fmt.Sprintf("Encontre o ponto médio do segmento que une %s e %s.", w10GSectionPair(ax, ay), w10GSectionPair(bx, by)),
			answerPoint,
			fmt.Sprintf("O ponto médio é ((%d+%d)/2, (%d+%d)/2) = %s.", ax, bx, ay, by, answerPoint),
			facts)
	default:
		answerPoint = w10GSectionPair(bx, by)
		return w10GP(o,
			fmt.Sprintf("O ponto P = %s divide o segmento AB na razão %d:%d de A para B. Se A = %s, quais são as coordenadas de B?", w10GSectionPair(px, py), m, n, w10GSectionPair(ax, ay)),
			answerPoint,
			fmt.Sprintf("Da fórmula da secção, P - A = %d %s do vetor AB. Uma parte é (%d, %d), então B = P + %d %s = %s.", m, w10GSectionPartWord(m), dx, dy, n, w10GSectionPartWord(n), answerPoint),
			facts)
	}
}
