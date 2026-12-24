package geometry

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerTriangles(reg *generator.Registry) {
	reg.Register("geo.triangle.inequality", &triangleInequalityGen{})
	reg.Register("geo.similar.area_ratio", &areaRatioGen{})
	reg.Register("geo.circle.tangent_length", &tangentLengthGen{})
	reg.Register("geo.solid.pyramid_volume", &pyramidVolumeGen{})
}

// pythagoreanTriple returns (leg1, leg2, hypotenuse) dynamically scaled with difficulty.
func pythagoreanTriple(difficulty float64) (int, int, int) {
	bases := [][2]int{
		{2, 1}, // 3, 4, 5
		{3, 2}, // 5, 12, 13
		{4, 1}, // 15, 8, 17
		{4, 3}, // 7, 24, 25
		{5, 2}, // 21, 20, 29
		{5, 4}, // 9, 40, 41
		{6, 1}, // 35, 12, 37
		{6, 5}, // 11, 60, 61
		{7, 2}, // 45, 28, 53
		{7, 4}, // 33, 56, 65
		{7, 6}, // 13, 84, 85
		{8, 1}, // 63, 16, 65
		{8, 3}, // 55, 48, 73
		{8, 5}, // 39, 80, 89
	}
	tier := mathutil.DifficultyTier(difficulty)
	maxBase := 4 + tier*4
	if maxBase > len(bases) {
		maxBase = len(bases)
	}
	base := bases[rand.Intn(maxBase)]
	m, n := base[0], base[1]
	l1 := m*m - n*n
	l2 := 2 * m * n
	hyp := m*m + n*n
	scale := 1 + rand.Intn(1+int(difficulty*5))
	return l1 * scale, l2 * scale, hyp * scale
}

// triangleInequalityGen asks for the largest or smallest whole third side of a triangle given two sides.
type triangleInequalityGen struct{}

func (g *triangleInequalityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 3 + rand.Intn(5+int(ctx.Difficulty*15))
	diff := 2 + rand.Intn(4+int(ctx.Difficulty*12))
	if diff == a-1 {
		diff++
	}
	b := a + diff
	bound := a + b
	difference := b - a

	if rand.Intn(2) == 0 {
		// Largest whole third side
		ans := bound - 1
		return generator.Problem{
			Question: fmt.Sprintf("Dois lados de um triângulo medem %d e %d. Qual é o maior número inteiro que o terceiro lado pode ter?", a, b),
			Answer:   fmt.Sprintf("%d", ans),
			Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula. Pela desigualdade triangular, o terceiro lado c deve satisfazer |a - b| < c < a + b. Meta 2: Substituir os parâmetros. Substitua a = %d e b = %d: |%d - %d| = %d < c < %d + %d = %d. Meta 3: Calcular e simplificar. O terceiro lado deve ser estritamente menor que %d, então o maior número inteiro é %d - 1 = %d.",
				a, b, a, b, difference, a, b, bound, bound, bound, ans),
			Facts: map[string]string{
				"side":       fmt.Sprintf("%d", ans),
				"given_a":    fmt.Sprintf("%d", a),
				"given_b":    fmt.Sprintf("%d", b),
				"bound":      fmt.Sprintf("%d", bound),
				"difference": fmt.Sprintf("%d", difference),
			},
		}
	}

	// Smallest whole third side
	ans := difference + 1
	return generator.Problem{
		Question: fmt.Sprintf("Dois lados de um triângulo medem %d e %d. Qual é o menor número inteiro que o terceiro lado pode ter?", a, b),
		Answer:   fmt.Sprintf("%d", ans),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula. Pela desigualdade triangular, o terceiro lado c deve satisfazer |a - b| < c < a + b. Meta 2: Substituir os parâmetros. Substitua a = %d e b = %d: |%d - %d| = %d < c < %d + %d = %d. Meta 3: Calcular e simplificar. O terceiro lado deve ser estritamente maior que %d, então o menor número inteiro é %d + 1 = %d.",
			a, b, a, b, difference, a, b, bound, difference, difference, ans),
		Facts: map[string]string{
			"side":       fmt.Sprintf("%d", ans),
			"given_a":    fmt.Sprintf("%d", a),
			"given_b":    fmt.Sprintf("%d", b),
			"difference": fmt.Sprintf("%d", difference),
			"bound":      fmt.Sprintf("%d", bound),
		},
	}
}

// areaRatioGen computes the area scaling ratio from linear similarity factor.
type areaRatioGen struct{}

func (g *areaRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + rand.Intn(6+int(ctx.Difficulty*16))
	areaRatio := k * k
	return generator.Problem{
		Question: fmt.Sprintf("Duas figuras são semelhantes com um lado da maior sendo %d vezes o lado correspondente da menor. Quantas vezes maior é a área da figura maior?", k),
		Answer:   fmt.Sprintf("%d", areaRatio),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula. As áreas de figuras semelhantes variam com o quadrado do fator linear k: A_razão = k^2. Meta 2: Substituir os parâmetros. Substitua o fator de escala linear k = %d: A_razão = %d^2. Meta 3: Calcular e simplificar. Calcule %d^2 = %d.",
			k, k, k, areaRatio),
		Facts: map[string]string{
			"factor":     fmt.Sprintf("%d", k),
			"area_ratio": fmt.Sprintf("%d", areaRatio),
		},
	}
}

// tangentLengthGen computes tangent segment length to circle from external point.
type tangentLengthGen struct{}

func (g *tangentLengthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	l1, l2, hyp := pythagoreanTriple(ctx.Difficulty)
	radius, tangent := l1, l2
	if rand.Intn(2) == 0 {
		radius, tangent = l2, l1
	}
	distance := hyp
	return generator.Problem{
		Question: fmt.Sprintf("Um ponto está a %d unidades do centro de uma circunferência de raio %d. Traça-se uma reta tangente a partir do ponto, tocando a circunferência. Qual é o comprimento do segmento tangente?", distance, radius),
		Answer:   fmt.Sprintf("%d", tangent),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula. Um segmento tangente encontra o raio formando um ângulo reto, gerando um triângulo retângulo em que a distância ao centro d é a hipotenusa, o raio r é um cateto e o segmento tangente t é o outro cateto: r^2 + t^2 = d^2, logo t = sqrt(d^2 - r^2). Meta 2: Substituir os parâmetros. Substitua o raio r = %d e a distância d = %d: t = sqrt(%d^2 - %d^2) = sqrt(%d - %d). Meta 3: Calcular e simplificar. Subtraia dentro do radical: t = sqrt(%d) = %d.",
			radius, distance, distance, radius, distance*distance, radius*radius, distance*distance-radius*radius, tangent),
		Facts: map[string]string{
			"tangent":  fmt.Sprintf("%d", tangent),
			"radius":   fmt.Sprintf("%d", radius),
			"distance": fmt.Sprintf("%d", distance),
		},
	}
}

// pyramidVolumeGen computes volume of pyramid with one-third multiplier.
type pyramidVolumeGen struct{}

func (g *pyramidVolumeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	h := 2 + rand.Intn(5+int(ctx.Difficulty*15))
	if h == 3 {
		h = 4
	}
	baseFactor := 2 + rand.Intn(5+int(ctx.Difficulty*18))
	base := 3 * baseFactor
	vol := base * h / 3
	return generator.Problem{
		Question: fmt.Sprintf("Uma pirâmide tem base de área %d unidades quadradas e altura de %d unidades. Qual é o seu volume, em unidades cúbicas?", base, h),
		Answer:   fmt.Sprintf("%d", vol),
		Explanation: fmt.Sprintf("Meta 1: Enunciar a fórmula. O volume de uma pirâmide é um terço do produto da área da base pela altura: V = (1/3) * B * h. Meta 2: Substituir os parâmetros. Substitua a área da base B = %d e a altura h = %d: V = (1/3) * %d * %d = (%d * %d) / 3. Meta 3: Calcular e simplificar. Multiplique e divida por 3: %d / 3 = %d.",
			base, h, base, h, base, h, base*h, vol),
		Facts: map[string]string{
			"volume": fmt.Sprintf("%d", vol),
			"base":   fmt.Sprintf("%d", base),
			"height": fmt.Sprintf("%d", h),
		},
	}
}
