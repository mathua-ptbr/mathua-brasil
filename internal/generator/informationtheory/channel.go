package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func channelConcepts() []infoGen {
	return []infoGen{
		{id: "info.chan.dmc", label: "Discrete memoryless channels and transition matrices", kps: [3]kpFunc{genDMCOutputProb, genDMCJointProb, genDMCMutualInfo}},
		{id: "info.chan.bsc_bec", label: "Binary symmetric and binary erasure channels", kps: [3]kpFunc{genBSCCapacity, genBECCapacity, genBECBSCGap}},
		{id: "info.chan.capacity_def", label: "Information channel capacity optimization", kps: [3]kpFunc{genCapMI, genCapOutputBound, genCapInputBound}},
		{id: "info.chan.symmetric_channels", label: "Weakly symmetric channels and uniform capacity", kps: [3]kpFunc{genSymTernaryCapacity, genSymRowEntropy, genSymBinaryCapacity}},
		{id: "info.chan.joint_typicality", label: "Jointly typical sequences and packing lemma", kps: [3]kpFunc{genJTExponent, genJTSizeBound, genJTPacking}},
		{id: "info.chan.coding_achievability", label: "Shannon's noisy-channel coding achievability", kps: [3]kpFunc{genCARate, genCABlocklength, genCAMessageCount}},
		{id: "info.chan.coding_converse", label: "Channel coding converse via Fano's inequality", kps: [3]kpFunc{genCCRateUpper, genCCLogMUpper, genCCEquivocation}},
		{id: "info.chan.feedback_capacity", label: "Feedback invariance of memoryless channel capacity", kps: [3]kpFunc{genFBBSC, genFBBEC, genFBARQ}},
		{id: "info.chan.source_channel_sep", label: "Source-channel separation theorem", kps: [3]kpFunc{genSCSUses, genSCSBitRate, genSCSBlockUses}},
		{id: "info.chan.error_exponents", label: "Random-coding error exponents and reliability function", kps: [3]kpFunc{genEEBhattacharyya, genEECutoff, genEEUnion}},
	}
}

func genDMCOutputProb(concept string, kp int) generator.Problem {
	pn := limit(1, 7)
	an := limit(1, 7)
	bn := limit(1, 7)
	p0 := float64(pn) / 8
	p1 := 1 - p0
	val := p0*float64(an)/8 + p1*float64(bn)/8
	ans := f4(val)
	q := fmt.Sprintf("A binary-input binary-output memoryless channel has P(Y=1|X=0) = %d/8 and P(Y=1|X=1) = %d/8. The input distribution is P(X=0) = %d/8. Compute the output probability P(Y=1). Round to 4 decimal places.", an, bn, pn)
	ex := fmt.Sprintf("Marginalize over the input: (%d/8)(%d/8) + (1-%d/8)(%d/8) = %s.", pn, an, pn, bn, ans)
	return mk(concept, "dmc_output_prob", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genDMCJointProb(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	bn := limit(1, den-1)
	p1 := float64(den-pn) / float64(den)
	val := p1 * float64(den-bn) / float64(den)
	ans := f4(val)
	q := fmt.Sprintf("A memoryless channel has P(X=1) = (%d-%d)/%d and P(Y=0|X=1) = (%d-%d)/%d. Compute the joint probability P(X=1,Y=0). Round to 4 decimal places.", den, pn, den, den, bn, den)
	ex := fmt.Sprintf("By the chain rule P(X=1,Y=0) = P(X=1) P(Y=0|X=1) = %d/%d times %d/%d = %s.", den-pn, den, den-bn, den, ans)
	return mk(concept, "dmc_joint_prob", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "bn": i2s(bn), "den": i2s(den)})
}

func genDMCMutualInfo(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	bn := limit(1, den-1)
	a, b := float64(an)/float64(den), float64(bn)/float64(den)
	r := (a + b) / 2
	val := h2(r) - 0.5*h2(a) - 0.5*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("A binary memoryless channel has transition probabilities P(Y=1|X=0) = %d/%d and P(Y=1|X=1) = %d/%d. With uniform binary input, compute the mutual information I(X;Y) in bits. Round to 3 decimal places.", an, den, bn, den)
	ex := fmt.Sprintf("The output one-probability is (a+b)/2 = %.4f, so I(X;Y) = h2(output) - 0.5 h2(a) - 0.5 h2(b) = %s bits.", r, ans)
	return mk(concept, "dmc_mutual_info", kp, q, ans, ex, "bits", map[string]string{"an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genBSCCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("A binary symmetric channel flips each bit with crossover probability %d/%d. Compute its capacity in bits per channel use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("The capacity of a BSC(e) is 1 - h2(e); with e = %d/%d this is 1 - %.4f = %s bits per use.", en, den, h2(e), ans)
	return mk(concept, "bsc_capacity", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genBECCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 - e
	ans := f3(val)
	q := fmt.Sprintf("A binary erasure channel erases each bit with probability %d/%d. Compute its capacity in bits per channel use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("The erasure channel capacity is 1 - epsilon; with epsilon = %d/%d this equals %s bits per use.", en, den, ans)
	return mk(concept, "bec_capacity", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genBECBSCGap(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den/4)
	e := float64(en) / float64(den)
	val := h2(e) - e
	ans := f3(val)
	q := fmt.Sprintf("Compare a binary erasure channel and a binary symmetric channel that both have parameter epsilon = %d/%d. Compute the capacity gap, BEC capacity minus BSC capacity, which equals h2(epsilon) - epsilon in bits per use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("The BEC capacity is 1 - epsilon and the BSC capacity is 1 - h2(epsilon), so the gap is h2(%d/%d) - %d/%d = %s bits per use.", en, den, en, den, ans)
	return mk(concept, "bec_bsc_gap", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genCapMI(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	an := limit(1, den-1)
	bn := limit(1, den-1)
	p0 := float64(pn) / float64(den)
	p1 := 1 - p0
	a, b := float64(an)/float64(den), float64(bn)/float64(den)
	r := p0*a + p1*b
	val := h2(r) - p0*h2(a) - p1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("For a binary memoryless channel with P(Y=1|X=0) = %d/%d and P(Y=1|X=1) = %d/%d, evaluate I(X;Y) for the input distribution P(X=0) = %d/%d in bits. Round to 3 decimal places.", an, den, bn, den, pn, den)
	ex := fmt.Sprintf("The output distribution has P(Y=1) = %.4f, so I(X;Y) = H(Y) - sum p(x) H(Y|X=x) = %s bits.", r, ans)
	return mk(concept, "cap_mi_eval", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genCapOutputBound(concept string, kp int) generator.Problem {
	k := limit(2, 2000)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("A discrete memoryless channel has %d possible outputs. Compute the output-entropy upper bound log2(%d) on its capacity in bits per use. Round to 3 decimal places.", k, k)
	ex := fmt.Sprintf("Because I(X;Y) <= H(Y) <= log2|Y|, the capacity cannot exceed log2(%d) = %s bits per use.", k, ans)
	return mk(concept, "cap_output_bound", kp, q, ans, ex, "bits/use", map[string]string{"k": i2s(k)})
}

func genCapInputBound(concept string, kp int) generator.Problem {
	k := limit(2, 2000)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("A discrete memoryless channel has %d possible inputs. Compute the input-entropy upper bound log2(%d) on its capacity in bits per use. Round to 3 decimal places.", k, k)
	ex := fmt.Sprintf("Because I(X;Y) <= H(X) <= log2|X|, the capacity cannot exceed log2(%d) = %s bits per use.", k, ans)
	return mk(concept, "cap_input_bound", kp, q, ans, ex, "bits/use", map[string]string{"k": i2s(k)})
}

func genSymTernaryCapacity(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	d := a + b + c
	h := h2Multi([]int{a, b, c}, d)
	val := log2(3) - h
	ans := f3(val)
	q := fmt.Sprintf("A weakly symmetric ternary channel has rows that are permutations of (%d/%d, %d/%d, %d/%d). Compute its capacity in bits per use. Round to 3 decimal places.", a, d, b, d, c, d)
	ex := fmt.Sprintf("Uniform input is optimal for a weakly symmetric channel, so C = log2(3) - H(row); the row entropy is %.4f bits and capacity is %s bits per use.", h, ans)
	return mk(concept, "sym_ternary_capacity", kp, q, ans, ex, "bits/use", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genSymRowEntropy(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	d := a + b + c
	h := h2Multi([]int{a, b, c}, d)
	ans := f3(h)
	q := fmt.Sprintf("A channel row distribution has probabilities (%d/%d, %d/%d, %d/%d). Compute its row entropy H(Y|X=x) in bits. Round to 3 decimal places.", a, d, b, d, c, d)
	ex := fmt.Sprintf("Sum -p log2 p over the three normalized counts to obtain %s bits; this row entropy is constant across rows in a weakly symmetric channel.", ans)
	return mk(concept, "sym_row_entropy", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genSymBinaryCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	an := limit(1, den/2-1)
	a := float64(an) / float64(den)
	val := 1 - h2(a)
	ans := f3(val)
	q := fmt.Sprintf("A binary symmetric channel with crossover %d/%d is weakly symmetric with a single symbol in each output column class. Compute its capacity in bits per use. Round to 3 decimal places.", an, den)
	ex := fmt.Sprintf("Capacity is log2(2) - h2(%d/%d) = 1 - %.4f = %s bits per use, achieved by uniform input.", an, den, h2(a), ans)
	return mk(concept, "sym_binary_capacity", kp, q, ans, ex, "bits/use", map[string]string{"an": i2s(an), "den": i2s(den)})
}

func genJTExponent(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(1, 20)
	val := float64(n * h)
	ans := f2(val)
	q := fmt.Sprintf("For jointly typical sequences of length n = %d with joint entropy H(X,Y) = %d bits, the typical set size is about 2 raised to the power n H(X,Y). Compute the exponent n H(X,Y) in bits. Round to 2 decimal places.", n, h)
	ex := fmt.Sprintf("Multiply length by joint entropy: %d times %d = %s bits, so there are about 2 raised to the power %d jointly typical pairs.", n, h, ans, int(val))
	return mk(concept, "jt_joint_exponent", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genJTSizeBound(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	h := limit(1, 6)
	eps := limit(1, 3)
	if n*(h+eps) > maxPowerExponent {
		n = maxPowerExponent / (h + eps)
		if n < 2 {
			n = 2
		}
	}
	exp := n * (h + eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("For jointly typical pairs of length n = %d, joint entropy H = %d bits and tolerance epsilon = %d, the number of jointly typical pairs is at most 2 raised to the power n(H+epsilon). Compute this bound on the count. Round to 2 decimal places.", n, h, eps)
	ex := fmt.Sprintf("The exponent is %d times (%d+%d) = %d bits, giving at most 2 raised to the power %d = %s pairs.", n, h, eps, exp, exp, ans)
	return mk(concept, "jt_size_bound_count", kp, q, ans, ex, "pairs", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genJTPacking(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	i := limit(2, 10)
	eps := limit(1, 3)
	if eps >= i {
		eps = i - 1
	}
	if n*(i-eps) > maxPowerExponent {
		n = maxPowerExponent / (i - eps)
		if n < 2 {
			n = 2
		}
	}
	exp := n * (i - eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("The packing lemma guarantees about 2 raised to the power n(I(X;Y)-epsilon) messages with disjoint decoding sets for n = %d, mutual information I = %d bits and epsilon = %d. Compute this message count. Round to 2 decimal places.", n, i, eps)
	ex := fmt.Sprintf("Subtract tolerance and multiply by block length to get exponent %d times (%d-%d) = %d, so the code can carry 2 raised to the power %d = %s messages.", n, i, eps, exp, exp, ans)
	return mk(concept, "jt_packing_messages", kp, q, ans, ex, "messages", map[string]string{"n": i2s(n), "i": i2s(i), "eps": i2s(eps)})
}

func genCARate(concept string, kp int) generator.Problem {
	k := limit(2, 100)
	n := limit(2, 100)
	val := float64(k) / float64(n)
	ans := f3(val)
	q := fmt.Sprintf("A code carries 2 raised to the power %d messages in blocks of length n = %d channel uses. Compute its rate R = k/n in bits per channel use with k = %d. Round to 3 decimal places.", k, n, k)
	ex := fmt.Sprintf("Write M = 2 raised to the power %d as 2 raised to the power nR, so R = %d/%d = %s bits per use.", k, k, n, ans)
	return mk(concept, "ca_rate", kp, q, ans, ex, "bits/use", map[string]string{"k": i2s(k), "n": i2s(n)})
}

func genCABlocklength(concept string, kp int) generator.Problem {
	k := limit(1, 500)
	r := limit(1, 20)
	n := (k + r - 1) / r
	ans := f2(float64(n))
	q := fmt.Sprintf("A transmitter sends one of 2 raised to the power %d messages at rate R = %d bits per channel use. Compute the minimum block length n = ceil(%d/%d) in channel uses. Round to 2 decimal places.", k, r, k, r)
	ex := fmt.Sprintf("Need nR >= %d, so n = ceil(%d/%d) = %d channel uses.", k, k, r, n)
	return mk(concept, "ca_blocklength", kp, q, ans, ex, "channel uses", map[string]string{"k": i2s(k), "r": i2s(r)})
}

func genCAMessageCount(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	r := limit(1, 8)
	if n*r > maxPowerExponent {
		n = maxPowerExponent / r
		if n < 2 {
			n = 2
		}
	}
	val := math.Pow(2, float64(n*r))
	ans := f2(val)
	q := fmt.Sprintf("A code operates at rate R = %d bits per channel use with block length n = %d. Compute the number of messages 2 raised to the power nR the code can carry. Round to 2 decimal places.", r, n)
	ex := fmt.Sprintf("The message exponent is nR = %d times %d = %d, so the code has 2 raised to the power %d = %s codewords.", n, r, n*r, n*r, ans)
	return mk(concept, "ca_message_count", kp, q, ans, ex, "messages", map[string]string{"n": i2s(n), "r": i2s(r)})
}

func genCCRateUpper(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	n := limit(2, 100)
	c := limit(1, 20)
	pen := limit(1, den/2-1)
	pe := float64(pen) / float64(den)
	val := (float64(n*c) + 1) / (float64(n) * (1 - pe))
	ans := f3(val)
	q := fmt.Sprintf("A channel has capacity C = %d bits per use and block length n = %d. If the average error probability is Pe = %d/%d, use the Fano converse R <= (nC+1)/(n(1-Pe)) to compute an upper bound on the achievable rate in bits per use. Round to 3 decimal places.", c, n, pen, den)
	ex := fmt.Sprintf("Substitute: (%d times %d + 1)/(%d times (1-%d/%d)) = %s bits per use.", n, c, n, pen, den, ans)
	return mk(concept, "cc_rate_upper", kp, q, ans, ex, "bits/use", map[string]string{"n": i2s(n), "c": i2s(c), "pen": i2s(pen), "den": i2s(den)})
}

func genCCLogMUpper(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	n := limit(2, 100)
	c := limit(1, 20)
	pen := limit(1, den/2-1)
	pe := float64(pen) / float64(den)
	val := (float64(n*c) + 1) / (1 - pe)
	ans := f3(val)
	q := fmt.Sprintf("A channel has capacity C = %d bits per use and block length n = %d. With error probability Pe = %d/%d, use the Fano converse log2 M <= (nC+1)/(1-Pe) to bound the message exponent in bits. Round to 3 decimal places.", c, n, pen, den)
	ex := fmt.Sprintf("Evaluate (%d times %d + 1)/(1 - %d/%d) = %s bits for the maximum log2 M.", n, c, pen, den, ans)
	return mk(concept, "cc_logm_upper", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "c": i2s(c), "pen": i2s(pen), "den": i2s(den)})
}

func genCCEquivocation(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pen := limit(1, den/2-1)
	m := 1 << limit(2, 10)
	pe := float64(pen) / float64(den)
	val := h2(pe) + pe*log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("For M = %d messages and error probability Pe = %d/%d, use Fano's inequality to compute the upper bound H(W|Y) <= h2(Pe) + Pe log2(M-1) in bits. Round to 3 decimal places.", m, pen, den)
	ex := fmt.Sprintf("Evaluate h2(%d/%d) + (%d/%d) log2(%d) = %s bits.", pen, den, pen, den, m-1, ans)
	return mk(concept, "cc_equivocation", kp, q, ans, ex, "bits", map[string]string{"pen": i2s(pen), "m": i2s(m), "den": i2s(den)})
}

func genFBBSC(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("A binary symmetric channel has crossover probability %d/%d and noiseless feedback is available at the transmitter. Compute its capacity with feedback in bits per use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("Feedback does not change the capacity of a memoryless channel, so the feedback capacity is 1 - h2(%d/%d) = %s bits per use.", en, den, ans)
	return mk(concept, "fb_bsc_capacity", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genFBBEC(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 - e
	ans := f3(val)
	q := fmt.Sprintf("A binary erasure channel erases symbols with probability %d/%d and has noiseless feedback. Compute its capacity with feedback in bits per use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("Feedback leaves the memoryless erasure capacity unchanged at 1 - %d/%d = %s bits per use.", en, den, ans)
	return mk(concept, "fb_bec_capacity", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genFBARQ(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 / (1 - e)
	ans := f3(val)
	q := fmt.Sprintf("A sender uses feedback over a binary erasure channel with erasure probability %d/%d, retransmitting each erased symbol until it arrives. Compute the expected number of channel uses per delivered symbol. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("The number of uses is geometric with success probability 1 - %d/%d, so its mean is 1/(1 - %d/%d) = %s.", en, den, en, den, ans)
	return mk(concept, "fb_arq_expected", kp, q, ans, ex, "channel uses", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genSCSUses(concept string, kp int) generator.Problem {
	h := limit(1, 200)
	c := limit(1, 200)
	val := float64(h) / float64(c)
	ans := f3(val)
	q := fmt.Sprintf("A source has entropy H = %d bits per source symbol and a channel has capacity C = %d bits per channel use. By source-channel separation, compute the minimum channel uses per source symbol H/C. Round to 3 decimal places.", h, c)
	ex := fmt.Sprintf("Separation requires matching rates, so the ratio is %d/%d = %s channel uses per source symbol.", h, c, ans)
	return mk(concept, "scs_uses_per_symbol", kp, q, ans, ex, "channel uses/symbol", map[string]string{"h": i2s(h), "c": i2s(c)})
}

func genSCSBitRate(concept string, kp int) generator.Problem {
	s := limit(2, 500)
	h := limit(1, 100)
	val := float64(s * h)
	ans := f2(val)
	q := fmt.Sprintf("A source produces %d symbols per second at entropy H = %d bits per symbol. Compute the required channel bit rate in bits per second under separate source and channel coding. Round to 2 decimal places.", s, h)
	ex := fmt.Sprintf("Multiply symbol rate by entropy: %d times %d = %s bits per second.", s, h, ans)
	return mk(concept, "scs_bit_rate", kp, q, ans, ex, "bits/s", map[string]string{"s": i2s(s), "h": i2s(h)})
}

func genSCSBlockUses(concept string, kp int) generator.Problem {
	m := limit(2, 500)
	h := limit(1, 20)
	c := limit(1, 20)
	val := (m*h + c - 1) / c
	ans := f2(float64(val))
	q := fmt.Sprintf("A source block of M = %d symbols has entropy H = %d bits per symbol and must travel over a channel of capacity C = %d bits per use. Compute the minimum number of channel uses ceil(MH/C). Round to 2 decimal places.", m, h, c)
	ex := fmt.Sprintf("The block carries %d times %d = %d bits, so it needs ceil(%d/%d) = %d channel uses.", m, h, m*h, m*h, c, val)
	return mk(concept, "scs_block_uses", kp, q, ans, ex, "channel uses", map[string]string{"m": i2s(m), "h": i2s(h), "c": i2s(c)})
}

func genEEBhattacharyya(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	z := 2 * math.Sqrt(e*(1-e))
	ans := f3(z)
	q := fmt.Sprintf("A binary symmetric channel has crossover probability %d/%d. Compute its Bhattacharyya parameter Z = 2 sqrt(e(1-e)). Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("Substitute e = %d/%d: Z = 2 sqrt((%d/%d)(1-%d/%d)) = %s.", en, den, en, den, en, den, ans)
	return mk(concept, "ee_bhattacharyya", kp, q, ans, ex, "dimensionless", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genEECutoff(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	z := 2 * math.Sqrt(e*(1-e))
	val := 1 - log2(1+z)
	ans := f3(val)
	q := fmt.Sprintf("For a binary symmetric channel with crossover probability %d/%d, compute the random-coding cutoff rate R0 = 1 - log2(1 + 2 sqrt(e(1-e))) in bits per use. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("The Bhattacharyya parameter is %.4f, so R0 = 1 - log2(1 + %.4f) = %s bits per use.", z, z, ans)
	return mk(concept, "ee_cutoff_rate", kp, q, ans, ex, "bits/use", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genEEUnion(concept string, kp int) generator.Problem {
	n := limit(10, 50)
	en := limit(1, 2)
	m := limit(2, 4)
	e := float64(en) / 8
	z := 2 * math.Sqrt(e*(1-e))
	val := -log2(float64(m)) - float64(n)*log2(z)
	ans := f3(val)
	q := fmt.Sprintf("A random code has M = %d codewords and block length n = %d over a binary symmetric channel with crossover %d/8. Compute the union-bound error exponent minus log2(M times Z raised to the power n) in bits, where Z = 2 sqrt(e(1-e)). Round to 3 decimal places.", m, n, en)
	ex := fmt.Sprintf("Z is %.4f, so -log2(%d) - %d log2(%.4f) = %s bits; a positive exponent bounds the error probability by 2 raised to the power minus %s.", z, m, n, z, ans, ans)
	return mk(concept, "ee_union_bound_exponent", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "en": i2s(en), "m": i2s(m), "den": "8"})
}
