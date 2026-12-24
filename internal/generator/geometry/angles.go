package geometry

// The angle facts, the midsegment and the prism.
//
// These are the school-course workhorses: the exterior angle theorem, the
// midsegment half, the base angles of an isosceles triangle, the opposite angles of a cyclic
// quadrilateral and the prism volume that a pyramid third is measured against.
//
// Every answer is an integer by construction with dynamic difficulty scaling,
// structured cognitive scaffolding and parameter transparency.
import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerAngleFacts(reg *generator.Registry) {
	reg.Register("geo.triangle.exterior_angle", &triangleExteriorAngleGen{})
	reg.Register("geo.triangle.midsegment", &midsegmentGen{})
	reg.Register("geo.triangle.isosceles", &isoscelesGen{})
	reg.Register("geo.circle.cyclic_quad", &cyclicQuadGen{})
	reg.Register("geo.solid.prism_volume", &prismVolumeGen{})
}

// triangleExteriorAngleGen asks for an exterior angle, which is the sum of the two remote interior angles.
type triangleExteriorAngleGen struct{}

func (g *triangleExteriorAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, b int
	var answer string

	for iter := 0; iter < 20; iter++ {
		a = 25 + rand.Intn(25+tier*20)
		b = 25 + rand.Intn(25+tier*20)
		if a == b {
			b += 5
		}
		if a+b > 155 {
			b = 155 - a
		}
		ext := a + b
		answer = strconv.Itoa(ext)

		// Read-off avoidance: answer must not match a or b
		if ext != a && ext != b {
			break
		}
	}

	third := 180 - a - b
	subgoal1 := "Meta 1: Enunciar a fórmula aplicável. O teorema do ângulo externo afirma que um ângulo externo de um triângulo é igual à soma dos dois ângulos internos não adjacentes: \\theta_{ext} = \\angle A + \\angle B."
	subgoal2 := fmt.Sprintf("Meta 2: Substituir os parâmetros. Para ângulos internos não adjacentes medindo %d graus e %d graus, a soma é %d + %d.",
		a, b, a, b)
	subgoal3 := fmt.Sprintf("Meta 3: Calcular e simplificar. Calcular a soma resulta na medida do ângulo externo \\theta_{ext} = %s graus.",
		answer)

	return generator.Problem{
		Question:    fmt.Sprintf("Em um triângulo, um lado é prolongado para formar um ângulo externo. Os dois ângulos internos não adjacentes a ele medem %d e %d graus. Qual é a medida do ângulo externo, em graus?", a, b),
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"interior_a": strconv.Itoa(a),
			"interior_b": strconv.Itoa(b),
			"third":      strconv.Itoa(third),
			"exterior":   answer,
			"answer":     answer,
		},
	}
}

// midsegmentGen uses the midsegment half of the third side.
type midsegmentGen struct{}

func (g *midsegmentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var third, mid int
	var answer string

	for iter := 0; iter < 20; iter++ {
		baseK := mathutil.ScaleInt(ctx.Difficulty, 4, 15)
		third = 2 * (baseK + rand.Intn(4+tier*5))
		mid = third / 2
		answer = strconv.Itoa(mid)

		// Read-off avoidance: answer must not match third
		if mid != third {
			break
		}
	}

	subgoal1 := "Meta 1: Enunciar a fórmula aplicável. Pelo teorema da base média do triângulo, um segmento que une os pontos médios de dois lados é paralelo ao terceiro lado e tem comprimento igual à metade desse lado: M = s / 2."
	subgoal2 := fmt.Sprintf("Meta 2: Substituir os parâmetros. Dado o comprimento do terceiro lado s = %d unidades, o comprimento da base média é %d / 2.",
		third, third)
	subgoal3 := fmt.Sprintf("Meta 3: Calcular e simplificar. Calcular a divisão resulta no comprimento da base média M = %s unidades.",
		answer)

	return generator.Problem{
		Question:    fmt.Sprintf("Uma base média de um triângulo une os pontos médios de dois de seus lados. O terceiro lado mede %d unidades. Qual é o comprimento da base média?", third),
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"third_side": strconv.Itoa(third),
			"midsegment": answer,
			"answer":     answer,
		},
	}
}

// isoscelesGen asks for a base angle of an isosceles triangle, given the vertex angle.
type isoscelesGen struct{}

func (g *isoscelesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var vertex, base int
	var answer string

	for iter := 0; iter < 20; iter++ {
		k := 12 + rand.Intn(25+tier*20)
		vertex = 2 * k
		if vertex > 140 {
			vertex = 140
		}
		// Read-off avoidance: avoid equilateral case where vertex equals base angle (60 degrees)
		if vertex == 60 {
			vertex = 64
		}
		base = (180 - vertex) / 2
		answer = strconv.Itoa(base)

		if base != vertex {
			break
		}
	}

	subgoal1 := "Meta 1: Enunciar a fórmula aplicável. Os ângulos internos de um triângulo somam 180 graus e os dois ângulos da base de um triângulo isósceles são congruentes: 2\\theta + V = 180^\\circ, o que dá \\theta = (180^\\circ - V) / 2."
	subgoal2 := fmt.Sprintf("Meta 2: Substituir os parâmetros. Para o ângulo do vértice V = %d graus, a soma restante para os dois ângulos da base é 180 - %d = %d graus.",
		vertex, vertex, 180-vertex)
	subgoal3 := fmt.Sprintf("Meta 3: Calcular e simplificar. Dividir por 2 resulta em cada ângulo da base \\theta = %d / 2 = %s graus.",
		180-vertex, answer)

	return generator.Problem{
		Question:    fmt.Sprintf("Um triângulo isósceles tem um ângulo do vértice de %d graus. Qual é a medida de cada ângulo da base, em graus?", vertex),
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"vertex_angle": strconv.Itoa(vertex),
			"base_angle":   answer,
			"answer":       answer,
		},
	}
}

// cyclicQuadGen uses the fact that opposite angles of a cyclic quadrilateral are supplementary.
type cyclicQuadGen struct{}

func (g *cyclicQuadGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var a, opp int
	var answer string

	for iter := 0; iter < 20; iter++ {
		a = 35 + rand.Intn(40+tier*35)
		if a > 145 {
			a = 145
		}
		// Read-off avoidance: avoid 90 degrees where opposite angle equals given angle
		if a == 90 {
			a = 95
		}
		opp = 180 - a
		answer = strconv.Itoa(opp)

		if opp != a {
			break
		}
	}

	subgoal1 := "Meta 1: Enunciar a fórmula aplicável. Os ângulos opostos de um quadrilátero cíclico inscrito em um círculo somam 180 graus: \\angle A + \\angle C = 180^\\circ, o que dá \\angle C = 180^\\circ - \\angle A."
	subgoal2 := fmt.Sprintf("Meta 2: Substituir os parâmetros. Para o ângulo inscrito \\angle A = %d graus, a equação do ângulo oposto dá %d + \\angle C = 180.",
		a, a)
	subgoal3 := fmt.Sprintf("Meta 3: Calcular e simplificar. Subtrair resulta no ângulo oposto \\angle C = 180 - %d = %s graus.",
		a, answer)

	return generator.Problem{
		Question:    fmt.Sprintf("Um quadrilátero está inscrito em um círculo, então seus quatro vértices estão sobre o círculo. Um de seus ângulos mede %d graus. Qual é a medida do ângulo oposto, em graus?", a),
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"angle":    strconv.Itoa(a),
			"opposite": answer,
			"answer":   answer,
		},
	}
}

// prismVolumeGen computes the volume of a right prism from base area and height.
type prismVolumeGen struct{}

func (g *prismVolumeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	var base, h, vol int
	var answer string

	for iter := 0; iter < 20; iter++ {
		base = mathutil.ScaleInt(ctx.Difficulty, 4, 12) + rand.Intn(5+tier*4)
		h = mathutil.ScaleInt(ctx.Difficulty, 3, 8) + rand.Intn(4+tier*3)
		vol = base * h
		answer = strconv.Itoa(vol)

		// Read-off avoidance: answer must not match base or h
		if vol != base && vol != h {
			break
		}
	}

	subgoal1 := "Meta 1: Enunciar a fórmula aplicável. O volume de um prisma é igual ao produto da área da base B pela altura h: V = B \\cdot h."
	subgoal2 := fmt.Sprintf("Meta 2: Substituir os parâmetros. Substituir a área da base B = %d unidades quadradas e a altura h = %d unidades dá V = (%d)(%d).",
		base, h, base, h)
	subgoal3 := fmt.Sprintf("Meta 3: Calcular e simplificar. Multiplicar resulta no volume V = %s unidades cúbicas.",
		answer)

	return generator.Problem{
		Question:    fmt.Sprintf("Um prisma tem uma base de área %d unidades quadradas e uma altura de %d unidades. Qual é o seu volume, em unidades cúbicas?", base, h),
		Answer:      answer,
		Explanation: strings.Join([]string{subgoal1, subgoal2, subgoal3}, " "),
		Facts: map[string]string{
			"base":   strconv.Itoa(base),
			"height": strconv.Itoa(h),
			"volume": answer,
			"answer": answer,
		},
	}
}
