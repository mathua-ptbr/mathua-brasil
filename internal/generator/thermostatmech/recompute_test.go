package thermostatmech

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

const (
	testR       = 8.314
	testSigmaSB = 5.67e-8
)

var waveIDs = []string{
	"thermo.laws.zeroth_temperature",
	"thermo.laws.ideal_gas",
	"thermo.laws.van_der_waals",
	"thermo.laws.quasistatic_work",
	"thermo.laws.heat_first_law",
	"thermo.laws.heat_capacities",
	"thermo.laws.isothermal_process",
	"thermo.laws.adiabatic_process",
	"thermo.laws.enthalpy_throttling",
	"thermo.laws.heat_transfer_modes",
	"thermo.ent.second_law",
	"thermo.ent.carnot_cycle",
	"thermo.ent.refrigerators_pumps",
	"thermo.ent.clausius_theorem",
	"thermo.ent.entropy_changes",
	"thermo.ent.irreversibility_exergy",
	"thermo.ent.fundamental_relation",
	"thermo.ent.third_law",
	"thermo.ent.engine_cycles",
	"thermo.ent.entropy_maximum",
	"thermo.pot.helmholtz",
	"thermo.pot.gibbs",
	"thermo.pot.maxwell_relations",
	"thermo.pot.thermodynamic_identities",
	"thermo.pot.chemical_potential",
	"thermo.pot.gibbs_duhem",
	"thermo.pot.phase_coexistence",
	"thermo.pot.clausius_clapeyron",
	"thermo.pot.critical_points",
	"thermo.pot.chemical_equilibrium",
	"thermo.kin.kinetic_pressure",
	"thermo.kin.maxwell_boltzmann",
	"thermo.kin.mean_free_path",
	"thermo.kin.microstates_boltzmann",
	"thermo.kin.microcanonical",
	"thermo.kin.canonical_boltzmann",
	"thermo.kin.partition_function",
	"thermo.kin.energy_fluctuations",
	"thermo.kin.grand_canonical",
	"thermo.kin.sackur_tetrode",
	"thermo.qstat.equipartition",
	"thermo.qstat.density_of_states",
	"thermo.qstat.quantum_occupations",
	"thermo.qstat.fermi_dirac",
	"thermo.qstat.degenerate_fermi_gas",
	"thermo.qstat.bose_einstein",
	"thermo.qstat.bec",
	"thermo.qstat.planck_blackbody",
	"thermo.qstat.debye_solids",
	"thermo.qstat.ising_mean_field",
}

func refRound2(x float64) string {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		r = 0
	}
	return fmt.Sprintf("%.2f", r)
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

func fInt(t *testing.T, facts map[string]string, key string) int {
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

func fFloat(t *testing.T, facts map[string]string, key string) float64 {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("bad float fact %s=%q: %v", key, raw, err)
	}
	return v
}

// recomputeIndependent recomputes every single one of the 150 physics families from Facts alone,
// without invoking any formula helper in the generator package.
func recomputeIndependent(t *testing.T, facts map[string]string) string {
	t.Helper()
	gi := func(k string) int { return fInt(t, facts, k) }
	gf := func(k string) float64 { return fFloat(t, facts, k) }
	kind := facts["kind"]
	switch kind {
	// Subdomain 1: thermo.laws
	case "zeroth_linear_interp":
		r0, r100, r := gf("r0"), gf("r100"), gf("r")
		return strconv.Itoa(int(math.Round(100.0 * (r - r0) / (r100 - r0))))
	case "zeroth_f_to_k":
		tF := gf("tF")
		return refRound2((tF-32.0)*5.0/9.0 + 273.15)
	case "zeroth_gas_thermometer":
		return refRound2(273.16 * gf("p") / gf("p_tr"))
	case "ideal_gas_pressure":
		return refRound2(gf("n") * testR * gf("T") / gf("vL"))
	case "ideal_gas_combined":
		return refRound2(gf("P1") * gf("V1") * gf("T2") / (gf("V2") * gf("T1")))
	case "ideal_gas_dalton":
		n1, n2, p := gf("n1"), gf("n2"), gf("Ptot")
		return refRound2(p * n1 / (n1 + n2))
	case "vdw_pressure":
		v, b, a, T := gf("vL")*1e-3, gf("bL")*1e-3, gf("a"), gf("T")
		return refRound2((testR*T/(v-b) - a/(v*v)) / 1e6)
	case "vdw_compressibility":
		v, b, a, T := gf("vL")*1e-3, gf("bL")*1e-3, gf("a"), gf("T")
		return refRound2(v/(v-b) - a/(testR*T*v))
	case "vdw_boyle_temp":
		return refRound2(gf("a") / (testR * gf("bL") * 1e-3))
	case "work_isobaric":
		return strconv.Itoa(gi("P") * (gi("V2") - gi("V1")))
	case "work_linear_pv":
		return strconv.Itoa((gi("P1") + gi("P2")) * (gi("V2") - gi("V1")) / 2)
	case "work_cycle_rect":
		area := (gi("Phi") - gi("Plo")) * (gi("Vhi") - gi("Vlo"))
		if gi("cw") == 0 {
			area = -area
		}
		return strconv.Itoa(area)
	case "first_law_balance":
		return strconv.Itoa(gi("Q") - gi("W"))
	case "first_law_path_indep":
		return strconv.Itoa(gi("QA") - gi("WA") + gi("WB"))
	case "first_law_cycle":
		return strconv.Itoa(gi("Wnet") - gi("Q1") - gi("Q2"))
	case "heat_cap_isobaric":
		return refRound2(gf("n") * (gf("mode") / 2.0) * testR * gf("dT"))
	case "heat_cap_mayer_gamma":
		cv := gf("CV")
		return refRound2((cv + testR) / cv)
	case "heat_cap_calorimetry":
		c1, t1, c2, t2 := gf("C1"), gf("T1"), gf("C2"), gf("T2")
		return refRound2((c1*t1 + c2*t2) / (c1 + c2))
	case "isothermal_boyle":
		return refRound2(gf("P1") * gf("V1") / gf("V2"))
	case "isothermal_work":
		return refRound2(gf("n") * testR * gf("T") * math.Log(gf("V2")/gf("V1")))
	case "isothermal_compressibility":
		return refRound2(-gf("V") * gf("dP") / gf("P"))
	case "adiabatic_temp_scale":
		return refRound2(gf("T1") * math.Pow(gf("V1")/gf("V2"), gf("gamma")-1.0))
	case "adiabatic_work":
		return refRound2((gf("P1")*gf("V1") - gf("P2")*gf("V2")) / (gf("gamma") - 1.0))
	case "adiabatic_polytropic_cn":
		return refRound2(gf("CV") + testR/(1.0-gf("n")))
	case "enthalpy_delta_h":
		return strconv.Itoa(gi("dU") + gi("P2")*gi("V2") - gi("P1")*gi("V1"))
	case "enthalpy_jt_temp":
		return refRound2(gf("T1") + gf("mu")*(gf("P2")-gf("P1")))
	case "enthalpy_jt_inversion":
		return refRound2(2.0 * gf("a") / (testR * gf("bL") * 1e-3))
	case "heat_transfer_fourier":
		return refRound2(gf("k") * gf("A") * (gf("T1") - gf("T2")) / (gf("Lcm") / 100.0))
	case "heat_transfer_convection":
		rPerA := (gf("Lcm")/100.0)/gf("k") + 1.0/gf("h")
		return refRound2(gf("A") * (gf("T1") - gf("Tinf")) / rPerA)
	case "heat_transfer_diffusion_tau":
		lM := gf("Lcm") / 100.0
		alpha := gf("k") / (gf("rho") * gf("cp"))
		return refRound2(lM * lM / alpha)

	// Subdomain 2: thermo.entropy_engines
	case "second_law_eta":
		return refRound2((gf("QH") - gf("QC")) / gf("QH"))
	case "second_law_rejected":
		eta := gf("etaPct") / 100.0
		return refRound2(gf("W") * (1.0 - eta) / eta)
	case "second_law_spont_ds":
		return refRound2(gf("Q") * (1.0/gf("TC") - 1.0/gf("TH")))
	case "carnot_efficiency":
		return refRound2(1.0 - gf("TC")/gf("TH"))
	case "carnot_work":
		return refRound2(gf("QH") * (1.0 - gf("TC")/gf("TH")))
	case "carnot_cascade_tm":
		return refRound2(math.Sqrt(gf("TH") * gf("TC")))
	case "refrig_cop_r":
		return refRound2(gf("QC") / (gf("QH") - gf("QC")))
	case "heat_pump_qh":
		return refRound2(gf("W") * gf("TH") / (gf("TH") - gf("TC")))
	case "refrig_min_power":
		return refRound2(gf("QdotC") * (gf("TH") - gf("TC")) / gf("TC"))
	case "clausius_sum":
		return refRound2(gf("Q1")/gf("T1") + gf("Q2")/gf("T2") + gf("Q3")/gf("T3"))
	case "clausius_phase_ds":
		return refRound2(gf("m") * gf("LkJ") * 1000.0 / gf("T"))
	case "clausius_univ_ds":
		return refRound2(gf("QkJ") * 1000.0 * (1.0/gf("Tm") - 1.0/gf("Tr")))
	case "entropy_ideal_gas":
		return refRound2(gf("n") * testR * (gf("cvf")*math.Log(gf("T2")/gf("T1")) + math.Log(gf("V2")/gf("V1"))))
	case "entropy_two_blocks":
		t1, t2 := gf("T1"), gf("T2")
		tF := (t1 + t2) / 2.0
		return refRound2(gf("C") * math.Log((tF*tF)/(t1*t2)))
	case "entropy_mixing":
		n1, n2 := gf("n1"), gf("n2")
		tot := n1 + n2
		return refRound2(-testR * (n1*math.Log(n1/tot) + n2*math.Log(n2/tot)))
	case "exergy_sdot_gen":
		return refRound2(gf("Qdot") * (1.0/gf("TC") - 1.0/gf("TH")))
	case "exergy_lost_work":
		return refRound2(gf("T0") * gf("Q") * (1.0/gf("TC") - 1.0/gf("TH")))
	case "exergy_finite_body":
		t1, t0 := gf("T1"), gf("T0")
		return refRound2(gf("C") * ((t1 - t0) - t0*math.Log(t1/t0)))
	case "fund_rel_du":
		return refRound2(gf("T")*gf("dS") - gf("P")*gf("dVL"))
	case "fund_rel_temp_deriv":
		return refRound2(gf("U") / (gf("alpha") * gf("S")))
	case "fund_rel_open":
		return refRound2(gf("T")*gf("dS") - gf("P")*gf("dVL") + gf("mu")*gf("dn"))
	case "third_law_low_t_s":
		T := gf("T")
		return refRound2(gf("gamma")*T + (gf("beta")/3.0)*T*T*T)
	case "third_law_abs_entropy":
		return refRound2(gf("Ssol") + gf("dHfus")/gf("Tm") + gf("Cliq")*math.Log(gf("T")/gf("Tm")))
	case "third_law_residual":
		return refRound2(gf("n") * testR * math.Log(gf("g")))
	case "cycle_otto_eta":
		return refRound2(1.0 - math.Pow(gf("r"), 1.0-gf("gamma")))
	case "cycle_brayton_eta":
		g := gf("gamma")
		return refRound2(1.0 - math.Pow(gf("rp"), (1.0-g)/g))
	case "cycle_diesel_eta":
		r, rc, g := gf("r"), gf("rc"), gf("gamma")
		return refRound2(1.0 - math.Pow(r, 1.0-g)*(math.Pow(rc, g)-1.0)/(g*(rc-1.0)))
	case "entropy_max_energy":
		n1, n2 := gf("n1"), gf("n2")
		return refRound2(gf("Utot") * n1 / (n1 + n2))
	case "entropy_max_volume":
		n1, n2 := gf("n1"), gf("n2")
		return refRound2(gf("Vtot") * n1 / (n1 + n2))
	case "entropy_concavity":
		T := gf("T")
		return refRound2(1e6 / (T * T * gf("CV")))

	// Subdomain 3: thermo.potentials
	case "helmholtz_delta_f":
		return strconv.Itoa(gi("dU") - gi("T")*gi("dS"))
	case "helmholtz_max_work":
		return refRound2(gf("n") * testR * gf("T") * math.Log(gf("V2")/gf("V1")))
	case "helmholtz_pressure_deriv":
		V := gf("V")
		return refRound2(gf("c1")*gf("T")/V + gf("c2")/(V*V))
	case "gibbs_delta_g":
		return refRound2(gf("dHkJ") - gf("T")*gf("dS")/1000.0)
	case "gibbs_crossover_temp":
		return refRound2(gf("dHkJ") * 1000.0 / gf("dS"))
	case "gibbs_pressure_shift":
		return refRound2(gf("n") * testR * gf("T") * math.Log(gf("P2")/gf("P1")))
	case "maxwell_solid_ds":
		return refRound2(-(gf("alpha5") * 1e-5) * (gf("vL") * 1e-3) * (gf("dPMPa") * 1e6))
	case "maxwell_vdw_du":
		n, a, v1, v2 := gf("n"), gf("a"), gf("V1L"), gf("V2L")
		return refRound2(1000.0 * a * n * n * (v2 - v1) / (v1 * v2))
	case "maxwell_isothermal_q":
		return refRound2(-gf("T") * (gf("alpha5") * 1e-5) * (gf("vL") * 1e-3) * (gf("dPMPa") * 1e6))
	case "ident_cp_minus_cv":
		a5 := gf("alpha5")
		return refRound2(gf("T") * gf("V4") * a5 * a5 * 1e-3 / gf("kap11"))
	case "ident_kappa_s":
		return refRound2(gf("kapT") * gf("CV") / gf("CP"))
	case "ident_thermal_stress":
		return refRound2(gf("alpha5") * gf("dT") / gf("kap11"))
	case "chempot_ideal_shift":
		return refRound2(testR * gf("T") * math.Log(gf("P2")/gf("P1")))
	case "chempot_diffusive_ds":
		return refRound2((gf("mu1") - gf("mu2")) * gf("dn") / gf("T"))
	case "chempot_barometric":
		return refRound2(gf("P0") * math.Exp(-(gf("mG")*9.8*gf("zKm"))/(testR*gf("T"))))
	case "gibbs_duhem_euler":
		return strconv.Itoa(gi("T")*gi("S") - gi("P")*gi("V") + gi("mu")*gi("n"))
	case "gibbs_duhem_pure":
		return refRound2(-gf("s")*gf("dT") + gf("vL")*gf("dP"))
	case "gibbs_duhem_binary":
		x1 := gf("x1")
		return refRound2(-(x1 / (1.0 - x1)) * gf("dMu1"))
	case "phase_gibbs_rule":
		return strconv.Itoa((gi("S") - gi("R")) - gi("Phi") + 2)
	case "phase_mu_intersect":
		return refRound2((gf("hB") - gf("hA")) / (gf("sB") - gf("sA")))
	case "phase_lever_rule":
		return refRound2((gf("v") - gf("vL")) / (gf("vV") - gf("vL")))
	case "cc_clapeyron_slope":
		return refRound2(100.0 * gf("LkJ") / (gf("T") * gf("dv5")))
	case "cc_vapor_pressure":
		return refRound2(gf("P1") * math.Exp(-(gf("LmkJ")*1000.0/testR)*(1.0/gf("T2")-1.0/gf("T1"))))
	case "cc_melt_shift":
		return refRound2(gf("Tm") * gf("dv5") * gf("dPMPa") / (100.0 * gf("LkJ")))
	case "crit_vdw_tc":
		return refRound2(8.0 * gf("a") / (27.0 * testR * gf("bL") * 1e-3))
	case "crit_reduced_pr":
		vr := gf("vr")
		return refRound2(8.0*gf("Tr")/(3.0*vr-1.0) - 3.0/(vr*vr))
	case "crit_vdw_pc":
		b := gf("bL") * 1e-3
		return refRound2((gf("a") / (27.0 * b * b)) / 1e6)
	case "chemeq_dg0":
		return refRound2(-testR * gf("T") * math.Log(gf("K")) / 1000.0)
	case "chemeq_mass_action":
		return refRound2(math.Sqrt(gf("Kp") * gf("PA2")))
	case "chemeq_vant_hoff":
		return refRound2(gf("K1") * math.Exp(-(gf("dHkJ")*1000.0/testR)*(1.0/gf("T2")-1.0/gf("T1"))))

	// Subdomain 4: thermo.kinetic_ensembles
	case "kin_pressure_rho_vrms":
		v := gf("vrms")
		return refRound2((gf("rho") * v * v / 3.0) / 1000.0)
	case "kin_trans_energy":
		return refRound2(1.5 * gf("n") * testR * gf("T") / 1000.0)
	case "kin_vrms":
		return refRound2(math.Sqrt(3.0 * testR * gf("T") / (gf("mG") / 1000.0)))
	case "mb_vp":
		return refRound2(math.Sqrt(2.0 * testR * gf("T") / (gf("mG") / 1000.0)))
	case "mb_vavg_scale":
		return refRound2(gf("vp1") * (2.0 / math.Sqrt(math.Pi)) * math.Sqrt(gf("T2")/gf("T1")))
	case "mb_density_ratio":
		u := gf("v") / gf("vp")
		return refRound2(u * u * math.Exp(1.0-u*u))
	case "mfp_lambda":
		dA := gf("dA")
		return refRound2(1e4 / (math.Sqrt2 * math.Pi * gf("n25") * dA * dA))
	case "mfp_collision_freq":
		return refRound2(gf("vavg") / gf("lamNm"))
	case "mfp_viscosity":
		return refRound2((gf("rho") * gf("vavg") * gf("lamNm") / 3.0) * 1e-3)
	case "micro_spin_binom":
		return strconv.Itoa(refChoose(gi("N"), gi("k")))
	case "micro_boltzmann_s":
		return refRound2(math.Log(gf("omA") * gf("omB")))
	case "micro_einstein_solid":
		n, q := gi("N"), gi("q")
		return strconv.Itoa(refChoose(q+n-1, q))
	case "microcan_phase_vol":
		f := gi("f")
		fact := 1
		for i := 2; i <= f; i++ {
			fact *= i
		}
		return refRound2(math.Pow(gf("ratio"), float64(f)) / float64(fact))
	case "microcan_temp":
		return refRound2(gf("E") / gf("alpha"))
	case "microcan_eq_split":
		a1, a2 := gf("a1"), gf("a2")
		return refRound2(gf("Etot") * a1 / (a1 + a2))
	case "canon_boltzmann_ratio":
		return refRound2(math.Exp(-gf("dE") / gf("kBT")))
	case "canon_two_level_e":
		return refRound2(gf("Delta") / (math.Exp(gf("Delta")/gf("kBT")) + 1.0))
	case "canon_degen_prob":
		w2 := gf("g2") * math.Exp(-gf("dE")/gf("kBT"))
		return refRound2(w2 / (gf("g1") + w2))
	case "part_func_f":
		kBT := gf("kBT")
		z := 1.0 + math.Exp(-gf("E1")/kBT) + math.Exp(-gf("E2")/kBT)
		return refRound2(-kBT * math.Log(z))
	case "part_func_qho_u":
		hw, kBT := gf("hw"), gf("kBT")
		return refRound2(hw * (0.5 + 1.0/(math.Exp(hw/kBT)-1.0)))
	case "part_func_factor":
		return refRound2(-gf("N") * gf("kBT") * math.Log(gf("Z1")))
	case "fluct_sigma_e":
		return refRound2(gf("kBT") * math.Sqrt(gf("CVk")))
	case "fluct_rel_pct":
		return refRound2(100.0 * math.Sqrt(2.0/(gf("f")*gf("N"))))
	case "fluct_schottky_cv":
		x := gf("Delta") / gf("kBT")
		ex := math.Exp(x)
		return refRound2(x * x * ex / ((ex + 1.0) * (ex + 1.0)))
	case "grand_can_xi":
		return refRound2(1.0 + gf("g")*math.Exp(-gf("diff")/gf("kBT")))
	case "grand_can_langmuir":
		return refRound2(gf("M") / (1.0 + math.Exp(gf("diff")/gf("kBT"))))
	case "grand_can_fluct_n":
		return refRound2(math.Sqrt(gf("Nmean") * gf("chiT")))
	case "st_de_broglie_scale":
		return refRound2(gf("lam1") * math.Sqrt((gf("m1")*gf("T1"))/(gf("m2")*gf("T2"))))
	case "st_molar_entropy":
		ratio := gf("c") * math.Pow(10.0, gf("kPow"))
		return refRound2(testR * (math.Log(ratio) + 2.5))
	case "st_chem_potential":
		return refRound2(gf("kBT") * math.Log(gf("c")*math.Pow(10.0, -gf("kPow"))))

	// Subdomain 5: thermo.quantum_stat
	case "equip_energy":
		return refRound2((gf("f") / 2.0) * gf("n") * testR * gf("T") / 1000.0)
	case "equip_cv_modes":
		f := gf("tr") + gf("rot") + 2.0*gf("vib")
		return refRound2(gf("n") * (f / 2.0) * testR)
	case "equip_quantum_freezeout":
		x := gf("ThetaVib") / gf("T")
		ex := math.Exp(x)
		return refRound2(testR * (2.5 + x*x*ex/((ex-1.0)*(ex-1.0))))
	case "dos_k_count":
		kL := gf("kL")
		return refRound2(gf("gs") * kL * kL * kL / (6.0 * math.Pi * math.Pi))
	case "dos_3d_scale":
		return refRound2(gf("g1") * gf("vRatio") * math.Sqrt(gf("E2")/gf("E1")))
	case "dos_rel_scale":
		r := gf("E2") / gf("E1")
		return refRound2(gf("g1") * gf("vRatio") * r * r)
	case "qocc_boson_xi":
		return refRound2(1.0 / (1.0 - math.Exp(-gf("diff")/gf("kBT"))))
	case "qocc_be_fd_ratio":
		ex := math.Exp(gf("diff") / gf("kBT"))
		return refRound2((ex + 1.0) / (ex - 1.0))
	case "qocc_classical_err":
		x := gf("diff") / gf("kBT")
		return refRound2(100.0 / (math.Exp(x) + 1.0))
	case "fd_occupation":
		return refRound2(1.0 / (math.Exp(gf("shift")/gf("kBT")) + 1.0))
	case "fd_ef_scale":
		return refRound2(gf("EF1") * math.Pow(gf("nRatio"), 2.0/3.0))
	case "fd_invert_offset":
		f := gf("f")
		return refRound2(gf("kBT") * math.Log((1.0-f)/f))
	case "degen_fermi_p0":
		return refRound2(0.4 * 1.602 * gf("n28") * gf("EF"))
	case "degen_fermi_bulk_mod":
		return refRound2((5.0 / 3.0) * gf("P0") * math.Pow(gf("r"), 5.0/3.0))
	case "degen_fermi_sommerfeld":
		return refRound2((math.Pi * math.Pi / 2.0) * testR * (gf("T") / gf("TF")) * 1000.0)
	case "be_occupation":
		return refRound2(1.0 / (math.Exp(gf("diff")/gf("kBT")) - 1.0))
	case "be_mu_from_n0":
		return refRound2(-gf("kBT") * math.Log(1.0+1.0/gf("N0")))
	case "be_phase_density":
		return refRound2(gf("D1") * gf("nRatio") * math.Pow(gf("T1")/gf("T2"), 1.5))
	case "bec_tc_scale":
		return refRound2(gf("Tc1") * math.Pow(gf("nRatio"), 2.0/3.0) / gf("mRatio"))
	case "bec_condensate_frac":
		return refRound2(1.0 - math.Pow(gf("T")/gf("Tc"), 1.5))
	case "bec_pressure_scale":
		return refRound2(gf("Pc") * math.Pow(gf("T")/gf("Tc"), 2.5))
	case "planck_stefan_boltzmann":
		return refRound2(gf("eps") * testSigmaSB * gf("A") * (math.Pow(gf("T"), 4) - math.Pow(gf("T0"), 4)))
	case "planck_wien_peak":
		return refRound2(2898.0 / gf("T"))
	case "planck_adiabatic_photon":
		return refRound2(gf("T1") * math.Pow(1.0/gf("vRatio"), 1.0/3.0))
	case "debye_theta_scale":
		return refRound2(gf("Td1") * gf("cRatio") * math.Pow(gf("nRatio"), 1.0/3.0))
	case "debye_t3_cv":
		return refRound2((12.0 * math.Pow(math.Pi, 4) / 5.0) * testR * math.Pow(gf("T")/gf("Td"), 3.0) * 1000.0)
	case "debye_zero_point":
		return refRound2((9.0 / 8.0) * gf("n") * testR * gf("Td") / 1000.0)
	case "ising_flip_cost":
		return refRound2(2.0*gf("z")*gf("J") + 2.0*gf("h"))
	case "ising_mf_tc":
		return refRound2(gf("z") * gf("Jk"))
	case "ising_mf_order_param":
		return refRound2(math.Sqrt(3.0 * (1.0 - gf("T")/gf("Tc"))))
	}
	t.Fatalf("unknown kind %q", kind)
	return ""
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
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %q (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}

				// Verify every numeric input fact appears verbatim in p.Question.
				for k, v := range p.Facts {
					if metaKeys[k] {
						continue
					}
					if k == "cw" {
						if v == "1" && !strings.Contains(p.Question, "clockwise") {
							t.Fatalf("%s kp%d: missing clockwise in %q", id, kp, p.Question)
						}
						if v == "0" && !strings.Contains(p.Question, "counterclockwise") {
							t.Fatalf("%s kp%d: missing counterclockwise in %q", id, kp, p.Question)
						}
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q not found in question %q", id, kp, p.Facts["kind"], k, v, p.Question)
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
	kelvinKeys := []string{"T", "T1", "T2", "TH", "TC", "Tm", "Tr", "T0", "Tinf", "TF", "ThetaVib", "Tc", "Tc1", "Td", "Td1"}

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

				// Positive Kelvin temperatures everywhere.
				for _, tk := range kelvinKeys {
					if raw, ok := p.Facts[tk]; ok {
						tv, err := strconv.ParseFloat(raw, 64)
						if err != nil || tv <= 0 {
							t.Fatalf("%s kp%d: non-positive Kelvin %s=%q", id, kp, tk, raw)
						}
					}
				}

				// Specific physical bounds by family.
				kind := p.Facts["kind"]
				if rawH, okH := p.Facts["TH"]; okH {
					if rawC, okC := p.Facts["TC"]; okC {
						th, _ := strconv.ParseFloat(rawH, 64)
						tc, _ := strconv.ParseFloat(rawC, 64)
						if !(tc < th) {
							t.Fatalf("%s kp%d (%s): expected TC < TH, got TC=%v TH=%v", id, kp, kind, tc, th)
						}
					}
				}
				switch kind {
				case "second_law_eta", "carnot_efficiency", "cycle_otto_eta", "cycle_brayton_eta", "cycle_diesel_eta":
					if ansVal <= 0 || ansVal >= 1 {
						t.Fatalf("%s (%s): efficiency %v out of (0,1)", id, kind, ansVal)
					}
				case "second_law_spont_ds", "clausius_univ_ds", "entropy_two_blocks", "entropy_mixing", "exergy_sdot_gen", "exergy_lost_work", "exergy_finite_body", "chempot_diffusive_ds":
					if ansVal <= 0 {
						t.Fatalf("%s (%s): expected positive irreversible quantity, got %v", id, kind, ansVal)
					}
				case "clausius_sum":
					if ansVal > 0 {
						t.Fatalf("%s (%s): Clausius sum %v violates <= 0", id, kind, ansVal)
					}
				case "phase_lever_rule", "canon_boltzmann_ratio", "canon_degen_prob", "fd_occupation", "bec_condensate_frac", "ising_mf_order_param":
					if ansVal <= 0 || ansVal >= 1 {
						t.Fatalf("%s (%s): bounded ratio %v out of (0,1)", id, kind, ansVal)
					}
				case "st_chem_potential", "be_mu_from_n0":
					if ansVal >= 0 {
						t.Fatalf("%s (%s): expected mu < 0, got %v", id, kind, ansVal)
					}
				case "phase_gibbs_rule":
					if ansVal < 0 {
						t.Fatalf("%s (%s): Gibbs phase rule F=%v < 0", id, kind, ansVal)
					}
				}

				// Grader compatibility check.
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

	// 1. Quality gate: zero rejects, zero warnings across all 50 x 3 x 10 draws.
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
					Domain:       "thermodynamics_statmech",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) q=%q a=%q ex=%q",
						id, kp, res.Disposition, res.Explanation, p.Question, p.Answer, p.Explanation)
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

	// 3. Variety baseline floor check across 5 runs of 60 draws.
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
		best := 0
		lowest := 61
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
						for _, re := range []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis} {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw LaTeX %q in prose %q", id, kp, field.name, hit, r.Content)
							}
						}
					}
					if m := oxford.FindStringIndex(field.text); m != nil && strings.Contains(field.text[:m[0]], ",") {
						t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, field.text)
					}
				}
			}
		}
	}
}
