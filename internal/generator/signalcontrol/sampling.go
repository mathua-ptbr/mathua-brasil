package signalcontrol

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 21. sigctrl.sf.nyquist_shannon

func genNyquistKP1(cid string, kp int) generator.Problem {
	fmax := limit(1, 500)
	ans := 2 * fmax
	q := fmt.Sprintf("A real-valued signal is bandlimited to a maximum frequency of %d kHz. Find the minimum sampling rate in kHz required for exact reconstruction under the Nyquist-Shannon theorem.", fmax)
	ex := fmt.Sprintf("The Nyquist rate is twice the highest frequency: $f_s = 2 \\times %d = %d$ kHz.", fmax, ans)
	return mkProblem(cid, "nyquist_min_rate", kp, q, strconv.Itoa(ans), ex, meta("kHz", "frequency", "real baseband signal with two-sided spectrum", "(f, X(f))", "strictly bandlimited signal sampled above the Nyquist rate", "a signal at exactly half the sample rate needs the sampling condition stated carefully"), map[string]string{"fmax": strconv.Itoa(fmax)})
}

func genNyquistKP2(cid string, kp int) generator.Problem {
	fmax := limit(1, 100)
	tms := limit(1, 50)
	ans := 2 * fmax * tms
	q := fmt.Sprintf("A bandlimited signal has highest frequency %d kHz and is sampled at its minimum Nyquist rate for a duration of %d ms. Find the number of samples collected.", fmax, tms)
	ex := fmt.Sprintf("The minimum rate is $2 \\times %d = %d$ thousand samples per second. Over %d ms the count is $%d \\times %d = %d$ samples.", fmax, 2*fmax, tms, 2*fmax, tms, ans)
	return mkProblem(cid, "nyquist_samples_count", kp, q, strconv.Itoa(ans), ex, meta("samples", "count", "sampling at exactly twice the band edge", "(n, time)", "finite observation interval at the Nyquist rate", "doubling the duration doubles the sample count"), map[string]string{"fmax": strconv.Itoa(fmax), "T_ms": strconv.Itoa(tms)})
}

func genNyquistKP3(cid string, kp int) generator.Problem {
	fmax := limit(1, 100)
	fs := 2*fmax + limit(1, 3*fmax)
	val := float64(fs) / float64(2*fmax)
	ans := fmt2(val)
	q := fmt.Sprintf("A signal with highest frequency %d kHz is sampled at %d kHz. Find the oversampling ratio $f_s / (2 f_{\\max})$ rounded to 2 decimal places.", fmax, fs)
	ex := fmt.Sprintf("The minimum rate is $2 \\times %d = %d$ kHz, so the oversampling ratio is $\\frac{%d}{%d} = %s$.", fmax, 2*fmax, fs, 2*fmax, ans)
	return mkProblem(cid, "nyquist_oversampling_ratio", kp, q, ans, ex, meta("ratio", "dimensionless", "ratio is at least one above the Nyquist rate", "(f, X(f))", "sampling rate above twice the maximum signal frequency", "sampling at the Nyquist rate gives ratio one"), map[string]string{"fmax": strconv.Itoa(fmax), "fs": strconv.Itoa(fs)})
}

// 22. sigctrl.sf.aliasing

func genAliasingKP1(cid string, kp int) generator.Problem {
	fs := 2 * limit(2, 20)
	f0 := limit(1, 4*fs)
	for f0%fs == 0 {
		f0++
	}
	rem := f0 % fs
	alias := rem
	if rem > fs/2 {
		alias = fs - rem
	}
	q := fmt.Sprintf("A continuous sinusoid at %d Hz is sampled at $f_s = %d$ Hz without an anti-aliasing filter. Find its apparent alias frequency in $[0, f_s/2]$ in Hz.", f0, fs)
	ex := fmt.Sprintf("Reducing modulo $f_s$ gives %d Hz. Folding a frequency above $f_s/2 = %d$ Hz gives $f_s - %d = %d$ Hz.", rem, fs/2, rem, alias)
	return mkProblem(cid, "alias_folded_freq", kp, q, strconv.Itoa(alias), ex, meta("Hz", "frequency", "aliases fold about integer multiples of the sample rate", "(f, X(f))", "ideal point sampling without an anti-aliasing filter", "a tone below one half the sample rate does not fold"), map[string]string{"f0": strconv.Itoa(f0), "fs": strconv.Itoa(fs)})
}

func genAliasingKP2(cid string, kp int) generator.Problem {
	fs := 2*limit(2, 25) + 1
	f0 := limit(1, 4*fs)
	for f0%fs == 0 {
		f0++
	}
	rem := f0 % fs
	val := float64(rem)
	if rem > fs/2 {
		val = float64(fs - rem)
	}
	ans := fmt2(val)
	q := fmt.Sprintf("A tone at %d Hz is sampled at the odd rate $f_s = %d$ Hz. Find the folded alias frequency in Hz rounded to 2 decimal places.", f0, fs)
	ex := fmt.Sprintf("The remainder modulo $f_s$ is %d Hz. Since the Nyquist frequency is %s Hz, the alias is $\\min(%d, %d - %d) = %s$ Hz.", rem, fmtClean(float64(fs)/2.0), rem, fs, rem, ans)
	return mkProblem(cid, "alias_fold_odd", kp, q, ans, ex, meta("Hz", "frequency", "folding maps tones to the interval [0, fs/2]", "(f, X(f))", "point sampling with odd integer sample rate", "a remainder equal to fs/2 sits on the fold boundary"), map[string]string{"f0": strconv.Itoa(f0), "fs": strconv.Itoa(fs)})
}

func genAliasingKP3(cid string, kp int) generator.Problem {
	fs := 2 * limit(5, 30)
	guard := limit(1, fs/2-1)
	ans := fs/2 - guard
	q := fmt.Sprintf("A data-acquisition system samples at %d kHz and requires a transition guard band of %d kHz between the highest passband frequency and the Nyquist frequency. Find the highest passband frequency allowed in kHz.", fs, guard)
	ex := fmt.Sprintf("The Nyquist frequency is $%d/2 = %d$ kHz. Reserving %d kHz for the anti-aliasing transition leaves $%d - %d = %d$ kHz.", fs, fs/2, guard, fs/2, guard, ans)
	return mkProblem(cid, "alias_guard_max_freq", kp, q, strconv.Itoa(ans), ex, meta("kHz", "frequency", "passband edge lies below the Nyquist frequency by the guard band", "(f, X(f))", "finite guard band requires sampling above the Nyquist rate", "zero guard band places the passband edge at the Nyquist limit"), map[string]string{"fs": strconv.Itoa(fs), "guard": strconv.Itoa(guard)})
}

// 23. sigctrl.sf.windowing_leakage

func genWindowingKP1(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	ans := fmt2(float64(fs) / float64(n))
	q := fmt.Sprintf("An $%d$-sample discrete Fourier transform is computed from data sampled at %d kHz. Find the frequency spacing between adjacent DFT bins in kHz rounded to 2 decimal places.", n, fs)
	ex := fmt.Sprintf("A length-$%d$ observation spans $%d/%d$ ms, so bin spacing is $\\Delta f = \\frac{%d}{%d} = %s$ kHz.", n, n, fs, fs, n, ans)
	return mkProblem(cid, "window_bin_spacing", kp, q, ans, ex, meta("kHz", "frequency", "rectangular observation window of length N", "(f, X(f))", "uniform samples over a finite rectangular window", "longer observation narrows the bin spacing"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

func genWindowingKP2(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	val := 4.0 * float64(fs) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("A Hann window of length $%d$ samples is applied to data sampled at %d kHz before a DFT. Find the null-to-null main-lobe width in kHz rounded to 2 decimal places.", n, fs)
	ex := fmt.Sprintf("The Hann window main lobe is twice as wide as the rectangular window: $W = \\frac{4 f_s}{N} = \\frac{4 \\times %d}{%d} = %s$ kHz.", fs, n, ans)
	return mkProblem(cid, "window_hann_width", kp, q, ans, ex, meta("kHz", "frequency", "Hann window reduces sidelobes at the cost of a wider main lobe", "(f, W(f))", "symmetric Hann window of N samples", "rectangular window would have half this main-lobe width"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

func genWindowingKP3(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	n := limit(4, 128)
	val := 1.5 * float64(fs) / float64(n)
	ans := fmt2(val)
	q := fmt.Sprintf("A Hann window of length $%d$ samples is used at a sampling rate of %d kHz. Find its equivalent noise bandwidth in kHz rounded to 2 decimal places.", n, fs)
	ex := fmt.Sprintf("A Hann window has an equivalent noise bandwidth of $1.5$ DFT bins. Each bin is $f_s/N$, so $\\mathrm{ENBW} = 1.5 \\times \\frac{%d}{%d} = %s$ kHz.", fs, n, ans)
	return mkProblem(cid, "window_hann_enbw", kp, q, ans, ex, meta("kHz", "frequency", "equivalent noise bandwidth integrates window power", "(f, W(f))", "Hann window with coherent gain one half", "rectangular window has ENBW equal to one bin"), map[string]string{"fs": strconv.Itoa(fs), "N": strconv.Itoa(n)})
}

// 24. sigctrl.sf.fir_design

func genFIRKP1(cid string, kp int) generator.Problem {
	length := limit(3, 41)
	ans := fmt2(float64(length-1) / 2.0)
	q := fmt.Sprintf("A linear-phase FIR filter has symmetric impulse response of length $%d$ samples. Find the group delay in samples rounded to 2 decimal places.", length)
	ex := fmt.Sprintf("Symmetry about the midpoint gives group delay $\\tau = (N - 1)/2 = (%d - 1)/2 = %s$ samples.", length, ans)
	return mkProblem(cid, "fir_group_delay", kp, q, ans, ex, meta("samples", "time", "symmetric taps give constant group delay", "(n, h[n])", "type-I or type-II linear-phase FIR filter", "odd length gives an integer delay and even length gives a half-sample delay"), map[string]string{"L": strconv.Itoa(length)})
}

func genFIRKP2(cid string, kp int) generator.Problem {
	fnum := limit(1, 4)
	fc := float64(fnum) / 10.0
	fcStr := fmtClean(fc)
	length := 2*limit(2, 25) + 1
	val := 2.0 * fc
	ans := fmt2(val)
	q := fmt.Sprintf("An ideal low-pass filter with normalized cutoff frequency $f_c = %s$ cycles per sample is truncated to a symmetric FIR impulse response of length $%d$. Find the center tap $h[(L-1)/2]$ rounded to 2 decimal places.", fcStr, length)
	ex := fmt.Sprintf("At the center index the sinc formula takes its peak value $h = 2 f_c = 2 \\times %s = %s$.", fcStr, ans)
	return mkProblem(cid, "fir_center_tap", kp, q, ans, ex, meta("tap value", "dimensionless", "ideal lowpass impulse response is 2 fc sinc(2 fc n)", "(n, h[n])", "symmetric odd-length truncation of an ideal lowpass response", "a zero cutoff removes every nonzero tap"), map[string]string{"fc": fcStr, "L": strconv.Itoa(length)})
}

func genFIRKP3(cid string, kp int) generator.Problem {
	fs := limit(1, 100)
	length := limit(2, 32)
	ans := fmt2(float64(fs) / float64(length))
	q := fmt.Sprintf("An $%d$-tap moving-average FIR filter operates at a sampling rate of %d kHz. Find the frequency in kHz of its first positive spectral null rounded to 2 decimal places.", length, fs)
	ex := fmt.Sprintf("The moving-average frequency response is a Dirichlet kernel with first null at $f = f_s/L = \\frac{%d}{%d} = %s$ kHz.", fs, length, ans)
	return mkProblem(cid, "fir_ma_null", kp, q, ans, ex, meta("kHz", "frequency", "uniform tap weights create periodic spectral nulls", "(f, H(e^{j 2pi f/fs}))", "causal moving-average FIR filter at uniform sampling rate", "longer averaging pushes the first null lower"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(length)})
}

// 25. sigctrl.sf.iir_design

func genIIRKP1(cid string, kp int) generator.Problem {
	ratio10 := limit(11, 50)
	ratio := float64(ratio10) / 10.0
	ratioStr := fmtClean(ratio)
	order := limit(1, 6)
	val := 10.0 * math.Log10(1.0+math.Pow(ratio, float64(2*order)))
	ans := fmt2(val)
	q := fmt.Sprintf("A Butterworth low-pass filter has order $N = %d$. Find its attenuation in dB at the frequency $\\omega = %s\\omega_c$ rounded to 2 decimal places.", order, ratioStr)
	ex := fmt.Sprintf("For $|H(j\\omega)|^2 = \\frac{1}{1 + (\\omega/\\omega_c)^{2N}}$ and $N = %d$, the attenuation is $10\\log_{10}(1 + %s^{%d}) = %s$ dB.", order, ratioStr, 2*order, ans)
	return mkProblem(cid, "iir_butter_atten_db", kp, q, ans, ex, meta("dB", "attenuation", "positive attenuation means magnitude below unity", "(omega, H(j omega))", "analog Butterworth prototype with all poles on the left half-plane", "order zero gives zero attenuation at every frequency"), map[string]string{"ratio": ratioStr, "N": strconv.Itoa(order)})
}

func genIIRKP2(cid string, kp int) generator.Problem {
	rd10 := limit(5, 60)
	ripple := float64(rd10) / 10.0
	rippleStr := fmtClean(ripple)
	val := math.Sqrt(math.Pow(10.0, ripple/10.0) - 1.0)
	ans := fmt2(val)
	q := fmt.Sprintf("A type-I Chebyshev filter has passband ripple $R = %s$ dB. Find the ripple parameter $\\varepsilon = \\sqrt{10^{R/10} - 1}$ rounded to 2 decimal places.", rippleStr)
	ex := fmt.Sprintf("Substituting $R = %s$ dB gives $\\varepsilon = \\sqrt{10^{0.1 \\times %s} - 1} = %s$.", rippleStr, rippleStr, ans)
	return mkProblem(cid, "iir_cheby_epsilon", kp, q, ans, ex, meta("ripple parameter", "dimensionless", "passband magnitude peaks at 1/sqrt(1+epsilon^2)", "(omega, H(j omega))", "Chebyshev type-I equiripple passband", "zero ripple drives epsilon to zero and recovers a Butterworth response"), map[string]string{"R_dB": rippleStr})
}

func genIIRKP3(cid string, kp int) generator.Problem {
	fs := limit(100, 1000)
	m := limit(1, 5)
	val := (float64(fs) / math.Pi) * math.Tan(math.Pi*float64(m)/12.0)
	ans := fmt2(val)
	q := fmt.Sprintf("A digital low-pass filter has cutoff frequency $f_d = %d/12$ of its sampling rate $f_s = %d$ Hz. Using the bilinear transform prewarping formula, find the analog prototype cutoff frequency in Hz rounded to 2 decimal places.", m, fs)
	ex := fmt.Sprintf("The bilinear transform prewarps according to $f_a = \\frac{f_s}{\\pi}\\tan(\\frac{\\pi f_d}{f_s}) = \\frac{%d}{\\pi}\\tan(\\frac{%d\\pi}{12}) = %s$ Hz.", fs, m, ans)
	return mkProblem(cid, "iir_bilinear_prewarp", kp, q, ans, ex, meta("Hz", "frequency", "bilinear frequency warping maps analog infinity to digital Nyquist", "(f_d, f_a)", "prewarped analog prototype before bilinear substitution", "small digital cutoff keeps tan(x) close to x and the mapping nearly linear"), map[string]string{"fs": strconv.Itoa(fs), "m": strconv.Itoa(m)})
}

// 26. sigctrl.sf.psd_wiener_khinchin

func genPSDKP1(cid string, kp int) generator.Problem {
	amp := limit(1, 30)
	decay := limit(1, 15)
	ans := fmt2(float64(2*amp) / float64(decay))
	q := fmt.Sprintf("A wide-sense stationary process has autocorrelation $R(\\tau) = %d e^{-%d|\\tau|}$. Using the Wiener-Khinchin theorem, find its power spectral density $S(\\omega)$ at $\\omega = 0$ rounded to 2 decimal places.", amp, decay)
	ex := fmt.Sprintf("The Fourier transform of $R(\\tau)$ is $S(\\omega) = \\frac{2 \\times %d \\times %d}{%d^2 + \\omega^2}$. At $\\omega = 0$ this is $\\frac{2 \\times %d}{%d} = %s$.", amp, decay, decay, amp, decay, ans)
	return mkProblem(cid, "psd_exp_dc", kp, q, ans, ex, meta("power/Hz", "power spectral density", "autocorrelation and PSD are Fourier transform pairs", "(tau, R(tau); omega, S(omega))", "wide-sense stationary continuous-time process with exponential autocorrelation", "integrated PSD equals R(0) = amp"), map[string]string{"amp": strconv.Itoa(amp), "decay": strconv.Itoa(decay)})
}

func genPSDKP2(cid string, kp int) generator.Problem {
	n0 := limit(1, 50)
	band := limit(1, 200)
	ans := n0 * band
	q := fmt.Sprintf("White noise has two-sided power spectral density $S(f) = %d/2$ mV$^2$/Hz over all frequencies. Find the total noise power in mV$^2$ passed by an ideal bandpass filter covering $[-%d, %d]$ Hz.", n0, band, band)
	ex := fmt.Sprintf("Integrating the constant two-sided PSD over a bandwidth of $2 \\times %d = %d$ Hz gives $\\frac{%d}{2} \\times %d = %d$ mV$^2$.", band, 2*band, n0, 2*band, ans)
	return mkProblem(cid, "psd_flat_power", kp, q, strconv.Itoa(ans), ex, meta("mV^2", "power", "two-sided PSD parameter n0/2 integrates over both positive and negative bands", "(f, S(f))", "ideal two-sided white noise limited by a rectangular bandpass filter", "shrinking the bandwidth reduces total noise power proportionally"), map[string]string{"N0": strconv.Itoa(n0), "B": strconv.Itoa(band)})
}

func genPSDKP3(cid string, kp int) generator.Problem {
	amp := limit(1, 25)
	b := limit(1, 25)
	val := float64(amp*amp+b*b) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("A stationary process is the sum of two independent random-phase sinusoids with amplitudes %d and %d at distinct frequencies. Find its average power from the autocorrelation value $R(0)$ rounded to 2 decimal places.", amp, b)
	ex := fmt.Sprintf("Each random-phase sinusoid contributes amplitude squared over two to $R(0)$, so the total is $\\frac{%d^2 + %d^2}{2} = %s$.", amp, b, ans)
	return mkProblem(cid, "psd_sinusoid_power", kp, q, ans, ex, meta("power units", "amplitude^2", "R(0) equals total mean square power", "(tau, R(tau))", "stationary sum of uncorrelated random-phase sinusoids", "one sinusoid removed halves the remaining contribution"), map[string]string{"amp": strconv.Itoa(amp), "b": strconv.Itoa(b)})
}

// 27. sigctrl.sf.wiener_filter

func genWienerKP1(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	ans := fmt2(float64(sxx) / float64(sxx+snn))
	q := fmt.Sprintf("A narrowband signal has power spectral density $S_{xx} = %d$ and additive noise has $S_{nn} = %d$ at the same frequency. Find the optimal noncausal Wiener filter gain $H = S_{xx}/(S_{xx} + S_{nn})$ rounded to 2 decimal places.", sxx, snn)
	ex := fmt.Sprintf("Substituting gives $H = \\frac{%d}{%d + %d} = %s$.", sxx, sxx, snn, ans)
	return mkProblem(cid, "wiener_gain_dc", kp, q, ans, ex, meta("gain", "dimensionless", "real nonnegative PSDs give a gain between zero and one", "(omega, H(omega))", "additive uncorrelated noise with known PSDs", "zero noise pushes the gain to one and very strong noise pushes it to zero"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

func genWienerKP2(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	val := float64(sxx*snn) / float64(sxx+snn)
	ans := fmt2(val)
	q := fmt.Sprintf("At one frequency a signal and additive noise have power spectral densities $S_{xx} = %d$ and $S_{nn} = %d$. Find the residual error PSD $S_{ee} = S_{xx}S_{nn}/(S_{xx} + S_{nn})$ after optimal noncausal Wiener filtering rounded to 2 decimal places.", sxx, snn)
	ex := fmt.Sprintf("The minimum error PSD is $\\frac{S_{xx}S_{nn}}{S_{xx} + S_{nn}} = \\frac{%d \\times %d}{%d + %d} = %s$.", sxx, snn, sxx, snn, ans)
	return mkProblem(cid, "wiener_residual_psd", kp, q, ans, ex, meta("power/Hz", "power spectral density", "error PSD is harmonic-like combination of signal and noise PSDs", "(omega, S_ee(omega))", "noncausal Wiener filter with known power spectral densities", "zero noise gives zero residual error"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

func genWienerKP3(cid string, kp int) generator.Problem {
	sxx := limit(1, 60)
	snn := limit(1, 60)
	val := float64(snn) / float64(sxx+snn)
	ans := fmt2(val)
	q := fmt.Sprintf("At a frequency where signal PSD is $S_{xx} = %d$ and noise PSD is $S_{nn} = %d$, find the normalized mean-square error $S_{ee}/S_{xx}$ of the optimal noncausal Wiener filter rounded to 2 decimal places.", sxx, snn)
	ex := fmt.Sprintf("Since $S_{ee} = \\frac{S_{xx}S_{nn}}{S_{xx} + S_{nn}}$, dividing by $S_{xx}$ gives $\\frac{S_{nn}}{S_{xx} + S_{nn}} = \\frac{%d}{%d + %d} = %s$.", snn, sxx, snn, ans)
	return mkProblem(cid, "wiener_nmse_fraction", kp, q, ans, ex, meta("ratio", "dimensionless", "normalized error is between zero and one", "(omega, error ratio)", "noncausal Wiener filter with known signal and noise PSDs", "high signal-to-noise ratio drives normalized error to zero"), map[string]string{"Sxx": strconv.Itoa(sxx), "Snn": strconv.Itoa(snn)})
}

// 28. sigctrl.sf.stft_spectrogram

func genSTFTKP1(cid string, kp int) generator.Problem {
	fs := limit(100, 8000)
	length := limit(16, 256)
	ans := fmt2(float64(fs) / float64(length))
	q := fmt.Sprintf("A short-time Fourier transform uses a window of $%d$ samples at a sampling rate of %d Hz. Find the frequency bin spacing in Hz rounded to 2 decimal places.", length, fs)
	ex := fmt.Sprintf("Within each frame the DFT bin spacing is $\\Delta f = \\frac{f_s}{L} = \\frac{%d}{%d} = %s$ Hz.", fs, length, ans)
	return mkProblem(cid, "stft_bin_spacing", kp, q, ans, ex, meta("Hz", "frequency", "local DFT over a fixed window length L", "(t, f)", "stationary frame shorter than the signal duration", "shorter windows widen the frequency bins"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(length)})
}

func genSTFTKP2(cid string, kp int) generator.Problem {
	length := limit(16, 256)
	fsKHz := limit(2, 20)
	ans := fmt2(float64(length) / float64(fsKHz))
	q := fmt.Sprintf("An STFT window contains %d samples and the sampling rate is %d kHz. Find the time duration of the window in milliseconds rounded to 2 decimal places.", length, fsKHz)
	ex := fmt.Sprintf("At %d kHz there are %d samples per millisecond, so the window lasts $L/f_s = \\frac{%d}{%d} = %s$ ms.", fsKHz, fsKHz, length, fsKHz, ans)
	return mkProblem(cid, "stft_window_ms", kp, q, ans, ex, meta("ms", "time", "window duration is length divided by sample rate", "(t, f)", "uniform sampling with a fixed analysis window", "a longer window improves frequency resolution and worsens time resolution"), map[string]string{"L": strconv.Itoa(length), "fs_kHz": strconv.Itoa(fsKHz)})
}

func genSTFTKP3(cid string, kp int) generator.Problem {
	n := limit(100, 500)
	length := limit(16, 64)
	hop := limit(1, 20)
	for n < length {
		n += length
	}
	frames := (n-length)/hop + 1
	q := fmt.Sprintf("A signal of %d samples is analyzed with a window of %d samples and hop size %d samples. Determine the number of full analysis frames formed.", n, length, hop)
	ex := fmt.Sprintf("The first frame starts at sample zero and each hop advances %d samples. The frame count is $\\lfloor(%d - %d)/%d\\rfloor + 1 = %d$.", hop, n, length, hop, frames)
	return mkProblem(cid, "stft_frame_count", kp, q, strconv.Itoa(frames), ex, meta("frames", "count", "frame starts advance by the hop size until the window leaves the signal", "(t, f)", "complete windows only with uniform hop", "a hop of one produces nearly one frame per sample"), map[string]string{"N": strconv.Itoa(n), "L": strconv.Itoa(length), "H": strconv.Itoa(hop)})
}

// 29. sigctrl.sf.wavelets

func genWaveletsKP1(cid string, kp int) generator.Problem {
	a := limit(-40, 40)
	b := limit(-40, 40)
	if a == 0 && b == 0 {
		a = 3
	}
	val := float64(a+b) / math.Sqrt2
	ans := fmt2(val)
	q := fmt.Sprintf("A two-sample Haar analysis filter receives the pair $x[0] = %d$ and $x[1] = %d$. Find the level-one approximation coefficient $(x[0] + x[1])/\\sqrt{2}$ rounded to 2 decimal places.", a, b)
	ex := fmt.Sprintf("The Haar low-pass branch averages with normalization $1/\\sqrt{2}$: $\\frac{%d + (%d)}{\\sqrt{2}} = %s$.", a, b, ans)
	return mkProblem(cid, "haar_approx", kp, q, ans, ex, meta("coefficient units", "sample/dimensionless", "orthonormal Haar scaling filter preserves energy", "(n, coefficient)", "finite pair with orthonormal Haar filter bank", "equal samples reduce to sqrt(2) times the common value"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genWaveletsKP2(cid string, kp int) generator.Problem {
	a := limit(-40, 40)
	b := limit(-40, 40)
	if a == 0 && b == 0 {
		b = 3
	}
	val := float64(a-b) / math.Sqrt2
	ans := fmt2(val)
	q := fmt.Sprintf("A two-sample Haar analysis filter receives the pair $x[0] = %d$ and $x[1] = %d$. Find the level-one detail coefficient $(x[0] - x[1])/\\sqrt{2}$ rounded to 2 decimal places.", a, b)
	ex := fmt.Sprintf("The Haar high-pass branch subtracts with normalization $1/\\sqrt{2}$: $\\frac{%d - (%d)}{\\sqrt{2}} = %s$.", a, b, ans)
	return mkProblem(cid, "haar_detail", kp, q, ans, ex, meta("coefficient units", "sample/dimensionless", "Haar detail measures a difference between adjacent samples", "(n, coefficient)", "finite pair with orthonormal Haar filter bank", "equal samples have zero detail coefficient"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)})
}

func genWaveletsKP3(cid string, kp int) generator.Problem {
	a := limit(-30, 30)
	b := limit(-30, 30)
	c := limit(-30, 30)
	d := limit(-30, 30)
	val := float64((a-b)*(a-b)+(c-d)*(c-d)) / 2.0
	ans := fmt2(val)
	q := fmt.Sprintf("A four-sample signal is $x = [%d, %d, %d, %d]$. Find the total energy of its two level-one Haar detail coefficients rounded to 2 decimal places.", a, b, c, d)
	ex := fmt.Sprintf("The two detail coefficients are $(%d - (%d))/\\sqrt{2}$ and $(%d - (%d))/\\sqrt{2}$. Their squared sum is $\\frac{(%d - (%d))^2 + (%d - (%d))^2}{2} = %s$.", a, b, c, d, a, b, c, d, ans)
	return mkProblem(cid, "haar_detail_energy", kp, q, ans, ex, meta("energy", "sample^2", "orthogonal Haar transform preserves total energy across subbands", "(n, coefficient)", "four samples decomposed by one level of Haar analysis", "a constant pair contributes zero detail energy"), map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)})
}

// 30. sigctrl.sf.multirate

func genMultirateKP1(cid string, kp int) generator.Problem {
	factor := limit(2, 12)
	base := limit(8, 500)
	fs := base * factor
	q := fmt.Sprintf("A discrete-time signal sampled at %d Hz is passed through an ideal decimator with downsampling factor $M = %d$. Find the output sample rate in Hz.", fs, factor)
	ex := fmt.Sprintf("Decimation by $M$ keeps every $M$-th sample, so the output rate is $f_s/M = %d/%d = %d$ Hz.", fs, factor, base)
	return mkProblem(cid, "multirate_decimate_rate", kp, q, strconv.Itoa(base), ex, meta("Hz", "frequency", "decimation lowers the sampling rate by integer M", "(n, x[n])", "decimation preceded by an ideal anti-aliasing low-pass filter", "factor one leaves the rate unchanged"), map[string]string{"fs": strconv.Itoa(fs), "M": strconv.Itoa(factor)})
}

func genMultirateKP2(cid string, kp int) generator.Problem {
	factor := limit(2, 12)
	base := limit(8, 500)
	fs := base
	out := base * factor
	q := fmt.Sprintf("A discrete-time signal sampled at %d Hz is upsampled by inserting zeros with factor $L = %d$ and then low-pass filtered. Find the final output sample rate in Hz.", fs, factor)
	ex := fmt.Sprintf("Interpolation by $L$ raises the sample rate to $L f_s = %d \\times %d = %d$ Hz.", factor, fs, out)
	return mkProblem(cid, "multirate_interp_rate", kp, q, strconv.Itoa(out), ex, meta("Hz", "frequency", "zero insertion raises the sample rate by integer L", "(n, x[n])", "interpolation with an ideal imaging low-pass filter", "factor one leaves the rate unchanged"), map[string]string{"fs": strconv.Itoa(fs), "L": strconv.Itoa(factor)})
}

func genMultirateKP3(cid string, kp int) generator.Problem {
	factor := limit(2, 8)
	perBranch := limit(4, 60)
	length := factor * perBranch
	q := fmt.Sprintf("A length-%d FIR filter is implemented in polyphase form for decimation by $M = %d$. Find the number of multiplications per output sample needed by the polyphase structure.", length, factor)
	ex := fmt.Sprintf("The $%d$ taps split into $%d$ polyphase branches of length $N/M = %d/%d = %d$, which is the work per output sample.", length, factor, length, factor, perBranch)
	return mkProblem(cid, "multirate_polyphase_mults", kp, q, strconv.Itoa(perBranch), ex, meta("multiplications/sample", "count/sample", "polyphase decimator computes only the branches contributing to each output", "(n, cost)", "FIR length divisible by decimation factor", "factor one recovers the direct-form cost N"), map[string]string{"N": strconv.Itoa(length), "M": strconv.Itoa(factor)})
}
