package prealgebra

// Wave 10 prealgebra, part two. Each generator publishes a, b, c and answer so
// the shared authored schema resolves on every branch.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave10Rest(reg *generator.Registry) {
	reg.Register("prealg.ratio.tape", &w10bTapeGen{})
	reg.Register("prealg.ratio.constant", &w10bConstantGen{})
	reg.Register("pct.ops.percent_points", &w10bPercentPointsGen{})
	reg.Register("pct.ops.successive", &w10bSuccessiveGen{})
	reg.Register("pct.ops.reverse", &w10bReverseGen{})
	reg.Register("dec.ops.div_decimal", &w10bDivDecimalGen{})
	reg.Register("dec.ops.estimate", &w10bEstimateGen{})
	reg.Register("dec.basics.expanded", &w10bExpandedGen{})
	reg.Register("prealg.expr.two_variables", &w10bTwoVariablesGen{})
	reg.Register("prealg.expr.coefficient", &w10bCoefficientGen{})
	reg.Register("prealg.expr.distribute_simplify", &w10bDistributeSimplifyGen{})
	reg.Register("prealg.eq.check", &w10bCheckGen{})
	reg.Register("prealg.measure.time", &w10bTimeGen{})
	reg.Register("prealg.measure.precision", &w10bPrecisionGen{})
}

func w10bP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w10bI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w10bDec(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

type w10bTapeGen struct{}

func (g *w10bTapeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a, b, c := 1+rand.Intn(5), 1+rand.Intn(5), 1+rand.Intn(5)
	unit := 2 + rand.Intn(8)
	total := (a + b + c) * unit
	facts := map[string]string{}
	w10bI(facts, "a", a)
	w10bI(facts, "b", b)
	w10bI(facts, "c", c)
	w10bI(facts, "unit", unit)
	w10bI(facts, "total", total)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Um diagrama de barras tem %d unidades iguais, e cada unidade é %d. Qual é o total?", a+b+c, unit), strconv.Itoa(total), fmt.Sprintf("Multiplique o número de unidades pelo valor da unidade: %d x %d = %d.", a+b+c, unit, total), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Um diagrama de barras tem %d unidades iguais e um total de %d. Qual é o valor de uma unidade?", a+b+c, total), strconv.Itoa(unit), fmt.Sprintf("Divida o total pelo número de unidades: %d / %d = %d.", total, a+b+c, unit), facts)
	default:
		x := 1 + rand.Intn(6)
		y := 1 + rand.Intn(6)
		z := 1 + rand.Intn(6)
		t := (x + y + z) * unit
		w10bI(facts, "a", x)
		w10bI(facts, "b", y)
		w10bI(facts, "c", z)
		w10bI(facts, "total", t)
		return w10bP(o, fmt.Sprintf("Três seções de barras contêm %d, %d e um número desconhecido de unidades iguais. Cada unidade é %d e o total é %d. Quantas unidades há na seção desconhecida?", x, y, unit, t), strconv.Itoa(z), fmt.Sprintf("O total é %d unidades. Subtraia as seções conhecidas: %d - %d - %d = %d.", t/unit, t/unit, x, y, z), facts)
	}
}

type w10bConstantGen struct{}

func (g *w10bConstantGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	k := 2 + rand.Intn(8)
	x := 2 + rand.Intn(8)
	y := k * x
	x2 := 3 + rand.Intn(7)
	facts := map[string]string{}
	w10bI(facts, "a", k)
	w10bI(facts, "b", x)
	w10bI(facts, "c", y)
	w10bI(facts, "x2", x2)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Uma tabela proporcional contém o par (%d, %d). Qual é a constante de proporcionalidade?", x, y), strconv.Itoa(k), fmt.Sprintf("Divida y por x: %d / %d = %d.", y, x, k), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Uma relação proporcional tem constante %d. Qual é y quando x = %d?", k, x2), strconv.Itoa(k*x2), fmt.Sprintf("Multiplique a constante por x: %d x %d = %d.", k, x2, k*x2), facts)
	default:
		target := k * x2
		return w10bP(o, fmt.Sprintf("Uma relação proporcional tem constante %d. Para qual x temos y = %d?", k, target), strconv.Itoa(x2), fmt.Sprintf("Divida y pela constante: %d / %d = %d.", target, k, x2), facts)
	}
}

type w10bPercentPointsGen struct{}

func (g *w10bPercentPointsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	old := []int{20, 25, 50}[rand.Intn(3)]
	step := 5 * (1 + rand.Intn(4))
	newer := old + step
	if o != 3 && rand.Intn(2) == 0 && old-step >= 5 {
		newer = old - step
	}
	points := newer - old
	facts := map[string]string{}
	w10bI(facts, "a", old)
	w10bI(facts, "b", newer)
	w10bI(facts, "c", points)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Uma taxa muda de %d%% para %d%%. Qual é a variação em pontos percentuais?", old, newer), strconv.Itoa(points), fmt.Sprintf("Subtraia a taxa antiga da nova taxa: %d - %d = %d pontos percentuais.", newer, old, points), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Uma taxa muda de %d%% para %d%%. Qual é a variação percentual da própria taxa?", old, newer), strconv.Itoa(points*100/old), fmt.Sprintf("A variação é %d pontos percentuais. Divida pela taxa antiga e multiplique por 100: %d / %d x 100 = %d%%.", points, points, old, points*100/old), facts)
	default:
		return w10bP(o, fmt.Sprintf("Uma taxa sobe %d pontos percentuais e chega a %d%%. Qual era a taxa antiga?", step, newer), strconv.Itoa(old), fmt.Sprintf("Subtraia a variação em pontos da nova taxa: %d - %d = %d%%.", newer, step, old), facts)
	}
}

type w10bSuccessiveGen struct{}

func (g *w10bSuccessiveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	base := 100 * (1 + rand.Intn(10))
	p1 := []int{10, 20, 25, 50}[rand.Intn(4)]
	p2 := []int{10, 20, 25, 50}[rand.Intn(4)]
	after1 := base * (100 + p1) / 100
	after2 := after1 * (100 + p2) / 100
	facts := map[string]string{}
	w10bI(facts, "a", base)
	w10bI(facts, "b", p1)
	w10bI(facts, "c", p2)
	w10bI(facts, "after1", after1)
	w10bI(facts, "after2", after2)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Um preço de %d é aumentado em %d%% e depois em mais %d%%. Qual é o preço final?", base, p1, p2), strconv.Itoa(after2), fmt.Sprintf("Após o primeiro aumento o preço é %d. Após o segundo aumento é %d.", after1, after2), facts)
	case 2:
		down := after1 * (100 - p2) / 100
		facts["after2"] = strconv.Itoa(down)
		return w10bP(o, fmt.Sprintf("Um preço de %d é aumentado em %d%% e depois reduzido em %d%%. Qual é o preço final?", base, p1, p2), strconv.Itoa(down), fmt.Sprintf("Após o aumento o preço é %d. Uma redução de %d%% deixa %d.", after1, p2, down), facts)
	default:
		net := ((100+p1)*(100+p2) - 10000) / 100
		return w10bP(o, fmt.Sprintf("Uma quantidade é aumentada em %d%% e depois em %d%%. Qual é a variação percentual líquida?", p1, p2), strconv.Itoa(net), fmt.Sprintf("O multiplicador combinado é %d/100 x %d/100, então a variação líquida é %d%%.", 100+p1, 100+p2, net), facts)
	}
}

type w10bReverseGen struct{}

func (g *w10bReverseGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	p := []int{20, 25, 40, 50, 80}[rand.Intn(5)]
	whole := 100 * (1 + rand.Intn(10))
	part := whole * p / 100
	facts := map[string]string{}
	w10bI(facts, "a", p)
	w10bI(facts, "b", part)
	w10bI(facts, "c", whole)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("%d é %d%% de qual número?", part, p), strconv.Itoa(whole), fmt.Sprintf("Divida a parte pela taxa: %d / 0.%02d = %d.", part, p, whole), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Quanto é %d%% de %d?", p, whole), strconv.Itoa(part), fmt.Sprintf("Multiplique o todo pela taxa: %d x %d/100 = %d.", whole, p, part), facts)
	default:
		return w10bP(o, fmt.Sprintf("%d é quantos por cento de %d?", part, whole), strconv.Itoa(p), fmt.Sprintf("Divida a parte pelo todo e multiplique por 100: %d / %d x 100 = %d%%.", part, whole, p), facts)
	}
}

type w10bDivDecimalGen struct{}

func (g *w10bDivDecimalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	tenths := []int{2, 4, 5, 8, 15, 25}[rand.Intn(6)]
	q := 2 + rand.Intn(18)
	divisor := float64(tenths) / 10
	dividendTenths := tenths * q
	dividend := float64(dividendTenths) / 10
	facts := map[string]string{}
	w10bI(facts, "a", tenths)
	w10bI(facts, "b", q)
	w10bI(facts, "c", q)
	facts["divisor"] = w10bDec(divisor)
	facts["dividend"] = w10bDec(dividend)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Calcule %s ÷ %s.", w10bDec(dividend), w10bDec(divisor)), strconv.Itoa(q), fmt.Sprintf("Multiplique os dois números por 10 para remover a vírgula decimal: %d ÷ %d = %d.", dividendTenths, tenths, q), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Reescreva %s ÷ %s multiplicando os dois números por 10. Qual é o novo dividendo?", w10bDec(dividend), w10bDec(divisor)), strconv.Itoa(dividendTenths), fmt.Sprintf("Multiplicar o dividendo por 10 dá %d.", dividendTenths), facts)
	default:
		return w10bP(o, fmt.Sprintf("Um quociente é %d e o divisor é %s. Qual é o dividendo?", q, w10bDec(divisor)), w10bDec(dividend), fmt.Sprintf("Multiplique o quociente pelo divisor: %d x %s = %s.", q, w10bDec(divisor), w10bDec(dividend)), facts)
	}
}

type w10bEstimateGen struct{}

func (g *w10bEstimateGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a := float64(1+rand.Intn(90)) / 10
	b := float64(1+rand.Intn(90)) / 10
	ea := float64(int(a + 0.5))
	eb := float64(int(b + 0.5))
	facts := map[string]string{}
	facts["a"] = w10bDec(a)
	facts["b"] = w10bDec(b)
	facts["c"] = w10bDec(a + b)
	switch o {
	case 1:
		est := ea + eb
		facts["estimate"] = w10bDec(est)
		facts["exact"] = w10bDec(a + b)
		return w10bP(o, fmt.Sprintf("Estime %s + %s arredondando cada número para o inteiro mais próximo.", w10bDec(a), w10bDec(b)), w10bDec(est), fmt.Sprintf("O arredondamento dá %s + %s = %s.", w10bDec(ea), w10bDec(eb), w10bDec(est)), facts)
	case 2:
		est := ea * eb
		facts["estimate"] = w10bDec(est)
		facts["exact"] = w10bDec(a * b)
		return w10bP(o, fmt.Sprintf("Estime %s x %s arredondando cada número para o inteiro mais próximo.", w10bDec(a), w10bDec(b)), w10bDec(est), fmt.Sprintf("O arredondamento dá %s x %s = %s.", w10bDec(ea), w10bDec(eb), w10bDec(est)), facts)
	default:
		exact := a + b
		facts["estimate"] = w10bDec(ea + eb)
		facts["exact"] = w10bDec(exact)
		return w10bP(o, fmt.Sprintf("Qual é o valor exato de %s + %s?", w10bDec(a), w10bDec(b)), w10bDec(exact), fmt.Sprintf("Some os decimais: %s + %s = %s.", w10bDec(a), w10bDec(b), w10bDec(exact)), facts)
	}
}

type w10bExpandedGen struct{}

func (g *w10bExpandedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	h, t, u := rand.Intn(10), rand.Intn(10), rand.Intn(10)
	tenths, hundredths := rand.Intn(10), rand.Intn(10)
	facts := map[string]string{}
	w10bI(facts, "a", h)
	w10bI(facts, "b", t)
	w10bI(facts, "c", u)
	w10bI(facts, "tenths", tenths)
	w10bI(facts, "hundredths", hundredths)
	switch o {
	case 1:
		asked := "tenths"
		val := float64(tenths) / 10
		if rand.Intn(2) == 0 {
			asked = "hundredths"
			val = float64(hundredths) / 100
		}
		facts["asked"] = asked
		return w10bP(o, fmt.Sprintf("Qual é o valor posicional do algarismo na casa dos %s de %d.%02d?", asked, h*100+t*10+u, tenths*10+hundredths), w10bDec(val), fmt.Sprintf("O algarismo dos %s contribui com %s para o número.", asked, w10bDec(val)), facts)
	case 2:
		val := float64(h*10000+t*1000+u*100+tenths*10+hundredths) / 100
		return w10bP(o, fmt.Sprintf("Escreva %d.%02d como a soma de seus valores posicionais. Qual é a soma?", h*100+t*10+u, tenths*10+hundredths), w10bDec(val), fmt.Sprintf("Os valores posicionais somam %s.", w10bDec(val)), facts)
	default:
		missing := float64(hundredths) / 100
		return w10bP(o, fmt.Sprintf("O número %d.%02d é formado por valores posicionais. Qual valor o algarismo dos centésimos contribui?", h*100+t*10+u, tenths*10+hundredths), w10bDec(missing), fmt.Sprintf("O algarismo dos centésimos contribui com %s.", w10bDec(missing)), facts)
	}
}

type w10bTwoVariablesGen struct{}

func (g *w10bTwoVariablesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a, b, c := 2+rand.Intn(6), 2+rand.Intn(6), rand.Intn(10)
	x, y := 1+rand.Intn(9), 1+rand.Intn(9)
	val := a*x + b*y + c
	facts := map[string]string{}
	w10bI(facts, "a", a)
	w10bI(facts, "b", b)
	w10bI(facts, "c", c)
	w10bI(facts, "x", x)
	w10bI(facts, "y", y)
	w10bI(facts, "value", val)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Calcule o valor de %dx + %dy quando x = %d e y = %d.", a, b, x, y), strconv.Itoa(a*x+b*y), fmt.Sprintf("Substitua: %d(%d) + %d(%d) = %d.", a, x, b, y, a*x+b*y), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Calcule o valor de %dx + %dy + %d quando x = %d e y = %d.", a, b, c, x, y), strconv.Itoa(val), fmt.Sprintf("Substitua e some: %d + %d = %d.", a*x+b*y, c, val), facts)
	default:
		return w10bP(o, fmt.Sprintf("Para %dx + %dy + %d = %d e y = %d, qual é o valor de x?", a, b, c, val, y), strconv.Itoa(x), fmt.Sprintf("Subtraia os termos conhecidos: %d - %d - %d = %d. Divida por %d para obter x = %d.", val, b*y, c, a*x, a, x), facts)
	}
}

type w10bCoefficientGen struct{}

func (g *w10bCoefficientGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a, b, c := 2+rand.Intn(7), 2+rand.Intn(7), rand.Intn(10)
	facts := map[string]string{}
	w10bI(facts, "a", a)
	w10bI(facts, "b", b)
	w10bI(facts, "c", c)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Simplifique o coeficiente de x em %dx + %dx + %d. Qual é o coeficiente?", a, b, c), strconv.Itoa(a+b), fmt.Sprintf("Some os termos semelhantes: %d + %d = %d, então o coeficiente é %d.", a, b, a+b, a+b), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Na expressão %dx + %dx + %d, qual é o termo constante?", a, b, c), strconv.Itoa(c), fmt.Sprintf("O termo constante é o termo sem x: %d.", c), facts)
	default:
		terms := 2
		if c == 0 {
			terms = 1
		}
		return w10bP(o, fmt.Sprintf("Após reduzir os termos semelhantes, quantos termos tem %dx + %dx + %d?", a, b, c), strconv.Itoa(terms), fmt.Sprintf("Os termos com x se combinam em um único termo e a constante é %d, resultando em %d termo(s).", c, terms), facts)
	}
}

type w10bDistributeSimplifyGen struct{}

func (g *w10bDistributeSimplifyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a, b, c := 2+rand.Intn(7), 1+rand.Intn(8), 1+rand.Intn(9)
	x := 1 + rand.Intn(9)
	facts := map[string]string{}
	w10bI(facts, "a", a)
	w10bI(facts, "b", b)
	w10bI(facts, "c", c)
	w10bI(facts, "x", x)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Aplique a propriedade distributiva em %d(x + %d) + %d. Qual é o coeficiente de x?", a, b, c), strconv.Itoa(a), fmt.Sprintf("O termo com x é %dx, então o coeficiente é %d.", a, a), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Aplique a propriedade distributiva em %d(x + %d) + %d. Qual é o termo constante?", a, b, c), strconv.Itoa(a*b+c), fmt.Sprintf("Multiplique %d por %d e some %d: %d + %d = %d.", a, b, c, a*b, c, a*b+c), facts)
	default:
		return w10bP(o, fmt.Sprintf("Calcule o valor de %d(x + %d) + %d em x = %d.", a, b, c, x), strconv.Itoa(a*(x+b)+c), fmt.Sprintf("Primeiro x + %d = %d. Depois %d x %d + %d = %d.", b, x+b, a, x+b, c, a*(x+b)+c), facts)
	}
}

type w10bCheckGen struct{}

func (g *w10bCheckGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a, b, x := 1+rand.Intn(8), rand.Intn(15), 1+rand.Intn(9)
	c := a*x + b
	proposed := x
	if rand.Intn(3) > 0 {
		proposed = x + []int{-3, -2, -1, 1, 2, 3}[rand.Intn(6)]
	}
	lhs := a*proposed + b
	facts := map[string]string{}
	w10bI(facts, "a", a)
	w10bI(facts, "b", b)
	w10bI(facts, "c", c)
	w10bI(facts, "x", x)
	w10bI(facts, "proposed", proposed)
	w10bI(facts, "lhs", lhs)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Para verificar se x = %d resolve %dx + %d = %d, qual é o valor do lado esquerdo?", proposed, a, b, c), strconv.Itoa(lhs), fmt.Sprintf("Substitua x = %d: %d(%d) + %d = %d.", proposed, a, proposed, b, lhs), facts)
	case 2:
		return w10bP(o, fmt.Sprintf("Para %dx + %d = %d e uma solução proposta x = %d, qual é o lado esquerdo menos o lado direito?", a, b, c, proposed), strconv.Itoa(lhs-c), fmt.Sprintf("O lado esquerdo é %d e o lado direito é %d, então a diferença é %d.", lhs, c, lhs-c), facts)
	default:
		return w10bP(o, fmt.Sprintf("Resolva %dx + %d = %d para x.", a, b, c), strconv.Itoa(x), fmt.Sprintf("Subtraia %d de ambos os lados para obter %d, depois divida por %d para obter %d.", b, a*x, a, x), facts)
	}
}

type w10bTimeGen struct{}

func (g *w10bTimeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	h, m := 1+rand.Intn(6), rand.Intn(60)
	facts := map[string]string{}
	w10bI(facts, "a", h)
	w10bI(facts, "b", m)
	w10bI(facts, "c", m)
	switch o {
	case 1:
		return w10bP(o, fmt.Sprintf("Quantos minutos há em %d horas e %d minutos?", h, m), strconv.Itoa(60*h+m), fmt.Sprintf("Cada hora tem 60 minutos: 60 x %d + %d = %d.", h, m, 60*h+m), facts)
	case 2:
		total := 60*h + m
		return w10bP(o, fmt.Sprintf("Quantos segundos há em %d minutos?", total), strconv.Itoa(60*total), fmt.Sprintf("Multiplique por 60: %d x 60 = %d.", total, 60*total), facts)
	default:
		return w10bP(o, fmt.Sprintf("Um evento começa às %d:%02d e dura %d minutos. Quantos minutos após a meia-noite ele termina?", h, m, 45), strconv.Itoa(60*h+m+45), fmt.Sprintf("Converta o início para minutos, %d, e some 45 para obter %d.", 60*h+m, 60*h+m+45), facts)
	}
}

type w10bPrecisionGen struct{}

func (g *w10bPrecisionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w10Ord(ctx)
	a := float64(1+rand.Intn(900)) / 100
	b := float64(1+rand.Intn(900)) / 100
	facts := map[string]string{}
	facts["a"] = w10bDec(a)
	facts["b"] = w10bDec(b)
	facts["c"] = w10bDec(a + b)
	switch o {
	case 1:
		digits := 0
		s := w10bDec(a)
		seen := false
		for _, r := range s {
			if r >= '1' && r <= '9' {
				seen = true
			}
			if seen && r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits < 1 {
			digits = 1
		}
		w10bI(facts, "digits", digits)
		return w10bP(o, fmt.Sprintf("Quantos algarismos significativos há em %s?", s), strconv.Itoa(digits), fmt.Sprintf("Conte do primeiro algarismo diferente de zero até o último algarismo: %d algarismos significativos.", digits), facts)
	case 2:
		rounded := float64(int(a*10+0.5)) / 10
		return w10bP(o, fmt.Sprintf("Arredonde %s para o décimo mais próximo.", w10bDec(a)), w10bDec(rounded), fmt.Sprintf("O algarismo dos centésimos decide o arredondamento, resultando em %s.", w10bDec(rounded)), facts)
	default:
		diff := a - b
		if diff < 0 {
			diff = -diff
		}
		return w10bP(o, fmt.Sprintf("Qual é a diferença entre as duas medidas %s e %s?", w10bDec(a), w10bDec(b)), w10bDec(diff), fmt.Sprintf("Subtraia a medida menor da maior: %s.", w10bDec(diff)), facts)
	}
}
