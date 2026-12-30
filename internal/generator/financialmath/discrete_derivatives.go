package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// 21. finmath.disc.forwards_futures

func genForwardsFuturesKP1(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	rPct := limit(1, 8)
	qPct := limit(0, 4)
	t := limit(1, 4)
	f := float64(s) * math.Exp(float64(rPct-qPct)/100.0*float64(t))
	ans := fmt2(f)
	q := fmt.Sprintf("A stock trades at %d dollars and pays a continuous dividend yield of %d percent. The continuously compounded risk-free rate is %d percent. What is the forward price for delivery in %d years in dollars, rounded to 2 decimal places?", s, qPct, rPct, t)
	ex := fmt.Sprintf("Cost-of-carry pricing with a continuous dividend yield gives $F = S e^{(r-q)T} = %d e^{(%d-%d)/100\\times %d} = %s$ dollars.", s, rPct, qPct, t, ans)
	return mkProblem(cid, "ff_forward_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "rPct": itoa(rPct), "qPct": itoa(qPct), "T": itoa(t),
	}, finMeta{"USD", "Continuous cost-of-carry forward pricing with dividend yield", "Frictionless market with continuous dividend yield and no storage cost", "Equal rate and dividend yield gives forward price equal to spot"})
}

func genForwardsFuturesKP2(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	c := limit(1, 20)
	rPct := limit(1, 8)
	t := limit(1, 4)
	f := (float64(s) + float64(c)) * math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(f)
	q := fmt.Sprintf("A commodity spot price is %d dollars and the present value of storage costs is %d dollars. The annual risk-free rate is %d percent with annual compounding. What is the %d-year forward price in dollars, rounded to 2 decimal places?", s, c, rPct, t)
	ex := fmt.Sprintf("The forward price is $(S+PV(C))(1+r)^T = (%d+%d)(1+%d/100)^{%d} = %s$ dollars.", s, c, rPct, t, ans)
	return mkProblem(cid, "ff_cost_of_carry_discrete", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "C": itoa(c), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Discrete annual cost-of-carry forward pricing", "Known storage cost and annual compounding over T years", "Zero storage cost and zero rate give forward price equal to spot"})
}

func genForwardsFuturesKP3(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	rPct := limit(1, 8)
	t := limit(1, 4)
	fair := float64(s) * math.Pow(1.0+float64(rPct)/100.0, float64(t))
	fObs := int(math.Round(fair)) + limit(-15, 15)
	for fObs <= 5 {
		fObs += 10
	}
	mispricing := float64(fObs) - fair
	ans := fmt2(mispricing)
	q := fmt.Sprintf("A non-dividend-paying stock trades at %d dollars and the annual risk-free rate is %d percent. A futures contract maturing in %d years trades at %d dollars. What is the signed mispricing, observed futures price minus no-arbitrage fair value, in dollars rounded to 2 decimal places?", s, rPct, t, fObs)
	ex := fmt.Sprintf("The fair futures price is $S(1+r)^T = %d(1+%d/100)^{%d} = %s$ dollars. Observed minus fair is $%d-%s = %s$ dollars.", s, rPct, t, fmt2(fair), fObs, fmt2(fair), ans)
	return mkProblem(cid, "ff_mispricing", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "rPct": itoa(rPct), "T": itoa(t), "F": itoa(fObs),
	}, finMeta{"USD", "Signed futures mispricing relative to cash-and-carry fair value", "No dividends, no transaction costs and annual discrete compounding", "Zero mispricing means no cash-and-carry arbitrage profit"})
}

// 22. finmath.disc.options_payoffs

func genOptionsPayoffsKP1(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := maxf(float64(s-k), 0)
	ans := fmt2(payoff)
	q := fmt.Sprintf("At expiry a stock trades at %d dollars and a European call option has strike %d dollars. What is the call payoff per share in dollars, rounded to 2 decimal places?", s, k)
	ex := fmt.Sprintf("The call payoff is $\\max(S_T-K,0) = \\max(%d-%d,0) = %s$ dollars.", s, k, ans)
	return mkProblem(cid, "opt_call_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD per share", "European call payoff at expiry", "Expiry payoff before premium and transaction costs", "Out-of-the-money calls pay zero; in-the-money calls pay intrinsic value"})
}

func genOptionsPayoffsKP2(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := maxf(float64(k-s), 0)
	ans := fmt2(payoff)
	q := fmt.Sprintf("At expiry a stock trades at %d dollars and a European put option has strike %d dollars. What is the put payoff per share in dollars, rounded to 2 decimal places?", s, k)
	ex := fmt.Sprintf("The put payoff is $\\max(K-S_T,0) = \\max(%d-%d,0) = %s$ dollars.", k, s, ans)
	return mkProblem(cid, "opt_put_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD per share", "European put payoff at expiry", "Expiry payoff before premium and transaction costs", "Out-of-the-money puts pay zero; in-the-money puts pay strike minus stock"})
}

func genOptionsPayoffsKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	payoff := math.Abs(float64(s - k))
	ans := fmt2(payoff)
	q := fmt.Sprintf("An investor holds a long straddle consisting of one call and one put with the same strike %d dollars. At expiry the stock trades at %d dollars. What is the total payoff per share in dollars, rounded to 2 decimal places?", k, s)
	ex := fmt.Sprintf("A long straddle pays $\\max(S_T-K,0)+\\max(K-S_T,0)=|S_T-K|=|%d-%d|=%s$ dollars.", s, k, ans)
	return mkProblem(cid, "opt_straddle_payoff", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k),
	}, finMeta{"USD per share", "Long straddle payoff at expiry", "One long call and one long put with identical strike and expiry", "At the strike the straddle pays zero; moving away in either direction raises the payoff"})
}

// 23. finmath.disc.put_call_parity

func genPutCallParityKP1(cid string, kp int) generator.Problem {
	c := limit(3, 20)
	k := limit(60, 140)
	s := limit(40, 120)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	p := float64(c) + float64(k)*df - float64(s)
	for p <= 0.5 {
		k += 15
		p = float64(c) + float64(k)*df - float64(s)
	}
	ans := fmt2(p)
	q := fmt.Sprintf("A European call with strike %d dollars trades at %d dollars. The stock price is %d dollars, the annual rate is %d percent and maturity is %d years with annual compounding. What is the no-arbitrage European put price in dollars, rounded to 2 decimal places?", k, c, s, rPct, t)
	ex := fmt.Sprintf("Put-call parity gives $p = c + K/(1+r)^T - S = %d + %d(1+%d/100)^{-%d} - %d = %s$ dollars.", c, k, rPct, t, s, ans)
	return mkProblem(cid, "pcp_put_from_call", kp, q, ans, ex, map[string]string{
		"c": itoa(c), "K": itoa(k), "S": itoa(s), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "European put-call parity with annual discrete discounting", "European options on a non-dividend-paying stock with one expiry", "At zero volatility and zero rate parity reduces to intrinsic value equality"})
}

func genPutCallParityKP2(cid string, kp int) generator.Problem {
	p := limit(3, 20)
	k := limit(60, 140)
	s := limit(40, 120)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	c := float64(p) + float64(s) - float64(k)*df
	for c <= 0.5 {
		s += 15
		c = float64(p) + float64(s) - float64(k)*df
	}
	ans := fmt2(c)
	q := fmt.Sprintf("A European put with strike %d dollars trades at %d dollars. The stock price is %d dollars, the annual rate is %d percent and maturity is %d years with annual compounding. What is the no-arbitrage European call price in dollars, rounded to 2 decimal places?", k, p, s, rPct, t)
	ex := fmt.Sprintf("Put-call parity gives $c = p + S - K/(1+r)^T = %d + %d - %d(1+%d/100)^{-%d} = %s$ dollars.", p, s, k, rPct, t, ans)
	return mkProblem(cid, "pcp_call_from_put", kp, q, ans, ex, map[string]string{
		"p": itoa(p), "K": itoa(k), "S": itoa(s), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "European call price implied by put-call parity", "European options on a non-dividend-paying stock with annual discounting", "When the discounted strike exceeds spot the call still satisfies the lower bound"})
}

func genPutCallParityKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	rPct := limit(1, 8)
	t := limit(1, 4)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	bound := maxf(float64(s)-float64(k)*df, 0)
	ans := fmt2(bound)
	q := fmt.Sprintf("A non-dividend-paying stock trades at %d dollars and a European call has strike %d dollars with %d years to expiry. The annual rate is %d percent with annual compounding. What is the no-arbitrage lower bound for the call price in dollars, rounded to 2 decimal places?", s, k, t, rPct)
	ex := fmt.Sprintf("The call lower bound is $\\max(S-K/(1+r)^T,0) = \\max(%d-%d(1+%d/100)^{-%d},0) = %s$ dollars.", s, k, rPct, t, ans)
	return mkProblem(cid, "pcp_call_lower_bound", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "No-arbitrage lower bound for a European call", "Non-dividend-paying stock and annual discrete discounting", "Deep out-of-the-money calls have lower bound zero; deep in-the-money calls trade near intrinsic value"})
}

// 24. finmath.disc.one_step_binomial

func binomParams() (rPct int, uStr, dStr string, u, d float64) {
	rPct = limit(2, 8)
	uStr = pickStr([]string{"1.20", "1.25", "1.30", "1.40", "1.50"})
	dStr = pickStr([]string{"0.70", "0.75", "0.80", "0.85", "0.90", "0.95"})
	u = mustFloat(uStr)
	d = mustFloat(dStr)
	return
}

func genOneStepBinomialKP1(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d) * 100.0
	ans := fmt2(p)
	q := fmt.Sprintf("A one-step binomial model has annual rate %d percent, up factor %s and down factor %s. What is the risk-neutral probability of the up state in percent, rounded to 2 decimal places?", rPct, uStr, dStr)
	ex := fmt.Sprintf("The risk-neutral probability satisfies $p u+(1-p)d=1+r$, so $p = \\frac{1+%d/100-%s}{%s-%s} = %s$ as a decimal, which equals %s percent.", rPct, dStr, uStr, dStr, fmt4((1.0+r-d)/(u-d)), ans)
	return mkProblem(cid, "bin_risk_neutral_prob", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"percent", "Risk-neutral probability in a one-step binomial model", "No-arbitrage bounds d < 1+r < u with constant rate", "If 1+r equals d the up probability is zero; equal to u it is 100 percent"})
}

func genOneStepBinomialKP2(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	k := limit(50, 150)
	uStr := pickStr([]string{"1.20", "1.25", "1.30", "1.40", "1.50"})
	dStr := pickStr([]string{"0.70", "0.75", "0.80", "0.85", "0.90", "0.95"})
	u := mustFloat(uStr)
	d := mustFloat(dStr)
	cu := maxf(float64(s)*u-float64(k), 0)
	cd := maxf(float64(s)*d-float64(k), 0)
	delta := (cu - cd) / (float64(s) * (u - d))
	ans := fmt4(delta)
	q := fmt.Sprintf("A stock trades at %d dollars and a one-step call has strike %d dollars. The up factor is %s and the down factor is %s. What is the replicating delta of the call, rounded to 4 decimal places?", s, k, uStr, dStr)
	ex := fmt.Sprintf("The call pays $%s$ in the up state and $%s$ in the down state. The replicating delta is $\\frac{%s-%s}{%d(%s-%s)} = %s$.", fmt2(cu), fmt2(cd), fmt2(cu), fmt2(cd), s, uStr, dStr, ans)
	return mkProblem(cid, "bin_delta", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "u": uStr, "d": dStr,
	}, finMeta{"shares per option", "One-step replicating delta for a European call", "Two-state binomial stock move with known strike", "Delta lies between zero and one; deep out-of-the-money calls have delta near zero"})
}

func genOneStepBinomialKP3(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	k := limit(50, 150)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d)
	cu := maxf(float64(s)*u-float64(k), 0)
	cd := maxf(float64(s)*d-float64(k), 0)
	c := (p*cu + (1.0-p)*cd) / (1.0 + r)
	ans := fmt2(c)
	q := fmt.Sprintf("A stock trades at %d dollars and a one-step European call has strike %d dollars. The annual rate is %d percent with up factor %s and down factor %s. What is the call price in dollars, rounded to 2 decimal places?", s, k, rPct, uStr, dStr)
	ex := fmt.Sprintf("The risk-neutral probability is $p=\\frac{1+%d/100-%s}{%s-%s}$. With payoffs $%s$ and $%s$, the price is $\\frac{p(%s)+(1-p)(%s)}{1+%d/100} = %s$ dollars.", rPct, dStr, uStr, dStr, fmt2(cu), fmt2(cd), fmt2(cu), fmt2(cd), rPct, ans)
	return mkProblem(cid, "bin_option_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "One-step risk-neutral binomial option price", "Complete two-state market with a stock and a risk-free bond", "When the option is deep out-of-the-money its price approaches zero"})
}

// 25. finmath.disc.risk_neutral

func genRiskNeutralKP1(cid string, kp int) generator.Problem {
	rPct := limit(1, 8)
	pPct := limit(20, 80)
	vu := limit(50, 150)
	vd := limit(20, 100)
	p := float64(pPct) / 100.0
	v := (p*float64(vu) + (1.0-p)*float64(vd)) / (1.0 + float64(rPct)/100.0)
	ans := fmt2(v)
	q := fmt.Sprintf("A claim pays %d dollars in one year with risk-neutral probability %d percent and %d dollars otherwise. The annual risk-free rate is %d percent. What is its price today in dollars, rounded to 2 decimal places?", vu, pPct, vd, rPct)
	ex := fmt.Sprintf("Risk-neutral pricing discounts the expected payoff: $V_0 = \\frac{%d/100\\times %d+(1-%d/100)\\times %d}{1+%d/100} = %s$ dollars.", pPct, vu, pPct, vd, rPct, ans)
	return mkProblem(cid, "rn_discounted_expectation", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "pPct": itoa(pPct), "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "Risk-neutral discounted expected payoff", "Single-period two-state claim with known risk-neutral probability", "At zero rate the price equals the risk-neutral expected payoff"})
}

func genRiskNeutralKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	g := 1.0 + float64(rPct)/100.0
	qPct := (float64(s0)*g - float64(sd)) / float64(su-sd) * 100.0
	ans := fmt2(qPct)
	q := fmt.Sprintf("A stock trades at %d dollars. In one period it will be worth %d dollars in the up state or %d dollars in the down state. The annual risk-free rate is %d percent. What is the risk-neutral probability of the up state in percent, rounded to 2 decimal places?", s0, su, sd, rPct)
	ex := fmt.Sprintf("Risk neutrality requires $q(%d)+(1-q)(%d)=%d(1+%d/100)$. Solving gives $q = \\frac{%s-%d}{%d-%d} = %s$ as a decimal, which equals %s percent.", su, sd, s0, rPct, fmt2(float64(s0)*g), sd, su, sd, fmt4((float64(s0)*g-float64(sd))/float64(su-sd)), ans)
	return mkProblem(cid, "rn_prob_from_prices", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct),
	}, finMeta{"percent", "Risk-neutral probability implied by stock states", "Two-state complete market with no arbitrage and positive state probabilities", "Raising the up price lowers the required risk-neutral probability of the up state"})
}

func genRiskNeutralKP3(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	p := (1.0 + r - d) / (u - d)
	price := p / (1.0 + r)
	ans := fmt4(price)
	q := fmt.Sprintf("A one-step binomial model has annual rate %d percent, up factor %s and down factor %s. What is the price today of a digital claim paying 1 dollar in the up state and zero otherwise, rounded to 4 decimal places?", rPct, uStr, dStr)
	ex := fmt.Sprintf("The risk-neutral up probability is $p=\\frac{1+%d/100-%s}{%s-%s}$. A digital claim paying 1 in the up state costs $p/(1+%d/100) = %s$ dollars.", rPct, dStr, uStr, dStr, rPct, ans)
	return mkProblem(cid, "rn_digital_price", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Risk-neutral price of a one-step digital claim", "Complete two-state binomial market with known up and down factors", "The digital price lies between zero and one and rises with the risk-neutral up probability"})
}

// 26. finmath.disc.multi_step_binomial

func genMultiStepBinomialKP1(cid string, kp int) generator.Problem {
	sigmaPct := limit(10, 50)
	n := pickInt([]int{4, 12, 52, 252})
	u := math.Exp(float64(sigmaPct) / 100.0 * math.Sqrt(1.0/float64(n)))
	ans := fmt4(u)
	q := fmt.Sprintf("A Cox-Ross-Rubinstein binomial tree matches annual volatility %d percent using %d steps per year. What is the one-step up factor, rounded to 4 decimal places?", sigmaPct, n)
	ex := fmt.Sprintf("The CRR up factor is $u=e^{\\sigma\\sqrt{\\Delta t}}$ with $\\Delta t=1/%d$, so $u=e^{%d/100\\times\\sqrt{1/%d}} = %s$.", n, sigmaPct, n, ans)
	return mkProblem(cid, "msb_crr_up", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "n": itoa(n),
	}, finMeta{"multiplier", "Cox-Ross-Rubinstein up factor from lognormal volatility", "Small-step limit where log stock returns have the given annual volatility", "As steps per year grow the up factor approaches one"})
}

func genMultiStepBinomialKP2(cid string, kp int) generator.Problem {
	s := limit(80, 120)
	k := limit(80, 120)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	suu := float64(s) * u * u
	sud := float64(s) * u * d
	sdd := float64(s) * d * d
	cuu := maxf(suu-float64(k), 0)
	cud := maxf(sud-float64(k), 0)
	cdd := maxf(sdd-float64(k), 0)
	price := (q*q*cuu + 2.0*q*(1.0-q)*cud + (1.0-q)*(1.0-q)*cdd) / math.Pow(1.0+r, 2)
	ans := fmt2(price)
	qtext := fmt.Sprintf("A two-step binomial tree starts at stock price %d dollars. Each step has up factor %s and down factor %s with an annual rate of %d percent. A European call has strike %d dollars and expires after two steps. What is the call price in dollars, rounded to 2 decimal places?", s, uStr, dStr, rPct, k)
	ex := fmt.Sprintf("The risk-neutral probability is $q=\\frac{1+%d/100-%s}{%s-%s}$. Terminal payoffs are $%s$, $%s$ and $%s$. Discounting the risk-neutral expectation by $(1+%d/100)^2$ gives %s dollars.", rPct, dStr, uStr, dStr, fmt2(cuu), fmt2(cud), fmt2(cdd), rPct, ans)
	return mkProblem(cid, "msb_two_step_call", kp, qtext, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "Two-step recombining binomial call price", "Constant up and down factors with backward induction", "A one-step limit is recovered when only one step remains; deeper trees converge to Black-Scholes"})
}

func genMultiStepBinomialKP3(cid string, kp int) generator.Problem {
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	prob := q * q * 100.0
	ans := fmt2(prob)
	qtext := fmt.Sprintf("A two-step binomial tree has annual rate %d percent, up factor %s and down factor %s. What is the risk-neutral probability that the stock ends at the up-up node after two steps, in percent rounded to 2 decimal places?", rPct, uStr, dStr)
	ex := fmt.Sprintf("Each step has risk-neutral up probability $q=\\frac{1+%d/100-%s}{%s-%s}$. Independence across steps gives $q^2 = %s$, which equals %s percent.", rPct, dStr, uStr, dStr, fmt4(q*q), ans)
	return mkProblem(cid, "msb_up_up_prob_pct", kp, qtext, ans, ex, map[string]string{
		"rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"percent", "Risk-neutral probability of the up-up terminal node", "Two independent binomial steps with constant risk-neutral probability", "The up-up probability tends to zero as the up probability tends to zero"})
}

// 27. finmath.disc.ftap_first

func genFTAPFirstKP1(cid string, kp int) generator.Problem {
	psiUStr := pickStr([]string{"0.40", "0.42", "0.44", "0.46", "0.48"})
	psiDStr := pickStr([]string{"0.40", "0.42", "0.44", "0.46", "0.48"})
	psiU := mustFloat(psiUStr)
	psiD := mustFloat(psiDStr)
	if psiU+psiD > 0.98 {
		psiD = 0.40
		psiDStr = "0.40"
	}
	rate := (1.0/(psiU+psiD) - 1.0) * 100.0
	ans := fmt2(rate)
	q := fmt.Sprintf("A one-period no-arbitrage model has positive Arrow-Debreu state prices %s for the up state and %s for the down state. What is the implied annual risk-free rate in percent, rounded to 2 decimal places?", psiUStr, psiDStr)
	ex := fmt.Sprintf("The zero-coupon bond price is $\\psi_u+\\psi_d = %s+%s$. Hence $1+r = 1/(%s+%s)$ and $r = %s$ percent.", psiUStr, psiDStr, psiUStr, psiDStr, ans)
	return mkProblem(cid, "ftap1_implied_rate", kp, q, ans, ex, map[string]string{
		"psiU": psiUStr, "psiD": psiDStr,
	}, finMeta{"percent per year", "Risk-free rate implied by positive state prices", "Complete one-period two-state market with strictly positive state prices", "State prices summing to one give a zero risk-free rate"})
}

func genFTAPFirstKP2(cid string, kp int) generator.Problem {
	psiUStr := pickStr([]string{"0.30", "0.35", "0.40", "0.45"})
	psiDStr := pickStr([]string{"0.30", "0.35", "0.40", "0.45"})
	psiU := mustFloat(psiUStr)
	psiD := mustFloat(psiDStr)
	vu := limit(20, 150)
	vd := limit(20, 150)
	price := psiU*float64(vu) + psiD*float64(vd)
	ans := fmt2(price)
	q := fmt.Sprintf("A one-period security pays %d dollars in the up state and %d dollars in the down state. The Arrow-Debreu state prices are %s and %s. What is the no-arbitrage price today in dollars, rounded to 2 decimal places?", vu, vd, psiUStr, psiDStr)
	ex := fmt.Sprintf("State-price pricing sums state prices times payoffs: $V_0 = %s\\times %d + %s\\times %d = %s$ dollars.", psiUStr, vu, psiDStr, vd, ans)
	return mkProblem(cid, "ftap1_state_price", kp, q, ans, ex, map[string]string{
		"psiU": psiUStr, "psiD": psiDStr, "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "State-price pricing of a two-state payoff", "Positive state prices satisfying the no-arbitrage condition", "Constant payoff equal to the inverse of the sum of state prices prices to that constant times the discount factor"})
}

func genFTAPFirstKP3(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	g := 1.0 + float64(rPct)/100.0
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	q := (float64(s0)*g - float64(sd)) / float64(su-sd)
	vu := limit(10, 80)
	vd := limit(10, 80)
	fair := (q*float64(vu) + (1.0-q)*float64(vd)) / g
	price := limit(10, 90)
	mis := float64(price) - fair
	ans := fmt2(mis)
	qtext := fmt.Sprintf("A stock trades at %d dollars and moves to either %d dollars or %d dollars in one period. The annual rate is %d percent. A derivative paying %d dollars in the up state and %d dollars in the down state trades at %d dollars. What is the signed mispricing, market price minus no-arbitrage price, in dollars rounded to 2 decimal places?", s0, su, sd, rPct, vu, vd, price)
	ex := fmt.Sprintf("The risk-neutral probability is $q=\\frac{%d(1+%d/100)-%d}{%d-%d}$. The no-arbitrage price is $\\frac{q\\times %d+(1-q)\\times %d}{1+%d/100} = %s$ dollars. Market minus fair value is $%d-%s = %s$ dollars.", s0, rPct, sd, su, sd, vu, vd, rPct, fmt2(fair), price, fmt2(fair), ans)
	return mkProblem(cid, "ftap1_mispricing", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct), "Vu": itoa(vu), "Vd": itoa(vd), "P": itoa(price),
	}, finMeta{"USD", "Signed derivative mispricing from the first fundamental theorem", "Complete one-period market with no arbitrage in the primitive assets", "Zero mispricing means the derivative trades at its unique risk-neutral price"})
}

// 28. finmath.disc.ftap_second

func genFTAPSecondKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	b := limit(1, 20)
	c := limit(1, 20)
	d := limit(1, 20)
	rank := 2
	if a*d-b*c == 0 {
		rank = 1
	}
	ans := itoa(rank)
	q := fmt.Sprintf("A two-state market has two assets. Asset 1 pays %d dollars in the up state and %d dollars in the down state. Asset 2 pays %d dollars in the up state and %d dollars in the down state. What is the rank of this two-by-two payoff matrix?", a, b, c, d)
	ex := fmt.Sprintf("The payoff matrix has determinant $%d\\times %d-%d\\times %d = %d$. A nonzero determinant gives rank 2 and a zero determinant gives rank 1, so the rank is %s.", a, d, b, c, a*d-b*c, ans)
	return mkProblem(cid, "ftap2_payoff_rank", kp, q, ans, ex, map[string]string{
		"a": itoa(a), "b": itoa(b), "c": itoa(c), "d": itoa(d),
	}, finMeta{"rank", "Rank of a two-state two-asset payoff matrix", "Two primitive assets across two states with no zero payoff assumption", "Rank 2 means every two-state claim is replicable; rank 1 leaves one direction unhedgeable"})
}

func genFTAPSecondKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct := limit(1, 8)
	g := 1.0 + float64(rPct)/100.0
	sd := limit(s0*7/10, s0*95/100)
	su := limit(s0*115/100, s0*150/100)
	qPct := (float64(s0)*g - float64(sd)) / float64(su-sd) * 100.0
	ans := fmt2(qPct)
	q := fmt.Sprintf("A two-state market has a stock trading at %d dollars that pays %d dollars in the up state and %d dollars in the down state, together with a risk-free bond yielding %d percent. Since the market is complete, the risk-neutral measure is unique. What is its up-state probability in percent, rounded to 2 decimal places?", s0, su, sd, rPct)
	ex := fmt.Sprintf("Completeness fixes the unique risk-neutral probability from $q(%d)+(1-q)(%d)=%d(1+%d/100)$, giving $q=%s$, which equals %s percent.", su, sd, s0, rPct, fmt4((float64(s0)*g-float64(sd))/float64(su-sd)), ans)
	return mkProblem(cid, "ftap2_unique_q", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "Su": itoa(su), "Sd": itoa(sd), "rPct": itoa(rPct),
	}, finMeta{"percent", "Unique risk-neutral probability in a complete two-state market", "Two states and two linearly independent primitive assets", "Adding a redundant asset does not change the unique risk-neutral probability"})
}

func genFTAPSecondKP3(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	rPct, uStr, dStr, u, d := binomParams()
	vu := limit(20, 150)
	vd := limit(20, 150)
	su := float64(s0) * u
	sd := float64(s0) * d
	delta := (float64(vu) - float64(vd)) / (su - sd)
	bond := (float64(vu) - delta*su) / (1.0 + float64(rPct)/100.0)
	ans := fmt2(bond)
	q := fmt.Sprintf("A stock trades at %d dollars with up factor %s, down factor %s and annual rate %d percent. A derivative pays %d dollars in the up state and %d dollars in the down state. In the unique replicating portfolio that holds delta shares of stock and a bond position B, what is B in dollars, rounded to 2 decimal places?", s0, uStr, dStr, rPct, vu, vd)
	ex := fmt.Sprintf("Replication gives $\\Delta = \\frac{%d-%d}{%d(%s-%s)}$. The bond position satisfies $B(1+%d/100)=%d-\\Delta S_0 u$, so $B = %s$ dollars.", vu, vd, s0, uStr, dStr, rPct, vu, ans)
	return mkProblem(cid, "ftap2_replicating_bond", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "rPct": itoa(rPct), "u": uStr, "d": dStr, "Vu": itoa(vu), "Vd": itoa(vd),
	}, finMeta{"USD", "Bond position in the unique replicating portfolio", "Complete two-state market with a stock and a risk-free bond", "A derivative linear in the stock replicates with zero bond position"})
}

// 29. finmath.disc.american_options

func genAmericanOptionsKP1(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	k := limit(80, 140)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	cont := (q*maxf(float64(k)-float64(s0)*u, 0) + (1.0-q)*maxf(float64(k)-float64(s0)*d, 0)) / (1.0 + r)
	exer := maxf(float64(k-s0), 0)
	val := maxf(exer, cont)
	ans := fmt2(val)
	qtext := fmt.Sprintf("A one-step binomial tree has stock price %d dollars, annual rate %d percent, up factor %s and down factor %s. An American put has strike %d dollars and expires after one step. What is its value today in dollars, rounded to 2 decimal places?", s0, rPct, uStr, dStr, k)
	ex := fmt.Sprintf("The risk-neutral probability is $q=\\frac{1+%d/100-%s}{%s-%s}$. Continuation value is $%s$ dollars and immediate exercise is $%s$ dollars, so the American value is $\\max(%s,%s) = %s$ dollars.", rPct, dStr, uStr, dStr, fmt2(cont), fmt2(exer), fmt2(exer), fmt2(cont), ans)
	return mkProblem(cid, "amer_put_one_step", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "One-step American put value via optimal stopping", "Two-state tree with exercise allowed at time zero", "If continuation exceeds immediate exercise the put is held; otherwise it is exercised early"})
}

func genAmericanOptionsKP2(cid string, kp int) generator.Problem {
	s0 := limit(80, 120)
	k := limit(80, 140)
	rPct, uStr, dStr, u, d := binomParams()
	r := float64(rPct) / 100.0
	q := (1.0 + r - d) / (u - d)
	cont := (q*maxf(float64(s0)*u-float64(k), 0) + (1.0-q)*maxf(float64(s0)*d-float64(k), 0)) / (1.0 + r)
	exer := maxf(float64(s0-k), 0)
	val := maxf(exer, cont)
	ans := fmt2(val)
	qtext := fmt.Sprintf("A one-step binomial tree has stock price %d dollars, annual rate %d percent, up factor %s and down factor %s. An American call on a non-dividend-paying stock has strike %d dollars and expires after one step. What is its value today in dollars, rounded to 2 decimal places?", s0, rPct, uStr, dStr, k)
	ex := fmt.Sprintf("The risk-neutral probability is $q=\\frac{1+%d/100-%s}{%s-%s}$. Continuation value is $%s$ dollars and immediate exercise is $%s$ dollars. For a non-dividend-paying stock the American call value equals the European value of %s dollars.", rPct, dStr, uStr, dStr, fmt2(cont), fmt2(exer), ans)
	return mkProblem(cid, "amer_call_one_step", kp, qtext, ans, ex, map[string]string{
		"S0": itoa(s0), "K": itoa(k), "rPct": itoa(rPct), "u": uStr, "d": dStr,
	}, finMeta{"USD", "One-step American call value with no dividends", "Two-state tree and non-dividend-paying underlying stock", "With positive rates and no dividends early exercise of a call is never optimal"})
}

func genAmericanOptionsKP3(cid string, kp int) generator.Problem {
	s := limit(70, 130)
	k := limit(70, 130)
	intrinsic := int(maxf(float64(k-s), 0))
	price := intrinsic + limit(1, 30)
	timeVal := float64(price) - maxf(float64(k-s), 0)
	ans := fmt2(timeVal)
	q := fmt.Sprintf("An American put with strike %d dollars trades at %d dollars while the stock price is %d dollars. What is the option time value in dollars, defined as option price minus intrinsic value, rounded to 2 decimal places?", k, price, s)
	ex := fmt.Sprintf("Put intrinsic value is $\\max(K-S,0) = \\max(%d-%d,0) = %s$ dollars. Time value is $%d-%s = %s$ dollars.", k, s, fmt2(maxf(float64(k-s), 0)), price, fmt2(maxf(float64(k-s), 0)), ans)
	return mkProblem(cid, "amer_time_value", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "P": itoa(price),
	}, finMeta{"USD", "Time value of an American put above intrinsic value", "Option price at least intrinsic value with nonnegative time value", "At expiry time value is zero and the option equals intrinsic value"})
}

// 30. finmath.disc.discrete_dividends

func genDiscreteDividendsKP1(cid string, kp int) generator.Problem {
	s := limit(50, 150)
	d := limit(1, 15)
	rPct := limit(1, 8)
	f := float64(s)*(1.0+float64(rPct)/100.0) - float64(d)
	ans := fmt2(f)
	q := fmt.Sprintf("A stock trades at %d dollars and will pay a cash dividend of %d dollars at the end of the year, just before a one-year forward contract matures. The annual risk-free rate is %d percent. What is the forward price in dollars, rounded to 2 decimal places?", s, d, rPct)
	ex := fmt.Sprintf("The dividend is paid at maturity, so the forward price is $F = S(1+r)-D = %d(1+%d/100)-%d = %s$ dollars.", s, rPct, d, ans)
	return mkProblem(cid, "div_forward_price", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "D": itoa(d), "rPct": itoa(rPct),
	}, finMeta{"USD", "One-year forward price with a discrete dividend at maturity", "Known dividend and constant annual rate over one year", "A dividend larger than accrued interest pushes the forward price below the spot price"})
}

func genDiscreteDividendsKP2(cid string, kp int) generator.Problem {
	d := limit(1, 50)
	rPct := limit(1, 10)
	t := limit(1, 5)
	pv := float64(d) / math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(pv)
	q := fmt.Sprintf("A stock will pay a single dividend of %d dollars in %d years. The annual discount rate is %d percent. What is the present value of that dividend in dollars, rounded to 2 decimal places?", d, t, rPct)
	ex := fmt.Sprintf("Present value is $PV = D/(1+r)^t = %d/(1+%d/100)^{%d} = %s$ dollars.", d, rPct, t, ans)
	return mkProblem(cid, "div_pv_dividend", kp, q, ans, ex, map[string]string{
		"D": itoa(d), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Present value of a single discrete dividend", "Known dividend amount and cash payment date with annual discounting", "Zero discount rate gives present value equal to the dividend"})
}

func genDiscreteDividendsKP3(cid string, kp int) generator.Problem {
	s := limit(60, 140)
	k := limit(60, 140)
	d := limit(1, 15)
	rPct := limit(1, 8)
	t := limit(1, 4)
	p := limit(3, 20)
	df := math.Pow(1.0+float64(rPct)/100.0, -float64(t))
	c := float64(p) + float64(s) - (float64(k)+float64(d))*df
	for c <= 0.5 {
		p += 5
		c = float64(p) + float64(s) - (float64(k)+float64(d))*df
	}
	ans := fmt2(c)
	q := fmt.Sprintf("A stock trades at %d dollars and pays a discrete dividend of %d dollars at option expiry in %d years. A European put with strike %d dollars trades at %d dollars. The annual rate is %d percent with annual compounding. What is the no-arbitrage European call price in dollars, rounded to 2 decimal places?", s, d, t, k, p, rPct)
	ex := fmt.Sprintf("Put-call parity with the dividend paid at expiry is $p+S = c+(K+D)/(1+r)^T$. Hence $c = %d+%d-(%d+%d)(1+%d/100)^{-%d} = %s$ dollars.", p, s, k, d, rPct, t, ans)
	return mkProblem(cid, "div_call_from_parity", kp, q, ans, ex, map[string]string{
		"S": itoa(s), "K": itoa(k), "D": itoa(d), "rPct": itoa(rPct), "T": itoa(t), "p": itoa(p),
	}, finMeta{"USD", "European call price from parity with a discrete dividend at expiry", "Known cash dividend paid at option expiry and annual discounting", "Without the dividend the formula reduces to standard put-call parity"})
}
