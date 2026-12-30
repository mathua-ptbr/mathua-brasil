package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func advancedConcepts() []infoGen {
	return []infoGen{
		{id: "info.adv.rate_distortion", label: "Lossy compression and the rate-distortion function", kps: [3]kpFunc{genRDBinary, genRDGaussian, genRDDistortion}},
		{id: "info.adv.rd_binary_gaussian", label: "Binary and Gaussian rate-distortion curves", kps: [3]kpFunc{genRDBGHalf, genRDBGGaussian, genRDBGDistortion}},
		{id: "info.adv.blahut_arimoto", label: "Blahut-Arimoto alternating optimization", kps: [3]kpFunc{genBAOutput, genBAPosterior, genBAMI}},
		{id: "info.adv.fisher_debruijn", label: "Fisher information and de Bruijn's identity", kps: [3]kpFunc{genFDGaussian, genFDLaplace, genFDDerivative}},
		{id: "info.adv.max_entropy_dist", label: "Maximum-entropy distributions under moment constraints", kps: [3]kpFunc{genMEUniform, genMEGeometric, genMEExponential}},
		{id: "info.adv.method_of_types", label: "Method of types and empirical distributions", kps: [3]kpFunc{genMTClassSize, genMTNumberTypes, genMTProbUniform}},
		{id: "info.adv.sanov_theorem", label: "Sanov's theorem and large-deviation exponents", kps: [3]kpFunc{genSanovKL, genSanovExponent, genSanovNats}},
		{id: "info.adv.mac_capacity", label: "Multiple-access channel capacity region", kps: [3]kpFunc{genMACSum, genMACCornerR1, genMACCornerR2}},
		{id: "info.adv.slepian_wolf", label: "Distributed source coding and Slepian-Wolf theorem", kps: [3]kpFunc{genSWJoint, genSWConditional, genSWSaving}},
		{id: "info.adv.broadcast_degraded", label: "Degraded broadcast channels and superposition coding", kps: [3]kpFunc{genBCStrong, genBCWeak, genBCSum}},
	}
}

func genRDBinary(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(2, den-2)
	maxD := pn
	if den-pn < maxD {
		maxD = den - pn
	}
	dn := limit(1, maxD)
	p, d := float64(pn)/float64(den), float64(dn)/float64(den)
	val := h2(p) - h2(d)
	ans := f3(val)
	q := fmt.Sprintf("A Bernoulli source has p = %d/%d and is encoded with Hamming distortion D = %d/%d. Compute the rate-distortion function R(D) = H(p) - H(D) in bits. Round to 3 decimal places.", pn, den, dn, den)
	ex := fmt.Sprintf("Evaluate h2(%d/%d) - h2(%d/%d) = %s bits.", pn, den, dn, den, ans)
	return mk(concept, "rd_binary_hamming", kp, q, ans, ex, "bits/symbol", map[string]string{"pn": i2s(pn), "dn": i2s(dn), "den": i2s(den)})
}

func genRDGaussian(concept string, kp int) generator.Problem {
	v := limit(2, 2000)
	d := limit(1, v-1)
	val := 0.5 * log2(float64(v)/float64(d))
	ans := f3(val)
	q := fmt.Sprintf("A Gaussian source has variance %d and squared-error distortion D = %d. Compute its rate-distortion function 0.5 log2(variance/D) in bits per symbol. Round to 3 decimal places.", v, d)
	ex := fmt.Sprintf("Substitute variance %d and distortion %d: 0.5 log2(%d/%d) = %s bits per symbol.", v, d, v, d, ans)
	return mk(concept, "rd_gaussian", kp, q, ans, ex, "bits/symbol", map[string]string{"v": i2s(v), "d": i2s(d)})
}

func genRDDistortion(concept string, kp int) generator.Problem {
	v := limit(2, 1000)
	r := limit(1, 10)
	d := float64(v) / math.Pow(2, float64(2*r))
	ans := f4(d)
	q := fmt.Sprintf("A Gaussian source has variance %d and must be sent at rate R = %d bits per symbol. Compute the minimum squared-error distortion D = variance times 2 raised to the power minus 2R. Round to 4 decimal places.", v, r)
	ex := fmt.Sprintf("D = %d times 2 raised to the power minus %d = %s, the inverse of R(D) = 0.5 log2(variance/D).", v, 2*r, ans)
	return mk(concept, "rd_gaussian_distortion", kp, q, ans, ex, "squared units", map[string]string{"v": i2s(v), "r": i2s(r)})
}

func genRDBGHalf(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256, 512, 1024}
	den := dens[rand.Intn(len(dens))]
	dn := limit(1, den/2-1)
	d := float64(dn) / float64(den)
	val := 1 - h2(d)
	ans := f3(val)
	q := fmt.Sprintf("A fair binary source has rate-distortion function R(D) = 1 - h2(D) for Hamming distortion. Compute R(D) in bits at D = %d/%d. Round to 3 decimal places.", dn, den)
	ex := fmt.Sprintf("With p = 1/2, H(p) = 1, so R(%d/%d) = 1 - h2(%d/%d) = %s bits.", dn, den, dn, den, ans)
	return mk(concept, "rdbg_binary_half", kp, q, ans, ex, "bits/symbol", map[string]string{"dn": i2s(dn), "den": i2s(den)})
}

func genRDBGGaussian(concept string, kp int) generator.Problem {
	v := limit(2, 2000)
	d := limit(1, v-1)
	val := 0.5 * log2(float64(v)/float64(d))
	ans := f3(val)
	q := fmt.Sprintf("For a Gaussian source of variance %d under squared-error distortion %d, compute the rate R(D) = 0.5 log2(variance/D) in bits per symbol. Round to 3 decimal places.", v, d)
	ex := fmt.Sprintf("The Gaussian rate-distortion curve evaluates to 0.5 log2(%d/%d) = %s bits.", v, d, ans)
	return mk(concept, "rdbg_gaussian_rate", kp, q, ans, ex, "bits/symbol", map[string]string{"v": i2s(v), "d": i2s(d)})
}

func genRDBGDistortion(concept string, kp int) generator.Problem {
	v := limit(2, 1000)
	r := limit(1, 10)
	d := float64(v) / math.Pow(2, float64(2*r))
	ans := f4(d)
	q := fmt.Sprintf("A Gaussian source of variance %d is compressed at rate R = %d bits per symbol. Compute the resulting distortion D = variance times 2 raised to the power minus 2R. Round to 4 decimal places.", v, r)
	ex := fmt.Sprintf("Inverting the Gaussian curve gives D = %d / 2 raised to the power %d = %s.", v, 2*r, ans)
	return mk(concept, "rdbg_gaussian_distortion", kp, q, ans, ex, "squared units", map[string]string{"v": i2s(v), "r": i2s(r)})
}

func baParams() (int, int, int) {
	return limit(1, 7), limit(1, 7), limit(1, 7)
}

func genBAOutput(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	r1 := p0*float64(an)/8 + p1*float64(bn)/8
	ans := f4(r1)
	q := fmt.Sprintf("A Blahut-Arimoto channel step uses input q(X=0) = %d/8 and channel P(Y=1|X=0) = %d/8, P(Y=1|X=1) = %d/8. Compute the output probability r(Y=1) as the sum over x of q(x) W(y=1|x). Round to 4 decimal places.", pn, an, bn)
	ex := fmt.Sprintf("Multiply and add: (%d/8)(%d/8) + (%d/8)(%d/8) = %s.", pn, an, 8-pn, bn, ans)
	return mk(concept, "ba_output_update", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genBAPosterior(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	a, b := float64(an)/8, float64(bn)/8
	r1 := p0*a + p1*b
	q01 := p0 * a / r1
	ans := f4(q01)
	q := fmt.Sprintf("During a Blahut-Arimoto update, q(X=0) = %d/8 and the channel has P(Y=1|X=0) = %d/8 and P(Y=1|X=1) = %d/8. Compute the auxiliary posterior Q(X=0|Y=1) = q(0)W(1|0)/r(1). Round to 4 decimal places.", pn, an, bn)
	ex := fmt.Sprintf("The output probability is r(1) = %.4f, so Q(0|1) = (%d/8)(%d/8)/%.4f = %s.", r1, pn, an, r1, ans)
	return mk(concept, "ba_aux_posterior", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genBAMI(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	a, b := float64(an)/8, float64(bn)/8
	r := p0*a + p1*b
	val := h2(r) - p0*h2(a) - p1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("Blahut-Arimoto maximizes I(q;W) over input distributions q. For q(X=0) = %d/8, P(Y=1|X=0) = %d/8 and P(Y=1|X=1) = %d/8, compute I(q;W) in bits. Round to 3 decimal places.", pn, an, bn)
	ex := fmt.Sprintf("With output probability r(1) = %.4f, the objective is H(Y) - sum q(x)H(Y|X=x) = %s bits.", r, ans)
	return mk(concept, "ba_mutual_info", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genFDGaussian(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 1 / float64(v)
	ans := f3(val)
	q := fmt.Sprintf("A Gaussian random variable has variance %d. Compute its Fisher information for location, J = 1/variance. Round to 3 decimal places.", v)
	ex := fmt.Sprintf("For N(mu, %d) the score variance under shifts of mu is 1/%d = %s.", v, v, ans)
	return mk(concept, "fd_gaussian_fisher", kp, q, ans, ex, "inverse variance", map[string]string{"v": i2s(v)})
}

func genFDLaplace(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := 1 / float64(b*b)
	ans := f3(val)
	q := fmt.Sprintf("A Laplace location family has density proportional to exp(-|x-mu|/%d), with scale b = %d. Compute its Fisher information for location, 1 divided by b squared. Round to 3 decimal places.", b, b)
	ex := fmt.Sprintf("For a Laplace scale of %d the location Fisher information is 1 divided by %d squared = %s.", b, b, ans)
	return mk(concept, "fd_laplace_fisher", kp, q, ans, ex, "inverse variance", map[string]string{"b": i2s(b)})
}

func genFDDerivative(concept string, kp int) generator.Problem {
	v := limit(1, 100)
	t := limit(1, 100)
	val := 1 / (2 * float64(v+t))
	ans := f3(val)
	q := fmt.Sprintf("A Gaussian variable has variance %d and independent Gaussian noise of variance t = %d is added. Use de Bruijn's identity to compute d h(X + sqrt(t) Z)/dt = 1/(2(variance + t)) in nats per unit variance. Round to 3 decimal places.", v, t)
	ex := fmt.Sprintf("The sum has variance %d + %d = %d and Fisher information 1/%d; half of it is %s nats per unit variance.", v, t, v+t, v+t, ans)
	return mk(concept, "fd_debruijn_derivative", kp, q, ans, ex, "nats per variance", map[string]string{"v": i2s(v), "t": i2s(t)})
}

func genMEUniform(concept string, kp int) generator.Problem {
	n := limit(2, 1000)
	val := log2(float64(n))
	ans := f3(val)
	q := fmt.Sprintf("A discrete random variable takes %d equally likely values, which is the maximum-entropy distribution on that support. Compute this maximum entropy in bits. Round to 3 decimal places.", n)
	ex := fmt.Sprintf("The uniform distribution maximizes entropy on a finite support, giving log2(%d) = %s bits.", n, ans)
	return mk(concept, "me_uniform_support", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n)})
}

func genMEGeometric(concept string, kp int) generator.Problem {
	mu := limit(1, 500)
	val := (float64(1+mu))*log2(float64(1+mu)) - float64(mu)*log2(float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("A nonnegative integer random variable has mean %d. Compute the maximum entropy distribution on the nonnegative integers with this mean, which is geometric, in bits. Round to 3 decimal places.", mu)
	ex := fmt.Sprintf("For a geometric maximum-entropy law with mean %d, H = (%d) log2(%d) - %d log2(%d) = %s bits.", mu, 1+mu, 1+mu, mu, mu, ans)
	return mk(concept, "me_geometric_mean", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genMEExponential(concept string, kp int) generator.Problem {
	mu := limit(1, 1000)
	val := log2(math.E * float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("A nonnegative continuous random variable has mean %d. Compute the maximum differential entropy among densities on [0,infinity) with this mean, attained by the exponential distribution, in bits. Round to 3 decimal places.", mu)
	ex := fmt.Sprintf("The exponential maximum entropy is log2(e times %d) = %s bits.", mu, ans)
	return mk(concept, "me_exponential_mean", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genMTClassSize(concept string, kp int) generator.Problem {
	n := limit(8, 20)
	k := limit(1, n-1)
	c := chooseInt(n, k)
	ans := f2(float64(c))
	q := fmt.Sprintf("A binary sequence of length n = %d contains exactly k = %d ones. Compute the size of its type class, which is the binomial coefficient C(n,k). Round to 2 decimal places.", n, k)
	ex := fmt.Sprintf("C(%d,%d) counts the positions of the ones and equals %d.", n, k, c)
	return mk(concept, "mt_type_class_size", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genMTNumberTypes(concept string, kp int) generator.Problem {
	n := limit(2, 15)
	m := limit(2, 4)
	c := chooseInt(n+m-1, m-1)
	ans := f2(float64(c))
	q := fmt.Sprintf("Sequences of length n = %d are drawn from an alphabet of %d symbols. Compute the number of distinct types (empirical count vectors), which is C(n+m-1,m-1). Round to 2 decimal places.", n, m)
	ex := fmt.Sprintf("Stars and bars over a histogram of %d symbols and %d trials gives C(%d,%d) = %d types.", m, n, n+m-1, m-1, c)
	return mk(concept, "mt_number_types", kp, q, ans, ex, "types", map[string]string{"n": i2s(n), "m": i2s(m)})
}

func genMTProbUniform(concept string, kp int) generator.Problem {
	n := limit(4, 10)
	k := limit(0, n)
	c := chooseInt(n, k)
	val := float64(c) / math.Pow(2, float64(n))
	ans := f4(val)
	q := fmt.Sprintf("A fair coin is tossed n = %d times. Compute the probability that the sequence has exactly k = %d heads, which is C(n,k) divided by 2 raised to the power n. Round to 4 decimal places.", n, k)
	ex := fmt.Sprintf("The type class has C(%d,%d) = %d sequences out of 2 raised to the power %d equally likely strings, giving probability %s.", n, k, c, n, ans)
	return mk(concept, "mt_type_prob_uniform", kp, q, ans, ex, "probability", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func sanovParams() (int, int) {
	pn := limit(1, 7)
	qn := limit(1, 7)
	for qn == pn {
		qn = limit(1, 7)
	}
	return pn, qn
}

func genSanovKL(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	d := klBinary(float64(qn)/float64(den), float64(pn)/float64(den))
	ans := f3(d)
	q := fmt.Sprintf("A binary source has true parameter p = %d/%d, and a rare empirical distribution has parameter q = %d/%d. By Sanov's theorem compute the large-deviation rate D(q||p) in bits. Round to 3 decimal places.", pn, den, qn, den)
	ex := fmt.Sprintf("Use the binary KL divergence D(%d/%d || %d/%d) in base 2 logarithms to obtain %s bits.", qn, den, pn, den, ans)
	return mk(concept, "sanov_kl_bits", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genSanovExponent(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	n := limit(5, 100)
	d := klBinary(float64(qn)/float64(den), float64(pn)/float64(den))
	val := float64(n) * d
	ans := f2(val)
	q := fmt.Sprintf("A source has true parameter p = %d/%d and a sample of length n = %d has empirical parameter q = %d/%d. Using Sanov's theorem compute the probability exponent n D(q||p) in bits. Round to 2 decimal places.", pn, den, n, qn, den)
	ex := fmt.Sprintf("D(%d/%d || %d/%d) = %.4f bits, so the exponent nD is %d times %.4f = %s bits.", qn, den, pn, den, d, n, d, ans)
	return mk(concept, "sanov_exponent_n", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "n": i2s(n), "den": i2s(den)})
}

func genSanovNats(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	q, p := float64(qn)/float64(den), float64(pn)/float64(den)
	d := 0.0
	if q > 0 {
		d += q * math.Log(q/p)
	}
	if q < 1 {
		d += (1 - q) * math.Log((1-q)/(1-p))
	}
	ans := f3(d)
	qst := fmt.Sprintf("A binary source has true parameter p = %d/%d and empirical parameter q = %d/%d. Compute the Sanov rate D(q||p) in nats. Round to 3 decimal places.", pn, den, qn, den)
	ex := fmt.Sprintf("Use natural logarithms in D(q||p) = q ln(q/p) + (1-q) ln((1-q)/(1-p)), which equals %s nats.", ans)
	return mk(concept, "sanov_kl_nats", kp, qst, ans, ex, "nats", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genMACSum(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p1+p2)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Two users transmit on a Gaussian multiple-access channel with powers %d and %d and noise variance %d. Compute the sum capacity 0.5 log2(1 + (P1+P2)/N) in bits per use. Round to 3 decimal places.", p1, p2, n)
	ex := fmt.Sprintf("Treating the two signals as combined power gives 0.5 log2(1 + (%d+%d)/%d) = %s bits per use.", p1, p2, n, ans)
	return mk(concept, "mac_sum_rate", kp, q, ans, ex, "bits/use", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genMACCornerR1(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p1)/float64(n+p2))
	ans := f3(val)
	q := fmt.Sprintf("For a Gaussian multiple-access channel with powers %d and %d and noise variance %d, compute the rate R1 = 0.5 log2(1 + P1/(N+P2)) at one corner of the capacity region in bits per use. Round to 3 decimal places.", p1, p2, n)
	ex := fmt.Sprintf("User 1 is decoded with user 2 treated as noise, giving 0.5 log2(1 + %d/(%d+%d)) = %s bits per use.", p1, n, p2, ans)
	return mk(concept, "mac_corner_r1", kp, q, ans, ex, "bits/use", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genMACCornerR2(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p2)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("At the same corner of a Gaussian multiple-access channel with powers %d and %d and noise variance %d, compute the rate R2 = 0.5 log2(1 + P2/N) in bits per use. Round to 3 decimal places.", p1, p2, n)
	ex := fmt.Sprintf("With user 1 decoded first, user 2 sees only noise N, so R2 = 0.5 log2(1 + %d/%d) = %s bits per use.", p2, n, ans)
	return mk(concept, "mac_corner_r2", kp, q, ans, ex, "bits/use", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genSWJoint(concept string, kp int) generator.Problem {
	hx, hy := limit(2, 100), limit(2, 100)
	i := limit(1, 20)
	hxy := hx + hy - i
	ans := f2(float64(hxy))
	q := fmt.Sprintf("Two correlated sources have H(X) = %d bits, H(Y) = %d bits and I(X;Y) = %d bits. Compute the Slepian-Wolf joint entropy H(X,Y) = H(X)+H(Y)-I(X;Y) in bits. Round to 2 decimal places.", hx, hy, i)
	ex := fmt.Sprintf("Subtract mutual information from the marginal sum: %d + %d - %d = %s bits, the minimum total distributed rate.", hx, hy, i, ans)
	return mk(concept, "sw_joint_rate", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "i": i2s(i)})
}

func genSWConditional(concept string, kp int) generator.Problem {
	hx := limit(2, 200)
	i := limit(1, hx-1)
	hxgy := hx - i
	ans := f2(float64(hxgy))
	q := fmt.Sprintf("Two correlated sources have H(X) = %d bits and I(X;Y) = %d bits. Compute the Slepian-Wolf corner rate H(X|Y) = H(X)-I(X;Y) in bits. Round to 2 decimal places.", hx, i)
	ex := fmt.Sprintf("Conditional entropy is %d - %d = %s bits, the rate encoder X needs when decoder knows Y.", hx, i, ans)
	return mk(concept, "sw_conditional_rate", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "i": i2s(i)})
}

func genSWSaving(concept string, kp int) generator.Problem {
	hx, hy := limit(2, 100), limit(2, 100)
	m := hx
	if hy < m {
		m = hy
	}
	i := limit(1, m)
	hxy := hx + hy - i
	val := float64(hx + hy - hxy)
	ans := f2(val)
	q := fmt.Sprintf("Separate compression of two correlated sources would need H(X)+H(Y) = %d+%d bits, while joint distributed coding needs H(X,Y) = %d bits. Compute the rate saving H(X)+H(Y)-H(X,Y) in bits. Round to 2 decimal places.", hx, hy, hxy)
	ex := fmt.Sprintf("The saving is %d + %d - %d = %s bits, equal to the mutual information exploited by Slepian-Wolf coding.", hx, hy, hxy, ans)
	return mk(concept, "sw_distributed_saving", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func bcParams() (int, int, int, int) {
	n1 := limit(1, 4)
	n2 := n1 + limit(1, 5)
	p := limit(2, 20)
	an := limit(1, 3)
	return n1, n2, p, an
}

func genBCStrong(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	val := 0.5 * log2(1+alpha*float64(p)/float64(n1))
	ans := f3(val)
	q := fmt.Sprintf("A degraded Gaussian broadcast channel has strong-user noise %d, weak-user noise %d and total power %d. Superposition coding assigns private power fraction alpha = %d/4 to the strong user. Compute the strong user rate 0.5 log2(1 + alpha P/N1) in bits per use. Round to 3 decimal places.", n1, n2, p, an)
	ex := fmt.Sprintf("Substitute alpha = %d/4, P = %d and N1 = %d: 0.5 log2(1 + %d times %d divided by (4 times %d)) = %s bits per use.", an, p, n1, an, p, n1, ans)
	return mk(concept, "bc_strong_rate", kp, q, ans, ex, "bits/use", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}

func genBCWeak(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	val := 0.5 * log2(1+(1-alpha)*float64(p)/(float64(n2)+alpha*float64(p)))
	ans := f3(val)
	q := fmt.Sprintf("A degraded Gaussian broadcast channel has strong-user noise %d, weak-user noise %d and total power %d. The strong private fraction is alpha = %d/4. Compute the weak user common rate 0.5 log2(1 + (1-alpha)P/(N2 + alpha P)) in bits per use. Round to 3 decimal places.", n1, n2, p, an)
	ex := fmt.Sprintf("Treat the strong private signal as noise: 0.5 log2(1 + (%d/4) times %d divided by (%d + (%d/4) times %d)) = %s bits per use.", 4-an, p, n2, an, p, ans)
	return mk(concept, "bc_weak_rate", kp, q, ans, ex, "bits/use", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}

func genBCSum(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	r1 := 0.5 * log2(1+alpha*float64(p)/float64(n1))
	r2 := 0.5 * log2(1+(1-alpha)*float64(p)/(float64(n2)+alpha*float64(p)))
	ans := f3(r1 + r2)
	q := fmt.Sprintf("A degraded Gaussian broadcast channel has strong-user noise %d, weak-user noise %d, total power %d and private fraction alpha = %d/4. Compute the superposition sum rate R1 + R2 in bits per use. Round to 3 decimal places.", n1, n2, p, an)
	ex := fmt.Sprintf("The strong private rate is %.4f and the weak common rate is %.4f, so their sum is %s bits per use.", r1, r2, ans)
	return mk(concept, "bc_sum_rate", kp, q, ans, ex, "bits/use", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}
