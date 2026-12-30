package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 11. sigctrl.tr.ctft

func genCTFTKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	ans := fmt2(float64(2*amp) / float64(decay))
	q := fmt.Sprintf("A continuous-time signal is $x(t) = %d e^{-%d|t|}$. Find the value of its Fourier transform $X(\\omega) = \\int_{-\\infty}^{\\infty}x(t)e^{-j\\omega t}\\,dt$ at $\\omega = 0$ rounded to 2 decimal places.", amp, decay)
	ex := fmt.Sprintf("At zero frequency the transform is the total area: $X(0) = 2\\int_0^{\\infty} %d e^{-%d t}\\,dt = \\frac{2 \\times %d}{%d} = %s$.", amp, decay, amp, decay, ans)
	return mkProblem(cid, "ctft_exp_dc", kp, q, ans, ex, meta("signal*time", "amplitude*time", "angular frequency transform with e^{-j omega t}", "(t, x(t); omega, X(omega))", "absolutely integrable two-sided exponential", "increasing decay narrows the spectrum and lowers the DC value"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genCTFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 40)
	scale := limit(1, 12)
	ans := fmt2(float64(amp) / float64(scale))
	q := fmt.Sprintf("A continuous-time signal is $x(t) = %d\\,\\mathrm{sinc}(%d t)$ where $\\mathrm{sinc}(u) = \\sin(\\pi u)/(\\pi u)$. Using the duality property, find $X(0)$, the Fourier transform at zero frequency, rounded to 2 decimal places.", amp, scale)
	ex := fmt.Sprintf("The rectangular transform of the scaled sinc has height $\\frac{%d}{%d}$ at zero frequency because $\\int_{-\\infty}^{\\infty}\\mathrm{sinc}(a t)\\,dt = 1/a$. Thus $X(0) = %s$.", amp, scale, ans)
	return mkProblem(cid, "ctft_sinc_dc", kp, q, ans, ex, meta("signal*time", "amplitude*time", "normalized sinc convention sin(pi u)/(pi u)", "(t, x(t); f, X(f))", "bandlimited sinc pulse with finite area", "larger scale compresses the time pulse and raises its area"), map[string]string{"amp": strconv.Itoa(amp), "scale": strconv.Itoa(scale)})
}

func genCTFTKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	decay := limit(1, 10)
	w := limit(1, 15)
	val := float64(amp*w) / math.Sqrt(float64(decay*decay+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("A causal signal is $x(t) = %d e^{-%d t}u(t)$. Using the derivative property of the continuous-time Fourier transform, find the magnitude of the transform of $dx/dt$ at angular frequency $\\omega = %d$ rounded to 2 decimal places.", amp, decay, w)
	ex := fmt.Sprintf("Since $X(\\omega) = \\frac{%d}{%d + j\\omega}$, differentiating multiplies by $j\\omega$. Its magnitude is $\\frac{%d \\times %d}{\\sqrt{%d^2 + %d^2}} = %s$.", amp, decay, amp, w, decay, w, ans)
	return mkProblem(cid, "ctft_derivative_mag", kp, q, ans, ex, meta("signal/time", "amplitude*angular frequency", "derivative multiplies the transform by j omega", "(t, x(t); omega, X(omega))", "causal differentiable exponential with zero value at t = 0", "omega = 0 makes the differentiated transform vanish"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "w": strconv.Itoa(w)})
}

// 12. sigctrl.tr.dtft

func genDTFTKP1(cid string, kp int) generator.Problem {
	amp := limit(-10, 25)
	length := limit(2, 30)
	ans := amp * length
	q := fmt.Sprintf("A finite discrete-time sequence of length $%d$ equals $%d$ for $0 \\le n \\le %d$ and zero elsewhere. Find its discrete-time Fourier transform $X(e^{j\\Omega})$ at $\\Omega = 0$.", length, amp, length-1)
	ex := fmt.Sprintf("At $\\Omega = 0$ each exponential factor equals one, so $X(e^{j0}) = \\sum_{n=0}^{%d}%d = %d \\times %d = %d$.", length-1, amp, amp, length, ans)
	return mkProblem(cid, "dtft_dc_sum", kp, q, strconv.Itoa(ans), ex, meta("signal units", "amplitude", "DTFT evaluated on the unit circle z = e^{j Omega}", "(n, x[n]; Omega, X(e^{j Omega}))", "finite rectangular sequence with 2pi-periodic spectrum", "the DC value is the sum of all samples"), map[string]string{"amp": strconv.Itoa(amp), "len": strconv.Itoa(length)})
}

func genDTFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	ans := fmt2(float64(amp) / (1.0 + r))
	q := fmt.Sprintf("A causal sequence is $x[n] = %d r^n u[n]$ with $r = %s$. Find the real value of its discrete-time Fourier transform at $\\Omega = \\pi$ rounded to 2 decimal places.", amp, rStr)
	ex := fmt.Sprintf("At $\\Omega = \\pi$ the factor $e^{-j\\pi n}$ equals $(-1)^n$, so the sum is the alternating geometric series $\\frac{%d}{1 + %s} = %s$.", amp, rStr, ans)
	return mkProblem(cid, "dtft_geo_pi", kp, q, ans, ex, meta("signal units", "amplitude", "DTFT at Omega = pi alternates sample signs", "(n, x[n]; Omega, X(e^{j Omega}))", "causal geometric sequence with 0 < r < 1", "r = 0 leaves the single sample amp at n = 0"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr})
}

func genDTFTKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	b := limit(1, 20)
	val := math.Sqrt(float64(amp*amp + b*b))
	ans := fmt2(val)
	q := fmt.Sprintf("A finite sequence is $x[n] = %d\\delta[n-1] + %d\\delta[n-2]$. Using the $2\\pi$ periodicity of the discrete-time Fourier transform, find $|X(e^{j\\Omega})|$ at $\\Omega = 5\\pi/2$ rounded to 2 decimal places.", amp, b)
	ex := fmt.Sprintf("Periodicity replaces $5\\pi/2$ by $\\pi/2$. Then $X = %d e^{-j\\pi/2} + %d e^{-j\\pi} = -%d - j%d$, whose magnitude is $\\sqrt{%d^2 + %d^2} = %s$.", amp, b, b, amp, amp, b, ans)
	return mkProblem(cid, "dtft_period_eval", kp, q, ans, ex, meta("signal units", "amplitude", "DTFT is periodic with period 2pi in Omega", "(n, x[n]; Omega, X(e^{j Omega}))", "two-sample finite sequence", "reducing Omega modulo 2pi leaves the DTFT unchanged"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 13. sigctrl.tr.dft

func genDFTKP1(cid string, kp int) generator.Problem {
	n := limit(4, 16)
	amp := limit(1, 20)
	slope := limit(0, 5)
	sum := n*amp + slope*n*(n-1)/2
	q := fmt.Sprintf("An $%d$-point sequence is $x[n] = %d + %d n$ for $0 \\le n \\le %d$. Find the zero-frequency discrete Fourier transform coefficient $X[0]$.", n, amp, slope, n-1)
	ex := fmt.Sprintf("At $k = 0$ every twiddle factor is one, so $X[0] = \\sum_{n=0}^{%d}(%d + %d n) = %d \\times %d + %d \\times \\frac{%d \\times %d}{2} = %d$.", n-1, amp, slope, n, amp, slope, n, n-1, sum)
	return mkProblem(cid, "dft_dc_bin", kp, q, strconv.Itoa(sum), ex, meta("sample units", "amplitude*length", "DFT uses e^{-2pi i k n/N} with k = 0 summing samples", "(n, x[n]; k, X[k])", "finite N-point sequence with linear ramp samples", "a constant sequence puts all energy in the DC bin"), map[string]string{"N": strconv.Itoa(n), "amp": strconv.Itoa(amp), "slope": strconv.Itoa(slope)})
}

func genDFTKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	b := limit(1, 20)
	val := math.Sqrt(float64(amp*amp + b*b))
	ans := fmt2(val)
	q := fmt.Sprintf("A four-point sequence is $x[0] = %d$, $x[1] = %d$ and $x[2] = x[3] = 0$. Find the magnitude $|X[1]|$ of its discrete Fourier transform rounded to 2 decimal places.", amp, b)
	ex := fmt.Sprintf("For $N = 4$ and $k = 1$, $X[1] = %d - j%d$, so $|X[1]| = \\sqrt{%d^2 + %d^2} = %s$.", amp, b, amp, b, ans)
	return mkProblem(cid, "dft_two_tap_mag", kp, q, ans, ex, meta("sample units", "amplitude", "DFT bins use roots of unity of order four", "(n, x[n]; k, X[k])", "four-point sequence with two nonzero samples", "a single impulse has unit magnitude in every bin"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

func genDFTKP3(cid string, kp int) generator.Problem {
	a := limit(-10, 15)
	b := limit(-10, 15)
	c := limit(-10, 15)
	d := limit(-10, 15)
	ans := a*c + b*d
	q := fmt.Sprintf("Two length-two sequences are $x[0] = %d$, $x[1] = %d$ and $h[0] = %d$, $h[1] = %d$. They are convolved circularly with DFT length $N = 2$. Find the circular convolution sample $y[0]$.", a, b, c, d)
	ex := fmt.Sprintf("For $N = 2$, $y[0] = x[0]h[0] + x[1]h[(0-1)\\bmod 2] = x[0]h[0] + x[1]h[1] = (%d)(%d) + (%d)(%d) = %d$.", a, c, b, d, ans)
	return mkProblem(cid, "dft_circular_pair", kp, q, strconv.Itoa(ans), ex, meta("output units", "output amplitude", "circular convolution wraps high-index terms modulo N", "(n, y[n])", "length-two circular convolution over two bins", "zero-padding to length three restores the linear convolution"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

// 14. sigctrl.tr.fft

func genFFTKP1(cid string, kp int) generator.Problem {
	m := limit(1, 12)
	batch := limit(1, 40)
	n := 1 << m
	total := batch * m * (n / 2)
	q := fmt.Sprintf("A radix-2 Cooley-Tukey FFT computes one length-$2^%d$ transform using $%d$ butterflies per stage across all stages. If %d independent transforms are processed, find the total number of radix-2 butterflies.", m, n/2, batch)
	ex := fmt.Sprintf("A length-$2^%d$ transform has $%d$ stages with $%d$ butterflies each, giving %d per transform and $%d \\times %d = %d$ in total.", m, m, n/2, m*(n/2), batch, m*(n/2), total)
	return mkProblem(cid, "fft_butterflies", kp, q, strconv.Itoa(total), ex, meta("butterflies", "operation count", "one butterfly pairs two inputs with a twiddle factor", "(m, operation count)", "power-of-two length with radix-2 decimation", "m = 1 has a single butterfly per transform"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

func genFFTKP2(cid string, kp int) generator.Problem {
	m := limit(2, 10)
	batch := limit(1, 40)
	n := 1 << m
	direct := n * n
	fft := (n / 2) * m
	savings := batch * (direct - fft)
	q := fmt.Sprintf("For a length-$2^%d$ transform, direct DFT evaluation costs $N^2$ complex multiplications and radix-2 FFT costs $(N/2)\\log_2 N$. For %d transforms, find the total number of complex multiplications saved by using FFT instead of direct DFT.", m, batch)
	ex := fmt.Sprintf("Here $N = %d$. Direct cost per transform is $%d^2 = %d$ and FFT cost is $\\frac{%d}{2} \\times %d = %d$. The saving per transform is $%d$, and over %d transforms the total saving is $%d$.", n, n, direct, n, m, fft, direct-fft, batch, savings)
	return mkProblem(cid, "fft_mult_savings", kp, q, strconv.Itoa(savings), ex, meta("multiplications", "operation count", "complex multiplication count comparison", "(m, operation count)", "power-of-two length with radix-2 cost model", "m = 2 gives equal or small saving while larger m increases the ratio"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

func genFFTKP3(cid string, kp int) generator.Problem {
	m := limit(1, 10)
	batch := limit(1, 40)
	n := 1 << m
	total := batch * n * m
	q := fmt.Sprintf("A radix-2 Cooley-Tukey FFT of length $2^%d$ performs $N\\log_2 N$ complex additions in total because each of the $N/2$ butterflies per stage needs two additions. For %d transforms, find the total number of complex additions.", m, batch)
	ex := fmt.Sprintf("With $N = %d$ and $\\log_2 N = %d$, one transform uses $%d \\times %d = %d$ complex additions. For %d transforms the total is $%d$.", n, m, n, m, n*m, batch, total)
	return mkProblem(cid, "fft_additions", kp, q, strconv.Itoa(total), ex, meta("additions", "operation count", "each radix-2 butterfly uses two complex additions", "(m, operation count)", "power-of-two length with radix-2 decomposition", "m = 1 has two additions per transform"), map[string]string{"m": strconv.Itoa(m), "batch": strconv.Itoa(batch)})
}

// 15. sigctrl.tr.parseval_energy

func genParsevalKP1(cid string, kp int) generator.Problem {
	n := pickInt([]int{2, 4, 5, 8, 10, 20})
	bins := limit(1, n)
	amp := limit(1, 30)
	val := float64(bins*amp*amp) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("An $%d$-point discrete Fourier transform has magnitude $|X[k]| = %d$ in exactly %d bins and zero in all other bins. Using Parseval's relation, find the time-domain energy $\\sum_n |x[n]|^2$ rounded to 2 decimal places.", n, amp, bins)
	ex := fmt.Sprintf("Parseval's relation gives $\\sum_n |x[n]|^2 = \\frac{1}{%d}\\sum_k |X[k]|^2 = \\frac{%d \\times %d^2}{%d} = %s$.", n, bins, amp, n, ans)
	return mkProblem(cid, "parseval_dft_bins", kp, q, ans, ex, meta("energy", "sample^2", "energy is invariant up to the 1/N DFT normalization", "(n, x[n]; k, X[k])", "finite N-point sequence with specified DFT magnitudes", "a single unit bin spreads energy 1/N across time samples"), map[string]string{"N": strconv.Itoa(n), "bins": strconv.Itoa(bins), "amp": strconv.Itoa(amp)})
}

func genParsevalKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	val := float64(amp*amp) / float64(decay)
	ans := fmt2(val)
	q := fmt.Sprintf("A continuous-time signal is $x(t) = %d e^{-%d|t|}$. Find its total energy $\\int_{-\\infty}^{\\infty}|x(t)|^2\\,dt$ rounded to 2 decimal places; by Plancherel's theorem this equals the scaled energy of its Fourier transform.", amp, decay)
	ex := fmt.Sprintf("Integrating the squared signal over both tails gives $E = 2\\int_0^{\\infty} %d^2 e^{-%d t}\\,dt = \\frac{%d^2}{%d} = %s$.", amp, 2*decay, amp, decay, ans)
	return mkProblem(cid, "parseval_two_sided_exp", kp, q, ans, ex, meta("energy", "amplitude^2*time", "Plancherel relates time energy to frequency energy", "(t, x(t))", "two-sided absolutely integrable exponential", "larger decay concentrates energy near the origin"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genParsevalKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	b := limit(1, 25)
	val := float64(amp*amp+b*b) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("A periodic discrete-time signal is $x[n] = %d\\cos(\\Omega n) + %d\\sin(\\Omega n)$ with $0 < \\Omega < \\pi$. Find its average power $\\lim_{N\\to\\infty}\\frac{1}{N}\\sum_{n=0}^{N-1}|x[n]|^2$ rounded to 2 decimal places.", amp, b)
	ex := fmt.Sprintf("Cosine and sine at the same frequency are orthogonal with mean square $1/2$, so the average power is $\\frac{%d^2}{2} + \\frac{%d^2}{2} = %s$.", amp, b, ans)
	return mkProblem(cid, "parseval_quadrature_power", kp, q, ans, ex, meta("power", "amplitude^2", "mean square power equals Parseval sum of squared spectral amplitudes", "(n, x[n])", "periodic trigonometric signal with distinct quadrature phase", "one term vanishing halves the power contribution"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 16. sigctrl.tr.laplace_roc

func genLaplaceROCKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 10)
	s0 := limit(0, 20)
	ans := fmt2(float64(amp) / float64(s0+decay))
	q := fmt.Sprintf("A causal signal is $x(t) = %d e^{-%d t}u(t)$, whose bilateral Laplace transform has region of convergence $\\mathrm{Re}(s) > -%d$. Find the transform value $X(s)$ at $s = %d$ rounded to 2 decimal places.", amp, decay, decay, s0)
	ex := fmt.Sprintf("On the region of convergence $X(s) = \\frac{%d}{s + %d}$. At $s = %d$ this gives $\\frac{%d}{%d + %d} = %s$.", amp, decay, s0, amp, s0, decay, ans)
	return mkProblem(cid, "laplace_eval_real", kp, q, ans, ex, meta("signal*time", "amplitude*time", "bilateral Laplace transform with Re(s) in the ROC", "(t, x(t); s, X(s))", "causal exponential with Re(s) > -decay", "approaching the ROC boundary makes the transform grow without bound"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "s0": strconv.Itoa(s0)})
}

func genLaplaceROCKP2(cid string, kp int) generator.Problem {
	ampA := limit(1, 20)
	ampB := limit(1, 20)
	a := limit(1, 15)
	b := limit(1, 15)
	ans := a + b
	q := fmt.Sprintf("A two-sided signal is $x(t) = %d e^{-%d t}u(t) + %d e^{%d t}u(-t)$. Find the width of its strip of convergence in the complex $s$ plane.", ampA, a, ampB, b)
	ex := fmt.Sprintf("The right-sided term converges for $\\mathrm{Re}(s) > -%d$ and the left-sided term converges for $\\mathrm{Re}(s) < %d$. The strip has width $%d - (-%d) = %d$.", a, b, b, a, ans)
	return mkProblem(cid, "laplace_roc_width", kp, q, strconv.Itoa(ans), ex, meta("frequency", "decay rate", "left term sets upper boundary and right term sets lower boundary", "(t, x(t); s, X(s))", "two-sided exponential with a nonempty strip of convergence", "one tail removed makes the ROC a half-plane instead of a strip"), map[string]string{"ampA": strconv.Itoa(ampA), "ampB": strconv.Itoa(ampB), "a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genLaplaceROCKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	decay := limit(1, 10)
	s0 := limit(0, 15)
	ans := fmt2(float64(amp) / float64((s0+decay)*(s0+decay)))
	q := fmt.Sprintf("A signal is $x(t) = %d e^{-%d t}u(t)$. Using the Laplace multiplication-by-$t$ property, find the transform of $t x(t)$ at $s = %d$ rounded to 2 decimal places.", amp, decay, s0)
	ex := fmt.Sprintf("Since $\\mathcal{L}\\{x(t)\\} = \\frac{%d}{s + %d}$ with ROC $\\mathrm{Re}(s) > -%d$, multiplying by $t$ gives $-dX/ds = \\frac{%d}{(s + %d)^2}$. At $s = %d$ the value is $%s$.", amp, decay, decay, amp, decay, s0, ans)
	return mkProblem(cid, "laplace_t_mul", kp, q, ans, ex, meta("signal*time", "amplitude*time^2", "multiplication by t differentiates and negates the transform", "(t, x(t); s, X(s))", "causal exponential in its region of convergence", "multiplication by t raises the pole order by one"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay), "s0": strconv.Itoa(s0)})
}

// 17. sigctrl.tr.z_transform

func genZTransformKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	z0 := limit(2, 15)
	ans := fmt2(float64(amp) * float64(z0) / (float64(z0) - r))
	q := fmt.Sprintf("A causal sequence is $x[n] = %d r^n u[n]$ with $r = %s$, so its Z-transform converges for $|z| > %s$. Find $X(z)$ at $z = %d$ rounded to 2 decimal places.", amp, rStr, rStr, z0)
	ex := fmt.Sprintf("The transform is $X(z) = \\frac{%d}{1 - %s z^{-1}}$ on $|z| > %s$. At $z = %d$ this equals $\\frac{%d \\times %d}{%d - %s} = %s$.", amp, rStr, rStr, z0, amp, z0, z0, rStr, ans)
	return mkProblem(cid, "z_eval_real", kp, q, ans, ex, meta("sample units", "amplitude", "Z-transform sums x[n] z^{-n} on its ROC", "(n, x[n]; z, X(z))", "causal geometric sequence with 0 < r < 1", "evaluation outside the ROC ignores the stated convergence region"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr, "z0": strconv.Itoa(z0)})
}

func genZTransformKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	n := limit(2, 12)
	z0 := limit(2, 8)
	val := float64(amp) * (1.0 - math.Pow(float64(z0), -float64(n))) / (1.0 - 1.0/float64(z0))
	ans := fmt2(val)
	q := fmt.Sprintf("A finite sequence of length $%d$ equals $%d$ for $0 \\le n \\le %d$ and zero elsewhere. Find its Z-transform value at $z = %d$ rounded to 2 decimal places.", n, amp, n-1, z0)
	ex := fmt.Sprintf("The finite geometric sum gives $X(z) = %d\\frac{1 - z^{-%d}}{1 - z^{-1}}$. At $z = %d$ this is $%s$.", amp, n, z0, ans)
	return mkProblem(cid, "z_finite_eval", kp, q, ans, ex, meta("sample units", "amplitude", "finite sum has no convergence restriction except z = 0", "(n, x[n]; z, X(z))", "finite rectangular sequence of length N", "as N grows with |z| > 1 the value approaches amp z/(z-1)"), map[string]string{"amp": strconv.Itoa(amp), "len": strconv.Itoa(n), "z0": strconv.Itoa(z0)})
}

func genZTransformKP3(cid string, kp int) generator.Problem {
	amp := limit(-10, 20)
	b := limit(-10, 20)
	z0 := limit(2, 10)
	val := float64(amp)/float64(z0) + float64(b)/float64(z0*z0)
	ans := fmt2(val)
	q := fmt.Sprintf("A finite sequence is $x[n] = %d\\delta[n-1] + (%d)\\delta[n-2]$. Using the time-shift property of the Z-transform, find $X(z)$ at $z = %d$ rounded to 2 decimal places.", amp, b, z0)
	ex := fmt.Sprintf("The delay property gives $X(z) = %d z^{-1} + (%d)z^{-2}$. At $z = %d$ this is $\\frac{%d}{%d} + \\frac{%d}{%d^2} = %s$.", amp, b, z0, amp, z0, b, z0, ans)
	return mkProblem(cid, "z_delay_eval", kp, q, ans, ex, meta("sample units", "amplitude", "a delay of one sample multiplies the transform by z^{-1}", "(n, x[n]; z, X(z))", "finite sequence supported on positive delays", "at z = 1 the transform reduces to the sum of coefficients"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b), "z0": strconv.Itoa(z0)})
}

// 18. sigctrl.tr.inverse_z

func genInverseZKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 8)
	p := limit(1, 4)
	q := p + limit(1, 4)
	n := limit(1, 5)
	ans := amp * (ipowInt(q, n) - ipowInt(p, n)) / (q - p)
	qstr := fmt.Sprintf("A causal sequence has Z-transform $X(z) = \\frac{%d z}{(z - %d)(z - %d)}$ with region of convergence $|z| > %d$. Find the sequence value $x[%d]$.", amp, p, q, q, n)
	ex := fmt.Sprintf("Partial fractions give $X(z) = \\frac{%d}{%d - %d}\\left(\\frac{z}{z - %d} - \\frac{z}{z - %d}\\right)$ for $|z| > %d$. Inverting each causal pole yields $x[%d] = \\frac{%d}{%d - %d}(%d^{%d} - %d^{%d}) = %d$.", amp, q, p, q, p, q, n, amp, q, p, q, n, p, n, ans)
	return mkProblem(cid, "iz_two_causal_poles", kp, qstr, strconv.Itoa(ans), ex, meta("sample units", "amplitude", "causal ROC outside the outer pole gives right-sided exponentials", "(n, x[n]; z, X(z))", "rational transform with two simple real poles", "equal poles require the repeated-pole form with n factor"), map[string]string{"amp": strconv.Itoa(amp), "p": strconv.Itoa(p), "q": strconv.Itoa(q), "N": strconv.Itoa(n)})
}

func genInverseZKP2(cid string, kp int) generator.Problem {
	amp := limit(1, 20)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	n := limit(1, 8)
	val := float64(amp) * float64(n) * math.Pow(r, float64(n-1))
	ans := fmt2(val)
	q := fmt.Sprintf("A causal sequence has Z-transform $X(z) = \\frac{%d z}{(z - %s)^2}$ with region of convergence $|z| > %s$. Find the sequence value $x[%d]$ rounded to 2 decimal places.", amp, rStr, rStr, n)
	ex := fmt.Sprintf("A repeated causal pole pair gives $x[n] = %d n (%s)^{n-1}$ for $n \\ge 1$. At $n = %d$ this is $%d \\times %d \\times (%s)^{%d} = %s$.", amp, rStr, n, amp, n, rStr, n-1, ans)
	return mkProblem(cid, "iz_repeated_pole", kp, q, ans, ex, meta("sample units", "amplitude", "repeated pole contributes a linear factor in n", "(n, x[n]; z, X(z))", "causal double pole inside the unit circle", "n = 0 recovers the leading coefficient amp"), map[string]string{"amp": strconv.Itoa(amp), "r": rStr, "N": strconv.Itoa(n)})
}

func genInverseZKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 12)
	p := limit(1, 4)
	q := p + limit(1, 4)
	n := limit(2, 6)
	ans := amp * (ipowInt(p, n-1) - ipowInt(q, n-1)) / (p - q)
	qstr := fmt.Sprintf("A causal sequence has Z-transform $X(z) = \\frac{%d}{(z - %d)(z - %d)}$ with region of convergence $|z| > %d$. Using residues or partial fractions, find $x[%d]$.", amp, p, q, q, n)
	ex := fmt.Sprintf("The coefficient is the sum of residues of $X(z)z^{%d}$: $x[%d] = \\frac{%d}{%d - %d}(%d^{%d} - %d^{%d}) = %d$.", n-1, n, amp, p, q, p, n-1, q, n-1, ans)
	return mkProblem(cid, "iz_residue_coeff", kp, qstr, strconv.Itoa(ans), ex, meta("sample units", "amplitude", "residue sum over poles inside the causal ROC contour", "(n, x[n]; z, X(z))", "rational transform with zero at infinity and two simple poles", "a three-pole transform needs residues at each enclosed pole"), map[string]string{"amp": strconv.Itoa(amp), "p": strconv.Itoa(p), "q": strconv.Itoa(q), "N": strconv.Itoa(n)})
}

// 19. sigctrl.tr.poles_zeros

func genPolesZerosKP1(cid string, kp int) generator.Problem {
	gain := limit(1, 30)
	pole := limit(1, 12)
	w := limit(1, 15)
	val := float64(gain) / math.Sqrt(float64(pole*pole+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order low-pass system has transfer function $H(s) = \\frac{%d}{s + %d}$. Find the geometric magnitude $|H(j\\omega)|$ at $\\omega = %d$ rounded to 2 decimal places.", gain, pole, w)
	ex := fmt.Sprintf("The magnitude is the gain divided by the distance from $j\\omega$ to the pole at $s = -%d$: $|H(j%d)| = \\frac{%d}{\\sqrt{%d^2 + %d^2}} = %s$.", pole, w, gain, pole, w, ans)
	return mkProblem(cid, "pz_first_order_mag", kp, q, ans, ex, meta("gain", "output/input", "magnitude is gain over geometric pole distance", "(omega, H(j omega))", "stable first-order pole in the left half-plane", "low frequency approaches the DC gain gain/pole"), map[string]string{"gain": strconv.Itoa(gain), "pole": strconv.Itoa(pole), "w": strconv.Itoa(w)})
}

func genPolesZerosKP2(cid string, kp int) generator.Problem {
	gain := limit(1, 20)
	zero := limit(1, 12)
	pole := limit(1, 12)
	w := limit(1, 12)
	val := float64(gain) * math.Sqrt(float64(zero*zero+w*w)) / math.Sqrt(float64(pole*pole+w*w))
	ans := fmt2(val)
	q := fmt.Sprintf("A lead network has transfer function $H(s) = %d\\frac{s + %d}{s + %d}$. Find the geometric magnitude $|H(j\\omega)|$ at $\\omega = %d$ rounded to 2 decimal places.", gain, zero, pole, w)
	ex := fmt.Sprintf("The magnitude is the gain times the zero-to-point distance over the pole-to-point distance: $%d \\times \\frac{\\sqrt{%d^2 + %d^2}}{\\sqrt{%d^2 + %d^2}} = %s$.", gain, zero, w, pole, w, ans)
	return mkProblem(cid, "pz_lead_mag", kp, q, ans, ex, meta("gain", "output/input", "zero distance scales magnitude and pole distance divides it", "(omega, H(j omega))", "minimum-phase lead network with real zero and pole", "low frequency approaches gain*zero/pole and high frequency approaches gain"), map[string]string{"gain": strconv.Itoa(gain), "zero": strconv.Itoa(zero), "pole": strconv.Itoa(pole), "w": strconv.Itoa(w)})
}

func genPolesZerosKP3(cid string, kp int) generator.Problem {
	gain := limit(1, 30)
	rnum := limit(1, 9)
	r := float64(rnum) / 10.0
	rStr := fmtClean(r)
	val := float64(gain) / (1.0 + r)
	ans := fmt2(val)
	q := fmt.Sprintf("A causal discrete-time filter is $H(z) = \\frac{%d}{1 - %s z^{-1}}$ with pole at $z = %s$. Find the magnitude $|H(e^{j\\Omega})|$ at normalized frequency $\\Omega = \\pi$ rounded to 2 decimal places.", gain, rStr, rStr)
	ex := fmt.Sprintf("At $\\Omega = \\pi$ the point $z = e^{j\\pi} = -1$ lies at distance $1 + %s$ from the pole. Thus $|H(-1)| = \\frac{%d}{1 + %s} = %s$.", rStr, gain, rStr, ans)
	return mkProblem(cid, "pz_discrete_pi_mag", kp, q, ans, ex, meta("gain", "output/input", "geometric distance in the z plane", "(Omega, H(e^{j Omega}))", "stable real pole inside the unit circle", "at Omega = 0 the magnitude is gain/(1 - r)"), map[string]string{"gain": strconv.Itoa(gain), "r": rStr})
}

// 20. sigctrl.tr.allpass_minphase

func genAllpassMinphaseKP1(cid string, kp int) generator.Problem {
	anum := limit(1, 9)
	a := float64(anum) / 10.0
	aStr := fmtClean(a)
	n := limit(1, 8)
	val := (1.0 - a*a) * math.Pow(a, float64(n-1))
	ans := fmt2(val)
	q := fmt.Sprintf("A causal first-order all-pass system is $H(z) = \\frac{z^{-1} - %s}{1 - %s z^{-1}}$ with region of convergence $|z| > %s$. Find the impulse response sample $h[%d]$ rounded to 2 decimal places.", aStr, aStr, aStr, n)
	ex := fmt.Sprintf("Rewriting gives $H(z) = -%s + \\frac{1 - %s^2}{1 - %s z^{-1}} z^{-1}$. Hence for $n \\ge 1$, $h[n] = (1 - %s^2)%s^{n-1}$. At $n = %d$ this is $%s$.", aStr, aStr, aStr, aStr, aStr, n, ans)
	return mkProblem(cid, "allpass_impulse", kp, q, ans, ex, meta("sample units", "dimensionless", "stable and causal all-pass A(z) = (z^{-1} - a)/(1 - a z^{-1})", "(n, h[n])", "real coefficient with |a| < 1", "a = 0 gives a single-sample delay"), map[string]string{"a": aStr, "N": strconv.Itoa(n)})
}

func genAllpassMinphaseKP2(cid string, kp int) generator.Problem {
	anum := limit(-80, 80)
	if anum == 0 {
		anum = 25
	}
	a := float64(anum) / 100.0
	aStr := fmtClean(a)
	val := (1.0 + a) / (1.0 - a)
	ans := fmt2(val)
	q := fmt.Sprintf("A first-order all-pass filter is $H(z) = \\frac{z^{-1} - %s}{1 - %s z^{-1}}$ with $|%s| < 1$. Find its group delay at normalized frequency $\\Omega = 0$ rounded to 2 decimal places.", aStr, aStr, aStr)
	ex := fmt.Sprintf("The group delay of this all-pass section is $\\tau(\\Omega) = \\frac{1 - %s^2}{1 - 2%s\\cos\\Omega + %s^2}$. At $\\Omega = 0$ this simplifies to $\\frac{1 + %s}{1 - %s} = %s$.", aStr, aStr, aStr, aStr, aStr, ans)
	return mkProblem(cid, "allpass_group_delay_dc", kp, q, ans, ex, meta("samples", "time/sample", "positive group delay follows the standard sign convention", "(Omega, tau(Omega))", "first-order all-pass section with stable real coefficient", "a approaching 1 makes group delay diverge at DC"), map[string]string{"a": aStr})
}

func genAllpassMinphaseKP3(cid string, kp int) generator.Problem {
	zero := limit(2, 20)
	pnum := limit(1, 9)
	p := float64(pnum) / 10.0
	pStr := fmtClean(p)
	val := float64(zero-1) / (1.0 - p)
	ans := fmt2(val)
	q := fmt.Sprintf("A nonminimum-phase discrete-time system has transfer function $H(z) = \\frac{1 - %d z^{-1}}{1 - %s z^{-1}}$. Its minimum-phase replacement keeps the same magnitude response on the unit circle. Find the DC gain of the minimum-phase system at $z = 1$ rounded to 2 decimal places.", zero, pStr)
	ex := fmt.Sprintf("The zero at $z = %d$ outside the unit circle is reflected to $1/%d$ with scaling factor $%d$. The minimum-phase numerator is $%d(1 - \\frac{1}{%d}z^{-1})$, so the DC gain is $\\frac{%d - 1}{1 - %s} = %s$.", zero, zero, zero, zero, zero, zero, pStr, ans)
	return mkProblem(cid, "minphase_dc_gain", kp, q, ans, ex, meta("gain", "output/input", "minimum-phase reflection keeps unit-circle magnitude", "(Omega, H(e^{j Omega}))", "one outside zero and one inside pole", "a zero approaching the unit circle reduces the required scaling"), map[string]string{"zero": strconv.Itoa(zero), "pole": pStr})
}
