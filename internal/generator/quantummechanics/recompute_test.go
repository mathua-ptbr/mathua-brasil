package quantummechanics

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var waveIDs = []string{
	"qm.wave.traveling_waves",
	"qm.wave.standing_waves",
	"qm.wave.superposition_beats",
	"qm.wave.doppler_effect",
	"qm.wave.phase_group_velocity",
	"qm.wave.geometric_optics",
	"qm.wave.double_slit",
	"qm.wave.thin_films",
	"qm.wave.fraunhofer_diffraction",
	"qm.wave.rayleigh_resolution",
	"qm.found.photoelectric",
	"qm.found.compton_scattering",
	"qm.found.de_broglie",
	"qm.found.wave_packets",
	"qm.found.heisenberg_uncertainty",
	"qm.found.born_rule",
	"qm.found.tdse",
	"qm.found.tise_stationary",
	"qm.found.probability_current",
	"qm.found.ehrenfest",
	"qm.oned.infinite_well",
	"qm.oned.finite_well",
	"qm.oned.step_potential",
	"qm.oned.tunneling",
	"qm.oned.delta_potential",
	"qm.oned.qho_analytic",
	"qm.oned.qho_ladder",
	"qm.oned.coherent_states",
	"qm.oned.scattering_matrix",
	"qm.oned.double_well",
	"qm.form.dirac_braket",
	"qm.form.hermitian_observables",
	"qm.form.commutators_uncertainty",
	"qm.form.time_evolution",
	"qm.form.orbital_angmom",
	"qm.form.spherical_harmonics",
	"qm.form.central_potentials",
	"qm.form.hydrogen_spectrum",
	"qm.form.hydrogen_wavefunctions",
	"qm.form.landau_levels",
	"qm.spin.spin_pauli",
	"qm.spin.stern_gerlach",
	"qm.spin.addition_angmom",
	"qm.spin.identical_particles",
	"qm.spin.perturbation_nondeg",
	"qm.spin.perturbation_deg",
	"qm.spin.variational_principle",
	"qm.spin.wkb_approximation",
	"qm.spin.fermi_golden_rule",
	"qm.spin.entanglement_bell",
}

const (
	refH              = 6.62607015e-34
	refHBAR           = 1.054571817e-34
	refC              = 3.0e8
	refEV             = 1.602176634e-19
	refQE             = 1.602176634e-19
	refMe             = 9.1093837015e-31
	refAmp            = 1.6605390666e-27
	refMuB            = 9.2740100783e-24
	refA0             = 5.29177210903e-11
	refElectronRestEV = 511000.0
	refRydbergEV      = 13.605693122994
)

func refFmt2(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		r = 0
	}
	return fmt.Sprintf("%.2f", r)
}

func refFactsFloat(t *testing.T, facts map[string]string, key string) float64 {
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

func refFactsInt(t *testing.T, facts map[string]string, key string) int {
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

func refIntPow(base, exp int) int {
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

func refWellEnergyEV(n, mRatio float64, lengthM float64) float64 {
	return math.Pow(math.Pi*refHBAR*n, 2) / (2.0 * mRatio * refMe * lengthM * lengthM) / refEV
}

func refQHOLengthPm(mRatio, omega1e14 float64) float64 {
	return math.Sqrt(refHBAR/(mRatio*refMe*omega1e14*1e14)) * 1e12
}

func refDeltaBindingMeV(alphaMeVnm, mRatio float64) float64 {
	alphaJm := alphaMeVnm * 1e-3 * refEV * 1e-9
	return (mRatio * refMe) * alphaJm * alphaJm / (2.0 * refHBAR * refHBAR) / refEV * 1000.0
}

func refDEG(deg float64) float64 { return deg * math.Pi / 180.0 }

// recomputeIndependent evaluates every one of the 150 physics families from
// Facts alone without calling any formula helper in the generator package.
func recomputeIndependent(t *testing.T, facts map[string]string) (string, bool) {
	t.Helper()
	f := func(k string) float64 { return refFactsFloat(t, facts, k) }
	i := func(k string) int { return refFactsInt(t, facts, k) }
	flt := func(v float64) (string, bool) { return refFmt2(v), false }
	exact := func(v int) (string, bool) { return strconv.Itoa(v), true }

	switch facts["kind"] {
	// Waves and optics
	case "wave_travel_phase":
		return flt(f("omega_rads") / f("k_radm"))
	case "wave_travel_string":
		return flt(math.Sqrt(f("T_N") / (f("mu_gm") * 1e-3)))
	case "wave_travel_power":
		mu := f("mu_gm") * 1e-3
		v := math.Sqrt(f("T_N") / mu)
		return flt(0.5 * mu * v * f("omega_rads") * f("omega_rads") * math.Pow(f("A_cm")/100.0, 2))
	case "standing_antinode_speed":
		return flt(2.0 * (f("A_cm") / 100.0) * f("omega_rads"))
	case "standing_string_freq":
		v := math.Sqrt(f("T_N") / (f("mu_gm") * 1e-3))
		return flt(f("n") * v / (2.0 * f("L_cm") / 100.0))
	case "standing_pipe_freq":
		return flt((2.0*f("m") - 1.0) * f("v_ms") / (4.0 * f("L_cm") / 100.0))
	case "beats_phasor":
		a1, a2, phi := f("A1_cm"), f("A2_cm"), f("dphi_deg")
		return flt(math.Sqrt(a1*a1 + a2*a2 + 2*a1*a2*math.Cos(refDEG(phi))))
	case "beats_beat_freq":
		diff := i("f1_Hz") - i("f2_Hz")
		if diff < 0 {
			diff = -diff
		}
		return exact(diff)
	case "beats_phase":
		raw := 360.0 * f("dr_mm") / f("lambda_mm")
		phase := math.Mod(raw, 360.0)
		if phase < 0 {
			phase += 360.0
		}
		return flt(phase)
	case "doppler_acoustic":
		return flt(f("f_s_Hz") * f("v_ms") / (f("v_ms") - f("v_s_ms")))
	case "doppler_rel":
		b := f("beta")
		return flt(f("f_s_MHz") * math.Sqrt((1.0-b)/(1.0+b)))
	case "doppler_transverse":
		b := f("beta")
		return flt(f("f_s_THz") * math.Sqrt(1.0-b*b))
	case "pg_disp_omega":
		return exact(i("A") * refIntPow(i("k_radm"), i("p")))
	case "pg_group_velocity":
		wc := f("omega_c_1e9") * 1e9
		k := f("k_radm")
		omega := math.Sqrt(wc*wc + refC*refC*k*k)
		return flt(refC * refC * k / omega / 1e8)
	case "pg_group_index":
		return flt(f("n0") + 3.0*f("B_um2")/(f("lambda_um")*f("lambda_um")))
	case "go_snell_critical":
		return flt(math.Asin(f("n2")/f("n1")) * 180.0 / math.Pi)
	case "go_lens_image":
		return flt(f("f_cm") * f("so_cm") / (f("so_cm") - f("f_cm")))
	case "go_power":
		return flt(100.0/f("f1_cm") + 100.0/f("f2_cm"))
	case "ds_fringe":
		return flt(f("lambda_nm") * f("L_cm") / f("d_mm") * 1e-5)
	case "ds_intensity":
		beta := math.Pi * f("d_mm") * 1e6 * math.Sin(refDEG(f("theta_deg"))) / f("lambda_nm")
		return flt(4.0 * f("I0_mWm2") * math.Pow(math.Cos(beta), 2))
	case "ds_coherence":
		lam := f("lambda_nm")
		return flt(lam * lam / (f("dlambda_nm") * 1000.0))
	case "tf_phase_count":
		shifts := 0
		if f("n2") > f("n1") {
			shifts++
		}
		if f("n3") > f("n2") {
			shifts++
		}
		return exact(shifts % 2)
	case "tf_quarter_wave":
		return flt(f("lambda_nm") / (4.0 * f("n2")))
	case "tf_wedge":
		return flt(f("lambda_nm") / (2.0 * f("alpha_mrad")))
	case "fd_single_min":
		return flt(f("m") * f("lambda_nm") * f("L_cm") / f("a_um") * 0.01)
	case "fd_single_intensity":
		beta := math.Pi * f("a_um") * 1000.0 * math.Sin(refDEG(f("theta_deg"))) / f("lambda_nm")
		ratio := math.Pow(math.Sin(beta)/beta, 2)
		return flt(ratio * 100.0)
	case "fd_grating_res":
		return flt(f("lambda_nm") * 1000.0 / (f("m") * f("N")))
	case "ray_airy":
		return flt(1.22 * f("lambda_nm") / f("D_mm"))
	case "ray_linear":
		return flt(1.22 * f("lambda_nm") * f("L_km") / f("D_cm") * 0.01)
	case "ray_abbe":
		na := f("n") * math.Sin(refDEG(f("alpha_deg")))
		return flt(0.61 * f("lambda_nm") / na)

	// Foundations
	case "pe_photon_energy":
		return flt(refH * refC / (f("lambda_nm") * 1e-9 * refEV))
	case "pe_threshold_wl":
		return flt(refH * refC / (f("phi_eV") * refEV) * 1e9)
	case "pe_stopping":
		energy := refH * refC / (f("lambda_nm") * 1e-9 * refEV)
		return flt(energy - f("phi_eV"))
	case "compton_momentum":
		return flt(f("E_keV") * 1e3 * refEV / refC * 1e24)
	case "compton_shift":
		lambdaC := refH / (refMe * refC) * 1e12
		return flt(lambdaC * (1.0 - math.Cos(refDEG(f("theta_deg")))))
	case "compton_scatter_E":
		e := f("E_keV")
		th := refDEG(f("theta_deg"))
		return flt(e / (1.0 + (e/(refElectronRestEV/1000.0))*(1.0-math.Cos(th))))
	case "db_wavelength":
		return flt(refH / (f("m_ratio") * refMe * f("v_1e5") * 1e5) * 1e12)
	case "db_voltage":
		return flt(refH / math.Sqrt(2.0*refMe*refEV*f("V_V")) * 1e12)
	case "db_bragg":
		return flt(2.0 * f("d_pm") * math.Sin(refDEG(f("theta_deg"))) / f("n"))
	case "wp_momentum_spread":
		return flt(refHBAR / (2.0 * f("sigma_x_nm") * 1e-9) * 1e26)
	case "wp_width_evolve":
		return flt(f("sigma0_nm") * math.Sqrt(1.0+math.Pow(f("t_fs")/f("tau_fs"), 2)))
	case "wp_spread_time":
		return flt(2.0 * (f("m_ratio") * refMe) * math.Pow(f("sigma0_nm")*1e-9, 2) / refHBAR * 1e15)
	case "heis_velocity":
		return flt(refHBAR / (2.0 * f("m_ratio") * refMe * f("sigma_x_nm") * 1e-9) / 1000.0)
	case "heis_confinement":
		return flt(refHBAR * refHBAR / (8.0 * f("m_ratio") * refMe * math.Pow(f("sigma_pm")*1e-12, 2)) / refEV)
	case "heis_linewidth":
		return flt(1000.0 / (4.0 * math.Pi * f("tau_fs")))
	case "born_norm_density":
		return flt(1000.0 / f("a_pm"))
	case "born_exponential_prob":
		return flt(1.0 - math.Exp(-2.0*f("b_nm")/f("a_nm")))
	case "born_expected_energy":
		c1, c2 := f("c1"), f("c2")
		return flt((f("E1_eV")*c1*c1 + f("E2_eV")*c2*c2) / (c1*c1 + c2*c2))
	case "tdse_plane_omega":
		return flt(refHBAR * math.Pow(f("k_1e9")*1e9, 2) / (2.0 * f("m_ratio") * refMe) * 1e-12)
	case "tdse_relative_phase":
		return flt(f("deltaE_eV") * refEV * f("t_fs") * 1e-15 / refHBAR)
	case "tdse_imag_decay":
		return flt(math.Exp(-(f("Gamma_ueV") * 1e-6 * refEV * f("t_fs") * 1e-15 / refHBAR)))
	case "tise_eigenvalue":
		return flt(math.Pow(refHBAR*f("k_1e9")*1e9, 2) / (2.0 * f("m_ratio") * refMe) / refEV)
	case "tise_wavenumber":
		return flt(math.Sqrt(2.0*f("m_ratio")*refMe*(f("E_eV")-f("V_eV"))*refEV) / refHBAR * 1e-10)
	case "tise_match_r":
		return flt((f("k1_1e9") - f("k2_1e9")) / (f("k1_1e9") + f("k2_1e9")))
	case "cur_accum":
		return flt(f("J_in_1e6") - f("J_out_1e6"))
	case "cur_plane":
		v := refHBAR * f("k_1e9") * 1e9 / (f("m_ratio") * refMe)
		return flt(v * f("dens_1e6") * 1e6 * 1e-10)
	case "cur_net":
		v := refHBAR * f("k_1e9") * 1e9 / (f("m_ratio") * refMe)
		return flt(v * (f("A2_1e6") - f("B2_1e6")) * 1e6 * 1e-10)
	case "eh_var_uniform":
		return flt(math.Pow(f("b_cm")-f("a_cm"), 2) / 12.0)
	case "eh_force_poly":
		return flt(-(f("A_N") + 2.0*f("B_Nm")*(f("x_cm")/100.0)))
	case "eh_virial":
		k := f("k")
		return flt(k * f("E_eV") / (k + 2.0))

	// One-dimensional systems
	case "iw_energy":
		return flt(refWellEnergyEV(f("n"), f("m_ratio"), f("L_pm")*1e-12))
	case "iw_first_node":
		return flt(f("L_nm") / f("n"))
	case "iw_interval_prob":
		n, k := f("n"), f("k")
		return flt(1.0/k - math.Sin(2.0*math.Pi*n/k)/(2.0*math.Pi*n))
	case "fw_penetration":
		kappa := math.Sqrt(2.0*f("m_ratio")*refMe*(f("V0_eV")-f("E_eV"))*refEV) / refHBAR
		return flt(1.0 / kappa * 1e12)
	case "fw_z0":
		return flt(f("a_pm") * 1e-12 * math.Sqrt(2.0*f("m_ratio")*refMe*f("V0_eV")*refEV) / refHBAR)
	case "fw_count":
		z0 := f("a_pm") * 1e-12 * math.Sqrt(2.0*f("m_ratio")*refMe*f("V0_eV")*refEV) / refHBAR
		return exact(int(math.Ceil(2.0 * z0 / math.Pi)))
	case "step_R":
		ratio := math.Sqrt((f("E_eV") - f("V0_eV")) / f("E_eV"))
		return flt(math.Pow((1.0-ratio)/(1.0+ratio), 2) * 100.0)
	case "step_t_amp":
		ratio := math.Sqrt((f("E_eV") - f("V0_eV")) / f("E_eV"))
		return flt(2.0 / (1.0 + ratio))
	case "step_phase":
		return flt(-2.0 * math.Atan(math.Sqrt((f("V0_eV")-f("E_eV"))/f("E_eV"))) * 180.0 / math.Pi)
	case "tun_exact_T":
		kappa := math.Sqrt(2.0*f("m_ratio")*refMe*(f("V0_eV")-f("E_eV"))*refEV) / refHBAR
		sh := math.Sinh(kappa * f("a_pm") * 1e-12)
		e, v := f("E_eV"), f("V0_eV")
		trans := 1.0 / (1.0 + v*v/(4.0*e*(v-e))*sh*sh)
		return flt(trans * 100.0)
	case "tun_thick_ratio":
		kappa := math.Sqrt(2.0*f("m_ratio")*refMe*(f("V0_eV")-f("E_eV"))*refEV) / refHBAR
		return flt(math.Exp(-2.0 * kappa * f("a_pm") * 1e-12))
	case "tun_resonant":
		return flt(f("V0_eV") + refWellEnergyEV(f("n"), f("m_ratio"), f("a_pm")*1e-12))
	case "delta_jump":
		coeff := 2.0 * (f("m_ratio") * refMe) * (f("alpha_eVnm") * refEV * 1e-9) / (refHBAR * refHBAR) * 1e-10
		return flt(coeff)
	case "delta_binding":
		return flt(refDeltaBindingMeV(f("alpha_meVnm"), f("m_ratio")))
	case "delta_T":
		eb := refDeltaBindingMeV(f("alpha_meVnm"), f("m_ratio"))
		return flt(f("E_meV") / (f("E_meV") + eb))
	case "qho_x0":
		return flt(refQHOLengthPm(f("m_ratio"), f("omega_1e14")))
	case "qho_H3_node":
		return flt(refQHOLengthPm(f("m_ratio"), f("omega_1e14")) * math.Sqrt(1.5))
	case "qho_turning":
		return flt(refQHOLengthPm(f("m_ratio"), f("omega_1e14")) * math.Sqrt(2.0*f("n")+1.0))
	case "qho_norm_ladder":
		n, c1, c2 := i("n"), i("c1"), i("c2")
		return exact(c1*c1*n + c2*c2*(n+1))
	case "qho_apply_ak":
		return exact(refFalling(i("n"), i("k")))
	case "qho_x4_expect":
		n := f("n")
		return flt(0.75 * (2.0*n*n + 2.0*n + 1.0))
	case "coh_mean_n":
		return exact(i("alpha_re")*i("alpha_re") + i("alpha_im")*i("alpha_im"))
	case "coh_x_ratio":
		th := refDEG(f("theta_deg"))
		return flt(math.Sqrt2 * (f("alpha_re")*math.Cos(th) + f("alpha_im")*math.Sin(th)))
	case "coh_overlap":
		dRe, dIm := f("d10_re"), f("d10_im")
		return flt(math.Exp(-(dRe*dRe + dIm*dIm) / 100.0))
	case "sm_unitarity":
		return flt(100.0 - f("R_pct"))
	case "sm_det":
		return exact(i("a")*i("d") - i("b")*i("c"))
	case "sm_reflect_R":
		return flt(100.0 * f("M21") * f("M21") / (f("M22") * f("M22")))
	case "dw_antisym":
		return flt(f("E0_meV") + f("Delta_meV")/2.0)
	case "dw_osc_prob":
		arg := f("Delta_ueV") * 1e-6 * f("t_ps") * 1e-12 / (2.0 * (refHBAR / refEV))
		return flt(math.Pow(math.Cos(arg), 2))
	case "dw_transfer_max":
		coupling, bias := f("coupling_meV"), f("bias_meV")
		return flt(coupling * coupling / (bias*bias + coupling*coupling))

	// Formalism and three dimensions
	case "bra_norm2":
		return exact(i("a")*i("a") + i("b")*i("b"))
	case "bra_inner":
		return exact(i("a")*i("c") + i("b")*i("d"))
	case "bra_proj":
		a, b := f("a"), f("b")
		return flt(a * a / (a*a + b*b))
	case "herm_eigen":
		a, b, d := f("a_eV"), f("b_eV"), f("d_eV")
		return flt(0.5*(a+d) - math.Sqrt(math.Pow(0.5*(a-d), 2)+b*b))
	case "herm_expect":
		c1, c2 := f("c1"), f("c2")
		return flt((f("a_eV")*c1*c1 + f("d_eV")*c2*c2) / (c1*c1 + c2*c2))
	case "herm_variance":
		c1, c2 := f("c1"), f("c2")
		return flt(math.Pow(f("a1_eV")-f("a2_eV"), 2) * c1 * c1 * c2 * c2 / math.Pow(c1*c1+c2*c2, 2))
	case "comm_x2p":
		return flt(2.0 * refHBAR * f("x0_nm") * 1e-9 * 1e43)
	case "comm_velocity":
		return flt(f("p_1e24") * 1e-24 / (f("m_ratio") * refMe) / 1e5)
	case "comm_robertson":
		return flt(math.Abs(f("m")) / 2.0)
	case "te_revival":
		return flt(2.0 * math.Pi * (refHBAR / refEV) / (f("deltaE_meV") * 1e-3) * 1e12)
	case "te_heisenberg_disp":
		return flt((f("p_1e24") * 1e-24 / (f("m_ratio") * refMe)) * f("t_fs") * 1e-15 * 1e9)
	case "te_larmor":
		phase := refQE * (f("B_mT") * 1e-3) / refMe * (f("t_ns") * 1e-9)
		return flt(math.Cos(phase))
	case "oa_lz_expect":
		return flt((f("m1") + f("m2")) / 2.0)
	case "oa_ladder_coeff":
		l, m := f("l"), f("m")
		return flt(math.Sqrt(l*(l+1) - m*(m+1)))
	case "oa_cone_angle":
		l, m := f("l"), f("m")
		return flt(math.Acos(m/math.Sqrt(l*(l+1))) * 180.0 / math.Pi)
	case "sh_l2_expect":
		c1, c2 := f("c1"), f("c2")
		l1, l2 := f("l1"), f("l2")
		return flt((c1*c1*l1*(l1+1) + c2*c2*l2*(l2+1)) / (c1*c1 + c2*c2))
	case "sh_polar_nodes":
		l, m := i("l"), i("m")
		if m < 0 {
			m = -m
		}
		return exact(l - m)
	case "sh_prob_l1":
		c1, c2 := f("c1"), f("c2")
		return flt(c1 * c1 / (c1*c1 + c2*c2))
	case "cp_sphere_well":
		return flt(refWellEnergyEV(f("n"), f("m_ratio"), f("a_pm")*1e-12))
	case "cp_centrifugal":
		l, r := f("l"), f("r_pm")*1e-12
		return flt(refHBAR * refHBAR * l * (l + 1.0) / (2.0 * f("m_ratio") * refMe * r * r) / refEV)
	case "cp_mean_radius":
		n, l, z := f("n"), f("l"), f("Z")
		return flt(refA0 * 1e12 / (2.0 * z) * (3.0*n*n - l*(l+1.0)))
	case "hspec_energy":
		z, n := f("Z"), f("n")
		return flt(-refRydbergEV * z * z / (n * n))
	case "hspec_transition":
		z, nf, ni := f("Z"), f("nf"), f("ni")
		deltaE := refRydbergEV * z * z * (1.0/(nf*nf) - 1.0/(ni*ni))
		return flt(refH * refC / (deltaE * refEV) * 1e9)
	case "hspec_degeneracy":
		n := i("n")
		return exact(2 * n * n)
	case "hwf_nuclear_density":
		z, n := f("Z"), f("n")
		a0Nm := refA0 * 1e9
		return flt(z * z * z / (math.Pi * math.Pow(n*a0Nm, 3) * 1000.0))
	case "hwf_radial_nodes":
		return exact(i("n") - i("l") - 1)
	case "hwf_mean_radius":
		n, l, z := f("n"), f("l"), f("Z")
		return flt(refA0 * 1e12 / (2.0 * z) * (3.0*n*n - l*(l+1.0)))
	case "landau_guiding":
		return flt(refHBAR * f("k_y_1e8") * 1e8 / (refQE * f("B_mT") * 1e-3) * 1e9)
	case "landau_orbit_radius":
		lB := math.Sqrt(refHBAR/(refQE*f("B_T"))) * 1e9
		return flt(lB * math.Sqrt(2.0*f("n")+1.0))
	case "landau_filling":
		return flt(4.135667696 * f("n_e_1e11") / f("B_T"))

	// Spin, approximation and entanglement
	case "sp_det":
		a, bx, by, bz := i("a"), i("bx"), i("by"), i("bz")
		return exact(a*a - (bx*bx + by*by + bz*bz))
	case "sp_prob_theta":
		return flt(100.0 * math.Pow(math.Cos(refDEG(f("theta_deg"))/2.0), 2))
	case "sp_rotation":
		return flt(math.Cos(refDEG(f("alpha_deg"))))
	case "sg_deflection":
		zM := refMuB * f("grad_Tm") * math.Pow(f("L_cm")*1e-2, 2) / (2.0 * (f("M_amu") * refAmp) * f("v_ms") * f("v_ms"))
		return flt(zM * 1e6)
	case "sg_tilt":
		return flt(100.0 * math.Pow(math.Cos(refDEG(f("alpha_deg")-f("beta_deg"))/2.0), 2))
	case "sg_cascade":
		theta, phi := f("theta_deg"), f("phi_deg")
		return flt(50.0 * math.Pow(math.Cos(refDEG(theta)/2.0), 2) * math.Pow(math.Cos(refDEG(phi-theta)/2.0), 2))
	case "add_multiplets":
		j1, j2 := i("j1_2"), i("j2_2")
		if j2 < j1 {
			j1 = j2
		}
		return exact(j1 + 1)
	case "add_dot":
		j1, j2, j := f("j1"), f("j2"), f("j")
		return flt(0.5 * (j*(j+1.0) - j1*(j1+1.0) - j2*(j2+1.0)))
	case "add_singlet_prob":
		return flt(50.0 * math.Pow(math.Sin(refDEG(f("beta_deg")-f("alpha_deg"))/2.0), 2))
	case "id_exchange_phase":
		if i("A_N")%2 == 0 {
			return exact(1)
		}
		return exact(-1)
	case "id_fermion_well":
		n := f("N")
		e1 := refWellEnergyEV(1.0, f("m_ratio"), f("L_pm")*1e-12)
		return flt(n * (n + 1.0) * (2.0*n + 1.0) / 6.0 * e1)
	case "id_boson_count":
		return exact(refChoose(i("N")+i("g")-1, i("N")))
	case "pn_quartic_shift":
		n := f("n")
		return flt(f("eps") * 0.75 * (2.0*n*n + 2.0*n + 1.0))
	case "pn_second_order":
		v := f("V_meV")
		return flt(-v * v / f("deltaE_meV"))
	case "pn_mixing_prob":
		r := f("V_meV") / f("deltaE_meV")
		return flt(100.0 * r * r)
	case "pd_secular_split":
		a, b, d := f("a_meV"), f("b_meV"), f("d_meV")
		return flt(math.Sqrt((a-d)*(a-d) + 4.0*b*b))
	case "pd_fine_structure":
		z, n, j2 := f("Z"), f("n"), f("j2")
		j := j2 / 2.0
		eN := -refRydbergEV * z * z / (n * n)
		return flt(eN * eN / (2.0 * refElectronRestEV) * (3.0 - 4.0*n/(j+0.5)) * 1e6)
	case "pd_zeeman":
		b, l, j2, m2 := f("B_mT"), f("l"), f("j2"), f("m2")
		j := j2 / 2.0
		gJ := 1.0 + (j*(j+1.0)+0.75-l*(l+1.0))/(2.0*j*(j+1.0))
		shift := math.Abs(gJ*refMuB*(b*1e-3)*(m2/2.0)) / refEV * 1e6
		return flt(shift)
	case "var_gaussian":
		u := f("u")
		return flt(0.25 * (u + 1.0/u))
	case "var_optimize":
		return flt(math.Pow(3.0*f("B_meV")/f("A_meV"), 0.25))
	case "var_rayleigh":
		h11, h22, h12 := f("H11_eV"), f("H22_eV"), f("H12_eV")
		return flt(0.5*(h11+h22) - math.Sqrt(math.Pow(0.5*(h11-h22), 2)+h12*h12))
	case "wkb_amplitude_ratio":
		return flt(math.Sqrt((f("E_eV") - f("V2_eV")) / (f("E_eV") - f("V1_eV"))))
	case "wkb_qho_energy":
		return flt((f("n") + 0.5) * refHBAR * f("omega_1e14") * 1e14 / refEV)
	case "wkb_gamow_exponent":
		dEJ := f("deltaE_eV") * refEV
		fN := f("F_eVnm") * refEV * 1e9
		gamma := (2.0 / 3.0) * math.Sqrt(2.0*f("m_ratio")*refMe*dEJ) * dEJ / (refHBAR * fN)
		return flt(2.0 * gamma)
	case "fg_resonant_P":
		amp := (f("V_ueV") * 1e-6) * (f("t_fs") * 1e-15) / (refHBAR / refEV)
		return flt(100.0 * amp * amp)
	case "fg_rate":
		hbarEV := refHBAR / refEV
		return flt((2.0 * math.Pi / hbarEV) * math.Pow(f("V_ueV")*1e-6, 2) * f("rho_per_eV") * 1e-6)
	case "fg_branching":
		return flt(100.0 * f("W1_1e6") / (f("W1_1e6") + f("W2_1e6")))
	case "ent_concurrence":
		a, b, c, d := f("a"), f("b"), f("c"), f("d")
		return flt(2.0 * math.Abs(a*d-b*c) / (a*a + b*b + c*c + d*d))
	case "ent_singlet_corr":
		return flt(-math.Cos(refDEG(f("theta_deg"))))
	case "ent_chsh":
		corr := func(x, y float64) float64 { return -math.Cos(refDEG(x - y)) }
		a, ap, b, bp := f("a_deg"), f("ap_deg"), f("b_deg"), f("bp_deg")
		return flt(corr(a, b) - corr(a, bp) + corr(ap, b) + corr(ap, bp))
	}
	t.Fatalf("unhandled kind %q", facts["kind"])
	return "", false
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "sign_convention": true,
	"coordinates": true, "model_validity": true, "limiting_case": true,
}

func TestQuantumAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 quantum mechanics concepts, got %d", len(waveIDs))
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
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				seenKinds[p.Facts["kind"]] = true

				wantStr, isExact := recomputeIndependent(t, p.Facts)
				if isExact {
					if p.Answer != wantStr {
						t.Fatalf("%s kp%d (%s): exact answer %q != recomputed %q (facts %v)", id, kp, p.Facts["kind"], p.Answer, wantStr, p.Facts)
					}
				} else {
					av, err := strconv.ParseFloat(p.Answer, 64)
					if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
						t.Fatalf("%s kp%d (%s): non-finite numeric answer %q", id, kp, p.Facts["kind"], p.Answer)
					}
					wantVal, err := strconv.ParseFloat(wantStr, 64)
					if err != nil {
						t.Fatalf("%s kp%d (%s): bad recomputed %q: %v", id, kp, p.Facts["kind"], wantStr, err)
					}
					if math.Abs(av-wantVal) > 0.0050001 {
						t.Fatalf("%s kp%d (%s): answer %q outside 2-decimal rounding bound of recomputed %q (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, wantStr, p.Facts, p.Question)
					}
				}
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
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
