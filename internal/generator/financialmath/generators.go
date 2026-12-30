// Package financialmath generates concept-specific problems for all 50 concepts
// (150 knowledge-point families) in Financial Mathematics and Quantitative Finance.
// Every family computes a finance quantity with explicit units, conventions,
// model validity and limiting behavior recorded in Facts.

package financialmath

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type kpFunc func(cid string, kp int) generator.Problem

type waveGen struct {
	id    string
	label string
	kps   [3]kpFunc
}

var waveConcepts = []waveGen{
	// Subdomain 1: finmath.fixed_income
	{id: "finmath.fi.compounding", label: "Discrete and continuous compounding conventions", kps: [3]kpFunc{genCompoundingKP1, genCompoundingKP2, genCompoundingKP3}},
	{id: "finmath.fi.pv_cashflows", label: "Present value, annuities and net present value", kps: [3]kpFunc{genPVCashflowsKP1, genPVCashflowsKP2, genPVCashflowsKP3}},
	{id: "finmath.fi.bond_pricing", label: "Fixed-rate bond pricing and accrued interest", kps: [3]kpFunc{genBondPricingKP1, genBondPricingKP2, genBondPricingKP3}},
	{id: "finmath.fi.ytm", label: "Yield to maturity and internal rate of return", kps: [3]kpFunc{genYTMKP1, genYTMKP2, genYTMKP3}},
	{id: "finmath.fi.duration", label: "Macaulay and modified duration", kps: [3]kpFunc{genDurationKP1, genDurationKP2, genDurationKP3}},
	{id: "finmath.fi.convexity_immunization", label: "Bond convexity and portfolio immunization", kps: [3]kpFunc{genConvexityKP1, genConvexityKP2, genConvexityKP3}},
	{id: "finmath.fi.spot_rates", label: "Zero-coupon yield curve and bootstrapping", kps: [3]kpFunc{genSpotRatesKP1, genSpotRatesKP2, genSpotRatesKP3}},
	{id: "finmath.fi.forward_rates", label: "Implied forward rates and no-arbitrage curve", kps: [3]kpFunc{genForwardRatesKP1, genForwardRatesKP2, genForwardRatesKP3}},
	{id: "finmath.fi.interest_rate_swaps", label: "Interest rate swaps and par swap rates", kps: [3]kpFunc{genSwapsKP1, genSwapsKP2, genSwapsKP3}},
	{id: "finmath.fi.fra_futures", label: "Forward rate agreements and Eurodollar conventions", kps: [3]kpFunc{genFRAKP1, genFRAKP2, genFRAKP3}},

	// Subdomain 2: finmath.portfolio
	{id: "finmath.port.return_risk", label: "Expected return, variance and covariance of portfolios", kps: [3]kpFunc{genReturnRiskKP1, genReturnRiskKP2, genReturnRiskKP3}},
	{id: "finmath.port.mean_variance", label: "Markowitz mean-variance optimization", kps: [3]kpFunc{genMeanVarianceKP1, genMeanVarianceKP2, genMeanVarianceKP3}},
	{id: "finmath.port.efficient_frontier", label: "Efficient frontier and two-fund separation", kps: [3]kpFunc{genEfficientFrontierKP1, genEfficientFrontierKP2, genEfficientFrontierKP3}},
	{id: "finmath.port.capm", label: "Capital asset pricing model and market beta", kps: [3]kpFunc{genCAPMKP1, genCAPMKP2, genCAPMKP3}},
	{id: "finmath.port.sharpe_sortino", label: "Sharpe ratio, Sortino ratio and information ratio", kps: [3]kpFunc{genSharpeSortinoKP1, genSharpeSortinoKP2, genSharpeSortinoKP3}},
	{id: "finmath.port.apt_factors", label: "Arbitrage pricing theory and linear factor models", kps: [3]kpFunc{genAPTKP1, genAPTKP2, genAPTKP3}},
	{id: "finmath.port.utility_risk_aversion", label: "Expected utility and Arrow-Pratt risk aversion", kps: [3]kpFunc{genUtilityKP1, genUtilityKP2, genUtilityKP3}},
	{id: "finmath.port.certainty_equivalent", label: "Certainty equivalents and portfolio choice", kps: [3]kpFunc{genCertaintyKP1, genCertaintyKP2, genCertaintyKP3}},
	{id: "finmath.port.kelly_criterion", label: "Log-optimal growth and the Kelly criterion", kps: [3]kpFunc{genKellyKP1, genKellyKP2, genKellyKP3}},
	{id: "finmath.port.risk_parity", label: "Diversification, marginal risk contribution and risk parity", kps: [3]kpFunc{genRiskParityKP1, genRiskParityKP2, genRiskParityKP3}},

	// Subdomain 3: finmath.discrete_derivatives
	{id: "finmath.disc.forwards_futures", label: "Forwards, futures and cost-of-carry pricing", kps: [3]kpFunc{genForwardsFuturesKP1, genForwardsFuturesKP2, genForwardsFuturesKP3}},
	{id: "finmath.disc.options_payoffs", label: "Call and put option payoffs and combinations", kps: [3]kpFunc{genOptionsPayoffsKP1, genOptionsPayoffsKP2, genOptionsPayoffsKP3}},
	{id: "finmath.disc.put_call_parity", label: "Put-call parity and no-arbitrage bounds", kps: [3]kpFunc{genPutCallParityKP1, genPutCallParityKP2, genPutCallParityKP3}},
	{id: "finmath.disc.one_step_binomial", label: "One-step binomial replication and no-arbitrage", kps: [3]kpFunc{genOneStepBinomialKP1, genOneStepBinomialKP2, genOneStepBinomialKP3}},
	{id: "finmath.disc.risk_neutral", label: "Risk-neutral probability and martingale pricing", kps: [3]kpFunc{genRiskNeutralKP1, genRiskNeutralKP2, genRiskNeutralKP3}},
	{id: "finmath.disc.multi_step_binomial", label: "Multi-step binomial trees and backward induction", kps: [3]kpFunc{genMultiStepBinomialKP1, genMultiStepBinomialKP2, genMultiStepBinomialKP3}},
	{id: "finmath.disc.ftap_first", label: "First Fundamental Theorem of Asset Pricing", kps: [3]kpFunc{genFTAPFirstKP1, genFTAPFirstKP2, genFTAPFirstKP3}},
	{id: "finmath.disc.ftap_second", label: "Market completeness and Second Fundamental Theorem", kps: [3]kpFunc{genFTAPSecondKP1, genFTAPSecondKP2, genFTAPSecondKP3}},
	{id: "finmath.disc.american_options", label: "American options and optimal stopping on trees", kps: [3]kpFunc{genAmericanOptionsKP1, genAmericanOptionsKP2, genAmericanOptionsKP3}},
	{id: "finmath.disc.discrete_dividends", label: "Discrete dividends and early-exercise boundaries", kps: [3]kpFunc{genDiscreteDividendsKP1, genDiscreteDividendsKP2, genDiscreteDividendsKP3}},

	// Subdomain 4: finmath.black_scholes
	{id: "finmath.bs.gbm", label: "Geometric Brownian motion and lognormal returns", kps: [3]kpFunc{genGBMKP1, genGBMKP2, genGBMKP3}},
	{id: "finmath.bs.pde_derivation", label: "Black-Scholes-Merton PDE via delta hedging", kps: [3]kpFunc{genBS_PDEKP1, genBS_PDEKP2, genBS_PDEKP3}},
	{id: "finmath.bs.closed_form", label: "Black-Scholes closed-form pricing formula", kps: [3]kpFunc{genBSClosedFormKP1, genBSClosedFormKP2, genBSClosedFormKP3}},
	{id: "finmath.bs.girsanov_numeraire", label: "Girsanov theorem and change of numeraire", kps: [3]kpFunc{genGirsanovKP1, genGirsanovKP2, genGirsanovKP3}},
	{id: "finmath.bs.delta_gamma", label: "Option Greeks: Delta and Gamma", kps: [3]kpFunc{genDeltaGammaKP1, genDeltaGammaKP2, genDeltaGammaKP3}},
	{id: "finmath.bs.vega_theta_rho", label: "Option Greeks: Vega, Theta and Rho", kps: [3]kpFunc{genVegaThetaRhoKP1, genVegaThetaRhoKP2, genVegaThetaRhoKP3}},
	{id: "finmath.bs.delta_gamma_hedging", label: "Dynamic delta and delta-gamma hedging", kps: [3]kpFunc{genDeltaGammaHedgingKP1, genDeltaGammaHedgingKP2, genDeltaGammaHedgingKP3}},
	{id: "finmath.bs.implied_volatility", label: "Implied volatility and the volatility smile", kps: [3]kpFunc{genImpliedVolKP1, genImpliedVolKP2, genImpliedVolKP3}},
	{id: "finmath.bs.feynman_kac", label: "Feynman-Kac link between PDEs and expectations", kps: [3]kpFunc{genFeynmanKacKP1, genFeynmanKacKP2, genFeynmanKacKP3}},
	{id: "finmath.bs.merton_dividends", label: "Continuous dividends and Garman-Kohlhagen FX options", kps: [3]kpFunc{genMertonDividendsKP1, genMertonDividendsKP2, genMertonDividendsKP3}},

	// Subdomain 5: finmath.rates_risk
	{id: "finmath.rr.vasicek_cir", label: "Short-rate models: Vasicek and Cox-Ingersoll-Ross", kps: [3]kpFunc{genVasicekCIRKP1, genVasicekCIRKP2, genVasicekCIRKP3}},
	{id: "finmath.rr.hull_white", label: "No-arbitrage calibration and Hull-White model", kps: [3]kpFunc{genHullWhiteKP1, genHullWhiteKP2, genHullWhiteKP3}},
	{id: "finmath.rr.hjm_framework", label: "Heath-Jarrow-Morton forward-rate drift condition", kps: [3]kpFunc{genHJMKP1, genHJMKP2, genHJMKP3}},
	{id: "finmath.rr.exotics_barrier", label: "Barrier and lookback path-dependent options", kps: [3]kpFunc{genBarrierKP1, genBarrierKP2, genBarrierKP3}},
	{id: "finmath.rr.asian_options", label: "Asian arithmetic and geometric average options", kps: [3]kpFunc{genAsianKP1, genAsianKP2, genAsianKP3}},
	{id: "finmath.rr.local_vol_dupire", label: "Local volatility and Dupire's equation", kps: [3]kpFunc{genDupireKP1, genDupireKP2, genDupireKP3}},
	{id: "finmath.rr.stochastic_vol_heston", label: "Stochastic volatility and the Heston model", kps: [3]kpFunc{genHestonKP1, genHestonKP2, genHestonKP3}},
	{id: "finmath.rr.credit_merton", label: "Structural credit risk and Merton's default model", kps: [3]kpFunc{genCreditMertonKP1, genCreditMertonKP2, genCreditMertonKP3}},
	{id: "finmath.rr.credit_intensity", label: "Reduced-form intensity models and credit default swaps", kps: [3]kpFunc{genCreditIntensityKP1, genCreditIntensityKP2, genCreditIntensityKP3}},
	{id: "finmath.rr.monte_carlo_pricing", label: "Monte Carlo option pricing and variance reduction", kps: [3]kpFunc{genMonteCarloKP1, genMonteCarloKP2, genMonteCarloKP3}},
}

type finMeta struct {
	unit       string
	convention string
	validity   string
	limit      string
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return g.kps[kp-1](g.id, kp)
}

func mkProblem(cid, kind string, kp int, question, answer, explanation string, inputs map[string]string, meta finMeta) generator.Problem {
	facts := map[string]string{
		"concept":        cid,
		"kp":             strconv.Itoa(kp),
		"kind":           kind,
		"answer":         answer,
		"unit":           meta.unit,
		"convention":     meta.convention,
		"model_validity": meta.validity,
		"limiting_case":  meta.limit,
	}
	for k, v := range inputs {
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

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func pickStr(vals []string) string {
	return vals[rand.Intn(len(vals))]
}

func itoa(v int) string { return strconv.Itoa(v) }

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if r == 0 {
		return 0
	}
	return r
}

func fmt2(x float64) string { return fmt.Sprintf("%.2f", round2(x)) }

func round4(x float64) float64 {
	r := math.Round(x*10000) / 10000
	if r == 0 {
		return 0
	}
	return r
}

func fmt4(x float64) string { return fmt.Sprintf("%.4f", round4(x)) }

func normCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

func normPDF(x float64) float64 {
	return math.Exp(-0.5*x*x) / math.Sqrt(2*math.Pi)
}

func d1Value(s, k, r, sigma, t float64) float64 {
	vol := sigma * math.Sqrt(t)
	return (math.Log(s/k) + (r+0.5*sigma*sigma)*t) / vol
}

func d2Value(s, k, r, sigma, t float64) float64 {
	return d1Value(s, k, r, sigma, t) - sigma*math.Sqrt(t)
}

func d1d2(s, k, r, sigma, t float64) (float64, float64) {
	return d1Value(s, k, r, sigma, t), d2Value(s, k, r, sigma, t)
}
