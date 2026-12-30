package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 31. sigctrl.cc.feedback_sensitivity

func genFeedbackSensitivityKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 80)
	fb := limit(1, 10)
	ans := fmt2(float64(gain) / float64(1+gain*fb))
	q := fmt.Sprintf("A negative-feedback loop has forward DC gain $G = %d$ and feedback gain $H = %d$. Find the closed-loop DC gain $T = G/(1 + GH)$ rounded to 2 decimal places.", gain, fb)
	ex := fmt.Sprintf("Substituting gives $T = \\frac{%d}{1 + %d \\times %d} = \\frac{%d}{%d} = %s$.", gain, gain, fb, gain, 1+gain*fb, ans)
	return mkProblem(cid, "fb_closed_gain", kp, q, ans, ex, meta("gain", "output/input", "negative feedback subtracts the return signal", "(s, T(s))", "stable loop with positive constant gains", "large loop gain makes T approach 1/H"), map[string]string{"G": strconv.Itoa(gain), "H": strconv.Itoa(fb)})
}

func genFeedbackSensitivityKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 25)
	fb := limit(1, 4)
	ans := fmt2(1.0 / float64(1+gain*fb))
	q := fmt.Sprintf("A unity negative-feedback loop has forward DC gain $G = %d$ and feedback gain $H = %d$. Find the sensitivity $S = 1/(1 + GH)$ rounded to 2 decimal places.", gain, fb)
	ex := fmt.Sprintf("The loop gain is $GH = %d \\times %d = %d$, so $S = \\frac{1}{1 + %d} = %s$.", gain, fb, gain*fb, gain*fb, ans)
	return mkProblem(cid, "fb_sensitivity_dc", kp, q, ans, ex, meta("sensitivity", "dimensionless", "sensitivity is reciprocal of one plus loop gain", "(s, S(s))", "stable unity-gain feedback with positive gains", "large loop gain drives sensitivity toward zero"), map[string]string{"G": strconv.Itoa(gain), "H": strconv.Itoa(fb)})
}

func genFeedbackSensitivityKP3(cid string, kp int) generator.Problem {
	plant := limit(1, 40)
	ctrl := limit(1, 20)
	dist := limit(1, 20)
	val := float64(plant*dist) / float64(1+plant*ctrl)
	ans := fmt2(val)
	q := fmt.Sprintf("A plant with DC gain $P = %d$ is controlled by a controller with DC gain $C = %d$ in unity negative feedback. A constant disturbance of amplitude %d enters at the plant input. Find the steady disturbance contribution to the output rounded to 2 decimal places.", plant, ctrl, dist)
	ex := fmt.Sprintf("The disturbance-to-output transfer function is $\\frac{P}{1 + PC}$, so the steady output is $\\frac{%d \\times %d}{1 + %d \\times %d} = %s$.", plant, dist, plant, ctrl, ans)
	return mkProblem(cid, "fb_disturbance_gain", kp, q, ans, ex, meta("output units", "output amplitude", "disturbance at plant input is attenuated by one plus loop gain", "(s, Y(s))", "stable linear loop with constant disturbance and positive gains", "increasing controller gain lowers the disturbance pass-through"), map[string]string{"P": strconv.Itoa(plant), "C": strconv.Itoa(ctrl), "D": strconv.Itoa(dist)})
}

// 32. sigctrl.cc.steady_state_error

func genSteadyStateErrorKP1(cid string, kp int) generator.Problem {
	kv := limit(1, 100)
	step := limit(1, 12)
	ans := fmt2(float64(step) / float64(1+kv))
	q := fmt.Sprintf("A unity-feedback type-0 plant has $G(s) = \\frac{%d}{s + 1}$ and is driven by a step input of height %d. Find the steady-state tracking error rounded to 2 decimal places.", kv, step)
	ex := fmt.Sprintf("For a type-0 plant the position error constant is $K_p = \\lim_{s\\to0}G(s) = %d$. The step error is $e_{ss} = \\frac{%d}{1 + K_p} = %s$.", kv, step, ans)
	return mkProblem(cid, "sse_type0_step", kp, q, ans, ex, meta("output units", "error amplitude", "unity feedback error is reference minus output", "(s, E(s))", "stable type-0 plant with proportional DC gain", "infinite DC gain drives type-0 step error to zero"), map[string]string{"K": strconv.Itoa(kv), "step": strconv.Itoa(step)})
}

func genSteadyStateErrorKP2(cid string, kp int) generator.Problem {
	kv := limit(2, 100)
	slope := limit(1, 12)
	ans := fmt2(float64(slope) / float64(kv))
	q := fmt.Sprintf("A unity-feedback type-1 plant has $G(s) = \\frac{%d}{s(s + 1)}$ and is driven by a ramp input $r(t) = %d t$. Find the steady-state tracking error rounded to 2 decimal places.", kv, slope)
	ex := fmt.Sprintf("The velocity error constant is $K_v = \\lim_{s\\to0}sG(s) = %d$. A ramp of slope %d produces $e_{ss} = \\frac{%d}{K_v} = %s$.", kv, slope, slope, ans)
	return mkProblem(cid, "sse_type1_ramp", kp, q, ans, ex, meta("output units", "error amplitude", "unity feedback ramp error equals slope divided by velocity constant", "(s, E(s))", "stable type-1 plant tracking a finite-slope ramp", "adding a second integrator gives zero ramp error"), map[string]string{"K": strconv.Itoa(kv), "R": strconv.Itoa(slope)})
}

func genSteadyStateErrorKP3(cid string, kp int) generator.Problem {
	ka := limit(2, 100)
	scale := limit(1, 10)
	ans := fmt2(float64(scale) / float64(ka))
	q := fmt.Sprintf("A unity-feedback type-2 plant has $G(s) = \\frac{%d}{s^2(s + 1)}$ and is driven by the parabolic input $r(t) = %d t^2/2$. Find the steady-state tracking error rounded to 2 decimal places.", ka, scale)
	ex := fmt.Sprintf("The acceleration error constant is $K_a = \\lim_{s\\to0}s^2G(s) = %d$. The parabolic error is $e_{ss} = \\frac{%d}{K_a} = %s$.", ka, scale, ans)
	return mkProblem(cid, "sse_type2_parabola", kp, q, ans, ex, meta("output units", "error amplitude", "unity feedback parabolic error equals scale divided by acceleration constant", "(s, E(s))", "stable type-2 plant tracking a quadratic input", "adding a third integrator removes parabolic error"), map[string]string{"K": strconv.Itoa(ka), "C": strconv.Itoa(scale)})
}

// 33. sigctrl.cc.routh_hurwitz

func genRouthHurwitzKP1(cid string, kp int) generator.Problem {
	a2 := limit(1, 20)
	a1 := limit(1, 20)
	ans := a2 * a1
	q := fmt.Sprintf("A closed-loop characteristic polynomial is $s^3 + %d s^2 + %d s + K$. Find the critical gain $K$ at which the Routh first column becomes zero and the pair of roots reaches the imaginary axis.", a2, a1)
	ex := fmt.Sprintf("The Routh array has first-column entries $1$, $%d$ and $\\frac{%d \\times %d - K}{%d}$. Setting the third entry to zero gives $K = %d \\times %d = %d$.", a2, a2, a1, a2, a2, a1, ans)
	return mkProblem(cid, "routh_third_critical_k", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "stability requires every first-column entry to have the same sign", "(s, characteristic polynomial)", "monic cubic with positive quadratic and linear coefficients", "smaller K keeps all roots in the left half-plane when the fixed coefficients are positive"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1)})
}

func genRouthHurwitzKP2(cid string, kp int) generator.Problem {
	a2 := limit(2, 15)
	a1 := limit(1, 20)
	a0 := limit(1, 40)
	val := float64(a2*a1-a0) / float64(a2)
	ans := fmt2(val)
	q := fmt.Sprintf("A third-order polynomial is $s^3 + %d s^2 + %d s + %d$. Find the first-column entry $b_1 = (a_2 a_1 - a_0)/a_2$ of its $s^1$ Routh row rounded to 2 decimal places.", a2, a1, a0)
	ex := fmt.Sprintf("Substituting the coefficients gives $b_1 = \\frac{%d \\times %d - %d}{%d} = \\frac{%d}{%d} = %s$.", a2, a1, a0, a2, a2*a1-a0, a2, ans)
	return mkProblem(cid, "routh_first_column_entry", kp, q, ans, ex, meta("coefficient", "polynomial coefficient", "Routh array assumes a positive leading coefficient", "(s, polynomial)", "monic cubic with positive leading coefficient", "zero b1 indicates marginal stability with imaginary-axis roots"), map[string]string{"a2": strconv.Itoa(a2), "a1": strconv.Itoa(a1), "a0": strconv.Itoa(a0)})
}

func genRouthHurwitzKP3(cid string, kp int) generator.Problem {
	a := limit(1, 10)
	b := limit(1, 10)
	ans := a * b * (a + b)
	q := fmt.Sprintf("A unity-feedback loop has plant $G(s) = \\frac{K}{s(s + %d)(s + %d)}$. Find the maximum gain $K_{\\max}$ for closed-loop stability.", a, b)
	ex := fmt.Sprintf("The characteristic polynomial is $s^3 + %d s^2 + %d s + K$. The Routh condition requires $K < (%d)(%d)(%d + %d) = %d$.", a+b, a*b, a, b, a, b, ans)
	return mkProblem(cid, "routh_gain_margin", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "positive K and positive coefficients make the Routh inequality sharp", "(s, characteristic polynomial)", "loop with two stable plant poles and one integrator", "raising either pole time constant increases the stability margin"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

// 34. sigctrl.cc.root_locus

func genRootLocusKP1(cid string, kp int) generator.Problem {
	p := limit(1, 15)
	q := limit(1, 15)
	z := limit(1, 15)
	val := float64(z-p-q) / 2.0
	ans := fmt2(val)
	qstr := fmt.Sprintf("A root-locus plot has open-loop poles at $s = 0$, $s = -%d$ and $s = -%d$ with one open-loop zero at $s = -%d$. Find the centroid of the asymptotes rounded to 2 decimal places.", p, q, z)
	ex := fmt.Sprintf("With $n = 3$ poles and $m = 1$ zero, the centroid is $\\sigma_a = \\frac{\\sum p_i - \\sum z_i}{n - m} = \\frac{0 - %d - %d + %d}{2} = %s$.", p, q, z, ans)
	return mkProblem(cid, "rl_centroid", kp, qstr, ans, ex, meta("1/s", "rate", "centroid uses pole locations minus zero locations divided by n minus m", "(s, root locus)", "three real poles and one real zero", "placing the zero far left shifts the centroid left"), map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(q), "z": strconv.Itoa(z)})
}

func genRootLocusKP2(cid string, kp int) generator.Problem {
	n := limit(2, 7)
	m := limit(0, n-1)
	branches := n - m
	k := limit(0, branches-1)
	val := float64(2*k+1) * 180.0 / float64(branches)
	ans := fmt2(val)
	q := fmt.Sprintf("An open-loop transfer function has %d poles and %d zeros. Find the angle in degrees of root-locus asymptote branch index %d, where branch zero corresponds to $k = 0$ and the angle is $(2k+1)180^\\circ/(n-m)$, rounded to 2 decimal places.", n, m, k)
	ex := fmt.Sprintf("There are $n - m = %d$ asymptotes. For $k = %d$ the angle is $\\frac{(2 \\times %d + 1)180^\\circ}{%d} = %s^\\circ$.", branches, k, k, branches, ans)
	return mkProblem(cid, "rl_asymptote_angle", kp, q, ans, ex, meta("deg", "angle", "asymptotes are spaced evenly around the centroid", "(s, root locus)", "n poles and m zeros with n > m", "more branches reduce the angular spacing between adjacent asymptotes"), map[string]string{"n": strconv.Itoa(n), "m": strconv.Itoa(m), "k": strconv.Itoa(k)})
}

func genRootLocusKP3(cid string, kp int) generator.Problem {
	p := limit(1, 10)
	q := p + limit(1, 10)
	r := q + limit(1, 10)
	ans := (r - p) * (r - q)
	qstr := fmt.Sprintf("A root-locus plot has open-loop transfer function $L(s) = \\frac{K}{(s + %d)(s + %d)}$ with a test point $s = -%d$ on the real axis between the poles. Using the magnitude condition, find the gain $K$ at that point.", p, q, r)
	ex := fmt.Sprintf("The magnitude condition requires $K = |s + %d||s + %d|$ at $s = -%d$, so $K = (%d - %d)(%d - %d) = %d$.", p, q, r, r, p, r, q, ans)
	return mkProblem(cid, "rl_real_axis_gain", kp, qstr, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "magnitude condition is |L(s)| = 1 along the locus", "(s, root locus)", "two real left-half-plane poles and real test point", "a test point at a pole makes the required gain vanish"), map[string]string{"p": strconv.Itoa(p), "q": strconv.Itoa(q), "r": strconv.Itoa(r)})
}

// 35. sigctrl.cc.bode_plots

func genBodePlotsKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 50)
	ratio10 := limit(1, 20)
	ratio := float64(ratio10) / 10.0
	ratioStr := fmtClean(ratio)
	val := 20.0 * math.Log10(float64(gain)/math.Sqrt(1.0+ratio*ratio))
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order low-pass system is $H(s) = \\frac{%d}{1 + s/\\omega_c}$. Find the exact magnitude in dB at $\\omega = %s\\omega_c$ rounded to 2 decimal places.", gain, ratioStr)
	ex := fmt.Sprintf("At the stated frequency the magnitude is $\\frac{%d}{\\sqrt{1 + %s^2}}$, so $20\\log_{10}$ of that value is $%s$ dB.", gain, ratioStr, ans)
	return mkProblem(cid, "bode_first_order_db", kp, q, ans, ex, meta("dB", "decibels", "20 log10 of linear magnitude", "(omega, |H(j omega)|)", "minimum-phase first-order low-pass filter in its passband-to-stopband transition", "at the corner frequency the exact response is 3 dB below the DC value"), map[string]string{"K": strconv.Itoa(gain), "ratio": ratioStr})
}

func genBodePlotsKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 50)
	ratio := limit(2, 20)
	val := 20.0 * math.Log10(float64(gain)/float64(ratio))
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order low-pass system has DC gain %d and corner frequency $\\omega_c$. Using the high-frequency magnitude asymptote $|H| \\approx K\\omega_c/\\omega$, find the asymptotic magnitude in dB at $\\omega = %d\\omega_c$ rounded to 2 decimal places.", gain, ratio)
	ex := fmt.Sprintf("The high-frequency asymptote gives $|H| \\approx \\frac{%d}{%d} = %s$, so in dB the value is $20\\log_{10}(%s) = %s$ dB.", gain, ratio, fmtClean(float64(gain)/float64(ratio)), fmtClean(float64(gain)/float64(ratio)), ans)
	return mkProblem(cid, "bode_asymptote_db", kp, q, ans, ex, meta("dB", "decibels", "straight-line Bode asymptote beyond the corner frequency", "(omega, |H(j omega)|)", "frequency at least one octave above the corner", "at the corner the asymptote crosses the actual response"), map[string]string{"K": strconv.Itoa(gain), "ratio": strconv.Itoa(ratio)})
}

func genBodePlotsKP3(cid string, kp int) generator.Problem {
	fc := limit(1, 50)
	f := limit(1, 200)
	val := -math.Atan(float64(f)/float64(fc)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order low-pass system has corner frequency %d Hz. Find the phase shift in degrees at %d Hz rounded to 2 decimal places.", fc, f)
	ex := fmt.Sprintf("For $H(s) = K/(1 + s/\\omega_c)$ the phase is $-\\arctan(f/f_c) = -\\arctan(%d/%d)$. Converting to degrees gives $%s^\\circ$.", f, fc, ans)
	return mkProblem(cid, "bode_phase_deg", kp, q, ans, ex, meta("deg", "angle", "phase is negative for a causal low-pass lag", "(f, phase)", "minimum-phase first-order low-pass filter", "at the corner frequency the phase equals -45 degrees"), map[string]string{"fc": strconv.Itoa(fc), "f": strconv.Itoa(f)})
}

// 36. sigctrl.cc.nyquist_stability

func genNyquistStabilityKP1(cid string, kp int) generator.Problem {
	p := limit(0, 20)
	z := limit(0, 15)
	ans := z - p
	q := fmt.Sprintf("A Nyquist analysis uses $Z = P + N$, where $P$ is the number of open-loop right-half-plane poles, $Z$ is the number of closed-loop right-half-plane poles and $N$ is the number of clockwise encirclements of $-1$. For $P = %d$ and desired $Z = %d$, find the required clockwise encirclement count $N$.", p, z)
	ex := fmt.Sprintf("Rearranging $Z = P + N$ gives $N = Z - P = %d - %d = %d$.", z, p, ans)
	return mkProblem(cid, "nyq_encirclements_needed", kp, q, strconv.Itoa(ans), ex, meta("encirclements", "count", "positive N counts clockwise encirclements of -1", "(s, L(s))", "closed contour encloses the right half-plane", "an open-loop stable plant needs zero encirclements for closed-loop stability"), map[string]string{"P": strconv.Itoa(p), "Z": strconv.Itoa(z)})
}

func genNyquistStabilityKP2(cid string, kp int) generator.Problem {
	p := limit(0, 20)
	n := limit(-p, 5)
	z := p + n
	q := fmt.Sprintf("An open-loop system has $P = %d$ right-half-plane poles. Its Nyquist plot of $L(s)$ encircles $-1$ with clockwise count $N = %d$. Using $Z = P + N$, find the number of closed-loop right-half-plane poles $Z$.", p, n)
	ex := fmt.Sprintf("Substituting into the Nyquist criterion gives $Z = %d + (%d) = %d$.", p, n, z)
	return mkProblem(cid, "nyq_result_poles", kp, q, strconv.Itoa(z), ex, meta("poles", "count", "clockwise encirclements are positive in the stated convention", "(s, L(s))", "Nyquist contour maps the imaginary axis and a large right-half-plane semicircle", "no encirclements leaves the closed-loop RHP pole count equal to the open-loop count"), map[string]string{"P": strconv.Itoa(p), "N": strconv.Itoa(n)})
}

func genNyquistStabilityKP3(cid string, kp int) generator.Problem {
	p := limit(1, 250)
	ans := p
	q := fmt.Sprintf("An open-loop transfer function $L(s) = \\frac{K}{s - %d}$ has one right-half-plane pole. With negative unity feedback, find the critical gain $K$ at which the closed-loop pole crosses the imaginary axis.", p)
	ex := fmt.Sprintf("The closed-loop characteristic polynomial is $s - %d + K = 0$, whose root is $s = %d - K$. The root crosses zero at $K = %d$.", p, p, ans)
	return mkProblem(cid, "nyq_unstable_pole_threshold", kp, q, strconv.Itoa(ans), ex, meta("gain", "dimensionless", "negative feedback stabilizes only when loop gain exceeds the RHP pole magnitude", "(s, L(s))", "one unstable open-loop pole with constant gain", "gain below the threshold leaves one closed-loop RHP pole"), map[string]string{"p": strconv.Itoa(p)})
}

// 37. sigctrl.cc.gain_phase_margins

func genGainPhaseMarginsKP1(cid string, kp int) generator.Problem {
	a := limit(1, 20)
	wc := limit(1, 20)
	val := 90.0 - math.Atan(float64(wc)/float64(a))*180.0/math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("A loop transfer function $L(s) = \\frac{K}{s(s + %d)}$ is tuned so that its gain crossover frequency is $%d$ rad/s. Find the phase margin in degrees rounded to 2 decimal places.", a, wc)
	ex := fmt.Sprintf("At crossover the phase is $-90^\\circ - \\arctan(%d/%d)$. The phase margin is $180^\\circ$ plus that phase, giving $90^\\circ - \\arctan(%d/%d) = %s^\\circ$.", wc, a, wc, a, ans)
	return mkProblem(cid, "gm_pm_phase_margin", kp, q, ans, ex, meta("deg", "angle", "phase margin is 180 degrees plus loop phase at gain crossover", "(omega, L(j omega))", "loop with one integrator and one stable real pole", "increase of crossover frequency reduces the phase margin"), map[string]string{"a": strconv.Itoa(a), "wc": strconv.Itoa(wc)})
}

func genGainPhaseMarginsKP2(cid string, kp int) generator.Problem {
	magPct := limit(5, 95)
	wpc := limit(1, 50)
	val := -20.0 * math.Log10(float64(magPct)/100.0)
	ans := fmt2(val)
	q := fmt.Sprintf("At its phase crossover frequency of %d rad/s a loop has magnitude %d percent of unity. Find the gain margin in dB rounded to 2 decimal places.", wpc, magPct)
	ex := fmt.Sprintf("The linear magnitude at phase crossover is %s. Gain margin is $-20\\log_{10}(%s) = %s$ dB.", fmtClean(float64(magPct)/100.0), fmtClean(float64(magPct)/100.0), ans)
	return mkProblem(cid, "gm_pm_gain_margin_db", kp, q, ans, ex, meta("dB", "decibels", "positive gain margin means magnitude is below one at phase crossover", "(omega, L(j omega))", "minimum-phase loop crossing the negative real axis once", "magnitude equal to unity at phase crossover gives zero dB margin"), map[string]string{"mag_pct": strconv.Itoa(magPct), "wpc": strconv.Itoa(wpc)})
}

func genGainPhaseMarginsKP3(cid string, kp int) generator.Problem {
	pm := limit(10, 70)
	wc := limit(1, 20)
	val := (float64(pm) * math.Pi / 180.0) / float64(wc)
	ans := fmt2(val)
	q := fmt.Sprintf("A loop has phase margin %d degrees at gain crossover frequency %d rad/s. Assuming a pure time delay is the only additional lag, find the delay margin in seconds rounded to 2 decimal places.", pm, wc)
	ex := fmt.Sprintf("Converting phase margin to radians gives %s rad. The maximum additional phase lag is $\\tau\\omega_c$, so $\\tau_{\\max} = \\frac{%s}{%d} = %s$ s.", fmtClean(float64(pm)*math.Pi/180.0), fmtClean(float64(pm)*math.Pi/180.0), wc, ans)
	return mkProblem(cid, "gm_pm_delay_margin", kp, q, ans, ex, meta("s", "time", "delay adds phase lag proportional to frequency", "(omega, phase)", "phase margin interpreted as an allowable additional phase lag", "a larger crossover frequency makes the same phase margin tolerate less delay"), map[string]string{"PM": strconv.Itoa(pm), "wc": strconv.Itoa(wc)})
}

// 38. sigctrl.cc.lead_lag

func genLeadLagKP1(cid string, kp int) generator.Problem {
	zero := limit(1, 30)
	pole := zero + limit(1, 60)
	val := math.Asin(float64(pole-zero)/float64(pole+zero)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("A lead compensator has transfer function $C(s) = \\frac{s + %d}{s + %d}$ with pole farther left than zero. Find its maximum phase lead in degrees rounded to 2 decimal places.", zero, pole)
	ex := fmt.Sprintf("The maximum phase lead satisfies $\\sin\\phi_{\\max} = \\frac{p - z}{p + z} = \\frac{%d - %d}{%d + %d}$. Thus $\\phi_{\\max} = %s^\\circ$.", pole, zero, pole, zero, ans)
	return mkProblem(cid, "lead_max_phase_deg", kp, q, ans, ex, meta("deg", "angle", "lead compensator places its zero to the right of its pole", "(omega, C(j omega))", "real lead network with positive zero and pole", "widely separated zero and pole approach 90 degrees of lead"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

func genLeadLagKP2(cid string, kp int) generator.Problem {
	zero := limit(1, 50)
	pole := zero + limit(1, 80)
	val := math.Sqrt(float64(zero * pole))
	ans := fmt2(val)
	q := fmt.Sprintf("A lead compensator has transfer function $C(s) = \\frac{s + %d}{s + %d}$. Find the angular frequency in rad/s at which its phase lead is maximum, rounded to 2 decimal places.", zero, pole)
	ex := fmt.Sprintf("The maximum phase lead occurs at the geometric mean of zero and pole: $\\omega_m = \\sqrt{%d \\times %d} = %s$ rad/s.", zero, pole, ans)
	return mkProblem(cid, "lead_center_freq", kp, q, ans, ex, meta("rad/s", "frequency", "geometric mean frequency centers the lead bump", "(omega, C(j omega))", "real lead network with zero and pole on the negative real axis", "moving both singularities higher shifts the peak frequency up"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

func genLeadLagKP3(cid string, kp int) generator.Problem {
	zero := limit(2, 80)
	pole := limit(1, zero-1)
	val := 20.0 * math.Log10(float64(zero)/float64(pole))
	ans := fmt2(val)
	q := fmt.Sprintf("A lag compensator has transfer function $C(s) = \\frac{s + %d}{s + %d}$ with pole closer to the origin than its zero. Find its low-frequency gain in dB rounded to 2 decimal places.", zero, pole)
	ex := fmt.Sprintf("At DC the compensator gain is $C(0) = \\frac{%d}{%d}$. In decibels this is $20\\log_{10}(%d/%d) = %s$ dB.", zero, pole, zero, pole, ans)
	return mkProblem(cid, "lag_dc_gain_db", kp, q, ans, ex, meta("dB", "decibels", "lag compensator attenuates high frequencies relative to low frequencies", "(omega, C(j omega))", "real lag network with zero and pole on the negative real axis", "when the zero approaches the pole the gain returns toward zero dB"), map[string]string{"z": strconv.Itoa(zero), "p": strconv.Itoa(pole)})
}

// 39. sigctrl.cc.pid_control

func genPIDKP1(cid string, kp int) generator.Problem {
	kpGain := limit(1, 20)
	ki := limit(1, 20)
	kd := limit(1, 10)
	w := limit(1, 10)
	imag := float64(w*kd) - float64(ki)/float64(w)
	val := math.Sqrt(float64(kpGain*kpGain) + imag*imag)
	ans := fmt2(val)
	q := fmt.Sprintf("A PID controller has $C(s) = %d + \\frac{%d}{s} + %d s$. Find its magnitude $|C(j\\omega)|$ at $\\omega = %d$ rad/s rounded to 2 decimal places.", kpGain, ki, kd, w)
	ex := fmt.Sprintf("At $s = j%d$ the controller is $%d + j(%d \\times %d - %d/%d)$. Its magnitude is $\\sqrt{%d^2 + (%s)^2} = %s$.", w, kpGain, kd, w, ki, w, kpGain, fmtClean(imag), ans)
	return mkProblem(cid, "pid_parallel_mag", kp, q, ans, ex, meta("gain", "dimensionless", "parallel PID sums proportional, integral and derivative terms", "(omega, C(j omega))", "ideal PID controller evaluated away from zero frequency", "at the frequency where integral and derivative terms cancel only proportional gain remains"), map[string]string{"Kp": strconv.Itoa(kpGain), "Ki": strconv.Itoa(ki), "Kd": strconv.Itoa(kd), "w": strconv.Itoa(w)})
}

func genPIDKP2(cid string, kp int) generator.Problem {
	tau := limit(1, 20)
	kpGain := limit(1, 20)
	val := float64(tau) / float64(1+kpGain)
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order plant $G(s) = \\frac{1}{%d s + 1}$ is controlled by a proportional controller with gain %d in unity negative feedback. Find the closed-loop time constant in seconds rounded to 2 decimal places.", tau, kpGain)
	ex := fmt.Sprintf("The closed-loop transfer function is $\\frac{%d}{%d s + 1 + %d}$, so the closed-loop time constant is $\\frac{%d}{1 + %d} = %s$ s.", kpGain, tau, kpGain, tau, kpGain, ans)
	return mkProblem(cid, "pid_closed_loop_tau", kp, q, ans, ex, meta("s", "time", "negative unity feedback divides the time constant by one plus gain", "(t, y(t))", "linear first-order plant with proportional control", "higher proportional gain makes the closed-loop response faster"), map[string]string{"tau": strconv.Itoa(tau), "Kp": strconv.Itoa(kpGain)})
}

func genPIDKP3(cid string, kp int) generator.Problem {
	kpGain := limit(1, 20)
	ki := limit(1, 40)
	val := float64(ki) / float64(kpGain)
	ans := fmt2(val)
	q := fmt.Sprintf("A PI controller has $C(s) = %d + \\frac{%d}{s}$. Find the angular frequency in rad/s at which the integral and proportional terms have equal magnitude, rounded to 2 decimal places.", kpGain, ki)
	ex := fmt.Sprintf("Equal magnitudes require $\\frac{%d}{\\omega} = %d$, so the break frequency is $\\omega = \\frac{%d}{%d} = %s$ rad/s.", ki, kpGain, ki, kpGain, ans)
	return mkProblem(cid, "pid_break_freq", kp, q, ans, ex, meta("rad/s", "frequency", "integral term dominates below the break frequency", "(omega, C(j omega))", "ideal PI controller with positive gains", "raising integral gain shifts the break frequency higher"), map[string]string{"Kp": strconv.Itoa(kpGain), "Ki": strconv.Itoa(ki)})
}

// 40. sigctrl.cc.delay_nonmin

func genDelayNonminKP1(cid string, kp int) generator.Problem {
	f := limit(1, 100)
	delayMs := limit(1, 100)
	val := -360.0 * float64(f) * float64(delayMs) / 1000.0
	ans := fmt2(val)
	q := fmt.Sprintf("A pure time delay of %d ms acts on a sinusoidal signal at frequency %d Hz. Find the phase shift in degrees at that frequency rounded to 2 decimal places.", delayMs, f)
	ex := fmt.Sprintf("A delay $T_d$ adds phase $-360^\\circ f T_d$. With $T_d = %d/1000$ s and $f = %d$ Hz this gives $%s^\\circ$.", delayMs, f, ans)
	return mkProblem(cid, "delay_phase_deg", kp, q, ans, ex, meta("deg", "angle", "delay phase is negative and grows linearly with frequency", "(f, phase)", "ideal pure delay $e^{-sT_d}$", "zero delay gives zero phase shift"), map[string]string{"f": strconv.Itoa(f), "Td_ms": strconv.Itoa(delayMs)})
}

func genDelayNonminKP2(cid string, kp int) generator.Problem {
	pm0 := limit(20, 80)
	f := limit(1, 100)
	delayMs := limit(1, 50)
	extra := 360.0 * float64(f) * float64(delayMs) / 1000.0
	val := float64(pm0) - extra
	ans := fmt2(val)
	q := fmt.Sprintf("A loop with no delay has phase margin %d degrees at its gain crossover frequency of %d Hz. A computational delay of %d ms is inserted. Find the remaining phase margin in degrees rounded to 2 decimal places.", pm0, f, delayMs)
	ex := fmt.Sprintf("The delay adds $360^\\circ f T_d = 360^\\circ \\times %d \\times %d/1000 = %s$ degrees of lag. The remaining margin is $%d - %s = %s$ degrees.", f, delayMs, fmtClean(extra), pm0, fmtClean(extra), ans)
	return mkProblem(cid, "delay_pm_loss", kp, q, ans, ex, meta("deg", "angle", "delay subtracts phase from the undelayed margin", "(f, phase)", "delay small enough to evaluate phase at the undelayed crossover", "a negative remaining margin means the delayed loop is unstable"), map[string]string{"PM0": strconv.Itoa(pm0), "f": strconv.Itoa(f), "Td_ms": strconv.Itoa(delayMs)})
}

func genDelayNonminKP3(cid string, kp int) generator.Problem {
	zero := limit(1, 20)
	w := limit(1, 30)
	val := -math.Atan(float64(w)/float64(zero)) * 180.0 / math.Pi
	ans := fmt2(val)
	q := fmt.Sprintf("A right-half-plane zero contributes the factor $1 - s/%d$. Find its phase in degrees at angular frequency $\\omega = %d$ rad/s rounded to 2 decimal places.", zero, w)
	ex := fmt.Sprintf("At $s = j%d$ the factor equals $1 - j\\frac{%d}{%d}$, whose phase is $-\\arctan(%d/%d) = %s^\\circ$.", w, w, zero, w, zero, ans)
	return mkProblem(cid, "rph_zero_phase_deg", kp, q, ans, ex, meta("deg", "angle", "right-half-plane zero contributes lag instead of lead", "(omega, phase)", "minimum-phase magnitude with a right-half-plane zero factor", "low frequency makes the phase lag small while high frequency approaches -90 degrees"), map[string]string{"z": strconv.Itoa(zero), "w": strconv.Itoa(w)})
}
