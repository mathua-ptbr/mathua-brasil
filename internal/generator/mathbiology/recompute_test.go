package mathbiology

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
	"bio.pop.malthusian",
	"bio.pop.logistic",
	"bio.pop.allee_effect",
	"bio.pop.harvesting_bifurc",
	"bio.pop.spruce_budworm",
	"bio.pop.discrete_maps",
	"bio.pop.logistic_chaos",
	"bio.pop.cobweb_stability",
	"bio.pop.leslie_matrices",
	"bio.pop.perron_frobenius_bio",
	"bio.int.lv_predator_prey",
	"bio.int.lv_competition",
	"bio.int.holling_responses",
	"bio.int.rosenzweig_macarthur",
	"bio.int.mutualism",
	"bio.int.chemostat",
	"bio.int.levins_metapop",
	"bio.int.habitat_destruction",
	"bio.int.community_matrix",
	"bio.int.may_complexity",
	"bio.epi.sir_model",
	"bio.epi.r0_threshold",
	"bio.epi.final_size",
	"bio.epi.herd_immunity",
	"bio.epi.sis_endemic",
	"bio.epi.seir_latency",
	"bio.epi.vital_dynamics",
	"bio.epi.next_generation",
	"bio.epi.vector_borne",
	"bio.epi.stochastic_outbreaks",
	"bio.bn.mass_action",
	"bio.bn.michaelis_menten",
	"bio.bn.enzyme_inhibition",
	"bio.bn.hill_cooperativity",
	"bio.bn.gene_toggle",
	"bio.bn.repressilator",
	"bio.bn.nernst_goldman",
	"bio.bn.hodgkin_huxley",
	"bio.bn.fitzhugh_nagumo",
	"bio.bn.integrate_fire",
	"bio.se.fisher_kpp",
	"bio.se.chemotaxis",
	"bio.se.turing_instability",
	"bio.se.hardy_weinberg",
	"bio.se.natural_selection",
	"bio.se.mutation_selection",
	"bio.se.wright_fisher",
	"bio.se.coalescent",
	"bio.se.replicator_dynamics",
	"bio.se.ess",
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

func refFinalSize(R0, s0 float64) float64 {
	// Independent bracketed bisection on the final-size equation z = s0(1-exp(-R0 z)).
	lo := 0.0
	hi := s0
	for i := 0; i < 220; i++ {
		mid := 0.5 * (lo + hi)
		resid := mid - s0*(1.0-math.Exp(-R0*mid))
		if resid > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return 0.5 * (lo + hi)
}

func recomputeIndependent(t *testing.T, facts map[string]string) (float64, int) {
	t.Helper()
	i := func(k string) int { return fInt(t, facts, k) }
	kind := facts["kind"]
	switch kind {
	// populations
	case "pop_malthus_exp":
		return float64(i("N0")) * math.Exp(float64(i("r"))/100.0*float64(i("t"))), 2
	case "pop_malthus_doubling":
		return 100.0 * math.Ln2 / float64(i("r")), 2
	case "pop_malthus_discrete":
		return float64(i("N0")) * math.Pow(1.0+float64(i("r"))/100.0, float64(i("t"))), 2
	case "pop_logistic_population":
		K, N0 := float64(i("K")), float64(i("N0"))
		return K / (1.0 + ((K-N0)/N0)*math.Exp(-float64(i("r"))*float64(i("t")))), 2
	case "pop_logistic_time_fraction":
		K, N0, f := float64(i("K")), float64(i("N0")), float64(i("f"))
		return math.Log(((K-N0)/N0)*(f/(100.0-f))) / float64(i("r")), 2
	case "pop_logistic_growth_rate":
		K, p := float64(i("K")), float64(i("p"))
		return float64(i("r")) * p * (1.0 - p/K), 2
	case "allee_total_growth":
		r, p, A, K := float64(i("r"))/100.0, float64(i("p")), float64(i("A")), float64(i("K"))
		return r * p * (p/A - 1.0) * (1.0 - p/K), 2
	case "allee_per_capita":
		r, p, A, K := float64(i("r"))/100.0, float64(i("p")), float64(i("A")), float64(i("K"))
		return r * (p/A - 1.0) * (1.0 - p/K), 2
	case "allee_max_growth_density":
		A, K := float64(i("A")), float64(i("K"))
		return (A + K + math.Sqrt(A*A-A*K+K*K)) / 3.0, 2
	case "harvest_msy":
		return float64(i("r")) / 100.0 * float64(i("K")) * 0.25, 2
	case "harvest_surviving_eq":
		return float64(i("K")) * 0.5 * (1.0 + math.Sqrt(1.0-float64(i("h"))/100.0)), 2
	case "harvest_msy_effort":
		return float64(i("r")) / float64(i("q")) * 0.5, 2
	case "spruce_net_growth":
		r, K, S, B, N := float64(i("r"))/100.0, float64(i("K")), float64(i("S")), float64(i("B")), float64(i("N"))
		return r*N*(1.0-N/K) - S*N*N/(B*B+N*N), 2
	case "spruce_per_capita":
		r, K, S, B, N := float64(i("r"))/100.0, float64(i("K")), float64(i("S")), float64(i("B")), float64(i("N"))
		return r*(1.0-N/K) - S*N/(B*B+N*N), 2
	case "spruce_saturation":
		B, N := float64(i("B")), float64(i("N"))
		return 100.0 * N * N / (B*B + N*N), 2
	case "discrete_ricker_step":
		K, N0, r := float64(i("K")), float64(i("N0")), float64(i("r"))
		return N0 * math.Exp(r/100.0*(1.0-N0/K)), 2
	case "discrete_beverton_holt_step":
		K, N0, R := float64(i("K")), float64(i("N0")), float64(i("R"))
		return R * N0 / (1.0 + (R-1.0)*N0/K), 2
	case "discrete_ricker_multiplier":
		return 1.0 - float64(i("r"))/100.0, 2
	case "chaos_logistic_step":
		r, x := float64(i("r4"))/100.0, float64(i("x"))/100.0
		return r * x * (1.0 - x), 4
	case "chaos_fixed_point":
		return 1.0 - 100.0/float64(i("r4")), 4
	case "chaos_second_iterate":
		r, x := float64(i("r4"))/100.0, float64(i("x"))/100.0
		x1 := r * x * (1.0 - x)
		return r * x1 * (1.0 - x1), 4
	case "cobweb_logistic_multiplier":
		r := float64(i("r4")) / 100.0
		return math.Pow(math.Abs(2.0-r), float64(i("n"))), 4
	case "cobweb_linear_decay":
		return 100.0 * math.Pow(float64(i("a"))/100.0, float64(i("n"))), 2
	case "cobweb_map_excess":
		r, x := float64(i("r4"))/100.0, float64(i("x"))/100.0
		return r*x*(1.0-x) - x, 4
	case "leslie_next_total":
		f1, f2, s := float64(i("f1")), float64(i("f2")), float64(i("s"))/100.0
		N1, N2 := float64(i("N1")), float64(i("N2"))
		return f1*N1 + f2*N2 + s*N1, 2
	case "leslie_lambda":
		f1, f2, s := float64(i("f1")), float64(i("f2")), float64(i("s"))/100.0
		return (f1 + math.Sqrt(f1*f1+4.0*f2*s)) / 2.0, 2
	case "leslie_stable_stage2":
		f1, f2, s := float64(i("f1")), float64(i("f2")), float64(i("s"))/100.0
		lambda := (f1 + math.Sqrt(f1*f1+4.0*f2*s)) / 2.0
		return 100.0 * s / (s + lambda), 2
	case "pf_r0":
		return float64(i("f1")) + float64(i("s"))/100.0*float64(i("f2")), 2
	case "pf_generation_time":
		f1, f2, s := float64(i("f1")), float64(i("f2")), float64(i("s"))/100.0
		return (f1 + 2.0*s*f2) / (f1 + s*f2), 2
	case "pf_intrinsic_rate":
		f1, f2, s := float64(i("f1")), float64(i("f2")), float64(i("s"))/100.0
		lambda := (f1 + math.Sqrt(f1*f1+4.0*f2*s)) / 2.0
		return math.Log(lambda), 4

	// interacting
	case "lv_prey_equilibrium":
		return float64(i("m")) / float64(i("c")), 2
	case "lv_predator_equilibrium":
		return float64(i("r")) / float64(i("a")), 2
	case "lv_period":
		return 2.0 * math.Pi / math.Sqrt(float64(i("r"))*float64(i("m"))), 4
	case "lvcomp_isocline1":
		return float64(i("K1")) - float64(i("alpha"))/100.0*float64(i("N2")), 2
	case "lvcomp_coexist":
		K1, K2 := float64(i("K1")), float64(i("K2"))
		a12, a21 := float64(i("a12"))/100.0, float64(i("a21"))/100.0
		return (K1 - a12*K2) / (1.0 - a12*a21), 2
	case "lvcomp_invasion":
		return float64(i("r1")) * (1.0 - float64(i("a12"))/100.0*float64(i("K2"))/float64(i("K1"))), 2
	case "holling_type1":
		return float64(i("a")) * float64(i("R")), 2
	case "holling_type2":
		a, h, R := float64(i("a")), float64(i("h")), float64(i("R"))
		return a * R / (1.0 + a*h*R), 2
	case "holling_type3":
		a, h, R := float64(i("a")), float64(i("h")), float64(i("R"))
		return a * R * R / (1.0 + a*h*R*R), 2
	case "rm_prey_eq":
		a, h, m, e := float64(i("a")), float64(i("h")), float64(i("m")), float64(i("e"))
		return m / (a * (e - m*h)), 2
	case "rm_pred_eq":
		a, h, m, e := float64(i("a")), float64(i("h")), float64(i("m")), float64(i("e"))
		Nstar := m / (a * (e - m*h))
		r, K := float64(i("r")), float64(i("K"))
		return r * Nstar * (1.0 - Nstar/K) * e / m, 2
	case "rm_hopf_K":
		a, h, m, e := float64(i("a")), float64(i("h")), float64(i("m")), float64(i("e"))
		nstar := m / (a * (e - m*h))
		return 2.0*nstar + 1.0/(a*h), 2
	case "mutualism_growth1":
		r1, K1, b12, N1, N2 := float64(i("r1")), float64(i("K1")), float64(i("b12"))/100.0, float64(i("N1")), float64(i("N2"))
		return r1 * (1.0 - N1/K1 + b12*N2/K1), 2
	case "mutualism_coexist":
		K1, K2 := float64(i("K1")), float64(i("K2"))
		b12, b21 := float64(i("b12"))/100.0, float64(i("b21"))/100.0
		return (K1 + b12*K2) / (1.0 - b12*b21), 2
	case "mutualism_beta_product":
		return float64(i("b12")) * float64(i("b21")) / 10000.0, 4
	case "chemostat_mu":
		return float64(i("muMax")) / 100.0 * float64(i("S")) / (float64(i("Ks")) + float64(i("S"))), 4
	case "chemostat_residual_substrate":
		return float64(i("D")) * float64(i("Ks")) / float64(i("muMax")-i("D")), 2
	case "chemostat_biomass":
		mu, D, Ks := float64(i("muMax")), float64(i("D")), float64(i("Ks"))
		Sstar := D * Ks / (mu - D)
		return float64(i("Y")) / 100.0 * (float64(i("S0")) - Sstar), 2
	case "levins_eq":
		return 100.0 * (1.0 - float64(i("e"))/float64(i("c"))), 2
	case "levins_empty":
		return 100.0 * float64(i("e")) / float64(i("c")), 2
	case "levins_rate":
		c, e, p := float64(i("c"))/100.0, float64(i("e"))/100.0, float64(i("p"))/100.0
		return c*p*(1.0-p) - e*p, 4
	case "hab_loss_eq":
		return 100.0 * (1.0 - float64(i("h"))/100.0 - float64(i("e"))/float64(i("c"))), 2
	case "hab_extinction_threshold":
		return 100.0 * (1.0 - float64(i("e"))/float64(i("c"))), 2
	case "hab_relaxation_time":
		ps := 1.0 - float64(i("h"))/100.0 - float64(i("e"))/float64(i("c"))
		return 1.0 / (float64(i("c")) * ps), 2
	case "comm_trace":
		return -float64(i("a") + i("d")), 2
	case "comm_det":
		return float64(i("a")*i("d") - i("b")*i("c")), 2
	case "comm_dominant_eig":
		a, d, b, c := float64(i("a")), float64(i("d")), float64(i("b")), float64(i("c"))
		return (-(a + d) + math.Sqrt((a-d)*(a-d)+4.0*b*c)) / 2.0, 2
	case "may_complexity":
		return float64(i("sigma")) / 100.0 * math.Sqrt(float64(i("S"))*float64(i("C"))/100.0), 4
	case "may_critical_sigma":
		return 1.0 / math.Sqrt(float64(i("S"))*float64(i("C"))/100.0), 4
	case "may_max_species":
		return 1e6 / float64(i("sigma")*i("sigma")*i("C")), 2

	// epidemiology
	case "sir_infections":
		return float64(i("beta")) / 100.0 * float64(i("S")) * float64(i("I")) / float64(i("N")), 2
	case "sir_net_dI":
		beta, gamma := float64(i("beta"))/100.0, float64(i("gamma"))/100.0
		S, I, N := float64(i("S")), float64(i("I")), float64(i("N"))
		return beta*S*I/N - gamma*I, 2
	case "sir_peak_susceptible":
		return 100.0 * float64(i("gamma")) / float64(i("beta")), 2
	case "r0_basic":
		return float64(i("beta")) / float64(i("gamma")), 2
	case "r0_growth_rate":
		return float64(i("beta")-i("gamma")) / 100.0, 4
	case "r0_threshold_s":
		return 100.0 * float64(i("gamma")) / float64(i("beta")), 2
	case "final_size_residual_s":
		return 100.0 * math.Exp(-float64(i("R0"))/100.0*float64(i("z"))/100.0), 2
	case "final_size_peak":
		R0, s0 := float64(i("R0"))/100.0, float64(i("s0"))/100.0
		return 100.0 * (s0 - 1.0/R0 - (1.0/R0)*math.Log(R0*s0)), 2
	case "final_size_z":
		R0, s0 := float64(i("R0"))/100.0, float64(i("s0"))/100.0
		return 100.0 * refFinalSize(R0, s0), 2
	case "herd_threshold":
		return 100.0 - 10000.0/float64(i("R0")), 2
	case "herd_vaccine_cov":
		return 10000.0 * float64(i("R0")-100) / (float64(i("R0")) * float64(i("eff"))), 2
	case "herd_effective_r":
		R0 := float64(i("R0")) / 100.0
		return R0 * (1.0 - float64(i("eff"))/100.0*float64(i("cov"))/100.0), 2
	case "sis_prevalence":
		return 100.0 * (1.0 - float64(i("gamma"))/float64(i("beta"))), 2
	case "sis_infected_count":
		return float64(i("N")) * (1.0 - float64(i("gamma"))/float64(i("beta"))), 2
	case "sis_net_growth":
		beta, gamma := float64(i("beta"))/100.0, float64(i("gamma"))/100.0
		I, N := float64(i("I")), float64(i("N"))
		return beta*I*(1.0-I/N) - gamma*I, 2
	case "seir_serial_interval":
		return 100.0/float64(i("sigma")) + 100.0/float64(i("gamma")), 2
	case "seir_latent_survival":
		return 100.0 * math.Exp(-float64(i("sigma"))/100.0*float64(i("t"))), 2
	case "seir_beta_from_R0":
		return float64(i("R0") * i("gamma")), 2
	case "vital_R0":
		return float64(i("beta")) / float64(i("gamma")+i("mu")), 2
	case "vital_endemic_I":
		beta, gamma, mu := float64(i("beta")), float64(i("gamma")), float64(i("mu"))
		R0 := beta / (gamma + mu)
		return 100.0 * (mu / beta) * (R0 - 1.0), 2
	case "vital_damping":
		beta, gamma, mu := float64(i("beta")), float64(i("gamma")), float64(i("mu"))
		R0 := beta / (gamma + mu)
		return (mu / 100.0) * R0 / 2.0, 4
	case "ngm_spectral":
		k11, k12, k21 := float64(i("k11")), float64(i("k12")), float64(i("k21"))
		return (k11 + math.Sqrt(k11*k11+4.0*k12*k21)) / 2.0, 2
	case "ngm_next_stage1":
		return float64(i("k11")*i("I1") + i("k12")*i("I2")), 2
	case "ngm_two_type_R0":
		return math.Sqrt(float64(i("k12")) * float64(i("k21"))), 2
	case "vector_R0":
		m, a := float64(i("m")), float64(i("a"))
		b, c := float64(i("b"))/100.0, float64(i("c"))/100.0
		mu, r := float64(i("mu"))/100.0, float64(i("r"))/100.0
		tau := float64(i("tau"))
		return math.Sqrt(m * a * a * b * c * math.Exp(-mu*tau) / (r * mu)), 2
	case "vector_capacity":
		m, a := float64(i("m")), float64(i("a"))
		b, c := float64(i("b"))/100.0, float64(i("c"))/100.0
		mu := float64(i("mu")) / 100.0
		tau := float64(i("tau"))
		return m * a * a * b * c * math.Exp(-mu*tau) / mu, 4
	case "vector_critical_m":
		a := float64(i("a"))
		b, c := float64(i("b")), float64(i("c"))
		mu, r := float64(i("mu")), float64(i("r"))
		tau := float64(i("tau"))
		return r * mu / (a * a * b * c * math.Exp(-mu/100.0*tau)), 2
	case "branching_extinct":
		return 10000.0 / float64(i("R0")), 2
	case "branching_no_offspring":
		return 10000.0 / float64(100+i("R0")), 2
	case "branching_exactly_k":
		R0 := float64(i("R0")) / 100.0
		p0 := 1.0 / (1.0 + R0)
		return 100.0 * p0 * math.Pow(R0*p0, float64(i("k"))), 2

	// biochem and neuro
	case "mass_action_rate":
		return float64(i("k") * i("A") * i("B")), 2
	case "mass_action_equil_B":
		k1, k2, A0 := float64(i("k1")), float64(i("k2")), float64(i("A0"))
		return k1 * A0 / (k1 + k2), 2
	case "mass_action_second_order":
		k := float64(i("k")) / 100.0
		A0, t := float64(i("A0")), float64(i("t"))
		return A0 / (1.0 + k*A0*t), 4
	case "mm_velocity":
		return float64(i("Vmax")) * float64(i("S")) / float64(i("Km")+i("S")), 2
	case "mm_substrate_fraction":
		return float64(i("Km")) * float64(i("f")) / float64(100-i("f")), 2
	case "mm_km_from_velocity":
		return float64(i("S")) * float64(i("Vmax")-i("v")) / float64(i("v")), 2
	case "inhib_competitive":
		Vmax, Km, S, I, Ki := float64(i("Vmax")), float64(i("Km")), float64(i("S")), float64(i("I")), float64(i("Ki"))
		return Vmax * S / (Km*(1.0+I/Ki) + S), 2
	case "inhib_apparent_km":
		return float64(i("Km")) * (1.0 + float64(i("I"))/float64(i("Ki"))), 2
	case "inhib_noncompetitive":
		Vmax, Km, S, I, Ki := float64(i("Vmax")), float64(i("Km")), float64(i("S")), float64(i("I")), float64(i("Ki"))
		return Vmax * S / ((1.0 + I/Ki) * (Km + S)), 2
	case "hill_occupancy":
		S, Kd, n := float64(i("S")), float64(i("Kd")), float64(i("n"))
		sn, kn := math.Pow(S, n), math.Pow(Kd, n)
		return 100.0 * sn / (kn + sn), 2
	case "hill_half_fraction_S":
		Kd, f, n := float64(i("Kd")), float64(i("f")), float64(i("n"))
		return Kd * math.Pow(f/(100.0-f), 1.0/n), 2
	case "hill_sensitivity":
		S, Kd, n := float64(i("S")), float64(i("Kd")), float64(i("n"))
		theta := math.Pow(S, n) / (math.Pow(Kd, n) + math.Pow(S, n))
		return n * (1.0 - theta), 2
	case "toggle_production":
		alpha, K, n, m := float64(i("alpha")), float64(i("K")), float64(i("n")), float64(i("m"))
		return alpha / (1.0 + math.Pow(m/K, n)), 2
	case "toggle_stability_slope":
		m, K, n := float64(i("m")), float64(i("K")), float64(i("n"))
		x := m / K
		xn := math.Pow(x, n)
		return n * xn / (1.0 + xn), 4
	case "toggle_critical_alpha":
		delta, K, n := float64(i("delta")), float64(i("K")), float64(i("n"))
		ac := (n / (n - 1.0)) * math.Pow(1.0/(n-1.0), 1.0/n)
		return ac * delta * K, 2
	case "repress_production":
		alpha, K, n, m := float64(i("alpha")), float64(i("K")), float64(i("n")), float64(i("m"))
		return alpha / (1.0 + math.Pow(m/K, n)), 2
	case "repress_delay_threshold":
		g, delta := float64(i("g")), float64(i("delta"))
		return math.Acos(-delta/g) / math.Sqrt(g*g-delta*delta), 4
	case "repress_hill_slope":
		alpha, K, n := float64(i("alpha")), float64(i("K")), float64(i("n"))
		return alpha * n / (4.0 * K), 2
	case "nernst_monovalent":
		return rtfMillivolt * math.Log(float64(i("out"))/float64(i("in"))), 2
	case "nernst_divalent":
		return rtfMillivolt / 2.0 * math.Log(float64(i("out"))/float64(i("in"))), 2
	case "goldman_two_ion":
		PNa, PK := float64(i("PNa")), float64(i("PK"))
		num := PNa*float64(i("Nao")) + PK*float64(i("Ko"))
		den := PNa*float64(i("Nai")) + PK*float64(i("Ki"))
		return rtfMillivolt * math.Log(num/den), 2
	case "hh_na_current":
		m := float64(i("m")) / 100.0
		return float64(i("gmax")) * m * m * m * float64(i("V")-i("E")), 2
	case "hh_steady_state":
		return 100.0 * float64(i("alpha")) / float64(i("alpha")+i("beta")), 2
	case "hh_time_constant":
		return 1000.0 / float64(i("alpha")+i("beta")), 2
	case "fhn_vnull_w":
		v, I := float64(i("v10"))/10.0, float64(i("i10"))/10.0
		return v - v*v*v/3.0 + I, 4
	case "fhn_wnull_w":
		return float64(i("v10")+i("a10")) / float64(i("b10")), 4
	case "fhn_trace":
		v := float64(i("v10")) / 10.0
		return 1.0 - v*v - float64(i("eps"))/100.0*float64(i("b")), 4
	case "if_firing_rate":
		tau, Vin, Vth := float64(i("tau")), float64(i("Vin")), float64(i("Vth"))
		return 1000.0 / (tau * math.Log(Vin/(Vin-Vth))), 2
	case "if_charging":
		return float64(i("Vinf")) * (1.0 - math.Exp(-float64(i("t"))/float64(i("tau")))), 2
	case "if_refractory_rate":
		tau, Vin, Vth, tref := float64(i("tau")), float64(i("Vin")), float64(i("Vth")), float64(i("tref"))
		return 1000.0 / (tau*math.Log(Vin/(Vin-Vth)) + tref), 2

	// spatial and evolutionary
	case "fisher_speed":
		return 2.0 * math.Sqrt(float64(i("D"))*float64(i("r"))/100.0), 2
	case "fisher_front_pos":
		c := 2.0 * math.Sqrt(float64(i("D"))*float64(i("r"))/100.0)
		return c * float64(i("t")), 2
	case "fisher_length":
		return math.Sqrt(float64(i("D")) / (float64(i("r")) / 100.0)), 2
	case "chemo_flux":
		return float64(i("chi") * i("rho") * i("grad")), 2
	case "chemo_critical_mass":
		return 8.0 * math.Pi * float64(i("D")) / float64(i("chi")), 2
	case "chemo_peclet":
		return float64(i("chi")*i("rho")*i("L")) / float64(i("D")), 2
	case "turing_margin":
		a, d, b, c := float64(i("a")), float64(i("d")), float64(i("b")), float64(i("c"))
		Du, Dv := float64(i("Du")), float64(i("Dv"))
		return a*Dv - d*Du - 2.0*math.Sqrt(Du*Dv*(b*c-a*d)), 2
	case "turing_det_mode":
		a, d, b, c := float64(i("a")), float64(i("d")), float64(i("b")), float64(i("c"))
		Du, Dv, k := float64(i("Du")), float64(i("Dv")), float64(i("k"))
		return (a-Du*k*k)*(-d-Dv*k*k) + b*c, 2
	case "turing_critical_ratio":
		a, d, b, c := float64(i("a")), float64(i("d")), float64(i("b")), float64(i("c"))
		det := b*c - a*d
		s := (math.Sqrt(det) + math.Sqrt(det+a*d)) / a
		return s * s, 2
	case "hw_heterozygote":
		p := float64(i("p")) / 1000.0
		return 100.0 * 2.0 * p * (1.0 - p), 2
	case "hw_allele_from_counts":
		nAA, nAa, nBB := float64(i("nAA")), float64(i("nAa")), float64(i("nBB"))
		return 100.0 * (2.0*nAA + nAa) / (2.0 * (nAA + nAa + nBB)), 2
	case "hw_expected_AA":
		p, N := float64(i("p"))/1000.0, float64(i("N"))
		return N * p * p, 2
	case "sel_haploid":
		p, w1, w2 := float64(i("p"))/1000.0, float64(i("w1"))/10.0, float64(i("w2"))/10.0
		return 100.0 * p * w1 / (p*w1 + (1.0-p)*w2), 2
	case "sel_overdominance_eq":
		return 100.0 * float64(i("t")) / float64(i("s")+i("t")), 2
	case "sel_mean_fitness":
		p, s, t := float64(i("p"))/1000.0, float64(i("s"))/100.0, float64(i("t"))/100.0
		return p*p*(1.0-s) + 2.0*p*(1.0-p) + (1.0-p)*(1.0-p)*(1.0-t), 4
	case "mutsel_haploid_q":
		return 100.0 * float64(i("muE5")) / float64(i("s")), 2
	case "mutsel_error_threshold":
		return 1000.0 * math.Log(float64(i("sigma"))) / float64(i("L")), 2
	case "mutsel_partial_dom":
		return 10000.0 * float64(i("muE5")) / (float64(i("h")) * float64(i("s"))), 2
	case "wf_fixation":
		return 100.0 * float64(i("i")) / float64(2*i("N")), 2
	case "wf_heterozygosity":
		return float64(i("H0")) * math.Pow(1.0-1.0/(2.0*float64(i("N"))), float64(i("t"))), 2
	case "wf_variance":
		p, N := float64(i("p"))/1000.0, float64(i("N"))
		return 10000.0 * p * (1.0 - p) / (2.0 * N), 2
	case "coal_first":
		return 4.0 * float64(i("N")) / float64(i("n")*(i("n")-1)), 2
	case "coal_tmrca":
		return 4.0 * float64(i("N")) * float64(i("n")-1) / float64(i("n")), 2
	case "coal_branch_length":
		h := 0.0
		for k := 1; k <= i("n")-1; k++ {
			h += 1.0 / float64(k)
		}
		return 4.0 * float64(i("N")) * h, 2
	case "repl_payoff_diff":
		a, b, c, d := float64(i("a")), float64(i("b")), float64(i("c")), float64(i("d"))
		x := float64(i("x")) / 100.0
		return (a-b-c+d)*x + (b - d), 2
	case "repl_equilibrium":
		a, b, c, d := float64(i("a")), float64(i("b")), float64(i("c")), float64(i("d"))
		return 100.0 * (d - b) / (a - b - c + d), 2
	case "repl_growth":
		a, b, c, d := float64(i("a")), float64(i("b")), float64(i("c")), float64(i("d"))
		x := float64(i("x")) / 100.0
		diff := (a-b-c+d)*x + (b - d)
		return x * (1.0 - x) * diff, 2
	case "ess_hawk_dove":
		return 100.0 * float64(i("V")) / float64(i("C")), 2
	case "ess_invasion":
		return float64(i("c") - i("a")), 2
	case "ess_mixed_general":
		a, b, c, d := float64(i("a")), float64(i("b")), float64(i("c")), float64(i("d"))
		return 100.0 * (d - b) / (a - b - c + d), 2
	}
	t.Fatalf("unknown kind %q", kind)
	return 0, 0
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "dimension": true, "model_assumption": true, "limiting_case": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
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
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				seenKinds[p.Facts["kind"]] = true
				want, decimals := recomputeIndependent(t, p.Facts)
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite answer %q", id, kp, p.Answer)
				}
				tol := 0.0050001
				if decimals == 4 {
					tol = 0.0000501
				}
				if math.Abs(av-want) > tol {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %.8f (facts %v, q %q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q not in question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestBiologyInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	defer router.Close()
	requiredMeta := []string{"unit", "dimension", "model_assumption", "limiting_case"}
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
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite answer %q", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				switch kind {
				case "pop_logistic_population", "pop_logistic_time_fraction", "pop_logistic_growth_rate":
					if av < 0 {
						t.Fatalf("%s (%s): negative logistic quantity %v", id, kind, av)
					}
				case "harvest_msy", "harvest_surviving_eq", "harvest_msy_effort":
					if av <= 0 {
						t.Fatalf("%s (%s): yield or equilibrium must be positive, got %v", id, kind, av)
					}
				case "levins_eq", "levins_empty", "levins_rate":
					if kind != "levins_rate" && (av < 0 || av > 100) {
						t.Fatalf("%s (%s): percent occupancy outside [0,100]: %v", id, kind, av)
					}
				case "r0_basic", "ngm_spectral", "ngm_two_type_R0", "may_complexity":
					if av <= 0 {
						t.Fatalf("%s (%s): positive reproduction or complexity quantity expected, got %v", id, kind, av)
					}
				case "herd_threshold", "herd_vaccine_cov", "sir_peak_susceptible", "r0_threshold_s":
					if av < 0 || av > 100 {
						t.Fatalf("%s (%s): percent threshold outside [0,100]: %v", id, kind, av)
					}
				case "hw_heterozygote", "hw_allele_from_counts":
					if av < 0 || av > 100 {
						t.Fatalf("%s (%s): genotype percentage outside [0,100]: %v", id, kind, av)
					}
				case "ess_hawk_dove", "ess_mixed_general", "sel_overdominance_eq", "repl_equilibrium":
					if av <= 0 || av >= 100 {
						t.Fatalf("%s (%s): interior equilibrium percent outside (0,100): %v", id, kind, av)
					}
				case "coal_first", "coal_tmrca", "coal_branch_length":
					if av <= 0 {
						t.Fatalf("%s (%s): coalescent time must be positive, got %v", id, kind, av)
					}
				case "fisher_speed", "fisher_front_pos", "fisher_length":
					if av <= 0 {
						t.Fatalf("%s (%s): Fisher wave quantity must be positive, got %v", id, kind, av)
					}
				case "vector_capacity":
					if av <= 0 {
						t.Fatalf("%s (%s): vectorial capacity must be positive, got %v", id, kind, av)
					}
				case "branching_extinct", "branching_no_offspring", "branching_exactly_k":
					if av < 0 || av > 100 {
						t.Fatalf("%s (%s): probability percent outside [0,100]: %v", id, kind, av)
					}
				}
				res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !res.Correct {
					t.Fatalf("%s kp%d: grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: grader accepted empty string", id, kp)
				}
				wrong := fmt.Sprintf("%.2f", av+13.75)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d: grader accepted wrong answer %q for %q", id, kp, wrong, p.Answer)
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
	defer router.Close()
	eval := quality.NewEvaluator(quality.Options{
		Grade: func(gt, expected, user string) grader.Result {
			return router.Grade(grader.GradingType(gt), expected, user)
		},
	})
	labels := map[string]string{}
	for _, wc := range waveConcepts {
		labels[wc.id] = wc.label
	}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: quality-gated GenerateContext failed: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					QuestionID:   fmt.Sprintf("%s:kp%d:%d", id, kp, draw),
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "math_biology",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality disposition=%s findings=%v (Q=%q A=%q ex=%q)",
						id, kp, res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
	for i, id := range waveIDs {
		var qs [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(7000 + i))
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			qs[kp-1] = p.Question
		}
		if qs[0] == qs[1] || qs[1] == qs[2] || qs[0] == qs[2] {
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
		minSeen := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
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
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	emojiRE := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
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
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
					}
					if emojiRE.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji in %q", id, kp, field.name, field.text)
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
						shapes := []*regexp.Regexp{proseBraced, proseCommand, proseEmphasis}
						if field.name == "question" {
							shapes = append(shapes, proseScript)
						}
						for _, re := range shapes {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw prose LaTeX %q in %q", id, kp, field.name, hit, r.Content)
							}
						}
					}
				}
			}
		}
	}
}
