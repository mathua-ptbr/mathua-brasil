package mathematicalphysics

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"sort"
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
	"mathphys.symp.symplectic_manifolds",
	"mathphys.symp.darboux_theorem",
	"mathphys.symp.hamiltonian_vf",
	"mathphys.symp.poisson_brackets",
	"mathphys.symp.canonical_transforms",
	"mathphys.symp.lagrangian_submanifolds",
	"mathphys.symp.liouville_integrability",
	"mathphys.symp.action_angle",
	"mathphys.symp.momentum_maps",
	"mathphys.symp.marsden_weinstein",
	"mathphys.qs.hilbert_axioms",
	"mathphys.qs.stone_unitary",
	"mathphys.qs.deficiency_indices",
	"mathphys.qs.kato_rellich",
	"mathphys.qs.schrodinger_spectrum",
	"mathphys.qs.minmax_courant",
	"mathphys.qs.quadratic_forms",
	"mathphys.qs.moller_scattering",
	"mathphys.qs.wiener_feynman_kac",
	"mathphys.qs.path_integrals",
	"mathphys.sym.wigner_theorem",
	"mathphys.sym.projective_reps",
	"mathphys.sym.su2_so3_spinors",
	"mathphys.sym.wigner_eckart",
	"mathphys.sym.lorentz_group",
	"mathphys.sym.poincare_algebra",
	"mathphys.sym.wigner_classification",
	"mathphys.sym.clifford_algebras",
	"mathphys.sym.dirac_equation",
	"mathphys.sym.cpt_discrete",
	"mathphys.sm.lattice_gibbs",
	"mathphys.sm.dlr_equations",
	"mathphys.sm.thermodynamic_limit",
	"mathphys.sm.transfer_matrix",
	"mathphys.sm.peierls_argument",
	"mathphys.sm.high_temp_cluster",
	"mathphys.sm.griffiths_fkg",
	"mathphys.sm.lee_yang",
	"mathphys.sm.block_spin_rg",
	"mathphys.sm.rg_universality",
	"mathphys.rg.lorentzian_causal",
	"mathphys.rg.timelike_geodesics",
	"mathphys.rg.einstein_equations",
	"mathphys.rg.schwarzschild",
	"mathphys.rg.kerr_black_holes",
	"mathphys.rg.energy_singularities",
	"mathphys.rg.gauge_bundles",
	"mathphys.rg.yang_mills",
	"mathphys.rg.instantons_selfdual",
	"mathphys.rg.topological_charges",
}

func refRound2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		return 0
	}
	return r
}

func refRound4(x float64) float64 {
	r := math.Round(x*10000) / 10000
	if math.Abs(r) < 1e-9 {
		return 0
	}
	return r
}

func refFmt2(x float64) string { return fmt.Sprintf("%.2f", refRound2(x)) }
func refFmt4(x float64) string { return fmt.Sprintf("%.4f", refRound4(x)) }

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

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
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

func refMod(a, m int) int {
	r := a % m
	if r < 0 {
		r += m
	}
	return r
}

func refAbs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func refIntFact(t *testing.T, facts map[string]string, key string) int {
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

func refFloatFact(t *testing.T, facts map[string]string, key string) float64 {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatalf("bad float fact %s=%q: %v", key, raw, err)
	}
	return v
}

func recomputeIndependent(t *testing.T, facts map[string]string) string {
	t.Helper()
	gi := func(k string) int { return refIntFact(t, facts, k) }
	gf := func(k string) float64 { return refFloatFact(t, facts, k) }
	itoa := strconv.Itoa
	switch facts["kind"] {
	// Subdomain 1: symplectic geometry
	case "symp_man_pairing":
		return itoa(gi("uq")*gi("vp") - gi("up")*gi("vq"))
	case "symp_man_closedness":
		return itoa(gi("a") + gi("b") + gi("c"))
	case "symp_man_volume":
		return itoa(refPow(gi("a")*gi("b"), gi("n")))
	case "darboux_volume_two_form":
		return itoa(2 * gi("a") * gi("b"))
	case "darboux_moser_critical":
		return refFmt2(float64(gi("a")) / float64(gi("a")-gi("b")))
	case "darboux_canonical_chart":
		return refFmt2(float64(gi("c")) / float64(gi("a")))
	case "ham_vf_magnitude":
		a, b, c, q, p := gf("a"), gf("b"), gf("c"), gf("q"), gf("p")
		qdot := 2*b*p + c*q
		pdot := -(2*a*q + c*p)
		return refFmt2(math.Hypot(qdot, pdot))
	case "ham_vf_divergence":
		return itoa(gi("a") + gi("d"))
	case "ham_vf_ellipse_area":
		return refFmt2(2 * math.Pi * gf("E") / math.Sqrt(gf("a")*gf("b")))
	case "poisson_polynomial":
		a, b, q, p := gi("a"), gi("b"), gi("q"), gi("p")
		return itoa(3 * a * b * q * q * p * p)
	case "poisson_evolution":
		return itoa(2 * (gi("a")*gi("p")*gi("p") - gi("b")*gi("q")*gi("q")))
	case "poisson_lie_poisson":
		return itoa((gi("a")*gi("d") - gi("b")*gi("c")) * gi("Lz"))
	case "canon_symplectic_entry":
		return itoa(gi("a")*gi("d") - gi("b")*gi("c"))
	case "canon_shear_hamiltonian":
		a, Q, P := gi("a"), gi("Q"), gi("P")
		return itoa((Q-a*P)*(Q-a*P) + P*P)
	case "canon_gen_function":
		return itoa(gi("a")*gi("P") + 2*gi("b")*gi("q"))
	case "lagrangian_complement_dim":
		return itoa(2*gi("n") - gi("k"))
	case "lagrangian_exterior_derivative":
		return itoa(gi("a") - gi("b"))
	case "lagrangian_hj_velocity":
		return refFmt2(float64(gi("a")*gi("q")+gi("b")) / float64(gi("m")))
	case "liouville_needed_integrals":
		return itoa(gi("n") - gi("m"))
	case "liouville_level_dimension":
		return itoa(2*gi("n") - gi("m"))
	case "liouville_winding_sum":
		return itoa((gi("a") + gi("b")) / refGCD(gi("a"), gi("b")))
	case "action_angle_action":
		return refFmt2(float64(gi("E")) / math.Sqrt(float64(gi("a")*gi("b"))))
	case "action_angle_frequency":
		return itoa(2*gi("a")*gi("I") + gi("b"))
	case "action_angle_adiabatic_box":
		return refFmt2(float64(gi("p1")*gi("L1")) / float64(gi("L2")))
	case "momentum_map_translation":
		return itoa(gi("p1") + gi("p2"))
	case "momentum_map_comomentum":
		return itoa(gi("a") * gi("b"))
	case "momentum_map_rotation":
		return itoa(gi("q1")*gi("p2") - gi("q2")*gi("p1"))
	case "marsden_reduced_dimension":
		return itoa(2*gi("n") - gi("g") - gi("h"))
	case "marsden_kernel_dimension":
		return itoa(gi("L") - gi("r"))
	case "marsden_cp_product_dim":
		return itoa(2 * (gi("n1") + gi("n2") - 2))

	// Subdomain 2: quantum and spectral theory
	case "hilbert_purity":
		p := float64(gi("m")) / float64(gi("d"))
		return refFmt4(p*p + (1-p)*(1-p))
	case "hilbert_born_prob":
		a, b, c := gi("a"), gi("b"), gi("c")
		return refFmt4(float64(a+b) / float64(a+b+c))
	case "hilbert_variance":
		p := float64(gi("m")) / float64(gi("d"))
		return refFmt4(p * (1 - p))
	case "stone_norm_distance":
		return refFmt4(2 * math.Abs(math.Sin(float64(gi("E")*gi("t"))/2.0)))
	case "stone_bohr_frequency":
		return itoa(gi("E2") - gi("E1"))
	case "stone_commutator_matrix":
		return itoa((gi("E1") - gi("E2")) * gi("a"))
	case "deficiency_boundary_form":
		return itoa(gi("uL")*gi("vL") - gi("u0")*gi("v0"))
	case "deficiency_neumann_dimension":
		return itoa(gi("d") + gi("a") + gi("b"))
	case "deficiency_unitary_dimension":
		return itoa(gi("n1")*gi("n1") + gi("n2")*gi("n2"))
	case "kato_rellich_resolvent_bound":
		return refFmt4(float64(gi("a10"))/10.0 + float64(gi("b"))/float64(gi("mu")))
	case "kato_rellich_lower_bound":
		return refFmt2(-10.0 * float64(gi("b")) / float64(10-gi("a10")))
	case "kato_rellich_hydrogen_energy":
		Z, n := gi("Z"), gi("n")
		return refFmt4(float64(Z*Z) / float64(2*n*n))
	case "schrod_box_energy":
		n, L := gi("n"), gi("L")
		return refFmt4(math.Pi * math.Pi * float64(n*n) / float64(L*L))
	case "schrod_landau_level":
		return refFmt2((float64(gi("n")) + 0.5) * float64(gi("B")))
	case "schrod_osc_degeneracy":
		return itoa(refChoose(gi("N")+gi("d")-1, gi("d")-1))
	case "minmax_rayleigh_2d":
		a, b, c, u, v := gf("a"), gf("b"), gf("c"), gf("u"), gf("v")
		return refFmt4((a*u*u + 2*c*u*v + b*v*v) / (u*u + v*v))
	case "minmax_ordered_eigenvalue":
		vals := []int{gi("e1"), gi("e2"), gi("e3"), gi("e4")}
		sort.Ints(vals)
		k := gi("k")
		return itoa(vals[k-1])
	case "minmax_box_3d_energy":
		n1, n2, n3, L := gi("n1"), gi("n2"), gi("n3"), gi("L")
		return refFmt4(math.Pi * math.Pi * float64(n1*n1+n2*n2+n3*n3) / float64(L*L))
	case "quadform_semibounded":
		return itoa(gi("a")*gi("u")*gi("u") + 2*gi("b")*gi("u")*gi("v") + gi("c")*gi("v")*gi("v"))
	case "quadform_kmln_bound":
		return refFmt2((1.0-float64(gi("a10"))/10.0)*float64(gi("m")) - float64(gi("b")))
	case "quadform_delta_bound_state":
		alpha := gi("alpha")
		return refFmt2(-float64(alpha*alpha) / (4.0 * float64(gi("c"))))
	case "moller_isometry_codim":
		return itoa(gi("N") - gi("r"))
	case "moller_cook_integrand":
		return refFmt4(float64(gi("C")) * math.Pow(float64(gi("R")), float64(1-gi("alpha"))))
	case "moller_partial_cross_section":
		k, l, deg := gi("k"), gi("l"), gi("deg")
		d := float64(deg) * math.Pi / 180.0
		return refFmt4((4 * math.Pi / float64(k*k)) * float64(2*l+1) * math.Sin(d) * math.Sin(d))
	case "kac_heat_kernel_diag":
		return refFmt4(math.Pow(4*math.Pi*gf("beta"), -0.5*gf("d")))
	case "kac_quadratic_variation":
		return itoa(gi("d") * gi("t"))
	case "kac_constant_potential_rate":
		return itoa(gi("c") * gi("beta"))
	case "path_trotter_bound":
		t, C, n := gi("t"), gi("C"), gi("n")
		return refFmt4(float64(t*t*C) / (2.0 * float64(n)))
	case "path_free_action":
		return refFmt4(float64(gi("m")*gi("dx")*gi("dx")) / (2.0 * float64(gi("t"))))
	case "path_midpoint_excess":
		return refFmt4(float64(gi("m")*gi("dx")*gi("dx")) / float64(gi("dt")))

	// Subdomain 3: symmetries and representations
	case "wigner_ray_probability":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		ip := a*c + b*d
		return refFmt4(float64(ip*ip) / float64((a*a+b*b)*(c*c+d*d)))
	case "wigner_antiunitary_conjugation":
		return itoa(-gi("b"))
	case "wigner_bargmann_phase":
		return itoa(refMod(gi("a")+gi("b")+gi("c"), 360))
	case "projective_multiplier_exponent":
		return itoa(refMod(gi("a")*gi("b"), gi("N")))
	case "projective_extension_order":
		return itoa(gi("n") * gi("k"))
	case "projective_weyl_commutator":
		return itoa(refMod(gi("a")*gi("d")-gi("b")*gi("c"), gi("N")))
	case "su2_so3_trace":
		return refFmt4(1.0 + 2.0*math.Cos(float64(gi("theta"))*math.Pi/180.0))
	case "su2_casimir_sum":
		n1, n2 := gi("n1"), gi("n2")
		return refFmt2((float64(n1*(n1+2)) + float64(n2*(n2+2))) / 4.0)
	case "su2_rotation_phase":
		if (gi("n")*gi("N"))%2 == 0 {
			return "1"
		}
		return "-1"
	case "wigner_eckart_component_count":
		return itoa(2*gi("k") + 1 + 2*gi("l") + 1)
	case "wigner_eckart_reduced_J":
		s := float64(gi("s"))
		return refFmt4(math.Sqrt(s * (s + 1)))
	case "wigner_eckart_triangle_count":
		n, m := gi("n"), gi("m")
		if m < n {
			n = m
		}
		return itoa(n + 1)
	case "lorentz_boost_gamma":
		return refFmt4(math.Cosh(float64(gi("r1")+gi("r2")) / 10.0))
	case "lorentz_sl2c_boost_time":
		eta := float64(gi("r")) / 10.0
		return refFmt4(math.Cosh(eta)*float64(gi("x0")) + math.Sinh(eta)*float64(gi("x3")))
	case "lorentz_irrep_dimension":
		return itoa((gi("a") + 1) * (gi("b") + 1))
	case "poincare_semidirect_translation":
		tx := gi("x1") - gi("y2")
		ty := gi("y1") + gi("x2")
		return itoa(tx*tx + ty*ty)
	case "poincare_pauli_lubanski_casimir":
		m, s := gi("m"), gi("s")
		return itoa(-m * m * s * (s + 1))
	case "poincare_spin_multiplicity":
		m2, c2 := gi("m2"), gi("c2")
		return itoa(int(math.Round(math.Sqrt(1.0 - 4.0*float64(c2)/float64(m2)))))
	case "wigner_momentum_invariant":
		E, px, py, pz := gi("E"), gi("px"), gi("py"), gi("pz")
		return itoa(E*E - px*px - py*py - pz*pz)
	case "wigner_polarization_count":
		n, h := gi("n"), gi("h")
		extra := 2
		if h == 0 {
			extra = 1
		}
		return itoa(n + 1 + extra)
	case "wigner_helicity_value":
		return fmt.Sprintf("%.1f", float64(gi("m"))/2.0)
	case "clifford_grade_dimension":
		return itoa(refChoose(gi("p")+gi("q"), gi("k")))
	case "clifford_spinor_dimension":
		return itoa(gi("N") * refPow(2, gi("d")/2))
	case "clifford_gamma_trace":
		a0, b0, b1, c1, d0, d1 := gi("a0"), gi("b0"), gi("b1"), gi("c1"), gi("d0"), gi("d1")
		ab := a0 * b0
		ad := a0 * d0
		bc := b1 * c1
		cd := c1 * d1
		return itoa(4 * (ab*cd + ad*bc))
	case "dirac_positive_energy":
		m, px, py, pz := gf("m"), gf("px"), gf("py"), gf("pz")
		return refFmt4(math.Sqrt(m*m + px*px + py*py + pz*pz))
	case "dirac_onshell_residual":
		E, px, py, pz, m := gi("E"), gi("px"), gi("py"), gi("pz"), gi("m")
		return itoa(E*E - px*px - py*py - pz*pz - m*m)
	case "dirac_spin_sum_trace":
		E1, E2, p1, q1, m := gi("E1"), gi("E2"), gi("p1"), gi("q1"), gi("m")
		return itoa(4 * (E1*E2 - p1*q1 + m*m))
	case "cpt_total_parity":
		if (gi("N")*(gi("L")+1))%2 == 0 {
			return "1"
		}
		return "-1"
	case "cpt_time_reversal_square":
		if gi("Nf")%2 == 0 {
			return "1"
		}
		return "-1"
	case "cpt_kramers_degeneracy":
		if gi("Nf")%2 == 1 {
			return "2"
		}
		return "1"

	// Subdomain 4: rigorous statistical mechanics
	case "lattice_gibbs_bonds":
		Lx, Ly := gi("Lx"), gi("Ly")
		return itoa(Lx*(Ly-1) + Ly*(Lx-1))
	case "lattice_gibbs_boltzmann_prob":
		return refFmt4(1.0 / (1.0 + float64(gi("g"))*math.Exp(-float64(gi("beta")*gi("Delta")))))
	case "lattice_gibbs_kl_excess":
		a, b, c, d := gf("a"), gf("b"), gf("c"), gf("d")
		p := a / (a + b)
		q := c / (c + d)
		ans := p*math.Log(p/q) + (1-p)*math.Log((1-p)/(1-q))
		if ans < 0 {
			ans = 0
		}
		return refFmt4(ans)
	case "dlr_single_site_expectation":
		return refFmt4(math.Tanh(float64(gi("q")) / 10.0 * float64(gi("S"))))
	case "dlr_conditional_probability":
		return refFmt4(1.0 / (1.0 + math.Exp(-2.0*float64(gi("q"))/10.0*float64(gi("S")))))
	case "dlr_phase_coexistence_magnetization":
		return refFmt2(float64(gi("m0")) * float64(2*gi("a")-10) / 10.0)
	case "thermo_limit_surface_ratio":
		return refFmt4(float64(2*gi("d")) / float64(gi("L")))
	case "thermo_limit_subcube_count":
		return itoa(refPow(gi("k"), gi("d")))
	case "thermo_limit_ising_ground_energy":
		return itoa(-gi("d")*gi("J") - refAbs(gi("h")))
	case "transfer_matrix_trace":
		return refFmt4(2.0 * math.Exp(float64(gi("q"))/10.0) * math.Cosh(float64(gi("p"))/10.0))
	case "transfer_matrix_free_energy":
		return refFmt4(math.Log(2.0 * math.Cosh(float64(gi("a"))/float64(gi("b")))))
	case "transfer_matrix_correlation":
		return refFmt4(math.Pow(math.Tanh(float64(gi("a"))/float64(gi("b"))), float64(gi("r"))))
	case "peierls_energy_penalty":
		return itoa(2 * gi("J") * gi("L"))
	case "peierls_probability_exponent":
		return refFmt4(2.0 * (float64(gi("q")) / 10.0) * float64(gi("J")*gi("L")))
	case "peierls_convergence_parameter":
		return refFmt4(3.0 * math.Exp(-2.0*float64(gi("b")*gi("j"))/10.0))
	case "high_temp_contour_weight":
		return refFmt4(math.Pow(math.Tanh(float64(gi("b")*gi("j"))/10.0), float64(gi("L"))))
	case "high_temp_penrose_tree_bound":
		n := gi("n")
		w := float64(gi("a")) / 10.0
		return refFmt4(float64(refPow(n, n-2)) * math.Pow(w, float64(n)))
	case "high_temp_kotecky_preiss_radius":
		return refFmt4(1.0 / (float64(2*gi("d")+1) * math.E))
	case "griffiths_ferro_single_spin":
		K := float64(gi("q")) / 10.0
		H := float64(gi("p")) / 10.0
		return refFmt4(math.Sinh(2*H) / (math.Cosh(2*H) + math.Exp(-2*K)))
	case "griffiths_fkg_lattice_ratio":
		return refFmt4(4.0 * float64(gi("b")*gi("j")) / 10.0)
	case "griffiths_covariance_margin":
		K := float64(gi("q")) / 10.0
		H := float64(gi("p")) / 10.0
		den := math.Cosh(2*H) + math.Exp(-2*K)
		m1 := math.Sinh(2*H) / den
		m12 := (math.Cosh(2*H) - math.Exp(-2*K)) / den
		ans := m12 - m1*m1
		if ans < 0 && ans > -1e-12 {
			ans = 0
		}
		return refFmt4(ans)
	case "lee_yang_zero_angle":
		K := float64(gi("b")*gi("j")) / 10.0
		return refFmt4(math.Acos(-math.Exp(-2.0 * K)))
	case "lee_yang_imag_part":
		K := float64(gi("b")*gi("j")) / 10.0
		return refFmt4(math.Sqrt(1.0 - math.Exp(-4.0*K)))
	case "lee_yang_real_part":
		K := float64(gi("b")*gi("j")) / 10.0
		return refFmt4(-math.Exp(-2.0 * K))
	case "block_spin_remaining_blocks":
		return itoa(gi("N") / refPow(gi("b"), gi("d")))
	case "block_spin_decimation_recursion":
		return refFmt4(math.Pow(math.Tanh(float64(gi("q"))/10.0), float64(gi("b"))))
	case "block_spin_rescaled_correlation_length":
		return refFmt4(float64(gi("xi0")) / math.Pow(float64(gi("b")), float64(gi("n"))))
	case "rg_scaling_exponent":
		lambda := float64(gi("p")) / float64(gi("q"))
		return refFmt4(math.Log(math.Abs(lambda)) / math.Log(float64(gi("b"))))
	case "rg_eta_from_yh":
		return refFmt4(float64(gi("d")) + 2.0 - 2.0*float64(gi("a"))/float64(gi("b")))
	case "rg_alpha_from_hyperscaling":
		return refFmt4(2.0 - float64(gi("d"))*float64(gi("b"))/float64(gi("a")))

	// Subdomain 5: Lorentzian geometry and gauge theory
	case "lorentz_causal_interval":
		dt, dx, dy, dz := gi("dt"), gi("dx"), gi("dy"), gi("dz")
		return itoa(-dt*dt + dx*dx + dy*dy + dz*dz)
	case "lorentz_proper_time":
		dt, dx := gi("dt"), gi("dx")
		return refFmt4(math.Sqrt(float64(dt*dt - dx*dx)))
	case "lorentz_null_slope":
		return refFmt4(math.Sqrt(float64(gi("g")) / float64(gi("f"))))
	case "geodesic_piecewise_proper_time":
		dt1, dx1, dt2, dx2 := gi("dt1"), gi("dx1"), gi("dt2"), gi("dx2")
		return refFmt4(math.Sqrt(float64(dt1*dt1-dx1*dx1)) + math.Sqrt(float64(dt2*dt2-dx2*dx2)))
	case "geodesic_killing_energy":
		M, r, uT := gi("M"), gi("r"), gi("uT")
		return refFmt4(float64(r-2*M) / float64(r) * float64(uT))
	case "geodesic_radial_tidal_acceleration":
		return refFmt4(2.0 * float64(gi("M")*gi("xi")) / math.Pow(float64(gi("r")), 3))
	case "einstein_stress_trace":
		return itoa(-gi("rho") + 3*gi("p"))
	case "einstein_ricci_t00_source":
		return refFmt4(4.0 * math.Pi * float64(gi("rho")+3*gi("p")))
	case "einstein_vacuum_scalar_curvature":
		n, L := gi("n"), gi("Lambda")
		return refFmt4(2.0 * float64(n*L) / float64(n-2))
	case "schwarzschild_kretschmann_dimless":
		return refFmt4(48.0 * math.Pow(float64(gi("M"))/float64(gi("r")), 6))
	case "schwarzschild_circular_angular_momentum":
		M, r := gi("M"), gi("r")
		return refFmt4(float64(M*r*r) / float64(r-3*M))
	case "schwarzschild_redshift_factor":
		M, r := gi("M"), gi("r")
		return refFmt4(1.0 / math.Sqrt(1.0-float64(2*M)/float64(r)))
	case "kerr_outer_horizon":
		M, a := gf("M"), gf("a")
		return refFmt4(M + math.Sqrt(M*M-a*a))
	case "kerr_horizon_angular_velocity":
		M, a := gf("M"), gf("a")
		rp := M + math.Sqrt(M*M-a*a)
		return refFmt4(a / (2.0 * M * rp))
	case "kerr_extractable_energy_fraction":
		M, a := gf("M"), gf("a")
		rp := M + math.Sqrt(M*M-a*a)
		return refFmt4(1.0 - math.Sqrt(rp/(2.0*M)))
	case "raychaudhuri_timelike_derivative":
		theta, sigma2, omega2, R00 := gi("theta"), gi("sigma2"), gi("omega2"), gi("R00")
		return refFmt4(-float64(theta*theta)/3.0 - float64(sigma2) + float64(omega2) - float64(R00))
	case "energy_condition_nec":
		return itoa(gi("rho") + gi("p"))
	case "raychaudhuri_caustic_bound":
		return refFmt4(float64(gi("d")-1) / float64(gi("theta0")))
	case "gauge_bundle_connection_components":
		return itoa(gi("d") * (gi("N")*gi("N") - 1))
	case "gauge_bundle_u1_shift":
		return itoa(gi("Ax") + gi("dlx"))
	case "gauge_bundle_su2_commutator":
		return itoa(2 * gi("a") * gi("b"))
	case "yang_mills_component_count":
		d, N := gi("d"), gi("N")
		return itoa((d * (d - 1) / 2) * (N*N - 1))
	case "yang_mills_action_density":
		a, b, c := gi("a"), gi("b"), gi("c")
		return itoa(2 * (a*a + b*b + c*c))
	case "yang_mills_energy_density":
		E, B, g := gi("E"), gi("B"), gi("g")
		return refFmt4(float64(E*E+B*B) / (2.0 * float64(g*g)))
	case "instanton_bogomolny_action":
		k := refAbs(gi("k"))
		gNum, gDen := gi("gNum"), gi("gDen")
		return refFmt4(8.0 * math.Pi * math.Pi * float64(k) * math.Pow(float64(gDen)/float64(gNum), 2))
	case "instanton_selfdual_defect":
		return itoa(gi("e1")*gi("e1") + gi("e2")*gi("e2") + gi("e3")*gi("e3") - gi("b1")*gi("b1") - gi("b2")*gi("b2") - gi("b3")*gi("b3"))
	case "instanton_framed_moduli_dimension":
		return itoa(4 * gi("N") * gi("k"))
	case "topological_cs_shift":
		return itoa(gi("k") * gi("m"))
	case "topological_dirac_charge":
		return refFmt4(2.0 * math.Pi * float64(gi("n")) / float64(gi("m")))
	case "topological_bps_monopole_mass":
		return refFmt4(4.0 * math.Pi * float64(gi("v")*gi("m")) / float64(gi("g")))
	}
	t.Fatalf("unknown kind %q", facts["kind"])
	return ""
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "sign_convention": true,
	"coordinates": true, "model_validity": true, "limiting_case": true,
}

func allConceptsForTest() []mpGen {
	all := make([]mpGen, 0, 50)
	all = append(all, symplecticConcepts()...)
	all = append(all, quantumSpectralConcepts()...)
	all = append(all, symmetriesConcepts()...)
	all = append(all, statisticalMechanicsConcepts()...)
	all = append(all, lorentzianGaugeConcepts()...)
	return all
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 mathematical physics concepts, got %d", len(waveIDs))
	}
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
					t.Fatalf("%s kp%d: blank question, answer or explanation", id, kp)
				}
				if p.GradingType != "numeric" {
					t.Fatalf("%s kp%d: grading type %q, want numeric", id, kp, p.GradingType)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				seenKinds[p.Facts["kind"]] = true

				want := recomputeIndependent(t, p.Facts)
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != independently recomputed %q (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				if _, err := strconv.ParseFloat(p.Answer, 64); err != nil {
					t.Fatalf("%s kp%d: non-numeric answer %q", id, kp, p.Answer)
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
		t.Fatalf("expected 150 distinct concept-specific kinds, got %d", len(seenKinds))
	}
}

func TestPhysicsInvariants(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 12; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, m := range requiredMeta {
					if strings.TrimSpace(p.Facts[m]) == "" {
						t.Fatalf("%s kp%d: missing physics metadata %q", id, kp, m)
					}
				}
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite answer %q", id, kp, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer); !res.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, ""); res.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty answer", id, kp)
				}
				wrong := fmt.Sprintf("%.4f", av+13.75)
				if res := router.Grade(grader.GradingNumeric, p.Answer, wrong); res.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong %q for %q", id, kp, wrong, p.Answer)
				}

				switch p.Facts["kind"] {
				case "hilbert_purity":
					if av < 0.5-1e-9 || av > 1+1e-9 {
						t.Fatalf("%s: purity %v outside [0.5,1]", id, av)
					}
				case "hilbert_born_prob", "lattice_gibbs_boltzmann_prob", "dlr_conditional_probability", "wigner_ray_probability":
					if av < 0 || av > 1 {
						t.Fatalf("%s (%s): probability %v outside [0,1]", id, p.Facts["kind"], av)
					}
				case "hilbert_variance":
					if av < 0 || av > 0.25+1e-9 {
						t.Fatalf("%s: qubit variance %v outside [0,0.25]", id, av)
					}
				case "griffiths_ferro_single_spin":
					if av < 0 || av > 1 {
						t.Fatalf("%s: ferromagnetic spin expectation %v outside [0,1]", id, av)
					}
				case "griffiths_covariance_margin", "lattice_gibbs_kl_excess", "griffiths_fkg_lattice_ratio":
					if av < -1e-9 {
						t.Fatalf("%s (%s): expected nonnegative quantity, got %v", id, p.Facts["kind"], av)
					}
				case "kerr_outer_horizon", "kerr_horizon_angular_velocity", "kerr_extractable_energy_fraction":
					if av <= 0 || (p.Facts["kind"] == "kerr_extractable_energy_fraction" && av >= 1) {
						t.Fatalf("%s (%s): Kerr invariant %v out of range", id, p.Facts["kind"], av)
					}
				case "yang_mills_energy_density", "topological_bps_monopole_mass", "instanton_bogomolny_action", "schwarzschild_circular_angular_momentum":
					if av <= 0 {
						t.Fatalf("%s (%s): expected positive quantity, got %v", id, p.Facts["kind"], av)
					}
				case "energy_condition_nec":
					rho, press := refFloatFact(t, p.Facts, "rho"), refFloatFact(t, p.Facts, "p")
					if math.Abs(av-(rho+press)) > 1e-9 {
						t.Fatalf("%s: NEC quantity %v != rho+p %v", id, av, rho+press)
					}
				case "su2_rotation_phase", "cpt_total_parity", "cpt_time_reversal_square":
					if av != 1 && av != -1 {
						t.Fatalf("%s: phase sign %v must be +1 or -1", id, av)
					}
				case "cpt_kramers_degeneracy":
					if av != 1 && av != 2 {
						t.Fatalf("%s: Kramers degeneracy %v must be 1 or 2", id, av)
					}
				}
			}
		}
	}
}

func TestQualityGateAndVarietyFloors(t *testing.T) {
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
	for _, c := range allConceptsForTest() {
		labels[c.id] = c.label
	}

	// 1. Quality gate: zero rejects and zero warnings across all 50 x 3 KPs.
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
					Domain:       "mathematical_physics",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d (%s): quality disposition=%s findings=%v (Q=%q A=%q Ex=%q)", id, kp, p.Facts["kind"], res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and per-KP diversity.
	for _, id := range waveIDs {
		first := make([]string, 3)
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, Seed: 4242, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d seeded: %v", id, kp, err)
			}
			first[kp-1] = p.Question
			batch, err := reg.BatchGenerateContext(id, 12, generator.GeneratorContext{Difficulty: 0.5, Seed: int64(5000 + kp), KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d batch: %v", id, kp, err)
			}
			seen := map[string]bool{}
			for _, bp := range batch {
				seen[bp.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct stems in 12 draws (want >= 5)", id, kp, len(seen))
			}
		}
		if first[0] == first[1] || first[1] == first[2] || first[0] == first[2] {
			t.Fatalf("%s: same seeded question across ordinals: %q | %q | %q", id, first[0], first[1], first[2])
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
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s run %d draw %d: %v", id, run, draw, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d < baseline floor %d", id, lowest, floor)
		}
	}
}

func TestLatexAndProseHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270101)

	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBraced := regexp.MustCompile(`[\^_]\{`)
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
				for _, pair := range []struct{ name, text string }{{"Question", p.Question}, {"Explanation", p.Explanation}} {
					if doubleBS.MatchString(pair.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, pair.name, pair.text)
					}
					if emoji.MatchString(pair.text) {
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
					for _, m := range escapedPair.FindAllStringSubmatch(canon, -1) {
						if !priceShaped.MatchString(m[1]) || numberTimesV.MatchString(m[1]) {
							t.Fatalf("%s kp%d %s: bad escaped math span %q in %q", id, kp, pair.name, m[0], canon)
						}
					}
					for _, r := range latexnorm.Scan(canon) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						shapes := []*regexp.Regexp{proseBraced, proseCommand, proseEmphasis}
						if pair.name == "Question" {
							shapes = append(shapes, proseScript)
						}
						for _, re := range shapes {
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
