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
	{id: "sigctrl.lti.signals_energy", label: "Sinais contínuos e discretos, energia e potência", kps: [3]kpFunc{genSignalsEnergyKP1, genSignalsEnergyKP2, genSignalsEnergyKP3}},
	{id: "sigctrl.lti.impulse_step", label: "Impulso unitário, degrau unitário e propriedade de peneiramento", kps: [3]kpFunc{genImpulseStepKP1, genImpulseStepKP2, genImpulseStepKP3}},
	{id: "sigctrl.lti.system_properties", label: "Linearidade, invariância no tempo e memória", kps: [3]kpFunc{genSystemPropertiesKP1, genSystemPropertiesKP2, genSystemPropertiesKP3}},
	{id: "sigctrl.lti.discrete_convolution", label: "Somas de convolução em tempo discreto", kps: [3]kpFunc{genDiscreteConvolutionKP1, genDiscreteConvolutionKP2, genDiscreteConvolutionKP3}},
	{id: "sigctrl.lti.continuous_convolution", label: "Integrais de convolução em tempo contínuo", kps: [3]kpFunc{genContinuousConvolutionKP1, genContinuousConvolutionKP2, genContinuousConvolutionKP3}},
	{id: "sigctrl.lti.causality", label: "Causalidade e suporte da resposta ao impulso", kps: [3]kpFunc{genCausalityKP1, genCausalityKP2, genCausalityKP3}},
	{id: "sigctrl.lti.bibo_stability", label: "Estabilidade BIBO e somabilidade absoluta", kps: [3]kpFunc{genBiboStabilityKP1, genBiboStabilityKP2, genBiboStabilityKP3}},
	{id: "sigctrl.lti.diff_equations", label: "Equações de diferenças lineares com coeficientes constantes", kps: [3]kpFunc{genDiffEquationsKP1, genDiffEquationsKP2, genDiffEquationsKP3}},
	{id: "sigctrl.lti.eigenfunctions", label: "Exponenciais complexas como autofunções de SLIT", kps: [3]kpFunc{genEigenfunctionsKP1, genEigenfunctionsKP2, genEigenfunctionsKP3}},
	{id: "sigctrl.lti.block_interconnect", label: "Interconexões SLIT em série, paralelo e realimentação", kps: [3]kpFunc{genBlockInterconnectKP1, genBlockInterconnectKP2, genBlockInterconnectKP3}},

	// Subdomain 2: sigctrl.transforms
	{id: "sigctrl.tr.ctft", label: "Transformada de Fourier em tempo contínuo e dualidade", kps: [3]kpFunc{genCTFTKP1, genCTFTKP2, genCTFTKP3}},
	{id: "sigctrl.tr.dtft", label: "Transformada de Fourier em tempo discreto e periodicidade espectral", kps: [3]kpFunc{genDTFTKP1, genDTFTKP2, genDTFTKP3}},
	{id: "sigctrl.tr.dft", label: "Transformada discreta de Fourier e convolução circular", kps: [3]kpFunc{genDFTKP1, genDFTKP2, genDFTKP3}},
	{id: "sigctrl.tr.fft", label: "Complexidade da transformada rápida de Fourier de Cooley-Tukey", kps: [3]kpFunc{genFFTKP1, genFFTKP2, genFFTKP3}},
	{id: "sigctrl.tr.parseval_energy", label: "Conservação de energia de Parseval e Plancherel", kps: [3]kpFunc{genParsevalKP1, genParsevalKP2, genParsevalKP3}},
	{id: "sigctrl.tr.laplace_roc", label: "Transformada de Laplace bilateral e regiões de convergência", kps: [3]kpFunc{genLaplaceROCKP1, genLaplaceROCKP2, genLaplaceROCKP3}},
	{id: "sigctrl.tr.z_transform", label: "Transformada Z e regiões de convergência discretas", kps: [3]kpFunc{genZTransformKP1, genZTransformKP2, genZTransformKP3}},
	{id: "sigctrl.tr.inverse_z", label: "Transformada Z inversa via frações parciais e resíduos", kps: [3]kpFunc{genInverseZKP1, genInverseZKP2, genInverseZKP3}},
	{id: "sigctrl.tr.poles_zeros", label: "Polos, zeros e resposta em frequência geométrica", kps: [3]kpFunc{genPolesZerosKP1, genPolesZerosKP2, genPolesZerosKP3}},
	{id: "sigctrl.tr.allpass_minphase", label: "Sistemas de fase mínima e passa-tudo", kps: [3]kpFunc{genAllpassMinphaseKP1, genAllpassMinphaseKP2, genAllpassMinphaseKP3}},

	// Subdomain 3: sigctrl.sampling_filters
	{id: "sigctrl.sf.nyquist_shannon", label: "Teorema de amostragem de Nyquist-Shannon", kps: [3]kpFunc{genNyquistKP1, genNyquistKP2, genNyquistKP3}},
	{id: "sigctrl.sf.aliasing", label: "Aliasing espectral e filtros anti-aliasing", kps: [3]kpFunc{genAliasingKP1, genAliasingKP2, genAliasingKP3}},
	{id: "sigctrl.sf.windowing_leakage", label: "Janelamento finito e vazamento espectral", kps: [3]kpFunc{genWindowingKP1, genWindowingKP2, genWindowingKP3}},
	{id: "sigctrl.sf.fir_design", label: "Filtros digitais FIR de fase linear", kps: [3]kpFunc{genFIRKP1, genFIRKP2, genFIRKP3}},
	{id: "sigctrl.sf.iir_design", label: "Filtros IIR: Butterworth, Chebyshev e transformação bilinear", kps: [3]kpFunc{genIIRKP1, genIIRKP2, genIIRKP3}},
	{id: "sigctrl.sf.psd_wiener_khinchin", label: "Autocorrelação e densidade espectral de potência de Wiener-Khinchin", kps: [3]kpFunc{genPSDKP1, genPSDKP2, genPSDKP3}},
	{id: "sigctrl.sf.wiener_filter", label: "Filtragem ótima de Wiener para sinais ruidosos", kps: [3]kpFunc{genWienerKP1, genWienerKP2, genWienerKP3}},
	{id: "sigctrl.sf.stft_spectrogram", label: "Transformada de Fourier de tempo curto e resolução tempo-frequência", kps: [3]kpFunc{genSTFTKP1, genSTFTKP2, genSTFTKP3}},
	{id: "sigctrl.sf.wavelets", label: "Bancos de filtros wavelet de Haar e multirresolução", kps: [3]kpFunc{genWaveletsKP1, genWaveletsKP2, genWaveletsKP3}},
	{id: "sigctrl.sf.multirate", label: "Decimação, interpolação e reamostragem polifásica", kps: [3]kpFunc{genMultirateKP1, genMultirateKP2, genMultirateKP3}},

	// Subdomain 4: sigctrl.classical_control
	{id: "sigctrl.cc.feedback_sensitivity", label: "Realimentação em malha fechada, sensibilidade e rejeição de distúrbios", kps: [3]kpFunc{genFeedbackSensitivityKP1, genFeedbackSensitivityKP2, genFeedbackSensitivityKP3}},
	{id: "sigctrl.cc.steady_state_error", label: "Tipo de sistema e erros de rastreamento em regime permanente", kps: [3]kpFunc{genSteadyStateErrorKP1, genSteadyStateErrorKP2, genSteadyStateErrorKP3}},
	{id: "sigctrl.cc.routh_hurwitz", label: "Critério algébrico de estabilidade de Routh-Hurwitz", kps: [3]kpFunc{genRouthHurwitzKP1, genRouthHurwitzKP2, genRouthHurwitzKP3}},
	{id: "sigctrl.cc.root_locus", label: "Regras e assíntotas do lugar das raízes de Evans", kps: [3]kpFunc{genRootLocusKP1, genRootLocusKP2, genRootLocusKP3}},
	{id: "sigctrl.cc.bode_plots", label: "Assíntotas de magnitude e fase de Bode", kps: [3]kpFunc{genBodePlotsKP1, genBodePlotsKP2, genBodePlotsKP3}},
	{id: "sigctrl.cc.nyquist_stability", label: "Princípio do argumento e critério de estabilidade de Nyquist", kps: [3]kpFunc{genNyquistStabilityKP1, genNyquistStabilityKP2, genNyquistStabilityKP3}},
	{id: "sigctrl.cc.gain_phase_margins", label: "Margem de ganho, margem de fase e robustez", kps: [3]kpFunc{genGainPhaseMarginsKP1, genGainPhaseMarginsKP2, genGainPhaseMarginsKP3}},
	{id: "sigctrl.cc.lead_lag", label: "Compensadores de avanço e atraso no domínio da frequência", kps: [3]kpFunc{genLeadLagKP1, genLeadLagKP2, genLeadLagKP3}},
	{id: "sigctrl.cc.pid_control", label: "Arquitetura de controle PID e compromissos de sintonia", kps: [3]kpFunc{genPIDKP1, genPIDKP2, genPIDKP3}},
	{id: "sigctrl.cc.delay_nonmin", label: "Atrasos de tempo e limitações de zeros no semiplano direito", kps: [3]kpFunc{genDelayNonminKP1, genDelayNonminKP2, genDelayNonminKP3}},

	// Subdomain 5: sigctrl.state_space
	{id: "sigctrl.ss.realizations", label: "Modelos em espaço de estados e resposta pela exponencial matricial", kps: [3]kpFunc{genRealizationsKP1, genRealizationsKP2, genRealizationsKP3}},
	{id: "sigctrl.ss.similarity_canonical", label: "Transformações de similaridade e formas canônicas controláveis", kps: [3]kpFunc{genSimilarityKP1, genSimilarityKP2, genSimilarityKP3}},
	{id: "sigctrl.ss.controllability", label: "Teste de posto de controlabilidade de Kalman e gramiano", kps: [3]kpFunc{genControllabilityKP1, genControllabilityKP2, genControllabilityKP3}},
	{id: "sigctrl.ss.observability", label: "Teste de posto de observabilidade e dualidade", kps: [3]kpFunc{genObservabilityKP1, genObservabilityKP2, genObservabilityKP3}},
	{id: "sigctrl.ss.kalman_decomp", label: "Realizações mínimas e decomposição de Kalman", kps: [3]kpFunc{genKalmanDecompKP1, genKalmanDecompKP2, genKalmanDecompKP3}},
	{id: "sigctrl.ss.pole_placement", label: "Realimentação de estados e alocação de polos de Ackermann", kps: [3]kpFunc{genPolePlacementKP1, genPolePlacementKP2, genPolePlacementKP3}},
	{id: "sigctrl.ss.luenberger_observer", label: "Observadores de estado de Luenberger e erro de estimação", kps: [3]kpFunc{genLuenbergerKP1, genLuenbergerKP2, genLuenbergerKP3}},
	{id: "sigctrl.ss.separation_principle", label: "Realimentação de saída e o princípio da separação", kps: [3]kpFunc{genSeparationKP1, genSeparationKP2, genSeparationKP3}},
	{id: "sigctrl.ss.lyapunov_control", label: "Equações matriciais de Lyapunov para estabilidade de controle linear", kps: [3]kpFunc{genLyapunovKP1, genLyapunovKP2, genLyapunovKP3}},
	{id: "sigctrl.ss.kalman_hinf", label: "Filtragem de Kalman-Bucy, LQG e robustez H-infinito", kps: [3]kpFunc{genKalmanHinfKP1, genKalmanHinfKP2, genKalmanHinfKP3}},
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
