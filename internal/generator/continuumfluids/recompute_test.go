package continuumfluids

import (
	"encoding/json"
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
	"fluids.kin.continuum_hypothesis",
	"fluids.kin.lagrangian_eulerian",
	"fluids.kin.material_derivative",
	"fluids.kin.streamlines_pathlines",
	"fluids.kin.deformation_gradient",
	"fluids.kin.strain_tensors",
	"fluids.kin.rate_of_strain",
	"fluids.kin.vorticity",
	"fluids.kin.circulation",
	"fluids.kin.stream_function",
	"fluids.cons.reynolds_transport",
	"fluids.cons.mass_continuity",
	"fluids.cons.cauchy_stress",
	"fluids.cons.cauchy_momentum",
	"fluids.cons.angular_symmetry",
	"fluids.cons.principal_stresses",
	"fluids.cons.hydrostatics",
	"fluids.cons.energy_balance",
	"fluids.cons.constitutive_objectivity",
	"fluids.cons.surface_tension",
	"fluids.elas.hookes_law",
	"fluids.elas.lame_moduli",
	"fluids.elas.navier_cauchy",
	"fluids.elas.compatibility",
	"fluids.elas.airy_stress",
	"fluids.elas.euler_bernoulli_beam",
	"fluids.elas.saint_venant_torsion",
	"fluids.elas.strain_energy",
	"fluids.elas.elastic_waves",
	"fluids.elas.buckling_euler",
	"fluids.iv.euler_equations",
	"fluids.iv.bernoulli",
	"fluids.iv.kelvin_circulation",
	"fluids.iv.potential_flow",
	"fluids.iv.complex_potential",
	"fluids.iv.kutta_joukowski",
	"fluids.iv.navier_stokes",
	"fluids.iv.couette_poiseuille",
	"fluids.iv.vorticity_transport",
	"fluids.iv.stokes_creeping",
	"fluids.bt.buckingham_pi",
	"fluids.bt.reynolds_mach_froude",
	"fluids.bt.prandtl_boundary_layer",
	"fluids.bt.blasius_solution",
	"fluids.bt.separation_drag",
	"fluids.bt.hydrodynamic_stability",
	"fluids.bt.compressible_isentropic",
	"fluids.bt.normal_shocks",
	"fluids.bt.reynolds_averaging",
	"fluids.bt.kolmogorov_cascade",
}

const (
	refKB = 1.380649e-23
	refG  = 9.81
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

func refRad(deg float64) float64 { return deg * math.Pi / 180.0 }

// recomputeIndependent recomputes each of the 150 families from Facts alone.
func recomputeIndependent(t *testing.T, facts map[string]string) float64 {
	t.Helper()
	f := func(k string) float64 { return refFloat(t, facts, k) }
	switch facts["kind"] {

	// fluids.kinematics
	case "kin_continuum_mean_free_path":
		d := f("d_nm") * 1e-9
		p := f("p_kPa") * 1e3
		return refKB * f("T_K") / (math.Sqrt2 * math.Pi * d * d * p) * 1e9
	case "kin_continuum_knudsen":
		return (f("lambda_nm") * 1e-9) / (f("L_um") * 1e-6)
	case "kin_continuum_breakdown_pressure":
		d := f("d_nm") * 1e-9
		return refKB * f("T_K") / (math.Sqrt2 * math.Pi * d * d * f("Kn_crit") * f("L_mm") * 1e-3)
	case "kin_lagrangian_linear_path":
		x0, u0, c, t := f("x0_m"), f("U0_ms"), f("c_s"), f("t_s")
		return (x0+u0/c)*math.Exp(c*t) - u0/c
	case "kin_eulerian_field_value":
		return f("a_inv_s")*f("x_m") + f("b_ms")
	case "kin_lagrangian_eulerian_map":
		c, t, x := f("c_inv_s"), f("t_s"), f("x_m")
		return c * x / (1 + c*t)
	case "kin_material_scalar":
		return f("B") + f("U_ms")*f("A")
	case "kin_convective_acceleration":
		a, x, b := f("a_inv_s"), f("x_m"), f("b_ms")
		return a * (a*x + b)
	case "kin_material_stagnation_accel":
		a := f("a_inv_s")
		return a * a * math.Hypot(f("x_m"), f("y_m"))
	case "kin_streamline_quadratic":
		U, y0, x, a, b := f("U_ms"), f("y0_m"), f("x_m"), f("a_inv_s"), f("b_ms")
		return y0 + a*x*x/(2*U) + b*x/U
	case "kin_pathline_unsteady":
		U, V, w, t := f("U_ms"), f("V_ms"), f("omega_inv_s"), f("t_s")
		x := U * t
		y := V / w * math.Sin(w*t)
		return math.Hypot(x, y)
	case "kin_streakline_distance":
		return math.Hypot(f("U_ms"), f("V_ms")) * (f("t_s") - f("tau_s"))
	case "kin_deformation_line_stretch":
		a, b, d, th := f("a"), f("b"), f("d"), refRad(f("theta_deg"))
		return math.Hypot(a*math.Cos(th)+b*math.Sin(th), d*math.Sin(th))
	case "kin_deformation_jacobian":
		return f("a")*f("d") - f("b")*f("c")
	case "kin_deformation_cauchy_green":
		return f("a")*f("b") + f("c")*f("d")
	case "kin_strain_infinitesimal_shear":
		return (f("b") + f("c")) / 2
	case "kin_strain_green_lagrange":
		F := 1 + f("s") + 2*f("a_inv_m")*f("X_m")
		return (F*F - 1) / 2
	case "kin_strain_principal_max":
		a, b, c := f("a"), f("b"), f("c")
		return (a+b)/2 + math.Hypot((a-b)/2, c)
	case "kin_rate_strain_component":
		return (f("b") + f("c")) / 2
	case "kin_spin_tensor_component":
		return (f("b") - f("c")) / 2
	case "kin_rate_strain_norm":
		a, b, c := f("a"), f("b"), f("c")
		return math.Sqrt(a*a + b*b + c*c)
	case "kin_vorticity_planar_linear":
		return f("c") - f("b")
	case "kin_vorticity_polar_power":
		a, b, r := f("a"), f("b"), f("r_m")
		n, m := f("n"), f("m")
		return a*(n+1)*math.Pow(r, n-1) + b*(m+1)*math.Pow(r, m-1)
	case "kin_vorticity_3d_field":
		a, b, c := f("a"), f("b"), f("c")
		return math.Sqrt(a*a + b*b + c*c)
	case "kin_circulation_polar_circle":
		a, b, r := f("a_inv_s"), f("b_m2_s"), f("r_m")
		return 2 * math.Pi * (a*r*r + b)
	case "kin_circulation_stokes_disk":
		a, b, R := f("a_inv_s"), f("b_inv_sm2"), f("R_m")
		return math.Pi*a*R*R + 0.5*math.Pi*b*math.Pow(R, 4)
	case "kin_circulation_rectangle_shear":
		return (f("b_inv_s") - f("a_inv_s")) * f("W_m") * f("H_m")
	case "kin_stream_function_velocity":
		return f("a")*f("x_m") + 2*f("b")*f("y_m")
	case "kin_stream_function_flow_rate":
		a, b, y1, y2 := f("a"), f("b_inv_s"), f("y1_m"), f("y2_m")
		return math.Abs(a*(y2-y1) + b*(y2*y2-y1*y1))
	case "kin_stream_function_polar_source":
		th := refRad(f("theta_deg"))
		return f("U_ms")*math.Cos(th) + f("m_m2_s")/(2*math.Pi*f("r_m"))

	// fluids.conservation
	case "cons_rtt_scalar_enthalpy":
		return f("rho_kgm3") * (f("Q_Ls") / 1000) * (f("h_in_kJkg") - f("h_out_kJkg"))
	case "cons_rtt_mass_imbalance":
		return f("rho_kgm3") * (f("Q_in_Ls") - f("Q_out_Ls")) / 1000
	case "cons_rtt_inclined_flux":
		return f("U_ms") * f("A_m2") * math.Cos(refRad(f("theta_deg")))
	case "cons_continuity_pipe_area":
		return f("v1_ms") * math.Pow(f("d1_mm")/f("d2_mm"), 2)
	case "cons_continuity_divergence":
		return f("a_inv_s") + f("b_inv_s") + f("c_inv_s")
	case "cons_continuity_tank_density":
		return (f("m_in_kgs") - f("m_out_kgs")) / f("V_m3")
	case "cons_cauchy_traction_magnitude":
		th := refRad(f("theta_deg"))
		tx := f("sxx_MPa")*math.Cos(th) + f("sxy_MPa")*math.Sin(th)
		ty := f("sxy_MPa")*math.Cos(th) + f("syy_MPa")*math.Sin(th)
		return math.Hypot(tx, ty)
	case "cons_cauchy_normal_traction":
		th := refRad(f("theta_deg"))
		return f("sxx_MPa")*math.Cos(th)*math.Cos(th) + 2*f("sxy_MPa")*math.Sin(th)*math.Cos(th) + f("syy_MPa")*math.Sin(th)*math.Sin(th)
	case "cons_cauchy_hydrostatic_pressure":
		return -(f("sxx_kPa") + f("syy_kPa") + f("szz_kPa")) / 3
	case "cons_cauchy_momentum_accel":
		return f("body_ms2") - f("dpdx_Pam")/f("rho_kgm3")
	case "cons_cauchy_momentum_jet_force":
		return f("rho_kgm3") * (f("Q_Ls") / 1000) * (f("v2_ms") - f("v1_ms"))
	case "cons_cauchy_momentum_pipe_accel":
		return f("dp_kPa") * 1000 / (f("rho_kgm3") * f("L_m"))
	case "cons_angular_disk_torque":
		R := f("R_cm") / 100
		H := f("h_mm") / 1000
		return 0.5 * math.Pi * f("rho_kgm3") * H * math.Pow(R, 4) * f("alpha_rads2")
	case "cons_angular_symmetric_shear":
		return (f("sxy_MPa") + f("syx_MPa")) / 2
	case "cons_angular_cylinder_momentum":
		R, H := f("R_cm")/100, f("H_cm")/100
		return 0.5 * math.Pi * f("rho_kgm3") * H * math.Pow(R, 4) * f("omega_rads")
	case "cons_principal_stress_max":
		a, b, c := f("sxx_MPa"), f("sxy_MPa"), f("syy_MPa")
		return (a+c)/2 + math.Hypot((a-c)/2, b)
	case "cons_principal_stress_invariant":
		return f("sxx_MPa")*f("syy_MPa") - f("sxy_MPa")*f("sxy_MPa")
	case "cons_principal_max_shear":
		a, b, c := f("sxx_MPa"), f("sxy_MPa"), f("syy_MPa")
		return math.Hypot((a-c)/2, b)
	case "cons_hydrostatic_pressure_depth":
		return f("p0_kPa") + f("rho_kgm3")*refG*f("h_m")/1000
	case "cons_hydrostatic_buoyancy":
		vol := f("l_cm") * f("w_cm") * f("h_cm") * 1e-6 * (f("sub_pct") / 100)
		return f("rho_kgm3") * refG * vol
	case "cons_hydrostatic_floating_depth":
		return f("h_cm") * f("rho_b") / f("rho_f")
	case "cons_energy_shear_dissipation":
		return f("mu_mPas") * 1e-3 * f("gamma_invs") * f("gamma_invs")
	case "cons_energy_pump_power":
		return f("rho_kgm3") * refG * (f("Q_Ls") / 1000) * f("H_m") / (f("eta_pct") / 100)
	case "cons_energy_poiseuille_dissipation":
		R := f("R_mm") * 1e-3
		return math.Pi * math.Pow(R, 4) * f("G_Pam") * f("G_Pam") / (8 * f("mu_mPas") * 1e-3) * 1000
	case "cons_objectivity_newtonian_shear":
		return f("mu_mPas") * 1e-3 * (f("du_dy_invs") + f("dv_dx_invs"))
	case "cons_objectivity_strain_norm":
		a, b, c := f("a_inv_s"), f("b_inv_s"), f("c_inv_s")
		return math.Sqrt(a*a + c*c + 2*b*b)
	case "cons_objectivity_normal_stress":
		return 2 * f("mu_mPas") * 1e-3 * f("lambda_s") * f("gamma_invs") * f("gamma_invs")
	case "cons_surface_tension_droplet":
		return 2 * f("gamma_mNm") / f("R_mm")
	case "cons_surface_tension_capillary":
		th := refRad(f("theta_deg"))
		return 2 * (f("gamma_mNm") * 1e-3) * math.Cos(th) / (f("rho_kgm3") * refG * f("r_mm") * 1e-3) * 1000
	case "cons_surface_tension_soap_bubble":
		return 4 * f("gamma_mNm") / f("R_mm")

	// fluids.elasticity
	case "elas_hooke_uniaxial_stress":
		return f("E_GPa") * f("dL_um") / f("L_mm")
	case "elas_hooke_shear_stress":
		G := f("E_GPa") * 1000 / (2 * (1 + f("nu")))
		return G * f("shear_strain")
	case "elas_hooke_bulk_compression":
		return f("V0_L") * f("p_MPa") / f("K_GPa")
	case "elas_lame_lambda":
		nu := f("nu")
		return f("E_GPa") * nu / ((1 + nu) * (1 - 2*nu))
	case "elas_lame_young_from_lame":
		l, m := f("lambda_GPa"), f("mu_GPa")
		return m * (3*l + 2*m) / (l + m)
	case "elas_lame_bulk_modulus":
		return f("E_GPa") / (3 * (1 - 2*f("nu")))
	case "elas_navier_cauchy_quadratic_force":
		return 2 * (f("lambda_GPa") + 2*f("mu_GPa")) * math.Hypot(f("a_inv_m"), f("b_inv_m"))
	case "elas_navier_cauchy_cubic_force":
		return -((f("lambda_GPa")+f("mu_GPa"))*f("a_inv_m") + 2*f("mu_GPa")*f("b_inv_m"))
	case "elas_navier_cauchy_uniaxial_stress":
		return (f("lambda_GPa") + 2*f("mu_GPa")) * 1000 * f("epsilon")
	case "elas_compat_2d_residual":
		return 2*f("a_inv_m2") + 2*f("b_inv_m2") - 2*f("c_inv_m2")
	case "elas_compat_axisymmetric_hoop":
		r := f("r_m")
		return f("a") + f("b_m2")/(r*r)
	case "elas_compat_displacement_shear":
		return 2 * f("x_m") * f("y_m") * (f("a_inv_m2") + f("b_inv_m2"))
	case "elas_airy_shear_stress":
		return -2 * (f("a_Nm3")*f("x_m") + f("b_Nm3")*f("y_m"))
	case "elas_airy_biharmonic_residual":
		return 24*f("a") + 8*f("b") + 24*f("c")
	case "elas_airy_plane_strain_modulus":
		nu := f("nu")
		return f("E_GPa") / (1 - nu*nu)
	case "elas_beam_cantilever_point":
		return (100.0 / 3.0) * f("P_N") * math.Pow(f("L_m"), 3) / (f("E_GPa") * f("I_cm4"))
	case "elas_beam_simply_supported_stress":
		L := f("L_m")
		M := f("w_Nm") * L * L / 8
		b := f("b_mm") * 1e-3
		h := f("h_mm") * 1e-3
		return 6 * M / (b * h * h) / 1e6
	case "elas_beam_cantilever_uniform":
		return 12.5 * f("w_Nm") * math.Pow(f("L_m"), 4) / (f("E_GPa") * f("I_cm4"))
	case "elas_torsion_max_shear":
		R := f("R_mm") * 1e-3
		return 2 * f("T_Nm") / (math.Pi * R * R * R) / 1e6
	case "elas_torsion_twist_angle":
		R := f("R_mm") * 1e-3
		J := math.Pi * math.Pow(R, 4) / 2
		return f("T_Nm") * f("L_m") / (f("G_GPa") * 1e9 * J) * 180 / math.Pi
	case "elas_torsion_rigidity":
		R := f("R_mm") * 1e-3
		return f("G_GPa") * 1e9 * math.Pi * math.Pow(R, 4) / 2 / 1e3
	case "elas_energy_uniaxial_density":
		s := f("sigma_MPa")
		return s * s / (2 * f("E_GPa"))
	case "elas_energy_axial_bar":
		return 5 * f("P_kN") * f("P_kN") * f("L_m") / (f("E_GPa") * f("A_cm2"))
	case "elas_energy_betti_deflection":
		P, L, a := f("P_N"), f("L_m"), f("a_m")
		return (50.0 / 3.0) * P * a * a * (3*L - a) / (f("E_GPa") * f("I_cm4"))
	case "elas_waves_p_speed":
		return math.Sqrt((f("lambda_GPa") + 2*f("mu_GPa")) * 1e9 / f("rho_kgm3"))
	case "elas_waves_s_speed":
		return math.Sqrt(f("mu_GPa") * 1e9 / f("rho_kgm3"))
	case "elas_waves_p_arrival_time":
		nu := f("nu")
		cp := math.Sqrt(f("E_GPa") * 1e9 * (1 - nu) / (f("rho_kgm3") * (1 + nu) * (1 - 2*nu)))
		return f("d_km") * 1000 / cp * 1000
	case "elas_buckling_pinned_load":
		L := f("L_m")
		return math.Pi * math.Pi * f("E_GPa") * f("I_cm4") / (100 * L * L)
	case "elas_buckling_effective_length":
		K := f("K_factor")
		L := f("L_m")
		return math.Pi * math.Pi * f("E_GPa") * f("I_cm4") / (100 * math.Pow(K*L, 2))
	case "elas_buckling_critical_stress":
		L := f("L_m")
		rg := f("R_mm") * 1e-3 / 2
		return math.Pi * math.Pi * f("E_GPa") * 1e9 * rg * rg / (L * L) / 1e6

	// fluids.inviscid_viscous
	case "iv_euler_pressure_accel":
		return (f("p1_kPa") - f("p2_kPa")) * 1000 / (f("rho_kgm3") * f("L_m"))
	case "iv_euler_vertical_gravity":
		return -f("dpdz_Pam")/f("rho_kgm3") - refG
	case "iv_euler_curved_pressure":
		v := f("v_ms")
		return f("rho_kgm3") * v * v / f("R_m")
	case "iv_bernoulli_pressure":
		rho := f("rho_kgm3")
		v1, v2 := f("v1_ms"), f("v2_ms")
		return f("p1_kPa") + (0.5*rho*(v1*v1-v2*v2)-rho*refG*f("dz_m"))/1000
	case "iv_bernoulli_torricelli_efflux":
		d := f("d_cm") / 100
		area := math.Pi * d * d / 4
		return f("Cd") * area * math.Sqrt(2*refG*f("h_m")) * 1000
	case "iv_bernoulli_venturi_flow":
		d1, d2 := f("d1_mm")/1000, f("d2_mm")/1000
		A2 := math.Pi * d2 * d2 / 4
		beta := (d2 * d2) / (d1 * d1)
		return A2 * math.Sqrt(2*f("dp_kPa")*1000/(f("rho_kgm3")*(1-beta*beta))) * 1000
	case "iv_kelvin_circulation_area":
		return f("omega1_invs") * f("A1_cm2") / f("A2_cm2")
	case "iv_kelvin_helmholtz_stretching":
		return f("omega1_invs") * f("L2_cm") / f("L1_cm")
	case "iv_kelvin_baroclinic_source":
		th := refRad(f("theta_deg"))
		rho := f("rho_kgm3")
		return f("area_m2") * f("grad_rho") * f("grad_p_Pam") * math.Sin(th) / (rho * rho)
	case "iv_potential_laplace_velocity":
		return 2*f("A")*f("x_m") + f("B")*f("y_m")
	case "iv_potential_source_superposition":
		x, y := f("x_m"), f("y_m")
		return f("U_ms") + f("m_m2s")*x/(2*math.Pi*(x*x+y*y))
	case "iv_potential_cylinder_speed":
		R, r := f("R_cm")/100, f("r_cm")/100
		th := refRad(f("theta_deg"))
		ratio := (R * R) / (r * r)
		vr := f("U_ms") * (1 - ratio) * math.Cos(th)
		vt := -f("U_ms") * (1 + ratio) * math.Sin(th)
		return math.Hypot(vr, vt)
	case "iv_complex_uniform_source_speed":
		x, y := f("x_m"), f("y_m")
		r2 := x*x + y*y
		ux := f("U_ms") + f("m_m2s")*x/(2*math.Pi*r2)
		uy := f("m_m2s") * y / (2 * math.Pi * r2)
		return math.Hypot(ux, uy)
	case "iv_complex_quadratic_speed":
		A, B, x, y := f("A"), f("B"), f("x_m"), f("y_m")
		return math.Hypot(2*A*x+B, -2*A*y)
	case "iv_complex_joukowski_y":
		R, a := f("R_cm"), f("a_cm")
		return (R - a*a/R) * math.Sin(refRad(f("theta_deg"))) / 100
	case "iv_kutta_lift_per_span":
		return f("rho_kgm3") * f("U_ms") * f("Gamma_m2s")
	case "iv_kutta_cylinder_circulation":
		return 4 * math.Pi * f("U_ms") * (f("R_cm") / 100) * math.Sin(refRad(f("alpha_deg")))
	case "iv_kutta_thin_airfoil_lift":
		U := f("U_ms")
		return math.Pi * f("rho_kgm3") * U * U * f("chord_m") * math.Sin(refRad(f("alpha_deg")))
	case "iv_navier_stokes_accel":
		return -f("dpdx_Pam")/f("rho_kgm3") + f("mu_mPas")*1e-3/f("rho_kgm3")*f("d2u_invms")
	case "iv_navier_stokes_kinematic_viscosity":
		return f("mu_mPas") / f("rho_kgm3")
	case "iv_navier_stokes_viscosity_from_shear":
		return f("tau_Pa") / f("gamma_invs") / f("rho_kgm3") * 1e6
	case "iv_couette_plane_velocity":
		return f("U_ms") * f("y_mm") / f("h_mm")
	case "iv_poiseuille_plane_max_velocity":
		h := f("h_mm") * 1e-3
		return h * h * f("dp_kPa") * 1e3 / (8 * f("mu_mPas") * 1e-3 * f("L_m"))
	case "iv_poiseuille_pipe_flow_rate":
		R := f("d_mm") * 1e-3 / 2
		return math.Pi * math.Pow(R, 4) * f("dp_kPa") * 1e3 / (8 * f("mu_mPas") * 1e-3 * f("L_m")) * 1e6
	case "iv_vorticity_stretching":
		return f("omega_invs") * f("dw_dz_invs")
	case "iv_vorticity_viscous_decay":
		nu := f("nu_mm2s") * 1e-6
		exp := nu * f("k_invm") * f("k_invm") * (f("t_ms") * 1e-3)
		return 100 * math.Exp(-exp)
	case "iv_vorticity_diffusion_time":
		return f("L_mm") * f("L_mm") / f("nu_mm2s")
	case "iv_stokes_drag_sphere":
		return 6 * math.Pi * f("mu_mPas") * f("R_mm") * f("U_mms")
	case "iv_stokes_terminal_settling":
		R := f("R_mm")
		return 2 * R * R * f("drho_kgm3") * refG / (9 * f("mu_mPas"))
	case "iv_stokes_sphere_radial":
		R, r := f("R_mm"), f("r_mm")
		ratio := R / r
		return f("U_mms") * math.Cos(refRad(f("theta_deg"))) * (1 - 1.5*ratio + 0.5*ratio*ratio*ratio)

	// fluids.boundary_turbulence
	case "bt_buckingham_drag_coefficient":
		d := f("d_mm") / 1000
		return 8 * f("F_N") / (math.Pi * f("rho_kgm3") * f("U_ms") * f("U_ms") * d * d)
	case "bt_buckingham_strouhal":
		return f("f_Hz") * (f("L_mm") / 1000) / f("U_ms")
	case "bt_buckingham_euler_number":
		return f("dp_kPa") * 1000 / (f("rho_kgm3") * f("U_ms") * f("U_ms"))
	case "bt_similarity_reynolds":
		return f("rho_kgm3") * f("U_ms") * f("L_mm") / f("mu_mPas")
	case "bt_similarity_mach":
		return f("U_ms") / math.Sqrt(1.4*287*f("T_K"))
	case "bt_similarity_froude":
		return f("U_ms") / math.Sqrt(refG*f("h_mm")/1000)
	case "bt_prandtl_thickness_scaling":
		ReX := f("U_ms") * f("x_mm") * 1000 / f("nu_mm2s")
		return 5 * f("x_mm") / math.Sqrt(ReX)
	case "bt_prandtl_skin_friction":
		ReX := f("U_ms") * f("x_mm") * 1000 / f("nu_mm2s")
		return 664 / math.Sqrt(ReX)
	case "bt_prandtl_wall_shear":
		ReX := f("U_ms") * f("x_mm") * 1000 / f("nu_mm2s")
		return 0.332 * f("rho_kgm3") * f("U_ms") * f("U_ms") / math.Sqrt(ReX)
	case "bt_blasius_similarity_eta":
		nu := f("nu_mm2s") * 1e-6
		x := f("x_mm") * 1e-3
		y := f("y_mm") * 1e-3
		return y * math.Sqrt(f("U_ms")/(nu*x))
	case "bt_blasius_wall_shear":
		ReX := f("U_ms") * f("x_mm") * 1000 / f("nu_mm2s")
		return 0.332 * f("rho_kgm3") * f("U_ms") * f("U_ms") / math.Sqrt(ReX)
	case "bt_blasius_plate_drag":
		L := f("L_mm") * 1e-3
		nu := f("nu_mm2s") * 1e-6
		ReL := f("U_ms") * L / nu
		return 0.664 * f("rho_kgm3") * f("U_ms") * f("U_ms") * L / math.Sqrt(ReL)
	case "bt_separation_adverse_gradient":
		return -f("rho_kgm3") * f("U_ms") * f("dUdx_invs")
	case "bt_separation_drag_force":
		d := f("d_mm") / 1000
		return 0.5 * f("rho_kgm3") * f("U_ms") * f("U_ms") * f("CD") * math.Pi * d * d / 4
	case "bt_separation_momentum_deficit":
		return f("rho_kgm3") * f("U_ms") * f("U_ms") * (f("theta_mm") / 1000)
	case "bt_stability_normal_growth":
		return f("A0_um") * math.Exp(f("sigma_invs")*f("t_s"))
	case "bt_stability_growth_rate":
		return f("k_invm") * f("c_i_ms")
	case "bt_stability_inflection_point":
		return -f("b_invms") / (3 * f("c_invm2s"))
	case "bt_compressible_sound_speed":
		return math.Sqrt(f("gamma") * f("R_JkgK") * f("T_K"))
	case "bt_compressible_stagnation_temperature":
		return f("T_K") * (1 + 0.5*(f("gamma")-1)*f("M")*f("M"))
	case "bt_compressible_stagnation_pressure":
		return f("p_kPa") * math.Pow(1+0.5*(f("gamma")-1)*f("M")*f("M"), f("gamma")/(f("gamma")-1))
	case "bt_shocks_downstream_mach":
		g, m1 := f("gamma"), f("M1")
		return math.Sqrt((1 + 0.5*(g-1)*m1*m1) / (g*m1*m1 - 0.5*(g-1)))
	case "bt_shocks_pressure_ratio":
		g, m1 := f("gamma"), f("M1")
		return f("p1_kPa") * (1 + 2*g/(g+1)*(m1*m1-1))
	case "bt_shocks_entropy_rise":
		g, m1 := f("gamma"), f("M1")
		cp := g * 287 / (g - 1)
		pr := 1 + 2*g/(g+1)*(m1*m1-1)
		dr := (g + 1) * m1 * m1 / ((g-1)*m1*m1 + 2)
		tr := pr / dr
		return cp*math.Log(tr) - 287*math.Log(pr)
	case "bt_reynolds_avg_rms_velocity":
		return f("U_ms") * f("Tu_pct") / 100
	case "bt_reynolds_avg_shear_stress":
		return f("rho_kgm3") * f("R_uv") * f("u_rms_ms") * f("v_rms_ms")
	case "bt_reynolds_avg_tke":
		u, v, w := f("u_rms_ms"), f("v_rms_ms"), f("w_rms_ms")
		return 0.5 * (u*u + v*v + w*w)
	case "bt_kolmogorov_dissipation_scale":
		nu := f("nu_mm2s") * 1e-6
		return math.Pow(nu*nu*nu/f("eps_m2s3"), 0.25) * 1000
	case "bt_kolmogorov_energy_spectrum":
		return 1.5 * math.Pow(f("eps_m2s3"), 2.0/3.0) * math.Pow(f("k_invm"), -5.0/3.0)
	case "bt_kolmogorov_velocity_scale":
		nu := f("nu_mm2s") * 1e-6
		return math.Pow(nu*f("eps_m2s3"), 0.25) * 1000
	}
	t.Fatalf("unknown kind %q", facts["kind"])
	return 0
}

var metaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "sign_convention": true,
	"coordinates": true, "model_validity": true, "limiting_case": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)

	reg := generator.NewRegistry()
	Register(reg)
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
					t.Fatalf("%s kp%d: empty question, answer or explanation", id, kp)
				}
				if p.Facts["concept"] != id {
					t.Fatalf("%s kp%d: Facts[concept]=%q", id, kp, p.Facts["concept"])
				}
				if p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: Facts[kp]=%q", id, kp, p.Facts["kp"])
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				seenKinds[p.Facts["kind"]] = true

				want := recomputeIndependent(t, p.Facts)
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite answer %q", id, kp, p.Answer)
				}
				dot := strings.IndexByte(p.Answer, '.')
				if dot < 0 {
					t.Fatalf("%s kp%d: answer %q is not a fixed decimal", id, kp, p.Answer)
				}
				places := len(p.Answer) - dot - 1
				tol := 0.5*math.Pow(10, float64(-places)) + 1e-7
				if math.Abs(av-want) > tol {
					t.Fatalf("%s kp%d (%s): answer %q differs from recomputed %.6f (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}

				// Every operand fact must appear verbatim in the question.
				for k, v := range p.Facts {
					if metaKeys[k] {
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
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestPhysicsInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()

	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, mk := range requiredMeta {
					if strings.TrimSpace(p.Facts[mk]) == "" {
						t.Fatalf("%s kp%d: missing metadata %q", id, kp, mk)
					}
				}
				ansVal, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(ansVal) || math.IsInf(ansVal, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				switch kind {
				case "kin_continuum_mean_free_path", "kin_circulation_polar_circle", "cons_surface_tension_droplet", "cons_surface_tension_soap_bubble", "iv_euler_curved_pressure", "iv_poiseuille_pipe_flow_rate", "bt_buckingham_drag_coefficient", "bt_similarity_reynolds", "bt_kolmogorov_dissipation_scale", "bt_kolmogorov_energy_spectrum":
					if ansVal < 0 {
						t.Fatalf("%s (%s): expected nonnegative answer, got %v", id, kind, ansVal)
					}
				case "bt_shocks_entropy_rise", "bt_compressible_stagnation_temperature", "bt_compressible_sound_speed":
					if ansVal <= 0 {
						t.Fatalf("%s (%s): expected positive thermodynamic quantity, got %v", id, kind, ansVal)
					}
				case "bt_shocks_downstream_mach", "bt_shocks_pressure_ratio":
					if kind == "bt_shocks_downstream_mach" {
						m2 := ansVal
						m1 := refFloat(t, p.Facts, "M1")
						if m2 <= 0 || m2 >= m1 {
							t.Fatalf("%s (%s): expected 0 < M2 < M1 for M1=%v, got %v", id, kind, m1, m2)
						}
					} else {
						m1 := refFloat(t, p.Facts, "M1")
						if m1 <= 1 {
							t.Fatalf("%s (%s): normal shock requires M1 > 1, got %v", id, kind, m1)
						}
					}
				case "bt_compressible_stagnation_pressure":
					p0 := ansVal
					p := refFloat(t, p.Facts, "p_kPa")
					if p0 <= 0 || p <= 0 || p0 <= p {
						t.Fatalf("%s (%s): expected p0 > p, got p0=%v p=%v", id, kind, p0, p)
					}
				case "cons_hydrostatic_floating_depth":
					rb := refFloat(t, p.Facts, "rho_b")
					rf := refFloat(t, p.Facts, "rho_f")
					h := refFloat(t, p.Facts, "h_cm")
					if !(rb < rf && ansVal > 0 && ansVal < h) {
						t.Fatalf("%s (%s): expected 0 < submerged depth < h when rho_b < rho_f", id, kind)
					}
				case "kin_strain_green_lagrange", "kin_rate_strain_norm", "kin_vorticity_3d_field", "bt_kolmogorov_velocity_scale":
					if ansVal < 0 {
						t.Fatalf("%s (%s): expected nonnegative norm, got %v", id, kind, ansVal)
					}
				}

				res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !res.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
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
	for _, wc := range waveConcepts {
		labels[wc.id] = wc.label
	}

	// 1. Quality gate: zero rejects and zero warnings across all 150 families.
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "continuum_fluid_mechanics",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) findings=%v q=%q a=%q ex=%q", id, kp, res.Disposition, res.Explanation, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and stem variety.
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
				t.Fatalf("%s kp%d: only %d distinct stems in 12 draws", id, kp, len(seen))
			}
		}
	}

	// 3. Variety baseline floors across 5 runs of 60 draws.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety baseline: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety baseline: %v", err)
	}
	for _, id := range waveIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		lowest := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64(), KPOrdinal: 1 + draw%3})
				if err != nil {
					t.Fatalf("%s: %v", id, err)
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
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

	reg := generator.NewRegistry()
	Register(reg)

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					if emojiRE.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, field.name, field.text)
					}
					if m := oxford.FindStringIndex(field.text); m != nil && strings.Contains(field.text[:m[0]], ",") {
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
						shapes := []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis}
						for _, re := range shapes {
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

func TestNoDuplicateQuestionsAcrossConcepts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270102)
	reg := generator.NewRegistry()
	Register(reg)
	seen := map[string]string{}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			key := p.Question
			if prev, ok := seen[key]; ok {
				t.Fatalf("duplicate question across %s and %s: %q", prev, id, key)
			}
			seen[key] = id
		}
	}
	if len(seen) != 150 {
		t.Fatalf("expected 150 generated stems, got %d", len(seen))
	}
}
