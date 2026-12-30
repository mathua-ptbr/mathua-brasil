// Package differentialgeometry generates concept-specific problems for all
// 50 concepts (150 knowledge-point families) in Differential Geometry and Lie Theory.
// Every family computes an exact integer geometric quantity with explicit units,
// conventions, coordinate setting, validity assumptions and limiting cases in Facts.

package differentialgeometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type diffGeoGen struct {
	id, label string
	kinds     [3]string
}

var diffGeoConcepts = []diffGeoGen{
	{id: "diffgeo.manifolds.smooth_atlas", label: "Smooth atlases and transition maps", kinds: [3]string{"atlas_jacobian_entries", "atlas_det_composition", "atlas_overlap_pairs"}},
	{id: "diffgeo.manifolds.smooth_maps", label: "Smooth maps and diffeomorphisms", kinds: [3]string{"smoothmap_jacobian_entries", "smoothmap_affine_det", "smoothmap_circle_preimages"}},
	{id: "diffgeo.manifolds.tangent_map", label: "Tangent maps and differentials", kinds: [3]string{"tangentmap_jacobian_entries", "tangentmap_pushforward_norm_sq", "tangentmap_composition_trace"}},
	{id: "diffgeo.manifolds.immersions_submersions", label: "Immersions and submersions", kinds: [3]string{"immersion_submersion_fiber_dim", "immersion_kernel_dim", "immersion_normal_rank"}},
	{id: "diffgeo.manifolds.submanifolds", label: "Embedded submanifolds and level sets", kinds: [3]string{"submanifold_level_dim", "submanifold_sphere_dim", "submanifold_codim"}},
	{id: "diffgeo.manifolds.partitions_unity", label: "Smooth partitions of unity", kinds: [3]string{"partition_derivative_cancel", "partition_linear_weight_sum", "partition_product_bumps"}},
	{id: "diffgeo.manifolds.cotangent_bundle", label: "Cotangent bundle", kinds: [3]string{"cotangent_total_dim", "cotangent_pairing_value", "cotangent_wedge_dim"}},
	{id: "diffgeo.manifolds.tensor_forms", label: "Tensor bundles and differential forms", kinds: [3]string{"tensor_mixed_components", "form_space_dimension", "form_wedge_components"}},
	{id: "diffgeo.manifolds.lie_derivative", label: "Lie derivative and flows", kinds: [3]string{"liederivative_flow_translation", "liederivative_bracket_coefficient", "liederivative_function_directional"}},
	{id: "diffgeo.manifolds.frobenius", label: "Frobenius theorem and distributions", kinds: [3]string{"frobenius_bracket_pairs", "frobenius_normal_conditions", "frobenius_pfaffian_rank"}},
	{id: "diffgeo.riemannian.metric", label: "Riemannian metrics", kinds: [3]string{"metric_symmetric_components", "metric_diagonal_norm_sq", "metric_diagonal_det"}},
	{id: "diffgeo.riemannian.musical_iso", label: "Musical isomorphisms", kinds: [3]string{"musical_flat_sum_components", "musical_sharp_norm_sq", "musical_inner_product"}},
	{id: "diffgeo.riemannian.length_distance", label: "Length and distance", kinds: [3]string{"length_pythagorean_segment", "length_circle_pi_multiple", "distance_circle_shortest_arc"}},
	{id: "diffgeo.riemannian.levi_civita", label: "Levi-Civita connection", kinds: [3]string{"levicivita_polar_gamma_r", "levicivita_symbol_count", "levicivita_scaled_polar_gamma"}},
	{id: "diffgeo.riemannian.parallel_transport", label: "Parallel transport", kinds: [3]string{"parallel_transport_gauge_exponent", "parallel_transport_sphere_excess", "parallel_transport_curvature_area"}},
	{id: "diffgeo.riemannian.geodesics", label: "Geodesics on Riemannian manifolds", kinds: [3]string{"geodesic_sphere_semicircle_pi", "geodesic_angular_momentum", "geodesic_flat_torus_winding"}},
	{id: "diffgeo.riemannian.exponential_map", label: "Exponential map of a Riemannian manifold", kinds: [3]string{"expmap_flat_norm_sq", "expmap_sphere_chord_pi3", "expmap_sphere_injectivity_pi"}},
	{id: "diffgeo.riemannian.normal_coordinates", label: "Normal coordinates and Gauss lemma", kinds: [3]string{"normal_taylor_raw_count", "normal_squared_distance", "normal_metric_symmetry_constraints"}},
	{id: "diffgeo.riemannian.completeness", label: "Metric completeness of Riemannian manifolds", kinds: [3]string{"complete_sphere_period_pi", "complete_puncture_length", "complete_flat_torus_geodesic"}},
	{id: "diffgeo.riemannian.hopf_rinow", label: "Hopf-Rinow theorem", kinds: [3]string{"hopfrinow_sphere_diameter_pi", "hopfrinow_cut_radius_torus", "hopfrinow_distance_pyth"}},
	{id: "diffgeo.curvature.tensor", label: "Curvature tensor on a manifold", kinds: [3]string{"riemann_independent_components", "riemann_raw_components", "riemann_constant_curvature_scalar"}},
	{id: "diffgeo.curvature.sectional", label: "Sectional curvature", kinds: [3]string{"sectional_gram_ratio", "sectional_surface_principal_product", "sectional_sphere_inverse"}},
	{id: "diffgeo.curvature.ricci", label: "Ricci curvature", kinds: [3]string{"ricci_constant_unit_vector", "ricci_einstein_scalar", "ricci_sphere_scaled"}},
	{id: "diffgeo.curvature.scalar", label: "Scalar curvature", kinds: [3]string{"scalar_constant_curvature", "scalar_surface_curvature_double", "scalar_product_manifold"}},
	{id: "diffgeo.curvature.bianchi", label: "Bianchi identities", kinds: [3]string{"bianchi_cyclic_vector_sum", "bianchi_div_ricci_half", "bianchi_algebraic_dimension"}},
	{id: "diffgeo.curvature.jacobi", label: "Jacobi fields", kinds: [3]string{"jacobi_flat_linear_value", "jacobi_sphere_trig_component", "jacobi_conjugate_sphere_multiplicity"}},
	{id: "diffgeo.curvature.second_fundamental", label: "Second fundamental form", kinds: [3]string{"secondff_gauss_curvature", "secondff_twice_mean", "secondff_trace_general"}},
	{id: "diffgeo.curvature.minimal", label: "Minimal submanifolds and mean curvature", kinds: [3]string{"minimal_third_principal_sum", "minimal_gauss_curvature_negative", "minimal_second_ff_norm_sq"}},
	{id: "diffgeo.curvature.gauss_bonnet", label: "Gauss-Bonnet theorem", kinds: [3]string{"gaussbonnet_genus_boundary", "gaussbonnet_polygon_excess", "gaussbonnet_annulus_curvature"}},
	{id: "diffgeo.curvature.comparison", label: "Comparison theorems and Bonnet-Myers", kinds: [3]string{"comparison_myers_diameter", "comparison_volume_ratio", "comparison_sectional_conjugate_bound"}},
	{id: "diffgeo.bundles.vector_bundles", label: "Vector bundles", kinds: [3]string{"vectorbundle_total_dim", "vectorbundle_transition_entries", "vectorbundle_tensor_rank"}},
	{id: "diffgeo.bundles.sections_frames", label: "Sections and local frames", kinds: [3]string{"sections_derivative_count", "frames_matrix_entries", "frames_transition_det_diagonal"}},
	{id: "diffgeo.bundles.principal", label: "Principal G-bundles", kinds: [3]string{"principal_total_dim", "principal_orthogonal_fiber_dim", "principal_frame_total_dim"}},
	{id: "diffgeo.bundles.associated", label: "Associated bundles and representations", kinds: [3]string{"associated_total_dim", "associated_end_dim", "associated_tensor_rank"}},
	{id: "diffgeo.bundles.connection", label: "Ehresmann connections on principal bundles", kinds: [3]string{"connection_horizontal_dim", "connection_form_components", "connection_covariant_component"}},
	{id: "diffgeo.bundles.curvature_form", label: "Curvature forms on bundles", kinds: [3]string{"curvatureform_components", "curvatureform_abelian_d_coefficient", "curvatureform_flux_rectangle"}},
	{id: "diffgeo.bundles.holonomy", label: "Holonomy of connections", kinds: [3]string{"holonomy_cone_units", "holonomy_sphere_triangle_excess", "holonomy_full_gl_dimension"}},
	{id: "diffgeo.bundles.characteristic_classes", label: "Characteristic classes introduction", kinds: [3]string{"charclass_chern_degree", "charclass_pontryagin_degree", "charclass_chern_total_components"}},
	{id: "diffgeo.bundles.chern_classes", label: "Chern classes and Chern-Weil theory", kinds: [3]string{"chern_c1_sum", "chern_c2_pairs", "chern_top_product"}},
	{id: "diffgeo.bundles.euler_class", label: "Euler class and Gauss-Bonnet", kinds: [3]string{"euler_genus_closed", "euler_nonorientable_genus", "euler_genus_boundary"}},
	{id: "diffgeo.lie.matrix_groups", label: "Matrix Lie groups", kinds: [3]string{"matrixlie_so_dimension", "matrixlie_su_dimension", "matrixlie_gl_dimension"}},
	{id: "diffgeo.lie.groups", label: "Abstract Lie groups", kinds: [3]string{"liegroup_torus_product_dim", "liegroup_quotient_dim", "liegroup_su_center_order"}},
	{id: "diffgeo.lie.exponential_group", label: "Exponential map of a Lie group", kinds: [3]string{"lieexp_nilpotent_entry", "lieexp_diagonal_logdet", "lieexp_rotation_order"}},
	{id: "diffgeo.lie.homomorphisms", label: "Lie group homomorphisms and Lie functor", kinds: [3]string{"liehom_rank_nullity", "liehom_torus_matrix_entries", "liehom_circle_winding_kernel"}},
	{id: "diffgeo.lie.lies_theorems", label: "Lie's three theorems", kinds: [3]string{"liestheorems_quotient_dim", "liestheorems_extension_parameters", "liestheorems_structure_constants"}},
	{id: "diffgeo.lie.algebras", label: "Lie algebras and Lie bracket", kinds: [3]string{"liealgebras_so_dimension", "liealgebras_heisenberg_dimension", "liealgebras_jacobi_sum"}},
	{id: "diffgeo.lie.bch", label: "Baker-Campbell-Hausdorff formula", kinds: [3]string{"bch_scaled_central_coeff", "bch_third_order_coeff", "bch_nilpotency_terms"}},
	{id: "diffgeo.lie.adjoint", label: "Adjoint and coadjoint representations", kinds: [3]string{"adjoint_matrix_entries", "adjoint_su_dimension", "adjoint_heisenberg_kernel_dim"}},
	{id: "diffgeo.lie.killing_form", label: "Killing form and semisimple Lie algebras", kinds: [3]string{"killing_sl2_diag_value", "killing_su_coefficient", "killing_radical_rank"}},
	{id: "diffgeo.lie.root_systems", label: "Root systems and Cartan matrices", kinds: [3]string{"roots_a_n_count", "roots_b_n_count", "roots_cartan_matrix_entries"}},
}

func Register(reg *generator.Registry) {
	for i := range diffGeoConcepts {
		g := &diffGeoConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *diffGeoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	p := genFamily(kind, g.label, kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["kind"] = kind
	p.Facts["answer"] = p.Answer
	return p
}

type geoMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

func mk(kind, label string, kp int, question, answer, explanation string, meta geoMeta, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":            kind,
		"answer":          answer,
		"unit":            meta.unit,
		"dimension":       meta.dimension,
		"sign_convention": meta.signConvention,
		"coordinates":     meta.coordinates,
		"model_validity":  meta.modelValidity,
		"limiting_case":   meta.limitingCase,
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func rng(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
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
	if a == 0 {
		return 1
	}
	return a
}

func sphereTrig(A, B, k int) int {
	switch k {
	case 0:
		return A
	case 1:
		return B
	case 2:
		return -A
	default:
		return -B
	}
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

func pythPair() (int, int, int) {
	triples := [][2]int{{3, 4}, {5, 12}, {8, 15}, {7, 24}, {9, 40}, {20, 21}, {12, 35}, {11, 60}}
	t := triples[rand.Intn(len(triples))]
	m := rng(1, 120)
	a, b := t[0]*m, t[1]*m
	if rand.Intn(2) == 0 {
		a, b = b, a
	}
	h := 0
	if t[0] == 3 && t[1] == 4 {
		h = 5
	} else if t[0] == 5 && t[1] == 12 {
		h = 13
	} else if t[0] == 8 && t[1] == 15 {
		h = 17
	} else if t[0] == 7 && t[1] == 24 {
		h = 25
	} else if t[0] == 9 && t[1] == 40 {
		h = 41
	} else if t[0] == 20 && t[1] == 21 {
		h = 29
	} else if t[0] == 12 && t[1] == 35 {
		h = 37
	} else {
		h = 61
	}
	return a, b, h * m
}

func genFamily(kind, label string, kp int) generator.Problem {
	switch kind {
	case "atlas_jacobian_entries":
		n := rng(3, 180)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("On a smooth %d-dimensional manifold, a chart transition map is a smooth map between open subsets of the same coordinate space. Its Jacobian matrix at a point has %d rows and %d columns. How many entries does this Jacobian matrix have?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Jacobian of a transition map in dimension %d is a %d by %d matrix, so it has %d times %d entries. This gives %d.", n, n, n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "chart transition orientation is tracked by absolute Jacobian determinant", coordinates: "local coordinate charts on an n-manifold", modelValidity: "smooth finite atlas of an n-manifold with n >= 1", limitingCase: "flat Euclidean chart recovery as transition Jacobians become constant"},
			map[string]int{"n": n})
	case "atlas_det_composition":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Two successive chart transitions on a smooth manifold have Jacobian determinants %d and %d at corresponding overlap points. By the chain rule, what is the determinant of the composite transition Jacobian?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The determinant of a composition is the product of the determinants, so the composite determinant is %d times %d, which gives %d.", a, b, ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "chart transition orientation is tracked by absolute Jacobian determinant", coordinates: "local coordinate charts on an n-manifold", modelValidity: "smooth finite atlas of an n-manifold with n >= 1", limitingCase: "flat Euclidean chart recovery as transition Jacobians become constant"},
			map[string]int{"a": a, "b": b})
	case "atlas_overlap_pairs":
		n := rng(4, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A smooth atlas on a compact manifold consists of %d coordinate charts. A cocycle compatibility check is imposed on each unordered pair of distinct charts. How many unordered chart pairs must be checked?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The number of unordered pairs from %d charts is %d times %d minus one divided by two, which gives %d.", n, n, n, ans),
			geoMeta{unit: "pairs", dimension: "1", signConvention: "chart transition orientation is tracked by absolute Jacobian determinant", coordinates: "local coordinate charts on an n-manifold", modelValidity: "smooth finite atlas of an n-manifold with n >= 1", limitingCase: "flat Euclidean chart recovery as transition Jacobians become constant"},
			map[string]int{"n": n})
	case "smoothmap_jacobian_entries":
		m := rng(2, 150)
		n := rng(2, 150)
		ans := m * n
		return mk(kind, label, kp,
			fmt.Sprintf("A smooth map f from Euclidean %d-space to Euclidean %d-space has differential Df at a point represented by an %d by %d matrix. How many entries does this matrix have?", m, n, n, m),
			strconv.Itoa(ans),
			fmt.Sprintf("The differential map goes from an %d-dimensional tangent space to an %d-dimensional tangent space, so its matrix has %d times %d entries. This gives %d.", m, n, n, m, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "smooth map and diffeomorphism signs follow the standard orientation of R^m and R^n", coordinates: "domain and codomain Euclidean coordinates around a point", modelValidity: "smooth maps between finite-dimensional manifolds", limitingCase: "identity map limit recovers the given dimension counts"},
			map[string]int{"m": m, "n": n})
	case "smoothmap_affine_det":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("A diffeomorphism F of the Euclidean plane is given by F(x,y) = (%d x, %d y). Compute the determinant of its differential at any point.", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The differential is the diagonal linear map with entries %d and %d, so its determinant is %d times %d, which gives %d.", a, b, a, b, ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "smooth map and diffeomorphism signs follow the standard orientation of R^m and R^n", coordinates: "domain and codomain Euclidean coordinates around a point", modelValidity: "smooth maps between finite-dimensional manifolds", limitingCase: "identity map limit recovers the given dimension counts"},
			map[string]int{"a": a, "b": b})
	case "smoothmap_circle_preimages":
		n := rng(2, 300)
		ans := n
		return mk(kind, label, kp,
			fmt.Sprintf("The smooth power map f on the circle sends z to z raised to exponent %d. How many preimages does a regular value have under this map of degree %d?", n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A degree %d covering of the circle has %d preimages over every regular value, giving %d.", n, n, ans),
			geoMeta{unit: "points", dimension: "1", signConvention: "smooth map and diffeomorphism signs follow the standard orientation of R^m and R^n", coordinates: "domain and codomain Euclidean coordinates around a point", modelValidity: "smooth maps between finite-dimensional manifolds", limitingCase: "identity map limit recovers the given dimension counts"},
			map[string]int{"n": n})
	case "tangentmap_jacobian_entries":
		m := rng(2, 150)
		n := rng(2, 150)
		ans := n * m
		return mk(kind, label, kp,
			fmt.Sprintf("For a smooth map f from Euclidean %d-space to Euclidean %d-space, the differential at p is a linear map between tangent spaces. In standard coordinates its matrix has %d rows and %d columns. How many entries does the differential matrix have?", m, n, n, m),
			strconv.Itoa(ans),
			fmt.Sprintf("The differential matrix has %d rows and %d columns, so it has %d times %d entries, giving %d.", n, m, n, m, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "differential acts on tangent vectors in the forward direction", coordinates: "tangent spaces in local coordinates at a point p", modelValidity: "smooth maps between finite-dimensional smooth manifolds", limitingCase: "linear map limit with constant coefficients"},
			map[string]int{"m": m, "n": n})
	case "tangentmap_pushforward_norm_sq":
		a := rng(2, 120)
		b := rng(2, 120)
		ans := a*a + b*b
		return mk(kind, label, kp,
			fmt.Sprintf("A linear differential map Df on the Euclidean plane sends the tangent vector (1,1) to the vector (%d,%d). What is the squared Euclidean norm of Df(1,1)?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The squared norm is the sum of squares of the coordinates: %d squared plus %d squared, which gives %d.", a, b, ans),
			geoMeta{unit: "squared length", dimension: "1", signConvention: "differential acts on tangent vectors in the forward direction", coordinates: "tangent spaces in local coordinates at a point p", modelValidity: "smooth maps between finite-dimensional smooth manifolds", limitingCase: "linear map limit with constant coefficients"},
			map[string]int{"a": a, "b": b})
	case "tangentmap_composition_trace":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 120)
		d := rng(1, 120)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("Two diagonal differential maps on the Euclidean plane are Df = diag(%d,%d) and Dg = diag(%d,%d). Compute the trace of the composite differential Dg composed with Df.", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The composite matrix is diag(%d times %d, %d times %d). Its trace is the sum of the diagonal entries, which gives %d.", a, c, b, d, ans),
			geoMeta{unit: "trace", dimension: "1", signConvention: "differential acts on tangent vectors in the forward direction", coordinates: "tangent spaces in local coordinates at a point p", modelValidity: "smooth maps between finite-dimensional smooth manifolds", limitingCase: "linear map limit with constant coefficients"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "immersion_submersion_fiber_dim":
		m := rng(4, 180)
		n := rng(1, m-1)
		ans := m - n
		return mk(kind, label, kp,
			fmt.Sprintf("A smooth submersion F from Euclidean %d-space onto Euclidean %d-space has rank %d everywhere. By the regular value theorem, what is the dimension of a level set a level set of F?", m, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A regular level set of a submersion from an %d-dimensional space to an %d-dimensional space has dimension %d minus %d, which gives %d.", m, n, m, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "rank and fiber dimensions are nonnegative", coordinates: "source, target and regular level set coordinates", modelValidity: "constant rank map with immersion or submersion hypothesis", limitingCase: "rank equal to domain dimension recovers immersion case"},
			map[string]int{"m": m, "n": n})
	case "immersion_kernel_dim":
		m := rng(4, 200)
		n := rng(2, 200)
		r := rng(1, m)
		ans := m - r
		return mk(kind, label, kp,
			fmt.Sprintf("A smooth map F from Euclidean %d-space to Euclidean %d-space has differential of rank %d at a point. What is the dimension of the kernel of dF at that point?", m, n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("By rank-nullity the kernel dimension is the domain dimension %d minus the rank %d, which gives %d.", m, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "rank and fiber dimensions are nonnegative", coordinates: "source, target and regular level set coordinates", modelValidity: "constant rank map with immersion or submersion hypothesis", limitingCase: "rank equal to domain dimension recovers immersion case"},
			map[string]int{"m": m, "n": n, "r": r})
	case "immersion_normal_rank":
		a := rng(2, 160)
		b := rng(a+1, a+120)
		ans := b - a
		return mk(kind, label, kp,
			fmt.Sprintf("An immersion maps a smooth %d-manifold into Euclidean space of dimension %d. What is the rank of its normal bundle?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The tangent bundle has rank %d inside the %d-dimensional ambient bundle, so the normal bundle has rank %d minus %d, which gives %d.", a, b, b, a, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "rank and fiber dimensions are nonnegative", coordinates: "source, target and regular level set coordinates", modelValidity: "constant rank map with immersion or submersion hypothesis", limitingCase: "rank equal to domain dimension recovers immersion case"},
			map[string]int{"a": a, "b": b})
	case "submanifold_level_dim":
		n := rng(3, 180)
		k := rng(1, n-1)
		ans := n - k
		return mk(kind, label, kp,
			fmt.Sprintf("A regular level set of a submersion F from Euclidean %d-space to Euclidean %d-space is an embedded submanifold of Euclidean %d-space. What is its dimension?", n, k, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The level set dimension is ambient dimension %d minus the number %d of independent equations, giving %d.", n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "level set codimension equals the number of independent equations", coordinates: "ambient Euclidean space and coordinate slice normal to the level set", modelValidity: "regular value of a smooth map with surjective differential", limitingCase: "zero codimension recovers the ambient space"},
			map[string]int{"n": n, "k": k})
	case "submanifold_sphere_dim":
		d := rng(3, 200)
		ans := d - 1
		return mk(kind, label, kp,
			fmt.Sprintf("In Euclidean %d-space the unit sphere defined by the equation sum of squared coordinates equals 1 is a regular level set. What is its dimension?", d),
			strconv.Itoa(ans),
			fmt.Sprintf("The sphere is a regular level set of one equation in %d dimensions, so it has dimension %d minus one, giving %d.", d, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "level set codimension equals the number of independent equations", coordinates: "ambient Euclidean space and coordinate slice normal to the level set", modelValidity: "regular value of a smooth map with surjective differential", limitingCase: "zero codimension recovers the ambient space"},
			map[string]int{"d": d})
	case "submanifold_codim":
		m := rng(2, 200)
		c := rng(1, 120)
		ans := m + c
		return mk(kind, label, kp,
			fmt.Sprintf("An embedded submanifold of a Euclidean space has dimension %d and codimension %d. What is the dimension of the ambient Euclidean space?", m, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Ambient dimension is submanifold dimension plus codimension, so %d plus %d gives %d.", m, c, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "level set codimension equals the number of independent equations", coordinates: "ambient Euclidean space and coordinate slice normal to the level set", modelValidity: "regular value of a smooth map with surjective differential", limitingCase: "zero codimension recovers the ambient space"},
			map[string]int{"m": m, "c": c})
	case "partition_derivative_cancel":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("On a manifold a smooth partition of unity has three functions. Along a tangent vector the directional derivatives of the first two functions are %d and %d. Because the three functions sum to one, what is the directional derivative of the third function?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Differentiating the identity that the three partition functions sum to one gives zero total derivative. Thus the third derivative is minus the sum of the first two, giving %d.", ans),
			geoMeta{unit: "scalar derivative", dimension: "1", signConvention: "weights are nonnegative and sum to one", coordinates: "open cover supports and local tangent directions", modelValidity: "locally finite smooth partition of unity subordinate to an open cover", limitingCase: "single support limit recovers weight one"},
			map[string]int{"a": a, "b": b})
	case "partition_linear_weight_sum":
		n := rng(4, 500)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A finite partition of unity uses %d functions whose positive unnormalized weights are the integers from one through %d. What is the sum of these unnormalized weights before normalization?", n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The arithmetic sum from one through %d is %d times %d plus one divided by two, which gives %d.", n, n, n, ans),
			geoMeta{unit: "weight units", dimension: "1", signConvention: "weights are nonnegative and sum to one", coordinates: "open cover supports and local tangent directions", modelValidity: "locally finite smooth partition of unity subordinate to an open cover", limitingCase: "single support limit recovers weight one"},
			map[string]int{"n": n})
	case "partition_product_bumps":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("On a product manifold, a cover uses %d charts on the first factor and %d charts on the second factor. A product partition of unity forms one bump product for each ordered pair of charts. How many bump products are in the family?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Each of the %d charts on the first factor pairs with each of the %d charts on the second, so the product partition has %d times %d bump products, giving %d.", a, b, a, b, ans),
			geoMeta{unit: "products", dimension: "1", signConvention: "weights are nonnegative and sum to one", coordinates: "open cover supports and local tangent directions", modelValidity: "locally finite smooth partition of unity subordinate to an open cover", limitingCase: "single support limit recovers weight one"},
			map[string]int{"a": a, "b": b})
	case "cotangent_total_dim":
		n := rng(2, 300)
		ans := 2 * n
		return mk(kind, label, kp,
			fmt.Sprintf("On a smooth %d-dimensional manifold, what is the dimension of the total space of the cotangent bundle?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The cotangent bundle has base dimension %d and fiber dimension %d, so its total space has dimension two times %d, giving %d.", n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "covectors act on tangent vectors by evaluation", coordinates: "cotangent fiber coordinates over a manifold point", modelValidity: "smooth cotangent bundle T*M of a finite-dimensional manifold", limitingCase: "rank zero formal limit is excluded"},
			map[string]int{"n": n})
	case "cotangent_pairing_value":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		d := rng(1, 200)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("At a point of a manifold a covector has local components (%d,%d) and a tangent vector has components (%d,%d). What is the value of the canonical covector-vector pairing?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The pairing is the sum of componentwise products, so it equals %d times %d plus %d times %d, which gives %d.", a, c, b, d, ans),
			geoMeta{unit: "scalar value", dimension: "1", signConvention: "covectors act on tangent vectors by evaluation", coordinates: "cotangent fiber coordinates over a manifold point", modelValidity: "smooth cotangent bundle T*M of a finite-dimensional manifold", limitingCase: "rank zero formal limit is excluded"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "cotangent_wedge_dim":
		n := rng(3, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("At a point of an %d-dimensional manifold, the fiber of the second exterior power of the cotangent space consists of alternating 2-forms. How many independent components does such a 2-form have?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Alternating 2-forms correspond to skew-symmetric matrices, so the component count is %d times %d minus one divided by two, giving %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "covectors act on tangent vectors by evaluation", coordinates: "cotangent fiber coordinates over a manifold point", modelValidity: "smooth cotangent bundle T*M of a finite-dimensional manifold", limitingCase: "rank zero formal limit is excluded"},
			map[string]int{"n": n})
	case "tensor_mixed_components":
		n := rng(2, 30)
		r := rng(1, 2)
		s := rng(1, 2)
		ans := ipow(n, r+s)
		return mk(kind, label, kp,
			fmt.Sprintf("On an %d-dimensional manifold a tensor field has %d contravariant indices and %d covariant indices. How many independent scalar components does it have at a point?", n, r, s),
			strconv.Itoa(ans),
			fmt.Sprintf("Each of the %d plus %d index slots takes one of %d values independently, so the count is %d raised to the power %d plus %d, giving %d.", r, s, n, n, r, s, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "alternating forms carry the exterior-algebra sign convention", coordinates: "tensor and exterior fiber coordinates at a point", modelValidity: "finite-dimensional smooth manifold with r and s nonnegative", limitingCase: "degree zero recovers scalar functions"},
			map[string]int{"n": n, "r": r, "s": s})
	case "form_space_dimension":
		n := rng(5, 100)
		k := rng(2, 4)
		ans := choose(n, k)
		return mk(kind, label, kp,
			fmt.Sprintf("On an %d-dimensional manifold, what is the fiber dimension of the bundle of smooth %d-forms?", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("A %d-form chooses %d distinct coordinate directions and the count is the binomial coefficient %d choose %d, which gives %d.", k, k, n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "alternating forms carry the exterior-algebra sign convention", coordinates: "tensor and exterior fiber coordinates at a point", modelValidity: "finite-dimensional smooth manifold with r and s nonnegative", limitingCase: "degree zero recovers scalar functions"},
			map[string]int{"n": n, "k": k})
	case "form_wedge_components":
		n := rng(5, 100)
		p := rng(1, 2)
		q := rng(1, 2)
		ans := choose(n, p+q)
		return mk(kind, label, kp,
			fmt.Sprintf("On an %d-dimensional manifold, alpha is a %d-form and beta is a %d-form. How many independent components does the wedge product alpha wedge beta have at a point?", n, p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("The wedge product has degree %d plus %d, so its independent component count is %d choose that degree, which gives %d.", p, q, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "alternating forms carry the exterior-algebra sign convention", coordinates: "tensor and exterior fiber coordinates at a point", modelValidity: "finite-dimensional smooth manifold with r and s nonnegative", limitingCase: "degree zero recovers scalar functions"},
			map[string]int{"n": n, "p": p, "q": q})
	case "liederivative_flow_translation":
		a := rng(2, 200)
		x0 := rng(1, 200)
		t := rng(2, 100)
		ans := x0 + a*t
		return mk(kind, label, kp,
			fmt.Sprintf("A constant vector field on the real line has coefficient %d multiplying d/dx and generates a translation flow. A particle starts at x(0) = %d. What is its position after time t = %d?", a, x0, t),
			strconv.Itoa(ans),
			fmt.Sprintf("The flow adds the vector field coefficient times elapsed time to the initial position, so the position is %d plus %d times %d, giving %d.", x0, a, t, ans),
			geoMeta{unit: "length", dimension: "1", signConvention: "flow pushforward uses the standard Lie bracket sign", coordinates: "local vector field and flow coordinates", modelValidity: "smooth vector field on a finite-dimensional manifold", limitingCase: "constant vector field recovers ordinary translation"},
			map[string]int{"a": a, "x0": x0, "t": t})
	case "liederivative_bracket_coefficient":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane consider smooth vector fields X = %d x d/dy and Y = %d y d/dx. Their Lie bracket has the form c times (x d/dx minus y d/dy). What is the coefficient c?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Computing the bracket gives %d times %d times (x d/dx minus y d/dy), so the coefficient is %d.", a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "flow pushforward uses the standard Lie bracket sign", coordinates: "local vector field and flow coordinates", modelValidity: "smooth vector field on a finite-dimensional manifold", limitingCase: "constant vector field recovers ordinary translation"},
			map[string]int{"a": a, "b": b})
	case "liederivative_function_directional":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 150)
		d := rng(1, 150)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane a vector field is X = %d d/dx + %d d/dy and a smooth function is f = %d x + %d y. What is the Lie derivative of f along X?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The Lie derivative of a function equals the directional derivative X(f), which is %d times %d plus %d times %d, giving %d.", a, c, b, d, ans),
			geoMeta{unit: "scalar derivative", dimension: "1", signConvention: "flow pushforward uses the standard Lie bracket sign", coordinates: "local vector field and flow coordinates", modelValidity: "smooth vector field on a finite-dimensional manifold", limitingCase: "constant vector field recovers ordinary translation"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "frobenius_bracket_pairs":
		k := rng(2, 300)
		ans := k * (k - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-%d distribution on a smooth manifold is spanned locally by %d vector fields. Frobenius integrability tests the brackets of every unordered pair of frame fields. How many unordered pairs must be tested?", k, k),
			strconv.Itoa(ans),
			fmt.Sprintf("The number of unordered pairs among %d frame fields is %d times %d minus one divided by two, giving %d.", k, k, k, ans),
			geoMeta{unit: "conditions", dimension: "1", signConvention: "bracket closure sign follows [X,Y] = XY - YX", coordinates: "local frame of a subbundle of the tangent bundle", modelValidity: "smooth constant-rank distribution on a finite-dimensional manifold", limitingCase: "rank equal to manifold dimension is automatically integrable"},
			map[string]int{"k": k})
	case "frobenius_normal_conditions":
		n := rng(4, 120)
		k := rng(2, n-1)
		ans := choose(k, 2) * (n - k)
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-%d distribution inside an %d-dimensional manifold is spanned by a local frame of %d vector fields. Frobenius closure requires each frame bracket to have zero components in the %d minus %d normal directions. How many scalar integrability conditions arise from all unordered frame pairs?", k, n, k, n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("There are %d choose two unordered pairs and each bracket gives %d minus %d normal scalar conditions, so the total is their product, which gives %d.", k, n, k, ans),
			geoMeta{unit: "conditions", dimension: "1", signConvention: "bracket closure sign follows [X,Y] = XY - YX", coordinates: "local frame of a subbundle of the tangent bundle", modelValidity: "smooth constant-rank distribution on a finite-dimensional manifold", limitingCase: "rank equal to manifold dimension is automatically integrable"},
			map[string]int{"n": n, "k": k})
	case "frobenius_pfaffian_rank":
		n := rng(4, 300)
		r := rng(1, n-1)
		ans := n - r
		return mk(kind, label, kp,
			fmt.Sprintf("A distribution on an %d-dimensional manifold is the common kernel of %d pointwise independent smooth 1-forms. What is the rank of this distribution?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Kernel dimension equals ambient dimension %d minus the number %d of independent defining 1-forms, giving %d.", n, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "bracket closure sign follows [X,Y] = XY - YX", coordinates: "local frame of a subbundle of the tangent bundle", modelValidity: "smooth constant-rank distribution on a finite-dimensional manifold", limitingCase: "rank equal to manifold dimension is automatically integrable"},
			map[string]int{"n": n, "r": r})
	case "metric_symmetric_components":
		n := rng(2, 300)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on an %d-dimensional manifold is represented in local coordinates by a symmetric positive definite matrix. How many independent component functions does the metric have?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A symmetric %d by %d matrix is determined by its diagonal and upper triangle, giving %d times %d plus one divided by two independent entries, which is %d.", n, n, n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "metric is positive definite and symmetric", coordinates: "local coordinates with positive definite symmetric matrix g_ij", modelValidity: "smooth Riemannian metric on a finite-dimensional manifold", limitingCase: "Euclidean identity metric recovers Pythagorean length"},
			map[string]int{"n": n})
	case "metric_diagonal_norm_sq":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 80)
		d := rng(1, 80)
		ans := a*c*c + b*d*d
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on the Euclidean plane is given in coordinates by g = %d dx squared + %d dy squared. For the tangent vector v = (%d,%d), what is g(v,v)?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Evaluate the metric on %d d/dx plus %d d/dy to get %d times %d squared plus %d times %d squared, which is %d.", c, d, a, c, b, d, ans),
			geoMeta{unit: "squared length", dimension: "1", signConvention: "metric is positive definite and symmetric", coordinates: "local coordinates with positive definite symmetric matrix g_ij", modelValidity: "smooth Riemannian metric on a finite-dimensional manifold", limitingCase: "Euclidean identity metric recovers Pythagorean length"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "metric_diagonal_det":
		a := rng(2, 120)
		b := rng(2, 120)
		c := rng(2, 120)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on Euclidean 3-space is diagonal in coordinates with diagonal entries %d, %d and %d. What is the determinant of the metric matrix?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The determinant of a diagonal matrix is the product of its diagonal entries, so it is %d times %d times %d, giving %d.", a, b, c, ans),
			geoMeta{unit: "squared volume density", dimension: "1", signConvention: "metric is positive definite and symmetric", coordinates: "local coordinates with positive definite symmetric matrix g_ij", modelValidity: "smooth Riemannian metric on a finite-dimensional manifold", limitingCase: "Euclidean identity metric recovers Pythagorean length"},
			map[string]int{"a": a, "b": b, "c": c})
	case "musical_flat_sum_components":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 150)
		d := rng(1, 150)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on the Euclidean plane is diagonal with entries %d and %d. For the tangent vector v = (%d,%d), the flat covector has components scaled first and second components. What is the sum of these two components?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The flat covector components are %d times %d and %d times %d, so their sum is %d.", a, c, b, d, ans),
			geoMeta{unit: "covector component", dimension: "1", signConvention: "flat lowers and sharp raises indices with g and its inverse", coordinates: "tangent and cotangent component coordinates", modelValidity: "positive definite Riemannian metric on a finite-dimensional manifold", limitingCase: "identity metric makes flat and sharp componentwise identities"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "musical_sharp_norm_sq":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 80)
		d := rng(1, 80)
		ans := a*c*c + b*d*d
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on the Euclidean plane is g = diag(1/%d,1/%d), so its inverse is the inverse metric = diag(%d,%d). For the covector alpha = (%d,%d), what is the squared norm of the sharp vector alpha-sharp?", a, b, a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Raising indices with the inverse metric gives the squared norm %d times %d squared plus %d times %d squared, which is %d.", a, c, b, d, ans),
			geoMeta{unit: "squared length", dimension: "1", signConvention: "flat lowers and sharp raises indices with g and its inverse", coordinates: "tangent and cotangent component coordinates", modelValidity: "positive definite Riemannian metric on a finite-dimensional manifold", limitingCase: "identity metric makes flat and sharp componentwise identities"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "musical_inner_product":
		a := rng(1, 100)
		b := rng(1, 100)
		c := rng(1, 100)
		d := rng(1, 60)
		e := rng(1, 60)
		f := rng(1, 60)
		ans := a*d + b*e + c*f
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian metric on Euclidean 3-space is diagonal with entries %d, %d and %d. The vectors v = (%d,%d,%d) and w = (1,1,1) are given. What is the inner product g(v,w)?", a, b, c, d, e, f),
			strconv.Itoa(ans),
			fmt.Sprintf("The metric pairs the components componentwise as %d times %d plus %d times %d plus %d times %d, giving %d.", a, d, b, e, c, f, ans),
			geoMeta{unit: "scalar product", dimension: "1", signConvention: "flat lowers and sharp raises indices with g and its inverse", coordinates: "tangent and cotangent component coordinates", modelValidity: "positive definite Riemannian metric on a finite-dimensional manifold", limitingCase: "identity metric makes flat and sharp componentwise identities"},
			map[string]int{"a": a, "b": b, "c": c, "d": d, "e": e, "f": f})
	case "length_pythagorean_segment":
		a, b, h := pythPair()
		ans := h
		return mk(kind, label, kp,
			fmt.Sprintf("In the Euclidean plane, a curve is the straight segment from (0,0) to (%d,%d). What is the length of this segment?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The segment length is the Euclidean norm of (%d,%d). Its square is %d squared plus %d squared and the exact principal square root is %d.", a, b, a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "length and distance are nonnegative", coordinates: "curves and points in a Riemannian manifold", modelValidity: "piecewise smooth curves with positive definite metric", limitingCase: "straight segment limit recovers Euclidean distance"},
			map[string]int{"a": a, "b": b})
	case "length_circle_pi_multiple":
		r := rng(2, 400)
		ans := 2 * r
		return mk(kind, label, kp,
			fmt.Sprintf("A circle in the Euclidean plane has radius %d. What is its circumference divided by pi?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("The circumference is two pi times radius %d, so after division by pi the value is two times %d, giving %d.", r, r, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "length and distance are nonnegative", coordinates: "curves and points in a Riemannian manifold", modelValidity: "piecewise smooth curves with positive definite metric", limitingCase: "straight segment limit recovers Euclidean distance"},
			map[string]int{"r": r})
	case "distance_circle_shortest_arc":
		L := rng(10, 400)
		d := rng(1, L-1)
		ans := minInt(d, L-d)
		return mk(kind, label, kp,
			fmt.Sprintf("Points p and q lie on a circle of circumference %d, and one oriented arc between them has length %d. What is the Riemannian distance between p and q along the shorter arc?", L, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The two arcs have lengths %d and %d minus %d. The Riemannian distance is the smaller of the two, which gives %d.", d, L, d, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "length and distance are nonnegative", coordinates: "curves and points in a Riemannian manifold", modelValidity: "piecewise smooth curves with positive definite metric", limitingCase: "straight segment limit recovers Euclidean distance"},
			map[string]int{"L": L, "d": d})
	case "levicivita_polar_gamma_r":
		r := rng(2, 400)
		ans := -r
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane in polar coordinates the metric is dr squared plus r squared dtheta squared. Compute the Christoffel symbol with upper index r and two lower theta indices at radius r = %d.", r),
			strconv.Itoa(ans),
			fmt.Sprintf("The metric coefficient r squared depends only on r, and the coordinate formula gives minus r for that Christoffel symbol. At r = %d the value is %d.", r, ans),
			geoMeta{unit: "connection coefficient", dimension: "1", signConvention: "Christoffel symbols follow the coordinate formula for the Levi-Civita connection", coordinates: "local coordinates on a Riemannian manifold", modelValidity: "unique torsion-free metric-compatible connection", limitingCase: "Cartesian coordinates give vanishing Christoffel symbols"},
			map[string]int{"r": r})
	case "levicivita_symbol_count":
		n := rng(2, 400)
		ans := n * n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("On a smooth %d-dimensional manifold with local coordinates, the Christoffel symbols are symmetric in their two lower indices. How many independent Christoffel symbols are there?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("There are %d choices for the upper index and %d times %d plus one divided by two symmetric lower choices, giving %d.", n, n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "Christoffel symbols follow the coordinate formula for the Levi-Civita connection", coordinates: "local coordinates on a Riemannian manifold", modelValidity: "unique torsion-free metric-compatible connection", limitingCase: "Cartesian coordinates give vanishing Christoffel symbols"},
			map[string]int{"n": n})
	case "levicivita_scaled_polar_gamma":
		c := rng(2, 120)
		r := rng(2, 200)
		ans := -c * c * r
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane consider a Riemannian metric whose radial part is dr squared and whose angular coefficient is (%d) squared r squared. Compute the Christoffel symbol with upper index r and two lower theta indices at radius r = %d.", c, r),
			strconv.Itoa(ans),
			fmt.Sprintf("The angular metric coefficient is the square %d times r squared, and the coordinate formula for that Christoffel symbol gives minus that coefficient times radius, which is %d.", c, ans),
			geoMeta{unit: "connection coefficient", dimension: "1", signConvention: "Christoffel symbols follow the coordinate formula for the Levi-Civita connection", coordinates: "local coordinates on a Riemannian manifold", modelValidity: "unique torsion-free metric-compatible connection", limitingCase: "Cartesian coordinates give vanishing Christoffel symbols"},
			map[string]int{"c": c, "r": r})
	case "parallel_transport_gauge_exponent":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("On a line a rank-one connection has connection form A = %d dx. Parallel transport along the interval from x = 0 to x = %d multiplies a fiber vector by exp(-E). What is the positive exponent E?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The exponent is the integral of the connection coefficient along an interval of length %d, which is %d times %d, giving %d.", b, a, b, ans),
			geoMeta{unit: "phase exponent", dimension: "1", signConvention: "holonomy rotation angle is positive for positively oriented loops", coordinates: "fiber vectors transported along loops in the base", modelValidity: "smooth connection along piecewise smooth curves", limitingCase: "short-loop approximation becomes exact in flat limit"},
			map[string]int{"a": a, "b": b})
	case "parallel_transport_sphere_excess":
		A := rng(61, 130)
		B := rng(61, 130)
		C := rng(61, 130)
		ans := A + B + C - 180
		return mk(kind, label, kp,
			fmt.Sprintf("A geodesic triangle on the unit sphere has interior angles %d, %d and %d degrees. Parallel transport around it rotates a tangent vector by an angle equal to the spherical excess. What is this rotation angle in degrees?", A, B, C),
			strconv.Itoa(ans),
			fmt.Sprintf("The spherical excess is the angle sum minus 180 degrees, so it is %d plus %d plus %d minus 180, giving %d.", A, B, C, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "holonomy rotation angle is positive for positively oriented loops", coordinates: "fiber vectors transported along loops in the base", modelValidity: "smooth connection along piecewise smooth curves", limitingCase: "short-loop approximation becomes exact in flat limit"},
			map[string]int{"A": A, "B": B, "C": C})
	case "parallel_transport_curvature_area":
		K := rng(1, 80)
		L := rng(2, 100)
		W := rng(2, 100)
		ans := K * L * W
		return mk(kind, label, kp,
			fmt.Sprintf("On a surface with constant Gaussian curvature %d, a small rectangle has side lengths %d and %d. Parallel transport around its boundary rotates a tangent vector by approximately curvature times area. What is this rotation angle in radians in the small-loop approximation?", K, L, W),
			strconv.Itoa(ans),
			fmt.Sprintf("The area is %d times %d, and multiplying by curvature %d gives the holonomy angle %d.", L, W, K, ans),
			geoMeta{unit: "radians", dimension: "1", signConvention: "holonomy rotation angle is positive for positively oriented loops", coordinates: "fiber vectors transported along loops in the base", modelValidity: "smooth connection along piecewise smooth curves", limitingCase: "short-loop approximation becomes exact in flat limit"},
			map[string]int{"K": K, "L": L, "W": W})
	case "geodesic_sphere_semicircle_pi":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d, a geodesic semicircle joins two antipodal points. What is the length of this semicircle divided by pi?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("A full great circle has length two pi times radius %d, so a semicircle has length pi times %d. Dividing by pi gives %d.", R, R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "geodesic length and momentum use positive speed", coordinates: "affine parameter along a geodesic", modelValidity: "unit-speed or constant-speed geodesic with smooth metric", limitingCase: "flat metric recovers straight lines"},
			map[string]int{"R": R})
	case "geodesic_angular_momentum":
		r := rng(2, 150)
		omega := rng(2, 120)
		ans := r * r * omega
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane in polar coordinates a geodesic has angular velocity %d at radius r = %d. Its conserved angular momentum is r squared times angular velocity. What is its value?", omega, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitute radius %d and angular velocity %d into r squared times angular velocity to get %d.", r, omega, ans),
			geoMeta{unit: "angular momentum", dimension: "L^2/T", signConvention: "geodesic length and momentum use positive speed", coordinates: "affine parameter along a geodesic", modelValidity: "unit-speed or constant-speed geodesic with smooth metric", limitingCase: "flat metric recovers straight lines"},
			map[string]int{"r": r, "omega": omega})
	case "geodesic_flat_torus_winding":
		s := rng(2, 300)
		ans := 5 * s
		return mk(kind, label, kp,
			fmt.Sprintf("A flat square torus has side length %d. A closed geodesic has winding numbers 3 and 4 in the two lattice directions. Its length is the square root of (3s) squared plus (4s) squared. What is its length?", s),
			strconv.Itoa(ans),
			fmt.Sprintf("The squared length is 9 plus 16 times s squared, which is 25 times %d squared, so the length is five times %d, giving %d.", s, s, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "geodesic length and momentum use positive speed", coordinates: "affine parameter along a geodesic", modelValidity: "unit-speed or constant-speed geodesic with smooth metric", limitingCase: "flat metric recovers straight lines"},
			map[string]int{"s": s})
	case "expmap_flat_norm_sq":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 120)
		d := rng(1, 120)
		ans := (a+c)*(a+c) + (b+d)*(b+d)
		return mk(kind, label, kp,
			fmt.Sprintf("In the Euclidean plane with the flat Riemannian metric, the exponential map at p = (%d,%d) sends the tangent vector v = (%d,%d) to p + v. What is the squared distance from the origin to the exponential of v based at p?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("The endpoint is (%d plus %d, %d plus %d). Its squared norm is the sum of the two squared coordinates, which gives %d.", a, c, b, d, ans),
			geoMeta{unit: "squared length", dimension: "L^2", signConvention: "exp_p is evaluated at time one along the geodesic with initial velocity v", coordinates: "tangent space at p and geodesic normal coordinates", modelValidity: "geodesic exists up to time one from p", limitingCase: "zero tangent vector recovers base point p"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "expmap_sphere_chord_pi3":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d, a geodesic starts at p with initial tangent vector whose norm equals pi times %d divided by three. The endpoint the exponential of v based at p is separated from p by central angle pi divided by three. What is the Euclidean chord length between p and the exponential of v based at p?", R, R),
			strconv.Itoa(ans),
			fmt.Sprintf("The chord length is two times %d times the sine of pi divided by six, which equals %d. Thus the chord length is %d.", R, R, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "exp_p is evaluated at time one along the geodesic with initial velocity v", coordinates: "tangent space at p and geodesic normal coordinates", modelValidity: "geodesic exists up to time one from p", limitingCase: "zero tangent vector recovers base point p"},
			map[string]int{"R": R})
	case "expmap_sphere_injectivity_pi":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d, the exponential map at a point is nonsingular up to the first conjugate distance pi times %d. What is this first conjugate distance divided by pi?", R, R),
			strconv.Itoa(ans),
			fmt.Sprintf("The first conjugate distance is pi times radius %d, so dividing by pi gives %d.", R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "exp_p is evaluated at time one along the geodesic with initial velocity v", coordinates: "tangent space at p and geodesic normal coordinates", modelValidity: "geodesic exists up to time one from p", limitingCase: "zero tangent vector recovers base point p"},
			map[string]int{"R": R})
	case "normal_taylor_raw_count":
		n := rng(2, 500)
		ans := (n * (n + 1) / 2) * (n * (n + 1) / 2)
		return mk(kind, label, kp,
			fmt.Sprintf("In normal coordinates on an %d-dimensional Riemannian manifold, the second-order Taylor expansion of the metric involves coefficients indexed by a symmetric pair of indices and a second symmetric pair of indices. How many raw coefficients appear before curvature symmetries are imposed?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Each symmetric index pair has %d times %d plus one divided by two choices. Squaring that count gives %d.", n, n, ans),
			geoMeta{unit: "coefficients", dimension: "1", signConvention: "normal coordinates are centered at p with orthonormal coordinate basis", coordinates: "geodesic normal coordinates at p", modelValidity: "injectivity radius neighborhood of a point p", limitingCase: "flat metric makes normal coordinates Euclidean everywhere"},
			map[string]int{"n": n})
	case "normal_squared_distance":
		a := rng(1, 160)
		b := rng(1, 160)
		ans := a*a + b*b
		return mk(kind, label, kp,
			fmt.Sprintf("At the origin of normal coordinates on a Riemannian 2-manifold, a point has coordinates (%d,%d). By the Gauss lemma its squared geodesic distance from the origin equals the squared Euclidean norm of these coordinates. What is that squared distance?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The squared distance is the sum of the squared coordinates, %d squared plus %d squared, giving %d.", a, b, ans),
			geoMeta{unit: "squared length", dimension: "L^2", signConvention: "normal coordinates are centered at p with orthonormal coordinate basis", coordinates: "geodesic normal coordinates at p", modelValidity: "injectivity radius neighborhood of a point p", limitingCase: "flat metric makes normal coordinates Euclidean everywhere"},
			map[string]int{"a": a, "b": b})
	case "normal_metric_symmetry_constraints":
		n := rng(2, 500)
		ans := n * n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("In normal coordinates on an %d-dimensional manifold, all first partial derivatives of the metric vanish at the origin and the metric is symmetric. How many scalar first-derivative conditions are imposed on the partial derivatives of the metric components?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("For each of the %d coordinate directions, the symmetric metric has %d times %d plus one divided by two first partial derivatives. Multiplying gives %d.", n, n, n, ans),
			geoMeta{unit: "constraints", dimension: "1", signConvention: "normal coordinates are centered at p with orthonormal coordinate basis", coordinates: "geodesic normal coordinates at p", modelValidity: "injectivity radius neighborhood of a point p", limitingCase: "flat metric makes normal coordinates Euclidean everywhere"},
			map[string]int{"n": n})
	case "complete_sphere_period_pi":
		R := rng(2, 400)
		ans := 2 * R
		return mk(kind, label, kp,
			fmt.Sprintf("A round sphere of radius %d is compact and complete, so every geodesic extends for all time. What is the length of a full closed great circle divided by pi?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("A full great circle has length two pi times radius %d, so dividing by pi gives two times %d, which is %d.", R, R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "distance and interval lengths are nonnegative", coordinates: "global Riemannian distance on a connected manifold", modelValidity: "complete connected Riemannian manifold or explicit punctured model", limitingCase: "compact manifold is automatically complete"},
			map[string]int{"R": R})
	case "complete_puncture_length":
		a := rng(2, 400)
		ans := a
		return mk(kind, label, kp,
			fmt.Sprintf("Consider the punctured Euclidean plane obtained by removing the origin. A radial geodesic starts at distance %d from the origin and moves straight toward the removed point. What total length would it need to reach the missing origin?", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Along a radial ray the Euclidean metric gives speed one per unit radial distance, so covering distance %d requires length %d.", a, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "distance and interval lengths are nonnegative", coordinates: "global Riemannian distance on a connected manifold", modelValidity: "complete connected Riemannian manifold or explicit punctured model", limitingCase: "compact manifold is automatically complete"},
			map[string]int{"a": a})
	case "complete_flat_torus_geodesic":
		a := rng(2, 400)
		ans := a
		return mk(kind, label, kp,
			fmt.Sprintf("A flat square torus is the quotient of the plane by the lattice generated by (%d,0) and (0,%d). What is the length of its shortest noncontractible closed geodesic?", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("The shortest nonzero lattice vector has length %d, so the shortest closed geodesic has length %d.", a, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "distance and interval lengths are nonnegative", coordinates: "global Riemannian distance on a connected manifold", modelValidity: "complete connected Riemannian manifold or explicit punctured model", limitingCase: "compact manifold is automatically complete"},
			map[string]int{"a": a})
	case "hopfrinow_sphere_diameter_pi":
		n := rng(2, 80)
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("A complete connected %d-dimensional Riemannian manifold is isometric to the round sphere of radius %d. What is its diameter divided by pi?", n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("The diameter of a round sphere of radius %d is pi times %d, so dividing by pi gives %d.", R, R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "diameter and injectivity radius are positive lengths", coordinates: "global geodesic distance and exponential map domain", modelValidity: "complete connected Riemannian manifold", limitingCase: "compact limit attains finite diameter"},
			map[string]int{"n": n, "R": R})
	case "hopfrinow_cut_radius_torus":
		a := 2 * rng(2, 200)
		b := 2 * rng(2, 200)
		ans := minInt(a, b) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A flat torus is the quotient of the Euclidean plane by a rectangular lattice with side lengths %d and %d. By Hopf-Rinow its exponential map is defined everywhere, and the injectivity radius at any point is half the shortest lattice vector length. What is this injectivity radius?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The shortest lattice vector has length the smaller of %d and %d. Half of that length gives %d.", a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "diameter and injectivity radius are positive lengths", coordinates: "global geodesic distance and exponential map domain", modelValidity: "complete connected Riemannian manifold", limitingCase: "compact limit attains finite diameter"},
			map[string]int{"a": a, "b": b})
	case "hopfrinow_distance_pyth":
		a, b, h := pythPair()
		ans := h
		return mk(kind, label, kp,
			fmt.Sprintf("On the complete flat Euclidean plane, Hopf-Rinow guarantees that the distance from (0,0) to (%d,%d) is realized by a straight minimizing geodesic. What is that distance?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The distance is the Euclidean norm of (%d,%d), whose exact square root is %d.", a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "diameter and injectivity radius are positive lengths", coordinates: "global geodesic distance and exponential map domain", modelValidity: "complete connected Riemannian manifold", limitingCase: "compact limit attains finite diameter"},
			map[string]int{"a": a, "b": b})
	case "riemann_independent_components":
		n := rng(2, 120)
		ans := n * n * (n*n - 1) / 12
		return mk(kind, label, kp,
			fmt.Sprintf("In dimension %d, how many algebraically independent components does the Riemann curvature tensor have after imposing its symmetries and the first Bianchi identity?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The symmetry count is %d squared times %d squared minus one divided by twelve, which gives %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "curvature sign follows R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "curvature tensor components in a local coordinate basis", modelValidity: "Levi-Civita connection of a smooth Riemannian manifold", limitingCase: "flat metric gives zero curvature tensor"},
			map[string]int{"n": n})
	case "riemann_raw_components":
		n := rng(2, 150)
		ans := n * n * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("On an %d-dimensional manifold the Riemann curvature tensor has four index slots in local coordinates. How many raw components does the array have before imposing any symmetry?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Each of the four index slots has %d choices independently, so the raw array has %d to the fourth power components, giving %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "curvature sign follows R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "curvature tensor components in a local coordinate basis", modelValidity: "Levi-Civita connection of a smooth Riemannian manifold", limitingCase: "flat metric gives zero curvature tensor"},
			map[string]int{"n": n})
	case "riemann_constant_curvature_scalar":
		n := rng(2, 120)
		K := rng(2, 100)
		ans := n * (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian %d-manifold has constant sectional curvature %d. Its curvature tensor has the constant-curvature form R(X,Y)Z = K times (langle Y,Z rangle X minus langle X,Z rangle Y). What is its scalar curvature?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("For constant sectional curvature the scalar curvature is %d times %d minus one times %d, which gives %d.", n, n, K, ans),
			geoMeta{unit: "scalar curvature", dimension: "1/L^2", signConvention: "curvature sign follows R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "curvature tensor components in a local coordinate basis", modelValidity: "Levi-Civita connection of a smooth Riemannian manifold", limitingCase: "flat metric gives zero curvature tensor"},
			map[string]int{"n": n, "K": K})
	case "sectional_gram_ratio":
		D := rng(2, 120)
		K := rng(1, 100)
		N := D * K
		ans := N / D
		return mk(kind, label, kp,
			fmt.Sprintf("For a 2-plane spanned by independent tangent vectors u and v, the Gram determinant is %d and the curvature numerator is %d. What is the sectional curvature of this plane?", D, N),
			strconv.Itoa(ans),
			fmt.Sprintf("Sectional curvature is the curvature numerator divided by the Gram determinant, so %d divided by %d gives %d.", N, D, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "positive sectional curvature means geodesics converge", coordinates: "2-planes in the tangent space with induced metric", modelValidity: "Riemannian curvature tensor with independent tangent vectors", limitingCase: "flat Euclidean plane has zero sectional curvature"},
			map[string]int{"N": N, "D": D})
	case "sectional_surface_principal_product":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("A surface in Euclidean 3-space has principal curvatures %d and %d at a point. By Gauss's equation its sectional curvature is their product. What is the Gaussian curvature at that point?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The Gaussian curvature is %d times %d, which gives %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "positive sectional curvature means geodesics converge", coordinates: "2-planes in the tangent space with induced metric", modelValidity: "Riemannian curvature tensor with independent tangent vectors", limitingCase: "flat Euclidean plane has zero sectional curvature"},
			map[string]int{"a": a, "b": b})
	case "sectional_sphere_inverse":
		R := rng(2, 400)
		ans := R * R
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d, the sectional curvature of every tangent 2-plane is one divided by radius squared. What is the reciprocal of this sectional curvature?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("The reciprocal of one divided by %d squared is %d squared, which gives %d.", R, R, ans),
			geoMeta{unit: "squared length", dimension: "L^2", signConvention: "positive sectional curvature means geodesics converge", coordinates: "2-planes in the tangent space with induced metric", modelValidity: "Riemannian curvature tensor with independent tangent vectors", limitingCase: "flat Euclidean plane has zero sectional curvature"},
			map[string]int{"R": R})
	case "ricci_constant_unit_vector":
		n := rng(2, 150)
		K := rng(2, 120)
		ans := (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian %d-manifold has constant sectional curvature %d. For a unit tangent vector v, what is Ric(v,v)?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("In constant sectional curvature the Ricci curvature is %d minus one times the sectional curvature %d on a unit vector, giving %d.", n, K, ans),
			geoMeta{unit: "Ricci curvature", dimension: "1/L^2", signConvention: "Ricci curvature is a trace of the curvature tensor", coordinates: "orthonormal unit tangent vector and local frame", modelValidity: "smooth Riemannian manifold with Levi-Civita connection", limitingCase: "flat metric has vanishing Ricci tensor"},
			map[string]int{"n": n, "K": K})
	case "ricci_einstein_scalar":
		n := rng(2, 150)
		lambda := rng(2, 120)
		ans := n * lambda
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian %d-manifold is Einstein with Ricci tensor equal to %d times the metric. What is its scalar curvature?", n, lambda),
			strconv.Itoa(ans),
			fmt.Sprintf("The scalar curvature is the trace of Ricci, which is dimension %d times the Einstein constant %d, giving %d.", n, lambda, ans),
			geoMeta{unit: "scalar curvature", dimension: "1/L^2", signConvention: "Ricci curvature is a trace of the curvature tensor", coordinates: "orthonormal unit tangent vector and local frame", modelValidity: "smooth Riemannian manifold with Levi-Civita connection", limitingCase: "flat metric has vanishing Ricci tensor"},
			map[string]int{"n": n, "lambda": lambda})
	case "ricci_sphere_scaled":
		n := rng(2, 200)
		R := rng(2, 150)
		ans := n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d in dimension %d, the Ricci curvature in a unit direction is %d minus one divided by radius squared. What is radius squared times Ric(v,v)?", R, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Multiplying by radius squared cancels the denominator, leaving dimension %d minus one, which is %d.", n, ans),
			geoMeta{unit: "scalar product of Ricci and squared radius", dimension: "1", signConvention: "Ricci curvature is a trace of the curvature tensor", coordinates: "orthonormal unit tangent vector and local frame", modelValidity: "smooth Riemannian manifold with Levi-Civita connection", limitingCase: "flat metric has vanishing Ricci tensor"},
			map[string]int{"n": n, "R": R})
	case "scalar_constant_curvature":
		n := rng(2, 120)
		K := rng(2, 120)
		ans := n * (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("A Riemannian %d-manifold has constant sectional curvature %d. What is its scalar curvature?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("Scalar curvature is dimension %d times %d minus one times sectional curvature %d, which gives %d.", n, n, K, ans),
			geoMeta{unit: "scalar curvature", dimension: "1/L^2", signConvention: "scalar curvature is the metric trace of Ricci", coordinates: "orthonormal frame at a point", modelValidity: "smooth Riemannian manifold of dimension at least two", limitingCase: "flat metric has vanishing scalar curvature"},
			map[string]int{"n": n, "K": K})
	case "scalar_surface_curvature_double":
		a := rng(2, 150)
		b := rng(2, 150)
		ans := 2 * a * b
		return mk(kind, label, kp,
			fmt.Sprintf("A surface has principal curvatures %d and %d at a point. Its Gaussian curvature is their product, and in dimension two the scalar curvature is twice the Gaussian curvature. What is the scalar curvature?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The Gaussian curvature is %d times %d, and doubling gives %d.", a, b, ans),
			geoMeta{unit: "scalar curvature", dimension: "1/L^2", signConvention: "scalar curvature is the metric trace of Ricci", coordinates: "orthonormal frame at a point", modelValidity: "smooth Riemannian manifold of dimension at least two", limitingCase: "flat metric has vanishing scalar curvature"},
			map[string]int{"a": a, "b": b})
	case "scalar_product_manifold":
		m := rng(2, 40)
		n := rng(2, 40)
		a := rng(2, 80)
		b := rng(2, 80)
		ans := m*(m-1)*a + n*(n-1)*b
		return mk(kind, label, kp,
			fmt.Sprintf("A product manifold has factors of dimensions %d and %d, with constant sectional curvatures %d on the first factor and %d on the second factor. What is the scalar curvature of the product?", m, n, a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Scalar curvature adds on products, so it is %d times %d minus one times %d plus %d times %d minus one times %d, giving %d.", m, m, a, n, n, b, ans),
			geoMeta{unit: "scalar curvature", dimension: "1/L^2", signConvention: "scalar curvature is the metric trace of Ricci", coordinates: "orthonormal frame at a point", modelValidity: "smooth Riemannian manifold of dimension at least two", limitingCase: "flat metric has vanishing scalar curvature"},
			map[string]int{"m": m, "n": n, "a": a, "b": b})
	case "bianchi_cyclic_vector_sum":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("For a torsion-free connection the first Bianchi identity gives R(X,Y)Z plus R(Y,Z)X plus R(Z,X)Y equals zero. If the first two vector terms equal %d W and %d W for a fixed nonzero vector W, what is the scalar coefficient of W in the third term?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The cyclic sum must vanish, so the third coefficient is minus the sum of the first two coefficients, giving %d.", ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "cyclic sums vanish with the stated index ordering", coordinates: "curvature components and covariant derivatives", modelValidity: "torsion-free Levi-Civita connection of a Riemannian metric", limitingCase: "flat metric satisfies Bianchi trivially"},
			map[string]int{"a": a, "b": b})
	case "bianchi_div_ricci_half":
		a := 2 * rng(2, 200)
		ans := a / 2
		return mk(kind, label, kp,
			fmt.Sprintf("The contracted second Bianchi identity gives the divergence of Ricci equal to one half of the gradient of scalar curvature. If the scalar curvature derivative along a direction equals %d, what is the corresponding divergence of Ricci along that direction?", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Dividing %d by two gives %d.", a, ans),
			geoMeta{unit: "scalar derivative", dimension: "1", signConvention: "cyclic sums vanish with the stated index ordering", coordinates: "curvature components and covariant derivatives", modelValidity: "torsion-free Levi-Civita connection of a Riemannian metric", limitingCase: "flat metric satisfies Bianchi trivially"},
			map[string]int{"a": a})
	case "bianchi_algebraic_dimension":
		n := rng(2, 120)
		ans := n * n * (n*n - 1) / 12
		return mk(kind, label, kp,
			fmt.Sprintf("On an %d-dimensional manifold the algebraic Bianchi identity together with curvature symmetries reduces the number of independent Riemann components. What is that independent component count?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Bianchi-reduced component count is %d squared times %d squared minus one divided by twelve, giving %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "cyclic sums vanish with the stated index ordering", coordinates: "curvature components and covariant derivatives", modelValidity: "torsion-free Levi-Civita connection of a Riemannian metric", limitingCase: "flat metric satisfies Bianchi trivially"},
			map[string]int{"n": n})
	case "jacobi_flat_linear_value":
		a := rng(1, 160)
		b := rng(1, 160)
		c := rng(1, 120)
		ans := a + b*c
		return mk(kind, label, kp,
			fmt.Sprintf("Along a geodesic in flat Euclidean space, a Jacobi field has the form J(t) = A + t B. In one normal coordinate its initial values are A = %d and B = %d. What is that coordinate of J(t) at t = %d?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitute t equals %d into %d plus t times %d to get %d.", c, a, b, ans),
			geoMeta{unit: "coordinate value", dimension: "1", signConvention: "Jacobi equation sign matches positive curvature focusing", coordinates: "normal component along a geodesic with parallel frame", modelValidity: "smooth geodesic and variation by geodesics", limitingCase: "flat Euclidean space gives linear Jacobi fields"},
			map[string]int{"a": a, "b": b, "c": c})
	case "jacobi_sphere_trig_component":
		A := rng(1, 160)
		B := rng(1, 160)
		k := rng(0, 3)
		ans := sphereTrig(A, B, k)
		return mk(kind, label, kp,
			fmt.Sprintf("On the unit sphere the unit sphere, a Jacobi field along a geodesic has normal component J(t) = A cos(t) + B sin(t) in a parallel frame. Given A = %d, B = %d and k = %d, what is J at t equal to k times pi divided by two?", A, B, k),
			strconv.Itoa(ans),
			fmt.Sprintf("At k = %d the angle is %d times pi divided by two; evaluating A cos(t) plus B sin(t) gives %d.", k, k, ans),
			geoMeta{unit: "normal component", dimension: "1", signConvention: "Jacobi equation sign matches positive curvature focusing", coordinates: "normal component along a geodesic with parallel frame", modelValidity: "smooth geodesic and variation by geodesics", limitingCase: "flat Euclidean space gives linear Jacobi fields"},
			map[string]int{"A": A, "B": B, "k": k})
	case "jacobi_conjugate_sphere_multiplicity":
		n := rng(2, 180)
		R := rng(2, 180)
		ans := n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("On a round sphere of radius %d in dimension %d, a geodesic has a conjugate point at distance pi times radius. What is the multiplicity of this conjugate point, meaning the dimension of the space of normal Jacobi fields vanishing at both endpoints?", R, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The normal space to a geodesic in an %d-dimensional manifold has dimension %d minus one, so the multiplicity is %d.", n, n, ans),
			geoMeta{unit: "multiplicity", dimension: "1", signConvention: "Jacobi equation sign matches positive curvature focusing", coordinates: "normal component along a geodesic with parallel frame", modelValidity: "smooth geodesic and variation by geodesics", limitingCase: "flat Euclidean space gives linear Jacobi fields"},
			map[string]int{"n": n, "R": R})
	case "secondff_gauss_curvature":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("A surface in Euclidean 3-space has principal curvatures %d and %d at a point. What is its Gaussian curvature?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The Gaussian curvature is the determinant of the shape operator, equal to the product of principal curvatures, so it is %d times %d, giving %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "second fundamental form sign follows outward unit normal convention", coordinates: "tangent and normal decomposition along an immersion", modelValidity: "isometric immersion of a surface or hypersurface into Euclidean space", limitingCase: "totally geodesic plane has vanishing second fundamental form"},
			map[string]int{"a": a, "b": b})
	case "secondff_twice_mean":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("A surface in Euclidean 3-space has principal curvatures %d and %d at a point. What is twice its mean curvature?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Mean curvature is half the trace of the shape operator, so twice the mean curvature is the sum %d plus %d, which gives %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "second fundamental form sign follows outward unit normal convention", coordinates: "tangent and normal decomposition along an immersion", modelValidity: "isometric immersion of a surface or hypersurface into Euclidean space", limitingCase: "totally geodesic plane has vanishing second fundamental form"},
			map[string]int{"a": a, "b": b})
	case "secondff_trace_general":
		n := rng(2, 200)
		c := rng(2, 150)
		ans := (n - 1) * c
		return mk(kind, label, kp,
			fmt.Sprintf("A hypersurface in Euclidean %d-space has all principal curvatures equal to %d. What is the trace of its shape operator?", n, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The hypersurface tangent space has dimension %d minus one, so summing that many principal curvatures %d gives %d.", n, c, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "second fundamental form sign follows outward unit normal convention", coordinates: "tangent and normal decomposition along an immersion", modelValidity: "isometric immersion of a surface or hypersurface into Euclidean space", limitingCase: "totally geodesic plane has vanishing second fundamental form"},
			map[string]int{"n": n, "c": c})
	case "minimal_third_principal_sum":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("A minimal hypersurface in Euclidean 4-space has three principal curvatures. Two of them are %d and %d. Because a minimal hypersurface has zero mean curvature, their sum is zero. What is the third principal curvature?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The sum of all three principal curvatures must vanish, so the third one is minus the sum of %d and %d, giving %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "minimality means trace of second fundamental form vanishes", coordinates: "principal curvature directions at a point of a minimal surface", modelValidity: "smooth minimal submanifold of Euclidean space", limitingCase: "flat plane is the zero-curvature minimal surface"},
			map[string]int{"a": a, "b": b})
	case "minimal_gauss_curvature_negative":
		a := rng(2, 250)
		d := rng(3, 20)
		ans := -a * a
		return mk(kind, label, kp,
			fmt.Sprintf("A minimal surface in Euclidean %d-space has principal curvatures %d and minus %d at a point. What is its Gaussian curvature?", d, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("Gaussian curvature is the product of principal curvatures, so %d times minus %d gives %d.", a, a, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "minimality means trace of second fundamental form vanishes", coordinates: "principal curvature directions at a point of a minimal surface", modelValidity: "smooth minimal submanifold of Euclidean space", limitingCase: "flat plane is the zero-curvature minimal surface"},
			map[string]int{"a": a, "d": d})
	case "minimal_second_ff_norm_sq":
		a := rng(2, 250)
		d := rng(3, 20)
		ans := 2 * a * a
		return mk(kind, label, kp,
			fmt.Sprintf("A minimal surface in Euclidean %d-space has principal curvatures %d and minus %d at a point. What is the squared norm of its second fundamental form, equal to the sum of squared principal curvatures?", d, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("The sum of squares is %d squared plus %d squared, which gives %d.", a, a, ans),
			geoMeta{unit: "curvature squared", dimension: "1/L^2", signConvention: "minimality means trace of second fundamental form vanishes", coordinates: "principal curvature directions at a point of a minimal surface", modelValidity: "smooth minimal submanifold of Euclidean space", limitingCase: "flat plane is the zero-curvature minimal surface"},
			map[string]int{"a": a, "d": d})
	case "gaussbonnet_genus_boundary":
		g := rng(0, 80)
		b := rng(0, 40)
		ans := 4 - 4*g - 2*b
		return mk(kind, label, kp,
			fmt.Sprintf("A compact connected oriented surface has genus %d and %d boundary components, with each boundary component geodesic. Its Euler characteristic is two minus twice genus minus boundary count. By Gauss-Bonnet the total curvature integral divided by pi equals twice the Euler characteristic. What is this value?", g, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The Euler characteristic is two minus twice %d minus %d. Twice that is %d.", g, b, ans),
			geoMeta{unit: "curvature integral over pi", dimension: "1", signConvention: "orientation fixes the sign of curvature and geodesic curvature integrals", coordinates: "compact oriented surface with or without boundary", modelValidity: "compact oriented smooth surface with boundary orientation", limitingCase: "Euler characteristic zero makes closed torus total curvature vanish"},
			map[string]int{"g": g, "b": b})
	case "gaussbonnet_polygon_excess":
		n := rng(3, 15)
		alpha := rng(150, 178)
		ans := n*alpha - (n-2)*180
		return mk(kind, label, kp,
			fmt.Sprintf("A geodesic %d-gon on a surface has all %d interior angles equal to %d degrees. Its total curvature integral equals the angle sum minus %d minus two times 180 degrees. What is this curvature integral in degrees?", n, n, alpha, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The angle sum is %d times %d, and subtracting %d minus two times 180 gives %d.", n, alpha, n, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "orientation fixes the sign of curvature and geodesic curvature integrals", coordinates: "compact oriented surface with or without boundary", modelValidity: "compact oriented smooth surface with boundary orientation", limitingCase: "Euler characteristic zero makes closed torus total curvature vanish"},
			map[string]int{"n": n, "alpha": alpha})
	case "gaussbonnet_annulus_curvature":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := b - a
		return mk(kind, label, kp,
			fmt.Sprintf("An annulus in a surface has outer boundary contributing %d pi and inner boundary contributing minus %d pi to the total geodesic curvature integral. Since an annulus has Euler characteristic zero, Gauss-Bonnet forces the total curvature integral plus the geodesic curvature integral to vanish. What is the total curvature integral divided by pi?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Euler characteristic zero gives curvature integral divided by pi equal to minus the geodesic curvature coefficient, which is minus (%d minus %d) = %d.", a, b, ans),
			geoMeta{unit: "curvature integral over pi", dimension: "1", signConvention: "orientation fixes the sign of curvature and geodesic curvature integrals", coordinates: "compact oriented surface with or without boundary", modelValidity: "compact oriented smooth surface with boundary orientation", limitingCase: "Euler characteristic zero makes closed torus total curvature vanish"},
			map[string]int{"a": a, "b": b})
	case "comparison_myers_diameter":
		n := rng(2, 120)
		R := rng(2, 300)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("A complete connected %d-dimensional Riemannian manifold satisfies Ricci curvature at least %d minus one divided by R squared for every unit vector, with R = %d. By the Bonnet-Myers theorem its diameter is at most pi times R. What is this diameter bound divided by pi?", n, n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("The diameter bound is pi times %d, so dividing by pi gives %d.", R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "positive curvature bounds diameter and conjugate distance from above", coordinates: "geodesic balls or geodesics in a complete manifold", modelValidity: "complete Riemannian manifold with Ricci or sectional curvature bound", limitingCase: "flat Euclidean space has no finite diameter bound"},
			map[string]int{"n": n, "R": R})
	case "comparison_volume_ratio":
		n := rng(2, 50)
		r := rng(2, 150)
		ans := ipow(2, n)
		return mk(kind, label, kp,
			fmt.Sprintf("In Euclidean space of dimension %d, a ball of radius %d is scaled to radius twice as large. By homogeneity its volume is multiplied by two raised to the dimension. What is the ratio of the new volume to the old volume?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Scaling all %d coordinate directions by two multiplies volume by two raised to %d, which gives %d.", n, n, ans),
			geoMeta{unit: "volume ratio", dimension: "1", signConvention: "positive curvature bounds diameter and conjugate distance from above", coordinates: "geodesic balls or geodesics in a complete manifold", modelValidity: "complete Riemannian manifold with Ricci or sectional curvature bound", limitingCase: "flat Euclidean space has no finite diameter bound"},
			map[string]int{"n": n, "r": r})
	case "comparison_sectional_conjugate_bound":
		n := rng(2, 120)
		R := rng(2, 300)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("A complete Riemannian %d-manifold has sectional curvature at most one divided by R squared with R = %d. By Rauch comparison the first conjugate distance along any geodesic is at least pi times R. What is this lower bound divided by pi?", n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("The lower bound is pi times %d, so dividing by pi gives %d.", R, ans),
			geoMeta{unit: "length over pi", dimension: "L", signConvention: "positive curvature bounds diameter and conjugate distance from above", coordinates: "geodesic balls or geodesics in a complete manifold", modelValidity: "complete Riemannian manifold with Ricci or sectional curvature bound", limitingCase: "flat Euclidean space has no finite diameter bound"},
			map[string]int{"n": n, "R": R})
	case "vectorbundle_total_dim":
		n := rng(2, 250)
		r := rng(1, 120)
		ans := n + r
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-%d vector bundle over a smooth %d-dimensional manifold has total space of some dimension. What is the dimension of the total space?", r, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Total space dimension is base dimension %d plus fiber rank %d, which gives %d.", n, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "fiber rank is positive and total dimension adds rank to base dimension", coordinates: "local trivialization coordinates on total space and base", modelValidity: "smooth finite-rank real or complex vector bundle", limitingCase: "trivial product bundle realizes the dimension formula"},
			map[string]int{"n": n, "r": r})
	case "vectorbundle_transition_entries":
		n := rng(2, 250)
		r := rng(2, 100)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-%d vector bundle over an %d-dimensional manifold has transition functions valued in the general linear group of rank r. Each transition matrix has %d rows and %d columns. How many entries does a transition matrix have?", r, n, r, r),
			strconv.Itoa(ans),
			fmt.Sprintf("The transition matrix is %d by %d, so it has %d times %d entries, giving %d.", r, r, r, r, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "fiber rank is positive and total dimension adds rank to base dimension", coordinates: "local trivialization coordinates on total space and base", modelValidity: "smooth finite-rank real or complex vector bundle", limitingCase: "trivial product bundle realizes the dimension formula"},
			map[string]int{"n": n, "r": r})
	case "vectorbundle_tensor_rank":
		a := rng(2, 250)
		b := rng(2, 250)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Over a smooth manifold a vector bundle E has rank %d and a vector bundle F has rank %d. What is the rank of the tensor product bundle E tensor F?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Fiber tensor product dimension is the product of fiber ranks, so %d times %d gives %d.", a, b, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "fiber rank is positive and total dimension adds rank to base dimension", coordinates: "local trivialization coordinates on total space and base", modelValidity: "smooth finite-rank real or complex vector bundle", limitingCase: "trivial product bundle realizes the dimension formula"},
			map[string]int{"a": a, "b": b})
	case "sections_derivative_count":
		r := rng(2, 150)
		n := rng(2, 150)
		ans := r * n
		return mk(kind, label, kp,
			fmt.Sprintf("A smooth section of a rank-%d vector bundle over an %d-dimensional manifold has %d components in a local frame. How many scalar partial derivative terms appear in the first coordinate expression of the covariant derivative of the section?", r, n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Differentiating %d section components along %d coordinate directions gives %d times %d scalar partial derivatives, which is %d.", r, n, r, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "components transform under frame change with invertible transition matrix", coordinates: "local frame coefficients and coordinate derivatives", modelValidity: "smooth section of a finite-rank vector bundle over a manifold", limitingCase: "constant section in a global frame has zero derivatives"},
			map[string]int{"r": r, "n": n})
	case "frames_matrix_entries":
		n := rng(2, 300)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("An orthonormal frame on a Riemannian %d-manifold is represented in a local coordinate chart by a matrix whose columns are frame vector fields. The matrix has %d rows and %d columns. How many entries does this frame matrix have?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The frame matrix is %d by %d, so it has %d times %d entries, which is %d.", n, n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "components transform under frame change with invertible transition matrix", coordinates: "local frame coefficients and coordinate derivatives", modelValidity: "smooth section of a finite-rank vector bundle over a manifold", limitingCase: "constant section in a global frame has zero derivatives"},
			map[string]int{"n": n})
	case "frames_transition_det_diagonal":
		a := rng(2, 200)
		b := rng(2, 200)
		c := rng(2, 200)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("A change between two local frames of a rank-three vector bundle has diagonal transition matrix with entries %d, %d and %d. What is the determinant of this frame transition matrix?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The determinant of a diagonal transition matrix is the product of its diagonal entries, which is %d.", ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "components transform under frame change with invertible transition matrix", coordinates: "local frame coefficients and coordinate derivatives", modelValidity: "smooth section of a finite-rank vector bundle over a manifold", limitingCase: "constant section in a global frame has zero derivatives"},
			map[string]int{"a": a, "b": b, "c": c})
	case "principal_total_dim":
		n := rng(2, 250)
		d := rng(1, 200)
		ans := n + d
		return mk(kind, label, kp,
			fmt.Sprintf("A principal bundle P has base a smooth %d-dimensional manifold and structure group of dimension %d. What is the dimension of the total space P?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Total space dimension is base dimension %d plus group dimension %d, which gives %d.", n, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "right group action is free and proper with quotient base", coordinates: "principal bundle total space over base", modelValidity: "smooth principal G-bundle with finite-dimensional Lie group G", limitingCase: "trivial product bundle realizes fiber and total dimensions"},
			map[string]int{"n": n, "d": d})
	case "principal_orthogonal_fiber_dim":
		n := rng(2, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("The orthonormal frame bundle of a Riemannian %d-manifold has structure group O(n). What is the dimension of the fiber O(n)?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The orthogonal group O(n) has dimension %d times %d minus one divided by two, which gives %d.", n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "right group action is free and proper with quotient base", coordinates: "principal bundle total space over base", modelValidity: "smooth principal G-bundle with finite-dimensional Lie group G", limitingCase: "trivial product bundle realizes fiber and total dimensions"},
			map[string]int{"n": n})
	case "principal_frame_total_dim":
		n := rng(2, 300)
		ans := n + n*n
		return mk(kind, label, kp,
			fmt.Sprintf("The full linear frame bundle of a smooth %d-manifold has structure group GL(n). What is the dimension of the total space of this frame bundle?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The base has dimension %d and the fiber GL(n) has dimension %d squared, so the total is %d plus %d squared, giving %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "right group action is free and proper with quotient base", coordinates: "principal bundle total space over base", modelValidity: "smooth principal G-bundle with finite-dimensional Lie group G", limitingCase: "trivial product bundle realizes fiber and total dimensions"},
			map[string]int{"n": n})
	case "associated_total_dim":
		n := rng(2, 300)
		r := rng(1, 300)
		ans := n + r
		return mk(kind, label, kp,
			fmt.Sprintf("Given a principal bundle over a %d-dimensional base and a representation of the structure group on a vector space of dimension %d, the associated vector bundle has total space of some dimension. What is that dimension?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Associated bundle total dimension is base dimension %d plus fiber dimension %d, which gives %d.", n, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "associated bundle uses the chosen representation of the structure group", coordinates: "fiber representation space coordinates", modelValidity: "smooth principal bundle and finite-dimensional representation", limitingCase: "trivial principal bundle gives trivial associated product bundle"},
			map[string]int{"n": n, "r": r})
	case "associated_end_dim":
		r := rng(2, 400)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("An associated vector bundle is built from a representation on End(V) where the base representation space V has dimension %d. What is the rank of this associated bundle?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("End(V) has dimension %d squared, so the associated bundle rank is %d times %d, giving %d.", r, r, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "associated bundle uses the chosen representation of the structure group", coordinates: "fiber representation space coordinates", modelValidity: "smooth principal bundle and finite-dimensional representation", limitingCase: "trivial principal bundle gives trivial associated product bundle"},
			map[string]int{"r": r})
	case "associated_tensor_rank":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Two associated vector bundles over the same principal bundle use representations of dimensions %d and %d. What is the rank of the associated bundle for their tensor product representation?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Tensor product representation dimension multiplies fiber dimensions, so %d times %d gives %d.", a, b, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "associated bundle uses the chosen representation of the structure group", coordinates: "fiber representation space coordinates", modelValidity: "smooth principal bundle and finite-dimensional representation", limitingCase: "trivial principal bundle gives trivial associated product bundle"},
			map[string]int{"a": a, "b": b})
	case "connection_horizontal_dim":
		N := rng(20, 500)
		d := rng(1, N-1)
		ans := N - d
		return mk(kind, label, kp,
			fmt.Sprintf("A principal bundle P has total dimension %d and structure group of dimension %d. An Ehresmann connection gives a horizontal distribution complementary to the vertical fibers. What is the dimension of the horizontal distribution at each point?", N, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Horizontal dimension is total dimension %d minus vertical dimension %d, which gives %d.", N, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "connection splits tangent space into vertical and horizontal subspaces", coordinates: "horizontal distribution and local gauge potential coordinates", modelValidity: "smooth Ehresmann connection on a principal bundle", limitingCase: "flat product connection gives zero gauge potential"},
			map[string]int{"N": N, "d": d})
	case "connection_form_components":
		n := rng(2, 300)
		d := rng(1, 300)
		ans := n * d
		return mk(kind, label, kp,
			fmt.Sprintf("A local connection 1-form on a base of dimension %d takes values in a Lie algebra of dimension %d. How many independent scalar component functions does the connection 1-form have?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A 1-form has %d coordinate components and the Lie algebra has %d basis elements, so the product gives %d equation components.", n, d, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "connection splits tangent space into vertical and horizontal subspaces", coordinates: "horizontal distribution and local gauge potential coordinates", modelValidity: "smooth Ehresmann connection on a principal bundle", limitingCase: "flat product connection gives zero gauge potential"},
			map[string]int{"n": n, "d": d})
	case "connection_covariant_component":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a*c + b
		return mk(kind, label, kp,
			fmt.Sprintf("Along a curve a rank-one connection has coefficient A = %d. At a point the section value is s = %d and its ordinary derivative along the curve is %d. What is the covariant derivative component, equal to ordinary derivative plus A times s?", a, c, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Add the connection term %d times %d to the ordinary derivative %d to get %d.", a, c, b, ans),
			geoMeta{unit: "covariant derivative component", dimension: "1", signConvention: "connection splits tangent space into vertical and horizontal subspaces", coordinates: "horizontal distribution and local gauge potential coordinates", modelValidity: "smooth Ehresmann connection on a principal bundle", limitingCase: "flat product connection gives zero gauge potential"},
			map[string]int{"a": a, "b": b, "c": c})
	case "curvatureform_components":
		n := rng(3, 120)
		d := rng(1, 120)
		ans := n * (n - 1) / 2 * d
		return mk(kind, label, kp,
			fmt.Sprintf("A Lie-algebra-valued curvature 2-form on an %d-dimensional base takes values in a Lie algebra of dimension %d. How many independent scalar components does it have?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A 2-form has %d times %d minus one divided by two components, and the Lie algebra adds %d values per component, giving %d.", n, n, d, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "curvature form uses dA + A wedge A for matrix connections", coordinates: "base 2-form coordinates and fiber Lie algebra components", modelValidity: "smooth connection on a principal bundle over a finite-dimensional base", limitingCase: "abelian connection reduces curvature to dA"},
			map[string]int{"n": n, "d": d})
	case "curvatureform_abelian_d_coefficient":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := a - b
		return mk(kind, label, kp,
			fmt.Sprintf("On the Euclidean plane an abelian connection 1-form is A = %d x dy + %d y dx. Its curvature is dA = c dx wedge dy. What is the coefficient c?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Differentiating gives %d dx wedge dy minus %d dx wedge dy, so the coefficient is %d minus %d, which gives %d.", a, b, a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "curvature form uses dA + A wedge A for matrix connections", coordinates: "base 2-form coordinates and fiber Lie algebra components", modelValidity: "smooth connection on a principal bundle over a finite-dimensional base", limitingCase: "abelian connection reduces curvature to dA"},
			map[string]int{"a": a, "b": b})
	case "curvatureform_flux_rectangle":
		a := rng(2, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("A U(1) connection has constant curvature 2-form F = %d dx wedge dy on the Euclidean plane. What is the total flux integral of F over the rectangle with side lengths %d and %d?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The flux is curvature coefficient %d times area %d times %d, which gives %d.", a, b, c, ans),
			geoMeta{unit: "flux", dimension: "1", signConvention: "curvature form uses dA + A wedge A for matrix connections", coordinates: "base 2-form coordinates and fiber Lie algebra components", modelValidity: "smooth connection on a principal bundle over a finite-dimensional base", limitingCase: "abelian connection reduces curvature to dA"},
			map[string]int{"a": a, "b": b, "c": c})
	case "holonomy_cone_units":
		n := rng(3, 400)
		m := rng(1, n-1)
		ans := n - m
		return mk(kind, label, kp,
			fmt.Sprintf("A cone is formed by identifying the edges of a circular sector of total angle two pi times m divided by n with m = %d and n = %d. Parallel transport around the cone tip rotates vectors by two pi times (n minus m) divided by n. What is this holonomy angle measured in units of two pi divided by n?", m, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The rotation angle is two pi times %d minus %d divided by %d. Dividing by two pi over %d gives %d minus %d, which is %d.", n, m, n, n, n, m, ans),
			geoMeta{unit: "angle units", dimension: "1", signConvention: "holonomy rotation orientation follows parallel transport around the loop", coordinates: "based loops and fiber vectors at a base point", modelValidity: "smooth connection on a vector or principal bundle", limitingCase: "trivial flat connection has trivial holonomy"},
			map[string]int{"m": m, "n": n})
	case "holonomy_sphere_triangle_excess":
		A := rng(61, 130)
		B := rng(61, 130)
		C := rng(61, 130)
		ans := A + B + C - 180
		return mk(kind, label, kp,
			fmt.Sprintf("On the unit sphere a geodesic triangle has interior angles %d, %d and %d degrees. Parallel transport around the triangle rotates tangent vectors by the spherical excess. What is the holonomy rotation angle in degrees?", A, B, C),
			strconv.Itoa(ans),
			fmt.Sprintf("The rotation angle is %d plus %d plus %d minus 180 degrees, which gives %d.", A, B, C, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "holonomy rotation orientation follows parallel transport around the loop", coordinates: "based loops and fiber vectors at a base point", modelValidity: "smooth connection on a vector or principal bundle", limitingCase: "trivial flat connection has trivial holonomy"},
			map[string]int{"A": A, "B": B, "C": C})
	case "holonomy_full_gl_dimension":
		r := rng(2, 500)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("A generic connection on a rank-%d real vector bundle has full GL(r) holonomy group. What is the dimension of this holonomy group?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("The general linear group GL(r) consists of arbitrary %d by %d matrices, so its dimension is %d squared, giving %d.", r, r, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "holonomy rotation orientation follows parallel transport around the loop", coordinates: "based loops and fiber vectors at a base point", modelValidity: "smooth connection on a vector or principal bundle", limitingCase: "trivial flat connection has trivial holonomy"},
			map[string]int{"r": r})
	case "charclass_chern_degree":
		r := rng(2, 300)
		i := rng(1, r)
		ans := 2 * i
		return mk(kind, label, kp,
			fmt.Sprintf("A complex vector bundle has rank %d. Its Chern class with index i = %d lies in integral cohomology of degree two times i. What is this cohomology degree?", r, i),
			strconv.Itoa(ans),
			fmt.Sprintf("The Chern class of index %d has real cohomology degree two times %d, which gives %d.", i, i, ans),
			geoMeta{unit: "cohomology degree", dimension: "1", signConvention: "characteristic class degree is fixed by the cohomology degree of the class", coordinates: "cohomology ring of the base manifold", modelValidity: "finite-rank vector bundle over a smooth manifold", limitingCase: "class above bundle rank vanishes"},
			map[string]int{"r": r, "i": i})
	case "charclass_pontryagin_degree":
		i := rng(1, 200)
		r := rng(2*i, 2*i+100)
		ans := 4 * i
		return mk(kind, label, kp,
			fmt.Sprintf("A real vector bundle has rank %d. Its Pontryagin class with index i = %d lies in integral cohomology of degree four times i. What is this cohomology degree?", r, i),
			strconv.Itoa(ans),
			fmt.Sprintf("The Pontryagin class of index %d has cohomology degree four times %d, which gives %d.", i, i, ans),
			geoMeta{unit: "cohomology degree", dimension: "1", signConvention: "characteristic class degree is fixed by the cohomology degree of the class", coordinates: "cohomology ring of the base manifold", modelValidity: "finite-rank vector bundle over a smooth manifold", limitingCase: "class above bundle rank vanishes"},
			map[string]int{"r": r, "i": i})
	case "charclass_chern_total_components":
		r := rng(1, 500)
		ans := r + 1
		return mk(kind, label, kp,
			fmt.Sprintf("A complex vector bundle of rank %d has a total Chern class with a constant component and Chern classes from index one through %d. How many homogeneous cohomology components appear in the total Chern class including the constant component?", r, r),
			strconv.Itoa(ans),
			fmt.Sprintf("The total Chern class has components components from index zero through %d, so the number of components is %d plus one, giving %d.", r, r, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "characteristic class degree is fixed by the cohomology degree of the class", coordinates: "cohomology ring of the base manifold", modelValidity: "finite-rank vector bundle over a smooth manifold", limitingCase: "class above bundle rank vanishes"},
			map[string]int{"r": r})
	case "chern_c1_sum":
		a := rng(1, 250)
		b := rng(1, 250)
		c := rng(1, 250)
		ans := a + b + c
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-three complex vector bundle has Chern roots %d, %d and %d. Its first Chern class is the sum of the roots. What is c1?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The first Chern class is %d plus %d plus %d, which gives %d.", a, b, c, ans),
			geoMeta{unit: "cohomology coefficient", dimension: "1", signConvention: "Chern roots and classes are symmetric polynomial invariants", coordinates: "complex vector bundle fiber and cohomology degree", modelValidity: "complex vector bundle over a smooth manifold", limitingCase: "line bundle rank one keeps only c0 and c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "chern_c2_pairs":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a*b + a*c + b*c
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-three complex vector bundle has Chern roots %d, %d and %d. Its second Chern class is the sum of pairwise products of the roots. What is c2?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Sum the pairwise products %d times %d plus %d times %d plus %d times %d to get %d.", a, b, a, c, b, c, ans),
			geoMeta{unit: "cohomology coefficient", dimension: "1", signConvention: "Chern roots and classes are symmetric polynomial invariants", coordinates: "complex vector bundle fiber and cohomology degree", modelValidity: "complex vector bundle over a smooth manifold", limitingCase: "line bundle rank one keeps only c0 and c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "chern_top_product":
		a := rng(1, 250)
		b := rng(1, 250)
		c := rng(1, 250)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("A rank-three complex vector bundle has Chern roots %d, %d and %d. Its top Chern class c3 is the product of the roots. What is c3?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("The top Chern class is the product %d times %d times %d, which gives %d.", a, b, c, ans),
			geoMeta{unit: "cohomology coefficient", dimension: "1", signConvention: "Chern roots and classes are symmetric polynomial invariants", coordinates: "complex vector bundle fiber and cohomology degree", modelValidity: "complex vector bundle over a smooth manifold", limitingCase: "line bundle rank one keeps only c0 and c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "euler_genus_closed":
		g := rng(0, 500)
		ans := 2 - 2*g
		return mk(kind, label, kp,
			fmt.Sprintf("A closed connected orientable surface has genus %d. By Gauss-Bonnet its Euler characteristic equals the evaluation of the Euler class on the fundamental class. What is its Euler characteristic?", g),
			strconv.Itoa(ans),
			fmt.Sprintf("The Euler characteristic of a closed orientable surface of genus %d is two minus twice %d, which gives %d.", g, g, ans),
			geoMeta{unit: "Euler characteristic", dimension: "1", signConvention: "orientation fixes the sign of Euler characteristic and Euler number", coordinates: "oriented surface topology and tangent bundle", modelValidity: "closed or bounded compact oriented surface", limitingCase: "sphere genus zero recovers Euler characteristic two"},
			map[string]int{"g": g})
	case "euler_nonorientable_genus":
		k := rng(1, 500)
		ans := 2 - k
		return mk(kind, label, kp,
			fmt.Sprintf("A closed connected nonorientable surface is the connected sum of %d real projective planes. What is its Euler characteristic?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("A connected sum of %d projective planes has Euler characteristic two minus %d, which gives %d.", k, k, ans),
			geoMeta{unit: "Euler characteristic", dimension: "1", signConvention: "orientation fixes the sign of Euler characteristic and Euler number", coordinates: "oriented surface topology and tangent bundle", modelValidity: "closed or bounded compact oriented surface", limitingCase: "sphere genus zero recovers Euler characteristic two"},
			map[string]int{"k": k})
	case "euler_genus_boundary":
		g := rng(0, 300)
		b := rng(1, 200)
		ans := 2 - 2*g - b
		return mk(kind, label, kp,
			fmt.Sprintf("A compact connected orientable surface has genus %d and %d boundary components. What is its Euler characteristic?", g, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The Euler characteristic is two minus twice genus %d minus boundary count %d, which gives %d.", g, b, ans),
			geoMeta{unit: "Euler characteristic", dimension: "1", signConvention: "orientation fixes the sign of Euler characteristic and Euler number", coordinates: "oriented surface topology and tangent bundle", modelValidity: "closed or bounded compact oriented surface", limitingCase: "sphere genus zero recovers Euler characteristic two"},
			map[string]int{"g": g, "b": b})
	case "matrixlie_so_dimension":
		n := rng(2, 500)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("What is the dimension of the special orthogonal Lie group SO(n) for n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Lie algebra so(%d) consists of skew-symmetric %d by %d matrices, whose dimension is %d times %d minus one divided by two, giving %d.", n, n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "matrix Lie group dimension counts independent real entries", coordinates: "matrix entries near the identity with closed-subgroup constraints", modelValidity: "closed matrix subgroup of GL(n,R) or GL(n,C)", limitingCase: "orthogonal and unitary constraints reduce dimension"},
			map[string]int{"n": n})
	case "matrixlie_su_dimension":
		n := rng(2, 500)
		ans := n*n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("What is the dimension of the special unitary Lie group SU(n) for n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Lie algebra su(%d) consists of traceless skew-Hermitian %d by %d matrices, whose real dimension is %d squared minus one, giving %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "matrix Lie group dimension counts independent real entries", coordinates: "matrix entries near the identity with closed-subgroup constraints", modelValidity: "closed matrix subgroup of GL(n,R) or GL(n,C)", limitingCase: "orthogonal and unitary constraints reduce dimension"},
			map[string]int{"n": n})
	case "matrixlie_gl_dimension":
		n := rng(2, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("What is the dimension of the general linear Lie group GL(n,R) for n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The group GL(%d,R) is an open subset of all %d by %d real matrices, so its dimension is %d squared, giving %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "matrix Lie group dimension counts independent real entries", coordinates: "matrix entries near the identity with closed-subgroup constraints", modelValidity: "closed matrix subgroup of GL(n,R) or GL(n,C)", limitingCase: "orthogonal and unitary constraints reduce dimension"},
			map[string]int{"n": n})
	case "liegroup_torus_product_dim":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("A product Lie group is the product of a torus of dimension %d and a torus of dimension %d. What is the dimension of this product Lie group?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Dimensions add on products of Lie groups, so %d plus %d gives %d.", a, b, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "Lie group dimension equals dimension of its Lie algebra", coordinates: "group coordinates and closed subgroup quotient", modelValidity: "finite-dimensional real Lie group with closed subgroup", limitingCase: "abelian torus product adds dimensions"},
			map[string]int{"a": a, "b": b})
	case "liegroup_quotient_dim":
		a := rng(4, 400)
		b := rng(1, a-1)
		ans := a - b
		return mk(kind, label, kp,
			fmt.Sprintf("G is a Lie group of dimension %d and H is a closed Lie subgroup of dimension %d. What is the dimension of the homogeneous space G/H?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The quotient dimension is group dimension %d minus subgroup dimension %d, which gives %d.", a, b, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "Lie group dimension equals dimension of its Lie algebra", coordinates: "group coordinates and closed subgroup quotient", modelValidity: "finite-dimensional real Lie group with closed subgroup", limitingCase: "abelian torus product adds dimensions"},
			map[string]int{"a": a, "b": b})
	case "liegroup_su_center_order":
		n := rng(2, 400)
		ans := n
		return mk(kind, label, kp,
			fmt.Sprintf("What is the order of the center of the special unitary group SU(n) for n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The center of SU(%d) consists of scalar matrices with nth power equal to one, so its order is %d.", n, ans),
			geoMeta{unit: "elements", dimension: "1", signConvention: "Lie group dimension equals dimension of its Lie algebra", coordinates: "group coordinates and closed subgroup quotient", modelValidity: "finite-dimensional real Lie group with closed subgroup", limitingCase: "abelian torus product adds dimensions"},
			map[string]int{"n": n})
	case "lieexp_nilpotent_entry":
		a := rng(1, 200)
		t := rng(2, 200)
		ans := a * t
		return mk(kind, label, kp,
			fmt.Sprintf("Let N be a 2 by 2 nilpotent matrix with N squared equal to zero and upper-right entry %d. The Lie group exponential satisfies exp(tN) = I + tN. What is the upper-right entry of exp(tN) when t = %d?", a, t),
			strconv.Itoa(ans),
			fmt.Sprintf("The upper-right entry of tN is t times %d, so with t = %d the entry is %d.", a, t, ans),
			geoMeta{unit: "matrix entry", dimension: "1", signConvention: "Lie group exponential uses time-one flow of left-invariant vector fields", coordinates: "Lie algebra matrix and local group coordinates", modelValidity: "finite-dimensional real matrix Lie group", limitingCase: "zero matrix maps to identity element"},
			map[string]int{"a": a, "t": t})
	case "lieexp_diagonal_logdet":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("For the diagonal matrix X = diag(%d,%d) in a matrix Lie algebra, the determinant of exp(X) equals exp of the trace. What is the natural logarithm of det(exp(X))?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The trace is %d plus %d, and the logarithm of det(exp(X)) is the trace, which gives %d.", a, b, ans),
			geoMeta{unit: "trace", dimension: "1", signConvention: "Lie group exponential uses time-one flow of left-invariant vector fields", coordinates: "Lie algebra matrix and local group coordinates", modelValidity: "finite-dimensional real matrix Lie group", limitingCase: "zero matrix maps to identity element"},
			map[string]int{"a": a, "b": b})
	case "lieexp_rotation_order":
		m := rng(2, 400)
		a := rng(1, m-1)
		ans := m / gcd(a, m)
		return mk(kind, label, kp,
			fmt.Sprintf("In SO(2), the element exp(2 pi a/m J) with a = %d and m = %d is a rotation by two pi a divided by m. What is the order of this element in SO(2)?", a, m),
			strconv.Itoa(ans),
			fmt.Sprintf("The order is m divided by the greatest common divisor of a and m, so %d divided by gcd(%d,%d) gives %d.", m, a, m, ans),
			geoMeta{unit: "order", dimension: "1", signConvention: "Lie group exponential uses time-one flow of left-invariant vector fields", coordinates: "Lie algebra matrix and local group coordinates", modelValidity: "finite-dimensional real matrix Lie group", limitingCase: "zero matrix maps to identity element"},
			map[string]int{"a": a, "m": m})
	case "liehom_rank_nullity":
		a := rng(3, 400)
		k := rng(1, a-1)
		b := rng(a-k, a-k+150)
		ans := a - k
		return mk(kind, label, kp,
			fmt.Sprintf("Let F be a Lie group homomorphism from a Lie group of dimension %d to a Lie group of dimension %d. If the kernel of F has dimension %d at the identity, what is the rank of the differential of F at the identity?", a, b, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Rank-nullity gives domain dimension %d minus kernel dimension %d, which is %d.", a, k, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "Lie functor preserves brackets and dimensions of kernels", coordinates: "Lie algebras at the identity of domain and target groups", modelValidity: "smooth Lie group homomorphism with finite-dimensional groups", limitingCase: "identity homomorphism has zero kernel dimension"},
			map[string]int{"a": a, "b": b, "k": k})
	case "liehom_torus_matrix_entries":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("A continuous Lie group homomorphism from the %d-dimensional torus to the %d-dimensional torus is determined by an integer matrix with %d rows and %d columns. How many integer entries does this matrix have?", a, b, b, a),
			strconv.Itoa(ans),
			fmt.Sprintf("The matrix has %d rows and %d columns, so it has %d times %d entries, giving %d.", b, a, b, a, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "Lie functor preserves brackets and dimensions of kernels", coordinates: "Lie algebras at the identity of domain and target groups", modelValidity: "smooth Lie group homomorphism with finite-dimensional groups", limitingCase: "identity homomorphism has zero kernel dimension"},
			map[string]int{"a": a, "b": b})
	case "liehom_circle_winding_kernel":
		k := rng(2, 400)
		ans := k
		return mk(kind, label, kp,
			fmt.Sprintf("The smooth group homomorphism on the circle sends z to z raised to exponent %d, a power map of winding number %d. What is the order of its kernel?", k, k),
			strconv.Itoa(ans),
			fmt.Sprintf("The kernel consists of %d roots of unity, so its order is %d.", k, ans),
			geoMeta{unit: "elements", dimension: "1", signConvention: "Lie functor preserves brackets and dimensions of kernels", coordinates: "Lie algebras at the identity of domain and target groups", modelValidity: "smooth Lie group homomorphism with finite-dimensional groups", limitingCase: "identity homomorphism has zero kernel dimension"},
			map[string]int{"k": k})
	case "liestheorems_quotient_dim":
		n := rng(3, 400)
		k := rng(1, n-1)
		ans := n - k
		return mk(kind, label, kp,
			fmt.Sprintf("A finite-dimensional Lie algebra g has dimension %d and an ideal h has dimension %d. By Lie correspondence the quotient Lie group integrates g/h. What is the dimension of g/h?", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Quotient dimension is algebra dimension %d minus ideal dimension %d, which gives %d.", n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "Lie correspondence preserves quotient dimensions and structure constants", coordinates: "Lie algebra bases and simply connected integrating group", modelValidity: "finite-dimensional real Lie algebra or simply connected Lie group", limitingCase: "abelian Lie algebra integrates to Euclidean space"},
			map[string]int{"n": n, "k": k})
	case "liestheorems_extension_parameters":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("By Lie's second theorem, a Lie algebra homomorphism from a Lie algebra of dimension %d to a Lie algebra of dimension %d is determined by the images of a basis. These images form a matrix with %d rows and %d columns. How many scalar parameters specify the homomorphism?", a, b, b, a),
			strconv.Itoa(ans),
			fmt.Sprintf("The basis images form a %d by %d matrix, so the parameter count is %d times %d, giving %d.", b, a, b, a, ans),
			geoMeta{unit: "parameters", dimension: "1", signConvention: "Lie correspondence preserves quotient dimensions and structure constants", coordinates: "Lie algebra bases and simply connected integrating group", modelValidity: "finite-dimensional real Lie algebra or simply connected Lie group", limitingCase: "abelian Lie algebra integrates to Euclidean space"},
			map[string]int{"a": a, "b": b})
	case "liestheorems_structure_constants":
		n := rng(2, 150)
		ans := n * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("A Lie bracket on an %d-dimensional real vector space is determined by structure constants indexed by three basis indices. How many raw structure constant slots are there before imposing antisymmetry?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Three independent index slots each have %d choices, so the raw count is %d cubed, giving %d.", n, n, ans),
			geoMeta{unit: "slots", dimension: "1", signConvention: "Lie correspondence preserves quotient dimensions and structure constants", coordinates: "Lie algebra bases and simply connected integrating group", modelValidity: "finite-dimensional real Lie algebra or simply connected Lie group", limitingCase: "abelian Lie algebra integrates to Euclidean space"},
			map[string]int{"n": n})
	case "liealgebras_so_dimension":
		n := rng(2, 500)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("The Lie algebra so(n) consists of skew-symmetric real matrices of size n by n. For n = %d, what is the dimension of so(n)?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A skew-symmetric %d by %d matrix is determined by its strict upper triangle, so the dimension is %d times %d minus one divided by two, giving %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "Lie bracket is alternating and satisfies the Jacobi identity", coordinates: "basis elements and span of bracket relations", modelValidity: "finite-dimensional real Lie algebra", limitingCase: "abelian Lie algebra has zero bracket"},
			map[string]int{"n": n})
	case "liealgebras_heisenberg_dimension":
		k := rng(1, 500)
		ans := 2*k + 1
		return mk(kind, label, kp,
			fmt.Sprintf("The Heisenberg Lie algebra with parameter k = %d has k pairs of generators with central commutators. What is the dimension of this Heisenberg Lie algebra?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("There are %d generator pairs plus one central element, so the dimension is two times %d plus one, giving %d.", k, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "Lie bracket is alternating and satisfies the Jacobi identity", coordinates: "basis elements and span of bracket relations", modelValidity: "finite-dimensional real Lie algebra", limitingCase: "abelian Lie algebra has zero bracket"},
			map[string]int{"k": k})
	case "liealgebras_jacobi_sum":
		a := rng(1, 250)
		b := rng(1, 250)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("In a Lie algebra the Jacobi identity gives [X,[Y,Z]] plus [Y,[Z,X]] plus [Z,[X,Y]] equals zero. Two of these terms equal %d W and %d W for a fixed vector W. What is the scalar coefficient of W in the third term?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("The three coefficients must sum to zero, so the third coefficient is minus the sum of %d and %d, giving %d.", a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "Lie bracket is alternating and satisfies the Jacobi identity", coordinates: "basis elements and span of bracket relations", modelValidity: "finite-dimensional real Lie algebra", limitingCase: "abelian Lie algebra has zero bracket"},
			map[string]int{"a": a, "b": b})
	case "bch_scaled_central_coeff":
		a := rng(2, 200)
		s := rng(2, 200)
		t := rng(2, 200)
		ans := s * t * a
		return mk(kind, label, kp,
			fmt.Sprintf("Let X and Y be Lie algebra elements with [X,Y] = %d Z and all further brackets involving Z equal to zero. For scaled elements sX and tY with s = %d and t = %d, the Baker-Campbell-Hausdorff formula gives log(exp(sX) exp(tY)) = sX + tY + (c/2) Z. What is c?", a, s, t),
			strconv.Itoa(ans),
			fmt.Sprintf("The commutator is [sX,tY] = st times [X,Y] = %d times %d times %d Z. The BCH half-term contributes c/2 Z, so c is %d.", s, t, a, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "BCH convention is log(exp X exp Y) with commutator half-term positive", coordinates: "Lie algebra elements and nested brackets", modelValidity: "nilpotent or small-norm elements of a finite-dimensional Lie algebra", limitingCase: "commuting elements truncate BCH to X + Y"},
			map[string]int{"a": a, "s": s, "t": t})
	case "bch_third_order_coeff":
		p := rng(1, 250)
		q := rng(1, 250)
		ans := p - q
		return mk(kind, label, kp,
			fmt.Sprintf("In a nilpotent Lie algebra, [X,Y] = Z, [X,Z] = %d W and [Y,Z] = %d W with W central. The degree-three Baker-Campbell-Hausdorff terms are one twelfth of [X,Z] minus one twelfth of [Y,Z]. What is twelve times their W-coefficient?", p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("Twelve times the degree-three coefficient is %d minus %d, which gives %d.", p, q, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "BCH convention is log(exp X exp Y) with commutator half-term positive", coordinates: "Lie algebra elements and nested brackets", modelValidity: "nilpotent or small-norm elements of a finite-dimensional Lie algebra", limitingCase: "commuting elements truncate BCH to X + Y"},
			map[string]int{"p": p, "q": q})
	case "bch_nilpotency_terms":
		k := rng(2, 500)
		ans := k
		return mk(kind, label, kp,
			fmt.Sprintf("A nilpotent Lie algebra has nilpotency class %d, so all brackets of length greater than k vanish. In the Baker-Campbell-Hausdorff series for log(exp X exp Y), how many homogeneous Lie-polynomial degree levels from degree one through k are nonzero?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Exactly the degree levels one through %d survive, so there are %d nonzero homogeneous levels.", k, ans),
			geoMeta{unit: "levels", dimension: "1", signConvention: "BCH convention is log(exp X exp Y) with commutator half-term positive", coordinates: "Lie algebra elements and nested brackets", modelValidity: "nilpotent or small-norm elements of a finite-dimensional Lie algebra", limitingCase: "commuting elements truncate BCH to X + Y"},
			map[string]int{"k": k})
	case "adjoint_matrix_entries":
		n := rng(2, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("For a Lie algebra of dimension %d, the adjoint operator of X is a linear endomorphism of the Lie algebra. In a chosen basis its matrix has %d rows and %d columns. How many entries does this adjoint matrix have?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("The adjoint matrix is %d by %d, so it has %d squared entries, giving %d.", n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "adjoint action is Ad_g X = g X g^{-1} for matrix groups", coordinates: "Lie algebra basis and adjoint operator matrix", modelValidity: "finite-dimensional real or complex Lie algebra", limitingCase: "abelian Lie algebra has zero ad and kernel equal to algebra"},
			map[string]int{"n": n})
	case "adjoint_su_dimension":
		n := rng(2, 500)
		ans := n*n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("The adjoint representation of SU(n) with n = %d acts on its Lie algebra su(n). What is the dimension of this representation space?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Lie algebra su(%d) has real dimension %d squared minus one, which gives %d.", n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "adjoint action is Ad_g X = g X g^{-1} for matrix groups", coordinates: "Lie algebra basis and adjoint operator matrix", modelValidity: "finite-dimensional real or complex Lie algebra", limitingCase: "abelian Lie algebra has zero ad and kernel equal to algebra"},
			map[string]int{"n": n})
	case "adjoint_heisenberg_kernel_dim":
		k := rng(1, 500)
		ans := 2 * k
		return mk(kind, label, kp,
			fmt.Sprintf("In the Heisenberg Lie algebra of dimension two k plus one with k = %d, the adjoint operator of X for a nonzero generator X in the first abelian direction has rank one. What is the dimension of its kernel?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("The total dimension is two times %d plus one and the rank is one, so the kernel dimension is two times %d, giving %d.", k, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "adjoint action is Ad_g X = g X g^{-1} for matrix groups", coordinates: "Lie algebra basis and adjoint operator matrix", modelValidity: "finite-dimensional real or complex Lie algebra", limitingCase: "abelian Lie algebra has zero ad and kernel equal to algebra"},
			map[string]int{"k": k})
	case "killing_sl2_diag_value":
		a := rng(1, 400)
		ans := 8 * a * a
		return mk(kind, label, kp,
			fmt.Sprintf("In sl(2,R) the Killing form satisfies B(X,Y) = 4 tr(XY). For the diagonal element H = diag(%d, -%d), what is B(H,H)?", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("The trace of H squared is %d squared plus %d squared, which is two times %d squared. Multiplying by four gives %d.", a, a, a, ans),
			geoMeta{unit: "bilinear form value", dimension: "1", signConvention: "Killing form B(X,Y) = tr(ad_X ad_Y) is symmetric", coordinates: "Lie algebra basis and Cartan diagonal element", modelValidity: "finite-dimensional Lie algebra over a field of characteristic zero", limitingCase: "abelian Lie algebra has zero Killing form"},
			map[string]int{"a": a})
	case "killing_su_coefficient":
		n := rng(2, 500)
		ans := 2 * n
		return mk(kind, label, kp,
			fmt.Sprintf("For su(n) with n = %d, the Killing form in the fundamental representation satisfies B(X,Y) = c tr(XY) for a constant c. What is c?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The dual Coxeter calculation for su(%d) gives coefficient two times %d, which is %d.", n, n, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "Killing form B(X,Y) = tr(ad_X ad_Y) is symmetric", coordinates: "Lie algebra basis and Cartan diagonal element", modelValidity: "finite-dimensional Lie algebra over a field of characteristic zero", limitingCase: "abelian Lie algebra has zero Killing form"},
			map[string]int{"n": n})
	case "killing_radical_rank":
		n := rng(3, 500)
		r := rng(1, n-1)
		ans := n - r
		return mk(kind, label, kp,
			fmt.Sprintf("A finite-dimensional Lie algebra of dimension %d has Killing form with radical of dimension %d. What is the rank of its Killing form?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Rank is dimension %d minus radical dimension %d, which gives %d.", n, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "Killing form B(X,Y) = tr(ad_X ad_Y) is symmetric", coordinates: "Lie algebra basis and Cartan diagonal element", modelValidity: "finite-dimensional Lie algebra over a field of characteristic zero", limitingCase: "abelian Lie algebra has zero Killing form"},
			map[string]int{"n": n, "r": r})
	case "roots_a_n_count":
		n := rng(1, 400)
		ans := n * (n + 1)
		return mk(kind, label, kp,
			fmt.Sprintf("The root system of type A has rank n and consists of roots standard basis differences in an (n+1)-dimensional space. For n = %d, how many roots does type A have?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("There are %d plus one coordinates, giving (n+1)n ordered roots, so %d times %d plus one gives %d.", n, n, n, ans),
			geoMeta{unit: "roots", dimension: "1", signConvention: "roots are nonzero weights of a Cartan subalgebra", coordinates: "root system in Euclidean weight space and Cartan matrix", modelValidity: "finite-dimensional complex semisimple Lie algebra", limitingCase: "rank one A_1 root system has two roots"},
			map[string]int{"n": n})
	case "roots_b_n_count":
		n := rng(1, 400)
		ans := 2 * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("The root system of type B has rank n and consists of short roots plus or minus basis vectors and long roots plus or minus combinations of basis vectors. For n = %d, how many roots does type B have?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("There are 2n short roots and 2n(n-1) long roots, totaling 2n squared. With n = %d this gives %d.", n, ans),
			geoMeta{unit: "roots", dimension: "1", signConvention: "roots are nonzero weights of a Cartan subalgebra", coordinates: "root system in Euclidean weight space and Cartan matrix", modelValidity: "finite-dimensional complex semisimple Lie algebra", limitingCase: "rank one A_1 root system has two roots"},
			map[string]int{"n": n})
	case "roots_cartan_matrix_entries":
		n := rng(1, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("The Cartan matrix of a simple complex Lie algebra of rank %d is an n by n integer matrix. How many entries does this Cartan matrix have?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("The Cartan matrix has %d rows and %d columns, so it has %d squared entries, giving %d.", n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "roots are nonzero weights of a Cartan subalgebra", coordinates: "root system in Euclidean weight space and Cartan matrix", modelValidity: "finite-dimensional complex semisimple Lie algebra", limitingCase: "rank one A_1 root system has two roots"},
			map[string]int{"n": n})
	}
	return mk(kind, label, kp, "Unknown differential geometry family", "0", "No family was selected.", geoMeta{}, nil)
}
