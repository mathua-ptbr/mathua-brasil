package logic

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

var logicIDs = []string{
	"logic.first_order.syntax",
	"logic.first_order.structures",
	"logic.first_order.assignments",
	"logic.first_order.satisfaction",
	"logic.first_order.consequence",
	"logic.first_order.soundness",
	"logic.first_order.completeness",
	"logic.first_order.compactness",
	"logic.first_order.lowenheim",
	"logic.first_order.ultraproduct",
	"logic.model_theory.elem_equivalence",
	"logic.model_theory.embeddings",
	"logic.model_theory.quantifier_elim",
	"logic.model_theory.back_and_forth",
	"logic.model_theory.categoricity",
	"logic.model_theory.types",
	"logic.model_theory.saturated",
	"logic.model_theory.ominality",
	"logic.model_theory.definable_sets",
	"logic.model_theory.decidable_theory",
	"logic.proof_theory.natural_deduction",
	"logic.proof_theory.sequent_calculus",
	"logic.proof_theory.cut_elimination",
	"logic.proof_theory.peano_axioms",
	"logic.proof_theory.representability",
	"logic.proof_theory.godel_numbering",
	"logic.proof_theory.first_incompleteness",
	"logic.proof_theory.second_incompleteness",
	"logic.proof_theory.tarski_undefinability",
	"logic.proof_theory.lob_theorem",
	"logic.set_theory.zfc_axioms",
	"logic.set_theory.ordinals",
	"logic.set_theory.transfinite_induction",
	"logic.set_theory.cardinals",
	"logic.set_theory.cofinality",
	"logic.set_theory.axiom_of_choice",
	"logic.set_theory.continuum_hypothesis",
	"logic.set_theory.constructible",
	"logic.set_theory.forcing",
	"logic.set_theory.independence_ch",
	"logic.computability_types.recursive_functions",
	"logic.computability_types.turing_machines",
	"logic.computability_types.halting_problem",
	"logic.computability_types.rice_theorem",
	"logic.computability_types.turing_degrees",
	"logic.computability_types.arithmetical_hierarchy",
	"logic.computability_types.lambda_untyped",
	"logic.computability_types.lambda_typed",
	"logic.computability_types.curry_howard",
	"logic.computability_types.dependent_types",
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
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

func refCatalan(n int) int {
	return refChoose(2*n, n) / (n + 1)
}

func refSumBinom(n, k int) int {
	out := 0
	for i := 0; i <= k && i <= n; i++ {
		out += refChoose(n, i)
	}
	return out
}

func refMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func refCongruence(mod, res, n int) int {
	first := res
	if res == 0 {
		first = mod
	}
	if first > n {
		return 0
	}
	return (n-first)/mod + 1
}

func factInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad fact %s=%q: %v", key, raw, err)
	}
	return v
}

func recomputeLogic(t *testing.T, facts map[string]string) int {
	t.Helper()
	i := func(k string) int { return factInt(t, facts, k) }
	a, b, c := 0, 0, 0
	if _, ok := facts["a"]; ok {
		a = i("a")
	}
	if _, ok := facts["b"]; ok {
		b = i("b")
	}
	if _, ok := facts["c"]; ok {
		c = i("c")
	}
	switch facts["kind"] {
	// first_order
	case "fo_syntax_atomic_formulas":
		return refPow(b, a)
	case "fo_syntax_formula_counts":
		return refCatalan(a) * refPow(b, a+1)
	case "fo_syntax_free_occurrences":
		return a - b
	case "fo_struct_function_counts":
		return refPow(b, a)
	case "fo_struct_relation_counts":
		return refChoose(a*a, b)
	case "fo_struct_constant_interpretations":
		return refFalling(a, b)
	case "fo_assign_total":
		return refPow(a, b)
	case "fo_assign_partial":
		return refChoose(b, a) * refPow(c, a)
	case "fo_assign_modifications":
		return refChoose(b, a) * refPow(c-1, a)
	case "fo_sat_witness_count":
		return refChoose(a, b)
	case "fo_sat_implication_models":
		return refPow(3, a) * refPow(2, a*(b-2))
	case "fo_sat_chain_tuples":
		return refChoose(a, b)
	case "fo_cons_implication_pairs":
		return refPow(3, b) * refPow(2, a-2*b)
	case "fo_cons_conjunction_implication":
		return (refPow(2, a+1) - 1) * refPow(2, b-a-1)
	case "fo_cons_constant_models":
		return refPow(2, a-b)
	case "fo_sound_proof_tree":
		return a*b + 1
	case "fo_sound_formula_nodes":
		return 2*a + b + 1
	case "fo_sound_implication_chain":
		return (refPow(2, a) - 1) * refPow(2, b-a)
	case "fo_comp_clause_models":
		return refPow(3, a) * refPow(2, b-2*a)
	case "fo_comp_complete_extensions":
		return refPow(2, a-b)
	case "fo_comp_henkin_witnesses":
		return refFalling(b, a)
	case "fo_compact_subtheories":
		return refChoose(a, b)
	case "fo_compact_distinctness_axioms":
		return b * refChoose(a, 2)
	case "fo_compact_subset_size_bound":
		return refSumBinom(a, b)
	case "fo_ls_skolem_growth":
		return a * refPow(b+1, c)
	case "fo_ls_cardinal_max":
		return refMax(a, b)
	case "fo_ls_constant_seed_subsets":
		return refPow(2, a-b)
	case "fo_ultra_product_size":
		return refPow(b, a)
	case "fo_ultra_principal_ultrafilter":
		return refChoose(a-1, b-1)
	case "fo_ultra_los_index_choices":
		return refChoose(a, b)

	// model_theory
	case "mt_elem_unary_subsets":
		return refChoose(a, b)
	case "mt_elem_multi_predicates":
		return refPow(2, a*b)
	case "mt_elem_complete_extensions":
		return refPow(2, a-b)
	case "mt_embed_injections":
		return refFalling(b, a)
	case "mt_embed_carriers":
		return refChoose(a, b)
	case "mt_embed_constant_extensions":
		return refFalling(b-a, c)
	case "mt_qe_dlo_types":
		return 2*a + 1
	case "mt_qe_polynomial_regions":
		return 2*b + 1
	case "mt_qe_presburger_congruence":
		return refCongruence(a, b, c)
	case "mt_bf_tuple_pairs":
		return refPow(refFalling(b, a), 2)
	case "mt_bf_extension_choices":
		return refPow(b-a, 2)
	case "mt_bf_matching_counts":
		return refFalling(b, a) * refChoose(b, a)
	case "mt_cat_bijections_fixing":
		return refFalling(a, b)
	case "mt_cat_models_binary_relation":
		return refChoose(a*a, b)
	case "mt_cat_parameter_subsets":
		return refChoose(a, b)
	case "mt_types_dlo_cuts":
		return 2*a + 1
	case "mt_types_partial_choices":
		return refChoose(b, a)
	case "mt_types_pair_order":
		return refChoose(2*a+1, 2)
	case "mt_sat_realization_tuples":
		return refPow(b, a)
	case "mt_sat_small_parameter_sets":
		return refSumBinom(a, b)
	case "mt_sat_parameter_sets_exact":
		return refChoose(b, a)
	case "mt_omin_polynomial_cells":
		return 2*b + 1
	case "mt_omin_boundary_points":
		return 2*a + b
	case "mt_omin_euler_characteristic":
		return a - b
	case "mt_def_subsets_of_size":
		return refChoose(a, b)
	case "mt_def_parameter_tuples":
		return refPow(b, a)
	case "mt_def_invariant_subsets":
		return refPow(2, b)
	case "mt_dec_unit_constraints":
		return refPow(2, a-b)
	case "mt_dec_excluded_assignments":
		return refPow(2, a) - b
	case "mt_dec_proof_tree_leaves":
		return refPow(a, b)

	// proof_theory
	case "nd_proof_tree_nodes":
		return 2*a - 1
	case "nd_pending_assumptions":
		return a - b
	case "nd_rule_checks":
		return b * refPow(2, a)
	case "sc_sequent_exact_atoms":
		return refChoose(b, a) * refPow(2, a)
	case "sc_proof_tree_leaves":
		return refPow(a, b)
	case "sc_cut_free_internal":
		return a - 1
	case "cut_elim_subformula_occurrences":
		return a * b
	case "cut_elim_remaining_leaves":
		return a - b
	case "cut_elim_nested_branches":
		return refPow(2, a)
	case "pa_successor_product":
		return a * b
	case "pa_induction_range":
		return a + 1
	case "pa_fragment_axioms":
		return 5 + a*b
	case "rep_linear_recurrence":
		return a + b*c
	case "rep_bounded_tuples":
		return refPow(b, a)
	case "rep_beta_sequence":
		return refPow(b, a)
	case "gn_prime_triple":
		return refPow(2, a) * refPow(3, b) * refPow(5, c)
	case "gn_suffix_encodings":
		return refPow(c, b-a)
	case "gn_binary_blocks":
		return refPow(refPow(2, b), a)
	case "g1_diagonal_pairs":
		return a * b
	case "g1_excluded_models":
		return refPow(2, a) - b
	case "g1_formula_nodes":
		return 2*a + b + 1
	case "g2_code_strings":
		return refPow(b, a)
	case "g2_derivability_checks":
		return 3 * a * b
	case "g2_consistency_branches":
		return refPow(a, b)
	case "tarski_truth_candidates":
		return refChoose(a, b)
	case "tarski_diagonal_instances":
		return a * b
	case "tarski_undefinable_subsets":
		return refPow(2, a) - b
	case "lob_modal_formula_nodes":
		return 2*a + b + 1
	case "lob_gl_chain_pairs":
		return refChoose(a, 2)
	case "lob_modal_proof_tree":
		return 2*a - 1

	// set_theory
	case "zfc_cartesian_product":
		return a * b
	case "zfc_replacement_functions":
		return refPow(b, a)
	case "zfc_union_size":
		return a + b - c
	case "ordinal_finite_add":
		return a + b
	case "ordinal_successor_elements":
		return a + 1
	case "ordinal_block_sum":
		return a * b
	case "ti_proof_obligations":
		return a + b + 1
	case "ti_recursion_values":
		return a + b*c
	case "ti_order_comparisons":
		return refChoose(a, 2)
	case "card_product_size":
		return a * b
	case "card_union_size":
		return a + b - c
	case "card_function_space":
		return refPow(b, a)
	case "cof_cofinal_subsets":
		return refPow(2, a-1)
	case "cof_finite_sequences":
		return refChoose(b-1, a-1)
	case "cof_order_maps":
		return refChoose(b, a)
	case "ac_choice_functions":
		return refPow(b, a)
	case "ac_strict_subset_pairs":
		return refPow(3, a) - refPow(2, a)
	case "ac_transversals":
		return refFalling(b, a)
	case "ch_subset_tuples":
		return refPow(2, a*b)
	case "ch_subset_at_most":
		return refSumBinom(a, b)
	case "ch_nontrivial_subsets":
		return refPow(2, a) - 2
	case "L_stage_pairs":
		return a * b
	case "L_ordered_pairs":
		return a * a
	case "L_ordinal_levels":
		return a + 1
	case "forcing_chain_downsets":
		return a + 1
	case "forcing_grid_antichains":
		return refChoose(a+b, a)
	case "forcing_bit_conditions":
		return refPow(2, a)
	case "ind_truth_patterns":
		return refPow(2, a-b)
	case "ind_cohen_conditions":
		return refPow(3, a)
	case "ind_intermediate_subsets":
		return refChoose(a, b)

	// computability_types
	case "rec_exponential_recurrence":
		return a * refPow(b, c)
	case "rec_bounded_tuples":
		return refPow(b, a)
	case "rec_nested_loops":
		return refPow(b, a)
	case "tm_configurations":
		return c * a * refPow(b, a)
	case "tm_transition_choices":
		return 2 * a * b
	case "tm_branching_tree":
		return refPow(a, b)
	case "halt_diagonal_offdiag":
		return a * (a - 1)
	case "halt_program_strings":
		return refPow(b, a)
	case "halt_bounded_steps":
		return a * b
	case "rice_behavior_properties":
		return refPow(2, b)
	case "rice_pair_checks":
		return refChoose(a, 2)
	case "rice_nontrivial_subset_properties":
		return refPow(2, a) - 2
	case "tdeg_subset_tuples":
		return refPow(2, a*b)
	case "tdeg_reduction_functions":
		return refPow(b, a)
	case "tdeg_incomparable_pairs":
		return refChoose(a, 2)
	case "ah_quantifier_variables":
		return a * b
	case "ah_alternation_prefixes":
		return 2 * refChoose(a-1, b)
	case "ah_bounded_search_steps":
		return a * (b + 1)
	case "lam_tree_nodes":
		return 2*a + b + 1
	case "lam_church_exponent":
		return refPow(a, b)
	case "lam_substitution_occurrences":
		return a * b
	case "ltyped_function_inhabitants":
		return refPow(b, a)
	case "ltyped_product_inhabitants":
		return a * b
	case "ltyped_tree_nodes":
		return 2*a + b + 1
	case "ch_proof_tree_nodes":
		return 2*a + b + 1
	case "ch_function_proofs":
		return refPow(b, a)
	case "ch_disjunction_proofs":
		return a + b
	case "dep_vector_count":
		return refPow(b, a)
	case "dep_sigma_count":
		return a * b
	case "dep_pi_count":
		return refPow(b, a)
	}
	t.Fatalf("unknown logic kind %q", facts["kind"])
	return 0
}

var logicInputKeys = map[string]bool{"a": true, "b": true, "c": true}
var logicMetaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"a": true, "b": true, "c": true,
}

func TestLogicCatalogIsComplete(t *testing.T) {
	if len(logicConcepts) != 50 {
		t.Fatalf("expected 50 logic concepts, got %d", len(logicConcepts))
	}
	seen := map[string]bool{}
	seenConcept := map[string]bool{}
	for _, g := range logicConcepts {
		seenConcept[g.id] = true
		for _, f := range g.families {
			if f.kind == "" {
				t.Fatalf("%s has an empty family kind", g.id)
			}
			if f.question == "" || f.explanation == "" || f.formula == nil {
				t.Fatalf("%s %s has incomplete family definition", g.id, f.kind)
			}
			if seen[f.kind] {
				t.Fatalf("duplicate family kind %q", f.kind)
			}
			seen[f.kind] = true
		}
	}
	if len(seen) != 150 {
		t.Fatalf("expected 150 distinct logic family kinds, got %d", len(seen))
	}
	for _, id := range logicIDs {
		if !seenConcept[id] {
			t.Fatalf("logicConcepts missing %s", id)
		}
	}
}

func TestLogicAnswersRecomputeFromFacts(t *testing.T) {
	rand.Seed(4242)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	seenKinds := map[string]bool{}
	for _, id := range logicIDs {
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
					t.Fatalf("%s kp%d: blank question, answer or explanation", id, kp)
				}
				if strings.Contains(p.Question, "%!") || strings.Contains(p.Explanation, "%!") {
					t.Fatalf("%s kp%d: format artifact in Q=%q E=%q", id, kp, p.Question, p.Explanation)
				}
				if p.GradingType != "numeric" {
					t.Fatalf("%s kp%d: grading type %q", id, kp, p.GradingType)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				seenKinds[p.Facts["kind"]] = true
				// Every stored operand must be a real input and appear in the stem.
				for k, v := range p.Facts {
					if !logicMetaKeys[k] {
						t.Fatalf("%s kp%d: unexpected fact key %q", id, kp, k)
					}
					if logicInputKeys[k] {
						if !strings.Contains(p.Question, v) {
							t.Fatalf("%s kp%d: operand %s=%q missing from question %q", id, kp, k, v, p.Question)
						}
					}
				}
				want := recomputeLogic(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d (%s): answer %q, recomputed %d (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				if want <= 0 {
					t.Fatalf("%s kp%d (%s): non-positive answer %d", id, kp, p.Facts["kind"], want)
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 kinds drawn, got %d", len(seenKinds))
	}
}

func TestLogicInvariants(t *testing.T) {
	rand.Seed(777)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	for _, id := range logicIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 12; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				ans := factInt(t, p.Facts, "answer")
				if ans <= 0 {
					t.Fatalf("%s kp%d: answer %d must be positive", id, kp, ans)
				}
				switch p.Facts["kind"] {
				case "fo_ls_cardinal_max":
					if ans < factInt(t, p.Facts, "a") || ans < factInt(t, p.Facts, "b") {
						t.Fatalf("%s: max invariant failed: %v", id, p.Facts)
					}
				case "mt_qe_presburger_congruence":
					if ans > factInt(t, p.Facts, "c") {
						t.Fatalf("%s: congruence count %d exceeds range %v", id, ans, p.Facts)
					}
				case "mt_omin_euler_characteristic":
					if ans != factInt(t, p.Facts, "a")-factInt(t, p.Facts, "b") {
						t.Fatalf("%s: Euler invariant failed: %v", id, p.Facts)
					}
				}
				// Grader round-trip and rejection checks.
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty input", id, kp)
				}
				wrong := strconv.Itoa(ans + 7)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong answer %q for %q", id, kp, wrong, p.Answer)
				}
			}
		}
	}
}

func TestLogicQualityGateAndVarietyFloors(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)
	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})
	labels := map[string]string{}
	for _, g := range logicConcepts {
		labels[g.id] = g.label
	}

	// 1. Quality gate: zero rejects, zero warnings across 50 x 3 KPs (5 draws each).
	for _, id := range logicIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 5; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: quality-gated GenerateContext failed: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					QuestionID:   fmt.Sprintf("%s:kp%d:%d", id, kp, draw),
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "logic",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality disposition=%s findings=%v (Q=%q A=%q E=%q)", id, kp, res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and at least 5 distinct questions in 12 draws per KP.
	for i, id := range logicIDs {
		var first [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(9000 + i))
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			first[kp-1] = p.Question
			seen := map[string]bool{}
			for draw := 0; draw < 12; draw++ {
				q, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				seen[q.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 12 draws", id, kp, len(seen))
			}
		}
		if first[0] == first[1] || first[1] == first[2] || first[0] == first[2] {
			t.Fatalf("%s: same seeded question across ordinals: %q | %q | %q", id, first[0], first[1], first[2])
		}
	}

	// 3. Variety floors from ../all/variety_baseline.json across 5 runs of 60 draws.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety_baseline.json: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety_baseline.json: %v", err)
	}
	reg.SetQualityGate(false)
	for _, id := range logicIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		minSeen := 61
		best := 0
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s run %d draw %d: %v", id, run, draw, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < minSeen {
				minSeen = len(seen)
			}
			if len(seen) > best {
				best = len(seen)
			}
		}
		if minSeen < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d (best %d), below floor %d", id, minSeen, best, floor)
		}
	}
}

func TestLogicLatexAndProseHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270101)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)

	for _, id := range logicIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, pair := range []struct{ name, text string }{{"Question", p.Question}, {"Explanation", p.Explanation}} {
					if doubleBS.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, pair.name, pair.text)
					}
					if emojiRE.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, pair.name, pair.text)
					}
					for _, line := range strings.Split(pair.text, "\n") {
						if loc := oxford.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, pair.name, line)
						}
					}
					canon := latex.Canonicalize(pair.text, latex.Generators)
					if hit := overescaped.FindString(canon); hit != "" {
						t.Fatalf("%s kp%d %s: overescaped number %q in %q", id, kp, pair.name, hit, canon)
					}
					for _, r := range latexnorm.Scan(canon) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						for _, re := range []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis} {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw prose LaTeX %q in %q", id, kp, pair.name, hit, r.Content)
							}
						}
					}
				}
			}
		}
	}
}
