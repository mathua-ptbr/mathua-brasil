package financialmath

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func decimalChoice(lo, hi int) (float64, string) {
	// One decimal place between lo and hi tenths.
	t := limit(lo, hi)
	return float64(t) / 10.0, fmt.Sprintf("%.1f", float64(t)/10.0)
}

func decimalChoice2(lo, hi int) (float64, string) {
	// Two decimal places between lo and hi hundredths.
	t := limit(lo, hi)
	return float64(t) / 100.0, fmt.Sprintf("%.2f", float64(t)/100.0)
}

func mustFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// 11. finmath.port.return_risk

func genReturnRiskKP1(cid string, kp int) generator.Problem {
	w1Pct := limit(10, 90)
	r1Pct := limit(2, 12)
	r2Pct := limit(2, 12)
	er := (float64(w1Pct)*float64(r1Pct) + float64(100-w1Pct)*float64(r2Pct)) / 100.0
	ans := fmt2(er)
	q := fmt.Sprintf("A portfolio places %d percent of wealth in asset 1 with expected return %d percent and the rest in asset 2 with expected return %d percent. What is the portfolio expected return in percent, rounded to 2 decimal places?", w1Pct, r1Pct, r2Pct)
	ex := fmt.Sprintf("Weighted expected return gives $E[R_p] = \\frac{%d}{100}(%d)+\\frac{%d}{100}(%d) = %s$ percent.", w1Pct, r1Pct, 100-w1Pct, r2Pct, ans)
	return mkProblem(cid, "port_expected_return", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "r1Pct": itoa(r1Pct), "r2Pct": itoa(r2Pct),
	}, finMeta{"percent", "Expected portfolio return as weighted average", "Two assets with known expected returns and fully invested weights", "Weights sum to one; equal returns give the portfolio the same expected return"})
}

func genReturnRiskKP2(cid string, kp int) generator.Problem {
	w1Pct := limit(10, 90)
	s1Pct := limit(5, 30)
	s2Pct := limit(5, 30)
	rhoPct := limit(-40, 80)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	variance := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	vol := math.Sqrt(variance) * 100.0
	ans := fmt2(vol)
	q := fmt.Sprintf("A portfolio holds %d percent in asset 1 and the rest in asset 2. The asset volatilities are %d percent and %d percent and their correlation is %d percent. What is the portfolio volatility in percent, rounded to 2 decimal places?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("Portfolio variance is $w_1^2\\sigma_1^2+w_2^2\\sigma_2^2+2w_1w_2\\rho\\sigma_1\\sigma_2$, which with $w_2=%d/100$ gives volatility %s percent.", 100-w1Pct, ans)
	return mkProblem(cid, "port_volatility", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent", "Two-asset portfolio volatility from covariance matrix", "Constant weights and second moments with correlation in the valid range", "Correlation of negative one can make volatility vanish for the right weights; zero vol is the limit"})
}

func genReturnRiskKP3(cid string, kp int) generator.Problem {
	s1Pct := limit(5, 30)
	s2Pct := limit(5, 30)
	rhoPct := limit(-40, 80)
	cov := float64(rhoPct) * float64(s1Pct) * float64(s2Pct) / 100.0
	ans := fmt2(cov)
	q := fmt.Sprintf("Two assets have volatilities %d percent and %d percent and correlation %d percent. What is their covariance in percent squared, rounded to 2 decimal places?", s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("Covariance equals $\\rho\\sigma_1\\sigma_2$, so in percent-squared units $%d/100\\times %d\\times %d = %s$.", rhoPct, s1Pct, s2Pct, ans)
	return mkProblem(cid, "port_covariance", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent squared", "Covariance from volatilities and correlation", "Finite variances with correlation between minus one and one", "Zero correlation gives zero covariance; perfect correlation gives the product of volatilities"})
}

// 12. finmath.port.mean_variance

func genMeanVarianceKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(15, 25)
	s2Pct := limit(s1Pct, 30)
	rhoPct := limit(0, 50)
	s1 := float64(s1Pct)
	s2 := float64(s2Pct)
	rho := float64(rhoPct) / 100.0
	denom := s1*s1 + s2*s2 - 2.0*rho*s1*s2
	w1 := (s2*s2 - rho*s1*s2) / denom * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("Two assets have volatilities %d percent and %d percent and correlation %d percent. What weight in percent on asset 1 gives the global minimum-variance portfolio of these two assets with long-only weights, rounded to 2 decimal places?", s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("The minimum-variance weight is $w_1^* = \\frac{\\sigma_2^2-\\rho\\sigma_1\\sigma_2}{\\sigma_1^2+\\sigma_2^2-2\\rho\\sigma_1\\sigma_2} = %s$ as a decimal, so the percentage weight is %s.", fmt4((s2*s2-rho*s1*s2)/denom), ans)
	return mkProblem(cid, "mv_minvar_weight", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent", "Global minimum-variance two-asset weight", "Two risky assets with long-only bounds satisfied by the parameters", "If volatilities are equal and correlation is zero the weight is 50 percent"})
}

func genMeanVarianceKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	spread := limit(4, 10)
	muPct := rfPct + spread
	sigmaPct := limit(16, 30)
	a := limit(4, 10)
	w := (float64(spread) / 100.0) / (float64(a) * math.Pow(float64(sigmaPct)/100.0, 2)) * 100.0
	ans := fmt2(w)
	q := fmt.Sprintf("A risky asset has expected return %d percent and volatility %d percent, while the risk-free rate is %d percent. An investor has mean-variance risk aversion %d. What is the optimal portfolio weight in the risky asset in percent, rounded to 2 decimal places?", muPct, sigmaPct, rfPct, a)
	ex := fmt.Sprintf("Maximizing $w(\\mu-r_f)-\\frac{1}{2}A w^2\\sigma^2$ gives $w^* = \\frac{\\mu-r_f}{A\\sigma^2} = \\frac{%d/100}{%d\\times(%d/100)^2} = %s$ as a decimal, which equals %s percent.", spread, a, sigmaPct, fmt4(w/100.0), ans)
	return mkProblem(cid, "mv_optimal_weight_cra", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Unconstrained mean-variance optimal risky weight", "Quadratic utility with known expected excess return and variance", "Zero excess return gives zero weight; higher risk aversion lowers the weight"})
}

func genMeanVarianceKP3(cid string, kp int) generator.Problem {
	wPct := limit(20, 80)
	rfPct := limit(1, 4)
	spread := limit(4, 12)
	muPct := rfPct + spread
	sigmaPct := limit(10, 30)
	a := limit(2, 10)
	w := float64(wPct) / 100.0
	utilPct := w*float64(muPct) + (1.0-w)*float64(rfPct) - 0.5*float64(a)*w*w*float64(sigmaPct)*float64(sigmaPct)/100.0
	ans := fmt2(utilPct)
	q := fmt.Sprintf("A portfolio places %d percent in a risky asset with expected return %d percent and volatility %d percent and the rest in a risk-free asset yielding %d percent. With mean-variance risk aversion %d, what is the certainty-equivalent utility in percent, rounded to 2 decimal places?", wPct, muPct, sigmaPct, rfPct, a)
	ex := fmt.Sprintf("The objective $w\\mu+(1-w)r_f-\\frac{1}{2}Aw^2\\sigma^2$ evaluated in percent units gives $%s$ percent.", ans)
	return mkProblem(cid, "mv_utility", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "muPct": itoa(muPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Mean-variance certainty-equivalent objective", "Single risky asset plus risk-free asset with quadratic utility", "At the optimal weight the utility is maximized; at zero risky weight it equals the risk-free rate"})
}

// 13. finmath.port.efficient_frontier

func genEfficientFrontierKP1(cid string, kp int) generator.Problem {
	wPct := limit(20, 90)
	rfPct := limit(1, 4)
	muPct := rfPct + limit(4, 12)
	er := float64(rfPct) + float64(wPct)/100.0*float64(muPct-rfPct)
	ans := fmt2(er)
	q := fmt.Sprintf("A capital allocation line combines a risk-free asset yielding %d percent with a tangency portfolio expected to return %d percent. If an investor places %d percent of wealth in the tangency portfolio, what is the portfolio expected return in percent, rounded to 2 decimal places?", rfPct, muPct, wPct)
	ex := fmt.Sprintf("Along the capital allocation line $E[R] = r_f + w(\\mu-r_f) = %d + \\frac{%d}{100}(%d-%d) = %s$ percent.", rfPct, wPct, muPct, rfPct, ans)
	return mkProblem(cid, "ef_cal_return", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "rfPct": itoa(rfPct), "muPct": itoa(muPct),
	}, finMeta{"percent", "Two-fund separation along the capital allocation line", "Risk-free rate below tangency expected return with weights between zero and one", "Full allocation to the risk-free asset gives the risk-free rate; full allocation to tangency gives its expected return"})
}

func genEfficientFrontierKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	muPct := rfPct + limit(5, 12)
	targetPct := limit(rfPct+1, muPct-1)
	y := float64(targetPct-rfPct) / float64(muPct-rfPct) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("A risk-free asset yields %d percent and a tangency portfolio has expected return %d percent. What percentage of wealth must be allocated to the tangency portfolio to achieve a target expected return of %d percent, rounded to 2 decimal places?", rfPct, muPct, targetPct)
	ex := fmt.Sprintf("Two-fund separation requires $r_f + y(\\mu-r_f) = R$, so $y = \\frac{%d-%d}{%d-%d} = %s$ as a decimal, which equals %s percent.", targetPct, rfPct, muPct, rfPct, fmt4(float64(targetPct-rfPct)/float64(muPct-rfPct)), ans)
	return mkProblem(cid, "ef_two_fund_weight", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "muPct": itoa(muPct), "targetPct": itoa(targetPct),
	}, finMeta{"percent", "Two-fund separation weight for a target expected return", "Target lies between the risk-free rate and the tangency return", "Target equal to the risk-free rate gives zero weight; equal to tangency gives 100 percent"})
}

func genEfficientFrontierKP3(cid string, kp int) generator.Problem {
	yPct := limit(20, 90)
	sigmaPct := limit(8, 30)
	vol := float64(yPct) / 100.0 * float64(sigmaPct)
	ans := fmt2(vol)
	q := fmt.Sprintf("A tangency portfolio has volatility %d percent and the risk-free asset has zero volatility. If an investor allocates %d percent of wealth to the tangency portfolio, what is the portfolio volatility in percent, rounded to 2 decimal places?", sigmaPct, yPct)
	ex := fmt.Sprintf("With zero risk-free volatility the capital allocation line volatility is $\\sigma_p = y\\sigma_t = \\frac{%d}{100}\\times %d = %s$ percent.", yPct, sigmaPct, ans)
	return mkProblem(cid, "ef_cal_volatility", kp, q, ans, ex, map[string]string{
		"yPct": itoa(yPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"percent", "Two-fund portfolio volatility on the capital allocation line", "Risk-free asset has zero volatility and no borrowing constraint changes the formula", "Zero allocation gives zero volatility; 100 percent allocation gives tangency volatility"})
}

// 14. finmath.port.capm

func genCAPMKP1(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	rmPct := rfPct + limit(4, 10)
	beta, betaStr := decimalChoice(5, 16)
	er := float64(rfPct) + beta*float64(rmPct-rfPct)
	ans := fmt2(er)
	q := fmt.Sprintf("The risk-free rate is %d percent, the market expected return is %d percent and an asset has beta %s. According to the capital asset pricing model, what is the asset expected return in percent, rounded to 2 decimal places?", rfPct, rmPct, betaStr)
	ex := fmt.Sprintf("CAPM gives $E[R_i] = r_f + \\beta(E[R_m]-r_f) = %d + %s(%d-%d) = %s$ percent.", rfPct, betaStr, rmPct, rfPct, ans)
	return mkProblem(cid, "capm_expected_return", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "rmPct": itoa(rmPct), "beta": betaStr,
	}, finMeta{"percent", "Capital asset pricing model with a single market factor", "One-period expected returns with beta and market premium given", "Beta zero gives the risk-free rate; beta one gives the market expected return"})
}

func genCAPMKP2(cid string, kp int) generator.Problem {
	cov := limit(30, 180)
	varMkt := limit(100, 400)
	beta := float64(cov) / float64(varMkt)
	ans := fmt2(beta)
	q := fmt.Sprintf("An asset has covariance with the market of %d percent squared and the market portfolio variance is %d percent squared. What is its market beta, rounded to 2 decimal places?", cov, varMkt)
	ex := fmt.Sprintf("Market beta is $\\beta = \\frac{Cov(R_i,R_m)}{Var(R_m)} = \\frac{%d}{%d} = %s$.", cov, varMkt, ans)
	return mkProblem(cid, "capm_beta", kp, q, ans, ex, map[string]string{
		"covPct2": itoa(cov), "varMktPct2": itoa(varMkt),
	}, finMeta{"dimensionless", "Market beta as covariance divided by market variance", "Single-factor linear relation between asset and market excess returns", "Covariance equal to market variance gives beta one; zero covariance gives beta zero"})
}

func genCAPMKP3(cid string, kp int) generator.Problem {
	riPct := limit(4, 15)
	rfPct := limit(1, 4)
	rmPct := rfPct + limit(4, 10)
	beta, betaStr := decimalChoice(5, 16)
	alpha := float64(riPct) - (float64(rfPct) + beta*float64(rmPct-rfPct))
	ans := fmt2(alpha)
	q := fmt.Sprintf("An asset returned %d percent over the period. The risk-free rate was %d percent, the market return was %d percent and the asset beta is %s. What is Jensen alpha in percent, rounded to 2 decimal places?", riPct, rfPct, rmPct, betaStr)
	ex := fmt.Sprintf("CAPM predicted return is $%d+%s(%d-%d)$ percent. Jensen alpha is $%d - [%d+%s(%d-%d)] = %s$ percent.", rfPct, betaStr, rmPct, rfPct, riPct, rfPct, betaStr, rmPct, rfPct, ans)
	return mkProblem(cid, "capm_alpha", kp, q, ans, ex, map[string]string{
		"riPct": itoa(riPct), "rfPct": itoa(rfPct), "rmPct": itoa(rmPct), "beta": betaStr,
	}, finMeta{"percent", "Jensen alpha relative to the security market line", "Single-period realized return compared with CAPM required return", "Realized return equal to the CAPM prediction gives zero alpha"})
}

// 15. finmath.port.sharpe_sortino

func genSharpeSortinoKP1(cid string, kp int) generator.Problem {
	rPct := limit(4, 20)
	rfPct := limit(1, 5)
	sigmaPct := limit(5, 35)
	ratio := float64(rPct-rfPct) / float64(sigmaPct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A portfolio earned a return of %d percent with volatility %d percent. The risk-free rate is %d percent. What is its Sharpe ratio, rounded to 2 decimal places?", rPct, sigmaPct, rfPct)
	ex := fmt.Sprintf("The Sharpe ratio is $\\frac{R_p-r_f}{\\sigma_p} = \\frac{%d-%d}{%d} = %s$.", rPct, rfPct, sigmaPct, ans)
	return mkProblem(cid, "sharpe_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "Excess return per unit of total volatility", "Constant expected excess return and volatility over the measurement horizon", "Excess return equal to zero gives a zero Sharpe ratio"})
}

func genSharpeSortinoKP2(cid string, kp int) generator.Problem {
	rPct := limit(4, 20)
	rfPct := limit(1, 5)
	downsidePct := limit(4, 25)
	ratio := float64(rPct-rfPct) / float64(downsidePct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A portfolio earned %d percent while the risk-free rate is %d percent and downside deviation is %d percent. What is its Sortino ratio, rounded to 2 decimal places?", rPct, rfPct, downsidePct)
	ex := fmt.Sprintf("The Sortino ratio is $\\frac{R_p-r_f}{\\sigma_{down}} = \\frac{%d-%d}{%d} = %s$.", rPct, rfPct, downsidePct, ans)
	return mkProblem(cid, "sortino_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rfPct": itoa(rfPct), "downsidePct": itoa(downsidePct),
	}, finMeta{"dimensionless", "Excess return per unit of downside deviation", "Downside deviation measured against the target return", "Higher downside deviation lowers the ratio; zero excess return gives zero"})
}

func genSharpeSortinoKP3(cid string, kp int) generator.Problem {
	rPct := limit(4, 22)
	rbPct := limit(3, 15)
	tePct := limit(1, 12)
	ratio := float64(rPct-rbPct) / float64(tePct)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A fund returned %d percent while its benchmark returned %d percent. Tracking error was %d percent. What is the information ratio, rounded to 2 decimal places?", rPct, rbPct, tePct)
	ex := fmt.Sprintf("The information ratio is $\\frac{R_p-R_b}{TE} = \\frac{%d-%d}{%d} = %s$.", rPct, rbPct, tePct, ans)
	return mkProblem(cid, "information_ratio", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "rbPct": itoa(rbPct), "tePct": itoa(tePct),
	}, finMeta{"dimensionless", "Active return per unit of tracking error", "Benchmark-relative return and nonzero tracking error", "Active return equal to zero gives an information ratio of zero"})
}

// 16. finmath.port.apt_factors

func genAPTKP1(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	lam1Pct := limit(1, 6)
	lam2Pct := limit(1, 6)
	b1, b1Str := decimalChoice(4, 16)
	b2, b2Str := decimalChoice(4, 16)
	er := float64(rfPct) + b1*float64(lam1Pct) + b2*float64(lam2Pct)
	ans := fmt2(er)
	q := fmt.Sprintf("A two-factor arbitrage pricing model has risk-free rate %d percent, factor risk premiums %d percent and %d percent plus asset sensitivities %s and %s. What is the expected return in percent, rounded to 2 decimal places?", rfPct, lam1Pct, lam2Pct, b1Str, b2Str)
	ex := fmt.Sprintf("APT gives $E[R] = r_f + \\beta_1\\lambda_1 + \\beta_2\\lambda_2 = %d + %s\\times %d + %s\\times %d = %s$ percent.", rfPct, b1Str, lam1Pct, b2Str, lam2Pct, ans)
	return mkProblem(cid, "apt_two_factor", kp, q, ans, ex, map[string]string{
		"rfPct": itoa(rfPct), "lam1Pct": itoa(lam1Pct), "lam2Pct": itoa(lam2Pct), "beta1": b1Str, "beta2": b2Str,
	}, finMeta{"percent", "Two-factor arbitrage pricing linear model", "Well-diversified portfolio with no idiosyncratic risk premium", "Zero factor sensitivities give the risk-free rate"})
}

func genAPTKP2(cid string, kp int) generator.Problem {
	wPct := limit(20, 80)
	b1, b1Str := decimalChoice(4, 18)
	b2, b2Str := decimalChoice(4, 18)
	bp := float64(wPct)/100.0*b1 + float64(100-wPct)/100.0*b2
	ans := fmt2(bp)
	q := fmt.Sprintf("A portfolio puts %d percent of its weight in asset 1 with factor beta %s and the remaining weight in asset 2 with factor beta %s. What is the portfolio factor beta, rounded to 2 decimal places?", wPct, b1Str, b2Str)
	ex := fmt.Sprintf("Portfolio factor beta is the weighted average $\\beta_p = \\frac{%d}{100}(%s)+\\frac{%d}{100}(%s) = %s$.", wPct, b1Str, 100-wPct, b2Str, ans)
	return mkProblem(cid, "apt_portfolio_beta", kp, q, ans, ex, map[string]string{
		"wPct": itoa(wPct), "beta1": b1Str, "beta2": b2Str,
	}, finMeta{"dimensionless", "Portfolio factor exposure as weighted asset betas", "Linear factor model with constant portfolio weights", "Equal asset betas give the same portfolio beta regardless of weights"})
}

func genAPTKP3(cid string, kp int) generator.Problem {
	bA, bAStr := decimalChoice2(100, 600)
	bB, bBStr := decimalChoice2(10, 90)
	wA := -bB / (bA - bB) * 100.0
	ans := fmt2(wA)
	q := fmt.Sprintf("Asset A has factor beta %s and asset B has factor beta %s. What weight in percent on asset A creates a factor-neutral two-asset portfolio, where a negative weight denotes a short position? Round to 2 decimal places.", bAStr, bBStr)
	ex := fmt.Sprintf("Neutrality requires $w_A(%s)+(1-w_A)(%s)=0$, so $w_A = \\frac{-%s}{%s-%s} = %s$ as a decimal, which equals %s percent.", bAStr, bBStr, bBStr, bAStr, bBStr, fmt4(-bB/(bA-bB)), ans)
	return mkProblem(cid, "apt_factor_neutral_weight", kp, q, ans, ex, map[string]string{
		"betaA": bAStr, "betaB": bBStr,
	}, finMeta{"percent", "Long-short factor-neutral portfolio weight", "Two assets with distinct positive factor betas and shorting allowed", "Equal betas make exact neutrality impossible without an extra instrument"})
}

// 17. finmath.port.utility_risk_aversion

func genUtilityKP1(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	eu := p*math.Log(float64(w1)) + (1.0-p)*math.Log(float64(w2))
	ans := fmt4(eu)
	q := fmt.Sprintf("A gamble pays %d dollars with probability %d percent and %d dollars otherwise. Using natural log utility, what is expected utility, rounded to 4 decimal places?", w1, pPct, w2)
	ex := fmt.Sprintf("Expected utility is $E[\\ln W] = \\frac{%d}{100}\\ln(%d)+\\frac{%d}{100}\\ln(%d) = %s$.", pPct, w1, 100-pPct, w2, ans)
	return mkProblem(cid, "util_log_expected", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"utils", "Expected utility under logarithmic utility", "Two positive wealth outcomes with known probabilities", "Equal wealth outcomes collapse expected utility to the log of that wealth"})
}

func genUtilityKP2(cid string, kp int) generator.Problem {
	gamma, gammaStr := decimalChoice(10, 40)
	wealth := limit(20, 200)
	ara := gamma / float64(wealth)
	ans := fmt4(ara)
	q := fmt.Sprintf("An investor has constant relative risk aversion coefficient %s and current wealth %d dollars. What is the absolute risk aversion coefficient under power utility, rounded to 4 decimal places?", gammaStr, wealth)
	ex := fmt.Sprintf("For power utility $A(w) = -u''(w)/u'(w) = \\gamma/w = %s/%d = %s$.", gammaStr, wealth, ans)
	return mkProblem(cid, "util_ara_crra", kp, q, ans, ex, map[string]string{
		"gamma": gammaStr, "wealth": itoa(wealth),
	}, finMeta{"1/USD", "Arrow-Pratt absolute risk aversion for CRRA utility", "Power utility with positive relative risk aversion and positive wealth", "Higher wealth lowers absolute risk aversion while relative risk aversion stays constant"})
}

func genUtilityKP3(cid string, kp int) generator.Problem {
	gamma, gammaStr := decimalChoice(10, 40)
	wealth := limit(50, 500)
	sigma := limit(5, 40)
	ara := gamma / float64(wealth)
	premium := 0.5 * ara * float64(sigma*sigma)
	ans := fmt2(premium)
	q := fmt.Sprintf("An investor has relative risk aversion %s and wealth %d dollars. For a small zero-mean gamble with standard deviation %d dollars, what is the Arrow-Pratt risk premium in dollars, rounded to 2 decimal places?", gammaStr, wealth, sigma)
	ex := fmt.Sprintf("Absolute risk aversion is $A = %s/%d$. The second-order risk premium is $\\pi \\approx \\frac{1}{2}A\\sigma^2 = \\frac{1}{2}\\times %s\\times %d^2 = %s$ dollars.", gammaStr, wealth, fmt4(ara), sigma, ans)
	return mkProblem(cid, "util_risk_premium", kp, q, ans, ex, map[string]string{
		"gamma": gammaStr, "wealth": itoa(wealth), "sigma": itoa(sigma),
	}, finMeta{"USD", "Arrow-Pratt small-gamble risk premium", "Small zero-mean gamble with CRRA utility at current wealth", "Zero gamble volatility gives zero risk premium; higher wealth lowers the premium"})
}

// 18. finmath.port.certainty_equivalent

func genCertaintyKP1(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	ce := math.Pow(float64(w1), p) * math.Pow(float64(w2), 1.0-p)
	ans := fmt2(ce)
	q := fmt.Sprintf("A gamble pays %d dollars with probability %d percent and %d dollars otherwise. Under log utility, what is the certainty equivalent in dollars, rounded to 2 decimal places?", w1, pPct, w2)
	ex := fmt.Sprintf("The certainty equivalent under log utility is $CE = \\exp(\\frac{%d}{100}\\ln %d + \\frac{%d}{100}\\ln %d) = %d^{%d/100}\\,%d^{%d/100} = %s$ dollars.", pPct, w1, 100-pPct, w2, w1, pPct, w2, 100-pPct, ans)
	return mkProblem(cid, "ce_log", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"USD", "Certainty equivalent under log utility", "Two positive deterministic wealth outcomes with known probabilities", "Equal outcomes give certainty equivalent equal to that wealth; certainty equivalent lies below expected value"})
}

func genCertaintyKP2(cid string, kp int) generator.Problem {
	rfPct := limit(1, 4)
	muPct := rfPct + limit(6, 12)
	sigmaPct := limit(8, 16)
	a := limit(2, 5)
	ce := float64(muPct) - 0.5*float64(a)*float64(sigmaPct)*float64(sigmaPct)/100.0
	ans := fmt2(ce)
	q := fmt.Sprintf("A portfolio has expected return %d percent and volatility %d percent. An investor with mean-variance risk aversion %d evaluates it by certainty equivalent. What is the certainty equivalent in percent, rounded to 2 decimal places?", muPct, sigmaPct, a)
	ex := fmt.Sprintf("Mean-variance certainty equivalent is $CE = \\mu - \\frac{1}{2}A\\sigma^2 = %d - \\frac{1}{2}\\times %d\\times(%d/100)^2$, which in percent is %s percent.", muPct, a, sigmaPct, ans)
	return mkProblem(cid, "ce_mean_variance", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "A": itoa(a),
	}, finMeta{"percent", "Mean-variance certainty equivalent", "Normal or quadratic utility approximation with known mean and variance", "Zero volatility gives certainty equivalent equal to the expected return"})
}

func genCertaintyKP3(cid string, kp int) generator.Problem {
	pPct := limit(30, 70)
	w1 := limit(100, 1000)
	w2 := limit(100, 1000)
	p := float64(pPct) / 100.0
	ev := p*float64(w1) + (1.0-p)*float64(w2)
	ce := math.Pow(float64(w1), p) * math.Pow(float64(w2), 1.0-p)
	rp := ev - ce
	ans := fmt2(rp)
	q := fmt.Sprintf("A gamble pays %d dollars with probability %d percent and %d dollars otherwise. Under log utility, what is the risk premium in dollars, defined as expected value minus certainty equivalent, rounded to 2 decimal places?", w1, pPct, w2)
	ex := fmt.Sprintf("Expected value is $%d$ dollars and the log-utility certainty equivalent is $%d^{%d/100}%d^{%d/100}$ dollars. Their difference is %s dollars.", int(math.Round(ev)), w1, pPct, w2, 100-pPct, ans)
	return mkProblem(cid, "ce_risk_premium", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "w1": itoa(w1), "w2": itoa(w2),
	}, finMeta{"USD", "Risk premium as expected value minus certainty equivalent", "Concave log utility on two positive outcomes", "Equal outcomes give zero risk premium; more spread raises the premium"})
}

// 19. finmath.port.kelly_criterion

func genKellyKP1(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	fPct := f * 100.0
	ans := fmt2(fPct)
	q := fmt.Sprintf("A binary bet wins with probability %d percent and pays net odds %s to 1, losing the stake otherwise. What is the full Kelly fraction of bankroll in percent, rounded to 2 decimal places?", pPct, bStr)
	ex := fmt.Sprintf("The Kelly fraction is $f^* = \\frac{bp-(1-p)}{b} = \\frac{%s\\times %d/100-(1-%d/100)}{%s} = %s$ as a decimal, which equals %s percent.", bStr, pPct, pPct, bStr, fmt4(f), ans)
	return mkProblem(cid, "kelly_binary", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr,
	}, finMeta{"percent of bankroll", "Full Kelly stake for a binary bet with net odds b", "Independent repeated bets with known win probability and no bet-size cap", "Zero edge gives zero stake; higher odds raise the optimal fraction"})
}

func genKellyKP2(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	g := p*math.Log(1.0+b*f) + (1.0-p)*math.Log(1.0-f)
	gPct := g * 100.0
	ans := fmt2(gPct)
	q := fmt.Sprintf("A binary bet wins with probability %d percent at net odds %s to 1. At the full Kelly fraction, what is the expected logarithmic growth rate per bet in percent, rounded to 2 decimal places?", pPct, bStr)
	ex := fmt.Sprintf("With $f^* = \\frac{bp-(1-p)}{b}$, expected log growth is $p\\ln(1+bf^*)+(1-p)\\ln(1-f^*) = %s$, so the percentage growth rate is %s percent.", fmt4(g), ans)
	return mkProblem(cid, "kelly_growth_rate", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr,
	}, finMeta{"percent per bet", "Expected log growth at full Kelly stake", "Repeated independent bets with fixed odds and win probability", "At zero edge the growth rate is zero; overshooting Kelly lowers growth"})
}

func genKellyKP3(cid string, kp int) generator.Problem {
	pPct := limit(50, 75)
	bStr := pickStr([]string{"1.5", "2.0", "2.5", "3.0"})
	kPct := pickInt([]int{25, 50, 75})
	b := mustFloat(bStr)
	p := float64(pPct) / 100.0
	f := (b*p - (1.0 - p)) / b
	for f <= 0.02 {
		pPct = limit(50, 75)
		p = float64(pPct) / 100.0
		f = (b*p - (1.0 - p)) / b
	}
	stake := f * float64(kPct) / 100.0 * 100.0
	ans := fmt2(stake)
	q := fmt.Sprintf("A binary bet wins with probability %d percent at net odds %s to 1. An investor commits to a fractional Kelly strategy using %d percent of the full Kelly fraction. What percentage of bankroll is staked, rounded to 2 decimal places?", pPct, bStr, kPct)
	ex := fmt.Sprintf("Full Kelly is $f^* = \\frac{%s\\times %d/100-(1-%d/100)}{%s} = %s$. Fractional Kelly stakes $%d/100\\times f^*$, which is %s percent of bankroll.", bStr, pPct, pPct, bStr, fmt4(f), kPct, ans)
	return mkProblem(cid, "kelly_fractional_fraction", kp, q, ans, ex, map[string]string{
		"pPct": itoa(pPct), "b": bStr, "kPct": itoa(kPct),
	}, finMeta{"percent of bankroll", "Fractional Kelly stake as a proportion of full Kelly", "Constant scaling of the full Kelly fraction", "A multiplier of 100 percent recovers full Kelly; zero multiplier means no stake"})
}

// 20. finmath.port.risk_parity

func genRiskParityKP1(cid string, kp int) generator.Problem {
	w1Pct := limit(20, 80)
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	rhoPct := limit(0, 70)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	varP := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	mrc := w * (w*s1*s1 + (1-w)*rho*s1*s2)
	share := mrc / varP * 100.0
	ans := fmt2(share)
	q := fmt.Sprintf("A two-asset portfolio holds %d percent in asset 1 and the rest in asset 2. Their volatilities are %d percent and %d percent with correlation %d percent. What percentage of total portfolio variance comes from asset 1, rounded to 2 decimal places?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("The asset 1 contribution is $w_1(w_1\\sigma_1^2+w_2\\rho\\sigma_1\\sigma_2)/\\sigma_p^2$. Evaluating the covariance matrix gives a variance share of %s percent.", ans)
	return mkProblem(cid, "rp_marginal_contribution_pct", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"percent of variance", "Euler risk contribution of one asset to total variance", "Two risky assets with positive variances and valid correlation", "Asset variance shares sum to 100 percent across both assets"})
}

func genRiskParityKP2(cid string, kp int) generator.Problem {
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	for s1Pct == s2Pct {
		s2Pct = limit(8, 25)
	}
	w1 := float64(s2Pct) / float64(s1Pct+s2Pct) * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("Two uncorrelated assets have volatilities %d percent and %d percent. What weight in percent on the first asset equalizes their risk contributions, rounded to 2 decimal places?", s1Pct, s2Pct)
	ex := fmt.Sprintf("For uncorrelated assets equal risk contributions require $w_1\\sigma_1=w_2\\sigma_2$. Hence $w_1 = \\sigma_2/(\\sigma_1+\\sigma_2) = %d/(%d+%d)$, which is %s percent.", s2Pct, s1Pct, s2Pct, ans)
	return mkProblem(cid, "rp_equal_risk_weight", kp, q, ans, ex, map[string]string{
		"sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct),
	}, finMeta{"percent", "Equal-risk-contribution weight for two uncorrelated assets", "Zero correlation and positive volatilities", "Equal volatilities give a 50-50 split; higher volatility receives less weight"})
}

func genRiskParityKP3(cid string, kp int) generator.Problem {
	w1Pct := limit(20, 80)
	s1Pct := limit(8, 25)
	s2Pct := limit(8, 25)
	rhoPct := limit(0, 70)
	w := float64(w1Pct) / 100.0
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	rho := float64(rhoPct) / 100.0
	varP := w*w*s1*s1 + (1-w)*(1-w)*s2*s2 + 2*w*(1-w)*rho*s1*s2
	weighted := w*s1 + (1-w)*s2
	ratio := weighted / math.Sqrt(varP)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A two-asset portfolio holds %d percent in asset 1. The assets have volatilities %d percent and %d percent with correlation %d percent. What is the diversification ratio, weighted average volatility divided by portfolio volatility, rounded to 2 decimal places?", w1Pct, s1Pct, s2Pct, rhoPct)
	ex := fmt.Sprintf("The weighted average volatility is $w_1\\sigma_1+w_2\\sigma_2$ and portfolio volatility is the square root of $w_1^2\\sigma_1^2+w_2^2\\sigma_2^2+2w_1w_2\\rho\\sigma_1\\sigma_2$. Their ratio is %s.", ans)
	return mkProblem(cid, "rp_diversification_ratio", kp, q, ans, ex, map[string]string{
		"w1Pct": itoa(w1Pct), "sigma1Pct": itoa(s1Pct), "sigma2Pct": itoa(s2Pct), "rhoPct": itoa(rhoPct),
	}, finMeta{"ratio", "Diversification ratio as weighted volatility over portfolio volatility", "Two positive-variance assets with correlation below one", "Perfect positive correlation gives ratio one; lower correlation raises the ratio"})
}
