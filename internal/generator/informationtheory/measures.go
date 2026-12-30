package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func measureConcepts() []infoGen {
	return []infoGen{
		{id: "info.meas.joint_conditional", label: "Joint and conditional Shannon entropy", kps: [3]kpFunc{genJCJoint, genJCCond, genJCChain}},
		{id: "info.meas.chain_rules", label: "Chain rules for entropy and information", kps: [3]kpFunc{genCRBlock, genCRExtend, genCRMI}},
		{id: "info.meas.mutual_information", label: "Mutual information and symmetry", kps: [3]kpFunc{genMIEntropies, genMITable, genMIChain}},
		{id: "info.meas.conditional_mi", label: "Conditional mutual information and chain rule", kps: [3]kpFunc{genCMIDiff, genCMISym, genCMIExpand}},
		{id: "info.meas.kl_gibbs", label: "Kullback-Leibler divergence and Gibbs' inequality", kps: [3]kpFunc{genKLBinaryBits, genKLUniform, genKLBinaryNats}},
		{id: "info.meas.jensen_logsum", label: "Jensen and log-sum inequalities in information theory", kps: [3]kpFunc{genJLJensen, genJLLhs, genJLRhs}},
		{id: "info.meas.conditioning_reduces", label: "Conditioning reduces entropy and subadditivity", kps: [3]kpFunc{genCReducesGap, genCSubadditivity, genCReducesMore}},
		{id: "info.meas.data_processing", label: "Markov chains and the data-processing inequality", kps: [3]kpFunc{genDPCascadeI, genDPEffective, genDPKL}},
		{id: "info.meas.fano_inequality", label: "Fano's inequality and error bounds", kps: [3]kpFunc{genFanoUpper, genFanoLower, genFanoBinary}},
		{id: "info.meas.entropy_rate", label: "Entropy rate of stationary stochastic processes", kps: [3]kpFunc{genERIid, genERMarkov, genERBlock}},
	}
}

func genJCJoint(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	eps := []int{a, b, c, d}
	sum := 0.0
	for _, v := range eps {
		sum += float64(v) * log2(float64(v))
	}
	h := log2(float64(t)) - sum/float64(t)
	ans := f3(h)
	q := fmt.Sprintf("A joint distribution on two binary variables has joint counts %d, %d, %d and %d in a sample of %d trials. Compute the joint Shannon entropy H(X,Y) in bits. Round to 3 decimal places.", a, b, c, d, t)
	ex := fmt.Sprintf("Use H(X,Y) = log2(%d) - (1/%d) times the sum of count log2(count) over the four cells, giving the total %s bits.", t, t, ans)
	return mk(concept, "jc_joint_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genJCCond(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	row0, row1 := a+b, c+d
	hxy := log2(float64(t)) - (float64(a)*log2(float64(a))+float64(b)*log2(float64(b))+float64(c)*log2(float64(c))+float64(d)*log2(float64(d)))/float64(t)
	hx := log2(float64(t)) - (float64(row0)*log2(float64(row0))+float64(row1)*log2(float64(row1)))/float64(t)
	ans := f3(hxy - hx)
	q := fmt.Sprintf("A joint distribution has counts %d, %d in the row X=0 and counts %d, %d in the row X=1, out of %d trials. Compute the conditional entropy H(Y|X) in bits. Round to 3 decimal places.", a, b, c, d, t)
	ex := fmt.Sprintf("First H(X,Y) is %.4f bits and H(X) from row totals %d and %d is %.4f bits, so H(Y|X) = H(X,Y) - H(X) = %s bits.", hxy, row0, row1, hx, ans)
	return mk(concept, "jc_cond_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genJCChain(concept string, kp int) generator.Problem {
	hx := limit(2, 8)
	hy := limit(1, 6)
	hxy := hx + hy
	ans := f3(float64(hxy - hx))
	q := fmt.Sprintf("For jointly distributed variables you are given H(X) = %d bits and H(X,Y) = %d bits. Compute H(Y|X) in bits. Round to 3 decimal places.", hx, hxy)
	ex := fmt.Sprintf("The identity H(X,Y) = H(X) + H(Y|X) gives H(Y|X) = %d - %d = %s bits.", hxy, hx, ans)
	return mk(concept, "jc_chain_remainder", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hxy": i2s(hxy)})
}

func genCRBlock(concept string, kp int) generator.Problem {
	h := limit(1, 20)
	n := limit(2, 50)
	ans := f3(float64(n * h))
	q := fmt.Sprintf("A source has entropy %d bits per symbol and produces %d independent symbols. Use the chain rule for iid variables to compute the joint entropy of the block in bits. Round to 3 decimal places.", h, n)
	ex := fmt.Sprintf("Independence makes each conditional term equal to %d bits, so the chain rule sums %d copies and gives %s bits.", h, n, ans)
	return mk(concept, "cr_iid_block", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h), "n": i2s(n)})
}

func genCRExtend(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	hxyz := a + b
	ans := f3(float64(hxyz - a))
	_ = b
	q := fmt.Sprintf("For random variables you are given H(X|Z) = %d bits and H(X,Y|Z) = %d bits. Use the chain rule to compute H(Y|X,Z) in bits. Round to 3 decimal places.", a, hxyz)
	ex := fmt.Sprintf("The conditional chain rule states H(X,Y|Z) = H(X|Z) + H(Y|X,Z), so H(Y|X,Z) = %d - %d = %s bits.", hxyz, a, ans)
	return mk(concept, "cr_extend_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "hxyz": i2s(hxyz)})
}

func genCRMI(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	tot := a + b
	ans := f3(float64(tot - a))
	_ = b
	q := fmt.Sprintf("You are given I(X1;Y) = %d bits. The chain rule also gives I(X1,X2;Y) = %d bits. Compute I(X2;Y|X1) in bits. Round to 3 decimal places.", a, tot)
	ex := fmt.Sprintf("The mutual-information chain rule gives I(X2;Y|X1) = I(X1,X2;Y) - I(X1;Y) = %d - %d = %s bits.", tot, a, ans)
	return mk(concept, "cr_mi_chain", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "tot": i2s(tot)})
}

func genMIEntropies(concept string, kp int) generator.Problem {
	hx := limit(2, 50)
	hy := limit(2, 50)
	lo := hx
	if hy > lo {
		lo = hy
	}
	hxy := limit(lo, hx+hy)
	ans := f3(float64(hx + hy - hxy))
	q := fmt.Sprintf("You are given H(X) = %d bits, H(Y) = %d bits and H(X,Y) = %d bits. Compute the mutual information I(X;Y) in bits. Round to 3 decimal places.", hx, hy, hxy)
	ex := fmt.Sprintf("Use I(X;Y) = H(X) + H(Y) - H(X,Y) = %d + %d - %d = %s bits.", hx, hy, hxy, ans)
	return mk(concept, "mi_from_entropies", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func genMITable(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	px0, px1 := float64(a+c)/float64(t), float64(b+d)/float64(t)
	py0, py1 := float64(a+b)/float64(t), float64(c+d)/float64(t)
	ps := []float64{float64(a) / float64(t), float64(b) / float64(t), float64(c) / float64(t), float64(d) / float64(t)}
	mx := []float64{px0, px0, px1, px1}
	my := []float64{py0, py1, py0, py1}
	mi := 0.0
	for i := range ps {
		if ps[i] > 0 {
			mi += ps[i] * log2(ps[i]/(mx[i]*my[i]))
		}
	}
	ans := f3(mi)
	q := fmt.Sprintf("A joint distribution on two binary variables has counts %d, %d, %d and %d in a table of %d observations. Compute the mutual information I(X;Y) in bits. Round to 3 decimal places.", a, b, c, d, t)
	ex := fmt.Sprintf("Form marginals from the row and column totals, then sum p(x,y) log2(p(x,y)/(p(x)p(y))) to obtain %s bits.", ans)
	return mk(concept, "mi_joint_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genMIChain(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	tot := a + b
	ans := f3(float64(tot - a))
	_ = b
	q := fmt.Sprintf("You are given I(X;Y) = %d bits and I(X;Y,Z) = %d bits. Compute the conditional mutual information I(X;Z|Y) in bits. Round to 3 decimal places.", a, tot)
	ex := fmt.Sprintf("The chain rule I(X;Y,Z) = I(X;Y) + I(X;Z|Y) rearranges to %d - %d = %s bits.", tot, a, ans)
	return mk(concept, "mi_chain_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "tot": i2s(tot)})
}

func genCMIDiff(concept string, kp int) generator.Problem {
	a := limit(3, 100)
	d := limit(1, a-1)
	ans := f3(float64(a - d))
	q := fmt.Sprintf("You are given H(X|Z) = %d bits and H(X|Y,Z) = %d bits. Compute the conditional mutual information I(X;Y|Z) in bits. Round to 3 decimal places.", a, d)
	ex := fmt.Sprintf("By definition I(X;Y|Z) = H(X|Z) - H(X|Y,Z) = %d - %d = %s bits.", a, d, ans)
	return mk(concept, "cmi_cond_difference", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "d": i2s(d)})
}

func genCMISym(concept string, kp int) generator.Problem {
	hxz := limit(2, 50)
	hyz := limit(2, 50)
	lo := hxz
	if hyz > lo {
		lo = hyz
	}
	hxyz := limit(lo, hxz+hyz)
	ans := f3(float64(hxz + hyz - hxyz))
	q := fmt.Sprintf("You are given H(X|Z) = %d bits, H(Y|Z) = %d bits and H(X,Y|Z) = %d bits. Compute I(X;Y|Z) in bits. Round to 3 decimal places.", hxz, hyz, hxyz)
	ex := fmt.Sprintf("The symmetric form I(X;Y|Z) = H(X|Z) + H(Y|Z) - H(X,Y|Z) gives %d + %d - %d = %s bits.", hxz, hyz, hxyz, ans)
	return mk(concept, "cmi_symmetric_form", kp, q, ans, ex, "bits", map[string]string{"hxz": i2s(hxz), "hyz": i2s(hyz), "hxyz": i2s(hxyz)})
}

func genCMIExpand(concept string, kp int) generator.Problem {
	hz := limit(1, 20)
	a := limit(2, 30)
	b := limit(2, 30)
	lo := a
	if b > lo {
		lo = b
	}
	c := limit(lo, a+b)
	hxz := a + hz
	hyz := b + hz
	hxyz := c + hz
	ans := f3(float64(hxz + hyz - hxyz - hz))
	q := fmt.Sprintf("You are given H(X,Z) = %d bits, H(Y,Z) = %d bits, H(X,Y,Z) = %d bits and H(Z) = %d bits. Compute I(X;Y|Z) in bits. Round to 3 decimal places.", hxz, hyz, hxyz, hz)
	ex := fmt.Sprintf("Expand I(X;Y|Z) = H(X,Z) + H(Y,Z) - H(X,Y,Z) - H(Z) = %d + %d - %d - %d = %s bits.", hxz, hyz, hxyz, hz, ans)
	return mk(concept, "cmi_expand", kp, q, ans, ex, "bits", map[string]string{"hxz": i2s(hxz), "hyz": i2s(hyz), "hxyz": i2s(hxyz), "hz": i2s(hz)})
}

func genKLBinaryBits(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	d := klBinary(float64(pn)/float64(den), float64(qn)/float64(den))
	ans := f3(d)
	q := fmt.Sprintf("Two Bernoulli distributions have parameters p = %d/%d and q = %d/%d. Compute the Kullback-Leibler divergence D(p||q) in bits. Round to 3 decimal places.", pn, den, qn, den)
	ex := fmt.Sprintf("Sum p log2(p/q) + (1-p) log2((1-p)/(1-q)) with p = %d/%d and q = %d/%d to get %s bits, which is nonnegative by Gibbs' inequality.", pn, den, qn, den, ans)
	return mk(concept, "kl_binary_bits", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genKLUniform(concept string, kp int) generator.Problem {
	c1, c2, c3, c4 := limit(1, 30), limit(1, 30), limit(1, 30), limit(1, 30)
	t := c1 + c2 + c3 + c4
	h := h2Multi([]int{c1, c2, c3, c4}, t)
	ans := f3(log2(4) - h)
	q := fmt.Sprintf("A distribution on 4 symbols has counts %d, %d, %d and %d out of %d trials. Compute its Kullback-Leibler divergence from the uniform distribution in bits. Round to 3 decimal places.", c1, c2, c3, c4, t)
	ex := fmt.Sprintf("D(p||uniform) = log2(4) - H(p); with H(p) = %.4f bits the divergence is %s bits, confirming Gibbs' inequality.", h, ans)
	return mk(concept, "kl_uniform", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "c4": i2s(c4)})
}

func genKLBinaryNats(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	p, q := float64(pn)/float64(den), float64(qn)/float64(den)
	d := 0.0
	if p > 0 {
		d += p * math.Log(p/q)
	}
	if p < 1 {
		d += (1 - p) * math.Log((1-p)/(1-q))
	}
	ans := f3(d)
	qq := fmt.Sprintf("Two Bernoulli distributions have parameters p = %d/%d and q = %d/%d. Compute the Kullback-Leibler divergence D(p||q) in nats. Round to 3 decimal places.", pn, den, qn, den)
	ex := fmt.Sprintf("Use natural logarithms in D(p||q) = p ln(p/q) + (1-p) ln((1-p)/(1-q)) with p = %d/%d and q = %d/%d to get %s nats.", pn, den, qn, den, ans)
	return mk(concept, "kl_binary_nats", kp, qq, ans, ex, "nats", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genJLJensen(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den/2-1)
	qn := limit(den/2+1, den-1)
	ln := limit(1, 3) // lambda = ln/4
	lam := float64(ln) / 4
	p, q := float64(pn)/float64(den), float64(qn)/float64(den)
	r := lam*p + (1-lam)*q
	gap := h2(r) - lam*h2(p) - (1-lam)*h2(q)
	ans := f3(gap)
	qq := fmt.Sprintf("Two binary distributions have p = %d/%d and q = %d/%d, and they are mixed with weight lambda = %d/4 on p. Compute the concavity gap H(lambda p + (1-lambda)q) - lambda H(p) - (1-lambda)H(q) in bits. Round to 3 decimal places.", pn, den, qn, den, ln)
	ex := fmt.Sprintf("Compute H of the mixture and subtract the weighted average of the two entropies; concavity of entropy makes the gap %s bits, which is nonnegative.", ans)
	return mk(concept, "jl_jensen_gap", kp, qq, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den), "ln": i2s(ln)})
}

func genJLLhs(concept string, kp int) generator.Problem {
	a1, a2 := limit(1, 30), limit(1, 30)
	b1, b2 := limit(1, 30), limit(1, 30)
	val := float64(a1)*log2(float64(a1)/float64(b1)) + float64(a2)*log2(float64(a2)/float64(b2))
	ans := f3(val)
	q := fmt.Sprintf("Given positive weights a1 = %d, a2 = %d, b1 = %d and b2 = %d, compute the log-sum left side a1 log2(a1/b1) + a2 log2(a2/b2) in bits. Round to 3 decimal places.", a1, a2, b1, b2)
	ex := fmt.Sprintf("Evaluate %d log2(%d/%d) + %d log2(%d/%d) = %s bits.", a1, a1, b1, a2, a2, b2, ans)
	return mk(concept, "jl_logsum_lhs", kp, q, ans, ex, "bits", map[string]string{"a1": i2s(a1), "a2": i2s(a2), "b1": i2s(b1), "b2": i2s(b2)})
}

func genJLRhs(concept string, kp int) generator.Problem {
	a := limit(2, 200)
	b := limit(1, 150)
	val := float64(a) * log2(float64(a)/float64(b))
	ans := f3(val)
	q := fmt.Sprintf("In the log-sum inequality the right side is A log2(A/B) with A = %d and B = %d. Compute this quantity in bits. Round to 3 decimal places.", a, b)
	ex := fmt.Sprintf("Substitute the totals to get %d log2(%d/%d) = %s bits.", a, a, b, ans)
	return mk(concept, "jl_logsum_rhs", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b)})
}

func genCReducesGap(concept string, kp int) generator.Problem {
	hx := limit(4, 200)
	hc := limit(1, hx-1)
	ans := f3(float64(hx - hc))
	q := fmt.Sprintf("You are given H(X) = %d bits and H(X|Y) = %d bits. Compute the reduction H(X) - H(X|Y) in bits. Round to 3 decimal places.", hx, hc)
	ex := fmt.Sprintf("Conditioning cannot increase entropy, so the reduction is %d - %d = %s bits, equal to I(X;Y).", hx, hc, ans)
	return mk(concept, "conditioning_gap", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hc": i2s(hc)})
}

func genCSubadditivity(concept string, kp int) generator.Problem {
	hx := limit(3, 50)
	hy := limit(3, 50)
	mi := limit(0, 2)
	hxy := hx + hy - mi
	ans := f3(float64(hx + hy - hxy))
	q := fmt.Sprintf("You are given H(X) = %d bits, H(Y) = %d bits and H(X,Y) = %d bits. Compute the subadditivity slack H(X) + H(Y) - H(X,Y) in bits. Round to 3 decimal places.", hx, hy, hxy)
	ex := fmt.Sprintf("Subtract the joint entropy: %d + %d - %d = %s bits, which is nonnegative by subadditivity.", hx, hy, hxy, ans)
	return mk(concept, "conditioning_subadditivity", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func genCReducesMore(concept string, kp int) generator.Problem {
	a := limit(4, 200)
	b := limit(1, a-1)
	ans := f3(float64(a - b))
	q := fmt.Sprintf("You are given H(X|Y) = %d bits and H(X|Y,Z) = %d bits. Compute how much additional conditioning on Z reduces entropy in bits. Round to 3 decimal places.", a, b)
	ex := fmt.Sprintf("Subtract H(X|Y,Z) from H(X|Y): %d - %d = %s bits, equal to I(X;Z|Y) and nonnegative.", a, b, ans)
	return mk(concept, "conditioning_more", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b)})
}

func genDPCascadeI(concept string, kp int) generator.Problem {
	den := pickDen()
	e1n := limit(1, den/4)
	e2n := limit(1, den/4)
	e1, e2 := float64(e1n)/float64(den), float64(e2n)/float64(den)
	e := e1 + e2 - 2*e1*e2
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("A fair bit passes through two independent binary symmetric channels in series, with crossover probabilities %d/%d and %d/%d. Compute the mutual information I(X;Z) between input and final output in bits. Round to 3 decimal places.", e1n, den, e2n, den)
	ex := fmt.Sprintf("The cascade is a BSC with effective error e = %d/%d + %d/%d - 2(%d/%d)(%d/%d) = %.4f; with uniform input I(X;Z) = 1 - h2(e) = %s bits.", e1n, den, e2n, den, e1n, den, e2n, den, e, ans)
	return mk(concept, "dp_cascade_mi", kp, q, ans, ex, "bits", map[string]string{"e1n": i2s(e1n), "e2n": i2s(e2n), "den": i2s(den)})
}

func genDPEffective(concept string, kp int) generator.Problem {
	den := pickDen()
	e1n := limit(1, den/4)
	e2n := limit(1, den/4)
	e1, e2 := float64(e1n)/float64(den), float64(e2n)/float64(den)
	e := e1 + e2 - 2*e1*e2
	ans := f3(e)
	q := fmt.Sprintf("Two binary symmetric channels with crossover probabilities %d/%d and %d/%d are composed in series. Compute the effective crossover probability of the combined channel. Round to 3 decimal places.", e1n, den, e2n, den)
	ex := fmt.Sprintf("The parity of two independent errors is correct unless exactly one flips, so e = e1 + e2 - 2e1e2 = %s.", ans)
	return mk(concept, "dp_effective_error", kp, q, ans, ex, "probability", map[string]string{"e1n": i2s(e1n), "e2n": i2s(e2n), "den": i2s(den)})
}

func genDPKL(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den/2-1)
	qn := limit(den/2+1, den-1)
	en := limit(1, den/8)
	p, q, e := float64(pn)/float64(den), float64(qn)/float64(den), float64(en)/float64(den)
	pout := e + p*(1-2*e)
	qout := e + q*(1-2*e)
	val := klBinary(pout, qout)
	ans := f3(val)
	qq := fmt.Sprintf("An input bit has prior P(X=1) = %d/%d for one distribution and %d/%d for another. Both are passed through a binary symmetric channel with crossover probability %d/%d. Compute the KL divergence between the two output distributions in bits. Round to 3 decimal places.", pn, den, qn, den, en, den)
	ex := fmt.Sprintf("Each output probability is e + p(1-2e), giving %s and the KL divergence contracts to %s bits, never exceeding the input divergence by the data-processing inequality.", fmtN(pout, 3), ans)
	return mk(concept, "dp_kl_output", kp, qq, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "en": i2s(en), "den": i2s(den)})
}

func genFanoUpper(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128, 256, 512}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	m := 1 << limit(2, 12)
	pe := float64(en) / float64(den)
	val := h2(pe) + pe*log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("An estimator makes an error with probability Pe = %d/%d when guessing one of M = %d equally likely messages. Compute the Fano upper bound h2(Pe) + Pe log2(M-1) in bits. Round to 3 decimal places.", en, den, m)
	ex := fmt.Sprintf("Evaluate h2(%d/%d) + (%d/%d) log2(%d) = %s bits.", en, den, en, den, m-1, ans)
	return mk(concept, "fano_upper_bound", kp, q, ans, ex, "bits", map[string]string{"en": i2s(en), "m": i2s(m), "den": i2s(den)})
}

func genFanoLower(concept string, kp int) generator.Problem {
	m := limit(4, 100)
	maxH := floorLog2Int(m)
	h := limit(2, maxH)
	val := (float64(h) - 1) / log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("For an M-ary message with M = %d and conditional entropy H(X|Y) = %d bits, use the Fano converse Pe >= (H(X|Y)-1)/log2(M-1) to compute a lower bound on the error probability. Round to 3 decimal places.", m, h)
	ex := fmt.Sprintf("Substitute M = %d and H(X|Y) = %d to get (%d-1)/log2(%d) = %s.", m, h, h, m-1, ans)
	return mk(concept, "fano_error_lower", kp, q, ans, ex, "probability", map[string]string{"h": i2s(h), "m": i2s(m)})
}

func genFanoBinary(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256, 512}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	pe := float64(en) / float64(den)
	val := h2(pe)
	ans := f3(val)
	q := fmt.Sprintf("For a binary message with error probability Pe = %d/%d, Fano's inequality reduces to H(X|Y) <= h2(Pe). Compute the binary entropy h2(Pe) in bits. Round to 3 decimal places.", en, den)
	ex := fmt.Sprintf("For M = 2 the log2(M-1) term vanishes, leaving h2(%d/%d) = %s bits.", en, den, ans)
	return mk(concept, "fano_binary_bound", kp, q, ans, ex, "bits", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genERIid(concept string, kp int) generator.Problem {
	k := limit(2, 200)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("An iid source emits symbols uniformly from an alphabet of %d symbols. Compute its entropy rate in bits per symbol. Round to 3 decimal places.", k)
	ex := fmt.Sprintf("For iid uniform symbols the entropy rate is log2(%d) = %s bits per symbol.", k, ans)
	return mk(concept, "rate_iid_uniform", kp, q, ans, ex, "bits/symbol", map[string]string{"k": i2s(k)})
}

func genERMarkov(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	bn := limit(1, den-1)
	a := float64(an) / float64(den)
	b := float64(bn) / float64(den)
	pi0 := b / (a + b)
	pi1 := a / (a + b)
	val := pi0*h2(a) + pi1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("A stationary two-state Markov chain has transition probabilities P(1|0) = %d/%d and P(0|1) = %d/%d. Compute its entropy rate in bits per symbol. Round to 3 decimal places.", an, den, bn, den)
	ex := fmt.Sprintf("Stationarity gives pi0 = b/(a+b) = %.4f and pi1 = %.4f, so the entropy rate weighted sum of the two row entropies equals %s bits per symbol.", pi0, pi1, ans)
	return mk(concept, "rate_markov_binary", kp, q, ans, ex, "bits/symbol", map[string]string{"an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genERBlock(concept string, kp int) generator.Problem {
	h1 := limit(1, 50)
	r := limit(1, 50)
	n := limit(2, 100)
	val := float64(h1 + (n-1)*r)
	ans := f3(val)
	q := fmt.Sprintf("A stationary source has H(X1) = %d bits and every additional symbol contributes r = %d bits in the chain rule. Compute H(X1,...,Xn) for n = %d in bits. Round to 3 decimal places.", h1, r, n)
	ex := fmt.Sprintf("The chain rule sums H(X1) plus n-1 conditional terms: %d + (%d-1) times %d = %s bits.", h1, n, r, ans)
	return mk(concept, "rate_block_entropy", kp, q, ans, ex, "bits", map[string]string{"h1": i2s(h1), "r": i2s(r), "n": i2s(n)})
}
