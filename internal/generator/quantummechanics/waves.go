package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func wavesConcepts() []qmGen {
	return []qmGen{
		{id: "qm.wave.traveling_waves", label: "Ondas viajantes e a equação de onda linear", gen: genTravelingWaves},
		{id: "qm.wave.standing_waves", label: "Ondas estacionárias e harmônicos de contorno", gen: genStandingWaves},
		{id: "qm.wave.superposition_beats", label: "Superposição de ondas e frequências de batimento", gen: genSuperpositionBeats},
		{id: "qm.wave.doppler_effect", label: "Desvios Doppler acústico e relativístico", gen: genDopplerEffect},
		{id: "qm.wave.phase_group_velocity", label: "Relações de dispersão, velocidade de fase e velocidade de grupo", gen: genPhaseGroupVelocity},
		{id: "qm.wave.geometric_optics", label: "Princípio de Fermat, espelhos e lentes delgadas", gen: genGeometricOptics},
		{id: "qm.wave.double_slit", label: "Coerência e interferência de dupla fenda de Young", gen: genDoubleSlit},
		{id: "qm.wave.thin_films", label: "Interferência em filmes finos e deslocamentos de fase", gen: genThinFilms},
		{id: "qm.wave.fraunhofer_diffraction", label: "Difração de Fraunhofer por fenda simples e rede de difração", gen: genFraunhoferDiffraction},
		{id: "qm.wave.rayleigh_resolution", label: "Aberturas circulares e o critério de resolução de Rayleigh", gen: genRayleighResolution},
	}
}

func genTravelingWaves(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 20)
		omega := randRange(100, 5000)
		v := float64(omega) / float64(k)
		ans := fmt2(v)
		return makeProblem("wave_travel_phase", kp,
			fmt.Sprintf(`Uma onda viajante senoidal em um meio linear tem a forma $y(x,t) = A\cos(kx - \omega t + \phi)$ com número de onda $k = %d\,\text{rad/m}$ e frequência angular $\omega = %d\,\text{rad/s}$. Calcule a velocidade de fase $v = \omega/k$ em m/s. Arredonde para 2 casas decimais.`, k, omega),
			ans,
			fmt.Sprintf(`Para a fase $kx - \omega t$, um ponto de fase constante satisfaz $dx/dt = \omega/k$. Substituindo $k = %d\,\text{rad/m}$ e $\omega = %d\,\text{rad/s}$, obtém-se $v = %d/%d = %s$ m/s.`, k, omega, omega, k, ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "a onda se propaga no sentido +x quando a fase é kx - omega t",
				coordinates:    "x cartesiano 1D com deslocamento transversal y",
				modelValidity:  "onda linear não dispersiva com k e omega reais constantes",
				limitingCase:   "v escala como omega com k fixo e como 1/k com omega fixo",
			},
			map[string]string{"k_radm": strconv.Itoa(k), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		tension := randRange(10, 500)
		mu := randRange(1, 50)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		ans := fmt2(v)
		return makeProblem("wave_travel_string", kp,
			fmt.Sprintf(`Uma corda esticada transporta ondas transversais sob tensão $T = %d\,\text{N}$ e tem densidade linear de massa $\mu = %d\,\text{g/m}$. Calcule a velocidade de fase $v = \sqrt{T/\mu}$ em m/s. Arredonde para 2 casas decimais.`, tension, mu),
			ans,
			fmt.Sprintf(`Converta $\mu = %d\,\text{g/m}$ para %s kg/m. Então $v = \sqrt{%d/%s} = %s$ m/s.`, mu, fmt2(float64(mu)*1e-3), tension, fmt2(float64(mu)*1e-3), ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "módulo da velocidade independente do sentido de propagação ao longo da corda",
				coordinates:    "coordenada 1D x da corda com deslocamento transversal y",
				modelValidity:  "ondas transversais de pequena amplitude em uma corda flexível uniforme",
				limitingCase:   "v -> 0 quando T -> 0; aumenta sem limite quando mu -> 0",
			},
			map[string]string{"T_N": strconv.Itoa(tension), "mu_gm": strconv.Itoa(mu)},
		)
	default:
		mu := randRange(1, 30)
		tension := randRange(20, 300)
		omega := randRange(10, 150)
		amp := randRange(1, 15)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		power := 0.5 * (float64(mu) * 1e-3) * v * float64(omega*omega) * math.Pow(float64(amp)/100.0, 2)
		ans := fmt2(power)
		return makeProblem("wave_travel_power", kp,
			fmt.Sprintf(`Uma corda esticada tem densidade linear de massa $\mu = %d\,\text{g/m}$, tensão $T = %d\,\text{N}$ e transporta uma onda harmônica de frequência angular $\omega = %d\,\text{rad/s}$ e amplitude $A = %d\,\text{cm}$. Calcule a potência média transmitida ao longo da corda em watts. Arredonde para 2 casas decimais.`, mu, tension, omega, amp),
			ans,
			fmt.Sprintf(`A velocidade na corda é $v = \sqrt{T/\mu} = %s$ m/s. A potência média é $P = \frac{1}{2}\mu v \omega^2 A^2 = %s$ W para $A = %s$ m.`, fmt2(v), ans, fmt2(float64(amp)/100.0)),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "potência positiva transportada no sentido de propagação da onda viajante",
				coordinates:    "coordenada 1D x da corda com deslocamento transversal y",
				modelValidity:  "onda viajante harmônica de pequena amplitude em uma corda uniforme",
				limitingCase:   "P -> 0 quando a amplitude ou a frequência tende a zero; P escala como omega^2 A^2",
			},
			map[string]string{"mu_gm": strconv.Itoa(mu), "T_N": strconv.Itoa(tension), "omega_rads": strconv.Itoa(omega), "A_cm": strconv.Itoa(amp)},
		)
	}
}

func genStandingWaves(kp int) generator.Problem {
	switch kp {
	case 1:
		amp := randRange(1, 30)
		omega := randRange(10, 200)
		vmax := 2.0 * (float64(amp) / 100.0) * float64(omega)
		ans := fmt2(vmax)
		return makeProblem("standing_antinode_speed", kp,
			fmt.Sprintf(`Uma onda estacionária em uma corda tem a forma $y(x,t) = 2A\sin(kx)\cos(\omega t)$ com $A = %d\,\text{cm}$ e frequência angular $\omega = %d\,\text{rad/s}$. Calcule a velocidade transversal máxima em um antinó em m/s. Arredonde para 2 casas decimais.`, amp, omega),
			ans,
			fmt.Sprintf(`Em um antinó $\sin(kx) = \pm 1$, então a amplitude da onda estacionária ali é $2A = %s$ m. Sua velocidade transversal é $\partial y/\partial t = -2A\omega\sin(\omega t)$, cujo módulo atinge o máximo em $2A\omega = %s$ m/s.`, fmt2(2*float64(amp)/100.0), ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "módulo da velocidade em um antinó; a velocidade instantânea alterna de sinal com cos(omega t)",
				coordinates:    "coordenada 1D x da corda com nós fixos no espaço",
				modelValidity:  "onda estacionária de pequena amplitude formada por ondas iguais contrapropagantes",
				limitingCase:   "v_max -> 0 quando omega -> 0; os nós têm velocidade transversal nula",
			},
			map[string]string{"A_cm": strconv.Itoa(amp), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		n := randRange(1, 8)
		lengthCm := randRange(20, 200)
		tension := randRange(20, 300)
		mu := randRange(1, 30)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		freq := float64(n) * v / (2.0 * float64(lengthCm) / 100.0)
		ans := fmt2(freq)
		return makeProblem("standing_string_freq", kp,
			fmt.Sprintf(`Uma corda de comprimento $L = %d\,\text{cm}$ está fixa nas duas extremidades, tem densidade linear de massa $\mu = %d\,\text{g/m}$ e está sob tensão $T = %d\,\text{N}$. Calcule a frequência de seu harmônico $n = %d$ em Hz. Arredonde para 2 casas decimais.`, lengthCm, mu, tension, n),
			ans,
			fmt.Sprintf(`A velocidade da onda é $v = \sqrt{T/\mu} = %s$ m/s. Extremidades fixas exigem $\lambda_n = 2L/n$, então $f_n = nv/(2L) = %d(%s)/(2 \times %s) = %s$ Hz.`, fmt2(v), n, fmt2(v), fmt2(float64(lengthCm)/100.0), ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "frequência harmônica positiva para condições de contorno de extremidades fixas",
				coordinates:    "corda 1D de comprimento L com extremidades fixas em x = 0 e x = L",
				modelValidity:  "corda flexível ideal com extremidades fixas e tensão uniforme",
				limitingCase:   "f_n proporcional a n; fundamental f_1 = v/(2L)",
			},
			map[string]string{"n": strconv.Itoa(n), "L_cm": strconv.Itoa(lengthCm), "T_N": strconv.Itoa(tension), "mu_gm": strconv.Itoa(mu)},
		)
	default:
		m := randRange(1, 5)
		v := randRange(300, 500)
		lengthCm := randRange(20, 200)
		freq := float64(2*m-1) * float64(v) / (4.0 * float64(lengthCm) / 100.0)
		ans := fmt2(freq)
		return makeProblem("standing_pipe_freq", kp,
			fmt.Sprintf(`Um tubo acústico de comprimento $L = %d\,\text{cm}$ é fechado em uma extremidade e aberto na outra. O som se propaga a $v = %d\,\text{m/s}$. Calcule a frequência de ressonância $m = %d$ em Hz. Arredonde para 2 casas decimais.`, lengthCm, v, m),
			ans,
			fmt.Sprintf(`Um tubo fechado-aberto suporta ressonâncias de quarto de comprimento de onda ímpares com $\lambda_m = 4L/(2m-1)$. Portanto $f_m = (2m-1)v/(4L) = %d(%d)/(4 \times %s) = %s$ Hz.`, 2*m-1, v, fmt2(float64(lengthCm)/100.0), ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "frequência positiva para harmônicos ímpares 1, 3, 5, ... em um tubo fechado-aberto",
				coordinates:    "eixo do tubo 1D com nó de deslocamento rígido na extremidade fechada",
				modelValidity:  "onda acústica plana sem perdas em um tubo ideal de pequena seção transversal",
				limitingCase:   "as frequências são múltiplos ímpares da fundamental v/(4L)",
			},
			map[string]string{"m": strconv.Itoa(m), "v_ms": strconv.Itoa(v), "L_cm": strconv.Itoa(lengthCm)},
		)
	}
}

func genSuperpositionBeats(kp int) generator.Problem {
	switch kp {
	case 1:
		a1 := randRange(1, 20)
		a2 := randRange(1, 20)
		phi := randRange(10, 350)
		res := math.Sqrt(float64(a1*a1+a2*a2) + 2*float64(a1*a2)*math.Cos(deg2rad(float64(phi))))
		ans := fmt2(res)
		return makeProblem("beats_phasor", kp,
			fmt.Sprintf(`Duas oscilações coerentes de mesma frequência têm amplitudes $A_1 = %d\,\text{cm}$ e $A_2 = %d\,\text{cm}$ e uma diferença de fase $\Delta\phi = %d^\circ$. Calcule a amplitude resultante em cm. Arredonde para 2 casas decimais.`, a1, a2, phi),
			ans,
			fmt.Sprintf(`A soma fasorial dá $A_{\text{res}} = \sqrt{A_1^2 + A_2^2 + 2A_1A_2\cos\Delta\phi}$. Substituindo, obtém-se $\sqrt{%d + %d + 2(%d)(%d)\cos %d^\circ} = %s$ cm.`, a1*a1, a2*a2, a1, a2, phi, ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "amplitude resultante positiva; diferença de fase medida módulo 2pi",
				coordinates:    "plano fasorial com ângulo relativo delta phi",
				modelValidity:  "superposição de duas ondas lineares coerentes de frequência idêntica",
				limitingCase:   "A_res = A1 + A2 em delta phi = 0 e |A1 - A2| em delta phi = pi",
			},
			map[string]string{"A1_cm": strconv.Itoa(a1), "A2_cm": strconv.Itoa(a2), "dphi_deg": strconv.Itoa(phi)},
		)
	case 2:
		f1 := randRange(200, 1000)
		f2 := randRange(200, 1000)
		for f1 == f2 {
			f2 = randRange(200, 1000)
		}
		beat := f1 - f2
		if beat < 0 {
			beat = -beat
		}
		ans := strconv.Itoa(beat)
		return makeProblem("beats_beat_freq", kp,
			fmt.Sprintf(`Dois tons acústicos de frequências $f_1 = %d\,\text{Hz}$ e $f_2 = %d\,\text{Hz}$ soam juntos no mesmo local. Calcule a frequência de batimento em Hz. Insira um número inteiro.`, f1, f2),
			ans,
			fmt.Sprintf(`A frequência de batimento é o módulo da diferença: $f_{\text{beat}} = |f_1 - f_2| = |%d - %d| = %s$ Hz. A frequência portadora é a média entre elas.`, f1, f2, ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "frequência de batimento positiva igual ao módulo da diferença de frequências",
				coordinates:    "ponto de observação único onde ambas as ondas se superpõem",
				modelValidity:  "superposição acústica linear de dois tons puros com amplitudes comparáveis",
				limitingCase:   "a frequência de batimento tende a zero quando f1 tende a f2",
			},
			map[string]string{"f1_Hz": strconv.Itoa(f1), "f2_Hz": strconv.Itoa(f2)},
		)
	default:
		drMm := randRange(1, 50)
		lambdaMm := randRange(2, 50)
		raw := 360.0 * float64(drMm) / float64(lambdaMm)
		phase := math.Mod(raw, 360.0)
		if phase < 0 {
			phase += 360.0
		}
		ans := fmt2(phase)
		return makeProblem("beats_phase", kp,
			fmt.Sprintf(`Duas ondas coerentes de comprimento de onda $\lambda = %d\,\text{mm}$ chegam a um detector com uma diferença de caminho geométrico $\Delta r = %d\,\text{mm}$. Calcule a diferença de fase em graus reduzida a $[0^\circ, 360^\circ)$. Arredonde para 2 casas decimais.`, lambdaMm, drMm),
			ans,
			fmt.Sprintf(`A diferença de fase é $\Delta\phi = 2\pi\Delta r/\lambda$. Em graus, isso é $360^\circ(%d)/(%d) = %s^\circ$ após redução módulo $360^\circ$.`, drMm, lambdaMm, ans),
			physicsMeta{
				unit: "deg", dimension: "1 (ângulo)",
				signConvention: "fase avançada pelo caminho mais longo, reduzida módulo 360 graus",
				coordinates:    "dois caminhos de fonte que se encontram em um detector comum",
				modelValidity:  "ondas coerentes monocromáticas em um meio uniforme",
				limitingCase:   "delta phi = 0 para delta r = 0 e múltiplos de lambda; 180 graus em comprimentos de onda semi-inteiros",
			},
			map[string]string{"dr_mm": strconv.Itoa(drMm), "lambda_mm": strconv.Itoa(lambdaMm)},
		)
	}
}

func genDopplerEffect(kp int) generator.Problem {
	switch kp {
	case 1:
		fs := randRange(200, 2000)
		v := randRange(330, 360)
		vs := randRange(5, 120)
		for float64(vs) >= 0.8*float64(v) {
			vs = randRange(5, 120)
		}
		fo := float64(fs) * float64(v) / (float64(v) - float64(vs))
		ans := fmt2(fo)
		return makeProblem("doppler_acoustic", kp,
			fmt.Sprintf(`Um observador estacionário ouve som no ar movendo-se a $v = %d\,\text{m/s}$ de uma fonte que emite a $f_s = %d\,\text{Hz}$. A fonte se aproxima do observador a $v_s = %d\,\text{m/s}$ com o meio em repouso. Calcule a frequência observada em Hz. Arredonde para 2 casas decimais.`, v, fs, vs),
			ans,
			fmt.Sprintf(`Para uma fonte que se aproxima, a frequência observada é $f_o = f_s v/(v - v_s) = (%d)(%d)/(%d - %d) = %s$ Hz. O comprimento de onda à frente da fonte é comprimido.`, fs, v, v, vs, ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "velocidade positiva da fonte em direção ao observador aumenta a frequência observada",
				coordinates:    "linha 1D da fonte ao observador no referencial de repouso do ar",
				modelValidity:  "efeito Doppler acústico clássico com movimento subsônico da fonte",
				limitingCase:   "f_o tende a f_s quando v_s -> 0; diverge quando v_s tende a v",
			},
			map[string]string{"f_s_Hz": strconv.Itoa(fs), "v_ms": strconv.Itoa(v), "v_s_ms": strconv.Itoa(vs)},
		)
	case 2:
		fs := randRange(100, 2000)
		beta := fmtDec(randRange(20, 80), 2)
		b, _ := strconv.ParseFloat(beta, 64)
		fo := float64(fs) * math.Sqrt((1.0-b)/(1.0+b))
		ans := fmt2(fo)
		return makeProblem("doppler_rel", kp,
			fmt.Sprintf(`Uma fonte distante emite luz a $f_s = %d\,\text{MHz}$ em seu referencial de repouso e se afasta de um observador a uma velocidade $v = %s c$. Calcule a frequência observada em MHz. Arredonde para 2 casas decimais.`, fs, beta),
			ans,
			fmt.Sprintf(`O deslocamento relativístico longitudinal de afastamento é $f_o = f_s\sqrt{(1-\beta)/(1+\beta)}$ com $\beta = %s$. Isso dá $%d\sqrt{(1-%s)/(1+%s)} = %s$ MHz.`, beta, fs, beta, beta, ans),
			physicsMeta{
				unit: "MHz", dimension: "T^-1",
				signConvention: "o afastamento (beta > 0) desloca a frequência para o vermelho; a aproximação deslocaria para o azul",
				coordinates:    "fonte e observador colineares em movimento relativo ao longo da linha de visada",
				modelValidity:  "efeito Doppler da relatividade restrita no espaço-tempo plano",
				limitingCase:   "f_o tende a 0 quando beta tende a 1; f_o tende a f_s quando beta tende a 0",
			},
			map[string]string{"f_s_MHz": strconv.Itoa(fs), "beta": beta},
		)
	default:
		fs := randRange(100, 1000)
		beta := fmtDec(randRange(20, 80), 2)
		b, _ := strconv.ParseFloat(beta, 64)
		fo := float64(fs) * math.Sqrt(1.0-b*b)
		ans := fmt2(fo)
		return makeProblem("doppler_transverse", kp,
			fmt.Sprintf(`Uma fonte emite radiação a $f_s = %d\,\text{THz}$ em seu referencial de repouso. Um observador mede a frequência enquanto se move transversalmente à linha de visada a uma velocidade $v = %s c$. Calcule a frequência observada em THz. Arredonde para 2 casas decimais.`, fs, beta),
			ans,
			fmt.Sprintf(`O movimento transversal produz apenas o desvio para o vermelho por dilatação do tempo $f_o = f_s\sqrt{1-\beta^2} = %d\sqrt{1-(%s)^2} = %s$ THz.`, fs, beta, ans),
			physicsMeta{
				unit: "THz", dimension: "T^-1",
				signConvention: "o efeito Doppler transversal é sempre um desvio para o vermelho; a frequência diminui com beta",
				coordinates:    "velocidade do observador perpendicular à linha de propagação do fóton",
				modelValidity:  "efeito Doppler transversal relativístico especial com dilatação do tempo",
				limitingCase:   "f_o tende a f_s quando beta -> 0; f_o -> 0 quando beta -> 1",
			},
			map[string]string{"f_s_THz": strconv.Itoa(fs), "beta": beta},
		)
	}
}

func genPhaseGroupVelocity(kp int) generator.Problem {
	switch kp {
	case 1:
		alpha := randRange(2, 15)
		k := randRange(1, 12)
		p := randRange(2, 4)
		omega := alpha * intPow(k, p)
		ans := strconv.Itoa(omega)
		return makeProblem("pg_disp_omega", kp,
			fmt.Sprintf(`Um meio tem a relação de dispersão de lei de potência $\omega(k) = A k^p$ com amplitude $A = %d$ em unidades SI consistentes, número de onda $k = %d\,\text{rad/m}$ e expoente $p = %d$. Calcule a frequência angular $\omega$ em rad/s. Insira um número inteiro.`, alpha, k, p),
			ans,
			fmt.Sprintf(`Substitua diretamente: $\omega = %d \times %d^%d = %s$ rad/s. A dispersão é não linear porque $p \neq 1$, então as velocidades de fase e de grupo diferem.`, alpha, k, p, ans),
			physicsMeta{
				unit: "rad/s", dimension: "L^(p-1) T^-1",
				signConvention: "frequência angular positiva para k positivo e A positivo",
				coordinates:    "coordenada de propagação 1D com número de onda real k > 0",
				modelValidity:  "relação de dispersão de lei de potência com p > 1 descrevendo um meio dispersivo",
				limitingCase:   "p = 1 dá uma relação linear não dispersiva; p > 1 dá omega(k) curvada",
			},
			map[string]string{"A": strconv.Itoa(alpha), "k_radm": strconv.Itoa(k), "p": strconv.Itoa(p)},
		)
	case 2:
		wc := randRange(1, 20)
		k := randRange(1, 15)
		wcSI := float64(wc) * 1e9
		omega := math.Sqrt(wcSI*wcSI + constC*constC*float64(k*k))
		vg := constC * constC * float64(k) / omega
		ans := fmt2(vg / 1e8)
		return makeProblem("pg_group_velocity", kp,
			fmt.Sprintf(`Um modo de guia de onda tem a relação de dispersão $\omega(k) = \sqrt{\omega_c^2 + c^2 k^2}$ com frequência de corte $\omega_c = %d \times 10^9\,\text{rad/s}$ e $k = %d\,\text{rad/m}$. Calcule a velocidade de grupo $v_g = d\omega/dk$ em unidades de $10^8\,\text{m/s}$. Arredonde para 2 casas decimais.`, wc, k),
			ans,
			fmt.Sprintf(`Derivando, obtém-se $v_g = c^2 k/\sqrt{\omega_c^2 + c^2 k^2}$. Com $\omega_c = %d \times 10^9\,\text{rad/s}$ e $k = %d\,\text{rad/m}$, $v_g = %s \times 10^8$ m/s.`, wc, k, ans),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "velocidade de grupo positiva ao longo da direção de propagação para k > 0",
				coordinates:    "eixo 1D do guia de onda com parâmetro de corte transversal omega_c",
				modelValidity:  "guia de onda sem perdas ou dispersão de plasma acima do corte",
				limitingCase:   "v_g -> 0 no corte omega = omega_c; v_g -> c para omega >> omega_c",
			},
			map[string]string{"omega_c_1e9": strconv.Itoa(wc), "k_radm": strconv.Itoa(k)},
		)
	default:
		n0 := fmtDec(randRange(140, 180), 2)
		b := fmtDec(randRange(1, 9), 2)
		lambda := fmtDec(randRange(40, 150), 2)
		n0f, _ := strconv.ParseFloat(n0, 64)
		bf, _ := strconv.ParseFloat(b, 64)
		lf, _ := strconv.ParseFloat(lambda, 64)
		ng := n0f + 3.0*bf/(lf*lf)
		ans := fmt2(ng)
		return makeProblem("pg_group_index", kp,
			fmt.Sprintf(`Um meio transparente tem índice de refração $n(\lambda) = n_0 + B/\lambda^2$ com $n_0 = %s$, $B = %s\,\mu\text{m}^2$ e comprimento de onda $\lambda = %s\,\mu\text{m}$ no vácuo. Calcule o índice de grupo $n_g = n - \lambda\,dn/d\lambda$. Arredonde para 2 casas decimais.`, n0, b, lambda),
			ans,
			fmt.Sprintf(`Aqui $dn/d\lambda = -2B/\lambda^3$, então $n_g = n_0 + 3B/\lambda^2 = %s + 3(%s)/(%s)^2 = %s$.`, n0, b, lambda, ans),
			physicsMeta{
				unit: "1 (adimensional)", dimension: "1",
				signConvention: "dispersão normal com B > 0 dá n_g > n; índice de grupo positivo",
				coordinates:    "comprimento de onda no vácuo lambda como variável espectral independente",
				modelValidity:  "meio óptico transparente longe de ressonâncias de absorção",
				limitingCase:   "n_g tende a n_0 quando lambda -> infinito; n_g = n quando dn/dlambda = 0",
			},
			map[string]string{"n0": n0, "B_um2": b, "lambda_um": lambda},
		)
	}
}

func genGeometricOptics(kp int) generator.Problem {
	switch kp {
	case 1:
		n1 := fmtDec(randRange(150, 200), 2)
		n2 := fmtDec(randRange(100, 145), 2)
		n1f, _ := strconv.ParseFloat(n1, 64)
		n2f, _ := strconv.ParseFloat(n2, 64)
		for n1f <= n2f {
			n1 = fmtDec(randRange(150, 200), 2)
			n1f, _ = strconv.ParseFloat(n1, 64)
		}
		theta := rad2deg(math.Asin(n2f / n1f))
		ans := fmt2(theta)
		return makeProblem("go_snell_critical", kp,
			fmt.Sprintf(`A luz viaja de um meio de índice de refração $n_1 = %s$ para um meio de índice de refração $n_2 = %s$. Calcule o ângulo crítico para reflexão interna total em graus. Arredonde para 2 casas decimais.`, n1, n2),
			ans,
			fmt.Sprintf(`A reflexão interna total começa quando o ângulo refratado atinge $90^\circ$, então $\sin\theta_c = n_2/n_1 = %s/%s$. Assim $\theta_c = \arcsin(%s) = %s^\circ$.`, n2, n1, fmt2(n2f/n1f), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (ângulo)",
				signConvention: "ângulo crítico medido a partir da normal no meio de maior índice",
				coordinates:    "interface dielétrica plana com raios incidente e transmitido em um plano",
				modelValidity:  "óptica geométrica com n1 > n2 e meios isotrópicos sem perdas",
				limitingCase:   "theta_c = 90 graus quando n1 = n2; theta_c -> 0 quando n2/n1 -> 0",
			},
			map[string]string{"n1": n1, "n2": n2},
		)
	case 2:
		f := randRange(5, 60)
		so := randRange(10, 200)
		for so == f {
			so = randRange(10, 200)
		}
		si := float64(f*so) / float64(so-f)
		ans := fmt2(si)
		return makeProblem("go_lens_image", kp,
			fmt.Sprintf(`Uma lente convergente delgada tem distância focal $f = %d\,\text{cm}$. Um objeto está sobre o eixo principal a uma distância $s_o = %d\,\text{cm}$ da lente. Calcule a distância da imagem $s_i$ em cm usando a convenção de sinais gaussiana $1/s_o + 1/s_i = 1/f$. Arredonde para 2 casas decimais.`, f, so),
			ans,
			fmt.Sprintf(`Resolva $1/s_i = 1/f - 1/s_o$ para obter $s_i = fs_o/(s_o - f) = (%d)(%d)/(%d - %d) = %s$ cm.`, f, so, so, f, ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "distância do objeto real positiva e distância da imagem real positiva para uma lente convergente",
				coordinates:    "eixo principal paraxial com distâncias medidas a partir do plano da lente",
				modelValidity:  "lente delgada paraxial no ar com pequenos ângulos de abertura",
				limitingCase:   "s_i -> f quando s_o -> infinito; a imagem se move para o infinito quando s_o -> f",
			},
			map[string]string{"f_cm": strconv.Itoa(f), "so_cm": strconv.Itoa(so)},
		)
	default:
		f1 := randRange(10, 100)
		f2 := randRange(10, 100)
		power := 100.0/float64(f1) + 100.0/float64(f2)
		ans := fmt2(power)
		return makeProblem("go_power", kp,
			fmt.Sprintf(`Duas lentes delgadas em contato no ar têm distâncias focais $f_1 = %d\,\text{cm}$ e $f_2 = %d\,\text{cm}$. Calcule a potência óptica combinada em dioptrias usando $P = P_1 + P_2$. Arredonde para 2 casas decimais.`, f1, f2),
			ans,
			fmt.Sprintf(`Converta cada distância focal para metros e some as potências dióptricas: $P = 100/%d + 100/%d = %s$ D. A distância focal equivalente é $100/P$ cm.`, f1, f2, ans),
			physicsMeta{
				unit: "dioptria (1/m)", dimension: "L^-1",
				signConvention: "potência positiva para lentes convergentes em contato",
				coordinates:    "eixo óptico comum com lentes delgadas de espessura desprezível em contato",
				modelValidity:  "lentes delgadas paraxiais no ar com separação nula",
				limitingCase:   "P = 0 se uma lente convergente e uma divergente tiverem potências iguais e opostas",
			},
			map[string]string{"f1_cm": strconv.Itoa(f1), "f2_cm": strconv.Itoa(f2)},
		)
	}
}

func genDoubleSlit(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(400, 700)
		lengthCm := randRange(50, 300)
		dMm := randRange(1, 5)
		dy := float64(lambda) * float64(lengthCm) / float64(dMm) * 1e-5
		ans := fmt2(dy)
		return makeProblem("ds_fringe", kp,
			fmt.Sprintf(`A fenda dupla de Young usa luz de comprimento de onda $\lambda = %d\,\text{nm}$ com separação entre fendas $d = %d\,\text{mm}$ e uma tela a uma distância $L = %d\,\text{cm}$. Calcule o espaçamento linear entre franjas $\Delta y = \lambda L/d$ em mm. Arredonde para 2 casas decimais.`, lambda, dMm, lengthCm),
			ans,
			fmt.Sprintf(`Use $\Delta y = \lambda L/d$ com $\lambda = %d \times 10^{-9}$ m, $L = %s$ m e $d = %s$ m. Isso dá $\Delta y = %s$ mm.`, lambda, fmt2(float64(lengthCm)/100.0), fmt2(float64(dMm)/1000.0), ans),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "franjas brilhantes adjacentes em uma tela no regime paraxial de pequenos ângulos",
				coordinates:    "coordenada y da tela perpendicular ao eixo óptico a uma distância L",
				modelValidity:  "iluminação monocromática por onda plana com d << L e pequenos ângulos",
				limitingCase:   "o espaçamento cresce linearmente com o comprimento de onda e a distância da tela; diminui conforme d cresce",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "L_cm": strconv.Itoa(lengthCm), "d_mm": strconv.Itoa(dMm)},
		)
	case 2:
		i0 := randRange(1, 20)
		dMm := randRange(1, 5)
		theta := fmtDec(randRange(50, 500), 2)
		lambda := randRange(400, 700)
		th, _ := strconv.ParseFloat(theta, 64)
		beta := math.Pi * float64(dMm) * 1e6 * math.Sin(deg2rad(th)) / float64(lambda)
		intensity := 4.0 * float64(i0) * math.Pow(math.Cos(beta), 2)
		ans := fmt2(intensity)
		return makeProblem("ds_intensity", kp,
			fmt.Sprintf(`Duas fendas idênticas contribuem cada uma com intensidade $I_0 = %d\,\text{mW/m}^2$ com separação $d = %d\,\text{mm}$ e comprimento de onda $\lambda = %d\,\text{nm}$. Em um pequeno ângulo $\theta = %s^\circ$ em relação ao eixo, calcule a intensidade total $I = 4I_0\cos^2(\pi d\sin\theta/\lambda)$ em miliwatts por metro quadrado. Arredonde para 2 casas decimais.`, i0, dMm, lambda, theta),
			ans,
			fmt.Sprintf(`O parâmetro de fase é $\beta = \pi d\sin\theta/\lambda = %s$ rad. Assim, $I = 4(%d)\cos^2(%s) = %s$ miliwatts por metro quadrado.`, fmt2(beta), i0, fmt2(beta), ans),
			physicsMeta{
				unit: "mW/m^2", dimension: "M T^-3",
				signConvention: "intensidade positiva; máximos construtivos em múltiplos inteiros de lambda",
				coordinates:    "coordenada angular teta no plano de campo distante das fendas",
				modelValidity:  "fendas monocromáticas coerentes de amplitudes iguais com largura de fenda desprezível",
				limitingCase:   "I = 4I0 na interferência construtiva e I = 0 na interferência destrutiva",
			},
			map[string]string{"I0_mWm2": strconv.Itoa(i0), "d_mm": strconv.Itoa(dMm), "theta_deg": theta, "lambda_nm": strconv.Itoa(lambda)},
		)
	default:
		lambda := randRange(450, 700)
		bandwidth := randRange(1, 40)
		lc := float64(lambda*lambda) / (float64(bandwidth) * 1000.0)
		ans := fmt2(lc)
		return makeProblem("ds_coherence", kp,
			fmt.Sprintf(`Uma fonte espectral tem comprimento de onda central $\lambda = %d\,\text{nm}$ e largura de banda espectral $\Delta\lambda = %d\,\text{nm}$. Calcule seu comprimento de coerência temporal $L_c = \lambda^2/\Delta\lambda$ em micrômetros. Arredonde para 2 casas decimais.`, lambda, bandwidth),
			ans,
			fmt.Sprintf(`Eleve ao quadrado o comprimento de onda central e divida pela largura de banda: $L_c = (%d)^2/(%d) = %s\,\mu\text{m}$, onde o resultado em nanômetros foi convertido para micrômetros.`, lambda, bandwidth, ans),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "comprimento de coerência positivo inversamente proporcional à largura de banda espectral",
				coordinates:    "coordenada de propagação longitudinal ao longo do caminho óptico",
				modelValidity:  "fonte quase monocromática com espectro retangular ou gaussiano estreito",
				limitingCase:   "L_c -> infinito quando a largura de banda -> 0; as franjas desaparecem além de L_c",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "dlambda_nm": strconv.Itoa(bandwidth)},
		)
	}
}

func genThinFilms(kp int) generator.Problem {
	switch kp {
	case 1:
		n1 := fmtDec(randRange(100, 180), 2)
		n2 := fmtDec(randRange(100, 180), 2)
		n3 := fmtDec(randRange(100, 180), 2)
		n1f, _ := strconv.ParseFloat(n1, 64)
		n2f, _ := strconv.ParseFloat(n2, 64)
		n3f, _ := strconv.ParseFloat(n3, 64)
		shifts := 0
		if n2f > n1f {
			shifts++
		}
		if n3f > n2f {
			shifts++
		}
		net := shifts % 2
		ans := strconv.Itoa(net)
		return makeProblem("tf_phase_count", kp,
			fmt.Sprintf(`Um filme fino de índice $n_2 = %s$ está entre meios de índices $n_1 = %s$ e $n_3 = %s$. Conte as inversões de fase por reflexão nas interfaces frontal e traseira e calcule a mudança de fase relativa líquida em incidência normal em unidades de $\pi$, reduzida módulo $2\pi$. Insira um número inteiro.`, n2, n1, n3),
			ans,
			fmt.Sprintf(`A reflexão adiciona um deslocamento de $\pi$ quando a luz incide de um índice menor para um maior. Aqui a interface frontal contribui com %d deslocamento e a interface traseira contribui com %d deslocamento, cuja paridade módulo 2 é %s.`, boolToInt(n2f > n1f), boolToInt(n3f > n2f), ans),
			physicsMeta{
				unit: "pi radianos", dimension: "1 (ângulo)",
				signConvention: "0 significa ondas refletidas em fase e 1 significa uma inversão líquida de pi",
				coordinates:    "incidência normal em um filme plano com ar ou meios dielétricos em ambos os lados",
				modelValidity:  "interfaces dielétricas isotrópicas não absorventes no espectro visível",
				limitingCase:   "um filme ultrafino com índices externos iguais tem deslocamento líquido de pi e aparece escuro na reflexão",
			},
			map[string]string{"n1": n1, "n2": n2, "n3": n3},
		)
	case 2:
		lambda := randRange(400, 700)
		n2 := fmtDec(randRange(120, 165), 2)
		n2f, _ := strconv.ParseFloat(n2, 64)
		tmin := float64(lambda) / (4.0 * n2f)
		ans := fmt2(tmin)
		return makeProblem("tf_quarter_wave", kp,
			fmt.Sprintf(`Um revestimento antirreflexo de quarto de onda com índice de refração $n_2 = %s$ é projetado para luz de incidência normal com comprimento de onda no vácuo $\lambda = %d\,\text{nm}$. Calcule a espessura mínima do filme em nm. Arredonde para 2 casas decimais.`, n2, lambda),
			ans,
			fmt.Sprintf(`Uma camada de quarto de onda satisfaz $n_2 t = \lambda/4$, então $t = \lambda/(4n_2) = %d/[4(%s)] = %s$ nm.`, lambda, n2, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "espessura óptica positiva com atraso de fase de quarto de onda no filme",
				coordinates:    "coordenada de espessura do filme normal às interfaces dielétricas planas",
				modelValidity:  "camada de quarto de onda não absorvente em incidência normal com casamento de índice ideal",
				limitingCase:   "a espessura diminui conforme o índice ou o comprimento de onda de projeto diminui; t -> 0 quando lambda -> 0",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "n2": n2},
		)
	default:
		lambda := randRange(400, 700)
		alpha := randRange(2, 50)
		dx := float64(lambda) / (2.0 * float64(alpha))
		ans := fmt2(dx)
		return makeProblem("tf_wedge", kp,
			fmt.Sprintf(`Um filme de ar em forma de cunha entre placas de vidro tem ângulo pequeno $\alpha = %d\,\text{mrad}$ e é iluminado em incidência normal com luz de comprimento de onda $\lambda = %d\,\text{nm}$. Calcule o espaçamento entre franjas $\Delta x = \lambda/(2\alpha)$ ao longo da cunha em micrômetros. Arredonde para 2 casas decimais.`, alpha, lambda),
			ans,
			fmt.Sprintf(`Franjas claras adjacentes diferem em espessura do filme de ar por $\lambda/2$, correspondendo a $\Delta x = \lambda/(2\alpha)$. Com $\alpha = %d \times 10^{-3}$ rad e $\lambda = %d$ nm, isso dá %s $\mu\text{m}$.`, alpha, lambda, ans),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "espaçamento positivo entre franjas ao longo da inclinação da cunha com iluminação normal",
				coordinates:    "coordenada lateral x ao longo da direção do ápice da cunha",
				modelValidity:  "ângulo de cunha pequeno com espessura do filme de ar variando lentamente e incidência normal",
				limitingCase:   "o espaçamento entre franjas diverge quando alpha -> 0 e diminui conforme o comprimento de onda encolhe",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "alpha_mrad": strconv.Itoa(alpha)},
		)
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func genFraunhoferDiffraction(kp int) generator.Problem {
	switch kp {
	case 1:
		m := randRange(1, 4)
		lambda := randRange(400, 700)
		lengthCm := randRange(50, 300)
		aUm := randRange(20, 200)
		y := float64(m) * float64(lambda) * float64(lengthCm) / float64(aUm) * 0.01
		ans := fmt2(y)
		return makeProblem("fd_single_min", kp,
			fmt.Sprintf(`Uma fenda simples de largura $a = %d\,\mu\text{m}$ é iluminada por luz de comprimento de onda $\lambda = %d\,\text{nm}$ e o padrão de difração é observado em uma tela a $L = %d\,\text{cm}$. Calcule a distância do eixo central até o mínimo escuro de ordem $m = %d$ em mm usando $y_m = m\lambda L/a$. Arredonde para 2 casas decimais.`, aUm, lambda, lengthCm, m),
			ans,
			fmt.Sprintf(`Para o mínimo de ordem $m = %d$, $a\sin\theta = m\lambda$. No regime de pequenos ângulos, $y_m = m\lambda L/a = %d(%d \times 10^{-9})(%s)/(%s) = %s$ mm.`, m, m, lambda, fmt2(float64(lengthCm)/100.0), fmt2(float64(aUm)*1e-6), ans),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "distância em um lado do máximo central medida a partir do eixo óptico",
				coordinates:    "coordenada y da tela no campo distante, transversal ao eixo da fenda",
				modelValidity:  "limite de Fraunhofer de pequenos ângulos L >> a^2/lambda com iluminação plana uniforme",
				limitingCase:   "os mínimos se afastam conforme o comprimento de onda ou a distância da tela aumenta e se aproximam conforme a fenda se alarga",
			},
			map[string]string{"m": strconv.Itoa(m), "lambda_nm": strconv.Itoa(lambda), "L_cm": strconv.Itoa(lengthCm), "a_um": strconv.Itoa(aUm)},
		)
	case 2:
		aUm := randRange(20, 200)
		theta := fmtDec(randRange(50, 500), 2)
		lambda := randRange(400, 700)
		th, _ := strconv.ParseFloat(theta, 64)
		beta := math.Pi * float64(aUm) * 1000.0 * math.Sin(deg2rad(th)) / float64(lambda)
		ratio := math.Pow(math.Sin(beta)/beta, 2)
		ans := fmt2(ratio * 100.0)
		return makeProblem("fd_single_intensity", kp,
			fmt.Sprintf(`Uma fenda simples de largura $a = %d\,\mu\text{m}$ é iluminada com luz de comprimento de onda $\lambda = %d\,\text{nm}$. No ângulo $\theta = %s^\circ$ em relação ao eixo central, calcule a intensidade de Fraunhofer relativa ao máximo central, $(\sin\beta/\beta)^2$, como porcentagem. Arredonde para 2 casas decimais.`, aUm, lambda, theta),
			ans,
			fmt.Sprintf(`Calcule $\beta = \pi a\sin\theta/\lambda = %s$ rad. Então a intensidade relativa é $(\sin\beta/\beta)^2 = %s$, que é %s por cento do pico central.`, fmt2(beta), fmt2(ratio), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "intensidade relativa não negativa normalizada pelo máximo central",
				coordinates:    "coordenada angular theta no plano de campo distante da fenda",
				modelValidity:  "fenda retangular simples uniformemente iluminada no regime de Fraunhofer",
				limitingCase:   "razão -> 1 quando theta -> 0 e se anula em beta = m pi",
			},
			map[string]string{"a_um": strconv.Itoa(aUm), "theta_deg": theta, "lambda_nm": strconv.Itoa(lambda)},
		)
	default:
		m := randRange(1, 4)
		N := randRange(200, 5000)
		lambda := randRange(400, 700)
		deltaPm := float64(lambda) * 1000.0 / float64(m*N)
		ans := fmt2(deltaPm)
		return makeProblem("fd_grating_res", kp,
			fmt.Sprintf(`Uma rede de difração com $N = %d$ fendas é usada na ordem $m = %d$ com comprimento de onda $\lambda = %d\,\text{nm}$. Calcule a separação mínima de comprimentos de onda resolvível $\Delta\lambda = \lambda/(mN)$ em pm. Arredonde para 2 casas decimais.`, N, m, lambda),
			ans,
			fmt.Sprintf(`O poder de resolução cromático é $R = mN = %d(%d)$. O limite de resolução é $\Delta\lambda = \lambda/R = %d\,\text{nm}/%d = %s$ pm.`, m, N, lambda, m*N, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "separação positiva de comprimentos de onda no limite de resolução de Rayleigh",
				coordinates:    "eixo espectral de comprimentos de onda com ordem de difração e ângulo fixos",
				modelValidity:  "rede uniformemente iluminada com N fendas idênticas em ordem de alta resolução",
				limitingCase:   "Delta lambda diminui conforme N ou a ordem m cresce; a resolução melhora com uma linha de base mais longa",
			},
			map[string]string{"m": strconv.Itoa(m), "N": strconv.Itoa(N), "lambda_nm": strconv.Itoa(lambda)},
		)
	}
}

func genRayleighResolution(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(400, 700)
		diameter := randRange(5, 100)
		theta := 1.22 * float64(lambda) / float64(diameter)
		ans := fmt2(theta)
		return makeProblem("ray_airy", kp,
			fmt.Sprintf(`Uma abertura circular de diâmetro $D = %d\,\text{mm}$ é iluminada com luz de comprimento de onda $\lambda = %d\,\text{nm}$. Calcule o raio angular do disco de Airy $\theta_1 = 1.22\lambda/D$ em microrradianos. Arredonde para 2 casas decimais.`, diameter, lambda),
			ans,
			fmt.Sprintf(`Substitua $\lambda = %d \times 10^{-9}$ m e $D = %s$ m. Então $\theta_1 = 1.22(%d \times 10^{-9})/(%s) = %s \times 10^{-6}$ rad, que é %s $\mu\text{rad}$.`, lambda, fmt2(float64(diameter)/1000.0), lambda, fmt2(float64(diameter)/1000.0), ans, ans),
			physicsMeta{
				unit: "urad", dimension: "1 (ângulo)",
				signConvention: "raio angular positivo do eixo óptico até o primeiro anel escuro de Airy",
				coordinates:    "coordenada angular de campo distante no plano focal de uma abertura circular",
				modelValidity:  "difração de Fraunhofer de uma abertura circular uniformemente iluminada",
				limitingCase:   "o ângulo de Airy diminui conforme o diâmetro da abertura cresce e aumenta com o comprimento de onda",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "D_mm": strconv.Itoa(diameter)},
		)
	case 2:
		lambda := randRange(400, 700)
		diameterCm := randRange(2, 50)
		lengthKm := randRange(1, 20)
		sCm := 1.22 * float64(lambda) * float64(lengthKm) / float64(diameterCm) * 0.01
		ans := fmt2(sCm)
		return makeProblem("ray_linear", kp,
			fmt.Sprintf(`Um sistema óptico tem diâmetro de abertura $D = %d\,\text{cm}$ e observa luz de comprimento de onda $\lambda = %d\,\text{nm}$. Na distância ao alvo $L = %d\,\text{km}$, calcule a separação linear mínima resolvível de Rayleigh $s_{\min} = 1.22\lambda L/D$ em cm. Arredonde para 2 casas decimais.`, diameterCm, lambda, lengthKm),
			ans,
			fmt.Sprintf(`Converta $D = %s$ m e $L = %s$ m. O limite de Rayleigh é $s_{\min} = 1.22(%d \times 10^{-9})(%s)/(%s) = %s$ cm.`, fmt2(float64(diameterCm)/100.0), fmt2(float64(lengthKm)*1000.0), lambda, fmt2(float64(lengthKm)*1000.0), fmt2(float64(diameterCm)/100.0), ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "separação mínima de centro a centro de duas fontes pontuais incoerentes iguais",
				coordinates:    "plano transversal do alvo a uma distância L da abertura",
				modelValidity:  "imageamento incoerente de campo distante no critério de Rayleigh com abertura circular",
				limitingCase:   "a separação diminui com abertura maior ou comprimento de onda menor e cresce linearmente com a distância",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "D_cm": strconv.Itoa(diameterCm), "L_km": strconv.Itoa(lengthKm)},
		)
	default:
		lambda := randRange(400, 700)
		n := fmtDec(randRange(100, 152), 2)
		alpha := randRange(30, 75)
		nf, _ := strconv.ParseFloat(n, 64)
		na := nf * math.Sin(deg2rad(float64(alpha)))
		dmin := 0.61 * float64(lambda) / na
		ans := fmt2(dmin)
		return makeProblem("ray_abbe", kp,
			fmt.Sprintf(`Uma objetiva de microscópio opera em meio de imersão de índice de refração $n = %s$ com semiângulo $\alpha = %d^\circ$ e comprimento de onda de iluminação $\lambda = %d\,\text{nm}$ no vácuo. Calcule o espaçamento mínimo resolvível de Abbe $d_{\min} = 0.61\lambda/(n\sin\alpha)$ em nm. Arredonde para 2 casas decimais.`, n, alpha, lambda),
			ans,
			fmt.Sprintf(`A abertura numérica é $NA = n\sin\alpha = (%s)\sin(%d^\circ) = %s$. Então $d_{\min} = 0.61(%d)/%s = %s$ nm.`, n, alpha, fmt2(na), lambda, fmt2(na), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "espaçamento lateral mínimo resolvível positivo no espaço da amostra",
				coordinates:    "plano da amostra perpendicular ao eixo óptico do microscópio",
				modelValidity:  "limite de difração de Abbe para uma pupila de microscópio circular incoerente",
				limitingCase:   "a resolução melhora com comprimento de onda menor ou abertura numérica maior",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "n": n, "alpha_deg": strconv.Itoa(alpha)},
		)
	}
}
