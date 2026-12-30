package signalcontrol

import (
	"encoding/json"
	"fmt"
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
	"sigctrl.lti.signals_energy",
	"sigctrl.lti.impulse_step",
	"sigctrl.lti.system_properties",
	"sigctrl.lti.discrete_convolution",
	"sigctrl.lti.continuous_convolution",
	"sigctrl.lti.causality",
	"sigctrl.lti.bibo_stability",
	"sigctrl.lti.diff_equations",
	"sigctrl.lti.eigenfunctions",
	"sigctrl.lti.block_interconnect",
	"sigctrl.tr.ctft",
	"sigctrl.tr.dtft",
	"sigctrl.tr.dft",
	"sigctrl.tr.fft",
	"sigctrl.tr.parseval_energy",
	"sigctrl.tr.laplace_roc",
	"sigctrl.tr.z_transform",
	"sigctrl.tr.inverse_z",
	"sigctrl.tr.poles_zeros",
	"sigctrl.tr.allpass_minphase",
	"sigctrl.sf.nyquist_shannon",
	"sigctrl.sf.aliasing",
	"sigctrl.sf.windowing_leakage",
	"sigctrl.sf.fir_design",
	"sigctrl.sf.iir_design",
	"sigctrl.sf.psd_wiener_khinchin",
	"sigctrl.sf.wiener_filter",
	"sigctrl.sf.stft_spectrogram",
	"sigctrl.sf.wavelets",
	"sigctrl.sf.multirate",
	"sigctrl.cc.feedback_sensitivity",
	"sigctrl.cc.steady_state_error",
	"sigctrl.cc.routh_hurwitz",
	"sigctrl.cc.root_locus",
	"sigctrl.cc.bode_plots",
	"sigctrl.cc.nyquist_stability",
	"sigctrl.cc.gain_phase_margins",
	"sigctrl.cc.lead_lag",
	"sigctrl.cc.pid_control",
	"sigctrl.cc.delay_nonmin",
	"sigctrl.ss.realizations",
	"sigctrl.ss.similarity_canonical",
	"sigctrl.ss.controllability",
	"sigctrl.ss.observability",
	"sigctrl.ss.kalman_decomp",
	"sigctrl.ss.pole_placement",
	"sigctrl.ss.luenberger_observer",
	"sigctrl.ss.separation_principle",
	"sigctrl.ss.lyapunov_control",
	"sigctrl.ss.kalman_hinf",
}

func fInt(t *testing.T, facts map[string]string, key string) int {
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

func fFloat(t *testing.T, facts map[string]string, key string) float64 {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("bad float fact %s=%q: %v", key, raw, err)
	}
	return v
}

func refIPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

// recomputeIndependent recalculates every one of the 150 families from Facts
// alone, without calling any helper that builds or formats a generator answer.
func recomputeIndependent(t *testing.T, facts map[string]string) (float64, bool) {
	t.Helper()
	gi := func(k string) int { return fInt(t, facts, k) }
	gf := func(k string) float64 { return fFloat(t, facts, k) }
	exact := func(v int) (float64, bool) { return float64(v), true }
	flt := func(v float64) (float64, bool) { return v, false }
	n := func(m int) int { return 1 << m }

	switch facts["kind"] {
	// Subdomain 1: sigctrl.lti
	case "sig_energy_exp":
		return flt(float64(gi("amp")*gi("amp")) / float64(2*gi("decay")))
	case "sig_power_dc_tone":
		return flt(float64(gi("dc")*gi("dc")) + float64(gi("amp")*gi("amp"))/2.0)
	case "sig_energy_discrete_geo":
		r := gf("r")
		return flt(float64(gi("amp")*gi("amp")) / (1.0 - r*r))
	case "imp_sift_poly":
		a, b, c, t0 := gi("a"), gi("b"), gi("c"), gi("t0")
		return exact(a*t0*t0 + b*t0 + c)
	case "step_delta_integral":
		return exact(gi("amp")*gi("T") + gi("jump"))
	case "imp_accumulate":
		return exact(gi("amp")*gi("M") + gi("jump"))
	case "lti_superposition":
		return exact(gi("c1")*gi("y1") + gi("c2")*gi("y2"))
	case "lti_shift_eval":
		d := gi("T") - gi("shift")
		return exact(gi("a")*d*d + gi("b"))
	case "lti_fir_readout":
		return exact(gi("h0")*gi("x0") + gi("h1")*gi("x1") + gi("h2")*gi("x2"))
	case "dconv_pair_n1":
		return exact(gi("h0")*gi("x1") + gi("h1")*gi("x0"))
	case "dconv_geometric":
		a, b, e, scale := gi("a"), gi("b"), gi("n"), gi("scale")
		return exact(scale * (refIPow(b, e+1) - refIPow(a, e+1)) / (b - a))
	case "dconv_overlap":
		lenX, lenH, n0 := gi("lenX"), gi("lenH"), gi("n0")
		lo := 0
		if n0-(lenH-1) > lo {
			lo = n0 - (lenH - 1)
		}
		hi := lenX - 1
		if n0 < hi {
			hi = n0
		}
		return exact(gi("ampX") * gi("ampH") * (hi - lo + 1))
	case "cconv_rect_overlap":
		lenX, lenH, t0 := gi("lenX"), gi("lenH"), gi("t0")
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
		return flt(float64(gi("ampX")*gi("ampH")) * overlap)
	case "cconv_exp_step":
		return flt(float64(gi("ampX")*gi("ampH")) * (1.0 - math.Exp(-float64(gi("decay")*gi("T")))) / float64(gi("decay")))
	case "cconv_exp_exp":
		a, b, t0 := gi("a"), gi("b"), gi("T")
		return flt(float64(gi("ampX")*gi("ampH")) * (math.Exp(-float64(a*t0)) - math.Exp(-float64(b*t0))) / float64(b-a))
	case "causal_delayed_step":
		return flt(float64(gi("amp")) * (1.0 - math.Exp(-float64(gi("decay")*(gi("T")-gi("delay"))))) / float64(gi("decay")))
	case "causal_delayed_impulse":
		return flt(float64(gi("amp")) / math.Pow(2.0, float64(gi("N")-gi("n0"))))
	case "causal_sum_window":
		count := gi("N") + 1
		if count > gi("L") {
			count = gi("L")
		}
		return exact(gi("amp") * count)
	case "bibo_l1_exp":
		return flt(float64(gi("amp")) / float64(gi("decay")))
	case "bibo_l1_geo":
		return flt(float64(gi("amp")) / (1.0 - gf("r")))
	case "bibo_two_sided_geo":
		r := gf("r")
		return flt(float64(gi("amp")) * (1.0 + r) / (1.0 - r))
	case "diffeq_first_step":
		a, d, e := gf("a"), gi("drive"), gi("N")
		return flt(float64(d) * (1.0 - math.Pow(a, float64(e+1))) / (1.0 - a))
	case "diffeq_homogeneous":
		return flt(float64(gi("init")) * math.Pow(gf("a"), float64(gi("N"))))
	case "diffeq_second_order_impulse":
		a, b := gi("a"), gi("b")
		return exact(a*a*a + 2*a*b)
	case "eig_mag_first_order":
		a, d, w := gi("amp"), gi("decay"), gi("w")
		return flt(float64(a) / math.Sqrt(float64(d*d+w*w)))
	case "eig_dc_amplitude":
		return flt(float64(gi("level")*gi("amp")) / float64(gi("decay")))
	case "eig_discrete_mag":
		r := gf("r")
		return flt(float64(gi("amp")) / math.Sqrt(1.0+r*r))
	case "block_series_gain":
		return exact(gi("level") * gi("H1") * gi("H2"))
	case "block_parallel_gain":
		return exact(gi("level") * (gi("H1") + gi("H2")))
	case "block_feedback_dc":
		return flt(float64(gi("G")) / float64(1+gi("G")*gi("H")))

	// Subdomain 2: sigctrl.tr
	case "ctft_exp_dc":
		return flt(float64(2*gi("amp")) / float64(gi("decay")))
	case "ctft_sinc_dc":
		return flt(float64(gi("amp")) / float64(gi("scale")))
	case "ctft_derivative_mag":
		a, d, w := gi("amp"), gi("decay"), gi("w")
		return flt(float64(a*w) / math.Sqrt(float64(d*d+w*w)))
	case "dtft_dc_sum":
		return exact(gi("amp") * gi("len"))
	case "dtft_geo_pi":
		return flt(float64(gi("amp")) / (1.0 + gf("r")))
	case "dtft_period_eval":
		a, b := gi("amp"), gi("b")
		return flt(math.Sqrt(float64(a*a + b*b)))
	case "dft_dc_bin":
		N, a, s := gi("N"), gi("amp"), gi("slope")
		return exact(N*a + s*N*(N-1)/2)
	case "dft_two_tap_mag":
		a, b := gi("amp"), gi("b")
		return flt(math.Sqrt(float64(a*a + b*b)))
	case "dft_circular_pair":
		return exact(gi("a")*gi("c") + gi("b")*gi("d"))
	case "fft_butterflies":
		m, batch := gi("m"), gi("batch")
		length := n(m)
		return exact(batch * m * (length / 2))
	case "fft_mult_savings":
		m, batch := gi("m"), gi("batch")
		length := n(m)
		return exact(batch * (length*length - (length/2)*m))
	case "fft_additions":
		m, batch := gi("m"), gi("batch")
		return exact(batch * n(m) * m)
	case "parseval_dft_bins":
		return flt(float64(gi("bins")*gi("amp")*gi("amp")) / float64(gi("N")))
	case "parseval_two_sided_exp":
		return flt(float64(gi("amp")*gi("amp")) / float64(gi("decay")))
	case "parseval_quadrature_power":
		a, b := gi("amp"), gi("b")
		return flt(float64(a*a+b*b) / 2.0)
	case "laplace_eval_real":
		return flt(float64(gi("amp")) / float64(gi("s0")+gi("decay")))
	case "laplace_roc_width":
		return exact(gi("a") + gi("b"))
	case "laplace_t_mul":
		d := gi("s0") + gi("decay")
		return flt(float64(gi("amp")) / float64(d*d))
	case "z_eval_real":
		return flt(float64(gi("amp")) * float64(gi("z0")) / (float64(gi("z0")) - gf("r")))
	case "z_finite_eval":
		length := gi("len")
		z0 := float64(gi("z0"))
		return flt(float64(gi("amp")) * (1.0 - math.Pow(z0, -float64(length))) / (1.0 - 1.0/z0))
	case "z_delay_eval":
		z0 := float64(gi("z0"))
		return flt(float64(gi("amp"))/z0 + float64(gi("b"))/(z0*z0))
	case "iz_two_causal_poles":
		a, p, q, e := gi("amp"), gi("p"), gi("q"), gi("N")
		return exact(a * (refIPow(q, e) - refIPow(p, e)) / (q - p))
	case "iz_repeated_pole":
		r := gf("r")
		return flt(float64(gi("amp")) * float64(gi("N")) * math.Pow(r, float64(gi("N")-1)))
	case "iz_residue_coeff":
		a, p, q, e := gi("amp"), gi("p"), gi("q"), gi("N")
		return exact(a * (refIPow(p, e-1) - refIPow(q, e-1)) / (p - q))
	case "pz_first_order_mag":
		K, p, w := gi("gain"), gi("pole"), gi("w")
		return flt(float64(K) / math.Sqrt(float64(p*p+w*w)))
	case "pz_lead_mag":
		K, z, p, w := gi("gain"), gi("zero"), gi("pole"), gi("w")
		return flt(float64(K) * math.Sqrt(float64(z*z+w*w)) / math.Sqrt(float64(p*p+w*w)))
	case "pz_discrete_pi_mag":
		return flt(float64(gi("gain")) / (1.0 + gf("r")))
	case "allpass_impulse":
		a := gf("a")
		return flt((1.0 - a*a) * math.Pow(a, float64(gi("N")-1)))
	case "allpass_group_delay_dc":
		a := gf("a")
		return flt((1.0 + a) / (1.0 - a))
	case "minphase_dc_gain":
		return flt(float64(gi("zero")-1) / (1.0 - gf("pole")))

	// Subdomain 3: sigctrl.sf
	case "nyquist_min_rate":
		return exact(2 * gi("fmax"))
	case "nyquist_samples_count":
		return exact(2 * gi("fmax") * gi("T_ms"))
	case "nyquist_oversampling_ratio":
		return flt(float64(gi("fs")) / float64(2*gi("fmax")))
	case "alias_folded_freq", "alias_fold_odd":
		f0, fs := gi("f0"), gi("fs")
		rem := f0 % fs
		alias := rem
		if rem > fs/2 {
			alias = fs - rem
		}
		if facts["kind"] == "alias_fold_odd" {
			return flt(float64(alias))
		}
		return exact(alias)
	case "alias_guard_max_freq":
		return exact(gi("fs")/2 - gi("guard"))
	case "window_bin_spacing":
		return flt(float64(gi("fs")) / float64(gi("N")))
	case "window_hann_width":
		return flt(4.0 * float64(gi("fs")) / float64(gi("N")))
	case "window_hann_enbw":
		return flt(1.5 * float64(gi("fs")) / float64(gi("N")))
	case "fir_group_delay":
		return flt(float64(gi("L")-1) / 2.0)
	case "fir_center_tap":
		return flt(2.0 * gf("fc"))
	case "fir_ma_null":
		return flt(float64(gi("fs")) / float64(gi("L")))
	case "iir_butter_atten_db":
		ratio, order := gf("ratio"), gi("N")
		return flt(10.0 * math.Log10(1.0+math.Pow(ratio, float64(2*order))))
	case "iir_cheby_epsilon":
		r := gf("R_dB")
		return flt(math.Sqrt(math.Pow(10.0, r/10.0) - 1.0))
	case "iir_bilinear_prewarp":
		return flt((float64(gi("fs")) / math.Pi) * math.Tan(math.Pi*float64(gi("m"))/12.0))
	case "psd_exp_dc":
		return flt(float64(2*gi("amp")) / float64(gi("decay")))
	case "psd_flat_power":
		return exact(gi("N0") * gi("B"))
	case "psd_sinusoid_power":
		a, b := gi("amp"), gi("b")
		return flt(float64(a*a+b*b) / 2.0)
	case "wiener_gain_dc":
		return flt(float64(gi("Sxx")) / float64(gi("Sxx")+gi("Snn")))
	case "wiener_residual_psd":
		x, y := gi("Sxx"), gi("Snn")
		return flt(float64(x*y) / float64(x+y))
	case "wiener_nmse_fraction":
		return flt(float64(gi("Snn")) / float64(gi("Sxx")+gi("Snn")))
	case "stft_bin_spacing":
		return flt(float64(gi("fs")) / float64(gi("L")))
	case "stft_window_ms":
		return flt(float64(gi("L")) / float64(gi("fs_kHz")))
	case "stft_frame_count":
		return exact((gi("N")-gi("L"))/gi("H") + 1)
	case "haar_approx":
		return flt(float64(gi("a")+gi("b")) / math.Sqrt2)
	case "haar_detail":
		return flt(float64(gi("a")-gi("b")) / math.Sqrt2)
	case "haar_detail_energy":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		return flt(float64((a-b)*(a-b)+(c-d)*(c-d)) / 2.0)
	case "multirate_decimate_rate":
		return exact(gi("fs") / gi("M"))
	case "multirate_interp_rate":
		return exact(gi("fs") * gi("L"))
	case "multirate_polyphase_mults":
		return exact(gi("N") / gi("M"))

	// Subdomain 4: sigctrl.cc
	case "fb_closed_gain":
		return flt(float64(gi("G")) / float64(1+gi("G")*gi("H")))
	case "fb_sensitivity_dc":
		return flt(1.0 / float64(1+gi("G")*gi("H")))
	case "fb_disturbance_gain":
		P, C, D := gi("P"), gi("C"), gi("D")
		return flt(float64(P*D) / float64(1+P*C))
	case "sse_type0_step":
		return flt(float64(gi("step")) / float64(1+gi("K")))
	case "sse_type1_ramp":
		return flt(float64(gi("R")) / float64(gi("K")))
	case "sse_type2_parabola":
		return flt(float64(gi("C")) / float64(gi("K")))
	case "routh_third_critical_k":
		return exact(gi("a2") * gi("a1"))
	case "routh_first_column_entry":
		a2, a1, a0 := gi("a2"), gi("a1"), gi("a0")
		return flt(float64(a2*a1-a0) / float64(a2))
	case "routh_gain_margin":
		a, b := gi("a"), gi("b")
		return exact(a * b * (a + b))
	case "rl_centroid":
		return flt(float64(gi("z")-gi("p")-gi("q")) / 2.0)
	case "rl_asymptote_angle":
		nP, mZ, k := gi("n"), gi("m"), gi("k")
		return flt(float64(2*k+1) * 180.0 / float64(nP-mZ))
	case "rl_real_axis_gain":
		return exact((gi("r") - gi("p")) * (gi("r") - gi("q")))
	case "bode_first_order_db":
		ratio := gf("ratio")
		return flt(20.0 * math.Log10(float64(gi("K"))/math.Sqrt(1.0+ratio*ratio)))
	case "bode_asymptote_db":
		return flt(20.0 * math.Log10(float64(gi("K"))/float64(gi("ratio"))))
	case "bode_phase_deg":
		return flt(-math.Atan(float64(gi("f"))/float64(gi("fc"))) * 180.0 / math.Pi)
	case "nyq_encirclements_needed":
		return exact(gi("Z") - gi("P"))
	case "nyq_result_poles":
		return exact(gi("P") + gi("N"))
	case "nyq_unstable_pole_threshold":
		return exact(gi("p"))
	case "gm_pm_phase_margin":
		return flt(90.0 - math.Atan(float64(gi("wc"))/float64(gi("a")))*180.0/math.Pi)
	case "gm_pm_gain_margin_db":
		return flt(-20.0 * math.Log10(float64(gi("mag_pct"))/100.0))
	case "gm_pm_delay_margin":
		return flt((float64(gi("PM")) * math.Pi / 180.0) / float64(gi("wc")))
	case "lead_max_phase_deg":
		z, p := gi("z"), gi("p")
		return flt(math.Asin(float64(p-z)/float64(p+z)) * 180.0 / math.Pi)
	case "lead_center_freq":
		return flt(math.Sqrt(float64(gi("z") * gi("p"))))
	case "lag_dc_gain_db":
		return flt(20.0 * math.Log10(float64(gi("z"))/float64(gi("p"))))
	case "pid_parallel_mag":
		kp, ki, kd, w := gi("Kp"), gi("Ki"), gi("Kd"), gi("w")
		imag := float64(w*kd) - float64(ki)/float64(w)
		return flt(math.Sqrt(float64(kp*kp) + imag*imag))
	case "pid_closed_loop_tau":
		return flt(float64(gi("tau")) / float64(1+gi("Kp")))
	case "pid_break_freq":
		return flt(float64(gi("Ki")) / float64(gi("Kp")))
	case "delay_phase_deg":
		return flt(-360.0 * float64(gi("f")) * float64(gi("Td_ms")) / 1000.0)
	case "delay_pm_loss":
		return flt(float64(gi("PM0")) - 360.0*float64(gi("f"))*float64(gi("Td_ms"))/1000.0)
	case "rph_zero_phase_deg":
		return flt(-math.Atan(float64(gi("w"))/float64(gi("z"))) * 180.0 / math.Pi)

	// Subdomain 5: sigctrl.ss
	case "ss_scalar_decay":
		return flt(float64(gi("x0")) * math.Exp(-float64(gi("a")*gi("T"))))
	case "ss_oscillator_cos":
		return flt(float64(gi("x0")) * math.Cos(float64(gi("w")*gi("T"))))
	case "ss_dc_gain":
		return flt(float64(gi("c")*gi("b")*gi("u")) / float64(gi("a")))
	case "sim_trace_a2":
		a, b, c, d := gi("a"), gi("b"), gi("c"), gi("d")
		tr := a + d
		det := a*d - b*c
		return exact(tr*tr - 2*det)
	case "sim_char_s_coeff":
		return exact(-(gi("a") + gi("d")))
	case "canon_companion_trace":
		return exact(-gi("a2"))
	case "ctl_diag_det":
		return exact(gi("b1") * gi("b2") * (gi("l2") - gi("l1")))
	case "ctl_gramian_scalar":
		return flt(float64(gi("b")*gi("b")) / float64(2*gi("a")))
	case "ctl_triangular_det":
		a, b, c, p := gi("a"), gi("b"), gi("c"), gi("p")
		return exact(p * (b - a - c*p))
	case "obs_diag_det":
		return exact(gi("c1") * gi("c2") * (gi("l2") - gi("l1")))
	case "obs_gramian_scalar":
		return flt(float64(gi("c")*gi("c")) / float64(2*gi("a")))
	case "obs_triangular_det":
		a, b, c, p, q := gi("a"), gi("b"), gi("c"), gi("p"), gi("q")
		return exact(q * (p*(b-a) - q*c))
	case "kd_pole_cancel_order":
		return exact(gi("k") - gi("m") + gi("l"))
	case "kd_unobs_dim":
		return exact(gi("n") - gi("r"))
	case "kd_diag_minimal_modes":
		count := 0
		for _, idx := range []string{"1", "2", "3", "4"} {
			if gi("b"+idx) != 0 && gi("c"+idx) != 0 {
				count++
			}
		}
		return exact(count)
	case "pp_scalar_gain":
		return flt(float64(gi("p")-gi("a")) / float64(gi("b")))
	case "pp_companion_k1":
		return exact(gi("p1")*gi("p2") - gi("a0"))
	case "pp_companion_k2":
		return exact(gi("p1") + gi("p2") - gi("a1"))
	case "obs_scalar_gain":
		return flt(float64(gi("p")-gi("a")) / float64(gi("c")))
	case "obs_error_decay":
		return flt(float64(gi("e0")) * math.Exp(-float64(gi("lam")*gi("T"))))
	case "obs_companion_l2":
		l1 := gi("p1") + gi("p2") - gi("a1")
		return exact(gi("p1")*gi("p2") - gi("a0") - l1*gi("a1"))
	case "sep_pole_sum":
		return exact(-(gi("p1") + gi("p2") + gi("q1") + gi("q2")))
	case "sep_margin_min":
		m := gi("p1")
		for _, k := range []string{"p2", "q1", "q2"} {
			if gi(k) < m {
				m = gi(k)
			}
		}
		return exact(m)
	case "sep_char_constant":
		return exact(gi("p1") * gi("p2") * gi("q1") * gi("q2"))
	case "lyap_scalar_p":
		return flt(float64(gi("q")) / float64(2*gi("a")))
	case "lyap_diag_trace":
		return flt(float64(gi("q1"))/float64(2*gi("a")) + float64(gi("q2"))/float64(2*gi("b")))
	case "lyap_discrete_p":
		a := gf("a")
		return flt(float64(gi("q")) / (1.0 - a*a))
	case "hinf_care_scalar":
		a, b, q, r := gi("a"), gi("b"), gi("q"), gi("r")
		return flt((float64(r) / float64(b*b)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(b*b*q)/float64(r))))
	case "hinf_kalman_var":
		a, c, q, r := gi("a"), gi("c"), gi("q"), gi("r")
		return flt((float64(r) / float64(c*c)) * (-float64(a) + math.Sqrt(float64(a*a)+float64(c*c*q)/float64(r))))
	case "hinf_uncertainty_limit":
		return flt(1.0 / gf("Ms"))
	}
	t.Fatalf("unknown kind %q", facts["kind"])
	return 0, false
}

var reservedFactKeys = map[string]bool{
	"concept":         true,
	"kp":              true,
	"kind":            true,
	"answer":          true,
	"unit":            true,
	"dimension":       true,
	"sign_convention": true,
	"coordinates":     true,
	"model_validity":  true,
	"limiting_case":   true,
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
					t.Fatalf("%s kp%d: blank question, answer or explanation", id, kp)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: Facts[answer]=%q != Answer=%q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Facts["concept"] != id || p.Facts["kp"] != strconv.Itoa(kp) {
					t.Fatalf("%s kp%d: bad concept/kp facts %v", id, kp, p.Facts)
				}
				seenKinds[p.Facts["kind"]] = true

				wantVal, isExact := recomputeIndependent(t, p.Facts)
				av, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(av) || math.IsInf(av, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}
				if isExact {
					wantStr := strconv.FormatInt(int64(math.Round(wantVal)), 10)
					if p.Answer != wantStr {
						t.Fatalf("%s kp%d (%s): exact int answer %q != recomputed %q (facts %v)", id, kp, p.Facts["kind"], p.Answer, wantStr, p.Facts)
					}
				} else if math.Abs(av-wantVal) > 0.0050001 {
					t.Fatalf("%s kp%d (%s): answer %q outside 2-decimal rounding bound of recomputed %.6f (facts %v, question %q)", id, kp, p.Facts["kind"], p.Answer, wantVal, p.Facts, p.Question)
				}
				for k, v := range p.Facts {
					if reservedFactKeys[k] {
						continue
					}
					if !strings.Contains(p.Question, v) {
						t.Fatalf("%s kp%d (%s): input fact %s=%q missing from question %q", id, kp, p.Facts["kind"], k, v, p.Question)
					}
				}
			}
		}
	}
	if len(seenKinds) != 150 {
		t.Fatalf("expected 150 distinct concept-specific generator kinds, got %d", len(seenKinds))
	}
}

func TestPhysicsInvariants(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	rand.Seed(20261230)

	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()

	requiredMeta := []string{"unit", "dimension", "sign_convention", "coordinates", "model_validity", "limiting_case"}

	for _, id := range waveIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 20; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				for _, mk := range requiredMeta {
					if strings.TrimSpace(p.Facts[mk]) == "" {
						t.Fatalf("%s kp%d: missing metadata %q", id, kp, mk)
					}
				}
				ansVal, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil || math.IsNaN(ansVal) || math.IsInf(ansVal, 0) {
					t.Fatalf("%s kp%d: non-finite numeric answer %q", id, kp, p.Answer)
				}

				nonneg := map[string]bool{
					"sig_energy_exp": true, "sig_power_dc_tone": true, "sig_energy_discrete_geo": true,
					"bibo_l1_exp": true, "bibo_l1_geo": true, "bibo_two_sided_geo": true,
					"parseval_dft_bins": true, "parseval_two_sided_exp": true, "parseval_quadrature_power": true,
					"psd_exp_dc": true, "psd_flat_power": true, "psd_sinusoid_power": true,
					"haar_detail_energy": true, "ctl_gramian_scalar": true, "obs_gramian_scalar": true,
					"lyap_scalar_p": true, "lyap_diag_trace": true, "lyap_discrete_p": true,
					"hinf_kalman_var": true, "hinf_care_scalar": true, "hinf_uncertainty_limit": true,
					"sse_type0_step": true, "sse_type1_ramp": true, "sse_type2_parabola": true,
					"routh_third_critical_k": true, "routh_gain_margin": true, "gm_pm_gain_margin_db": true,
					"gm_pm_delay_margin": true, "lead_center_freq": true, "lag_dc_gain_db": true,
					"gm_pm_phase_margin": true, "lead_max_phase_deg": true, "pid_closed_loop_tau": true,
					"pid_break_freq": true, "fir_group_delay": true, "stft_window_ms": true,
				}
				if nonneg[p.Facts["kind"]] && ansVal < 0 {
					t.Fatalf("%s kp%d (%s): expected nonnegative invariant, got %v", id, kp, p.Facts["kind"], ansVal)
				}
				switch p.Facts["kind"] {
				case "wiener_gain_dc", "wiener_nmse_fraction":
					if ansVal <= 0 || ansVal >= 1 {
						t.Fatalf("%s (%s): bounded ratio %v outside (0,1)", id, p.Facts["kind"], ansVal)
					}
				case "fb_sensitivity_dc":
					if ansVal <= 0 || ansVal > 1 {
						t.Fatalf("%s: sensitivity %v outside (0,1]", id, ansVal)
					}
				case "nyquist_oversampling_ratio":
					if ansVal < 1 {
						t.Fatalf("%s: oversampling ratio %v below 1", id, ansVal)
					}
				case "lead_max_phase_deg":
					if ansVal <= 0 || ansVal >= 90 {
						t.Fatalf("%s: lead phase %v outside (0,90)", id, ansVal)
					}
				case "alias_folded_freq", "alias_fold_odd":
					fs := fFloat(t, p.Facts, "fs")
					if ansVal < 0 || ansVal > fs/2.0+1e-9 {
						t.Fatalf("%s: alias %v outside [0, fs/2]", id, ansVal)
					}
				case "alias_guard_max_freq":
					if ansVal <= 0 {
						t.Fatalf("%s: guard-band passband edge %v must be positive", id, ansVal)
					}
				case "nyq_result_poles", "nyq_encirclements_needed":
					// Sign can vary with the stated convention; only check integer parsing.
				case "kd_diag_minimal_modes":
					if ansVal < 0 || ansVal > 4 {
						t.Fatalf("%s: minimal mode count %v outside [0,4]", id, ansVal)
					}
				case "kd_unobs_dim":
					if ansVal <= 0 {
						t.Fatalf("%s: unobservable dimension %v must be positive", id, ansVal)
					}
				case "rl_asymptote_angle":
					if ansVal <= 0 || ansVal >= 360 {
						t.Fatalf("%s: asymptote angle %v outside (0,360)", id, ansVal)
					}
				case "allpass_group_delay_dc":
					if ansVal <= 0 {
						t.Fatalf("%s: all-pass group delay %v must be positive", id, ansVal)
					}
				case "sep_margin_min", "sep_char_constant":
					if ansVal <= 0 {
						t.Fatalf("%s: separation invariant %v must be positive", id, ansVal)
					}
				case "hinf_uncertainty_limit":
					if ansVal <= 0 || ansVal > 1 {
						t.Fatalf("%s: uncertainty limit %v outside (0,1]", id, ansVal)
					}
				}

				own := router.Grade(grader.GradingNumeric, p.Answer, p.Answer)
				if !own.Correct {
					t.Fatalf("%s kp%d: numeric grader rejected own key %q: %s", id, kp, p.Answer, own.Feedback)
				}
				if empty := router.Grade(grader.GradingNumeric, p.Answer, ""); empty.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted empty string", id, kp)
				}
				wrong := fmt.Sprintf("%.2f", ansVal+13.75)
				if wr := router.Grade(grader.GradingNumeric, p.Answer, wrong); wr.Correct {
					t.Fatalf("%s kp%d: numeric grader accepted wrong %q for %q", id, kp, wrong, p.Answer)
				}
				if strings.Contains(p.Answer, ".") {
					near := fmt.Sprintf("%.3f", ansVal+0.002)
					if nr := router.Grade(grader.GradingNumeric, p.Answer, near); !nr.Correct {
						t.Fatalf("%s kp%d: numeric grader rejected near %q for %q", id, kp, near, p.Answer)
					}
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
	for _, wc := range waveConcepts {
		labels[wc.id] = wc.label
	}

	// 1. Quality gate: zero rejects, zero warnings across all 50 x 3 x 10 draws.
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
					Domain:       "signal_control",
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

	// 2. Seeded ordinal distinctness and >= 5 distinct in 12 draws per KP.
	for i, id := range waveIDs {
		var qKP [3]string
		for kp := 1; kp <= 3; kp++ {
			rand.Seed(int64(7000 + i))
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
			rand.Seed(int64(8000 + 10*i + kp))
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

	// 3. Variety baseline floor check across 5 runs of 60 draws.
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
		best := 0
		for run := 0; run < 5; run++ {
			seen := map[string]bool{}
			for draw := 0; draw < 60; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.2 + 0.8*rand.Float64()})
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				seen[p.Question] = true
			}
			if len(seen) > best {
				best = len(seen)
			}
			if len(seen) < lowest {
				lowest = len(seen)
			}
		}
		if lowest < floor {
			t.Errorf("%s: min distinct stems across 5x60 draws = %d (best %d), below floor %d", id, lowest, best, floor)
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
	emoji := regexp.MustCompile("[\U0001F000-\U0001FAFF\u2300-\u23FF\u2600-\u26FF\u2700-\u27BF\u2B00-\u2BFF\uFE0F]")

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
					if emoji.MatchString(field.text) {
						t.Fatalf("%s kp%d %s: emoji in %q", id, kp, field.name, field.text)
					}
					for _, line := range strings.Split(field.text, "\n") {
						if loc := oxford.FindStringIndex(line); loc != nil && strings.Contains(line[:loc[0]], ",") {
							t.Fatalf("%s kp%d %s: Oxford comma candidate in %q", id, kp, field.name, line)
						}
					}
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
				}
			}
		}
	}
}
