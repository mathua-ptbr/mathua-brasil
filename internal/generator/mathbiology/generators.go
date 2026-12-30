// Package mathbiology generates concept-specific quantitative problems for the
// Mathematical Biology and Epidemiology domain. Every concept has three
// knowledge-point families (150 in total). Each problem asks for a numeric
// biological quantity, records every input operand in Facts and carries the
// model assumptions, units and limiting case used by the calculation.

package mathbiology

import (
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type bioGen struct {
	id    string
	label string
	kinds [3]string
	gen   func(kind string, kp int) generator.Problem
}

var waveConcepts = []bioGen{
	// bio.populations
	{id: "bio.pop.malthusian", label: "Exponential population growth and doubling time", kinds: [3]string{"pop_malthus_exp", "pop_malthus_doubling", "pop_malthus_discrete"}, gen: genPopulations},
	{id: "bio.pop.logistic", label: "Logistic growth and carrying capacity", kinds: [3]string{"pop_logistic_population", "pop_logistic_time_fraction", "pop_logistic_growth_rate"}, gen: genPopulations},
	{id: "bio.pop.allee_effect", label: "Allee effect and extinction thresholds", kinds: [3]string{"allee_total_growth", "allee_per_capita", "allee_max_growth_density"}, gen: genPopulations},
	{id: "bio.pop.harvesting_bifurc", label: "Harvesting, maximum sustainable yield and saddle-node tipping", kinds: [3]string{"harvest_msy", "harvest_surviving_eq", "harvest_msy_effort"}, gen: genPopulations},
	{id: "bio.pop.spruce_budworm", label: "Hysteresis and multistable ecological outbreaks", kinds: [3]string{"spruce_net_growth", "spruce_per_capita", "spruce_saturation"}, gen: genPopulations},
	{id: "bio.pop.discrete_maps", label: "Discrete-time Ricker and Beverton-Holt models", kinds: [3]string{"discrete_ricker_step", "discrete_beverton_holt_step", "discrete_ricker_multiplier"}, gen: genPopulations},
	{id: "bio.pop.logistic_chaos", label: "Period doubling and chaos in the discrete logistic map", kinds: [3]string{"chaos_logistic_step", "chaos_fixed_point", "chaos_second_iterate"}, gen: genPopulations},
	{id: "bio.pop.cobweb_stability", label: "Cobweb diagrams and multiplier stability for maps", kinds: [3]string{"cobweb_logistic_multiplier", "cobweb_linear_decay", "cobweb_map_excess"}, gen: genPopulations},
	{id: "bio.pop.leslie_matrices", label: "Age-structured Leslie matrix dynamics", kinds: [3]string{"leslie_next_total", "leslie_lambda", "leslie_stable_stage2"}, gen: genPopulations},
	{id: "bio.pop.perron_frobenius_bio", label: "Stable age distribution and net reproductive rate", kinds: [3]string{"pf_r0", "pf_generation_time", "pf_intrinsic_rate"}, gen: genPopulations},

	// bio.interacting
	{id: "bio.int.lv_predator_prey", label: "Lotka-Volterra predator-prey oscillations", kinds: [3]string{"lv_prey_equilibrium", "lv_predator_equilibrium", "lv_period"}, gen: genInteracting},
	{id: "bio.int.lv_competition", label: "Lotka-Volterra competition and competitive exclusion", kinds: [3]string{"lvcomp_isocline1", "lvcomp_coexist", "lvcomp_invasion"}, gen: genInteracting},
	{id: "bio.int.holling_responses", label: "Holling Type I, II and III functional responses", kinds: [3]string{"holling_type1", "holling_type2", "holling_type3"}, gen: genInteracting},
	{id: "bio.int.rosenzweig_macarthur", label: "Rosenzweig-MacArthur limit cycles and enrichment paradox", kinds: [3]string{"rm_prey_eq", "rm_pred_eq", "rm_hopf_K"}, gen: genInteracting},
	{id: "bio.int.mutualism", label: "Obligate and facultative mutualism dynamics", kinds: [3]string{"mutualism_growth1", "mutualism_coexist", "mutualism_beta_product"}, gen: genInteracting},
	{id: "bio.int.chemostat", label: "Chemostat microbial growth and Monod kinetics", kinds: [3]string{"chemostat_mu", "chemostat_residual_substrate", "chemostat_biomass"}, gen: genInteracting},
	{id: "bio.int.levins_metapop", label: "Levins metapopulation patch dynamics", kinds: [3]string{"levins_eq", "levins_empty", "levins_rate"}, gen: genInteracting},
	{id: "bio.int.habitat_destruction", label: "Habitat loss and extinction debt in metapopulations", kinds: [3]string{"hab_loss_eq", "hab_extinction_threshold", "hab_relaxation_time"}, gen: genInteracting},
	{id: "bio.int.community_matrix", label: "Community Jacobian matrix and local ecological stability", kinds: [3]string{"comm_trace", "comm_det", "comm_dominant_eig"}, gen: genInteracting},
	{id: "bio.int.may_complexity", label: "Food-web complexity and May's stability bound", kinds: [3]string{"may_complexity", "may_critical_sigma", "may_max_species"}, gen: genInteracting},

	// bio.epidemiology
	{id: "bio.epi.sir_model", label: "Kermack-McKendrick SIR epidemic model", kinds: [3]string{"sir_infections", "sir_net_dI", "sir_peak_susceptible"}, gen: genEpidemiology},
	{id: "bio.epi.r0_threshold", label: "Basic reproduction number and epidemic threshold", kinds: [3]string{"r0_basic", "r0_growth_rate", "r0_threshold_s"}, gen: genEpidemiology},
	{id: "bio.epi.final_size", label: "Epidemic peak and final-size relation", kinds: [3]string{"final_size_residual_s", "final_size_peak", "final_size_z"}, gen: genEpidemiology},
	{id: "bio.epi.herd_immunity", label: "Herd immunity and critical vaccination threshold", kinds: [3]string{"herd_threshold", "herd_vaccine_cov", "herd_effective_r"}, gen: genEpidemiology},
	{id: "bio.epi.sis_endemic", label: "SIS dynamics and endemic equilibria", kinds: [3]string{"sis_prevalence", "sis_infected_count", "sis_net_growth"}, gen: genEpidemiology},
	{id: "bio.epi.seir_latency", label: "SEIR latency and serial-interval dynamics", kinds: [3]string{"seir_serial_interval", "seir_latent_survival", "seir_beta_from_R0"}, gen: genEpidemiology},
	{id: "bio.epi.vital_dynamics", label: "SIR with births, deaths and damped endemic cycles", kinds: [3]string{"vital_R0", "vital_endemic_I", "vital_damping"}, gen: genEpidemiology},
	{id: "bio.epi.next_generation", label: "Structured populations and the next-generation matrix", kinds: [3]string{"ngm_spectral", "ngm_next_stage1", "ngm_two_type_R0"}, gen: genEpidemiology},
	{id: "bio.epi.vector_borne", label: "Ross-Macdonald vector-borne disease dynamics", kinds: [3]string{"vector_R0", "vector_capacity", "vector_critical_m"}, gen: genEpidemiology},
	{id: "bio.epi.stochastic_outbreaks", label: "Branching-process outbreaks and extinction probability", kinds: [3]string{"branching_extinct", "branching_no_offspring", "branching_exactly_k"}, gen: genEpidemiology},

	// bio.biochem_neuro
	{id: "bio.bn.mass_action", label: "Law of mass action in biochemical reaction networks", kinds: [3]string{"mass_action_rate", "mass_action_equil_B", "mass_action_second_order"}, gen: genBiochemNeuro},
	{id: "bio.bn.michaelis_menten", label: "Michaelis-Menten enzyme kinetics and QSSA", kinds: [3]string{"mm_velocity", "mm_substrate_fraction", "mm_km_from_velocity"}, gen: genBiochemNeuro},
	{id: "bio.bn.enzyme_inhibition", label: "Competitive and noncompetitive enzyme inhibition", kinds: [3]string{"inhib_competitive", "inhib_apparent_km", "inhib_noncompetitive"}, gen: genBiochemNeuro},
	{id: "bio.bn.hill_cooperativity", label: "Cooperative binding and the Hill function", kinds: [3]string{"hill_occupancy", "hill_half_fraction_S", "hill_sensitivity"}, gen: genBiochemNeuro},
	{id: "bio.bn.gene_toggle", label: "Genetic toggle switch and transcriptional bistability", kinds: [3]string{"toggle_production", "toggle_stability_slope", "toggle_critical_alpha"}, gen: genBiochemNeuro},
	{id: "bio.bn.repressilator", label: "Feedback delays and the genetic repressilator", kinds: [3]string{"repress_production", "repress_delay_threshold", "repress_hill_slope"}, gen: genBiochemNeuro},
	{id: "bio.bn.nernst_goldman", label: "Membrane potential, Nernst and Goldman equations", kinds: [3]string{"nernst_monovalent", "nernst_divalent", "goldman_two_ion"}, gen: genBiochemNeuro},
	{id: "bio.bn.hodgkin_huxley", label: "Hodgkin-Huxley conductance model of action potentials", kinds: [3]string{"hh_na_current", "hh_steady_state", "hh_time_constant"}, gen: genBiochemNeuro},
	{id: "bio.bn.fitzhugh_nagumo", label: "FitzHugh-Nagumo phase-plane excitability", kinds: [3]string{"fhn_vnull_w", "fhn_wnull_w", "fhn_trace"}, gen: genBiochemNeuro},
	{id: "bio.bn.integrate_fire", label: "Leaky integrate-and-fire neurons and firing rate", kinds: [3]string{"if_firing_rate", "if_charging", "if_refractory_rate"}, gen: genBiochemNeuro},

	// bio.spatial_evolution
	{id: "bio.se.fisher_kpp", label: "Fisher-KPP reaction-diffusion traveling waves", kinds: [3]string{"fisher_speed", "fisher_front_pos", "fisher_length"}, gen: genSpatialEvolution},
	{id: "bio.se.chemotaxis", label: "Keller-Segel chemotaxis and cellular aggregation", kinds: [3]string{"chemo_flux", "chemo_critical_mass", "chemo_peclet"}, gen: genSpatialEvolution},
	{id: "bio.se.turing_instability", label: "Two-species reaction-diffusion and Turing patterns", kinds: [3]string{"turing_margin", "turing_det_mode", "turing_critical_ratio"}, gen: genSpatialEvolution},
	{id: "bio.se.hardy_weinberg", label: "Hardy-Weinberg diploid genotype equilibrium", kinds: [3]string{"hw_heterozygote", "hw_allele_from_counts", "hw_expected_AA"}, gen: genSpatialEvolution},
	{id: "bio.se.natural_selection", label: "Haploid and diploid selection dynamics", kinds: [3]string{"sel_haploid", "sel_overdominance_eq", "sel_mean_fitness"}, gen: genSpatialEvolution},
	{id: "bio.se.mutation_selection", label: "Mutation-selection balance and quasispecies error threshold", kinds: [3]string{"mutsel_haploid_q", "mutsel_error_threshold", "mutsel_partial_dom"}, gen: genSpatialEvolution},
	{id: "bio.se.wright_fisher", label: "Wright-Fisher genetic drift and fixation probability", kinds: [3]string{"wf_fixation", "wf_heterozygosity", "wf_variance"}, gen: genSpatialEvolution},
	{id: "bio.se.coalescent", label: "Kingman coalescent and expected time to common ancestor", kinds: [3]string{"coal_first", "coal_tmrca", "coal_branch_length"}, gen: genSpatialEvolution},
	{id: "bio.se.replicator_dynamics", label: "Replicator equation for evolutionary games", kinds: [3]string{"repl_payoff_diff", "repl_equilibrium", "repl_growth"}, gen: genSpatialEvolution},
	{id: "bio.se.ess", label: "Evolutionarily stable strategies", kinds: [3]string{"ess_hawk_dove", "ess_invasion", "ess_mixed_general"}, gen: genSpatialEvolution},
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *bioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.gen(g.kinds[kp-1], kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

func emit(kind string, kp int, question, answer, explanation, unit, dimension, assumption, limiting string, inputs map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":             kind,
		"answer":           answer,
		"unit":             unit,
		"dimension":        dimension,
		"model_assumption": assumption,
		"limiting_case":    limiting,
	}
	for k, v := range inputs {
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

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		r = 0
	}
	return r
}

func round4(x float64) float64 {
	r := math.Round(x*10000) / 10000
	if math.Abs(r) < 0.00005 {
		r = 0
	}
	return r
}

func fmt2(x float64) string {
	return strconv.FormatFloat(round2(x), 'f', 2, 64)
}

func fmt4(x float64) string {
	return strconv.FormatFloat(round4(x), 'f', 4, 64)
}

func fmtClean(x float64) string {
	if math.Abs(x-math.Round(x)) < 1e-9 {
		return strconv.FormatInt(int64(math.Round(x)), 10)
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
}
