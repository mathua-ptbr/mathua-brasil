package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func bsParams() (s, k int, rPct, sigmaPct, t int, rf, sigma float64) {
	s = limit(60, 140)
	k = limit(60, 140)
	rPct = limit(1, 8)
	sigmaPct = limit(15, 45)
	t = limit(1, 3)
	return s, k, rPct, sigmaPct, t, float64(rPct) / 100.0, float64(sigmaPct) / 100.0
}

// 31. finmath.bs.gbm

func genGBMKP1(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	muPct := limit(3, 12)
	t := limit(1, 5)
	er := float64(s0) * math.Exp(float64(muPct)/100.0*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("A stock trades at %d dollars and its expected continuously compounded return is %d percent per year. Under geometric Brownian motion, what is the expected stock price after %d years in dollars, rounded to 2 decimal places?", s0, muPct, t)
	ex := fmt.Sprintf("For geometric Brownian motion $E[S_T] = S_0 e^{\\mu T} = %d e^{%d/100\\times %d} = %s$ dollars.", s0, muPct, t, ans)
	return mkProblem(cid, "gbm_expected_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "muPct": itoa(muPct), "T": itoa(t),
	}, finMeta{"USD", "Geometric Brownian motion expected price under the physical drift", "Constant drift and volatility with lognormal stock price", "When T is zero the expected price equals the current price"})
}

func genGBMKP2(cid string, kp int) generator.Problem {
	muPct := limit(5, 12)
	sigmaPct := limit(10, 30)
	t := limit(1, 5)
	mean := (float64(muPct) - 0.5*float64(sigmaPct)*float64(sigmaPct)/100.0) * float64(t)
	ans := fmt2(mean)
	q := fmt.Sprintf("A geometric Brownian motion has arithmetic drift %d percent and volatility %d percent per year. What is the expected continuously compounded log return over %d years in percent, rounded to 2 decimal places?", muPct, sigmaPct, t)
	ex := fmt.Sprintf("Under geometric Brownian motion $\\ln(S_T/S_0)$ has mean $(\\mu-\\frac{1}{2}\\sigma^2)T$. In percent this is $(%d-\\frac{1}{2}\\times %d^2/100)\\times %d = %s$ percent.", muPct, sigmaPct, t, ans)
	return mkProblem(cid, "gbm_log_mean_pct", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Mean of the lognormal log return over horizon T", "Geometric Brownian motion with constant arithmetic drift and volatility", "Zero volatility makes the expected log return equal to arithmetic drift times T"})
}

func genGBMKP3(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	muPct := limit(5, 12)
	sigmaPct := limit(10, 30)
	t := limit(1, 4)
	median := float64(s0) * math.Exp((float64(muPct)/100.0-0.5*math.Pow(float64(sigmaPct)/100.0, 2))*float64(t))
	ans := fmt2(median)
	q := fmt.Sprintf("A stock trades at %d dollars. Under geometric Brownian motion with drift %d percent and volatility %d percent per year, what is the median stock price after %d years in dollars, rounded to 2 decimal places?", s0, muPct, sigmaPct, t)
	ex := fmt.Sprintf("The median of a lognormal price is $S_0 e^{(\\mu-\\frac{1}{2}\\sigma^2)T} = %d e^{(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d} = %s$ dollars.", s0, muPct, sigmaPct, t, ans)
	return mkProblem(cid, "gbm_median_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Median lognormal price under geometric Brownian motion", "Constant drift and volatility over the horizon", "Zero volatility makes the median equal the deterministic exponential path"})
}

// 32. finmath.bs.pde_derivation

func genBS_PDEKP1(cid string, kp int) generator.Problem {
	contracts := limit(1, 50)
	delta, deltaStr := decimalChoice(3, 8)
	shares := float64(contracts) * 100.0 * delta
	ans := fmt2(shares)
	q := fmt.Sprintf("A short position in %d call option contracts, each covering 100 shares, has option delta %s per share. How many shares must be purchased to delta-hedge the position, rounded to 2 decimal places?", contracts, deltaStr)
	ex := fmt.Sprintf("Each contract needs $100\\Delta$ shares, so the hedge is $%d\\times 100\\times %s = %s$ shares.", contracts, deltaStr, ans)
	return mkProblem(cid, "bspde_hedge_shares", kp, q, ans, ex, map[string]string{
		"N": itoa(contracts), "delta": deltaStr,
	}, finMeta{"shares", "Delta-hedge share count with 100-share option contracts", "Continuous rebalancing and a linear option delta at the current price", "A delta of one requires one share per option share; delta hedging removes first-order price risk"})
}

func genBS_PDEKP2(cid string, kp int) generator.Problem {
	v := limit(50, 150)
	delta, deltaStr := decimalChoice(3, 8)
	s := limit(50, 150)
	rPct := limit(1, 8)
	carry := float64(rPct) / 100.0 * (float64(v) - delta*float64(s))
	ans := fmt2(carry)
	q := fmt.Sprintf("An option has value %d dollars, delta %s and the underlying stock trades at %d dollars. The annual risk-free rate is %d percent. In the Black-Scholes PDE, theta plus one half sigma squared S squared gamma equals r times V minus delta times S; what is this carry term in dollars, rounded to 2 decimal places?", v, deltaStr, s, rPct)
	ex := fmt.Sprintf("The carry term is $r(V-\\Delta S) = %d/100\\times(%d-%s\\times %d) = %s$ dollars.", rPct, v, deltaStr, s, ans)
	return mkProblem(cid, "bspde_carry_term", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "delta": deltaStr, "S": itoa(s), "rPct": itoa(rPct),
	}, finMeta{"USD per year", "Financing carry term in the Black-Scholes PDE", "Self-financing delta-hedged portfolio under constant rate", "At zero rate the carry term vanishes; a hedge funded by selling stock changes sign"})
}

func genBS_PDEKP3(cid string, kp int) generator.Problem {
	sigmaPct := limit(15, 45)
	s := limit(50, 150)
	gammaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04"})
	sigma := float64(sigmaPct) / 100.0
	gamma := mustFloat(gammaStr)
	term := 0.5 * sigma * sigma * float64(s*s) * gamma
	ans := fmt2(term)
	q := fmt.Sprintf("A stock trades at %d dollars with volatility %d percent. An option has gamma %s. What is the convexity term one half sigma squared S squared gamma in the Black-Scholes PDE, in dollars per year rounded to 2 decimal places?", s, sigmaPct, gammaStr)
	ex := fmt.Sprintf("The convexity term is $\\frac{1}{2}\\sigma^2 S^2 \\Gamma = \\frac{1}{2}(%d/100)^2\\times %d^2\\times %s = %s$ dollars per year.", sigmaPct, s, gammaStr, ans)
	return mkProblem(cid, "bspde_convexity_term", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "S": itoa(s), "gamma": gammaStr,
	}, finMeta{"USD per year", "Gamma convexity term in the Black-Scholes PDE", "Constant volatility and positive option gamma", "At zero gamma the convexity term vanishes; higher volatility or gamma increases it"})
}

// 33. finmath.bs.closed_form

func genBSClosedFormKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	c := float64(s)*normCDF(d1) - float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(c)
	q := fmt.Sprintf("A non-dividend-paying stock trades at %d dollars. A European call has strike %d dollars and %d years to expiry. The risk-free rate is %d percent and volatility is %d percent. What is the Black-Scholes call price in dollars, rounded to 2 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("With $d_1 = \\frac{\\ln(S/K)+(r+\\frac{1}{2}\\sigma^2)T}{\\sigma\\sqrt{T}} = %s$ and $d_2 = d_1-\\sigma\\sqrt{T} = %s$, the call price is $S N(d_1)-K e^{-rT}N(d_2) = %s$ dollars.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "bs_call_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Black-Scholes-Merton European call price", "Constant rate and volatility with lognormal underlying and no dividends", "As volatility approaches zero the price approaches the discounted intrinsic value"})
}

func genBSClosedFormKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	p := float64(k)*math.Exp(-r*float64(t))*normCDF(-d2) - float64(s)*normCDF(-d1)
	ans := fmt2(p)
	q := fmt.Sprintf("A non-dividend-paying stock trades at %d dollars. A European put has strike %d dollars and %d years to expiry. The risk-free rate is %d percent and volatility is %d percent. What is the Black-Scholes put price in dollars, rounded to 2 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Computing $d_1=%s$ and $d_2=%s$, put-call symmetry gives $P = K e^{-rT}N(-d_2)-S N(-d_1) = %s$ dollars.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "bs_put_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Black-Scholes-Merton European put price", "Constant rate and volatility with lognormal underlying and no dividends", "As volatility approaches zero the put price approaches discounted intrinsic value"})
}

func genBSClosedFormKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	ans := fmt4(d1)
	q := fmt.Sprintf("A stock trades at %d dollars and a European option has strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is the Black-Scholes parameter d1, rounded to 4 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("$d_1 = \\frac{\\ln(%d/%d)+(%d/100+\\frac{1}{2}(%d/100)^2)\\times %d}{%d/100\\times\\sqrt{%d}} = %s$.", s, k, rPct, sigmaPct, t, sigmaPct, t, ans)
	return mkProblem(cid, "bs_d1", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"dimensionless", "Black-Scholes d1 moneyness parameter", "Constant rate and volatility with positive time to expiry", "At-the-money with zero rate gives d1 approximately half volatility times square root of T"})
}

// 34. finmath.bs.girsanov_numeraire

func genGirsanovKP1(cid string, kp int) generator.Problem {
	muPct := limit(6, 15)
	rPct := limit(1, 4)
	sigmaPct := limit(10, 35)
	lambda := float64(muPct-rPct) / float64(sigmaPct)
	ans := fmt2(lambda)
	q := fmt.Sprintf("A stock has expected return %d percent, volatility %d percent and the risk-free rate is %d percent. Under Girsanov's theorem, what is the market price of risk ratio (mu minus r) over sigma, rounded to 2 decimal places?", muPct, sigmaPct, rPct)
	ex := fmt.Sprintf("The market price of risk is $\\lambda = \\frac{\\mu-r}{\\sigma} = \\frac{(%d-%d)/100}{%d/100} = %s$.", muPct, rPct, sigmaPct, ans)
	return mkProblem(cid, "girsanov_market_price_risk", kp, q, ans, ex, map[string]string{
		"muPct": itoa(muPct), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "Girsanov market price of risk", "Constant drift, volatility and rate in the Black-Scholes model", "When expected return equals the risk-free rate the market price of risk is zero"})
}

func genGirsanovKP2(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	rPct := limit(1, 8)
	qPct := limit(0, 4)
	t := limit(1, 5)
	er := float64(s0) * math.Exp(float64(rPct-qPct)/100.0*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("A stock trading at %d dollars pays a continuous dividend yield of %d percent. The continuously compounded risk-free rate is %d percent. Under the risk-neutral measure, what is the expected stock price after %d years in dollars, rounded to 2 decimal places?", s0, qPct, rPct, t)
	ex := fmt.Sprintf("Under the risk-neutral measure the drift with dividend yield is $r-q$, so $E^Q[S_T] = S_0 e^{(r-q)T} = %d e^{(%d-%d)/100\\times %d} = %s$ dollars.", s0, rPct, qPct, t, ans)
	return mkProblem(cid, "girsanov_rn_expected_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "qPct": itoa(qPct), "T": itoa(t),
	}, finMeta{"USD", "Risk-neutral expected stock price with dividend yield", "Change of measure to the money-market numeraire", "When the rate equals the dividend yield the expected price stays at spot"})
}

func genGirsanovKP3(cid string, kp int) generator.Problem {
	lambda, lambdaStr := decimalChoice(1, 8)
	wt := limit(-2, 2)
	t := limit(1, 3)
	zeta := math.Exp(-lambda*float64(wt) - 0.5*lambda*lambda*float64(t))
	ans := fmt4(zeta)
	q := fmt.Sprintf("A Brownian motion has terminal value %d over %d years and the market price of risk is %s. What is the Radon-Nikodym density exp(-lambda W minus one half lambda squared T), where W is the terminal Brownian value, rounded to 4 decimal places?", wt, t, lambdaStr)
	ex := fmt.Sprintf("The exponential martingale density is $\\zeta_T = e^{-\\lambda W_T-\\frac{1}{2}\\lambda^2 T} = e^{-%s\\times %d-\\frac{1}{2}\\times %s^2\\times %d} = %s$.", lambdaStr, wt, lambdaStr, t, ans)
	return mkProblem(cid, "girsanov_rn_density", kp, q, ans, ex, map[string]string{
		"lambda": lambdaStr, "WT": itoa(wt), "T": itoa(t),
	}, finMeta{"density", "Girsanov Radon-Nikodym density at horizon T", "Constant market price of risk with a one-dimensional Brownian motion", "When the market price of risk is zero the density is identically one"})
}

// 35. finmath.bs.delta_gamma

func genDeltaGammaKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	delta := normCDF(d1)
	ans := fmt4(delta)
	q := fmt.Sprintf("A European call is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes delta, rounded to 4 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("The call delta is $\\Delta = N(d_1)$ where $d_1=%s$, giving delta %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_call_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"shares per option", "Black-Scholes European call delta", "Constant rate and volatility with no dividends", "Deep in-the-money calls approach delta one; deep out-of-the-money calls approach zero"})
}

func genDeltaGammaKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	gamma := normPDF(d1) / (float64(s) * sigma * math.Sqrt(float64(t)))
	ans := fmt4(gamma)
	q := fmt.Sprintf("A European call is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes gamma, rounded to 4 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Gamma is $\\Gamma = N'(d_1)/(S\\sigma\\sqrt{T})$ with $d_1=%s$, giving gamma %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_gamma", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"1/USD", "Black-Scholes European call gamma", "Constant rate and volatility with positive time to expiry", "Gamma is largest near the money and decays as expiry approaches"})
}

func genDeltaGammaKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	delta := normCDF(d1) - 1.0
	ans := fmt4(delta)
	q := fmt.Sprintf("A European put is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes delta, rounded to 4 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Put delta equals call delta minus one: $\\Delta_p = N(d_1)-1$ with $d_1=%s$, giving %s.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_put_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"shares per option", "Black-Scholes European put delta", "Constant rate and volatility with no dividends", "Put delta lies between minus one and zero and equals call delta minus one"})
}

// 36. finmath.bs.vega_theta_rho

func genVegaThetaRhoKP1(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1 := d1Value(float64(s), float64(k), r, sigma, float64(t))
	vega := float64(s) * normPDF(d1) * math.Sqrt(float64(t))
	ans := fmt2(vega)
	q := fmt.Sprintf("A European call is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes vega per unit volatility in dollars, rounded to 2 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Vega is $\\nu = S N'(d_1)\\sqrt{T}$ with $d_1=%s$, giving %s dollars per unit of volatility.", fmt4(d1), ans)
	return mkProblem(cid, "greeks_vega", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD per unit volatility", "Black-Scholes European call vega", "Constant rate and volatility with no dividends", "Vega peaks near the money and increases with time to expiry"})
}

func genVegaThetaRhoKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d1, d2 := d1d2(float64(s), float64(k), r, sigma, float64(t))
	theta := -float64(s)*normPDF(d1)*sigma/(2.0*math.Sqrt(float64(t))) - r*float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(theta)
	q := fmt.Sprintf("A European call is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes theta per year in dollars, rounded to 2 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Call theta is $-\\frac{S N'(d_1)\\sigma}{2\\sqrt{T}}-rK e^{-rT}N(d_2)$ with $d_1=%s$ and $d_2=%s$, giving %s dollars per year.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "greeks_call_theta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD per year", "Black-Scholes European call theta", "Constant rate and volatility with no dividends", "Theta is typically negative for a long call and grows more negative near expiry"})
}

func genVegaThetaRhoKP3(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d2 := d2Value(float64(s), float64(k), r, sigma, float64(t))
	rho := float64(k) * float64(t) * math.Exp(-r*float64(t)) * normCDF(d2)
	ans := fmt2(rho)
	q := fmt.Sprintf("A European call is written on a stock trading at %d dollars with strike %d dollars, %d years to expiry, risk-free rate %d percent and volatility %d percent. What is its Black-Scholes rho per unit rate in dollars, rounded to 2 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Call rho is $\\rho = K T e^{-rT}N(d_2)$ with $d_2=%s$, giving %s dollars per unit rate.", fmt4(d2), ans)
	return mkProblem(cid, "greeks_call_rho", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD per unit rate", "Black-Scholes European call rho", "Constant rate and volatility with no dividends", "Call rho is positive and increases with time to expiry and strike"})
}

// 37. finmath.bs.delta_gamma_hedging

func genDeltaGammaHedgingKP1(cid string, kp int) generator.Problem {
	gh := pickInt([]int{20, 25, 40, 50})
	mult := limit(1, 10)
	gp := gh * mult
	dp := limit(20, 200)
	dh := limit(10, 60)
	contracts := -gp / gh
	shares := -(dp + contracts*dh)
	ans := fmt2(float64(shares))
	q := fmt.Sprintf("A portfolio has delta %d shares and gamma %d. A hedge option has delta %d shares per contract and gamma %d per contract. After choosing option contracts to make portfolio gamma zero, how many shares of the underlying stock must be traded to complete the delta-gamma hedge, rounded to 2 decimal places?", dp, gp, dh, gh)
	ex := fmt.Sprintf("Gamma neutrality requires $%d+n\\times %d=0$, so $n=%d$ contracts. The remaining delta is $%d+(%d)\\times %d = %d$ shares, so the stock trade is $-%d = %s$ shares.", gp, gh, contracts, dp, contracts, dh, dp+contracts*dh, dp+contracts*dh, ans)
	return mkProblem(cid, "dgh_shares_after_gamma_hedge", kp, q, ans, ex, map[string]string{
		"Dp": itoa(dp), "Gp": itoa(gp), "Dh": itoa(dh), "Gh": itoa(gh),
	}, finMeta{"shares", "Delta-gamma hedge stock trade after gamma-neutral option position", "Portfolio Greeks known and hedge option gamma nonzero", "If the gamma-hedged position already has zero delta the stock trade is zero"})
}

func genDeltaGammaHedgingKP2(cid string, kp int) generator.Problem {
	gp := limit(100, 2000)
	gh := limit(20, 200)
	contracts := -float64(gp) / float64(gh)
	ans := fmt2(contracts)
	q := fmt.Sprintf("A portfolio has gamma %d and one hedge option contract has gamma %d. How many option contracts, with a negative value denoting a short position, make the total gamma zero? Round to 2 decimal places.", gp, gh)
	ex := fmt.Sprintf("Gamma neutrality requires $n = -G_p/G_h = -%d/%d = %s$ contracts.", gp, gh, ans)
	return mkProblem(cid, "dgh_gamma_contracts", kp, q, ans, ex, map[string]string{
		"Gp": itoa(gp), "Gh": itoa(gh),
	}, finMeta{"contracts", "Gamma-neutral option contract count", "Single hedge option with positive gamma per contract", "A portfolio gamma of zero requires zero hedge contracts"})
}

func genDeltaGammaHedgingKP3(cid string, kp int) generator.Problem {
	dp := limit(50, 250)
	n := limit(1, 20)
	delta, deltaStr := decimalChoice(2, 8)
	net := float64(dp) - float64(n)*100.0*delta
	ans := fmt2(net)
	q := fmt.Sprintf("A portfolio has delta %d shares. An investor writes %d call option contracts, each covering 100 shares with delta %s per share. What is the portfolio net delta in shares after the short call position, rounded to 2 decimal places?", dp, n, deltaStr)
	ex := fmt.Sprintf("Each short call contract contributes $-100\\Delta$ shares of delta. Net delta is $%d-%d\\times 100\\times %s = %s$ shares.", dp, n, deltaStr, ans)
	return mkProblem(cid, "dgh_net_delta", kp, q, ans, ex, map[string]string{
		"Dp": itoa(dp), "N": itoa(n), "delta": deltaStr,
	}, finMeta{"shares", "Portfolio net delta after writing call contracts", "Linear delta approximation with 100-share contract multiplier", "Writing enough calls can turn the portfolio delta negative"})
}

// 38. finmath.bs.implied_volatility

func genImpliedVolKP1(cid string, kp int) generator.Problem {
	sigma0Pct := limit(18, 42)
	vega := limit(10, 50)
	move := limit(-15, 15)
	priceDiff := round2(float64(-vega) * (float64(move) / 10.0) / 100.0)
	sigma1 := float64(sigma0Pct) - 100.0*priceDiff/float64(vega)
	ans := fmt2(sigma1)
	q := fmt.Sprintf("A European option has an initial Black-Scholes volatility of %d percent, market price exceeds model price by %s dollars and vega is %d dollars per unit volatility. Using one Newton step sigma_new = sigma_old minus price difference over vega, what is the updated volatility in percent, rounded to 2 decimal places?", sigma0Pct, fmt2(priceDiff), vega)
	ex := fmt.Sprintf("One Newton update gives $\\sigma_{new} = %d - 100\\times\\frac{%s}{%d} = %s$ percent, because the percent volatility change is one hundred times the decimal volatility change.", sigma0Pct, fmt2(priceDiff), vega, ans)
	return mkProblem(cid, "iv_newton_step", kp, q, ans, ex, map[string]string{
		"sigma0Pct": itoa(sigma0Pct), "priceDiff": fmt2(priceDiff), "vega": itoa(vega),
	}, finMeta{"percent", "One Newton-Raphson step toward implied volatility", "Local linear vega approximation around the current volatility", "Zero price difference leaves the volatility unchanged; convergence is quadratic near the root"})
}

func genImpliedVolKP2(cid string, kp int) generator.Problem {
	putVol := limit(15, 45)
	callVol := limit(10, 40)
	skew := float64(putVol - callVol)
	ans := fmt2(skew)
	q := fmt.Sprintf("For a given expiry the 25-delta put implied volatility is %d percent and the 25-delta call implied volatility is %d percent. What is the volatility skew defined as put volatility minus call volatility in percentage points, rounded to 2 decimal places?", putVol, callVol)
	ex := fmt.Sprintf("The skew is $\\sigma_{put}-\\sigma_{call} = %d-%d = %s$ percentage points.", putVol, callVol, ans)
	return mkProblem(cid, "iv_smile_skew", kp, q, ans, ex, map[string]string{
		"volPutPct": itoa(putVol), "volCallPct": itoa(callVol),
	}, finMeta{"percentage points", "Volatility skew as put minus call implied volatility", "Same expiry and delta convention for both option quotes", "A symmetric smile has zero skew; higher put volatility gives positive skew"})
}

func genImpliedVolKP3(cid string, kp int) generator.Problem {
	putVol := limit(15, 45)
	atmVol := limit(12, 40)
	callVol := limit(15, 45)
	butterfly := 0.5*float64(putVol+callVol) - float64(atmVol)
	ans := fmt2(butterfly)
	q := fmt.Sprintf("The 25-delta put implied volatility is %d percent, the at-the-money implied volatility is %d percent and the 25-delta call implied volatility is %d percent. What is the butterfly spread defined as the average of wing volatilities minus at-the-money volatility in percentage points, rounded to 2 decimal places?", putVol, atmVol, callVol)
	ex := fmt.Sprintf("The butterfly is $\\frac{\\sigma_{put}+\\sigma_{call}}{2}-\\sigma_{atm} = \\frac{%d+%d}{2}-%d = %s$ percentage points.", putVol, callVol, atmVol, ans)
	return mkProblem(cid, "iv_smile_butterfly", kp, q, ans, ex, map[string]string{
		"volPutPct": itoa(putVol), "volATMPct": itoa(atmVol), "volCallPct": itoa(callVol),
	}, finMeta{"percentage points", "Volatility smile butterfly convexity measure", "Implied volatilities quoted at matching expiry and wing deltas", "Wing volatility equal to at-the-money volatility gives zero butterfly"})
}

// 39. finmath.bs.feynman_kac

func genFeynmanKacKP1(cid string, kp int) generator.Problem {
	rPct := limit(1, 10)
	t := limit(1, 10)
	price := 100.0 * math.Exp(-float64(rPct)/100.0*float64(t))
	ans := fmt2(price)
	q := fmt.Sprintf("A default-free zero-coupon bond pays 100 dollars in %d years. The continuously compounded risk-free rate is %d percent. By the Feynman-Kac representation of the bond PDE, what is the bond price today in dollars, rounded to 2 decimal places?", t, rPct)
	ex := fmt.Sprintf("The bond price is the discounted terminal payoff $P(0,T) = E^Q[e^{-rT}\\times 100] = 100e^{-%d/100\\times %d} = %s$ dollars.", rPct, t, ans)
	return mkProblem(cid, "fk_zero_bond_price", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Zero-coupon bond price as a Feynman-Kac expectation", "Constant short rate and default-free terminal payoff", "At zero rate the bond price equals face value; longer maturity lowers price"})
}

func genFeynmanKacKP2(cid string, kp int) generator.Problem {
	s, k, rPct, sigmaPct, t, r, sigma := bsParams()
	d2 := d2Value(float64(s), float64(k), r, sigma, float64(t))
	price := math.Exp(-r*float64(t)) * normCDF(d2)
	ans := fmt4(price)
	q := fmt.Sprintf("A stock trades at %d dollars. A cash-or-nothing digital call pays 1 dollar if the stock finishes above strike %d dollars after %d years. The risk-free rate is %d percent and volatility is %d percent. What is the digital call price in dollars, rounded to 4 decimal places?", s, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("The Feynman-Kac expectation of the discounted digital payoff is $e^{-rT}Q(S_T>K) = e^{-rT}N(d_2)$ with $d_2=%s$, giving %s dollars.", fmt4(d2), ans)
	return mkProblem(cid, "fk_digital_call", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Cash-or-nothing digital call via Feynman-Kac", "Risk-neutral geometric Brownian motion with constant rate and volatility", "Deep in-the-money digital approaches the discount factor; deep out-of-the-money approaches zero"})
}

func genFeynmanKacKP3(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	rPct := limit(1, 8)
	sigmaPct := limit(10, 35)
	t := limit(1, 5)
	meanLog := math.Log(float64(s0)) + (float64(rPct)/100.0-0.5*math.Pow(float64(sigmaPct)/100.0, 2))*float64(t)
	ans := fmt4(meanLog)
	q := fmt.Sprintf("A stock trades at %d dollars. Under the risk-neutral measure the continuously compounded rate is %d percent and volatility is %d percent. What is the expected log stock price after %d years, rounded to 4 decimal places?", s0, rPct, sigmaPct, t)
	ex := fmt.Sprintf("Under risk-neutral geometric Brownian motion, $E^Q[\\ln S_T] = \\ln S_0+(r-\\frac{1}{2}\\sigma^2)T = \\ln %d+(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d = %s$.", s0, rPct, sigmaPct, t, ans)
	return mkProblem(cid, "fk_expected_log_price", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"log USD", "Risk-neutral expected log price via Feynman-Kac", "Geometric Brownian motion with constant risk-neutral rate and volatility", "Zero volatility makes the expected log price equal to log spot plus rate times T"})
}

// 40. finmath.bs.merton_dividends

func mertonD1D2(s, k, r, q, sigma, t float64) (float64, float64) {
	vol := sigma * math.Sqrt(t)
	d1 := (math.Log(s/k) + (r-q+0.5*sigma*sigma)*t) / vol
	return d1, d1 - vol
}

func genMertonDividendsKP1(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	rPct := limit(1, 8)
	qPct := limit(1, 4)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	q := float64(qPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), r, q, sigma, float64(t))
	c := float64(s)*math.Exp(-q*float64(t))*normCDF(d1) - float64(k)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(c)
	qtext := fmt.Sprintf("A stock trades at %d dollars and pays a continuous dividend yield of %d percent. A European call has strike %d dollars and %d years to expiry. The risk-free rate is %d percent and volatility is %d percent. What is the Merton dividend-yield call price in dollars, rounded to 2 decimal places?", s, qPct, k, t, rPct, sigmaPct)
	ex := fmt.Sprintf("Merton's formula uses $d_1=%s$ and $d_2=%s$ with drift $r-q$, giving $C = S e^{-qT}N(d_1)-K e^{-rT}N(d_2) = %s$ dollars.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "merton_call_price", kp, qtext, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "qPct": itoa(qPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Merton European call with continuous dividend yield", "Constant rate, dividend yield and volatility with lognormal stock", "When the dividend yield equals the risk-free rate the call behaves like a call on a non-dividend asset with zero rate"})
}

func gkParams() (s, k, rdPct, rfPct, sigmaPct, t int) {
	s = limit(60, 140)
	k = limit(60, 140)
	rdPct = limit(2, 8)
	rfPct = limit(1, 5)
	sigmaPct = limit(10, 35)
	t = limit(1, 3)
	return
}

func genMertonDividendsKP2(cid string, kp int) generator.Problem {
	s, k, rdPct, rfPct, sigmaPct, t := gkParams()
	rd := float64(rdPct) / 100.0
	rf := float64(rfPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), rd, rf, sigma, float64(t))
	c := float64(s)*math.Exp(-rf*float64(t))*normCDF(d1) - float64(k)*math.Exp(-rd*float64(t))*normCDF(d2)
	ans := fmt2(c)
	q := fmt.Sprintf("The spot exchange rate is %d domestic currency units per foreign unit. A Garman-Kohlhagen call has strike %d, domestic rate %d percent, foreign rate %d percent, volatility %d percent and maturity %d years. What is the call price in domestic currency units, rounded to 2 decimal places?", s, k, rdPct, rfPct, sigmaPct, t)
	ex := fmt.Sprintf("Garman-Kohlhagen treats the foreign rate as a dividend yield: $d_1=%s$ and $d_2=%s$, so $C = S e^{-r_f T}N(d_1)-K e^{-r_d T}N(d_2) = %s$.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "gk_fx_call_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rdPct": itoa(rdPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"domestic currency", "Garman-Kohlhagen foreign exchange call price", "Constant domestic and foreign rates with lognormal exchange rate", "Equal domestic and foreign rates reduce the formula to Black-Scholes with zero dividend yield"})
}

func genMertonDividendsKP3(cid string, kp int) generator.Problem {
	s, k, rdPct, rfPct, sigmaPct, t := gkParams()
	rd := float64(rdPct) / 100.0
	rf := float64(rfPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := mertonD1D2(float64(s), float64(k), rd, rf, sigma, float64(t))
	p := float64(k)*math.Exp(-rd*float64(t))*normCDF(-d2) - float64(s)*math.Exp(-rf*float64(t))*normCDF(-d1)
	ans := fmt2(p)
	q := fmt.Sprintf("The spot exchange rate is %d domestic currency units per foreign unit. A Garman-Kohlhagen put has strike %d, domestic rate %d percent, foreign rate %d percent, volatility %d percent and maturity %d years. What is the put price in domestic currency units, rounded to 2 decimal places?", s, k, rdPct, rfPct, sigmaPct, t)
	ex := fmt.Sprintf("With $d_1=%s$ and $d_2=%s$ the foreign exchange put price is $P = K e^{-r_d T}N(-d_2)-S e^{-r_f T}N(-d_1) = %s$.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "gk_fx_put_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rdPct": itoa(rdPct), "rfPct": itoa(rfPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"domestic currency", "Garman-Kohlhagen foreign exchange put price", "Constant domestic and foreign rates with lognormal exchange rate", "A foreign exchange put satisfies put-call parity with the two risk-free bonds"})
}
