package financialmath

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. finmath.fi.compounding

func genCompoundingKP1(cid string, kp int) generator.Problem {
	p := limit(500, 5000)
	rPct := limit(2, 12)
	m := pickInt([]int{2, 4, 12, 365})
	t := limit(1, 10)
	fv := float64(p) * math.Pow(1.0+float64(rPct)/(100.0*float64(m)), float64(m*t))
	ans := fmt2(fv)
	q := fmt.Sprintf("A deposit of %d dollars earns a nominal annual rate of %d percent compounded %d times per year for %d years. What is its future value in dollars, rounded to 2 decimal places?", p, rPct, m, t)
	ex := fmt.Sprintf("The periodic rate is $r/m = %d/(100\\times %d)$ and the number of periods is $mt = %d\\times %d$. Thus $FV = %d(1+\\frac{%d}{100\\times %d})^{%d\\times %d} = %s$ dollars.", rPct, m, m, t, p, rPct, m, m, t, ans)
	return mkProblem(cid, "comp_fv_discrete", kp, q, ans, ex, map[string]string{
		"P": itoa(p), "rPct": itoa(rPct), "m": itoa(m), "t": itoa(t),
	}, finMeta{"USD", "Discrete periodic compounding", "Constant nominal rate and integer compounding periods", "m=1 recovers annual compounding; larger m approaches continuous compounding"})
}

func genCompoundingKP2(cid string, kp int) generator.Problem {
	p := limit(500, 5000)
	rPct := limit(2, 12)
	t := limit(1, 10)
	fv := float64(p) * math.Exp(float64(rPct)*float64(t)/100.0)
	ans := fmt2(fv)
	q := fmt.Sprintf("A deposit of %d dollars earns a continuously compounded rate of %d percent per year for %d years. What is its future value in dollars, rounded to 2 decimal places?", p, rPct, t)
	ex := fmt.Sprintf("Continuous compounding gives $FV = Pe^{rt} = %d e^{%d\\times %d/100} = %s$ dollars.", p, rPct, t, ans)
	return mkProblem(cid, "comp_fv_continuous", kp, q, ans, ex, map[string]string{
		"P": itoa(p), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Continuous exponential compounding", "Constant force of interest over the whole horizon", "r=0 gives FV=P; small r agrees with simple interest to first order"})
}

func genCompoundingKP3(cid string, kp int) generator.Problem {
	rPct := limit(2, 15)
	m := pickInt([]int{2, 4, 12, 365})
	ear := (math.Pow(1.0+float64(rPct)/(100.0*float64(m)), float64(m)) - 1.0) * 100.0
	ans := fmt2(ear)
	q := fmt.Sprintf("A savings account advertises a nominal annual rate of %d percent compounded %d times per year. What is its effective annual rate in percent, rounded to 2 decimal places?", rPct, m)
	ex := fmt.Sprintf("The effective annual rate is $EAR = 100\\left[(1+\\frac{%d}{100\\times %d})^{%d}-1\\right] = %s$ percent.", rPct, m, m, ans)
	return mkProblem(cid, "comp_ear", kp, q, ans, ex, map[string]string{
		"rPct": itoa(rPct), "m": itoa(m),
	}, finMeta{"percent per year", "Effective annual rate from nominal periodic rate", "Same nominal rate and compounding frequency throughout the year", "Continuous limit gives EAR = 100(e^{r/100}-1)"})
}

// 2. finmath.fi.pv_cashflows

func genPVCashflowsKP1(cid string, kp int) generator.Problem {
	c := limit(500, 5000)
	rPct := limit(2, 12)
	t := limit(1, 10)
	pv := float64(c) / math.Pow(1.0+float64(rPct)/100.0, float64(t))
	ans := fmt2(pv)
	q := fmt.Sprintf("A single cash flow of %d dollars arrives in %d years and the annual discount rate is %d percent. What is its present value in dollars, rounded to 2 decimal places?", c, t, rPct)
	ex := fmt.Sprintf("Discounting one cash flow gives $PV = \\frac{%d}{(1+%d/100)^{%d}} = %s$ dollars.", c, rPct, t, ans)
	return mkProblem(cid, "pv_single", kp, q, ans, ex, map[string]string{
		"C": itoa(c), "rPct": itoa(rPct), "t": itoa(t),
	}, finMeta{"USD", "Annual discrete discounting", "Constant annual rate with cash flow at the end of year t", "r=0 gives PV=C; large t drives PV toward zero"})
}

func genPVCashflowsKP2(cid string, kp int) generator.Problem {
	c := limit(100, 2000)
	rPct := limit(2, 12)
	n := limit(2, 20)
	r := float64(rPct) / 100.0
	pv := float64(c) * (1.0 - math.Pow(1.0+r, -float64(n))) / r
	ans := fmt2(pv)
	q := fmt.Sprintf("An ordinary annuity pays %d dollars at the end of each year for %d years and the annual discount rate is %d percent. What is the annuity present value in dollars, rounded to 2 decimal places?", c, n, rPct)
	ex := fmt.Sprintf("The annuity factor is $\\frac{1-(1+%d/100)^{-%d}}{%d/100}$, so $PV = %d\\times\\frac{1-(1+%d/100)^{-%d}}{%d/100} = %s$ dollars.", rPct, n, rPct, c, rPct, n, rPct, ans)
	return mkProblem(cid, "pv_annuity", kp, q, ans, ex, map[string]string{
		"C": itoa(c), "rPct": itoa(rPct), "n": itoa(n),
	}, finMeta{"USD", "Ordinary annuity with end-of-year payments", "Level payments and constant positive discount rate", "r -> 0 gives PV -> nC; n -> infinity gives PV -> C/r"})
}

func genPVCashflowsKP3(cid string, kp int) generator.Problem {
	c0 := limit(1000, 5000)
	c1 := limit(300, 2500)
	c2 := limit(300, 2500)
	rPct := limit(2, 12)
	r := float64(rPct) / 100.0
	npv := -float64(c0) + float64(c1)/(1.0+r) + float64(c2)/math.Pow(1.0+r, 2)
	ans := fmt2(npv)
	q := fmt.Sprintf("A project costs %d dollars today and pays %d dollars after 1 year and %d dollars after 2 years. The annual discount rate is %d percent. What is the net present value in dollars, rounded to 2 decimal places?", c0, c1, c2, rPct)
	ex := fmt.Sprintf("Summing discounted cash flows gives $NPV = -%d + \\frac{%d}{1+%d/100} + \\frac{%d}{(1+%d/100)^2} = %s$ dollars.", c0, c1, rPct, c2, rPct, ans)
	return mkProblem(cid, "npv_two", kp, q, ans, ex, map[string]string{
		"C0": itoa(c0), "C1": itoa(c1), "C2": itoa(c2), "rPct": itoa(rPct),
	}, finMeta{"USD", "Net present value of dated cash flows", "Cash flows are certain and discounted at one constant annual rate", "Zero discount rate gives NPV = -C0 + C1 + C2"})
}

// 3. finmath.fi.bond_pricing

func genBondPricingKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 15)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := coupon*(1.0-math.Pow(1.0+y, -float64(n)))/y + float64(f)*math.Pow(1.0+y, -float64(n))
	ans := fmt2(price)
	q := fmt.Sprintf("An annual-coupon bond has face value %d dollars, coupon rate %d percent and %d years to maturity. If its yield to maturity is %d percent, what is its price in dollars, rounded to 2 decimal places?", f, cPct, n, yPct)
	ex := fmt.Sprintf("Annual coupons are %d dollars, so $P = %d\\frac{1-(1+%d/100)^{-%d}}{%d/100} + \\frac{%d}{(1+%d/100)^{%d}} = %s$ dollars.", int(coupon), int(coupon), yPct, n, yPct, f, yPct, n, ans)
	return mkProblem(cid, "bond_price_annual", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"USD", "Annual coupon discounting at yield to maturity", "Fixed coupon and yield with no default or embedded options", "Coupon equal to yield prices at par; longer maturity raises price sensitivity"})
}

func genBondPricingKP2(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(1, 10)
	y2 := float64(yPct) / 200.0
	periods := 2 * n
	coupon := float64(f) * float64(cPct) / 200.0
	price := coupon*(1.0-math.Pow(1.0+y2, -float64(periods)))/y2 + float64(f)*math.Pow(1.0+y2, -float64(periods))
	ans := fmt2(price)
	q := fmt.Sprintf("A semiannual-coupon bond has face value %d dollars, annual coupon rate %d percent and %d years to maturity. If the semiannually compounded yield is %d percent per year, what is its price in dollars, rounded to 2 decimal places?", f, cPct, n, yPct)
	ex := fmt.Sprintf("There are %d semiannual periods, each coupon is %s dollars and the periodic yield is $%d/200$. Thus $P = %s\\frac{1-(1+%d/200)^{-%d}}{%d/200} + \\frac{%d}{(1+%d/200)^{%d}} = %s$ dollars.", periods, fmt2(coupon), yPct, fmt2(coupon), yPct, periods, yPct, f, yPct, periods, ans)
	return mkProblem(cid, "bond_price_semiannual", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"USD", "Semiannual coupon discounting at nominal yield divided by two", "Coupons occur every half-year and yield is quoted semiannually compounded", "At par the semiannual coupon rate equals the periodic yield"})
}

func genBondPricingKP3(cid string, kp int) generator.Problem {
	f := pickInt([]int{500, 1000, 5000})
	cPct := limit(2, 10)
	dPeriod := pickInt([]int{182, 360, 365})
	dAcc := limit(1, dPeriod-1)
	accrued := float64(f) * float64(cPct) / 100.0 * float64(dAcc) / float64(dPeriod)
	ans := fmt2(accrued)
	q := fmt.Sprintf("A bond with face value %d dollars pays an annual coupon of %d percent. There are %d days in the current coupon period and %d days have elapsed since the last coupon. What is the accrued interest in dollars using the actual-over-period convention, rounded to 2 decimal places?", f, cPct, dPeriod, dAcc)
	ex := fmt.Sprintf("The annual coupon is $%d\\times %d/100$ dollars. Accrued interest prorates it by $%d/%d$, giving $%s$ dollars.", f, cPct, dAcc, dPeriod, ans)
	return mkProblem(cid, "bond_accrued", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "dPeriod": itoa(dPeriod), "dAccrued": itoa(dAcc),
	}, finMeta{"USD", "Linear accrued interest within the coupon period", "Actual days elapsed divided by days in the coupon period", "At coupon date accrued interest is zero; at period end it equals the full coupon"})
}

// 4. finmath.fi.ytm

func genYTMKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	p := limit(f*6/10, f*95/100)
	n := limit(1, 10)
	y := (math.Pow(float64(f)/float64(p), 1.0/float64(n)) - 1.0) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("A zero-coupon bond with face value %d dollars matures in %d years and trades today at %d dollars. What is its annual yield to maturity in percent, rounded to 2 decimal places?", f, n, p)
	ex := fmt.Sprintf("A zero-coupon bond satisfies $P = F/(1+y)^n$, so $y = 100\\left[(%d/%d)^{1/%d}-1\\right] = %s$ percent.", f, p, n, ans)
	return mkProblem(cid, "ytm_zero", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "P": itoa(p), "n": itoa(n),
	}, finMeta{"percent per year", "Annual effective yield to maturity", "Zero-coupon bond held to maturity with no default", "P=F gives y=0; longer maturity reduces the annual yield for a fixed discount"})
}

func genYTMKP2(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	p := limit(f*85/100, f*105/100)
	coupon := float64(f) * float64(cPct) / 100.0
	y := (coupon + float64(f) - float64(p)) / float64(p) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("A one-year bond has face value %d dollars, annual coupon rate %d percent and current price %d dollars. What is its yield to maturity in percent, rounded to 2 decimal places?", f, cPct, p)
	ex := fmt.Sprintf("The coupon is $%d\\times %d/100 = %s$ dollars. With one year remaining, $y = 100\\times\\frac{%s+%d-%d}{%d} = %s$ percent.", f, cPct, fmt2(coupon), fmt2(coupon), f, p, p, ans)
	return mkProblem(cid, "ytm_one_year", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "P": itoa(p),
	}, finMeta{"percent per year", "One-year holding yield including coupon and price convergence", "One remaining coupon date and certain payment", "At par with coupon equal to yield the formula returns the coupon rate"})
}

func genYTMKP3(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	p := limit(f*85/100, f*105/100)
	coupon := float64(f) * float64(cPct) / 100.0
	pf := float64(p)
	x := (coupon + math.Sqrt(coupon*coupon+4.0*pf*(coupon+float64(f)))) / (2.0 * pf)
	y := (x - 1.0) * 100.0
	ans := fmt2(y)
	q := fmt.Sprintf("A two-year annual-coupon bond has face value %d dollars, coupon rate %d percent and price %d dollars. What is its yield to maturity in percent, rounded to 2 decimal places?", f, cPct, p)
	ex := fmt.Sprintf("With coupon $C=%s$ dollars, $P = C/(1+y) + (C+F)/(1+y)^2$. Setting $x=1+y$ gives $%d x^2 - %s x - %s = 0$, so $x = %s$ and $y = %s$ percent.", fmt2(coupon), p, fmt2(coupon), fmt2(coupon+float64(f)), fmt4(x), ans)
	return mkProblem(cid, "ytm_two_year", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "P": itoa(p),
	}, finMeta{"percent per year", "Internal rate of return from annual bond cash flows", "Two dated cash flows and a single positive discount rate", "As price approaches face value the yield approaches the coupon rate"})
}

// 5. finmath.fi.duration

func genDurationKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 8)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := 0.0
	weighted := 0.0
	for t := 1; t <= n; t++ {
		cf := coupon
		if t == n {
			cf += float64(f)
		}
		pv := cf / math.Pow(1.0+y, float64(t))
		price += pv
		weighted += float64(t) * pv
	}
	dur := weighted / price
	ans := fmt2(dur)
	q := fmt.Sprintf("An annual-coupon bond has face value %d dollars, coupon rate %d percent, yield %d percent and %d years to maturity. What is its Macaulay duration in years, rounded to 2 decimal places?", f, cPct, yPct, n)
	ex := fmt.Sprintf("Discount each cash flow at %d percent, weight its time by its present value share and divide by the bond price. The Macaulay duration is $D = \\sum t w_t = %s$ years.", yPct, ans)
	return mkProblem(cid, "duration_macaulay", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"years", "Present-value-weighted average time to cash flows", "Fixed annual cash flows discounted at a flat yield curve", "Zero-coupon limit gives duration equal to maturity; a perpetuity approaches (1+y)/y"})
}

func genDurationKP2(cid string, kp int) generator.Problem {
	dMac := limit(2, 15)
	yPct := limit(2, 12)
	dMod := float64(dMac) / (1.0 + float64(yPct)/100.0)
	ans := fmt2(dMod)
	q := fmt.Sprintf("A bond has Macaulay duration %d years and annual yield to maturity %d percent. What is its modified duration in years, rounded to 2 decimal places?", dMac, yPct)
	ex := fmt.Sprintf("Modified duration is $D_{mod} = D_{Mac}/(1+y) = %d/(1+%d/100) = %s$ years.", dMac, yPct, ans)
	return mkProblem(cid, "duration_modified", kp, q, ans, ex, map[string]string{
		"Dmac": itoa(dMac), "yPct": itoa(yPct),
	}, finMeta{"years", "Modified duration from annual Macaulay duration and yield", "Annual compounding and flat yield shift", "Zero yield leaves modified duration equal to Macaulay duration"})
}

func genDurationKP3(cid string, kp int) generator.Problem {
	dMod := limit(2, 12)
	dyPct := limit(1, 5)
	pctChange := -float64(dMod) * float64(dyPct)
	ans := fmt2(pctChange)
	q := fmt.Sprintf("A bond portfolio has modified duration %d years. If its yield rises by %d percentage points, what is the first-order approximate percentage price change, rounded to 2 decimal places?", dMod, dyPct)
	ex := fmt.Sprintf("The linear duration approximation is $\\frac{\\Delta P}{P} \\approx -D_{mod}\\Delta y = -%d\\times\\frac{%d}{100} = %s$ as a decimal, so the percentage change is %s percent.", dMod, dyPct, fmt4(-float64(dMod)*float64(dyPct)/100.0), ans)
	return mkProblem(cid, "duration_price_move", kp, q, ans, ex, map[string]string{
		"Dmod": itoa(dMod), "dyPct": itoa(dyPct),
	}, finMeta{"percent", "First-order modified-duration price sensitivity", "Small parallel yield shift with unchanged cash flows", "Zero yield change gives zero first-order price change"})
}

// 6. finmath.fi.convexity_immunization

func genConvexityKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	cPct := limit(2, 10)
	yPct := limit(2, 12)
	n := limit(2, 8)
	coupon := float64(f) * float64(cPct) / 100.0
	y := float64(yPct) / 100.0
	price := 0.0
	weighted := 0.0
	for t := 1; t <= n; t++ {
		cf := coupon
		if t == n {
			cf += float64(f)
		}
		price += cf / math.Pow(1.0+y, float64(t))
		weighted += float64(t) * float64(t+1) * cf / math.Pow(1.0+y, float64(t+2))
	}
	conv := weighted / price
	ans := fmt2(conv)
	q := fmt.Sprintf("An annual-coupon bond has face value %d dollars, coupon rate %d percent, yield %d percent and %d years to maturity. What is its annual convexity, rounded to 2 decimal places?", f, cPct, yPct, n)
	ex := fmt.Sprintf("Annual convexity is $C = \\frac{1}{P}\\sum_{t=1}^{%d} \\frac{t(t+1)CF_t}{(1+%d/100)^{t+2}} = %s$.", n, yPct, ans)
	return mkProblem(cid, "convexity_bond", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "cPct": itoa(cPct), "yPct": itoa(yPct), "n": itoa(n),
	}, finMeta{"years squared", "Annual-compounding bond convexity", "Fixed cash flows and flat yield curve", "Convexity is positive for option-free bonds and grows with maturity"})
}

func genConvexityKP2(cid string, kp int) generator.Problem {
	dMod := limit(2, 12)
	conv := limit(2, 20)
	dyPct := limit(1, 5)
	pct := -float64(dMod)*float64(dyPct) + 0.5*float64(conv)*float64(dyPct)*float64(dyPct)/100.0
	ans := fmt2(pct)
	q := fmt.Sprintf("A bond portfolio has modified duration %d years and convexity %d. If yields rise by %d percentage points, what is the duration-plus-convexity estimated percentage price change, rounded to 2 decimal places?", dMod, conv, dyPct)
	ex := fmt.Sprintf("With $\\Delta y = %d/100$, the estimate is $100(-D_{mod}\\Delta y + \\frac{1}{2}C\\Delta y^2) = -%d\\times %d + \\frac{1}{2}\\times %d\\times %d^2/100 = %s$ percent.", dyPct, dMod, dyPct, conv, dyPct, ans)
	return mkProblem(cid, "convexity_price_adjust", kp, q, ans, ex, map[string]string{
		"Dmod": itoa(dMod), "Cx": itoa(conv), "dyPct": itoa(dyPct),
	}, finMeta{"percent", "Second-order Taylor price sensitivity", "Parallel yield shift with fixed duration and convexity", "At zero yield change both terms vanish; convexity adds a positive correction"})
}

func genConvexityKP3(cid string, kp int) generator.Problem {
	d1 := limit(2, 6)
	d2 := limit(9, 15)
	dl := limit(d1+1, d2-1)
	w1 := float64(d2-dl) / float64(d2-d1) * 100.0
	ans := fmt2(w1)
	q := fmt.Sprintf("A liability portfolio has duration %d years. Two immunizing bonds have durations %d years and %d years. What percentage of portfolio value must be placed in the first bond to match the liability duration, rounded to 2 decimal places?", dl, d1, d2)
	ex := fmt.Sprintf("Duration matching requires $w_1(%d)+(1-w_1)(%d)=%d$, so $w_1 = \\frac{%d-%d}{%d-%d} = %s$ as a decimal, which equals %s percent.", d1, d2, dl, d2, dl, d2, d1, fmt4(float64(d2-dl)/float64(d2-d1)), ans)
	return mkProblem(cid, "immunization_weight", kp, q, ans, ex, map[string]string{
		"D1": itoa(d1), "D2": itoa(d2), "DL": itoa(dl),
	}, finMeta{"percent of portfolio", "Two-bond duration immunization", "Two positive-duration bonds bracket the liability duration", "Liability duration equal to D1 gives w1=100 percent; equal to D2 gives w1=0"})
}

// 7. finmath.fi.spot_rates

func genSpotRatesKP1(cid string, kp int) generator.Problem {
	f := pickInt([]int{100, 500, 1000})
	sPct := limit(2, 10)
	t := limit(1, 10)
	price := float64(f) / math.Pow(1.0+float64(sPct)/100.0, float64(t))
	ans := fmt2(price)
	q := fmt.Sprintf("A zero-coupon bond with face value %d dollars matures in %d years. The %d-year spot rate is %d percent compounded annually. What is the bond price in dollars, rounded to 2 decimal places?", f, t, t, sPct)
	ex := fmt.Sprintf("The spot discount factor is $(1+%d/100)^{-%d}$, so $P = %d(1+%d/100)^{-%d} = %s$ dollars.", sPct, t, f, sPct, t, ans)
	return mkProblem(cid, "spot_zero_price", kp, q, ans, ex, map[string]string{
		"F": itoa(f), "sPct": itoa(sPct), "t": itoa(t),
	}, finMeta{"USD", "Annual spot-rate discounting", "Zero-coupon default-free bond held to maturity", "s=0 gives price equal to face value; higher rate or maturity lowers price"})
}

func genSpotRatesKP2(cid string, kp int) generator.Problem {
	s1Pct := limit(2, 10)
	cPct := limit(2, 10)
	c := float64(cPct)
	s1 := float64(s1Pct) / 100.0
	denom := 100.0 - c/(1.0+s1)
	s2 := (math.Sqrt((100.0+c)/denom) - 1.0) * 100.0
	ans := fmt2(s2)
	q := fmt.Sprintf("A 1-year zero-coupon bond yields a spot rate of %d percent and a 2-year annual-coupon par bond has coupon rate %d percent and trades at face value 100. What is the 2-year spot rate in percent, rounded to 2 decimal places?", s1Pct, cPct)
	ex := fmt.Sprintf("Par pricing gives $100 = \\frac{%d}{1+%d/100} + \\frac{100+%d}{(1+s_2)^2}$. Solving yields $(1+s_2)^2 = \\frac{100+%d}{100-%d/(1+%d/100)}$ and $s_2 = %s$ percent.", cPct, s1Pct, cPct, cPct, cPct, s1Pct, ans)
	return mkProblem(cid, "spot_bootstrap_s2", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "cPct": itoa(cPct),
	}, finMeta{"percent per year", "Bootstrapping the 2-year spot rate from a par bond", "Annual coupons and default-free par bond pricing", "If the par coupon equals the 1-year spot rate the 2-year spot rate matches it"})
}

func genSpotRatesKP3(cid string, kp int) generator.Problem {
	dPct := limit(78, 98)
	t := limit(1, 5)
	s := (math.Pow(100.0/float64(dPct), 1.0/float64(t)) - 1.0) * 100.0
	ans := fmt2(s)
	q := fmt.Sprintf("A zero-coupon bond paying face value 100 dollars at maturity in %d years trades today at %d dollars. What is the implied annual spot rate in percent, rounded to 2 decimal places?", t, dPct)
	ex := fmt.Sprintf("From $%d = 100/(1+s)^{%d}$ we get $s = 100\\left[(100/%d)^{1/%d}-1\\right] = %s$ percent.", dPct, t, dPct, t, ans)
	return mkProblem(cid, "spot_from_discount", kp, q, ans, ex, map[string]string{
		"dPct": itoa(dPct), "t": itoa(t),
	}, finMeta{"percent per year", "Annual spot rate implied by a zero-coupon price", "Positive discount factor below par and annual compounding", "Price approaching 100 gives a spot rate approaching zero; longer t dampens the annualized rate"})
}

// 8. finmath.fi.forward_rates

func genForwardRatesKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	f := (math.Pow(1.0+s2, 2)/(1.0+s1) - 1.0) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("The 1-year spot rate is %d percent and the 2-year spot rate is %d percent, both annual. What is the implied 1-year forward rate one year from today in percent, rounded to 2 decimal places?", s1Pct, s2Pct)
	ex := fmt.Sprintf("No-arbitrage requires $(1+%d/100)(1+f)=(1+%d/100)^2$, so $f = 100\\left[(1+%d/100)^2/(1+%d/100)-1\\right] = %s$ percent.", s1Pct, s2Pct, s2Pct, s1Pct, ans)
	return mkProblem(cid, "forward_1y1y", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"percent per year", "Annual discrete compounding no-arbitrage forward rate", "Default-free zero-coupon rates with annual compounding", "Flat spot curve gives a forward rate equal to the spot rate"})
}

func genForwardRatesKP2(cid string, kp int) generator.Problem {
	t1 := limit(1, 3)
	t2 := limit(t1+1, 6)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	s1 := float64(s1Pct) / 100.0
	s2 := float64(s2Pct) / 100.0
	f := (math.Pow((math.Pow(1.0+s2, float64(t2))/math.Pow(1.0+s1, float64(t1))), 1.0/float64(t2-t1)) - 1.0) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("The %d-year spot rate is %d percent and the %d-year spot rate is %d percent, both annual. What is the implied forward rate for the period from year %d to year %d in percent, rounded to 2 decimal places?", t1, s1Pct, t2, s2Pct, t1, t2)
	ex := fmt.Sprintf("Equating growth factors gives $(1+%d/100)^{%d}(1+f)^{%d}=(1+%d/100)^{%d}$, hence $f = %s$ percent.", s1Pct, t1, t2-t1, s2Pct, t2, ans)
	return mkProblem(cid, "forward_general", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "t1": itoa(t1), "t2": itoa(t2),
	}, finMeta{"percent per year", "Annual discrete compounding forward rate over an intermediate interval", "Zero-coupon rates at two maturities with no arbitrage", "When t2-t1=1 this reduces to the standard 1-year forward formula"})
}

func genForwardRatesKP3(cid string, kp int) generator.Problem {
	t1 := limit(1, 2)
	t2 := limit(t1+1, 6)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	price := 100.0 * math.Pow(1.0+float64(s1Pct)/100.0, float64(t1)) / math.Pow(1.0+float64(s2Pct)/100.0, float64(t2))
	ans := fmt2(price)
	q := fmt.Sprintf("The %d-year spot rate is %d percent and the %d-year spot rate is %d percent, both annual. What is the no-arbitrage forward price today of a zero-coupon bond that pays 100 dollars at year %d and is purchased at year %d, rounded to 2 decimal places?", t1, s1Pct, t2, s2Pct, t2, t1)
	ex := fmt.Sprintf("The forward zero price equals $100(1+%d/100)^{%d}/(1+%d/100)^{%d} = %s$ dollars by no-arbitrage.", s1Pct, t1, s2Pct, t2, ans)
	return mkProblem(cid, "forward_zero_price", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "t1": itoa(t1), "t2": itoa(t2),
	}, finMeta{"USD", "No-arbitrage forward price of a zero-coupon bond", "Default-free annual spot rates and a fixed-forward contract", "If the spot curve is flat the forward price equals the spot price"})
}

// 9. finmath.fi.interest_rate_swaps

func genSwapsKP1(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	df1 := 1.0 / (1.0 + float64(s1Pct)/100.0)
	df2 := 1.0 / math.Pow(1.0+float64(s2Pct)/100.0, 2)
	par := (1.0 - df2) / (df1 + df2) * 100.0
	ans := fmt2(par)
	q := fmt.Sprintf("The 1-year spot rate is %d percent and the 2-year spot rate is %d percent, both annual. What is the annual par swap rate for a 2-year interest rate swap in percent, rounded to 2 decimal places?", s1Pct, s2Pct)
	ex := fmt.Sprintf("The discount factors are $d_1 = 1/(1+%d/100)$ and $d_2 = 1/(1+%d/100)^2$. The par swap rate is $100(1-d_2)/(d_1+d_2) = %s$ percent.", s1Pct, s2Pct, ans)
	return mkProblem(cid, "swap_par_2y", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"percent per year", "Annual fixed versus floating par swap rate", "Default-free discounting with annual payment dates and no spread", "Flat curve gives par swap rate equal to the spot rate"})
}

func genSwapsKP2(cid string, kp int) generator.Problem {
	notional := pickInt([]int{1000, 5000, 10000, 100000})
	cPct := limit(2, 8)
	s1Pct := limit(1, 10)
	s2Pct := limit(s1Pct+1, s1Pct+8)
	df1 := 1.0 / (1.0 + float64(s1Pct)/100.0)
	df2 := 1.0 / math.Pow(1.0+float64(s2Pct)/100.0, 2)
	c := float64(cPct) / 100.0
	val := float64(notional) * (1.0 - c*df1 - (1.0+c)*df2)
	ans := fmt2(val)
	q := fmt.Sprintf("A 2-year interest rate swap on notional %d dollars has the fixed-rate payer paying %d percent annually and receiving floating. The 1-year and 2-year spot rates are %d percent and %d percent. What is the swap value to the fixed-rate payer at inception in dollars, rounded to 2 decimal places?", notional, cPct, s1Pct, s2Pct)
	ex := fmt.Sprintf("The floating leg is worth the notional and the fixed leg is worth $N[c d_1 + (1+c)d_2]$. Thus $V = %d[1 - %d\\times d_1 - (1+%d/100)d_2] = %s$ dollars with $d_1 = 1/(1+%d/100)$ and $d_2 = 1/(1+%d/100)^2$.", notional, cPct, cPct, ans, s1Pct, s2Pct)
	return mkProblem(cid, "swap_value_fixed_payer", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "cPct": itoa(cPct), "s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct),
	}, finMeta{"USD", "Swap value as floating leg minus fixed leg", "Two annual settlement dates on default-free discount factors", "Fixed coupon equal to the par swap rate gives zero value at inception"})
}

func genSwapsKP3(cid string, kp int) generator.Problem {
	notional := limit(100, 1000) * 1000
	cPct := limit(1, 9)
	fPct := limit(1, 10)
	days := pickInt([]int{90, 180, 270, 360})
	net := float64(notional) * float64(fPct-cPct) / 100.0 * float64(days) / 360.0
	ans := fmt2(net)
	q := fmt.Sprintf("A swap on notional %d dollars has a fixed rate of %d percent and a floating rate of %d percent for a %d-day accrual period on an actual/360 basis. What is the net payment received by the fixed-rate payer in dollars, rounded to 2 decimal places?", notional, cPct, fPct, days)
	ex := fmt.Sprintf("The fixed-rate payer receives floating and pays fixed, so the net cash flow is $%d\\times(%d-%d)/100\\times %d/360 = %s$ dollars.", notional, fPct, cPct, days, ans)
	return mkProblem(cid, "swap_net_payment", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "cPct": itoa(cPct), "fPct": itoa(fPct), "days": itoa(days),
	}, finMeta{"USD", "Single-period swap settlement on actual/360", "One accrual period with fixed and floating rates known", "Floating equal to fixed gives zero net payment; a negative value means the fixed payer owes"})
}

// 10. finmath.fi.fra_futures

func genFRAKP1(cid string, kp int) generator.Problem {
	notional := pickInt([]int{500000, 1000000, 2000000, 5000000})
	rkPct := limit(1, 8)
	rmPct := limit(rkPct+1, rkPct+4)
	days := pickInt([]int{90, 180, 270, 360})
	dt := float64(days) / 360.0
	settle := float64(notional) * (float64(rmPct-rkPct) / 100.0) * dt / (1.0 + float64(rmPct)/100.0*dt)
	ans := fmt2(settle)
	q := fmt.Sprintf("A forward rate agreement on notional %d dollars sets a fixed rate of %d percent for %d days on an actual/360 basis. At settlement the market rate is %d percent. The long position receives floating and pays fixed. What is the settlement received by the long in dollars, rounded to 2 decimal places?", notional, rkPct, days, rmPct)
	ex := fmt.Sprintf("The un-discounted gain is $N(R_m-R_k)\\frac{d}{360} = %d\\times(%d-%d)/100\\times %d/360$. Discounting to settlement gives $\\frac{%d\\times(%d-%d)/100\\times %d/360}{1+%d/100\\times %d/360} = %s$ dollars.", notional, rmPct, rkPct, days, notional, rmPct, rkPct, days, rmPct, days, ans)
	return mkProblem(cid, "fra_settlement", kp, q, ans, ex, map[string]string{
		"N": itoa(notional), "rkPct": itoa(rkPct), "rmPct": itoa(rmPct), "days": itoa(days),
	}, finMeta{"USD", "Forward rate agreement cash settlement on actual/360", "Single accrual period with positive gain to the long position", "When market equals contract rate the settlement is zero; a 1 basis point move scales with notional and days"})
}

func genFRAKP2(cid string, kp int) generator.Problem {
	q := limit(90, 98)
	notional := limit(1, 10) * 500000
	interest := float64(notional) * float64(100-q) / 100.0 * 90.0 / 360.0
	ans := fmt2(interest)
	qtext := fmt.Sprintf("A 90-day Eurodollar futures contract quotes a price of %d. Using the convention that the implied rate equals 100 minus the quote in percent, what is the implied 90-day interest on a notional of %d dollars on an actual/360 basis, rounded to 2 decimal places?", q, notional)
	ex := fmt.Sprintf("The implied simple rate is $100-%d = %d$ percent. For 90 days on actual/360 the interest is $%d\\times %d/100\\times 90/360 = %s$ dollars.", q, 100-q, notional, 100-q, ans)
	return mkProblem(cid, "fra_eurodollar_interest", kp, qtext, ans, ex, map[string]string{
		"Q": itoa(q), "N": itoa(notional),
	}, finMeta{"USD", "Eurodollar futures implied rate and actual/360 accrual", "90-day money-market period with linear accrual", "A quote 0.01 higher lowers the implied rate by 1 basis point"})
}

func genFRAKP3(cid string, kp int) generator.Problem {
	s1Pct := limit(1, 8)
	s2Pct := limit(s1Pct+1, s1Pct+6)
	d1 := limit(1, 3) * 90
	d2 := d1 + limit(1, 3)*90
	a := 1.0 + float64(s1Pct)/100.0*float64(d1)/360.0
	b := 1.0 + float64(s2Pct)/100.0*float64(d2)/360.0
	f := (b/a - 1.0) * 360.0 / float64(d2-d1) * 100.0
	ans := fmt2(f)
	q := fmt.Sprintf("The %d-day money-market spot rate is %d percent and the %d-day spot rate is %d percent on an actual/360 basis. What is the implied simple forward rate for the period from day %d to day %d in percent, rounded to 2 decimal places?", d1, s1Pct, d2, s2Pct, d1, d2)
	ex := fmt.Sprintf("No-arbitrage equates growth factors: $(1+%d/100\\times %d/360)(1+f\\times %d/360)=1+%d/100\\times %d/360$. Solving gives $f = %s$ percent.", s1Pct, d1, d2-d1, s2Pct, d2, ans)
	return mkProblem(cid, "fra_implied_forward", kp, q, ans, ex, map[string]string{
		"s1Pct": itoa(s1Pct), "s2Pct": itoa(s2Pct), "d1": itoa(d1), "d2": itoa(d2),
	}, finMeta{"percent per year", "Simple actual/360 forward rate agreement rate", "Money-market accrual with no compounding inside each period", "Upward sloping spot rates produce a forward rate above the longer spot rate"})
}
