package grader

import "testing"

// A diagnosis is only worth showing when it is certainly true. Silence is the
// right answer to "what went wrong?" far more often than any guess, a learner
// told the wrong reason for a mistake learns the wrong lesson, which is the
// opposite of what an explanation is for.
func TestDiagnose_Numeric(t *testing.T) {
	cases := map[string]struct {
		gradingType GradingType
		expected    string
		answer      string
		want        string
		why         string
	}{
		"sign flipped": {
			GradingNumeric, "-7", "7",
			"Você acertou o valor, mas com o sinal invertido; você respondeu 7.",
			"the magnitude is right and only the sign is wrong",
		},
		"off by one": {
			GradingNumeric, "12", "13",
			"Você errou por exatamente uma unidade; verifique a contagem ou os limites.",
			"an adjacent integer is a distinct, common error",
		},
		"rounded too early": {
			GradingNumeric, "3.14", "3.1",
			"Essa resposta está arredondada com menos casas decimais do que o necessário; 3.14 mantém a precisão.",
			"the answer is the right value with precision lost",
		},
		"unrelated numbers": {
			GradingNumeric, "42", "17", "",
			"nothing distinguishes these, so say nothing",
		},
		"equal within tolerance": {
			GradingNumeric, "0.5", "1/2", "",
			"the numeric grader calls this correct; there is no mistake to name",
		},
		"blank answer": {
			GradingNumeric, "42", "", "",
			"an empty submission has no mistake to characterise",
		},
		"unparseable answer": {
			GradingNumeric, "42", "banana", "",
			"not a number, so no numeric relationship applies",
		},
		"choice type is not diagnosed numerically": {
			GradingMultipleChoice, "3", "3", "",
			"a multiple-choice type says nothing about the shape of an answer",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Diagnose(tc.gradingType, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q, %s", got, tc.want, tc.why)
			}
		})
	}
}

func TestDiagnose_ComparisonReversed(t *testing.T) {
	cases := map[string]struct {
		expected, answer, want string
	}{
		"reversed":       {">", "<", "A comparação está no sentido contrário: deveria ser >, e não <."},
		"other way":      {"<", ">", "A comparação está no sentido contrário: deveria ser <, e não >."},
		"not equal":      {"=", "<", ""},
		"correct":        {">", ">", ""},
		"nonsense input": {">", "banana", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Diagnose(GradingComparison, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDiagnose_NamesTheOneWrongValue(t *testing.T) {
	// Knowing which one is off is the difference between a fixable mistake and
	// a shrug, but only when exactly one is wrong. Two wrong values mean the
	// method, not a slip, and saying "both" names nothing.
	cases := []struct {
		name        string
		gradingType GradingType
		expected    string
		answer      string
		want        string
	}{
		{"second value wrong", GradingTuple, "(2, 7)", "(2, 8)", "Apenas o 2º valor está errado; os demais conferem."},
		{"third value wrong", GradingTuple, "(2, 7, 9)", "(2, 7, 4)", "Apenas o 3º valor está errado; os demais conferem."},
		{
			"eleventh value uses the right suffix", GradingOrdering,
			"1,2,3,4,5,6,7,8,9,10,11", "1,2,3,4,5,6,7,8,9,10,99",
			"Apenas o 11º valor está errado; os demais conferem.",
		},
		{"two values wrong says nothing", GradingTuple, "(2, 7, 9)", "(3, 8, 9)", ""},
		{"length mismatch says nothing", GradingTuple, "(2, 7)", "(2, 7, 9)", ""},
		{"bare commas are accepted", GradingTuple, "2,7", "2,8", "Apenas o 2º valor está errado; os demais conferem."},
		{"reversed tuple elements diagnosed", GradingTuple, "(2, 7)", "(7, 2)", "Os valores estão corretos, mas precisam ser inseridos na ordem solicitada."},
		{"permuted tuple elements diagnosed", GradingTuple, "(1, 2, 3)", "(3, 1, 2)", "Os valores estão corretos, mas precisam ser inseridos na ordem solicitada."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Diagnose(tc.gradingType, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOrdinal(t *testing.T) {
	for n, want := range map[int]string{1: "1º", 2: "2º", 3: "3º", 4: "4º", 11: "11º", 12: "12º", 13: "13º", 21: "21º", 22: "22º", 23: "23º", 101: "101º"} {
		if got := ordinal(n); got != want {
			t.Errorf("ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}
