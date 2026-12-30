package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. finmath.rr.vasicek_cir

func genVasicekCIRKP1(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	thetaPct := limit(3, 8)
	kappa, kappaStr := decimalChoice(1, 8)
	t := limit(1, 5)
	er := float64(thetaPct) + float64(r0Pct-thetaPct)*math.Exp(-kappa*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("A Vasicek short-rate model has current rate %d percent, long-run mean %d percent and mean-reversion speed %s. What is the expected short rate after %d years in percent, rounded to 2 decimal places?", r0Pct, thetaPct, kappaStr, t)
	ex := fmt.Sprintf("The conditional expectation is $E[r_t] = \\theta+(r_0-\\theta)e^{-\\kappa t} = %d+(%d-%d)e^{-%s\\times %d} = %s$ percent.", thetaPct, r0Pct, thetaPct, kappaStr, t, ans)
	return mkProblem(cid, "vasicek_expected_rate", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "thetaPct": itoa(thetaPct), "kappa": kappaStr, "t": itoa(t),
	}, finMeta{"percent", "Vasicek conditional mean short rate", "Ornstein-Uhlenbeck short rate with constant parameters", "As t grows the expected rate converges to theta; at t=0 it equals the current rate"})
}

func genVasicekCIRKP2(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	thetaPct := limit(3, 8)
	kappa, kappaStr := decimalChoice(1, 8)
	sigmaPct := limit(1, 5)
	t := limit(1, 5)
	r0 := float64(r0Pct) / 100.0
	theta := float64(thetaPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	bigT := float64(t)
	b := (1.0 - math.Exp(-kappa*bigT)) / kappa
	lnA := (theta-sigma*sigma/(2.0*kappa*kappa))*(b-bigT) - sigma*sigma*b*b/(4.0*kappa)
	price := math.Exp(lnA - b*r0)
	ans := fmt4(price)
	q := fmt.Sprintf("A Vasicek model has current short rate %d percent, long-run mean %d percent, mean-reversion speed %s and volatility %d percent. Assuming zero market price of risk, what is the price of a zero-coupon bond maturing in %d years per unit face value, rounded to 4 decimal places?", r0Pct, thetaPct, kappaStr, sigmaPct, t)
	ex := fmt.Sprintf("For the Vasicek affine model $B=(1-e^{-\\kappa T})/\\kappa = %s$ and $\\ln A = (\\theta-\\sigma^2/(2\\kappa^2))(B-T)-\\sigma^2 B^2/(4\\kappa)$. Then $P(0,T) = A e^{-B r_0} = %s$.", fmt4(b), ans)
	return mkProblem(cid, "vasicek_bond_price", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "thetaPct": itoa(thetaPct), "kappa": kappaStr, "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"price per unit face", "Vasicek affine zero-coupon bond price", "Gaussian short rate with zero market price of risk", "At zero volatility the price simplifies to exp(-r0 T); as T grows price converges to a long bond yield"})
}

func genVasicekCIRKP3(cid string, kp int) generator.Problem {
	kappa, kappaStr := decimalChoice(1, 8)
	thetaPct := limit(3, 8)
	sigmaPct := limit(10, 40)
	ratio := 2.0 * kappa * float64(thetaPct) / 100.0 / math.Pow(float64(sigmaPct)/100.0, 2)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A Cox-Ingersoll-Ross short-rate model has mean-reversion speed %s, long-run mean %d percent and volatility %d percent. What is the Feller ratio 2 kappa theta over sigma squared, rounded to 2 decimal places?", kappaStr, thetaPct, sigmaPct)
	ex := fmt.Sprintf("The ratio is $\\frac{2\\kappa\\theta}{\\sigma^2} = \\frac{2\\times %s\\times %d/100}{(%d/100)^2} = %s$. The Feller condition requires this ratio to exceed one.", kappaStr, thetaPct, sigmaPct, ans)
	return mkProblem(cid, "cir_feller_ratio", kp, q, ans, ex, map[string]string{
		"kappa": kappaStr, "thetaPct": itoa(thetaPct), "sigmaPct": itoa(sigmaPct),
	}, finMeta{"dimensionless", "CIR Feller condition ratio", "CIR square-root diffusion with positive parameters", "Values below one violate the Feller boundary condition and allow zero to be hit"})
}

// 42. finmath.rr.hull_white

func genHullWhiteKP1(cid string, kp int) generator.Problem {
	r0Pct := limit(2, 8)
	bPct := limit(3, 8)
	a, aStr := decimalChoice(1, 8)
	t := limit(1, 5)
	er := float64(bPct) + float64(r0Pct-bPct)*math.Exp(-a*float64(t))
	ans := fmt2(er)
	q := fmt.Sprintf("A Hull-White short-rate model has current rate %d percent, long-run mean %d percent and mean-reversion parameter %s. What is the expected short rate after %d years in percent, rounded to 2 decimal places?", r0Pct, bPct, aStr, t)
	ex := fmt.Sprintf("With $dr = a(b-r)dt+\\sigma dW$, the conditional expectation is $E[r_t] = b+(r_0-b)e^{-at} = %d+(%d-%d)e^{-%s\\times %d} = %s$ percent.", bPct, r0Pct, bPct, aStr, t, ans)
	return mkProblem(cid, "hw_expected_rate", kp, q, ans, ex, map[string]string{
		"r0Pct": itoa(r0Pct), "bPct": itoa(bPct), "a": aStr, "t": itoa(t),
	}, finMeta{"percent", "Hull-White conditional mean short rate", "Constant mean reversion and constant long-run target", "As t grows the expected rate approaches b; at t=0 it equals the current rate"})
}

func genHullWhiteKP2(cid string, kp int) generator.Problem {
	a, aStr := decimalChoice(1, 8)
	f0Pct := limit(2, 6)
	slopePct := limit(-1, 4)
	theta0 := float64(slopePct) + a*float64(f0Pct)
	ans := fmt2(theta0)
	q := fmt.Sprintf("The initial instantaneous forward curve has level %d percent and slope %d percent per year. In a Hull-White model with mean reversion %s, what is theta at time zero in percent per year using theta(0) equal to the forward-curve slope plus a times the initial forward rate, rounded to 2 decimal places?", f0Pct, slopePct, aStr)
	ex := fmt.Sprintf("Direct calibration gives $\\theta(0) = f_t(0,0)+a f(0,0) = %d+%s\\times %d = %s$ percent per year.", slopePct, aStr, f0Pct, ans)
	return mkProblem(cid, "hw_theta_from_curve", kp, q, ans, ex, map[string]string{
		"a": aStr, "f0Pct": itoa(f0Pct), "slopePct": itoa(slopePct),
	}, finMeta{"percent per year", "Hull-White theta calibrated to the initial forward curve", "Diffusion term vanishes at t=0 so theta(0)=f_t(0,0)+a f(0,0)", "A flat forward slope reduces theta to mean reversion times forward rate"})
}

func genHullWhiteKP3(cid string, kp int) generator.Problem {
	a, aStr := decimalChoice(1, 8)
	f0Pct := limit(2, 6)
	slopePct := limit(-1, 4)
	r0Pct := limit(2, 8)
	drift := float64(slopePct) + a*float64(f0Pct-r0Pct)
	ans := fmt2(drift)
	q := fmt.Sprintf("A Hull-White model has mean reversion %s, initial short rate %d percent, initial instantaneous forward rate %d percent and forward-curve slope %d percent per year. What is the short-rate drift theta at time zero minus a r(0) in percent per year, rounded to 2 decimal places?", aStr, r0Pct, f0Pct, slopePct)
	ex := fmt.Sprintf("Calibration gives $\\theta(0) = %d+%s\\times %d$. The drift at time zero is $\\theta(0)-a r_0 = %d+%s\\times(%d-%d) = %s$ percent per year.", slopePct, aStr, f0Pct, slopePct, aStr, f0Pct, r0Pct, ans)
	return mkProblem(cid, "hw_initial_drift", kp, q, ans, ex, map[string]string{
		"a": aStr, "f0Pct": itoa(f0Pct), "slopePct": itoa(slopePct), "r0Pct": itoa(r0Pct),
	}, finMeta{"percent per year", "Hull-White short-rate drift at time zero", "Initial forward curve and current short rate consistent with no-arbitrage calibration", "When the forward rate equals the short rate the drift reduces to the forward-curve slope"})
}

// 43. finmath.rr.hjm_framework

func genHJMKP1(cid string, kp int) generator.Problem {
	sigmaPct := limit(5, 30)
	t := limit(1, 10)
	drift := float64(sigmaPct) * float64(sigmaPct) * float64(t) / 100.0
	ans := fmt2(drift)
	q := fmt.Sprintf("A Heath-Jarrow-Morton model has constant forward-rate volatility %d percent. What is the no-arbitrage forward-rate drift at time zero for maturity %d years in percent per year, rounded to 2 decimal places?", sigmaPct, t)
	ex := fmt.Sprintf("HJM requires $\\alpha(0,T) = \\sigma(0,T)\\int_0^T \\sigma(0,s)ds = \\sigma^2 T$. In percent per year this is $%d^2\\times %d/100 = %s$.", sigmaPct, t, ans)
	return mkProblem(cid, "hjm_constant_vol_drift", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent per year", "HJM no-arbitrage drift with constant forward-rate volatility", "Constant volatility across maturities and no-arbitrage drift restriction", "At zero volatility the no-arbitrage drift is zero"})
}

func genHJMKP2(cid string, kp int) generator.Problem {
	sigmaPct := limit(5, 25)
	t := limit(1, 4)
	bondVol := float64(sigmaPct) * float64(t)
	ans := fmt2(bondVol)
	q := fmt.Sprintf("A Heath-Jarrow-Morton model has constant forward-rate volatility %d percent. What is the log volatility of a zero-coupon bond with %d years to maturity in percent, rounded to 2 decimal places?", sigmaPct, t)
	ex := fmt.Sprintf("The bond price volatility is the integral of forward-rate volatilities, $\\int_0^T\\sigma ds = \\sigma T$. In percent this is $%d\\times %d = %s$ percent.", sigmaPct, t, ans)
	return mkProblem(cid, "hjm_bond_vol", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "HJM zero-coupon bond return volatility", "Constant forward-rate volatility across the maturity interval", "A zero-maturity bond has zero volatility; volatility grows linearly with maturity"})
}

func genHJMKP3(cid string, kp int) generator.Problem {
	aPct := limit(5, 15)
	t := limit(1, 3)
	drift := float64(aPct) * float64(aPct) * float64(t*t*t) / 200.0
	ans := fmt2(drift)
	q := fmt.Sprintf("A Heath-Jarrow-Morton model has forward-rate volatility sigma(t,T) = a(T-t), where a equals %d percent per year. What is the no-arbitrage drift at time zero for maturity %d years in percent per year, rounded to 2 decimal places?", aPct, t)
	ex := fmt.Sprintf("The integral is $\\int_0^T a(T-s)ds = aT^2/2$, so $\\alpha = \\sigma\\times aT^2/2 = a^2T^3/2$. In percent per year this is $%d^2\\times %d^3/200 = %s$.", aPct, t, ans)
	return mkProblem(cid, "hjm_linear_vol_drift", kp, q, ans, ex, map[string]string{
		"aPct": itoa(aPct), "T": itoa(t),
	}, finMeta{"percent per year", "HJM drift condition for linearly decaying forward volatility", "Volatility function sigma(t,T)=a(T-t) with constant a", "At zero maturity the drift term vanishes; higher a raises the drift cubically in horizon"})
}

// 44. finmath.rr.exotics_barrier

func genBarrierKP1(cid string, kp int) generator.Problem {
	s0 := limit(50, 150)
	b := limit(s0*11/10, s0*15/10)
	if b <= s0 {
		b = s0 + 10
	}
	sigmaPct := limit(15, 40)
	t := limit(1, 2)
	sigma := float64(sigmaPct) / 100.0
	prob := 2.0 * normCDF(-math.Log(float64(b)/float64(s0))/(sigma*math.Sqrt(float64(t)))) * 100.0
	ans := fmt2(prob)
	q := fmt.Sprintf("A stock trades at %d dollars and follows a zero-drift geometric Brownian motion with volatility %d percent. What is the probability in percent that it reaches an upper barrier of %d dollars within %d years, rounded to 2 decimal places?", s0, sigmaPct, b, t)
	ex := fmt.Sprintf("By the reflection principle for driftless log Brownian motion, $P(\\max S_t\\ge B)=2N(-\\ln(B/S_0)/(\\sigma\\sqrt{T})) = 2N(-\\ln(%d/%d)/(%d/100\\times\\sqrt{%d})) = %s$ percent.", b, s0, sigmaPct, t, ans)
	return mkProblem(cid, "exo_barrier_hit_prob", kp, q, ans, ex, map[string]string{
		"S0": itoa(s0), "B": itoa(b), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Upper barrier hitting probability for driftless GBM", "Continuous monitoring with zero risk-neutral drift and constant volatility", "A barrier at spot is hit immediately; a distant barrier has probability approaching zero"})
}

func genBarrierKP2(cid string, kp int) generator.Problem {
	k := limit(70, 140)
	b := limit(40, k-1)
	st := limit(40, 150)
	payoff := 0.0
	if st > b {
		payoff = maxf(float64(st-k), 0)
	}
	ans := fmt2(payoff)
	q := fmt.Sprintf("A down-and-out call has strike %d dollars and barrier %d dollars, and the barrier is checked only at expiry. At expiry the stock trades at %d dollars. What is the option payoff in dollars, rounded to 2 decimal places?", k, b, st)
	ex := fmt.Sprintf("Because the barrier is monitored at expiry here, the payoff is zero if $S_T\\le B$ and $\\max(S_T-K,0)$ otherwise. With $S_T=%d$, $B=%d$ and $K=%d$ the payoff is %s dollars.", st, b, k, ans)
	return mkProblem(cid, "exo_barrier_out_payoff", kp, q, ans, ex, map[string]string{
		"ST": itoa(st), "B": itoa(b), "K": itoa(k),
	}, finMeta{"USD", "Down-and-out call terminal payoff with discrete barrier check", "Barrier condition checked at expiry in this terminal payoff item", "A stock ending at or below the barrier knocks out the option to zero payoff"})
}

func genBarrierKP3(cid string, kp int) generator.Problem {
	st := limit(60, 150)
	smin := limit(st*6/10, st-1)
	if smin >= st {
		smin = st - 1
	}
	payoff := float64(st - smin)
	ans := fmt2(payoff)
	q := fmt.Sprintf("A floating-strike lookback call pays the terminal stock price minus the minimum price observed over its life. If the terminal price is %d dollars and the minimum observed price is %d dollars, what is the payoff in dollars, rounded to 2 decimal places?", st, smin)
	ex := fmt.Sprintf("The lookback call payoff is $S_T-\\min_{t}S_t = %d-%d = %s$ dollars.", st, smin, ans)
	return mkProblem(cid, "exo_lookback_call_payoff", kp, q, ans, ex, map[string]string{
		"ST": itoa(st), "Smin": itoa(smin),
	}, finMeta{"USD", "Floating-strike lookback call payoff", "Continuous or discrete minimum recorded below the terminal price", "If the terminal price equals the running minimum the payoff is zero"})
}

// 45. finmath.rr.asian_options

func genAsianKP1(cid string, kp int) generator.Problem {
	p1 := limit(50, 150)
	p2 := limit(50, 150)
	p3 := limit(50, 150)
	p4 := limit(50, 150)
	avg := float64(p1+p2+p3+p4) / 4.0
	ans := fmt2(avg)
	q := fmt.Sprintf("A stock price is observed at four dates at %d, %d, %d and %d dollars. What is the arithmetic average price used by an arithmetic Asian option in dollars, rounded to 2 decimal places?", p1, p2, p3, p4)
	ex := fmt.Sprintf("The arithmetic average is $\\frac{%d+%d+%d+%d}{4} = %s$ dollars.", p1, p2, p3, p4, ans)
	return mkProblem(cid, "asian_arithmetic_avg", kp, q, ans, ex, map[string]string{
		"P1": itoa(p1), "P2": itoa(p2), "P3": itoa(p3), "P4": itoa(p4),
	}, finMeta{"USD", "Arithmetic average of discrete price observations", "Four equally weighted observation dates", "Equal observations in all dates give an average equal to that constant price"})
}

func genAsianKP2(cid string, kp int) generator.Problem {
	p1 := limit(50, 150)
	p2 := limit(50, 150)
	p3 := limit(50, 150)
	avg := math.Pow(float64(p1*p2*p3), 1.0/3.0)
	ans := fmt2(avg)
	q := fmt.Sprintf("A stock price is observed at three dates at %d, %d and %d dollars. What is the geometric average price used by a geometric Asian option in dollars, rounded to 2 decimal places?", p1, p2, p3)
	ex := fmt.Sprintf("The geometric average is $(%d\\times %d\\times %d)^{1/3} = %s$ dollars.", p1, p2, p3, ans)
	return mkProblem(cid, "asian_geometric_avg", kp, q, ans, ex, map[string]string{
		"P1": itoa(p1), "P2": itoa(p2), "P3": itoa(p3),
	}, finMeta{"USD", "Geometric average of discrete price observations", "Three equally weighted observation dates", "By AM-GM the geometric average never exceeds the arithmetic average of the same observations"})
}

func genAsianKP3(cid string, kp int) generator.Problem {
	sigmaPct := limit(15, 40)
	n := pickInt([]int{2, 4, 6, 12})
	t := limit(1, 3)
	factor := math.Sqrt(float64((n+1)*(2*n+1)) / float64(6*n*n))
	std := float64(sigmaPct) * math.Sqrt(float64(t)) * factor
	ans := fmt2(std)
	q := fmt.Sprintf("A geometric Asian option averages the log stock price over %d equally spaced observations during %d years. If annual volatility is %d percent, what is the standard deviation of the average log price in percent under geometric Brownian motion, rounded to 2 decimal places?", n, t, sigmaPct)
	ex := fmt.Sprintf("For $n=%d$ equally spaced observations over $T=%d$ years the log-average variance factor is $\\frac{(n+1)(2n+1)}{6n^2}$, so $\\sigma_{avg} = %d\\sqrt{%d}\\sqrt{\\frac{(%d+1)(2\\times %d+1)}{6\\times %d^2}} = %s$ percent.", n, t, sigmaPct, t, n, n, n, ans)
	return mkProblem(cid, "asian_geo_avg_vol", kp, q, ans, ex, map[string]string{
		"sigmaPct": itoa(sigmaPct), "n": itoa(n), "T": itoa(t),
	}, finMeta{"percent", "Standard deviation of average log price for geometric Asian", "Constant volatility and equally spaced observations along a GBM path", "As n grows without bound the factor approaches 1/3 in variance; n=1 recovers the vanilla terminal volatility"})
}

// 46. finmath.rr.local_vol_dupire

func genDupireKP1(cid string, kp int) generator.Problem {
	k := limit(80, 120)
	gammaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04"})
	gamma := mustFloat(gammaStr)
	localVolPct := limit(15, 40)
	dCdT := round2(0.5 * math.Pow(float64(localVolPct)/100.0, 2) * float64(k*k) * gamma)
	for dCdT <= 0.01 {
		dCdT = round2(dCdT + 0.05)
	}
	localVol := math.Sqrt(2.0*dCdT/(float64(k)*float64(k)*gamma)) * 100.0
	ans := fmt2(localVol)
	q := fmt.Sprintf("In a zero-rate Dupire local-volatility setting, a call has strike %d dollars, time derivative dC/dT equal to %s dollars per year and second strike derivative d2C/dK2 equal to %s per dollar. Using sigma_local squared equals 2(dC/dT) divided by K squared times d2C/dK2, what is local volatility in percent rounded to 2 decimal places?", k, fmt2(dCdT), gammaStr)
	ex := fmt.Sprintf("Dupire's relation gives $\\sigma_{loc}^2 = \\frac{2\\times %s}{%d^2\\times %s}$, so $\\sigma_{loc} = %s$ as a decimal, which equals %s percent.", fmt2(dCdT), k, gammaStr, fmt4(localVol/100.0), ans)
	return mkProblem(cid, "dupire_local_vol", kp, q, ans, ex, map[string]string{
		"K": itoa(k), "dCdT": fmt2(dCdT), "gammaK": gammaStr,
	}, finMeta{"percent", "Dupire local volatility from call time and strike derivatives", "Zero rates and dividends with smooth call surface", "Higher call time decay relative to strike convexity raises local volatility"})
}

func genDupireKP2(cid string, kp int) generator.Problem {
	bStr := pickStr([]string{"0.10", "0.15", "0.20", "0.25", "0.30", "0.35", "0.40", "0.45", "0.50", "0.60", "0.70", "0.80"})
	kStr := pickStr([]string{"-0.90", "-0.80", "-0.70", "-0.60", "-0.50", "-0.40", "-0.30", "-0.20", "0.20", "0.30", "0.40", "0.50", "0.60", "0.70", "0.80", "0.90"})
	b := mustFloat(bStr)
	k := mustFloat(kStr)
	slope := 2.0 * b * k
	ans := fmt4(slope)
	q := fmt.Sprintf("A total implied variance curve is parameterized as w(k) = a + b k squared with b equal to %s, where k is log-moneyness. What is the slope dw/dk at log-moneyness k equal to %s, rounded to 4 decimal places?", bStr, kStr)
	ex := fmt.Sprintf("Differentiating $w(k)=a+b k^2$ gives $dw/dk = 2bk = 2\\times %s\\times(%s) = %s$.", bStr, kStr, ans)
	return mkProblem(cid, "dupire_smile_slope", kp, q, ans, ex, map[string]string{
		"b": bStr, "k": kStr,
	}, finMeta{"dimensionless", "Slope of total implied variance smile in log-moneyness", "Symmetric quadratic total variance parameterization", "At log-moneyness zero the slope is zero; positive curvature gives negative slope on the put wing"})
}

func genDupireKP3(cid string, kp int) generator.Problem {
	gammaStr := pickStr([]string{"0.005", "0.008", "0.010", "0.015", "0.020", "0.025"})
	gamma := mustFloat(gammaStr)
	rPct := limit(1, 8)
	t := limit(1, 4)
	density := math.Exp(float64(rPct)/100.0*float64(t)) * gamma
	ans := fmt4(density)
	q := fmt.Sprintf("A European call price surface has second strike derivative d2C/dK2 equal to %s per dollar at strike K. The annual continuously compounded rate is %d percent and maturity is %d years. By the Breeden-Litzenberger relation q(K) = exp(rT) d2C/dK2, what is the risk-neutral density at K, rounded to 4 decimal places?", gammaStr, rPct, t)
	ex := fmt.Sprintf("Breeden-Litzenberger gives $q(K) = e^{%d/100\\times %d}\\times %s = %s$.", rPct, t, gammaStr, ans)
	return mkProblem(cid, "dupire_risk_neutral_density", kp, q, ans, ex, map[string]string{
		"gammaK": gammaStr, "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"per USD", "Risk-neutral density from strike convexity of call prices", "Smooth twice differentiable call price in strike with constant discounting", "A linear call price has zero strike convexity and implies zero density"})
}

// 47. finmath.rr.stochastic_vol_heston

func genHestonKP1(cid string, kp int) generator.Problem {
	v0Str := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.08", "0.09", "0.10", "0.12"})
	thetaStr := pickStr([]string{"0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09", "0.10", "0.11", "0.12"})
	for thetaStr == v0Str {
		thetaStr = pickStr([]string{"0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09", "0.10", "0.11", "0.12"})
	}
	v0 := mustFloat(v0Str)
	theta := mustFloat(thetaStr)
	kappa, kappaStr := decimalChoice(1, 8)
	t := limit(1, 5)
	ev := theta + (v0-theta)*math.Exp(-kappa*float64(t))
	ans := fmt4(ev)
	q := fmt.Sprintf("A Heston model has initial instantaneous variance %s, long-run variance %s and variance mean-reversion speed %s. What is the expected variance at time %d, rounded to 4 decimal places?", v0Str, thetaStr, kappaStr, t)
	ex := fmt.Sprintf("The variance process is CIR, so $E[v_t] = \\theta+(v_0-\\theta)e^{-\\kappa t} = %s+(%s-%s)e^{-%s\\times %d} = %s$.", thetaStr, v0Str, thetaStr, kappaStr, t, ans)
	return mkProblem(cid, "heston_expected_variance", kp, q, ans, ex, map[string]string{
		"v0": v0Str, "theta": thetaStr, "kappa": kappaStr, "t": itoa(t),
	}, finMeta{"variance", "Heston conditional expected variance", "CIR variance process with constant mean reversion and positive parameters", "As t grows expected variance converges to theta; at t=0 it equals initial variance"})
}

func genHestonKP2(cid string, kp int) generator.Problem {
	kappa, kappaStr := decimalChoice(1, 12)
	thetaStr := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.07", "0.08", "0.09"})
	xiStr := pickStr([]string{"0.08", "0.10", "0.15", "0.20", "0.25", "0.30", "0.40"})
	theta := mustFloat(thetaStr)
	xi := mustFloat(xiStr)
	ratio := 2.0 * kappa * theta / (xi * xi)
	ans := fmt2(ratio)
	q := fmt.Sprintf("A Heston model has variance mean-reversion speed %s, long-run variance %s and volatility of variance %s. What is the Feller ratio 2 kappa theta over xi squared, rounded to 2 decimal places?", kappaStr, thetaStr, xiStr)
	ex := fmt.Sprintf("The Feller ratio for the variance process is $\\frac{2\\kappa\\theta}{\\xi^2} = \\frac{2\\times %s\\times %s}{%s^2} = %s$.", kappaStr, thetaStr, xiStr, ans)
	return mkProblem(cid, "heston_feller_ratio", kp, q, ans, ex, map[string]string{
		"kappa": kappaStr, "theta": thetaStr, "xi": xiStr,
	}, finMeta{"dimensionless", "Heston variance Feller condition ratio", "CIR variance process with positive mean reversion and volatility of variance", "Ratios above one keep the variance process strictly positive"})
}

func genHestonKP3(cid string, kp int) generator.Problem {
	v0Str := pickStr([]string{"0.01", "0.02", "0.03", "0.04", "0.05", "0.06", "0.08", "0.09", "0.10", "0.12"})
	xiStr := pickStr([]string{"0.08", "0.10", "0.15", "0.20", "0.25", "0.30", "0.40"})
	rhoStr := pickStr([]string{"-0.80", "-0.70", "-0.60", "-0.50", "-0.40", "-0.30", "-0.20", "0.20", "0.30", "0.50", "0.70"})
	v0 := mustFloat(v0Str)
	xi := mustFloat(xiStr)
	rho := mustFloat(rhoStr)
	cov := rho * xi * v0
	ans := fmt4(cov)
	q := fmt.Sprintf("A Heston model has instantaneous variance %s, volatility of variance %s and correlation %s between stock returns and variance shocks. What is the instantaneous covariance rho xi v between stock returns and variance changes, rounded to 4 decimal places?", v0Str, xiStr, rhoStr)
	ex := fmt.Sprintf("The instantaneous covariance is $\\rho\\xi v = %s\\times %s\\times %s = %s$.", rhoStr, xiStr, v0Str, ans)
	return mkProblem(cid, "heston_covariance", kp, q, ans, ex, map[string]string{
		"v0": v0Str, "xi": xiStr, "rho": rhoStr,
	}, finMeta{"variance per unit return", "Heston instantaneous return-variance covariance", "Constant correlation between Brownian motions driving price and variance", "Zero correlation makes return and variance shocks uncorrelated; negative correlation produces leverage effect"})
}

// 48. finmath.rr.credit_merton

func genCreditMertonKP1(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	muPct := limit(4, 12)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	sigma := float64(sigmaPct) / 100.0
	dd := (math.Log(float64(v)/float64(d)) + (float64(muPct)/100.0-0.5*sigma*sigma)*float64(t)) / (sigma * math.Sqrt(float64(t)))
	ans := fmt2(dd)
	q := fmt.Sprintf("A Merton structural model has firm asset value %d dollars, debt face value %d dollars, expected asset return %d percent and asset volatility %d percent. What is the distance to default over %d years, rounded to 2 decimal places?", v, d, muPct, sigmaPct, t)
	ex := fmt.Sprintf("Distance to default is $DD = \\frac{\\ln(V/D)+(\\mu-\\frac{1}{2}\\sigma^2)T}{\\sigma\\sqrt{T}} = \\frac{\\ln(%d/%d)+(%d/100-\\frac{1}{2}(%d/100)^2)\\times %d}{%d/100\\times\\sqrt{%d}} = %s$.", v, d, muPct, sigmaPct, t, sigmaPct, t, ans)
	return mkProblem(cid, "merton_distance_default", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "muPct": itoa(muPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"standard deviations", "Merton distance to default", "Assets follow geometric Brownian motion and default occurs at debt maturity", "Higher asset value or lower volatility increases distance to default"})
}

func genCreditMertonKP2(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	rPct := limit(1, 6)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	d1, d2 := d1d2(float64(v), float64(d), r, sigma, float64(t))
	equity := float64(v)*normCDF(d1) - float64(d)*math.Exp(-r*float64(t))*normCDF(d2)
	ans := fmt2(equity)
	q := fmt.Sprintf("A Merton model has firm asset value %d dollars, debt face value %d dollars, risk-free rate %d percent, asset volatility %d percent and debt maturity %d years. What is the equity value in dollars, rounded to 2 decimal places?", v, d, rPct, sigmaPct, t)
	ex := fmt.Sprintf("Equity is a call on firm assets: $E = V N(d_1)-D e^{-rT}N(d_2)$ with $d_1=%s$ and $d_2=%s$, giving %s dollars.", fmt4(d1), fmt4(d2), ans)
	return mkProblem(cid, "merton_equity_value", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"USD", "Merton equity value as a call on firm assets", "Firm assets follow geometric Brownian motion and debt is a zero-coupon bond", "When asset value is far above debt equity approaches V minus discounted debt"})
}

func genCreditMertonKP3(cid string, kp int) generator.Problem {
	v := limit(100, 200)
	d := limit(50, 90)
	rPct := limit(1, 6)
	sigmaPct := limit(15, 40)
	t := limit(1, 3)
	r := float64(rPct) / 100.0
	sigma := float64(sigmaPct) / 100.0
	_, d2 := d1d2(float64(v), float64(d), r, sigma, float64(t))
	defaultPct := normCDF(-d2) * 100.0
	ans := fmt2(defaultPct)
	q := fmt.Sprintf("A Merton model has firm asset value %d dollars, debt face value %d dollars, risk-free rate %d percent, asset volatility %d percent and maturity %d years. What is the risk-neutral default probability in percent, rounded to 2 decimal places?", v, d, rPct, sigmaPct, t)
	ex := fmt.Sprintf("Default occurs when asset value falls below debt at maturity, so the risk-neutral probability is $N(-d_2)$ with $d_2=%s$, giving %s percent.", fmt4(d2), ans)
	return mkProblem(cid, "merton_default_prob", kp, q, ans, ex, map[string]string{
		"V": itoa(v), "D": itoa(d), "rPct": itoa(rPct), "sigmaPct": itoa(sigmaPct), "T": itoa(t),
	}, finMeta{"percent", "Merton risk-neutral default probability", "Firm assets follow risk-neutral geometric Brownian motion with debt at maturity", "Higher leverage or volatility raises default probability; higher asset value lowers it"})
}

// 49. finmath.rr.credit_intensity

func genCreditIntensityKP1(cid string, kp int) generator.Problem {
	lambdaPct := limit(2, 15)
	t := limit(1, 10)
	surv := math.Exp(-float64(lambdaPct)/100.0*float64(t)) * 100.0
	ans := fmt2(surv)
	q := fmt.Sprintf("A credit issuer has a constant default intensity of %d percent per year. What is the probability of survival through %d years in percent, rounded to 2 decimal places?", lambdaPct, t)
	ex := fmt.Sprintf("With exponential default time $P(\\tau>t)=e^{-\\lambda t}$, survival is $100e^{-%d/100\\times %d} = %s$ percent.", lambdaPct, t, ans)
	return mkProblem(cid, "credit_survival_prob", kp, q, ans, ex, map[string]string{
		"lambdaPct": itoa(lambdaPct), "t": itoa(t),
	}, finMeta{"percent", "Survival probability under constant default intensity", "Poisson default time with constant intensity and zero recovery assumptions not needed", "At zero horizon survival is 100 percent; higher intensity lowers survival"})
}

func genCreditIntensityKP2(cid string, kp int) generator.Problem {
	lambdaPct := limit(2, 15)
	recoveryPct := limit(20, 60)
	spread := float64(lambdaPct) * float64(100-recoveryPct) / 100.0
	ans := fmt2(spread)
	q := fmt.Sprintf("A credit default swap has constant default intensity %d percent per year and recovery rate %d percent. Using the approximate par spread formula s = lambda times one minus recovery, what is the spread in percent, rounded to 2 decimal places?", lambdaPct, recoveryPct)
	ex := fmt.Sprintf("Expected loss rate is $\\lambda(1-R) = %d/100\\times(1-%d/100)$, which gives a spread of %s percent.", lambdaPct, recoveryPct, ans)
	return mkProblem(cid, "credit_cds_spread", kp, q, ans, ex, map[string]string{
		"lambdaPct": itoa(lambdaPct), "recoveryPct": itoa(recoveryPct),
	}, finMeta{"percent per year", "Approximate par CDS spread from intensity and recovery", "Small spread approximation with constant intensity and recovery", "Full recovery gives zero spread; higher intensity raises the spread"})
}

func genCreditIntensityKP3(cid string, kp int) generator.Problem {
	notional := pickInt([]int{100, 1000, 5000, 10000})
	lambdaPct := limit(2, 12)
	recoveryPct := limit(20, 60)
	rPct := limit(1, 6)
	t := limit(1, 5)
	lam := float64(lambdaPct) / 100.0
	rec := float64(recoveryPct) / 100.0
	r := float64(rPct) / 100.0
	lgd := 1.0 - rec
	el := float64(notional) * lgd * lam / (r + lam) * (1.0 - math.Exp(-(r+lam)*float64(t)))
	ans := fmt2(el)
	q := fmt.Sprintf("A bond with notional %d dollars has constant default intensity %d percent per year, recovery rate %d percent and is discounted at %d percent continuously compounded over %d years. What is the expected present value of credit losses LGD times default over the horizon, in dollars rounded to 2 decimal places?", notional, lambdaPct, recoveryPct, rPct, t)
	ex := fmt.Sprintf("Integrating discounted expected loss gives $N(1-R)\\int_0^T e^{-(r+\\lambda)t}\\lambda dt = N(1-R)\\frac{\\lambda}{r+\\lambda}(1-e^{-(r+\\lambda)T}) = %s$ dollars.", ans)
	return mkProblem(cid, "credit_expected_loss_pv", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "lambdaPct": itoa(lambdaPct), "recoveryPct": itoa(recoveryPct), "rPct": itoa(rPct), "T": itoa(t),
	}, finMeta{"USD", "Expected present value of reduced-form credit losses", "Constant risk-free rate, constant intensity and constant loss given default", "With zero recovery and zero discount rate the value equals notional times default probability"})
}

// 50. finmath.rr.monte_carlo_pricing

func genMonteCarloKP1(cid string, kp int) generator.Problem {
	sampleStd := limit(2, 25)
	n := pickInt([]int{100, 225, 400, 900, 1600, 2500})
	se := float64(sampleStd) / math.Sqrt(float64(n))
	ans := fmt4(se)
	q := fmt.Sprintf("A Monte Carlo option price estimator uses %d independent paths and has sample standard deviation %d dollars. What is the standard error of the estimator in dollars, rounded to 4 decimal places?", n, sampleStd)
	ex := fmt.Sprintf("The standard error scales as $1/\\sqrt{n}$: $SE = s/\\sqrt{n} = %d/\\sqrt{%d} = %s$ dollars.", sampleStd, n, ans)
	return mkProblem(cid, "mc_standard_error", kp, q, ans, ex, map[string]string{
		"sampleStd": itoa(sampleStd), "n": itoa(n),
	}, finMeta{"USD", "Monte Carlo estimator standard error", "Independent identically distributed simulated payoffs with finite variance", "Quadrupling paths halves the standard error"})
}

func genMonteCarloKP2(cid string, kp int) generator.Problem {
	varSingle := limit(50, 400)
	rhoPct := pickInt([]int{-80, -60, -50, -40, -20})
	varPair := float64(varSingle) * (1.0 + float64(rhoPct)/100.0) / 2.0
	ans := fmt2(varPair)
	q := fmt.Sprintf("A single-sample Monte Carlo payoff estimator has variance %d and antithetic pairing produces correlation %d percent between paired samples. What is the variance of the average of one antithetic pair, rounded to 2 decimal places?", varSingle, rhoPct)
	ex := fmt.Sprintf("For two samples with variance $%d$ and correlation %d/100, the variance of the pair average is $\\frac{1}{4}(2\\operatorname{Var}+2\\operatorname{Cov}) = \\operatorname{Var}\\frac{1+\\rho}{2} = %s$.", varSingle, rhoPct, ans)
	return mkProblem(cid, "mc_antithetic_variance", kp, q, ans, ex, map[string]string{
		"varSingle": itoa(varSingle), "rhoPct": itoa(rhoPct),
	}, finMeta{"variance", "Variance of an antithetic pair average", "Paired samples from a symmetric driving Gaussian with known correlation", "Correlation minus one eliminates variance; zero correlation gives half single-sample variance"})
}

func genMonteCarloKP3(cid string, kp int) generator.Problem {
	covYX := limit(10, 120)
	varX := limit(50, 400)
	beta := float64(covYX) / float64(varX)
	ans := fmt2(beta)
	q := fmt.Sprintf("A control variate X has covariance %d with the target payoff Y and variance %d. What is the variance-minimizing control variate coefficient beta equal to Cov(Y,X) over Var(X), rounded to 2 decimal places?", covYX, varX)
	ex := fmt.Sprintf("The optimal control variate coefficient is $\\beta^* = \\frac{Cov(Y,X)}{Var(X)} = \\frac{%d}{%d} = %s$.", covYX, varX, ans)
	return mkProblem(cid, "mc_control_variate_beta", kp, q, ans, ex, map[string]string{
		"covYX": itoa(covYX), "varX": itoa(varX),
	}, finMeta{"dimensionless", "Optimal control variate coefficient", "Known covariance between target payoff and control variate with positive variance", "Zero covariance makes the optimal coefficient zero; matching units can give coefficient one"})
}
