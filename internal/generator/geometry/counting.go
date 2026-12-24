package geometry

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// geoVerdict is one statement in a count question. Every pool is written with
// exactly eight true and eight false statements so the answer spans zero to
// eight without the extremes becoming vanishingly rare.
type geoVerdict struct {
	label string
	yes   bool
	note  string
}

const geoDraw = 8

// countGeoVerdicts asks how many of eight drawn statements are true. It picks
// the answer first, then takes that many true and the rest false statements, so
// all nine answers appear with equal probability.
func countGeoVerdicts(lead string, pool []geoVerdict) generator.Problem {
	var yes, no []geoVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	count := rand.Intn(geoDraw + 1)
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })

	chosen := make([]geoVerdict, 0, geoDraw)
	chosen = append(chosen, yes[:count]...)
	chosen = append(chosen, no[:geoDraw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	question := lead
	notes := make([]string, len(chosen))
	for attempts := 0; attempts < 40; attempts++ {
		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%s) %s", string(rune('a'+i)), v.label)
			verdict := "falso"
			if v.yes {
				verdict = "verdadeiro"
			}
			notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, fmt.Sprintf("%d", count)) {
			break
		}
		count = rand.Intn(geoDraw + 1)
		chosen = chosen[:0]
		chosen = append(chosen, yes[:count]...)
		chosen = append(chosen, no[:geoDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	}

	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das 8 afirmações são verdadeiras. %s", count, strings.Join(notes, "; ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func pointsLinesProblem() generator.Problem {
	pool := []geoVerdict{{"Um ponto não tem comprimento, largura nem profundidade", true, "um ponto é adimensional"},
		{"Exatamente uma reta passa por dois pontos distintos", true, "dois pontos determinam uma única reta"},
		{"Uma reta se estende infinitamente em ambas as direções", true, "uma reta não tem extremidades"},
		{"Uma semirreta tem exatamente uma extremidade", true, "a outra direção continua infinitamente"},
		{"Um segmento de reta tem exatamente duas extremidades", true, "as extremidades delimitam um comprimento mensurável"},
		{"Pontos colineares estão sobre a mesma reta", true, "esta é a definição de colinear"},
		{"Pontos coplanares estão no mesmo plano", true, "esta é a definição de coplanar"},
		{"Duas retas distintas se intersectam em no máximo um ponto", true, "uma segunda interseção as tornaria a mesma reta"},
		{"Uma semirreta tem duas extremidades", false, "uma semirreta tem uma extremidade"},
		{"Um segmento de reta se estende infinitamente em ambas as direções", false, "um segmento é delimitado por duas extremidades"},
		{"Um ponto tem comprimento, mas não tem largura", false, "um ponto não tem tamanho algum"},
		{"Três pontos colineares sempre estão em planos diferentes", false, "uma reta está em infinitos planos, não um por ponto"},
		{"Dois pontos distintos determinam infinitas retas distintas", false, "eles determinam exatamente uma reta"},
		{"Uma reta tem exatamente uma extremidade", false, "uma reta não tem extremidades"},
		{"Retas reversas se intersectam em um ângulo reto", false, "retas reversas nunca se intersectam"},
		{"Quaisquer três pontos são sempre colineares", false, "três pontos podem formar um triângulo"}}
	var trueStatements, falseStatements []geoVerdict
	for _, v := range pool {
		if v.yes {
			trueStatements = append(trueStatements, v)
		} else {
			falseStatements = append(falseStatements, v)
		}
	}
	rand.Shuffle(len(trueStatements), func(i, j int) { trueStatements[i], trueStatements[j] = trueStatements[j], trueStatements[i] })
	rand.Shuffle(len(falseStatements), func(i, j int) { falseStatements[i], falseStatements[j] = falseStatements[j], falseStatements[i] })
	correct := trueStatements[0]
	chosenFalse := falseStatements[:3]
	p := generator.MultipleChoice("Qual destas afirmações sobre pontos, retas e planos é verdadeira?", correct.label, chosenFalse[0].label, chosenFalse[1].label, chosenFalse[2].label)
	notes := make([]string, 0, 4)
	notes = append(notes, fmt.Sprintf("%s: verdadeiro, %s", correct.label, correct.note))
	for _, v := range chosenFalse {
		notes = append(notes, fmt.Sprintf("%s: falso, %s", v.label, v.note))
	}
	p.Explanation = strings.Join(notes, "; ")
	p.Facts = map[string]string{"answer": correct.label}
	return p
}

func angleTypesProblem() generator.Problem {
	return countGeoVerdicts("Quantas destas afirmações sobre ângulos são verdadeiras?", []geoVerdict{
		{"Um ângulo agudo mede menos de 90 graus", true, "agudo significa estritamente entre 0 e 90"},
		{"Um ângulo reto mede exatamente 90 graus", true, "esta é a definição de ângulo reto"},
		{"Um ângulo obtuso mede entre 90 e 180 graus", true, "obtuso é estritamente maior que 90 e menor que 180"},
		{"Um ângulo raso mede 180 graus", true, "seus lados formam uma reta"},
		{"Ângulos complementares somam 90 graus", true, "esta é a definição de complementares"},
		{"Ângulos suplementares somam 180 graus", true, "esta é a definição de suplementares"},
		{"Ângulos opostos pelo vértice são iguais", true, "ângulos opostos formados por duas retas são congruentes"},
		{"Ângulos adjacentes em uma reta somam 180 graus", true, "eles formam um par linear"},
		{"Um ângulo agudo mede mais de 90 graus", false, "isso seria obtuso"},
		{"Um ângulo reto mede 180 graus", false, "um ângulo reto mede 90 graus"},
		{"Um ângulo obtuso mede menos de 90 graus", false, "isso seria agudo"},
		{"Um ângulo raso mede 360 graus", false, "uma volta completa é 360, um ângulo raso é 180"},
		{"Ângulos complementares somam 180 graus", false, "ângulos complementares somam 90"},
		{"Ângulos suplementares somam 90 graus", false, "ângulos suplementares somam 180"},
		{"Ângulos opostos pelo vértice são suplementares em todos os casos", false, "eles são iguais, e suplementares apenas quando cada um é 90"},
		{"Ângulos adjacentes em uma reta são sempre iguais", false, "eles somam 180, mas não precisam ser iguais"},
	})
}

func angleMeasureProblem() generator.Problem {
	switch rand.Intn(4) {
	case 0:
		a := 10 + rand.Intn(71)
		return generator.Problem{
			Question:    fmt.Sprintf("Um ângulo mede %d graus. Quantos graus a mais são necessários para atingir um ângulo reto? (digite um número)", a),
			Answer:      fmt.Sprintf("%d", 90-a),
			Explanation: fmt.Sprintf("Um ângulo reto é 90 graus, então 90 - %d = %d.", a, 90-a),
			Facts:       map[string]string{"given": fmt.Sprintf("%d", a), "missing": fmt.Sprintf("%d", 90-a)},
		}
	case 1:
		a := 91 + rand.Intn(80)
		return generator.Problem{
			Question:    fmt.Sprintf("Um ângulo mede %d graus. Quantos graus a mais são necessários para atingir um ângulo raso? (digite um número)", a),
			Answer:      fmt.Sprintf("%d", 180-a),
			Explanation: fmt.Sprintf("Um ângulo raso é 180 graus, então 180 - %d = %d.", a, 180-a),
			Facts:       map[string]string{"given": fmt.Sprintf("%d", a), "missing": fmt.Sprintf("%d", 180-a)},
		}
	case 2:
		a := 10 + rand.Intn(71)
		return generator.Problem{
			Question:    fmt.Sprintf("Dois ângulos são complementares, então somam 90 graus. Um mede %d graus. Qual é o outro? (digite um número)", a),
			Answer:      fmt.Sprintf("%d", 90-a),
			Explanation: fmt.Sprintf("Ângulos complementares somam 90, então o outro ângulo é 90 - %d = %d.", a, 90-a),
			Facts:       map[string]string{"given": fmt.Sprintf("%d", a), "missing": fmt.Sprintf("%d", 90-a)},
		}
	default:
		a := 30 + rand.Intn(121)
		return generator.Problem{
			Question:    fmt.Sprintf("Dois ângulos são suplementares. Um mede %d graus. Qual é o outro? (digite um número)", a),
			Answer:      fmt.Sprintf("%d", 180-a),
			Explanation: fmt.Sprintf("Ângulos suplementares somam 180, então o outro ângulo é 180 - %d = %d.", a, 180-a),
			Facts:       map[string]string{"given": fmt.Sprintf("%d", a), "missing": fmt.Sprintf("%d", 180-a)},
		}
	}
}

func triangleTypesProblem() generator.Problem {
	return countGeoVerdicts("Quantas destas afirmações sobre triângulos são verdadeiras?", []geoVerdict{
		{"Um triângulo equilátero tem três lados iguais", true, "todos os três lados têm o mesmo comprimento"},
		{"Um triângulo isósceles tem pelo menos dois lados iguais", true, "esta é a propriedade que o define"},
		{"Um triângulo escaleno não tem lados iguais", true, "todos os três lados têm comprimentos diferentes"},
		{"Todo triângulo equilátero é isósceles", true, "três lados iguais incluem um par de lados iguais"},
		{"Os ângulos de um triângulo somam 180 graus", true, "isso vale na geometria euclidiana"},
		{"Um triângulo com lados 3, 4 e 5 é escaleno", true, "todos os três lados são diferentes"},
		{"Um triângulo com lados 5, 5 e 6 é isósceles", true, "dois lados são iguais"},
		{"Um triângulo equilátero tem três ângulos de 60 graus", true, "180 dividido igualmente é 60"},
		{"Um triângulo escaleno tem dois lados iguais", false, "escaleno significa que não há dois lados iguais"},
		{"Um triângulo isósceles não tem lados iguais", false, "isósceles exige dois lados iguais"},
		{"Um triângulo equilátero tem exatamente dois lados iguais", false, "ele tem três lados iguais"},
		{"Os ângulos de um triângulo somam 360 graus", false, "eles somam 180"},
		{"Um triângulo com lados 3, 4 e 5 é equilátero", false, "seus lados são todos diferentes"},
		{"Um triângulo com lados 5, 5 e 6 é escaleno", false, "dois lados são iguais"},
		{"Um triângulo equilátero tem um ângulo reto", false, "cada ângulo é 60 graus"},
		{"Todo triângulo isósceles é equilátero", false, "dois lados iguais não forçam um terceiro"},
	})
}

func quadTypesProblem() generator.Problem {
	return countGeoVerdicts("Quantas destas afirmações sobre quadriláteros são verdadeiras?", []geoVerdict{
		{"Um quadrado tem quatro lados iguais e quatro ângulos retos", true, "esta é a definição de quadrado"},
		{"Um retângulo tem quatro ângulos retos", true, "esta é a propriedade que o define"},
		{"Um losango tem quatro lados iguais", true, "esta é a propriedade que o define"},
		{"Um paralelogramo tem os dois pares de lados opostos paralelos", true, "esta é a definição"},
		{"Um quadrado é um retângulo", true, "ele tem quatro ângulos retos"},
		{"Um quadrado é um losango", true, "ele tem quatro lados iguais"},
		{"As diagonais de um retângulo são iguais", true, "as diagonais se cortam ao meio e têm comprimentos iguais"},
		{"Um paralelogramo tem ângulos opostos iguais", true, "ângulos opostos de um paralelogramo são congruentes"},
		{"Um losango deve ter quatro ângulos retos", false, "um losango pode ter ângulos oblíquos"},
		{"Um trapézio tem dois pares de lados paralelos", false, "um trapézio tem um par, e dois pares descrevem um paralelogramo"},
		{"Todo paralelogramo é um quadrado", false, "um paralelogramo não precisa ter ângulos retos ou lados iguais"},
		{"Um retângulo tem todos os quatro lados iguais", false, "apenas um quadrado deve ter lados iguais"},
		{"Um quadrado não tem ângulos retos", false, "todos os quatro ângulos são retos"},
		{"Um losango não tem lados iguais", false, "todos os quatro lados são iguais"},
		{"Um trapézio tem quatro lados iguais", false, "isso seria um losango"},
		{"Todo retângulo é um quadrado", false, "um retângulo não precisa ter lados iguais"},
	})
}

func circlePartsProblem() generator.Problem {
	return countGeoVerdicts("Quantas dessas afirmações sobre partes do círculo são verdadeiras?", []geoVerdict{
		{"Um raio une o centro a um ponto da circunferência", true, "esta é a definição de raio"},
		{"Um diâmetro passa pelo centro", true, "um diâmetro é uma corda que passa pelo centro"},
		{"Um diâmetro é o dobro de um raio", true, "isso decorre da definição"},
		{"Uma corda une dois pontos da circunferência", true, "esta é a definição de corda"},
		{"Uma reta tangente toca a circunferência em exatamente um ponto", true, "esta é a propriedade que o define"},
		{"Uma reta secante intersecta a circunferência em dois pontos", true, "esta é a propriedade que o define"},
		{"A circunferência é a distância ao redor do círculo", true, "é o comprimento da fronteira"},
		{"Todos os raios de um círculo têm comprimento igual", true, "todo ponto da circunferência está à mesma distância do centro"},
		{"Um diâmetro é metade de um raio", false, "um diâmetro é o dobro de um raio"},
		{"Uma reta tangente cruza a circunferência em dois pontos", false, "isso é uma reta secante"},
		{"Uma reta secante toca a circunferência em exatamente um ponto", false, "isso é uma reta tangente"},
		{"Toda corda passa pelo centro", false, "apenas um diâmetro passa"},
		{"Um raio une dois pontos da circunferência", false, "isso é uma corda"},
		{"A circunferência é a área do círculo", false, "circunferência é um comprimento, área é uma medida de superfície"},
		{"Um círculo tem exatamente uma corda", false, "um círculo tem infinitas cordas"},
		{"Toda corda é um diâmetro", false, "a maioria das cordas não passa pelo centro"},
	})
}

func coordPlotProblem() generator.Problem {
	x := rand.Intn(11) - 5
	y := rand.Intn(11) - 5
	switch rand.Intn(4) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a coordenada x do ponto (%d, %d)? (digite um número)", x, y),
			Answer:      fmt.Sprintf("%d", x),
			Explanation: fmt.Sprintf("Em (%d, %d) a primeira entrada é a coordenada x: %d.", x, y, x),
			Facts:       map[string]string{"x": fmt.Sprintf("%d", x), "y": fmt.Sprintf("%d", y), "which": "x"},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a coordenada y do ponto (%d, %d)? (digite um número)", x, y),
			Answer:      fmt.Sprintf("%d", y),
			Explanation: fmt.Sprintf("Em (%d, %d) a segunda entrada é a coordenada y: %d.", x, y, y),
			Facts:       map[string]string{"x": fmt.Sprintf("%d", x), "y": fmt.Sprintf("%d", y), "which": "y"},
		}
	case 2:
		if x == 0 {
			x = 1
		}
		if y == 0 {
			y = -1
		}
		q := 1
		if x < 0 && y > 0 {
			q = 2
		} else if x < 0 && y < 0 {
			q = 3
		} else if x > 0 && y < 0 {
			q = 4
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Qual número de quadrante contém o ponto (%d, %d)? (digite 1, 2, 3 ou 4)", x, y),
			Answer:      fmt.Sprintf("%d", q),
			Explanation: fmt.Sprintf("Os sinais das coordenadas colocam (%d, %d) no quadrante %d.", x, y, q),
			Facts:       map[string]string{"x": fmt.Sprintf("%d", x), "y": fmt.Sprintf("%d", y), "quadrant": fmt.Sprintf("%d", q)},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é a soma das coordenadas do ponto (%d, %d)? (digite um número)", x, y),
			Answer:      fmt.Sprintf("%d", x+y),
			Explanation: fmt.Sprintf("Some as coordenadas: %d + (%d) = %d.", x, y, x+y),
			Facts:       map[string]string{"x": fmt.Sprintf("%d", x), "y": fmt.Sprintf("%d", y), "sum": fmt.Sprintf("%d", x+y)},
		}
	}
}
