package fractions

// The seven concepts that finish the fractions domain: subtracting a fraction from a whole number,
// a fraction as a division, an ordering question against the half benchmark, a fraction of a unit of
// measure, scaling a recipe, the fraction remaining, and writing an equivalent fraction with a
// chosen denominator.
//
// These are the applications the domain's arithmetic was missing: the operations existed, but the
// situations that call for them were represented only as generic word problems.
//
// Answers follow the package's convention, a reduced fraction written as `num/den`.
import (
	"fmt"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerApplications(reg *generator.Registry) {
	reg.Register("frac.sub.whole", &subWholeGen{})
	reg.Register("frac.as_division", &asDivisionGen{})
	reg.Register("frac.order.half", &orderHalfGen{})
	reg.Register("frac.of_unit", &ofUnitGen{})
	reg.Register("frac.recipe.scale", &recipeScaleGen{})
	reg.Register("frac.remaining", &remainingGen{})
	reg.Register("frac.equivalent.scale", &equivalentScaleGen{})
}

// subWholeGen subtracts a fraction from a whole number, which needs the whole written as a fraction
// first.
type subWholeGen struct{}

func (g *subWholeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	w := smallInt(1, 3+int(ctx.Difficulty*4))
	b := smallInt(2, 5+int(ctx.Difficulty*5))
	a := smallInt(1, b-1)
	n, dd := reduce(w*b-a, b)
	return generator.Problem{
		Question: fmt.Sprintf("Subtraia: \\(%d - \\frac{%d}{%d}\\). Dê sua resposta como fração na forma irredutível.", w, a, b),
		Answer:   fmt.Sprintf("%d/%d", n, dd),
		Explanation: fmt.Sprintf("Escreva o número inteiro sobre 1 e depois sobre o denominador comum: %d = %d/%d. Então %d/%d - %d/%d = %d/%d, que se reduz a %d/%d.",
			w, w*b, b, w*b, b, a, b, w*b-a, b, n, dd),
		Facts: map[string]string{"out_num": strconv.Itoa(n), "out_den": strconv.Itoa(dd)},
	}
}

// metresWord writes "1 metre" rather than "1 metres".
func metresWord(n int) string {
	if n == 1 {
		return "1 metro"
	}
	return fmt.Sprintf("%d metros", n)
}

// asDivisionGen is a fraction read as a division: a length cut into equal pieces.
type asDivisionGen struct{}

func (g *asDivisionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 3+int(ctx.Difficulty*4))
	b := smallInt(2, 5+int(ctx.Difficulty*5))
	// A whole metre cut into an equal number of metres is the fraction 1/1 and
	// reads as nonsense, so the ribbon is never exactly as long as it has pieces.
	for b == a {
		b = smallInt(2, 5+int(ctx.Difficulty*5))
	}
	n, dd := reduce(a, b)
	return generator.Problem{
		Question: fmt.Sprintf("Uma fita com %s de comprimento é cortada em %d pedaços iguais. Qual é o comprimento de cada pedaço, como fração de metro na forma irredutível? (digite uma fração, como 3/2)", metresWord(a), b),
		Answer:   fmt.Sprintf("%d/%d", n, dd),
		Explanation: fmt.Sprintf("Dividir %d igualmente em %d partes é a divisão %d ÷ %d, e uma divisão pode ser escrita como fração: %d/%d, que se reduz a %d/%d. É por isso que o traço de fração é um sinal de divisão.",
			a, b, a, b, a, b, n, dd),
		Facts: map[string]string{"out_num": strconv.Itoa(n), "out_den": strconv.Itoa(dd),
			"length": strconv.Itoa(a), "pieces": strconv.Itoa(b)},
	}
}

// orderHalfGen compares several fractions to one half, which is the benchmark that needs no common
// denominator.
type orderHalfGen struct{}

func (g *orderHalfGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type frac struct{ n, d int }
	fs := make([]frac, 3)
	for i := range fs {
		fs[i] = frac{n: smallInt(1, 4+int(ctx.Difficulty*5)), d: smallInt(2, 5+int(ctx.Difficulty*5))}
	}
	count := 0
	for _, f := range fs {
		if 2*f.n > f.d {
			count++
		}
	}
	return generator.Problem{
		Question: fmt.Sprintf("Quantas das frações \\(\\frac{%d}{%d}\\), \\(\\frac{%d}{%d}\\) e \\(\\frac{%d}{%d}\\) são maiores que um meio?",
			fs[0].n, fs[0].d, fs[1].n, fs[1].d, fs[2].n, fs[2].d),
		Answer: strconv.Itoa(count),
		Explanation: fmt.Sprintf("Comparar com um meio não exige denominador comum: uma fração é maior que a metade exatamente quando o dobro do numerador supera o denominador. Contando essas, obtemos %d das três.",
			count),
		Facts: map[string]string{"count": strconv.Itoa(count), "out_num": strconv.Itoa(count), "out_den": "1"},
	}
}

// ofUnitGen asks what fraction of a unit a number of its parts is.
type ofUnitGen struct{}

func (g *ofUnitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	units := []struct {
		article string
		name    string
		one     string
		many    string
		size    int
	}{
		{"uma", "hora", "minuto", "minutos", 60},
		{"um", "real", "centavo", "centavos", 100},
		{"um", "dia", "hora", "horas", 24},
		{"um", "metro", "centímetro", "centímetros", 100},
	}
	u := units[smallInt(0, len(units)-1)]
	k := smallInt(1, u.size-1)
	n, dd := reduce(k, u.size)
	part := u.many
	if k == 1 {
		part = u.one
	}
	return generator.Problem{
		Question: fmt.Sprintf("Que fração de %s %s corresponde a %d %s? Dê sua resposta na forma irredutível.", u.article, u.name, k, part),
		Answer:   fmt.Sprintf("%d/%d", n, dd),
		Explanation: fmt.Sprintf("Há %d %s em %s %s, portanto %d %s corresponde a %d/%d, que se reduz a %d/%d.",
			u.size, u.many, u.article, u.name, k, part, k, u.size, n, dd),
		Facts: map[string]string{"out_num": strconv.Itoa(n), "out_den": strconv.Itoa(dd),
			"parts": strconv.Itoa(k), "total": strconv.Itoa(u.size)},
	}
}

// recipeScaleGen scales a fractional quantity from one number of servings to another.
type recipeScaleGen struct{}

func (g *recipeScaleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 3+int(ctx.Difficulty*3))
	b := smallInt(2, 4+int(ctx.Difficulty*4))
	servings := smallInt(2, 4+int(ctx.Difficulty*3))
	want := servings * smallInt(1, 3)
	n, dd := reduce(a*want, b*servings)
	return generator.Problem{
		Question: fmt.Sprintf("Uma receita pede \\(\\frac{%d}{%d}\\) de xícara de farinha para %d porções. Quanta farinha é necessária para %d porções? Dê sua resposta como fração de xícara na forma irredutível.",
			a, b, servings, want),
		Answer: fmt.Sprintf("%d/%d", n, dd),
		Explanation: fmt.Sprintf("A quantidade por porção é %d/%d dividido por %d, e multiplicar por %d porções resulta em %d/%d, que se reduz a %d/%d. Ajustar a escala de uma receita é multiplicar pela razão entre as porções.",
			a, b, servings, want, a*want, b*servings, n, dd),
		Facts: map[string]string{"out_num": strconv.Itoa(n), "out_den": strconv.Itoa(dd)},
	}
}

// remainingGen asks what fraction is left after part of a whole is used.
type remainingGen struct{}

func (g *remainingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	b := smallInt(2, 5+int(ctx.Difficulty*5))
	a := smallInt(1, b-1)
	n, dd := reduce(b-a, b)
	return generator.Problem{
		Question: fmt.Sprintf("Um tanque está \\(\\frac{%d}{%d}\\) cheio. Que fração do tanque está vazia? Dê sua resposta na forma irredutível.", a, b),
		Answer:   fmt.Sprintf("%d/%d", n, dd),
		Explanation: fmt.Sprintf("O tanque inteiro corresponde a %d/%d, então a parte vazia é %d/%d - %d/%d = %d/%d, que se reduz a %d/%d. Subtrair de um inteiro é como se escreve um restante em forma de fração.",
			b, b, b, b, a, b, b-a, b, n, dd),
		Facts: map[string]string{"out_num": strconv.Itoa(n), "out_den": strconv.Itoa(dd)},
	}
}

// equivalentScaleGen writes an equivalent fraction with a chosen denominator.
type equivalentScaleGen struct{}

func (g *equivalentScaleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := smallInt(1, 5)
	b := smallInt(2, 6)
	k := smallInt(2, 3+int(ctx.Difficulty*4))
	d := b * k
	n := a * k
	return generator.Problem{
		Question: fmt.Sprintf("Escreva \\(\\frac{%d}{%d}\\) como uma fração com denominador %d. Qual é o seu numerador?", a, b, d),
		Answer:   strconv.Itoa(n),
		Explanation: fmt.Sprintf("O denominador foi multiplicado por %d, logo o numerador deve ser multiplicado pelo mesmo número para manter o valor: %d * %d = %d. Multiplicar numerador e denominador pelo mesmo fator é o que produz uma fração equivalente.",
			k, a, k, n),
		Facts: map[string]string{"numerator": strconv.Itoa(n), "out_num": strconv.Itoa(n),
			"out_den": strconv.Itoa(d), "factor": strconv.Itoa(k)},
	}
}
