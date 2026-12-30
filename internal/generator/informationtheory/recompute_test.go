package informationtheory

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/latexnorm"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/latex"
	"github.com/chuma-beep/mathua/internal/quality"
)

var waveIDs = []string{
	"info.meas.joint_conditional",
	"info.meas.chain_rules",
	"info.meas.mutual_information",
	"info.meas.conditional_mi",
	"info.meas.kl_gibbs",
	"info.meas.jensen_logsum",
	"info.meas.conditioning_reduces",
	"info.meas.data_processing",
	"info.meas.fano_inequality",
	"info.meas.entropy_rate",
	"info.src.aep",
	"info.src.typical_sets",
	"info.src.prefix_codes",
	"info.src.kraft_mcmillan",
	"info.src.shannon_source",
	"info.src.huffman_optimality",
	"info.src.shannon_fano_elias",
	"info.src.lempel_ziv",
	"info.src.universal_redundancy",
	"info.src.shannon_source_markov",
	"info.chan.dmc",
	"info.chan.bsc_bec",
	"info.chan.capacity_def",
	"info.chan.symmetric_channels",
	"info.chan.joint_typicality",
	"info.chan.coding_achievability",
	"info.chan.coding_converse",
	"info.chan.feedback_capacity",
	"info.chan.source_channel_sep",
	"info.chan.error_exponents",
	"info.cont.differential_entropy",
	"info.cont.gaussian_max_ent",
	"info.cont.quantization_ent",
	"info.cont.awgn_channel",
	"info.cont.shannon_hartley",
	"info.cont.power_bandwidth",
	"info.cont.parallel_gaussian",
	"info.cont.colored_gaussian",
	"info.cont.mimo_capacity",
	"info.cont.epi",
	"info.adv.rate_distortion",
	"info.adv.rd_binary_gaussian",
	"info.adv.blahut_arimoto",
	"info.adv.fisher_debruijn",
	"info.adv.max_entropy_dist",
	"info.adv.method_of_types",
	"info.adv.sanov_theorem",
	"info.adv.mac_capacity",
	"info.adv.slepian_wolf",
	"info.adv.broadcast_degraded",
}

func rfInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad int fact %s=%q: %v", key, raw, err)
	}
	return v
}

func rfStr(t *testing.T, facts map[string]string, key string) string {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	return raw
}

func refF(x float64, n int) string {
	p := math.Pow10(n)
	r := math.Round(x*p) / p
	if math.Abs(r) < 0.5/p {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', n, 64)
}

func refH2(p float64) float64 {
	if p <= 0 || p >= 1 {
		return 0
	}
	return -p*math.Log2(p) - (1-p)*math.Log2(1-p)
}

func refHMulti(counts []int, total int) float64 {
	h := 0.0
	for _, c := range counts {
		if c > 0 {
			p := float64(c) / float64(total)
			h -= p * math.Log2(p)
		}
	}
	return h
}

func refKLBits(p, q float64) float64 {
	out := 0.0
	if p > 0 {
		out += p * math.Log2(p/q)
	}
	if p < 1 {
		out += (1 - p) * math.Log2((1-p)/(1-q))
	}
	return out
}

func refKLNats(p, q float64) float64 {
	out := 0.0
	if p > 0 {
		out += p * math.Log(p/q)
	}
	if p < 1 {
		out += (1 - p) * math.Log((1-p)/(1-q))
	}
	return out
}

func refChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refCeilLog2(x int) int {
	if x <= 1 {
		return 0
	}
	k, p := 0, 1
	for p < x {
		p *= 2
		k++
	}
	return k
}

func refCeilLog2Ratio(den, num int) int {
	k, p := 0, 1
	for p*num < den {
		p *= 2
		k++
	}
	return k
}

func refHuff(weights []int) int {
	if len(weights) <= 1 {
		return 0
	}
	w := append([]int(nil), weights...)
	total := 0
	for len(w) > 1 {
		for i := 1; i < len(w); i++ {
			for j := i; j > 0 && w[j] < w[j-1]; j-- {
				w[j], w[j-1] = w[j-1], w[j]
			}
		}
		m := w[0] + w[1]
		total += m
		w = append(w[2:], m)
	}
	return total
}

func refLZ(s string) int {
	dict := map[string]bool{}
	runes := []rune(s)
	cur := make([]rune, 0, len(runes))
	n := 0
	for _, r := range runes {
		cur = append(cur, r)
		key := string(cur)
		if !dict[key] {
			dict[key] = true
			n++
			cur = cur[:0]
		}
	}
	if len(cur) > 0 {
		n++
	}
	return n
}

// recomputeIndependent recomputes every one of the 150 families from Facts
// alone without calling any formula helper from the generator package.
func recomputeIndependent(t *testing.T, facts map[string]string) string {
	t.Helper()
	gi := func(k string) int { return rfInt(t, facts, k) }
	kind := facts["kind"]
	countPower := func(exp int) string {
		if exp < 0 || exp > maxPowerExponent {
			t.Fatalf("%s: exponent %d outside exact power-of-two range [0,%d]", kind, exp, maxPowerExponent)
		}
		return refF(float64(refPow(2, exp)), 2)
	}
	switch kind {
	// Subdomain 1: information measures
	case "jc_joint_table":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		T := a + b + c + d
		sum := 0.0
		for _, v := range []int{a, b, c, d} {
			sum += float64(v) * math.Log2(float64(v))
		}
		return refF(math.Log2(float64(T))-sum/float64(T), 3)
	case "jc_cond_table":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		T := a + b + c + d
		hxy := math.Log2(float64(T)) - (float64(a)*math.Log2(float64(a))+float64(b)*math.Log2(float64(b))+float64(c)*math.Log2(float64(c))+float64(d)*math.Log2(float64(d)))/float64(T)
		hx := math.Log2(float64(T)) - (float64(a+b)*math.Log2(float64(a+b))+float64(c+d)*math.Log2(float64(c+d)))/float64(T)
		return refF(hxy-hx, 3)
	case "jc_chain_remainder":
		return refF(float64(gi("hxy")-gi("hx")), 3)
	case "cr_iid_block":
		return refF(float64(gi("n")*gi("h")), 3)
	case "cr_extend_conditional":
		return refF(float64(gi("hxyz")-gi("a")), 3)
	case "cr_mi_chain":
		return refF(float64(gi("tot")-gi("a")), 3)
	case "mi_from_entropies":
		return refF(float64(gi("hx")+gi("hy")-gi("hxy")), 3)
	case "mi_joint_table":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		T := a + b + c + d
		ps := []float64{float64(a) / float64(T), float64(b) / float64(T), float64(c) / float64(T), float64(d) / float64(T)}
		px0, px1 := float64(a+c)/float64(T), float64(b+d)/float64(T)
		py0, py1 := float64(a+b)/float64(T), float64(c+d)/float64(T)
		mx := []float64{px0, px0, px1, px1}
		my := []float64{py0, py1, py0, py1}
		mi := 0.0
		for i := range ps {
			if ps[i] > 0 {
				mi += ps[i] * math.Log2(ps[i]/(mx[i]*my[i]))
			}
		}
		return refF(mi, 3)
	case "mi_chain_conditional":
		return refF(float64(gi("tot")-gi("a")), 3)
	case "cmi_cond_difference":
		return refF(float64(gi("a")-gi("d")), 3)
	case "cmi_symmetric_form":
		return refF(float64(gi("hxz")+gi("hyz")-gi("hxyz")), 3)
	case "cmi_expand":
		return refF(float64(gi("hxz")+gi("hyz")-gi("hxyz")-gi("hz")), 3)
	case "kl_binary_bits":
		return refF(refKLBits(float64(gi("pn"))/float64(gi("den")), float64(gi("qn"))/float64(gi("den"))), 3)
	case "kl_uniform":
		h := refHMulti([]int{gi("c1"), gi("c2"), gi("c3"), gi("c4")}, gi("c1")+gi("c2")+gi("c3")+gi("c4"))
		return refF(2-h, 3)
	case "kl_binary_nats":
		return refF(refKLNats(float64(gi("pn"))/float64(gi("den")), float64(gi("qn"))/float64(gi("den"))), 3)
	case "jl_jensen_gap":
		lam := float64(gi("ln")) / 4
		p, q := float64(gi("pn"))/float64(gi("den")), float64(gi("qn"))/float64(gi("den"))
		r := lam*p + (1-lam)*q
		return refF(refH2(r)-lam*refH2(p)-(1-lam)*refH2(q), 3)
	case "jl_logsum_lhs":
		a1, a2, b1, b2 := gi("a1"), gi("a2"), gi("b1"), gi("b2")
		return refF(float64(a1)*math.Log2(float64(a1)/float64(b1))+float64(a2)*math.Log2(float64(a2)/float64(b2)), 3)
	case "jl_logsum_rhs":
		a, b := gi("a"), gi("b")
		return refF(float64(a)*math.Log2(float64(a)/float64(b)), 3)
	case "conditioning_gap":
		return refF(float64(gi("hx")-gi("hc")), 3)
	case "conditioning_subadditivity":
		return refF(float64(gi("hx")+gi("hy")-gi("hxy")), 3)
	case "conditioning_more":
		return refF(float64(gi("a")-gi("b")), 3)
	case "dp_cascade_mi":
		e1, e2 := float64(gi("e1n"))/float64(gi("den")), float64(gi("e2n"))/float64(gi("den"))
		e := e1 + e2 - 2*e1*e2
		return refF(1-refH2(e), 3)
	case "dp_effective_error":
		e1, e2 := float64(gi("e1n"))/float64(gi("den")), float64(gi("e2n"))/float64(gi("den"))
		return refF(e1+e2-2*e1*e2, 3)
	case "dp_kl_output":
		p, q, e := float64(gi("pn"))/float64(gi("den")), float64(gi("qn"))/float64(gi("den")), float64(gi("en"))/float64(gi("den"))
		return refF(refKLBits(e+p*(1-2*e), e+q*(1-2*e)), 3)
	case "fano_upper_bound":
		pe := float64(gi("en")) / float64(gi("den"))
		return refF(refH2(pe)+pe*math.Log2(float64(gi("m")-1)), 3)
	case "fano_error_lower":
		return refF((float64(gi("h"))-1)/math.Log2(float64(gi("m")-1)), 3)
	case "fano_binary_bound":
		return refF(refH2(float64(gi("en"))/float64(gi("den"))), 3)
	case "rate_iid_uniform":
		return refF(math.Log2(float64(gi("k"))), 3)
	case "rate_markov_binary":
		a, b := float64(gi("an"))/float64(gi("den")), float64(gi("bn"))/float64(gi("den"))
		pi0, pi1 := b/(a+b), a/(a+b)
		return refF(pi0*refH2(a)+pi1*refH2(b), 3)
	case "rate_block_entropy":
		return refF(float64(gi("h1")+(gi("n")-1)*gi("r")), 3)

	// Subdomain 2: source coding
	case "aep_self_info":
		return refF(float64(gi("n")*gi("h")), 2)
	case "aep_typical_count":
		return countPower(gi("n") * gi("h"))
	case "aep_empirical_entropy":
		n, k := gi("n"), gi("k")
		return refF(float64(n)*refH2(float64(k)/float64(n)), 3)
	case "ts_selfinfo_min":
		return refF(float64(gi("n")*(gi("h")-gi("eps"))), 2)
	case "ts_size_bound":
		return countPower(gi("n") * (gi("h") + gi("eps")))
	case "ts_space_fraction":
		return refF(float64(gi("n")*(gi("m")-gi("h"))), 2)
	case "pc_kraft_scaled":
		L := gi("L")
		return refF(float64(refPow(2, L-gi("l1"))+refPow(2, L-gi("l2"))+refPow(2, L-gi("l3"))), 2)
	case "pc_extension_count":
		return refF(float64(refPow(2, gi("n")-gi("l"))), 2)
	case "pc_forbidden_available":
		n, l1, l2 := gi("n"), gi("l1"), gi("l2")
		return refF(float64(refPow(2, n)-refPow(2, n-l1)-refPow(2, n-l2)), 2)
	case "km_scaled_kraft":
		D, L := gi("D"), gi("L")
		return refF(float64(refPow(D, L-gi("l1"))+refPow(D, L-gi("l2"))+refPow(D, L-gi("l3"))), 2)
	case "km_expected_length":
		c1, c2, c3 := gi("c1"), gi("c2"), gi("c3")
		T := c1 + c2 + c3
		return refF(float64(c1*gi("l1")+c2*gi("l2")+c3*gi("l3"))/float64(T), 3)
	case "km_entropy_lower":
		c1, c2, c3 := gi("c1"), gi("c2"), gi("c3")
		return refF(refHMulti([]int{c1, c2, c3}, c1+c2+c3), 3)
	case "ss_upper_bound":
		return refF(float64(gi("h")+1), 2)
	case "ss_block_bound":
		return refF(float64(gi("h"))+1/float64(gi("n")), 3)
	case "ss_ideal_length":
		return refF(float64(refCeilLog2(gi("d"))), 2)
	case "huff_three_cost":
		return refF(float64(refHuff([]int{gi("a"), gi("b"), gi("c")})), 2)
	case "huff_four_cost":
		return refF(float64(refHuff([]int{gi("a"), gi("b"), gi("c"), gi("d")})), 2)
	case "huff_redundancy":
		a, b, c := gi("a"), gi("b"), gi("c")
		T := a + b + c
		cost := refHuff([]int{a, b, c})
		return refF(float64(cost)/float64(T)-refHMulti([]int{a, b, c}, T), 3)
	case "sfe_length":
		return refF(float64(refCeilLog2Ratio(gi("d"), gi("a"))+1), 2)
	case "sfe_midpoint":
		d, a, c := gi("d"), gi("a"), gi("c")
		return refF((float64(c)+float64(a)/2)/float64(d), 4)
	case "sfe_expected_length":
		c1, c2, c3, d := gi("c1"), gi("c2"), gi("c3"), gi("d")
		l1 := refCeilLog2Ratio(d, c1) + 1
		l2 := refCeilLog2Ratio(d, c2) + 1
		l3 := refCeilLog2Ratio(d, c3) + 1
		return refF((float64(c1*l1)+float64(c2*l2)+float64(c3*l3))/float64(d), 3)
	case "lz78_phrase_count":
		return refF(float64(refLZ(rfStr(t, facts, "s"))), 2)
	case "lz_dictionary_capacity":
		l := gi("l")
		return refF(float64(refPow(2, l+1)-2), 2)
	case "lz_pointer_bits":
		return refF(float64(refCeilLog2(gi("d")+1)), 2)
	case "ur_enumerative_length":
		return refF(math.Log2(float64(refChoose(gi("n"), gi("k")))), 3)
	case "ur_kt_redundancy_bound":
		return refF(0.5*math.Log2(float64(gi("n")))+1, 3)
	case "ur_kt_code_length":
		n, k := gi("n"), gi("k")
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
		return refF(-math.Log2(num/den), 3)
	case "sm_block_rate":
		return refF(float64(gi("n"))*refH2(float64(gi("an"))/float64(gi("den"))), 3)
	case "sm_block_entropy":
		return refF(float64(gi("h1")+(gi("n")-1)*gi("h")), 2)
	case "sm_transition_conditional":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		T := a + b + c + d
		hxy := math.Log2(float64(T)) - (float64(a)*math.Log2(float64(a))+float64(b)*math.Log2(float64(b))+float64(c)*math.Log2(float64(c))+float64(d)*math.Log2(float64(d)))/float64(T)
		hx := math.Log2(float64(T)) - (float64(a+b)*math.Log2(float64(a+b))+float64(c+d)*math.Log2(float64(c+d)))/float64(T)
		return refF(hxy-hx, 3)

	// Subdomain 3: channel capacity
	case "dmc_output_prob":
		pn, an, bn, den := gi("pn"), gi("an"), gi("bn"), gi("den")
		p0 := float64(pn) / float64(den)
		return refF(p0*float64(an)/float64(den)+(1-p0)*float64(bn)/float64(den), 4)
	case "dmc_joint_prob":
		den := gi("den")
		return refF((float64(den-gi("pn"))/float64(den))*(float64(den-gi("bn"))/float64(den)), 4)
	case "dmc_mutual_info":
		den := gi("den")
		a, b := float64(gi("an"))/float64(den), float64(gi("bn"))/float64(den)
		return refF(refH2((a+b)/2)-0.5*refH2(a)-0.5*refH2(b), 3)
	case "bsc_capacity":
		return refF(1-refH2(float64(gi("en"))/float64(gi("den"))), 3)
	case "bec_capacity":
		return refF(1-float64(gi("en"))/float64(gi("den")), 3)
	case "bec_bsc_gap":
		e := float64(gi("en")) / float64(gi("den"))
		return refF(refH2(e)-e, 3)
	case "cap_mi_eval":
		den := gi("den")
		pn, an, bn := gi("pn"), gi("an"), gi("bn")
		p0 := float64(pn) / float64(den)
		a, b := float64(an)/float64(den), float64(bn)/float64(den)
		r := p0*a + (1-p0)*b
		return refF(refH2(r)-p0*refH2(a)-(1-p0)*refH2(b), 3)
	case "cap_output_bound", "cap_input_bound":
		return refF(math.Log2(float64(gi("k"))), 3)
	case "sym_ternary_capacity":
		a, b, c := gi("a"), gi("b"), gi("c")
		return refF(math.Log2(3)-refHMulti([]int{a, b, c}, a+b+c), 3)
	case "sym_row_entropy":
		a, b, c := gi("a"), gi("b"), gi("c")
		return refF(refHMulti([]int{a, b, c}, a+b+c), 3)
	case "sym_binary_capacity":
		return refF(1-refH2(float64(gi("an"))/float64(gi("den"))), 3)
	case "jt_joint_exponent":
		return refF(float64(gi("n")*gi("h")), 2)
	case "jt_size_bound_count":
		return countPower(gi("n") * (gi("h") + gi("eps")))
	case "jt_packing_messages":
		return countPower(gi("n") * (gi("i") - gi("eps")))
	case "ca_rate":
		return refF(float64(gi("k"))/float64(gi("n")), 3)
	case "ca_blocklength":
		k, r := gi("k"), gi("r")
		return refF(float64((k+r-1)/r), 2)
	case "ca_message_count":
		return countPower(gi("n") * gi("r"))
	case "cc_rate_upper":
		n, c, pen, den := gi("n"), gi("c"), gi("pen"), gi("den")
		pe := float64(pen) / float64(den)
		return refF((float64(n*c)+1)/(float64(n)*(1-pe)), 3)
	case "cc_logm_upper":
		n, c, pen, den := gi("n"), gi("c"), gi("pen"), gi("den")
		pe := float64(pen) / float64(den)
		return refF((float64(n*c)+1)/(1-pe), 3)
	case "cc_equivocation":
		pe := float64(gi("pen")) / float64(gi("den"))
		return refF(refH2(pe)+pe*math.Log2(float64(gi("m")-1)), 3)
	case "fb_bsc_capacity":
		return refF(1-refH2(float64(gi("en"))/float64(gi("den"))), 3)
	case "fb_bec_capacity":
		return refF(1-float64(gi("en"))/float64(gi("den")), 3)
	case "fb_arq_expected":
		e := float64(gi("en")) / float64(gi("den"))
		return refF(1/(1-e), 3)
	case "scs_uses_per_symbol":
		return refF(float64(gi("h"))/float64(gi("c")), 3)
	case "scs_bit_rate":
		return refF(float64(gi("s")*gi("h")), 2)
	case "scs_block_uses":
		m, h, c := gi("m"), gi("h"), gi("c")
		return refF(float64((m*h+c-1)/c), 2)
	case "ee_bhattacharyya":
		e := float64(gi("en")) / float64(gi("den"))
		return refF(2*math.Sqrt(e*(1-e)), 3)
	case "ee_cutoff_rate":
		e := float64(gi("en")) / float64(gi("den"))
		z := 2 * math.Sqrt(e*(1-e))
		return refF(1-math.Log2(1+z), 3)
	case "ee_union_bound_exponent":
		e := float64(gi("en")) / float64(gi("den"))
		z := 2 * math.Sqrt(e*(1-e))
		return refF(-math.Log2(float64(gi("m")))-float64(gi("n"))*math.Log2(z), 3)

	// Subdomain 4: continuous information theory
	case "de_uniform":
		return refF(math.Log2(float64(gi("l"))), 3)
	case "de_gaussian", "gme_gaussian_variance":
		return refF(0.5*math.Log2(2*math.Pi*math.E*float64(gi("v"))), 3)
	case "de_exponential", "me_exponential_mean":
		return refF(math.Log2(math.E*float64(gi("mu"))), 3)
	case "gme_uniform_support":
		return refF(math.Log2(float64(gi("a"))), 3)
	case "gme_kl_gap":
		hg := 0.5 * math.Log2(2*math.Pi*math.E*float64(gi("v")))
		return refF(hg-float64(gi("hf")), 3)
	case "qe_entropy_approx":
		return refF(float64(gi("h")+gi("k")), 3)
	case "qe_mse_uniform":
		d := gi("d")
		return refF(float64(d*d)/12, 3)
	case "qe_resolution_bits":
		return refF(math.Log2(float64(gi("n"))), 3)
	case "awgn_capacity_ratio":
		return refF(0.5*math.Log2(1+float64(gi("s"))/float64(gi("n"))), 3)
	case "awgn_capacity_db":
		snr := math.Pow(10, float64(gi("db10"))/100)
		return refF(0.5*math.Log2(1+snr), 3)
	case "awgn_required_snr":
		exp := 2 * float64(gi("rnum")) / float64(gi("rden"))
		return refF(math.Pow(2, exp)-1, 2)
	case "sh_capacity_kbps":
		return refF(float64(gi("b_khz"))*math.Log2(1+float64(gi("s"))/float64(gi("n"))), 3)
	case "sh_spectral_efficiency":
		return refF(math.Log2(1+float64(gi("s"))/float64(gi("n"))), 3)
	case "sh_required_bandwidth":
		return refF(float64(gi("r_kbps"))/math.Log2(1+float64(gi("s"))/float64(gi("n"))), 3)
	case "pw_expansion_ebno":
		b := float64(gi("b"))
		return refF(b*(math.Pow(2, 1/b)-1), 3)
	case "pw_limit_gap":
		b := float64(gi("b"))
		return refF(b*(math.Pow(2, 1/b)-1)-math.Ln2, 4)
	case "pw_ebno_db":
		r := float64(gi("rnum")) / 2
		return refF(10*math.Log10((math.Pow(2, r)-1)/r), 3)
	case "pg_waterlevel":
		n1, n2, p := gi("n1"), gi("n2"), gi("p")
		return refF(float64(p+n1+n2)/2, 3)
	case "pg_power_channel1":
		n1, n2, p := gi("n1"), gi("n2"), gi("p")
		return refF(float64(p+n2-n1)/2, 3)
	case "pg_capacity":
		n1, n2, p := gi("n1"), gi("n2"), gi("p")
		p1 := float64(p+n2-n1) / 2
		p2 := float64(p+n1-n2) / 2
		return refF(0.5*math.Log2(1+p1/float64(n1))+0.5*math.Log2(1+p2/float64(n2)), 3)
	case "cg_waterlevel_three":
		n1, n2, n3, p := gi("n1"), gi("n2"), gi("n3"), gi("p")
		return refF(float64(p+n1+n2+n3)/3, 3)
	case "cg_power_third":
		n1, n2, n3, p := gi("n1"), gi("n2"), gi("n3"), gi("p")
		level := float64(p+n1+n2+n3) / 3
		return refF(level-float64(n3), 3)
	case "cg_capacity_three":
		n1, n2, n3, p := gi("n1"), gi("n2"), gi("n3"), gi("p")
		level := float64(p+n1+n2+n3) / 3
		sum := 0.0
		for _, ni := range []int{n1, n2, n3} {
			sum += 0.5 * math.Log2(1+(level-float64(ni))/float64(ni))
		}
		return refF(sum, 3)
	case "mimo_equal_modes":
		r, p, n := gi("r"), gi("p"), gi("n")
		return refF(float64(r)*0.5*math.Log2(1+float64(p/r)/float64(n)), 3)
	case "mimo_rank1_beamforming":
		return refF(0.5*math.Log2(1+float64(gi("g")*gi("p"))/float64(gi("n"))), 3)
	case "mimo_rank_bound":
		nt, nr := gi("nt"), gi("nr")
		if nr < nt {
			nt = nr
		}
		return refF(float64(nt), 2)
	case "epi_gaussian_sum_power":
		return refF(float64(gi("v1")+gi("v2")), 2)
	case "epi_gaussian_sum_entropy":
		return refF(0.5*math.Log2(2*math.Pi*math.E*float64(gi("v1")+gi("v2"))), 3)
	case "epi_power_from_entropy":
		return refF(math.Pow(2, float64(gi("hnum"))/2)/(2*math.Pi*math.E), 3)

	// Subdomain 5: advanced topics
	case "rd_binary_hamming":
		den := gi("den")
		return refF(refH2(float64(gi("pn"))/float64(den))-refH2(float64(gi("dn"))/float64(den)), 3)
	case "rd_gaussian", "rdbg_gaussian_rate":
		return refF(0.5*math.Log2(float64(gi("v"))/float64(gi("d"))), 3)
	case "rd_gaussian_distortion", "rdbg_gaussian_distortion":
		return refF(float64(gi("v"))/math.Pow(2, float64(2*gi("r"))), 4)
	case "rdbg_binary_half":
		return refF(1-refH2(float64(gi("dn"))/float64(gi("den"))), 3)
	case "ba_output_update":
		den := gi("den")
		pn, an, bn := gi("pn"), gi("an"), gi("bn")
		p0 := float64(pn) / float64(den)
		return refF(p0*float64(an)/float64(den)+(1-p0)*float64(bn)/float64(den), 4)
	case "ba_aux_posterior":
		den := gi("den")
		pn, an, bn := gi("pn"), gi("an"), gi("bn")
		p0 := float64(pn) / float64(den)
		a, b := float64(an)/float64(den), float64(bn)/float64(den)
		r1 := p0*a + (1-p0)*b
		return refF(p0*a/r1, 4)
	case "ba_mutual_info":
		den := gi("den")
		pn, an, bn := gi("pn"), gi("an"), gi("bn")
		p0 := float64(pn) / float64(den)
		a, b := float64(an)/float64(den), float64(bn)/float64(den)
		r := p0*a + (1-p0)*b
		return refF(refH2(r)-p0*refH2(a)-(1-p0)*refH2(b), 3)
	case "fd_gaussian_fisher":
		return refF(1/float64(gi("v")), 3)
	case "fd_laplace_fisher":
		b := gi("b")
		return refF(1/float64(b*b), 3)
	case "fd_debruijn_derivative":
		return refF(1/(2*float64(gi("v")+gi("t"))), 3)
	case "me_uniform_support":
		return refF(math.Log2(float64(gi("n"))), 3)
	case "me_geometric_mean":
		mu := gi("mu")
		return refF(float64(1+mu)*math.Log2(float64(1+mu))-float64(mu)*math.Log2(float64(mu)), 3)
	case "mt_type_class_size":
		return refF(float64(refChoose(gi("n"), gi("k"))), 2)
	case "mt_number_types":
		n, m := gi("n"), gi("m")
		return refF(float64(refChoose(n+m-1, m-1)), 2)
	case "mt_type_prob_uniform":
		n, k := gi("n"), gi("k")
		return refF(float64(refChoose(n, k))/math.Pow(2, float64(n)), 4)
	case "sanov_kl_bits":
		den := gi("den")
		return refF(refKLBits(float64(gi("qn"))/float64(den), float64(gi("pn"))/float64(den)), 3)
	case "sanov_exponent_n":
		den := gi("den")
		d := refKLBits(float64(gi("qn"))/float64(den), float64(gi("pn"))/float64(den))
		return refF(float64(gi("n"))*d, 2)
	case "sanov_kl_nats":
		den := gi("den")
		return refF(refKLNats(float64(gi("qn"))/float64(den), float64(gi("pn"))/float64(den)), 3)
	case "mac_sum_rate":
		return refF(0.5*math.Log2(1+float64(gi("p1")+gi("p2"))/float64(gi("n"))), 3)
	case "mac_corner_r1":
		return refF(0.5*math.Log2(1+float64(gi("p1"))/float64(gi("n")+gi("p2"))), 3)
	case "mac_corner_r2":
		return refF(0.5*math.Log2(1+float64(gi("p2"))/float64(gi("n"))), 3)
	case "sw_joint_rate":
		return refF(float64(gi("hx")+gi("hy")-gi("i")), 2)
	case "sw_conditional_rate":
		return refF(float64(gi("hx")-gi("i")), 2)
	case "sw_distributed_saving":
		return refF(float64(gi("hx")+gi("hy")-gi("hxy")), 2)
	case "bc_strong_rate":
		alpha := float64(gi("an")) / float64(gi("den"))
		return refF(0.5*math.Log2(1+alpha*float64(gi("p"))/float64(gi("n1"))), 3)
	case "bc_weak_rate":
		alpha := float64(gi("an")) / float64(gi("den"))
		return refF(0.5*math.Log2(1+(1-alpha)*float64(gi("p"))/(float64(gi("n2"))+alpha*float64(gi("p")))), 3)
	case "bc_sum_rate":
		alpha := float64(gi("an")) / float64(gi("den"))
		r1 := 0.5 * math.Log2(1+alpha*float64(gi("p"))/float64(gi("n1")))
		r2 := 0.5 * math.Log2(1+(1-alpha)*float64(gi("p"))/(float64(gi("n2"))+alpha*float64(gi("p"))))
		return refF(r1+r2, 3)
	}
	t.Fatalf("unknown kind %q", kind)
	return ""
}

var metaKeys = map[string]bool{
	"concept": true, "kp": true, "kind": true, "answer": true, "unit": true,
}

func TestWaveAnswersRecomputeFromFacts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261229)

	reg := generator.NewRegistry()
	Register(reg)
	seenKinds := map[string]bool{}

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" || strings.TrimSpace(p.Explanation) == "" {
					t.Fatalf("%s kp%d: empty question, answer or explanation", id, kp)
				}
				if p.Facts["concept"] != id {
					t.Fatalf("%s kp%d: Facts[concept]=%q", id, kp, p.Facts["concept"])
				}
				if p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: Facts[kp]=%q", id, kp, p.Facts["kp"])
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				seenKinds[p.Facts["kind"]] = true

				want := recomputeIndependent(t, p.Facts)
				if p.Answer != want {
					t.Fatalf("%s kp%d (%s): answer %q != recomputed %q (facts=%v, q=%q)", id, kp, p.Facts["kind"], p.Answer, want, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if metaKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q not found in question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct generator kinds, got %d", len(seenKinds))
	}
}

func TestInformationTheoryInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()

	probKinds := map[string]bool{
		"dp_effective_error": true, "fano_error_lower": true, "sfe_midpoint": true,
		"dmc_output_prob": true, "dmc_joint_prob": true, "ba_output_update": true,
		"ba_aux_posterior": true, "mt_type_prob_uniform": true,
	}
	nonnegKinds := map[string]bool{
		"jc_joint_table": true, "jc_cond_table": true, "jc_chain_remainder": true,
		"cr_iid_block": true, "cr_extend_conditional": true, "cr_mi_chain": true,
		"mi_from_entropies": true, "mi_joint_table": true, "mi_chain_conditional": true,
		"cmi_cond_difference": true, "cmi_symmetric_form": true, "cmi_expand": true,
		"kl_binary_bits": true, "kl_uniform": true, "kl_binary_nats": true,
		"jl_jensen_gap": true, "conditioning_gap": true, "conditioning_subadditivity": true,
		"conditioning_more": true, "dp_cascade_mi": true, "dp_kl_output": true,
		"fano_upper_bound": true, "fano_error_lower": true, "fano_binary_bound": true,
		"rate_iid_uniform": true, "rate_markov_binary": true, "rate_block_entropy": true,
		"aep_self_info": true, "aep_typical_count": true, "aep_empirical_entropy": true,
		"ts_selfinfo_min": true, "ts_size_bound": true, "ts_space_fraction": true,
		"km_entropy_lower": true, "ss_upper_bound": true, "ss_block_bound": true,
		"ss_ideal_length": true, "huff_three_cost": true, "huff_four_cost": true,
		"huff_redundancy": true, "sfe_length": true, "sfe_midpoint": true,
		"sfe_expected_length": true, "lz78_phrase_count": true, "lz_dictionary_capacity": true,
		"lz_pointer_bits": true, "ur_enumerative_length": true, "ur_kt_redundancy_bound": true,
		"ur_kt_code_length": true, "sm_block_rate": true, "sm_block_entropy": true,
		"sm_transition_conditional": true, "dmc_mutual_info": true, "bsc_capacity": true,
		"bec_capacity": true, "bec_bsc_gap": true, "cap_mi_eval": true, "cap_output_bound": true,
		"cap_input_bound": true, "sym_ternary_capacity": true, "sym_row_entropy": true,
		"sym_binary_capacity": true, "jt_joint_exponent": true, "jt_size_bound_count": true,
		"jt_packing_messages": true, "ca_rate": true, "ca_blocklength": true,
		"ca_message_count": true, "cc_rate_upper": true, "cc_logm_upper": true,
		"cc_equivocation": true, "fb_bsc_capacity": true, "fb_bec_capacity": true,
		"fb_arq_expected": true, "scs_uses_per_symbol": true, "scs_bit_rate": true,
		"scs_block_uses": true, "ee_bhattacharyya": true, "ee_cutoff_rate": true,
		"ee_union_bound_exponent": true, "de_uniform": true, "de_gaussian": true,
		"de_exponential": true, "gme_gaussian_variance": true, "gme_uniform_support": true,
		"gme_kl_gap": true, "qe_entropy_approx": true, "qe_mse_uniform": true,
		"qe_resolution_bits": true, "awgn_capacity_ratio": true, "awgn_capacity_db": true,
		"awgn_required_snr": true, "sh_capacity_kbps": true, "sh_spectral_efficiency": true,
		"sh_required_bandwidth": true, "pw_expansion_ebno": true, "pw_limit_gap": true,
		"pg_waterlevel": true, "pg_power_channel1": true, "pg_capacity": true,
		"cg_waterlevel_three": true, "cg_power_third": true, "cg_capacity_three": true,
		"mimo_equal_modes": true, "mimo_rank1_beamforming": true, "mimo_rank_bound": true,
		"epi_gaussian_sum_power": true, "epi_gaussian_sum_entropy": true,
		"epi_power_from_entropy": true, "rd_binary_hamming": true, "rd_gaussian": true,
		"rd_gaussian_distortion": true, "rdbg_binary_half": true, "rdbg_gaussian_rate": true,
		"rdbg_gaussian_distortion": true, "ba_output_update": true, "ba_aux_posterior": true,
		"ba_mutual_info": true, "fd_gaussian_fisher": true, "fd_laplace_fisher": true,
		"fd_debruijn_derivative": true, "me_uniform_support": true, "me_geometric_mean": true,
		"me_exponential_mean": true, "mt_type_class_size": true, "mt_number_types": true,
		"mt_type_prob_uniform": true, "sanov_kl_bits": true, "sanov_exponent_n": true,
		"sanov_kl_nats": true, "mac_sum_rate": true, "mac_corner_r1": true, "mac_corner_r2": true,
		"sw_joint_rate": true, "sw_conditional_rate": true, "sw_distributed_saving": true,
		"bc_strong_rate": true, "bc_weak_rate": true, "bc_sum_rate": true,
	}
	atMostOneKinds := map[string]bool{
		"bsc_capacity": true, "bec_capacity": true, "fb_bsc_capacity": true, "fb_bec_capacity": true,
		"cap_mi_eval": true, "dmc_mutual_info": true, "sym_binary_capacity": true, "ee_cutoff_rate": true,
		"fano_error_lower": true,
	}
	powerCountKinds := map[string]bool{
		"aep_typical_count": true, "ts_size_bound": true, "jt_size_bound_count": true,
		"jt_packing_messages": true, "ca_message_count": true,
	}
	maxExactCount := math.Pow(2, maxPowerExponent)

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				ansVal, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(ansVal) || math.IsInf(ansVal, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				kind := p.Facts["kind"]
				if probKinds[kind] && (ansVal < 0 || ansVal > 1) {
					t.Fatalf("%s (%s): probability %v outside [0,1]", id, kind, ansVal)
				}
				if nonnegKinds[kind] && ansVal < -1e-9 {
					t.Fatalf("%s (%s): expected nonnegative value, got %v", id, kind, ansVal)
				}
				if atMostOneKinds[kind] && ansVal > 1+1e-9 {
					t.Fatalf("%s (%s): bounded quantity %v exceeds 1", id, kind, ansVal)
				}
				if powerCountKinds[kind] && ansVal > maxExactCount+1e-9 {
					t.Fatalf("%s (%s): power count %v exceeds exact range 2^%d", id, kind, ansVal, maxPowerExponent)
				}
				res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !res.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, res.Feedback)
				}
			}
		}
	}
}

func TestQualityGateAndVarietyFloors(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261231)

	reg := generator.NewRegistry()
	Register(reg)
	eval := quality.NewEvaluator(quality.Options{})

	labels := map[string]string{}
	for _, c := range append(append(append(append(measureConcepts(), sourceConcepts()...), channelConcepts()...), continuousConcepts()...), advancedConcepts()...) {
		labels[c.id] = c.label
	}

	// 1. Quality gate: zero rejects and zero findings across all 50 x 3 x 10 draws.
	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				res := eval.Evaluate(quality.Item{
					ConceptID:    id,
					ConceptTitle: labels[id],
					Domain:       "information_theory",
					KPOrdinal:    kp,
					Question:     p.Question,
					Answer:       p.Answer,
					Explanation:  p.Explanation,
					GradingType:  "numeric",
					Facts:        p.Facts,
				})
				if res.Disposition != quality.DispositionPass || len(res.Findings) > 0 {
					t.Fatalf("%s kp%d: quality gate %s (%s) q=%q a=%q ex=%q",
						id, kp, res.Disposition, res.Explanation, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}

	// 2. Seeded ordinal distinctness and >= 5 distinct stems in 12 draws per KP.
	for _, id := range waveIDs {
		var qKP [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(7000 + len(id)))
			p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("%s kp%d: %v", id, kp, err)
			}
			qKP[kp-1] = p.Question
		}
		if qKP[0] == qKP[1] || qKP[1] == qKP[2] || qKP[0] == qKP[2] {
			t.Fatalf("%s: KP ordinals collided under same seed", id)
		}
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for draw := 0; draw < 12; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct stems in 12 draws (want >= 5)", id, kp, len(seen))
			}
		}
	}

	// 3. Variety baseline floors from the shared baseline file.
	raw, err := os.ReadFile("../all/variety_baseline.json")
	if err != nil {
		t.Fatalf("read variety baseline: %v", err)
	}
	baseline := map[string]int{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse variety baseline: %v", err)
	}
	for _, id := range waveIDs {
		floor, ok := baseline[id]
		if !ok {
			t.Fatalf("%s missing from variety_baseline.json", id)
		}
		lowest := 61
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d, below floor %d", id, lowest, floor)
		}
	}
}

func TestLatexAndProseHygiene(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20270101)

	overescaped := regexp.MustCompile(`\\\$[0-9][0-9.,]*\\\$`)
	proseBracedScript := regexp.MustCompile(`[\^_]\{`)
	proseScript := regexp.MustCompile(`[A-Za-z0-9)\]]\^[0-9A-Za-z(+\-]|\b[A-Za-z]{1,3}_[0-9A-Za-z]`)
	proseCommand := regexp.MustCompile(`\\[A-Za-z]+`)
	proseEmphasis := regexp.MustCompile(`\S\*\S(?:[^\n]|\n[^\n])*\S\*\S`)
	escapedPair := regexp.MustCompile(`\\\$([^$\n]*?)\\\$`)
	priceShaped := regexp.MustCompile(`^[0-9]`)
	numberTimesV := regexp.MustCompile(`^[0-9]+ [A-Za-z]{1,2}$`)
	oxford := regexp.MustCompile(`,[ \t]+(?:and|or)[ \t]+`)

	reg := generator.NewRegistry()
	Register(reg)

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 10; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, field := range []struct{ name, text string }{{"question", p.Question}, {"explanation", p.Explanation}} {
					out := latex.Canonicalize(field.text, latex.Generators)
					if hit := overescaped.FindString(out); hit != "" {
						t.Fatalf("%s kp%d %s: overescaped number %q in %q", id, kp, field.name, hit, out)
					}
					for _, m := range escapedPair.FindAllStringSubmatch(out, -1) {
						if !priceShaped.MatchString(m[1]) || numberTimesV.MatchString(m[1]) {
							t.Fatalf("%s kp%d %s: escaped math pair %q in %q", id, kp, field.name, m[0], out)
						}
					}
					for _, r := range latexnorm.Scan(out) {
						if r.Kind != latexnorm.Prose {
							continue
						}
						for _, re := range []*regexp.Regexp{proseBracedScript, proseScript, proseCommand, proseEmphasis} {
							if hit := re.FindString(r.Content); hit != "" {
								t.Fatalf("%s kp%d %s: raw LaTeX %q in prose %q", id, kp, field.name, hit, r.Content)
							}
						}
					}
					if m := oxford.FindStringIndex(field.text); m != nil && strings.Contains(field.text[:m[0]], ",") {
						t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, field.text)
					}
				}
			}
		}
	}
}
