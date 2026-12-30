package gametheory

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/latexnorm"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/latex"
	"github.com/chuma-beep/mathua/internal/quality"
)

var waveIDs = []string{
	"games.nf.strategic_form",
	"games.nf.strict_dominance",
	"games.nf.weak_dominance",
	"games.nf.best_response",
	"games.nf.pure_nash",
	"games.nf.mixed_strategies",
	"games.nf.indifference_support",
	"games.nf.nash_existence",
	"games.nf.correlated_equilibrium",
	"games.nf.potential_congestion",
	"games.ef.game_trees",
	"games.ef.backward_induction",
	"games.ef.subgame_perfect",
	"games.ef.credible_threats",
	"games.ef.finitely_repeated",
	"games.ef.infinitely_repeated",
	"games.ef.grim_trigger",
	"games.ef.folk_theorem",
	"games.ef.rubinstein_bargaining",
	"games.ef.behavioral_kuhn",
	"games.inc.bayesian_games",
	"games.inc.bayes_nash",
	"games.inc.signaling_games",
	"games.inc.perfect_bayesian",
	"games.inc.separating_pooling",
	"games.inc.cheap_talk",
	"games.inc.screening_selection",
	"games.inc.moral_hazard",
	"games.inc.global_games",
	"games.inc.reputation_incomplete",
	"games.coop.tu_games",
	"games.coop.core_imputations",
	"games.coop.bondareva_shapley",
	"games.coop.shapley_value",
	"games.coop.banzhaf_index",
	"games.coop.nucleolus",
	"games.coop.convex_games",
	"games.coop.stable_matching",
	"games.coop.top_trading_cycles",
	"games.coop.coalition_formation",
	"games.mech.social_choice",
	"games.mech.arrow_impossibility",
	"games.mech.gibbard_satterthwaite",
	"games.mech.revelation_principle",
	"games.mech.vickrey_second_price",
	"games.mech.first_price_dutch",
	"games.mech.revenue_equivalence",
	"games.mech.myerson_optimal",
	"games.mech.vcg_mechanisms",
	"games.mech.budget_balance_ms",
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
}

func fInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad int fact %s=%q: %v", key, raw, err)
	}
	return v
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refFact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func refChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func refFalling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func refMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func refMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func refPivotal3(w1, w2, w3, quota, player int) int {
	ws := []int{w1, w2, w3}
	others := []int{}
	for i := 0; i < 3; i++ {
		if i != player {
			others = append(others, ws[i])
		}
	}
	count := 0
	for mask := 0; mask < 4; mask++ {
		sum := 0
		if mask&1 != 0 {
			sum += others[0]
		}
		if mask&2 != 0 {
			sum += others[1]
		}
		if sum < quota && sum+ws[player] >= quota {
			count++
		}
	}
	return count
}

func TestWaveIDsCoverConcepts(t *testing.T) {
	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 game theory concepts, got %d", len(waveIDs))
	}
	if len(allConcepts) != 50 {
		t.Fatalf("expected 50 registered concepts, got %d", len(allConcepts))
	}
	seen := map[string]bool{}
	for _, id := range waveIDs {
		seen[id] = true
	}
	for _, c := range allConcepts {
		if !seen[c.id] {
			t.Fatalf("registered concept %s missing from waveIDs", c.id)
		}
	}
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)

	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	seenKinds := map[string]bool{}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" || strings.TrimSpace(p.Explanation) == "" {
					t.Fatalf("%s kp%d: empty question, answer or explanation", id, kp)
				}
				if p.Facts["concept"] != id {
					t.Fatalf("%s kp%d: Facts[concept]=%q", id, kp, p.Facts["concept"])
				}
				if p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: Facts[kp]=%q", id, kp, p.Facts["kp"])
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.GradingType != "numeric" {
					t.Fatalf("%s kp%d: grading type %q", id, kp, p.GradingType)
				}
				seenKinds[p.Facts["kind"]] = true

				want := recomputeIndependent(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %d (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				if strings.Contains(p.Question, "{") || strings.Contains(p.Question, "}") {
					t.Fatalf("%s kp%d: unresolved template placeholder in %q", id, kp, p.Question)
				}
				if strings.Contains(p.Explanation, "{") || strings.Contains(p.Explanation, "}") {
					t.Fatalf("%s kp%d: unresolved template placeholder in explanation %q", id, kp, p.Explanation)
				}
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q missing from question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct concept-specific generator kinds, got %d", len(seenKinds))
	}
}

func TestInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	defer router.Close()

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				ans, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("%s kp%d: non-integer answer %q", id, kp, p.Answer)
				}
				if ans < -1000000000000 || ans > 1000000000000 {
					t.Fatalf("%s kp%d: answer %d outside sanity range", id, kp, ans)
				}

				// Grader round-trip, empty rejection and wrong rejection.
				if own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer); !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if padded := router.Grade(grader.GradingNumeric, p.Answer, "  "+p.Answer+"  "); !padded.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected padded key", id, kp)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty answer", id, kp)
				}
				if wr := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(ans+17)); wr.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong answer %d for %q", id, kp, ans+17, p.Answer)
				}

				kind := p.Facts["kind"]
				switch kind {
				case "nf_br_threshold", "nf_indiff_mix_percent", "nf_mixed_expected", "nf_mixed_both",
					"inc_bnash_threshold", "inc_pbe_threshold_belief", "ef_grim_threshold":
					if kind == "ef_grim_threshold" || kind == "nf_indiff_mix_percent" || kind == "inc_bnash_threshold" || kind == "inc_pbe_threshold_belief" {
						if ans <= 0 || ans >= 100 {
							t.Fatalf("%s (%s): threshold %d outside (0,100)", id, kind, ans)
						}
					}
					if kind == "nf_mixed_both" {
						if ans < 0 || ans > 10000 {
							t.Fatalf("%s (%s): expected payoff %d outside declared payoff support", id, kind, ans)
						}
					}
				case "nf_nash_deviation_count":
					if ans < 0 || ans > 2 {
						t.Fatalf("%s: deviation count %d outside [0,2]", id, ans)
					}
				case "nf_nash_pure_count":
					if ans < 0 || ans > 4 {
						t.Fatalf("%s: pure Nash count %d outside [0,4]", id, ans)
					}
				case "ef_bi_takeaway":
					if ans != 1 && ans != 2 {
						t.Fatalf("%s: winning first move %d outside {1,2}", id, ans)
					}
				case "mech_sc_pairwise_margin":
					if ans < -100 || ans > 100 {
						t.Fatalf("%s: margin %d outside [-100,100]", id, ans)
					}
				case "mech_myerson_reserve", "mech_myerson_virtual_reserve":
					if ans <= 0 {
						t.Fatalf("%s: reserve-related value %d must be positive", id, ans)
					}
				case "coop_banzhaf_index_percent":
					if ans < 0 || ans > 100 {
						t.Fatalf("%s: Banzhaf percent %d outside [0,100]", id, ans)
					}
				}
			}
		}
	}
}

func TestQualityGateAndVarietyFloors(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261231)

	reg := generator.NewRegistry()
	Register(reg)
	eval := quality.NewEvaluator(quality.Options{})

	labels := map[string]string{}
	for _, c := range allConcepts {
		labels[c.id] = c.label
	}

	// 1. Quality gate: zero rejects, zero warnings across all 50 x 3 x 10 draws.
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "game_theory",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) q=%q a=%q ex=%q", id, kp, res.Disposition, res.Explanation, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and at least 5 distinct stems in 12 draws per KP.
	for i, id := range waveIDs {
		var qKP [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(7100 + i))
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			qKP[kp-1] = p.Question
			seen := map[string]bool{}
			for draw := 0; draw < 12; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct stems in 12 draws (want >= 5)", id, kp, len(seen))
			}
		}
		if qKP[0] == qKP[1] || qKP[1] == qKP[2] || qKP[0] == qKP[2] {
			t.Fatalf("%s: KP ordinals collided under same seed", id)
		}
	}

	// 3. Variety baseline floor check across 5 runs of 60 draws.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety baseline: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety baseline: %v", err)
	}
	for _, id := range waveIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		lowest := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d, below floor %d", id, lowest, floor)
		}
	}
}

func TestLatexAndProseHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270101)

	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)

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
					if emojiRE.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, field.name, field.text)
					}
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
					}
					if loc := oxford.FindStringIndex(field.text); loc != nil && strings.Contains(field.text[:loc[0]], ",") {
						t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, field.text)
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
						for _, re := range []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis} {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw LaTeX %q in prose %q", id, kp, field.name, hit, r.Content)
							}
						}
					}
				}
			}
		}
	}

	// Source hygiene: no emoji in this package's authored Go files.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		raw, err := os.ReadFile(e.Name())
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		if emojiRE.Match(raw) {
			t.Fatalf("%s contains an emoji", e.Name())
		}
	}
}

var _ = fmt.Sprintf
