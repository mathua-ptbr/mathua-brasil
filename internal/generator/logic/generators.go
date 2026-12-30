// Package logic generates the Mathematical Logic and Foundations domain.
// Every one of the 50 concepts has three logic-specific knowledge-point
// families, for 150 families in total. Each family computes a positive integer
// from explicit operands stored in Facts so the numeric grader can check it.

package logic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type logicFamily struct {
	kind        string
	params      int
	ranges      [3][2]int
	formula     func(a, b, c int) int
	question    string
	explanation string
}

type logicGen struct {
	id, label string
	families  [3]logicFamily
}

func fam1(kind string, lo, hi int, f func(int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 1, ranges: [3][2]int{{lo, hi}},
		formula:  func(a, b, c int) int { return f(a) },
		question: q, explanation: e,
	}
}

func fam2(kind string, lo1, hi1, lo2, hi2 int, f func(int, int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 2, ranges: [3][2]int{{lo1, hi1}, {lo2, hi2}},
		formula:  func(a, b, c int) int { return f(a, b) },
		question: q, explanation: e,
	}
}

func fam3(kind string, lo1, hi1, lo2, hi2, lo3, hi3 int, f func(int, int, int) int, q, e string) logicFamily {
	return logicFamily{
		kind: kind, params: 3, ranges: [3][2]int{{lo1, hi1}, {lo2, hi2}, {lo3, hi3}},
		formula:  func(a, b, c int) int { return f(a, b, c) },
		question: q, explanation: e,
	}
}

var logicConcepts = []logicGen{
	// ---------------------------------------------------------------
	// logic.first_order
	// ---------------------------------------------------------------
	{id: "logic.first_order.syntax", label: "Syntax of first-order logic", families: [3]logicFamily{
		fam2("fo_syntax_atomic_formulas", 2, 4, 3, 12, func(a, b int) int { return ipow(b, a) },
			"A relation symbol of arity %d is applied to terms chosen from a supply of %d ground terms. How many distinct atomic formulas can be formed? (enter a number).",
			"The arity fixes %d argument positions and each position chooses one of %d terms independently, so there are %d atomic formulas."),
		fam2("fo_syntax_formula_counts", 2, 7, 2, 9, func(a, b int) int { return catalan(a) * ipow(b, a+1) },
			"A fully parenthesized binary formula has %d binary connectives and each atomic leaf is chosen from %d atomic formulas. How many distinct formulas are possible? (enter a number).",
			"With %d binary connectives there are a matching number of binary tree shapes and each leaf chooses one of %d atomic formulas, giving %d distinct formulas."),
		fam2("fo_syntax_free_occurrences", 12, 70, 1, 10, func(a, b int) int { return a - b },
			"A first-order formula has %d variable occurrences, of which %d lie within the scope of a binding quantifier. How many variable occurrences are free? (enter a number).",
			"From the %d total variable occurrences, the %d bound occurrences are excluded, leaving %d free occurrences."),
	}},
	{id: "logic.first_order.structures", label: "Structures and interpretations", families: [3]logicFamily{
		fam2("fo_struct_function_counts", 2, 6, 2, 12, func(a, b int) int { return ipow(b, a) },
			"A finite structure has domain size %d and a unary function symbol whose codomain has %d elements. How many interpretations can the function symbol receive? (enter a number).",
			"Each of the %d domain elements chooses one of %d codomain elements independently, giving %d function interpretations."),
		fam2("fo_struct_relation_counts", 3, 8, 1, 8, func(a, b int) int { return choose(a*a, b) },
			"A finite structure has %d labeled elements and a binary relation symbol is interpreted by exactly %d ordered pairs. How many such interpretations are possible? (enter a number).",
			"On a %d-element domain there are that many squared possible ordered pairs, and choosing %d of them gives %d relation interpretations."),
		fam2("fo_struct_constant_interpretations", 5, 30, 2, 5, func(a, b int) int { return falling(a, b) },
			"A finite structure has %d elements and the signature has %d distinct constant symbols that must be interpreted by distinct elements. How many interpretations of the constants are possible? (enter a number).",
			"Assigning distinct elements to the constants from a %d-element domain with %d constants gives %d injective interpretations."),
	}},
	{id: "logic.first_order.assignments", label: "Variable assignments", families: [3]logicFamily{
		fam2("fo_assign_total", 2, 12, 2, 8, func(a, b int) int { return ipow(a, b) },
			"A variable assignment over a domain of %d elements assigns each of %d variables an element of the domain. How many total assignments are there? (enter a number).",
			"With %d domain elements and %d variables, each variable chooses independently, giving %d total assignments."),
		fam3("fo_assign_partial", 2, 4, 5, 20, 2, 8, func(a, b, c int) int { return choose(b, a) * ipow(c, a) },
			"A partial assignment defines values for exactly %d of %d variables over a domain of %d elements. How many such partial assignments are there? (enter a number).",
			"Choose %d of the %d variables and assign one of %d domain elements to each, giving %d partial assignments."),
		fam3("fo_assign_modifications", 1, 4, 5, 16, 2, 7, func(a, b, c int) int { return choose(b, a) * ipow(c-1, a) },
			"Exactly %d of %d coordinates of an assignment over a domain of %d elements are changed. How many modified assignments are there? (enter a number).",
			"Choose %d of %d coordinates and replace each value by one of the %d minus 1 alternatives, giving %d modified assignments."),
	}},
	{id: "logic.first_order.satisfaction", label: "Tarski satisfaction and truth", families: [3]logicFamily{
		fam2("fo_sat_witness_count", 5, 25, 2, 4, func(a, b int) int { return choose(a, b) },
			"A unary predicate P on a %d-element domain is interpreted by a subset S. How many interpretations satisfy the formula stating that exactly %d elements belong to P? (enter a number).",
			"On the %d-element domain, choosing %d elements for S gives %d satisfying interpretations."),
		fam2("fo_sat_implication_models", 2, 8, 3, 5, func(a, b int) int { return ipow(3, a) * ipow(2, a*(b-2)) },
			"A structure on %d elements has %d unary predicates P, Q and others. How many interpretations satisfy the sentence forall x (P(x) implies Q(x))? (enter a number).",
			"At each of the %d elements the pair (P,Q) has 3 allowed combinations and each of the %d minus 2 remaining predicates is free, giving %d interpretations."),
		fam2("fo_sat_chain_tuples", 5, 30, 2, 4, func(a, b int) int { return choose(a, b) },
			"In a linear order on %d elements, how many assignments to %d variables satisfy a strictly increasing chain of inequalities? (enter a number).",
			"From an order of size %d, choosing %d elements in increasing order fixes the assignment, so there are %d assignments."),
	}},
	{id: "logic.first_order.consequence", label: "Validity and semantic consequence", families: [3]logicFamily{
		fam2("fo_cons_implication_pairs", 6, 24, 1, 3, func(a, b int) int { return ipow(3, b) * ipow(2, a-2*b) },
			"A formula with %d proposition letters is a conjunction of %d independent implications between disjoint pairs. How many truth assignments satisfy it? (enter a number).",
			"For the %d proposition letters and %d constrained implication pairs, each pair allows 3 of 4 rows and each remaining letter is free, so there are %d satisfying assignments."),
		fam2("fo_cons_conjunction_implication", 1, 4, 5, 25, func(a, b int) int { return (ipow(2, a+1) - 1) * ipow(2, b-a-1) },
			"A formula (P1 and ... and P%d) implies Q uses %d proposition letters in total. How many truth assignments satisfy it? (enter a number).",
			"The %d antecedent letters together with Q allow all but one of their rows, and the remaining letters among the %d total are free, giving %d satisfying assignments."),
		fam2("fo_cons_constant_models", 4, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"A structure has %d elements and %d distinct named constants. How many interpretations of a unary predicate P make P true at every constant? (enter a number).",
			"For the %d-element domain and %d named constants, all constants lie in P and the other elements are free, giving %d interpretations."),
	}},
	{id: "logic.first_order.soundness", label: "Soundness of proof systems", families: [3]logicFamily{
		fam2("fo_sound_proof_tree", 2, 5, 2, 12, func(a, b int) int { return a*b + 1 },
			"A proof tree is a full %d-ary tree with %d internal inference nodes. How many nodes does the whole tree have? (enter a number).",
			"The tree has %d branches at each internal node and %d internal nodes, so adding the root-level leaf term gives %d nodes in total."),
		fam2("fo_sound_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"A formula parse tree used in a soundness induction has %d binary connective nodes and %d unary nodes. How many nodes does the whole tree have? (enter a number).",
			"With %d binary connective nodes and %d unary nodes, the binary tree has one more atomic leaf than binary nodes, giving %d nodes in total."),
		fam2("fo_sound_implication_chain", 2, 5, 5, 24, func(a, b int) int { return (ipow(2, a) - 1) * ipow(2, b-a) },
			"A nested implication chain P1 implies P2 implies ... implies P%d is formed from %d proposition letters. How many truth assignments make the chain true? (enter a number).",
			"A right-nested chain of %d implications is false on exactly one truth assignment to those letters, and the remaining letters among the %d total are free, giving %d satisfying assignments."),
	}},
	{id: "logic.first_order.completeness", label: "Godel completeness theorem", families: [3]logicFamily{
		fam2("fo_comp_clause_models", 1, 3, 6, 26, func(a, b int) int { return ipow(3, a) * ipow(2, b-2*a) },
			"A finite theory has %d clauses, each a disjunction of two distinct proposition letters, over %d proposition letters in total. How many truth assignments satisfy all clauses? (enter a number).",
			"Each of the %d clauses allows 3 of 4 truth rows on its two letters, and the other letters among the %d total are free, giving %d satisfying assignments."),
		fam2("fo_comp_complete_extensions", 5, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"A complete theory over %d proposition letters is extended by fixing the truth values of %d of them. How many complete extensions remain? (enter a number).",
			"Each of the %d proposition letters is true or false, and fixing %d of them leaves the rest free, giving %d complete extensions."),
		fam2("fo_comp_henkin_witnesses", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"A Henkin completion must assign witness constants to %d existential sentences from a pool of %d distinct constants. How many injective assignments are possible? (enter a number).",
			"Choose distinct constants for the %d sentences from the %d available constants in order, giving %d injective assignments."),
	}},
	{id: "logic.first_order.compactness", label: "Compactness theorem", families: [3]logicFamily{
		fam2("fo_compact_subtheories", 10, 60, 2, 6, func(a, b int) int { return choose(a, b) },
			"A theory has %d sentences and compactness reduces a contradiction to a finite subset. How many subsets of size %d must be considered? (enter a number).",
			"From the %d sentences in the theory, choosing %d of them gives %d finite subtheories."),
		fam2("fo_compact_distinctness_axioms", 4, 80, 1, 3, func(a, b int) int { return b * choose(a, 2) },
			"A compactness proof adds %d fresh constants and for each unordered pair adds %d distinctness axioms. How many distinctness axioms are added in total? (enter a number).",
			"There are C(%d,2) unordered pairs of constants and %d axioms per pair, giving %d axioms."),
		fam2("fo_compact_subset_size_bound", 5, 30, 1, 4, func(a, b int) int { return sumBinom(a, b) },
			"A theory has %d sentences. How many finite subtheories have size at most %d? (enter a number).",
			"Among the %d sentences, adding the counts of subsets of size at most %d gives %d finite subtheories."),
	}},
	{id: "logic.first_order.lowenheim", label: "Lowenheim-Skolem theorem", families: [3]logicFamily{
		fam3("fo_ls_skolem_growth", 1, 8, 1, 3, 1, 4, func(a, b, c int) int { return a * ipow(b+1, c) },
			"A Skolem hull starts with %d seeds and closes under %d unary Skolem functions for %d stages. What is the upper bound on its final size? (enter a number).",
			"Starting from %d seeds, each of %d unary functions adds at most one image per element, so after %d stages the size is at most %d."),
		fam2("fo_ls_cardinal_max", 2, 50, 2, 50, func(a, b int) int { return maxInt(a, b) },
			"A countable language has %d symbols and an infinite structure contains a seed set of %d elements. What finite cardinal upper bound does the closure construction guarantee from these two sizes? (enter a number).",
			"The bound is the maximum of the %d-symbol language size and the %d-element seed, which is %d."),
		fam2("fo_ls_constant_seed_subsets", 4, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"A finite structure on %d elements has %d constants that must be included in an elementary substructure seed. How many subsets of the domain contain all the constants? (enter a number).",
			"On a domain of %d elements with %d forced constants, each remaining element is independently included or excluded, giving %d subsets."),
	}},
	{id: "logic.first_order.ultraproduct", label: "Ultraproducts and Los theorem", families: [3]logicFamily{
		fam2("fo_ultra_product_size", 2, 10, 2, 12, func(a, b int) int { return ipow(b, a) },
			"An ultraproduct is formed from %d coordinate structures each of size %d. How many elements does the product have before quotienting? (enter a number).",
			"Each of the %d coordinates chooses one of %d elements independently, giving %d product elements."),
		fam2("fo_ultra_principal_ultrafilter", 5, 30, 1, 4, func(a, b int) int { return choose(a-1, b-1) },
			"A principal ultrafilter on a %d-element set is generated by one point. How many subsets of size %d belong to it? (enter a number).",
			"On a %d-element set with a principal ultrafilter, a subset of size %d belongs exactly when it contains the generating point; the count is %d."),
		fam2("fo_ultra_los_index_choices", 6, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"In a Los theorem counting check with %d coordinate structures, exactly %d of them satisfy a formula phi. How many choices of the satisfying index set are possible? (enter a number).",
			"Among %d coordinate structures, marking %d as satisfying gives %d possible index sets."),
	}},

	// ---------------------------------------------------------------
	// logic.model_theory
	// ---------------------------------------------------------------
	{id: "logic.model_theory.elem_equivalence", label: "Elementary equivalence", families: [3]logicFamily{
		fam2("mt_elem_unary_subsets", 8, 35, 2, 6, func(a, b int) int { return choose(a, b) },
			"Two finite structures are compared on a %d-element domain with one unary predicate holding on exactly %d elements. How many interpretations of the predicate are there? (enter a number).",
			"From a domain of %d elements, choosing %d to satisfy the predicate gives %d interpretations."),
		fam2("mt_elem_multi_predicates", 2, 8, 1, 4, func(a, b int) int { return ipow(2, a*b) },
			"A structure on %d labeled elements has %d unary predicates. How many complete interpretations of all predicates are there? (enter a number).",
			"Each of the %d elements can independently lie in or out of each of the %d predicates, giving %d interpretations."),
		fam2("mt_elem_complete_extensions", 5, 25, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"A theory over %d independent sentences fixes the truth values of %d of them. How many complete extensions remain? (enter a number).",
			"Among %d independent sentences, fixing %d leaves the remaining truth values free, giving %d complete extensions."),
	}},
	{id: "logic.model_theory.embeddings", label: "Elementary embeddings and substructures", families: [3]logicFamily{
		fam2("mt_embed_injections", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"An embedding maps a %d-element substructure injectively into an %d-element ambient structure. How many injective maps are possible? (enter a number).",
			"Assign distinct images to the %d substructure elements from the %d ambient elements, giving %d injections."),
		fam2("mt_embed_carriers", 6, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"A structure has %d elements. How many subsets of size %d can serve as carriers of a substructure? (enter a number).",
			"From an ambient set of %d elements, choosing %d elements for a substructure carrier gives %d subsets."),
		fam3("mt_embed_constant_extensions", 1, 5, 8, 40, 1, 3, func(a, b, c int) int { return falling(b-a, c) },
			"An elementary embedding already maps %d elements into an ambient structure of size %d. How many ways can it be extended to %d further distinct constants? (enter a number).",
			"After %d elements are already mapped into an ambient set of %d elements, selecting ordered distinct images for %d further constants gives %d extensions."),
	}},
	{id: "logic.model_theory.quantifier_elim", label: "Quantifier elimination", families: [3]logicFamily{
		fam1("mt_qe_dlo_types", 2, 120, func(a int) int { return 2*a + 1 },
			"In the theory of dense linear orders without endpoints, how many complete 1-types over %d named parameters are there? (enter a number).",
			"The %d ordered parameters divide the line into intervals and point types, giving %d complete 1-types in total."),
		fam2("mt_qe_polynomial_regions", 6, 14, 1, 5, func(a, b int) int { return 2*b + 1 },
			"A polynomial of degree %d has %d distinct real roots. Quantifier elimination partitions the line into open intervals and root points. How many sign-invariant regions are there? (enter a number).",
			"A degree %d polynomial with %d distinct roots has root cells and open intervals that total %d regions."),
		fam3("mt_qe_presburger_congruence", 6, 12, 0, 5, 20, 200, func(a, b, c int) int { return countCongruence(a, b, c) },
			"With modulus %d and residue %d among the integers from 1 through %d, how many integers lie in that residue class? (enter a number).",
			"Counting the integers in the residue class for modulus %d and residue %d up to %d gives %d integers."),
	}},
	{id: "logic.model_theory.back_and_forth", label: "Back-and-forth method", families: [3]logicFamily{
		fam2("mt_bf_tuple_pairs", 2, 4, 4, 25, func(a, b int) int { return ipow(falling(b, a), 2) },
			"A partial isomorphism of size %d between two copies of an %d-element structure is determined by an ordered tuple of distinct elements from each side. How many such pairs of tuples are there? (enter a number).",
			"Selecting an injective tuple for each side with %d matched pairs from a %d-element structure and squaring the number of choices gives %d pairs."),
		fam2("mt_bf_extension_choices", 1, 4, 5, 30, func(a, b int) int { return ipow(b-a, 2) },
			"A partial isomorphism has matched %d elements inside structures of size %d. How many candidate pairs of new distinct elements can extend it by one matched pair? (enter a number).",
			"After %d matched pairs in a structure of size %d, choosing one unused element on each side gives %d extending pairs."),
		fam2("mt_bf_matching_counts", 2, 4, 5, 25, func(a, b int) int { return falling(b, a) * choose(b, a) },
			"A back-and-forth construction matches exactly %d pairs between two %d-element structures. How many unordered matchings of that size exist? (enter a number).",
			"Choosing %d pairs from a structure of size %d accounts for orderings on one side and images on the other, giving %d matchings."),
	}},
	{id: "logic.model_theory.categoricity", label: "Categoricity in cardinalities", families: [3]logicFamily{
		fam2("mt_cat_bijections_fixing", 4, 30, 1, 4, func(a, b int) int { return falling(a, b) },
			"A categorical theory has a unique model of size %d up to isomorphism. How many ways can %d distinguished constants be assigned distinct elements in a fixed copy? (enter a number).",
			"In a model of size %d, assigning distinct images to %d distinguished constants gives %d choices."),
		fam2("mt_cat_models_binary_relation", 3, 8, 1, 9, func(a, b int) int { return choose(a*a, b) },
			"How many labeled structures of size %d with a single binary relation containing exactly %d ordered pairs are there? (enter a number).",
			"A %d-element domain has that many squared ordered pairs, and selecting exactly %d of them gives %d relations."),
		fam2("mt_cat_parameter_subsets", 6, 40, 2, 5, func(a, b int) int { return choose(a, b) },
			"A model of size %d has many definable closures. How many parameter sets of size %d can be chosen? (enter a number).",
			"From a model with %d elements, choosing %d parameters gives %d subsets."),
	}},
	{id: "logic.model_theory.types", label: "Types and type spaces", families: [3]logicFamily{
		fam1("mt_types_dlo_cuts", 2, 120, func(a int) int { return 2*a + 1 },
			"In the theory of dense linear orders without endpoints, how many complete 1-types over %d named parameters are there? (enter a number).",
			"The %d named parameters divide the line into intervals and point types, giving %d complete 1-types in total."),
		fam2("mt_types_partial_choices", 2, 6, 10, 50, func(a, b int) int { return choose(b, a) },
			"A partial type selects exactly %d of %d available formulas. How many such partial types are there? (enter a number).",
			"Choose %d of the %d formulas to include, giving %d partial types."),
		fam1("mt_types_pair_order", 2, 40, func(a int) int { return choose(2*a+1, 2) },
			"Over %d named parameters in a dense linear order there are 2m+1 complete 1-types. How many pairs of distinct types satisfy p < q? (enter a number).",
			"With %d parameters there are 2m+1 ordered types, and choosing two for the smaller and larger gives %d pairs."),
	}},
	{id: "logic.model_theory.saturated", label: "Saturated models", families: [3]logicFamily{
		fam2("mt_sat_realization_tuples", 2, 4, 5, 15, func(a, b int) int { return ipow(b, a) },
			"A saturated-model argument counts ordered realization tuples of length %d from a model with %d elements. How many tuples are there? (enter a number).",
			"Each of the %d tuple positions chooses one of %d model elements independently, giving %d tuples."),
		fam2("mt_sat_small_parameter_sets", 5, 25, 1, 4, func(a, b int) int { return sumBinom(a, b) },
			"A model has %d elements. How many parameter sets have size at most %d? (enter a number).",
			"Among the %d elements, adding the binomial counts for subsets of size at most %d gives %d parameter sets."),
		fam2("mt_sat_parameter_sets_exact", 2, 6, 10, 60, func(a, b int) int { return choose(b, a) },
			"A saturated model realizes all types over parameter sets of size %d chosen from %d elements. How many such parameter sets are there? (enter a number).",
			"Choose %d of the %d elements to form a parameter set, giving %d sets."),
	}},
	{id: "logic.model_theory.ominality", label: "O-minimal structures", families: [3]logicFamily{
		fam2("mt_omin_polynomial_cells", 6, 14, 1, 5, func(a, b int) int { return 2*b + 1 },
			"A degree %d polynomial has %d distinct real roots. In an o-minimal structure how many cells on the line are determined by the roots and their complement intervals? (enter a number).",
			"A degree %d polynomial with %d distinct roots has root cells and open intervals that total %d cells."),
		fam2("mt_omin_boundary_points", 1, 10, 1, 10, func(a, b int) int { return 2*a + b },
			"A definable subset of the line is a union of %d open intervals and %d isolated points. What is the maximum number of boundary points? (enter a number).",
			"Each of the %d open intervals contributes two boundary points and each of the %d isolated points contributes one, giving %d boundary points."),
		fam2("mt_omin_euler_characteristic", 5, 25, 1, 4, func(a, b int) int { return a - b },
			"A finite cell decomposition in an o-minimal structure has %d zero-dimensional cells and %d one-dimensional cells. What is the o-minimal Euler characteristic? (enter a number).",
			"Counting zero-dimensional cells positively and one-dimensional cells negatively gives %d minus %d = %d."),
	}},
	{id: "logic.model_theory.definable_sets", label: "Definable sets", families: [3]logicFamily{
		fam2("mt_def_subsets_of_size", 8, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"A finite structure has %d elements and a formula defines a parameter-free subset of size exactly %d. How many candidate subsets of that size must be checked? (enter a number).",
			"From a structure with %d elements, choosing %d elements for a definable subset gives %d candidate subsets."),
		fam2("mt_def_parameter_tuples", 2, 5, 2, 10, func(a, b int) int { return ipow(b, a) },
			"A definable family is parameterized by ordered tuples of length %d from a %d-element structure. How many parameter tuples are there? (enter a number).",
			"Each of the %d positions chooses one of %d structure elements independently, giving %d parameter tuples."),
		fam2("mt_def_invariant_subsets", 4, 25, 1, 3, func(a, b int) int { return ipow(2, b) },
			"On an %d-element structure, a permutation has %d cycles including fixed points. How many subsets are invariant under the permutation? (enter a number).",
			"On an %d-element structure with a permutation having %d cycles, each invariant subset chooses whole cycles, giving %d invariant subsets."),
	}},
	{id: "logic.model_theory.decidable_theory", label: "Decidable and complete theories", families: [3]logicFamily{
		fam2("mt_dec_unit_constraints", 5, 30, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"A decidable propositional fragment has %d proposition letters and a conjunction fixes the values of %d of them. How many truth assignments satisfy the conjunction? (enter a number).",
			"Among %d proposition letters with %d values fixed, the remaining letters are free, giving %d satisfying assignments."),
		fam2("mt_dec_excluded_assignments", 6, 20, 1, 50, func(a, b int) int { return ipow(2, a) - b },
			"A theory on %d proposition letters excludes exactly %d truth assignments. How many complete assignments remain? (enter a number).",
			"On %d proposition letters the total number of assignments is a power of two, and removing %d leaves %d assignments."),
		fam2("mt_dec_proof_tree_leaves", 2, 6, 2, 6, func(a, b int) int { return ipow(a, b) },
			"A decision procedure searches a complete %d-ary proof tree of depth %d. How many leaves does it have? (enter a number).",
			"Branching by %d at each of %d levels gives %d leaves."),
	}},

	// ---------------------------------------------------------------
	// logic.proof_theory
	// ---------------------------------------------------------------
	{id: "logic.proof_theory.natural_deduction", label: "Natural deduction", families: [3]logicFamily{
		fam1("nd_proof_tree_nodes", 3, 120, func(a int) int { return 2*a - 1 },
			"A full binary natural deduction proof tree has %d assumption leaves. How many nodes does the whole tree have? (enter a number).",
			"For a full binary proof tree with %d leaves, the leaves plus the one fewer internal nodes give %d nodes in total."),
		fam2("nd_pending_assumptions", 8, 40, 2, 7, func(a, b int) int { return a - b },
			"A natural deduction proof starts with %d open assumptions and discharges %d of them through implication introductions. How many assumptions remain open? (enter a number).",
			"Starting from %d open assumptions and discharging %d leaves %d still open."),
		fam2("nd_rule_checks", 2, 10, 2, 8, func(a, b int) int { return b * ipow(2, a) },
			"A natural deduction rule is checked against all truth assignments to %d proposition letters and this is repeated for %d rules. How many truth-table checks are performed in total? (enter a number).",
			"Each of the %d letters produces a power-of-two set of rows, and testing %d rules gives %d checks in total."),
	}},
	{id: "logic.proof_theory.sequent_calculus", label: "Sequent calculus", families: [3]logicFamily{
		fam2("sc_sequent_exact_atoms", 2, 4, 5, 30, func(a, b int) int { return choose(b, a) * ipow(2, a) },
			"A sequent uses exactly %d of %d available atomic formulas, each placed on the left or right. How many distinct sequents are possible? (enter a number).",
			"Choose %d of the %d atoms and place each on one of two sides, giving %d sequents."),
		fam2("sc_proof_tree_leaves", 2, 5, 2, 6, func(a, b int) int { return ipow(a, b) },
			"A complete sequent-calculus proof tree has branching %d at every inference and height %d. How many leaves does it have? (enter a number).",
			"Branching by %d at each of %d levels gives %d leaves."),
		fam1("sc_cut_free_internal", 3, 120, func(a int) int { return a - 1 },
			"A cut-free sequent proof has a full binary tree with %d initial axiom leaves. How many inference steps does it contain? (enter a number).",
			"A full binary tree with %d leaves has one fewer internal inference nodes, giving %d inference steps."),
	}},
	{id: "logic.proof_theory.cut_elimination", label: "Cut elimination", families: [3]logicFamily{
		fam2("cut_elim_subformula_occurrences", 2, 25, 2, 12, func(a, b int) int { return a * b },
			"Cut elimination expands a formula with %d connectives into occurrences for %d subformulas per connective. How many subformula occurrences are tracked? (enter a number).",
			"The %d connectives together with %d tracked subformula occurrences each contribute to a total of %d occurrences."),
		fam2("cut_elim_remaining_leaves", 10, 80, 1, 8, func(a, b int) int { return a - b },
			"A proof tree has %d leaves, of which %d are cut leaves removed during cut elimination. How many leaves remain? (enter a number).",
			"From %d leaves, removing %d cut leaves leaves %d leaves."),
		fam1("cut_elim_nested_branches", 1, 15, func(a int) int { return ipow(2, a) },
			"Each nested binary cut elimination step doubles the current number of branches. Starting from a single branch and applying %d cuts, how many branches result? (enter a number).",
			"Doubling %d times from one branch gives %d branches."),
	}},
	{id: "logic.proof_theory.peano_axioms", label: "Peano axioms", families: [3]logicFamily{
		fam2("pa_successor_product", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"Peano arithmetic represents a and b by unary numerals S repeated %d and %d times. What natural number does their product denote? (enter a number).",
			"The product of the numerals for %d and %d is %d."),
		fam1("pa_induction_range", 5, 200, func(a int) int { return a + 1 },
			"A Peano induction proof establishes a property at 0 and preserves it under successor. How many numbers from 0 through %d satisfy the property? (enter a number).",
			"Including both 0 and %d gives %d numbers in the range."),
		fam2("pa_fragment_axioms", 2, 20, 2, 20, func(a, b int) int { return 5 + a*b },
			"A finite fragment of first-order PA has 5 basic axioms and one induction instance for each pair of %d predicates and %d formulas. How many axioms are in the fragment? (enter a number).",
			"The fragment combines the 5 basic axioms with %d times %d induction instances, giving %d axioms."),
	}},
	{id: "logic.proof_theory.representability", label: "Representability of recursive functions", families: [3]logicFamily{
		fam3("rep_linear_recurrence", 1, 20, 2, 15, 3, 40, func(a, b, c int) int { return a + b*c },
			"A recursive function satisfies f(0) = %d and f(n+1) = f(n) + %d. What is f(%d)? (enter a number).",
			"Starting from %d with increment %d, after %d steps the value is %d."),
		fam2("rep_bounded_tuples", 2, 5, 2, 10, func(a, b int) int { return ipow(b, a) },
			"A bounded search enumerates all tuples of length %d with entries from 0 through %d minus 1. How many candidate tuples are there? (enter a number).",
			"Each of the %d positions chooses one of %d values independently, giving %d tuples."),
		fam2("rep_beta_sequence", 2, 5, 2, 12, func(a, b int) int { return ipow(b, a) },
			"A beta-function encoding of a tuple of length %d uses moduli each with %d possible residue choices. How many residue sequences are possible? (enter a number).",
			"Each of the %d tuple entries chooses one of %d residues independently, giving %d sequences."),
	}},
	{id: "logic.proof_theory.godel_numbering", label: "Godel numbering and diagonalization", families: [3]logicFamily{
		fam3("gn_prime_triple", 1, 5, 1, 4, 1, 3, func(a, b, c int) int { return ipow(2, a) * ipow(3, b) * ipow(5, c) },
			"A Godel numbering assigns exponents %d, %d and %d to the primes 2, 3 and 5. What is the resulting code? (enter a number).",
			"The code is 2 to the %d times 3 to the %d times 5 to the %d, which equals %d."),
		fam3("gn_suffix_encodings", 1, 4, 6, 15, 2, 6, func(a, b, c int) int { return ipow(c, b-a) },
			"A Godel code fixes the first %d of %d symbol positions, and each remaining position has %d possible symbol codes. How many codes remain? (enter a number).",
			"After fixing %d positions out of %d, each of the remaining positions has %d choices, giving %d codes."),
		fam2("gn_binary_blocks", 2, 8, 1, 4, func(a, b int) int { return ipow(ipow(2, b), a) },
			"A Godel encoding uses %d symbol blocks, each a binary string of length %d. How many encodings are possible? (enter a number).",
			"Each of the %d blocks has 2 to the %d strings, and multiplying across blocks gives %d encodings."),
	}},
	{id: "logic.proof_theory.first_incompleteness", label: "Godel first incompleteness theorem", families: [3]logicFamily{
		fam2("g1_diagonal_pairs", 2, 30, 2, 20, func(a, b int) int { return a * b },
			"A diagonalization table has %d formulas and each formula has %d free slots for substitution. How many formula-slot pairs must be handled? (enter a number).",
			"Pairing each of the %d formulas with each of %d slots gives %d pairs."),
		fam2("g1_excluded_models", 6, 15, 1, 50, func(a, b int) int { return ipow(2, a) - b },
			"A consistent extension of arithmetic decides %d proposition letters and excludes %d truth assignments through its axioms. How many truth assignments remain? (enter a number).",
			"On %d letters the total number of assignments is a power of two, and excluding %d leaves %d assignments."),
		fam2("g1_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"A sentence in the language of arithmetic has %d binary connectives and %d quantifier nodes in its parse tree. How many nodes does the whole tree have? (enter a number).",
			"With %d binary connective nodes and %d quantifier nodes, adding one more atomic leaf per binary branch gives %d nodes."),
	}},
	{id: "logic.proof_theory.second_incompleteness", label: "Godel second incompleteness theorem", families: [3]logicFamily{
		fam2("g2_code_strings", 2, 8, 2, 8, func(a, b int) int { return ipow(b, a) },
			"A consistency sentence Con(T) is a string of length %d over an alphabet of %d symbols. How many candidate strings of that form exist? (enter a number).",
			"Each of the %d positions chooses one of %d symbols, giving %d candidate strings."),
		fam2("g2_derivability_checks", 2, 20, 2, 10, func(a, b int) int { return 3 * a * b },
			"Checking the Hilbert-Bernays derivability conditions for %d sentences requires 3 conditions per sentence, each verified in %d syntactic cases. How many checks are performed in total? (enter a number).",
			"The %d sentences and %d cases each require 3 conditions, giving %d checks in total."),
		fam2("g2_consistency_branches", 2, 6, 2, 6, func(a, b int) int { return ipow(a, b) },
			"A consistency derivation branches on %d cases at each of %d levels. How many terminal branches does it have? (enter a number).",
			"Branching by %d at each of %d levels gives %d terminal branches."),
	}},
	{id: "logic.proof_theory.tarski_undefinability", label: "Tarski undefinability theorem", families: [3]logicFamily{
		fam2("tarski_truth_candidates", 8, 40, 2, 6, func(a, b int) int { return choose(a, b) },
			"A truth predicate over a structure of %d elements would have to single out a definable subset of size %d. How many candidate subsets of that size are there? (enter a number).",
			"From the %d elements, choosing %d for a definable truth set gives %d candidate subsets."),
		fam2("tarski_diagonal_instances", 2, 30, 2, 20, func(a, b int) int { return a * b },
			"The diagonal construction produces one liar sentence for each of %d formulas and each of %d variables in a language. How many diagonal instances are generated? (enter a number).",
			"Pairing %d formulas with %d variables gives %d diagonal instances."),
		fam2("tarski_undefinable_subsets", 5, 12, 1, 20, func(a, b int) int { return ipow(2, a) - b },
			"A finite language has %d sentences, and %d subsets of its sentences are definable by a candidate formula. How many truth sets remain undefinable? (enter a number).",
			"For %d sentences there are a power-of-two number of truth sets, and subtracting %d definable sets leaves %d undefinable sets."),
	}},
	{id: "logic.proof_theory.lob_theorem", label: "Lob theorem", families: [3]logicFamily{
		fam2("lob_modal_formula_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"A modal formula in the language of provability logic has %d binary connectives and %d box modalities. How many nodes does its parse tree have? (enter a number).",
			"With %d binary connectives and %d box nodes, the full parse tree with one more atomic leaf per binary branch has %d nodes."),
		fam1("lob_gl_chain_pairs", 4, 80, func(a int) int { return choose(a, 2) },
			"A finite GL frame is a transitive chain of %d worlds. How many ordered pairs w R v does its accessibility relation contain? (enter a number).",
			"A transitive chain of %d worlds relates each earlier world to each later one, giving %d accessible pairs."),
		fam1("lob_modal_proof_tree", 3, 80, func(a int) int { return 2*a - 1 },
			"A full binary modal proof tree in GL has %d leaves. How many nodes does it have in total? (enter a number).",
			"With %d leaves in a full binary tree, the total node count including the one fewer internal nodes is %d."),
	}},

	// ---------------------------------------------------------------
	// logic.set_theory
	// ---------------------------------------------------------------
	{id: "logic.set_theory.zfc_axioms", label: "ZFC axioms", families: [3]logicFamily{
		fam2("zfc_cartesian_product", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"The Axiom of Pairing builds ordered pairs. If set A has %d elements and set B has %d elements, how many elements does A times B have? (enter a number).",
			"Each of the %d elements of A pairs with each of the %d elements of B, giving %d ordered pairs."),
		fam2("zfc_replacement_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"A Replacement instance chooses for each of %d domain elements an image in a %d-element codomain. How many functions can witness the replacement on the whole domain? (enter a number).",
			"Each of the %d domain elements chooses one of %d images, giving %d functions."),
		fam3("zfc_union_size", 4, 30, 4, 30, 1, 3, func(a, b, c int) int { return a + b - c },
			"Sets A and B have %d and %d elements with an intersection of %d elements. What is the size of their union? (enter a number).",
			"The union size is %d plus %d minus %d, which equals %d."),
	}},
	{id: "logic.set_theory.ordinals", label: "Ordinals and well-ordering", families: [3]logicFamily{
		fam2("ordinal_finite_add", 2, 60, 1, 60, func(a, b int) int { return a + b },
			"Using von Neumann ordinals, what is the ordinal sum of the finite ordinals %d and %d? (enter a number).",
			"On finite ordinals ordinal addition agrees with ordinary addition, so %d plus %d equals %d."),
		fam1("ordinal_successor_elements", 2, 100, func(a int) int { return a + 1 },
			"How many elements does the successor ordinal of the finite ordinal %d contain? (enter a number).",
			"Adding the new greatest element to the %d elements of the finite ordinal gives %d elements."),
		fam2("ordinal_block_sum", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"The ordinal sum places %d consecutive finite blocks of size %d in a row. What finite ordinal is the order type? (enter a number).",
			"The order type of %d blocks of size %d is their product, which equals %d."),
	}},
	{id: "logic.set_theory.transfinite_induction", label: "Transfinite induction and recursion", families: [3]logicFamily{
		fam2("ti_proof_obligations", 3, 30, 1, 10, func(a, b int) int { return a + b + 1 },
			"A transfinite induction proof has %d successor steps and %d limit steps in addition to its base case. How many distinct proof obligations are there? (enter a number).",
			"Adding the %d successor steps and %d limit steps plus one base case gives %d obligations."),
		fam3("ti_recursion_values", 1, 30, 2, 20, 3, 40, func(a, b, c int) int { return a + b*c },
			"A transfinite recursion on finite ordinals sets f(0) = %d and f(n+1) = f(n) + %d. What is f(%d)? (enter a number).",
			"Starting from %d with increment %d, after %d steps the value is %d."),
		fam1("ti_order_comparisons", 4, 80, func(a int) int { return choose(a, 2) },
			"A well-ordered set has %d elements. How many ordered pairs x < y exist among distinct elements? (enter a number).",
			"Choosing two distinct elements from %d fixes one strict comparison x < y, giving %d pairs."),
	}},
	{id: "logic.set_theory.cardinals", label: "Cardinal arithmetic of sets", families: [3]logicFamily{
		fam2("card_product_size", 2, 50, 2, 50, func(a, b int) int { return a * b },
			"Finite sets A and B have cardinalities %d and %d. What is the cardinality of their Cartesian product? (enter a number).",
			"The product cardinality is %d times %d, which equals %d."),
		fam3("card_union_size", 4, 50, 4, 50, 1, 3, func(a, b, c int) int { return a + b - c },
			"Finite sets A and B have sizes %d and %d with intersection size %d. What is the cardinality of their union? (enter a number).",
			"Inclusion-exclusion gives %d plus %d minus %d, which equals %d."),
		fam2("card_function_space", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"How many functions are there from an %d-element set to a %d-element set? (enter a number).",
			"Each of the %d inputs chooses one of %d outputs, giving %d functions."),
	}},
	{id: "logic.set_theory.cofinality", label: "Cofinality and regular cardinals", families: [3]logicFamily{
		fam1("cof_cofinal_subsets", 4, 35, func(a int) int { return ipow(2, a-1) },
			"A finite linear order has %d elements. How many subsets are cofinal in it? (enter a number).",
			"A cofinal subset of a finite order with %d elements must contain its maximum, so the other elements are free and there are %d cofinal subsets."),
		fam2("cof_finite_sequences", 2, 5, 5, 50, func(a, b int) int { return choose(b-1, a-1) },
			"A strictly increasing sequence of length %d ends at the maximum of a finite order with %d elements. How many such sequences are there? (enter a number).",
			"With %d sequence positions including the fixed maximum, choosing the other positions from the %d-element order in increasing order gives %d sequences."),
		fam2("cof_order_maps", 2, 6, 6, 60, func(a, b int) int { return choose(b, a) },
			"A strictly increasing map goes from a chain of length %d into a finite chain of length %d. How many such maps are there? (enter a number).",
			"Choosing %d elements from the %d-element chain determines the increasing map, giving %d maps."),
	}},
	{id: "logic.set_theory.axiom_of_choice", label: "Axiom of choice and equivalents", families: [3]logicFamily{
		fam2("ac_choice_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"A finite family has %d nonempty sets each of size %d. How many choice functions select one element from each set? (enter a number).",
			"Each of the %d sets contributes %d independent choices, giving %d choice functions."),
		fam1("ac_strict_subset_pairs", 2, 25, func(a int) int { return ipow(3, a) - ipow(2, a) },
			"For an %d-element set, how many ordered pairs (A,B) of subsets satisfy A strictly contained in B? (enter a number).",
			"Each element has three membership patterns for an %d-element set and the two equal-subset patterns are excluded, giving %d pairs."),
		fam2("ac_transversals", 2, 5, 5, 30, func(a, b int) int { return falling(b, a) },
			"A family has %d sets each of size %d. How many ordered systems of distinct representatives can be chosen? (enter a number).",
			"Choose distinct representatives for the %d sets from %d available elements in order, giving %d ordered transversals."),
	}},
	{id: "logic.set_theory.continuum_hypothesis", label: "Continuum hypothesis", families: [3]logicFamily{
		fam2("ch_subset_tuples", 2, 10, 2, 5, func(a, b int) int { return ipow(2, a*b) },
			"A set has %d elements and we choose an ordered tuple of %d subsets of it. How many such tuples of subsets are there? (enter a number).",
			"Each of the %d elements has independent membership in %d subsets, giving %d tuples."),
		fam2("ch_subset_at_most", 6, 50, 1, 5, func(a, b int) int { return sumBinom(a, b) },
			"A set has %d elements. How many subsets have size at most %d? (enter a number).",
			"Among the %d elements, summing the subset counts of size at most %d gives %d subsets."),
		fam1("ch_nontrivial_subsets", 3, 30, func(a int) int { return ipow(2, a) - 2 },
			"A set has %d elements. How many subsets are neither empty nor the whole set? (enter a number).",
			"The %d-element set has a power-of-two number of subsets, and removing the empty set and the whole set leaves %d."),
	}},
	{id: "logic.set_theory.constructible", label: "Constructible universe L", families: [3]logicFamily{
		fam2("L_stage_pairs", 5, 50, 2, 30, func(a, b int) int { return a * b },
			"A constructible level has %d elements and %d formulas are used to define subsets over it. How many formula-element pairs are checked? (enter a number).",
			"Pairing each of the %d elements with each of %d formulas gives %d pairs."),
		fam1("L_ordered_pairs", 2, 100, func(a int) int { return a * a },
			"A constructible stage contains %d elements and is closed under ordered pairing. How many ordered pairs of elements does it contain at most? (enter a number).",
			"An element set of size %d gives one ordered pair for every ordered choice of two elements, totalling %d pairs."),
		fam1("L_ordinal_levels", 2, 100, func(a int) int { return a + 1 },
			"How many constructible levels from stage 0 through finite stage %d are there? (enter a number).",
			"Counting stage 0 together with the %d later successor stages gives %d levels."),
	}},
	{id: "logic.set_theory.forcing", label: "Forcing and generic extensions", families: [3]logicFamily{
		fam1("forcing_chain_downsets", 3, 100, func(a int) int { return a + 1 },
			"A linear forcing order has %d conditions. How many downward-closed subsets does it have? (enter a number).",
			"A downward-closed subset of the %d-condition chain is an initial segment, and including the empty subset gives %d choices."),
		fam2("forcing_grid_antichains", 2, 20, 2, 20, func(a, b int) int { return choose(a+b, a) },
			"A forcing poset is the product of a chain of length %d and a chain of length %d. How many antichains does the product poset have? (enter a number).",
			"Order ideals in the product of a %d-chain and a %d-chain correspond to lattice paths, and there are %d of them, each determined by its antichain of maximal elements."),
		fam1("forcing_bit_conditions", 2, 30, func(a int) int { return ipow(2, a) },
			"Finite forcing conditions for a Cohen real are binary strings of length %d. How many conditions are there? (enter a number).",
			"Each of the %d positions is 0 or 1, giving %d binary conditions."),
	}},
	{id: "logic.set_theory.independence_ch", label: "Independence of the continuum hypothesis", families: [3]logicFamily{
		fam2("ind_truth_patterns", 5, 30, 1, 4, func(a, b int) int { return ipow(2, a-b) },
			"There are %d independent set-theoretic statements and %d of them have fixed truth values. How many complete truth patterns remain? (enter a number).",
			"Among %d statements with %d fixed, the remaining truth values are free, giving %d complete truth patterns."),
		fam1("ind_cohen_conditions", 2, 16, func(a int) int { return ipow(3, a) },
			"A finite Cohen condition specifies 0, 1 or undefined for each of %d coordinates. How many conditions are there? (enter a number).",
			"Each of the %d coordinates has 3 possible states, giving %d conditions."),
		fam2("ind_intermediate_subsets", 8, 50, 2, 6, func(a, b int) int { return choose(a, b) },
			"In a finite model of cardinal forcing, a set has %d elements. How many subsets of size %d could witness an intermediate cardinal? (enter a number).",
			"From the %d elements, choosing %d gives %d subsets."),
	}},

	// ---------------------------------------------------------------
	// logic.computability_types
	// ---------------------------------------------------------------
	{id: "logic.computability_types.recursive_functions", label: "Recursive and computable functions", families: [3]logicFamily{
		fam3("rec_exponential_recurrence", 1, 10, 2, 5, 2, 8, func(a, b, c int) int { return a * ipow(b, c) },
			"A primitive recursive function satisfies f(0) = %d and f(n+1) = f(n) times %d. What is f(%d)? (enter a number).",
			"Multiplying the initial value %d by %d for %d steps gives %d."),
		fam2("rec_bounded_tuples", 2, 5, 2, 15, func(a, b int) int { return ipow(b, a) },
			"A bounded search enumerates all tuples of length %d with entries from a %d-element set. How many candidate tuples are there? (enter a number).",
			"Each of the %d positions chooses one of %d entries, giving %d tuples."),
		fam2("rec_nested_loops", 2, 6, 2, 20, func(a, b int) int { return ipow(b, a) },
			"A recursive procedure has %d nested loops, each running %d iterations. How many iterations are performed in total? (enter a number).",
			"Each of the %d loop levels runs %d iterations, giving %d total iterations."),
	}},
	{id: "logic.computability_types.turing_machines", label: "Turing machines and computability", families: [3]logicFamily{
		fam3("tm_configurations", 3, 12, 2, 4, 2, 5, func(a, b, c int) int { return c * a * ipow(b, a) },
			"A Turing machine has %d cells, a tape alphabet of %d symbols and %d states. How many configurations are there in a fixed head window? (enter a number).",
			"With %d cells, %d tape symbols and %d states, the state, head and tape choices multiply to %d configurations."),
		fam2("tm_transition_choices", 2, 20, 2, 10, func(a, b int) int { return 2 * a * b },
			"A Turing machine has %d states and a tape alphabet of %d symbols. For a single state-symbol entry, how many possible transitions (next state, written symbol and direction) are there? (enter a number).",
			"Choosing a next state among %d, a written symbol among %d and one of two directions gives %d transitions."),
		fam2("tm_branching_tree", 2, 5, 2, 8, func(a, b int) int { return ipow(a, b) },
			"A nondeterministic Turing machine has at most %d successors per configuration and runs for depth %d. How many leaves does its computation tree have? (enter a number).",
			"Branching by %d at each of %d levels gives %d leaves."),
	}},
	{id: "logic.computability_types.halting_problem", label: "Halting problem undecidability", families: [3]logicFamily{
		fam1("halt_diagonal_offdiag", 3, 60, func(a int) int { return a * (a - 1) },
			"A square halting table for %d programs has one entry for each program-input pair. How many off-diagonal entries are there? (enter a number).",
			"The %d diagonal entries are excluded from the full square, leaving %d off-diagonal entries."),
		fam2("halt_program_strings", 2, 10, 2, 6, func(a, b int) int { return ipow(b, a) },
			"Programs in a fixed-length enumeration are strings of length %d over an alphabet of %d symbols. How many programs are there? (enter a number).",
			"Each of the %d positions chooses one of %d symbols, giving %d programs."),
		fam2("halt_bounded_steps", 2, 50, 2, 100, func(a, b int) int { return a * b },
			"A bounded halting simulator runs each of %d programs for %d steps. How many simulated steps are performed in total? (enter a number).",
			"Simulating %d programs for %d steps each performs %d steps in total."),
	}},
	{id: "logic.computability_types.rice_theorem", label: "Rice theorem", families: [3]logicFamily{
		fam2("rice_behavior_properties", 10, 40, 2, 15, func(a, b int) int { return ipow(2, b) },
			"Among %d programs there are %d distinct extensional behavior classes. How many extensional properties (unions of classes) are there? (enter a number).",
			"The %d programs fall into %d behavior classes, and choosing which classes belong to a property gives %d extensional properties."),
		fam1("rice_pair_checks", 5, 80, func(a int) int { return choose(a, 2) },
			"A finite set of %d programs is checked pairwise for extensional equivalence. How many unordered pairs are checked? (enter a number).",
			"Choosing two programs from the %d programs gives %d unordered pairs."),
		fam1("rice_nontrivial_subset_properties", 3, 30, func(a int) int { return ipow(2, a) - 2 },
			"There are %d programs in a finite universe. How many nontrivial subsets of programs are there? (enter a number).",
			"The %d programs have a power-of-two number of subsets, and excluding the empty subset and the full subset leaves %d nontrivial subsets."),
	}},
	{id: "logic.computability_types.turing_degrees", label: "Turing degrees", families: [3]logicFamily{
		fam2("tdeg_subset_tuples", 2, 10, 2, 5, func(a, b int) int { return ipow(2, a*b) },
			"A finite analogue of Turing degrees uses subsets of an %d-element set. How many ordered %d-tuples of subsets are there? (enter a number).",
			"Each of the %d elements has an independent in-or-out choice for each of %d subsets, giving %d tuples."),
		fam2("tdeg_reduction_functions", 2, 8, 2, 15, func(a, b int) int { return ipow(b, a) },
			"A computable reduction maps an %d-element set of programs to an %d-element set of indices. How many functions could serve as reductions? (enter a number).",
			"Each of the %d domain elements chooses one of %d indices, giving %d reduction functions."),
		fam1("tdeg_incomparable_pairs", 5, 80, func(a int) int { return choose(a, 2) },
			"A finite degree structure has %d pairwise incomparable degrees. How many unordered pairs can be compared? (enter a number).",
			"Choosing two of the %d degrees gives %d unordered pairs."),
	}},
	{id: "logic.computability_types.arithmetical_hierarchy", label: "Arithmetical hierarchy", families: [3]logicFamily{
		fam2("ah_quantifier_variables", 1, 10, 1, 12, func(a, b int) int { return a * b },
			"A prenex formula has %d quantifier blocks, each containing %d variables. How many variables occur in its prefix? (enter a number).",
			"Multiplying %d blocks by %d variables per block gives %d prefix variables."),
		fam2("ah_alternation_prefixes", 8, 20, 1, 6, func(a, b int) int { return 2 * choose(a-1, b) },
			"How many quantifier prefix strings of length %d over exists and forall have exactly %d alternations? (enter a number).",
			"A prefix of length %d has two choices for its first quantifier and %d alternation positions among its gaps, giving %d prefixes."),
		fam2("ah_bounded_search_steps", 2, 30, 2, 100, func(a, b int) int { return a * (b + 1) },
			"A bounded existential search tests each of %d inputs against all values from 0 through %d. How many candidate checks are performed? (enter a number).",
			"Each of the %d inputs tests %d plus 1 values, giving %d checks in total."),
	}},
	{id: "logic.computability_types.lambda_untyped", label: "Untyped lambda calculus", families: [3]logicFamily{
		fam2("lam_tree_nodes", 2, 20, 1, 15, func(a, b int) int { return 2*a + b + 1 },
			"An untyped lambda term has %d binary application nodes and %d abstraction nodes. How many nodes does its syntax tree have? (enter a number).",
			"With %d application nodes and %d abstraction nodes, the application tree contributes one more variable leaf than application nodes, giving %d nodes in total."),
		fam2("lam_church_exponent", 2, 8, 2, 6, func(a, b int) int { return ipow(a, b) },
			"In Church numerals, applying the exponential term to numeral %d and numeral %d produces the numeral for which natural number? (enter a number).",
			"Church exponentiation of base %d to exponent %d yields %d."),
		fam2("lam_substitution_occurrences", 2, 20, 2, 20, func(a, b int) int { return a * b },
			"A lambda term contains %d free occurrences of a variable x and a term with %d variable occurrences is substituted for x. How many variable occurrences appear at the substituted sites? (enter a number).",
			"Replacing each of the %d occurrences by a copy of the term with %d variable occurrences produces %d variable occurrences."),
	}},
	{id: "logic.computability_types.lambda_typed", label: "Simply typed lambda calculus", families: [3]logicFamily{
		fam2("ltyped_function_inhabitants", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"A finite type A has %d inhabitants and type B has %d inhabitants. How many inhabitants does the function type A to B have? (enter a number).",
			"Each of the %d inputs in A chooses one of %d outputs in B, giving %d functions."),
		fam2("ltyped_product_inhabitants", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"A product type A times B has components with %d and %d inhabitants. How many inhabitants does the product type have? (enter a number).",
			"An inhabitant of the product is a pair with %d choices for A and %d for B, giving %d inhabitants."),
		fam2("ltyped_tree_nodes", 1, 15, 1, 12, func(a, b int) int { return 2*a + b + 1 },
			"A simply typed lambda term has %d application nodes and %d abstraction nodes. How many nodes does its syntax tree have? (enter a number).",
			"With %d application nodes and %d abstraction nodes, the syntax tree has one more variable leaf than application nodes, giving %d nodes in total."),
	}},
	{id: "logic.computability_types.curry_howard", label: "Curry-Howard correspondence", families: [3]logicFamily{
		fam2("ch_proof_tree_nodes", 1, 30, 1, 20, func(a, b int) int { return 2*a + b + 1 },
			"Under Curry-Howard, a proof term has %d application nodes and %d abstraction nodes. How many nodes does its syntax tree have? (enter a number).",
			"With %d application nodes and %d abstraction nodes, the application tree contributes one more variable leaf per application count, giving %d nodes in total."),
		fam2("ch_function_proofs", 2, 7, 2, 12, func(a, b int) int { return ipow(b, a) },
			"Type A has %d proof terms and type B has %d proof terms. Under Curry-Howard, how many proof terms inhabit the implication A to B? (enter a number).",
			"A proof of A to B maps each of the %d proofs of A to one of %d proofs of B, giving %d proof terms."),
		fam2("ch_disjunction_proofs", 2, 50, 2, 50, func(a, b int) int { return a + b },
			"Type A has %d proof terms and type B has %d proof terms. Under Curry-Howard, how many proof terms inhabit the disjunction A or B? (enter a number).",
			"A proof of the disjunction is tagged with either one of the %d proofs of A or one of the %d proofs of B, giving %d proof terms."),
	}},
	{id: "logic.computability_types.dependent_types", label: "Dependent types and proof assistants", families: [3]logicFamily{
		fam2("dep_vector_count", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"A dependent vector type has length %d and entries from an alphabet of size %d. How many vectors does it contain? (enter a number).",
			"A vector of length %d has that many independent positions each choosing one of %d entries, giving %d vectors."),
		fam2("dep_sigma_count", 2, 30, 2, 30, func(a, b int) int { return a * b },
			"A dependent pair type has a base type with %d elements and each fiber has %d elements. How many dependent pairs are there? (enter a number).",
			"Choosing the base element (%d choices) and then the fiber element (%d choices) gives %d dependent pairs."),
		fam2("dep_pi_count", 2, 8, 2, 12, func(a, b int) int { return ipow(b, a) },
			"A dependent function type Pi has %d base elements and each fiber has %d elements. How many dependent functions are there? (enter a number).",
			"Each of the %d base elements chooses one of %d fiber elements independently, giving %d dependent functions."),
	}},
}

// Register binds all 50 logic generators to reg.
func Register(reg *generator.Registry) {
	for i := range logicConcepts {
		g := &logicConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *logicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	f := g.families[kp-1]
	vals := [3]int{}
	for i := 0; i < f.params; i++ {
		vals[i] = limit(f.ranges[i][0], f.ranges[i][1])
	}
	ans := f.formula(vals[0], vals[1], vals[2])
	var question, explanation string
	switch f.params {
	case 1:
		question = fmt.Sprintf(f.question, vals[0])
		explanation = fmt.Sprintf(f.explanation, vals[0], ans)
	case 2:
		question = fmt.Sprintf(f.question, vals[0], vals[1])
		explanation = fmt.Sprintf(f.explanation, vals[0], vals[1], ans)
	case 3:
		question = fmt.Sprintf(f.question, vals[0], vals[1], vals[2])
		explanation = fmt.Sprintf(f.explanation, vals[0], vals[1], vals[2], ans)
	}
	facts := map[string]string{
		"concept": g.id,
		"kp":      strconv.Itoa(kp),
		"kind":    f.kind,
		"answer":  strconv.Itoa(ans),
	}
	keys := [3]string{"a", "b", "c"}
	for i := 0; i < f.params; i++ {
		facts[keys[i]] = strconv.Itoa(vals[i])
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(ans),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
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

func catalan(n int) int {
	if n < 0 {
		return 0
	}
	return choose(2*n, n) / (n + 1)
}

func sumBinom(n, k int) int {
	out := 0
	for i := 0; i <= k && i <= n; i++ {
		out += choose(n, i)
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func countCongruence(mod, res, n int) int {
	first := res
	if res == 0 {
		first = mod
	}
	if first > n || mod <= 0 {
		return 0
	}
	return (n-first)/mod + 1
}
