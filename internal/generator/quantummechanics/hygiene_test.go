package quantummechanics

import (
	"regexp"
	"strings"
	"testing"

	"github.com/chuma-beep/latexnorm"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/latex"
)

func TestLatexAndProseHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")

	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	emoji := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
					}
					if emoji.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, field.name, field.text)
					}
					for _, line := range strings.Split(field.text, "\n") {
						if loc := oxford.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, line)
						}
					}
					out := latex.Canonicalize(field.text, latex.Generators)
					if hit := overescaped.FindString(out); hit != "" {
						t.Fatalf("%s kp%d %s: overescaped number %q in %q", id, kp, field.name, hit, out)
					}
					for _, m := range escapedPair.FindAllStringSubmatch(out, -1) {
						if !priceShaped.MatchString(m[1]) || numberTimesV.MatchString(m[1]) {
							t.Fatalf("%s kp%d %s: escaped math pair %q in %q", id, kp, field.name, m[0], out)
						}
					}
					for _, r := range latexnorm.Scan(out) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						shapes := []*regexp.Regexp{proseBracedScript, proseCommand, proseEmphasis}
						if field.name == "question" {
							shapes = append(shapes, proseScript)
						}
						for _, re := range shapes {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw LaTeX %q in prose %q", id, kp, field.name, hit, r.Content)
							}
						}
					}
				}
			}
		}
	}
}
