package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func sourceConcepts() []infoGen {
	return []infoGen{
		{id: "info.src.aep", label: "Asymptotic equipartition property", kps: [3]kpFunc{genAEPSelfInfo, genAEPCount, genAEPEmpirical}},
		{id: "info.src.typical_sets", label: "Typical sets and volume bounds", kps: [3]kpFunc{genTSSelfInfo, genTSSizeBound, genTSSpaceFraction}},
		{id: "info.src.prefix_codes", label: "Uniquely decodable and prefix-free codes", kps: [3]kpFunc{genPCKraftScaled, genPCExtension, genPCForbidden}},
		{id: "info.src.kraft_mcmillan", label: "Kraft and McMillan codeword-length inequalities", kps: [3]kpFunc{genKMKraftScaled, genKMExpectedLength, genKMEntropyLower}},
		{id: "info.src.shannon_source", label: "Shannon's noiseless source coding theorem", kps: [3]kpFunc{genSSUpperBound, genSSBlockBound, genSSIdealLength}},
		{id: "info.src.huffman_optimality", label: "Optimality and redundancy of Huffman coding", kps: [3]kpFunc{genHuffThree, genHuffFour, genHuffRedundancy}},
		{id: "info.src.shannon_fano_elias", label: "Shannon-Fano-Elias and arithmetic coding", kps: [3]kpFunc{genSFELength, genSFEMidpoint, genSFEExpected}},
		{id: "info.src.lempel_ziv", label: "Dictionary parsing and Lempel-Ziv compression", kps: [3]kpFunc{genLZPhrases, genLZCapacity, genLZPointerBits}},
		{id: "info.src.universal_redundancy", label: "Universal source coding and minimax redundancy", kps: [3]kpFunc{genUREnumerative, genURKTBound, genURKTProb}},
		{id: "info.src.shannon_source_markov", label: "Block source coding for Markov sources", kps: [3]kpFunc{genSMRate, genSMBlockEntropy, genSMConditional}},
	}
}

func genAEPSelfInfo(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(1, 20)
	val := float64(n * h)
	ans := f2(val)
	q := fmt.Sprintf("An iid source has entropy %d bits per symbol. A sequence of length %d is typical, so its self-information is approximately nH bits. Compute this self-information in bits. Round to 2 decimal places.", h, n)
	ex := fmt.Sprintf("The AEP gives minus log2 of the probability of a typical sequence, approximately %d times %d = %s bits.", n, h, ans)
	return mk(concept, "aep_self_info", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genAEPCount(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	h := limit(1, 8)
	if n*h > maxPowerExponent {
		n = maxPowerExponent / h
		if n < 2 {
			n = 2
		}
	}
	exp := n * h
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("An iid source has entropy %d bits per symbol. Estimate the number of typical sequences of length n = %d as 2 to the power nH. Round to 2 decimal places.", h, n)
	ex := fmt.Sprintf("With nH = %d times %d = %d bits, the typical set contains about 2 raised to the power %d = %s sequences.", n, h, exp, exp, ans)
	return mk(concept, "aep_typical_count", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genAEPEmpirical(concept string, kp int) generator.Problem {
	n := limit(4, 60)
	k := limit(1, n-2)
	h := h2(float64(k) / float64(n))
	val := float64(n) * h
	ans := f3(val)
	q := fmt.Sprintf("A binary sequence of length n = %d has k = %d ones. Compute its empirical typical-set exponent n h2(k/n) in bits. Round to 3 decimal places.", n, k)
	ex := fmt.Sprintf("The empirical fraction is %d/%d, so h2(k/n) is %.4f bits and multiplying by %d gives %s bits.", k, n, h, n, ans)
	return mk(concept, "aep_empirical_entropy", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genTSSelfInfo(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(2, 20)
	eps := 1
	val := float64(n * (h - eps))
	ans := f2(val)
	q := fmt.Sprintf("For typical sequences of length n = %d from a source with entropy H = %d bits and tolerance epsilon = %d, each sequence has probability at most 2 raised to the power -n(H-epsilon). Compute n(H-epsilon) in bits. Round to 2 decimal places.", n, h, eps)
	ex := fmt.Sprintf("Subtract epsilon from H and multiply by n: %d times (%d-%d) = %s bits.", n, h, eps, ans)
	return mk(concept, "ts_selfinfo_min", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genTSSizeBound(concept string, kp int) generator.Problem {
	n := limit(2, 15)
	h := limit(1, 8)
	eps := limit(1, 3)
	if n*(h+eps) > maxPowerExponent {
		n = maxPowerExponent / (h + eps)
		if n < 2 {
			n = 2
		}
		if n*(h+eps) > maxPowerExponent {
			eps = maxPowerExponent/n - h
		}
	}
	exp := n * (h + eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("For typical sequences of length n = %d with entropy H = %d bits and tolerance epsilon = %d, the typical set has size at most 2 raised to the power n(H+epsilon). Compute this upper bound on the number of typical sequences. Round to 2 decimal places.", n, h, eps)
	ex := fmt.Sprintf("The exponent is %d times (%d+%d) = %d bits, so the size bound is 2 raised to the power %d = %s sequences.", n, h, eps, exp, exp, ans)
	return mk(concept, "ts_size_bound", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genTSSpaceFraction(concept string, kp int) generator.Problem {
	m := limit(2, 3)
	h := limit(1, m-1)
	n := limit(2, 100)
	val := float64(n * (m - h))
	ans := f2(val)
	q := fmt.Sprintf("A source with entropy H = %d bits emits symbols from an alphabet of 2 raised to the power %d symbols. The typical set occupies a fraction about 2 raised to the power -n(log2|X|-H) of all length-n strings. Compute n(log2|X|-H) in bits for n = %d. Round to 2 decimal places.", h, m, n)
	ex := fmt.Sprintf("The alphabet has log2 size %d, so the exponent is %d times (%d-%d) = %s bits.", m, n, m, h, ans)
	return mk(concept, "ts_space_fraction", kp, q, ans, ex, "bits", map[string]string{"m": i2s(m), "h": i2s(h), "n": i2s(n)})
}

func genPCKraftScaled(concept string, kp int) generator.Problem {
	l1, l2, l3 := limit(2, 8), limit(2, 8), limit(2, 8)
	L := 8
	val := (1 << (L - l1)) + (1 << (L - l2)) + (1 << (L - l3))
	ans := f2(float64(val))
	q := fmt.Sprintf("A binary prefix code has three codewords of lengths %d, %d and %d. Compute the integer scaled Kraft sum obtained by multiplying the Kraft sum of the three terms by 2 raised to the power %d. Round to 2 decimal places.", l1, l2, l3, L)
	ex := fmt.Sprintf("Each scaled term is 2 raised to the power %d minus its length, so the sum is %d + %d + %d = %d, which is at most 2 raised to the power %d = 256 by Kraft's inequality.", L, 1<<(L-l1), 1<<(L-l2), 1<<(L-l3), val, L)
	return mk(concept, "pc_kraft_scaled", kp, q, ans, ex, "scaled units", map[string]string{"l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3), "L": i2s(L)})
}

func genPCExtension(concept string, kp int) generator.Problem {
	l := limit(1, 20)
	n := limit(l+1, 30)
	val := 1 << (n - l)
	ans := f2(float64(val))
	q := fmt.Sprintf("A prefix-free binary code contains a codeword of length %d. Compute how many binary strings of length n = %d start with this codeword. Round to 2 decimal places.", l, n)
	ex := fmt.Sprintf("After fixing the first %d bits, the remaining %d - %d = %d bits are free, giving 2 raised to the power %d = %d strings.", l, n, l, n-l, n-l, val)
	return mk(concept, "pc_extension_count", kp, q, ans, ex, "strings", map[string]string{"l": i2s(l), "n": i2s(n)})
}

func genPCForbidden(concept string, kp int) generator.Problem {
	l1 := 1
	l2 := limit(2, 10)
	n := limit(l2+1, 20)
	val := (1 << n) - (1 << (n - l1)) - (1 << (n - l2))
	ans := f2(float64(val))
	q := fmt.Sprintf("Binary strings of length n = %d are filtered by forbidding two prefix-disjoint prefixes of lengths %d and %d. Compute the number of length-%d strings that avoid both prefixes. Round to 2 decimal places.", n, l1, l2, n)
	ex := fmt.Sprintf("The prefixes rule out %d + %d strings, leaving %d - %d - %d = %d available strings.", 1<<(n-l1), 1<<(n-l2), 1<<n, 1<<(n-l1), 1<<(n-l2), val)
	return mk(concept, "pc_forbidden_available", kp, q, ans, ex, "strings", map[string]string{"n": i2s(n), "l1": i2s(l1), "l2": i2s(l2)})
}

func genKMKraftScaled(concept string, kp int) generator.Problem {
	D := limit(2, 3)
	l1, l2, l3 := limit(2, 8), limit(2, 8), limit(2, 8)
	L := 8
	p := func(base, exp int) int {
		out := 1
		for i := 0; i < exp; i++ {
			out *= base
		}
		return out
	}
	val := p(D, L-l1) + p(D, L-l2) + p(D, L-l3)
	ans := f2(float64(val))
	q := fmt.Sprintf("A prefix code over a %d-symbol alphabet has codeword lengths %d, %d and %d. Compute the integer scaled Kraft sum obtained by multiplying the Kraft sum of the three terms by %d raised to the power %d. Round to 2 decimal places.", D, l1, l2, l3, D, L)
	ex := fmt.Sprintf("The three scaled terms are %d, %d and %d, giving %d on the common scale %d raised to the power %d.", p(D, L-l1), p(D, L-l2), p(D, L-l3), val, D, L)
	return mk(concept, "km_scaled_kraft", kp, q, ans, ex, "scaled units", map[string]string{"D": i2s(D), "l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3), "L": i2s(L)})
}

func genKMExpectedLength(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	l1, l2, l3 := limit(1, 10), limit(1, 10), limit(1, 10)
	t := c1 + c2 + c3
	val := float64(c1*l1+c2*l2+c3*l3) / float64(t)
	ans := f3(val)
	q := fmt.Sprintf("A code assigns lengths %d, %d and %d to symbols with frequencies %d, %d and %d. Compute the expected codeword length in bits. Round to 3 decimal places.", l1, l2, l3, c1, c2, c3)
	ex := fmt.Sprintf("Average the lengths by frequency: (%d times %d + %d times %d + %d times %d)/(%d+%d+%d) = %s bits.", c1, l1, c2, l2, c3, l3, c1, c2, c3, ans)
	return mk(concept, "km_expected_length", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3)})
}

func genKMEntropyLower(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	t := c1 + c2 + c3
	h := h2Multi([]int{c1, c2, c3}, t)
	ans := f3(h)
	q := fmt.Sprintf("A source has three symbols with frequencies %d, %d and %d. Compute the source entropy lower bound in bits for prefix coding. Round to 3 decimal places.", c1, c2, c3)
	ex := fmt.Sprintf("Normalize the frequencies by %d and sum minus probability times log2(probability) to get %s bits, the McMillan lower bound on any prefix code.", t, ans)
	return mk(concept, "km_entropy_lower", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3)})
}

func genSSUpperBound(concept string, kp int) generator.Problem {
	h := limit(1, 200)
	val := float64(h) + 1
	ans := f2(val)
	q := fmt.Sprintf("A zero-error binary prefix code has expected length L satisfying H <= L < H + 1 with H = %d bits. Compute the upper endpoint H + 1 in bits. Round to 2 decimal places.", h)
	ex := fmt.Sprintf("Adding one bit of overhead gives %d + 1 = %s bits.", h, ans)
	return mk(concept, "ss_upper_bound", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h)})
}

func genSSBlockBound(concept string, kp int) generator.Problem {
	h := limit(1, 100)
	n := limit(2, 200)
	val := float64(h) + 1/float64(n)
	ans := f3(val)
	q := fmt.Sprintf("A source has entropy %d bits per symbol. Coding blocks of n = %d symbols gives expected length per symbol below H + 1/n. Compute this upper bound in bits per symbol. Round to 3 decimal places.", h, n)
	ex := fmt.Sprintf("Evaluate %d + 1/%d = %s bits per symbol.", h, n, ans)
	return mk(concept, "ss_block_bound", kp, q, ans, ex, "bits/symbol", map[string]string{"h": i2s(h), "n": i2s(n)})
}

func genSSIdealLength(concept string, kp int) generator.Problem {
	d := limit(2, 500)
	l := ceilLog2Int(d)
	ans := f2(float64(l))
	q := fmt.Sprintf("A symbol has probability 1/%d. Compute the Shannon ideal codeword length ceil(log2(%d)) in bits. Round to 2 decimal places.", d, d)
	ex := fmt.Sprintf("The smallest integer l with 2 raised to the power l at least %d is %d, so the ideal length is %s bits.", d, l, ans)
	return mk(concept, "ss_ideal_length", kp, q, ans, ex, "bits", map[string]string{"d": i2s(d)})
}

func genHuffThree(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 30), limit(1, 30), limit(1, 30)
	cost := huffCost([]int{a, b, c})
	ans := f2(float64(cost))
	q := fmt.Sprintf("A source has three symbols with frequencies %d, %d and %d. Construct a Huffman tree and compute its weighted path length. Round to 2 decimal places.", a, b, c)
	ex := fmt.Sprintf("Merging the two smallest frequencies first and then the resulting sum gives total merge cost %s for the weighted path length.", ans)
	return mk(concept, "huff_three_cost", kp, q, ans, ex, "weighted units", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genHuffFour(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 20), limit(1, 20), limit(1, 20), limit(1, 20)
	cost := huffCost([]int{a, b, c, d})
	ans := f2(float64(cost))
	q := fmt.Sprintf("A source has four symbols with frequencies %d, %d, %d and %d. Construct a Huffman tree and compute its weighted path length. Round to 2 decimal places.", a, b, c, d)
	ex := fmt.Sprintf("Repeatedly merge the two smallest weights; the sum of the %d merge weights equals the weighted path length %s.", 3, ans)
	return mk(concept, "huff_four_cost", kp, q, ans, ex, "weighted units", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genHuffRedundancy(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	t := a + b + c
	cost := huffCost([]int{a, b, c})
	h := h2Multi([]int{a, b, c}, t)
	red := float64(cost)/float64(t) - h
	ans := f3(red)
	q := fmt.Sprintf("A source has three symbols with frequencies %d, %d and %d. Compute the redundancy L - H in bits between its Huffman code and the source entropy. Round to 3 decimal places.", a, b, c)
	ex := fmt.Sprintf("Huffman weighted length %d divided by %d minus entropy %.4f gives redundancy %s bits, which is nonnegative.", cost, t, h, ans)
	return mk(concept, "huff_redundancy", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func ceilLog2Ratio(den, num int) int {
	k := 0
	p := 1
	for p*num < den {
		p *= 2
		k++
	}
	return k
}

func genSFELength(concept string, kp int) generator.Problem {
	d := limit(8, 256)
	a := limit(1, d-1)
	l := ceilLog2Ratio(d, a) + 1
	ans := f2(float64(l))
	q := fmt.Sprintf("A symbol has probability %d/%d in a finite source. Compute its Shannon-Fano-Elias codeword length ceil(log2(%d/%d)) + 1 in bits. Round to 2 decimal places.", a, d, d, a)
	ex := fmt.Sprintf("The smallest k with 2 raised to the power k at least %d/%d is %d, so the SFE length is %d + 1 = %s bits.", d, a, ceilLog2Ratio(d, a), ceilLog2Ratio(d, a), ans)
	return mk(concept, "sfe_length", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "d": i2s(d)})
}

func genSFEMidpoint(concept string, kp int) generator.Problem {
	d := pickInt([]int{8, 16, 32, 64, 128})
	a := limit(1, d-1)
	c := limit(0, d-a)
	mid := (float64(c) + float64(a)/2) / float64(d)
	ans := f4(mid)
	q := fmt.Sprintf("In an ordered source with total mass %d, a symbol has probability %d/%d and cumulative prior mass %d/%d. Compute the midpoint of its interval F + p/2 as a decimal. Round to 4 decimal places.", d, a, d, c, d)
	ex := fmt.Sprintf("The midpoint is (%d + %d/2)/%d = (%d)/%d = %s.", c, a, d, 2*c+a, 2*d, ans)
	return mk(concept, "sfe_midpoint", kp, q, ans, ex, "probability", map[string]string{"a": i2s(a), "d": i2s(d), "c": i2s(c)})
}

func genSFEExpected(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	d := c1 + c2 + c3
	l1 := ceilLog2Ratio(d, c1) + 1
	l2 := ceilLog2Ratio(d, c2) + 1
	l3 := ceilLog2Ratio(d, c3) + 1
	val := (float64(c1*l1) + float64(c2*l2) + float64(c3*l3)) / float64(d)
	ans := f3(val)
	q := fmt.Sprintf("A source has three symbols with frequencies %d, %d and %d. Using Shannon-Fano-Elias lengths ceil(log2(D/c))+1 with D = %d, compute the expected codeword length in bits. Round to 3 decimal places.", c1, c2, c3, d)
	ex := fmt.Sprintf("The SFE lengths are %d, %d and %d; weighting by counts over %d gives %s bits.", l1, l2, l3, d, ans)
	return mk(concept, "sfe_expected_length", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "d": i2s(d)})
}

func genLZPhrases(concept string, kp int) generator.Problem {
	n := limit(6, 12)
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + rand.Intn(2))
	}
	s := string(b)
	ph := lz78Phrases(s)
	ans := f2(float64(ph))
	q := fmt.Sprintf("Parse the binary string %s greedily with the LZ78 algorithm, building new dictionary phrases from left to right. Compute the number of phrases produced. Round to 2 decimal places.", s)
	ex := fmt.Sprintf("Reading left to right and starting a new phrase at the first dictionary miss gives %d LZ78 phrases for this string.", ph)
	return mk(concept, "lz78_phrase_count", kp, q, ans, ex, "phrases", map[string]string{"s": s})
}

func genLZCapacity(concept string, kp int) generator.Problem {
	l := limit(2, 18)
	val := (1 << (l + 1)) - 2
	ans := f2(float64(val))
	q := fmt.Sprintf("A binary LZ dictionary stores every nonempty binary string of length at most %d. Compute how many entries this dictionary can hold. Round to 2 decimal places.", l)
	ex := fmt.Sprintf("Summing 2 raised to the power k for k from 1 through %d gives 2 raised to the power %d+1 minus 2 = %s entries.", l, l, ans)
	return mk(concept, "lz_dictionary_capacity", kp, q, ans, ex, "entries", map[string]string{"l": i2s(l)})
}

func genLZPointerBits(concept string, kp int) generator.Problem {
	d := limit(1, 1000)
	bits := ceilLog2Int(d + 1)
	ans := f2(float64(bits))
	q := fmt.Sprintf("An LZ78 dictionary currently contains %d phrases. A new phrase pointer must select among the empty pointer and all existing phrases. Compute the number of pointer bits ceil(log2(%d+1)) needed. Round to 2 decimal places.", d, d)
	ex := fmt.Sprintf("There are %d pointer choices, and the smallest fixed bit width covering them is %d bits.", d+1, bits)
	return mk(concept, "lz_pointer_bits", kp, q, ans, ex, "bits", map[string]string{"d": i2s(d)})
}

func genUREnumerative(concept string, kp int) generator.Problem {
	n := limit(4, 60)
	k := limit(1, n-1)
	val := log2Choose(n, k)
	ans := f3(val)
	q := fmt.Sprintf("A binary block of length n = %d has exactly k = %d ones. Compute the enumerative code length log2 of the binomial coefficient C(n,k) in bits. Round to 3 decimal places.", n, k)
	ex := fmt.Sprintf("There are C(%d,%d) = %d sequences of this type, so the enumerative index needs log2(%d) = %s bits.", n, k, chooseInt(n, k), chooseInt(n, k), ans)
	return mk(concept, "ur_enumerative_length", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genURKTBound(concept string, kp int) generator.Problem {
	n := limit(4, 500)
	val := 0.5*log2(float64(n)) + 1
	ans := f3(val)
	q := fmt.Sprintf("For a binary Krichevsky-Trofimov universal code on blocks of length n = %d, the redundancy is at most (1/2) log2(n) + 1 bits. Compute this bound in bits. Round to 3 decimal places.", n)
	ex := fmt.Sprintf("Evaluate 0.5 log2(%d) + 1 = %s bits.", n, ans)
	return mk(concept, "ur_kt_redundancy_bound", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n)})
}

func genURKTProb(concept string, kp int) generator.Problem {
	n := limit(4, 30)
	k := limit(0, n)
	num := 1.0
	for i := 0; i < k; i++ {
		num *= float64(i) + 0.5
	}
	for j := 0; j < n-k; j++ {
		num *= float64(j) + 0.5
	}
	den := 1.0
	for i := 0; i < n; i++ {
		den *= float64(i + 1)
	}
	prob := num / den
	val := -math.Log2(prob)
	ans := f3(val)
	q := fmt.Sprintf("Under the binary Krichevsky-Trofimov mixture with parameter 1/2, a sequence of length n = %d contains k = %d ones. Compute its ideal code length minus log2 of the KT probability of the sequence in bits. Round to 3 decimal places.", n, k)
	ex := fmt.Sprintf("The KT probability is the product of (i+1/2) factors divided by n!, so the code length is %s bits.", ans)
	return mk(concept, "ur_kt_code_length", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genSMRate(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	n := limit(2, 50)
	a := float64(an) / float64(den)
	val := float64(n) * h2(a)
	ans := f3(val)
	q := fmt.Sprintf("A stationary binary Markov source flips its current bit with probability %d/%d at each step. For a block of n = %d symbols, compute n times the entropy rate h2(%d/%d) in bits. Round to 3 decimal places.", an, den, n, an, den)
	ex := fmt.Sprintf("The stationary distribution is uniform, so the entropy rate is h2(%d/%d) = %.4f bits per symbol; multiplying by %d gives %s bits.", an, den, h2(a), n, ans)
	return mk(concept, "sm_block_rate", kp, q, ans, ex, "bits", map[string]string{"an": i2s(an), "n": i2s(n), "den": i2s(den)})
}

func genSMBlockEntropy(concept string, kp int) generator.Problem {
	h1 := limit(1, 50)
	h := limit(1, 50)
	n := limit(2, 100)
	val := float64(h1 + (n-1)*h)
	ans := f2(val)
	q := fmt.Sprintf("A first-order Markov source has H(X1) = %d bits and each later symbol has conditional entropy h = %d bits. Compute the block entropy H(X1,...,Xn) for n = %d using the chain rule. Round to 2 decimal places.", h1, h, n)
	ex := fmt.Sprintf("The block entropy is %d + (%d-1) times %d = %s bits.", h1, n, h, ans)
	return mk(concept, "sm_block_entropy", kp, q, ans, ex, "bits", map[string]string{"h1": i2s(h1), "h": i2s(h), "n": i2s(n)})
}

func genSMConditional(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	row0, row1 := a+b, c+d
	hxy := log2(float64(t)) - (float64(a)*log2(float64(a))+float64(b)*log2(float64(b))+float64(c)*log2(float64(c))+float64(d)*log2(float64(d)))/float64(t)
	hx := log2(float64(t)) - (float64(row0)*log2(float64(row0))+float64(row1)*log2(float64(row1)))/float64(t)
	ans := f3(hxy - hx)
	q := fmt.Sprintf("A stationary Markov pair distribution has counts %d, %d, %d and %d for transitions out of a total of %d observations. Compute the conditional entropy H(X2|X1) in bits. Round to 3 decimal places.", a, b, c, d, t)
	ex := fmt.Sprintf("Subtract H(X1) = %.4f bits from H(X1,X2) = %.4f bits to get H(X2|X1) = %s bits.", hx, hxy, ans)
	return mk(concept, "sm_transition_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}
