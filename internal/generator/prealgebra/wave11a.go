package prealgebra

// Wave 11A prealgebra: number-line decimals, decimal comparison, repeating
// decimals, money multi-step problems, benchmark percents, depreciation,
// concentration, tip splitting, similar figures, recipes, mixtures, speed,
// density, negative substitution, common factors and independent/dependent
// variables. Every branch of a kind publishes the same fact keys so an
// authored solution schema resolves for all three knowledge points.

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave11A(reg *generator.Registry) {
	reg.Register("dec.basics.number_line", &w11aNumberLineGen{})
	reg.Register("dec.ops.compare_order", &w11aCompareOrderGen{})
	reg.Register("dec.convert.repeating", &w11aRepeatingGen{})
	reg.Register("dec.ops.word_multi_step", &w11aWordMultiStepGen{})
	reg.Register("pct.basics.benchmarks", &w11aBenchmarkGen{})
	reg.Register("pct.ops.depreciation", &w11aDepreciationGen{})
	reg.Register("pct.ops.concentration", &w11aConcentrationGen{})
	reg.Register("pct.ops.tip_split", &w11aTipSplitGen{})
	reg.Register("ratio.ops.similar_figures", &w11aSimilarFiguresGen{})
	reg.Register("ratio.ops.recipe", &w11aRecipeGen{})
	reg.Register("ratio.ops.mixture", &w11aMixtureGen{})
	reg.Register("ratio.ops.speed", &w11aSpeedGen{})
	reg.Register("ratio.ops.density", &w11aDensityGen{})
	reg.Register("prealg.expr.substitute_negative", &w11aSubstituteNegativeGen{})
	reg.Register("prealg.expr.factor_common", &w11aFactorCommonGen{})
	reg.Register("prealg.var.independent_dependent", &w11aIndependentDependentGen{})
}

func w11aP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	if facts == nil {
		facts = map[string]string{}
	}
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w11aI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w11aOrd(ctx generator.GeneratorContext) int {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	return o
}

func w11aGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// w11aDec renders a whole number of tenths, keeping the sign in front of the
// zero for values between -1 and 0.
func w11aDec(tenths int) string {
	if tenths < 0 {
		return "-" + w11aDec(-tenths)
	}
	return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
}

var (
	w11aOverline    = regexp.MustCompile(`\\overline\{[^}]*\}`)
	w11aNumberToken = regexp.MustCompile(`-?[0-9]+(\.[0-9]+)?`)
)

// w11aPrintsAnswer reports whether the stem already contains the answer as a
// standalone number. A digit inside a repeating-decimal overline is notation,
// not the answer, so that group is removed before the scan.
func w11aPrintsAnswer(question, answer string) bool {
	question = w11aOverline.ReplaceAllString(question, "")
	for _, tok := range w11aNumberToken.FindAllString(question, -1) {
		if tok == answer {
			return true
		}
	}
	return false
}

// w11aAvoidAnswer redraws a problem when its stem would print the answer.
func w11aAvoidAnswer(makeProblem func() generator.Problem) generator.Problem {
	var p generator.Problem
	for i := 0; i < generator.MaxDrawAttempts; i++ {
		p = makeProblem()
		if !w11aPrintsAnswer(p.Question, p.Answer) {
			return p
		}
	}
	return p
}

// w11aBag serves each value once per shuffle. A few ordinals have only a
// handful of possible answers, so an independent draw can repeat itself and
// leave twelve draws with fewer than five distinct answers.
type w11aBag struct {
	mu     sync.Mutex
	values []int
	next   int
}

func w11aNewBag(values ...int) *w11aBag {
	b := &w11aBag{values: append([]int(nil), values...)}
	rand.Shuffle(len(b.values), func(i, j int) { b.values[i], b.values[j] = b.values[j], b.values[i] })
	return b
}

func (b *w11aBag) Next() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.next >= len(b.values) {
		rand.Shuffle(len(b.values), func(i, j int) { b.values[i], b.values[j] = b.values[j], b.values[i] })
		b.next = 0
	}
	v := b.values[b.next]
	b.next++
	return v
}

var (
	w11aNumberTenths1 = w11aNewBag(1, 2, 3, 4, 5, 6, 7, 8, 9)
	w11aNumberTenths3 = w11aNewBag(1, 2, 3, 4, 5, 6, 7, 8, 9)
	w11aRepeatDigits  = w11aNewBag(1, 2, 3, 4, 5, 6, 7, 8)
	w11aCompareCounts = [3]*w11aBag{
		w11aNewBag(0, 1, 2, 3, 4, 5, 6, 7, 8),
		w11aNewBag(0, 1, 2, 3, 4, 5, 6, 7, 8),
		w11aNewBag(0, 1, 2, 3, 4, 5, 6, 7, 8),
	}
	w11aFactorGCFs = w11aNewBag(2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12)
)

func w11aLinearExpr(a, b int) string {
	if b < 0 {
		return fmt.Sprintf("%dx - %d", a, -b)
	}
	return fmt.Sprintf("%dx + %d", a, b)
}

// ---------------------------------------------------------------------------
// 1. A point between whole numbers on a number line
// ---------------------------------------------------------------------------

type w11aNumberLineGen struct{}

func (g *w11aNumberLineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		switch o {
		case 1:
			base := 1 + rand.Intn(30)
			tenths := w11aNumberTenths1.Next()
			value := base*10 + tenths
			facts := map[string]string{}
			facts["value"] = w11aDec(value)
			w11aI(facts, "base", base)
			w11aI(facts, "tenths", tenths)
			return w11aP(o,
				fmt.Sprintf("Um ponto está em %s em uma reta numérica, entre dois números inteiros. Quantos décimos acima do número inteiro inferior está o ponto? (digite um número)", w11aDec(value)),
				strconv.Itoa(tenths),
				fmt.Sprintf("O número inteiro inferior é %d e o ponto é %s, então ele está %d décimos acima dele.", base, w11aDec(value), tenths),
				facts)
		case 2:
			base := 1 + rand.Intn(30)
			tenths := 1 + rand.Intn(9)
			value := base*10 + tenths
			answer := base
			if tenths >= 5 {
				answer = base + 1
			}
			facts := map[string]string{}
			facts["value"] = w11aDec(value)
			w11aI(facts, "base", base)
			w11aI(facts, "tenths", tenths)
			return w11aP(o,
				fmt.Sprintf("Um ponto está em %s em uma reta numérica. Para qual número inteiro o ponto arredonda, com metade arredondada para longe do zero? (digite um número)", w11aDec(value)),
				strconv.Itoa(answer),
				fmt.Sprintf("O algarismo dos décimos é %d, então o ponto arredonda para %d.", tenths, answer),
				facts)
		default:
			magnitude := 1 + rand.Intn(30)
			tenths := w11aNumberTenths3.Next()
			value := -(magnitude*10 + tenths)
			base := -magnitude - 1
			above := 10 - tenths
			facts := map[string]string{}
			facts["value"] = w11aDec(value)
			w11aI(facts, "base", base)
			w11aI(facts, "tenths", above)
			return w11aP(o,
				fmt.Sprintf("Um ponto está em %s em uma reta numérica, abaixo dos números inteiros. Quantos décimos acima do número inteiro inferior está o ponto? (digite um número)", w11aDec(value)),
				strconv.Itoa(above),
				fmt.Sprintf("O número inteiro inferior é %d, e %s está %d décimos acima dele.", base, w11aDec(value), above),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 2. Counting decimals against a threshold
// ---------------------------------------------------------------------------

type w11aCompareOrderGen struct{}

func w11aSplitDecimals(threshold, count, n int, countAbove bool) []int {
	vals := make([]int, 0, n)
	seen := map[int]bool{}
	high := count
	if !countAbove {
		high = n - count
	}
	for len(vals) < high {
		v := threshold + 1 + rand.Intn(80)
		if v == 0 || seen[v] {
			continue
		}
		seen[v] = true
		vals = append(vals, v)
	}
	for len(vals) < n {
		v := threshold - 1 - rand.Intn(80)
		if v == 0 || seen[v] {
			continue
		}
		seen[v] = true
		vals = append(vals, v)
	}
	rand.Shuffle(len(vals), func(i, j int) { vals[i], vals[j] = vals[j], vals[i] })
	return vals
}

func w11aDecList(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = w11aDec(v)
	}
	return strings.Join(parts, ", ")
}

func (g *w11aCompareOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		n := 4 + rand.Intn(5)
		count := w11aCompareCounts[o-1].Next()
		if count > n {
			n = count
		}
		var threshold int
		countAbove := true
		if o == 1 {
			threshold = 10 + rand.Intn(40)
		} else if o == 2 {
			threshold = -(10 + rand.Intn(40))
		} else {
			threshold = 10 + rand.Intn(40)
			countAbove = false
		}
		vals := w11aSplitDecimals(threshold, count, n, countAbove)
		facts := map[string]string{}
		facts["threshold"] = w11aDec(threshold)
		facts["values"] = w11aDecList(vals)
		w11aI(facts, "count", count)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("Considere os decimais %s. Quantos deles são maiores que o limite positivo %s? (digite um número)", w11aDecList(vals), w11aDec(threshold)),
				strconv.Itoa(count),
				fmt.Sprintf("Compare cada decimal com %s e conte os que estão acima dele: %d.", w11aDec(threshold), count),
				facts)
		case 2:
			return w11aP(o,
				fmt.Sprintf("Considere os decimais %s. O limite %s é negativo. Quantos dos decimais são maiores que ele? (digite um número)", w11aDecList(vals), w11aDec(threshold)),
				strconv.Itoa(count),
				fmt.Sprintf("Um decimal é maior que %s quando está à sua direita na reta numérica. Há %d desses decimais.", w11aDec(threshold), count),
				facts)
		default:
			return w11aP(o,
				fmt.Sprintf("Considere os decimais %s. Quantos deles são menores que o limite positivo %s? (digite um número)", w11aDecList(vals), w11aDec(threshold)),
				strconv.Itoa(count),
				fmt.Sprintf("Compare cada decimal com %s e conte os que estão abaixo dele: %d.", w11aDec(threshold), count),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 3. Repeating decimals as fractions with denominator 9, 99 or 999
// ---------------------------------------------------------------------------

type w11aRepeatingGen struct{}

func (g *w11aRepeatingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		var digits string
		var denominator int
		switch o {
		case 1:
			d := w11aRepeatDigits.Next()
			digits = strconv.Itoa(d)
			denominator = 9
		case 2:
			for {
				a := 1 + rand.Intn(9)
				b := rand.Intn(10)
				num := 10*a + b
				if num == 99 {
					continue
				}
				digits = fmt.Sprintf("%d%d", a, b)
				denominator = 99
				break
			}
		default:
			for {
				a := 1 + rand.Intn(9)
				b := rand.Intn(10)
				c := rand.Intn(10)
				num := 100*a + 10*b + c
				if num == 999 {
					continue
				}
				digits = fmt.Sprintf("%d%d%d", a, b, c)
				denominator = 999
				break
			}
		}
		num, _ := strconv.Atoi(digits)
		facts := map[string]string{}
		facts["digit"] = digits
		w11aI(facts, "denominator", denominator)
		word, noun := "two", "digits"
		if o == 1 {
			word, noun = "one", "digit"
		} else if o == 3 {
			word = "three"
		}
		return w11aP(o,
			fmt.Sprintf("O decimal \\(0.\\overline{%s}\\) repete %s %s. Com denominador %d, qual numerador dá o mesmo valor? (digite um número)", digits, word, noun, denominator),
			strconv.Itoa(num),
			fmt.Sprintf("O bloco que se repete é %s, então a fração é %d/%d antes de simplificar.", digits, num, denominator),
			facts)
	})
}

// ---------------------------------------------------------------------------
// 4. Multi-step money problems
// ---------------------------------------------------------------------------

type w11aWordMultiStepGen struct{}

func (g *w11aWordMultiStepGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		facts := map[string]string{}
		switch o {
		case 1:
			p1 := 2 * (2 + rand.Intn(8))
			p2 := 2 * (2 + rand.Intn(8))
			for p1 == p2 {
				p2 = 2 * (2 + rand.Intn(8))
			}
			fee := 1 + rand.Intn(5)
			items := 2
			price := (p1 + p2) / 2
			total := items*price + fee
			w11aI(facts, "items", items)
			w11aI(facts, "price", price)
			w11aI(facts, "fee", fee)
			w11aI(facts, "total", total)
			return w11aP(o,
				fmt.Sprintf("Um comprador leva dois itens que custam $%d e $%d e paga uma taxa de $%d. Qual é o custo total em dólares? (digite um número)", p1, p2, fee),
				strconv.Itoa(total),
				fmt.Sprintf("Os dois itens custam $%d + $%d = $%d, e a taxa resulta em $%d.", p1, p2, p1+p2, total),
				facts)
		case 2:
			items := 2 + rand.Intn(4)
			price := 3 + rand.Intn(7)
			discount := 1 + rand.Intn(price-1)
			fee := -discount
			total := items*price + fee
			w11aI(facts, "items", items)
			w11aI(facts, "price", price)
			w11aI(facts, "fee", fee)
			w11aI(facts, "total", total)
			return w11aP(o,
				fmt.Sprintf("Um comprador leva %d itens a $%d cada. Um desconto de $%d é aplicado. Qual é o custo total em dólares? (digite um número)", items, price, discount),
				strconv.Itoa(total),
				fmt.Sprintf("Os itens custam %d x $%d = $%d. Subtraia o desconto de $%d para obter $%d.", items, price, items*price, discount, total),
				facts)
		default:
			items := 2 + rand.Intn(6)
			price := 3 + rand.Intn(10)
			fee := 1 + rand.Intn(3)
			cost := items*price + fee
			change := 1 + rand.Intn(30)
			total := cost + change
			w11aI(facts, "items", items)
			w11aI(facts, "price", price)
			w11aI(facts, "fee", fee)
			w11aI(facts, "total", total)
			return w11aP(o,
				fmt.Sprintf("Um comprador leva %d itens a $%d cada e paga uma taxa de serviço de $%d. Ele entrega $%d. Quanto de troco, em dólares, ele recebe? (digite um número)", items, price, fee, total),
				strconv.Itoa(change),
				fmt.Sprintf("A conta é %d x $%d + $%d = $%d. O troco é $%d - $%d = $%d.", items, price, fee, cost, total, cost, change),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 5. Benchmark percents
// ---------------------------------------------------------------------------

type w11aBenchmarkGen struct{}

func (g *w11aBenchmarkGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		percent, number := 0, 0
		switch o {
		case 1:
			percent = 10
			number = 10 * (1 + rand.Intn(60))
		case 2:
			if rand.Intn(2) == 0 {
				percent = 25
			} else {
				percent = 50
			}
			number = 4 * (1 + rand.Intn(60))
		default:
			percent = 1
			number = 100 * (1 + rand.Intn(60))
		}
		answer := number * percent / 100
		facts := map[string]string{}
		w11aI(facts, "percent", percent)
		w11aI(facts, "number", number)
		return w11aP(o,
			fmt.Sprintf("Quanto é %d%% de %d? (digite um número)", percent, number),
			strconv.Itoa(answer),
			fmt.Sprintf("Escreva %d%% como %d/100 e multiplique: %d x %d/100 = %d.", percent, percent, number, percent, answer),
			facts)
	})
}

// ---------------------------------------------------------------------------
// 6. Depreciation after one or two years
// ---------------------------------------------------------------------------

type w11aDepreciationGen struct{}

func (g *w11aDepreciationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		value, rate := 0, 0
		if o == 3 {
			value = 10000 * (1 + rand.Intn(20))
			rate = 10 * (1 + rand.Intn(8))
		} else {
			value = 100 * (1 + rand.Intn(60))
			rate = 5 * (1 + rand.Intn(18))
		}
		facts := map[string]string{}
		w11aI(facts, "value", value)
		w11aI(facts, "rate", rate)
		switch o {
		case 1:
			answer := value * (100 - rate) / 100
			return w11aP(o,
				fmt.Sprintf("Uma máquina que vale $%d perde %d%% do seu valor em um ano. Quanto ela vale no fim do ano? (digite um número)", value, rate),
				strconv.Itoa(answer),
				fmt.Sprintf("A perda é $%d, então a máquina vale $%d - $%d = $%d.", value*rate/100, value, value*rate/100, answer),
				facts)
		case 2:
			answer := value * rate / 100
			return w11aP(o,
				fmt.Sprintf("Uma máquina que vale $%d perde %d%% do seu valor em um ano. Quantos dólares de valor ela perde? (digite um número)", value, rate),
				strconv.Itoa(answer),
				fmt.Sprintf("Multiplique o valor pela taxa: $%d x %d/100 = $%d.", value, rate, answer),
				facts)
		default:
			first := value * (100 - rate) / 100
			answer := first * (100 - rate) / 100
			return w11aP(o,
				fmt.Sprintf("Uma máquina que vale $%d perde %d%% do seu valor a cada ano durante dois anos. Quanto ela vale após dois anos? (digite um número)", value, rate),
				strconv.Itoa(answer),
				fmt.Sprintf("Após um ano ela vale $%d, e após o segundo ano ela vale $%d.", first, answer),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 7. Percent concentration and dilution
// ---------------------------------------------------------------------------

type w11aConcentrationGen struct{}

func (g *w11aConcentrationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		facts := map[string]string{}
		if o == 3 {
			percent := []int{5, 10, 20, 25, 50}[rand.Intn(5)]
			final := 200 * (1 + rand.Intn(50))
			solute := final * percent / 100
			added := 5 * (1 + rand.Intn(38))
			solution := final - added
			w11aI(facts, "solute", solute)
			w11aI(facts, "solution", solution)
			w11aI(facts, "percent", percent)
			return w11aP(o,
				fmt.Sprintf("Uma solução contém %d mL de soluto dissolvido em %d mL de solução. Quantos mL de água devem ser adicionados para obter uma solução de %d%%? (digite um número)", solute, solution, percent),
				strconv.Itoa(added),
				fmt.Sprintf("Uma solução de %d%% com %d mL de soluto tem volume total de %d mL. Ela já tem %d mL, então adicione %d mL de água.", percent, solute, final, solution, added),
				facts)
		}
		solution := 100 * (1 + rand.Intn(50))
		percent := 2 + rand.Intn(89)
		solute := solution * percent / 100
		w11aI(facts, "solute", solute)
		w11aI(facts, "solution", solution)
		w11aI(facts, "percent", percent)
		if o == 1 {
			return w11aP(o,
				fmt.Sprintf("Uma solução contém %d mL de soluto em %d mL de solução. Qual é a concentração percentual? (digite um número)", solute, solution),
				strconv.Itoa(percent),
				fmt.Sprintf("Divida o soluto pela solução e multiplique por 100: %d / %d x 100 = %d%%.", solute, solution, percent),
				facts)
		}
		return w11aP(o,
			fmt.Sprintf("Uma solução tem concentração de %d%%. O volume total da solução é %d mL. Quantos mL de soluto há nela? (digite um número)", percent, solution),
			strconv.Itoa(solute),
			fmt.Sprintf("Multiplique o volume pela taxa: %d x %d/100 = %d mL.", solution, percent, solute),
			facts)
	})
}

// ---------------------------------------------------------------------------
// 8. Tip and split
// ---------------------------------------------------------------------------

type w11aTipSplitGen struct{}

func (g *w11aTipSplitGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		people := 2 + rand.Intn(9)
		percent := []int{10, 15, 20, 25}[rand.Intn(4)]
		multiplier := 1 + rand.Intn(10)
		bill := 20 * people * multiplier
		tip := bill * percent / 100
		facts := map[string]string{}
		w11aI(facts, "bill", bill)
		w11aI(facts, "tip_percent", percent)
		w11aI(facts, "people", people)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("A conta de um restaurante é $%d. Uma gorjeta de %d%% é adicionada. Qual é a gorjeta em dólares? (digite um número)", bill, percent),
				strconv.Itoa(tip),
				fmt.Sprintf("Multiplique a conta pela taxa de gorjeta: $%d x %d/100 = $%d.", bill, percent, tip),
				facts)
		case 2:
			share := (bill + tip) / people
			return w11aP(o,
				fmt.Sprintf("A conta de um restaurante é $%d. Uma gorjeta de %d%% é adicionada e o total é dividido igualmente entre %d pessoas. Quanto cada pessoa paga em dólares? (digite um número)", bill, percent, people),
				strconv.Itoa(share),
				fmt.Sprintf("A gorjeta é $%d e o total é $%d. Dividido entre %d pessoas dá $%d para cada uma.", tip, bill+tip, people, share),
				facts)
		default:
			share := tip / people
			return w11aP(o,
				fmt.Sprintf("A conta de um restaurante é $%d. Uma gorjeta de %d%% é adicionada e apenas a gorjeta é dividida igualmente entre %d pessoas. Quanto de gorjeta cada pessoa paga em dólares? (digite um número)", bill, percent, people),
				strconv.Itoa(share),
				fmt.Sprintf("A gorjeta é $%d. Dividida entre %d pessoas dá $%d para cada uma.", tip, people, share),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 9. Similar figures
// ---------------------------------------------------------------------------

type w11aSimilarFiguresGen struct{}

func (g *w11aSimilarFiguresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		facts := map[string]string{}
		var a, b, c, answer int
		switch o {
		case 1:
			a = 2 + rand.Intn(8)
			scale := 2 + rand.Intn(4)
			b = a * scale
			c = a + 1 + rand.Intn(10)
			answer = b * c / a
			w11aI(facts, "a", a)
			w11aI(facts, "b", b)
			w11aI(facts, "c", c)
			return w11aP(o,
				fmt.Sprintf("Duas figuras semelhantes têm lados correspondentes de %d e %d. Um terceiro lado da figura menor é %d. Qual é o lado correspondente da figura maior? (digite um número)", a, b, c),
				strconv.Itoa(answer),
				fmt.Sprintf("O fator de escala é %d / %d = %d, então o lado correspondente é %d x %d = %d.", b, a, scale, c, scale, answer),
				facts)
		case 2:
			a = 1
			scale := 2 + rand.Intn(5)
			b = scale
			c = 2 + rand.Intn(12)
			answer = b * c / a
			w11aI(facts, "a", a)
			w11aI(facts, "b", b)
			w11aI(facts, "c", c)
			return w11aP(o,
				fmt.Sprintf("O fator de escala de uma figura pequena para uma figura maior semelhante é %d:%d. Um lado da figura pequena é %d. Qual é o lado correspondente da figura maior? (digite um número)", a, b, c),
				strconv.Itoa(answer),
				fmt.Sprintf("Multiplique o lado pelo fator de escala: %d x %d = %d.", c, b, answer),
				facts)
		default:
			a = 1
			scale := 2 + rand.Intn(5)
			b = scale
			c = 5 + rand.Intn(20)
			answer = b * c / a
			w11aI(facts, "a", a)
			w11aI(facts, "b", b)
			w11aI(facts, "c", c)
			return w11aP(o,
				fmt.Sprintf("Duas figuras semelhantes têm lados correspondentes na razão %d:%d. A figura menor tem perímetro %d. Qual é o perímetro da figura maior? (digite um número)", a, b, c),
				strconv.Itoa(answer),
				fmt.Sprintf("Os perímetros escalam como os lados, então multiplique por %d: %d x %d = %d.", b, c, b, answer),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 10. Recipe scaling
// ---------------------------------------------------------------------------

type w11aRecipeGen struct{}

func (g *w11aRecipeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		servings := 5 + rand.Intn(16)
		unit := 2 + rand.Intn(5)
		cups := servings * unit
		facts := map[string]string{}
		w11aI(facts, "servings", servings)
		w11aI(facts, "cups", cups)
		switch o {
		case 1:
			other := servings + 1 + rand.Intn(6)
			answer := cups * other / servings
			w11aI(facts, "other_servings", other)
			w11aI(facts, "given_cups", answer)
			return w11aP(o,
				fmt.Sprintf("Uma receita para %d porções usa %d xícaras de farinha. Quantas xícaras são necessárias para fazer uma porção maior de %d porções? (digite um número)", servings, cups, other),
				strconv.Itoa(answer),
				fmt.Sprintf("Cada porção precisa de %d / %d = %d xícaras, então %d porções precisam de %d x %d = %d xícaras.", cups, servings, unit, other, other, unit, answer),
				facts)
		case 2:
			other := 1 + rand.Intn(servings-1)
			answer := cups * other / servings
			w11aI(facts, "other_servings", other)
			w11aI(facts, "given_cups", answer)
			return w11aP(o,
				fmt.Sprintf("Uma receita para %d porções usa %d xícaras de farinha. Quantas xícaras são necessárias para fazer uma porção menor de %d porções? (digite um número)", servings, cups, other),
				strconv.Itoa(answer),
				fmt.Sprintf("Cada porção precisa de %d / %d = %d xícaras, então %d porções precisam de %d x %d = %d xícaras.", cups, servings, unit, other, other, unit, answer),
				facts)
		default:
			other := 1 + rand.Intn(30)
			given := cups * other / servings
			w11aI(facts, "other_servings", other)
			w11aI(facts, "given_cups", given)
			return w11aP(o,
				fmt.Sprintf("Uma receita para %d porções usa %d xícaras de farinha. Quantas porções você pode fazer com %d xícaras? (digite um número)", servings, cups, given),
				strconv.Itoa(other),
				fmt.Sprintf("Cada porção precisa de %d xícaras, e %d / %d = %d porções.", unit, given, unit, other),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 11. Mixture in a given ratio
// ---------------------------------------------------------------------------

type w11aMixtureGen struct{}

func (g *w11aMixtureGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		a := 1 + rand.Intn(10)
		b := 1 + rand.Intn(10)
		for a == b {
			b = 1 + rand.Intn(10)
		}
		unit := 2 + rand.Intn(12)
		partA := a * unit
		partB := b * unit
		total := partA + partB
		facts := map[string]string{}
		w11aI(facts, "part_a", partA)
		w11aI(facts, "part_b", partB)
		w11aI(facts, "total", total)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("A tinta é misturada na razão %d:%d para fazer %d litros. Quantos litros há na primeira parte? (digite um número)", a, b, total),
				strconv.Itoa(partA),
				fmt.Sprintf("Há %d + %d = %d partes, então uma parte é %d / %d = %d litros. A primeira parte é %d x %d = %d litros.", a, b, a+b, total, a+b, unit, a, unit, partA),
				facts)
		case 2:
			return w11aP(o,
				fmt.Sprintf("A tinta é misturada na razão %d:%d. A primeira parte é %d litros. Quantos litros há na segunda parte? (digite um número)", a, b, partA),
				strconv.Itoa(partB),
				fmt.Sprintf("Uma parte é %d / %d = %d litros, então a segunda parte é %d x %d = %d litros.", partA, a, unit, b, unit, partB),
				facts)
		default:
			return w11aP(o,
				fmt.Sprintf("A tinta é misturada na razão %d:%d. A primeira parte é %d litros. Qual é o número total de litros? (digite um número)", a, b, partA),
				strconv.Itoa(total),
				fmt.Sprintf("Uma parte é %d / %d = %d litros. O total é %d + %d = %d partes, ou %d x %d = %d litros.", partA, a, unit, a, b, a+b, a+b, unit, total),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 12. Distance, rate and time
// ---------------------------------------------------------------------------

type w11aSpeedGen struct{}

func (g *w11aSpeedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		rate := 2 + rand.Intn(29)
		time := 2 + rand.Intn(19)
		for rate == time {
			time++
		}
		distance := rate * time
		facts := map[string]string{}
		w11aI(facts, "rate", rate)
		w11aI(facts, "time", time)
		w11aI(facts, "distance", distance)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("Um carro viaja a %d milhas por hora durante %d horas. Qual é a distância percorrida em milhas? (digite um número)", rate, time),
				strconv.Itoa(distance),
				fmt.Sprintf("Multiplique a taxa pelo tempo: %d x %d = %d milhas.", rate, time, distance),
				facts)
		case 2:
			return w11aP(o,
				fmt.Sprintf("Um carro viaja %d milhas a uma velocidade constante de %d milhas por hora. Quantas horas a viagem leva? (digite um número)", distance, rate),
				strconv.Itoa(time),
				fmt.Sprintf("Divida a distância pela taxa: %d / %d = %d horas.", distance, rate, time),
				facts)
		default:
			return w11aP(o,
				fmt.Sprintf("Um carro viaja %d milhas em %d horas. Qual é a sua velocidade em milhas por hora? (digite um número)", distance, time),
				strconv.Itoa(rate),
				fmt.Sprintf("Divida a distância pelo tempo: %d / %d = %d milhas por hora.", distance, time, rate),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 13. Density, mass and volume
// ---------------------------------------------------------------------------

type w11aDensityGen struct{}

func (g *w11aDensityGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		density := 2 + rand.Intn(19)
		volume := 2 + rand.Intn(29)
		for density == volume {
			volume++
		}
		mass := density * volume
		facts := map[string]string{}
		w11aI(facts, "density", density)
		w11aI(facts, "volume", volume)
		w11aI(facts, "mass", mass)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("Um bloco de metal tem densidade de %d gramas por centímetro cúbico e volume de %d centímetros cúbicos. Qual é a sua massa em gramas? (digite um número)", density, volume),
				strconv.Itoa(mass),
				fmt.Sprintf("Multiplique a densidade pelo volume: %d x %d = %d gramas.", density, volume, mass),
				facts)
		case 2:
			return w11aP(o,
				fmt.Sprintf("Um bloco de metal tem massa de %d gramas e densidade de %d gramas por centímetro cúbico. Qual é o seu volume em centímetros cúbicos? (digite um número)", mass, density),
				strconv.Itoa(volume),
				fmt.Sprintf("Divida a massa pela densidade: %d / %d = %d centímetros cúbicos.", mass, density, volume),
				facts)
		default:
			return w11aP(o,
				fmt.Sprintf("Um bloco de metal tem massa de %d gramas e volume de %d centímetros cúbicos. Qual é a sua densidade em gramas por centímetro cúbico? (digite um número)", mass, volume),
				strconv.Itoa(density),
				fmt.Sprintf("Divida a massa pelo volume: %d / %d = %d gramas por centímetro cúbico.", mass, volume, density),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 14. Substituting a negative value
// ---------------------------------------------------------------------------

type w11aSubstituteNegativeGen struct{}

func (g *w11aSubstituteNegativeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		k := 1 + rand.Intn(20)
		x := -k
		var a, b int
		switch o {
		case 1:
			a = 2 + rand.Intn(12)
			b = 1 + rand.Intn(15)
		case 2:
			a = 2 + rand.Intn(12)
			b = -(1 + rand.Intn(15))
		default:
			a = -(2 + rand.Intn(12))
			b = 1 + rand.Intn(15)
		}
		answer := a*x + b
		facts := map[string]string{}
		w11aI(facts, "a", a)
		w11aI(facts, "b", b)
		facts["x"] = strconv.Itoa(x)
		return w11aP(o,
			fmt.Sprintf("Calcule o valor de %s quando x = %d. (digite um número)", w11aLinearExpr(a, b), x),
			strconv.Itoa(answer),
			fmt.Sprintf("Substitua x = %d: %d(%d) + %d = %d.", x, a, x, b, answer),
			facts)
	})
}

// ---------------------------------------------------------------------------
// 15. Greatest common factor
// ---------------------------------------------------------------------------

type w11aFactorCommonGen struct{}

func (g *w11aFactorCommonGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		gcf := w11aFactorGCFs.Next()
		x := 2 + rand.Intn(6)
		y := 2 + rand.Intn(6)
		for y == x || w11aGCD(x, y) != 1 {
			y = 2 + rand.Intn(6)
		}
		a := gcf * x
		b := gcf * y
		facts := map[string]string{}
		w11aI(facts, "a", a)
		w11aI(facts, "b", b)
		w11aI(facts, "gcf", gcf)
		switch o {
		case 1:
			return w11aP(o,
				fmt.Sprintf("Qual é o máximo divisor comum de %d e %d? (digite um número)", a, b),
				strconv.Itoa(gcf),
				fmt.Sprintf("Os dois números são múltiplos de %d, e nenhum fator maior é comum. O máximo divisor comum é %d.", gcf, gcf),
				facts)
		case 2:
			return w11aP(o,
				fmt.Sprintf("Os termos %dx e %dx têm um fator numérico comum. Qual é o máximo divisor comum numérico? (digite um número)", a, b),
				strconv.Itoa(gcf),
				fmt.Sprintf("Coloque o coeficiente comum em evidência: %dx + %dx = %d(%dx + %dx). O máximo divisor comum numérico é %d.", a, b, gcf, x, y, gcf),
				facts)
		default:
			third := a + b
			return w11aP(o,
				fmt.Sprintf("Qual é o máximo divisor comum dos três termos %d, %d e %d? (digite um número)", a, b, third),
				strconv.Itoa(gcf),
				fmt.Sprintf("Os dois primeiros termos têm máximo divisor comum %d, e %d também é múltiplo de %d, então a resposta é %d.", gcf, third, gcf, gcf),
				facts)
		}
	})
}

// ---------------------------------------------------------------------------
// 16. Independent and dependent variables
// ---------------------------------------------------------------------------

type w11aIndependentDependentGen struct{}

func (g *w11aIndependentDependentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := w11aOrd(ctx)
	return w11aAvoidAnswer(func() generator.Problem {
		rate := 2 + rand.Intn(12)
		start := 1 + rand.Intn(12)
		facts := map[string]string{}
		w11aI(facts, "rate", rate)
		w11aI(facts, "start", start)
		switch o {
		case 1:
			input := 2 + rand.Intn(30)
			output := rate*input + start
			w11aI(facts, "input", input)
			w11aI(facts, "output", output)
			return w11aP(o,
				fmt.Sprintf("Uma regra multiplica a entrada por %d e depois soma %d. Qual é a saída para uma entrada de %d? (digite um número)", rate, start, input),
				strconv.Itoa(output),
				fmt.Sprintf("Multiplique %d por %d e some %d: %d + %d = %d.", rate, input, start, rate*input, start, output),
				facts)
		case 2:
			input := 2 + rand.Intn(30)
			output := rate*input + start
			w11aI(facts, "input", input)
			w11aI(facts, "output", output)
			return w11aP(o,
				fmt.Sprintf("Uma regra multiplica a entrada por %d e depois soma %d. Qual entrada dá uma saída de %d? (digite um número)", rate, start, output),
				strconv.Itoa(input),
				fmt.Sprintf("Subtraia %d da saída e divida por %d: (%d - %d) / %d = %d.", start, rate, output, start, rate, input),
				facts)
		default:
			first := 1 + rand.Intn(10)
			input := first + 3
			output := rate*input + start
			w11aI(facts, "input", input)
			w11aI(facts, "output", output)
			return w11aP(o,
				fmt.Sprintf("Uma regra multiplica a entrada por %d e depois soma %d. Uma tabela mostra a entrada %d com saída %d, a entrada %d com saída %d e a entrada %d com saída %d. Qual é a saída para a entrada %d? (digite um número)", rate, start, first, rate*first+start, first+1, rate*(first+1)+start, first+2, rate*(first+2)+start, input),
				strconv.Itoa(output),
				fmt.Sprintf("O padrão soma %d a cada aumento de 1 na entrada, então a saída para %d é %d x %d + %d = %d.", rate, input, rate, input, start, output),
				facts)
		}
	})
}
