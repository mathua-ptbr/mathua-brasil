// Package actuarialmath generates concept-specific actuarial mathematics problems for
// all 50 concepts (150 knowledge-point families) in the Actuarial Mathematics domain.
// Every family computes a numeric actuarial quantity and records its operands and answer in Facts.

package actuarialmath

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type waveGen struct {
	id    string
	label string
	kinds [3]string
}

var waveConcepts = []waveGen{
	{id: "act.surv.future_lifetime", label: "Future lifetime random variable and survival probabilities", kinds: [3]string{"surv_future_tp", "surv_future_fail", "surv_future_ex"}},
	{id: "act.surv.force_mortality", label: "Force of mortality and hazard integration", kinds: [3]string{"force_mu", "force_survival_interval", "force_from_tp"}},
	{id: "act.surv.curtate_lifetime", label: "Curtate future lifetime and life expectancy", kinds: [3]string{"curtate_pmf", "curtate_temp_ex", "curtate_var"}},
	{id: "act.surv.life_tables", label: "Life tables and radix survivorship counts", kinds: [3]string{"life_table_qx", "life_table_deferred", "life_table_mx"}},
	{id: "act.surv.fractional_udd", label: "Uniform distribution of deaths fractional-age assumption", kinds: [3]string{"udd_sp", "udd_death_interval", "udd_mu"}},
	{id: "act.surv.constant_force", label: "Constant force and Balducci fractional-age assumptions", kinds: [3]string{"cf_mu_from_q", "cf_tp", "balducci_sp"}},
	{id: "act.surv.gompertz_makeham", label: "Gompertz and Makeham mortality laws", kinds: [3]string{"gm_gompertz", "gm_makeham", "gm_survive"}},
	{id: "act.surv.select_ultimate", label: "Select-and-ultimate mortality tables", kinds: [3]string{"select_q_duration", "select_two_year_survival", "select_ultimate_survival"}},
	{id: "act.surv.central_death_rate", label: "Central death rate and exposure estimation", kinds: [3]string{"cdr_from_exposure", "cdr_udd_from_q", "cdr_se"}},
	{id: "act.surv.de_moivre_weibull", label: "De Moivre and Weibull survival models", kinds: [3]string{"dm_tp", "dm_mu_frac", "weibull_surv"}},
	{id: "act.lc.whole_life_ins", label: "Whole-life insurance present value", kinds: [3]string{"wl_ax_geom", "wl_ax_identity", "wl_benefit_pv"}},
	{id: "act.lc.term_endowment", label: "Term, pure endowment and endowment insurances", kinds: [3]string{"te_term", "te_pure", "te_endow"}},
	{id: "act.lc.ins_variance", label: "Variance of insurance present value and rule of moments", kinds: [3]string{"var_wl_second_moment", "var_wl_variance", "var_term_benefit"}},
	{id: "act.lc.life_annuities_due", label: "Life annuities-due and annuities-immediate", kinds: [3]string{"ann_due_whole", "ann_imm_whole", "ann_due_temp"}},
	{id: "act.lc.annuity_insurance_rel", label: "Annuity-insurance identity and continuous annuities", kinds: [3]string{"rel_discrete_A_from_a", "rel_continuous_A_from_a", "rel_a_from_A"}},
	{id: "act.lc.mthly_payments", label: "Monthly and m-thly payable annuities and Woolhouse", kinds: [3]string{"mth_d_factor", "mth_annuity_udd", "mth_woolhouse"}},
	{id: "act.lc.varying_benefits", label: "Increasing and decreasing insurances and annuities", kinds: [3]string{"inc_insurance", "inc_annuity_due", "dec_term_insurance"}},
	{id: "act.lc.joint_life", label: "Joint-life and last-survivor statuses", kinds: [3]string{"joint_survival_t", "joint_annuity_due", "last_survivor_insurance"}},
	{id: "act.lc.reversionary_contingent", label: "Reversionary annuities and contingent insurances", kinds: [3]string{"rev_annuity", "contingent_ins", "contingent_event_prob"}},
	{id: "act.lc.multiple_decrement", label: "Multiple-decrement models and associated single decrements", kinds: [3]string{"md_multi_prob", "md_associated", "md_term_epv"}},
	{id: "act.pr.equivalence_principle", label: "Equivalence principle and net level premiums", kinds: [3]string{"eq_whole_premium", "eq_term_premium", "eq_limited_premium"}},
	{id: "act.pr.loss_at_issue", label: "Future loss-at-issue random variable", kinds: [3]string{"loss_realized", "loss_expected", "loss_variance"}},
	{id: "act.pr.gross_premiums", label: "Gross premiums, expenses and profit loading", kinds: [3]string{"gross_premium_load", "gross_premium_profit", "gross_premium_term"}},
	{id: "act.pr.prospective_reserves", label: "Prospective policy values and net premium reserves", kinds: [3]string{"res_prospective_given_P", "res_prospective_term", "res_prospective_from_issue"}},
	{id: "act.pr.retrospective_reserves", label: "Retrospective reserves and equivalence equality", kinds: [3]string{"res_retro_components", "res_pure_endowment_factor", "res_accum_premium"}},
	{id: "act.pr.recursion_reserves", label: "Recursive reserve relations and net amount at risk", kinds: [3]string{"rec_forward", "rec_backward", "rec_mortality_charge"}},
	{id: "act.pr.thiele_de", label: "Thiele's differential equation for continuous reserves", kinds: [3]string{"thiele_derivative", "thiele_equilibrium", "thiele_solution"}},
	{id: "act.pr.hattendorff", label: "Hattendorff's theorem and annual loss orthogonality", kinds: [3]string{"hatt_two_year_var", "hatt_orthogonality_sum", "hatt_one_year_var"}},
	{id: "act.pr.markov_multistate", label: "Markov multi-state insurance models", kinds: [3]string{"markov_two_step", "markov_expected_duration", "markov_benefit_epv"}},
	{id: "act.pr.profit_testing", label: "Cash-flow profit testing and asset shares", kinds: [3]string{"profit_annual", "profit_pv_signature", "profit_asset_share"}},
	{id: "act.loss.frequency_severity", label: "Claim frequency and severity distributions", kinds: [3]string{"fs_expected_loss", "fs_variance_aggregate", "fs_excess_over_d"}},
	{id: "act.loss.individual_risk", label: "Individual risk model for fixed portfolios", kinds: [3]string{"ind_mean_homog", "ind_var_homog", "ind_two_class"}},
	{id: "act.loss.collective_risk", label: "Collective risk model and compound distributions", kinds: [3]string{"coll_variance_general", "coll_poisson_gamma_var", "coll_zero_prob"}},
	{id: "act.loss.compound_poisson", label: "Compound Poisson additivity and thinning", kinds: [3]string{"cp_sum_mean", "cp_sum_variance", "cp_thin_mean"}},
	{id: "act.loss.compound_negbin", label: "Poisson-gamma mixing and compound negative binomial", kinds: [3]string{"nb_freq_variance", "nb_aggregate_variance", "nb_zero_prob"}},
	{id: "act.loss.panjer_recursion", label: "Ab0 class and Panjer recursion for aggregate claims", kinds: [3]string{"panjer_poisson_P2", "panjer_nb_P2", "panjer_binomial_P2"}},
	{id: "act.loss.deductibles", label: "Ordinary and franchise deductibles and loss elimination", kinds: [3]string{"ded_ordinary_payment", "ded_franchise_payment", "ded_ler"}},
	{id: "act.loss.policy_limits", label: "Policy limits, coinsurance and limited expected value", kinds: [3]string{"limit_lev", "limit_ded_limit", "limit_coinsurance"}},
	{id: "act.loss.reinsurance_xl", label: "Quota-share and excess-of-loss reinsurance", kinds: [3]string{"re_quota_share", "re_xl_recovery", "re_quota_xl"}},
	{id: "act.loss.stop_loss", label: "Aggregate stop-loss reinsurance and heavy tails", kinds: [3]string{"sl_exp_recovery", "sl_lev_premium", "sl_two_point"}},
	{id: "act.cr.limited_fluctuation", label: "Limited fluctuation classical credibility", kinds: [3]string{"lf_full_credibility", "lf_partial_z", "lf_weighted_estimate"}},
	{id: "act.cr.bayesian_credibility", label: "Exact Bayesian credibility and conjugate priors", kinds: [3]string{"bayes_poisson_gamma_mean", "bayes_poisson_gamma_sd", "bayes_binomial_beta_mean"}},
	{id: "act.cr.buhlmann", label: "Buhlmann linear empirical Bayes credibility", kinds: [3]string{"buhl_z", "buhl_premium", "buhl_k_from_params"}},
	{id: "act.cr.buhlmann_straub", label: "Buhlmann-Straub exposure-weighted credibility", kinds: [3]string{"bs_z", "bs_estimate", "bs_aggregated_z"}},
	{id: "act.cr.cramer_lundberg", label: "Cramer-Lundberg classical surplus process", kinds: [3]string{"cl_premium_rate", "cl_expected_surplus", "cl_first_claim_surplus"}},
	{id: "act.cr.adjustment_coeff", label: "Net profit condition and Lundberg adjustment coefficient", kinds: [3]string{"ac_exponential_R", "ac_mgf_at_R", "ac_theta_target"}},
	{id: "act.cr.lundberg_ruin", label: "Lundberg inequality and exact exponential ruin", kinds: [3]string{"lr_lundberg_bound", "lr_exact_ruin", "lr_capital_target"}},
	{id: "act.cr.var", label: "Value-at-Risk quantile capital measure", kinds: [3]string{"var_normal", "var_exponential", "var_compound_poisson_approx"}},
	{id: "act.cr.tvar_es", label: "Tail Value-at-Risk and expected shortfall", kinds: [3]string{"tvar_normal", "tvar_exponential", "tvar_two_point"}},
	{id: "act.cr.coherent_risk", label: "Artzner axioms and coherent risk measures", kinds: [3]string{"coherent_shift_scale", "coherent_subadditivity", "coherent_convex_combo"}},
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		_ = reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return generateKind(g.kinds[kp-1], g.id, g.label, kp)
}

func generateKind(kind, conceptID, label string, kp int) generator.Problem {
	switch kind {
	case "surv_future_tp":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(15, 50)
		xS := strconv.Itoa(x)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		ansVal := float64(omega-x-t) / float64(omega-x)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("Under a De Moivre survival law with limiting age omega = %s, a life aged x = %s is observed for t = %s years. Compute the conditional probability of surviving those t years. Round to 4 decimal places.", omegaS, xS, tS)
		explanation := fmt.Sprintf("De Moivre survival is linear, so the conditional survival probability is (omega - x - t)/(omega - x). Substituting omega = %s, x = %s and t = %s gives %s.", omegaS, xS, tS, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"t":     tS,
		}
		return mk("surv_future_tp", conceptID, label, kp, question, ansStr, explanation, params)
	case "surv_future_fail":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(15, 50)
		xS := strconv.Itoa(x)
		t := limit(1, 8)
		tS := strconv.Itoa(t)
		u := limit(1, 8)
		uS := strconv.Itoa(u)
		alpha := limit(1, 3)
		alphaS := strconv.Itoa(alpha)
		ansVal := math.Pow(float64(omega-x-t)/float64(omega-x), float64(alpha)) - math.Pow(float64(omega-x-t-u)/float64(omega-x), float64(alpha))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A survival model has $S(y) = ((omega - y)/omega)^alpha$ for 0 <= y < omega, with omega = %s, alpha = %s and current age x = %s. Compute the probability that the life survives t = %s years and then dies within the following u = %s years. Round to 5 decimal places.", omegaS, alphaS, xS, tS, uS)
		explanation := fmt.Sprintf("The required deferred failure probability is S(x+t)/S(x) - S(x+t+u)/S(x). With omega = %s, x = %s, t = %s, u = %s and alpha = %s, the two survival ratios evaluate to give %s.", omegaS, xS, tS, uS, alphaS, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"t":     tS,
			"u":     uS,
			"alpha": alphaS,
		}
		return mk("surv_future_fail", conceptID, label, kp, question, ansStr, explanation, params)
	case "surv_future_ex":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(15, 50)
		xS := strconv.Itoa(x)
		alpha := limit(1, 5)
		alphaS := strconv.Itoa(alpha)
		ansVal := float64(omega-x) / float64(alpha+1)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("For a life aged x = %s with limiting age omega = %s and survival function proportional to $(omega - y)^alpha$ where alpha = %s, compute the complete expectation of future lifetime. Round to 2 decimal places.", xS, omegaS, alphaS)
		explanation := fmt.Sprintf("Integrating the survival function from age x to omega gives $E[T_x] = (omega - x)/(alpha + 1)$. With omega = %s, x = %s and alpha = %s, the complete expectation is %s years.", omegaS, xS, alphaS, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"alpha": alphaS,
		}
		return mk("surv_future_ex", conceptID, label, kp, question, ansStr, explanation, params)
	case "force_mu":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(10, 60)
		xS := strconv.Itoa(x)
		alpha := limit(1, 5)
		alphaS := strconv.Itoa(alpha)
		ansVal := float64(alpha) / float64(omega-x)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A survival function is $S(y) = ((omega - y)/omega)^alpha$ with omega = %s and alpha = %s. Compute the force of mortality at age x = %s. Round to 4 decimal places.", omegaS, alphaS, xS)
		explanation := fmt.Sprintf("Taking minus the logarithmic derivative of S gives mu(x) = alpha/(omega - x). Substituting omega = %s, x = %s and alpha = %s gives %s per year.", omegaS, xS, alphaS, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"alpha": alphaS,
		}
		return mk("force_mu", conceptID, label, kp, question, ansStr, explanation, params)
	case "force_survival_interval":
		aRaw := limit(5, 30)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		bRaw := limit(1, 10)
		bF := float64(bRaw) / 100000.0
		b := fmt.Sprintf("%.5f", bF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		t := limit(1, 20)
		tS := strconv.Itoa(t)
		ansVal := math.Exp(-(aF*float64(t) + bF*(float64(x)*float64(t)+float64(t*t)/2.0)))
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("The force of mortality at age y is mu(y) = a + b y with a = %s and b = %s, where a and b use per-year units. Compute the probability that a life aged x = %s survives t = %s years. Round to 4 decimal places.", a, b, xS, tS)
		explanation := fmt.Sprintf("The cumulative hazard from age x to age x + t is the integral of a + b y, which equals $a t + b (x t + t^2/2)$. With a = %s, b = %s, x = %s and t = %s, the survival probability is exp(-H) = %s.", a, b, xS, tS, ansStr)
		params := map[string]string{
			"a": a,
			"b": b,
			"x": xS,
			"t": tS,
		}
		return mk("force_survival_interval", conceptID, label, kp, question, ansStr, explanation, params)
	case "force_from_tp":
		pRaw := limit(500, 990)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		t := limit(1, 20)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := -math.Log(pF) / float64(t)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Under a constant force of mortality, a life aged x = %s has probability p = %s of surviving t = %s years. Compute the constant force of mortality. Round to 5 decimal places.", xS, p, tS)
		explanation := fmt.Sprintf("Constant force gives survival exp(-mu t), so mu = -ln(p)/t. With p = %s and t = %s, this yields %s per year.", p, tS, ansStr)
		params := map[string]string{
			"p": p,
			"t": tS,
			"x": xS,
		}
		return mk("force_from_tp", conceptID, label, kp, question, ansStr, explanation, params)
	case "curtate_pmf":
		pRaw := limit(500, 980)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		k := limit(0, 10)
		kS := strconv.Itoa(k)
		ansVal := math.Pow(pF, float64(k)) * (1.0 - pF)
		ansStr := roundFixed(ansVal, 6)
		question := fmt.Sprintf("For a life aged x = %s, the annual survival probability is p = %s and curtate future lifetime K counts completed years lived. Compute the probability that K equals k = %s. Round to 6 decimal places.", xS, p, kS)
		explanation := fmt.Sprintf("The curtate probability is $p^k (1 - p)$. With p = %s and k = %s, the probability is %s.", p, kS, ansStr)
		params := map[string]string{
			"p": p,
			"x": xS,
			"k": kS,
		}
		return mk("curtate_pmf", conceptID, label, kp, question, ansStr, explanation, params)
	case "curtate_temp_ex":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		n := limit(1, 25)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := pF * (1.0 - math.Pow(pF, float64(n))) / (1.0 - pF)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A life aged x = %s has constant annual survival probability p = %s. Compute the temporary curtate expectation of life over n = %s years, defined as the sum of k-year survival probabilities for k from 1 through n. Round to 4 decimal places.", xS, p, nS)
		explanation := fmt.Sprintf("Summing $p^k$ for k from 1 through n gives $p (1 - p^n)/(1 - p)$. With p = %s and n = %s, the temporary curtate expectation is %s years.", p, nS, ansStr)
		params := map[string]string{
			"p": p,
			"n": nS,
			"x": xS,
		}
		return mk("curtate_temp_ex", conceptID, label, kp, question, ansStr, explanation, params)
	case "curtate_var":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := pF / ((1.0 - pF) * (1.0 - pF))
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A life aged x = %s has constant annual survival probability p = %s, so the curtate future lifetime is geometric on the nonnegative integers. Compute its variance. Round to 4 decimal places.", xS, p)
		explanation := fmt.Sprintf("For a geometric curtate lifetime with annual survival p, the variance is $p/(1 - p)^2$. With p = %s, the variance is %s years squared.", p, ansStr)
		params := map[string]string{
			"p": p,
			"x": xS,
		}
		return mk("curtate_var", conceptID, label, kp, question, ansStr, explanation, params)
	case "life_table_qx":
		lx := limit(10000, 100000)
		lxS := strconv.Itoa(lx)
		dx := limit(100, 5000)
		dxS := strconv.Itoa(dx)
		x := limit(20, 80)
		xS := strconv.Itoa(x)
		ansVal := float64(dx) / float64(lx)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("In a life table at age x = %s, $l_x$ = %s survivors and $d_x$ = %s one-year deaths are recorded. Compute the one-year death probability $q_x$. Round to 4 decimal places.", xS, lxS, dxS)
		explanation := fmt.Sprintf("The life table relation is $q_x$ = $d_x$ / $l_x$. With $d_x$ = %s and $l_x$ = %s, the one-year death probability is %s.", dxS, lxS, ansStr)
		params := map[string]string{
			"lx": lxS,
			"dx": dxS,
			"x":  xS,
		}
		return mk("life_table_qx", conceptID, label, kp, question, ansStr, explanation, params)
	case "life_table_deferred":
		lx := limit(50000, 100000)
		lxS := strconv.Itoa(lx)
		lxt := limit(5000, lx-1000)
		lxtS := strconv.Itoa(lxt)
		lxtu := limit(1000, lxt-500)
		lxtuS := strconv.Itoa(lxtu)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		t := limit(1, 10)
		tS := strconv.Itoa(t)
		u := limit(1, 10)
		uS := strconv.Itoa(u)
		ansVal := float64(lxt-lxtu) / float64(lx)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("At age x = %s, $l_x$ = %s survivors are recorded. After t = %s years the count is $l_(x+t)$ = %s; after a further u = %s years it is $l_(x+t+u)$ = %s. Compute the probability that a life aged x dies between ages x + t and x + t + u. Round to 5 decimal places.", xS, lxS, tS, lxtS, uS, lxtuS)
		explanation := fmt.Sprintf("The probability of dying in the deferred interval is ($l_(x+t)$ - $l_(x+t+u)$)/$l_x$. With $l_(x+t)$ = %s, $l_(x+t+u)$ = %s and $l_x$ = %s, this equals %s.", lxtS, lxtuS, lxS, ansStr)
		params := map[string]string{
			"lx":   lxS,
			"lxt":  lxtS,
			"lxtu": lxtuS,
			"x":    xS,
			"t":    tS,
			"u":    uS,
		}
		return mk("life_table_deferred", conceptID, label, kp, question, ansStr, explanation, params)
	case "life_table_mx":
		lx := limit(10000, 100000)
		lxS := strconv.Itoa(lx)
		dx := limit(100, 5000)
		dxS := strconv.Itoa(dx)
		x := limit(20, 80)
		xS := strconv.Itoa(x)
		ansVal := float64(dx) / (float64(lx) - float64(dx)/2.0)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A life table at age x = %s has $l_x$ = %s survivors and $d_x$ = %s deaths during the year. Assuming uniform distribution of deaths, compute the central death rate $m_x$. Round to 5 decimal places.", xS, lxS, dxS)
		explanation := fmt.Sprintf("Under uniform distribution of deaths the average exposure is $l_x$ - $d_x$/2, so $m_x$ = $d_x$/($l_x$ - $d_x$/2). With $d_x$ = %s and $l_x$ = %s, the central death rate is %s.", dxS, lxS, ansStr)
		params := map[string]string{
			"lx": lxS,
			"dx": dxS,
			"x":  xS,
		}
		return mk("life_table_mx", conceptID, label, kp, question, ansStr, explanation, params)
	case "udd_sp":
		qRaw := limit(10, 500)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		sRaw := limit(1, 9)
		sF := float64(sRaw) / 10.0
		s := fmt.Sprintf("%.1f", sF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 - sF*qF
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A life aged x = %s has one-year death probability q = %s. Under the uniform distribution of deaths assumption, compute the probability of surviving s = %s years. Round to 4 decimal places.", xS, q, s)
		explanation := fmt.Sprintf("Under UDD the survival probability to fractional year s is 1 - s q. With s = %s and q = %s, this gives %s.", s, q, ansStr)
		params := map[string]string{
			"q": q,
			"s": s,
			"x": xS,
		}
		return mk("udd_sp", conceptID, label, kp, question, ansStr, explanation, params)
	case "udd_death_interval":
		qRaw := limit(10, 500)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		sRaw := limit(1, 4)
		sF := float64(sRaw) / 10.0
		s := fmt.Sprintf("%.1f", sF)
		tRaw := limit(5, 9)
		tF := float64(tRaw) / 10.0
		t := fmt.Sprintf("%.1f", tF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (tF - sF) * qF
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a life aged x = %s with one-year death probability q = %s, use the uniform distribution of deaths assumption. Compute the probability of dying between ages x + s and x + t where s = %s and t = %s years. Round to 5 decimal places.", xS, q, s, t)
		explanation := fmt.Sprintf("Under UDD the probability of death in any subinterval of length t - s inside the year is (t - s) q. With s = %s, t = %s and q = %s, the probability is %s.", s, t, q, ansStr)
		params := map[string]string{
			"q": q,
			"s": s,
			"t": t,
			"x": xS,
		}
		return mk("udd_death_interval", conceptID, label, kp, question, ansStr, explanation, params)
	case "udd_mu":
		qRaw := limit(10, 500)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		sRaw := limit(1, 9)
		sF := float64(sRaw) / 10.0
		s := fmt.Sprintf("%.1f", sF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := qF / (1.0 - sF*qF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A life aged x = %s has one-year death probability q = %s. Under the uniform distribution of deaths assumption, compute the force of mortality at age x + s with s = %s. Round to 5 decimal places.", xS, q, s)
		explanation := fmt.Sprintf("Differentiating the linear survival function under UDD gives mu(x+s) = q/(1 - s q). With q = %s and s = %s, the force is %s per year.", q, s, ansStr)
		params := map[string]string{
			"q": q,
			"s": s,
			"x": xS,
		}
		return mk("udd_mu", conceptID, label, kp, question, ansStr, explanation, params)
	case "cf_mu_from_q":
		qRaw := limit(50, 500)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := -math.Log(1.0 - qF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A life aged x = %s has one-year death probability q = %s and the force of mortality is constant throughout the year. Compute the constant force of mortality. Round to 5 decimal places.", xS, q)
		explanation := fmt.Sprintf("Constant force implies p = exp(-mu), so mu = -ln(1 - q). With q = %s, the force of mortality is %s per year.", q, ansStr)
		params := map[string]string{
			"q": q,
			"x": xS,
		}
		return mk("cf_mu_from_q", conceptID, label, kp, question, ansStr, explanation, params)
	case "cf_tp":
		qRaw := limit(50, 250)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := math.Pow(1.0-qF, float64(t))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Under a constant force of mortality, a life aged x = %s has one-year death probability q = %s. Compute the probability of surviving t = %s years. Round to 5 decimal places.", xS, q, tS)
		explanation := fmt.Sprintf("With constant force the annual survival probability is 1 - q, so t-year survival is $(1 - q)^t$. With q = %s and t = %s, the probability is %s.", q, tS, ansStr)
		params := map[string]string{
			"q": q,
			"t": tS,
			"x": xS,
		}
		return mk("cf_tp", conceptID, label, kp, question, ansStr, explanation, params)
	case "balducci_sp":
		qRaw := limit(50, 400)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		sRaw := limit(1, 9)
		sF := float64(sRaw) / 10.0
		s := fmt.Sprintf("%.1f", sF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - qF) / (1.0 - (1.0-sF)*qF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A life aged x = %s has one-year death probability q = %s. Under the Balducci fractional-age assumption, compute the probability of surviving s = %s years. Round to 5 decimal places.", xS, q, s)
		explanation := fmt.Sprintf("Balducci interpolation gives s-year survival p/(1 - (1 - s) q) with p = 1 - q. With q = %s and s = %s, the survival probability is %s.", q, s, ansStr)
		params := map[string]string{
			"q": q,
			"s": s,
			"x": xS,
		}
		return mk("balducci_sp", conceptID, label, kp, question, ansStr, explanation, params)
	case "gm_gompertz":
		BRaw := limit(10, 100)
		BF := float64(BRaw) / 100000.0
		B := fmt.Sprintf("%.5f", BF)
		cRaw := limit(102, 110)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		x := limit(40, 75)
		xS := strconv.Itoa(x)
		ansVal := BF * math.Pow(cF, float64(x))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A Gompertz mortality law has force of mortality mu(x) = B $c^x$ with B = %s and c = %s. Compute the force of mortality at age x = %s. Round to 5 decimal places.", B, c, xS)
		explanation := fmt.Sprintf("Substituting B = %s, c = %s and x = %s into B $c^x$ gives %s per year.", B, c, xS, ansStr)
		params := map[string]string{
			"B": B,
			"c": c,
			"x": xS,
		}
		return mk("gm_gompertz", conceptID, label, kp, question, ansStr, explanation, params)
	case "gm_makeham":
		ARaw := limit(5, 50)
		AF := float64(ARaw) / 1000.0
		A := fmt.Sprintf("%.3f", AF)
		BRaw := limit(10, 100)
		BF := float64(BRaw) / 100000.0
		B := fmt.Sprintf("%.5f", BF)
		cRaw := limit(102, 110)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		x := limit(40, 75)
		xS := strconv.Itoa(x)
		ansVal := AF + BF*math.Pow(cF, float64(x))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A Makeham mortality law has force mu(x) = A + B $c^x$ with A = %s, B = %s and c = %s. Compute the force of mortality at age x = %s. Round to 5 decimal places.", A, B, c, xS)
		explanation := fmt.Sprintf("Adding the constant A to the Gompertz term gives mu(x) = A + B $c^x$. With A = %s, B = %s, c = %s and x = %s, the force is %s per year.", A, B, c, xS, ansStr)
		params := map[string]string{
			"A": A,
			"B": B,
			"c": c,
			"x": xS,
		}
		return mk("gm_makeham", conceptID, label, kp, question, ansStr, explanation, params)
	case "gm_survive":
		BRaw := limit(30, 150)
		BF := float64(BRaw) / 100000.0
		B := fmt.Sprintf("%.5f", BF)
		cRaw := limit(102, 108)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		x := limit(45, 70)
		xS := strconv.Itoa(x)
		t := limit(1, 12)
		tS := strconv.Itoa(t)
		ansVal := math.Exp(-BF * math.Pow(cF, float64(x)) * (math.Pow(cF, float64(t)) - 1.0) / math.Log(cF))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A Gompertz force mu(y) = B $c^y$ has B = %s and c = %s. Compute the probability that a life aged x = %s survives t = %s years. Round to 5 decimal places.", B, c, xS, tS)
		explanation := fmt.Sprintf("Integrating B $c^y$ from age x to x + t gives cumulative hazard B $c^x$ ($c^t$ - 1)/ln c. With B = %s, c = %s, x = %s and t = %s, survival is exp(-H) = %s.", B, c, xS, tS, ansStr)
		params := map[string]string{
			"B": B,
			"c": c,
			"x": xS,
			"t": tS,
		}
		return mk("gm_survive", conceptID, label, kp, question, ansStr, explanation, params)
	case "select_q_duration":
		q0Raw := limit(50, 300)
		q0F := float64(q0Raw) / 1000.0
		q0 := fmt.Sprintf("%.3f", q0F)
		rRaw := limit(70, 95)
		rF := float64(rRaw) / 100.0
		r := fmt.Sprintf("%.2f", rF)
		s := limit(1, 4)
		sS := strconv.Itoa(s)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		ansVal := q0F * math.Pow(rF, float64(s))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A select mortality table has $q_[x]$ = %s at selection age x = %s. During the select period mortality declines by factor r = %s for each additional policy duration. Compute $q_[x]$+s for duration s = %s. Round to 5 decimal places.", q0, xS, r, sS)
		explanation := fmt.Sprintf("Select mortality at duration s is $q_[x]$ times $r^s$. With $q_[x]$ = %s, r = %s and s = %s, the one-year death probability is %s.", q0, r, sS, ansStr)
		params := map[string]string{
			"q0": q0,
			"r":  r,
			"s":  sS,
			"x":  xS,
		}
		return mk("select_q_duration", conceptID, label, kp, question, ansStr, explanation, params)
	case "select_two_year_survival":
		q0Raw := limit(50, 300)
		q0F := float64(q0Raw) / 1000.0
		q0 := fmt.Sprintf("%.3f", q0F)
		q1Raw := limit(50, 300)
		q1F := float64(q1Raw) / 1000.0
		q1 := fmt.Sprintf("%.3f", q1F)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - q0F) * (1.0 - q1F)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A two-year select table at selection age x = %s gives $q_[x]$ = %s and $q_[x]+1$ = %s. Compute the probability that a newly selected life survives the full two-year select period. Round to 5 decimal places.", xS, q0, q1)
		explanation := fmt.Sprintf("The two-year survival probability is (1 - $q_[x]$)(1 - $q_[x]+1$). With $q_[x]$ = %s and $q_[x]+1$ = %s, the product is %s.", q0, q1, ansStr)
		params := map[string]string{
			"q0": q0,
			"q1": q1,
			"x":  xS,
		}
		return mk("select_two_year_survival", conceptID, label, kp, question, ansStr, explanation, params)
	case "select_ultimate_survival":
		q0Raw := limit(50, 250)
		q0F := float64(q0Raw) / 1000.0
		q0 := fmt.Sprintf("%.3f", q0F)
		q1Raw := limit(50, 250)
		q1F := float64(q1Raw) / 1000.0
		q1 := fmt.Sprintf("%.3f", q1F)
		q2Raw := limit(50, 350)
		q2F := float64(q2Raw) / 1000.0
		q2 := fmt.Sprintf("%.3f", q2F)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - q0F) * (1.0 - q1F) * (1.0 - q2F)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A select-and-ultimate table has a two-year select period. For a life selected at age x = %s, the select rates are $q_[x]$ = %s and $q_[x]+1$ = %s; the ultimate rate at age x + 2 is $q_(x+2)$ = %s. Compute the probability of surviving three years from selection. Round to 5 decimal places.", xS, q0, q1, q2)
		explanation := fmt.Sprintf("Survival for three years multiplies the three annual survival factors (1 - $q_[x]$)(1 - $q_[x]+1$)(1 - $q_(x+2)$). With the given rates this equals %s.", ansStr)
		params := map[string]string{
			"q0": q0,
			"q1": q1,
			"q2": q2,
			"x":  xS,
		}
		return mk("select_ultimate_survival", conceptID, label, kp, question, ansStr, explanation, params)
	case "cdr_from_exposure":
		d := limit(20, 400)
		dS := strconv.Itoa(d)
		E := limit(1000, 5000)
		ES := strconv.Itoa(E)
		x := limit(20, 80)
		xS := strconv.Itoa(x)
		ansVal := float64(d) / float64(E)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A mortality study at age x = %s observes d = %s deaths over central exposure E = %s person-years. Compute the central death rate $m_x$. Round to 5 decimal places.", xS, dS, ES)
		explanation := fmt.Sprintf("The central death rate is deaths divided by central exposure, $m_x$ = d/E. With d = %s and E = %s, the rate is %s per person-year.", dS, ES, ansStr)
		params := map[string]string{
			"d": dS,
			"E": ES,
			"x": xS,
		}
		return mk("cdr_from_exposure", conceptID, label, kp, question, ansStr, explanation, params)
	case "cdr_udd_from_q":
		qRaw := limit(20, 600)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		x := limit(20, 80)
		xS := strconv.Itoa(x)
		ansVal := qF / (1.0 - qF/2.0)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A life aged x = %s has one-year death probability q = %s. Under the uniform distribution of deaths assumption, compute the central death rate $m_x$. Round to 5 decimal places.", xS, q)
		explanation := fmt.Sprintf("Under UDD the average exposure per survivor is 1 - q/2, so $m_x$ = q/(1 - q/2). With q = %s, the central death rate is %s.", q, ansStr)
		params := map[string]string{
			"q": q,
			"x": xS,
		}
		return mk("cdr_udd_from_q", conceptID, label, kp, question, ansStr, explanation, params)
	case "cdr_se":
		d := limit(20, 400)
		dS := strconv.Itoa(d)
		E := limit(1000, 5000)
		ES := strconv.Itoa(E)
		x := limit(20, 80)
		xS := strconv.Itoa(x)
		ansVal := math.Sqrt(float64(d)) / float64(E)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A mortality study at age x = %s observes d = %s deaths over exposure E = %s person-years. Treating the death count as Poisson with variance d, compute the standard error of the estimated central death rate d/E. Round to 5 decimal places.", xS, dS, ES)
		explanation := fmt.Sprintf("For a Poisson death count d, the estimated variance of d/E is $d/E^2$, so the standard error is sqrt(d)/E. With d = %s and E = %s, this equals %s.", dS, ES, ansStr)
		params := map[string]string{
			"d": dS,
			"E": ES,
			"x": xS,
		}
		return mk("cdr_se", conceptID, label, kp, question, ansStr, explanation, params)
	case "dm_tp":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(15, 50)
		xS := strconv.Itoa(x)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		ansVal := float64(omega-x-t) / float64(omega-x)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Under De Moivre law with limiting age omega = %s, a life aged x = %s is followed for t = %s years. Compute the probability of surviving to age x + t. Round to 5 decimal places.", omegaS, xS, tS)
		explanation := fmt.Sprintf("Under De Moivre law the survival probability from age x to x + t is (omega - x - t)/(omega - x). With omega = %s, x = %s and t = %s, this gives %s.", omegaS, xS, tS, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"t":     tS,
		}
		return mk("dm_tp", conceptID, label, kp, question, ansStr, explanation, params)
	case "dm_mu_frac":
		omega := limit(70, 120)
		omegaS := strconv.Itoa(omega)
		x := limit(15, 50)
		xS := strconv.Itoa(x)
		sRaw := limit(1, 9)
		sF := float64(sRaw) / 10.0
		s := fmt.Sprintf("%.1f", sF)
		ansVal := 1.0 / (float64(omega) - float64(x) - sF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Under De Moivre law with limiting age omega = %s, compute the force of mortality at age x + s where x = %s and s = %s. Round to 5 decimal places.", omegaS, xS, s)
		explanation := fmt.Sprintf("For De Moivre law mu(y) = 1/(omega - y). At y = x + s this is 1/(omega - x - s). With omega = %s, x = %s and s = %s, the force is %s per year.", omegaS, xS, s, ansStr)
		params := map[string]string{
			"omega": omegaS,
			"x":     xS,
			"s":     s,
		}
		return mk("dm_mu_frac", conceptID, label, kp, question, ansStr, explanation, params)
	case "weibull_surv":
		lam := limit(30, 100)
		lamS := strconv.Itoa(lam)
		kRaw := limit(50, 300)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		t := limit(1, 40)
		tS := strconv.Itoa(t)
		ansVal := math.Exp(-math.Pow(float64(t)/float64(lam), kF))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A Weibull survival model has scale parameter lambda = %s and shape parameter k = %s. Compute the probability of surviving t = %s years. Round to 5 decimal places.", lamS, k, tS)
		explanation := fmt.Sprintf("Weibull survival is $exp(-(t/lambda)^k)$. With lambda = %s, k = %s and t = %s, the survival probability is %s.", lamS, k, tS, ansStr)
		params := map[string]string{
			"lam": lamS,
			"k":   k,
			"t":   tS,
		}
		return mk("weibull_surv", conceptID, label, kp, question, ansStr, explanation, params)
	case "wl_ax_geom":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - pF) * (1.0 / (1.0 + iF)) / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A whole-life insurance pays 1 at the end of the year of death of a life aged x = %s. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value $A_x$. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("With q = 1 - p and v = 1/(1 + i), the whole-life present value is q v/(1 - p v). Substituting p = %s and i = %s gives %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("wl_ax_geom", conceptID, label, kp, question, ansStr, explanation, params)
	case "wl_ax_identity":
		aRaw := limit(5000, 15000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		iRaw := limit(20, 60)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 - (iF/(1.0+iF))*aF
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a whole-life insurance on a life aged x = %s, the whole-life annuity-due is %s and the annual effective interest rate is i = %s. Use the annuity-insurance identity to compute the whole-life insurance present value per unit of benefit. Round to 5 decimal places.", xS, a, i)
		explanation := fmt.Sprintf("The identity $A_x$ = 1 - d times the annuity-due uses d = i/(1 + i). With i = %s and annuity-due %s, the insurance value is %s.", i, a, ansStr)
		params := map[string]string{
			"a": a,
			"i": i,
			"x": xS,
		}
		return mk("wl_ax_identity", conceptID, label, kp, question, ansStr, explanation, params)
	case "wl_benefit_pv":
		B := limit(1000, 100000)
		BS := strconv.Itoa(B)
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * (1.0 - pF) * (1.0 / (1.0 + iF)) / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s pays a benefit of B = %s at the end of the year of death. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the single benefit premium. Round to 2 decimal places.", xS, BS, p, i)
		explanation := fmt.Sprintf("The benefit premium is B times the unit whole-life insurance value, where the unit value is q v/(1 - p v) with q = 1 - p and v = 1/(1 + i). With B = %s, p = %s and i = %s, the premium is %s.", BS, p, i, ansStr)
		params := map[string]string{
			"B": BS,
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("wl_benefit_pv", conceptID, label, kp, question, ansStr, explanation, params)
	case "te_term":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 25)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - pF) * (1.0 / (1.0 + iF)) * (1.0 - math.Pow(pF*(1.0/(1.0+iF)), float64(n))) / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An n-year term insurance on a life aged x = %s pays 1 at the end of the year of death if death occurs within n = %s years. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the term insurance actuarial present value. Round to 5 decimal places.", xS, nS, p, i)
		explanation := fmt.Sprintf("The term insurance value is q v (1 - $(p v)^n$)/(1 - p v) with q = 1 - p and v = 1/(1 + i). Substituting p = %s, i = %s and n = %s gives %s.", p, i, nS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("te_term", conceptID, label, kp, question, ansStr, explanation, params)
	case "te_pure":
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 15)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := math.Pow(pF*(1.0/(1.0+iF)), float64(n))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An n-year pure endowment on a life aged x = %s pays 1 only if the life survives n = %s years. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the pure endowment actuarial present value. Round to 5 decimal places.", xS, nS, p, i)
		explanation := fmt.Sprintf("The pure endowment value is n-year survival times $v^n$, which equals $(p v)^n$ with v = 1/(1 + i). With p = %s, i = %s and n = %s, the value is %s.", p, i, nS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("te_pure", conceptID, label, kp, question, ansStr, explanation, params)
	case "te_endow":
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 15)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0-pF)*(1.0/(1.0+iF))*(1.0-math.Pow(pF*(1.0/(1.0+iF)), float64(n)))/(1.0-pF*(1.0/(1.0+iF))) + math.Pow(pF*(1.0/(1.0+iF)), float64(n))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An n-year endowment insurance on a life aged x = %s pays 1 at the end of the year of death within n = %s years or at maturity if the life survives. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the endowment insurance actuarial present value. Round to 5 decimal places.", xS, nS, p, i)
		explanation := fmt.Sprintf("Endowment insurance equals term insurance plus a pure endowment. With p = %s, i = %s and n = %s, the present value is %s.", p, i, nS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("te_endow", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_wl_second_moment":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - pF) * math.Pow(1.0/(1.0+iF), 2.0) / (1.0 - pF*math.Pow(1.0/(1.0+iF), 2.0))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a whole-life insurance paying 1 at the end of the year of death of a life aged x = %s, annual survival is p = %s and the annual effective interest rate is i = %s. Compute the second moment of the present value random variable. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("The rule of moments evaluates the whole-life insurance formula at doubled discount $v^2$, giving $q v^2/(1 - p v^2)$ with q = 1 - p and v = 1/(1 + i). With p = %s and i = %s, the second moment is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("var_wl_second_moment", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_wl_variance":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		v := 1.0 / (1.0 + iF)
		q := 1.0 - pF
		A1 := q * v / (1.0 - pF*v)
		A2 := q * v * v / (1.0 - pF*v*v)
		ansVal := A2 - A1*A1
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a whole-life insurance paying 1 at the end of the year of death of a life aged x = %s, annual survival is p = %s and the annual effective interest rate is i = %s. Compute the variance of the present value random variable. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("The variance is the second moment minus the square of the mean, using A = q v/(1 - p v) and second moment $q v^2/(1 - p v^2)$. With p = %s and i = %s, the variance is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("var_wl_variance", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_term_benefit":
		B := limit(1000, 50000)
		BS := strconv.Itoa(B)
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 15)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		v := 1.0 / (1.0 + iF)
		q := 1.0 - pF
		r := pF * v
		E1 := q * v * (1.0 - math.Pow(r, float64(n))) / (1.0 - r)
		r2 := pF * v * v
		E2 := q * v * v * (1.0 - math.Pow(r2, float64(n))) / (1.0 - r2)
		ansVal := float64(B) * float64(B) * (E2 - E1*E1)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("An n-year term insurance on a life aged x = %s pays B = %s at the end of the year of death within n = %s years. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the variance of the present value random variable. Round to 2 decimal places.", xS, BS, nS, p, i)
		explanation := fmt.Sprintf("The term variance is $B^2 (E[Z^2] - E[Z]^2)$, where E[Z] uses v and $E[Z^2]$ uses $v^2$ in the same term insurance formula. With B = %s, p = %s, i = %s and n = %s, the variance is %s.", BS, p, i, nS, ansStr)
		params := map[string]string{
			"B": BS,
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("var_term_benefit", conceptID, label, kp, question, ansStr, explanation, params)
	case "ann_due_whole":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A whole-life annuity-due on a life aged x = %s pays 1 at the start of each year while the life survives. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("Summing $(p v)^k$ over k >= 0 gives 1/(1 - p v) with v = 1/(1 + i). With p = %s and i = %s, the annuity-due value is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("ann_due_whole", conceptID, label, kp, question, ansStr, explanation, params)
	case "ann_imm_whole":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := pF * (1.0 / (1.0 + iF)) / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A whole-life annuity-immediate on a life aged x = %s pays 1 at the end of each year while the life survives. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("A whole-life annuity-immediate equals the annuity-due minus the first payment, giving p v/(1 - p v) with v = 1/(1 + i). With p = %s and i = %s, the value is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("ann_imm_whole", conceptID, label, kp, question, ansStr, explanation, params)
	case "ann_due_temp":
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 20)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - math.Pow(pF*(1.0/(1.0+iF)), float64(n))) / (1.0 - pF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An n-year temporary life annuity-due on a life aged x = %s pays 1 at the start of each year while the life survives, for at most n = %s payments. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, nS, p, i)
		explanation := fmt.Sprintf("The temporary annuity-due sums $(p v)^k$ for k from 0 to n - 1, giving (1 - $(p v)^n$)/(1 - p v). With p = %s, i = %s and n = %s, the value is %s.", p, i, nS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("ann_due_temp", conceptID, label, kp, question, ansStr, explanation, params)
	case "rel_discrete_A_from_a":
		aRaw := limit(5000, 15000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		iRaw := limit(20, 60)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 - (iF/(1.0+iF))*aF
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a life aged x = %s, the whole-life annuity-due is %s and the annual effective interest rate is i = %s. Compute the matching whole-life insurance present value using the discrete annuity-insurance identity. Round to 5 decimal places.", xS, a, i)
		explanation := fmt.Sprintf("The identity is $A_x$ = 1 - d times the annuity-due with d = i/(1 + i). With i = %s and annuity-due %s, the insurance value is %s.", i, a, ansStr)
		params := map[string]string{
			"a": a,
			"i": i,
			"x": xS,
		}
		return mk("rel_discrete_A_from_a", conceptID, label, kp, question, ansStr, explanation, params)
	case "rel_continuous_A_from_a":
		aRaw := limit(5000, 15000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		iRaw := limit(20, 60)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 - math.Log(1.0+iF)*aF
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("For a life aged x = %s, the continuous whole-life annuity has value a-bar = %s and the annual effective interest rate is i = %s. Compute the continuous whole-life insurance value using the continuous annuity-insurance identity. Round to 5 decimal places.", xS, a, i)
		explanation := fmt.Sprintf("The continuous identity is A-bar = 1 - delta times the continuous annuity, where delta = ln(1 + i). With i = %s and continuous annuity %s, the value is %s.", i, a, ansStr)
		params := map[string]string{
			"a": a,
			"i": i,
			"x": xS,
		}
		return mk("rel_continuous_A_from_a", conceptID, label, kp, question, ansStr, explanation, params)
	case "rel_a_from_A":
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - AF) / (iF / (1.0 + iF))
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("For a life aged x = %s, the whole-life insurance present value per unit is A = %s and the annual effective interest rate is i = %s. Use the annuity-insurance identity to compute the whole-life annuity-due. Round to 4 decimal places.", xS, A, i)
		explanation := fmt.Sprintf("Rearranging A = 1 - d a gives a = (1 - A)/d with d = i/(1 + i). With A = %s and i = %s, the annuity-due is %s.", A, i, ansStr)
		params := map[string]string{
			"A": A,
			"i": i,
			"x": xS,
		}
		return mk("rel_a_from_A", conceptID, label, kp, question, ansStr, explanation, params)
	case "mth_d_factor":
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		m := pickInt([]int{2, 4, 6, 12})
		mS := strconv.Itoa(m)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(m) * (1.0 - math.Pow(1.0+iF, -1.0/float64(m)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("The annual effective interest rate is i = %s and payments are made m = %s times per year for a policy on a life aged x = %s. Compute the nominal m-thly discount factor $d^(m)$. Round to 5 decimal places.", i, mS, xS)
		explanation := fmt.Sprintf("The m-thly discount factor is m times $(1 - (1 + i)^(-1/m))$. With i = %s and m = %s, this equals %s.", i, mS, ansStr)
		params := map[string]string{
			"i": i,
			"m": mS,
			"x": xS,
		}
		return mk("mth_d_factor", conceptID, label, kp, question, ansStr, explanation, params)
	case "mth_annuity_udd":
		ARaw := limit(1000, 7000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		m := pickInt([]int{2, 4, 12})
		mS := strconv.Itoa(m)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		iM := float64(m) * (math.Pow(1.0+iF, 1.0/float64(m)) - 1.0)
		dM := float64(m) * (1.0 - math.Pow(1.0+iF, -1.0/float64(m)))
		AM := (iF / iM) * AF
		ansVal := (1.0 - AM) / dM
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("For a life aged x = %s with whole-life insurance present value A = %s and annual effective interest rate i = %s, compute the m-thly whole-life annuity-due with m = %s payments per year using the uniform distribution of deaths relation. Round to 4 decimal places.", xS, A, i, mS)
		explanation := fmt.Sprintf("Under UDD the m-thly insurance equals $(i/i^(m)) A$, and the m-thly annuity-due equals $(1 - A^(m))/d^(m)$, where $i^(m)$ = m($(1 + i)^(1/m)$ - 1) and $d^(m)$ = m$(1 - (1 + i)^(-1/m))$. With A = %s, i = %s and m = %s, the annuity value is %s.", A, i, mS, ansStr)
		params := map[string]string{
			"A": A,
			"i": i,
			"m": mS,
			"x": xS,
		}
		return mk("mth_annuity_udd", conceptID, label, kp, question, ansStr, explanation, params)
	case "mth_woolhouse":
		aRaw := limit(8000, 16000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		muRaw := limit(10, 100)
		muF := float64(muRaw) / 1000.0
		mu := fmt.Sprintf("%.3f", muF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		m := pickInt([]int{2, 4, 12})
		mS := strconv.Itoa(m)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := aF - float64(m-1)/(2.0*float64(m)) - (float64(m*m)-1.0)/(12.0*float64(m*m))*(muF+math.Log(1.0+iF))
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("For a life aged x = %s, the annual annuity-due is %s, the force of mortality is mu = %s and the annual effective interest rate is i = %s. Apply the Woolhouse approximation to compute the m-thly annuity-due with m = %s. Round to 4 decimal places.", xS, a, mu, i, mS)
		explanation := fmt.Sprintf("The Woolhouse approximation is the annual annuity-due minus (m - 1)/(2m) minus ($(m^2 - 1)/(12 m^2)$)(mu + delta), where delta = ln(1 + i). With the given values and m = %s, the approximation is %s.", mS, ansStr)
		params := map[string]string{
			"a":  a,
			"mu": mu,
			"i":  i,
			"m":  mS,
			"x":  xS,
		}
		return mk("mth_woolhouse", conceptID, label, kp, question, ansStr, explanation, params)
	case "inc_insurance":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (1.0 - pF) * (1.0 / (1.0 + iF)) / math.Pow(1.0-pF*(1.0/(1.0+iF)), 2.0)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An increasing whole-life insurance on a life aged x = %s pays k at the end of policy year k if death occurs that year. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("The increasing whole-life value is q v times the sum of (k + 1)$(p v)^k$, which closes to $q v/(1 - p v)^2$. With p = %s and i = %s, the value is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("inc_insurance", conceptID, label, kp, question, ansStr, explanation, params)
	case "inc_annuity_due":
		pRaw := limit(500, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 / math.Pow(1.0-pF*(1.0/(1.0+iF)), 2.0)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("An increasing whole-life annuity-due on a life aged x = %s pays k at the start of year k for k = 1, 2 and so on while the life survives. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, p, i)
		explanation := fmt.Sprintf("The increasing annuity-due sums (k + 1)$(p v)^k$, which closes to $1/(1 - p v)^2$. With p = %s and i = %s, the value is %s.", p, i, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"x": xS,
		}
		return mk("inc_annuity_due", conceptID, label, kp, question, ansStr, explanation, params)
	case "dec_term_insurance":
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 20)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		v := 1.0 / (1.0 + iF)
		q := 1.0 - pF
		r := pF * v
		nn := float64(n)
		ansVal := q * v * (nn - (nn+1.0)*r + math.Pow(r, nn+1.0)) / ((1.0 - r) * (1.0 - r))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A decreasing n-year term insurance on a life aged x = %s pays n - k on death in policy year k + 1 for k from 0 through n - 1, with n = %s. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, nS, p, i)
		explanation := fmt.Sprintf("The decreasing term value is q v times the sum of $(n - k) r^k$ with r = p v, which closes to $q v (n - (n + 1)r + r^{n+1})/(1 - r)^2$. With p = %s, i = %s and n = %s, the value is %s.", p, i, nS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("dec_term_insurance", conceptID, label, kp, question, ansStr, explanation, params)
	case "joint_survival_t":
		p1Raw := limit(500, 950)
		p1F := float64(p1Raw) / 1000.0
		p1 := fmt.Sprintf("%.3f", p1F)
		p2Raw := limit(500, 950)
		p2F := float64(p2Raw) / 1000.0
		p2 := fmt.Sprintf("%.3f", p2F)
		t := limit(1, 5)
		tS := strconv.Itoa(t)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		ansVal := math.Pow(p1F*p2F, float64(t))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Two independent lives aged x = %s and y = %s have annual survival probabilities p1 = %s and p2 = %s. Compute the probability that the joint-life status survives t = %s years. Round to 5 decimal places.", xS, yS, p1, p2, tS)
		explanation := fmt.Sprintf("The joint-life status survives t years only when both independent lives survive, so the probability is $(p1 p2)^t$. With p1 = %s, p2 = %s and t = %s, this is %s.", p1, p2, tS, ansStr)
		params := map[string]string{
			"p1": p1,
			"p2": p2,
			"t":  tS,
			"x":  xS,
			"y":  yS,
		}
		return mk("joint_survival_t", conceptID, label, kp, question, ansStr, explanation, params)
	case "joint_annuity_due":
		p1Raw := limit(500, 950)
		p1F := float64(p1Raw) / 1000.0
		p1 := fmt.Sprintf("%.3f", p1F)
		p2Raw := limit(500, 950)
		p2F := float64(p2Raw) / 1000.0
		p2 := fmt.Sprintf("%.3f", p2F)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		ansVal := 1.0 / (1.0 - p1F*p2F*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A joint-life annuity-due pays 1 at the start of each year while both of two independent lives aged x = %s and y = %s are alive. Their annual survival probabilities are p1 = %s and p2 = %s and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, yS, p1, p2, i)
		explanation := fmt.Sprintf("The joint survival probability each year is p1 p2, so the annuity-due equals 1/(1 - p1 p2 v) with v = 1/(1 + i). Substituting the given values gives %s.", ansStr)
		params := map[string]string{
			"p1": p1,
			"p2": p2,
			"i":  i,
			"x":  xS,
			"y":  yS,
		}
		return mk("joint_annuity_due", conceptID, label, kp, question, ansStr, explanation, params)
	case "last_survivor_insurance":
		p1Raw := limit(500, 950)
		p1F := float64(p1Raw) / 1000.0
		p1 := fmt.Sprintf("%.3f", p1F)
		p2Raw := limit(500, 950)
		p2F := float64(p2Raw) / 1000.0
		p2 := fmt.Sprintf("%.3f", p2F)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		v := 1.0 / (1.0 + iF)
		A1 := (1.0 - p1F) * v / (1.0 - p1F*v)
		A2 := (1.0 - p2F) * v / (1.0 - p2F*v)
		pj := p1F * p2F
		Af := (1.0 - pj) * v / (1.0 - pj*v)
		ansVal := A1 + A2 - Af
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A last-survivor insurance pays 1 at the end of the year of the second death of two independent lives aged x = %s and y = %s. Annual survival probabilities are p1 = %s and p2 = %s, and the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, yS, p1, p2, i)
		explanation := fmt.Sprintf("The last-survivor value equals the two single-life insurance values minus the first-death joint insurance value. With p1 = %s, p2 = %s and i = %s, the value is %s.", p1, p2, i, ansStr)
		params := map[string]string{
			"p1": p1,
			"p2": p2,
			"i":  i,
			"x":  xS,
			"y":  yS,
		}
		return mk("last_survivor_insurance", conceptID, label, kp, question, ansStr, explanation, params)
	case "rev_annuity":
		pxRaw := limit(500, 950)
		pxF := float64(pxRaw) / 1000.0
		px := fmt.Sprintf("%.3f", pxF)
		pyRaw := limit(500, 950)
		pyF := float64(pyRaw) / 1000.0
		py := fmt.Sprintf("%.3f", pyF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		ansVal := 1.0/(1.0-pyF*(1.0/(1.0+iF))) - 1.0/(1.0-pxF*pyF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A reversionary annuity-due pays 1 at the start of each year to a life aged y = %s only after the death of another independent life aged x = %s. Their annual survival probabilities are px = %s and py = %s; the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", yS, xS, px, py, i)
		explanation := fmt.Sprintf("The reversionary annuity equals the single-life annuity-due for y minus the joint-life annuity-due for x and y. With px = %s, py = %s and i = %s, the value is %s.", px, py, i, ansStr)
		params := map[string]string{
			"px": px,
			"py": py,
			"i":  i,
			"x":  xS,
			"y":  yS,
		}
		return mk("rev_annuity", conceptID, label, kp, question, ansStr, explanation, params)
	case "contingent_ins":
		pxRaw := limit(500, 950)
		pxF := float64(pxRaw) / 1000.0
		px := fmt.Sprintf("%.3f", pxF)
		pyRaw := limit(500, 950)
		pyF := float64(pyRaw) / 1000.0
		py := fmt.Sprintf("%.3f", pyF)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		ansVal := (1.0 - pxF) * pyF * (1.0 / (1.0 + iF)) / (1.0 - pxF*pyF*(1.0/(1.0+iF)))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A contingent insurance pays 1 at the end of the year in which life x = %s dies, provided life y = %s is still alive at that time. The lives are independent with annual survival probabilities px = %s and py = %s; the annual effective interest rate is i = %s. Compute the actuarial present value. Round to 5 decimal places.", xS, yS, px, py, i)
		explanation := fmt.Sprintf("Summing over death years gives qx py v/(1 - px py v), where qx = 1 - px and v = 1/(1 + i). With px = %s, py = %s and i = %s, the value is %s.", px, py, i, ansStr)
		params := map[string]string{
			"px": px,
			"py": py,
			"i":  i,
			"x":  xS,
			"y":  yS,
		}
		return mk("contingent_ins", conceptID, label, kp, question, ansStr, explanation, params)
	case "contingent_event_prob":
		pxRaw := limit(500, 950)
		pxF := float64(pxRaw) / 1000.0
		px := fmt.Sprintf("%.3f", pxF)
		pyRaw := limit(500, 950)
		pyF := float64(pyRaw) / 1000.0
		py := fmt.Sprintf("%.3f", pyF)
		x := limit(20, 60)
		xS := strconv.Itoa(x)
		y := limit(20, 60)
		yS := strconv.Itoa(y)
		ansVal := (1.0 - pxF) * pyF / (1.0 - pxF*pyF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Two independent lives aged x = %s and y = %s have annual survival probabilities px = %s and py = %s. Compute the probability that x dies during a policy year and y survives to the end of that same year. Round to 5 decimal places.", xS, yS, px, py)
		explanation := fmt.Sprintf("Summing the mutually exclusive death-year events gives qx py/(1 - px py), where qx = 1 - px. With px = %s and py = %s, the probability is %s.", px, py, ansStr)
		params := map[string]string{
			"px": px,
			"py": py,
			"x":  xS,
			"y":  yS,
		}
		return mk("contingent_event_prob", conceptID, label, kp, question, ansStr, explanation, params)
	case "md_multi_prob":
		qdRaw := limit(50, 400)
		qdF := float64(qdRaw) / 1000.0
		qd := fmt.Sprintf("%.3f", qdF)
		qwRaw := limit(50, 400)
		qwF := float64(qwRaw) / 1000.0
		qw := fmt.Sprintf("%.3f", qwF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		md := -math.Log(1.0 - qdF)
		mw := -math.Log(1.0 - qwF)
		M := md + mw
		ps := math.Exp(-M)
		ansVal := (md / M) * (1.0 - ps)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A multiple-decrement model for a life aged x = %s has independent single decrement probabilities qd = %s for death and qw = %s for withdrawal. Treat the associated forces as constant over the year and compute the multiple-decrement probability of death during the year. Round to 5 decimal places.", xS, qd, qw)
		explanation := fmt.Sprintf("The independent forces are minus logarithms of the single survival probabilities. With qd = %s and qw = %s, the total survival is $exp(-(mu_d + mu_w))$ and the multiple-decrement death probability is $mu_d$/($mu_d$ + $mu_w$) times one minus total survival, giving %s.", qd, qw, ansStr)
		params := map[string]string{
			"qd": qd,
			"qw": qw,
			"x":  xS,
		}
		return mk("md_multi_prob", conceptID, label, kp, question, ansStr, explanation, params)
	case "md_associated":
		qdRaw := limit(50, 350)
		qdF := float64(qdRaw) / 1000.0
		qd := fmt.Sprintf("%.3f", qdF)
		qwRaw := limit(50, 350)
		qwF := float64(qwRaw) / 1000.0
		qw := fmt.Sprintf("%.3f", qwF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 - math.Pow(1.0-(qdF+qwF), qdF/(qdF+qwF))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A multiple-decrement table for a life aged x = %s reports multiple-decrement probabilities qd = %s for death and qw = %s for withdrawal during the year. Under constant forces within the year, recover the associated single decrement probability of death. Round to 5 decimal places.", xS, qd, qw)
		explanation := fmt.Sprintf("With total decrement probability q = qd + qw and total survival 1 - q, the associated single death probability is $1 - (1 - q)^{qd/q}$. With qd = %s and qw = %s, this equals %s.", qd, qw, ansStr)
		params := map[string]string{
			"qd": qd,
			"qw": qw,
			"x":  xS,
		}
		return mk("md_associated", conceptID, label, kp, question, ansStr, explanation, params)
	case "md_term_epv":
		qdRaw := limit(50, 300)
		qdF := float64(qdRaw) / 1000.0
		qd := fmt.Sprintf("%.3f", qdF)
		qwRaw := limit(50, 300)
		qwF := float64(qwRaw) / 1000.0
		qw := fmt.Sprintf("%.3f", qwF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		B := limit(1000, 50000)
		BS := strconv.Itoa(B)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		md := -math.Log(1.0 - qdF)
		mw := -math.Log(1.0 - qwF)
		M := md + mw
		ps := math.Exp(-M)
		qdt := (md / M) * (1.0 - ps)
		v := 1.0 / (1.0 + iF)
		ansVal := float64(B) * v * qdt
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A one-year term insurance on a life aged x = %s pays B = %s at year end if death occurs during the year. The multiple-decrement model has single decrement probabilities qd = %s for death and qw = %s for withdrawal, and the annual effective interest rate is i = %s. Compute the net single premium using constant forces within the year. Round to 2 decimal places.", xS, BS, qd, qw, i)
		explanation := fmt.Sprintf("The multiple-decrement death probability under constant forces is $(mu_d/(mu_d + mu_w))(1 - exp(-(mu_d + mu_w)))$, where each force is minus the logarithm of its single survival probability. Discounting B times that probability at v = 1/(1 + i) with qd = %s, qw = %s and B = %s gives %s.", qd, qw, BS, ansStr)
		params := map[string]string{
			"qd": qd,
			"qw": qw,
			"i":  i,
			"B":  BS,
			"x":  xS,
		}
		return mk("md_term_epv", conceptID, label, kp, question, ansStr, explanation, params)
	case "eq_whole_premium":
		B := limit(1000, 100000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(8000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * AF / aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life insurance on a life aged x = %s has face amount B = %s, actuarial present value A = %s per unit of benefit and whole-life annuity-due %s. Using the equivalence principle, compute the net level annual premium. Round to 2 decimal places.", xS, BS, A, a)
		explanation := fmt.Sprintf("The equivalence principle equates the present value of premiums to the present value of benefits, giving B A divided by the annuity-due. With B = %s, A = %s and annuity-due %s, the net premium is %s.", BS, A, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"x": xS,
		}
		return mk("eq_whole_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "eq_term_premium":
		B := limit(1000, 100000)
		BS := strconv.Itoa(B)
		ARaw := limit(100, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		n := limit(1, 25)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * AF / aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("An n-year term insurance on a life aged x = %s with n = %s has face amount B = %s, term insurance value A = %s per unit and temporary annuity-due %s. Compute the net level annual premium by the equivalence principle. Round to 2 decimal places.", xS, nS, BS, A, a)
		explanation := fmt.Sprintf("The net level annual premium equals B A divided by the temporary annuity-due. With B = %s, A = %s and annuity-due %s, the premium is %s.", BS, A, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"n": nS,
			"x": xS,
		}
		return mk("eq_term_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "eq_limited_premium":
		B := limit(1000, 100000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 15000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		h := limit(5, 20)
		hS := strconv.Itoa(h)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * AF / aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s has face amount B = %s and whole-life insurance value A = %s per unit. Net premiums are payable only for h = %s years, with h-year temporary annuity-due %s. Compute the net limited-premium annual amount. Round to 2 decimal places.", xS, BS, A, hS, a)
		explanation := fmt.Sprintf("Equating benefits B A to premiums paid over h years gives premium B A divided by the h-year annuity-due. With B = %s, A = %s and annuity-due %s, the premium is %s.", BS, A, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"h": hS,
			"x": xS,
		}
		return mk("eq_limited_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "loss_realized":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		P := limit(100, 5000)
		PS := strconv.Itoa(P)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		n := limit(1, 20)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B)*math.Pow(1.0/(1.0+iF), float64(n)) - float64(P)*(1.0-math.Pow(1.0/(1.0+iF), float64(n)))/(iF/(1.0+iF))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s pays B = %s at the end of the year of death and has annual premium P = %s paid at the start of each year. If death occurs at the end of year n = %s and the interest rate is i = %s, compute the realized loss at issue. Round to 2 decimal places.", xS, BS, PS, nS, i)
		explanation := fmt.Sprintf("With v = 1/(1 + i) and d = i/(1 + i), the loss is B $v^n$ minus P times the n-year annuity-due (1 - $v^n$)/d. With B = %s, P = %s, i = %s and n = %s, the loss is %s.", BS, PS, i, nS, ansStr)
		params := map[string]string{
			"B": BS,
			"P": PS,
			"i": i,
			"n": nS,
			"x": xS,
		}
		return mk("loss_realized", conceptID, label, kp, question, ansStr, explanation, params)
	case "loss_expected":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(8000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		P := limit(500, 10000)
		PS := strconv.Itoa(P)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B)*AF - float64(P)*aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s has face amount B = %s, whole-life insurance value A = %s per unit and annuity-due %s. The annual premium actually charged is P = %s. Compute the expected loss at issue. Round to 2 decimal places.", xS, BS, A, a, PS)
		explanation := fmt.Sprintf("The expected loss equals the expected present value of benefits minus premiums, B A - P a. With B = %s, A = %s, P = %s and annuity-due %s, the expected loss is %s.", BS, A, PS, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"P": PS,
			"x": xS,
		}
		return mk("loss_expected", conceptID, label, kp, question, ansStr, explanation, params)
	case "loss_variance":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		P := limit(500, 10000)
		PS := strconv.Itoa(P)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		v := 1.0 / (1.0 + iF)
		q := 1.0 - pF
		A1 := q * v / (1.0 - pF*v)
		A2 := q * v * v / (1.0 - pF*v*v)
		ansVal := math.Pow(float64(B)+float64(P)/(iF/(1.0+iF)), 2.0) * (A2 - A1*A1)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s pays B = %s at the end of the year of death and charges annual premium P = %s at the start of each year. Annual survival is p = %s and the annual effective interest rate is i = %s. Compute the variance of the loss at issue. Round to 2 decimal places.", xS, BS, PS, p, i)
		explanation := fmt.Sprintf("The loss is an affine function of the discounted death benefit, so its variance is $(B + P/d)^2$ times the variance of the unit whole-life benefit, where d = i/(1 + i) and the unit variance is the second moment $q v^2/(1 - p v^2)$ minus the square of q v/(1 - p v). With B = %s, P = %s, p = %s and i = %s, the variance is %s.", BS, PS, p, i, ansStr)
		params := map[string]string{
			"B": BS,
			"P": PS,
			"i": i,
			"p": p,
			"x": xS,
		}
		return mk("loss_variance", conceptID, label, kp, question, ansStr, explanation, params)
	case "gross_premium_load":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(8000, 18000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		E0 := limit(100, 5000)
		E0S := strconv.Itoa(E0)
		e := limit(5, 500)
		eS := strconv.Itoa(e)
		cRaw := limit(5, 25)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (float64(B)*AF + float64(E0) + float64(e)*aF) / ((1.0 - cF) * aF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s has face amount B = %s, insurance value A = %s per unit and annual annuity-due %s. Expenses are an initial amount E0 = %s at issue, a fixed annual expense e = %s and commission c = %s as a fraction of each premium. Compute the level gross premium. Round to 2 decimal places.", xS, BS, A, a, E0S, eS, c)
		explanation := fmt.Sprintf("Setting gross premium G times the annuity-due equal to benefits plus initial expenses plus annual expenses and commission gives G = (B A + E0 + e a)/((1 - c) a). With the given values and c = %s, the gross premium is %s.", c, ansStr)
		params := map[string]string{
			"B":  BS,
			"A":  A,
			"a":  a,
			"E0": E0S,
			"e":  eS,
			"c":  c,
			"x":  xS,
		}
		return mk("gross_premium_load", conceptID, label, kp, question, ansStr, explanation, params)
	case "gross_premium_profit":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 18000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		cRaw := limit(5, 20)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		rRaw := limit(2, 10)
		rF := float64(rRaw) / 100.0
		r := fmt.Sprintf("%.2f", rF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * AF / ((1.0 - cF - rF) * aF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy on a life aged x = %s has face amount B = %s, insurance value A = %s per unit and annual annuity-due %s. Expenses are c = %s of each premium and the insurer targets a profit margin r = %s of each premium. Compute the level gross premium. Round to 2 decimal places.", xS, BS, A, a, c, r)
		explanation := fmt.Sprintf("Benefits B A plus expense and profit shares of premium give G a = B A + (c + r) G a, so G = B A/((1 - c - r) a). With c = %s, r = %s and the given policy values, the gross premium is %s.", c, r, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"c": c,
			"r": r,
			"x": xS,
		}
		return mk("gross_premium_profit", conceptID, label, kp, question, ansStr, explanation, params)
	case "gross_premium_term":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(100, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		E0 := limit(100, 5000)
		E0S := strconv.Itoa(E0)
		e := limit(5, 500)
		eS := strconv.Itoa(e)
		n := limit(1, 25)
		nS := strconv.Itoa(n)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (float64(B)*AF + float64(E0) + float64(e)*aF) / aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("An n-year term policy on a life aged x = %s with n = %s has face amount B = %s, term insurance value A = %s per unit and temporary annuity-due %s. Expenses are an initial outlay E0 = %s and fixed annual expenses e = %s per year. Compute the level gross premium. Round to 2 decimal places.", xS, nS, BS, A, a, E0S, eS)
		explanation := fmt.Sprintf("The gross premium G satisfies G a = B A + E0 + e a, so G = (B A + E0 + e a)/a. With B = %s, A = %s, E0 = %s, e = %s and annuity-due %s, the premium is %s.", BS, A, E0S, eS, a, ansStr)
		params := map[string]string{
			"B":  BS,
			"A":  A,
			"a":  a,
			"E0": E0S,
			"e":  eS,
			"n":  nS,
			"x":  xS,
		}
		return mk("gross_premium_term", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_prospective_given_P":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(1000, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		P := limit(500, 15000)
		PS := strconv.Itoa(P)
		t := limit(1, 20)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B)*AF - float64(P)*aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At policy duration t = %s of a whole-life policy issued at age x = %s, the face amount is B = %s, the future insurance value is A = %s per unit and the future annuity-due is %s. The annual net premium is P = %s. Compute the prospective net premium reserve. Round to 2 decimal places.", tS, xS, BS, A, a, PS)
		explanation := fmt.Sprintf("The prospective reserve is the future benefit value minus future premiums, V = B A - P a. With B = %s, A = %s, P = %s and annuity-due %s, the reserve is %s.", BS, A, PS, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"P": PS,
			"t": tS,
			"x": xS,
		}
		return mk("res_prospective_given_P", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_prospective_term":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		ARaw := limit(100, 8000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		aRaw := limit(5000, 20000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		P := limit(500, 15000)
		PS := strconv.Itoa(P)
		n := limit(15, 25)
		nS := strconv.Itoa(n)
		t := limit(1, 10)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B)*AF - float64(P)*aF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("For a term policy issued at age x = %s with original term n = %s, at duration t = %s the remaining face amount is B = %s, the remaining term insurance value is A = %s per unit and the remaining annuity-due is %s. The annual net premium is P = %s. Compute the prospective reserve. Round to 2 decimal places.", xS, nS, tS, BS, A, a, PS)
		explanation := fmt.Sprintf("The prospective reserve for the remaining term coverage is B A minus P times the remaining annuity-due. With B = %s, A = %s, P = %s and annuity-due %s, the reserve is %s.", BS, A, PS, a, ansStr)
		params := map[string]string{
			"B": BS,
			"A": A,
			"a": a,
			"P": PS,
			"n": nS,
			"t": tS,
			"x": xS,
		}
		return mk("res_prospective_term", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_prospective_from_issue":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		A0Raw := limit(1000, 8000)
		A0F := float64(A0Raw) / 10000.0
		A0 := fmt.Sprintf("%.4f", A0F)
		a0Raw := limit(8000, 20000)
		a0F := float64(a0Raw) / 1000.0
		a0 := fmt.Sprintf("%.3f", a0F)
		AtRaw := limit(100, 8000)
		AtF := float64(AtRaw) / 10000.0
		At := fmt.Sprintf("%.4f", AtF)
		atRaw := limit(5000, 20000)
		atF := float64(atRaw) / 1000.0
		at := fmt.Sprintf("%.3f", atF)
		t := limit(1, 20)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B)*AtF - (float64(B)*A0F/a0F)*atF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A whole-life policy issued at age x = %s has face amount B = %s, issue insurance value A0 = %s per unit and issue annuity-due %s. At duration t = %s the future insurance value is At = %s per unit and the future annuity-due is %s. Compute the prospective net premium reserve. Round to 2 decimal places.", xS, BS, A0, a0, tS, At, at)
		explanation := fmt.Sprintf("First use equivalence at issue to get P = B A0/a0. Then the prospective reserve at duration t is B At - P times the future annuity-due. With B = %s, A0 = %s, a0 = %s, At = %s and future annuity-due %s, the reserve is %s.", BS, A0, a0, At, at, ansStr)
		params := map[string]string{
			"B":  BS,
			"A0": A0,
			"a0": a0,
			"At": At,
			"at": at,
			"t":  tS,
			"x":  xS,
		}
		return mk("res_prospective_from_issue", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_retro_components":
		P := limit(500, 10000)
		PS := strconv.Itoa(P)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		aRaw := limit(1000, 8000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		ARaw := limit(100, 2000)
		AF := float64(ARaw) / 10000.0
		A := fmt.Sprintf("%.4f", AF)
		ERaw := limit(2000, 9500)
		EF := float64(ERaw) / 10000.0
		E := fmt.Sprintf("%.4f", EF)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (float64(P)*aF - float64(B)*AF) / EF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At duration t = %s of a policy issued at age x = %s, past net premiums are P = %s per year, the past annuity-due is %s, the past term insurance value is A = %s per unit and the face amount is B = %s. The t-year pure endowment factor is %s. Compute the retrospective reserve. Round to 2 decimal places.", tS, xS, PS, a, A, BS, E)
		explanation := fmt.Sprintf("Accumulating past premiums minus past benefits and dividing by the pure endowment factor gives V = (P a - B A)/E. With P = %s, annuity-due %s, B = %s, past insurance value %s and factor %s, the retrospective reserve is %s.", PS, a, BS, A, E, ansStr)
		params := map[string]string{
			"P": PS,
			"B": BS,
			"a": a,
			"A": A,
			"E": E,
			"t": tS,
			"x": xS,
		}
		return mk("res_retro_components", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_pure_endowment_factor":
		pRaw := limit(600, 950)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := math.Pow(pF*(1.0/(1.0+iF)), float64(t))
		ansStr := roundFixed(ansVal, 6)
		question := fmt.Sprintf("For a life aged x = %s with annual survival probability p = %s and annual effective interest rate i = %s, compute the t-year pure endowment factor for t = %s years. Round to 6 decimal places.", xS, p, i, tS)
		explanation := fmt.Sprintf("The pure endowment factor is t-year survival times $v^t$, which equals $(p v)^t$ with v = 1/(1 + i). With p = %s, i = %s and t = %s, the factor is %s.", p, i, tS, ansStr)
		params := map[string]string{
			"p": p,
			"i": i,
			"t": tS,
			"x": xS,
		}
		return mk("res_pure_endowment_factor", conceptID, label, kp, question, ansStr, explanation, params)
	case "res_accum_premium":
		P := limit(500, 10000)
		PS := strconv.Itoa(P)
		aRaw := limit(1000, 10000)
		aF := float64(aRaw) / 1000.0
		a := fmt.Sprintf("%.3f", aF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		psRaw := limit(500, 950)
		psF := float64(psRaw) / 1000.0
		ps := fmt.Sprintf("%.3f", psF)
		t := limit(1, 15)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(P) * aF * math.Pow(1.0+iF, float64(t)) / psF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A policy issued at age x = %s has annual net premium P = %s and past annuity-due %s. The annual effective interest rate is i = %s, the probability of surviving to duration t = %s is ps = %s; the policy is still in force. Compute the accumulated past premiums per survivor at duration t. Round to 2 decimal places.", xS, PS, a, i, tS, ps)
		explanation := fmt.Sprintf("Accumulating the present value of past premiums to time t and dividing by survival probability gives P a $(1 + i)^t$/ps. With P = %s, annuity-due %s, i = %s, ps = %s and t = %s, the accumulated amount per survivor is %s.", PS, a, i, ps, tS, ansStr)
		params := map[string]string{
			"P":  PS,
			"a":  a,
			"i":  i,
			"ps": ps,
			"t":  tS,
			"x":  xS,
		}
		return mk("res_accum_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "rec_forward":
		Vt := limit(50, 2000)
		VtS := strconv.Itoa(Vt)
		P := limit(100, 2000)
		PS := strconv.Itoa(P)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		qRaw := limit(10, 300)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := ((float64(Vt)+float64(P))*(1.0+iF) - qF*float64(B)) / (1.0 - qF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At duration t of a policy on a life aged x + t = %s, the reserve is V = %s, the annual net premium is P = %s and the face amount is B = %s. One-year death probability is q = %s and the annual effective interest rate is i = %s. Compute next year's reserve V at t + 1 from the reserve recursion. Round to 2 decimal places.", xS, VtS, PS, BS, q, i)
		explanation := fmt.Sprintf("The one-year recursion is (V + P)(1 + i) = q B + (1 - q) $V_next$. With V = %s, P = %s, i = %s, q = %s and B = %s, solving for $V_next$ gives %s.", VtS, PS, i, q, BS, ansStr)
		params := map[string]string{
			"Vt": VtS,
			"P":  PS,
			"i":  i,
			"q":  q,
			"B":  BS,
			"x":  xS,
		}
		return mk("rec_forward", conceptID, label, kp, question, ansStr, explanation, params)
	case "rec_backward":
		Vnext := limit(100, 5000)
		VnextS := strconv.Itoa(Vnext)
		P := limit(100, 2000)
		PS := strconv.Itoa(P)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		qRaw := limit(10, 300)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (qF*float64(B)+(1.0-qF)*float64(Vnext))/(1.0+iF) - float64(P)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At duration t + 1 for a policy on a life aged x + t = %s, the reserve is $V_next$ = %s, the annual net premium is P = %s and the face amount is B = %s. One-year death probability is q = %s and the annual effective interest rate is i = %s. Compute the prior reserve V at duration t by solving the recursion backward. Round to 2 decimal places.", xS, VnextS, PS, BS, q, i)
		explanation := fmt.Sprintf("Rearranging (V + P)(1 + i) = q B + (1 - q) $V_next$ gives V = (q B + (1 - q) $V_next$)/(1 + i) - P. With $V_next$ = %s, P = %s, q = %s, B = %s and i = %s, the prior reserve is %s.", VnextS, PS, q, BS, i, ansStr)
		params := map[string]string{
			"Vnext": VnextS,
			"P":     PS,
			"i":     i,
			"q":     q,
			"B":     BS,
			"x":     xS,
		}
		return mk("rec_backward", conceptID, label, kp, question, ansStr, explanation, params)
	case "rec_mortality_charge":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		V := limit(100, 5000)
		VS := strconv.Itoa(V)
		qRaw := limit(10, 300)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := qF * (float64(B) - float64(V)) / (1.0 + iF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At duration t for a policy on a life aged x + t = %s, the face amount is B = %s, the reserve is V = %s, one-year death probability is q = %s and the annual effective interest rate is i = %s. Compute the present value of the expected mortality charge for the coming year, $(1 + i)^(-1) q (B - V)$. Round to 2 decimal places.", xS, BS, VS, q, i)
		explanation := fmt.Sprintf("The net amount at risk is B - V, so the expected present value of the mortality charge is q (B - V)/(1 + i). With B = %s, V = %s, q = %s and i = %s, the charge is %s.", BS, VS, q, i, ansStr)
		params := map[string]string{
			"B": BS,
			"V": VS,
			"q": q,
			"i": i,
			"x": xS,
		}
		return mk("rec_mortality_charge", conceptID, label, kp, question, ansStr, explanation, params)
	case "thiele_derivative":
		V := limit(100, 5000)
		VS := strconv.Itoa(V)
		deltaRaw := limit(20, 80)
		deltaF := float64(deltaRaw) / 1000.0
		delta := fmt.Sprintf("%.3f", deltaF)
		P := limit(100, 2000)
		PS := strconv.Itoa(P)
		muRaw := limit(10, 100)
		muF := float64(muRaw) / 1000.0
		mu := fmt.Sprintf("%.3f", muF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := deltaF*float64(V) + float64(P) - muF*(float64(B)-float64(V))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At duration t of a continuous policy on a life aged x + t = %s, the reserve is V = %s, the force of interest is delta = %s, the continuous premium rate is P = %s, the force of mortality is mu = %s and the death benefit is B = %s. Compute the Thiele derivative dV/dt. Round to 2 decimal places.", xS, VS, delta, PS, mu, BS)
		explanation := fmt.Sprintf("Thiele's differential equation gives dV/dt = delta V + P - mu (B - V). With V = %s, delta = %s, P = %s, mu = %s and B = %s, the derivative is %s.", VS, delta, PS, mu, BS, ansStr)
		params := map[string]string{
			"V":     VS,
			"delta": delta,
			"P":     PS,
			"mu":    mu,
			"B":     BS,
			"x":     xS,
		}
		return mk("thiele_derivative", conceptID, label, kp, question, ansStr, explanation, params)
	case "thiele_equilibrium":
		muRaw := limit(10, 100)
		muF := float64(muRaw) / 1000.0
		mu := fmt.Sprintf("%.3f", muF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		P := limit(100, 2000)
		PS := strconv.Itoa(P)
		deltaRaw := limit(20, 80)
		deltaF := float64(deltaRaw) / 1000.0
		delta := fmt.Sprintf("%.3f", deltaF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (muF*float64(B) - float64(P)) / (muF + deltaF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A continuous policy on a life aged x + t = %s has constant force of mortality mu = %s, force of interest delta = %s, continuous premium rate P = %s and death benefit B = %s. Compute the equilibrium reserve at which the Thiele derivative is zero. Round to 2 decimal places.", xS, mu, delta, PS, BS)
		explanation := fmt.Sprintf("Setting dV/dt = delta V + P - mu (B - V) equal to zero gives V = (mu B - P)/(mu + delta). With mu = %s, B = %s, P = %s and delta = %s, the equilibrium reserve is %s.", mu, BS, PS, delta, ansStr)
		params := map[string]string{
			"mu":    mu,
			"B":     BS,
			"P":     PS,
			"delta": delta,
			"x":     xS,
		}
		return mk("thiele_equilibrium", conceptID, label, kp, question, ansStr, explanation, params)
	case "thiele_solution":
		V0 := limit(100, 5000)
		V0S := strconv.Itoa(V0)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		P := limit(100, 2000)
		PS := strconv.Itoa(P)
		muRaw := limit(10, 100)
		muF := float64(muRaw) / 1000.0
		mu := fmt.Sprintf("%.3f", muF)
		deltaRaw := limit(20, 80)
		deltaF := float64(deltaRaw) / 1000.0
		delta := fmt.Sprintf("%.3f", deltaF)
		t := limit(1, 10)
		tS := strconv.Itoa(t)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		Vstar := (muF*float64(B) - float64(P)) / (muF + deltaF)
		ansVal := Vstar + (float64(V0)-Vstar)*math.Exp((muF+deltaF)*float64(t))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A continuous policy on a life aged x = %s starts with reserve V0 = %s at duration 0. The force of mortality is mu = %s, the force of interest is delta = %s, the premium rate is P = %s and the death benefit is B = %s. Using Thiele's equation with constant forces, compute the reserve at t = %s years. Round to 2 decimal places.", xS, V0S, mu, delta, PS, BS, tS)
		explanation := fmt.Sprintf("Write Vstar = (mu B - P)/(mu + delta). The linear Thiele equation has solution V(t) = Vstar + (V0 - Vstar) exp((mu + delta) t). With the given values and t = %s, the reserve is %s.", tS, ansStr)
		params := map[string]string{
			"V0":    V0S,
			"B":     BS,
			"P":     PS,
			"mu":    mu,
			"delta": delta,
			"t":     tS,
			"x":     xS,
		}
		return mk("thiele_solution", conceptID, label, kp, question, ansStr, explanation, params)
	case "hatt_two_year_var":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		q0Raw := limit(10, 200)
		q0F := float64(q0Raw) / 1000.0
		q0 := fmt.Sprintf("%.3f", q0F)
		q1Raw := limit(10, 250)
		q1F := float64(q1Raw) / 1000.0
		q1 := fmt.Sprintf("%.3f", q1F)
		V1 := limit(100, 2000)
		V1S := strconv.Itoa(V1)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		v := 1.0 / (1.0 + iF)
		ansVal := math.Pow(v, 2.0)*q0F*(1.0-q0F)*math.Pow(float64(B)-float64(V1), 2.0) + math.Pow(v, 4.0)*(1.0-q0F)*q1F*(1.0-q1F)*math.Pow(float64(B), 2.0)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A two-year term policy on a life aged x = %s pays B = %s at the end of the year of death, has reserve V1 = %s after year one and zero after year two. One-year death probabilities are q0 = %s and q1 = %s; the annual effective interest rate is i = %s. Compute the variance of the loss at issue using Hattendorff's theorem. Round to 2 decimal places.", xS, BS, V1S, q0, q1, i)
		explanation := fmt.Sprintf("Hattendorff's theorem makes the two annual loss components uncorrelated, so their variances add. The first-year term is $v^2$ q0 (1 - q0)$(B - V1)^2$ and the second-year term is $v^4$ (1 - q0) q1 (1 - q1) $B^2$, with v = 1/(1 + i). With the given values the total variance is %s.", ansStr)
		params := map[string]string{
			"B":  BS,
			"q0": q0,
			"q1": q1,
			"V1": V1S,
			"i":  i,
			"x":  xS,
		}
		return mk("hatt_two_year_var", conceptID, label, kp, question, ansStr, explanation, params)
	case "hatt_orthogonality_sum":
		v1Raw := limit(1000, 500000)
		v1F := float64(v1Raw) / 100.0
		v1 := fmt.Sprintf("%.2f", v1F)
		v2Raw := limit(1000, 500000)
		v2F := float64(v2Raw) / 100.0
		v2 := fmt.Sprintf("%.2f", v2F)
		v3Raw := limit(1000, 500000)
		v3F := float64(v3Raw) / 100.0
		v3 := fmt.Sprintf("%.2f", v3F)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := v1F + v2F + v3F
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("For a policy on a life aged x = %s, three annual allocated loss random variables have variances v1 = %s, v2 = %s and v3 = %s. By Hattendorff's theorem these annual losses are pairwise uncorrelated. Compute the variance of their sum. Round to 2 decimal places.", xS, v1, v2, v3)
		explanation := fmt.Sprintf("Pairwise zero covariance means the variance of the sum is the sum of the variances. Adding %s, %s and %s gives %s.", v1, v2, v3, ansStr)
		params := map[string]string{
			"v1": v1,
			"v2": v2,
			"v3": v3,
			"x":  xS,
		}
		return mk("hatt_orthogonality_sum", conceptID, label, kp, question, ansStr, explanation, params)
	case "hatt_one_year_var":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		V := limit(100, 2000)
		VS := strconv.Itoa(V)
		qRaw := limit(10, 250)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := math.Pow(1.0/(1.0+iF), 2.0) * qF * (1.0 - qF) * math.Pow(float64(B)-float64(V), 2.0)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("For a policy on a life aged x + t = %s, the death benefit is B = %s, the reserve at the end of the year is V = %s, one-year death probability is q = %s and the annual effective interest rate is i = %s. Compute the variance of the annual loss for this policy year. Round to 2 decimal places.", xS, BS, VS, q, i)
		explanation := fmt.Sprintf("Conditional on being alive at the start of the year, the annual loss variance is $v^2$ q (1 - q)$(B - V)^2$ with v = 1/(1 + i). With B = %s, V = %s, q = %s and i = %s, the variance is %s.", BS, VS, q, i, ansStr)
		params := map[string]string{
			"B": BS,
			"V": VS,
			"q": q,
			"i": i,
			"x": xS,
		}
		return mk("hatt_one_year_var", conceptID, label, kp, question, ansStr, explanation, params)
	case "markov_two_step":
		padRaw := limit(20, 200)
		padF := float64(padRaw) / 1000.0
		pad := fmt.Sprintf("%.3f", padF)
		pdaRaw := limit(50, 400)
		pdaF := float64(pdaRaw) / 1000.0
		pda := fmt.Sprintf("%.3f", pdaF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := padF * ((1.0 - padF) + (1.0 - pdaF))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A two-state disability model for a life aged x = %s has one-year transition probability pad = %s from active to disabled and pda = %s from disabled to active. Compute the probability of moving from active to disabled over two years. Round to 5 decimal places.", xS, pad, pda)
		explanation := fmt.Sprintf("A two-step path can stay active then become disabled, or become disabled then remain disabled, giving pad (1 - pad) + pad (1 - pda). With pad = %s and pda = %s, the probability is %s.", pad, pda, ansStr)
		params := map[string]string{
			"pad": pad,
			"pda": pda,
			"x":   xS,
		}
		return mk("markov_two_step", conceptID, label, kp, question, ansStr, explanation, params)
	case "markov_expected_duration":
		pddRaw := limit(500, 950)
		pddF := float64(pddRaw) / 1000.0
		pdd := fmt.Sprintf("%.3f", pddF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := 1.0 / (1.0 - pddF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A multi-state model for a life aged x = %s has one-year probability pdd = %s of remaining in the disabled state and otherwise leaves that state. Compute the expected number of years spent in the disabled state starting from entry. Round to 2 decimal places.", xS, pdd)
		explanation := fmt.Sprintf("The number of years in the state is geometric with leave probability 1 - pdd, so its mean is 1/(1 - pdd). With pdd = %s, the expected duration is %s years.", pdd, ansStr)
		params := map[string]string{
			"pdd": pdd,
			"x":   xS,
		}
		return mk("markov_expected_duration", conceptID, label, kp, question, ansStr, explanation, params)
	case "markov_benefit_epv":
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		padRaw := limit(20, 200)
		padF := float64(padRaw) / 1000.0
		pad := fmt.Sprintf("%.3f", padF)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(B) * (1.0 / (1.0 + iF)) * padF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("In a multi-state model for a life aged x = %s, a disability benefit B = %s is paid at the end of the year if the life moves from active to disabled during that year. The one-year transition probability is pad = %s and the annual effective interest rate is i = %s. Compute the present value of that one-year disability benefit. Round to 2 decimal places.", xS, BS, pad, i)
		explanation := fmt.Sprintf("The expected discounted benefit for the year is B v pad with v = 1/(1 + i). With B = %s, pad = %s and i = %s, the present value is %s.", BS, pad, i, ansStr)
		params := map[string]string{
			"B":   BS,
			"pad": pad,
			"i":   i,
			"x":   xS,
		}
		return mk("markov_benefit_epv", conceptID, label, kp, question, ansStr, explanation, params)
	case "profit_annual":
		V0 := limit(100, 5000)
		V0S := strconv.Itoa(V0)
		G := limit(100, 2000)
		GS := strconv.Itoa(G)
		E := limit(5, 500)
		ES := strconv.Itoa(E)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		qRaw := limit(10, 200)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		V1 := limit(100, 5000)
		V1S := strconv.Itoa(V1)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := (float64(V0)+float64(G)-float64(E))*(1.0+iF) - qF*float64(B) - (1.0-qF)*float64(V1)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("In a profit test for a policy on a life aged x = %s, the starting reserve is V0 = %s, gross premium is G = %s, expense is E = %s, interest rate is i = %s, one-year death probability is q = %s, death benefit is B = %s and ending reserve is V1 = %s. Compute the annual profit. Round to 2 decimal places.", xS, V0S, GS, ES, i, q, BS, V1S)
		explanation := fmt.Sprintf("The annual profit is (V0 + G - E)(1 + i) minus q B minus (1 - q) V1. Substituting V0 = %s, G = %s, E = %s, i = %s, q = %s, B = %s and V1 = %s gives %s.", V0S, GS, ES, i, q, BS, V1S, ansStr)
		params := map[string]string{
			"V0": V0S,
			"G":  GS,
			"E":  ES,
			"i":  i,
			"q":  q,
			"B":  BS,
			"V1": V1S,
			"x":  xS,
		}
		return mk("profit_annual", conceptID, label, kp, question, ansStr, explanation, params)
	case "profit_pv_signature":
		pr1 := limit(100, 5000)
		pr1S := strconv.Itoa(pr1)
		pr2 := limit(100, 5000)
		pr2S := strconv.Itoa(pr2)
		pr3 := limit(100, 5000)
		pr3S := strconv.Itoa(pr3)
		iRaw := limit(20, 100)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := float64(pr1)/(1.0+iF) + float64(pr2)/math.Pow(1.0+iF, 2.0) + float64(pr3)/math.Pow(1.0+iF, 3.0)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A profit test for a policy on a life aged x = %s projects profits pr1 = %s at the end of year 1, pr2 = %s at the end of year 2 and pr3 = %s at the end of year 3. The risk discount rate is i = %s. Compute the present value of the profit signature. Round to 2 decimal places.", xS, pr1S, pr2S, pr3S, i)
		explanation := fmt.Sprintf("Discounting each profit by $v^t$ with v = 1/(1 + i) gives pr1 v + pr2 $v^2$ + pr3 $v^3$. With profits %s, %s and %s and i = %s, the present value is %s.", pr1S, pr2S, pr3S, i, ansStr)
		params := map[string]string{
			"pr1": pr1S,
			"pr2": pr2S,
			"pr3": pr3S,
			"i":   i,
			"x":   xS,
		}
		return mk("profit_pv_signature", conceptID, label, kp, question, ansStr, explanation, params)
	case "profit_asset_share":
		AS0 := limit(100, 5000)
		AS0S := strconv.Itoa(AS0)
		G := limit(100, 2000)
		GS := strconv.Itoa(G)
		E := limit(5, 500)
		ES := strconv.Itoa(E)
		iRaw := limit(20, 80)
		iF := float64(iRaw) / 1000.0
		i := fmt.Sprintf("%.3f", iF)
		qRaw := limit(10, 200)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		B := limit(10000, 200000)
		BS := strconv.Itoa(B)
		x := limit(20, 70)
		xS := strconv.Itoa(x)
		ansVal := ((float64(AS0)+float64(G)-float64(E))*(1.0+iF) - qF*float64(B)) / (1.0 - qF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("At the start of a policy year for a life aged x = %s, the asset share is AS0 = %s, premium is G = %s and expense is E = %s. Interest rate is i = %s, one-year death probability is q = %s and death benefit is B = %s. Compute the end-of-year asset share per surviving policy. Round to 2 decimal places.", xS, AS0S, GS, ES, i, q, BS)
		explanation := fmt.Sprintf("Rolling forward the asset share gives (AS0 + G - E)(1 + i) minus q B, all divided by survival probability 1 - q. With the given values the asset share is %s.", ansStr)
		params := map[string]string{
			"AS0": AS0S,
			"G":   GS,
			"E":   ES,
			"i":   i,
			"q":   q,
			"B":   BS,
			"x":   xS,
		}
		return mk("profit_asset_share", conceptID, label, kp, question, ansStr, explanation, params)
	case "fs_expected_loss":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		ansVal := float64(n) * lamF * float64(theta)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A portfolio contains n = %s independent policies. Each policy has Poisson claim count with mean lambda = %s and exponential claim severity with mean theta = %s. Compute the expected aggregate claim amount for the portfolio. Round to 2 decimal places.", nS, lam, thetaS)
		explanation := fmt.Sprintf("For each policy the expected aggregate claim is lambda times theta, and independence sums expectations across the n policies. With n = %s, lambda = %s and theta = %s, the expected aggregate loss is %s.", nS, lam, thetaS, ansStr)
		params := map[string]string{
			"n":     nS,
			"lam":   lam,
			"theta": thetaS,
		}
		return mk("fs_expected_loss", conceptID, label, kp, question, ansStr, explanation, params)
	case "fs_variance_aggregate":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		ansVal := float64(n) * 2.0 * lamF * float64(theta) * float64(theta)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A portfolio contains n = %s independent policies. Each policy has Poisson claim count with mean lambda = %s and exponential claim severity with mean theta = %s. Compute the variance of the portfolio aggregate claim amount. Round to 2 decimal places.", nS, lam, thetaS)
		explanation := fmt.Sprintf("For one policy the variance is lambda times the severity second moment, and an exponential severity with mean theta has second moment 2 $theta^2$. Multiplying by n = %s with lambda = %s and theta = %s gives variance %s.", nS, lam, thetaS, ansStr)
		params := map[string]string{
			"n":     nS,
			"lam":   lam,
			"theta": thetaS,
		}
		return mk("fs_variance_aggregate", conceptID, label, kp, question, ansStr, explanation, params)
	case "fs_excess_over_d":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(50, 5000)
		dS := strconv.Itoa(d)
		ansVal := float64(n) * lamF * float64(theta) * math.Exp(-float64(d)/float64(theta))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A portfolio has n = %s independent policies, each with Poisson claim count mean lambda = %s and exponential claim severity mean theta = %s. Every claim is subject to an ordinary deductible d = %s. Compute the expected aggregate amount paid by the insurer after the deductible. Round to 2 decimal places.", nS, lam, thetaS, dS)
		explanation := fmt.Sprintf("For an exponential severity the expected payment above deductible d is theta exp(-d/theta), so the portfolio expectation is n lambda theta exp(-d/theta). With n = %s, lambda = %s, theta = %s and d = %s, the expected payment is %s.", nS, lam, thetaS, dS, ansStr)
		params := map[string]string{
			"n":     nS,
			"lam":   lam,
			"theta": thetaS,
			"d":     dS,
		}
		return mk("fs_excess_over_d", conceptID, label, kp, question, ansStr, explanation, params)
	case "ind_mean_homog":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		qRaw := limit(10, 250)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		c := limit(1000, 50000)
		cS := strconv.Itoa(c)
		ansVal := float64(n) * qF * float64(c)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A portfolio has n = %s independent homogeneous policies. Each policy generates a claim with probability q = %s and the claim amount is fixed at c = %s when it occurs. Compute the expected aggregate loss. Round to 2 decimal places.", nS, q, cS)
		explanation := fmt.Sprintf("Each policy has expected loss q c and independence sums expectations, so the portfolio mean is n q c. With n = %s, q = %s and c = %s, the expected aggregate loss is %s.", nS, q, cS, ansStr)
		params := map[string]string{
			"n": nS,
			"q": q,
			"c": cS,
		}
		return mk("ind_mean_homog", conceptID, label, kp, question, ansStr, explanation, params)
	case "ind_var_homog":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		qRaw := limit(10, 250)
		qF := float64(qRaw) / 1000.0
		q := fmt.Sprintf("%.3f", qF)
		c := limit(1000, 50000)
		cS := strconv.Itoa(c)
		ansVal := float64(n) * qF * (1.0 - qF) * float64(c) * float64(c)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A portfolio has n = %s independent homogeneous policies. Each policy generates a fixed claim amount c = %s with probability q = %s and zero otherwise. Compute the variance of aggregate loss. Round to 2 decimal places.", nS, cS, q)
		explanation := fmt.Sprintf("Each policy has variance q (1 - q) $c^2$ and independence sums variances, so the portfolio variance is n q (1 - q) $c^2$. With n = %s, q = %s and c = %s, the variance is %s.", nS, q, cS, ansStr)
		params := map[string]string{
			"n": nS,
			"q": q,
			"c": cS,
		}
		return mk("ind_var_homog", conceptID, label, kp, question, ansStr, explanation, params)
	case "ind_two_class":
		n1 := limit(10, 300)
		n1S := strconv.Itoa(n1)
		q1Raw := limit(10, 200)
		q1F := float64(q1Raw) / 1000.0
		q1 := fmt.Sprintf("%.3f", q1F)
		c1 := limit(1000, 50000)
		c1S := strconv.Itoa(c1)
		n2 := limit(10, 300)
		n2S := strconv.Itoa(n2)
		q2Raw := limit(10, 200)
		q2F := float64(q2Raw) / 1000.0
		q2 := fmt.Sprintf("%.3f", q2F)
		c2 := limit(1000, 50000)
		c2S := strconv.Itoa(c2)
		ansVal := float64(n1)*q1F*float64(c1) + float64(n2)*q2F*float64(c2)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("An individual risk portfolio has two independent classes. Class 1 has n1 = %s policies with claim probability q1 = %s and fixed claim c1 = %s. Class 2 has n2 = %s policies with claim probability q2 = %s and fixed claim c2 = %s. Compute the expected aggregate loss. Round to 2 decimal places.", n1S, q1, c1S, n2S, q2, c2S)
		explanation := fmt.Sprintf("Expected aggregate loss adds the class means n1 q1 c1 and n2 q2 c2. With the given class sizes, probabilities and claim amounts, the total expected loss is %s.", ansStr)
		params := map[string]string{
			"n1": n1S,
			"q1": q1,
			"c1": c1S,
			"n2": n2S,
			"q2": q2,
			"c2": c2S,
		}
		return mk("ind_two_class", conceptID, label, kp, question, ansStr, explanation, params)
	case "coll_variance_general":
		mNRaw := limit(50, 2000)
		mNF := float64(mNRaw) / 100.0
		mN := fmt.Sprintf("%.2f", mNF)
		vNRaw := limit(50, 5000)
		vNF := float64(vNRaw) / 100.0
		vN := fmt.Sprintf("%.2f", vNF)
		mX := limit(500, 5000)
		mXS := strconv.Itoa(mX)
		vX := limit(500, 5000)
		vXS := strconv.Itoa(vX)
		ansVal := mNF*float64(vX) + vNF*float64(mX)*float64(mX)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("In a collective risk model the claim count has mean mN = %s and variance vN = %s. Independent claim severity has mean mX = %s and variance vX = %s. Compute the variance of aggregate claims. Round to 2 decimal places.", mN, vN, mXS, vXS)
		explanation := fmt.Sprintf("The law of total variance gives $Var(S) = E[N] Var(X) + Var(N) E[X]^2$. Substituting mN = %s, vN = %s, mX = %s and vX = %s yields %s.", mN, vN, mXS, vXS, ansStr)
		params := map[string]string{
			"mN": mN,
			"vN": vN,
			"mX": mXS,
			"vX": vXS,
		}
		return mk("coll_variance_general", conceptID, label, kp, question, ansStr, explanation, params)
	case "coll_poisson_gamma_var":
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		alpha := limit(1, 10)
		alphaS := strconv.Itoa(alpha)
		theta := limit(100, 1000)
		thetaS := strconv.Itoa(theta)
		ansVal := lamF * float64(alpha) * float64(alpha+1) * float64(theta) * float64(theta)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate claims form a compound Poisson model with Poisson frequency mean lambda = %s and gamma severity with shape alpha = %s and scale theta = %s. Compute the variance of aggregate claims. Round to 2 decimal places.", lam, alphaS, thetaS)
		explanation := fmt.Sprintf("A gamma severity with shape alpha and scale theta has mean alpha theta and variance alpha $theta^2$, so its second moment is alpha (alpha + 1) $theta^2$. Compound Poisson variance equals lambda times the severity second moment, giving %s for lambda = %s, alpha = %s and theta = %s.", ansStr, lam, alphaS, thetaS)
		params := map[string]string{
			"lam":   lam,
			"alpha": alphaS,
			"theta": thetaS,
		}
		return mk("coll_poisson_gamma_var", conceptID, label, kp, question, ansStr, explanation, params)
	case "coll_zero_prob":
		n := limit(10, 100)
		nS := strconv.Itoa(n)
		lamRaw := limit(50, 500)
		lamF := float64(lamRaw) / 10000.0
		lam := fmt.Sprintf("%.4f", lamF)
		ansVal := math.Exp(-float64(n) * lamF)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A portfolio has n = %s independent policies, each with Poisson claim count mean lambda = %s per policy per year. Compute the probability that the portfolio has zero claims in a year. Round to 4 decimal places.", nS, lam)
		explanation := fmt.Sprintf("The sum of independent Poisson counts has mean n lambda, so the probability of zero claims is exp(-n lambda). With n = %s and lambda = %s, the probability is %s.", nS, lam, ansStr)
		params := map[string]string{
			"n":   nS,
			"lam": lam,
		}
		return mk("coll_zero_prob", conceptID, label, kp, question, ansStr, explanation, params)
	case "cp_sum_mean":
		lam1Raw := limit(50, 500)
		lam1F := float64(lam1Raw) / 100.0
		lam1 := fmt.Sprintf("%.2f", lam1F)
		mu1 := limit(500, 5000)
		mu1S := strconv.Itoa(mu1)
		lam2Raw := limit(50, 500)
		lam2F := float64(lam2Raw) / 100.0
		lam2 := fmt.Sprintf("%.2f", lam2F)
		mu2 := limit(500, 5000)
		mu2S := strconv.Itoa(mu2)
		ansVal := lam1F*float64(mu1) + lam2F*float64(mu2)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Two independent compound Poisson portfolios are combined. Portfolio 1 has rate lambda1 = %s and exponential severity mean mu1 = %s. Portfolio 2 has rate lambda2 = %s and exponential severity mean mu2 = %s. Compute the expected aggregate loss of the combined portfolio. Round to 2 decimal places.", lam1, mu1S, lam2, mu2S)
		explanation := fmt.Sprintf("The combined model is compound Poisson with rate lambda1 + lambda2 and a severity mixture, so its mean is lambda1 mu1 + lambda2 mu2. With the given rates and means the expected combined loss is %s.", ansStr)
		params := map[string]string{
			"lam1": lam1,
			"mu1":  mu1S,
			"lam2": lam2,
			"mu2":  mu2S,
		}
		return mk("cp_sum_mean", conceptID, label, kp, question, ansStr, explanation, params)
	case "cp_sum_variance":
		lam1Raw := limit(50, 500)
		lam1F := float64(lam1Raw) / 100.0
		lam1 := fmt.Sprintf("%.2f", lam1F)
		theta1 := limit(500, 5000)
		theta1S := strconv.Itoa(theta1)
		lam2Raw := limit(50, 500)
		lam2F := float64(lam2Raw) / 100.0
		lam2 := fmt.Sprintf("%.2f", lam2F)
		theta2 := limit(500, 5000)
		theta2S := strconv.Itoa(theta2)
		ansVal := lam1F*2.0*float64(theta1)*float64(theta1) + lam2F*2.0*float64(theta2)*float64(theta2)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Two independent compound Poisson portfolios are combined. Portfolio 1 has rate lambda1 = %s and exponential severity mean theta1 = %s. Portfolio 2 has rate lambda2 = %s and exponential severity mean theta2 = %s. Compute the variance of the combined aggregate loss. Round to 2 decimal places.", lam1, theta1S, lam2, theta2S)
		explanation := fmt.Sprintf("Independent variances add, and for exponential severity the second moment is 2 $theta^2$, so each compound Poisson variance is lambda times 2 $theta^2$. Summing with lambda1 = %s, theta1 = %s, lambda2 = %s and theta2 = %s gives %s.", lam1, theta1S, lam2, theta2S, ansStr)
		params := map[string]string{
			"lam1":   lam1,
			"theta1": theta1S,
			"lam2":   lam2,
			"theta2": theta2S,
		}
		return mk("cp_sum_variance", conceptID, label, kp, question, ansStr, explanation, params)
	case "cp_thin_mean":
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		pRaw := limit(100, 900)
		pF := float64(pRaw) / 1000.0
		p := fmt.Sprintf("%.3f", pF)
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		ansVal := lamF * pF * float64(mu)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A compound Poisson loss process has rate lambda = %s and claim amounts with mean mu = %s. Each claim is independently classified as type A with probability p = %s, which thins the process. Compute the expected aggregate loss of type A claims only. Round to 2 decimal places.", lam, muS, p)
		explanation := fmt.Sprintf("Thinning makes type A claims compound Poisson with rate lambda p, so their expected aggregate loss is lambda p mu. With lambda = %s, p = %s and mu = %s, the expected loss is %s.", lam, p, muS, ansStr)
		params := map[string]string{
			"lam": lam,
			"p":   p,
			"mu":  muS,
		}
		return mk("cp_thin_mean", conceptID, label, kp, question, ansStr, explanation, params)
	case "nb_freq_variance":
		alpha := limit(1, 50)
		alphaS := strconv.Itoa(alpha)
		thetaRaw := limit(10, 500)
		thetaF := float64(thetaRaw) / 100.0
		theta := fmt.Sprintf("%.2f", thetaF)
		ansVal := float64(alpha) * thetaF * (1.0 + thetaF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Claim frequency N is a Poisson-gamma mixture: conditional on lambda, N is Poisson with mean lambda; lambda follows a gamma distribution with shape alpha = %s and scale theta = %s. Compute the variance of N. Round to 2 decimal places.", alphaS, theta)
		explanation := fmt.Sprintf("Poisson-gamma mixing gives a negative binomial frequency with mean alpha theta and variance alpha theta (1 + theta). With alpha = %s and theta = %s, the variance is %s.", alphaS, theta, ansStr)
		params := map[string]string{
			"alpha": alphaS,
			"theta": theta,
		}
		return mk("nb_freq_variance", conceptID, label, kp, question, ansStr, explanation, params)
	case "nb_aggregate_variance":
		alpha := limit(1, 50)
		alphaS := strconv.Itoa(alpha)
		thetaRaw := limit(10, 500)
		thetaF := float64(thetaRaw) / 100.0
		theta := fmt.Sprintf("%.2f", thetaF)
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		sigma := limit(500, 5000)
		sigmaS := strconv.Itoa(sigma)
		ansVal := float64(alpha)*thetaF*float64(sigma)*float64(sigma) + float64(alpha)*thetaF*(1.0+thetaF)*float64(mu)*float64(mu)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate claims have frequency N from a Poisson-gamma mixture with shape alpha = %s and scale theta = %s. Independent severity has mean mu = %s and standard deviation sigma = %s. Compute the variance of aggregate claims. Round to 2 decimal places.", alphaS, theta, muS, sigmaS)
		explanation := fmt.Sprintf("The frequency has mean alpha theta and variance alpha theta (1 + theta), so the compound variance is mean times severity variance plus frequency variance times mean severity squared. With alpha = %s, theta = %s, mu = %s and sigma = %s, the variance is %s.", alphaS, theta, muS, sigmaS, ansStr)
		params := map[string]string{
			"alpha": alphaS,
			"theta": theta,
			"mu":    muS,
			"sigma": sigmaS,
		}
		return mk("nb_aggregate_variance", conceptID, label, kp, question, ansStr, explanation, params)
	case "nb_zero_prob":
		alpha := limit(1, 6)
		alphaS := strconv.Itoa(alpha)
		thetaRaw := limit(100, 2000)
		thetaF := float64(thetaRaw) / 1000.0
		theta := fmt.Sprintf("%.3f", thetaF)
		ansVal := math.Pow(1.0+thetaF, -float64(alpha))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Claim frequency N follows a Poisson-gamma mixture with gamma shape alpha = %s and scale theta = %s, so N has a negative binomial distribution. Compute the probability that N equals zero. Round to 5 decimal places.", alphaS, theta)
		explanation := fmt.Sprintf("Averaging the Poisson zero probability exp(-lambda) over a gamma mixing distribution gives $(1 + theta)^(-alpha)$. With alpha = %s and theta = %s, the zero-claim probability is %s.", alphaS, theta, ansStr)
		params := map[string]string{
			"alpha": alphaS,
			"theta": theta,
		}
		return mk("nb_zero_prob", conceptID, label, kp, question, ansStr, explanation, params)
	case "panjer_poisson_P2":
		lamRaw := limit(50, 400)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		f1Raw := limit(10, 90)
		f1F := float64(f1Raw) / 100.0
		f1 := fmt.Sprintf("%.2f", f1F)
		P0 := math.Exp(-lamF)
		P1 := lamF * f1F * P0
		ansVal := 0.5*lamF*f1F*P1 + lamF*(1.0-f1F)*P0
		ansStr := roundFixed(ansVal, 6)
		question := fmt.Sprintf("Aggregate claims S follow a compound Poisson model with rate lambda = %s. Each claim severity is 1 with probability f1 = %s and 2 with probability 1 - f1. Apply the Panjer recursion to compute P(S = 2). Round to 6 decimal places.", lam, f1)
		explanation := fmt.Sprintf("For Poisson frequency the Panjer parameters are a = 0 and b = lambda. Recursion gives P(S = 0) = exp(-lambda), P(S = 1) = lambda f1 P(S = 0) and P(S = 2) = (lambda/2) f1 P(S = 1) + lambda (1 - f1) P(S = 0). With lambda = %s and f1 = %s, P(S = 2) is %s.", lam, f1, ansStr)
		params := map[string]string{
			"lam": lam,
			"f1":  f1,
		}
		return mk("panjer_poisson_P2", conceptID, label, kp, question, ansStr, explanation, params)
	case "panjer_nb_P2":
		r := limit(1, 5)
		rS := strconv.Itoa(r)
		pRaw := limit(20, 80)
		pF := float64(pRaw) / 100.0
		p := fmt.Sprintf("%.2f", pF)
		f1Raw := limit(10, 90)
		f1F := float64(f1Raw) / 100.0
		f1 := fmt.Sprintf("%.2f", f1F)
		P0 := math.Pow(pF, float64(r))
		a := 1.0 - pF
		b := float64(r-1) * (1.0 - pF)
		P1 := (a + b) * f1F * P0
		ansVal := (a+b/2.0)*f1F*P1 + (a+b)*(1.0-f1F)*P0
		ansStr := roundFixed(ansVal, 6)
		question := fmt.Sprintf("Aggregate claims S follow a compound negative binomial model with shape r = %s and scale parameter yielding success probability p = %s. Each claim severity is 1 with probability f1 = %s and 2 with probability 1 - f1. Apply the Panjer recursion to compute P(S = 2). Round to 6 decimal places.", rS, p, f1)
		explanation := fmt.Sprintf("For negative binomial frequency the Panjer parameters are a = 1 - p and b = (r - 1)(1 - p). Starting from P(S = 0) = $p^r$, the recursion gives P(S = 1) = (a + b) f1 P(S = 0) and P(S = 2) = (a + b/2) f1 P(S = 1) + (a + b)(1 - f1) P(S = 0). With r = %s, p = %s and f1 = %s, the result is %s.", rS, p, f1, ansStr)
		params := map[string]string{
			"r":  rS,
			"p":  p,
			"f1": f1,
		}
		return mk("panjer_nb_P2", conceptID, label, kp, question, ansStr, explanation, params)
	case "panjer_binomial_P2":
		n := limit(2, 20)
		nS := strconv.Itoa(n)
		pRaw := limit(10, 80)
		pF := float64(pRaw) / 100.0
		p := fmt.Sprintf("%.2f", pF)
		f1Raw := limit(10, 90)
		f1F := float64(f1Raw) / 100.0
		f1 := fmt.Sprintf("%.2f", f1F)
		P0 := math.Pow(1.0-pF, float64(n))
		a := -pF / (1.0 - pF)
		b := float64(n+1) * pF / (1.0 - pF)
		P1 := (a + b) * f1F * P0
		ansVal := (a+b/2.0)*f1F*P1 + (a+b)*(1.0-f1F)*P0
		ansStr := roundFixed(ansVal, 6)
		question := fmt.Sprintf("Aggregate claims S follow a compound binomial model with claim count Binomial(n, p) where n = %s and p = %s. Each claim severity is 1 with probability f1 = %s and 2 with probability 1 - f1. Apply the Panjer recursion to compute P(S = 2). Round to 6 decimal places.", nS, p, f1)
		explanation := fmt.Sprintf("For binomial frequency the Panjer parameters are a = -p/(1 - p) and b = (n + 1)p/(1 - p). With P(S = 0) = $(1 - p)^n$, the recursion gives P(S = 1) = (a + b) f1 P(S = 0) and P(S = 2) = (a + b/2) f1 P(S = 1) + (a + b)(1 - f1) P(S = 0). With n = %s, p = %s and f1 = %s, the result is %s.", nS, p, f1, ansStr)
		params := map[string]string{
			"n":  nS,
			"p":  p,
			"f1": f1,
		}
		return mk("panjer_binomial_P2", conceptID, label, kp, question, ansStr, explanation, params)
	case "ded_ordinary_payment":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(50, 5000)
		dS := strconv.Itoa(d)
		ansVal := float64(n) * float64(theta) * math.Exp(-float64(d)/float64(theta))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A risk has expected claim count n = %s per year and exponential claim severity with mean theta = %s. Each claim carries an ordinary deductible d = %s, so the insurer pays the excess above d. Compute the expected annual insurer payment. Round to 2 decimal places.", nS, thetaS, dS)
		explanation := fmt.Sprintf("For exponential severity the expected payment per claim above an ordinary deductible is theta exp(-d/theta), so the annual expected payment is n theta exp(-d/theta). With n = %s, theta = %s and d = %s, this is %s.", nS, thetaS, dS, ansStr)
		params := map[string]string{
			"n":     nS,
			"theta": thetaS,
			"d":     dS,
		}
		return mk("ded_ordinary_payment", conceptID, label, kp, question, ansStr, explanation, params)
	case "ded_franchise_payment":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(50, 5000)
		dS := strconv.Itoa(d)
		ansVal := float64(n) * (float64(d) + float64(theta)) * math.Exp(-float64(d)/float64(theta))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A risk has expected claim count n = %s per year and exponential claim severity with mean theta = %s. Each claim carries a franchise deductible d = %s: a claim below d pays zero and a claim above d pays the full claim. Compute the expected annual insurer payment. Round to 2 decimal places.", nS, thetaS, dS)
		explanation := fmt.Sprintf("For exponential severity the expected payment under a franchise deductible is E[X times indicator X > d] = (d + theta) exp(-d/theta). Multiplying by n = %s with theta = %s and d = %s gives %s.", nS, thetaS, dS, ansStr)
		params := map[string]string{
			"n":     nS,
			"theta": thetaS,
			"d":     dS,
		}
		return mk("ded_franchise_payment", conceptID, label, kp, question, ansStr, explanation, params)
	case "ded_ler":
		theta := limit(100, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(100, 5000)
		dS := strconv.Itoa(d)
		ansVal := 1.0 - math.Exp(-float64(d)/float64(theta))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. An ordinary deductible d = %s is applied to each loss. Compute the loss elimination ratio, defined as expected eliminated loss divided by expected ground-up loss. Round to 5 decimal places.", thetaS, dS)
		explanation := fmt.Sprintf("For exponential severity the expected eliminated loss is theta (1 - exp(-d/theta)) while expected ground-up loss is theta, so the loss elimination ratio is 1 - exp(-d/theta). With theta = %s and d = %s, the ratio is %s.", thetaS, dS, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"d":     dS,
		}
		return mk("ded_ler", conceptID, label, kp, question, ansStr, explanation, params)
	case "limit_lev":
		theta := limit(100, 5000)
		thetaS := strconv.Itoa(theta)
		u := limit(100, 5000)
		uS := strconv.Itoa(u)
		ansVal := float64(theta) * (1.0 - math.Exp(-float64(u)/float64(theta)))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. A policy limit caps each loss at u = %s. Compute the limited expected value E[min(X, u)]. Round to 2 decimal places.", thetaS, uS)
		explanation := fmt.Sprintf("For exponential severity the limited expected value at limit u is theta (1 - exp(-u/theta)). With theta = %s and u = %s, the limited expected value is %s.", thetaS, uS, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"u":     uS,
		}
		return mk("limit_lev", conceptID, label, kp, question, ansStr, explanation, params)
	case "limit_ded_limit":
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(50, 2000)
		dS := strconv.Itoa(d)
		u := limit(100, 5000)
		uS := strconv.Itoa(u)
		ansVal := float64(theta) * (math.Exp(-float64(d)/float64(theta)) - math.Exp(-float64(u)/float64(theta)))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. A policy has an ordinary deductible d = %s and a maximum covered loss u = %s, so the insurer pays the excess of loss over d up to the point where loss reaches u. Compute the expected insurer payment per loss. Round to 2 decimal places.", thetaS, dS, uS)
		explanation := fmt.Sprintf("The payment is the ordinary deductible layer expected payment minus the layer above u, which for exponential severity equals theta [exp(-d/theta) - exp(-u/theta)]. With theta = %s, d = %s and u = %s, the expected payment is %s.", thetaS, dS, uS, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"d":     dS,
			"u":     uS,
		}
		return mk("limit_ded_limit", conceptID, label, kp, question, ansStr, explanation, params)
	case "limit_coinsurance":
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		d := limit(50, 2000)
		dS := strconv.Itoa(d)
		cRaw := limit(10, 90)
		cF := float64(cRaw) / 100.0
		c := fmt.Sprintf("%.2f", cF)
		ansVal := cF * float64(theta) * math.Exp(-float64(d)/float64(theta))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. The policy applies an ordinary deductible d = %s and a coinsurance share c = %s of the remaining loss. Compute the expected insurer payment per loss. Round to 2 decimal places.", thetaS, dS, c)
		explanation := fmt.Sprintf("The insurer pays coinsurance share c of the excess above d, whose expectation for exponential severity is theta exp(-d/theta). With theta = %s, d = %s and c = %s, the expected payment is %s.", thetaS, dS, c, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"d":     dS,
			"c":     c,
		}
		return mk("limit_coinsurance", conceptID, label, kp, question, ansStr, explanation, params)
	case "re_quota_share":
		E := limit(10000, 1000000)
		ES := strconv.Itoa(E)
		q := limit(10, 90)
		qS := strconv.Itoa(q)
		ansVal := float64(E) * float64(q) / 100.0
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A primary portfolio has expected ground-up aggregate loss E = %s. A quota-share treaty cedes q = %s percent of every loss to a reinsurer. Compute the reinsurer expected loss. Round to 2 decimal places.", ES, qS)
		explanation := fmt.Sprintf("The reinsurer receives share q/100 of every claim, so its expected loss is (q/100) times E. With E = %s and q = %s percent, the reinsurer expected loss is %s.", ES, qS, ansStr)
		params := map[string]string{
			"E": ES,
			"q": qS,
		}
		return mk("re_quota_share", conceptID, label, kp, question, ansStr, explanation, params)
	case "re_xl_recovery":
		n := limit(10, 500)
		nS := strconv.Itoa(n)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		a := limit(50, 3000)
		aS := strconv.Itoa(a)
		L := limit(50, 3000)
		LS := strconv.Itoa(L)
		ansVal := float64(n) * float64(theta) * (math.Exp(-float64(a)/float64(theta)) - math.Exp(-float64(a+L)/float64(theta)))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A primary insurer expects n = %s claims with exponential severity mean theta = %s. A per-loss excess-of-loss treaty attaches at a = %s with cover limit L = %s. Compute the expected aggregate reinsurance recovery. Round to 2 decimal places.", nS, thetaS, aS, LS)
		explanation := fmt.Sprintf("For one exponential loss the expected recovery on the layer from a to a + L is theta [exp(-a/theta) - exp(-(a + L)/theta)]. Multiplying by n = %s with theta = %s, a = %s and L = %s gives %s.", nS, thetaS, aS, LS, ansStr)
		params := map[string]string{
			"n":     nS,
			"theta": thetaS,
			"a":     aS,
			"L":     LS,
		}
		return mk("re_xl_recovery", conceptID, label, kp, question, ansStr, explanation, params)
	case "re_quota_xl":
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		a := limit(50, 2000)
		aS := strconv.Itoa(a)
		L := limit(50, 2000)
		LS := strconv.Itoa(L)
		qRaw := limit(10, 90)
		qF := float64(qRaw) / 100.0
		q := fmt.Sprintf("%.2f", qF)
		ansVal := qF * float64(theta) * (math.Exp(-float64(a)/float64(theta)) - math.Exp(-float64(a+L)/float64(theta)))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A single exponential claim has severity mean theta = %s. A treaty attaches an excess-of-loss layer at a = %s with cover limit L = %s, and the reinsurer also cedes a quota-share fraction q = %s of that layer payment. Compute the expected payment by the quota-share reinsurer per loss. Round to 2 decimal places.", thetaS, aS, LS, q)
		explanation := fmt.Sprintf("The expected excess-of-loss recovery per loss is theta [exp(-a/theta) - exp(-(a + L)/theta)], and the quota share takes fraction q of it. With theta = %s, a = %s, L = %s and q = %s, the expected payment is %s.", thetaS, aS, LS, q, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"a":     aS,
			"L":     LS,
			"q":     q,
		}
		return mk("re_quota_xl", conceptID, label, kp, question, ansStr, explanation, params)
	case "sl_exp_recovery":
		mu := limit(10000, 1000000)
		muS := strconv.Itoa(mu)
		A := limit(1000, 100000)
		AS := strconv.Itoa(A)
		ansVal := float64(mu) * math.Exp(-float64(A)/float64(mu))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate annual loss S is modeled as exponential with mean mu = %s. An aggregate stop-loss treaty attaches at A = %s and pays max(S - A, 0). Compute the expected reinsurance recovery. Round to 2 decimal places.", muS, AS)
		explanation := fmt.Sprintf("For an exponential aggregate with mean mu the stop-loss transform is mu exp(-A/mu). With mu = %s and attachment A = %s, the expected recovery is %s.", muS, AS, ansStr)
		params := map[string]string{
			"mu": muS,
			"A":  AS,
		}
		return mk("sl_exp_recovery", conceptID, label, kp, question, ansStr, explanation, params)
	case "sl_lev_premium":
		E_total := limit(100000, 1000000)
		E_totalS := strconv.Itoa(E_total)
		SL := limit(10000, 90000)
		SLS := strconv.Itoa(SL)
		ansVal := float64(E_total) - float64(SL)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("An aggregate loss variable has ground-up expected loss $E_total$ = %s. At a stop-loss attachment A, the stop-loss premium E[max(S - A, 0)] equals SL = %s. Use the stop-loss identity to compute the limited expected value E[min(S, A)]. Round to 2 decimal places.", E_totalS, SLS)
		explanation := fmt.Sprintf("The stop-loss identity states E[(S - A)+] = E[S] - E[min(S, A)], so the limited expected value equals E[S] minus the stop-loss premium. Subtracting SL = %s from $E_total$ = %s gives %s.", SLS, E_totalS, ansStr)
		params := map[string]string{
			"E_total": E_totalS,
			"SL":      SLS,
		}
		return mk("sl_lev_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "sl_two_point":
		p0Raw := limit(10, 80)
		p0F := float64(p0Raw) / 100.0
		p0 := fmt.Sprintf("%.2f", p0F)
		L := limit(5000, 100000)
		LS := strconv.Itoa(L)
		A := limit(100, 4900)
		AS := strconv.Itoa(A)
		ansVal := (1.0 - p0F) * (float64(L) - float64(A))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate annual loss equals 0 with probability p0 = %s and equals L = %s with probability 1 - p0. An aggregate stop-loss treaty attaches at A = %s with A below L. Compute the expected stop-loss recovery max(S - A, 0). Round to 2 decimal places.", p0, LS, AS)
		explanation := fmt.Sprintf("The recovery is zero when S = 0 and equals L - A when S = L, so its expectation is (1 - p0)(L - A). With p0 = %s, L = %s and A = %s, the expected recovery is %s.", p0, LS, AS, ansStr)
		params := map[string]string{
			"p0": p0,
			"L":  LS,
			"A":  AS,
		}
		return mk("sl_two_point", conceptID, label, kp, question, ansStr, explanation, params)
	case "lf_full_credibility":
		cvRaw := limit(100, 2000)
		cvF := float64(cvRaw) / 1000.0
		cv := fmt.Sprintf("%.3f", cvF)
		k := limit(1, 10)
		kS := strconv.Itoa(k)
		conf := pickInt([]int{90, 95})
		confS := strconv.Itoa(conf)
		ansVal := math.Pow(lfNormalZ(conf)/(float64(k)/100.0), 2.0) * cvF * cvF
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A claim severity distribution has coefficient of variation cv = %s. Using limited fluctuation credibility at confidence level conf = %s percent and tolerance k = %s percent of the mean, compute the full credibility exposure standard $n_F$. Use z = 1.645 for 90 percent and z = 1.96 for 95 percent. Round to 2 decimal places.", cv, confS, kS)
		explanation := fmt.Sprintf("The full credibility standard is $n_F = (z/k)^2$ times $cv^2$, where k is entered as a fraction. With cv = %s, k = %s percent and conf = %s percent, the required exposure is %s.", cv, kS, confS, ansStr)
		params := map[string]string{
			"cv":   cv,
			"k":    kS,
			"conf": confS,
		}
		return mk("lf_full_credibility", conceptID, label, kp, question, ansStr, explanation, params)
	case "lf_partial_z":
		n := limit(5, 80)
		nS := strconv.Itoa(n)
		cvRaw := limit(500, 1500)
		cvF := float64(cvRaw) / 1000.0
		cv := fmt.Sprintf("%.3f", cvF)
		k := limit(5, 10)
		kS := strconv.Itoa(k)
		conf := pickInt([]int{90, 95})
		confS := strconv.Itoa(conf)
		z := lfNormalZ(conf)
		nF := math.Pow(z/(float64(k)/100.0), 2.0) * cvF * cvF
		ansVal := math.Sqrt(float64(n) / nF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A risk has n = %s exposure units and coefficient of variation cv = %s. Full credibility is defined at confidence level conf = %s percent with tolerance k = %s percent. Using z = 1.645 for 90 percent and z = 1.96 for 95 percent, compute the partial credibility factor Z = sqrt(n/$n_F$). Round to 5 decimal places.", nS, cv, confS, kS)
		explanation := fmt.Sprintf("First compute $n_F$ = $(z/k)^2$ $cv^2$, then take Z = sqrt(n/$n_F$). With n = %s, cv = %s, tolerance k = %s percent and conf = %s percent, the partial credibility factor is %s.", nS, cv, kS, confS, ansStr)
		params := map[string]string{
			"n":    nS,
			"cv":   cv,
			"k":    kS,
			"conf": confS,
		}
		return mk("lf_partial_z", conceptID, label, kp, question, ansStr, explanation, params)
	case "lf_weighted_estimate":
		ZRaw := limit(100, 900)
		ZF := float64(ZRaw) / 1000.0
		Z := fmt.Sprintf("%.3f", ZF)
		obs := limit(1000, 50000)
		obsS := strconv.Itoa(obs)
		prior := limit(1000, 50000)
		priorS := strconv.Itoa(prior)
		ansVal := ZF*float64(obs) + (1.0-ZF)*float64(prior)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A credibility procedure gives weight Z = %s to a risk's observed mean claim cost obs = %s. The collective prior mean is prior = %s. Compute the credibility-weighted estimate. Round to 2 decimal places.", Z, obsS, priorS)
		explanation := fmt.Sprintf("The credibility estimate weights the observed mean by Z and the prior mean by 1 - Z, giving Z obs + (1 - Z) prior. With Z = %s, obs = %s and prior = %s, the estimate is %s.", Z, obsS, priorS, ansStr)
		params := map[string]string{
			"Z":     Z,
			"obs":   obsS,
			"prior": priorS,
		}
		return mk("lf_weighted_estimate", conceptID, label, kp, question, ansStr, explanation, params)
	case "bayes_poisson_gamma_mean":
		alpha := limit(1, 30)
		alphaS := strconv.Itoa(alpha)
		beta := limit(1, 30)
		betaS := strconv.Itoa(beta)
		X := limit(0, 100)
		XS := strconv.Itoa(X)
		E := limit(1, 50)
		ES := strconv.Itoa(E)
		ansVal := float64(alpha+X) / float64(beta+E)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A claim frequency prior is Gamma(alpha, beta) with shape alpha = %s and rate beta = %s. Over exposure E = %s years, X = %s claims are observed with Poisson likelihood. Compute the posterior mean claim frequency. Round to 5 decimal places.", alphaS, betaS, ES, XS)
		explanation := fmt.Sprintf("The conjugate Poisson-gamma posterior is Gamma(alpha + X, beta + E), whose mean is (alpha + X)/(beta + E). With alpha = %s, beta = %s, X = %s and E = %s, the posterior mean is %s.", alphaS, betaS, XS, ES, ansStr)
		params := map[string]string{
			"alpha": alphaS,
			"beta":  betaS,
			"X":     XS,
			"E":     ES,
		}
		return mk("bayes_poisson_gamma_mean", conceptID, label, kp, question, ansStr, explanation, params)
	case "bayes_poisson_gamma_sd":
		alpha := limit(1, 30)
		alphaS := strconv.Itoa(alpha)
		beta := limit(1, 30)
		betaS := strconv.Itoa(beta)
		X := limit(0, 100)
		XS := strconv.Itoa(X)
		E := limit(1, 50)
		ES := strconv.Itoa(E)
		ansVal := math.Sqrt(float64(alpha+X)) / float64(beta+E)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A claim frequency prior is Gamma(alpha, beta) with shape alpha = %s and rate beta = %s. Over exposure E = %s years, X = %s claims are observed with Poisson likelihood. Compute the standard deviation of the posterior claim frequency. Round to 5 decimal places.", alphaS, betaS, ES, XS)
		explanation := fmt.Sprintf("The posterior is Gamma(alpha + X, beta + E), whose variance is (alpha + X)/$(beta + E)^2$. With alpha = %s, beta = %s, X = %s and E = %s, the posterior standard deviation is sqrt(alpha + X)/(beta + E) = %s.", alphaS, betaS, XS, ES, ansStr)
		params := map[string]string{
			"alpha": alphaS,
			"beta":  betaS,
			"X":     XS,
			"E":     ES,
		}
		return mk("bayes_poisson_gamma_sd", conceptID, label, kp, question, ansStr, explanation, params)
	case "bayes_binomial_beta_mean":
		a := limit(1, 20)
		aS := strconv.Itoa(a)
		b := limit(1, 20)
		bS := strconv.Itoa(b)
		n := limit(5, 100)
		nS := strconv.Itoa(n)
		X := limit(0, n)
		XS := strconv.Itoa(X)
		ansVal := float64(a+X) / float64(a+b+n)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A claim probability prior is Beta(a, b) with a = %s and b = %s. A portfolio of n = %s independent risks produces X = %s claims. Compute the posterior mean claim probability. Round to 5 decimal places.", aS, bS, nS, XS)
		explanation := fmt.Sprintf("The conjugate binomial-beta posterior is Beta(a + X, b + n - X), whose mean is (a + X)/(a + b + n). With a = %s, b = %s, n = %s and X = %s, the posterior mean is %s.", aS, bS, nS, XS, ansStr)
		params := map[string]string{
			"a": aS,
			"b": bS,
			"n": nS,
			"X": XS,
		}
		return mk("bayes_binomial_beta_mean", conceptID, label, kp, question, ansStr, explanation, params)
	case "buhl_z":
		n := limit(1, 200)
		nS := strconv.Itoa(n)
		kRaw := limit(50, 5000)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		ansVal := float64(n) / (float64(n) + kF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A risk has n = %s years of experience and the structural parameter k equals EPV divided by VHM is k = %s. Compute the Buhlmann credibility factor Z = n/(n + k). Round to 5 decimal places.", nS, k)
		explanation := fmt.Sprintf("The Buhlmann credibility factor is n/(n + k). With n = %s and k = %s, the factor is %s.", nS, k, ansStr)
		params := map[string]string{
			"n": nS,
			"k": k,
		}
		return mk("buhl_z", conceptID, label, kp, question, ansStr, explanation, params)
	case "buhl_premium":
		n := limit(1, 200)
		nS := strconv.Itoa(n)
		kRaw := limit(50, 5000)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		obs := limit(1000, 50000)
		obsS := strconv.Itoa(obs)
		coll := limit(1000, 50000)
		collS := strconv.Itoa(coll)
		ansVal := float64(n)/(float64(n)+kF)*float64(obs) + (1.0-float64(n)/(float64(n)+kF))*float64(coll)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A risk has n = %s years of experience and Buhlmann parameter k = %s. Its sample mean is obs = %s and the collective mean is coll = %s. Compute the credibility premium. Round to 2 decimal places.", nS, k, obsS, collS)
		explanation := fmt.Sprintf("The credibility factor is Z = n/(n + k), and the premium is Z obs + (1 - Z) coll. With n = %s, k = %s, obs = %s and coll = %s, the credibility premium is %s.", nS, k, obsS, collS, ansStr)
		params := map[string]string{
			"n":    nS,
			"k":    k,
			"obs":  obsS,
			"coll": collS,
		}
		return mk("buhl_premium", conceptID, label, kp, question, ansStr, explanation, params)
	case "buhl_k_from_params":
		EPV := limit(100, 10000)
		EPVS := strconv.Itoa(EPV)
		VHM := limit(100, 10000)
		VHMS := strconv.Itoa(VHM)
		ansVal := float64(EPV) / float64(VHM)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("In a Buhlmann credibility model the expected process variance is EPV = %s and the variance of hypothetical means is VHM = %s. Compute the structural parameter k used in the credibility factor. Round to 4 decimal places.", EPVS, VHMS)
		explanation := fmt.Sprintf("The Buhlmann structural parameter is the ratio of expected process variance to variance of hypothetical means, k = EPV/VHM. With EPV = %s and VHM = %s, the parameter is %s.", EPVS, VHMS, ansStr)
		params := map[string]string{
			"EPV": EPVS,
			"VHM": VHMS,
		}
		return mk("buhl_k_from_params", conceptID, label, kp, question, ansStr, explanation, params)
	case "bs_z":
		m := limit(1, 100)
		mS := strconv.Itoa(m)
		kRaw := limit(50, 5000)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		ansVal := float64(m) / (float64(m) + kF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A risk has exposure m = %s and Buhlmann-Straub parameter k = %s. Compute the exposure-weighted credibility factor Z = m/(m + k). Round to 5 decimal places.", mS, k)
		explanation := fmt.Sprintf("Buhlmann-Straub uses the exposure-weighted factor m/(m + k). With m = %s and k = %s, the factor is %s.", mS, k, ansStr)
		params := map[string]string{
			"m": mS,
			"k": k,
		}
		return mk("bs_z", conceptID, label, kp, question, ansStr, explanation, params)
	case "bs_estimate":
		m := limit(1, 100)
		mS := strconv.Itoa(m)
		kRaw := limit(50, 5000)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		obs := limit(1000, 50000)
		obsS := strconv.Itoa(obs)
		coll := limit(1000, 50000)
		collS := strconv.Itoa(coll)
		ansVal := float64(m)/(float64(m)+kF)*float64(obs) + (1.0-float64(m)/(float64(m)+kF))*float64(coll)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A risk has exposure m = %s and Buhlmann-Straub parameter k = %s. Its exposure-weighted mean is obs = %s and the collective mean is coll = %s. Compute the Buhlmann-Straub credibility estimate. Round to 2 decimal places.", mS, k, obsS, collS)
		explanation := fmt.Sprintf("The credibility weight is Z = m/(m + k), and the estimate is Z obs + (1 - Z) coll. With m = %s, k = %s, obs = %s and coll = %s, the estimate is %s.", mS, k, obsS, collS, ansStr)
		params := map[string]string{
			"m":    mS,
			"k":    k,
			"obs":  obsS,
			"coll": collS,
		}
		return mk("bs_estimate", conceptID, label, kp, question, ansStr, explanation, params)
	case "bs_aggregated_z":
		m1 := limit(1, 100)
		m1S := strconv.Itoa(m1)
		m2 := limit(1, 100)
		m2S := strconv.Itoa(m2)
		kRaw := limit(50, 5000)
		kF := float64(kRaw) / 100.0
		k := fmt.Sprintf("%.2f", kF)
		ansVal := float64(m1+m2) / (float64(m1+m2) + kF)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("Two exposure groups of a risk have exposures m1 = %s and m2 = %s. The Buhlmann-Straub parameter is k = %s. Compute the credibility factor for the combined exposure. Round to 5 decimal places.", m1S, m2S, k)
		explanation := fmt.Sprintf("Combined exposure m1 + m2 enters the Buhlmann-Straub factor as (m1 + m2)/(m1 + m2 + k). With m1 = %s, m2 = %s and k = %s, the factor is %s.", m1S, m2S, k, ansStr)
		params := map[string]string{
			"m1": m1S,
			"m2": m2S,
			"k":  k,
		}
		return mk("bs_aggregated_z", conceptID, label, kp, question, ansStr, explanation, params)
	case "cl_premium_rate":
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 50)
		thetaS := strconv.Itoa(theta)
		ansVal := (1.0 + float64(theta)/100.0) * lamF * float64(mu)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A classical surplus process has Poisson claim arrival rate lambda = %s and exponential claim severity mean mu = %s. The insurer uses a relative safety loading theta = %s percent. Compute the premium rate c per year. Round to 2 decimal places.", lam, muS, thetaS)
		explanation := fmt.Sprintf("The premium rate is c = (1 + theta) lambda mu with theta expressed as a decimal fraction. With lambda = %s, mu = %s and safety loading %s percent, the premium rate is %s.", lam, muS, thetaS, ansStr)
		params := map[string]string{
			"lam":   lam,
			"mu":    muS,
			"theta": thetaS,
		}
		return mk("cl_premium_rate", conceptID, label, kp, question, ansStr, explanation, params)
	case "cl_expected_surplus":
		u := limit(1000, 100000)
		uS := strconv.Itoa(u)
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 50)
		thetaS := strconv.Itoa(theta)
		t := limit(1, 20)
		tS := strconv.Itoa(t)
		ansVal := float64(u) + (float64(theta)/100.0)*lamF*float64(mu)*float64(t)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A classical surplus process starts with initial capital u = %s. Claim arrival rate is lambda = %s, exponential severity mean is mu = %s and the relative safety loading is theta = %s percent. Compute the expected surplus at time t = %s years. Round to 2 decimal places.", uS, lam, muS, thetaS, tS)
		explanation := fmt.Sprintf("The premium rate is (1 + theta) lambda mu, so the expected surplus drift is theta lambda mu. Thus E[U(t)] = u + theta lambda mu t. With u = %s, lambda = %s, mu = %s, loading %s percent and t = %s, the expected surplus is %s.", uS, lam, muS, thetaS, tS, ansStr)
		params := map[string]string{
			"u":     uS,
			"lam":   lam,
			"mu":    muS,
			"theta": thetaS,
			"t":     tS,
		}
		return mk("cl_expected_surplus", conceptID, label, kp, question, ansStr, explanation, params)
	case "cl_first_claim_surplus":
		u := limit(1000, 100000)
		uS := strconv.Itoa(u)
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 50)
		thetaS := strconv.Itoa(theta)
		ansVal := float64(u) + (1.0+float64(theta)/100.0)*float64(mu)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A classical surplus process starts with initial capital u = %s. Claim arrival rate is lambda = %s, exponential severity mean is mu = %s and the relative safety loading is theta = %s percent. Given that the first claim has not yet occurred, compute the expected surplus just before that first claim arrives. Round to 2 decimal places.", uS, lam, muS, thetaS)
		explanation := fmt.Sprintf("The first arrival time has mean 1/lambda, so premium accumulated is c/lambda = (1 + theta) mu. The expected surplus just before the first claim is u + (1 + theta) mu. With u = %s, mu = %s and loading %s percent, this is %s.", uS, muS, thetaS, ansStr)
		params := map[string]string{
			"u":     uS,
			"lam":   lam,
			"mu":    muS,
			"theta": thetaS,
		}
		return mk("cl_first_claim_surplus", conceptID, label, kp, question, ansStr, explanation, params)
	case "ac_exponential_R":
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 100)
		thetaS := strconv.Itoa(theta)
		ansVal := (float64(theta) / 100.0) / ((1.0 + float64(theta)/100.0) * float64(mu))
		ansStr := roundFixed(ansVal, 8)
		question := fmt.Sprintf("A compound Poisson surplus process has exponential claim severity mean mu = %s and relative safety loading theta = %s percent. Compute the Lundberg adjustment coefficient R. Round to 8 decimal places.", muS, thetaS)
		explanation := fmt.Sprintf("For exponential claims the adjustment coefficient solves R = theta/((1 + theta) mu) with theta as a fraction. With mu = %s and loading %s percent, the coefficient is %s per unit of capital.", muS, thetaS, ansStr)
		params := map[string]string{
			"mu":    muS,
			"theta": thetaS,
		}
		return mk("ac_exponential_R", conceptID, label, kp, question, ansStr, explanation, params)
	case "ac_mgf_at_R":
		mu := limit(100, 1000)
		muS := strconv.Itoa(mu)
		RRaw := limit(1, 900)
		RF := float64(RRaw) / 1000000.0
		R := fmt.Sprintf("%.6f", RF)
		ansVal := 1.0 / (1.0 - float64(mu)*RF)
		ansStr := roundFixed(ansVal, 4)
		question := fmt.Sprintf("A claim severity distribution is exponential with mean mu = %s. Evaluate its moment generating function $M_X(R)$ at R = %s, where R is below the singularity 1/mu. Round to 4 decimal places.", muS, R)
		explanation := fmt.Sprintf("For exponential severity the moment generating function is $M_X(R)$ = 1/(1 - mu R) whenever mu R is less than 1. With mu = %s and R = %s, the value is %s.", muS, R, ansStr)
		params := map[string]string{
			"mu": muS,
			"R":  R,
		}
		return mk("ac_mgf_at_R", conceptID, label, kp, question, ansStr, explanation, params)
	case "ac_theta_target":
		mu := limit(100, 1000)
		muS := strconv.Itoa(mu)
		RRaw := limit(1, 900)
		RF := float64(RRaw) / 1000000.0
		R := fmt.Sprintf("%.6f", RF)
		muR := float64(mu) * RF
		ansVal := muR / (1.0 - muR)
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A compound Poisson model has exponential claim severity mean mu = %s. The insurer wants a Lundberg adjustment coefficient R = %s. Compute the required relative safety loading theta as a decimal. Round to 5 decimal places.", muS, R)
		explanation := fmt.Sprintf("The adjustment coefficient satisfies R = theta/((1 + theta) mu). Solving for theta gives theta = mu R/(1 - mu R). With mu = %s and R = %s, the required safety loading is %s.", muS, R, ansStr)
		params := map[string]string{
			"mu": muS,
			"R":  R,
		}
		return mk("ac_theta_target", conceptID, label, kp, question, ansStr, explanation, params)
	case "lr_lundberg_bound":
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 100)
		thetaS := strconv.Itoa(theta)
		u := limit(100, 5000)
		uS := strconv.Itoa(u)
		thetaF := float64(theta) / 100.0
		R := thetaF / ((1.0 + thetaF) * float64(mu))
		ansVal := math.Exp(-R * float64(u))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A compound Poisson surplus process has exponential claim severity mean mu = %s, relative safety loading theta = %s percent and initial capital u = %s. Compute the Lundberg inequality upper bound exp(-R u) for the probability of ultimate ruin. Round to 5 decimal places.", muS, thetaS, uS)
		explanation := fmt.Sprintf("For exponential claims the adjustment coefficient is R = theta/((1 + theta) mu) with theta as a fraction. The Lundberg bound is exp(-R u). With mu = %s, loading %s percent and u = %s, the bound is %s.", muS, thetaS, uS, ansStr)
		params := map[string]string{
			"mu":    muS,
			"theta": thetaS,
			"u":     uS,
		}
		return mk("lr_lundberg_bound", conceptID, label, kp, question, ansStr, explanation, params)
	case "lr_exact_ruin":
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 100)
		thetaS := strconv.Itoa(theta)
		u := limit(100, 5000)
		uS := strconv.Itoa(u)
		thetaF := float64(theta) / 100.0
		R := thetaF / ((1.0 + thetaF) * float64(mu))
		ansVal := (1.0 / (1.0 + thetaF)) * math.Exp(-R*float64(u))
		ansStr := roundFixed(ansVal, 5)
		question := fmt.Sprintf("A compound Poisson surplus process has exponential claim severity mean mu = %s, relative safety loading theta = %s percent and initial capital u = %s. Compute the exact ultimate ruin probability. Round to 5 decimal places.", muS, thetaS, uS)
		explanation := fmt.Sprintf("For exponential claims the exact ruin probability is (1/(1 + theta)) exp(-R u), where R = theta/((1 + theta) mu) and theta is a fraction. With mu = %s, loading %s percent and u = %s, the ruin probability is %s.", muS, thetaS, uS, ansStr)
		params := map[string]string{
			"mu":    muS,
			"theta": thetaS,
			"u":     uS,
		}
		return mk("lr_exact_ruin", conceptID, label, kp, question, ansStr, explanation, params)
	case "lr_capital_target":
		mu := limit(500, 5000)
		muS := strconv.Itoa(mu)
		theta := limit(5, 100)
		thetaS := strconv.Itoa(theta)
		targetRaw := limit(1, 50)
		targetF := float64(targetRaw) / 1000.0
		target := fmt.Sprintf("%.3f", targetF)
		thetaF := float64(theta) / 100.0
		ansVal := (1.0 + thetaF) * float64(mu) / thetaF * math.Log(1.0/((1.0+thetaF)*targetF))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A compound Poisson surplus process has exponential claim severity mean mu = %s and relative safety loading theta = %s percent. Compute the initial capital u needed so that the exact ultimate ruin probability is at most target = %s. Round to 2 decimal places.", muS, thetaS, target)
		explanation := fmt.Sprintf("Setting (1/(1 + theta)) exp(-R u) equal to target and using R = theta/((1 + theta) mu) gives u = ((1 + theta) mu/theta) ln(1/((1 + theta) target)). With mu = %s, loading %s percent and target %s, the required capital is %s.", muS, thetaS, target, ansStr)
		params := map[string]string{
			"mu":     muS,
			"theta":  thetaS,
			"target": target,
		}
		return mk("lr_capital_target", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_normal":
		mu := limit(1000, 100000)
		muS := strconv.Itoa(mu)
		sigma := limit(100, 5000)
		sigmaS := strconv.Itoa(sigma)
		conf := pickInt([]int{90, 95, 99})
		confS := strconv.Itoa(conf)
		ansVal := float64(mu) + normalQuantile(conf)*float64(sigma)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss distribution is normal with mean mu = %s and standard deviation sigma = %s. Compute the Value-at-Risk at conf = %s percent confidence. Use z = 1.282 for 90 percent, z = 1.645 for 95 percent and z = 2.326 for 99 percent. Round to 2 decimal places.", muS, sigmaS, confS)
		explanation := fmt.Sprintf("The normal Value-at-Risk is mu + z sigma. With mu = %s, sigma = %s and conf = %s percent, using the stated z value gives %s.", muS, sigmaS, confS, ansStr)
		params := map[string]string{
			"mu":    muS,
			"sigma": sigmaS,
			"conf":  confS,
		}
		return mk("var_normal", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_exponential":
		theta := limit(100, 5000)
		thetaS := strconv.Itoa(theta)
		alphaRaw := limit(50, 99)
		alphaF := float64(alphaRaw) / 100.0
		alpha := fmt.Sprintf("%.2f", alphaF)
		ansVal := -float64(theta) * math.Log(1.0-alphaF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. Compute its Value-at-Risk at confidence level alpha = %s. Round to 2 decimal places.", thetaS, alpha)
		explanation := fmt.Sprintf("For exponential severity the Value-at-Risk satisfies exp(-VaR/theta) = 1 - alpha, so VaR = -theta ln(1 - alpha). With theta = %s and alpha = %s, the Value-at-Risk is %s.", thetaS, alpha, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"alpha": alpha,
		}
		return mk("var_exponential", conceptID, label, kp, question, ansStr, explanation, params)
	case "var_compound_poisson_approx":
		lamRaw := limit(50, 1000)
		lamF := float64(lamRaw) / 100.0
		lam := fmt.Sprintf("%.2f", lamF)
		theta := limit(500, 5000)
		thetaS := strconv.Itoa(theta)
		conf := pickInt([]int{90, 95, 99})
		confS := strconv.Itoa(conf)
		ansVal := lamF*float64(theta) + normalQuantile(conf)*float64(theta)*math.Sqrt(2.0*lamF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate claims follow a compound Poisson model with rate lambda = %s and exponential severity mean theta = %s. Use the normal approximation to the aggregate distribution and conf = %s percent confidence to compute the Value-at-Risk. Use z = 1.282 for 90 percent, z = 1.645 for 95 percent and z = 2.326 for 99 percent. Round to 2 decimal places.", lam, thetaS, confS)
		explanation := fmt.Sprintf("The compound Poisson mean is lambda theta and variance is 2 lambda $theta^2$. The normal approximation gives VaR = lambda theta + z theta sqrt(2 lambda). With lambda = %s, theta = %s and conf = %s percent, the approximation is %s.", lam, thetaS, confS, ansStr)
		params := map[string]string{
			"lam":   lam,
			"theta": thetaS,
			"conf":  confS,
		}
		return mk("var_compound_poisson_approx", conceptID, label, kp, question, ansStr, explanation, params)
	case "tvar_normal":
		mu := limit(1000, 100000)
		muS := strconv.Itoa(mu)
		sigma := limit(100, 5000)
		sigmaS := strconv.Itoa(sigma)
		conf := pickInt([]int{90, 95, 99})
		confS := strconv.Itoa(conf)
		ansVal := float64(mu) + float64(sigma)*normalDensity(normalQuantile(conf))/(1.0-float64(conf)/100.0)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss distribution is normal with mean mu = %s and standard deviation sigma = %s. Compute the Tail Value-at-Risk at conf = %s percent confidence using the normal formula with z = 1.282 for 90 percent, z = 1.645 for 95 percent and z = 2.326 for 99 percent. Round to 2 decimal places.", muS, sigmaS, confS)
		explanation := fmt.Sprintf("For a normal loss, TVaR is mu + sigma times phi(z)/(1 - alpha), where phi is the standard normal density and alpha = conf/100. With mu = %s, sigma = %s and conf = %s percent, TVaR is %s.", muS, sigmaS, confS, ansStr)
		params := map[string]string{
			"mu":    muS,
			"sigma": sigmaS,
			"conf":  confS,
		}
		return mk("tvar_normal", conceptID, label, kp, question, ansStr, explanation, params)
	case "tvar_exponential":
		theta := limit(100, 5000)
		thetaS := strconv.Itoa(theta)
		alphaRaw := limit(50, 99)
		alphaF := float64(alphaRaw) / 100.0
		alpha := fmt.Sprintf("%.2f", alphaF)
		ansVal := float64(theta) * (1.0 - math.Log(1.0-alphaF))
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A loss severity is exponential with mean theta = %s. Compute its Tail Value-at-Risk at confidence level alpha = %s. Round to 2 decimal places.", thetaS, alpha)
		explanation := fmt.Sprintf("By the memoryless property the conditional excess over VaR has mean theta, so TVaR = VaR + theta = theta (1 - ln(1 - alpha)). With theta = %s and alpha = %s, TVaR is %s.", thetaS, alpha, ansStr)
		params := map[string]string{
			"theta": thetaS,
			"alpha": alpha,
		}
		return mk("tvar_exponential", conceptID, label, kp, question, ansStr, explanation, params)
	case "tvar_two_point":
		alphaRaw := limit(80, 95)
		alphaF := float64(alphaRaw) / 100.0
		alpha := fmt.Sprintf("%.2f", alphaF)
		p0Raw := limit(alphaRaw+1, 99)
		p0F := float64(p0Raw) / 100.0
		p0 := fmt.Sprintf("%.2f", p0F)
		L := limit(1000, 100000)
		LS := strconv.Itoa(L)
		ansVal := (1.0 - p0F) * float64(L) / (1.0 - alphaF)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Aggregate annual loss equals 0 with probability p0 = %s and equals L = %s with probability 1 - p0. Compute the expected shortfall at confidence level alpha = %s, where alpha is below p0. Round to 2 decimal places.", p0, LS, alpha)
		explanation := fmt.Sprintf("Because alpha is below p0, the Value-at-Risk is zero and the tail event is the loss L with probability 1 - p0. Expected shortfall is therefore (1 - p0) L/(1 - alpha). With p0 = %s, L = %s and alpha = %s, the shortfall is %s.", p0, LS, alpha, ansStr)
		params := map[string]string{
			"alpha": alpha,
			"p0":    p0,
			"L":     LS,
		}
		return mk("tvar_two_point", conceptID, label, kp, question, ansStr, explanation, params)
	case "coherent_shift_scale":
		rho := limit(1000, 100000)
		rhoS := strconv.Itoa(rho)
		aRaw := limit(20, 200)
		aF := float64(aRaw) / 100.0
		a := fmt.Sprintf("%.2f", aF)
		c := limit(-10000, 10000)
		cS := strconv.Itoa(c)
		ansVal := float64(aF*float64(rho)) + float64(c)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("A coherent risk measure assigns capital rho = %s to a loss variable X. The portfolio loss is scaled by a = %s and shifted by a deterministic amount c = %s, so Y = a X + c. Use translation invariance and positive homogeneity to compute the risk measure of Y. Round to 2 decimal places.", rhoS, a, cS)
		explanation := fmt.Sprintf("Coherence gives rho(a X + c) = a rho(X) + c for a >= 0. With rho = %s, scale a = %s and shift c = %s, the required capital is %s.", rhoS, a, cS, ansStr)
		params := map[string]string{
			"rho": rhoS,
			"a":   a,
			"c":   cS,
		}
		return mk("coherent_shift_scale", conceptID, label, kp, question, ansStr, explanation, params)
	case "coherent_subadditivity":
		rho1 := limit(10000, 200000)
		rho1S := strconv.Itoa(rho1)
		rho2 := limit(10000, 200000)
		rho2S := strconv.Itoa(rho2)
		rho12 := limit(10000, rho1+rho2)
		rho12S := strconv.Itoa(rho12)
		ansVal := float64(rho1) + float64(rho2) - float64(rho12)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Two risks have individual risk capitals rho1 = %s and rho2 = %s. Their combined portfolio has capital rho12 = %s. Compute the diversification benefit rho1 + rho2 - rho12. Round to 2 decimal places.", rho1S, rho2S, rho12S)
		explanation := fmt.Sprintf("Subadditivity allows the combined capital to be at most the sum of individual capitals, and the difference is the diversification benefit rho1 + rho2 - rho12. With rho1 = %s, rho2 = %s and rho12 = %s, the benefit is %s.", rho1S, rho2S, rho12S, ansStr)
		params := map[string]string{
			"rho1":  rho1S,
			"rho2":  rho2S,
			"rho12": rho12S,
		}
		return mk("coherent_subadditivity", conceptID, label, kp, question, ansStr, explanation, params)
	case "coherent_convex_combo":
		r1 := limit(1000, 100000)
		r1S := strconv.Itoa(r1)
		r2 := limit(1000, 100000)
		r2S := strconv.Itoa(r2)
		wRaw := limit(10, 90)
		wF := float64(wRaw) / 100.0
		w := fmt.Sprintf("%.2f", wF)
		ansVal := wF*float64(r1) + (1.0-wF)*float64(r2)
		ansStr := roundFixed(ansVal, 2)
		question := fmt.Sprintf("Two coherent risk measures assign capitals r1 = %s and r2 = %s to the same loss variable. A weighted risk measure uses weight w = %s on the first measure and 1 - w on the second. Compute the convex combination risk capital. Round to 2 decimal places.", r1S, r2S, w)
		explanation := fmt.Sprintf("A convex combination of coherent risk measures remains coherent and has value w r1 + (1 - w) r2. With r1 = %s, r2 = %s and w = %s, the capital is %s.", r1S, r2S, w, ansStr)
		params := map[string]string{
			"r1": r1S,
			"r2": r2S,
			"w":  w,
		}
		return mk("coherent_convex_combo", conceptID, label, kp, question, ansStr, explanation, params)
	}
	return mk(kind, conceptID, label, kp, "Unknown actuarial family.", "0", "No family was selected.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(values []int) int {
	return values[rand.Intn(len(values))]
}

func roundFixed(x float64, places int) string {
	p := math.Pow10(places)
	r := math.Round(x*p) / p
	if r == 0 {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', places, 64)
}

// normalQuantile returns one-sided standard normal quantiles used for VaR and TVaR.
func normalQuantile(conf int) float64 {
	switch conf {
	case 90:
		return 1.282
	case 95:
		return 1.645
	case 99:
		return 2.326
	}
	return 1.645
}

// lfNormalZ returns two-sided normal quantiles used by limited fluctuation credibility.
func lfNormalZ(conf int) float64 {
	switch conf {
	case 90:
		return 1.645
	case 95:
		return 1.96
	}
	return 1.96
}

func normalDensity(z float64) float64 {
	return math.Exp(-z*z/2.0) / math.Sqrt(2.0*math.Pi)
}

func mk(kind, conceptID, label string, kp int, question, answer, explanation string, params map[string]string) generator.Problem {
	facts := map[string]string{
		"kind":    kind,
		"concept": conceptID,
		"title":   label,
		"kp":      strconv.Itoa(kp),
		"answer":  answer,
	}
	for k, v := range params {
		facts[k] = v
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
