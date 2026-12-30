package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func foundationsConcepts() []qmGen {
	return []qmGen{
		{id: "qm.found.photoelectric", label: "Quanta de luz e o efeito fotoelétrico", gen: genPhotoelectric},
		{id: "qm.found.compton_scattering", label: "Espalhamento Compton e momento do fóton", gen: genComptonScattering},
		{id: "qm.found.de_broglie", label: "Ondas de matéria de de Broglie e difração de elétrons", gen: genDeBroglie},
		{id: "qm.found.wave_packets", label: "Pacotes de onda gaussianos e dispersão", gen: genWavePackets},
		{id: "qm.found.heisenberg_uncertainty", label: "Relação de incerteza posição-momento de Heisenberg", gen: genHeisenbergUncertainty},
		{id: "qm.found.born_rule", label: "Funções de onda e a interpretação probabilística de Born", gen: genBornRule},
		{id: "qm.found.tdse", label: "Equação de Schrödinger dependente do tempo", gen: genTDSE},
		{id: "qm.found.tise_stationary", label: "Estados estacionários e a equação de Schrödinger independente do tempo", gen: genTISEStationary},
		{id: "qm.found.probability_current", label: "Corrente de probabilidade e conservação local", gen: genProbabilityCurrent},
		{id: "qm.found.ehrenfest", label: "Valores esperados e teorema de Ehrenfest", gen: genEhrenfest},
	}
}

func photonEnergyEV(lambdaNm float64) float64 {
	return (constH * constC) / (lambdaNm * 1e-9 * constEV)
}

func genPhotoelectric(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(200, 1000)
		energy := photonEnergyEV(float64(lambda))
		ans := fmt2(energy)
		return makeProblem("pe_photon_energy", kp,
			fmt.Sprintf(`Um feixe de luz monocromática tem comprimento de onda no vácuo $\lambda = %d\,\text{nm}$. Calcule a energia de um único fóton $E = hc/\lambda$ em elétrons-volt usando $hc = 1.240\,\mu\text{eV}\cdot\text{m}$ com as constantes padrão. Arredonde para 2 casas decimais.`, lambda),
			ans,
			fmt.Sprintf(`Use $E = hc/\lambda$ com $\lambda = %d \times 10^{-9}$ m. Converter joules para elétrons-volt dá $E = %s$ eV.`, lambda, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia do fóton positiva proporcional à frequência e inversamente proporcional ao comprimento de onda",
				coordinates:    "onda plana no espaço livre com comprimento de onda no vácuo especificado",
				modelValidity:  "imagem quântica de fóton da radiação eletromagnética monocromática",
				limitingCase:   "E -> 0 quando o comprimento de onda -> infinito; E cresce linearmente com a frequência",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda)},
		)
	case 2:
		phi := fmtDec(randRange(150, 600), 2)
		phiF, _ := strconv.ParseFloat(phi, 64)
		lambda0 := constH * constC / (phiF * constEV) * 1e9
		ans := fmt2(lambda0)
		return makeProblem("pe_threshold_wl", kp,
			fmt.Sprintf(`Um metal tem função trabalho $\phi = %s\,\text{eV}$. Calcule o comprimento de onda limiar fotoelétrico $\lambda_0 = hc/\phi$ em nm. Arredonde para 2 casas decimais.`, phi),
			ans,
			fmt.Sprintf(`A condição de limiar é $hc/\lambda_0 = \phi$. Resolver para o comprimento de onda com $\phi = %s$ eV resulta em $\lambda_0 = %s$ nm.`, phi, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "maior comprimento de onda capaz de ejetar um elétron com energia cinética nula",
				coordinates:    "eixo do comprimento de onda no vácuo da iluminação incidente",
				modelValidity:  "superfície metálica ideal com função trabalho de um elétron e sem curvatura de banda",
				limitingCase:   "lambda_0 -> 0 quando a função trabalho -> infinito; phi maior exige comprimento de onda menor",
			},
			map[string]string{"phi_eV": phi},
		)
	default:
		lambda := randRange(180, 500)
		phi := fmtDec(randRange(150, 350), 2)
		phiF, _ := strconv.ParseFloat(phi, 64)
		energy := photonEnergyEV(float64(lambda))
		for energy <= phiF+0.1 {
			lambda = randRange(180, 500)
			energy = photonEnergyEV(float64(lambda))
		}
		v0 := energy - phiF
		ans := fmt2(v0)
		return makeProblem("pe_stopping", kp,
			fmt.Sprintf(`Luz de comprimento de onda $\lambda = %d\,\text{nm}$ incide sobre um metal com função trabalho $\phi = %s\,\text{eV}$. Calcule o potencial de corte $V_0 = (hc/\lambda - \phi)/e$ em volts. Arredonde para 2 casas decimais.`, lambda, phi),
			ans,
			fmt.Sprintf(`A energia do fóton é $hc/\lambda = %s$ eV. Subtrair $\phi = %s$ eV dá $K_{\max} = %s$ eV, então o potencial de corte é $V_0 = %s$ V, pois um elétron-volt é a energia cinética ganha ao atravessar um volt.`, fmt2(energy), phi, ans, ans),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "potencial retardador positivo que leva o fotoelétron mais rápido emitido ao repouso",
				coordinates:    "lacuna de coleta 1D entre o fotocátodo e o ânodo ao longo do campo retardador",
				modelValidity:  "modelo fotoelétrico de Einstein com energia do fóton acima da função trabalho e carga espacial desprezível",
				limitingCase:   "V_0 -> 0 quando a energia do fóton se aproxima da função trabalho",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "phi_eV": phi},
		)
	}
}

func genComptonScattering(kp int) generator.Problem {
	switch kp {
	case 1:
		energyKeV := randRange(10, 1000)
		p := (float64(energyKeV) * 1e3 * constEV / constC) * 1e24
		ans := fmt2(p)
		return makeProblem("compton_momentum", kp,
			fmt.Sprintf(`Um fóton de raios X tem energia $E = %d\,\text{keV}$. Calcule o módulo do seu momento $p = E/c$ em unidades de $10^{-24}\,\text{kg}\cdot\text{m/s}$. Arredonde para 2 casas decimais.`, energyKeV),
			ans,
			fmt.Sprintf(`Converta $E = %d\,\text{keV}$ para $%s \times 10^{-15}$ J e divida por $c$. Isso dá $p = %s \times 10^{-24}\,\text{kg}\cdot\text{m/s}$.`, energyKeV, fmt2(float64(energyKeV)*1e3*constEV*1e15), ans),
			physicsMeta{
				unit: "10^-24 kg m/s", dimension: "M L T^-1",
				signConvention: "módulo do momento positivo ao longo da direção de propagação do fóton",
				coordinates:    "vetor momento do fóton no espaço livre alinhado com seu vetor de onda",
				modelValidity:  "fóton relativístico sem massa com p = E/c no vácuo",
				limitingCase:   "p -> 0 quando a energia do fóton -> 0; nenhum termo de massa de repouso aparece",
			},
			map[string]string{"E_keV": strconv.Itoa(energyKeV)},
		)
	case 2:
		theta := fmtDec(randRange(10, 1790), 1)
		th, _ := strconv.ParseFloat(theta, 64)
		lambdaC := constH / (constMe * constC) * 1e12
		shift := lambdaC * (1.0 - math.Cos(deg2rad(th)))
		ans := fmt2(shift)
		return makeProblem("compton_shift", kp,
			fmt.Sprintf(`Um fóton de raios X espalha-se de um elétron estacionário por um ângulo $\theta = %s^\circ$. Usando o comprimento de onda de Compton do elétron $\lambda_C = h/(m_e c)$, calcule o deslocamento do comprimento de onda $\Delta\lambda = \lambda_C(1-\cos\theta)$ em pm. Arredonde para 2 casas decimais.`, theta),
			ans,
			fmt.Sprintf(`O comprimento de onda de Compton do elétron é $\lambda_C = %s$ pm. Então $\Delta\lambda = \lambda_C(1-\cos %s^\circ) = %s$ pm.`, fmt2(lambdaC), theta, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "aumento positivo do comprimento de onda para ângulo de espalhamento theta entre 0 e 180 graus",
				coordinates:    "plano de espalhamento com ângulo theta entre as direções do fóton incidente e do emergente",
				modelValidity:  "cinemática relativística de Klein-Nishina com um elétron livre estacionário",
				limitingCase:   "o deslocamento é zero em theta = 0 e atinge 2 lambda_C no retroespalhamento theta = 180 graus",
			},
			map[string]string{"theta_deg": theta},
		)
	default:
		energyKeV := randRange(50, 500)
		theta := fmtDec(randRange(10, 1790), 1)
		th, _ := strconv.ParseFloat(theta, 64)
		restKeV := constElectronRestEV / 1000.0
		ePrime := float64(energyKeV) / (1.0 + (float64(energyKeV)/restKeV)*(1.0-math.Cos(deg2rad(th))))
		ans := fmt2(ePrime)
		return makeProblem("compton_scatter_E", kp,
			fmt.Sprintf(`Um fóton de raios X de energia $E = %d\,\text{keV}$ espalha-se por um ângulo $\theta = %s^\circ$ de um elétron estacionário. Usando $m_e c^2 = 511\,\text{keV}$, calcule a energia do fóton espalhado $E' = E/[1 + (E/m_ec^2)(1-\cos\theta)]$ em keV. Arredonde para 2 casas decimais.`, energyKeV, theta),
			ans,
			fmt.Sprintf(`Com $E = %d$ keV, $m_ec^2 = 511$ keV e $\theta = %s^\circ$, o denominador é $1 + (E/m_ec^2)(1-\cos\theta)$, dando $E' = %s$ keV. A energia restante torna-se energia cinética de recuo do elétron.`, energyKeV, theta, ans),
			physicsMeta{
				unit: "keV", dimension: "M L^2 T^-2",
				signConvention: "a energia do fóton espalhado é positiva e menor que a energia incidente para theta > 0",
				coordinates:    "referencial do laboratório com elétron inicialmente em repouso e fóton defletido por um ângulo theta",
				modelValidity:  "cinemática de Compton relativística especial com um elétron livre",
				limitingCase:   "E' -> E quando theta -> 0; E' -> E/(1 + 2E/(m_ec^2)) no retroespalhamento",
			},
			map[string]string{"E_keV": strconv.Itoa(energyKeV), "theta_deg": theta},
		)
	}
}

func genDeBroglie(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 8)
		v1e5 := randRange(5, 100)
		lambdaPm := constH / (float64(mRatio) * constMe * float64(v1e5) * 1e5) * 1e12
		ans := fmt2(lambdaPm)
		return makeProblem("db_wavelength", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ se move a uma velocidade $v = %d \times 10^5\,\text{m/s}$. Calcule seu comprimento de onda de de Broglie $\lambda = h/(mv)$ em pm. Arredonde para 2 casas decimais.`, mRatio, v1e5),
			ans,
			fmt.Sprintf(`Substitua $m = %d \times %s$ kg e $v = %d \times 10^5$ m/s em $\lambda = h/(mv)$. Isso dá $\lambda = %s$ pm.`, mRatio, fmt2(constMe), v1e5, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "comprimento de onda de matéria positivo associado ao módulo do momento",
				coordinates:    "onda plana de partícula livre se propagando ao longo do vetor velocidade",
				modelValidity:  "partícula massiva não relativística descrita por uma onda plana de de Broglie",
				limitingCase:   "lambda -> 0 quando o momento -> infinito; lambda cresce sem limite quando v -> 0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "v_1e5": strconv.Itoa(v1e5)},
		)
	case 2:
		voltage := randRange(200, 5000)
		lambdaPm := constH / math.Sqrt(2.0*constMe*constEV*float64(voltage)) * 1e12
		ans := fmt2(lambdaPm)
		return makeProblem("db_voltage", kp,
			fmt.Sprintf(`Um elétron é acelerado a partir do repouso por uma diferença de potencial $V = %d\,\text{V}$. Usando a relação não relativística $\lambda = h/\sqrt{2m_e e V}$, calcule seu comprimento de onda de de Broglie em pm. Arredonde para 2 casas decimais.`, voltage),
			ans,
			fmt.Sprintf(`A energia cinética é $eV = %d$ eV. Substituindo $m_e$ e $e$ obtém-se $\lambda = %s$ pm. A aproximação não relativística é válida porque $eV$ está muito abaixo de $m_ec^2$.`, voltage, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "energia cinética do elétron positiva e igual a eV na região de aceleração",
				coordinates:    "eixo de aceleração 1D alinhado com a velocidade final do elétron",
				modelValidity:  "elétron não relativístico acelerado por um potencial bem abaixo de cerca de 50 kV",
				limitingCase:   "lambda -> 0 quando a tensão de aceleração cresce; o comprimento de onda escala como 1/sqrt(V)",
			},
			map[string]string{"V_V": strconv.Itoa(voltage)},
		)
	default:
		n := randRange(1, 3)
		dPm := randRange(100, 500)
		theta := randRange(10, 70)
		lambdaPm := 2.0 * float64(dPm) * math.Sin(deg2rad(float64(theta))) / float64(n)
		ans := fmt2(lambdaPm)
		return makeProblem("db_bragg", kp,
			fmt.Sprintf(`Elétrons de comprimento de onda $\lambda$ iluminam um cristal com espaçamento interplanar $d = %d\,\text{pm}$. A reflexão de Bragg de ordem $n = %d$ aparece em ângulo rasante $\theta = %d^\circ$. Calcule o comprimento de onda de de Broglie $\lambda = 2d\sin\theta/n$ em pm. Arredonde para 2 casas decimais.`, dPm, n, theta),
			ans,
			fmt.Sprintf(`Resolva $2d\sin\theta = n\lambda$ para o comprimento de onda: $\lambda = 2(%d)\sin(%d^\circ)/%d = %s$ pm.`, dPm, theta, n, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "comprimento de onda positivo que satisfaz interferência construtiva de Bragg na ordem n",
				coordinates:    "planos cristalinos com ângulo rasante theta medido a partir da superfície do plano",
				modelValidity:  "difração cinemática de Bragg em planos cristalinos periódicos com espalhamento elástico",
				limitingCase:   "ordem n maior exige comprimento de onda menor; a ordem máxima satisfaz n lambda <= 2d",
			},
			map[string]string{"n": strconv.Itoa(n), "d_pm": strconv.Itoa(dPm), "theta_deg": strconv.Itoa(theta)},
		)
	}
}

func genWavePackets(kp int) generator.Problem {
	switch kp {
	case 1:
		sigmaX := randRange(1, 200)
		sigmaP := constHBAR / (2.0 * float64(sigmaX) * 1e-9) * 1e26
		ans := fmt2(sigmaP)
		return makeProblem("wp_momentum_spread", kp,
			fmt.Sprintf(`Um pacote de onda gaussiano sem chirp tem incerteza inicial de posição $\sigma_x = %d\,\text{nm}$. Calcule sua incerteza mínima de momento $\sigma_p = \hbar/(2\sigma_x)$ em unidades de $10^{-26}\,\text{kg}\cdot\text{m/s}$. Arredonde para 2 casas decimais.`, sigmaX),
			ans,
			fmt.Sprintf(`Converta $\sigma_x = %d\,\text{nm}$ para %s m e calcule $\sigma_p = \hbar/(2\sigma_x)$. Isso dá $%s \times 10^{-26}\,\text{kg}\cdot\text{m/s}$.`, sigmaX, fmt2(float64(sigmaX)*1e-9), ans),
			physicsMeta{
				unit: "10^-26 kg m/s", dimension: "M L T^-1",
				signConvention: "dispersão de momento positiva para o pacote gaussiano de incerteza mínima",
				coordinates:    "par conjugado posição-momento 1D com envelope gaussiano",
				modelValidity:  "estado gaussiano de incerteza mínima sem correlações posição-momento",
				limitingCase:   "sigma_p -> 0 quando sigma_x -> infinito; pacotes mais estreitos exigem maior dispersão de momento",
			},
			map[string]string{"sigma_x_nm": strconv.Itoa(sigmaX)},
		)
	case 2:
		sigma0 := randRange(1, 20)
		t := randRange(1, 200)
		tau := randRange(1, 200)
		width := float64(sigma0) * math.Sqrt(1.0+math.Pow(float64(t)/float64(tau), 2))
		ans := fmt2(width)
		return makeProblem("wp_width_evolve", kp,
			fmt.Sprintf(`Um pacote de onda gaussiano livre tem largura inicial $\sigma_0 = %d\,\text{nm}$ e escala de tempo de dispersão $\tau = %d\,\text{fs}$. No instante $t = %d\,\text{fs}$ calcule sua largura de posição $\sigma_x(t) = \sigma_0\sqrt{1 + (t/\tau)^2}$ em nm. Arredonde para 2 casas decimais.`, sigma0, tau, t),
			ans,
			fmt.Sprintf(`A largura do pacote cresce quadraticamente na razão $t/\tau$: $\sigma_x = %d\sqrt{1 + (%d/%d)^2} = %s$ nm.`, sigma0, t, tau, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "largura quadrática média positiva centrada no centroide móvel do pacote",
				coordinates:    "coordenada de propagação 1D no espaço livre x no instante t",
				modelValidity:  "pacote de onda gaussiano se propagando livremente com dispersão quadrática",
				limitingCase:   "sigma_x tende a sigma_0 em t = 0 e cresce linearmente como sigma_0 t/tau para t grande",
			},
			map[string]string{"sigma0_nm": strconv.Itoa(sigma0), "t_fs": strconv.Itoa(t), "tau_fs": strconv.Itoa(tau)},
		)
	default:
		mRatio := randRange(1, 5)
		sigma0 := randRange(1, 20)
		tauFs := 2.0 * (float64(mRatio) * constMe) * math.Pow(float64(sigma0)*1e-9, 2) / constHBAR * 1e15
		ans := fmt2(tauFs)
		return makeProblem("wp_spread_time", kp,
			fmt.Sprintf(`Um pacote de onda gaussiano de massa $m = %d\,m_e$ tem largura inicial de posição $\sigma_0 = %d\,\text{nm}$. Calcule sua escala de tempo de espalhamento $\tau = 2m\sigma_0^2/\hbar$ em fs. Arredonde para 2 casas decimais.`, mRatio, sigma0),
			ans,
			fmt.Sprintf(`Substitua $m = %d \times %s$ kg e $\sigma_0 = %s$ m em $\tau = 2m\sigma_0^2/\hbar$. Isso dá $\tau = %s$ fs.`, mRatio, fmt2(constMe), fmt2(float64(sigma0)*1e-9), ans),
			physicsMeta{
				unit: "fs", dimension: "T",
				signConvention: "tempo de dispersão de característica positiva para um pacote gaussiano livre",
				coordinates:    "pacote 1D de espaço livre centrado em repouso no referencial escolhido",
				modelValidity:  "evolução de Schrödinger livre não relativística com dispersão cinética quadrática",
				limitingCase:   "tau cresce linearmente com a massa e quadraticamente com a largura inicial",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma0_nm": strconv.Itoa(sigma0)},
		)
	}
}

func genHeisenbergUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 5)
		sigmaX := randRange(1, 100)
		sigmaV := constHBAR / (2.0 * float64(mRatio) * constMe * float64(sigmaX) * 1e-9) / 1000.0
		ans := fmt2(sigmaV)
		return makeProblem("heis_velocity", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ está localizada com incerteza de posição $\sigma_x = %d\,\text{nm}$. Calcule a incerteza mínima de velocidade $\sigma_v = \hbar/(2m\sigma_x)$ em km/s. Arredonde para 2 casas decimais.`, mRatio, sigmaX),
			ans,
			fmt.Sprintf(`De $\sigma_p = \hbar/(2\sigma_x)$ e $\sigma_v = \sigma_p/m$, substitua $m = %d \times %s$ kg e $\sigma_x = %s$ m. Isso dá $\sigma_v = %s$ km/s.`, mRatio, fmt2(constMe), fmt2(float64(sigmaX)*1e-9), ans),
			physicsMeta{
				unit: "km/s", dimension: "L T^-1",
				signConvention: "incerteza mínima positiva de velocidade a partir do comutador canônico posição-momento",
				coordinates:    "graus de liberdade canônicos 1D de posição e momento",
				modelValidity:  "limite de incerteza mínima de Kennard-Robertson para uma partícula não relativística",
				limitingCase:   "sigma_v -> 0 quando sigma_x -> infinito; localização mais restrita força maior dispersão de velocidade",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma_x_nm": strconv.Itoa(sigmaX)},
		)
	case 2:
		mRatio := randRange(1, 4)
		sigmaPm := randRange(10, 500)
		kMin := constHBAR * constHBAR / (8.0 * float64(mRatio) * constMe * math.Pow(float64(sigmaPm)*1e-12, 2)) / constEV
		ans := fmt2(kMin)
		return makeProblem("heis_confinement", kp,
			fmt.Sprintf(`Uma partícula do tipo elétron de massa $m = %d\,m_e$ está confinada a uma região de incerteza de posição $\sigma_x = %d\,\text{pm}$. Calcule a energia cinética mínima de confinamento $K_{\min} = \hbar^2/(8m\sigma_x^2)$ em eV. Arredonde para 2 casas decimais.`, mRatio, sigmaPm),
			ans,
			fmt.Sprintf(`Insira $m = %d \times %s$ kg e $\sigma_x = %s$ m em $K_{\min} = \hbar^2/(8m\sigma_x^2)$. Converter o resultado para elétron-volts dá $%s$ eV.`, mRatio, fmt2(constMe), fmt2(float64(sigmaPm)*1e-12), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "custo positivo de energia cinética da localização espacial",
				coordinates:    "região confinada 1D centrada na distribuição de probabilidade",
				modelValidity:  "estimativa não relativística de incerteza para um estado gaussiano de incerteza mínima",
				limitingCase:   "K_min cresce como 1/sigma_x^2 e diminui conforme a massa cresce",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "sigma_pm": strconv.Itoa(sigmaPm)},
		)
	default:
		tau := fmtDec(randRange(100, 50000), 2)
		tauF, _ := strconv.ParseFloat(tau, 64)
		dfTHz := 1000.0 / (4.0 * math.Pi * tauF)
		ans := fmt2(dfTHz)
		return makeProblem("heis_linewidth", kp,
			fmt.Sprintf(`Um estado atômico excitado tem tempo de vida $\tau = %s\,\text{fs}$. Usando $\Delta E\,\tau \sim \hbar/2$, calcule a largura de linha de frequência natural $\Delta f = \Delta E/h = 1/(4\pi\tau)$ em THz. Arredonde para 2 casas decimais.`, tau),
			ans,
			fmt.Sprintf(`Com $\Delta E = \hbar/(2\tau)$ e $\Delta f = \Delta E/h$, a largura de banda é $\Delta f = 1/(4\pi\tau)$. Para $\tau = %s$ fs isso é $%s$ THz.`, tau, ans),
			physicsMeta{
				unit: "THz", dimension: "T^-1",
				signConvention: "largura de linha natural positiva para decaimento exponencial de estado excitado",
				coordinates:    "espectro no domínio da frequência da transição de dois níveis em decaimento",
				modelValidity:  "relação de incerteza para um estado com decaimento exponencial de tempo de vida tau",
				limitingCase:   "Delta f -> 0 quando o tempo de vida -> infinito; estados de vida curta têm linhas largas",
			},
			map[string]string{"tau_fs": tau},
		)
	}
}

func genBornRule(kp int) generator.Problem {
	switch kp {
	case 1:
		aPm := randRange(100, 1000)
		density := 1000.0 / float64(aPm)
		ans := fmt2(density)
		return makeProblem("born_norm_density", kp,
			fmt.Sprintf(`Uma função de onda 1D normalizada tem a forma exponencial $\psi(x) = A e^{-|x|/a}$ com comprimento de decaimento $a = %d\,\text{pm}$. Calcule a densidade de probabilidade $|\psi(0)|^2$ na origem em $\text{nm}^{-1}$. Arredonde para 2 casas decimais.`, aPm),
			ans,
			fmt.Sprintf(`A normalização exige $\int |A|^2 e^{-2|x|/a}\,dx = |A|^2 a = 1$, então $|\psi(0)|^2 = |A|^2 = 1/a$. Com $a = %s$ nm isso dá $%s\,\text{nm}^{-1}$.`, fmt2(float64(aPm)/1000.0), ans),
			physicsMeta{
				unit: "nm^-1", dimension: "L^-1",
				signConvention: "densidade de probabilidade não negativa |psi|^2 na origem",
				coordinates:    "coordenada cartesiana 1D x com localização exponencial simétrica",
				modelValidity:  "função de onda de estado ligado normalizável em toda a reta real",
				limitingCase:   "a densidade na origem tende a zero quando o comprimento de decaimento cresce sem limite",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		a := randRange(1, 20)
		b := randRange(1, 20)
		prob := 1.0 - math.Exp(-2.0*float64(b)/float64(a))
		ans := fmt2(prob)
		return makeProblem("born_exponential_prob", kp,
			fmt.Sprintf(`Um estado 1D normalizado em $[0,\infty)$ tem densidade $|\psi(x)|^2 = (1/a)e^{-2x/a}$ com $a = %d\,\text{nm}$. Calcule a probabilidade de detectar a partícula em $0 \le x \le %d\,\text{nm}$. Arredonde para 2 casas decimais.`, a, b),
			ans,
			fmt.Sprintf(`Integre a densidade no intervalo: $P = \int_0^{%d} (1/%d)e^{-2x/%d}\,dx = 1 - e^{-2(%d)/(%d)} = %s$.`, b, a, a, b, a, ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de detecção não negativa limitada por um",
				coordinates:    "coordenada 1D de semirreta x com intervalo de detector [0, b]",
				modelValidity:  "regra de probabilidade de Born para uma função de onda normalizada de uma partícula",
				limitingCase:   "P -> 0 quando b -> 0 e P -> 1 quando b -> infinito",
			},
			map[string]string{"a_nm": strconv.Itoa(a), "b_nm": strconv.Itoa(b)},
		)
	default:
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		e1 := randRange(1, 10)
		e2 := randRange(11, 30)
		avg := float64(e1*c1*c1+e2*c2*c2) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("born_expected_energy", kp,
			fmt.Sprintf(`Uma base ortonormal de dois níveis tem energias $E_1 = %d\,\text{eV}$ e $E_2 = %d\,\text{eV}$. Um estado é proporcional a $%d|1\rangle + %d|2\rangle$. Calcule o valor esperado $\langle H\rangle$ em eV a partir das probabilidades de Born. Arredonde para 2 casas decimais.`, e1, e2, c1, c2),
			ans,
			fmt.Sprintf(`A normalização é $N = %d^2 + %d^2 = %d$. As probabilidades de Born são $%d/%d$ e $%d/%d$, então $\langle H\rangle = (%d \cdot %d + %d \cdot %d)/%d = %s$ eV.`, c1, c2, c1*c1+c2*c2, c1*c1, c1*c1+c2*c2, c2*c2, c1*c1+c2*c2, e1, c1*c1, e2, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "valor esperado da energia ponderado por probabilidades de Born não negativas",
				coordinates:    "base ortonormal discreta do espaço de Hilbert",
				modelValidity:  "regra de Born para uma superposição normalizada de autoestados de energia",
				limitingCase:   "o valor esperado é igual a uma única autoenergia quando um coeficiente domina",
			},
			map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2), "E1_eV": strconv.Itoa(e1), "E2_eV": strconv.Itoa(e2)},
		)
	}
}

func genTDSE(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 60)
		mRatio := randRange(1, 8)
		omega := constHBAR * math.Pow(float64(k)*1e9, 2) / (2.0 * float64(mRatio) * constMe) * 1e-12
		ans := fmt2(omega)
		return makeProblem("tdse_plane_omega", kp,
			fmt.Sprintf(`Uma partícula livre de massa $m = %d\,m_e$ tem a onda plana $\psi(x,t) = A e^{i(kx - \omega t)}$ com $k = %d \times 10^9\,\text{m}^{-1}$. Calcule a frequência angular $\omega = \hbar k^2/(2m)$ exigida pela equação de Schrödinger dependente do tempo livre, em unidades de $10^{12}\,\text{rad/s}$. Arredonde para 2 casas decimais.`, mRatio, k),
			ans,
			fmt.Sprintf(`Substitua $k = %d \times 10^9\,\text{m}^{-1}$ e $m = %d \times %s$ kg em $\omega = \hbar k^2/(2m)$. Isso dá $%s \times 10^{12}\,\text{rad/s}$.`, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^12 rad/s", dimension: "T^-1",
				signConvention: "frequência positiva com fase de onda plana kx - omega t para propagação livre no sentido +x",
				coordinates:    "coordenada x unidimensional no espaço livre com potencial constante V = 0",
				modelValidity:  "equação de Schrödinger não relativística de partícula livre",
				limitingCase:   "omega escala como k^2 para partículas livres e se anula em k = 0",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		deltaE := randRange(1, 10)
		t := randRange(1, 100)
		phase := float64(deltaE) * constEV * float64(t) * 1e-15 / constHBAR
		ans := fmt2(phase)
		return makeProblem("tdse_relative_phase", kp,
			fmt.Sprintf(`Uma superposição de dois níveis contém autoestados de energia separados por $\Delta E = %d\,\text{eV}$. Após o tempo decorrido $t = %d\,\text{fs}$, calcule a fase relativa $|\Delta E|t/\hbar$ em radianos. Arredonde para 2 casas decimais.`, deltaE, t),
			ans,
			fmt.Sprintf(`Cada autoestado acumula fase $E_n t/\hbar$, então a fase relativa entre eles é $\Delta E t/\hbar = (%d \times %s)(%d \times 10^{-15})/%s = %s$ rad.`, deltaE, fmt2(constEV), t, fmt2(constHBAR), ans),
			physicsMeta{
				unit: "rad", dimension: "1 (ângulo)",
				signConvention: "magnitude de fase acumulada positiva entre dois autoestados",
				coordinates:    "base de autoestados de energia bidimensional com coordenada temporal t",
				modelValidity:  "evolução temporal unitária sob um hamiltoniano de dois níveis independente do tempo",
				limitingCase:   "fase -> 0 em t = 0 e cresce linearmente com o tempo",
			},
			map[string]string{"deltaE_eV": strconv.Itoa(deltaE), "t_fs": strconv.Itoa(t)},
		)
	default:
		gamma := randRange(10, 500)
		t := randRange(10, 500)
		exponent := float64(gamma) * 1e-6 * constEV * float64(t) * 1e-15 / constHBAR
		norm := math.Exp(-exponent)
		ans := fmt2(norm)
		return makeProblem("tdse_imag_decay", kp,
			fmt.Sprintf(`Um estado evolui sob um potencial complexo efetivo cuja parte imaginária fornece taxa de decaimento $\Gamma = %d\,\mu\text{eV}$. Calcule a probabilidade de norma restante $N(t) = e^{-\Gamma t/\hbar}$ após $t = %d\,\text{fs}$. Arredonde para 2 casas decimais.`, gamma, t),
			ans,
			fmt.Sprintf(`O expoente de decaimento adimensional é $\Gamma t/\hbar = %s$. Assim, $N(t) = e^{-%s} = %s$. Diferentemente de um potencial real, um potencial óptico imaginário remove probabilidade.`, fmt2(exponent), fmt2(exponent), ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "taxa de decaimento positiva produz perda monótona da probabilidade de norma",
				coordinates:    "subsistema absorvente com potencial óptico efetivo",
				modelValidity:  "decaimento exponencial fenomenológico da norma para um potencial óptico imaginário",
				limitingCase:   "N -> 1 quando Gamma ou t -> 0; N -> 0 em tempos longos",
			},
			map[string]string{"Gamma_ueV": strconv.Itoa(gamma), "t_fs": strconv.Itoa(t)},
		)
	}
}

func genTISEStationary(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		energy := math.Pow(constHBAR*float64(k)*1e9, 2) / (2.0 * float64(mRatio) * constMe) / constEV
		ans := fmt2(energy)
		return makeProblem("tise_eigenvalue", kp,
			fmt.Sprintf(`Uma autofunção espacial estacionária em uma região onde $V = 0$ é $\psi(x) \propto e^{ikx}$ com $k = %d \times 10^9\,\text{m}^{-1}$ para uma partícula de massa $m = %d\,m_e$. Calcule o autovalor de energia $E = \hbar^2 k^2/(2m)$ em eV. Arredonde para 2 casas decimais.`, k, mRatio),
			ans,
			fmt.Sprintf(`Aplique $-\hbar^2/(2m)d^2/dx^2$ a $e^{ikx}$ para obter $E = \hbar^2 k^2/(2m)$. Substituindo $k = %d \times 10^9\,\text{m}^{-1}$ e $m = %d \times %s$ kg, obtém-se $%s$ eV.`, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "autovalor cinético positivo para um número de onda k real",
				coordinates:    "região unidimensional de potencial constante com coordenada espacial x",
				modelValidity:  "equação de Schrödinger independente do tempo para uma região livre",
				limitingCase:   "E -> 0 quando k -> 0; E cresce quadraticamente com o número de onda",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		e := randRange(2, 20)
		v := randRange(0, e-1)
		mRatio := randRange(1, 4)
		k := math.Sqrt(2.0*float64(mRatio)*constMe*float64(e-v)*constEV) / constHBAR * 1e-10
		ans := fmt2(k)
		return makeProblem("tise_wavenumber", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ tem energia $E = %d\,\text{eV}$ em uma região onde o potencial é $V = %d\,\text{eV}$. Calcule o número de onda local $k = \sqrt{2m(E-V)}/\hbar$ em unidades de $10^{10}\,\text{m}^{-1}$. Arredonde para 2 casas decimais.`, mRatio, e, v),
			ans,
			fmt.Sprintf(`A energia cinética é $E - V = %d$ eV. Substituindo em $k = \sqrt{2m(E-V)}/\hbar$ com $m = %d \times %s$ kg, obtém-se $%s \times 10^{10}\,\text{m}^{-1}$.`, e-v, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 m^-1", dimension: "L^-1",
				signConvention: "número de onda local positivo em uma região classicamente permitida E > V",
				coordinates:    "Coordenada unidimensional x em uma região de potencial constante",
				modelValidity:  "Número de onda local WKB para uma partícula com E > V",
				limitingCase:   "k -> 0 quando E se aproxima de V; torna-se constante de decaimento imaginária para E < V",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V_eV": strconv.Itoa(v), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		k1 := randRange(2, 20)
		k2 := randRange(1, 19)
		for k1 == k2 {
			k2 = randRange(1, 19)
		}
		r := float64(k1-k2) / float64(k1+k2)
		ans := fmt2(r)
		return makeProblem("tise_match_r", kp,
			fmt.Sprintf(`Uma onda atravessa um degrau de potencial com número de onda $k_1 = %d \times 10^9\,\text{m}^{-1}$ no lado incidente e $k_2 = %d \times 10^9\,\text{m}^{-1}$ no lado transmitido. Usando a continuidade de $\psi$ e $\psi'$, calcule a amplitude de reflexão $r = (k_1 - k_2)/(k_1 + k_2)$. Arredonde para 2 casas decimais.`, k1, k2),
			ans,
			fmt.Sprintf(`Igualando $\psi$ e $d\psi/dx$ no degrau, obtém-se $r = (k_1-k_2)/(k_1+k_2) = (%d - %d)/(%d + %d) = %s$.`, k1, k2, k1, k2, ans),
			physicsMeta{
				unit: "1 (razão de amplitudes)", dimension: "1",
				signConvention: "r positivo significa que a amplitude refletida está em fase com a onda incidente",
				coordinates:    "Degrau de potencial unidimensional com onda incidente vinda da esquerda",
				modelValidity:  "casamento estacionário de ondas planas através de um degrau de potencial abrupto",
				limitingCase:   "r -> 0 quando k1 = k2; r -> 1 para um degrau impenetrável com k2 -> 0",
			},
			map[string]string{"k1_1e9": strconv.Itoa(k1), "k2_1e9": strconv.Itoa(k2)},
		)
	}
}

func genProbabilityCurrent(kp int) generator.Problem {
	switch kp {
	case 1:
		in := randRange(10, 200)
		out := randRange(10, 200)
		for in == out {
			out = randRange(10, 200)
		}
		rate := float64(in - out)
		ans := fmt2(rate)
		return makeProblem("cur_accum", kp,
			fmt.Sprintf(`Em uma região unidimensional, a probabilidade entra na fronteira esquerda com corrente $J_{\text{in}} = %d \times 10^6\,\text{s}^{-1}$ e sai na fronteira direita com $J_{\text{out}} = %d \times 10^6\,\text{s}^{-1}$. Calcule a taxa líquida de acúmulo de probabilidade $dP/dt = J_{\text{in}} - J_{\text{out}}$ em unidades de $10^6\,\text{s}^{-1}$. Arredonde para 2 casas decimais.`, in, out),
			ans,
			fmt.Sprintf(`Pela equação da continuidade unidimensional, $dP/dt = J(a) - J(b)$. Substituindo, obtém-se $(%d - %d) \times 10^6\,\text{s}^{-1} = %s \times 10^6\,\text{s}^{-1}$.`, in, out, ans),
			physicsMeta{
				unit: "10^6 s^-1", dimension: "T^-1",
				signConvention: "positivo quando o fluxo líquido de probabilidade entra na região",
				coordinates:    "Intervalo unidimensional com correntes de fronteira em x = a e x = b",
				modelValidity:  "evolução unitária de Schrödinger unidimensional conservando a probabilidade total",
				limitingCase:   "dP/dt = 0 para fluxo de entrada e saída iguais em um estado estacionário",
			},
			map[string]string{"J_in_1e6": strconv.Itoa(in), "J_out_1e6": strconv.Itoa(out)},
		)
	case 2:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		dens := randRange(1, 20)
		j := (constHBAR * float64(k) * 1e9 / (float64(mRatio) * constMe)) * (float64(dens) * 1e6) * 1e-10
		ans := fmt2(j)
		return makeProblem("cur_plane", kp,
			fmt.Sprintf(`Uma onda plana progressiva unidimensional $A e^{ikx}$ tem densidade de probabilidade $|A|^2 = %d \times 10^6\,\text{m}^{-1}$ e número de onda $k = %d \times 10^9\,\text{m}^{-1}$ para uma partícula de massa $m = %d\,m_e$. Calcule a corrente de probabilidade $J = \hbar k|A|^2/m$ em unidades de $10^{10}\,\text{s}^{-1}$. Arredonde para 2 casas decimais.`, dens, k, mRatio),
			ans,
			fmt.Sprintf(`Substitua $|A|^2 = %d \times 10^6\,\text{m}^{-1}$, $k = %d \times 10^9\,\text{m}^{-1}$ e $m = %d \times %s$ kg em $J = \hbar k|A|^2/m$. Isso resulta em $%s \times 10^{10}\,\text{s}^{-1}$.`, dens, k, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 s^-1", dimension: "T^-1",
				signConvention: "corrente positiva para onda plana se movendo para a direita com k > 0",
				coordinates:    "Espaço unidimensional com onda plana de número de onda k definido",
				modelValidity:  "onda plana estacionária de partícula livre em uma dimensão",
				limitingCase:   "J = 0 em k = 0; a corrente inverte o sinal quando k muda de sinal",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio), "dens_1e6": strconv.Itoa(dens)},
		)
	default:
		k := randRange(1, 10)
		mRatio := randRange(1, 4)
		a2 := randRange(1, 20)
		b2 := randRange(1, 20)
		for a2 == b2 {
			b2 = randRange(1, 20)
		}
		j := (constHBAR * float64(k) * 1e9 / (float64(mRatio) * constMe)) * float64(a2-b2) * 1e6 * 1e-10
		ans := fmt2(j)
		return makeProblem("cur_net", kp,
			fmt.Sprintf(`Uma superposição unidimensional de ondas planas contrapropagantes tem densidade de probabilidade $|A|^2 = %d \times 10^6\,\text{m}^{-1}$ para a componente que se move para a direita e $|B|^2 = %d \times 10^6\,\text{m}^{-1}$ para a componente que se move para a esquerda em $k = %d \times 10^9\,\text{m}^{-1}$ com massa $m = %d\,m_e$. Calcule a corrente de probabilidade líquida $J = (\hbar k/m)(|A|^2 - |B|^2)$ em unidades de $10^{10}\,\text{s}^{-1}$. Arredonde para 2 casas decimais.`, a2, b2, k, mRatio),
			ans,
			fmt.Sprintf(`Use $J = (\hbar k/m)(|A|^2 - |B|^2)$ com $\hbar k/m$ para uma massa de $%d \times %s$ kg. As duas contribuições se subtraem, resultando em $%s \times 10^{10}\,\text{s}^{-1}$.`, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 s^-1", dimension: "T^-1",
				signConvention: "corrente líquida positiva para componente que se move para a direita mais intensa",
				coordinates:    "Superposição unidimensional de ondas planas contrapropagantes",
				modelValidity:  "superposição estacionária de ondas planas livres com amplitudes reais",
				limitingCase:   "J = 0 para amplitudes contrapropagantes iguais ou uma onda estacionária real",
			},
			map[string]string{"k_1e9": strconv.Itoa(k), "m_ratio": strconv.Itoa(mRatio), "A2_1e6": strconv.Itoa(a2), "B2_1e6": strconv.Itoa(b2)},
		)
	}
}

func genEhrenfest(kp int) generator.Problem {
	switch kp {
	case 1:
		aCm := randRange(1, 50)
		bCm := aCm + randRange(1, 60)
		variance := math.Pow(float64(bCm-aCm), 2) / 12.0
		ans := fmt2(variance)
		return makeProblem("eh_var_uniform", kp,
			fmt.Sprintf(`Uma partícula tem densidade de probabilidade de posição uniforme no intervalo $[%d, %d]\,\text{cm}$. Calcule a variância da posição $\sigma_x^2$ em $\text{cm}^2$. Arredonde para 2 casas decimais.`, aCm, bCm),
			ans,
			fmt.Sprintf(`Para uma distribuição uniforme em $[a,b]$, $\langle x^2\rangle - \langle x\rangle^2 = (b-a)^2/12$. Com $b - a = %d$ cm, isso resulta em $\sigma_x^2 = %s\,\text{cm}^2$.`, bCm-aCm, ans),
			physicsMeta{
				unit: "cm^2", dimension: "L^2",
				signConvention: "variância não negativa da posição em relação à sua média",
				coordinates:    "Intervalo unidimensional [a, b] com densidade de probabilidade uniforme",
				modelValidity:  "pacote de ondas largo estacionário aproximado por uma densidade uniforme em [a,b]",
				limitingCase:   "variância -> 0 quando a largura do intervalo -> 0 e escala com o quadrado da largura",
			},
			map[string]string{"a_cm": strconv.Itoa(aCm), "b_cm": strconv.Itoa(bCm)},
		)
	case 2:
		linear := randNonZero(-20, 20)
		quad := randRange(1, 20)
		xCm := randRange(1, 100)
		force := -(float64(linear) + 2.0*float64(quad)*(float64(xCm)/100.0))
		ans := fmt2(force)
		return makeProblem("eh_force_poly", kp,
			fmt.Sprintf(`Uma partícula se move no potencial $V(x) = (%d\,\text{N})x + (%d\,\text{N/m})x^2$ com $x$ em metros. Se o valor esperado da posição é $\langle x\rangle = %d\,\text{cm}$, calcule o valor esperado da força $\langle F\rangle = -\langle dV/dx\rangle$ em newtons. Arredonde para 2 casas decimais.`, linear, quad, xCm),
			ans,
			fmt.Sprintf(`Derive o potencial quadrático para obter $dV/dx = %d + 2(%d)x$. Em $x = %s$ m isso é $dV/dx = %s$ N, então $\langle F\rangle = -dV/dx = %s$ N.`, linear, quad, fmt2(float64(xCm)/100.0), fmt2(-force), ans),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "a força aponta em sentido oposto ao gradiente do potencial; força negativa é no sentido de -x",
				coordinates:    "coordenada cartesiana 1D x com potencial polinomial V(x)",
				modelValidity:  "teorema de Ehrenfest para um pacote estreito com dispersão de posição desprezível em V''",
				limitingCase:   "a força é constante -linear quando o coeficiente quadrático se anula",
			},
			map[string]string{"A_N": strconv.Itoa(linear), "B_Nm": strconv.Itoa(quad), "x_cm": strconv.Itoa(xCm)},
		)
	default:
		energy := randRange(2, 100)
		k := randRange(2, 6)
		t := float64(k) * float64(energy) / float64(k+2)
		ans := fmt2(t)
		return makeProblem("eh_virial", kp,
			fmt.Sprintf(`Um estado estacionário tem energia total $E = %d\,\text{eV}$ no potencial de lei de potência $V(x) = c|x|^%d$. Usando o teorema do virial quântico $2\langle T\rangle = k\langle V\rangle$, calcule o valor esperado da energia cinética $\langle T\rangle$ em eV. Arredonde para 2 casas decimais.`, energy, k),
			ans,
			fmt.Sprintf(`O teorema do virial dá $2\langle T\rangle = %d\langle V\rangle$ e $\langle T\rangle + \langle V\rangle = E$. Resolvendo, obtém-se $\langle T\rangle = kE/(k+2) = %d(%d)/(%d+2) = %s$ eV.`, k, k, energy, k, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia cinética positiva para um estado estacionário ligado em um poço de lei de potência",
				coordinates:    "potencial de lei de potência 1D simétrico em relação a x = 0",
				modelValidity:  "teorema do virial para um autoestado estacionário em um potencial homogêneo de lei de potência",
				limitingCase:   "harmônico k = 2 dá energias cinética e potencial iguais; limite de poço duro k -> infinito dá T -> E",
			},
			map[string]string{"E_eV": strconv.Itoa(energy), "k": strconv.Itoa(k)},
		)
	}
}
