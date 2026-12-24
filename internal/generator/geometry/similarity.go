package geometry

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerSimilarity(reg *generator.Registry) {
	reg.Register("geo.similar.ratio", &similarRatioGen{})
	reg.Register("geo.similar.missing_side", &similarMissingSideGen{})
	reg.Register("geo.transform.dilation", &dilationGen{})
	reg.Register("geo.polygon.interior_angles", &interiorAnglesGen{})
	reg.Register("geo.polygon.exterior_angle", &exteriorAngleGen{})
	reg.Register("geo.circle.inscribed_angle", &inscribedAngleGen{})
	reg.Register("geo.circle.chord", &chordGen{})
	reg.Register("geo.triangle.special_right", &specialRightGen{})
}

// similarRatioGen asks for a side of the larger of two similar figures given the scale factor.
type similarRatioGen struct{}

func (g *similarRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + rand.Intn(4+int(ctx.Difficulty*6))
	a := 3 + rand.Intn(5+int(ctx.Difficulty*15))
	ans := k * a
	return generator.Problem{
		Question: fmt.Sprintf("Dois triângulos são semelhantes: a razão entre um lado do maior e o lado correspondente do menor é %d. Se esse lado do triângulo menor mede %d, qual é o comprimento do lado correspondente do maior?", k, a),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Em figuras semelhantes com razão de semelhança k : 1, os lados correspondentes satisfazem s_maior = k * s_menor. Meta 2: Substituir os parâmetros. Substitua a razão de semelhança k = %d e o lado menor s_menor = %d: s_maior = %d * %d. Meta 3: Calcular e simplificar. Multiplique para encontrar s_maior = %d.",
			k, a, k, a, ans),
		Facts: map[string]string{
			"side":   fmt.Sprintf("%d", ans),
			"factor": fmt.Sprintf("%d", k),
		},
	}
}

// similarMissingSideGen sets the two similar triangles' sides so the unknown is whole.
type similarMissingSideGen struct{}

func (g *similarMissingSideGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + rand.Intn(4+int(ctx.Difficulty*6))
	a := 3 + rand.Intn(5+int(ctx.Difficulty*15))
	b := 4 + rand.Intn(6+int(ctx.Difficulty*15))
	if b == a {
		b = a + 3
	}
	if b == k*a {
		b = k*a + 2
	}
	ans := k * a
	return generator.Problem{
		Question: fmt.Sprintf("Dois triângulos semelhantes têm lados correspondentes na razão de %d para 1. No triângulo menor, um lado mede %d e outro mede %d. Qual é o comprimento, no triângulo maior, do lado correspondente ao %d?", k, a, b, a),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Os lados correspondentes de triângulos semelhantes são proporcionais: s_maior = k * s_menor. Meta 2: Substituir os parâmetros. Substitua a razão k = %d e o lado correspondente s_menor = %d (com o lado não correspondente %d): s_maior = %d * %d. Meta 3: Calcular e simplificar. Multiplique para encontrar s_maior = %d.",
			k, a, b, k, a, ans),
		Facts: map[string]string{
			"side":   fmt.Sprintf("%d", ans),
			"factor": fmt.Sprintf("%d", k),
			"given":  fmt.Sprintf("%d", a),
		},
	}
}

// dilationGen reads a dilation as a scale factor applied to every length.
type dilationGen struct{}

func (g *dilationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + rand.Intn(4+int(ctx.Difficulty*6))
	l := 3 + rand.Intn(5+int(ctx.Difficulty*15))
	if l == k {
		l = k + 1
	}

	if rand.Intn(2) == 0 {
		// Shrink by 1/k
		orig := k * l
		ans := l
		return generator.Problem{
			Question: fmt.Sprintf("Um segmento de comprimento %d é dilatado por um fator de 1/%d em relação a um ponto. Qual é o comprimento de sua imagem?", orig, k),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Uma dilatação com fator de escala r transforma o comprimento do segmento L no comprimento da imagem L' = r * L. Meta 2: Substituir os parâmetros. Substitua o comprimento original L = %d e o fator de escala r = 1/%d: L' = (1/%d) * %d = %d / %d. Meta 3: Calcular e simplificar. Divida para encontrar o comprimento da imagem L' = %d.",
				orig, k, k, orig, orig, k, ans),
			Facts: map[string]string{
				"length": fmt.Sprintf("%d", ans),
				"factor": fmt.Sprintf("1/%d", k),
			},
		}
	}

	// Enlarge by k
	ans := k * l
	return generator.Problem{
		Question: fmt.Sprintf("Um segmento de comprimento %d é dilatado por um fator de %d em relação a um ponto. Qual é o comprimento de sua imagem?", l, k),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Uma dilatação com fator de escala k transforma o comprimento do segmento L no comprimento da imagem L' = k * L. Meta 2: Substituir os parâmetros. Substitua o comprimento original L = %d e o fator de escala k = %d: L' = %d * %d. Meta 3: Calcular e simplificar. Multiplique para encontrar o comprimento da imagem L' = %d.",
			l, k, k, l, ans),
		Facts: map[string]string{
			"length": fmt.Sprintf("%d", ans),
			"factor": fmt.Sprintf("%d", k),
		},
	}
}

// interiorAnglesGen asks for the interior-angle sum of an n-gon.
type interiorAnglesGen struct{}

func (g *interiorAnglesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	n := 3 + rand.Intn(6+int(ctx.Difficulty*20))
	sum := 180 * (n - 2)
	return generator.Problem{
		Question: fmt.Sprintf("Qual é a soma dos ângulos internos de um polígono com %d lados, em graus?", n),
		Answer:   fmt.Sprintf("%d", sum),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. A soma dos ângulos internos de um polígono de n lados é S = (n - 2) * 180 graus. Meta 2: Substituir os parâmetros. Substitua o número de lados n = %d: S = (%d - 2) * 180 = %d * 180. Meta 3: Calcular e simplificar. Multiplique para encontrar S = %d graus.",
			n, n, n-2, sum),
		Facts: map[string]string{
			"sum":   fmt.Sprintf("%d", sum),
			"sides": fmt.Sprintf("%d", n),
		},
	}
}

// exteriorAngleGen asks for one exterior angle of a regular polygon with whole-number degrees.
type exteriorAngleGen struct{}

func (g *exteriorAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	divisors := [][]int{
		{3, 4, 5, 6, 8, 9, 10, 12},
		{6, 8, 9, 10, 12, 15, 18, 20},
		{12, 15, 18, 20, 24, 30, 36, 40},
	}
	tier := mathutil.DifficultyTier(ctx.Difficulty)
	pool := divisors[tier]
	n := pool[rand.Intn(len(pool))]
	ans := 360 / n
	return generator.Problem{
		Question: fmt.Sprintf("Qual é a medida, em graus, de um ângulo externo de um polígono regular com %d lados?", n),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Os ângulos externos de qualquer polígono regular de n lados somam 360 graus, então cada ângulo externo é theta = 360 / n graus. Meta 2: Substituir os parâmetros. Substitua o número de lados n = %d: theta = 360 / %d. Meta 3: Calcular e simplificar. Divida para encontrar theta = %d graus.",
			n, n, ans),
		Facts: map[string]string{
			"angle": fmt.Sprintf("%d", ans),
			"sides": fmt.Sprintf("%d", n),
		},
	}
}

// inscribedAngleGen uses the inscribed-angle theorem with even central angles.
type inscribedAngleGen struct{}

func (g *inscribedAngleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	half := 10 + rand.Intn(15+int(ctx.Difficulty*55))
	central := 2 * half
	ans := half
	return generator.Problem{
		Question: fmt.Sprintf("Um ângulo inscrito em um círculo subentende um arco cujo ângulo central mede %d graus. Qual é a medida do ângulo inscrito, em graus?", central),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Pelo teorema do ângulo inscrito, um ângulo inscrito mede metade do ângulo central correspondente: theta_inscrito = (1/2) * theta_central. Meta 2: Substituir os parâmetros. Substitua o ângulo central theta_central = %d graus: theta_inscrito = %d / 2. Meta 3: Calcular e simplificar. Divida por 2 para encontrar theta_inscrito = %d graus.",
			central, central, ans),
		Facts: map[string]string{
			"angle":   fmt.Sprintf("%d", ans),
			"central": fmt.Sprintf("%d", central),
		},
	}
}

// chordGen uses a Pythagorean distance from the centre so half the chord is whole.
type chordGen struct{}

func (g *chordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	l1, l2, hyp := pythagoreanTriple(ctx.Difficulty)
	distance, halfChord := l1, l2
	if rand.Intn(2) == 0 {
		distance, halfChord = l2, l1
	}
	radius := hyp
	chord := 2 * halfChord
	return generator.Problem{
		Question: fmt.Sprintf("Uma corda de um círculo está a %d unidades do centro, com raio do círculo de %d. Qual é o comprimento da corda?", distance, radius),
		Answer:   fmt.Sprintf("%d", chord),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. A perpendicular do centro do círculo a uma corda bissecta a corda, formando um triângulo retângulo com o raio r como hipotenusa, a distância d como um cateto e a metade da corda h como o outro cateto: d^2 + h^2 = r^2, então h = sqrt(r^2 - d^2) e o comprimento da corda é c = 2h. Meta 2: Substituir os parâmetros. Substitua a distância d = %d e o raio r = %d: h = sqrt(%d^2 - %d^2) = sqrt(%d - %d) = sqrt(%d). Meta 3: Calcular e simplificar. Calcule a metade da corda h = %d, depois dobre para encontrar o comprimento da corda c = 2 * %d = %d.",
			distance, radius, radius, distance, radius*radius, distance*distance, radius*radius-distance*distance, halfChord, halfChord, chord),
		Facts: map[string]string{
			"chord":    fmt.Sprintf("%d", chord),
			"radius":   fmt.Sprintf("%d", radius),
			"distance": fmt.Sprintf("%d", distance),
		},
	}
}

// specialRightGen uses the 30-60-90 triangle with hypotenuse twice the short leg.
type specialRightGen struct{}

func (g *specialRightGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if rand.Intn(2) == 0 {
		// Short leg given, find hypotenuse
		a := 3 + rand.Intn(10+int(ctx.Difficulty*20))
		if a == 15 || a == 30 || a == 45 || a == 60 || a == 90 {
			a += 2
		}
		c := 2 * a
		return generator.Problem{
			Question: fmt.Sprintf("Um triângulo 30-60-90 tem seu menor cateto medindo %d unidades. Qual é o comprimento da hipotenusa?", a),
			Answer:   fmt.Sprintf("%d", c),
			Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Em um triângulo retângulo especial 30-60-90, as razões entre os lados são 1 : sqrt(3) : 2, então a hipotenusa é o dobro do menor cateto: c = 2a. Meta 2: Substituir os parâmetros. Substitua o menor cateto a = %d: c = 2 * %d. Meta 3: Calcular e simplificar. Multiplique para encontrar a hipotenusa c = %d.",
				a, a, c),
			Facts: map[string]string{
				"hypotenuse": fmt.Sprintf("%d", c),
				"short_leg":  fmt.Sprintf("%d", a),
			},
		}
	}

	// Hypotenuse given, find short leg
	half := 3 + rand.Intn(10+int(ctx.Difficulty*20))
	if half == 15 || half == 30 || half == 45 || half == 60 || half == 90 {
		half += 2
	}
	c := 2 * half
	a := half
	return generator.Problem{
		Question: fmt.Sprintf("Um triângulo 30-60-90 tem hipotenusa medindo %d unidades. Qual é o comprimento do seu menor cateto?", c),
		Answer:   fmt.Sprintf("%d", a),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula que rege o problema. Em um triângulo retângulo especial 30-60-90, o menor cateto, oposto ao ângulo de 30 graus, é metade da hipotenusa: a = c / 2. Meta 2: Substituir os parâmetros. Substitua a hipotenusa c = %d: a = %d / 2. Meta 3: Calcular e simplificar. Divida para encontrar o menor cateto a = %d.",
			c, c, a),
		Facts: map[string]string{
			"hypotenuse": fmt.Sprintf("%d", c),
			"short_leg":  fmt.Sprintf("%d", a),
		},
	}
}
