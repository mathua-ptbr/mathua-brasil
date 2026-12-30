package realanalysis

// Conversions of real analysis multiple-choice concepts to algorithmic,
// computed numeric generators.
//
// Every generator publishes the concrete parameters its answer follows from,
// so the fact verification test recomputes the answer independently.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func intMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Metric spaces (ra.metric.spaces)
// ---------------------------------------------------------------------------

type metricSpacesGen struct{}

func (g *metricSpacesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)

	switch mode {
	case 0:
		// Euclidean metric d_2 on R^2 with exact integer distances via Pythagorean triples.
		type triple struct{ a, b, c int }
		triples := []triple{
			{3, 4, 5},
			{5, 12, 13},
			{8, 15, 17},
			{7, 24, 25},
			{9, 40, 41},
			{12, 35, 37},
			{20, 21, 29},
		}
		tr := triples[rand.Intn(len(triples))]
		k := rand.Intn(3) + 1
		dx := tr.a * k
		dy := tr.b * k
		if rand.Intn(2) == 1 {
			dx, dy = dy, dx
		}
		px := rand.Intn(21) - 10
		py := rand.Intn(21) - 10
		sx := 1
		if rand.Intn(2) == 1 {
			sx = -1
		}
		sy := 1
		if rand.Intn(2) == 1 {
			sy = -1
		}
		qx := px + sx*dx
		qy := py + sy*dy
		d := tr.c * k

		q := fmt.Sprintf("No espaço métrico (\\mathbb{R}^2, d_2) equipado com a métrica euclidiana padrão d_2(p, q) = \\sqrt{(p_1 - q_1)^2 + (p_2 - q_2)^2}, calcule a distância entre os pontos p = (%d, %d) e q = (%d, %d).",
			px, py, qx, qy)
		exp := fmt.Sprintf("As diferenças das coordenadas são %d - (%d) = %d e %d - (%d) = %d. Seus quadrados são %d e %d, somando %d. Extraindo a raiz quadrada, obtemos d_2(p, q) = \\sqrt{%d} = %d.",
			px, qx, px-qx, py, qy, py-qy, (px-qx)*(px-qx), (py-qy)*(py-qy), d*d, d*d, d)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(d),
			Explanation: exp,
			Facts: map[string]string{
				"metric": "d_2",
				"px":     strconv.Itoa(px),
				"py":     strconv.Itoa(py),
				"qx":     strconv.Itoa(qx),
				"qy":     strconv.Itoa(qy),
				"answer": strconv.Itoa(d),
			},
		}

	case 1:
		// Taxicab / Manhattan metric d_1 on R^3.
		px, py, pz := rand.Intn(21)-10, rand.Intn(21)-10, rand.Intn(21)-10
		qx, qy, qz := rand.Intn(21)-10, rand.Intn(21)-10, rand.Intn(21)-10
		if px == qx && py == qy && pz == qz {
			qx += 3
		}
		dx := intAbs(px - qx)
		dy := intAbs(py - qy)
		dz := intAbs(pz - qz)
		d1 := dx + dy + dz

		q := fmt.Sprintf("No espaço métrico (\\mathbb{R}^3, d_1) equipado com a métrica do táxi (Manhattan) d_1(p, q) = |p_1 - q_1| + |p_2 - q_2| + |p_3 - q_3|, calcule a distância entre os pontos p = (%d, %d, %d) e q = (%d, %d, %d).",
			px, py, pz, qx, qy, qz)
		exp := fmt.Sprintf("As diferenças absolutas das coordenadas são |%d - (%d)| = %d, |%d - (%d)| = %d e |%d - (%d)| = %d. Somando essas distâncias, obtemos d_1(p, q) = %d + %d + %d = %d.",
			px, qx, dx, py, qy, dy, pz, qz, dz, dx, dy, dz, d1)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(d1),
			Explanation: exp,
			Facts: map[string]string{
				"metric": "d_1",
				"px":     strconv.Itoa(px),
				"py":     strconv.Itoa(py),
				"pz":     strconv.Itoa(pz),
				"qx":     strconv.Itoa(qx),
				"qy":     strconv.Itoa(qy),
				"qz":     strconv.Itoa(qz),
				"answer": strconv.Itoa(d1),
			},
		}

	case 2:
		// Chebyshev / supremum metric d_infty on R^3.
		px, py, pz := rand.Intn(31)-15, rand.Intn(31)-15, rand.Intn(31)-15
		qx, qy, qz := rand.Intn(31)-15, rand.Intn(31)-15, rand.Intn(31)-15
		if px == qx && py == qy && pz == qz {
			qx += 4
		}
		dx := intAbs(px - qx)
		dy := intAbs(py - qy)
		dz := intAbs(pz - qz)
		dInf := intMax(dx, intMax(dy, dz))

		q := fmt.Sprintf("No espaço métrico (\\mathbb{R}^3, d_\\infty) equipado com a métrica de Chebyshev (máximo) d_\\infty(p, q) = \\max(|p_1 - q_1|, |p_2 - q_2|, |p_3 - q_3|), calcule a distância entre os pontos p = (%d, %d, %d) e q = (%d, %d, %d).",
			px, py, pz, qx, qy, qz)
		exp := fmt.Sprintf("As diferenças absolutas das coordenadas são |%d - (%d)| = %d, |%d - (%d)| = %d e |%d - (%d)| = %d. Tomando o máximo, obtemos d_\\infty(p, q) = \\max(%d, %d, %d) = %d.",
			px, qx, dx, py, qy, dy, pz, qz, dz, dx, dy, dz, dInf)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(dInf),
			Explanation: exp,
			Facts: map[string]string{
				"metric": "d_infty",
				"px":     strconv.Itoa(px),
				"py":     strconv.Itoa(py),
				"pz":     strconv.Itoa(pz),
				"qx":     strconv.Itoa(qx),
				"qy":     strconv.Itoa(qy),
				"qz":     strconv.Itoa(qz),
				"answer": strconv.Itoa(dInf),
			},
		}

	case 3:
		// Diameter of a finite subset S = {p1, p2, p3} under d_1.
		p1x, p1y := rand.Intn(17)-8, rand.Intn(17)-8
		p2x, p2y := rand.Intn(17)-8, rand.Intn(17)-8
		p3x, p3y := rand.Intn(17)-8, rand.Intn(17)-8
		d12 := intAbs(p1x-p2x) + intAbs(p1y-p2y)
		d13 := intAbs(p1x-p3x) + intAbs(p1y-p3y)
		d23 := intAbs(p2x-p3x) + intAbs(p2y-p3y)
		diam := intMax(d12, intMax(d13, d23))
		if diam == 0 {
			p2x += 2
			d12 = intAbs(p1x-p2x) + intAbs(p1y-p2y)
			d23 = intAbs(p2x-p3x) + intAbs(p2y-p3y)
			diam = intMax(d12, intMax(d13, d23))
		}

		q := fmt.Sprintf("Seja S = {p_1, p_2, p_3} \\subset \\mathbb{R}^2 o subconjunto de três pontos com p_1 = (%d, %d), p_2 = (%d, %d) e p_3 = (%d, %d). Qual é o diâmetro \\operatorname{diam}(S) = \\max_{u, v \\in S} d_1(u, v) sob a métrica do táxi d_1(u, v) = |u_1 - v_1| + |u_2 - v_2|?",
			p1x, p1y, p2x, p2y, p3x, p3y)
		exp := fmt.Sprintf("As distâncias do táxi entre pares são d_1(p_1, p_2) = %d, d_1(p_1, p_3) = %d e d_1(p_2, p_3) = %d. O diâmetro é a distância máxima entre pares: \\operatorname{diam}(S) = \\max(%d, %d, %d) = %d.",
			d12, d13, d23, d12, d13, d23, diam)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(diam),
			Explanation: exp,
			Facts: map[string]string{
				"metric": "diameter_d1",
				"p1x":    strconv.Itoa(p1x),
				"p1y":    strconv.Itoa(p1y),
				"p2x":    strconv.Itoa(p2x),
				"p2y":    strconv.Itoa(p2y),
				"p3x":    strconv.Itoa(p3x),
				"p3y":    strconv.Itoa(p3y),
				"answer": strconv.Itoa(diam),
			},
		}

	default:
		// Open balls in a discrete metric space.
		n := rand.Intn(20) + 5
		r := 1
		if rand.Intn(2) == 1 {
			r = 2
		}

		if r == 1 {
			q := fmt.Sprintf("Seja (X, d) um espaço métrico discreto com |X| = %d pontos, onde d(x, y) = 1 para x \\neq y e d(x, x) = 0. Para qualquer ponto x \\in X, qual é a cardinalidade |B_1(x)| da bola aberta B_1(x) = {y \\in X : d(x, y) < 1}?", n)
			exp := "Na métrica discreta, qualquer ponto distinto de x tem distância d(y, x) = 1. Como a bola aberta de raio 1 exige d(y, x) < 1, apenas o próprio x se qualifica (pois d(x, x) = 0 < 1). Portanto B_1(x) = {x}, que tem cardinalidade 1."
			return generator.Problem{
				Question:    q,
				Answer:      "1",
				Explanation: exp,
				Facts: map[string]string{
					"metric":   "discrete_ball",
					"set_size": strconv.Itoa(n),
					"radius":   "1",
					"answer":   "1",
				},
			}
		}

		q := fmt.Sprintf("Seja (X, d) um espaço métrico discreto com |X| = %d pontos, onde d(x, y) = 1 para x \\neq y e d(x, x) = 0. Para qualquer ponto x \\in X, qual é a cardinalidade |B_2(x)| da bola aberta B_2(x) = {y \\in X : d(x, y) < 2}?", n)
		exp := fmt.Sprintf("Na métrica discreta, toda distância satisfaz d(y, x) \\le 1 < 2. Assim, todo ponto de X pertence à bola aberta B_2(x) = X, que tem cardinalidade |X| = %d.", n)
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(n),
			Explanation: exp,
			Facts: map[string]string{
				"metric":   "discrete_ball",
				"set_size": strconv.Itoa(n),
				"radius":   "2",
				"answer":   strconv.Itoa(n),
			},
		}
	}
}

// registerConversions registers the concepts converted from multiple choice.
func registerConversions(reg *generator.Registry) {
	reg.Register("ra.metric.spaces", &metricSpacesGen{})
}
