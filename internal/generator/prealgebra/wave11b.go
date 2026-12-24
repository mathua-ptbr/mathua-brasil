package prealgebra

// Wave 11B prealgebra: function notation, rules read from a table, equations
// with variables on both sides, equations that need distributing, proportions,
// solution counts, compound and absolute-value inequalities, inequality checks,
// unit conversions, powers and subtraction of negatives. Every branch of a kind
// publishes the same fact keys so one authored schema resolves for all three
// knowledge points.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave11B(reg *generator.Registry) {
	reg.Register("prealg.func.notation", &w11bFuncNotationGen{})
	reg.Register("prealg.func.rule", &w11bFuncRuleGen{})
	reg.Register("prealg.eq.variables_both_sides", &w11bBothSidesGen{})
	reg.Register("prealg.eq.distribute", &w11bDistributeGen{})
	reg.Register("prealg.eq.proportion", &w11bProportionGen{})
	reg.Register("prealg.eq.no_solution", &w11bNoSolutionGen{})
	reg.Register("prealg.ineq.compound", &w11bCompoundGen{})
	reg.Register("prealg.ineq.absolute", &w11bAbsoluteGen{})
	reg.Register("prealg.ineq.check", &w11bIneqCheckGen{})
	reg.Register("prealg.measure.capacity", &w11bCapacityGen{})
	reg.Register("prealg.measure.weight", &w11bWeightGen{})
	reg.Register("prealg.measure.area_units", &w11bAreaUnitsGen{})
	reg.Register("prealg.exp.powers_of_ten", &w11bPowersOfTenGen{})
	reg.Register("prealg.exp.expanded_form", &w11bExpandedFormGen{})
	reg.Register("arith.neg.subtract", &w11bSubtractNegativeGen{})
}

func w11bP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w11bI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w11bOrd(ctx generator.GeneratorContext) int {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	return o
}

// w11bClean redraws a bounded number of times when the answer appears in the
// stem as a standalone numeral. See generator.MaxDrawAttempts: after the
// ceiling the last draw is returned, so a stubborn leak stays a visible quality
// defect rather than an unbounded loop.
func w11bClean(ctx generator.GeneratorContext, build func(o int) generator.Problem) generator.Problem {
	o := w11bOrd(ctx)
	var p generator.Problem
	for i := 0; i < generator.MaxDrawAttempts; i++ {
		p = build(o)
		if !w11bLeaks(p.Question, p.Answer) {
			return p
		}
	}
	return p
}

func w11bLeaks(stem, ans string) bool {
	want, err := strconv.Atoi(ans)
	if err != nil {
		return false
	}
	for i := 0; i < len(stem); {
		if stem[i] < '0' || stem[i] > '9' {
			i++
			continue
		}
		j := i
		for j < len(stem) && stem[j] >= '0' && stem[j] <= '9' {
			j++
		}
		start := i
		if i > 0 && stem[i-1] == '-' && (i == 1 || !w11bNumByte(stem[i-2])) {
			start = i - 1
		}
		before := start == 0 || !w11bNumByte(stem[start-1])
		after := j == len(stem) || !w11bNumByte(stem[j])
		if before && after {
			n, convErr := strconv.Atoi(stem[start:j])
			if convErr == nil && n == want {
				return true
			}
		}
		i = j
	}
	return false
}

func w11bNumByte(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' || b == '.'
}

func w11bSide(m, b int) string {
	s := fmt.Sprintf("%dx", m)
	if b < 0 {
		return s + fmt.Sprintf(" - %d", -b)
	}
	return s + fmt.Sprintf(" + %d", b)
}

func w11bEquation(a, b, c, d int) string {
	return fmt.Sprintf("%s = %s", w11bSide(a, b), w11bSide(c, d))
}

func w11bPow(base, exp int) int {
	v := 1
	for i := 0; i < exp; i++ {
		v *= base
	}
	return v
}

// ---------------------------------------------------------------------------
// 1. Function notation
// ---------------------------------------------------------------------------

type w11bFuncNotationGen struct{}

func (g *w11bFuncNotationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		a := 2 + rand.Intn(4)
		facts := map[string]string{}
		w11bI(facts, "a", a)
		switch o {
		case 1:
			b := 1 + rand.Intn(9)
			k := 2 + rand.Intn(7)
			ans := a*k + b
			w11bI(facts, "b", b)
			w11bI(facts, "x", k)
			return w11bP(o,
				fmt.Sprintf("Para a função f(x) = %dx + %d, qual é f(%d)? (digite um número)", a, b, k),
				strconv.Itoa(ans),
				fmt.Sprintf("Substitua x = %d: f(%d) = %d(%d) + %d = %d.", k, k, a, k, b, ans),
				facts)
		case 2:
			k := 2 + rand.Intn(5)
			b := 1
			for {
				b = 1 + rand.Intn(a*k-1)
				if b != (a-1)*k {
					break
				}
			}
			ans := b - a*k
			w11bI(facts, "b", b)
			w11bI(facts, "x", -k)
			return w11bP(o,
				fmt.Sprintf("Para a função f(x) = %dx + %d, qual é f(-%d)? (digite um número)", a, b, k),
				strconv.Itoa(ans),
				fmt.Sprintf("Substitua x = -%d: f(-%d) = %d(-%d) + %d = %d.", k, k, a, k, b, ans),
				facts)
		default:
			b := 1 + rand.Intn(9)
			x := 10 + rand.Intn(12)
			value := a*x + b
			w11bI(facts, "b", b)
			w11bI(facts, "x", x)
			return w11bP(o,
				fmt.Sprintf("Para a função f(x) = %dx + %d, qual entrada x faz f(x) = %d? (digite um número)", a, b, value),
				strconv.Itoa(x),
				fmt.Sprintf("Resolva %dx + %d = %d. Subtraia %d e divida por %d: x = %d.", a, b, value, b, a, x),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 2. Writing a function rule from a table
// ---------------------------------------------------------------------------

type w11bFuncRuleGen struct{}

func (g *w11bFuncRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		facts := map[string]string{}
		w11bI(facts, "x", 4)
		switch o {
		case 1:
			a := 2 + rand.Intn(5)
			b := 1 + rand.Intn(9)
			y1, y2, y3 := a+b, 2*a+b, 3*a+b
			ans := 4*a + b
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			return w11bP(o,
				fmt.Sprintf("Uma tabela segue uma regra linear. Suas linhas são (1, %d), (2, %d) e (3, %d). Qual é a saída quando a entrada é 4? (digite um número)", y1, y2, y3),
				strconv.Itoa(ans),
				fmt.Sprintf("As saídas aumentam %d a cada passo de 1, então o multiplicador é %d. Trabalhando de trás para frente, o valor inicial é %d. Em x = 4, y = %d x 4 + %d = %d.", a, a, b, a, b, ans),
				facts)
		case 2:
			a := 5 + rand.Intn(11)
			b := 2 + rand.Intn(8)
			y1, y2, y3 := a+b, 2*a+b, 3*a+b
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			return w11bP(o,
				fmt.Sprintf("Uma tabela segue uma regra linear. Suas linhas são (1, %d), (2, %d) e (3, %d). Qual é o multiplicador na regra y = ax + b? (digite um número)", y1, y2, y3),
				strconv.Itoa(a),
				fmt.Sprintf("As saídas aumentam %d cada vez que a entrada aumenta 1, então o multiplicador é %d.", y2-y1, a),
				facts)
		default:
			a := 2 + rand.Intn(5)
			b := 5 + rand.Intn(11)
			y1, y2, y3 := a+b, 2*a+b, 3*a+b
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			return w11bP(o,
				fmt.Sprintf("Uma tabela segue uma regra linear. Suas linhas são (1, %d), (2, %d) e (3, %d). Qual é o valor inicial, a saída quando a entrada é 0? (digite um número)", y1, y2, y3),
				strconv.Itoa(b),
				fmt.Sprintf("O multiplicador é %d, então a partir da linha (1, %d) o valor inicial é %d - %d = %d.", a, y1, y1, a, b),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 3. Equations with variables on both sides
// ---------------------------------------------------------------------------

type w11bBothSidesGen struct{}

func (g *w11bBothSidesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		facts := map[string]string{}
		var a, b, c, d, x int
		switch o {
		case 1:
			c = 2 + rand.Intn(4)
			a = c + 1 + rand.Intn(4)
			x = 10 + rand.Intn(12)
			b = 1 + rand.Intn(6)
			d = (a-c)*x + b
		case 2:
			a = 2 + rand.Intn(4)
			c = a + 1 + rand.Intn(4)
			x = 10 + rand.Intn(12)
			d = 1 + rand.Intn(6)
			b = (c-a)*x + d
		default:
			c = 2 + rand.Intn(3)
			a = c + 1 + rand.Intn(3)
			x = 10 + rand.Intn(12)
			d = 1 + rand.Intn(6)
			b = d - (a-c)*x
		}
		w11bI(facts, "a", a)
		w11bI(facts, "b", b)
		w11bI(facts, "c", c)
		w11bI(facts, "d", d)
		q := fmt.Sprintf("Resolva para x: %s. (digite um número)", w11bEquation(a, b, c, d))
		if o == 2 {
			q = fmt.Sprintf("Encontre o valor de x em %s. (digite um número)", w11bEquation(a, b, c, d))
		}
		if o == 3 {
			q = fmt.Sprintf("Resolva a equação %s, em que um dos lados tem uma subtração. (digite um número)", w11bEquation(a, b, c, d))
		}
		ex := fmt.Sprintf("Reúna os x em um lado: (%d - %d)x = %d - %d, então %dx = %d e x = %d.", a, c, d, b, a-c, d-b, x)
		return w11bP(o, q, strconv.Itoa(x), ex, facts)
	})
}

// ---------------------------------------------------------------------------
// 4. Equations that need distributing first
// ---------------------------------------------------------------------------

type w11bDistributeGen struct{}

func (g *w11bDistributeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		a := 2 + rand.Intn(5)
		x := 10 + rand.Intn(12)
		facts := map[string]string{}
		w11bI(facts, "a", a)
		switch o {
		case 1:
			b := 1 + rand.Intn(9)
			c := a * (x + b)
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "d", 0)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: %d(x + %d) = %d. (digite um número)", a, b, c),
				strconv.Itoa(x),
				fmt.Sprintf("Divida ambos os lados por %d: x + %d = %d. Subtraia %d: x = %d.", a, b, c/a, b, x),
				facts)
		case 2:
			b := -(2 + rand.Intn(8))
			c := a * (x + b)
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "d", 0)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: %d(x - %d) = %d. (digite um número)", a, -b, c),
				strconv.Itoa(x),
				fmt.Sprintf("Divida ambos os lados por %d: x - %d = %d. Some %d: x = %d.", a, -b, c/a, -b, x),
				facts)
		default:
			b := 1 + rand.Intn(9)
			d := 1 + rand.Intn(9)
			c := a * (x + b)
			e := c + d
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "d", d)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: %d(x + %d) + %d = %d. (digite um número)", a, b, d, e),
				strconv.Itoa(x),
				fmt.Sprintf("Subtraia %d de ambos os lados: %d(x + %d) = %d. Divida por %d: x + %d = %d, então x = %d.", d, a, b, c, a, b, c/a, x),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 5. Equations that are proportions
// ---------------------------------------------------------------------------

type w11bProportionGen struct{}

func (g *w11bProportionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		facts := map[string]string{}
		switch o {
		case 1:
			a := 2 + rand.Intn(5)
			c := 2 + rand.Intn(5)
			for c == a {
				c = 2 + rand.Intn(5)
			}
			t := 7 + rand.Intn(12)
			x := a * t
			b := c * t
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "s", 0)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: x/%d = %d/%d. (digite um número)", a, b, c),
				strconv.Itoa(x),
				fmt.Sprintf("Multiplique em cruz: x vezes %d é igual a %d vezes %d. Então x = %d / %d = %d.", c, a, b, a*b, c, x),
				facts)
		case 2:
			b := 2 + rand.Intn(5)
			c := 2 + rand.Intn(5)
			for c == b {
				c = 2 + rand.Intn(5)
			}
			t := 7 + rand.Intn(12)
			x := c * t
			a := b * t
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "s", 0)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: %d/x = %d/%d. (digite um número)", a, b, c),
				strconv.Itoa(x),
				fmt.Sprintf("Multiplique em cruz: %d vezes %d é igual a %d vezes x. Então x = %d / %d = %d.", a, c, b, a*c, b, x),
				facts)
		default:
			a := 2 + rand.Intn(5)
			c := 2 + rand.Intn(5)
			t := 10 + rand.Intn(9)
			b := c * t
			s := 1 + rand.Intn(9)
			x := a*t - s
			w11bI(facts, "a", a)
			w11bI(facts, "b", b)
			w11bI(facts, "c", c)
			w11bI(facts, "s", s)
			return w11bP(o,
				fmt.Sprintf("Resolva para x: (x + %d)/%d = %d/%d. (digite um número)", s, a, b, c),
				strconv.Itoa(x),
				fmt.Sprintf("Multiplique em cruz: (x + %d) vezes %d é igual a %d vezes %d. Então x + %d = %d e x = %d.", s, c, a, b, s, a*b/c, x),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 6. No solution or infinitely many solutions
// ---------------------------------------------------------------------------

type w11bNoSolutionGen struct{}

func (g *w11bNoSolutionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		facts := map[string]string{}
		var a, b, c, d, ans int
		var q, ex string
		switch o {
		case 1:
			a = 2 + rand.Intn(8)
			c = 2 + rand.Intn(8)
			for c == a {
				c = 2 + rand.Intn(8)
			}
			b = 2 + rand.Intn(8)
			d = 2 + rand.Intn(8)
			ans = 1
			q = fmt.Sprintf("Quantas soluções tem a equação %s? Digite zero quando não houver solução, um quando houver exatamente uma solução e dois quando todo número for solução. (digite um número)", w11bEquation(a, b, c, d))
			ex = fmt.Sprintf("Subtraia %dx de ambos os lados: (%d - %d)x = %d - %d. O coeficiente de x não é zero, então há exatamente uma solução.", c, a, c, d, b)
		case 2:
			a = 2 + rand.Intn(8)
			c = a
			b = 2 + rand.Intn(8)
			d = 2 + rand.Intn(8)
			for d == b {
				d = 2 + rand.Intn(8)
			}
			ans = 0
			q = fmt.Sprintf("Quantas soluções tem a equação %s? Digite zero quando não houver solução, um quando houver exatamente uma solução e dois quando todo número for solução. (digite um número)", w11bEquation(a, b, c, d))
			ex = fmt.Sprintf("Subtraia %dx de ambos os lados: 0 = %d - %d, o que é falso, então nenhum valor de x funciona.", c, d, b)
		default:
			a = 3 + rand.Intn(7)
			b = 3 + rand.Intn(7)
			c = a
			d = b
			ans = 2
			q = fmt.Sprintf("Quantas soluções tem a equação %s? Digite zero quando não houver solução, um quando houver exatamente uma solução e dois quando todo número for solução. (digite um número)", w11bEquation(a, b, c, d))
			ex = "Os dois lados são idênticos, então todo valor de x é solução."
		}
		w11bI(facts, "a", a)
		w11bI(facts, "b", b)
		w11bI(facts, "c", c)
		w11bI(facts, "d", d)
		return w11bP(o, q, strconv.Itoa(ans), ex, facts)
	})
}

// ---------------------------------------------------------------------------
// 7. Compound inequalities
// ---------------------------------------------------------------------------

type w11bCompoundGen struct{}

func (g *w11bCompoundGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		facts := map[string]string{}
		var lo, hi, n, ans int
		var q, ex string
		switch o {
		case 1:
			lo = 2 + rand.Intn(29)
			hi = lo + 2 + rand.Intn(21)
			ans = hi - lo - 1
			q = fmt.Sprintf("Quantos inteiros x satisfazem %d < x < %d? (digite um número)", lo, hi)
			ex = fmt.Sprintf("Os inteiros estritamente entre %d e %d vão de %d a %d, o que dá %d números.", lo, hi, lo+1, hi-1, ans)
		case 2:
			lo = 2 + rand.Intn(29)
			hi = lo + 2 + rand.Intn(21)
			ans = hi - lo + 1
			q = fmt.Sprintf("Quantos inteiros x satisfazem %d ≤ x ≤ %d? (digite um número)", lo, hi)
			ex = fmt.Sprintf("Conte os dois extremos: %d - %d + 1 = %d.", hi, lo, ans)
		default:
			n = 20 + rand.Intn(41)
			inside := 1 + rand.Intn(15)
			maxLo := n - inside - 2
			lo = 2 + rand.Intn(maxLo-1)
			hi = lo + inside + 1
			ans = n - inside
			q = fmt.Sprintf("Quantos inteiros x com 1 ≤ x ≤ %d ficam fora do intervalo aberto %d < x < %d? (digite um número)", n, lo, hi)
			ex = fmt.Sprintf("Os inteiros dentro do intervalo aberto são %d - %d - 1 = %d, então fora dele, no intervalo de 1 a %d, há %d - %d = %d.", hi, lo, inside, n, n, inside, ans)
		}
		w11bI(facts, "lo", lo)
		w11bI(facts, "hi", hi)
		w11bI(facts, "n", n)
		return w11bP(o, q, strconv.Itoa(ans), ex, facts)
	})
}

// ---------------------------------------------------------------------------
// 8. Absolute value inequalities
// ---------------------------------------------------------------------------

type w11bAbsoluteGen struct{}

func (g *w11bAbsoluteGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		var a int
		var q string
		switch o {
		case 1:
			a = 2 + rand.Intn(5)
			q = fmt.Sprintf("Quantos valores inteiros de x satisfazem |x| < %d? (digite um número)", a)
		case 2:
			a = 7 + rand.Intn(5)
			q = fmt.Sprintf("Conte os inteiros x que satisfazem |x| < %d. (digite um número)", a)
		default:
			a = 12 + rand.Intn(7)
			q = fmt.Sprintf("Qual é o número de inteiros x com |x| < %d? (digite um número)", a)
		}
		ans := 2*a - 1
		facts := map[string]string{}
		w11bI(facts, "a", a)
		return w11bP(o, q, strconv.Itoa(ans),
			fmt.Sprintf("Os inteiros vão de -%d a %d, o que dá %d valores.", a-1, a-1, ans), facts)
	})
}

// ---------------------------------------------------------------------------
// 9. Checking a solution to an inequality
// ---------------------------------------------------------------------------

type w11bIneqCheckGen struct{}

func (g *w11bIneqCheckGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		a := 2 + rand.Intn(8)
		b := 2 + rand.Intn(8)
		x := 2 + rand.Intn(8)
		facts := map[string]string{}
		w11bI(facts, "a", a)
		w11bI(facts, "b", b)
		w11bI(facts, "x", x)
		var c, ans int
		var q string
		switch o {
		case 1:
			slack := 1 + rand.Intn(9)
			c = a*x + b + slack
			ans = 1
			q = fmt.Sprintf("Verifique se x = %d satisfaz %dx + %d < %d. Digite um quando a afirmação for verdadeira e zero quando for falsa. (digite um número)", x, a, b, c)
		case 2:
			base := a*x + b
			slack := 1 + rand.Intn(base-1)
			c = base - slack
			ans = 0
			q = fmt.Sprintf("Teste o valor x = %d na inequação %dx + %d < %d. Digite um quando a afirmação for verdadeira e zero quando for falsa. (digite um número)", x, a, b, c)
		default:
			c = a*x + b
			ans = 0
			q = fmt.Sprintf("Para x = %d, os dois lados de %dx + %d = %d são iguais. A inequação %dx + %d < %d é verdadeira? Digite um quando a afirmação for verdadeira e zero quando for falsa. (digite um número)", x, a, b, c, a, b, c)
		}
		w11bI(facts, "c", c)
		return w11bP(o, q, strconv.Itoa(ans),
			fmt.Sprintf("Substitua x = %d: %d(%d) + %d = %d. Compare isso com %d.", x, a, x, b, a*x+b, c), facts)
	})
}

// ---------------------------------------------------------------------------
// 10-12. Unit conversions
// ---------------------------------------------------------------------------

type w11bUnitCase struct {
	sentence     string
	fromSingular string
	targetPlural string
	factor       int
}

func w11bUnitProblem(o int, cases [3]w11bUnitCase) generator.Problem {
	c := cases[o-1]
	quantity := 2 + rand.Intn(11)
	ans := quantity * c.factor
	facts := map[string]string{}
	w11bI(facts, "quantity", quantity)
	w11bI(facts, "factor", c.factor)
	q := fmt.Sprintf("%s Quantos %s são? (1 %s = %d %s) (digite um número)",
		fmt.Sprintf(c.sentence, quantity), c.targetPlural, c.fromSingular, c.factor, c.targetPlural)
	return w11bP(o, q, strconv.Itoa(ans),
		fmt.Sprintf("Multiplique a quantidade pelo fator de conversão: %d x %d = %d %s.", quantity, c.factor, ans, c.targetPlural),
		facts)
}

var w11bCapacityCases = [3]w11bUnitCase{
	{"Um fornecedor de buffet tem %d galões de limonada.", "gallon", "cups", 16},
	{"Uma receita usa %d quartos de caldo.", "quart", "cups", 4},
	{"Um tanque comporta %d galões de água.", "gallon", "quarts", 4},
}

type w11bCapacityGen struct{}

func (g *w11bCapacityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem { return w11bUnitProblem(o, w11bCapacityCases) })
}

var w11bWeightCases = [3]w11bUnitCase{
	{"Um pacote pesa %d libras.", "pound", "ounces", 16},
	{"Um saco de farinha tem massa de %d quilogramas.", "kilogram", "grams", 1000},
	{"Um caminhão pequeno transporta %d toneladas de cascalho.", "ton", "pounds", 2000},
}

type w11bWeightGen struct{}

func (g *w11bWeightGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem { return w11bUnitProblem(o, w11bWeightCases) })
}

var w11bAreaUnitsCases = [3]w11bUnitCase{
	{"Um jardim mede %d jardas quadradas.", "jarda quadrada", "pés quadrados", 9},
	{"Um azulejo mede %d metros quadrados.", "metro quadrado", "centímetros quadrados", 10000},
	{"Uma chapa de metal mede %d pés quadrados.", "pé quadrado", "polegadas quadradas", 144},
}

type w11bAreaUnitsGen struct{}

func (g *w11bAreaUnitsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem { return w11bUnitProblem(o, w11bAreaUnitsCases) })
}

// ---------------------------------------------------------------------------
// 13. Powers of ten
// ---------------------------------------------------------------------------

type w11bPowersOfTenGen struct{}

func (g *w11bPowersOfTenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		var n int
		var q string
		switch o {
		case 1:
			n = rand.Intn(5)
			// "ten" rather than "10" keeps the base from printing the
			// answer when the exponent is 1.
			q = fmt.Sprintf("Quanto é dez elevado à potência %d? (digite um número)", n)
		case 2:
			n = 5 + rand.Intn(5)
			q = fmt.Sprintf("Escreva 10^%d como um número comum. (digite um número)", n)
		default:
			n = 10 + rand.Intn(5)
			q = fmt.Sprintf("Uma potência de dez é escrita como 10^%d. Qual é o seu valor? (digite um número)", n)
		}
		ans := w11bPow(10, n)
		facts := map[string]string{}
		w11bI(facts, "exponent", n)
		ex := fmt.Sprintf("10^%d é um 1 seguido de %d zeros, que é %d.", n, n, ans)
		if n == 0 {
			ex = "Qualquer número diferente de zero elevado à potência 0 é igual a 1."
		} else if n == 1 {
			ex = "A primeira potência de dez é o próprio dez, então 10^1 = 10."
		}
		return w11bP(o, q, strconv.Itoa(ans), ex, facts)
	})
}

// ---------------------------------------------------------------------------
// 14. Expanded form of a power
// ---------------------------------------------------------------------------

type w11bExpandedFormGen struct{}

func (g *w11bExpandedFormGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		var base, exp int
		var q string
		switch o {
		case 1:
			base, exp = 2, 3+rand.Intn(5)
			q = fmt.Sprintf("Qual é o valor de 2^%d? (digite um número)", exp)
		case 2:
			base, exp = 3, 2+rand.Intn(8)
			q = fmt.Sprintf("Uma potência é escrita como 3^%d. Qual é o seu valor? (digite um número)", exp)
		default:
			base, exp = 4+rand.Intn(2), 2+rand.Intn(5)
			q = fmt.Sprintf("Calcule %d^%d. (digite um número)", base, exp)
		}
		ans := w11bPow(base, exp)
		facts := map[string]string{}
		w11bI(facts, "base", base)
		w11bI(facts, "exponent", exp)
		return w11bP(o, q, strconv.Itoa(ans),
			fmt.Sprintf("O expoente indica quantas cópias de %d devem ser multiplicadas: %d^%d = %d.", base, base, exp, ans), facts)
	})
}

// ---------------------------------------------------------------------------
// 15. Subtracting negative numbers
// ---------------------------------------------------------------------------

type w11bSubtractNegativeGen struct{}

func (g *w11bSubtractNegativeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return w11bClean(ctx, func(o int) generator.Problem {
		a := 2 + rand.Intn(11)
		b := 2 + rand.Intn(11)
		facts := map[string]string{}
		w11bI(facts, "a", a)
		w11bI(facts, "b", b)
		var q, ex string
		var ans int
		switch o {
		case 1:
			ans = a + b
			q = fmt.Sprintf("Calcule %d - (-%d). (digite um número)", a, b)
			ex = fmt.Sprintf("Subtrair um número negativo é o mesmo que somar: %d - (-%d) = %d + %d = %d.", a, b, a, b, ans)
		case 2:
			ans = b - a
			q = fmt.Sprintf("Calcule -%d - (-%d). (digite um número)", a, b)
			ex = fmt.Sprintf("Subtrair um número negativo é o mesmo que somar: -%d - (-%d) = -%d + %d = %d.", a, b, a, b, ans)
		default:
			ans = -(a + b)
			q = fmt.Sprintf("Calcule -%d - %d. (digite um número)", a, b)
			ex = fmt.Sprintf("Ambos os termos são negativos, então some seus valores absolutos e mantenha o sinal de menos: -%d - %d = %d.", a, b, ans)
		}
		return w11bP(o, q, strconv.Itoa(ans), ex, facts)
	})
}
