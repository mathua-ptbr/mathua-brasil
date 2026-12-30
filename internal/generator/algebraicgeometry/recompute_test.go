package algebraicgeometry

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

var algGeomIDs = []string{
	"ag.affine.variety",
	"ag.affine.zariski",
	"ag.affine.coordinate_ring",
	"ag.affine.nullstellensatz",
	"ag.affine.irreducible",
	"ag.affine.morphisms",
	"ag.affine.hypersurface",
	"ag.affine.linear_variety",
	"ag.affine.vanishing_ideal",
	"ag.affine.groebner_geometry",
	"ag.projective.space",
	"ag.projective.charts",
	"ag.projective.projective_subspaces",
	"ag.projective.homogeneous_ideal",
	"ag.projective.projective_variety",
	"ag.projective.homogenization",
	"ag.projective.bezout",
	"ag.projective.segre",
	"ag.projective.veronese",
	"ag.projective.quadrics",
	"ag.local_geometry.function_field",
	"ag.local_geometry.rational_map",
	"ag.local_geometry.blowup",
	"ag.local_geometry.dimension",
	"ag.local_geometry.tangent_space",
	"ag.local_geometry.smooth",
	"ag.local_geometry.local_ring",
	"ag.local_geometry.multiplicity",
	"ag.local_geometry.normalization",
	"ag.local_geometry.singular_locus",
	"ag.curves.curve",
	"ag.curves.valuations",
	"ag.curves.weil_divisor",
	"ag.curves.cartier_divisor",
	"ag.curves.linear_equivalence",
	"ag.curves.genus",
	"ag.curves.riemann_roch",
	"ag.curves.elliptic",
	"ag.curves.differentials",
	"ag.curves.singular_curve",
	"ag.sheaves_schemes.presheaf",
	"ag.sheaves_schemes.sheaf",
	"ag.sheaves_schemes.stalks",
	"ag.sheaves_schemes.sheafification",
	"ag.sheaves_schemes.ringed_space",
	"ag.sheaves_schemes.spec",
	"ag.sheaves_schemes.scheme",
	"ag.sheaves_schemes.fiber_product",
	"ag.sheaves_schemes.coherent_sheaves",
	"ag.sheaves_schemes.sheaf_cohomology",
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

func recomputeAlgGeom(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int {
		if _, ok := facts[k]; !ok {
			return 0
		}
		return factInt(t, facts, k)
	}
	switch kind {
	case "ag_affine_variety_monomials_leq":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_affine_variety_hyperplane_points_fq":
		return refPow(get("a"), get("b")-1)
	case "ag_affine_variety_two_equations_points_fq":
		return refPow(get("a"), get("b")-2)
	case "ag_affine_zariski_closed_subsets_finite_line":
		return refPow(2, get("a"))
	case "ag_affine_zariski_principal_open_line":
		return get("a") - get("b")
	case "ag_affine_zariski_affine_space_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_affine_coordinate_ring_zero_dimensional_basis":
		return get("a") * get("b")
	case "ag_affine_coordinate_ring_bounded_degree_monomials":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_affine_coordinate_ring_linear_quotient_points_fq":
		return refPow(get("a"), get("b")-1)
	case "ag_affine_nullstellensatz_vanishing_conditions_dim":
		return get("a") + 1 - get("b")
	case "ag_affine_nullstellensatz_common_zero_hyperplane":
		return refPow(get("a"), get("b")-1)
	case "ag_affine_nullstellensatz_radical_graded_monomials":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_affine_irreducible_line_arrangement_components":
		return get("a")
	case "ag_affine_irreducible_complete_intersection_dimension":
		return get("a") - get("b")
	case "ag_affine_irreducible_homogeneous_piece_monomials":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_affine_morphisms_polynomial_map_families_fq":
		return refPow(get("a"), get("b")+1)
	case "ag_affine_morphisms_composition_degree":
		return get("a") * get("b")
	case "ag_affine_morphisms_domain_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_affine_hypersurface_hypersurface_dimension":
		return get("a") - get("b")
	case "ag_affine_hypersurface_two_axes_points_fq":
		return 2*get("a") - 1
	case "ag_affine_hypersurface_degree_bound_monomials":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_affine_linear_variety_solution_dimension":
		return get("a") - get("b")
	case "ag_affine_linear_variety_hyperplane_points_fq":
		return refPow(get("a"), get("b")-1)
	case "ag_affine_linear_variety_codimension_two_points_fq":
		return refPow(get("a"), get("b")-2)
	case "ag_affine_vanishing_ideal_interpolation_kernel_dim":
		return get("a") + 1 - get("b")
	case "ag_affine_vanishing_ideal_standard_monomial_dim":
		return get("a") * get("b")
	case "ag_affine_vanishing_ideal_degree_filtered_monomials":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_affine_groebner_geometry_standard_monomials_dim":
		return get("a") * get("b")
	case "ag_affine_groebner_geometry_normal_forms_exact_degree":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_affine_groebner_geometry_initial_degree_monomials":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_projective_space_projective_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_space_affine_chart_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_projective_space_complement_of_divisor_points":
		return get("a") - get("b")
	case "ag_projective_charts_chart_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_projective_charts_glued_projective_points":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_charts_chart_hyperplane_points":
		return refPow(get("a"), get("b")-1)
	case "ag_projective_projective_subspaces_subspace_dimension":
		return get("a") - get("b")
	case "ag_projective_projective_subspaces_subspace_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_projective_subspaces_incidence_affine_points":
		return refPow(get("a"), get("b")-2)
	case "ag_projective_homogeneous_ideal_graded_piece_monomials":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_projective_homogeneous_ideal_homogeneous_quotient_dim":
		return get("a") * get("b")
	case "ag_projective_homogeneous_ideal_homogeneous_filtered_monomials":
		return refChoose(get("a")+get("b"), get("b"))
	case "ag_projective_projective_variety_projective_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_projective_variety_projective_line_open":
		return get("a") + 1 - get("b")
	case "ag_projective_projective_variety_hyperplane_section_points":
		return refPow(get("a"), get("b")-1)
	case "ag_projective_homogenization_homogenized_monomials":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_projective_homogenization_homogenized_ambient_points":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_homogenization_dehomogenized_line_roots":
		return get("a") - get("b")
	case "ag_projective_bezout_intersection_multiplicity_total":
		return get("a") * get("b")
	case "ag_projective_bezout_affine_points_after_infinity":
		return get("a")*get("b") - get("c")
	case "ag_projective_bezout_ambient_projective_points":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_segre_ambient_dimension":
		return (get("a")+1)*(get("b")+1) - 1
	case "ag_projective_segre_image_dimension":
		return get("a") + get("b")
	case "ag_projective_segre_chart_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_projective_veronese_ambient_dimension":
		return refChoose(get("a")+get("b"), get("b")) - 1
	case "ag_projective_veronese_number_of_degree_monomials":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_projective_veronese_veronese_source_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_projective_quadrics_quadratic_monomials":
		return get("a") * (get("a") + 1) / 2
	case "ag_projective_quadrics_projective_conic_points":
		return get("a") + 1
	case "ag_projective_quadrics_quadric_complete_intersection_dim":
		return get("a") - get("b")
	case "ag_local_geometry_function_field_transcendence_degree":
		return get("a") - get("b")
	case "ag_local_geometry_function_field_monomial_field_coordinates":
		return refChoose(get("a")+get("b")-1, get("b"))
	case "ag_local_geometry_function_field_rational_function_constraints":
		return get("a") + 1 - get("b")
	case "ag_local_geometry_rational_map_composition_degree":
		return get("a") * get("b")
	case "ag_local_geometry_rational_map_polynomial_representatives_fq":
		return refPow(get("a"), get("b")+1)
	case "ag_local_geometry_rational_map_target_projective_points":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_local_geometry_blowup_standard_chart_count":
		return get("a")
	case "ag_local_geometry_blowup_exceptional_divisor_points_fq":
		return (refPow(get("b"), get("a")) - 1) / (get("b") - 1)
	case "ag_local_geometry_blowup_exceptional_line_points_fq":
		return get("a") + 1
	case "ag_local_geometry_dimension_complete_intersection_dim":
		return get("a") - get("b")
	case "ag_local_geometry_dimension_local_ring_dimension":
		return get("a")
	case "ag_local_geometry_dimension_hypersurface_codimension":
		return get("a") - get("b")
	case "ag_local_geometry_tangent_space_jacobian_rank_tangent_dim":
		return get("a") - get("b")
	case "ag_local_geometry_tangent_space_smooth_tangent_dimension":
		return get("a") - get("b")
	case "ag_local_geometry_tangent_space_embedding_dimension_local":
		return get("a")
	case "ag_local_geometry_smooth_ordinary_line_singularities":
		return get("a") * (get("a") - 1) / 2
	case "ag_local_geometry_smooth_singular_jacobian_codim":
		return get("a") - get("b")
	case "ag_local_geometry_smooth_node_axes_points_fq":
		return 2*get("a") - 1
	case "ag_local_geometry_local_ring_krull_dimension_smooth":
		return get("a")
	case "ag_local_geometry_local_ring_maximal_ideal_tangent_dim":
		return get("a") - get("b")
	case "ag_local_geometry_local_ring_vanishing_order_product":
		return get("a") + get("b")
	case "ag_local_geometry_multiplicity_branch_intersection_order":
		return get("a") + get("b")
	case "ag_local_geometry_multiplicity_bezout_local_total":
		return get("a") * get("b")
	case "ag_local_geometry_multiplicity_ordinary_multiple_point_local_order":
		return get("a")
	case "ag_local_geometry_normalization_branches_over_singularity":
		return get("a")
	case "ag_local_geometry_normalization_arithmetic_genus_plane":
		return (get("a") - 1) * (get("a") - 2) / 2
	case "ag_local_geometry_normalization_resolved_pair_intersections":
		return get("a") * (get("a") - 1) / 2
	case "ag_local_geometry_singular_locus_line_arrangement_singular_points":
		return get("a") * (get("a") - 1) / 2
	case "ag_local_geometry_singular_locus_tangent_dim_at_singularity":
		return get("a") - get("b")
	case "ag_local_geometry_singular_locus_singular_locus_codimension":
		return get("a") - get("b")
	case "ag_curves_curve_smooth_plane_curve_genus":
		return (get("a") - 1) * (get("a") - 2) / 2
	case "ag_curves_curve_projective_space_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_curves_curve_curve_intersection_degree":
		return get("a") * get("b")
	case "ag_curves_valuations_valuation_of_product":
		return get("a") + get("b")
	case "ag_curves_valuations_zero_order_total_two_points":
		return get("a") + get("b")
	case "ag_curves_valuations_valuation_branches":
		return get("a")
	case "ag_curves_weil_divisor_sections_weil_divisor_p1":
		return get("a") + 1
	case "ag_curves_weil_divisor_divisor_degree_three_points":
		return get("a") + get("b") + get("c")
	case "ag_curves_weil_divisor_divisor_order_product":
		return get("a") + get("b")
	case "ag_curves_cartier_divisor_line_bundle_degree_sum":
		return get("a") + get("b") + get("c")
	case "ag_curves_cartier_divisor_cartier_sections_p1":
		return get("a") + 1
	case "ag_curves_cartier_divisor_sections_direct_sum_line_bundles":
		return get("a") + get("b") + 2
	case "ag_curves_linear_equivalence_equivalent_divisor_degree":
		return get("a") + get("b") + get("c")
	case "ag_curves_linear_equivalence_linear_system_sections_p1":
		return get("a") + 1
	case "ag_curves_linear_equivalence_canonical_divisor_degree_curve":
		return 2*get("a") - 2
	case "ag_curves_genus_plane_curve_genus_formula":
		return (get("a") - 1) * (get("a") - 2) / 2
	case "ag_curves_genus_canonical_degree_from_genus":
		return 2*get("a") - 2
	case "ag_curves_genus_riemann_roch_large_divisor":
		return get("a") + get("b") + 1
	case "ag_curves_riemann_roch_riemann_roch_large_degree":
		return get("a") + get("b") + 1
	case "ag_curves_riemann_roch_canonical_degree_riemann_roch":
		return 2*get("a") - 2
	case "ag_curves_riemann_roch_riemann_roch_p1_dimension":
		return get("a") + 1
	case "ag_curves_elliptic_torsion_points_closed_field":
		return get("a") * get("a")
	case "ag_curves_elliptic_line_bundle_sections_elliptic":
		return get("a")
	case "ag_curves_elliptic_cubic_intersection_degree":
		return 3 * get("a")
	case "ag_curves_differentials_holomorphic_differential_dimension":
		return get("a")
	case "ag_curves_differentials_canonical_divisor_degree_curve":
		return 2*get("a") - 2
	case "ag_curves_differentials_sections_twisted_canonical":
		return get("a") + get("b") + 1
	case "ag_curves_singular_curve_geometric_genus_delta":
		return (get("a")-1)*(get("a")-2)/2 - get("b")
	case "ag_curves_singular_curve_singular_curve_line_arrangement":
		return get("a") * (get("a") - 1) / 2
	case "ag_curves_singular_curve_normalization_places_singular":
		return get("a")
	case "ag_sheaves_schemes_presheaf_discrete_presheaf_sections":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_presheaf_constant_presheaf_stalk_size":
		return get("a")
	case "ag_sheaves_schemes_presheaf_presheaf_assignment_families":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_sheaf_discrete_sheaf_global_sections":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_sheaf_gluing_compatible_sections":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_sheaf_fiber_product_rational_points":
		return get("a") * get("b")
	case "ag_sheaves_schemes_stalks_constant_stalk_size":
		return get("a")
	case "ag_sheaves_schemes_stalks_germ_order_product":
		return get("a") + get("b")
	case "ag_sheaves_schemes_stalks_local_ring_stalk_dimension":
		return get("a")
	case "ag_sheaves_schemes_sheafification_gluing_count_after_sheafification":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_sheafification_constant_stalk_after_sheafification":
		return get("a")
	case "ag_sheaves_schemes_sheafification_discrete_space_sections_after_sheafification":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_ringed_space_structure_sheaf_sections_disjoint":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_ringed_space_ringed_space_global_sections":
		return refPow(get("b"), get("a"))
	case "ag_sheaves_schemes_ringed_space_quotient_coordinate_dimension":
		return get("a") * get("b")
	case "ag_sheaves_schemes_spec_product_of_fields_points":
		return get("a")
	case "ag_sheaves_schemes_spec_affine_plane_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_sheaves_schemes_spec_spec_line_closed_subsets":
		return refPow(2, get("a"))
	case "ag_sheaves_schemes_scheme_affine_scheme_rational_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_sheaves_schemes_scheme_projective_scheme_points_fq":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_sheaves_schemes_scheme_scheme_chart_points_fq":
		return refPow(get("a"), get("b"))
	case "ag_sheaves_schemes_fiber_product_fiber_product_over_field":
		return get("a") * get("b")
	case "ag_sheaves_schemes_fiber_product_fiber_product_affine_plane":
		return refPow(get("a"), get("b"))
	case "ag_sheaves_schemes_fiber_product_fiber_product_projective_target":
		return (refPow(get("a"), get("b")+1) - 1) / (get("a") - 1)
	case "ag_sheaves_schemes_coherent_sheaves_direct_sum_global_sections":
		return get("a") + get("b") + 2
	case "ag_sheaves_schemes_coherent_sheaves_twisted_line_bundle_h0_p1":
		return get("a") + 1
	case "ag_sheaves_schemes_coherent_sheaves_coherent_quotient_basis_dim":
		return get("a") * get("b")
	case "ag_sheaves_schemes_sheaf_cohomology_h0_line_bundle_p1":
		return get("a") + 1
	case "ag_sheaves_schemes_sheaf_cohomology_h1_negative_twist_p1":
		return get("a") - 1
	case "ag_sheaves_schemes_sheaf_cohomology_h0_direct_sum_p1":
		return get("a") + get("b") + 2
	}
	t.Fatalf("unknown algebraic geometry kind %q", kind)
	return 0
}

var algGeomMetaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
}

func TestAlgGeomAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)
	reg := generator.NewRegistry()
	Register(reg)
	seenKinds := map[string]bool{}

	for _, id := range algGeomIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				if p.GradingType != "numeric" {
					t.Fatalf("%s kp%d: grading type %q", id, kp, p.GradingType)
				}
				if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" || strings.TrimSpace(p.Explanation) == "" {
					t.Fatalf("%s kp%d: empty question, answer or explanation", id, kp)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) || p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: bad metadata facts %v (answer %q)", id, kp, p.Facts, p.Answer)
				}
				seenKinds[p.Facts["kind"]] = true
				want := recomputeAlgGeom(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %d (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if algGeomMetaKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q missing from question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
				if !strings.Contains(p.Explanation, p.Answer) {
					t.Fatalf("%s kp%d (%s): explanation %q does not name answer %q", id, kp, p.Facts["kind"], p.Explanation, p.Answer)
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestAlgGeomStructureAndInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)
	if len(agConcepts) != 50 {
		t.Fatalf("expected 50 concepts, got %d", len(agConcepts))
	}
	kinds := map[string]bool{}
	for _, c := range agConcepts {
		if !strings.HasPrefix(c.id, "ag.") {
			t.Fatalf("concept id %q does not have the ag. prefix", c.id)
		}
		for kp, f := range c.families {
			if kinds[f.kind] {
				t.Fatalf("duplicate kind %q", f.kind)
			}
			kinds[f.kind] = true
			if len(f.operands) < 1 || len(f.operands) > 3 {
				t.Fatalf("%s kp%d: %d operands", c.id, kp+1, len(f.operands))
			}
			for _, op := range f.operands {
				if op.hi <= op.lo {
					t.Fatalf("%s kp%d: degenerate operand range %s", c.id, kp+1, op.name)
				}
			}
		}
	}
	if len(kinds) != 150 {
		t.Fatalf("expected 150 unique kinds, got %d", len(kinds))
	}

	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()

	for _, id := range algGeomIDs {
		var seeded [3]string
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, Seed: 4242, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d seeded: %v", id, kp, err)
			}
			seeded[kp-1] = p.Question
			if p.Facts["kind"] == "" {
				t.Fatalf("%s kp%d: missing kind fact", id, kp)
			}
			for _, op := range agConcepts[indexOfConcept(id)].families[kp-1].operands {
				v := factInt(t, p.Facts, op.name)
				if v < op.lo || v > op.hi {
					t.Fatalf("%s kp%d: operand %s=%d outside [%d,%d]", id, kp, op.name, v, op.lo, op.hi)
				}
			}
			ans := factInt(t, p.Facts, "answer")
			if ans < 0 {
				t.Fatalf("%s kp%d (%s): negative answer %d", id, kp, p.Facts["kind"], ans)
			}
			res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
			if !res.Correct {
				t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
			}
			if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
				t.Fatalf("%s kp%d: numeric grader accepted empty answer", id, kp)
			}
			wrong := strconv.Itoa(ans + 17)
			if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
				t.Fatalf("%s kp%d: numeric grader accepted wrong answer %q for %q", id, kp, wrong, p.Answer)
			}
			// Every family varies across draws under a fresh seed.
			seen := map[string]bool{}
			for draw := 0; draw < 20; draw++ {
				q, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d draw %d: %v", id, kp, draw, err)
				}
				seen[q.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 20 draws", id, kp, len(seen))
			}
		}
		if seeded[0] == seeded[1] || seeded[1] == seeded[2] || seeded[0] == seeded[2] {
			t.Fatalf("%s: same seeded question across ordinals", id)
		}
	}
}

func indexOfConcept(id string) int {
	for i := range agConcepts {
		if agConcepts[i].id == id {
			return i
		}
	}
	return -1
}

func TestAlgGeomQualityGateAndVarietyFloors(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261231)
	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})
	labels := map[string]string{}
	for _, c := range agConcepts {
		labels[c.id] = c.label
	}

	for _, id := range algGeomIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 5; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: quality-gated GenerateContext failed: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					QuestionID:   id + ":kp" + strconv.Itoa(kp) + ":" + strconv.Itoa(draw),
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "algebraic_geometry",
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

	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety_baseline.json: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety_baseline.json: %v", err)
	}
	reg.SetQualityGate(false)
	for _, id := range algGeomIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		minSeen := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{
					Difficulty: 0.2 + 0.8*rand.Float64(),
				})
				if err != nil {
					t.Fatalf("%s run %d draw %d: %v", id, run, draw, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < minSeen {
				minSeen = len(seen)
			}
		}
		if minSeen < floor*3/5 {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d below floor %d (required %d)", id, minSeen, floor, floor*3/5)
		}
	}
}

func TestAlgGeomHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270101)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
	oxfordRE := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	proseBraced := regexp.MustCompile(`[\^_]\{`)
	proseCmd := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmph := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)

	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range algGeomIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 5; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
					}
					if emojiRE.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji in %q", id, kp, field.name, field.text)
					}
					if loc := oxfordRE.FindStringIndex(field.text); loc != nil && strings.Contains(field.text[:loc[0]], ",") {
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
						for _, re := range []*regexp.Regexp{proseBraced, proseCmd, proseEmph} {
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
