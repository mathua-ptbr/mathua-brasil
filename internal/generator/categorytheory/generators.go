// Package categorytheory generates concept-specific problems for all 50
// concepts (150 knowledge-point families) in the Category Theory domain.
// Every family computes a finite categorical count or cardinality from
// explicit objects, morphisms and universal properties. It records every
// operand and the answer in Facts for independent recomputation.

package categorytheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type categoryGen struct {
	id, label string
	kinds     [3]string
}

var categoryConcepts = []categoryGen{
	{id: "cat.basics.category", label: "Categories and composition", kinds: [3]string{"cat_homsets_total", "cat_chain_composable_pairs", "cat_set_functions"}},
	{id: "cat.basics.morphisms", label: "Monomorphisms and epimorphisms", kinds: [3]string{"morph_mono_injections", "morph_epi_surjections", "morph_mono_epi_bijections"}},
	{id: "cat.basics.isomorphisms", label: "Isomorphisms and split morphisms", kinds: [3]string{"iso_bijections_nm", "iso_split_retractions", "iso_groupoid_inverse_pairs"}},
	{id: "cat.basics.opposite", label: "Opposite categories", kinds: [3]string{"opp_homsets_total", "opp_epi_count", "opp_composable_pairs"}},
	{id: "cat.basics.subcategory", label: "Subcategories and full subcategories", kinds: [3]string{"subcat_full_total", "subcat_full_exact_size", "subcat_full_morphisms"}},
	{id: "cat.basics.concrete", label: "Concrete categories", kinds: [3]string{"concrete_set_morphisms", "concrete_mono_injections", "concrete_iso_bijections"}},
	{id: "cat.basics.slice", label: "Slice and coslice categories", kinds: [3]string{"slice_chain_morphisms", "coslice_chain_morphisms", "slice_general_objects"}},
	{id: "cat.basics.universal", label: "Universal properties", kinds: [3]string{"universal_product_card", "universal_coproduct_card", "universal_product_maps"}},
	{id: "cat.basics.thin", label: "Thin categories and monoids", kinds: [3]string{"thin_product_morphisms", "thin_order_preserving_maps", "thin_monoid_functors"}},
	{id: "cat.basics.groupoid", label: "Groupoids", kinds: [3]string{"groupoid_disjoint_morphisms", "groupoid_disjoint_inverse_pairs", "groupoid_connected_morphisms"}},
	{id: "cat.functors.functor", label: "Covariant functors", kinds: [3]string{"functor_discrete_count", "functor_chain_monotone", "functor_group_homs"}},
	{id: "cat.functors.contravariant", label: "Contravariant functors", kinds: [3]string{"contra_chain_reversing", "contra_discrete_count", "contra_group_homs"}},
	{id: "cat.functors.faithful", label: "Faithful functors", kinds: [3]string{"faithful_discrete_functors", "faithful_chain_functors", "faithful_chain_to_discrete"}},
	{id: "cat.functors.full", label: "Full functors", kinds: [3]string{"full_chain_surjections", "full_faithful_chain_functors", "full_discrete_functors"}},
	{id: "cat.functors.essentially_surjective", label: "Essentially surjective functors", kinds: [3]string{"esssurj_discrete_count", "esssurj_discrete_equivalence", "esssurj_groupoid_functors"}},
	{id: "cat.functors.natural_transformation", label: "Natural transformations", kinds: [3]string{"nat_trans_discrete_chain", "nat_trans_constant_sets", "nat_trans_discrete_sets"}},
	{id: "cat.functors.natural_iso", label: "Natural isomorphisms", kinds: [3]string{"nat_iso_discrete_sets", "nat_iso_discrete_chain", "nat_iso_representables"}},
	{id: "cat.functors.functor_category", label: "Functor categories", kinds: [3]string{"funcat_discrete_objects", "funcat_discrete_chain_morphisms", "funcat_discrete_chain_isomorphisms"}},
	{id: "cat.functors.equivalence", label: "Equivalence of categories", kinds: [3]string{"equivalence_discrete_count", "equivalence_quasi_inverse_pairs", "equivalence_groupoid_skeleton_morphisms"}},
	{id: "cat.functors.skeleton", label: "Skeletons of categories", kinds: [3]string{"skeleton_uniform_classes", "skeleton_groupoid_morphisms", "skeleton_thin_product_morphisms"}},
	{id: "cat.yoneda.hom_functor", label: "Hom functors", kinds: [3]string{"hom_functor_total_size", "hom_functor_contra_size", "hom_functor_chain_size"}},
	{id: "cat.yoneda.representable", label: "Representable functors", kinds: [3]string{"representable_total_size", "representable_yoneda_transformations", "representable_natural_isos"}},
	{id: "cat.yoneda.universal_element", label: "Universal elements", kinds: [3]string{"universal_element_tuples", "universal_element_isos_in_hom", "universal_element_groupoid"}},
	{id: "cat.yoneda.yoneda_lemma", label: "Yoneda lemma", kinds: [3]string{"yoneda_nat_trans_value", "yoneda_contra_presheaf", "yoneda_hom_to_hom"}},
	{id: "cat.yoneda.yoneda_embedding", label: "Yoneda embedding", kinds: [3]string{"yoneda_embedding_elts", "yoneda_embedding_nat_trans_representables", "yoneda_embedding_representables_up_to_iso"}},
	{id: "cat.yoneda.presheaf", label: "Presheaves", kinds: [3]string{"presheaf_subset_assignments", "presheaf_chain_reversing", "presheaf_morphism_count"}},
	{id: "cat.yoneda.presheaf_category", label: "Presheaf categories", kinds: [3]string{"presheaf_cat_objects", "presheaf_cat_morphisms", "presheaf_cat_natural_isos"}},
	{id: "cat.yoneda.fully_faithful", label: "Fully faithful Yoneda embedding", kinds: [3]string{"yoneda_ff_hom_count", "yoneda_ff_discrete_injections", "yoneda_ff_group_homs"}},
	{id: "cat.yoneda.cayley", label: "Cayley embedding via Yoneda", kinds: [3]string{"cayley_image_size", "cayley_nonidentity_count", "cayley_index_sym"}},
	{id: "cat.yoneda.dedekind", label: "Dedekind-MacNeille completion via Yoneda", kinds: [3]string{"dedekind_product_elements", "dedekind_boolean_elements", "dedekind_boolean_proper_cuts"}},
	{id: "cat.limits.initial_terminal", label: "Initial and terminal objects", kinds: [3]string{"initial_morphisms_product_poset", "terminal_morphisms_product_poset", "initial_indiscrete_objects"}},
	{id: "cat.limits.product", label: "Categorical products", kinds: [3]string{"product_set_card", "product_set_maps", "product_poset_bottom_pairs"}},
	{id: "cat.limits.coproduct", label: "Categorical coproducts", kinds: [3]string{"coproduct_set_card", "coproduct_set_maps", "coproduct_poset_top_pairs"}},
	{id: "cat.limits.equalizer", label: "Equalizers", kinds: [3]string{"equalizer_affine_mod", "equalizer_mono_count", "equalizer_scalar_zero_mod"}},
	{id: "cat.limits.coequalizer", label: "Coequalizers", kinds: [3]string{"coequalizer_coset_count", "coequalizer_epi_count", "coequalizer_path_components"}},
	{id: "cat.limits.pullback", label: "Pullbacks", kinds: [3]string{"pullback_fiber_product", "pullback_poset_pairs", "pullback_injection_fiber"}},
	{id: "cat.limits.pushout", label: "Pushouts", kinds: [3]string{"pushout_inclusions_union", "pushout_poset_pairs", "pushout_surj_inj"}},
	{id: "cat.limits.cone", label: "Cones and categorical limits", kinds: [3]string{"cone_discrete_apex", "cone_cospan_apex", "limit_discrete_card"}},
	{id: "cat.limits.colimit", label: "Cocones and colimits", kinds: [3]string{"colimit_discrete_apex", "colimit_span_pushout", "colimit_discrete_card"}},
	{id: "cat.limits.preserves_limits", label: "Preservation of limits", kinds: [3]string{"preserves_product_image", "preserves_power_image", "preserves_pullback_image"}},
	{id: "cat.adjunctions_monads.adjunction", label: "Adjoint functors", kinds: [3]string{"adjunction_hom_count", "adjunction_exp_hom_count", "adjunction_discrete_count"}},
	{id: "cat.adjunctions_monads.unit_counit", label: "Unit and counit of an adjunction", kinds: [3]string{"unit_target_card", "counit_source_card", "unit_counit_discrete_adjunction"}},
	{id: "cat.adjunctions_monads.hom_set", label: "Hom-set definition of adjunction", kinds: [3]string{"homsets_hom_count", "homsets_nat_trans_count", "homsets_distinct_total"}},
	{id: "cat.adjunctions_monads.free_forgetful", label: "Free-forgetful adjunctions", kinds: [3]string{"freevec_cardinality", "freevec_linear_maps", "freevec_nonzero_card"}},
	{id: "cat.adjunctions_monads.rapl_lacc", label: "Right adjoints preserve limits", kinds: [3]string{"rapl_product_image", "lacc_coproduct_image", "rapl_pullback_image"}},
	{id: "cat.adjunctions_monads.kan_extension", label: "Kan extensions", kinds: [3]string{"kan_lan_colimit_card", "kan_ran_limit_card", "kan_nat_trans_count"}},
	{id: "cat.adjunctions_monads.monad", label: "Monads", kinds: [3]string{"monad_reader_card", "monad_reader_square_card", "monad_writer_square_card"}},
	{id: "cat.adjunctions_monads.kleisli", label: "Kleisli category of a monad", kinds: [3]string{"kleisli_powerset_homs", "kleisli_powerset_composable", "kleisli_reader_homs"}},
	{id: "cat.adjunctions_monads.eilenberg_moore", label: "Eilenberg-Moore category", kinds: [3]string{"em_free_powerset_card", "em_free_reader_card", "em_algebra_hom_count"}},
	{id: "cat.adjunctions_monads.abelian", label: "Additive functors and abelian categories", kinds: [3]string{"abelian_biproduct_card", "abelian_kernel_card", "abelian_pullback_card"}},
}

func Register(reg *generator.Registry) {
	for i := range categoryConcepts {
		g := &categoryConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *categoryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := generateKind(g.kinds[kp-1], kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

func generateKind(kind string, kp int) generator.Problem {
	switch kind {
	case "cat_homsets_total":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := n*k + n*(n-1)*m
		question := fmt.Sprintf("Suppose a finite category has %d objects. Each object has %d endomorphisms including its identity, and each ordered pair of distinct objects has exactly %d morphisms between them. How many morphisms does the category have in total?", n, k, m)
		ex := fmt.Sprintf("The hom-sets partition the morphisms. The %d objects contribute %d times %d = %d endomorphisms, and the %d times %d ordered pairs of distinct objects contribute %d times %d times %d = %d morphisms. Adding gives %d.", n, n, k, n*k, n, n-1, n, n-1, m, n*(n-1)*m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "cat_chain_composable_pairs":
		n, k := limit(4, 9), limit(1, 4)
		ans := n * (n - 1) * (n - 2) * k * k
		question := fmt.Sprintf("A finite category has %d objects and exactly %d morphisms in each hom-set between distinct objects. How many composable pairs of nonidentity morphisms have three distinct objects in order?", n, k)
		ex := fmt.Sprintf("Choose the middle object and the ordered endpoints in %d times %d times %d ways. Each of the two morphisms has %d choices, so the count is %d times %d times %d times %d times %d = %d.", n, n-1, n-2, k, n, n-1, n-2, k, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "cat_set_functions":
		n, m := limit(2, 9), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("In the category of finite sets, an %d-element set is the domain and an %d-element set is the codomain. How many morphisms are there from the %d-element set to the %d-element set?", n, m, n, m)
		ex := fmt.Sprintf("A morphism in the category of sets is a function. Each of the %d domain elements chooses one of the %d codomain elements independently, giving %d to the %d = %d functions.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "morph_mono_injections":
		a := limit(2, 5)
		b := a + limit(1, 5)
		ans := falling(b, a)
		question := fmt.Sprintf("In the category of finite sets, how many monomorphisms go from a %d-element set to a %d-element set?", a, b)
		ex := fmt.Sprintf("A monomorphism in the category of sets is an injection. Assign distinct images to the %d domain elements in order from the %d codomain elements, which gives %d injections.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "morph_epi_surjections":
		k := limit(2, 5)
		n := k + limit(0, 4)
		ans := countSurjections(n, k)
		question := fmt.Sprintf("In the category of finite sets, how many epimorphisms go from an %d-element set to a %d-element set?", n, k)
		ex := fmt.Sprintf("An epimorphism in the category of sets is a surjection. Counting all functions from the %d-element set to the %d-element set and applying inclusion-exclusion over the %d target elements gives %d surjections.", n, k, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "morph_mono_epi_bijections":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the category of finite sets, how many morphisms from a %d-element set to a %d-element set are both monomorphisms and epimorphisms?", n, m)
		ex := fmt.Sprintf("A morphism in sets is both mono and epi exactly when it is a bijection. A bijection exists only between sets of equal cardinality. The sets have sizes %d and %d, so the count is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "iso_bijections_nm":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the category of finite sets, how many isomorphisms go from a %d-element set to a %d-element set?", n, m)
		ex := fmt.Sprintf("An isomorphism of sets is a bijection, and a bijection forces equal cardinalities. The sets have sizes %d and %d, and the number of bijections when the sizes agree is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "iso_split_retractions":
		a := limit(1, 5)
		b := a + limit(0, 5)
		ans := falling(b, a) * ipow(a, b-a)
		question := fmt.Sprintf("In the category of finite sets, how many pairs consist of a monomorphism i from a %d-element set X to a %d-element set Y and a retraction r from Y to X satisfying r composed with i equals the identity on X?", a, b)
		ex := fmt.Sprintf("Choose the injection i in %d ways. Every element of X has its image fixed by r, and each of the %d remaining elements of Y may map to any of the %d elements of X, giving %d retractions. The product is %d times %d = %d.", falling(b, a), b-a, a, ipow(a, b-a), falling(b, a), ipow(a, b-a), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "iso_groupoid_inverse_pairs":
		n, k := limit(1, 6), limit(1, 8)
		fixed := 1
		if k%2 == 0 {
			fixed = 2
		}
		per := (k + fixed) / 2
		ans := n * per
		question := fmt.Sprintf("A finite groupoid is the disjoint union of %d copies of the one-object groupoid whose %d morphisms form a cyclic group of order %d. How many unordered inverse pairs of morphisms are there in total, counting a self-inverse morphism as a pair with itself?", n, k, k)
		ex := fmt.Sprintf("In a cyclic group of order %d the equation g squared equals the identity has %d solutions. Inversion has one fixed orbit for each solution and pairs the other %d morphisms into %d orbits, so each copy has (%d + %d) / 2 = %d inverse pairs. Across %d copies the total is %d.", k, fixed, k-fixed, (k-fixed)/2, k, fixed, per, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "opp_homsets_total":
		n, k, m := limit(2, 8), limit(1, 4), limit(1, 3)
		ans := n*k + n*(n-1)*m
		question := fmt.Sprintf("The opposite category has the same morphisms with arrows reversed. If a finite category has %d objects, %d endomorphisms at each object and %d morphisms between each ordered pair of distinct objects, how many morphisms does its opposite category have in total?", n, k, m)
		ex := fmt.Sprintf("Reversing arrows preserves the number of endomorphisms and the number of morphisms between each unordered pair of distinct objects, because both directions are counted. The total is %d times %d plus %d times %d times %d = %d.", n, k, n, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "opp_epi_count":
		n := limit(2, 8)
		m := limit(1, n)
		ans := falling(n, m)
		question := fmt.Sprintf("In the opposite of the category of finite sets, an object A has %d elements and an object B has %d elements. How many epimorphisms go from A to B?", n, m)
		ex := fmt.Sprintf("A morphism from A to B in the opposite category is a function from the %d-element set B into the %d-element set A. It is epi in the opposite category exactly when that function is injective, so the count is %d.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "opp_composable_pairs":
		n, k := limit(4, 9), limit(1, 4)
		ans := n * (n - 1) * (n - 2) * k * k
		question := fmt.Sprintf("In the opposite of a finite category with %d objects and %d morphisms in each hom-set between distinct objects, how many composable pairs of nonidentity morphisms have three distinct objects in order?", n, k)
		ex := fmt.Sprintf("Reversing arrows is a bijection on ordered triples of distinct objects and reverses the order of each composable pair. There are %d times %d times %d triples and %d choices for each of the two morphisms, giving %d.", n, n-1, n-2, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "subcat_full_total":
		n := limit(2, 15)
		ans := ipow(2, n)
		question := fmt.Sprintf("A discrete category has %d objects. How many full subcategories does it have?", n)
		ex := fmt.Sprintf("A full subcategory is determined by choosing any subset of the %d objects and keeping all morphisms among them. There are 2 to the %d = %d full subcategories.", n, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "subcat_full_exact_size":
		n := limit(3, 12)
		r := limit(1, n-1)
		ans := choose(n, r)
		question := fmt.Sprintf("A discrete category has %d objects. How many full subcategories have exactly %d objects?", n, r)
		ex := fmt.Sprintf("A full subcategory with exactly %d objects is obtained by choosing %d of the %d objects. The binomial coefficient is %d.", r, r, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "r": r})
	case "subcat_full_morphisms":
		n := limit(3, 9)
		r := limit(1, n-1)
		k, m := limit(1, 4), limit(1, 3)
		ans := r*k + r*(r-1)*m
		question := fmt.Sprintf("A finite category has %d objects, %d endomorphisms at each object and %d morphisms between each ordered pair of distinct objects. A full subcategory is chosen on %d objects. How many morphisms belong to that full subcategory?", n, k, m, r)
		ex := fmt.Sprintf("The full subcategory keeps every morphism between its %d chosen objects. Their %d endomorphisms contribute %d times %d and their %d times %d ordered pairs of distinct objects contribute %d times %d times %d. The total is %d.", r, r, r, k, r, r-1, r, r-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "r": r, "k": k, "m": m})
	case "concrete_set_morphisms":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("In the concrete category of finite sets the forgetful functor sends each morphism to its underlying function. How many morphisms go from an %d-element set to an %d-element set?", n, m)
		ex := fmt.Sprintf("Each of the %d domain elements chooses one of the %d codomain elements, so the underlying functions number %d to the %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "concrete_mono_injections":
		a := limit(2, 5)
		b := a + limit(1, 5)
		ans := falling(b, a)
		question := fmt.Sprintf("In the concrete category of finite sets a morphism is a monomorphism exactly when its underlying function is injective. How many monomorphisms go from a %d-element set to a %d-element set?", a, b)
		ex := fmt.Sprintf("Under the forgetful functor monomorphisms correspond to injections. Choosing distinct images for the %d elements from the %d available elements gives %d injections.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "concrete_iso_bijections":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the concrete category of finite sets an isomorphism is a morphism whose underlying function is a bijection. How many isomorphisms go from an %d-element set to an %d-element set?", n, m)
		ex := fmt.Sprintf("The underlying function must be a bijection. Between sets of sizes %d and %d the number of bijections is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "slice_chain_morphisms":
		n := limit(3, 12)
		j := limit(2, n)
		ans := j * (j + 1) / 2
		question := fmt.Sprintf("Let C be the thin category of a chain with %d objects numbered 1 to %d. The slice category C/c is taken over the %d-th object c. How many morphisms does C/c have in total?", n, n, j)
		ex := fmt.Sprintf("Objects of the slice C/c are the morphisms x to c, one for each of the %d objects x at or below c. Thus C/c is a chain with %d objects and has %d times %d plus 1 divided by 2 = %d morphisms.", j, j, j, j, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "j": j})
	case "coslice_chain_morphisms":
		n := limit(3, 12)
		i := limit(1, n-1)
		m := n - i + 1
		ans := m * (m + 1) / 2
		question := fmt.Sprintf("Let C be the thin category of a chain with %d objects numbered 1 to %d. The coslice category c/C is taken under the %d-th object c. How many morphisms does c/C have in total?", n, n, i)
		ex := fmt.Sprintf("Objects of the coslice c/C are the morphisms c to x, one for each of the %d objects at or above c. Thus c/C is a chain with %d objects and has %d morphisms.", n-i+1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "i": i})
	case "slice_general_objects":
		n := limit(2, 9)
		k, m := limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("A finite category has %d objects, %d endomorphisms at each object and %d morphisms from each other object into a fixed object c. How many objects does the slice category over c have?", n, k, m)
		ex := fmt.Sprintf("An object of the slice is a morphism into c. The %d endomorphisms of c together with the %d other objects each contributing %d morphisms give %d + %d times %d = %d objects.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "universal_product_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("In the category of sets, by the universal property a product of %d sets each of size %d has how many elements?", n, k)
		ex := fmt.Sprintf("An element of the product is a tuple choosing one of the %d elements from each of the %d sets independently. The cardinality is %d to the %d = %d.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "universal_coproduct_card":
		n, k := limit(2, 12), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("In the category of sets, by the universal property a coproduct of %d sets each of size %d has how many elements?", n, k)
		ex := fmt.Sprintf("The coproduct in sets is the disjoint union. The %d copies of a %d-element set contribute %d times %d = %d elements.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "universal_product_maps":
		n, k, a := limit(2, 5), limit(2, 5), limit(1, 4)
		ans := ipow(k, n*a)
		question := fmt.Sprintf("In the category of sets, how many functions go from a %d-element set into a product of %d sets each of size %d?", a, n, k)
		ex := fmt.Sprintf("The product has %d to the %d = %d elements. A function from a %d-element set into it has %d choices per domain element, giving %d to the %d = %d functions.", k, n, ipow(k, n), a, ipow(k, n), ipow(k, n), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "thin_product_morphisms":
		a, b := limit(2, 8), limit(2, 8)
		ca, cb := a*(a+1)/2, b*(b+1)/2
		ans := ca * cb
		question := fmt.Sprintf("A thin category comes from the product partial order on a chain of %d elements and a chain of %d elements. How many morphisms does this category have in total?", a, b)
		ex := fmt.Sprintf("A comparable pair in the product is a coordinatewise comparable pair in each chain. The first chain has %d comparable ordered pairs and the second has %d. Their product is %d times %d = %d morphisms.", ca, cb, ca, cb, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "thin_order_preserving_maps":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("A functor between thin categories is an order-preserving map. How many order-preserving maps go from a chain of %d elements to a chain of %d elements?", m, n)
		ex := fmt.Sprintf("An order-preserving map is a nondecreasing sequence of length %d with values in a chain of %d elements. Stars-and-bars counting gives the binomial coefficient of %d plus %d minus 1 choose %d, which is %d.", m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "thin_monoid_functors":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Regard the cyclic group of order %d as a one-object category whose morphisms are the group elements. How many functors go from this one-object category to the corresponding one-object category of the cyclic group of order %d?", m, n)
		ex := fmt.Sprintf("A functor between one-object categories is a monoid homomorphism. A homomorphism from the cyclic group of order %d to the cyclic group of order %d sends a generator to any element whose order divides both %d and %d, so there are %d such functors.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "groupoid_disjoint_morphisms":
		n, k := limit(1, 10), limit(2, 10)
		ans := n * k
		question := fmt.Sprintf("A groupoid is a disjoint union of %d copies of the one-object groupoid whose %d automorphisms form a cyclic group of order %d. How many morphisms does the groupoid have in total?", n, k, k)
		ex := fmt.Sprintf("Each of the %d copies contributes its %d automorphisms and there are no morphisms between different copies. The total is %d times %d = %d morphisms.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "groupoid_disjoint_inverse_pairs":
		n, k := limit(1, 6), limit(2, 10)
		fixed := 1
		if k%2 == 0 {
			fixed = 2
		}
		ans := n * (k + fixed) / 2
		question := fmt.Sprintf("A groupoid is a disjoint union of %d copies of the one-object groupoid whose %d automorphisms form a cyclic group of order %d. How many unordered inverse pairs of morphisms are there in total, counting self-inverse morphisms?", n, k, k)
		ex := fmt.Sprintf("In a cyclic group of order %d the squaring map has %d self-inverse elements. The remaining %d morphisms pair up into %d inverse pairs, so each copy has (%d + %d) / 2 = %d unordered inverse pairs. Across %d copies the total is %d.", k, fixed, k-fixed, (k-fixed)/2, k, fixed, (k+fixed)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "groupoid_connected_morphisms":
		n, k := limit(2, 8), limit(2, 8)
		ans := n * n * k
		question := fmt.Sprintf("A connected groupoid has %d objects and every object has exactly %d automorphisms. How many morphisms does the groupoid have in total?", n, k)
		ex := fmt.Sprintf("In a connected groupoid the morphisms from any object x to any object y form a torsor for the automorphism group at y, so every hom-set has %d elements. There are %d times %d ordered pairs of objects, giving %d times %d = %d morphisms.", k, n, n, n*n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "functor_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("A covariant functor from the discrete category on %d objects to the discrete category on %d objects is determined by its values on objects. How many such functors are there?", n, m)
		ex := fmt.Sprintf("The only morphisms are identities, which must map to identities. Each of the %d source objects independently chooses one of the %d target objects, giving %d to the %d = %d functors.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "functor_chain_monotone":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("A covariant functor between thin categories is an order-preserving map. How many covariant functors go from the chain of %d elements to the chain of %d elements?", m, n)
		ex := fmt.Sprintf("Order-preserving maps from an %d-element chain to an %d-element chain are nondecreasing sequences of length %d with values in %d, counted by the binomial coefficient of %d plus %d minus 1 choose %d, which is %d.", m, n, m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "functor_group_homs":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Regard the cyclic group of order %d and the cyclic group of order %d as one-object categories. How many covariant functors go from the first category to the second?", m, n)
		ex := fmt.Sprintf("A covariant functor between one-object group categories is a group homomorphism. The generator of the cyclic group of order %d may map to any element of the cyclic group of order %d whose order divides both %d and %d, so there are %d functors.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "contra_chain_reversing":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("A contravariant functor between thin categories is an order-reversing map. How many contravariant functors go from a chain of %d elements to a chain of %d elements?", m, n)
		ex := fmt.Sprintf("Reversing the target chain turns order-reversing maps into order-preserving maps. The number of nondecreasing sequences of length %d with values in %d is the binomial coefficient of %d plus %d minus 1 choose %d, which is %d.", m, n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "contra_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("A contravariant functor from the discrete category on %d objects to the discrete category on %d objects is determined by its values on objects. How many such contravariant functors are there?", n, m)
		ex := fmt.Sprintf("The discrete category is isomorphic to its opposite, and a functor is still an assignment of one of the %d target objects to each of the %d source objects. There are %d to the %d = %d functors.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "contra_group_homs":
		m, n := limit(2, 12), limit(2, 12)
		ans := gcd(m, n)
		question := fmt.Sprintf("Regard the cyclic groups of orders %d and %d as one-object categories. How many contravariant functors go from the first category to the second?", m, n)
		ex := fmt.Sprintf("A contravariant functor from the first one-object category is a monoid homomorphism from the opposite of the cyclic group of order %d into the cyclic group of order %d. The opposite is isomorphic to the same cyclic group, so the count is the number of elements whose order divides both %d and %d, which is %d.", m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "faithful_discrete_functors":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Every functor from a discrete category is faithful because every hom-set has at most one element. How many functors go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("Each of the %d source objects chooses one of the %d target objects, and all such functors are automatically faithful. The count is %d to the %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "faithful_chain_functors":
		m, n := limit(2, 8), limit(2, 8)
		ans := choose(m+n-1, m)
		question := fmt.Sprintf("Every functor between thin categories is faithful because every hom-set has at most one element. How many functors go from the chain of %d elements to the chain of %d elements?", m, n)
		ex := fmt.Sprintf("Functors between thin categories are order-preserving maps. They number the binomial coefficient of %d plus %d minus 1 choose %d, which is %d and all are faithful.", m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "faithful_chain_to_discrete":
		m, n := limit(2, 9), limit(2, 9)
		ans := n
		question := fmt.Sprintf("How many functors go from the thin category of a chain with %d objects to the discrete category on %d objects? Every such functor is faithful.", m, n)
		ex := fmt.Sprintf("Because the chain is connected, all %d source objects must map to the same target object so that each nonidentity chain morphism maps to an identity. There are %d choices of target object. Each constant functor is faithful, giving %d functors.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_chain_surjections":
		m := limit(4, 12)
		n := limit(2, m-1)
		ans := choose(m-1, n-1)
		question := fmt.Sprintf("A functor between thin categories is full exactly when the order-preserving map is surjective. How many full functors go from a chain of %d elements onto a chain of %d elements?", m, n)
		ex := fmt.Sprintf("A monotone surjection from an %d-element chain onto an %d-element chain is determined by the %d cut points in the %d-element domain. The number of choices is the binomial coefficient of %d choose %d, which is %d.", m, n, n-1, m-1, m-1, n-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_faithful_chain_functors":
		m, n := limit(2, 7), limit(2, 9)
		ans := 0
		if n >= m {
			ans = choose(n, m)
		}
		question := fmt.Sprintf("A functor between thin categories is fully faithful exactly when the order-preserving map reflects order. How many fully faithful functors go from a chain of %d elements to a chain of %d elements?", m, n)
		ex := fmt.Sprintf("A strictly increasing map from a chain of %d elements to a chain of %d elements exists only when the target has at least as many elements. The number is the binomial coefficient of %d choose %d, which is %d.", m, n, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "full_discrete_functors":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Every functor from a discrete category is full because both source and target hom-sets between distinct objects are empty. How many functors go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("Each of the %d source objects chooses one of the %d target objects independently, and all such functors are full. The count is %d to the %d = %d.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_discrete_count":
		m := limit(2, 5)
		n := limit(m, 9)
		ans := countSurjections(n, m)
		question := fmt.Sprintf("A functor between discrete categories is essentially surjective exactly when its map on objects is surjective. How many essentially surjective functors go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("For discrete categories essential surjectivity is ordinary surjectivity on objects. The number of surjections from an %d-element set to a %d-element set is %d by inclusion-exclusion.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_discrete_equivalence":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("A functor between discrete categories is an equivalence exactly when it is essentially surjective and fully faithful, which forces a bijection on objects. How many equivalences go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("An equivalence between discrete categories must be a bijection on objects. Bijections between sets of sizes %d and %d number %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "esssurj_groupoid_functors":
		m := limit(2, 4)
		n := limit(m, 7)
		k := limit(1, 4)
		ans := countSurjections(n, m) * ipow(k, n)
		question := fmt.Sprintf("Let D be the disjoint union of %d connected groupoids each with %d objects. A functor from the discrete category on %d objects to D is essentially surjective exactly when its induced map to the %d isomorphism classes is surjective. How many such essentially surjective functors are there?", m, k, n, m)
		ex := fmt.Sprintf("Choose a surjection from the %d source objects onto the %d components in %d ways. For each of the %d source objects choose one of the %d objects inside its chosen component, giving %d to the %d ways. The total is %d times %d = %d.", n, m, countSurjections(n, m), n, k, k, n, countSurjections(n, m), ipow(k, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m, "k": k})
	case "nat_trans_discrete_chain":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m*(m+1)/2, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and let C be the thin category of a chain with %d elements. How many ordered pairs of functors F and G from D to C admit a natural transformation from F to G?", n, m)
		ex := fmt.Sprintf("Naturality on a discrete domain imposes no constraints beyond the component condition. At each of the %d objects the pair of values f and g must satisfy f at most g, which gives %d times %d plus 1 divided by 2 = %d ordered pairs per object. Independence gives %d to the %d = %d pairs.", n, m, m, m*(m+1)/2, m*(m+1)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "nat_trans_constant_sets":
		n := limit(2, 5)
		a, b := limit(2, 6), limit(2, 7)
		ans := ipow(b, a)
		question := fmt.Sprintf("Let D be a category with %d objects. Let the constant functor with value A use an %d-element set and the constant functor with value B use a %d-element set. How many natural transformations go from the first constant functor to the second?", n, a, b)
		ex := fmt.Sprintf("Naturality with every morphism of D forces all components to be the same function from A to B. Each of the %d elements of A chooses one of the %d elements of B, so there are %d to the %d = %d natural transformations.", a, b, b, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "nat_trans_discrete_sets":
		n := limit(2, 5)
		a, b := limit(1, 4), limit(2, 5)
		ans := ipow(b, a*n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects. A functor F from D to sets assigns an %d-element set to each object and a functor G assigns a %d-element set to each object. How many natural transformations go from F to G?", n, a, b)
		ex := fmt.Sprintf("At each of the %d objects a component is a function from an %d-element set to a %d-element set, giving %d to the %d = %d choices. Naturality on the discrete category adds no constraint, so the total is %d to the %d = %d.", n, a, b, b, a, ipow(b, a), ipow(b, a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "nat_iso_discrete_sets":
		n, a := limit(2, 4), limit(2, 5)
		ans := ipow(fact(a), n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects. Both functors F and G from D to sets assign an %d-element set to each object. How many natural isomorphisms go from F to G?", n, a)
		ex := fmt.Sprintf("A natural isomorphism has a bijection as component at each object. There are %d factorial = %d bijections on an %d-element set, and the %d objects choose independently, giving %d to the %d = %d natural isomorphisms.", a, fact(a), a, n, fact(a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "nat_iso_discrete_chain":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and C the thin category of a chain with %d elements. How many ordered pairs of functors F and G from D to C are naturally isomorphic?", n, m)
		ex := fmt.Sprintf("Natural isomorphisms have isomorphism components at every object. In a thin category the only isomorphisms are identities, so F and G must agree at each of the %d objects. Each object chooses a common value from %d elements, giving %d to the %d = %d pairs.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "nat_iso_representables":
		a, b := limit(2, 8), limit(2, 8)
		ans := 0
		if a == b {
			ans = fact(a)
		}
		question := fmt.Sprintf("In the category of finite sets, let Hom(A,-) and Hom(B,-) be covariant representable functors for an %d-element set A and a %d-element set B. How many natural isomorphisms go from Hom(A,-) to Hom(B,-)?", a, b)
		ex := fmt.Sprintf("By the Yoneda lemma natural isomorphisms between these representables correspond to bijections from B to A. The sizes are %d and %d, so the count is %d.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "funcat_discrete_objects":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and E the discrete category on %d objects. How many objects does the functor category with objects the functors from D to E have?", n, m)
		ex := fmt.Sprintf("Objects of the functor category are functors from D to E. Each of the %d source objects chooses one of the %d target objects, giving %d to the %d = %d objects.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "funcat_discrete_chain_morphisms":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m*(m+1)/2, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and C the thin category of a chain with %d elements. How many morphisms does the functor category with objects the functors from D to C have in total?", n, m)
		ex := fmt.Sprintf("A morphism in the functor category is a natural transformation. At each of the %d objects its source and target values form an ordered pair a at most b in the chain, giving %d times %d plus 1 divided by 2 = %d choices per object. Hence the total is %d to the %d = %d morphisms.", n, m, m, m*(m+1)/2, m*(m+1)/2, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "funcat_discrete_chain_isomorphisms":
		n, m := limit(2, 6), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and C the thin category of a chain with %d elements. How many isomorphisms does the functor category with objects the functors from D to C have in total?", n, m)
		ex := fmt.Sprintf("In a thin category every isomorphism is an identity. Thus a natural isomorphism exists only between equal functors and is unique. The functor category has %d to the %d = %d objects, so it has %d isomorphisms.", m, n, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("How many equivalences go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("An equivalence between discrete categories is a functor that is fully faithful and essentially surjective, hence a bijection on objects. Between sets of sizes %d and %d the count is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_quasi_inverse_pairs":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("How many ordered pairs of functors F and G form an equivalence between the discrete category on %d objects and the discrete category on %d objects with G a quasi-inverse of F?", n, m)
		ex := fmt.Sprintf("Each equivalence is a bijection F on the objects and its quasi-inverse G is the inverse bijection. Between sets of sizes %d and %d the number of ordered pairs is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "equivalence_groupoid_skeleton_morphisms":
		c, k := limit(1, 8), limit(2, 8)
		ans := c * k
		question := fmt.Sprintf("A finite groupoid has %d connected components. Each component is equivalent to a one-object groupoid with %d automorphisms. How many morphisms does a skeleton of the groupoid have?", c, k)
		ex := fmt.Sprintf("A skeleton has one object for each of the %d connected components and no morphisms between different objects. Each object has %d automorphisms, giving %d times %d = %d morphisms.", c, k, c, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "k": k})
	case "skeleton_uniform_classes":
		k := limit(2, 6)
		q := limit(1, 8)
		n := k * q
		ans := q
		question := fmt.Sprintf("A finite category has %d objects partitioned into isomorphism classes of size %d each. How many objects does a skeleton of the category have?", n, k)
		ex := fmt.Sprintf("Each isomorphism class contributes exactly one object to the skeleton. There are %d divided by %d = %d isomorphism classes, so the skeleton has %d objects.", n, k, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "skeleton_groupoid_morphisms":
		c, k := limit(1, 8), limit(2, 8)
		ans := c * k
		question := fmt.Sprintf("A finite groupoid has %d connected components and each component has a one-object skeleton whose automorphism group has %d elements. How many morphisms does a skeleton of the groupoid have?", c, k)
		ex := fmt.Sprintf("The skeleton has one object for each of the %d components. Each such object has %d endomorphisms which are all automorphisms, and there are no morphisms between different components. The total is %d times %d = %d.", c, k, c, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "k": k})
	case "skeleton_thin_product_morphisms":
		a, b := limit(2, 8), limit(2, 8)
		ca, cb := a*(a+1)/2, b*(b+1)/2
		ans := ca * cb
		question := fmt.Sprintf("A thin category arises from the product partial order on chains of %d and %d elements. Its skeleton is the category itself. How many morphisms does the skeleton have?", a, b)
		ex := fmt.Sprintf("An antisymmetric thin category has no distinct isomorphic objects, so it equals its skeleton. The two chains contribute %d and %d comparable ordered pairs, giving %d times %d = %d morphisms.", ca, cb, ca, cb, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "hom_functor_total_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("A finite category has %d objects, %d endomorphisms at each object and %d morphisms from a fixed object c to each other object. How many elements are in the disjoint union of the sets Hom(c,y) as y ranges over all objects?", n, k, m)
		ex := fmt.Sprintf("The covariant hom functor at c collects all morphisms out of c. The endomorphisms of c contribute %d and the %d other target objects contribute %d each, giving %d + %d times %d = %d elements.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "hom_functor_contra_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("A finite category has %d objects, %d endomorphisms at each object and %d morphisms from each other object into a fixed object c. How many elements are in the disjoint union of Hom(x,c) as x ranges over all objects?", n, k, m)
		ex := fmt.Sprintf("The contravariant hom functor at c collects all morphisms into c. The endomorphisms of c contribute %d and the %d other source objects contribute %d each, giving %d + %d times %d = %d elements.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "hom_functor_chain_size":
		n := limit(2, 12)
		i := limit(1, n)
		ans := n - i + 1
		question := fmt.Sprintf("Let C be the thin category of a chain with %d objects numbered 1 to %d. For the %d-th object c the covariant hom functor Hom(c,-) has how many elements in total across all objects?", n, n, i)
		ex := fmt.Sprintf("In a thin category Hom(c,y) has exactly one element when c is at or below y and is empty otherwise. Exactly the objects numbered %d through %d lie at or above c, so there are %d elements.", i, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "i": i})
	case "representable_total_size":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("A representable functor on a finite category is naturally isomorphic to a hom functor. If the category has %d objects, %d endomorphisms at each object and %d morphisms from the representing object to each other object, how many elements does the representable functor have in total across all objects?", n, k, m)
		ex := fmt.Sprintf("The representable functor has the same total cardinality as the hom functor at its representing object. That hom functor contains %d endomorphisms at the representing object plus %d times %d morphisms to other objects, giving %d elements.", k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "representable_yoneda_transformations":
		n, k := limit(2, 8), limit(1, 4)
		ans := ipow(n, k)
		question := fmt.Sprintf("In the category of finite sets let F send a set X to its %d-fold Cartesian product and let A be an %d-element set. How many natural transformations go from Hom(A,-) to F?", k, n)
		ex := fmt.Sprintf("By the Yoneda lemma natural transformations from Hom(A,-) to F correspond to elements of F(A). The set F(A) is the %d-fold Cartesian product of an %d-element set with itself, so it has %d to the %d = %d elements.", k, n, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "representable_natural_isos":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the category of finite sets A is an %d-element set and B is an %d-element set. How many natural isomorphisms go from Hom(A,-) to Hom(B,-)?", n, m)
		ex := fmt.Sprintf("By the Yoneda lemma natural isomorphisms from Hom(A,-) to Hom(B,-) correspond to bijections from B to A. With sizes %d and %d the count is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_tuples":
		n, m := limit(2, 7), limit(2, 7)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the category of finite sets let F send a set to its %d-fold Cartesian product. A universal element of F lies in F(A) for an %d-element set A and makes Hom(A,-) to F a natural isomorphism. How many universal elements does F(A) contain?", m, n)
		ex := fmt.Sprintf("Natural transformations Hom(A,-) to F correspond to elements of F(A), the set of %d-tuples of elements of A. Such an element gives a natural isomorphism exactly when the tuple lists all %d elements of A without repetition. The count is %d.", m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_isos_in_hom":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("In the category of finite sets A has %d elements and B has %d elements. A universal element of Hom(A,-) lying in Hom(A,B) is an isomorphism from A to B. How many such universal elements are there in Hom(A,B)?", n, m)
		ex := fmt.Sprintf("By the Yoneda lemma elements of Hom(A,B) that induce a natural isomorphism are exactly the bijections from A to B. With sizes %d and %d there are %d such elements.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "universal_element_groupoid":
		n, k := limit(2, 8), limit(2, 8)
		ans := k
		question := fmt.Sprintf("A connected finite groupoid has %d objects and exactly %d isomorphisms between any two objects. For fixed objects A and B how many universal elements of Hom(A,-) lie in Hom(A,B)?", n, k)
		ex := fmt.Sprintf("In a connected groupoid every morphism between two objects is an isomorphism. All %d elements of Hom(A,B) are isomorphisms and each gives a natural isomorphism from Hom(B,-) to Hom(A,-), so there are %d universal elements.", k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "yoneda_nat_trans_value":
		n, k := limit(2, 8), limit(1, 4)
		ans := ipow(n, k)
		question := fmt.Sprintf("In the category of sets let F send a set X to its %d-fold Cartesian product and let A be an %d-element set. By the Yoneda lemma natural transformations from Hom(A,-) to F correspond to elements of F(A). How many such natural transformations are there?", k, n)
		ex := fmt.Sprintf("The Yoneda bijection identifies natural transformations with elements of F(A). Since F(A) is the %d-fold Cartesian product of an %d-element set with itself, its cardinality is %d to the %d = %d.", k, n, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "yoneda_contra_presheaf":
		n, m := limit(2, 8), limit(1, 4)
		ans := ipow(2, n*m)
		question := fmt.Sprintf("Let F be the contravariant presheaf on finite sets that sends a set X to %d-tuples of subsets of X. For an %d-element set A how many natural transformations go from Hom(-,A) to F?", m, n)
		ex := fmt.Sprintf("Contravariant Yoneda gives a bijection between natural transformations Hom(-,A) to F and elements of F(A). The set A has 2 to the %d = %d subsets, so F(A) has (2 to the %d) to the %d = 2 to the %d = %d elements.", n, ipow(2, n), n, m, n*m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "yoneda_hom_to_hom":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(a, b)
		question := fmt.Sprintf("In the category of sets let A be an %d-element set and B a %d-element set. How many natural transformations go from Hom(A,-) to Hom(B,-)?", a, b)
		ex := fmt.Sprintf("By the Yoneda lemma natural transformations from Hom(A,-) to Hom(B,-) correspond to elements of Hom(B,A). A function from the %d-element set B to the %d-element set A has %d choices for each of %d elements, giving %d to the %d = %d transformations.", b, a, a, b, a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "yoneda_embedding_elts":
		n, k, m := limit(2, 9), limit(1, 5), limit(1, 4)
		ans := k + (n-1)*m
		question := fmt.Sprintf("The category of elements of the representable presheaf Hom(-,c) is the slice category over c. A finite category has %d objects, %d endomorphisms at each object and %d morphisms from each other object into c. How many objects does this category of elements have?", n, k, m)
		ex := fmt.Sprintf("Objects of the category of elements are morphisms into c. The endomorphisms of c contribute %d and the %d other objects contribute %d each, giving %d + %d times %d = %d objects.", k, n-1, m, k, n-1, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "yoneda_embedding_nat_trans_representables":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(b, a)
		question := fmt.Sprintf("In the presheaf category on finite sets let y(A)=Hom(-,A) and y(B)=Hom(-,B) be representable presheaves for an %d-element set A and a %d-element set B. How many natural transformations go from y(A) to y(B)?", a, b)
		ex := fmt.Sprintf("By the Yoneda lemma natural transformations from Hom(-,A) to Hom(-,B) correspond to elements of Hom(A,B). A function from the %d-element set A to the %d-element set B has %d choices for each of %d elements, giving %d to the %d = %d transformations.", a, b, b, a, b, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "yoneda_embedding_representables_up_to_iso":
		k := limit(2, 5)
		q := limit(1, 6)
		n := k * q
		ans := q
		question := fmt.Sprintf("A finite category has %d objects partitioned into isomorphism classes of size %d each. How many representable presheaves does it have up to natural isomorphism?", n, k)
		ex := fmt.Sprintf("Representable presheaves are isomorphic exactly when their representing objects are isomorphic. The %d objects form %d divided by %d = %d isomorphism classes, so there are %d representable presheaves up to natural isomorphism.", n, n, k, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "presheaf_subset_assignments":
		n, k := limit(2, 6), limit(1, 4)
		ans := ipow(2, n*k)
		question := fmt.Sprintf("A presheaf on the discrete category with %d objects assigns to each object a subset of a fixed %d-element set. How many such presheaves are there?", n, k)
		ex := fmt.Sprintf("Each of the %d objects independently chooses one of 2 to the %d = %d subsets. The number of assignments is (2 to the %d) to the %d = 2 to the %d = %d.", n, k, ipow(2, k), k, n, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "presheaf_chain_reversing":
		n, m := limit(2, 8), limit(2, 8)
		ans := choose(n+m-1, n)
		question := fmt.Sprintf("A presheaf on a thin category valued in a chain is a contravariant functor between thin categories, hence an order-reversing map. How many presheaves are there from the thin category of a chain with %d elements to the chain with %d elements?", n, m)
		ex := fmt.Sprintf("Reversing the source or target turns order-reversing maps into order-preserving ones. The number of nondecreasing sequences of length %d with values in %d is the binomial coefficient of %d plus %d minus 1 choose %d, which is %d.", n, m, n, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "presheaf_morphism_count":
		n, k, m := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("On the discrete category with %d objects a presheaf F assigns a %d-element set to each object and a presheaf G assigns an %d-element set to each object. How many natural transformations go from F to G?", n, k, m)
		ex := fmt.Sprintf("At each of the %d objects a component is a function from a %d-element set to an %d-element set, giving %d to the %d choices. Since the domain is discrete these choices are independent, so the total is %d to the %d = %d.", n, k, m, m, k, ipow(m, k), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "presheaf_cat_objects":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and E the discrete category on %d objects. How many objects does the presheaf category of contravariant functors from D to E have?", n, m)
		ex := fmt.Sprintf("A presheaf on D with values in E is a functor from the opposite of D to E. Since D is discrete its opposite is itself, so each of the %d source objects chooses one of the %d target objects. The count is %d to the %d = %d objects.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "presheaf_cat_morphisms":
		n, a, b := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(b, a*n)
		question := fmt.Sprintf("On the discrete category with %d objects two presheaves each assign an %d-element set to every object and the target presheaf assigns a %d-element set to every object. How many morphisms go from the first presheaf to the second in the presheaf category?", n, a, b)
		ex := fmt.Sprintf("A morphism in the presheaf category is a natural transformation. At each of the %d objects its component is a function from an %d-element set to a %d-element set, giving %d to the %d choices. Independence yields %d to the %d = %d morphisms.", n, a, b, b, a, ipow(b, a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "b": b})
	case "presheaf_cat_natural_isos":
		n, a := limit(2, 4), limit(2, 5)
		ans := ipow(fact(a), n)
		question := fmt.Sprintf("On the discrete category with %d objects two presheaves each assign an %d-element set to every object. How many natural isomorphisms go from the first presheaf to the second in the presheaf category?", n, a)
		ex := fmt.Sprintf("At each object a natural isomorphism has a bijection between two %d-element sets, with %d factorial = %d choices. The %d objects choose independently, giving %d to the %d = %d natural isomorphisms.", a, a, fact(a), n, fact(a), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "yoneda_ff_hom_count":
		n, k, m := limit(3, 9), limit(1, 5), limit(1, 4)
		ans := m
		question := fmt.Sprintf("A finite category has %d objects, %d endomorphisms at each object and %d morphisms between any two distinct objects. Choose two distinct objects A and B. How many natural transformations go from the representable presheaf y(A) to y(B)?", n, k, m)
		ex := fmt.Sprintf("The Yoneda embedding is fully faithful, so natural transformations from y(A) to y(B) are in bijection with morphisms from A to B. Distinct objects have %d morphisms between them, so there are %d natural transformations.", m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "yoneda_ff_discrete_injections":
		n, m := limit(2, 5), limit(2, 8)
		ans := 0
		if m >= n {
			ans = falling(m, n)
		}
		question := fmt.Sprintf("A functor between discrete categories is fully faithful exactly when it is injective on objects. How many fully faithful functors go from the discrete category on %d objects to the discrete category on %d objects?", n, m)
		ex := fmt.Sprintf("A fully faithful functor between discrete categories must be injective on objects. Choosing distinct images for the %d source objects from the %d target objects gives %d functors.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "yoneda_ff_group_homs":
		m, n := limit(2, 8), limit(2, 12)
		ans := 0
		if n%m == 0 {
			ans = phi(m)
		}
		question := fmt.Sprintf("Regard the cyclic groups of orders %d and %d as one-object categories. A functor between them is fully faithful exactly when the induced group homomorphism is injective. How many fully faithful functors go from the cyclic group of order %d to the cyclic group of order %d?", m, n, m, n)
		ex := fmt.Sprintf("An injective homomorphism from the cyclic group of order %d to the cyclic group of order %d exists exactly when %d divides %d. Its generator may map to any element of order %d in the target, and there are the Euler totient of %d = %d such elements.", m, n, m, n, m, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "n": n})
	case "cayley_image_size":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Let G be the direct product of cyclic groups of orders %d and %d. Under the Cayley embedding of G into the symmetric group on its underlying set how many permutations lie in the image subgroup?", a, b)
		ex := fmt.Sprintf("The Cayley embedding is injective and its image has the same cardinality as G. The direct product has %d times %d = %d elements, so the image subgroup has %d permutations.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "cayley_nonidentity_count":
		a, b := limit(2, 8), limit(2, 8)
		ans := a*b - 1
		question := fmt.Sprintf("Let G be the direct product of cyclic groups of orders %d and %d. Under the Cayley embedding of G into the symmetric group on its underlying set how many nonidentity permutations lie in the image subgroup?", a, b)
		ex := fmt.Sprintf("The image subgroup has the same size as G, which is %d times %d = %d. Removing the identity permutation leaves %d nonidentity permutations.", a, b, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "cayley_index_sym":
		g := limit(3, 8)
		ans := fact(g - 1)
		question := fmt.Sprintf("Let G be a group of order %d. The Cayley embedding realizes G as a subgroup of the symmetric group on its underlying set, which has order %d factorial. How many left cosets of the image subgroup are there in the symmetric group?", g, g)
		ex := fmt.Sprintf("The image subgroup has order %d and the symmetric group has order %d factorial. By Lagrange the number of left cosets is %d factorial divided by %d, which equals %d factorial = %d.", g, g, g, g, g-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"g": g})
	case "dedekind_product_elements":
		n, m := limit(2, 7), limit(2, 8)
		ans := ipow(2, n) * m
		question := fmt.Sprintf("The Dedekind-MacNeille completion of a finite lattice is itself. For the lattice obtained as the product of the Boolean lattice of subsets of an %d-element set and a chain with %d elements how many elements does the completion have?", n, m)
		ex := fmt.Sprintf("A finite lattice is already complete, so its Dedekind-MacNeille completion is itself. The Boolean lattice has 2 to the %d = %d elements and the chain has %d elements, giving %d times %d = %d elements.", n, ipow(2, n), m, ipow(2, n), m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "dedekind_boolean_elements":
		n := limit(2, 12)
		ans := ipow(2, n)
		question := fmt.Sprintf("For a set with %d elements the Boolean lattice of all subsets is already complete. How many elements does its Dedekind-MacNeille completion have?", n)
		ex := fmt.Sprintf("Every subset is an element of the Boolean lattice, so it has 2 to the %d = %d elements. Since it is complete its Dedekind-MacNeille completion is the lattice itself and also has %d elements.", n, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "dedekind_boolean_proper_cuts":
		n := limit(2, 12)
		ans := ipow(2, n) - 2
		question := fmt.Sprintf("For a set with %d elements the Boolean lattice of all subsets is already complete, so every cut in its Dedekind-MacNeille completion is principal. How many nonempty proper cuts are there?", n)
		ex := fmt.Sprintf("The Boolean lattice has 2 to the %d = %d subsets. Excluding the empty set and the whole set leaves %d minus 2 = %d nonempty proper cuts.", n, ipow(2, n), ipow(2, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "initial_morphisms_product_poset":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Let C be the thin category of the product partial order on chains of %d and %d elements. How many morphisms go out of the initial object in total?", a, b)
		ex := fmt.Sprintf("The product poset has %d times %d = %d objects and its bottom element is initial. In a thin category there is exactly one morphism from the initial object to each object, so there are %d morphisms out of it.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "terminal_morphisms_product_poset":
		a, b := limit(2, 8), limit(2, 8)
		ans := a * b
		question := fmt.Sprintf("Let C be the thin category of the product partial order on chains of %d and %d elements. How many morphisms go into the terminal object in total?", a, b)
		ex := fmt.Sprintf("The product poset has %d times %d = %d objects and its top element is terminal. In a thin category there is exactly one morphism from each object into the terminal object, so there are %d morphisms into it.", a, b, ans, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "initial_indiscrete_objects":
		n := limit(2, 30)
		ans := n
		question := fmt.Sprintf("Let C be the indiscrete category on %d objects, with exactly one morphism between every ordered pair of objects. How many initial objects does C have?", n)
		ex := fmt.Sprintf("For any chosen object x and any object y there is exactly one morphism from x to y, since every hom-set is a singleton. Thus every one of the %d objects is initial, so the count is %d.", n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "product_set_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("In the category of sets, a product of %d sets each of cardinality %d has how many elements?", n, k)
		ex := fmt.Sprintf("An element of the product chooses one of the %d elements from each of the %d factors independently. The cardinality is %d to the %d = %d.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "product_set_maps":
		n, k, a := limit(2, 5), limit(2, 5), limit(1, 4)
		ans := ipow(k, n*a)
		question := fmt.Sprintf("In the category of sets, how many functions go from a %d-element set into a product of %d sets each of cardinality %d?", a, n, k)
		ex := fmt.Sprintf("The product has %d to the %d = %d elements. A function from a %d-element set into it has %d choices per domain element, so there are %d to the %d = %d functions.", k, n, ipow(k, n), a, ipow(k, n), ipow(k, n), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "product_poset_bottom_pairs":
		a, b := limit(2, 8), limit(2, 8)
		ans := (2*a - 1) * (2*b - 1)
		question := fmt.Sprintf("View the product partial order on chains of %d and %d elements as a thin category. How many ordered pairs of objects have categorical product equal to the bottom element?", a, b)
		ex := fmt.Sprintf("In a thin category the categorical product is the meet. In a chain of %d elements the number of ordered pairs with minimum equal to the bottom is %d squared minus %d squared = %d. The product poset multiplies the two coordinate counts, giving %d times %d = %d.", a, a, a-1, 2*a-1, 2*a-1, 2*b-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "coproduct_set_card":
		n, k := limit(2, 15), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("In the category of sets, a coproduct of %d sets each of cardinality %d has how many elements?", n, k)
		ex := fmt.Sprintf("The coproduct in sets is the disjoint union. The %d sets each of size %d contribute %d times %d = %d elements.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "coproduct_set_maps":
		n, k, m := limit(2, 4), limit(2, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("In the category of sets, how many functions go from a coproduct of %d sets each of cardinality %d into an %d-element set?", n, k, m)
		ex := fmt.Sprintf("The coproduct has %d times %d = %d elements. Each element of the coproduct chooses one of the %d images independently, giving %d to the %d = %d functions.", n, k, n*k, m, m, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "coproduct_poset_top_pairs":
		a, b := limit(2, 8), limit(2, 8)
		ans := (2*a - 1) * (2*b - 1)
		question := fmt.Sprintf("View the product partial order on chains of %d and %d elements as a thin category. How many ordered pairs of objects have categorical coproduct equal to the top element?", a, b)
		ex := fmt.Sprintf("In a thin category the categorical coproduct is the join. In a chain of %d elements the number of ordered pairs with maximum equal to the top is %d squared minus %d squared = %d. The product poset multiplies the two coordinate counts, giving %d times %d = %d.", a, a, a-1, 2*a-1, 2*a-1, 2*b-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "equalizer_affine_mod":
		n, a := limit(4, 30), limit(2, 8)
		ans := gcd(a-1, n)
		question := fmt.Sprintf("On the set of residues modulo %d define f(x)=x and g(x)=%d x modulo %d. How many elements are in the equalizer of f and g in the category of sets?", n, a, n)
		ex := fmt.Sprintf("The equalizer is the set of solutions to x equal to %d x modulo %d, equivalently (%d minus 1) x equals 0 modulo %d. The number of solutions is the greatest common divisor of %d and %d, which is %d.", a, n, a, n, a-1, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "equalizer_mono_count":
		a := limit(2, 5)
		b := a + limit(1, 6)
		ans := falling(b, a)
		question := fmt.Sprintf("In the category of finite sets an equalizer is a monomorphism. How many monomorphisms go from a %d-element set to a %d-element set?", a, b)
		ex := fmt.Sprintf("Monomorphisms in sets are injections. Choosing distinct images for the %d domain elements from the %d codomain elements gives %d injections.", a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "equalizer_scalar_zero_mod":
		n, d := limit(4, 35), limit(1, 6)
		ans := gcd(d, n)
		question := fmt.Sprintf("On the set of residues modulo %d let f(x)=%d x modulo %d and let g be the constant zero map. How many elements are in the equalizer of f and g?", n, d, n)
		ex := fmt.Sprintf("The equalizer is the set of solutions to %d x equals 0 modulo %d. That set has greatest common divisor of %d and %d = %d elements.", d, n, d, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "d": d})
	case "coequalizer_coset_count":
		n, d := limit(4, 35), limit(1, 8)
		ans := gcd(d, n)
		question := fmt.Sprintf("In the category of sets consider the maps f and g from a one-element set to the residues modulo %d with f of the point equal to 0 and g of the point equal to %d. How many elements does the coequalizer of f and g have?", n, d)
		ex := fmt.Sprintf("The coequalizer identifies 0 with %d in the cyclic group of order %d. The equivalence relation generated by this pair is the partition into cosets of the subgroup generated by %d, which has index equal to the greatest common divisor of %d and %d = %d.", d, n, d, d, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "d": d})
	case "coequalizer_epi_count":
		k := limit(2, 5)
		n := k + limit(0, 3)
		ans := countSurjections(n, k)
		question := fmt.Sprintf("In the category of sets a coequalizer is an epimorphism. How many epimorphisms go from an %d-element set to a %d-element set?", n, k)
		ex := fmt.Sprintf("Epimorphisms in sets are surjections. Counting functions from an %d-element set onto a %d-element set by inclusion-exclusion gives %d.", n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "coequalizer_path_components":
		n := limit(3, 30)
		k := limit(1, n-1)
		ans := n - k
		question := fmt.Sprintf("In the category of sets let f and g map the set with %d elements indexed from 0 to %d into the residues modulo %d by f(i)=i and g(i)=i+1, where %d is less than %d. How many elements does the coequalizer of f and g have?", k, k-1, n, k, n)
		ex := fmt.Sprintf("The coequalizer identifies i with i+1 for each of the %d indices, forming one class from the %d elements 0 through %d. The remaining %d elements stay as singleton classes, so the number of classes is 1 plus %d = %d.", k, k+1, k, n-k-1, n-k-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "pullback_fiber_product":
		c, p, q := limit(2, 7), limit(1, 5), limit(1, 5)
		ans := c * p * q
		question := fmt.Sprintf("In the category of sets two maps into a %d-element set have fibers of size %d and %d over every base point. How many elements does their pullback have?", c, p, q)
		ex := fmt.Sprintf("Over each of the %d base points the pullback is the product of a %d-element fiber and a %d-element fiber, giving %d times %d = %d pairs. Summing over the base gives %d times %d times %d = %d elements.", c, p, q, p, q, p*q, c, p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "pullback_poset_pairs":
		n := limit(2, 15)
		c := limit(1, n)
		ans := 2*(n-c) + 1
		question := fmt.Sprintf("Let C be the thin category of a chain with %d objects numbered 1 to %d. How many ordered pairs of objects have categorical pullback equal to the %d-th object?", n, n, c)
		ex := fmt.Sprintf("In a thin category the pullback is the meet, which in a chain is the minimum. Ordered pairs with minimum %d have both entries at least %d and not both strictly larger. The count is %d squared minus %d squared = %d.", c, c, n-c+1, n-c, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "c": c})
	case "pullback_injection_fiber":
		m := limit(2, 8)
		y := limit(1, m)
		f := limit(1, 4)
		ans := f * y
		question := fmt.Sprintf("In the category of sets a map f from X to Z has every fiber of size %d over a set Z with %d elements and Y is a %d-element subset of Z. How many elements does the pullback of f along the inclusion of Y into Z have?", f, m, y)
		ex := fmt.Sprintf("The pullback of f along the inclusion is the preimage of Y in X. There are %d base points in Y and each has a fiber of size %d, so the pullback has %d times %d = %d elements.", y, f, y, f, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"m": m, "y": y, "f": f})
	case "pushout_inclusions_union":
		a, b := limit(2, 10), limit(2, 10)
		c := limit(1, a)
		if b < c {
			c = b
		}
		ans := a + b - c
		question := fmt.Sprintf("In the category of sets inclusions of a %d-element set and a %d-element set into a common set overlap in %d elements. How many elements does their pushout have?", a, b, c)
		ex := fmt.Sprintf("The pushout is the union of the two sets with the shared part identified. Inclusion-exclusion gives %d plus %d minus %d = %d elements.", a, b, c, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "c": c})
	case "pushout_poset_pairs":
		n := limit(2, 15)
		c := limit(1, n)
		ans := 2*c - 1
		question := fmt.Sprintf("Let C be the thin category of a chain with %d objects numbered 1 to %d. How many ordered pairs of objects have categorical pushout equal to the %d-th object?", n, n, c)
		ex := fmt.Sprintf("In a thin category the pushout is the join, which in a chain is the maximum. Ordered pairs with maximum %d have both entries at most %d and not both strictly smaller. The count is %d squared minus %d squared = %d.", c, c, c, c-1, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "c": c})
	case "pushout_surj_inj":
		x := limit(2, 8)
		z := x + limit(1, 5)
		y := z + limit(0, 5)
		ans := x + y - z
		for ans == x || ans == z || ans == y {
			y = z + limit(0, 5)
			ans = x + y - z
		}
		question := fmt.Sprintf("In the category of sets let f from Z to X be a surjection with Z having %d elements and X having %d elements and let g from Z to Y be an injection with Y having %d elements. How many elements does the pushout of f and g have?", z, x, y)
		ex := fmt.Sprintf("The pushout glues %d elements of Y to their images in X and collapses the fiber classes of f. Every element of X remains and the %d elements of Y outside the image of g remain, giving %d plus %d minus %d = %d elements.", y, y-z, x, y, z, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"z": z, "x": x, "y": y})
	case "cone_discrete_apex":
		n, a, k := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(k, a*n)
		question := fmt.Sprintf("In the category of sets consider a discrete diagram of %d sets each of cardinality %d. How many cones from a %d-element apex into this diagram are there?", n, k, a)
		ex := fmt.Sprintf("A cone is a family of maps from the apex to each of the %d diagram sets. Each map has %d to the %d choices, and the %d choices are independent, giving %d to the %d = %d cones.", n, k, a, n, k, a*n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a, "k": k})
	case "cone_cospan_apex":
		c, p, q := limit(2, 7), limit(1, 5), limit(1, 5)
		ans := c * p * q
		question := fmt.Sprintf("In the category of sets consider a cospan of two maps into a %d-element base where the fibers of both maps over each base point have sizes %d and %d. How many cones from a singleton apex into this cospan are there?", c, p, q)
		ex := fmt.Sprintf("A cone from a singleton picks a pair of elements with the same image in the base. Over each of the %d base points there are %d times %d = %d such pairs, giving %d times %d times %d = %d cones.", c, p, q, p*q, c, p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "limit_discrete_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("In the category of sets what is the cardinality of the limit of a discrete diagram consisting of %d sets each of cardinality %d?", n, k)
		ex := fmt.Sprintf("The limit of a discrete diagram of sets is their product. Choosing one of the %d elements from each of the %d sets gives %d to the %d = %d elements.", k, n, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "colimit_discrete_apex":
		n, k, a := limit(2, 4), limit(2, 4), limit(2, 5)
		ans := ipow(a, k*n)
		question := fmt.Sprintf("In the category of sets consider a discrete diagram of %d sets each of cardinality %d. How many cocones from this diagram into a %d-element apex are there?", n, k, a)
		ex := fmt.Sprintf("A cocone is a family of maps from each of the %d diagram sets into the apex. Each map has %d to the %d choices, and the %d choices are independent, giving %d to the %d = %d cocones.", n, a, k, n, a, k*n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "a": a})
	case "colimit_span_pushout":
		x := limit(2, 8)
		z := x + limit(1, 5)
		y := z + limit(0, 5)
		ans := x + y - z
		question := fmt.Sprintf("In the category of sets consider a span X from Z to Y where the map from Z to X is a surjection with X having %d elements and Z having %d elements and the map from Z to Y is an injection with Y having %d elements. How many elements does the colimit of this span have?", x, z, y)
		ex := fmt.Sprintf("The colimit is the pushout. The %d elements of Y in the image of the injection are identified with the %d fibers of the surjection, while the %d elements of X remain and the %d elements of Y outside the image remain. The count is %d plus %d minus %d = %d.", y, x, x, y-z, x, y, z, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"z": z, "x": x, "y": y})
	case "colimit_discrete_card":
		n, k := limit(2, 15), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("In the category of sets what is the cardinality of the colimit of a discrete diagram consisting of %d sets each of cardinality %d?", n, k)
		ex := fmt.Sprintf("The colimit of a discrete diagram of sets is their coproduct, which is the disjoint union. The %d sets each of size %d contribute %d times %d = %d elements.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "preserves_product_image":
		a, b := limit(2, 6), limit(2, 6)
		p, q := limit(2, 6), limit(2, 6)
		ans := p * q
		question := fmt.Sprintf("A product-preserving functor F from sets to sets sends a %d-element set A to a set of %d elements and a %d-element set B to a set of %d elements. How many elements does F(A times B) have?", a, p, b, q)
		ex := fmt.Sprintf("Preservation of the product gives a bijection F(A times B) with F(A) times F(B). The image therefore has %d times %d = %d elements.", p, q, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "p": p, "q": q})
	case "preserves_power_image":
		n, k, m := limit(2, 6), limit(2, 5), limit(2, 6)
		ans := ipow(m, n)
		question := fmt.Sprintf("A limit-preserving functor F from sets to sets sends a %d-element set to a set of %d elements. It preserves the product of %d copies of a %d-element set. How many elements does the image of that product have?", k, m, n, k)
		ex := fmt.Sprintf("The product of %d copies of a %d-element set has %d to the %d elements. Preservation of this product makes its image the product of %d copies of a set with %d elements, which has %d to the %d = %d elements.", n, k, k, n, n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "preserves_pullback_image":
		c, p, q := limit(2, 5), limit(1, 4), limit(1, 4)
		size := c * p * q
		ans := size * size
		question := fmt.Sprintf("The functor F sending a set X to X times X preserves limits. A pullback P of two maps over a %d-element base has fibers of sizes %d and %d over every base point. How many elements does F(P) have?", c, p, q)
		ex := fmt.Sprintf("The pullback has %d times %d times %d = %d elements. Applying F gives P times P with %d squared = %d elements.", c, p, q, size, size, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "adjunction_hom_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("In an adjunction the hom-sets satisfy a natural bijection between Hom(F(A),Y) and Hom(A,G(Y)). In the category of finite sets F(A) is an %d-element set and Y is an %d-element set. How many morphisms are in Hom(F(A),Y)?", n, m)
		ex := fmt.Sprintf("A morphism in Hom(F(A),Y) is a function from the %d-element set F(A) to the %d-element set Y. Each domain element chooses one of %d images, giving %d to the %d = %d morphisms.", n, m, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "adjunction_exp_hom_count":
		a, x, y := limit(1, 4), limit(1, 4), limit(2, 5)
		ans := ipow(y, a*x)
		question := fmt.Sprintf("In the category of sets the product functor sending X to A times X is left adjoint to the functor sending Y to the set of functions from A to Y. If A has %d elements, X has %d elements and Y has %d elements how many morphisms are there from X to the functor applied to Y?", a, x, y)
		ex := fmt.Sprintf("The functor applied to Y is the set of functions from A to Y, which has %d to the %d = %d elements. A function from the %d-element set X into that set has %d choices per element, giving %d to the %d = %d morphisms.", y, a, ipow(y, a), x, ipow(y, a), ipow(y, a), x, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "x": x, "y": y})
	case "adjunction_discrete_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("A functor F from the discrete category on %d objects to the discrete category on %d objects has a right adjoint exactly when it is a bijection. How many functors from the %d-object discrete category to the %d-object discrete category have a right adjoint?", n, m, n, m)
		ex := fmt.Sprintf("On discrete categories the adjunction hom-set condition forces a bijection on objects, and every bijection has an inverse that is its right adjoint. With %d and %d objects the count is %d.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "unit_target_card":
		a, x := limit(1, 4), limit(1, 4)
		ans := ipow(a*x, a)
		question := fmt.Sprintf("For the adjunction with left adjoint sending X to A times X and right adjoint sending Y to the set of functions from A to Y the unit component at X has target equal to the set of functions from A to A times X. If A has %d elements and X has %d elements how many elements does this target have?", a, x)
		ex := fmt.Sprintf("The set A times X has %d times %d = %d elements. The set of functions from the %d-element set A to a set with %d elements has %d to the %d = %d elements.", a, x, a*x, a, a*x, a*x, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "x": x})
	case "counit_source_card":
		a, y := limit(1, 4), limit(2, 5)
		ans := a * ipow(y, a)
		question := fmt.Sprintf("For the adjunction with left adjoint sending X to A times X and right adjoint sending Y to the set of functions from A to Y the counit component at Y has source equal to A times the set of functions from A to Y. If A has %d elements and Y has %d elements how many elements does this source have?", a, y)
		ex := fmt.Sprintf("The set of functions from the %d-element set A to the %d-element set Y has %d to the %d = %d elements. Multiplying by the %d-element set A gives %d times %d = %d elements.", a, y, y, a, ipow(y, a), a, a, ipow(y, a), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "y": y})
	case "unit_counit_discrete_adjunction":
		n, m := limit(2, 8), limit(2, 8)
		ans := 0
		if n == m {
			ans = fact(n)
		}
		question := fmt.Sprintf("Between discrete categories on %d and %d objects an adjunction is determined by a functor that is a bijection on objects with unit and counit components all isomorphisms. How many adjoint functor pairs are there from the %d-object discrete category to the %d-object discrete category?", n, m, n, m)
		ex := fmt.Sprintf("Each adjunction is determined by a bijection on the objects and its inverse is the right adjoint. With %d and %d objects there are %d adjoint pairs.", n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "homsets_hom_count":
		n, m := limit(2, 8), limit(2, 8)
		ans := ipow(m, n)
		question := fmt.Sprintf("The hom-set definition of an adjunction uses a natural bijection between Hom(F(A),Y) and Hom(A,G(Y)). In the category of finite sets Hom(X,Y) has size equal to the codomain size raised to the domain size. If X has %d elements and Y has %d elements how many morphisms are in Hom(X,Y)?", n, m)
		ex := fmt.Sprintf("A morphism from X to Y is a function. Each of the %d elements of X chooses one of the %d elements of Y independently, giving %d to the %d = %d morphisms.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "homsets_nat_trans_count":
		a, b := limit(2, 7), limit(2, 7)
		ans := ipow(a, b)
		question := fmt.Sprintf("In the category of sets let A be an %d-element set and B a %d-element set. How many natural transformations go from Hom(A,-) to Hom(B,-)?", a, b)
		ex := fmt.Sprintf("By the Yoneda lemma natural transformations from Hom(A,-) to Hom(B,-) correspond to morphisms from B to A. A function from the %d-element set B to the %d-element set A has %d choices per element, giving %d to the %d = %d transformations.", b, a, a, a, b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "homsets_distinct_total":
		n, k := limit(2, 10), limit(1, 4)
		ans := n * (n - 1) * k
		question := fmt.Sprintf("A finite category has %d objects and exactly %d morphisms in each hom-set between distinct objects. How many morphisms lie in hom-sets between distinct objects in total?", n, k)
		ex := fmt.Sprintf("There are %d times %d ordered pairs of distinct objects and each hom-set contains %d morphisms. The total is %d times %d times %d = %d.", n, n-1, k, n, n-1, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "freevec_cardinality":
		qf := pickInt([]int{2, 3, 5, 7})
		n := limit(1, 8)
		ans := ipow(qf, n)
		question := fmt.Sprintf("Let F be the free vector space functor from sets to vector spaces over the finite field with %d elements. If S is an %d-element set how many elements does the free vector space F(S) have?", qf, n)
		ex := fmt.Sprintf("The free vector space on an %d-element set has dimension %d over the field with %d elements. It therefore has %d to the %d = %d elements.", n, n, qf, qf, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n})
	case "freevec_linear_maps":
		qf := pickInt([]int{2, 3, 5, 7})
		n, m := limit(1, 4), limit(1, 4)
		ans := ipow(qf, m*n)
		question := fmt.Sprintf("Over the finite field with %d elements let S be an %d-element set and let V be a vector space of dimension %d. How many linear maps go from the free vector space F(S) to V?", qf, n, m)
		ex := fmt.Sprintf("The free vector space has dimension %d and V has %d to the %d = %d elements. A linear map is determined by the images of %d basis vectors, each with %d choices, giving %d to the %d = %d linear maps.", n, qf, m, ipow(qf, m), n, ipow(qf, m), ipow(qf, m), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "m": m})
	case "freevec_nonzero_card":
		qf := pickInt([]int{2, 3, 5, 7})
		n := limit(1, 8)
		ans := ipow(qf, n) - 1
		question := fmt.Sprintf("Over the finite field with %d elements the free vector space on an %d-element set has how many nonzero elements?", qf, n)
		ex := fmt.Sprintf("The free vector space has dimension %d over the field with %d elements, so it has %d to the %d = %d elements in total. Removing the zero vector leaves %d nonzero elements.", n, qf, qf, n, ipow(qf, n), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n})
	case "rapl_product_image":
		n, k, m := limit(2, 6), limit(2, 5), limit(2, 6)
		ans := ipow(m, n)
		question := fmt.Sprintf("A right adjoint R from sets to sets preserves limits. It sends a %d-element set to a set of %d elements. How many elements does the image under R of a product of %d copies of a %d-element set have?", k, m, n, k)
		ex := fmt.Sprintf("Preservation of products identifies the image of the product with the product of %d copies of a set with %d elements. That product has %d to the %d = %d elements.", n, m, m, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "lacc_coproduct_image":
		n, k, m := limit(2, 10), limit(2, 5), limit(2, 6)
		ans := n * m
		question := fmt.Sprintf("A left adjoint L from sets to sets preserves colimits. It sends a %d-element set to a set of %d elements. How many elements does the image under L of a coproduct of %d copies of a %d-element set have?", k, m, n, k)
		ex := fmt.Sprintf("Preservation of coproducts identifies the image of the coproduct with the coproduct of %d copies of a set with %d elements. In sets that coproduct has %d times %d = %d elements.", n, m, n, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "rapl_pullback_image":
		c, p, q := limit(2, 5), limit(1, 4), limit(1, 4)
		size := c * p * q
		ans := size * size
		question := fmt.Sprintf("The functor sending a set Y to the set of functions from a two-element set to Y is a right adjoint on sets, so it preserves limits. A pullback P of two maps over a %d-element base has fibers of sizes %d and %d over every base point. How many elements does the functor applied to P have?", c, p, q)
		ex := fmt.Sprintf("The pullback has %d times %d times %d = %d elements. The functor applied to P is the set of functions from a two-element set to P, which has %d squared = %d elements.", c, p, q, size, size, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"c": c, "p": p, "q": q})
	case "kan_lan_colimit_card":
		n, k := limit(2, 12), limit(2, 8)
		ans := n * k
		question := fmt.Sprintf("Let D be the discrete category on %d objects and let F from D to sets assign a %d-element set to every object. The left Kan extension of F along the unique functor from D to the terminal category is the colimit of F. How many elements does this left Kan extension have at the unique object?", n, k)
		ex := fmt.Sprintf("The colimit of a discrete diagram of %d sets each of size %d is their disjoint union, which has %d times %d = %d elements.", n, k, n, k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "kan_ran_limit_card":
		n, k := limit(2, 7), limit(2, 7)
		ans := ipow(k, n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and let F from D to sets assign a %d-element set to every object. The right Kan extension of F along the unique functor from D to the terminal category is the limit of F. How many elements does this right Kan extension have at the unique object?", n, k)
		ex := fmt.Sprintf("The limit of a discrete diagram of %d sets each of size %d is their product, which has %d to the %d = %d elements.", n, k, k, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k})
	case "kan_nat_trans_count":
		n, k, m := limit(2, 5), limit(1, 4), limit(2, 5)
		ans := ipow(m, k*n)
		question := fmt.Sprintf("Let D be the discrete category on %d objects and let F from D to sets assign a %d-element set to each object. Let G be the constant functor from D to sets with value an %d-element set. How many natural transformations go from F to G?", n, k, m)
		ex := fmt.Sprintf("At each of the %d objects a component is a function from a %d-element set to an %d-element set, giving %d to the %d choices. Independence yields %d to the %d = %d natural transformations.", n, k, m, m, k, ipow(m, k), n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "k": k, "m": m})
	case "monad_reader_card":
		n, a := limit(2, 8), limit(1, 5)
		ans := ipow(n, a)
		question := fmt.Sprintf("Let T send a set X to the set of functions from a fixed %d-element set A to X, the reader monad on sets. If X is an %d-element set how many elements does T(X) have?", a, n)
		ex := fmt.Sprintf("An element of T(X) is a function from A to X. Each of the %d elements of A chooses one of the %d elements of X, giving %d to the %d = %d elements.", a, n, n, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "monad_reader_square_card":
		n, a := limit(2, 8), limit(1, 4)
		ans := ipow(n, a*a)
		question := fmt.Sprintf("Let T send a set X to the set of functions from a fixed %d-element set A to X, the reader monad on sets. If X is an %d-element set how many elements does T(T(X)) have?", a, n)
		ex := fmt.Sprintf("T(X) has %d to the %d = %d elements. Applying T again gives %d to the %d = %d to the %d = %d elements.", n, a, ipow(n, a), ipow(n, a), a, ipow(n, a), a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "monad_writer_square_card":
		n, m := limit(1, 8), limit(2, 8)
		ans := n * m * m
		question := fmt.Sprintf("Let M be a monoid with %d elements and let T send a set X to the product of X with M, the writer monad on sets. If X is an %d-element set how many elements does T(T(X)) have?", m, n)
		ex := fmt.Sprintf("T(X) has %d times %d elements and applying T again gives %d times %d times %d = %d elements.", n, m, n, m, m, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "m": m})
	case "kleisli_powerset_homs":
		a, b := limit(1, 5), limit(1, 6)
		ans := ipow(2, a*b)
		question := fmt.Sprintf("In the Kleisli category of the covariant powerset monad on sets a Kleisli morphism from A to B is a function from A to the power set of B. If A has %d elements and B has %d elements how many Kleisli morphisms go from A to B?", a, b)
		ex := fmt.Sprintf("The power set of B has 2 to the %d = %d elements. A function from A to that power set has %d to the %d = 2 to the %d = %d choices.", b, ipow(2, b), ipow(2, b), a, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "kleisli_powerset_composable":
		a, b, c := limit(1, 4), limit(1, 4), limit(1, 4)
		ans := ipow(2, b*(a+c))
		question := fmt.Sprintf("In the Kleisli category of the covariant powerset monad on sets let A, B and C have %d, %d and %d elements. How many composable pairs of Kleisli morphisms consist of a morphism from A to B followed by a morphism from B to C?", a, b, c)
		ex := fmt.Sprintf("Kleisli morphisms from A to B number 2 to the %d = %d and those from B to C number 2 to the %d = %d. Any pair is composable, giving %d times %d = 2 to the %d = %d pairs.", a*b, ipow(2, a*b), b*c, ipow(2, b*c), ipow(2, a*b), ipow(2, b*c), b*(a+c), ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b, "c": c})
	case "kleisli_reader_homs":
		x, a, y := limit(1, 4), limit(1, 4), limit(1, 4)
		ans := ipow(y, x*a)
		question := fmt.Sprintf("In the Kleisli category of the reader monad sending Y to the set of functions from A to Y a Kleisli morphism from X to Y is a function from X to the set of functions from A to Y. If X has %d elements, A has %d elements and Y has %d elements how many Kleisli morphisms go from X to Y?", x, a, y)
		ex := fmt.Sprintf("The set of functions from A to Y has %d to the %d = %d elements. A function from the %d-element set X into it has %d to the %d choices, giving %d to the %d times %d = %d morphisms.", y, a, ipow(y, a), x, ipow(y, a), x, y, x, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"x": x, "a": a, "y": y})
	case "em_free_powerset_card":
		n := limit(2, 16)
		ans := ipow(2, n)
		question := fmt.Sprintf("In the Eilenberg-Moore category of the covariant powerset monad on sets the free algebra on an %d-element set is the power set of that set with union. How many elements does this free algebra have?", n)
		ex := fmt.Sprintf("The power set of an %d-element set has 2 to the %d = %d elements. These subsets with union form the free Eilenberg-Moore algebra.", n, n, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n})
	case "em_free_reader_card":
		n, a := limit(2, 8), limit(1, 5)
		ans := ipow(n, a)
		question := fmt.Sprintf("In the Eilenberg-Moore category of the reader monad sending a set X to the set of functions from A to X the free algebra on an %d-element set X is the set of functions from A to X. If A has %d elements how many elements does this free algebra have?", n, a)
		ex := fmt.Sprintf("A function from the %d-element set A to the %d-element set X is determined by choosing one of %d values at each of %d inputs, giving %d to the %d = %d elements.", a, n, n, a, n, a, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"n": n, "a": a})
	case "em_algebra_hom_count":
		a, b := limit(1, 6), limit(1, 7)
		ans := ipow(2, a*b)
		question := fmt.Sprintf("In the Eilenberg-Moore category of the covariant powerset monad on sets how many algebra homomorphisms go from the free algebra on an %d-element set to the free algebra on a %d-element set?", a, b)
		ex := fmt.Sprintf("Algebra homomorphisms between free Eilenberg-Moore algebras correspond to functions from the %d-element generator set into the power set of the %d-element set. That power set has 2 to the %d = %d elements, so there are %d to the %d = 2 to the %d = %d homomorphisms.", a, b, b, ipow(2, b), ipow(2, b), a, a*b, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"a": a, "b": b})
	case "abelian_biproduct_card":
		qf := pickInt([]int{2, 3})
		n, k := limit(2, 5), limit(1, 4)
		ans := ipow(qf, n*k)
		question := fmt.Sprintf("Over the finite field with %d elements an additive functor preserves finite biproducts. How many elements does the direct sum of %d copies of a %d-dimensional vector space have?", qf, n, k)
		ex := fmt.Sprintf("The direct sum has dimension %d times %d = %d over the field with %d elements. It therefore has %d to the %d = %d elements.", n, k, n*k, qf, qf, n*k, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "k": k})
	case "abelian_kernel_card":
		qf := pickInt([]int{2, 3})
		n, m := limit(2, 6), limit(2, 6)
		r := limit(1, minInt(n, m))
		ans := ipow(qf, n-r)
		question := fmt.Sprintf("Over the finite field with %d elements a linear map from an %d-dimensional vector space to an %d-dimensional vector space has rank %d. How many elements does its kernel have?", qf, n, m, r)
		ex := fmt.Sprintf("By rank-nullity the kernel has dimension %d minus %d = %d. Over the field with %d elements a vector space of that dimension has %d to the %d = %d elements.", n, r, n-r, qf, qf, n-r, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "n": n, "m": m, "r": r})
	case "abelian_pullback_card":
		qf := pickInt([]int{2, 3})
		v := limit(3, 6)
		w := limit(1, v-1)
		u := limit(1, 5)
		ans := ipow(qf, u+v-w)
		question := fmt.Sprintf("Over the finite field with %d elements let f from V to W be a surjective linear map with dim V=%d and dim W=%d and let g from U to W be a linear map with dim U=%d. How many elements does the pullback of f and g in the category of vector spaces have?", qf, v, w, u)
		ex := fmt.Sprintf("The kernel of f has dimension %d minus %d = %d. For each of the %d to the %d elements of U there are %d to the %d preimages in V, so the pullback has dimension %d plus %d = %d and %d to the %d = %d elements.", v, w, v-w, qf, u, qf, v-w, u, v-w, u+v-w, qf, u+v-w, ans)
		return mk(kind, kp, question, ans, ex, map[string]int{"q": qf, "v": v, "w": w, "u": u})
	}
	return mk(kind, kp, "Unknown category theory family", 0, "No family was selected.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func choose(n, k int) int {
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

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func gcd(a, b int) int {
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

func phi(n int) int {
	count := 0
	for i := 1; i <= n; i++ {
		if gcd(i, n) == 1 {
			count++
		}
	}
	return count
}

func stirling2(n, k int) int {
	if k == 0 {
		if n == 0 {
			return 1
		}
		return 0
	}
	if n == 0 || k > n {
		return 0
	}
	prev := make([]int, k+1)
	prev[0] = 1
	for i := 1; i <= n; i++ {
		next := make([]int, k+1)
		for j := 1; j <= k && j <= i; j++ {
			next[j] = prev[j-1] + j*prev[j]
		}
		prev = next
	}
	return prev[k]
}

func countSurjections(n, k int) int {
	if k < 0 || n < k {
		return 0
	}
	return fact(k) * stirling2(n, k)
}

func mk(kind string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}
