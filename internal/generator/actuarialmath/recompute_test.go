package actuarialmath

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
	"act.surv.future_lifetime",
	"act.surv.force_mortality",
	"act.surv.curtate_lifetime",
	"act.surv.life_tables",
	"act.surv.fractional_udd",
	"act.surv.constant_force",
	"act.surv.gompertz_makeham",
	"act.surv.select_ultimate",
	"act.surv.central_death_rate",
	"act.surv.de_moivre_weibull",
	"act.lc.whole_life_ins",
	"act.lc.term_endowment",
	"act.lc.ins_variance",
	"act.lc.life_annuities_due",
	"act.lc.annuity_insurance_rel",
	"act.lc.mthly_payments",
	"act.lc.varying_benefits",
	"act.lc.joint_life",
	"act.lc.reversionary_contingent",
	"act.lc.multiple_decrement",
	"act.pr.equivalence_principle",
	"act.pr.loss_at_issue",
	"act.pr.gross_premiums",
	"act.pr.prospective_reserves",
	"act.pr.retrospective_reserves",
	"act.pr.recursion_reserves",
	"act.pr.thiele_de",
	"act.pr.hattendorff",
	"act.pr.markov_multistate",
	"act.pr.profit_testing",
	"act.loss.frequency_severity",
	"act.loss.individual_risk",
	"act.loss.collective_risk",
	"act.loss.compound_poisson",
	"act.loss.compound_negbin",
	"act.loss.panjer_recursion",
	"act.loss.deductibles",
	"act.loss.policy_limits",
	"act.loss.reinsurance_xl",
	"act.loss.stop_loss",
	"act.cr.limited_fluctuation",
	"act.cr.bayesian_credibility",
	"act.cr.buhlmann",
	"act.cr.buhlmann_straub",
	"act.cr.cramer_lundberg",
	"act.cr.adjustment_coeff",
	"act.cr.lundberg_ruin",
	"act.cr.var",
	"act.cr.tvar_es",
	"act.cr.coherent_risk",
}

func refRoundFixed(x float64, places int) string {
	p := math.Pow10(places)
	r := math.Round(x*p) / p
	if r == 0 {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', places, 64)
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

func refNormalQuantile(conf int) float64 {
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

func refLfZ(conf int) float64 {
	switch conf {
	case 90:
		return 1.645
	case 95:
		return 1.96
	}
	return 1.96
}

func refNormalDensity(z float64) float64 {
	return math.Exp(-z*z/2.0) / math.Sqrt(2.0*math.Pi)
}

// recomputeIndependent recomputes every family from Facts alone without calling generator helpers.
func recomputeIndependent(tt *testing.T, facts map[string]string) string {
	tt.Helper()
	switch facts["kind"] {
	case "surv_future_tp":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(float64(omega-x-t)/float64(omega-x), 4)
		}
	case "surv_future_fail":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			u := refInt(tt, facts, "u")
			_ = u
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			return refRoundFixed(math.Pow(float64(omega-x-t)/float64(omega-x), float64(alpha))-math.Pow(float64(omega-x-t-u)/float64(omega-x), float64(alpha)), 5)
		}
	case "surv_future_ex":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			return refRoundFixed(float64(omega-x)/float64(alpha+1), 2)
		}
	case "force_mu":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			return refRoundFixed(float64(alpha)/float64(omega-x), 4)
		}
	case "force_survival_interval":
		{
			aF := refFloat(tt, facts, "a")
			_ = aF
			bF := refFloat(tt, facts, "b")
			_ = bF
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(math.Exp(-(aF*float64(t) + bF*(float64(x)*float64(t)+float64(t*t)/2.0))), 4)
		}
	case "force_from_tp":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(-math.Log(pF)/float64(t), 5)
		}
	case "curtate_pmf":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			x := refInt(tt, facts, "x")
			_ = x
			k := refInt(tt, facts, "k")
			_ = k
			return refRoundFixed(math.Pow(pF, float64(k))*(1.0-pF), 6)
		}
	case "curtate_temp_ex":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(pF*(1.0-math.Pow(pF, float64(n)))/(1.0-pF), 4)
		}
	case "curtate_var":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(pF/((1.0-pF)*(1.0-pF)), 4)
		}
	case "life_table_qx":
		{
			lx := refInt(tt, facts, "lx")
			_ = lx
			dx := refInt(tt, facts, "dx")
			_ = dx
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(dx)/float64(lx), 4)
		}
	case "life_table_deferred":
		{
			lx := refInt(tt, facts, "lx")
			_ = lx
			lxt := refInt(tt, facts, "lxt")
			_ = lxt
			lxtu := refInt(tt, facts, "lxtu")
			_ = lxtu
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			u := refInt(tt, facts, "u")
			_ = u
			return refRoundFixed(float64(lxt-lxtu)/float64(lx), 5)
		}
	case "life_table_mx":
		{
			lx := refInt(tt, facts, "lx")
			_ = lx
			dx := refInt(tt, facts, "dx")
			_ = dx
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(dx)/(float64(lx)-float64(dx)/2.0), 5)
		}
	case "udd_sp":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			sF := refFloat(tt, facts, "s")
			_ = sF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0-sF*qF, 4)
		}
	case "udd_death_interval":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			sF := refFloat(tt, facts, "s")
			_ = sF
			tF := refFloat(tt, facts, "t")
			_ = tF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((tF-sF)*qF, 5)
		}
	case "udd_mu":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			sF := refFloat(tt, facts, "s")
			_ = sF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(qF/(1.0-sF*qF), 5)
		}
	case "cf_mu_from_q":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(-math.Log(1.0-qF), 5)
		}
	case "cf_tp":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(math.Pow(1.0-qF, float64(t)), 5)
		}
	case "balducci_sp":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			sF := refFloat(tt, facts, "s")
			_ = sF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-qF)/(1.0-(1.0-sF)*qF), 5)
		}
	case "gm_gompertz":
		{
			BF := refFloat(tt, facts, "B")
			_ = BF
			cF := refFloat(tt, facts, "c")
			_ = cF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(BF*math.Pow(cF, float64(x)), 5)
		}
	case "gm_makeham":
		{
			AF := refFloat(tt, facts, "A")
			_ = AF
			BF := refFloat(tt, facts, "B")
			_ = BF
			cF := refFloat(tt, facts, "c")
			_ = cF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(AF+BF*math.Pow(cF, float64(x)), 5)
		}
	case "gm_survive":
		{
			BF := refFloat(tt, facts, "B")
			_ = BF
			cF := refFloat(tt, facts, "c")
			_ = cF
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(math.Exp(-BF*math.Pow(cF, float64(x))*(math.Pow(cF, float64(t))-1.0)/math.Log(cF)), 5)
		}
	case "select_q_duration":
		{
			q0F := refFloat(tt, facts, "q0")
			_ = q0F
			rF := refFloat(tt, facts, "r")
			_ = rF
			s := refInt(tt, facts, "s")
			_ = s
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(q0F*math.Pow(rF, float64(s)), 5)
		}
	case "select_two_year_survival":
		{
			q0F := refFloat(tt, facts, "q0")
			_ = q0F
			q1F := refFloat(tt, facts, "q1")
			_ = q1F
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-q0F)*(1.0-q1F), 5)
		}
	case "select_ultimate_survival":
		{
			q0F := refFloat(tt, facts, "q0")
			_ = q0F
			q1F := refFloat(tt, facts, "q1")
			_ = q1F
			q2F := refFloat(tt, facts, "q2")
			_ = q2F
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-q0F)*(1.0-q1F)*(1.0-q2F), 5)
		}
	case "cdr_from_exposure":
		{
			d := refInt(tt, facts, "d")
			_ = d
			E := refInt(tt, facts, "E")
			_ = E
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(d)/float64(E), 5)
		}
	case "cdr_udd_from_q":
		{
			qF := refFloat(tt, facts, "q")
			_ = qF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(qF/(1.0-qF/2.0), 5)
		}
	case "cdr_se":
		{
			d := refInt(tt, facts, "d")
			_ = d
			E := refInt(tt, facts, "E")
			_ = E
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(math.Sqrt(float64(d))/float64(E), 5)
		}
	case "dm_tp":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(float64(omega-x-t)/float64(omega-x), 5)
		}
	case "dm_mu_frac":
		{
			omega := refInt(tt, facts, "omega")
			_ = omega
			x := refInt(tt, facts, "x")
			_ = x
			sF := refFloat(tt, facts, "s")
			_ = sF
			return refRoundFixed(1.0/(float64(omega)-float64(x)-sF), 5)
		}
	case "weibull_surv":
		{
			lam := refInt(tt, facts, "lam")
			_ = lam
			kF := refFloat(tt, facts, "k")
			_ = kF
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(math.Exp(-math.Pow(float64(t)/float64(lam), kF)), 5)
		}
	case "wl_ax_geom":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-pF)*(1.0/(1.0+iF))/(1.0-pF*(1.0/(1.0+iF))), 5)
		}
	case "wl_ax_identity":
		{
			aF := refFloat(tt, facts, "a")
			_ = aF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0-(iF/(1.0+iF))*aF, 5)
		}
	case "wl_benefit_pv":
		{
			B := refInt(tt, facts, "B")
			_ = B
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*(1.0-pF)*(1.0/(1.0+iF))/(1.0-pF*(1.0/(1.0+iF))), 2)
		}
	case "te_term":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-pF)*(1.0/(1.0+iF))*(1.0-math.Pow(pF*(1.0/(1.0+iF)), float64(n)))/(1.0-pF*(1.0/(1.0+iF))), 5)
		}
	case "te_pure":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(math.Pow(pF*(1.0/(1.0+iF)), float64(n)), 5)
		}
	case "te_endow":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-pF)*(1.0/(1.0+iF))*(1.0-math.Pow(pF*(1.0/(1.0+iF)), float64(n)))/(1.0-pF*(1.0/(1.0+iF)))+math.Pow(pF*(1.0/(1.0+iF)), float64(n)), 5)
		}
	case "var_wl_second_moment":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-pF)*math.Pow(1.0/(1.0+iF), 2.0)/(1.0-pF*math.Pow(1.0/(1.0+iF), 2.0)), 5)
		}
	case "var_wl_variance":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				q := 1.0 - pF
				A1 := q * v / (1.0 - pF*v)
				A2 := q * v * v / (1.0 - pF*v*v)
				return A2 - A1*A1
			}(), 5)
		}
	case "var_term_benefit":
		{
			B := refInt(tt, facts, "B")
			_ = B
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				q := 1.0 - pF
				r := pF * v
				E1 := q * v * (1.0 - math.Pow(r, float64(n))) / (1.0 - r)
				r2 := pF * v * v
				E2 := q * v * v * (1.0 - math.Pow(r2, float64(n))) / (1.0 - r2)
				return float64(B) * float64(B) * (E2 - E1*E1)
			}(), 2)
		}
	case "ann_due_whole":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0/(1.0-pF*(1.0/(1.0+iF))), 5)
		}
	case "ann_imm_whole":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(pF*(1.0/(1.0+iF))/(1.0-pF*(1.0/(1.0+iF))), 5)
		}
	case "ann_due_temp":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-math.Pow(pF*(1.0/(1.0+iF)), float64(n)))/(1.0-pF*(1.0/(1.0+iF))), 5)
		}
	case "rel_discrete_A_from_a":
		{
			aF := refFloat(tt, facts, "a")
			_ = aF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0-(iF/(1.0+iF))*aF, 5)
		}
	case "rel_continuous_A_from_a":
		{
			aF := refFloat(tt, facts, "a")
			_ = aF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0-math.Log(1.0+iF)*aF, 5)
		}
	case "rel_a_from_A":
		{
			AF := refFloat(tt, facts, "A")
			_ = AF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-AF)/(iF/(1.0+iF)), 4)
		}
	case "mth_d_factor":
		{
			iF := refFloat(tt, facts, "i")
			_ = iF
			m := refInt(tt, facts, "m")
			_ = m
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(m)*(1.0-math.Pow(1.0+iF, -1.0/float64(m))), 5)
		}
	case "mth_annuity_udd":
		{
			AF := refFloat(tt, facts, "A")
			_ = AF
			iF := refFloat(tt, facts, "i")
			_ = iF
			m := refInt(tt, facts, "m")
			_ = m
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				iM := float64(m) * (math.Pow(1.0+iF, 1.0/float64(m)) - 1.0)
				dM := float64(m) * (1.0 - math.Pow(1.0+iF, -1.0/float64(m)))
				AM := (iF / iM) * AF
				return (1.0 - AM) / dM
			}(), 4)
		}
	case "mth_woolhouse":
		{
			aF := refFloat(tt, facts, "a")
			_ = aF
			muF := refFloat(tt, facts, "mu")
			_ = muF
			iF := refFloat(tt, facts, "i")
			_ = iF
			m := refInt(tt, facts, "m")
			_ = m
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(aF-float64(m-1)/(2.0*float64(m))-(float64(m*m)-1.0)/(12.0*float64(m*m))*(muF+math.Log(1.0+iF)), 4)
		}
	case "inc_insurance":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((1.0-pF)*(1.0/(1.0+iF))/math.Pow(1.0-pF*(1.0/(1.0+iF)), 2.0), 5)
		}
	case "inc_annuity_due":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0/math.Pow(1.0-pF*(1.0/(1.0+iF)), 2.0), 5)
		}
	case "dec_term_insurance":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				q := 1.0 - pF
				r := pF * v
				nn := float64(n)
				return q * v * (nn - (nn+1.0)*r + math.Pow(r, nn+1.0)) / ((1.0 - r) * (1.0 - r))
			}(), 5)
		}
	case "joint_survival_t":
		{
			p1F := refFloat(tt, facts, "p1")
			_ = p1F
			p2F := refFloat(tt, facts, "p2")
			_ = p2F
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed(math.Pow(p1F*p2F, float64(t)), 5)
		}
	case "joint_annuity_due":
		{
			p1F := refFloat(tt, facts, "p1")
			_ = p1F
			p2F := refFloat(tt, facts, "p2")
			_ = p2F
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed(1.0/(1.0-p1F*p2F*(1.0/(1.0+iF))), 5)
		}
	case "last_survivor_insurance":
		{
			p1F := refFloat(tt, facts, "p1")
			_ = p1F
			p2F := refFloat(tt, facts, "p2")
			_ = p2F
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				A1 := (1.0 - p1F) * v / (1.0 - p1F*v)
				A2 := (1.0 - p2F) * v / (1.0 - p2F*v)
				pj := p1F * p2F
				Af := (1.0 - pj) * v / (1.0 - pj*v)
				return A1 + A2 - Af
			}(), 5)
		}
	case "rev_annuity":
		{
			pxF := refFloat(tt, facts, "px")
			_ = pxF
			pyF := refFloat(tt, facts, "py")
			_ = pyF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed(1.0/(1.0-pyF*(1.0/(1.0+iF)))-1.0/(1.0-pxF*pyF*(1.0/(1.0+iF))), 5)
		}
	case "contingent_ins":
		{
			pxF := refFloat(tt, facts, "px")
			_ = pxF
			pyF := refFloat(tt, facts, "py")
			_ = pyF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed((1.0-pxF)*pyF*(1.0/(1.0+iF))/(1.0-pxF*pyF*(1.0/(1.0+iF))), 5)
		}
	case "contingent_event_prob":
		{
			pxF := refFloat(tt, facts, "px")
			_ = pxF
			pyF := refFloat(tt, facts, "py")
			_ = pyF
			x := refInt(tt, facts, "x")
			_ = x
			y := refInt(tt, facts, "y")
			_ = y
			return refRoundFixed((1.0-pxF)*pyF/(1.0-pxF*pyF), 5)
		}
	case "md_multi_prob":
		{
			qdF := refFloat(tt, facts, "qd")
			_ = qdF
			qwF := refFloat(tt, facts, "qw")
			_ = qwF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				md := -math.Log(1.0 - qdF)
				mw := -math.Log(1.0 - qwF)
				M := md + mw
				ps := math.Exp(-M)
				return (md / M) * (1.0 - ps)
			}(), 5)
		}
	case "md_associated":
		{
			qdF := refFloat(tt, facts, "qd")
			_ = qdF
			qwF := refFloat(tt, facts, "qw")
			_ = qwF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0-math.Pow(1.0-(qdF+qwF), qdF/(qdF+qwF)), 5)
		}
	case "md_term_epv":
		{
			qdF := refFloat(tt, facts, "qd")
			_ = qdF
			qwF := refFloat(tt, facts, "qw")
			_ = qwF
			iF := refFloat(tt, facts, "i")
			_ = iF
			B := refInt(tt, facts, "B")
			_ = B
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				md := -math.Log(1.0 - qdF)
				mw := -math.Log(1.0 - qwF)
				M := md + mw
				ps := math.Exp(-M)
				qdt := (md / M) * (1.0 - ps)
				v := 1.0 / (1.0 + iF)
				return float64(B) * v * qdt
			}(), 2)
		}
	case "eq_whole_premium":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF/aF, 2)
		}
	case "eq_term_premium":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF/aF, 2)
		}
	case "eq_limited_premium":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			h := refInt(tt, facts, "h")
			_ = h
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF/aF, 2)
		}
	case "loss_realized":
		{
			B := refInt(tt, facts, "B")
			_ = B
			P := refInt(tt, facts, "P")
			_ = P
			iF := refFloat(tt, facts, "i")
			_ = iF
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*math.Pow(1.0/(1.0+iF), float64(n))-float64(P)*(1.0-math.Pow(1.0/(1.0+iF), float64(n)))/(iF/(1.0+iF)), 2)
		}
	case "loss_expected":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			P := refInt(tt, facts, "P")
			_ = P
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF-float64(P)*aF, 2)
		}
	case "loss_variance":
		{
			B := refInt(tt, facts, "B")
			_ = B
			P := refInt(tt, facts, "P")
			_ = P
			iF := refFloat(tt, facts, "i")
			_ = iF
			pF := refFloat(tt, facts, "p")
			_ = pF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				q := 1.0 - pF
				A1 := q * v / (1.0 - pF*v)
				A2 := q * v * v / (1.0 - pF*v*v)
				return math.Pow(float64(B)+float64(P)/(iF/(1.0+iF)), 2.0) * (A2 - A1*A1)
			}(), 2)
		}
	case "gross_premium_load":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			E0 := refInt(tt, facts, "E0")
			_ = E0
			e := refInt(tt, facts, "e")
			_ = e
			cF := refFloat(tt, facts, "c")
			_ = cF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((float64(B)*AF+float64(E0)+float64(e)*aF)/((1.0-cF)*aF), 2)
		}
	case "gross_premium_profit":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			cF := refFloat(tt, facts, "c")
			_ = cF
			rF := refFloat(tt, facts, "r")
			_ = rF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF/((1.0-cF-rF)*aF), 2)
		}
	case "gross_premium_term":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			E0 := refInt(tt, facts, "E0")
			_ = E0
			e := refInt(tt, facts, "e")
			_ = e
			n := refInt(tt, facts, "n")
			_ = n
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((float64(B)*AF+float64(E0)+float64(e)*aF)/aF, 2)
		}
	case "res_prospective_given_P":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			P := refInt(tt, facts, "P")
			_ = P
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF-float64(P)*aF, 2)
		}
	case "res_prospective_term":
		{
			B := refInt(tt, facts, "B")
			_ = B
			AF := refFloat(tt, facts, "A")
			_ = AF
			aF := refFloat(tt, facts, "a")
			_ = aF
			P := refInt(tt, facts, "P")
			_ = P
			n := refInt(tt, facts, "n")
			_ = n
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AF-float64(P)*aF, 2)
		}
	case "res_prospective_from_issue":
		{
			B := refInt(tt, facts, "B")
			_ = B
			A0F := refFloat(tt, facts, "A0")
			_ = A0F
			a0F := refFloat(tt, facts, "a0")
			_ = a0F
			AtF := refFloat(tt, facts, "At")
			_ = AtF
			atF := refFloat(tt, facts, "at")
			_ = atF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*AtF-(float64(B)*A0F/a0F)*atF, 2)
		}
	case "res_retro_components":
		{
			P := refInt(tt, facts, "P")
			_ = P
			B := refInt(tt, facts, "B")
			_ = B
			aF := refFloat(tt, facts, "a")
			_ = aF
			AF := refFloat(tt, facts, "A")
			_ = AF
			EF := refFloat(tt, facts, "E")
			_ = EF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((float64(P)*aF-float64(B)*AF)/EF, 2)
		}
	case "res_pure_endowment_factor":
		{
			pF := refFloat(tt, facts, "p")
			_ = pF
			iF := refFloat(tt, facts, "i")
			_ = iF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(math.Pow(pF*(1.0/(1.0+iF)), float64(t)), 6)
		}
	case "res_accum_premium":
		{
			P := refInt(tt, facts, "P")
			_ = P
			aF := refFloat(tt, facts, "a")
			_ = aF
			iF := refFloat(tt, facts, "i")
			_ = iF
			psF := refFloat(tt, facts, "ps")
			_ = psF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(P)*aF*math.Pow(1.0+iF, float64(t))/psF, 2)
		}
	case "rec_forward":
		{
			Vt := refInt(tt, facts, "Vt")
			_ = Vt
			P := refInt(tt, facts, "P")
			_ = P
			iF := refFloat(tt, facts, "i")
			_ = iF
			qF := refFloat(tt, facts, "q")
			_ = qF
			B := refInt(tt, facts, "B")
			_ = B
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(((float64(Vt)+float64(P))*(1.0+iF)-qF*float64(B))/(1.0-qF), 2)
		}
	case "rec_backward":
		{
			Vnext := refInt(tt, facts, "Vnext")
			_ = Vnext
			P := refInt(tt, facts, "P")
			_ = P
			iF := refFloat(tt, facts, "i")
			_ = iF
			qF := refFloat(tt, facts, "q")
			_ = qF
			B := refInt(tt, facts, "B")
			_ = B
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((qF*float64(B)+(1.0-qF)*float64(Vnext))/(1.0+iF)-float64(P), 2)
		}
	case "rec_mortality_charge":
		{
			B := refInt(tt, facts, "B")
			_ = B
			V := refInt(tt, facts, "V")
			_ = V
			qF := refFloat(tt, facts, "q")
			_ = qF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(qF*(float64(B)-float64(V))/(1.0+iF), 2)
		}
	case "thiele_derivative":
		{
			V := refInt(tt, facts, "V")
			_ = V
			deltaF := refFloat(tt, facts, "delta")
			_ = deltaF
			P := refInt(tt, facts, "P")
			_ = P
			muF := refFloat(tt, facts, "mu")
			_ = muF
			B := refInt(tt, facts, "B")
			_ = B
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(deltaF*float64(V)+float64(P)-muF*(float64(B)-float64(V)), 2)
		}
	case "thiele_equilibrium":
		{
			muF := refFloat(tt, facts, "mu")
			_ = muF
			B := refInt(tt, facts, "B")
			_ = B
			P := refInt(tt, facts, "P")
			_ = P
			deltaF := refFloat(tt, facts, "delta")
			_ = deltaF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((muF*float64(B)-float64(P))/(muF+deltaF), 2)
		}
	case "thiele_solution":
		{
			V0 := refInt(tt, facts, "V0")
			_ = V0
			B := refInt(tt, facts, "B")
			_ = B
			P := refInt(tt, facts, "P")
			_ = P
			muF := refFloat(tt, facts, "mu")
			_ = muF
			deltaF := refFloat(tt, facts, "delta")
			_ = deltaF
			t := refInt(tt, facts, "t")
			_ = t
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				mu := muF
				delta := deltaF
				Vstar := (mu*float64(B) - float64(P)) / (mu + delta)
				return Vstar + (float64(V0)-Vstar)*math.Exp((mu+delta)*float64(t))
			}(), 2)
		}
	case "hatt_two_year_var":
		{
			B := refInt(tt, facts, "B")
			_ = B
			q0F := refFloat(tt, facts, "q0")
			_ = q0F
			q1F := refFloat(tt, facts, "q1")
			_ = q1F
			V1 := refInt(tt, facts, "V1")
			_ = V1
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(func() float64 {
				v := 1.0 / (1.0 + iF)
				return v*v*q0F*(1.0-q0F)*math.Pow(float64(B)-float64(V1), 2.0) + math.Pow(v, 4.0)*(1.0-q0F)*q1F*(1.0-q1F)*math.Pow(float64(B), 2.0)
			}(), 2)
		}
	case "hatt_orthogonality_sum":
		{
			v1F := refFloat(tt, facts, "v1")
			_ = v1F
			v2F := refFloat(tt, facts, "v2")
			_ = v2F
			v3F := refFloat(tt, facts, "v3")
			_ = v3F
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(v1F+v2F+v3F, 2)
		}
	case "hatt_one_year_var":
		{
			B := refInt(tt, facts, "B")
			_ = B
			V := refInt(tt, facts, "V")
			_ = V
			qF := refFloat(tt, facts, "q")
			_ = qF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(math.Pow(1.0/(1.0+iF), 2.0)*qF*(1.0-qF)*math.Pow(float64(B)-float64(V), 2.0), 2)
		}
	case "markov_two_step":
		{
			padF := refFloat(tt, facts, "pad")
			_ = padF
			pdaF := refFloat(tt, facts, "pda")
			_ = pdaF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(padF*((1.0-padF)+(1.0-pdaF)), 5)
		}
	case "markov_expected_duration":
		{
			pddF := refFloat(tt, facts, "pdd")
			_ = pddF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(1.0/(1.0-pddF), 2)
		}
	case "markov_benefit_epv":
		{
			B := refInt(tt, facts, "B")
			_ = B
			padF := refFloat(tt, facts, "pad")
			_ = padF
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(B)*(1.0/(1.0+iF))*padF, 2)
		}
	case "profit_annual":
		{
			V0 := refInt(tt, facts, "V0")
			_ = V0
			G := refInt(tt, facts, "G")
			_ = G
			E := refInt(tt, facts, "E")
			_ = E
			iF := refFloat(tt, facts, "i")
			_ = iF
			qF := refFloat(tt, facts, "q")
			_ = qF
			B := refInt(tt, facts, "B")
			_ = B
			V1 := refInt(tt, facts, "V1")
			_ = V1
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed((float64(V0)+float64(G)-float64(E))*(1.0+iF)-qF*float64(B)-(1.0-qF)*float64(V1), 2)
		}
	case "profit_pv_signature":
		{
			pr1 := refInt(tt, facts, "pr1")
			_ = pr1
			pr2 := refInt(tt, facts, "pr2")
			_ = pr2
			pr3 := refInt(tt, facts, "pr3")
			_ = pr3
			iF := refFloat(tt, facts, "i")
			_ = iF
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(float64(pr1)/(1.0+iF)+float64(pr2)/math.Pow(1.0+iF, 2.0)+float64(pr3)/math.Pow(1.0+iF, 3.0), 2)
		}
	case "profit_asset_share":
		{
			AS0 := refInt(tt, facts, "AS0")
			_ = AS0
			G := refInt(tt, facts, "G")
			_ = G
			E := refInt(tt, facts, "E")
			_ = E
			iF := refFloat(tt, facts, "i")
			_ = iF
			qF := refFloat(tt, facts, "q")
			_ = qF
			B := refInt(tt, facts, "B")
			_ = B
			x := refInt(tt, facts, "x")
			_ = x
			return refRoundFixed(((float64(AS0)+float64(G)-float64(E))*(1.0+iF)-qF*float64(B))/(1.0-qF), 2)
		}
	case "fs_expected_loss":
		{
			n := refInt(tt, facts, "n")
			_ = n
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed(float64(n)*lamF*float64(theta), 2)
		}
	case "fs_variance_aggregate":
		{
			n := refInt(tt, facts, "n")
			_ = n
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed(float64(n)*2.0*lamF*float64(theta)*float64(theta), 2)
		}
	case "fs_excess_over_d":
		{
			n := refInt(tt, facts, "n")
			_ = n
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			return refRoundFixed(float64(n)*lamF*float64(theta)*math.Exp(-float64(d)/float64(theta)), 2)
		}
	case "ind_mean_homog":
		{
			n := refInt(tt, facts, "n")
			_ = n
			qF := refFloat(tt, facts, "q")
			_ = qF
			c := refInt(tt, facts, "c")
			_ = c
			return refRoundFixed(float64(n)*qF*float64(c), 2)
		}
	case "ind_var_homog":
		{
			n := refInt(tt, facts, "n")
			_ = n
			qF := refFloat(tt, facts, "q")
			_ = qF
			c := refInt(tt, facts, "c")
			_ = c
			return refRoundFixed(float64(n)*qF*(1.0-qF)*float64(c)*float64(c), 2)
		}
	case "ind_two_class":
		{
			n1 := refInt(tt, facts, "n1")
			_ = n1
			q1F := refFloat(tt, facts, "q1")
			_ = q1F
			c1 := refInt(tt, facts, "c1")
			_ = c1
			n2 := refInt(tt, facts, "n2")
			_ = n2
			q2F := refFloat(tt, facts, "q2")
			_ = q2F
			c2 := refInt(tt, facts, "c2")
			_ = c2
			return refRoundFixed(float64(n1)*q1F*float64(c1)+float64(n2)*q2F*float64(c2), 2)
		}
	case "coll_variance_general":
		{
			mNF := refFloat(tt, facts, "mN")
			_ = mNF
			vNF := refFloat(tt, facts, "vN")
			_ = vNF
			mX := refInt(tt, facts, "mX")
			_ = mX
			vX := refInt(tt, facts, "vX")
			_ = vX
			return refRoundFixed(mNF*float64(vX)+vNF*float64(mX)*float64(mX), 2)
		}
	case "coll_poisson_gamma_var":
		{
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed(lamF*float64(alpha)*float64(alpha+1)*float64(theta)*float64(theta), 2)
		}
	case "coll_zero_prob":
		{
			n := refInt(tt, facts, "n")
			_ = n
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			return refRoundFixed(math.Exp(-float64(n)*lamF), 4)
		}
	case "cp_sum_mean":
		{
			lam1F := refFloat(tt, facts, "lam1")
			_ = lam1F
			mu1 := refInt(tt, facts, "mu1")
			_ = mu1
			lam2F := refFloat(tt, facts, "lam2")
			_ = lam2F
			mu2 := refInt(tt, facts, "mu2")
			_ = mu2
			return refRoundFixed(lam1F*float64(mu1)+lam2F*float64(mu2), 2)
		}
	case "cp_sum_variance":
		{
			lam1F := refFloat(tt, facts, "lam1")
			_ = lam1F
			theta1 := refInt(tt, facts, "theta1")
			_ = theta1
			lam2F := refFloat(tt, facts, "lam2")
			_ = lam2F
			theta2 := refInt(tt, facts, "theta2")
			_ = theta2
			return refRoundFixed(lam1F*2.0*float64(theta1)*float64(theta1)+lam2F*2.0*float64(theta2)*float64(theta2), 2)
		}
	case "cp_thin_mean":
		{
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			pF := refFloat(tt, facts, "p")
			_ = pF
			mu := refInt(tt, facts, "mu")
			_ = mu
			return refRoundFixed(lamF*pF*float64(mu), 2)
		}
	case "nb_freq_variance":
		{
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			thetaF := refFloat(tt, facts, "theta")
			_ = thetaF
			return refRoundFixed(float64(alpha)*thetaF*(1.0+thetaF), 2)
		}
	case "nb_aggregate_variance":
		{
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			thetaF := refFloat(tt, facts, "theta")
			_ = thetaF
			mu := refInt(tt, facts, "mu")
			_ = mu
			sigma := refInt(tt, facts, "sigma")
			_ = sigma
			return refRoundFixed(float64(alpha)*thetaF*float64(sigma)*float64(sigma)+float64(alpha)*thetaF*(1.0+thetaF)*float64(mu)*float64(mu), 2)
		}
	case "nb_zero_prob":
		{
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			thetaF := refFloat(tt, facts, "theta")
			_ = thetaF
			return refRoundFixed(math.Pow(1.0+thetaF, -float64(alpha)), 5)
		}
	case "panjer_poisson_P2":
		{
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			f1F := refFloat(tt, facts, "f1")
			_ = f1F
			return refRoundFixed(func() float64 {
				P0 := math.Exp(-lamF)
				P1 := lamF * f1F * P0
				return 0.5*lamF*f1F*P1 + lamF*(1.0-f1F)*P0
			}(), 6)
		}
	case "panjer_nb_P2":
		{
			r := refInt(tt, facts, "r")
			_ = r
			pF := refFloat(tt, facts, "p")
			_ = pF
			f1F := refFloat(tt, facts, "f1")
			_ = f1F
			return refRoundFixed(func() float64 {
				P0 := math.Pow(pF, float64(r))
				a := 1.0 - pF
				b := float64(r-1) * (1.0 - pF)
				P1 := (a + b) * f1F * P0
				return (a+b/2.0)*f1F*P1 + (a+b)*(1.0-f1F)*P0
			}(), 6)
		}
	case "panjer_binomial_P2":
		{
			n := refInt(tt, facts, "n")
			_ = n
			pF := refFloat(tt, facts, "p")
			_ = pF
			f1F := refFloat(tt, facts, "f1")
			_ = f1F
			return refRoundFixed(func() float64 {
				P0 := math.Pow(1.0-pF, float64(n))
				a := -pF / (1.0 - pF)
				b := float64(n+1) * pF / (1.0 - pF)
				P1 := (a + b) * f1F * P0
				return (a+b/2.0)*f1F*P1 + (a+b)*(1.0-f1F)*P0
			}(), 6)
		}
	case "ded_ordinary_payment":
		{
			n := refInt(tt, facts, "n")
			_ = n
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			return refRoundFixed(float64(n)*float64(theta)*math.Exp(-float64(d)/float64(theta)), 2)
		}
	case "ded_franchise_payment":
		{
			n := refInt(tt, facts, "n")
			_ = n
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			return refRoundFixed(float64(n)*(float64(d)+float64(theta))*math.Exp(-float64(d)/float64(theta)), 2)
		}
	case "ded_ler":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			return refRoundFixed(1.0-math.Exp(-float64(d)/float64(theta)), 5)
		}
	case "limit_lev":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			u := refInt(tt, facts, "u")
			_ = u
			return refRoundFixed(float64(theta)*(1.0-math.Exp(-float64(u)/float64(theta))), 2)
		}
	case "limit_ded_limit":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			u := refInt(tt, facts, "u")
			_ = u
			return refRoundFixed(float64(theta)*(math.Exp(-float64(d)/float64(theta))-math.Exp(-float64(u)/float64(theta))), 2)
		}
	case "limit_coinsurance":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			d := refInt(tt, facts, "d")
			_ = d
			cF := refFloat(tt, facts, "c")
			_ = cF
			return refRoundFixed(cF*float64(theta)*math.Exp(-float64(d)/float64(theta)), 2)
		}
	case "re_quota_share":
		{
			E := refInt(tt, facts, "E")
			_ = E
			q := refInt(tt, facts, "q")
			_ = q
			return refRoundFixed(float64(E)*float64(q)/100.0, 2)
		}
	case "re_xl_recovery":
		{
			n := refInt(tt, facts, "n")
			_ = n
			theta := refInt(tt, facts, "theta")
			_ = theta
			a := refInt(tt, facts, "a")
			_ = a
			L := refInt(tt, facts, "L")
			_ = L
			return refRoundFixed(float64(n)*float64(theta)*(math.Exp(-float64(a)/float64(theta))-math.Exp(-float64(a+L)/float64(theta))), 2)
		}
	case "re_quota_xl":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			a := refInt(tt, facts, "a")
			_ = a
			L := refInt(tt, facts, "L")
			_ = L
			qF := refFloat(tt, facts, "q")
			_ = qF
			return refRoundFixed(qF*float64(theta)*(math.Exp(-float64(a)/float64(theta))-math.Exp(-float64(a+L)/float64(theta))), 2)
		}
	case "sl_exp_recovery":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			A := refInt(tt, facts, "A")
			_ = A
			return refRoundFixed(float64(mu)*math.Exp(-float64(A)/float64(mu)), 2)
		}
	case "sl_lev_premium":
		{
			E_total := refInt(tt, facts, "E_total")
			_ = E_total
			SL := refInt(tt, facts, "SL")
			_ = SL
			return refRoundFixed(float64(E_total)-float64(SL), 2)
		}
	case "sl_two_point":
		{
			p0F := refFloat(tt, facts, "p0")
			_ = p0F
			L := refInt(tt, facts, "L")
			_ = L
			A := refInt(tt, facts, "A")
			_ = A
			return refRoundFixed((1.0-p0F)*(float64(L)-float64(A)), 2)
		}
	case "lf_full_credibility":
		{
			cvF := refFloat(tt, facts, "cv")
			_ = cvF
			k := refInt(tt, facts, "k")
			_ = k
			conf := refInt(tt, facts, "conf")
			_ = conf
			return refRoundFixed(math.Pow(refLfZ(conf)/(float64(k)/100.0), 2.0)*cvF*cvF, 2)
		}
	case "lf_partial_z":
		{
			n := refInt(tt, facts, "n")
			_ = n
			cvF := refFloat(tt, facts, "cv")
			_ = cvF
			k := refInt(tt, facts, "k")
			_ = k
			conf := refInt(tt, facts, "conf")
			_ = conf
			return refRoundFixed(func() float64 {
				z := refLfZ(conf)
				nF := math.Pow(z/(float64(k)/100.0), 2.0) * cvF * cvF
				return math.Sqrt(float64(n) / nF)
			}(), 5)
		}
	case "lf_weighted_estimate":
		{
			ZF := refFloat(tt, facts, "Z")
			_ = ZF
			obs := refInt(tt, facts, "obs")
			_ = obs
			prior := refInt(tt, facts, "prior")
			_ = prior
			return refRoundFixed(ZF*float64(obs)+(1.0-ZF)*float64(prior), 2)
		}
	case "bayes_poisson_gamma_mean":
		{
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			beta := refInt(tt, facts, "beta")
			_ = beta
			X := refInt(tt, facts, "X")
			_ = X
			E := refInt(tt, facts, "E")
			_ = E
			return refRoundFixed(float64(alpha+X)/float64(beta+E), 5)
		}
	case "bayes_poisson_gamma_sd":
		{
			alpha := refInt(tt, facts, "alpha")
			_ = alpha
			beta := refInt(tt, facts, "beta")
			_ = beta
			X := refInt(tt, facts, "X")
			_ = X
			E := refInt(tt, facts, "E")
			_ = E
			return refRoundFixed(math.Sqrt(float64(alpha+X))/float64(beta+E), 5)
		}
	case "bayes_binomial_beta_mean":
		{
			a := refInt(tt, facts, "a")
			_ = a
			b := refInt(tt, facts, "b")
			_ = b
			n := refInt(tt, facts, "n")
			_ = n
			X := refInt(tt, facts, "X")
			_ = X
			return refRoundFixed(float64(a+X)/float64(a+b+n), 5)
		}
	case "buhl_z":
		{
			n := refInt(tt, facts, "n")
			_ = n
			kF := refFloat(tt, facts, "k")
			_ = kF
			return refRoundFixed(float64(n)/(float64(n)+kF), 5)
		}
	case "buhl_premium":
		{
			n := refInt(tt, facts, "n")
			_ = n
			kF := refFloat(tt, facts, "k")
			_ = kF
			obs := refInt(tt, facts, "obs")
			_ = obs
			coll := refInt(tt, facts, "coll")
			_ = coll
			return refRoundFixed(float64(n)/(float64(n)+kF)*float64(obs)+(1.0-float64(n)/(float64(n)+kF))*float64(coll), 2)
		}
	case "buhl_k_from_params":
		{
			EPV := refInt(tt, facts, "EPV")
			_ = EPV
			VHM := refInt(tt, facts, "VHM")
			_ = VHM
			return refRoundFixed(float64(EPV)/float64(VHM), 4)
		}
	case "bs_z":
		{
			m := refInt(tt, facts, "m")
			_ = m
			kF := refFloat(tt, facts, "k")
			_ = kF
			return refRoundFixed(float64(m)/(float64(m)+kF), 5)
		}
	case "bs_estimate":
		{
			m := refInt(tt, facts, "m")
			_ = m
			kF := refFloat(tt, facts, "k")
			_ = kF
			obs := refInt(tt, facts, "obs")
			_ = obs
			coll := refInt(tt, facts, "coll")
			_ = coll
			return refRoundFixed(float64(m)/(float64(m)+kF)*float64(obs)+(1.0-float64(m)/(float64(m)+kF))*float64(coll), 2)
		}
	case "bs_aggregated_z":
		{
			m1 := refInt(tt, facts, "m1")
			_ = m1
			m2 := refInt(tt, facts, "m2")
			_ = m2
			kF := refFloat(tt, facts, "k")
			_ = kF
			return refRoundFixed(float64(m1+m2)/(float64(m1+m2)+kF), 5)
		}
	case "cl_premium_rate":
		{
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed((1.0+float64(theta)/100.0)*lamF*float64(mu), 2)
		}
	case "cl_expected_surplus":
		{
			u := refInt(tt, facts, "u")
			_ = u
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			t := refInt(tt, facts, "t")
			_ = t
			return refRoundFixed(float64(u)+(float64(theta)/100.0)*lamF*float64(mu)*float64(t), 2)
		}
	case "cl_first_claim_surplus":
		{
			u := refInt(tt, facts, "u")
			_ = u
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed(float64(u)+(1.0+float64(theta)/100.0)*float64(mu), 2)
		}
	case "ac_exponential_R":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			return refRoundFixed((float64(theta)/100.0)/((1.0+float64(theta)/100.0)*float64(mu)), 8)
		}
	case "ac_mgf_at_R":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			RF := refFloat(tt, facts, "R")
			_ = RF
			return refRoundFixed(1.0/(1.0-float64(mu)*RF), 4)
		}
	case "ac_theta_target":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			RF := refFloat(tt, facts, "R")
			_ = RF
			return refRoundFixed(func() float64 { muR := float64(mu) * RF; return muR / (1.0 - muR) }(), 5)
		}
	case "lr_lundberg_bound":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			u := refInt(tt, facts, "u")
			_ = u
			return refRoundFixed(func() float64 {
				thetaF := float64(theta) / 100.0
				R := thetaF / ((1.0 + thetaF) * float64(mu))
				return math.Exp(-R * float64(u))
			}(), 5)
		}
	case "lr_exact_ruin":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			u := refInt(tt, facts, "u")
			_ = u
			return refRoundFixed(func() float64 {
				thetaF := float64(theta) / 100.0
				R := thetaF / ((1.0 + thetaF) * float64(mu))
				return (1.0 / (1.0 + thetaF)) * math.Exp(-R*float64(u))
			}(), 5)
		}
	case "lr_capital_target":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			theta := refInt(tt, facts, "theta")
			_ = theta
			targetF := refFloat(tt, facts, "target")
			_ = targetF
			return refRoundFixed(func() float64 {
				thetaF := float64(theta) / 100.0
				return (1.0 + thetaF) * float64(mu) / thetaF * math.Log(1.0/((1.0+thetaF)*targetF))
			}(), 2)
		}
	case "var_normal":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			sigma := refInt(tt, facts, "sigma")
			_ = sigma
			conf := refInt(tt, facts, "conf")
			_ = conf
			return refRoundFixed(float64(mu)+refNormalQuantile(conf)*float64(sigma), 2)
		}
	case "var_exponential":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			alphaF := refFloat(tt, facts, "alpha")
			_ = alphaF
			return refRoundFixed(-float64(theta)*math.Log(1.0-alphaF), 2)
		}
	case "var_compound_poisson_approx":
		{
			lamF := refFloat(tt, facts, "lam")
			_ = lamF
			theta := refInt(tt, facts, "theta")
			_ = theta
			conf := refInt(tt, facts, "conf")
			_ = conf
			return refRoundFixed(lamF*float64(theta)+refNormalQuantile(conf)*float64(theta)*math.Sqrt(2.0*lamF), 2)
		}
	case "tvar_normal":
		{
			mu := refInt(tt, facts, "mu")
			_ = mu
			sigma := refInt(tt, facts, "sigma")
			_ = sigma
			conf := refInt(tt, facts, "conf")
			_ = conf
			return refRoundFixed(float64(mu)+float64(sigma)*refNormalDensity(refNormalQuantile(conf))/(1.0-float64(conf)/100.0), 2)
		}
	case "tvar_exponential":
		{
			theta := refInt(tt, facts, "theta")
			_ = theta
			alphaF := refFloat(tt, facts, "alpha")
			_ = alphaF
			return refRoundFixed(float64(theta)*(1.0-math.Log(1.0-alphaF)), 2)
		}
	case "tvar_two_point":
		{
			alphaF := refFloat(tt, facts, "alpha")
			_ = alphaF
			p0F := refFloat(tt, facts, "p0")
			_ = p0F
			L := refInt(tt, facts, "L")
			_ = L
			return refRoundFixed((1.0-p0F)*float64(L)/(1.0-alphaF), 2)
		}
	case "coherent_shift_scale":
		{
			rho := refInt(tt, facts, "rho")
			_ = rho
			aF := refFloat(tt, facts, "a")
			_ = aF
			c := refInt(tt, facts, "c")
			_ = c
			return refRoundFixed(float64(aF*float64(rho))+float64(c), 2)
		}
	case "coherent_subadditivity":
		{
			rho1 := refInt(tt, facts, "rho1")
			_ = rho1
			rho2 := refInt(tt, facts, "rho2")
			_ = rho2
			rho12 := refInt(tt, facts, "rho12")
			_ = rho12
			return refRoundFixed(float64(rho1)+float64(rho2)-float64(rho12), 2)
		}
	case "coherent_convex_combo":
		{
			r1 := refInt(tt, facts, "r1")
			_ = r1
			r2 := refInt(tt, facts, "r2")
			_ = r2
			wF := refFloat(tt, facts, "w")
			_ = wF
			return refRoundFixed(wF*float64(r1)+(1.0-wF)*float64(r2), 2)
		}
	}
	tt.Fatalf("unknown kind %q", facts["kind"])
	return ""
}

var nonInputFactKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true, "title": true,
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
				want := recomputeIndependent(t, p.Facts)
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %q (facts %v, q %q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if nonInputFactKeys[k] {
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
		t.Fatalf("expected 150 distinct concept-specific generator kinds, got %d", len(seenKinds))
	}
}

func TestActuarialInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()
	defer router.Close()

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite answer %q", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				switch kind {
				case "surv_future_tp", "surv_future_fail", "force_survival_interval", "curtate_pmf",
					"udd_sp", "udd_death_interval", "cf_tp", "balducci_sp", "dm_tp", "weibull_surv",
					"life_table_qx", "life_table_deferred", "select_two_year_survival",
					"select_ultimate_survival":
					if av < 0 || av > 1 {
						t.Fatalf("%s kp%d (%s): probability %v outside [0,1]", id, kp, kind, av)
					}
				case "lf_partial_z":
					if av < 0 || av > 1 {
						t.Fatalf("%s kp%d (%s): credibility factor %v outside [0,1]", id, kp, kind, av)
					}
				case "var_wl_variance", "var_term_benefit", "loss_variance", "hatt_two_year_var",
					"hatt_orthogonality_sum", "hatt_one_year_var", "ind_var_homog", "coll_variance_general",
					"coll_poisson_gamma_var", "cp_sum_variance", "nb_freq_variance", "nb_aggregate_variance",
					"fs_variance_aggregate":
					if av < 0 {
						t.Fatalf("%s kp%d (%s): variance %v negative", id, kp, kind, av)
					}
				case "ac_exponential_R", "ac_theta_target":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): adjustment quantity %v must be positive", id, kp, kind, av)
					}
				case "ac_mgf_at_R":
					if av <= 1 {
						t.Fatalf("%s kp%d (%s): exponential MGF %v must exceed 1", id, kp, kind, av)
					}
				case "var_exponential", "tvar_exponential":
					if av <= 0 {
						t.Fatalf("%s kp%d (%s): tail risk %v must be positive", id, kp, kind, av)
					}
				}
				if raw, ok := p.Facts["q"]; ok && kind != "re_quota_share" && kind != "re_quota_xl" {
					qv, _ := strconv.ParseFloat(raw, 64)
					if qv <= 0 || qv >= 1 {
						t.Fatalf("%s kp%d: q=%v outside (0,1)", id, kp, qv)
					}
				}
				res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !res.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty answer", id, kp)
				}
				if av >= 0 {
					wrong := fmt.Sprintf("%.2f", av+13.75)
					if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
						t.Fatalf("%s kp%d: numeric grader accepted wrong %q for %q", id, kp, wrong, p.Answer)
					}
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
					t.Fatalf("%s kp%d: quality-gated generate failed: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					QuestionID:   fmt.Sprintf("%s:kp%d:%d", id, kp, draw),
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "actuarial_math",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Source:       "generator",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality %s findings=%v q=%q a=%q ex=%q", id, kp, res.Disposition, res.Findings, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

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
			t.Fatalf("%s: same seeded question across ordinals", id)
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
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(\+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)
	emoji := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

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
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
					}
					if emoji.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji in %q", id, kp, field.name, field.text)
					}
					for _, line := range strings.Split(field.text, "\n") {
						if loc := oxford.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, line)
						}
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
						for _, re := range []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis} {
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
