package fractions

// Wave 9 remaining fractions: ordering mixed numbers and a percentage of a
// fraction. Both publish the operands used by the integer answer.

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

var w9rPureNumber = regexp.MustCompile(`\\\((-?\d+)\\\)`)
var w9rUnitCoefficient = regexp.MustCompile(`(^|[^0-9])1 ?([xyzuvtr])([^A-Za-z]|$)`)
var w9rUnitParen = regexp.MustCompile(`(^|[^0-9])1\(`)
var w9rSpaces = regexp.MustCompile(`[ \t]+`)

// w9rClean removes rendering defects that a learner should not have to read.
func w9rClean(s string) string {
	s = w9rPureNumber.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "+-", "-")
	s = strings.ReplaceAll(s, "--", "+")
	s = w9rSpaces.ReplaceAllString(s, " ")
	s = w9rUnitCoefficient.ReplaceAllString(s, "${1}${2}${3}")
	s = w9rUnitParen.ReplaceAllString(s, "${1}(")
	return s
}

func registerWave9Remaining(reg *generator.Registry) {
	reg.Register("frac.compare.mixed_order", &w9rMixedOrderGen{})
	reg.Register("frac.percent.of_fraction", &w9rPercentOfFractionGen{})
}

type w9rMixedOrderGen struct{}

func (g *w9rMixedOrderGen) Generate(ctx generator.GeneratorContext) (prob generator.Problem) {
	defer func() {
		prob.Question = w9rClean(prob.Question)
		prob.Explanation = w9rClean(prob.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	var w1, w2, b, d, a, c, left, right int
	for {
		w1 = w9rFR(1, 6)
		w2 = w9rFR(1, 6)
		b = w9rFR(2, 7)
		d = w9rFR(2, 7)
		a = w9rFR(1, b-1)
		c = w9rFR(1, d-1)
		// Compare w1+a/b and w2+c/d by cross multiplication over b*d.
		left = (w1*b + a) * d
		right = (w2*d + c) * b
		if left != right {
			break
		}
	}
	f := map[string]string{}
	w9rFI(f, "w1", w1)
	w9rFI(f, "a", a)
	w9rFI(f, "b", b)
	w9rFI(f, "w2", w2)
	w9rFI(f, "c", c)
	w9rFI(f, "d", d)
	firstLarger := left > right
	switch kp {
	case 1:
		code := 2
		if firstLarger {
			code = 1
		}
		relation := "a segunda é maior"
		if firstLarger {
			relation = "a primeira é maior"
		}
		return w9rFP(kp, fmt.Sprintf("Qual número misto é maior: \\(%d\\frac{%d}{%d}\\) ou \\(%d\\frac{%d}{%d}\\)? Digite 1 para o primeiro e 2 para o segundo.", w1, a, b, w2, c, d), strconv.Itoa(code),
			fmt.Sprintf("A multiplicação cruzada resulta em \\(%d\\) contra \\(%d\\), logo %s.", left, right, relation), f)
	case 2:
		whole := w2
		if firstLarger {
			whole = w1
		}
		return w9rFP(kp, fmt.Sprintf("Entre \\(%d\\frac{%d}{%d}\\) e \\(%d\\frac{%d}{%d}\\), qual é a parte inteira do maior número misto? (digite um número)", w1, a, b, w2, c, d), strconv.Itoa(whole),
			fmt.Sprintf("O maior número misto tem parte inteira %d.", whole), f)
	default:
		code := 0
		if a*d > c*b {
			code = 1
		}
		return w9rFP(kp, fmt.Sprintf("Compare as partes fracionárias \\(%d/%d\\) e \\(%d/%d\\). A primeira parte fracionária é maior? Digite 1 para sim e 0 para não.", a, b, c, d), strconv.Itoa(code),
			fmt.Sprintf("A multiplicação cruzada resulta em \\(%d\\) contra \\(%d\\).", a*d, c*b), f)
	}
}

type w9rPercentOfFractionGen struct{}

func (g *w9rPercentOfFractionGen) Generate(ctx generator.GeneratorContext) (prob generator.Problem) {
	defer func() {
		prob.Question = w9rClean(prob.Question)
		prob.Explanation = w9rClean(prob.Explanation)
	}()
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := w9rFR(1, 12)
	a := w9rFR(1, 8)
	b := w9rFR(2, 9)
	f := map[string]string{}
	w9rFI(f, "p", p)
	w9rFI(f, "a", a)
	w9rFI(f, "b", b)
	num := p * a
	den := 100 * b
	switch kp {
	case 1:
		return w9rFP(kp, fmt.Sprintf("Quanto é \\(%d\\%%\\) de \\(%d/%d\\)? Dê o numerador antes de simplificar sobre \\(100\\cdot%d\\). (digite um número)", p, a, b, b), strconv.Itoa(num),
			fmt.Sprintf("O produto sem simplificar é \\(%d\\cdot%d/(100\\cdot%d)=%d/%d\\).", p, a, b, num, den), f)
	case 2:
		return w9rFP(kp, fmt.Sprintf("Qual é o denominador antes da simplificação de \\(%d\\%%\\) de \\(%d/%d\\)? (digite um número)", p, a, b), strconv.Itoa(den),
			fmt.Sprintf("O denominador é \\(100\\cdot%d=%d\\).", b, den), f)
	default:
		code := 0
		if 2*num > den {
			code = 1
		}
		return w9rFP(kp, fmt.Sprintf("\\(%d\\%%\\) de \\(%d/%d\\) é maior que um meio? Digite 1 para sim e 0 para não.", p, a, b), strconv.Itoa(code),
			fmt.Sprintf("Compare \\(2\\cdot%d=%d\\) com \\(%d\\).", num, 2*num, den), f)
	}
}

func w9rFR(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w9rFI(m map[string]string, k string, v int) { m[k] = strconv.Itoa(v) }

func w9rFP(o int, q, a, ex string, facts map[string]string) generator.Problem {
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}
