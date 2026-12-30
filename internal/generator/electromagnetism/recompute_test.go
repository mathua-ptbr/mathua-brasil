package electromagnetism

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
	"em.estat.coulomb_law",
	"em.estat.electric_field",
	"em.estat.gauss_law",
	"em.estat.electric_potential",
	"em.estat.poisson_laplace",
	"em.estat.energy_electrostatic",
	"em.estat.conductors_shielding",
	"em.estat.uniqueness_boundary",
	"em.estat.method_of_images",
	"em.estat.multipole_expansion",
	"em.diel.capacitance",
	"em.diel.polarization_bound",
	"em.diel.displacement_field",
	"em.diel.boundary_conditions",
	"em.diel.current_continuity",
	"em.diel.ohms_law_resistance",
	"em.diel.kirchhoff_laws",
	"em.diel.rc_transients",
	"em.diel.rlc_oscillations",
	"em.diel.ac_impedance",
	"em.mag.lorentz_force",
	"em.mag.force_on_currents",
	"em.mag.biot_savart",
	"em.mag.ampere_law",
	"em.mag.vector_potential",
	"em.mag.magnetic_dipoles",
	"em.mag.magnetization_bound",
	"em.mag.auxiliary_field_h",
	"em.mag.magnetic_boundary",
	"em.mag.ferromagnetism",
	"em.edyn.faraday_law",
	"em.edyn.lenz_motional",
	"em.edyn.self_inductance",
	"em.edyn.mutual_inductance",
	"em.edyn.displacement_current",
	"em.edyn.maxwell_differential",
	"em.edyn.maxwell_integral",
	"em.edyn.poynting_theorem",
	"em.edyn.em_momentum",
	"em.edyn.gauge_potentials",
	"em.wave.wave_equation",
	"em.wave.plane_polarization",
	"em.wave.fresnel_reflection",
	"em.wave.conductors_skin",
	"em.wave.waveguides",
	"em.wave.resonant_cavities",
	"em.wave.retarded_potentials",
	"em.wave.dipole_radiation",
	"em.wave.field_tensor",
	"em.wave.covariant_maxwell",
}

const (
	refKe   = 9.0e9
	refEps0 = 8.854e-12
	refMu0  = 4.0 * math.Pi * 1e-7
	refC    = 3.0e8
	refZ0   = 377.0
)

func refFloat(t *testing.T, facts map[string]string, key string) float64 {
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

func refInt(t *testing.T, facts map[string]string, key string) int {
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

func refFmt2(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		r = 0
	}
	return fmt.Sprintf("%.2f", r)
}

func refRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func recomputeIndependent(t *testing.T, facts map[string]string) (float64, bool) {
	t.Helper()
	f := func(k string) float64 { return refFloat(t, facts, k) }
	i := func(k string) int { return refInt(t, facts, k) }
	flt := func(v float64) (float64, bool) { return v, false }
	exactInt := func(v int) (float64, bool) { return float64(v), true }

	switch facts["kind"] {
	// Electrostatics
	case "estat_coulomb_pair":
		r := f("r_cm") / 100.0
		return flt(refKe * (f("q1_uC") * 1e-6) * (f("q2_uC") * 1e-6) / (r * r))
	case "estat_coulomb_collinear":
		d1, d2 := f("d1_m"), f("d2_m")
		return flt(9.0 * f("q0_uC") * (f("q1_uC")/(d1*d1) - f("q2_uC")/(d2*d2)))
	case "estat_coulomb_2d":
		d1, d2 := f("d1_m"), f("d2_m")
		fx := 9.0 * f("q0_uC") * f("q1_uC") / (d1 * d1)
		fy := 9.0 * f("q0_uC") * f("q2_uC") / (d2 * d2)
		return flt(math.Sqrt(fx*fx + fy*fy))
	case "estat_efield_point":
		r := f("r_cm") / 100.0
		return flt(refKe * (f("q_nC") * 1e-9) / (r * r))
	case "estat_efield_accel":
		return flt((f("q_uC") * 1e-6) * f("E_Vm") / (f("m_mg") * 1e-6))
	case "estat_efield_ring":
		r, z := f("R_cm")/100.0, f("z_cm")/100.0
		return flt(refKe * (f("Q_uC") * 1e-6) * z / math.Pow(z*z+r*r, 1.5) / 1000.0)
	case "estat_gauss_tilted_flux":
		return flt(f("E_NC") * f("A_m2") * math.Cos(refRad(f("theta_deg"))))
	case "estat_gauss_enclosed_flux":
		return flt((f("q1_nC") + f("q2_nC")) * 1e-9 / refEps0)
	case "estat_gauss_sphere_inside":
		return flt((f("rho_uCm3") * 1e-6) * (f("r_cm") / 100.0) / (3.0 * refEps0) / 1000.0)
	case "estat_pot_superposition":
		return flt(refKe * ((f("q1_nC")*1e-9)/(f("r1_cm")/100.0) + (f("q2_nC")*1e-9)/(f("r2_cm")/100.0)))
	case "estat_pot_work":
		return exactInt(i("q_uC") * (i("VB_V") - i("VA_V")))
	case "estat_pot_gradient":
		return exactInt(-(2*i("a")*i("x0") + i("b")*i("y0")))
	case "estat_poisson_rho":
		return exactInt(-2 * (i("a") + i("b") + i("c")))
	case "estat_laplace_plates":
		return flt(f("V1_V") + (f("V2_V")-f("V1_V"))*f("x_cm")/f("d_cm"))
	case "estat_laplace_harmonic":
		return exactInt(-(i("a") + i("b")))
	case "estat_energy_assembly":
		q1, q2, q3 := f("q1_uC")*1e-6, f("q2_uC")*1e-6, f("q3_uC")*1e-6
		a := f("a_cm") / 100.0
		return flt(refKe * (q1*q2 + q1*q3 + q2*q3) / a * 1000.0)
	case "estat_energy_density":
		ex, ey := f("Ex_kVm")*1e3, f("Ey_kVm")*1e3
		return flt(0.5 * refEps0 * (ex*ex + ey*ey) * 1e3)
	case "estat_energy_shell":
		q := f("Q_uC") * 1e-6
		r := f("R_cm") / 100.0
		return flt(refKe * q * q / (2.0 * r) * 1000.0)
	case "estat_cond_surface_field":
		sigma := (f("Q_nC") * 1e-9) / (f("A_cm2") * 1e-4)
		return flt(sigma / refEps0 / 1000.0)
	case "estat_cond_cavity":
		return exactInt(i("Qshell_uC") + i("qa_uC") + i("qb_uC"))
	case "estat_cond_sharing":
		return flt((f("Q1_uC") + f("Q2_uC")) * f("R1_cm") / (f("R1_cm") + f("R2_cm")))
	case "estat_uniq_mean_value":
		x0, y0 := i("x0"), i("y0")
		return exactInt(i("a")*(x0*x0-y0*y0) + i("b")*x0 + i("c")*y0 + i("V0"))
	case "estat_uniq_concentric":
		a, b, r := f("a_cm"), f("b_cm"), f("r_cm")
		va, vb := f("VA_V"), f("VB_V")
		return flt((b*vb-a*va)/(b-a) + a*b*(va-vb)/((b-a)*r))
	case "estat_uniq_neumann_flux":
		return flt(-((f("Q1_nC") + f("Q2_nC")) * 1e-9) / (refEps0 * f("A_m2")))
	case "estat_img_plane_force":
		q := f("q_uC") * 1e-6
		d := f("d_cm") / 100.0
		return flt(refKe * q * q / (4.0 * d * d))
	case "estat_img_surface_sigma":
		d, r := f("d_cm")/100.0, f("r_cm")/100.0
		return flt(f("q_uC") * d / (2.0 * math.Pi * math.Pow(r*r+d*d, 1.5)))
	case "estat_img_sphere":
		return flt(-f("q_uC") * f("R_cm") / f("a_cm"))
	case "estat_dipole_potential":
		p := (f("q_nC") * 1e-9) * (f("d_mm") * 1e-3)
		r := f("r_cm") / 100.0
		return flt(refKe * p * math.Cos(refRad(f("theta_deg"))) / (r * r))
	case "estat_dipole_field":
		p := f("p_nCm") * 1e-9
		r := f("r_cm") / 100.0
		return flt(2.0 * refKe * p / (r * r * r))
	case "estat_dipole_torque":
		return flt((f("p_nCm") * 1e-9) * (f("E_kVm") * 1e3) * math.Sin(refRad(f("theta_deg"))) * 1e6)

	// Dielectrics and Circuits
	case "diel_cap_parallel_plate":
		return flt(f("kappa") * refEps0 * (f("A_cm2") * 1e-4) / (f("d_mm") * 1e-3) * 1e12)
	case "diel_cap_network":
		c1, c2, c3 := f("C1_uF"), f("C2_uF"), f("C3_uF")
		return flt((c1*c2)/(c1+c2) + c3)
	case "diel_cap_energy":
		return flt(0.5 * (f("C_uF") * 1e-6) * f("V_V") * f("V_V") * 1000.0)
	case "diel_pol_sigma_b":
		return flt(f("P_uCm2") * math.Cos(refRad(f("theta_deg"))))
	case "diel_pol_rho_b":
		return exactInt(-(i("ax") + i("by") + i("cz")))
	case "diel_pol_total_dipole":
		return flt((f("P_uCm2") * 1e-6) * (f("A_cm2") * 1e-4) * (f("t_cm") * 1e-2) * 1e9)
	case "diel_disp_linear":
		return flt(f("kappa") * refEps0 * (f("E_kVm") * 1e3) * 1e9)
	case "diel_disp_susceptibility":
		return flt(f("chi_e") * refEps0 * (f("E_kVm") * 1e3) * 1e9)
	case "diel_disp_capacitor_v":
		return flt((f("sigmaf_nCm2") * 1e-9) / (f("kappa") * refEps0) * (f("d_mm") * 1e-3))
	case "diel_bc_normal":
		return flt(f("E1n_kVm") * f("k1") / f("k2"))
	case "diel_bc_total_field":
		e2n := f("E1n_kVm") * f("k1") / f("k2")
		e2t := f("E1t_kVm")
		return flt(math.Sqrt(e2n*e2n + e2t*e2t))
	case "diel_bc_refraction":
		return flt(math.Atan((f("k2")/f("k1"))*math.Tan(refRad(f("theta1_deg")))) * 180.0 / math.Pi)
	case "diel_curr_flux":
		return flt((f("J_kAm2") * 1e3) * (f("A_mm2") * 1e-6) * math.Cos(refRad(f("theta_deg"))) * 1e3)
	case "diel_curr_continuity":
		return exactInt(-(2*i("ax")*i("x0") + i("by") + i("cz")))
	case "diel_curr_charge_change":
		return exactInt((i("Iin_A") - i("Iout_A")) * i("dt_ms"))
	case "diel_ohm_wire_res":
		return flt((f("rho_uOhmM") * 1e-6) * f("L_m") / (f("A_mm2") * 1e-6))
	case "diel_ohm_micro":
		return exactInt(i("sigma_MSm") * i("E_mVm"))
	case "diel_ohm_joule":
		return flt(f("V_V") * f("V_V") / f("R_ohm") * f("t_s"))
	case "diel_kcl_junction":
		return exactInt(i("I1_mA") + i("I2_mA") - i("I3_mA"))
	case "diel_kvl_terminal":
		return flt(f("E_V") * f("R_ohm") / (f("R_ohm") + f("r_ohm")))
	case "diel_kvl_two_loop":
		r1, r2, r3 := f("R1_ohm"), f("R2_ohm"), f("R3_ohm")
		vTop := (f("E1_V")/r1 + f("E2_V")/r2) / (1.0/r1 + 1.0/r2 + 1.0/r3)
		return flt(vTop / r3)
	case "diel_rc_tau":
		return exactInt(i("R_kohm") * i("C_uF"))
	case "diel_rc_charging":
		return flt(f("E_V") * (1.0 - math.Exp(-f("t_ms")/f("tau_ms"))))
	case "diel_rc_halftime":
		return flt(f("R_kohm") * f("C_uF") * math.Ln2)
	case "diel_rlc_omega0":
		return flt(1.0 / math.Sqrt((f("L_mH")*1e-3)*(f("C_uF")*1e-6)))
	case "diel_rlc_rcrit":
		return flt(2.0 * math.Sqrt((f("L_mH")*1e-3)/(f("C_uF")*1e-6)))
	case "diel_rlc_omegad":
		l := f("L_mH") * 1e-3
		c := f("C_uF") * 1e-6
		w0 := 1.0 / math.Sqrt(l*c)
		g := f("R_ohm") / (2.0 * l)
		return flt(math.Sqrt(w0*w0 - g*g))
	case "diel_ac_reactance":
		w := f("omega_rads")
		return flt(w*(f("L_mH")*1e-3) - 1.0/(w*(f("C_uF")*1e-6)))
	case "diel_ac_irms":
		dx := f("XL_ohm") - f("XC_ohm")
		return flt(f("Vrms_V") / math.Sqrt(f("R_ohm")*f("R_ohm")+dx*dx))
	case "diel_ac_power":
		r, x, v := f("R_ohm"), f("X_ohm"), f("Vrms_V")
		return flt(v * v * r / (r*r + x*x))

	// Magnetostatics
	case "mag_lorentz_force":
		return flt((f("q_uC") * 1e-6) * (f("v_kms") * 1e3) * (f("B_mT") * 1e-3) * math.Sin(refRad(f("theta_deg"))) * 1e3)
	case "mag_lorentz_cyclotron":
		return flt((f("m_1e26kg") * 1e-26) * (f("v_1e5ms") * 1e5) / (1.6e-19 * (f("B_mT") * 1e-3)) * 100.0)
	case "mag_lorentz_selector":
		return flt((f("E_kVm") * 1e3) / (f("B_mT") * 1e-3) / 1000.0)
	case "mag_curr_wire_force":
		return flt(f("I_A") * (f("L_cm") / 100.0) * (f("B_mT") * 1e-3) * math.Sin(refRad(f("theta_deg"))) * 1e3)
	case "mag_curr_loop_torque":
		return flt(f("N") * f("I_A") * (f("A_cm2") * 1e-4) * (f("B_mT") * 1e-3) * math.Sin(refRad(f("theta_deg"))) * 1e3)
	case "mag_curr_parallel_wires":
		return flt(refMu0 * f("I1_A") * f("I2_A") / (2.0 * math.Pi * (f("d_cm") / 100.0)) * 1e6)
	case "mag_bs_straight_wire":
		return flt(refMu0 * f("I_A") / (2.0 * math.Pi * (f("r_cm") / 100.0)) * 1e6)
	case "mag_bs_circular_arc":
		return flt(refMu0 * f("I_A") * refRad(f("phi_deg")) / (4.0 * math.Pi * (f("R_cm") / 100.0)) * 1e6)
	case "mag_bs_loop_axis":
		r, z := f("R_cm")/100.0, f("z_cm")/100.0
		return flt(f("N") * refMu0 * f("I_A") * r * r / (2.0 * math.Pow(z*z+r*r, 1.5)) * 1e6)
	case "mag_amp_circulation":
		return flt(refMu0 * (f("I1_A") - f("I2_A")) * 1e6)
	case "mag_amp_inside_wire":
		r, R := f("r_mm")*1e-3, f("R_mm")*1e-3
		return flt(refMu0 * f("I_A") * r / (2.0 * math.Pi * R * R) * 1e3)
	case "mag_amp_solenoid":
		return flt(refMu0 * (f("N") / (f("L_cm") / 100.0)) * f("I_A") * 1e3)
	case "mag_vecpot_curl":
		return exactInt(2*i("ay")*i("x0") - 2*i("ax")*i("y0"))
	case "mag_vecpot_stokes_flux":
		return flt(2.0 * math.Pi * (f("r_cm") / 100.0) * f("Aphi_mTm"))
	case "mag_vecpot_uniform_gauge":
		return flt(0.5 * f("B_mT") * (f("r_cm") / 100.0))
	case "mag_dip_moment":
		r := f("R_cm") / 100.0
		return flt(f("N") * f("I_A") * math.Pi * r * r)
	case "mag_dip_far_field":
		r := f("r_cm") / 100.0
		return flt((refMu0 / (4.0 * math.Pi)) * (2.0 * f("m_Am2") / (r * r * r)) * 1e6)
	case "mag_dip_work":
		return flt(f("m_Am2") * f("B_mT") * (math.Cos(refRad(f("theta1_deg"))) - math.Cos(refRad(f("theta2_deg")))))
	case "mag_bound_kb":
		return flt(f("M_kAm") * math.Sin(refRad(f("theta_deg"))))
	case "mag_bound_jb":
		return flt(3.0 * f("k_kAm3") * (f("s_cm") / 100.0))
	case "mag_bound_cyl_moment":
		r, l := f("R_cm")/100.0, f("L_cm")/100.0
		return flt((f("M_kAm") * 1e3) * math.Pi * r * r * l)
	case "mag_h_toroid":
		return flt(f("N") * f("I_A") / (2.0 * math.Pi * (f("r_cm") / 100.0)))
	case "mag_h_linear_b":
		return flt(refMu0 * f("mu_r") * f("H_Am") * 1e3)
	case "mag_h_magnetization":
		return flt((f("mu_r") - 1.0) * f("H_Am") / 1000.0)
	case "mag_bc_normal_h":
		return flt(f("H1n_Am") * f("mur1") / f("mur2"))
	case "mag_bc_total_b":
		bn := f("B1n_mT")
		bt := f("B1t_mT") * f("mur2") / f("mur1")
		return flt(math.Sqrt(bn*bn + bt*bt))
	case "mag_bc_refraction":
		return flt(math.Atan((f("mur2")/f("mur1"))*math.Tan(refRad(f("theta1_deg")))) * 180.0 / math.Pi)
	case "mag_ferro_curie":
		return flt((f("C_K") / f("T_K")) * (f("H_kAm") * 1000.0))
	case "mag_ferro_core_flux":
		return flt(refMu0 * f("mu_r") * f("N") * f("I_A") * (f("A_cm2") * 1e-4) / (f("l_cm") / 100.0) * 1e3)
	case "mag_ferro_air_gap":
		lEff := (f("lc_cm")/100.0)/f("mu_r") + f("g_mm")*1e-3
		return flt(refMu0 * f("N") * f("I_A") / lEff * 1e3)

	// Electrodynamics
	case "edyn_faraday_flux":
		return flt(f("N") * (f("B_mT") * 1e-3) * (f("A_cm2") * 1e-4) * math.Cos(refRad(f("theta_deg"))) * 1e3)
	case "edyn_faraday_emf":
		return flt(f("N") * (f("A_cm2") * 1e-4) * f("dBdt_Ts"))
	case "edyn_faraday_solenoid_e":
		R, r := f("R_cm")/100.0, f("r_cm")/100.0
		return flt((R * R / (2.0 * r)) * f("dBdt_Ts") * 1e3)
	case "edyn_lenz_motional_emf":
		return flt((f("B_mT") * 1e-3) * (f("L_cm") / 100.0) * f("v_ms"))
	case "edyn_lenz_braking":
		b, l := f("B_mT")*1e-3, f("L_cm")/100.0
		return flt(b * b * l * l * f("v_ms") / f("R_ohm") * 1e3)
	case "edyn_lenz_generator":
		return flt(f("N") * (f("B_mT") * 1e-3) * (f("A_cm2") * 1e-4) * f("omega_rads"))
	case "edyn_self_solenoid_l":
		n := f("N")
		return flt(refMu0 * n * n * (f("A_cm2") * 1e-4) / (f("l_cm") / 100.0) * 1e3)
	case "edyn_self_energy":
		return flt(0.5 * f("L_mH") * f("I_A") * f("I_A"))
	case "edyn_self_field_energy":
		b := f("B_mT") * 1e-3
		return flt((b * b / (2.0 * refMu0)) * (f("V_L") * 1e-3))
	case "edyn_mut_coupling":
		return flt(f("k") * math.Sqrt(f("L1_mH")*f("L2_mH")))
	case "edyn_mut_transformer_v":
		return flt(f("V1_V") * f("N2") / f("N1"))
	case "edyn_mut_impedance":
		ratio := f("N1") / f("N2")
		return flt(ratio * ratio * f("RL_ohm"))
	case "edyn_disp_jd":
		return flt(f("kappa") * refEps0 * (f("dEdt_1e12") * 1e12))
	case "edyn_disp_cap_id":
		return flt((f("C_pF") * 1e-12) * (f("dVdt_kVs") * 1e3) * 1e6)
	case "edyn_disp_cap_b":
		r, R := f("r_cm")/100.0, f("R_cm")/100.0
		return flt(refMu0 * f("I_A") * r / (2.0 * math.Pi * R * R) * 1e6)
	case "edyn_maxwell_divb":
		return exactInt(-(i("by") + i("cz")))
	case "edyn_maxwell_faraday_curl":
		return exactInt(-(i("k1") - i("k2")) * i("t_s"))
	case "edyn_maxwell_ampere_curl":
		return flt((f("curlBz_mTm")*1e-3)/refMu0 - refEps0*(f("dEzdt_1e12")*1e12))
	case "edyn_maxint_gauss_d":
		return exactInt(i("qf1_nC") + i("qf2_nC"))
	case "edyn_maxint_faraday_media":
		return flt(refMu0 * f("mu_r") * (f("A_cm2") * 1e-4) * (f("dHdt_kAms") * 1e3))
	case "edyn_maxint_ampere_h":
		r := f("r_cm") / 100.0
		return flt(0.5 * r * (f("Jf_Am2") + f("kappa")*refEps0*(f("dEdt_1e12")*1e12)))
	case "edyn_poynting_flux":
		return flt(f("E_Vm") * (f("B_uT") * 1e-6) / refMu0)
	case "edyn_poynting_laser":
		e0 := f("E0_Vm")
		return flt((e0 * e0 / (2.0 * refZ0)) * (f("A_mm2") * 1e-6) * 1e3)
	case "edyn_poynting_resistor":
		a, l := f("a_mm")*1e-3, f("L_cm")/100.0
		return flt((f("V_V") * f("I_A")) / (2.0 * math.Pi * a * l) / 1000.0)
	case "edyn_mom_density":
		return flt(refEps0 * (f("E_kVm") * 1e3) * (f("B_mT") * 1e-3) * 1e9)
	case "edyn_mom_rad_pressure":
		return flt((1.0 + f("R")) * f("I_Wm2") * f("A_m2") / refC * 1e3)
	case "edyn_mom_stress_tensor":
		b := f("B_T")
		return flt((b * b / (2.0 * refMu0)) * (f("A_cm2") * 1e-4) / 1000.0)
	case "edyn_gauge_efield":
		return exactInt(-(i("a") + i("d")))
	case "edyn_gauge_transform":
		return exactInt((i("vCoeff") - i("lamCoeff")) * i("x0"))
	case "edyn_gauge_lorenz":
		return flt(-f("beta_uT") - (f("dVdt_1e12")*1e12)/(refC*refC)*1e6)

	// Waves and Relativity
	case "wave_eq_lambda":
		return flt(refC / (f("f_MHz") * 1e6) * 100.0)
	case "wave_eq_medium_lambda":
		return flt(f("lambda0_nm") / math.Sqrt(f("kappa")))
	case "wave_eq_eb_ratio":
		return flt(f("n") * f("E0_Vm") / refC * 1e9)
	case "wave_pol_phase_speed":
		return flt(f("omega_1e8") / f("k_radm"))
	case "wave_pol_malus":
		c1 := math.Cos(refRad(f("theta1_deg")))
		c2 := math.Cos(refRad(f("theta2_deg")))
		return flt(0.5 * f("I0_Wm2") * c1 * c1 * c2 * c2)
	case "wave_pol_elliptical_intensity":
		ex, ey := f("Ex_Vm"), f("Ey_Vm")
		return flt((ex*ex + ey*ey) / (2.0 * refZ0))
	case "wave_fresnel_critical":
		return flt(math.Asin(f("n2")/f("n1")) * 180.0 / math.Pi)
	case "wave_fresnel_normal_r":
		n1, n2 := f("n1"), f("n2")
		return flt(math.Pow((n1-n2)/(n1+n2), 2) * 100.0)
	case "wave_fresnel_brewster":
		return flt(math.Atan(f("n2")/f("n1")) * 180.0 / math.Pi)
	case "wave_skin_depth":
		return flt(1.0 / math.Sqrt(math.Pi*(f("f_kHz")*1e3)*refMu0*(f("sigma_MSm")*1e6)) * 1000.0)
	case "wave_skin_atten":
		return flt(100.0 * math.Exp(-2.0*f("z_mm")/f("delta_mm")))
	case "wave_skin_vp":
		return flt(2.0 * math.Pi * (f("f_kHz") * 1e3) * (f("delta_mm") * 1e-3))
	case "wave_wg_te10":
		return flt(refC / (2.0 * f("n") * (f("a_mm") * 1e-3)) / 1e9)
	case "wave_wg_temn":
		ma := f("m") / (f("a_mm") * 1e-3)
		nb := f("n") / (f("b_mm") * 1e-3)
		return flt(0.5 * refC * math.Sqrt(ma*ma+nb*nb) / 1e9)
	case "wave_wg_vg":
		ratio := f("fc_GHz") / f("f_GHz")
		return flt((refC / 1e8) * math.Sqrt(1.0-ratio*ratio))
	case "wave_cav_f111":
		a, b, d := f("a_mm")*1e-3, f("b_mm")*1e-3, f("d_mm")*1e-3
		return flt(0.5 * refC * math.Sqrt(1/(a*a)+1/(b*b)+1/(d*d)) / 1e9)
	case "wave_cav_ploss":
		return flt(2.0 * math.Pi * (f("f0_GHz") * 1e9) * (f("U_mJ") * 1e-3) / f("Q") / 1000.0)
	case "wave_cav_bandwidth":
		return flt((f("f0_MHz") * 1e6) / f("Q") / 1000.0)
	case "wave_ret_time":
		return flt(f("t_ns") - (f("r_m")/refC)*1e9)
	case "wave_ret_scalar_v":
		tr := f("t_ns") - (f("r_m")/refC)*1e9
		qNc := f("qRate_nCns") * tr
		return flt(refKe * (qNc * 1e-9) / f("r_m"))
	case "wave_ret_phase":
		return flt(2.0 * math.Pi * (f("f_MHz") * 1e6) * f("r_m") / refC)
	case "wave_dip_power":
		p0 := f("p0_pCm") * 1e-12
		w := f("omega_1e9") * 1e9
		return flt(refMu0 * p0 * p0 * w * w * w * w / (12.0 * math.Pi * refC) * 1e3)
	case "wave_dip_antenna":
		ratio := (f("d_cm") * 1e-2) / f("lambda_m")
		rRad := 80.0 * math.Pi * math.Pi * ratio * ratio
		return flt(0.5 * f("I0_A") * f("I0_A") * rRad)
	case "wave_dip_larmor":
		q := f("q_nC") * 1e-9
		a := f("a_1e15") * 1e15
		return flt(refMu0 * q * q * a * a / (6.0 * math.Pi * refC) * 1e3)
	case "wave_tensor_f02":
		ey := (f("V_kV") * 1e3) / (f("d_mm") * 1e-3)
		return flt(ey / refC * 1e3)
	case "wave_tensor_boost_e":
		beta := f("beta")
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		vBzKv := (beta * refC) * (f("Bz_uT") * 1e-6) / 1e3
		return flt(gamma * (f("Ey_kVm") - vBzKv))
	case "wave_tensor_longitudinal":
		beta := f("beta")
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		ex, ey := f("Ex_kVm"), gamma*f("Ey_kVm")
		return flt(math.Sqrt(ex*ex + ey*ey))
	case "wave_cov_inv1":
		b := f("B_T")
		ec := (f("E_MVm") * 1e6) / refC
		return flt(b*b - ec*ec)
	case "wave_cov_inv2":
		return flt(f("Ex_kVm")*f("Bx_T") + f("Ey_kVm")*f("By_T"))
	case "wave_cov_four_current":
		beta := f("beta")
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		return flt(gamma * (f("rho_uCm3") - ((beta*refC)/(refC*refC))*(f("Jx_kAm2")*1e3)*1e6))
	}
	t.Fatalf("unhandled kind %q", facts["kind"])
	return 0, false
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "sign_convention": true,
	"coordinates": true, "model_validity": true, "limiting_case": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 electromagnetism concepts, got %d", len(waveIDs))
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

				wantVal, isExactInt := recomputeIndependent(t, p.Facts)
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				if isExactInt {
					wantStr := strconv.Itoa(int(math.Round(wantVal)))
					if p.Answer != wantStr {
						t.Fatalf("%s kp%d (%s): exact int answer %q != recomputed %q (facts %v)", id, kp, p.Facts["kind"], p.Answer, wantStr, p.Facts)
					}
				} else if math.Abs(av-wantVal) > 0.0050001 {
					t.Fatalf("%s kp%d (%s): answer %q outside 2-decimal rounding bound of recomputed %.6f (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, wantVal, p.Facts, p.Question)
				}
				// Verify every numeric input fact appears literally in p.Question.
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d: numeric input %s=%q missing from question %q", id, kp, k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct concept-specific generator kinds, got %d", len(seenKinds))
	}
}

func TestPhysicsInvariants(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()

	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}
	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBraced := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCmd := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmph := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	oxfordRE := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 15; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, m := range requiredMeta {
					if strings.TrimSpace(p.Facts[m]) == "" {
						t.Fatalf("%s kp%d: missing physics metadata %q", id, kp, m)
					}
				}
				// Grader round-trip & tolerance check
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own answer %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty string", id, kp)
				}
				if av, err := strconv.ParseFloat(p.Answer, 64); err == nil {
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
				}

				// Physical validity domain constraints
				checkPos := func(keys ...string) {
					for _, k := range keys {
						if raw, ok := p.Facts[k]; ok {
							v, _ := strconv.ParseFloat(raw, 64)
							if v <= 0 {
								t.Fatalf("%s kp%d: physical parameter %s=%v must be > 0", id, kp, k, v)
							}
						}
					}
				}
				checkPos("R_ohm", "R1_ohm", "R2_ohm", "R3_ohm", "r_ohm", "RL_ohm", "R_kohm",
					"C_uF", "C1_uF", "C2_uF", "C3_uF", "C_pF", "L_mH", "L1_mH", "L2_mH",
					"r_cm", "R_cm", "d_cm", "a_cm", "b_cm", "d_mm", "a_mm", "b_mm", "d_m", "r_m",
					"f_MHz", "f_kHz", "f_GHz", "f0_GHz", "f0_MHz", "Q", "T_K", "delta_mm", "kappa", "n", "n1", "n2")

				switch p.Facts["kind"] {
				case "edyn_mut_coupling":
					k := refFloat(t, p.Facts, "k")
					if k <= 0 || k > 1 {
						t.Fatalf("%s: coupling k=%v outside (0, 1]", id, k)
					}
				case "edyn_mom_rad_pressure":
					r := refFloat(t, p.Facts, "R")
					if r < 0 || r > 1 {
						t.Fatalf("%s: reflectance R=%v outside [0, 1]", id, r)
					}
				case "wave_fresnel_normal_r":
					rp := refFloat(t, p.Facts, "answer")
					if rp < 0 || rp > 100 {
						t.Fatalf("%s: reflectance percent %v outside [0, 100]", id, rp)
					}
				case "wave_fresnel_critical":
					if refFloat(t, p.Facts, "n1") <= refFloat(t, p.Facts, "n2") {
						t.Fatalf("%s: critical angle requires n1 > n2", id)
					}
				case "wave_wg_vg":
					if refFloat(t, p.Facts, "f_GHz") <= refFloat(t, p.Facts, "fc_GHz") {
						t.Fatalf("%s: propagating waveguide mode requires f > fc", id)
					}
				case "wave_tensor_boost_e", "wave_tensor_longitudinal", "wave_cov_four_current":
					beta := refFloat(t, p.Facts, "beta")
					if math.Abs(beta) >= 1 {
						t.Fatalf("%s: relativistic beta=%v must satisfy |beta| < 1", id, beta)
					}
				case "diel_rlc_omegad":
					l := refFloat(t, p.Facts, "L_mH") * 1e-3
					c := refFloat(t, p.Facts, "C_uF") * 1e-6
					r := refFloat(t, p.Facts, "R_ohm")
					if r >= 2.0*math.Sqrt(l/c) {
						t.Fatalf("%s: underdamped RLC requires R < R_c", id)
					}
				case "wave_ret_scalar_v":
					tr := refFloat(t, p.Facts, "t_ns") - (refFloat(t, p.Facts, "r_m")/refC)*1e9
					if tr <= 0 {
						t.Fatalf("%s: causal arrival requires retarded time t_r > 0, got %v", id, tr)
					}
				}

				// LaTeX hygiene, Oxford comma and no-emoji check on Question & Explanation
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
					if hit := overescaped.FindString(canon); hit != "" {
						t.Fatalf("%s kp%d %s: overescaped number %q in %q", id, kp, pair.name, hit, canon)
					}
					for _, m := range escapedPair.FindAllStringSubmatch(canon, -1) {
						if !priceShaped.MatchString(m[1]) || numTimesV.MatchString(m[1]) {
							t.Fatalf("%s kp%d %s: bad escaped math span %q in %q", id, kp, pair.name, m[0], canon)
						}
					}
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
								t.Fatalf("%s kp%d %s: raw prose LaTeX %q in %q", id, kp, pair.name, hit, r.Content)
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
	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})

	// 1. Quality gate: zero rejects, zero warnings across all 50 x 3 KPs (5 draws each)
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
					ConceptTitle: id,
					Domain:       "electromagnetism",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality disposition=%s findings=%v (Q=%q A=%q)", id, kp, res.Disposition, res.Findings, p.Question, p.Answer)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness (KP1 != KP2 != KP3 under same seed, >= 5 distinct in 12 draws per KP)
	for _, id := range waveIDs {
		first := make([]string, 3)
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, Seed: 4242, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d seeded: %v", id, kp, err)
			}
			first[kp-1] = p.Question

			batch, err := reg.BatchGenerateContext(id, 12, generator.GeneratorContext{
				Difficulty: 0.5,
				Seed:       int64(5000 + kp),
				KPOrdinal:  kp,
			})
			if err != nil {
				t.Fatalf("%s kp%d batch: %v", id, kp, err)
			}
			seen := map[string]bool{}
			for _, bp := range batch {
				seen[bp.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 12 draws", id, kp, len(seen))
			}
		}
		if first[0] == first[1] || first[1] == first[2] || first[0] == first[2] {
			t.Fatalf("%s: same seeded question across ordinals: %q | %q | %q", id, first[0], first[1], first[2])
		}
	}

	// 3. Variety floors from ../all/variety_baseline.json across 5 runs of 60 draws
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety_baseline.json: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety_baseline.json: %v", err)
	}
	reg.SetQualityGate(false)
	for _, id := range waveIDs {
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
		if minSeen < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d < baseline floor %d", id, minSeen, floor)
		}
	}
}
