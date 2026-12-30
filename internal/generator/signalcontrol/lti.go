package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 1. sigctrl.lti.signals_energy

func genSignalsEnergyKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	decay := limit(1, 25)
	ans := fmt2(float64(amp*amp) / float64(2*decay))
	q := fmt.Sprintf("A continuous-time signal is $x(t) = %d e^{-%d t}u(t)$, where $u(t)$ is the unit step. Find its total energy $\\int_{-\\infty}^{\\infty}|x(t)|^2\\,dt$ rounded to 2 decimal places.", amp, decay)
	ex := fmt.Sprintf("For $t \\ge 0$, $|x(t)|^2 = %d e^{-%d t}$. Integrating gives $E = \\frac{%d}{2 \\times %d} = %s$.", amp*amp, 2*decay, amp*amp, decay, ans)
	return mkProblem(cid, "sig_energy_exp", kp, q, ans, ex, meta("J", "amplitude^2*time", "energy is nonnegative", "(t, x(t))", "real amplitude and positive decay rate", "decay rate tends to zero gives infinite energy"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genSignalsEnergyKP2(cid string, kp int) generator.Problem {
	amp := limit(2, 30)
	dc := limit(0, 20)
	ans := fmt2(float64(dc*dc) + float64(amp*amp)/2.0)
	q := fmt.Sprintf("A periodic signal is $x(t) = %d + %d\\cos(\\omega t + \\phi)$ with period $2\\pi/\\omega$. Find its average power over one period rounded to 2 decimal places.", dc, amp)
	ex := fmt.Sprintf("The DC component contributes $%d^2 = %d$ and the sinusoid contributes $\\frac{%d^2}{2} = %s$. Their sum is the average power $%s$.", dc, dc*dc, amp, fmt2(float64(amp*amp)/2.0), ans)
	return mkProblem(cid, "sig_power_dc_tone", kp, q, ans, ex, meta("power units", "amplitude^2", "average power over a full period", "(t, x(t))", "periodic signal with one sinusoidal tone", "amplitude tends to zero leaves the DC power"), map[string]string{"dc": strconv.Itoa(dc), "amp": strconv.Itoa(amp)})
}

func genSignalsEnergyKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp*amp) / (1.0 - r*r))
	q := fmt.Sprintf("A discrete-time signal is $x[n] = %d r^n u[n]$ with $r = %s$, where $u[n]$ is the unit step. Find its total energy $\\sum_{n=0}^{\\infty}|x[n]|^2$ rounded to 2 decimal places.", amp, rStr)
	ex := fmt.Sprintf("Squaring gives $%d^2 r^{2n}$ and summing the geometric series yields $E = \\frac{%d}{1 - %s^2} = %s$.", amp, amp*amp, rStr, ans)
	return mkProblem(cid, "sig_energy_discrete_geo", kp, q, ans, ex, meta("J", "sample^2", "discrete energy is nonnegative", "(n, x[n])", "causal decaying geometric sequence with $0 < r < 1$", "r tends to 1 makes the energy diverge"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 2. sigctrl.lti.impulse_step

func genImpulseStepKP1(cid string, kp int) generator.Problem {
	a := limit(1, 12)
	b := limit(1, 15)
	c := limit(-20, 20)
	t0 := limit(1, 12)
	ans := a*t0*t0 + b*t0 + c
	q := fmt.Sprintf("Using the sifting property of the Dirac impulse, evaluate $\\int_{-\\infty}^{\\infty}(%d t^2 + %d t + %d)\\delta(t - %d)\\,dt$.", a, b, c, t0)
	ex := fmt.Sprintf("The impulse $\\delta(t - %d)$ samples the polynomial at $t = %d$: $%d(%d)^2 + %d(%d) + (%d) = %d$.", t0, t0, a, t0, b, t0, c, ans)
	return mkProblem(cid, "imp_sift_poly", kp, q, strconv.Itoa(ans), ex, meta("signal units", "polynomial value", "impulse area one at t = t0", "(t, f(t))", "continuous test function at the impulse location", "test function constant gives its constant value"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "t0": strconv.Itoa(t0)})
}

func genImpulseStepKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	jump := limit(-20, 20)
	t0 := limit(1, 15)
	span := limit(1, 15)
	tT := t0 + span
	ans := amp*tT + jump
	q := fmt.Sprintf("A continuous-time signal is $x(t) = %d u(t) + (%d)\\delta(t - %d)$. Evaluate the integral $\\int_{-\\infty}^{%d}x(t)\\,dt$.", amp, jump, t0, tT)
	ex := fmt.Sprintf("The step contributes $%d \\times %d$ and the impulse contributes $%d$, so the integral is $%d + (%d) = %d$.", amp, tT, jump, amp*tT, jump, ans)
	return mkProblem(cid, "step_delta_integral", kp, q, strconv.Itoa(ans), ex, meta("signal*time", "amplitude*time", "step amplitude adds area and impulse adds its weight", "(t, x(t))", "integration endpoint lies beyond the impulse time", "removing the impulse reduces the integral by its weight"), map[string]string{"amp": strconv.Itoa(amp), "jump": strconv.Itoa(jump), "t0": strconv.Itoa(t0), "T": strconv.Itoa(tT)})
}

func genImpulseStepKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	mLen := limit(2, 12)
	jump := limit(-15, 15)
	k0 := limit(1, mLen+5)
	maxEnd := mLen
	if k0 > maxEnd {
		maxEnd = k0
	}
	nEnd := maxEnd + limit(1, 10)
	ans := amp*mLen + jump
	q := fmt.Sprintf("A discrete-time signal equals $%d$ for $0 \\le k \\le %d$, a block of length $%d$, has an additional impulse of weight $%d$ at $k = %d$ and is zero elsewhere. Evaluate the accumulated sum $\\sum_{k=-\\infty}^{%d}x[k]$.", amp, mLen-1, mLen, jump, k0, nEnd)
	ex := fmt.Sprintf("The rectangular block contributes $%d \\times %d = %d$ and the impulse adds $%d$, giving $%d$.", amp, mLen, amp*mLen, jump, ans)
	return mkProblem(cid, "imp_accumulate", kp, q, strconv.Itoa(ans), ex, meta("signal units", "amplitude", "accumulation sums every sample up to N", "(k, x[k])", "upper limit exceeds the support of the signal", "upper limit before the block omits the tail"), map[string]string{"amp": strconv.Itoa(amp), "M": strconv.Itoa(mLen), "jump": strconv.Itoa(jump), "K": strconv.Itoa(k0), "N": strconv.Itoa(nEnd)})
}

// 3. sigctrl.lti.system_properties

func genSystemPropertiesKP1(cid string, kp int) generator.Problem {
	y1 := limit(-20, 30)
	y2 := limit(-20, 30)
	c1 := limit(2, 6)
	c2 := limit(-4, 4)
	ans := c1*y1 + c2*y2
	q := fmt.Sprintf("An LTI system produces response $y_1(T) = %d$ for input $x_1(t)$ and $y_2(T) = %d$ for input $x_2(t)$. By linearity, find the response at $t = T$ to the input $%d x_1(t) + (%d)x_2(t)$.", y1, y2, c1, c2)
	ex := fmt.Sprintf("Linearity scales and adds the responses: $%d \\times %d + (%d) \\times %d = %d$.", c1, y1, c2, y2, ans)
	return mkProblem(cid, "lti_superposition", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "zero initial state and linear superposition", "(t, y(t))", "LTI system with zero state for both basis inputs", "setting one coefficient to zero isolates the other response"), map[string]string{"y1": strconv.Itoa(y1), "y2": strconv.Itoa(y2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)})
}

func genSystemPropertiesKP2(cid string, kp int) generator.Problem {
	a := limit(1, 8)
	b := limit(-20, 20)
	shift := limit(1, 8)
	span := limit(1, 10)
	tT := shift + span
	d := tT - shift
	ans := a*d*d + b
	q := fmt.Sprintf("An LTI system has response $y_1(t) = %d t^2 + (%d)$ to an input $x_1(t)$. Time invariance makes the response to $x_1(t - %d)$ equal to $y_1(t - %d)$. Find the output of the shifted input at $t = %d$.", a, b, shift, shift, tT)
	ex := fmt.Sprintf("Evaluate $y_1(%d - %d) = y_1(%d) = %d(%d)^2 + (%d) = %d$.", tT, shift, d, a, d, b, ans)
	return mkProblem(cid, "lti_shift_eval", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "time shift delays the response by the same amount", "(t, y(t))", "time-invariant system with a single quadratic response recorded", "zero shift recovers the original response"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "shift": strconv.Itoa(shift), "T": strconv.Itoa(tT)})
}

func genSystemPropertiesKP3(cid string, kp int) generator.Problem {
	h0 := limit(-5, 10)
	h1 := limit(-5, 10)
	h2 := limit(-5, 10)
	x0 := limit(-10, 20)
	x1 := limit(-10, 20)
	x2 := limit(-10, 20)
	ans := h0*x0 + h1*x1 + h2*x2
	q := fmt.Sprintf("A causal three-tap FIR system obeys $y[n] = (%d)x[n] + (%d)x[n-1] + (%d)x[n-2]$. The recent inputs are $x[10] = %d$, $x[9] = %d$ and $x[8] = %d$. Find $y[10]$.", h0, h1, h2, x0, x1, x2)
	ex := fmt.Sprintf("Substitute the stored inputs: $y[10] = (%d)(%d) + (%d)(%d) + (%d)(%d) = %d$.", h0, x0, h1, x1, h2, x2, ans)
	return mkProblem(cid, "lti_fir_readout", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "tap weights apply to present and past inputs", "(n, y[n])", "causal FIR system with two samples of memory", "a one-tap system keeps only the h[0] term"), map[string]string{"h0": strconv.Itoa(h0), "h1": strconv.Itoa(h1), "h2": strconv.Itoa(h2), "x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1), "x2": strconv.Itoa(x2)})
}

// 4. sigctrl.lti.discrete_convolution

func genDiscreteConvolutionKP1(cid string, kp int) generator.Problem {
	h0 := limit(-6, 9)
	h1 := limit(-6, 9)
	x0 := limit(-6, 9)
	x1 := limit(-6, 9)
	ans := h0*x1 + h1*x0
	q := fmt.Sprintf("The two-point sequences are $h[0] = %d$, $h[1] = %d$, $x[0] = %d$ and $x[1] = %d$, with both sequences zero outside those indices. Evaluate the convolution $y[1] = \\sum_k h[k]x[1-k]$.", h0, h1, x0, x1)
	ex := fmt.Sprintf("Only $k = 0$ and $k = 1$ contribute: $y[1] = (%d)(%d) + (%d)(%d) = %d$.", h0, x1, h1, x0, ans)
	return mkProblem(cid, "dconv_pair_n1", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "sum over all integer lag indices", "(n, y[n])", "finite two-point sequences of length two", "one sequence reduced to an impulse copies the other"), map[string]string{"h0": strconv.Itoa(h0), "h1": strconv.Itoa(h1), "x0": strconv.Itoa(x0), "x1": strconv.Itoa(x1)})
}

func genDiscreteConvolutionKP2(cid string, kp int) generator.Problem {
	a := limit(2, 4)
	b := a + limit(1, 3)
	n := limit(1, 6)
	scale := limit(1, 5)
	val := (ipowInt(b, n+1) - ipowInt(a, n+1)) / (b - a)
	ans := scale * val
	q := fmt.Sprintf("The sequences are $x[n] = %d a^n u[n]$ with $a = %d$ and $h[n] = b^n u[n]$ with $b = %d$, where $a$ and $b$ are distinct. Find the convolution sum $y[%d] = \\sum_{k=0}^{%d}x[k]h[%d-k]$.", scale, a, b, n, n, n)
	ex := fmt.Sprintf("The finite geometric sum gives $y[%d] = %d \\sum_{k=0}^{%d}%d^k %d^{%d-k} = %d \\times \\frac{%d^{%d} - %d^{%d}}{%d - %d} = %d$.", n, scale, n, a, b, n, scale, b, n+1, a, n+1, b, a, ans)
	return mkProblem(cid, "dconv_geometric", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "causal one-sided convolution", "(n, y[n])", "distinct positive geometric ratios with causal support", "n = 0 collapses the sum to a single product"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "n": strconv.Itoa(n), "scale": strconv.Itoa(scale)})
}

func genDiscreteConvolutionKP3(cid string, kp int) generator.Problem {
	ampX := limit(1, 9)
	ampH := limit(1, 9)
	lenX := limit(2, 8)
	lenH := limit(2, 8)
	n0 := limit(0, lenX+lenH-2)
	lo := 0
	if n0-(lenH-1) > lo {
		lo = n0 - (lenH - 1)
	}
	hi := lenX - 1
	if n0 < hi {
		hi = n0
	}
	overlap := hi - lo + 1
	ans := ampX * ampH * overlap
	q := fmt.Sprintf("A rectangular sequence $x[n] = %d$ for $0 \\le n \\le %d$ has length $%d$, and $h[n] = %d$ for $0 \\le n \\le %d$ has length $%d$; both are zero otherwise. Find the convolution value $y[%d]$.", ampX, lenX-1, lenX, ampH, lenH-1, lenH, n0)
	ex := fmt.Sprintf("The overlap count at $n = %d$ is $%d$, so each overlapping pair contributes %d times %d and $y[%d] = %d$.", n0, overlap, ampX, ampH, n0, ans)
	return mkProblem(cid, "dconv_overlap", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "finite support overlap counts valid shifts", "(n, y[n])", "two finite rectangular sequences", "outside the combined support the overlap is zero"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "lenX": strconv.Itoa(lenX), "lenH": strconv.Itoa(lenH), "n0": strconv.Itoa(n0)})
}

// 5. sigctrl.lti.continuous_convolution

func genContinuousConvolutionKP1(cid string, kp int) generator.Problem {
	ampX := limit(1, 9)
	ampH := limit(1, 9)
	lenX := limit(1, 8)
	lenH := limit(1, 8)
	t0 := limit(0, lenX+lenH)
	lo := 0.0
	if float64(t0-lenH) > lo {
		lo = float64(t0 - lenH)
	}
	hi := float64(lenX)
	if float64(t0) < hi {
		hi = float64(t0)
	}
	overlap := hi - lo
	if overlap < 0 {
		overlap = 0
	}
	ans := fmt2(float64(ampX*ampH) * overlap)
	q := fmt.Sprintf("The pulses are $x(t) = %d$ on $[0, %d]$ and $h(t) = %d$ on $[0, %d]$, zero elsewhere. Evaluate the convolution integral at $t = %d$ rounded to 2 decimal places.", ampX, lenX, ampH, lenH, t0)
	ex := fmt.Sprintf("The convolution integral is the overlap length times the product of heights. At $t = %d$ the overlap interval has length $%s$, so the value is $%d \\times %d \\times %s = %s$.", t0, fmtClean(overlap), ampX, ampH, fmtClean(overlap), ans)
	return mkProblem(cid, "cconv_rect_overlap", kp, q, ans, ex, meta("signal*time", "amplitude*time", "convolution integral integrates x(tau)h(T-tau)", "(t, y(t))", "piecewise constant causal pulses", "outside the support interval the integral vanishes"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "lenX": strconv.Itoa(lenX), "lenH": strconv.Itoa(lenH), "t0": strconv.Itoa(t0)})
}

func genContinuousConvolutionKP2(cid string, kp int) generator.Problem {
	ampX := limit(1, 20)
	ampH := limit(1, 20)
	decay := limit(1, 5)
	tT := limit(1, 8)
	val := float64(ampX*ampH) * (1.0 - math.Exp(-float64(decay*tT))) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("The signals are $x(t) = %d e^{-%d t}u(t)$ and $h(t) = %d u(t)$. Evaluate the convolution integral at $t = %d$ rounded to 2 decimal places.", ampX, decay, ampH, tT)
	ex := fmt.Sprintf("For $t \\ge 0$, $y(t) = \\int_0^t %d \\times %d e^{-%d\\tau}\\,d\\tau = \\frac{%d}{%d}(1 - e^{-%d \\times %d}) = %s$.", ampX, ampH, decay, ampX*ampH, decay, decay, tT, ans)
	return mkProblem(cid, "cconv_exp_step", kp, q, ans, ex, meta("signal", "amplitude", "causal convolution integral from zero to t", "(t, y(t))", "positive decay rate with causal exponential input", "t tends to infinity gives the finite integral ampX*ampH/decay"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "decay": strconv.Itoa(decay), "T": strconv.Itoa(tT)})
}

func genContinuousConvolutionKP3(cid string, kp int) generator.Problem {
	ampX := limit(1, 20)
	ampH := limit(1, 20)
	a := limit(1, 6)
	b := limit(1, 6)
	for b == a {
		b = limit(1, 6)
	}
	tT := limit(1, 6)
	val := float64(ampX*ampH) * (math.Exp(-float64(a*tT)) - math.Exp(-float64(b*tT))) / float64(b-a)
	ans := fmt2(val)
	q := fmt.Sprintf("The signals are $x(t) = %d e^{-%d t}u(t)$ and $h(t) = %d e^{-%d t}u(t)$ with distinct rates. Evaluate the convolution integral at $t = %d$ rounded to 2 decimal places.", ampX, a, ampH, b, tT)
	ex := fmt.Sprintf("For $t \\ge 0$, the convolution integral gives $y(t) = %d \\times %d \\times \\frac{e^{-%d t} - e^{-%d t}}{%d - %d}$. At $t = %d$ the value is $%s$.", ampX, ampH, a, b, b, a, tT, ans)
	return mkProblem(cid, "cconv_exp_exp", kp, q, ans, ex, meta("signal", "amplitude", "causal convolution integral from zero to t", "(t, y(t))", "two distinct positive decay rates", "equal decay rates require the repeated-pole limit t exp(-at)"), map[string]string{"ampX": strconv.Itoa(ampX), "ampH": strconv.Itoa(ampH), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "T": strconv.Itoa(tT)})
}

// 6. sigctrl.lti.causality

func genCausalityKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 5)
	delay := limit(1, 5)
	span := limit(1, 10)
	tT := delay + span
	val := float64(amp) * (1.0 - math.Exp(-float64(decay*span))) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("A causal LTI system has impulse response $h(t) = %d e^{-%d t}u(t)$. Its input is the delayed step $x(t) = u(t - %d)$. Find the output at $t = %d$ rounded to 2 decimal places.", amp, decay, delay, tT)
	ex := fmt.Sprintf("Causality and the delayed input keep the integrand zero until $\\tau = %d$ relative to the output time. The output is $\\frac{%d}{%d}(1 - e^{-%d \\times %d}) = %s$.", delay, amp, decay, decay, span, ans)
	return mkProblem(cid, "causal_delayed_step", kp, q, ans, ex, meta("output units", "amplitude", "causal impulse response vanishes for t < 0", "(t, y(t))", "input starts at t = delay and precedes the observation time", "observation before the delay yields zero output"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "delay": strconv.Itoa(delay), "T": strconv.Itoa(tT)})
}

func genCausalityKP2(cid string, kp int) generator.Problem {
	amp := limit(2, 40)
	n0 := limit(1, 6)
	lag := limit(1, 5)
	nT := n0 + lag
	val := float64(amp) / math.Pow(2.0, float64(lag))
	ans := fmt2(val)
	q := fmt.Sprintf("A causal discrete-time LTI system has impulse response $h[n] = %d/2^n$ for $n \\ge 0$ and zero for $n < 0$. Its input is the delayed impulse $\\delta[n - %d]$. Find the output $y[%d]$.", amp, n0, nT)
	ex := fmt.Sprintf("The output is $h[%d - %d] = %d/2^{%d} = %s$, and the sample index is nonnegative so causality permits this response.", nT, n0, amp, lag, ans)
	return mkProblem(cid, "causal_delayed_impulse", kp, q, ans, ex, meta("output units", "amplitude", "impulse response starts at n = 0", "(n, h[n])", "causal decaying geometric impulse response", "output before n0 is zero by causality"), map[string]string{"amp": strconv.Itoa(amp), "n0": strconv.Itoa(n0), "N": strconv.Itoa(nT)})
}

func genCausalityKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	lenH := limit(2, 8)
	nT := limit(1, 20)
	count := nT + 1
	if count > lenH {
		count = lenH
	}
	ans := amp * count
	q := fmt.Sprintf("A causal FIR system of length $%d$ has $h[n] = 1$ for $0 \\le n \\le %d$ and zero otherwise. The input is the step $x[n] = %d u[n]$. Find the output $y[%d]$.", lenH, lenH-1, amp, nT)
	ex := fmt.Sprintf("Causal convolution keeps only past and present inputs. At $n = %d$ there are $%d$ active taps, so $y[%d] = %d \\times %d = %d$.", nT, count, nT, amp, count, ans)
	return mkProblem(cid, "causal_sum_window", kp, q, strconv.Itoa(ans), ex, meta("output units", "amplitude", "causal window uses only x[n-k] for k >= 0", "(n, y[n])", "unit-height finite impulse response with step input", "large n saturates at amp*lenH"), map[string]string{"amp": strconv.Itoa(amp), "L": strconv.Itoa(lenH), "N": strconv.Itoa(nT)})
}

// 7. sigctrl.lti.bibo_stability

func genBiboStabilityKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 50)
	decay := limit(1, 20)
	ans := fmt2(float64(amp) / float64(decay))
	q := fmt.Sprintf("A causal LTI system has impulse response $h(t) = %d e^{-%d t}u(t)$ with a positive decay rate. Find the $L^1$ gain $\\int_{-\\infty}^{\\infty}|h(t)|\\,dt$, which bounds the BIBO output amplitude for unit-amplitude inputs, rounded to 2 decimal places.", amp, decay)
	ex := fmt.Sprintf("Since $h(t) \\ge 0$ for $t \\ge 0$, the absolute integral is $\\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{%d}{%d} = %s$.", amp, decay, amp, decay, ans)
	return mkProblem(cid, "bibo_l1_exp", kp, q, ans, ex, meta("gain", "output/input", "L1 norm of causal impulse response", "(t, h(t))", "exponentially decaying causal impulse response", "zero decay rate makes the absolute integral diverge"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genBiboStabilityKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) / (1.0 - r))
	q := fmt.Sprintf("A causal discrete-time LTI system has impulse response $h[n] = %d r^n u[n]$ with $r = %s$. Find the absolute sum $\\sum_{n=0}^{\\infty}|h[n]|$, the BIBO gain bound, rounded to 2 decimal places.", amp, rStr)
	ex := fmt.Sprintf("The terms are nonnegative and geometric, so the sum is $\\frac{%d}{1 - %s} = %s$.", amp, rStr, ans)
	return mkProblem(cid, "bibo_l1_geo", kp, q, ans, ex, meta("gain", "output/input", "absolute summability of causal impulse response", "(n, h[n])", "geometric impulse response with 0 < r < 1", "r approaching 1 causes the gain bound to diverge"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

func genBiboStabilityKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) * (1.0 + r) / (1.0 - r))
	q := fmt.Sprintf("A noncausal discrete-time LTI system has impulse response $h[n] = %d r^{|n|}$ with $r = %s$. Find the absolute sum $\\sum_{n=-\\infty}^{\\infty}|h[n]|$ rounded to 2 decimal places.", amp, rStr)
	ex := fmt.Sprintf("The $n = 0$ term is $%d$ and the two tails each contribute $%d \\times \\frac{%s}{1 - %s}$. The total is $%s$.", amp, amp, rStr, rStr, ans)
	return mkProblem(cid, "bibo_two_sided_geo", kp, q, ans, ex, meta("gain", "output/input", "sum of absolute values over both time directions", "(n, h[n])", "two-sided geometric impulse response with 0 < r < 1", "both tails must decay for the sum to converge"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 8. sigctrl.lti.diff_equations

func genDiffEquationsKP1(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	drive := limit(1, 30)
	nT := limit(1, 10)
	val := float64(drive) * (1.0 - math.Pow(a, float64(nT+1))) / (1.0 - a)
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order difference equation is $y[n] = %s\\,y[n-1] + %d x[n]$ with rest condition $y[-1] = 0$. For the unit step input $x[n] = u[n]$, find $y[%d]$ rounded to 2 decimal places.", aStr, drive, nT)
	ex := fmt.Sprintf("The step response accumulates a geometric series: $y[%d] = %d \\times \\frac{1 - %s^{%d}}{1 - %s} = %s$.", nT, drive, aStr, nT+1, aStr, ans)
	return mkProblem(cid, "diffeq_first_step", kp, q, ans, ex, meta("output units", "amplitude", "zero initial condition at n = -1", "(n, y[n])", "stable first-order recurrence with 0 < a < 1", "a = 0 collapses to a direct scaled step"), map[string]string{"a": aStr, "drive": strconv.Itoa(drive), "N": strconv.Itoa(nT)})
}

func genDiffEquationsKP2(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	initVal := limit(1, 40)
	nT := limit(1, 10)
	val := float64(initVal) * math.Pow(a, float64(nT))
	ans := fmt2(val)
	q := fmt.Sprintf("A homogeneous difference equation is $y[n] = %s\\,y[n-1]$ with initial value $y[0] = %d$. Find $y[%d]$ rounded to 2 decimal places.", aStr, initVal, nT)
	ex := fmt.Sprintf("Iterating the recurrence gives $y[%d] = %d \\times (%s)^{%d} = %s$.", nT, initVal, aStr, nT, ans)
	return mkProblem(cid, "diffeq_homogeneous", kp, q, ans, ex, meta("output units", "amplitude", "zero input and one initial condition", "(n, y[n])", "first-order homogeneous recurrence with 0 < a < 1", "n = 0 recovers the initial value"), map[string]string{"a": aStr, "init": strconv.Itoa(initVal), "N": strconv.Itoa(nT)})
}

func genDiffEquationsKP3(cid string, kp int) generator.Problem {
	a := limit(1, 4)
	b := limit(-3, 5)
	ans := a*a*a + 2*a*b
	h2 := a*a + b
	q := fmt.Sprintf("A causal second-order system obeys $y[n] = %d\\,y[n-1] + (%d)y[n-2] + x[n]$ with rest conditions $y[-1] = y[-2] = 0$. For $x[n] = \\delta[n]$, find the impulse response sample $y[3]$.", a, b)
	ex := fmt.Sprintf("The impulse response starts with $y[0] = 1$ and $y[1] = %d$. Then $y[2] = %d$ and $y[3] = %d \\times %d + (%d) \\times %d = %d$.", a, h2, a, h2, b, a, ans)
	return mkProblem(cid, "diffeq_second_order_impulse", kp, q, strconv.Itoa(ans), ex, meta("output units", "amplitude", "causal recurrence with zero initial rest", "(n, y[n])", "constant-coefficient recurrence excited by a unit impulse", "zero forcing after n = 0 leaves the homogeneous recurrence"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

// 9. sigctrl.lti.eigenfunctions

func genEigenfunctionsKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	decay := limit(1, 10)
	w := limit(1, 15)
	val := float64(amp) / math.Sqrt(float64(decay*decay+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("A causal LTI system has impulse response $h(t) = %d e^{-%d t}u(t)$ and is driven by the complex exponential eigenfunction $x(t) = e^{j %d t}$. Find the magnitude $|H(j %d)|$ of the system frequency response rounded to 2 decimal places.", amp, decay, w, w)
	ex := fmt.Sprintf("The eigenvalue is $H(j\\omega) = \\frac{%d}{%d + j\\omega}$, so at $\\omega = %d$ its magnitude is $\\frac{%d}{\\sqrt{%d^2 + %d^2}} = %s$.", amp, decay, w, amp, decay, w, ans)
	return mkProblem(cid, "eig_mag_first_order", kp, q, ans, ex, meta("gain", "output/input", "complex exponential is an eigenfunction of every stable LTI system", "(omega, H(j omega))", "stable first-order system with real decay rate", "increasing frequency drives the magnitude toward zero"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "w": strconv.Itoa(w)})
}

func genEigenfunctionsKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 10)
	level := limit(1, 20)
	val := float64(level*amp) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("A causal LTI system has impulse response $h(t) = %d e^{-%d t}u(t)$. A constant input $x(t) = %d$ is an eigenfunction at $s = 0$. Find the steady output amplitude rounded to 2 decimal places.", amp, decay, level)
	ex := fmt.Sprintf("At $s = 0$ the eigenvalue is $H(0) = \\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{%d}{%d}$. The output amplitude is $%d \\times \\frac{%d}{%d} = %s$.", amp, decay, amp, decay, level, amp, decay, ans)
	return mkProblem(cid, "eig_dc_amplitude", kp, q, ans, ex, meta("output units", "amplitude", "constant input probes the zero-frequency eigenvalue", "(t, y(t))", "stable first-order system with constant eigenfunction input", "zero decay rate makes the DC gain diverge"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "level": strconv.Itoa(level)})
}

func genEigenfunctionsKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	val := float64(amp) / math.Sqrt(1.0+r*r)
	ans := fmt2(val)
	q := fmt.Sprintf("A causal discrete-time LTI system has impulse response $h[n] = %d r^n u[n]$ with $r = %s$. The discrete exponential input $x[n] = e^{j\\Omega n}$ with $\\Omega = \\pi/2$ is an eigenfunction. Find the output magnitude $|H(e^{j\\pi/2})|$ rounded to 2 decimal places.", amp, rStr)
	ex := fmt.Sprintf("The eigenvalue is $H(e^{j\\Omega}) = \\frac{%d}{1 - %s e^{-j\\Omega}}$. At $\\Omega = \\pi/2$ its magnitude is $\\frac{%d}{\\sqrt{1 + %s^2}} = %s$.", amp, rStr, amp, rStr, ans)
	return mkProblem(cid, "eig_discrete_mag", kp, q, ans, ex, meta("gain", "output/input", "discrete exponential is an eigenfunction of a stable LTI system", "(Omega, H(e^{j Omega}))", "causal geometric impulse response with 0 < r < 1", "r approaching zero gives constant gain amp"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

// 10. sigctrl.lti.block_interconnect

func genBlockInterconnectKP1(cid string, kp int) generator.Problem {
	h1 := limit(-10, 15)
	if h1 == 0 {
		h1 = 2
	}
	h2 := limit(-10, 15)
	if h2 == 0 {
		h2 = 3
	}
	level := limit(1, 20)
	ans := level * h1 * h2
	q := fmt.Sprintf("Two LTI blocks with gains $H_1 = %d$ and $H_2 = %d$ are connected in series and driven by a constant input of amplitude %d. Find the steady output amplitude.", h1, h2, level)
	ex := fmt.Sprintf("Series interconnection multiplies the block gains, so the overall gain is $%d \\times %d = %d$ and the output is $%d \\times %d = %d$.", h1, h2, h1*h2, level, h1*h2, ans)
	return mkProblem(cid, "block_series_gain", kp, q, strconv.Itoa(ans), ex, meta("output units", "amplitude", "series blocks multiply transfer functions", "(s, H(s))", "memoryless or steady-state block gains", "a block with unit gain leaves the chain unchanged"), map[string]string{"H1": strconv.Itoa(h1), "H2": strconv.Itoa(h2), "level": strconv.Itoa(level)})
}

func genBlockInterconnectKP2(cid string, kp int) generator.Problem {
	h1 := limit(-15, 20)
	h2 := limit(-15, 20)
	level := limit(1, 20)
	ans := level * (h1 + h2)
	q := fmt.Sprintf("Two LTI blocks with gains $H_1 = %d$ and $H_2 = %d$ are connected in parallel and driven by a constant input of amplitude %d. Find the steady output amplitude.", h1, h2, level)
	ex := fmt.Sprintf("Parallel interconnection adds the block gains, so $H = %d + (%d) = %d$ and the output is $%d \\times %d = %d$.", h1, h2, h1+h2, level, h1+h2, ans)
	return mkProblem(cid, "block_parallel_gain", kp, q, strconv.Itoa(ans), ex, meta("output units", "amplitude", "parallel blocks add transfer functions", "(s, H(s))", "steady-state gains with a shared input", "a zero-gain branch does not change the output"), map[string]string{"H1": strconv.Itoa(h1), "H2": strconv.Itoa(h2), "level": strconv.Itoa(level)})
}

func genBlockInterconnectKP3(cid string, kp int) generator.Problem {
	forward := limit(1, 40)
	feedback := limit(1, 10)
	ans := fmt2(float64(forward) / float64(1+forward*feedback))
	q := fmt.Sprintf("A negative-feedback loop has forward DC gain $G = %d$ and feedback gain $H = %d$. Find the closed-loop DC gain $G/(1 + GH)$ rounded to 2 decimal places.", forward, feedback)
	ex := fmt.Sprintf("Substituting gives $\\frac{%d}{1 + %d \\times %d} = \\frac{%d}{%d} = %s$.", forward, forward, feedback, forward, 1+forward*feedback, ans)
	return mkProblem(cid, "block_feedback_dc", kp, q, ans, ex, meta("gain", "output/input", "negative feedback subtracts the returned signal", "(s, T(s))", "stable unity-gain summing junction with positive gains", "large forward gain approaches 1/H"), map[string]string{"G": strconv.Itoa(forward), "H": strconv.Itoa(feedback)})
}
