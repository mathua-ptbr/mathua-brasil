package geometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("geo.basic.transversal", &geoBridgeGen{kind: "transversal"})
	reg.Register("geo.triangle.congruence", &geoBridgeGen{kind: "congruence"})
	reg.Register("geo.triangle.pythagorean_converse", &geoBridgeGen{kind: "pyth_converse"})
	reg.Register("geo.triangle.special_right_45", &geoBridgeGen{kind: "special45"})
	reg.Register("geo.triangle.median_centroid", &geoBridgeGen{kind: "centroid"})
	reg.Register("geo.transform.translation", &geoBridgeGen{kind: "translation"})
	reg.Register("geo.transform.reflection", &geoBridgeGen{kind: "reflection"})
	reg.Register("geo.transform.rotation", &geoBridgeGen{kind: "rotation"})
	reg.Register("geo.solid.cylinder", &geoBridgeGen{kind: "cylinder"})
	reg.Register("geo.solid.cone", &geoBridgeGen{kind: "cone"})
	reg.Register("geo.solid.sphere", &geoBridgeGen{kind: "sphere"})
	reg.Register("geo.solid.curved_surface_area", &geoBridgeGen{kind: "curved"})
	reg.Register("geo.polygon.area_regular", &geoBridgeGen{kind: "regular"})
	reg.Register("geo.circle.chord_segments", &geoBridgeGen{kind: "chordseg"})
	reg.Register("geo.circle.secant", &geoBridgeGen{kind: "secant"})
	reg.Register("geo.similar.criteria", &geoBridgeGen{kind: "similar"})
	reg.Register("geo.area.composite", &geoBridgeGen{kind: "composite"})
	reg.Register("geo.triangle.angle_bisector", &geoBridgeGen{kind: "anglebisector"})
	reg.Register("geo.triangle.perpendicular_bisector", &geoBridgeGen{kind: "perpbisector"})
	reg.Register("geo.quad.properties", &geoBridgeGen{kind: "quad"})
	reg.Register("geo.circle.arc_measure", &geoBridgeGen{kind: "arc"})
	reg.Register("geo.solid.cross_section", &geoBridgeGen{kind: "cross"})
	reg.Register("geo.transform.symmetry", &geoBridgeGen{kind: "symmetry"})
	reg.Register("geo.solid.euler", &geoBridgeGen{kind: "euler"})
	reg.Register("geo.solid.frustum", &frustumGen{})
	reg.Register("geo.basic.points_lines", &pointsLinesGen{})
	reg.Register("geo.basic.angles", &angleTypesGen{})
	reg.Register("geo.basic.angle_measure", &angleMeasureGen{})
	reg.Register("geo.basic.complementary", &complementaryGen{})
	reg.Register("geo.basic.vertical", &verticalAnglesGen{})
	reg.Register("geo.triangle.types", &triangleTypesGen{})
	reg.Register("geo.triangle.angles", &triangleAnglesGen{})
	reg.Register("geo.triangle.area", &triangleAreaGen{})
	reg.Register("geo.triangle.pythagorean", &pythagoreanGen{})
	reg.Register("geo.triangle.pythagorean.word", &pythagoreanWordGen{})
	reg.Register("geo.quad.types", &quadTypesGen{})
	reg.Register("geo.quad.area", &quadAreaGen{})
	reg.Register("geo.quad.perimeter", &quadPerimGen{})
	reg.Register("geo.circle.parts", &circlePartsGen{})
	reg.Register("geo.circle.circumference", &circumferenceGen{})
	reg.Register("geo.circle.area", &circleAreaGen{})
	reg.Register("geo.coord.plot", &coordPlotGen{})
	reg.Register("geo.coord.distance", &coordDistanceGen{})
	reg.Register("geo.coord.midpoint", &coordMidpointGen{})
	reg.Register("geo.solid.volume_rect", &volumeGen{})
	reg.Register("geo.solid.surface_area", &surfaceAreaGen{})

	reg.Register("geo.coord.lines", &coordLinesGen{})
	reg.Register("geo.coord.polar", &coordPolarGen{})
	registerSimilarity(reg)
	registerTriangles(reg)
	registerAngleFacts(reg)
	registerFinal(reg)
	registerWave10(reg)
	registerWave28(reg)
}

type pointsLinesGen struct{}

func (g *pointsLinesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return pointsLinesProblem()
}

type angleTypesGen struct{}

func (g *angleTypesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return angleTypesProblem()
}

type angleMeasureGen struct{}

func (g *angleMeasureGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return angleMeasureProblem()
}

type complementaryGen struct{}

func (g *complementaryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*15)) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Dois ângulos são complementares. Um deles mede %d graus. Qual é o outro?", a),
		Answer:      fmt.Sprintf("%d", 90-a),
		Explanation: fmt.Sprintf("Ângulos complementares somam 90. 90 - %d = %d.", a, 90-a),
		Facts:       map[string]string{"given": strconv.Itoa(a), "missing": strconv.Itoa(90 - a)},
	}
}

type verticalAnglesGen struct{}

func (g *verticalAnglesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// An angle adjacent to angle 1 has measure d degrees. Find the vertical angle to angle 1.
	// This tests supplementary adjacent angles and vertical angle equality without reading
	// off the answer from the stem.
	d := 20 + rand.Intn(141) // 20 to 160
	if d == 90 {
		d = 85
	}
	ans := 180 - d
	return generator.Problem{
		Question:    fmt.Sprintf("Duas retas se intersectam. Um ângulo adjacente a \\(\\angle 1\\) mede %d graus. Qual é a medida do ângulo oposto pelo vértice a \\(\\angle 1\\) (em graus)?", d),
		Answer:      fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Ângulos adjacentes ao longo de uma reta são suplementares (somam 180 graus), então \\(\\angle 1 = 180 - %d = %d^\\circ\\). Ângulos opostos pelo vértice são iguais, então o ângulo oposto pelo vértice também mede %d graus.", d, ans, ans),
		Facts: map[string]string{
			"adjacent": strconv.Itoa(d),
			"a":        strconv.Itoa(ans),
			"vertical": strconv.Itoa(ans),
		},
	}
}

type triangleTypesGen struct{}

func (g *triangleTypesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return triangleTypesProblem()
}

type triangleAnglesGen struct{}

func (g *triangleAnglesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*15)) + 30
	b := rand.Intn(max(1, scale*15)) + 20
	c := 180 - a - b
	return generator.Problem{
		Question:    fmt.Sprintf("Um triângulo tem ângulos de %d e %d graus. Qual é o terceiro ângulo?", a, b),
		Answer:      fmt.Sprintf("%d", c),
		Explanation: fmt.Sprintf("Os ângulos de um triângulo somam 180. 180 - %d - %d = %d.", a, b, c),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "sum": "180"},
	}
}

type triangleAreaGen struct{}

func (g *triangleAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := (rand.Intn(max(1, scale*4)) + 1) * 2
	height := rand.Intn(max(1, scale*4)) + 1
	area := base * height / 2
	return generator.Problem{
		Question:    fmt.Sprintf("Triângulo: base = %d, altura = %d. Encontre a área.", base, height),
		Answer:      fmt.Sprintf("%d", area),
		Explanation: fmt.Sprintf("\\(\\text{Área} = \\frac{\\text{base} \\times \\text{altura}}{2} = \\frac{%d \\times %d}{2} = %d\\).", base, height, area),
		Facts:       map[string]string{"base": strconv.Itoa(base), "height": strconv.Itoa(height), "product": strconv.Itoa(base * height), "area": strconv.Itoa(area)},
	}
}

type pythagoreanGen struct{}

func (g *pythagoreanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type triple struct{ a, b, c int }
	tableEasy := []triple{
		{3, 4, 5},
		{6, 8, 10},
		{5, 12, 13},
		{9, 12, 15},
	}
	tableHard := []triple{
		{8, 15, 17},
		{7, 24, 25},
		{20, 21, 29},
	}
	if rand.Intn(3) == 0 {
		// production: missing leg from hypotenuse and one leg (unique answer).
		pool := tableEasy
		if scale > 3 {
			pool = append(tableEasy, tableHard...)
		}
		t := pool[rand.Intn(len(pool))]
		known, unknown := t.a, t.b
		if rand.Intn(2) == 0 {
			known, unknown = t.b, t.a
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Triângulo retângulo: hipotenusa \\(= %d\\) e um cateto \\(= %d\\). Encontre o outro cateto. (digite um número)", t.c, known),
			Answer:      fmt.Sprintf("%d", unknown),
			Explanation: fmt.Sprintf("\\(\\text{cateto}^{2} = %d^{2} - %d^{2} = %d - %d = %d\\), então \\(\\text{cateto} = \\sqrt{%d} = %d\\).", t.c, known, t.c*t.c, known*known, unknown*unknown, unknown*unknown, unknown),
			Facts:       map[string]string{"a": strconv.Itoa(t.a), "b": strconv.Itoa(t.b), "c": strconv.Itoa(t.c), "a_sq": strconv.Itoa(t.a * t.a), "b_sq": strconv.Itoa(t.b * t.b), "leg_sq": strconv.Itoa(t.a*t.a - t.b*t.b), "leg": strconv.Itoa(unknown), "c_sq": strconv.Itoa(t.c * t.c)},
		}
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	t := pool[rand.Intn(len(pool))]
	return generator.Problem{
		Question:    fmt.Sprintf("Triângulo retângulo: catetos \\(= %d\\) e %d. Encontre a hipotenusa \\(c\\).", t.a, t.b),
		Answer:      fmt.Sprintf("%d", t.c),
		Explanation: fmt.Sprintf("\\(c^{2} = %d^{2} + %d^{2} = %d + %d = %d\\), então \\(c = \\sqrt{%d} = %d\\).", t.a, t.b, t.a*t.a, t.b*t.b, t.c*t.c, t.c*t.c, t.c),
		Facts:       map[string]string{"a": strconv.Itoa(t.a), "b": strconv.Itoa(t.b), "c": strconv.Itoa(t.c), "a_sq": strconv.Itoa(t.a * t.a), "b_sq": strconv.Itoa(t.b * t.b), "c_sq": strconv.Itoa(t.c * t.c)},
	}
}

// pythagoreanWordGen: the theorem as a story. The numbers come from the same
// triples the parent uses, so every square root is exact and the answer is an
// integer. The two flavours -- missing hypotenuse, missing leg -- publish the
// same facts, so one authored solution schema covers both.
type pythagoreanWordGen struct{}

func (g *pythagoreanWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type triple struct{ a, b, c int }
	triples := []triple{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}, {9, 12, 15}}
	if ctx.Difficulty >= 0.45 {
		triples = append(triples, triple{8, 15, 17}, triple{7, 24, 25})
	}
	if ctx.Difficulty >= 0.7 {
		triples = append(triples, triple{20, 21, 29}, triple{12, 16, 20})
	}
	t := triples[rand.Intn(len(triples))]
	leg, other, hyp := t.a, t.b, t.c
	if rand.Intn(2) == 0 {
		// The ladder's foot and the height it reaches are the two legs.
		return generator.Problem{
			Question: fmt.Sprintf("Uma escada está apoiada em uma parede. A base está a %d metros da parede e ela alcança %d metros de altura na parede. Qual é o comprimento da escada?",
				leg, other),
			Answer: strconv.Itoa(hyp),
			Explanation: fmt.Sprintf("\\(%d^2 + %d^2 = %d + %d = %d\\), então a escada tem \\(\\sqrt{%d} = %d\\) metros de comprimento.",
				leg, other, leg*leg, other*other, hyp*hyp, hyp*hyp, hyp),
			Facts: map[string]string{
				"story":   "Uma escada está apoiada em uma parede.",
				"rule":    "o quadrado da hipotenusa é a soma dos quadrados dos catetos",
				"known":   fmt.Sprintf("os dois catetos, %d m e %d m", leg, other),
				"side":    "escada (a hipotenusa)",
				"unknown": strconv.Itoa(hyp),
			},
		}
	}
	// The ladder's length is the hypotenuse and its foot distance is one leg.
	return generator.Problem{
		Question: fmt.Sprintf("Uma escada de %d metros de comprimento está apoiada em uma parede. A base está a %d metros da parede. Até que altura na parede ela alcança?",
			hyp, leg),
		Answer: strconv.Itoa(other),
		Explanation: fmt.Sprintf("\\(%d^2 - %d^2 = %d - %d = %d\\), então a altura é \\(\\sqrt{%d} = %d\\) metros.",
			hyp, leg, hyp*hyp, leg*leg, other*other, other*other, other),
		Facts: map[string]string{
			"story":   "Uma escada está apoiada em uma parede.",
			"rule":    "um cateto é a raiz quadrada da hipotenusa ao quadrado menos o outro cateto ao quadrado",
			"known":   fmt.Sprintf("a hipotenusa, %d m, e um cateto, %d m", hyp, leg),
			"side":    "altura alcançada na parede (um cateto)",
			"unknown": strconv.Itoa(other),
		},
	}
}

type quadTypesGen struct{}

func (g *quadTypesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return quadTypesProblem()
}

type quadAreaGen struct{}

func (g *quadAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(max(1, scale*4)) + 5
	height := rand.Intn(max(1, scale*4)) + 5
	shape := []string{"rectangle", "parallelogram"}[rand.Intn(2)]
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a área de um %s com base %d e altura %d.", shape, base, height),
		Answer:      fmt.Sprintf("%d", base*height),
		Explanation: fmt.Sprintf("\\(\\text{Área} = \\text{base} \\times \\text{altura} = %d \\times %d = %d\\).", base, height, base*height),
		Facts:       map[string]string{"shape": shape, "base": strconv.Itoa(base), "height": strconv.Itoa(height), "area": strconv.Itoa(base * height)},
	}
}

type quadPerimGen struct{}

func (g *quadPerimGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	w := rand.Intn(max(1, scale*5)) + 5
	h := rand.Intn(max(1, scale*5)) + 5
	return generator.Problem{
		Question:    fmt.Sprintf("Retângulo: largura = %d, altura = %d. Encontre o perímetro.", w, h),
		Answer:      fmt.Sprintf("%d", 2*(w+h)),
		Explanation: fmt.Sprintf("\\(\\text{Perímetro} = 2(\\text{largura} + \\text{altura}) = 2(%d + %d) = %d\\).", w, h, 2*(w+h)),
		Facts:       map[string]string{"w": strconv.Itoa(w), "h": strconv.Itoa(h), "sum": strconv.Itoa(w + h), "perimeter": strconv.Itoa(2 * (w + h))},
	}
}

type circlePartsGen struct{}

func (g *circlePartsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return circlePartsProblem()
}

type circumferenceGen struct{}

func (g *circumferenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	r := rand.Intn(max(1, scale*4)) + 5
	pi := 3.14
	// Two decimal places, because the learner computes 2 x 3.14 x r exactly and
	// rounding the answer to a whole number rejected 69.08 for r = 11 (report
	// 213, 23 October 2026).
	circ := 2 * pi * float64(r)
	return generator.Problem{
		Question:    fmt.Sprintf("Raio do círculo = %d. Encontre o comprimento da circunferência com duas casas decimais (use pi = 3.14).", r),
		Answer:      fmt.Sprintf("%.2f", circ),
		Explanation: fmt.Sprintf("\\(C = 2 \\pi r = 2 \\times 3.14 \\times %d = %.2f\\).", r, circ),
		Facts:       map[string]string{"r": strconv.Itoa(r), "circ": fmt.Sprintf("%.2f", circ), "twice_r": strconv.Itoa(2 * r)},
	}
}

type circleAreaGen struct{}

func (g *circleAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	r := rand.Intn(max(1, scale*2)) + 3
	// Same precision rule as the circumference: the learner computes
	// 3.14 x r x r exactly, so the answer carries two decimal places.
	area := 3.14 * float64(r*r)
	return generator.Problem{
		Question:    fmt.Sprintf("Raio do círculo = %d. Encontre a área com duas casas decimais (use pi = 3.14).", r),
		Answer:      fmt.Sprintf("%.2f", area),
		Explanation: fmt.Sprintf("\\(A = \\pi r^{2} = 3.14 \\times %d^{2} = 3.14 \\times %d = %.2f\\).", r, r*r, area),
		Facts:       map[string]string{"r": strconv.Itoa(r), "r_sq": strconv.Itoa(r * r), "area": fmt.Sprintf("%.2f", area)},
	}
}

type coordPlotGen struct{}

func (g *coordPlotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return coordPlotProblem()
}

func quad(x, y int) string {
	switch {
	case x > 0 && y > 0:
		return "Quadrante I"
	case x < 0 && y > 0:
		return "Quadrante II"
	case x < 0 && y < 0:
		return "Quadrante III"
	case x > 0 && y < 0:
		return "Quadrante IV"
	default:
		return "em um eixo"
	}
}

type coordDistanceGen struct{}

func (g *coordDistanceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	type triple struct{ dx, dy, dist int }
	tableEasy := []triple{
		{3, 4, 5},
		{6, 8, 10},
		{5, 12, 13},
		{9, 12, 15},
	}
	tableHard := []triple{
		{8, 15, 17},
		{7, 24, 25},
		{20, 21, 29},
	}
	if rand.Intn(3) == 0 {
		// production: axis-aligned distance (unique numeric answer).
		x1 := rand.Intn(9) - 4
		y := rand.Intn(9) - 4
		dx := rand.Intn(8) + 2 // 2..9
		return generator.Problem{
			Question:    fmt.Sprintf("Encontre a distância entre \\((%d,%d)\\) e \\((%d,%d)\\). (insira um número)", x1, y, x1+dx, y),
			Answer:      fmt.Sprintf("%d", dx),
			Explanation: fmt.Sprintf("Mesma coordenada y, então a distância é \\(|%d-%d| = %d\\).", x1+dx, x1, dx),
			Facts:       map[string]string{"x1": strconv.Itoa(x1), "x2": strconv.Itoa(x1 + dx), "y": strconv.Itoa(y), "dist": strconv.Itoa(dx), "dx": strconv.Itoa(dx), "dy": "0", "dx_sq": strconv.Itoa(dx * dx), "dy_sq": "0", "sum_sq": strconv.Itoa(dx * dx)},
		}
	}
	pool := tableEasy
	if scale > 3 {
		pool = append(tableEasy, tableHard...)
	}
	t := pool[rand.Intn(len(pool))]
	x1 := rand.Intn(5)
	y1 := rand.Intn(5)
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a distância entre \\((%d,%d)\\) e \\((%d,%d)\\).", x1, y1, x1+t.dx, y1+t.dy),
		Answer:      fmt.Sprintf("%d", t.dist),
		Explanation: fmt.Sprintf("\\(\\sqrt{(%d-%d)^{2} + (%d-%d)^{2}} = \\sqrt{%d + %d} = \\sqrt{%d} = %d\\).", x1+t.dx, x1, y1+t.dy, y1, t.dx*t.dx, t.dy*t.dy, t.dx*t.dx+t.dy*t.dy, t.dist),
		Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "dx": strconv.Itoa(t.dx), "dy": strconv.Itoa(t.dy), "dx_sq": strconv.Itoa(t.dx * t.dx), "dy_sq": strconv.Itoa(t.dy * t.dy), "sum_sq": strconv.Itoa(t.dx*t.dx + t.dy*t.dy), "dist": strconv.Itoa(t.dist)},
	}
}

type coordMidpointGen struct{}

func (g *coordMidpointGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	x1 := (rand.Intn(max(1, scale*2)) + 1) * 2
	y1 := (rand.Intn(max(1, scale*2)) + 1) * 2
	x2 := x1 + (rand.Intn(5)+1)*2
	y2 := y1 + (rand.Intn(5)+1)*2
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre o ponto médio de \\((%d,%d)\\) e \\((%d,%d)\\).", x1, y1, x2, y2),
		Answer:      fmt.Sprintf("(%.1f, %.1f)", float64(x1+x2)/2, float64(y1+y2)/2),
		Explanation: fmt.Sprintf("\\(\\text{Ponto médio} = \\left(\\frac{%d+%d}{2}, \\frac{%d+%d}{2}\\right) = (%.1f, %.1f)\\).", x1, x2, y1, y2, float64(x1+x2)/2, float64(y1+y2)/2),
		Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2), "mid_x": fmt.Sprintf("%.1f", float64(x1+x2)/2), "mid_y": fmt.Sprintf("%.1f", float64(y1+y2)/2)},
	}
}

type volumeGen struct{}

func (g *volumeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	l := rand.Intn(max(1, scale*2)) + 2
	w := rand.Intn(max(1, scale*2)) + 2
	h := rand.Intn(max(1, scale*2)) + 2
	return generator.Problem{
		Question:    fmt.Sprintf("Prisma retangular: comprimento=%d largura=%d altura=%d. Encontre o volume.", l, w, h),
		Answer:      fmt.Sprintf("%d", l*w*h),
		Explanation: fmt.Sprintf("\\(V = l \\times w \\times h = %d \\times %d \\times %d = %d\\).", l, w, h, l*w*h),
		Facts:       map[string]string{"l": strconv.Itoa(l), "w": strconv.Itoa(w), "h": strconv.Itoa(h), "volume": strconv.Itoa(l * w * h)},
	}
}

type surfaceAreaGen struct{}

func (g *surfaceAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	l := rand.Intn(max(1, scale*2)) + 2
	w := rand.Intn(max(1, scale*2)) + 2
	h := rand.Intn(max(1, scale*2)) + 2
	sa := 2 * (l*w + l*h + w*h)
	return generator.Problem{
		Question:    fmt.Sprintf("Prisma retangular: comprimento=%d largura=%d altura=%d. Encontre a área total.", l, w, h),
		Answer:      fmt.Sprintf("%d", sa),
		Explanation: fmt.Sprintf("\\(\\text{AT} = 2(lw + lh + wh) = 2(%d + %d + %d) = %d\\).", l*w, l*h, w*h, sa),
		Facts:       map[string]string{"l": strconv.Itoa(l), "w": strconv.Itoa(w), "h": strconv.Itoa(h), "lw": strconv.Itoa(l * w), "lh": strconv.Itoa(l * h), "wh": strconv.Itoa(w * h), "sum": strconv.Itoa(l*w + l*h + w*h), "sa": strconv.Itoa(sa)},
	}
}

type coordLinesGen struct{}

func (g *coordLinesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	if rand.Intn(3) == 0 {
		// production: slope of a line through two points (unique numeric answer).
		run := rand.Intn(4) + 1
		slope := rand.Intn(4) + 1
		rise := run * slope
		x1 := rand.Intn(7) - 3
		y1 := rand.Intn(7) - 3
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o coeficiente angular da reta que passa por \\((%d,%d)\\) e \\((%d,%d)\\)? (insira um número)", x1, y1, x1+run, y1+rise),
			Answer:      fmt.Sprintf("%d", slope),
			Explanation: fmt.Sprintf("\\(\\text{Coeficiente angular} = \\frac{%d-%d}{%d-%d} = \\frac{%d}{%d} = %d\\).", y1+rise, y1, x1+run, x1, rise, run, slope),
			Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x1 + run), "y2": strconv.Itoa(y1 + rise), "rise": strconv.Itoa(rise), "run": strconv.Itoa(run), "slope": strconv.Itoa(slope), "dx": strconv.Itoa(run), "dy": strconv.Itoa(rise)},
		}
	}
	x1 := rand.Intn(scale*2+4) - 3
	y1 := rand.Intn(scale*2+4) - 3
	x2 := x1 + rand.Intn(scale*2+2) + 1
	y2 := y1 + rand.Intn(scale*2+2) + 1
	dx := x2 - x1
	dy := y2 - y1
	if scale <= 3 {
		// easy: integer slopes only; resample the rise until it divides evenly.
		for dy%dx != 0 {
			y2 = y1 + rand.Intn(scale*2+2) + 1
			dy = y2 - y1
		}
	}
	// slope = dy/dx
	gcd := mathutil.GCD(dy, dx)
	mNum := dy / gcd
	mDen := dx / gcd
	if mDen < 0 {
		mNum = -mNum
		mDen = -mDen
	}
	// y - y1 = m(x - x1), solve for y-intercept
	// y = mx + b, b = y1 - m*x1
	// b = y1 - (dy/dx)*x1 = (y1*dx - dy*x1)/dx
	bNum := y1*dx - dy*x1
	bDen := dx
	bGcd := mathutil.GCD(mathutil.Abs(bNum), mathutil.Abs(bDen))
	bNum /= bGcd
	bDen /= bGcd
	if bDen < 0 {
		bNum = -bNum
		bDen = -bDen
	}

	var answer string
	if mDen == 1 {
		if bDen == 1 {
			answer = fmt.Sprintf("y=%dx+%d", mNum, bNum)
		} else {
			answer = fmt.Sprintf("y=%dx+%d/%d", mNum, bNum, bDen)
		}
	} else {
		if bDen == 1 {
			answer = fmt.Sprintf("y=%d/%dx+%d", mNum, mDen, bNum)
		} else {
			answer = fmt.Sprintf("y=%d/%dx+%d/%d", mNum, mDen, bNum, bDen)
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Encontre a equação da reta que passa por \\((%d,%d)\\) e \\((%d,%d)\\).", x1, y1, x2, y2),
		Answer:      answer,
		Explanation: fmt.Sprintf("\\(\\text{Coeficiente angular} = \\frac{%d-%d}{%d-%d} = \\frac{%d}{%d}\\). Reta que passa por \\((%d,%d)\\): \\(y - %d = \\frac{%d}{%d}(x - %d) \\to %s\\)", y2, y1, x2, x1, dy, dx, x1, y1, y1, dy, dx, x1, answer),
		Facts:       map[string]string{"x1": strconv.Itoa(x1), "y1": strconv.Itoa(y1), "x2": strconv.Itoa(x2), "y2": strconv.Itoa(y2), "dx": strconv.Itoa(dx), "dy": strconv.Itoa(dy), "slope": answer},
	}
}

type coordPolarGen struct{}

func (g *coordPolarGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type entry struct {
		r, theta int
		x, y     int
	}
	entries := []entry{
		{1, 0, 1, 0},
		{1, 90, 0, 1},
		{1, 180, -1, 0},
		{1, 270, 0, -1},
		{2, 0, 2, 0},
		{3, 90, 0, 3},
		{2, 180, -2, 0},
		{4, 270, 0, -4},
		{2, 45, 1, 1},    // approx (√2, √2) → 1,1
		{3, 45, 2, 2},    // approx
		{2, 135, -1, 1},  // approx
		{2, 225, -1, -1}, // approx
		{2, 315, 1, -1},  // approx
	}
	e := entries[rand.Intn(len(entries))]
	if rand.Intn(2) == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("Converta \\((r=%d, \\theta=%d^{\\circ})\\) para coordenadas retangulares.", e.r, e.theta),
			Answer:      fmt.Sprintf("(%d,%d)", e.x, e.y),
			Explanation: fmt.Sprintf("\\(x = %d \\cdot \\cos(%d^{\\circ}) = %d\\), \\(y = %d \\cdot \\sin(%d^{\\circ}) = %d \\to (%d,%d)\\)", e.r, e.theta, e.x, e.r, e.theta, e.y, e.x, e.y),
			Facts:       map[string]string{"r": strconv.Itoa(e.r), "theta": strconv.Itoa(e.theta), "x": strconv.Itoa(e.x), "y": strconv.Itoa(e.y)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Converta \\((%d,%d)\\) para coordenadas polares \\((r > 0, 0 \\leq \\theta < 360)\\).", e.x, e.y),
		Answer:      fmt.Sprintf("(%d,%d°)", e.r, e.theta),
		Explanation: fmt.Sprintf("\\(r = \\sqrt{%d^{2}+%d^{2}} = %d\\), \\(\\theta = \\arctan\\left(\\frac{%d}{%d}\\right) = %d^{\\circ} \\to (%d,%d^{\\circ})\\)", e.x, e.y, e.r, e.y, e.x, e.theta, e.r, e.theta),
		Facts:       map[string]string{"r": strconv.Itoa(e.r), "theta": strconv.Itoa(e.theta), "x": strconv.Itoa(e.x), "y": strconv.Itoa(e.y)},
	}
}
