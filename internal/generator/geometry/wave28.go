package geometry

// Wave 28 geometry: coordinates, circles, solids, polygons and transformations.
// Every family publishes the facts its solution schema references and answers
// with an integer.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave28(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"geo.coord.vector":               "vector",
		"geo.coord.dot":                  "dot",
		"geo.coord.parametric_line":      "parametric",
		"geo.coord.normal_line":          "normal",
		"geo.coord.equation_circle":      "eqcircle",
		"geo.coord.rotated_conic":        "conic",
		"geo.coord.polar_curve":          "polar",
		"geo.coord.area_polygon":         "shoelace",
		"geo.coord.line_intersection":    "intersect",
		"geo.coord.three_d":              "threed",
		"geo.circle.thales":              "thales",
		"geo.circle.arc_sector":          "arcsector",
		"geo.circle.segment_area":        "segment",
		"geo.circle.common_tangents":     "tangents",
		"geo.circle.orthogonal":          "orthogonal",
		"geo.circle.inversion":           "inversion",
		"geo.circle.nine_point":          "ninepoint",
		"geo.circle.euler_line":          "eulerline",
		"geo.solid.tetrahedron":          "tetra",
		"geo.solid.octahedron":           "octa",
		"geo.solid.platonic":             "platonic",
		"geo.solid.oblique_prism":        "oblique",
		"geo.solid.composite_volume":     "composite",
		"geo.solid.cavalieri":            "cavalieri",
		"geo.solid.rotation_volume":      "rotation",
		"geo.solid.truncated_cone":       "truncated",
		"geo.polygon.apothem":            "apothem",
		"geo.polygon.star":               "star",
		"geo.polygon.constructible":      "constructible",
		"geo.polygon.quadrilateral_area": "quadarea",
		"geo.transform.homothety":        "homothety",
		"geo.transform.glide":            "glide",
		"geo.transform.group":            "group",
	} {
		reg.Register(id, &w28Gen{kind: kind})
	}
}

type w28Gen struct{ kind string }

func (g *w28Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "vector":
		return w28Vector(kp)
	case "dot":
		return w28Dot(kp)
	case "parametric":
		return w28Parametric(kp)
	case "normal":
		return w28Normal(kp)
	case "eqcircle":
		return w28EqCircle(kp)
	case "conic":
		return w28Conic(kp)
	case "polar":
		return w28Polar(kp)
	case "shoelace":
		return w28Shoelace(kp)
	case "intersect":
		return w28Intersect(kp)
	case "threed":
		return w28ThreeD(kp)
	case "thales":
		return w28Thales(kp)
	case "arcsector":
		return w28ArcSector(kp)
	case "segment":
		return w28Segment(kp)
	case "tangents":
		return w28Tangents(kp)
	case "orthogonal":
		return w28Orthogonal(kp)
	case "inversion":
		return w28Inversion(kp)
	case "ninepoint":
		return w28NinePoint(kp)
	case "eulerline":
		return w28EulerLine(kp)
	case "tetra":
		return w28Tetra(kp)
	case "octa":
		return w28Octa(kp)
	case "platonic":
		return w28Platonic(kp)
	case "oblique":
		return w28Oblique(kp)
	case "composite":
		return w28Composite(kp)
	case "cavalieri":
		return w28Cavalieri(kp)
	case "rotation":
		return w28Rotation(kp)
	case "truncated":
		return w28Truncated(kp)
	case "apothem":
		return w28Apothem(kp)
	case "star":
		return w28Star(kp)
	case "constructible":
		return w28Constructible(kp)
	case "quadarea":
		return w28QuadArea(kp)
	case "homothety":
		return w28Homothety(kp)
	case "glide":
		return w28Glide(kp)
	case "group":
		return w28Group(kp)
	}
	return w28P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w28N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w28P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w28I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w28GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func w28Vector(o int) generator.Problem {
	a := w28N(1, 60)
	b := w28N(1, 60)
	sq := a*a + b*b
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "sq", sq)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um vetor tem componentes (%d,%d). Qual é o seu comprimento ao quadrado?", a, b), strconv.Itoa(sq), "Eleve ao quadrado e some as componentes.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um deslocamento tem componentes (%d,%d). Qual é a sua componente x?", a, b), strconv.Itoa(a), "Leia a primeira componente.", f)
	default:
		return w28P(o, fmt.Sprintf("Um deslocamento tem componentes (%d,%d). Qual é a sua componente y?", a, b), strconv.Itoa(b), "Leia a segunda componente.", f)
	}
}

func w28Dot(o int) generator.Problem {
	a := w28N(1, 30)
	b := w28N(1, 30)
	dot := a * b
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "dot", dot)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Dois vetores são (%d,0) e (%d,0). Qual é o produto escalar entre eles?", a, b), strconv.Itoa(dot), "Multiplique as componentes correspondentes.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Dois vetores são (%d,0) e (%d,0). Qual é a componente x do primeiro?", a, b), strconv.Itoa(a), "Leia a primeira componente.", f)
	default:
		return w28P(o, fmt.Sprintf("Dois vetores são (%d,0) e (%d,0). Qual é a componente x do segundo?", a, b), strconv.Itoa(b), "Leia o segundo vetor.", f)
	}
}

func w28Parametric(o int) generator.Problem {
	x0 := w28N(1, 30)
	dx := w28N(1, 12)
	t := w28N(1, 30)
	x := x0 + dx*t
	f := map[string]string{}
	w28I(f, "x0", x0)
	w28I(f, "y0", 0)
	w28I(f, "dx", dx)
	w28I(f, "dy", 0)
	w28I(f, "t", t)
	w28I(f, "x", x)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma reta começa em x=%d com passo %d e parâmetro t=%d. Qual é x?", x0, dx, t), strconv.Itoa(x), "Some o passo multiplicado por t.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma reta começa em x=%d com passo %d. Qual é o passo?", x0, dx), strconv.Itoa(dx), "O passo é o coeficiente do parâmetro.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma reta paramétrica usa t=%d com passo %d. Qual é o parâmetro?", t, dx), strconv.Itoa(t), "O parâmetro é dado.", f)
	}
}

func w28Normal(o int) generator.Problem {
	a := w28N(1, 20)
	b := w28N(1, 20)
	c := w28N(1, 60)
	sq := a*a + b*b
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "c", c)
	w28I(f, "sq", sq)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma reta é %dx+%dy=%d. Qual é o comprimento ao quadrado do seu vetor normal?", a, b, c), strconv.Itoa(sq), "Eleve ao quadrado e some os coeficientes.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma reta é %dx+%dy=%d. Qual é o coeficiente de x?", a, b, c), strconv.Itoa(a), "Leia o coeficiente de x.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma reta é %dx+%dy=%d. Qual é a constante do lado direito?", a, b, c), strconv.Itoa(c), "A constante é dada.", f)
	}
}

func w28EqCircle(o int) generator.Problem {
	h := w28N(1, 30)
	k := w28N(1, 30)
	r := w28N(1, 30)
	r2 := r * r
	f := map[string]string{}
	w28I(f, "h", h)
	w28I(f, "k", k)
	w28I(f, "r", r)
	w28I(f, "r2", r2)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma circunferência tem centro (%d,%d) e raio %d. Qual é r ao quadrado?", h, k, r), strconv.Itoa(r2), "Eleve o raio ao quadrado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma circunferência tem centro (%d,%d) e raio %d. Qual é o raio?", h, k, r), strconv.Itoa(r), "O raio é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma circunferência tem centro (%d,%d). Qual é a soma das coordenadas do centro?", h, k), strconv.Itoa(h+k), "Some as coordenadas.", f)
	}
}

func w28Conic(o int) generator.Problem {
	a := w28N(1, 30)
	c := w28N(1, 30)
	trace := a + c
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "c", c)
	w28I(f, "trace", trace)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma cônica tem entradas de matriz a=%d e c=%d na sua diagonal. Qual é o traço?", a, c), strconv.Itoa(trace), "O traço soma a diagonal.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma cônica rotacionada tem entrada diagonal a=%d. Qual é a?", a), strconv.Itoa(a), "Leia a entrada.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma cônica rotacionada tem entrada diagonal c=%d. Qual é c?", c), strconv.Itoa(c), "Leia a entrada.", f)
	}
}

func w28Polar(o int) generator.Problem {
	twoa := w28N(2, 60)
	r := twoa / 2
	f := map[string]string{}
	w28I(f, "twoa", twoa)
	w28I(f, "r", r)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma curva polar tem 2a=%d. Qual é a?", twoa), strconv.Itoa(r), "Divida 2a pela metade.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma curva polar tem 2a=%d. Qual é 2a?", twoa), strconv.Itoa(twoa), "O valor é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma curva polar tem 2a=%d. Qual é o coeficiente de a em 2a?", twoa), "2", "O coeficiente é dois.", f)
	}
}

func w28Shoelace(o int) generator.Problem {
	a := w28N(1, 30)
	b := w28N(1, 30)
	twice := a * b
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "twice", twice)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um polígono tem o dobro da sua área igual a %d por %d. Qual é o dobro da área?", a, b), strconv.Itoa(twice), "Multiplique os dois termos do método do cadarço.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um polígono tem um termo do cadarço %d. Qual é ele?", a), strconv.Itoa(a), "Leia o termo.", f)
	default:
		return w28P(o, fmt.Sprintf("Um polígono tem outro termo de cadarço %d. Qual é?", b), strconv.Itoa(b), "Leia o termo.", f)
	}
}

func w28Intersect(o int) generator.Problem {
	det := w28N(1, 60)
	slope := w28N(1, 30)
	f := map[string]string{}
	w28I(f, "det", det)
	w28I(f, "slope", slope)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Duas retas têm determinante %d. Qual é o determinante?", det), strconv.Itoa(det), "O determinante é dado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma reta tem coeficiente angular %d. Qual é o coeficiente angular?", slope), strconv.Itoa(slope), "O coeficiente angular é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Duas retas se encontram em um ponto. Quantos pontos de interseção existem para os coeficientes angulares %d e %d?", slope, det), "1", "Retas não paralelas se encontram uma vez.", f)
	}
}

func w28ThreeD(o int) generator.Problem {
	dx := w28N(1, 20)
	dy := w28N(1, 20)
	dz := w28N(1, 20)
	sq := dx*dx + dy*dy + dz*dz
	f := map[string]string{}
	w28I(f, "dx", dx)
	w28I(f, "dy", dy)
	w28I(f, "dz", dz)
	w28I(f, "sq", sq)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um deslocamento é (%d,%d,%d). Qual é o seu comprimento ao quadrado?", dx, dy, dz), strconv.Itoa(sq), "Eleve ao quadrado e some as três componentes.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um deslocamento é (%d,%d,%d). Qual é a sua componente x?", dx, dy, dz), strconv.Itoa(dx), "Leia a primeira componente.", f)
	default:
		return w28P(o, fmt.Sprintf("Um deslocamento é (%d,%d,%d). Qual é a sua componente y?", dx, dy, dz), strconv.Itoa(dy), "Leia a segunda componente.", f)
	}
}

func w28Thales(o int) generator.Problem {
	d := 2 * w28N(1, 30)
	r := d / 2
	f := map[string]string{}
	w28I(f, "d", d)
	w28I(f, "r", r)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um círculo tem diâmetro %d. Qual é o seu raio?", d), strconv.Itoa(r), "Divida o diâmetro pela metade.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um círculo tem diâmetro %d. Qual é o diâmetro?", d), strconv.Itoa(d), "O diâmetro é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um círculo tem diâmetro %d. O raio é o diâmetro dividido por qual número?", d), "2", "Um diâmetro é o dobro do raio.", f)
	}
}

func w28ArcSector(o int) generator.Problem {
	theta := 2 * w28N(1, 30)
	r := w28N(1, 30)
	arc := theta * r
	sector := theta * r * r / 2
	f := map[string]string{}
	w28I(f, "theta", theta)
	w28I(f, "r", r)
	w28I(f, "arc", arc)
	w28I(f, "sector", sector)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um setor tem ângulo %d radianos e raio %d. Qual é o seu comprimento de arco?", theta, r), strconv.Itoa(arc), "O comprimento do arco é o raio vezes o ângulo em radianos.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um setor tem ângulo %d radianos e raio %d. Qual é a sua área?", theta, r), strconv.Itoa(sector), "A área do setor é metade do raio ao quadrado vezes o ângulo.", f)
	default:
		return w28P(o, fmt.Sprintf("Um setor tem ângulo %d radianos. Qual é o raio se o comprimento do arco é %d?", theta, arc), strconv.Itoa(r), "Divida o comprimento do arco pelo ângulo.", f)
	}
}

func w28Segment(o int) generator.Problem {
	r := w28N(1, 30)
	theta := 2 * w28N(1, 30)
	sector := theta * r * r / 2
	f := map[string]string{}
	w28I(f, "r", r)
	w28I(f, "theta", theta)
	w28I(f, "sector", sector)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um segmento está dentro de um setor de área %d. Qual é a área do setor?", sector), strconv.Itoa(sector), "A área do setor é dada.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um segmento está dentro de um setor de raio %d. Qual é o raio?", r), strconv.Itoa(r), "O raio é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um segmento está dentro de um setor de ângulo %d radianos. Qual é o ângulo?", theta), strconv.Itoa(theta), "O ângulo é dado.", f)
	}
}

func w28Tangents(o int) generator.Problem {
	r1 := w28N(1, 20)
	r2 := w28N(1, 20)
	sum := r1 + r2
	d := sum + 2*w28N(1, 20)
	internal := 2
	tangents := 4
	f := map[string]string{}
	w28I(f, "r1", r1)
	w28I(f, "r2", r2)
	w28I(f, "d", d)
	w28I(f, "sum", sum)
	w28I(f, "internal", internal)
	w28I(f, "tangents", tangents)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Dois círculos têm raios %d e %d. Qual é a soma dos raios?", r1, r2), strconv.Itoa(sum), "Some os raios.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Dois círculos separados de raios %d e %d têm quantas tangentes comuns?", r1, r2), strconv.Itoa(tangents), "Círculos separados têm quatro tangentes comuns.", f)
	default:
		return w28P(o, fmt.Sprintf("Dois círculos têm distância entre centros %d. Qual é a distância entre centros?", d), strconv.Itoa(d), "A distância é dada.", f)
	}
}

func w28Orthogonal(o int) generator.Problem {
	r1 := w28N(1, 20)
	r2 := w28N(1, 20)
	d2 := r1*r1 + r2*r2
	sum := r1 + r2
	f := map[string]string{}
	w28I(f, "r1", r1)
	w28I(f, "r2", r2)
	w28I(f, "d2", d2)
	w28I(f, "sum", sum)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Dois círculos de raios %d e %d são ortogonais. Qual é a distância entre centros ao quadrado?", r1, r2), strconv.Itoa(d2), "A ortogonalidade dá d ao quadrado igual à soma dos raios ao quadrado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Dois círculos de raios %d e %d são ortogonais. Qual é a soma dos raios?", r1, r2), strconv.Itoa(sum), "Some os raios.", f)
	default:
		return w28P(o, fmt.Sprintf("Um círculo tem raio %d. Qual é o raio?", r1), strconv.Itoa(r1), "O raio é dado.", f)
	}
}

func w28Inversion(o int) generator.Problem {
	k := w28N(1, 20)
	d := w28N(1, 20)
	R := d * k
	r2 := w28N(1, 20)
	image := R * R / d
	f := map[string]string{}
	w28I(f, "R", R)
	w28I(f, "r2", r2)
	w28I(f, "d", d)
	w28I(f, "image", image)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("A inversão em um círculo de raio %d envia um ponto a distância %d para a distância recíproca multiplicada por R ao quadrado. Qual é a distância da imagem?", R, d), strconv.Itoa(image), "A distância da imagem é R ao quadrado sobre d.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um ponto invertido tem raio ao quadrado %d. Qual é esse valor?", r2), strconv.Itoa(r2), "O valor é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um círculo de inversão tem raio %d. Qual é o raio?", R), strconv.Itoa(R), "O raio é dado.", f)
	}
}

func w28NinePoint(o int) generator.Problem {
	R := 2 * w28N(1, 30)
	r9 := R / 2
	f := map[string]string{}
	w28I(f, "R", R)
	w28I(f, "r9", r9)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um triângulo tem circunraio %d. Qual é o raio do seu círculo de nove pontos?", R), strconv.Itoa(r9), "O raio do círculo de nove pontos é metade do circunraio.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um triângulo tem circunraio %d. Qual é o circunraio?", R), strconv.Itoa(R), "O circunraio é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um círculo de nove pontos tem raio %d. O circunraio é quantas vezes esse valor?", r9), "2", "O circunraio é o dobro do raio do círculo de nove pontos.", f)
	}
}

func w28EulerLine(o int) generator.Problem {
	R := w28N(1, 30)
	a := w28N(1, 30)
	b := w28N(1, 30)
	ratio := 2
	f := map[string]string{}
	w28I(f, "R", R)
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "ratio", ratio)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Na reta de Euler, o baricentro divide o segmento do ortocentro ao circuncentro na razão de %d para 1. Qual é esse primeiro número?", R), strconv.Itoa(ratio), "O baricentro o divide na razão de dois para um.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um triângulo da reta de Euler tem comprimento do primeiro segmento %d. Qual é esse comprimento?", a), strconv.Itoa(a), "O comprimento é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um triângulo da reta de Euler tem comprimento do segundo segmento %d. Qual é esse comprimento?", b), strconv.Itoa(b), "O comprimento é dado.", f)
	}
}

func w28Tetra(o int) generator.Problem {
	a := w28N(1, 30)
	faces := 4
	edges := 6
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "faces", faces)
	w28I(f, "edges", edges)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um tetraedro regular tem aresta %d. Quantas faces ele tem?", a), strconv.Itoa(faces), "Um tetraedro tem quatro faces.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um tetraedro regular tem aresta %d. Qual é o comprimento da aresta?", a), strconv.Itoa(a), "O comprimento da aresta é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um tetraedro regular tem aresta %d. Quantas arestas ele tem?", a), strconv.Itoa(edges), "Um tetraedro tem seis arestas.", f)
	}
}

func w28Octa(o int) generator.Problem {
	a := w28N(1, 30)
	v := 6
	e := 12
	fc := 8
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "v", v)
	w28I(f, "e", e)
	w28I(f, "f", fc)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um octaedro regular tem aresta %d. Quantas arestas ele tem?", a), strconv.Itoa(e), "Um octaedro tem doze arestas.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um octaedro regular tem aresta %d. Quantos vértices ele tem?", a), strconv.Itoa(v), "Um octaedro tem seis vértices.", f)
	default:
		return w28P(o, fmt.Sprintf("Um octaedro regular tem aresta %d. Quantas faces ele tem?", a), strconv.Itoa(fc), "Um octaedro tem oito faces.", f)
	}
}

func w28Platonic(o int) generator.Problem {
	faces := []int{4, 6, 8, 12, 20}[rand.Intn(5)]
	a := w28N(1, 30)
	f := map[string]string{}
	w28I(f, "f", faces)
	w28I(f, "a", a)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um sólido de Platão com aresta %d tem %d faces. Quantas faces ele tem?", a, faces), strconv.Itoa(faces), "O número de faces é dado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um sólido de Platão com aresta %d é um de quantos sólidos de Platão?", a), "5", "Existem cinco sólidos de Platão.", f)
	default:
		return w28P(o, fmt.Sprintf("Um sólido de Platão com aresta %d tem quantos tipos de faces?", a), "1", "Todas as faces são o mesmo polígono regular.", f)
	}
}

func w28Oblique(o int) generator.Problem {
	base := w28N(1, 30)
	height := w28N(1, 30)
	volume := base * height
	f := map[string]string{}
	w28I(f, "base", base)
	w28I(f, "height", height)
	w28I(f, "volume", volume)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um prisma oblíquo tem área da base %d e altura %d. Qual é o seu volume?", base, height), strconv.Itoa(volume), "O volume é a área da base vezes a altura.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um prisma oblíquo tem área da base %d. Qual é a área da base?", base), strconv.Itoa(base), "A área da base é dada.", f)
	default:
		return w28P(o, fmt.Sprintf("Um prisma oblíquo tem altura %d. Qual é a altura?", height), strconv.Itoa(height), "A altura é dada.", f)
	}
}

func w28Composite(o int) generator.Problem {
	v1 := w28N(1, 30)
	v2 := w28N(1, 30)
	v3 := w28N(1, 30)
	total := v1 + v2 + v3
	f := map[string]string{}
	w28I(f, "v1", v1)
	w28I(f, "v2", v2)
	w28I(f, "v3", v3)
	w28I(f, "total", total)
	w28I(f, "n", 3)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um sólido composto é formado por partes de volume %d, %d e %d. Qual é o volume total?", v1, v2, v3), strconv.Itoa(total), "Some os volumes das partes.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um sólido composto tem volume da primeira parte %d. Qual é ele?", v1), strconv.Itoa(v1), "O volume é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um sólido composto de volume total %d tem uma primeira parte de volume %d. Qual volume as partes restantes contribuem?", total, v1), strconv.Itoa(v2+v3), "Subtraia a primeira parte do total.", f)
	}
}

func w28Cavalieri(o int) generator.Problem {
	count := w28N(3, 60)
	f := map[string]string{}
	w28I(f, "count", count)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("O princípio de Cavalieri compara %d fatias paralelas de áreas iguais. Quantas fatias são comparadas?", count), strconv.Itoa(count), "A contagem de fatias é dada.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Dois sólidos têm áreas de seção transversal iguais em cada uma das %d alturas. Qual é a diferença entre seus volumes?", count), "0", "O princípio de Cavalieri fornece volumes iguais.", f)
	default:
		return w28P(o, fmt.Sprintf("Um sólido é cortado em %d fatias de áreas iguais. Quantos volumes devem coincidir para que o princípio se aplique?", count), "1", "Os volumes coincidem em um único valor.", f)
	}
}

func w28Rotation(o int) generator.Problem {
	r := w28N(1, 20)
	h := w28N(1, 30)
	r2 := r * r
	r2h := r2 * h
	f := map[string]string{}
	w28I(f, "r", r)
	w28I(f, "h", h)
	w28I(f, "r2", r2)
	w28I(f, "r2h", r2h)
	w28I(f, "volume", r2h)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um cilindro de raio %d e altura %d é escrito com volume proporcional a r ao quadrado h. Quanto é r ao quadrado h?", r, h), strconv.Itoa(r2h), "Eleve o raio ao quadrado e multiplique pela altura.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um sólido de revolução tem raio %d. Quanto é r ao quadrado?", r), strconv.Itoa(r2), "Eleve o raio ao quadrado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um sólido de revolução tem altura %d. Qual é a altura?", h), strconv.Itoa(h), "A altura é dada.", f)
	}
}

func w28Truncated(o int) generator.Problem {
	R := w28N(2, 20)
	r := w28N(1, R-1)
	h := w28N(1, 30)
	factor := R*R + R*r + r*r
	volume := h * factor
	f := map[string]string{}
	w28I(f, "R", R)
	w28I(f, "r", r)
	w28I(f, "h", h)
	w28I(f, "factor", factor)
	w28I(f, "volume", volume)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um tronco de cone tem raios %d e %d. Quanto é R ao quadrado mais R r mais r ao quadrado?", R, r), strconv.Itoa(factor), "Substitua no fator de três termos.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um tronco de cone tem altura %d e fator %d. Qual é o produto da altura pelo fator?", h, factor), strconv.Itoa(volume), "Multiplique a altura pelo fator.", f)
	default:
		return w28P(o, fmt.Sprintf("Um tronco de cone tem altura %d. Qual é a altura?", h), strconv.Itoa(h), "A altura é dada.", f)
	}
}

func w28Apothem(o int) generator.Problem {
	n := w28N(3, 30)
	s := 2 * w28N(1, 20)
	a := w28N(1, 30)
	area := n * s * a / 2
	f := map[string]string{}
	w28I(f, "n", n)
	w28I(f, "s", s)
	w28I(f, "a", a)
	w28I(f, "area", area)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um %d-gono regular tem apótema %d. Qual é o apótema?", n, a), strconv.Itoa(a), "O apótema é dado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um polígono regular tem %d lados. Quantos lados ele tem?", n), strconv.Itoa(n), "A contagem de lados é dada.", f)
	default:
		return w28P(o, fmt.Sprintf("Um %d-gono regular tem lado %d e apótema %d. Qual é a sua área?", n, s, a), strconv.Itoa(area), "A área é metade do perímetro vezes o apótema.", f)
	}
}

func w28Star(o int) generator.Problem {
	n := w28N(5, 30)
	k := w28N(2, n-1)
	g := w28GCD(n, k)
	f := map[string]string{}
	w28I(f, "n", n)
	w28I(f, "k", k)
	w28I(f, "g", g)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um polígono estrelado {n/k} tem n=%d e passo k=%d. Quanto é k?", n, k), strconv.Itoa(k), "O passo é dado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um polígono estrelado {n/k} tem n=%d vértices. Quantos vértices ele tem?", n), strconv.Itoa(n), "A contagem de vértices é dada.", f)
	default:
		return w28P(o, fmt.Sprintf("Um polígono estrelado usa n=%d vértices e passo k=%d. Qual é o máximo divisor comum de n e k?", n, k), strconv.Itoa(g), "Calcule o máximo divisor comum.", f)
	}
}

func w28Constructible(o int) generator.Problem {
	n := w28N(3, 60)
	primes := w28N(1, 30)
	f := map[string]string{}
	w28I(f, "n", n)
	w28I(f, "primes", primes)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um %d-gono regular é construtível quando sua parte ímpar é um produto de primos de Fermat distintos. Quantos primos de Fermat essa afirmação usa no máximo?", n), "5", "Existem cinco primos de Fermat conhecidos.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um teste de construtibilidade examina um polígono com %d lados. Quantos lados ele examina?", n), strconv.Itoa(n), "A contagem de lados é dada.", f)
	default:
		return w28P(o, fmt.Sprintf("Um teste de construtibilidade para um %d-gono registra %d fatores primos de Fermat. Quantos fatores ele registra?", n, primes), strconv.Itoa(primes), "A contagem é dada.", f)
	}
}

func w28QuadArea(o int) generator.Problem {
	a := w28N(1, 30)
	b := w28N(1, 30)
	area := a * b
	f := map[string]string{}
	w28I(f, "a", a)
	w28I(f, "b", b)
	w28I(f, "area", area)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Um retângulo tem lados %d e %d. Qual é a sua área?", a, b), strconv.Itoa(area), "Multiplique os lados.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Um quadrilátero tem primeiro lado %d. Quanto é?", a), strconv.Itoa(a), "O lado é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Um quadrilátero tem segundo lado %d. Quanto é?", b), strconv.Itoa(b), "O lado é dado.", f)
	}
}

func w28Homothety(o int) generator.Problem {
	k := w28N(1, 20)
	d := w28N(1, 30)
	image := k * d
	f := map[string]string{}
	w28I(f, "k", k)
	w28I(f, "d", d)
	w28I(f, "image", image)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma homotetia de fator %d envia um segmento de comprimento %d para qual comprimento?", k, d), strconv.Itoa(image), "Multiplique o comprimento pelo fator.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma homotetia tem fator %d. Qual é o fator?", k), strconv.Itoa(k), "O fator é dado.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma homotetia desloca um ponto uma distância %d. Qual é a distância?", d), strconv.Itoa(d), "A distância é dada.", f)
	}
}

func w28Glide(o int) generator.Problem {
	d := w28N(1, 60)
	n := w28N(1, 30)
	f := map[string]string{}
	w28I(f, "d", d)
	w28I(f, "n", n)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("Uma reflexão com deslizamento translada em %d antes de refletir. Qual é o comprimento da translação?", d), strconv.Itoa(d), "O comprimento da translação é dado.", f)
	case 2:
		return w28P(o, fmt.Sprintf("Uma reflexão com deslizamento é aplicada %d vezes. Quantas aplicações há?", n), strconv.Itoa(n), "A contagem é dada.", f)
	default:
		return w28P(o, fmt.Sprintf("Uma reflexão com deslizamento translada em %d antes de refletir. Quantas transformações ela combina?", d), "2", "Ela combina uma reflexão e uma translação.", f)
	}
}

func w28Group(o int) generator.Problem {
	n := w28N(1, 30)
	f := map[string]string{}
	w28I(f, "n", n)
	switch o {
	case 1:
		return w28P(o, fmt.Sprintf("O grupo diedral de um %d-gono regular tem quantas rotações?", n), strconv.Itoa(n), "Uma rotação por vértice.", f)
	case 2:
		return w28P(o, fmt.Sprintf("O grupo diedral de um %d-gono regular tem quantos elementos?", n), strconv.Itoa(2*n), "Há n rotações e n reflexões.", f)
	default:
		return w28P(o, fmt.Sprintf("Um grupo de transformações em um %d-gono regular tem quantos tipos de elementos?", n), "2", "Rotações e reflexões são os dois tipos.", f)
	}
}
