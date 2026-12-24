package geometry

// Wave 10 geometry, part two. Every branch publishes a, b, c and answer so the
// shared authored schema resolves for all three knowledge points.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave10Rest(reg *generator.Registry) {
	reg.Register("geo.triangle.orthocenter", &w10gOrthocenterGen{})
	reg.Register("geo.triangle.circumcenter", &w10gCircumcenterGen{})
	reg.Register("geo.triangle.incenter", &w10gIncenterGen{})
	reg.Register("geo.triangle.cevian", &w10gCevaGen{})
	reg.Register("geo.triangle.apollonius", &w10gApolloniusGen{})
	reg.Register("geo.circle.sagitta", &w10gSagittaGen{})
	reg.Register("geo.circle.radical_axis", &w10gRadicalAxisGen{})
	reg.Register("geo.polygon.diagonal_count", &w10gDiagonalGen{})
	reg.Register("geo.polygon.tessellation", &w10gTessellationGen{})
	reg.Register("geo.coord.sphere_equation", &w10gSphereGen{})
	reg.Register("geo.transform.composition", &w10gCompositionGen{})
	reg.Register("geo.transform.isometry", &w10gIsometryGen{})
	reg.Register("geo.solid.hemisphere", &w10gHemisphereGen{})
	reg.Register("geo.solid.density", &w10gDensityGen{})
}

func w10gP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10gI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

type w10gOrthocenterGen struct{}

func (g *w10gOrthocenterGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	for {
		b := 6 + rand.Intn(10)
		cx := 2 + rand.Intn(b-3)
		cy := 3 + rand.Intn(10)
		if (cx*(b-cx))%cy != 0 {
			continue
		}
		hy := cx * (b - cx) / cy
		facts := map[string]string{}
		w10gI(facts, "a", cx)
		w10gI(facts, "b", cy)
		w10gI(facts, "c", b)
		w10gI(facts, "hx", cx)
		w10gI(facts, "hy", hy)
		switch o {
		case 1:
			return w10gP(o, fmt.Sprintf("Um triângulo tem vértices A(0, 0), B(%d, 0) e C(%d, %d). Qual é a coordenada x do seu ortocentro?", b, cx, cy), strconv.Itoa(cx), fmt.Sprintf("A altura a partir de C é vertical, então o ortocentro tem x = %d.", cx), facts)
		case 2:
			return w10gP(o, fmt.Sprintf("Um triângulo tem vértices A(0, 0), B(%d, 0) e C(%d, %d). Qual é a coordenada y do seu ortocentro?", b, cx, cy), strconv.Itoa(hy), fmt.Sprintf("A altura a partir de A encontra x = %d em y = %d.", cx, hy), facts)
		default:
			return w10gP(o, fmt.Sprintf("Um triângulo tem vértices A(0, 0), B(%d, 0) e C(%d, %d). Qual é a soma das coordenadas do seu ortocentro?", b, cx, cy), strconv.Itoa(cx+hy), fmt.Sprintf("O ortocentro é (%d, %d), então a soma é %d.", cx, hy, cx+hy), facts)
		}
	}
}

type w10gCircumcenterGen struct{}

func (g *w10gCircumcenterGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	// Thirty scale factors keep the twelve-draw variety gate above its
	// five-question floor. Ten factors sat close enough to the floor that the
	// fixed seed could draw only four.
	s := 1 + rand.Intn(30)
	b, c, hyp := 6*s, 8*s, 10*s
	x, y := b/2, c/2
	r := hyp / 2
	facts := map[string]string{}
	w10gI(facts, "a", b)
	w10gI(facts, "b", c)
	w10gI(facts, "c", r)
	w10gI(facts, "x", x)
	w10gI(facts, "y", y)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo tem vértices (0, 0), (%d, 0) e (0, %d). Qual é a coordenada x do seu circuncentro?", b, c), strconv.Itoa(x), fmt.Sprintf("O circuncentro é o ponto médio da hipotenusa, então sua coordenada x é %d/2 = %d.", b, x), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo tem catetos %d e %d. Qual é o seu raio da circunferência circunscrita?", b, c), strconv.Itoa(r), fmt.Sprintf("A hipotenusa é %d e o circunraio é metade dela: %d.", hyp, r), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo tem vértices (0, 0), (%d, 0) e (0, %d). Qual é a soma das coordenadas do seu circuncentro?", b, c), strconv.Itoa(x+y), fmt.Sprintf("O circuncentro é (%d, %d), então a soma é %d.", x, y, x+y), facts)
	}
}

type w10gIncenterGen struct{}

func (g *w10gIncenterGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	// Same thirty-value answer space as the circumcenter: the incenter
	// coordinates are (k, k), so the question count follows k directly.
	k := 1 + rand.Intn(30)
	b, c, hyp := 3*k, 4*k, 5*k
	r := (b + c - hyp) / 2
	facts := map[string]string{}
	w10gI(facts, "a", b)
	w10gI(facts, "b", c)
	w10gI(facts, "c", hyp)
	w10gI(facts, "r", r)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo tem catetos %d e %d e hipotenusa %d. Qual é o seu raio da circunferência inscrita?", b, c, hyp), strconv.Itoa(r), fmt.Sprintf("Para um triângulo retângulo r = (a + b - c)/2 = (%d + %d - %d)/2 = %d.", b, c, hyp, r), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo com catetos %d e %d tem incentro em (%d, %d). Qual é a soma das coordenadas do incentro?", b, c, r, r), strconv.Itoa(2*r), fmt.Sprintf("O incentro está a r de cada cateto, então a soma de suas coordenadas é %d + %d = %d.", r, r, 2*r), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um triângulo retângulo tem área %d e semiperímetro %d. Qual é o seu raio da circunferência inscrita?", b*c/2, (b+c+hyp)/2), strconv.Itoa(r), fmt.Sprintf("Use A = rs, então r = A/s = %d/%d = %d.", b*c/2, (b+c+hyp)/2, r), facts)
	}
}

type w10gCevaGen struct{}

func (g *w10gCevaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	x, y, z := 1+rand.Intn(5), 1+rand.Intn(5), 1+rand.Intn(5)
	product := x * y * z
	facts := map[string]string{}
	w10gI(facts, "a", x)
	w10gI(facts, "b", y)
	w10gI(facts, "c", z)
	w10gI(facts, "product", product)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Três cevianas têm razões %d, %d e %d. Qual é o produto de Ceva delas?", x, y, z), strconv.Itoa(product), fmt.Sprintf("Multiplique as três razões: %d x %d x %d = %d.", x, y, z, product), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Três cevianas têm produto %d. Duas razões são %d e %d. Qual é a terceira razão?", product, x, y), strconv.Itoa(z), fmt.Sprintf("Divida o produto pelas duas razões conhecidas: %d / (%d x %d) = %d.", product, x, y, z), facts)
	default:
		need := 1.0 / float64(x*y)
		return w10gP(o, fmt.Sprintf("Duas razões de cevianas são %d e %d. Qual terceira razão faz o produto de Ceva ser igual a 1?", x, y), strconv.FormatFloat(need, 'f', -1, 64), fmt.Sprintf("O produto é %d x %d x r = 1, então r = 1/%d = %s.", x, y, x*y, strconv.FormatFloat(need, 'f', -1, 64)), facts)
	}
}

type w10gApolloniusGen struct{}

func (g *w10gApolloniusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {6, 8, 10}, {7, 24, 25}, {8, 15, 17}, {9, 12, 15}, {9, 40, 41}, {12, 16, 20}, {12, 35, 37}, {20, 21, 29}, {28, 45, 53}}
	t := triples[rand.Intn(len(triples))]
	d, h, s := t[0], t[1], t[2]
	facts := map[string]string{}
	w10gI(facts, "a", d)
	w10gI(facts, "b", h)
	w10gI(facts, "c", s)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um triângulo isósceles tem base %d e lados iguais %d. Qual é o comprimento da mediana relativa à base?", 2*d, s), strconv.Itoa(h), fmt.Sprintf("A mediana divide a base em %d. Pelo teorema de Pitágoras, seu comprimento é %d.", d, h), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um triângulo isósceles tem metade da base %d e mediana %d. Qual é cada lado igual?", d, h), strconv.Itoa(s), fmt.Sprintf("O lado é a hipotenusa de um triângulo retângulo com catetos %d e %d: %d.", d, h, s), facts)
	default:
		return w10gP(o, fmt.Sprintf("Para um triângulo isósceles com metade da base %d e lado igual %d, qual é o quadrado da mediana?", d, s), strconv.Itoa(s*s-d*d), fmt.Sprintf("Apollonius dá m^2 = s^2 - d^2 = %d - %d = %d.", s*s, d*d, s*s-d*d), facts)
	}
}

type w10gSagittaGen struct{}

func (g *w10gSagittaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	rows := [][3]int{{5, 1, 3}, {5, 2, 4}, {10, 2, 6}, {13, 1, 5}, {13, 8, 12}, {17, 2, 8}, {17, 9, 15}, {25, 1, 7}, {25, 18, 24}, {29, 8, 20}, {29, 9, 21}, {41, 1, 9}, {41, 32, 40}}
	row := rows[rand.Intn(len(rows))]
	r, s, a := row[0], row[1], row[2]
	facts := map[string]string{}
	w10gI(facts, "a", a)
	w10gI(facts, "b", s)
	w10gI(facts, "c", r)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Uma circunferência tem uma corda de comprimento %d e uma flecha de %d. Qual é o seu raio?", 2*a, s), strconv.Itoa(r), fmt.Sprintf("Use R = (a^2 + s^2)/(2s) com metade da corda %d: (%d + %d)/(%d) = %d.", a, a*a, s*s, 2*s, r), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Uma circunferência tem raio %d e uma corda de comprimento %d. Qual é a flecha?", r, 2*a), strconv.Itoa(s), fmt.Sprintf("A distância do centro à corda é %d. A flecha é %d - %d = %d.", r-s, r, r-s, s), facts)
	default:
		return w10gP(o, fmt.Sprintf("Uma circunferência tem raio %d e flecha %d. Qual é o comprimento da corda?", r, s), strconv.Itoa(2*a), fmt.Sprintf("Metade da corda é sqrt(R^2 - (R-s)^2) = %d, então a corda é %d.", a, 2*a), facts)
	}
}

type w10gRadicalAxisGen struct{}

func (g *w10gRadicalAxisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	d := 2 * (2 + rand.Intn(6))
	r := 3 + rand.Intn(8)
	intersections := 2
	if d == 2*r {
		intersections = 1
	} else if d > 2*r {
		intersections = 0
	}
	x := d / 2
	facts := map[string]string{}
	w10gI(facts, "a", d)
	w10gI(facts, "b", r)
	w10gI(facts, "c", intersections)
	w10gI(facts, "x", x)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Duas circunferências têm raios iguais %d e centros distantes (%d, 0). Qual é a coordenada x do seu eixo radical?", r, d), strconv.Itoa(x), fmt.Sprintf("Raios iguais colocam o eixo radical no ponto médio entre os centros: %d/2 = %d.", d, x), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Duas circunferências iguais têm raio %d e centros distantes %d. No centro esquerdo, qual é a diferença das duas potências?", r, d), strconv.Itoa(d*d), fmt.Sprintf("A diferença de potências é 2dx - d^2 em x = 0, que é %d.", d*d), facts)
	default:
		return w10gP(o, fmt.Sprintf("Duas circunferências têm raio %d e centros distantes %d. Quantos pontos de interseção elas têm?", r, d), strconv.Itoa(intersections), fmt.Sprintf("Compare a distância entre centros %d com o dobro do raio %d: as circunferências se encontram em %d ponto(s).", d, 2*r, intersections), facts)
	}
}

type w10gDiagonalGen struct{}

func (g *w10gDiagonalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	n := 5 + rand.Intn(16)
	diag := n * (n - 3) / 2
	segments := n * (n - 1) / 2
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", diag)
	w10gI(facts, "c", segments)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Quantas diagonais tem um %d-gono convexo?", n), strconv.Itoa(diag), fmt.Sprintf("Use n(n-3)/2 = %d x %d / 2 = %d.", n, n-3, diag), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um polígono convexo tem %d diagonais. Quantos lados ele tem?", diag), strconv.Itoa(n), fmt.Sprintf("Resolva n(n-3)/2 = %d; a solução positiva é n = %d.", diag, n), facts)
	default:
		return w10gP(o, fmt.Sprintf("Quantos segmentos unem pares de vértices em um %d-gono convexo?", n), strconv.Itoa(segments), fmt.Sprintf("Use n(n-1)/2 = %d x %d / 2 = %d.", n, n-1, segments), facts)
	}
}

type w10gTessellationGen struct{}

func (g *w10gTessellationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	n := 3 + rand.Intn(10)
	if o == 3 {
		n = []int{3, 4, 6}[rand.Intn(3)]
	}
	sum := (n - 2) * 180
	angle := sum / n
	used := 1 + rand.Intn(2*n/(n-2)-1)
	remain := 360 - used*angle
	facts := map[string]string{}
	w10gI(facts, "a", n)
	w10gI(facts, "b", sum)
	w10gI(facts, "c", angle)
	w10gI(facts, "used", used)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Qual é a soma dos ângulos internos de um %d-gono?", n), strconv.Itoa(sum), fmt.Sprintf("Use (n-2)180 = (%d - 2)180 = %d.", n, sum), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Qual é cada ângulo interno de um polígono regular de %d lados?", n), strconv.Itoa(angle), fmt.Sprintf("Divida a soma dos ângulos por n: %d/%d = %d.", sum, n, angle), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um vértice já tem %d polígonos regulares de %d lados se encontrando nele. Quantos graus restam antes que os ângulos completem 360?", used, n), strconv.Itoa(remain), fmt.Sprintf("Cada ângulo interno é %d graus. Após %d cópias, o ângulo restante é 360 - %d x %d = %d.", angle, used, used, angle, remain), facts)
	}
}

func w10gSquareTerm(term string, center int) string {
	if center == 0 {
		return term + "^2"
	}
	return fmt.Sprintf("(%s - %d)^2", term, center)
}

type w10gSphereGen struct{}

func (g *w10gSphereGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	h, k, l := rand.Intn(9), rand.Intn(9), rand.Intn(9)
	r := 2 + rand.Intn(14)
	px, py, pz := h+r, k, l
	if rand.Intn(2) == 0 {
		px, py, pz = h+1, k+2, l+2
	}
	dist2 := (px-h)*(px-h) + (py-k)*(py-k) + (pz-l)*(pz-l)
	facts := map[string]string{}
	w10gI(facts, "a", h)
	w10gI(facts, "b", k)
	w10gI(facts, "c", l)
	w10gI(facts, "r", r)
	w10gI(facts, "dist2", dist2)
	w10gI(facts, "px", px)
	w10gI(facts, "py", py)
	w10gI(facts, "pz", pz)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Uma esfera tem equação %s + %s + %s = %d. Qual é o seu raio?", w10gSquareTerm("x", h), w10gSquareTerm("y", k), w10gSquareTerm("z", l), r*r), strconv.Itoa(r), fmt.Sprintf("O lado direito é r^2 = %d, então r = %d.", r*r, r), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Uma esfera tem equação %s + %s + %s = %d. Qual é a coordenada x do seu centro?", w10gSquareTerm("x", h), w10gSquareTerm("y", k), w10gSquareTerm("z", l), r*r), strconv.Itoa(h), fmt.Sprintf("O centro é (%d, %d, %d), então sua coordenada x é %d.", h, k, l, h), facts)
	default:
		return w10gP(o, fmt.Sprintf("Uma esfera tem centro (%d, %d, %d) e raio %d. Qual é a distância ao quadrado do centro até (%d, %d, %d)?", h, k, l, r, px, py, pz), strconv.Itoa(dist2), fmt.Sprintf("Some as diferenças ao quadrado das coordenadas: %d.", dist2), facts)
	}
}

type w10gCompositionGen struct{}

func (g *w10gCompositionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	x, y := -6+rand.Intn(13), -6+rand.Intn(13)
	tx, ty := -5+rand.Intn(11), -5+rand.Intn(11)
	facts := map[string]string{}
	w10gI(facts, "a", x)
	w10gI(facts, "b", y)
	w10gI(facts, "c", tx)
	w10gI(facts, "tx", tx)
	w10gI(facts, "ty", ty)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Transle (%d, %d) por (%d, %d) e depois por (%d, %d). Qual é a soma das coordenadas finais?", x, y, tx, ty, -tx, -ty), strconv.Itoa(x+y), fmt.Sprintf("As translações se cancelam, restando (%d, %d), cujas coordenadas somam %d.", x, y, x+y), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Rotacione (%d, %d) em 90 graus no sentido anti-horário e depois transle por (%d, %d). Qual é a coordenada x final?", x, y, tx, ty), strconv.Itoa(-y+tx), fmt.Sprintf("A rotação resulta em (%d, %d); somando a translação, obtém-se x = %d.", -y, x, -y+tx), facts)
	default:
		return w10gP(o, fmt.Sprintf("Após transladar por (%d, %d), um ponto tem coordenada y %d. Qual era sua coordenada y original?", tx, ty, y+ty), strconv.Itoa(y), fmt.Sprintf("Subtraia a translação: %d - (%d) = %d.", y+ty, ty, y), facts)
	}
}

type w10gIsometryGen struct{}

func (g *w10gIsometryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	x1, y1 := -5+rand.Intn(11), -5+rand.Intn(11)
	x2, y2 := -5+rand.Intn(11), -5+rand.Intn(11)
	dx, dy := x2-x1, y2-y1
	dist2 := dx*dx + dy*dy
	facts := map[string]string{}
	w10gI(facts, "a", x1)
	w10gI(facts, "b", y1)
	w10gI(facts, "c", dist2)
	w10gI(facts, "x2", x2)
	w10gI(facts, "y2", y2)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Uma translação move (%d, %d) para (%d, %d). Qual é a distância ao quadrado entre os pontos?", x1, y1, x2, y2), strconv.Itoa(dist2), fmt.Sprintf("Some as diferenças ao quadrado: (%d)^2 + (%d)^2 = %d.", dx, dy, dist2), facts)
	case 2:
		area := 3 + rand.Intn(20)
		w10gI(facts, "area", area)
		return w10gP(o, fmt.Sprintf("Uma rotação de 180 graus é aplicada a uma figura de área %d. Qual é a área da imagem?", area), strconv.Itoa(area), "Uma rotação é uma isometria, então a área não muda.", facts)
	default:
		return w10gP(o, fmt.Sprintf("Reflita o ponto (%d, %d) em relação ao eixo x. Qual é a coordenada y de sua imagem?", x1, y1), strconv.Itoa(-y1), fmt.Sprintf("A reflexão em relação ao eixo x transforma y em -y, então a imagem tem y = %d.", -y1), facts)
	}
}

type w10gHemisphereGen struct{}

func (g *w10gHemisphereGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	r := 2 + rand.Intn(14)
	facts := map[string]string{}
	w10gI(facts, "a", r)
	w10gI(facts, "b", r)
	w10gI(facts, "c", r)
	switch o {
	case 1:
		v := 2 * r * r * r
		return w10gP(o, fmt.Sprintf("Use pi = 3. Qual é o volume de um hemisfério de raio %d?", r), strconv.Itoa(v), fmt.Sprintf("O volume é (2/3) x 3 x %d^3 = %d.", r, v), facts)
	case 2:
		v := 6 * r * r
		return w10gP(o, fmt.Sprintf("Use pi = 3. Qual é a área da superfície curva de um hemisfério de raio %d?", r), strconv.Itoa(v), fmt.Sprintf("A área curva é 2 x 3 x %d^2 = %d.", r, v), facts)
	default:
		v := 9 * r * r
		return w10gP(o, fmt.Sprintf("Use pi = 3. Qual é a área total da superfície de um hemisfério de raio %d?", r), strconv.Itoa(v), fmt.Sprintf("A área total é 3 x 3 x %d^2 = %d.", r, v), facts)
	}
}

type w10gDensityGen struct{}

func (g *w10gDensityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10GOrd(ctx)
	density := 2 + rand.Intn(9)
	volume := 2 + rand.Intn(19)
	mass := density * volume
	facts := map[string]string{}
	w10gI(facts, "a", mass)
	w10gI(facts, "b", volume)
	w10gI(facts, "c", density)
	switch o {
	case 1:
		return w10gP(o, fmt.Sprintf("Um sólido tem massa %d gramas e volume %d centímetros cúbicos. Qual é a sua densidade em gramas por centímetro cúbico?", mass, volume), strconv.Itoa(density), fmt.Sprintf("Divida a massa pelo volume: %d/%d = %d.", mass, volume, density), facts)
	case 2:
		return w10gP(o, fmt.Sprintf("Um material tem densidade %d gramas por centímetro cúbico e volume %d centímetros cúbicos. Qual é a sua massa?", density, volume), strconv.Itoa(mass), fmt.Sprintf("Multiplique a densidade pelo volume: %d x %d = %d.", density, volume, mass), facts)
	default:
		return w10gP(o, fmt.Sprintf("Um sólido tem massa %d gramas e densidade %d gramas por centímetro cúbico. Qual é o seu volume?", mass, density), strconv.Itoa(volume), fmt.Sprintf("Divida a massa pela densidade: %d/%d = %d.", mass, density, volume), facts)
	}
}
