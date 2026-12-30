// Package signalcontrol generates concept-specific problems for all 50
// concepts (150 knowledge-point families) in the Signal Processing and Control
// Theory domain. Every family computes a numeric signal, transform or control
// quantity with explicit conventions, operating assumptions and limiting cases.
package signalcontrol

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type kpFunc func(conceptID string, kp int) generator.Problem

type waveGen struct {
	id    string
	label string
	kps   [3]kpFunc
}

type sigMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

var waveConcepts = []waveGen{
	// Subdomain 1: sigctrl.lti
	{id: "sigctrl.lti.signals_energy", label: "Continuous and discrete signals, energy and power", kps: [3]kpFunc{genSignalsEnergyKP1, genSignalsEnergyKP2, genSignalsEnergyKP3}},
	{id: "sigctrl.lti.impulse_step", label: "Unit impulse, unit step and sifting property", kps: [3]kpFunc{genImpulseStepKP1, genImpulseStepKP2, genImpulseStepKP3}},
	{id: "sigctrl.lti.system_properties", label: "Linearity, time invariance and memory", kps: [3]kpFunc{genSystemPropertiesKP1, genSystemPropertiesKP2, genSystemPropertiesKP3}},
	{id: "sigctrl.lti.discrete_convolution", label: "Discrete-time convolution sums", kps: [3]kpFunc{genDiscreteConvolutionKP1, genDiscreteConvolutionKP2, genDiscreteConvolutionKP3}},
	{id: "sigctrl.lti.continuous_convolution", label: "Continuous-time convolution integrals", kps: [3]kpFunc{genContinuousConvolutionKP1, genContinuousConvolutionKP2, genContinuousConvolutionKP3}},
	{id: "sigctrl.lti.causality", label: "Causality and impulse-response support", kps: [3]kpFunc{genCausalityKP1, genCausalityKP2, genCausalityKP3}},
	{id: "sigctrl.lti.bibo_stability", label: "BIBO stability and absolute summability", kps: [3]kpFunc{genBiboStabilityKP1, genBiboStabilityKP2, genBiboStabilityKP3}},
	{id: "sigctrl.lti.diff_equations", label: "Linear constant-coefficient difference equations", kps: [3]kpFunc{genDiffEquationsKP1, genDiffEquationsKP2, genDiffEquationsKP3}},
	{id: "sigctrl.lti.eigenfunctions", label: "Complex exponentials as LTI eigenfunctions", kps: [3]kpFunc{genEigenfunctionsKP1, genEigenfunctionsKP2, genEigenfunctionsKP3}},
	{id: "sigctrl.lti.block_interconnect", label: "Series, parallel and feedback LTI interconnections", kps: [3]kpFunc{genBlockInterconnectKP1, genBlockInterconnectKP2, genBlockInterconnectKP3}},

	// Subdomain 2: sigctrl.transforms
	{id: "sigctrl.tr.ctft", label: "Continuous-time Fourier transform and duality", kps: [3]kpFunc{genCTFTKP1, genCTFTKP2, genCTFTKP3}},
	{id: "sigctrl.tr.dtft", label: "Discrete-time Fourier transform and spectral periodicity", kps: [3]kpFunc{genDTFTKP1, genDTFTKP2, genDTFTKP3}},
	{id: "sigctrl.tr.dft", label: "Discrete Fourier transform and circular convolution", kps: [3]kpFunc{genDFTKP1, genDFTKP2, genDFTKP3}},
	{id: "sigctrl.tr.fft", label: "Cooley-Tukey fast Fourier transform complexity", kps: [3]kpFunc{genFFTKP1, genFFTKP2, genFFTKP3}},
	{id: "sigctrl.tr.parseval_energy", label: "Parseval and Plancherel energy conservation", kps: [3]kpFunc{genParsevalKP1, genParsevalKP2, genParsevalKP3}},
	{id: "sigctrl.tr.laplace_roc", label: "Bilateral Laplace transform and regions of convergence", kps: [3]kpFunc{genLaplaceROCKP1, genLaplaceROCKP2, genLaplaceROCKP3}},
	{id: "sigctrl.tr.z_transform", label: "Z-transform and discrete regions of convergence", kps: [3]kpFunc{genZTransformKP1, genZTransformKP2, genZTransformKP3}},
	{id: "sigctrl.tr.inverse_z", label: "Inverse Z-transform via partial fractions and residues", kps: [3]kpFunc{genInverseZKP1, genInverseZKP2, genInverseZKP3}},
	{id: "sigctrl.tr.poles_zeros", label: "Poles, zeros and geometric frequency response", kps: [3]kpFunc{genPolesZerosKP1, genPolesZerosKP2, genPolesZerosKP3}},
	{id: "sigctrl.tr.allpass_minphase", label: "Minimum-phase and all-pass systems", kps: [3]kpFunc{genAllpassMinphaseKP1, genAllpassMinphaseKP2, genAllpassMinphaseKP3}},

	// Subdomain 3: sigctrl.sampling_filters
	{id: "sigctrl.sf.nyquist_shannon", label: "Nyquist-Shannon sampling theorem", kps: [3]kpFunc{genNyquistKP1, genNyquistKP2, genNyquistKP3}},
	{id: "sigctrl.sf.aliasing", label: "Spectral aliasing and anti-aliasing filters", kps: [3]kpFunc{genAliasingKP1, genAliasingKP2, genAliasingKP3}},
	{id: "sigctrl.sf.windowing_leakage", label: "Finite windowing and spectral leakage", kps: [3]kpFunc{genWindowingKP1, genWindowingKP2, genWindowingKP3}},
	{id: "sigctrl.sf.fir_design", label: "Linear-phase FIR digital filters", kps: [3]kpFunc{genFIRKP1, genFIRKP2, genFIRKP3}},
	{id: "sigctrl.sf.iir_design", label: "IIR filters: Butterworth, Chebyshev and bilinear transform", kps: [3]kpFunc{genIIRKP1, genIIRKP2, genIIRKP3}},
	{id: "sigctrl.sf.psd_wiener_khinchin", label: "Autocorrelation and Wiener-Khinchin power spectral density", kps: [3]kpFunc{genPSDKP1, genPSDKP2, genPSDKP3}},
	{id: "sigctrl.sf.wiener_filter", label: "Optimal Wiener filtering for noisy signals", kps: [3]kpFunc{genWienerKP1, genWienerKP2, genWienerKP3}},
	{id: "sigctrl.sf.stft_spectrogram", label: "Short-time Fourier transform and time-frequency resolution", kps: [3]kpFunc{genSTFTKP1, genSTFTKP2, genSTFTKP3}},
	{id: "sigctrl.sf.wavelets", label: "Haar and multiresolution wavelet filter banks", kps: [3]kpFunc{genWaveletsKP1, genWaveletsKP2, genWaveletsKP3}},
	{id: "sigctrl.sf.multirate", label: "Decimation, interpolation and polyphase resampling", kps: [3]kpFunc{genMultirateKP1, genMultirateKP2, genMultirateKP3}},

	// Subdomain 4: sigctrl.classical_control
	{id: "sigctrl.cc.feedback_sensitivity", label: "Closed-loop feedback, sensitivity and disturbance rejection", kps: [3]kpFunc{genFeedbackSensitivityKP1, genFeedbackSensitivityKP2, genFeedbackSensitivityKP3}},
	{id: "sigctrl.cc.steady_state_error", label: "System type and steady-state tracking errors", kps: [3]kpFunc{genSteadyStateErrorKP1, genSteadyStateErrorKP2, genSteadyStateErrorKP3}},
	{id: "sigctrl.cc.routh_hurwitz", label: "Routh-Hurwitz algebraic stability criterion", kps: [3]kpFunc{genRouthHurwitzKP1, genRouthHurwitzKP2, genRouthHurwitzKP3}},
	{id: "sigctrl.cc.root_locus", label: "Evans root-locus rules and asymptotes", kps: [3]kpFunc{genRootLocusKP1, genRootLocusKP2, genRootLocusKP3}},
	{id: "sigctrl.cc.bode_plots", label: "Bode magnitude and phase asymptotes", kps: [3]kpFunc{genBodePlotsKP1, genBodePlotsKP2, genBodePlotsKP3}},
	{id: "sigctrl.cc.nyquist_stability", label: "Argument principle and Nyquist stability criterion", kps: [3]kpFunc{genNyquistStabilityKP1, genNyquistStabilityKP2, genNyquistStabilityKP3}},
	{id: "sigctrl.cc.gain_phase_margins", label: "Gain margin, phase margin and robustness", kps: [3]kpFunc{genGainPhaseMarginsKP1, genGainPhaseMarginsKP2, genGainPhaseMarginsKP3}},
	{id: "sigctrl.cc.lead_lag", label: "Lead and lag frequency-domain compensators", kps: [3]kpFunc{genLeadLagKP1, genLeadLagKP2, genLeadLagKP3}},
	{id: "sigctrl.cc.pid_control", label: "PID control architecture and tuning tradeoffs", kps: [3]kpFunc{genPIDKP1, genPIDKP2, genPIDKP3}},
	{id: "sigctrl.cc.delay_nonmin", label: "Time delays and right-half-plane zero limitations", kps: [3]kpFunc{genDelayNonminKP1, genDelayNonminKP2, genDelayNonminKP3}},

	// Subdomain 5: sigctrl.state_space
	{id: "sigctrl.ss.realizations", label: "State-space models and matrix exponential response", kps: [3]kpFunc{genRealizationsKP1, genRealizationsKP2, genRealizationsKP3}},
	{id: "sigctrl.ss.similarity_canonical", label: "Similarity transforms and controllable canonical forms", kps: [3]kpFunc{genSimilarityKP1, genSimilarityKP2, genSimilarityKP3}},
	{id: "sigctrl.ss.controllability", label: "Kalman controllability rank test and Gramian", kps: [3]kpFunc{genControllabilityKP1, genControllabilityKP2, genControllabilityKP3}},
	{id: "sigctrl.ss.observability", label: "Observability rank test and duality", kps: [3]kpFunc{genObservabilityKP1, genObservabilityKP2, genObservabilityKP3}},
	{id: "sigctrl.ss.kalman_decomp", label: "Minimal realizations and Kalman decomposition", kps: [3]kpFunc{genKalmanDecompKP1, genKalmanDecompKP2, genKalmanDecompKP3}},
	{id: "sigctrl.ss.pole_placement", label: "State feedback and Ackermann pole placement", kps: [3]kpFunc{genPolePlacementKP1, genPolePlacementKP2, genPolePlacementKP3}},
	{id: "sigctrl.ss.luenberger_observer", label: "Luenberger state observers and estimation error", kps: [3]kpFunc{genLuenbergerKP1, genLuenbergerKP2, genLuenbergerKP3}},
	{id: "sigctrl.ss.separation_principle", label: "Output feedback and the separation principle", kps: [3]kpFunc{genSeparationKP1, genSeparationKP2, genSeparationKP3}},
	{id: "sigctrl.ss.lyapunov_control", label: "Lyapunov matrix equations for linear control stability", kps: [3]kpFunc{genLyapunovKP1, genLyapunovKP2, genLyapunovKP3}},
	{id: "sigctrl.ss.kalman_hinf", label: "Kalman-Bucy filtering, LQG and H-infinity robustness", kps: [3]kpFunc{genKalmanHinfKP1, genKalmanHinfKP2, genKalmanHinfKP3}},
}

// Register binds all 50 Signal Processing and Control Theory generators to reg.
func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	p := g.kps[kp-1](g.id, kp)
	p.KPOrdinal = kp
	p.GradingType = "numeric"
	if p.Facts == nil {
		p.Facts = map[string]string{}
	}
	p.Facts["concept"] = g.id
	p.Facts["kp"] = strconv.Itoa(kp)
	p.Facts["answer"] = p.Answer
	return p
}

func mkProblem(conceptID, kind string, kp int, question, answer, explanation string, meta sigMeta, params map[string]string) generator.Problem {
	facts := map[string]string{
		"concept":         conceptID,
		"kp":              strconv.Itoa(kp),
		"kind":            kind,
		"answer":          answer,
		"unit":            meta.unit,
		"dimension":       meta.dimension,
		"sign_convention": meta.signConvention,
		"coordinates":     meta.coordinates,
		"model_validity":  meta.modelValidity,
		"limiting_case":   meta.limitingCase,
	}
	for k, v := range params {
		facts[k] = v
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
		GradingType: "numeric",
	}
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func pickNonZero(lo, hi int) int {
	for {
		v := limit(lo, hi)
		if v != 0 {
			return v
		}
	}
}

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		return 0
	}
	return r
}

func fmt2(x float64) string {
	return fmt.Sprintf("%.2f", round2(x))
}

func fmtClean(x float64) string {
	if math.Abs(x-math.Round(x)) < 1e-9 {
		return strconv.Itoa(int(math.Round(x)))
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
}

func ipowInt(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func meta(unit, dim, conv, frame, valid, lim string) sigMeta {
	return sigMeta{
		unit:           unit,
		dimension:      dim,
		signConvention: conv,
		coordinates:    frame,
		modelValidity:  valid,
		limitingCase:   lim,
	}
}
