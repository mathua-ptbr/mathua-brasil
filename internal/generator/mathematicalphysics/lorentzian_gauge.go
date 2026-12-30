package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func lorentzianGaugeConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.rg.lorentzian_causal", label: "Variedades lorentzianas, cones de luz e estrutura causal", gen: genLorentzianCausal},
		{id: "mathphys.rg.timelike_geodesics", label: "Geodésicas do espaço-tempo, tempo próprio e desvio geodésico", gen: genTimelikeGeodesics},
		{id: "mathphys.rg.einstein_equations", label: "Conservação do tensor energia-momento e equações de campo de Einstein", gen: genEinsteinEquations},
		{id: "mathphys.rg.schwarzschild", label: "Espaço-tempo de Schwarzschild, horizonte de eventos e teorema de Birkhoff", gen: genSchwarzschild},
		{id: "mathphys.rg.kerr_black_holes", label: "Métrica de Kerr em rotação, ergosfera e arrasto de referenciais", gen: genKerrBlackHoles},
		{id: "mathphys.rg.energy_singularities", label: "Equação de Raychaudhuri, condições de energia e singularidades", gen: genEnergySingularities},
		{id: "mathphys.rg.gauge_bundles", label: "Fibrados principais, potenciais de gauge e derivadas covariantes", gen: genGaugeBundles},
		{id: "mathphys.rg.yang_mills", label: "Curvatura de Yang-Mills, ação e equações de campo", gen: genYangMills},
		{id: "mathphys.rg.instantons_selfdual", label: "Campos de Yang-Mills autoduais e instantons BPST", gen: genInstantonsSelfdual},
		{id: "mathphys.rg.topological_charges", label: "Formas de Chern-Simons, monopolos e invariantes topológicos", gen: genTopologicalCharges},
	}
}

func genLorentzianCausal(kp int) generator.Problem {
	switch kp {
	case 1:
		dt := limit(0, 15)
		dx := limit(-15, 15)
		dy := limit(-15, 15)
		dz := limit(-15, 15)
		ans := -dt*dt + dx*dx + dy*dy + dz*dz
		return mkProblem("lorentz_causal_interval", kp,
			fmt.Sprintf(`Um vetor deslocamento no espaço-tempo de Minkowski com assinatura $(-,+,+,+)$ tem componentes $(\Delta t, \Delta x, \Delta y, \Delta z) = (%d, %d, %d, %d)$. Calcule o intervalo invariante $s^2 = -\Delta t^2 + \Delta x^2 + \Delta y^2 + \Delta z^2$.`, dt, dx, dy, dz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Calculando, obtém-se $s^2 = -(%d)^2 + (%d)^2 + (%d)^2 + (%d)^2 = %d$. Valores negativos são tipo tempo, zero é tipo luz e valores positivos são tipo espaço.`, dt, dx, dy, dz, ans),
			physMeta{
				unit: "dimensionless", dimension: "intervalo espaço-temporal ao quadrado",
				signConvention: "assinatura (-,+,+,+) com vetores tipo tempo tendo s^2 < 0",
				coordinates:    "coordenadas cartesianas inerciais (t,x,y,z)",
				modelValidity:  "métrica de Minkowski plana e vetor deslocamento constante",
				limitingCase:   "raios de luz satisfazem s^2 = 0 e o tipo causal depende apenas do sinal de s^2",
			},
			pfacts("dt", dt, "dx", dx, "dy", dy, "dz", dz))
	case 2:
		dt := limit(2, 30)
		dx := limit(-(dt - 1), dt-1)
		ans := math.Sqrt(float64(dt*dt - dx*dx))
		return mkProblem("lorentz_proper_time", kp,
			fmt.Sprintf(`Uma linha de universo retilínea tipo tempo no espaço-tempo de Minkowski tem incrementos de coordenadas $\Delta t = %d$ e $\Delta x = %d$ com $\Delta y = \Delta z = 0$ e velocidade da luz $c = 1$. Calcule o tempo próprio $\tau = \sqrt{\Delta t^2 - \Delta x^2}$. Arredonde para 4 casas decimais.`, dt, dx),
			fmtFloat4(ans),
			fmt.Sprintf(`Como o deslocamento é tipo tempo, $\tau = \sqrt{%d^2 - (%d)^2} = \sqrt{%d} = %s$. Este é o tempo próprio máximo entre os dois eventos.`, dt, dx, dt*dt-dx*dx, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "tempo próprio",
				signConvention: "assinatura (-,+,+,+) com intervalo tipo tempo s^2 < 0 e tau = sqrt(-s^2)",
				coordinates:    "movimento espacial unidimensional ao longo de x",
				modelValidity:  "linha de universo retilínea causal tipo tempo com |dx| < dt",
				limitingCase:   "o tempo próprio tende a zero quando |dx| tende a dt e é igual a dt em repouso",
			},
			pfacts("dt", dt, "dx", dx))
	default:
		f := limit(1, 30)
		g := limit(1, 30)
		ans := math.Sqrt(float64(g) / float64(f))
		return mkProblem("lorentz_null_slope", kp,
			fmt.Sprintf(`Em uma métrica lorentziana estática bidimensional $ds^2 = -%d\,dt^2 + %d\,dx^2$ (com lapso positivo e métrica espacial), curvas nulas satisfazem $ds^2 = 0$. Calcule a inclinação do cone de luz $|dt/dx| = \sqrt{g/f} = \sqrt{%d/%d}$. Arredonde para 4 casas decimais.`, f, g, g, f),
			fmtFloat4(ans),
			fmt.Sprintf(`Fazendo $ds^2 = 0$, obtém-se $|dt/dx| = \sqrt{g/f} = \sqrt{%d/%d} = %s$. Uma reescalonamento conforme comum $\Omega^2$ multiplica ambos os coeficientes e deixa essa inclinação inalterada.`, g, f, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inclinação da curva nula",
				signConvention: "lapso positivo f > 0 e coeficiente da métrica espacial positivo g > 0",
				coordinates:    "carta lorentziana bidimensional estática (t,x)",
				modelValidity:  "métrica lorentziana bidimensional sem shift ou termo cruzado",
				limitingCase:   "a inclinação é igual a 1 quando f = g e diverge à medida que a métrica espacial cresce",
			},
			pfacts("f", f, "g", g))
	}
}

func genTimelikeGeodesics(kp int) generator.Problem {
	switch kp {
	case 1:
		dt1 := limit(2, 20)
		dx1 := limit(-(dt1 - 1), dt1-1)
		dt2 := limit(2, 20)
		dx2 := limit(-(dt2 - 1), dt2-1)
		ans := math.Sqrt(float64(dt1*dt1-dx1*dx1)) + math.Sqrt(float64(dt2*dt2-dx2*dx2))
		return mkProblem("geodesic_piecewise_proper_time", kp,
			fmt.Sprintf(`Uma linha de universo tipo tempo por partes inercial consiste em dois segmentos com incrementos $(\Delta t_1,\Delta x_1) = (%d,%d)$ e $(\Delta t_2,\Delta x_2) = (%d,%d)$ em unidades $c = 1$. Calcule o tempo próprio total $\tau = \sqrt{\Delta t_1^2-\Delta x_1^2} + \sqrt{\Delta t_2^2-\Delta x_2^2}$. Arredonde para 4 casas decimais.`, dt1, dx1, dt2, dx2),
			fmtFloat4(ans),
			fmt.Sprintf(`Os dois tempos próprios são $\sqrt{%d}$ e $\sqrt{%d}$, então sua soma é $%s$. Retificar a linha de universo aumenta o tempo próprio pelo princípio variacional.`, dt1*dt1-dx1*dx1, dt2*dt2-dx2*dx2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "tempo próprio",
				signConvention: "assinatura (-,+,+,+) com tempo próprio positivo ao longo de segmentos tipo tempo",
				coordinates:    "dois segmentos inerciais no espaço-tempo de Minkowski 1+1",
				modelValidity:  "linha de universo tipo tempo por partes, com cada segmento satisfazendo |dx| < dt",
				limitingCase:   "o tempo próprio é aditivo entre os segmentos e é máximo para o caminho inercial retilíneo",
			},
			pfacts("dt1", dt1, "dx1", dx1, "dt2", dt2, "dx2", dx2))
	case 2:
		M := limit(1, 10)
		r := 2*M + limit(1, 30)
		uT := limit(1, 10)
		ans := float64(r-2*M) / float64(r) * float64(uT)
		return mkProblem("geodesic_killing_energy", kp,
			fmt.Sprintf(`No espaço-tempo de Schwarzschild em unidades geometrizadas $G = c = 1$ com massa $M = %d$, uma partícula no raio $r = %d$ tem componente da quadrivelocidade $u^t = %d$. Usando o vetor de Killing estático, calcule a energia específica conservada $E = (1-2M/r)u^t$. Arredonde para 4 casas decimais.`, M, r, uT),
			fmtFloat4(ans),
			fmt.Sprintf(`O fator de lapso é $1 - 2M/r = 1 - %d/%d = %s$. Multiplicando por $u^t = %d$ obtém-se $E = %s$.`, 2*M, r, fmtFloat4(float64(r-2*M)/float64(r)), uT, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia específica por unidade de massa",
				signConvention: "vetor de Killing estático K = d/dt com E = -K.u = (1-2M/r)u^t",
				coordinates:    "coordenadas exteriores de Schwarzschild fora do horizonte r > 2M",
				modelValidity:  "geodésica tipo tempo no exterior de Schwarzschild com energia de Killing conservada",
				limitingCase:   "E é igual a u^t longe do buraco e se anula quando o fator de lapso tende a zero no horizonte",
			},
			pfacts("M", M, "r", r, "uT", uT))
	default:
		M := limit(1, 15)
		r := 2*M + limit(1, 40)
		xi := limit(1, 10)
		ans := 2.0 * float64(M*xi) / math.Pow(float64(r), 3)
		return mkProblem("geodesic_radial_tidal_acceleration", kp,
			fmt.Sprintf(`No campo de Schwarzschild de massa $M = %d$ com unidades geometrizadas $G = c = 1$, um par separado radialmente tem separação $\xi = %d$ no raio $r = %d$. Calcule a aceleração radial de desvio geodésico $a_r = 2M\xi/r^3$. Arredonde para 4 casas decimais.`, M, xi, r),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $\Delta a_r = 2 \cdot %d \cdot %d / %d^3 = %s$. A aceleração de maré transversal negativa $-M\xi/r^3$ tem metade do módulo do estiramento radial.`, M, xi, r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "comprimento inverso em unidades geometrizadas",
				signConvention: "aceleração de maré de estiramento radial positiva para massas de teste separadas radialmente",
				coordinates:    "congruência geodésica radial de Schwarzschild",
				modelValidity:  "desvio geodésico de campo fraco ou exterior de Schwarzschild para pequena separação",
				limitingCase:   "a aceleração de maré decai como r^{-3} e diverge quando r se aproxima da singularidade de curvatura",
			},
			pfacts("M", M, "r", r, "xi", xi))
	}
}

func genEinsteinEquations(kp int) generator.Problem {
	switch kp {
	case 1:
		rho := limit(0, 50)
		p := limit(-20, 30)
		ans := -rho + 3*p
		return mkProblem("einstein_stress_trace", kp,
			fmt.Sprintf(`Um fluido perfeito tem densidade de energia $\rho = %d$ e pressão $p = %d$ em unidades $c = 1$ e assinatura da métrica $(-,+,+,+)$. Calcule o traço do tensor de energia-momento $T = T^\mu{}_\mu = -\rho + 3p$.`, rho, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituindo, obtém-se $T = -%d + 3 \cdot %d = %d$. A poeira tem $p = 0$, então seu traço é $-\rho$, enquanto a radiação tem $p = \rho/3$ e traço nulo.`, rho, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "densidade de energia",
				signConvention: "assinatura (-,+,+,+) e T de fluido perfeito com traço -rho + 3p",
				coordinates:    "referencial de repouso local de um fluido perfeito homogêneo",
				modelValidity:  "tensor de energia-momento de fluido ideal em quatro dimensões do espaço-tempo",
				limitingCase:   "o traço é igual a -rho para poeira e zero para radiação",
			},
			pfacts("rho", rho, "p", p))
	case 2:
		rho := limit(1, 30)
		p := limit(-10, 30)
		ans := 4.0 * math.Pi * float64(rho+3*p)
		return mkProblem("einstein_ricci_t00_source", kp,
			fmt.Sprintf(`Para um fluido perfeito com densidade de energia $\rho = %d$ e pressão $p = %d$ em unidades geometrizadas $G = c = 1$, calcule a fonte gravitacional ativa $R_{00} = 4\pi(\rho + 3p)$ em quatro dimensões do espaço-tempo. Arredonde para 4 casas decimais.`, rho, p),
			fmtFloat4(ans),
			fmt.Sprintf(`A equação de Einstein com traço invertido dá $R_{00} = 4\pi(%d + 3 \cdot %d) = 4\pi(%d) = %s$. A pressão contribui positivamente para o foco gravitacional na relatividade geral.`, rho, p, rho+3*p, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "componente de curvatura",
				signConvention: "assinatura (-,+,+,+) com equação de Einstein G_{mu nu} = 8pi T_{mu nu}",
				coordinates:    "referencial de repouso local de um fluido perfeito",
				modelValidity:  "relatividade geral em quatro dimensões com unidades geometrizadas",
				limitingCase:   "poeira sem pressão dá R00 = 4pi rho e pressão positiva reforça o foco",
			},
			pfacts("rho", rho, "p", p))
	default:
		n := limit(3, 10)
		Lambda := limit(-10, 20)
		ans := 2.0 * float64(n*Lambda) / float64(n-2)
		return mkProblem("einstein_vacuum_scalar_curvature", kp,
			fmt.Sprintf(`Em $n = %d$ dimensões do espaço-tempo com constante cosmológica $\Lambda = %d$, use o traço da equação de Einstein $R = (2n\Lambda - 2\kappa T)/(n-2)$ no vácuo $T = 0$ para calcular a curvatura escalar $R$. Arredonde para 4 casas decimais.`, n, Lambda),
			fmtFloat4(ans),
			fmt.Sprintf(`Para o vácuo $T = 0$, $R = 2n\Lambda/(n-2) = 2 \cdot %d \cdot %d / (%d - 2) = %s$. Em quatro dimensões, isso se reduz a $R = 4\Lambda$ para o espaço-tempo de de Sitter ou anti-de Sitter.`, n, Lambda, n, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "comprimento inverso ao quadrado",
				signConvention: "equação de Einstein com termo cosmológico e assinatura (-,+,+,+)",
				coordinates:    "espaço-tempo de vácuo maximamente simétrico n-dimensional",
				modelValidity:  "equação de Einstein no vácuo em n >= 3 dimensões do espaço-tempo",
				limitingCase:   "n = 4 dá R = 4 Lambda e R se anula quando Lambda = 0",
			},
			pfacts("n", n, "Lambda", Lambda))
	}
}

func genSchwarzschild(kp int) generator.Problem {
	switch kp {
	case 1:
		M := limit(1, 60)
		r := 2*M + limit(1, M+8)
		ans := 48.0 * math.Pow(float64(M)/float64(r), 6)
		return mkProblem("schwarzschild_kretschmann_dimless", kp,
			fmt.Sprintf(`No espaço-tempo de Schwarzschild de massa $M = %d$ no raio $r = %d$ com unidades geometrizadas $G = c = 1$, o invariante de Kretschmann é $K = 48M^2/r^6$. Calcule a combinação adimensional $K M^4 = 48(M/r)^6$. Arredonde para 4 casas decimais.`, M, r),
			fmtFloat4(ans),
			fmt.Sprintf(`Usando $M/r = %d/%d$, $K M^4 = 48(%d/%d)^6 = %s$. Esse invariante diverge quando r -> 0 e permanece finito no horizonte de coordenadas r = 2M.`, M, r, M, r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "invariante de curvatura adimensional",
				signConvention: "escalar de Kretschmann positivo K = R_{abcd}R^{abcd}",
				coordinates:    "raio exterior de Schwarzschild r > 2M",
				modelValidity:  "solução de Schwarzschild no vácuo em quatro dimensões do espaço-tempo",
				limitingCase:   "o invariante diverge na singularidade de curvatura r = 0 e é finito no horizonte",
			},
			pfacts("M", M, "r", r))
	case 2:
		M := limit(1, 25)
		r := 3*M + limit(1, 30)
		ans := float64(M*r*r) / float64(r-3*M)
		return mkProblem("schwarzschild_circular_angular_momentum", kp,
			fmt.Sprintf(`Uma partícula massiva se move em uma órbita circular tipo tempo de raio $r = %d$ em torno de um buraco negro de Schwarzschild de massa $M = %d$ em unidades geometrizadas $G = c = 1$. Calcule o quadrado do momento angular específico $L^2 = M r^2/(r-3M)$. Arredonde para 4 casas decimais.`, r, M),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $L^2 = %d \cdot %d^2/(%d - 3 \cdot %d) = %s$. A fórmula diverge na esfera de fótons $r = 3M$, onde não existe órbita circular massiva.`, M, r, r, M, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "quadrado do momento angular específico",
				signConvention: "momento angular de Killing conservado por unidade de massa de repouso em unidades geometrizadas",
				coordinates:    "órbita equatorial circular de Schwarzschild com r > 3M",
				modelValidity:  "geodésica circular tipo tempo fora da esfera de fótons",
				limitingCase:   "L^2 diverge quando r -> 3M+ e se aproxima de M r para r grande",
			},
			pfacts("M", M, "r", r))
	default:
		M := limit(1, 30)
		r := 2*M + limit(1, 45)
		lapse := math.Sqrt(1.0 - float64(2*M)/float64(r))
		ans := 1.0 / lapse
		return mkProblem("schwarzschild_redshift_factor", kp,
			fmt.Sprintf(`Um emissor estático está no raio $r = %d$ fora de um buraco negro de Schwarzschild de massa $M = %d$ em unidades geometrizadas $G = c = 1$. Calcule o fator de redshift gravitacional $1+z = (1-2M/r)^{-1/2}$ para a luz recebida no infinito. Arredonde para 4 casas decimais.`, r, M),
			fmtFloat4(ans),
			fmt.Sprintf(`O lapso é $\sqrt{1 - 2(%d)/%d} = %s$, então $1+z = 1/\sqrt{1-2M/r} = %s$. O fator diverge no horizonte e se aproxima de 1 em raio grande.`, M, r, fmtFloat4(lapse), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "fator de redshift",
				signConvention: "redshift positivo 1+z = E_infinito/E_emissor > 1",
				coordinates:    "observador estático de Schwarzschild no raio r > 2M",
				modelValidity:  "emissor e receptor estáticos relacionados pelo tempo de Killing de Schwarzschild",
				limitingCase:   "o fator tende a 1 no infinito e diverge quando r se aproxima de 2M",
			},
			pfacts("M", M, "r", r))
	}
}

func genKerrBlackHoles(kp int) generator.Problem {
	switch kp {
	case 1:
		M := limit(2, 30)
		a := limit(0, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := rp
		return mkProblem("kerr_outer_horizon", kp,
			fmt.Sprintf(`Um buraco negro de Kerr subextremo tem massa $M = %d$ e parâmetro de spin $a = %d$ em unidades geometrizadas $G = c = 1$. Calcule o raio do horizonte externo $r_+ = M + \sqrt{M^2-a^2}$. Arredonde para 4 casas decimais.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`Aqui $M^2 - a^2 = %d - %d = %d$, então $r_+ = %d + \sqrt{%d} = %s$. O horizonte interno é $r_- = M - \sqrt{M^2-a^2}$ e $r_+ + r_- = 2M$.`, M*M, a*a, M*M-a*a, M, M*M-a*a, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "comprimento em unidades geometrizadas",
				signConvention: "Kerr subextremo com 0 <= a < M e horizonte externo positivo",
				coordinates:    "coordenada radial de Boyer-Lindquist em Delta = 0",
				modelValidity:  "buraco negro de Kerr subextremo com |a| < M",
				limitingCase:   "a = 0 dá Schwarzschild r_+ = 2M e a -> M dá o caso extremo r_+ = M",
			},
			pfacts("M", M, "a", a))
	case 2:
		M := limit(2, 30)
		a := limit(1, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := float64(a) / (2.0 * float64(M) * rp)
		return mkProblem("kerr_horizon_angular_velocity", kp,
			fmt.Sprintf(`Para um buraco negro de Kerr de massa $M = %d$ e parâmetro de spin $a = %d$ com horizonte externo $r_+$, calcule a velocidade angular do horizonte $\Omega_H = a/(2M r_+) = a/(2M(M+\sqrt{M^2-a^2}))$. Arredonde para 4 casas decimais.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`O horizonte externo é $r_+ = %s$, então $\Omega_H = %d/(2 \cdot %d \cdot %s) = %s$. O arrasto de referenciais força todos os observadores do horizonte a girar com essa velocidade angular.`, fmtFloat4(rp), a, M, fmtFloat4(rp), fmtFloat4(ans)),
			physMeta{
				unit: "comprimento inverso", dimension: "frequência angular em unidades geometrizadas",
				signConvention: "spin positivo a > 0 fornece velocidade angular do horizonte positiva",
				coordinates:    "gerador do horizonte de Boyer-Lindquist chi = d/dt + Omega_H d/dphi",
				modelValidity:  "buraco negro de Kerr rotativo subextremal com a > 0",
				limitingCase:   "Omega_H se anula para a = 0 e atinge 1/(2M) na extremalidade",
			},
			pfacts("M", M, "a", a))
	default:
		M := limit(2, 30)
		a := limit(1, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := 1.0 - math.Sqrt(rp/(2.0*float64(M)))
		return mkProblem("kerr_extractable_energy_fraction", kp,
			fmt.Sprintf(`Para um buraco negro de Kerr de massa $M = %d$ e spin $a = %d$ com $r_+ = M+\sqrt{M^2-a^2}$, a massa irredutível é $M_{\text{irr}} = \sqrt{M r_+/2}$. Calcule a fração máxima de energia rotacional extraível $1 - M_{\text{irr}}/M = 1 - \sqrt{r_+/(2M)}$. Arredonde para 4 casas decimais.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`Com $r_+ = %s$, $r_+/(2M) = %s$ e $\sqrt{r_+/(2M)} = %s$. Assim, a fração extraível é $1 - %s = %s$.`, fmtFloat4(rp), fmtFloat4(rp/(2*float64(M))), fmtFloat4(math.Sqrt(rp/(2*float64(M)))), fmtFloat4(math.Sqrt(rp/(2*float64(M)))), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "fração de energia",
				signConvention: "fração extraível não negativa limitada superiormente pelo limite extremal",
				coordinates:    "área do horizonte de Kerr e massa irredutível",
				modelValidity:  "buraco negro de Kerr subextremal e extração reversível de Penrose",
				limitingCase:   "a fração se anula para Schwarzschild a = 0 e tende a 1 - 1/sqrt(2) quando a -> M",
			},
			pfacts("M", M, "a", a))
	}
}

func genEnergySingularities(kp int) generator.Problem {
	switch kp {
	case 1:
		theta := limit(-10, 10)
		sigma2 := limit(0, 20)
		omega2 := limit(0, 20)
		R00 := limit(0, 20)
		ans := -float64(theta*theta)/3.0 - float64(sigma2) + float64(omega2) - float64(R00)
		return mkProblem("raychaudhuri_timelike_derivative", kp,
			fmt.Sprintf(`Em uma congruência de geodésicas tipo tempo quadridimensional, a expansão inicial é $\theta = %d$, o cisalhamento ao quadrado é $\sigma^2 = %d$, a vorticidade ao quadrado é $\omega^2 = %d$ e $R_{\mu\nu}u^\mu u^\nu = %d$. Calcule $d\theta/d\tau = -\theta^2/3 - \sigma^2 + \omega^2 - R_{\mu\nu}u^\mu u^\nu$. Arredonde para 4 casas decimais.`, theta, sigma2, omega2, R00),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $-{%d}^2/3 - %d + %d - %d = %s$. A vorticidade positiva se opõe ao focalizamento, enquanto o cisalhamento e a curvatura de Ricci positiva o favorecem.`, theta, sigma2, omega2, R00, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "tempo inverso ao quadrado",
				signConvention: "equação de Raychaudhuri tipo tempo em quatro dimensões, com focalizamento para derivada negativa",
				coordinates:    "congruência de geodésicas tipo tempo com decomposição cinemática",
				modelValidity:  "congruência tipo tempo irrotacional ou com vorticidade em quatro dimensões do espaço-tempo",
				limitingCase:   "geodésicas no vácuo sem cisalhamento e sem vorticidade dão d theta/d tau = -theta^2/3",
			},
			pfacts("theta", theta, "sigma2", sigma2, "omega2", omega2, "R00", R00))
	case 2:
		rho := limit(1, 40)
		p := limit(-30, 40)
		ans := rho + p
		return mkProblem("energy_condition_nec", kp,
			fmt.Sprintf(`Um fluido perfeito em unidades $c = 1$ tem densidade de energia $\rho = %d$ e pressão $p = %d$. Calcule a quantidade da condição de energia nula $\rho + p$; um valor negativo indica violação da NEC.`, rho, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A NEC exige $T_{\mu\nu}k^\mu k^\nu = \rho + p \ge 0$ para todo vetor nulo $k$. Aqui $%d + (%d) = %d$.`, rho, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "densidade de energia",
				signConvention: "quantidade da NEC rho + p não negativa para matéria ordinária",
				coordinates:    "referencial de repouso local de um fluido perfeito",
				modelValidity:  "tensor de energia-momento de fluido perfeito em quatro dimensões do espaço-tempo",
				limitingCase:   "a NEC satura para fluidos nulos p = -rho e é violada para p < -rho",
			},
			pfacts("rho", rho, "p", p))
	default:
		d := limit(2, 6)
		theta0 := limit(1, 40)
		ans := float64(d-1) / float64(theta0)
		return mkProblem("raychaudhuri_caustic_bound", kp,
			fmt.Sprintf(`Para uma congruência de geodésicas tipo tempo em $d = %d$ dimensões do espaço-tempo com magnitude da expansão inicial negativa $|\theta_0| = %d$ e cisalhamento e focalizamento de Ricci não negativos, o limite de focalizamento de Raychaudhuri é $\tau_* \le (d-1)/|\theta_0|$. Calcule esse limite superior para o tempo de formação de cáustica. Arredonde para 4 casas decimais.`, d, theta0),
			fmtFloat4(ans),
			fmt.Sprintf(`O termo de expansão negativa é $-\theta^2/(d-1)$. Resolvendo $d\theta/d\tau = -\theta^2/(d-1)$ a partir de $\theta_0 = -%d$, obtém-se $\tau_* = (%d-1)/%d = %s$.`, theta0, d, theta0, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "tempo próprio",
				signConvention: "limite superior positivo para o tempo de cáustica em congruência inicialmente convergente",
				coordinates:    "congruência de geodésicas tipo tempo em espaço-tempo d-dimensional",
				modelValidity:  "desigualdade de focalizamento de Raychaudhuri com cisalhamento e termo de Ricci não negativos",
				limitingCase:   "quatro dimensões dão 3/|theta_0| e uma convergência inicial mais forte encurta o limite",
			},
			pfacts("d", d, "theta0", theta0))
	}
}

func genGaugeBundles(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		N := limit(2, 15)
		ans := d * (N*N - 1)
		return mkProblem("gauge_bundle_connection_components", kp,
			fmt.Sprintf(`Para uma teoria de gauge $SU(%d)$ em um espaço-tempo de $d = %d$ dimensões, a álgebra de Lie tem dimensão $N^2-1$ e uma conexão tem $d$ componentes por gerador. Calcule o número de componentes independentes do potencial de gauge $d(N^2-1)$.`, N, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A dimensão da álgebra de Lie é $%d^2 - 1 = %d$. Multiplicando pelas $d = %d$ componentes do índice do espaço-tempo, obtém-se $%d \cdot %d = %d$.`, N, N*N-1, d, d, N*N-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "número de componentes da conexão",
				signConvention: "conexão SU(N) com valores matriciais e d(dim G) componentes",
				coordinates:    "trivialização local de um fibrado principal SU(N) sobre espaço-tempo d-dimensional",
				modelValidity:  "fibrado principal SU(N) com álgebra de Lie de dimensão finita",
				limitingCase:   "U(1) tem uma componente por dimensão e SU(2) tem três por dimensão",
			},
			pfacts("d", d, "N", N))
	case 2:
		Ax := limit(-50, 50)
		dlx := limit(-20, 20)
		ans := Ax + dlx
		return mkProblem("gauge_bundle_u1_shift", kp,
			fmt.Sprintf(`Na teoria de gauge abeliana com parâmetro de gauge $\lambda(x)$ e convenção $A'_\mu = A_\mu + \partial_\mu\lambda$, seja $A_x = %d$ e $\partial_x\lambda = %d$. Calcule a componente transformada $A'_x$.`, Ax, dlx),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A conexão abeliana se desloca aditivamente: $A'_x = A_x + \partial_x\lambda = %d + (%d) = %d$. Para um gauge puro $A_\mu = -\partial_\mu\lambda$ a curvatura se anula identicamente.`, Ax, dlx, ans),
			physMeta{
				unit: "dimensionless", dimension: "componente do potencial de gauge",
				signConvention: "transformação de gauge U(1) A' = A + d lambda",
				coordinates:    "coordenada local x na variedade base",
				modelValidity:  "conexão abeliana U(1) em uma carta trivializada",
				limitingCase:   "parâmetro de gauge constante deixa A inalterado e um gauge puro tem intensidade de campo nula",
			},
			pfacts("Ax", Ax, "dlx", dlx))
	default:
		a := limit(-12, 12)
		b := limit(-12, 12)
		ans := 2 * a * b
		return mkProblem("gauge_bundle_su2_commutator", kp,
			fmt.Sprintf(`Em uma teoria de gauge $SU(2)$ tome $A_x = %d\,\sigma_1$ e $A_y = %d\,\sigma_2$ com comutador $[\sigma_1,\sigma_2] = 2i\sigma_3$. Calcule o coeficiente de $i\sigma_3$ no termo de comutador da curvatura $[A_x,A_y]$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Por bilinearidade $[A_x,A_y] = (%d)(%d)[\sigma_1,\sigma_2] = %d \cdot 2i\sigma_3 = %d i\sigma_3$. Logo o coeficiente de $i\sigma_3$ é $%d$.`, a, b, a*b, ans, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente do comutador da álgebra de Lie",
				signConvention: "[sigma_i,sigma_j] = 2i epsilon_ijk sigma_k com matrizes de Pauli hermitianas",
				coordinates:    "referencial local da álgebra de gauge SU(2) no espaço-tempo",
				modelValidity:  "potenciais de gauge constantes com valores na álgebra de Lie em uma carta local",
				limitingCase:   "potenciais abelianos que comutam têm termo de comutador nulo e a curvatura é linear nas derivadas",
			},
			pfacts("a", a, "b", b))
	}
}

func genYangMills(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		N := limit(2, 15)
		ans := (d * (d - 1) / 2) * (N*N - 1)
		return mkProblem("yang_mills_component_count", kp,
			fmt.Sprintf(`Para a teoria de Yang-Mills $SU(%d)$ em $d = %d$ dimensões do espaço-tempo, cada par antissimétrico de intensidade de campo carrega $N^2-1$ componentes da álgebra de Lie. Calcule o número de componentes independentes da intensidade de campo $\frac{d(d-1)}{2}(N^2-1)$.`, N, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Há $d(d-1)/2 = %d \cdot %d / 2 = %d$ pares de índices antissimétricos e $%d^2 - 1 = %d$ geradores de gauge. O produto é $%d$.`, d, d-1, d*(d-1)/2, N, N*N-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "número de componentes da intensidade de campo",
				signConvention: "F_{mu nu} antissimétrico na representação adjunta de SU(N)",
				coordinates:    "espaço-tempo d-dimensional com grupo de gauge SU(N)",
				modelValidity:  "conexão de Yang-Mills SU(N) de dimensão finita em espaço-tempo d-dimensional plano",
				limitingCase:   "em quatro dimensões há seis pares por gerador e U(1) tem um gerador",
			},
			pfacts("d", d, "N", N))
	case 2:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := 2 * (a*a + b*b + c*c)
		return mkProblem("yang_mills_action_density", kp,
			fmt.Sprintf(`Para uma intensidade de campo abeliana com componentes magnéticas independentes $F_{12} = %d$, $F_{13} = %d$ e $F_{23} = %d$ em assinatura euclidiana, calcule a soma invariante $F_{\mu\nu}F^{\mu\nu} = 2(F_{12}^2 + F_{13}^2 + F_{23}^2)$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Elevando ao quadrado e somando as três componentes obtém-se $2(%d^2 + %d^2 + %d^2) = %d$. A densidade de ação de Yang-Mills euclidiana é $\frac{1}{4g^2}F_{\mu\nu}F^{\mu\nu}$.`, a, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "intensidade de campo ao quadrado",
				signConvention: "métrica euclidiana positiva definida com F_{mu nu}F^{mu nu} positivo",
				coordinates:    "componentes euclidianas da intensidade de campo em um referencial ortonormal local",
				modelValidity:  "parte abeliana da intensidade de campo de Yang-Mills com componentes constantes",
				limitingCase:   "o invariante se anula para campo nulo e é positivo caso contrário",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		E := limit(1, 15)
		B := limit(1, 15)
		g := limit(1, 12)
		ans := float64(E*E+B*B) / (2.0 * float64(g*g))
		return mkProblem("yang_mills_energy_density", kp,
			fmt.Sprintf(`Na teoria de Yang-Mills euclidiana a densidade de energia é $\mathcal{E} = \frac{1}{2g^2}(E^2 + B^2)$. Para magnitude elétrica $E = %d$, magnitude magnética $B = %d$ e acoplamento $g = %d$, calcule $\mathcal{E}$. Arredonde para 4 casas decimais.`, E, B, g),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo obtém-se $\mathcal{E} = (%d^2 + %d^2)/(2 \cdot %d^2) = %d/%d = %s$. A positividade é manifesta para campos euclidianos reais e acoplamento positivo.`, E, B, g, E*E+B*B, 2*g*g, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "densidade de energia",
				signConvention: "densidade de energia euclidiana positiva (E^2 + B^2)/(2g^2)",
				coordinates:    "referencial ortonormal local em quatro dimensões euclidianas",
				modelValidity:  "configuração de Yang-Mills euclidiana com campos reais e acoplamento positivo",
				limitingCase:   "a densidade de energia se anula apenas para campo nulo e cresce com os campos e o acoplamento inverso",
			},
			pfacts("E", E, "B", B, "g", g))
	}
}

func genInstantonsSelfdual(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(-5, 5)
		if k == 0 {
			k = 2
		}
		gNum := limit(1, 10)
		gDen := limit(1, 5)
		ans := 8.0 * math.Pi * math.Pi * float64(absInt(k)) * math.Pow(float64(gDen)/float64(gNum), 2)
		return mkProblem("instanton_bogomolny_action", kp,
			fmt.Sprintf(`Um instanton de Yang-Mills tem carga topológica $k = %d$ e acoplamento $g = %d/%d$. Usando a cota de Bogomolny $S_{\text{YM}} = 8\pi^2|k|/g^2$, calcule a ação euclidiana mínima. Arredonde para 4 casas decimais.`, k, gNum, gDen),
			fmtFloat4(ans),
			fmt.Sprintf(`Como $1/g^2 = (%d/%d)^2$, a ação mínima é $8\pi^2 \cdot %d \cdot (%d/%d)^2 = %s$. Campos autoduais ou anti-autoduais saturam essa cota.`, gDen, gNum, absInt(k), gDen, gNum, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "Ação euclidiana em unidades hbar = 1",
				signConvention: "cota positiva da ação usando |k| para os setores autodual e anti-autodual",
				coordinates:    "espaço euclidiano quadridimensional com campo de gauge SU(2)",
				modelValidity:  "instanton de Yang-Mills de ação finita com carga topológica inteira",
				limitingCase:   "a ação se anula para carga trivial k = 0 e cresce com acoplamento fraco 1/g^2",
			},
			pfacts("k", k, "gNum", gNum, "gDen", gDen))
	case 2:
		e1 := limit(-10, 10)
		e2 := limit(-10, 10)
		e3 := limit(-10, 10)
		b1 := limit(-10, 10)
		b2 := limit(-10, 10)
		b3 := limit(-10, 10)
		ans := e1*e1 + e2*e2 + e3*e3 - b1*b1 - b2*b2 - b3*b3
		return mkProblem("instanton_selfdual_defect", kp,
			fmt.Sprintf(`Para um campo de Yang-Mills euclidiano com componentes cor-elétricas $E = (%d, %d, %d)$ e componentes cor-magnéticas $B = (%d, %d, %d)$, calcule o defeito de autodualidade $|E|^2 - |B|^2$.`, e1, e2, e3, b1, b2, b3),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Os módulos ao quadrado são $|E|^2 = %d$ e $|B|^2 = %d$, logo $|E|^2 - |B|^2 = %d$. Uma configuração autodual ou anti-autodual exige que esse defeito se anule.`, e1*e1+e2*e2+e3*e3, b1*b1+b2*b2+b3*b3, ans),
			physMeta{
				unit: "dimensionless", dimension: "intensidade de campo ao quadrado",
				signConvention: "Autodualidade euclidiana E^a = +/- B^a com epsilon_1234 = +1",
				coordinates:    "quatro dimensões do espaço-tempo euclidiano em um referencial de cor local",
				modelValidity:  "componentes reais da curvatura de Yang-Mills euclidiana",
				limitingCase:   "o defeito é zero exatamente quando o módulo de E é igual ao de B",
			},
			pfacts("e1", e1, "e2", e2, "e3", e3, "b1", b1, "b2", b2, "b3", b3))
	default:
		N := limit(2, 20)
		k := limit(1, 10)
		ans := 4 * N * k
		return mkProblem("instanton_framed_moduli_dimension", kp,
			fmt.Sprintf(`Para instantons de carga $k = %d$ em $SU(%d)$ sobre $\mathbb{R}^4$, o espaço de módulos com framing tem dimensão real $4Nk$. Calcule essa dimensão.`, k, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituindo $N = %d$ e $k = %d$ obtém-se $4 \cdot %d \cdot %d = %d$. O caso SU(2) sem framing remove as órbitas globais de gauge e dá $8k - 3$.`, N, k, N, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do espaço de módulos",
				signConvention: "dimensão do espaço de módulos com framing 4Nk para SU(N) de carga k",
				coordinates:    "espaço de módulos de instantons em R^4 com framing no infinito",
				modelValidity:  "instantons SU(N) de ação finita com carga topológica k >= 1",
				limitingCase:   "SU(2) dá 8k antes de quocientar e 8k - 3 sem framing",
			},
			pfacts("N", N, "k", k))
	}
}

func genTopologicalCharges(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 20)
		m := limit(-10, 10)
		ans := k * m
		return mkProblem("topological_cs_shift", kp,
			fmt.Sprintf(`Uma ação de Chern-Simons de nível $k$ em $S^3$ sofre um deslocamento $\Delta S_{\text{CS}} = 2\pi k m$ sob uma transformação de gauge grande de grau $m$. Para $k = %d$ e $m = %d$, calcule o deslocamento dividido por $2\pi$.`, k, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Dividindo o deslocamento por $2\pi$ obtém-se $k m = %d \cdot (%d) = %d$. A univalência da fase da integral de caminho exige nível k inteiro para que o deslocamento seja um múltiplo inteiro de $2\pi$.`, k, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "numerador da fase de Chern-Simons",
				signConvention: "deslocamento 2pi k m com nível k inteiro e grau m",
				coordinates:    "variedade tridimensional S^3 com aplicação de fibrado principal de grau m",
				modelValidity:  "teoria de Chern-Simons não abeliana com nível inteiro devidamente quantizado",
				limitingCase:   "o deslocamento se anula para grau trivial m = 0 e a invariância da integral de caminho fixa k inteiro",
			},
			pfacts("k", k, "m", m))
	case 2:
		m := limit(1, 20)
		n := limit(1, 15)
		ans := 2.0 * math.Pi * float64(n) / float64(m)
		return mkProblem("topological_dirac_charge", kp,
			fmt.Sprintf(`A quantização de Dirac em unidades naturais exige $e g_m = 2\pi n$ com $n$ inteiro. Para uma carga elétrica $e = %d$ e número quântico de monopolo $n = %d$, calcule a carga magnética $g_m = 2\pi n/e$. Arredonde para 4 casas decimais.`, m, n),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo obtém-se $g_m = 2\pi \cdot %d / %d = %s$. Quando essa condição vale, a corda de Dirac carrega um múltiplo de $2\pi$ da fase de Aharonov-Bohm e torna-se inobservável.`, n, m, fmtFloat4(ans)),
			physMeta{
				unit: "carga inversa", dimension: "carga magnética em unidades naturais",
				signConvention: "condição de Dirac e g_m = 2pi n com n inteiro positivo",
				coordinates:    "duas-esferas envolvendo um monopolo magnético",
				modelValidity:  "quantização de Dirac mínima com uma única corda de Dirac",
				limitingCase:   "a carga magnética se anula quando n -> 0 e é inversamente proporcional à carga elétrica",
			},
			pfacts("m", m, "n", n))
	default:
		v := limit(1, 30)
		m := limit(1, 10)
		g := limit(1, 20)
		ans := 4.0 * math.Pi * float64(v*m) / float64(g)
		return mkProblem("topological_bps_monopole_mass", kp,
			fmt.Sprintf(`Um monopolo BPS tem valor esperado de vácuo do Higgs $v = %d$, carga magnética $m = %d$ e acoplamento de gauge $g = %d$. Calcule o limite inferior da massa BPS $M_{\text{BPS}} = 4\pi v|m|/g$. Arredonde para 4 casas decimais.`, v, m, g),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $M_{\text{BPS}} = 4\pi \cdot %d \cdot %d / %d = %s$. A equação de Bogomolny de primeira ordem $B_i = \pm D_i\Phi$ satura esse limite.`, v, m, g, fmtFloat4(ans)),
			physMeta{
				unit: "energy", dimension: "massa em unidades naturais hbar = c = 1",
				signConvention: "limite positivo de massa usando o módulo da carga magnética m",
				coordinates:    "solução de monopolo de 't Hooft-Polyakov com simetria esférica",
				modelValidity:  "limite BPS de uma teoria de gauge com quebra espontânea de simetria e quantização de carga",
				limitingCase:   "o limite é linear em v e |m| e inversamente proporcional ao acoplamento de gauge",
			},
			pfacts("v", v, "m", m, "g", g))
	}
}
