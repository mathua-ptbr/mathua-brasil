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
	{id: "diffgeo.manifolds.smooth_atlas", label: "Atlas diferenciáveis e aplicações de transição", kinds: [3]string{"atlas_jacobian_entries", "atlas_det_composition", "atlas_overlap_pairs"}},
	{id: "diffgeo.manifolds.smooth_maps", label: "Aplicações diferenciáveis e difeomorfismos", kinds: [3]string{"smoothmap_jacobian_entries", "smoothmap_affine_det", "smoothmap_circle_preimages"}},
	{id: "diffgeo.manifolds.tangent_map", label: "Aplicações tangentes e diferenciais", kinds: [3]string{"tangentmap_jacobian_entries", "tangentmap_pushforward_norm_sq", "tangentmap_composition_trace"}},
	{id: "diffgeo.manifolds.immersions_submersions", label: "Imersões e submersões", kinds: [3]string{"immersion_submersion_fiber_dim", "immersion_kernel_dim", "immersion_normal_rank"}},
	{id: "diffgeo.manifolds.submanifolds", label: "Subvariedades mergulhadas e conjuntos de nível", kinds: [3]string{"submanifold_level_dim", "submanifold_sphere_dim", "submanifold_codim"}},
	{id: "diffgeo.manifolds.partitions_unity", label: "Partições diferenciáveis da unidade", kinds: [3]string{"partition_derivative_cancel", "partition_linear_weight_sum", "partition_product_bumps"}},
	{id: "diffgeo.manifolds.cotangent_bundle", label: "Fibrado cotangente", kinds: [3]string{"cotangent_total_dim", "cotangent_pairing_value", "cotangent_wedge_dim"}},
	{id: "diffgeo.manifolds.tensor_forms", label: "Fibrados tensoriais e formas diferenciais", kinds: [3]string{"tensor_mixed_components", "form_space_dimension", "form_wedge_components"}},
	{id: "diffgeo.manifolds.lie_derivative", label: "Derivada de Lie e fluxos", kinds: [3]string{"liederivative_flow_translation", "liederivative_bracket_coefficient", "liederivative_function_directional"}},
	{id: "diffgeo.manifolds.frobenius", label: "Teorema de Frobenius e distribuições", kinds: [3]string{"frobenius_bracket_pairs", "frobenius_normal_conditions", "frobenius_pfaffian_rank"}},
	{id: "diffgeo.riemannian.metric", label: "Métricas riemannianas", kinds: [3]string{"metric_symmetric_components", "metric_diagonal_norm_sq", "metric_diagonal_det"}},
	{id: "diffgeo.riemannian.musical_iso", label: "Isomorfismos musicais", kinds: [3]string{"musical_flat_sum_components", "musical_sharp_norm_sq", "musical_inner_product"}},
	{id: "diffgeo.riemannian.length_distance", label: "Comprimento e distância", kinds: [3]string{"length_pythagorean_segment", "length_circle_pi_multiple", "distance_circle_shortest_arc"}},
	{id: "diffgeo.riemannian.levi_civita", label: "Conexão de Levi-Civita", kinds: [3]string{"levicivita_polar_gamma_r", "levicivita_symbol_count", "levicivita_scaled_polar_gamma"}},
	{id: "diffgeo.riemannian.parallel_transport", label: "Transporte paralelo", kinds: [3]string{"parallel_transport_gauge_exponent", "parallel_transport_sphere_excess", "parallel_transport_curvature_area"}},
	{id: "diffgeo.riemannian.geodesics", label: "Geodésicas em variedades riemannianas", kinds: [3]string{"geodesic_sphere_semicircle_pi", "geodesic_angular_momentum", "geodesic_flat_torus_winding"}},
	{id: "diffgeo.riemannian.exponential_map", label: "Aplicação exponencial de uma variedade riemanniana", kinds: [3]string{"expmap_flat_norm_sq", "expmap_sphere_chord_pi3", "expmap_sphere_injectivity_pi"}},
	{id: "diffgeo.riemannian.normal_coordinates", label: "Coordenadas normais e lema de Gauss", kinds: [3]string{"normal_taylor_raw_count", "normal_squared_distance", "normal_metric_symmetry_constraints"}},
	{id: "diffgeo.riemannian.completeness", label: "Completude métrica de variedades riemannianas", kinds: [3]string{"complete_sphere_period_pi", "complete_puncture_length", "complete_flat_torus_geodesic"}},
	{id: "diffgeo.riemannian.hopf_rinow", label: "Teorema de Hopf-Rinow", kinds: [3]string{"hopfrinow_sphere_diameter_pi", "hopfrinow_cut_radius_torus", "hopfrinow_distance_pyth"}},
	{id: "diffgeo.curvature.tensor", label: "Tensor de curvatura em uma variedade", kinds: [3]string{"riemann_independent_components", "riemann_raw_components", "riemann_constant_curvature_scalar"}},
	{id: "diffgeo.curvature.sectional", label: "Curvatura seccional", kinds: [3]string{"sectional_gram_ratio", "sectional_surface_principal_product", "sectional_sphere_inverse"}},
	{id: "diffgeo.curvature.ricci", label: "Curvatura de Ricci", kinds: [3]string{"ricci_constant_unit_vector", "ricci_einstein_scalar", "ricci_sphere_scaled"}},
	{id: "diffgeo.curvature.scalar", label: "Curvatura escalar", kinds: [3]string{"scalar_constant_curvature", "scalar_surface_curvature_double", "scalar_product_manifold"}},
	{id: "diffgeo.curvature.bianchi", label: "Identidades de Bianchi", kinds: [3]string{"bianchi_cyclic_vector_sum", "bianchi_div_ricci_half", "bianchi_algebraic_dimension"}},
	{id: "diffgeo.curvature.jacobi", label: "Campos de Jacobi", kinds: [3]string{"jacobi_flat_linear_value", "jacobi_sphere_trig_component", "jacobi_conjugate_sphere_multiplicity"}},
	{id: "diffgeo.curvature.second_fundamental", label: "Segunda forma fundamental", kinds: [3]string{"secondff_gauss_curvature", "secondff_twice_mean", "secondff_trace_general"}},
	{id: "diffgeo.curvature.minimal", label: "Subvariedades minimais e curvatura média", kinds: [3]string{"minimal_third_principal_sum", "minimal_gauss_curvature_negative", "minimal_second_ff_norm_sq"}},
	{id: "diffgeo.curvature.gauss_bonnet", label: "Teorema de Gauss-Bonnet", kinds: [3]string{"gaussbonnet_genus_boundary", "gaussbonnet_polygon_excess", "gaussbonnet_annulus_curvature"}},
	{id: "diffgeo.curvature.comparison", label: "Teoremas de comparação e Bonnet-Myers", kinds: [3]string{"comparison_myers_diameter", "comparison_volume_ratio", "comparison_sectional_conjugate_bound"}},
	{id: "diffgeo.bundles.vector_bundles", label: "Fibrados vetoriais", kinds: [3]string{"vectorbundle_total_dim", "vectorbundle_transition_entries", "vectorbundle_tensor_rank"}},
	{id: "diffgeo.bundles.sections_frames", label: "Seções e referenciais locais", kinds: [3]string{"sections_derivative_count", "frames_matrix_entries", "frames_transition_det_diagonal"}},
	{id: "diffgeo.bundles.principal", label: "G-fibrados principais", kinds: [3]string{"principal_total_dim", "principal_orthogonal_fiber_dim", "principal_frame_total_dim"}},
	{id: "diffgeo.bundles.associated", label: "Fibrados associados e representações", kinds: [3]string{"associated_total_dim", "associated_end_dim", "associated_tensor_rank"}},
	{id: "diffgeo.bundles.connection", label: "Conexões de Ehresmann em fibrados principais", kinds: [3]string{"connection_horizontal_dim", "connection_form_components", "connection_covariant_component"}},
	{id: "diffgeo.bundles.curvature_form", label: "Formas de curvatura em fibrados", kinds: [3]string{"curvatureform_components", "curvatureform_abelian_d_coefficient", "curvatureform_flux_rectangle"}},
	{id: "diffgeo.bundles.holonomy", label: "Holonomia de conexões", kinds: [3]string{"holonomy_cone_units", "holonomy_sphere_triangle_excess", "holonomy_full_gl_dimension"}},
	{id: "diffgeo.bundles.characteristic_classes", label: "Introdução às classes características", kinds: [3]string{"charclass_chern_degree", "charclass_pontryagin_degree", "charclass_chern_total_components"}},
	{id: "diffgeo.bundles.chern_classes", label: "Classes de Chern e teoria de Chern-Weil", kinds: [3]string{"chern_c1_sum", "chern_c2_pairs", "chern_top_product"}},
	{id: "diffgeo.bundles.euler_class", label: "Classe de Euler e Gauss-Bonnet", kinds: [3]string{"euler_genus_closed", "euler_nonorientable_genus", "euler_genus_boundary"}},
	{id: "diffgeo.lie.matrix_groups", label: "Grupos de Lie matriciais", kinds: [3]string{"matrixlie_so_dimension", "matrixlie_su_dimension", "matrixlie_gl_dimension"}},
	{id: "diffgeo.lie.groups", label: "Grupos de Lie abstratos", kinds: [3]string{"liegroup_torus_product_dim", "liegroup_quotient_dim", "liegroup_su_center_order"}},
	{id: "diffgeo.lie.exponential_group", label: "Aplicação exponencial de um grupo de Lie", kinds: [3]string{"lieexp_nilpotent_entry", "lieexp_diagonal_logdet", "lieexp_rotation_order"}},
	{id: "diffgeo.lie.homomorphisms", label: "Homomorfismos de grupos de Lie e functor de Lie", kinds: [3]string{"liehom_rank_nullity", "liehom_torus_matrix_entries", "liehom_circle_winding_kernel"}},
	{id: "diffgeo.lie.lies_theorems", label: "Os três teoremas de Lie", kinds: [3]string{"liestheorems_quotient_dim", "liestheorems_extension_parameters", "liestheorems_structure_constants"}},
	{id: "diffgeo.lie.algebras", label: "Álgebras de Lie e colchete de Lie", kinds: [3]string{"liealgebras_so_dimension", "liealgebras_heisenberg_dimension", "liealgebras_jacobi_sum"}},
	{id: "diffgeo.lie.bch", label: "Fórmula de Baker-Campbell-Hausdorff", kinds: [3]string{"bch_scaled_central_coeff", "bch_third_order_coeff", "bch_nilpotency_terms"}},
	{id: "diffgeo.lie.adjoint", label: "Representações adjunta e coadjunta", kinds: [3]string{"adjoint_matrix_entries", "adjoint_su_dimension", "adjoint_heisenberg_kernel_dim"}},
	{id: "diffgeo.lie.killing_form", label: "Forma de Killing e álgebras de Lie semissimples", kinds: [3]string{"killing_sl2_diag_value", "killing_su_coefficient", "killing_radical_rank"}},
	{id: "diffgeo.lie.root_systems", label: "Sistemas de raízes e matrizes de Cartan", kinds: [3]string{"roots_a_n_count", "roots_b_n_count", "roots_cartan_matrix_entries"}},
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
			fmt.Sprintf("Em uma variedade diferenciável de dimensão %d, um mapa de transição de cartas é uma aplicação diferenciável entre subconjuntos abertos do mesmo espaço de coordenadas. Sua matriz jacobiana em um ponto tem %d linhas e %d colunas. Quantas entradas tem essa matriz jacobiana?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("O jacobiano de um mapa de transição em dimensão %d é uma matriz %d por %d, então tem %d vezes %d entradas. Isso dá %d.", n, n, n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "a orientação da transição de cartas é rastreada pelo determinante jacobiano absoluto", coordinates: "cartas de coordenadas locais em uma n-variedade", modelValidity: "atlas finito diferenciável de uma n-variedade com n >= 1", limitingCase: "recuperação de cartas euclidianas planas à medida que os jacobianos de transição se tornam constantes"},
			map[string]int{"n": n})
	case "atlas_det_composition":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Duas transições de cartas sucessivas em uma variedade diferenciável têm determinantes jacobianos %d e %d em pontos de sobreposição correspondentes. Pela regra da cadeia, qual é o determinante do jacobiano da transição composta?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O determinante de uma composição é o produto dos determinantes, então o determinante composto é %d vezes %d, o que dá %d.", a, b, ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "a orientação da transição de cartas é rastreada pelo determinante jacobiano absoluto", coordinates: "cartas de coordenadas locais em uma n-variedade", modelValidity: "atlas finito diferenciável de uma n-variedade com n >= 1", limitingCase: "recuperação de cartas euclidianas planas à medida que os jacobianos de transição se tornam constantes"},
			map[string]int{"a": a, "b": b})
	case "atlas_overlap_pairs":
		n := rng(4, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Um atlas diferenciável em uma variedade compacta consiste em %d cartas de coordenadas. Uma verificação de compatibilidade de cociclo é imposta a cada par não ordenado de cartas distintas. Quantos pares não ordenados de cartas devem ser verificados?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O número de pares não ordenados de %d cartas é %d vezes %d menos um dividido por dois, o que dá %d.", n, n, n, ans),
			geoMeta{unit: "pairs", dimension: "1", signConvention: "a orientação da transição de cartas é rastreada pelo determinante jacobiano absoluto", coordinates: "cartas de coordenadas locais em uma n-variedade", modelValidity: "atlas finito diferenciável de uma n-variedade com n >= 1", limitingCase: "recuperação de cartas euclidianas planas à medida que os jacobianos de transição se tornam constantes"},
			map[string]int{"n": n})
	case "smoothmap_jacobian_entries":
		m := rng(2, 150)
		n := rng(2, 150)
		ans := m * n
		return mk(kind, label, kp,
			fmt.Sprintf("Uma aplicação diferenciável f do espaço euclidiano %d-dimensional para o espaço euclidiano %d-dimensional tem diferencial Df em um ponto representada por uma matriz %d por %d. Quantas entradas tem essa matriz?", m, n, n, m),
			strconv.Itoa(ans),
			fmt.Sprintf("A aplicação diferencial vai de um espaço tangente %d-dimensional para um espaço tangente %d-dimensional, então sua matriz tem %d vezes %d entradas. Isso dá %d.", m, n, n, m, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "os sinais de aplicação diferenciável e difeomorfismo seguem a orientação padrão de R^m e R^n", coordinates: "coordenadas euclidianas do domínio e do contradomínio em torno de um ponto", modelValidity: "aplicações diferenciáveis entre variedades de dimensão finita", limitingCase: "o limite da aplicação identidade recupera as contagens de dimensão dadas"},
			map[string]int{"m": m, "n": n})
	case "smoothmap_affine_det":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Um difeomorfismo F do plano euclidiano é dado por F(x,y) = (%d x, %d y). Calcule o determinante de sua diferencial em qualquer ponto.", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A diferencial é a aplicação linear diagonal com entradas %d e %d, então seu determinante é %d vezes %d, o que dá %d.", a, b, a, b, ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "os sinais de aplicação diferenciável e difeomorfismo seguem a orientação padrão de R^m e R^n", coordinates: "coordenadas euclidianas do domínio e do contradomínio em torno de um ponto", modelValidity: "aplicações diferenciáveis entre variedades de dimensão finita", limitingCase: "o limite da aplicação identidade recupera as contagens de dimensão dadas"},
			map[string]int{"a": a, "b": b})
	case "smoothmap_circle_preimages":
		n := rng(2, 300)
		ans := n
		return mk(kind, label, kp,
			fmt.Sprintf("A aplicação potência diferenciável f no círculo envia z para z elevado ao expoente %d. Quantas pré-imagens tem um valor regular sob essa aplicação de grau %d?", n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma cobertura de grau %d do círculo tem %d pré-imagens sobre cada valor regular, o que dá %d.", n, n, ans),
			geoMeta{unit: "points", dimension: "1", signConvention: "os sinais de aplicação diferenciável e difeomorfismo seguem a orientação padrão de R^m e R^n", coordinates: "coordenadas euclidianas do domínio e do contradomínio em torno de um ponto", modelValidity: "aplicações diferenciáveis entre variedades de dimensão finita", limitingCase: "o limite da aplicação identidade recupera as contagens de dimensão dadas"},
			map[string]int{"n": n})
	case "tangentmap_jacobian_entries":
		m := rng(2, 150)
		n := rng(2, 150)
		ans := n * m
		return mk(kind, label, kp,
			fmt.Sprintf("Para uma aplicação suave f do espaço euclidiano de dimensão %d no espaço euclidiano de dimensão %d, a diferencial em p é uma aplicação linear entre espaços tangentes. Em coordenadas padrão, sua matriz tem %d linhas e %d colunas. Quantas entradas tem a matriz da diferencial?", m, n, n, m),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz da diferencial tem %d linhas e %d colunas, então tem %d vezes %d entradas, o que dá %d.", n, m, n, m, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "a diferencial atua sobre vetores tangentes no sentido direto", coordinates: "espaços tangentes em coordenadas locais em um ponto p", modelValidity: "aplicações suaves entre variedades diferenciáveis de dimensão finita", limitingCase: "limite de aplicação linear com coeficientes constantes"},
			map[string]int{"m": m, "n": n})
	case "tangentmap_pushforward_norm_sq":
		a := rng(2, 120)
		b := rng(2, 120)
		ans := a*a + b*b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma aplicação diferencial linear Df no plano euclidiano envia o vetor tangente (1,1) no vetor (%d,%d). Qual é a norma euclidiana ao quadrado de Df(1,1)?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A norma ao quadrado é a soma dos quadrados das coordenadas: %d ao quadrado mais %d ao quadrado, o que dá %d.", a, b, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "1", signConvention: "a diferencial atua sobre vetores tangentes no sentido direto", coordinates: "espaços tangentes em coordenadas locais em um ponto p", modelValidity: "aplicações suaves entre variedades diferenciáveis de dimensão finita", limitingCase: "limite de aplicação linear com coeficientes constantes"},
			map[string]int{"a": a, "b": b})
	case "tangentmap_composition_trace":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 120)
		d := rng(1, 120)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("Duas aplicações diferenciais diagonais no plano euclidiano são Df = diag(%d,%d) e Dg = diag(%d,%d). Calcule o traço da diferencial composta Dg composta com Df.", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz composta é diag(%d vezes %d, %d vezes %d). Seu traço é a soma das entradas diagonais, o que dá %d.", a, c, b, d, ans),
			geoMeta{unit: "trace", dimension: "1", signConvention: "a diferencial atua sobre vetores tangentes no sentido direto", coordinates: "espaços tangentes em coordenadas locais em um ponto p", modelValidity: "aplicações suaves entre variedades diferenciáveis de dimensão finita", limitingCase: "limite de aplicação linear com coeficientes constantes"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "immersion_submersion_fiber_dim":
		m := rng(4, 180)
		n := rng(1, m-1)
		ans := m - n
		return mk(kind, label, kp,
			fmt.Sprintf("Uma submersão suave F do espaço euclidiano de dimensão %d sobre o espaço euclidiano de dimensão %d tem posto %d em todos os pontos. Pelo teorema do valor regular, qual é a dimensão de um conjunto de nível de F?", m, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Um conjunto de nível regular de uma submersão de um espaço de dimensão %d em um espaço de dimensão %d tem dimensão %d menos %d, o que dá %d.", m, n, m, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "posto e dimensões das fibras são não negativos", coordinates: "coordenadas da fonte, do alvo e do conjunto de nível regular", modelValidity: "aplicação de posto constante com hipótese de imersão ou submersão", limitingCase: "posto igual à dimensão do domínio recupera o caso de imersão"},
			map[string]int{"m": m, "n": n})
	case "immersion_kernel_dim":
		m := rng(4, 200)
		n := rng(2, 200)
		r := rng(1, m)
		ans := m - r
		return mk(kind, label, kp,
			fmt.Sprintf("Uma aplicação suave F do espaço euclidiano de dimensão %d no espaço euclidiano de dimensão %d tem diferencial de posto %d em um ponto. Qual é a dimensão do núcleo de dF nesse ponto?", m, n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Pelo teorema do posto e da nulidade, a dimensão do núcleo é a dimensão do domínio %d menos o posto %d, o que dá %d.", m, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "posto e dimensões das fibras são não negativos", coordinates: "coordenadas da fonte, do alvo e do conjunto de nível regular", modelValidity: "aplicação de posto constante com hipótese de imersão ou submersão", limitingCase: "posto igual à dimensão do domínio recupera o caso de imersão"},
			map[string]int{"m": m, "n": n, "r": r})
	case "immersion_normal_rank":
		a := rng(2, 160)
		b := rng(a+1, a+120)
		ans := b - a
		return mk(kind, label, kp,
			fmt.Sprintf("Uma imersão aplica uma variedade diferenciável de dimensão %d no espaço euclidiano de dimensão %d. Qual é o posto de seu fibrado normal?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O fibrado tangente tem posto %d dentro do fibrado ambiente de dimensão %d, então o fibrado normal tem posto %d menos %d, o que dá %d.", a, b, b, a, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "posto e dimensões das fibras são não negativos", coordinates: "coordenadas da fonte, do alvo e do conjunto de nível regular", modelValidity: "aplicação de posto constante com hipótese de imersão ou submersão", limitingCase: "posto igual à dimensão do domínio recupera o caso de imersão"},
			map[string]int{"a": a, "b": b})
	case "submanifold_level_dim":
		n := rng(3, 180)
		k := rng(1, n-1)
		ans := n - k
		return mk(kind, label, kp,
			fmt.Sprintf("Um conjunto de nível regular de uma submersão F do espaço euclidiano de dimensão %d no espaço euclidiano de dimensão %d é uma subvariedade mergulhada do espaço euclidiano de dimensão %d. Qual é sua dimensão?", n, k, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do conjunto de nível é a dimensão ambiente %d menos o número %d de equações independentes, o que dá %d.", n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a codimensão do conjunto de nível é igual ao número de equações independentes", coordinates: "espaço euclidiano ambiente e fatia coordenada normal ao conjunto de nível", modelValidity: "valor regular de uma aplicação suave com diferencial sobrejetora", limitingCase: "codimensão zero recupera o espaço ambiente"},
			map[string]int{"n": n, "k": k})
	case "submanifold_sphere_dim":
		d := rng(3, 200)
		ans := d - 1
		return mk(kind, label, kp,
			fmt.Sprintf("No espaço euclidiano de dimensão %d, a esfera unitária definida pela equação soma dos quadrados das coordenadas igual a 1 é um conjunto de nível regular. Qual é sua dimensão?", d),
			strconv.Itoa(ans),
			fmt.Sprintf("A esfera é um conjunto de nível regular de uma equação em %d dimensões, então tem dimensão %d menos um, o que dá %d.", d, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a codimensão do conjunto de nível é igual ao número de equações independentes", coordinates: "espaço euclidiano ambiente e fatia coordenada normal ao conjunto de nível", modelValidity: "valor regular de uma aplicação suave com diferencial sobrejetora", limitingCase: "codimensão zero recupera o espaço ambiente"},
			map[string]int{"d": d})
	case "submanifold_codim":
		m := rng(2, 200)
		c := rng(1, 120)
		ans := m + c
		return mk(kind, label, kp,
			fmt.Sprintf("Uma subvariedade mergulhada de um espaço euclidiano tem dimensão %d e codimensão %d. Qual é a dimensão do espaço euclidiano ambiente?", m, c),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão ambiente é a dimensão da subvariedade mais a codimensão, então %d mais %d dá %d.", m, c, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a codimensão do conjunto de nível é igual ao número de equações independentes", coordinates: "espaço euclidiano ambiente e fatia coordenada normal ao conjunto de nível", modelValidity: "valor regular de uma aplicação suave com diferencial sobrejetora", limitingCase: "codimensão zero recupera o espaço ambiente"},
			map[string]int{"m": m, "c": c})
	case "partition_derivative_cancel":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade, uma partição suave da unidade tem três funções. Ao longo de um vetor tangente, as derivadas direcionais das duas primeiras funções são %d e %d. Como as três funções somam um, qual é a derivada direcional da terceira função?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivando a identidade de que as três funções da partição somam um, obtém-se derivada total zero. Assim, a terceira derivada é menos a soma das duas primeiras, o que dá %d.", ans),
			geoMeta{unit: "derivada escalar", dimension: "1", signConvention: "os pesos são não negativos e somam um", coordinates: "suportes de cobertura aberta e direções tangentes locais", modelValidity: "partição da unidade suave localmente finita subordinada a uma cobertura aberta", limitingCase: "limite de suporte único recupera peso um"},
			map[string]int{"a": a, "b": b})
	case "partition_linear_weight_sum":
		n := rng(4, 500)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Uma partição finita da unidade usa %d funções cujos pesos positivos não normalizados são os inteiros de um até %d. Qual é a soma desses pesos não normalizados antes da normalização?", n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma aritmética de um até %d é %d vezes %d mais um dividido por dois, o que dá %d.", n, n, n, ans),
			geoMeta{unit: "unidades de peso", dimension: "1", signConvention: "os pesos são não negativos e somam um", coordinates: "suportes de cobertura aberta e direções tangentes locais", modelValidity: "partição da unidade suave localmente finita subordinada a uma cobertura aberta", limitingCase: "limite de suporte único recupera peso um"},
			map[string]int{"n": n})
	case "partition_product_bumps":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade produto, uma cobertura usa %d cartas no primeiro fator e %d cartas no segundo fator. Uma partição da unidade produto forma um produto de bumps para cada par ordenado de cartas. Quantos produtos de bumps há na família?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada uma das %d cartas no primeiro fator se emparelha com cada uma das %d cartas no segundo, então a partição produto tem %d vezes %d produtos de bumps, o que dá %d.", a, b, a, b, ans),
			geoMeta{unit: "products", dimension: "1", signConvention: "os pesos são não negativos e somam um", coordinates: "suportes de cobertura aberta e direções tangentes locais", modelValidity: "partição da unidade suave localmente finita subordinada a uma cobertura aberta", limitingCase: "limite de suporte único recupera peso um"},
			map[string]int{"a": a, "b": b})
	case "cotangent_total_dim":
		n := rng(2, 300)
		ans := 2 * n
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade suave %d-dimensional, qual é a dimensão do espaço total do fibrado cotangente?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O fibrado cotangente tem dimensão da base %d e dimensão da fibra %d, então seu espaço total tem dimensão duas vezes %d, o que dá %d.", n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "covetores agem sobre vetores tangentes por avaliação", coordinates: "coordenadas da fibra cotangente sobre um ponto da variedade", modelValidity: "fibrado cotangente suave T*M de uma variedade de dimensão finita", limitingCase: "limite formal de posto zero é excluído"},
			map[string]int{"n": n})
	case "cotangent_pairing_value":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		d := rng(1, 200)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("Em um ponto de uma variedade, um covetor tem componentes locais (%d,%d) e um vetor tangente tem componentes (%d,%d). Qual é o valor do emparelhamento canônico covetor-vetor?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("O emparelhamento é a soma dos produtos componente a componente, então é igual a %d vezes %d mais %d vezes %d, o que dá %d.", a, c, b, d, ans),
			geoMeta{unit: "valor escalar", dimension: "1", signConvention: "covetores agem sobre vetores tangentes por avaliação", coordinates: "coordenadas da fibra cotangente sobre um ponto da variedade", modelValidity: "fibrado cotangente suave T*M de uma variedade de dimensão finita", limitingCase: "limite formal de posto zero é excluído"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "cotangent_wedge_dim":
		n := rng(3, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Em um ponto de uma variedade %d-dimensional, a fibra da segunda potência exterior do espaço cotangente consiste em 2-formas alternadas. Quantas componentes independentes tem tal 2-forma?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("2-formas alternadas correspondem a matrizes antissimétricas, então a contagem de componentes é %d vezes %d menos um dividido por dois, o que dá %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "covetores agem sobre vetores tangentes por avaliação", coordinates: "coordenadas da fibra cotangente sobre um ponto da variedade", modelValidity: "fibrado cotangente suave T*M de uma variedade de dimensão finita", limitingCase: "limite formal de posto zero é excluído"},
			map[string]int{"n": n})
	case "tensor_mixed_components":
		n := rng(2, 30)
		r := rng(1, 2)
		s := rng(1, 2)
		ans := ipow(n, r+s)
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade %d-dimensional, um campo tensorial tem %d índices contravariantes e %d índices covariantes. Quantas componentes escalares independentes ele tem em um ponto?", n, r, s),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada um dos %d mais %d slots de índices assume um de %d valores independentemente, então a contagem é %d elevado à potência %d mais %d, o que dá %d.", r, s, n, n, r, s, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "formas alternadas carregam a convenção de sinal da álgebra exterior", coordinates: "coordenadas da fibra tensorial e exterior em um ponto", modelValidity: "variedade suave de dimensão finita com r e s não negativos", limitingCase: "grau zero recupera funções escalares"},
			map[string]int{"n": n, "r": r, "s": s})
	case "form_space_dimension":
		n := rng(5, 100)
		k := rng(2, 4)
		ans := choose(n, k)
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade %d-dimensional, qual é a dimensão da fibra do fibrado de %d-formas suaves?", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma %d-forma escolhe %d direções coordenadas distintas e a contagem é o coeficiente binomial %d escolhe %d, o que dá %d.", k, k, n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "formas alternadas carregam a convenção de sinal da álgebra exterior", coordinates: "coordenadas da fibra tensorial e exterior em um ponto", modelValidity: "variedade suave de dimensão finita com r e s não negativos", limitingCase: "grau zero recupera funções escalares"},
			map[string]int{"n": n, "k": k})
	case "form_wedge_components":
		n := rng(5, 100)
		p := rng(1, 2)
		q := rng(1, 2)
		ans := choose(n, p+q)
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade %d-dimensional, alfa é uma %d-forma e beta é uma %d-forma. Quantas componentes independentes tem o produto wedge alfa wedge beta em um ponto?", n, p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("O produto wedge tem grau %d mais %d, então sua contagem de componentes independentes é %d escolhe esse grau, o que dá %d.", p, q, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "formas alternadas carregam a convenção de sinal da álgebra exterior", coordinates: "coordenadas da fibra tensorial e exterior em um ponto", modelValidity: "variedade suave de dimensão finita com r e s não negativos", limitingCase: "grau zero recupera funções escalares"},
			map[string]int{"n": n, "p": p, "q": q})
	case "liederivative_flow_translation":
		a := rng(2, 200)
		x0 := rng(1, 200)
		t := rng(2, 100)
		ans := x0 + a*t
		return mk(kind, label, kp,
			fmt.Sprintf("Um campo vetorial constante na reta real tem coeficiente %d multiplicando d/dx e gera um fluxo de translação. Uma partícula começa em x(0) = %d. Qual é sua posição após o tempo t = %d?", a, x0, t),
			strconv.Itoa(ans),
			fmt.Sprintf("O fluxo adiciona o coeficiente do campo vetorial vezes o tempo decorrido à posição inicial, então a posição é %d mais %d vezes %d, o que dá %d.", x0, a, t, ans),
			geoMeta{unit: "length", dimension: "1", signConvention: "pushforward do fluxo usa a convenção de sinal padrão do colchete de Lie", coordinates: "coordenadas locais do campo vetorial e do fluxo", modelValidity: "campo vetorial suave em uma variedade de dimensão finita", limitingCase: "campo vetorial constante recupera translação ordinária"},
			map[string]int{"a": a, "x0": x0, "t": t})
	case "liederivative_bracket_coefficient":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano, considere os campos vetoriais suaves X = %d x d/dy e Y = %d y d/dx. O colchete de Lie deles tem a forma c vezes (x d/dx menos y d/dy). Qual é o coeficiente c?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Calcular o colchete dá %d vezes %d vezes (x d/dx menos y d/dy), então o coeficiente é %d.", a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "pushforward do fluxo usa a convenção de sinal padrão do colchete de Lie", coordinates: "coordenadas locais do campo vetorial e do fluxo", modelValidity: "campo vetorial suave em uma variedade de dimensão finita", limitingCase: "campo vetorial constante recupera translação ordinária"},
			map[string]int{"a": a, "b": b})
	case "liederivative_function_directional":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 150)
		d := rng(1, 150)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano, um campo vetorial é X = %d d/dx + %d d/dy e uma função suave é f = %d x + %d y. Qual é a derivada de Lie de f ao longo de X?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A derivada de Lie de uma função é igual à derivada direcional X(f), que é %d vezes %d mais %d vezes %d, resultando em %d.", a, c, b, d, ans),
			geoMeta{unit: "derivada escalar", dimension: "1", signConvention: "pushforward do fluxo usa a convenção de sinal padrão do colchete de Lie", coordinates: "coordenadas locais do campo vetorial e do fluxo", modelValidity: "campo vetorial suave em uma variedade de dimensão finita", limitingCase: "campo vetorial constante recupera translação ordinária"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "frobenius_bracket_pairs":
		k := rng(2, 300)
		ans := k * (k - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Uma distribuição de posto %d em uma variedade diferenciável é gerada localmente por %d campos vetoriais. O teste de integrabilidade de Frobenius verifica os colchetes de todos os pares não ordenados de campos da base local. Quantos pares não ordenados devem ser testados?", k, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O número de pares não ordenados entre %d campos da base é %d vezes %d menos um dividido por dois, resultando em %d.", k, k, k, ans),
			geoMeta{unit: "conditions", dimension: "1", signConvention: "o sinal de fechamento do colchete segue [X,Y] = XY - YX", coordinates: "base local de um subfibrado do fibrado tangente", modelValidity: "distribuição suave de posto constante em uma variedade de dimensão finita", limitingCase: "posto igual à dimensão da variedade é automaticamente integrável"},
			map[string]int{"k": k})
	case "frobenius_normal_conditions":
		n := rng(4, 120)
		k := rng(2, n-1)
		ans := choose(k, 2) * (n - k)
		return mk(kind, label, kp,
			fmt.Sprintf("Uma distribuição de posto %d dentro de uma variedade de dimensão %d é gerada por uma base local de %d campos vetoriais. O fechamento de Frobenius exige que cada colchete da base tenha componentes nulas nas %d menos %d direções normais. Quantas condições escalares de integrabilidade surgem de todos os pares não ordenados da base?", k, n, k, n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Há %d escolha dois pares não ordenados e cada colchete fornece %d menos %d condições escalares normais, então o total é o produto deles, o que dá %d.", k, n, k, ans),
			geoMeta{unit: "conditions", dimension: "1", signConvention: "o sinal de fechamento do colchete segue [X,Y] = XY - YX", coordinates: "base local de um subfibrado do fibrado tangente", modelValidity: "distribuição suave de posto constante em uma variedade de dimensão finita", limitingCase: "posto igual à dimensão da variedade é automaticamente integrável"},
			map[string]int{"n": n, "k": k})
	case "frobenius_pfaffian_rank":
		n := rng(4, 300)
		r := rng(1, n-1)
		ans := n - r
		return mk(kind, label, kp,
			fmt.Sprintf("Uma distribuição em uma variedade de dimensão %d é o núcleo comum de %d 1-formas suaves pontualmente independentes. Qual é o posto dessa distribuição?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do núcleo é igual à dimensão ambiente %d menos o número %d de 1-formas definidoras independentes, resultando em %d.", n, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "o sinal de fechamento do colchete segue [X,Y] = XY - YX", coordinates: "base local de um subfibrado do fibrado tangente", modelValidity: "distribuição suave de posto constante em uma variedade de dimensão finita", limitingCase: "posto igual à dimensão da variedade é automaticamente integrável"},
			map[string]int{"n": n, "r": r})
	case "metric_symmetric_components":
		n := rng(2, 300)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Uma métrica riemanniana em uma variedade de dimensão %d é representada em coordenadas locais por uma matriz simétrica positiva definida. Quantas funções componentes independentes a métrica possui?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma matriz simétrica %d por %d é determinada por sua diagonal e triângulo superior, resultando em %d vezes %d mais um dividido por dois entradas independentes, o que dá %d.", n, n, n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "a métrica é positiva definida e simétrica", coordinates: "coordenadas locais com matriz simétrica positiva definida g_ij", modelValidity: "métrica riemanniana suave em uma variedade de dimensão finita", limitingCase: "a métrica identidade euclidiana recupera o comprimento pitagórico"},
			map[string]int{"n": n})
	case "metric_diagonal_norm_sq":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 80)
		d := rng(1, 80)
		ans := a*c*c + b*d*d
		return mk(kind, label, kp,
			fmt.Sprintf("Uma métrica riemanniana no plano euclidiano é dada em coordenadas por g = %d dx ao quadrado + %d dy ao quadrado. Para o vetor tangente v = (%d,%d), qual é g(v,v)?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Avalie a métrica em %d d/dx mais %d d/dy para obter %d vezes %d ao quadrado mais %d vezes %d ao quadrado, o que dá %d.", c, d, a, c, b, d, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "1", signConvention: "a métrica é positiva definida e simétrica", coordinates: "coordenadas locais com matriz simétrica positiva definida g_ij", modelValidity: "métrica riemanniana suave em uma variedade de dimensão finita", limitingCase: "a métrica identidade euclidiana recupera o comprimento pitagórico"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "metric_diagonal_det":
		a := rng(2, 120)
		b := rng(2, 120)
		c := rng(2, 120)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("Uma métrica riemanniana no espaço euclidiano 3D é diagonal em coordenadas com entradas diagonais %d, %d e %d. Qual é o determinante da matriz da métrica?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("O determinante de uma matriz diagonal é o produto de suas entradas diagonais, então é %d vezes %d vezes %d, resultando em %d.", a, b, c, ans),
			geoMeta{unit: "densidade de volume ao quadrado", dimension: "1", signConvention: "a métrica é positiva definida e simétrica", coordinates: "coordenadas locais com matriz simétrica positiva definida g_ij", modelValidity: "métrica riemanniana suave em uma variedade de dimensão finita", limitingCase: "a métrica identidade euclidiana recupera o comprimento pitagórico"},
			map[string]int{"a": a, "b": b, "c": c})
	case "musical_flat_sum_components":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 150)
		d := rng(1, 150)
		ans := a*c + b*d
		return mk(kind, label, kp,
			fmt.Sprintf("Uma métrica riemanniana no plano euclidiano é diagonal com entradas %d e %d. Para o vetor tangente v = (%d,%d), o co-vetor flat tem componentes escalonadas primeira e segunda componentes. Qual é a soma dessas duas componentes?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("As componentes do co-vetor flat são %d vezes %d e %d vezes %d, então a soma delas é %d.", a, c, b, d, ans),
			geoMeta{unit: "componente do co-vetor", dimension: "1", signConvention: "flat abaixa e sharp levanta índices com g e sua inversa", coordinates: "coordenadas de componentes tangente e cotangente", modelValidity: "métrica riemanniana positiva definida em uma variedade de dimensão finita", limitingCase: "a métrica identidade torna flat e sharp identidades componente a componente"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "musical_sharp_norm_sq":
		a := rng(1, 150)
		b := rng(1, 150)
		c := rng(1, 80)
		d := rng(1, 80)
		ans := a*c*c + b*d*d
		return mk(kind, label, kp,
			fmt.Sprintf("Uma métrica riemanniana no plano euclidiano é g = diag(1/%d,1/%d), então sua inversa é a métrica inversa = diag(%d,%d). Para o co-vetor alpha = (%d,%d), qual é a norma ao quadrado do vetor sharp alpha-sharp?", a, b, a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Levantar índices com a métrica inversa dá a norma ao quadrado %d vezes %d ao quadrado mais %d vezes %d ao quadrado, o que dá %d.", a, c, b, d, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "1", signConvention: "flat abaixa e sharp levanta índices com g e sua inversa", coordinates: "coordenadas de componentes tangente e cotangente", modelValidity: "métrica riemanniana positiva definida em uma variedade de dimensão finita", limitingCase: "a métrica identidade torna flat e sharp identidades componente a componente"},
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
			fmt.Sprintf("Uma métrica riemanniana no espaço euclidiano 3D é diagonal com entradas %d, %d e %d. Os vetores v = (%d,%d,%d) e w = (1,1,1) são dados. Qual é o produto interno g(v,w)?", a, b, c, d, e, f),
			strconv.Itoa(ans),
			fmt.Sprintf("A métrica emparelha as componentes componente a componente como %d vezes %d mais %d vezes %d mais %d vezes %d, resultando em %d.", a, d, b, e, c, f, ans),
			geoMeta{unit: "produto escalar", dimension: "1", signConvention: "flat abaixa e sharp levanta índices com g e sua inversa", coordinates: "coordenadas de componentes tangente e cotangente", modelValidity: "métrica riemanniana positiva definida em uma variedade de dimensão finita", limitingCase: "a métrica identidade torna flat e sharp identidades componente a componente"},
			map[string]int{"a": a, "b": b, "c": c, "d": d, "e": e, "f": f})
	case "length_pythagorean_segment":
		a, b, h := pythPair()
		ans := h
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano, uma curva é o segmento de reta de (0,0) a (%d,%d). Qual é o comprimento desse segmento?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O comprimento do segmento é a norma euclidiana de (%d,%d). Seu quadrado é %d ao quadrado mais %d ao quadrado e a raiz quadrada principal exata é %d.", a, b, a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "comprimento e distância são não negativos", coordinates: "curvas e pontos em uma variedade riemanniana", modelValidity: "curvas suaves por partes com métrica definida positiva", limitingCase: "o limite de segmentos de reta recupera a distância euclidiana"},
			map[string]int{"a": a, "b": b})
	case "length_circle_pi_multiple":
		r := rng(2, 400)
		ans := 2 * r
		return mk(kind, label, kp,
			fmt.Sprintf("Um círculo no plano euclidiano tem raio %d. Qual é a sua circunferência dividida por pi?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("A circunferência é dois pi vezes o raio %d, então após a divisão por pi o valor é duas vezes %d, resultando em %d.", r, r, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "comprimento e distância são não negativos", coordinates: "curvas e pontos em uma variedade riemanniana", modelValidity: "curvas suaves por partes com métrica definida positiva", limitingCase: "o limite de segmentos de reta recupera a distância euclidiana"},
			map[string]int{"r": r})
	case "distance_circle_shortest_arc":
		L := rng(10, 400)
		d := rng(1, L-1)
		ans := minInt(d, L-d)
		return mk(kind, label, kp,
			fmt.Sprintf("Os pontos p e q estão em um círculo de circunferência %d, e um arco orientado entre eles tem comprimento %d. Qual é a distância riemanniana entre p e q ao longo do arco mais curto?", L, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Os dois arcos têm comprimentos %d e %d menos %d. A distância riemanniana é a menor das duas, o que resulta em %d.", d, L, d, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "comprimento e distância são não negativos", coordinates: "curvas e pontos em uma variedade riemanniana", modelValidity: "curvas suaves por partes com métrica definida positiva", limitingCase: "o limite de segmentos de reta recupera a distância euclidiana"},
			map[string]int{"L": L, "d": d})
	case "levicivita_polar_gamma_r":
		r := rng(2, 400)
		ans := -r
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano em coordenadas polares a métrica é dr ao quadrado mais r ao quadrado dtheta ao quadrado. Calcule o símbolo de Christoffel com índice superior r e dois índices inferiores theta no raio r = %d.", r),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente da métrica r ao quadrado depende apenas de r, e a fórmula de coordenadas dá menos r para esse símbolo de Christoffel. Em r = %d o valor é %d.", r, ans),
			geoMeta{unit: "coeficiente de conexão", dimension: "1", signConvention: "os símbolos de Christoffel seguem a fórmula de coordenadas para a conexão de Levi-Civita", coordinates: "coordenadas locais em uma variedade riemanniana", modelValidity: "conexão única sem torção e compatível com a métrica", limitingCase: "coordenadas cartesianas dão símbolos de Christoffel nulos"},
			map[string]int{"r": r})
	case "levicivita_symbol_count":
		n := rng(2, 400)
		ans := n * n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade diferenciável %d-dimensional com coordenadas locais, os símbolos de Christoffel são simétricos em seus dois índices inferiores. Quantos símbolos de Christoffel independentes existem?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Há %d escolhas para o índice superior e %d vezes %d mais um dividido por dois escolhas inferiores simétricas, resultando em %d.", n, n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "os símbolos de Christoffel seguem a fórmula de coordenadas para a conexão de Levi-Civita", coordinates: "coordenadas locais em uma variedade riemanniana", modelValidity: "conexão única sem torção e compatível com a métrica", limitingCase: "coordenadas cartesianas dão símbolos de Christoffel nulos"},
			map[string]int{"n": n})
	case "levicivita_scaled_polar_gamma":
		c := rng(2, 120)
		r := rng(2, 200)
		ans := -c * c * r
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano considere uma métrica riemanniana cuja parte radial é dr ao quadrado e cujo coeficiente angular é (%d) ao quadrado r ao quadrado. Calcule o símbolo de Christoffel com índice superior r e dois índices inferiores theta no raio r = %d.", c, r),
			strconv.Itoa(ans),
			fmt.Sprintf("O coeficiente angular da métrica é o quadrado %d vezes r ao quadrado, e a fórmula de coordenadas para esse símbolo de Christoffel dá menos esse coeficiente vezes o raio, que é %d.", c, ans),
			geoMeta{unit: "coeficiente de conexão", dimension: "1", signConvention: "os símbolos de Christoffel seguem a fórmula de coordenadas para a conexão de Levi-Civita", coordinates: "coordenadas locais em uma variedade riemanniana", modelValidity: "conexão única sem torção e compatível com a métrica", limitingCase: "coordenadas cartesianas dão símbolos de Christoffel nulos"},
			map[string]int{"c": c, "r": r})
	case "parallel_transport_gauge_exponent":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma reta, uma conexão de posto um tem forma de conexão A = %d dx. O transporte paralelo ao longo do intervalo de x = 0 a x = %d multiplica um vetor da fibra por exp(-E). Qual é o expoente positivo E?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O expoente é a integral do coeficiente de conexão ao longo de um intervalo de comprimento %d, que é %d vezes %d, resultando em %d.", b, a, b, ans),
			geoMeta{unit: "expoente de fase", dimension: "1", signConvention: "o ângulo de rotação da holonomia é positivo para laços orientados positivamente", coordinates: "vetores da fibra transportados ao longo de laços na base", modelValidity: "conexão suave ao longo de curvas suaves por partes", limitingCase: "a aproximação de laço curto se torna exata no limite plano"},
			map[string]int{"a": a, "b": b})
	case "parallel_transport_sphere_excess":
		A := rng(61, 130)
		B := rng(61, 130)
		C := rng(61, 130)
		ans := A + B + C - 180
		return mk(kind, label, kp,
			fmt.Sprintf("Um triângulo geodésico na esfera unitária tem ângulos internos %d, %d e %d graus. O transporte paralelo ao redor dele gira um vetor tangente por um ângulo igual ao excesso esférico. Qual é esse ângulo de rotação em graus?", A, B, C),
			strconv.Itoa(ans),
			fmt.Sprintf("O excesso esférico é a soma dos ângulos menos 180 graus, então é %d mais %d mais %d menos 180, resultando em %d.", A, B, C, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "o ângulo de rotação da holonomia é positivo para laços orientados positivamente", coordinates: "vetores da fibra transportados ao longo de laços na base", modelValidity: "conexão suave ao longo de curvas suaves por partes", limitingCase: "a aproximação de laço curto se torna exata no limite plano"},
			map[string]int{"A": A, "B": B, "C": C})
	case "parallel_transport_curvature_area":
		K := rng(1, 80)
		L := rng(2, 100)
		W := rng(2, 100)
		ans := K * L * W
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma superfície com curvatura gaussiana constante %d, um pequeno retângulo tem lados de comprimentos %d e %d. O transporte paralelo ao redor de sua fronteira gira um vetor tangente aproximadamente pela curvatura vezes a área. Qual é esse ângulo de rotação em radianos na aproximação de laço curto?", K, L, W),
			strconv.Itoa(ans),
			fmt.Sprintf("A área é %d vezes %d, e multiplicando pela curvatura %d obtém-se o ângulo de holonomia %d.", L, W, K, ans),
			geoMeta{unit: "radians", dimension: "1", signConvention: "o ângulo de rotação da holonomia é positivo para laços orientados positivamente", coordinates: "vetores da fibra transportados ao longo de laços na base", modelValidity: "conexão suave ao longo de curvas suaves por partes", limitingCase: "a aproximação de laço curto se torna exata no limite plano"},
			map[string]int{"K": K, "L": L, "W": W})
	case "geodesic_sphere_semicircle_pi":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d, um semicírculo geodésico une dois pontos antípodas. Qual é o comprimento desse semicírculo dividido por pi?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("Um círculo máximo completo tem comprimento dois pi vezes o raio %d, então um semicírculo tem comprimento pi vezes %d. Dividindo por pi, obtém-se %d.", R, R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "comprimento geodésico e momento usam velocidade positiva", coordinates: "parâmetro afim ao longo de uma geodésica", modelValidity: "geodésica de velocidade unitária ou constante com métrica suave", limitingCase: "métrica plana recupera retas"},
			map[string]int{"R": R})
	case "geodesic_angular_momentum":
		r := rng(2, 150)
		omega := rng(2, 120)
		ans := r * r * omega
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano em coordenadas polares, uma geodésica tem velocidade angular %d no raio r = %d. Seu momento angular conservado é r ao quadrado vezes a velocidade angular. Qual é o seu valor?", omega, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua o raio %d e a velocidade angular %d em r ao quadrado vezes a velocidade angular para obter %d.", r, omega, ans),
			geoMeta{unit: "momento angular", dimension: "L^2/T", signConvention: "comprimento geodésico e momento usam velocidade positiva", coordinates: "parâmetro afim ao longo de uma geodésica", modelValidity: "geodésica de velocidade unitária ou constante com métrica suave", limitingCase: "métrica plana recupera retas"},
			map[string]int{"r": r, "omega": omega})
	case "geodesic_flat_torus_winding":
		s := rng(2, 300)
		ans := 5 * s
		return mk(kind, label, kp,
			fmt.Sprintf("Um toro quadrado plano tem lado %d. Uma geodésica fechada tem números de enrolamento 3 e 4 nas duas direções da rede. Seu comprimento é a raiz quadrada de (3s) ao quadrado mais (4s) ao quadrado. Qual é o seu comprimento?", s),
			strconv.Itoa(ans),
			fmt.Sprintf("O comprimento ao quadrado é 9 mais 16 vezes s ao quadrado, que é 25 vezes %d ao quadrado, então o comprimento é cinco vezes %d, resultando em %d.", s, s, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "comprimento geodésico e momento usam velocidade positiva", coordinates: "parâmetro afim ao longo de uma geodésica", modelValidity: "geodésica de velocidade unitária ou constante com métrica suave", limitingCase: "métrica plana recupera retas"},
			map[string]int{"s": s})
	case "expmap_flat_norm_sq":
		a := rng(1, 120)
		b := rng(1, 120)
		c := rng(1, 120)
		d := rng(1, 120)
		ans := (a+c)*(a+c) + (b+d)*(b+d)
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano com a métrica riemanniana plana, a aplicação exponencial em p = (%d,%d) envia o vetor tangente v = (%d,%d) para p + v. Qual é a distância ao quadrado da origem até a exponencial de v com base em p?", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("O ponto final é (%d mais %d, %d mais %d). Sua norma ao quadrado é a soma dos quadrados das duas coordenadas, o que dá %d.", a, c, b, d, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "L^2", signConvention: "exp_p é avaliada no tempo um ao longo da geodésica com velocidade inicial v", coordinates: "espaço tangente em p e coordenadas normais geodésicas", modelValidity: "a geodésica existe até o tempo um a partir de p", limitingCase: "vetor tangente nulo recupera o ponto base p"},
			map[string]int{"a": a, "b": b, "c": c, "d": d})
	case "expmap_sphere_chord_pi3":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d, uma geodésica parte de p com vetor tangente inicial cuja norma é igual a pi vezes %d dividido por três. O ponto final, a exponencial de v com base em p, está separado de p por um ângulo central pi dividido por três. Qual é o comprimento da corda euclidiana entre p e a exponencial de v com base em p?", R, R),
			strconv.Itoa(ans),
			fmt.Sprintf("O comprimento da corda é duas vezes %d vezes o seno de pi dividido por seis, que é igual a %d. Assim, o comprimento da corda é %d.", R, R, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "exp_p é avaliada no tempo um ao longo da geodésica com velocidade inicial v", coordinates: "espaço tangente em p e coordenadas normais geodésicas", modelValidity: "a geodésica existe até o tempo um a partir de p", limitingCase: "vetor tangente nulo recupera o ponto base p"},
			map[string]int{"R": R})
	case "expmap_sphere_injectivity_pi":
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d, a aplicação exponencial em um ponto é não singular até a primeira distância conjugada pi vezes %d. Qual é essa primeira distância conjugada dividida por pi?", R, R),
			strconv.Itoa(ans),
			fmt.Sprintf("A primeira distância conjugada é pi vezes o raio %d, então dividindo por pi obtém-se %d.", R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "exp_p é avaliada no tempo um ao longo da geodésica com velocidade inicial v", coordinates: "espaço tangente em p e coordenadas normais geodésicas", modelValidity: "a geodésica existe até o tempo um a partir de p", limitingCase: "vetor tangente nulo recupera o ponto base p"},
			map[string]int{"R": R})
	case "normal_taylor_raw_count":
		n := rng(2, 500)
		ans := (n * (n + 1) / 2) * (n * (n + 1) / 2)
		return mk(kind, label, kp,
			fmt.Sprintf("Em coordenadas normais em uma variedade riemanniana de dimensão %d, a expansão de Taylor de segunda ordem da métrica envolve coeficientes indexados por um par simétrico de índices e um segundo par simétrico de índices. Quantos coeficientes brutos aparecem antes de impor as simetrias de curvatura?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada par simétrico de índices tem %d vezes %d mais um dividido por dois escolhas. Elevando essa contagem ao quadrado, obtém-se %d.", n, n, ans),
			geoMeta{unit: "coefficients", dimension: "1", signConvention: "coordenadas normais são centradas em p com base coordenada ortonormal", coordinates: "coordenadas normais geodésicas em p", modelValidity: "vizinhança do raio de injetividade de um ponto p", limitingCase: "métrica plana torna as coordenadas normais euclidianas em toda parte"},
			map[string]int{"n": n})
	case "normal_squared_distance":
		a := rng(1, 160)
		b := rng(1, 160)
		ans := a*a + b*b
		return mk(kind, label, kp,
			fmt.Sprintf("Na origem de coordenadas normais em uma 2-variedade riemanniana, um ponto tem coordenadas (%d,%d). Pelo lema de Gauss, sua distância geodésica ao quadrado da origem é igual à norma euclidiana ao quadrado dessas coordenadas. Qual é essa distância ao quadrado?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A distância ao quadrado é a soma dos quadrados das coordenadas, %d ao quadrado mais %d ao quadrado, resultando em %d.", a, b, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "L^2", signConvention: "coordenadas normais são centradas em p com base coordenada ortonormal", coordinates: "coordenadas normais geodésicas em p", modelValidity: "vizinhança do raio de injetividade de um ponto p", limitingCase: "métrica plana torna as coordenadas normais euclidianas em toda parte"},
			map[string]int{"a": a, "b": b})
	case "normal_metric_symmetry_constraints":
		n := rng(2, 500)
		ans := n * n * (n + 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Em coordenadas normais em uma variedade de dimensão %d, todas as derivadas parciais de primeira ordem da métrica se anulam na origem e a métrica é simétrica. Quantas condições escalares de primeira derivada são impostas às derivadas parciais das componentes da métrica?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Para cada uma das %d direções coordenadas, a métrica simétrica tem %d vezes %d mais um dividido por dois derivadas parciais de primeira ordem. Multiplicando, obtém-se %d.", n, n, n, ans),
			geoMeta{unit: "constraints", dimension: "1", signConvention: "coordenadas normais são centradas em p com base coordenada ortonormal", coordinates: "coordenadas normais geodésicas em p", modelValidity: "vizinhança do raio de injetividade de um ponto p", limitingCase: "métrica plana torna as coordenadas normais euclidianas em toda parte"},
			map[string]int{"n": n})
	case "complete_sphere_period_pi":
		R := rng(2, 400)
		ans := 2 * R
		return mk(kind, label, kp,
			fmt.Sprintf("Uma esfera redonda de raio %d é compacta e completa, então toda geodésica se estende por todo o tempo. Qual é o comprimento de um círculo máximo fechado completo dividido por pi?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("Um círculo máximo completo tem comprimento dois pi vezes o raio %d, então dividindo por pi obtém-se dois vezes %d, que é %d.", R, R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "distâncias e comprimentos de intervalos são não negativos", coordinates: "distância riemanniana global em uma variedade conexa", modelValidity: "variedade riemanniana completa e conexa ou modelo perfurado explícito", limitingCase: "variedade compacta é automaticamente completa"},
			map[string]int{"R": R})
	case "complete_puncture_length":
		a := rng(2, 400)
		ans := a
		return mk(kind, label, kp,
			fmt.Sprintf("Considere o plano euclidiano perfurado obtido removendo a origem. Uma geodésica radial parte a distância %d da origem e se move em linha reta em direção ao ponto removido. Qual comprimento total ela precisaria para alcançar a origem ausente?", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Ao longo de um raio radial a métrica euclidiana dá velocidade um por unidade de distância radial, então percorrer a distância %d exige comprimento %d.", a, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "distâncias e comprimentos de intervalos são não negativos", coordinates: "distância riemanniana global em uma variedade conexa", modelValidity: "variedade riemanniana completa e conexa ou modelo perfurado explícito", limitingCase: "variedade compacta é automaticamente completa"},
			map[string]int{"a": a})
	case "complete_flat_torus_geodesic":
		a := rng(2, 400)
		ans := a
		return mk(kind, label, kp,
			fmt.Sprintf("Um toro quadrado plano é o quociente do plano pela rede gerada por (%d,0) e (0,%d). Qual é o comprimento de sua geodésica fechada não contrátil mais curta?", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("O vetor não nulo mais curto da rede tem comprimento %d, então a geodésica fechada mais curta tem comprimento %d.", a, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "distâncias e comprimentos de intervalos são não negativos", coordinates: "distância riemanniana global em uma variedade conexa", modelValidity: "variedade riemanniana completa e conexa ou modelo perfurado explícito", limitingCase: "variedade compacta é automaticamente completa"},
			map[string]int{"a": a})
	case "hopfrinow_sphere_diameter_pi":
		n := rng(2, 80)
		R := rng(2, 400)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana completa e conexa de dimensão %d é isométrica à esfera redonda de raio %d. Qual é o seu diâmetro dividido por pi?", n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("O diâmetro de uma esfera redonda de raio %d é pi vezes %d, então dividindo por pi obtemos %d.", R, R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "diâmetro e raio de injetividade são comprimentos positivos", coordinates: "distância geodésica global e domínio da aplicação exponencial", modelValidity: "variedade riemanniana completa e conexa", limitingCase: "o limite compacto atinge diâmetro finito"},
			map[string]int{"n": n, "R": R})
	case "hopfrinow_cut_radius_torus":
		a := 2 * rng(2, 200)
		b := 2 * rng(2, 200)
		ans := minInt(a, b) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Um toro plano é o quociente do plano euclidiano por uma rede retangular com lados de comprimentos %d e %d. Pelo teorema de Hopf-Rinow sua aplicação exponencial está definida em todo lugar, e o raio de injetividade em qualquer ponto é metade do comprimento do vetor mais curto da rede. Qual é esse raio de injetividade?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O vetor mais curto da rede tem comprimento igual ao menor entre %d e %d. Metade desse comprimento dá %d.", a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "diâmetro e raio de injetividade são comprimentos positivos", coordinates: "distância geodésica global e domínio da aplicação exponencial", modelValidity: "variedade riemanniana completa e conexa", limitingCase: "o limite compacto atinge diâmetro finito"},
			map[string]int{"a": a, "b": b})
	case "hopfrinow_distance_pyth":
		a, b, h := pythPair()
		ans := h
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano plano completo, o teorema de Hopf-Rinow garante que a distância de (0,0) a (%d,%d) é realizada por uma geodésica minimizante reta. Qual é essa distância?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A distância é a norma euclidiana de (%d,%d), cuja raiz quadrada exata é %d.", a, b, ans),
			geoMeta{unit: "length", dimension: "L", signConvention: "diâmetro e raio de injetividade são comprimentos positivos", coordinates: "distância geodésica global e domínio da aplicação exponencial", modelValidity: "variedade riemanniana completa e conexa", limitingCase: "o limite compacto atinge diâmetro finito"},
			map[string]int{"a": a, "b": b})
	case "riemann_independent_components":
		n := rng(2, 120)
		ans := n * n * (n*n - 1) / 12
		return mk(kind, label, kp,
			fmt.Sprintf("Em dimensão %d, quantas componentes algebricamente independentes tem o tensor de curvatura de Riemann após impor suas simetrias e a primeira identidade de Bianchi?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A contagem de simetrias é %d ao quadrado vezes %d ao quadrado menos um dividido por doze, o que dá %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "o sinal da curvatura segue R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "componentes do tensor de curvatura em uma base de coordenadas local", modelValidity: "conexão de Levi-Civita de uma variedade riemanniana diferenciável", limitingCase: "métrica plana dá tensor de curvatura nulo"},
			map[string]int{"n": n})
	case "riemann_raw_components":
		n := rng(2, 150)
		ans := n * n * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade de dimensão %d o tensor de curvatura de Riemann tem quatro posições de índice em coordenadas locais. Quantas componentes brutas tem o arranjo antes de impor qualquer simetria?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Cada uma das quatro posições de índice tem %d escolhas independentes, então o arranjo bruto tem %d elevado à quarta potência componentes, o que dá %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "o sinal da curvatura segue R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "componentes do tensor de curvatura em uma base de coordenadas local", modelValidity: "conexão de Levi-Civita de uma variedade riemanniana diferenciável", limitingCase: "métrica plana dá tensor de curvatura nulo"},
			map[string]int{"n": n})
	case "riemann_constant_curvature_scalar":
		n := rng(2, 120)
		K := rng(2, 100)
		ans := n * (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana de dimensão %d tem curvatura seccional constante %d. Seu tensor de curvatura tem a forma de curvatura constante R(X,Y)Z = K vezes (langle Y,Z rangle X menos langle X,Z rangle Y). Qual é a sua curvatura escalar?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("Para curvatura seccional constante a curvatura escalar é %d vezes %d menos um vezes %d, o que dá %d.", n, n, K, ans),
			geoMeta{unit: "curvatura escalar", dimension: "1/L^2", signConvention: "o sinal da curvatura segue R(X,Y)Z = nabla_X nabla_Y Z - nabla_Y nabla_X Z - nabla_[X,Y] Z", coordinates: "componentes do tensor de curvatura em uma base de coordenadas local", modelValidity: "conexão de Levi-Civita de uma variedade riemanniana diferenciável", limitingCase: "métrica plana dá tensor de curvatura nulo"},
			map[string]int{"n": n, "K": K})
	case "sectional_gram_ratio":
		D := rng(2, 120)
		K := rng(1, 100)
		N := D * K
		ans := N / D
		return mk(kind, label, kp,
			fmt.Sprintf("Para um 2-plano gerado por vetores tangentes independentes u e v, o determinante de Gram é %d e o numerador da curvatura é %d. Qual é a curvatura seccional desse plano?", D, N),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura seccional é o numerador da curvatura dividido pelo determinante de Gram, então %d dividido por %d dá %d.", N, D, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "curvatura seccional positiva significa que as geodésicas convergem", coordinates: "2-planos no espaço tangente com métrica induzida", modelValidity: "tensor de curvatura de Riemann com vetores tangentes independentes", limitingCase: "o plano euclidiano plano tem curvatura seccional nula"},
			map[string]int{"N": N, "D": D})
	case "sectional_surface_principal_product":
		a := rng(2, 160)
		b := rng(2, 160)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície no espaço euclidiano tridimensional tem curvaturas principais %d e %d em um ponto. Pela equação de Gauss sua curvatura seccional é o produto delas. Qual é a curvatura gaussiana nesse ponto?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura gaussiana é %d vezes %d, o que dá %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "curvatura seccional positiva significa que as geodésicas convergem", coordinates: "2-planos no espaço tangente com métrica induzida", modelValidity: "tensor de curvatura de Riemann com vetores tangentes independentes", limitingCase: "o plano euclidiano plano tem curvatura seccional nula"},
			map[string]int{"a": a, "b": b})
	case "sectional_sphere_inverse":
		R := rng(2, 400)
		ans := R * R
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d, a curvatura seccional de todo 2-plano tangente é um dividido pelo raio ao quadrado. Qual é o recíproco dessa curvatura seccional?", R),
			strconv.Itoa(ans),
			fmt.Sprintf("O recíproco de um dividido por %d ao quadrado é %d ao quadrado, o que dá %d.", R, R, ans),
			geoMeta{unit: "comprimento ao quadrado", dimension: "L^2", signConvention: "curvatura seccional positiva significa que as geodésicas convergem", coordinates: "2-planos no espaço tangente com métrica induzida", modelValidity: "tensor de curvatura de Riemann com vetores tangentes independentes", limitingCase: "o plano euclidiano plano tem curvatura seccional nula"},
			map[string]int{"R": R})
	case "ricci_constant_unit_vector":
		n := rng(2, 150)
		K := rng(2, 120)
		ans := (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana %d-dimensional tem curvatura seccional constante %d. Para um vetor tangente unitário v, quanto vale Ric(v,v)?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("Em curvatura seccional constante, a curvatura de Ricci é %d menos um vezes a curvatura seccional %d sobre um vetor unitário, o que dá %d.", n, K, ans),
			geoMeta{unit: "Curvatura de Ricci", dimension: "1/L^2", signConvention: "A curvatura de Ricci é um traço do tensor de curvatura", coordinates: "vetor tangente unitário ortonormal e referencial local", modelValidity: "variedade riemanniana diferenciável com conexão de Levi-Civita", limitingCase: "métrica plana tem tensor de Ricci nulo"},
			map[string]int{"n": n, "K": K})
	case "ricci_einstein_scalar":
		n := rng(2, 150)
		lambda := rng(2, 120)
		ans := n * lambda
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana %d-dimensional é de Einstein com tensor de Ricci igual a %d vezes a métrica. Qual é a sua curvatura escalar?", n, lambda),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura escalar é o traço de Ricci, que é a dimensão %d vezes a constante de Einstein %d, o que dá %d.", n, lambda, ans),
			geoMeta{unit: "curvatura escalar", dimension: "1/L^2", signConvention: "A curvatura de Ricci é um traço do tensor de curvatura", coordinates: "vetor tangente unitário ortonormal e referencial local", modelValidity: "variedade riemanniana diferenciável com conexão de Levi-Civita", limitingCase: "métrica plana tem tensor de Ricci nulo"},
			map[string]int{"n": n, "lambda": lambda})
	case "ricci_sphere_scaled":
		n := rng(2, 200)
		R := rng(2, 150)
		ans := n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d em dimensão %d, a curvatura de Ricci em uma direção unitária é %d menos um dividido pelo raio ao quadrado. Quanto vale o raio ao quadrado vezes Ric(v,v)?", R, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("Multiplicar pelo raio ao quadrado cancela o denominador, restando a dimensão %d menos um, que é %d.", n, ans),
			geoMeta{unit: "produto escalar de Ricci e raio ao quadrado", dimension: "1", signConvention: "A curvatura de Ricci é um traço do tensor de curvatura", coordinates: "vetor tangente unitário ortonormal e referencial local", modelValidity: "variedade riemanniana diferenciável com conexão de Levi-Civita", limitingCase: "métrica plana tem tensor de Ricci nulo"},
			map[string]int{"n": n, "R": R})
	case "scalar_constant_curvature":
		n := rng(2, 120)
		K := rng(2, 120)
		ans := n * (n - 1) * K
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana %d-dimensional tem curvatura seccional constante %d. Qual é a sua curvatura escalar?", n, K),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura escalar é a dimensão %d vezes %d menos um vezes a curvatura seccional %d, o que dá %d.", n, n, K, ans),
			geoMeta{unit: "curvatura escalar", dimension: "1/L^2", signConvention: "a curvatura escalar é o traço métrico de Ricci", coordinates: "referencial ortonormal em um ponto", modelValidity: "variedade riemanniana diferenciável de dimensão pelo menos dois", limitingCase: "métrica plana tem curvatura escalar nula"},
			map[string]int{"n": n, "K": K})
	case "scalar_surface_curvature_double":
		a := rng(2, 150)
		b := rng(2, 150)
		ans := 2 * a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície tem curvaturas principais %d e %d em um ponto. Sua curvatura gaussiana é o produto delas, e em dimensão dois a curvatura escalar é o dobro da curvatura gaussiana. Qual é a curvatura escalar?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura gaussiana é %d vezes %d, e dobrar dá %d.", a, b, ans),
			geoMeta{unit: "curvatura escalar", dimension: "1/L^2", signConvention: "a curvatura escalar é o traço métrico de Ricci", coordinates: "referencial ortonormal em um ponto", modelValidity: "variedade riemanniana diferenciável de dimensão pelo menos dois", limitingCase: "métrica plana tem curvatura escalar nula"},
			map[string]int{"a": a, "b": b})
	case "scalar_product_manifold":
		m := rng(2, 40)
		n := rng(2, 40)
		a := rng(2, 80)
		b := rng(2, 80)
		ans := m*(m-1)*a + n*(n-1)*b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade produto tem fatores de dimensões %d e %d, com curvaturas seccionais constantes %d no primeiro fator e %d no segundo fator. Qual é a curvatura escalar do produto?", m, n, a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura escalar se soma em produtos, então é %d vezes %d menos um vezes %d mais %d vezes %d menos um vezes %d, o que dá %d.", m, m, a, n, n, b, ans),
			geoMeta{unit: "curvatura escalar", dimension: "1/L^2", signConvention: "a curvatura escalar é o traço métrico de Ricci", coordinates: "referencial ortonormal em um ponto", modelValidity: "variedade riemanniana diferenciável de dimensão pelo menos dois", limitingCase: "métrica plana tem curvatura escalar nula"},
			map[string]int{"m": m, "n": n, "a": a, "b": b})
	case "bianchi_cyclic_vector_sum":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("Para uma conexão sem torção, a primeira identidade de Bianchi dá R(X,Y)Z mais R(Y,Z)X mais R(Z,X)Y igual a zero. Se os dois primeiros termos vetoriais são iguais a %d W e %d W para um vetor não nulo fixo W, qual é o coeficiente escalar de W no terceiro termo?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma cíclica deve se anular, então o terceiro coeficiente é menos a soma dos dois primeiros coeficientes, o que dá %d.", ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "somas cíclicas se anulam com a ordenação de índices indicada", coordinates: "componentes de curvatura e derivadas covariantes", modelValidity: "conexão de Levi-Civita sem torção de uma métrica riemanniana", limitingCase: "métrica plana satisfaz Bianchi trivialmente"},
			map[string]int{"a": a, "b": b})
	case "bianchi_div_ricci_half":
		a := 2 * rng(2, 200)
		ans := a / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A segunda identidade de Bianchi contraída dá o divergente de Ricci igual a um meio do gradiente da curvatura escalar. Se a derivada da curvatura escalar ao longo de uma direção é igual a %d, qual é o divergente correspondente de Ricci ao longo dessa direção?", a),
			strconv.Itoa(ans),
			fmt.Sprintf("Dividir %d por dois dá %d.", a, ans),
			geoMeta{unit: "derivada escalar", dimension: "1", signConvention: "somas cíclicas se anulam com a ordenação de índices indicada", coordinates: "componentes de curvatura e derivadas covariantes", modelValidity: "conexão de Levi-Civita sem torção de uma métrica riemanniana", limitingCase: "métrica plana satisfaz Bianchi trivialmente"},
			map[string]int{"a": a})
	case "bianchi_algebraic_dimension":
		n := rng(2, 120)
		ans := n * n * (n*n - 1) / 12
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma variedade %d-dimensional, a identidade algébrica de Bianchi junto com as simetrias da curvatura reduz o número de componentes independentes de Riemann. Qual é essa contagem de componentes independentes?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A contagem de componentes reduzida por Bianchi é %d ao quadrado vezes %d ao quadrado menos um dividido por doze, o que dá %d.", n, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "somas cíclicas se anulam com a ordenação de índices indicada", coordinates: "componentes de curvatura e derivadas covariantes", modelValidity: "conexão de Levi-Civita sem torção de uma métrica riemanniana", limitingCase: "métrica plana satisfaz Bianchi trivialmente"},
			map[string]int{"n": n})
	case "jacobi_flat_linear_value":
		a := rng(1, 160)
		b := rng(1, 160)
		c := rng(1, 120)
		ans := a + b*c
		return mk(kind, label, kp,
			fmt.Sprintf("Ao longo de uma geodésica no espaço euclidiano plano, um campo de Jacobi tem a forma J(t) = A + t B. Em uma coordenada normal, seus valores iniciais são A = %d e B = %d. Qual é essa coordenada de J(t) em t = %d?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua t igual a %d em %d mais t vezes %d para obter %d.", c, a, b, ans),
			geoMeta{unit: "valor da coordenada", dimension: "1", signConvention: "o sinal da equação de Jacobi corresponde ao foco por curvatura positiva", coordinates: "componente normal ao longo de uma geodésica com referencial paralelo", modelValidity: "geodésica suave e variação por geodésicas", limitingCase: "o espaço euclidiano plano fornece campos de Jacobi lineares"},
			map[string]int{"a": a, "b": b, "c": c})
	case "jacobi_sphere_trig_component":
		A := rng(1, 160)
		B := rng(1, 160)
		k := rng(0, 3)
		ans := sphereTrig(A, B, k)
		return mk(kind, label, kp,
			fmt.Sprintf("Na esfera unitária, um campo de Jacobi ao longo de uma geodésica tem componente normal J(t) = A cos(t) + B sin(t) em um referencial paralelo. Dados A = %d, B = %d e k = %d, qual é J em t igual a k vezes pi dividido por dois?", A, B, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Em k = %d o ângulo é %d vezes pi dividido por dois; avaliando A cos(t) mais B sin(t) obtém-se %d.", k, k, ans),
			geoMeta{unit: "componente normal", dimension: "1", signConvention: "o sinal da equação de Jacobi corresponde ao foco por curvatura positiva", coordinates: "componente normal ao longo de uma geodésica com referencial paralelo", modelValidity: "geodésica suave e variação por geodésicas", limitingCase: "o espaço euclidiano plano fornece campos de Jacobi lineares"},
			map[string]int{"A": A, "B": B, "k": k})
	case "jacobi_conjugate_sphere_multiplicity":
		n := rng(2, 180)
		R := rng(2, 180)
		ans := n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma esfera redonda de raio %d em dimensão %d, uma geodésica tem um ponto conjugado à distância pi vezes o raio. Qual é a multiplicidade desse ponto conjugado, ou seja, a dimensão do espaço de campos de Jacobi normais que se anulam em ambos os extremos?", R, n),
			strconv.Itoa(ans),
			fmt.Sprintf("O espaço normal a uma geodésica em uma variedade de dimensão %d tem dimensão %d menos um, então a multiplicidade é %d.", n, n, ans),
			geoMeta{unit: "multiplicity", dimension: "1", signConvention: "o sinal da equação de Jacobi corresponde ao foco por curvatura positiva", coordinates: "componente normal ao longo de uma geodésica com referencial paralelo", modelValidity: "geodésica suave e variação por geodésicas", limitingCase: "o espaço euclidiano plano fornece campos de Jacobi lineares"},
			map[string]int{"n": n, "R": R})
	case "secondff_gauss_curvature":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície no espaço euclidiano tridimensional tem curvaturas principais %d e %d em um ponto. Qual é a sua curvatura gaussiana?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura gaussiana é o determinante do operador forma, igual ao produto das curvaturas principais, então é %d vezes %d, resultando em %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "o sinal da segunda forma fundamental segue a convenção da normal unitária exterior", coordinates: "decomposição tangente e normal ao longo de uma imersão", modelValidity: "imersão isométrica de uma superfície ou hipersuperfície no espaço euclidiano", limitingCase: "o plano totalmente geodésico tem segunda forma fundamental nula"},
			map[string]int{"a": a, "b": b})
	case "secondff_twice_mean":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície no espaço euclidiano tridimensional tem curvaturas principais %d e %d em um ponto. Qual é o dobro de sua curvatura média?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura média é metade do traço do operador forma, então o dobro da curvatura média é a soma %d mais %d, que resulta em %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "o sinal da segunda forma fundamental segue a convenção da normal unitária exterior", coordinates: "decomposição tangente e normal ao longo de uma imersão", modelValidity: "imersão isométrica de uma superfície ou hipersuperfície no espaço euclidiano", limitingCase: "o plano totalmente geodésico tem segunda forma fundamental nula"},
			map[string]int{"a": a, "b": b})
	case "secondff_trace_general":
		n := rng(2, 200)
		c := rng(2, 150)
		ans := (n - 1) * c
		return mk(kind, label, kp,
			fmt.Sprintf("Uma hipersuperfície no espaço euclidiano de dimensão %d tem todas as curvaturas principais iguais a %d. Qual é o traço do seu operador forma?", n, c),
			strconv.Itoa(ans),
			fmt.Sprintf("O espaço tangente da hipersuperfície tem dimensão %d menos um, então somar essa quantidade de curvaturas principais %d resulta em %d.", n, c, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "o sinal da segunda forma fundamental segue a convenção da normal unitária exterior", coordinates: "decomposição tangente e normal ao longo de uma imersão", modelValidity: "imersão isométrica de uma superfície ou hipersuperfície no espaço euclidiano", limitingCase: "o plano totalmente geodésico tem segunda forma fundamental nula"},
			map[string]int{"n": n, "c": c})
	case "minimal_third_principal_sum":
		a := rng(2, 180)
		b := rng(2, 180)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("Uma hipersuperfície minimal no espaço euclidiano de dimensão 4 tem três curvaturas principais. Duas delas são %d e %d. Como uma hipersuperfície minimal tem curvatura média nula, sua soma é zero. Qual é a terceira curvatura principal?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma das três curvaturas principais deve se anular, então a terceira é menos a soma de %d e %d, resultando em %d.", a, b, ans),
			geoMeta{unit: "curvature", dimension: "1/L", signConvention: "minimalidade significa que o traço da segunda forma fundamental se anula", coordinates: "direções de curvatura principal em um ponto de uma superfície minimal", modelValidity: "subvariedade minimal suave do espaço euclidiano", limitingCase: "o plano é a superfície minimal de curvatura nula"},
			map[string]int{"a": a, "b": b})
	case "minimal_gauss_curvature_negative":
		a := rng(2, 250)
		d := rng(3, 20)
		ans := -a * a
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície minimal no espaço euclidiano de dimensão %d tem curvaturas principais %d e menos %d em um ponto. Qual é a sua curvatura gaussiana?", d, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A curvatura gaussiana é o produto das curvaturas principais, então %d vezes menos %d resulta em %d.", a, a, ans),
			geoMeta{unit: "curvature", dimension: "1/L^2", signConvention: "minimalidade significa que o traço da segunda forma fundamental se anula", coordinates: "direções de curvatura principal em um ponto de uma superfície minimal", modelValidity: "subvariedade minimal suave do espaço euclidiano", limitingCase: "o plano é a superfície minimal de curvatura nula"},
			map[string]int{"a": a, "d": d})
	case "minimal_second_ff_norm_sq":
		a := rng(2, 250)
		d := rng(3, 20)
		ans := 2 * a * a
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície minimal no espaço euclidiano de dimensão %d tem curvaturas principais %d e menos %d em um ponto. Qual é a norma ao quadrado de sua segunda forma fundamental, igual à soma dos quadrados das curvaturas principais?", d, a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma dos quadrados é %d ao quadrado mais %d ao quadrado, que resulta em %d.", a, a, ans),
			geoMeta{unit: "curvatura ao quadrado", dimension: "1/L^2", signConvention: "minimalidade significa que o traço da segunda forma fundamental se anula", coordinates: "direções de curvatura principal em um ponto de uma superfície minimal", modelValidity: "subvariedade minimal suave do espaço euclidiano", limitingCase: "o plano é a superfície minimal de curvatura nula"},
			map[string]int{"a": a, "d": d})
	case "gaussbonnet_genus_boundary":
		g := rng(0, 80)
		b := rng(0, 40)
		ans := 4 - 4*g - 2*b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície compacta, conexa e orientada tem gênero %d e %d componentes de fronteira, com cada componente de fronteira geodésica. Sua característica de Euler é dois menos duas vezes o gênero menos o número de fronteiras. Pelo teorema de Gauss-Bonnet, a integral da curvatura total dividida por pi é igual a duas vezes a característica de Euler. Qual é esse valor?", g, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A característica de Euler é dois menos duas vezes %d menos %d. O dobro disso é %d.", g, b, ans),
			geoMeta{unit: "integral da curvatura sobre pi", dimension: "1", signConvention: "a orientação fixa o sinal das integrais de curvatura e de curvatura geodésica", coordinates: "superfície compacta orientada com ou sem bordo", modelValidity: "superfície suave compacta orientada com orientação de bordo", limitingCase: "característica de Euler zero faz a curvatura total do toro fechado se anular"},
			map[string]int{"g": g, "b": b})
	case "gaussbonnet_polygon_excess":
		n := rng(3, 15)
		alpha := rng(150, 178)
		ans := n*alpha - (n-2)*180
		return mk(kind, label, kp,
			fmt.Sprintf("Um %d-gono geodésico em uma superfície tem todos os %d ângulos internos iguais a %d graus. Sua integral de curvatura total é igual à soma dos ângulos menos %d menos duas vezes 180 graus. Qual é essa integral de curvatura em graus?", n, n, alpha, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma dos ângulos é %d vezes %d, e subtrair %d menos duas vezes 180 dá %d.", n, alpha, n, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "a orientação fixa o sinal das integrais de curvatura e de curvatura geodésica", coordinates: "superfície compacta orientada com ou sem bordo", modelValidity: "superfície suave compacta orientada com orientação de bordo", limitingCase: "característica de Euler zero faz a curvatura total do toro fechado se anular"},
			map[string]int{"n": n, "alpha": alpha})
	case "gaussbonnet_annulus_curvature":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := b - a
		return mk(kind, label, kp,
			fmt.Sprintf("Um anel em uma superfície tem o bordo externo contribuindo com %d pi e o bordo interno contribuindo com menos %d pi para a integral de curvatura geodésica total. Como um anel tem característica de Euler zero, Gauss-Bonnet força a integral de curvatura total mais a integral de curvatura geodésica a se anular. Qual é a integral de curvatura total dividida por pi?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A característica de Euler zero dá a integral de curvatura dividida por pi igual a menos o coeficiente de curvatura geodésica, que é menos (%d menos %d) = %d.", a, b, ans),
			geoMeta{unit: "integral da curvatura sobre pi", dimension: "1", signConvention: "a orientação fixa o sinal das integrais de curvatura e de curvatura geodésica", coordinates: "superfície compacta orientada com ou sem bordo", modelValidity: "superfície suave compacta orientada com orientação de bordo", limitingCase: "característica de Euler zero faz a curvatura total do toro fechado se anular"},
			map[string]int{"a": a, "b": b})
	case "comparison_myers_diameter":
		n := rng(2, 120)
		R := rng(2, 300)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Uma variedade riemanniana %d-dimensional completa e conexa satisfaz curvatura de Ricci pelo menos %d menos um dividido por R ao quadrado para todo vetor unitário, com R = %d. Pelo teorema de Bonnet-Myers seu diâmetro é no máximo pi vezes R. Qual é essa cota de diâmetro dividida por pi?", n, n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("A cota de diâmetro é pi vezes %d, então dividir por pi dá %d.", R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "curvatura positiva limita o diâmetro e a distância conjugada por cima", coordinates: "bolas geodésicas ou geodésicas em uma variedade completa", modelValidity: "variedade riemanniana completa com cota de curvatura de Ricci ou seccional", limitingCase: "espaço euclidiano plano não tem cota de diâmetro finita"},
			map[string]int{"n": n, "R": R})
	case "comparison_volume_ratio":
		n := rng(2, 50)
		r := rng(2, 150)
		ans := ipow(2, n)
		return mk(kind, label, kp,
			fmt.Sprintf("No espaço euclidiano de dimensão %d, uma bola de raio %d é escalada para um raio duas vezes maior. Por homogeneidade seu volume é multiplicado por dois elevado à dimensão. Qual é a razão entre o novo volume e o volume antigo?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Escalar todas as %d direções coordenadas por dois multiplica o volume por dois elevado a %d, o que dá %d.", n, n, ans),
			geoMeta{unit: "razão de volumes", dimension: "1", signConvention: "curvatura positiva limita o diâmetro e a distância conjugada por cima", coordinates: "bolas geodésicas ou geodésicas em uma variedade completa", modelValidity: "variedade riemanniana completa com cota de curvatura de Ricci ou seccional", limitingCase: "espaço euclidiano plano não tem cota de diâmetro finita"},
			map[string]int{"n": n, "r": r})
	case "comparison_sectional_conjugate_bound":
		n := rng(2, 120)
		R := rng(2, 300)
		ans := R
		return mk(kind, label, kp,
			fmt.Sprintf("Uma %d-variedade riemanniana completa tem curvatura seccional no máximo um dividido por R ao quadrado com R = %d. Pela comparação de Rauch a primeira distância conjugada ao longo de qualquer geodésica é pelo menos pi vezes R. Qual é essa cota inferior dividida por pi?", n, R),
			strconv.Itoa(ans),
			fmt.Sprintf("A cota inferior é pi vezes %d, então dividir por pi dá %d.", R, ans),
			geoMeta{unit: "comprimento sobre pi", dimension: "L", signConvention: "curvatura positiva limita o diâmetro e a distância conjugada por cima", coordinates: "bolas geodésicas ou geodésicas em uma variedade completa", modelValidity: "variedade riemanniana completa com cota de curvatura de Ricci ou seccional", limitingCase: "espaço euclidiano plano não tem cota de diâmetro finita"},
			map[string]int{"n": n, "R": R})
	case "vectorbundle_total_dim":
		n := rng(2, 250)
		r := rng(1, 120)
		ans := n + r
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial de posto %d sobre uma variedade suave %d-dimensional tem espaço total de alguma dimensão. Qual é a dimensão do espaço total?", r, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do espaço total é a dimensão da base %d mais o posto da fibra %d, o que dá %d.", n, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "o posto da fibra é positivo e a dimensão total soma o posto à dimensão da base", coordinates: "coordenadas de trivialização local no espaço total e na base", modelValidity: "fibrado vetorial suave real ou complexo de posto finito", limitingCase: "o fibrado produto trivial realiza a fórmula da dimensão"},
			map[string]int{"n": n, "r": r})
	case "vectorbundle_transition_entries":
		n := rng(2, 250)
		r := rng(2, 100)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial de posto %d sobre uma variedade %d-dimensional tem funções de transição com valores no grupo linear geral de posto r. Cada matriz de transição tem %d linhas e %d colunas. Quantas entradas tem uma matriz de transição?", r, n, r, r),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz de transição é %d por %d, então tem %d vezes %d entradas, o que dá %d.", r, r, r, r, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "o posto da fibra é positivo e a dimensão total soma o posto à dimensão da base", coordinates: "coordenadas de trivialização local no espaço total e na base", modelValidity: "fibrado vetorial suave real ou complexo de posto finito", limitingCase: "o fibrado produto trivial realiza a fórmula da dimensão"},
			map[string]int{"n": n, "r": r})
	case "vectorbundle_tensor_rank":
		a := rng(2, 250)
		b := rng(2, 250)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Sobre uma variedade suave, um fibrado vetorial E tem posto %d e um fibrado vetorial F tem posto %d. Qual é o posto do fibrado produto tensorial E tensor F?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do produto tensorial das fibras é o produto dos postos das fibras, então %d vezes %d dá %d.", a, b, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "o posto da fibra é positivo e a dimensão total soma o posto à dimensão da base", coordinates: "coordenadas de trivialização local no espaço total e na base", modelValidity: "fibrado vetorial suave real ou complexo de posto finito", limitingCase: "o fibrado produto trivial realiza a fórmula da dimensão"},
			map[string]int{"a": a, "b": b})
	case "sections_derivative_count":
		r := rng(2, 150)
		n := rng(2, 150)
		ans := r * n
		return mk(kind, label, kp,
			fmt.Sprintf("Uma seção suave de um fibrado vetorial de posto %d sobre uma variedade %d-dimensional tem %d componentes em um referencial local. Quantos termos de derivadas parciais escalares aparecem na primeira expressão coordenada da derivada covariante da seção?", r, n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivar %d componentes da seção ao longo de %d direções coordenadas dá %d vezes %d derivadas parciais escalares, o que é %d.", r, n, r, n, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "as componentes se transformam sob mudança de referencial com matriz de transição invertível", coordinates: "coeficientes de referencial local e derivadas coordenadas", modelValidity: "seção suave de um fibrado vetorial de posto finito sobre uma variedade", limitingCase: "seção constante em um referencial global tem derivadas nulas"},
			map[string]int{"r": r, "n": n})
	case "frames_matrix_entries":
		n := rng(2, 300)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("Um referencial ortonormal em uma %d-variedade riemanniana é representado em uma carta de coordenadas local por uma matriz cujas colunas são campos vetoriais do referencial. A matriz tem %d linhas e %d colunas. Quantas entradas tem essa matriz de referencial?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz de referencial é %d por %d, então ela tem %d vezes %d entradas, o que dá %d.", n, n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "as componentes se transformam sob mudança de referencial com matriz de transição invertível", coordinates: "coeficientes de referencial local e derivadas coordenadas", modelValidity: "seção suave de um fibrado vetorial de posto finito sobre uma variedade", limitingCase: "seção constante em um referencial global tem derivadas nulas"},
			map[string]int{"n": n})
	case "frames_transition_det_diagonal":
		a := rng(2, 200)
		b := rng(2, 200)
		c := rng(2, 200)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("Uma mudança entre dois referenciais locais de um fibrado vetorial de posto três tem matriz de transição diagonal com entradas %d, %d e %d. Qual é o determinante dessa matriz de transição de referencial?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("O determinante de uma matriz de transição diagonal é o produto de suas entradas diagonais, que é %d.", ans),
			geoMeta{unit: "determinant", dimension: "1", signConvention: "as componentes se transformam sob mudança de referencial com matriz de transição invertível", coordinates: "coeficientes de referencial local e derivadas coordenadas", modelValidity: "seção suave de um fibrado vetorial de posto finito sobre uma variedade", limitingCase: "seção constante em um referencial global tem derivadas nulas"},
			map[string]int{"a": a, "b": b, "c": c})
	case "principal_total_dim":
		n := rng(2, 250)
		d := rng(1, 200)
		ans := n + d
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado principal P tem base uma variedade diferenciável de dimensão %d e grupo de estrutura de dimensão %d. Qual é a dimensão do espaço total P?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do espaço total é a dimensão da base %d mais a dimensão do grupo %d, o que dá %d.", n, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a ação de grupo à direita é livre e própria com base quociente", coordinates: "espaço total do fibrado principal sobre a base", modelValidity: "G-fibrado principal diferenciável com grupo de Lie G de dimensão finita", limitingCase: "o fibrado produto trivial realiza as dimensões da fibra e do total"},
			map[string]int{"n": n, "d": d})
	case "principal_orthogonal_fiber_dim":
		n := rng(2, 300)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("O fibrado de referenciais ortonormais de uma variedade riemanniana de dimensão %d tem grupo de estrutura O(n). Qual é a dimensão da fibra O(n)?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O grupo ortogonal O(n) tem dimensão %d vezes %d menos um dividido por dois, o que dá %d.", n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a ação de grupo à direita é livre e própria com base quociente", coordinates: "espaço total do fibrado principal sobre a base", modelValidity: "G-fibrado principal diferenciável com grupo de Lie G de dimensão finita", limitingCase: "o fibrado produto trivial realiza as dimensões da fibra e do total"},
			map[string]int{"n": n})
	case "principal_frame_total_dim":
		n := rng(2, 300)
		ans := n + n*n
		return mk(kind, label, kp,
			fmt.Sprintf("O fibrado de referenciais lineares completo de uma variedade diferenciável de dimensão %d tem grupo de estrutura GL(n). Qual é a dimensão do espaço total desse fibrado de referenciais?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A base tem dimensão %d e a fibra GL(n) tem dimensão %d ao quadrado, então o total é %d mais %d ao quadrado, o que dá %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a ação de grupo à direita é livre e própria com base quociente", coordinates: "espaço total do fibrado principal sobre a base", modelValidity: "G-fibrado principal diferenciável com grupo de Lie G de dimensão finita", limitingCase: "o fibrado produto trivial realiza as dimensões da fibra e do total"},
			map[string]int{"n": n})
	case "associated_total_dim":
		n := rng(2, 300)
		r := rng(1, 300)
		ans := n + r
		return mk(kind, label, kp,
			fmt.Sprintf("Dado um fibrado principal sobre uma base de dimensão %d e uma representação do grupo de estrutura em um espaço vetorial de dimensão %d, o fibrado vetorial associado tem espaço total de alguma dimensão. Qual é essa dimensão?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão total do fibrado associado é a dimensão da base %d mais a dimensão da fibra %d, o que dá %d.", n, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "o fibrado associado usa a representação escolhida do grupo de estrutura", coordinates: "coordenadas do espaço de representação da fibra", modelValidity: "fibrado principal diferenciável e representação de dimensão finita", limitingCase: "o fibrado principal trivial dá o fibrado produto associado trivial"},
			map[string]int{"n": n, "r": r})
	case "associated_end_dim":
		r := rng(2, 400)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial associado é construído a partir de uma representação em End(V), onde o espaço de representação da base V tem dimensão %d. Qual é o posto desse fibrado associado?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("End(V) tem dimensão %d ao quadrado, então o posto do fibrado associado é %d vezes %d, o que dá %d.", r, r, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "o fibrado associado usa a representação escolhida do grupo de estrutura", coordinates: "coordenadas do espaço de representação da fibra", modelValidity: "fibrado principal diferenciável e representação de dimensão finita", limitingCase: "o fibrado principal trivial dá o fibrado produto associado trivial"},
			map[string]int{"r": r})
	case "associated_tensor_rank":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Dois fibrados vetoriais associados sobre o mesmo fibrado principal usam representações de dimensões %d e %d. Qual é o posto do fibrado associado para a representação do produto tensorial delas?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão da representação do produto tensorial multiplica as dimensões das fibras, então %d vezes %d dá %d.", a, b, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "o fibrado associado usa a representação escolhida do grupo de estrutura", coordinates: "coordenadas do espaço de representação da fibra", modelValidity: "fibrado principal diferenciável e representação de dimensão finita", limitingCase: "o fibrado principal trivial dá o fibrado produto associado trivial"},
			map[string]int{"a": a, "b": b})
	case "connection_horizontal_dim":
		N := rng(20, 500)
		d := rng(1, N-1)
		ans := N - d
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado principal P tem dimensão total %d e grupo de estrutura de dimensão %d. Uma conexão de Ehresmann dá uma distribuição horizontal complementar às fibras verticais. Qual é a dimensão da distribuição horizontal em cada ponto?", N, d),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão horizontal é a dimensão total %d menos a dimensão vertical %d, o que dá %d.", N, d, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a conexão divide o espaço tangente em subespaços vertical e horizontal", coordinates: "distribuição horizontal e coordenadas do potencial de gauge local", modelValidity: "conexão de Ehresmann diferenciável em um fibrado principal", limitingCase: "a conexão produto plana dá potencial de gauge nulo"},
			map[string]int{"N": N, "d": d})
	case "connection_form_components":
		n := rng(2, 300)
		d := rng(1, 300)
		ans := n * d
		return mk(kind, label, kp,
			fmt.Sprintf("Uma 1-forma de conexão local em uma base de dimensão %d assume valores em uma álgebra de Lie de dimensão %d. Quantas funções componentes escalares independentes a 1-forma de conexão tem?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma 1-forma tem %d componentes coordenadas e a álgebra de Lie tem %d elementos de base, então o produto dá %d componentes de equação.", n, d, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "a conexão divide o espaço tangente em subespaços vertical e horizontal", coordinates: "distribuição horizontal e coordenadas do potencial de gauge local", modelValidity: "conexão de Ehresmann diferenciável em um fibrado principal", limitingCase: "a conexão produto plana dá potencial de gauge nulo"},
			map[string]int{"n": n, "d": d})
	case "connection_covariant_component":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a*c + b
		return mk(kind, label, kp,
			fmt.Sprintf("Ao longo de uma curva, uma conexão de posto um tem coeficiente A = %d. Em um ponto, o valor da seção é s = %d e sua derivada ordinária ao longo da curva é %d. Qual é a componente da derivada covariante, igual à derivada ordinária mais A vezes s?", a, c, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Some o termo de conexão %d vezes %d à derivada ordinária %d para obter %d.", a, c, b, ans),
			geoMeta{unit: "componente da derivada covariante", dimension: "1", signConvention: "a conexão divide o espaço tangente em subespaços vertical e horizontal", coordinates: "distribuição horizontal e coordenadas do potencial de gauge local", modelValidity: "conexão de Ehresmann diferenciável em um fibrado principal", limitingCase: "a conexão produto plana dá potencial de gauge nulo"},
			map[string]int{"a": a, "b": b, "c": c})
	case "curvatureform_components":
		n := rng(3, 120)
		d := rng(1, 120)
		ans := n * (n - 1) / 2 * d
		return mk(kind, label, kp,
			fmt.Sprintf("Uma 2-forma de curvatura com valores na álgebra de Lie em uma base de dimensão %d assume valores em uma álgebra de Lie de dimensão %d. Quantas componentes escalares independentes ela tem?", n, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma 2-forma tem %d vezes %d menos um dividido por dois componentes, e a álgebra de Lie adiciona %d valores por componente, resultando em %d.", n, n, d, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "a forma de curvatura usa dA + A wedge A para conexões matriciais", coordinates: "coordenadas da 2-forma base e componentes da álgebra de Lie da fibra", modelValidity: "conexão suave em um fibrado principal sobre uma base de dimensão finita", limitingCase: "conexão abeliana reduz a curvatura a dA"},
			map[string]int{"n": n, "d": d})
	case "curvatureform_abelian_d_coefficient":
		a := rng(1, 200)
		b := rng(1, 200)
		ans := a - b
		return mk(kind, label, kp,
			fmt.Sprintf("No plano euclidiano, uma 1-forma de conexão abeliana é A = %d x dy + %d y dx. Sua curvatura é dA = c dx wedge dy. Qual é o coeficiente c?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Derivando, obtém-se %d dx wedge dy menos %d dx wedge dy, então o coeficiente é %d menos %d, o que dá %d.", a, b, a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "a forma de curvatura usa dA + A wedge A para conexões matriciais", coordinates: "coordenadas da 2-forma base e componentes da álgebra de Lie da fibra", modelValidity: "conexão suave em um fibrado principal sobre uma base de dimensão finita", limitingCase: "conexão abeliana reduz a curvatura a dA"},
			map[string]int{"a": a, "b": b})
	case "curvatureform_flux_rectangle":
		a := rng(2, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("Uma conexão U(1) tem 2-forma de curvatura constante F = %d dx wedge dy no plano euclidiano. Qual é a integral do fluxo total de F sobre o retângulo com lados de comprimentos %d e %d?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("O fluxo é o coeficiente de curvatura %d vezes a área %d vezes %d, o que dá %d.", a, b, c, ans),
			geoMeta{unit: "flux", dimension: "1", signConvention: "a forma de curvatura usa dA + A wedge A para conexões matriciais", coordinates: "coordenadas da 2-forma base e componentes da álgebra de Lie da fibra", modelValidity: "conexão suave em um fibrado principal sobre uma base de dimensão finita", limitingCase: "conexão abeliana reduz a curvatura a dA"},
			map[string]int{"a": a, "b": b, "c": c})
	case "holonomy_cone_units":
		n := rng(3, 400)
		m := rng(1, n-1)
		ans := n - m
		return mk(kind, label, kp,
			fmt.Sprintf("Um cone é formado identificando as arestas de um setor circular de ângulo total dois pi vezes m dividido por n, com m = %d e n = %d. O transporte paralelo ao redor do vértice do cone gira os vetores em dois pi vezes (n menos m) dividido por n. Qual é esse ângulo de holonomia medido em unidades de dois pi dividido por n?", m, n),
			strconv.Itoa(ans),
			fmt.Sprintf("O ângulo de rotação é dois pi vezes %d menos %d dividido por %d. Dividindo por dois pi sobre %d, obtém-se %d menos %d, que é %d.", n, m, n, n, n, m, ans),
			geoMeta{unit: "unidades de ângulo", dimension: "1", signConvention: "a orientação da rotação de holonomia segue o transporte paralelo ao longo do laço", coordinates: "laços com ponto base e vetores da fibra em um ponto base", modelValidity: "conexão suave em um fibrado vetorial ou principal", limitingCase: "conexão plana trivial tem holonomia trivial"},
			map[string]int{"m": m, "n": n})
	case "holonomy_sphere_triangle_excess":
		A := rng(61, 130)
		B := rng(61, 130)
		C := rng(61, 130)
		ans := A + B + C - 180
		return mk(kind, label, kp,
			fmt.Sprintf("Na esfera unitária, um triângulo geodésico tem ângulos internos %d, %d e %d graus. O transporte paralelo ao redor do triângulo gira os vetores tangentes pelo excesso esférico. Qual é o ângulo de rotação da holonomia em graus?", A, B, C),
			strconv.Itoa(ans),
			fmt.Sprintf("O ângulo de rotação é %d mais %d mais %d menos 180 graus, o que dá %d.", A, B, C, ans),
			geoMeta{unit: "degrees", dimension: "1", signConvention: "a orientação da rotação de holonomia segue o transporte paralelo ao longo do laço", coordinates: "laços com ponto base e vetores da fibra em um ponto base", modelValidity: "conexão suave em um fibrado vetorial ou principal", limitingCase: "conexão plana trivial tem holonomia trivial"},
			map[string]int{"A": A, "B": B, "C": C})
	case "holonomy_full_gl_dimension":
		r := rng(2, 500)
		ans := r * r
		return mk(kind, label, kp,
			fmt.Sprintf("Uma conexão genérica em um fibrado vetorial real de posto %d tem grupo de holonomia GL(r) completo. Qual é a dimensão desse grupo de holonomia?", r),
			strconv.Itoa(ans),
			fmt.Sprintf("O grupo linear geral GL(r) consiste em matrizes arbitrárias %d por %d, então sua dimensão é %d ao quadrado, o que dá %d.", r, r, r, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a orientação da rotação de holonomia segue o transporte paralelo ao longo do laço", coordinates: "laços com ponto base e vetores da fibra em um ponto base", modelValidity: "conexão suave em um fibrado vetorial ou principal", limitingCase: "conexão plana trivial tem holonomia trivial"},
			map[string]int{"r": r})
	case "charclass_chern_degree":
		r := rng(2, 300)
		i := rng(1, r)
		ans := 2 * i
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial complexo tem posto %d. Sua classe de Chern com índice i = %d está na cohomologia integral de grau dois vezes i. Qual é esse grau de cohomologia?", r, i),
			strconv.Itoa(ans),
			fmt.Sprintf("A classe de Chern de índice %d tem grau de cohomologia real dois vezes %d, o que dá %d.", i, i, ans),
			geoMeta{unit: "grau de cohomologia", dimension: "1", signConvention: "o grau da classe característica é fixado pelo grau de cohomologia da classe", coordinates: "anel de cohomologia da variedade base", modelValidity: "fibrado vetorial de posto finito sobre uma variedade diferenciável", limitingCase: "classe acima do posto do fibrado se anula"},
			map[string]int{"r": r, "i": i})
	case "charclass_pontryagin_degree":
		i := rng(1, 200)
		r := rng(2*i, 2*i+100)
		ans := 4 * i
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial real tem posto %d. Sua classe de Pontryagin com índice i = %d está na cohomologia integral de grau quatro vezes i. Qual é esse grau de cohomologia?", r, i),
			strconv.Itoa(ans),
			fmt.Sprintf("A classe de Pontryagin de índice %d tem grau de cohomologia quatro vezes %d, o que dá %d.", i, i, ans),
			geoMeta{unit: "grau de cohomologia", dimension: "1", signConvention: "o grau da classe característica é fixado pelo grau de cohomologia da classe", coordinates: "anel de cohomologia da variedade base", modelValidity: "fibrado vetorial de posto finito sobre uma variedade diferenciável", limitingCase: "classe acima do posto do fibrado se anula"},
			map[string]int{"r": r, "i": i})
	case "charclass_chern_total_components":
		r := rng(1, 500)
		ans := r + 1
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial complexo de posto %d tem uma classe de Chern total com uma componente constante e classes de Chern do índice um até %d. Quantas componentes de cohomologia homogêneas aparecem na classe de Chern total, incluindo a componente constante?", r, r),
			strconv.Itoa(ans),
			fmt.Sprintf("A classe de Chern total tem componentes do índice zero até %d, então o número de componentes é %d mais um, o que dá %d.", r, r, ans),
			geoMeta{unit: "components", dimension: "1", signConvention: "o grau da classe característica é fixado pelo grau de cohomologia da classe", coordinates: "anel de cohomologia da variedade base", modelValidity: "fibrado vetorial de posto finito sobre uma variedade diferenciável", limitingCase: "classe acima do posto do fibrado se anula"},
			map[string]int{"r": r})
	case "chern_c1_sum":
		a := rng(1, 250)
		b := rng(1, 250)
		c := rng(1, 250)
		ans := a + b + c
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial complexo de posto três tem raízes de Chern %d, %d e %d. Sua primeira classe de Chern é a soma das raízes. Qual é c1?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("A primeira classe de Chern é %d mais %d mais %d, o que dá %d.", a, b, c, ans),
			geoMeta{unit: "coeficiente de cohomologia", dimension: "1", signConvention: "raízes e classes de Chern são invariantes polinomiais simétricos", coordinates: "fibra de fibrado vetorial complexo e grau de cohomologia", modelValidity: "fibrado vetorial complexo sobre uma variedade diferenciável", limitingCase: "fibrado de retas de posto um mantém apenas c0 e c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "chern_c2_pairs":
		a := rng(1, 200)
		b := rng(1, 200)
		c := rng(1, 200)
		ans := a*b + a*c + b*c
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial complexo de posto três tem raízes de Chern %d, %d e %d. Sua segunda classe de Chern é a soma dos produtos dois a dois das raízes. Qual é c2?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Some os produtos dois a dois %d vezes %d mais %d vezes %d mais %d vezes %d para obter %d.", a, b, a, c, b, c, ans),
			geoMeta{unit: "coeficiente de cohomologia", dimension: "1", signConvention: "raízes e classes de Chern são invariantes polinomiais simétricos", coordinates: "fibra de fibrado vetorial complexo e grau de cohomologia", modelValidity: "fibrado vetorial complexo sobre uma variedade diferenciável", limitingCase: "fibrado de retas de posto um mantém apenas c0 e c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "chern_top_product":
		a := rng(1, 250)
		b := rng(1, 250)
		c := rng(1, 250)
		ans := a * b * c
		return mk(kind, label, kp,
			fmt.Sprintf("Um fibrado vetorial complexo de posto três tem raízes de Chern %d, %d e %d. Sua classe de Chern superior c3 é o produto das raízes. Qual é c3?", a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("A classe de Chern superior é o produto %d vezes %d vezes %d, o que dá %d.", a, b, c, ans),
			geoMeta{unit: "coeficiente de cohomologia", dimension: "1", signConvention: "raízes e classes de Chern são invariantes polinomiais simétricos", coordinates: "fibra de fibrado vetorial complexo e grau de cohomologia", modelValidity: "fibrado vetorial complexo sobre uma variedade diferenciável", limitingCase: "fibrado de retas de posto um mantém apenas c0 e c1"},
			map[string]int{"a": a, "b": b, "c": c})
	case "euler_genus_closed":
		g := rng(0, 500)
		ans := 2 - 2*g
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície fechada, conexa e orientável tem gênero %d. Pelo teorema de Gauss-Bonnet, sua característica de Euler é igual à avaliação da classe de Euler sobre a classe fundamental. Qual é sua característica de Euler?", g),
			strconv.Itoa(ans),
			fmt.Sprintf("A característica de Euler de uma superfície fechada orientável de gênero %d é dois menos duas vezes %d, o que dá %d.", g, g, ans),
			geoMeta{unit: "Característica de Euler", dimension: "1", signConvention: "a orientação fixa o sinal da característica de Euler e do número de Euler", coordinates: "topologia de superfície orientada e fibrado tangente", modelValidity: "superfície compacta orientada fechada ou com bordo", limitingCase: "esfera de gênero zero recupera característica de Euler dois"},
			map[string]int{"g": g})
	case "euler_nonorientable_genus":
		k := rng(1, 500)
		ans := 2 - k
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície fechada, conexa e não orientável é a soma conexa de %d planos projetivos reais. Qual é sua característica de Euler?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma soma conexa de %d planos projetivos tem característica de Euler dois menos %d, o que dá %d.", k, k, ans),
			geoMeta{unit: "Característica de Euler", dimension: "1", signConvention: "a orientação fixa o sinal da característica de Euler e do número de Euler", coordinates: "topologia de superfície orientada e fibrado tangente", modelValidity: "superfície compacta orientada fechada ou com bordo", limitingCase: "esfera de gênero zero recupera característica de Euler dois"},
			map[string]int{"k": k})
	case "euler_genus_boundary":
		g := rng(0, 300)
		b := rng(1, 200)
		ans := 2 - 2*g - b
		return mk(kind, label, kp,
			fmt.Sprintf("Uma superfície compacta, conexa e orientável tem gênero %d e %d componentes de bordo. Qual é sua característica de Euler?", g, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A característica de Euler é dois menos duas vezes o gênero %d menos o número de bordos %d, o que dá %d.", g, b, ans),
			geoMeta{unit: "Característica de Euler", dimension: "1", signConvention: "a orientação fixa o sinal da característica de Euler e do número de Euler", coordinates: "topologia de superfície orientada e fibrado tangente", modelValidity: "superfície compacta orientada fechada ou com bordo", limitingCase: "esfera de gênero zero recupera característica de Euler dois"},
			map[string]int{"g": g, "b": b})
	case "matrixlie_so_dimension":
		n := rng(2, 500)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("Qual é a dimensão do grupo de Lie ortogonal especial SO(n) para n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A álgebra de Lie so(%d) consiste em matrizes antissimétricas %d por %d, cuja dimensão é %d vezes %d menos um dividido por dois, o que dá %d.", n, n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a dimensão de um grupo de Lie matricial conta entradas reais independentes", coordinates: "entradas matriciais próximas da identidade com restrições de subgrupo fechado", modelValidity: "subgrupo matricial fechado de GL(n,R) ou GL(n,C)", limitingCase: "restrições ortogonais e unitárias reduzem a dimensão"},
			map[string]int{"n": n})
	case "matrixlie_su_dimension":
		n := rng(2, 500)
		ans := n*n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("Qual é a dimensão do grupo de Lie unitário especial SU(n) para n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A álgebra de Lie su(%d) consiste em matrizes anti-hermitianas de traço nulo %d por %d, cuja dimensão real é %d ao quadrado menos um, o que dá %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a dimensão de um grupo de Lie matricial conta entradas reais independentes", coordinates: "entradas matriciais próximas da identidade com restrições de subgrupo fechado", modelValidity: "subgrupo matricial fechado de GL(n,R) ou GL(n,C)", limitingCase: "restrições ortogonais e unitárias reduzem a dimensão"},
			map[string]int{"n": n})
	case "matrixlie_gl_dimension":
		n := rng(2, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("Qual é a dimensão do grupo de Lie linear geral GL(n,R) para n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O grupo GL(%d,R) é um subconjunto aberto de todas as matrizes reais %d por %d, então sua dimensão é %d ao quadrado, o que dá %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a dimensão de um grupo de Lie matricial conta entradas reais independentes", coordinates: "entradas matriciais próximas da identidade com restrições de subgrupo fechado", modelValidity: "subgrupo matricial fechado de GL(n,R) ou GL(n,C)", limitingCase: "restrições ortogonais e unitárias reduzem a dimensão"},
			map[string]int{"n": n})
	case "liegroup_torus_product_dim":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("Um grupo de Lie produto é o produto de um toro de dimensão %d e um toro de dimensão %d. Qual é a dimensão desse grupo de Lie produto?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("As dimensões se somam em produtos de grupos de Lie, então %d mais %d dá %d.", a, b, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a dimensão de um grupo de Lie é igual à dimensão de sua álgebra de Lie", coordinates: "coordenadas de grupo e quociente por subgrupo fechado", modelValidity: "grupo de Lie real de dimensão finita com subgrupo fechado", limitingCase: "o produto de toros abelianos soma as dimensões"},
			map[string]int{"a": a, "b": b})
	case "liegroup_quotient_dim":
		a := rng(4, 400)
		b := rng(1, a-1)
		ans := a - b
		return mk(kind, label, kp,
			fmt.Sprintf("G é um grupo de Lie de dimensão %d e H é um subgrupo de Lie fechado de dimensão %d. Qual é a dimensão do espaço homogêneo G/H?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do quociente é a dimensão do grupo %d menos a dimensão do subgrupo %d, o que dá %d.", a, b, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a dimensão de um grupo de Lie é igual à dimensão de sua álgebra de Lie", coordinates: "coordenadas de grupo e quociente por subgrupo fechado", modelValidity: "grupo de Lie real de dimensão finita com subgrupo fechado", limitingCase: "o produto de toros abelianos soma as dimensões"},
			map[string]int{"a": a, "b": b})
	case "liegroup_su_center_order":
		n := rng(2, 400)
		ans := n
		return mk(kind, label, kp,
			fmt.Sprintf("Qual é a ordem do centro do grupo unitário especial SU(n) para n = %d?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O centro de SU(%d) consiste em matrizes escalares com a n-ésima potência igual a um, então sua ordem é %d.", n, ans),
			geoMeta{unit: "elements", dimension: "1", signConvention: "a dimensão de um grupo de Lie é igual à dimensão de sua álgebra de Lie", coordinates: "coordenadas de grupo e quociente por subgrupo fechado", modelValidity: "grupo de Lie real de dimensão finita com subgrupo fechado", limitingCase: "o produto de toros abelianos soma as dimensões"},
			map[string]int{"n": n})
	case "lieexp_nilpotent_entry":
		a := rng(1, 200)
		t := rng(2, 200)
		ans := a * t
		return mk(kind, label, kp,
			fmt.Sprintf("Seja N uma matriz nilpotente 2 por 2 com N ao quadrado igual a zero e entrada superior direita %d. A exponencial do grupo de Lie satisfaz exp(tN) = I + tN. Qual é a entrada superior direita de exp(tN) quando t = %d?", a, t),
			strconv.Itoa(ans),
			fmt.Sprintf("A entrada superior direita de tN é t vezes %d, então com t = %d a entrada é %d.", a, t, ans),
			geoMeta{unit: "entrada da matriz", dimension: "1", signConvention: "a exponencial do grupo de Lie usa o fluxo no tempo um de campos vetoriais invariantes à esquerda", coordinates: "matriz da álgebra de Lie e coordenadas locais do grupo", modelValidity: "grupo de Lie matricial real de dimensão finita", limitingCase: "a matriz nula é levada ao elemento identidade"},
			map[string]int{"a": a, "t": t})
	case "lieexp_diagonal_logdet":
		a := rng(2, 300)
		b := rng(2, 300)
		ans := a + b
		return mk(kind, label, kp,
			fmt.Sprintf("Para a matriz diagonal X = diag(%d,%d) em uma álgebra de Lie matricial, o determinante de exp(X) é igual à exponencial do traço. Qual é o logaritmo natural de det(exp(X))?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O traço é %d mais %d, e o logaritmo de det(exp(X)) é o traço, o que dá %d.", a, b, ans),
			geoMeta{unit: "trace", dimension: "1", signConvention: "a exponencial do grupo de Lie usa o fluxo no tempo um de campos vetoriais invariantes à esquerda", coordinates: "matriz da álgebra de Lie e coordenadas locais do grupo", modelValidity: "grupo de Lie matricial real de dimensão finita", limitingCase: "a matriz nula é levada ao elemento identidade"},
			map[string]int{"a": a, "b": b})
	case "lieexp_rotation_order":
		m := rng(2, 400)
		a := rng(1, m-1)
		ans := m / gcd(a, m)
		return mk(kind, label, kp,
			fmt.Sprintf("Em SO(2), o elemento exp(2 pi a/m J) com a = %d e m = %d é uma rotação de dois pi a dividido por m. Qual é a ordem desse elemento em SO(2)?", a, m),
			strconv.Itoa(ans),
			fmt.Sprintf("A ordem é m dividido pelo máximo divisor comum de a e m, então %d dividido por mdc(%d,%d) dá %d.", m, a, m, ans),
			geoMeta{unit: "order", dimension: "1", signConvention: "a exponencial do grupo de Lie usa o fluxo no tempo um de campos vetoriais invariantes à esquerda", coordinates: "matriz da álgebra de Lie e coordenadas locais do grupo", modelValidity: "grupo de Lie matricial real de dimensão finita", limitingCase: "a matriz nula é levada ao elemento identidade"},
			map[string]int{"a": a, "m": m})
	case "liehom_rank_nullity":
		a := rng(3, 400)
		k := rng(1, a-1)
		b := rng(a-k, a-k+150)
		ans := a - k
		return mk(kind, label, kp,
			fmt.Sprintf("Seja F um homomorfismo de grupos de Lie de um grupo de Lie de dimensão %d para um grupo de Lie de dimensão %d. Se o núcleo de F tem dimensão %d na identidade, qual é o posto da diferencial de F na identidade?", a, b, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O teorema do posto e da nulidade dá a dimensão do domínio %d menos a dimensão do núcleo %d, que é %d.", a, k, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "o funtor de Lie preserva colchetes e dimensões de núcleos", coordinates: "álgebras de Lie na identidade dos grupos de domínio e contradomínio", modelValidity: "homomorfismo de grupos de Lie diferenciável com grupos de dimensão finita", limitingCase: "o homomorfismo identidade tem dimensão de núcleo zero"},
			map[string]int{"a": a, "b": b, "k": k})
	case "liehom_torus_matrix_entries":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Um homomorfismo contínuo de grupos de Lie do toro de dimensão %d para o toro de dimensão %d é determinado por uma matriz inteira com %d linhas e %d colunas. Quantas entradas inteiras essa matriz tem?", a, b, b, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz tem %d linhas e %d colunas, então tem %d vezes %d entradas, o que dá %d.", b, a, b, a, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "o funtor de Lie preserva colchetes e dimensões de núcleos", coordinates: "álgebras de Lie na identidade dos grupos de domínio e contradomínio", modelValidity: "homomorfismo de grupos de Lie diferenciável com grupos de dimensão finita", limitingCase: "o homomorfismo identidade tem dimensão de núcleo zero"},
			map[string]int{"a": a, "b": b})
	case "liehom_circle_winding_kernel":
		k := rng(2, 400)
		ans := k
		return mk(kind, label, kp,
			fmt.Sprintf("O homomorfismo diferenciável de grupos no círculo envia z para z elevado ao expoente %d, um mapa de potência com número de rotação %d. Qual é a ordem de seu núcleo?", k, k),
			strconv.Itoa(ans),
			fmt.Sprintf("O núcleo consiste em %d raízes da unidade, então sua ordem é %d.", k, ans),
			geoMeta{unit: "elements", dimension: "1", signConvention: "o funtor de Lie preserva colchetes e dimensões de núcleos", coordinates: "álgebras de Lie na identidade dos grupos de domínio e contradomínio", modelValidity: "homomorfismo de grupos de Lie diferenciável com grupos de dimensão finita", limitingCase: "o homomorfismo identidade tem dimensão de núcleo zero"},
			map[string]int{"k": k})
	case "liestheorems_quotient_dim":
		n := rng(3, 400)
		k := rng(1, n-1)
		ans := n - k
		return mk(kind, label, kp,
			fmt.Sprintf("Uma álgebra de Lie g de dimensão finita tem dimensão %d e um ideal h tem dimensão %d. Pela correspondência de Lie, o grupo de Lie quociente integra g/h. Qual é a dimensão de g/h?", n, k),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão do quociente é a dimensão da álgebra %d menos a dimensão do ideal %d, o que dá %d.", n, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a correspondência de Lie preserva dimensões de quocientes e constantes de estrutura", coordinates: "bases da álgebra de Lie e grupo simplesmente conexo que integra", modelValidity: "álgebra de Lie real de dimensão finita ou grupo de Lie simplesmente conexo", limitingCase: "a álgebra de Lie abeliana integra para o espaço euclidiano"},
			map[string]int{"n": n, "k": k})
	case "liestheorems_extension_parameters":
		a := rng(1, 300)
		b := rng(1, 300)
		ans := a * b
		return mk(kind, label, kp,
			fmt.Sprintf("Pelo segundo teorema de Lie, um homomorfismo de álgebras de Lie de uma álgebra de Lie de dimensão %d para uma álgebra de Lie de dimensão %d é determinado pelas imagens de uma base. Essas imagens formam uma matriz com %d linhas e %d colunas. Quantos parâmetros escalares especificam o homomorfismo?", a, b, b, a),
			strconv.Itoa(ans),
			fmt.Sprintf("As imagens da base formam uma matriz %d por %d, então a contagem de parâmetros é %d vezes %d, o que dá %d.", b, a, b, a, ans),
			geoMeta{unit: "parameters", dimension: "1", signConvention: "a correspondência de Lie preserva dimensões de quocientes e constantes de estrutura", coordinates: "bases da álgebra de Lie e grupo simplesmente conexo que integra", modelValidity: "álgebra de Lie real de dimensão finita ou grupo de Lie simplesmente conexo", limitingCase: "a álgebra de Lie abeliana integra para o espaço euclidiano"},
			map[string]int{"a": a, "b": b})
	case "liestheorems_structure_constants":
		n := rng(2, 150)
		ans := n * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("Um colchete de Lie em um espaço vetorial real de dimensão %d é determinado por constantes de estrutura indexadas por três índices da base. Quantas posições brutas de constantes de estrutura existem antes de impor a antissimetria?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Três posições de índices independentes têm %d escolhas cada, então a contagem bruta é %d ao cubo, o que dá %d.", n, n, ans),
			geoMeta{unit: "slots", dimension: "1", signConvention: "a correspondência de Lie preserva dimensões de quocientes e constantes de estrutura", coordinates: "bases da álgebra de Lie e grupo simplesmente conexo que integra", modelValidity: "álgebra de Lie real de dimensão finita ou grupo de Lie simplesmente conexo", limitingCase: "a álgebra de Lie abeliana integra para o espaço euclidiano"},
			map[string]int{"n": n})
	case "liealgebras_so_dimension":
		n := rng(2, 500)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp,
			fmt.Sprintf("A álgebra de Lie so(n) consiste em matrizes reais antissimétricas de tamanho n por n. Para n = %d, qual é a dimensão de so(n)?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma matriz antissimétrica %d por %d é determinada por seu triângulo superior estrito, então a dimensão é %d vezes %d menos um dividido por dois, resultando em %d.", n, n, n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "O colchete de Lie é alternado e satisfaz a identidade de Jacobi", coordinates: "elementos de base e gerador das relações de colchete", modelValidity: "álgebra de Lie real de dimensão finita", limitingCase: "álgebra de Lie abeliana tem colchete nulo"},
			map[string]int{"n": n})
	case "liealgebras_heisenberg_dimension":
		k := rng(1, 500)
		ans := 2*k + 1
		return mk(kind, label, kp,
			fmt.Sprintf("A álgebra de Lie de Heisenberg com parâmetro k = %d tem k pares de geradores com comutadores centrais. Qual é a dimensão desta álgebra de Lie de Heisenberg?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Há %d pares de geradores mais um elemento central, então a dimensão é dois vezes %d mais um, resultando em %d.", k, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "O colchete de Lie é alternado e satisfaz a identidade de Jacobi", coordinates: "elementos de base e gerador das relações de colchete", modelValidity: "álgebra de Lie real de dimensão finita", limitingCase: "álgebra de Lie abeliana tem colchete nulo"},
			map[string]int{"k": k})
	case "liealgebras_jacobi_sum":
		a := rng(1, 250)
		b := rng(1, 250)
		ans := -(a + b)
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma álgebra de Lie, a identidade de Jacobi dá [X,[Y,Z]] mais [Y,[Z,X]] mais [Z,[X,Y]] igual a zero. Dois desses termos são iguais a %d W e %d W para um vetor fixo W. Qual é o coeficiente escalar de W no terceiro termo?", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Os três coeficientes devem somar zero, então o terceiro coeficiente é menos a soma de %d e %d, resultando em %d.", a, b, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "O colchete de Lie é alternado e satisfaz a identidade de Jacobi", coordinates: "elementos de base e gerador das relações de colchete", modelValidity: "álgebra de Lie real de dimensão finita", limitingCase: "álgebra de Lie abeliana tem colchete nulo"},
			map[string]int{"a": a, "b": b})
	case "bch_scaled_central_coeff":
		a := rng(2, 200)
		s := rng(2, 200)
		t := rng(2, 200)
		ans := s * t * a
		return mk(kind, label, kp,
			fmt.Sprintf("Sejam X e Y elementos da álgebra de Lie com [X,Y] = %d Z e todos os demais colchetes envolvendo Z iguais a zero. Para elementos escalonados sX e tY com s = %d e t = %d, a fórmula de Baker-Campbell-Hausdorff dá log(exp(sX) exp(tY)) = sX + tY + (c/2) Z. Qual é c?", a, s, t),
			strconv.Itoa(ans),
			fmt.Sprintf("O comutador é [sX,tY] = st vezes [X,Y] = %d vezes %d vezes %d Z. O meio-termo de BCH contribui com c/2 Z, então c é %d.", s, t, a, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "A convenção de BCH é log(exp X exp Y) com o meio-termo do comutador positivo", coordinates: "elementos da álgebra de Lie e colchetes aninhados", modelValidity: "elementos nilpotentes ou de norma pequena de uma álgebra de Lie de dimensão finita", limitingCase: "elementos que comutam truncam BCH para X + Y"},
			map[string]int{"a": a, "s": s, "t": t})
	case "bch_third_order_coeff":
		p := rng(1, 250)
		q := rng(1, 250)
		ans := p - q
		return mk(kind, label, kp,
			fmt.Sprintf("Em uma álgebra de Lie nilpotente, [X,Y] = Z, [X,Z] = %d W e [Y,Z] = %d W com W central. Os termos de grau três de Baker-Campbell-Hausdorff são um doze avos de [X,Z] menos um doze avos de [Y,Z]. Qual é doze vezes o coeficiente de W deles?", p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("Doze vezes o coeficiente de grau três é %d menos %d, o que dá %d.", p, q, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "A convenção de BCH é log(exp X exp Y) com o meio-termo do comutador positivo", coordinates: "elementos da álgebra de Lie e colchetes aninhados", modelValidity: "elementos nilpotentes ou de norma pequena de uma álgebra de Lie de dimensão finita", limitingCase: "elementos que comutam truncam BCH para X + Y"},
			map[string]int{"p": p, "q": q})
	case "bch_nilpotency_terms":
		k := rng(2, 500)
		ans := k
		return mk(kind, label, kp,
			fmt.Sprintf("Uma álgebra de Lie nilpotente tem classe de nilpotência %d, então todos os colchetes de comprimento maior que k se anulam. Na série de Baker-Campbell-Hausdorff para log(exp X exp Y), quantos níveis de grau de polinômios de Lie homogêneos do grau um até k são não nulos?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("Exatamente os níveis de grau um até %d sobrevivem, então há %d níveis homogêneos não nulos.", k, ans),
			geoMeta{unit: "levels", dimension: "1", signConvention: "A convenção de BCH é log(exp X exp Y) com o meio-termo do comutador positivo", coordinates: "elementos da álgebra de Lie e colchetes aninhados", modelValidity: "elementos nilpotentes ou de norma pequena de uma álgebra de Lie de dimensão finita", limitingCase: "elementos que comutam truncam BCH para X + Y"},
			map[string]int{"k": k})
	case "adjoint_matrix_entries":
		n := rng(2, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("Para uma álgebra de Lie de dimensão %d, o operador adjunto de X é um endomorfismo linear da álgebra de Lie. Em uma base escolhida, sua matriz tem %d linhas e %d colunas. Quantas entradas tem essa matriz adjunta?", n, n, n),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz adjunta é %d por %d, então tem %d entradas ao quadrado, resultando em %d.", n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "a ação adjunta é Ad_g X = g X g^{-1} para grupos de matrizes", coordinates: "base da álgebra de Lie e matriz do operador adjunto", modelValidity: "álgebra de Lie real ou complexa de dimensão finita", limitingCase: "álgebra de Lie abeliana tem ad nulo e núcleo igual à álgebra"},
			map[string]int{"n": n})
	case "adjoint_su_dimension":
		n := rng(2, 500)
		ans := n*n - 1
		return mk(kind, label, kp,
			fmt.Sprintf("A representação adjunta de SU(n) com n = %d atua em sua álgebra de Lie su(n). Qual é a dimensão deste espaço de representação?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A álgebra de Lie su(%d) tem dimensão real %d ao quadrado menos um, o que dá %d.", n, n, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a ação adjunta é Ad_g X = g X g^{-1} para grupos de matrizes", coordinates: "base da álgebra de Lie e matriz do operador adjunto", modelValidity: "álgebra de Lie real ou complexa de dimensão finita", limitingCase: "álgebra de Lie abeliana tem ad nulo e núcleo igual à álgebra"},
			map[string]int{"n": n})
	case "adjoint_heisenberg_kernel_dim":
		k := rng(1, 500)
		ans := 2 * k
		return mk(kind, label, kp,
			fmt.Sprintf("Na álgebra de Lie de Heisenberg de dimensão dois k mais um com k = %d, o operador adjunto de X para um gerador não nulo X na primeira direção abeliana tem posto um. Qual é a dimensão de seu núcleo?", k),
			strconv.Itoa(ans),
			fmt.Sprintf("A dimensão total é dois vezes %d mais um e o posto é um, então a dimensão do núcleo é dois vezes %d, resultando em %d.", k, k, ans),
			geoMeta{unit: "dimension", dimension: "1", signConvention: "a ação adjunta é Ad_g X = g X g^{-1} para grupos de matrizes", coordinates: "base da álgebra de Lie e matriz do operador adjunto", modelValidity: "álgebra de Lie real ou complexa de dimensão finita", limitingCase: "álgebra de Lie abeliana tem ad nulo e núcleo igual à álgebra"},
			map[string]int{"k": k})
	case "killing_sl2_diag_value":
		a := rng(1, 400)
		ans := 8 * a * a
		return mk(kind, label, kp,
			fmt.Sprintf("Em sl(2,R) a forma de Killing satisfaz B(X,Y) = 4 tr(XY). Para o elemento diagonal H = diag(%d, -%d), qual é B(H,H)?", a, a),
			strconv.Itoa(ans),
			fmt.Sprintf("O traço de H ao quadrado é %d ao quadrado mais %d ao quadrado, que é dois vezes %d ao quadrado. Multiplicando por quatro dá %d.", a, a, a, ans),
			geoMeta{unit: "valor da forma bilinear", dimension: "1", signConvention: "A forma de Killing B(X,Y) = tr(ad_X ad_Y) é simétrica", coordinates: "base da álgebra de Lie e elemento diagonal de Cartan", modelValidity: "álgebra de Lie de dimensão finita sobre um corpo de característica zero", limitingCase: "álgebra de Lie abeliana tem forma de Killing nula"},
			map[string]int{"a": a})
	case "killing_su_coefficient":
		n := rng(2, 500)
		ans := 2 * n
		return mk(kind, label, kp,
			fmt.Sprintf("Para su(n) com n = %d, a forma de Killing na representação fundamental satisfaz B(X,Y) = c tr(XY) para uma constante c. Qual é c?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("O cálculo do Coxeter dual para su(%d) dá coeficiente dois vezes %d, que é %d.", n, n, ans),
			geoMeta{unit: "coefficient", dimension: "1", signConvention: "A forma de Killing B(X,Y) = tr(ad_X ad_Y) é simétrica", coordinates: "base da álgebra de Lie e elemento diagonal de Cartan", modelValidity: "álgebra de Lie de dimensão finita sobre um corpo de característica zero", limitingCase: "álgebra de Lie abeliana tem forma de Killing nula"},
			map[string]int{"n": n})
	case "killing_radical_rank":
		n := rng(3, 500)
		r := rng(1, n-1)
		ans := n - r
		return mk(kind, label, kp,
			fmt.Sprintf("Uma álgebra de Lie de dimensão finita de dimensão %d tem forma de Killing com radical de dimensão %d. Qual é o posto de sua forma de Killing?", n, r),
			strconv.Itoa(ans),
			fmt.Sprintf("O posto é a dimensão %d menos a dimensão do radical %d, o que dá %d.", n, r, ans),
			geoMeta{unit: "rank", dimension: "1", signConvention: "A forma de Killing B(X,Y) = tr(ad_X ad_Y) é simétrica", coordinates: "base da álgebra de Lie e elemento diagonal de Cartan", modelValidity: "álgebra de Lie de dimensão finita sobre um corpo de característica zero", limitingCase: "álgebra de Lie abeliana tem forma de Killing nula"},
			map[string]int{"n": n, "r": r})
	case "roots_a_n_count":
		n := rng(1, 400)
		ans := n * (n + 1)
		return mk(kind, label, kp,
			fmt.Sprintf("O sistema de raízes do tipo A tem posto n e consiste nas diferenças da base padrão em um espaço de dimensão (n+1). Para n = %d, quantas raízes o tipo A tem?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Há %d mais uma coordenadas, dando (n+1)n raízes ordenadas, então %d vezes %d mais um dá %d.", n, n, n, ans),
			geoMeta{unit: "roots", dimension: "1", signConvention: "raízes são pesos não nulos de uma subálgebra de Cartan", coordinates: "sistema de raízes no espaço de pesos euclidiano e matriz de Cartan", modelValidity: "álgebra de Lie complexa semissimples de dimensão finita", limitingCase: "sistema de raízes A_1 de posto um tem duas raízes"},
			map[string]int{"n": n})
	case "roots_b_n_count":
		n := rng(1, 400)
		ans := 2 * n * n
		return mk(kind, label, kp,
			fmt.Sprintf("O sistema de raízes do tipo B tem posto n e consiste em raízes curtas mais ou menos vetores da base e raízes longas mais ou menos combinações de vetores da base. Para n = %d, quantas raízes o tipo B tem?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("Há 2n raízes curtas e 2n(n-1) raízes longas, totalizando 2n ao quadrado. Com n = %d isso dá %d.", n, ans),
			geoMeta{unit: "roots", dimension: "1", signConvention: "raízes são pesos não nulos de uma subálgebra de Cartan", coordinates: "sistema de raízes no espaço de pesos euclidiano e matriz de Cartan", modelValidity: "álgebra de Lie complexa semissimples de dimensão finita", limitingCase: "sistema de raízes A_1 de posto um tem duas raízes"},
			map[string]int{"n": n})
	case "roots_cartan_matrix_entries":
		n := rng(1, 500)
		ans := n * n
		return mk(kind, label, kp,
			fmt.Sprintf("A matriz de Cartan de uma álgebra de Lie complexa simples de posto %d é uma matriz inteira n por n. Quantas entradas essa matriz de Cartan tem?", n),
			strconv.Itoa(ans),
			fmt.Sprintf("A matriz de Cartan tem %d linhas e %d colunas, então tem %d ao quadrado entradas, dando %d.", n, n, n, ans),
			geoMeta{unit: "entries", dimension: "1", signConvention: "raízes são pesos não nulos de uma subálgebra de Cartan", coordinates: "sistema de raízes no espaço de pesos euclidiano e matriz de Cartan", modelValidity: "álgebra de Lie complexa semissimples de dimensão finita", limitingCase: "sistema de raízes A_1 de posto um tem duas raízes"},
			map[string]int{"n": n})
	}
	return mk(kind, label, kp, "Família de geometria diferencial desconhecida", "0", "Nenhuma família foi selecionada.", geoMeta{}, nil)
}
