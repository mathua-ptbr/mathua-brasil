package informationtheory

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func continuousConcepts() []infoGen {
	return []infoGen{
		{id: "info.cont.differential_entropy", label: "Differential entropy of continuous random variables", kps: [3]kpFunc{genDEUniform, genDEGaussian, genDEExponential}},
		{id: "info.cont.gaussian_max_ent", label: "Gaussian maximizes differential entropy", kps: [3]kpFunc{genGMEVariance, genGMEUniformSupport, genGMEKLGap}},
		{id: "info.cont.quantization_ent", label: "Uniform quantization and differential entropy limit", kps: [3]kpFunc{genQEApprox, genQEMSE, genQEResolution}},
		{id: "info.cont.awgn_channel", label: "Additive white Gaussian noise channel", kps: [3]kpFunc{genAWGNRatio, genAWGNDb, genAWGNRequiredSNR}},
		{id: "info.cont.shannon_hartley", label: "Bandlimited channels and the Shannon-Hartley theorem", kps: [3]kpFunc{genSHCapacity, genSHSpectral, genSHBandwidth}},
		{id: "info.cont.power_bandwidth", label: "Power-bandwidth tradeoff and Shannon limit", kps: [3]kpFunc{genPWExpansion, genPWGap, genPWDb}},
		{id: "info.cont.parallel_gaussian", label: "Parallel Gaussian channels and water-filling", kps: [3]kpFunc{genPGWaterlevel, genPGPower, genPGCapacity}},
		{id: "info.cont.colored_gaussian", label: "Colored Gaussian noise and spectral water-filling", kps: [3]kpFunc{genCGWaterlevel, genCGPowerThird, genCGCapacity}},
		{id: "info.cont.mimo_capacity", label: "Multi-antenna MIMO Gaussian channels", kps: [3]kpFunc{genMIMOEqualModes, genMIMORank1, genMIMORankBound}},
		{id: "info.cont.epi", label: "Entropy power inequality", kps: [3]kpFunc{genEPISumPower, genEPISumEntropy, genEPIPowerFromEntropy}},
	}
}

func genDEUniform(concept string, kp int) generator.Problem {
	l := limit(2, 1000)
	val := log2(float64(l))
	ans := f3(val)
	q := fmt.Sprintf("A continuous random variable is uniform on an interval of length %d. Compute its differential entropy in bits. Round to 3 decimal places.", l)
	ex := fmt.Sprintf("For Uniform[a,b] the differential entropy is log2(b-a) = log2(%d) = %s bits.", l, ans)
	return mk(concept, "de_uniform", kp, q, ans, ex, "bits", map[string]string{"l": i2s(l)})
}

func genDEGaussian(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v))
	ans := f3(val)
	q := fmt.Sprintf("A Gaussian random variable has variance %d. Compute its differential entropy in bits. Round to 3 decimal places.", v)
	ex := fmt.Sprintf("For a Gaussian with variance %d, h(X) = 0.5 log2(2 pi e times variance) = %s bits.", v, ans)
	return mk(concept, "de_gaussian", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v)})
}

func genDEExponential(concept string, kp int) generator.Problem {
	mu := limit(1, 1000)
	val := log2(math.E * float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("An exponential random variable has mean %d. Compute its differential entropy in bits. Round to 3 decimal places.", mu)
	ex := fmt.Sprintf("For an exponential with mean mu = %d the density has rate 1/mu, so h(X) = log2(e mu) = %s bits.", mu, ans)
	return mk(concept, "de_exponential", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genGMEVariance(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v))
	ans := f3(val)
	q := fmt.Sprintf("A continuous distribution has variance %d. Compute the maximum differential entropy among distributions with this variance, attained by the Gaussian, in bits. Round to 3 decimal places.", v)
	ex := fmt.Sprintf("The Gaussian maximizes differential entropy at fixed variance, giving 0.5 log2(2 pi e times %d) = %s bits.", v, ans)
	return mk(concept, "gme_gaussian_variance", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v)})
}

func genGMEUniformSupport(concept string, kp int) generator.Problem {
	a := limit(2, 1000)
	val := log2(float64(a))
	ans := f3(val)
	q := fmt.Sprintf("A continuous random variable is supported on an interval of length %d. Compute the maximum differential entropy over all densities on this interval in bits. Round to 3 decimal places.", a)
	ex := fmt.Sprintf("The uniform density on an interval of length %d maximizes entropy under a support constraint, with h = log2(%d) = %s bits.", a, a, ans)
	return mk(concept, "gme_uniform_support", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a)})
}

func genGMEKLGap(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	hf := limit(1, 2)
	hg := 0.5 * log2(2*math.Pi*math.E*float64(v))
	val := hg - float64(hf)
	ans := f3(val)
	q := fmt.Sprintf("A density with mean 0 and variance %d has differential entropy %d bits. Compute its KL divergence to the Gaussian with matching mean and variance, which equals h(G) - h(f) in bits. Round to 3 decimal places.", v, hf)
	ex := fmt.Sprintf("The matching Gaussian has differential entropy 0.5 log2(2 pi e times %d) = %.4f bits; subtracting %d gives KL divergence %s bits, which is nonnegative.", v, hg, hf, ans)
	return mk(concept, "gme_kl_gap", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v), "hf": i2s(hf)})
}

func genQEApprox(concept string, kp int) generator.Problem {
	h := limit(4, 1000)
	k := limit(1, 3)
	// Delta = 2^{-k}, so -log2(Delta) = k and H(X_Delta) is about h(X) + k.
	val := float64(h + k)
	ans := f3(val)
	q := fmt.Sprintf("A continuous source has differential entropy %d bits and is quantized with step size Delta = 2 raised to the power minus %d. Use the quantized entropy approximation h(X) - log2(Delta) in bits. Round to 3 decimal places.", h, k)
	ex := fmt.Sprintf("Since log2(2 raised to the power minus %d) = -%d, minus log2(Delta) is %d and the approximation gives %d + %d = %s bits.", k, k, k, h, k, ans)
	return mk(concept, "qe_entropy_approx", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h), "k": i2s(k)})
}

func genQEMSE(concept string, kp int) generator.Problem {
	d := limit(2, 1000)
	val := float64(d*d) / 12
	ans := f3(val)
	q := fmt.Sprintf("A uniform scalar quantizer has step size %d. Compute the mean squared quantization error for a source whose error is uniform on [-Delta/2, Delta/2], which equals Delta squared divided by 12. Round to 3 decimal places.", d)
	ex := fmt.Sprintf("Variance of Uniform[-%d/2, %d/2] is %d squared divided by 12 = %s.", d, d, d, ans)
	return mk(concept, "qe_mse_uniform", kp, q, ans, ex, "squared units", map[string]string{"d": i2s(d)})
}

func genQEResolution(concept string, kp int) generator.Problem {
	n := limit(2, 10000)
	val := log2(float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A uniform scalar quantizer uses %d reconstruction levels. Compute its rate in bits per sample, log2(%d). Round to 3 decimal places.", n, n)
	ex := fmt.Sprintf("Identifying one of %d levels requires log2(%d) = %s bits per sample.", n, n, ans)
	return mk(concept, "qe_resolution_bits", kp, q, ans, ex, "bits/sample", map[string]string{"n": i2s(n)})
}

func genAWGNRatio(concept string, kp int) generator.Problem {
	s := limit(1, 1000)
	n := limit(1, 100)
	val := 0.5 * log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A real additive white Gaussian noise channel has signal power %d and noise power %d. Compute its capacity in bits per channel use using 0.5 log2(1 + S/N). Round to 3 decimal places.", s, n)
	ex := fmt.Sprintf("With SNR = %d/%d, capacity is 0.5 log2(1 + %d/%d) = %s bits per use.", s, n, s, n, ans)
	return mk(concept, "awgn_capacity_ratio", kp, q, ans, ex, "bits/use", map[string]string{"s": i2s(s), "n": i2s(n)})
}

func genAWGNDb(concept string, kp int) generator.Problem {
	db10 := limit(0, 1000)
	db := float64(db10) / 10
	snr := math.Pow(10, db/10)
	val := 0.5 * log2(1+snr)
	ans := f3(val)
	q := fmt.Sprintf("A real AWGN channel operates at signal-to-noise ratio %d/10 dB. Convert to a linear ratio and compute capacity 0.5 log2(1 + SNR) in bits per use. Round to 3 decimal places.", db10)
	ex := fmt.Sprintf("SNR = 10 raised to the power %d/100 = %.4f, so capacity is 0.5 log2(1 + %.4f) = %s bits per use.", db10, snr, snr, ans)
	return mk(concept, "awgn_capacity_db", kp, q, ans, ex, "bits/use", map[string]string{"db10": i2s(db10)})
}

func genAWGNRequiredSNR(concept string, kp int) generator.Problem {
	rden := limit(2, 100)
	rnum := limit(1, 15*rden)
	exp := 2 * float64(rnum) / float64(rden)
	snr := math.Pow(2, exp) - 1
	ans := f2(snr)
	q := fmt.Sprintf("A real AWGN channel must achieve spectral efficiency R = %d/%d bits per channel use. Compute the minimum required linear signal-to-noise ratio 2 raised to the power 2R minus 1. Round to 2 decimal places.", rnum, rden)
	ex := fmt.Sprintf("Since 2R = 2 times %d/%d, the required SNR is 2 raised to the power %.4f minus 1 = %s.", rnum, rden, exp, ans)
	return mk(concept, "awgn_required_snr", kp, q, ans, ex, "linear SNR", map[string]string{"rnum": i2s(rnum), "rden": i2s(rden)})
}

func genSHCapacity(concept string, kp int) generator.Problem {
	bKhz := limit(1, 100)
	s := limit(1, 200)
	n := limit(1, 100)
	val := float64(bKhz) * log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A bandlimited additive white Gaussian noise channel has bandwidth %d kHz and SNR = %d/%d. Apply the Shannon-Hartley theorem C = B log2(1 + S/N) and compute capacity in kilobits per second. Round to 3 decimal places.", bKhz, s, n)
	ex := fmt.Sprintf("Capacity is %d kHz times log2(1 + %d/%d), which equals %s kbps.", bKhz, s, n, ans)
	return mk(concept, "sh_capacity_kbps", kp, q, ans, ex, "kbps", map[string]string{"b_khz": i2s(bKhz), "s": i2s(s), "n": i2s(n)})
}

func genSHSpectral(concept string, kp int) generator.Problem {
	s := limit(1, 200)
	n := limit(1, 100)
	val := log2(1 + float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A bandlimited AWGN channel has signal power %d and noise power %d. Compute its spectral efficiency C/B = log2(1 + S/N) in bits per second per hertz. Round to 3 decimal places.", s, n)
	ex := fmt.Sprintf("Spectral efficiency is log2(1 + %d/%d) = %s bits/s/Hz.", s, n, ans)
	return mk(concept, "sh_spectral_efficiency", kp, q, ans, ex, "bits/s/Hz", map[string]string{"s": i2s(s), "n": i2s(n)})
}

func genSHBandwidth(concept string, kp int) generator.Problem {
	r := limit(1, 500)
	s := limit(1, 200)
	n := limit(1, 100)
	val := float64(r) / log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A channel must deliver %d kbps at SNR = %d/%d. Invert the Shannon-Hartley theorem to compute the required bandwidth B = R / log2(1 + S/N) in kHz. Round to 3 decimal places.", r, s, n)
	ex := fmt.Sprintf("Divide %d kbps by log2(1 + %d/%d) to obtain %s kHz.", r, s, n, ans)
	return mk(concept, "sh_required_bandwidth", kp, q, ans, ex, "kHz", map[string]string{"r_kbps": i2s(r), "s": i2s(s), "n": i2s(n)})
}

func genPWExpansion(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := float64(b) * (math.Pow(2, 1/float64(b)) - 1)
	ans := f3(val)
	q := fmt.Sprintf("A communication system expands bandwidth by a factor b = %d relative to its data rate. Compute the required linear Eb/N0 = b times (2 raised to the power 1/b minus 1). Round to 3 decimal places.", b)
	ex := fmt.Sprintf("Substitute b = %d: %d times (2 raised to the power 1/%d minus 1) = %s, approaching ln 2 as b grows.", b, b, b, ans)
	return mk(concept, "pw_expansion_ebno", kp, q, ans, ex, "dimensionless", map[string]string{"b": i2s(b)})
}

func genPWGap(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := float64(b)*(math.Pow(2, 1/float64(b))-1) - math.Ln2
	ans := f4(val)
	q := fmt.Sprintf("With bandwidth expansion factor b = %d, compute the gap b times (2 raised to the power 1/b minus 1) minus ln 2 above the infinite-bandwidth Shannon limit in linear Eb/N0 units. Round to 4 decimal places.", b)
	ex := fmt.Sprintf("The required Eb/N0 is %.4f and subtract ln 2 = %.4f to leave a gap of %s.", float64(b)*(math.Pow(2, 1/float64(b))-1), math.Ln2, ans)
	return mk(concept, "pw_limit_gap", kp, q, ans, ex, "dimensionless", map[string]string{"b": i2s(b)})
}

func genPWDb(concept string, kp int) generator.Problem {
	rnum := limit(1, 200)
	r := float64(rnum) / 2
	ebno := (math.Pow(2, r) - 1) / r
	db := 10 * math.Log10(ebno)
	ans := f3(db)
	q := fmt.Sprintf("A system operates at spectral efficiency R = %d/2 bits per second per hertz. Compute the minimum Eb/N0 = (2 raised to the power R minus 1)/R in decibels using 10 log10 of the linear ratio. Round to 3 decimal places.", rnum)
	ex := fmt.Sprintf("At R = %.1f bits/s/Hz the linear minimum is %.4f, which is %s dB.", r, ebno, ans)
	return mk(concept, "pw_ebno_db", kp, q, ans, ex, "dB", map[string]string{"rnum": i2s(rnum)})
}

func genPGWaterlevel(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	level := float64(p+n1+n2) / 2
	ans := f3(level)
	q := fmt.Sprintf("Two parallel Gaussian channels have noise variances %d and %d with total transmit power %d. Both channels are active, so water-filling gives level (P+N1+N2)/2. Compute the water level. Round to 3 decimal places.", n1, n2, p)
	ex := fmt.Sprintf("Allocate power so P1 + P2 = %d and P1 - P2 = N1 - N2; the common water level is (%d + %d + %d)/2 = %s.", p, p, n1, n2, ans)
	return mk(concept, "pg_waterlevel", kp, q, ans, ex, "power units", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genPGPower(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	p1 := float64(p+n2-n1) / 2
	ans := f3(p1)
	q := fmt.Sprintf("Two parallel Gaussian channels have noise variances %d and %d with total power %d. Compute the water-filling power allocated to channel 1, P1 = (P + N2 - N1)/2, rounded to 3 decimal places.", n1, n2, p)
	ex := fmt.Sprintf("Equalizing levels P1 + N1 = P2 + N2 with P1 + P2 = %d gives P1 = (%d + %d - %d)/2 = %s.", p, p, n2, n1, ans)
	return mk(concept, "pg_power_channel1", kp, q, ans, ex, "power units", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genPGCapacity(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	p1 := float64(p+n2-n1) / 2
	p2 := float64(p+n1-n2) / 2
	val := 0.5*log2(1+p1/float64(n1)) + 0.5*log2(1+p2/float64(n2))
	ans := f3(val)
	q := fmt.Sprintf("Two parallel Gaussian channels have noise variances %d and %d with total power %d. Compute the water-filling capacity in bits per use. Round to 3 decimal places.", n1, n2, p)
	ex := fmt.Sprintf("Water-filling powers are %.3f and %.3f; summing 0.5 log2(1 + Pi/Ni) gives %s bits per use.", p1, p2, ans)
	return mk(concept, "pg_capacity", kp, q, ans, ex, "bits/use", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genCGWaterlevel(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	if n3 < m {
		// Recompute lower bound using the largest noise among the three.
		p = 2*m - n1 - n3 + extra
		if n2 == m {
			p = 2*m - n1 - n3 + extra
		}
	}
	// Ensure all three channels are active: level > max(ni).
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	ans := f3(level)
	q := fmt.Sprintf("A colored Gaussian noise channel is split into three parallel subchannels with noise variances %d, %d and %d and total power %d. All three subchannels are active. Compute the water-filling level. Round to 3 decimal places.", n1, n2, n3, p)
	ex := fmt.Sprintf("With all three active, the level is (P + N1 + N2 + N3)/3 = (%d + %d + %d + %d)/3 = %s.", p, n1, n2, n3, ans)
	return mk(concept, "cg_waterlevel_three", kp, q, ans, ex, "power units", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genCGPowerThird(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	p3 := level - float64(n3)
	ans := f3(p3)
	q := fmt.Sprintf("A colored Gaussian channel has three parallel subchannels with noise variances %d, %d and %d and total power %d. Compute the water-filling power allocated to subchannel 3. Round to 3 decimal places.", n1, n2, n3, p)
	ex := fmt.Sprintf("The common level is %.4f, so subchannel 3 receives level - N3 = %.4f - %d = %s.", level, level, n3, ans)
	return mk(concept, "cg_power_third", kp, q, ans, ex, "power units", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genCGCapacity(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	val := 0.5*log2(1+(level-float64(n1))/float64(n1)) + 0.5*log2(1+(level-float64(n2))/float64(n2)) + 0.5*log2(1+(level-float64(n3))/float64(n3))
	ans := f3(val)
	q := fmt.Sprintf("A colored Gaussian channel has three parallel subchannels with noise variances %d, %d and %d and total power %d. Compute its water-filling capacity in bits per use. Round to 3 decimal places.", n1, n2, n3, p)
	ex := fmt.Sprintf("At water level %.4f the allocated powers are level minus each Ni, and summing 0.5 log2(1 + Pi/Ni) gives %s bits per use.", level, ans)
	return mk(concept, "cg_capacity_three", kp, q, ans, ex, "bits/use", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genMIMOEqualModes(concept string, kp int) generator.Problem {
	r := limit(1, 8)
	per := limit(1, 100)
	p := per * r
	n := limit(1, 100)
	val := float64(r) * 0.5 * log2(1+float64(per)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A MIMO Gaussian channel has r = %d equal eigenmodes, total transmit power %d and noise variance %d per mode. With equal power allocation across modes, compute the capacity in bits per use. Round to 3 decimal places.", r, p, n)
	ex := fmt.Sprintf("Each mode receives %d/%d = %d units of power, contributing 0.5 log2(1 + %d/%d); summing %d modes gives %s bits per use.", p, r, per, per, n, r, ans)
	return mk(concept, "mimo_equal_modes", kp, q, ans, ex, "bits/use", map[string]string{"r": i2s(r), "p": i2s(p), "n": i2s(n)})
}

func genMIMORank1(concept string, kp int) generator.Problem {
	g := limit(1, 100)
	p := limit(1, 200)
	n := limit(1, 100)
	val := 0.5 * log2(1+float64(g*p)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A rank-one MIMO Gaussian channel has channel gain %d, transmit power %d and noise variance %d. Compute its capacity 0.5 log2(1 + gP/N) in bits per use. Round to 3 decimal places.", g, p, n)
	ex := fmt.Sprintf("Combine the gain and power: 0.5 log2(1 + %d times %d divided by %d) = %s bits per use.", g, p, n, ans)
	return mk(concept, "mimo_rank1_beamforming", kp, q, ans, ex, "bits/use", map[string]string{"g": i2s(g), "p": i2s(p), "n": i2s(n)})
}

func genMIMORankBound(concept string, kp int) generator.Problem {
	nt := limit(1, 100)
	nr := limit(1, 100)
	rank := nt
	if nr < rank {
		rank = nr
	}
	ans := f2(float64(rank))
	q := fmt.Sprintf("A MIMO channel has %d transmit antennas and %d receive antennas. Compute the maximum number of parallel spatial streams min(Nt,Nr). Round to 2 decimal places.", nt, nr)
	ex := fmt.Sprintf("The rank cannot exceed either antenna count, so min(%d,%d) = %d parallel streams.", nt, nr, rank)
	return mk(concept, "mimo_rank_bound", kp, q, ans, ex, "streams", map[string]string{"nt": i2s(nt), "nr": i2s(nr)})
}

func genEPISumPower(concept string, kp int) generator.Problem {
	v1 := limit(1, 500)
	v2 := limit(1, 500)
	val := float64(v1 + v2)
	ans := f2(val)
	q := fmt.Sprintf("Two independent Gaussian variables have variances %d and %d. By the entropy power inequality with equality for Gaussian variables, compute the entropy power of their sum. Round to 2 decimal places.", v1, v2)
	ex := fmt.Sprintf("Each Gaussian has entropy power equal to its variance, so N(X+Y) = %d + %d = %s.", v1, v2, ans)
	return mk(concept, "epi_gaussian_sum_power", kp, q, ans, ex, "variance units", map[string]string{"v1": i2s(v1), "v2": i2s(v2)})
}

func genEPISumEntropy(concept string, kp int) generator.Problem {
	v1 := limit(1, 500)
	v2 := limit(1, 500)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v1+v2))
	ans := f3(val)
	q := fmt.Sprintf("Two independent Gaussian variables have variances %d and %d. Compute the differential entropy of their sum in bits. Round to 3 decimal places.", v1, v2)
	ex := fmt.Sprintf("The sum is Gaussian with variance %d + %d = %d, so its differential entropy is 0.5 log2(2 pi e times %d) = %s bits.", v1, v2, v1+v2, v1+v2, ans)
	return mk(concept, "epi_gaussian_sum_entropy", kp, q, ans, ex, "bits", map[string]string{"v1": i2s(v1), "v2": i2s(v2)})
}

func genEPIPowerFromEntropy(concept string, kp int) generator.Problem {
	hnum := limit(1, 40)
	val := math.Pow(2, float64(hnum)/2) / (2 * math.Pi * math.E)
	ans := f3(val)
	q := fmt.Sprintf("A continuous random variable has differential entropy h = %d/4 bits. Compute its entropy power N(X) = (1/(2 pi e)) times 2 raised to the power 2h(X). Round to 3 decimal places.", hnum)
	ex := fmt.Sprintf("With h = %d/4 bits, 2h = %d/2 and N(X) = 2 raised to the power %d/2 divided by 2 pi e = %s.", hnum, hnum, hnum, ans)
	return mk(concept, "epi_power_from_entropy", kp, q, ans, ex, "variance units", map[string]string{"hnum": i2s(hnum)})
}
