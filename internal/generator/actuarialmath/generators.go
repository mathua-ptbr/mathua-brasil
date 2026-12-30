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
	{id: "act.surv.future_lifetime", label: "Variável aleatória de tempo de vida futuro e probabilidades de sobrevivência", kinds: [3]string{"surv_future_tp", "surv_future_fail", "surv_future_ex"}},
	{id: "act.surv.force_mortality", label: "Força de mortalidade e integração do risco", kinds: [3]string{"force_mu", "force_survival_interval", "force_from_tp"}},
	{id: "act.surv.curtate_lifetime", label: "Tempo de vida futuro abreviado e expectativa de vida", kinds: [3]string{"curtate_pmf", "curtate_temp_ex", "curtate_var"}},
	{id: "act.surv.life_tables", label: "Tábuas de vida e contagens de sobrevivência pela raiz", kinds: [3]string{"life_table_qx", "life_table_deferred", "life_table_mx"}},
	{id: "act.surv.fractional_udd", label: "Suposição de distribuição uniforme de mortes em idades fracionárias", kinds: [3]string{"udd_sp", "udd_death_interval", "udd_mu"}},
	{id: "act.surv.constant_force", label: "Suposições de força constante e de Balducci para idades fracionárias", kinds: [3]string{"cf_mu_from_q", "cf_tp", "balducci_sp"}},
	{id: "act.surv.gompertz_makeham", label: "Leis de mortalidade de Gompertz e Makeham", kinds: [3]string{"gm_gompertz", "gm_makeham", "gm_survive"}},
	{id: "act.surv.select_ultimate", label: "Tábuas de mortalidade seletas e finais", kinds: [3]string{"select_q_duration", "select_two_year_survival", "select_ultimate_survival"}},
	{id: "act.surv.central_death_rate", label: "Taxa central de mortalidade e estimação de exposição", kinds: [3]string{"cdr_from_exposure", "cdr_udd_from_q", "cdr_se"}},
	{id: "act.surv.de_moivre_weibull", label: "Modelos de sobrevivência de De Moivre e Weibull", kinds: [3]string{"dm_tp", "dm_mu_frac", "weibull_surv"}},
	{id: "act.lc.whole_life_ins", label: "Valor presente de seguro de vida inteira", kinds: [3]string{"wl_ax_geom", "wl_ax_identity", "wl_benefit_pv"}},
	{id: "act.lc.term_endowment", label: "Seguros temporários, de dote puro e de dote", kinds: [3]string{"te_term", "te_pure", "te_endow"}},
	{id: "act.lc.ins_variance", label: "Variância do valor presente do seguro e regra dos momentos", kinds: [3]string{"var_wl_second_moment", "var_wl_variance", "var_term_benefit"}},
	{id: "act.lc.life_annuities_due", label: "Anuidades antecipadas e anuidades postecipadas", kinds: [3]string{"ann_due_whole", "ann_imm_whole", "ann_due_temp"}},
	{id: "act.lc.annuity_insurance_rel", label: "Identidade anuidade-seguro e anuidades contínuas", kinds: [3]string{"rel_discrete_A_from_a", "rel_continuous_A_from_a", "rel_a_from_A"}},
	{id: "act.lc.mthly_payments", label: "Anuidades pagáveis mensalmente e m-ésima e Woolhouse", kinds: [3]string{"mth_d_factor", "mth_annuity_udd", "mth_woolhouse"}},
	{id: "act.lc.varying_benefits", label: "Seguros e anuidades crescentes e decrescentes", kinds: [3]string{"inc_insurance", "inc_annuity_due", "dec_term_insurance"}},
	{id: "act.lc.joint_life", label: "Status de vida conjunta e de último sobrevivente", kinds: [3]string{"joint_survival_t", "joint_annuity_due", "last_survivor_insurance"}},
	{id: "act.lc.reversionary_contingent", label: "Anuidades reversíveis e seguros contingentes", kinds: [3]string{"rev_annuity", "contingent_ins", "contingent_event_prob"}},
	{id: "act.lc.multiple_decrement", label: "Modelos de múltiplos decrementos e decrementos únicos associados", kinds: [3]string{"md_multi_prob", "md_associated", "md_term_epv"}},
	{id: "act.pr.equivalence_principle", label: "Princípio de equivalência e prêmios líquidos nivelados", kinds: [3]string{"eq_whole_premium", "eq_term_premium", "eq_limited_premium"}},
	{id: "act.pr.loss_at_issue", label: "Variável aleatória de perda futura na emissão", kinds: [3]string{"loss_realized", "loss_expected", "loss_variance"}},
	{id: "act.pr.gross_premiums", label: "Prêmios brutos, despesas e carregamento de lucro", kinds: [3]string{"gross_premium_load", "gross_premium_profit", "gross_premium_term"}},
	{id: "act.pr.prospective_reserves", label: "Provisões prospectivas e reservas de prêmio líquido", kinds: [3]string{"res_prospective_given_P", "res_prospective_term", "res_prospective_from_issue"}},
	{id: "act.pr.retrospective_reserves", label: "Reservas retrospectivas e igualdade de equivalência", kinds: [3]string{"res_retro_components", "res_pure_endowment_factor", "res_accum_premium"}},
	{id: "act.pr.recursion_reserves", label: "Relações recursivas de reservas e montante líquido em risco", kinds: [3]string{"rec_forward", "rec_backward", "rec_mortality_charge"}},
	{id: "act.pr.thiele_de", label: "Equação diferencial de Thiele para reservas contínuas", kinds: [3]string{"thiele_derivative", "thiele_equilibrium", "thiele_solution"}},
	{id: "act.pr.hattendorff", label: "Teorema de Hattendorff e ortogonalidade da perda anual", kinds: [3]string{"hatt_two_year_var", "hatt_orthogonality_sum", "hatt_one_year_var"}},
	{id: "act.pr.markov_multistate", label: "Modelos de seguro multiestado de Markov", kinds: [3]string{"markov_two_step", "markov_expected_duration", "markov_benefit_epv"}},
	{id: "act.pr.profit_testing", label: "Teste de lucro por fluxo de caixa e cotas de ativos", kinds: [3]string{"profit_annual", "profit_pv_signature", "profit_asset_share"}},
	{id: "act.loss.frequency_severity", label: "Distribuições de frequência e severidade de sinistros", kinds: [3]string{"fs_expected_loss", "fs_variance_aggregate", "fs_excess_over_d"}},
	{id: "act.loss.individual_risk", label: "Modelo de risco individual para carteiras fixas", kinds: [3]string{"ind_mean_homog", "ind_var_homog", "ind_two_class"}},
	{id: "act.loss.collective_risk", label: "Modelo de risco coletivo e distribuições compostas", kinds: [3]string{"coll_variance_general", "coll_poisson_gamma_var", "coll_zero_prob"}},
	{id: "act.loss.compound_poisson", label: "Aditividade e afinamento do processo de Poisson composto", kinds: [3]string{"cp_sum_mean", "cp_sum_variance", "cp_thin_mean"}},
	{id: "act.loss.compound_negbin", label: "Mistura Poisson-gama e binomial negativa composta", kinds: [3]string{"nb_freq_variance", "nb_aggregate_variance", "nb_zero_prob"}},
	{id: "act.loss.panjer_recursion", label: "Classe Ab0 e recursão de Panjer para sinistros agregados", kinds: [3]string{"panjer_poisson_P2", "panjer_nb_P2", "panjer_binomial_P2"}},
	{id: "act.loss.deductibles", label: "Franquias ordinária e franchise e eliminação de perdas", kinds: [3]string{"ded_ordinary_payment", "ded_franchise_payment", "ded_ler"}},
	{id: "act.loss.policy_limits", label: "Limites de apólice, cosseguro e valor esperado limitado", kinds: [3]string{"limit_lev", "limit_ded_limit", "limit_coinsurance"}},
	{id: "act.loss.reinsurance_xl", label: "Resseguro de quota-parte e excesso de perdas", kinds: [3]string{"re_quota_share", "re_xl_recovery", "re_quota_xl"}},
	{id: "act.loss.stop_loss", label: "Resseguro de stop-loss agregado e caudas pesadas", kinds: [3]string{"sl_exp_recovery", "sl_lev_premium", "sl_two_point"}},
	{id: "act.cr.limited_fluctuation", label: "Credibilidade clássica de flutuação limitada", kinds: [3]string{"lf_full_credibility", "lf_partial_z", "lf_weighted_estimate"}},
	{id: "act.cr.bayesian_credibility", label: "Credibilidade bayesiana exata e distribuições a priori conjugadas", kinds: [3]string{"bayes_poisson_gamma_mean", "bayes_poisson_gamma_sd", "bayes_binomial_beta_mean"}},
	{id: "act.cr.buhlmann", label: "Credibilidade de Buhlmann empírica linear", kinds: [3]string{"buhl_z", "buhl_premium", "buhl_k_from_params"}},
	{id: "act.cr.buhlmann_straub", label: "Credibilidade de Buhlmann-Straub ponderada pela exposição", kinds: [3]string{"bs_z", "bs_estimate", "bs_aggregated_z"}},
	{id: "act.cr.cramer_lundberg", label: "Processo de superávit clássico de Cramer-Lundberg", kinds: [3]string{"cl_premium_rate", "cl_expected_surplus", "cl_first_claim_surplus"}},
	{id: "act.cr.adjustment_coeff", label: "Condição de lucro líquido e coeficiente de ajustamento de Lundberg", kinds: [3]string{"ac_exponential_R", "ac_mgf_at_R", "ac_theta_target"}},
	{id: "act.cr.lundberg_ruin", label: "Desigualdade de Lundberg e ruína exponencial exata", kinds: [3]string{"lr_lundberg_bound", "lr_exact_ruin", "lr_capital_target"}},
	{id: "act.cr.var", label: "Medida de capital quantílica Value-at-Risk", kinds: [3]string{"var_normal", "var_exponential", "var_compound_poisson_approx"}},
	{id: "act.cr.tvar_es", label: "Tail Value-at-Risk e perda esperada", kinds: [3]string{"tvar_normal", "tvar_exponential", "tvar_two_point"}},
	{id: "act.cr.coherent_risk", label: "Axiomas de Artzner e medidas de risco coerentes", kinds: [3]string{"coherent_shift_scale", "coherent_subadditivity", "coherent_convex_combo"}},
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
		question := fmt.Sprintf("Sob uma lei de sobrevivência de De Moivre com idade limite omega = %s, uma vida com idade x = %s é observada por t = %s anos. Calcule a probabilidade condicional de sobreviver esses t anos. Arredonde para 4 casas decimais.", omegaS, xS, tS)
		explanation := fmt.Sprintf("A sobrevivência de De Moivre é linear, então a probabilidade condicional de sobrevivência é (omega - x - t)/(omega - x). Substituindo omega = %s, x = %s e t = %s obtém-se %s.", omegaS, xS, tS, ansStr)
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
		question := fmt.Sprintf("Um modelo de sobrevivência tem $S(y) = ((omega - y)/omega)^alpha$ para 0 <= y < omega, com omega = %s, alpha = %s e idade atual x = %s. Calcule a probabilidade de a vida sobreviver t = %s anos e então morrer dentro dos u = %s anos seguintes. Arredonde para 5 casas decimais.", omegaS, alphaS, xS, tS, uS)
		explanation := fmt.Sprintf("A probabilidade de falha diferida requerida é S(x+t)/S(x) - S(x+t+u)/S(x). Com omega = %s, x = %s, t = %s, u = %s e alpha = %s, as duas razões de sobrevivência resultam em %s.", omegaS, xS, tS, uS, alphaS, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s com idade limite omega = %s e função de sobrevivência proporcional a $(omega - y)^alpha$ onde alpha = %s, calcule a esperança completa de vida futura. Arredonde para 2 casas decimais.", xS, omegaS, alphaS)
		explanation := fmt.Sprintf("Integrando a função de sobrevivência da idade x até omega obtém-se $E[T_x] = (omega - x)/(alpha + 1)$. Com omega = %s, x = %s e alpha = %s, a esperança completa é %s anos.", omegaS, xS, alphaS, ansStr)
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
		question := fmt.Sprintf("Uma função de sobrevivência é $S(y) = ((omega - y)/omega)^alpha$ com omega = %s e alpha = %s. Calcule a força de mortalidade na idade x = %s. Arredonde para 4 casas decimais.", omegaS, alphaS, xS)
		explanation := fmt.Sprintf("Tomando o negativo da derivada logarítmica de S obtém-se mu(x) = alpha/(omega - x). Substituindo omega = %s, x = %s e alpha = %s obtém-se %s por ano.", omegaS, xS, alphaS, ansStr)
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
		question := fmt.Sprintf("A força de mortalidade na idade y é mu(y) = a + b y com a = %s e b = %s, onde a e b usam unidades por ano. Calcule a probabilidade de uma vida com idade x = %s sobreviver t = %s anos. Arredonde para 4 casas decimais.", a, b, xS, tS)
		explanation := fmt.Sprintf("O risco acumulado da idade x até a idade x + t é a integral de a + b y, que é igual a $a t + b (x t + t^2/2)$. Com a = %s, b = %s, x = %s e t = %s, a probabilidade de sobrevivência é exp(-H) = %s.", a, b, xS, tS, ansStr)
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
		question := fmt.Sprintf("Sob força de mortalidade constante, uma vida com idade x = %s tem probabilidade p = %s de sobreviver t = %s anos. Calcule a força de mortalidade constante. Arredonde para 5 casas decimais.", xS, p, tS)
		explanation := fmt.Sprintf("Uma força constante dá sobrevivência exp(-mu t), então mu = -ln(p)/t. Com p = %s e t = %s, isso resulta em %s por ano.", p, tS, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s, a probabilidade anual de sobrevivência é p = %s e o tempo de vida futuro truncado K conta os anos completos vividos. Calcule a probabilidade de K ser igual a k = %s. Arredonde para 6 casas decimais.", xS, p, kS)
		explanation := fmt.Sprintf("A probabilidade truncada é $p^k (1 - p)$. Com p = %s e k = %s, a probabilidade é %s.", p, kS, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade anual de sobrevivência constante p = %s. Calcule a expectativa de vida truncada temporária ao longo de n = %s anos, definida como a soma das probabilidades de sobrevivência de k anos para k de 1 até n. Arredonde para 4 casas decimais.", xS, p, nS)
		explanation := fmt.Sprintf("Somando $p^k$ para k de 1 até n obtém-se $p (1 - p^n)/(1 - p)$. Com p = %s e n = %s, a expectativa truncada temporária é %s anos.", p, nS, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade anual de sobrevivência constante p = %s, então o tempo de vida futuro truncado é geométrico nos inteiros não negativos. Calcule sua variância. Arredonde para 4 casas decimais.", xS, p)
		explanation := fmt.Sprintf("Para um tempo de vida truncado geométrico com sobrevivência anual p, a variância é $p/(1 - p)^2$. Com p = %s, a variância é %s anos ao quadrado.", p, ansStr)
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
		question := fmt.Sprintf("Em uma tábua de mortalidade na idade x = %s, registram-se $l_x$ = %s sobreviventes e $d_x$ = %s mortes em um ano. Calcule a probabilidade de morte em um ano $q_x$. Arredonde para 4 casas decimais.", xS, lxS, dxS)
		explanation := fmt.Sprintf("A relação da tábua de mortalidade é $q_x$ = $d_x$ / $l_x$. Com $d_x$ = %s e $l_x$ = %s, a probabilidade de morte em um ano é %s.", dxS, lxS, ansStr)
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
		question := fmt.Sprintf("Na idade x = %s, registram-se $l_x$ = %s sobreviventes. Após t = %s anos a contagem é $l_(x+t)$ = %s; após mais u = %s anos é $l_(x+t+u)$ = %s. Calcule a probabilidade de uma vida com idade x morrer entre as idades x + t e x + t + u. Arredonde para 5 casas decimais.", xS, lxS, tS, lxtS, uS, lxtuS)
		explanation := fmt.Sprintf("A probabilidade de morrer no intervalo diferido é ($l_(x+t)$ - $l_(x+t+u)$)/$l_x$. Com $l_(x+t)$ = %s, $l_(x+t+u)$ = %s e $l_x$ = %s, isso é igual a %s.", lxtS, lxtuS, lxS, ansStr)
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
		question := fmt.Sprintf("Uma tábua de mortalidade na idade x = %s tem $l_x$ = %s sobreviventes e $d_x$ = %s mortes durante o ano. Assumindo distribuição uniforme de mortes, calcule a taxa central de mortalidade $m_x$. Arredonde para 5 casas decimais.", xS, lxS, dxS)
		explanation := fmt.Sprintf("Sob distribuição uniforme de mortes, a exposição média é $l_x$ - $d_x$/2, então $m_x$ = $d_x$/($l_x$ - $d_x$/2). Com $d_x$ = %s e $l_x$ = %s, a taxa central de mortalidade é %s.", dxS, lxS, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade de morte em um ano q = %s. Sob a hipótese de distribuição uniforme de mortes, calcule a probabilidade de sobreviver s = %s anos. Arredonde para 4 casas decimais.", xS, q, s)
		explanation := fmt.Sprintf("Sob DUM, a probabilidade de sobrevivência até o ano fracionário s é 1 - s q. Com s = %s e q = %s, isso dá %s.", s, q, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s com probabilidade de morte em um ano q = %s, use a hipótese de distribuição uniforme de mortes. Calcule a probabilidade de morrer entre as idades x + s e x + t, onde s = %s e t = %s anos. Arredonde para 5 casas decimais.", xS, q, s, t)
		explanation := fmt.Sprintf("Sob DUM, a probabilidade de morte em qualquer subintervalo de comprimento t - s dentro do ano é (t - s) q. Com s = %s, t = %s e q = %s, a probabilidade é %s.", s, t, q, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade de morte em um ano q = %s. Sob a hipótese de distribuição uniforme de mortes, calcule a força de mortalidade na idade x + s com s = %s. Arredonde para 5 casas decimais.", xS, q, s)
		explanation := fmt.Sprintf("Derivando a função de sobrevivência linear sob DUM obtém-se mu(x+s) = q/(1 - s q). Com q = %s e s = %s, a força é %s por ano.", q, s, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade de morte em um ano q = %s e a força de mortalidade é constante ao longo do ano. Calcule a força de mortalidade constante. Arredonde para 5 casas decimais.", xS, q)
		explanation := fmt.Sprintf("Força constante implica p = exp(-mu), então mu = -ln(1 - q). Com q = %s, a força de mortalidade é %s por ano.", q, ansStr)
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
		question := fmt.Sprintf("Sob força de mortalidade constante, uma vida com idade x = %s tem probabilidade de morte em um ano q = %s. Calcule a probabilidade de sobreviver t = %s anos. Arredonde para 5 casas decimais.", xS, q, tS)
		explanation := fmt.Sprintf("Com força constante, a probabilidade anual de sobrevivência é 1 - q, então a sobrevivência de t anos é $(1 - q)^t$. Com q = %s e t = %s, a probabilidade é %s.", q, tS, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade de morte em um ano q = %s. Sob a hipótese fracionária de Balducci, calcule a probabilidade de sobreviver s = %s anos. Arredonde para 5 casas decimais.", xS, q, s)
		explanation := fmt.Sprintf("A interpolação de Balducci dá a sobrevivência de s anos p/(1 - (1 - s) q) com p = 1 - q. Com q = %s e s = %s, a probabilidade de sobrevivência é %s.", q, s, ansStr)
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
		question := fmt.Sprintf("Uma lei de mortalidade de Gompertz tem força de mortalidade mu(x) = B $c^x$ com B = %s e c = %s. Calcule a força de mortalidade na idade x = %s. Arredonde para 5 casas decimais.", B, c, xS)
		explanation := fmt.Sprintf("Substituindo B = %s, c = %s e x = %s em B $c^x$ obtém-se %s por ano.", B, c, xS, ansStr)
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
		question := fmt.Sprintf("Uma lei de mortalidade de Makeham tem força mu(x) = A + B $c^x$ com A = %s, B = %s e c = %s. Calcule a força de mortalidade na idade x = %s. Arredonde para 5 casas decimais.", A, B, c, xS)
		explanation := fmt.Sprintf("Somando a constante A ao termo de Gompertz obtém-se mu(x) = A + B $c^x$. Com A = %s, B = %s, c = %s e x = %s, a força é %s por ano.", A, B, c, xS, ansStr)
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
		question := fmt.Sprintf("Uma força de Gompertz mu(y) = B $c^y$ tem B = %s e c = %s. Calcule a probabilidade de uma vida com idade x = %s sobreviver t = %s anos. Arredonde para 5 casas decimais.", B, c, xS, tS)
		explanation := fmt.Sprintf("Integrando B $c^y$ da idade x até x + t obtém-se o risco acumulado B $c^x$ ($c^t$ - 1)/ln c. Com B = %s, c = %s, x = %s e t = %s, a sobrevivência é exp(-H) = %s.", B, c, xS, tS, ansStr)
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
		question := fmt.Sprintf("Uma tábua de mortalidade seleta tem $q_[x]$ = %s na idade de seleção x = %s. Durante o período seletivo a mortalidade diminui por um fator r = %s para cada duração adicional da apólice. Calcule $q_[x]$+s para a duração s = %s. Arredonde para 5 casas decimais.", q0, xS, r, sS)
		explanation := fmt.Sprintf("A mortalidade seleta na duração s é $q_[x]$ vezes $r^s$. Com $q_[x]$ = %s, r = %s e s = %s, a probabilidade de morte em um ano é %s.", q0, r, sS, ansStr)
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
		question := fmt.Sprintf("Uma tábua seleta de dois anos na idade de seleção x = %s dá $q_[x]$ = %s e $q_[x]+1$ = %s. Calcule a probabilidade de uma vida recém-selecionada sobreviver ao período seletivo completo de dois anos. Arredonde para 5 casas decimais.", xS, q0, q1)
		explanation := fmt.Sprintf("A probabilidade de sobrevivência de dois anos é (1 - $q_[x]$)(1 - $q_[x]+1$). Com $q_[x]$ = %s e $q_[x]+1$ = %s, o produto é %s.", q0, q1, ansStr)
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
		question := fmt.Sprintf("Uma tábua select-and-ultimate tem um período de seleção de dois anos. Para uma vida selecionada na idade x = %s, as taxas de seleção são $q_[x]$ = %s e $q_[x]+1$ = %s; a taxa ultimate na idade x + 2 é $q_(x+2)$ = %s. Calcule a probabilidade de sobreviver três anos a partir da seleção. Arredonde para 5 casas decimais.", xS, q0, q1, q2)
		explanation := fmt.Sprintf("A sobrevivência por três anos multiplica os três fatores anuais de sobrevivência (1 - $q_[x]$)(1 - $q_[x]+1$)(1 - $q_(x+2)$). Com as taxas dadas, isso é igual a %s.", ansStr)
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
		question := fmt.Sprintf("Um estudo de mortalidade na idade x = %s observa d = %s mortes em exposição central E = %s pessoas-anos. Calcule a taxa central de mortalidade $m_x$. Arredonde para 5 casas decimais.", xS, dS, ES)
		explanation := fmt.Sprintf("A taxa central de mortalidade é o número de mortes dividido pela exposição central, $m_x$ = d/E. Com d = %s e E = %s, a taxa é %s por pessoa-ano.", dS, ES, ansStr)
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
		question := fmt.Sprintf("Uma vida com idade x = %s tem probabilidade de morte em um ano q = %s. Sob a suposição de distribuição uniforme de mortes, calcule a taxa central de mortalidade $m_x$. Arredonde para 5 casas decimais.", xS, q)
		explanation := fmt.Sprintf("Sob a DUM, a exposição média por sobrevivente é 1 - q/2, então $m_x$ = q/(1 - q/2). Com q = %s, a taxa central de mortalidade é %s.", q, ansStr)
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
		question := fmt.Sprintf("Um estudo de mortalidade na idade x = %s observa d = %s mortes em exposição E = %s pessoas-anos. Tratando o número de mortes como Poisson com variância d, calcule o erro padrão da taxa central de mortalidade estimada d/E. Arredonde para 5 casas decimais.", xS, dS, ES)
		explanation := fmt.Sprintf("Para um número de mortes d com distribuição de Poisson, a variância estimada de d/E é $d/E^2$, então o erro padrão é sqrt(d)/E. Com d = %s e E = %s, isso é igual a %s.", dS, ES, ansStr)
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
		question := fmt.Sprintf("Sob a lei de De Moivre com idade limite ômega = %s, uma vida com idade x = %s é acompanhada por t = %s anos. Calcule a probabilidade de sobreviver até a idade x + t. Arredonde para 5 casas decimais.", omegaS, xS, tS)
		explanation := fmt.Sprintf("Sob a lei de De Moivre, a probabilidade de sobrevivência da idade x até x + t é (ômega - x - t)/(ômega - x). Com ômega = %s, x = %s e t = %s, isso dá %s.", omegaS, xS, tS, ansStr)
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
		question := fmt.Sprintf("Sob a lei de De Moivre com idade limite ômega = %s, calcule a força de mortalidade na idade x + s, onde x = %s e s = %s. Arredonde para 5 casas decimais.", omegaS, xS, s)
		explanation := fmt.Sprintf("Para a lei de De Moivre, mu(y) = 1/(ômega - y). Em y = x + s, isso é 1/(ômega - x - s). Com ômega = %s, x = %s e s = %s, a força é %s por ano.", omegaS, xS, s, ansStr)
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
		question := fmt.Sprintf("Um modelo de sobrevivência de Weibull tem parâmetro de escala lambda = %s e parâmetro de forma k = %s. Calcule a probabilidade de sobreviver t = %s anos. Arredonde para 5 casas decimais.", lamS, k, tS)
		explanation := fmt.Sprintf("A sobrevivência de Weibull é $exp(-(t/lambda)^k)$. Com lambda = %s, k = %s e t = %s, a probabilidade de sobrevivência é %s.", lamS, k, tS, ansStr)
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
		question := fmt.Sprintf("Um seguro de vida inteira paga 1 no final do ano da morte de uma vida com idade x = %s. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente $A_x$. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("Com q = 1 - p e v = 1/(1 + i), o valor presente de vida inteira é q v/(1 - p v). Substituindo p = %s e i = %s, obtém-se %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Para um seguro de vida inteira sobre uma vida com idade x = %s, a anuidade antecipada de vida inteira é %s e a taxa de juros efetiva anual é i = %s. Use a identidade anuidade-seguro para calcular o valor presente do seguro de vida inteira por unidade de benefício. Arredonde para 5 casas decimais.", xS, a, i)
		explanation := fmt.Sprintf("A identidade $A_x$ = 1 - d vezes a anuidade antecipada usa d = i/(1 + i). Com i = %s e anuidade antecipada %s, o valor do seguro é %s.", i, a, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira sobre uma vida com idade x = %s paga um benefício de B = %s no final do ano da morte. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o prêmio único de benefício. Arredonde para 2 casas decimais.", xS, BS, p, i)
		explanation := fmt.Sprintf("O prêmio de benefício é B vezes o valor unitário do seguro de vida inteira, onde o valor unitário é q v/(1 - p v) com q = 1 - p e v = 1/(1 + i). Com B = %s, p = %s e i = %s, o prêmio é %s.", BS, p, i, ansStr)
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
		question := fmt.Sprintf("Um seguro temporário de n anos sobre uma vida com idade x = %s paga 1 no final do ano da morte se a morte ocorrer dentro de n = %s anos. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente do seguro temporário. Arredonde para 5 casas decimais.", xS, nS, p, i)
		explanation := fmt.Sprintf("O valor do seguro temporário é q v (1 - $(p v)^n$)/(1 - p v) com q = 1 - p e v = 1/(1 + i). Substituindo p = %s, i = %s e n = %s, obtém-se %s.", p, i, nS, ansStr)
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
		question := fmt.Sprintf("Uma dotação pura de n anos sobre uma vida com idade x = %s paga 1 apenas se a vida sobreviver n = %s anos. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente da dotação pura. Arredonde para 5 casas decimais.", xS, nS, p, i)
		explanation := fmt.Sprintf("O valor da dotação pura é a sobrevivência de n anos vezes $v^n$, que é igual a $(p v)^n$ com v = 1/(1 + i). Com p = %s, i = %s e n = %s, o valor é %s.", p, i, nS, ansStr)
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
		question := fmt.Sprintf("Um seguro de dotação de n anos sobre uma vida com idade x = %s paga 1 no final do ano da morte dentro de n = %s anos ou no vencimento se a vida sobreviver. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente do seguro de dotação. Arredonde para 5 casas decimais.", xS, nS, p, i)
		explanation := fmt.Sprintf("O seguro de dotação é igual ao seguro temporário mais uma dotação pura. Com p = %s, i = %s e n = %s, o valor presente é %s.", p, i, nS, ansStr)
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
		question := fmt.Sprintf("Para um seguro de vida inteira que paga 1 no final do ano da morte de uma vida com idade x = %s, a sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o segundo momento da variável aleatória do valor presente. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("A regra dos momentos avalia a fórmula do seguro de vida inteira com desconto dobrado $v^2$, dando $q v^2/(1 - p v^2)$ com q = 1 - p e v = 1/(1 + i). Com p = %s e i = %s, o segundo momento é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Para um seguro de vida inteira que paga 1 no final do ano da morte de uma vida com idade x = %s, a sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule a variância da variável aleatória do valor presente. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("A variância é o segundo momento menos o quadrado da média, usando A = q v/(1 - p v) e segundo momento $q v^2/(1 - p v^2)$. Com p = %s e i = %s, a variância é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Um seguro temporário de n anos sobre uma vida com idade x = %s paga B = %s no final do ano da morte dentro de n = %s anos. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule a variância da variável aleatória do valor presente. Arredonde para 2 casas decimais.", xS, BS, nS, p, i)
		explanation := fmt.Sprintf("A variância do seguro temporário é $B^2 (E[Z^2] - E[Z]^2)$, onde E[Z] usa v e $E[Z^2]$ usa $v^2$ na mesma fórmula do seguro temporário. Com B = %s, p = %s, i = %s e n = %s, a variância é %s.", BS, p, i, nS, ansStr)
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
		question := fmt.Sprintf("Uma anuidade antecipada de vida inteira sobre uma vida com idade x = %s paga 1 no início de cada ano enquanto a vida sobreviver. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("Somando $(p v)^k$ para k >= 0, obtém-se 1/(1 - p v) com v = 1/(1 + i). Com p = %s e i = %s, o valor da anuidade antecipada é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Uma anuidade postecipada de vida inteira sobre uma vida com idade x = %s paga 1 no final de cada ano enquanto a vida sobreviver. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor atuarial presente. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("Uma anuidade vitalícia postecipada é igual à anuidade antecipada menos o primeiro pagamento, resultando em p v/(1 - p v) com v = 1/(1 + i). Com p = %s e i = %s, o valor é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Uma anuidade vitalícia temporária antecipada de n anos sobre uma vida com idade x = %s paga 1 no início de cada ano enquanto a vida sobreviver, por no máximo n = %s pagamentos. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, nS, p, i)
		explanation := fmt.Sprintf("A anuidade temporária antecipada soma $(p v)^k$ para k de 0 a n - 1, resultando em (1 - $(p v)^n$)/(1 - p v). Com p = %s, i = %s e n = %s, o valor é %s.", p, i, nS, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s, a anuidade vitalícia antecipada é %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente do seguro vitalício correspondente usando a identidade discreta anuidade-seguro. Arredonde para 5 casas decimais.", xS, a, i)
		explanation := fmt.Sprintf("A identidade é $A_x$ = 1 - d vezes a anuidade antecipada com d = i/(1 + i). Com i = %s e anuidade antecipada %s, o valor do seguro é %s.", i, a, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s, a anuidade vitalícia contínua tem valor a-bar = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor do seguro vitalício contínuo usando a identidade contínua anuidade-seguro. Arredonde para 5 casas decimais.", xS, a, i)
		explanation := fmt.Sprintf("A identidade contínua é A-bar = 1 - delta vezes a anuidade contínua, onde delta = ln(1 + i). Com i = %s e anuidade contínua %s, o valor é %s.", i, a, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s, o valor presente do seguro vitalício por unidade é A = %s e a taxa de juros efetiva anual é i = %s. Use a identidade anuidade-seguro para calcular a anuidade vitalícia antecipada. Arredonde para 4 casas decimais.", xS, A, i)
		explanation := fmt.Sprintf("Reorganizando A = 1 - d a obtém-se a = (1 - A)/d com d = i/(1 + i). Com A = %s e i = %s, a anuidade antecipada é %s.", A, i, ansStr)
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
		question := fmt.Sprintf("A taxa de juros efetiva anual é i = %s e os pagamentos são feitos m = %s vezes por ano para uma apólice sobre uma vida com idade x = %s. Calcule o fator de desconto nominal m-ésimo $d^(m)$. Arredonde para 5 casas decimais.", i, mS, xS)
		explanation := fmt.Sprintf("O fator de desconto m-ésimo é m vezes $(1 - (1 + i)^(-1/m))$. Com i = %s e m = %s, isso é igual a %s.", i, mS, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s com valor presente do seguro vitalício A = %s e taxa de juros efetiva anual i = %s, calcule a anuidade vitalícia antecipada m-ésima com m = %s pagamentos por ano usando a relação de distribuição uniforme de mortes. Arredonde para 4 casas decimais.", xS, A, i, mS)
		explanation := fmt.Sprintf("Sob a DUM, o seguro m-ésimo é igual a $(i/i^(m)) A$, e a anuidade antecipada m-ésima é igual a $(1 - A^(m))/d^(m)$, onde $i^(m)$ = m($(1 + i)^(1/m)$ - 1) e $d^(m)$ = m$(1 - (1 + i)^(-1/m))$. Com A = %s, i = %s e m = %s, o valor da anuidade é %s.", A, i, mS, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s, a anuidade antecipada anual é %s, a força de mortalidade é mu = %s e a taxa de juros efetiva anual é i = %s. Aplique a aproximação de Woolhouse para calcular a anuidade antecipada m-ésima com m = %s. Arredonde para 4 casas decimais.", xS, a, mu, i, mS)
		explanation := fmt.Sprintf("A aproximação de Woolhouse é a anuidade antecipada anual menos (m - 1)/(2m) menos ($(m^2 - 1)/(12 m^2)$)(mu + delta), onde delta = ln(1 + i). Com os valores dados e m = %s, a aproximação é %s.", mS, ansStr)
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
		question := fmt.Sprintf("Um seguro vitalício crescente sobre uma vida com idade x = %s paga k no final do ano de apólice k se a morte ocorrer naquele ano. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("O valor do seguro vitalício crescente é q v vezes a soma de (k + 1)$(p v)^k$, que converge para $q v/(1 - p v)^2$. Com p = %s e i = %s, o valor é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Uma anuidade vitalícia crescente antecipada sobre uma vida com idade x = %s paga k no início do ano k para k = 1, 2 e assim por diante enquanto a vida sobreviver. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, p, i)
		explanation := fmt.Sprintf("A anuidade crescente antecipada soma (k + 1)$(p v)^k$, que converge para $1/(1 - p v)^2$. Com p = %s e i = %s, o valor é %s.", p, i, ansStr)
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
		question := fmt.Sprintf("Um seguro temporário decrescente de n anos sobre uma vida com idade x = %s paga n - k em caso de morte no ano de apólice k + 1 para k de 0 a n - 1, com n = %s. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, nS, p, i)
		explanation := fmt.Sprintf("O valor do seguro temporário decrescente é q v vezes a soma de $(n - k) r^k$ com r = p v, que converge para $q v (n - (n + 1)r + r^{n+1})/(1 - r)^2$. Com p = %s, i = %s e n = %s, o valor é %s.", p, i, nS, ansStr)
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
		question := fmt.Sprintf("Duas vidas independentes com idades x = %s e y = %s têm probabilidades de sobrevivência anual p1 = %s e p2 = %s. Calcule a probabilidade de o status de vida conjunta sobreviver t = %s anos. Arredonde para 5 casas decimais.", xS, yS, p1, p2, tS)
		explanation := fmt.Sprintf("O status de vida conjunta sobrevive t anos apenas quando ambas as vidas independentes sobrevivem, então a probabilidade é $(p1 p2)^t$. Com p1 = %s, p2 = %s e t = %s, isso é %s.", p1, p2, tS, ansStr)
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
		question := fmt.Sprintf("Uma anuidade antecipada de vida conjunta paga 1 no início de cada ano enquanto ambas as duas vidas independentes com idades x = %s e y = %s estiverem vivas. Suas probabilidades de sobrevivência anual são p1 = %s e p2 = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, yS, p1, p2, i)
		explanation := fmt.Sprintf("A probabilidade de sobrevivência conjunta a cada ano é p1 p2, então a anuidade antecipada é igual a 1/(1 - p1 p2 v) com v = 1/(1 + i). Substituindo os valores dados obtém-se %s.", ansStr)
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
		question := fmt.Sprintf("Um seguro de último sobrevivente paga 1 no final do ano da segunda morte de duas vidas independentes com idades x = %s e y = %s. As probabilidades de sobrevivência anual são p1 = %s e p2 = %s, e a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, yS, p1, p2, i)
		explanation := fmt.Sprintf("O valor do seguro de último sobrevivente é igual aos dois valores de seguro de vida individual menos o valor do seguro conjunto de primeira morte. Com p1 = %s, p2 = %s e i = %s, o valor é %s.", p1, p2, i, ansStr)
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
		question := fmt.Sprintf("Uma anuidade antecipada reversível paga 1 no início de cada ano a uma vida com idade y = %s somente após a morte de outra vida independente com idade x = %s. Suas probabilidades de sobrevivência anual são px = %s e py = %s; a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", yS, xS, px, py, i)
		explanation := fmt.Sprintf("A anuidade reversível é igual à anuidade antecipada de vida individual para y menos a anuidade antecipada de vida conjunta para x e y. Com px = %s, py = %s e i = %s, o valor é %s.", px, py, i, ansStr)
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
		question := fmt.Sprintf("Um seguro contingente paga 1 no final do ano em que a vida x = %s morre, desde que a vida y = %s ainda esteja viva naquele momento. As vidas são independentes com probabilidades de sobrevivência anual px = %s e py = %s; a taxa de juros efetiva anual é i = %s. Calcule o valor presente atuarial. Arredonde para 5 casas decimais.", xS, yS, px, py, i)
		explanation := fmt.Sprintf("Somando ao longo dos anos de morte obtém-se qx py v/(1 - px py v), onde qx = 1 - px e v = 1/(1 + i). Com px = %s, py = %s e i = %s, o valor é %s.", px, py, i, ansStr)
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
		question := fmt.Sprintf("Duas vidas independentes com idades x = %s e y = %s têm probabilidades de sobrevivência anual px = %s e py = %s. Calcule a probabilidade de x morrer durante um ano de apólice e y sobreviver até o final desse mesmo ano. Arredonde para 5 casas decimais.", xS, yS, px, py)
		explanation := fmt.Sprintf("Somando os eventos mutuamente exclusivos de ano de morte obtém-se qx py/(1 - px py), onde qx = 1 - px. Com px = %s e py = %s, a probabilidade é %s.", px, py, ansStr)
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
		question := fmt.Sprintf("Um modelo de múltiplos decrementos para uma vida com idade x = %s tem probabilidades independentes de decremento único qd = %s para morte e qw = %s para saída. Trate as forças associadas como constantes ao longo do ano e calcule a probabilidade de morte por múltiplos decrementos durante o ano. Arredonde para 5 casas decimais.", xS, qd, qw)
		explanation := fmt.Sprintf("As forças independentes são os logaritmos negativos das probabilidades de sobrevivência únicas. Com qd = %s e qw = %s, a sobrevivência total é $exp(-(mu_d + mu_w))$ e a probabilidade de morte por múltiplos decrementos é $mu_d$/($mu_d$ + $mu_w$) vezes um menos a sobrevivência total, resultando em %s.", qd, qw, ansStr)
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
		question := fmt.Sprintf("Uma tábua de múltiplos decrementos para uma vida com idade x = %s reporta probabilidades de múltiplos decrementos qd = %s para morte e qw = %s para retirada durante o ano. Sob forças constantes dentro do ano, recupere a probabilidade de decremento único associada à morte. Arredonde para 5 casas decimais.", xS, qd, qw)
		explanation := fmt.Sprintf("Com probabilidade de decremento total q = qd + qw e sobrevivência total 1 - q, a probabilidade de morte única associada é $1 - (1 - q)^{qd/q}$. Com qd = %s e qw = %s, isso é igual a %s.", qd, qw, ansStr)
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
		question := fmt.Sprintf("Um seguro temporário de um ano para uma vida com idade x = %s paga B = %s no final do ano se a morte ocorrer durante o ano. O modelo de múltiplos decrementos tem probabilidades de decremento único qd = %s para morte e qw = %s para retirada, e a taxa de juros efetiva anual é i = %s. Calcule o prêmio único líquido usando forças constantes dentro do ano. Arredonde para 2 casas decimais.", xS, BS, qd, qw, i)
		explanation := fmt.Sprintf("A probabilidade de morte por múltiplos decrementos sob forças constantes é $(mu_d/(mu_d + mu_w))(1 - exp(-(mu_d + mu_w)))$, onde cada força é o negativo do logaritmo de sua probabilidade de sobrevivência única. Descontando B vezes essa probabilidade a v = 1/(1 + i) com qd = %s, qw = %s e B = %s, obtém-se %s.", qd, qw, BS, ansStr)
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
		question := fmt.Sprintf("Um seguro de vida inteira para uma vida com idade x = %s tem capital segurado B = %s, valor atuarial presente A = %s por unidade de benefício e anuidade vitalícia antecipada %s. Usando o princípio de equivalência, calcule o prêmio anual nivelado líquido. Arredonde para 2 casas decimais.", xS, BS, A, a)
		explanation := fmt.Sprintf("O princípio de equivalência iguala o valor presente dos prêmios ao valor presente dos benefícios, resultando em B A dividido pela anuidade antecipada. Com B = %s, A = %s e anuidade antecipada %s, o prêmio líquido é %s.", BS, A, a, ansStr)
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
		question := fmt.Sprintf("Um seguro temporário de n anos para uma vida com idade x = %s com n = %s tem capital segurado B = %s, valor do seguro temporário A = %s por unidade e anuidade temporária antecipada %s. Calcule o prêmio anual nivelado líquido pelo princípio de equivalência. Arredonde para 2 casas decimais.", xS, nS, BS, A, a)
		explanation := fmt.Sprintf("O prêmio anual nivelado líquido é igual a B A dividido pela anuidade temporária antecipada. Com B = %s, A = %s e anuidade antecipada %s, o prêmio é %s.", BS, A, a, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s tem capital segurado B = %s e valor do seguro de vida inteira A = %s por unidade. Os prêmios líquidos são pagáveis apenas por h = %s anos, com anuidade temporária antecipada de h anos %s. Calcule o valor anual do prêmio líquido limitado. Arredonde para 2 casas decimais.", xS, BS, A, hS, a)
		explanation := fmt.Sprintf("Igualando os benefícios B A aos prêmios pagos ao longo de h anos, obtém-se o prêmio B A dividido pela anuidade antecipada de h anos. Com B = %s, A = %s e anuidade antecipada %s, o prêmio é %s.", BS, A, a, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s paga B = %s no final do ano da morte e tem prêmio anual P = %s pago no início de cada ano. Se a morte ocorre no final do ano n = %s e a taxa de juros é i = %s, calcule a perda realizada na emissão. Arredonde para 2 casas decimais.", xS, BS, PS, nS, i)
		explanation := fmt.Sprintf("Com v = 1/(1 + i) e d = i/(1 + i), a perda é B $v^n$ menos P vezes a anuidade antecipada de n anos (1 - $v^n$)/d. Com B = %s, P = %s, i = %s e n = %s, a perda é %s.", BS, PS, i, nS, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s tem capital segurado B = %s, valor do seguro de vida inteira A = %s por unidade e anuidade antecipada %s. O prêmio anual efetivamente cobrado é P = %s. Calcule a perda esperada na emissão. Arredonde para 2 casas decimais.", xS, BS, A, a, PS)
		explanation := fmt.Sprintf("A perda esperada é igual ao valor presente esperado dos benefícios menos os prêmios, B A - P a. Com B = %s, A = %s, P = %s e anuidade antecipada %s, a perda esperada é %s.", BS, A, PS, a, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s paga B = %s no final do ano da morte e cobra prêmio anual P = %s no início de cada ano. A sobrevivência anual é p = %s e a taxa de juros efetiva anual é i = %s. Calcule a variância da perda na emissão. Arredonde para 2 casas decimais.", xS, BS, PS, p, i)
		explanation := fmt.Sprintf("A perda é uma função afim do benefício por morte descontado, então sua variância é $(B + P/d)^2$ vezes a variância do benefício unitário de vida inteira, onde d = i/(1 + i) e a variância unitária é o segundo momento $q v^2/(1 - p v^2)$ menos o quadrado de q v/(1 - p v). Com B = %s, P = %s, p = %s e i = %s, a variância é %s.", BS, PS, p, i, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s tem capital segurado B = %s, valor do seguro A = %s por unidade e anuidade anual antecipada %s. As despesas são um valor inicial E0 = %s na emissão, uma despesa anual fixa e = %s e comissão c = %s como fração de cada prêmio. Calcule o prêmio bruto nivelado. Arredonde para 2 casas decimais.", xS, BS, A, a, E0S, eS, c)
		explanation := fmt.Sprintf("Igualando o prêmio bruto G vezes a anuidade antecipada aos benefícios mais despesas iniciais mais despesas anuais e comissão, obtém-se G = (B A + E0 + e a)/((1 - c) a). Com os valores dados e c = %s, o prêmio bruto é %s.", c, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira para uma vida com idade x = %s tem capital segurado B = %s, valor do seguro A = %s por unidade e anuidade anual antecipada %s. As despesas são c = %s de cada prêmio e a seguradora visa uma margem de lucro r = %s de cada prêmio. Calcule o prêmio bruto nivelado. Arredonde para 2 casas decimais.", xS, BS, A, a, c, r)
		explanation := fmt.Sprintf("Os benefícios B A mais as parcelas de despesa e lucro do prêmio dão G a = B A + (c + r) G a, então G = B A/((1 - c - r) a). Com c = %s, r = %s e os valores dados da apólice, o prêmio bruto é %s.", c, r, ansStr)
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
		question := fmt.Sprintf("Uma apólice temporária de n anos para uma vida com idade x = %s com n = %s tem capital segurado B = %s, valor do seguro temporário A = %s por unidade e anuidade temporária antecipada %s. As despesas são um desembolso inicial E0 = %s e despesas anuais fixas e = %s por ano. Calcule o prêmio bruto nivelado. Arredonde para 2 casas decimais.", xS, nS, BS, A, a, E0S, eS)
		explanation := fmt.Sprintf("O prêmio bruto G satisfaz G a = B A + E0 + e a, então G = (B A + E0 + e a)/a. Com B = %s, A = %s, E0 = %s, e = %s e anuidade antecipada %s, o prêmio é %s.", BS, A, E0S, eS, a, ansStr)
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
		question := fmt.Sprintf("Na duração da apólice t = %s de uma apólice de vida inteira emitida na idade x = %s, o capital segurado é B = %s, o valor futuro do seguro é A = %s por unidade e a anuidade futura antecipada é %s. O prêmio anual líquido é P = %s. Calcule a reserva prospectiva de prêmio líquido. Arredonde para 2 casas decimais.", tS, xS, BS, A, a, PS)
		explanation := fmt.Sprintf("A reserva prospectiva é o valor futuro do benefício menos os prêmios futuros, V = B A - P a. Com B = %s, A = %s, P = %s e anuidade antecipada %s, a reserva é %s.", BS, A, PS, a, ansStr)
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
		question := fmt.Sprintf("Para uma apólice temporária emitida na idade x = %s com prazo original n = %s, na duração t = %s o capital segurado restante é B = %s, o valor restante do seguro temporário é A = %s por unidade e a anuidade antecipada restante é %s. O prêmio anual líquido é P = %s. Calcule a reserva prospectiva. Arredonde para 2 casas decimais.", xS, nS, tS, BS, A, a, PS)
		explanation := fmt.Sprintf("A reserva prospectiva para a cobertura temporária restante é B A menos P vezes a anuidade antecipada restante. Com B = %s, A = %s, P = %s e anuidade antecipada %s, a reserva é %s.", BS, A, PS, a, ansStr)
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
		question := fmt.Sprintf("Uma apólice de vida inteira emitida na idade x = %s tem capital segurado B = %s, valor do seguro na emissão A0 = %s por unidade e anuidade antecipada na emissão %s. Na duração t = %s o valor futuro do seguro é At = %s por unidade e a anuidade futura antecipada é %s. Calcule a reserva prospectiva de prêmio líquido. Arredonde para 2 casas decimais.", xS, BS, A0, a0, tS, At, at)
		explanation := fmt.Sprintf("Primeiro use a equivalência na emissão para obter P = B A0/a0. Então a reserva prospectiva na duração t é B At - P vezes a anuidade futura antecipada. Com B = %s, A0 = %s, a0 = %s, At = %s e anuidade futura antecipada %s, a reserva é %s.", BS, A0, a0, At, at, ansStr)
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
		question := fmt.Sprintf("Na duração t = %s de uma apólice emitida na idade x = %s, os prêmios líquidos passados são P = %s por ano, a anuidade antecipada passada é %s, o valor passado do seguro temporário é A = %s por unidade e o capital segurado é B = %s. O fator de dote puro de t anos é %s. Calcule a reserva retrospectiva. Arredonde para 2 casas decimais.", tS, xS, PS, a, A, BS, E)
		explanation := fmt.Sprintf("Acumular os prêmios passados menos os benefícios passados e dividir pelo fator de dote puro dá V = (P a - B A)/E. Com P = %s, anuidade antecipada %s, B = %s, valor passado do seguro %s e fator %s, a reserva retrospectiva é %s.", PS, a, BS, A, E, ansStr)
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
		question := fmt.Sprintf("Para uma vida com idade x = %s com probabilidade de sobrevivência anual p = %s e taxa de juros efetiva anual i = %s, calcule o fator de dote puro de t anos para t = %s anos. Arredonde para 6 casas decimais.", xS, p, i, tS)
		explanation := fmt.Sprintf("O fator de dote puro é a sobrevivência de t anos vezes $v^t$, que é igual a $(p v)^t$ com v = 1/(1 + i). Com p = %s, i = %s e t = %s, o fator é %s.", p, i, tS, ansStr)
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
		question := fmt.Sprintf("Uma apólice emitida na idade x = %s tem prêmio anual líquido P = %s e anuidade antecipada passada %s. A taxa de juros efetiva anual é i = %s, a probabilidade de sobreviver até a duração t = %s é ps = %s; a apólice ainda está em vigor. Calcule os prêmios passados acumulados por sobrevivente na duração t. Arredonde para 2 casas decimais.", xS, PS, a, i, tS, ps)
		explanation := fmt.Sprintf("Acumular o valor presente dos prêmios passados até o tempo t e dividir pela probabilidade de sobrevivência dá P a $(1 + i)^t$/ps. Com P = %s, anuidade antecipada %s, i = %s, ps = %s e t = %s, o valor acumulado por sobrevivente é %s.", PS, a, i, ps, tS, ansStr)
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
		question := fmt.Sprintf("Na duração t de uma apólice para uma vida com idade x + t = %s, a reserva é V = %s, o prêmio anual líquido é P = %s e o capital segurado é B = %s. A probabilidade de morte em um ano é q = %s e a taxa de juros efetiva anual é i = %s. Calcule a reserva do próximo ano V em t + 1 a partir da recursão da reserva. Arredonde para 2 casas decimais.", xS, VtS, PS, BS, q, i)
		explanation := fmt.Sprintf("A recursão de um ano é (V + P)(1 + i) = q B + (1 - q) $V_next$. Com V = %s, P = %s, i = %s, q = %s e B = %s, resolvendo para $V_next$ obtém-se %s.", VtS, PS, i, q, BS, ansStr)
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
		question := fmt.Sprintf("Na duração t + 1 para uma apólice de uma vida com idade x + t = %s, a reserva é $V_next$ = %s, o prêmio líquido anual é P = %s e o capital segurado é B = %s. A probabilidade de morte em um ano é q = %s e a taxa de juros efetiva anual é i = %s. Calcule a reserva anterior V na duração t resolvendo a recursão para trás. Arredonde para 2 casas decimais.", xS, VnextS, PS, BS, q, i)
		explanation := fmt.Sprintf("Reorganizando (V + P)(1 + i) = q B + (1 - q) $V_next$ obtém-se V = (q B + (1 - q) $V_next$)/(1 + i) - P. Com $V_next$ = %s, P = %s, q = %s, B = %s e i = %s, a reserva anterior é %s.", VnextS, PS, q, BS, i, ansStr)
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
		question := fmt.Sprintf("Na duração t para uma apólice de uma vida com idade x + t = %s, o capital segurado é B = %s, a reserva é V = %s, a probabilidade de morte em um ano é q = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente do encargo de mortalidade esperado para o próximo ano, $(1 + i)^(-1) q (B - V)$. Arredonde para 2 casas decimais.", xS, BS, VS, q, i)
		explanation := fmt.Sprintf("O valor líquido em risco é B - V, então o valor presente esperado do encargo de mortalidade é q (B - V)/(1 + i). Com B = %s, V = %s, q = %s e i = %s, o encargo é %s.", BS, VS, q, i, ansStr)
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
		question := fmt.Sprintf("Na duração t de uma apólice contínua de uma vida com idade x + t = %s, a reserva é V = %s, a força de juros é delta = %s, a taxa de prêmio contínua é P = %s, a força de mortalidade é mu = %s e o capital por morte é B = %s. Calcule a derivada de Thiele dV/dt. Arredonde para 2 casas decimais.", xS, VS, delta, PS, mu, BS)
		explanation := fmt.Sprintf("A equação diferencial de Thiele dá dV/dt = delta V + P - mu (B - V). Com V = %s, delta = %s, P = %s, mu = %s e B = %s, a derivada é %s.", VS, delta, PS, mu, BS, ansStr)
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
		question := fmt.Sprintf("Uma apólice contínua de uma vida com idade x + t = %s tem força de mortalidade constante mu = %s, força de juros delta = %s, taxa de prêmio contínua P = %s e capital por morte B = %s. Calcule a reserva de equilíbrio na qual a derivada de Thiele é zero. Arredonde para 2 casas decimais.", xS, mu, delta, PS, BS)
		explanation := fmt.Sprintf("Igualando dV/dt = delta V + P - mu (B - V) a zero obtém-se V = (mu B - P)/(mu + delta). Com mu = %s, B = %s, P = %s e delta = %s, a reserva de equilíbrio é %s.", mu, BS, PS, delta, ansStr)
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
		question := fmt.Sprintf("Uma apólice contínua de uma vida com idade x = %s começa com reserva V0 = %s na duração 0. A força de mortalidade é mu = %s, a força de juros é delta = %s, a taxa de prêmio é P = %s e o capital por morte é B = %s. Usando a equação de Thiele com forças constantes, calcule a reserva em t = %s anos. Arredonde para 2 casas decimais.", xS, V0S, mu, delta, PS, BS, tS)
		explanation := fmt.Sprintf("Escreva Vstar = (mu B - P)/(mu + delta). A equação linear de Thiele tem solução V(t) = Vstar + (V0 - Vstar) exp((mu + delta) t). Com os valores dados e t = %s, a reserva é %s.", tS, ansStr)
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
		question := fmt.Sprintf("Uma apólice temporária de dois anos de uma vida com idade x = %s paga B = %s no final do ano de morte, tem reserva V1 = %s após o primeiro ano e zero após o segundo ano. As probabilidades de morte em um ano são q0 = %s e q1 = %s; a taxa de juros efetiva anual é i = %s. Calcule a variância da perda na emissão usando o teorema de Hattendorff. Arredonde para 2 casas decimais.", xS, BS, V1S, q0, q1, i)
		explanation := fmt.Sprintf("O teorema de Hattendorff torna as duas componentes anuais de perda não correlacionadas, então suas variâncias se somam. O termo do primeiro ano é $v^2$ q0 (1 - q0)$(B - V1)^2$ e o termo do segundo ano é $v^4$ (1 - q0) q1 (1 - q1) $B^2$, com v = 1/(1 + i). Com os valores dados a variância total é %s.", ansStr)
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
		question := fmt.Sprintf("Para uma apólice de uma vida com idade x = %s, três variáveis aleatórias de perda anual alocada têm variâncias v1 = %s, v2 = %s e v3 = %s. Pelo teorema de Hattendorff essas perdas anuais são dois a dois não correlacionadas. Calcule a variância de sua soma. Arredonde para 2 casas decimais.", xS, v1, v2, v3)
		explanation := fmt.Sprintf("Covariância dois a dois nula significa que a variância da soma é a soma das variâncias. Somando %s, %s e %s obtém-se %s.", v1, v2, v3, ansStr)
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
		question := fmt.Sprintf("Para uma apólice de uma vida com idade x + t = %s, o capital por morte é B = %s, a reserva no final do ano é V = %s, a probabilidade de morte em um ano é q = %s e a taxa de juros efetiva anual é i = %s. Calcule a variância da perda anual para este ano de apólice. Arredonde para 2 casas decimais.", xS, BS, VS, q, i)
		explanation := fmt.Sprintf("Condicionado a estar vivo no início do ano, a variância da perda anual é $v^2$ q (1 - q)$(B - V)^2$ com v = 1/(1 + i). Com B = %s, V = %s, q = %s e i = %s, a variância é %s.", BS, VS, q, i, ansStr)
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
		question := fmt.Sprintf("Um modelo de invalidez de dois estados para uma vida com idade x = %s tem probabilidade de transição em um ano pad = %s de ativo para inválido e pda = %s de inválido para ativo. Calcule a probabilidade de passar de ativo para inválido ao longo de dois anos. Arredonde para 5 casas decimais.", xS, pad, pda)
		explanation := fmt.Sprintf("Um caminho de dois passos pode permanecer ativo e então tornar-se inválido, ou tornar-se inválido e então permanecer inválido, dando pad (1 - pad) + pad (1 - pda). Com pad = %s e pda = %s, a probabilidade é %s.", pad, pda, ansStr)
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
		question := fmt.Sprintf("Um modelo multiestado para uma vida com idade x = %s tem probabilidade em um ano pdd = %s de permanecer no estado inválido e caso contrário deixa esse estado. Calcule o número esperado de anos passados no estado inválido a partir da entrada. Arredonde para 2 casas decimais.", xS, pdd)
		explanation := fmt.Sprintf("O número de anos no estado é geométrico com probabilidade de saída 1 - pdd, então sua média é 1/(1 - pdd). Com pdd = %s, a duração esperada é %s anos.", pdd, ansStr)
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
		question := fmt.Sprintf("Em um modelo multiestado para uma vida com idade x = %s, um benefício por invalidez B = %s é pago no final do ano se a vida passa de ativo para inválido durante esse ano. A probabilidade de transição em um ano é pad = %s e a taxa de juros efetiva anual é i = %s. Calcule o valor presente desse benefício por invalidez de um ano. Arredonde para 2 casas decimais.", xS, BS, pad, i)
		explanation := fmt.Sprintf("O benefício descontado esperado para o ano é B v pad com v = 1/(1 + i). Com B = %s, pad = %s e i = %s, o valor presente é %s.", BS, pad, i, ansStr)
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
		question := fmt.Sprintf("Em um teste de lucro para uma apólice de uma vida com idade x = %s, a reserva inicial é V0 = %s, o prêmio bruto é G = %s, a despesa é E = %s, a taxa de juros é i = %s, a probabilidade de morte em um ano é q = %s, o capital por morte é B = %s e a reserva final é V1 = %s. Calcule o lucro anual. Arredonde para 2 casas decimais.", xS, V0S, GS, ES, i, q, BS, V1S)
		explanation := fmt.Sprintf("O lucro anual é (V0 + G - E)(1 + i) menos q B menos (1 - q) V1. Substituindo V0 = %s, G = %s, E = %s, i = %s, q = %s, B = %s e V1 = %s obtém-se %s.", V0S, GS, ES, i, q, BS, V1S, ansStr)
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
		question := fmt.Sprintf("Um teste de lucro para uma apólice de uma vida com idade x = %s projeta lucros pr1 = %s no final do ano 1, pr2 = %s no final do ano 2 e pr3 = %s no final do ano 3. A taxa de desconto de risco é i = %s. Calcule o valor presente da assinatura de lucro. Arredonde para 2 casas decimais.", xS, pr1S, pr2S, pr3S, i)
		explanation := fmt.Sprintf("Descontando cada lucro por $v^t$ com v = 1/(1 + i) obtém-se pr1 v + pr2 $v^2$ + pr3 $v^3$. Com os lucros %s, %s e %s e i = %s, o valor presente é %s.", pr1S, pr2S, pr3S, i, ansStr)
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
		question := fmt.Sprintf("No início de um ano de apólice para uma vida com idade x = %s, a participação nos ativos é AS0 = %s, o prêmio é G = %s e a despesa é E = %s. A taxa de juros é i = %s, a probabilidade de morte em um ano é q = %s e o capital por morte é B = %s. Calcule a participação nos ativos no final do ano por apólice sobrevivente. Arredonde para 2 casas decimais.", xS, AS0S, GS, ES, i, q, BS)
		explanation := fmt.Sprintf("Rolando a participação nos ativos para frente obtém-se (AS0 + G - E)(1 + i) menos q B, tudo dividido pela probabilidade de sobrevivência 1 - q. Com os valores dados a participação nos ativos é %s.", ansStr)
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
		question := fmt.Sprintf("Uma carteira contém n = %s apólices independentes. Cada apólice tem número de sinistros de Poisson com média lambda = %s e severidade de sinistro exponencial com média theta = %s. Calcule o valor esperado do montante agregado de sinistros da carteira. Arredonde para 2 casas decimais.", nS, lam, thetaS)
		explanation := fmt.Sprintf("Para cada apólice o sinistro agregado esperado é lambda vezes theta, e a independência soma as esperanças ao longo das n apólices. Com n = %s, lambda = %s e theta = %s, a perda agregada esperada é %s.", nS, lam, thetaS, ansStr)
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
		question := fmt.Sprintf("Uma carteira contém n = %s apólices independentes. Cada apólice tem número de sinistros de Poisson com média lambda = %s e severidade de sinistro exponencial com média theta = %s. Calcule a variância do montante agregado de sinistros da carteira. Arredonde para 2 casas decimais.", nS, lam, thetaS)
		explanation := fmt.Sprintf("Para uma apólice a variância é lambda vezes o segundo momento da severidade, e uma severidade exponencial com média theta tem segundo momento 2 $theta^2$. Multiplicando por n = %s com lambda = %s e theta = %s obtém-se a variância %s.", nS, lam, thetaS, ansStr)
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
		question := fmt.Sprintf("Uma carteira tem n = %s apólices independentes, cada uma com número de sinistros de Poisson de média lambda = %s e severidade de sinistro exponencial de média theta = %s. Todo sinistro está sujeito a uma franquia ordinária d = %s. Calcule o valor esperado do montante agregado pago pela seguradora após a franquia. Arredonde para 2 casas decimais.", nS, lam, thetaS, dS)
		explanation := fmt.Sprintf("Para uma severidade exponencial o pagamento esperado acima da franquia d é theta exp(-d/theta), então a esperança da carteira é n lambda theta exp(-d/theta). Com n = %s, lambda = %s, theta = %s e d = %s, o pagamento esperado é %s.", nS, lam, thetaS, dS, ansStr)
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
		question := fmt.Sprintf("Uma carteira tem n = %s apólices independentes e homogêneas. Cada apólice gera um sinistro com probabilidade q = %s e o valor do sinistro é fixo em c = %s quando ocorre. Calcule a perda agregada esperada. Arredonde para 2 casas decimais.", nS, q, cS)
		explanation := fmt.Sprintf("Cada apólice tem perda esperada q c e a independência soma as esperanças, então a média da carteira é n q c. Com n = %s, q = %s e c = %s, a perda agregada esperada é %s.", nS, q, cS, ansStr)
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
		question := fmt.Sprintf("Uma carteira tem n = %s apólices independentes e homogêneas. Cada apólice gera um valor de sinistro fixo c = %s com probabilidade q = %s e zero caso contrário. Calcule a variância da perda agregada. Arredonde para 2 casas decimais.", nS, cS, q)
		explanation := fmt.Sprintf("Cada apólice tem variância q (1 - q) $c^2$ e a independência soma as variâncias, então a variância da carteira é n q (1 - q) $c^2$. Com n = %s, q = %s e c = %s, a variância é %s.", nS, q, cS, ansStr)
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
		question := fmt.Sprintf("Uma carteira de riscos individuais tem duas classes independentes. A classe 1 tem n1 = %s apólices com probabilidade de sinistro q1 = %s e sinistro fixo c1 = %s. A classe 2 tem n2 = %s apólices com probabilidade de sinistro q2 = %s e sinistro fixo c2 = %s. Calcule a perda agregada esperada. Arredonde para 2 casas decimais.", n1S, q1, c1S, n2S, q2, c2S)
		explanation := fmt.Sprintf("A perda agregada esperada soma as médias das classes n1 q1 c1 e n2 q2 c2. Com os tamanhos de classe, probabilidades e valores de sinistro dados, a perda esperada total é %s.", ansStr)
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
		question := fmt.Sprintf("Em um modelo de risco coletivo, o número de sinistros tem média mN = %s e variância vN = %s. A severidade dos sinistros, independente, tem média mX = %s e variância vX = %s. Calcule a variância dos sinistros agregados. Arredonde para 2 casas decimais.", mN, vN, mXS, vXS)
		explanation := fmt.Sprintf("A lei da variância total dá $Var(S) = E[N] Var(X) + Var(N) E[X]^2$. Substituindo mN = %s, vN = %s, mX = %s e vX = %s obtém-se %s.", mN, vN, mXS, vXS, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados formam um modelo de Poisson composto com frequência de Poisson de média lambda = %s e severidade gama com forma alpha = %s e escala theta = %s. Calcule a variância dos sinistros agregados. Arredonde para 2 casas decimais.", lam, alphaS, thetaS)
		explanation := fmt.Sprintf("Uma severidade gama com forma alpha e escala theta tem média alpha theta e variância alpha $theta^2$, então seu segundo momento é alpha (alpha + 1) $theta^2$. A variância de Poisson composto é igual a lambda vezes o segundo momento da severidade, resultando em %s para lambda = %s, alpha = %s e theta = %s.", ansStr, lam, alphaS, thetaS)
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
		question := fmt.Sprintf("Uma carteira tem n = %s apólices independentes, cada uma com número de sinistros de Poisson de média lambda = %s por apólice por ano. Calcule a probabilidade de a carteira ter zero sinistros em um ano. Arredonde para 4 casas decimais.", nS, lam)
		explanation := fmt.Sprintf("A soma de contagens de Poisson independentes tem média n lambda, então a probabilidade de zero sinistros é exp(-n lambda). Com n = %s e lambda = %s, a probabilidade é %s.", nS, lam, ansStr)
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
		question := fmt.Sprintf("Duas carteiras independentes de Poisson composto são combinadas. A carteira 1 tem taxa lambda1 = %s e severidade exponencial de média mu1 = %s. A carteira 2 tem taxa lambda2 = %s e severidade exponencial de média mu2 = %s. Calcule a perda agregada esperada da carteira combinada. Arredonde para 2 casas decimais.", lam1, mu1S, lam2, mu2S)
		explanation := fmt.Sprintf("O modelo combinado é Poisson composto com taxa lambda1 + lambda2 e uma mistura de severidades, então sua média é lambda1 mu1 + lambda2 mu2. Com as taxas e médias dadas, a perda combinada esperada é %s.", ansStr)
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
		question := fmt.Sprintf("Duas carteiras independentes de Poisson composto são combinadas. A carteira 1 tem taxa lambda1 = %s e severidade exponencial de média theta1 = %s. A carteira 2 tem taxa lambda2 = %s e severidade exponencial de média theta2 = %s. Calcule a variância da perda agregada combinada. Arredonde para 2 casas decimais.", lam1, theta1S, lam2, theta2S)
		explanation := fmt.Sprintf("Variâncias independentes se somam, e para severidade exponencial o segundo momento é 2 $theta^2$, então cada variância de Poisson composto é lambda vezes 2 $theta^2$. Somando com lambda1 = %s, theta1 = %s, lambda2 = %s e theta2 = %s obtém-se %s.", lam1, theta1S, lam2, theta2S, ansStr)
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
		question := fmt.Sprintf("Um processo de perda de Poisson composto tem taxa lambda = %s e valores de sinistro com média mu = %s. Cada sinistro é classificado independentemente como tipo A com probabilidade p = %s, o que afina o processo. Calcule a perda agregada esperada apenas dos sinistros do tipo A. Arredonde para 2 casas decimais.", lam, muS, p)
		explanation := fmt.Sprintf("O afinamento faz os sinistros do tipo A serem Poisson composto com taxa lambda p, então sua perda agregada esperada é lambda p mu. Com lambda = %s, p = %s e mu = %s, a perda esperada é %s.", lam, p, muS, ansStr)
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
		question := fmt.Sprintf("A frequência de sinistros N é uma mistura Poisson-gama: condicional a lambda, N é Poisson com média lambda; lambda segue uma distribuição gama com forma alpha = %s e escala theta = %s. Calcule a variância de N. Arredonde para 2 casas decimais.", alphaS, theta)
		explanation := fmt.Sprintf("A mistura Poisson-gama dá uma frequência binomial negativa com média alpha theta e variância alpha theta (1 + theta). Com alpha = %s e theta = %s, a variância é %s.", alphaS, theta, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados têm frequência N de uma mistura Poisson-gama com forma alpha = %s e escala theta = %s. A severidade independente tem média mu = %s e desvio padrão sigma = %s. Calcule a variância dos sinistros agregados. Arredonde para 2 casas decimais.", alphaS, theta, muS, sigmaS)
		explanation := fmt.Sprintf("A frequência tem média alpha theta e variância alpha theta (1 + theta), então a variância composta é a média vezes a variância da severidade mais a variância da frequência vezes a média da severidade ao quadrado. Com alpha = %s, theta = %s, mu = %s e sigma = %s, a variância é %s.", alphaS, theta, muS, sigmaS, ansStr)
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
		question := fmt.Sprintf("A frequência de sinistros N segue uma mistura Poisson-gama com forma gama alpha = %s e escala theta = %s, então N tem distribuição binomial negativa. Calcule a probabilidade de N ser igual a zero. Arredonde para 5 casas decimais.", alphaS, theta)
		explanation := fmt.Sprintf("Fazendo a média da probabilidade de zero de Poisson exp(-lambda) sobre uma distribuição de mistura gama obtém-se $(1 + theta)^(-alpha)$. Com alpha = %s e theta = %s, a probabilidade de zero sinistros é %s.", alphaS, theta, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados S seguem um modelo de Poisson composto com taxa lambda = %s. Cada severidade de sinistro é 1 com probabilidade f1 = %s e 2 com probabilidade 1 - f1. Aplique a recursão de Panjer para calcular P(S = 2). Arredonde para 6 casas decimais.", lam, f1)
		explanation := fmt.Sprintf("Para frequência de Poisson, os parâmetros de Panjer são a = 0 e b = lambda. A recursão dá P(S = 0) = exp(-lambda), P(S = 1) = lambda f1 P(S = 0) e P(S = 2) = (lambda/2) f1 P(S = 1) + lambda (1 - f1) P(S = 0). Com lambda = %s e f1 = %s, P(S = 2) é %s.", lam, f1, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados S seguem um modelo binomial negativo composto com forma r = %s e parâmetro de escala que resulta em probabilidade de sucesso p = %s. Cada severidade de sinistro é 1 com probabilidade f1 = %s e 2 com probabilidade 1 - f1. Aplique a recursão de Panjer para calcular P(S = 2). Arredonde para 6 casas decimais.", rS, p, f1)
		explanation := fmt.Sprintf("Para frequência binomial negativa, os parâmetros de Panjer são a = 1 - p e b = (r - 1)(1 - p). Partindo de P(S = 0) = $p^r$, a recursão dá P(S = 1) = (a + b) f1 P(S = 0) e P(S = 2) = (a + b/2) f1 P(S = 1) + (a + b)(1 - f1) P(S = 0). Com r = %s, p = %s e f1 = %s, o resultado é %s.", rS, p, f1, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados S seguem um modelo binomial composto com número de sinistros Binomial(n, p) onde n = %s e p = %s. Cada severidade de sinistro é 1 com probabilidade f1 = %s e 2 com probabilidade 1 - f1. Aplique a recursão de Panjer para calcular P(S = 2). Arredonde para 6 casas decimais.", nS, p, f1)
		explanation := fmt.Sprintf("Para frequência binomial, os parâmetros de Panjer são a = -p/(1 - p) e b = (n + 1)p/(1 - p). Com P(S = 0) = $(1 - p)^n$, a recursão dá P(S = 1) = (a + b) f1 P(S = 0) e P(S = 2) = (a + b/2) f1 P(S = 1) + (a + b)(1 - f1) P(S = 0). Com n = %s, p = %s e f1 = %s, o resultado é %s.", nS, p, f1, ansStr)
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
		question := fmt.Sprintf("Um risco tem número esperado de sinistros n = %s por ano e severidade exponencial de média theta = %s. Cada sinistro tem uma franquia ordinária d = %s, então a seguradora paga o excesso acima de d. Calcule o pagamento anual esperado da seguradora. Arredonde para 2 casas decimais.", nS, thetaS, dS)
		explanation := fmt.Sprintf("Para severidade exponencial, o pagamento esperado por sinistro acima de uma franquia ordinária é theta exp(-d/theta), então o pagamento anual esperado é n theta exp(-d/theta). Com n = %s, theta = %s e d = %s, isso é %s.", nS, thetaS, dS, ansStr)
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
		question := fmt.Sprintf("Um risco tem número esperado de sinistros n = %s por ano e severidade exponencial de média theta = %s. Cada sinistro tem uma franquia com participação d = %s: um sinistro abaixo de d paga zero e um sinistro acima de d paga o valor total do sinistro. Calcule o pagamento anual esperado da seguradora. Arredonde para 2 casas decimais.", nS, thetaS, dS)
		explanation := fmt.Sprintf("Para severidade exponencial, o pagamento esperado sob uma franquia com participação é E[X vezes indicador X > d] = (d + theta) exp(-d/theta). Multiplicando por n = %s com theta = %s e d = %s obtém-se %s.", nS, thetaS, dS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. Uma franquia ordinária d = %s é aplicada a cada perda. Calcule a razão de eliminação de perda, definida como a perda eliminada esperada dividida pela perda bruta esperada. Arredonde para 5 casas decimais.", thetaS, dS)
		explanation := fmt.Sprintf("Para severidade exponencial, a perda eliminada esperada é theta (1 - exp(-d/theta)), enquanto a perda bruta esperada é theta, então a razão de eliminação de perda é 1 - exp(-d/theta). Com theta = %s e d = %s, a razão é %s.", thetaS, dS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. Um limite de apólice limita cada perda em u = %s. Calcule o valor esperado limitado E[min(X, u)]. Arredonde para 2 casas decimais.", thetaS, uS)
		explanation := fmt.Sprintf("Para severidade exponencial, o valor esperado limitado no limite u é theta (1 - exp(-u/theta)). Com theta = %s e u = %s, o valor esperado limitado é %s.", thetaS, uS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. Uma apólice tem uma franquia ordinária d = %s e uma perda máxima coberta u = %s, então a seguradora paga o excesso de perda acima de d até o ponto em que a perda atinge u. Calcule o pagamento esperado da seguradora por perda. Arredonde para 2 casas decimais.", thetaS, dS, uS)
		explanation := fmt.Sprintf("O pagamento é o pagamento esperado da camada de franquia ordinária menos a camada acima de u, que para severidade exponencial é igual a theta [exp(-d/theta) - exp(-u/theta)]. Com theta = %s, d = %s e u = %s, o pagamento esperado é %s.", thetaS, dS, uS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. A apólice aplica uma franquia ordinária d = %s e uma cota de cosseguro c = %s da perda restante. Calcule o pagamento esperado da seguradora por perda. Arredonde para 2 casas decimais.", thetaS, dS, c)
		explanation := fmt.Sprintf("A seguradora paga a cota de cosseguro c do excesso acima de d, cuja esperança para severidade exponencial é theta exp(-d/theta). Com theta = %s, d = %s e c = %s, o pagamento esperado é %s.", thetaS, dS, c, ansStr)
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
		question := fmt.Sprintf("Uma carteira primária tem perda agregada bruta esperada E = %s. Um tratado de quota-parte cede q = %s por cento de cada perda a um ressegurador. Calcule a perda esperada do ressegurador. Arredonde para 2 casas decimais.", ES, qS)
		explanation := fmt.Sprintf("O ressegurador recebe a parte q/100 de cada sinistro, então sua perda esperada é (q/100) vezes E. Com E = %s e q = %s por cento, a perda esperada do ressegurador é %s.", ES, qS, ansStr)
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
		question := fmt.Sprintf("Uma seguradora primária espera n = %s sinistros com severidade exponencial média theta = %s. Um tratado de excesso de perda por perda fixa a retenção em a = %s com limite de cobertura L = %s. Calcule a recuperação agregada esperada de resseguro. Arredonde para 2 casas decimais.", nS, thetaS, aS, LS)
		explanation := fmt.Sprintf("Para uma perda exponencial, a recuperação esperada na camada de a até a + L é theta [exp(-a/theta) - exp(-(a + L)/theta)]. Multiplicando por n = %s com theta = %s, a = %s e L = %s, obtém-se %s.", nS, thetaS, aS, LS, ansStr)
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
		question := fmt.Sprintf("Um único sinistro exponencial tem severidade média theta = %s. Um tratado fixa uma camada de excesso de perda em a = %s com limite de cobertura L = %s, e o ressegurador também cede uma fração de quota-parte q = %s do pagamento dessa camada. Calcule o pagamento esperado pelo ressegurador de quota-parte por perda. Arredonde para 2 casas decimais.", thetaS, aS, LS, q)
		explanation := fmt.Sprintf("A recuperação esperada de excesso de perda por perda é theta [exp(-a/theta) - exp(-(a + L)/theta)], e a quota-parte toma a fração q dela. Com theta = %s, a = %s, L = %s e q = %s, o pagamento esperado é %s.", thetaS, aS, LS, q, ansStr)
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
		question := fmt.Sprintf("A perda anual agregada S é modelada como exponencial com média mu = %s. Um tratado de stop-loss agregado fixa a retenção em A = %s e paga max(S - A, 0). Calcule a recuperação esperada de resseguro. Arredonde para 2 casas decimais.", muS, AS)
		explanation := fmt.Sprintf("Para um agregado exponencial com média mu, a transformada de stop-loss é mu exp(-A/mu). Com mu = %s e retenção A = %s, a recuperação esperada é %s.", muS, AS, ansStr)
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
		question := fmt.Sprintf("Uma variável de perda agregada tem perda bruta esperada $E_total$ = %s. Em uma retenção de stop-loss A, o prêmio de stop-loss E[max(S - A, 0)] é igual a SL = %s. Use a identidade de stop-loss para calcular o valor esperado limitado E[min(S, A)]. Arredonde para 2 casas decimais.", E_totalS, SLS)
		explanation := fmt.Sprintf("A identidade de stop-loss afirma que E[(S - A)+] = E[S] - E[min(S, A)], então o valor esperado limitado é igual a E[S] menos o prêmio de stop-loss. Subtraindo SL = %s de $E_total$ = %s, obtém-se %s.", SLS, E_totalS, ansStr)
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
		question := fmt.Sprintf("A perda anual agregada é igual a 0 com probabilidade p0 = %s e é igual a L = %s com probabilidade 1 - p0. Um tratado de stop-loss agregado fixa a retenção em A = %s com A abaixo de L. Calcule a recuperação esperada de stop-loss max(S - A, 0). Arredonde para 2 casas decimais.", p0, LS, AS)
		explanation := fmt.Sprintf("A recuperação é zero quando S = 0 e é igual a L - A quando S = L, então sua esperança é (1 - p0)(L - A). Com p0 = %s, L = %s e A = %s, a recuperação esperada é %s.", p0, LS, AS, ansStr)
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
		question := fmt.Sprintf("Uma distribuição de severidade de sinistro tem coeficiente de variação cv = %s. Usando credibilidade de flutuação limitada com nível de confiança conf = %s por cento e tolerância k = %s por cento da média, calcule o padrão de exposição de credibilidade total $n_F$. Use z = 1.645 para 90 por cento e z = 1.96 para 95 por cento. Arredonde para 2 casas decimais.", cv, confS, kS)
		explanation := fmt.Sprintf("O padrão de credibilidade total é $n_F = (z/k)^2$ vezes $cv^2$, onde k é inserido como fração. Com cv = %s, k = %s por cento e conf = %s por cento, a exposição necessária é %s.", cv, kS, confS, ansStr)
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
		question := fmt.Sprintf("Um risco tem n = %s unidades de exposição e coeficiente de variação cv = %s. A credibilidade total é definida no nível de confiança conf = %s por cento com tolerância k = %s por cento. Usando z = 1.645 para 90 por cento e z = 1.96 para 95 por cento, calcule o fator de credibilidade parcial Z = sqrt(n/$n_F$). Arredonde para 5 casas decimais.", nS, cv, confS, kS)
		explanation := fmt.Sprintf("Primeiro calcule $n_F$ = $(z/k)^2$ $cv^2$, depois tome Z = sqrt(n/$n_F$). Com n = %s, cv = %s, tolerância k = %s por cento e conf = %s por cento, o fator de credibilidade parcial é %s.", nS, cv, kS, confS, ansStr)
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
		question := fmt.Sprintf("Um procedimento de credibilidade atribui peso Z = %s ao custo médio de sinistro observado do risco obs = %s. A média prévia coletiva é prior = %s. Calcule a estimativa ponderada por credibilidade. Arredonde para 2 casas decimais.", Z, obsS, priorS)
		explanation := fmt.Sprintf("A estimativa de credibilidade pondera a média observada por Z e a média prévia por 1 - Z, resultando em Z obs + (1 - Z) prior. Com Z = %s, obs = %s e prior = %s, a estimativa é %s.", Z, obsS, priorS, ansStr)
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
		question := fmt.Sprintf("Uma priori de frequência de sinistros é Gamma(alpha, beta) com forma alpha = %s e taxa beta = %s. Ao longo de exposição E = %s anos, X = %s sinistros são observados com verossimilhança de Poisson. Calcule a média posterior da frequência de sinistros. Arredonde para 5 casas decimais.", alphaS, betaS, ES, XS)
		explanation := fmt.Sprintf("A posteriori conjugada Poisson-gama é Gamma(alpha + X, beta + E), cuja média é (alpha + X)/(beta + E). Com alpha = %s, beta = %s, X = %s e E = %s, a média posterior é %s.", alphaS, betaS, XS, ES, ansStr)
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
		question := fmt.Sprintf("Uma priori de frequência de sinistros é Gamma(alpha, beta) com forma alpha = %s e taxa beta = %s. Ao longo de exposição E = %s anos, X = %s sinistros são observados com verossimilhança de Poisson. Calcule o desvio padrão da frequência posterior de sinistros. Arredonde para 5 casas decimais.", alphaS, betaS, ES, XS)
		explanation := fmt.Sprintf("A posteriori é Gamma(alpha + X, beta + E), cuja variância é (alpha + X)/$(beta + E)^2$. Com alpha = %s, beta = %s, X = %s e E = %s, o desvio padrão posterior é sqrt(alpha + X)/(beta + E) = %s.", alphaS, betaS, XS, ES, ansStr)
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
		question := fmt.Sprintf("Uma priori de probabilidade de sinistro é Beta(a, b) com a = %s e b = %s. Uma carteira de n = %s riscos independentes produz X = %s sinistros. Calcule a média posterior da probabilidade de sinistro. Arredonde para 5 casas decimais.", aS, bS, nS, XS)
		explanation := fmt.Sprintf("A posteriori conjugada binomial-beta é Beta(a + X, b + n - X), cuja média é (a + X)/(a + b + n). Com a = %s, b = %s, n = %s e X = %s, a média posterior é %s.", aS, bS, nS, XS, ansStr)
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
		question := fmt.Sprintf("Um risco tem n = %s anos de experiência e o parâmetro estrutural k é igual a EPV dividido por VHM, ou seja, k = %s. Calcule o fator de credibilidade de Buhlmann Z = n/(n + k). Arredonde para 5 casas decimais.", nS, k)
		explanation := fmt.Sprintf("O fator de credibilidade de Buhlmann é n/(n + k). Com n = %s e k = %s, o fator é %s.", nS, k, ansStr)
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
		question := fmt.Sprintf("Um risco tem n = %s anos de experiência e parâmetro de Buhlmann k = %s. Sua média amostral é obs = %s e a média coletiva é coll = %s. Calcule o prêmio de credibilidade. Arredonde para 2 casas decimais.", nS, k, obsS, collS)
		explanation := fmt.Sprintf("O fator de credibilidade é Z = n/(n + k), e o prêmio é Z obs + (1 - Z) coll. Com n = %s, k = %s, obs = %s e coll = %s, o prêmio de credibilidade é %s.", nS, k, obsS, collS, ansStr)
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
		question := fmt.Sprintf("Em um modelo de credibilidade de Bühlmann, a variância esperada do processo é EPV = %s e a variância das médias hipotéticas é VHM = %s. Calcule o parâmetro estrutural k usado no fator de credibilidade. Arredonde para 4 casas decimais.", EPVS, VHMS)
		explanation := fmt.Sprintf("O parâmetro estrutural de Bühlmann é a razão entre a variância esperada do processo e a variância das médias hipotéticas, k = EPV/VHM. Com EPV = %s e VHM = %s, o parâmetro é %s.", EPVS, VHMS, ansStr)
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
		question := fmt.Sprintf("Um risco tem exposição m = %s e parâmetro de Bühlmann-Straub k = %s. Calcule o fator de credibilidade ponderado pela exposição Z = m/(m + k). Arredonde para 5 casas decimais.", mS, k)
		explanation := fmt.Sprintf("Bühlmann-Straub usa o fator ponderado pela exposição m/(m + k). Com m = %s e k = %s, o fator é %s.", mS, k, ansStr)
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
		question := fmt.Sprintf("Um risco tem exposição m = %s e parâmetro de Bühlmann-Straub k = %s. Sua média ponderada pela exposição é obs = %s e a média coletiva é coll = %s. Calcule a estimativa de credibilidade de Bühlmann-Straub. Arredonde para 2 casas decimais.", mS, k, obsS, collS)
		explanation := fmt.Sprintf("O peso de credibilidade é Z = m/(m + k), e a estimativa é Z obs + (1 - Z) coll. Com m = %s, k = %s, obs = %s e coll = %s, a estimativa é %s.", mS, k, obsS, collS, ansStr)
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
		question := fmt.Sprintf("Dois grupos de exposição de um risco têm exposições m1 = %s e m2 = %s. O parâmetro de Bühlmann-Straub é k = %s. Calcule o fator de credibilidade para a exposição combinada. Arredonde para 5 casas decimais.", m1S, m2S, k)
		explanation := fmt.Sprintf("A exposição combinada m1 + m2 entra no fator de Bühlmann-Straub como (m1 + m2)/(m1 + m2 + k). Com m1 = %s, m2 = %s e k = %s, o fator é %s.", m1S, m2S, k, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit clássico tem taxa de chegada de sinistros de Poisson lambda = %s e média de severidade exponencial mu = %s. A seguradora usa um carregamento de segurança relativo theta = %s por cento. Calcule a taxa de prêmio c por ano. Arredonde para 2 casas decimais.", lam, muS, thetaS)
		explanation := fmt.Sprintf("A taxa de prêmio é c = (1 + theta) lambda mu, com theta expresso como fração decimal. Com lambda = %s, mu = %s e carregamento de segurança %s por cento, a taxa de prêmio é %s.", lam, muS, thetaS, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit clássico começa com capital inicial u = %s. A taxa de chegada de sinistros é lambda = %s, a média de severidade exponencial é mu = %s e o carregamento de segurança relativo é theta = %s por cento. Calcule o superávit esperado no tempo t = %s anos. Arredonde para 2 casas decimais.", uS, lam, muS, thetaS, tS)
		explanation := fmt.Sprintf("A taxa de prêmio é (1 + theta) lambda mu, então a deriva esperada do superávit é theta lambda mu. Assim, E[U(t)] = u + theta lambda mu t. Com u = %s, lambda = %s, mu = %s, carregamento %s por cento e t = %s, o superávit esperado é %s.", uS, lam, muS, thetaS, tS, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit clássico começa com capital inicial u = %s. A taxa de chegada de sinistros é lambda = %s, a média de severidade exponencial é mu = %s e o carregamento de segurança relativo é theta = %s por cento. Dado que o primeiro sinistro ainda não ocorreu, calcule o superávit esperado imediatamente antes de o primeiro sinistro chegar. Arredonde para 2 casas decimais.", uS, lam, muS, thetaS)
		explanation := fmt.Sprintf("O tempo até a primeira chegada tem média 1/lambda, então o prêmio acumulado é c/lambda = (1 + theta) mu. O superávit esperado imediatamente antes do primeiro sinistro é u + (1 + theta) mu. Com u = %s, mu = %s e carregamento %s por cento, isso é %s.", uS, muS, thetaS, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit de Poisson composto tem média de severidade exponencial mu = %s e carregamento de segurança relativo theta = %s por cento. Calcule o coeficiente de ajustamento de Lundberg R. Arredonde para 8 casas decimais.", muS, thetaS)
		explanation := fmt.Sprintf("Para sinistros exponenciais, o coeficiente de ajustamento resolve R = theta/((1 + theta) mu), com theta como fração. Com mu = %s e carregamento %s por cento, o coeficiente é %s por unidade de capital.", muS, thetaS, ansStr)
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
		question := fmt.Sprintf("Uma distribuição de severidade de sinistros é exponencial com média mu = %s. Calcule sua função geradora de momentos $M_X(R)$ em R = %s, onde R está abaixo da singularidade 1/mu. Arredonde para 4 casas decimais.", muS, R)
		explanation := fmt.Sprintf("Para severidade exponencial, a função geradora de momentos é $M_X(R)$ = 1/(1 - mu R) sempre que mu R for menor que 1. Com mu = %s e R = %s, o valor é %s.", muS, R, ansStr)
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
		question := fmt.Sprintf("Um modelo de Poisson composto tem média de severidade exponencial mu = %s. A seguradora deseja um coeficiente de ajustamento de Lundberg R = %s. Calcule o carregamento de segurança relativo theta necessário como decimal. Arredonde para 5 casas decimais.", muS, R)
		explanation := fmt.Sprintf("O coeficiente de ajustamento satisfaz R = theta/((1 + theta) mu). Resolvendo para theta, obtém-se theta = mu R/(1 - mu R). Com mu = %s e R = %s, o carregamento de segurança necessário é %s.", muS, R, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit de Poisson composto tem média de severidade exponencial mu = %s, carregamento de segurança relativo theta = %s por cento e capital inicial u = %s. Calcule o limite superior da desigualdade de Lundberg exp(-R u) para a probabilidade de ruína última. Arredonde para 5 casas decimais.", muS, thetaS, uS)
		explanation := fmt.Sprintf("Para sinistros exponenciais, o coeficiente de ajustamento é R = theta/((1 + theta) mu), com theta como fração. O limite de Lundberg é exp(-R u). Com mu = %s, carregamento %s por cento e u = %s, o limite é %s.", muS, thetaS, uS, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit de Poisson composto tem média de severidade exponencial mu = %s, carregamento de segurança relativo theta = %s por cento e capital inicial u = %s. Calcule a probabilidade exata de ruína última. Arredonde para 5 casas decimais.", muS, thetaS, uS)
		explanation := fmt.Sprintf("Para sinistros exponenciais, a probabilidade exata de ruína é (1/(1 + theta)) exp(-R u), onde R = theta/((1 + theta) mu) e theta é uma fração. Com mu = %s, carregamento %s por cento e u = %s, a probabilidade de ruína é %s.", muS, thetaS, uS, ansStr)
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
		question := fmt.Sprintf("Um processo de superávit de Poisson composto tem média de severidade exponencial mu = %s e carregamento de segurança relativo theta = %s por cento. Calcule o capital inicial u necessário para que a probabilidade exata de ruína última seja no máximo target = %s. Arredonde para 2 casas decimais.", muS, thetaS, target)
		explanation := fmt.Sprintf("Igualando (1/(1 + theta)) exp(-R u) a target e usando R = theta/((1 + theta) mu), obtém-se u = ((1 + theta) mu/theta) ln(1/((1 + theta) target)). Com mu = %s, carregamento %s por cento e target %s, o capital necessário é %s.", muS, thetaS, target, ansStr)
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
		question := fmt.Sprintf("Uma distribuição de perdas é normal com média mu = %s e desvio padrão sigma = %s. Calcule o Valor em Risco (VaR) com conf = %s por cento de confiança. Use z = 1,282 para 90 por cento, z = 1,645 para 95 por cento e z = 2,326 para 99 por cento. Arredonde para 2 casas decimais.", muS, sigmaS, confS)
		explanation := fmt.Sprintf("O Valor em Risco normal é mu + z sigma. Com mu = %s, sigma = %s e conf = %s por cento, usando o valor de z indicado, obtém-se %s.", muS, sigmaS, confS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. Calcule seu Valor em Risco (VaR) no nível de confiança alpha = %s. Arredonde para 2 casas decimais.", thetaS, alpha)
		explanation := fmt.Sprintf("Para severidade exponencial, o Valor em Risco satisfaz exp(-VaR/theta) = 1 - alpha, então VaR = -theta ln(1 - alpha). Com theta = %s e alpha = %s, o Valor em Risco é %s.", thetaS, alpha, ansStr)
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
		question := fmt.Sprintf("Os sinistros agregados seguem um modelo de Poisson composto com taxa lambda = %s e média de severidade exponencial theta = %s. Use a aproximação normal para a distribuição agregada e conf = %s por cento de confiança para calcular o Valor em Risco. Use z = 1,282 para 90 por cento, z = 1,645 para 95 por cento e z = 2,326 para 99 por cento. Arredonde para 2 casas decimais.", lam, thetaS, confS)
		explanation := fmt.Sprintf("A média de Poisson composto é lambda theta e a variância é 2 lambda $theta^2$. A aproximação normal dá VaR = lambda theta + z theta sqrt(2 lambda). Com lambda = %s, theta = %s e conf = %s por cento, a aproximação é %s.", lam, thetaS, confS, ansStr)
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
		question := fmt.Sprintf("Uma distribuição de perdas é normal com média mu = %s e desvio padrão sigma = %s. Calcule o Valor em Risco Condicional (TVaR) com conf = %s por cento de confiança usando a fórmula normal com z = 1,282 para 90 por cento, z = 1,645 para 95 por cento e z = 2,326 para 99 por cento. Arredonde para 2 casas decimais.", muS, sigmaS, confS)
		explanation := fmt.Sprintf("Para uma perda normal, o TVaR é mu + sigma vezes phi(z)/(1 - alpha), onde phi é a densidade normal padrão e alpha = conf/100. Com mu = %s, sigma = %s e conf = %s por cento, o TVaR é %s.", muS, sigmaS, confS, ansStr)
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
		question := fmt.Sprintf("Uma severidade de perda é exponencial com média theta = %s. Calcule seu Valor em Risco Condicional (TVaR) no nível de confiança alpha = %s. Arredonde para 2 casas decimais.", thetaS, alpha)
		explanation := fmt.Sprintf("Pela propriedade sem memória, o excesso condicional sobre o VaR tem média theta, então TVaR = VaR + theta = theta (1 - ln(1 - alpha)). Com theta = %s e alpha = %s, o TVaR é %s.", thetaS, alpha, ansStr)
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
		question := fmt.Sprintf("A perda anual agregada é igual a 0 com probabilidade p0 = %s e é igual a L = %s com probabilidade 1 - p0. Calcule a perda esperada no nível de confiança alpha = %s, em que alpha é menor que p0. Arredonde para 2 casas decimais.", p0, LS, alpha)
		explanation := fmt.Sprintf("Como alpha é menor que p0, o Valor em Risco é zero e o evento da cauda é a perda L com probabilidade 1 - p0. Portanto, a perda esperada é (1 - p0) L/(1 - alpha). Com p0 = %s, L = %s e alpha = %s, a perda esperada é %s.", p0, LS, alpha, ansStr)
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
		question := fmt.Sprintf("Uma medida de risco coerente atribui capital rho = %s a uma variável de perda X. A perda da carteira é escalonada por a = %s e deslocada por um valor determinístico c = %s, de modo que Y = a X + c. Use a invariância por translação e a homogeneidade positiva para calcular a medida de risco de Y. Arredonde para 2 casas decimais.", rhoS, a, cS)
		explanation := fmt.Sprintf("A coerência fornece rho(a X + c) = a rho(X) + c para a >= 0. Com rho = %s, escala a = %s e deslocamento c = %s, o capital exigido é %s.", rhoS, a, cS, ansStr)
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
		question := fmt.Sprintf("Dois riscos têm capitais de risco individuais rho1 = %s e rho2 = %s. A carteira combinada tem capital rho12 = %s. Calcule o benefício de diversificação rho1 + rho2 - rho12. Arredonde para 2 casas decimais.", rho1S, rho2S, rho12S)
		explanation := fmt.Sprintf("A subaditividade permite que o capital combinado seja no máximo a soma dos capitais individuais, e a diferença é o benefício de diversificação rho1 + rho2 - rho12. Com rho1 = %s, rho2 = %s e rho12 = %s, o benefício é %s.", rho1S, rho2S, rho12S, ansStr)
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
		question := fmt.Sprintf("Duas medidas de risco coerentes atribuem capitais r1 = %s e r2 = %s à mesma variável de perda. Uma medida de risco ponderada usa peso w = %s na primeira medida e 1 - w na segunda. Calcule o capital de risco da combinação convexa. Arredonde para 2 casas decimais.", r1S, r2S, w)
		explanation := fmt.Sprintf("Uma combinação convexa de medidas de risco coerentes permanece coerente e tem valor w r1 + (1 - w) r2. Com r1 = %s, r2 = %s e w = %s, o capital é %s.", r1S, r2S, w, ansStr)
		params := map[string]string{
			"r1": r1S,
			"r2": r2S,
			"w":  w,
		}
		return mk("coherent_convex_combo", conceptID, label, kp, question, ansStr, explanation, params)
	}
	return mk(kind, conceptID, label, kp, "Família atuarial desconhecida.", "0", "Nenhuma família foi selecionada.", nil)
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
