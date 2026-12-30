package financialmath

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
	"finmath.fi.compounding",
	"finmath.fi.pv_cashflows",
	"finmath.fi.bond_pricing",
	"finmath.fi.ytm",
	"finmath.fi.duration",
	"finmath.fi.convexity_immunization",
	"finmath.fi.spot_rates",
	"finmath.fi.forward_rates",
	"finmath.fi.interest_rate_swaps",
	"finmath.fi.fra_futures",
	"finmath.port.return_risk",
	"finmath.port.mean_variance",
	"finmath.port.efficient_frontier",
	"finmath.port.capm",
	"finmath.port.sharpe_sortino",
	"finmath.port.apt_factors",
	"finmath.port.utility_risk_aversion",
	"finmath.port.certainty_equivalent",
	"finmath.port.kelly_criterion",
	"finmath.port.risk_parity",
	"finmath.disc.forwards_futures",
	"finmath.disc.options_payoffs",
	"finmath.disc.put_call_parity",
	"finmath.disc.one_step_binomial",
	"finmath.disc.risk_neutral",
	"finmath.disc.multi_step_binomial",
	"finmath.disc.ftap_first",
	"finmath.disc.ftap_second",
	"finmath.disc.american_options",
	"finmath.disc.discrete_dividends",
	"finmath.bs.gbm",
	"finmath.bs.pde_derivation",
	"finmath.bs.closed_form",
	"finmath.bs.girsanov_numeraire",
	"finmath.bs.delta_gamma",
	"finmath.bs.vega_theta_rho",
	"finmath.bs.delta_gamma_hedging",
	"finmath.bs.implied_volatility",
	"finmath.bs.feynman_kac",
	"finmath.bs.merton_dividends",
	"finmath.rr.vasicek_cir",
	"finmath.rr.hull_white",
	"finmath.rr.hjm_framework",
	"finmath.rr.exotics_barrier",
	"finmath.rr.asian_options",
	"finmath.rr.local_vol_dupire",
	"finmath.rr.stochastic_vol_heston",
	"finmath.rr.credit_merton",
	"finmath.rr.credit_intensity",
	"finmath.rr.monte_carlo_pricing",
}

func refFmt(v float64, dec int) string {
	p := math.Pow10(dec)
	r := math.Round(v*p) / p
	if r == 0 {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', dec, 64)
}

func ref2(v float64) string { return refFmt(v, 2) }
func ref4(v float64) string { return refFmt(v, 4) }

func refN(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

func refPhi(x float64) float64 {
	return math.Exp(-0.5*x*x) / math.Sqrt(2*math.Pi)
}

func refMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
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
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatalf("bad float fact %s=%q: %v", key, raw, err)
	}
	return v
}

// recomputeIndependent recomputes every one of the 150 finance families from Facts
// alone without calling any helper in the generator package.
func recomputeIndependent(t *testing.T, facts map[string]string) string {
	t.Helper()
	f := func(k string) float64 { return fFloat(t, facts, k) }
	kind := facts["kind"]
	switch kind {
	// Fixed income
	case "comp_fv_discrete":
		return ref2(f("P") * math.Pow(1+f("rPct")/(100*f("m")), f("m")*f("t")))
	case "comp_fv_continuous":
		return ref2(f("P") * math.Exp(f("rPct")*f("t")/100))
	case "comp_ear":
		m := f("m")
		return ref2(100 * (math.Pow(1+f("rPct")/(100*m), m) - 1))
	case "pv_single":
		return ref2(f("C") / math.Pow(1+f("rPct")/100, f("t")))
	case "pv_annuity":
		r := f("rPct") / 100
		n := f("n")
		return ref2(f("C") * (1 - math.Pow(1+r, -n)) / r)
	case "npv_two":
		r := f("rPct") / 100
		return ref2(-f("C0") + f("C1")/(1+r) + f("C2")/math.Pow(1+r, 2))
	case "bond_price_annual":
		face, c, y, n := f("F"), f("cPct")/100, f("yPct")/100, f("n")
		cp := face * c
		return ref2(cp*(1-math.Pow(1+y, -n))/y + face*math.Pow(1+y, -n))
	case "bond_price_semiannual":
		face, c, y, n := f("F"), f("cPct")/200, f("yPct")/200, 2*f("n")
		cp := face * c
		return ref2(cp*(1-math.Pow(1+y, -n))/y + face*math.Pow(1+y, -n))
	case "bond_accrued":
		return ref2(f("F") * f("cPct") / 100 * f("dAccrued") / f("dPeriod"))
	case "ytm_zero":
		return ref2(100 * (math.Pow(f("F")/f("P"), 1/f("n")) - 1))
	case "ytm_one_year":
		cp := f("F") * f("cPct") / 100
		return ref2(100 * (cp + f("F") - f("P")) / f("P"))
	case "ytm_two_year":
		face, p := f("F"), f("P")
		cp := face * f("cPct") / 100
		x := (cp + math.Sqrt(cp*cp+4*p*(cp+face))) / (2 * p)
		return ref2(100 * (x - 1))
	case "duration_macaulay":
		face, cp, y, n := f("F"), f("F")*f("cPct")/100, f("yPct")/100, f("n")
		price, weighted := 0.0, 0.0
		for tt := 1; tt <= int(n); tt++ {
			cf := cp
			if tt == int(n) {
				cf += face
			}
			pv := cf / math.Pow(1+y, float64(tt))
			price += pv
			weighted += float64(tt) * pv
		}
		return ref2(weighted / price)
	case "duration_modified":
		return ref2(f("Dmac") / (1 + f("yPct")/100))
	case "duration_price_move":
		return ref2(-f("Dmod") * f("dyPct"))
	case "convexity_bond":
		face, cp, y, n := f("F"), f("F")*f("cPct")/100, f("yPct")/100, f("n")
		price, weighted := 0.0, 0.0
		for tt := 1; tt <= int(n); tt++ {
			cf := cp
			if tt == int(n) {
				cf += face
			}
			price += cf / math.Pow(1+y, float64(tt))
			weighted += float64(tt) * float64(tt+1) * cf / math.Pow(1+y, float64(tt+2))
		}
		return ref2(weighted / price)
	case "convexity_price_adjust":
		return ref2(-f("Dmod")*f("dyPct") + 0.5*f("Cx")*f("dyPct")*f("dyPct")/100)
	case "immunization_weight":
		return ref2((f("D2") - f("DL")) / (f("D2") - f("D1")) * 100)
	case "spot_zero_price":
		return ref2(f("F") / math.Pow(1+f("sPct")/100, f("t")))
	case "spot_bootstrap_s2":
		c, s1 := f("cPct"), f("s1Pct")/100
		denom := 100 - c/(1+s1)
		return ref2(100 * (math.Sqrt((100+c)/denom) - 1))
	case "spot_from_discount":
		return ref2(100 * (math.Pow(100/f("dPct"), 1/f("t")) - 1))
	case "forward_1y1y":
		s1, s2 := 1+f("s1Pct")/100, 1+f("s2Pct")/100
		return ref2(100 * (s2*s2/s1 - 1))
	case "forward_general":
		s1, s2, t1, t2 := 1+f("s1Pct")/100, 1+f("s2Pct")/100, f("t1"), f("t2")
		return ref2(100 * (math.Pow(math.Pow(s2, t2)/math.Pow(s1, t1), 1/(t2-t1)) - 1))
	case "forward_zero_price":
		return ref2(100 * math.Pow(1+f("s1Pct")/100, f("t1")) / math.Pow(1+f("s2Pct")/100, f("t2")))
	case "swap_par_2y":
		df1 := 1 / (1 + f("s1Pct")/100)
		df2 := 1 / math.Pow(1+f("s2Pct")/100, 2)
		return ref2(100 * (1 - df2) / (df1 + df2))
	case "swap_value_fixed_payer":
		df1 := 1 / (1 + f("s1Pct")/100)
		df2 := 1 / math.Pow(1+f("s2Pct")/100, 2)
		c := f("cPct") / 100
		return ref2(f("N") * (1 - c*df1 - (1+c)*df2))
	case "swap_net_payment":
		return ref2(f("N") * (f("fPct") - f("cPct")) / 100 * f("days") / 360)
	case "fra_settlement":
		dt := f("days") / 360
		return ref2(f("N") * (f("rmPct") - f("rkPct")) / 100 * dt / (1 + f("rmPct")/100*dt))
	case "fra_eurodollar_interest":
		return ref2(f("N") * (100 - f("Q")) / 100 * 90 / 360)
	case "fra_implied_forward":
		d1, d2 := f("d1"), f("d2")
		a := 1 + f("s1Pct")/100*d1/360
		b := 1 + f("s2Pct")/100*d2/360
		return ref2(100 * (b/a - 1) * 360 / (d2 - d1))

	// Portfolio
	case "port_expected_return":
		return ref2((f("w1Pct")*f("r1Pct") + (100-f("w1Pct"))*f("r2Pct")) / 100)
	case "port_volatility":
		w := f("w1Pct") / 100
		s1, s2, rho := f("sigma1Pct")/100, f("sigma2Pct")/100, f("rhoPct")/100
		v := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
		return ref2(100 * math.Sqrt(v))
	case "port_covariance":
		return ref2(f("rhoPct") * f("sigma1Pct") * f("sigma2Pct") / 100)
	case "mv_minvar_weight":
		s1, s2, rho := f("sigma1Pct"), f("sigma2Pct"), f("rhoPct")/100
		return ref2(100 * (s2*s2 - rho*s1*s2) / (s1*s1 + s2*s2 - 2*rho*s1*s2))
	case "mv_optimal_weight_cra":
		return ref2(100 * (f("muPct") - f("rfPct")) / 100 / (f("A") * math.Pow(f("sigmaPct")/100, 2)))
	case "mv_utility":
		w := f("wPct") / 100
		return ref2(w*f("muPct") + (1-w)*f("rfPct") - 0.5*f("A")*w*w*f("sigmaPct")*f("sigmaPct")/100)
	case "ef_cal_return":
		return ref2(f("rfPct") + f("wPct")/100*(f("muPct")-f("rfPct")))
	case "ef_two_fund_weight":
		return ref2(100 * (f("targetPct") - f("rfPct")) / (f("muPct") - f("rfPct")))
	case "ef_cal_volatility":
		return ref2(f("yPct") / 100 * f("sigmaPct"))
	case "capm_expected_return":
		return ref2(f("rfPct") + f("beta")*(f("rmPct")-f("rfPct")))
	case "capm_beta":
		return ref2(f("covPct2") / f("varMktPct2"))
	case "capm_alpha":
		return ref2(f("riPct") - (f("rfPct") + f("beta")*(f("rmPct")-f("rfPct"))))
	case "sharpe_ratio":
		return ref2((f("rPct") - f("rfPct")) / f("sigmaPct"))
	case "sortino_ratio":
		return ref2((f("rPct") - f("rfPct")) / f("downsidePct"))
	case "information_ratio":
		return ref2((f("rPct") - f("rbPct")) / f("tePct"))
	case "apt_two_factor":
		return ref2(f("rfPct") + f("beta1")*f("lam1Pct") + f("beta2")*f("lam2Pct"))
	case "apt_portfolio_beta":
		return ref2(f("wPct")/100*f("beta1") + (100-f("wPct"))/100*f("beta2"))
	case "apt_factor_neutral_weight":
		return ref2(-100 * f("betaB") / (f("betaA") - f("betaB")))
	case "util_log_expected":
		p := f("pPct") / 100
		return ref4(p*math.Log(f("w1")) + (1-p)*math.Log(f("w2")))
	case "util_ara_crra":
		return ref4(f("gamma") / f("wealth"))
	case "util_risk_premium":
		return ref2(0.5 * (f("gamma") / f("wealth")) * f("sigma") * f("sigma"))
	case "ce_log":
		p := f("pPct") / 100
		return ref2(math.Pow(f("w1"), p) * math.Pow(f("w2"), 1-p))
	case "ce_mean_variance":
		return ref2(f("muPct") - 0.5*f("A")*f("sigmaPct")*f("sigmaPct")/100)
	case "ce_risk_premium":
		p := f("pPct") / 100
		ev := p*f("w1") + (1-p)*f("w2")
		ce := math.Pow(f("w1"), p) * math.Pow(f("w2"), 1-p)
		return ref2(ev - ce)
	case "kelly_binary":
		p, b := f("pPct")/100, f("b")
		return ref2(100 * (b*p - (1 - p)) / b)
	case "kelly_growth_rate":
		p, b := f("pPct")/100, f("b")
		fk := (b*p - (1 - p)) / b
		return ref2(100 * (p*math.Log(1+b*fk) + (1-p)*math.Log(1-fk)))
	case "kelly_fractional_fraction":
		p, b := f("pPct")/100, f("b")
		fk := (b*p - (1 - p)) / b
		return ref2(100 * fk * f("kPct") / 100)
	case "rp_marginal_contribution_pct":
		w := f("w1Pct") / 100
		s1, s2, rho := f("sigma1Pct")/100, f("sigma2Pct")/100, f("rhoPct")/100
		vp := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
		mrc := w * (w*s1*s1 + (1-w)*rho*s1*s2)
		return ref2(100 * mrc / vp)
	case "rp_equal_risk_weight":
		return ref2(100 * f("sigma2Pct") / (f("sigma1Pct") + f("sigma2Pct")))
	case "rp_diversification_ratio":
		w := f("w1Pct") / 100
		s1, s2, rho := f("sigma1Pct")/100, f("sigma2Pct")/100, f("rhoPct")/100
		vp := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
		return ref2((w*s1 + (1-w)*s2) / math.Sqrt(vp))

	// Discrete derivatives
	case "ff_forward_price":
		return ref2(f("S") * math.Exp((f("rPct")-f("qPct"))/100*f("T")))
	case "ff_cost_of_carry_discrete":
		return ref2((f("S") + f("C")) * math.Pow(1+f("rPct")/100, f("T")))
	case "ff_mispricing":
		return ref2(f("F") - f("S")*math.Pow(1+f("rPct")/100, f("T")))
	case "opt_call_payoff":
		return ref2(refMax(f("S")-f("K"), 0))
	case "opt_put_payoff":
		return ref2(refMax(f("K")-f("S"), 0))
	case "opt_straddle_payoff":
		return ref2(math.Abs(f("S") - f("K")))
	case "pcp_put_from_call":
		return ref2(f("c") + f("K")/math.Pow(1+f("rPct")/100, f("T")) - f("S"))
	case "pcp_call_from_put":
		return ref2(f("p") + f("S") - f("K")/math.Pow(1+f("rPct")/100, f("T")))
	case "pcp_call_lower_bound":
		return ref2(refMax(f("S")-f("K")/math.Pow(1+f("rPct")/100, f("T")), 0))
	case "bin_risk_neutral_prob":
		r, u, d := f("rPct")/100, f("u"), f("d")
		return ref2(100 * ((1 + r - d) / (u - d)))
	case "bin_delta":
		u, d := f("u"), f("d")
		cu := refMax(f("S")*u-f("K"), 0)
		cd := refMax(f("S")*d-f("K"), 0)
		return ref4((cu - cd) / (f("S") * (u - d)))
	case "bin_option_price":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		cu := refMax(f("S")*u-f("K"), 0)
		cd := refMax(f("S")*d-f("K"), 0)
		return ref2((q*cu + (1-q)*cd) / (1 + r))
	case "rn_discounted_expectation":
		p := f("pPct") / 100
		return ref2((p*f("Vu") + (1-p)*f("Vd")) / (1 + f("rPct")/100))
	case "rn_prob_from_prices":
		g := 1 + f("rPct")/100
		return ref2(100 * (f("S0")*g - f("Sd")) / (f("Su") - f("Sd")))
	case "rn_digital_price":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		return ref4(q / (1 + r))
	case "msb_crr_up":
		return ref4(math.Exp(f("sigmaPct") / 100 * math.Sqrt(1/f("n"))))
	case "msb_two_step_call":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		s, k := f("S"), f("K")
		cuu := refMax(s*u*u-k, 0)
		cud := refMax(s*u*d-k, 0)
		cdd := refMax(s*d*d-k, 0)
		return ref2((q*q*cuu + 2*q*(1-q)*cud + (1-q)*(1-q)*cdd) / math.Pow(1+r, 2))
	case "msb_up_up_prob_pct":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		return ref2(100 * q * q)
	case "ftap1_implied_rate":
		return ref2(100 * (1/(f("psiU")+f("psiD")) - 1))
	case "ftap1_state_price":
		return ref2(f("psiU")*f("Vu") + f("psiD")*f("Vd"))
	case "ftap1_mispricing":
		g := 1 + f("rPct")/100
		q := (f("S0")*g - f("Sd")) / (f("Su") - f("Sd"))
		fair := (q*f("Vu") + (1-q)*f("Vd")) / g
		return ref2(f("P") - fair)
	case "ftap2_payoff_rank":
		if f("a")*f("d")-f("b")*f("c") == 0 {
			return "1"
		}
		return "2"
	case "ftap2_unique_q":
		g := 1 + f("rPct")/100
		return ref2(100 * (f("S0")*g - f("Sd")) / (f("Su") - f("Sd")))
	case "ftap2_replicating_bond":
		g := 1 + f("rPct")/100
		su, sd := f("S0")*f("u"), f("S0")*f("d")
		delta := (f("Vu") - f("Vd")) / (su - sd)
		return ref2((f("Vu") - delta*su) / g)
	case "amer_put_one_step":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		cont := (q*refMax(f("K")-f("S0")*u, 0) + (1-q)*refMax(f("K")-f("S0")*d, 0)) / (1 + r)
		return ref2(refMax(refMax(f("K")-f("S0"), 0), cont))
	case "amer_call_one_step":
		r, u, d := f("rPct")/100, f("u"), f("d")
		q := (1 + r - d) / (u - d)
		cont := (q*refMax(f("S0")*u-f("K"), 0) + (1-q)*refMax(f("S0")*d-f("K"), 0)) / (1 + r)
		return ref2(refMax(refMax(f("S0")-f("K"), 0), cont))
	case "amer_time_value":
		return ref2(f("P") - refMax(f("K")-f("S"), 0))
	case "div_forward_price":
		return ref2(f("S")*(1+f("rPct")/100) - f("D"))
	case "div_pv_dividend":
		return ref2(f("D") / math.Pow(1+f("rPct")/100, f("t")))
	case "div_call_from_parity":
		df := math.Pow(1+f("rPct")/100, -f("T"))
		return ref2(f("p") + f("S") - (f("K")+f("D"))*df)

	// Black-Scholes
	case "gbm_expected_price":
		return ref2(f("S0") * math.Exp(f("muPct")/100*f("T")))
	case "gbm_log_mean_pct":
		return ref2((f("muPct") - 0.5*f("sigmaPct")*f("sigmaPct")/100) * f("T"))
	case "gbm_median_price":
		return ref2(f("S0") * math.Exp((f("muPct")/100-0.5*math.Pow(f("sigmaPct")/100, 2))*f("T")))
	case "bspde_hedge_shares":
		return ref2(f("N") * 100 * f("delta"))
	case "bspde_carry_term":
		return ref2(f("rPct") / 100 * (f("V") - f("delta")*f("S")))
	case "bspde_convexity_term":
		return ref2(0.5 * math.Pow(f("sigmaPct")/100, 2) * f("S") * f("S") * f("gamma"))
	case "bs_call_price":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(s*refN(d1) - k*math.Exp(-r*tt)*refN(d2))
	case "bs_put_price":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(k*math.Exp(-r*tt)*refN(-d2) - s*refN(-d1))
	case "bs_d1":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		return ref4((math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt)))
	case "girsanov_market_price_risk":
		return ref2((f("muPct") - f("rPct")) / f("sigmaPct"))
	case "girsanov_rn_expected_price":
		return ref2(f("S0") * math.Exp((f("rPct")-f("qPct"))/100*f("T")))
	case "girsanov_rn_density":
		l := f("lambda")
		return ref4(math.Exp(-l*f("WT") - 0.5*l*l*f("T")))
	case "greeks_call_delta":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		return ref4(refN(d1))
	case "greeks_gamma":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		return ref4(refPhi(d1) / (s * sig * math.Sqrt(tt)))
	case "greeks_put_delta":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		return ref4(refN(d1) - 1)
	case "greeks_vega":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		return ref2(s * refPhi(d1) * math.Sqrt(tt))
	case "greeks_call_theta":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(-s*refPhi(d1)*sig/(2*math.Sqrt(tt)) - r*k*math.Exp(-r*tt)*refN(d2))
	case "greeks_call_rho":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(k * tt * math.Exp(-r*tt) * refN(d2))
	case "dgh_shares_after_gamma_hedge":
		contracts := -f("Gp") / f("Gh")
		return ref2(-(f("Dp") + contracts*f("Dh")))
	case "dgh_gamma_contracts":
		return ref2(-f("Gp") / f("Gh"))
	case "dgh_net_delta":
		return ref2(f("Dp") - f("N")*100*f("delta"))
	case "iv_newton_step":
		return ref2(f("sigma0Pct") - 100*f("priceDiff")/f("vega"))
	case "iv_smile_skew":
		return ref2(f("volPutPct") - f("volCallPct"))
	case "iv_smile_butterfly":
		return ref2(0.5*(f("volPutPct")+f("volCallPct")) - f("volATMPct"))
	case "fk_zero_bond_price":
		return ref2(100 * math.Exp(-f("rPct")/100*f("T")))
	case "fk_digital_call":
		s, k, r, sig, tt := f("S"), f("K"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref4(math.Exp(-r*tt) * refN(d2))
	case "fk_expected_log_price":
		return ref4(math.Log(f("S0")) + (f("rPct")/100-0.5*math.Pow(f("sigmaPct")/100, 2))*f("T"))
	case "merton_call_price":
		s, k, r, q, sig, tt := f("S"), f("K"), f("rPct")/100, f("qPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (r-q+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(s*math.Exp(-q*tt)*refN(d1) - k*math.Exp(-r*tt)*refN(d2))
	case "gk_fx_call_price":
		s, k, rd, rf, sig, tt := f("S"), f("K"), f("rdPct")/100, f("rfPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (rd-rf+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(s*math.Exp(-rf*tt)*refN(d1) - k*math.Exp(-rd*tt)*refN(d2))
	case "gk_fx_put_price":
		s, k, rd, rf, sig, tt := f("S"), f("K"), f("rdPct")/100, f("rfPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(s/k) + (rd-rf+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(k*math.Exp(-rd*tt)*refN(-d2) - s*math.Exp(-rf*tt)*refN(-d1))

	// Rates and risk
	case "vasicek_expected_rate":
		return ref2(f("thetaPct") + (f("r0Pct")-f("thetaPct"))*math.Exp(-f("kappa")*f("t")))
	case "vasicek_bond_price":
		r0, th, sig, tt, kap := f("r0Pct")/100, f("thetaPct")/100, f("sigmaPct")/100, f("T"), f("kappa")
		b := (1 - math.Exp(-kap*tt)) / kap
		lnA := (th-sig*sig/(2*kap*kap))*(b-tt) - sig*sig*b*b/(4*kap)
		return ref4(math.Exp(lnA - b*r0))
	case "cir_feller_ratio":
		return ref2(2 * f("kappa") * (f("thetaPct") / 100) / math.Pow(f("sigmaPct")/100, 2))
	case "hw_expected_rate":
		return ref2(f("bPct") + (f("r0Pct")-f("bPct"))*math.Exp(-f("a")*f("t")))
	case "hw_theta_from_curve":
		return ref2(f("slopePct") + f("a")*f("f0Pct"))
	case "hw_initial_drift":
		return ref2(f("slopePct") + f("a")*(f("f0Pct")-f("r0Pct")))
	case "hjm_constant_vol_drift":
		return ref2(f("sigmaPct") * f("sigmaPct") * f("T") / 100)
	case "hjm_bond_vol":
		return ref2(f("sigmaPct") * f("T"))
	case "hjm_linear_vol_drift":
		return ref2(f("aPct") * f("aPct") * math.Pow(f("T"), 3) / 200)
	case "exo_barrier_hit_prob":
		sig := f("sigmaPct") / 100
		return ref2(100 * 2 * refN(-math.Log(f("B")/f("S0"))/(sig*math.Sqrt(f("T")))))
	case "exo_barrier_out_payoff":
		if f("ST") <= f("B") {
			return ref2(0)
		}
		return ref2(refMax(f("ST")-f("K"), 0))
	case "exo_lookback_call_payoff":
		return ref2(f("ST") - f("Smin"))
	case "asian_arithmetic_avg":
		return ref2((f("P1") + f("P2") + f("P3") + f("P4")) / 4)
	case "asian_geometric_avg":
		return ref2(math.Pow(f("P1")*f("P2")*f("P3"), 1.0/3.0))
	case "asian_geo_avg_vol":
		n := f("n")
		factor := math.Sqrt((n + 1) * (2*n + 1) / (6 * n * n))
		return ref2(f("sigmaPct") * math.Sqrt(f("T")) * factor)
	case "dupire_local_vol":
		return ref2(100 * math.Sqrt(2*f("dCdT")/(f("K")*f("K")*f("gammaK"))))
	case "dupire_smile_slope":
		return ref4(2 * f("b") * f("k"))
	case "dupire_risk_neutral_density":
		return ref4(math.Exp(f("rPct")/100*f("T")) * f("gammaK"))
	case "heston_expected_variance":
		return ref4(f("theta") + (f("v0")-f("theta"))*math.Exp(-f("kappa")*f("t")))
	case "heston_feller_ratio":
		return ref2(2 * f("kappa") * f("theta") / (f("xi") * f("xi")))
	case "heston_covariance":
		return ref4(f("rho") * f("xi") * f("v0"))
	case "merton_distance_default":
		sig := f("sigmaPct") / 100
		dd := (math.Log(f("V")/f("D")) + (f("muPct")/100-0.5*sig*sig)*f("T")) / (sig * math.Sqrt(f("T")))
		return ref2(dd)
	case "merton_equity_value":
		v, d, r, sig, tt := f("V"), f("D"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d1 := (math.Log(v/d) + (r+0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		d2 := d1 - sig*math.Sqrt(tt)
		return ref2(v*refN(d1) - d*math.Exp(-r*tt)*refN(d2))
	case "merton_default_prob":
		v, d, r, sig, tt := f("V"), f("D"), f("rPct")/100, f("sigmaPct")/100, f("T")
		d2 := (math.Log(v/d) + (r-0.5*sig*sig)*tt) / (sig * math.Sqrt(tt))
		return ref2(100 * refN(-d2))
	case "credit_survival_prob":
		return ref2(100 * math.Exp(-f("lambdaPct")/100*f("t")))
	case "credit_cds_spread":
		return ref2(f("lambdaPct") * (100 - f("recoveryPct")) / 100)
	case "credit_expected_loss_pv":
		lam, rec, r, tt := f("lambdaPct")/100, f("recoveryPct")/100, f("rPct")/100, f("T")
		return ref2(f("N") * (1 - rec) * lam / (r + lam) * (1 - math.Exp(-(r+lam)*tt)))
	case "mc_standard_error":
		return ref4(f("sampleStd") / math.Sqrt(f("n")))
	case "mc_antithetic_variance":
		return ref2(f("varSingle") * (1 + f("rhoPct")/100) / 2)
	case "mc_control_variate_beta":
		return ref2(f("covYX") / f("varX"))
	}
	t.Fatalf("unhandled kind %q", kind)
	return ""
}

var metaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true,
	"unit": true, "convention": true, "model_validity": true, "limiting_case": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)

	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)

	if len(waveIDs) != 50 {
		t.Fatalf("expected 50 financial math concepts, got %d", len(waveIDs))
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

				want := recomputeIndependent(t, p.Facts)
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != independently recomputed %q (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if metaKeys[k] {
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
		t.Fatalf("expected 150 distinct finance-specific kinds, got %d", len(seenKinds))
	}
}

func TestFinanceInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	reg.SetQualityGate(false)
	router := grader.NewRouter()

	requiredMeta := []string{"unit", "convention", "model_validity", "limiting_case"}
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 15; draw++ {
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
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				if kind == "mv_minvar_weight" || kind == "rp_marginal_contribution_pct" {
					if av < 0 || av > 100 {
						t.Fatalf("%s (%s): percentage weight %v outside [0,100]", id, kind, av)
					}
				}
				// Probability ranges for every probability family.
				if kind == "bin_risk_neutral_prob" || kind == "rn_prob_from_prices" || kind == "ftap2_unique_q" || kind == "msb_up_up_prob_pct" || kind == "exo_barrier_hit_prob" || kind == "merton_default_prob" || kind == "credit_survival_prob" {
					if av < 0 || av > 100 {
						t.Fatalf("%s (%s): probability %v outside [0,100]", id, kind, av)
					}
				}
				if kind == "rn_digital_price" {
					if av < 0 || av > 1 {
						t.Fatalf("%s (%s): digital price %v outside [0,1]", id, kind, av)
					}
				}
				if kind == "greeks_call_delta" {
					if av < 0 || av > 1 {
						t.Fatalf("%s (%s): call delta %v outside [0,1]", id, kind, av)
					}
				}
				if kind == "greeks_put_delta" {
					if av < -1 || av > 0 {
						t.Fatalf("%s (%s): put delta %v outside [-1,0]", id, kind, av)
					}
				}
				if kind == "greeks_gamma" || kind == "greeks_vega" || kind == "greeks_call_rho" {
					if av <= 0 {
						t.Fatalf("%s (%s): Greek %v must be positive", id, kind, av)
					}
				}
				if kind == "greeks_call_theta" && av >= 0 {
					t.Fatalf("%s (%s): call theta %v should be negative", id, kind, av)
				}
				if kind == "vasicek_bond_price" || kind == "fk_zero_bond_price" || kind == "fk_digital_call" {
					if av <= 0 {
						t.Fatalf("%s (%s): discount price %v must be positive", id, kind, av)
					}
				}
				if kind == "vasicek_bond_price" && (av >= 1.0001 || av <= 0) {
					t.Fatalf("%s (%s): unit bond price %v outside (0,1)", id, kind, av)
				}
				if kind == "fk_digital_call" && (av < 0 || av > 1) {
					t.Fatalf("%s (%s): digital price %v outside [0,1]", id, kind, av)
				}
				// Grader round-trip and negative rejection.
				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty input", id, kp)
				}
				wrong := fmt.Sprintf("%.2f", av+13.75)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong %q for %q", id, kp, wrong, p.Answer)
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

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 8; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "financial_math",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) q=%q a=%q ex=%q", id, kp, res.Disposition, res.Explanation, p.Question, p.Answer, p.Explanation)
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
					t.Fatalf("%s: %v", id, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d, below baseline floor %d", id, lowest, floor)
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
	emoji := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")
	doubleBS := regexp.MustCompile(`\\\\[A-Za-z]{2,}`)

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
					if emoji.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji found in %q", id, kp, field.name, field.text)
					}
					if doubleBS.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: doubled backslash in %q", id, kp, field.name, field.text)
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
						shapes := []*regexp.Regexp{proseBracedScript, proseCommand, proseEmphasis}
						if field.name == "question" {
							shapes = append(shapes, proseScript)
						}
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
