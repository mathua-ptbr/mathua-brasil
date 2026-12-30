package differentialgeometry

import (
	"encoding/json"
	"fmt"
	"math"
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
	"diffgeo.manifolds.smooth_atlas",
	"diffgeo.manifolds.smooth_maps",
	"diffgeo.manifolds.tangent_map",
	"diffgeo.manifolds.immersions_submersions",
	"diffgeo.manifolds.submanifolds",
	"diffgeo.manifolds.partitions_unity",
	"diffgeo.manifolds.cotangent_bundle",
	"diffgeo.manifolds.tensor_forms",
	"diffgeo.manifolds.lie_derivative",
	"diffgeo.manifolds.frobenius",
	"diffgeo.riemannian.metric",
	"diffgeo.riemannian.musical_iso",
	"diffgeo.riemannian.length_distance",
	"diffgeo.riemannian.levi_civita",
	"diffgeo.riemannian.parallel_transport",
	"diffgeo.riemannian.geodesics",
	"diffgeo.riemannian.exponential_map",
	"diffgeo.riemannian.normal_coordinates",
	"diffgeo.riemannian.completeness",
	"diffgeo.riemannian.hopf_rinow",
	"diffgeo.curvature.tensor",
	"diffgeo.curvature.sectional",
	"diffgeo.curvature.ricci",
	"diffgeo.curvature.scalar",
	"diffgeo.curvature.bianchi",
	"diffgeo.curvature.jacobi",
	"diffgeo.curvature.second_fundamental",
	"diffgeo.curvature.minimal",
	"diffgeo.curvature.gauss_bonnet",
	"diffgeo.curvature.comparison",
	"diffgeo.bundles.vector_bundles",
	"diffgeo.bundles.sections_frames",
	"diffgeo.bundles.principal",
	"diffgeo.bundles.associated",
	"diffgeo.bundles.connection",
	"diffgeo.bundles.curvature_form",
	"diffgeo.bundles.holonomy",
	"diffgeo.bundles.characteristic_classes",
	"diffgeo.bundles.chern_classes",
	"diffgeo.bundles.euler_class",
	"diffgeo.lie.matrix_groups",
	"diffgeo.lie.groups",
	"diffgeo.lie.exponential_group",
	"diffgeo.lie.homomorphisms",
	"diffgeo.lie.lies_theorems",
	"diffgeo.lie.algebras",
	"diffgeo.lie.bch",
	"diffgeo.lie.adjoint",
	"diffgeo.lie.killing_form",
	"diffgeo.lie.root_systems",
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
	if a == 0 {
		return 1
	}
	return a
}

func refMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func refSphereTrig(A, B, k int) int {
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

func factInt(t *testing.T, facts map[string]string, key string) int {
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

// recomputeIndependent recomputes every one of the 150 differential geometry
// families from Facts alone, without calling any formula helper in generators.go.
func recomputeIndependent(t *testing.T, facts map[string]string) int {
	t.Helper()
	gi := func(k string) int { return factInt(t, facts, k) }
	kind := facts["kind"]
	switch kind {
	case "atlas_jacobian_entries":
		n := gi("n")
		_ = n
		return n * n
	case "atlas_det_composition":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "atlas_overlap_pairs":
		n := gi("n")
		_ = n
		return n * (n - 1) / 2
	case "smoothmap_jacobian_entries":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		return m * n
	case "smoothmap_affine_det":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "smoothmap_circle_preimages":
		n := gi("n")
		_ = n
		return n
	case "tangentmap_jacobian_entries":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		return n * m
	case "tangentmap_pushforward_norm_sq":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a*a + b*b
	case "tangentmap_composition_trace":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c + b*d
	case "immersion_submersion_fiber_dim":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		return m - n
	case "immersion_kernel_dim":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return m - r
	case "immersion_normal_rank":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return b - a
	case "submanifold_level_dim":
		n := gi("n")
		_ = n
		k := gi("k")
		_ = k
		return n - k
	case "submanifold_sphere_dim":
		d := gi("d")
		_ = d
		return d - 1
	case "submanifold_codim":
		m := gi("m")
		_ = m
		c := gi("c")
		_ = c
		return m + c
	case "partition_derivative_cancel":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return -(a + b)
	case "partition_linear_weight_sum":
		n := gi("n")
		_ = n
		return n * (n + 1) / 2
	case "partition_product_bumps":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "cotangent_total_dim":
		n := gi("n")
		_ = n
		return 2 * n
	case "cotangent_pairing_value":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c + b*d
	case "cotangent_wedge_dim":
		n := gi("n")
		_ = n
		return n * (n - 1) / 2
	case "tensor_mixed_components":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		s := gi("s")
		_ = s
		return refPow(n, r+s)
	case "form_space_dimension":
		n := gi("n")
		_ = n
		k := gi("k")
		_ = k
		return refChoose(n, k)
	case "form_wedge_components":
		n := gi("n")
		_ = n
		p := gi("p")
		_ = p
		q := gi("q")
		_ = q
		return refChoose(n, p+q)
	case "liederivative_flow_translation":
		a := gi("a")
		_ = a
		x0 := gi("x0")
		_ = x0
		t := gi("t")
		_ = t
		return x0 + a*t
	case "liederivative_bracket_coefficient":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "liederivative_function_directional":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c + b*d
	case "frobenius_bracket_pairs":
		k := gi("k")
		_ = k
		return k * (k - 1) / 2
	case "frobenius_normal_conditions":
		n := gi("n")
		_ = n
		k := gi("k")
		_ = k
		return refChoose(k, 2) * (n - k)
	case "frobenius_pfaffian_rank":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return n - r
	case "metric_symmetric_components":
		n := gi("n")
		_ = n
		return n * (n + 1) / 2
	case "metric_diagonal_norm_sq":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c*c + b*d*d
	case "metric_diagonal_det":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a * b * c
	case "musical_flat_sum_components":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c + b*d
	case "musical_sharp_norm_sq":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return a*c*c + b*d*d
	case "musical_inner_product":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		e := gi("e")
		_ = e
		f := gi("f")
		_ = f
		return a*d + b*e + c*f
	case "length_pythagorean_segment":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return int(math.Round(math.Sqrt(float64(a*a + b*b))))
	case "length_circle_pi_multiple":
		r := gi("r")
		_ = r
		return 2 * r
	case "distance_circle_shortest_arc":
		L := gi("L")
		_ = L
		d := gi("d")
		_ = d
		return refMin(d, L-d)
	case "levicivita_polar_gamma_r":
		r := gi("r")
		_ = r
		return -r
	case "levicivita_symbol_count":
		n := gi("n")
		_ = n
		return n * n * (n + 1) / 2
	case "levicivita_scaled_polar_gamma":
		c := gi("c")
		_ = c
		r := gi("r")
		_ = r
		return -c * c * r
	case "parallel_transport_gauge_exponent":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "parallel_transport_sphere_excess":
		A := gi("A")
		_ = A
		B := gi("B")
		_ = B
		C := gi("C")
		_ = C
		return A + B + C - 180
	case "parallel_transport_curvature_area":
		K := gi("K")
		_ = K
		L := gi("L")
		_ = L
		W := gi("W")
		_ = W
		return K * L * W
	case "geodesic_sphere_semicircle_pi":
		R := gi("R")
		_ = R
		return R
	case "geodesic_angular_momentum":
		r := gi("r")
		_ = r
		omega := gi("omega")
		_ = omega
		return r * r * omega
	case "geodesic_flat_torus_winding":
		s := gi("s")
		_ = s
		return 5 * s
	case "expmap_flat_norm_sq":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		d := gi("d")
		_ = d
		return (a+c)*(a+c) + (b+d)*(b+d)
	case "expmap_sphere_chord_pi3":
		R := gi("R")
		_ = R
		return R
	case "expmap_sphere_injectivity_pi":
		R := gi("R")
		_ = R
		return R
	case "normal_taylor_raw_count":
		n := gi("n")
		_ = n
		return (n * (n + 1) / 2) * (n * (n + 1) / 2)
	case "normal_squared_distance":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a*a + b*b
	case "normal_metric_symmetry_constraints":
		n := gi("n")
		_ = n
		return n * n * (n + 1) / 2
	case "complete_sphere_period_pi":
		R := gi("R")
		_ = R
		return 2 * R
	case "complete_puncture_length":
		a := gi("a")
		_ = a
		return a
	case "complete_flat_torus_geodesic":
		a := gi("a")
		_ = a
		return a
	case "hopfrinow_sphere_diameter_pi":
		n := gi("n")
		_ = n
		R := gi("R")
		_ = R
		return R
	case "hopfrinow_cut_radius_torus":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return refMin(a, b) / 2
	case "hopfrinow_distance_pyth":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return int(math.Round(math.Sqrt(float64(a*a + b*b))))
	case "riemann_independent_components":
		n := gi("n")
		_ = n
		return n * n * (n*n - 1) / 12
	case "riemann_raw_components":
		n := gi("n")
		_ = n
		return n * n * n * n
	case "riemann_constant_curvature_scalar":
		n := gi("n")
		_ = n
		K := gi("K")
		_ = K
		return n * (n - 1) * K
	case "sectional_gram_ratio":
		N := gi("N")
		_ = N
		D := gi("D")
		_ = D
		return N / D
	case "sectional_surface_principal_product":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "sectional_sphere_inverse":
		R := gi("R")
		_ = R
		return R * R
	case "ricci_constant_unit_vector":
		n := gi("n")
		_ = n
		K := gi("K")
		_ = K
		return (n - 1) * K
	case "ricci_einstein_scalar":
		n := gi("n")
		_ = n
		lambda := gi("lambda")
		_ = lambda
		return n * lambda
	case "ricci_sphere_scaled":
		n := gi("n")
		_ = n
		R := gi("R")
		_ = R
		return n - 1
	case "scalar_constant_curvature":
		n := gi("n")
		_ = n
		K := gi("K")
		_ = K
		return n * (n - 1) * K
	case "scalar_surface_curvature_double":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return 2 * a * b
	case "scalar_product_manifold":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return m*(m-1)*a + n*(n-1)*b
	case "bianchi_cyclic_vector_sum":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return -(a + b)
	case "bianchi_div_ricci_half":
		a := gi("a")
		_ = a
		return a / 2
	case "bianchi_algebraic_dimension":
		n := gi("n")
		_ = n
		return n * n * (n*n - 1) / 12
	case "jacobi_flat_linear_value":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a + b*c
	case "jacobi_sphere_trig_component":
		A := gi("A")
		_ = A
		B := gi("B")
		_ = B
		k := gi("k")
		_ = k
		return refSphereTrig(A, B, k)
	case "jacobi_conjugate_sphere_multiplicity":
		n := gi("n")
		_ = n
		R := gi("R")
		_ = R
		return n - 1
	case "secondff_gauss_curvature":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "secondff_twice_mean":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a + b
	case "secondff_trace_general":
		n := gi("n")
		_ = n
		c := gi("c")
		_ = c
		return (n - 1) * c
	case "minimal_third_principal_sum":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return -(a + b)
	case "minimal_gauss_curvature_negative":
		a := gi("a")
		_ = a
		d := gi("d")
		_ = d
		return -a * a
	case "minimal_second_ff_norm_sq":
		a := gi("a")
		_ = a
		d := gi("d")
		_ = d
		return 2 * a * a
	case "gaussbonnet_genus_boundary":
		g := gi("g")
		_ = g
		b := gi("b")
		_ = b
		return 4 - 4*g - 2*b
	case "gaussbonnet_polygon_excess":
		n := gi("n")
		_ = n
		alpha := gi("alpha")
		_ = alpha
		return n*alpha - (n-2)*180
	case "gaussbonnet_annulus_curvature":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return b - a
	case "comparison_myers_diameter":
		n := gi("n")
		_ = n
		R := gi("R")
		_ = R
		return R
	case "comparison_volume_ratio":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return refPow(2, n)
	case "comparison_sectional_conjugate_bound":
		n := gi("n")
		_ = n
		R := gi("R")
		_ = R
		return R
	case "vectorbundle_total_dim":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return n + r
	case "vectorbundle_transition_entries":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return r * r
	case "vectorbundle_tensor_rank":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "sections_derivative_count":
		r := gi("r")
		_ = r
		n := gi("n")
		_ = n
		return r * n
	case "frames_matrix_entries":
		n := gi("n")
		_ = n
		return n * n
	case "frames_transition_det_diagonal":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a * b * c
	case "principal_total_dim":
		n := gi("n")
		_ = n
		d := gi("d")
		_ = d
		return n + d
	case "principal_orthogonal_fiber_dim":
		n := gi("n")
		_ = n
		return n * (n - 1) / 2
	case "principal_frame_total_dim":
		n := gi("n")
		_ = n
		return n + n*n
	case "associated_total_dim":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return n + r
	case "associated_end_dim":
		r := gi("r")
		_ = r
		return r * r
	case "associated_tensor_rank":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "connection_horizontal_dim":
		N := gi("N")
		_ = N
		d := gi("d")
		_ = d
		return N - d
	case "connection_form_components":
		n := gi("n")
		_ = n
		d := gi("d")
		_ = d
		return n * d
	case "connection_covariant_component":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a*c + b
	case "curvatureform_components":
		n := gi("n")
		_ = n
		d := gi("d")
		_ = d
		return n * (n - 1) / 2 * d
	case "curvatureform_abelian_d_coefficient":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a - b
	case "curvatureform_flux_rectangle":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a * b * c
	case "holonomy_cone_units":
		m := gi("m")
		_ = m
		n := gi("n")
		_ = n
		return n - m
	case "holonomy_sphere_triangle_excess":
		A := gi("A")
		_ = A
		B := gi("B")
		_ = B
		C := gi("C")
		_ = C
		return A + B + C - 180
	case "holonomy_full_gl_dimension":
		r := gi("r")
		_ = r
		return r * r
	case "charclass_chern_degree":
		r := gi("r")
		_ = r
		i := gi("i")
		_ = i
		return 2 * i
	case "charclass_pontryagin_degree":
		r := gi("r")
		_ = r
		i := gi("i")
		_ = i
		return 4 * i
	case "charclass_chern_total_components":
		r := gi("r")
		_ = r
		return r + 1
	case "chern_c1_sum":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a + b + c
	case "chern_c2_pairs":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a*b + a*c + b*c
	case "chern_top_product":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		c := gi("c")
		_ = c
		return a * b * c
	case "euler_genus_closed":
		g := gi("g")
		_ = g
		return 2 - 2*g
	case "euler_nonorientable_genus":
		k := gi("k")
		_ = k
		return 2 - k
	case "euler_genus_boundary":
		g := gi("g")
		_ = g
		b := gi("b")
		_ = b
		return 2 - 2*g - b
	case "matrixlie_so_dimension":
		n := gi("n")
		_ = n
		return n * (n - 1) / 2
	case "matrixlie_su_dimension":
		n := gi("n")
		_ = n
		return n*n - 1
	case "matrixlie_gl_dimension":
		n := gi("n")
		_ = n
		return n * n
	case "liegroup_torus_product_dim":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a + b
	case "liegroup_quotient_dim":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a - b
	case "liegroup_su_center_order":
		n := gi("n")
		_ = n
		return n
	case "lieexp_nilpotent_entry":
		a := gi("a")
		_ = a
		t := gi("t")
		_ = t
		return a * t
	case "lieexp_diagonal_logdet":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a + b
	case "lieexp_rotation_order":
		a := gi("a")
		_ = a
		m := gi("m")
		_ = m
		return m / refGCD(a, m)
	case "liehom_rank_nullity":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		k := gi("k")
		_ = k
		return a - k
	case "liehom_torus_matrix_entries":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "liehom_circle_winding_kernel":
		k := gi("k")
		_ = k
		return k
	case "liestheorems_quotient_dim":
		n := gi("n")
		_ = n
		k := gi("k")
		_ = k
		return n - k
	case "liestheorems_extension_parameters":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return a * b
	case "liestheorems_structure_constants":
		n := gi("n")
		_ = n
		return n * n * n
	case "liealgebras_so_dimension":
		n := gi("n")
		_ = n
		return n * (n - 1) / 2
	case "liealgebras_heisenberg_dimension":
		k := gi("k")
		_ = k
		return 2*k + 1
	case "liealgebras_jacobi_sum":
		a := gi("a")
		_ = a
		b := gi("b")
		_ = b
		return -(a + b)
	case "bch_scaled_central_coeff":
		a := gi("a")
		_ = a
		s := gi("s")
		_ = s
		t := gi("t")
		_ = t
		return s * t * a
	case "bch_third_order_coeff":
		p := gi("p")
		_ = p
		q := gi("q")
		_ = q
		return p - q
	case "bch_nilpotency_terms":
		k := gi("k")
		_ = k
		return k
	case "adjoint_matrix_entries":
		n := gi("n")
		_ = n
		return n * n
	case "adjoint_su_dimension":
		n := gi("n")
		_ = n
		return n*n - 1
	case "adjoint_heisenberg_kernel_dim":
		k := gi("k")
		_ = k
		return 2 * k
	case "killing_sl2_diag_value":
		a := gi("a")
		_ = a
		return 8 * a * a
	case "killing_su_coefficient":
		n := gi("n")
		_ = n
		return 2 * n
	case "killing_radical_rank":
		n := gi("n")
		_ = n
		r := gi("r")
		_ = r
		return n - r
	case "roots_a_n_count":
		n := gi("n")
		_ = n
		return n * (n + 1)
	case "roots_b_n_count":
		n := gi("n")
		_ = n
		return 2 * n * n
	case "roots_cartan_matrix_entries":
		n := gi("n")
		_ = n
		return n * n
	}
	t.Fatalf("unknown differential geometry kind %q", kind)
	return 0
}

var metaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "sign_convention": true,
	"coordinates": true, "model_validity": true, "limiting_case": true,
}

func TestDiffGeoAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)

	reg := generator.NewRegistry()
	Register(reg)
	seenKinds := map[string]bool{}

	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 differential geometry concepts, got %d", len(waveIDs))
	}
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
					t.Fatalf("%s kp%d: blank question, answer or explanation", id, kp)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				if p.Facts["kind"] == "" {
					t.Fatalf("%s kp%d: missing kind fact", id, kp)
				}
				seenKinds[p.Facts["kind"]] = true

				want := strconv.Itoa(recomputeIndependent(t, p.Facts))
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %q (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if metaKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): numeric input %s=%q missing from question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct concept-specific generator kinds, got %d", len(seenKinds))
	}
}

func TestDiffGeoInvariantsAndHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()

	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
	oxfordRE := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	doubleBS := regexp.MustCompile(`\\[A-Za-z]{2,}`)
	proseBraced := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCmd := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmph := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 15; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, m := range requiredMeta {
					if strings.TrimSpace(p.Facts[m]) == "" {
						t.Fatalf("%s kp%d: missing geometry metadata %q", id, kp, m)
					}
				}
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own answer %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty string", id, kp)
				}
				wrong := fmt.Sprintf("%.2f", av+13.75)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong %q for %q", id, kp, wrong, p.Answer)
				}
				if strings.Contains(p.Answer, ".") {
					near := fmt.Sprintf("%.3f", av+0.002)
					if nr := router.Grade(grader.GradingNumeric, p.Answer, near); !nr.Correct {
						t.Fatalf("%s kp%d: numeric grader rejected near %q for %q", id, kp, near, p.Answer)
					}
				}

				// Geometry-specific domain invariants.
				switch p.Facts["kind"] {
				case "distance_circle_shortest_arc", "hopfrinow_cut_radius_torus", "complete_puncture_length", "complete_flat_torus_geodesic", "geodesic_sphere_semicircle_pi", "length_circle_pi_multiple", "length_pythagorean_segment", "hopfrinow_distance_pyth":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): length %v must be positive", id, kp, p.Facts["kind"], av)
					}
				case "sectional_gram_ratio", "sectional_sphere_inverse", "secondff_gauss_curvature":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): positive sectional curvature expected, got %v", id, kp, p.Facts["kind"], av)
					}
				case "minimal_gauss_curvature_negative":
					if av >= 0 {
						t.Fatalf("%s kp%d (%s): minimal surface must have negative Gaussian curvature, got %v", id, kp, p.Facts["kind"], av)
					}
				case "euler_genus_closed":
					if av >= 2 {
						t.Fatalf("%s kp%d (%s): invalid Euler characteristic %v", id, kp, p.Facts["kind"], av)
					}
				case "lieexp_rotation_order":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): group element order must be positive, got %v", id, kp, p.Facts["kind"], av)
					}
				case "roots_a_n_count", "roots_b_n_count", "roots_cartan_matrix_entries", "charclass_chern_degree", "charclass_pontryagin_degree", "charclass_chern_total_components":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): positive structure count expected, got %v", id, kp, p.Facts["kind"], av)
					}
				}

				for k, v := range p.Facts {
					if metaKeys[k] {
						continue
					}
					if _, err := strconv.ParseFloat(v, 64); err != nil {
						t.Fatalf("%s kp%d: non-numeric input fact %s=%q", id, kp, k, v)
					}
				}

				for _, pair := range []struct{ name, text string }{{"Question", p.Question}, {"Explanation", p.Explanation}} {
					if doubleBS.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, pair.name, pair.text)
					}
					if emojiRE.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, pair.name, pair.text)
					}
					for _, line := range strings.Split(pair.text, "\n") {
						if loc := oxfordRE.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, pair.name, line)
						}
					}
					canon := latex.Canonicalize(pair.text, latex.Generators)
					for _, r := range latexnorm.Scan(canon) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						shapes := []*regexp.Regexp{proseBraced, proseCmd, proseEmph}
						if pair.name == "Question" {
							shapes = append(shapes, proseScript)
						}
						for _, re := range shapes {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw prose LaTeX %q in %q (canon %q)", id, kp, pair.name, hit, r.Content, canon)
							}
						}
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
	router := grader.NewRouter()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})
	labels := map[string]string{}
	for _, wc := range diffGeoConcepts {
		labels[wc.id] = wc.label
	}

	// 1. Quality gate: zero rejects and zero warnings across all 50 x 3 KPs (5 draws each).
	for _, id := range waveIDs {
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
					Domain:       "differential_geometry",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d (%s): quality disposition=%s findings=%v (Q=%q A=%q EX=%q)", id, kp, p.Facts["kind"], res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness (KP1 != KP2 != KP3 under same seed) and >= 5 distinct in 12 draws per KP.
	for i, id := range waveIDs {
		var qKP [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(7000 + i))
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

	// 3. Variety floors from ../all/variety_baseline.json across 5 runs of 60 draws.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety baseline: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety baseline: %v", err)
	}
	reg.SetQualityGate(false)
	for _, id := range waveIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		lowest := 61
		best := 0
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
