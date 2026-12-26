package grader

import (
	"fmt"
	"math"
	"strings"
)

// Diagnose names the mistake, when the submitted answer makes it determinable
// from the expected one. It is a description of what happened, never a hint
// about what to do: it is only ever produced after an answer has been graded,
// and it never influences Correct.
//
// Returning "" is the normal case and means "nothing here we can state with
// certainty". Anything guessed from a fuzzy distance would be worse than
// silence, a learner told the wrong reason for a mistake learns the wrong
// lesson, which is the opposite of what an explanation is for.
func Diagnose(gradingType GradingType, expected, answer string) string {
	if strings.TrimSpace(answer) == "" {
		return ""
	}
	switch gradingType {
	case GradingNumeric:
		return diagnoseNumeric(expected, answer)
	case GradingComparison:
		return diagnoseComparison(expected, answer)
	case GradingTuple, GradingOrdering:
		return diagnoseSequence(expected, answer)
	default:
		return ""
	}
}

// diagnoseNumeric reports the mistakes that are visible in the numbers alone:
// a sign dropped, a count off by one, or an answer that is the right number
// rounded to fewer decimal places.
func diagnoseNumeric(expected, answer string) string {
	e, eIsFloat, eOK := parseNumeric(normalise(expected))
	a, aIsFloat, aOK := parseNumeric(normalise(answer))
	if !eOK || !aOK {
		return ""
	}
	if e == a {
		// Equal to within tolerance, the numeric grader already called this
		// correct. Nothing to diagnose.
		return ""
	}
	switch {
	case e == -a:
		return fmt.Sprintf("Você acertou o valor, mas com o sinal invertido; você respondeu %s.", strings.TrimSpace(answer))
	case math.Abs(e-a) == 1:
		return "Você errou por exatamente uma unidade; verifique a contagem ou os limites."
	}
	// Fewer decimal places than the expected value usually means the answer was
	// rounded rather than found.
	if eIsFloat && aIsFloat {
		if decimalsOf(strings.TrimSpace(answer)) < decimalsOf(strings.TrimSpace(expected)) {
			return fmt.Sprintf("Essa resposta está arredondada com menos casas decimais do que o necessário; %s mantém a precisão.", strings.TrimSpace(expected))
		}
	}
	return ""
}

// diagnoseComparison names the direction. The three symbols are each other's
// mirror, so a reversed comparison is a distinct and common error.
func diagnoseComparison(expected, answer string) string {
	e := strings.TrimSpace(expected)
	a := strings.TrimSpace(answer)
	flipped := map[string]string{">": "<", "<": ">", "=": "="}
	if want, ok := flipped[e]; ok && a == want {
		return fmt.Sprintf("A comparação está no sentido contrário: deveria ser %s, e não %s.", e, a)
	}
	return ""
}

// diagnoseSequence names the position, when exactly one of several values is
// wrong. Knowing which one is off is the difference between a fixable mistake
// and a shrug.
func diagnoseSequence(expected, answer string) string {
	e := splitValues(expected)
	a := splitValues(answer)
	if len(e) == 0 || len(e) != len(a) {
		return ""
	}
	var wrong []int
	for i := range e {
		if normalise(e[i]) != normalise(a[i]) {
			wrong = append(wrong, i)
		}
	}
	if len(wrong) == 0 {
		return ""
	}
	if isPermutation(e, a) {
		return "Os valores estão corretos, mas precisam ser inseridos na ordem solicitada."
	}
	if len(wrong) != 1 {
		return ""
	}
	return fmt.Sprintf("Apenas o %s valor está errado; os demais conferem.", ordinal(wrong[0]+1))
}

func isPermutation(e, a []string) bool {
	if len(e) != len(a) || len(e) < 2 {
		return false
	}
	counts := make(map[string]int, len(e))
	for _, v := range e {
		counts[normalise(v)]++
	}
	for _, v := range a {
		nv := normalise(v)
		counts[nv]--
		if counts[nv] < 0 {
			return false
		}
	}
	return true
}

func splitValues(s string) []string {
	s = strings.Trim(strings.TrimSpace(s), "()[]")
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func ordinal(n int) string {
	return fmt.Sprintf("%dº", n)
}

func decimalsOf(s string) int {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, ".") {
		return 0
	}
	return len(s) - strings.Index(s, ".") - 1
}
