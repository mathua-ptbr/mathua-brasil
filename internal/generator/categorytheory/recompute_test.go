package categorytheory

import (
	"encoding/json"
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

var categoryIDs = []string{
	"cat.basics.category",
	"cat.basics.morphisms",
	"cat.basics.isomorphisms",
	"cat.basics.opposite",
	"cat.basics.subcategory",
	"cat.basics.concrete",
	"cat.basics.slice",
	"cat.basics.universal",
	"cat.basics.thin",
	"cat.basics.groupoid",
	"cat.functors.functor",
	"cat.functors.contravariant",
	"cat.functors.faithful",
	"cat.functors.full",
	"cat.functors.essentially_surjective",
	"cat.functors.natural_transformation",
	"cat.functors.natural_iso",
	"cat.functors.functor_category",
	"cat.functors.equivalence",
	"cat.functors.skeleton",
	"cat.yoneda.hom_functor",
	"cat.yoneda.representable",
	"cat.yoneda.universal_element",
	"cat.yoneda.yoneda_lemma",
	"cat.yoneda.yoneda_embedding",
	"cat.yoneda.presheaf",
	"cat.yoneda.presheaf_category",
	"cat.yoneda.fully_faithful",
	"cat.yoneda.cayley",
	"cat.yoneda.dedekind",
	"cat.limits.initial_terminal",
	"cat.limits.product",
	"cat.limits.coproduct",
	"cat.limits.equalizer",
	"cat.limits.coequalizer",
	"cat.limits.pullback",
	"cat.limits.pushout",
	"cat.limits.cone",
	"cat.limits.colimit",
	"cat.limits.preserves_limits",
	"cat.adjunctions_monads.adjunction",
	"cat.adjunctions_monads.unit_counit",
	"cat.adjunctions_monads.hom_set",
	"cat.adjunctions_monads.free_forgetful",
	"cat.adjunctions_monads.rapl_lacc",
	"cat.adjunctions_monads.kan_extension",
	"cat.adjunctions_monads.monad",
	"cat.adjunctions_monads.kleisli",
	"cat.adjunctions_monads.eilenberg_moore",
	"cat.adjunctions_monads.abelian",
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

func refSurjections(n, k int) int {
	if k < 0 || n < k {
		return 0
	}
	total := 0
	for i := 0; i <= k; i++ {
		term := refChoose(k, i) * refPow(k-i, n)
		if i%2 == 0 {
			total += term
		} else {
			total -= term
		}
	}
	return total
}

func refGCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func refPhi(n int) int {
	out := 0
	for i := 1; i <= n; i++ {
		if refGCD(i, n) == 1 {
			out++
		}
	}
	return out
}

func refCatalanPair(k int) int {
	fixed := 1
	if k%2 == 0 {
		fixed = 2
	}
	return (k + fixed) / 2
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

// recomputeCategory recomputes every answer from Facts alone using formulas
// written independently of the generator helpers.
func recomputeCategory(t *testing.T, facts map[string]string) int {
	t.Helper()
	get := func(k string) int { return factInt(t, facts, k) }
	switch facts["kind"] {
	case "cat_homsets_total":
		n, k, m := get("n"), get("k"), get("m")
		return n*k + n*(n-1)*m
	case "cat_chain_composable_pairs":
		n, k := get("n"), get("k")
		return n * (n - 1) * (n - 2) * k * k
	case "cat_set_functions":
		return refPow(get("m"), get("n"))
	case "morph_mono_injections":
		return refFalling(get("b"), get("a"))
	case "morph_epi_surjections":
		return refSurjections(get("n"), get("k"))
	case "morph_mono_epi_bijections":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "iso_bijections_nm":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "iso_split_retractions":
		a, b := get("a"), get("b")
		return refFalling(b, a) * refPow(a, b-a)
	case "iso_groupoid_inverse_pairs":
		return get("n") * refCatalanPair(get("k"))
	case "opp_homsets_total":
		n, k, m := get("n"), get("k"), get("m")
		return n*k + n*(n-1)*m
	case "opp_epi_count":
		return refFalling(get("n"), get("m"))
	case "opp_composable_pairs":
		n, k := get("n"), get("k")
		return n * (n - 1) * (n - 2) * k * k
	case "subcat_full_total":
		return refPow(2, get("n"))
	case "subcat_full_exact_size":
		return refChoose(get("n"), get("r"))
	case "subcat_full_morphisms":
		r, k, m := get("r"), get("k"), get("m")
		return r*k + r*(r-1)*m
	case "concrete_set_morphisms":
		return refPow(get("m"), get("n"))
	case "concrete_mono_injections":
		return refFalling(get("b"), get("a"))
	case "concrete_iso_bijections":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "slice_chain_morphisms":
		j := get("j")
		return j * (j + 1) / 2
	case "coslice_chain_morphisms":
		m := get("n") - get("i") + 1
		return m * (m + 1) / 2
	case "slice_general_objects":
		return get("k") + (get("n")-1)*get("m")
	case "universal_product_card":
		return refPow(get("k"), get("n"))
	case "universal_coproduct_card":
		return get("n") * get("k")
	case "universal_product_maps":
		return refPow(get("k"), get("n")*get("a"))
	case "thin_product_morphisms":
		a, b := get("a"), get("b")
		return (a * (a + 1) / 2) * (b * (b + 1) / 2)
	case "thin_order_preserving_maps":
		m, n := get("m"), get("n")
		return refChoose(m+n-1, m)
	case "thin_monoid_functors":
		return refGCD(get("m"), get("n"))
	case "groupoid_disjoint_morphisms":
		return get("n") * get("k")
	case "groupoid_disjoint_inverse_pairs":
		return get("n") * refCatalanPair(get("k"))
	case "groupoid_connected_morphisms":
		n, k := get("n"), get("k")
		return n * n * k
	case "functor_discrete_count":
		return refPow(get("m"), get("n"))
	case "functor_chain_monotone":
		m, n := get("m"), get("n")
		return refChoose(m+n-1, m)
	case "functor_group_homs":
		return refGCD(get("m"), get("n"))
	case "contra_chain_reversing":
		m, n := get("m"), get("n")
		return refChoose(m+n-1, m)
	case "contra_discrete_count":
		return refPow(get("m"), get("n"))
	case "contra_group_homs":
		return refGCD(get("m"), get("n"))
	case "faithful_discrete_functors":
		return refPow(get("m"), get("n"))
	case "faithful_chain_functors":
		m, n := get("m"), get("n")
		return refChoose(m+n-1, m)
	case "faithful_chain_to_discrete":
		return get("n")
	case "full_chain_surjections":
		m, n := get("m"), get("n")
		return refChoose(m-1, n-1)
	case "full_faithful_chain_functors":
		m, n := get("m"), get("n")
		if n < m {
			return 0
		}
		return refChoose(n, m)
	case "full_discrete_functors":
		return refPow(get("m"), get("n"))
	case "esssurj_discrete_count":
		return refSurjections(get("n"), get("m"))
	case "esssurj_discrete_equivalence":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "esssurj_groupoid_functors":
		return refSurjections(get("n"), get("m")) * refPow(get("k"), get("n"))
	case "nat_trans_discrete_chain":
		m := get("m")
		return refPow(m*(m+1)/2, get("n"))
	case "nat_trans_constant_sets":
		return refPow(get("b"), get("a"))
	case "nat_trans_discrete_sets":
		return refPow(get("b"), get("a")*get("n"))
	case "nat_iso_discrete_sets":
		a := get("a")
		return refPow(refFact(a), get("n"))
	case "nat_iso_discrete_chain":
		return refPow(get("m"), get("n"))
	case "nat_iso_representables":
		if get("a") == get("b") {
			return refFact(get("a"))
		}
		return 0
	case "funcat_discrete_objects":
		return refPow(get("m"), get("n"))
	case "funcat_discrete_chain_morphisms":
		m := get("m")
		return refPow(m*(m+1)/2, get("n"))
	case "funcat_discrete_chain_isomorphisms":
		return refPow(get("m"), get("n"))
	case "equivalence_discrete_count":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "equivalence_quasi_inverse_pairs":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "equivalence_groupoid_skeleton_morphisms":
		return get("c") * get("k")
	case "skeleton_uniform_classes":
		return get("n") / get("k")
	case "skeleton_groupoid_morphisms":
		return get("c") * get("k")
	case "skeleton_thin_product_morphisms":
		a, b := get("a"), get("b")
		return (a * (a + 1) / 2) * (b * (b + 1) / 2)
	case "hom_functor_total_size":
		return get("k") + (get("n")-1)*get("m")
	case "hom_functor_contra_size":
		return get("k") + (get("n")-1)*get("m")
	case "hom_functor_chain_size":
		return get("n") - get("i") + 1
	case "representable_total_size":
		return get("k") + (get("n")-1)*get("m")
	case "representable_yoneda_transformations":
		return refPow(get("n"), get("k"))
	case "representable_natural_isos":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "universal_element_tuples":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "universal_element_isos_in_hom":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "universal_element_groupoid":
		return get("k")
	case "yoneda_nat_trans_value":
		return refPow(get("n"), get("k"))
	case "yoneda_contra_presheaf":
		return refPow(2, get("n")*get("m"))
	case "yoneda_hom_to_hom":
		return refPow(get("a"), get("b"))
	case "yoneda_embedding_elts":
		return get("k") + (get("n")-1)*get("m")
	case "yoneda_embedding_nat_trans_representables":
		return refPow(get("b"), get("a"))
	case "yoneda_embedding_representables_up_to_iso":
		return get("n") / get("k")
	case "presheaf_subset_assignments":
		return refPow(2, get("n")*get("k"))
	case "presheaf_chain_reversing":
		n, m := get("n"), get("m")
		return refChoose(n+m-1, n)
	case "presheaf_morphism_count":
		return refPow(get("m"), get("k")*get("n"))
	case "presheaf_cat_objects":
		return refPow(get("m"), get("n"))
	case "presheaf_cat_morphisms":
		return refPow(get("b"), get("a")*get("n"))
	case "presheaf_cat_natural_isos":
		a := get("a")
		return refPow(refFact(a), get("n"))
	case "yoneda_ff_hom_count":
		return get("m")
	case "yoneda_ff_discrete_injections":
		if get("m") < get("n") {
			return 0
		}
		return refFalling(get("m"), get("n"))
	case "yoneda_ff_group_homs":
		m, n := get("m"), get("n")
		if n%m != 0 {
			return 0
		}
		return refPhi(m)
	case "cayley_image_size":
		return get("a") * get("b")
	case "cayley_nonidentity_count":
		return get("a")*get("b") - 1
	case "cayley_index_sym":
		return refFact(get("g") - 1)
	case "dedekind_product_elements":
		return refPow(2, get("n")) * get("m")
	case "dedekind_boolean_elements":
		return refPow(2, get("n"))
	case "dedekind_boolean_proper_cuts":
		return refPow(2, get("n")) - 2
	case "initial_morphisms_product_poset":
		return get("a") * get("b")
	case "terminal_morphisms_product_poset":
		return get("a") * get("b")
	case "initial_indiscrete_objects":
		return get("n")
	case "product_set_card":
		return refPow(get("k"), get("n"))
	case "product_set_maps":
		return refPow(get("k"), get("n")*get("a"))
	case "product_poset_bottom_pairs":
		return (2*get("a") - 1) * (2*get("b") - 1)
	case "coproduct_set_card":
		return get("n") * get("k")
	case "coproduct_set_maps":
		return refPow(get("m"), get("k")*get("n"))
	case "coproduct_poset_top_pairs":
		return (2*get("a") - 1) * (2*get("b") - 1)
	case "equalizer_affine_mod":
		return refGCD(get("a")-1, get("n"))
	case "equalizer_mono_count":
		return refFalling(get("b"), get("a"))
	case "equalizer_scalar_zero_mod":
		return refGCD(get("d"), get("n"))
	case "coequalizer_coset_count":
		return refGCD(get("d"), get("n"))
	case "coequalizer_epi_count":
		return refSurjections(get("n"), get("k"))
	case "coequalizer_path_components":
		return get("n") - get("k")
	case "pullback_fiber_product":
		return get("c") * get("p") * get("q")
	case "pullback_poset_pairs":
		return 2*(get("n")-get("c")) + 1
	case "pullback_injection_fiber":
		return get("f") * get("y")
	case "pushout_inclusions_union":
		return get("a") + get("b") - get("c")
	case "pushout_poset_pairs":
		return 2*get("c") - 1
	case "pushout_surj_inj":
		return get("x") + get("y") - get("z")
	case "cone_discrete_apex":
		return refPow(get("k"), get("a")*get("n"))
	case "cone_cospan_apex":
		return get("c") * get("p") * get("q")
	case "limit_discrete_card":
		return refPow(get("k"), get("n"))
	case "colimit_discrete_apex":
		return refPow(get("a"), get("k")*get("n"))
	case "colimit_span_pushout":
		return get("x") + get("y") - get("z")
	case "colimit_discrete_card":
		return get("n") * get("k")
	case "preserves_product_image":
		return get("p") * get("q")
	case "preserves_power_image":
		return refPow(get("m"), get("n"))
	case "preserves_pullback_image":
		c, p, q := get("c"), get("p"), get("q")
		return (c * p * q) * (c * p * q)
	case "adjunction_hom_count":
		return refPow(get("m"), get("n"))
	case "adjunction_exp_hom_count":
		return refPow(get("y"), get("a")*get("x"))
	case "adjunction_discrete_count":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "unit_target_card":
		a, x := get("a"), get("x")
		return refPow(a*x, a)
	case "counit_source_card":
		return get("a") * refPow(get("y"), get("a"))
	case "unit_counit_discrete_adjunction":
		if get("n") == get("m") {
			return refFact(get("n"))
		}
		return 0
	case "homsets_hom_count":
		return refPow(get("m"), get("n"))
	case "homsets_nat_trans_count":
		return refPow(get("a"), get("b"))
	case "homsets_distinct_total":
		return get("n") * (get("n") - 1) * get("k")
	case "freevec_cardinality":
		return refPow(get("q"), get("n"))
	case "freevec_linear_maps":
		return refPow(get("q"), get("m")*get("n"))
	case "freevec_nonzero_card":
		return refPow(get("q"), get("n")) - 1
	case "rapl_product_image":
		return refPow(get("m"), get("n"))
	case "lacc_coproduct_image":
		return get("n") * get("m")
	case "rapl_pullback_image":
		c, p, q := get("c"), get("p"), get("q")
		return (c * p * q) * (c * p * q)
	case "kan_lan_colimit_card":
		return get("n") * get("k")
	case "kan_ran_limit_card":
		return refPow(get("k"), get("n"))
	case "kan_nat_trans_count":
		return refPow(get("m"), get("k")*get("n"))
	case "monad_reader_card":
		return refPow(get("n"), get("a"))
	case "monad_reader_square_card":
		a := get("a")
		return refPow(get("n"), a*a)
	case "monad_writer_square_card":
		m := get("m")
		return get("n") * m * m
	case "kleisli_powerset_homs":
		return refPow(2, get("a")*get("b"))
	case "kleisli_powerset_composable":
		return refPow(2, get("b")*(get("a")+get("c")))
	case "kleisli_reader_homs":
		return refPow(get("y"), get("x")*get("a"))
	case "em_free_powerset_card":
		return refPow(2, get("n"))
	case "em_free_reader_card":
		return refPow(get("n"), get("a"))
	case "em_algebra_hom_count":
		return refPow(2, get("a")*get("b"))
	case "abelian_biproduct_card":
		return refPow(get("q"), get("n")*get("k"))
	case "abelian_kernel_card":
		return refPow(get("q"), get("n")-get("r"))
	case "abelian_pullback_card":
		return refPow(get("q"), get("u")+get("v")-get("w"))
	}
	t.Fatalf("unknown category theory kind %q", facts["kind"])
	return 0
}

var categoryMetaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
}

func TestCategoryAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)
	reg := generator.NewRegistry()
	Register(reg)
	seenKinds := map[string]bool{}
	for _, id := range categoryIDs {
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
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) || p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: bad metadata facts %v", id, kp, p.Facts)
				}
				seenKinds[p.Facts["kind"]] = true
				want := recomputeCategory(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d: answer %q, recomputed %d (facts %v, question %q)", id, kp, p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if categoryMetaKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q not found in question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
				res := grader.NewRouter().Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !res.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected key %q: %s", id, kp, p.Answer, res.Feedback)
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestCategoryInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range categoryIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				ans, err := strconv.Atoi(p.Answer)
				if err != nil || ans < 0 {
					t.Fatalf("%s kp%d: answer %q is not a nonnegative integer", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				raw := func(k string) int { return factInt(t, p.Facts, k) }
				switch kind {
				case "morph_mono_injections":
					if ans > refPow(raw("b"), raw("a")) {
						t.Fatalf("%s: injections exceed all functions", id)
					}
				case "morph_epi_surjections":
					if ans > refPow(raw("k"), raw("n")) {
						t.Fatalf("%s: surjections exceed all functions", id)
					}
				case "iso_bijections_nm", "morph_mono_epi_bijections", "concrete_iso_bijections", "representable_natural_isos", "universal_element_tuples", "universal_element_isos_in_hom", "esssurj_discrete_equivalence", "equivalence_discrete_count", "equivalence_quasi_inverse_pairs", "adjunction_discrete_count", "unit_counit_discrete_adjunction":
					if raw("n") != raw("m") && ans != 0 {
						t.Fatalf("%s: unequal sets produced a bijection count %d", kind, ans)
					}
					if raw("n") == raw("m") && ans != refFact(raw("n")) {
						t.Fatalf("%s: equal sets did not produce factorial count", kind)
					}
				case "nat_iso_representables":
					a, b := raw("a"), raw("b")
					if a != b && ans != 0 {
						t.Fatalf("%s: unequal sets produced a natural isomorphism count %d", kind, ans)
					}
					if a == b && ans != refFact(a) {
						t.Fatalf("%s: equal sets did not produce factorial count", kind)
					}
				case "iso_split_retractions":
					a, b := raw("a"), raw("b")
					if ans != refFalling(b, a)*refPow(a, b-a) {
						t.Fatalf("%s: split retraction invariant failed", id)
					}
				case "skeleton_uniform_classes", "yoneda_embedding_representables_up_to_iso":
					if raw("n")%raw("k") != 0 || ans != raw("n")/raw("k") {
						t.Fatalf("%s: uniform class size did not divide", id)
					}
				case "pushout_inclusions_union":
					a, b, c := raw("a"), raw("b"), raw("c")
					if c > a || c > b || ans != a+b-c {
						t.Fatalf("%s: inclusion-exclusion invariant failed", id)
					}
				case "pushout_surj_inj":
					x, y, z := raw("x"), raw("y"), raw("z")
					if z < x || y < z || ans != x+y-z {
						t.Fatalf("%s: surjection-injection pushout invariant failed", id)
					}
					if ans == x || ans == y || ans == z {
						t.Fatalf("%s: pushout cardinality %d repeats a stated cardinality", id, ans)
					}
				case "colimit_span_pushout":
					x, y, z := raw("x"), raw("y"), raw("z")
					if z < x || y < z || ans != x+y-z {
						t.Fatalf("%s: surjection-injection pushout invariant failed", id)
					}
				case "yoneda_ff_group_homs":
					m, n := raw("m"), raw("n")
					if n%m != 0 && ans != 0 {
						t.Fatalf("%s: injective group hom exists without divisibility", id)
					}
					if ans > n {
						t.Fatalf("%s: injective homs exceed target size", id)
					}
				case "abelian_kernel_card":
					if ans > refPow(raw("q"), raw("n")) {
						t.Fatalf("%s: kernel exceeds ambient vector space", id)
					}
				case "dedekind_boolean_proper_cuts":
					if ans != refPow(2, raw("n"))-2 {
						t.Fatalf("%s: proper cuts invariant failed", id)
					}
				case "coequalizer_path_components", "pullback_poset_pairs", "pushout_poset_pairs", "equalizer_affine_mod", "equalizer_scalar_zero_mod", "coequalizer_coset_count":
					if ans <= 0 {
						t.Fatalf("%s: expected positive cardinality, got %d", kind, ans)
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
	for _, c := range categoryConcepts {
		labels[c.id] = c.label
	}
	for _, id := range categoryIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "category_theory",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) q=%q a=%q ex=%q facts=%v",
						id, kp, res.Disposition, res.Explanation, p.Question, p.Answer, p.Explanation, p.Facts)
				}
			}
		}
	}
	for i, id := range categoryIDs {
		var qKP [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(8000 + i))
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			qKP[kp-1] = p.Question
		}
		if qKP[0] == qKP[1] || qKP[1] == qKP[2] || qKP[0] == qKP[2] {
			t.Fatalf("%s: KP ordinals collided under same seed", id)
		}
		for kp := 1; kp <= 3; kp++ {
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
	}
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety baseline: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety baseline: %v", err)
	}
	for _, id := range categoryIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		best := 0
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
			if len(seen) > best {
				best = len(seen)
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d (best %d), below floor %d", id, lowest, best, floor)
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
	emojis := regexp.MustCompile(`[\x{1F000}-\x{1FAFF}\x{2600}-\x{27BF}]`)
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range categoryIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					if emojis.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji in %q", id, kp, field.name, field.text)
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
					if m := oxford.FindStringIndex(field.text); m != nil && strings.Contains(field.text[:m[0]], ",") {
						t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, field.text)
					}
				}
			}
		}
	}
}
