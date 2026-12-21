// Unit tests for Brazilian Portuguese display formatting helpers
package server

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
)

func TestFormatPTBRText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain decimal", "0.25 + 0.50 = 0.75", "0,25 + 0,50 = 0,75"},
		{"plain comparison prose", "Compare: 0.25 __ 0.50 (enter >, <, or =)", "Compare: 0,25 __ 0,50 (enter >, <, or =)"},
		{"plain thousands", "There are 1,000 students and 12,345.50 points.", "There are 1.000 students and 12.345,50 points."},
		{"sentence trailing period", "The answer is 3.5.", "The answer is 3,5."},
		{"inline math decimal", "Solve $x = 3.14$.", "Solve $x = 3{,}14$."},
		{"display math fraction", `$$\frac{1.5}{2.5}$$`, `$$\frac{1{,}5}{2{,}5}$$`},
		{"paren math tuple", `Find \(P = (1.5, 2.5)\)`, `Find \(P = (1{,}5; 2{,}5)\)`},
		{"math thousands and decimal", `$1,250.5 + 0.5$`, `$1.250{,}5 + 0{,}5$`},
		{"math list", `$1, 2, 3$`, `$1; 2; 3$`},
		{"math thin space preserved", `$2.5\,\text{m} + 1.5\,\text{m}$`, `$2{,}5\,\text{m} + 1{,}5\,\text{m}$`},
// Test prose inside \text{...} separately from math-mode values outside \text{...}
		{"math text prose preserved", `$\text{for 1.5, see 2.5}$`, `$\text{for 1,5, see 2,5}$`},
		{"math outside text formatted", `$\text{if } x = 1.5, \text{ then } 2.5$`, `$\text{if } x = 1{,}5; \text{ then } 2{,}5$`},		
		{"escaped dollar stays literal", `Price is \$5.00 and \$2.50.`, `Price is \$5,00 and \$2,50.`},
		{"url untouched", "See https://example.com/1.5 for details (0.5).", "See https://example.com/1.5 for details (0,5)."},
		{"dotted chain untouched", "Version 1.2.3 and v2.4 cost 9.99.", "Version 1.2.3 and v2.4 cost 9,99."},
		{"fraction slash decimal", "1/2.5 + 3.5/2", "1/2,5 + 3,5/2"},
		{"unclosed dollar safe", "Cost $3.50 total", "Cost $3,50 total"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatPTBRText(tc.in); got != tc.want {
				t.Errorf("formatPTBRText(%q)\n got: %q\nwant: %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFormatPTBRAnswer(t *testing.T) {
	cases := []struct {
		name        string
		in          string
		gradingType string
		want        string
	}{
		{"numeric decimal", "3.14", "numeric", "3,14"},
		{"numeric thousands", "1,250.50", "numeric", "1.250,50"},
		{"tuple with decimals", "(1.5, 2.5)", "tuple", "(1,5; 2,5)"},
		{"tuple compact three digits", "(1,100)", "tuple", "(1;100)"},
		{"ordering list", "3, 1.5, 2", "ordering", "3; 1,5; 2"},
		{"expression", "0.5x + 1.5", "expression", "0,5x + 1,5"},
		{"complex", "1.5 + 2.5i", "complex", "1,5 + 2,5i"},
		{"unknown type comma space", "1.5, 2.5", "", "1,5; 2,5"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatPTBRAnswer(tc.in, tc.gradingType); got != tc.want {
				t.Errorf("formatPTBRAnswer(%q, %q)\n got: %q\nwant: %q", tc.in, tc.gradingType, got, tc.want)
			}
		})
	}
}

func TestFormatPTBRDoesNotMutateOriginal(t *testing.T) {
	q := &engine.Question{Question: "0.5 + 0.5 = ?"}
	gotQ := formatPTBRQuestion(q)
	if q.Question != "0.5 + 0.5 = ?" || gotQ.Question != "0,5 + 0,5 = ?" {
		t.Errorf("unexpected Question copy result: orig=%q copy=%q", q.Question, gotQ.Question)
	}

	r := &engine.AnswerResult{
		Feedback:       "Try 1.5.",
		Explanation:    "$0.5 + 1.0 = 1.5$",
		ExpectedAnswer: "1.5",
	}
	gotR := formatPTBRAnswerResult(r, "numeric")
	if r.ExpectedAnswer != "1.5" || gotR.ExpectedAnswer != "1,5" || gotR.Explanation != "$0{,}5 + 1{,}0 = 1{,}5$" {
		t.Errorf("unexpected AnswerResult copy result: orig=%+v copy=%+v", r, gotR)
	}
}