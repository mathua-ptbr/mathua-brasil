package geometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type geoBridgeGen struct{ kind string }

func geoOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func geoProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func (g *geoBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := geoOrdinal(ctx)
	a := 20 + rand.Intn(131)
	b := 2 + rand.Intn(10)
	x := rand.Intn(9) - 4
	y := rand.Intn(9) - 4
	switch g.kind {
	case "transversal":
		switch o {
		case 1:
			return geoProb(o, fmt.Sprintf("Duas retas paralelas são cortadas por uma transversal. Um ângulo interno mede %d graus. Qual é a medida do seu ângulo alterno interno? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("Ângulos alternos internos são iguais quando as retas são paralelas, então o ângulo é %d graus.", a))
		case 2:
			ans := 180 - a
			return geoProb(o, fmt.Sprintf("Duas retas paralelas são cortadas por uma transversal. Um ângulo interno mede %d graus. Qual é o ângulo colateral interno? (digite um número)", a), strconv.Itoa(ans), fmt.Sprintf("Ângulos colaterais internos são suplementares: 180 - %d = %d.", a, ans))
		default:
			return geoProb(o, fmt.Sprintf("Duas retas paralelas são cortadas por uma transversal. Um ângulo mede %d graus. Qual é o seu ângulo correspondente? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("Ângulos correspondentes são iguais, então o ângulo é %d graus.", a))
		}
	case "congruence":
		switch o {
		case 1:
			p := 20 + rand.Intn(60)
			q := 30 + rand.Intn(50)
			ans := 180 - p - q
			return geoProb(o, fmt.Sprintf("Um triângulo tem ângulos de %d graus e %d graus. Qual é o terceiro ângulo? (digite um número)", p, q), strconv.Itoa(ans), fmt.Sprintf("Os ângulos somam 180: 180 - %d - %d = %d.", p, q, ans))
		case 2:
			return geoProb(o, fmt.Sprintf("Dois triângulos são congruentes. Um deles tem um lado de comprimento %d. Qual é o lado correspondente do outro? (digite um número)", b), strconv.Itoa(b), "Lados correspondentes de triângulos congruentes são iguais.")
		default:
			ans := 3*b + 2
			return geoProb(o, fmt.Sprintf("Um triângulo tem lados %d, %d e %d. Forma-se um triângulo congruente. Qual é o seu perímetro? (digite um número)", b, b+1, b+1), strconv.Itoa(ans), fmt.Sprintf("Triângulos congruentes têm perímetros iguais: %d + %d + %d = %d.", b, b+1, b+1, ans))
		}
	case "pyth_converse":
		triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {6, 8, 10}, {8, 15, 17}, {7, 24, 25}, {9, 12, 15}}
		switch o {
		case 1:
			t := triples[rand.Intn(len(triples))]
			return geoProb(o, fmt.Sprintf("Um triângulo tem lados %d, %d e %d. É um triângulo retângulo? (digite 1 para sim e 0 para não)", t[0], t[1], t[2]), "1", fmt.Sprintf("O maior quadrado %d^2 é igual a %d^2 + %d^2, então o triângulo é retângulo.", t[2], t[0], t[1]))
		case 2:
			p := 2 + rand.Intn(6)
			q := p + 1 + rand.Intn(3)
			r := q + 1 + rand.Intn(3)
			code := 3
			if r*r == p*p+q*q {
				code = 1
			} else if r*r < p*p+q*q {
				code = 2
			}
			return geoProb(o, fmt.Sprintf("Um triângulo tem lados %d, %d e %d. Classifique-o: digite 1 para retângulo, 2 para acutângulo e 3 para obtusângulo.", p, q, r), strconv.Itoa(code), fmt.Sprintf("Compare %d^2 com %d^2 + %d^2. O código é %d.", r, p, q, code))
		default:
			t := triples[rand.Intn(len(triples))]
			return geoProb(o, fmt.Sprintf("Um triângulo retângulo tem catetos %d e %d. Qual é a hipotenusa? (digite um número)", t[0], t[1]), strconv.Itoa(t[2]), fmt.Sprintf("A hipotenusa é %d porque %d^2 + %d^2 = %d^2.", t[2], t[0], t[1], t[2]))
		}
	case "special45":
		switch o {
		case 1:
			k := 1 + rand.Intn(9)
			return geoProb(o, fmt.Sprintf("Um triângulo 45-45-90 tem catetos de comprimento %d. Qual é o quadrado da sua hipotenusa? (digite um número)", k), strconv.Itoa(2*k*k), fmt.Sprintf("A hipotenusa é %d raiz de 2, então seu quadrado é 2 x %d^2 = %d.", k, k, 2*k*k))
		case 2:
			k := 2 * (1 + rand.Intn(5))
			return geoProb(o, fmt.Sprintf("Um triângulo 45-45-90 tem catetos de comprimento %d. Qual é a sua área? (digite um número)", k), strconv.Itoa(k*k/2), fmt.Sprintf("A área é metade do produto dos catetos: %d x %d / 2 = %d.", k, k, k*k/2))
		default:
			k := 1 + rand.Intn(9)
			return geoProb(o, fmt.Sprintf("Um triângulo 45-45-90 tem hipotenusa ao quadrado igual a %d. Qual é o quadrado de cada cateto? (digite um número)", 2*k*k), strconv.Itoa(k*k), fmt.Sprintf("Cada cateto ao quadrado é metade da hipotenusa ao quadrado: %d / 2 = %d.", 2*k*k, k*k))
		}
	case "centroid":
		switch o {
		case 1:
			m := 3 * (1 + rand.Intn(6))
			return geoProb(o, fmt.Sprintf("Uma mediana tem comprimento %d. O baricentro a divide na razão 2 para 1 a partir do vértice. Qual é a distância do vértice ao baricentro? (digite um número)", m), strconv.Itoa(2*m/3), fmt.Sprintf("Dois terços de %d é %d.", m, 2*m/3))
		case 2:
			p := rand.Intn(9) - 4
			q := rand.Intn(9) - 4
			k := rand.Intn(7) - 3
			r := 3*k - p - q
			return geoProb(o, fmt.Sprintf("Um triângulo tem vértices com coordenadas x iguais a %d, %d e %d. Qual é a coordenada x do seu baricentro? (digite um número)", p, q, r), strconv.Itoa(k), fmt.Sprintf("A coordenada x do baricentro é a média: (%d + %d + %d)/3 = %d.", p, q, r, k))
		default:
			p := rand.Intn(7) - 3
			q := rand.Intn(7) - 3
			cy := rand.Intn(7) - 3
			ans := 3*cy - p - q
			return geoProb(o, fmt.Sprintf("Um triângulo tem dois vértices com coordenadas y iguais a %d e %d. Seu baricentro tem coordenada y %d. Qual é a coordenada y do terceiro vértice? (digite um número)", p, q, cy), strconv.Itoa(ans), fmt.Sprintf("O baricentro é a média: 3 x %d = %d + %d + y, então y = %d.", cy, p, q, ans))
		}
	case "translation":
		switch o {
		case 1:
			dx := rand.Intn(9) - 4
			ans := x + dx
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é transladado por (%d, %d). Qual é a sua nova coordenada x? (digite um número)", x, y, dx, 2), strconv.Itoa(ans), fmt.Sprintf("Some a componente horizontal: %d + %d = %d.", x, dx, ans))
		case 2:
			dx := x + 5
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) se move para (%d, %d) sob uma translação. Qual é a componente horizontal do vetor de translação? (digite um número)", x, y, x+dx, y), strconv.Itoa(dx), fmt.Sprintf("Subtraia as coordenadas: %d - %d = %d.", x+dx, x, dx))
		default:
			dy := rand.Intn(9) - 4
			ans := y + dy
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é transladado por (%d, %d). Qual é a sua nova coordenada y? (digite um número)", x, y, 2, dy), strconv.Itoa(ans), fmt.Sprintf("Some a componente vertical: %d + %d = %d.", y, dy, ans))
		}
	case "reflection":
		switch o {
		case 1:
			ans := -y
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é refletido em relação ao eixo x. Qual é a sua nova coordenada y? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("A reflexão em relação ao eixo x transforma y em -y: -(%d) = %d.", y, ans))
		case 2:
			ans := -x
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é refletido em relação ao eixo y. Qual é a sua nova coordenada x? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("A reflexão em relação ao eixo y transforma x em -x: -(%d) = %d.", x, ans))
		default:
			ans := y
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é refletido em relação à reta y = x. Qual é a sua nova coordenada x? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("A reflexão em relação a y = x troca as coordenadas, então a nova coordenada x é a antiga coordenada y %d.", y))
		}
	case "rotation":
		switch o {
		case 1:
			ans := -y
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é rotacionado 90 graus no sentido anti-horário em torno da origem. Qual é a sua nova coordenada x? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("Uma rotação de 90 graus no sentido anti-horário leva (x, y) a (-y, x), então a nova coordenada x é %d.", ans))
		case 2:
			ans := -x
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é rotacionado 180 graus em torno da origem. Qual é a sua nova coordenada x? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("Meia volta leva (x, y) a (-x, -y), então a nova coordenada x é %d.", ans))
		default:
			ans := y
			return geoProb(o, fmt.Sprintf("Um ponto (%d, %d) é rotacionado 270 graus no sentido anti-horário em torno da origem. Qual é a sua nova coordenada x? (digite um número)", x, y), strconv.Itoa(ans), fmt.Sprintf("Uma rotação de 270 graus no sentido anti-horário leva (x, y) a (y, -x), então a nova coordenada x é %d.", ans))
		}
	case "cylinder":
		switch o {
		case 1:
			r := 1 + rand.Intn(7)
			h := 2 + rand.Intn(9)
			ans := r * r * h
			return geoProb(o, fmt.Sprintf("Um cilindro tem raio %d e altura %d. Qual é o seu volume dividido por pi? (digite um número)", r, h), strconv.Itoa(ans), fmt.Sprintf("O volume é pi r ao quadrado h, então o coeficiente é %d^2 x %d = %d.", r, h, ans))
		case 2:
			r := 1 + rand.Intn(7)
			h := 2 + rand.Intn(9)
			ans := 2 * r * h
			return geoProb(o, fmt.Sprintf("Um cilindro tem raio %d e altura %d. Qual é a sua área lateral dividida por pi? (digite um número)", r, h), strconv.Itoa(ans), fmt.Sprintf("A área lateral é 2 pi r h, então o coeficiente é 2 x %d x %d = %d.", r, h, ans))
		default:
			r := 1 + rand.Intn(6)
			h := 2 + rand.Intn(9)
			ans := 2 * r * (r + h)
			return geoProb(o, fmt.Sprintf("Um cilindro tem raio %d e altura %d. Qual é a sua área total dividida por pi? (digite um número)", r, h), strconv.Itoa(ans), fmt.Sprintf("A área total é 2 pi r (r + h), então o coeficiente é 2 x %d x %d = %d.", r, r+h, ans))
		}
	case "cone":
		switch o {
		case 1:
			r := 3 * (1 + rand.Intn(3))
			h := 2 + rand.Intn(8)
			ans := r * r * h / 3
			return geoProb(o, fmt.Sprintf("Um cone tem raio %d e altura %d. Qual é o seu volume dividido por pi? (digite um número)", r, h), strconv.Itoa(ans), fmt.Sprintf("O volume é um terço de pi r ao quadrado h, então o coeficiente é %d^2 x %d / 3 = %d.", r, h, ans))
		case 2:
			triples := [][3]int{{3, 4, 5}, {6, 8, 10}, {5, 12, 13}, {8, 15, 17}, {9, 12, 15}}
			t := triples[rand.Intn(len(triples))]
			return geoProb(o, fmt.Sprintf("Um cone reto tem raio %d e altura %d. Qual é a sua geratriz? (digite um número)", t[0], t[1]), strconv.Itoa(t[2]), fmt.Sprintf("A geratriz satisfaz %d^2 + %d^2 = %d^2.", t[0], t[1], t[2]))
		default:
			r := 1 + rand.Intn(7)
			l := 2 + rand.Intn(9)
			ans := r * l
			return geoProb(o, fmt.Sprintf("Um cone tem raio %d e geratriz %d. Qual é a sua área lateral dividida por pi? (digite um número)", r, l), strconv.Itoa(ans), fmt.Sprintf("A área lateral é pi r l, então o coeficiente é %d x %d = %d.", r, l, ans))
		}
	case "sphere":
		switch o {
		case 1:
			k := 1 + rand.Intn(6)
			r := 3 * k
			ans := 36 * k * k * k
			return geoProb(o, fmt.Sprintf("Uma esfera tem raio %d. Qual é o seu volume dividido por pi? (insira um número)", r), strconv.Itoa(ans), fmt.Sprintf("O volume é quatro terços pi r ao cubo, então o coeficiente é 4 x %d^3 / 3 = %d.", r, ans))
		case 2:
			r := 1 + rand.Intn(9)
			ans := 4 * r * r
			return geoProb(o, fmt.Sprintf("Uma esfera tem raio %d. Qual é a sua área de superfície dividida por pi? (insira um número)", r), strconv.Itoa(ans), fmt.Sprintf("A área de superfície é 4 pi r ao quadrado, então o coeficiente é 4 x %d^2 = %d.", r, ans))
		default:
			d := 2 + rand.Intn(15)
			return geoProb(o, fmt.Sprintf("Uma esfera tem diâmetro %d. Qual é o seu raio? (insira um número)", d), strconv.Itoa(d/2), fmt.Sprintf("O raio é metade do diâmetro: %d / 2 = %d.", d, d/2))
		}
	case "curved":
		switch o {
		case 1:
			r := 1 + rand.Intn(7)
			h := 2 + rand.Intn(9)
			ans := 2 * r * h
			return geoProb(o, fmt.Sprintf("Um cilindro tem raio %d e altura %d. Qual é a sua área lateral dividida por pi? (insira um número)", r, h), strconv.Itoa(ans), fmt.Sprintf("A área lateral é 2 pi r h, então o coeficiente é 2 x %d x %d = %d.", r, h, ans))
		case 2:
			r := 1 + rand.Intn(7)
			l := 2 + rand.Intn(9)
			ans := r * l
			return geoProb(o, fmt.Sprintf("Um cone tem raio %d e geratriz %d. Qual é a sua área lateral dividida por pi? (insira um número)", r, l), strconv.Itoa(ans), fmt.Sprintf("A área lateral é pi r l, então o coeficiente é %d x %d = %d.", r, l, ans))
		default:
			r := 1 + rand.Intn(9)
			ans := 4 * r * r
			return geoProb(o, fmt.Sprintf("Uma esfera tem raio %d. Qual é a sua área de superfície dividida por pi? (insira um número)", r), strconv.Itoa(ans), fmt.Sprintf("Uma esfera tem apenas superfície curva, com coeficiente 4 x %d^2 = %d.", r, ans))
		}
	case "regular":
		switch o {
		case 1:
			ap := 2 + rand.Intn(8)
			per := 2 * (2 + rand.Intn(9))
			ans := ap * per / 2
			return geoProb(o, fmt.Sprintf("Um polígono regular tem apótema %d e perímetro %d. Qual é a sua área? (insira um número)", ap, per), strconv.Itoa(ans), fmt.Sprintf("A área é metade do apótema vezes o perímetro: %d x %d / 2 = %d.", ap, per, ans))
		case 2:
			ap := 2 + rand.Intn(8)
			per := 2 * (2 + rand.Intn(9))
			area := ap * per / 2
			return geoProb(o, fmt.Sprintf("Um polígono regular tem área %d e perímetro %d. Qual é o seu apótema? (insira um número)", area, per), strconv.Itoa(ap), fmt.Sprintf("De A = a p / 2, a = 2A/p = 2 x %d / %d = %d.", area, per, ap))
		default:
			n := 3 + rand.Intn(8)
			s := 2 + rand.Intn(9)
			return geoProb(o, fmt.Sprintf("Um polígono regular tem %d lados de comprimento %d. Qual é o seu perímetro? (insira um número)", n, s), strconv.Itoa(n*s), fmt.Sprintf("O perímetro é %d x %d = %d.", n, s, n*s))
		}
	case "chordseg":
		switch o {
		case 1:
			p := 2 + rand.Intn(8)
			q := 2 + rand.Intn(8)
			c := 2 + rand.Intn(8)
			ans := p * q / c
			if p*q%c != 0 {
				ans = p * q
			}
			if p*q%c != 0 {
				return geoProb(o, fmt.Sprintf("Duas cordas se intersectam. Os segmentos de uma corda têm comprimentos %d e %d. Qual é o produto dos segmentos? (insira um número)", p, q), strconv.Itoa(p*q), fmt.Sprintf("O produto é %d x %d = %d.", p, q, p*q))
			}
			return geoProb(o, fmt.Sprintf("Duas cordas se intersectam. Uma corda tem segmentos %d e %d, a outra tem um segmento %d. Qual é o seu outro segmento? (insira um número)", p, q, c), strconv.Itoa(ans), fmt.Sprintf("Cordas que se intersectam dão %d x %d = %d x d, então d = %d.", p, q, c, ans))
		case 2:
			p := 2 + rand.Intn(8)
			q := 2 + rand.Intn(8)
			return geoProb(o, fmt.Sprintf("Duas cordas se intersectam. Os segmentos de uma corda são %d e %d. Qual é o produto desses dois comprimentos? (insira um número)", p, q), strconv.Itoa(p*q), fmt.Sprintf("Multiplique os segmentos: %d x %d = %d.", p, q, p*q))
		default:
			triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {20, 21, 29}, {9, 40, 41}}
			t := triples[rand.Intn(len(triples))]
			d, half, r := t[0], t[1], t[2]
			return geoProb(o, fmt.Sprintf("Uma corda está a %d unidades do centro de um círculo de raio %d. Qual é o comprimento total da corda? (insira um número)", d, r), strconv.Itoa(2*half), fmt.Sprintf("A metade da corda é %d de um triângulo retângulo com catetos %d e %d e hipotenusa %d, então a corda completa é %d.", half, d, half, r, 2*half))
		}
	case "secant":
		switch o {
		case 1:
			outer := 2 + rand.Intn(8)
			whole := outer * (2 + rand.Intn(4))
			t2 := outer * whole
			return geoProb(o, fmt.Sprintf("Uma reta tangente de comprimento ao quadrado %d encontra uma secante com parte externa %d. Qual é o comprimento total da secante? (insira um número)", t2, outer), strconv.Itoa(whole), fmt.Sprintf("A tangente ao quadrado é igual à externa vezes a total: %d = %d x w, então w = %d.", t2, outer, whole))
		case 2:
			outer := 2 + rand.Intn(8)
			whole := outer * (2 + rand.Intn(4))
			return geoProb(o, fmt.Sprintf("Uma tangente ao quadrado tem valor %d e encontra uma secante cujo comprimento total é %d. Qual é a parte externa? (insira um número)", outer*whole, whole), strconv.Itoa(outer), fmt.Sprintf("Resolva %d = x x %d, então x = %d.", outer*whole, whole, outer))
		default:
			p := 2 + rand.Intn(8)
			q := 2 + rand.Intn(8)
			c := 2 + rand.Intn(8)
			if p*q%c != 0 {
				return geoProb(o, fmt.Sprintf("Duas secantes a partir de um ponto têm produtos %d e %d. Qual é o produto dos segmentos da primeira secante? (insira um número)", p*q, c), strconv.Itoa(p*q), fmt.Sprintf("O produto é %d x %d = %d.", p, q, p*q))
			}
			ans := p * q / c
			return geoProb(o, fmt.Sprintf("Duas secantes a partir de um ponto têm produtos dos segmentos %d e %d x d. Qual é d? (insira um número)", p*q, c), strconv.Itoa(ans), fmt.Sprintf("Iguale %d = %d x d, então d = %d.", p*q, c, ans))
		}
	case "similar":
		switch o {
		case 1:
			criteria := []struct {
				name string
				yes  bool
			}{{"AA", true}, {"SSS", true}, {"SAS", true}, {"SSA", false}, {"AAA", true}, {"ASA", true}}
			perm := rand.Perm(len(criteria))[:5]
			count := 0
			var names []string
			for _, i := range perm {
				names = append(names, criteria[i].name)
				if criteria[i].yes {
					count++
				}
			}
			return geoProb(o, fmt.Sprintf("Quantos destes critérios garantem que dois triângulos são semelhantes: %s, %s, %s, %s e %s? (insira um número)", names[0], names[1], names[2], names[3], names[4]), strconv.Itoa(count), fmt.Sprintf("%d dos critérios listados garantem semelhança. AA, LLL, LAL, AAA e ALA são suficientes; LLA não é.", count))
		case 2:
			k := 2 + rand.Intn(5)
			return geoProb(o, fmt.Sprintf("Duas figuras semelhantes têm fator de escala %d. Um lado da figura menor é %d. Qual é o lado correspondente da figura maior? (insira um número)", k, b), strconv.Itoa(k*b), fmt.Sprintf("Multiplique pelo fator de escala: %d x %d = %d.", k, b, k*b))
		default:
			k := 2 + rand.Intn(5)
			side := k * (2 + rand.Intn(5))
			return geoProb(o, fmt.Sprintf("Dois triângulos semelhantes têm fator de escala %d. Um lado do triângulo maior é %d. Qual é o lado correspondente do triângulo menor? (insira um número)", k, side), strconv.Itoa(side/k), fmt.Sprintf("Divida pelo fator de escala: %d / %d = %d.", side, k, side/k))
		}
	case "composite":
		switch o {
		case 1:
			l := 2 + rand.Intn(9)
			w := 2 + rand.Intn(9)
			base := 2 + rand.Intn(9)
			h := 2 + rand.Intn(9)
			// Half a square unit is a real area. Integer division used to round
			// 43.5 down to 43, and a learner who answered 43.5 was marked wrong
			// (report 477).
			num := 2*l*w + base*h
			ans := fmt.Sprintf("%d", num/2)
			tri := fmt.Sprintf("%d", base*h/2)
			if num%2 != 0 {
				ans = fmt.Sprintf("%d.5", num/2)
				tri = fmt.Sprintf("%d.5", base*h/2)
			}
			return geoProb(o, fmt.Sprintf("Uma figura composta é um retângulo de %d por %d com um triângulo de base %d e altura %d em cima. Qual é a área total? (insira um número)", l, w, base, h), ans, fmt.Sprintf("A área do retângulo é %d x %d = %d, a área do triângulo é %d x %d / 2 = %s, total %s.", l, w, l*w, base, h, tri, ans))
		case 2:
			l := 2 + rand.Intn(9)
			w := 2 + rand.Intn(9)
			cut := 1 + rand.Intn(l-1)
			hcut := 1 + rand.Intn(w-1)
			ans := l*w + cut*hcut
			return geoProb(o, fmt.Sprintf("Uma figura em forma de L é um retângulo de %d por %d com um retângulo de %d por %d adicionado. Qual é a sua área? (digite um número)", l, w, cut, hcut), strconv.Itoa(ans), fmt.Sprintf("As duas áreas dos retângulos são %d e %d, então o total é %d.", l*w, cut*hcut, ans))
		default:
			l := 3 + rand.Intn(9)
			w := 3 + rand.Intn(9)
			cut := 1 + rand.Intn(l-1)
			hcut := 1 + rand.Intn(w-1)
			ans := l*w - cut*hcut
			return geoProb(o, fmt.Sprintf("Um retângulo de %d por %d tem um retângulo de %d por %d removido. Qual é a área restante? (digite um número)", l, w, cut, hcut), strconv.Itoa(ans), fmt.Sprintf("Subtraia o recorte: %d - %d = %d.", l*w, cut*hcut, ans))
		}
	case "anglebisector":
		switch o {
		case 1:
			return geoProb(o, fmt.Sprintf("Um ângulo de %d graus é dividido pela bissetriz. Qual é cada metade? (digite um número)", 2*a), strconv.Itoa(a), fmt.Sprintf("Divida por dois: %d / 2 = %d.", 2*a, a))
		case 2:
			p := 2 + rand.Intn(8)
			q := 2 + rand.Intn(8)
			seg := p * (1 + rand.Intn(4))
			ans := seg * q / p
			return geoProb(o, fmt.Sprintf("Uma bissetriz de ângulo divide o lado oposto. Os lados adjacentes são %d e %d, e o segmento próximo ao primeiro lado é %d. Qual é o outro segmento? (digite um número)", p, q, seg), strconv.Itoa(ans), fmt.Sprintf("A razão dá %d/%d = x/%d, então x = %d.", p, q, seg, ans))
		default:
			p := 2 + rand.Intn(8)
			q := 2 + rand.Intn(8)
			return geoProb(o, fmt.Sprintf("Uma bissetriz de ângulo divide o lado oposto em comprimentos %d e %d. Qual é o lado inteiro? (digite um número)", p, q), strconv.Itoa(p+q), fmt.Sprintf("Some as duas partes: %d + %d = %d.", p, q, p+q))
		}
	case "perpbisector":
		switch o {
		case 1:
			x1 := rand.Intn(11) - 5
			x2 := x1 + 2*(1+rand.Intn(5))
			return geoProb(o, fmt.Sprintf("Um segmento tem extremidades com coordenadas x %d e %d. Qual é a coordenada x do seu ponto médio? (digite um número)", x1, x2), strconv.Itoa((x1+x2)/2), fmt.Sprintf("Faça a média das extremidades: (%d + %d)/2 = %d.", x1, x2, (x1+x2)/2))
		case 2:
			return geoProb(o, fmt.Sprintf("Um segmento de comprimento %d é dividido ao meio. Qual é a distância do ponto médio a qualquer uma das extremidades? (digite um número)", 2*b), strconv.Itoa(b), fmt.Sprintf("Metade do comprimento é %d.", b))
		default:
			triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}, {20, 21, 29}, {9, 40, 41}}
			t := triples[rand.Intn(len(triples))]
			offset, half, ans := t[0], t[1], t[2]
			return geoProb(o, fmt.Sprintf("Um ponto na mediatriz está a %d unidades do ponto médio de um segmento cuja metade do comprimento é %d. Qual é a distância dele a uma extremidade? (digite um número)", offset, half), strconv.Itoa(ans), fmt.Sprintf("A distância é a hipotenusa de um triângulo retângulo com catetos %d e %d, então é %d.", offset, half, ans))
		}
	case "quad":
		switch o {
		case 1:
			p := 40 + rand.Intn(80)
			q := 40 + rand.Intn(80)
			r := 40 + rand.Intn(80)
			ans := 360 - p - q - r
			return geoProb(o, fmt.Sprintf("Um quadrilátero tem ângulos de %d, %d e %d graus. Qual é o quarto ângulo? (digite um número)", p, q, r), strconv.Itoa(ans), fmt.Sprintf("Os ângulos somam 360: 360 - %d - %d - %d = %d.", p, q, r, ans))
		case 2:
			return geoProb(o, fmt.Sprintf("Um paralelogramo tem um ângulo de %d graus. Qual é o ângulo oposto? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("Os ângulos opostos de um paralelogramo são iguais, então o ângulo é %d.", a))
		default:
			return geoProb(o, fmt.Sprintf("Um paralelogramo tem um ângulo de %d graus. Qual é o ângulo adjacente? (digite um número)", a), strconv.Itoa(180-a), fmt.Sprintf("Ângulos adjacentes são suplementares: 180 - %d = %d.", a, 180-a))
		}
	case "arc":
		switch o {
		case 1:
			return geoProb(o, fmt.Sprintf("Um ângulo central mede %d graus. Qual é a medida do arco correspondente? (digite um número)", a), strconv.Itoa(a), fmt.Sprintf("A medida do arco é igual ao ângulo central, então é %d graus.", a))
		case 2:
			ins := 20 + rand.Intn(70)
			return geoProb(o, fmt.Sprintf("Um ângulo inscrito mede %d graus. Qual é a medida do arco correspondente? (digite um número)", ins), strconv.Itoa(2*ins), fmt.Sprintf("O arco é o dobro do ângulo inscrito: 2 x %d = %d.", ins, 2*ins))
		default:
			circ := 360 * (1 + rand.Intn(6))
			angles := []int{45, 60, 90, 120, 180}
			angle := angles[rand.Intn(len(angles))]
			ans := circ * angle / 360
			return geoProb(o, fmt.Sprintf("Um círculo tem comprimento da circunferência %d. Qual é o comprimento de um arco de %d graus? (digite um número)", circ, angle), strconv.Itoa(ans), fmt.Sprintf("O arco é %d/360 da circunferência: %d x %d / 360 = %d.", angle, circ, angle, ans))
		}
	case "cross":
		switch o {
		case 1:
			l := 2 + rand.Intn(9)
			w := 2 + rand.Intn(9)
			return geoProb(o, fmt.Sprintf("Um prisma retangular tem %d por %d por %d. Qual é a área de uma seção transversal paralela à sua base? (digite um número)", l, w, 2+rand.Intn(9)), strconv.Itoa(l*w), fmt.Sprintf("A fatia corresponde à base, então sua área é %d x %d = %d.", l, w, l*w))
		case 2:
			n := 3 + rand.Intn(8)
			return geoProb(o, fmt.Sprintf("Um prisma tem uma base que é um %d-gono regular. Quantas faces ele tem? (digite um número)", n), strconv.Itoa(n+2), fmt.Sprintf("Um prisma tem duas bases mais %d faces laterais, então %d + 2 = %d faces.", n, n, n+2))
		default:
			n := 3 + rand.Intn(8)
			return geoProb(o, fmt.Sprintf("Um prisma tem uma base que é um %d-gono regular. Quantas arestas ele tem? (digite um número)", n), strconv.Itoa(3*n), fmt.Sprintf("Cada base tem %d arestas e há %d arestas verticais, então 3 x %d = %d.", n, n, n, 3*n))
		}
	case "symmetry":
		switch o {
		case 1:
			shapes := []struct {
				name  string
				lines int
			}{{"square", 4}, {"rectangle", 2}, {"triângulo equilátero", 3}, {"pentágono regular", 5}, {"triângulo isósceles", 1}, {"hexágono regular", 6}, {"octógono regular", 8}, {"rhombus", 2}, {"heptágono regular", 7}}
			s := shapes[rand.Intn(len(shapes))]
			return geoProb(o, fmt.Sprintf("Quantos eixos de simetria tem um %s? (digite um número)", s.name), strconv.Itoa(s.lines), fmt.Sprintf("Um %s tem %d eixo(s) de simetria.", s.name, s.lines))
		case 2:
			orders := []struct {
				name  string
				order int
			}{{"square", 4}, {"triângulo equilátero", 3}, {"pentágono regular", 5}, {"rectangle", 2}, {"hexágono regular", 6}, {"octógono regular", 8}, {"rhombus", 2}, {"heptágono regular", 7}}
			s := orders[rand.Intn(len(orders))]
			return geoProb(o, fmt.Sprintf("Qual é a ordem de simetria rotacional de um %s? (digite um número)", s.name), strconv.Itoa(s.order), fmt.Sprintf("Um %s se repete sob um giro de 360/%d graus, então a ordem é %d.", s.name, s.order, s.order))
		default:
			total := []struct {
				name string
				n    int
			}{{"square", 8}, {"rectangle", 4}, {"triângulo equilátero", 6}, {"pentágono regular", 10}, {"hexágono regular", 12}, {"octógono regular", 16}, {"heptágono regular", 14}, {"triângulo isósceles", 2}, {"rhombus", 4}}
			s := total[rand.Intn(len(total))]
			return geoProb(o, fmt.Sprintf("Quantas simetrias, incluindo a identidade, tem um %s? (digite um número)", s.name), strconv.Itoa(s.n), fmt.Sprintf("Some as simetrias de reflexão e rotação, incluindo a identidade; um %s tem %d.", s.name, s.n))
		}
	case "euler":
		switch o {
		case 1:
			v := 4 + rand.Intn(9)
			e := v + 4 + rand.Intn(5)
			f := 2 - v + e
			return geoProb(o, fmt.Sprintf("Um poliedro tem %d vértices e %d arestas. Quanto é V - A + F? (digite um número)", v, e), "2", fmt.Sprintf("A fórmula de Euler dá V - A + F = 2 para todo poliedro convexo, e aqui F = %d.", f))
		case 2:
			v := 4 + rand.Intn(9)
			e := v + 4 + rand.Intn(5)
			ans := 2 - v + e
			return geoProb(o, fmt.Sprintf("Um poliedro tem %d vértices e %d arestas. Quantas faces ele tem? (digite um número)", v, e), strconv.Itoa(ans), fmt.Sprintf("Reorganize V - A + F = 2 para F = 2 - %d + %d = %d.", v, e, ans))
		default:
			v := 4 + rand.Intn(9)
			f := 4 + rand.Intn(7)
			ans := v + f - 2
			return geoProb(o, fmt.Sprintf("Um poliedro tem %d vértices e %d faces. Quantas arestas ele tem? (digite um número)", v, f), strconv.Itoa(ans), fmt.Sprintf("De V - A + F = 2, A = %d + %d - 2 = %d.", v, f, ans))
		}
	}
	return geoProb(o, "Quanto é 1 + 1? (digite um número)", "2", "Este fallback não deve aparecer.")
}
