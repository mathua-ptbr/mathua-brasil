package geometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func intSqrt(n int) int {
	r := 0
	for r*r < n {
		r++
	}
	return r
}

type frustumGen struct{}

func (g *frustumGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := geoOrdinal(ctx)
	switch o {
	case 1:
		k := 1 + rand.Intn(8)
		h := 3 * k
		r := 1 + rand.Intn(9)
		R := r + 1 + rand.Intn(10-r)
		ans := k * (R*R + R*r + r*r)
		return generator.Problem{
			Question:    fmt.Sprintf("Um tronco tem altura %d e raios das bases %d e %d. Qual é o seu volume dividido por pi? (insira um número)", h, R, r),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("O volume é pi h (R^2 + Rr + r^2)/3. Aqui h/3 é %d e o colchete é %d, então o quociente por pi é %d.", k, R*R+R*r+r*r, ans),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	case 2:
		triples := [][2]int{{3, 4}, {6, 8}, {5, 12}, {8, 15}, {7, 24}, {9, 12}}
		t := triples[rand.Intn(len(triples))]
		l := t[0]*t[0] + t[1]*t[1]
		return generator.Problem{
			Question:    fmt.Sprintf("Um tronco tem altura %d e a diferença de seus raios é %d. Qual é a sua geratriz? (insira um número)", t[1], t[0]),
			Answer:      strconv.Itoa(intSqrt(l)),
			Explanation: fmt.Sprintf("A geratriz é a hipotenusa de um triângulo retângulo com catetos %d e %d, então ela mede %d.", t[0], t[1], intSqrt(l)),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(intSqrt(l))},
		}
	default:
		triples := [][2]int{{3, 4}, {6, 8}, {5, 12}, {8, 15}, {7, 24}, {9, 12}}
		t := triples[rand.Intn(len(triples))]
		l := intSqrt(t[0]*t[0] + t[1]*t[1])
		r := 1 + rand.Intn(5)
		R := r + t[0]
		ans := (R + r) * l
		return generator.Problem{
			Question:    fmt.Sprintf("Um tronco tem raios das bases %d e %d e geratriz %d. Qual é a sua área lateral dividida por pi? (insira um número)", R, r, l),
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("A área lateral é pi (R+r)l, e (%d + %d) vezes %d é igual a %d.", R, r, l, ans),
			KPOrdinal:   o,
			Facts:       map[string]string{"answer": strconv.Itoa(ans)},
		}
	}
}
